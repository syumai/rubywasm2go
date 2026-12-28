package p102

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p92"
	"math"
	"unsafe"
)

func Fn70(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, S, T, U, V, W, g, X, Y, Z, aa, ab, c, A, u, d int32
	var E, ac, ad, ae, af, ag, ah, ai, e, aj, f, ak, v, w, h, al int32
	var F, am, G, an, ao, ap, H, x, aq, I, J, B, i, j, ar, y int32
	var C, D, as, K, at, au, L, av, N, aw, O, z, ax, ay, az, k int32
	var l, n, aA, aB, aC, P, Q, R, aD, aE, aF, o, p, q, r, aG int32
	var aH, aI, aJ, aK, aL, s, aM, aN, aO int32
	t = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	c = l0
	A = l1
	u = t
	d = t
	E = t
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	e = t
f:
	aj = m.G1
	if aj != 0 {
		goto g
	}
	f = base.B2i32(c == 0)
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	w = u
	h = f
j:
	al = m.G1
	if h != 0 {
		goto k
	}
	F = 1
l:
	if F != 0 {
		goto m
	}
	x = w
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	B = x
	i = d
	j = h
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	D = B
r:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	L = D
v:
	av = m.G1
	if av == 0 {
		goto w
	}
	z = L
x:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	k = z
	l = i
	n = j
b:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
	P = k
	Q = l
	R = n
E:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	aF = m.G1
	if aF == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = X
	A = Y
	u = Z
	d = ab
	E = aa
	goto d
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = r
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 20
	m.StepsLeft = b
	return 0
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	e = ai
	goto f
g:
	f = E
	goto h
i:
	if f != 0 {
		k = u
		l = d
		n = f
		goto b
	}
	if c&3 != 0 {
		k = u
		l = d
		n = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v&2048 != 0 {
		k = v
		l = d
		n = f
		goto b
	}
	w = v
	h = base.B2i32(v&16415 != 16389)
	goto j
k:
	F = al
	goto l
m:
	am = m.G1
	G = 0
	if base.B2i32(am == G)|base.B2i32(e == G) != 0 {
		goto I
	}
J:
	ao = m.G1
	if ao != 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	H = ap
L:
	x = H
	goto n
I:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		o = w
		p = d
		q = h
		r = 0
		goto a
	}
	goto J
K:
	H = w
	goto L
o:
	if x&31 != 12 {
		P = x
		Q = d
		R = h
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = I & -2
	B = J
	i = I
	j = J
	goto p
q:
	y = B
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 17150076 {
		L = y
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if C != 0 {
		y = C
		goto M
	}
	D = C
	goto r
s:
	m.StepsLeft = b - 1
	Fn2371(m, j, 17150076)
	a = m.M
	b = m.StepsLeft
	K = 1
	at = m.G1
	if at == K {
		o = D
		p = i
		q = j
		r = K
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	N = c + 20
	if i&1 != 0 {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aw
O:
	z = O
	goto x
N:
	O = N
	goto O
y:
	m.StepsLeft = b - 1
	Fn86(m, z, A, c, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		o = z
		p = i
		q = j
		r = 2
		goto a
	}
	goto z
A:
	m.StepsLeft = b
	return c
B:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		o = k
		p = l
		q = n
		r = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16847291)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		o = P
		p = Q
		q = R
		r = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn83(m *base.Module, l0 int32) int32 {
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
	ag = base.B2i32(o == 17161200)
	if o == 17161200 {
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
	Fn2371(m, f, 17161200)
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
	s = 16976656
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
	bl = Fn5906(m, T, s, S, ao)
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
	b0 = Fn5881(m, aa, x, Z, ab)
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
	Fn2372(m, p, 16818215)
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
func Fn134(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, S, T, U, V, W, g, X, Y, Z, aa, ab, c, A, u, d int32
	var E, ac, ad, ae, af, ag, ah, ai, e, aj, f, ak, v, w, h, al int32
	var F, am, G, an, ao, ap, H, x, aq, I, J, B, i, j, ar, y int32
	var C, D, as, K, at, au, L, av, N, aw, O, z, ax, ay, az, k int32
	var l, n, aA, aB, aC, P, Q, R, aD, aE, aF, o, p, q, r, aG int32
	var aH, aI, aJ, aK, aL, s, aM, aN, aO int32
	t = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	c = l0
	A = l1
	u = t
	d = t
	E = t
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	e = t
f:
	aj = m.G1
	if aj != 0 {
		goto g
	}
	f = base.B2i32(c == 0)
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	w = u
	h = f
j:
	al = m.G1
	if h != 0 {
		goto k
	}
	F = 1
l:
	if F != 0 {
		goto m
	}
	x = w
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	B = x
	i = d
	j = h
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	D = B
r:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	L = D
v:
	av = m.G1
	if av == 0 {
		goto w
	}
	z = L
x:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	k = z
	l = i
	n = j
b:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
	P = k
	Q = l
	R = n
E:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	aF = m.G1
	if aF == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = X
	A = Y
	u = Z
	d = ab
	E = aa
	goto d
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = r
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 20
	m.StepsLeft = b
	return 0
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	e = ai
	goto f
g:
	f = E
	goto h
i:
	if f != 0 {
		k = u
		l = d
		n = f
		goto b
	}
	if c&3 != 0 {
		k = u
		l = d
		n = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v&2048 != 0 {
		k = v
		l = d
		n = f
		goto b
	}
	w = v
	h = base.B2i32(v&16415 != 16389)
	goto j
k:
	F = al
	goto l
m:
	am = m.G1
	G = 0
	if base.B2i32(am == G)|base.B2i32(e == G) != 0 {
		goto I
	}
J:
	ao = m.G1
	if ao != 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	H = ap
L:
	x = H
	goto n
I:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		o = w
		p = d
		q = h
		r = 0
		goto a
	}
	goto J
K:
	H = w
	goto L
o:
	if x&31 != 12 {
		P = x
		Q = d
		R = h
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = I & -2
	B = J
	i = I
	j = J
	goto p
q:
	y = B
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 17161264 {
		L = y
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if C != 0 {
		y = C
		goto M
	}
	D = C
	goto r
s:
	m.StepsLeft = b - 1
	Fn2371(m, j, 17161264)
	a = m.M
	b = m.StepsLeft
	K = 1
	at = m.G1
	if at == K {
		o = D
		p = i
		q = j
		r = K
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	N = c + 20
	if i&1 != 0 {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aw
O:
	z = O
	goto x
N:
	O = N
	goto O
y:
	m.StepsLeft = b - 1
	Fn172(m, z, c, A)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		o = z
		p = i
		q = j
		r = 2
		goto a
	}
	goto z
A:
	m.StepsLeft = b
	return c
B:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		o = k
		p = l
		q = n
		r = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16852670)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		o = P
		p = Q
		q = R
		r = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, aZ, a0, a1, a2, a3, r, a4, a5, a6, a7, f, j, av, aw, a8 int32
	var a9, ba, bb, bc, bd, be, s, bf, t, D, bg, bh, S, ax, bi, bj int32
	var u, E, g, k, bk, ay, bl, bm, l, bn, bo, az, aA, bp, aB, bq int32
	var br, bs, bt, bu, T, bv, bw, c, aC, bx, by, bz, bA, bB, bC, bD int32
	var n, bE, U, bF, bG, aD, aE, V, bH, aF, bI, bJ, aG, bK, bL, o int32
	var bM, bN, aH, bO, bP, bQ, bR, bS, bT, bU, bV, bW, aI, bX, bY, aJ int32
	var bZ, v, w, b0, b1, b2, b3, b4, b5, W, b6, b7, b8, aK, b9, ca int32
	var F, cb, aL, aM, aN, X, Y, cc, x, cd, ce, cf, cg, ch, y, ci int32
	var cj, ck, cl, cm, z, p, aO, aP, Z, cn, co, cp, cq, cr, cs, ct int32
	var G, cu, cv, aQ, cw, cx, aa, e, cy, H, cz, aR, cA, cB, I, cC int32
	var cD, J, cE, cF, aS, cG, ab, cH, cI, cJ, ac, ad, ae, cK, aT, cL int32
	var cM, cN, af, ag, ah, ai, aj, cO, cP, cQ, cR, cS, cT, A, cU, cV int32
	var cW, cX, ak, cY, aU, aV, al, cZ, K, am, an, ao, c0, aW, c1, c2 int32
	var L, N, O, P, Q, c3, c4, c5, c6, c7, c8, B, c9, da, db int32
	var dc, h, dd, i, de, df, ap, aq, dg, ar, as, aX, dh, C, q, d float64
	var aY, at, R float64
	_ = cL
	au = 0
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	f = l0
	j = l1
	av = l2
	aw = au
	h = float64(0)
k:
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	s = au
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	t = av
	D = aw
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	u = f
	E = j
	g = t
	k = D
q:
	bk = m.G1
	ay = 0
	if base.B2i32(bk == ay)|base.B2i32(s == ay) != 0 {
		goto r
	}
	l = E
s:
	bn = m.G1
	bo = m.G1
	if bo != 0 {
		goto t
	}
	az = base.B2i32(l&-3 == 0)
u:
	if az != 0 {
		goto v
	}
	aA = 1
w:
	if aA != 0 {
		goto x
	}
	al = u
	aY = h
y:
	cZ = m.G1
	if cZ == 0 {
		goto z
	}
	K = al
	am = l
	an = g
	ao = k
	at = aY
e:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(s == 3) != 0 {
		goto A
	}
B:
	c2 = m.G1
	if c2 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dc = *(*float64)(unsafe.Add(a, uint32(r)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = a4
	j = a7
	av = a5
	aw = a6
	h = dc
	goto k
c:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = Q
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(B))) = L
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(B)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = P
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 24
	m.StepsLeft = b
	return 0
l:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	s = be
	goto m
n:
	t = 1
	D = base.B2i32(f <= 0)
	goto o
p:
	if D != 0 {
		K = f
		am = j
		an = t
		ao = D
		at = h
		goto e
	}
	if f != 1 {
		goto D
	}
	S = 4598323
	ax = t
E:
	if ax == 0 {
		K = f
		am = j
		an = t
		ao = S
		at = h
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	u = 0
	E = bj
	g = bi
	k = S
	goto q
D:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	S = bh
	ax = base.B2i32(f == 2)
	goto E
r:
	m.StepsLeft = b - 1
	bl = Fn4428(m, g, E)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		L = u
		N = E
		O = g
		P = k
		R = h
		Q = 0
		goto c
	}
	l = bl
	goto s
t:
	az = l
	goto u
v:
	aA = bn
	goto w
x:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(s == 1) != 0 {
		goto F
	}
	d = h
G:
	ca = m.G1
	if ca != 0 {
		goto H
	}
	F = base.F64_ne(d, d)
I:
	cb = m.G1
	if cb == 0 {
		goto J
	}
	Y = F
K:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(s == 2) != 0 {
		goto L
	}
M:
	ak = Y
f:
	cY = m.G1
	if cY != 0 {
		goto N
	}
	if g != 2 {
		goto O
	}
	aU = 0
P:
	aV = aU
Q:
	al = aV
	aY = d
	goto y
F:
	aB = 0
	bq = m.G1
	if bq == 2 {
		goto R
	}
	c = k
	aC = aB
	i = float64(0)
S:
	bx = m.G1
	if bx == 2 {
		goto T
	}
	n = aB
U:
	bE = m.G1
	if bE != 0 {
		goto V
	}
	U = base.B2i32(c == 0)
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	V = U
Y:
	bH = m.G1
	aF = 0
	if base.B2i32(bH == aF)|base.B2i32(n == aF) != 0 {
		goto Z
	}
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
	aG = V
ac:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
	o = aG
ae:
	bM = m.G1
	if bM == 0 {
		goto af
	}
ag:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(n == 1) != 0 {
		goto ah
	}
	ap = i
ai:
	bP = m.G1
	if bP == 0 {
		goto aj
	}
	aq = ap
ak:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(n == 2) != 0 {
		goto al
	}
	ar = aq
am:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	as = ar
ao:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(n == 3) != 0 {
		goto ap
	}
aq:
	bV = m.G1
	if bV == 0 {
		goto ar
	}
	aX = as
as:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(n == 4) != 0 {
		goto at
	}
	aJ = c
au:
	bZ = m.G1
	if bZ == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aK = 1
	b9 = m.G1
	if b9 == aK {
		L = u
		N = l
		O = g
		P = k
		R = h
		Q = aK
		goto c
	}
	d = q
	goto G
R:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	bw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dd = *(*float64)(unsafe.Add(a, uint32(T)+8))
	c = bv
	aC = bw
	i = dd
	goto S
b:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = w
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(W))) = c
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = v
	*(*float64)(unsafe.Add(a, uint32(W)+8)) = C
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	q = float64(0)
	goto a
T:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	n = bD
	goto U
V:
	U = aC
	goto W
X:
	if U == 0 {
		goto aw
	}
ax:
	aD = 0
	aE = base.B2i32(c&1 == aD)
	if aE == aD {
		goto ay
	}
	V = aE
	goto Y
aw:
	bG = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		aG = bG
		goto ac
	}
	goto ax
ay:
	q = base.F64_convert_i32_s(c >> 1)
	goto a
Z:
	m.StepsLeft = b - 1
	Fn2388(m, c, 16795689)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		v = V
		C = i
		w = 0
		goto b
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	o = bL&31 - 4
	goto ae
af:
	switch o {
	case 0:
		goto az
	case 1:
		as = i
		goto ao
	default:
		aX = i
		goto as
	case 6:
	case 11:
		aq = i
		goto ak
	}
	goto ag
az:
	de = *(*float64)(unsafe.Add(a, uint32(c+12)))
	q = de
	goto a
ah:
	m.StepsLeft = b - 1
	df = Fn1650(m, c)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bO = m.G1
	if bO == aH {
		v = o
		C = i
		w = aH
		goto b
	}
	ap = df
	goto ai
aj:
	q = ap
	goto a
al:
	m.StepsLeft = b - 1
	dg = Fn4468(m, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		v = o
		C = aq
		w = 2
		goto b
	}
	ar = dg
	goto am
an:
	q = ar
	goto a
ap:
	m.StepsLeft = b - 1
	Fn2388(m, c, 16795689)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		v = o
		C = as
		w = 3
		goto b
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aI = 4
	m.StepsLeft = b - 1
	bX = Fn4447(m, c, aI, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		v = o
		C = aX
		w = aI
		goto b
	}
	aJ = bX
	goto au
av:
	dh = *(*float64)(unsafe.Add(a, uint32(aJ+12)))
	q = dh
	goto a
H:
	F = u
	goto I
J:
	if F != 0 {
		X = F
		goto g
	}
	aL = base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000)))
	if aL != 0 {
		ak = aL
		goto f
	}
	aM = base.F64_lt(d, float64(2.298874e+06))
	if aM != 0 {
		X = aM
		goto g
	}
	aN = base.B2i32(base.F64_gt(d, float64(2.426355e+06)) == 0)
	if base.F64_gt(d, float64(2.426355e+06)) == 0 {
		ak = aN
		goto f
	}
	X = aN
g:
	Y = X
	goto K
L:
	x = 0
	cd = m.G1
	if cd == 2 {
		goto aA
	}
	z = 16878822
	p = x
	aO = x
	aP = x
	Z = x
aB:
	cn = m.G1
	if cn == 2 {
		goto aC
	}
	G = x
aD:
	cu = m.G1
	if cu == 0 {
		goto aE
	}
	aa = aO
	e = aP
aF:
	cy = m.G1
	if cy == 0 {
		goto aG
	}
	H = aa
aH:
	cz = m.G1
	aR = 0
	if base.B2i32(cz == aR)|base.B2i32(G == aR) != 0 {
		goto aI
	}
	I = H
aJ:
	cC = m.G1
	if cC == 0 {
		goto aK
	}
	J = Z
aL:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(G == 1) != 0 {
		goto aM
	}
	ab = p
aN:
	cH = m.G1
	if cH == 0 {
		goto aO
	}
	ac = z
	ad = ab
	ae = I
aP:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(G == 2) != 0 {
		goto aQ
	}
h:
	cN = m.G1
	if cN == 0 {
		goto aR
	}
i:
	cX = m.G1
	if cX == 1 {
		L = Y
		N = l
		O = g
		P = k
		R = d
		Q = 2
		goto c
	}
	goto M
aA:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	cj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = ci
	p = cm
	aO = cj
	aP = ck
	Z = cl
	goto aB
d:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aj
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(A))) = af
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ai
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	goto i
aC:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	G = ct
	goto aD
aE:
	cv = m.G0
	aQ = cv - 16
	m.G0 = aQ
	m.StepsLeft = b - 1
	cw = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aa = base.B2i32(cx&-3 == 0)
	e = aQ
	goto aF
aG:
	if aa != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	H = e + 8
	goto aH
aI:
	m.StepsLeft = b - 1
	cA = Fn7181(m, H)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		af = z
		ag = p
		ah = H
		ai = Z
		aj = 0
		goto d
	}
	I = cA
	goto aJ
aK:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = cD
	goto aL
aM:
	m.StepsLeft = b - 1
	cF = Fn2352(m, 0, I, J, z, p)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cG = m.G1
	if cG == aS {
		af = z
		ag = p
		ah = I
		ai = J
		aj = aS
		goto d
	}
	ab = cF
	goto aN
aO:
	cI = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	cJ = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = cI
	ad = cJ
	ae = e + 12
	goto aP
aQ:
	aT = 1
	m.StepsLeft = b - 1
	cL = Fn7065(m, ac, ad, aT, ae)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == aT {
		af = ac
		ag = ad
		ah = ae
		ai = J
		aj = 2
		goto d
	}
	goto h
aR:
	m.G0 = e + 16
	goto i
N:
	aV = ak
	goto Q
O:
	aU = 6
	goto P
z:
	m.StepsLeft = b
	return al
A:
	aW = 1
	m.StepsLeft = b - 1
	Fn6954(m, K, aW, 2)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == aW {
		L = K
		N = am
		O = an
		P = ao
		R = at
		Q = 3
		goto c
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn363(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, d, s, T, U, V, W, D, X, Y, Z, aa, ab, ac, ad, E int32
	var aZ, a0, ae, af, ag, a1, ah, c, e, h, t, u, v, l, ai, F int32
	var n, a2, f, a3, a4, a5, aj, ak, a6, o, al, a7, a8, G, am, an int32
	var ao, H, a9, ap, ba, bb, bc, bd, I, be, bf, bg, bh, i, bi, aq int32
	var ar, as, at, bj, bk, J, w, au, bl, bm, av, aw, j, x, y, z int32
	var p, ax, K, q, bn, g, bo, bp, bq, ay, az, br, r, aA, bs, bt int32
	var L, aB, aC, aD, N, bu, aE, bv, bw, bx, by, O, bz, bA, bB, bC int32
	var k, bD, A, bE, bF, P, aF, aG, aH, B, aI, bG, bH, aJ, aK, aL int32
	var Q, aM, bI, bJ, aN, bK, bL, R, aO int32
	var C, aP, aQ, aR, aS, aT, aU, S, aV, aW float64
	var aX int64
	aY = m.G0
	d = aY - 32
	m.G0 = d
	s = l0 - 3
	T = d + 12
	U = d + 8
	V = d + 4
	C = base.F64_convert_i32_s(s)
	if uint32(s-538000001) < 3392967295 {
		goto c
	}
	if base.B2i32(base.F64_le(l1, C) == 0)&base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	W = s << 2
	D = W - 6884477
	if D < 0 {
		goto d
	}
	aa = 146097
	ab = base.I32_div_u_s(D, aa)
	ac = D - ab*aa
	ad = ab
e:
	aX = base.I64_extend_i32_u(ac|3) * 2939745
	E = base.I32_wrap_i64(aX)
	aZ = base.B2i32(3598247879 < uint32(E))
	*(*int32)(unsafe.Add(a, uint32(T))) = base.I32_wrap_i64(int64(uint64(aX)>>32)) + ad*100 + aZ
	a0 = base.I32_div_u_s(E, int32(11758980))
	ae = a0*2141 + 197913
	af = int32(uint32(ae) >> 16)
	if 3598247879 < uint32(E) {
		goto f
	}
	ag = af
g:
	*(*int32)(unsafe.Add(a, uint32(U))) = ag
	a1 = base.I32_div_u_s(ae&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(V))) = a1 + 1
h:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = c + 1
	if base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto i
	}
	aq = c * 1461
	ar = 2
	if c < 0 {
		goto j
	}
	as = int32(uint32(aq) >> (uint(ar) % 32))
k:
	if c < 0 {
		goto l
	}
	bk = base.I32_div_u_s(c, int32(100))
	J = bk
m:
	w = as - J + J>>2 + 1721426
n:
	au = w + 3
	if w <= -4 {
		goto o
	}
	bm = base.I32_rem_u_s(au, int32(7))
	av = bm
p:
	aw = au - av
	if l0 < aw {
		goto q
	}
	aK = aw
	aL = e
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL
	Q = l0 - aK
	if Q < 0 {
		goto s
	}
	bJ = base.I32_div_u_s(Q, int32(7))
	aN = bJ
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aN + 1
	if l0 <= -2 {
		goto u
	}
	bL = base.I32_rem_u_s(l0+1, int32(7))
	R = bL
v:
	if R != 0 {
		goto w
	}
	aO = 7
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aO
	m.G0 = d + 32
	m.StepsLeft = b
	return
c:
	if base.F64_gt(l1, C) != 0 {
		goto y
	}
	aP = base.F64_floor(base.F64_div(base.F64_add(C, float64(-1.86721625e+06)), float64(36524.25)))
	aQ = base.F64_sub(base.F64_add(aP, base.F64_convert_i32_s(s+1)), base.F64_floor(base.F64_mul(aP, float64(0.25))))
z:
	aR = base.F64_add(aQ, float64(1524))
	aS = float64(365.25)
	aT = base.F64_floor(base.F64_div(base.F64_add(aR, float64(-122.1)), aS))
	aU = base.F64_sub(aR, base.F64_floor(base.F64_mul(aT, aS)))
	S = base.F64_floor(base.F64_div(aU, float64(30.6001)))
	ah = base.F64_le(S, float64(13))
	if ah != 0 {
		goto A
	}
	aV = float64(-4715)
B:
	*(*int32)(unsafe.Add(a, uint32(T))) = base.I32_trunc_sat_f64_s(base.F64_add(aT, aV))
	if ah != 0 {
		goto C
	}
	aW = float64(-13)
D:
	*(*int32)(unsafe.Add(a, uint32(U))) = base.I32_trunc_sat_f64_s(base.F64_add(S, aW))
	*(*int32)(unsafe.Add(a, uint32(V))) = base.I32_trunc_sat_f64_s(base.F64_sub(aU, base.F64_floor(base.F64_mul(S, float64(30.6001)))))
	goto h
d:
	X = 6884476 - W
	Y = 146097
	Z = base.I32_div_u_s(X, Y)
	ac = Z*Y - X + 146096
	ad = Z ^ -1
	goto e
f:
	ag = af - 12
	goto g
y:
	aQ = C
	goto z
A:
	aV = float64(-4716)
	goto B
C:
	aW = float64(-1)
	goto D
i:
	h = 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	u = d + 28
	v = d + 24
	l = d + 20
	ai = 16
	F = d + ai
	n = 0
	a2 = m.G0
	f = a2 - ai
	m.G0 = f
	if h < 0 {
		goto F
	}
	I = h
G:
	m.StepsLeft = b - 1
	Fn367(m, e, t, I, l1, l, F)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn361(m, be, l1, f+4, u, v)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bf != e {
		i = n
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if bg != t {
		i = n
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	i = base.B2i32(bh == I)
a:
	m.G0 = f + 16
	if i == 0 {
		goto H
	}
I:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = bi
	goto n
J:
	i = n
	goto a
F:
	if base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto K
	}
	a3 = base.I32_rem_s(e, int32(100))
	if e&3 == 0 {
		goto L
	}
M:
	if e < 0 {
		goto N
	}
	a5 = base.I32_rem_u_s(e, int32(400))
	aj = a5
O:
	ak = base.B2i32(aj == 0)
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(ak*52)+uint32(_consts[5])))
	o = e - 1
	if o < 0 {
		goto Q
	}
	a8 = base.I32_div_u_s(o, int32(100))
	G = a8
R:
	am = o * 1461
	an = 2
	if o < 0 {
		goto S
	}
	ao = int32(uint32(am) >> (uint(an) % 32))
T:
	*(*int32)(unsafe.Add(a, uint32(l))) = a6 + (306 + ao) - G + G>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
U:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn361(m, h+ba+1, l1, f+4, u, v)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bb != e {
		i = n
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if bc != t {
		i = n
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	I = bd
	goto G
K:
	H = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a9 = Fn382(m, e, t, H^31, l1, f+12, f+8, l, F)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		goto U
	}
	ap = H + 1
	if ap != 30 {
		H = ap
		goto V
	}
	goto J
L:
	if a3 != 0 {
		ak = 1
		goto P
	}
	goto M
N:
	a4 = base.I32_rem_u_s(e^-1, int32(400))
	aj = 399 - a4
	goto O
Q:
	al = -1
	a7 = base.I32_div_u_s(o^al, int32(100))
	G = a7 ^ al
	goto R
S:
	ao = am >> (uint(an) % 32)
	goto T
H:
	if h != 30 {
		h = h + 1
		goto E
	}
	goto I
j:
	as = aq >> (uint(ar) % 32)
	goto k
l:
	at = -1
	bj = base.I32_div_u_s(c^at, int32(100))
	J = bj ^ at
	goto m
o:
	bl = base.I32_rem_u_s(-4-w, int32(7))
	av = 6 - bl
	goto p
q:
	if base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto W
	}
	A = c - 1
	if A < 0 {
		goto X
	}
	bF = base.I32_div_u_s(A, int32(100))
	P = bF
Y:
	aF = A * 1461
	aG = 2
	if A < 0 {
		goto Z
	}
	aH = int32(uint32(aF) >> (uint(aG) % 32))
aa:
	B = aH - P + P>>2 + 1721426
ab:
	aI = B + 3
	if B <= -4 {
		goto ac
	}
	bH = base.I32_rem_u_s(aI, int32(7))
	aJ = bH
ad:
	aK = aI - aJ
	aL = c
	goto r
W:
	j = 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 1
	y = d + 28
	z = d + 24
	p = d + 20
	ax = 16
	K = d + ax
	q = 0
	bn = m.G0
	g = bn - ax
	m.G0 = g
	if j < 0 {
		goto af
	}
	O = j
ag:
	m.StepsLeft = b - 1
	Fn367(m, c, x, O, l1, p, K)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn361(m, bz, l1, g+4, y, z)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bA != c {
		k = q
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if bB != x {
		k = q
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	k = base.B2i32(bC == O)
b:
	m.G0 = g + 16
	if k == 0 {
		goto ah
	}
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	B = bD
	goto ab
aj:
	k = q
	goto b
af:
	if base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto ak
	}
	bo = base.I32_rem_s(c, int32(100))
	if c&3 == 0 {
		goto al
	}
am:
	if c < 0 {
		goto an
	}
	bq = base.I32_rem_u_s(c, int32(400))
	ay = bq
ao:
	az = base.B2i32(ay == 0)
ap:
	br = *(*int32)(unsafe.Add(a, uint32(az*52)+uint32(_consts[5])))
	r = c - 1
	if r < 0 {
		goto aq
	}
	bt = base.I32_div_u_s(r, int32(100))
	L = bt
ar:
	aB = r * 1461
	aC = 2
	if r < 0 {
		goto as
	}
	aD = int32(uint32(aB) >> (uint(aC) % 32))
at:
	*(*int32)(unsafe.Add(a, uint32(p))) = br + (306 + aD) - L + L>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
au:
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn361(m, j+bv+1, l1, g+4, y, z)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bw != c {
		k = q
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if bx != x {
		k = q
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	O = by
	goto ag
ak:
	N = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bu = Fn382(m, c, x, N^31, l1, g+12, g+8, p, K)
	a = m.M
	b = m.StepsLeft
	if bu != 0 {
		goto au
	}
	aE = N + 1
	if aE != 30 {
		N = aE
		goto av
	}
	goto aj
al:
	if bo != 0 {
		az = 1
		goto ap
	}
	goto am
an:
	bp = base.I32_rem_u_s(c^-1, int32(400))
	ay = 399 - bp
	goto ao
aq:
	aA = -1
	bs = base.I32_div_u_s(r^aA, int32(100))
	L = bs ^ aA
	goto ar
as:
	aD = aB >> (uint(aC) % 32)
	goto at
ah:
	if j != 30 {
		j = j + 1
		goto ae
	}
	goto ai
X:
	bE = base.I32_div_u_s(0-c, int32(100))
	P = bE ^ -1
	goto Y
Z:
	aH = aF >> (uint(aG) % 32)
	goto aa
ac:
	bG = base.I32_rem_u_s(-4-B, int32(7))
	aJ = 6 - bG
	goto ad
s:
	aM = -1
	bI = base.I32_div_u_s(Q^aM, int32(7))
	aN = bI ^ aM
	goto t
u:
	bK = base.I32_rem_u_s(-2-l0, int32(7))
	R = 6 - bK
	goto v
w:
	aO = R
	goto x
}
func Fn574(m *base.Module, l0 int32) int32 {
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
		l = 18652948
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
	L = 18654428
R:
	l = L
	goto b
P:
	l = 18652944
	goto b
O:
	l = 18652940
	goto b
Q:
	L = 18652876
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
	av = Fn580(m, z)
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
	if B == 17176000 {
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
	Fn2371(m, A, 17176000)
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
	Fn2372(m, c, 16785781)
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
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	J = aP
	goto G
H:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16927100, 0)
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
func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, p, f, q, k, r, s, g, t, l, u, n, v, w, x, o int32
	var y, d, h, i, j, b int32
	var e int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((c-65)&255) <= 25 {
		goto f
	}
	if uint32((c-97)&255) <= 25 {
		goto g
	}
	n = c & 240
	switch n - 208 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto c
	case 16:
		goto i
	default:
	}
	if n != 192 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = v + 32
b:
	h = d
	i = 1
	j = 8
d:
	*(*int32)(unsafe.Add(a, uint32(j+l3))) = h
	b = i
a:
	return b
e:
	h = 223
	i = 2
	j = 28
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = p + 32
	f = 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q != 83 {
		b = f
		goto a
	}
	k = l1 + 1
	if uint32(l2) <= uint32(k) {
		b = f
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r|32 != 115 {
		b = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = 4294967298
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = s - 32
	g = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t != 115 {
		b = g
		goto a
	}
	l = l1 + 1
	if uint32(l2) <= uint32(l) {
		b = g
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u|32 != 115 {
		b = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = 4294967298
	goto e
c:
	o = 0
	if uint32(c) < 240 {
		b = o
		goto a
	}
	switch c - 247 {
	case 0, 8:
		b = o
		goto a
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = y - 32
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = x - 32
	goto b
h:
	switch c - 215 {
	case 0:
		b = 0
		goto a
	default:
	case 8:
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = w + 32
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+68)) = 83
	e = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3)+60)) = e
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l3)+28)) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 493921239155
	*(*int64)(unsafe.Add(a, uint32(l3))) = e
	h = 115
	i = 4
	j = 72
	goto d
}
func Fn769(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ab, ac, ad, ae, af, u, ag, ah, ai, c, A, B, aj, ak, al int32
	var am, an, ao, ap, i, aq, v, ar, C, k, e, D, E, as, at, au int32
	var av, aw, F, G, ax, ay, az, H, d, aA, I, l, J, K, L, n int32
	var N, O, P, o, Q, R, S, p, f, aB, aC, w, j, aD, T, aE int32
	var aF, aG, U, aH, x, V, y, g, aI, aJ, aK, W, q, X, Y, aL int32
	var aM, aN, Z, aa, aO, aP, aQ, r, s, t, aR, aS, aT, aU, aV, aW int32
	var z, aX, aY, aZ int32
	h = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	c = l0
	A = h
	B = h
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	i = h
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	k = A
	e = B
	D = h
	E = h
i:
	as = m.G1
	if as == 0 {
		goto j
	}
k:
	aw = m.G1
	F = 0
	if base.B2i32(aw == F)|base.B2i32(i == F) != 0 {
		goto l
	}
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
	H = e
o:
	d = H
b:
	aA = m.G1
	if aA == 0 {
		goto p
	}
	p = k
	f = d
q:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	j = p
s:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	U = j
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	V = U
y:
	y = V
	g = f
c:
	aI = m.G1
	aJ = m.G1
	if aJ != 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+88))
	W = int32(uint32(aK) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = W
	q = W
	X = base.B2i32(g&256 == 0)
A:
	if X != 0 {
		goto B
	}
	Y = 1
C:
	if Y != 0 {
		goto D
	}
E:
	aN = m.G1
	if aN == 0 {
		goto F
	}
	Z = q
	aa = g
G:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
I:
	aQ = m.G1
	if aQ == 0 {
		goto J
	}
	m.StepsLeft = b
	return
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c = ag
	A = ai
	B = ah
	goto e
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = t
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = r
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 12
	m.StepsLeft = b
	return
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	i = ap
	goto g
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+12))
	C = *(*int32)(unsafe.Add(a, uint32(v)+8))
	k = ar
	e = v
	D = base.B2i32(C == 0)
	E = C
	goto i
j:
	if D != 0 {
		d = e
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(E)+4))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if at == av {
		d = e
		goto b
	}
	goto k
l:
	G = 0
	m.StepsLeft = b - 1
	Fn4696(m, c, 16800816, G)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		r = k
		s = e
		t = G
		goto a
	}
	goto m
n:
	az = *(*int32)(unsafe.Add(a, uint32(c)+128))
	H = az
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 <= uint32(I) {
		goto K
	}
L:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(L) {
		goto M
	}
N:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 2 <= uint32(P) {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn2967(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = k
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	p = S & 16384
	f = S
	goto q
K:
	l = I
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if K != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn2967(m, l)
	a = m.M
	b = m.StepsLeft
	if 1 < uint32(J) {
		l = J
		goto Q
	}
	goto L
R:
	m.StepsLeft = b - 1
	Fn2967(m, K)
	a = m.M
	b = m.StepsLeft
	goto S
M:
	n = L
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if O != 0 {
		goto U
	}
V:
	m.StepsLeft = b - 1
	Fn2967(m, n)
	a = m.M
	b = m.StepsLeft
	if 1 < uint32(N) {
		n = N
		goto T
	}
	goto N
U:
	m.StepsLeft = b - 1
	Fn2967(m, O)
	a = m.M
	b = m.StepsLeft
	goto V
O:
	o = P
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R != 0 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn2967(m, o)
	a = m.M
	b = m.StepsLeft
	if 1 < uint32(Q) {
		o = Q
		goto W
	}
	goto P
X:
	m.StepsLeft = b - 1
	Fn2967(m, R)
	a = m.M
	b = m.StepsLeft
	goto Y
r:
	if p != 0 {
		U = p
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+92))
	w = int32(uint32(aC) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w
	if f&256 == 0 {
		y = w
		g = f
		goto c
	}
	j = w
	goto s
t:
	m.StepsLeft = b - 1
	Fn4558(m, c, j, 16933859, 697)
	a = m.M
	b = m.StepsLeft
	T = 1
	aE = m.G1
	if aE == T {
		r = j
		s = f
		t = T
		goto a
	}
	goto u
v:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	y = j
	g = aG
	goto c
x:
	x = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if x != 0 {
		Z = x
		aa = f
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 2
	V = x
	goto y
z:
	q = y
	X = g
	goto A
B:
	Y = aI
	goto C
D:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(i == 2) != 0 {
		goto Z
	}
aa:
	goto E
Z:
	m.StepsLeft = b - 1
	Fn4558(m, c, q, 16933877, 15478)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		r = q
		s = g
		t = 2
		goto a
	}
	goto aa
F:
	m.StepsLeft = b
	return
H:
	m.StepsLeft = b - 1
	Fn2365(m, 16833128, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		r = Z
		s = aa
		t = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, E, F, G, H, I, d, J, K, L, N, O, P, Q, R, c int32
	var h, l, i, t, u, v, w, S, T, U, V, W, X, Y, x, Z int32
	var p, aa, ab, y, ac, ad, ae, af, ag, ah, n, q, j, o, r, ai int32
	var z, aj, ak, b, al, A, am, s, an, B, C, ao, ap, aq, ar, as int32
	var at, au, e, av, aw, ax int32
	var D, ay, az, k int64
	g = 0
	E = m.G1
	if E == 2 {
		goto a
	}
	c = l0
	h = l1
	l = l2
	i = l3
	t = g
	u = g
	v = g
	w = g
b:
	S = m.G1
	if S == 2 {
		goto c
	}
	x = g
d:
	Z = m.G1
	if Z != 0 {
		goto e
	}
	p = base.B2i32(0 < l)
f:
	aa = m.G1
	if p|aa == 0 {
		goto g
	}
	y = p
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	n = h
	q = t
	j = y
	o = v
	r = w
j:
	ai = m.G1
	z = 0
	if base.B2i32(ai == z)|base.B2i32(x == z) != 0 {
		goto k
	}
	b = n
l:
	al = m.G1
	if al == 0 {
		goto m
	}
n:
	s = b
o:
	an = m.G1
	if an == 0 {
		goto p
	}
q:
	C = s
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 32
	I = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	R = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c = J
	h = K
	l = L
	i = N
	t = R
	u = O
	v = P
	w = Q
	goto b
t:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = q
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 32
	m.StepsLeft = f
	return 0
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	x = Y
	goto d
e:
	p = u
	goto f
g:
	ab = base.B2i32(i == 0)
	if i == 0 {
		C = h
		goto r
	}
	y = ab
	goto h
i:
	if h != 0 {
		s = h
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+40))
	af = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+204))
	n = ah
	q = ae
	j = ag
	o = af
	r = ad
	goto j
k:
	m.StepsLeft = f - 1
	aj = Fn4221(m, n, 71, 68)
	a = m.M
	f = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto t
	}
	b = aj
	goto l
m:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = D
	*(*int64)(unsafe.Add(a, uint32(b+12))) = D
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 18176
	ay = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = az
	A = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = A + 1
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = am&32767 | j<<15
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q - o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r - o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	goto n
p:
	if i != 0 {
		goto u
	}
	B = l
v:
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = B
	goto q
u:
	B = 1
	goto v
s:
	m.StepsLeft = f
	return C
}
func Fn877(m *base.Module, l0 int32, l1 int32) {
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
	y = 16817558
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
	a6 = Fn5802(m, y, n)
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
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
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
	bd = Fn6292(m, 16814462, 13)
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
	*(*int32)(unsafe.Add(a, _consts[9])) = J
	goto ae
W:
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	goto X
Y:
	aj = 1
	m.StepsLeft = b - 1
	bi = Fn6978(m, B, K, aj, o)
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
	Fn4696(m, d, 16934186, e)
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
	bI = Fn2965(m, r, R, 4, h)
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
func Fn896(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, K, L, N, O, P, g, Q, R, S, T, U, c, h, x, y int32
	var z, V, W, X, Y, Z, aa, ab, A, ac, ad, B, C, r, e, n int32
	var ae, s, t, D, u, i, E, F, af, G, v, o, j, p, ag, k int32
	var d, H, w, ah, ai, I, aj, ak, al, J, am, an, q, ao, ap, aq int32
	var ar, as, at, au, l, av, aw, ax int32
	f = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	c = l0
	h = l1
	x = f
	y = f
	z = f
f:
	V = m.G1
	if V == 2 {
		goto g
	}
	A = f
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	r = x
	e = y
	n = z
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
	k = h
	d = r
	H = f
	w = n
l:
	ah = m.G1
	if ah == 0 {
		goto m
	}
n:
	ai = m.G1
	I = 0
	if base.B2i32(ai == I)|base.B2i32(A == I) != 0 {
		goto o
	}
p:
	ak = m.G1
	if ak == 0 {
		goto q
	}
r:
	al = m.G1
	if al == 0 {
		goto s
	}
t:
	q = w
a:
	ao = m.G1
	if ao == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = Q
	h = R
	x = S
	y = U
	z = T
	goto f
v:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = e
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 20
	m.StepsLeft = b
	return 0
g:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	A = ab
	goto h
i:
	ad = m.G0
	B = ad - 16
	m.G0 = B
	C = 0
	r = base.B2i32(h <= C)
	e = B
	n = C
	goto j
k:
	if r != 0 {
		q = n
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= 0 {
		q = n
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = 0
	u = D
	i = D
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i+t))))
	if E != 9 {
		goto x
	}
	F = 8
	af = base.I32_div_s(u, F)
	G = af<<3 + F
	if h < G {
		goto c
	}
	v = G
y:
	o = i + 1
	if s <= o {
		j = o
		goto d
	}
	if v < h {
		u = v
		i = o
		goto w
	}
	j = o
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	p = s - j
	if p != 0 {
		goto z
	}
A:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = ag
	d = p
	H = base.B2i32(p < 0)
	w = j
	goto l
c:
	if i != 0 {
		j = i
		goto d
	}
	q = 0
	goto a
x:
	if E != 32 {
		goto c
	}
	v = u + 1
	goto y
z:
	base.MemoryCopy(m, t, j+t, p)
	goto A
m:
	if base.B2i32(H == 0)&base.B2i32(d <= k) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	goto n
o:
	m.StepsLeft = b - 1
	Fn2365(m, 16874817, e)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto v
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J == 0 {
		goto b
	}
	if k <= d {
		goto b
	}
	if J == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(d+am))) = uint8(an)
	goto t
u:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
}
func Fn971(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var P, b, r, s, Q, R, y, S, T, z, A, U, k, B, V, C int32
	var D, l, E, n, W, X, c, F, Y, f, i, o, t, p, j, Z int32
	var u, G, v, aa, ab, g, ac, ad, ae, af, ag, ah, ai, aj, h, q int32
	var w, x, H, ak, al, am, I, J, K, an, L, ao, d, ap, N int32
	var aq, ar, as, O, at, au, av, aw, ax, ay int64
	P = m.G0
	b = P - 80
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	s = r - 24
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(r-20)))
	if R == 0 {
		goto b
	}
	y = r - 12
	S = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 16780133
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16944918
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ar
	T = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
d:
	N = 0
e:
	m.G0 = b + 80
	m.StepsLeft = e
	return N
b:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if z != 0 {
		goto f
	}
g:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = A
	as = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = U + k
	B = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = B + k
	V = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = V - k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = l0 + 112
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if A <= base.I32_extend8_s(l) {
		n = k
		goto a
	}
	if l&224 == 192 {
		n = 2
		goto a
	}
	if l&240 == 224 {
		n = 3
		goto a
	}
	if l&248 == 240 {
		goto h
	}
	E = 0
i:
	n = E
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = n + D
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	at = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	X = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	au = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = au
	c = l0 + 148
	F = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if F == Y {
		goto j
	}
	d = F
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 40
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	av = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = ay
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ap
	N = 1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = z - 1
	goto g
h:
	E = 4
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
j:
	f = l0 + 136
	i = l0 + 144
	o = l0 + 140
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != Z {
		h = t
		q = j
		w = p
		goto c
	}
	if t != p {
		h = t
		q = j
		w = p
		goto c
	}
	u = 1
	G = (p - j) << (uint(u) % 32)
	if uint32(G) <= uint32(u) {
		goto m
	}
	v = G
n:
	if j != 0 {
		goto o
	}
	m.StepsLeft = e - 1
	ab = Fn8209(m, v)
	a = m.M
	e = m.StepsLeft
	g = ab
p:
	if g == 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g + (ac - ad)
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g + (ae - af)
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g + (ag-ah)<<1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	h = ai
	q = g
	w = aj
c:
	if h == w {
		goto r
	}
s:
	L = 1
t:
	if L == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	d = ao
	goto k
m:
	v = u
	goto n
o:
	m.StepsLeft = e - 1
	aa = Fn8212(m, j, v)
	a = m.M
	e = m.StepsLeft
	g = aa
	goto p
q:
	L = 0
	goto t
r:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if h == x {
		goto u
	}
	H = h - x
	if H != 0 {
		goto v
	}
w:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	I = al
	J = ak
	K = am
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = K - I + J
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	goto s
u:
	I = h
	J = q
	K = h
	goto x
v:
	base.MemoryCopy(m, q, x, H)
	goto w
}
func Fn1046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, as, at, au, av, aw, n, ax, ay, az, aA, aB, u, v, f, U int32
	var V, aC, aD, aE, aF, aG, aH, aI, d, aJ, aK, J, g, w, aL, W int32
	var aM, aN, c, aO, aP, o, aQ, X, aR, h, aS, aT, aU, aV, aW, p int32
	var aX, aY, aZ, a0, a1, Y, Z, aa, K, x, a2, a3, a4, a5, a6, a7 int32
	var a8, y, a9, ba, ab, bb, bc, q, z, A, bd, ac, be, ad, bf, bg int32
	var L, bh, B, bi, ae, C, bj, bk, af, bl, r, bm, ag, ah, N, O int32
	var bn, bo, bp, ai, bq, aj, br, P, Q, R, S, bs, bt, bu, bv, bw int32
	var bx, s, by, bz, bA, ak, al, bB, e, bC, D, bD, bE, bF, E, bG int32
	var bH, am, an, F, bI, bJ, bK, ao, bL, G, bM, bN, bO, H, bP, ap int32
	var bQ, aq, ar, bR, bS, T, bT, bU, bV, i, j, k, l, bW, bX, bY int32
	var bZ, b0, b1, t, b2, b3, b4 int32
	I = 0
	as = m.G1
	if as == 2 {
		goto d
	}
	u = l0
	v = l1
	f = l2
	U = I
	V = I
e:
	aC = m.G1
	if aC == 2 {
		goto f
	}
	d = I
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	g = U
	w = V
i:
	aL = m.G1
	W = 0
	if base.B2i32(aL == W)|base.B2i32(d == W) != 0 {
		goto j
	}
	c = u
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	o = v
m:
	aQ = m.G1
	if o != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	aq = o
	ar = f
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	T = c
s:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(d == 5) != 0 {
		goto t
	}
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	u = ax
	v = aB
	f = ay
	U = az
	V = aA
	goto e
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = l
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = w
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	m.StepsLeft = b
	return 0
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	d = aI
	goto g
h:
	aK = m.G0
	J = aK - 16
	m.G0 = J
	g = J
	w = J + 4
	goto i
j:
	m.StepsLeft = b - 1
	aM = Fn1067(m, f, w, u, v)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		i = u
		j = v
		k = f
		l = 0
		goto a
	}
	c = aM
	goto k
l:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = base.B2i32(aP == 0)
	goto m
n:
	X = aQ
	goto o
p:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	e = f
x:
	bC = m.G1
	if bC != 0 {
		goto y
	}
	D = g + 4
z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	E = D
B:
	bG = m.G1
	bH = m.G1
	if bH != 0 {
		goto C
	}
	am = base.B2i32(E == 2)
D:
	if am != 0 {
		goto E
	}
	an = 1
F:
	if an != 0 {
		goto G
	}
	ap = E
H:
	bQ = m.G1
	if bQ == 0 {
		goto I
	}
	aq = ap
	ar = e
	goto q
w:
	h = 0
	aS = m.G1
	if aS == 2 {
		goto J
	}
	Y = h
	Z = h
	aa = h
	K = h
	x = h
K:
	a2 = m.G1
	if a2 == 2 {
		goto L
	}
	y = h
M:
	a9 = m.G1
	if a9 == 0 {
		goto N
	}
	q = Y
	z = Z
	A = aa
O:
	bd = m.G1
	if z != 0 {
		goto P
	}
	ac = 1
Q:
	if ac != 0 {
		goto R
	}
	B = q
S:
	bi = m.G1
	if bi == 0 {
		goto T
	}
	C = z
U:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(y == 1) != 0 {
		goto V
	}
	r = B
W:
	bm = m.G1
	if bm == 0 {
		goto X
	}
	N = C
	O = x
Y:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(y == 2) != 0 {
		goto Z
	}
	ai = K
aa:
	bq = m.G1
	if bq == 0 {
		goto ab
	}
ac:
	aj = r
ad:
	br = m.G1
	if br == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = 1
	bB = m.G1
	if bB == al {
		i = c
		j = o
		k = f
		l = al
		goto a
	}
	e = ak
	goto x
J:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 20
	aW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Y = aX
	Z = aY
	aa = aZ
	K = a1
	x = a0
	goto K
b:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = S
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = K
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
	ak = 0
	goto c
L:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	y = a8
	goto M
N:
	ba = m.G0
	ab = ba - 16
	m.G0 = ab
	bb = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	bc = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	q = bb
	z = base.B2i32(bc == 0)
	A = ab
	goto O
P:
	ac = bd
	goto Q
R:
	be = m.G1
	ad = 0
	if base.B2i32(be == ad)|base.B2i32(y == ad) != 0 {
		goto af
	}
	L = q
ag:
	bh = m.G1
	if bh == 0 {
		aj = L
		goto ad
	}
	B = L
	goto S
af:
	m.StepsLeft = b - 1
	bf = Fn2815(m, q, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		P = q
		Q = z
		R = x
		S = 0
		goto b
	}
	L = bf
	goto ag
T:
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ae
	C = ae
	goto U
V:
	m.StepsLeft = b - 1
	bk = Fn2814(m, C, B, 7, 24)
	a = m.M
	b = m.StepsLeft
	af = 1
	bl = m.G1
	if bl == af {
		P = B
		Q = C
		R = x
		S = af
		goto b
	}
	r = bk
	goto W
X:
	ag = r + 20
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = r + 12
	*(*int64)(unsafe.Add(a, uint32(ah))) = 0
	N = ag
	O = ah
	goto Y
Z:
	m.StepsLeft = b - 1
	bo = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		P = r
		Q = N
		R = O
		S = 2
		goto b
	}
	ai = bo
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = ai
	goto ac
ae:
	m.G0 = A + 16
	ak = aj
	goto c
y:
	D = o
	goto z
A:
	m.StepsLeft = b - 1
	bE = Fn1068(m, D, c)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = c
		j = D
		k = e
		l = 2
		goto a
	}
	E = bE
	goto B
C:
	am = w
	goto D
E:
	an = bG
	goto F
G:
	F = E
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 3) != 0 {
		goto ai
	}
	ao = F
aj:
	bL = m.G1
	if bL != 0 {
		goto ak
	}
	G = g + 4
al:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 4) != 0 {
		goto am
	}
	H = G
an:
	bP = m.G1
	if base.B2i32(bP == 0)&base.B2i32(H != 2) != 0 {
		F = H
		goto ah
	}
	ap = H
	goto H
ai:
	m.StepsLeft = b - 1
	bJ = Fn1428(m, e, F)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		i = c
		j = F
		k = e
		l = 3
		goto a
	}
	ao = bJ
	goto aj
ak:
	G = ao
	goto al
am:
	m.StepsLeft = b - 1
	bN = Fn1068(m, G, c)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		i = c
		j = G
		k = e
		l = 4
		goto a
	}
	H = bN
	goto an
I:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
r:
	bS = *(*int32)(unsafe.Add(a, _consts[12]))
	T = bS
	goto s
t:
	m.StepsLeft = b - 1
	Fn2345(m, T, 16803388, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		i = T
		j = aq
		k = ar
		l = 5
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var E, ai, aj, ak, al, am, n, an, ao, ap, aq, ar, g, b, k, c int32
	var v, as, at, au, av, aw, ax, ay, w, az, F, aA, aB, aC, aD, aE int32
	var x, aF, aG, aH, r, y, s, aI, aJ, aK, aL, aM, aN, aO, z, aP int32
	var G, aQ, aR, t, aS, H, aT, aU, I, J, aV, aW, aX, aY, aZ, a0 int32
	var A, a1, a2, a3, K, a4, l, a5, L, N, a6, a7, O, u, f, a8 int32
	var a9, P, ba, bb, bc, bd, be, bf, e, bg, Q, bh, bi, bj, bk, bl int32
	var h, i, j, R, S, bm, bn, bo, bp, bq, br, T, bs, bt, o, p int32
	var bu, bv, bw, bx, by, bz, bA, B, bB, U, bC, V, W, bD, bE, X int32
	var bF, C, bG, bH, D, bI, bJ, Y, bK, bL, Z, aa, ab, bM, bN, bO int32
	var bP, bQ, bR, ac, bS, bT, bU, ad, bV, bW, ae, af, ag, ah, bX, bY int32
	var bZ, b0, b1, b2, q, b3, b4, b5 int32
	_ = bJ
	E = 0
	ai = m.G1
	if ai == 2 {
		goto i
	}
	g = l0
	b = l1
	k = l2
	c = l3
	v = E
j:
	as = m.G1
	if as == 2 {
		goto k
	}
	w = E
l:
	az = m.G1
	F = 0
	if base.B2i32(az == F)|base.B2i32(w == F) != 0 {
		goto m
	}
	l = v
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	R = g
	S = b
p:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(w == 1) != 0 {
		goto q
	}
r:
	bW = m.G1
	if bW == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+16))
	g = an
	b = ao
	k = ap
	c = aq
	v = ar
	goto j
e:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = ah
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ag
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
	m.StepsLeft = d
	return 0
k:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	w = ay
	goto l
m:
	aA = m.G1
	if aA == 2 {
		goto t
	}
	r = g
	y = b
	s = k
u:
	aI = m.G1
	if aI == 2 {
		goto v
	}
	z = 0
w:
	aP = m.G1
	G = 0
	if base.B2i32(aP == G)|base.B2i32(z == G) != 0 {
		goto x
	}
	t = s
y:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(z == 1) != 0 {
		goto z
	}
A:
	aU = m.G1
	if aU == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G1
	if a4 == 1 {
		ae = g
		af = b
		ag = v
		ah = 0
		goto e
	}
	l = K
	goto n
t:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	r = aF
	y = aG
	s = aH
	goto u
g:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = J
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(A))) = r
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = I
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	K = 0
	goto f
v:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	z = aO
	goto w
x:
	m.StepsLeft = d - 1
	aQ = Fn5976(m, r, y, s)
	a = m.M
	d = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		I = s
		J = 0
		goto g
	}
	t = aQ
	goto y
z:
	m.StepsLeft = d - 1
	Fn5962(m, t, r)
	a = m.M
	d = m.StepsLeft
	H = 1
	aT = m.G1
	if aT == H {
		I = t
		J = H
		goto g
	}
	goto A
B:
	K = t
	goto f
o:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if L&3145728 != 2097152 {
		i = g
		j = b
		goto a
	}
	N = g + 16
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if a6&32 != 0 {
		goto C
	}
	O = N
D:
	u = O + b
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b == 0 {
		goto c
	}
	if f == b {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 == 1 {
		goto c
	}
	if c == 0 {
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+68)))
	P = a9 & 16777215
F:
	if P != 1 {
		goto G
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if be < -64 {
		h = b
		goto b
	}
c:
	if 0-k == b {
		i = f
		j = b
		goto a
	}
	if b+k == f {
		i = f
		j = b
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bf == 1 {
		i = f
		j = b
		goto a
	}
	e = k + u
	if c == 0 {
		goto H
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+68)))
	Q = bg & 16777215
I:
	if Q != 1 {
		goto J
	}
	bl = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -65 < bl {
		i = f
		j = e
		goto a
	}
	h = e
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = L & -3145729
	i = f
	j = h
a:
	R = i
	S = j
	goto p
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(N)))
	O = a7
	goto D
E:
	P = 0
	goto F
G:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ba != 1 {
		h = b
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	if bb&1 != 0 {
		h = b
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32(bc) < 48 {
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(u-1))))
	if uint32(bd) < 48 {
		goto c
	}
	h = b
	goto b
H:
	Q = 0
	goto I
J:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bh != 1 {
		h = e
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	if bi&1 != 0 {
		h = e
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(bj) < 48 {
		i = f
		j = e
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	if 48 <= uint32(bk) {
		h = e
		goto b
	}
	i = f
	j = e
	goto a
q:
	bn = m.G1
	if bn == 2 {
		goto K
	}
	o = l
	p = c
L:
	bu = m.G1
	if bu == 2 {
		goto M
	}
	B = 0
N:
	bB = m.G1
	if p != 0 {
		goto O
	}
	U = 1
P:
	if U != 0 {
		goto Q
	}
	C = o
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	D = p
T:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(B == 1) != 0 {
		goto U
	}
V:
	bL = m.G1
	if bL == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = 1
	bV = m.G1
	if bV == ad {
		ae = R
		af = S
		ag = l
		ah = ad
		goto e
	}
	goto r
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 8
	br = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	bt = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o = bs
	p = bt
	goto L
h:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ab
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 8
	goto d
M:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	B = bA
	goto N
O:
	U = bB
	goto P
Q:
	bC = m.G1
	V = 0
	if base.B2i32(bC == V)|base.B2i32(B == V) != 0 {
		goto W
	}
	X = o
X:
	bF = m.G1
	if bF == 0 {
		goto d
	}
	C = X
	goto R
W:
	W = 0
	m.StepsLeft = d - 1
	bD = Fn1948(m, o, W)
	a = m.M
	d = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		Z = o
		aa = p
		ab = W
		goto h
	}
	X = bD
	goto X
S:
	bH = *(*int32)(unsafe.Add(a, uint32(p+68)))
	D = bH & 16777215
	goto T
U:
	m.StepsLeft = d - 1
	bJ = Fn1948(m, C, D)
	a = m.M
	d = m.StepsLeft
	Y = 1
	bK = m.G1
	if bK == Y {
		Z = C
		aa = D
		ab = Y
		goto h
	}
	goto V
s:
	m.StepsLeft = d
	return l
}
func Fn1232(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1378(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ar, as, at, au, av, s, aw, ax, ay, c, J, K, az, aA, aB int32
	var aC, aD, aE, aF, f, aG, aH, e, L, N, O, aI, P, t, Q, aJ int32
	var aK, aL, R, S, i, d, aM, T, aN, U, u, aO, aP, aQ, aR, aS int32
	var g, aT, aU, aV, aW, aX, aY, v, w, x, q, V, W, aZ, a0, a1 int32
	var a2, a3, a4, a5, X, a6, a7, y, Y, z, A, a8, Z, a9, ba, aa int32
	var bb, bc, bd, be, bf, bg, bh, h, bi, bj, bk, ab, bl, ac, bm, ad int32
	var bn, ae, B, bo, af, bp, bq, br, ag, C, bs, bt, bu, D, bv, bw int32
	var r, bx, by, bz, ah, E, bA, F, bB, bC, bD, bE, bF, ai, bG, bH int32
	var j, aj, bI, bJ, bK, bL, bM, bN, bO, G, bP, bQ, ak, k, al, bR int32
	var bS, am, bT, bU, bV, bW, H, bX, an, bY, bZ, ao, ap, b0, b1, b2 int32
	var b3, b4, b5, aq, b6, b7, b8, b9, ca, l, n, o, cb, cc, cd, ce int32
	var cf, cg, I, ch, ci, cj int32
	p = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	c = l0
	J = p
	K = p
e:
	az = m.G1
	if az == 2 {
		goto f
	}
	f = p
g:
	aG = m.G1
	if aG == 0 {
		goto h
	}
	i = J
	d = K
i:
	aM = m.G1
	if i != 0 {
		goto j
	}
	T = 1
k:
	if T != 0 {
		goto l
	}
	D = i
m:
	bv = m.G1
	if bv == 0 {
		goto n
	}
	r = c
o:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 3) != 0 {
		goto p
	}
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	ah = r
	E = D
s:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 4) != 0 {
		goto t
	}
u:
	ca = m.G1
	if ca == 0 {
		goto v
	}
	m.StepsLeft = b
	return
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 12
	av = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = aw
	J = ay
	K = ax
	goto e
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = o
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = n
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 12
	m.StepsLeft = b
	return
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	f = aF
	goto g
h:
	aH = m.G0
	e = aH - 32
	m.G0 = e
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = L | 8
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	O = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 4
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16976656
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	if L&16 == O {
		goto w
	}
	R = N
	S = p
x:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = S
	i = R & 64
	d = e
	goto i
w:
	aI = m.G0
	P = 16
	t = aI - P
	m.G0 = t
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Q
	aJ = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	m.StepsLeft = b - 1
	aK = Fn6941(m, aJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + P
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aL
	S = base.B2i32(base.B2i32(aK != 0) != 0)
	goto x
j:
	T = aM
	goto k
l:
	aN = m.G1
	U = 0
	if base.B2i32(aN == U)|base.B2i32(f == U) != 0 {
		goto y
	}
	ac = i
z:
	bm = m.G1
	if bm == 0 {
		goto A
	}
	B = ac
B:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
D:
	bq = m.G1
	if bq == 0 {
		goto E
	}
	C = B
F:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
H:
	bu = m.G1
	if bu == 0 {
		goto I
	}
	D = C
	goto m
y:
	u = 0
	aO = m.G1
	if aO == 2 {
		goto J
	}
	v = 906
	w = d
	x = 907
	q = d
	V = u
	W = u
K:
	aZ = m.G1
	if aZ == 2 {
		goto L
	}
	X = u
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
	z = V
	A = W
O:
	a8 = m.G1
	Z = 0
	if base.B2i32(a8 == Z)|base.B2i32(X == Z) != 0 {
		goto P
	}
	aa = q
Q:
	bb = m.G1
	if bb == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bl = m.G1
	if bl == 1 {
		l = c
		n = i
		o = 0
		goto a
	}
	ac = ab
	goto z
J:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	v = aT
	w = aU
	x = aV
	q = aW
	V = aY
	W = aX
	goto K
S:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 24
	ab = 0
	goto b
L:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	X = a5
	goto M
N:
	a7 = m.G0
	y = a7 - 16
	m.G0 = y
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Y
	z = Y
	A = y
	goto O
P:
	m.StepsLeft = b - 1
	a9 = Fn2501(m, z, v, w, x, q)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto S
	}
	aa = a9
	goto Q
R:
	m.G0 = A + 16
	ab = aa
	goto b
A:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ad != 0 {
		ah = c
		E = ad
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	B = ae
	goto B
C:
	m.StepsLeft = b - 1
	Fn1356(m, c, d, 8)
	a = m.M
	b = m.StepsLeft
	af = 1
	bp = m.G1
	if bp == af {
		l = c
		n = B
		o = af
		goto a
	}
	goto D
E:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = br | 512
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	C = ag
	goto F
G:
	m.StepsLeft = b - 1
	Fn1342(m, c)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		l = c
		n = C
		o = 2
		goto a
	}
	goto H
I:
	m.G0 = d + 32
	m.StepsLeft = b
	return
n:
	bw = *(*int32)(unsafe.Add(a, _consts[13]))
	r = bw
	goto o
p:
	m.StepsLeft = b - 1
	Fn2345(m, r, 16798448, 0)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		l = r
		n = D
		o = 3
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	F = 0
	bB = m.G1
	if bB == 2 {
		goto T
	}
	j = E
	aj = F
U:
	bI = m.G1
	if bI == 2 {
		goto V
	}
	G = F
W:
	bP = m.G1
	if bP == 0 {
		goto X
	}
	k = aj
	al = F
Y:
	bR = m.G1
	if bR == 0 {
		goto Z
	}
aa:
	bS = m.G1
	am = 0
	if base.B2i32(bS == am)|base.B2i32(G == am) != 0 {
		goto ab
	}
ac:
	bU = m.G1
	if bU == 0 {
		goto ad
	}
ae:
	bV = m.G1
	if bV == 0 {
		goto af
	}
	H = k
ag:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(G == 1) != 0 {
		goto ah
	}
ai:
	bZ = m.G1
	if bZ == 0 {
		goto aj
	}
ak:
	b9 = m.G1
	if b9 == 1 {
		l = ah
		n = E
		o = 4
		goto a
	}
	goto u
T:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 8
	bF = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	bH = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	j = bG
	aj = bH
	goto U
c:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ap
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = j
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	goto ak
V:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	G = bO
	goto W
X:
	bQ = m.G0
	ak = bQ - 16
	m.G0 = ak
	k = ak
	al = base.B2i32(4294967287 < uint32(j-9))
	goto Y
Z:
	if al != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2365(m, 16883477, k)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		ao = k
		ap = 0
		goto c
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	bW = Fn2479(m)
	a = m.M
	b = m.StepsLeft
	H = bW
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2494(m, H, j)
	a = m.M
	b = m.StepsLeft
	an = 1
	bY = m.G1
	if bY == an {
		ao = H
		ap = an
		goto c
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aq = Fn4254(m, c)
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
	av = Fn4254(m, d)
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
	aA = Fn1439(m, f, u, t)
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
	aE = Fn1442(m, f, v)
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
	Fn6954(m, D, S, 2)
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
func Fn1454(m *base.Module, l0 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = R
	aV = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	aW = Fn6941(m, aV)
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
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = S
	aZ = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	T = Fn6958(m, aZ)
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
	a2 = Fn6298(m, n)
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
	I = 949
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
	bn = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	J = bn
	goto G
H:
	m.StepsLeft = b - 1
	bp = Fn2194(m, q, F, G, H, I, J)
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
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bJ = Fn7130(m, L, t)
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
func Fn1469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn6967(m, 16832027, 2, ao)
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
	bo = Fn7128(m, K, x, F, G, y, y, y, y)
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
	bC = Fn1615(m, g, e, E)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[6]))
	z = bJ
	goto u
v:
	m.StepsLeft = b - 1
	Fn2345(m, z, 16879535, 0)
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
	bO = *(*int32)(unsafe.Add(a, _consts[14]))
	A = bO
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, A, 16785932, 0)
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
	bT = *(*int32)(unsafe.Add(a, _consts[6]))
	V = bT
	goto G
H:
	m.StepsLeft = b - 1
	Fn2345(m, V, 16879535, 0)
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
func Fn1474(m *base.Module, l0 int32, l1 int32) int32 {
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
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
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
	a5 = Fn5993(m, d, c)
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
	bf = *(*int32)(unsafe.Add(a, _consts[16]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bB = Fn6977(m, C, o, 140, D)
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
	if bG != 2718 {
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
	bI = Fn6978(m, o, 140, V, t)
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
func Fn1520(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Q, R, S, T, U, g, V, W, X, Y, d, j, q, r, Z int32
	var aa, ab, ac, ad, ae, af, k, ag, s, ah, t, ai, h, e, aj, u int32
	var ak, al, c, am, l, an, ao, ap, v, aq, ar, w, n, o, x, as int32
	var y, z, A, B, C, D, E, at, F, au, av, p, G, H, I, aw int32
	var J, ax, K, L, N, O, P, ay, az, aA, aB, aC, aD, i, aE, aF int32
	var aG int32
	f = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	d = l0
	j = f
	q = f
	r = f
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	k = f
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	h = q
	e = r
h:
	aj = m.G1
	u = 0
	if base.B2i32(aj == u)|base.B2i32(k == u) != 0 {
		goto i
	}
	c = j
j:
	am = m.G1
	if am != 0 {
		goto k
	}
	l = base.B2i32(e <= 0)
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	D = l
	E = e
n:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
a:
	av = m.G1
	if av == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = V
	j = Y
	q = W
	r = X
	goto d
b:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = P
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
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
	k = af
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s&8192 != 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = ah
r:
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	h = ai
	e = t
	goto h
q:
	t = int32(uint32(s)>>15) & 127
	goto r
i:
	m.StepsLeft = b - 1
	ak = Fn1414(m, h, e)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		L = j
		N = h
		O = e
		P = 0
		goto b
	}
	c = ak
	goto j
k:
	l = h
	goto l
m:
	if l != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ao&32 != 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+20)))
	v = ap
t:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aq&32 != 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+20)))
	w = ar
v:
	n = v
	o = w + e<<2 - 4
	x = e + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	y = 4
	z = o - y
	A = n + y
	B = 1
	C = x - B
	if uint32(B) < uint32(C) {
		n = A
		o = z
		x = C
		goto w
	}
	D = A
	E = z
	goto n
s:
	v = d + 12
	goto t
u:
	w = c + 12
	goto v
o:
	m.StepsLeft = b - 1
	Fn2896(m, c)
	a = m.M
	b = m.StepsLeft
	F = 1
	au = m.G1
	if au == F {
		L = c
		N = D
		O = E
		P = F
		goto b
	}
	goto a
p:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	G = 8192
	H = p & G
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&G != 0 {
		goto x
	}
	if H != 0 {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+12)))
	K = ax
z:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = K
	m.StepsLeft = b
	return c
x:
	if H != 0 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+12)))
	J = aw
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = I&-4161537 | J<<15
	m.StepsLeft = b
	return c
A:
	J = int32(uint32(p)>>15) & 127
	goto B
y:
	K = int32(uint32(p)>>15) & 127
	goto z
}
func Fn1571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	F = 16780924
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
	bb = Fn7115(m, u, w, I, I)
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
	bg = Fn6300(m, w)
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
	bf = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[17])))
	J = n
	K = bf
	goto f
N:
	m.StepsLeft = b - 1
	Fn2392(m, u, F, L, d)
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
	bx = Fn1416(m, N, f)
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
	Fn1480(m, p, y, z, Q, P, O)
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
func Fn1574(m *base.Module, l0 int32) int32 {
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
	aE = Fn7129(m, n)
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
	Fn1426(m, i, g, n)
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
func Fn1576(m *base.Module, l0 int32) int32 {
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
	aE = Fn7129(m, n)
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
	Fn1426(m, i, g, n)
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
func Fn1585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aR = Fn4254(m, i)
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
	bc = *(*int32)(unsafe.Add(a, _consts[18]))
	w = bc
	x = ac ^ j - ac
	goto S
T:
	F = 1
	m.StepsLeft = b - 1
	be = Fn1604(m, w, F, F)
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
	bv = Fn4303(m, k, y)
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
	bP = *(*int32)(unsafe.Add(a, _consts[18]))
	A = bP
	B = ap ^ o - ap
	goto ag
ah:
	L = 1
	m.StepsLeft = b - 1
	bR = Fn1604(m, A, L, L)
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
	b6 = Fn4303(m, n, P)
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
func Fn1605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, av, aw, ax, ay, az, Q, aA, aB, R, j, aC, aD, aE, aF, aG int32
	var aH, aI, S, aJ, aK, T, z, U, aL, V, aM, A, aN, W, aO, aP int32
	var aQ, aR, aS, X, aT, aU, d, B, aV, aW, aX, aY, aZ, a0, a1, e int32
	var a2, a3, C, k, D, a4, a5, E, a6, a7, f, a8, Y, F, Z, aa int32
	var g, a9, ab, ac, ba, bb, l, bc, c, h, ad, bd, ae, be, af, G int32
	var bf, bg, bh, bi, bj, H, bk, bl, bm, i, n, ag, bn, bo, bp, bq int32
	var br, bs, bt, o, bu, bv, I, p, bw, ah, bx, by, q, bz, bA, r int32
	var bB, bC, ai, bD, J, bE, aj, bF, bG, K, L, N, O, bH, bI, bJ int32
	var bK, bL, bM, P, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, s, b0, b1, b2, b3, b4, b5, b6, b7, ak, al, b8, b9, am, ca int32
	var cb, cc, cd, ce, cf, an, cg, ch, ci, cj, ck, ao, ap, cl, t, cm int32
	var cn, co, u, cp, cq, cr, aq, cs, v, w, x, ct, cu, cv, cw, cx int32
	var cy, ar, cz, cA, cB, as, cC, at, cD, cE, cF, cG, cH, cI, cJ, au int32
	var cK, cL, cM int32
	var cN, cO int64
	y = 0
	av = m.G1
	if av == 2 {
		goto g
	}
	R = l0
	j = l1
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	S = y
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	A = R
l:
	aN = m.G1
	W = 0
	if base.B2i32(aN == W)|base.B2i32(S == W) != 0 {
		goto m
	}
	at = j
n:
	cD = m.G1
	if cD == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = aA
	j = aB
	goto h
p:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(au))) = A
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = j
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	m.StepsLeft = b
	return 0
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	S = aI
	goto j
k:
	aK = m.G0
	T = 16
	z = aK - T
	m.G0 = z
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = U
	aL = *(*int32)(unsafe.Add(a, uint32(U+8)))
	V = *(*int32)(unsafe.Add(a, uint32(aL+T)))
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aM | 4096
	A = z
	goto l
m:
	aO = m.G1
	if aO == 2 {
		goto q
	}
	d = j
	B = y
r:
	aV = m.G1
	if aV == 2 {
		goto s
	}
	e = y
t:
	a2 = m.G1
	if a2 != 0 {
		goto u
	}
	a3 = m.G0
	C = a3 - 16
	m.G0 = C
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	D = *(*int32)(unsafe.Add(a, uint32(k+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(D+44)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if a5&128 == 0 {
		goto v
	}
	E = 2
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	a7 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	f = D + 72
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a6+a7<<(uint(E)%32)) <= uint32(f-16) {
		c = E
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if Y&128 != 0 {
		goto x
	}
	F = f - 16
y:
	if F == 0 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(F+8)))
	m.StepsLeft = b - 1
	aa = Fn4021(m, Z)
	a = m.M
	b = m.StepsLeft
	if aa&-3 != 0 {
		c = aa
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn4020(m, Z)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, _consts[19]))
	if g == a9 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ab < 10 {
		goto d
	}
	ac = g + 16
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ba&32 != 0 {
		goto B
	}
	l = ac
C:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l+ab-1))))
	if bc != 41 {
		goto d
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l)))
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if cN^8386019631004280104|(cO^32) == 0 {
		c = 2
		goto a
	}
d:
	c = g
a:
	m.G0 = C + 16
	h = c
	ad = base.B2i32(c != 2)
D:
	bd = m.G1
	ae = 0
	if ad&base.B2i32(bd == ae) == ae {
		goto E
	}
F:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	t = h
H:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	u = d
J:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	aq = u
L:
	cs = m.G1
	if cs == 0 {
		as = aq
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cC = m.G1
	if cC == 1 {
		goto p
	}
	at = as
	goto n
q:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 8
	aS = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	aU = *(*int32)(unsafe.Add(a, uint32(X)+4))
	d = aT
	B = aU
	goto r
b:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = x
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = v
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = w
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 8
	as = 0
	goto e
s:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	e = a1
	goto t
u:
	h = B
	ad = B
	goto D
v:
	F = D + 28
	goto y
x:
	if Y&2048 != 0 {
		f = f + 28
		goto w
	}
	c = E
	goto a
z:
	c = 2
	goto a
A:
	c = 2
	goto a
B:
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	l = bb
	goto C
E:
	be = m.G1
	af = 0
	if base.B2i32(be == af)|base.B2i32(e == af) != 0 {
		goto M
	}
N:
	bR = m.G1
	if bR == 0 {
		goto O
	}
	goto F
M:
	G = 0
	bf = m.G1
	if bf == 2 {
		goto P
	}
	i = 16841950
	n = G
	ag = G
Q:
	bn = m.G1
	if bn == 2 {
		goto R
	}
	o = G
S:
	bu = m.G1
	if bu == 0 {
		goto T
	}
	p = ag
U:
	bw = m.G1
	ah = 0
	if base.B2i32(bw == ah)|base.B2i32(o == ah) != 0 {
		goto V
	}
	q = n
W:
	bz = m.G1
	if bz == 0 {
		goto X
	}
	r = p
Y:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(o == 1) != 0 {
		goto Z
	}
	J = i
aa:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(o == 2) != 0 {
		goto ab
	}
ac:
	bG = m.G1
	if bG == 0 {
		goto ad
	}
ae:
	bQ = m.G1
	if bQ == 1 {
		v = d
		w = h
		x = 0
		goto b
	}
	goto N
P:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 12
	bj = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	bl = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(H)+4))
	i = bk
	n = bm
	ag = bl
	goto Q
c:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = O
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(P))) = K
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	goto ae
R:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	o = bt
	goto S
T:
	bv = m.G0
	I = bv - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
	p = I
	goto U
V:
	m.StepsLeft = b - 1
	bx = Fn1966(m)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		K = i
		L = n
		N = p
		O = 0
		goto c
	}
	q = bx
	goto W
X:
	bA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = bA
	goto Y
Z:
	m.StepsLeft = b - 1
	bC = Fn5793(m, q, i, r)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bD = m.G1
	if bD == ai {
		K = i
		L = q
		N = r
		O = ai
		goto c
	}
	J = bC
	goto aa
ab:
	aj = 2
	m.StepsLeft = b - 1
	Fn2441(m, aj, J)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		K = J
		L = q
		N = r
		O = aj
		goto c
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bT = m.G1
	if bT == 2 {
		goto af
	}
	s = h
ag:
	b0 = m.G1
	b1 = m.G1
	if b1 == 2 {
		goto ah
	}
	ak = 0
ai:
	if base.B2i32(b0 == 0)|base.B2i32(ak == 0) != 0 {
		goto aj
	}
	am = s
ak:
	ca = m.G1
	if ca == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = 1
	cl = m.G1
	if cl == ap {
		v = d
		w = h
		x = ap
		goto b
	}
	t = ao
	goto H
af:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	s = bZ
	goto ag
am:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + an
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = s
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + an
	ao = 0
	goto f
ah:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ak = b7
	goto ai
aj:
	al = 1
	m.StepsLeft = b - 1
	b8 = Fn2666(m, s, al)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == al {
		goto am
	}
	am = b8
	goto ak
al:
	ao = am
	goto f
I:
	m.StepsLeft = b - 1
	cn = Fn2657(m, d, t)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		v = d
		w = t
		x = 2
		goto b
	}
	u = cn
	goto J
K:
	m.StepsLeft = b - 1
	cq = Fn4092(m, u, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		v = u
		w = t
		x = 3
		goto b
	}
	aq = cq
	goto L
o:
	m.G0 = A + 16
	m.StepsLeft = b
	return at
}
func Fn1893(m *base.Module, l0 int32) int32 {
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
	aI = *(*int32)(unsafe.Add(a, _consts[20]))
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
	a1 = Fn7002(m, k, A, B, C, V)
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
	bj = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bC = Fn7002(m, r, J, K, L, af)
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
func Fn1909(m *base.Module, l0 int32, l1 int32) int32 {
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
	bC = Fn1919(m, A)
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
		bI = *(*int32)(unsafe.Add(a, _consts[21]))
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
	D = Fn1926(m, r)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if bG != 1 {
		F = D
		goto e
	}
	m.StepsLeft = b - 1
	bH = Fn1916(m, D)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		F = D
		goto e
	}
	goto aq
ah:
	m.StepsLeft = b - 1
	Fn2345(m, E, 16795006, 0)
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
	bO = *(*int32)(unsafe.Add(a, _consts[22]))
	Z = bO
	goto al
am:
	m.StepsLeft = b - 1
	Fn2345(m, Z, 16808549, q)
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
	cm = Fn5968(m, G, ah)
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
	cB = Fn1908(m, i, aG, j)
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
	c0 = Fn4447(m, g, 5, 16845851, 3377)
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
	c5 = Fn5968(m, J, x)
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
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if c8 != 0 {
		ao = aP
		goto aZ
	}
	L = aP
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn2345(m, L, 16852035, 0)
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
	Fn2345(m, ao, 16821241, 0)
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
	ds = Fn1908(m, Q, aR, y)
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
	dA = *(*int32)(unsafe.Add(a, _consts[12]))
	as = dA
	goto R
S:
	m.StepsLeft = b - 1
	Fn2345(m, as, 16957477, c)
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
func Fn1962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Q, R, S, T, U, d, V, W, X, Y, Z, aa, ab, c, i int32
	var e, f, F, G, y, ac, ad, ae, af, ag, ah, ai, j, aj, ak, H int32
	var p, k, al, am, q, g, an, I, ao, ap, l, aq, n, ar, r, z int32
	var as, at, J, au, A, av, K, B, C, D, aw, ax, s, ay, az, aA int32
	var L, N, O, P, aB, aC, aD, E, aE, aF, aG, t, u, v, w, x int32
	var aH, aI, aJ, aK, aL, aM, h, aN, aO, aP int32
	o = 0
	Q = m.G1
	if Q == 2 {
		goto b
	}
	c = l0
	i = l1
	e = l2
	f = l3
	F = o
	G = o
	y = o
c:
	ac = m.G1
	if ac == 2 {
		goto d
	}
	j = o
e:
	aj = m.G1
	if aj == 0 {
		goto f
	}
	p = F
	k = G
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	q = p
	g = y
i:
	an = m.G1
	I = 0
	if base.B2i32(an == I)|base.B2i32(j == I) != 0 {
		goto j
	}
	l = q
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
	r = e
	z = l
m:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
	A = c
o:
	av = m.G1
	if av == 0 {
		goto p
	}
	K = A
	B = r
	C = z
	D = g
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	s = K
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	L = s
	N = B
	O = C
	P = D
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	E = L
y:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
A:
	aG = m.G1
	if aG == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 28
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = V
	i = ab
	e = W
	f = X
	F = Y
	G = Z
	y = aa
	goto c
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = x
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 28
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
	j = ai
	goto e
f:
	ak = m.G0
	H = ak - 16
	m.G0 = H
	p = base.B2i32(uint32(i) <= uint32(c))
	k = H
	goto g
h:
	if p != 0 {
		K = c
		B = e
		C = p
		D = y
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	q = am
	g = i - c
	goto i
j:
	m.StepsLeft = b - 1
	ao = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, i, f)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		t = c
		u = e
		v = q
		w = g
		x = 0
		goto a
	}
	l = ao
	goto k
l:
	if g < l {
		goto C
	}
	n = l
D:
	if n <= 0 {
		L = c
		N = e
		O = n
		P = g
		goto w
	}
	if e != 0 {
		goto E
	}
F:
	ar = *(*int32)(unsafe.Add(a, uint32(f+20)))
	r = ar
	z = n
	goto m
C:
	n = l ^ -1 + g
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	goto F
n:
	m.StepsLeft = b - 1
	at = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, i, f)
	a = m.M
	b = m.StepsLeft
	J = 1
	au = m.G1
	if au == J {
		t = c
		u = r
		v = z
		w = g
		x = J
		goto a
	}
	A = at
	goto o
p:
	m.G0 = k + 16
	m.StepsLeft = b
	return A
r:
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
	s = ax
	goto s
t:
	m.StepsLeft = b - 1
	Fn2345(m, s, 16844690, 0)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		t = s
		u = B
		v = C
		w = D
		x = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aC = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	E = aD
	goto y
z:
	m.StepsLeft = b - 1
	Fn2345(m, E, 16806805, k)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		t = E
		u = N
		v = O
		w = P
		x = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = 1310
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
	b9 = Fn2815(m, aP, 20506, 16)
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
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aS
	co = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	aT = Fn6941(m, co)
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
	A = 16878565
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
	cJ = Fn7081(m)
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
	cN = Fn7181(m, O)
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
	cS = Fn2352(m, 0, P, Q, A, l)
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
	cV = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	cW = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = cV
	al = cW
	am = c + 12
	goto ao
ap:
	a0 = 1
	m.StepsLeft = b - 1
	cY = Fn7065(m, ak, al, a0, am)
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
	du = Fn2815(m, a3, 20506, 16)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = a7
	dJ = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	m.StepsLeft = b - 1
	a8 = Fn6941(m, dJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + a6
	dK = base.B2i32(a8 != 0)
	if a8 != 0 {
		goto az
	}
	a9 = 1312
aA:
	ba = dK
	bb = a9
	goto D
az:
	a9 = 1311
	goto aA
E:
	dM = m.G0
	bc = 16
	aB = dM - bc
	m.G0 = aB
	bd = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bd
	dN = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	m.StepsLeft = b - 1
	dO = Fn6941(m, dN)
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
	dR = Fn4780(m)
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
	eh = Fn4766(m, aF, aG, bl, -1)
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
	bm = *(*int32)(unsafe.Add(a, _consts[11]))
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
	em = Fn7136(m, 4055, aJ, F, aK)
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
	Fn6954(m, aL, 0, bv)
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
func Fn2024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = 1313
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
	b9 = Fn2815(m, aP, 20506, 16)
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
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aS
	co = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	aT = Fn6941(m, co)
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
	A = 16878565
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
	cJ = Fn7081(m)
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
	cN = Fn7181(m, Q)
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
	cS = Fn2352(m, 0, R, S, A, l)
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
	cV = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	cW = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = cV
	al = cW
	am = c + 12
	goto ao
ap:
	a0 = 1
	m.StepsLeft = b - 1
	cY = Fn7065(m, ak, al, a0, am)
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
	du = Fn2815(m, a3, 20506, 16)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = a7
	dJ = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	m.StepsLeft = b - 1
	a8 = Fn6941(m, dJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + a6
	dK = base.B2i32(a8 != 0)
	if a8 != 0 {
		goto az
	}
	a9 = 1315
aA:
	ba = dK
	bb = a9
	goto D
az:
	a9 = 1314
	goto aA
E:
	dM = m.G0
	bc = 16
	aB = dM - bc
	m.G0 = aB
	bd = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bd
	dN = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	m.StepsLeft = b - 1
	dO = Fn6941(m, dN)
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
	dR = Fn4780(m)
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
	eh = Fn4766(m, aF, aG, bl, -1)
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
	bm = *(*int32)(unsafe.Add(a, _consts[11]))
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
	em = Fn7136(m, 4055, aJ, G, aK)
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
	Fn6954(m, aL, 0, bv)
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
func Fn2026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = 1319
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
	b9 = Fn2815(m, aP, 20506, 16)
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
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aS
	co = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	aT = Fn6941(m, co)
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
	A = 16878565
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
	cJ = Fn7081(m)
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
	cN = Fn7181(m, O)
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
	cS = Fn2352(m, 0, P, Q, A, l)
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
	cV = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	cW = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = cV
	al = cW
	am = c + 12
	goto ao
ap:
	a0 = 1
	m.StepsLeft = b - 1
	cY = Fn7065(m, ak, al, a0, am)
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
	du = Fn2815(m, a3, 20506, 16)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = a7
	dJ = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	m.StepsLeft = b - 1
	a8 = Fn6941(m, dJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + a6
	dK = base.B2i32(a8 != 0)
	if a8 != 0 {
		goto az
	}
	a9 = 1321
aA:
	ba = dK
	bb = a9
	goto D
az:
	a9 = 1320
	goto aA
E:
	dM = m.G0
	bc = 16
	aB = dM - bc
	m.G0 = aB
	bd = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bd
	dN = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	m.StepsLeft = b - 1
	dO = Fn6941(m, dN)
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
	dR = Fn4780(m)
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
	eh = Fn4766(m, aF, aG, bl, -1)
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
	bm = *(*int32)(unsafe.Add(a, _consts[11]))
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
	em = Fn7136(m, 4055, aJ, F, aK)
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
	Fn6954(m, aL, 0, bv)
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
func Fn2174(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aE, aF, aG, aH, aI, D, aJ, aK, aL, aM, c, f, Q, g, aN int32
	var aO, aP, aQ, aR, aS, aT, h, aU, ad, E, aV, aW, aX, aY, aZ, R int32
	var a0, a1, a2, d, p, ae, a3, a4, a5, a6, a7, a8, a9, q, ba, i int32
	var bb, bc, af, ag, j, k, ah, bd, S, ai, be, aj, bf, bg, bh, ak int32
	var bi, r, bj, al, bk, s, t, bl, am, bm, bn, an, T, U, bo, bp int32
	var F, bq, br, bs, ao, ap, aq, bt, bu, V, bv, bw, bx, G, H, I int32
	var J, by, bz, bA, bB, bC, bD, W, bE, bF, bG, bH, bI, l, bJ, bK int32
	var ar, as, X, e, n, bL, K, Y, Z, bM, at, bN, bO, aa, bP, bQ int32
	var au, bR, L, av, aw, N, O, ax, ay, bS, bT, bU, az, ab, bV, o int32
	var u, v, w, bW, bX, bY, aA, aB, aC, aD, bZ, b0, ac, b1, b2, b3 int32
	var x, y, z, A, B, b4, b5, b6, b7, b8, b9, P, ca, cb, cc int32
	C = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	c = l0
	f = C
	Q = C
	g = C
g:
	aN = m.G1
	if aN == 2 {
		goto h
	}
	h = C
i:
	aU = m.G1
	ad = 0
	if base.B2i32(aU == ad)|base.B2i32(h == ad) != 0 {
		goto j
	}
k:
	bI = m.G1
	if bI != 0 {
		goto l
	}
	l = base.B2i32(c == 0)
m:
	bJ = m.G1
	if bJ == 0 {
		goto n
	}
	X = f
	e = l
	n = g
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	Z = X
q:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	bO = m.G1
	if bO == 0 {
		goto t
	}
	aa = Z
u:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto v
	}
	au = c + 20
	if n&1 == 0 {
		goto w
	}
	L = au
x:
	if L == 0 {
		aA = L
		aB = aa
		aC = e
		aD = n
		goto y
	}
	av = 2
	aw = *(*int32)(unsafe.Add(a, uint32(L+108)))
	N = aw
	O = av
	ax = base.B2i32(aw == av)
z:
	if ax != 0 {
		goto A
	}
	ay = 1
B:
	if ay != 0 {
		goto C
	}
	ab = O
D:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	o = N
	u = ab
	v = e
	w = n
c:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	bY = m.G1
	if bY == 0 {
		goto H
	}
	aA = o
	aB = u
	aC = v
	aD = w
y:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	ac = aA
J:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
L:
	b3 = m.G1
	if b3 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	aK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = aJ
	f = aM
	Q = aK
	g = aL
	goto g
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = B
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(P))) = x
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = A
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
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
	h = aT
	goto i
j:
	E = 0
	aV = m.G1
	if aV == 2 {
		goto N
	}
	d = c
	p = E
	ae = E
O:
	a3 = m.G1
	if a3 == 2 {
		goto P
	}
	q = E
Q:
	ba = m.G1
	if ba != 0 {
		goto R
	}
	i = base.B2i32(d == 0)
S:
	bb = m.G1
	if bb == 0 {
		goto T
	}
	j = p
	k = i
	ah = E
U:
	bd = m.G1
	if bd == 0 {
		goto V
	}
W:
	be = m.G1
	aj = 0
	if base.B2i32(be == aj)|base.B2i32(q == aj) != 0 {
		goto X
	}
Y:
	bg = m.G1
	if bg == 0 {
		goto Z
	}
aa:
	bh = m.G1
	if bh == 0 {
		goto ab
	}
	s = j
	t = k
d:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(q == 1) != 0 {
		goto ac
	}
ad:
	bn = m.G1
	if bn == 0 {
		goto ae
	}
	an = d
	T = s
	U = t
af:
	bo = m.G1
	if bo == 0 {
		goto ag
	}
	F = an
ah:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(q == 2) != 0 {
		goto ai
	}
aj:
	bs = m.G1
	if bs == 0 {
		goto ak
	}
	ao = F
	ap = T
	aq = U
al:
	bt = m.G1
	if bt == 0 {
		goto am
	}
	V = ao
an:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(q == 3) != 0 {
		goto ao
	}
ap:
	bx = m.G1
	if bx == 0 {
		goto aq
	}
e:
	bH = m.G1
	if bH == 1 {
		x = c
		y = f
		z = Q
		A = g
		B = 0
		goto a
	}
	goto k
N:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 12
	aZ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	d = a0
	p = a2
	ae = a1
	goto O
b:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = J
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(W))) = G
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = H
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	goto e
P:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	q = a9
	goto Q
R:
	i = ae
	goto S
T:
	if i != 0 {
		s = p
		t = i
		goto d
	}
	if d&3 != 0 {
		s = p
		t = i
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc&31 != 12 {
		s = p
		t = i
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ag = af & -2
	j = af
	k = ag
	ah = ag
	goto U
V:
	S = ah
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 17888916 {
		goto aa
	}
	ai = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if ai != 0 {
		S = ai
		goto ar
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn2371(m, k, 17888916)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		G = d
		H = j
		I = k
		J = 0
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	ak = d + 20
	if j&1 == 0 {
		goto as
	}
	r = ak
at:
	if r == 0 {
		an = r
		T = j
		U = k
		goto af
	}
	bj = *(*int32)(unsafe.Add(a, _consts[11]))
	al = *(*int32)(unsafe.Add(a, uint32(bj+24)))
	bk = base.B2i32(al != r)
	if al != r {
		ao = bk
		ap = j
		aq = k
		goto al
	}
	goto e
as:
	bi = *(*int32)(unsafe.Add(a, uint32(ak)))
	r = bi
	goto at
ac:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16820554)
	a = m.M
	b = m.StepsLeft
	am = 1
	bm = m.G1
	if bm == am {
		G = d
		H = s
		I = t
		J = am
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bp = *(*int32)(unsafe.Add(a, _consts[23]))
	F = bp
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2345(m, F, 16820463, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		G = F
		H = T
		I = U
		J = 2
		goto b
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	bu = *(*int32)(unsafe.Add(a, _consts[12]))
	V = bu
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2345(m, V, 16824208, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		G = V
		H = ap
		I = aq
		J = 3
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	l = Q
	goto m
n:
	if l != 0 {
		o = c
		u = f
		v = l
		w = g
		goto c
	}
	if c&3 != 0 {
		o = c
		u = f
		v = l
		w = g
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if bK&31 != 12 {
		o = c
		u = f
		v = l
		w = g
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	as = ar & -2
	X = as
	e = as
	n = ar
	goto o
p:
	K = X
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 17888916 {
		aa = K
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if Y != 0 {
		K = Y
		goto au
	}
	Z = Y
	goto q
r:
	m.StepsLeft = b - 1
	Fn2371(m, e, 17888916)
	a = m.M
	b = m.StepsLeft
	at = 1
	bN = m.G1
	if bN == at {
		x = c
		y = Z
		z = e
		A = n
		B = at
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	N = c
	O = aa
	ax = e
	goto z
w:
	bR = *(*int32)(unsafe.Add(a, uint32(au)))
	L = bR
	goto x
A:
	ay = bP
	goto B
C:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(h == 2) != 0 {
		goto av
	}
	az = O
aw:
	ab = az
	goto D
av:
	m.StepsLeft = b - 1
	bT = Fn4420(m, N)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		x = N
		y = O
		z = e
		A = n
		B = 2
		goto a
	}
	az = bT
	goto aw
E:
	m.StepsLeft = b
	return ab
F:
	m.StepsLeft = b - 1
	Fn2372(m, o, 16820554)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		x = o
		y = u
		z = v
		A = w
		B = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	b0 = *(*int32)(unsafe.Add(a, _consts[23]))
	ac = b0
	goto J
K:
	m.StepsLeft = b - 1
	Fn2345(m, ac, 16820463, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		x = ac
		y = aB
		z = aC
		A = aD
		B = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2249(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ad, ae, af, ag, ah, g, ai, aj, ak, al, am, c, C, h, R int32
	var S, an, ao, ap, aq, ar, as, at, i, au, T, D, e, j, q, av int32
	var aw, U, V, E, d, f, ax, r, F, G, ay, W, az, aA, X, aB int32
	var Y, aC, s, H, t, u, aD, Z, aE, aF, aG, aH, aI, v, aJ, aK int32
	var aL, aM, I, J, K, L, aN, aO, aP, aQ, aR, aS, aT, aU, aa, ab int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, w, a4, a5, a6, ac, a7, a8 int32
	var k, l, n, a9, ba, bb, N, O, P, bc, bd, Q, be, bf, bg, x int32
	var y, z, A, B, bh, bi, bj, bk, bl, bm, o, bn, bo, bp int32
	_ = aV
	p = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	c = l0
	C = l1
	h = p
	R = p
	S = p
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	i = p
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	e = C
	j = R
	q = S
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	E = e
	d = h
	f = j
l:
	ax = m.G1
	if ax == 0 {
		goto m
	}
	G = E
n:
	ay = m.G1
	W = 0
	if base.B2i32(ay == W)|base.B2i32(i == W) != 0 {
		goto o
	}
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	X = G
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	t = X
	u = f
t:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	k = t
	l = d
	n = u
b:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
	N = k
	O = l
	P = n
c:
	bc = m.G1
	if bc == 0 {
		goto A
	}
	Q = c
B:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	bg = m.G1
	if bg == 0 {
		goto E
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
	g = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = ai
	C = aj
	h = am
	R = ak
	S = al
	goto f
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = B
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = z
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 20
	m.StepsLeft = b
	return 0
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	i = at
	goto h
i:
	T = m.G0
	D = T - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = C
	e = base.B2i32(c == 0)
	j = T
	q = D
	goto j
k:
	if e != 0 {
		k = e
		l = h
		n = j
		goto b
	}
	if c&3 != 0 {
		k = e
		l = h
		n = j
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw&31 != 12 {
		k = e
		l = h
		n = j
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = U & -2
	E = V
	d = U
	f = V
	goto l
m:
	r = E
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 17889620 {
		X = r
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if F != 0 {
		r = F
		goto F
	}
	G = F
	goto n
o:
	m.StepsLeft = b - 1
	Fn2371(m, f, 17889620)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		x = c
		y = G
		z = d
		A = f
		B = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Y = c + 20
	if d&1 == 0 {
		goto G
	}
	s = Y
H:
	if s == 0 {
		N = s
		O = d
		P = f
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if H == 10 {
		N = H
		O = d
		P = f
		goto c
	}
	t = H
	u = q + 12
	goto t
G:
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	s = aC
	goto H
u:
	Z = 2
	aE = m.G1
	if aE == Z {
		goto I
	}
	I = t
	J = 1
	K = u
	L = Z
J:
	aN = m.G1
	aO = m.G1
	if aO == 2 {
		goto K
	}
	aa = 0
L:
	if base.B2i32(aN == 0)|base.B2i32(aa == 0) != 0 {
		goto M
	}
N:
	aX = m.G1
	if aX == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = 1
	a7 = m.G1
	if a7 == ac {
		x = c
		y = t
		z = d
		A = u
		B = ac
		goto a
	}
	goto v
I:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	I = aJ
	J = aK
	K = aL
	L = aM
	goto J
O:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ab
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(w))) = I
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = L
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
	goto d
K:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aa = aU
	goto L
M:
	ab = 0
	m.StepsLeft = b - 1
	aV = Fn4774(m, I, J, K, L, ab)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto O
	}
	goto N
w:
	m.G0 = q + 16
	m.StepsLeft = b
	return c
x:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16819572)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		x = c
		y = k
		z = l
		A = n
		B = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bd = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = bd
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, Q, 16819538, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		x = Q
		y = N
		z = O
		A = P
		B = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aK, aL, aM, aN, aO, e, aP, aQ, aR, aS, aT, aU, aV, p, f int32
	var q, D, E, ac, F, aW, aX, aY, aZ, a0, a1, a2, d, a3, a4, ad int32
	var k, a5, ae, r, a6, a7, a8, a9, ba, s, bb, bc, bd, be, t, G int32
	var H, af, bf, bg, bh, bi, bj, bk, bl, ag, bm, bn, bo, I, J, bp int32
	var ah, bq, br, ai, bs, bt, bu, bv, bw, bx, by, u, bz, bA, bB, aj int32
	var bC, c, bD, bE, ak, al, bF, am, bG, bH, bI, bJ, bK, K, bL, bM int32
	var bN, L, l, N, bO, bP, bQ, bR, bS, bT, bU, O, bV, bW, v, bX int32
	var an, ao, bY, bZ, w, b0, b1, P, b2, b3, ap, b4, aq, b5, ar, as int32
	var at, b6, b7, b8, b9, ca, cb, Q, cc, cd, ce, au, av, cf, aw, cg int32
	var n, ch, ci, ax, cj, ck, cl, cm, cn, x, co, cp, cq, cr, R, S int32
	var y, ay, cs, ct, cu, cv, cw, cx, cy, az, cz, cA, T, U, cB, aA int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, z, cL, cM, cN, cO, cP, cQ int32
	var cR, A, cS, aB, cT, cU, cV, cW, cX, V, cY, cZ, c0, W, o, X int32
	var c1, c2, c3, c4, c5, c6, c7, Y, c8, c9, B, da, aC, aD, db, dc int32
	var Z, dd, de, aa, df, dg, aE, dh, di, aF, aG, aH, dj, dk, dl, dm int32
	var dn, do, ab, dp, dq, dr, ds, dt, du, dv, dw, aI, dx, dy, aJ, dz int32
	var g, h, i, dA, dB, dC, dD, dE, dF, j, dG, dH, dI int32
	_, _, _, _ = cC, cQ, dg, du
	C = 0
	aK = m.G1
	if aK == 2 {
		goto i
	}
	p = l0
	f = l1
	q = l2
	D = l3
	E = l4
	ac = C
	F = C
j:
	aW = m.G1
	if aW == 2 {
		goto k
	}
	d = C
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	k = ac
n:
	a5 = m.G1
	ae = 0
	if base.B2i32(a5 == ae)|base.B2i32(d == ae) != 0 {
		goto o
	}
	c = p
p:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto q
	}
	ak = base.B2i32(f == 0)
r:
	if ak != 0 {
		goto s
	}
	al = 1
t:
	if al != 0 {
		goto u
	}
	A = f
v:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(d == 4) != 0 {
		goto w
	}
x:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(d == 5) != 0 {
		goto y
	}
z:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 6) != 0 {
		goto A
	}
	aJ = c
B:
	dz = m.G1
	if dz == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 28
	aO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = aP
	f = aV
	q = aQ
	D = aR
	E = aS
	ac = aT
	F = aU
	goto j
a:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = i
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = F
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 28
	m.StepsLeft = b
	return 0
k:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	d = a2
	goto l
m:
	a4 = m.G0
	ad = a4 - 16
	m.G0 = ad
	k = ad
	goto n
o:
	r = 0
	a6 = m.G1
	if a6 == 2 {
		goto D
	}
	t = r
	G = r
	H = p
	af = r
E:
	bf = m.G1
	if bf == 2 {
		goto F
	}
	ag = r
G:
	bm = m.G1
	if bm == 0 {
		goto H
	}
	I = H
	J = af
I:
	bp = m.G1
	ah = 0
	if base.B2i32(bp == ah)|base.B2i32(ag == ah) != 0 {
		goto J
	}
	ai = t
K:
	bs = m.G1
	if bs == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bC = m.G1
	if bC == 1 {
		g = p
		h = f
		i = 0
		goto a
	}
	c = aj
	goto p
D:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	be = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = bb
	G = bc
	H = bd
	af = be
	goto E
M:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = J
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	aj = 0
	goto b
F:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ag = bl
	goto G
H:
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bo = Fn1915(m, H)
	a = m.M
	b = m.StepsLeft
	I = bo
	J = bn
	goto I
J:
	m.StepsLeft = b - 1
	bq = Fn5906(m, J, t, G, I)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto M
	}
	ai = bq
	goto K
L:
	aj = ai
	goto b
q:
	ak = F
	goto r
s:
	al = bD
	goto t
u:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(d == 1) != 0 {
		goto N
	}
	aw = f
O:
	cg = m.G1
	if cg != 0 {
		goto P
	}
	n = base.B2i32(q == 0)
Q:
	ch = m.G1
	if ch == 0 {
		goto R
	}
S:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(d == 2) != 0 {
		goto T
	}
c:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(d == 3) != 0 {
		goto U
	}
V:
	A = n
	goto v
N:
	am = 0
	bG = m.G1
	if bG == 2 {
		goto W
	}
	L = c
	l = f
	N = am
X:
	bO = m.G1
	if bO == 2 {
		goto Y
	}
	O = am
Z:
	bV = m.G1
	if bV == 0 {
		goto aa
	}
	v = L
ab:
	bX = m.G1
	an = 0
	if base.B2i32(bX == an)|base.B2i32(O == an) != 0 {
		goto ac
	}
ad:
	bZ = m.G1
	if bZ == 0 {
		goto ae
	}
	w = v
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
	P = N
ah:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(O == 1) != 0 {
		goto ai
	}
	aq = w
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = 1
	cf = m.G1
	if cf == av {
		g = c
		h = f
		i = av
		goto a
	}
	aw = au
	goto O
W:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = bL
	l = bM
	N = bN
	goto X
e:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = at
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = as
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	au = 0
	goto d
Y:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	O = bU
	goto Z
aa:
	if l != 0 {
		w = L
		goto af
	}
	bW = *(*int32)(unsafe.Add(a, _consts[12]))
	v = bW
	goto ab
ac:
	ao = 0
	m.StepsLeft = b - 1
	Fn2345(m, v, 16831967, ao)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		ar = v
		as = N
		at = ao
		goto e
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	b1 = Fn8202(m, l)
	a = m.M
	b = m.StepsLeft
	P = b1
	goto ah
ai:
	m.StepsLeft = b - 1
	b3 = Fn5919(m, w, l, P)
	a = m.M
	b = m.StepsLeft
	ap = 1
	b4 = m.G1
	if b4 == ap {
		ar = w
		as = P
		at = ap
		goto e
	}
	aq = b3
	goto aj
ak:
	au = aq
	goto d
P:
	n = aw
	goto Q
R:
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	goto S
T:
	ax = 0
	cj = m.G1
	if cj == 2 {
		goto al
	}
	R = c
	S = 16883264
	y = k
	ay = ax
am:
	cs = m.G1
	if cs == 2 {
		goto an
	}
	az = ax
ao:
	cz = m.G1
	if cz == 0 {
		goto ap
	}
	U = ay
aq:
	cB = m.G1
	aA = 0
	if base.B2i32(cB == aA)|base.B2i32(az == aA) != 0 {
		goto ar
	}
as:
	cE = m.G1
	if cE == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cO = m.G1
	if cO == 1 {
		g = c
		h = n
		i = 2
		goto a
	}
	goto c
al:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 16
	cn = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	cp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = co
	S = cp
	y = cq
	ay = cr
	goto am
au:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(z))) = R
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = U
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 16
	goto f
an:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	az = cy
	goto ao
ap:
	cA = m.G0
	T = cA - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = y
	U = T
	goto aq
ar:
	m.StepsLeft = b - 1
	cC = Fn5794(m, R, S, y)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto au
	}
	goto as
at:
	m.G0 = U + 16
	goto f
U:
	m.StepsLeft = b - 1
	cQ = Fn5919(m, c, 16956812, 2)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = c
		h = n
		i = 3
		goto a
	}
	goto V
w:
	aB = 0
	cT = m.G1
	if cT == 2 {
		goto av
	}
	W = c
	o = 16956643
	X = aB
aw:
	c1 = m.G1
	if c1 == 2 {
		goto ax
	}
	Y = aB
ay:
	c8 = m.G1
	if c8 == 0 {
		goto az
	}
	B = W
aA:
	da = m.G1
	aC = 0
	if base.B2i32(da == aC)|base.B2i32(Y == aC) != 0 {
		goto aB
	}
aC:
	dc = m.G1
	if dc == 0 {
		goto aD
	}
	Z = B
aE:
	dd = m.G1
	if dd == 0 {
		goto aF
	}
	aa = X
aG:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(Y == 1) != 0 {
		goto aH
	}
aI:
	di = m.G1
	if di == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ds = m.G1
	if ds == 1 {
		g = c
		h = A
		i = 4
		goto a
	}
	goto x
av:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(V)))
	cZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = cY
	o = cZ
	X = c0
	goto aw
h:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aH
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aF
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aG
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	goto g
ax:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	Y = c7
	goto ay
az:
	if o != 0 {
		Z = W
		goto aE
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[12]))
	B = c9
	goto aA
aB:
	aD = 0
	m.StepsLeft = b - 1
	Fn2345(m, B, 16831967, aD)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		aF = B
		aG = X
		aH = aD
		goto h
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	de = Fn8202(m, o)
	a = m.M
	b = m.StepsLeft
	aa = de
	goto aG
aH:
	m.StepsLeft = b - 1
	dg = Fn5919(m, Z, o, aa)
	a = m.M
	b = m.StepsLeft
	aE = 1
	dh = m.G1
	if dh == aE {
		aF = Z
		aG = aa
		aH = aE
		goto h
	}
	goto aI
y:
	m.StepsLeft = b - 1
	du = Fn5794(m, c, D, E)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		g = c
		h = A
		i = 5
		goto a
	}
	goto z
A:
	aI = 1
	m.StepsLeft = b - 1
	dx = Fn5919(m, c, 16976653, aI)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == aI {
		g = c
		h = A
		i = 6
		goto a
	}
	aJ = dx
	goto B
C:
	m.G0 = k + 16
	m.StepsLeft = b
	return aJ
}
func Fn2387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bJ = *(*int32)(unsafe.Add(a, _consts[24]))
	H = bJ
	goto w
x:
	m.StepsLeft = b - 1
	bL = Fn4421(m, H)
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
	bO = *(*int32)(unsafe.Add(a, _consts[25]))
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
	b9 = Fn2825(m, I, 12, 17890352)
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
	Fn2819(m, e, i)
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
	Fn2819(m, e, u)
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
	Fn2819(m, e, v)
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
	Fn6851(m, R)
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
	cT = Fn6854(m, R, ar, S)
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
	Fn6851(m, T)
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
	dp = Fn6854(m, T, aw, U)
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
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = aC
	dW = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	m.StepsLeft = b - 1
	dX = Fn7043(m, aC, dW+28)
	a = m.M
	b = m.StepsLeft
	F = dX
	aD = aB
	goto aN
aO:
	m.StepsLeft = b - 1
	dZ = Fn6853(m, y, 3761, V)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[26]))
	X = d3
	goto aT
aU:
	m.StepsLeft = b - 1
	d5 = Fn6853(m, y, X, k)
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
	ec = *(*int32)(unsafe.Add(a, _consts[27]))
	Y = ec
	Z = eb
	goto a0
a1:
	m.StepsLeft = b - 1
	ee = Fn4025(m, Z)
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
	eh = Fn6853(m, y, Y, aF)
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
	ev = *(*int32)(unsafe.Add(a, _consts[28]))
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
	Fn6851(m, ae)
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
	eP = Fn6854(m, ae, aH, af)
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
	e3 = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn6851(m, ag)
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
	fn = Fn6854(m, ag, aN, aO)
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
func Fn2443(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ar, as, at, au, av, v, aw, ax, ay, g, w, R, az, aA, aB int32
	var aC, aD, aE, aF, d, aG, aH, S, x, T, aI, y, U, z, aJ, aK int32
	var h, aL, V, W, aM, aN, X, aO, aP, i, e, aQ, aR, A, aS, aT int32
	var aU, aV, aW, j, aX, aY, aZ, a0, B, C, D, E, a1, a2, a3, a4 int32
	var a5, a6, a7, F, a8, Y, a9, ba, c, bb, Z, bc, bd, aa, G, be int32
	var ab, bf, bg, ac, ad, ae, bh, bi, bj, bk, bl, bm, k, bn, bo, bp int32
	var af, ag, bq, l, br, bs, n, bt, ah, bu, bv, bw, bx, by, H, bz int32
	var bA, bB, I, J, ai, bC, bD, bE, bF, bG, bH, bI, K, bJ, bK, f int32
	var bL, o, p, bM, aj, bN, bO, ak, bP, q, bQ, L, bR, bS, al, bT int32
	var am, an, bU, bV, bW, bX, bY, bZ, N, b0, b1, b2, ao, b3, O, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, P, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ap, ck, cl, cm, cn, co, cp, cq, aq, cr, cs, ct, cu, cv, cw, cx int32
	var r, s, t, cy, cz, cA, cB, cC, cD, Q, cE, cF, cG int32
	_ = aP
	u = 0
	ar = m.G1
	if ar == 2 {
		goto g
	}
	g = l0
	w = l1
	R = u
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	d = u
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	U = u
	z = R
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	h = w
n:
	aL = m.G1
	V = 0
	if base.B2i32(aL == V)|base.B2i32(d == V) != 0 {
		goto o
	}
	X = g
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	i = X
	e = h
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
t:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
	l = e
v:
	br = m.G1
	if br == 0 {
		goto w
	}
	n = i
x:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
	O = n
z:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	m.StepsLeft = b
	return
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 12
	av = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+8))
	g = aw
	w = ax
	R = ay
	goto h
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = t
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = z
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	m.StepsLeft = b
	return
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	d = aF
	goto j
k:
	aH = m.G0
	S = aH - 16
	m.G0 = S
	x = 0
	T = *(*int32)(unsafe.Add(a, _consts[30]))
	if T == x {
		y = x
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(T+168)))
	if aI != 0 {
		y = x
		goto b
	}
	y = 1
b:
	U = y
	z = S
	goto l
m:
	if U != 0 {
		i = g
		e = w
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, _consts[32]))
	h = aK
	goto n
o:
	W = 1
	m.StepsLeft = b - 1
	aM = Fn8174(m, 16971177, 34, W, h)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == W {
		r = g
		s = h
		t = 0
		goto a
	}
	X = aM
	goto p
q:
	m.StepsLeft = b - 1
	aP = Fn8020(m, 6, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = e
	goto t
u:
	A = 0
	aS = m.G1
	if aS == 2 {
		goto D
	}
	B = i
	C = e
	D = A
	E = A
E:
	a1 = m.G1
	if a1 == 2 {
		goto F
	}
	F = A
G:
	a8 = m.G1
	Y = 0
	if base.B2i32(a8 == Y)|base.B2i32(F == Y) != 0 {
		goto H
	}
	c = E
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	G = D
K:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(F == 1) != 0 {
		goto L
	}
M:
	bg = m.G1
	if bg == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = 1
	bq = m.G1
	if bq == ag {
		r = i
		s = e
		t = ag
		goto a
	}
	l = af
	goto v
D:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 16
	aW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B = aX
	C = a0
	D = aY
	E = aZ
	goto E
d:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ae
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ad
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	af = 0
	goto c
F:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	F = a7
	goto G
H:
	m.StepsLeft = b - 1
	a9 = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		ac = D
		ad = E
		ae = 0
		goto d
	}
	c = a9
	goto I
J:
	Z = c + 16
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bc&32 != 0 {
		goto O
	}
	aa = Z
P:
	G = aa
	goto K
O:
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bd
	goto P
L:
	m.StepsLeft = b - 1
	Fn5799(m, c, G, B, C)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bf = m.G1
	if bf == ab {
		ac = G
		ad = c
		ae = ab
		goto d
	}
	goto M
N:
	af = c
	goto c
w:
	bs = *(*int32)(unsafe.Add(a, _consts[31]))
	n = bs
	goto x
y:
	ah = 0
	bu = m.G1
	if bu == 2 {
		goto Q
	}
	I = n
	J = l
	ai = ah
R:
	bC = m.G1
	if bC == 2 {
		goto S
	}
	K = ah
T:
	bJ = m.G1
	if bJ == 0 {
		goto U
	}
	o = J
	p = ai
V:
	bM = m.G1
	aj = 0
	if base.B2i32(bM == aj)|base.B2i32(K == aj) != 0 {
		goto W
	}
	ak = o
X:
	bP = m.G1
	if bP != 0 {
		goto Y
	}
	q = p + 8
Z:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(K == 1) != 0 {
		goto aa
	}
	al = q
ab:
	bT = m.G1
	if bT == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b3 = m.G1
	if b3 == 1 {
		r = n
		s = l
		t = 2
		goto a
	}
	O = ao
	goto z
Q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 12
	by = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	bA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = bz
	J = bB
	ai = bA
	goto R
f:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = an
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(N))) = I
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = p
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	ao = 0
	goto e
S:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	K = bI
	goto T
U:
	bK = m.G0
	f = bK - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	bL = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bL
	o = f + 8
	p = f
	goto V
W:
	m.StepsLeft = b - 1
	bN = Fn5960(m, o)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		am = o
		an = 0
		goto f
	}
	ak = bN
	goto X
Y:
	q = ak
	goto Z
aa:
	L = 1
	m.StepsLeft = b - 1
	bR = Fn4440(m, L, q, I)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == L {
		am = q
		an = L
		goto f
	}
	al = bR
	goto ab
ac:
	m.G0 = p + 16
	ao = al
	goto e
A:
	b5 = m.G1
	if b5 == 2 {
		goto ad
	}
	P = O
ae:
	cc = m.G1
	cd = m.G1
	if cd == 2 {
		goto af
	}
	ap = 0
ag:
	if base.B2i32(cc == 0)|base.B2i32(ap == 0) != 0 {
		goto ah
	}
ai:
	cl = m.G1
	if cl == 0 {
		goto aj
	}
ak:
	cw = m.G1
	if cw == 1 {
		r = O
		s = l
		t = 3
		goto a
	}
	goto B
ad:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	P = cb
	goto ae
al:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + aq
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = P
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aq
	goto ak
af:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ap = cj
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2486(m, P, 8, 2)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto al
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, an, d, n int32
	var r, C, D, E, s, ao, ap, aq, ar, as, at, au, t, av, aw, u int32
	var ax, v, k, ay, az, F, aA, aB, aC, o, g, aD, G, w, aE, aF int32
	var aG, aH, aI, H, aJ, aK, h, I, aL, aM, aN, aO, aP, aQ, aR, x int32
	var aS, J, p, K, aT, q, aU, L, aV, aW, y, aX, l, N, aY, aZ int32
	var z, a0, a1, O, a2, P, a3, Q, R, S, a4, a5, a6, a7, a8, a9 int32
	var T, ba, bb, bc, A, bd, c, be, U, bf, V, B, bg, bh, W, bi int32
	var bj, X, bk, Y, i, bl, Z, aa, ab, bm, bn, bo, bp, bq, br, f int32
	var bs, bt, bu int32
	_ = bh
	j = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	d = l0
	n = l1
	r = l2
	C = j
	D = j
	E = j
	s = j
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	t = j
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	v = D
	k = E
j:
	ay = m.G1
	if ay == 0 {
		goto k
	}
	o = C
	g = v
l:
	aD = m.G1
	G = 0
	if base.B2i32(aD == G)|base.B2i32(t == G) != 0 {
		goto m
	}
	c = o
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	B = s
p:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(t == 1) != 0 {
		goto q
	}
r:
	bj = m.G1
	if bj == 0 {
		goto s
	}
t:
	i = d
a:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	d = ah
	n = an
	r = ai
	C = aj
	D = ak
	E = al
	s = am
	goto f
c:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ab
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 28
	m.StepsLeft = b
	return 0
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	t = au
	goto h
i:
	aw = m.G0
	u = aw - 16
	m.G0 = u
	ax = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ax
	v = base.B2i32(d <= 0)
	k = u
	goto j
k:
	if v != 0 {
		i = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d<<2+n-4)))
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = F
	aA = *(*int32)(unsafe.Add(a, uint32(F+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if int32(uint32(aC)>>10)&1 == 0 {
		i = d
		goto a
	}
	o = az
	g = d - 1
	goto l
m:
	w = 0
	aE = m.G1
	if aE == 2 {
		goto v
	}
	h = o
	I = w
w:
	aL = m.G1
	if aL == 2 {
		goto x
	}
	x = w
y:
	aS = m.G1
	if aS == 0 {
		goto z
	}
	p = I
	K = w
A:
	aT = m.G1
	if aT == 0 {
		goto B
	}
	q = p
C:
	aU = m.G1
	L = 0
	if base.B2i32(aU == L)|base.B2i32(x == L) != 0 {
		goto D
	}
	y = h
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	l = y
	N = q
G:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	z = N
I:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(x == 1) != 0 {
		goto J
	}
	P = l
K:
	a3 = m.G1
	if a3 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bd = m.G1
	if bd == 1 {
		Z = o
		aa = s
		ab = 0
		goto c
	}
	c = A
	goto n
v:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(H)))
	aK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = aJ
	I = aK
	goto w
d:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = S
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(T))) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	A = 0
	goto b
x:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	x = aR
	goto y
z:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	p = J
	K = J & 32768
	goto A
B:
	if K != 0 {
		l = h
		N = p
		goto G
	}
	q = int32(uint32(p)>>16) & 15
	goto C
D:
	m.StepsLeft = b - 1
	aV = Fn3097(m, h, q)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		Q = h
		R = q
		S = 0
		goto d
	}
	y = aV
	goto E
F:
	A = y
	goto b
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(l+28)))
	z = aZ
	goto I
J:
	m.StepsLeft = b - 1
	a1 = Fn3097(m, l, z)
	a = m.M
	b = m.StepsLeft
	O = 1
	a2 = m.G1
	if a2 == O {
		Q = l
		R = z
		S = O
		goto d
	}
	P = a1
	goto K
L:
	A = P
	goto b
o:
	if c == 2 {
		goto M
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&32768 == 0 {
		goto N
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+28)))
	V = bf
O:
	if V == 0 {
		goto P
	}
	B = k + 8
	goto p
M:
	i = g
	goto a
N:
	V = int32(uint32(U)>>16) & 15
	goto O
P:
	i = g
	goto a
q:
	m.StepsLeft = b - 1
	bh = Fn1828(m, c, B, -2, r)
	a = m.M
	b = m.StepsLeft
	W = 1
	bi = m.G1
	if bi == W {
		Z = c
		aa = B
		ab = W
		goto c
	}
	goto r
s:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&32768 == 0 {
		goto Q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Y = bk
R:
	if Y == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g<<2+n))) = c
	goto t
Q:
	Y = int32(uint32(X)>>16) & 15
	goto R
S:
	i = g
	goto a
u:
	m.G0 = k + 16
	m.StepsLeft = b
	return i
}
func Fn2705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, al, am, an, ao, ap, e, aq, ar, as, at, au, av, d, c, I int32
	var C, D, J, aw, ax, ay, az, aA, aB, aC, k, aD, aE, K, p, f int32
	var aF, L, N, E, O, l, g, aG, P, Q, F, aH, R, aI, aJ, aK int32
	var aL, aM, aN, aO, q, aP, aQ, aR, aS, aT, aU, aV, aW, S, T, aX int32
	var aY, U, aZ, a0, a1, a2, a3, a4, V, a5, a6, a7, a8, a9, W, ba int32
	var X, r, bb, Y, h, n, bc, bd, be, bf, bg, bh, bi, bj, bk, s int32
	var bl, bm, bn, bo, bp, bq, br, bs, Z, aa, bt, bu, ab, bv, bw, bx int32
	var by, bz, bA, ac, bB, bC, bD, bE, bF, ad, ae, bG, af, o, bH, ag int32
	var t, u, v, bI, bJ, bK, G, bL, H, ah, ai, aj, ak, bM, bN, bO int32
	var w, x, y, z, A, B, bP, bQ, bR, bS, bT, bU, i, bV, bW, bX int32
	j = 0
	al = m.G1
	if al == 2 {
		goto f
	}
	d = l0
	c = l1
	I = l2
	C = j
	D = j
	J = j
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	k = j
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	p = I
	f = J
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	E = p
	O = j
	l = C
	g = D
m:
	aG = m.G1
	if aG == 0 {
		goto n
	}
	F = E
o:
	aH = m.G1
	R = 0
	if base.B2i32(aH == R)|base.B2i32(k == R) != 0 {
		goto p
	}
	X = F
q:
	r = X
b:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	h = r
	n = g
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
u:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	af = l
w:
	o = af
c:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	t = d
	u = c
	v = h
y:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	G = u
A:
	bL = m.G1
	if bL == 0 {
		goto B
	}
	H = t
	ah = G
	ai = v
	aj = o
	ak = n
C:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	bO = m.G1
	if bO == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 24
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = aq
	c = ar
	I = as
	C = av
	D = at
	J = au
	goto g
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = B
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = z
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 24
	m.StepsLeft = b
	return 0
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	k = aC
	goto i
j:
	aE = m.G0
	K = aE - 16
	m.G0 = K
	p = base.B2i32(d <= 1)
	f = K
	goto k
l:
	if p != 0 {
		H = d
		ah = c
		ai = p
		aj = C
		ak = D
		goto C
	}
	L = -1
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	E = L
	O = base.B2i32(N == 2)
	l = L
	g = N
	goto m
n:
	if O != 0 {
		r = E
		goto b
	}
	P = 0
	Q = base.B2i32(g&1 == P)
	if Q != P {
		F = Q
		goto o
	}
	r = g >> 1
	goto b
p:
	aI = m.G1
	if aI == 2 {
		goto G
	}
	q = g
H:
	aP = m.G1
	aQ = m.G1
	if aQ == 2 {
		goto I
	}
	S = 0
J:
	if base.B2i32(aP == 0)|base.B2i32(S == 0) != 0 {
		goto K
	}
	U = q
L:
	aZ = m.G1
	if aZ == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ba = m.G1
	if ba == 1 {
		w = d
		x = c
		y = F
		z = l
		A = g
		B = 0
		goto a
	}
	X = W
	goto q
G:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	q = aO
	goto H
N:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = T
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + V
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = q
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + V
	W = 0
	goto d
I:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	S = aW
	goto J
K:
	T = 0
	m.StepsLeft = b - 1
	aX = Fn4279(m, q, T)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto N
	}
	U = aX
	goto L
M:
	W = U
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	h = Y
	n = base.B2i32(Y == 2)
	goto s
t:
	if n != 0 {
		o = l
		goto c
	}
	if h&1 == 0 {
		goto u
	}
	o = h >> 1
	goto c
v:
	be = m.G1
	if be == 2 {
		goto O
	}
	s = h
P:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto Q
	}
	Z = 0
R:
	if base.B2i32(bl == 0)|base.B2i32(Z == 0) != 0 {
		goto S
	}
	ab = s
T:
	bv = m.G1
	if bv == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = 1
	bG = m.G1
	if bG == ae {
		w = d
		x = c
		y = h
		z = l
		A = n
		B = ae
		goto a
	}
	af = ad
	goto w
O:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	s = bk
	goto P
V:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = aa
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + ac
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = s
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + ac
	ad = 0
	goto e
Q:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	Z = bs
	goto R
S:
	aa = 0
	m.StepsLeft = b - 1
	bt = Fn4279(m, s, aa)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto V
	}
	ab = bt
	goto T
U:
	ad = ab
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	ag = 8
	t = d - 2
	u = c + ag
	v = f + ag
	goto y
z:
	m.StepsLeft = b - 1
	bJ = Fn2779(m, 1818, t, u, v, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		w = t
		x = u
		y = v
		z = o
		A = n
		B = 2
		goto a
	}
	G = bJ
	goto A
B:
	m.G0 = f + 16
	m.StepsLeft = b
	return G
D:
	m.StepsLeft = b - 1
	Fn6954(m, H, 2, -1)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		w = H
		x = ah
		y = ai
		z = aj
		A = ak
		B = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2725(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aT, aU, aV, aW, aX, A, aY, aZ, a0, p, q, ag, a1, a2, a3 int32
	var a4, a5, a6, a7, f, a8, a9, ah, c, ba, ai, aj, bb, bc, bd, be int32
	var bf, bg, bh, d, bi, bj, bk, bl, bm, bn, bo, B, bp, C, bq, br int32
	var ak, al, am, D, bs, an, bt, bu, bv, ao, bw, bx, ap, by, bz, bA int32
	var bB, bC, aq, bD, bE, bF, bG, bH, ar, bI, E, bJ, bK, e, bL, as int32
	var bM, bN, bO, bP, bQ, bR, bS, r, bT, bU, bV, bW, bX, bY, bZ, s int32
	var b0, at, b1, au, b2, b3, t, b4, av, aw, b5, b6, F, b7, ax, b8 int32
	var b9, ca, G, cb, cc, cd, H, I, ce, cf, cg, ch, ci, ay, cj, ck int32
	var cl, cm, cn, az, co, cp, aA, cq, u, cr, cs, ct, cu, cv, cw, J int32
	var cx, cy, cz, v, K, L, cA, cB, cC, cD, cE, cF, cG, cH, aB, aC int32
	var cI, cJ, aD, cK, cL, cM, cN, cO, cP, cQ, N, cR, cS, cT, aE, cU int32
	var O, cV, g, cW, cX, w, cY, P, cZ, c0, c1, c2, c3, h, c4, c5 int32
	var c6, c7, c8, Q, R, x, aF, aG, c9, da, db, dc, dd, de, df, aH int32
	var dg, dh, S, aI, di, dj, dk, T, U, dl, aJ, dm, dn, aK, do, dp int32
	var dq, dr, ds, dt, du, i, dv, dw, dx, aL, dy, j, dz, aM, dA, dB int32
	var V, aN, dC, W, aO, dD, dE, dF, X, Y, dG, dH, dI, dJ, dK, dL int32
	var Z, dM, dN, dO, y, aa, ab, dP, dQ, dR, dS, dT, dU, dV, ac, dW int32
	var aP, dX, dY, ad, dZ, aQ, d0, d1, aR, aS, d2, d3, d4, d5, d6, d7 int32
	var ae, d8, d9, ea, eb, ec, k, l, n, o, ed, ee, ef, eg, eh, ei int32
	var af, ej, ek, el int32
	z = 0
	aT = m.G1
	if aT == 2 {
		goto j
	}
	p = l0
	q = z
	ag = z
k:
	a1 = m.G1
	if a1 == 2 {
		goto l
	}
	f = z
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	c = ag
o:
	ba = m.G1
	ai = 0
	if base.B2i32(ba == ai)|base.B2i32(f == ai) != 0 {
		goto p
	}
	E = p
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	e = E
s:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	u = q
w:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	O = u
y:
	cV = m.G1
	if cV != 0 {
		goto z
	}
	g = base.B2i32(O == -1)
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
	w = e
C:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	j = g
E:
	dz = m.G1
	if dz == 0 {
		goto F
	}
	W = w
	aO = j
G:
	dD = m.G1
	if dD == 0 {
		goto H
	}
	X = W
	Y = c
I:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	ec = m.G1
	if ec == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	p = aY
	q = a0
	ag = aZ
	goto k
a:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = o
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(af))) = k
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = n
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	m.StepsLeft = b
	return 0
l:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	f = a7
	goto m
n:
	a9 = m.G0
	ah = a9 - 160
	m.G0 = ah
	c = ah
	goto o
p:
	aj = 0
	bb = m.G1
	if bb == 2 {
		goto M
	}
	d = p
N:
	bi = m.G1
	if bi == 2 {
		goto O
	}
	B = aj
P:
	bp = m.G1
	if bp != 0 {
		goto Q
	}
	C = base.B2i32(d == 0)
R:
	bq = m.G1
	br = m.G1
	if br != 0 {
		goto S
	}
	if C != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak&2048 != 0 {
		goto b
	}
	al = base.B2i32(ak&16415 != 16389)
T:
	if al != 0 {
		goto U
	}
	am = 1
V:
	D = 0
	bs = m.G1
	if base.B2i32(bs == D)|base.B2i32(B == D) != 0 {
		goto W
	}
	an = D
X:
	if an != 0 {
		goto Y
	}
Z:
	bu = m.G1
	if bu == 0 {
		goto aa
	}
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(B == 1) != 0 {
		goto ab
	}
ac:
	bx = m.G1
	if bx == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bI = m.G1
	if bI == 1 {
		k = p
		l = q
		n = c
		o = 0
		goto a
	}
	E = ar
	goto q
M:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	d = bh
	goto N
e:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ap
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + aq
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = d
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + aq
	ar = 0
	goto d
O:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	B = bo
	goto P
Q:
	C = aj
	goto R
S:
	al = C
	goto T
U:
	am = bq
	goto V
W:
	an = am
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ap = 0
		goto e
	}
	goto Z
aa:
	ar = d
	goto d
ab:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bw = m.G1
	if bw == ao {
		ap = ao
		goto e
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bK = *(*int32)(unsafe.Add(a, uint32(E+12)))
	e = bK
	goto s
t:
	as = 0
	bM = m.G1
	if bM == 2 {
		goto ae
	}
	r = e
af:
	bT = m.G1
	if bT == 2 {
		goto ag
	}
	s = as
ah:
	b0 = m.G1
	if b0 != 0 {
		goto ai
	}
	at = base.B2i32(r == 0)
aj:
	b1 = m.G1
	if b1 == 0 {
		goto ak
	}
	t = r
al:
	b4 = m.G1
	av = 0
	if base.B2i32(b4 == av)|base.B2i32(s == av) != 0 {
		goto am
	}
an:
	b6 = m.G1
	if b6 == 0 {
		goto ao
	}
	F = t
ap:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(s == 1) != 0 {
		goto aq
	}
ar:
	b9 = m.G1
	if b9 == 0 {
		goto as
	}
	G = F
at:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(s == 2) != 0 {
		goto au
	}
av:
	cd = m.G1
	if cd == 0 {
		goto aw
	}
f:
	az = 1
	co = m.G1
	if co == az {
		k = e
		l = q
		n = c
		o = az
		goto a
	}
	goto u
ae:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	r = bS
	goto af
c:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = I
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + ay
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = H
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + ay
	goto f
ag:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	s = bZ
	goto ah
ai:
	at = as
	goto aj
ak:
	if at != 0 {
		b3 = *(*int32)(unsafe.Add(a, _consts[34]))
		t = b3
		goto al
	}
	au = *(*int32)(unsafe.Add(a, uint32(r+8)))
	b2 = base.B2i32(au < 0)
	if au < 0 {
		F = b2
		goto ap
	}
	goto f
am:
	aw = 0
	m.StepsLeft = b - 1
	Fn2345(m, t, 16834645, aw)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		H = t
		I = aw
		goto c
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	Fn6441(m)
	a = m.M
	b = m.StepsLeft
	ax = 1
	b8 = m.G1
	if b8 == ax {
		H = F
		I = ax
		goto c
	}
	goto ar
as:
	ca = *(*int32)(unsafe.Add(a, _consts[34]))
	G = ca
	goto at
au:
	m.StepsLeft = b - 1
	Fn2345(m, G, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		H = G
		I = 2
		goto c
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aA = 8
	cq = *(*int32)(unsafe.Add(a, uint32(e+aA)))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c + aA
	u = c + 152
	goto w
x:
	cs = m.G1
	if cs == 2 {
		goto ax
	}
	v = e
	K = 1706
	L = u
ay:
	cA = m.G1
	cB = m.G1
	if cB == 2 {
		goto az
	}
	aB = 0
aA:
	if base.B2i32(cA == 0)|base.B2i32(aB == 0) != 0 {
		goto aB
	}
	aD = v
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cU = m.G1
	if cU == 1 {
		k = e
		l = u
		n = c
		o = 2
		goto a
	}
	O = aE
	goto y
ax:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 12
	cw = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(J)))
	cy = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(J)+8))
	v = cx
	K = cy
	L = cz
	goto ay
aE:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aC
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(N))) = v
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	aE = 0
	goto g
az:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aB = cH
	goto aA
aB:
	aC = 0
	m.StepsLeft = b - 1
	cI = Fn6455(m, v, K, L, aC)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aE
	}
	aD = cI
	goto aC
aD:
	aE = aD
	goto g
z:
	g = O
	goto A
B:
	if g != 0 {
		W = e
		aO = g
		goto G
	}
	cX = *(*int32)(unsafe.Add(a, _consts[35]))
	w = cX
	goto C
D:
	P = 0
	cZ = m.G1
	if cZ == 2 {
		goto aF
	}
	Q = w
	R = 152
	x = 17890920
	aF = P
	aG = P
aG:
	c9 = m.G1
	if c9 == 2 {
		goto aH
	}
	aH = P
aI:
	dg = m.G1
	if dg == 0 {
		goto aJ
	}
	T = aF
	U = aG
aK:
	dl = m.G1
	aJ = 0
	if base.B2i32(dl == aJ)|base.B2i32(aH == aJ) != 0 {
		goto aL
	}
	aK = x
aM:
	do = m.G1
	if do == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dy = m.G1
	if dy == 1 {
		k = w
		l = g
		n = c
		o = 3
		goto a
	}
	j = aL
	goto E
aF:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 20
	c3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Q = c4
	R = c5
	x = c6
	aF = c8
	aG = c7
	goto aG
aO:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = T
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	aL = 0
	goto h
aH:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	aH = df
	goto aI
aJ:
	dh = m.G0
	S = dh - 16
	m.G0 = S
	aI = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aI
	di = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+12)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+328)))
	T = dk
	U = S
	goto aK
aL:
	m.StepsLeft = b - 1
	dm = Fn2826(m, T, Q, R, x)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		goto aO
	}
	aK = dm
	goto aM
aN:
	m.G0 = U + 16
	aL = aK
	goto h
F:
	aM = j + 20
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if dA&1 == 0 {
		goto aP
	}
	V = aM
aQ:
	aN = 144
	base.MemoryCopy(m, V, c+8, aN)
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(V+aN))) = uint8(dC)
	m.G0 = c + 160
	m.StepsLeft = b
	return j
aP:
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	V = dB
	goto aQ
H:
	dE = *(*int32)(unsafe.Add(a, _consts[36]))
	dF = *(*int32)(unsafe.Add(a, uint32(W+24)))
	X = dF
	Y = dE
	goto I
J:
	dH = m.G1
	if dH == 2 {
		goto aR
	}
	y = 16795536
	aa = Y
	ab = X
aS:
	dP = m.G1
	if dP == 2 {
		goto aT
	}
	ac = 0
aU:
	dW = m.G1
	aP = 0
	if base.B2i32(dW == aP)|base.B2i32(ac == aP) != 0 {
		goto aV
	}
	ad = y
aW:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(ac == 1) != 0 {
		goto aX
	}
aY:
	d1 = m.G1
	if d1 == 0 {
		goto aZ
	}
a0:
	eb = m.G1
	if eb == 1 {
		k = X
		l = aO
		n = Y
		o = 4
		goto a
	}
	goto K
aR:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 12
	dL = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(Z)))
	dN = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	y = dM
	aa = dN
	ab = dO
	goto aS
i:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = aS
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aR
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	goto a0
aT:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ac = dV
	goto aU
aV:
	m.StepsLeft = b - 1
	dX = Fn2451(m, y, aa, ab)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		aR = y
		aS = 0
		goto i
	}
	ad = dX
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn2474(m, ad)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	d0 = m.G1
	if d0 == aQ {
		aR = ad
		aS = aQ
		goto i
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2754(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ar, as, at, au, av, r, aw, ax, ay, az, c, j, V, k, aA int32
	var aB, aC, aD, aE, aF, aG, l, aH, e, aI, aJ, W, X, E, f, g int32
	var aK, s, F, G, aL, Y, aM, aN, H, aO, Z, aP, t, aQ, aR, I int32
	var aa, aS, ab, ac, J, u, aT, K, aU, aV, aW, aX, aY, L, aZ, a0 int32
	var a1, v, ad, ae, a2, a3, a4, a5, a6, a7, a8, N, a9, ba, d, O int32
	var bb, bc, w, h, P, bd, af, be, bf, Q, bg, x, R, bh, bi, ag int32
	var bj, ah, bk, ai, aj, ak, bl, bm, bn, bo, bp, bq, S, br, bs, bt int32
	var al, am, bu, T, bv, i, n, o, p, bw, bx, by, an, ao, ap, aq int32
	var bz, bA, U, bB, bC, bD, y, z, A, B, C, bE, bF, bG, bH, bI int32
	var bJ, D, bK, bL, bM int32
	q = 0
	ar = m.G1
	if ar == 2 {
		goto e
	}
	c = l0
	j = q
	V = q
	k = q
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	l = q
h:
	aH = m.G1
	if aH != 0 {
		goto i
	}
	e = base.B2i32(c == 0)
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	E = j
	f = e
	g = k
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	G = E
n:
	aL = m.G1
	Y = 0
	if base.B2i32(aL == Y)|base.B2i32(l == Y) != 0 {
		goto o
	}
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	H = G
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
	J = c
	u = H
t:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	T = J
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	i = T
	n = u
	o = f
	p = g
b:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	an = i
	ao = n
	ap = o
	aq = p
A:
	bz = m.G1
	if bz == 0 {
		goto B
	}
	U = an
C:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
E:
	bD = m.G1
	if bD == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+12))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = aw
	j = az
	V = ax
	k = ay
	goto f
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = C
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	m.StepsLeft = b
	return 0
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	l = aG
	goto h
i:
	e = V
	goto j
k:
	if e != 0 {
		i = c
		n = j
		o = e
		p = k
		goto b
	}
	if c&3 != 0 {
		i = c
		n = j
		o = e
		p = k
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&31 != 12 {
		i = c
		n = j
		o = e
		p = k
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+16)))
	X = W & -2
	E = X
	f = X
	g = W
	goto l
m:
	s = E
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 17890920 {
		H = s
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if F != 0 {
		s = F
		goto G
	}
	G = F
	goto n
o:
	m.StepsLeft = b - 1
	Fn2371(m, f, 17890920)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		y = c
		z = G
		A = f
		B = g
		C = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Z = c + 20
	if g&1 == 0 {
		goto H
	}
	t = Z
I:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(t+144))))
	if aQ == 0 {
		an = t
		ao = H
		ap = f
		aq = g
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t+24)))
	I = aR&61440 - 4096
	if uint32(I) <= 49151 {
		goto J
	}
	ab = I
	ac = 16825688
K:
	J = ab
	u = ac
	goto t
H:
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	t = aP
	goto I
J:
	aa = int32(uint32(I) >> 10)
	aS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[37])))
	ab = aa
	ac = aS
	goto K
u:
	K = 0
	aU = m.G1
	if aU == 2 {
		goto L
	}
	v = u
	ad = K
	ae = K
M:
	a2 = m.G1
	if a2 == 2 {
		goto N
	}
	N = K
O:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
	w = v
	h = ad
	P = ae
Q:
	bd = m.G1
	af = 0
	if base.B2i32(bd == af)|base.B2i32(N == af) != 0 {
		goto R
	}
	Q = w
S:
	bg = m.G1
	if bg == 0 {
		goto T
	}
	x = Q
	R = P
U:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(N == 1) != 0 {
		goto V
	}
	ah = x
W:
	bk = m.G1
	if bk == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = 1
	bu = m.G1
	if bu == am {
		y = J
		z = u
		A = f
		B = g
		C = am
		goto a
	}
	T = al
	goto v
L:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	a0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	v = aZ
	ad = a1
	ae = a0
	goto M
d:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ai
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aj
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	al = 0
	goto c
N:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	N = a8
	goto O
P:
	ba = m.G0
	d = ba - 32
	m.G0 = d
	m.StepsLeft = b - 1
	O = Fn8202(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb
	bc = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(bc)
	w = d + 4
	h = d
	P = O
	goto Q
R:
	m.StepsLeft = b - 1
	be = Fn5883(m, w)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		ai = w
		aj = P
		ak = 0
		goto d
	}
	Q = be
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Q
	x = h + 4
	R = h + 30
	goto U
V:
	m.StepsLeft = b - 1
	bi = Fn5867(m, 18654384, x, R)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bj = m.G1
	if bj == ag {
		ai = x
		aj = R
		ak = ag
		goto d
	}
	ah = bi
	goto W
X:
	m.G0 = h + 32
	al = ah
	goto c
w:
	m.StepsLeft = b
	return T
x:
	m.StepsLeft = b - 1
	Fn2372(m, i, 16795558)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		y = i
		z = n
		A = o
		B = p
		C = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bA = *(*int32)(unsafe.Add(a, _consts[21]))
	U = bA
	goto C
D:
	m.StepsLeft = b - 1
	Fn2345(m, U, 16795563, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		y = U
		z = ao
		A = ap
		B = aq
		C = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2763(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, al, am, an, ao, ap, s, aq, ar, as, c, l, K, at, au, av int32
	var aw, ax, ay, az, n, aA, h, aB, aC, L, N, O, i, j, aD, D int32
	var P, aE, Q, aF, aG, aH, R, aI, t, aJ, S, T, E, aK, U, aL int32
	var aM, aN, aO, aP, F, aQ, V, aR, aS, aT, aU, aV, aW, aX, W, aY int32
	var X, aZ, u, a0, Y, Z, a1, a2, d, a3, aa, ab, ac, a4, ad, a5 int32
	var a6, a7, a8, a9, ba, bb, G, bc, bd, be, H, ae, bf, I, bg, k int32
	var o, p, bh, bi, bj, af, ag, ah, bk, bl, J, bm, bn, bo, v, w int32
	var x, y, bp, bq, br, bs, bt, bu, z, bv, bw, bx int32
	var by, f, A, B, bz, bA, g, ai, aj, e, q, ak, C int64
	r = 0
	al = m.G1
	if al == 2 {
		goto d
	}
	c = l0
	l = r
	K = r
	f = 0
e:
	at = m.G1
	if at == 2 {
		goto f
	}
	n = r
g:
	aA = m.G1
	if aA != 0 {
		goto h
	}
	h = base.B2i32(c == 0)
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	O = r
	i = l
	j = h
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
m:
	aE = m.G1
	Q = 0
	if base.B2i32(aE == Q)|base.B2i32(n == Q) != 0 {
		goto n
	}
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	E = c
	B = f
s:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	I = E
u:
	bg = m.G1
	if bg == 0 {
		goto v
	}
	k = I
	o = i
	p = j
	q = B
b:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	bj = m.G1
	if bj == 0 {
		goto y
	}
	af = k
	ag = o
	ah = p
	ak = q
z:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	J = af
B:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(n == 3) != 0 {
		goto C
	}
D:
	bo = m.G1
	if bo == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	ar = *(*int32)(unsafe.Add(a, uint32(s)+4))
	by = *(*int64)(unsafe.Add(a, uint32(s)+8))
	as = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c = aq
	l = as
	K = ar
	f = by
	goto e
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = y
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = w
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 20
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
	n = az
	goto g
h:
	h = K
	goto i
j:
	if h != 0 {
		k = c
		o = l
		p = h
		q = f
		goto b
	}
	if c&3 != 0 {
		k = c
		o = l
		p = h
		q = f
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&31 != 12 {
		k = c
		o = l
		p = h
		q = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+16)))
	N = L & -2
	O = N
	i = L
	j = N
	goto k
l:
	D = O
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17890920 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if P != 0 {
		D = P
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, j, 17890920)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		v = c
		w = i
		x = j
		C = f
		y = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	R = c + 20
	if i&1 == 0 {
		goto G
	}
	t = R
H:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t+144))))
	if aJ == 0 {
		af = t
		ag = i
		ah = j
		ak = f
		goto z
	}
	A = *(*int64)(unsafe.Add(a, uint32(t+48)))
	if A == 0 {
		goto I
	}
	S = base.B2i32(2147483647 < uint64(A+1073741824))
	if S == 0 {
		goto J
	}
	E = S
	B = A
	goto s
G:
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	t = aI
	goto H
I:
	m.StepsLeft = b
	return 2
J:
	T = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(A)<<(uint(T)%32) | T
t:
	U = 0
	aL = m.G1
	if aL == 2 {
		goto K
	}
	g = B
	V = U
	ai = 0
L:
	aR = m.G1
	if aR == 2 {
		goto M
	}
	W = U
N:
	aY = m.G1
	if aY == 0 {
		goto O
	}
	u = V
	e = ai
P:
	a0 = m.G1
	Y = 0
	if base.B2i32(a0 == Y)|base.B2i32(W == Y) != 0 {
		goto Q
	}
	d = u
R:
	a3 = m.G1
	if a3 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = 1
	bf = m.G1
	if bf == ae {
		v = E
		w = i
		x = j
		C = B
		y = ae
		goto a
	}
	I = H
	goto u
K:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aP)))
	bz = *(*int64)(unsafe.Add(a, uint32(F)))
	bA = *(*int64)(unsafe.Add(a, uint32(F)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	g = bz
	V = aQ
	ai = bA
	goto L
T:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = e
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	H = 0
	goto c
M:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	W = aX
	goto N
O:
	if !(uint64(g+1073741824) <= 2147483647) {
		aj = g >> 63
		aZ = *(*int32)(unsafe.Add(a, _consts[18]))
		u = aZ
		e = aj ^ g - aj
		goto P
	}
	X = 1
	H = base.I32_wrap_i64(g)<<(uint(X)%32) | X
	goto c
Q:
	Z = 1
	m.StepsLeft = b - 1
	a1 = Fn1604(m, u, 2, Z)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == Z {
		goto T
	}
	d = a1
	goto R
S:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa&16384 != 0 {
		goto U
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = e
	if 4294967296 <= uint64(e) {
		goto V
	}
	ad = base.B2i32(base.I32_wrap_i64(e) != 0)
W:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ad
X:
	if g < 0 {
		goto Y
	}
Z:
	H = d
	goto c
U:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = e
	if base.I32_wrap_i64(e) != 0 {
		goto aa
	}
	ab = 0
ab:
	if 4294967296 <= uint64(e) {
		goto ac
	}
	ac = ab
ad:
	*(*int32)(unsafe.Add(a, uint32(d))) = aa&-16744449 | ac
	goto X
aa:
	ab = 32768
	goto ab
ac:
	ac = 65536
	goto ad
V:
	ad = 2
	goto W
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a5 & -8193
	goto Z
v:
	m.StepsLeft = b
	return I
w:
	m.StepsLeft = b - 1
	Fn2372(m, k, 16795558)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		v = k
		w = o
		x = p
		C = q
		y = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bl = *(*int32)(unsafe.Add(a, _consts[21]))
	J = bl
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16795563, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		v = J
		w = ag
		x = ah
		C = ak
		y = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2913(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ah, ai, aj, ak, al, am, an, r, ao, z, A, B, C, f, d int32
	var ap, aq, i, D, ar, E, as, at, F, au, s, t, av, G, u, H int32
	var I, J, K, L, v, aw, ax, ay, N, O, e, g, c, w, j, P int32
	var x, Q, k, R, l, S, n, T, U, V, o, p, q, az, W, aA int32
	var aB, y, X, aC, Y, Z, aa, ab, ac, aD, aE, ad, ae, aF, aG, aH int32
	var af, aI, aJ, ag, aK, aL, aM, aN, aO int32
	_ = aw
	h = 0
	ah = m.G1
	if ah == 2 {
		goto h
	}
	r = h
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	C = h
	f = h
	d = h
k:
	ap = m.G1
	if ap == 0 {
		goto l
	}
m:
	aE = m.G1
	ad = 0
	if base.B2i32(aE == ad)|base.B2i32(r == ad) != 0 {
		goto n
	}
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
q:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
s:
	aJ = m.G1
	if aJ == 0 {
		goto t
	}
	m.StepsLeft = b
	return
b:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ag
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	m.StepsLeft = b
	return
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	r = an
	goto i
j:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0+1404))) = z
	A = *(*int32)(unsafe.Add(a, _consts[38]))
	B = *(*int32)(unsafe.Add(a, uint32(A+584)))
	C = base.B2i32(B == z)
	f = B
	d = A
	goto k
l:
	if C != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+580)))
	i = aq
	D = f
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 != ar {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(i+4))) = 0
	N = d
w:
	O = *(*int32)(unsafe.Add(a, uint32(N+612)))
	if O == -1 {
		goto x
	}
	W = O
y:
	aA = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	y = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	X = y + 244
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = int32(int64(aC) | int64(int32(1)<<(uint(W)%32)))
	Y = *(*int32)(unsafe.Add(a, uint32(y+228)))
	if Y == 0 {
		goto z
	}
	ab = Y
A:
	ac = ab + 16
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD | 4
d:
	m.StepsLeft = b
	return
c:
	as = *(*int32)(unsafe.Add(a, uint32(d+588)))
	if as != f {
		goto B
	}
	F = d + 580
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if f != 0 {
		goto C
	}
	s = 16
D:
	m.StepsLeft = b - 1
	t = Fn8212(m, au, s*12)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d+588))) = s
	*(*int32)(unsafe.Add(a, uint32(F))) = t
	av = *(*int32)(unsafe.Add(a, uint32(d+584)))
	G = t
	u = av
E:
	H = u*12 + G
	*(*int32)(unsafe.Add(a, uint32(H))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+584))) = u + 1
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0+524)))
	if I != 0 {
		goto F
	}
	v = 5
G:
	*(*int32)(unsafe.Add(a, uint32(l0+472))) = v
	aw = 18648416
	ax = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = v + ax
	ay = *(*int32)(unsafe.Add(a, _consts[38]))
	N = ay
	goto w
v:
	E = D - 1
	if E != 0 {
		i = i + 12
		D = E
		goto u
	}
	goto c
B:
	at = *(*int32)(unsafe.Add(a, uint32(d+580)))
	G = at
	u = f
	goto E
C:
	s = f << 1
	goto D
F:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = 5
	if uint32(K) < uint32(J) {
		goto H
	}
	L = K
I:
	v = L
	goto G
H:
	L = J
	goto I
x:
	e = 1852
	g = 3
	c = -256
	w = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if j != 0 {
		goto K
	}
	P = e
L:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = P
	x = w << 3
	if e != j {
		goto M
	}
	Q = 0
N:
	if Q == 0 {
		goto O
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if k != 0 {
		goto P
	}
	R = e
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = R
	if k == 0 {
		goto e
	}
	if e == k {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if l != 0 {
		goto R
	}
	S = e
S:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = S
	if l == 0 {
		goto f
	}
	if e == l {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if n != 0 {
		goto T
	}
	T = e
U:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = T
	if n == 0 {
		goto g
	}
	if e == n {
		goto g
	}
	U = 4
	V = c + 32
	if V != 0 {
		g = g + U
		c = V
		w = w + U
		goto J
	}
	q = -1
V:
	az = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(az+612))) = q
	if q == -1 {
		goto q
	}
	W = q
	goto y
a:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 0
	q = o
	goto V
e:
	o = g - 2
	p = x + 18661068
	goto a
f:
	o = g - 1
	p = x + 18661076
	goto a
g:
	o = g
	p = c + 18661340
	goto a
K:
	P = j
	goto L
M:
	Q = j
	goto N
O:
	o = g - 3
	p = x + 18661060
	goto a
P:
	R = k
	goto Q
R:
	S = l
	goto S
T:
	T = n
	goto U
z:
	Z = *(*int32)(unsafe.Add(a, uint32(y+232)))
	if Z == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	if aa == 0 {
		goto d
	}
	ab = aa
	goto A
n:
	ae = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16778721, ae)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		ag = ae
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn2365(m, 16910749, 0)
	a = m.M
	b = m.StepsLeft
	af = 1
	aI = m.G1
	if aI == af {
		ag = af
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2944(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ax, ay, az, aA, aB, i, aC, aD, aE, aF, c, x, Q, R, aG int32
	var aH, aI, aJ, aK, aL, aM, j, aN, aO, S, k, d, aP, y, T, l int32
	var z, aQ, e, U, aR, A, n, aS, aT, V, aU, aV, aW, aX, W, aY int32
	var X, aZ, Y, B, a0, a1, a2, a3, a4, Z, a5, a6, aa, ab, a7, a8 int32
	var a9, ba, bb, bc, bd, ac, be, bf, C, bg, D, E, bh, ad, bi, bj int32
	var bk, bl, bm, bn, bo, bp, ae, bq, br, bs, bt, bu, F, af, bv, bw int32
	var ag, ah, o, bx, ai, G, H, aj, ak, al, by, p, q, bz, bA, am int32
	var bB, r, bC, an, bD, ao, bE, bF, bG, bH, bI, bJ, bK, ap, bL, bM int32
	var bN, bO, bP, bQ, bR, f, bS, bT, s, bU, bV, g, bW, aq, bX, ar int32
	var as, bY, bZ, I, b0, at, b1, b2, t, b3, J, b4, b5, K, b6, au int32
	var b7, b8, av, b9, ca, cb, u, v, cc, cd, ce, cf, cg, aw, ch, ci int32
	var cj, ck, cl, cm, cn, L, N, O, P, co, cp, cq, cr, cs, ct, w int32
	var cu, cv, cw int32
	_ = b4
	h = 0
	ax = m.G1
	if ax == 2 {
		goto e
	}
	c = l0
	x = h
	Q = h
	R = h
f:
	aG = m.G1
	if aG == 2 {
		goto g
	}
	j = h
h:
	aN = m.G1
	if aN == 0 {
		goto i
	}
	k = Q
	d = R
j:
	aP = m.G1
	if aP|k == 0 {
		goto k
	}
	aZ = m.G1
	Y = 0
	if base.B2i32(aZ == Y)|base.B2i32(j == Y) != 0 {
		goto l
	}
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	F = x
	af = k
o:
	bv = m.G1
	if bv != 0 {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F+328)))
	ag = bw
q:
	ah = F
	o = ag
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	q = ah
t:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	r = c
v:
	bC = m.G1
	if r != 0 {
		goto w
	}
	an = 1
x:
	if an == 0 {
		goto y
	}
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
A:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aC
	x = aF
	Q = aD
	R = aE
	goto f
b:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = P
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	m.StepsLeft = b
	return 0
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	j = aM
	goto h
i:
	aO = m.G0
	S = aO - 16
	m.G0 = S
	k = base.B2i32(c < 0)
	d = S
	goto j
k:
	y = 0
	T = *(*int32)(unsafe.Add(a, _consts[44]))
	if T == y {
		goto C
	}
	e = T
D:
	if e != 0 {
		goto E
	}
F:
	A = e
	n = e
d:
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if aS == 1 {
		goto G
	}
H:
	if n == 0 {
		goto I
	}
	W = n + 328
J:
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aY
K:
	ah = A
	o = X
	goto r
C:
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	if l == 0 {
		A = l
		n = y
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if z == 0 {
		A = z
		n = y
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z+12)))
	e = aQ
	goto D
E:
	U = *(*int32)(unsafe.Add(a, _consts[46]))
	aR = base.B2i32(U == 0)
	if U == 0 {
		F = e
		af = aR
		goto o
	}
	goto F
G:
	aT = *(*int32)(unsafe.Add(a, _consts[38]))
	V = aT + 616
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	if aU != 0 {
		W = V
		goto J
	}
	goto H
I:
	aV = *(*int32)(unsafe.Add(a, _consts[38]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+32)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+328)))
	X = aX
	goto K
l:
	B = 0
	a0 = m.G1
	if a0 == 2 {
		goto L
	}
	aa = B
	ab = B
M:
	a7 = m.G1
	if a7 == 2 {
		goto N
	}
	ac = B
O:
	be = m.G1
	if be == 0 {
		goto P
	}
	D = aa
	E = ab
Q:
	bh = m.G1
	ad = 0
	if base.B2i32(bh == ad)|base.B2i32(ac == ad) != 0 {
		goto R
	}
S:
	bj = m.G1
	if bj == 0 {
		goto T
	}
U:
	bt = m.G1
	if bt == 1 {
		L = c
		N = x
		O = k
		P = 0
		goto b
	}
	goto m
L:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 8
	a4 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = a6
	ab = a5
	goto M
V:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = E
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = D
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
	goto U
N:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ac = bd
	goto O
P:
	bf = m.G0
	C = bf - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C))) = 16849062
	bg = *(*int32)(unsafe.Add(a, _consts[47]))
	D = bg
	E = C
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2803(m, D, 16810140, E)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ag = af
	goto q
s:
	ai = *(*int32)(unsafe.Add(a, _consts[44]))
	if ai == 0 {
		goto W
	}
	al = ai
X:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(al+320))))
	p = by ^ 1
c:
	q = p & 1
	goto t
W:
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	H = 1
	if G == 0 {
		p = H
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G+28)))
	if aj == 0 {
		p = H
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	if ak == 0 {
		p = H
		goto c
	}
	al = ak
	goto X
u:
	m.StepsLeft = b - 1
	bA = Fn2891(m, o, c, q)
	a = m.M
	b = m.StepsLeft
	am = 1
	bB = m.G1
	if bB == am {
		L = c
		N = q
		O = o
		P = am
		goto b
	}
	r = bA
	goto v
w:
	an = bC
	goto x
y:
	m.G0 = d + 16
	m.StepsLeft = b
	return r
z:
	ao = 0
	bE = m.G1
	if bE == 2 {
		goto Y
	}
	ap = ao
Z:
	bL = m.G1
	if bL == 2 {
		goto aa
	}
	f = ao
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	s = ap
ad:
	bU = m.G1
	if bU == 0 {
		goto ae
	}
	g = s
af:
	bW = m.G1
	if g != 0 {
		goto ag
	}
	aq = 1
ah:
	if aq != 0 {
		goto ai
	}
	at = g
aj:
	b1 = m.G1
	if b1 == 0 {
		goto ak
	}
	t = at
al:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 1) != 0 {
		goto am
	}
an:
	K = t
ao:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 2) != 0 {
		goto ap
	}
aq:
	b8 = m.G1
	if b8 == 0 {
		goto ar
	}
	av = K
as:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 3) != 0 {
		goto at
	}
au:
	cb = m.G1
	if cb == 0 {
		goto av
	}
aw:
	cm = m.G1
	if cm == 1 {
		L = r
		N = q
		O = o
		P = 2
		goto b
	}
	goto A
Y:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ap = bK
	goto Z
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = v
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aw
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = u
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aw
	goto aw
aa:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	f = bR
	goto ab
ac:
	m.StepsLeft = b - 1
	bT = Fn6459(m)
	a = m.M
	b = m.StepsLeft
	s = bT
	goto ad
ae:
	if s != 0 {
		av = s
		goto as
	}
	m.StepsLeft = b - 1
	bV = Fn6543(m)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(bV == 0)
	goto af
ag:
	aq = bW
	goto ah
ai:
	bX = m.G1
	ar = 0
	if base.B2i32(bX == ar)|base.B2i32(f == ar) != 0 {
		goto ax
	}
	I = g
ay:
	b0 = m.G1
	if b0 == 0 {
		K = I
		goto ao
	}
	at = I
	goto aj
ax:
	as = 0
	m.StepsLeft = b - 1
	bY = Fn6458(m, 1851, as)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		u = g
		v = as
		goto a
	}
	I = bY
	goto ay
ak:
	b2 = *(*int32)(unsafe.Add(a, _consts[32]))
	t = b2
	goto al
am:
	J = 1
	m.StepsLeft = b - 1
	b4 = Fn8174(m, 16961225, 34, J, t)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == J {
		u = t
		v = J
		goto a
	}
	goto an
ap:
	au = 1
	m.StepsLeft = b - 1
	Fn8101(m, au)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == au {
		u = K
		v = 2
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		u = av
		v = 3
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2999(m *base.Module, l0 int32) int32 {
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
	Q = *(*int32)(unsafe.Add(a, _consts[44]))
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
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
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
	A = *(*int32)(unsafe.Add(a, _consts[11]))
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
	aO = *(*int32)(unsafe.Add(a, _consts[46]))
	if aO == 0 {
		goto R
	}
	goto K
L:
	aQ = *(*int32)(unsafe.Add(a, _consts[38]))
	S = aQ + 616
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	if aR != 0 {
		T = S
		goto O
	}
	goto M
N:
	aS = *(*int32)(unsafe.Add(a, _consts[38]))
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
	Fn3066(m, j, n)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[44]))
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
	ad = *(*int32)(unsafe.Add(a, _consts[38]))
	ae = *(*int32)(unsafe.Add(a, _consts[44]))
	if ae != 0 {
		s = ae
		goto f
	}
	af = *(*int32)(unsafe.Add(a, _consts[11]))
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
	am = *(*int32)(unsafe.Add(a, _consts[44]))
	if am != 0 {
		E = am
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn7437(m, F, u, r)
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
	bI = *(*int32)(unsafe.Add(a, _consts[44]))
	if bI == 0 {
	}
	goto C
D:
	at = 1
	m.StepsLeft = b - 1
	Fn3066(m, j, at)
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
	bM = *(*int32)(unsafe.Add(a, _consts[44]))
	if bM != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[38]))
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
func Fn3164(m *base.Module, l0 int32) int32 {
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
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aa
	a3 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	a4 = Fn6941(m, a3)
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
	a7 = Fn3250(m, n)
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
	ah = *(*int32)(unsafe.Add(a, _consts[48]))
	S = base.B2i32(ag == ah)
	v = ah
	goto t
e:
	switch c {
	case 0:
		p = 18652948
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
	ad = 18654428
T:
	p = ad
	goto b
R:
	p = 18652944
	goto b
Q:
	p = 18652940
	goto b
S:
	ad = 18652876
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
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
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
	am = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bF = Fn2812(m, r, h, z, ap, A, V)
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
	Fn2813(m, e)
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
	Fn2819(m, f, d)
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
	b4 = Fn3098(m, f, c)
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
func Fn3187(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aj, ak, al, am, an, z, ao, ap, aq, f, N, A, ar, as, at int32
	var au, av, aw, ax, g, ay, az, O, B, P, aA, aB, j, aC, aD, C int32
	var Q, aE, R, aF, aG, k, S, T, aH, U, l, D, aI, V, n, aJ int32
	var aK, aL, aM, aN, d, aO, aP, aQ, aR, aS, aT, o, E, F, G, H int32
	var W, aU, aV, aW, aX, aY, aZ, a0, X, a1, a2, I, a3, Y, a4, a5 int32
	var Z, a6, a7, a8, a9, ba, bb, bc, e, bd, be, bf, aa, bg, J, bh int32
	var c, ab, h, bi, i, bj, bk, p, q, ac, ad, bl, ae, bm, bn, bo int32
	var af, r, bp, bq, K, s, br, bs, bt, ag, bu, ah, ai, t, bv, bw int32
	var bx, u, v, w, x, by, bz, bA, bB, bC, bD, L, bE, bF, bG int32
	y = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	f = l0
	N = y
	A = y
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	g = y
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	j = N
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	l = j
	D = A
k:
	aI = m.G1
	V = 0
	if base.B2i32(aI == V)|base.B2i32(g == V) != 0 {
		goto l
	}
	J = f
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	c = J
	ab = l
	h = D
o:
	bi = m.G1
	if bi != 0 {
		goto p
	}
	i = base.B2i32(c == 0)
q:
	bj = m.G1
	bk = m.G1
	if bk != 0 {
		goto r
	}
	if i != 0 {
		t = i
		goto b
	}
	if c&3 != 0 {
		t = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&2048 != 0 {
		t = p
		goto b
	}
	q = p
	ac = base.B2i32(p&16415 != 16389)
s:
	if ac != 0 {
		goto t
	}
	ad = 1
u:
	if ad != 0 {
		goto v
	}
	r = q
w:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	s = r
y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
A:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	t = s
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = ao
	N = aq
	A = ap
	goto e
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = x
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(L))) = u
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = w
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	m.StepsLeft = b
	return 0
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	g = ax
	goto g
h:
	az = m.G0
	O = 16
	B = az - O
	m.G0 = B
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = P
	aA = *(*int32)(unsafe.Add(a, uint32(P+8)))
	m.StepsLeft = b - 1
	aB = Fn6941(m, aA)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + O
	j = base.B2i32(aB != 0)
	goto i
j:
	if j != 0 {
		c = f
		ab = j
		h = A
		goto o
	}
	aD = m.G0
	C = aD - 16
	m.G0 = C
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	aE = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	m.StepsLeft = b - 1
	R = Fn6958(m, aE)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto F
	}
	k = 0
G:
	m.G0 = C + 16
	S = 0
	T = base.B2i32(k&1 == S)
	if T == S {
		goto H
	}
	m.StepsLeft = b - 1
	aH = Fn6298(m, k)
	a = m.M
	b = m.StepsLeft
	U = aH
I:
	l = U
	D = T
	goto k
F:
	aF = *(*int32)(unsafe.Add(a, uint32(R+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+32)))
	k = aG
	goto G
H:
	U = k<<8 | 14
	goto I
l:
	n = 0
	aJ = m.G1
	if aJ == 2 {
		goto J
	}
	o = f
	E = l
	F = n
	G = n
	H = 1934
	W = n
K:
	aU = m.G1
	if aU == 2 {
		goto L
	}
	X = n
M:
	a1 = m.G1
	if a1 == 0 {
		goto N
	}
	I = W
O:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(X == Y) != 0 {
		goto P
	}
	Z = o
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = m.G1
	if bg == 1 {
		u = f
		v = l
		w = D
		x = 0
		goto a
	}
	J = aa
	goto m
J:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = aO
	E = aP
	F = aQ
	G = aR
	H = aS
	W = aT
	goto K
S:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 24
	aa = 0
	goto c
L:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	X = a0
	goto M
N:
	m.StepsLeft = b - 1
	a2 = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	I = a2
	goto O
P:
	m.StepsLeft = b - 1
	a4 = Fn2194(m, o, E, F, G, H, I)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto S
	}
	Z = a4
	goto Q
R:
	aa = Z
	goto c
n:
	m.StepsLeft = b
	return J
p:
	i = ab
	goto q
r:
	q = i
	ac = h
	goto s
t:
	ad = bj
	goto u
v:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 1) != 0 {
		goto T
	}
U:
	bn = m.G1
	if bn != 0 {
		goto V
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	af = bo
W:
	r = af
	goto w
T:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bm = m.G1
	if bm == ae {
		u = c
		v = q
		w = h
		x = ae
		goto a
	}
	goto U
V:
	af = q
	goto W
x:
	if r&32768 != 0 {
		goto X
	}
	K = int32(uint32(r)>>16) & 15
Y:
	if K == 0 {
		goto Z
	}
	s = K
	goto y
X:
	bq = *(*int32)(unsafe.Add(a, uint32(c+28)))
	K = bq
	goto Y
Z:
	m.StepsLeft = b
	return 2
z:
	m.StepsLeft = b - 1
	Fn3086(m, c, 2068, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		u = c
		v = s
		w = h
		x = 2
		goto a
	}
	goto A
B:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&32768 == 0 {
		goto aa
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ah = bu
ab:
	if ah == s {
		goto ac
	}
	ai = c
ad:
	m.StepsLeft = b
	return ai
aa:
	ah = int32(uint32(ag)>>16) & 15
	goto ab
ac:
	ai = 2
	goto ad
C:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		u = c
		v = t
		w = h
		x = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3189(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aj, ak, al, am, an, z, ao, ap, aq, f, N, A, ar, as, at int32
	var au, av, aw, ax, g, ay, az, O, B, P, aA, aB, j, aC, aD, C int32
	var Q, aE, R, aF, aG, k, S, T, aH, U, l, D, aI, V, n, aJ int32
	var aK, aL, aM, aN, d, aO, aP, aQ, aR, aS, aT, o, E, F, G, H int32
	var W, aU, aV, aW, aX, aY, aZ, a0, X, a1, a2, I, a3, Y, a4, a5 int32
	var Z, a6, a7, a8, a9, ba, bb, bc, e, bd, be, bf, aa, bg, J, bh int32
	var c, ab, h, bi, i, bj, bk, p, q, ac, ad, bl, ae, bm, bn, bo int32
	var af, r, bp, bq, K, s, br, bs, bt, ag, bu, ah, ai, t, bv, bw int32
	var bx, u, v, w, x, by, bz, bA, bB, bC, bD, L, bE, bF, bG int32
	y = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	f = l0
	N = y
	A = y
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	g = y
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	j = N
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	l = j
	D = A
k:
	aI = m.G1
	V = 0
	if base.B2i32(aI == V)|base.B2i32(g == V) != 0 {
		goto l
	}
	J = f
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	c = J
	ab = l
	h = D
o:
	bi = m.G1
	if bi != 0 {
		goto p
	}
	i = base.B2i32(c == 0)
q:
	bj = m.G1
	bk = m.G1
	if bk != 0 {
		goto r
	}
	if i != 0 {
		t = i
		goto b
	}
	if c&3 != 0 {
		t = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&2048 != 0 {
		t = p
		goto b
	}
	q = p
	ac = base.B2i32(p&16415 != 16389)
s:
	if ac != 0 {
		goto t
	}
	ad = 1
u:
	if ad != 0 {
		goto v
	}
	r = q
w:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	s = r
y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
A:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	t = s
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = ao
	N = aq
	A = ap
	goto e
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = x
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(L))) = u
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = w
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	m.StepsLeft = b
	return 0
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	g = ax
	goto g
h:
	az = m.G0
	O = 16
	B = az - O
	m.G0 = B
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = P
	aA = *(*int32)(unsafe.Add(a, uint32(P+8)))
	m.StepsLeft = b - 1
	aB = Fn6941(m, aA)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + O
	j = base.B2i32(aB != 0)
	goto i
j:
	if j != 0 {
		c = f
		ab = j
		h = A
		goto o
	}
	aD = m.G0
	C = aD - 16
	m.G0 = C
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	aE = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	m.StepsLeft = b - 1
	R = Fn6958(m, aE)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto F
	}
	k = 0
G:
	m.G0 = C + 16
	S = 0
	T = base.B2i32(k&1 == S)
	if T == S {
		goto H
	}
	m.StepsLeft = b - 1
	aH = Fn6298(m, k)
	a = m.M
	b = m.StepsLeft
	U = aH
I:
	l = U
	D = T
	goto k
F:
	aF = *(*int32)(unsafe.Add(a, uint32(R+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+32)))
	k = aG
	goto G
H:
	U = k<<8 | 14
	goto I
l:
	n = 0
	aJ = m.G1
	if aJ == 2 {
		goto J
	}
	o = f
	E = l
	F = n
	G = n
	H = 1934
	W = n
K:
	aU = m.G1
	if aU == 2 {
		goto L
	}
	X = n
M:
	a1 = m.G1
	if a1 == 0 {
		goto N
	}
	I = W
O:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(X == Y) != 0 {
		goto P
	}
	Z = o
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = m.G1
	if bg == 1 {
		u = f
		v = l
		w = D
		x = 0
		goto a
	}
	J = aa
	goto m
J:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = aO
	E = aP
	F = aQ
	G = aR
	H = aS
	W = aT
	goto K
S:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 24
	aa = 0
	goto c
L:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	X = a0
	goto M
N:
	m.StepsLeft = b - 1
	a2 = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	I = a2
	goto O
P:
	m.StepsLeft = b - 1
	a4 = Fn2194(m, o, E, F, G, H, I)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto S
	}
	Z = a4
	goto Q
R:
	aa = Z
	goto c
n:
	m.StepsLeft = b
	return J
p:
	i = ab
	goto q
r:
	q = i
	ac = h
	goto s
t:
	ad = bj
	goto u
v:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 1) != 0 {
		goto T
	}
U:
	bn = m.G1
	if bn != 0 {
		goto V
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	af = bo
W:
	r = af
	goto w
T:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bm = m.G1
	if bm == ae {
		u = c
		v = q
		w = h
		x = ae
		goto a
	}
	goto U
V:
	af = q
	goto W
x:
	if r&32768 != 0 {
		goto X
	}
	K = int32(uint32(r)>>16) & 15
Y:
	if K == 0 {
		goto Z
	}
	s = K
	goto y
X:
	bq = *(*int32)(unsafe.Add(a, uint32(c+28)))
	K = bq
	goto Y
Z:
	m.StepsLeft = b
	return 2
z:
	m.StepsLeft = b - 1
	Fn3086(m, c, 1935, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		u = c
		v = s
		w = h
		x = 2
		goto a
	}
	goto A
B:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&32768 == 0 {
		goto aa
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ah = bu
ab:
	if ah == s {
		goto ac
	}
	ai = c
ad:
	m.StepsLeft = b
	return ai
aa:
	ah = int32(uint32(ag)>>16) & 15
	goto ab
ac:
	ai = 2
	goto ad
C:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		u = c
		v = t
		w = h
		x = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3192(m *base.Module, l0 int32) int32 {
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
	aX = *(*int32)(unsafe.Add(a, _consts[48]))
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
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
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
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bn = Fn2812(m, q, h, w, ag, x, P)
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
	Fn2813(m, e)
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
	ay = 17891680
af:
	C = c + 16
	D = ay
	goto s
ae:
	ay = 17891568
	goto af
t:
	m.StepsLeft = b - 1
	bK = Fn5804(m, C, D, f)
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
	Fn3086(m, d, 2069, c)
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
	bS = *(*int32)(unsafe.Add(a, _consts[12]))
	U = bS
	goto D
E:
	m.StepsLeft = b - 1
	Fn2345(m, U, 16936201, 0)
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
func Fn3210(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bS, bT, bU, bV, bW, D, bX, bY, bZ, b0, aP, aj, r, s, b1 int32
	var b2, b3, b4, b5, b6, b7, d, b8, b9, E, l, F, ca, aQ, ak, cb int32
	var cc, cd, ce, cf, aR, cg, ch, G, aS, ci, cj, ck, cl, cm, cn, co int32
	var aT, cp, aU, f, aV, cq, cr, cs, aW, ct, cu, al, cv, aX, cw, cx int32
	var cy, cz, cA, cB, cC, aY, cD, cE, cF, aZ, cG, a0, cH, cI, H, cJ int32
	var I, cK, cL, cM, cN, cO, t, cP, cQ, cR, cS, cT, c, n, am, a1 int32
	var an, cU, cV, cW, cX, cY, cZ, c0, u, c1, c2, a2, e, c3, a3, c4 int32
	var c5, o, c6, c7, v, c8, c9, a4, da, db, a5, dc, ao, ap, dd, de int32
	var a6, df, aq, dg, ar, w, dh, di, dj, J, K, dk, dl, dm, a7, as int32
	var a8, dn, do, at, dp, dq, dr, L, N, O, P, Q, ds, dt, du, dv int32
	var dw, dx, x, dy, dz, dA, a9, ba, dB, p, dC, au, dD, dE, dF, dG int32
	var dH, bb, dI, dJ, av, bc, dK, aw, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var bd, dT, dU, ax, dV, be, dW, dX, ay, dY, dZ, d0, d1, d2, d3, bf int32
	var d4, d5, d6, bg, d7, q, d8, d9, R, ea, S, eb, y, ec, ed, ee int32
	var ef, eg, T, eh, ei, ej, ek, U, bh, bi, bj, el, em, en, eo, ep int32
	var eq, er, bk, es, et, az, bl, bm, bn, bo, bp, eu, V, ev, bq, W int32
	var br, X, ew, bs, ex, bt, bu, bv, bw, bx, ey, aA, aB, ez, by, eA int32
	var eB, eC, eD, eE, eF, eG, eH, Y, eI, eJ, eK, eL, Z, eM, z, eN int32
	var eO, eP, eQ, eR, eS, eT, g, eU, eV, eW, eX, eY, eZ, e0, e1, bz int32
	var e2, e3, bA, aC, e4, aD, bB, aE, aF, e5, bC, e6, bD, A, e7, e8 int32
	var e9, fa, fb, bE, fc, fd, fe, ff, fg, aG, fh, B, fi, fj, aa, fk int32
	var fl, fm, fn, fo, ab, fp, fq, fr, fs, ac, aH, aI, aJ, ft, fu, fv int32
	var fw, fx, fy, fz, aK, fA, fB, ad, fC, bF, bG, fD, fE, C, fF, fG int32
	var fH, fI, aL, aM, aN, fJ, fK, bH, fL, bI, fM, bJ, bK, bL, bM, bN int32
	var fN, fO, fP, fQ, fR, fS, ae, fT, fU, fV, bO, fW, bP, af, fX, fY int32
	var ag, fZ, f0, aO, f1, bQ, f2, f3, f4, f5, bR, f6, h, i, j, k int32
	var f7, f8, f9, ga, gb, gc, ah, gd, ge, gf int32
	ai = 0
	bS = m.G1
	if bS == 2 {
		goto q
	}
	aP = l0
	aj = l1
	r = ai
	s = ai
r:
	b1 = m.G1
	if b1 == 2 {
		goto s
	}
	d = ai
t:
	b8 = m.G1
	if b8 == 0 {
		goto u
	}
	l = aP
	F = aj
v:
	ca = m.G1
	aQ = 0
	if base.B2i32(ca == aQ)|base.B2i32(d == aQ) != 0 {
		goto w
	}
	a0 = F
x:
	cH = m.G1
	if cH == 0 {
		goto y
	}
	H = a0
z:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
	p = H
B:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	q = s
D:
	d8 = m.G1
	if d8 == 0 {
		goto E
	}
	R = r
F:
	ea = m.G1
	if ea == 0 {
		goto G
	}
	S = R
H:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
J:
	Z = S
K:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
	B = p
M:
	fi = m.G1
	if fi|B != 0 {
		goto N
	}
	af = 2
O:
	fX = m.G1
	if fX == 0 {
		goto P
	}
Q:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(d == 6) != 0 {
		goto R
	}
	bR = af
S:
	f6 = m.G1
	if f6 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(D)))
	bY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aP = bX
	aj = b0
	r = bY
	s = bZ
	goto r
a:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = k
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = l
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = j
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 16
	m.StepsLeft = b
	return 0
s:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	d = b7
	goto t
u:
	b9 = m.G0
	E = b9 - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aj
	l = E
	F = E + 8
	goto v
w:
	ak = 0
	cb = m.G1
	if cb == 2 {
		goto U
	}
	G = F
	aS = ak
V:
	ci = m.G1
	if ci == 2 {
		goto W
	}
	aT = ak
X:
	cp = m.G1
	if cp == 0 {
		goto Y
	}
	f = aS
	aV = ak
Z:
	cq = m.G1
	if cq == 0 {
		goto aa
	}
ab:
	cs = m.G1
	aW = 0
	if base.B2i32(cs == aW)|base.B2i32(aT == aW) != 0 {
		goto ac
	}
	al = f
ad:
	cv = m.G1
	if cv == 0 {
		goto ae
	}
af:
	aX = al
ag:
	cw = m.G1
	if cw == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cG = m.G1
	if cG == 1 {
		h = F
		i = r
		j = s
		k = 0
		goto a
	}
	a0 = aZ
	goto x
U:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aR)))
	ch = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	G = cg
	aS = ch
	goto V
ai:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = G
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = f
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	aZ = 0
	goto e
W:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aT = co
	goto X
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	f = aU
	aV = base.B2i32(aU == 0)
	goto Z
aa:
	if aV != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if cr&31 == 5 {
		aX = f
		goto ag
	}
f:
	goto ab
ac:
	m.StepsLeft = b - 1
	ct = Fn4447(m, f, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto ai
	}
	al = ct
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(G))) = al
	goto af
ah:
	aZ = aX
	goto e
y:
	cI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = cI
	goto z
A:
	I = 0
	cK = m.G1
	if cK == 2 {
		goto aj
	}
	c = H
	n = 16861111
	am = I
	a1 = I
	an = I
ak:
	cU = m.G1
	if cU == 2 {
		goto al
	}
	u = I
am:
	c1 = m.G1
	if c1 == 0 {
		goto an
	}
	e = a1
ao:
	c3 = m.G1
	a3 = 0
	if base.B2i32(c3 == a3)|base.B2i32(u == a3) != 0 {
		goto ap
	}
	o = am
aq:
	c6 = m.G1
	if c6 == 0 {
		goto ar
	}
	v = an
as:
	c8 = m.G1
	if c8 == 0 {
		goto at
	}
	ap = o
au:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(u == 1) != 0 {
		goto av
	}
	aq = c
aw:
	dg = m.G1
	if dg == 0 {
		goto ax
	}
	ar = aq
	w = ap
g:
	dh = m.G1
	if dh == 0 {
		goto ay
	}
	J = ar
	K = n
az:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(u == 2) != 0 {
		goto aA
	}
aB:
	dm = m.G1
	if dm == 0 {
		goto aC
	}
	a7 = J
	as = K
	a8 = w
aD:
	dn = m.G1
	if dn == 0 {
		goto aE
	}
	at = a7
aF:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(u == 3) != 0 {
		goto aG
	}
aH:
	dr = m.G1
	if dr == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ba = 1
	dB = m.G1
	if dB == ba {
		h = H
		i = r
		j = s
		k = ba
		goto a
	}
	p = a9
	goto B
aj:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 20
	cO = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(t)))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cP
	n = cT
	am = cQ
	a1 = cR
	an = cS
	goto ak
b:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = Q
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = P
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 20
	a9 = 0
	goto h
al:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	u = c0
	goto am
an:
	c2 = m.G0
	a2 = c2 - 32
	m.G0 = a2
	e = a2
	goto ao
ap:
	m.StepsLeft = b - 1
	c4 = Fn1921(m, c)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		L = c
		N = n
		O = am
		P = an
		Q = 0
		goto b
	}
	o = c4
	goto aq
ar:
	c7 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	v = base.B2i32(c7 != 1)
	goto as
at:
	if v != 0 {
		ar = c
		w = o
		goto g
	}
	m.StepsLeft = b - 1
	c9 = Fn1916(m, o)
	a = m.M
	b = m.StepsLeft
	if c9 != 0 {
		ar = c
		w = o
		goto g
	}
	a4 = c + 16
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if da&32 != 0 {
		goto aJ
	}
	a5 = a4
aK:
	dc = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	ao = Fn8192(m, a5, 0, dc)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		a7 = c
		as = n
		a8 = ao
		goto aD
	}
	ap = ao
	goto au
aJ:
	db = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = db
	goto aK
av:
	m.StepsLeft = b - 1
	de = Fn5971(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	df = m.G1
	if df == a6 {
		L = c
		N = n
		O = ap
		P = v
		Q = a6
		goto b
	}
	aq = de
	goto aw
ax:
	m.G0 = e + 32
	a9 = aq
	goto h
ay:
	di = *(*int32)(unsafe.Add(a, uint32(w+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = di
	dj = *(*int32)(unsafe.Add(a, _consts[12]))
	J = dj
	K = e + 16
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16808520, K)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		L = J
		N = K
		O = w
		P = v
		Q = 2
		goto b
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	do = *(*int32)(unsafe.Add(a, _consts[12]))
	at = do
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2345(m, at, 16852090, e)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		L = at
		N = as
		O = a8
		P = v
		Q = 3
		goto b
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	au = 0
	dD = m.G1
	if dD == 2 {
		goto aL
	}
	av = au
	bc = au
aM:
	dK = m.G1
	if dK != 0 {
		goto aN
	}
	aw = 0
aO:
	dL = m.G1
	dM = m.G1
	if dM == 2 {
		goto aP
	}
	bd = au
aQ:
	if base.B2i32(dL == 0)|base.B2i32(bd == 0) != 0 {
		goto aR
	}
	ax = av
aS:
	dV = m.G1
	if dV == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d7 = m.G1
	if d7 == 1 {
		h = p
		i = r
		j = s
		k = 2
		goto a
	}
	q = bg
	goto D
aL:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 8
	dH = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(bb)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	av = dJ
	bc = dI
	goto aM
aU:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = aw
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = av
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 8
	bg = 0
	goto i
aN:
	aw = bc
	goto aO
aP:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bd = dS
	goto aQ
aR:
	m.StepsLeft = b - 1
	dT = Fn1965(m)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto aU
	}
	ax = dT
	goto aS
aT:
	if ax < 0 {
		ay = aw
		goto j
	}
	be = ax & 16777215
	dW = *(*int32)(unsafe.Add(a, _consts[50]))
	if dW <= be {
		ay = 0
		goto j
	}
	dX = *(*int32)(unsafe.Add(a, uint32(be<<4)+uint32(_consts[51])))
	ay = dX
j:
	bg = ay
	goto i
E:
	d9 = *(*int32)(unsafe.Add(a, _consts[44]))
	R = d9
	goto F
G:
	if R != 0 {
		Z = R
		goto K
	}
	S = l + 12
	goto H
I:
	y = 0
	ec = m.G1
	if ec == 2 {
		goto aV
	}
	U = S
	bh = y
	bi = y
	bj = y
aW:
	el = m.G1
	if el == 2 {
		goto aX
	}
	bk = y
aY:
	es = m.G1
	if es == 0 {
		goto aZ
	}
	bq = y
	W = bh
	br = bi
	X = bj
a0:
	ew = m.G1
	if ew == 0 {
		goto a1
	}
	aB = br
a2:
	ez = m.G1
	by = 0
	if base.B2i32(ez == by)|base.B2i32(bk == by) != 0 {
		goto a3
	}
k:
	eB = m.G1
	if eB == 0 {
		goto a4
	}
l:
	eL = m.G1
	if eL == 1 {
		h = p
		i = S
		j = q
		k = 3
		goto a
	}
	goto J
aV:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 16
	eg = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(T)))
	ei = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = eh
	bh = ek
	bi = ei
	bj = ej
	goto aW
a5:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 16
	goto l
aX:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bk = er
	goto aY
aZ:
	et = m.G0
	az = et - 16
	m.G0 = az
	bl = *(*int32)(unsafe.Add(a, _consts[38]))
	bm = *(*int32)(unsafe.Add(a, _consts[44]))
	if bm != 0 {
		V = bm
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bn
	bo = 0
	bp = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	if bp == bo {
		V = bo
		goto m
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	V = eu
m:
	ev = *(*int32)(unsafe.Add(a, uint32(bl+44)))
	bq = base.B2i32(V != ev)
	W = az
	br = V
	X = bl
	goto a0
a1:
	if bq == 0 {
		goto a6
	}
	bu = *(*int32)(unsafe.Add(a, _consts[44]))
	if bu != 0 {
		aA = bu
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bv
	bw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(bv+28)))
	if bx == bw {
		aA = bw
		goto n
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	aA = ey
n:
	aB = aA
	goto a2
a6:
	bs = X + 48
	ex = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = ex + 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	*(*int32)(unsafe.Add(a, uint32(U))) = bt
	goto k
a3:
	m.StepsLeft = b - 1
	Fn7437(m, aB, X, U)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto a5
	}
	goto k
a4:
	m.G0 = W + 16
	goto l
L:
	z = 0
	eN = m.G1
	if eN == 2 {
		goto a7
	}
	g = p
a8:
	eU = m.G1
	eV = m.G1
	if eV == 2 {
		goto a9
	}
	bz = z
ba:
	if base.B2i32(eU == 0)|base.B2i32(bz == 0) != 0 {
		goto bb
	}
bc:
	e3 = m.G1
	if e3 == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fh = m.G1
	if fh == 1 {
		h = p
		i = Z
		j = q
		k = 4
		goto a
	}
	B = aG
	goto M
a7:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	g = eT
	goto a8
be:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = 0
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + bE
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = g
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + bE
	aG = 0
	goto d
a9:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	bz = e1
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn8079(m)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		goto be
	}
	goto bc
bd:
	m.StepsLeft = b - 1
	bA = Fn8196(m, g, 61)
	a = m.M
	b = m.StepsLeft
	if g == bA {
		goto bf
	}
	aC = bA - g
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aC+g))))
	if e4 != 0 {
		A = z
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, _consts[52]))
	if aD == 0 {
		A = z
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bB == 0 {
		A = z
		goto c
	}
	aE = bB
	aF = aD + 4
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	e5 = Fn8204(m, g, aE, aC)
	a = m.M
	b = m.StepsLeft
	if e5 == 0 {
		goto bh
	}
bi:
	bD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bD != 0 {
		aE = bD
		aF = aF + 4
		goto bg
	}
	A = z
c:
	aG = A
	goto d
bf:
	aG = 0
	goto d
bj:
	A = bC + 1
	goto c
bh:
	bC = aE + aC
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if e6 == 61 {
		goto bj
	}
	goto bi
N:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(d == 5) != 0 {
		goto bk
	}
	bP = B
bl:
	af = bP
	goto O
bk:
	aa = 0
	fk = m.G1
	if fk == 2 {
		goto bm
	}
	ac = B
	aH = aa
	aI = aa
	aJ = aa
bn:
	ft = m.G1
	if ft == 2 {
		goto bo
	}
	aK = aa
bp:
	fA = m.G1
	if fA == 0 {
		goto bq
	}
	ad = ac
br:
	fC = m.G1
	bF = 0
	if base.B2i32(fC == bF)|base.B2i32(aK == bF) != 0 {
		goto bs
	}
bt:
	fE = m.G1
	if fE == 0 {
		goto bu
	}
	C = ad
bv:
	fF = m.G1
	if fF == 0 {
		goto bw
	}
	aL = aH
	aM = aI
	aN = aJ
bx:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(aK == 1) != 0 {
		goto by
	}
	bI = C
bz:
	fM = m.G1
	if fM == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fW = m.G1
	if fW == 1 {
		h = B
		i = Z
		j = q
		k = 5
		goto a
	}
	bP = bO
	goto bl
bm:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 16
	fo = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(ab)))
	fq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = fp
	aH = fs
	aI = fq
	aJ = fr
	goto bn
p:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = bN
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bJ
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bK
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 16
	bO = 0
	goto o
bo:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	aK = fz
	goto bp
bq:
	if ac != 0 {
		C = ac
		goto bv
	}
	fB = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = fB
	goto br
bs:
	bG = 0
	m.StepsLeft = b - 1
	Fn2345(m, ad, 16831967, bG)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		bJ = ad
		bK = aH
		bL = aI
		bM = aJ
		bN = bG
		goto p
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	fG = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	fH = Fn8202(m, C)
	a = m.M
	b = m.StepsLeft
	fI = *(*int32)(unsafe.Add(a, _consts[53]))
	aL = fH
	aM = fI
	aN = fG
	goto bx
by:
	m.StepsLeft = b - 1
	fK = Fn5881(m, aN, C, aL, aM)
	a = m.M
	b = m.StepsLeft
	bH = 1
	fL = m.G1
	if fL == bH {
		bJ = C
		bK = aL
		bL = aM
		bM = aN
		bN = bH
		goto p
	}
	bI = fK
	goto bz
bA:
	bO = bI
	goto o
P:
	fY = *(*int32)(unsafe.Add(a, _consts[44]))
	if fY == 0 {
		goto bB
	}
bC:
	goto Q
bB:
	ag = *(*int32)(unsafe.Add(a, _consts[38]))
	fZ = *(*int32)(unsafe.Add(a, uint32(ag+184)))
	f0 = *(*int32)(unsafe.Add(a, uint32(ag+44)))
	if fZ == f0 {
	}
	aO = ag + 48
	f1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	bQ = f1 - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bQ
	*(*int32)(unsafe.Add(a, uint32(l+12))) = bQ
	f2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if f2 == 0 {
		goto bD
	}
bE:
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(ag+44))) = 0
	goto bE
R:
	m.StepsLeft = b - 1
	f4 = Fn3158(m, af, q)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		h = af
		i = Z
		j = q
		k = 6
		goto a
	}
	bR = f4
	goto S
T:
	m.G0 = l + 16
	m.StepsLeft = b
	return bR
}
func Fn3250(m *base.Module, l0 int32) int32 {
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
	aX = *(*int32)(unsafe.Add(a, _consts[48]))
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
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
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
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bn = Fn2812(m, q, h, w, ag, x, P)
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
	Fn2813(m, e)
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
	ay = 17891680
af:
	C = c + 16
	D = ay
	goto s
ae:
	ay = 17891568
	goto af
t:
	m.StepsLeft = b - 1
	bK = Fn5804(m, C, D, f)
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
	Fn3086(m, d, 2086, c)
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
	bS = *(*int32)(unsafe.Add(a, _consts[12]))
	U = bS
	goto D
E:
	m.StepsLeft = b - 1
	Fn2345(m, U, 16936201, 0)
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
func Fn3280(m *base.Module, l0 int32, l1 int32) int32 {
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
	bK = Fn3283(m, n)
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
	b7 = Fn4447(m, j, 5, 16845851, 3377)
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
	cF = Fn4447(m, k, 5, 16845851, 3377)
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
	o = 16861111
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
	dg = Fn1921(m, c)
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
	dl = Fn1916(m, p)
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
	ao = Fn8192(m, a9, 0, do)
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
	dq = Fn5971(m, c)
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
	dv = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = dv
	R = f + 16
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2345(m, Q, 16808520, R)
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
	dA = *(*int32)(unsafe.Add(a, _consts[12]))
	at = dA
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn2345(m, at, 16852090, f)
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
	q = 16851746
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
	eb = Fn1921(m, d)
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
	eg = Fn1916(m, r)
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
	aw = Fn8192(m, bi, 0, ej)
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
	el = Fn5971(m, d)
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
	eq = *(*int32)(unsafe.Add(a, _consts[12]))
	Z = eq
	aa = g + 16
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn2345(m, Z, 16808520, aa)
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
	ev = *(*int32)(unsafe.Add(a, _consts[12]))
	aB = ev
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn2345(m, aB, 16852090, g)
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
	Fn3155(m, l, aC)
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
		*(*int32)(unsafe.Add(a, _consts[54])) = bn
		*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(bn)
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
func Fn3343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, aM, aN, aO, aP, aQ, k, aR, aS, aT, aU, al, l, d, n, aV int32
	var aW, aX, aY, aZ, a0, a1, o, a2, g, a3, a4, am, an, U, v, h int32
	var a5, w, V, W, a6, ao, a7, a8, ap, a9, aq, ba, X, bb, x, y int32
	var Y, bc, z, bd, be, bf, bg, bh, A, bi, bj, bk, bl, c, ar, i int32
	var as, bm, bn, bo, bp, bq, br, bs, Z, bt, j, f, bu, bv, at, au int32
	var aa, p, q, bw, B, ab, ac, bx, av, by, bz, aw, bA, ax, ad, bB int32
	var ay, az, ae, C, af, ag, bC, r, D, E, F, bD, aA, bE, bF, aB int32
	var aC, aD, aE, aF, bG, bH, bI, bJ, bK, bL, G, bM, bN, bO, aG, aH int32
	var bP, s, bQ, bR, H, bS, aI, aJ, ah, bT, bU, bV, aK, ai, bW, I int32
	var J, t, K, bX, bY, bZ, L, N, O, P, Q, b0, b1, b2, b3, b4 int32
	var b5, u, b6, b7, b8 int32
	var b9, e, aj, R, aL, S, T int64
	ak = 0
	aM = m.G1
	if aM == 2 {
		goto g
	}
	al = l0
	l = l1
	d = l2
	n = ak
	e = 0
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	o = ak
j:
	a2 = m.G1
	if a2 != 0 {
		goto k
	}
	g = base.B2i32(d == 0)
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	U = g
	v = l
	h = n
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	W = U
p:
	a6 = m.G1
	ao = 0
	if base.B2i32(a6 == ao)|base.B2i32(o == ao) != 0 {
		goto q
	}
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	ap = W
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	x = ap
	y = v
	Y = d
v:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	s = Y
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	H = y
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	ah = x
	R = e
B:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 2) != 0 {
		goto C
	}
	aK = ah
D:
	ai = aK
	aL = R
E:
	bW = m.G1
	if bW == 0 {
		goto F
	}
	I = ai
	J = H
	t = s
	K = h
	S = aL
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(k)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	al = aR
	l = aU
	d = aS
	n = aT
	e = b9
	goto h
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = Q
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = P
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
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
	o = a1
	goto j
k:
	g = al
	goto l
m:
	if g != 0 {
		I = g
		J = l
		t = d
		K = n
		S = e
		goto b
	}
	if d&3 != 0 {
		I = g
		J = l
		t = d
		K = n
		S = e
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a4&31 != 12 {
		I = g
		J = l
		t = d
		K = n
		S = e
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16)))
	an = am & -2
	U = an
	v = an
	h = am
	goto n
o:
	w = U
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 17891756 {
		ap = w
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if V != 0 {
		w = V
		goto J
	}
	W = V
	goto p
q:
	m.StepsLeft = b - 1
	Fn2371(m, v, 17891756)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		L = W
		N = v
		O = d
		P = h
		T = e
		Q = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aq = d + 20
	if h&1 == 0 {
		goto K
	}
	X = aq
L:
	bb = *(*int32)(unsafe.Add(a, uint32(X)))
	x = 2
	y = bb
	Y = X
	goto v
K:
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	X = ba
	goto L
w:
	z = 0
	bd = m.G1
	if bd == 2 {
		goto M
	}
	c = y
	ar = z
	i = z
	as = z
N:
	bm = m.G1
	if bm == 2 {
		goto O
	}
	Z = z
P:
	bt = m.G1
	if bt == 0 {
		goto Q
	}
	j = ar
	f = as
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
	aa = j
	p = i
	q = f
T:
	bw = m.G1
	if bw == 0 {
		goto U
	}
	ac = aa
V:
	bx = m.G1
	av = 0
	if base.B2i32(bx == av)|base.B2i32(Z == av) != 0 {
		goto W
	}
X:
	bz = m.G1
	if bz == 0 {
		goto Y
	}
	aw = ac
Z:
	bA = m.G1
	if bA == 0 {
		goto aa
	}
	ay = c
	az = aw
ab:
	ae = ay
	C = az
	af = p
	ag = q
d:
	bC = m.G1
	if bC == 0 {
		goto ac
	}
	r = ae
	D = C
	E = af
	F = ag
c:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(Z == 1) != 0 {
		goto ad
	}
ae:
	bF = m.G1
	if bF == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aH = 1
	bP = m.G1
	if bP == aH {
		L = x
		N = y
		O = Y
		P = h
		T = e
		Q = aH
		goto a
	}
	s = aG
	goto x
M:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	bj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c = bi
	ar = bj
	i = bl
	as = bk
	goto N
f:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aF
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aB
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aD
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	aG = 0
	goto e
O:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	Z = bs
	goto P
Q:
	j = 0
	f = base.B2i32(c == 2)
	goto R
S:
	if f != 0 {
		ae = c
		C = j
		af = i
		ag = f
		goto d
	}
	if c == 0 {
		r = c
		D = j
		E = i
		F = f
		goto c
	}
	if c&3 != 0 {
		r = c
		D = j
		E = i
		F = f
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv&31 != 12 {
		r = c
		D = j
		E = i
		F = f
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	au = at & -2
	aa = au
	p = at
	q = au
	goto T
U:
	B = aa
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 18003964 {
		aw = B
		goto Z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if ab != 0 {
		B = ab
		goto ag
	}
	ac = ab
	goto V
W:
	m.StepsLeft = b - 1
	Fn2371(m, q, 18003964)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		aB = c
		aC = ac
		aD = p
		aE = q
		aF = 0
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ax = c + 20
	ad = p & 1
	if ad != 0 {
		ae = ad
		C = ax
		af = p
		ag = q
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = ad
	az = bB
	goto ab
ac:
	aG = C
	goto e
ad:
	m.StepsLeft = b - 1
	Fn2372(m, r, 16892669)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bE = m.G1
	if bE == aA {
		aB = r
		aC = D
		aD = E
		aE = F
		aF = aA
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(s+20))))
	H = base.B2i32(bR&16 == 0)
	goto z
A:
	if H != 0 {
		ai = x
		aL = e
		goto E
	}
	aj = *(*int64)(unsafe.Add(a, uint32(s+24)))
	aI = base.B2i32(1073741823 < uint64(aj))
	if aI != 0 {
		ah = aI
		R = aj
		goto B
	}
	aJ = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(aj)<<(uint(aJ)%32) | aJ
C:
	m.StepsLeft = b - 1
	bU = Fn1640(m, R)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		L = ah
		N = H
		O = s
		P = h
		T = R
		Q = 2
		goto a
	}
	aK = bU
	goto D
F:
	m.StepsLeft = b
	return ai
G:
	m.StepsLeft = b - 1
	Fn2372(m, t, 16866328)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		L = I
		N = J
		O = t
		P = K
		T = S
		Q = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3403(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	am = Fn2889(m, k, y)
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
		as = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn2345(m, u, 16880492, 0)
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
func Fn3415(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ap, aq, ar, as, at, E, au, av, d, F, aw, ax, ay, az, aA int32
	var aB, aC, G, aD, aE, k, H, l, I, J, g, c, K, r, L, N int32
	var O, aF, s, aG, n, aH, o, aI, P, p, aJ, t, e, Q, R, S int32
	var T, u, U, V, W, v, X, Y, aK, h, Z, aa, w, x, ab, i int32
	var j, ac, ad, ae, y, z, A, af, ag, ah, ai, q, aj, ak, al, f int32
	var am, aL, B, C, aM, an, aN, aO, aP, aQ, aR, aS, aT, aU, ao, aV int32
	var aW, aX int32
	D = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	d = l0
	F = D
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	G = D
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	B = d
	C = F
l:
	aM = m.G1
	an = 0
	if base.B2i32(aM == an)|base.B2i32(G == an) != 0 {
		goto m
	}
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 8
	at = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	av = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = au
	F = av
	goto h
p:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = B
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = C
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	m.StepsLeft = b
	return 0
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	G = aC
	goto j
k:
	aE = m.G0
	k = aE - 16
	m.G0 = k
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch H - 97 {
	case 0:
		goto q
	default:
	case 17:
		l = 1
		goto f
	case 22:
		goto r
	}
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	aL = *(*int32)(unsafe.Add(a, _consts[12]))
	B = aL
	C = k
	goto l
f:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if I == 0 {
		f = l
		goto a
	}
	J = d + 2
	g = l
	c = J
	K = I
	r = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = K & 255
	switch L - 98 {
	case 0:
		q = 4
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21:
		goto b
	case 18:
		goto t
	case 22:
		goto u
	default:
	}
	switch L - 43 {
	case 0:
		goto v
	default:
		goto b
	case 15:
		goto w
	}
q:
	l = 194
	goto f
r:
	l = 2178
	goto f
a:
	am = 4100
	if f&am == am {
		goto b
	}
	m.G0 = k + 16
	m.StepsLeft = b
	return f
x:
	f = ak
	goto a
c:
	aj = 1
	ak = g | q
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if al != 0 {
		g = ak
		c = c + aj
		K = al
		r = r + aj
		goto s
	}
	goto x
t:
	q = 4096
	goto c
w:
	N = 58
	m.StepsLeft = b - 1
	O = Fn8196(m, c, N)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aF == N {
		goto y
	}
	s = 0
z:
	if s != 0 {
		goto A
	}
	if c&3 == 0 {
		e = c
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aG == 0 {
		goto B
	}
	n = c + 1
	if n&3 == 0 {
		e = n
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aH == 0 {
		h = n
		goto e
	}
	o = c + 2
	if o&3 == 0 {
		e = o
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aI == 0 {
		h = o
		goto e
	}
	P = 3
	p = c + P
	if p&P == 0 {
		e = p
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aJ == 0 {
		h = p
		goto e
	}
	t = c + 4
	if t&3 != 0 {
		h = t
		goto e
	}
	e = t
d:
	Q = e - 5
	R = e - 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 4
	T = Q + S
	u = R + S
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = -2139062144
	if (16843008-U|U)&V == V {
		Q = T
		R = u
		goto C
	}
	W = T
	v = u
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 1
	Y = W + X
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aK != 0 {
		W = Y
		v = v + X
		goto D
	}
	h = Y
e:
	Z = h - c
E:
	aa = Z
F:
	if aa < 5 {
		f = g
		goto a
	}
	w = c
	x = 17892318
	ab = 4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if j != 0 {
		goto H
	}
	ac = 0
I:
	if ac == 0 {
		goto J
	}
	if uint32((i-65)&255) < 26 {
		goto K
	}
	y = i
L:
	if uint32((j-65)&255) < 26 {
		goto M
	}
	z = j
N:
	if y == z&255 {
		goto O
	}
	if base.I32_extend8_s(z) < base.I32_extend8_s(y) {
		goto P
	}
	ag = -1
Q:
	ah = ag
R:
	ai = ah
S:
	if ai != 0 {
		f = g
		goto a
	}
	f = g | 1048576
	goto a
u:
	if base.B2i32(H == 119) == 0 {
		goto b
	}
	q = 1024
	goto c
v:
	q = 3
	goto c
y:
	s = O
	goto z
A:
	aa = s - r
	goto F
B:
	Z = 0
	goto E
H:
	ac = i
	goto I
J:
	if j&255 != 0 {
		goto T
	}
	ad = 0
U:
	if i != 0 {
		goto V
	}
	ae = ad
W:
	ai = ae
	goto S
T:
	ad = -1
	goto U
V:
	ae = 1
	goto W
K:
	y = i | 32
	goto L
M:
	z = j | 32
	goto N
O:
	A = 1
	af = ab - A
	if af == 0 {
		ah = 0
		goto R
	}
	w = w + A
	x = x + A
	ab = af
	goto G
P:
	ag = 1
	goto Q
m:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16807189, C)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto p
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, be, bf, bg, bh, bi, y, bj, bk, bl, bm, bn, d, z, aC, Z int32
	var aD, bo, bp, bq, br, bs, bt, bu, h, bv, H, bw, aE, aF, i, aG int32
	var q, bx, by, I, bz, aH, aa, bA, bB, bC, bD, bE, ab, bF, bG, bH int32
	var J, K, A, bI, bJ, bK, bL, bM, bN, bO, g, bP, aI, ac, bQ, bR int32
	var L, bS, bT, aJ, bU, c, bV, bW, B, bX, aK, bY, bZ, b0, aL, r int32
	var b1, b2, ad, b3, aM, aN, N, b4, b5, b6, O, b7, C, ae, b8, b9 int32
	var ca, D, cb, cc, af, cd, ce, cf, ag, cg, aO, aP, aQ, ch, ci, cj int32
	var aR, P, ck, j, k, l, n, cl, cm, cn, co, cp, cq, ah, cr, cs int32
	var ct, aS, cu, Q, cv, ai, cw, cx, cy, cz, cA, aj, cB, cC, cD, e int32
	var aT, ak, cE, cF, cG, cH, cI, cJ, cK, al, cL, cM, aU, aV, cN, am int32
	var an, cO, aW, ao, cP, cQ, o, cR, ap, cS, cT, cU, cV, aX, cW, aY int32
	var aZ, cX, a0, a1, a2, cY, cZ, c0, c1, c2, c3, aq, c4, c5, c6, ar int32
	var a3, c7, R, c8, c9, da, E, db, a4, as, a5, at, dc, au, dd, av int32
	var de, aw, df, dg, dh, di, dj, S, dk, dl, dm, dn, p, T, a6, ax int32
	var do, dp, dq, dr, ds, dt, du, ay, dv, dw, U, dx, a7, dy, dz, f int32
	var dA, az, dB, dC, a8, dD, dE, a9, dF, ba, bb, bc, dG, dH, dI, dJ int32
	var dK, dL, V, dM, dN, dO, aA, dP, bd, W, X, F, dQ, dR, dS, s int32
	var dT, aB, dU, dV, dW, dX, dY, dZ, t, u, v, w, x, d0, d1, d2 int32
	var d3, d4, d5, G, d6, d7, d8 int32
	_ = dX
	Y = 0
	be = m.G1
	if be == 2 {
		goto n
	}
	d = l0
	z = l1
	aC = l2
	Z = Y
	aD = Y
o:
	bo = m.G1
	if bo == 2 {
		goto p
	}
	h = Y
q:
	bv = m.G1
	if bv != 0 {
		goto r
	}
	H = base.B2i32(0 < d)
s:
	bw = m.G1
	if bw == 0 {
		goto t
	}
	aE = H
	aF = aD
u:
	i = aE
	aG = Z
	q = aF
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = m.G1
	if bx == 0 {
		goto w
	}
	I = aG
x:
	bz = m.G1
	aH = 0
	if base.B2i32(bz == aH)|base.B2i32(h == aH) != 0 {
		goto y
	}
	Q = I
z:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	R = Q
B:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	E = R
D:
	db = m.G1
	if db == 0 {
		goto E
	}
	a5 = i
	at = q
F:
	dc = m.G1
	if dc == 0 {
		goto G
	}
	av = a5
H:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	bd = at
J:
	W = av
	X = E
	F = bd
i:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	s = W
L:
	dT = m.G1
	if dT != 0 {
		goto M
	}
	aB = base.B2i32(s == 0)
N:
	dU = m.G1
	if dU == 0 {
		goto O
	}
P:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(h == 5) != 0 {
		goto Q
	}
c:
	dZ = m.G1
	if dZ == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	bk = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = bj
	z = bn
	aC = bk
	Z = bl
	aD = bm
	goto o
b:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = x
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(G))) = t
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = w
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 20
	m.StepsLeft = b
	return 0
p:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	h = bu
	goto q
r:
	H = aC
	goto s
t:
	if H == 0 {
		W = H
		X = Z
		F = 2
		goto i
	}
	aE = z
	aF = d
	goto u
w:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	I = by
	goto x
y:
	aa = 0
	bA = m.G1
	if bA == 2 {
		goto S
	}
	J = I
	K = aa
	A = aa
T:
	bI = m.G1
	if bI == 2 {
		goto U
	}
	g = aa
V:
	bP = m.G1
	aI = 0
	if base.B2i32(bP == aI)|base.B2i32(g == aI) != 0 {
		goto W
	}
	L = J
X:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 1) != 0 {
		goto Y
	}
	c = L
Z:
	bV = m.G1
	if bV == 0 {
		goto aa
	}
	B = K
ab:
	bX = m.G1
	if B != 0 {
		goto ac
	}
	aK = 1
ad:
	if aK != 0 {
		goto ae
	}
	r = B
af:
	b1 = m.G1
	if b1 == 0 {
		goto ag
	}
	ad = A
ah:
	b3 = m.G1
	if b3|ad == 0 {
		goto ai
	}
	N = ad
aj:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 3) != 0 {
		goto ak
	}
	O = r
al:
	b7 = m.G1
	if b7 == 0 {
		goto am
	}
	C = O
	ae = N
an:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 4) != 0 {
		goto ao
	}
	D = ae
ap:
	cb = m.G1
	if cb == 0 {
		goto aq
	}
	af = C
ar:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 5) != 0 {
		goto as
	}
	ag = af
at:
	cg = m.G1
	if ag != 0 {
		goto au
	}
	aO = 1
av:
	if aO == 0 {
		P = c
		goto d
	}
	aP = ag
	aQ = D
aw:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 6) != 0 {
		goto ax
	}
	aR = c
ay:
	P = aR
d:
	ck = m.G1
	if ck == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cu = m.G1
	if cu == 1 {
		t = d
		u = i
		v = I
		w = q
		x = 0
		goto b
	}
	Q = aS
	goto z
S:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ab)))
	bG = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	J = bF
	K = bH
	A = bG
	goto T
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = n
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = j
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = l
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
	aS = 0
	goto j
U:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	g = bO
	goto V
W:
	ac = 0
	m.StepsLeft = b - 1
	bQ = Fn7065(m, J, 2865, ac, ac)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = J
		k = K
		l = A
		n = ac
		goto a
	}
	L = bQ
	goto X
Y:
	m.StepsLeft = b - 1
	bT = Fn5940(m, L)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bU = m.G1
	if bU == aJ {
		j = L
		k = K
		l = A
		n = aJ
		goto a
	}
	c = bT
	goto Z
aa:
	m.StepsLeft = b - 1
	bW = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	B = bW
	goto ab
ac:
	aK = bX
	goto ad
ae:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 2) != 0 {
		goto aA
	}
	aL = B
aB:
	r = aL
	goto af
aA:
	m.StepsLeft = b - 1
	bZ = Fn1968(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		j = c
		k = B
		l = A
		n = 2
		goto a
	}
	aL = bZ
	goto aB
ag:
	b2 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	ad = base.B2i32(b2 != 1)
	goto ah
ai:
	m.StepsLeft = b - 1
	aM = Fn1916(m, r)
	a = m.M
	b = m.StepsLeft
	aN = base.B2i32(aM == 0)
	if aM == 0 {
		C = r
		ae = aN
		goto an
	}
	N = aN
	goto aj
ak:
	m.StepsLeft = b - 1
	b5 = Fn5896(m, c)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		j = c
		k = r
		l = N
		n = 3
		goto a
	}
	O = b5
	goto al
am:
	if O == 0 {
		aP = O
		aQ = N
		goto aw
	}
	P = c
	goto d
ao:
	m.StepsLeft = b - 1
	b9 = Fn1921(m, c)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		j = c
		k = C
		l = ae
		n = 4
		goto a
	}
	D = b9
	goto ap
aq:
	cc = base.B2i32(C == D)
	if C == D {
		P = c
		goto d
	}
	af = cc
	goto ar
as:
	m.StepsLeft = b - 1
	ce = Fn5896(m, c)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		j = c
		k = af
		l = D
		n = 5
		goto a
	}
	ag = ce
	goto at
au:
	aO = cg
	goto av
ax:
	m.StepsLeft = b - 1
	ci = Fn6013(m, c)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		j = c
		k = aP
		l = aQ
		n = 6
		goto a
	}
	aR = ci
	goto ay
az:
	aS = P
	goto j
A:
	ai = 0
	cw = m.G1
	if cw == 2 {
		goto aC
	}
	e = Q
	aT = ai
	ak = ai
aD:
	cE = m.G1
	if cE == 2 {
		goto aE
	}
	al = ai
aF:
	cL = m.G1
	if cL == 0 {
		goto aG
	}
	an = aT
aH:
	cO = m.G1
	aW = 0
	if base.B2i32(cO == aW)|base.B2i32(al == aW) != 0 {
		goto aI
	}
	o = an
aJ:
	cR = m.G1
	if cR != 0 {
		goto aK
	}
	ap = base.B2i32(o == 0)
aL:
	cS = m.G1
	if cS == 0 {
		goto aM
	}
aN:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(al == 1) != 0 {
		goto aO
	}
	aY = o
aP:
	aZ = aY
aQ:
	cX = m.G1
	if cX == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a3 = 1
	c7 = m.G1
	if c7 == a3 {
		t = d
		u = i
		v = Q
		w = q
		x = a3
		goto b
	}
	R = ar
	goto B
aC:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	cC = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e = cB
	aT = cD
	ak = cC
	goto aD
k:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a2
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = e
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = a1
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	ar = 0
	goto e
aE:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	al = cK
	goto aF
aG:
	cM = base.B2i32(e == 0)
	if e == 0 {
		am = cM
		goto f
	}
	aU = e & 3
	if aU != 0 {
		am = aU
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = base.B2i32(aV&31 != 5)
	if aV&31 != 5 {
		am = cN
		goto f
	}
	ar = e
	goto e
f:
	an = am
	goto aH
aI:
	ao = 0
	m.StepsLeft = b - 1
	cP = Fn6978(m, e, 3473, ao, ao)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		a0 = an
		a1 = ak
		a2 = ao
		goto k
	}
	o = cP
	goto aJ
aK:
	ap = ak
	goto aL
aM:
	if ap != 0 {
		goto l
	}
	if o&3 != 0 {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if cT&31 == 5 {
		aZ = o
		goto aQ
	}
l:
	goto aN
aO:
	m.StepsLeft = b - 1
	cV = Fn4425(m, e)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cW = m.G1
	if cW == aX {
		a0 = o
		a1 = ap
		a2 = aX
		goto k
	}
	aY = cV
	goto aP
aR:
	ar = aZ
	goto e
C:
	m.StepsLeft = b - 1
	c9 = Fn6547(m, 2301, R)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		t = d
		u = i
		v = R
		w = q
		x = 2
		goto b
	}
	E = c9
	goto D
E:
	a4 = i + 4
	as = q - 1
	if as != 0 {
		i = a4
		aG = E
		q = as
		goto v
	}
	a5 = a4
	at = as
	goto F
G:
	au = base.B2i32(d != 1)
	if au != 0 {
		av = au
		goto H
	}
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	W = au
	X = E
	F = dd
	goto i
I:
	aw = 0
	df = m.G1
	if df == 2 {
		goto aS
	}
	p = d
	T = z
	a6 = aw
	ax = aw
aT:
	do = m.G1
	if do == 2 {
		goto aU
	}
	ay = aw
aV:
	dv = m.G1
	if dv == 0 {
		goto aW
	}
	U = a6
aX:
	dx = m.G1
	a7 = 0
	if base.B2i32(dx == a7)|base.B2i32(ay == a7) != 0 {
		goto aY
	}
	f = U
aZ:
	dA = m.G1
	if dA != 0 {
		goto a0
	}
	az = base.B2i32(p <= 0)
a1:
	dB = m.G1
	if dB == 0 {
		goto a2
	}
a3:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(ay == 1) != 0 {
		goto a4
	}
a5:
	dE = m.G1
	if dE == 0 {
		goto a6
	}
g:
	dF = m.G1
	if dF == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dP = m.G1
	if dP == 1 {
		t = d
		u = av
		v = E
		w = at
		x = 3
		goto b
	}
	bd = aA
	goto J
aS:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 16
	dj = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(S)))
	dl = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	p = dk
	T = dn
	a6 = dl
	ax = dm
	goto aT
m:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bc
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(V))) = p
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bb
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	aA = 0
	goto h
aU:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	ay = du
	goto aV
aW:
	dw = *(*int32)(unsafe.Add(a, _consts[10]))
	U = dw
	goto aX
aY:
	m.StepsLeft = b - 1
	dy = Fn1414(m, U, p)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		ba = U
		bb = ax
		bc = 0
		goto m
	}
	f = dy
	goto aZ
a0:
	az = ax
	goto a1
a2:
	if az != 0 {
		goto g
	}
	if T == 0 {
		goto g
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn1418(m, f, 0, p, T, f)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dD = m.G1
	if dD == a8 {
		ba = f
		bb = az
		bc = a8
		goto m
	}
	goto a5
a6:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f+12))) = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a9&-4161537 | p<<15
	aA = f
	goto h
a7:
	aA = f
	goto h
K:
	m.StepsLeft = b - 1
	dR = Fn5001(m)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		t = d
		u = W
		v = X
		w = F
		x = 4
		goto b
	}
	s = dR
	goto L
M:
	aB = d
	goto N
O:
	if aB != 0 {
		goto c
	}
	if s&3 != 0 {
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	if dV&31 != 11 {
		goto c
	}
	goto P
Q:
	m.StepsLeft = b - 1
	dX = Fn6547(m, 2210, s)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		t = aB
		u = s
		v = X
		w = F
		x = 5
		goto b
	}
	goto c
R:
	m.StepsLeft = b
	return F
}
func Fn3497(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, P, Q, R, S, T, U, V, h, W, X, Y, Z, aa, ab, ac int32
	var d, ad, w, o, x, ae, af, y, c, z, i, A, B, p, ag, C int32
	var ah, ai, j, aj, ak, D, al, am, k, an, E, ao, ap, e, aq, ar int32
	var as, F, at, au, l, av, aw, ax, q, ay, r, az, aA, aB, aC, aD int32
	var G, aE, aF, H, I, aG, aH, aI, aJ, aK, aL, aM, J, aN, aO, s int32
	var K, t, u, aP, L, aQ, aR, aS, aT, aU, aV, aW, aX, N, aY, aZ int32
	var a0, a1, a2, a3, v, a4, a5, a6, f, g, a7, a8, a9, ba, bb, O int32
	var bc, bd, be, bf, bg int32
	n = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	h = l0
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	d = n
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	o = n
	x = n
i:
	ae = m.G1
	af = m.G1
	if af != 0 {
		goto j
	}
	if x != 0 {
		D = h
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(o - -64)))
	if y != 0 {
		goto l
	}
	c = h
m:
	if c == 0 {
		e = c
		goto b
	}
	if c&3 != 0 {
		e = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&2048 != 0 {
		e = c
		goto b
	}
	i = c
	A = base.B2i32(z&16415 != 16389)
n:
	if A != 0 {
		goto o
	}
	B = 1
p:
	p = 0
	ag = m.G1
	if base.B2i32(ag == p)|base.B2i32(d == p) != 0 {
		goto q
	}
	C = p
r:
	if C != 0 {
		goto s
	}
t:
	ai = m.G1
	if ai == 0 {
		goto u
	}
	D = i
k:
	al = m.G1
	if al == 0 {
		goto v
	}
	k = D
w:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	e = k
b:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
B:
	as = m.G1
	if as == 0 {
		goto C
	}
	F = e
D:
	at = m.G1
	if at == 0 {
		goto E
	}
	l = F
F:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
H:
	ax = m.G1
	if ax == 0 {
		goto I
	}
	q = l
J:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	a2 = m.G1
	if a2 == 0 {
		goto M
	}
	v = q
N:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
P:
	a6 = m.G1
	if a6 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	h = V
	goto e
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = g
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + O
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = f
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + O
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
	d = ac
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(h+12)))
	o = w
	x = base.B2i32(w == 0)
	goto i
j:
	i = h
	A = o
	goto n
l:
	c = y
	goto m
o:
	B = ae
	goto p
q:
	C = B
	goto r
s:
	m.StepsLeft = b - 1
	Fn5918(m, i)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		f = i
		g = 0
		goto a
	}
	goto t
u:
	j = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if j == 0 {
		F = j
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aj < 0 {
		q = j
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j+12)))
	m.StepsLeft = b
	return ak << 28 >> 31 & 6
v:
	am = *(*int32)(unsafe.Add(a, _consts[34]))
	k = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn2345(m, k, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	E = 1
	ao = m.G1
	if ao == E {
		f = k
		g = E
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	Fn2455(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		f = e
		g = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	au = *(*int32)(unsafe.Add(a, _consts[34]))
	l = au
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, l, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		f = l
		g = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	r = 0
	az = m.G1
	if az == 2 {
		goto R
	}
	H = r
	I = r
S:
	aG = m.G1
	if aG == 2 {
		goto T
	}
	J = r
U:
	aN = m.G1
	if aN == 0 {
		goto V
	}
	t = H
	u = I
W:
	aP = m.G1
	L = 0
	if base.B2i32(aP == L)|base.B2i32(J == L) != 0 {
		goto X
	}
Y:
	aR = m.G1
	if aR == 0 {
		goto Z
	}
c:
	a1 = m.G1
	if a1 == 1 {
		f = q
		g = 4
		goto a
	}
	goto L
R:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	aF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = aF
	I = aE
	goto S
aa:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
	goto c
T:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	J = aM
	goto U
V:
	aO = m.G0
	s = aO - 16
	m.G0 = s
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = K
	t = K
	u = s
	goto W
X:
	m.StepsLeft = b - 1
	Fn6440(m, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto aa
	}
	goto Y
Z:
	m.G0 = u + 16
	goto c
M:
	a3 = *(*int32)(unsafe.Add(a, _consts[34]))
	v = a3
	goto N
O:
	m.StepsLeft = b - 1
	Fn2345(m, v, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		f = v
		g = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3499(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, af, ag, ah, ai, aj, ak, al, c, am, an, ao, ap, aq, ar, as int32
	var d, at, q, au, av, G, H, I, r, aw, J, ax, ay, i, az, j int32
	var aA, K, aB, aC, s, L, l, aD, t, aE, aF, aG, aH, aI, u, aJ int32
	var aK, aL, k, N, O, aM, aN, aO, aP, aQ, aR, aS, P, aT, Q, aU int32
	var n, o, aV, R, v, aW, aX, e, aY, w, S, aZ, T, U, a0, a1 int32
	var a2, a3, a4, a5, x, a6, a7, a8, V, a9, y, ba, h, bb, bc, bd int32
	var W, be, bf, p, bg, bh, bi, z, bj, A, bk, bl, bm, bn, bo, X int32
	var bp, bq, Y, Z, br, bs, bt, bu, bv, bw, bx, aa, by, bz, B, ab int32
	var C, D, bA, ac, bB, bC, bD, bE, bF, bG, bH, bI, ad, bJ, bK, bL int32
	var bM, bN, bO, E, bP, bQ, bR, f, g, bS, bT, bU, bV, bW, ae, bX int32
	var bY, bZ, b0, b1 int32
	F = 0
	af = m.G1
	if af == 2 {
		goto e
	}
	c = l0
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	d = F
h:
	at = m.G1
	if at != 0 {
		goto i
	}
	q = base.B2i32(c == 0)
j:
	au = m.G1
	av = m.G1
	if av != 0 {
		goto k
	}
	if q != 0 {
		h = c
		goto b
	}
	if c&3 != 0 {
		h = c
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&2048 != 0 {
		h = c
		goto b
	}
	H = base.B2i32(G&16415 != 16389)
l:
	if H != 0 {
		goto m
	}
	I = 1
n:
	r = 0
	aw = m.G1
	if base.B2i32(aw == r)|base.B2i32(d == r) != 0 {
		goto o
	}
	J = r
p:
	if J != 0 {
		goto q
	}
r:
	ay = m.G1
	if ay == 0 {
		goto s
	}
	j = c
t:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	l = j
x:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
	y = l
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
	h = y
b:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
C:
	bd = m.G1
	if bd == 0 {
		goto D
	}
	W = h
E:
	be = m.G1
	if be == 0 {
		goto F
	}
	p = W
G:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	bi = m.G1
	if bi == 0 {
		goto J
	}
	z = p
K:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
M:
	bN = m.G1
	if bN == 0 {
		goto N
	}
	E = z
O:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 6) != 0 {
		goto P
	}
Q:
	bR = m.G1
	if bR == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	c = al
	goto f
a:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = g
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + ae
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = f
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + ae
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
	d = as
	goto h
i:
	q = F
	goto j
k:
	H = q
	goto l
m:
	I = au
	goto n
o:
	J = I
	goto p
q:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		f = c
		g = 0
		goto a
	}
	goto r
s:
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if i == 0 {
		W = i
		goto E
	}
	az = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if az < 0 {
		z = i
		goto K
	}
	j = i
	goto t
u:
	m.StepsLeft = b - 1
	Fn3368(m, j)
	a = m.M
	b = m.StepsLeft
	K = 1
	aB = m.G1
	if aB == K {
		f = j
		g = K
		goto a
	}
	goto v
w:
	s = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if !(0 <= s+1073741824) {
		l = s
		goto x
	}
	L = 1
	m.StepsLeft = b
	return s<<(uint(L)%32) | L
y:
	t = 0
	aE = m.G1
	if aE == 2 {
		goto S
	}
	k = l
	N = t
	O = t
T:
	aM = m.G1
	if aM == 2 {
		goto U
	}
	P = t
V:
	aT = m.G1
	if aT == 0 {
		goto W
	}
	n = N
	o = O
X:
	aV = m.G1
	R = 0
	if base.B2i32(aV == R)|base.B2i32(P == R) != 0 {
		goto Y
	}
	e = n
Z:
	aY = m.G1
	if aY == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a9 = m.G1
	if a9 == 1 {
		f = l
		g = 2
		goto a
	}
	y = V
	goto z
S:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	k = aJ
	N = aK
	O = aL
	goto T
ab:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = o
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 12
	V = 0
	goto c
U:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	P = aS
	goto V
W:
	Q = k >> 31
	aU = *(*int32)(unsafe.Add(a, _consts[18]))
	n = aU
	o = Q ^ k - Q
	goto X
Y:
	v = 1
	m.StepsLeft = b - 1
	aW = Fn1604(m, n, v, v)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == v {
		goto ab
	}
	e = aW
	goto Z
aa:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w&16384 != 0 {
		goto ac
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = o
	T = w
	U = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = U
	if k < 0 {
		goto ae
	}
af:
	V = e
	goto c
ac:
	S = w&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	T = S
	U = o
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(e))) = T & -8193
	goto af
A:
	m.StepsLeft = b
	return y
B:
	m.StepsLeft = b - 1
	Fn2455(m, h)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		f = h
		g = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bf = *(*int32)(unsafe.Add(a, _consts[34]))
	p = bf
	goto G
H:
	m.StepsLeft = b - 1
	Fn2345(m, p, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		f = p
		g = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	A = 0
	bk = m.G1
	if bk == 2 {
		goto ag
	}
	Y = A
	Z = A
ah:
	br = m.G1
	if br == 2 {
		goto ai
	}
	aa = A
aj:
	by = m.G1
	if by == 0 {
		goto ak
	}
	C = Y
	D = Z
al:
	bA = m.G1
	ac = 0
	if base.B2i32(bA == ac)|base.B2i32(aa == ac) != 0 {
		goto am
	}
an:
	bC = m.G1
	if bC == 0 {
		goto ao
	}
d:
	bM = m.G1
	if bM == 1 {
		f = z
		g = 5
		goto a
	}
	goto M
ag:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(X)))
	bq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = bq
	Z = bp
	goto ah
ap:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = D
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = C
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	goto d
ai:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aa = bx
	goto aj
ak:
	bz = m.G0
	B = bz - 16
	m.G0 = B
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ab
	C = ab
	D = B
	goto al
am:
	m.StepsLeft = b - 1
	Fn6440(m, C)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ap
	}
	goto an
ao:
	m.G0 = D + 16
	goto d
N:
	bO = *(*int32)(unsafe.Add(a, _consts[34]))
	E = bO
	goto O
P:
	m.StepsLeft = b - 1
	Fn2345(m, E, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		f = E
		g = 6
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3642(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bX, bY, bZ, b0, b1, f, b2, b3, b4, b5, b6, b7, j, aY, aZ int32
	var a0, a1, a2, b8, b9, ca, cb, cc, cd, ce, k, cf, cg, a3, A, a4 int32
	var a5, ch, ci, a6, a7, cj, a8, B, as, l, C, D, at, ck, a9, au int32
	var cl, cm, cn, co, cp, n, cq, cr, cs, ct, cu, o, av, ba, bb, E int32
	var cv, cw, cx, cy, cz, cA, cB, F, cC, cD, bc, p, G, cE, q, cF int32
	var bd, be, cG, cH, aw, cI, H, bf, cJ, cK, I, J, cL, cM, bg, cN int32
	var bh, K, bi, bj, cO, bk, ax, ay, cP, cQ, L, cR, cS, cT, bl, bm int32
	var cU, az, aA, aB, aC, cV, cW, cX, cY, cZ, c0, r, c1, c2, c3, bn int32
	var c4, N, c5, O, c6, bo, s, bp, c7, aD, c8, aE, c9, P, da, db int32
	var dc, dd, de, aF, df, dg, dh, aG, bq, Q, di, dj, dk, dl, dm, dn int32
	var do, br, dp, dq, R, S, dr, bs, bt, ds, dt, bu, du, bv, dv, dw int32
	var dx, dy, dz, dA, aH, dB, dC, dD, bw, bx, dE, aI, dF, T, dG, aJ int32
	var dH, dI, dJ, dK, dL, t, dM, dN, dO, dP, dQ, u, aK, by, bz, U int32
	var dR, dS, dT, dU, dV, dW, dX, V, dY, dZ, bA, v, W, d0, w, d1 int32
	var bB, bC, d2, d3, aL, d4, X, bD, d5, d6, Y, Z, d7, d8, bE, d9 int32
	var bF, aa, bG, bH, ea, bI, aM, aN, eb, ec, ab, ed, ee, ef, bJ, bK int32
	var eg, aO, aP, aQ, aR, eh, ei, ej, ek, el, em, x, en, eo, ep, bL int32
	var eq, ac, er, bM, g, es, et, ad, eu, ev, ew, ex, ey, ae, ez, eA int32
	var eB, eC, d, aS, bN, aT, eD, eE, eF, eG, eH, eI, eJ, y, eK, eL int32
	var bO, c, eM, bP, bQ, bR, eN, eO, h, eP, af, eQ, bS, ag, z, eR int32
	var ah, eS, eT, bT, eU, ai, eV, bU, bV, eW, aU, aV, eX, eY, eZ, e0 int32
	var e1, e2, bW, aW, e3, e4, e5, aX, e6, e7, e8, aj, ak, al, am, e9 int32
	var fa, fb, fc, fd, fe, an, ff, fg, fh, fi, ao, fj, ap, aq, ar, fk int32
	var fl, fm, fn, fo, fp, i, fq, fr, fs int32
	e = 0
	bX = m.G1
	if bX == 2 {
		goto j
	}
	j = l0
	aY = e
	aZ = e
	a0 = e
	a1 = e
	a2 = e
k:
	b8 = m.G1
	if b8 == 2 {
		goto l
	}
	k = e
m:
	cf = m.G1
	if cf == 0 {
		goto n
	}
	B = j
	as = aY
	l = aZ
	C = a0
	D = a1
	at = a2
o:
	ck = m.G1
	a9 = 0
	if base.B2i32(ck == a9)|base.B2i32(k == a9) != 0 {
		goto p
	}
	N = as
q:
	c5 = m.G1
	if c5 != 0 {
		goto r
	}
	O = base.B2i32(N != -1)
s:
	c6 = m.G1
	if c6 == 0 {
		goto t
	}
	bo = O
u:
	s = bo
	bp = N
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = m.G1
	if c7 == 0 {
		goto w
	}
	aE = bp
x:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	aI = aE
z:
	dF = m.G1
	if dF == 0 {
		goto A
	}
	T = s
B:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	ac = aI
D:
	er = m.G1
	if base.B2i32(er == 0)&base.B2i32(ac == -1) != 0 {
		s = T
		bp = ac
		goto v
	}
	bM = T
	g = ac
E:
	es = m.G1
	if base.B2i32(es == 0)&base.B2i32(2 < uint32(g)) != 0 {
		ao = g
		goto c
	}
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
G:
	ao = g
c:
	fj = m.G1
	if fj == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 24
	b1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = b2
	aY = b7
	aZ = b3
	a0 = b4
	a1 = b5
	a2 = b6
	goto k
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = ar
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = at
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 24
	m.StepsLeft = b
	return 0
l:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	k = ce
	goto m
n:
	cg = m.G0
	a3 = 32
	A = cg - a3
	m.G0 = A
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = a4 + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1)))
	if ch&a3 != 0 {
		goto I
	}
	a6 = a5
J:
	a7 = j + 4
	cj = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = a8
	B = A + 16
	as = a7
	l = A
	C = a6
	D = cj
	at = a8
	goto o
I:
	ci = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = ci
	goto J
p:
	au = 0
	cl = m.G1
	if cl == 2 {
		goto K
	}
	o = C
	av = D
	ba = B
	bb = au
	E = au
L:
	cv = m.G1
	if cv == 2 {
		goto M
	}
	F = au
N:
	cC = m.G1
	if cC == 0 {
		goto O
	}
	p = ba
	G = bb
P:
	cE = m.G1
	if cE == 0 {
		goto Q
	}
	q = G
R:
	cF = m.G1
	bd = 0
	if base.B2i32(cF == bd)|base.B2i32(F == bd) != 0 {
		goto S
	}
	aw = o
T:
	cI = m.G1
	if cI == 0 {
		K = aw
		bi = q
		bj = E
		goto U
	}
	H = aw
	bf = q
V:
	cJ = m.G1
	if cJ == 0 {
		goto W
	}
	I = bf
	J = E
X:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(F == 1) != 0 {
		goto Y
	}
	bh = H
Z:
	K = bh
	bi = I
	bj = J
U:
	cO = m.G1
	if cO == 0 {
		goto aa
	}
	ax = bi
	ay = bj
ab:
	cP = m.G1
	if cP == 0 {
		goto ac
	}
	L = ax
ad:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(F == 2) != 0 {
		goto ae
	}
	bl = L
af:
	bm = bl
ag:
	cU = m.G1
	if cU == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c4 = m.G1
	if c4 == 1 {
		ap = B
		aq = as
		ar = 0
		goto a
	}
	N = bn
	goto q
K:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	cr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = cq
	av = cu
	ba = cr
	bb = cs
	E = ct
	goto L
d:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = aC
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aB
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 20
	bn = 0
	goto f
M:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	F = cB
	goto N
O:
	cD = m.G0
	bc = cD - 16
	m.G0 = bc
	p = bc
	G = 0
	goto P
Q:
	if G != 0 {
		H = o
		bf = G
		goto V
	}
	q = p + 12
	goto R
S:
	be = 1
	m.StepsLeft = b - 1
	cG = Fn8078(m, o, q, 18818324, 18818328, be)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == be {
		az = o
		aA = q
		aB = E
		aC = 0
		goto d
	}
	aw = cG
	goto T
W:
	cK = *(*int32)(unsafe.Add(a, _consts[56]))
	I = p + 12
	J = cK
	goto X
Y:
	m.StepsLeft = b - 1
	cM = Fn8095(m, H, I, 18818324, J)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cN = m.G1
	if cN == bg {
		az = H
		aA = I
		aB = J
		aC = bg
		goto d
	}
	bh = cM
	goto Z
aa:
	bk = -1
	ax = bk
	ay = base.B2i32(K != bk)
	goto ab
ac:
	if ay != 0 {
		cQ = *(*int32)(unsafe.Add(a, _consts[57]))
		L = cQ
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 44
	bm = ax
	goto ag
ae:
	m.StepsLeft = b - 1
	cS = Fn8068(m, K, L, av)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		az = K
		aA = L
		aB = ay
		aC = 2
		goto d
	}
	bl = cS
	goto af
ah:
	m.G0 = p + 16
	bn = bm
	goto f
r:
	O = B
	goto s
t:
	if O != 0 {
		bM = O
		g = N
		goto E
	}
	bo = 0
	goto u
w:
	aD = -1
	c8 = *(*int32)(unsafe.Add(a, _consts[36]))
	if c8 != 6 {
		ao = aD
		goto c
	}
	if 9999 < uint32(s) {
		ao = aD
		goto c
	}
	aE = aD
	goto x
y:
	P = 0
	da = m.G1
	if da == 2 {
		goto ai
	}
	aG = P
	bq = P
	Q = P
aj:
	di = m.G1
	if di == 2 {
		goto ak
	}
	br = P
al:
	dp = m.G1
	if dp == 0 {
		goto am
	}
	S = bq
an:
	dr = m.G1
	bs = 0
	if base.B2i32(dr == bs)|base.B2i32(br == bs) != 0 {
		goto ao
	}
	bu = aG
ap:
	du = m.G1
	if du == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bx = 1
	dE = m.G1
	if dE == bx {
		ap = s
		aq = aE
		ar = bx
		goto a
	}
	aI = bw
	goto z
ai:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aF)))
	dg = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aG = dh
	bq = dg
	Q = df
	goto aj
ar:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bt
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = Q
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aG
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	bw = 0
	goto g
ak:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	br = do
	goto al
am:
	dq = m.G0
	R = dq - 16
	m.G0 = R
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(Q)
	S = R
	goto an
ao:
	bt = 0
	m.StepsLeft = b - 1
	ds = Fn8046(m, S, bt)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto ar
	}
	bu = ds
	goto ap
aq:
	m.G0 = S + 16
	if bu != 0 {
		goto as
	}
	bv = 0
at:
	bw = bv
	goto g
as:
	bv = Q
	goto at
A:
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	T = s + 1
	goto B
C:
	aJ = 0
	dH = m.G1
	if dH == 2 {
		goto au
	}
	u = C
	aK = D
	by = l
	bz = aJ
	U = aJ
av:
	dR = m.G1
	if dR == 2 {
		goto aw
	}
	V = aJ
ax:
	dY = m.G1
	if dY == 0 {
		goto ay
	}
	v = by
	W = bz
az:
	d0 = m.G1
	if d0 == 0 {
		goto aA
	}
	w = W
aB:
	d1 = m.G1
	bB = 0
	if base.B2i32(d1 == bB)|base.B2i32(V == bB) != 0 {
		goto aC
	}
	aL = u
aD:
	d4 = m.G1
	if d4 == 0 {
		aa = aL
		bG = w
		bH = U
		goto aE
	}
	X = aL
	bD = w
aF:
	d5 = m.G1
	if d5 == 0 {
		goto aG
	}
	Y = bD
	Z = U
aH:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(V == 1) != 0 {
		goto aI
	}
	bF = X
aJ:
	aa = bF
	bG = Y
	bH = Z
aE:
	ea = m.G1
	if ea == 0 {
		goto aK
	}
	aM = bG
	aN = bH
aL:
	eb = m.G1
	if eb == 0 {
		goto aM
	}
	ab = aM
aN:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(V == 2) != 0 {
		goto aO
	}
	bJ = ab
aP:
	bK = bJ
aQ:
	eg = m.G1
	if eg == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eq = m.G1
	if eq == 1 {
		ap = T
		aq = aI
		ar = 2
		goto a
	}
	ac = bL
	goto D
au:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 20
	dL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	dN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = dM
	aK = dQ
	by = dN
	bz = dO
	U = dP
	goto av
e:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = aR
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aQ
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 20
	bL = 0
	goto h
aw:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	V = dX
	goto ax
ay:
	dZ = m.G0
	bA = dZ - 16
	m.G0 = bA
	v = bA
	W = 0
	goto az
aA:
	if W != 0 {
		X = u
		bD = W
		goto aF
	}
	w = v + 12
	goto aB
aC:
	bC = 1
	m.StepsLeft = b - 1
	d2 = Fn8078(m, u, w, 18818324, 18818328, bC)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == bC {
		aO = u
		aP = w
		aQ = U
		aR = 0
		goto e
	}
	aL = d2
	goto aD
aG:
	d6 = *(*int32)(unsafe.Add(a, _consts[56]))
	Y = v + 12
	Z = d6
	goto aH
aI:
	m.StepsLeft = b - 1
	d8 = Fn8095(m, X, Y, 18818324, Z)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d9 = m.G1
	if d9 == bE {
		aO = X
		aP = Y
		aQ = Z
		aR = bE
		goto e
	}
	bF = d8
	goto aJ
aK:
	bI = -1
	aM = bI
	aN = base.B2i32(aa != bI)
	goto aL
aM:
	if aN != 0 {
		ec = *(*int32)(unsafe.Add(a, _consts[57]))
		ab = ec
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 44
	bK = aM
	goto aQ
aO:
	m.StepsLeft = b - 1
	ee = Fn8068(m, aa, ab, aK)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		aO = aa
		aP = ab
		aQ = aN
		aR = 2
		goto e
	}
	bJ = ee
	goto aP
aR:
	m.G0 = v + 16
	bL = bK
	goto h
F:
	ad = 0
	eu = m.G1
	if eu == 2 {
		goto aS
	}
	d = g
	aS = ad
	bN = ad
	aT = ad
aT:
	eD = m.G1
	if eD == 2 {
		goto aU
	}
	y = ad
aV:
	eK = m.G1
	if eK == 0 {
		goto aW
	}
	c = bN
aX:
	eM = m.G1
	bP = 0
	if base.B2i32(eM == bP)|base.B2i32(y == bP) != 0 {
		goto aY
	}
	h = aS
aZ:
	eP = m.G1
	if eP != 0 {
		goto a0
	}
	af = base.B2i32(h == -1)
a1:
	eQ = m.G1
	if eQ == 0 {
		goto a2
	}
	ag = h
	z = af
a3:
	eR = m.G1
	if eR == 0 {
		goto a4
	}
	ah = ag
a5:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(y == 1) != 0 {
		goto a6
	}
	ai = ah
a7:
	eV = m.G1
	if ai != 0 {
		goto a8
	}
	bU = 1
a9:
	if bU == 0 {
		bW = ai
		aW = z
		goto ba
	}
	bV = ai
bb:
	eW = m.G1
	if eW == 0 {
		goto bc
	}
	aU = bV
	aV = z
bd:
	eX = m.G1
	if eX == 0 {
		goto be
	}
bf:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(y == 2) != 0 {
		goto bg
	}
bh:
	e2 = m.G1
	if e2 == 0 {
		goto bi
	}
	bW = aU
	aW = aV
ba:
	e3 = m.G1
	if e3 == 0 {
		goto bj
	}
	aX = d
bk:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(y == 3) != 0 {
		goto bl
	}
bm:
	e8 = m.G1
	if e8 == 0 {
		goto bn
	}
i:
	fi = m.G1
	if fi == 1 {
		ap = bM
		aq = g
		ar = 3
		goto a
	}
	goto G
aS:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(ae)))
	eA = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	d = ez
	aS = eC
	bN = eA
	aT = eB
	goto aT
b:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = am
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = al
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 16
	goto i
aU:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	y = eJ
	goto aV
aW:
	eL = m.G0
	bO = eL - 48
	m.G0 = bO
	c = bO
	goto aX
aY:
	bQ = 1
	bR = 0
	m.StepsLeft = b - 1
	eN = Fn8038(m, d, bQ, bR)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == bQ {
		aj = d
		ak = aS
		al = aT
		am = bR
		goto b
	}
	h = eN
	goto aZ
a0:
	af = aT
	goto a1
a2:
	if af != 0 {
		aU = h
		aV = af
		goto bd
	}
	bS = h&-2 | base.B2i32(2 < d)
	ag = base.B2i32(bS == h)
	z = bS
	goto a3
a4:
	if ag != 0 {
		bV = ag
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	ah = c + 32
	goto a5
a6:
	m.StepsLeft = b - 1
	eT = Fn8038(m, d, 2, ah)
	a = m.M
	b = m.StepsLeft
	bT = 1
	eU = m.G1
	if eU == bT {
		aj = d
		ak = ah
		al = z
		am = bT
		goto b
	}
	ai = eT
	goto a7
a8:
	bU = eV
	goto a9
bc:
	m.G0 = c + 48
	goto i
be:
	eY = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	eZ = Fn8099(m, eY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn2365(m, 16809397, c)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		aj = d
		ak = aU
		al = aV
		am = 2
		goto b
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	e4 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	e5 = Fn8099(m, e4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	aX = c + 16
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn2365(m, 16809337, aX)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		aj = aX
		ak = bW
		al = aW
		am = 3
		goto b
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = l + 32
	m.StepsLeft = b
	return ao
}
func Fn3671(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ar, as, at, au, av, s, aw, ax, ay, az, e, c, P, Q, aA int32
	var aB, aC, aD, aE, aF, aG, f, aH, aI, R, aJ, aK, d, g, S, aL int32
	var aM, T, aN, aO, t, aP, U, V, j, W, aQ, k, aR, aS, aT, X int32
	var aU, Y, u, aV, v, aW, aX, aY, aZ, a0, w, a1, a2, a3, a4, x int32
	var D, Z, aa, a5, a6, a7, a8, a9, ba, bb, ab, bc, bd, be, E, F int32
	var bf, ac, bg, bh, ad, bi, bj, bk, bl, bm, bn, bo, y, bp, bq, br int32
	var ae, bs, l, bt, af, z, A, bu, G, bv, bw, bx, by, bz, h, bA int32
	var bB, bC, bD, bE, bF, H, I, J, B, ag, ah, bG, bH, bI, bJ, bK int32
	var bL, bM, ai, bN, bO, K, aj, L, N, bP, ak, bQ, bR, al, bS, bT int32
	var bU, bV, bW, bX, bY, i, bZ, b0, b1, am, b2, an, b3, ao, ap, aq int32
	var b4, b5, O, b6, b7, b8, n, o, p, q, b9, ca, cb, cc, cd, ce int32
	var C, cf, cg, ch int32
	r = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	e = l0
	c = l1
	P = r
	Q = r
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	f = r
g:
	aH = m.G1
	if aH != 0 {
		goto h
	}
	aI = m.G0
	R = aI - 32
	m.G0 = R
	aJ = *(*int32)(unsafe.Add(a, _consts[58]))
	aK = *(*int32)(unsafe.Add(a, _consts[59]))
	d = R
	g = aJ
	S = base.B2i32(aK != e)
i:
	aL = m.G1
	if S|aL == 0 {
		goto j
	}
	aM = m.G1
	T = 0
	if base.B2i32(aM == T)|base.B2i32(f == T) != 0 {
		goto k
	}
	t = g
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	V = t
n:
	j = e
	W = V
o:
	aQ = m.G1
	if aQ != 0 {
		goto p
	}
	k = base.B2i32(c&1 == 0)
q:
	aR = m.G1
	if k|aR != 0 {
		goto r
	}
	u = c >> 1
s:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
	l = u
u:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	z = j
	A = k
w:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
	an = z
y:
	b3 = m.G1
	if b3 == 0 {
		goto z
	}
	ao = an
	ap = l
	aq = A
A:
	b4 = m.G1
	if b4 == 0 {
		goto B
	}
	O = ao
C:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
E:
	b8 = m.G1
	if b8 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+8))
	az = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e = aw
	c = ax
	P = az
	Q = ay
	goto e
a:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = q
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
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
	f = aG
	goto g
h:
	d = P
	g = Q
	S = r
	goto i
j:
	j = g
	W = g
	goto o
k:
	m.StepsLeft = b - 1
	aN = Fn4436(m, e, g)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		n = e
		o = c
		p = g
		q = 0
		goto a
	}
	t = aN
	goto l
m:
	U = base.B2i32(t&-3 == 0)
	if t&-3 == 0 {
		ao = e
		ap = c
		aq = U
		goto A
	}
	V = U
	goto n
p:
	k = W
	goto q
r:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
	Y = c
H:
	u = Y
	goto s
G:
	m.StepsLeft = b - 1
	aT = Fn4254(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	aU = m.G1
	if aU == X {
		n = j
		o = c
		p = k
		q = X
		goto a
	}
	Y = aT
	goto H
t:
	v = 0
	aW = m.G1
	if aW == 2 {
		goto I
	}
	x = v
	D = u
	Z = v
	aa = v
J:
	a5 = m.G1
	if a5 == 2 {
		goto K
	}
	ab = v
L:
	bc = m.G1
	if bc == 0 {
		goto M
	}
	E = Z
	F = aa
N:
	bf = m.G1
	ac = 0
	if base.B2i32(bf == ac)|base.B2i32(ab == ac) != 0 {
		goto O
	}
	ad = x
P:
	bi = m.G1
	if bi == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bs = m.G1
	if bs == 1 {
		n = j
		o = u
		p = k
		q = 2
		goto a
	}
	l = ae
	goto u
I:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = a1
	D = a2
	Z = a4
	aa = a3
	goto J
R:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = E
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
	ae = 0
	goto b
K:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ab = bb
	goto L
M:
	bd = *(*int32)(unsafe.Add(a, _consts[53]))
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	E = be
	F = bd
	goto N
O:
	m.StepsLeft = b - 1
	bg = Fn5881(m, E, x, D, F)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto R
	}
	ad = bg
	goto P
Q:
	ae = ad
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	af = d + 12
	z = af
	A = af
	goto w
x:
	G = 0
	bv = m.G1
	if bv == 2 {
		goto S
	}
	H = 2344
	I = z
	J = 2345
	B = A
	ag = G
	ah = G
T:
	bG = m.G1
	if bG == 2 {
		goto U
	}
	ai = G
V:
	bN = m.G1
	if bN == 0 {
		goto W
	}
	L = ag
	N = ah
X:
	bP = m.G1
	ak = 0
	if base.B2i32(bP == ak)|base.B2i32(ai == ak) != 0 {
		goto Y
	}
	al = B
Z:
	bS = m.G1
	if bS == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b2 = m.G1
	if b2 == 1 {
		n = z
		o = l
		p = A
		q = 3
		goto a
	}
	an = am
	goto y
S:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	H = bA
	I = bB
	J = bC
	B = bD
	ag = bF
	ah = bE
	goto T
ab:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = L
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 24
	am = 0
	goto c
U:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ai = bM
	goto V
W:
	bO = m.G0
	K = bO - 16
	m.G0 = K
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aj
	L = aj
	N = K
	goto X
Y:
	m.StepsLeft = b - 1
	bQ = Fn2501(m, L, H, I, J, B)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ab
	}
	al = bQ
	goto Z
aa:
	m.G0 = N + 16
	am = al
	goto c
z:
	m.G0 = d + 32
	m.StepsLeft = b
	return l
B:
	b5 = *(*int32)(unsafe.Add(a, _consts[21]))
	O = b5
	goto C
D:
	m.StepsLeft = b - 1
	Fn2345(m, O, 16950013, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		n = O
		o = ap
		p = aq
		q = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ar, as, at, au, av, c, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, i, t, u, v, e, j, P, Q, k, l, aG, aH, aI, aJ, aK int32
	var aL, aM, n, aN, R, S, T, g, aO, aP, o, p, aQ, U, V, w int32
	var aR, aS, aT, aU, aV, x, aW, aX, y, W, aY, aZ, a0, a1, a2, a3 int32
	var a4, z, a5, a6, X, f, Y, a7, a8, a9, Z, ba, bb, bc, bd, aa int32
	var be, bf, ab, bg, bh, bi, bj, bk, bl, A, bm, bn, bo, ac, bp, q int32
	var bq, ad, br, bs, ae, r, B, s, bt, bu, af, bv, C, bw, D, ag int32
	var E, ah, bx, ai, F, aj, ak, al, G, H, am, an, by, bz, bA, ao int32
	var bB, I, J, K, L, N, bC, bD, bE, bF, bG, bH, d, bI, bJ, bK int32
	var bL, ap, aq, O int64
	h = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	i = l0
	t = l1
	u = l2
	v = l3
	e = l4
	j = l5
	P = h
	Q = h
	k = h
	l = h
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	n = h
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	T = P
	g = Q
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	o = j
	p = T
k:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(n == U) != 0 {
		goto l
	}
	q = k
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	r = o
	B = p
	s = l
o:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	C = B
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	aj = r
	ak = q
	al = s
s:
	G = aj
	H = C
	am = ak
	an = al
t:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	ao = G
v:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 40
	av = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = aw
	t = aF
	u = ax
	v = ay
	e = az
	j = aA
	P = aB
	Q = aC
	k = aD
	l = aE
	goto e
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = N
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = L
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 40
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
	n = aM
	goto g
h:
	R = m.G0
	S = R - 16
	m.G0 = S
	T = R
	g = S
	goto i
j:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
		aP = *(*int32)(unsafe.Add(a, _consts[6]))
		o = 0
		p = aP
		goto k
	}
	G = j
	H = 0
	am = k
	an = l
	goto t
l:
	V = 4
	w = 0
	aR = m.G1
	if aR == 2 {
		goto x
	}
	y = p
	W = w
	ap = 0
y:
	aY = m.G1
	if aY == 2 {
		goto z
	}
	z = w
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	f = W
	Y = w
	O = ap
C:
	a7 = m.G1
	if a7 == 0 {
		goto D
	}
E:
	a9 = m.G1
	Z = 0
	if base.B2i32(a9 == Z)|base.B2i32(z == Z) != 0 {
		goto F
	}
G:
	bb = m.G1
	if bb == 0 {
		goto H
	}
I:
	bc = m.G1
	if bc == 0 {
		goto J
	}
K:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(z == 1) != 0 {
		goto L
	}
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bp = m.G1
	if bp == 1 {
		I = o
		J = p
		K = k
		L = l
		N = 0
		goto a
	}
	q = ac
	goto m
x:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	bL = *(*int64)(unsafe.Add(a, uint32(x)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = aW
	W = aX
	ap = bL
	goto y
c:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ab
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(A))) = y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = f
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = O
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
	ac = 0
	goto b
z:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	z = a4
	goto A
B:
	a6 = m.G0
	X = a6 - 16
	m.G0 = X
	aq = base.I64_extend_i32_u(V) * base.I64_extend_i32_u(e)
	f = X
	Y = base.B2i32(int64(uint64(aq)>>32) == 0)
	O = aq
	goto C
D:
	if Y != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	a8 = Fn2802(m)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	goto E
F:
	m.StepsLeft = b - 1
	Fn2803(m, y, 16783268, f)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		ab = 0
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.G0 = f + 16
	ac = base.I32_wrap_i64(O)
	goto b
L:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	aa = 1
	be = m.G1
	if be == aa {
		ab = aa
		goto c
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	br = base.B2i32(ad&16 == 0)
	if ad&16 == 0 {
		goto O
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ae = bs
P:
	r = ae + 44
	B = br
	s = e
	goto o
O:
	ae = o
	goto P
p:
	m.StepsLeft = b - 1
	bu = Fn3771(m, r, q)
	a = m.M
	b = m.StepsLeft
	af = 1
	bv = m.G1
	if bv == af {
		I = r
		J = B
		K = q
		L = s
		N = af
		goto a
	}
	C = bu
	goto q
r:
	D = C
	ag = s
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E + ah
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bx
	ai = D + ah
	F = ag - 1
	if F != 0 {
		D = ai
		ag = F
		goto Q
	}
	aj = ai
	ak = E
	al = F
	goto s
u:
	m.StepsLeft = b - 1
	bz = Fn3767(m, i, t, u, v, e, H)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		I = G
		J = H
		K = am
		L = an
		N = 2
		goto a
	}
	ao = bz
	goto v
w:
	m.G0 = g + 16
	m.StepsLeft = b
	return ao
}
func Fn3799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, W, X, Y, Z, aa, f, ab, ac, ad, ae, af, g, h, c, w int32
	var x, ag, ah, ai, aj, ak, al, am, y, an, ao, z, A, B, C, d int32
	var ap, aq, ar, as, at, au, av, n, D, E, F, G, H, I, o, p int32
	var J, q, r, i, K, L, N, aw, j, l, ax, ay, O, P, s, Q int32
	var R, t, u, v, az, S, aA, aB, T, U, V, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, k, aK, aL, aM int32
	e = 0
	W = m.G1
	if W == 2 {
		goto b
	}
	g = l0
	h = l1
	c = l3
	w = e
	x = e
c:
	ag = m.G1
	if ag == 2 {
		goto d
	}
	y = e
e:
	an = m.G1
	if an == 0 {
		goto f
	}
	q = h
	r = c
	i = w
	K = x
	L = e
	N = e
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	t = q
	u = r
	v = K
i:
	az = m.G1
	S = 0
	if base.B2i32(az == S)|base.B2i32(y == S) != 0 {
		goto j
	}
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	T = t
	U = u
	V = v
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
b:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = ab
	h = ac
	c = ad
	w = af
	x = ae
	goto c
p:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 20
	m.StepsLeft = b
	return
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	y = am
	goto e
f:
	ao = m.G0
	z = ao - 16
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	if c <= 0 {
		goto q
	}
	A = c & 7
	if 8 <= uint32(c) {
		goto r
	}
	E = h
s:
	F = E
	G = A
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(F+16)))
	I = G - 1
	if I != 0 {
		F = H
		G = I
		goto t
	}
	o = H
	p = c
a:
	J = l2 & 2147483647
	q = o
	r = p
	i = z
	K = J
	L = l2 - 1
	N = J - 4
	goto g
q:
	o = h
	p = 0
	goto a
r:
	B = h
	C = c & 2147483640
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 16
	ap = *(*int32)(unsafe.Add(a, uint32(B+d)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+d)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+d)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+d)))
	at = *(*int32)(unsafe.Add(a, uint32(as+d)))
	au = *(*int32)(unsafe.Add(a, uint32(at+d)))
	av = *(*int32)(unsafe.Add(a, uint32(au+d)))
	n = *(*int32)(unsafe.Add(a, uint32(av+d)))
	D = C - 8
	if D != 0 {
		B = n
		C = D
		goto u
	}
	if A == 0 {
		o = n
		p = c
		goto a
	}
	E = n
	goto s
h:
	j = q
	l = r
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if l2 < 0 {
		goto w
	}
	O = L
x:
	P = *(*int32)(unsafe.Add(a, uint32(ax+O<<2)))
	if P != -1 {
		T = j
		U = l
		V = P
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+16)))
	Q = 0
	R = base.B2i32(s == Q)
	if R == Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l2
	t = s
	u = l
	v = R
	goto i
w:
	ay = *(*int32)(unsafe.Add(a, uint32(j+92)))
	O = N + ay
	goto x
y:
	j = s
	l = l + 1
	goto v
j:
	m.StepsLeft = b - 1
	Fn2365(m, 16784879, i)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		goto p
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	aD = *(*int32)(unsafe.Add(a, uint32(T+80)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aD - V
	m.G0 = i + 16
	goto o
}
func Fn3904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	ao = Fn3771(m, i, 36)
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
	av = Fn3880(m, f, h, j, c, k, l, n, o, p)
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
func Fn3927(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, X, Y, Z, aa, ab, d, ac, ad, ae, af, ag, ah, q, e, C int32
	var D, E, F, ai, aj, ak, al, am, an, ao, i, ap, aq, j, r, G int32
	var s, H, t, I, ar, J, K, L, N, as, O, at, P, f, h, Q int32
	var u, k, v, l, au, n, av, R, aw, ax, S, ay, az, aA, T, o int32
	var U, aB, p, aC, aD, V, aE, W, aF, aG, aH, w, x, aI, aJ, aK int32
	var aL, y, z, A, B, aM, aN, aO, aP, aQ, aR, g, aS, aT, aU int32
	_ = aJ
	c = 0
	X = m.G1
	if X == 2 {
		goto b
	}
	q = l0
	e = l1
	C = c
	D = c
	E = c
	F = c
c:
	ai = m.G1
	if ai == 2 {
		goto d
	}
	i = c
e:
	ap = m.G1
	if ap == 0 {
		goto f
	}
	f = q
	h = e
	Q = c
	u = C
	k = D
	v = E
	l = F
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	n = k
i:
	av = m.G1
	R = 0
	if base.B2i32(av == R)|base.B2i32(i == R) != 0 {
		goto j
	}
	S = h
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	T = S
m:
	o = T
	U = n
n:
	aB = m.G1
	if aB != 0 {
		goto o
	}
	p = l + 12
p:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	W = o
r:
	aF = m.G1
	if aF == 0 {
		goto s
	}
	w = f
	x = W
t:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
v:
	aL = m.G1
	if aL == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
b:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 24
	ab = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = ac
	e = ad
	C = ah
	D = ae
	E = af
	F = ag
	goto c
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = B
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 24
	m.StepsLeft = b
	return
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	i = ao
	goto e
f:
	aq = m.G0
	j = aq - 16
	m.G0 = j
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	G = r & 8192
	if r&16384 != 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if G != 0 {
		goto z
	}
	I = 0 - t
A:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	ar = *(*int32)(unsafe.Add(a, uint32(e+16)))
	J = t
	K = ar
B:
	L = 12
	N = q + L
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(O+L)))
	P = at & 3
	f = N
	h = O
	Q = base.B2i32(P == 0)
	u = K
	k = P
	v = J
	l = j
	goto g
y:
	s = int32(uint32(r)>>15) & 511
	if G != 0 {
		goto C
	}
	H = 0 - s
D:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	J = s
	K = e + 12
	goto B
C:
	H = s
	goto D
z:
	I = t
	goto A
h:
	if Q != 0 {
		o = h
		U = k
		goto n
	}
	n = 4 - k
	goto i
j:
	m.StepsLeft = b - 1
	aw = Fn5919(m, h, 17892983, n)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		y = f
		z = h
		A = n
		B = 0
		goto a
	}
	S = aw
	goto k
l:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	T = aA
	goto m
o:
	p = U
	goto p
q:
	m.StepsLeft = b - 1
	aD = Fn5919(m, o, p, 4)
	a = m.M
	b = m.StepsLeft
	V = 1
	aE = m.G1
	if aE == V {
		y = f
		z = o
		A = p
		B = V
		goto a
	}
	W = aD
	goto r
s:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	w = aH
	x = v << 2
	goto t
u:
	m.StepsLeft = b - 1
	aJ = Fn5919(m, w, u, x)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		y = w
		z = x
		A = p
		B = 2
		goto a
	}
	goto v
w:
	m.G0 = l + 16
	goto x
}
func Fn4001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aV = Fn5994(m, c, d)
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
	aZ = Fn5880(m, c)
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
	a3 = Fn5880(m, d)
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
	a6 = Fn5880(m, t)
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
	ba = Fn1416(m, 2, k)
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
	bA = Fn2965(m, D, u, 4, C)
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
	bE = Fn4430(m, e)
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
	Fn4984(m, Z)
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
func Fn4075(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, ay, az, aA, aB, aC, s, aD, aE, aF, b, O, P, aG, aH, aI int32
	var aJ, aK, aL, aM, t, aN, aO, Q, R, u, v, aP, aQ, S, aR, aS int32
	var T, aT, aU, U, w, f, aV, aW, aX, x, aY, y, aZ, h, a0, V int32
	var g, a1, a2, a3, a4, a5, i, a6, a7, a8, a9, j, W, X, Y, ba int32
	var bb, bc, bd, be, bf, bg, Z, bh, bi, z, aa, ab, ac, ad, ae, bj int32
	var k, bk, af, l, ag, n, bl, ah, bm, ai, aj, ak, al, am, bn, A int32
	var B, bo, an, bp, bq, br, bs, bt, bu, bv, bw, o, bx, by, bz, bA int32
	var bB, p, bC, bD, q, bE, bF, C, bG, ao, bH, ap, D, bI, E, bJ int32
	var bK, bL, bM, bN, d, bO, bP, bQ, bR, bS, bT, F, G, H, I, aq int32
	var ar, bU, bV, bW, bX, bY, bZ, b0, as, b1, b2, J, at, K, L, b3 int32
	var au, b4, b5, b6, b7, b8, b9, ca, cb, cc, e, cd, ce, cf, av, cg int32
	var ch, ci, aw, ax, cj, ck, cl, cm, cn, co, N, cp, cq, cr int32
	_ = b4
	r = 0
	ay = m.G1
	if ay == 2 {
		goto j
	}
	b = l0
	O = r
	P = r
k:
	aG = m.G1
	if aG == 2 {
		goto l
	}
	t = r
m:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	w = O
	f = P
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	x = w
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
	h = x
s:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(t == V) != 0 {
		goto t
	}
u:
	bB = m.G1
	if bB == 0 {
		goto v
	}
	ap = h
w:
	D = ap
b:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(t == 1) != 0 {
		goto x
	}
c:
	ch = m.G1
	if ch == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b = aD
	O = aE
	P = aF
	goto k
d:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ax
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(N))) = b
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = f
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	m.StepsLeft = c
	return 0
l:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	t = aM
	goto m
n:
	aO = m.G0
	Q = 16
	R = aO - Q
	m.G0 = R
	u = *(*int32)(unsafe.Add(a, uint32(b+Q)))
	v = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if aP&12288 != 4096 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aQ&12288 != 4096 {
		goto a
	}
	S = 16
	aR = *(*int32)(unsafe.Add(a, uint32(u+S)))
	aS = *(*int32)(unsafe.Add(a, uint32(v+S)))
	if aR != aS {
		goto a
	}
	T = 12
	aT = *(*int32)(unsafe.Add(a, uint32(u+T)))
	aU = *(*int32)(unsafe.Add(a, uint32(v+T)))
	if aT == aU {
		U = 6
		goto z
	}
a:
	U = 0
z:
	w = base.B2i32(U&-3 == 0)
	f = R
	goto o
p:
	if w == 0 {
		goto A
	}
B:
	aX = *(*int32)(unsafe.Add(a, _consts[44]))
	x = base.B2i32(aX == 0)
	goto q
A:
	aW = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if aW == 0 {
		goto c
	}
	goto B
r:
	if x != 0 {
		h = f + 12
		goto s
	}
	y = b + 56
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
	D = y
	goto b
t:
	g = 0
	a1 = m.G1
	if a1 == 2 {
		goto C
	}
	j = h
	W = g
	X = g
	Y = g
D:
	ba = m.G1
	if ba == 2 {
		goto E
	}
	Z = g
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	af = g
	l = W
	ag = X
	n = Y
H:
	bl = m.G1
	if bl == 0 {
		goto I
	}
	B = ag
J:
	bo = m.G1
	an = 0
	if base.B2i32(bo == an)|base.B2i32(Z == an) != 0 {
		goto K
	}
e:
	bq = m.G1
	if bq == 0 {
		goto L
	}
f:
	bA = m.G1
	if bA == 1 {
		aw = h
		ax = 0
		goto d
	}
	goto u
C:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = a6
	W = a9
	X = a7
	Y = a8
	goto D
M:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	goto f
E:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	Z = bg
	goto F
G:
	bi = m.G0
	z = bi - 16
	m.G0 = z
	aa = *(*int32)(unsafe.Add(a, _consts[38]))
	ab = *(*int32)(unsafe.Add(a, _consts[44]))
	if ab != 0 {
		k = ab
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ac
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if ae == ad {
		k = ad
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	k = bj
g:
	bk = *(*int32)(unsafe.Add(a, uint32(aa+44)))
	af = base.B2i32(k != bk)
	l = z
	ag = k
	n = aa
	goto H
I:
	if af == 0 {
		goto N
	}
	aj = *(*int32)(unsafe.Add(a, _consts[44]))
	if aj != 0 {
		A = aj
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ak
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	if am == al {
		A = al
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(am+12)))
	A = bn
h:
	B = A
	goto J
N:
	ah = n + 48
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bm + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	goto e
K:
	m.StepsLeft = c - 1
	Fn7437(m, B, n, j)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto M
	}
	goto e
L:
	m.G0 = l + 16
	goto f
v:
	p = b + 56
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bC + 1
	bD = *(*int32)(unsafe.Add(a, _consts[44]))
	if bD != 0 {
		D = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[38]))
	bE = *(*int32)(unsafe.Add(a, uint32(q+184)))
	bF = *(*int32)(unsafe.Add(a, uint32(q+44)))
	if bE == bF {
	}
	C = q + 48
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	ao = bG - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ao
	*(*int32)(unsafe.Add(a, uint32(f+12))) = ao
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if bH == 0 {
		goto O
	}
P:
	ap = p
	goto w
O:
	*(*int32)(unsafe.Add(a, uint32(q+44))) = 0
	goto P
x:
	E = 0
	bJ = m.G1
	if bJ == 2 {
		goto Q
	}
	F = 2518
	G = b
	H = 2519
	I = b
	aq = E
	ar = E
R:
	bU = m.G1
	if bU == 2 {
		goto S
	}
	as = E
T:
	b1 = m.G1
	if b1 == 0 {
		goto U
	}
	K = aq
	L = ar
V:
	b3 = m.G1
	au = 0
	if base.B2i32(b3 == au)|base.B2i32(as == au) != 0 {
		goto W
	}
X:
	b6 = m.G1
	if b6 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	av = 1
	cg = m.G1
	if cg == av {
		aw = D
		ax = av
		goto d
	}
	goto c
Q:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 24
	bN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = bO
	G = bP
	H = bQ
	I = bR
	aq = bT
	ar = bS
	goto R
Z:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	goto i
S:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	as = b0
	goto T
U:
	b2 = m.G0
	J = b2 - 16
	m.G0 = J
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = at
	K = at
	L = J
	goto V
W:
	m.StepsLeft = c - 1
	b4 = Fn2501(m, K, F, G, H, I)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto Z
	}
	goto X
Y:
	m.G0 = L + 16
	goto i
y:
	ci = *(*int32)(unsafe.Add(a, uint32(b+24)))
	m.G0 = f + 16
	m.StepsLeft = c
	return ci
}
func Fn4152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ, aR, aS, f, d, ac int32
	var I, ad, J, aT, aU, aV, aW, aX, aY, aZ, i, a0, a1, ae, j, n int32
	var a2, af, a3, a4, g, a5, K, a6, a7, o, a8, ag, a9, w, ba, bb int32
	var bc, bd, be, x, bf, bg, bh, bi, c, ah, ai, L, bj, bk, bl, bm int32
	var bn, bo, bp, N, bq, br, aj, ak, y, O, bs, al, P, bt, am, bu int32
	var bv, Q, bw, an, bx, by, bz, bA, ao, z, R, S, bB, bC, ap, bD int32
	var T, bE, bF, aq, ar, as, at, bG, bH, bI, bJ, bK, bL, A, bM, bN int32
	var bO, au, av, bP, aw, p, bQ, bR, bS, e, B, bT, ax, bU, bV, ay int32
	var bW, az, C, D, bX, aA, aB, E, bY, U, bZ, b0, b1, b2, b3, F int32
	var b4, b5, b6, b7, V, W, aC, aD, b8, b9, ca, cb, cc, cd, ce, aE int32
	var cf, cg, G, ch, X, Y, Z, ci, aF, aG, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, H, cs, ct, cu, cv, cw, cx, cy, aa, cz, aH, ab, cA int32
	var q, r, s, t, u, v, cB, cC, cD, cE, cF, cG, k, cH, cI, cJ int32
	_, _ = cj, cx
	l = 0
	aI = m.G1
	if aI == 2 {
		goto g
	}
	f = l0
	d = l1
	ac = l
	I = l
	ad = l
	J = l
h:
	aT = m.G1
	if aT == 2 {
		goto i
	}
	i = l
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	j = ac
	n = ad
l:
	a2 = m.G1
	af = 0
	if base.B2i32(a2 == af)|base.B2i32(i == af) != 0 {
		goto m
	}
	g = J
n:
	a5 = m.G1
	if a5 != 0 {
		goto o
	}
	K = base.B2i32(g == 2)
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	o = K
r:
	a8 = m.G1
	if o != 0 {
		goto s
	}
	ag = 1
t:
	if ag != 0 {
		goto u
	}
	p = o
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	e = f
	B = j
x:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
	ay = B
z:
	bW = m.G1
	if bW == 0 {
		goto A
	}
	C = d
	D = ay
B:
	bX = m.G1
	if bX == 0 {
		goto C
	}
	E = D
D:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	aa = E
b:
	cz = m.G1
	if cz != 0 {
		goto I
	}
	aH = g
J:
	ab = aH
c:
	cA = m.G1
	if cA == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = aN
	d = aS
	ac = aO
	I = aP
	ad = aQ
	J = aR
	goto h
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = v
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = u
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
	m.StepsLeft = b
	return 0
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	i = aZ
	goto j
k:
	a1 = m.G0
	ae = a1 - 16
	m.G0 = ae
	j = 2
	n = ae
	goto l
m:
	m.StepsLeft = b - 1
	a3 = Fn4147(m, f, d)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		q = f
		r = d
		s = j
		t = I
		u = J
		v = 0
		goto a
	}
	g = a3
	goto n
o:
	K = I
	goto p
q:
	if K != 0 {
		ab = j
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	o = a7 & 3145728
	goto r
s:
	ag = a8
	goto t
u:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(i == 1) != 0 {
		goto L
	}
	aw = o
M:
	p = aw
	goto v
L:
	w = 0
	ba = m.G1
	if ba == 2 {
		goto N
	}
	c = f
	ah = w
	ai = w
	L = w
O:
	bj = m.G1
	if bj == 2 {
		goto P
	}
	N = w
Q:
	bq = m.G1
	if bq == 0 {
		goto R
	}
	y = ah
	O = ai
S:
	bs = m.G1
	if y != 0 {
		goto T
	}
	al = 1
U:
	P = 0
	bt = m.G1
	if base.B2i32(bt == P)|base.B2i32(N == P) != 0 {
		goto V
	}
	am = P
W:
	if am != 0 {
		goto X
	}
	Q = O
Y:
	bw = m.G1
	if bw == 0 {
		goto Z
	}
	z = y
	R = Q
	S = L
aa:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(N == 1) != 0 {
		goto ab
	}
	T = z
ac:
	bE = m.G1
	if bE == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = 1
	bP = m.G1
	if bP == av {
		q = f
		r = d
		s = j
		t = o
		u = g
		v = av
		goto a
	}
	aw = au
	goto M
N:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bf
	ah = bi
	ai = bg
	L = bh
	goto O
e:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = at
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = as
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	au = 0
	goto d
P:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	N = bp
	goto Q
R:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = 127
	ak = int32(uint32(br)>>22) & aj
	y = base.B2i32(ak != aj)
	O = ak
	goto S
T:
	al = bs
	goto U
V:
	am = al
	goto W
X:
	m.StepsLeft = b - 1
	bu = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		aq = y
		ar = O
		as = L
		at = 0
		goto e
	}
	Q = bu
	goto Y
Z:
	an = c + 16
	m.StepsLeft = b - 1
	bx = Fn1926(m, Q)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bz&32 != 0 {
		goto ae
	}
	ao = an
af:
	z = ao
	R = bx
	S = by
	goto aa
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bA
	goto af
ab:
	m.StepsLeft = b - 1
	bC = Fn5894(m, z, S, R)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bD = m.G1
	if bD == ap {
		aq = z
		ar = R
		as = S
		at = ap
		goto e
	}
	T = bC
	goto ac
ad:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bF&-3145729 | T
	au = T
	goto d
w:
	if p == 1048576 {
		ab = j
		goto c
	}
	bR = 73
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	e = bS
	B = n + 15
	goto x
y:
	ax = 1
	m.StepsLeft = b - 1
	bU = Fn5919(m, e, B, ax)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == ax {
		q = e
		r = d
		s = B
		t = p
		u = g
		v = 2
		goto a
	}
	ay = bU
	goto z
A:
	az = *(*int32)(unsafe.Add(a, uint32(d+4)))
	C = az
	D = base.B2i32(az == 0)
	goto B
C:
	if D != 0 {
		aa = D
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aB = base.B2i32(aA < 1024)
	if aA < 1024 {
		aa = aB
		goto b
	}
	E = aB
	goto D
E:
	U = 0
	bZ = m.G1
	if bZ == 2 {
		goto ag
	}
	V = C
	W = e
	aC = U
	aD = U
ah:
	b8 = m.G1
	if b8 == 2 {
		goto ai
	}
	aE = U
aj:
	cf = m.G1
	if cf == 0 {
		goto ak
	}
	X = W
	Y = aC
	Z = aD
al:
	ci = m.G1
	aF = 0
	if base.B2i32(ci == aF)|base.B2i32(aE == aF) != 0 {
		goto am
	}
an:
	cl = m.G1
	if cl == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cv = m.G1
	if cv == 1 {
		q = e
		r = C
		s = E
		t = p
		u = g
		v = 3
		goto a
	}
	goto F
ag:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	V = b4
	W = b5
	aC = b7
	aD = b6
	goto ah
ap:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(H))) = V
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = Y
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 16
	goto f
ai:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aE = ce
	goto aj
ak:
	cg = m.G0
	G = cg - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = W
	ch = *(*int32)(unsafe.Add(a, _consts[60]))
	X = ch
	Y = G + 12
	Z = G
	goto al
am:
	aG = 1
	m.StepsLeft = b - 1
	cj = Fn7065(m, V, X, aG, Y)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == aG {
		goto ap
	}
	goto an
ao:
	m.G0 = Z + 16
	goto f
G:
	m.StepsLeft = b - 1
	cx = Fn5882(m, e, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		q = e
		r = C
		s = E
		t = p
		u = g
		v = 4
		goto a
	}
	goto H
I:
	aH = aa
	goto J
K:
	m.G0 = n + 16
	m.StepsLeft = b
	return ab
}
func Fn4182(m *base.Module, l0 int32, l1 int32) float64 {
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
	bh = Fn1630(m, c, as, at)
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
	bB = *(*int32)(unsafe.Add(a, _consts[18]))
	L = bB
	goto P
Q:
	ae = 1
	m.StepsLeft = b - 1
	bD = Fn1604(m, L, ae, ae)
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
	cd = Fn1685(m, e, aP, d)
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
	cg = Fn1619(m, T)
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
	ck = Fn4451(m, d)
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
	cp = Fn1678(m, U, W, X, V)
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
	cs = Fn1619(m, Y)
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
	cZ = Fn4470(m, f)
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
	cK = *(*int32)(unsafe.Add(a, _consts[61]))
	al = cK
	goto E
F:
	m.StepsLeft = b - 1
	Fn2345(m, al, 16843952, 0)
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
func Fn4236(m *base.Module, l0 int32, l1 int32) {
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
	aW = *(*int32)(unsafe.Add(a, _consts[62]))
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
	bg = Fn6990(m, w, H, I, J, 10, ai)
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
	bU = Fn4426(m, d)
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
	bY = Fn4410(m, R)
	a = m.M
	b = m.StepsLeft
	as = bY
	goto Z
aa:
	b0 = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	b1 = Fn4410(m, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	T = b0
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2345(m, T, 16958492, q)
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
	co = *(*int32)(unsafe.Add(a, _consts[21]))
	X = co
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, X, 16890299, 0)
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
func Fn4374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, be, bf, bg, bh, bi, o, bj, bk, bl, bm, e, c, aa, aP, bn int32
	var bo, bp, bq, br, bs, bt, i, bu, bv, aQ, p, d, bw, q, bx, ab int32
	var j, by, ac, aR, bz, bA, ad, aS, bB, bC, ae, aT, bD, bE, aU, r int32
	var af, ag, aV, bF, bG, f, h, bH, bI, bJ, ah, ai, bK, aW, aX, bL int32
	var bM, bN, bO, bP, s, bQ, bR, bS, bT, t, u, v, aY, bU, bV, bW int32
	var bX, bY, bZ, b0, w, b1, b2, aj, k, b3, aZ, b4, b5, ak, b6, b7 int32
	var b8, x, y, b9, ca, a0, cb, al, cc, cd, ce, am, an, ao, cf, cg int32
	var ch, ci, cj, ck, z, cl, cm, cn, co, cp, ap, cq, aq, cr, cs, ct int32
	var cu, cv, A, cw, cx, cy, cz, B, ar, as, at, cA, cB, cC, cD, cE int32
	var cF, cG, cH, a1, a2, cI, cJ, a3, cK, cL, cM, cN, cO, cP, cQ, C int32
	var cR, cS, cT, a4, a5, cU, au, cV, g, av, cW, cX, aw, D, ax, cY int32
	var a6, cZ, c0, c1, c2, c3, E, c4, c5, c6, c7, F, G, H, a7, c8 int32
	var c9, da, db, dc, dd, de, I, df, dg, ay, l, dh, a8, di, dj, az int32
	var dk, dl, dm, J, K, dn, do, a9, dp, aA, dq, dr, ds, aB, aC, aD int32
	var dt, du, dv, dw, dx, dy, L, dz, dA, dB, dC, dD, aE, aF, aG, dE int32
	var aH, dF, ba, dG, dH, dI, dJ, dK, N, dL, dM, dN, dO, O, P, Q int32
	var bb, dP, dQ, dR, dS, dT, dU, dV, R, dW, dX, aI, n, dY, bc, dZ int32
	var d0, aJ, d1, d2, d3, S, T, d4, d5, bd, d6, aK, d7, d8, d9, aL int32
	var aM, aN, ea, eb, ec, ed, ee, ef, U, eg, eh, ei, ej, ek, V, W int32
	var X, Y, el, em, en, eo, ep, eq, Z, er, es, et int32
	aO = 0
	be = m.G1
	if be == 2 {
		goto j
	}
	e = l0
	c = l1
	aa = l2
	aP = aO
k:
	bn = m.G1
	if bn == 2 {
		goto l
	}
	i = aO
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	p = aa
	d = aP
o:
	bw = m.G1
	if bw == 0 {
		goto p
	}
	ai = p
q:
	bK = m.G1
	aW = 0
	if base.B2i32(bK == aW)|base.B2i32(i == aW) != 0 {
		goto r
	}
s:
	cp = m.G1
	if cp == 0 {
		goto t
	}
	ap = ai
u:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	au = c
w:
	cV = m.G1
	if cV == 0 {
		goto x
	}
	g = au
	av = ap
f:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	D = e
	ax = av
z:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	dD = m.G1
	if dD == 0 {
		goto C
	}
	aE = D
	aF = g
	aG = ax
D:
	dE = m.G1
	if dE == 0 {
		goto E
	}
	aH = aE
F:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	ek = m.G1
	if ek == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = bj
	c = bm
	aa = bk
	aP = bl
	goto k
b:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = Y
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = d
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 16
	m.StepsLeft = b
	return 0
l:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	i = bt
	goto m
n:
	bv = m.G0
	aQ = bv - 48
	m.G0 = aQ
	p = base.B2i32(aa == 0)
	d = aQ
	goto o
p:
	if p != 0 {
		ap = p
		goto u
	}
	q = 0
	bx = m.G0
	ab = bx - 16
	if 174 < uint32(c) {
		goto J
	}
	j = c
K:
	if j == 0 {
		f = q
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(by) <= uint32(j) {
		f = q
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ac
	aR = ac + 20
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	if bz&1 == 0 {
		goto L
	}
	ad = aR
M:
	aS = int32(uint32(j) >> 9)
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(bB) <= uint32(aS) {
		r = q
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(bC+aS<<2)))
	if ae == 0 {
		r = q
		goto g
	}
	aT = ae + 20
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if bD&1 != 0 {
		goto N
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = bE
O:
	r = aU + j&511<<3 + 8
g:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ab + 12
	af = 0
	if r == af {
		f = af
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ag == 0 {
		f = af
		goto a
	}
	aV = ag + 16
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if bF&32 == 0 {
		f = aV
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aV)))
	f = bG
a:
	h = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 4294967269 < uint32(h&-33-91) {
		g = c
		av = h
		goto f
	}
	if 4294967286 <= uint32(h-58) {
		g = c
		av = h
		goto f
	}
	if h == 0 {
		goto h
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if bH != 64 {
		goto h
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if bI == 0 {
		aE = e
		aF = c
		aG = h
		goto D
	}
h:
	if c&1 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bJ = Fn6298(m, c)
	a = m.M
	b = m.StepsLeft
	ah = bJ
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	ai = ah
	goto q
J:
	j = int32(uint32(c) >> 4)
	goto K
L:
	bA = *(*int32)(unsafe.Add(a, uint32(aR)))
	ad = bA
	goto M
N:
	aU = aT
	goto O
P:
	ah = c<<8 | 14
	goto Q
r:
	aX = 0
	bL = m.G1
	if bL == 2 {
		goto R
	}
	t = c
	u = 16960546
	v = d
	aY = aX
S:
	bU = m.G1
	if bU == 2 {
		goto T
	}
	w = aX
U:
	b1 = m.G1
	if b1 == 0 {
		goto V
	}
	k = aY
W:
	b3 = m.G1
	aZ = 0
	if base.B2i32(b3 == aZ)|base.B2i32(w == aZ) != 0 {
		goto X
	}
	ak = u
Y:
	b6 = m.G1
	if b6 == 0 {
		goto Z
	}
	x = t
	y = ak
aa:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(w == 1) != 0 {
		goto ab
	}
	al = x
ac:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(w == 2) != 0 {
		goto ad
	}
ae:
	ce = m.G1
	if ce == 0 {
		goto af
	}
ag:
	co = m.G1
	if co == 1 {
		V = e
		W = c
		X = ai
		Y = 0
		goto b
	}
	goto s
R:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = bQ
	u = bT
	v = bR
	aY = bS
	goto S
c:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ao
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	goto ag
T:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	w = b0
	goto U
V:
	b2 = m.G0
	aj = b2 - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = v
	k = aj
	goto W
X:
	m.StepsLeft = b - 1
	b4 = Fn5802(m, u, v)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		am = t
		an = u
		ao = 0
		goto c
	}
	ak = b4
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ak
	m.StepsLeft = b - 1
	b7 = Fn2362(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b7
	b8 = *(*int32)(unsafe.Add(a, _consts[65]))
	x = k + 8
	y = b8
	goto aa
ab:
	m.StepsLeft = b - 1
	ca = Fn4440(m, 2, x, y)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cb = m.G1
	if cb == a0 {
		am = x
		an = y
		ao = a0
		goto c
	}
	al = ca
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2474(m, al)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		am = al
		an = y
		ao = 2
		goto c
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aq = 0
	cr = m.G1
	if cr == 2 {
		goto ah
	}
	B = e
	ar = c
	as = aq
	at = aq
ai:
	cA = m.G1
	cB = m.G1
	if cB == 2 {
		goto aj
	}
	a1 = aq
ak:
	if base.B2i32(cA == 0)|base.B2i32(a1 == 0) != 0 {
		goto al
	}
	a3 = B
am:
	cK = m.G1
	if cK == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a5 = 1
	cU = m.G1
	if cU == a5 {
		V = e
		W = c
		X = ap
		Y = a5
		goto b
	}
	au = a4
	goto w
ah:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(A)))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = cw
	ar = cx
	as = cy
	at = cz
	goto ai
ao:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = at
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
	a4 = 0
	goto i
aj:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	a1 = cH
	goto ak
al:
	a2 = 1
	m.StepsLeft = b - 1
	cI = Fn7002(m, B, ar, as, at, a2)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == a2 {
		goto ao
	}
	a3 = cI
	goto am
an:
	a4 = a3
	goto i
x:
	m.G0 = d + 48
	m.StepsLeft = b
	return au
y:
	if g&1 != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	cX = Fn6298(m, g)
	a = m.M
	b = m.StepsLeft
	aw = cX
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	D = d + 32
	ax = aw
	goto z
ap:
	aw = g<<8 | 14
	goto aq
A:
	a6 = 0
	cZ = m.G1
	if cZ == 2 {
		goto ar
	}
	F = g
	G = 16957686
	H = D
	a7 = a6
as:
	c8 = m.G1
	if c8 == 2 {
		goto at
	}
	I = a6
au:
	df = m.G1
	if df == 0 {
		goto av
	}
	l = a7
aw:
	dh = m.G1
	a8 = 0
	if base.B2i32(dh == a8)|base.B2i32(I == a8) != 0 {
		goto ax
	}
	az = G
ay:
	dk = m.G1
	if dk == 0 {
		goto az
	}
	J = F
	K = az
aA:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(I == 1) != 0 {
		goto aB
	}
	aA = J
aC:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(I == 2) != 0 {
		goto aD
	}
aE:
	ds = m.G1
	if ds == 0 {
		goto aF
	}
aG:
	dC = m.G1
	if dC == 1 {
		V = D
		W = g
		X = ax
		Y = 2
		goto b
	}
	goto B
ar:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	c5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = c4
	G = c7
	H = c5
	a7 = c6
	goto as
d:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aD
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aB
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = l
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	goto aG
at:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	I = de
	goto au
av:
	dg = m.G0
	ay = dg - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = H
	l = ay
	goto aw
ax:
	m.StepsLeft = b - 1
	di = Fn5802(m, G, H)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		aB = F
		aC = G
		aD = 0
		goto d
	}
	az = di
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = az
	m.StepsLeft = b - 1
	dl = Fn2362(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = dl
	dm = *(*int32)(unsafe.Add(a, _consts[65]))
	J = l + 8
	K = dm
	goto aA
aB:
	m.StepsLeft = b - 1
	do = Fn4440(m, 2, J, K)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dp = m.G1
	if dp == a9 {
		aB = J
		aC = K
		aD = a9
		goto d
	}
	aA = do
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2474(m, aA)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		aB = aA
		aC = K
		aD = 2
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aG
	aH = d + 16
	goto F
G:
	ba = 0
	dG = m.G1
	if dG == 2 {
		goto aH
	}
	O = aF
	P = 16957594
	Q = aH
	bb = ba
aI:
	dP = m.G1
	if dP == 2 {
		goto aJ
	}
	R = ba
aK:
	dW = m.G1
	if dW == 0 {
		goto aL
	}
	n = bb
aM:
	dY = m.G1
	bc = 0
	if base.B2i32(dY == bc)|base.B2i32(R == bc) != 0 {
		goto aN
	}
	aJ = P
aO:
	d1 = m.G1
	if d1 == 0 {
		goto aP
	}
	S = O
	T = aJ
aQ:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(R == 1) != 0 {
		goto aR
	}
	aK = S
aS:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(R == 2) != 0 {
		goto aT
	}
aU:
	d9 = m.G1
	if d9 == 0 {
		goto aV
	}
aW:
	ej = m.G1
	if ej == 1 {
		V = aH
		W = aF
		X = aG
		Y = 3
		goto b
	}
	goto H
aH:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 16
	dK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(N)))
	dM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = dL
	P = dO
	Q = dM
	bb = dN
	goto aI
e:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = aN
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aL
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = n
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	goto aW
aJ:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	R = dV
	goto aK
aL:
	dX = m.G0
	aI = dX - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = Q
	n = aI
	goto aM
aN:
	m.StepsLeft = b - 1
	dZ = Fn5802(m, P, Q)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		aL = O
		aM = P
		aN = 0
		goto e
	}
	aJ = dZ
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aJ
	m.StepsLeft = b - 1
	d2 = Fn2362(m, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d2
	d3 = *(*int32)(unsafe.Add(a, _consts[65]))
	S = n + 8
	T = d3
	goto aQ
aR:
	m.StepsLeft = b - 1
	d5 = Fn4440(m, 2, S, T)
	a = m.M
	b = m.StepsLeft
	bd = 1
	d6 = m.G1
	if d6 == bd {
		aL = S
		aM = T
		aN = bd
		goto e
	}
	aK = d5
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2474(m, aK)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		aL = aK
		aM = T
		aN = 2
		goto e
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	E = aJ
	goto w
x:
	m.StepsLeft = b - 1
	aL = Fn1414(m, E, v)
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
	a3 = Fn4443(m, t, x)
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
	Fn7075(m, t, c, y, y, y)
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
	a8 = Fn6298(m, c)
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
	ba = Fn1428(m, d, z)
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
	bd = Fn6282(m, c)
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
	bh = Fn6298(m, i)
	a = m.M
	b = m.StepsLeft
	X = bh
	goto X
Q:
	m.StepsLeft = b - 1
	bj = Fn1428(m, d, A)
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
func Fn4501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aE, aF, aG, aH, aI, f, aJ, aK, aL, aM, aN, aO, c, d, I int32
	var aa, J, K, aP, aQ, aR, aS, aT, aU, aV, g, aW, aX, w, ab, aY int32
	var ac, L, aZ, a0, a1, a2, a3, ad, N, ae, a4, a5, x, h, i, a6 int32
	var a7, O, a8, a9, ba, bb, bc, af, bd, be, j, ag, bf, bg, bh, bi int32
	var bj, bk, bl, P, bm, ah, y, ai, bn, z, bo, aj, bp, bq, Q, br int32
	var l, ak, bs, bt, R, bu, bv, al, bw, am, bx, an, ao, ap, by, bz int32
	var bA, bB, bC, bD, aq, bE, bF, bG, S, ar, bH, as, bI, at, n, bJ int32
	var bK, e, bL, bM, bN, o, bO, A, bP, bQ, bR, B, bS, bT, bU, bV int32
	var bW, C, bX, bY, bZ, b0, T, au, av, aw, b1, b2, b3, b4, b5, b6 int32
	var b7, U, b8, b9, V, ca, D, ax, W, E, cb, ay, cc, cd, F, ce int32
	var cf, az, aA, cg, ch, aB, ci, cj, aC, aD, ck, cl, cm, cn, co, cp int32
	var G, cq, cr, cs, ct, cu, X, Y, H, cv, Z, cw, cx, p, q, r int32
	var s, t, u, cy, cz, cA, cB, cC, cD, k, cE, cF, cG int32
	_ = ch
	v = 0
	aE = m.G1
	if aE == 2 {
		goto j
	}
	c = l0
	d = l1
	I = l2
	aa = v
	J = v
	K = v
k:
	aP = m.G1
	if aP == 2 {
		goto l
	}
	g = v
m:
	aW = m.G1
	aX = m.G1
	if aX != 0 {
		goto n
	}
	w = base.B2i32(0 < c)
o:
	if w != 0 {
		goto p
	}
	ab = 1
q:
	if ab != 0 {
		goto r
	}
s:
	a1 = m.G1
	if a1 == 0 {
		goto t
	}
	x = w
	h = J
	i = K
u:
	a6 = m.G1
	if i&base.B2i32(a6 == 0) != 0 {
		n = x
		goto c
	}
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	as = x
w:
	bI = m.G1
	if bI == 0 {
		goto x
	}
	n = as
c:
	bJ = m.G1
	if bJ == 0 {
		goto y
	}
	e = n
z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	o = c
B:
	bO = m.G1
	if bO != 0 {
		goto C
	}
	A = base.B2i32(e == 0)
D:
	bP = m.G1
	if bP == 0 {
		goto E
	}
F:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
d:
	cu = m.G1
	if cu == 0 {
		goto H
	}
	X = o
	Y = A
	H = e
e:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	cx = m.G1
	if cx == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aJ
	d = aO
	I = aK
	aa = aL
	J = aM
	K = aN
	goto k
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = u
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 24
	m.StepsLeft = b
	return 0
l:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	g = aV
	goto m
n:
	w = aa
	goto o
p:
	ab = aW
	goto q
r:
	aY = m.G1
	ac = 0
	if base.B2i32(aY == ac)|base.B2i32(g == ac) != 0 {
		goto L
	}
M:
	a0 = m.G1
	if a0 == 0 {
		goto N
	}
	goto s
L:
	L = 1
	m.StepsLeft = b - 1
	Fn6954(m, c, L, L)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == L {
		p = c
		q = d
		r = w
		s = J
		t = K
		u = 0
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(c<<2+d-4)))
	a3 = m.G0
	ad = 16
	N = a3 - ad
	m.G0 = N
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	a4 = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	m.StepsLeft = b - 1
	a5 = Fn6940(m, a4)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ad
	x = c
	h = a2
	i = base.B2i32(a5 == 0)
	goto u
v:
	O = 0
	a8 = m.G1
	if a8 == 2 {
		goto O
	}
	j = h
	ag = O
P:
	bf = m.G1
	if bf == 2 {
		goto Q
	}
	P = O
R:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	y = ag
	ai = O
T:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	z = y
V:
	bo = m.G1
	aj = 0
	if base.B2i32(bo == aj)|base.B2i32(P == aj) != 0 {
		goto W
	}
	Q = j
X:
	br = m.G1
	if br == 0 {
		goto Y
	}
	l = Q
	ak = z
Z:
	bs = m.G1
	if bs == 0 {
		goto aa
	}
	R = ak
ab:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(P == 1) != 0 {
		goto ac
	}
	am = l
ad:
	bx = m.G1
	if bx == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ar = 1
	bH = m.G1
	if bH == ar {
		p = c
		q = d
		r = x
		s = h
		t = i
		u = ar
		goto a
	}
	as = S
	goto w
O:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 8
	bc = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	be = *(*int32)(unsafe.Add(a, uint32(af)+4))
	j = bd
	ag = be
	goto P
f:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ap
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	S = 0
	goto b
Q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	P = bl
	goto R
S:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	y = ah
	ai = ah & 32768
	goto T
U:
	if ai != 0 {
		l = j
		ak = y
		goto Z
	}
	z = int32(uint32(y)>>16) & 15
	goto V
W:
	m.StepsLeft = b - 1
	bp = Fn3097(m, j, z)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		an = j
		ao = z
		ap = 0
		goto f
	}
	Q = bp
	goto X
Y:
	S = Q
	goto b
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(l+28)))
	R = bt
	goto ab
ac:
	m.StepsLeft = b - 1
	bv = Fn3097(m, l, R)
	a = m.M
	b = m.StepsLeft
	al = 1
	bw = m.G1
	if bw == al {
		an = l
		ao = R
		ap = al
		goto f
	}
	am = bv
	goto ad
ae:
	S = am
	goto b
x:
	at = c - 1
	if at != 0 {
		n = at
		goto c
	}
	X = c
	Y = d
	H = 0
	goto e
y:
	if n != 1 {
		X = c
		Y = d
		H = n
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	e = bK
	goto z
A:
	m.StepsLeft = b - 1
	bM = Fn4478(m, c, d, I)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		p = c
		q = d
		r = e
		s = h
		t = i
		u = 2
		goto a
	}
	o = bM
	goto B
C:
	A = d
	goto D
E:
	if A != 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bQ&8 == 0 {
		goto d
	}
g:
	goto F
G:
	B = 0
	bS = m.G1
	if bS == 2 {
		goto af
	}
	T = o
	au = B
	av = B
	aw = B
ag:
	b1 = m.G1
	if b1 == 2 {
		goto ah
	}
	U = B
ai:
	b8 = m.G1
	if b8 == 0 {
		goto aj
	}
	D = T
	ax = au
	W = av
	E = aw
ak:
	cb = m.G1
	ay = 0
	if base.B2i32(cb == ay)|base.B2i32(U == ay) != 0 {
		goto al
	}
	F = D
am:
	ce = m.G1
	cf = m.G1
	if cf != 0 {
		goto an
	}
	az = base.B2i32(F == 2)
ao:
	if az != 0 {
		goto ap
	}
	aA = 1
aq:
	if aA != 0 {
		goto ar
	}
as:
	cj = m.G1
	if cj == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ct = m.G1
	if ct == 1 {
		p = o
		q = A
		r = e
		s = h
		t = i
		u = 3
		goto a
	}
	goto d
af:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	T = bX
	au = b0
	av = bY
	aw = bZ
	goto ag
i:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aD
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aC
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	goto h
ah:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	U = b7
	goto ai
aj:
	b9 = m.G0
	V = b9 - 16
	m.G0 = V
	m.StepsLeft = b - 1
	ca = Fn4409(m, T)
	a = m.M
	b = m.StepsLeft
	D = ca
	ax = 2
	W = V
	E = V + 15
	goto ak
al:
	m.StepsLeft = b - 1
	cc = Fn6783(m, D, E, 3956)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aC = D
		aD = 0
		goto i
	}
	F = cc
	goto am
an:
	az = E
	goto ao
ap:
	aA = ce
	goto aq
ar:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(U == 1) != 0 {
		goto au
	}
av:
	goto as
au:
	m.StepsLeft = b - 1
	ch = Fn5914(m, F)
	a = m.M
	b = m.StepsLeft
	aB = 1
	ci = m.G1
	if ci == aB {
		aC = F
		aD = aB
		goto i
	}
	goto av
at:
	m.G0 = W + 16
	goto h
H:
	m.StepsLeft = b
	return o
I:
	Z = 1
	m.StepsLeft = b - 1
	Fn6954(m, H, Z, Z)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == Z {
		p = X
		q = Y
		r = H
		s = h
		t = i
		u = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4555(m *base.Module, l0 int32, l1 int32) int32 {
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
	aK = Fn1919(m, q)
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
	aN = *(*int32)(unsafe.Add(a, _consts[50]))
	if aN <= O {
		A = 0
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(O<<4)+uint32(_consts[51])))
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
	a2 = Fn2827(m, B, 16)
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
	a6 = Fn2827(m, r, S)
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
	Fn2365(m, 16875160, f)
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
func Fn4641(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, ay, az, aA, aB, aC, i, aD, aE, aF, aG, aH, x, K, L, N int32
	var O, aI, aJ, aK, aL, aM, aN, aO, y, aP, aQ, P, aR, Q, p, j int32
	var q, k, R, aS, aT, aU, aV, aW, aX, aY, S, z, aZ, a0, a1, a2 int32
	var a3, T, a4, a5, U, V, a6, a7, a8, a9, ba, bb, bc, W, bd, be int32
	var X, bf, Y, r, l, bg, bh, Z, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, aa, br, bs, bt, ab, bu, ac, s, bv, A, bw, f, bx, by, bz int32
	var bA, bB, d, bC, bD, bE, bF, bG, bH, bI, bJ, bK, b, n, B, t int32
	var C, ad, ae, af, D, bL, bM, bN, bO, bP, bQ, bR, E, bS, bT, ag int32
	var bU, bV, bW, ah, ai, bX, bY, u, v, F, G, bZ, aj, b0, b1, ak int32
	var b2, al, b3, b4, am, b5, b6, b7, w, H, I, J, b8, b9, an, ca int32
	var ao, cb, ap, aq, ar, as, at, cc, cd, ce, cf, cg, ch, e, ci, cj int32
	var ck, au, cl, g, cm, av, aw, ax, cn, co, cp, cq, cr, cs, o, ct int32
	var cu, cv int32
	h = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	x = l0
	K = h
	L = h
	N = h
	O = h
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	y = h
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	p = K
	j = L
	q = N
	k = O
	R = h
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
n:
	aY = m.G1
	S = 0
	if base.B2i32(aY == S)|base.B2i32(y == S) != 0 {
		goto o
	}
	ac = q
p:
	s = ac
b:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	A = p
r:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(y == 1) != 0 {
		goto s
	}
t:
	g = A
a:
	cm = m.G1
	if cm == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	x = aD
	K = aE
	L = aH
	N = aG
	O = aF
	goto h
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ax
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 20
	m.StepsLeft = c
	return 0
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	y = aO
	goto j
k:
	aQ = m.G0
	P = aQ - 16
	m.G0 = P
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = int32(uint32(aR)>>8) & 127
	p = 0
	j = Q
	q = 16897772
	k = P
	R = Q - 14
	goto l
m:
	switch R {
	case 0, 1, 25, 28, 32, 33:
		g = p
		goto a
	default:
	case 22:
		goto v
	case 23:
		goto w
	case 24:
		goto x
	case 26:
		goto y
	case 27:
		goto z
	case 99:
		s = q
		goto b
	case 100:
		goto A
	}
	goto n
A:
	s = 16894198
	goto b
z:
	aX = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	g = aX
	goto a
y:
	aW = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	g = aW
	goto a
x:
	aV = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	g = aV
	goto a
w:
	aU = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	g = aU
	goto a
v:
	aT = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	g = aT
	goto a
o:
	z = 0
	aZ = m.G1
	if aZ == 2 {
		goto B
	}
	U = z
	V = z
C:
	a6 = m.G1
	if a6 == 2 {
		goto D
	}
	W = z
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	r = U
	l = V
G:
	bg = m.G1
	if bg == 0 {
		goto H
	}
I:
	bh = m.G1
	Z = 0
	if base.B2i32(bh == Z)|base.B2i32(W == Z) != 0 {
		goto J
	}
K:
	bj = m.G1
	if bj == 0 {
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
d:
	bu = m.G1
	if bu == 1 {
		av = p
		aw = q
		ax = 0
		goto c
	}
	ac = ab
	goto p
B:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	a5 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = a5
	V = a4
	goto C
O:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = l
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = r
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 8
	ab = 0
	goto d
D:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	W = bc
	goto E
F:
	be = m.G0
	X = be - 16
	m.G0 = X
	if uint32(j) <= 111 {
		goto P
	}
	Y = 0
Q:
	r = Y
	l = X
	goto G
P:
	bf = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[66])))
	Y = bf
	goto Q
H:
	if r != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	goto I
J:
	m.StepsLeft = c - 1
	Fn2365(m, 16884778, l)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto O
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.G0 = l + 16
	ab = r
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	A = 0
	goto r
s:
	f = 0
	bx = m.G1
	if bx == 2 {
		goto R
	}
	b = x
	n = f
	B = 16809059
	t = k
	C = f
	ad = f
	ae = f
	af = f
	D = f
S:
	bL = m.G1
	if bL == 2 {
		goto T
	}
	E = f
U:
	bS = m.G1
	if bS == 0 {
		goto V
	}
	u = n
	v = ad
	F = ae
	G = af
W:
	bZ = m.G1
	aj = 0
	if base.B2i32(bZ == aj)|base.B2i32(E == aj) != 0 {
		goto X
	}
	ak = u
Y:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	w = b
	H = ak
	I = C
	J = D
aa:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(E == 1) != 0 {
		goto ab
	}
	ao = w
ac:
	cb = m.G1
	if cb == 0 {
		goto ad
	}
e:
	au = 1
	cl = m.G1
	if cl == au {
		av = A
		aw = s
		ax = au
		goto c
	}
	goto t
R:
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
	b = bC
	n = bK
	B = bD
	t = bE
	C = bF
	ad = bG
	ae = bH
	af = bI
	D = bJ
	goto S
f:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = at
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = as
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 36
	goto e
T:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	E = bR
	goto U
V:
	bT = m.G0
	ag = bT - 16
	m.G0 = ag
	if n != 0 {
		goto ae
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bW = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ah = bV - bW
	ai = b + 144
af:
	bX = *(*int32)(unsafe.Add(a, uint32(ai)))
	bY = *(*int32)(unsafe.Add(a, uint32(b+180)))
	u = bY
	v = ag
	F = ah
	G = bX
	goto W
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ah = bU
	ai = n + 8
	goto af
X:
	m.StepsLeft = c - 1
	b0 = Fn3384(m, u)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		ap = b
		aq = u
		ar = C
		as = D
		at = 0
		goto f
	}
	ak = b0
	goto Y
Z:
	al = b + 240
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	b4 = b3 | 4096
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(b4)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	am = b + 260
	b5 = *(*int32)(unsafe.Add(a, uint32(am)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b+152)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b+156)))
	w = b7
	H = am
	I = b5
	J = b6
	goto aa
ab:
	m.StepsLeft = c - 1
	b9 = Fn2344(m, I, J, G, F, w, B, t)
	a = m.M
	c = m.StepsLeft
	an = 1
	ca = m.G1
	if ca == an {
		ap = w
		aq = H
		ar = I
		as = J
		at = an
		goto f
	}
	ao = b9
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(H))) = ao
	m.G0 = v + 16
	goto e
u:
	m.G0 = k + 16
	m.StepsLeft = c
	return g
}
func Fn4651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	n := m.StepsLeft
	a := m.M
	var f, o, g, ae, d, af, h, b, y, z, A, B, p, C, D, E int32
	var F, G, H, ag, I, s, J, i int32
	var q, K, L, ah, ai, c, e, N, O, P, Q, t, u, j, r, R int64
	var S, k, v, T, U, V, w, W, X, Y, Z, l, x, aa, ab, ac int64
	var ad int64
	f = 0
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 4294967296
	o = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int64)(unsafe.Add(a, uint32(l0+4))) = q
	if g == f {
		i = f
	} else {
		ae = *(*int32)(unsafe.Add(a, uint32(l1+144)))
		if ae != base.I32_wrap_i64(q) {
			i = f
		} else {
			if q < 0 {
				i = f
			} else {
				d = base.I32_wrap_i64(int64(uint64(q) >> 32))
				af = *(*int32)(unsafe.Add(a, uint32(l1+44)))
				if af-g < d {
					i = f
				} else {
					K = 0
					L = 1
					if o <= 0 {
						h = g
						c = K
						e = L
						b = 0
					} else {
						if d < o {
							h = g
							c = K
							e = L
							b = 0
						} else {
							ah = int64(*(*int32)(unsafe.Add(a, uint32(l1+60))))
							ai = int64(*(*int32)(unsafe.Add(a, uint32(l1+56))))
							h = g + o
							c = ah
							e = ai
							b = o
						}
					}
					if b < d {
						if (d-b)&1 != 0 {
							y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
							if y != 9 {
								if c != 0 {
									N = c
								} else {
									N = e
								}
								if y == 32 {
									O = c
								} else {
									O = N
								}
								P = O
								Q = e
							} else {
								P = c
								Q = (e-1)&-8 + 8
							}
							z = 1
							A = h + z
							t = P
							u = Q + 1
							B = b + z
						} else {
							A = h
							t = c
							u = e
							B = b
						}
						if d-1 != b {
							p = A
							j = t
							r = u
							C = d - B
							for {
								n--
								if n < 0 {
									n = base.StepsOut(m, n)
								}
								D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
								if D == 9 {
									k = j
									v = (r-1)&-8 + 8
								} else {
									if j != 0 {
										R = j
									} else {
										R = r
									}
									if D == 32 {
										S = j
									} else {
										S = R
									}
									k = S
									v = r
								}
								E = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
								if E != 9 {
									T = v + 1
									if k != 0 {
										U = k
									} else {
										U = T
									}
									if E == 32 {
										V = k
									} else {
										V = U
									}
									w = V
									W = T
								} else {
									w = k
									W = v&-8 + 8
								}
								F = 2
								X = W + 1
								G = C - F
								if G != 0 {
									p = p + F
									j = w
									r = X
									C = G
									continue
								}
								break
								break
							}
							Y = w
							Z = X
						} else {
							Y = t
							Z = u
						}
						l = Y
						x = Z
						H = d
					} else {
						l = c
						x = e
						H = b
					}
					*(*int32)(unsafe.Add(a, uint32(l1+52))) = H
					ag = base.B2i32(l != 0)
					*(*int32)(unsafe.Add(a, uint32(l0+16))) = ag
					aa = 2147483647
					if uint64(aa) <= uint64(l) {
						ab = aa
					} else {
						ab = l
					}
					I = base.I32_wrap_i64(ab)
					*(*int32)(unsafe.Add(a, uint32(l1+60))) = I
					ac = 2147483647
					if uint64(ac) <= uint64(x) {
						ad = ac
					} else {
						ad = x
					}
					s = base.I32_wrap_i64(ad)
					*(*int32)(unsafe.Add(a, uint32(l1+56))) = s
					*(*int32)(unsafe.Add(a, uint32(l0+12))) = s
					if l != 0 {
						J = I
					} else {
						J = s
					}
					i = J
				}
			}
		}
	}
	m.StepsLeft = n
	return i
}
func Fn4668(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, W, X, Y, Z, aa, e, ab, ac, ad, ae, af, ag, d, c, l int32
	var K, n, o, ah, ai, aj, ak, al, am, an, g, ao, p, ap, C, h int32
	var aq, D, L, ar, as, E, N, at, au, F, O, av, aw, P, q, ax int32
	var G, i, ay, Q, az, aA, H, aB, r, aC, s, t, aD, R, S, aE int32
	var aF, I, aG, aH, u, T, aI, U, aJ, aK, aL, V, aM, j, v, w int32
	var aN, aO, aP, aQ, aR, aS, J, aT, aU, aV, x, y, z, A, B, aW int32
	var aX, aY, aZ, a0, a1, f, a2, a3, a4 int32
	_ = aU
	k = 0
	W = m.G1
	if W == 2 {
		goto g
	}
	d = l0
	c = l1
	l = l2
	K = k
	n = k
	o = k
h:
	ah = m.G1
	if ah == 2 {
		goto i
	}
	g = k
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	s = K
	t = n
l:
	aD = m.G1
	R = 0
	if base.B2i32(aD == R)|base.B2i32(g == R) != 0 {
		goto m
	}
	I = s
n:
	aG = m.G1
	aH = m.G1
	if aH != 0 {
		goto o
	}
	u = base.B2i32(I == 0)
p:
	if u != 0 {
		goto q
	}
	T = 1
r:
	if T != 0 {
		goto s
	}
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
	j = u
	v = t
	w = o
v:
	aN = m.G1
	if aN == 0 {
		goto w
	}
x:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	aQ = m.G1
	if aQ == 0 {
		goto A
	}
d:
	aR = m.G1
	if aR == 0 {
		goto B
	}
	J = d
C:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
a:
	m.StepsLeft = b
	return
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = ab
	c = ag
	l = ac
	K = ad
	n = ae
	o = af
	goto h
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = B
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 24
	m.StepsLeft = b
	return
i:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	g = an
	goto j
k:
	if c == 3889 {
		goto a
	}
	if uint32(c) < 175 {
		r = n
		goto c
	}
	if c&14 != 0 {
		r = n
		goto c
	}
	p = 0
	ap = m.G0
	C = ap - 16
	if 174 < uint32(c) {
		goto E
	}
	h = c
F:
	if h == 0 {
		G = p
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(aq) <= uint32(h) {
		G = p
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	L = D + 20
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if ar&1 == 0 {
		goto G
	}
	E = L
H:
	N = int32(uint32(h) >> 9)
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(at) <= uint32(N) {
		q = p
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = *(*int32)(unsafe.Add(a, uint32(au+N<<2)))
	if F == 0 {
		q = p
		goto f
	}
	O = F + 20
	av = int32(*(*uint8)(unsafe.Add(a, uint32(F+16))))
	if av&1 != 0 {
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aw
J:
	q = P + h&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = C + 12
	if q == 0 {
		goto K
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q+4)))
	G = ax
e:
	i = G
L:
	ay = base.B2i32(i == 0)
	if i == 0 {
		r = ay
		goto c
	}
	Q = i + 16
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if az&32 != 0 {
		goto M
	}
	H = Q
N:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aB == 95 {
		goto a
	}
	r = H
c:
	aC = *(*int32)(unsafe.Add(a, uint32(d+132)))
	s = aC
	t = r
	goto l
E:
	h = int32(uint32(c) >> 4)
	goto F
G:
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	E = as
	goto H
I:
	P = O
	goto J
K:
	i = 0
	goto L
M:
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	H = aA
	goto N
m:
	S = 0
	m.StepsLeft = b - 1
	aE = Fn5818(m, s, c, S)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		x = d
		y = s
		z = t
		A = o
		B = S
		goto b
	}
	I = aE
	goto n
o:
	u = I
	goto p
q:
	T = aG
	goto r
s:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(g == 1) != 0 {
		goto O
	}
P:
	aK = m.G1
	if aK == 0 {
		goto Q
	}
	goto t
O:
	m.StepsLeft = b - 1
	Fn4572(m, d, l, 16861055)
	a = m.M
	b = m.StepsLeft
	U = 1
	aJ = m.G1
	if aJ == U {
		x = d
		y = u
		z = t
		A = o
		B = U
		goto b
	}
	goto P
Q:
	m.StepsLeft = b
	return
u:
	V = d + 224
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	j = aM
	v = V
	w = base.B2i32(c == 0)
	goto v
w:
	if w != 0 {
		goto d
	}
	if j&268435456 == 0 {
		goto d
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn4572(m, d, l, 16826314)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		x = d
		y = j
		z = v
		A = w
		B = 2
		goto b
	}
	goto z
A:
	m.StepsLeft = b
	return
B:
	*(*int32)(unsafe.Add(a, uint32(v))) = j | 536870912
	aS = *(*int32)(unsafe.Add(a, uint32(d+132)))
	J = aS
	goto C
D:
	m.StepsLeft = b - 1
	aU = Fn5821(m, J, c, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		x = J
		y = j
		z = v
		A = w
		B = 3
		goto b
	}
	goto a
	goto a
}
func Fn4744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	D = 16801612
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
	bR = Fn7081(m)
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
	bV = Fn2352(m, aw, B, C, D, l)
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
	bY = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	bZ = *(*int32)(unsafe.Add(a, _consts[4]))
	O = bZ
	P = f + 12
	Q = bY
	goto N
O:
	R = 1
	m.StepsLeft = b - 1
	b1 = Fn7065(m, Q, O, R, P)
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
	Z = 16856317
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
	U = 16850792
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
	G = 16807773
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
	cD = Fn7081(m)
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
	cH = Fn2352(m, aY, E, F, G, u)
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
	cK = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ah
	cL = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = cL
	aj = h + 12
	ak = cK
	goto aJ
aK:
	al = 1
	m.StepsLeft = b - 1
	cN = Fn7065(m, ak, ai, al, aj)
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
func Fn4784(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, Y, Z, aa, ab, ac, n, ad, ae, af, ag, c, H, f, g, ah int32
	var ai, aj, ak, al, am, an, o, ao, d, ap, aq, I, J, p, w, h int32
	var ar, q, x, y, as, K, at, au, L, av, N, O, aw, P, ax, Q int32
	var R, z, S, T, ay, U, az, V, e, i, j, aA, aB, aC, r, aD int32
	var aE, W, aF, A, aG, B, aH, aI, X, aJ, k, s, t, u, aK, aL int32
	var aM, C, D, E, F, G, aN, aO, aP, aQ, aR, aS, v, aT, aU, aV int32
	l = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	c = l0
	H = l
	f = l
	g = l
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	o = l
f:
	ao = m.G1
	if ao != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	p = d
	w = f
	h = g
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	y = w
l:
	as = m.G1
	K = 0
	if base.B2i32(as == K)|base.B2i32(o == K) != 0 {
		goto m
	}
n:
	au = m.G1
	if au == 0 {
		goto o
	}
	L = y
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	Q = c
	R = p
r:
	z = Q
	S = R
	T = L
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto t
	}
	e = z
	i = S
	j = T
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	r = e
w:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	A = r
y:
	aG = m.G1
	if aG == 0 {
		goto z
	}
	B = A
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	X = B
C:
	aJ = m.G1
	if aJ == 0 {
		goto D
	}
	k = X
	s = i
	t = j
	u = h
a:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(o == 2) != 0 {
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
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	af = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = ad
	H = ag
	f = ae
	g = af
	goto d
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = G
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = C
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = F
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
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
	o = an
	goto f
g:
	d = H
	goto h
i:
	if d != 0 {
		k = c
		s = d
		t = f
		u = g
		goto a
	}
	if c&3 != 0 {
		k = c
		s = d
		t = f
		u = g
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&31 != 12 {
		k = c
		s = d
		t = f
		u = g
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	J = I & -2
	p = J
	w = J
	h = I
	goto j
k:
	q = w
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 17997600 {
		L = q
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if x != 0 {
		q = x
		goto H
	}
	y = x
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, p, 17997600)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		C = c
		D = p
		E = y
		F = h
		G = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	N = c + 20
	O = h & 1
	if O != 0 {
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	P = aw
J:
	ax = *(*int32)(unsafe.Add(a, uint32(P+16)))
	Q = ax
	R = O
	goto r
I:
	P = N
	goto J
t:
	U = *(*int32)(unsafe.Add(a, uint32(z+8)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	V = az & 15
	e = U
	i = base.B2i32(V == 6)
	j = V
	goto u
v:
	if i != 0 {
		B = e
		goto A
	}
	switch j {
	case 0:
		goto K
	default:
		X = e
		goto C
	case 4:
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	r = aC
	goto w
K:
	aB = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b
	return aB
x:
	m.StepsLeft = b - 1
	aE = Fn4782(m, r, 0)
	a = m.M
	b = m.StepsLeft
	W = 1
	aF = m.G1
	if aF == W {
		C = r
		D = i
		E = j
		F = h
		G = W
		goto b
	}
	A = aE
	goto y
z:
	m.StepsLeft = b
	return A
B:
	aI = *(*int32)(unsafe.Add(a, uint32(B+8)))
	z = aI
	S = i
	T = j
	goto s
D:
	m.StepsLeft = b
	return 0
E:
	m.StepsLeft = b - 1
	Fn2372(m, k, 16872902)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		C = k
		D = s
		E = t
		F = u
		G = 2
		goto b
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4936(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = 17997804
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
	Fn2371(m, C, l)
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
	Fn2372(m, c, S)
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
	bD = *(*int32)(unsafe.Add(a, _consts[67]))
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
	bU = Fn6838(m, H, T, 2)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[68]))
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
	cp = Fn6838(m, K, U, 2)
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
	cF = Fn4254(m, h)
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
	cK = Fn4254(m, d)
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
func Fn4969(m *base.Module, l0 int32, l1 int32) {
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
	Fn2876(m, B, q)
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
	Fn2876(m, l, n)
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
	Fn2888(m, c)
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
	Fn2867(m, e, r)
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
	Fn2867(m, e, o)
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
	Fn4970(m, e, c)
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
	Fn2876(m, v, w)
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
func Fn4980(m *base.Module, l0 int32) {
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
	F = 3020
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
	a6 = Fn5833(m, E, 3470, I, G, I)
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
	bq = Fn5818(m, t, l, 0)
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
	Fn4982(m, x)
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
	Fn2967(m, c-12)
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
func Fn5032(m *base.Module, l0 int32) int32 {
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
	bi = *(*int32)(unsafe.Add(a, _consts[69]))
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
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ar
	P = ar
	Q = O
	goto P
Q:
	m.StepsLeft = b - 1
	bE = Fn6988(m, P, L, N, x)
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
	bS = *(*int32)(unsafe.Add(a, _consts[70]))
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
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ay
	V = ay
	W = U
	goto Z
aa:
	m.StepsLeft = b - 1
	ce = Fn6988(m, V, S, T, z)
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
		p = 18652948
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
	aD = 18654428
ai:
	p = aD
	goto c
ag:
	p = 18652944
	goto c
af:
	p = 18652940
	goto c
ah:
	aD = 18652876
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
	aK = Fn4409(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cP = Fn7063(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = aK
	q = cP
	r = aJ
	goto ao
ap:
	if q != 0 {
		cR = *(*int32)(unsafe.Add(a, _consts[71]))
		g = 0
		Z = r + 12
		aa = cR
		goto aq
	}
	h = 0
	goto a
ar:
	m.StepsLeft = b - 1
	cT = Fn5818(m, aa, q, Z)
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
	dc = *(*int32)(unsafe.Add(a, _consts[72]))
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
	aV = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aV
	ah = aV
	ai = ag
	goto aE
aF:
	m.StepsLeft = b - 1
	dy = Fn6988(m, ah, ae, af, E)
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
func Fn5115(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, by, bz, bA, bB, bC, e, bD, bE, bF, bG, bH, bI, bJ, h, o int32
	var aJ, aK, aL, aM, A, bK, bL, bM, bN, bO, bP, bQ, B, bR, bS, aN int32
	var aO, aP, p, C, W, q, bT, X, bU, aQ, bV, bW, D, bX, bY, i int32
	var bZ, b0, E, aR, aS, b1, r, b2, b3, b4, b5, b6, j, b7, b8, b9 int32
	var ca, cb, cc, Y, Z, aT, aU, aa, ab, cd, ce, cf, cg, ch, ci, cj int32
	var ac, ck, cl, s, cm, F, G, H, I, cn, aV, co, cp, ad, cq, ae int32
	var cr, af, aW, aX, ag, t, cs, aY, c, aZ, a0, a1, ct, ah, a2, a3 int32
	var ai, cu, u, J, K, aj, cv, ak, al, L, N, cw, a4, cx, cy, am int32
	var an, cz, cA, cB, cC, a5, a6, a7, a8, a9, ba, cD, cE, cF, cG, cH int32
	var cI, k, cJ, cK, cL, bb, cM, cN, cO, ao, cP, cQ, cR, ap, bc, cS int32
	var v, cT, cU, cV, cW, cX, l, cY, cZ, c0, c1, c2, c3, aq, ar, bd int32
	var be, as, at, c4, c5, c6, c7, c8, c9, da, au, db, dc, w, dd, O int32
	var P, Q, R, de, bf, df, dg, av, dh, aw, di, ax, bg, bh, ay, x int32
	var dj, bi, d, bj, bk, bl, dk, az, bm, bn, aA, dl, y, S, T, aB int32
	var dm, aC, aD, U, V, dn, bo, do, dp, aE, aF, dq, dr, ds, dt, bp int32
	var bq, br, bs, bt, bu, du, dv, dw, dx, dy, dz, n, dA, dB, dC, dD int32
	var dE, bv, dF, dG, dH, bw, dI, bx, z, dJ, aG, aH, aI, dK, dL, dM int32
	var dN, dO, dP, f, dQ, dR, dS int32
	g = 0
	by = m.G1
	if by == 2 {
		goto k
	}
	h = l0
	o = l1
	aJ = g
	aK = g
	aL = g
	aM = g
	A = g
l:
	bK = m.G1
	if bK == 2 {
		goto m
	}
	B = g
n:
	bR = m.G1
	if bR == 0 {
		goto o
	}
	p = aJ
	C = aK
	W = aL
	q = aM
p:
	bT = m.G1
	if bT == 0 {
		goto q
	}
	X = W
r:
	bU = m.G1
	aQ = 0
	if base.B2i32(bU == aQ)|base.B2i32(B == aQ) != 0 {
		goto s
	}
	D = C
t:
	bX = m.G1
	bY = m.G1
	if bY != 0 {
		goto u
	}
	if D == 0 {
		z = p
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if bZ != 1 {
		z = i
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if i != b0 {
		z = i
		goto a
	}
	E = i
	aR = base.B2i32(A == 0)
v:
	if aR != 0 {
		goto w
	}
	aS = 1
x:
	if aS != 0 {
		goto y
	}
z:
	cO = m.G1
	if cO == 0 {
		goto A
	}
	ap = E
	bc = D
B:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(B == 2) != 0 {
		goto C
	}
D:
	dE = m.G1
	if dE == 0 {
		goto E
	}
F:
	bw = ap
G:
	dI = m.G1
	if dI != 0 {
		goto H
	}
	bx = 0
I:
	z = bx
a:
	dJ = m.G1
	if dJ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 28
	bC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = bD
	o = bJ
	aJ = bF
	aK = bG
	aL = bH
	aM = bI
	A = bE
	goto l
b:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = aI
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 28
	m.StepsLeft = b
	return 0
m:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	B = bQ
	goto n
o:
	bS = m.G0
	aN = bS - 16
	m.G0 = aN
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(h+84)))
	p = aO
	C = aP
	W = base.B2i32(aP == aO)
	q = aN
	goto p
q:
	if W != 0 {
		z = p
		goto a
	}
	X = q + 12
	goto r
s:
	m.StepsLeft = b - 1
	bV = Fn5818(m, C, o, X)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		aG = p
		aH = C
		aI = 0
		goto b
	}
	D = bV
	goto t
u:
	E = p
	aR = A
	goto v
w:
	aS = bX
	goto x
y:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(B == 1) != 0 {
		goto K
	}
L:
	cN = m.G1
	if cN == 0 {
		bw = E
		goto G
	}
	goto z
K:
	r = 0
	b2 = m.G1
	if b2 == 2 {
		goto M
	}
	Y = h
	Z = o
	aT = r
	aU = r
	aa = r
	ab = r
N:
	cd = m.G1
	if cd == 2 {
		goto O
	}
	ac = r
P:
	ck = m.G1
	if ck == 0 {
		goto Q
	}
	F = Y
	G = Z
	H = aT
	I = aU
R:
	cn = m.G1
	aV = 0
	if base.B2i32(cn == aV)|base.B2i32(ac == aV) != 0 {
		goto S
	}
	ad = F
T:
	cq = m.G1
	if cq != 0 {
		goto U
	}
	ae = base.B2i32(ad == 0)
V:
	cr = m.G1
	if cr == 0 {
		goto W
	}
	aX = ae
	ag = G
	t = aa
X:
	cs = m.G1
	if ag != 0 {
		goto Y
	}
	aY = 1
Z:
	if aY != 0 {
		goto aa
	}
ab:
	cB = m.G1
	if cB == 0 {
		goto ac
	}
c:
	cC = m.G1
	if cC == 0 {
		goto ad
	}
d:
	bb = 1
	cM = m.G1
	if cM == bb {
		aG = E
		aH = D
		aI = bb
		goto b
	}
	goto L
M:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Y = b7
	Z = cc
	aT = b8
	aU = b9
	aa = ca
	ab = cb
	goto N
e:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = ba
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = a9
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 24
	goto d
O:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ac = cj
	goto P
Q:
	cl = m.G0
	s = cl - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Z
	cm = *(*int32)(unsafe.Add(a, uint32(Y+84)))
	F = cm
	G = s + 12
	H = s + 8
	I = s
	goto R
S:
	m.StepsLeft = b - 1
	co = Fn5829(m, F, G, H)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		a5 = F
		a6 = G
		a7 = H
		a8 = aa
		a9 = ab
		ba = 0
		goto e
	}
	ad = co
	goto T
U:
	ae = ad
	goto V
W:
	if ae != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(af)))
	aX = aW
	ag = base.B2i32(aW == af)
	t = af
	goto X
Y:
	aY = cs
	goto Z
aa:
	c = aX
	aZ = ag
	a0 = H
	a1 = ab
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = m.G1
	if ct == 0 {
		goto af
	}
	u = c
	J = aZ
	K = a0
	aj = a1
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
	L = K
	N = aj
ai:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(ac == 1) != 0 {
		goto aj
	}
ak:
	cy = m.G1
	if cy == 0 {
		goto al
	}
am:
	am = L
	an = N
f:
	cz = m.G1
	if cz == 0 {
		goto an
	}
ao:
	goto ab
af:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = 4
	a3 = c + a2
	ai = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(ah+a2))) = ai
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	*(*int32)(unsafe.Add(a, uint32(a3))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	u = ah
	J = c
	K = base.B2i32(cu != 1)
	aj = ai
	goto ag
ah:
	if K != 0 {
		am = K
		an = aj
		goto f
	}
	ak = J - 4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 0 {
		am = ak
		an = al
		goto f
	}
	L = ak
	N = al
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4982(m, N)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cx = m.G1
	if cx == a4 {
		a5 = u
		a6 = J
		a7 = L
		a8 = t
		a9 = N
		ba = a4
		goto e
	}
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	goto am
an:
	m.StepsLeft = b - 1
	Fn2967(m, J-12)
	a = m.M
	b = m.StepsLeft
	cA = base.B2i32(u != t)
	if u != t {
		c = u
		aZ = cA
		a0 = am
		a1 = an
		goto ae
	}
	goto ao
ac:
	m.StepsLeft = b - 1
	Fn2967(m, t)
	a = m.M
	b = m.StepsLeft
	goto c
ad:
	m.G0 = I + 16
	goto d
A:
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	if ao != 0 {
		goto ap
	}
aq:
	ap = h - -64
	bc = ao
	goto B
ap:
	cP = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	cR = 1
	*(*uint8)(unsafe.Add(a, uint32(cQ+320))) = uint8(cR)
	goto aq
C:
	v = 0
	cT = m.G1
	if cT == 2 {
		goto ar
	}
	aq = h
	ar = o
	bd = v
	be = v
	as = v
	at = v
as:
	c4 = m.G1
	if c4 == 2 {
		goto at
	}
	au = v
au:
	db = m.G1
	if db == 0 {
		goto av
	}
	O = aq
	P = ar
	Q = bd
	R = be
aw:
	de = m.G1
	bf = 0
	if base.B2i32(de == bf)|base.B2i32(au == bf) != 0 {
		goto ax
	}
	av = O
ay:
	dh = m.G1
	if dh != 0 {
		goto az
	}
	aw = base.B2i32(av == 0)
aA:
	di = m.G1
	if di == 0 {
		goto aB
	}
	bh = aw
	ay = P
	x = as
aC:
	dj = m.G1
	if ay != 0 {
		goto aD
	}
	bi = 1
aE:
	if bi != 0 {
		goto aF
	}
aG:
	ds = m.G1
	if ds == 0 {
		goto aH
	}
g:
	dt = m.G1
	if dt == 0 {
		goto aI
	}
h:
	dD = m.G1
	if dD == 1 {
		aG = ap
		aH = bc
		aI = 2
		goto b
	}
	goto D
ar:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 24
	cX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aq = cY
	ar = c3
	bd = cZ
	be = c0
	as = c1
	at = c2
	goto as
i:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bu
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bt
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 24
	goto h
at:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	au = da
	goto au
av:
	dc = m.G0
	w = dc - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ar
	dd = *(*int32)(unsafe.Add(a, uint32(aq+84)))
	O = dd
	P = w + 12
	Q = w + 8
	R = w
	goto aw
ax:
	m.StepsLeft = b - 1
	df = Fn5829(m, O, P, Q)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		bp = O
		bq = P
		br = Q
		bs = as
		bt = at
		bu = 0
		goto i
	}
	av = df
	goto ay
az:
	aw = av
	goto aA
aB:
	if aw != 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(ax)))
	bh = bg
	ay = base.B2i32(bg == ax)
	x = ax
	goto aC
aD:
	bi = dj
	goto aE
aF:
	d = bh
	bj = ay
	bk = Q
	bl = at
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = m.G1
	if dk == 0 {
		goto aK
	}
	y = d
	S = bj
	T = bk
	aB = bl
aL:
	dm = m.G1
	if dm == 0 {
		goto aM
	}
	U = T
	V = aB
aN:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(au == 1) != 0 {
		goto aO
	}
aP:
	dp = m.G1
	if dp == 0 {
		goto aQ
	}
aR:
	aE = U
	aF = V
j:
	dq = m.G1
	if dq == 0 {
		goto aS
	}
aT:
	goto aG
aK:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = 4
	bn = d + bm
	aA = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(az+bm))) = aA
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	*(*int32)(unsafe.Add(a, uint32(bn))) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	y = az
	S = d
	T = base.B2i32(dl != 1)
	aB = aA
	goto aL
aM:
	if T != 0 {
		aE = T
		aF = aB
		goto j
	}
	aC = S - 4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		aE = aC
		aF = aD
		goto j
	}
	U = aC
	V = aD
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4982(m, V)
	a = m.M
	b = m.StepsLeft
	bo = 1
	do = m.G1
	if do == bo {
		bp = y
		bq = S
		br = U
		bs = x
		bt = V
		bu = bo
		goto i
	}
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2967(m, S-12)
	a = m.M
	b = m.StepsLeft
	dr = base.B2i32(y != x)
	if y != x {
		d = y
		bj = dr
		bk = aE
		bl = aF
		goto aJ
	}
	goto aT
aH:
	m.StepsLeft = b - 1
	Fn2967(m, x)
	a = m.M
	b = m.StepsLeft
	goto g
aI:
	m.G0 = R + 16
	goto h
E:
	bv = *(*int32)(unsafe.Add(a, _consts[11]))
	if bv != 0 {
		goto aU
	}
aV:
	goto F
aU:
	dF = *(*int32)(unsafe.Add(a, uint32(bv+28)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+12)))
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(dG+320))) = uint8(dH)
	goto aV
H:
	bx = bw
	goto I
J:
	m.G0 = q + 16
	m.StepsLeft = b
	return z
}
func Fn5177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ai, aj, ak, al, am, l, an, ao, ap, aq, ar, e, c, d, E int32
	var Q, as, at, au, av, aw, ax, ay, g, az, f, aA, aB, R, h, S int32
	var z, aC, aD, A, i, j, k, T, aE, U, aF, V, aG, aH, aI, W int32
	var F, aJ, G, H, aK, X, aL, aM, n, B, C, D, aN, Y, aO, aP int32
	var o, p, q, r, aQ, aR, aS, Z, aa, ab, ac, aT, ad, aU, aV, aW int32
	var aX, aY, I, aZ, a0, a1, J, K, L, a2, a3, a4, a5, a6, a7, a8 int32
	var N, a9, ae, ba, bb, O, bc, af, bd, be, ag, ah, bf, bg, bh, bi int32
	var bj, bk, P, bl, bm, bn, bo, bp, s, t, u, v, w, bq, br, bs int32
	var bt, bu, bv, x, bw, bx, by int32
	y = 0
	ai = m.G1
	if ai == 2 {
		goto e
	}
	e = l0
	c = l1
	d = l2
	E = y
	Q = y
f:
	as = m.G1
	if as == 2 {
		goto g
	}
	g = y
h:
	az = m.G1
	if az != 0 {
		goto i
	}
	f = base.B2i32(e < 2)
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	A = e
	i = c
	j = E
	k = f
	T = y
l:
	aE = m.G1
	U = 0
	if T&base.B2i32(aE == U) == U {
		goto m
	}
	F = A
n:
	aJ = m.G1
	if aJ == 0 {
		goto o
	}
	H = F
p:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	aM = m.G1
	if aM == 0 {
		goto s
	}
	n = H
	B = i
	C = j
	D = k
c:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
u:
	aP = m.G1
	if aP == 0 {
		goto v
	}
	o = n
	p = B
	q = C
	r = D
b:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
x:
	aS = m.G1
	if aS == 0 {
		goto y
	}
	Z = o
	aa = p
	ab = q
	ac = r
z:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 4) != 0 {
		goto A
	}
B:
	bp = m.G1
	if bp == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e = an
	c = ao
	d = ap
	E = ar
	Q = aq
	goto f
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = w
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(x))) = s
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = u
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	m.StepsLeft = b
	return 0
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	g = ay
	goto h
i:
	f = Q
	goto j
k:
	if f != 0 {
		n = e
		B = c
		C = E
		D = f
		goto c
	}
	if e == 2 {
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aB&-3 != 0 {
		goto E
	}
	R = 0
F:
	h = R
	S = base.B2i32(e == 3)
G:
	if S == 0 {
		n = e
		B = c
		C = h
		D = f
		goto c
	}
	if d == 0 {
		o = e
		p = c
		q = h
		r = f
		goto b
	}
	if d&3 != 0 {
		o = e
		p = c
		q = h
		r = f
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z&2048 != 0 {
		o = z
		p = c
		q = h
		r = f
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	A = z
	i = aD
	j = h
	k = aC
	T = base.B2i32(z&16415 != 16389)
	goto l
D:
	h = 0
	S = 1
	goto G
E:
	R = 6
	goto F
m:
	aF = m.G1
	V = 0
	if base.B2i32(aF == V)|base.B2i32(g == V) != 0 {
		goto H
	}
I:
	aH = m.G1
	if aH != 0 {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	W = aI
K:
	F = W
	goto n
H:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		s = A
		t = i
		u = j
		v = k
		w = 0
		goto a
	}
	goto I
J:
	W = A
	goto K
o:
	G = F & 1073741824
	if G != 0 {
		Z = G
		aa = i
		ab = j
		ac = k
		goto z
	}
	H = G
	goto p
q:
	m.StepsLeft = b - 1
	Fn5170(m, d, i, k, j)
	a = m.M
	b = m.StepsLeft
	X = 1
	aL = m.G1
	if aL == X {
		s = H
		t = i
		u = j
		v = k
		w = X
		goto a
	}
	goto r
s:
	m.StepsLeft = b
	return 2
t:
	Y = 2
	m.StepsLeft = b - 1
	Fn6954(m, n, Y, 3)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		s = n
		t = B
		u = C
		v = D
		w = Y
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		s = o
		t = p
		u = q
		v = r
		w = 3
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ad = 0
	aU = m.G1
	if aU == 2 {
		goto L
	}
	J = d
	K = ad
	L = 839950
M:
	a2 = m.G1
	if a2 == 2 {
		goto N
	}
	N = ad
O:
	a9 = m.G1
	ae = 0
	if base.B2i32(a9 == ae)|base.B2i32(N == ae) != 0 {
		goto P
	}
	O = K
Q:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(N == 1) != 0 {
		goto R
	}
S:
	be = m.G1
	if be == 0 {
		goto T
	}
U:
	bo = m.G1
	if bo == 1 {
		s = Z
		t = aa
		u = ab
		v = ac
		w = 4
		goto a
	}
	goto B
L:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = aZ
	K = a1
	L = a0
	goto M
d:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ah
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(P))) = J
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ag
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	goto U
N:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	N = a8
	goto O
P:
	m.StepsLeft = b - 1
	ba = Fn5892(m, 16871043)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		ag = K
		ah = 0
		goto d
	}
	O = ba
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2473(m, O, J, L)
	a = m.M
	b = m.StepsLeft
	af = 1
	bd = m.G1
	if bd == af {
		ag = O
		ah = af
		goto d
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a9 = Fn4254(m, p)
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
	br = *(*int32)(unsafe.Add(a, _consts[10]))
	F = br
	goto Q
R:
	m.StepsLeft = b - 1
	bt = Fn1414(m, F, u)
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
	bY = Fn2815(m, au, 20506, 16)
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
	r = 3176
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
	cy = Fn4766(m, r, N, az, -1)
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
	aA = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aA
	T = s + 8
	U = aA
	goto aq
ar:
	m.StepsLeft = b - 1
	cC = Fn7136(m, 4055, T, S, U)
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
	cR = *(*int32)(unsafe.Add(a, _consts[73]))
	B = cR
	goto C
D:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16864985, 0)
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
	Fn6954(m, C, X, X)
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
func Fn5212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ar = Fn5213(m, n)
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
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	f = 2
	o = au
	goto p
q:
	m.StepsLeft = b - 1
	aw = Fn4428(m, k, o)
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
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	p = aA
	goto v
w:
	m.StepsLeft = b - 1
	aC = Fn4428(m, l, p)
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
	aH = Fn4276(m, k, l, i, q)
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
func Fn5213(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, R, S, T, U, V, o, W, X, Y, Z, d, F, j, G, aa int32
	var ab, ac, ad, ae, af, ag, e, ah, ai, A, aj, p, k, ak, H, al int32
	var am, q, an, I, ao, ap, J, aq, K, c, ar, r, as, at, au, av int32
	var aw, ax, s, ay, az, aA, aB, t, B, C, D, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, L, N, aK, aL, O, aM, aN, aO, aP, aQ, aR, aS, u int32
	var aT, aU, aV, P, aW, v, aX, aY, w, aZ, a0, a1, l, a2, x, a3 int32
	var a4, y, a5, a6, a7, Q, a8, a9, E, ba, bb, bc, f, g, h, i int32
	var bd, be, bf, bg, bh, bi, z, bj, bk, bl int32
	n = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	d = l0
	F = n
	j = n
	G = n
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	e = n
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	p = F
	k = G
h:
	ak = m.G1
	H = 0
	if base.B2i32(ak == H)|base.B2i32(e == H) != 0 {
		goto i
	}
	q = p
j:
	an = m.G1
	if q != 0 {
		goto k
	}
	I = 1
l:
	if I != 0 {
		goto m
	}
	c = d
n:
	ar = m.G1
	if ar != 0 {
		goto o
	}
	r = k + 12
p:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 2) != 0 {
		goto q
	}
	v = r
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	w = j
t:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(e == 3) != 0 {
		goto u
	}
	l = v
v:
	a2 = m.G1
	if a2 != 0 {
		goto w
	}
	x = base.B2i32(l < 0)
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	y = c
z:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 4) != 0 {
		goto A
	}
B:
	a7 = m.G1
	if a7 == 0 {
		goto C
	}
	Q = y
D:
	a8 = m.G1
	if a8 == 0 {
		goto E
	}
	E = Q
F:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 5) != 0 {
		goto G
	}
H:
	bc = m.G1
	if bc == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	X = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = W
	F = Z
	j = X
	G = Y
	goto d
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = i
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	m.StepsLeft = b
	return 0
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	e = ag
	goto f
g:
	ai = m.G0
	A = ai - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 1
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	p = aj
	k = A
	goto h
i:
	m.StepsLeft = b - 1
	al = Fn4428(m, d, p)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		f = d
		g = p
		h = j
		i = 0
		goto a
	}
	q = al
	goto j
k:
	I = an
	goto l
m:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
	K = d
K:
	c = K
	goto n
J:
	m.StepsLeft = b - 1
	ap = Fn4451(m, d)
	a = m.M
	b = m.StepsLeft
	J = 1
	aq = m.G1
	if aq == J {
		f = d
		g = q
		h = j
		i = J
		goto a
	}
	K = ap
	goto K
o:
	r = q
	goto p
q:
	at = m.G1
	if at == 2 {
		goto L
	}
	t = c
	B = 135
	C = 1
	D = r
M:
	aC = m.G1
	aD = m.G1
	if aD == 2 {
		goto N
	}
	L = 0
O:
	if base.B2i32(aC == 0)|base.B2i32(L == 0) != 0 {
		goto P
	}
	O = t
Q:
	aM = m.G1
	if aM == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = m.G1
	if aW == 1 {
		f = c
		g = r
		h = j
		i = 2
		goto a
	}
	v = P
	goto r
L:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	az = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = ay
	B = az
	C = aA
	D = aB
	goto M
S:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = D
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	P = 0
	goto b
N:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	L = aJ
	goto O
P:
	N = 1
	m.StepsLeft = b - 1
	aK = Fn7002(m, t, B, C, D, N)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == N {
		goto S
	}
	O = aK
	goto Q
R:
	P = O
	goto b
s:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	w = aY
	goto t
u:
	m.StepsLeft = b - 1
	a0 = Fn1615(m, v, c, w)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		f = c
		g = v
		h = w
		i = 3
		goto a
	}
	l = a0
	goto v
w:
	x = w
	goto x
y:
	if x != 0 {
		a4 = *(*int32)(unsafe.Add(a, _consts[12]))
		y = a4
		goto z
	}
	if l == 0 {
		Q = c
		goto D
	}
	m.G0 = k + 16
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn2345(m, y, 16850392, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = y
		g = l
		h = x
		i = 4
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a9 = *(*int32)(unsafe.Add(a, _consts[12]))
	E = a9
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, E, 16922111, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		f = E
		g = l
		h = x
		i = 5
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aP, aQ, aR, aS, aT, c, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var e, h, i, z, N, O, A, P, B, a3, a4, a5, a6, a7, a8, a9 int32
	var j, ba, af, ag, bb, bc, bd, be, bf, ah, bg, bh, C, ai, bi, bj int32
	var bk, bl, bm, bn, bo, aj, bp, bq, Q, br, ak, bs, bt, al, bu, bv int32
	var bw, bx, by, bz, bA, am, bB, bC, bD, an, bE, f, bF, D, bG, ao int32
	var k, ap, l, aq, bH, ar, o, n, as, bI, bJ, R, bK, bL, bM, bN int32
	var bO, S, bP, bQ, bR, p, at, au, bS, bT, bU, bV, bW, bX, bY, av int32
	var bZ, aw, b0, E, F, b1, ax, T, b2, b3, g, b4, U, ay, b5, az int32
	var aA, b6, b7, b8, b9, ca, cb, V, cc, cd, ce, aB, aC, cf, aD, G int32
	var cg, ch, ci, aE, H, aF, aG, aH, aI, W, X, Y, Z, cj, I, ck int32
	var aa, cl, cm, cn, co, cp, J, cq, cr, cs, ct, K, ab, aJ, aK, cu int32
	var cv, cw, cx, cy, cz, cA, aL, cB, cC, cD, ac, ad, cE, aM, cF, cG int32
	var aN, cH, cI, cJ, cK, cL, cM, cN, L, cO, cP, cQ, aO, cR, ae, cS int32
	var cT, cU, cV, q, r, s, t, u, v, w, x, cW, cX, cY, cZ, c0 int32
	var c1, d, c2, c3, c4 int32
	_ = cT
	y = 0
	aP = m.G1
	if aP == 2 {
		goto e
	}
	e = l0
	h = l1
	i = l2
	z = l3
	N = l4
	O = l5
	A = y
	P = y
	B = y
f:
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	j = y
h:
	ba = m.G1
	af = 0
	if base.B2i32(ba == af)|base.B2i32(j == af) != 0 {
		goto i
	}
	f = P
j:
	bF = m.G1
	if bF != 0 {
		goto k
	}
	D = base.B2i32(i <= 0)
l:
	bG = m.G1
	if bG == 0 {
		goto m
	}
	ao = A
n:
	k = z
	ap = D
	l = ao
	aq = B
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = m.G1
	if bH == 0 {
		goto p
	}
	o = ap
	n = aq
q:
	as = 1
	bI = m.G1
	if bI|n == 0 {
		G = o<<(uint(as)%32) | as
		goto r
	}
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	aD = o
t:
	G = aD
r:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	aG = k
	aH = G
	aI = l
x:
	W = aG
	X = aH
	Y = aI
	Z = n
y:
	cj = m.G1
	if cj != 0 {
		goto z
	}
	I = h - e
A:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
	ae = e
C:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
E:
	cV = m.G1
	if cV == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 36
	aT = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aU
	h = a2
	i = aV
	z = aW
	N = aX
	O = aY
	A = aZ
	P = a0
	B = a1
	goto f
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = x
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 36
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
	j = a9
	goto h
i:
	ag = 0
	bb = m.G1
	if bb == 2 {
		goto G
	}
	C = i
	ai = ag
H:
	bi = m.G1
	if bi == 2 {
		goto I
	}
	aj = ag
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	Q = ai
L:
	br = m.G1
	ak = 0
	if base.B2i32(br == ak)|base.B2i32(aj == ak) != 0 {
		goto M
	}
	al = C
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bE = m.G1
	if bE == 1 {
		q = e
		r = h
		s = z
		t = N
		u = A
		v = P
		w = B
		x = 0
		goto a
	}
	f = an
	goto j
G:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 8
	bf = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(ah)))
	bh = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	C = bg
	ai = bh
	goto H
P:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(am))) = C
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = Q
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	an = 0
	goto b
I:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	aj = bo
	goto J
K:
	bq = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = bq
	goto L
M:
	m.StepsLeft = b - 1
	bs = Fn1414(m, Q, C)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto P
	}
	al = bs
	goto N
O:
	an = al
	goto b
k:
	D = N
	goto l
m:
	if D != 0 {
		W = z
		X = D
		Y = A
		Z = B
		goto y
	}
	ao = 0
	goto n
p:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	o = ar
	n = base.B2i32(ar+1073741824 < 0)
	goto q
s:
	R = 0
	bK = m.G1
	if bK == 2 {
		goto Q
	}
	p = o
	at = R
	au = R
R:
	bS = m.G1
	if bS == 2 {
		goto S
	}
	av = R
T:
	bZ = m.G1
	if bZ == 0 {
		goto U
	}
	E = at
	F = au
V:
	b1 = m.G1
	ax = 0
	if base.B2i32(b1 == ax)|base.B2i32(av == ax) != 0 {
		goto W
	}
	g = E
X:
	b4 = m.G1
	if b4 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aC = 1
	cf = m.G1
	if cf == aC {
		q = e
		r = h
		s = k
		t = o
		u = l
		v = f
		w = n
		x = aC
		goto a
	}
	aD = aB
	goto t
Q:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 12
	bO = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	p = bP
	at = bQ
	au = bR
	goto R
Z:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(V))) = p
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = F
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aB = 0
	goto c
S:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	av = bY
	goto T
U:
	aw = p >> 31
	b0 = *(*int32)(unsafe.Add(a, _consts[18]))
	E = b0
	F = aw ^ p - aw
	goto V
W:
	T = 1
	m.StepsLeft = b - 1
	b2 = Fn1604(m, E, T, T)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == T {
		goto Z
	}
	g = b2
	goto X
Y:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if U&16384 != 0 {
		goto aa
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = F
	az = U
	aA = 1
ab:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aA
	if p < 0 {
		goto ac
	}
ad:
	aB = g
	goto c
aa:
	ay = U&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	az = ay
	aA = F
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(g))) = az & -8193
	goto ad
u:
	m.StepsLeft = b - 1
	Fn1426(m, f, l, G)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		q = e
		r = h
		s = k
		t = G
		u = l
		v = f
		w = n
		x = 2
		goto a
	}
	goto v
w:
	aE = k + 4
	H = l + 1
	aF = base.B2i32(H != i)
	if H != i {
		k = aE
		ap = aF
		l = H
		aq = n
		goto o
	}
	aG = aE
	aH = aF
	aI = H
	goto x
z:
	I = h
	goto A
B:
	aa = 0
	cl = m.G1
	if cl == 2 {
		goto ae
	}
	K = e
	ab = I
	aJ = aa
	aK = aa
af:
	cu = m.G1
	if cu == 2 {
		goto ag
	}
	aL = aa
ah:
	cB = m.G1
	if cB == 0 {
		goto ai
	}
	ac = aJ
	ad = aK
aj:
	cE = m.G1
	aM = 0
	if base.B2i32(cE == aM)|base.B2i32(aL == aM) != 0 {
		goto ak
	}
	aN = K
al:
	cH = m.G1
	if cH == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cR = m.G1
	if cR == 1 {
		q = e
		r = I
		s = W
		t = X
		u = Y
		v = f
		w = Z
		x = 3
		goto a
	}
	ae = aO
	goto C
ae:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	cr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cq
	ab = cr
	aJ = ct
	aK = cs
	goto af
an:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ac
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	aO = 0
	goto d
ag:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aL = cA
	goto ah
ai:
	cC = *(*int32)(unsafe.Add(a, _consts[53]))
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = cD
	ad = cC
	goto aj
ak:
	m.StepsLeft = b - 1
	cF = Fn5881(m, ac, K, ab, ad)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto an
	}
	aN = cF
	goto al
am:
	aO = aN
	goto d
D:
	m.StepsLeft = b - 1
	cT = Fn3127(m, O, ae, f)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		q = ae
		r = I
		s = W
		t = X
		u = Y
		v = f
		w = Z
		x = 4
		goto a
	}
	goto E
F:
	m.StepsLeft = b
	return 0
}
func Fn5694(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aa, ab, ac, ad, ae, g, af, ag, ah, ai, aj, c, h, G, i int32
	var H, ak, al, am, an, ao, ap, aq, k, ar, as, I, d, e, at, au int32
	var J, K, x, l, n, av, o, y, z, aw, L, ax, ay, N, az, O int32
	var aA, P, p, Q, R, S, q, r, A, aB, s, aC, T, aD, aE, aF int32
	var U, t, V, aG, W, X, Y, Z, B, u, v, w, aH, aI, aJ, C int32
	var D, E, F, aK, aL, aM, aN, aO, aP, j, aQ, aR, aS int32
	f = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	c = l0
	h = f
	G = f
	i = f
	H = f
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	k = f
f:
	ar = m.G1
	if ar == 0 {
		goto g
	}
	d = G
	e = H
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	x = h
	l = d
	n = i
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	z = x
l:
	aw = m.G1
	L = 0
	if base.B2i32(aw == L)|base.B2i32(k == L) != 0 {
		goto m
	}
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	N = z
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	q = N
	r = l
	A = n
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	s = r
t:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	U = q
x:
	t = U
	V = s
y:
	aG = m.G1
	if aG == 0 {
		goto z
	}
	u = t
	v = V
	w = A
a:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = af
	h = ag
	G = ah
	i = aj
	H = ai
	goto d
b:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = F
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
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
	k = aq
	goto f
g:
	as = m.G0
	I = as - 16
	m.G0 = I
	d = base.B2i32(c == 0)
	e = I
	goto h
i:
	if d != 0 {
		u = h
		v = d
		w = i
		goto a
	}
	if c&3 != 0 {
		u = h
		v = d
		w = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&31 != 12 {
		u = h
		v = d
		w = i
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = J & -2
	x = K
	l = K
	n = J
	goto j
k:
	o = x
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 18004156 {
		N = o
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if y != 0 {
		o = y
		goto D
	}
	z = y
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, l, 18004156)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		C = z
		D = l
		E = n
		F = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	O = c + 20
	if n&1 != 0 {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aA
F:
	p = *(*int32)(unsafe.Add(a, uint32(P+12)))
	Q = p + 3393
	R = int32(uint32(Q*-862048943)>>15) | Q*1520566272 ^ p
	S = int32(uint32(R*461845907)>>21) | R*967612416
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	q = S
	r = base.B2i32(p == 0)
	A = p
	goto r
E:
	P = O
	goto F
s:
	if r != 0 {
		t = q
		V = r
		goto y
	}
	s = e + 12
	goto t
u:
	m.StepsLeft = b - 1
	Fn5658(m, c, 3430, s)
	a = m.M
	b = m.StepsLeft
	T = 1
	aD = m.G1
	if aD == T {
		C = q
		D = s
		E = A
		F = T
		goto b
	}
	goto v
w:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = aF
	goto x
z:
	W = 16
	X = (int32(uint32(t)>>(uint(W)%32)) ^ t) * -2048144789
	Y = (int32(uint32(X)>>13) ^ X) * -1028477387
	Z = int32(uint32(Y)>>(uint(W)%32)) ^ Y
	m.G0 = e + 16
	B = 1
	m.StepsLeft = b
	return (Z&1073741823|int32(uint32(Z)>>(uint(B)%32))&1073741824)<<(uint(B)%32) | B
A:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16793575)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		C = u
		D = v
		E = w
		F = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ai, aj, ak, al, am, g, an, ao, ap, aq, ar, z, A, B, L int32
	var l, as, at, au, av, aw, ax, ay, e, az, aA, n, o, c, aB, N int32
	var C, aC, aD, aE, aF, aG, O, aH, aI, p, P, aJ, aK, aL, aM, aN int32
	var aO, aP, Q, aQ, R, d, S, aR, aS, aT, T, aU, aV, D, aW, U int32
	var aX, aY, aZ, a0, a1, a2, a3, V, a4, a5, a6, W, a7, X, a8, a9 int32
	var q, ba, Y, bb, bc, bd, be, bf, Z, bg, bh, r, aa, bi, E, bj int32
	var bk, bl, bm, bn, bo, bp, bq, ab, br, bs, F, bt, ac, bu, bv, G int32
	var bw, bx, by, bz, bA, bB, ad, bC, bD, bE, ae, af, bF, f, bG, bH int32
	var s, bI, bJ, H, bK, t, I, bL, bM, bN, u, ag, bO, bP, ah, bQ int32
	var v, w, bR, bS, bT, bU, x, J, bV, bW, bX, K, bY, bZ, b0, h int32
	var i, j, b1, b2, b3, b4, b5, b6, k, b7, b8, b9 int32
	y = 0
	ai = m.G1
	if ai == 2 {
		goto g
	}
	z = l0
	A = l1
	B = l2
	L = y
	l = y
h:
	as = m.G1
	if as == 2 {
		goto i
	}
	e = y
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	o = z
	c = L
l:
	aB = m.G1
	N = 0
	if base.B2i32(aB == N)|base.B2i32(e == N) != 0 {
		goto m
	}
	X = o
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	q = X
p:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	f = q
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	s = l
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	t = f
	I = s
v:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	v = t
	w = I
z:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	bT = m.G1
	if bT == 0 {
		goto C
	}
	x = v
	J = w
b:
	bV = m.G1
	if bV == 0 {
		goto D
	}
	K = x
E:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	b0 = m.G1
	if b0 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = an
	A = ar
	B = ao
	L = ap
	l = aq
	goto h
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = j
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 20
	m.StepsLeft = b
	return 0
i:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	e = ay
	goto j
k:
	aA = m.G0
	n = aA - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	o = n + 12
	c = n
	goto l
m:
	C = 0
	aC = m.G1
	if aC == 2 {
		goto I
	}
	p = o
	P = C
J:
	aJ = m.G1
	if aJ == 2 {
		goto K
	}
	Q = C
L:
	aQ = m.G1
	if aQ == 0 {
		goto M
	}
	d = P
	S = C
N:
	aR = m.G1
	if aR == 0 {
		goto O
	}
P:
	aT = m.G1
	T = 0
	if base.B2i32(aT == T)|base.B2i32(Q == T) != 0 {
		goto Q
	}
	D = d
R:
	aW = m.G1
	if aW == 0 {
		goto S
	}
T:
	U = D
U:
	aX = m.G1
	if aX == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = m.G1
	if a7 == 1 {
		h = o
		i = l
		j = 0
		goto a
	}
	X = W
	goto n
I:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 8
	aG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	aI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	p = aH
	P = aI
	goto J
W:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(V))) = p
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = d
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
	W = 0
	goto c
K:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Q = aP
	goto L
M:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	d = R
	S = base.B2i32(R == 0)
	goto N
O:
	if S != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&31 == 5 {
		U = d
		goto U
	}
d:
	goto P
Q:
	m.StepsLeft = b - 1
	aU = Fn4447(m, d, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto W
	}
	D = aU
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	goto T
V:
	W = U
	goto c
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = a9
	goto p
q:
	Y = 0
	bb = m.G1
	if bb == 2 {
		goto X
	}
	r = q
	aa = Y
Y:
	bi = m.G1
	if bi != 0 {
		goto Z
	}
	E = 0
aa:
	bj = m.G1
	bk = m.G1
	if bk == 2 {
		goto ab
	}
	ab = Y
ac:
	if base.B2i32(bj == 0)|base.B2i32(ab == 0) != 0 {
		goto ad
	}
	F = r
ae:
	bt = m.G1
	if bt == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = 1
	bF = m.G1
	if bF == af {
		h = q
		i = l
		j = af
		goto a
	}
	f = ae
	goto r
ag:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = r
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = E
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	ae = 0
	goto e
X:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 8
	bf = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(Z)))
	bh = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	r = bg
	aa = bh
	goto Y
Z:
	E = aa
	goto aa
ab:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ab = bq
	goto ac
ad:
	m.StepsLeft = b - 1
	br = Fn1919(m, r)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto ag
	}
	F = br
	goto ae
af:
	if F < 0 {
		G = E
		goto f
	}
	ac = F & 16777215
	bu = *(*int32)(unsafe.Add(a, _consts[50]))
	if bu <= ac {
		G = 0
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ac<<4)+uint32(_consts[51])))
	G = bv
f:
	ae = G
	goto e
s:
	bH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	s = base.B2i32(bH != 1)
	goto t
u:
	if s != 0 {
		x = f
		J = s
		goto b
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+71))))
	H = bJ & 1
	if H != 0 {
		x = f
		J = H
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = bK
	I = H
	goto v
w:
	m.StepsLeft = b - 1
	Fn5918(m, t)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		h = t
		i = I
		j = 2
		goto a
	}
	goto x
y:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = u + 16
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if bO&32 != 0 {
		goto ah
	}
	ah = ag
ai:
	bQ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	v = u
	w = ah + bQ
	goto z
ah:
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bP
	goto ai
A:
	m.StepsLeft = b - 1
	Fn5799(m, v, w, A, B)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		h = v
		i = w
		j = 3
		goto a
	}
	goto B
C:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	m.StepsLeft = b
	return bU
D:
	bW = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	bX = *(*int32)(unsafe.Add(a, _consts[22]))
	K = bX
	goto E
F:
	m.StepsLeft = b - 1
	Fn2345(m, K, 16808549, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		h = K
		i = J
		j = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5956(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, ae, af, ag, ah, ai, e, aj, ak, al, am, b, H, I, f, an int32
	var ao, ap, aq, ar, as, at, g, au, av, J, K, t, h, aw, L, u int32
	var ax, N, ay, az, i, aA, j, aB, O, k, l, aC, P, Q, n, o int32
	var aD, R, aE, aF, S, aG, T, p, aH, U, V, W, aI, aJ, v, aK int32
	var aL, aM, X, q, r, w, aN, aO, aP, x, aQ, aR, Y, Z, y, aa int32
	var aS, z, A, aT, aU, ab, ac, aV, aW, B, aX, ad, C, aY, D, E int32
	var F, G, aZ, a0, a1, a2, a3, a4, s, a5, a6, a7 int32
	d = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	b = l0
	H = d
	I = d
	f = d
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	g = d
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	t = H
	h = I
j:
	aw = m.G1
	if h != 0 {
		goto k
	}
	L = 1
l:
	u = 0
	ax = m.G1
	if base.B2i32(ax == u)|base.B2i32(g == u) != 0 {
		goto m
	}
	N = u
n:
	if N != 0 {
		goto o
	}
	i = t
p:
	aA = m.G1
	if aA != 0 {
		goto q
	}
	j = 1
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	k = i
	l = j
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	n = k
	o = l
v:
	aD = m.G1
	if n != 0 {
		goto w
	}
	R = 1
x:
	if R != 0 {
		goto y
	}
	p = o
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
	q = n
	r = p
	w = f
B:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	x = q
D:
	aQ = m.G1
	if aQ == 0 {
		goto E
	}
	Z = r
F:
	y = x
	aa = Z
G:
	aS = m.G1
	if aS == 0 {
		goto H
	}
	z = y
	A = aa
I:
	aT = m.G1
	if aT == 0 {
		goto J
	}
	ad = A
K:
	C = ad
b:
	aY = m.G1
	if aY == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aj
	H = am
	I = ak
	f = al
	goto f
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = G
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = F
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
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
	g = at
	goto h
i:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	J = 127
	K = int32(uint32(av)>>22) & J
	t = K
	h = base.B2i32(K != J)
	goto j
k:
	L = aw
	goto l
m:
	N = L
	goto n
o:
	m.StepsLeft = c - 1
	ay = Fn1919(m, b)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		D = t
		E = h
		F = f
		G = 0
		goto a
	}
	i = ay
	goto p
q:
	j = h
	goto r
s:
	switch i {
	case 0, 2:
		C = j
		goto b
	case 1:
	default:
		z = i
		A = j
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	k = O & 3145728
	l = O
	goto t
u:
	if k != 0 {
		y = k
		aa = l
		goto G
	}
	P = 127
	Q = int32(uint32(l)>>22) & P
	n = base.B2i32(Q != P)
	o = Q
	goto v
w:
	R = aD
	goto x
y:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 1) != 0 {
		goto M
	}
	T = o
N:
	p = T
	goto z
M:
	m.StepsLeft = c - 1
	aF = Fn1919(m, b)
	a = m.M
	c = m.StepsLeft
	S = 1
	aG = m.G1
	if aG == S {
		D = n
		E = o
		F = f
		G = S
		goto a
	}
	T = aF
	goto N
A:
	U = b + 16
	V = 0
	if p < V {
		v = V
		goto c
	}
	W = p & 16777215
	aI = *(*int32)(unsafe.Add(a, _consts[50]))
	if aI <= W {
		v = 0
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(W<<4)+uint32(_consts[51])))
	v = aJ
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aL&32 != 0 {
		goto O
	}
	X = U
P:
	q = X
	r = v
	w = aK
	goto B
O:
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	X = aM
	goto P
C:
	m.StepsLeft = c - 1
	aO = Fn5894(m, q, w, r)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		D = q
		E = r
		F = w
		G = 2
		goto a
	}
	x = aO
	goto D
E:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = aR&-3145729 | x
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Z = Y
	goto F
H:
	m.StepsLeft = c
	return base.B2i32(y == 1048576)
J:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if aU&3145728 == 1048576 {
		C = A
		goto b
	}
	ab = 0
	if z < ab {
		B = ab
		goto d
	}
	ac = z & 16777215
	aV = *(*int32)(unsafe.Add(a, _consts[50]))
	if aV <= ac {
		B = 0
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ac<<4)+uint32(_consts[51])))
	B = aW
d:
	aX = *(*int32)(unsafe.Add(a, uint32(B+8)))
	ad = base.B2i32(aX == 1)
	goto K
L:
	m.StepsLeft = c
	return C
}
func Fn6037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(aa&16777215<<4)+uint32(_consts[74])))
	if base.B2i32(ab == 0) == 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = c - 1
	ad = Fn1918(m, e)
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
	C = 16976656
	if d == 0 {
		k = C
		goto c
	}
	t = C
	goto p
q:
	m.StepsLeft = c - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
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
	ap = Fn5883(m, l)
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
	at = Fn5867(m, 18654384, v, w)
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
func Fn6310(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, Z, aa, ab, ac, ad, l, ae, af, ag, ah, d, D, E, F, ai int32
	var aj, ak, al, am, an, ao, h, ap, aq, G, H, w, b, i, ar, n int32
	var as, I, at, x, J, au, y, z, av, K, L, aw, ax, ay, az, aA int32
	var aB, aC, e, aD, aE, aF, aG, aH, aI, aJ, N, aK, O, aL, aM, aN int32
	var P, aO, aP, Q, R, aQ, aR, aS, aT, aU, aV, S, aW, aX, aY, aZ int32
	var a0, T, a1, f, a2, U, o, g, a3, a4, V, a5, A, a6, a7, a8 int32
	var W, p, j, q, a9, X, Y, B, ba, bb, C, bc, bd, be, r, s int32
	var t, u, bf, bg, bh, bi, bj, bk, v, bl, bm, bn int32
	k = 0
	Z = m.G1
	if Z == 2 {
		goto f
	}
	d = l0
	D = k
	E = k
	F = k
g:
	ai = m.G1
	if ai == 2 {
		goto h
	}
	h = k
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	w = D
	b = E
	i = F
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
	n = w
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	z = n
o:
	av = m.G1
	K = 0
	if base.B2i32(av == K)|base.B2i32(h == K) != 0 {
		goto p
	}
	f = z
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	U = b
s:
	o = f
	g = U
t:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	A = d
v:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	W = o
x:
	p = A
	j = W
	q = g
b:
	a9 = m.G1
	if a9 == 0 {
		goto y
	}
	X = p
	Y = j
	B = q
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
	C = X
B:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	be = m.G1
	if be == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	af = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = ae
	D = ah
	E = af
	F = ag
	goto g
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = u
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	m.StepsLeft = c
	return 0
h:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	h = ao
	goto i
j:
	aq = m.G0
	G = aq - 16
	m.G0 = G
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	w = base.B2i32(H&255 != 14)
	b = H
	i = G
	goto k
l:
	if w != 0 {
		n = base.B2i32(b == 0)
		goto m
	}
	p = d
	j = int32(uint32(b) >> 8)
	q = b
	goto b
n:
	if n != 0 {
		y = n
		goto c
	}
	I = b & 3
	if I != 0 {
		y = I
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	x = at&31 - 5
	switch x {
	case 0:
		o = x
		g = b
		goto t
	default:
		y = x
	case 15:
		goto F
	}
c:
	z = y
	goto o
F:
	J = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if J&-15 != 0 {
		p = d
		j = J
		q = b
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	p = d
	j = 0
	q = b
	goto b
p:
	L = 0
	aw = m.G1
	if aw == 2 {
		goto G
	}
	e = b
H:
	aD = m.G1
	if aD == 2 {
		goto I
	}
	N = L
J:
	aK = m.G1
	if aK != 0 {
		goto K
	}
	O = base.B2i32(e == 0)
L:
	aL = m.G1
	if aL == 0 {
		goto M
	}
N:
	aN = m.G1
	P = 0
	if base.B2i32(aN == P)|base.B2i32(N == P) != 0 {
		goto O
	}
	Q = e
P:
	R = Q
Q:
	aQ = m.G1
	if aQ == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a1 = m.G1
	if a1 == 1 {
		r = d
		s = z
		t = b
		u = 0
		goto a
	}
	f = T
	goto q
G:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	e = aC
	goto H
S:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + S
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = e
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + S
	T = 0
	goto d
I:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	N = aJ
	goto J
K:
	O = L
	goto L
M:
	if O != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if aM&31 == 5 {
		R = e
		goto Q
	}
e:
	goto N
O:
	m.StepsLeft = c - 1
	aO = Fn4449(m, e, 5, 16845851, 3377)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto S
	}
	Q = aO
	goto P
R:
	T = R
	goto d
r:
	if f == 2 {
		X = d
		Y = f
		B = b
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	U = f
	goto s
u:
	m.StepsLeft = c - 1
	a4 = Fn6284(m, g, 0)
	a = m.M
	c = m.StepsLeft
	V = 1
	a5 = m.G1
	if a5 == V {
		r = d
		s = o
		t = g
		u = V
		goto a
	}
	A = a4
	goto v
w:
	m.StepsLeft = c - 1
	a7 = Fn6311(m, g)
	a = m.M
	c = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		r = A
		s = o
		t = g
		u = 2
		goto a
	}
	W = a7
	goto x
y:
	m.G0 = i + 16
	m.StepsLeft = c
	return j
A:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	bb = *(*int32)(unsafe.Add(a, _consts[21]))
	C = bb
	goto B
C:
	m.StepsLeft = c - 1
	Fn2345(m, C, 16845794, i)
	a = m.M
	c = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		r = C
		s = Y
		t = B
		u = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6351(m *base.Module, l0 int32) int32 {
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
	aw = Fn6337(m, l)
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
	Fn2819(m, f, C)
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
func Fn6422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, K, L, N, O, P, i, Q, R, S, T, U, e, c, B, j int32
	var k, V, W, X, Y, Z, aa, ab, l, ac, ad, x, y, d, ae, af int32
	var C, D, E, f, g, ag, z, F, ah, G, ai, aj, ak, H, al, I int32
	var p, am, J, an, ao, q, ap, aq, ar, A, as, n, r, s, at, au int32
	var av, t, u, v, w, aw, ax, ay, az, aA, aB, o, aC, aD, aE int32
	var aF int64
	h = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	e = l0
	c = l1
	B = h
	j = h
	k = h
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	l = h
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	y = h
	d = B
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	E = y
	f = j
	g = k
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
l:
	ah = m.G1
	G = 0
	if base.B2i32(ah == G)|base.B2i32(l == G) != 0 {
		goto m
	}
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
p:
	ak = m.G1
	if ak == 0 {
		goto q
	}
	p = c
r:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	ao = m.G1
	if ao != 0 {
		goto u
	}
	q = d + 8
v:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	A = q
x:
	as = m.G1
	if as == 0 {
		goto y
	}
	n = A
	r = f
	s = g
b:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(l == 3) != 0 {
		goto z
	}
A:
	av = m.G1
	if av == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	U = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e = Q
	c = R
	B = S
	j = U
	k = T
	goto d
a:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = w
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = u
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
	m.StepsLeft = b
	return 0
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	l = ab
	goto f
g:
	ad = m.G0
	x = ad - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	y = base.B2i32(c == 0)
	d = x
	goto h
i:
	if y != 0 {
		n = c
		r = j
		s = k
		goto b
	}
	if c&3 != 0 {
		n = c
		r = j
		s = k
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 12 {
		n = c
		r = j
		s = k
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	f = D
	g = C
	goto j
k:
	z = E
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 18008384 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if F != 0 {
		z = F
		goto C
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, f, 18008384)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		t = c
		u = f
		v = g
		w = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = c + 20
	if g&1 != 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	I = al
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	aF = *(*int64)(unsafe.Add(a, uint32(e+32)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	p = d + 8
	goto r
D:
	I = H
	goto E
s:
	m.StepsLeft = b - 1
	Fn6423(m, p)
	a = m.M
	b = m.StepsLeft
	J = 1
	an = m.G1
	if an == J {
		t = p
		u = f
		v = g
		w = J
		goto a
	}
	goto t
u:
	q = p
	goto v
w:
	m.StepsLeft = b - 1
	aq = Fn2501(m, e, 3720, e, 3726, q)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		t = q
		u = f
		v = g
		w = 2
		goto a
	}
	A = aq
	goto x
y:
	m.G0 = d + 32
	m.StepsLeft = b
	return A
z:
	m.StepsLeft = b - 1
	Fn2372(m, n, 16811070)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		t = n
		u = r
		v = s
		w = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6434(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, Y, Z, aa, ab, ac, f, ad, ae, af, ag, ah, ai, d, J, K int32
	var L, i, j, aj, ak, al, am, an, ao, ap, p, aq, ar, N, O, c int32
	var g, q, as, at, P, Q, y, k, l, au, r, z, A, av, R, aw int32
	var ax, S, ay, T, az, B, U, V, n, s, t, aA, aB, aC, W, aD int32
	var X, C, aE, u, o, v, w, x, aF, aG, aH, D, E, F, G, H int32
	var I, aI, aJ, aK, aL, aM, aN, h, aO, aP, aQ int32
	var aR int64
	e = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	d = l0
	J = e
	K = e
	L = e
	i = e
	j = e
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	p = e
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	c = J
	g = K
	q = L
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	y = g
	k = i
	l = j
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	A = y
l:
	av = m.G1
	R = 0
	if base.B2i32(av == R)|base.B2i32(p == R) != 0 {
		goto m
	}
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	S = A
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	n = d
	s = c
	t = S
r:
	aA = m.G1
	if aA|t == 0 {
		C = n >> 1
		goto s
	}
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
	X = n
u:
	C = X
s:
	aE = m.G1
	if aE == 0 {
		goto v
	}
	u = C
	o = s
	v = t
	w = k
	x = l
a:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
x:
	aH = m.G1
	if aH == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 24
	ac = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = ad
	J = ai
	K = ae
	L = af
	i = ag
	j = ah
	goto d
b:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = H
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 24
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
	p = ap
	goto f
g:
	ar = m.G0
	N = ar - 16
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	c = O
	g = base.B2i32(O == 0)
	q = N
	goto h
i:
	if g != 0 {
		u = d
		o = c
		v = g
		w = i
		x = j
		goto a
	}
	if c&3 != 0 {
		u = d
		o = c
		v = g
		w = i
		x = j
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 12 {
		u = d
		o = c
		v = g
		w = i
		x = j
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	y = Q
	k = P
	l = Q
	goto j
k:
	r = y
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 18008384 {
		S = r
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if z != 0 {
		r = z
		goto z
	}
	A = z
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, l, 18008384)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		D = d
		E = c
		F = A
		G = k
		H = l
		I = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	T = c + 20
	if k&1 == 0 {
		goto A
	}
	B = T
B:
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = U
	aR = *(*int64)(unsafe.Add(a, uint32(U+32)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = aR
	V = *(*int32)(unsafe.Add(a, uint32(d+12)))
	n = V
	s = B
	t = base.B2i32(V&1 == 0)
	goto r
A:
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	B = az
	goto B
t:
	m.StepsLeft = b - 1
	aC = Fn4254(m, n)
	a = m.M
	b = m.StepsLeft
	W = 1
	aD = m.G1
	if aD == W {
		D = n
		E = s
		F = t
		G = k
		H = l
		I = W
		goto b
	}
	X = aC
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(s))) = C
	m.G0 = q + 16
	m.StepsLeft = b
	return 2
w:
	m.StepsLeft = b - 1
	Fn2372(m, o, 16811070)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		D = u
		E = o
		F = v
		G = w
		H = x
		I = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn5918(m, e)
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
	Fn2455(m, e)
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
		bL = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn2345(m, r, 16834645, aj)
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
	Fn6441(m)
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
	bS = *(*int32)(unsafe.Add(a, _consts[34]))
	B = bS
	goto af
ag:
	m.StepsLeft = c - 1
	Fn2345(m, B, 17892304, 0)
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
	an = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	k = d + 132
	b8 = *(*int32)(unsafe.Add(a, _consts[38]))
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
	H = 3729
	I = t
	J = 3730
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
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = at
	L = at
	N = K
	goto aq
ar:
	m.StepsLeft = c - 1
	cw = Fn2501(m, L, H, I, J, u)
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
func Fn6467(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO, f, ab, E int32
	var ac, ad, F, aP, aQ, aR, aS, aT, aU, aV, s, aW, aX, ae, af, t int32
	var u, j, aY, ag, aZ, ah, k, a0, a1, a2, a3, a4, v, a5, a6, a7 int32
	var a8, c, ai, l, n, a9, ba, bb, bc, bd, be, bf, w, bg, bh, G int32
	var H, g, bi, bj, aj, ak, al, o, p, bk, I, am, bl, an, bm, bn int32
	var bo, ao, bp, ap, J, K, bq, L, br, bs, N, bt, q, x, y, bu int32
	var bv, bw, O, P, Q, R, bx, by, bz, bA, bB, bC, z, bD, bE, bF int32
	var aq, bG, ar, bH, bI, as, d, A, r, bJ, at, S, bK, bL, au, B int32
	var bM, bN, av, bO, bP, bQ, aw, ax, ay, bR, az, bS, bT, bU, bV, T int32
	var U, V, W, bW, bX, bY, bZ, b0, b1, h, b2, b3, b4 int32
	var b5, X, aA, b6, Y, C, D, aB, aC, Z, aD, aa int64
	_ = bN
	i = 0
	aE = m.G1
	if aE == 2 {
		goto e
	}
	f = l0
	ab = i
	E = i
	ac = i
	ad = i
	F = i
	X = 0
f:
	aP = m.G1
	if aP == 2 {
		goto g
	}
	s = i
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	t = ab
	u = ac
	j = ad
j:
	aY = m.G1
	if t != 0 {
		goto k
	}
	ag = 1
l:
	if ag != 0 {
		goto m
	}
n:
	bV = m.G1
	if bV == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
e:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 32
	aI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b5 = *(*int64)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aJ
	ab = aO
	E = aK
	ac = aL
	ad = aM
	F = aN
	X = b5
	goto f
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = W
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = V
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 32
	m.StepsLeft = b
	return
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	s = aV
	goto h
i:
	aX = m.G0
	ae = aX - 16
	m.G0 = ae
	af = *(*int32)(unsafe.Add(a, uint32(f+144)))
	t = base.B2i32(af&-3 == 0)
	u = ae
	j = af
	goto j
k:
	ag = aY
	goto l
m:
	aZ = m.G1
	ah = 0
	if base.B2i32(aZ == ah)|base.B2i32(s == ah) != 0 {
		goto q
	}
	ar = t
r:
	bH = m.G1
	if bH == 0 {
		goto s
	}
	d = ar
	A = E
	r = F
	Y = X
t:
	bJ = m.G1
	if A != 0 {
		goto u
	}
	at = 1
v:
	if at != 0 {
		goto w
	}
	ay = A
	Z = Y
x:
	bR = m.G1
	if bR == 0 {
		goto y
	}
z:
	az = ay
	aD = Z
A:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(s == 2) != 0 {
		goto B
	}
C:
	bU = m.G1
	if bU == 0 {
		goto D
	}
E:
	goto n
q:
	k = 0
	a0 = m.G1
	if a0 == 2 {
		goto F
	}
	c = j
	ai = k
	l = k
	n = k
G:
	a9 = m.G1
	if a9 == 2 {
		goto H
	}
	w = k
I:
	bg = m.G1
	if bg == 0 {
		goto J
	}
	H = k
	g = ai
K:
	bi = m.G1
	if bi == 0 {
		goto L
	}
	al = H
	o = l
	p = n
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
O:
	bl = m.G1
	an = 0
	if base.B2i32(bl == an)|base.B2i32(w == an) != 0 {
		goto P
	}
Q:
	bn = m.G1
	if bn == 0 {
		goto R
	}
S:
	bo = m.G1
	if bo == 0 {
		goto T
	}
	K = c
U:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(w == 1) != 0 {
		goto V
	}
	N = K
W:
	bt = m.G1
	if bt == 0 {
		goto X
	}
	q = N
	x = o
	y = p
b:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(w == 2) != 0 {
		goto Y
	}
Z:
	bw = m.G1
	if bw == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bG = m.G1
	if bG == 1 {
		T = t
		U = E
		V = F
		aa = X
		W = 0
		goto a
	}
	ar = aq
	goto r
F:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 16
	a4 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c = a5
	ai = a6
	l = a8
	n = a7
	goto G
c:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = R
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(z))) = O
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = P
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
	aq = 0
	goto d
H:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	w = bf
	goto I
J:
	bh = m.G0
	G = bh - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = base.B2i32(c == 0)
	g = G
	goto K
L:
	if H != 0 {
		q = c
		x = l
		y = n
		goto b
	}
	if c&3 != 0 {
		q = c
		x = l
		y = n
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj&31 != 12 {
		q = c
		x = l
		y = n
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = aj & -2
	al = ak
	o = ak
	p = aj
	goto M
N:
	I = al
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 18007488 {
		goto S
	}
	am = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if am != 0 {
		I = am
		goto ab
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn2371(m, o, 18007488)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		O = c
		P = o
		Q = p
		R = 0
		goto c
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ao = c + 20
	if p&1 != 0 {
		goto ac
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bp
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ap
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	K = J
	goto U
ac:
	ap = ao
	goto ad
V:
	L = 1
	m.StepsLeft = b - 1
	br = Fn6372(m, g, L)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == L {
		O = K
		P = o
		Q = p
		R = L
		goto c
	}
	N = br
	goto W
X:
	m.G0 = g + 16
	aq = N
	goto d
Y:
	m.StepsLeft = b - 1
	Fn2372(m, q, 16782005)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		O = q
		P = x
		Q = y
		R = 2
		goto c
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bI = *(*int32)(unsafe.Add(a, _consts[38]))
	aA = *(*int64)(unsafe.Add(a, uint32(bI+192)))
	as = f + 152
	b6 = *(*int64)(unsafe.Add(a, uint32(as)))
	d = f + 132
	A = base.B2i32(aA != b6)
	r = as
	Y = aA
	goto t
u:
	at = bJ
	goto v
w:
	S = A
	C = Y
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = m.G1
	if bK == 0 {
		goto af
	}
	B = S
ag:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(s == 1) != 0 {
		goto ah
	}
ai:
	bP = m.G1
	if bP == 0 {
		goto aj
	}
	ax = B
	aC = C
ak:
	ay = ax
	Z = aC
	goto x
af:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if d == bL {
		az = S
		aD = C
		goto A
	}
	au = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = au
	B = au
	goto ag
ah:
	m.StepsLeft = b - 1
	bN = Fn6382(m, B, j, 2)
	a = m.M
	b = m.StepsLeft
	av = 1
	bO = m.G1
	if bO == av {
		T = d
		U = B
		V = r
		aa = C
		W = av
		goto a
	}
	goto ai
aj:
	bQ = *(*int32)(unsafe.Add(a, _consts[38]))
	D = *(*int64)(unsafe.Add(a, uint32(bQ+192)))
	aB = *(*int64)(unsafe.Add(a, uint32(r)))
	aw = base.B2i32(D == aB)
	if D == aB {
		S = aw
		C = D
		goto ae
	}
	ax = aw
	aC = D
	goto ak
y:
	*(*int64)(unsafe.Add(a, uint32(r))) = Z
	*(*int32)(unsafe.Add(a, uint32(f+136))) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto z
B:
	m.StepsLeft = b - 1
	Fn6380(m, j)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		T = d
		U = az
		V = r
		aa = aD
		W = 2
		goto a
	}
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(f+140))) = 8589934592
	goto E
o:
	m.G0 = u + 16
	goto p
}
func Fn6770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, g, Q, e, l, R, f, S, n, v, w, x, d, T, o int32
	var c, h, y, z, A, B, C, p, D, q, i, r, E, j, F, s int32
	var G, H, t, k, U, I, u int32
	var J, K, V, W, L, N int64
	_ = R
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if O == 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if Q != 0 {
		goto a
	}
	if 1 < g {
		goto a
	}
f:
	m.StepsLeft = b - 1
	e = Fn8209(m, 24)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 0
	J = 4294967296
	*(*int64)(unsafe.Add(a, uint32(e+12))) = J
	*(*int64)(unsafe.Add(a, uint32(e+4))) = J
	m.StepsLeft = b
	return e
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	R = base.B2i32(l < g)
	if l < g {
		goto h
	}
	f = l0
i:
	S = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l < g {
		goto j
	}
	n = l1
k:
	v = 16
	w = *(*int32)(unsafe.Add(a, uint32(n+v)))
	x = *(*int32)(unsafe.Add(a, uint32(f+v)))
	d = w + x
	T = *(*int32)(unsafe.Add(a, uint32(f+8)))
	o = S + base.B2i32(T < d)
	m.StepsLeft = b - 1
	c = Fn8209(m, int32(int64(int32(4)<<(uint(o)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(1) << (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c+4))) = o
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	h = c + 20
	y = d << 2
	if uint32(h+y) <= uint32(h) {
		goto b
	}
	z = y + c + 20
	A = c + 24
	if uint32(A) < uint32(z) {
		goto m
	}
	B = A
n:
	C = (B-c-21)&-4 + 4
	if C == 0 {
		goto b
	}
	base.MemoryFill(m, h, int32(0), C)
b:
	p = n + 20
	D = p + w<<2
	if uint32(p) < uint32(D) {
		goto o
	}
p:
	if d <= 0 {
		u = d
		goto c
	}
	t = d<<2 + c + 16
	k = d
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if U != 0 {
		u = k
		goto c
	}
	I = 1
	if I < k {
		t = t - 4
		k = k - I
		goto q
	}
	u = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = u
	m.StepsLeft = b
	return c
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if P < 2 {
		goto f
	}
	goto e
g:
	m.StepsLeft = b
	return 0
h:
	f = l1
	goto i
j:
	n = l0
	goto k
l:
	m.StepsLeft = b
	return 0
m:
	B = z
	goto n
o:
	q = f + 20
	i = h
	r = p
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E != 0 {
		goto s
	}
t:
	G = 4
	H = r + G
	if uint32(H) < uint32(D) {
		i = i + G
		r = H
		goto r
	}
	goto p
s:
	j = 0
	K = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = j + i
	V = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(j+q))))
	L = K + V + W*base.I64_extend_i32_u(E)
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(L)
	N = int64(uint64(L) >> 32)
	s = j + 4
	if uint32(q+s) < uint32(q+x<<2) {
		j = s
		K = N
		goto u
	}
	*(*uint32)(unsafe.Add(a, uint32(s+i))) = uint32(N)
	goto t
}
func Fn6772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, V, t, u, v, w, x, j, k, y, z, A, e, h, B, d int32
	var l, c, C, n, o, p, D, W, q, E, f, g, F, G, H, i int32
	var I, J, K, r, L, N, X, O int32
	var P, Q, Y, Z, R, S, T, aa, U int64
	s = 16
	V = *(*int32)(unsafe.Add(b, uint32(l0+s)))
	t = *(*int32)(unsafe.Add(b, uint32(l1+s)))
	u = V - t
	if u != 0 {
		h = u
		goto a
	}
	v = l0 + 20
	w = t << 2
	x = v + w
	j = l1 + w + 16
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = x - 4
	y = *(*int32)(unsafe.Add(b, uint32(k)))
	z = *(*int32)(unsafe.Add(b, uint32(j)))
	if y != z {
		goto c
	}
	if uint32(v) < uint32(k) {
		x = k
		j = j - 4
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn8209(m, 24)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(e+20))) = 0
	P = 4294967296
	*(*int64)(unsafe.Add(b, uint32(e+12))) = P
	*(*int64)(unsafe.Add(b, uint32(e+4))) = P
	m.StepsLeft = a
	return e
a:
	B = 0
	if h < B {
		goto e
	}
	d = l0
f:
	l = *(*int32)(unsafe.Add(b, uint32(d+4)))
	m.StepsLeft = a - 1
	c = Fn8209(m, int32(int64(int32(4)<<(uint(l)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto g
	}
	O = 0
h:
	m.StepsLeft = a
	return O
c:
	if uint32(y) < uint32(z) {
		goto i
	}
	A = 1
j:
	h = A
	goto a
i:
	A = -1
	goto j
d:
	m.StepsLeft = a
	return 0
e:
	d = l1
	goto f
g:
	C = 0
	*(*int32)(unsafe.Add(b, uint32(c+16))) = C
	*(*int32)(unsafe.Add(b, uint32(c+8))) = int32(1) << (uint(l) % 32)
	*(*int32)(unsafe.Add(b, uint32(c+4))) = l
	*(*int32)(unsafe.Add(b, uint32(c+12))) = int32(uint32(h) >> 31)
	if h < C {
		goto k
	}
	n = l1
l:
	o = 20
	p = n + o
	D = 16
	W = *(*int32)(unsafe.Add(b, uint32(n+D)))
	q = c + o
	E = *(*int32)(unsafe.Add(b, uint32(d+D)))
	f = B
	Q = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int64(*(*uint32)(unsafe.Add(b, uint32(f+d+20))))
	Z = int64(*(*uint32)(unsafe.Add(b, uint32(f+p))))
	R = Y - (Q + Z)
	*(*uint32)(unsafe.Add(b, uint32(f+q))) = uint32(R)
	S = int64(uint64(R)>>32) & 1
	g = f + 4
	if uint32(p+g) < uint32(p+W<<2) {
		f = g
		Q = S
		goto m
	}
	F = d + o + E<<2
	G = g + d
	if uint32(F) <= uint32(G+20) {
		goto n
	}
	H = g + q
	i = 0
	T = S
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = i + G
	aa = int64(*(*uint32)(unsafe.Add(b, uint32(I+20))))
	U = aa - T
	*(*uint32)(unsafe.Add(b, uint32(i+H))) = uint32(U)
	J = i + 4
	if uint32(I+24) < uint32(F) {
		i = J
		T = int64(uint64(U)>>32) & 1
		goto o
	}
	K = J + H
p:
	r = K - 4
	L = E + 1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = L - 1
	X = *(*int32)(unsafe.Add(b, uint32(r)))
	if X == 0 {
		r = r - 4
		L = N
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(c+16))) = N
	O = c
	goto h
k:
	n = l0
	goto l
n:
	K = g + q
	goto p
}
func Fn6848(m *base.Module, l0 int32, l1 int32) int32 {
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
	aO = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Fn2365(m, 16864225, X)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[75]))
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
	bn = *(*int32)(unsafe.Add(a, _consts[63]))
	y = base.B2i32(uint32(bn) <= uint32(b))
	goto T
U:
	if y != 0 {
		i = b
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[64]))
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
	bw = Fn6285(m, C)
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
func Fn6891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ab, ac, ad, ae, af, d, ag, ah, ai, aj, ak, al, am, an, g int32
	var c, w, l, n, L, N, x, ao, ap, aq, ar, as, at, au, o, av int32
	var aw, y, ax, O, p, h, e, ay, P, az, aA, i, aB, q, aC, Q int32
	var aD, aE, r, s, aF, aG, R, aH, S, j, z, aI, T, U, aJ, aK int32
	var A, B, C, aL, aM, aN, aO, aP, aQ, t, aR, aS, aT, aU, u, D int32
	var E, F, aV, aW, aX, aY, aZ, a0, a1, a2, V, W, a3, a4, X, a5 int32
	var a6, a7, a8, a9, ba, bb, v, bc, bd, be, Y, bf, Z, bg, bh, bi int32
	var aa, bj, G, H, I, J, K, bk, bl, bm, bn, bo, bp, f, bq, br int32
	var bs int32
	_ = bh
	k = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	g = l0
	c = l1
	w = l2
	l = l3
	n = l4
	L = k
	N = k
	x = k
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	o = k
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	p = w
	h = L
	e = N
i:
	ay = m.G1
	P = 0
	if base.B2i32(ay == P)|base.B2i32(o == P) != 0 {
		goto j
	}
	i = p
k:
	aB = m.G1
	if aB != 0 {
		goto l
	}
	q = base.B2i32(i != 10)
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
	r = i
	s = e
o:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	S = r
q:
	j = S
	z = s
b:
	aI = m.G1
	if base.B2i32(aI == 0)&base.B2i32(j != 10) != 0 {
		aa = j
		goto r
	}
	T = j
	U = z
s:
	aJ = m.G1
	if aJ == 0 {
		goto t
	}
	B = c
	C = T
u:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
	Z = C
w:
	bg = m.G1
	if bg == 0 {
		goto x
	}
y:
	aa = Z
r:
	bj = m.G1
	if bj == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 32
	af = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ag
	c = an
	w = ah
	l = ai
	n = aj
	L = ak
	N = al
	x = am
	goto e
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = K
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = J
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 32
	m.StepsLeft = b
	return 0
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	o = au
	goto g
h:
	aw = m.G0
	y = aw - 16
	m.G0 = y
	ax = *(*int32)(unsafe.Add(a, _consts[76]))
	if ax != g {
		goto A
	}
	O = 0
B:
	p = y + 8
	h = y
	e = O
	goto i
A:
	O = w
	goto B
j:
	m.StepsLeft = b - 1
	az = Fn6789(m, g, c, e, l, n, p)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		G = c
		H = p
		I = e
		J = x
		K = 0
		goto a
	}
	i = az
	goto k
l:
	q = x
	goto m
n:
	if q != 0 {
		j = i
		z = e
		goto b
	}
	if e != 0 {
		j = i
		z = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = base.B2i32(Q&31 != 3)
	if Q&31 != 3 {
		T = aD
		U = e
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, _consts[76]))
	r = aE
	s = h + 8
	goto o
p:
	m.StepsLeft = b - 1
	aG = Fn6789(m, r, c, 0, l, n, s)
	a = m.M
	b = m.StepsLeft
	R = 1
	aH = m.G1
	if aH == R {
		G = c
		H = r
		I = s
		J = q
		K = R
		goto a
	}
	S = aG
	goto q
t:
	if c&1 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aK = Fn6298(m, c)
	a = m.M
	b = m.StepsLeft
	A = aK
D:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	B = h + 12
	C = A
	goto u
C:
	A = c<<8 | 14
	goto D
v:
	aM = m.G1
	if aM == 2 {
		goto E
	}
	u = g
	D = 2945
	E = 1
	F = B
F:
	aV = m.G1
	aW = m.G1
	if aW == 2 {
		goto G
	}
	V = 0
H:
	if base.B2i32(aV == 0)|base.B2i32(V == 0) != 0 {
		goto I
	}
	X = u
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bf = m.G1
	if bf == 1 {
		G = B
		H = C
		I = U
		J = q
		K = 2
		goto a
	}
	Z = Y
	goto w
E:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = aR
	D = aS
	E = aT
	F = aU
	goto F
L:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = F
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
	Y = 0
	goto c
G:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	V = a2
	goto H
I:
	W = 1
	m.StepsLeft = b - 1
	a3 = Fn7002(m, u, D, E, F, W)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == W {
		goto L
	}
	X = a3
	goto J
K:
	Y = X
	goto c
x:
	bh = 18655976
	bi = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = bi + 1
	goto y
z:
	m.G0 = h + 16
	m.StepsLeft = b
	return aa
}
func Fn7045(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, V, W, X, Y, Z, o, aa, ab, ac, ad, f, J, K, L, ae int32
	var af, ag, ah, ai, aj, ak, p, al, N, O, b, q, i, am, s, t int32
	var an, P, ao, d, ap, aq, e, ar, Q, j, g, as, at, R, au, av int32
	var u, v, w, aw, x, y, z, ax, A, B, C, ay, D, S, T, az int32
	var E, U, h, k, l, aA, aB, F, G, H, I, aC, aD, aE, aF, aG int32
	var aH, r, aI, aJ, aK int32
	n = 0
	V = m.G1
	if V == 2 {
		goto f
	}
	f = l0
	J = n
	K = n
	L = n
g:
	ae = m.G1
	if ae == 2 {
		goto h
	}
	p = n
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	b = J
	q = K
	i = L
k:
	am = m.G1
	if am == 0 {
		goto l
	}
	t = q
m:
	an = m.G1
	P = 0
	if base.B2i32(an == P)|base.B2i32(p == P) != 0 {
		goto n
	}
o:
	d = t
e:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	e = i
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	j = d
	g = e
s:
	as = m.G1
	if as == 0 {
		goto t
	}
u:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
c:
	av = m.G1
	if av == 0 {
		goto w
	}
	v = j
	w = g
x:
	aw = m.G1
	if aw == 0 {
		goto y
	}
	y = v
	z = w
z:
	ax = m.G1
	if ax == 0 {
		goto A
	}
	B = y
	C = z
B:
	ay = m.G1
	if ay == 0 {
		goto C
	}
	S = B
	T = C
D:
	az = m.G1
	if az == 0 {
		goto E
	}
	U = b
F:
	h = U
	k = S
	l = T
b:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(p == 2) != 0 {
		goto G
	}
a:
	m.StepsLeft = c
	return
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f = aa
	J = ab
	K = ad
	L = ac
	goto g
d:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = I
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = G
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 16
	m.StepsLeft = c
	return
h:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	p = ak
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(f+8)))
	O = *(*int32)(unsafe.Add(a, uint32(N+36)))
	b = N
	q = base.B2i32(O == 0)
	i = O
	goto k
l:
	if q != 0 {
		d = q
		goto e
	}
	s = i & 3
	if s != 0 {
		d = s
		goto e
	}
	t = s
	goto m
n:
	m.StepsLeft = c - 1
	Fn2819(m, f, i)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		F = b
		G = t
		H = i
		I = 0
		goto d
	}
	goto o
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	e = aq & 15
	goto q
r:
	switch e {
	case 0:
	default:
		goto a
	case 2, 3:
		v = d
		w = e
		goto x
	case 4:
		y = d
		z = e
		goto z
	case 6:
		S = d
		T = e
		goto D
	case 11:
		B = d
		C = e
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+8)))
	j = base.B2i32(Q == 0)
	g = Q
	goto s
t:
	if j != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	goto u
v:
	m.StepsLeft = c - 1
	Fn2819(m, f, g)
	a = m.M
	c = m.StepsLeft
	R = 1
	au = m.G1
	if au == R {
		F = b
		G = j
		H = g
		I = R
		goto d
	}
	goto c
w:
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if u == 0 {
		goto a
	}
	if u&3 == 0 {
		h = u
		k = j
		l = g
		goto b
	}
	goto a
y:
	x = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if x == 0 {
		goto a
	}
	if x&3 == 0 {
		h = x
		k = v
		l = w
		goto b
	}
	goto a
A:
	A = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if A == 0 {
		goto a
	}
	if A&3 == 0 {
		h = A
		k = y
		l = z
		goto b
	}
	goto a
C:
	D = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if D == 0 {
		goto a
	}
	if D&3 == 0 {
		h = D
		k = B
		l = C
		goto b
	}
	goto a
E:
	E = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if E == 0 {
		goto a
	}
	if E&3 != 0 {
		goto a
	}
	U = E
	goto F
G:
	m.StepsLeft = c - 1
	Fn2819(m, f, h)
	a = m.M
	c = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		F = h
		G = k
		H = l
		I = 2
		goto d
	}
	goto a
	goto a
}
func Fn7242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aC, aD, aE, aF, aG, f, aH, aI, aJ, aK, aL, aM, aN, l, h int32
	var aa, ab, ac, ad, ae, aO, aP, aQ, aR, aS, aT, aU, q, aV, aW, A int32
	var af, B, ag, C, ah, aX, aY, r, D, E, F, G, aZ, a0, a1, ai int32
	var a2, a3, a4, a5, a6, a7, a8, s, a9, ba, bb, bc, bd, be, bf, bg int32
	var aj, bh, bi, ak, bj, bk, bl, bm, bn, bo, al, bp, bq, br, bs, bt int32
	var am, bu, c, bv, bw, bx, an, by, bz, n, bA, H, I, bB, J, bC int32
	var bD, bE, bF, bG, i, bH, bI, bJ, bK, bL, bM, d, t, K, L, N int32
	var O, bN, bO, bP, bQ, bR, bS, bT, u, bU, v, bV, bW, ao, bX, ap int32
	var bY, w, aq, x, o, p, bZ, ar, b0, b1, e, b2, b3, y, as, P int32
	var b4, b5, at, b6, au, z, av, aw, ax, b7, b8, b9, Q, R, S, T int32
	var U, ca, cb, cc, cd, ce, cf, j, cg, ch, ci, ay, cj, az, ck, aA int32
	var aB, V, W, X, Y, cl, cm, cn, co, cp, cq, g, cr, cs, ct int32
	var Z int64
	k = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	l = l0
	h = l1
	aa = l2
	ab = k
	ac = k
	ad = k
	ae = k
i:
	aO = m.G1
	if aO == 2 {
		goto j
	}
	q = k
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	r = aa
	D = ab
	E = ac
	F = ad
	G = ae
m:
	aZ = m.G1
	if aZ|r == 0 {
		goto n
	}
	a1 = m.G1
	ai = 0
	if base.B2i32(a1 == ai)|base.B2i32(q == ai) != 0 {
		goto o
	}
	c = r
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
r:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
t:
	bz = m.G1
	if bz == 0 {
		goto u
	}
	n = c
c:
	bA = m.G1
	if bA == 0 {
		goto v
	}
	H = l
	I = h
w:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(q == 2) != 0 {
		goto x
	}
	az = n
y:
	ck = m.G1
	if ck == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 28
	aG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = aH
	h = aN
	aa = aI
	ab = aJ
	ac = aK
	ad = aL
	ae = aM
	goto i
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = Y
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 28
	m.StepsLeft = b
	return 0
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	q = aU
	goto k
l:
	aW = m.G0
	A = aW - 16
	m.G0 = A
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	ag = B + 8
	C = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 28
	ah = C + 32
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	aY = *(*int32)(unsafe.Add(a, uint32(C+4)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY
	r = base.B2i32(af != 2)
	D = af
	E = A
	F = B
	G = aX
	goto m
n:
	a0 = *(*int32)(unsafe.Add(a, _consts[78]))
	n = a0
	goto c
o:
	a2 = m.G1
	if a2 == 2 {
		goto A
	}
	s = D
B:
	a9 = m.G1
	ba = m.G1
	if ba == 2 {
		goto C
	}
	aj = 0
D:
	if base.B2i32(a9 == 0)|base.B2i32(aj == 0) != 0 {
		goto E
	}
	ak = s
F:
	bj = m.G1
	if bj == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		V = l
		W = h
		X = r
		Y = 0
		goto a
	}
	c = am
	goto p
A:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	s = a8
	goto B
H:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + al
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = s
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + al
	am = 0
	goto d
C:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	aj = bg
	goto D
E:
	m.StepsLeft = b - 1
	bh = Fn4447(m, s, 8, 16843072, 3409)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto H
	}
	ak = bh
	goto F
G:
	am = ak
	goto d
q:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if bw&31 == 8 {
		n = c
		goto c
	}
e:
	goto r
s:
	m.StepsLeft = b - 1
	Fn2348(m, c, 8)
	a = m.M
	b = m.StepsLeft
	an = 1
	by = m.G1
	if by == an {
		V = l
		W = h
		X = c
		Y = an
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	H = l - 1
	I = h + 4
	goto w
x:
	J = 0
	bC = m.G1
	if bC == 2 {
		goto I
	}
	d = n
	t = H
	K = I
	L = 1
	N = J
	O = J
J:
	bN = m.G1
	if bN == 2 {
		goto K
	}
	u = J
L:
	bU = m.G1
	if bU != 0 {
		goto M
	}
	v = base.B2i32(L == 0)
N:
	bV = m.G1
	if bV == 0 {
		goto O
	}
	x = v
	o = N
	p = O
P:
	bZ = m.G1
	ar = 0
	if base.B2i32(bZ == ar)|base.B2i32(u == ar) != 0 {
		goto Q
	}
	e = x
R:
	b2 = m.G1
	if b2 == 0 {
		goto S
	}
	P = o
T:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(u == 1) != 0 {
		goto U
	}
	au = d
V:
	z = au
	av = e
	aw = P
	ax = p
W:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(u == 2) != 0 {
		goto X
	}
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cj = m.G1
	if cj == 1 {
		V = H
		W = I
		X = n
		Y = 2
		goto a
	}
	az = ay
	goto y
I:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = bH
	t = bM
	K = bI
	L = bJ
	N = bK
	O = bL
	goto J
b:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = U
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = T
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 24
	ay = 0
	goto f
K:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	u = bT
	goto L
M:
	v = L
	goto N
O:
	if v != 0 {
		z = d
		av = v
		aw = N
		ax = O
		goto W
	}
	bW = *(*int32)(unsafe.Add(a, _consts[48]))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao&32768 == 0 {
		goto aa
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ap = bX
ab:
	bY = base.I32_div_s(t, int32(2))
	w = ap + bY
	if 4 < uint32(w) {
		goto g
	}
	if uint32(w) <= 2 {
		goto g
	}
	aq = w<<3 + 20
ac:
	x = aq
	o = w
	p = bW
	goto P
g:
	aq = 40
	goto ac
aa:
	ap = int32(uint32(ao)>>16) & 15
	goto ab
Q:
	m.StepsLeft = b - 1
	b0 = Fn2815(m, p, 8, x)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		Q = d
		R = x
		S = o
		T = p
		U = 0
		goto b
	}
	e = b0
	goto R
S:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	if 5 <= uint32(o) {
		goto ad
	}
	as = o
ae:
	P = as
	goto T
ad:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b3 | 32768
	y = e + 16
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(y))) = Z
	as = y
	goto ae
U:
	m.StepsLeft = b - 1
	b5 = Fn3098(m, e, d)
	a = m.M
	b = m.StepsLeft
	at = 1
	b6 = m.G1
	if b6 == at {
		Q = d
		R = e
		S = P
		T = p
		U = at
		goto b
	}
	au = b5
	goto V
X:
	m.StepsLeft = b - 1
	Fn3152(m, t, K, z)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		Q = z
		R = av
		S = aw
		T = ax
		U = 2
		goto b
	}
	goto Y
Z:
	ay = z
	goto f
z:
	aA = F + 8
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB+4))) = G
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB - 28
	m.G0 = E + 16
	m.StepsLeft = b
	return az
}
func Fn7243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aC, aD, aE, aF, aG, f, aH, aI, aJ, aK, aL, aM, aN, l, h int32
	var aa, ab, ac, ad, ae, aO, aP, aQ, aR, aS, aT, aU, q, aV, aW, B int32
	var af, C, ag, D, ah, aX, aY, r, E, F, G, H, aZ, a0, a1, ai int32
	var a2, a3, a4, a5, a6, a7, a8, s, a9, ba, bb, bc, bd, be, bf, bg int32
	var aj, bh, bi, ak, bj, bk, bl, bm, bn, bo, al, bp, bq, br, bs, bt int32
	var am, bu, c, bv, bw, bx, an, by, bz, n, bA, I, J, bB, t, bC int32
	var bD, bE, bF, bG, i, bH, bI, bJ, bK, bL, bM, d, u, K, L, N int32
	var O, bN, bO, bP, bQ, bR, bS, bT, v, bU, w, bV, bW, ao, bX, ap int32
	var bY, x, aq, y, o, p, bZ, ar, b0, b1, e, b2, b3, z, as, P int32
	var b4, b5, at, b6, au, A, av, aw, ax, b7, b8, b9, Q, R, S, T int32
	var U, ca, cb, cc, cd, ce, cf, j, cg, ch, ci, ay, cj, az, ck, aA int32
	var aB, V, W, X, Y, cl, cm, cn, co, cp, cq, g, cr, cs, ct int32
	var Z int64
	k = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	l = l0
	h = l1
	aa = l2
	ab = k
	ac = k
	ad = k
	ae = k
i:
	aO = m.G1
	if aO == 2 {
		goto j
	}
	q = k
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	r = aa
	E = ab
	F = ac
	G = ad
	H = ae
m:
	aZ = m.G1
	if aZ|r == 0 {
		goto n
	}
	a1 = m.G1
	ai = 0
	if base.B2i32(a1 == ai)|base.B2i32(q == ai) != 0 {
		goto o
	}
	c = r
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
r:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
t:
	bz = m.G1
	if bz == 0 {
		goto u
	}
	n = c
c:
	bA = m.G1
	if bA == 0 {
		goto v
	}
	I = l
	J = h
w:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(q == 2) != 0 {
		goto x
	}
	az = n
y:
	ck = m.G1
	if ck == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 28
	aG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = aH
	h = aN
	aa = aI
	ab = aJ
	ac = aK
	ad = aL
	ae = aM
	goto i
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = Y
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 28
	m.StepsLeft = b
	return 0
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	q = aU
	goto k
l:
	aW = m.G0
	B = aW - 16
	m.G0 = B
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	ag = C + 8
	D = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = D + 28
	ah = D + 32
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	aY = *(*int32)(unsafe.Add(a, uint32(D+4)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY
	r = base.B2i32(af != 2)
	E = af
	F = B
	G = C
	H = aX
	goto m
n:
	a0 = *(*int32)(unsafe.Add(a, _consts[78]))
	n = a0
	goto c
o:
	a2 = m.G1
	if a2 == 2 {
		goto A
	}
	s = E
B:
	a9 = m.G1
	ba = m.G1
	if ba == 2 {
		goto C
	}
	aj = 0
D:
	if base.B2i32(a9 == 0)|base.B2i32(aj == 0) != 0 {
		goto E
	}
	ak = s
F:
	bj = m.G1
	if bj == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		V = l
		W = h
		X = r
		Y = 0
		goto a
	}
	c = am
	goto p
A:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	s = a8
	goto B
H:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + al
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = s
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + al
	am = 0
	goto d
C:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	aj = bg
	goto D
E:
	m.StepsLeft = b - 1
	bh = Fn4447(m, s, 8, 16843072, 3409)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto H
	}
	ak = bh
	goto F
G:
	am = ak
	goto d
q:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if bw&31 == 8 {
		n = c
		goto c
	}
e:
	goto r
s:
	m.StepsLeft = b - 1
	Fn2348(m, c, 8)
	a = m.M
	b = m.StepsLeft
	an = 1
	by = m.G1
	if by == an {
		V = l
		W = h
		X = c
		Y = an
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	I = l - 1
	J = h + 4
	goto w
x:
	t = 0
	bC = m.G1
	if bC == 2 {
		goto I
	}
	d = n
	u = I
	K = J
	L = t
	N = t
	O = t
J:
	bN = m.G1
	if bN == 2 {
		goto K
	}
	v = t
L:
	bU = m.G1
	if bU != 0 {
		goto M
	}
	w = base.B2i32(L == 0)
N:
	bV = m.G1
	if bV == 0 {
		goto O
	}
	y = w
	o = N
	p = O
P:
	bZ = m.G1
	ar = 0
	if base.B2i32(bZ == ar)|base.B2i32(v == ar) != 0 {
		goto Q
	}
	e = y
R:
	b2 = m.G1
	if b2 == 0 {
		goto S
	}
	P = o
T:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(v == 1) != 0 {
		goto U
	}
	au = d
V:
	A = au
	av = e
	aw = P
	ax = p
W:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(v == 2) != 0 {
		goto X
	}
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cj = m.G1
	if cj == 1 {
		V = I
		W = J
		X = n
		Y = 2
		goto a
	}
	az = ay
	goto y
I:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = bH
	u = bM
	K = bI
	L = bJ
	N = bK
	O = bL
	goto J
b:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = U
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = T
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 24
	ay = 0
	goto f
K:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	v = bT
	goto L
M:
	w = L
	goto N
O:
	if w != 0 {
		A = d
		av = w
		aw = N
		ax = O
		goto W
	}
	bW = *(*int32)(unsafe.Add(a, _consts[48]))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao&32768 == 0 {
		goto aa
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ap = bX
ab:
	bY = base.I32_div_s(u, int32(2))
	x = ap + bY
	if 4 < uint32(x) {
		goto g
	}
	if uint32(x) <= 2 {
		goto g
	}
	aq = x<<3 + 20
ac:
	y = aq
	o = x
	p = bW
	goto P
g:
	aq = 40
	goto ac
aa:
	ap = int32(uint32(ao)>>16) & 15
	goto ab
Q:
	m.StepsLeft = b - 1
	b0 = Fn2815(m, p, 8, y)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		Q = d
		R = y
		S = o
		T = p
		U = 0
		goto b
	}
	e = b0
	goto R
S:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	if 5 <= uint32(o) {
		goto ad
	}
	as = o
ae:
	P = as
	goto T
ad:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b3 | 32768
	z = e + 16
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(z))) = Z
	as = z
	goto ae
U:
	m.StepsLeft = b - 1
	b5 = Fn3098(m, e, d)
	a = m.M
	b = m.StepsLeft
	at = 1
	b6 = m.G1
	if b6 == at {
		Q = d
		R = e
		S = P
		T = p
		U = at
		goto b
	}
	au = b5
	goto V
X:
	m.StepsLeft = b - 1
	Fn3152(m, u, K, A)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		Q = A
		R = av
		S = aw
		T = ax
		U = 2
		goto b
	}
	goto Y
Z:
	ay = A
	goto f
z:
	aA = G + 8
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB+4))) = H
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB - 28
	m.G0 = F + 16
	m.StepsLeft = b
	return az
}
func Fn7341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn7366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, ag, ah, ai, aj, ak, c, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, h, J, b, k, l, n, o, p, q, r, s, t, ax int32
	var ay, az, aA, aB, aC, aD, u, aE, aF, i, aG, aH, v, w, K, L int32
	var N, aI, O, P, aJ, j, x, aK, Q, R, aL, aM, g, y, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, z, A, B, C, D, E, F int32
	var G, H, I, aY, aZ, S, a0, T, a1, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, a2, a3, a4, a5, a6, a7, d, a8, a9, ba int32
	e = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	h = l0
	J = l1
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
d:
	ax = m.G1
	if ax == 2 {
		goto e
	}
	u = e
f:
	aE = m.G1
	if aE == 0 {
		goto g
	}
	i = J
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	j = h
	x = i
j:
	aK = m.G1
	Q = 0
	if base.B2i32(aK == Q)|base.B2i32(u == Q) != 0 {
		goto k
	}
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	g = j
	y = x
a:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	z = y
	A = b
	B = l
	C = n
	D = o
	E = p
	F = q
	G = r
	H = s
	I = t
o:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(u == 1) != 0 {
		goto p
	}
	T = g
q:
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 48
	ak = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	au = *(*int32)(unsafe.Add(a, uint32(c)+36))
	av = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	h = al
	J = am
	b = an
	k = ao
	l = aw
	n = ap
	o = aq
	p = ar
	q = as
	r = at
	s = au
	t = av
	goto d
b:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = af
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = X
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 48
	m.StepsLeft = f
	return 0
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	u = aD
	goto f
g:
	aF = *(*int32)(unsafe.Add(a, _consts[44]))
	i = aF
	goto h
i:
	if i != 0 {
		g = h
		y = i
		goto a
	}
	aH = m.G0
	v = 16
	w = aH - v
	m.G0 = w
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	L = *(*int32)(unsafe.Add(a, uint32(K+28)))
	N = *(*int32)(unsafe.Add(a, uint32(L+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(L+v)))
	O = *(*int32)(unsafe.Add(a, uint32(aI+32)))
	m.G0 = w + v
	P = base.B2i32(O == N)
	if O == N {
		g = h
		y = P
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[79]))
	j = aJ
	x = P
	goto j
k:
	R = 0
	m.StepsLeft = f - 1
	Fn2345(m, j, 16811110, R)
	a = m.M
	f = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		U = j
		V = x
		W = b
		X = l
		Y = n
		Z = o
		aa = p
		ab = q
		ac = r
		ad = s
		ae = t
		af = R
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aS = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aT = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aV = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+32)))
	aX = *(*int32)(unsafe.Add(a, uint32(b+36)))
	z = aO
	A = aX
	B = aW
	C = aP
	D = aQ
	E = aR
	F = aS
	G = aT
	H = aU
	I = aV
	goto o
p:
	m.StepsLeft = f - 1
	aZ = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, z, C, D, E, F, G, H, I, B, A)
	a = m.M
	f = m.StepsLeft
	S = 1
	a0 = m.G1
	if a0 == S {
		U = g
		V = z
		W = A
		X = B
		Y = C
		Z = D
		aa = E
		ab = F
		ac = G
		ad = H
		ae = I
		af = S
		goto b
	}
	T = aZ
	goto q
r:
	m.StepsLeft = f
	return T
}
func Fn7417(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aI, aJ, aK, aL, aM, A, aN, aO, aP, c, i, ab, aQ, aR, aS int32
	var aT, aU, aV, aW, p, aX, d, aY, aZ, ac, ad, ae, e, j, a0, B int32
	var af, a1, ag, a2, a3, a4, ah, a5, ai, C, aj, D, a6, a7, a8, f int32
	var ak, a9, al, ba, q, am, bb, bc, E, an, F, g, G, k, ao, H int32
	var ap, aq, r, s, ar, as, bd, be, bf, at, I, t, bg, J, l, bh int32
	var K, au, bi, bj, L, av, bk, bl, N, aw, bm, bn, ax, u, bo, O int32
	var P, ay, Q, bp, v, R, bq, S, br, bs, bt, bu, bv, az, bw, bx int32
	var h, aA, by, bz, bA, bB, bC, bD, bE, aB, bF, bG, T, bH, w, bI int32
	var bJ, U, aC, aD, bK, aE, bL, bM, aF, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, aG, bX, bY, bZ, x, aH, b0, V, b1, n, y, z, b2 int32
	var b3, b4, W, X, Y, Z, b5, b6, b7, b8, b9, ca, aa, cb, cc, cd int32
	o = 0
	aI = m.G1
	if aI == 2 {
		goto k
	}
	c = l0
	i = o
	ab = o
l:
	aQ = m.G1
	if aQ == 2 {
		goto m
	}
	p = o
n:
	aX = m.G1
	if aX != 0 {
		goto o
	}
	d = base.B2i32(c == 0)
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	ae = o
	e = i
	j = d
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
t:
	a1 = m.G1
	ag = 0
	if base.B2i32(a1 == ag)|base.B2i32(p == ag) != 0 {
		goto u
	}
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
x:
	a4 = m.G1
	if a4 == 0 {
		goto y
	}
	v = c
	R = e
z:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(p == 1) != 0 {
		goto A
	}
	V = v
B:
	b1 = m.G1
	if b1 == 0 {
		goto C
	}
	n = V
	y = R
	z = j
a:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(p == 2) != 0 {
		goto D
	}
E:
	b4 = m.G1
	if b4 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c = aN
	i = aP
	ab = aO
	goto l
b:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = Z
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = X
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 12
	m.StepsLeft = b
	return 0
m:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	p = aW
	goto n
o:
	d = ab
	goto p
q:
	if d != 0 {
		n = c
		y = i
		z = d
		goto a
	}
	if c&3 != 0 {
		n = c
		y = i
		z = d
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&31 != 12 {
		n = c
		y = i
		z = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = ac & -2
	ae = ad
	e = ac
	j = ad
	goto r
s:
	B = ae
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 18013944 {
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if af != 0 {
		B = af
		goto G
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn2371(m, j, 18013944)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		W = c
		X = e
		Y = j
		Z = 0
		goto b
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ah = c + 20
	if e&1 != 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = a5
I:
	C = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if aj == 0 {
		Q = e
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch a6 & 15 {
	case 0:
		goto J
	case 1:
		at = D
		goto f
	default:
		Q = e
	}
e:
	bp = *(*int32)(unsafe.Add(a, uint32(C+4)))
	v = bp
	R = Q
	goto z
H:
	ai = ah
	goto I
f:
	I = *(*int32)(unsafe.Add(a, uint32(at+32)))
	t = 0
	bg = m.G0
	J = bg - 16
	if 174 < uint32(I) {
		goto K
	}
	l = I
L:
	if l == 0 {
		O = t
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(bh) <= uint32(l) {
		O = t
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = K
	au = K + 20
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if bi&1 == 0 {
		goto M
	}
	L = au
N:
	av = int32(uint32(l) >> 9)
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(bk) <= uint32(av) {
		u = t
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = *(*int32)(unsafe.Add(a, uint32(bl+av<<2)))
	if N == 0 {
		u = t
		goto h
	}
	aw = N + 20
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if bm&1 != 0 {
		goto O
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bn
P:
	u = ax + l&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = J + 12
	if u == 0 {
		goto Q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u+4)))
	O = bo
g:
	P = O
R:
	if P != 0 {
		goto S
	}
	ay = 2
T:
	m.StepsLeft = b
	return ay
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	f = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if f == 0 {
		goto i
	}
	if f&3 != 0 {
		goto i
	}
	if ak&31 == 5 {
		q = f
		goto U
	}
i:
	if ak&8192 != 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	al = a9
W:
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	q = ba
U:
	am = q + 16
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bb&32 != 0 {
		goto X
	}
	E = am
Y:
	an = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if an == 0 {
		goto Z
	}
	F = 18014073
	g = E
	G = 9
	k = an
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k != ao {
		r = g
		s = k
		goto c
	}
	if ao == 0 {
		r = g
		s = k
		goto c
	}
	if G == 0 {
		r = g
		s = k
		goto c
	}
	H = 1
	ap = g + H
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aq != 0 {
		F = F + H
		g = ap
		G = G - H
		k = aq
		goto aa
	}
	r = ap
	s = 0
c:
	ar = r
	as = s
ab:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as-bd != 0 {
		Q = q
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+8)))
	at = bf
	goto f
V:
	al = f + 12
	goto W
X:
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	E = bc
	goto Y
Z:
	ar = E
	as = 0
	goto ab
K:
	l = int32(uint32(I) >> 4)
	goto L
M:
	bj = *(*int32)(unsafe.Add(a, uint32(au)))
	L = bj
	goto N
O:
	ax = aw
	goto P
Q:
	P = 0
	goto R
S:
	ay = P
	goto T
A:
	S = 0
	br = m.G1
	if br == 2 {
		goto ac
	}
	h = v
	aA = S
ad:
	by = m.G1
	if by == 2 {
		goto ae
	}
	aB = S
af:
	bF = m.G1
	bG = m.G1
	if bG != 0 {
		goto ag
	}
	T = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(T+86))))
	if bH&32 == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(T+108)))
	if w == 0 {
		goto j
	}
	if h != w {
		goto ah
	}
j:
	bI = *(*int32)(unsafe.Add(a, uint32(T+32)))
	x = bI
d:
	aH = 1
	b0 = m.G1
	if b0 == aH {
		W = v
		X = R
		Y = j
		Z = aH
		goto b
	}
	V = x
	goto B
ac:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(az)))
	bx = *(*int32)(unsafe.Add(a, uint32(az)+4))
	h = bw
	aA = bx
	goto ad
ai:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = h
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = U
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	x = 0
	goto d
ae:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aB = bE
	goto af
ag:
	U = aA
	aC = S
aj:
	if aC != 0 {
		goto ak
	}
	aD = 1
al:
	if aD != 0 {
		goto am
	}
an:
	bO = m.G1
	if bO == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bJ = *(*int32)(unsafe.Add(a, _consts[81]))
	U = w
	aC = base.B2i32(bJ != w)
	goto aj
ak:
	aD = bF
	goto al
am:
	bK = m.G1
	aE = 0
	if base.B2i32(bK == aE)|base.B2i32(aB == aE) != 0 {
		goto ap
	}
	aF = h
aq:
	bN = m.G1
	if bN == 0 {
		goto ar
	}
	goto an
ap:
	m.StepsLeft = b - 1
	bL = Fn4022(m, h)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto ai
	}
	aF = bL
	goto aq
ar:
	x = aF
	goto d
ao:
	bP = *(*int32)(unsafe.Add(a, uint32(U+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+32)))
	x = bQ
	goto d
C:
	m.StepsLeft = b
	return V
D:
	m.StepsLeft = b - 1
	Fn2372(m, n, 16825521)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		W = n
		X = y
		Y = z
		Z = 2
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7460(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, O, P, Q, R, S, e, T, U, V, W, X, Y, h, d, u int32
	var i, E, j, Z, aa, ab, ac, ad, ae, af, n, ag, f, ah, ai, F int32
	var G, v, k, o, aj, p, w, x, ak, H, al, am, I, an, J, ao int32
	var y, ap, z, q, aq, ar, K, as, c, at, L, au, N, av, r, s int32
	var t, aw, ax, ay, A, B, C, D, az, aA, aB, aC, aD, aE, g, aF int32
	var aG, aH int32
	l = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	h = l0
	d = l1
	u = l2
	i = l
	E = l
	j = l
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	n = l
f:
	ag = m.G1
	if ag != 0 {
		goto g
	}
	f = base.B2i32(d == 0)
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	v = i
	k = f
	o = j
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	x = v
l:
	ak = m.G1
	H = 0
	if base.B2i32(ak == H)|base.B2i32(n == H) != 0 {
		goto m
	}
n:
	am = m.G1
	if am == 0 {
		goto o
	}
	I = x
p:
	an = m.G1
	if an == 0 {
		goto q
	}
	z = I
	q = o
r:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	c = z
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	r = c
	s = k
	t = q
a:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	ay = m.G1
	if ay == 0 {
		goto x
	}
	m.StepsLeft = b
	return
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = T
	d = Y
	u = U
	i = V
	E = W
	j = X
	goto d
b:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = D
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 24
	m.StepsLeft = b
	return
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	n = af
	goto f
g:
	f = E
	goto h
i:
	if f != 0 {
		r = i
		s = f
		t = j
		goto a
	}
	if d&3 != 0 {
		r = i
		s = f
		t = j
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai&31 != 12 {
		r = i
		s = f
		t = j
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+16)))
	G = F & -2
	v = G
	k = G
	o = F
	goto j
k:
	p = v
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 18014448 {
		I = p
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if w != 0 {
		p = w
		goto y
	}
	x = w
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, k, 18014448)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		A = x
		B = k
		C = o
		D = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	J = d + 20
	if o&1 == 0 {
		goto z
	}
	y = J
A:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	z = y
	q = ap
	goto r
z:
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	y = ao
	goto A
s:
	m.StepsLeft = b - 1
	ar = Fn2944(m, 28)
	a = m.M
	b = m.StepsLeft
	K = 1
	as = m.G1
	if as == K {
		A = z
		B = k
		C = q
		D = K
		goto b
	}
	c = ar
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4244
	L = q & 20351
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au
	N = h + 4
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L | av
	m.StepsLeft = b
	return
v:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16787214)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		A = r
		B = s
		C = t
		D = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7474(m *base.Module, l0 int32, l1 int32) int32 {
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
	af = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bI = Fn1621(m, u)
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
	cp = Fn4028(m, j, z)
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
	ct = Fn4027(m, j, 0)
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
	cQ = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = cQ
	goto J
K:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16869646, 0)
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
func Fn7597(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, Y, Z, aa, ab, ac, f, ad, ae, af, ag, ah, ai, n, c, u int32
	var z, A, B, aj, ak, al, am, an, ao, ap, v, aq, w, C, d, g int32
	var o, ar, h, D, e, i, p, E, as, at, x, F, G, q, au, H int32
	var av, aw, I, l, ax, J, ay, K, az, L, r, s, t, aA, N, aB int32
	var aC, aD, aE, aF, aG, aH, O, aI, aJ, aK, aL, aM, aN, aO, P, aP int32
	var aQ, y, aR, Q, R, aS, aT, aU, aV, aW, aX, aY, aZ, S, a0, a1 int32
	var a2, a3, a4, T, a5, a6, U, V, W, X, a7, a8, a9, ba, bb, bc int32
	var j, bd, be, bf int32
	_ = aS
	k = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	n = l0
	c = l1
	u = l2
	z = k
	A = k
	B = k
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	v = k
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	d = z
	g = A
	o = B
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	e = d
	i = g
	p = o
	E = k
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	au = m.G1
	H = 0
	if base.B2i32(au == H)|base.B2i32(v == H) != 0 {
		goto n
	}
	I = e
o:
	l = I
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	r = l
	s = i
	t = p
a:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	m.StepsLeft = b
	return
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 24
	ac = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = ad
	c = ai
	u = ae
	z = af
	A = ag
	B = ah
	goto e
b:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = X
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = W
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 24
	m.StepsLeft = b
	return
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	v = ap
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	C = int32(uint32(w) >> 1)
	d = w
	g = base.B2i32(uint32(C^-1) < uint32(w))
	o = C
	goto i
j:
	if g != 0 {
		r = d
		s = g
		t = o
		goto a
	}
	h = d + o
	if uint32(h) <= uint32(d) {
		r = d
		s = g
		t = h
		goto a
	}
	if 1073741824 <= uint32(h) {
		r = d
		s = g
		t = h
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	e = D
	i = h << 2
	p = h
	E = base.B2i32(D == 0)
	goto k
l:
	if E != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+4)))
	x = *(*int32)(unsafe.Add(a, uint32(e+8)))
	F = at - x
	G = e + x
	q = (-12 - G) & 3
	if uint32(F) < uint32(q) {
		goto c
	}
	if !(uint32(F-q) < uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = q + (i + x)
		l = q + (G + 12)
		goto p
	}
c:
	goto m
n:
	m.StepsLeft = b - 1
	av = Fn7533(m, n, i, 4)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		U = e
		V = i
		W = p
		X = 0
		goto b
	}
	I = av
	goto o
q:
	J = c + 8
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	K = ay << 2
	if K != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = p
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	*(*int32)(unsafe.Add(a, uint32(l+L<<2))) = u
	m.StepsLeft = b
	return
u:
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	base.MemoryCopy(m, l, az, K)
	goto v
r:
	N = 0
	aB = m.G1
	if aB == 2 {
		goto w
	}
	O = N
x:
	aI = m.G1
	if aI == 2 {
		goto y
	}
	P = N
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
	y = O
B:
	aR = m.G1
	Q = 0
	if base.B2i32(aR == Q)|base.B2i32(P == Q) != 0 {
		goto C
	}
D:
	aU = m.G1
	if aU == 0 {
		goto E
	}
F:
	T = 1
	a5 = m.G1
	if a5 == T {
		U = r
		V = s
		W = t
		X = T
		goto b
	}
	goto s
w:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = aH
	goto x
G:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + S
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = y
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + S
	goto F
y:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	P = aO
	goto z
A:
	aQ = *(*int32)(unsafe.Add(a, _consts[32]))
	y = aQ
	goto B
C:
	R = 1
	m.StepsLeft = b - 1
	aS = Fn8174(m, 16965872, 33, R, y)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == R {
		goto G
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, D, E, F, G, H, c, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, g, j, k, l, n, o, p, q, r, s, t, v, V int32
	var W, X, Y, Z, aa, ab, w, ac, x, e, y, ad, ae, u, z, A int32
	var h, af, B, ag, ah, C, b, ai, aj, ak, al, am, an, ao, ap, d int32
	var aq, ar, as int32
	var at, au, av, aw, ax, ay int64
	i = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	q = l7
	r = l8
	s = l9
	t = l10
	v = i
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	w = i
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	e = v
	y = i
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
i:
	af = m.G1
	B = 0
	if base.B2i32(af == B)|base.B2i32(w == B) != 0 {
		goto j
	}
	C = e
k:
	b = C
l:
	ai = m.G1
	if ai == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 48
	H = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	R = *(*int32)(unsafe.Add(a, uint32(c)+36))
	S = *(*int32)(unsafe.Add(a, uint32(c)+40))
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = I
	j = U
	k = J
	l = K
	n = L
	o = N
	p = O
	q = P
	r = Q
	s = R
	t = S
	v = T
	goto c
n:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 48
	m.StepsLeft = f
	return 0
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	w = ab
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	e = x
	y = base.B2i32(x == 0)
	goto g
h:
	if y != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	u = *(*int32)(unsafe.Add(a, uint32(e+8)))
	z = ae - u
	A = e + u
	h = (-12 - A) & 3
	if uint32(z) < uint32(h) {
		goto a
	}
	if !(uint32(z-h) < 64) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + u - -64
		b = h + (A + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ag = Fn7533(m, g, 64, 4)
	a = m.M
	f = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto n
	}
	C = ag
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	aj = 106
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aj)
	at = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = at
	au = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = au
	av = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	m.StepsLeft = f
	return b
}
func Fn7700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, O, P, Q, R, S, f, T, U, V, W, X, Y, g, h, c int32
	var p, d, D, Z, aa, ab, ac, ad, ae, af, l, ag, ah, E, e, i int32
	var F, ai, q, aj, G, ak, al, j, am, r, H, s, z, an, I, ao int32
	var ap, n, J, aq, K, ar, A, t, B, as, at, au, C, L, av, N int32
	var u, o, aw, ax, v, w, x, ay, az, aA, aB, aC, aD, k, aE, aF int32
	var aG int32
	y = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	g = l0
	h = l1
	c = l2
	p = l3
	d = l4
	D = y
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	l = y
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	e = p
	i = D
	F = y
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
	q = e
k:
	aj = m.G1
	G = 0
	if base.B2i32(aj == G)|base.B2i32(l == G) != 0 {
		goto l
	}
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	j = q
o:
	am = m.G1
	if am == 0 {
		goto p
	}
	s = j
	z = i
q:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ap = m.G1
	if ap == 0 {
		goto t
	}
	n = s
	J = z
u:
	aq = m.G1
	if aq == 0 {
		goto v
	}
	t = n
	B = J
w:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	au = m.G1
	if au == 0 {
		goto z
	}
	C = t
	L = B
A:
	av = m.G1
	if av != 0 {
		goto B
	}
	N = C + 2
C:
	u = C
	o = N
b:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
c:
	m.StepsLeft = b
	return
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = T
	h = U
	c = V
	p = W
	d = X
	D = Y
	goto e
a:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = x
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = w
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 24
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
	l = af
	goto g
h:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	E = base.B2i32(ah == 43) + p
	e = E
	i = E
	F = base.I32_rotl(c-2, int32(31))
	goto i
j:
	switch F {
	case 0:
	default:
		u = e
		o = i
		goto b
	case 3:
		j = e
		goto o
	case 4:
		n = e
		J = i
		goto u
	case 7:
		C = e
		L = i
		goto A
	}
	q = e + 2
	goto k
l:
	m.StepsLeft = b - 1
	Fn7701(m, g, h, c, q, d)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		v = q
		w = i
		x = 0
		goto a
	}
	goto m
n:
	m.StepsLeft = b
	return
p:
	r = j + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch H - 95 {
	case 0, 16:
		goto E
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		u = j
		o = r
		goto b
	default:
	}
	if H != 79 {
		u = j
		o = r
		goto b
	}
E:
	s = j + 2
	z = r
	goto q
r:
	m.StepsLeft = b - 1
	Fn7701(m, g, h, c, s, d)
	a = m.M
	b = m.StepsLeft
	I = 1
	ao = m.G1
	if ao == I {
		v = s
		w = z
		x = I
		goto a
	}
	goto s
t:
	m.StepsLeft = b
	return
v:
	if 1 < d-n {
		goto F
	}
	K = 0
G:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ar == 48 {
		goto H
	}
	A = 0
I:
	t = A + n
	B = A
	goto w
F:
	K = 2
	goto G
H:
	A = K
	goto I
x:
	m.StepsLeft = b - 1
	Fn7701(m, g, h, c, t, d)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		v = t
		w = B
		x = 2
		goto a
	}
	goto y
z:
	m.StepsLeft = b
	return
B:
	N = L
	goto C
D:
	m.StepsLeft = b - 1
	Fn7701(m, g, h, c, o, d)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		v = u
		w = o
		x = 3
		goto a
	}
	goto c
	goto c
}
func Fn7717(m *base.Module, l0 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var g, J, K, L, N, O, h, P, Q, R, S, T, c, s, t, u int32
	var j, U, V, W, X, Y, Z, aa, v, ab, w, x, ac, k, y, d int32
	var n, ad, ae, z, f, af, o, A, B, l, p, q, ag, C, ah, ai int32
	var D, b, aj, r, ak, al, am, E, F, G, H, an, ao, ap, aq, ar int32
	var as, at, i, au, av, aw int32
	var I int64
	g = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	s = g
	t = g
	u = g
	j = 1
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	v = g
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	k = s
	y = g
	d = t
	n = u
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	p = k
	q = n
j:
	ag = m.G1
	C = 0
	if base.B2i32(ag == C)|base.B2i32(v == C) != 0 {
		goto k
	}
	D = p
l:
	b = D
b:
	aj = m.G1
	if aj == 0 {
		goto m
	}
n:
	m.StepsLeft = e
	return
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 20
	O = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	R = *(*int32)(unsafe.Add(a, uint32(h)+16))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = P
	s = T
	t = R
	u = Q
	j = S
	goto d
o:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
	m.StepsLeft = e
	return
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	v = aa
	goto f
g:
	w = c + 312
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = *(*int32)(unsafe.Add(a, uint32(c+288)))
	k = x
	y = w
	d = ac
	n = base.B2i32(x == 0)
	goto h
i:
	if n == 0 {
		goto p
	}
	z = c + 16
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	if f == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+4)))
	o = *(*int32)(unsafe.Add(a, uint32(f+8)))
	A = af - o
	B = f + o
	l = (-12 - B) & 3
	if uint32(A) < uint32(l) {
		goto a
	}
	if uint32(A-l) < 32 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l + o + 32
	b = B + 12 + l
	goto b
p:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	b = k
	goto b
a:
	p = f
	q = z
	goto j
k:
	m.StepsLeft = e - 1
	ah = Fn7533(m, q, 32, 4)
	a = m.M
	e = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto o
	}
	D = ah
	goto l
m:
	r = *(*int32)(unsafe.Add(a, uint32(c+296)))
	if d == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d+29))))
	if j != 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+12)))
	E = am
s:
	F = ak + 1
	G = al
	H = E
t:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = I
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c+288))) = b
	goto n
q:
	F = 1
	G = 0
	H = r
	goto t
r:
	E = r
	goto s
}
func Fn7795(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16822509
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(g))) = 16946753
	v = g
	goto K
L:
	m.StepsLeft = b - 1
	aX = Fn8169(m, 18622928, 16974679, v)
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
	Fn7603(m, y, h, U)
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
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16822509
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(i))) = 16940273
	B = i
	goto ad
ae:
	m.StepsLeft = b - 1
	b1 = Fn8169(m, 18622928, 16974679, B)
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
func Fn7840(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn7607(m, f, d, c)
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
	aw = *(*int32)(unsafe.Add(a, _consts[32]))
	n = aw
	goto D
E:
	B = 1
	m.StepsLeft = b - 1
	ay = Fn8174(m, 16965872, 33, B, n)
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
func Fn7869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aa, ab, ac, ad, ae, c, af, ag, ah, ai, aj, ak, al, am, an int32
	var i, k, l, n, D, E, F, G, H, ao, ap, aq, ar, as, at, au int32
	var o, av, I, J, aw, K, L, N, O, s, t, u, P, Q, p, ax int32
	var ay, R, az, q, j, aA, S, aB, v, d, aC, T, U, aD, aE, h int32
	var aF, aG, aH, V, aI, aJ, w, W, aK, r, aL, X, Y, x, y, aM int32
	var aN, f, aO, z, Z, aP, A, B, C, aQ, aR, aS, aT, aU, aV, e int32
	var aW, aX, aY int32
	g = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	i = l0
	k = l1
	l = l2
	n = l3
	D = g
	E = g
	F = g
	G = g
	H = g
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	o = g
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	L = l
	N = D
	O = F
	s = G
	t = H
i:
	u = L
	P = N
	Q = E
	p = O
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = m.G1
	if ax == 0 {
		goto k
	}
	q = P
	j = Q
l:
	aA = m.G1
	if aA == 0 {
		goto m
	}
	v = q
	d = j
n:
	aC = m.G1
	T = 0
	if base.B2i32(aC == T)|base.B2i32(o == T) != 0 {
		goto o
	}
	h = v
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
r:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	aJ = m.G1
	if aJ == 0 {
		f = d
		goto a
	}
	w = h
	W = d
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	x = w
	y = W
w:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
y:
	f = y
a:
	aO = m.G1
	if aO == 0 {
		goto z
	}
b:
	m.StepsLeft = b
	return
d:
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
	i = af
	k = an
	l = ag
	n = ah
	D = ai
	E = aj
	F = ak
	G = al
	H = am
	goto e
c:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = C
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 36
	m.StepsLeft = b
	return
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	o = au
	goto g
h:
	I = l + 24
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	aw = base.B2i32(J == 0)
	if J == 0 {
		goto b
	}
	K = 0
	L = K
	N = aw
	O = K
	s = I
	t = l + 28
	goto i
k:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	R = *(*int32)(unsafe.Add(a, uint32(p+ay)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	q = R
	j = az - 8
	goto l
m:
	switch j {
	case 0:
	case 1:
		w = q
		W = j
		goto u
	default:
		f = j
		goto a
	}
	S = q + 16
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	v = S
	d = aB
	goto n
o:
	U = 1
	m.StepsLeft = b - 1
	aD = Fn7931(m, i, k, d, U)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == U {
		A = v
		B = d
		C = 0
		goto c
	}
	h = aD
	goto p
q:
	if h == 0 {
		f = d
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if uint32(n) <= uint32(aG) {
		f = d
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn7839(m, i, h, d)
	a = m.M
	b = m.StepsLeft
	V = 1
	aI = m.G1
	if aI == V {
		A = h
		B = d
		C = V
		goto c
	}
	goto t
v:
	r = *(*int32)(unsafe.Add(a, uint32(w+16)))
	aL = base.B2i32(r == 0)
	if r == 0 {
		f = aL
		goto a
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	Y = base.B2i32(X != 66)
	if X != 66 {
		f = Y
		goto a
	}
	x = r
	y = Y
	goto w
x:
	m.StepsLeft = b - 1
	Fn7869(m, i, k, x, n)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		A = x
		B = y
		C = 2
		goto c
	}
	goto y
z:
	z = u + 1
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	aP = base.B2i32(uint32(z) < uint32(Z))
	if uint32(z) < uint32(Z) {
		u = z
		P = aP
		Q = f
		p = p + 4
		goto j
	}
	goto b
	goto b
}
func Fn7887(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, V, W, X, Y, Z, g, aa, ab, ac, ad, ae, c, e, A, B int32
	var C, af, ag, ah, ai, aj, ak, al, s, am, D, l, t, d, an, u int32
	var ao, ap, n, v, h, aq, E, F, ar, as, at, au, av, G, aw, ax int32
	var o, i, ay, az, aA, aB, aC, aD, aE, H, aF, aG, I, aH, aI, J int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, K, aT, aU, aV, L, aW int32
	var p, aX, aY, aZ, a0, a1, a2, w, x, q, r, a3, N, a4, a5, O int32
	var y, a6, z, a7, P, f, a8, Q, R, S, T, U, a9, ba, bb, bc int32
	var bd, be, j, bf, bg, bh int32
	k = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	c = l0
	e = l1
	A = k
	B = k
	C = k
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	s = k
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	l = A
	t = B
	d = C
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	u = t
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
	n = l
	v = u
	h = d
n:
	aq = m.G1
	E = 0
	if base.B2i32(aq == E)|base.B2i32(s == E) != 0 {
		goto o
	}
	p = n
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	w = c
	x = e
	q = p
	r = h
r:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	O = q
	y = r
v:
	a6 = m.G1
	if base.B2i32(a6 == 0)&base.B2i32(O == 140) != 0 {
		f = y
		goto a
	}
	z = y
b:
	a7 = m.G1
	if a7 != 0 {
		goto w
	}
	P = 0
x:
	f = P
a:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aa
	e = ae
	A = ab
	B = ac
	C = ad
	goto f
c:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = U
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = T
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	m.StepsLeft = b
	return 0
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	s = al
	goto h
i:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	l = D
	t = D - 7
	d = 1
	goto j
k:
	switch t {
	case 0, 1, 2, 16, 46, 60, 63:
		f = d
		goto a
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 61, 62:
		z = d
		goto b
	default:
	}
	u = l - 98
	goto l
m:
	switch u {
	case 0:
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		z = d
		goto b
	case 19:
		f = d
		goto a
	default:
		O = l
		y = d
		goto v
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+16)))
	n = e + 364
	v = ap
	h = 0
	goto n
o:
	F = 0
	ar = m.G1
	if ar == 2 {
		goto z
	}
	o = n
	i = v
A:
	ay = m.G1
	if ay == 2 {
		goto B
	}
	H = F
C:
	aF = m.G1
	aG = m.G1
	if aG != 0 {
		goto D
	}
	I = base.B2i32(i == 0)
E:
	if aF|I == 0 {
		goto F
	}
G:
	aI = m.G1
	J = 0
	if base.B2i32(aI == J)|base.B2i32(H == J) != 0 {
		goto H
	}
I:
	aK = m.G1
	if aK == 0 {
		goto J
	}
K:
	aL = m.G1
	if aL == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aW = m.G1
	if aW == 1 {
		Q = c
		R = e
		S = n
		T = h
		U = 0
		goto c
	}
	p = L
	goto p
z:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 8
	av = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	ax = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o = aw
	i = ax
	goto A
M:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(K))) = o
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = i
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 8
	L = 0
	goto d
B:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	H = aE
	goto C
D:
	I = F
	goto E
F:
	aH = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if uint32(i) <= uint32(aH) {
		goto K
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn8100(m, 16848877, 16886418, 310, 16791026)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto M
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aM = *(*int32)(unsafe.Add(a, uint32(o+4)))
	L = aM + i<<3 - 8
	goto d
q:
	aY = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if aY == 0 {
		f = h
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if a0 == 95 {
		f = h
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	w = a2
	x = e + 276
	q = e + 4
	r = a1
	goto r
s:
	m.StepsLeft = b - 1
	Fn7578(m, q, x, r, w, 222)
	a = m.M
	b = m.StepsLeft
	N = 1
	a4 = m.G1
	if a4 == N {
		Q = w
		R = x
		S = q
		T = r
		U = N
		goto c
	}
	goto t
u:
	m.StepsLeft = b
	return 0
w:
	P = z
	goto x
y:
	m.StepsLeft = b
	return f
}
func Fn7919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16865616
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = ce
	G = a3 + 276
	H = F - l
	I = a3 + 4
	goto s
t:
	m.StepsLeft = b - 1
	Fn7582(m, I, G, l, H, 253, d)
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
	Fn7899(m, aB, l, J, 16865616, 32)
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
func Fn7921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = Fn7588(m, o, d, p)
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
	az = Fn7587(m, q, d, k)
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
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(H)%32)))+uint32(_consts[82]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(w)%32))&31|aE<<5)+uint32(_consts[83]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f&7|aF<<(uint(w)%32))+uint32(_consts[84]))))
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
func Fn8046(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = 18587780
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
	Fn8222(m, d, 1000000000, ae, h, ae)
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
	aQ = Fn8066(m, n, w, O, u)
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
func Fn8122(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var Z, f, j, A, o, g, B, C, k, p, D int32
	var c, E, F, G, H, I, J, K, aa, ab, q, r, L, N, O, P int64
	var Q, R, S, T, h, s, e, t, U, u, l, v, i, w, d, x int64
	var n, y, V, z, ac, ad, W, X, Y int64
	Z = m.G0
	f = Z - 640
	m.G0 = f
	j = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		c = *(*int64)(unsafe.Add(a, uint32(l1+j)))
		E = 56
		F = 65280
		G = 40
		H = 16711680
		I = 24
		J = 4278190080
		K = 8
		*(*int64)(unsafe.Add(a, uint32(j+f))) = c<<(uint(E)%64) | c&F<<(uint(G)%64) | (c&H<<(uint(I)%64) | c&J<<(uint(K)%64)) | (int64(uint64(c)>>(uint(K)%64))&J | int64(uint64(c)>>(uint(I)%64))&H | (int64(uint64(c)>>(uint(G)%64))&F | int64(uint64(c)>>(uint(E)%64))))
		A = j + 8
		if A != 128 {
			j = A
			continue
		}
		break
		break
	}
	o = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		g = o + f
		aa = *(*int64)(unsafe.Add(a, uint32(g)))
		ab = *(*int64)(unsafe.Add(a, uint32(g+72)))
		q = *(*int64)(unsafe.Add(a, uint32(g+112)))
		B = 8
		r = *(*int64)(unsafe.Add(a, uint32(g+B)))
		*(*int64)(unsafe.Add(a, uint32(g+128))) = aa + (ab + (base.I64_rotl(q, int64(45)) ^ base.I64_rotl(q, int64(3)) ^ int64(uint64(q)>>6))) + (base.I64_rotl(r, int64(63)) ^ base.I64_rotl(r, int64(56)) ^ int64(uint64(r)>>7))
		C = o + B
		if C != 512 {
			o = C
			continue
		}
		break
		break
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	N = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	O = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	P = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	s = S
	t = P
	u = L
	v = R
	w = N
	x = T
	y = O
	z = Q
	p = 0
	h = s
	e = t
	U = u
	l = v
	i = w
	d = x
	n = y
	V = z
	k = p
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		ac = *(*int64)(unsafe.Add(a, uint32(k+f)))
		ad = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
		W = ac + (ad + (U + (base.I64_rotl(e, int64(50)) ^ base.I64_rotl(e, int64(46)) ^ base.I64_rotl(e, int64(23))) + ((i^n)&e ^ i)))
		X = W + (l&(h|d) | d&h + (base.I64_rotl(d, int64(36)) ^ base.I64_rotl(d, int64(30)) ^ base.I64_rotl(d, int64(25))))
		Y = W + V
		D = k + 8
		if D != 640 {
			s = d
			t = Y
			u = i
			v = h
			w = n
			x = X
			y = e
			z = l
			p = D
			h = s
			e = t
			U = u
			l = v
			i = w
			d = x
			n = y
			V = z
			k = p
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = i + L
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = n + N
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e + O
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Y + P
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l + Q
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h + R
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d + S
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X + T
	m.G0 = f + 640
	m.StepsLeft = b
	return
}
