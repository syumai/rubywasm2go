package p124

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p114"
	"math"
	"unsafe"
)

func Fn143(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aq, ar, as, at, au, r, av, aw, ax, ay, az, d, c, B, W int32
	var g, aA, aB, aC, aD, aE, aF, aG, e, aH, p, aI, C, D, s, aJ int32
	var X, aK, Y, aL, aM, aN, Z, E, aO, aa, ab, I, q, f, aP, F int32
	var J, K, aQ, ac, aR, aS, ad, aT, ae, aU, t, aV, af, u, L, aW int32
	var ag, aX, aY, aZ, a0, a1, ah, a2, a3, h, ai, a4, a5, a6, a7, a8 int32
	var a9, ba, aj, bb, bc, N, bd, be, O, bf, ak, al, bg, bh, am, an int32
	var bi, bj, bk, bl, bm, bn, bo, ao, bp, bq, br, ap, bs, i, bt, G int32
	var bu, bv, bw, bx, v, w, x, y, by, bz, bA, P, Q, R, S, bB int32
	var bC, bD, H, T, U, V, bE, bF, bG, j, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, z, bN, bO, bP int32
	A = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	c = l1
	B = A
	W = A
	g = A
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	e = A
i:
	aH = m.G1
	if aH != 0 {
		goto j
	}
	p = base.B2i32(d == 0)
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	D = B
	s = p
m:
	aJ = m.G1
	if s != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	E = D
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	I = E
	q = s
	f = g
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	K = I
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	ad = K
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	u = ad
	L = q
A:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = c
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	G = L
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
b:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	v = i
	w = u
	x = G
	y = f
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bA = m.G1
	if bA == 0 {
		goto L
	}
	P = v
	Q = w
	R = x
	S = y
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	H = P
	T = Q
	U = R
	V = S
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+16))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = av
	c = az
	B = aw
	W = ax
	g = ay
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto i
j:
	p = W
	goto k
l:
	if p != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&2048 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = C
	s = base.B2i32(C&16415 != 16389)
	goto m
n:
	X = aJ
	goto o
p:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(e == Y) != 0 {
		goto T
	}
U:
	aM = m.G1
	if aM != 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aN
W:
	E = Z
	goto q
T:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = c
		k = D
		l = s
		n = g
		o = 0
		goto a
	}
	goto U
V:
	Z = D
	goto W
r:
	if E&31 != 12 {
		P = c
		Q = E
		R = s
		S = g
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aa & -2
	I = ab
	q = ab
	f = aa
	goto s
t:
	F = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17198544 {
		ad = F
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if J != 0 {
		F = J
		goto X
	}
	K = J
	goto u
v:
	m.StepsLeft = b - 1
	Fn4019(m, q, 17198544)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		j = c
		k = K
		l = q
		n = f
		o = ac
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ae = d + 20
	if f&1 == 0 {
		goto Y
	}
	t = ae
Z:
	if c&-3 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	m.StepsLeft = b
	return 2
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = aU
	goto Z
ac:
	u = t
	L = af
	goto A
aa:
	if c&3 != 0 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 5 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto ac
	}
	goto ab
B:
	ag = 0
	aX = m.G1
	if aX == 2 {
		goto ad
	}
	h = c
	ai = ag
ae:
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	aj = ag
ag:
	bb = m.G1
	if bb == 0 {
		goto ah
	}
	N = ai
ai:
	bd = m.G1
	if bd == 0 {
		goto aj
	}
	O = N
ak:
	bf = m.G1
	ak = 0
	if base.B2i32(bf == ak)|base.B2i32(aj == ak) != 0 {
		goto al
	}
	am = h
am:
	an = am
an:
	bi = m.G1
	if bi == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		j = c
		k = u
		l = L
		n = f
		o = 2
		goto a
	}
	i = ap
	goto C
ad:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = a2
	ai = a3
	goto ae
ap:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	ap = 0
	goto e
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = ba
	goto ag
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	N = base.B2i32(bc&18432 == 2048)
	goto ai
aj:
	if N != 0 {
		an = h
		goto an
	}
	m.StepsLeft = b - 1
	be = Fn6057(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn7532(m, O, h, al)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == al {
		goto ap
	}
	am = bg
	goto am
ao:
	ap = an
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	G = base.B2i32(i == 0)
	goto E
F:
	if G != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn4467(m, d, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = i
		k = u
		l = G
		n = f
		o = 3
		goto a
	}
	goto b
I:
	m.StepsLeft = b
	return 2
J:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16868816)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = P
		k = Q
		l = R
		n = S
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn3996(m, H, 5)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = H
		k = T
		l = U
		n = V
		o = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn145(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aq, ar, as, at, au, r, av, aw, ax, ay, az, d, c, B, W int32
	var g, aA, aB, aC, aD, aE, aF, aG, e, aH, p, aI, C, D, s, aJ int32
	var X, aK, Y, aL, aM, aN, Z, E, aO, aa, ab, I, q, f, aP, F int32
	var J, K, aQ, ac, aR, aS, ad, aT, ae, aU, t, aV, af, u, L, aW int32
	var ag, aX, aY, aZ, a0, a1, ah, a2, a3, h, ai, a4, a5, a6, a7, a8 int32
	var a9, ba, aj, bb, bc, N, bd, be, O, bf, ak, al, bg, bh, am, an int32
	var bi, bj, bk, bl, bm, bn, bo, ao, bp, bq, br, ap, bs, i, bt, G int32
	var bu, bv, bw, bx, v, w, x, y, by, bz, bA, P, Q, R, S, bB int32
	var bC, bD, H, T, U, V, bE, bF, bG, j, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, z, bN, bO, bP int32
	A = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	c = l1
	B = A
	W = A
	g = A
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	e = A
i:
	aH = m.G1
	if aH != 0 {
		goto j
	}
	p = base.B2i32(d == 0)
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	D = B
	s = p
m:
	aJ = m.G1
	if s != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	E = D
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	I = E
	q = s
	f = g
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	K = I
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	ad = K
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	u = ad
	L = q
A:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = c
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	G = L
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
b:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	v = i
	w = u
	x = G
	y = f
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bA = m.G1
	if bA == 0 {
		goto L
	}
	P = v
	Q = w
	R = x
	S = y
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	H = P
	T = Q
	U = R
	V = S
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+16))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = av
	c = az
	B = aw
	W = ax
	g = ay
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto i
j:
	p = W
	goto k
l:
	if p != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&2048 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = C
	s = base.B2i32(C&16415 != 16389)
	goto m
n:
	X = aJ
	goto o
p:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(e == Y) != 0 {
		goto T
	}
U:
	aM = m.G1
	if aM != 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aN
W:
	E = Z
	goto q
T:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = c
		k = D
		l = s
		n = g
		o = 0
		goto a
	}
	goto U
V:
	Z = D
	goto W
r:
	if E&31 != 12 {
		P = c
		Q = E
		R = s
		S = g
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aa & -2
	I = ab
	q = ab
	f = aa
	goto s
t:
	F = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17198544 {
		ad = F
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if J != 0 {
		F = J
		goto X
	}
	K = J
	goto u
v:
	m.StepsLeft = b - 1
	Fn4019(m, q, 17198544)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		j = c
		k = K
		l = q
		n = f
		o = ac
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ae = d + 20
	if f&1 == 0 {
		goto Y
	}
	t = ae
Z:
	if c&-3 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	m.StepsLeft = b
	return 2
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = aU
	goto Z
ac:
	u = t
	L = af
	goto A
aa:
	if c&3 != 0 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 5 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto ac
	}
	goto ab
B:
	ag = 0
	aX = m.G1
	if aX == 2 {
		goto ad
	}
	h = c
	ai = ag
ae:
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	aj = ag
ag:
	bb = m.G1
	if bb == 0 {
		goto ah
	}
	N = ai
ai:
	bd = m.G1
	if bd == 0 {
		goto aj
	}
	O = N
ak:
	bf = m.G1
	ak = 0
	if base.B2i32(bf == ak)|base.B2i32(aj == ak) != 0 {
		goto al
	}
	am = h
am:
	an = am
an:
	bi = m.G1
	if bi == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		j = c
		k = u
		l = L
		n = f
		o = 2
		goto a
	}
	i = ap
	goto C
ad:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = a2
	ai = a3
	goto ae
ap:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	ap = 0
	goto e
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = ba
	goto ag
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	N = base.B2i32(bc&18432 == 2048)
	goto ai
aj:
	if N != 0 {
		an = h
		goto an
	}
	m.StepsLeft = b - 1
	be = Fn6057(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn7532(m, O, h, al)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == al {
		goto ap
	}
	am = bg
	goto am
ao:
	ap = an
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	G = base.B2i32(i == 0)
	goto E
F:
	if G != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn4467(m, d, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = i
		k = u
		l = G
		n = f
		o = 3
		goto a
	}
	goto b
I:
	m.StepsLeft = b
	return 2
J:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16868816)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = P
		k = Q
		l = R
		n = S
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn3996(m, H, 5)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = H
		k = T
		l = U
		n = V
		o = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn147(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aq, ar, as, at, au, r, av, aw, ax, ay, az, d, c, B, W int32
	var g, aA, aB, aC, aD, aE, aF, aG, e, aH, p, aI, C, D, s, aJ int32
	var X, aK, Y, aL, aM, aN, Z, E, aO, aa, ab, I, q, f, aP, F int32
	var J, K, aQ, ac, aR, aS, ad, aT, ae, aU, t, aV, af, u, L, aW int32
	var ag, aX, aY, aZ, a0, a1, ah, a2, a3, h, ai, a4, a5, a6, a7, a8 int32
	var a9, ba, aj, bb, bc, N, bd, be, O, bf, ak, al, bg, bh, am, an int32
	var bi, bj, bk, bl, bm, bn, bo, ao, bp, bq, br, ap, bs, i, bt, G int32
	var bu, bv, bw, bx, v, w, x, y, by, bz, bA, P, Q, R, S, bB int32
	var bC, bD, H, T, U, V, bE, bF, bG, j, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, z, bN, bO, bP int32
	A = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	c = l1
	B = A
	W = A
	g = A
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	e = A
i:
	aH = m.G1
	if aH != 0 {
		goto j
	}
	p = base.B2i32(d == 0)
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	D = B
	s = p
m:
	aJ = m.G1
	if s != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	E = D
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	I = E
	q = s
	f = g
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	K = I
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	ad = K
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	u = ad
	L = q
A:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = c
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	G = L
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
b:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	v = i
	w = u
	x = G
	y = f
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bA = m.G1
	if bA == 0 {
		goto L
	}
	P = v
	Q = w
	R = x
	S = y
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	H = P
	T = Q
	U = R
	V = S
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+16))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = av
	c = az
	B = aw
	W = ax
	g = ay
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto i
j:
	p = W
	goto k
l:
	if p != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&2048 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = C
	s = base.B2i32(C&16415 != 16389)
	goto m
n:
	X = aJ
	goto o
p:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(e == Y) != 0 {
		goto T
	}
U:
	aM = m.G1
	if aM != 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aN
W:
	E = Z
	goto q
T:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = c
		k = D
		l = s
		n = g
		o = 0
		goto a
	}
	goto U
V:
	Z = D
	goto W
r:
	if E&31 != 12 {
		P = c
		Q = E
		R = s
		S = g
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aa & -2
	I = ab
	q = ab
	f = aa
	goto s
t:
	F = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17198544 {
		ad = F
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if J != 0 {
		F = J
		goto X
	}
	K = J
	goto u
v:
	m.StepsLeft = b - 1
	Fn4019(m, q, 17198544)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		j = c
		k = K
		l = q
		n = f
		o = ac
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ae = d + 20
	if f&1 == 0 {
		goto Y
	}
	t = ae
Z:
	if c&-3 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	m.StepsLeft = b
	return 2
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = aU
	goto Z
ac:
	u = t
	L = af
	goto A
aa:
	if c&3 != 0 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 5 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto ac
	}
	goto ab
B:
	ag = 0
	aX = m.G1
	if aX == 2 {
		goto ad
	}
	h = c
	ai = ag
ae:
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	aj = ag
ag:
	bb = m.G1
	if bb == 0 {
		goto ah
	}
	N = ai
ai:
	bd = m.G1
	if bd == 0 {
		goto aj
	}
	O = N
ak:
	bf = m.G1
	ak = 0
	if base.B2i32(bf == ak)|base.B2i32(aj == ak) != 0 {
		goto al
	}
	am = h
am:
	an = am
an:
	bi = m.G1
	if bi == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		j = c
		k = u
		l = L
		n = f
		o = 2
		goto a
	}
	i = ap
	goto C
ad:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = a2
	ai = a3
	goto ae
ap:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	ap = 0
	goto e
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = ba
	goto ag
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	N = base.B2i32(bc&18432 == 2048)
	goto ai
aj:
	if N != 0 {
		an = h
		goto an
	}
	m.StepsLeft = b - 1
	be = Fn6057(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn7532(m, O, h, al)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == al {
		goto ap
	}
	am = bg
	goto am
ao:
	ap = an
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	G = base.B2i32(i == 0)
	goto E
F:
	if G != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn4467(m, d, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = i
		k = u
		l = G
		n = f
		o = 3
		goto a
	}
	goto b
I:
	m.StepsLeft = b
	return 2
J:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16868816)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = P
		k = Q
		l = R
		n = S
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn3996(m, H, 5)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = H
		k = T
		l = U
		n = V
		o = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn149(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aq, ar, as, at, au, r, av, aw, ax, ay, az, d, c, B, W int32
	var g, aA, aB, aC, aD, aE, aF, aG, e, aH, p, aI, C, D, s, aJ int32
	var X, aK, Y, aL, aM, aN, Z, E, aO, aa, ab, I, q, f, aP, F int32
	var J, K, aQ, ac, aR, aS, ad, aT, ae, aU, t, aV, af, u, L, aW int32
	var ag, aX, aY, aZ, a0, a1, ah, a2, a3, h, ai, a4, a5, a6, a7, a8 int32
	var a9, ba, aj, bb, bc, N, bd, be, O, bf, ak, al, bg, bh, am, an int32
	var bi, bj, bk, bl, bm, bn, bo, ao, bp, bq, br, ap, bs, i, bt, G int32
	var bu, bv, bw, bx, v, w, x, y, by, bz, bA, P, Q, R, S, bB int32
	var bC, bD, H, T, U, V, bE, bF, bG, j, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, z, bN, bO, bP int32
	A = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	c = l1
	B = A
	W = A
	g = A
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	e = A
i:
	aH = m.G1
	if aH != 0 {
		goto j
	}
	p = base.B2i32(d == 0)
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	D = B
	s = p
m:
	aJ = m.G1
	if s != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	E = D
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	I = E
	q = s
	f = g
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	K = I
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	ad = K
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	u = ad
	L = q
A:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = c
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	G = L
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
b:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	v = i
	w = u
	x = G
	y = f
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bA = m.G1
	if bA == 0 {
		goto L
	}
	P = v
	Q = w
	R = x
	S = y
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	H = P
	T = Q
	U = R
	V = S
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+16))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = av
	c = az
	B = aw
	W = ax
	g = ay
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto i
j:
	p = W
	goto k
l:
	if p != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&2048 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = C
	s = base.B2i32(C&16415 != 16389)
	goto m
n:
	X = aJ
	goto o
p:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(e == Y) != 0 {
		goto T
	}
U:
	aM = m.G1
	if aM != 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aN
W:
	E = Z
	goto q
T:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = c
		k = D
		l = s
		n = g
		o = 0
		goto a
	}
	goto U
V:
	Z = D
	goto W
r:
	if E&31 != 12 {
		P = c
		Q = E
		R = s
		S = g
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aa & -2
	I = ab
	q = ab
	f = aa
	goto s
t:
	F = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17198544 {
		ad = F
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if J != 0 {
		F = J
		goto X
	}
	K = J
	goto u
v:
	m.StepsLeft = b - 1
	Fn4019(m, q, 17198544)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		j = c
		k = K
		l = q
		n = f
		o = ac
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ae = d + 20
	if f&1 == 0 {
		goto Y
	}
	t = ae
Z:
	if c&-3 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	m.StepsLeft = b
	return 2
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = aU
	goto Z
ac:
	u = t
	L = af
	goto A
aa:
	if c&3 != 0 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 5 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto ac
	}
	goto ab
B:
	ag = 0
	aX = m.G1
	if aX == 2 {
		goto ad
	}
	h = c
	ai = ag
ae:
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	aj = ag
ag:
	bb = m.G1
	if bb == 0 {
		goto ah
	}
	N = ai
ai:
	bd = m.G1
	if bd == 0 {
		goto aj
	}
	O = N
ak:
	bf = m.G1
	ak = 0
	if base.B2i32(bf == ak)|base.B2i32(aj == ak) != 0 {
		goto al
	}
	am = h
am:
	an = am
an:
	bi = m.G1
	if bi == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		j = c
		k = u
		l = L
		n = f
		o = 2
		goto a
	}
	i = ap
	goto C
ad:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = a2
	ai = a3
	goto ae
ap:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	ap = 0
	goto e
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = ba
	goto ag
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	N = base.B2i32(bc&18432 == 2048)
	goto ai
aj:
	if N != 0 {
		an = h
		goto an
	}
	m.StepsLeft = b - 1
	be = Fn6057(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn7532(m, O, h, al)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == al {
		goto ap
	}
	am = bg
	goto am
ao:
	ap = an
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	G = base.B2i32(i == 0)
	goto E
F:
	if G != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn4467(m, d, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = i
		k = u
		l = G
		n = f
		o = 3
		goto a
	}
	goto b
I:
	m.StepsLeft = b
	return 2
J:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16868816)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = P
		k = Q
		l = R
		n = S
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn3996(m, H, 5)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = H
		k = T
		l = U
		n = V
		o = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn151(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aq, ar, as, at, au, r, av, aw, ax, ay, az, d, c, B, W int32
	var g, aA, aB, aC, aD, aE, aF, aG, e, aH, p, aI, C, D, s, aJ int32
	var X, aK, Y, aL, aM, aN, Z, E, aO, aa, ab, I, q, f, aP, F int32
	var J, K, aQ, ac, aR, aS, ad, aT, ae, aU, t, aV, af, u, L, aW int32
	var ag, aX, aY, aZ, a0, a1, ah, a2, a3, h, ai, a4, a5, a6, a7, a8 int32
	var a9, ba, aj, bb, bc, N, bd, be, O, bf, ak, al, bg, bh, am, an int32
	var bi, bj, bk, bl, bm, bn, bo, ao, bp, bq, br, ap, bs, i, bt, G int32
	var bu, bv, bw, bx, v, w, x, y, by, bz, bA, P, Q, R, S, bB int32
	var bC, bD, H, T, U, V, bE, bF, bG, j, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, z, bN, bO, bP int32
	A = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	c = l1
	B = A
	W = A
	g = A
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	e = A
i:
	aH = m.G1
	if aH != 0 {
		goto j
	}
	p = base.B2i32(d == 0)
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	D = B
	s = p
m:
	aJ = m.G1
	if s != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	E = D
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	I = E
	q = s
	f = g
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	K = I
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	ad = K
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	u = ad
	L = q
A:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = c
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	G = L
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
b:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	v = i
	w = u
	x = G
	y = f
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bA = m.G1
	if bA == 0 {
		goto L
	}
	P = v
	Q = w
	R = x
	S = y
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	H = P
	T = Q
	U = R
	V = S
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+16))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = av
	c = az
	B = aw
	W = ax
	g = ay
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto i
j:
	p = W
	goto k
l:
	if p != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&2048 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = C
	s = base.B2i32(C&16415 != 16389)
	goto m
n:
	X = aJ
	goto o
p:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(e == Y) != 0 {
		goto T
	}
U:
	aM = m.G1
	if aM != 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aN
W:
	E = Z
	goto q
T:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = c
		k = D
		l = s
		n = g
		o = 0
		goto a
	}
	goto U
V:
	Z = D
	goto W
r:
	if E&31 != 12 {
		P = c
		Q = E
		R = s
		S = g
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aa & -2
	I = ab
	q = ab
	f = aa
	goto s
t:
	F = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17198544 {
		ad = F
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if J != 0 {
		F = J
		goto X
	}
	K = J
	goto u
v:
	m.StepsLeft = b - 1
	Fn4019(m, q, 17198544)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		j = c
		k = K
		l = q
		n = f
		o = ac
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ae = d + 20
	if f&1 == 0 {
		goto Y
	}
	t = ae
Z:
	if c&-3 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	m.StepsLeft = b
	return 2
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = aU
	goto Z
ac:
	u = t
	L = af
	goto A
aa:
	if c&3 != 0 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 5 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto ac
	}
	goto ab
B:
	ag = 0
	aX = m.G1
	if aX == 2 {
		goto ad
	}
	h = c
	ai = ag
ae:
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	aj = ag
ag:
	bb = m.G1
	if bb == 0 {
		goto ah
	}
	N = ai
ai:
	bd = m.G1
	if bd == 0 {
		goto aj
	}
	O = N
ak:
	bf = m.G1
	ak = 0
	if base.B2i32(bf == ak)|base.B2i32(aj == ak) != 0 {
		goto al
	}
	am = h
am:
	an = am
an:
	bi = m.G1
	if bi == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		j = c
		k = u
		l = L
		n = f
		o = 2
		goto a
	}
	i = ap
	goto C
ad:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = a2
	ai = a3
	goto ae
ap:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	ap = 0
	goto e
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = ba
	goto ag
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	N = base.B2i32(bc&18432 == 2048)
	goto ai
aj:
	if N != 0 {
		an = h
		goto an
	}
	m.StepsLeft = b - 1
	be = Fn6057(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn7532(m, O, h, al)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == al {
		goto ap
	}
	am = bg
	goto am
ao:
	ap = an
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i
	G = base.B2i32(i == 0)
	goto E
F:
	if G != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn4467(m, d, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = i
		k = u
		l = G
		n = f
		o = 3
		goto a
	}
	goto b
I:
	m.StepsLeft = b
	return 2
J:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16868816)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = P
		k = Q
		l = R
		n = S
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn3996(m, H, 5)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = H
		k = T
		l = U
		n = V
		o = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ao, ap, aq, ar, as, s, at, au, av, aw, ax, c, d, B, U int32
	var e, ay, az, aA, aB, aC, aD, aE, f, aF, i, aG, C, D, t, aH int32
	var V, aI, W, aJ, aK, aL, X, E, aM, Y, Z, L, F, j, aN, G int32
	var N, O, aO, aa, aP, aQ, ab, aR, ac, aS, ad, aT, aU, P, ae, af int32
	var g, u, aV, aW, h, H, aX, aY, aZ, a0, I, a1, Q, ag, ah, ai int32
	var R, J, a2, aj, S, a3, a4, K, a5, a6, a7, k, v, w, x, y int32
	var a8, a9, ba, T, ak, al, am, an, bb, bc, bd, l, n, o, p, q int32
	var r, be, bf, bg, bh, bi, bj, z, bk, bl, bm int32
	A = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	c = l0
	d = l1
	B = A
	U = A
	e = A
f:
	ay = m.G1
	if ay == 2 {
		goto g
	}
	f = A
h:
	aF = m.G1
	if aF != 0 {
		goto i
	}
	i = base.B2i32(c == 0)
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	D = B
	t = i
l:
	aH = m.G1
	if t != 0 {
		goto m
	}
	V = 1
n:
	if V != 0 {
		goto o
	}
	E = D
p:
	aM = m.G1
	if aM == 0 {
		goto q
	}
	L = E
	F = t
	j = e
r:
	aN = m.G1
	if aN == 0 {
		goto s
	}
	O = L
t:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	aQ = m.G1
	if aQ == 0 {
		goto w
	}
	ab = O
x:
	aR = m.G1
	if aR == 0 {
		goto y
	}
	g = ab
	u = F
z:
	aV = m.G1
	if aV == 0 {
		goto A
	}
	H = d
B:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
	I = H
F:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
	ah = c
	ai = I
H:
	R = ah
	J = ai
d:
	a2 = m.G1
	if a2 == 0 {
		goto I
	}
	aj = R
	S = J
J:
	a3 = m.G1
	if a3 == 0 {
		goto K
	}
	K = aj
L:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	a7 = m.G1
	if a7 == 0 {
		goto O
	}
	k = K
	v = S
	w = g
	x = u
	y = j
b:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	ba = m.G1
	if ba == 0 {
		goto R
	}
	T = k
	ak = v
	al = w
	am = x
	an = y
S:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
U:
	bd = m.G1
	if bd == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int32)(unsafe.Add(a, uint32(s)+4))
	av = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c = at
	d = au
	B = av
	U = aw
	e = ax
	goto f
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = r
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = q
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	m.StepsLeft = b
	return 0
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	f = aE
	goto h
i:
	i = U
	goto j
k:
	if i != 0 {
		k = c
		v = d
		w = B
		x = i
		y = e
		goto b
	}
	if c&3 != 0 {
		k = c
		v = d
		w = B
		x = i
		y = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&2048 != 0 {
		k = c
		v = d
		w = C
		x = i
		y = e
		goto b
	}
	D = C
	t = base.B2i32(C&16415 != 16389)
	goto l
m:
	V = aH
	goto n
o:
	aI = m.G1
	W = 0
	if base.B2i32(aI == W)|base.B2i32(f == W) != 0 {
		goto W
	}
X:
	aK = m.G1
	if aK != 0 {
		goto Y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	X = aL
Z:
	E = X
	goto p
W:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		l = c
		n = d
		o = D
		p = t
		q = e
		r = 0
		goto a
	}
	goto X
Y:
	X = D
	goto Z
q:
	if E&31 != 12 {
		T = c
		ak = d
		al = E
		am = t
		an = e
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y & -2
	L = Z
	F = Z
	j = Y
	goto r
s:
	G = L
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 17198544 {
		ab = G
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if N != 0 {
		G = N
		goto aa
	}
	O = N
	goto t
u:
	m.StepsLeft = b - 1
	Fn4019(m, F, 17198544)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aP = m.G1
	if aP == aa {
		l = c
		n = d
		o = O
		p = F
		q = j
		r = aa
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ac = c + 20
	if j&1 == 0 {
		goto ab
	}
	ad = ac
ac:
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aT&31 != 12 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	P = aU & -2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 18074496 {
		af = 6
		goto ae
	}
	ae = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if ae != 0 {
		P = ae
		goto ad
	}
c:
	af = 0
ae:
	g = ad
	u = af
	goto z
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = aS
	goto ac
A:
	if u == 0 {
		goto af
	}
	h = d
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = h
	if h == 0 {
		R = c
		J = h
		goto d
	}
	if h&3 != 0 {
		R = c
		J = h
		goto d
	}
	H = h
	goto B
af:
	if d != 6 {
		I = d
		goto F
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	h = aW
	goto ag
C:
	m.StepsLeft = b - 1
	Fn4467(m, c, H)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		l = c
		n = H
		o = g
		p = u
		q = j
		r = 2
		goto a
	}
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	m.StepsLeft = b
	return a0
G:
	Q = I & -3
	if Q != 0 {
		aj = Q
		S = I
		goto J
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ag
	ah = Q
	ai = ag
	goto H
I:
	m.StepsLeft = b
	return J
K:
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	K = a4
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16907568, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		l = K
		n = S
		o = g
		p = u
		q = j
		r = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn4103(m, k)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		l = k
		n = v
		o = w
		p = x
		q = y
		r = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn4020(m, T, 16868816)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		l = T
		n = ak
		o = al
		p = am
		q = an
		r = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var d, i, G, g, ai, l, n, o, p, aP, aQ, aR, aS, aT, aU, aV int32
	var t, aW, aX, H, b, I, aY, aZ, aj, ak, al, q, u, v, r, a0 int32
	var J, am, a1, an, a2, a3, a4, ao, a5, w, ap, K, L, N, aq, ar int32
	var a6, as, x, y, O, P, Q, a7, R, a8, a9, ba, bb, bc, j, bd int32
	var be, bf, bg, bh, bi, S, T, U, z, at, au, bj, bk, bl, bm, bn int32
	var bo, bp, av, bq, br, V, aw, W, X, bs, ax, bt, bu, ay, bv, bw int32
	var bx, by, bz, bA, bB, k, bC, bD, bE, az, aA, bF, Y, bG, s, A int32
	var B, C, D, E, F, bH, bI, bJ, Z, aa, ab, ac, ad, ae, af, ag int32
	var bK, bL, bM, bN, bO, bP, f, bQ, bR, bS int32
	var ah int64
	h = 0
	aB = m.G1
	if aB == 2 {
		goto d
	}
	d = l0
	i = l1
	G = l2
	g = l3
	ai = h
	l = h
	n = h
	o = h
	p = h
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	t = h
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	b = ai
	I = h
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	al = I
	q = l
	u = n
	v = o
	r = p
k:
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
m:
	a1 = m.G1
	an = 0
	if base.B2i32(a1 == an)|base.B2i32(t == an) != 0 {
		goto n
	}
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	x = d
	y = i
	O = g
	P = u
	Q = v
s:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(t == 1) != 0 {
		goto t
	}
	Y = x
u:
	bG = m.G1
	if bG == 0 {
		goto v
	}
	s = Y
	A = y
	B = O
	C = q
	D = P
	E = Q
	F = r
a:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(t == 2) != 0 {
		goto w
	}
x:
	bJ = m.G1
	if bJ == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 36
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	d = aG
	i = aH
	G = aI
	g = aJ
	ai = aK
	l = aO
	n = aL
	o = aM
	p = aN
	goto e
b:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ag
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ac
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 36
	m.StepsLeft = c
	return 0
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	t = aV
	goto g
h:
	aX = m.G0
	H = aX - 592
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+588)) = d
	b = H
	I = base.B2i32(d == 0)
	goto i
j:
	if I != 0 {
		s = d
		A = i
		B = g
		C = l
		D = n
		E = o
		F = p
		goto a
	}
	if d&3 != 0 {
		s = d
		A = i
		B = g
		C = l
		D = n
		E = o
		F = p
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aZ&31 != 12 {
		s = d
		A = i
		B = g
		C = l
		D = n
		E = o
		F = p
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = aj & -2
	al = ak
	q = ak
	u = aj
	v = b + 60
	r = b + 52
	goto k
l:
	J = al
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if J == 17198544 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if am != 0 {
		J = am
		goto z
	}
	goto m
n:
	m.StepsLeft = c - 1
	Fn4019(m, q, 17198544)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		Z = d
		aa = i
		ab = g
		ac = q
		ad = u
		ae = v
		af = r
		ag = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ao = d + 20
	if u&1 == 0 {
		goto A
	}
	w = ao
B:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ap = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if g&-3 == 0 {
		goto C
	}
	K = g
	L = 16383
	N = v
D:
	*(*int32)(unsafe.Add(a, uint32(N))) = K
	if ap != 0 {
		goto E
	}
	aq = L
F:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	as = b + 12
	x = as
	y = as
	O = K
	P = L
	Q = N
	goto s
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	w = a5
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b - -64
	K = 512
	L = 1024
	N = r
	goto D
E:
	aq = ap
	goto F
t:
	R = 0
	a8 = m.G1
	if a8 == 2 {
		goto G
	}
	S = 141
	T = x
	U = 142
	z = y
	at = R
	au = R
H:
	bj = m.G1
	if bj == 2 {
		goto I
	}
	av = R
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	W = at
	X = au
L:
	bs = m.G1
	ax = 0
	if base.B2i32(bs == ax)|base.B2i32(av == ax) != 0 {
		goto M
	}
	ay = z
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = 1
	bF = m.G1
	if bF == aA {
		Z = x
		aa = y
		ab = O
		ac = q
		ad = P
		ae = Q
		af = r
		ag = aA
		goto b
	}
	Y = az
	goto u
G:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+20))
	S = bd
	T = be
	U = bf
	z = bg
	at = bi
	au = bh
	goto H
P:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = W
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 24
	az = 0
	goto c
I:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	av = bp
	goto J
K:
	br = m.G0
	V = br - 16
	m.G0 = V
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aw
	W = aw
	X = V
	goto L
M:
	m.StepsLeft = c - 1
	bt = Fn4149(m, W, S, T, U, z)
	a = m.M
	c = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto P
	}
	ay = bt
	goto N
O:
	m.G0 = X + 16
	az = ay
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 588
	m.G0 = b + 592
	m.StepsLeft = c
	return Y
w:
	m.StepsLeft = c - 1
	Fn4020(m, s, 16868816)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		Z = s
		aa = A
		ab = B
		ac = C
		ad = D
		ae = E
		af = F
		ag = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bp, bq, br, bs, bt, t, bu, bv, bw, bx, by, E, av, u, aw int32
	var v, bz, bA, bB, bC, bD, bE, bF, f, bG, bH, ax, d, i, bI, F int32
	var bJ, ay, az, aA, bK, bL, w, bM, aB, x, aC, aD, bN, G, H, I int32
	var g, ab, bO, J, bP, bQ, bR, bS, bT, K, bU, bV, bW, bX, L, ac int32
	var aE, aF, bY, bZ, b0, b1, b2, b3, b4, aG, b5, b6, b7, ad, ae, b8 int32
	var aH, b9, ca, aI, cb, cc, cd, ce, cf, cg, ch, N, ci, cj, ck, aJ int32
	var aK, cl, y, cm, aL, cn, co, aM, cp, cq, cr, aN, c, af, O, cs int32
	var ag, ct, cu, cv, cw, cx, j, cy, cz, cA, cB, cC, cD, h, P, ah int32
	var Q, aO, aP, cE, cF, cG, cH, cI, cJ, cK, aQ, cL, cM, aR, R, e int32
	var cN, aS, aT, cO, aU, ai, aj, ak, cP, aV, cQ, cR, al, cS, cT, cU int32
	var am, cV, cW, cX, cY, cZ, c0, c1, k, c2, c3, c4, aW, c5, aX, c6 int32
	var c7, S, c8, T, c9, aY, U, da, an, l, aZ, a0, a1, a2, ao, a3 int32
	var a4, a5, ap, a6, a7, db, z, aq, dc, dd, A, B, de, a8, df, dg int32
	var dh, di, V, dj, W, dk, a9, X, dl, ar, n, ba, bb, bc, bd, as int32
	var be, bf, bg, at, bh, bi, dm, C, bj, Y, Z, dn, do, dp, bk, dq int32
	var dr, au, bl, bm, bn, ds, bo, dt, du, o, p, q, r, s, dv, dw int32
	var dx, dy, dz, dA, D, dB, dC, dD int32
	aa = 0
	bp = m.G1
	if bp == 2 {
		goto j
	}
	E = l0
	av = l1
	u = l2
	aw = aa
	v = aa
k:
	bz = m.G1
	if bz == 2 {
		goto l
	}
	f = aa
m:
	bG = m.G1
	if bG == 0 {
		goto n
	}
	d = av
	i = aw
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	F = E
q:
	bJ = m.G1
	ay = 0
	if base.B2i32(bJ == ay)|base.B2i32(f == ay) != 0 {
		goto r
	}
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
	I = F
	g = u
	ab = i
u:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	y = I
w:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	c = y
	af = ab
	O = v
y:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	aX = af
A:
	c6 = m.G1
	if c6 == 0 {
		goto B
	}
	A = aX
	B = O
C:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	dg = m.G1
	if dg == 0 {
		goto F
	}
	Y = c
	Z = g
G:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	bk = Y
I:
	dq = m.G1
	if dq == 0 {
		goto J
	}
	au = bk
	bl = Z
	bm = A
	bn = B
K:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	du = m.G1
	if du == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 20
	bt = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+16))
	by = *(*int32)(unsafe.Add(a, uint32(t)+4))
	E = bu
	av = by
	u = bv
	aw = bw
	v = bx
	goto k
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = s
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = r
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 20
	m.StepsLeft = b
	return 0
l:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	f = bF
	goto m
n:
	bH = m.G0
	ax = bH - 32
	m.G0 = ax
	d = ax
	i = base.B2i32(2 <= uint32(E))
	goto o
p:
	if i != 0 {
		au = E
		bl = u
		bm = i
		bn = v
		goto K
	}
	F = d + 24
	goto q
r:
	az = 0
	aA = 1
	m.StepsLeft = b - 1
	Fn520(m, F, u, az, aA)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == aA {
		o = F
		p = u
		q = i
		r = v
		s = az
		goto a
	}
	goto s
t:
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	bM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bM
	if w == 0 {
		goto O
	}
	aB = 82
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+12)))
	switch x {
	case 0, 3:
		G = aB
		H = x
		goto f
	case 1, 2:
		aD = x
		goto P
	default:
	}
	aC = base.B2i32(x == 65533)
	if x == 65533 {
		G = aB
		H = aC
		goto f
	}
	aD = aC
P:
	bN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	G = bN*9 + 75
	H = aD
f:
	I = G
	g = w
	ab = H
	goto u
O:
	G = 74
	H = i
	goto f
v:
	J = 0
	bP = m.G1
	if bP == 2 {
		goto Q
	}
	L = J
	ac = I
	aE = J
	aF = J
R:
	bY = m.G1
	if bY == 2 {
		goto S
	}
	aG = J
T:
	b5 = m.G1
	if b5 == 0 {
		goto U
	}
	ad = aE
	ae = aF
V:
	b8 = m.G1
	aH = 0
	if base.B2i32(b8 == aH)|base.B2i32(aG == aH) != 0 {
		goto W
	}
	aI = L
X:
	cb = m.G1
	if cb == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = 1
	cl = m.G1
	if cl == aK {
		o = I
		p = g
		q = ab
		r = v
		s = aK
		goto a
	}
	y = aJ
	goto w
Q:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 16
	bT = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	bV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = bU
	ac = bV
	aE = bX
	aF = bW
	goto R
Z:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ad
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	aJ = 0
	goto g
S:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aG = b4
	goto T
U:
	b6 = *(*int32)(unsafe.Add(a, _consts[3]))
	b7 = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = b7
	ae = b6
	goto V
W:
	m.StepsLeft = b - 1
	b9 = Fn7527(m, ad, L, ac, ae)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto Z
	}
	aI = b9
	goto X
Y:
	aJ = aI
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	aL = y + 16
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if cn&32 != 0 {
		goto aa
	}
	aM = aL
ab:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = cr * 9
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	c = aM
	af = aN
	O = cq
	goto y
aa:
	co = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = co
	goto ab
z:
	ag = 0
	ct = m.G1
	if ct == 2 {
		goto ac
	}
	h = c
	P = O
	ah = 16943448
	Q = d
	aO = ag
	aP = ag
ad:
	cE = m.G1
	if cE == 2 {
		goto ae
	}
	aQ = ag
af:
	cL = m.G1
	if cL == 0 {
		goto ag
	}
	R = aO
	e = aP
ah:
	cN = m.G1
	if cN == 0 {
		goto ai
	}
	aj = P
	ak = R
aj:
	cP = m.G1
	aV = 0
	if base.B2i32(cP == aV)|base.B2i32(aQ == aV) != 0 {
		goto ak
	}
	al = ak
al:
	cS = m.G1
	if cS == 0 {
		goto am
	}
an:
	am = al
h:
	cV = m.G1
	if cV == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c5 = m.G1
	if c5 == 1 {
		o = c
		p = g
		q = af
		r = O
		s = 2
		goto a
	}
	aX = aW
	goto A
ac:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 24
	cx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	cz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	h = cy
	P = cz
	ah = cA
	Q = cB
	aO = cD
	aP = cC
	goto ad
ap:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ak
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	aW = 0
	goto i
ae:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aQ = cK
	goto af
ag:
	cM = m.G0
	aR = cM - 32
	m.G0 = aR
	R = base.B2i32(h == 0)
	e = aR
	goto ah
ai:
	if R == 0 {
		goto aq
	}
	aT = R
ar:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	cO = 520
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 4155
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aU
	if h != 0 {
		goto as
	}
	ai = aU
at:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	aj = e + 4
	ak = aT
	goto aj
aq:
	aS = -1
	if P <= 0 {
		am = aS
		goto h
	}
	aT = aS
	goto ar
as:
	ai = P - 1
	goto at
ak:
	m.StepsLeft = b - 1
	cQ = Fn7443(m, aj, ah, Q)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto ap
	}
	al = cQ
	goto al
am:
	if h == 0 {
		am = al
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(cU)
	goto an
ao:
	m.G0 = e + 32
	aW = am
	goto i
B:
	if c&3 == 0 {
		l = c
		goto b
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if c7 == 0 {
		goto au
	}
	S = c + 1
	if S&3 == 0 {
		l = S
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if c8 == 0 {
		z = S
		goto c
	}
	T = c + 2
	if T&3 == 0 {
		l = T
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if c9 == 0 {
		z = T
		goto c
	}
	aY = 3
	U = c + aY
	if U&aY == 0 {
		l = U
		goto b
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if da == 0 {
		z = U
		goto c
	}
	an = c + 4
	if an&3 != 0 {
		z = an
		goto c
	}
	l = an
b:
	aZ = l - 5
	a0 = l - 4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 4
	a2 = aZ + a1
	ao = a0 + a1
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a4 = -2139062144
	if (16843008-a3|a3)&a4 == a4 {
		aZ = a2
		a0 = ao
		goto av
	}
	a5 = a2
	ap = ao
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 1
	a7 = a5 + a6
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if db != 0 {
		a5 = a7
		ap = ap + a6
		goto aw
	}
	z = a7
c:
	aq = z - c
ax:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	A = dd - aq
	B = aq + c
	goto C
au:
	aq = 0
	goto ax
D:
	a8 = 0
	m.StepsLeft = b - 1
	Fn526(m, g, B, A, a8, a8)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		o = c
		p = g
		q = A
		r = B
		s = 3
		goto a
	}
	goto E
F:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c&3 == 0 {
		n = c
		goto d
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if di == 0 {
		goto ay
	}
	V = c + 1
	if V&3 == 0 {
		n = V
		goto d
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dj == 0 {
		C = V
		goto e
	}
	W = c + 2
	if W&3 == 0 {
		n = W
		goto d
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dk == 0 {
		C = W
		goto e
	}
	a9 = 3
	X = c + a9
	if X&a9 == 0 {
		n = X
		goto d
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if dl == 0 {
		C = X
		goto e
	}
	ar = c + 4
	if ar&3 != 0 {
		C = ar
		goto e
	}
	n = ar
d:
	ba = n - 5
	bb = n - 4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = 4
	bd = ba + bc
	as = bb + bc
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	bf = -2139062144
	if (16843008-be|be)&bf == bf {
		ba = bd
		bb = as
		goto az
	}
	bg = bd
	at = as
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 1
	bi = bg + bh
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if dm != 0 {
		bg = bi
		at = at + bh
		goto aA
	}
	C = bi
e:
	bj = C - c
aB:
	Y = bj
	Z = dh
	goto G
ay:
	bj = 0
	goto aB
H:
	m.StepsLeft = b - 1
	do = Fn7528(m, Z, Y)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		o = Y
		p = Z
		q = A
		r = B
		s = 4
		goto a
	}
	bk = do
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 16
	dr = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.G0 = d + 32
	m.StepsLeft = b
	return dr
L:
	bo = 1
	m.StepsLeft = b - 1
	Fn8601(m, au, 0, bo)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bo {
		o = au
		p = bl
		q = bm
		r = bn
		s = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bp, bq, br, bs, bt, p, bu, bv, bw, bx, by, R, c, f, ax int32
	var ay, bz, bA, bB, bC, bD, bE, bF, g, bG, bH, i, az, bI, aA, w int32
	var d, S, bJ, aB, aC, bK, bL, bM, bN, bO, x, bP, bQ, bR, bS, T int32
	var U, q, aD, bT, bU, bV, bW, bX, bY, bZ, aE, b0, b1, V, W, b2 int32
	var aF, b3, b4, aG, b5, b6, b7, b8, b9, ca, cb, y, cc, cd, ce, aH int32
	var cf, aI, cg, aJ, z, h, ch, A, ci, aK, cj, ck, cl, cm, cn, B int32
	var co, cp, cq, cr, X, Y, r, aL, cs, ct, cu, cv, cw, cx, cy, aM int32
	var cz, cA, Z, aa, cB, aN, cC, cD, aO, cE, cF, cG, cH, cI, cJ, cK int32
	var C, cL, cM, cN, aP, aQ, cO, ab, cP, aR, cQ, cR, D, cS, aS, cT int32
	var cU, cV, cW, cX, E, cY, cZ, c0, c1, ac, ad, s, aT, c2, c3, c4 int32
	var c5, c6, c7, c8, aU, c9, da, ae, af, db, aV, dc, dd, aW, de, df int32
	var dg, dh, di, dj, dk, F, dl, dm, dn, aX, do, aY, aZ, dp, a0, dq int32
	var a1, G, dr, a2, ds, dt, du, dv, dw, H, dx, dy, dz, dA, ag, ah int32
	var t, a3, dB, dC, dD, dE, dF, dG, dH, a4, dI, dJ, ai, aj, dK, a5 int32
	var dL, dM, a6, dN, dO, dP, dQ, dR, dS, dT, I, dU, dV, dW, a7, dX int32
	var a8, dY, a9, J, e, dZ, u, d0, ak, d1, d2, ba, K, d3, al, bb int32
	var d4, d5, am, bc, d6, d7, an, bd, d8, d9, be, L, ea, ao, j, ap int32
	var bf, eb, ec, bg, aq, ar, as, ed, bh, ee, ef, eg, eh, ei, N, ej int32
	var ek, el, em, at, au, O, bi, en, eo, ep, eq, er, es, et, bj, eu int32
	var ev, av, aw, ew, bk, ex, ey, ez, eA, eB, eC, eD, eE, eF, P, eG int32
	var eH, eI, eJ, bl, bm, bn, eK, bo, eL, eM, eN, k, l, n, o, eO int32
	var eP, eQ, eR, eS, eT, v, eU, eV, eW int32
	_, _ = ex, eL
	Q = 0
	bp = m.G1
	if bp == 2 {
		goto k
	}
	R = l0
	c = l1
	f = l2
	ax = Q
	ay = Q
l:
	bz = m.G1
	if bz == 2 {
		goto m
	}
	g = Q
n:
	bG = m.G1
	if bG == 0 {
		goto o
	}
	w = R
	d = ax
	S = ay
p:
	bJ = m.G1
	aB = 0
	if base.B2i32(bJ == aB)|base.B2i32(g == aB) != 0 {
		goto q
	}
	aI = w
r:
	cg = m.G1
	if cg == 0 {
		goto s
	}
	z = aI
	h = S
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	A = z
v:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	ab = A
x:
	cP = m.G1
	if cP == 0 {
		aZ = ab
		goto y
	}
	aR = ab
z:
	cQ = m.G1
	if cQ == 0 {
		goto A
	}
	D = aR
B:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	aY = D
D:
	aZ = aY
y:
	dp = m.G1
	if dp == 0 {
		goto E
	}
	G = aZ
F:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	a8 = G
H:
	dY = m.G1
	if dY == 0 {
		goto I
	}
	J = a8
	e = c
J:
	dZ = m.G1
	if dZ == 0 {
		goto K
	}
	aq = J
	ar = e
	as = h
L:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	bl = aq
	bm = ar
	bn = as
O:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	eN = m.G1
	if eN == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 20
	bt = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	by = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = bu
	c = by
	f = bv
	ax = bw
	ay = bx
	goto l
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = o
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 20
	m.StepsLeft = b
	return 0
m:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	g = bF
	goto n
o:
	bH = m.G0
	i = bH - 80
	m.G0 = i
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = bI
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = R
	if az != 0 {
		goto S
	}
	aA = 16904084
T:
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = aA
	w = i - -64
	d = i
	S = az
	goto p
S:
	aA = 16866322
	goto T
q:
	aC = 0
	bK = m.G1
	if bK == 2 {
		goto U
	}
	T = f
	U = 16994158
	q = w
	aD = aC
V:
	bT = m.G1
	if bT == 2 {
		goto W
	}
	aE = aC
X:
	b0 = m.G1
	if b0 == 0 {
		goto Y
	}
	W = aD
Z:
	b2 = m.G1
	aF = 0
	if base.B2i32(b2 == aF)|base.B2i32(aE == aF) != 0 {
		goto aa
	}
	aG = q
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cf = m.G1
	if cf == 1 {
		k = w
		l = c
		n = S
		o = 0
		goto a
	}
	aI = aH
	goto r
U:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	T = bP
	U = bQ
	q = bR
	aD = bS
	goto V
ad:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = T
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = W
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	aH = 0
	goto c
W:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aE = bZ
	goto X
Y:
	b1 = m.G0
	V = b1 - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	W = V
	goto Z
aa:
	m.StepsLeft = b - 1
	b3 = Fn9677(m, T, U, q)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ad
	}
	aG = b3
	goto ab
ac:
	m.G0 = W + 16
	aH = aG
	goto c
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = aJ
	h = base.B2i32(aJ == 0)
	goto t
u:
	if h != 0 {
		aR = z
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = z
	A = d + 48
	goto v
w:
	aK = 0
	cj = m.G1
	if cj == 2 {
		goto ae
	}
	X = f
	Y = 16818989
	r = A
	aL = aK
af:
	cs = m.G1
	if cs == 2 {
		goto ag
	}
	aM = aK
ah:
	cz = m.G1
	if cz == 0 {
		goto ai
	}
	aa = aL
aj:
	cB = m.G1
	aN = 0
	if base.B2i32(cB == aN)|base.B2i32(aM == aN) != 0 {
		goto ak
	}
	aO = r
al:
	cE = m.G1
	if cE == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aQ = 1
	cO = m.G1
	if cO == aQ {
		k = A
		l = c
		n = h
		o = aQ
		goto a
	}
	ab = aP
	goto x
ae:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 16
	cn = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	cp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	X = co
	Y = cp
	r = cq
	aL = cr
	goto af
an:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aa
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 16
	aP = 0
	goto d
ag:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aM = cy
	goto ah
ai:
	cA = m.G0
	Z = cA - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = r
	aa = Z
	goto aj
ak:
	m.StepsLeft = b - 1
	cC = Fn9677(m, X, Y, r)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto an
	}
	aO = cC
	goto al
am:
	m.G0 = aa + 16
	aP = aO
	goto d
A:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cR
	D = d + 32
	goto B
C:
	aS = 0
	cT = m.G1
	if cT == 2 {
		goto ao
	}
	ac = f
	ad = 16835341
	s = D
	aT = aS
ap:
	c2 = m.G1
	if c2 == 2 {
		goto aq
	}
	aU = aS
ar:
	c9 = m.G1
	if c9 == 0 {
		goto as
	}
	af = aT
at:
	db = m.G1
	aV = 0
	if base.B2i32(db == aV)|base.B2i32(aU == aV) != 0 {
		goto au
	}
	aW = s
av:
	de = m.G1
	if de == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	do = m.G1
	if do == 1 {
		k = D
		l = c
		n = h
		o = 2
		goto a
	}
	aY = aX
	goto D
ao:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(E)))
	cZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ac = cY
	ad = cZ
	s = c0
	aT = c1
	goto ap
ax:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = af
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	aX = 0
	goto e
aq:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aU = c8
	goto ar
as:
	da = m.G0
	ae = da - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = s
	af = ae
	goto at
au:
	m.StepsLeft = b - 1
	dc = Fn9677(m, ac, ad, s)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto ax
	}
	aW = dc
	goto av
aw:
	m.G0 = af + 16
	aX = aW
	goto e
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dq
	if a0 != 0 {
		goto ay
	}
	a1 = 17013876
az:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a1
	G = d + 16
	goto F
ay:
	a1 = a0
	goto az
G:
	a2 = 0
	ds = m.G1
	if ds == 2 {
		goto aA
	}
	ag = f
	ah = 16784381
	t = G
	a3 = a2
aB:
	dB = m.G1
	if dB == 2 {
		goto aC
	}
	a4 = a2
aD:
	dI = m.G1
	if dI == 0 {
		goto aE
	}
	aj = a3
aF:
	dK = m.G1
	a5 = 0
	if base.B2i32(dK == a5)|base.B2i32(a4 == a5) != 0 {
		goto aG
	}
	a6 = t
aH:
	dN = m.G1
	if dN == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dX = m.G1
	if dX == 1 {
		k = G
		l = c
		n = h
		o = 3
		goto a
	}
	a8 = a7
	goto H
aA:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	dy = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ag = dx
	ah = dy
	t = dz
	a3 = dA
	goto aB
aJ:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aj
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 16
	a7 = 0
	goto f
aC:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	a4 = dH
	goto aD
aE:
	dJ = m.G0
	ai = dJ - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = t
	aj = ai
	goto aF
aG:
	m.StepsLeft = b - 1
	dL = Fn9677(m, ag, ah, t)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aJ
	}
	a6 = dL
	goto aH
aI:
	m.G0 = aj + 16
	a7 = a6
	goto f
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = base.B2i32(a9 == 2)
	e = a9
	goto J
K:
	if J != 0 {
		bl = J
		bm = e
		bn = h
		goto O
	}
	u = 0
	d0 = m.G0
	ak = d0 - 16
	if e == u {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d1&31 != 20 {
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	j = d2
g:
	ap = j + 16
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if eb&32 != 0 {
		goto aK
	}
	bg = ap
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	aq = ap
	ar = j
	as = bf
	goto L
b:
	if 44799 < uint32(e) {
		goto aM
	}
	ba = 8
aN:
	K = int32(uint32(e) >> (uint(ba) % 32))
	if K == 0 {
		ao = u
		goto h
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(d3) <= uint32(K) {
		ao = u
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	bb = al + 20
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(al+16))))
	if d4&1 == 0 {
		goto aO
	}
	am = bb
aP:
	bc = int32(uint32(K) >> 9)
	d6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(d6) <= uint32(bc) {
		L = u
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = *(*int32)(unsafe.Add(a, uint32(d7+bc<<2)))
	if an == 0 {
		L = u
		goto i
	}
	bd = an + 20
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(an+16))))
	if d8&1 != 0 {
		goto aQ
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = d9
aR:
	L = be + K&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ak + 12
	if L == 0 {
		goto aS
	}
	ea = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ao = ea
h:
	j = ao
	goto g
aM:
	ba = 12
	goto aN
aO:
	d5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	am = d5
	goto aP
aQ:
	be = bd
	goto aR
aS:
	j = 0
	goto g
aK:
	ec = *(*int32)(unsafe.Add(a, uint32(ap)))
	bg = ec
	goto aL
M:
	bh = 0
	ee = m.G1
	if ee == 2 {
		goto aT
	}
	at = f
	au = 16962326
	O = d
	bi = bh
aU:
	en = m.G1
	if en == 2 {
		goto aV
	}
	bj = bh
aW:
	eu = m.G1
	if eu == 0 {
		goto aX
	}
	aw = bi
aY:
	ew = m.G1
	bk = 0
	if base.B2i32(ew == bk)|base.B2i32(bj == bk) != 0 {
		goto aZ
	}
a0:
	ez = m.G1
	if ez == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eJ = m.G1
	if eJ == 1 {
		k = aq
		l = ar
		n = as
		o = 4
		goto a
	}
	goto N
aT:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(N)))
	ek = *(*int32)(unsafe.Add(a, uint32(N)+4))
	el = *(*int32)(unsafe.Add(a, uint32(N)+8))
	em = *(*int32)(unsafe.Add(a, uint32(N)+12))
	at = ej
	au = ek
	O = el
	bi = em
	goto aU
a2:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(P))) = at
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aw
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 16
	goto j
aV:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bj = et
	goto aW
aX:
	ev = m.G0
	av = ev - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = O
	aw = av
	goto aY
aZ:
	m.StepsLeft = b - 1
	ex = Fn9677(m, at, au, O)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		goto a2
	}
	goto a0
a1:
	m.G0 = aw + 16
	goto j
P:
	bo = 1
	m.StepsLeft = b - 1
	eL = Fn9814(m, 17013113, 2, bo, f)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == bo {
		k = bl
		l = bm
		n = bn
		o = 5
		goto a
	}
	goto Q
R:
	m.G0 = d + 80
	m.StepsLeft = b
	return 0
}
func Fn880(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, at, au, av, aw, ax, c, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, p, d, J, K, L, N, O, P, Q, R, aI, aJ, aK, aL, aM int32
	var aN, aO, u, aP, S, v, w, aQ, aR, T, U, V, W, X, Y, Z int32
	var g, k, h, l, aa, x, aS, aT, aU, i, q, aV, ab, y, aW, ac int32
	var aX, aY, z, aZ, a0, a1, a2, ad, a3, A, a4, a5, r, a6, a7, ae int32
	var af, ag, ah, ai, aj, a8, B, n, j, C, D, o, ak, E, F, G int32
	var al, H, am, an, s, a9, t, ao, ba, ap, I, aq, bb, ar, as, bc int32
	var bd, be, bf, bg, bh, e, bi, bj, bk int32
	f = 0
	at = m.G1
	if at == 2 {
		goto e
	}
	p = l0
	d = l1
	J = f
	K = f
	L = f
	N = f
	O = f
	P = f
	Q = f
	R = f
f:
	aI = m.G1
	if aI == 2 {
		goto g
	}
	u = f
h:
	aP = m.G1
	if aP == 0 {
		goto i
	}
	v = K
	w = R
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	V = v
	W = L
	X = N
	Y = O
l:
	Z = J
	g = V
	k = W
	h = X
	l = Y
	aa = P
	x = Q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = m.G1
	if aS == 0 {
		goto n
	}
	i = Z
	q = aa
o:
	aV = m.G1
	if q != 0 {
		goto p
	}
	ab = 1
q:
	y = 0
	aW = m.G1
	if base.B2i32(aW == y)|base.B2i32(u == y) != 0 {
		goto r
	}
	ac = y
s:
	if ac != 0 {
		goto t
	}
	z = q
u:
	aZ = m.G1
	if aZ|l == 0 {
		goto v
	}
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
	A = i
x:
	a4 = m.G1
	if a4 != 0 {
		goto y
	}
	if A == 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	r = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = r
	if r == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = a5
	ae = r
	af = 1
B:
	ag = ae
	ah = l
	ai = x
	aj = af
C:
	a8 = m.G1
	if a8 == 0 {
		goto D
	}
a:
	bb = m.G1
	if bb == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 40
	ax = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = ay
	d = aH
	J = aA
	K = az
	L = aB
	N = aC
	O = aD
	P = aE
	Q = aF
	R = aG
	goto f
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = as
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = w
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 40
	m.StepsLeft = b
	return 0
g:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	u = aO
	goto h
i:
	S = *(*int32)(unsafe.Add(a, uint32(p)+116))
	v = base.B2i32(S <= 0)
	w = S
	goto j
k:
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR&32512 == 11008 {
		goto G
	}
	U = d
H:
	V = d
	W = U
	X = d
	Y = 0
	goto l
F:
	m.StepsLeft = b
	return 0
G:
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if T == 0 {
		goto a
	}
	U = T
	goto H
n:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+24))
	i = aU
	q = base.B2i32(aT&128 == 0)
	goto o
p:
	ab = aV
	goto q
r:
	ac = ab
	goto s
t:
	m.StepsLeft = b - 1
	aX = Fn902(m, i, w)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		ar = q
		as = 0
		goto b
	}
	z = aX
	goto u
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = g
	ah = i
	ai = a0
	aj = 0
	goto C
w:
	m.StepsLeft = b - 1
	a2 = Fn901(m, p, l, i)
	a = m.M
	b = m.StepsLeft
	ad = 1
	a3 = m.G1
	if a3 == ad {
		ar = z
		as = ad
		goto b
	}
	A = a2
	goto x
y:
	ae = g
	af = A
	goto B
z:
	m.StepsLeft = b
	return 0
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a6&32512 != 16384 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a7&-32513 | 16128
	m.StepsLeft = b
	return d
D:
	n = aj
	C = ag
	o = k
	E = h
	G = ah
	H = ai
	B = n
	j = C
	D = o
	ak = E
	F = G
	al = H
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto I
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = base.B2i32(s&32512 != 11008)
	if s&32512 != 11008 {
		ap = a9
		I = D
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if t == 0 {
		aq = F
		goto J
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	ba = base.B2i32(uint32(int32(uint32(ao)>>8)&127-63) <= 1)
	if uint32(int32(uint32(ao)>>8)&127-63) <= 1 {
		ap = ba
		I = t
		goto d
	}
	aq = 0
J:
	n = 0
	o = t
	G = aq
	H = s
	B = n
	D = o
	F = G
	al = H
	goto c
K:
	n = 1
	C = an
	o = 0
	E = j
	B = n
	j = C
	D = o
	ak = E
	goto c
I:
	am = int32(uint32(al)>>8) & 127
	if base.B2i32(am != 64)&base.B2i32(am != 43) != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if an != 0 {
		goto K
	}
	goto a
d:
	if I != 0 {
		Z = ap
		g = j
		k = I
		h = ak
		l = F
		aa = z
		x = s
		goto m
	}
	goto a
E:
	m.StepsLeft = b
	return d
}
func Fn1242(m *base.Module, l0 int32, l1 int32) int32 {
	k := m.StepsLeft
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	a := m.M
	var j, R, S, T, U, V, g, W, X, Y, Z, aa, ab, ac, ad, d int32
	var f, x, y, z, A, B, C, ae, af, ag, ah, ai, aj, ak, D, al int32
	var r, c, am, an, E, l, ao, ap, F, G, H, o, I, J, K, s int32
	var h, t, u, n, p, aq, ar, as, v, at, L, au, av, N, aw, ax int32
	var ay, b, az, aA, q, O, w, P, e, aB, aC, aD, aE, aF, aG, aH int32
	var i, aI, aJ, aK int32
	var Q int64
	j = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	d = l0
	f = l1
	x = j
	y = j
	z = j
	A = j
	B = j
	C = j
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	D = j
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	r = x
	c = C
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	s = f
	h = r
	t = y
	u = z
	n = A
	p = B
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	v = u
l:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(D == L) != 0 {
		goto m
	}
n:
	av = m.G1
	if av == 0 {
		goto o
	}
b:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	P = c
q:
	e = P
a:
	aB = m.G1
	if aB == 0 {
		goto r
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
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+28))
	d = W
	f = X
	x = Y
	y = ad
	z = Z
	A = aa
	B = ab
	C = ac
	goto d
s:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 32
	m.StepsLeft = k
	return 0
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	D = ak
	goto f
g:
	r = base.B2i32(d == 0)
	c = -2
	goto h
i:
	if r != 0 {
		e = c
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if an == 0 {
		e = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if E == 0 {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if l == 0 {
		e = c
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao != d {
		e = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if 31 < uint32(ap-16180) {
		e = c
		goto a
	}
	if f < 0 {
		goto t
	}
	if uint32(f) < 48 {
		goto u
	}
	G = f
v:
	H = int32(uint32(f)>>4) + 5
	o = G
w:
	I = 8
	if o != 0 {
		goto x
	}
	J = 0
y:
	if J != 0 {
		e = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+56))
	s = K
	h = l
	t = E
	u = base.B2i32(K == 0)
	n = o
	p = H
	goto j
t:
	if uint32(f) < 4294967281 {
		e = c
		goto a
	}
	F = 0
	H = F
	o = F - f
	goto w
u:
	G = f & 15
	goto v
x:
	J = base.B2i32(uint32(I) <= uint32(o-I))
	goto y
k:
	if u == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	goto b
B:
	as = *(*int32)(unsafe.Add(a, uint32(d)+40))
	v = as
	goto l
z:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if ar != n {
		goto B
	}
	goto A
m:
	m.StepsLeft = k - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, v, s)
	a = m.M
	k = m.StepsLeft
	au = m.G1
	if au == 1 {
		goto s
	}
	goto n
o:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aw == N {
		e = c
		goto a
	}
	goto b
p:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ay == 0 {
		e = c
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b == 0 {
		e = c
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az != d {
		e = c
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 31 < uint32(aA-16180) {
		e = c
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O != 0 {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32768
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 16180
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = -4294967295
	w = b + 1332
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	P = q
	goto q
C:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = O & 1
	goto D
r:
	m.StepsLeft = k
	return e
}
func Fn1429(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bW, bX, bY, bZ, b0, g, b1, b2, b3, b4, b5, b6, h, aU, n int32
	var aV, aW, aX, b7, b8, b9, ca, cb, cc, cd, o, ce, am, aY, aZ, a0 int32
	var a1, d, C, e, p, a2, cf, q, cg, a3, ch, a4, i, ci, cj, ck int32
	var cl, cm, r, cn, co, cp, cq, cr, D, a5, a6, a7, a8, cs, ct, cu int32
	var cv, cw, cx, cy, E, cz, cA, a9, ba, bb, an, cB, cC, s, t, u int32
	var F, cD, bc, G, cE, bd, cF, cG, v, cH, be, j, bf, cI, bg, H int32
	var cJ, cK, bh, cL, k, cM, ao, cN, bi, cO, cP, ap, cQ, cR, bj, cS int32
	var aq, ar, as, at, cT, cU, cV, cW, cX, cY, w, cZ, c0, c1, bk, c2 int32
	var au, c3, bl, c4, bm, I, x, c5, c6, J, c7, av, c8, c9, da, db int32
	var dc, y, dd, de, df, dg, dh, f, K, aw, bn, ax, di, dj, dk, dl int32
	var dm, dn, do, L, dp, dq, N, O, P, dr, bo, ds, dt, Q, du, bp int32
	var dv, dw, dx, ay, R, az, S, dy, dz, bq, dA, T, dB, dC, br, dD int32
	var aA, aB, aC, aD, dE, dF, dG, dH, dI, dJ, z, dK, dL, dM, bs, bt int32
	var dN, aE, dO, aF, dP, aG, dQ, dR, dS, dT, dU, U, dV, dW, dX, dY int32
	var V, aH, bu, bv, dZ, d0, d1, d2, d3, d4, d5, bw, d6, d7, d8, aI int32
	var aJ, d9, bx, ea, eb, by, ec, ed, ee, ef, eg, eh, ei, W, ej, ek int32
	var el, bz, em, aK, en, A, aL, eo, bA, bB, B, bC, ep, bD, bE, aM int32
	var X, eq, Y, er, es, et, eu, ev, Z, ew, ex, ey, ez, aa, aN, bF int32
	var bG, eA, eB, eC, eD, eE, eF, eG, bH, eH, eI, eJ, aO, aP, eK, bI int32
	var eL, eM, bJ, eN, eO, eP, eQ, eR, eS, eT, ab, eU, eV, eW, bK, eX int32
	var ac, eY, bL, eZ, e0, aQ, e1, e2, bM, ad, bN, e3, aR, e4, bO, ae int32
	var bP, bQ, aS, bR, bS, bT, aT, e5, bU, af, bV, ag, ah, ai, aj, ak int32
	var al, e6, e7, e8, e9, fa, fb, l, fc, fd, fe int32
	c = 0
	bW = m.G1
	if bW == 2 {
		goto h
	}
	h = l0
	aU = c
	n = c
	aV = c
	aW = c
	aX = c
i:
	b7 = m.G1
	if b7 == 2 {
		goto j
	}
	o = c
k:
	ce = m.G1
	if ce == 0 {
		goto l
	}
	a1 = c
	d = aU
	C = aV
	e = aW
	p = aX
	a2 = c
m:
	cf = m.G1
	if cf == 0 {
		goto n
	}
	q = h
o:
	cg = m.G1
	if q != 0 {
		goto p
	}
	a3 = 1
q:
	if a3 != 0 {
		goto r
	}
	bl = q
s:
	c4 = m.G1
	if c4 == 0 {
		goto t
	}
	I = bl
	x = C
u:
	c5 = m.G1
	if c5 == 0 {
		goto v
	}
	J = I
w:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	aE = J
y:
	dO = m.G1
	if dO == 0 {
		goto z
	}
	aF = aE
A:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	aK = aF
C:
	en = m.G1
	if en == 0 {
		goto D
	}
	A = aK
	aL = x
E:
	eo = m.G1
	if eo == 0 {
		goto F
	}
	bE = d
	aM = n
	X = e
G:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(o == 3) != 0 {
		goto H
	}
	ac = aM
I:
	eY = m.G1
	if eY == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 24
	b0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = b1
	aU = b2
	n = b6
	aV = b3
	aW = b4
	aX = b5
	goto i
a:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = al
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ai
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 24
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
	o = cd
	goto k
l:
	am = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	a0 = h + 8
	a1 = aY
	d = am
	C = a0
	e = aY - aZ
	p = aZ
	a2 = base.B2i32(a0 != am)
	goto m
n:
	if a2 != 0 {
		A = h
		aL = C
		goto E
	}
	q = base.B2i32(a1 != p)
	goto o
p:
	a3 = cg
	goto q
r:
	ch = m.G1
	a4 = 0
	if base.B2i32(ch == a4)|base.B2i32(o == a4) != 0 {
		goto K
	}
	au = q
L:
	c3 = m.G1
	if c3 == 0 {
		goto M
	}
	bl = au
	goto s
K:
	i = 0
	ci = m.G1
	if ci == 2 {
		goto N
	}
	D = i
	a5 = i
	a6 = i
	a7 = i
	a8 = i
O:
	cs = m.G1
	if cs == 2 {
		goto P
	}
	E = i
Q:
	cz = m.G1
	if cz == 0 {
		goto R
	}
	s = a5
	t = a6
	u = a7
	F = a8
S:
	cD = m.G1
	if cD == 0 {
		goto T
	}
	G = D
U:
	cE = m.G1
	bd = 0
	if base.B2i32(cE == bd)|base.B2i32(E == bd) != 0 {
		goto V
	}
	v = s
W:
	cH = m.G1
	if cH == 0 {
		goto X
	}
	j = G
	bf = v
Y:
	cI = m.G1
	if cI == 0 {
		goto Z
	}
	H = bf
aa:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(E == 1) != 0 {
		goto ab
	}
	k = H
ac:
	cM = m.G1
	if cM == 0 {
		goto ad
	}
	ao = t
ae:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(E == 2) != 0 {
		goto af
	}
	ap = j
ag:
	cQ = m.G1
	if cQ == 0 {
		goto ah
	}
ai:
	bj = k
aj:
	cS = m.G1
	if cS == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c2 = m.G1
	if c2 == 1 {
		ag = q
		ah = d
		ai = n
		aj = C
		ak = e
		al = 0
		goto a
	}
	au = bk
	goto L
N:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	co = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	D = cn
	a5 = cr
	a6 = co
	a7 = cp
	a8 = cq
	goto O
b:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = at
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = F
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 20
	bk = 0
	goto d
P:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	E = cy
	goto Q
R:
	cA = m.G0
	a9 = cA - 16
	m.G0 = a9
	ba = D + 17
	bb = 24
	if uint32(bb) < uint32(ba) {
		goto al
	}
	an = bb
am:
	m.StepsLeft = b - 1
	cB = Fn4579(m, an)
	a = m.M
	b = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, _consts[4]))
	s = base.B2i32(cB == 0)
	t = an
	u = a9
	F = cC
	goto S
al:
	an = ba
	goto am
T:
	if s != 0 {
		j = D
		bf = s
		goto Y
	}
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bc
	G = bc
	goto U
V:
	m.StepsLeft = b - 1
	cF = Fn4462(m, G, F, 5, t)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		aq = G
		ar = s
		as = t
		at = 0
		goto b
	}
	v = cF
	goto W
X:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(v+16))) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(v+12))) = be
	bj = v
	goto aj
Z:
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bg
	H = bg
	goto aa
ab:
	m.StepsLeft = b - 1
	cK = Fn4462(m, H, F, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cL = m.G1
	if cL == bh {
		aq = j
		ar = H
		as = t
		at = bh
		goto b
	}
	k = cK
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = j
	*(*int64)(unsafe.Add(a, uint32(k+12))) = 0
	ao = k + 16
	goto ae
af:
	bi = 1
	m.StepsLeft = b - 1
	cO = Fn4617(m, j, bi)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == bi {
		aq = j
		ar = k
		as = ao
		at = 2
		goto b
	}
	ap = cO
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cR)
	goto ai
ak:
	m.G0 = u + 16
	bk = bj
	goto d
M:
	m.StepsLeft = b
	return au
t:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = base.B2i32(bm == 0)
	x = bm
	goto u
v:
	if I != 0 {
		aF = I
		goto A
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = p - c6
	goto w
x:
	av = 0
	c8 = m.G1
	if c8 == 2 {
		goto an
	}
	f = x
	K = J
	aw = e
	bn = av
	ax = av
ao:
	di = m.G1
	if di == 2 {
		goto ap
	}
	L = av
aq:
	dp = m.G1
	if dp == 0 {
		goto ar
	}
	O = aw
	P = bn
as:
	dr = m.G1
	bo = 0
	if base.B2i32(dr == bo)|base.B2i32(L == bo) != 0 {
		goto at
	}
	Q = K
au:
	du = m.G1
	if du == 0 {
		goto av
	}
	R = Q
	az = O
	S = ax
aw:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(L == 1) != 0 {
		goto ax
	}
	T = az
ay:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(L == 2) != 0 {
		goto az
	}
aA:
	br = T
aB:
	dD = m.G1
	if dD == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bt = 1
	dN = m.G1
	if dN == bt {
		ag = J
		ah = d
		ai = n
		aj = x
		ak = e
		al = bt
		goto a
	}
	aE = bs
	goto y
an:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 20
	dc = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(y)))
	de = *(*int32)(unsafe.Add(a, uint32(y)+8))
	df = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f = dd
	K = dh
	aw = de
	bn = df
	ax = dg
	goto ao
c:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aD
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aC
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 20
	bs = 0
	goto e
ap:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	L = do
	goto aq
ar:
	dq = m.G0
	N = dq - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aw
	O = N + 12
	P = N
	goto as
at:
	m.StepsLeft = b - 1
	ds = Fn7623(m, f, K, O)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aA = K
		aB = O
		aC = ax
		aD = 0
		goto c
	}
	Q = ds
	goto au
av:
	if Q == 0 {
		goto aD
	}
	bp = f + 16
	dv = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if dw&32 != 0 {
		goto aE
	}
	ay = bp
aF:
	R = Q - ay
	az = ay
	S = dv
	goto aw
aD:
	br = 2
	goto aB
aE:
	dx = *(*int32)(unsafe.Add(a, uint32(bp)))
	ay = dx
	goto aF
ax:
	m.StepsLeft = b - 1
	dz = Fn7622(m, f, R, S)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dA = m.G1
	if dA == bq {
		aA = R
		aB = az
		aC = S
		aD = bq
		goto c
	}
	T = dz
	goto ay
az:
	m.StepsLeft = b - 1
	Fn7608(m, T, f)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		aA = R
		aB = T
		aC = S
		aD = 2
		goto c
	}
	goto aA
aC:
	m.G0 = P + 16
	bs = br
	goto e
z:
	m.StepsLeft = b
	return aE
B:
	aG = 0
	dQ = m.G1
	if dQ == 2 {
		goto aG
	}
	V = p
	aH = e
	bu = aG
	bv = aG
aH:
	dZ = m.G1
	if dZ == 2 {
		goto aI
	}
	bw = aG
aJ:
	d6 = m.G1
	if d6 == 0 {
		goto aK
	}
	aI = bu
	aJ = bv
aL:
	d9 = m.G1
	bx = 0
	if base.B2i32(d9 == bx)|base.B2i32(bw == bx) != 0 {
		goto aM
	}
	by = V
aN:
	ec = m.G1
	if ec == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	em = m.G1
	if em == 1 {
		ag = aF
		ah = d
		ai = n
		aj = x
		ak = e
		al = 2
		goto a
	}
	aK = bz
	goto C
aG:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(U)))
	dW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = dV
	aH = dW
	bu = dY
	bv = dX
	goto aH
aP:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aI
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	bz = 0
	goto f
aI:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bw = d5
	goto aJ
aK:
	d7 = *(*int32)(unsafe.Add(a, _consts[3]))
	d8 = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = d8
	aJ = d7
	goto aL
aM:
	m.StepsLeft = b - 1
	ea = Fn7527(m, aI, V, aH, aJ)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto aP
	}
	by = ea
	goto aN
aO:
	bz = by
	goto f
D:
	m.StepsLeft = b
	return aK
F:
	bA = d
	bB = e
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(B)))
	bD = bB + (bC - ep)
	if B != aL {
		bA = B
		bB = bD
		goto aQ
	}
	bE = B
	aM = bC
	X = bD
	goto G
H:
	Y = 0
	er = m.G1
	if er == 2 {
		goto aR
	}
	aa = Y
	aN = X
	bF = Y
	bG = Y
aS:
	eA = m.G1
	if eA == 2 {
		goto aT
	}
	bH = Y
aU:
	eH = m.G1
	if eH == 0 {
		goto aV
	}
	aO = bF
	aP = bG
aW:
	eK = m.G1
	bI = 0
	if base.B2i32(eK == bI)|base.B2i32(bH == bI) != 0 {
		goto aX
	}
	bJ = aa
aY:
	eN = m.G1
	if eN == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eX = m.G1
	if eX == 1 {
		ag = A
		ah = bE
		ai = aM
		aj = aL
		ak = X
		al = 3
		goto a
	}
	ac = bK
	goto I
aR:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 16
	ev = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(Z)))
	ex = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = ew
	aN = ex
	bF = ez
	bG = ey
	goto aS
a0:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aO
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 16
	bK = 0
	goto g
aT:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bH = eG
	goto aU
aV:
	eI = *(*int32)(unsafe.Add(a, _consts[3]))
	eJ = *(*int32)(unsafe.Add(a, _consts[4]))
	aO = eJ
	aP = eI
	goto aW
aX:
	m.StepsLeft = b - 1
	eL = Fn7527(m, aO, aa, aN, aP)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		goto a0
	}
	bJ = eL
	goto aY
aZ:
	bK = bJ
	goto g
J:
	bL = ac + 16
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if eZ&32 != 0 {
		goto a1
	}
	aQ = bL
a2:
	e1 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	ad = e2 - bM
	if ad != 0 {
		goto a3
	}
a4:
	bN = ad + aQ
	e3 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aR)))
	ae = e4 - bO
	if ae != 0 {
		goto a5
	}
a6:
	bP = X - ad
	if uint32(ae) < uint32(bP) {
		goto a7
	}
a8:
	m.StepsLeft = b
	return ac
a1:
	e0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	aQ = e0
	goto a2
a3:
	base.MemoryCopy(m, aQ, bM, ad)
	goto a4
a5:
	base.MemoryCopy(m, bN, bO, ae)
	goto a6
a7:
	bQ = aR
	aS = ae
	bR = bP
	bS = bN
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = aS + bS
	aT = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(aT)))
	af = e5 - bU
	if af != 0 {
		goto ba
	}
bb:
	bV = bR - aS
	if uint32(af) < uint32(bV) {
		bQ = aT
		aS = af
		bR = bV
		bS = bT
		goto a9
	}
	goto a8
ba:
	base.MemoryCopy(m, bT, bU, af)
	goto bb
}
func Fn1555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ag, ah, ai, aj, ak, d, al, am, an, ao, ap, aq, ar, as, at int32
	var au, G, q, k, H, I, J, S, T, r, U, av, aw, ax, ay, az int32
	var aA, aB, l, aC, aD, V, W, c, s, f, aE, X, K, aF, Y, aG int32
	var aH, h, aI, Z, t, aJ, L, aK, aa, N, O, ab, aL, n, aM, aN int32
	var u, aO, P, aP, v, aQ, aR, ac, aS, w, aT, Q, x, y, aU, ad int32
	var ae, o, g, p, aV, af, z, aW, aX, aY, i, aZ, R, a0, a1, a2 int32
	var a3, A, B, C, D, E, a4, a5, a6, a7, a8, a9, e, ba, bb, bc int32
	var F int64
	j = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	G = l0
	q = l1
	k = l2
	H = l3
	I = l4
	J = l5
	S = j
	T = j
	r = j
	U = j
g:
	av = m.G1
	if av == 2 {
		goto h
	}
	l = j
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	c = S
	s = T
	f = U
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	K = s
m:
	aF = m.G1
	Y = 0
	if base.B2i32(aF == Y)|base.B2i32(l == Y) != 0 {
		goto n
	}
	h = K
o:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	P = h
q:
	aP = m.G1
	if aP != 0 {
		goto r
	}
	v = 0
s:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	w = P
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	ad = c
	ae = v
w:
	o = ad
	g = w
	p = ae
c:
	aV = m.G1
	if aV == 0 {
		goto x
	}
	z = k
y:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
	i = o
A:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
	R = z
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
E:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
d:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 40
	ak = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+28))
	as = *(*int32)(unsafe.Add(a, uint32(d)+32))
	at = *(*int32)(unsafe.Add(a, uint32(d)+36))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = al
	q = au
	k = am
	H = an
	I = ao
	J = ap
	S = aq
	T = ar
	r = as
	U = at
	goto g
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = E
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = f
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 40
	m.StepsLeft = b
	return
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	l = aB
	goto i
j:
	aD = m.G0
	V = aD - 16
	m.G0 = V
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	c = W
	s = base.B2i32(W == 0)
	f = V
	goto k
l:
	if s != 0 {
		P = s
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X != 0 {
		K = X
		goto m
	}
	o = c
	g = c
	p = r
	goto c
n:
	m.StepsLeft = b - 1
	aG = Fn4592(m, 1028)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		A = k
		B = c
		C = K
		D = r
		E = 0
		goto a
	}
	h = aG
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	Z = 4
	base.MemoryCopy(m, h+Z, c+Z, int32(1024))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 0 {
		goto I
	}
	aJ = m.G0
	L = aJ - 16
	m.G0 = L
	if c == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	if aK != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = L + 16
	o = c
	g = h
	p = t
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = t - 1
	o = c
	g = h
	p = t
	goto c
J:
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	if aa == 0 {
		goto K
	}
	n = aa
L:
	if n == 0 {
		u = n
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, _consts[10]))
	if aM != 0 {
		u = n
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n+328)))
	m.StepsLeft = b - 1
	Fn4538(m, aN, c)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	aO = Fn4448(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, aO, c)
	a = m.M
	b = m.StepsLeft
	goto e
K:
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = N
	O = 0
	if N == O {
		u = O
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if ab == 0 {
		u = O
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	n = aL
	goto L
r:
	v = r
	goto s
t:
	m.StepsLeft = b - 1
	aR = Fn4592(m, 1028)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aS = m.G1
	if aS == ac {
		A = k
		B = c
		C = P
		D = v
		E = ac
		goto a
	}
	w = aR
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	Q = v
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = w + Q
	F = 8589934594
	*(*int64)(unsafe.Add(a, uint32(x+28))) = F
	*(*int64)(unsafe.Add(a, uint32(x+20))) = F
	*(*int64)(unsafe.Add(a, uint32(x+12))) = F
	*(*int64)(unsafe.Add(a, uint32(x+4))) = F
	y = Q + 32
	aU = base.B2i32(y != 1024)
	if y != 1024 {
		Q = y
		goto M
	}
	ad = aU
	ae = y
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	af = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I<<(uint(af)%32) | af
	z = g + H<<2 + 516
	goto y
z:
	m.StepsLeft = b - 1
	aX = Fn3065(m, 3, f)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		A = z
		B = o
		C = g
		D = p
		E = 2
		goto a
	}
	i = aX
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	R = base.B2i32(i == 0)
	goto C
D:
	if R != 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn4467(m, G, i)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		A = R
		B = i
		C = g
		D = p
		E = 3
		goto a
	}
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	m.G0 = f + 16
	goto H
}
func Fn1643(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bl, bm, bn, bo, bp, D, bq, br, bs, bt, d, c, t, au, bu int32
	var bv, bw, bx, by, bz, bA, e, bB, q, bC, bD, av, aw, ax, h, f int32
	var bE, Y, ay, bF, az, bG, bH, bI, aA, bJ, E, bK, bL, Z, u, aB int32
	var bM, bN, bO, aC, bP, aD, v, bQ, F, bR, bS, bT, bU, bV, G, bW int32
	var bX, bY, bZ, r, w, aE, aF, b0, b1, b2, b3, b4, b5, b6, aG, b7 int32
	var aH, aI, o, b8, b9, aJ, aK, aL, ca, aM, H, aN, aO, cb, cc, g int32
	var aa, ab, cd, aP, aQ, ce, cf, ac, cg, ch, aR, ci, ad, cj, aS, ck int32
	var aT, aU, p, cl, cm, cn, co, cp, cq, cr, I, cs, ct, cu, ae, cv int32
	var x, cw, cx, J, cy, cz, cA, cB, cC, K, cD, cE, cF, cG, af, aV int32
	var aW, ag, cH, cI, cJ, cK, cL, cM, cN, ah, cO, aX, cP, ai, L, cQ int32
	var cR, N, cS, aY, aZ, cT, cU, y, cV, cW, cX, aj, ak, cY, cZ, a0 int32
	var c0, a1, c1, a2, a3, a4, a5, c2, c3, c4, c5, c6, c7, O, c8, c9 int32
	var da, a6, db, al, dc, s, z, A, B, dd, de, df, am, P, Q, R int32
	var dg, dh, di, dj, dk, dl, dm, dn, S, do, dp, dq, dr, ds, dt, du int32
	var an, dv, a7, dw, dx, T, dy, dz, a8, dA, a9, dB, ba, bb, dC, dD int32
	var dE, dF, dG, bc, dH, dI, dJ, dK, dL, bd, dM, U, dN, dO, dP, ao int32
	var ap, aq, ar, dQ, dR, dS, dT, dU, dV, dW, dX, V, dY, dZ, d0, d1 int32
	var d2, d3, d4, as, d5, be, d6, d7, W, d8, d9, bf, ea, bg, eb, bh int32
	var bi, ec, ed, ee, ef, eg, bj, eh, ei, ej, ek, el, bk, em, at, en int32
	var eo, ep, i, j, k, l, n, eq, er, es, et, eu, ev, X, ew, ex int32
	var ey int32
	C = 0
	bl = m.G1
	if bl == 2 {
		goto k
	}
	d = l0
	c = l1
	t = C
	au = C
l:
	bu = m.G1
	if bu == 2 {
		goto m
	}
	e = C
n:
	bB = m.G1
	if bB != 0 {
		goto o
	}
	q = base.B2i32(d == 0)
p:
	bC = m.G1
	if bC == 0 {
		goto q
	}
	ax = C
	h = t
	f = q
r:
	bE = m.G1
	if bE == 0 {
		goto s
	}
t:
	bF = m.G1
	az = 0
	if base.B2i32(bF == az)|base.B2i32(e == az) != 0 {
		goto u
	}
v:
	bH = m.G1
	if bH == 0 {
		goto w
	}
x:
	bI = m.G1
	if bI != 0 {
		goto y
	}
	aA = d + 20
	if h&1 == 0 {
		goto z
	}
	E = aA
A:
	bK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+52)))
	if bL&2 != 0 {
		am = E
		P = c
		Q = h
		R = f
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if Z == 0 {
		ao = Z
		ap = c
		aq = h
		ar = f
		goto C
	}
	u = Z
	aB = base.B2i32(c&1 == 0)
D:
	bM = m.G1
	if aB|bM != 0 {
		goto E
	}
	v = c >> 1
F:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	x = u
H:
	cw = m.G1
	if cw|x == 0 {
		goto I
	}
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	al = x
K:
	dc = m.G1
	if dc == 0 {
		goto L
	}
	s = al
	z = v
	A = h
	B = f
c:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
N:
	df = m.G1
	if df == 0 {
		goto O
	}
	am = s
	P = z
	Q = A
	R = B
B:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	U = am
Q:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
S:
	dP = m.G1
	if dP == 0 {
		goto T
	}
	ao = U
	ap = P
	aq = Q
	ar = R
C:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
	at = ao
V:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 8) != 0 {
		goto W
	}
X:
	ep = m.G1
	if ep == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	br = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d = bq
	c = br
	t = bt
	au = bs
	goto l
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = n
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(X))) = i
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = k
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 16
	m.StepsLeft = b
	return 0
m:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	e = bA
	goto n
o:
	q = au
	goto p
q:
	if q != 0 {
		s = d
		z = c
		A = t
		B = q
		goto c
	}
	if d&3 != 0 {
		s = d
		z = c
		A = t
		B = q
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD&31 != 12 {
		s = d
		z = c
		A = t
		B = q
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = av & -2
	ax = aw
	h = av
	f = aw
	goto r
s:
	Y = ax
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 17925240 {
		goto x
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if ay != 0 {
		Y = ay
		goto Z
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17925240)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		i = d
		j = c
		k = h
		l = f
		n = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	u = d
	aB = f
	goto D
z:
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	E = bJ
	goto A
E:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 1) != 0 {
		goto aa
	}
	aD = c
ab:
	v = aD
	goto F
aa:
	m.StepsLeft = b - 1
	bO = Fn5901(m, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bP = m.G1
	if bP == aC {
		i = u
		j = c
		k = h
		l = f
		n = aC
		goto a
	}
	aD = bO
	goto ab
G:
	F = 0
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	r = u
	w = v
	aE = F
	aF = F
ad:
	b0 = m.G1
	if b0 == 2 {
		goto ae
	}
	aG = F
af:
	b7 = m.G1
	if b7 == 0 {
		goto ag
	}
	aI = F
	o = aF
ah:
	b8 = m.G1
	if b8 == 0 {
		goto ai
	}
	g = r
	aa = w
	ab = aE
aj:
	cd = m.G1
	aP = 0
	if base.B2i32(cd == aP)|base.B2i32(aG == aP) != 0 {
		goto ak
	}
	ac = o
al:
	cg = m.G1
	if cg == 0 {
		goto am
	}
	aU = ac
an:
	p = aU
b:
	cl = m.G1
	if cl == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cv = m.G1
	if cv == 1 {
		i = u
		j = v
		k = h
		l = f
		n = 2
		goto a
	}
	x = ae
	goto H
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	bX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = bW
	w = bX
	aE = bZ
	aF = bY
	goto ad
ap:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ab
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 16
	ae = 0
	goto d
ae:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aG = b6
	goto af
ag:
	aH = 0
	aI = base.B2i32(w < aH)
	o = aH
	goto ah
ai:
	if aI != 0 {
		p = o
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+153)))
	if b9&3 != 0 {
		p = o
		goto b
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(r)+144)))
	if uint32(aJ) <= uint32(w) {
		p = o
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)+116))
	if aK == 0 {
		p = o
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+83)))
	aM = 40
	H = aK + aJ*aM + w*aM
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(H)+16)))
	aO = 514
	if aN&aO != aO {
		goto aq
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(H)+18)))
	if cb == 1 {
		cc = *(*int32)(unsafe.Add(a, uint32(H)+8))
		ae = cc
		goto d
	}
aq:
	if aN&1 != 0 {
		p = o
		goto b
	}
	g = aL
	aa = H
	ab = ca
	goto aj
ak:
	aQ = 1
	m.StepsLeft = b - 1
	ce = Fn1677(m, aa, aQ)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == aQ {
		goto ap
	}
	ac = ce
	goto al
am:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if uint32(ch) <= uint32(ab) {
		p = ac
		goto b
	}
	aR = 0
	ci = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if ci != 0 {
		p = aR
		goto b
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = ad
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(ad)
	cj = *(*int32)(unsafe.Add(a, uint32(g)+328))
	aS = cj - 1
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = aS
	if aS != 0 {
		goto ar
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(g)+334)))
	aT = ck
as:
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(aT)
	aU = aR
	goto an
ar:
	aT = ad
	goto as
ao:
	ae = p
	goto d
I:
	m.StepsLeft = b
	return 2
J:
	J = 0
	cy = m.G1
	if cy == 2 {
		goto at
	}
	af = x
	aV = J
	aW = J
	ag = J
au:
	cH = m.G1
	if cH == 2 {
		goto av
	}
	ah = J
aw:
	cO = m.G1
	if cO == 0 {
		goto ax
	}
	ai = aV
	L = aW
ay:
	cQ = m.G1
	if cQ == 0 {
		goto az
	}
	N = af
aA:
	cS = m.G1
	aY = 0
	if base.B2i32(cS == aY)|base.B2i32(ah == aY) != 0 {
		goto aB
	}
aC:
	cU = m.G1
	if cU == 0 {
		goto aD
	}
	y = N
aE:
	cV = m.G1
	if cV == 0 {
		goto aF
	}
	aj = L
	ak = ag
aG:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(ah == 1) != 0 {
		goto aH
	}
	a1 = y
aI:
	c1 = m.G1
	if c1 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	db = m.G1
	if db == 1 {
		i = x
		j = v
		k = h
		l = f
		n = 3
		goto a
	}
	al = a6
	goto K
at:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 16
	cC = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(K)))
	cE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	af = cD
	aV = cG
	aW = cE
	ag = cF
	goto au
f:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = a5
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(O))) = a2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ai
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	a6 = 0
	goto e
av:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	ah = cN
	goto aw
ax:
	aX = *(*int32)(unsafe.Add(a, _consts[11]))
	cP = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	ai = aX
	L = base.B2i32(cP == 1)
	goto ay
az:
	if L != 0 {
		y = af
		goto aE
	}
	cR = *(*int32)(unsafe.Add(a, _consts[12]))
	N = cR
	goto aA
aB:
	aZ = 0
	m.StepsLeft = b - 1
	Fn3993(m, N, 16845613, aZ)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		a2 = N
		a3 = L
		a4 = ag
		a5 = aZ
		goto f
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	cW = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	cX = Fn9840(m, y)
	a = m.M
	b = m.StepsLeft
	aj = cW
	ak = cX
	goto aG
aH:
	m.StepsLeft = b - 1
	cZ = Fn7527(m, aj, y, ak, ai)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	c0 = m.G1
	if c0 == a0 {
		a2 = y
		a3 = aj
		a4 = ak
		a5 = a0
		goto f
	}
	a1 = cZ
	goto aI
aJ:
	a6 = a1
	goto e
L:
	m.StepsLeft = b
	return al
M:
	m.StepsLeft = b - 1
	Fn4020(m, s, 16793025)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		i = s
		j = z
		k = A
		l = B
		n = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dh = m.G1
	if dh == 2 {
		goto aK
	}
	S = 16839278
aL:
	do = m.G1
	if do == 2 {
		goto aM
	}
	an = 0
aN:
	dv = m.G1
	a7 = 0
	if base.B2i32(dv == a7)|base.B2i32(an == a7) != 0 {
		goto aO
	}
	T = S
aP:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(an == 1) != 0 {
		goto aQ
	}
	a9 = T
aR:
	dB = m.G1
	if dB == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dM = m.G1
	if dM == 1 {
		i = am
		j = P
		k = Q
		l = R
		n = 5
		goto a
	}
	U = bd
	goto Q
aK:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	S = dn
	goto aL
h:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bb
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bc = 4
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + bc
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = ba
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + bc
	bd = 0
	goto g
aM:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	an = du
	goto aN
aO:
	m.StepsLeft = b - 1
	dw = Fn7547(m, S)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		ba = S
		bb = 0
		goto h
	}
	T = dw
	goto aP
aQ:
	m.StepsLeft = b - 1
	dz = Fn8435(m, T)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dA = m.G1
	if dA == a8 {
		ba = T
		bb = a8
		goto h
	}
	a9 = dz
	goto aR
aS:
	bd = a9
	goto g
R:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16873724, 0)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		i = U
		j = P
		k = Q
		l = R
		n = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dR = m.G1
	if dR == 2 {
		goto aT
	}
	V = 16839278
aU:
	dY = m.G1
	if dY == 2 {
		goto aV
	}
	as = 0
aW:
	d5 = m.G1
	be = 0
	if base.B2i32(d5 == be)|base.B2i32(as == be) != 0 {
		goto aX
	}
	W = V
aY:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(as == 1) != 0 {
		goto aZ
	}
	bg = W
a0:
	eb = m.G1
	if eb == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	em = m.G1
	if em == 1 {
		i = ao
		j = ap
		k = aq
		l = ar
		n = 7
		goto a
	}
	at = bk
	goto V
aT:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	V = dX
	goto aU
j:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bi
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bj = 4
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + bj
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bh
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bj
	bk = 0
	goto i
aV:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	as = d4
	goto aW
aX:
	m.StepsLeft = b - 1
	d6 = Fn7547(m, V)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		bh = V
		bi = 0
		goto j
	}
	W = d6
	goto aY
aZ:
	m.StepsLeft = b - 1
	d9 = Fn8435(m, W)
	a = m.M
	b = m.StepsLeft
	bf = 1
	ea = m.G1
	if ea == bf {
		bh = W
		bi = bf
		goto j
	}
	bg = d9
	goto a0
a1:
	bk = bg
	goto i
W:
	m.StepsLeft = b - 1
	Fn3993(m, at, 16792079, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		i = at
		j = ap
		k = aq
		l = ar
		n = 8
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1699(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, X, Y, Z, aa, ab, i, ac, ad, ae, af, ag, d, N, O, P int32
	var Q, ah, ai, aj, ak, al, am, an, e, ao, ap, R, aq, D, c, ar int32
	var as, at, u, f, g, au, S, av, aw, E, ax, v, ay, az, w, aA int32
	var T, aB, aC, t, aD, x, aE, F, aF, y, G, aG, aH, aI, H, I int32
	var aJ, U, J, aK, aL, aM, h, V, aN, aO, aP, aQ, z, A, B, aR int32
	var aS, aT, K, aU, aV, aW, L, aX, aY, aZ, j, k, l, n, o, a0 int32
	var a1, a2, a3, a4, a5, p, a6, a7, a8 int32
	var a9, C, W, q, ba, bb, r int64
	s = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	d = l0
	N = s
	O = s
	P = s
	Q = s
	C = 0
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	e = s
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	D = N
	c = O
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	u = D
	f = P
	g = Q
j:
	au = m.G1
	S = 0
	if base.B2i32(au == S)|base.B2i32(e == S) != 0 {
		goto k
	}
	E = u
l:
	ax = m.G1
	if ax != 0 {
		goto m
	}
	v = base.B2i32(E == 0)
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	w = d
p:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
r:
	aC = m.G1
	if aC == 0 {
		goto a
	}
	t = w
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	x = v
	q = C
u:
	aE = m.G1
	if aE == 0 {
		goto v
	}
	y = t
	G = x
w:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	aI = m.G1
	if aI == 0 {
		goto a
	}
	H = y
	I = G
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
	J = H
B:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	aM = m.G1
	if aM == 0 {
		goto a
	}
	h = J
	V = I
E:
	aN = m.G1
	if aN == 0 {
		goto F
	}
	z = V
	A = f
	B = g
G:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	K = z
I:
	aU = m.G1
	if aU == 0 {
		goto J
	}
	L = h
K:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
a:
	aZ = m.G1
	if aZ == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 28
	ab = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a9 = *(*int64)(unsafe.Add(a, uint32(i)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = ac
	N = ag
	O = ad
	P = ae
	Q = af
	C = a9
	goto d
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = o
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = r
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 28
	m.StepsLeft = b
	return
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	e = an
	goto f
g:
	ap = m.G0
	R = ap - 352
	m.G0 = R
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	D = aq & 128
	c = R
	goto h
i:
	if D != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[13]))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = at
	f = c - -64
	g = as
	goto j
k:
	m.StepsLeft = b - 1
	av = m.T0[g].(func(*base.Module, int32, int32) int32)(m, u, f)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		j = d
		k = u
		l = f
		n = g
		r = C
		o = 0
		goto b
	}
	E = av
	goto l
m:
	v = E
	goto n
o:
	if v != 0 {
		t = d
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = az
	w = c + 48
	goto p
q:
	m.StepsLeft = b - 1
	Fn1658(m, 28, 16814513, w)
	a = m.M
	b = m.StepsLeft
	T = 1
	aB = m.G1
	if aB == T {
		j = w
		k = v
		l = f
		n = g
		r = C
		o = T
		goto b
	}
	goto r
t:
	W = *(*int64)(unsafe.Add(a, uint32(c)+80))
	x = base.B2i32(1 < uint64(W))
	q = W
	goto u
v:
	if x != 0 {
		H = t
		I = x
		goto z
	}
	F = base.I32_wrap_i64(q)
	if F == 1 {
		h = t
		V = F
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF
	y = c + 16
	G = F
	goto w
x:
	m.StepsLeft = b - 1
	Fn1658(m, 28, 16816578, y)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		j = y
		k = G
		l = f
		n = g
		r = q
		o = 2
		goto b
	}
	goto y
A:
	U = *(*int32)(unsafe.Add(a, uint32(H)+32))
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	J = U
	goto B
C:
	m.StepsLeft = b - 1
	Fn1658(m, 28, 16817626, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = J
		k = I
		l = f
		n = g
		r = q
		o = 3
		goto b
	}
	goto D
F:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aO == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[14]))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	z = aQ
	A = c + 208
	B = aP
	goto G
H:
	m.StepsLeft = b - 1
	aS = m.T0[B].(func(*base.Module, int32, int32) int32)(m, z, A)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		j = h
		k = z
		l = A
		n = B
		r = q
		o = 4
		goto b
	}
	K = aS
	goto I
J:
	if K == 0 {
		goto O
	}
P:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aW
	L = c + 32
	goto K
O:
	ba = *(*int64)(unsafe.Add(a, uint32(c)+216))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	if ba == bb {
		goto a
	}
	goto P
L:
	m.StepsLeft = b - 1
	Fn1658(m, 28, 16816550, L)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		j = L
		k = K
		l = A
		n = B
		r = q
		o = 5
		goto b
	}
	goto a
M:
	m.G0 = c + 352
	goto N
}
func Fn2044(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, O, P, Q, R, S, l, T, U, V, W, b, g, v, C, X int32
	var Y, Z, aa, ab, ac, ad, h, ae, n, af, w, d, o, ag, ah, x int32
	var ai, D, E, aj, ak, y, al, am, z, e, F, an, G, i, f, ao int32
	var ap, H, aq, ar, I, as, at, J, au, A, av, aw, K, p, ax, ay int32
	var az, L, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, q, r, s int32
	var t, aL, aM, aN, aO, aP, aQ, u, aR, aS, aT int32
	var j float64
	var k, N int64
	_ = aD
	B = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	b = l0
	g = l1
	v = l2
	C = B
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	h = B
g:
	ae = m.G1
	if ae != 0 {
		goto h
	}
	n = base.B2i32(g < 67)
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	d = v
	o = n
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	x = g
m:
	ai = m.G1
	D = 0
	if base.B2i32(ai == D)|base.B2i32(h == D) != 0 {
		goto n
	}
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	y = x
q:
	al = m.G1
	if al == 0 {
		goto r
	}
	z = y
	e = d
	F = o
s:
	an = m.G1
	if an == 0 {
		goto t
	}
	i = z
	f = F
u:
	ao = m.G1
	if ao != 0 {
		goto v
	}
	if f != 0 {
		goto b
	}
	if i&44 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = base.B2i32(ap < 32)
w:
	aq = m.G1
	if H|aq == 0 {
		goto x
	}
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	A = i
z:
	av = m.G1
	if av == 0 {
		goto A
	}
	K = A
B:
	p = K
C:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
E:
	az = m.G1
	if az == 0 {
		goto F
	}
G:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	aF = m.G1
	if aF == 0 {
		goto b
	}
J:
	aG = m.G1
	if aG == 0 {
		goto K
	}
b:
	aI = m.G1
	if aI == 0 {
		goto L
	}
a:
	m.StepsLeft = c
	return
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	U = *(*int32)(unsafe.Add(a, uint32(l)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = T
	g = W
	v = U
	C = V
	goto e
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = t
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
	m.StepsLeft = c
	return
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	h = ad
	goto g
h:
	n = C
	goto i
j:
	if n != 0 {
		z = g
		e = v
		F = n
		goto s
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if w&4 != 0 {
		goto a
	}
	d = w
	o = w & 40
	goto k
l:
	if o != 0 {
		y = g
		goto q
	}
	ah = base.B2i32(d&2 == 0)
	if d&2 == 0 {
		goto a
	}
	x = ah
	goto m
n:
	E = 1
	m.StepsLeft = c - 1
	Fn1836(m, b, E)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == E {
		q = x
		r = d
		s = o
		t = 0
		goto c
	}
	goto o
p:
	m.StepsLeft = c
	return
r:
	if 69 < uint32(y) {
		goto a
	}
	if d&32 == 0 {
		goto M
	}
N:
	am = d&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(am)
	m.StepsLeft = c
	return
M:
	j = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(j, float64(-9.223372036854775e+18)) == 0 {
		goto O
	}
	k = int64(-9223372036854775807 - 1)
P:
	if k == 9223372036854775807 {
		goto a
	}
	if base.F64_ne(base.F64_convert_i64_s(k), j) != 0 {
		goto a
	}
	N = 0
	if base.B2i32(k == N)&base.B2i32(base.I64_reinterpret_f64(j) < N) != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	goto N
O:
	if base.F64_gt(j, float64(9.223372036854775e+18)) != 0 {
		goto a
	}
	k = base.I64_trunc_sat_f64_s(j)
	goto P
t:
	if z != 66 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	i = G
	f = G & 2
	goto u
v:
	H = f
	goto w
x:
	ar = i & 45
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ar)
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	p = I
	goto C
y:
	m.StepsLeft = c - 1
	at = Fn1726(m, b, 32, 0)
	a = m.M
	c = m.StepsLeft
	J = 1
	au = m.G1
	if au == J {
		q = i
		r = e
		s = f
		t = J
		goto c
	}
	A = at
	goto z
A:
	if A != 0 {
		goto J
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = aw
	goto B
D:
	m.StepsLeft = c - 1
	Fn2037(m, p, b)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		q = p
		r = e
		s = f
		t = 2
		goto c
	}
	goto E
F:
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(L)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aB = aA&64977 | 514
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aB)
	if e == L {
		goto b
	}
	goto G
H:
	m.StepsLeft = c - 1
	aD = Fn1803(m, b, e)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		q = p
		r = e
		s = f
		t = 3
		goto c
	}
	goto I
K:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(aH)
	goto b
L:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aK = aJ & 65491
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aK)
	goto a
}
func Fn2132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, am, an, ao, ap, aq, c, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, e, q, h, w, i, x, K, y, L, N, aB, aC, aD, aE, aF int32
	var aG, aH, z, aI, aJ, O, P, aK, f, r, s, k, t, aL, Q, R int32
	var S, A, B, T, aM, aN, U, C, D, V, W, u, aO, E, F, l int32
	var aP, X, Y, Z, aQ, aR, aS, aT, aU, v, n, G, H, aV, aa, aW int32
	var ab, aX, aY, aZ, I, a0, a1, J, a2, ac, ad, ae, af, a3, a4, ag int32
	var ah, o, p, j, a5, a6, a7, a8, a9, ai, aj, ak, ba, al, bb, bc int32
	var bd, be, bf, bg, d, bh, bi, bj int32
	g = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	e = l0
	q = l1
	h = l2
	w = l3
	i = l4
	x = l5
	K = g
	y = g
	L = g
	N = g
e:
	aB = m.G1
	if aB == 2 {
		goto f
	}
	z = g
g:
	aI = m.G1
	if aI == 0 {
		goto h
	}
	f = K
	r = g
	s = L
	k = N
	t = g
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	v = e
	n = f
	G = y
	H = s
k:
	aV = m.G1
	if v != 0 {
		goto l
	}
	aa = 1
m:
	if aa != 0 {
		goto n
	}
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(z == 1) != 0 {
		goto p
	}
	J = v
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	ac = J
	ad = n
	ae = G
	af = H
s:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
	ah = af
u:
	o = ac
	p = ad
	j = ah
a:
	a5 = m.G1
	if a5 != 0 {
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if a9 != 0 {
		goto w
	}
	ai = j
x:
	aj = ai
y:
	ak = aj
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 40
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
	e = ar
	q = as
	h = at
	w = au
	i = av
	x = aw
	K = ax
	y = aA
	L = ay
	N = az
	goto e
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = al
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = G
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 40
	m.StepsLeft = b
	return 0
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	z = aH
	goto g
h:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = O
	r = P
	s = base.B2i32(O != P)
	k = aK + i
	t = aJ + h
	goto i
j:
	if s == 0 {
		goto B
	}
	E = f - r
	if base.B2i32(7 < uint32(r))&base.B2i32(8 <= uint32(f)) != 0 {
		o = e
		p = f
		j = E
		goto a
	}
	if 7 < uint32(f) {
		goto C
	}
	F = E
D:
	if 7 < uint32(r) {
		goto E
	}
	l = F
F:
	if l <= 0 {
		ac = e
		ad = l
		ae = F
		af = E
		goto s
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if aP < 0 {
		goto G
	}
	X = l
H:
	o = e
	p = l
	j = X
	goto a
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+28))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+6)))
	if uint32(aS) < 2 {
		ak = 0
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	v = aU
	n = aT
	G = Y
	H = Z
	goto k
B:
	if uint32((f-7)&255) < 250 {
		Y = y
		Z = s
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))))
	R = 1
	if uint32(R) < uint32(Q) {
		goto I
	}
	S = R
J:
	A = t
	B = k
	T = S
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	U = aM - aN
	if U == 0 {
		goto L
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 0 <= base.I32_extend8_s(u^aO) {
		o = e
		p = u
		j = U
		goto a
	}
	o = e
	p = u
	j = u>>7 | 1
	goto a
I:
	S = Q
	goto J
L:
	C = 1
	D = T - C
	V = 0
	W = base.B2i32(D == V)
	if W == V {
		A = A + C
		B = B + C
		T = D
		goto K
	}
	Y = D
	Z = W
	goto c
C:
	F = -1
	goto D
E:
	l = 1
	goto F
G:
	X = -1
	goto H
l:
	aa = aV
	goto m
n:
	aW = m.G1
	ab = 0
	if base.B2i32(aW == ab)|base.B2i32(z == ab) != 0 {
		goto M
	}
N:
	aY = m.G1
	if aY == 0 {
		goto O
	}
P:
	goto o
M:
	m.StepsLeft = b - 1
	Fn2079(m, x, i, n)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		al = 0
		goto b
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto P
p:
	I = 1
	m.StepsLeft = b - 1
	a0 = Fn2065(m, w, h, n, I)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == I {
		al = I
		goto b
	}
	J = a0
	goto q
r:
	m.StepsLeft = b
	return J
t:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if a4 < 0 {
		goto Q
	}
	ag = ae
R:
	ah = ag
	goto u
Q:
	ag = 1
	goto R
v:
	aj = p
	goto y
w:
	ai = 0 - j
	goto x
A:
	m.StepsLeft = b
	return ak
}
func Fn2182(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var B, bq, br, bs, bt, bu, q, bv, bw, bx, by, bz, f, c, as, at int32
	var au, bA, bB, bC, bD, bE, bF, bG, V, bH, bI, av, C, D, r, bJ int32
	var aw, bK, ax, s, bL, bM, bN, bO, bP, t, bQ, bR, bS, bT, bU, b int32
	var ay, az, W, E, bV, bW, bX, bY, bZ, b0, b1, X, b2, aA, h, F int32
	var b3, b4, l, G, b5, Y, b6, aB, aC, aD, H, I, b7, aE, aF, b8 int32
	var b9, Z, ca, aG, cb, cc, cd, ce, aH, cf, aI, aJ, J, K, aa, ab int32
	var cg, ch, ci, L, aK, aL, ac, cj, aM, ck, cl, cm, ad, cn, co, aN int32
	var aO, cp, aP, aQ, aR, aS, aT, cq, cr, cs, ct, cu, cv, u, cw, cx int32
	var cy, n, cz, ae, cA, aU, j, af, cB, cC, cD, aV, aW, aX, aY, cE int32
	var ag, ah, ai, cF, cG, cH, cI, cJ, cK, aZ, cL, cM, N, O, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, a0, cV, cW, a1, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, a2, c5, c6, c7, aj, a3, c8, a4, v, d, c9, P, da, w int32
	var ak, db, Q, dc, dd, al, R, a5, a6, de, a7, o, x, a8, a9, df int32
	var ba, S, dg, dh, di, bb, bc, i, dj, bd, dk, be, dl, bf, dm, dn int32
	var do, dp, am, an, y, dq, ao, dr, ap, aq, bg, k, ds, p, T, dt int32
	var bh, bi, U, bj, du, bk, g, dv, bl, z, dw, bm, bn, bo, dx, dy int32
	var dz, dA, dB, dC, A, dD, dE, dF int32
	var dG, ar, bp int64
	B = 0
	bq = m.G1
	if bq == 2 {
		goto n
	}
	f = l0
	c = l1
	as = B
	at = B
	au = B
o:
	bA = m.G1
	if bA == 2 {
		goto p
	}
	V = B
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	C = as
	D = at
	r = au
s:
	bJ = m.G1
	if D != 0 {
		goto t
	}
	aw = 1
u:
	if aw == 0 {
		z = C
		goto d
	}
	bK = m.G1
	ax = 0
	if base.B2i32(bK == ax)|base.B2i32(V == ax) != 0 {
		goto v
	}
	ae = C
w:
	cA = m.G1
	if cA == 0 {
		goto x
	}
	j = ae
	af = D
y:
	cB = m.G1
	if cB == 0 {
		goto z
	}
	ah = j
	ai = af
A:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(V == 1) != 0 {
		goto B
	}
	a4 = ai
C:
	v = ah
	d = a4
e:
	c9 = m.G1
	if c9 == 0 {
		goto D
	}
	bk = v
E:
	g = bk
a:
	dv = m.G1
	if dv == 0 {
		goto F
	}
	bl = g
G:
	z = bl
d:
	dw = m.G1
	if dw == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 20
	bu = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	by = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = bv
	c = bz
	as = bw
	at = bx
	au = by
	goto o
i:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bo
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = r
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 20
	m.StepsLeft = e
	return 0
p:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	V = bG
	goto q
r:
	bI = m.G0
	av = bI - 16
	m.G0 = av
	dG = int64(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	C = 0
	D = base.B2i32(int64(1)<<(uint(dG)%64)&281474976776193 == 0)
	r = av
	goto s
t:
	aw = bJ
	goto u
v:
	s = 0
	bL = m.G1
	if bL == 2 {
		goto I
	}
	b = f
	ay = s
	az = s
	W = s
	E = s
J:
	bV = m.G1
	if bV == 2 {
		goto K
	}
	X = s
L:
	b2 = m.G1
	if b2 == 0 {
		goto M
	}
	h = ay
	F = az
N:
	b3 = m.G1
	if b3 == 0 {
		goto O
	}
	l = F
	G = W
P:
	b5 = m.G1
	if b5 == 0 {
		goto Q
	}
	H = G
	I = E
R:
	b7 = m.G1
	aE = 0
	if base.B2i32(b7 == aE)|base.B2i32(X == aE) != 0 {
		goto S
	}
	Z = h
T:
	ca = m.G1
	if ca == 0 {
		goto U
	}
	aI = Z
	aJ = l
V:
	J = aI
	K = aJ
	aa = H
	ab = I
j:
	cg = m.G1
	if cg == 0 {
		goto W
	}
	L = J
	aK = K
	aL = aa
	ac = ab
X:
	cj = m.G1
	if cj == 0 {
		goto Y
	}
Z:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(X == 1) != 0 {
		goto aa
	}
	aN = ac
ab:
	aO = aN
ac:
	cp = m.G1
	if cp == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cz = m.G1
	if cz == 1 {
		bm = C
		bn = D
		bo = 0
		goto i
	}
	ae = n
	goto w
I:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = bQ
	ay = bU
	az = bR
	W = bS
	E = bT
	goto J
k:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aT
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aS
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	n = 0
	goto b
K:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	X = b1
	goto L
M:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	h = aA
	F = base.B2i32(aA&18 == 0)
	goto N
O:
	if F != 0 {
		L = h
		aK = F
		aL = W
		ac = E
		goto X
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = b4
	G = base.B2i32(h&1024 == 0)
	goto P
Q:
	if G != 0 {
		J = h
		K = l
		aa = G
		ab = E
		goto j
	}
	Y = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = b6 + l
	if aB <= Y {
		goto ae
	}
	aD = aB
af:
	H = aD
	I = Y
	goto R
ae:
	aC = 1
	if h&16 == 0 {
		J = h
		K = l
		aa = aC
		ab = Y
		goto j
	}
	aD = aC
	goto af
S:
	aF = 1
	m.StepsLeft = e - 1
	b8 = Fn1726(m, b, H, aF)
	a = m.M
	e = m.StepsLeft
	b9 = m.G1
	if b9 == aF {
		aP = h
		aQ = l
		aR = H
		aS = I
		aT = 0
		goto k
	}
	Z = b8
	goto T
U:
	if Z != 0 {
		aO = I
		goto ac
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if aG != 0 {
		goto ag
	}
ah:
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aH = cd + ce
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aI = cf & -1537
	aJ = aH
	goto V
ag:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, cb+cc, int32(0), aG)
	goto ah
W:
	ch = J | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ch)
	if K != 0 {
		ci = *(*int32)(unsafe.Add(a, uint32(b)+8))
		n = ci
		goto b
	}
	n = 0
	goto b
Y:
	aM = 514
	if L&aM != aM {
		goto ai
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if ck == 1 {
		cl = *(*int32)(unsafe.Add(a, uint32(b)+8))
		n = cl
		goto b
	}
ai:
	if L&1 == 0 {
		goto Z
	}
	n = 0
	goto b
aa:
	ad = 1
	m.StepsLeft = e - 1
	cn = Fn1677(m, b, ad)
	a = m.M
	e = m.StepsLeft
	co = m.G1
	if co == ad {
		aP = L
		aQ = aK
		aR = aL
		aS = ac
		aT = ad
		goto k
	}
	aN = cn
	goto ab
ad:
	n = aO
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	j = aU
	af = base.B2i32(aU&2 == 0)
	goto y
z:
	if af != 0 {
		goto aj
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if cC == 1 {
		cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
		v = j
		d = cD
		goto e
	}
aj:
	aV = 0
	aW = base.B2i32(j&16 == aV)
	if aW == aV {
		goto ak
	}
	ag = j & 1
	if ag != 0 {
		g = ag
		goto a
	}
	ah = ag
	ai = aW
	goto A
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = base.B2i32(j&1024 == 0)
	if j&1024 == 0 {
		v = aY
		d = aX
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	v = aY
	d = aX + cE
	goto e
B:
	cG = m.G1
	if cG == 2 {
		goto al
	}
	N = f
	O = 1
am:
	cN = m.G1
	cO = m.G1
	if cO == 2 {
		goto an
	}
	a0 = 0
ao:
	if base.B2i32(cN == 0)|base.B2i32(a0 == 0) != 0 {
		goto ap
	}
	a1 = O
aq:
	cX = m.G1
	if cX == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = 1
	c8 = m.G1
	if c8 == a3 {
		bm = ah
		bn = ai
		bo = a3
		goto i
	}
	a4 = aj
	goto C
al:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 8
	cK = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cM = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	N = cL
	O = cM
	goto am
as:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = N
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = O
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	aj = 0
	goto f
an:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	a0 = cU
	goto ao
ap:
	m.StepsLeft = e - 1
	cV = Fn1677(m, N, O)
	a = m.M
	e = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto as
	}
	a1 = cV
	goto aq
ar:
	if a1 != 0 {
		cY = *(*int32)(unsafe.Add(a, uint32(N)+12))
		aj = cY
		goto f
	}
	aj = 0
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d == 0 {
		g = v
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	da = base.B2i32(P == 0)
	if P == 0 {
		g = da
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ak = w & 15
	db = base.B2i32(12 < uint32(ak))
	if 12 < uint32(ak) {
		g = db
		goto a
	}
	Q = int32(uint32(w) >> 4)
	if 192 <= uint32(w) {
		goto at
	}
	al = Q
	R = 1
au:
	a5 = al & 255
	ar = base.I64_extend_i32_u(R) + base.I64_extend_i32_u(al)&255
	if uint64(ar) <= uint64(base.I64_extend_i32_u(d)) {
		p = a5
		T = R
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	de = base.B2i32(uint64(ar) <= uint64(base.I64_extend_i32_u(d-a6)))
	if uint64(ar) <= uint64(base.I64_extend_i32_u(d-a6)) {
		p = a5
		T = R
		goto g
	}
	g = de
	goto a
g:
	dt = base.B2i32(d != p+T)
	if d != p+T {
		g = dt
		goto a
	}
	bh = base.B2i32(2 < uint32(ak))
	if p != 0 {
		goto av
	}
	bi = 1
aw:
	if bi == 0 {
		g = bh
		goto a
	}
	U = 1
	if 7 < uint32(p) {
		z = U
		goto d
	}
	if w&223 != 91 {
		goto ax
	}
ay:
	bj = 0
	m.StepsLeft = e - 1
	du = Fn2195(m, c, bj, d, 1)
	a = m.M
	e = m.StepsLeft
	if du == bj {
		z = U
		goto d
	}
	bk = U
	goto E
az:
	a7 = 0
	o = r + 12
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch Q - 13 {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
	bb = 8
	if uint32(x) <= uint32(bb) {
		goto aC
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if dj != 0 {
		goto aD
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if dk != 0 {
		goto aE
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if dl != 0 {
		goto aF
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if dm != 0 {
		ap = 0
		aq = a7
		goto l
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	am = dn<<16 | do<<24 | dp<<8
	an = bb + i
	y = 9
m:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ao = am | dq
	bp = base.I64_extend_i32_u(y) + (base.I64_extend_i32_u(ao) + base.I64_extend_i32_u(a7))
	if uint64(bp) <= uint64(base.I64_extend_i32_u(x)) {
		ap = y
		aq = ao
		goto l
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint64(base.I64_extend_i32_u(x-dr)) < uint64(bp) {
		goto h
	}
	ap = y
	aq = ao
l:
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	k = ap
c:
	if k == 0 {
		g = Q
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(r)+12))
	p = ds
	T = k
	goto g
at:
	if Q != 12 {
		goto az
	}
	dc = base.B2i32(d == 1)
	if d == 1 {
		g = dc
		goto a
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	al = dd
	R = 2
	goto au
h:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	k = bg
	goto c
aB:
	ba = 4
	if uint32(x) <= uint32(ba) {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(S+2))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(S+1))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(S+3))))
	am = dg<<16 | dh<<24 | di<<8
	an = ba + S
	y = 5
	goto m
aA:
	a8 = 2
	if uint32(x) <= uint32(a8) {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(a9+1))))
	am = df << 8
	an = a9 + a8
	y = 3
	goto m
aC:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	k = bc
	goto c
aD:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	k = bd
	goto c
aE:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	k = be
	goto c
aF:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	k = bf
	goto c
av:
	bi = bh
	goto aw
ax:
	if uint32((w-58)&255) < 246 {
		z = U
		goto d
	}
	goto ay
F:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	bl = 0
	goto G
H:
	m.G0 = r + 16
	m.StepsLeft = e
	return z
}
func Fn2256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, P, Q, R, S, T, i, U, V, W, X, Y, g, f, c, B int32
	var C, Z, aa, ab, ac, ad, ae, af, h, ag, ah, ai, p, q, aj, D int32
	var ak, al, e, am, an, r, ao, E, ap, aq, w, ar, as, F, G, at int32
	var au, av, H, s, d, aw, ax, ay, az, aA, aB, I, J, x, aC, aD int32
	var aE, y, aF, aG, t, aH, aI, u, aJ, aK, aL, z, aM, aN, aO, aP int32
	var aQ, K, L, N, O, aR, aS, A, aT, aU, aV, j, k, l, n, aW int32
	var aX, aY, aZ, a0, a1, o, a2, a3, a4 int32
	_, _ = aN, aP
	v = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	g = l0
	f = l1
	c = l2
	B = v
	C = v
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	h = v
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	p = B
	q = C
h:
	aj = m.G1
	D = 0
	if base.B2i32(aj == D)|base.B2i32(h == D) != 0 {
		goto i
	}
	e = p
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	r = g
l:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	w = r
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	s = w
	d = f
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	x = s
t:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	y = x
b:
	aF = m.G1
	if aF == 0 {
		goto x
	}
	t = y
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	u = t
A:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
	z = d
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	L = u
E:
	N = L
	O = z
F:
	aR = m.G1
	if aR == 0 {
		goto G
	}
	A = N
H:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
J:
	aV = m.G1
	if aV == 0 {
		goto K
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
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = U
	f = Y
	c = V
	B = W
	C = X
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = n
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = q
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 20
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
	h = af
	goto f
g:
	if c != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(f)))
		ai = *(*int32)(unsafe.Add(a, uint32(c)))
		p = ai
		q = ah
		goto h
	}
	m.StepsLeft = b
	return f
i:
	m.StepsLeft = b - 1
	ak = Fn2382(m, g, f, p, q)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		j = g
		k = f
		l = p
		n = 0
		goto a
	}
	e = ak
	goto j
k:
	if e != 0 {
		w = g
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	r = an
	goto l
m:
	m.StepsLeft = b - 1
	Fn2119(m, r, c)
	a = m.M
	b = m.StepsLeft
	E = 1
	ap = m.G1
	if ap == E {
		j = r
		k = f
		l = e
		n = E
		goto a
	}
	goto n
o:
	m.StepsLeft = b
	return f
q:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	F = as * 48
	if F != 0 {
		goto L
	}
M:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	av = at | au&64
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(av)
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	s = base.B2i32(H == 0)
	d = H
	goto r
L:
	G = 8
	base.MemoryCopy(m, e+q*48+G, c+G, F)
	goto M
s:
	if s != 0 {
		y = s
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ax) <= uint32(c) {
		goto N
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(ay) <= uint32(c) {
		goto O
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(aA)) {
		aB = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = aB
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return e
	}
N:
	I = *(*int32)(unsafe.Add(a, uint32(d)+552))
	J = base.B2i32(I == 0)
	if I == 0 {
		y = J
		goto b
	}
	x = J
	goto t
O:
	az = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return e
u:
	m.StepsLeft = b - 1
	Fn1663(m, d, c)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		j = x
		k = d
		l = e
		n = 2
		goto a
	}
	goto v
w:
	m.StepsLeft = b
	return e
x:
	aG = *(*int32)(unsafe.Add(a, _consts[16]))
	t = base.B2i32(aG == 0)
	goto y
z:
	if t != 0 {
		N = t
		O = d
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, _consts[18]))
	u = aI
	goto A
B:
	m.StepsLeft = b - 1
	aK = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = u
		k = d
		l = e
		n = 3
		goto a
	}
	z = aK
	goto C
D:
	aN = 18699368
	aO = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = aO - z
	aP = 18699404
	aQ = *(*int32)(unsafe.Add(a, _consts[20]))
	K = aQ - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = K
	L = K
	goto E
G:
	aS = *(*int32)(unsafe.Add(a, _consts[17]))
	A = aS
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		j = A
		k = O
		l = e
		n = 4
		goto a
	}
	goto J
K:
	m.StepsLeft = b
	return e
}
func Fn2396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ah, ai, aj, ak, al, j, am, an, ao, ap, aq, ar, as, f, g int32
	var s, F, G, H, I, at, au, av, aw, ax, ay, az, z, aA, aB, J int32
	var K, A, k, c, aC, w, t, aD, L, B, aE, N, aF, aG, O, aH int32
	var aI, aJ, P, aK, d, aL, u, aM, Q, aN, R, S, C, T, aO, U int32
	var V, aP, x, D, E, aQ, W, aR, aS, aT, X, h, i, e, aU, v int32
	var Y, aV, aW, Z, aa, l, n, p, aX, aY, aZ, ab, a0, a1, ac, q int32
	var a2, ad, ae, af, ag, a3, a4, a5, a6, a7, a8, o, a9, ba, bb int32
	var y int64
	r = 0
	ah = m.G1
	if ah == 2 {
		goto f
	}
	f = l0
	g = l1
	s = l2
	F = r
	G = r
	H = r
	I = r
g:
	at = m.G1
	if at == 2 {
		goto h
	}
	z = r
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	A = F
	k = H
	c = I
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	x = A
	D = G
	E = c
m:
	aQ = m.G1
	W = 0
	if base.B2i32(aQ == W)|base.B2i32(z == W) != 0 {
		goto n
	}
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	X = E
q:
	h = x
	i = D
	e = X
a:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	Z = h
	aa = i
s:
	l = Z
	n = aa
	p = e
b:
	aX = m.G1
	if aX == 0 {
		goto t
	}
u:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(z == 1) != 0 {
		goto v
	}
w:
	a1 = m.G1
	if a1 != 0 {
		goto x
	}
	ac = 1
y:
	q = ac
c:
	a2 = m.G1
	if a2 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 28
	al = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+20))
	as = *(*int32)(unsafe.Add(a, uint32(j)+24))
	f = am
	g = an
	s = ao
	F = ap
	G = aq
	H = as
	I = ar
	goto g
d:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ag
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = k
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 28
	m.StepsLeft = b
	return 0
h:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	z = az
	goto i
j:
	aB = m.G0
	J = aB - 32
	m.G0 = J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+43)))
	A = base.B2i32(K != 1)
	k = J
	c = K
	goto k
l:
	if A == 0 {
		goto A
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aL = base.B2i32(d&4097 == 0)
	if d&4097 == 0 {
		h = aL
		i = d
		e = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int64)(unsafe.Add(a, uint32(u)+32))
	if d&1 != 0 {
		goto B
	}
	aN = base.B2i32(y&268435456 == 0)
	if y&268435456 == 0 {
		h = aN
		i = d
		e = c
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+428))
	if R != 0 {
		h = R
		i = d
		e = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)+220))
	if S != 0 {
		h = S
		i = d
		e = c
		goto a
	}
	C = 16901726
	T = *(*int32)(unsafe.Add(a, uint32(u)+408))
	aO = base.B2i32(T <= 0)
	if T <= 0 {
		l = C
		n = aO
		p = c
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)+432))
	V = base.B2i32(U == 0)
	if U == 0 {
		h = C
		i = V
		e = c
		goto a
	}
	l = C
	n = V
	p = c
	goto b
C:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aP
	x = k + 16
	D = P
	E = t
	goto m
A:
	w = *(*int32)(unsafe.Add(a, uint32(g)+52))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if t != aD {
		goto D
	}
	N = w
E:
	aF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	O = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	if O == 0 {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if aH != 0 {
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	if aI&32 != 0 {
		goto e
	}
	q = 0
	goto c
D:
	L = w
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(L)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if t != aE {
		L = B
		goto G
	}
	N = B
	goto E
F:
	l = 16901726
	n = O
	p = t
	goto b
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+32))
	P = int32(uint32(aJ)>>7) & 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+18)))
	if uint32(P) < uint32(aK) {
		goto C
	}
	q = 0
	goto c
B:
	aM = base.B2i32(y&268435457 == 1)
	if y&268435457 == 1 {
		h = aM
		i = d
		e = c
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if Q != 0 {
		h = Q
		i = d
		e = c
		goto a
	}
	l = 16901726
	n = d
	p = c
	goto b
n:
	m.StepsLeft = b - 1
	Fn1725(m, f, 16982167, x)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		ad = x
		ae = D
		af = E
		ag = 0
		goto d
	}
	goto o
p:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+43)))
	X = aT
	goto q
r:
	v = 0
	if e&255 != 2 {
		q = v
		goto c
	}
	Y = 16783807
	if s == 0 {
		l = Y
		n = v
		p = e
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(s)+10)))
	if aV == 0 {
		q = v
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if aW != 0 {
		q = v
		goto c
	}
	Z = Y
	aa = v
	goto s
t:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	goto u
v:
	m.StepsLeft = b - 1
	Fn1725(m, f, l, k)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a0 = m.G1
	if a0 == ab {
		ad = l
		ae = n
		af = p
		ag = ab
		goto d
	}
	goto w
x:
	ac = n
	goto y
z:
	m.G0 = k + 32
	m.StepsLeft = b
	return q
}
func Fn2418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, ar, as, at, au, av, f, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var c, e, p, B, T, U, V, j, k, aF, aG, aH, aI, aJ, aK, aL int32
	var q, aM, aN, W, X, r, h, n, aO, aP, s, aQ, Y, aR, aS, b int32
	var aT, Z, aU, aV, aW, aa, t, u, v, aX, aY, ab, aZ, a0, ac, ad int32
	var ae, af, C, a1, w, ag, D, E, F, a2, a3, x, y, a4, ah, ai int32
	var aj, ak, al, am, an, ao, a5, z, G, o, H, I, J, a6, a7, K int32
	var a8, ap, a9, ba, aq, A, bb, L, N, O, P, Q, R, S, bc, bd int32
	var be, bf, bg, bh, g, bi, bj, bk int32
	var l int64
	i = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	c = l0
	e = l1
	p = l2
	B = l3
	T = i
	U = i
	V = i
	j = i
	k = i
e:
	aF = m.G1
	if aF == 2 {
		goto f
	}
	q = i
g:
	aM = m.G1
	if aM == 0 {
		goto h
	}
	r = T
	h = U
	n = V
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	s = r
k:
	aQ = m.G1
	Y = 0
	if base.B2i32(aQ == Y)|base.B2i32(q == Y) != 0 {
		goto l
	}
	b = s
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	t = h
	u = j
	v = k
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
q:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
s:
	a0 = m.G1
	if a0 == 0 {
		goto t
	}
	ad = c
	ae = t
u:
	af = ad
	C = ae
v:
	a1 = m.G1
	if a1 == 0 {
		goto w
	}
	w = af
	ag = b
	D = C
	E = u
	F = v
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	ah = e
	ai = ag
z:
	aj = w
	ak = ah
	al = ai
	am = D
	an = E
	ao = F
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	z = aj
	G = ak
	o = al
	H = am
	I = an
	J = ao
c:
	a6 = m.G1
	if a6 == 0 {
		goto C
	}
	K = z
D:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(q == 2) != 0 {
		goto E
	}
	aq = o
F:
	A = aq
a:
	bb = m.G1
	if bb == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 36
	av = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aw
	e = aE
	p = ax
	B = ay
	T = az
	U = aA
	V = aB
	j = aC
	k = aD
	goto e
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = S
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = R
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 36
	m.StepsLeft = d
	return 0
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	q = aL
	goto g
h:
	aN = m.G0
	W = aN - 16
	m.G0 = W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	r = X
	h = base.B2i32(X == 177)
	n = W
	goto i
j:
	if h != 0 {
		w = c
		ag = r
		D = h
		E = j
		F = k
		goto x
	}
	if r == 139 {
		aP = *(*int32)(unsafe.Add(a, uint32(c)))
		s = aP
		goto k
	}
	z = c
	G = e
	o = e
	H = h
	I = j
	J = k
	goto c
l:
	m.StepsLeft = d - 1
	aR = Fn1684(m, s, 52)
	a = m.M
	d = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		L = c
		N = e
		O = s
		P = h
		Q = j
		R = k
		S = 0
		goto b
	}
	b = aR
	goto m
n:
	if b == 0 {
		aj = c
		ak = e
		al = b
		am = h
		an = j
		ao = k
		goto A
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aU = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(aU)
	aV = 178
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(aW)+140))
	t = 131072
	u = aa
	v = base.B2i32(Z < aa)
	goto o
p:
	if v != 0 {
		af = c
		C = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	goto q
r:
	m.StepsLeft = d - 1
	Fn1725(m, c, 16970054, n)
	a = m.M
	d = m.StepsLeft
	ab = 1
	aZ = m.G1
	if aZ == ab {
		L = c
		N = e
		O = b
		P = t
		Q = u
		R = v
		S = ab
		goto b
	}
	goto s
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = ac
	ae = ac | 131072
	goto u
w:
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	A = b
	goto a
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = a3 + p<<4 + 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+242)))
	if 2 <= uint32(a4) {
		goto H
	}
	if y != 0 {
		z = w
		G = x
		o = y
		H = D
		I = E
		J = F
		goto c
	}
	ah = x
	ai = y
	goto z
H:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	A = y
	goto a
B:
	A = 0
	goto a
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	K = a7
	goto D
E:
	ap = 0
	m.StepsLeft = d - 1
	a9 = Fn2311(m, K, o, ap, ap)
	a = m.M
	d = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		L = K
		N = G
		O = o
		P = H
		Q = I
		R = J
		S = 2
		goto b
	}
	aq = a9
	goto F
G:
	m.G0 = n + 16
	m.StepsLeft = d
	return A
}
func Fn2464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ak, al, am, an, ao, g, ap, aq, ar, as, at, au, c, j, n int32
	var K, L, N, av, aw, ax, ay, az, aA, aB, o, aC, aD, O, P, p int32
	var q, d, aE, h, y, Q, R, aF, S, T, U, V, z, W, aG, f int32
	var r, s, aH, X, aI, aJ, t, aK, Y, aL, aM, Z, aN, A, aa, B int32
	var aO, ab, C, k, u, aP, ac, aQ, ad, ae, aR, af, e, aS, aT, ag int32
	var aU, v, aV, w, D, aW, x, E, ah, F, aX, aY, aZ, a0, ai, aj int32
	var a1, G, H, I, J, a2, a3, a4, a5, a6, a7, i, a8, a9, ba int32
	l = 0
	ak = m.G1
	if ak == 2 {
		goto f
	}
	c = l0
	j = l1
	n = l2
	K = l
	L = l
	N = l
g:
	av = m.G1
	if av == 2 {
		goto h
	}
	o = l
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	p = K
	q = L
	d = N
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	f = j
	r = p
	s = q
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	t = r
o:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(o == Y) != 0 {
		goto p
	}
	Z = t
q:
	aN = m.G1
	if aN == 0 {
		goto r
	}
	aa = Z
s:
	B = aa
c:
	aO = m.G1
	if aO != 0 {
		goto t
	}
	ab = f
u:
	C = f
	k = ab
	u = s
d:
	aP = m.G1
	if aP == 0 {
		goto v
	}
	e = C
w:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	v = u
y:
	aV = m.G1
	if aV == 0 {
		goto z
	}
	E = e
	ah = k
	F = v
A:
	aX = m.G1
	if aX == 0 {
		goto B
	}
C:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(o == 2) != 0 {
		goto D
	}
	ai = F
E:
	aj = ai
F:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)+20))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ap
	j = au
	n = aq
	K = ar
	L = as
	N = at
	goto g
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = J
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 24
	m.StepsLeft = b
	return 0
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	o = aB
	goto i
j:
	aD = m.G0
	O = aD - 32
	m.G0 = O
	P = 0
	p = P
	q = base.B2i32(j == P)
	d = O
	goto k
l:
	if q != 0 {
		C = j
		k = p
		u = q
		goto d
	}
	h = j
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if y&532480 == 0 {
		W = y
		goto e
	}
	Q = 0
	R = base.B2i32(y&524288 == Q)
	if R == Q {
		goto I
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	T = base.B2i32(S != 114)
	if S != 114 {
		W = T
		goto e
	}
	U = T
	V = h + 12
J:
	z = *(*int32)(unsafe.Add(a, uint32(V)))
	if z != 0 {
		h = z
		goto H
	}
	C = z
	k = p
	u = U
	goto d
e:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	f = h
	r = base.B2i32(aG&128 == 0)
	s = W
	goto m
I:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	U = R
	V = aF + 8
	goto J
n:
	if r != 0 {
		B = r
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aI = base.B2i32(X == 176)
	if X == 176 {
		B = aI
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1161
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1162
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	aJ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(aJ)
	t = d + 4
	goto o
p:
	m.StepsLeft = b - 1
	aL = Fn1844(m, t, f)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		G = f
		H = t
		I = s
		J = 0
		goto a
	}
	Z = aL
	goto q
r:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if A != 0 {
		E = f
		ah = A
		F = s
		goto A
	}
	aa = A
	goto s
t:
	ab = B
	goto u
v:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if ac == 0 {
		goto K
	}
	ae = ac - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ae)
	aR = *(*int32)(unsafe.Add(a, uint32(ae&255<<2+c)+132))
	af = aR
L:
	e = af
	goto w
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ad = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	af = ad
	goto L
x:
	m.StepsLeft = b - 1
	aT = Fn2422(m, c, k, e)
	a = m.M
	b = m.StepsLeft
	ag = 1
	aU = m.G1
	if aU == ag {
		G = e
		H = k
		I = u
		J = ag
		goto a
	}
	v = aT
	goto y
z:
	if e == v {
		goto M
	}
	w = 0
	if e == w {
		x = w
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(D) {
		x = w
		goto b
	}
	aW = D + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(D<<2+c)+132)) = e
	x = w
b:
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	aj = v
	goto F
M:
	x = e
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto C
D:
	m.StepsLeft = b - 1
	aZ = Fn2467(m, c, E, -1)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		G = E
		H = ah
		I = F
		J = 2
		goto a
	}
	ai = aZ
	goto E
G:
	m.G0 = d + 32
	m.StepsLeft = b
	return aj
}
func Fn2503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, W, X, Y, Z, aa, d, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, g, i, u, v, G, H, I, J, K, L, al, am, an, ao, ap int32
	var aq, ar, j, as, at, N, O, au, B, c, h, C, av, aw, ax, ay int32
	var az, aA, w, x, y, D, aB, P, aC, aD, l, aE, k, aF, n, aG int32
	var aH, Q, aI, o, aJ, aK, z, aL, aM, aN, R, E, A, aO, aP, aQ int32
	var aR, S, p, aS, aT, aU, aV, T, U, V, aW, F, aX, q, r, s int32
	var t, aY, aZ, a0, a1, a2, a3, e, a4, a5, a6 int32
	f = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	g = l0
	i = l1
	u = l2
	v = l3
	G = f
	H = f
	I = f
	J = f
	K = f
	L = f
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	j = f
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	B = G
	c = H
	h = I
	C = J
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	w = B
	x = C
	y = K
	D = L
j:
	aB = m.G1
	P = 0
	if base.B2i32(aB == P)|base.B2i32(j == P) != 0 {
		goto k
	}
	l = w
l:
	aE = m.G1
	if aE != 0 {
		goto m
	}
	k = base.B2i32(l != 1)
n:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	n = i
p:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	o = l
r:
	aJ = m.G1
	if aJ == 0 {
		goto s
	}
	z = n
t:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	R = o
v:
	E = z
	A = R
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
y:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
A:
	aR = m.G1
	if aR == 0 {
		goto B
	}
	S = E
	p = A
C:
	aS = m.G1
	if aS|p&-3 == 0 {
		F = p
		goto b
	}
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
E:
	aV = m.G1
	if aV != 0 {
		goto F
	}
	T = 1
G:
	U = p
	V = T
H:
	aW = m.G1
	if aW == 0 {
		goto I
	}
J:
	F = U
b:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 40
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ab
	i = ak
	u = ac
	v = ad
	G = ae
	H = af
	I = ag
	J = ah
	K = ai
	L = aj
	goto d
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = t
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = D
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 40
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
	j = ar
	goto f
g:
	at = m.G0
	N = at - 48
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(O)+201)))
	B = 0
	c = N
	h = O
	C = au
	goto h
i:
	if C != 0 {
		F = B
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+v<<4)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+280))
	az = *(*int32)(unsafe.Add(a, uint32(h)+388))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+392))
	w = aA
	x = ax
	y = ay
	D = az
	goto j
k:
	m.StepsLeft = b - 1
	aC = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, w, 20, i, u, x, y)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		q = i
		r = w
		s = y
		t = 0
		goto a
	}
	l = aC
	goto l
m:
	k = y
	goto n
o:
	if k != 0 {
		S = i
		p = l
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	n = c + 32
	goto p
q:
	m.StepsLeft = b - 1
	aH = Fn1689(m, 16812285, n)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aI = m.G1
	if aI == Q {
		q = n
		r = l
		s = k
		t = Q
		goto a
	}
	o = aH
	goto r
s:
	if v == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	z = c + 16
	goto t
L:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aK < 3 {
		E = n
		A = o
		goto w
	}
	goto M
u:
	m.StepsLeft = b - 1
	aM = Fn1689(m, 16777455, z)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		q = z
		r = o
		s = k
		t = 2
		goto a
	}
	R = aM
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto y
z:
	m.StepsLeft = b - 1
	Fn1725(m, g, 16897383, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		q = E
		r = A
		s = k
		t = 3
		goto a
	}
	goto A
B:
	U = 1
	V = 23
	goto H
D:
	m.StepsLeft = b - 1
	Fn1725(m, g, 16840283, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		q = S
		r = p
		s = k
		t = 4
		goto a
	}
	goto E
F:
	T = h
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V
	goto J
K:
	m.G0 = c + 48
	m.StepsLeft = b
	return F
}
func Fn2604(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aE, aF, aG, aH, aI, f, aJ, aK, aL, aM, aN, aO, d, c, I int32
	var J, K, L, aP, aQ, aR, aS, aT, aU, aV, v, aW, N, aX, w, g int32
	var O, aY, P, aZ, x, Q, a0, k, y, z, a1, R, S, T, e, U int32
	var a2, V, a3, W, X, a4, Y, l, A, B, a5, Z, a6, a7, a8, a9 int32
	var n, o, p, ba, aa, ab, bb, bc, C, bd, ac, ad, ae, af, be, bf int32
	var bg, bh, bi, ag, bj, q, ah, ai, D, r, s, aj, bk, bl, bm, ak int32
	var E, F, t, al, am, an, ao, ap, aq, ar, G, as, at, bn, bo, bp int32
	var u, H, bq, br, au, bs, av, bt, aw, j, bu, ax, ay, az, aA, aB int32
	var aC, aD, bv, bw, bx, by, bz, bA, h, bB, bC, bD int32
	i = 0
	aE = m.G1
	if aE == 2 {
		goto e
	}
	d = l0
	c = l1
	I = i
	J = i
	K = i
	L = i
f:
	aP = m.G1
	if aP == 2 {
		goto g
	}
	v = i
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	w = I
	g = J
	O = K
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	k = w
	y = O
	z = L
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	R = y
n:
	S = k
	T = g
	e = R
	U = z
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	l = S
	A = T
	B = U
q:
	a5 = m.G1
	if a5 == 0 {
		goto r
	}
	n = l
	o = A
	p = B
s:
	ba = m.G1
	aa = 0
	if base.B2i32(ba == aa)|base.B2i32(v == aa) != 0 {
		goto t
	}
	C = n
u:
	bd = m.G1
	if C != 0 {
		goto v
	}
	ac = 1
w:
	if ac == 0 {
		j = o
		goto a
	}
	ad = C
	ae = o
	af = p
x:
	be = m.G1
	if be == 0 {
		goto y
	}
	an = ad
	ao = ae
	ap = e
	aq = af
z:
	ar = an
	G = ao
	as = ap
	at = aq
A:
	bn = m.G1
	if bn == 0 {
		goto B
	}
	u = d
	H = c
C:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(v == 1) != 0 {
		goto D
	}
	av = u
E:
	bt = m.G1
	if bt != 0 {
		goto F
	}
	aw = base.B2i32(av == 0)
G:
	j = aw
a:
	bu = m.G1
	if bu == 0 {
		goto H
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
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = aJ
	c = aO
	I = aK
	J = aL
	K = aM
	L = aN
	goto f
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aD
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aC
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 24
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
	v = aV
	goto h
i:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	w = base.B2i32(N != aX)
	g = 0
	O = N
	goto j
k:
	if w != 0 {
		j = g
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d)+52)))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	if P != aZ {
		j = g
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	a0 = base.B2i32(x != Q)
	if x != Q {
		j = g
		goto a
	}
	k = base.B2i32(P == 0)
	y = a0
	z = x
	goto l
m:
	if k != 0 {
		ar = k
		G = g
		as = y
		at = z
		goto A
	}
	R = 0
	goto n
p:
	V = e << 1
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V+a3))))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(X+V))))
	Y = base.B2i32(W == a4)
	if Y != 0 {
		l = base.B2i32(W != 65534)
		A = Y
		B = X
		goto q
	}
	m.StepsLeft = b
	return 0
r:
	if l != 0 {
		ad = l
		ae = A
		af = B
		goto x
	}
	Z = e << 4
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z+a6)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+Z)+8))
	n = a9
	o = 0
	p = a7
	goto s
t:
	ab = 0
	m.StepsLeft = b - 1
	bb = Fn2472(m, ab, p, n, -1)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ax = d
		ay = c
		az = n
		aA = o
		aB = e
		aC = p
		aD = ab
		goto b
	}
	C = bb
	goto u
v:
	ac = bd
	goto w
y:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e+bf))))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e+bh))))
	if bg != bi {
		goto I
	}
	ag = e << 2
	bj = *(*int32)(unsafe.Add(a, uint32(d)+32))
	q = *(*int32)(unsafe.Add(a, uint32(ag+bj)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+ag)))
	if ai == 0 {
		goto J
	}
	if q == 0 {
		goto K
	}
	D = ai
	r = q
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if s == aj {
		goto M
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[21]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[21]))))
	if bl == bm {
		goto c
	}
	m.StepsLeft = b
	return 0
I:
	m.StepsLeft = b
	return 0
d:
	t = e + 1
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	am = base.B2i32(uint32(t) < uint32(al))
	if uint32(t) < uint32(al) {
		S = am
		T = E
		e = t
		U = F
		goto o
	}
	an = am
	ao = E
	ap = t
	aq = F
	goto z
J:
	if q == 0 {
		E = q
		F = ah
		goto d
	}
	m.StepsLeft = b
	return 0
K:
	m.StepsLeft = b
	return 0
c:
	ak = 1
	D = D + ak
	r = r + ak
	goto L
M:
	bk = base.B2i32(s == 0)
	if s == 0 {
		E = r
		F = bk
		goto d
	}
	goto c
B:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+36))
	u = bp
	H = bo
	goto C
D:
	m.StepsLeft = b - 1
	br = Fn2472(m, 0, H, u, -1)
	a = m.M
	b = m.StepsLeft
	au = 1
	bs = m.G1
	if bs == au {
		ax = u
		ay = H
		az = ar
		aA = G
		aB = as
		aC = at
		aD = au
		goto b
	}
	av = br
	goto E
F:
	aw = G
	goto G
H:
	m.StepsLeft = b
	return j
}
func Fn2847(m *base.Module, l0 int32, l1 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, ar, as, at, au, av, h, aw, ax, ay, az, aA, e, E, V, t int32
	var W, aB, aC, aD, aE, aF, aG, aH, g, aI, aJ, u, v, w, aK, X int32
	var aL, aM, q, aN, aO, b, aP, F, aQ, aR, Y, aS, G, aT, Z, H int32
	var I, aU, aV, aW, J, aX, K, aY, r, x, aZ, a0, f, y, a1, aa int32
	var a2, a3, a4, s, a5, a6, a7, z, a8, L, a9, ba, ab, bb, ac, N int32
	var bc, O, bd, be, bf, bg, bh, ad, bi, bj, d, A, bk, bl, bm, bn int32
	var bo, bp, bq, ae, br, bs, B, af, bt, bu, ag, C, bv, ah, bw, P int32
	var Q, R, bx, ai, by, bz, aj, bA, bB, bC, bD, bE, bF, bG, bH, ak int32
	var bI, bJ, bK, S, bL, T, bM, al, am, an, bN, ao, bO, ap, D, bP int32
	var i, j, k, l, n, bQ, bR, bS, bT, bU, bV, o, bW, bX, bY int32
	var bZ, U, b0, aq int64
	p = 0
	ar = m.G1
	if ar == 2 {
		goto e
	}
	e = l0
	U = l1
	E = p
	V = p
	t = p
	W = p
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	g = p
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	v = V
	w = W
j:
	aK = m.G1
	X = 0
	if base.B2i32(aK == X)|base.B2i32(g == X) != 0 {
		goto k
	}
	q = E
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	b = v
n:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	Y = q
p:
	aS = m.G1
	if aS == 0 {
		goto q
	}
	H = Y
	I = t
r:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	J = H
t:
	aX = m.G1
	if aX == 0 {
		goto u
	}
	r = J
	x = I
v:
	aZ = m.G1
	if aZ == 0 {
		goto w
	}
	f = e
	y = r
x:
	a1 = m.G1
	if y != 0 {
		goto y
	}
	aa = 1
z:
	if aa != 0 {
		goto A
	}
B:
	a4 = m.G1
	if a4 != 0 {
		goto C
	}
	s = 0
D:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 4) != 0 {
		goto E
	}
	z = x
F:
	a8 = m.G1
	if a8 == 0 {
		goto G
	}
	N = b
H:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 5) != 0 {
		goto I
	}
	T = s
J:
	bM = m.G1
	if bM == 0 {
		D = T
		goto b
	}
	al = f
	am = T
	an = N
K:
	bN = m.G1
	if bN == 0 {
		goto L
	}
M:
	ao = am
N:
	bO = m.G1
	if bO != 0 {
		goto O
	}
	ap = 0
P:
	D = ap
b:
	bP = m.G1
	if bP == 0 {
		goto Q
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
	h = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	az = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bZ = *(*int64)(unsafe.Add(a, uint32(h)+4))
	e = aw
	U = bZ
	E = ay
	V = ax
	t = az
	W = aA
	goto f
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = n
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = w
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 28
	m.StepsLeft = c
	return 0
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	g = aH
	goto h
i:
	aJ = m.G0
	u = aJ - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	v = u + 12
	w = u
	goto j
k:
	m.StepsLeft = c - 1
	aL = Fn2814(m, e, 3, v)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		i = e
		j = E
		k = v
		l = t
		n = 0
		goto a
	}
	q = aL
	goto l
m:
	if q != 0 {
		D = q
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b = aO
	goto n
o:
	F = 1
	m.StepsLeft = c - 1
	aQ = Fn1827(m, b, F, U)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == F {
		i = e
		j = q
		k = b
		l = t
		n = F
		goto a
	}
	Y = aQ
	goto p
q:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(G)+108))
	Z = aT + 1
	*(*int32)(unsafe.Add(a, uint32(G)+108)) = Z
	H = G
	I = Z
	goto r
s:
	m.StepsLeft = c - 1
	aV = Fn1714(m, b)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		i = e
		j = H
		k = b
		l = I
		n = 2
		goto a
	}
	J = aV
	goto t
u:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(K)+108))
	*(*int32)(unsafe.Add(a, uint32(K)+108)) = aY - 1
	r = base.B2i32(J == 100)
	x = K
	goto v
w:
	if r != 0 {
		al = e
		am = r
		an = b
		goto K
	}
	if b == 0 {
		ao = r
		goto N
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	f = a0
	y = base.B2i32(b0 <= 0)
	goto x
y:
	aa = a1
	goto z
A:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
S:
	goto B
R:
	m.StepsLeft = c - 1
	Fn1722(m, f, b)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		i = f
		j = y
		k = b
		l = x
		n = 3
		goto a
	}
	goto S
C:
	s = y
	goto D
E:
	m.StepsLeft = c - 1
	a6 = Fn1723(m, b)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		i = f
		j = s
		k = b
		l = x
		n = 4
		goto a
	}
	z = a6
	goto F
G:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(a9)
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ba = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(ba)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	if z == L {
		goto T
	}
	ac = b
U:
	N = ac
	goto H
T:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	bb = base.B2i32(ab == 0)
	if ab == 0 {
		D = s
		goto b
	}
	ac = bb
	goto U
I:
	O = 0
	bd = m.G1
	if bd == 2 {
		goto V
	}
	d = f
	A = z
W:
	bk = m.G1
	if bk == 2 {
		goto X
	}
	ae = O
Y:
	br = m.G1
	if br == 0 {
		goto Z
	}
	B = O
	af = O
aa:
	bt = m.G1
	if bt == 0 {
		goto ab
	}
	R = A
ac:
	bx = m.G1
	ai = 0
	if base.B2i32(bx == ai)|base.B2i32(ae == ai) != 0 {
		goto ad
	}
ae:
	bz = m.G1
	if bz == 0 {
		goto af
	}
	aj = R
ag:
	bA = m.G1
	if bA == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bL = m.G1
	if bL == 1 {
		i = f
		j = s
		k = N
		l = z
		n = 5
		goto a
	}
	T = S
	goto J
V:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	bj = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	d = bi
	A = bj
	goto W
ai:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = d
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = R
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	S = 0
	goto c
X:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ae = bq
	goto Y
Z:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	B = bs
	af = base.B2i32(A == 3082)
	goto aa
ab:
	if af|B&255 == 0 {
		aj = A
		goto ag
	}
	bu = base.B2i32(B&255 == 0)
	if B&255 == 0 {
		Q = bu
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if ag != 0 {
		Q = ag
		goto d
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = C
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(C)
	bv = *(*int32)(unsafe.Add(a, uint32(d)+328))
	ah = bv - 1
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = ah
	if ah == C {
		goto aj
	}
	P = C
ak:
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(P)
	Q = P
d:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 7
	R = Q
	goto ac
aj:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+334)))
	P = bw
	goto ak
ad:
	m.StepsLeft = c - 1
	Fn1732(m, d, 7)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto ai
	}
	goto ae
af:
	S = 7
	goto c
ah:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+72))
	S = aj & bB
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = an
	goto M
O:
	ap = ao
	goto P
Q:
	m.G0 = w + 16
	m.StepsLeft = c
	return D
}
func Fn2995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aa, ab, ac, ad, ae, o, af, ag, ah, ai, aj, t, u, d, K int32
	var L, ak, al, am, an, ao, ap, aq, e, ar, as, v, N, w, p, at int32
	var O, au, av, c, aw, ax, x, q, ay, P, az, Q, aA, y, aB, aC int32
	var f, aD, aE, aF, E, aG, aH, s, R, aI, aJ, aK, aL, aM, aN, S int32
	var z, A, aO, aP, B, aQ, aR, C, aS, aT, aU, F, aV, aW, aX, aY int32
	var aZ, T, U, V, W, a0, a1, G, a2, a3, X, a4, h, i, j, k int32
	var l, a5, a6, a7, a8, a9, ba, r, bb, bc, bd int32
	var be, Y, Z, g, bf, H, I, J, n int64
	_, _ = aW, aY
	D = 0
	aa = m.G1
	if aa == 2 {
		goto b
	}
	t = l0
	u = l1
	d = l2
	K = D
	L = D
	Y = 0
c:
	ak = m.G1
	if ak == 2 {
		goto d
	}
	e = D
e:
	ar = m.G1
	if ar == 0 {
		goto f
	}
	w = K
	p = L
	g = Y
g:
	at = m.G1
	O = 0
	if base.B2i32(at == O)|base.B2i32(e == O) != 0 {
		goto h
	}
	c = t
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	x = u
	q = w
k:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
	y = x
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	f = y
o:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 2) != 0 {
		goto p
	}
	E = q
q:
	aG = m.G1
	aH = m.G1
	if aH != 0 {
		goto r
	}
	s = base.B2i32(E != 100)
s:
	if s != 0 {
		goto t
	}
	R = 1
u:
	if R != 0 {
		goto v
	}
	I = g
w:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 4) != 0 {
		goto x
	}
	S = f
y:
	z = S
	A = s
	J = I
z:
	aO = m.G1
	if aO == 0 {
		goto A
	}
	B = d
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	C = B
D:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 5) != 0 {
		goto E
	}
	F = A
F:
	aV = m.G1
	if aV == 0 {
		goto G
	}
	U = C
H:
	V = U
	W = F
I:
	a0 = m.G1
	if a0 == 0 {
		goto J
	}
	G = V
K:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 6) != 0 {
		goto L
	}
M:
	X = z
N:
	a4 = m.G1
	if a4 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 28
	ae = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+16))
	be = *(*int64)(unsafe.Add(a, uint32(o)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	t = af
	u = aj
	d = ag
	K = ah
	L = ai
	Y = be
	goto c
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = l
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = n
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 28
	m.StepsLeft = b
	return 0
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	e = aq
	goto e
f:
	as = m.G0
	v = as - 16
	m.G0 = v
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	Z = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(v))) = Z
	w = N
	p = v
	g = Z
	goto g
h:
	m.StepsLeft = b - 1
	au = Fn1689(m, 16977493, p)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		h = t
		i = u
		j = d
		k = w
		n = g
		l = 0
		goto a
	}
	c = au
	goto i
j:
	if c != 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(w)))
		x = ax
		q = p + 12
		goto k
	}
	X = 7
	goto N
l:
	P = 0
	m.StepsLeft = b - 1
	az = Fn1713(m, x, c, -1, 160, P, q, P)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aA = m.G1
	if aA == Q {
		h = c
		i = x
		j = d
		k = q
		n = g
		l = Q
		goto a
	}
	y = az
	goto m
n:
	if y != 0 {
		z = y
		A = q
		J = g
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	f = aC
	goto o
p:
	m.StepsLeft = b - 1
	aE = Fn1714(m, f)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		h = c
		i = f
		j = d
		k = q
		n = g
		l = 2
		goto a
	}
	E = aE
	goto q
r:
	s = E
	goto s
t:
	R = aG
	goto u
v:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(e == 3) != 0 {
		goto P
	}
	H = g
Q:
	aK = m.G1
	if aK == 0 {
		goto R
	}
S:
	I = H
	goto w
P:
	m.StepsLeft = b - 1
	bf = Fn1715(m, f, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		h = c
		i = f
		j = d
		k = s
		n = g
		l = 3
		goto a
	}
	H = bf
	goto Q
R:
	*(*int64)(unsafe.Add(a, uint32(d))) = H
	goto S
x:
	m.StepsLeft = b - 1
	aM = Fn1720(m, f)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		h = c
		i = f
		j = d
		k = s
		n = I
		l = 4
		goto a
	}
	S = aM
	goto y
A:
	aP = *(*int32)(unsafe.Add(a, _consts[16]))
	B = base.B2i32(aP == 0)
	goto B
C:
	if B != 0 {
		V = B
		W = A
		goto I
	}
	aR = *(*int32)(unsafe.Add(a, _consts[18]))
	C = aR
	goto D
E:
	m.StepsLeft = b - 1
	aT = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		h = c
		i = z
		j = C
		k = A
		n = J
		l = 5
		goto a
	}
	F = aT
	goto F
G:
	aW = 18699368
	aX = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = aX - F
	aY = 18699404
	aZ = *(*int32)(unsafe.Add(a, _consts[20]))
	T = aZ - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = T
	U = T
	goto H
J:
	a1 = *(*int32)(unsafe.Add(a, _consts[17]))
	G = a1
	goto K
L:
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		h = c
		i = z
		j = G
		k = W
		n = J
		l = 6
		goto a
	}
	goto M
O:
	m.G0 = p + 16
	m.StepsLeft = b
	return X
}
func Fn3000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, aM, aN, q int32
	var j, C, b, Z, D, E, F, aO, aP, aQ, aR, aS, aT, aU, r, aV int32
	var aW, aa, ab, aX, s, t, d, aY, ac, aZ, a0, u, a1, ad, a2, G int32
	var H, a3, ae, af, v, ag, ah, ai, aj, a4, a5, a6, a7, w, x, k int32
	var l, n, a8, a9, ak, ba, f, bb, al, bc, I, J, bd, be, bf, bg int32
	var bh, bi, K, y, z, o, bj, bk, bl, L, bm, N, A, bn, am, an int32
	var h, ao, ap, aq, ar, as, at, au, av, O, P, Q, R, bo, bp, p int32
	var aw, bq, ax, ay, br, az, B, bs, S, T, U, V, W, X, Y, bt int32
	var bu, bv, bw, bx, by, g, bz, bA, bB int32
	var aA int64
	i = 0
	aB = m.G1
	if aB == 2 {
		goto d
	}
	q = l0
	j = l1
	C = l2
	b = l3
	Z = i
	D = i
	E = i
	F = i
e:
	aO = m.G1
	if aO == 2 {
		goto f
	}
	r = i
g:
	aV = m.G1
	if aV == 0 {
		goto h
	}
	s = q
	t = C
	d = Z
i:
	aY = m.G1
	ac = 0
	if base.B2i32(aY == ac)|base.B2i32(r == ac) != 0 {
		goto j
	}
	u = j
k:
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	G = s
	H = u
m:
	a3 = m.G1
	if G != 0 {
		goto n
	}
	ae = 1
o:
	if ae != 0 {
		goto p
	}
	ay = H
q:
	br = m.G1
	if br != 0 {
		goto r
	}
	az = 0
s:
	B = az
a:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 32
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = aG
	j = aN
	C = aH
	b = aI
	Z = aJ
	D = aK
	E = aL
	F = aM
	goto e
b:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = Y
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = X
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 32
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
	aa = 16
	ab = aW - aa
	m.G0 = ab
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	aX = *(*int32)(unsafe.Add(a, uint32(q)+32))
	s = aX
	t = b + aa
	d = ab
	goto i
j:
	m.StepsLeft = c - 1
	aZ = m.T0[s].(func(*base.Module, int32, int32) int32)(m, j, t)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		S = s
		T = j
		U = t
		V = D
		W = E
		X = F
		Y = 0
		goto b
	}
	u = aZ
	goto k
l:
	if u != 0 {
		B = u
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = -1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = base.B2i32(a2 <= ad)
	H = ad
	goto m
n:
	ae = a3
	goto o
p:
	af = G
	v = H
	ag = t
	ah = D
	ai = E
	aj = F
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	w = af
	x = ag
	k = ah
	l = ai
	n = aj
w:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(r == 1) != 0 {
		goto x
	}
	f = v
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
	I = w
	J = x
A:
	bd = m.G1
	if bd == 0 {
		goto B
	}
	K = I
	y = J
	z = k
	o = l
C:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(r == 2) != 0 {
		goto D
	}
	L = y
E:
	bm = m.G1
	if bm == 0 {
		goto F
	}
	at = f
	au = L
	av = z
G:
	O = at
	P = au
	Q = av
	R = o
c:
	bo = m.G1
	if bo == 0 {
		goto H
	}
	ax = O
I:
	ay = ax
	goto q
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = a7
	x = d + 12
	k = d + 8
	l = d + 4
	n = a6
	goto w
x:
	m.StepsLeft = c - 1
	a9 = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, w, v, x, k, l)
	a = m.M
	c = m.StepsLeft
	ak = 1
	ba = m.G1
	if ba == ak {
		S = w
		T = v
		U = x
		V = k
		W = l
		X = n
		Y = ak
		goto b
	}
	f = a9
	goto y
z:
	if f != 0 {
		B = f
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = base.B2i32(al != bc)
	J = al
	goto A
B:
	if I != 0 {
		O = f
		P = J
		Q = k
		R = l
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = bi
	y = be
	z = bf
	o = bh
	goto C
D:
	m.StepsLeft = c - 1
	bk = m.T0[o].(func(*base.Module, int32, int32) int32)(m, y, z)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		S = K
		T = f
		U = y
		V = z
		W = o
		X = n
		Y = 2
		goto b
	}
	L = bk
	goto E
F:
	N = K + L - 1
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = 0
	an = base.B2i32(am <= bn)
	if an == am {
		goto J
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ao = base.B2i32(h < A)
	if h < A {
		B = f
		goto a
	}
	ap = base.B2i32(N <= h)
	if N <= h {
		O = ap
		P = ao
		Q = h
		R = o
		goto c
	}
	aq = ap
	ar = ao
	as = h
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	at = aq
	au = ar
	av = as
	goto G
J:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	aq = f
	ar = A
	as = an
	goto K
H:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = bp + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = base.B2i32(p < aw)
	if p < aw {
		af = bq
		v = p
		ag = P
		ah = Q
		ai = R
		aj = n
		goto u
	}
	ax = p
	goto I
r:
	az = ay
	goto s
t:
	m.G0 = d + 16
	m.StepsLeft = c
	return B
}
func Fn3006(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, T, U, V, W, X, v, Y, Z, aa, c, C, D, ab, ac, ad int32
	var ae, af, ag, ah, d, ai, E, j, e, aj, ak, k, al, am, l, an int32
	var F, ao, ap, w, aq, ar, as, at, au, G, H, I, av, aw, n, ax int32
	var J, ay, K, az, L, o, f, aA, aB, p, aC, aD, q, aE, aF, aG int32
	var x, aH, aI, aJ, aK, aL, N, O, P, aM, aN, r, aO, aP, y, aQ int32
	var aR, s, aS, aT, t, aU, aV, aW, z, aX, aY, aZ, a0, a1, Q, R int32
	var S, a2, a3, A, a4, a5, g, h, i, a6, a7, a8, a9, ba, bb, B int32
	var bc, bd, be int32
	_, _, _, _, _, _ = ar, at, aI, aK, aY, a0
	u = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	c = l0
	C = u
	D = u
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	d = u
f:
	ai = m.G1
	if ai == 0 {
		goto g
	}
	j = C
	e = D
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	k = j
j:
	al = m.G1
	if al == 0 {
		goto k
	}
	l = k
l:
	an = m.G1
	F = 0
	if base.B2i32(an == F)|base.B2i32(d == F) != 0 {
		goto m
	}
	w = l
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	H = w
p:
	I = H
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	n = I
s:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
u:
	K = n
v:
	az = m.G1
	if az == 0 {
		goto w
	}
	o = K
	f = e
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	p = o
z:
	aC = m.G1
	if aC == 0 {
		goto A
	}
	q = p
B:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	x = q
D:
	aH = m.G1
	if aH == 0 {
		goto E
	}
	O = x
F:
	P = O
G:
	aM = m.G1
	if aM == 0 {
		goto H
	}
	r = P
I:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
K:
	y = r
L:
	aQ = m.G1
	if aQ == 0 {
		goto M
	}
	s = f
N:
	aS = m.G1
	if aS == 0 {
		goto O
	}
	t = s
P:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
	z = t
R:
	aX = m.G1
	if aX == 0 {
		goto S
	}
	R = z
T:
	S = R
U:
	a2 = m.G1
	if a2 == 0 {
		goto V
	}
	A = S
W:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 5) != 0 {
		goto X
	}
b:
	m.StepsLeft = b
	return
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = Y
	C = aa
	D = Z
	goto d
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = i
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	m.StepsLeft = b
	return
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	d = ah
	goto f
g:
	if c == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+144))
	j = base.B2i32(E == 0)
	e = E
	goto h
i:
	if j != 0 {
		K = j
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, _consts[16]))
	k = base.B2i32(ak == 0)
	goto j
k:
	if k != 0 {
		I = k
		goto q
	}
	am = *(*int32)(unsafe.Add(a, _consts[18]))
	l = am
	goto l
m:
	m.StepsLeft = b - 1
	ao = m.T0[l].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		g = l
		h = e
		i = 0
		goto a
	}
	w = ao
	goto n
o:
	ar = 18699368
	as = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = as - w
	at = 18699404
	au = *(*int32)(unsafe.Add(a, _consts[20]))
	G = au - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = G
	H = G
	goto p
r:
	aw = *(*int32)(unsafe.Add(a, _consts[17]))
	n = aw
	goto s
t:
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	J = 1
	ay = m.G1
	if ay == J {
		g = n
		h = e
		i = J
		goto a
	}
	goto u
w:
	L = *(*int32)(unsafe.Add(a, uint32(c)+128))
	o = base.B2i32(L == 0)
	f = L
	goto x
y:
	if o != 0 {
		y = o
		goto L
	}
	aB = *(*int32)(unsafe.Add(a, _consts[16]))
	p = base.B2i32(aB == 0)
	goto z
A:
	if p != 0 {
		P = p
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, _consts[18]))
	q = aD
	goto B
C:
	m.StepsLeft = b - 1
	aF = m.T0[q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		g = q
		h = f
		i = 2
		goto a
	}
	x = aF
	goto D
E:
	aI = 18699368
	aJ = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = aJ - x
	aK = 18699404
	aL = *(*int32)(unsafe.Add(a, _consts[20]))
	N = aL - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = N
	O = N
	goto F
H:
	aN = *(*int32)(unsafe.Add(a, _consts[17]))
	r = aN
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		g = r
		h = f
		i = 3
		goto a
	}
	goto K
M:
	aR = *(*int32)(unsafe.Add(a, _consts[16]))
	s = base.B2i32(aR == 0)
	goto N
O:
	if s != 0 {
		S = s
		goto U
	}
	aT = *(*int32)(unsafe.Add(a, _consts[18]))
	t = aT
	goto P
Q:
	m.StepsLeft = b - 1
	aV = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		g = y
		h = t
		i = 4
		goto a
	}
	z = aV
	goto R
S:
	aY = 18699368
	aZ = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = aZ - z
	a0 = 18699404
	a1 = *(*int32)(unsafe.Add(a, _consts[20]))
	Q = a1 - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = Q
	R = Q
	goto T
V:
	a3 = *(*int32)(unsafe.Add(a, _consts[17]))
	A = a3
	goto W
X:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		g = y
		h = A
		i = 5
		goto a
	}
	goto b
	goto b
}
func Fn3171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ak, al, am, an, ao, g, ap, aq, ar, as, at, au, h, n, d int32
	var N, o, i, av, aw, ax, ay, az, aA, aB, j, aC, aD, p, O, aE int32
	var A, P, F, B, G, aF, Q, aG, aH, R, H, I, f, aI, S, aJ int32
	var T, aK, C, e, aL, aM, U, aN, c, aO, D, aP, V, aQ, aR, E int32
	var aS, aT, J, k, q, r, s, aU, aV, aW, aX, W, X, Y, Z, aY int32
	var K, aa, ab, ac, aZ, ad, a0, ae, L, af, ag, ah, ai, a1, aj, a2 int32
	var a3, t, u, v, w, x, y, a4, a5, a6, a7, a8, a9, l, ba, bb int32
	var bc int32
	z = 0
	ak = m.G1
	if ak == 2 {
		goto c
	}
	h = l0
	n = l1
	d = l2
	N = z
	o = z
	i = z
d:
	av = m.G1
	if av == 2 {
		goto e
	}
	j = z
f:
	aC = m.G1
	aD = m.G1
	if aD != 0 {
		goto g
	}
	p = base.B2i32(2 <= uint32(h))
h:
	if p != 0 {
		goto i
	}
	O = 1
j:
	if O != 0 {
		goto k
	}
	L = h
	af = n
	ag = p
	ah = o
	ai = i
l:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(j == 4) != 0 {
		goto m
	}
n:
	a3 = m.G1
	if a3 == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)+20))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ap
	n = au
	d = aq
	N = ar
	o = as
	i = at
	goto d
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = y
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 24
	m.StepsLeft = b
	return 0
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	j = aB
	goto f
g:
	p = N
	goto h
i:
	O = aC
	goto j
k:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	B = h
	G = n
q:
	aF = m.G1
	Q = 0
	if base.B2i32(aF == Q)|base.B2i32(j == Q) != 0 {
		goto r
	}
	R = p
s:
	H = B
	I = G
	f = R
b:
	aI = m.G1
	if aI == 0 {
		goto t
	}
	C = H
	e = I
u:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	c = C
w:
	aO = m.G1
	if aO != 0 {
		goto x
	}
	D = base.B2i32(e <= 0)
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	k = e
	q = f
	r = D
	s = i
A:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
C:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
E:
	W = k
	X = q
	Y = r
	Z = s
F:
	aY = m.G1
	if aY == 0 {
		goto G
	}
	L = c
	af = W
	ag = X
	ah = Y
	ai = Z
	goto l
p:
	if h == 0 {
		H = h
		I = n
		f = 1
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	P = 0
	F = base.B2i32(A&1 == P)
	if F != P {
		B = A
		G = F
		goto q
	}
	H = A
	I = F
	f = A >> 1
	goto b
r:
	m.StepsLeft = b - 1
	aG = Fn5901(m, B)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		t = B
		u = G
		v = p
		w = o
		x = i
		y = 0
		goto a
	}
	R = aG
	goto s
t:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S&8192 != 0 {
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	T = aJ
I:
	aK = *(*int32)(unsafe.Add(a, _consts[22]))
	C = aK
	e = T
	goto u
H:
	T = int32(uint32(S)>>15) & 127
	goto I
v:
	m.StepsLeft = b - 1
	aM = Fn3063(m, C, e)
	a = m.M
	b = m.StepsLeft
	U = 1
	aN = m.G1
	if aN == U {
		t = C
		u = e
		v = f
		w = o
		x = i
		y = U
		goto a
	}
	c = aM
	goto w
x:
	D = o
	goto y
z:
	if D != 0 {
		W = e
		X = f
		Y = D
		Z = i
		goto F
	}
	if f < 0 {
		goto J
	}
	aR = base.I32_rem_u_s(f, e)
	E = aR
K:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aS&32 != 0 {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+20)))
	J = aT
M:
	k = e - E
	q = E
	r = J
	s = J + E<<2
	goto A
J:
	V = -1
	aQ = base.I32_rem_u_s(f^V, e)
	E = aQ ^ V + e
	goto K
L:
	J = d + 12
	goto M
B:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, k, s, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		t = c
		u = k
		v = q
		w = r
		x = s
		y = 2
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn3067(m, c, k, q, r, c)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		t = c
		u = k
		v = q
		w = r
		x = s
		y = 3
		goto a
	}
	goto E
G:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = 8192
	ab = K & aa
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&aa != 0 {
		goto N
	}
	if ab != 0 {
		goto O
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ae = a0
P:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ae
	m.StepsLeft = b
	return c
N:
	if ab != 0 {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ad = aZ
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = ac&-4161537 | ad<<15
	m.StepsLeft = b
	return c
Q:
	ad = int32(uint32(K)>>15) & 127
	goto R
O:
	ae = int32(uint32(K)>>15) & 127
	goto P
m:
	aj = 1
	m.StepsLeft = b - 1
	Fn8601(m, L, 0, aj)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == aj {
		t = L
		u = af
		v = ag
		w = ah
		x = ai
		y = 4
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3294(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, ap, aq, ar, as, at, h, au, av, aw, ax, ay, b, g, I, J int32
	var K, az, aA, aB, aC, aD, aE, aF, t, aG, aH, L, N, n, i, e int32
	var aI, O, P, u, v, w, aJ, x, Q, R, y, z, aK, S, aL, aM int32
	var d, aN, T, U, aO, aP, A, V, o, B, f, C, W, X, aQ, aR int32
	var p, q, aS, Y, r, j, aT, Z, aU, aa, aV, ab, ac, aW, ad, ae int32
	var af, D, E, F, s, aX, ag, G, ah, ai, aY, aZ, H, a0, aj, a1 int32
	var a2, ak, al, am, an, ao, a3, a4, a5, a6, a7, a8, k, a9, ba, bb int32
	l = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	b = l0
	g = l1
	I = l
	J = l
	K = l
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	t = l
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	n = I
	i = J
	e = K
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	y = n
	z = i
m:
	aK = m.G1
	S = 0
	if base.B2i32(aK == S)|base.B2i32(t == S) != 0 {
		goto n
	}
	d = y
o:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	p = d
	q = z
a:
	aS = m.G1
	if aS != 0 {
		goto q
	}
	Y = p - int32(uint32(base.I32_clz(q))>>3)
r:
	r = q
	j = Y
b:
	aT = m.G1
	if aT != 0 {
		goto s
	}
	if 5 <= uint32(j) {
		ag = b
		G = g
		ah = j
		ai = r
		goto t
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aU = base.B2i32(Z&64 == 0)
	if Z&64 == 0 {
		goto u
	}
	ab = b
	ac = b + 12
v:
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = ab
	ae = aU
	af = aW
w:
	D = ad
	E = ae
	F = r
	s = af
c:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	ag = D
	G = E
	ah = s
	ai = F
t:
	aY = m.G1
	if aY == 0 {
		goto y
	}
	H = ag
z:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(t == 1) != 0 {
		goto A
	}
B:
	a2 = m.G1
	if a2 == 0 {
		goto C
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
	h = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = au
	g = ay
	I = av
	J = aw
	K = ax
	goto g
d:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ao
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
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
	t = aF
	goto i
j:
	aH = m.G0
	L = aH - 16
	m.G0 = L
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	n = N
	i = N & 16384
	e = L
	goto k
l:
	if i == 0 {
		goto D
	}
	P = 0
	if n&16744448 == P {
		D = b
		E = g
		F = i
		s = P
		goto c
	}
	u = int32(uint32(n)>>13) & 2044
	v = *(*int32)(unsafe.Add(a, uint32(u+b+8)))
	if v == 0 {
		Q = u
		R = v
		goto e
	}
	p = u
	q = v
	goto a
e:
	y = Q
	z = R
	goto m
E:
	w = O << 2
	aJ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	x = *(*int32)(unsafe.Add(a, uint32(w+aJ-4)))
	if x != 0 {
		p = w
		q = x
		goto a
	}
	Q = w
	R = x
	goto e
D:
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if O != 0 {
		goto E
	}
	D = b
	E = g
	F = i
	s = 0
	goto c
n:
	m.StepsLeft = c - 1
	aL = Fn6098(m, b)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		ak = b
		al = g
		am = y
		an = z
		ao = 0
		goto d
	}
	d = aL
	goto o
p:
	if d&1 != 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U&16384 == 0 {
		goto G
	}
	A = d + 12
	V = int32(uint32(U)>>15) & 511
H:
	o = A
	B = V<<2 + A
I:
	f = B
	C = o - B
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(o) {
		goto K
	}
	W = 4
	X = f - W
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if aQ == 0 {
		f = X
		C = C + W
		goto J
	}
K:
	if f == o {
		r = f
		j = 0
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f-4)))
	r = f
	j = 0 - (C + int32(uint32(base.I32_clz(aR))>>3))
	goto b
F:
	T = d >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d>>1 ^ T - T
	o = e + 12
	B = e + 16
	goto I
G:
	aO = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = aO
	V = aP
	goto H
q:
	Y = p
	goto r
s:
	ad = b
	ae = g
	af = j
	goto w
u:
	aa = b + 16
	aV = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aa
	ac = aV
	goto v
x:
	m.G0 = e + 16
	m.StepsLeft = c
	return s
y:
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	aZ = *(*int32)(unsafe.Add(a, _consts[23]))
	H = aZ
	goto z
A:
	m.StepsLeft = c - 1
	Fn3993(m, H, 16977586, e)
	a = m.M
	c = m.StepsLeft
	aj = 1
	a1 = m.G1
	if a1 == aj {
		ak = H
		al = G
		am = ah
		an = ai
		ao = aj
		goto d
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3392(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aO, aP, aQ, aR, aS, f, aT, aU, aV, aW, aX, aY, c, j, ah int32
	var X, ai, t, aZ, a0, a1, a2, a3, a4, a5, k, a6, a7, Y, aj, a8 int32
	var u, d, a9, v, ba, bb, w, l, n, bc, ak, bd, be, x, bf, al int32
	var Z, am, an, y, g, e, bg, bh, z, bi, A, bj, o, bk, bl, bm int32
	var bn, bo, B, bp, bq, br, bs, C, ao, ap, aq, bt, bu, bv, bw, bx int32
	var by, bz, ar, bA, bB, aa, as, at, au, av, aw, bC, D, bD, ax, E int32
	var ay, F, bE, az, bF, aA, aB, aC, aD, aE, bG, ab, ac, bH, aF, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, G, bQ, bR, bS, aG, bT, aH, bU, bV int32
	var H, bW, I, bX, bY, J, p, q, bZ, b0, b1, K, b2, aI, ad, aJ int32
	var aK, L, N, O, b3, ae, P, b4, b5, b6, Q, b7, b8, b9, r, aL int32
	var R, aM, s, ca, cb, S, cc, cd, af, ce, aN, cf, ag, cg, T, U int32
	var V, W, ch, ci, cj, ck, cl, cm, h, cn, co, cp int32
	i = 0
	aO = m.G1
	if aO == 2 {
		goto j
	}
	c = l0
	j = l1
	ah = i
	X = i
	ai = i
	t = i
k:
	aZ = m.G1
	if aZ == 2 {
		goto l
	}
	k = i
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	u = ah
	d = ai
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	w = u
	l = X
	n = t
q:
	bc = m.G1
	ak = 0
	if base.B2i32(bc == ak)|base.B2i32(k == ak) != 0 {
		goto r
	}
	x = w
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	am = x
	an = l
u:
	y = am
	g = an
	e = n
b:
	bg = m.G1
	if bg == 0 {
		goto v
	}
	z = y
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	A = z
y:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
A:
	aH = A
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	H = aH
D:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	J = H
	p = g
	q = e
F:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
	K = J
H:
	b2 = m.G1
	if b2 == 0 {
		goto I
	}
	aJ = K
	aK = p
J:
	L = aJ
	N = aK
	O = q
c:
	b3 = m.G1
	if b3 == 0 {
		goto K
	}
	ae = L
	P = N
L:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(k == 3) != 0 {
		goto M
	}
	Q = P
N:
	b7 = m.G1
	if b7 == 0 {
		goto O
	}
P:
	s = Q
d:
	ca = m.G1
	if ca == 0 {
		goto Q
	}
R:
	ag = s
e:
	cg = m.G1
	if cg == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aT
	j = aY
	ah = aU
	X = aV
	ai = aW
	t = aX
	goto k
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = W
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = V
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 24
	m.StepsLeft = b
	return 0
l:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	k = a5
	goto m
n:
	a7 = m.G0
	Y = a7 - 16
	m.G0 = Y
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aj
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	u = base.B2i32(a8&1 == aj)
	d = Y
	goto o
p:
	if u != 0 {
		y = u
		g = X
		e = t
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+96)))
	ba = base.B2i32(v == 0)
	if v == 0 {
		y = v
		g = ba
		e = t
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	w = v
	l = bb
	n = d + 12
	goto q
r:
	m.StepsLeft = b - 1
	bd = Fn7464(m, w, l, n)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		T = w
		U = l
		V = n
		W = 0
		goto a
	}
	x = bd
	goto s
t:
	al = base.B2i32(x == 0)
	if x == 0 {
		y = al
		g = l
		e = n
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != 0 {
		ag = Z
		goto e
	}
	am = al
	an = Z
	goto u
v:
	bh = *(*int32)(unsafe.Add(a, _consts[9]))
	z = bh
	goto w
x:
	if z != 0 {
		aH = z
		goto B
	}
	A = d + 4
	goto y
z:
	o = 0
	bk = m.G1
	if bk == 2 {
		goto T
	}
	C = A
	ao = o
	ap = o
	aq = o
U:
	bt = m.G1
	if bt == 2 {
		goto V
	}
	ar = o
W:
	bA = m.G1
	if bA == 0 {
		goto X
	}
	ax = o
	E = ao
	ay = ap
	F = aq
Y:
	bE = m.G1
	if bE == 0 {
		goto Z
	}
	ac = ay
aa:
	bH = m.G1
	aF = 0
	if base.B2i32(bH == aF)|base.B2i32(ar == aF) != 0 {
		goto ab
	}
f:
	bJ = m.G1
	if bJ == 0 {
		goto ac
	}
g:
	aG = 1
	bT = m.G1
	if bT == aG {
		T = A
		U = g
		V = e
		W = aG
		goto a
	}
	goto A
T:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	bq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	br = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bp
	ao = bs
	ap = bq
	aq = br
	goto U
ad:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	goto g
V:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ar = bz
	goto W
X:
	bB = m.G0
	aa = bB - 16
	m.G0 = aa
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	at = *(*int32)(unsafe.Add(a, _consts[9]))
	if at != 0 {
		D = at
		goto h
	}
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = au
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(au+28)))
	if aw == av {
		D = av
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	D = bC
h:
	bD = *(*int32)(unsafe.Add(a, uint32(as+44)))
	ax = base.B2i32(D != bD)
	E = aa
	ay = D
	F = as
	goto Y
Z:
	if ax == 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	if aB != 0 {
		ab = aB
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aC
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(aC+28)))
	if aE == aD {
		ab = aD
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	ab = bG
i:
	ac = ab
	goto aa
ae:
	az = F + 48
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bF + 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	*(*int32)(unsafe.Add(a, uint32(C))) = aA
	goto f
ab:
	m.StepsLeft = b - 1
	Fn9086(m, ac, F, C)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto ad
	}
	goto f
ac:
	m.G0 = E + 16
	goto g
C:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	H = base.B2i32(bV&1 == 0)
	goto D
E:
	if H != 0 {
		L = H
		N = g
		O = e
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bX = base.B2i32(I == 0)
	if I == 0 {
		L = I
		N = bX
		O = e
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	J = I
	p = bY
	q = d + 12
	goto F
G:
	m.StepsLeft = b - 1
	b0 = Fn7464(m, J, p, q)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		T = J
		U = p
		V = q
		W = 2
		goto a
	}
	K = b0
	goto H
I:
	aI = base.B2i32(K == 0)
	if K == 0 {
		L = aI
		N = p
		O = q
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ad != 0 {
		s = ad
		goto d
	}
	aJ = aI
	aK = ad
	goto J
K:
	ae = c + 16
	P = d + 8
	goto L
M:
	m.StepsLeft = b - 1
	b5 = Fn3389(m, ae, c, j, P)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		T = ae
		U = P
		V = O
		W = 3
		goto a
	}
	Q = b5
	goto N
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b8 == 0 {
		s = Q
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	r = b9
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = r & -16385
	if aL == r {
		s = Q
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == R {
		goto ag
	}
	aM = R
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if r != R {
		r = R
		goto af
	}
	goto P
ag:
	aM = aL
	goto ah
Q:
	cb = *(*int32)(unsafe.Add(a, _consts[9]))
	if cb != 0 {
		ag = s
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	cc = *(*int32)(unsafe.Add(a, uint32(S+184)))
	cd = *(*int32)(unsafe.Add(a, uint32(S+44)))
	if cc == cd {
	}
	af = S + 48
	ce = *(*int32)(unsafe.Add(a, uint32(af)))
	aN = ce - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = aN
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aN
	cf = *(*int32)(unsafe.Add(a, uint32(af)))
	if cf == 0 {
		goto ai
	}
aj:
	goto R
ai:
	*(*int32)(unsafe.Add(a, uint32(S+44))) = 0
	goto aj
S:
	m.G0 = d + 16
	m.StepsLeft = b
	return ag
}
func Fn3476(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bQ, bR, bS, bT, bU, g, bV, bW, bX, bY, bZ, b0, b1, b2, ai int32
	var l, aV, aW, aX, aj, E, F, b3, b4, b5, b6, b7, b8, b9, n, ca int32
	var cb, G, aY, aZ, a0, cc, a1, ak, a2, al, H, o, R, cd, a3, S int32
	var ce, cf, cg, ch, ci, I, cj, ck, cl, cm, cn, am, T, a4, an, a5 int32
	var co, cp, cq, cr, cs, ct, cu, ao, cv, a6, ap, aq, ar, cw, a7, cx int32
	var cy, v, cz, a8, cA, cB, a9, as, cC, ba, cD, cE, bb, bc, bd, cF int32
	var cG, cH, cI, cJ, cK, J, cL, cM, cN, be, cO, d, cP, cQ, K, bf int32
	var cR, cS, bg, cT, bh, cU, bi, bj, p, q, h, bk, e, cV, cW, cX int32
	var bl, cY, U, cZ, at, c0, c1, c2, c3, c4, au, c5, c6, c7, V, W int32
	var L, c8, c9, da, db, dc, dd, de, i, df, bm, av, dg, dh, X, di int32
	var dj, bn, dk, c, dl, dm, N, dn, bo, do, dp, dq, bp, w, dr, ds int32
	var aw, dt, bq, br, Y, du, dv, dw, Z, dx, O, ax, dy, dz, dA, P int32
	var dB, dC, ay, dD, dE, dF, az, dG, bs, bt, bu, dH, dI, dJ, bv, aa int32
	var dK, r, s, t, u, dL, dM, dN, dO, dP, dQ, aA, dR, dS, dT, bw int32
	var dU, ab, dV, aB, dW, dX, dY, dZ, d0, aC, d1, d2, d3, aD, f, bx int32
	var d4, d5, d6, d7, d8, d9, ea, aE, eb, ec, aF, by, ac, ed, ee, ef int32
	var bz, eg, eh, aG, ei, ad, ej, ek, bA, el, bB, em, bC, bD, en, eo int32
	var ep, eq, er, es, aH, et, eu, ev, bE, ew, bF, ex, bG, aI, ey, ez int32
	var eA, aJ, eB, aK, aL, ae, aM, aN, eC, eD, aO, eE, bH, eF, eG, eH int32
	var eI, eJ, aP, eK, eL, eM, aQ, aR, bI, eN, eO, eP, eQ, eR, eS, eT int32
	var aS, eU, eV, Q, eW, af, ag, eX, bJ, eY, eZ, bK, e0, ah, e1, aT int32
	var e2, e3, bL, e4, bM, bN, e5, e6, e7, e8, e9, fa, aU, fb, fc, fd int32
	var bO, fe, bP, ff, x, y, z, A, B, C, D, fg, fh, fi, fj, fk int32
	var fl, j, fm, fn, fo int32
	k = 0
	bQ = m.G1
	if bQ == 2 {
		goto m
	}
	ai = l0
	l = l1
	aV = k
	aW = k
	aX = k
	aj = k
	E = k
	F = k
n:
	b3 = m.G1
	if b3 == 2 {
		goto o
	}
	n = k
p:
	ca = m.G1
	if ca == 0 {
		goto q
	}
	al = ai
	H = aV
	o = aW
	R = aX
r:
	cd = m.G1
	a3 = 0
	if base.B2i32(cd == a3)|base.B2i32(n == a3) != 0 {
		goto s
	}
	d = aj
t:
	cP = m.G1
	cQ = m.G1
	if cQ != 0 {
		goto u
	}
	K = base.B2i32(o <= 0)
v:
	if K != 0 {
		goto w
	}
	bf = 1
x:
	if bf == 0 {
		aK = K
		aL = H
		ae = o
		aM = E
		aN = F
		goto d
	}
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
	bh = K
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	bi = bh
	bj = o
	p = E
	q = F
B:
	h = bi
	bk = H
	e = bj
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto D
	}
	U = bk
E:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	ab = U
G:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
	bF = ab
I:
	ex = m.G1
	if ex == 0 {
		goto J
	}
	aI = bF
K:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(n == 4) != 0 {
		goto L
	}
	aJ = aI
M:
	eB = m.G1
	if eB == 0 {
		goto N
	}
	aK = h
	aL = aJ
	ae = e
	aM = p
	aN = q
d:
	eC = m.G1
	if eC == 0 {
		goto O
	}
	aO = aK
P:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(n == 5) != 0 {
		goto Q
	}
	bP = ae
R:
	ff = m.G1
	if ff == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 32
	bU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = bV
	l = b2
	aV = bX
	aW = bW
	aX = bY
	aj = bZ
	E = b0
	F = b1
	goto n
b:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = D
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = C
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 32
	m.StepsLeft = b
	return 0
o:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	n = b9
	goto p
q:
	cb = m.G0
	G = cb - 16
	m.G0 = G
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if aY&8192 != 0 {
		goto T
	}
	a0 = l + 12
	cc = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = a0
	ak = cc
U:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 16820338
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	a2 = base.B2i32(1 < ak)
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a2
	al = a2
	H = a1
	o = ak
	R = G
	goto r
T:
	aZ = int32(uint32(aY) >> 15)
	a1 = aZ
	ak = aZ & 127
	goto U
s:
	S = 0
	ce = m.G1
	if ce == 2 {
		goto V
	}
	am = 16811344
	T = R
	a4 = S
	an = S
	a5 = S
W:
	co = m.G1
	if co == 2 {
		goto X
	}
	ao = S
Y:
	cv = m.G1
	if cv == 0 {
		goto Z
	}
	aq = a4
	ar = a5
aa:
	cw = m.G1
	a7 = 0
	if base.B2i32(cw == a7)|base.B2i32(ao == a7) != 0 {
		goto ab
	}
	v = aq
ac:
	cz = m.G1
	if cz == 0 {
		goto ad
	}
	as = an
ae:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ao == 1) != 0 {
		goto af
	}
ag:
	cE = m.G1
	if cE == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cO = m.G1
	if cO == 1 {
		x = al
		y = H
		z = o
		A = aj
		B = E
		C = F
		D = 0
		goto b
	}
	d = be
	goto t
V:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 20
	ci = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(I)))
	ck = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(I)+4))
	am = cj
	T = cn
	a4 = ck
	an = cl
	a5 = cm
	goto W
f:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = bd
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(J))) = am
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ar
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 20
	be = 0
	goto e
X:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	ao = cu
	goto Y
Z:
	a6 = m.G0
	ap = a6 - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = T
	aq = a6
	ar = ap
	goto aa
ab:
	m.StepsLeft = b - 1
	cx = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		bb = aq
		bc = an
		bd = 0
		goto f
	}
	v = cx
	goto ac
ad:
	a8 = v + 16
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if cA&32 != 0 {
		goto ai
	}
	a9 = a8
aj:
	as = a9
	goto ae
ai:
	cB = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cB
	goto aj
af:
	m.StepsLeft = b - 1
	Fn7445(m, v, as, am, T)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cD = m.G1
	if cD == ba {
		bb = v
		bc = as
		bd = ba
		goto f
	}
	goto ag
ah:
	m.G0 = ar + 16
	be = v
	goto e
u:
	K = al
	goto v
w:
	bf = cP
	goto x
y:
	m.StepsLeft = b - 1
	cS = Fn7565(m, d, 16993965, 2)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cT = m.G1
	if cT == bg {
		x = K
		y = H
		z = o
		A = d
		B = E
		C = F
		D = bg
		goto b
	}
	bh = cS
	goto z
A:
	bi = 0
	bj = o - 1
	p = l + 12
	q = l + 20
	goto B
D:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cW&32 != 0 {
		goto ak
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	bl = cX
al:
	cY = *(*int32)(unsafe.Add(a, uint32(bl+h)))
	U = cY
	goto E
ak:
	bl = p
	goto al
F:
	at = 0
	c0 = m.G1
	if c0 == 2 {
		goto am
	}
	V = U
	W = at
	L = at
an:
	c8 = m.G1
	if c8 == 2 {
		goto ao
	}
	i = at
ap:
	df = m.G1
	bm = 0
	if base.B2i32(df == bm)|base.B2i32(i == bm) != 0 {
		goto aq
	}
	X = V
ar:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(i == 1) != 0 {
		goto as
	}
	c = X
at:
	dl = m.G1
	if dl == 0 {
		goto au
	}
	N = W
av:
	dn = m.G1
	if N != 0 {
		goto aw
	}
	bo = 1
ax:
	if bo != 0 {
		goto ay
	}
	w = N
az:
	dr = m.G1
	if dr == 0 {
		goto aA
	}
	aw = L
aB:
	dt = m.G1
	if dt|aw == 0 {
		goto aC
	}
	Y = aw
aD:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(i == 3) != 0 {
		goto aE
	}
	Z = w
aF:
	dx = m.G1
	if dx == 0 {
		goto aG
	}
	O = Z
	ax = Y
aH:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(i == 4) != 0 {
		goto aI
	}
	P = ax
aJ:
	dB = m.G1
	if dB == 0 {
		goto aK
	}
	ay = O
aL:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 5) != 0 {
		goto aM
	}
	az = ay
aN:
	dG = m.G1
	if az != 0 {
		goto aO
	}
	bs = 1
aP:
	if bs == 0 {
		aa = c
		goto c
	}
	bt = az
	bu = P
aQ:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(i == 6) != 0 {
		goto aR
	}
	bv = c
aS:
	aa = bv
c:
	dK = m.G1
	if dK == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dU = m.G1
	if dU == 1 {
		x = h
		y = U
		z = e
		A = d
		B = p
		C = q
		D = 2
		goto b
	}
	ab = bw
	goto G
am:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(au)))
	c6 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	V = c5
	W = c7
	L = c6
	goto an
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = u
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = r
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = t
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 12
	bw = 0
	goto g
ao:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	i = de
	goto ap
aq:
	av = 0
	m.StepsLeft = b - 1
	dg = Fn8712(m, V, 2865, av, av)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		r = V
		s = W
		t = L
		u = av
		goto a
	}
	X = dg
	goto ar
as:
	m.StepsLeft = b - 1
	dj = Fn7586(m, X)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dk = m.G1
	if dk == bn {
		r = X
		s = W
		t = L
		u = bn
		goto a
	}
	c = dj
	goto at
au:
	m.StepsLeft = b - 1
	dm = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	N = dm
	goto av
aw:
	bo = dn
	goto ax
ay:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 2) != 0 {
		goto aU
	}
	bp = N
aV:
	w = bp
	goto az
aU:
	m.StepsLeft = b - 1
	dp = Fn3617(m)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		r = c
		s = N
		t = L
		u = 2
		goto a
	}
	bp = dp
	goto aV
aA:
	ds = *(*int32)(unsafe.Add(a, uint32(w+12)))
	aw = base.B2i32(ds != 1)
	goto aB
aC:
	m.StepsLeft = b - 1
	bq = Fn3565(m, w)
	a = m.M
	b = m.StepsLeft
	br = base.B2i32(bq == 0)
	if bq == 0 {
		O = w
		ax = br
		goto aH
	}
	Y = br
	goto aD
aE:
	m.StepsLeft = b - 1
	dv = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		r = c
		s = w
		t = Y
		u = 3
		goto a
	}
	Z = dv
	goto aF
aG:
	if Z == 0 {
		bt = Z
		bu = Y
		goto aQ
	}
	aa = c
	goto c
aI:
	m.StepsLeft = b - 1
	dz = Fn3570(m, c)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		r = c
		s = O
		t = ax
		u = 4
		goto a
	}
	P = dz
	goto aJ
aK:
	dC = base.B2i32(O == P)
	if O == P {
		aa = c
		goto c
	}
	ay = dC
	goto aL
aM:
	m.StepsLeft = b - 1
	dE = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		r = c
		s = ay
		t = P
		u = 5
		goto a
	}
	az = dE
	goto aN
aO:
	bs = dG
	goto aP
aR:
	m.StepsLeft = b - 1
	dI = Fn7659(m, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		r = c
		s = bt
		t = bu
		u = 6
		goto a
	}
	bv = dI
	goto aS
aT:
	bw = aa
	goto g
H:
	aB = 0
	dW = m.G1
	if dW == 2 {
		goto aW
	}
	aD = d
	f = ab
	bx = aB
aX:
	d4 = m.G1
	if d4 == 2 {
		goto aY
	}
	aE = aB
aZ:
	eb = m.G1
	if eb == 0 {
		goto a0
	}
	by = aB
	ac = bx
a1:
	ed = m.G1
	if ed == 0 {
		goto a2
	}
a3:
	ef = m.G1
	bz = 0
	if base.B2i32(ef == bz)|base.B2i32(aE == bz) != 0 {
		goto a4
	}
	aG = f
a5:
	ei = m.G1
	if ei == 0 {
		goto a6
	}
a7:
	ad = aG
a8:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(aE == 1) != 0 {
		goto a9
	}
	bB = ad
ba:
	em = m.G1
	if em == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ew = m.G1
	if ew == 1 {
		x = h
		y = ab
		z = e
		A = d
		B = p
		C = q
		D = 3
		goto b
	}
	bF = bE
	goto I
aW:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 12
	d0 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = d1
	f = d2
	bx = d3
	goto aX
i:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bD
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = ac
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	bE = 0
	goto h
aY:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aE = ea
	goto aZ
a0:
	ec = m.G0
	aF = ec - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = f
	by = base.B2i32(f == 0)
	ac = aF
	goto a1
a2:
	if by != 0 {
		goto j
	}
	if f&3 != 0 {
		goto j
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if ee&31 == 5 {
		ad = f
		goto a8
	}
j:
	goto a3
a4:
	m.StepsLeft = b - 1
	eg = Fn6094(m, f, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		bC = f
		bD = 0
		goto i
	}
	aG = eg
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aG
	goto a7
a9:
	m.StepsLeft = b - 1
	ek = Fn7633(m, aD, ad)
	a = m.M
	b = m.StepsLeft
	bA = 1
	el = m.G1
	if el == bA {
		bC = ad
		bD = bA
		goto i
	}
	bB = ek
	goto ba
bb:
	m.G0 = ac + 16
	bE = bB
	goto h
J:
	bG = base.B2i32(e == 0)
	if e == 0 {
		aK = h
		aL = bG
		ae = e
		aM = p
		aN = q
		goto d
	}
	aI = bG
	goto K
L:
	m.StepsLeft = b - 1
	ez = Fn7565(m, d, 16994187, 2)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		x = h
		y = aI
		z = e
		A = d
		B = p
		C = q
		D = 4
		goto b
	}
	aJ = ez
	goto M
N:
	h = h + 4
	bk = aJ
	e = e - 1
	goto C
O:
	eD = *(*int32)(unsafe.Add(a, _consts[12]))
	aO = eD
	goto P
Q:
	bH = 0
	eF = m.G1
	if eF == 2 {
		goto bc
	}
	aQ = aO
	aR = d
	bI = bH
bd:
	eN = m.G1
	if eN == 2 {
		goto be
	}
	aS = bH
bf:
	eU = m.G1
	if eU == 0 {
		goto bg
	}
	af = aR
	ag = bI
bh:
	eX = m.G1
	bJ = 0
	if base.B2i32(eX == bJ)|base.B2i32(aS == bJ) != 0 {
		goto bi
	}
	bK = af
bj:
	e0 = m.G1
	if e0 != 0 {
		goto bk
	}
	ah = ag + 8
bl:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aS == 1) != 0 {
		goto bm
	}
	bL = ah
bn:
	e4 = m.G1
	if e4 == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fe = m.G1
	if fe == 1 {
		x = aO
		y = aL
		z = ae
		A = d
		B = aM
		C = aN
		D = 5
		goto b
	}
	bP = bO
	goto R
bc:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(aP)))
	eL = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aQ = eK
	aR = eM
	bI = eL
	goto bd
l:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bN
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ag
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 12
	bO = 0
	goto k
be:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	aS = eT
	goto bf
bg:
	eV = m.G0
	Q = eV - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aR
	eW = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = eW
	af = Q + 8
	ag = Q
	goto bh
bi:
	m.StepsLeft = b - 1
	eY = Fn7606(m, af)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		bM = af
		bN = 0
		goto l
	}
	bK = eY
	goto bj
bk:
	ah = bK
	goto bl
bm:
	aT = 1
	m.StepsLeft = b - 1
	e2 = Fn6087(m, aT, ah, aQ)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == aT {
		bM = ah
		bN = aT
		goto l
	}
	bL = e2
	goto bn
bo:
	m.G0 = ag + 16
	bO = bL
	goto k
S:
	m.G0 = R + 16
	m.StepsLeft = b
	return bP
}
func Fn3525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aE, aF, aG, aH, aI, r, aJ, aK, aL, aM, aN, g, s, h, ab int32
	var ac, aO, aP, aQ, aR, aS, aT, aU, d, aV, aW, ad, w, x, aX, N int32
	var ae, O, aY, af, ag, aZ, a0, y, a1, z, a2, a3, ah, a4, P, a5 int32
	var t, A, a6, a7, u, a8, a9, ba, Q, bb, bc, bd, ai, aj, e, f int32
	var be, ak, B, bf, R, bg, bh, bi, bj, bk, p, bl, bm, bn, bo, bp int32
	var bq, S, C, D, E, al, am, br, bs, bt, bu, bv, bw, bx, T, by int32
	var bz, U, an, bA, bB, bC, F, G, V, bD, ao, ap, bE, bF, i, bG int32
	var bH, aq, H, I, W, bI, ar, as, at, bJ, au, av, aw, ax, bK, ay int32
	var bL, bM, az, aA, aB, aC, bN, bO, bP, bQ, bR, bS, q, bT, bU, bV int32
	var aD, bW, c, bX, J, bY, X, Y, bZ, b0, Z, b1, K, b2, b3, b4 int32
	var b5, aa, b6, b7, b8, b9, ca, j, k, l, n, o, cb, cc, cd, ce int32
	var cf, cg, v, ch, ci, cj int32
	L = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	g = l0
	s = l1
	h = l2
	ab = L
	ac = L
i:
	aO = m.G1
	if aO == 2 {
		goto j
	}
	d = L
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	w = ab
	x = ac
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	O = w
o:
	aY = m.G1
	af = 0
	if base.B2i32(aY == af)|base.B2i32(d == af) != 0 {
		goto p
	}
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	y = O
s:
	a1 = m.G1
	if a1 != 0 {
		goto t
	}
	z = 1
u:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	P = y
w:
	a5 = m.G1
	if a5 == 0 {
		aj = g
		e = z
		f = P
		goto x
	}
	t = z
	A = P
y:
	a6 = m.G1
	if a6 == 0 {
		goto z
	}
	u = g
A:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	Q = A
C:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
	ai = t
E:
	aj = u
	e = ai
	f = Q
x:
	be = m.G1
	if be == 0 {
		goto F
	}
	B = aj
G:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	c = B
I:
	bX = m.G1
	if bX == 0 {
		goto J
	}
	J = h
K:
	bY = m.G1
	if bY == 0 {
		goto L
	}
	Y = J
M:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
O:
	Z = Y
e:
	b1 = m.G1
	if b1 == 0 {
		goto P
	}
	K = Z
Q:
	b2 = m.G1
	if b2 == 0 {
		goto R
	}
S:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
c:
	b5 = m.G1
	if b5 != 0 {
		goto U
	}
	aa = base.B2i32(c == 0)
V:
	b6 = m.G1
	if b6 == 0 {
		goto W
	}
X:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(d == 7) != 0 {
		goto Y
	}
b:
	ca = m.G1
	if ca == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	s = aN
	h = aK
	ab = aL
	ac = aM
	goto i
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = o
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = x
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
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
	d = aU
	goto k
l:
	aW = m.G0
	ad = aW - 16
	m.G0 = ad
	w = base.B2i32(g <= 0)
	x = ad
	goto m
n:
	if w != 0 {
		ae = w
		goto aa
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	switch g - 1 {
	case 0:
		y = N
		goto s
	case 1:
		t = s
		A = N
		goto y
	default:
		ae = N
	}
aa:
	O = ae
	goto o
p:
	ag = 1
	m.StepsLeft = b - 1
	Fn8601(m, g, ag, 2)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == ag {
		j = g
		k = s
		l = h
		n = O
		o = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	z = s
	goto u
v:
	m.StepsLeft = b - 1
	a3 = Fn3512(m, y)
	a = m.M
	b = m.StepsLeft
	ah = 1
	a4 = m.G1
	if a4 == ah {
		j = g
		k = z
		l = h
		n = y
		o = ah
		goto a
	}
	P = a3
	goto w
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = a7
	goto A
B:
	m.StepsLeft = b - 1
	a9 = Fn3512(m, A)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		j = u
		k = t
		l = h
		n = A
		o = 2
		goto a
	}
	Q = a9
	goto C
D:
	m.StepsLeft = b - 1
	bc = Fn3512(m, u)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		j = u
		k = t
		l = h
		n = Q
		o = 3
		goto a
	}
	ai = bc
	goto E
F:
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ak
	B = ak
	goto G
H:
	R = 0
	bg = m.G1
	if bg == 2 {
		goto ab
	}
	S = B
	C = h
	D = 14
	E = 20
	al = R
	am = R
ac:
	br = m.G1
	if br == 2 {
		goto ad
	}
	T = R
ae:
	by = m.G1
	if by == 0 {
		goto af
	}
	F = S
	G = al
	V = am
ag:
	bD = m.G1
	ao = 0
	if base.B2i32(bD == ao)|base.B2i32(T == ao) != 0 {
		goto ah
	}
	i = F
ai:
	bG = m.G1
	bH = m.G1
	if bH != 0 {
		goto aj
	}
	aq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if i&3 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if H&31 != 26 {
		goto d
	}
	if H&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H & -131078
	as = H
	at = aq
ak:
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	au = as
	av = at
	aw = base.B2i32(bJ&64 == 0)
al:
	if aw != 0 {
		goto am
	}
	ax = 1
an:
	if ax != 0 {
		goto ao
	}
ap:
	bM = m.G1
	if bM == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bW = m.G1
	if bW == 1 {
		j = B
		k = e
		l = h
		n = f
		o = 4
		goto a
	}
	c = aD
	goto I
ab:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S = bl
	C = bq
	D = bm
	E = bn
	al = bo
	am = bp
	goto ac
g:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aC
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = V
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 24
	aD = 0
	goto f
ad:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	T = bx
	goto ae
af:
	bz = m.G0
	U = bz - 16
	m.G0 = U
	an = 12
	bA = *(*int32)(unsafe.Add(a, uint32(S+28)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+an)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+328)))
	F = bC
	G = U
	V = U + an
	goto ag
ah:
	ap = 1
	m.StepsLeft = b - 1
	bE = Fn4460(m, F, C, D, ap, E, V)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == ap {
		az = F
		aA = D
		aB = E
		aC = 0
		goto g
	}
	i = bE
	goto ai
aj:
	au = D
	av = E
	aw = C
	goto al
d:
	I = int32(uint32(aq-12) >> 2)
	W = 127
	bI = base.B2i32(uint32(I) < uint32(W))
	if uint32(I) < uint32(W) {
		goto ar
	}
	ar = W
as:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ar<<19 | 1610612736
	as = bI
	at = I
	goto ak
ar:
	ar = I
	goto as
am:
	ax = bG
	goto an
ao:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(T == 1) != 0 {
		goto at
	}
au:
	goto ap
at:
	m.StepsLeft = b - 1
	Fn4461(m, i)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bL = m.G1
	if bL == ay {
		az = i
		aA = au
		aB = av
		aC = ay
		goto g
	}
	goto au
aq:
	m.G0 = G + 16
	aD = i
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f
	J = base.B2i32(f == 0)
	goto K
L:
	if J != 0 {
		Z = J
		goto e
	}
	X = f & 3
	if X != 0 {
		Z = X
		goto e
	}
	Y = X
	goto M
N:
	m.StepsLeft = b - 1
	Fn4467(m, c, f)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		j = c
		k = e
		l = Y
		n = f
		o = 5
		goto a
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	K = base.B2i32(e == 0)
	goto Q
R:
	if K != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn4467(m, c, e)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		j = c
		k = e
		l = K
		n = f
		o = 6
		goto a
	}
	goto c
U:
	aa = e
	goto V
W:
	if aa != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b7&8 != 0 {
		goto b
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		j = c
		k = aa
		l = K
		n = f
		o = 7
		goto a
	}
	goto b
Z:
	m.G0 = x + 16
	m.StepsLeft = b
	return c
}
func Fn3538(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, E, F, G, H, I, q, J, K, L, e, b, t, N, O, P int32
	var Q, R, S, T, u, U, v, w, c, V, W, g, x, h, X, i int32
	var y, j, Y, k, z, l, Z, n, A, o, aa, r, ab, ac, ad, B int32
	var C, ae, D, f, af, ag, ah, ai, aj, ak, al, s, am, an, ao int32
	p = 0
	E = m.G1
	if E == 2 {
		goto j
	}
	e = l0
	b = l1
	t = p
k:
	N = m.G1
	if N == 2 {
		goto l
	}
	u = p
m:
	U = m.G1
	if U == 0 {
		goto n
	}
	w = p
	c = t
o:
	V = m.G1
	if V == 0 {
		goto p
	}
q:
	r = 0
	ab = m.G1
	if base.B2i32(ab == r)|base.B2i32(u == r) != 0 {
		goto r
	}
	B = e
s:
	if B != 0 {
		goto t
	}
	C = r
u:
	ae = m.G1
	if ae != 0 {
		goto v
	}
	D = C
w:
	f = D
a:
	af = m.G1
	if af == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = J
	b = L
	t = K
	goto k
y:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 12
	m.StepsLeft = d
	return 0
l:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	u = T
	goto m
n:
	v = 0
	w = base.B2i32(b == v)
	c = v
	goto o
p:
	if w != 0 {
		f = c
		goto a
	}
	if b&3 != 0 {
		f = c
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if W&31 != 14 {
		f = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if g == 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	h = g + 4
b:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if i == 0 {
		goto g
	}
	if i&3 != 0 {
		goto g
	}
	j = i + 4
c:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if X != Y {
		f = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if k == 0 {
		goto h
	}
	if k&3 != 0 {
		goto h
	}
	l = k + 4
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if n == 0 {
		goto i
	}
	if n&3 != 0 {
		goto i
	}
	o = n + 4
e:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if Z != aa {
		f = c
		goto a
	}
	goto q
f:
	switch g {
	case 0:
		h = 18725124
		goto b
	default:
	case 2:
		goto z
	case 6:
		goto A
	}
	if g&1 != 0 {
		goto B
	}
	x = 18726620
C:
	h = x
	goto b
A:
	h = 18725120
	goto b
z:
	h = 18725116
	goto b
B:
	x = 18725052
	goto C
g:
	switch i {
	case 0:
		j = 18725124
		goto c
	default:
	case 2:
		goto D
	case 6:
		goto E
	}
	if i&1 != 0 {
		goto F
	}
	y = 18726620
G:
	j = y
	goto c
E:
	j = 18725120
	goto c
D:
	j = 18725116
	goto c
F:
	y = 18725052
	goto G
h:
	switch k {
	case 0:
		l = 18725124
		goto d
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	if k&1 != 0 {
		goto J
	}
	z = 18726620
K:
	l = z
	goto d
I:
	l = 18725120
	goto d
H:
	l = 18725116
	goto d
J:
	z = 18725052
	goto K
i:
	switch n {
	case 0:
		o = 18725124
		goto e
	default:
	case 2:
		goto L
	case 6:
		goto M
	}
	if n&1 != 0 {
		goto N
	}
	A = 18726620
O:
	o = A
	goto e
M:
	o = 18725120
	goto e
L:
	o = 18725116
	goto e
N:
	A = 18725052
	goto O
r:
	m.StepsLeft = d - 1
	ac = Fn3510(m, e, b)
	a = m.M
	d = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto y
	}
	B = ac
	goto s
t:
	C = 6
	goto u
v:
	D = c
	goto w
x:
	m.StepsLeft = d
	return f
}
func Fn3546(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bg, bh, bi, bj, bk, af, bl, bm, bn, d, ax, ay, bo, bp, bq int32
	var br, bs, bt, bu, q, bv, bw, az, aA, aB, c, ag, r, bx, by, ah int32
	var bz, aC, ai, bA, bB, aD, aE, bC, aF, aG, bD, bE, bF, aH, B, bG int32
	var bH, bI, bJ, bK, s, bL, bM, bN, bO, bP, j, C, aI, aJ, aK, bQ int32
	var bR, bS, bT, bU, bV, bW, aj, bX, bY, h, aL, t, D, E, bZ, aM int32
	var b0, b1, u, b2, ak, b3, al, F, b4, b5, aN, G, aO, b6, am, b7 int32
	var b8, an, b9, aP, aQ, aR, ca, aS, aT, aU, cb, cc, cd, ce, cf, cg int32
	var v, ch, ci, cj, aV, ck, H, cl, aW, ao, cm, ap, w, cn, aX, aY int32
	var I, co, aZ, J, e, cp, a0, a1, a2, K, cq, x, cr, cs, ct, cu int32
	var cv, k, cw, cx, cy, cz, cA, cB, aq, l, L, a3, N, O, cC, cD int32
	var cE, cF, cG, cH, cI, y, cJ, cK, P, Q, i, cL, a4, cM, cN, a5 int32
	var cO, cP, R, cQ, a6, cR, cS, ar, a7, cT, cU, a8, a9, cV, S, T int32
	var U, cW, cX, cY, z, cZ, as, c0, c1, V, c2, c3, c4, W, c5, ba int32
	var X, Y, Z, aa, ab, c6, c7, c8, c9, da, db, n, dc, dd, de, bb int32
	var bc, df, at, dg, A, o, dh, bd, di, dj, be, bf, au, dk, f, g int32
	var dl, dm, av, dn, do, dp, ac, ad, ae, dq, dr, ds, dt, du, dv, aw int32
	var dw, dx, dy int32
	var dz float64
	p = 0
	bg = m.G1
	if bg == 2 {
		goto o
	}
	d = l0
	ax = p
	ay = p
p:
	bo = m.G1
	if bo == 2 {
		goto q
	}
	q = p
r:
	bv = m.G1
	if bv == 0 {
		goto s
	}
	c = ax
	ag = p
	r = ay
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	ah = ag
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	aC = p
	ai = ah
x:
	bA = m.G1
	if bA == 0 {
		goto y
	}
z:
	bF = m.G1
	aH = 0
	if base.B2i32(bF == aH)|base.B2i32(q == aH) != 0 {
		goto A
	}
	H = c
B:
	cl = m.G1
	if cl == 0 {
		goto C
	}
	ao = H
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	w = ao
g:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	aY = w
G:
	I = aY
e:
	co = m.G1
	if co == 0 {
		goto H
	}
	J = d
	e = I
I:
	cp = m.G1
	if cp == 0 {
		goto J
	}
	K = J
K:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(q == 1) != 0 {
		goto L
	}
	at = e
M:
	dg = m.G1
	if dg == 0 {
		bf = K
		au = at
		goto N
	}
	A = K
	o = at
f:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(q == 2) != 0 {
		goto O
	}
	be = o
P:
	bf = A
	au = be
N:
	dk = m.G1
	if dk == 0 {
		goto Q
	}
	f = bf
	g = au
a:
	dl = m.G1
	if dl == 0 {
		goto R
	}
	av = f
S:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(q == 3) != 0 {
		goto T
	}
U:
	dp = m.G1
	if dp == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(af)))
	bm = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(af)+8))
	d = bl
	ax = bm
	ay = bn
	goto p
b:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ae
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ac
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = r
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	m.StepsLeft = b
	return 0
q:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	q = bu
	goto r
s:
	bw = m.G0
	az = 16
	aA = bw - az
	m.G0 = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d+az)))
	c = aB
	ag = base.B2i32(aB == 0)
	r = aA
	goto t
u:
	if ag != 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by&31 == 4 {
		f = d
		g = c
		goto a
	}
h:
	ah = c & 1
	goto v
w:
	if ah != 0 {
		w = c
		goto g
	}
	aC = base.B2i32(c == 0)
	ai = c & 2
	goto x
y:
	if aC != 0 {
		goto i
	}
	if ai != 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bB&31 - 4 {
	case 0:
		ao = c
		goto D
	default:
	case 6:
		w = c
		goto g
	case 11:
		goto W
	}
i:
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if bC&32 != 0 {
		goto j
	}
	aF = 0
	if base.B2i32(ai == aF) == base.B2i32(c == aF) {
		f = d
		g = c
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bD = *(*int32)(unsafe.Add(a, _consts[4]))
	if aG == bD {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, _consts[26]))
	if bE == aG {
		f = d
		g = c
		goto a
	}
j:
	goto z
W:
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aE = base.B2i32(aD != 1)
	if aD != 1 {
		f = d
		g = aE
		goto a
	}
	I = aE
	goto e
A:
	B = 0
	bG = m.G1
	if bG == 2 {
		goto X
	}
	j = c
	C = 1
	aI = B
	aJ = B
	aK = B
Y:
	bQ = m.G1
	if bQ == 2 {
		goto Z
	}
	aj = B
aa:
	bX = m.G1
	if bX == 0 {
		goto ab
	}
	t = aI
	D = aJ
	E = aK
ac:
	bZ = m.G1
	aM = 0
	if base.B2i32(bZ == aM)|base.B2i32(aj == aM) != 0 {
		goto ad
	}
	u = D
ae:
	b2 = m.G1
	if b2 != 0 {
		goto af
	}
	ak = base.B2i32(u == 0)
ag:
	b3 = m.G1
	if b3 == 0 {
		goto ah
	}
	aO = u
ai:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(aj == 1) != 0 {
		goto aj
	}
	an = j
ak:
	b9 = m.G1
	if b9 != 0 {
		goto al
	}
	if an&-3 != 0 {
		goto am
	}
	aP = 0
an:
	aQ = aP
ao:
	aR = aQ
ap:
	ca = m.G1
	if ca == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ck = m.G1
	if ck == 1 {
		ac = d
		ad = c
		ae = 0
		goto b
	}
	H = aV
	goto B
X:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = bL
	C = bP
	aI = bM
	aJ = bN
	aK = bO
	goto Y
l:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aU
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aT
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	aV = 0
	goto k
Z:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aj = bW
	goto aa
ab:
	bY = m.G0
	h = bY - 32
	m.G0 = h
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 303130
	t = h
	D = aL
	E = h + 8
	goto ac
ad:
	m.StepsLeft = b - 1
	b0 = Fn8624(m, D, j, 140, E)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aS = D
		aT = E
		aU = 0
		goto l
	}
	u = b0
	goto ae
af:
	ak = E
	goto ag
ah:
	if ak != 0 {
		G = u
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if al == 0 {
		G = al
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(al+8)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if b4&15 != 1 {
		G = F
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if b5 != 3406 {
		G = F
		goto c
	}
	if j == C {
		goto ar
	}
	aN = 0
as:
	aR = aN
	goto ap
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = C
	aO = G
	goto ai
ar:
	aN = 6
	goto as
aj:
	am = 1
	m.StepsLeft = b - 1
	b7 = Fn8625(m, j, 140, am, t)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == am {
		aS = aO
		aT = ak
		aU = am
		goto l
	}
	an = b7
	goto ak
al:
	aQ = an
	goto ao
am:
	aP = 6
	goto an
aq:
	m.G0 = t + 32
	aV = aR
	goto k
C:
	aW = base.B2i32(H == 0)
	if H == 0 {
		f = d
		g = aW
		goto a
	}
	I = aW
	goto e
E:
	dz = *(*float64)(unsafe.Add(a, uint32(ao+12)))
	ap = base.F64_eq(dz, float64(0))
	if ap != 0 {
		I = ap
		goto e
	}
	f = d
	g = ap
	goto a
F:
	aX = base.B2i32(w != 1)
	if w != 1 {
		f = d
		g = aX
		goto a
	}
	aY = aX
	goto G
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	J = base.B2i32(aZ == 0)
	e = aZ
	goto I
J:
	if J != 0 {
		A = J
		o = e
		goto f
	}
	a0 = e & 3
	if a0 != 0 {
		A = a0
		o = e
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = base.B2i32(a1&31 != 5)
	if a1&31 != 5 {
		A = a2
		o = e
		goto f
	}
	K = a2
	goto K
L:
	x = 0
	cr = m.G1
	if cr == 2 {
		goto at
	}
	aq = e
	l = 10
	L = x
	a3 = x
	N = x
	O = x
au:
	cC = m.G1
	if cC == 2 {
		goto av
	}
	y = x
aw:
	cJ = m.G1
	if cJ == 0 {
		goto ax
	}
	Q = aq
	i = a3
ay:
	cL = m.G1
	a4 = 0
	if base.B2i32(cL == a4)|base.B2i32(y == a4) != 0 {
		goto az
	}
	a5 = Q
aA:
	cO = m.G1
	if cO == 0 {
		goto aB
	}
	R = a5
aC:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(y == 1) != 0 {
		goto aD
	}
aE:
	cS = m.G1
	if cS == 0 {
		goto aF
	}
	S = R
	T = N
	U = O
aG:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(y == 2) != 0 {
		goto aH
	}
	z = S
aI:
	cZ = m.G1
	if cZ != 0 {
		goto aJ
	}
	as = base.B2i32(L == 0)
aK:
	c0 = m.G1
	if c0 == 0 {
		goto aL
	}
	V = z
aM:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(y == 3) != 0 {
		goto aN
	}
aO:
	c4 = m.G1
	if c4 == 0 {
		goto aP
	}
	W = V
m:
	c5 = m.G1
	if c5 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bc = 1
	df = m.G1
	if df == bc {
		ac = K
		ad = e
		ae = bc
		goto b
	}
	at = bb
	goto M
at:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 24
	cv = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	cx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aq = cw
	l = cB
	L = cx
	a3 = cy
	N = cz
	O = cA
	goto au
d:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ab
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aa
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 24
	bb = 0
	goto n
av:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	y = cI
	goto aw
ax:
	cK = m.G0
	P = cK - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aq
	Q = P + 12
	i = P
	goto ay
az:
	m.StepsLeft = b - 1
	cM = Fn7606(m, Q)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		X = Q
		Y = l
		Z = N
		aa = O
		ab = 0
		goto d
	}
	a5 = cM
	goto aA
aB:
	cP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	R = cP
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn7610(m, R)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cR = m.G1
	if cR == a6 {
		X = R
		Y = l
		Z = N
		aa = O
		ab = a6
		goto d
	}
	goto aE
aF:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = ar + 16
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if cT&32 != 0 {
		goto aR
	}
	a8 = a7
aS:
	if L != 0 {
		goto aT
	}
	a9 = i + 8
aU:
	cV = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	S = cV
	T = a8
	U = a9
	goto aG
aR:
	cU = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = cU
	goto aS
aT:
	a9 = 0
	goto aU
aH:
	m.StepsLeft = b - 1
	cX = Fn3281(m, T, S, U, 0, l, 7)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		X = S
		Y = l
		Z = T
		aa = U
		ab = 2
		goto d
	}
	z = cX
	goto aI
aJ:
	as = l
	goto aK
aL:
	if as != 0 {
		W = z
		goto m
	}
	if z != 2 {
		W = z
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = c1
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn3286(m, V)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		X = V
		Y = as
		Z = T
		aa = U
		ab = 3
		goto d
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.G0 = i + 16
	if W == 2 {
		goto aV
	}
	ba = W
aW:
	bb = ba
	goto n
aV:
	ba = 1
	goto aW
O:
	bd = 0
	m.StepsLeft = b - 1
	di = Fn8625(m, o, 3489, bd, bd)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		ac = A
		ad = o
		ae = 2
		goto b
	}
	be = di
	goto P
Q:
	m.G0 = r + 16
	m.StepsLeft = b
	return au
R:
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	dm = *(*int32)(unsafe.Add(a, _consts[23]))
	av = dm
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, av, 16829686, r)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		ac = av
		ad = g
		ae = 3
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aL, aM, aN, aO, aP, l, aQ, aR, aS, aT, aU, f, O, d, af int32
	var ag, aV, aW, aX, aY, aZ, a0, a1, n, a2, a3, ah, v, o, a4, i int32
	var a5, b, P, a6, ai, Q, a7, a8, aj, ak, a9, al, am, ba, bb, bc int32
	var an, w, bd, be, bf, bg, bh, p, bi, bj, bk, bl, bm, j, x, ao int32
	var ap, aq, bn, bo, bp, bq, br, bs, bt, R, bu, bv, h, ar, q, y int32
	var z, bw, as, bx, by, r, bz, S, bA, T, A, bB, bC, at, B, au int32
	var bD, U, bE, bF, V, bG, av, aw, ax, bH, ay, az, aA, bI, bJ, bK int32
	var bL, bM, bN, s, bO, bP, bQ, aB, bR, C, bS, aC, W, bT, X, t int32
	var bU, aD, aE, D, bV, bW, bX, E, F, bY, bZ, b0, b1, b2, b3, G int32
	var b4, b5, b6, b7, H, Y, Z, aa, b8, b9, ca, cb, cc, cd, ce, cf int32
	var aF, aG, cg, ch, aH, ci, cj, ck, cl, cm, cn, co, I, cp, cq, cr int32
	var aI, aJ, cs, ab, ct, ac, ad, cu, aK, cv, cw, e, g, cx, cy, ae int32
	var cz, cA, cB, J, K, L, N, cC, cD, cE, cF, cG, cH, u, cI, cJ int32
	var cK int32
	var cL float64
	k = 0
	aL = m.G1
	if aL == 2 {
		goto l
	}
	f = l0
	O = l1
	d = l2
	af = k
	ag = k
m:
	aV = m.G1
	if aV == 2 {
		goto n
	}
	n = k
o:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	v = af
	o = ag
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	b = v
	P = k
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	ai = k
	Q = P
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
w:
	bc = m.G1
	an = 0
	if base.B2i32(bc == an)|base.B2i32(n == an) != 0 {
		goto x
	}
	C = b
y:
	bS = m.G1
	if bS == 0 {
		goto z
	}
	W = C
A:
	bT = m.G1
	if bT == 0 {
		goto B
	}
	t = W
e:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	aE = t
D:
	D = aE
d:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	E = d
	F = D
F:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(n == 1) != 0 {
		goto G
	}
	ab = F
H:
	ct = m.G1
	if ct == 0 {
		goto I
	}
	ac = E
	ad = ab
J:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(n == 2) != 0 {
		goto K
	}
L:
	cw = m.G1
	if cw == 0 {
		goto M
	}
	e = ac
	g = ad
a:
	cx = m.G1
	if cx == 0 {
		goto N
	}
	ae = f
O:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(n == 3) != 0 {
		goto P
	}
Q:
	cB = m.G1
	if cB == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+16))
	f = aQ
	O = aR
	d = aS
	af = aT
	ag = aU
	goto m
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = N
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 20
	m.StepsLeft = c
	return 0
n:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	n = a1
	goto o
p:
	a3 = m.G0
	ah = a3 - 16
	m.G0 = ah
	v = base.B2i32(2 <= uint32(f))
	o = ah
	goto q
r:
	if v != 0 {
		ac = d
		ad = v
		goto J
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if i == 0 {
		goto f
	}
	if i&3 != 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a5&31 == 4 {
		e = d
		g = i
		goto a
	}
f:
	b = i
	P = i & 1
	goto s
t:
	if P != 0 {
		t = b
		goto e
	}
	ai = base.B2i32(b == 0)
	Q = b & 2
	goto u
v:
	if ai != 0 {
		goto g
	}
	if Q != 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	switch a8&31 - 4 {
	case 0:
		W = b
		goto A
	default:
	case 6:
		t = b
		goto e
	case 11:
		goto S
	}
g:
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if a9&32 != 0 {
		goto h
	}
	al = 0
	if base.B2i32(Q == al) == base.B2i32(b == al) {
		e = d
		g = b
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ba = *(*int32)(unsafe.Add(a, _consts[4]))
	if am == ba {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, _consts[26]))
	if bb == am {
		e = d
		g = b
		goto a
	}
h:
	goto w
S:
	aj = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ak = base.B2i32(aj != 1)
	if aj != 1 {
		e = d
		g = ak
		goto a
	}
	D = ak
	goto d
x:
	w = 0
	bd = m.G1
	if bd == 2 {
		goto T
	}
	j = b
	x = 1
	ao = w
	ap = w
	aq = w
U:
	bn = m.G1
	if bn == 2 {
		goto V
	}
	R = w
W:
	bu = m.G1
	if bu == 0 {
		goto X
	}
	q = ao
	y = ap
	z = aq
Y:
	bw = m.G1
	as = 0
	if base.B2i32(bw == as)|base.B2i32(R == as) != 0 {
		goto Z
	}
	r = y
aa:
	bz = m.G1
	if bz != 0 {
		goto ab
	}
	S = base.B2i32(r == 0)
ac:
	bA = m.G1
	if bA == 0 {
		goto ad
	}
	au = r
ae:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(R == 1) != 0 {
		goto af
	}
	V = j
ag:
	bG = m.G1
	if bG != 0 {
		goto ah
	}
	if V&-3 != 0 {
		goto ai
	}
	av = 0
aj:
	aw = av
ak:
	ax = aw
al:
	bH = m.G1
	if bH == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bR = m.G1
	if bR == 1 {
		J = f
		K = d
		L = b
		N = 0
		goto b
	}
	C = aB
	goto y
T:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = bi
	x = bm
	ao = bj
	ap = bk
	aq = bl
	goto U
j:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aA
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = az
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	aB = 0
	goto i
V:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	R = bt
	goto W
X:
	bv = m.G0
	h = bv - 32
	m.G0 = h
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 303130
	q = h
	y = ar
	z = h + 8
	goto Y
Z:
	m.StepsLeft = c - 1
	bx = Fn8624(m, y, j, 140, z)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		ay = y
		az = z
		aA = 0
		goto j
	}
	r = bx
	goto aa
ab:
	S = z
	goto ac
ad:
	if S != 0 {
		B = r
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if T == 0 {
		B = T
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(T+8)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bB&15 != 1 {
		B = A
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if bC != 3406 {
		B = A
		goto c
	}
	if j == x {
		goto an
	}
	at = 0
ao:
	ax = at
	goto al
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	au = B
	goto ae
an:
	at = 6
	goto ao
af:
	U = 1
	m.StepsLeft = c - 1
	bE = Fn8625(m, j, 140, U, q)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == U {
		ay = au
		az = S
		aA = U
		goto j
	}
	V = bE
	goto ag
ah:
	aw = V
	goto ak
ai:
	av = 6
	goto aj
am:
	m.G0 = q + 32
	aB = ax
	goto i
z:
	aC = base.B2i32(C == 0)
	if C == 0 {
		e = d
		g = aC
		goto a
	}
	D = aC
	goto d
B:
	cL = *(*float64)(unsafe.Add(a, uint32(W+12)))
	X = base.F64_eq(cL, float64(0))
	if X != 0 {
		D = X
		goto d
	}
	e = d
	g = X
	goto a
C:
	aD = base.B2i32(t != 1)
	if t != 1 {
		e = d
		g = aD
		goto a
	}
	aE = aD
	goto D
E:
	bW = *(*int32)(unsafe.Add(a, _consts[27]))
	bX = *(*int32)(unsafe.Add(a, uint32(d+12)))
	E = bX
	F = bW
	goto F
G:
	bZ = m.G1
	if bZ == 2 {
		goto ap
	}
	H = E
	Y = F
	Z = f
	aa = O
aq:
	b8 = m.G1
	b9 = m.G1
	if b9 == 2 {
		goto ar
	}
	aF = 0
as:
	if base.B2i32(b8 == 0)|base.B2i32(aF == 0) != 0 {
		goto at
	}
	aH = H
au:
	ci = m.G1
	if ci == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aJ = 1
	cs = m.G1
	if cs == aJ {
		J = f
		K = E
		L = F
		N = aJ
		goto b
	}
	ab = aI
	goto H
ap:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = b4
	Y = b5
	Z = b6
	aa = b7
	goto aq
aw:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aa
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	aI = 0
	goto k
ar:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aF = cf
	goto as
at:
	aG = 1
	m.StepsLeft = c - 1
	cg = Fn8649(m, H, Y, Z, aa, aG)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == aG {
		goto aw
	}
	aH = cg
	goto au
av:
	aI = aH
	goto k
I:
	m.G0 = o + 16
	m.StepsLeft = c
	return ab
K:
	aK = 1
	m.StepsLeft = c - 1
	Fn8601(m, f, 0, aK)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == aK {
		J = f
		K = ac
		L = ad
		N = 2
		goto b
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	cy = *(*int32)(unsafe.Add(a, _consts[23]))
	ae = cy
	goto O
P:
	m.StepsLeft = c - 1
	Fn3993(m, ae, 16851862, o)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		J = ae
		K = e
		L = g
		N = 3
		goto b
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, J, K, L, N, O, h, P, Q, R, S, c, i, r, s, T int32
	var U, V, W, X, Y, Z, d, aa, v, ab, ac, w, j, x, y, ad int32
	var ae, af, z, ag, A, B, ah, ai, t, aj, C, ak, al, k, am, D int32
	var an, ao, E, ap, aq, l, ar, as, at, F, au, av, n, aw, ax, ay int32
	var G, az, aA, o, aB, aC, aD, H, aE, aF, p, aG, aH, aI, I, aJ int32
	var aK, u, aL, aM, aN, e, f, aO, aP, aQ, aR, aS, aT, q, aU, aV int32
	var aW int32
	g = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	c = l0
	i = l1
	r = l2
	s = l3
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	d = g
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	w = g
	j = g
	x = g
	y = g
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
i:
	ag = m.G1
	A = 0
	if base.B2i32(ag == A)|base.B2i32(d == A) != 0 {
		goto j
	}
	t = c
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	C = t
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	k = C
o:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
q:
	ao = m.G1
	if ao == 0 {
		goto r
	}
	E = k
s:
	ap = m.G1
	if ap == 0 {
		goto t
	}
	l = E
u:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
w:
	at = m.G1
	if at == 0 {
		goto x
	}
	F = l
y:
	au = m.G1
	if au == 0 {
		goto z
	}
	n = F
A:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
C:
	ay = m.G1
	if ay == 0 {
		goto D
	}
	G = n
E:
	az = m.G1
	if az == 0 {
		goto F
	}
	o = G
G:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	aD = m.G1
	if aD == 0 {
		goto J
	}
	H = o
K:
	aE = m.G1
	if aE == 0 {
		goto L
	}
	p = H
M:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
O:
	aI = m.G1
	if aI == 0 {
		goto P
	}
	I = p
Q:
	aJ = m.G1
	if aJ == 0 {
		goto R
	}
	u = I
S:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
U:
	aN = m.G1
	if aN == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = P
	i = Q
	r = R
	s = S
	goto c
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = f
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = s
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	m.StepsLeft = b
	return 0
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	d = Z
	goto e
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+24)))
	w = ac
	j = v & 3
	x = v
	y = base.B2i32(i != -1)
	goto g
h:
	if j|y == 0 {
		C = c
		goto m
	}
	if j == 3 {
		E = c
		goto s
	}
	if c == w {
		F = c
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	if ae != 0 {
		G = c
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if af != 0 {
		H = c
		goto K
	}
	if j != 0 {
		goto W
	}
	z = 1
X:
	if z == 0 {
		I = c
		goto Q
	}
	goto i
W:
	z = x & 4
	goto X
j:
	B = 0
	m.StepsLeft = b - 1
	ah = Fn3802(m, c, i, r, s, c, B)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		e = c
		f = B
		goto a
	}
	t = ah
	goto k
l:
	m.StepsLeft = b
	return t
n:
	al = *(*int32)(unsafe.Add(a, _consts[29]))
	k = al
	goto o
p:
	m.StepsLeft = b - 1
	Fn3993(m, k, 16831003, 0)
	a = m.M
	b = m.StepsLeft
	D = 1
	an = m.G1
	if an == D {
		e = k
		f = D
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aq = *(*int32)(unsafe.Add(a, _consts[29]))
	l = aq
	goto u
v:
	m.StepsLeft = b - 1
	Fn3993(m, l, 16831216, 0)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		e = l
		f = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	av = *(*int32)(unsafe.Add(a, _consts[29]))
	n = av
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, n, 16830967, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		e = n
		f = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aA = *(*int32)(unsafe.Add(a, _consts[29]))
	o = aA
	goto G
H:
	m.StepsLeft = b - 1
	Fn3993(m, o, 16967269, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		e = o
		f = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aF = *(*int32)(unsafe.Add(a, _consts[29]))
	p = aF
	goto M
N:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16831121, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		e = p
		f = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aK = *(*int32)(unsafe.Add(a, _consts[29]))
	u = aK
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, u, 16831042, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		e = u
		f = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3915(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aL, aM, aN, aO, aP, e, aQ, aR, aS, aT, aU, aV, aW, aX, c int32
	var aq, o, p, q, i, f, g, aY, aZ, a0, a1, a2, a3, a4, r, a5 int32
	var j, a6, a7, ar, as, y, ag, k, a8, s, at, ah, ai, aj, a9, au int32
	var ba, bb, av, z, bc, aw, bd, ak, A, t, be, l, ax, ay, az, aA int32
	var aB, u, B, C, aC, n, v, aD, bf, aE, bg, bh, aF, bi, bj, D int32
	var w, bk, al, bl, bm, bn, bo, bp, E, bq, br, bs, bt, F, am, an int32
	var ao, bu, bv, bw, bx, by, bz, bA, bB, aG, aH, bC, bD, aI, bE, bF int32
	var bG, bH, bI, bJ, bK, G, bL, bM, bN, aJ, aK, bO, ap, bP, H, I int32
	var J, K, L, N, O, bQ, bR, P, bS, bT, bU, x, Q, R, S, T int32
	var U, V, W, bV, bW, bX, X, Y, Z, aa, ab, ac, ad, ae, af, bY int32
	var bZ, b0, b1, b2, b3, h, b4, b5, b6 int32
	d = 0
	aL = m.G1
	if aL == 2 {
		goto f
	}
	c = l0
	aq = d
	o = d
	p = d
	q = d
	i = d
	f = d
	g = d
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	r = d
i:
	a5 = m.G1
	if a5 != 0 {
		goto j
	}
	j = base.B2i32(c == 0)
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	y = j
	ag = o
	k = p
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	ai = ag
	aj = q
o:
	a9 = m.G1
	au = 0
	if base.B2i32(a9 == au)|base.B2i32(r == au) != 0 {
		goto p
	}
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	av = ai
	z = aj
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
	A = y
	t = av
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	az = A
	aA = t
	aB = k
	u = z
	B = i
	C = g
w:
	aC = az
	n = aA
	v = aB
	aD = f
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = m.G1
	if bf == 0 {
		goto y
	}
	D = aC
	w = aD
z:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(r == 1) != 0 {
		goto A
	}
	ap = D
B:
	bP = m.G1
	if bP == 0 {
		goto C
	}
	H = ap
	I = n
	J = v
	K = u
	L = B
	N = w
	O = C
c:
	bQ = m.G1
	if bQ == 0 {
		goto D
	}
	P = c
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(r == 2) != 0 {
		goto F
	}
G:
	bU = m.G1
	if bU == 0 {
		goto H
	}
	x = P
	Q = H
	R = I
	S = J
	T = K
	U = L
	V = N
	W = O
b:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(r == 3) != 0 {
		goto I
	}
J:
	bX = m.G1
	if bX == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	aq = aX
	o = aR
	p = aS
	q = aT
	i = aU
	f = aV
	g = aW
	goto g
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = af
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ae
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 32
	m.StepsLeft = b
	return 0
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	r = a4
	goto i
j:
	j = aq
	goto k
l:
	if j != 0 {
		x = c
		Q = j
		R = o
		S = p
		T = q
		U = i
		V = f
		W = g
		goto b
	}
	if c&3 != 0 {
		x = c
		Q = j
		R = o
		S = p
		T = q
		U = i
		V = f
		W = g
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&31 != 12 {
		x = c
		Q = j
		R = o
		S = p
		T = q
		U = i
		V = f
		W = g
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	as = ar & -2
	y = as
	ag = as
	k = ar
	goto m
n:
	s = ag
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = base.B2i32(s == 17966836)
	if s == 17966836 {
		av = s
		z = at
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if ah != 0 {
		s = ah
		goto L
	}
	ai = ah
	aj = at
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, y, 17966836)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		X = c
		Y = y
		Z = ai
		aa = k
		ab = aj
		ac = i
		ad = f
		ae = g
		af = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aw = c + 20
	if k&1 == 0 {
		goto M
	}
	ak = aw
N:
	A = base.B2i32(ak == 0)
	t = ak
	goto u
M:
	bd = *(*int32)(unsafe.Add(a, uint32(aw)))
	ak = bd
	goto N
v:
	if A != 0 {
		H = A
		I = t
		J = k
		K = z
		L = i
		N = f
		O = g
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = base.B2i32(l == 10)
	if l == 10 {
		H = ax
		I = t
		J = k
		K = z
		L = l
		N = f
		O = g
		goto c
	}
	ay = 0
	az = ax
	aA = ay
	aB = ay
	u = l + 12
	B = l
	C = l + 20
	goto w
y:
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if aE&8192 == 0 {
		goto O
	}
	if uint32(n) < uint32(int32(uint32(aE)>>15)&127) {
		aF = u
		goto d
	}
P:
	m.StepsLeft = b
	return c
d:
	bi = *(*int32)(unsafe.Add(a, _consts[32]))
	bj = *(*int32)(unsafe.Add(a, uint32(aF+v)))
	D = bj
	w = bi
	goto z
O:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if bg <= n {
		goto P
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = bh
	goto d
A:
	al = 0
	bl = m.G1
	if bl == 2 {
		goto Q
	}
	F = D
	am = w
	an = al
	ao = al
R:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto S
	}
	aG = al
T:
	if base.B2i32(bu == 0)|base.B2i32(aG == 0) != 0 {
		goto U
	}
	aI = F
V:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aK = 1
	bO = m.G1
	if bO == aK {
		X = c
		Y = D
		Z = n
		aa = v
		ab = u
		ac = B
		ad = w
		ae = C
		af = aK
		goto a
	}
	ap = aJ
	goto B
Q:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	br = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = bq
	am = br
	an = bs
	ao = bt
	goto R
X:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aH
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ao
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	aJ = 0
	goto e
S:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aG = bB
	goto T
U:
	aH = 0
	m.StepsLeft = b - 1
	bC = Fn8637(m, F, am, an, ao, 10, aH)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto X
	}
	aI = bC
	goto V
W:
	aJ = aI
	goto e
C:
	aC = ap
	n = n + 1
	v = v + 4
	aD = w
	goto x
D:
	bR = *(*int32)(unsafe.Add(a, _consts[12]))
	P = bR
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16797126, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		X = P
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = 2
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn4020(m, x, 16797160)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		X = x
		Y = Q
		Z = R
		aa = S
		ab = T
		ac = U
		ad = V
		ae = W
		af = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aQ, aR, aS, aT, aU, d, aV, aW, aX, aY, aZ, a0, a1, a2, c int32
	var S, T, q, ar, as, r, s, a3, a4, a5, a6, a7, a8, a9, t, ba int32
	var bb, at, i, j, bc, bd, au, av, U, k, u, be, v, aw, V, W int32
	var X, bf, ax, bg, bh, C, D, bi, ay, bj, e, Y, bk, l, az, aA int32
	var bl, bm, Z, aa, bn, E, F, G, H, I, bo, aB, bp, bq, br, bs int32
	var bt, n, bu, bv, bw, bx, by, bz, ab, J, w, ac, ad, aC, bA, bB int32
	var bC, bD, bE, bF, bG, ae, bH, bI, g, aD, K, af, x, bJ, aE, ag int32
	var bK, aF, aG, bL, bM, ah, bN, aH, ai, aj, bO, bP, aI, bQ, aJ, bR int32
	var aK, aL, aM, aN, bS, bT, bU, bV, bW, bX, o, bY, bZ, b0, aO, aP int32
	var b1, ak, b2, p, y, z, A, B, b3, b4, b5, al, am, an, ao, ap int32
	var b6, b7, aq, b8, b9, ca, L, N, O, P, Q, R, cb, cc, cd, ce int32
	var cf, cg, f, ch, ci, cj int32
	h = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	c = l0
	S = l1
	T = l2
	q = h
	ar = h
	as = h
	r = h
	s = h
h:
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	t = h
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	i = ar
	j = as
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	U = q
	k = i
	u = s
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	W = U
	X = r
p:
	bf = m.G1
	ax = 0
	if base.B2i32(bf == ax)|base.B2i32(t == ax) != 0 {
		goto q
	}
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	C = W
	D = X
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	E = c
	F = C
	G = k
	H = D
	I = u
v:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(t == 1) != 0 {
		goto w
	}
	ak = E
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
	p = ak
	y = F
	z = G
	A = H
	B = I
b:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(t == 2) != 0 {
		goto z
	}
A:
	b5 = m.G1
	if b5 == 0 {
		goto B
	}
	al = p
	am = y
	an = z
	ao = A
	ap = B
c:
	b6 = m.G1
	if b6 == 0 {
		goto C
	}
	aq = al
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(t == 3) != 0 {
		goto E
	}
F:
	ca = m.G1
	if ca == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 32
	aU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aV
	S = a2
	T = aW
	q = aX
	ar = aY
	as = aZ
	r = a0
	s = a1
	goto h
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = R
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 32
	m.StepsLeft = b
	return 0
i:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	t = a9
	goto j
k:
	bb = m.G0
	at = bb - 16
	m.G0 = at
	i = base.B2i32(c == 0)
	j = at
	goto l
m:
	if i != 0 {
		p = c
		y = q
		z = i
		A = r
		B = s
		goto b
	}
	if c&3 != 0 {
		p = c
		y = q
		z = i
		A = r
		B = s
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&31 != 12 {
		p = c
		y = q
		z = i
		A = r
		B = s
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	U = av
	k = av
	u = au
	goto n
o:
	v = U
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = base.B2i32(v == 17966032)
	if v == 17966032 {
		C = v
		D = aw
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if V != 0 {
		v = V
		goto H
	}
	W = V
	X = aw
	goto p
q:
	m.StepsLeft = b - 1
	Fn4019(m, k, 17966032)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		L = c
		N = W
		O = k
		P = X
		Q = u
		R = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ay = c + 20
	if u&1 == 0 {
		goto I
	}
	e = ay
J:
	if e == 0 {
		al = e
		am = C
		an = k
		ao = D
		ap = u
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y == 10 {
		al = e
		am = C
		an = k
		ao = D
		ap = Y
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e+4)))
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	if l == 0 {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if aA&8192 != 0 {
		goto L
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l+20)))
	bm = *(*int32)(unsafe.Add(a, uint32(l+12)))
	Z = bl
	aa = bm
d:
	bn = *(*int32)(unsafe.Add(a, uint32(e+44)))
	E = bn
	F = aa
	G = bk
	H = Z
	I = Y
	goto v
I:
	bj = *(*int32)(unsafe.Add(a, uint32(ay)))
	e = bj
	goto J
K:
	az = 0
	Z = az
	aa = az
	goto d
L:
	Z = l + 12
	aa = int32(uint32(aA)>>15) & 127
	goto d
w:
	aB = 0
	bp = m.G1
	if bp == 2 {
		goto M
	}
	ab = I
	J = G
	w = S
	ac = T
	ad = E
	aC = aB
N:
	bA = m.G1
	if bA == 2 {
		goto O
	}
	ae = aB
P:
	bH = m.G1
	if bH == 0 {
		goto Q
	}
	K = ab
	af = ad
	x = aC
R:
	bJ = m.G1
	if K != 0 {
		goto S
	}
	aE = 1
T:
	ag = 0
	bK = m.G1
	if base.B2i32(bK == ag)|base.B2i32(ae == ag) != 0 {
		goto U
	}
	aF = ag
V:
	if aF != 0 {
		goto W
	}
	ah = af
X:
	bN = m.G1
	if bN == 0 {
		goto Y
	}
	ai = K
	aj = J
Z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(ae == 1) != 0 {
		goto aa
	}
	aJ = w
ab:
	bR = m.G1
	if bR == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = 1
	b1 = m.G1
	if b1 == aP {
		L = E
		N = F
		O = G
		P = H
		Q = I
		R = aP
		goto a
	}
	ak = aO
	goto x
M:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	by = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ab = bu
	J = bv
	w = bw
	ac = bx
	ad = by
	aC = bz
	goto N
f:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aN
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = x
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	aO = 0
	goto e
O:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ae = bG
	goto P
Q:
	bI = m.G0
	g = bI - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ab
	aD = 0
	K = base.B2i32(w == aD)
	af = aD
	x = g
	goto R
S:
	aE = bJ
	goto T
U:
	aF = aE
	goto V
W:
	aG = 0
	m.StepsLeft = b - 1
	bL = Fn6413(m, w, ac, aG, -1)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aK = K
		aL = J
		aM = af
		aN = aG
		goto f
	}
	ah = bL
	goto X
Y:
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = aH
	ai = x + 8
	aj = aH
	goto Z
aa:
	m.StepsLeft = b - 1
	bP = Fn8784(m, 4743, ai, ah, aj)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bQ = m.G1
	if bQ == aI {
		aK = ai
		aL = aj
		aM = ah
		aN = aI
		goto f
	}
	aJ = bP
	goto ab
ac:
	m.G0 = x + 32
	aO = aJ
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.G0 = j + 16
	m.StepsLeft = b
	return ak
z:
	m.StepsLeft = b - 1
	Fn4020(m, p, 16823649)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		L = p
		N = y
		O = z
		P = A
		Q = B
		R = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	b7 = *(*int32)(unsafe.Add(a, _consts[12]))
	aq = b7
	goto D
E:
	m.StepsLeft = b - 1
	Fn3993(m, aq, 16823612, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		L = aq
		N = am
		O = an
		P = ao
		Q = ap
		R = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ap, aq, ar, as, at, l, au, av, aw, L, n, o, ax, ay, az int32
	var aA, aB, aC, aD, N, aE, aF, O, p, P, aG, aH, h, aI, Q, aJ int32
	var aK, aL, aM, aN, d, aO, aP, aQ, aR, aS, aT, q, r, R, S, s int32
	var T, aU, aV, aW, aX, aY, aZ, a0, t, a1, a2, U, u, v, a3, V int32
	var W, X, Y, w, e, x, y, Z, a4, aa, a5, z, ab, i, A, B int32
	var g, C, a6, ac, ad, ae, a7, a8, a9, ba, bb, D, bc, bd, be, j int32
	var E, F, bf, bg, bh, bi, bj, bk, bl, G, bm, af, bn, bo, H, bp int32
	var ag, bq, br, ah, ai, bs, bt, bu, bv, bw, bx, I, by, bz, bA, bB int32
	var bC, k, bD, J, bE, aj, bF, ak, bG, al, am, bH, bI, bJ, bK, bL int32
	var bM, f, bN, bO, bP, an, bQ, ao, bR, bS, bT, bU, bV, bW, bX, K int32
	var bY, bZ, b0 int32
	c = 0
	ap = m.G1
	if ap == 2 {
		goto e
	}
	L = l0
	n = l2
	o = l3
f:
	ax = m.G1
	if ax == 2 {
		goto g
	}
	N = c
h:
	aE = m.G1
	if aE == 0 {
		goto i
	}
	h = L
j:
	aI = m.G1
	Q = 0
	if base.B2i32(aI == Q)|base.B2i32(N == Q) != 0 {
		goto k
	}
	ao = h
l:
	bR = m.G1
	if bR == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	L = au
	n = aw
	o = av
	goto f
n:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = o
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	m.StepsLeft = b
	return 0
g:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	N = aD
	goto h
i:
	aF = m.G0
	O = 16
	p = aF - O
	m.G0 = p
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = P
	aG = *(*int32)(unsafe.Add(a, uint32(P+8)))
	m.StepsLeft = b - 1
	aH = Fn8587(m, aG)
	a = m.M
	b = m.StepsLeft
	m.G0 = p + O
	h = base.B2i32(aH != 0)
	goto j
k:
	aJ = m.G1
	if aJ == 2 {
		goto o
	}
	q = h
	r = o
	R = c
	S = c
	s = n
	T = c
p:
	aU = m.G1
	if aU == 2 {
		goto q
	}
	t = c
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	Y = c
	w = R
	e = S
	x = c
	y = T
	Z = c
t:
	a4 = m.G1
	if a4 == 0 {
		goto u
	}
	C = e
v:
	a6 = m.G1
	ac = 0
	if base.B2i32(a6 == ac)|base.B2i32(t == ac) != 0 {
		goto w
	}
x:
	bC = m.G1
	if bC == 0 {
		goto y
	}
	k = C
z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(t == 1) != 0 {
		goto A
	}
	ak = k
B:
	bG = m.G1
	if bG == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bQ = m.G1
	if bQ == 1 {
		goto n
	}
	ao = an
	goto l
o:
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
	q = aQ
	r = aP
	R = aT
	S = aR
	s = aO
	T = aS
	goto p
c:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = am
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 24
	an = 0
	goto b
q:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	t = a0
	goto r
s:
	a2 = m.G0
	U = 16
	u = a2 - U
	m.G0 = u
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	a3 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	V = *(*int32)(unsafe.Add(a, uint32(a3+U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = W & 2147418113
	Y = base.B2i32(X == 858980353)
	w = v
	e = V
	x = X
	y = u
	Z = W
	goto t
u:
	if Y != 0 {
		g = e
		goto a
	}
	if x == 1145307137 {
		g = e
		goto a
	}
	if Z&2 == 0 {
		goto D
	}
	i = e
	A = x
E:
	if A == 858980353 {
		g = i
		goto a
	}
	if A == 1145307137 {
		g = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i-4)))
	if B != 0 {
		k = B
		goto z
	}
	g = B
a:
	C = g
	goto v
D:
	aa = e
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	z = a5 & -4
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if ab&2 == 0 {
		aa = z
		goto F
	}
	i = z
	A = ab & 2147418113
	goto E
w:
	ad = 2
	ae = 0
	a7 = m.G1
	if a7 == ad {
		goto G
	}
	j = 16845497
	E = ad
	F = ae
H:
	bf = m.G1
	if bf == 2 {
		goto I
	}
	G = ae
J:
	bm = m.G1
	af = 0
	if base.B2i32(bm == af)|base.B2i32(G == af) != 0 {
		goto K
	}
	H = j
L:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(G == 1) != 0 {
		goto M
	}
N:
	br = m.G1
	if br == 0 {
		goto O
	}
P:
	bB = m.G1
	if bB == 1 {
		al = C
		am = 0
		goto c
	}
	goto x
G:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	bd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	be = *(*int32)(unsafe.Add(a, uint32(D)+8))
	j = bc
	E = bd
	F = be
	goto H
d:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ai
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = F
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	goto P
I:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	G = bl
	goto J
K:
	m.StepsLeft = b - 1
	bn = Fn8854(m, j, E, F)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		ah = j
		ai = 0
		goto d
	}
	H = bn
	goto L
M:
	m.StepsLeft = b - 1
	Fn4122(m, H)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bq = m.G1
	if bq == ag {
		ah = H
		ai = ag
		goto d
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	J = 0
	m.StepsLeft = b - 1
	bE = Fn8776(m, w, k, s, r, q, J, J, J)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bF = m.G1
	if bF == aj {
		al = k
		am = aj
		goto c
	}
	ak = bE
	goto B
C:
	m.G0 = y + 16
	an = ak
	goto b
m:
	m.StepsLeft = b
	return ao
}
func Fn3975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, av, aw, ax, ay, az, f, aA, aB, aC, aD, aE, aF, aG, c, r int32
	var s, t, u, Z, v, aH, aI, aJ, aK, aL, aM, aN, g, aO, j, aP int32
	var aQ, aa, ab, L, B, d, aR, C, N, O, aS, ac, aT, aU, ad, aV int32
	var ae, aW, P, af, aX, Q, w, R, k, aY, aZ, a0, ag, a1, ah, x int32
	var a2, e, a3, ai, a4, aj, a5, ak, al, D, S, a6, a7, a8, T, E int32
	var a9, U, ba, bb, bc, bd, be, V, bf, bg, bh, y, am, an, bi, bj int32
	var bk, bl, bm, bn, bo, ao, bp, ap, bq, F, G, br, aq, W, bs, bt int32
	var h, bu, X, ar, bv, as, at, bw, bx, by, bz, bA, bB, Y, bC, bD int32
	var bE, au, bF, H, bG, bH, bI, z, I, J, K, bJ, bK, bL, l, n int32
	var o, p, q, bM, bN, bO, bP, bQ, bR, i, bS, bT, bU int32
	A = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	c = l0
	r = l1
	s = l2
	t = l3
	u = A
	Z = A
	v = A
e:
	aH = m.G1
	if aH == 2 {
		goto f
	}
	g = A
g:
	aO = m.G1
	if aO != 0 {
		goto h
	}
	j = base.B2i32(c == 0)
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	L = u
	B = j
	d = v
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	O = L
m:
	aS = m.G1
	ac = 0
	if base.B2i32(aS == ac)|base.B2i32(g == ac) != 0 {
		goto n
	}
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	ad = O
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	w = c
	R = ad
	k = B
s:
	aY = m.G1
	if aY|k == 0 {
		x = w >> 1
		goto t
	}
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	ah = w
v:
	x = ah
t:
	a2 = m.G1
	if a2 != 0 {
		goto w
	}
	e = x - 1
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	D = x
	S = k
z:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
B:
	a8 = m.G1
	if a8 == 0 {
		goto C
	}
	T = D
	E = S
D:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	H = T
F:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	bI = m.G1
	if bI == 0 {
		goto I
	}
	z = H
	I = e
	J = E
	K = d
b:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
K:
	bL = m.G1
	if bL == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 28
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aA
	r = aG
	s = aB
	t = aC
	u = aD
	Z = aE
	v = aF
	goto e
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = q
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = p
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 28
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
	g = aN
	goto g
h:
	j = Z
	goto i
j:
	if j != 0 {
		z = c
		I = u
		J = j
		K = v
		goto b
	}
	if c&3 != 0 {
		z = c
		I = u
		J = j
		K = v
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&31 != 12 {
		z = c
		I = u
		J = j
		K = v
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = aa & -2
	L = ab
	B = ab
	d = aa
	goto k
l:
	C = L
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 17966328 {
		ad = C
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if N != 0 {
		C = N
		goto M
	}
	O = N
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, B, 17966328)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		l = c
		n = O
		o = B
		p = d
		q = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ae = c + 20
	if d&1 == 0 {
		goto N
	}
	P = ae
O:
	m.StepsLeft = b - 1
	af = Fn3087(m, s, t)
	a = m.M
	b = m.StepsLeft
	if af == 2 {
		goto P
	}
	Q = af
Q:
	w = Q
	R = P
	k = base.B2i32(Q&1 == 0)
	goto s
N:
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	P = aW
	goto O
P:
	aX = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aX
	goto Q
u:
	m.StepsLeft = b - 1
	a0 = Fn5901(m, w)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a1 = m.G1
	if a1 == ag {
		l = w
		n = R
		o = k
		p = d
		q = ag
		goto a
	}
	ah = a0
	goto v
w:
	e = R
	goto x
y:
	if e == 0 {
		goto R
	}
	a5 = base.B2i32(x+1073741823 < 0)
	if x+1073741823 < 0 {
		T = a5
		E = k
		goto D
	}
	ak = k
S:
	al = 1
	D = e<<(uint(al)%32) | al
	S = ak
	goto z
R:
	ai = r + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = a4 | 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	ak = aj
	goto S
A:
	m.StepsLeft = b - 1
	Fn3075(m, s, t, D)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		l = D
		n = e
		o = S
		p = d
		q = 2
		goto a
	}
	goto B
C:
	m.StepsLeft = b
	return r
E:
	U = 0
	ba = m.G1
	if ba == 2 {
		goto T
	}
	y = e
	am = U
	an = U
U:
	bi = m.G1
	if bi == 2 {
		goto V
	}
	ao = U
W:
	bp = m.G1
	if bp == 0 {
		goto X
	}
	F = am
	G = an
Y:
	br = m.G1
	aq = 0
	if base.B2i32(br == aq)|base.B2i32(ao == aq) != 0 {
		goto Z
	}
	h = F
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bF = m.G1
	if bF == 1 {
		l = T
		n = e
		o = E
		p = d
		q = 3
		goto a
	}
	H = au
	goto F
T:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	bg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(V)+8))
	y = bf
	am = bg
	an = bh
	goto U
ac:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = G
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
	au = 0
	goto c
V:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ao = bo
	goto W
X:
	ap = y >> 31
	bq = *(*int32)(unsafe.Add(a, _consts[33]))
	F = bq
	G = ap ^ y - ap
	goto Y
Z:
	W = 1
	m.StepsLeft = b - 1
	bs = Fn3252(m, F, W, W)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == W {
		goto ac
	}
	h = bs
	goto aa
ab:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X&16384 != 0 {
		goto ad
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = G
	as = X
	at = 1
ae:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = at
	if y < 0 {
		goto af
	}
ag:
	au = h
	goto c
ad:
	ar = X&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	as = ar
	at = G
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(h))) = as & -8193
	goto ag
G:
	m.StepsLeft = b - 1
	Fn3075(m, s, t, H)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		l = H
		n = e
		o = E
		p = d
		q = 4
		goto a
	}
	goto H
I:
	m.StepsLeft = b
	return r
J:
	m.StepsLeft = b - 1
	Fn4020(m, z, 16778307)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		l = z
		n = I
		o = J
		p = K
		q = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4211(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bw, bx, by, bz, bA, u, bB, bC, bD, bE, c, q, aE, r, bF int32
	var bG, bH, bI, bJ, bK, bL, f, bM, p, bN, bO, aF, aG, W, d, v int32
	var bP, w, X, Y, bQ, aH, bR, bS, aI, bT, bU, aJ, bV, Z, aK, bW int32
	var x, g, aL, aM, bX, aN, aO, bY, bZ, b0, b1, b2, aa, b3, b4, b5 int32
	var y, ab, aP, b6, b7, b8, b9, ca, cb, cc, aQ, cd, ce, ac, cf, aR int32
	var aS, cg, ch, aT, ci, cj, ck, cl, cm, cn, co, ad, cp, cq, cr, aU int32
	var aV, cs, e, ct, cu, z, cv, A, cw, cx, cy, cz, cA, B, cB, cC int32
	var cD, cE, ae, aW, aX, aY, cF, cG, cH, cI, cJ, cK, cL, af, cM, cN int32
	var ag, cO, C, D, ah, E, cP, aZ, cQ, cR, F, cS, cT, a0, a1, cU int32
	var cV, a2, cW, a3, a4, cX, a5, a6, cY, cZ, c0, c1, c2, c3, G, c4 int32
	var c5, c6, a7, c7, H, c8, ai, c9, da, db, dc, dd, aj, de, df, dg int32
	var ak, h, a8, dh, di, dj, dk, dl, dm, dn, al, do, dp, am, a9, I int32
	var dq, dr, ds, ba, dt, du, an, dv, J, dw, dx, bb, dy, bc, dz, bd int32
	var be, dA, dB, dC, dD, dE, dF, ao, dG, dH, dI, bf, dJ, ap, dK, bg int32
	var dL, dM, bh, dN, dO, K, dP, aq, dQ, dR, dS, dT, dU, ar, dV, dW int32
	var dX, as, i, bi, dY, dZ, d0, d1, d2, d3, d4, at, d5, d6, au, bj int32
	var L, d7, d8, d9, bk, ea, eb, av, ec, N, ed, ee, bl, ef, bm, eg int32
	var bn, bo, eh, ei, ej, ek, el, em, aw, en, eo, ep, bp, eq, ax, er int32
	var bq, es, et, br, eu, O, ay, ev, az, ew, ex, ey, ez, eA, P, eB int32
	var eC, eD, eE, Q, aA, aB, aC, eF, eG, eH, eI, eJ, eK, eL, eM, bs int32
	var bt, eN, eO, bu, eP, eQ, eR, eS, eT, eU, eV, R, eW, eX, eY, bv int32
	var eZ, aD, e0, s, S, T, U, e1, e2, e3, j, k, l, n, o, e4 int32
	var e5, e6, e7, e8, e9, V, fa, fb, fc int32
	t = 0
	bw = m.G1
	if bw == 2 {
		goto m
	}
	c = l0
	q = t
	aE = t
	r = t
n:
	bF = m.G1
	if bF == 2 {
		goto o
	}
	f = t
p:
	bM = m.G1
	if bM != 0 {
		goto q
	}
	p = base.B2i32(c == 0)
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	W = q
	d = p
	v = r
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	Y = W
v:
	bQ = m.G1
	aH = 0
	if base.B2i32(bQ == aH)|base.B2i32(f == aH) != 0 {
		goto w
	}
x:
	bS = m.G1
	if bS == 0 {
		goto y
	}
	aI = Y
z:
	bT = m.G1
	bU = m.G1
	if bU != 0 {
		goto A
	}
	aJ = c + 20
	if v&1 == 0 {
		goto B
	}
	Z = aJ
C:
	aK = Z + 4
	bW = *(*int32)(unsafe.Add(a, uint32(aK)))
	x = Z
	g = aK
	aL = base.B2i32(bW == 2)
D:
	if aL != 0 {
		goto E
	}
	aM = 1
F:
	if aM != 0 {
		goto G
	}
	O = c
	ay = x
H:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 7) != 0 {
		goto I
	}
	aD = O
J:
	e0 = m.G1
	if e0 == 0 {
		goto K
	}
	s = aD
	S = ay
	T = d
	U = g
b:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(f == 8) != 0 {
		goto L
	}
M:
	e3 = m.G1
	if e3 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 16
	bA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bB
	q = bE
	aE = bC
	r = bD
	goto n
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = o
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = n
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	m.StepsLeft = b
	return 0
o:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	f = bL
	goto p
q:
	p = aE
	goto r
s:
	if p != 0 {
		s = c
		S = q
		T = p
		U = r
		goto b
	}
	if c&3 != 0 {
		s = c
		S = q
		T = p
		U = r
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO&31 != 12 {
		s = c
		S = q
		T = p
		U = r
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aG = aF & -2
	W = aG
	d = aG
	v = aF
	goto t
u:
	w = W
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 17967856 {
		aI = w
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if X != 0 {
		w = X
		goto O
	}
	Y = X
	goto v
w:
	m.StepsLeft = b - 1
	Fn4019(m, d, 17967856)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = c
		k = Y
		l = d
		n = v
		o = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	x = aI
	g = v
	aL = d
	goto D
B:
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Z = bV
	goto C
E:
	aM = bT
	goto F
G:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
	e = x
Q:
	ct = m.G1
	if ct == 0 {
		goto R
	}
	z = c
S:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 2) != 0 {
		goto T
	}
	H = z
U:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	ap = H
W:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	bh = ap
Y:
	dN = m.G1
	if dN == 0 {
		goto Z
	}
	K = bh
aa:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	ax = K
ac:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
	br = ax
ae:
	eu = m.G1
	if eu == 0 {
		goto af
	}
	O = br
	ay = e
	goto H
P:
	aN = 2
	aO = 0
	bY = m.G1
	if bY == aN {
		goto ag
	}
	y = 16942866
	ab = aN
	aP = aO
ah:
	b6 = m.G1
	if b6 == 2 {
		goto ai
	}
	aQ = aO
aj:
	cd = m.G1
	if cd == 0 {
		goto ak
	}
	ac = aP
al:
	cf = m.G1
	aR = 0
	if base.B2i32(cf == aR)|base.B2i32(aQ == aR) != 0 {
		goto am
	}
	aT = y
an:
	ci = m.G1
	if ci == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = 1
	cs = m.G1
	if cs == aV {
		j = c
		k = x
		l = d
		n = g
		o = aV
		goto a
	}
	e = aU
	goto Q
ag:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 12
	b2 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	y = b3
	ab = b4
	aP = b5
	goto ah
ap:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aS
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = y
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ac
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	aU = 0
	goto c
ai:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aQ = cc
	goto aj
ak:
	ce = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = ce
	goto al
am:
	aS = 0
	m.StepsLeft = b - 1
	cg = Fn7552(m, ac, y, ab, aS)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ap
	}
	aT = cg
	goto an
ao:
	aU = aT
	goto c
R:
	cu = *(*int32)(unsafe.Add(a, uint32(c+4)))
	z = cu
	goto S
T:
	A = 0
	cw = m.G1
	if cw == 2 {
		goto aq
	}
	ae = z
	aW = A
	aX = A
	aY = A
ar:
	cF = m.G1
	if cF == 2 {
		goto as
	}
	af = A
at:
	cM = m.G1
	if cM == 0 {
		goto au
	}
	C = ae
	D = aW
	ah = aX
	E = aY
av:
	cP = m.G1
	aZ = 0
	if base.B2i32(cP == aZ)|base.B2i32(af == aZ) != 0 {
		goto aw
	}
	F = C
ax:
	cS = m.G1
	cT = m.G1
	if cT != 0 {
		goto ay
	}
	a0 = base.B2i32(F == 2)
az:
	if a0 != 0 {
		goto aA
	}
	a1 = 1
aB:
	if a1 != 0 {
		goto aC
	}
	a4 = D
aD:
	cX = m.G1
	if cX == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c7 = m.G1
	if c7 == 1 {
		j = z
		k = e
		l = d
		n = g
		o = 2
		goto a
	}
	H = a7
	goto U
aq:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	cC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ae = cB
	aW = cE
	aX = cC
	aY = cD
	goto ar
e:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a6
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	a7 = 0
	goto d
as:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	af = cL
	goto at
au:
	cN = m.G0
	ag = cN - 16
	m.G0 = ag
	m.StepsLeft = b - 1
	cO = Fn6056(m, ae)
	a = m.M
	b = m.StepsLeft
	C = cO
	D = 2
	ah = ag
	E = ag + 15
	goto av
aw:
	m.StepsLeft = b - 1
	cQ = Fn8430(m, C, E, 4644)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		a5 = C
		a6 = 0
		goto e
	}
	F = cQ
	goto ax
ay:
	a0 = E
	goto az
aA:
	a1 = cS
	goto aB
aC:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(af == 1) != 0 {
		goto aF
	}
	a3 = D
aG:
	a4 = a3
	goto aD
aF:
	m.StepsLeft = b - 1
	cV = Fn7560(m, F)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cW = m.G1
	if cW == a2 {
		a5 = F
		a6 = a2
		goto e
	}
	a3 = cV
	goto aG
aE:
	m.G0 = ah + 16
	a7 = a4
	goto d
V:
	ai = 0
	c9 = m.G1
	if c9 == 2 {
		goto aH
	}
	ak = e
	h = H
	a8 = ai
aI:
	dh = m.G1
	if dh == 2 {
		goto aJ
	}
	al = ai
aK:
	do = m.G1
	if do == 0 {
		goto aL
	}
	a9 = ai
	I = a8
aM:
	dq = m.G1
	if dq == 0 {
		goto aN
	}
aO:
	ds = m.G1
	ba = 0
	if base.B2i32(ds == ba)|base.B2i32(al == ba) != 0 {
		goto aP
	}
	an = h
aQ:
	dv = m.G1
	if dv == 0 {
		goto aR
	}
aS:
	J = an
aT:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(al == 1) != 0 {
		goto aU
	}
	bc = J
aV:
	dz = m.G1
	if dz == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dJ = m.G1
	if dJ == 1 {
		j = H
		k = e
		l = d
		n = g
		o = 3
		goto a
	}
	ap = bf
	goto W
aH:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aj)))
	df = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = de
	h = df
	a8 = dg
	goto aI
g:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = be
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ak
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = I
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	bf = 0
	goto f
aJ:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	al = dn
	goto aK
aL:
	dp = m.G0
	am = dp - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = h
	a9 = base.B2i32(h == 0)
	I = am
	goto aM
aN:
	if a9 != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(h)))
	if dr&31 == 5 {
		J = h
		goto aT
	}
h:
	goto aO
aP:
	m.StepsLeft = b - 1
	dt = Fn6094(m, h, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		bd = h
		be = 0
		goto g
	}
	an = dt
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = an
	goto aS
aU:
	m.StepsLeft = b - 1
	dx = Fn7633(m, ak, J)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dy = m.G1
	if dy == bb {
		bd = J
		be = bb
		goto g
	}
	bc = dx
	goto aV
aW:
	m.G0 = I + 16
	bf = bc
	goto f
X:
	bg = 1
	m.StepsLeft = b - 1
	dL = Fn7565(m, e, 16945813, bg)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == bg {
		j = ap
		k = e
		l = d
		n = g
		o = 4
		goto a
	}
	bh = dL
	goto Y
Z:
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	K = dO
	goto aa
ab:
	aq = 0
	dQ = m.G1
	if dQ == 2 {
		goto aX
	}
	as = e
	i = K
	bi = aq
aY:
	dY = m.G1
	if dY == 2 {
		goto aZ
	}
	at = aq
a0:
	d5 = m.G1
	if d5 == 0 {
		goto a1
	}
	bj = aq
	L = bi
a2:
	d7 = m.G1
	if d7 == 0 {
		goto a3
	}
a4:
	d9 = m.G1
	bk = 0
	if base.B2i32(d9 == bk)|base.B2i32(at == bk) != 0 {
		goto a5
	}
	av = i
a6:
	ec = m.G1
	if ec == 0 {
		goto a7
	}
a8:
	N = av
a9:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(at == 1) != 0 {
		goto ba
	}
	bm = N
bb:
	eg = m.G1
	if eg == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eq = m.G1
	if eq == 1 {
		j = K
		k = e
		l = d
		n = g
		o = 5
		goto a
	}
	ax = bp
	goto ac
aX:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 12
	dU = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(ar)))
	dW = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	as = dV
	i = dW
	bi = dX
	goto aY
j:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bo
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = L
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 12
	bp = 0
	goto i
aZ:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	at = d4
	goto a0
a1:
	d6 = m.G0
	au = d6 - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = i
	bj = base.B2i32(i == 0)
	L = au
	goto a2
a3:
	if bj != 0 {
		goto k
	}
	if i&3 != 0 {
		goto k
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if d8&31 == 5 {
		N = i
		goto a9
	}
k:
	goto a4
a5:
	m.StepsLeft = b - 1
	ea = Fn6094(m, i, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		bn = i
		bo = 0
		goto j
	}
	av = ea
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = av
	goto a8
ba:
	m.StepsLeft = b - 1
	ee = Fn7633(m, as, N)
	a = m.M
	b = m.StepsLeft
	bl = 1
	ef = m.G1
	if ef == bl {
		bn = N
		bo = bl
		goto j
	}
	bm = ee
	goto bb
bc:
	m.G0 = L + 16
	bp = bm
	goto i
ad:
	bq = 1
	m.StepsLeft = b - 1
	es = Fn7565(m, e, 16942009, bq)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == bq {
		j = ax
		k = e
		l = d
		n = g
		o = 6
		goto a
	}
	br = es
	goto ae
af:
	m.StepsLeft = b
	return e
I:
	az = 0
	ew = m.G1
	if ew == 2 {
		goto bd
	}
	Q = O
	aA = 3473
	aB = az
	aC = az
be:
	eF = m.G1
	eG = m.G1
	if eG == 2 {
		goto bf
	}
	bs = az
bg:
	if base.B2i32(eF == 0)|base.B2i32(bs == 0) != 0 {
		goto bh
	}
	bu = Q
bi:
	eP = m.G1
	if eP == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eZ = m.G1
	if eZ == 1 {
		j = O
		k = ay
		l = d
		n = g
		o = 7
		goto a
	}
	aD = bv
	goto J
bd:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 16
	eA = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(P)))
	eC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = eB
	aA = eC
	aB = eD
	aC = eE
	goto be
bk:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aC
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	bv = 0
	goto l
bf:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bs = eM
	goto bg
bh:
	bt = 1
	m.StepsLeft = b - 1
	eN = Fn8649(m, Q, aA, aB, aC, bt)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == bt {
		goto bk
	}
	bu = eN
	goto bi
bj:
	bv = bu
	goto l
K:
	m.StepsLeft = b
	return aD
L:
	m.StepsLeft = b - 1
	Fn4020(m, s, 16825788)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		j = s
		k = S
		l = T
		n = U
		o = 8
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, bR, bS, bT, bU, bV, t, bW, bX, bY, bZ, b0, g, c, d, aP int32
	var aQ, b1, b2, b3, b4, b5, b6, b7, e, b8, b9, ad, H, p, ca, aR int32
	var aS, aT, ae, af, cb, aU, ag, cc, cd, ce, cf, cg, ah, ch, ci, cj int32
	var f, aV, aW, ck, cl, cm, cn, co, cp, cq, u, cr, cs, aX, I, q int32
	var ct, cu, cv, v, cw, aY, cx, aZ, cy, cz, ai, cA, w, cB, a0, cC int32
	var a1, cD, aj, cE, J, cF, cG, cH, a2, cI, cJ, a3, K, a4, cK, cL int32
	var cM, a5, cN, L, N, O, cO, cP, cQ, cR, cS, cT, ak, cU, cV, cW int32
	var a6, cX, P, cY, al, n, am, cZ, an, c0, c1, c2, c3, c4, ao, c5 int32
	var c6, c7, Q, a7, a8, c8, c9, da, db, dc, dd, de, a9, df, dg, ap int32
	var aq, ar, dh, ba, di, dj, bb, dk, dl, dm, dn, do, dp, dq, as, dr int32
	var ds, dt, bc, bd, du, R, dv, dw, S, dx, be, dy, dz, dA, dB, dC int32
	var bf, dD, dE, T, bg, dF, dG, dH, dI, dJ, dK, dL, bh, dM, dN, bi int32
	var x, dO, dP, at, bj, dQ, au, bk, av, dR, bl, dS, dT, aw, dU, dV int32
	var dW, dX, dY, dZ, d0, bm, d1, d2, d3, bn, d4, U, d5, d6, d7, bo int32
	var ax, ay, d8, r, d9, ea, eb, ec, ed, y, ee, ef, eg, eh, ei, bp int32
	var bq, br, az, V, ej, ek, el, em, en, eo, ep, W, eq, er, bs, es int32
	var et, z, X, Y, eu, bt, ev, bu, ew, ex, aA, ey, Z, ez, bv, aa int32
	var eA, eB, bw, eC, A, eD, bx, by, aB, aC, eE, eF, eG, bz, eH, bA int32
	var eI, aD, aE, aF, aG, eJ, eK, eL, eM, eN, eO, B, eP, eQ, eR, bB int32
	var eS, C, eT, eU, s, eV, eW, eX, o, eY, D, eZ, bC, aH, e0, aI int32
	var e1, e2, e3, e4, e5, bD, e6, e7, E, bE, e8, e9, fa, fb, fc, fd int32
	var fe, aJ, ff, fg, bF, F, bG, fh, fi, bH, fj, fk, fl, fm, aK, fn int32
	var bI, fo, fp, bJ, bK, fq, fr, fs, ft, fu, fv, bL, fw, fx, fy, fz int32
	var fA, aL, fB, bM, aM, aN, aO, fC, fD, ab, fE, fF, fG, bN, bO, bP int32
	var bQ, fH, fI, fJ, h, i, j, k, l, fK, fL, fM, fN, fO, fP, G int32
	var fQ, fR, fS int32
	ac = 0
	bR = m.G1
	if bR == 2 {
		goto l
	}
	g = l0
	c = l1
	d = l2
	aP = ac
	aQ = ac
m:
	b1 = m.G1
	if b1 == 2 {
		goto n
	}
	e = ac
o:
	b8 = m.G1
	if b8 == 0 {
		goto p
	}
	H = aP
	p = aQ
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	af = H
s:
	cb = m.G1
	aU = 0
	if base.B2i32(cb == aU)|base.B2i32(e == aU) != 0 {
		goto t
	}
	P = g
u:
	cY = m.G1
	if cY == 0 {
		goto v
	}
	n = P
	am = af
w:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	R = am
y:
	dv = m.G1
	if dv == 0 {
		goto z
	}
	S = R
A:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	U = S
C:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	bo = n
E:
	ax = bo
	ay = U
F:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	C = ax
H:
	eT = m.G1
	if eT == 0 {
		goto I
	}
	s = ay
J:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
	o = d
L:
	eY = m.G1
	if eY != 0 {
		goto M
	}
	D = base.B2i32(o == 0)
N:
	eZ = m.G1
	if eZ == 0 {
		goto O
	}
	aH = C
P:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	fA = m.G1
	if fA == 0 {
		goto S
	}
	aL = aH
T:
	fB = m.G1
	if fB == 0 {
		goto U
	}
	bM = aL
	aM = D
	aN = o
	aO = s
V:
	fC = m.G1
	if fC == 0 {
		goto W
	}
	ab = bM
X:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
Z:
	fG = m.G1
	if fG == 0 {
		goto aa
	}
	bN = ab
	bO = aM
	bP = aN
	bQ = aO
ab:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(e == 8) != 0 {
		goto ac
	}
ad:
	fJ = m.G1
	if fJ == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 20
	bV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = bW
	c = b0
	d = bX
	aP = bY
	aQ = bZ
	goto m
a:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = l
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = p
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 20
	m.StepsLeft = b
	return 0
n:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	e = b7
	goto o
p:
	b9 = m.G0
	ad = b9 - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = g
	H = base.B2i32(g == 0)
	p = ad
	goto q
r:
	if H != 0 {
		ae = H
		goto d
	}
	aR = g & 3
	if aR != 0 {
		ae = aR
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = base.B2i32(aS&31 == 5)
	if aS&31 == 5 {
		n = g
		am = aT
		goto w
	}
	ae = aT
d:
	af = ae
	goto s
t:
	ag = 0
	cc = m.G1
	if cc == 2 {
		goto af
	}
	f = g
	aV = ag
	aW = ag
ag:
	ck = m.G1
	if ck == 2 {
		goto ah
	}
	u = ag
ai:
	cr = m.G1
	if cr == 0 {
		goto aj
	}
	I = aV
	q = aW
ak:
	ct = m.G1
	if ct == 0 {
		goto al
	}
	v = I
am:
	cw = m.G1
	if v != 0 {
		goto an
	}
	aY = 1
ao:
	if aY != 0 {
		goto ap
	}
	w = v
aq:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(u == 1) != 0 {
		goto ar
	}
	aj = f
as:
	cE = m.G1
	if cE == 0 {
		goto at
	}
	J = aj
au:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(u == 2) != 0 {
		goto av
	}
	a2 = J
aw:
	cI = m.G1
	if cI == 0 {
		goto ax
	}
	a3 = a2
ay:
	K = a3
	a4 = w
az:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(u == 3) != 0 {
		goto aA
	}
	a5 = K
aB:
	cN = m.G1
	if cN == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cX = m.G1
	if cX == 1 {
		h = g
		i = c
		j = d
		k = af
		l = 0
		goto a
	}
	P = a6
	goto u
af:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(ah)))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	f = ch
	aV = cj
	aW = ci
	goto ag
b:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = O
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = L
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = q
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	a6 = 0
	goto e
ah:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	u = cq
	goto ai
aj:
	cs = m.G0
	aX = cs - 16
	m.G0 = aX
	I = base.B2i32(f == 0)
	q = aX
	goto ak
al:
	if I != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if cu&31 == 5 {
		K = f
		a4 = I
		goto az
	}
f:
	cv = *(*int32)(unsafe.Add(a, _consts[34]))
	v = cv
	goto am
an:
	aY = cw
	goto ao
ap:
	cx = m.G1
	aZ = 0
	if base.B2i32(cx == aZ)|base.B2i32(u == aZ) != 0 {
		goto aD
	}
	ai = v
aE:
	cA = m.G1
	if cA == 0 {
		goto aF
	}
aG:
	w = ai
	goto aq
aD:
	m.StepsLeft = b - 1
	cy = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		L = f
		N = v
		O = 0
		goto b
	}
	ai = cy
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[34])) = ai
	goto aG
ar:
	a0 = 0
	m.StepsLeft = b - 1
	cC = Fn8763(m, f, w, a0, a0, f)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cD = m.G1
	if cD == a1 {
		L = f
		N = w
		O = a1
		goto b
	}
	aj = cC
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aj
	J = q + 12
	goto au
av:
	m.StepsLeft = b - 1
	cG = Fn7606(m, J)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		L = J
		N = w
		O = 2
		goto b
	}
	a2 = cG
	goto aw
ax:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a3 = cJ
	goto ay
aA:
	m.StepsLeft = b - 1
	cL = Fn4283(m, K)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		L = K
		N = a4
		O = 3
		goto b
	}
	a5 = cL
	goto aB
aC:
	m.G0 = q + 16
	a6 = a5
	goto e
v:
	al = p + 12
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(al))) = P
	ax = P
	ay = al
	goto F
x:
	an = 0
	c0 = m.G1
	if c0 == 2 {
		goto aH
	}
	Q = n
	a7 = an
	a8 = an
aI:
	c8 = m.G1
	if c8 == 2 {
		goto aJ
	}
	a9 = an
aK:
	df = m.G1
	if df == 0 {
		goto aL
	}
	aq = a7
	ar = a8
aM:
	dh = m.G1
	ba = 0
	if base.B2i32(dh == ba)|base.B2i32(a9 == ba) != 0 {
		goto aN
	}
	bb = Q
aO:
	dk = m.G1
	if dk == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bd = 1
	du = m.G1
	if du == bd {
		h = n
		i = c
		j = d
		k = am
		l = bd
		goto a
	}
	R = bc
	goto y
aH:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	Q = c5
	a7 = c7
	a8 = c6
	goto aI
aQ:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(as))) = Q
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aq
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 12
	bc = 0
	goto g
aJ:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a9 = de
	goto aK
aL:
	dg = m.G0
	ap = dg - 16
	m.G0 = ap
	aq = ap + 12
	ar = ap
	goto aM
aN:
	m.StepsLeft = b - 1
	di = Fn7614(m, Q, aq)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aQ
	}
	bb = di
	goto aO
aP:
	m.G0 = ar + 16
	bc = bb
	goto g
z:
	if R == 0 {
		bM = n
		aM = c
		aN = d
		aO = R
		goto V
	}
	dw = *(*int32)(unsafe.Add(a, _consts[35]))
	S = dw
	goto A
B:
	be = 0
	dy = m.G1
	if dy == 2 {
		goto aR
	}
	T = S
	bg = be
aS:
	dF = m.G1
	if dF == 2 {
		goto aT
	}
	bh = be
aU:
	dM = m.G1
	if dM == 0 {
		goto aV
	}
	x = bg
aW:
	dO = m.G1
	if dO == 0 {
		goto aX
	}
	av = T
aY:
	dR = m.G1
	bl = 0
	if base.B2i32(dR == bl)|base.B2i32(bh == bl) != 0 {
		goto aZ
	}
a0:
	dT = m.G1
	if dT == 0 {
		goto a1
	}
	aw = av
h:
	dU = m.G1
	if dU == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d4 = m.G1
	if d4 == 1 {
		h = n
		i = c
		j = d
		k = S
		l = 2
		goto a
	}
	U = bn
	goto C
aR:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 8
	dC = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(bf)))
	dE = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	T = dD
	bg = dE
	goto aS
a3:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = av
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = x
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	bn = 0
	goto i
aT:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bh = dL
	goto aU
aV:
	dN = m.G0
	bi = dN - 16
	m.G0 = bi
	x = bi
	goto aW
aX:
	if T == 0 {
		goto a4
	}
	dP = *(*int32)(unsafe.Add(a, uint32(T+68)))
	at = dP & 16777215
	bj = base.B2i32(255 < uint32(at))
	if bj == 0 {
		goto a5
	}
	bk = bj
a6:
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	av = bk
	goto aY
a4:
	aw = 2
	goto h
a5:
	dQ = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	au = Fn3087(m, dQ, at)
	a = m.M
	b = m.StepsLeft
	if au != 2 {
		aw = au
		goto h
	}
	bk = au
	goto a6
aZ:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, x)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto a3
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.G0 = x + 16
	bn = aw
	goto i
D:
	m.StepsLeft = b - 1
	d6 = Fn3602(m, n, U)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		h = n
		i = c
		j = d
		k = U
		l = 3
		goto a
	}
	bo = d6
	goto E
G:
	r = 0
	d9 = m.G1
	if d9 == 2 {
		goto a7
	}
	bp = r
	bq = r
	br = r
	az = r
	V = r
a8:
	ej = m.G1
	if ej == 2 {
		goto a9
	}
	W = r
ba:
	eq = m.G1
	if eq == 0 {
		goto bb
	}
	z = bp
	X = bq
	Y = br
bc:
	eu = m.G1
	if X != 0 {
		goto bd
	}
	bt = 1
be:
	if bt != 0 {
		goto bf
	}
	Z = z
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
	aa = X
bi:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(W == 1) != 0 {
		goto bj
	}
	A = Z
bk:
	eD = m.G1
	if eD == 0 {
		goto bl
	}
	aB = aa
	aC = V
bm:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(W == 2) != 0 {
		goto bn
	}
	bz = az
bo:
	eH = m.G1
	if eH == 0 {
		goto bp
	}
bq:
	bA = A
br:
	eI = m.G1
	if eI == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eS = m.G1
	if eS == 1 {
		h = ax
		i = c
		j = d
		k = ay
		l = 4
		goto a
	}
	C = bB
	goto H
a7:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 20
	ed = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(y)))
	ef = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bp = ee
	bq = ef
	br = eg
	az = ei
	V = eh
	goto a8
c:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = aG
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = az
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 20
	bB = 0
	goto j
a9:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	W = ep
	goto ba
bb:
	er = m.G0
	bs = er - 16
	m.G0 = bs
	es = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	et = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	z = es
	X = base.B2i32(et == 0)
	Y = bs
	goto bc
bd:
	bt = eu
	goto be
bf:
	ev = m.G1
	bu = 0
	if base.B2i32(ev == bu)|base.B2i32(W == bu) != 0 {
		goto bt
	}
	aA = z
bu:
	ey = m.G1
	if ey == 0 {
		bA = aA
		goto br
	}
	Z = aA
	goto bg
bt:
	m.StepsLeft = b - 1
	ew = Fn4463(m, z, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		aD = z
		aE = X
		aF = V
		aG = 0
		goto c
	}
	aA = ew
	goto bu
bh:
	bv = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bv
	aa = bv
	goto bi
bj:
	m.StepsLeft = b - 1
	eB = Fn4462(m, aa, Z, 7, 24)
	a = m.M
	b = m.StepsLeft
	bw = 1
	eC = m.G1
	if eC == bw {
		aD = Z
		aE = aa
		aF = V
		aG = bw
		goto c
	}
	A = eB
	goto bk
bl:
	bx = A + 20
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = A + 12
	*(*int64)(unsafe.Add(a, uint32(by))) = 0
	aB = bx
	aC = by
	goto bm
bn:
	m.StepsLeft = b - 1
	eF = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		aD = A
		aE = aB
		aF = aC
		aG = 2
		goto c
	}
	bz = eF
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = bz
	goto bq
bs:
	m.G0 = Y + 16
	bB = bA
	goto j
I:
	eU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	s = eU
	goto J
K:
	m.StepsLeft = b - 1
	eW = Fn4280(m, C, s, c, d)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		h = C
		i = c
		j = d
		k = s
		l = 5
		goto a
	}
	o = eW
	goto L
M:
	D = c
	goto N
O:
	if D != 0 {
		aL = C
		goto T
	}
	bC = base.B2i32(o == -1)
	if o == -1 {
		bN = bC
		bO = D
		bP = o
		bQ = s
		goto ab
	}
	aH = bC
	goto P
Q:
	aI = 0
	e1 = m.G1
	if e1 == 2 {
		goto bv
	}
	E = o
	bE = aI
bw:
	e8 = m.G1
	if e8 == 2 {
		goto bx
	}
	aJ = aI
by:
	ff = m.G1
	if ff == 0 {
		goto bz
	}
	F = bE
	bG = aI
bA:
	fh = m.G1
	if fh == 0 {
		goto bB
	}
bC:
	fi = m.G1
	bH = 0
	if base.B2i32(fi == bH)|base.B2i32(aJ == bH) != 0 {
		goto bD
	}
bE:
	fk = m.G1
	if fk == 0 {
		goto bF
	}
bG:
	fl = m.G1
	if fl == 0 {
		goto bH
	}
	aK = F
bI:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(aJ == 1) != 0 {
		goto bJ
	}
bK:
	fp = m.G1
	if fp == 0 {
		goto bL
	}
bM:
	fz = m.G1
	if fz == 1 {
		h = aH
		i = D
		j = o
		k = s
		l = 6
		goto a
	}
	goto R
bv:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 8
	e5 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	e7 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	E = e6
	bE = e7
	goto bw
k:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = bK
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = E
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bJ
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 8
	goto bM
bx:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	aJ = fe
	goto by
bz:
	fg = m.G0
	bF = fg - 16
	m.G0 = bF
	F = bF
	bG = base.B2i32(4294967287 < uint32(E-9))
	goto bA
bB:
	if bG != 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn4013(m, 16905361, F)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		bJ = F
		bK = 0
		goto k
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	fm = Fn4127(m)
	a = m.M
	b = m.StepsLeft
	aK = fm
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn4142(m, aK, E)
	a = m.M
	b = m.StepsLeft
	bI = 1
	fo = m.G1
	if fo == bI {
		bJ = aK
		bK = bI
		goto k
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = p + 16
	m.StepsLeft = b
	return aL
W:
	fD = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = fD
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16898442, 0)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		h = ab
		i = aM
		j = aN
		k = aO
		l = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		h = bN
		i = bO
		j = bP
		k = bQ
		l = 8
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bw, bx, by, bz, bA, c, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, n, ab, ac, ad, aK, ae, af, aL, ag, aM, ah, bM, bN, bO int32
	var bP, bQ, bR, bS, o, bT, bU, ai, g, aj, ak, bV, aN, p, bW, bX int32
	var bY, bZ, b0, t, b1, b2, b3, b4, b5, aO, aP, aQ, al, K, b6, b7 int32
	var b8, b9, ca, cb, cc, L, cd, ce, aR, cf, cg, u, N, O, ch, aS int32
	var ci, aT, cj, ck, am, cl, P, cm, aU, Q, cn, co, aV, cp, v, cq int32
	var aW, aX, an, ao, cr, cs, ct, aY, cu, aZ, cv, ap, aq, ar, as, cw int32
	var cx, cy, cz, cA, cB, w, cC, cD, cE, a0, cF, k, cG, a1, q, h int32
	var a2, j, a3, l, cH, R, S, cI, cJ, a4, a5, T, at, cK, au, cL int32
	var cM, cN, cO, cP, av, cQ, cR, cS, e, a6, a7, cT, cU, cV, cW, cX int32
	var cY, cZ, x, c0, c1, a8, U, r, c2, c3, c4, y, c5, a9, c6, ba int32
	var c7, c8, aw, c9, z, da, bb, db, bc, dc, ax, dd, V, de, df, dg int32
	var bd, dh, di, be, W, bf, dj, dk, dl, bg, dm, X, Y, Z, dn, do int32
	var dp, dq, dr, ds, ay, dt, du, dv, bh, bi, dw, az, dx, aA, dy, aa int32
	var aB, dz, dA, dB, i, dC, s, dD, bj, aC, dE, aD, dF, dG, dH, dI int32
	var dJ, bk, dK, dL, A, bl, dM, dN, dO, dP, dQ, dR, dS, aE, dT, dU int32
	var bm, B, bn, dV, dW, bo, dX, dY, dZ, d0, aF, d1, bp, d2, d3, bq int32
	var br, d4, d5, d6, d7, d8, d9, bs, ea, eb, ec, ed, ee, aG, ef, aH int32
	var aI, aJ, eg, bt, bu, bv, eh, ei, ej, C, D, E, F, G, H, I int32
	var J, ek, el, em, en, eo, ep, d, eq, er, es int32
	f = 0
	bw = m.G1
	if bw == 2 {
		goto i
	}
	n = l0
	ab = l1
	ac = l2
	ad = f
	aK = f
	ae = f
	af = f
	aL = f
	ag = f
	aM = f
	ah = f
j:
	bM = m.G1
	if bM == 2 {
		goto k
	}
	o = f
l:
	bT = m.G1
	if bT == 0 {
		goto m
	}
	g = aK
	aj = aL
	ak = aM
n:
	bV = m.G1
	aN = 0
	if base.B2i32(bV == aN)|base.B2i32(o == aN) != 0 {
		goto o
	}
	k = ag
p:
	cG = m.G1
	if cG == 0 {
		goto q
	}
	a1 = ae
	q = ah
r:
	h = n
	a2 = ad
	j = a1
	a3 = af
	l = aj
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto t
	}
	T = a2
	at = a3
u:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	az = T
w:
	dx = m.G1
	if dx == 0 {
		goto x
	}
	aa = az
	aB = at
y:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
	i = aa
A:
	dC = m.G1
	if dC != 0 {
		goto B
	}
	s = base.B2i32(i == 0)
C:
	dD = m.G1
	if dD == 0 {
		goto D
	}
	aC = h
E:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
G:
	ee = m.G1
	if ee == 0 {
		goto H
	}
	aG = aC
I:
	ef = m.G1
	if ef == 0 {
		goto J
	}
	aH = aG
	aI = i
	aJ = s
d:
	eg = m.G1
	if eg == 0 {
		goto K
	}
	bt = aH
	bu = aI
	bv = aJ
L:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
N:
	ej = m.G1
	if ej == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 44
	bA = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = bB
	ab = bL
	ac = bC
	ad = bD
	aK = bE
	ae = bF
	af = bG
	aL = bH
	ag = bJ
	aM = bI
	ah = bK
	goto j
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = J
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = I
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 44
	m.StepsLeft = b
	return 0
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	o = bS
	goto l
m:
	bU = m.G0
	ai = bU - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = n
	g = ai
	aj = 0
	ak = n + 12
	goto n
o:
	p = 0
	bW = m.G1
	if bW == 2 {
		goto P
	}
	aO = p
	aP = p
	aQ = p
	al = p
	K = p
Q:
	b6 = m.G1
	if b6 == 2 {
		goto R
	}
	L = p
S:
	cd = m.G1
	if cd == 0 {
		goto T
	}
	u = aO
	N = aP
	O = aQ
U:
	ch = m.G1
	if N != 0 {
		goto V
	}
	aS = 1
W:
	if aS != 0 {
		goto X
	}
	P = u
Y:
	cm = m.G1
	if cm == 0 {
		goto Z
	}
	Q = N
aa:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(L == 1) != 0 {
		goto ab
	}
	v = P
ac:
	cq = m.G1
	if cq == 0 {
		goto ad
	}
	an = Q
	ao = K
ae:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(L == 2) != 0 {
		goto af
	}
	aY = al
ag:
	cu = m.G1
	if cu == 0 {
		goto ah
	}
ai:
	aZ = v
aj:
	cv = m.G1
	if cv == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cF = m.G1
	if cF == 1 {
		C = n
		D = ad
		E = ae
		F = af
		G = aj
		H = ag
		I = ah
		J = 0
		goto a
	}
	k = a0
	goto p
P:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aO = b1
	aP = b2
	aQ = b3
	al = b5
	K = b4
	goto Q
c:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = as
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = al
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 20
	a0 = 0
	goto e
R:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	goto S
T:
	ce = m.G0
	aR = ce - 16
	m.G0 = aR
	cf = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	cg = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	u = cf
	N = base.B2i32(cg == 0)
	O = aR
	goto U
V:
	aS = ch
	goto W
X:
	ci = m.G1
	aT = 0
	if base.B2i32(ci == aT)|base.B2i32(L == aT) != 0 {
		goto al
	}
	am = u
am:
	cl = m.G1
	if cl == 0 {
		aZ = am
		goto aj
	}
	P = am
	goto Y
al:
	m.StepsLeft = b - 1
	cj = Fn4463(m, u, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		ap = u
		aq = N
		ar = K
		as = 0
		goto c
	}
	am = cj
	goto am
Z:
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aU
	Q = aU
	goto aa
ab:
	m.StepsLeft = b - 1
	co = Fn4462(m, Q, P, 7, 24)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cp = m.G1
	if cp == aV {
		ap = P
		aq = Q
		ar = K
		as = aV
		goto c
	}
	v = co
	goto ac
ad:
	aW = v + 20
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = v + 12
	*(*int64)(unsafe.Add(a, uint32(aX))) = 0
	an = aW
	ao = aX
	goto ae
af:
	m.StepsLeft = b - 1
	cs = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		ap = v
		aq = an
		ar = ao
		as = 2
		goto c
	}
	aY = cs
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = aY
	goto ai
ak:
	m.G0 = O + 16
	a0 = aZ
	goto e
q:
	a1 = 0
	q = n + 20
	goto r
t:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = R & 8192
	if S == 0 {
		goto an
	}
	if uint32(int32(uint32(R)>>15)&127) <= uint32(j) {
		aH = h
		aI = R
		aJ = S
		goto d
	}
	a4 = ak
ao:
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+l)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a5
	T = a5
	at = S
	goto u
an:
	cI = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if cI <= j {
		aH = h
		aI = R
		aJ = S
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = cJ
	goto ao
v:
	au = 0
	cL = m.G1
	if cL == 2 {
		goto ap
	}
	e = T
	a6 = au
	a7 = au
aq:
	cT = m.G1
	if cT == 2 {
		goto ar
	}
	x = au
as:
	c0 = m.G1
	if c0 == 0 {
		goto at
	}
	U = a6
	r = a7
au:
	c2 = m.G1
	if c2 == 0 {
		goto av
	}
	y = U
aw:
	c5 = m.G1
	if y != 0 {
		goto ax
	}
	a9 = 1
ay:
	if a9 != 0 {
		goto az
	}
	z = y
aA:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(x == 1) != 0 {
		goto aB
	}
	ax = e
aC:
	dd = m.G1
	if dd == 0 {
		goto aD
	}
	V = ax
aE:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(x == 2) != 0 {
		goto aF
	}
	bd = V
aG:
	dh = m.G1
	if dh == 0 {
		goto aH
	}
	be = bd
aI:
	W = be
	bf = z
aJ:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(x == 3) != 0 {
		goto aK
	}
	bg = W
aL:
	dm = m.G1
	if dm == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = 1
	dw = m.G1
	if dw == bi {
		C = h
		D = T
		E = j
		F = at
		G = l
		H = k
		I = q
		J = bi
		goto a
	}
	az = bh
	goto w
ap:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 12
	cP = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(av)))
	cR = *(*int32)(unsafe.Add(a, uint32(av)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(av)+4))
	e = cQ
	a6 = cS
	a7 = cR
	goto aq
b:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = Z
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = X
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = r
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	bh = 0
	goto f
ar:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	x = cZ
	goto as
at:
	c1 = m.G0
	a8 = c1 - 16
	m.G0 = a8
	U = base.B2i32(e == 0)
	r = a8
	goto au
av:
	if U != 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c3&31 == 5 {
		W = e
		bf = U
		goto aJ
	}
g:
	c4 = *(*int32)(unsafe.Add(a, _consts[34]))
	y = c4
	goto aw
ax:
	a9 = c5
	goto ay
az:
	c6 = m.G1
	ba = 0
	if base.B2i32(c6 == ba)|base.B2i32(x == ba) != 0 {
		goto aN
	}
	aw = y
aO:
	c9 = m.G1
	if c9 == 0 {
		goto aP
	}
aQ:
	z = aw
	goto aA
aN:
	m.StepsLeft = b - 1
	c7 = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		X = e
		Y = y
		Z = 0
		goto b
	}
	aw = c7
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[34])) = aw
	goto aQ
aB:
	bb = 0
	m.StepsLeft = b - 1
	db = Fn8763(m, e, z, bb, bb, e)
	a = m.M
	b = m.StepsLeft
	bc = 1
	dc = m.G1
	if dc == bc {
		X = e
		Y = z
		Z = bc
		goto b
	}
	ax = db
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ax
	V = r + 12
	goto aE
aF:
	m.StepsLeft = b - 1
	df = Fn7606(m, V)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		X = V
		Y = z
		Z = 2
		goto b
	}
	bd = df
	goto aG
aH:
	di = *(*int32)(unsafe.Add(a, uint32(r)+12))
	be = di
	goto aI
aK:
	m.StepsLeft = b - 1
	dk = Fn4283(m, W)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		X = W
		Y = bf
		Z = 3
		goto b
	}
	bg = dk
	goto aL
aM:
	m.G0 = r + 16
	bh = bg
	goto f
x:
	aA = g + 8
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	dy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = dy
	aB = aA
	goto y
z:
	m.StepsLeft = b - 1
	dA = Fn4280(m, k, aa, ab, ac)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		C = h
		D = aa
		E = j
		F = aB
		G = l
		H = k
		I = q
		J = 2
		goto a
	}
	i = dA
	goto A
B:
	s = aB
	goto C
D:
	if s != 0 {
		aG = h
		goto I
	}
	bj = base.B2i32(i == -1)
	if i == -1 {
		bt = bj
		bu = i
		bv = s
		goto L
	}
	aC = bj
	goto E
F:
	aD = 0
	dF = m.G1
	if dF == 2 {
		goto aR
	}
	A = i
	bl = aD
aS:
	dM = m.G1
	if dM == 2 {
		goto aT
	}
	aE = aD
aU:
	dT = m.G1
	if dT == 0 {
		goto aV
	}
	B = bl
	bn = aD
aW:
	dV = m.G1
	if dV == 0 {
		goto aX
	}
aY:
	dW = m.G1
	bo = 0
	if base.B2i32(dW == bo)|base.B2i32(aE == bo) != 0 {
		goto aZ
	}
a0:
	dY = m.G1
	if dY == 0 {
		goto a1
	}
a2:
	dZ = m.G1
	if dZ == 0 {
		goto a3
	}
	aF = B
a4:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(aE == 1) != 0 {
		goto a5
	}
a6:
	d3 = m.G1
	if d3 == 0 {
		goto a7
	}
a8:
	ed = m.G1
	if ed == 1 {
		C = aC
		D = i
		E = j
		F = s
		G = l
		H = k
		I = q
		J = 3
		goto a
	}
	goto G
aR:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bk)))
	dL = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	A = dK
	bl = dL
	goto aS
h:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = br
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = A
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bq
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 8
	goto a8
aT:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aE = dS
	goto aU
aV:
	dU = m.G0
	bm = dU - 16
	m.G0 = bm
	B = bm
	bn = base.B2i32(4294967287 < uint32(A-9))
	goto aW
aX:
	if bn != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4013(m, 16905361, B)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bq = B
		br = 0
		goto h
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	d0 = Fn4127(m)
	a = m.M
	b = m.StepsLeft
	aF = d0
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4142(m, aF, A)
	a = m.M
	b = m.StepsLeft
	bp = 1
	d2 = m.G1
	if d2 == bp {
		bq = aF
		br = bp
		goto h
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	h = aG
	a2 = i
	j = j + 1
	a3 = s
	l = l + 4
	goto s
K:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	m.G0 = g + 16
	m.StepsLeft = b
	return k
M:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		C = bt
		D = bu
		E = j
		F = bv
		G = l
		H = k
		I = q
		J = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4275(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var h, ab, ac, O, P, ad, Q, R, S, aQ, aR, aS, aT, aU, aV, aW int32
	var l, aX, aY, n, ae, o, af, v, g, p, aZ, ag, ah, a0, a1, T int32
	var a2, U, a3, q, r, c, ai, aj, ak, a4, s, a5, w, a6, x, a7 int32
	var y, a8, V, k, al, am, an, ao, W, ap, aq, ar, X, as, at, a9 int32
	var t, au, ba, i, Y, j, bb, bc, av, aw, bd, be, u, bf, bg, ax int32
	var bh, z, bi, bj, bk, A, B, bl, bm, bn, ay, bo, az, bp, aA, Z int32
	var C, D, E, bq, F, br, bs, bt, aa, bu, aB, bv, bw, G, H, I int32
	var J, K, L, N, bx, by, bz, bA, bB, bC, f, bD, bE, bF int32
	d = 0
	aC = m.G1
	if aC == 2 {
		goto g
	}
	h = l0
	ab = d
	ac = d
	O = d
	P = d
	ad = d
	Q = d
	R = d
	S = d
h:
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	l = d
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	v = ab
	g = ac
	p = ad
l:
	aZ = m.G1
	ag = 0
	if base.B2i32(aZ == ag)|base.B2i32(l == ag) != 0 {
		goto m
	}
	T = v
n:
	a2 = m.G1
	if a2 != 0 {
		goto o
	}
	U = base.B2i32(T == 0)
p:
	a3 = m.G1
	if a3 == 0 {
		goto q
	}
	q = R
	r = S
r:
	c = T
	ai = U
	aj = P
	ak = Q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	i = ai
	Y = aj
	j = ak
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	u = Y
w:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	z = i
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	A = c
	B = j
A:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
	ay = A
C:
	bo = m.G1
	if bo == 0 {
		goto D
	}
	aA = ay
E:
	Z = aA
	C = z
	D = u
	E = B
e:
	bq = m.G1
	if bq != 0 {
		goto F
	}
	F = g + 8
G:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
	aa = F
I:
	bu = m.G1
	if aa != 0 {
		goto J
	}
	aB = 1
K:
	if aB == 0 {
		c = aa
		ai = C
		aj = D
		ak = E
		goto s
	}
f:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 36
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = aH
	ab = aP
	ac = aI
	O = aJ
	P = aK
	ad = aL
	Q = aM
	R = aN
	S = aO
	goto h
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = N
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = L
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 36
	m.StepsLeft = b
	return 0
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	l = aW
	goto j
k:
	aY = m.G0
	n = aY - 16
	m.G0 = n
	ae = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = af
	v = n + 8
	g = n
	p = ae
	goto l
m:
	ah = 0
	m.StepsLeft = b - 1
	a0 = Fn8092(m, 2327, v, -1, ah, 4)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		G = v
		H = O
		I = P
		J = Q
		K = R
		L = S
		N = ah
		goto a
	}
	T = a0
	goto n
o:
	U = O
	goto p
q:
	if U != 0 {
		goto f
	}
	q = h + 20
	r = h + 16
	goto r
t:
	s = c + 9
	if s&3 == 0 {
		k = s
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a5 == 0 {
		goto M
	}
	w = c + 10
	if w&3 == 0 {
		k = w
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a6 == 0 {
		t = w
		goto c
	}
	x = c + 11
	if x&3 == 0 {
		k = x
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a7 == 0 {
		t = x
		goto c
	}
	y = c + 12
	if y&3 == 0 {
		k = y
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a8 == 0 {
		t = y
		goto c
	}
	V = c + 13
	if V&3 != 0 {
		t = V
		goto c
	}
	k = V
b:
	al = k - 5
	am = k - 4
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 4
	ao = al + an
	W = am + an
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	aq = -2139062144
	if (16843008-ap|ap)&aq == aq {
		al = ao
		am = W
		goto N
	}
	ar = ao
	X = W
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1
	at = ar + as
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if a9 != 0 {
		ar = at
		X = X + as
		goto O
	}
	t = at
c:
	au = t - s
P:
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	i = s
	Y = base.B2i32(ba == 0)
	j = au
	goto u
M:
	au = 0
	goto P
v:
	if Y != 0 {
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bc != 46 {
		goto d
	}
	av = j - 1
	switch av {
	case 0:
		Z = c
		C = i
		D = av
		E = j
		goto e
	case 1:
		goto Q
	default:
	}
d:
	be = *(*int32)(unsafe.Add(a, uint32(p+12)))
	u = be
	goto w
Q:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	bd = base.B2i32(aw == 46)
	if aw == 46 {
		Z = c
		C = i
		D = bd
		E = j
		goto e
	}
	goto d
x:
	m.StepsLeft = b - 1
	bg = Fn7567(m, i, j, u)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bh = m.G1
	if bh == ax {
		G = c
		H = i
		I = u
		J = j
		K = q
		L = r
		N = ax
		goto a
	}
	z = bg
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	bj = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	A = bk
	B = bj
	goto A
B:
	m.StepsLeft = b - 1
	bm = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, A, z, g)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		G = A
		H = z
		I = u
		J = B
		K = q
		L = r
		N = 2
		goto a
	}
	ay = bm
	goto C
D:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	bp = base.B2i32(az == 0)
	if az == 0 {
		goto f
	}
	aA = bp
	goto E
F:
	F = Z
	goto G
H:
	m.StepsLeft = b - 1
	bs = Fn8092(m, 2327, F, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		G = F
		H = C
		I = D
		J = E
		K = q
		L = r
		N = 3
		goto a
	}
	aa = bs
	goto I
J:
	aB = bu
	goto K
L:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(h+24))) = bw
	m.G0 = g + 16
	m.StepsLeft = b
	return 2
}
func Fn4380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a6, a7, a8, a9, ba, f, bb, bc, bd, be, bf, bg, bh, o, g int32
	var c, aj, ak, al, am, bi, bj, bk, bl, bm, bn, bo, h, bp, bq, an int32
	var ao, L, i, x, j, br, ap, aq, N, bs, ar, bt, bu, bv, bw, bx int32
	var by, bz, z, bA, bB, bC, bD, bE, bF, bG, bH, as, at, bI, bJ, au int32
	var bK, bL, bM, bN, bO, bP, av, bQ, bR, bS, bT, bU, aw, bV, ax, d int32
	var bW, A, bX, ay, O, P, bY, bZ, b0, b1, b2, b3, b4, b5, B, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, az, aA, ce, cf, aB, cg, ch, ci, cj int32
	var ck, cl, aC, cm, cn, co, cp, cq, aD, aE, cr, aF, y, k, cs, aG int32
	var ct, cu, cv, cw, cx, cy, cz, e, cA, cB, cC, cD, cE, cF, cG, Q int32
	var cH, R, cI, cJ, aH, aI, aJ, S, cK, aK, cL, cM, cN, aL, cO, cP int32
	var aM, cQ, cR, cS, cT, cU, aN, cV, cW, cX, cY, cZ, aO, c0, T, c1 int32
	var aP, c2, U, l, c3, aQ, c4, c5, c6, c7, c8, c9, da, C, db, dc int32
	var dd, de, df, dg, dh, D, di, aR, dj, aS, dk, dl, E, dm, aT, aU int32
	var dn, do, V, dp, aV, dq, dr, ds, W, dt, du, dv, X, Y, dw, dx int32
	var dy, dz, dA, aW, dB, dC, dD, dE, dF, dG, dH, aX, aY, F, Z, G int32
	var dI, aZ, dJ, dK, a0, H, I, dL, a1, dM, dN, aa, dO, dP, dQ, ab int32
	var J, dR, dS, dT, dU, dV, dW, ac, dX, dY, dZ, K, ad, ae, d0, d1 int32
	var d2, d3, d4, d5, d6, af, d7, a2, d8, d9, ag, ea, a3, eb, ec, a4 int32
	var a5, ed, ee, ef, eg, eh, ei, ah, ej, ek, el, em, en, ai, eo, p int32
	var q, r, s, t, u, v, ep, eq, er, es, et, eu, n, ev, ew, ex int32
	w = 0
	a6 = m.G1
	if a6 == 2 {
		goto m
	}
	o = l0
	g = l1
	c = l2
	aj = w
	ak = w
	al = w
	am = w
n:
	bi = m.G1
	if bi == 2 {
		goto o
	}
	h = w
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	L = aj
	i = ak
	x = al
	j = am
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	N = L
t:
	bs = m.G1
	ar = 0
	if base.B2i32(bs == ar)|base.B2i32(h == ar) != 0 {
		goto u
	}
	ax = N
v:
	d = ax
d:
	bW = m.G1
	if bW != 0 {
		goto w
	}
	A = base.B2i32(c == 2)
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	P = A
z:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	aF = x
B:
	y = P
	k = aF
e:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	T = o
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	U = T
	l = c
F:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	dH = m.G1
	if dH == 0 {
		goto I
	}
	F = U
	Z = y
	G = j
J:
	dI = m.G1
	if dI == 0 {
		goto K
	}
	H = F
	I = Z
L:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	aa = H
N:
	dO = m.G1
	if dO == 0 {
		goto O
	}
	ab = aa
	J = I
P:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(h == 5) != 0 {
		goto Q
	}
R:
	en = m.G1
	if en == 0 {
		goto S
	}
	ai = J
f:
	eo = m.G1
	if eo == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 28
	ba = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = bb
	g = bh
	c = bc
	aj = be
	ak = bd
	al = bf
	am = bg
	goto n
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = v
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = u
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 28
	m.StepsLeft = b
	return 0
o:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	h = bo
	goto p
q:
	bq = m.G0
	an = bq - 16
	m.G0 = an
	ao = -1
	L = ao
	i = an
	x = ao
	j = base.B2i32(g == 2)
	goto r
s:
	if j != 0 {
		d = L
		goto d
	}
	ap = 0
	aq = base.B2i32(g&1 == ap)
	if aq != ap {
		N = aq
		goto t
	}
	d = g >> 1
	goto d
u:
	bt = m.G1
	if bt == 2 {
		goto U
	}
	z = g
V:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto W
	}
	as = 0
X:
	if base.B2i32(bA == 0)|base.B2i32(as == 0) != 0 {
		goto Y
	}
	au = z
Z:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bV = m.G1
	if bV == 1 {
		p = o
		q = g
		r = c
		s = N
		t = x
		u = j
		v = 0
		goto a
	}
	ax = aw
	goto v
U:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	z = bz
	goto V
ab:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = at
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	av = 4
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + av
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = z
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + av
	aw = 0
	goto g
W:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	as = bH
	goto X
Y:
	at = 0
	m.StepsLeft = b - 1
	bI = Fn5926(m, z, at)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto ab
	}
	au = bI
	goto Z
aa:
	aw = au
	goto g
w:
	A = g
	goto x
y:
	if A != 0 {
		y = A
		k = x
		goto e
	}
	ay = 0
	O = base.B2i32(c&1 == ay)
	if O != ay {
		P = O
		goto z
	}
	y = O
	k = c >> 1
	goto e
A:
	bZ = m.G1
	if bZ == 2 {
		goto ac
	}
	B = c
ad:
	b6 = m.G1
	b7 = m.G1
	if b7 == 2 {
		goto ae
	}
	az = 0
af:
	if base.B2i32(b6 == 0)|base.B2i32(az == 0) != 0 {
		goto ag
	}
	aB = B
ah:
	cg = m.G1
	if cg == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = 1
	cr = m.G1
	if cr == aE {
		p = o
		q = P
		r = c
		s = d
		t = x
		u = j
		v = aE
		goto a
	}
	aF = aD
	goto B
ac:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	B = b5
	goto ad
aj:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aA
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aC
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = B
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + aC
	aD = 0
	goto h
ae:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	az = cd
	goto af
ag:
	aA = 0
	m.StepsLeft = b - 1
	ce = Fn5926(m, B, aA)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto aj
	}
	aB = ce
	goto ah
ai:
	aD = aB
	goto h
C:
	aG = 0
	ct = m.G1
	if ct == 2 {
		goto ak
	}
	e = o
al:
	cA = m.G1
	if cA == 2 {
		goto am
	}
	Q = aG
an:
	cH = m.G1
	if cH != 0 {
		goto ao
	}
	R = base.B2i32(e == 0)
ap:
	cI = m.G1
	cJ = m.G1
	if cJ != 0 {
		goto aq
	}
	if R != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH&2048 != 0 {
		goto b
	}
	aI = base.B2i32(aH&16415 != 16389)
ar:
	if aI != 0 {
		goto as
	}
	aJ = 1
at:
	S = 0
	cK = m.G1
	if base.B2i32(cK == S)|base.B2i32(Q == S) != 0 {
		goto au
	}
	aK = S
av:
	if aK != 0 {
		goto aw
	}
ax:
	cM = m.G1
	if cM == 0 {
		goto ay
	}
b:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(Q == 1) != 0 {
		goto az
	}
aA:
	cP = m.G1
	if cP == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c0 = m.G1
	if c0 == 1 {
		p = o
		q = y
		r = c
		s = d
		t = k
		u = j
		v = 2
		goto a
	}
	T = aO
	goto D
ak:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	e = cz
	goto al
j:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aM
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + aN
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = e
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + aN
	aO = 0
	goto i
am:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	Q = cG
	goto an
ao:
	R = aG
	goto ap
aq:
	aI = R
	goto ar
as:
	aJ = cI
	goto at
au:
	aK = aJ
	goto av
aw:
	m.StepsLeft = b - 1
	Fn7564(m, e)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aM = 0
		goto j
	}
	goto ax
ay:
	aO = e
	goto i
az:
	m.StepsLeft = b - 1
	Fn4103(m, e)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cO = m.G1
	if cO == aL {
		aM = aL
		goto j
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aP = T + 12
	c2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	U = aP
	l = c2
	goto F
G:
	aQ = 0
	c4 = m.G1
	if c4 == 2 {
		goto aC
	}
	C = l
aD:
	db = m.G1
	if db == 2 {
		goto aE
	}
	D = aQ
aF:
	di = m.G1
	if di != 0 {
		goto aG
	}
	aR = base.B2i32(C == 0)
aH:
	dj = m.G1
	if dj == 0 {
		goto aI
	}
	E = C
aJ:
	dm = m.G1
	aT = 0
	if base.B2i32(dm == aT)|base.B2i32(D == aT) != 0 {
		goto aK
	}
aL:
	do = m.G1
	if do == 0 {
		goto aM
	}
	V = E
aN:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(D == 1) != 0 {
		goto aO
	}
aP:
	dr = m.G1
	if dr == 0 {
		goto aQ
	}
	W = V
aR:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(D == 2) != 0 {
		goto aS
	}
aT:
	dv = m.G1
	if dv == 0 {
		goto aU
	}
k:
	dG = m.G1
	if dG == 1 {
		p = U
		q = y
		r = l
		s = d
		t = k
		u = j
		v = 3
		goto a
	}
	goto H
aC:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	C = da
	goto aD
c:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = Y
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + aW
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = X
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + aW
	goto k
aE:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	D = dh
	goto aF
aG:
	aR = aQ
	goto aH
aI:
	if aR != 0 {
		dl = *(*int32)(unsafe.Add(a, _consts[37]))
		E = dl
		goto aJ
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C+8)))
	dk = base.B2i32(aS < 0)
	if aS < 0 {
		V = dk
		goto aN
	}
	goto k
aK:
	aU = 0
	m.StepsLeft = b - 1
	Fn3993(m, E, 16848498, aU)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		X = E
		Y = aU
		goto c
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dq = m.G1
	if dq == aV {
		X = V
		Y = aV
		goto c
	}
	goto aP
aQ:
	ds = *(*int32)(unsafe.Add(a, _consts[37]))
	W = ds
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn3993(m, W, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		X = W
		Y = 2
		goto c
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aX = *(*int32)(unsafe.Add(a, uint32(l+24)))
	aY = 2
	F = aX
	Z = aY
	G = base.B2i32(aX == aY)
	goto J
K:
	if G != 0 {
		ai = Z
		goto f
	}
	aZ = F + 16
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if dJ&32 != 0 {
		goto aV
	}
	a0 = aZ
aW:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a0
	H = i + 4
	I = 1
	goto L
aV:
	dK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = dK
	goto aW
M:
	a1 = 4
	m.StepsLeft = b - 1
	dM = Fn8092(m, 2513, H, -1, 0, a1)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		p = H
		q = I
		r = l
		s = d
		t = k
		u = G
		v = a1
		goto a
	}
	aa = dM
	goto N
O:
	if aa != -1 {
		ai = I
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l+24)))
	dQ = *(*int32)(unsafe.Add(a, _consts[38]))
	ab = dQ
	J = dP
	goto P
Q:
	dS = m.G1
	if dS == 2 {
		goto aX
	}
	K = 16837180
	ad = ab
	ae = J
aY:
	d0 = m.G1
	if d0 == 2 {
		goto aZ
	}
	af = 0
a0:
	d7 = m.G1
	a2 = 0
	if base.B2i32(d7 == a2)|base.B2i32(af == a2) != 0 {
		goto a1
	}
	ag = K
a2:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(af == 1) != 0 {
		goto a3
	}
a4:
	ec = m.G1
	if ec == 0 {
		goto a5
	}
a6:
	em = m.G1
	if em == 1 {
		p = ab
		q = J
		r = l
		s = d
		t = k
		u = G
		v = 5
		goto a
	}
	goto R
aX:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	dY = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	K = dX
	ad = dY
	ae = dZ
	goto aY
l:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = a5
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	goto a6
aZ:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	af = d6
	goto a0
a1:
	m.StepsLeft = b - 1
	d8 = Fn4099(m, K, ad, ae)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		a4 = K
		a5 = 0
		goto l
	}
	ag = d8
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn4122(m, ag)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	eb = m.G1
	if eb == a3 {
		a4 = ag
		a5 = a3
		goto l
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.G0 = i + 16
	m.StepsLeft = b
	return ai
}
func Fn5067(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, T, U, V, W, X, v, Y, Z, aa, c, j, E, ab, ac, ad int32
	var ae, af, ag, ah, d, ai, l, aj, ak, n, al, F, am, an, k, ao int32
	var w, ap, o, aq, ar, G, as, e, at, f, H, p, q, I, J, K int32
	var L, au, N, x, av, aw, r, ax, ay, az, O, y, aA, aB, s, aC int32
	var aD, aE, P, z, aF, aG, t, aH, aI, aJ, Q, A, aK, aL, u, aM int32
	var aN, aO, R, S, aP, aQ, B, aR, aS, aT, g, h, i, aU, aV, aW int32
	var aX, aY, aZ, C, a0, a1, a2 int32
	D = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	c = l0
	j = l1
	E = D
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	d = D
g:
	ai = m.G1
	if ai != 0 {
		goto h
	}
	l = base.B2i32(c == 2)
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	n = l
k:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(d == F) != 0 {
		goto l
	}
	k = n
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	o = k
o:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	e = o
q:
	at = m.G1
	if at == 0 {
		goto r
	}
	J = c
s:
	K = J
	L = e
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	N = K
	x = L
v:
	av = m.G1
	if av == 0 {
		goto w
	}
	r = N
x:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	O = r
	y = x
B:
	aA = m.G1
	if aA == 0 {
		goto C
	}
	s = O
D:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
F:
	aE = m.G1
	if aE == 0 {
		goto G
	}
	P = s
	z = y
H:
	aF = m.G1
	if aF == 0 {
		goto I
	}
	t = P
J:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	aJ = m.G1
	if aJ == 0 {
		goto M
	}
	Q = t
	A = z
N:
	aK = m.G1
	if aK == 0 {
		goto O
	}
	u = Q
P:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	aO = m.G1
	if aO == 0 {
		goto S
	}
	R = u
	S = A
T:
	aP = m.G1
	if aP == 0 {
		goto U
	}
	B = R
V:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 6) != 0 {
		goto W
	}
X:
	aT = m.G1
	if aT == 0 {
		goto Y
	}
	m.StepsLeft = b
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = Y
	j = aa
	E = Z
	goto e
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = i
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 12
	m.StepsLeft = b
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	d = ah
	goto g
h:
	l = E
	goto i
j:
	if l != 0 {
		K = c
		L = l
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, _consts[39]))
	n = ak
	goto k
l:
	m.StepsLeft = b - 1
	am = Fn4760(m, c, n)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		g = c
		h = n
		i = 0
		goto a
	}
	k = am
	goto m
n:
	if k == 2 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if w&4096 != 0 {
		N = c
		x = k
		goto v
	}
	if w&4 != 0 {
		O = c
		y = k
		goto B
	}
	if k&-3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w | 4096
b:
	ap = *(*int32)(unsafe.Add(a, _consts[40]))
	o = ap
	goto o
p:
	m.StepsLeft = b - 1
	ar = Fn4760(m, c, o)
	a = m.M
	b = m.StepsLeft
	G = 1
	as = m.G1
	if as == G {
		g = c
		h = o
		i = G
		goto a
	}
	e = ar
	goto q
r:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 2 {
		p = f
		goto c
	}
	if f&4 != 0 {
		P = f
		z = e
		goto H
	}
	if f&4096 != 0 {
		Q = f
		A = e
		goto N
	}
	if e&-3 == 0 {
		p = f
		goto c
	}
	H = f | 4
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	p = H
c:
	q = 4100
	I = base.B2i32(p&q == q)
	if p&q == q {
		R = I
		S = e
		goto T
	}
	J = I
	goto s
u:
	m.StepsLeft = b
	return
w:
	aw = *(*int32)(unsafe.Add(a, _consts[12]))
	r = aw
	goto x
y:
	m.StepsLeft = b - 1
	Fn3993(m, r, 16890485, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		g = r
		h = x
		i = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aB = *(*int32)(unsafe.Add(a, _consts[12]))
	s = aB
	goto D
E:
	m.StepsLeft = b - 1
	Fn3993(m, s, 16902246, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		g = s
		h = y
		i = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	t = aG
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, t, 16890510, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		g = t
		h = z
		i = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aL = *(*int32)(unsafe.Add(a, _consts[12]))
	u = aL
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3993(m, u, 16902246, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		g = u
		h = A
		i = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aQ = *(*int32)(unsafe.Add(a, _consts[12]))
	B = aQ
	goto V
W:
	m.StepsLeft = b - 1
	Fn3993(m, B, 16902246, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		g = B
		h = S
		i = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5075(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, an, ao, ap, aq, ar, t, as, at, au, d, L, N, av, aw, ax int32
	var ay, az, aA, aB, O, aC, P, aD, Q, aE, u, v, aF, R, aG, aH int32
	var aI, aJ, aK, g, aL, aM, aN, aO, aP, w, S, x, T, y, aQ, aR int32
	var aS, aT, aU, aV, aW, z, aX, aY, U, aZ, n, o, a0, V, A, a1 int32
	var a2, a3, a4, a5, h, a6, a7, a8, a9, ba, B, C, p, W, X, bb int32
	var bc, bd, be, bf, bg, bh, Y, bi, bj, D, Z, bk, bl, bm, E, F int32
	var bn, aa, bo, bp, ab, bq, br, bs, bt, bu, bv, bw, i, bx, by, bz int32
	var ac, bA, e, bB, ad, bC, bD, j, ae, bE, bF, af, bG, bH, ag, bI int32
	var ah, ai, aj, bJ, bK, bL, bM, bN, bO, k, bP, bQ, bR, bS, bT, q int32
	var bU, G, r, bV, f, ak, bW, bX, H, bY, al, I, J, am, bZ, l int32
	var b0, b1, s, b2, b3, b4, b5, b6, b7, b8, K, b9, ca, cb int32
	_ = bF
	c = 0
	an = m.G1
	if an == 2 {
		goto g
	}
	d = l0
	L = l1
	N = c
h:
	av = m.G1
	if av == 2 {
		goto i
	}
	O = c
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	u = L
	v = N
l:
	aF = m.G1
	R = 0
	if base.B2i32(aF == R)|base.B2i32(O == R) != 0 {
		goto m
	}
n:
	bT = m.G1
	if bT == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	at = *(*int32)(unsafe.Add(a, uint32(t)+4))
	au = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d = as
	L = at
	N = au
	goto h
q:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = v
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	m.StepsLeft = b
	return
i:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	O = aB
	goto j
k:
	P = d + 4
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	if aD != 0 {
		goto r
	}
	Q = 0
s:
	*(*int64)(unsafe.Add(a, uint32(P))) = -4294967296
	aE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	u = Q
	v = aE
	goto l
r:
	*(*int32)(unsafe.Add(a, _consts[38])) = 58
	Q = -1
	goto s
m:
	aG = m.G1
	if aG == 2 {
		goto t
	}
	w = v
	S = c
	x = c
	T = c
	y = u
u:
	aQ = m.G1
	if aQ == 2 {
		goto v
	}
	z = c
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	n = S
	o = T
y:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(z == V) != 0 {
		goto z
	}
	e = x
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	ae = n
C:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(z == 1) != 0 {
		goto D
	}
E:
	bH = m.G1
	if bH == 0 {
		goto F
	}
c:
	bS = m.G1
	if bS == 1 {
		goto q
	}
	goto n
t:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = aO
	S = aM
	x = aP
	T = aN
	y = aL
	goto u
d:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aj
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = o
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
	goto c
v:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	z = aW
	goto w
x:
	aY = m.G0
	U = aY - 16
	m.G0 = U
	aZ = *(*int32)(unsafe.Add(a, _consts[41]))
	n = aZ
	o = U
	goto y
z:
	A = 0
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	B = n
	C = 12
	p = 18074828
	W = A
	X = A
H:
	bb = m.G1
	if bb == 2 {
		goto I
	}
	Y = A
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
	E = W
	F = X
L:
	bn = m.G1
	aa = 0
	if base.B2i32(bn == aa)|base.B2i32(Y == aa) != 0 {
		goto M
	}
	ab = p
N:
	bq = m.G1
	if bq == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bA = m.G1
	if bA == 1 {
		ah = n
		ai = x
		aj = 0
		goto d
	}
	e = ac
	goto A
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+16))
	B = a6
	C = a7
	p = a8
	W = ba
	X = a9
	goto H
P:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 20
	ac = 0
	goto e
I:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	Y = bh
	goto J
K:
	bj = m.G0
	D = bj - 16
	m.G0 = D
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Z
	bk = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+328)))
	E = bm
	F = D
	goto L
M:
	m.StepsLeft = b - 1
	bo = Fn4474(m, E, B, C, p)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto P
	}
	ab = bo
	goto N
O:
	m.G0 = F + 16
	ac = ab
	goto e
B:
	ad = e + 20
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if bC&1 == 0 {
		goto Q
	}
	j = ad
R:
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+4))) = y
	ae = j
	goto C
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	j = bD
	goto R
D:
	m.StepsLeft = b - 1
	bF = Fn6077(m, e)
	a = m.M
	b = m.StepsLeft
	af = 1
	bG = m.G1
	if bG == af {
		ah = ae
		ai = e
		aj = af
		goto d
	}
	goto E
F:
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ag
	bI = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	*(*int32)(unsafe.Add(a, uint32(bI+144))) = e
	m.G0 = o + 16
	goto c
o:
	q = *(*int32)(unsafe.Add(a, _consts[42]))
	if q == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == bU {
		goto S
	}
	G = q
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if r == 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if bV != d {
		G = r
		goto T
	}
	f = r
	ak = G + 4
U:
	bW = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bW
	bX = m.G0
	H = bX - 16
	m.G0 = H
	if f == 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, _consts[8]))
	if bY != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn9849(m, f)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = H + 16
f:
	goto p
S:
	f = q
	ak = 18721776
	goto U
V:
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	if al == 0 {
		goto W
	}
	l = al
X:
	if l == 0 {
		s = l
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[10]))
	if b0 != 0 {
		s = l
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l+328)))
	m.StepsLeft = b - 1
	Fn4538(m, b1, f)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	b2 = Fn4448(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, b2, f)
	a = m.M
	b = m.StepsLeft
	goto b
W:
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = I
	J = 0
	if I == J {
		s = J
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if am == 0 {
		s = J
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(am+12)))
	l = bZ
	goto X
}
func Fn5105(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bm, bn, bo, bp, bq, q, br, bs, bt, bu, bv, d, c, Y, aK int32
	var Z, bw, bx, by, bz, bA, bB, bC, e, bD, bE, aa, f, bF, aL, bG int32
	var bH, w, bI, i, bJ, x, bK, aM, aN, aO, ab, bL, y, bM, bN, bO int32
	var bP, bQ, r, bR, bS, bT, bU, bV, j, z, ac, aP, ad, bW, bX, bY int32
	var bZ, b0, b1, b2, A, b3, b4, B, C, D, b5, aQ, b6, b7, E, b8 int32
	var aR, b9, ca, cb, ae, F, af, G, cc, cd, aS, ce, H, cf, cg, aT int32
	var ch, ag, ah, ai, aj, ci, cj, ck, cl, cm, cn, s, co, cp, cq, aU int32
	var aV, cr, ak, cs, I, ct, J, cu, cv, cw, cx, aW, al, cy, K, cz int32
	var am, cA, cB, cC, cD, cE, L, cF, cG, cH, cI, N, an, aX, aY, cJ int32
	var cK, cL, cM, cN, cO, cP, aZ, cQ, cR, cS, ao, ap, cT, a0, cU, cV int32
	var a1, cW, cX, cY, cZ, c0, c1, c2, O, c3, c4, c5, a2, c6, a3, aq int32
	var c7, c8, P, Q, c9, da, db, dc, dd, de, R, df, dg, dh, di, S int32
	var ar, as, at, dj, dk, dl, dm, dn, do, dp, dq, a4, a5, dr, ds, a6 int32
	var dt, du, dv, dw, dx, dy, dz, T, dA, dB, dC, a7, dD, a8, dE, au int32
	var U, av, dF, dG, t, dH, a9, dI, dJ, dK, aw, dL, V, dM, dN, ba int32
	var ax, bb, dO, dP, ay, az, dQ, W, dR, dS, dT, dU, dV, g, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, aA, aB, aC, aD, aE, bc, bd, be, d4, d5 int32
	var d6, d7, d8, d9, ea, bf, eb, ec, aF, aG, ed, ee, bg, X, aH, aI int32
	var aJ, ef, bh, eg, eh, bi, ei, ej, ek, el, em, en, eo, h, ep, eq int32
	var er, bj, es, bk, bl, et, k, l, n, o, p, eu, ev, ew, ex, ey int32
	var ez, u, eA, eB, eC int32
	v = 0
	bm = m.G1
	if bm == 2 {
		goto h
	}
	d = l0
	c = l1
	Y = v
	aK = v
	Z = v
i:
	bw = m.G1
	if bw == 2 {
		goto j
	}
	e = v
k:
	bD = m.G1
	if bD == 0 {
		goto l
	}
	f = aK
m:
	bF = m.G1
	aL = 0
	if base.B2i32(bF == aL)|base.B2i32(e == aL) != 0 {
		goto n
	}
	w = Y
o:
	bI = m.G1
	if bI != 0 {
		goto p
	}
	i = base.B2i32(d != w)
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	x = w
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	ab = x
u:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	ak = ab
w:
	cs = m.G1
	if cs == 0 {
		aq = ak
		goto x
	}
	I = ak
b:
	ct = m.G1
	if ct != 0 {
		goto y
	}
	J = base.B2i32(c&1 == 0)
z:
	cu = m.G1
	if J|cu != 0 {
		goto A
	}
	al = c >> 1
B:
	cy = m.G1
	if cy == 0 {
		goto C
	}
	K = al
D:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	a3 = K
F:
	aq = a3
x:
	c7 = m.G1
	if c7 == 0 {
		goto G
	}
	P = aq
	Q = i
H:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	a8 = d
J:
	dE = m.G1
	if dE == 0 {
		bl = c
		goto K
	}
	au = a8
	U = P
	av = Q
L:
	dF = m.G1
	if dF == 0 {
		goto M
	}
	t = c
N:
	dH = m.G1
	if t != 0 {
		goto O
	}
	a9 = 1
P:
	if a9 != 0 {
		goto Q
	}
	V = t
R:
	dM = m.G1
	if dM == 0 {
		goto S
	}
	ay = au
	az = av
T:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
	bk = V
V:
	bl = bk
K:
	et = m.G1
	if et == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = br
	c = bv
	Y = bs
	aK = bt
	Z = bu
	goto i
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = p
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 20
	m.StepsLeft = b
	return 0
j:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	e = bC
	goto k
l:
	bE = m.G0
	aa = bE - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c
	f = aa
	goto m
n:
	m.StepsLeft = b - 1
	bG = Fn6647(m)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		k = d
		l = c
		n = Y
		o = Z
		p = 0
		goto a
	}
	w = bG
	goto o
p:
	i = Z
	goto q
r:
	if i != 0 {
		au = d
		U = w
		av = i
		goto L
	}
	x = base.B2i32(c == 0)
	goto s
t:
	if x != 0 {
		I = x
		goto b
	}
	aM = c & 3
	if aM != 0 {
		I = aM
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = base.B2i32(aN&31 != 5)
	if aN&31 != 5 {
		I = aO
		goto b
	}
	ab = aO
	goto u
v:
	y = 0
	bM = m.G1
	if bM == 2 {
		goto X
	}
	j = c
	z = y
	ac = 1
	aP = y
	ad = y
Y:
	bW = m.G1
	if bW == 2 {
		goto Z
	}
	A = y
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	C = ac
	D = aP
ac:
	b5 = m.G1
	aQ = 0
	if base.B2i32(b5 == aQ)|base.B2i32(A == aQ) != 0 {
		goto ad
	}
	E = z
ae:
	b8 = m.G1
	if b8 == 0 {
		goto af
	}
	F = E
	af = C
	G = ad
ag:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(A == 1) != 0 {
		goto ah
	}
	H = af
ai:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(A == 2) != 0 {
		goto aj
	}
ak:
	aT = H
al:
	ch = m.G1
	if ch == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aV = 1
	cr = m.G1
	if cr == aV {
		k = d
		l = c
		n = ab
		o = i
		p = aV
		goto a
	}
	ak = aU
	goto w
X:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 20
	bQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	bS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = bR
	z = bV
	ac = bS
	aP = bT
	ad = bU
	goto Y
c:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aj
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ai
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	aU = 0
	goto d
Z:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	A = b2
	goto aa
ab:
	b4 = m.G0
	B = b4 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ac
	C = B + 12
	D = B
	goto ac
ad:
	m.StepsLeft = b - 1
	b6 = Fn7623(m, j, z, C)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ag = z
		ah = C
		ai = ad
		aj = 0
		goto c
	}
	E = b6
	goto ae
af:
	if E == 0 {
		goto an
	}
	aR = j + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ca&32 != 0 {
		goto ao
	}
	ae = aR
ap:
	F = E - ae
	af = ae
	G = b9
	goto ag
an:
	aT = 2
	goto al
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(aR)))
	ae = cb
	goto ap
ah:
	m.StepsLeft = b - 1
	cd = Fn7622(m, j, F, G)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ce = m.G1
	if ce == aS {
		ag = F
		ah = af
		ai = G
		aj = aS
		goto c
	}
	H = cd
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn7608(m, H, j)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		ag = F
		ah = H
		ai = G
		aj = 2
		goto c
	}
	goto ak
am:
	m.G0 = D + 16
	aU = aT
	goto d
y:
	J = I
	goto z
A:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 2) != 0 {
		goto aq
	}
	aW = J
ar:
	al = aW
	goto B
aq:
	m.StepsLeft = b - 1
	cw = Fn5901(m, c)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		k = d
		l = c
		n = J
		o = i
		p = 2
		goto a
	}
	aW = cw
	goto ar
C:
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(al)
	K = f + 11
	goto D
E:
	am = 0
	cA = m.G1
	if cA == 2 {
		goto as
	}
	N = K
	an = 1
	aX = am
	aY = am
at:
	cJ = m.G1
	if cJ == 2 {
		goto au
	}
	aZ = am
av:
	cQ = m.G1
	if cQ == 0 {
		goto aw
	}
	ao = aX
	ap = aY
ax:
	cT = m.G1
	a0 = 0
	if base.B2i32(cT == a0)|base.B2i32(aZ == a0) != 0 {
		goto ay
	}
	a1 = N
az:
	cW = m.G1
	if cW == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c6 = m.G1
	if c6 == 1 {
		k = d
		l = c
		n = K
		o = i
		p = 3
		goto a
	}
	a3 = a2
	goto F
as:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 16
	cE = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(L)))
	cG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = cF
	an = cG
	aX = cI
	aY = cH
	goto at
aB:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ao
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	a2 = 0
	goto e
au:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aZ = cP
	goto av
aw:
	cR = *(*int32)(unsafe.Add(a, _consts[3]))
	cS = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = cS
	ap = cR
	goto ax
ay:
	m.StepsLeft = b - 1
	cU = Fn7527(m, ao, N, an, ap)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto aB
	}
	a1 = cU
	goto az
aA:
	a2 = a1
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aq
	c8 = *(*int32)(unsafe.Add(a, _consts[44]))
	P = c8
	Q = f + 12
	goto H
I:
	da = m.G1
	if da == 2 {
		goto aC
	}
	S = d
	ar = P
	as = 1
	at = Q
aD:
	dj = m.G1
	dk = m.G1
	if dk == 2 {
		goto aE
	}
	a4 = 0
aF:
	if base.B2i32(dj == 0)|base.B2i32(a4 == 0) != 0 {
		goto aG
	}
	a6 = S
aH:
	dt = m.G1
	if dt == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dD = m.G1
	if dD == 1 {
		k = d
		l = c
		n = P
		o = Q
		p = 4
		goto a
	}
	a8 = a7
	goto J
aC:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 16
	de = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(R)))
	dg = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(R)+8))
	di = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = df
	ar = dg
	as = dh
	at = di
	goto aD
aJ:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = at
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 16
	a7 = 0
	goto f
aE:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	a4 = dq
	goto aF
aG:
	a5 = 1
	m.StepsLeft = b - 1
	dr = Fn8649(m, S, ar, as, at, a5)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == a5 {
		goto aJ
	}
	a6 = dr
	goto aH
aI:
	a7 = a6
	goto f
M:
	dG = *(*int32)(unsafe.Add(a, _consts[43]))
	t = dG
	goto N
O:
	a9 = dH
	goto P
Q:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 5) != 0 {
		goto aK
	}
	aw = t
aL:
	dL = m.G1
	if dL == 0 {
		goto aM
	}
aN:
	V = aw
	goto R
aK:
	m.StepsLeft = b - 1
	dJ = Fn7939(m, 16907168, 4)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		k = au
		l = t
		n = U
		o = av
		p = 5
		goto a
	}
	aw = dJ
	goto aL
aM:
	*(*int32)(unsafe.Add(a, _consts[43])) = aw
	goto aN
S:
	dN = m.G0
	ba = 16
	ax = dN - ba
	m.G0 = ax
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bb
	dO = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	m.StepsLeft = b - 1
	dP = Fn8587(m, dO)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + ba
	ay = f + 4
	az = base.B2i32(dP != 0)
	goto T
U:
	W = 0
	dR = m.G1
	if dR == 2 {
		goto aO
	}
	aA = U
	aB = V
	aC = 1
	aD = ay
	aE = az
	bc = W
	bd = W
	be = W
aP:
	d4 = m.G1
	if d4 == 2 {
		goto aQ
	}
	bf = W
aR:
	eb = m.G1
	if eb == 0 {
		goto aS
	}
	X = aE
	aH = bc
	aI = bd
	aJ = be
aT:
	ef = m.G1
	bh = 0
	if base.B2i32(ef == bh)|base.B2i32(bf == bh) != 0 {
		goto aU
	}
	bi = X
aV:
	ei = m.G1
	if ei == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	es = m.G1
	if es == 1 {
		k = ay
		l = V
		n = U
		o = az
		p = 6
		goto a
	}
	bk = bj
	goto V
aO:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 32
	dV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	dX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aA = dW
	aB = dX
	aC = dY
	aD = dZ
	aE = d0
	bc = d3
	bd = d1
	be = d2
	goto aP
aX:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aH
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 32
	bj = 0
	goto g
aQ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bf = ea
	goto aR
aS:
	ec = m.G0
	aF = ec - 16
	m.G0 = aF
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	ed = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+12)))
	if aE != 0 {
		goto aY
	}
	bg = 1
aZ:
	X = bg
	aH = ee
	aI = aF
	aJ = aG
	goto aT
aY:
	bg = 4
	goto aZ
aU:
	m.StepsLeft = b - 1
	eg = Fn8768(m, aJ, aA, aB, aC, aD, X, aH)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto aX
	}
	bi = eg
	goto aV
aW:
	m.G0 = aI + 16
	bj = bi
	goto g
W:
	m.G0 = f + 16
	m.StepsLeft = b
	return bl
}
func Fn5181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, au, av, aw, ax, ay, t, az, aA, aB, aC, c, u, d, V, aD int32
	var aE, aF, aG, aH, aI, aJ, e, aK, l, aL, D, v, aM, W, E, aN int32
	var X, aO, aP, n, aQ, w, aR, Y, aS, aT, aU, aV, aW, aX, aY, f int32
	var aZ, a0, a1, a2, a3, a4, a5, k, a6, F, a7, a8, a9, ba, bb, Z int32
	var aa, G, bc, ab, ac, bd, be, bf, bg, x, bh, ad, bi, bj, H, bk int32
	var bl, bm, bn, y, bo, bp, bq, ae, br, bs, I, bt, bu, bv, o, p int32
	var bw, bx, by, bz, bA, af, bB, bC, bD, bE, bF, ag, bG, bH, J, bI int32
	var bJ, ah, K, q, bK, bL, bM, j, bN, ai, bO, bP, bQ, bR, aj, L int32
	var bS, r, s, bT, bU, bV, ak, N, bW, bX, z, bY, bZ, b0, O, A int32
	var b1, P, b2, b3, b4, b5, b6, al, b7, b8, am, an, b9, ca, cb, cc int32
	var cd, ce, cf, ao, cg, ch, Q, ap, R, S, ci, aq, cj, ck, cl, cm int32
	var cn, co, cp, cq, ar, cr, cs, ct, cu, cv, cw, B, cx, cy, cz, T int32
	var as, cA, at, cB, cC, g, h, i, cD, cE, cF, cG, cH, cI, C, cJ int32
	var cK, cL int32
	U = 0
	au = m.G1
	if au == 2 {
		goto f
	}
	c = l0
	u = l1
	d = l2
	V = U
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	e = U
i:
	aK = m.G1
	if aK != 0 {
		goto j
	}
	l = base.B2i32(d == 0)
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	v = l
m:
	aM = m.G1
	if v != 0 {
		goto n
	}
	W = 1
o:
	E = 0
	aN = m.G1
	if base.B2i32(aN == E)|base.B2i32(e == E) != 0 {
		goto p
	}
	X = E
q:
	if X != 0 {
		goto r
	}
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	w = v
u:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	K = c
	q = w
y:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	j = K
A:
	bN = m.G1
	if bN != 0 {
		goto B
	}
	if j&-3 == 0 {
		goto C
	}
	ai = base.B2i32(j&1 == 0)
D:
	bO = m.G1
	if ai|bO != 0 {
		goto E
	}
	L = j >> 1
F:
	bS = m.G1
	if bS == 0 {
		goto G
	}
	r = L
	s = q
c:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	bV = m.G1
	if bV == 0 {
		goto J
	}
	ak = r
	N = s
K:
	bW = m.G1
	if bW == 0 {
		goto L
	}
	z = ak
M:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	b0 = m.G1
	if b0 == 0 {
		goto P
	}
	O = z
	A = N
Q:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
S:
	cv = m.G1
	if cv == 0 {
		goto T
	}
	B = O
U:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 7) != 0 {
		goto V
	}
W:
	cz = m.G1
	if cz == 0 {
		goto X
	}
	T = B
	as = A
Y:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 8) != 0 {
		goto Z
	}
aa:
	cC = m.G1
	if cC == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	aA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = az
	u = aC
	d = aA
	V = aB
	goto g
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = i
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = h
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	m.StepsLeft = b
	return 0
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	e = aJ
	goto i
j:
	l = V
	goto k
l:
	if l != 0 {
		r = c
		s = l
		goto c
	}
	if d&3 != 0 {
		r = c
		s = l
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&2048 != 0 {
		r = c
		s = D
		goto c
	}
	v = base.B2i32(D&16415 != 16389)
	goto m
n:
	W = aM
	goto o
p:
	X = W
	goto q
r:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		g = c
		h = v
		i = 0
		goto a
	}
	goto s
t:
	n = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if n == 0 {
		ak = c
		N = n
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aQ < 0 {
		O = c
		A = n
		goto Q
	}
	w = n
	goto u
v:
	Y = 0
	aS = m.G1
	if aS == 2 {
		goto ac
	}
	f = w
ad:
	aZ = m.G1
	if aZ == 2 {
		goto ae
	}
	k = Y
af:
	a6 = m.G1
	if a6 != 0 {
		goto ag
	}
	F = base.B2i32(f == 0)
ah:
	a7 = m.G1
	a8 = m.G1
	if a8 != 0 {
		goto ai
	}
	if F != 0 {
		goto aj
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a9 < 0 {
		H = f
		goto ak
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	if ba&2 == 0 {
		ae = f
		goto al
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f+56)))
	Z = base.B2i32(bb == 0)
am:
	if Z != 0 {
		goto an
	}
	aa = 1
ao:
	G = 0
	bc = m.G1
	if base.B2i32(bc == G)|base.B2i32(k == G) != 0 {
		goto ap
	}
	ab = G
aq:
	if ab != 0 {
		goto ar
	}
as:
	be = m.G1
	if be == 0 {
		goto d
	}
aj:
	bf = m.G1
	if bf == 0 {
		goto at
	}
	x = f
au:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(k == 1) != 0 {
		goto av
	}
aw:
	bj = m.G1
	if bj == 0 {
		goto ax
	}
	H = x
ak:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(k == 2) != 0 {
		goto ay
	}
az:
	bm = m.G1
	if bm == 0 {
		goto aA
	}
	y = H
aB:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 3) != 0 {
		goto aC
	}
aD:
	bq = m.G1
	if bq == 0 {
		goto aE
	}
	ae = y
al:
	br = m.G1
	if br == 0 {
		goto aF
	}
	I = ae
aG:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(k == 4) != 0 {
		goto aH
	}
aI:
	bv = m.G1
	if bv == 0 {
		goto aJ
	}
d:
	ag = 1
	bG = m.G1
	if bG == ag {
		g = c
		h = w
		i = ag
		goto a
	}
	goto w
ac:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	f = aY
	goto ad
b:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = p
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + af
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = o
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + af
	goto d
ae:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	k = a5
	goto af
ag:
	F = Y
	goto ah
ai:
	Z = F
	goto am
an:
	aa = a7
	goto ao
ap:
	ab = aa
	goto aq
ar:
	ac = 1
	m.StepsLeft = b - 1
	Fn5022(m, f, ac)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == ac {
		o = f
		p = 0
		goto b
	}
	goto as
at:
	bg = *(*int32)(unsafe.Add(a, _consts[37]))
	x = bg
	goto au
av:
	m.StepsLeft = b - 1
	Fn3993(m, x, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bi = m.G1
	if bi == ad {
		o = x
		p = ad
		goto b
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		o = H
		p = 2
		goto b
	}
	goto az
aA:
	bn = *(*int32)(unsafe.Add(a, _consts[37]))
	y = bn
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3993(m, y, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		o = y
		p = 3
		goto b
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bs = *(*int32)(unsafe.Add(a, _consts[37]))
	I = bs
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3993(m, I, 16859205, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		o = I
		p = 4
		goto b
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	J = 2
	if uint32(J) <= uint32(c) {
		T = c
		as = J
		goto Y
	}
	bI = base.B2i32(c != 1)
	if c != 1 {
		goto aK
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = bJ
aL:
	K = bI
	q = ah
	goto y
aK:
	ah = J
	goto aL
z:
	m.StepsLeft = b - 1
	bL = Fn5023(m, d, 5, q)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		g = K
		h = q
		i = 2
		goto a
	}
	j = bL
	goto A
B:
	ai = u
	goto D
C:
	m.StepsLeft = b
	return 2
E:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 3) != 0 {
		goto aM
	}
	aj = j
aN:
	L = aj
	goto F
aM:
	m.StepsLeft = b - 1
	bQ = Fn5901(m, j)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = j
		h = q
		i = 3
		goto a
	}
	aj = bQ
	goto aN
G:
	m.StepsLeft = b
	return d & (L << 30 >> 31)
H:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		g = r
		h = s
		i = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bX = *(*int32)(unsafe.Add(a, _consts[37]))
	z = bX
	goto M
N:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		g = z
		h = N
		i = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	P = 0
	b2 = m.G1
	if b2 == 2 {
		goto aO
	}
	am = P
	an = P
aP:
	b9 = m.G1
	if b9 == 2 {
		goto aQ
	}
	ao = P
aR:
	cg = m.G1
	if cg == 0 {
		goto aS
	}
	R = am
	S = an
aT:
	ci = m.G1
	aq = 0
	if base.B2i32(ci == aq)|base.B2i32(ao == aq) != 0 {
		goto aU
	}
aV:
	ck = m.G1
	if ck == 0 {
		goto aW
	}
e:
	cu = m.G1
	if cu == 1 {
		g = O
		h = A
		i = 6
		goto a
	}
	goto S
aO:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 8
	b6 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(al)))
	b8 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = b8
	an = b7
	goto aP
aX:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = S
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = R
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	goto e
aQ:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ao = cf
	goto aR
aS:
	ch = m.G0
	Q = ch - 16
	m.G0 = Q
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ap
	R = ap
	S = Q
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn8087(m, R)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto aX
	}
	goto aV
aW:
	m.G0 = S + 16
	goto e
T:
	cw = *(*int32)(unsafe.Add(a, _consts[37]))
	B = cw
	goto U
V:
	m.StepsLeft = b - 1
	Fn3993(m, B, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		g = B
		h = A
		i = 7
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	at = 1
	m.StepsLeft = b - 1
	Fn8601(m, T, 0, at)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == at {
		g = T
		h = as
		i = 8
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aP, aQ, aR, aS, aT, f, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var k, j, l, af, ag, ah, ai, R, S, a3, a4, a5, a6, a7, a8, a9 int32
	var r, ba, bb, aj, b, bc, ak, T, bd, be, U, s, x, V, bf, bg int32
	var bh, bi, n, o, p, bj, al, am, bk, bl, bm, bn, bo, t, bp, bq int32
	var br, bs, bt, W, X, y, u, an, bu, bv, bw, bx, by, bz, bA, Y int32
	var bB, bC, ao, d, bD, ap, bE, bF, z, bG, bH, bI, aq, bJ, ar, bK int32
	var as, at, bL, bM, bN, bO, bP, bQ, v, bR, bS, bT, au, bU, e, bV int32
	var av, aw, Z, bW, bX, bY, bZ, b0, b1, b2, b3, A, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, ax, ay, cc, cd, az, ce, cf, cg, ch, ci, cj, aA int32
	var ck, cl, cm, cn, co, aB, aC, cp, aa, cq, g, B, C, D, E, cr int32
	var aD, aE, cs, ct, aF, F, G, cu, aG, cv, aH, cw, cx, cy, cz, cA int32
	var ab, cB, cC, cD, H, ac, aI, cE, cF, cG, cH, cI, cJ, cK, aJ, cL int32
	var cM, aK, q, cN, aL, aM, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var ad, cY, cZ, c0, c1, c2, c3, ae, c4, c5, c6, aN, w, c7, I, J int32
	var K, L, N, O, P, Q, c8, c9, da, db, dc, dd, h, de, df, dg int32
	var aO, dh int64
	i = 0
	aP = m.G1
	if aP == 2 {
		goto h
	}
	k = l0
	j = l1
	l = l2
	af = i
	ag = i
	ah = i
	ai = i
	R = i
	S = i
i:
	a3 = m.G1
	if a3 == 2 {
		goto j
	}
	r = i
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	b = af
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	s = ag
	x = ah
	V = ai
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	n = x
	o = R
	p = S
q:
	bj = m.G1
	al = 0
	if base.B2i32(bj == al)|base.B2i32(r == al) != 0 {
		goto r
	}
	e = s
s:
	bV = m.G1
	if bV == 0 {
		goto t
	}
	Z = k
u:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
	aa = Z
w:
	cq = m.G1
	if cq == 0 {
		w = aa
		goto a
	}
	g = aa
	B = e
	C = n
	D = o
	E = p
c:
	cr = m.G1
	if cr == 0 {
		goto x
	}
	F = j
	G = l
y:
	cu = m.G1
	if F != 0 {
		goto z
	}
	aG = 1
A:
	if aG != 0 {
		goto B
	}
C:
	c3 = m.G1
	if c3 != 0 {
		goto D
	}
	ae = b + 20
E:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(r == 3) != 0 {
		goto F
	}
	aN = g
G:
	w = aN
a:
	c7 = m.G1
	if c7 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = aU
	j = a2
	l = aV
	af = aW
	ag = aX
	ah = aY
	ai = aZ
	R = a0
	S = a1
	goto i
b:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = Q
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = P
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 36
	m.StepsLeft = c
	return 0
j:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	r = a9
	goto k
l:
	bb = m.G0
	aj = bb - 48
	m.G0 = aj
	b = aj
	goto m
n:
	if l == 0 {
		goto I
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	T = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(T+248)))
	if bd != 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(T+244)))
	U = be
K:
	s = U
	x = base.B2i32(U == 2)
	V = T
	goto o
I:
	w = 0
	goto a
J:
	U = 2
	goto K
p:
	if x != 0 {
		g = k
		B = s
		C = x
		D = R
		E = S
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	bh = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	n = bi
	o = bg
	p = bh
	goto q
r:
	am = 0
	bk = m.G1
	if bk == 2 {
		goto L
	}
	W = s
	X = n
	y = o
	u = p
	an = am
M:
	bu = m.G1
	if bu == 2 {
		goto N
	}
	Y = am
O:
	bB = m.G1
	if bB == 0 {
		goto P
	}
	d = an
Q:
	bD = m.G1
	ap = 0
	if base.B2i32(bD == ap)|base.B2i32(Y == ap) != 0 {
		goto R
	}
	z = y
S:
	bG = m.G1
	if bG == 0 {
		goto T
	}
U:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(Y == 1) != 0 {
		goto V
	}
	ar = u
W:
	bK = m.G1
	if bK == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		I = k
		J = j
		K = l
		L = s
		N = n
		O = o
		P = p
		Q = 0
		goto b
	}
	e = au
	goto s
L:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	br = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	W = bp
	X = bt
	y = bq
	u = br
	an = bs
	goto M
e:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = at
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	au = 0
	goto d
N:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Y = bA
	goto O
P:
	bC = m.G0
	ao = bC - 32
	m.G0 = ao
	d = ao
	goto Q
R:
	m.StepsLeft = c - 1
	bE = Fn5320(m, y, u, 128)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		as = y
		at = 0
		goto e
	}
	z = bE
	goto S
T:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	goto U
V:
	m.StepsLeft = c - 1
	bI = Fn4150(m, 4045, d, 4044, z)
	a = m.M
	c = m.StepsLeft
	aq = 1
	bJ = m.G1
	if bJ == aq {
		as = z
		at = aq
		goto e
	}
	ar = bI
	goto W
X:
	m.G0 = d + 32
	au = ar
	goto d
t:
	if e == 10 {
		g = k
		B = e
		C = n
		D = o
		E = p
		goto c
	}
	av = 0
	aw = base.B2i32(e&1 == av)
	if aw != av {
		Z = aw
		goto u
	}
	if !(e < 0) {
		w = int32(uint32(e) >> 1)
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 0 - e>>1
	w = -1
	goto a
v:
	bX = m.G1
	if bX == 2 {
		goto Y
	}
	A = e
Z:
	b4 = m.G1
	b5 = m.G1
	if b5 == 2 {
		goto aa
	}
	ax = 0
ab:
	if base.B2i32(b4 == 0)|base.B2i32(ax == 0) != 0 {
		goto ac
	}
	az = A
ad:
	ce = m.G1
	if ce == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = 1
	cp = m.G1
	if cp == aC {
		I = Z
		J = j
		K = l
		L = e
		N = n
		O = o
		P = p
		Q = aC
		goto b
	}
	aa = aB
	goto w
Y:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	A = b3
	goto Z
af:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ay
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aA
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = A
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + aA
	aB = 0
	goto f
aa:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ax = cb
	goto ab
ac:
	ay = 0
	m.StepsLeft = c - 1
	cc = Fn5926(m, A, ay)
	a = m.M
	c = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto af
	}
	az = cc
	goto ad
ae:
	aB = az
	goto f
x:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	aE = 8
	cs = *(*int32)(unsafe.Add(a, uint32(V+aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	ct = *(*int32)(unsafe.Add(a, uint32(g+aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ct
	aF = *(*int32)(unsafe.Add(a, uint32(g+128)))
	F = base.B2i32(aF == 2)
	G = aF
	goto y
z:
	aG = cu
	goto A
B:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(r == 2) != 0 {
		goto ag
	}
ah:
	c2 = m.G1
	if c2 == 0 {
		goto ai
	}
aj:
	goto C
ag:
	aH = 0
	cw = m.G1
	if cw == 2 {
		goto ak
	}
	H = b
	ac = G
	aI = aH
al:
	cE = m.G1
	if cE == 2 {
		goto am
	}
	aJ = aH
an:
	cL = m.G1
	if cL == 0 {
		goto ao
	}
	q = aI
ap:
	cN = m.G1
	aL = 0
	if base.B2i32(cN == aL)|base.B2i32(aJ == aL) != 0 {
		goto aq
	}
ar:
	cP = m.G1
	if cP == 0 {
		goto as
	}
g:
	c1 = m.G1
	if c1 == 1 {
		I = g
		J = F
		K = G
		L = B
		N = C
		O = D
		P = E
		Q = 2
		goto b
	}
	goto ah
ak:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	cC = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	H = cB
	ac = cC
	aI = cD
	goto al
at:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = H
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = q
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	goto g
am:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aJ = cK
	goto an
ao:
	cM = m.G0
	aK = cM - 16
	m.G0 = aK
	q = aK
	goto ap
aq:
	aM = 1
	m.StepsLeft = c - 1
	Fn8228(m, q, ac, aM)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == aM {
		goto at
	}
	goto ar
as:
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dh = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(H))) = dh
	cR = base.I32_div_s(cQ, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_s(cR)
	m.G0 = q + 16
	goto g
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b
	goto aj
D:
	ae = F
	goto E
F:
	m.StepsLeft = c - 1
	c5 = Fn8102(m, g, 3021, ae, 2)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		I = g
		J = ae
		K = G
		L = B
		N = C
		O = D
		P = E
		Q = 3
		goto b
	}
	aN = c5
	goto G
H:
	m.G0 = b + 48
	m.StepsLeft = c
	return w
}
func Fn5328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aQ, aR, aS, aT, aU, c, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, h, d, K, i, q, L, aj, ak, al, am, a5, a6, a7, a8, a9 int32
	var ba, bb, k, bc, bd, N, an, O, be, P, f, ao, l, bf, ap, aq int32
	var ar, r, n, s, as, at, bg, Q, t, bh, au, av, bi, bj, bk, bl int32
	var bm, u, bn, bo, bp, bq, R, S, o, aw, br, bs, bt, bu, bv, bw int32
	var bx, ax, by, bz, T, U, bA, ay, bB, bC, az, bD, bE, bF, bG, bH int32
	var bI, bJ, v, bK, bL, bM, aA, bN, aB, aC, g, V, bO, w, bP, W int32
	var X, p, x, bQ, aD, bR, bS, bT, bU, bV, y, bW, bX, bY, bZ, Y int32
	var Z, z, aE, b0, b1, b2, b3, b4, b5, b6, aF, b7, b8, aa, ab, b9 int32
	var aG, ca, cb, cc, cd, ce, cf, cg, ch, ci, A, cj, ck, cl, aH, cm int32
	var cn, ac, ad, co, cp, cq, aI, B, cr, C, aJ, aK, aL, cs, ct, aM int32
	var cu, cv, cw, cx, cy, D, cz, cA, cB, cC, ae, af, E, aN, cD, cE int32
	var cF, cG, cH, cI, cJ, aO, cK, cL, ag, ah, cM, aP, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, F, cW, cX, cY, cZ, c0, ai, c1, c2, G, H int32
	var I, J, c3, c4, c5, c6, c7, c8, e, c9, da, db int32
	_, _, _ = ca, cp, cN
	j = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	h = l0
	d = l1
	K = l2
	i = l3
	q = l4
	L = l5
	aj = j
	ak = j
	al = j
	am = j
g:
	a5 = m.G1
	if a5 == 2 {
		goto h
	}
	k = j
i:
	bc = m.G1
	if bc == 0 {
		goto j
	}
	P = aj
	f = ak
	ao = al
	l = am
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	aq = K
	ar = L
m:
	r = aq
	n = q
	s = ar
	as = P
	at = ao
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if bg == 0 {
		goto o
	}
	Q = as
	t = at
p:
	bh = m.G1
	au = 0
	if base.B2i32(bh == au)|base.B2i32(k == au) != 0 {
		goto q
	}
	aB = s
r:
	aC = aB
	g = Q
	V = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO != 0 {
		goto t
	}
	w = base.B2i32(uint32(i) <= uint32(n+g))
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	p = w
	x = V
w:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
y:
	cn = m.G1
	if cn == 0 {
		aI = p
		B = x
		goto z
	}
	ac = p
	ad = x
A:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
C:
	aI = ac
	B = ad
z:
	cr = m.G1
	if cr == 0 {
		goto D
	}
	aK = aI
	aL = g
E:
	cs = m.G1
	if cs == 0 {
		goto F
	}
G:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
I:
	c0 = m.G1
	if c0 == 0 {
		goto J
	}
b:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 40
	aU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aV
	d = a4
	K = aW
	i = aX
	q = aY
	L = aZ
	aj = a0
	ak = a1
	al = a2
	am = a3
	goto g
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = J
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 40
	m.StepsLeft = b
	return 0
h:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	k = bb
	goto i
j:
	bd = m.G0
	N = bd - 48
	m.G0 = N
	an = (d + 16) & -16
	O = N - an
	m.G0 = O
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(d+O))) = uint8(be)
	P = base.B2i32(uint32(i) <= uint32(q))
	f = N
	ao = an
	l = O
	goto k
l:
	if P != 0 {
		goto b
	}
	if L != 0 {
		goto L
	}
	ap = 16987068
M:
	aq = K + q
	ar = ap
	goto m
L:
	ap = 16987069
	goto M
o:
	if d != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = n
	Q = 0
	t = f + 32
	goto p
N:
	base.MemoryFill(m, l, int32(0), d)
	goto O
q:
	av = 0
	bi = m.G1
	if bi == 2 {
		goto P
	}
	R = h
	S = s
	o = t
	aw = av
Q:
	br = m.G1
	if br == 2 {
		goto R
	}
	ax = av
S:
	by = m.G1
	if by == 0 {
		goto T
	}
	U = aw
U:
	bA = m.G1
	ay = 0
	if base.B2i32(bA == ay)|base.B2i32(ax == ay) != 0 {
		goto V
	}
	az = o
W:
	bD = m.G1
	if bD == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = m.G1
	if bN == 1 {
		G = s
		H = Q
		I = t
		J = 0
		goto a
	}
	aB = aA
	goto r
P:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 16
	bm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	R = bn
	S = bo
	o = bp
	aw = bq
	goto Q
Y:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = U
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	aA = 0
	goto c
R:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ax = bx
	goto S
T:
	bz = m.G0
	T = bz - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = o
	U = T
	goto U
V:
	m.StepsLeft = b - 1
	bB = Fn7440(m, R, S, o)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto Y
	}
	az = bB
	goto W
X:
	m.G0 = U + 16
	aA = az
	goto c
t:
	w = aC
	goto u
v:
	if w != 0 {
		ac = w
		ad = V
		goto A
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r+g))))
	if uint32((W-32)&255) < 95 {
		goto Z
	}
	X = 46
aa:
	*(*uint8)(unsafe.Add(a, uint32(g+l))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	p = f + 16
	x = X
	goto w
Z:
	X = W
	goto aa
x:
	aD = 0
	bR = m.G1
	if bR == 2 {
		goto ab
	}
	Y = h
	Z = 16783013
	z = p
	aE = aD
ac:
	b0 = m.G1
	if b0 == 2 {
		goto ad
	}
	aF = aD
ae:
	b7 = m.G1
	if b7 == 0 {
		goto af
	}
	ab = aE
ag:
	b9 = m.G1
	aG = 0
	if base.B2i32(b9 == aG)|base.B2i32(aF == aG) != 0 {
		goto ah
	}
ai:
	cc = m.G1
	if cc == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = 1
	cm = m.G1
	if cm == aH {
		G = p
		H = g
		I = x
		J = aH
		goto a
	}
	goto y
ab:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	bX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Y = bW
	Z = bX
	z = bY
	aE = bZ
	goto ac
ak:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ab
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	goto d
ad:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aF = b6
	goto ae
af:
	b8 = m.G0
	aa = b8 - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = z
	ab = aa
	goto ag
ah:
	m.StepsLeft = b - 1
	ca = Fn7440(m, Y, Z, z)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto ak
	}
	goto ai
aj:
	m.G0 = ab + 16
	goto d
B:
	m.StepsLeft = b - 1
	cp = Fn7565(m, h, 16994223, 3)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		G = ac
		H = g
		I = ad
		J = 2
		goto a
	}
	goto C
D:
	C = g + 1
	aJ = base.B2i32(C != d)
	if C != d {
		aC = aJ
		g = C
		V = B
		goto s
	}
	aK = aJ
	aL = C
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	goto G
H:
	aM = 0
	cu = m.G1
	if cu == 2 {
		goto al
	}
	ae = h
	af = 16819664
	E = f
	aN = aM
am:
	cD = m.G1
	if cD == 2 {
		goto an
	}
	aO = aM
ao:
	cK = m.G1
	if cK == 0 {
		goto ap
	}
	ah = aN
aq:
	cM = m.G1
	aP = 0
	if base.B2i32(cM == aP)|base.B2i32(aO == aP) != 0 {
		goto ar
	}
as:
	cP = m.G1
	if cP == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cZ = m.G1
	if cZ == 1 {
		G = aK
		H = aL
		I = B
		J = 3
		goto a
	}
	goto I
al:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	cA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ae = cz
	af = cA
	E = cB
	aN = cC
	goto am
au:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ah
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	goto e
an:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aO = cJ
	goto ao
ap:
	cL = m.G0
	ag = cL - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = E
	ah = ag
	goto aq
ar:
	m.StepsLeft = b - 1
	cN = Fn7440(m, ae, af, E)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto au
	}
	goto as
at:
	m.G0 = ah + 16
	goto e
J:
	ai = d + n
	c1 = base.B2i32(uint32(ai) < uint32(i))
	if uint32(ai) < uint32(i) {
		r = d + r
		n = ai
		s = 16987068
		as = c1
		at = B
		goto n
	}
	goto b
K:
	m.G0 = f + 48
	m.StepsLeft = b
	return h
}
func Fn5500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aH, aI, aJ, aK, aL, c, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var n, h, i, f, F, aa, ab, G, t, aV, aW, aX, aY, aZ, a0, a1 int32
	var u, a2, a3, H, a4, v, w, d, a5, ac, ad, I, a6, a7, a8, a9 int32
	var ba, J, bb, bc, K, ae, bd, be, bf, bg, bh, bi, bj, L, bk, bl int32
	var af, g, ag, bm, bn, bo, ah, bp, bq, br, bs, ai, bt, bu, aj, bv int32
	var bw, bx, by, bz, bA, N, bB, bC, bD, ak, bE, x, bF, al, bG, bH int32
	var am, y, O, bI, bJ, an, bK, j, bL, ao, P, bM, ap, bN, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, Q, aA, z, A, aB, aC, bO, aD int32
	var aE, o, B, C, bP, bQ, bR, k, bS, R, p, D, bT, bU, bV, E int32
	var q, bW, r, s, bX, S, T, U, V, W, X, Y, bY, bZ, b0, b1 int32
	var b2, b3, e, b4, b5, b6 int32
	var b7, aF, aG, Z int64
	l = 0
	aH = m.G1
	if aH == 2 {
		goto f
	}
	n = l0
	h = l1
	i = l2
	f = l3
	F = l4
	aa = l
	ab = l
	G = l
	t = l
g:
	aV = m.G1
	if aV == 2 {
		goto h
	}
	u = l
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	v = F
	w = aa
	d = ab
k:
	a5 = m.G1
	ac = 0
	if base.B2i32(a5 == ac)|base.B2i32(u == ac) != 0 {
		goto l
	}
	x = w
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	y = v
	O = G
o:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(u == 1) != 0 {
		goto p
	}
	j = y
q:
	bL = m.G1
	if bL == 0 {
		goto r
	}
	aw = i
	ax = f
	ay = j
	az = x
	Q = O
s:
	aA = aw
	z = ax
	A = ay
	aB = az
	aC = t
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO == 0 {
		goto u
	}
	o = aA
	B = aB
	C = aC
v:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	p = o
	D = B
x:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(u == 2) != 0 {
		goto y
	}
z:
	bV = m.G1
	if bV == 0 {
		r = p
		s = D
		goto a
	}
	E = p
	q = D
c:
	bW = m.G1
	if bW == 0 {
		goto A
	}
	r = E
	s = q
a:
	bX = m.G1
	if bX == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 36
	aL = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = aM
	h = aU
	i = aN
	f = aO
	F = aP
	aa = aQ
	ab = aR
	G = aS
	t = aT
	goto g
b:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Y
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = X
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 36
	m.StepsLeft = b
	return 0
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	u = a1
	goto i
j:
	a3 = m.G0
	H = a3 - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	a4 = *(*int32)(unsafe.Add(a, _consts[45]))
	v = 0
	w = a4
	d = H
	goto k
l:
	ad = 4
	I = 0
	a6 = m.G1
	if a6 == 2 {
		goto C
	}
	K = w
	ae = I
	aF = 0
D:
	bd = m.G1
	if bd == 2 {
		goto E
	}
	L = I
F:
	bk = m.G1
	if bk == 0 {
		goto G
	}
	g = ae
	ag = I
	Z = aF
H:
	bm = m.G1
	if bm == 0 {
		goto I
	}
J:
	bo = m.G1
	ah = 0
	if base.B2i32(bo == ah)|base.B2i32(L == ah) != 0 {
		goto K
	}
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
N:
	br = m.G1
	if br == 0 {
		goto O
	}
P:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(L == 1) != 0 {
		goto Q
	}
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = m.G1
	if bE == 1 {
		S = i
		T = f
		U = v
		V = w
		W = G
		X = t
		Y = 0
		goto b
	}
	x = ak
	goto m
C:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	b7 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = bb
	ae = bc
	aF = b7
	goto D
e:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aj
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(N))) = K
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = Z
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	ak = 0
	goto d
E:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	L = bj
	goto F
G:
	bl = m.G0
	af = bl - 16
	m.G0 = af
	aG = base.I64_extend_i32_u(ad) * base.I64_extend_i32_u(f)
	g = af
	ag = base.B2i32(int64(uint64(aG)>>32) == 0)
	Z = aG
	goto H
I:
	if ag != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	bn = Fn4450(m)
	a = m.M
	b = m.StepsLeft
	if bn != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	goto J
K:
	m.StepsLeft = b - 1
	Fn4451(m, K, 16784172, g)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		aj = 0
		goto e
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.G0 = g + 16
	ak = base.I32_wrap_i64(Z)
	goto d
Q:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bt = m.G1
	if bt == ai {
		aj = ai
		goto e
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	bG = base.B2i32(al&16 == 0)
	if al&16 == 0 {
		goto T
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n+8)))
	am = bH
U:
	y = am + 44
	O = bG
	goto o
T:
	am = v
	goto U
p:
	m.StepsLeft = b - 1
	bJ = Fn5418(m, y, x)
	a = m.M
	b = m.StepsLeft
	an = 1
	bK = m.G1
	if bK == an {
		S = i
		T = f
		U = y
		V = x
		W = O
		X = t
		Y = an
		goto b
	}
	j = bJ
	goto q
r:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao + P
	bM = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap + P
	bN = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(j+P))) = bN
	aq = base.B2i32(f == 2)
	if aq == 0 {
		goto V
	}
	at = aq
W:
	au = h + 24
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	*(*int32)(unsafe.Add(a, uint32(h+16))) = f
	*(*int32)(unsafe.Add(a, uint32(h+12))) = i
	av = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[46]))))
	aw = av
	ax = 0
	ay = av + 17974528
	az = at
	Q = au
	goto s
V:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar + 4
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = as
	at = as
	goto W
u:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aE = aD - 67
	o = aE
	B = aD
	C = base.B2i32(19 < uint32(aE))
	goto v
w:
	if C != 0 {
		E = o
		q = B
		goto c
	}
	bQ = base.B2i32(int32(1)<<(uint(o)%32)&589857 == 0)
	if int32(1)<<(uint(o)%32)&589857 == 0 {
		E = bQ
		q = B
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = *(*int32)(unsafe.Add(a, uint32(z+bR)))
	bS = base.B2i32(k == 0)
	if k == 0 {
		r = k
		s = bS
		goto a
	}
	R = k & 3
	if R != 0 {
		r = k
		s = R
		goto a
	}
	p = k
	D = R
	goto x
y:
	m.StepsLeft = b - 1
	Fn4467(m, n, p)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		S = p
		T = z
		U = A
		V = D
		W = Q
		X = C
		Y = 2
		goto b
	}
	goto z
A:
	if q != 0 {
		r = E
		s = q
		goto a
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return h
B:
	aA = r
	z = z + 4
	A = A + 1
	aB = s
	aC = C
	goto t
}
func Fn5539(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bE, bF, bG, bH, bI, k, bJ, bK, bL, bM, bN, bO, W, c, aM int32
	var p, aN, aO, bP, bQ, bR, bS, bT, bU, bV, q, bW, bX, X, r, B int32
	var s, bY, bZ, t, C, b0, aP, u, b1, b2, b3, b4, b5, f, b6, b7 int32
	var b8, b9, ca, cb, cc, Y, v, Z, aQ, aR, D, E, cd, ce, cf, cg int32
	var ch, ci, cj, F, ck, cl, aS, G, H, cm, cn, I, co, aT, aU, cp int32
	var cq, w, cr, aV, J, cs, aW, ct, aX, cu, l, cv, aY, cw, aZ, aa int32
	var ab, cx, cy, cz, ac, cA, ad, ae, af, ag, ah, cB, cC, cD, cE, cF int32
	var cG, g, cH, cI, cJ, a0, cK, ai, cL, aj, a1, cM, x, ak, a2, a3 int32
	var a4, a5, a6, a7, y, cN, h, al, am, cO, an, ao, ap, aq, cP, a8 int32
	var a9, ar, as, cQ, at, au, av, cR, ba, cS, cT, cU, cV, cW, bb, cX int32
	var cY, aw, bc, cZ, c0, c1, c2, c3, c4, c5, bd, c6, c7, K, c8, ax int32
	var ay, c9, be, da, db, dc, dd, de, df, dg, dh, bf, di, dj, dk, bg int32
	var dl, dm, L, d, z, dn, bh, A, do, dp, dq, dr, ds, N, dt, du int32
	var dv, dw, i, bi, bj, az, dx, dy, dz, dA, dB, dC, dD, O, dE, dF int32
	var bk, dG, aA, e, bl, dH, bm, aB, aC, dI, aD, dJ, bn, dK, dL, P int32
	var dM, dN, bo, dO, aE, dP, bp, bq, dQ, dR, dS, aF, aG, aH, dT, dU int32
	var dV, dW, dX, dY, Q, dZ, d0, d1, br, d2, n, d3, bs, aI, d4, bt int32
	var bu, bv, d5, d6, bw, d7, d8, d9, ea, eb, bx, ec, ed, aJ, by, ee int32
	var ef, eg, eh, ei, ej, ek, bz, el, em, R, en, aK, aL, eo, bA, ep int32
	var eq, er, es, et, eu, ev, ew, bB, ex, ey, ez, eA, eB, S, T, U int32
	var V, eC, eD, eE, eF, eG, eH, o, eI, eJ, eK int32
	var bC, bD int64
	j = 0
	bE = m.G1
	if bE == 2 {
		goto j
	}
	W = l0
	c = l1
	aM = j
	p = j
	aN = j
	aO = j
k:
	bP = m.G1
	if bP == 2 {
		goto l
	}
	q = j
m:
	bW = m.G1
	if bW == 0 {
		goto n
	}
	r = aM
	B = aN
	s = aO
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	t = r
	C = B
q:
	b0 = m.G1
	aP = 0
	if base.B2i32(b0 == aP)|base.B2i32(q == aP) != 0 {
		goto r
	}
	ai = C
s:
	cL = m.G1
	if cL == 0 {
		a6 = t
		a7 = p
		y = ai
		goto t
	}
	aj = t
	a1 = ai
u:
	cM = m.G1
	if cM == 0 {
		goto v
	}
	a3 = aj
	a4 = p
	a5 = a1
w:
	a6 = a3
	a7 = a4
	y = a5
t:
	cN = m.G1
	if cN == 0 {
		goto x
	}
	at = a6
	au = a7
	av = y
y:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(q == 1) != 0 {
		goto z
	}
A:
	dm = m.G1
	if dm == 0 {
		goto B
	}
	L = at
	d = au
	z = av
d:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(q == 2) != 0 {
		goto C
	}
	n = L
D:
	d3 = m.G1
	if d3 == 0 {
		goto E
	}
F:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(q == 3) != 0 {
		goto G
	}
H:
	eB = m.G1
	if eB == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 24
	bI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = bJ
	c = bO
	aM = bK
	p = bL
	aN = bM
	aO = bN
	goto k
a:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = V
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = s
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 24
	m.StepsLeft = b
	return 0
l:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	q = bV
	goto m
n:
	bX = m.G0
	X = bX - 16
	m.G0 = X
	r = X
	B = base.B2i32(uint32(c) < 256)
	s = X
	goto o
p:
	if B != 0 {
		aj = r
		a1 = B
		goto u
	}
	bZ = base.B2i32(1073741824 <= uint32(c))
	if 1073741824 <= uint32(c) {
		at = r
		au = p
		av = bZ
		goto y
	}
	t = r + 12
	C = c << 2
	goto q
r:
	u = 0
	b1 = m.G1
	if b1 == 2 {
		goto J
	}
	Y = t
	v = C
	Z = 1
	aQ = u
	aR = u
	D = u
	E = u
K:
	cd = m.G1
	if cd == 2 {
		goto L
	}
	F = u
M:
	ck = m.G1
	if ck == 0 {
		goto N
	}
	G = aQ
	H = aR
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	I = Y
Q:
	co = m.G1
	aT = 0
	if base.B2i32(co == aT)|base.B2i32(F == aT) != 0 {
		goto R
	}
S:
	cq = m.G1
	if cq == 0 {
		goto T
	}
	w = I
U:
	cr = m.G1
	if cr == 0 {
		goto V
	}
	J = G
W:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(F == 1) != 0 {
		goto X
	}
	l = J
Y:
	cv = m.G1
	if cv == 0 {
		goto Z
	}
	aa = D
	ab = E
aa:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(F == 2) != 0 {
		goto ab
	}
	ac = w
ac:
	cA = m.G1
	if cA == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cK = m.G1
	if cK == 1 {
		S = t
		T = p
		U = C
		V = 0
		goto a
	}
	ai = a0
	goto s
J:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 28
	b5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = b6
	v = cc
	Z = b7
	aQ = b8
	aR = b9
	D = ca
	E = cb
	goto K
b:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = ah
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ag
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 28
	a0 = 0
	goto e
L:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	F = cj
	goto M
N:
	cl = m.G0
	aS = cl - 16
	m.G0 = aS
	G = base.B2i32(0 <= v)
	H = aS
	goto O
P:
	if G != 0 {
		w = Y
		goto U
	}
	cn = *(*int32)(unsafe.Add(a, _consts[12]))
	I = cn
	goto Q
R:
	aU = 0
	m.StepsLeft = b - 1
	Fn3993(m, I, 16966520, aU)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		ad = I
		ae = G
		af = D
		ag = E
		ah = aU
		goto b
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aV
	J = aV
	goto W
X:
	aW = 0
	m.StepsLeft = b - 1
	ct = Fn4459(m, J, aW, 32794, 1610612736, aW, 16)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cu = m.G1
	if cu == aX {
		ad = w
		ae = J
		af = D
		ag = E
		ah = aX
		goto b
	}
	l = ct
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	aY = l + 12
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(cw)
	aZ = l + 4
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	aa = aY
	ab = aZ
	goto aa
ab:
	m.StepsLeft = b - 1
	cy = Fn4592(m, v)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		ad = w
		ae = l
		af = aa
		ag = ab
		ah = 2
		goto b
	}
	ac = cy
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = v
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(Z)
	m.G0 = H + 16
	a0 = ac
	goto e
v:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = x
	ak = aj - (c<<2+15)&-16
	m.G0 = ak
	a2 = base.B2i32(c == x)
	if c == x {
		L = a2
		d = x
		z = ak
		goto d
	}
	a3 = a2
	a4 = x
	a5 = ak
	goto w
x:
	h = 0
	al = j
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(al<<2+W)))
	if am&1 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	cO = Fn7945(m, am)
	a = m.M
	b = m.StepsLeft
	an = cO
ag:
	ao = 0
	if h <= ao {
		a9 = ao
		goto f
	}
	ap = y
	aq = ao
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if an == cP {
		a9 = aq
		goto f
	}
	a8 = aq + 1
	if a8 != h {
		ap = ap + 4
		aq = a8
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(y+h<<2))) = an
	ar = h + 1
aj:
	as = al + 1
	cQ = base.B2i32(as != c)
	if as != c {
		h = ar
		al = as
		goto ae
	}
	L = cQ
	d = ar
	z = y
	goto d
af:
	an = am<<8 | 14
	goto ag
f:
	if h != a9 {
		ar = h
		goto aj
	}
	goto ai
z:
	ba = 0
	cS = m.G1
	if cS == 2 {
		goto ak
	}
	aw = c
	bc = ba
al:
	cZ = m.G1
	if cZ == 2 {
		goto am
	}
	bd = ba
an:
	c6 = m.G1
	if c6 == 0 {
		goto ao
	}
	ax = aw
	ay = bc
ap:
	c9 = m.G1
	be = 0
	if base.B2i32(c9 == be)|base.B2i32(bd == be) != 0 {
		goto aq
	}
ar:
	db = m.G1
	if db == 0 {
		goto as
	}
at:
	bg = 1
	dl = m.G1
	if dl == bg {
		S = at
		T = au
		U = av
		V = bg
		goto a
	}
	goto A
ak:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(bb)))
	cY = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	aw = cX
	bc = cY
	goto al
au:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ax
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = ay
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	goto at
am:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bd = c5
	goto an
ao:
	c7 = m.G0
	K = c7 - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K))) = aw
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 4
	c8 = *(*int32)(unsafe.Add(a, _consts[12]))
	ax = c8
	ay = K
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3993(m, ax, 16959708, ay)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto au
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bh = 8
	A = 0
	do = m.G1
	if do == 2 {
		goto av
	}
	i = 4
	bi = A
	bj = A
	az = A
aw:
	dx = m.G1
	if dx == 2 {
		goto ax
	}
	O = A
ay:
	dE = m.G1
	if dE == 0 {
		goto az
	}
	aA = bi
	e = bj
	bl = A
	bD = 0
aA:
	dH = m.G1
	if dH == 0 {
		goto aB
	}
	aD = az
aC:
	dJ = m.G1
	bn = 0
	if base.B2i32(dJ == bn)|base.B2i32(O == bn) != 0 {
		goto aD
	}
aE:
	dL = m.G1
	if dL == 0 {
		goto aF
	}
	P = aD
aG:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(O == 1) != 0 {
		goto aH
	}
	aE = i
aI:
	dP = m.G1
	if dP == 0 {
		goto aJ
	}
	bp = aE
	bq = P
aK:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(O == 2) != 0 {
		goto aL
	}
aM:
	dS = m.G1
	if dS == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d2 = m.G1
	if d2 == 1 {
		S = L
		T = d
		U = z
		V = 2
		goto a
	}
	n = br
	goto D
av:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(N)))
	du = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(N)+12))
	i = dt
	bi = dw
	bj = du
	az = dv
	goto aw
c:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = aH
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aA
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 16
	br = 0
	goto g
ax:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	O = dD
	goto ay
az:
	dF = m.G0
	bk = dF - 16
	m.G0 = bk
	bC = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(i)
	dG = *(*int32)(unsafe.Add(a, _consts[12]))
	aA = dG
	e = bk
	bl = base.I32_wrap_i64(int64(uint64(bC) >> 32))
	bD = bC
	goto aA
aB:
	if bl == 0 {
		goto aO
	}
	aC = az
aP:
	m.StepsLeft = b - 1
	dI = Fn4450(m)
	a = m.M
	b = m.StepsLeft
	if dI != 0 {
		bp = i
		bq = aC
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	aD = aC
	goto aC
aO:
	bm = base.I32_wrap_i64(bD)
	aB = bm + bh
	if uint32(bm) <= uint32(aB) {
		P = aB
		goto aG
	}
	aC = aB
	goto aP
aD:
	m.StepsLeft = b - 1
	Fn4451(m, aA, 16784132, e)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		aF = i
		aG = aD
		aH = 0
		goto c
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	dN = Fn4592(m, P)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dO = m.G1
	if dO == bo {
		aF = i
		aG = P
		aH = bo
		goto c
	}
	aE = dN
	goto aI
aJ:
	m.G0 = e + 16
	br = aE
	goto g
aL:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		aF = bp
		aG = bq
		aH = 2
		goto c
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 0
	if !(uint32(d) < 1073741824) {
		goto F
	}
	if d == 0 {
		goto h
	}
	bs = d << 2
	if bs == 0 {
		goto h
	}
	base.MemoryCopy(m, n+8, z, bs)
h:
	aI = s + 12
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if d4 == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aI)))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(aI))) = bu
	if bt == bu {
		goto i
	}
	bv = bt + 4
	d5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(bv))) = 0
	m.StepsLeft = b - 1
	Fn4615(m, d5)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = s + 16
	m.StepsLeft = b
	return n
G:
	bw = 0
	d7 = m.G1
	if d7 == 2 {
		goto aQ
	}
	aJ = 4
	by = bw
aR:
	ee = m.G1
	if ee == 2 {
		goto aS
	}
	bz = bw
aT:
	el = m.G1
	if el == 0 {
		goto aU
	}
	aK = aJ
	aL = by
aV:
	eo = m.G1
	bA = 0
	if base.B2i32(eo == bA)|base.B2i32(bz == bA) != 0 {
		goto aW
	}
aX:
	eq = m.G1
	if eq == 0 {
		goto aY
	}
aZ:
	eA = m.G1
	if eA == 1 {
		S = n
		T = d
		U = z
		V = 3
		goto a
	}
	goto H
aQ:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 8
	eb = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(bx)))
	ed = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	aJ = ec
	by = ed
	goto aR
a0:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aK
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aL
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 8
	goto aZ
aS:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bz = ek
	goto aT
aU:
	em = m.G0
	R = em - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R))) = aJ
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = d
	en = *(*int32)(unsafe.Add(a, _consts[12]))
	aK = en
	aL = R
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn3993(m, aK, 16959708, aL)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto a0
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5569(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, as, at, au, av, aw, i, ax, ay, az, aA, aB, aC, h, n, P int32
	var Q, R, E, aD, aE, aF, aG, aH, aI, aJ, j, aK, aL, S, T, aM int32
	var F, c, e, aN, U, G, aO, aP, aQ, aR, aS, V, aT, aU, o, W int32
	var aV, aW, aX, aY, aZ, a0, a1, X, a2, Y, Z, x, a3, H, aa, a4 int32
	var a5, ab, a6, y, a7, ac, ad, a8, a9, ae, ba, bb, bc, bd, be, bf int32
	var bg, bh, af, bi, bj, bk, ag, bl, p, bm, bn, ah, bo, z, f, bp int32
	var bq, ai, br, I, bs, J, bt, aj, bu, A, bv, bw, bx, ak, d, al int32
	var by, am, bz, bA, B, C, D, bB, an, bC, bD, ao, bE, ap, aq, ar int32
	var q, g, K, bF, bG, bH, L, N, O, bI, bJ, bK, bL, r, s, t int32
	var u, v, w, bM, bN, bO, bP, bQ, bR, k, bS, bT, bU int32
	_ = bJ
	l = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	h = l0
	n = l1
	P = l
	Q = l
	R = l
	E = l
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	j = l
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	F = P
	c = Q
	e = R
j:
	aN = m.G1
	U = 0
	if base.B2i32(aN == U)|base.B2i32(j == U) != 0 {
		goto k
	}
	p = F
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	z = n
	f = E
n:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	I = z
p:
	bs = m.G1
	if bs != 0 {
		goto q
	}
	J = base.B2i32(I == 0)
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	A = J
t:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	ak = e
v:
	d = A
	al = ak
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	B = h
	C = p
	D = al
y:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
	ao = B
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	L = ao
	N = d
	O = C
C:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
E:
	bL = m.G1
	if bL == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 24
	aw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = ax
	n = aC
	P = ay
	Q = az
	R = aA
	E = aB
	goto f
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = w
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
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
	j = aJ
	goto h
i:
	aL = m.G0
	S = aL - 16
	m.G0 = S
	T = n + 12
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	F = T
	c = S
	e = aM
	goto j
k:
	G = 0
	aO = m.G1
	if aO == 2 {
		goto H
	}
	o = n
	W = G
I:
	aV = m.G1
	if aV == 2 {
		goto J
	}
	X = G
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	Z = G
	x = W
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
	y = o
O:
	a7 = m.G1
	ac = 0
	if base.B2i32(a7 == ac)|base.B2i32(X == ac) != 0 {
		goto P
	}
Q:
	a9 = m.G1
	if a9 == 0 {
		goto R
	}
	ae = y
S:
	ba = m.G1
	if ba == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		r = h
		s = n
		t = F
		u = e
		v = E
		w = 0
		goto a
	}
	p = ag
	goto l
H:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 8
	aS = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	aU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	o = aT
	W = aU
	goto I
U:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ad
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(af))) = y
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = x
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	ag = 0
	goto c
J:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	X = a1
	goto K
L:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = base.B2i32(Y&131072 == 0)
	x = Y
	goto M
N:
	if Z != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if H == 0 {
		goto d
	}
	aa = H + 16
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if a4&32 != 0 {
		goto V
	}
	ab = aa
W:
	if ab != 0 {
		ae = o
		goto S
	}
d:
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	y = a6
	goto O
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = a5
	goto W
P:
	ad = 0
	m.StepsLeft = b - 1
	Fn3993(m, y, 16832559, ad)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto U
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bb = *(*int32)(unsafe.Add(a, uint32(ae+72)))
	ag = bb&7 | (int32(uint32(x)>>13)&32 | int32(uint32(x)>>12)&16)
	goto c
m:
	bn = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ah = 4
	bo = *(*int32)(unsafe.Add(a, uint32(bn+ah)))
	z = c + ah
	f = bo
	goto n
o:
	m.StepsLeft = b - 1
	bq = Fn7464(m, f, e, z)
	a = m.M
	b = m.StepsLeft
	ai = 1
	br = m.G1
	if br == ai {
		r = h
		s = z
		t = p
		u = e
		v = f
		w = ai
		goto a
	}
	I = bq
	goto p
q:
	J = I
	goto r
s:
	if J == 0 {
		goto X
	}
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(f+12)))
	A = bu
	goto t
X:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 <= aj {
		d = aj
		al = e
		goto w
	}
	goto Y
u:
	m.StepsLeft = b - 1
	bw = Fn7467(m, f, e, A)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		r = h
		s = A
		t = p
		u = e
		v = f
		w = 2
		goto a
	}
	ak = bw
	goto v
x:
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(p)
	am = h + 12
	bz = *(*int32)(unsafe.Add(a, uint32(am)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	B = bA
	C = c + 10
	D = am
	goto y
z:
	an = 1
	m.StepsLeft = b - 1
	bC = Fn7565(m, B, C, an)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == an {
		r = B
		s = d
		t = C
		u = D
		v = f
		w = 3
		goto a
	}
	ao = bC
	goto A
B:
	if uint32(d) < 128 {
		q = d
		g = 0
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(d)
	ap = int32(uint32(d) >> 8)
	if uint32(d) < 16384 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(ap)
	aq = int32(uint32(d) >> 16)
	if uint32(d) < 2097152 {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(aq)
	ar = int32(uint32(d) >> 24)
	if uint32(d) < 268435456 {
		goto ab
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ar)
	q = 0
	g = 4
b:
	K = 1
	bF = (q<<(uint(K)%32) | K) << (uint(g) % 32)
	*(*uint8)(unsafe.Add(a, uint32(c-g+15))) = uint8(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	L = g + K
	N = bH
	O = c + (g ^ -1) + 16
	goto C
Z:
	q = ap
	g = 1
	goto b
aa:
	q = aq
	g = 2
	goto b
ab:
	q = ar
	g = 3
	goto b
D:
	m.StepsLeft = b - 1
	bJ = Fn7565(m, N, O, L)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		r = L
		s = N
		t = O
		u = D
		v = f
		w = 4
		goto a
	}
	goto E
F:
	m.G0 = c + 16
	goto G
}
func Fn5576(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ai, aj, ak, al, am, h, an, ao, ap, aq, ar, as, c, i, L int32
	var N, O, P, at, au, av, aw, ax, ay, az, g, aA, aB, C, Q, aC int32
	var R, aD, aE, t, e, d, u, aF, S, aG, aH, D, aI, E, aJ, T int32
	var aK, v, aL, aM, U, aN, V, F, W, aO, X, aP, aQ, aR, w, f int32
	var j, aS, aT, aU, G, aV, H, aW, Y, aX, x, aY, aZ, a0, Z, I int32
	var aa, a1, ab, ac, a2, ad, a3, ae, s, y, z, A, a4, B, a5, a6 int32
	var a7, af, a8, a9, ba, ag, J, ah, bb, K, bc, bd, be, bf, k, l int32
	var n, o, p, bg, bh, bi, bj, bk, bl, q, bm, bn, bo int32
	_ = bd
	r = 0
	ai = m.G1
	if ai == 2 {
		goto b
	}
	c = l0
	i = l1
	L = r
	N = r
	O = r
	P = r
c:
	at = m.G1
	if at == 2 {
		goto d
	}
	g = r
e:
	aA = m.G1
	if aA == 0 {
		goto f
	}
	t = L
	e = N
	d = O
	u = P
g:
	aF = m.G1
	S = 0
	if base.B2i32(aF == S)|base.B2i32(g == S) != 0 {
		goto h
	}
	D = t
i:
	aI = m.G1
	if aI != 0 {
		goto j
	}
	E = base.B2i32(D == 0)
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	v = E
m:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
	V = e
o:
	F = v
	W = V
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	w = i
	f = F
	j = W
r:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	G = w
t:
	aV = m.G1
	if aV != 0 {
		goto u
	}
	H = base.B2i32(G == 0)
v:
	aW = m.G1
	if aW == 0 {
		goto w
	}
	x = H
x:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	Z = f
z:
	I = x
	aa = Z
A:
	a1 = m.G1
	if a1 == 0 {
		goto B
	}
	s = c
	y = I
	z = aa
	A = j
C:
	a4 = m.G1
	if a4 == 0 {
		goto D
	}
	B = z
E:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	af = s
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
	ag = af
I:
	J = ag
	ah = B
J:
	bb = m.G1
	if bb != 0 {
		goto K
	}
	K = d + 4
L:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
N:
	bf = m.G1
	if bf == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
b:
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
	i = as
	L = ao
	N = ap
	O = aq
	P = ar
	goto c
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = p
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = u
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 24
	m.StepsLeft = b
	return
d:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	g = az
	goto e
f:
	aB = m.G0
	C = aB - 16
	m.G0 = C
	Q = 12
	aC = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	R = 4
	aD = *(*int32)(unsafe.Add(a, uint32(aC+R)))
	aE = *(*int32)(unsafe.Add(a, uint32(i+Q)))
	t = C + R
	e = aD
	d = C
	u = aE
	goto g
h:
	m.StepsLeft = b - 1
	aG = Fn7464(m, e, u, t)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		k = c
		l = i
		n = t
		o = e
		p = 0
		goto a
	}
	D = aG
	goto i
j:
	E = D
	goto k
l:
	if E == 0 {
		goto Q
	}
R:
	aK = *(*int32)(unsafe.Add(a, uint32(e+12)))
	v = aK
	goto m
Q:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 <= T {
		F = T
		W = e
		goto p
	}
	goto R
n:
	m.StepsLeft = b - 1
	aM = Fn7467(m, e, u, v)
	a = m.M
	b = m.StepsLeft
	U = 1
	aN = m.G1
	if aN == U {
		k = c
		l = i
		n = v
		o = e
		p = U
		goto a
	}
	V = aM
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	X = 12
	aP = *(*int32)(unsafe.Add(a, uint32(c+X)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(i+16)))
	w = d + X
	f = aQ
	j = aR
	goto r
s:
	m.StepsLeft = b - 1
	aT = Fn7464(m, f, j, w)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		k = c
		l = w
		n = f
		o = j
		p = 2
		goto a
	}
	G = aT
	goto t
u:
	H = G
	goto v
w:
	if H == 0 {
		goto S
	}
T:
	aX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	x = aX
	goto x
S:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 <= Y {
		I = Y
		aa = f
		goto A
	}
	goto T
y:
	m.StepsLeft = b - 1
	aZ = Fn7467(m, f, j, x)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		k = c
		l = x
		n = f
		o = j
		p = 3
		goto a
	}
	Z = aZ
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	ab = 12
	ac = c + ab
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad+ab)))
	ae = a3 & 3
	s = ad
	y = ac
	z = ae
	A = base.B2i32(ae == 0)
	goto C
D:
	if A != 0 {
		J = s
		ah = z
		goto J
	}
	B = 4 - z
	goto E
F:
	m.StepsLeft = b - 1
	a6 = Fn7565(m, s, 17970007, B)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		k = s
		l = y
		n = B
		o = A
		p = 4
		goto a
	}
	af = a6
	goto G
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ag = ba
	goto I
K:
	K = y
	goto L
M:
	m.StepsLeft = b - 1
	bd = Fn7565(m, J, K, 8)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		k = J
		l = K
		n = ah
		o = A
		p = 5
		goto a
	}
	goto N
O:
	m.G0 = d + 16
	goto P
}
func Fn5585(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aw, ax, ay, az, aA, j, aB, aC, aD, aE, aF, f, c, g, O int32
	var P, aG, aH, aI, aJ, aK, aL, aM, q, aN, Q, R, S, T, U, h int32
	var d, V, r, W, X, aO, k, v, aP, Y, aQ, Z, aa, ab, w, x int32
	var ac, ad, ae, af, ag, ah, y, ai, aR, aj, ak, al, i, z, am, s int32
	var t, l, aS, n, aT, an, aU, aV, o, aW, ao, ap, aX, aY, aq, A int32
	var u, aZ, a0, ar, a1, B, a2, as, at, au, av, a3, C, D, E, F int32
	var a4, a5, G, a6, a7, a8, H, I, J, K, L, N, a9, ba, bb, bc int32
	var bd, be, p, bf, bg, bh int32
	e = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	f = l0
	c = l1
	g = l2
	O = e
	P = e
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	q = e
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	h = O
	d = P
	V = e
	r = e
	W = e
	X = e
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	s = g
	t = h
	l = d
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	n = s
m:
	aT = m.G1
	an = 0
	if base.B2i32(aT == an)|base.B2i32(q == an) != 0 {
		goto n
	}
	o = t
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	A = c
	u = l
q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	B = A
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
u:
	as = B
	at = n
	au = o
	av = u
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	C = as
	D = at
	E = au
	F = av
b:
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
	G = f
y:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	m.StepsLeft = b
	return
d:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	f = aB
	c = aC
	g = aD
	O = aF
	P = aE
	goto e
a:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = N
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = K
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	m.StepsLeft = b
	return
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	q = aM
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = Q + S
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	h = R
	d = U
	V = U & 1
	r = Q
	W = S
	X = T
	goto i
j:
	if V == 0 {
		goto C
	}
	Y = r + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(aQ) < uint32(Y) {
		C = c
		D = g
		E = h
		F = d
		goto b
	}
	i = int32(uint32(d) >> 1)
	z = Y
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	am = int32(uint32(i) >> 2)
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i << 20 & 3145728
	s = base.B2i32(uint32(i) < 52)
	t = i
	l = am
	goto k
D:
	Z = k - 1
	aa = 3
	ab = Z & aa
	if uint32(k-2) < uint32(aa) {
		goto E
	}
	w = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = w + 4
	if x != Z&-4 {
		w = x
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x+X-3)))
	ad = 16711935
	ae = base.I32_rotr(ac&ad, int32(8)) | base.I32_rotr(ac, int32(24))&ad
	if ab == 0 {
		i = ae
		z = v
		goto c
	}
	af = ae
	ag = w + 5
G:
	ah = af
	y = W + (ag + r)
	ai = ab
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aj = aR | ah<<8
	ak = 1
	al = ai - ak
	if al != 0 {
		ah = aj
		y = y + ak
		ai = al
		goto H
	}
	i = aj
	z = v
	goto c
C:
	if d != 0 {
		goto I
	}
	k = 9
J:
	v = r + k
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(v) <= uint32(aP) {
		goto D
	}
	C = c
	D = g
	E = h
	F = d
	goto b
I:
	k = base.I32_ctz(d) + 1
	goto J
E:
	af = int32(uint32(d) >> (uint(k) % 32))
	ag = 1
	goto G
l:
	if s != 0 {
		as = c
		at = s
		au = t
		av = l
		goto v
	}
	n = l - 12
	goto m
n:
	m.StepsLeft = b - 1
	aU = Fn5435(m, c, n)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		H = f
		I = c
		J = n
		K = t
		L = l
		N = 0
		goto a
	}
	o = aU
	goto o
p:
	ao = o + 16
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	aX = base.B2i32(ap&32 == 0)
	if ap&32 == 0 {
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = aY
L:
	A = aX
	u = aq
	goto q
K:
	aq = ao
	goto L
r:
	m.StepsLeft = b - 1
	a0 = Fn3569(m, u)
	a = m.M
	b = m.StepsLeft
	ar = 1
	a1 = m.G1
	if a1 == ar {
		H = f
		I = A
		J = n
		K = o
		L = u
		N = ar
		goto a
	}
	B = a0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	goto u
w:
	m.StepsLeft = b
	return
x:
	a5 = *(*int32)(unsafe.Add(a, _consts[45]))
	G = a5
	goto y
z:
	m.StepsLeft = b - 1
	Fn3993(m, G, 16889301, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		H = G
		I = C
		J = D
		K = E
		L = F
		N = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5928(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aT, aU, aV, aW, aX, u, aY, aZ, a0, a1, ag, ah, ai, aj, a2 int32
	var a3, a4, a5, a6, a7, a8, f, a9, ba, ak, k, c, D, E, bb, al int32
	var am, g, O, bc, bd, l, be, bf, v, w, bg, an, ao, bh, bi, bj int32
	var bk, bl, ap, bm, bn, x, aq, bo, bp, bq, br, bs, bt, bu, ar, bv int32
	var bw, P, F, bx, as, by, bz, bA, at, bB, bC, bD, bE, bF, bG, bH int32
	var au, bI, bJ, bK, av, bL, G, bM, bN, aw, bO, bP, y, H, I, bQ int32
	var bR, bS, bT, bU, bV, ax, bW, z, bX, bY, bZ, b0, b1, b2, b3, Q int32
	var b4, ay, b5, b6, b7, b8, R, b9, az, ca, cb, aA, aB, cc, cd, ce int32
	var cf, cg, ch, aC, ci, cj, ck, cl, cm, d, h, i, cn, co, cp, cq int32
	var cr, n, cs, aD, aE, ct, aF, aG, J, K, L, cu, S, T, U, cv int32
	var aH, cw, cx, cy, cz, cA, aI, cB, cC, V, W, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, aJ, cL, cM, cN, cO, cP, cQ, cR, cS, aK, cT, cU, cV int32
	var cW, cX, N, X, Y, cY, cZ, c0, c1, c2, c3, aL, c4, c5, Z, aa int32
	var c6, c7, c8, c9, da, db, dc, dd, aM, de, df, dg, dh, di, dj, dk int32
	var dl, aN, dm, dn, do, dp, dq, o, p, q, r, dr, ds, dt, du, dv int32
	var dw, A, dx, dy, dz int32
	var dA, aO, e, dB, ab, dC, s, aP, aQ, aR, ac, j, aS, B, ad, ae int64
	var t int64
	var af, dD float64
	_ = by
	C = 0
	aT = m.G1
	if aT == 2 {
		goto i
	}
	ag = l0
	ah = C
	ai = C
	aj = C
	aO = 0
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	f = C
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	k = aj
n:
	c = ag
	D = ah
	E = ai
	e = aO
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = m.G1
	if bb == 0 {
		goto p
	}
	g = D
	O = E
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	l = O
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	v = g
	w = l
u:
	bg = m.G1
	an = 0
	if base.B2i32(bg == an)|base.B2i32(f == an) != 0 {
		goto v
	}
	G = c
w:
	bM = m.G1
	if bM == 0 {
		goto x
	}
y:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
A:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	y = G
	H = v
	I = w
C:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	ac = e
E:
	cm = m.G1
	if cm == 0 {
		J = y
		K = H
		L = I
		B = ac
		goto b
	}
	d = y
	h = H
	i = I
	j = ac
c:
	cn = m.G1
	if cn == 0 {
		goto F
	}
G:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	n = d
I:
	cs = m.G1
	if cs == 0 {
		goto J
	}
	aE = h
K:
	ct = m.G1
	if ct == 0 {
		goto L
	}
	aG = n
	aS = j
M:
	J = aG
	K = aE
	L = i
	B = aS
b:
	cu = m.G1
	if cu == 0 {
		goto N
	}
	S = J
	T = K
	U = L
	ad = B
O:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	cX = m.G1
	if cX == 0 {
		goto R
	}
	N = S
	X = T
	Y = U
	ae = ad
d:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
T:
	dq = m.G1
	if dq == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dA = *(*int64)(unsafe.Add(a, uint32(u)+8))
	ag = aY
	ah = aZ
	ai = a0
	aj = a1
	aO = dA
	goto j
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = r
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = k
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 24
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
	f = a8
	goto l
m:
	ba = m.G0
	ak = ba - 48
	m.G0 = ak
	k = ak
	goto n
p:
	if c == 2 {
		S = c
		T = D
		U = E
		ad = e
		goto O
	}
	if c&1 == 0 {
		am = int32(uint32(c&2) >> 1)
		g = am | base.B2i32(c == 0)
		O = am
		goto q
	}
	al = c >> 1
	J = al
	K = D
	L = E
	B = base.I64_extend_i32_s(al)
	goto b
r:
	if g != 0 {
		d = c
		h = g
		i = O
		j = e
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	l = bd&31 - 4
	goto s
t:
	switch l {
	case 0:
	default:
		d = c
		h = g
		i = l
		j = e
		goto c
	case 6:
		y = c
		H = g
		I = l
		goto C
	}
	af = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_lt(af, float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	if base.F64_ge(af, float64(-9.223372036854776e+18)) != 0 {
		J = c
		K = g
		L = l
		B = base.I64_trunc_sat_f64_s(af)
		goto b
	}
V:
	bf = *(*int32)(unsafe.Add(a, _consts[23]))
	v = bf
	w = k + 16
	goto u
v:
	ao = 0
	bh = m.G1
	if bh == 2 {
		goto W
	}
	x = w
	aq = ao
X:
	bo = m.G1
	if bo == 2 {
		goto Y
	}
	ar = ao
Z:
	bv = m.G1
	if bv == 0 {
		goto aa
	}
	F = aq
ab:
	bx = m.G1
	as = 0
	if base.B2i32(bx == as)|base.B2i32(ar == as) != 0 {
		goto ac
	}
ad:
	bA = m.G1
	if bA == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = m.G1
	if bL == 1 {
		o = c
		p = v
		q = w
		t = e
		r = 0
		goto a
	}
	G = av
	goto w
W:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(ap)))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	x = bm
	aq = bn
	goto X
af:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(au))) = x
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = F
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	av = 0
	goto e
Y:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ar = bu
	goto Z
aa:
	bw = m.G0
	P = bw - 16
	m.G0 = P
	dD = *(*float64)(unsafe.Add(a, uint32(c+12)))
	*(*float64)(unsafe.Add(a, uint32(P))) = dD
	F = P
	goto ab
ac:
	m.StepsLeft = b - 1
	by = Fn7444(m, x, 24, 16863056, F)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto af
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	at = Fn9833(m, x, 32)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto ag
	}
ah:
	m.G0 = F + 16
	av = x
	goto e
ag:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bB)
	goto ah
x:
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	goto y
z:
	m.StepsLeft = b - 1
	Fn3993(m, v, 16858874, k)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bO = m.G1
	if bO == aw {
		o = G
		p = v
		q = w
		t = e
		r = aw
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bR = m.G1
	if bR == 2 {
		goto ai
	}
	z = y
	ab = 0
aj:
	bX = m.G1
	if bX == 2 {
		goto ak
	}
	Q = 0
al:
	b4 = m.G1
	ay = 0
	if base.B2i32(b4 == ay)|base.B2i32(Q == ay) != 0 {
		goto am
	}
	s = ab
an:
	b6 = m.G1
	if b6 == 0 {
		goto ao
	}
	R = z
ap:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(Q == 1) != 0 {
		goto aq
	}
ar:
	cb = m.G1
	if cb == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cl = m.G1
	if cl == 1 {
		o = y
		p = H
		q = I
		t = e
		r = 2
		goto a
	}
	ac = aR
	goto E
ai:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(ax)))
	dB = *(*int64)(unsafe.Add(a, uint32(ax)+4))
	z = bW
	ab = dB
	goto aj
g:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aB
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aA
	*(*int64)(unsafe.Add(a, uint32(aC)+4)) = aQ
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	aR = 0
	goto f
ak:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	Q = b3
	goto al
am:
	m.StepsLeft = b - 1
	dC = Fn3296(m, z, 16858985)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aA = z
		aQ = ab
		aB = 0
		goto g
	}
	s = dC
	goto an
ao:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if b7&32 != 0 {
		goto at
	}
	if 9223372036854775808 < uint64(s) {
		goto h
	}
	aP = 0 - s
au:
	aR = aP
	goto f
h:
	b8 = *(*int32)(unsafe.Add(a, _consts[23]))
	R = b8
	goto ap
at:
	if 0 <= s {
		aP = s
		goto au
	}
	goto h
aq:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16978608, 0)
	a = m.M
	b = m.StepsLeft
	az = 1
	ca = m.G1
	if ca == az {
		aA = R
		aQ = s
		aB = az
		goto g
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	switch d {
	case 0, 6:
		N = d
		X = h
		Y = i
		ae = j
		goto d
	default:
	}
	if h == 0 {
		goto av
	}
aw:
	goto G
av:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if co&31 == 5 {
		N = d
		X = h
		Y = i
		ae = j
		goto d
	}
	goto aw
H:
	m.StepsLeft = b - 1
	cq = Fn6098(m, d)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		o = d
		p = h
		q = i
		t = j
		r = 3
		goto a
	}
	n = cq
	goto I
J:
	aD = base.B2i32(n&1 == 0)
	if n&1 == 0 {
		c = n
		D = aD
		E = i
		e = j
		goto o
	}
	aE = aD
	goto K
L:
	aF = n >> 1
	aG = aF
	aS = base.I64_extend_i32_s(aF)
	goto M
N:
	m.G0 = k + 48
	m.StepsLeft = b
	return B
P:
	aH = 2
	cw = m.G1
	if cw == aH {
		goto ax
	}
	V = aH
	W = 16829761
ay:
	cD = m.G1
	cE = m.G1
	if cE == 2 {
		goto az
	}
	aJ = 0
aA:
	if base.B2i32(cD == 0)|base.B2i32(aJ == 0) != 0 {
		goto aB
	}
aC:
	cM = m.G1
	if cM == 0 {
		goto aD
	}
aE:
	cW = m.G1
	if cW == 1 {
		o = S
		p = T
		q = U
		t = ad
		r = 4
		goto a
	}
	goto Q
ax:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aI)))
	cC = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	V = cB
	W = cC
	goto ay
aF:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = V
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = W
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 8
	goto aE
az:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aJ = cK
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4037(m, V, W, 16863268)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto aF
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cZ = m.G1
	if cZ == 2 {
		goto aG
	}
	Z = N
	aa = 16829761
aH:
	c6 = m.G1
	c7 = m.G1
	if c7 == 2 {
		goto aI
	}
	aM = 0
aJ:
	if base.B2i32(c6 == 0)|base.B2i32(aM == 0) != 0 {
		goto aK
	}
aL:
	df = m.G1
	if df == 0 {
		goto aM
	}
aN:
	dp = m.G1
	if dp == 1 {
		o = N
		p = X
		q = Y
		t = ae
		r = 5
		goto a
	}
	goto T
aG:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Z = c4
	aa = c5
	goto aH
aO:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = Z
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aa
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 8
	goto aN
aI:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aM = dd
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4037(m, Z, aa, 16863268)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aO
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5955(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aE, aF, aG, aH, aI, t, aJ, aK, aL, aM, c, d, W, k, aN int32
	var aO, aP, aQ, aR, aS, aT, l, aU, u, aV, X, Y, v, aW, Z, aX int32
	var f, aY, aZ, aa, a0, a1, J, a2, ab, w, a3, ac, a4, a5, a6, a7 int32
	var a8, n, a9, ba, bb, o, K, ad, bc, bd, be, bf, bg, bh, bi, x int32
	var bj, bk, ae, L, p, bl, af, ag, ah, ai, aj, ak, N, bm, al, bn int32
	var bo, y, bp, bq, am, br, z, bs, bt, bu, q, bv, an, ao, g, bw int32
	var O, P, bx, by, bz, bA, bB, bC, r, bD, bE, bF, ap, aq, bG, Q int32
	var bH, ar, h, s, bI, bJ, bK, R, bL, i, as, bM, j, S, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, at, bV, bW, A, T, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, au, av, b5, b6, aw, b7, b8, b9, ca, cb, cc, cd, ax int32
	var ce, cf, cg, ay, ch, az, B, ci, C, D, E, F, cj, ck, cl, cm int32
	var cn, co, G, cp, cq, cr int32
	var aA, cs, ct, aB, aC, U, e, cu, aD, cv, V, H float64
	I = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	c = l0
	d = l1
	W = I
	k = I
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	l = I
k:
	aU = m.G1
	if aU != 0 {
		goto l
	}
	u = base.B2i32(c&1 == 0)
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	v = u
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	f = v
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
s:
	aZ = m.G1
	aa = 0
	if base.B2i32(aZ == aa)|base.B2i32(l == aa) != 0 {
		goto t
	}
	J = c
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	w = J
w:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	Q = w
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	h = Q
	s = f
c:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	R = h
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	i = R
	as = s
D:
	bM = m.G1
	if bM == 0 {
		goto E
	}
	j = as
	S = k
F:
	bN = m.G1
	if bN == 0 {
		goto G
	}
H:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	az = j
J:
	B = az
d:
	ci = m.G1
	if ci == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aJ
	d = aM
	W = aK
	k = aL
	goto i
b:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = F
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	m.StepsLeft = b
	return 0
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	l = aT
	goto k
l:
	u = W
	goto m
n:
	if u != 0 {
		i = c
		as = u
		goto D
	}
	if d&1 == 0 {
		v = base.B2i32(d == 0)
		goto o
	}
	X = 1
	if d>>(uint(X)%32) < c>>(uint(X)%32) {
		goto L
	}
	Y = 0
M:
	m.StepsLeft = b
	return Y
L:
	Y = 6
	goto M
p:
	if v != 0 {
		h = c
		s = v
		goto c
	}
	Z = d & 2
	if Z != 0 {
		h = c
		s = Z
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aX&31 - 4
	goto q
r:
	switch f {
	case 0:
		w = c
		goto w
	default:
		h = c
		s = f
		goto c
	case 6:
	}
	goto s
t:
	m.StepsLeft = b - 1
	a0 = Fn3303(m, d, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		C = c
		D = f
		E = k
		F = 0
		goto b
	}
	J = a0
	goto u
v:
	if J == -1 {
		goto N
	}
	ab = 0
O:
	m.StepsLeft = b
	return ab
N:
	ab = 6
	goto O
x:
	ac = 0
	aA = float64(0)
	a4 = m.G1
	if a4 == 2 {
		goto P
	}
	o = w
	K = d
	ad = ac
	aB = aA
	aC = aA
Q:
	bc = m.G1
	if bc == 2 {
		goto R
	}
	x = ac
S:
	bj = m.G1
	if bj == 0 {
		goto T
	}
	L = K
	p = ad
	e = aB
U:
	bl = m.G1
	if bl == 0 {
		goto V
	}
	N = L
	V = e
	H = aC
W:
	bm = m.G1
	al = 0
	if base.B2i32(bm == al)|base.B2i32(x == al) != 0 {
		goto X
	}
	y = N
Y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(x == 1) != 0 {
		goto Z
	}
	z = y
aa:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(x == 2) != 0 {
		goto ab
	}
	q = z
ac:
	bv = m.G1
	if bv == 0 {
		goto ad
	}
	ao = q
ae:
	g = ao
a:
	bw = m.G1
	if bw == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	bG = m.G1
	if bG == aq {
		C = w
		D = f
		E = k
		F = aq
		goto b
	}
	Q = ap
	goto y
P:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 28
	a8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	cs = *(*float64)(unsafe.Add(a, uint32(n)+8))
	ct = *(*float64)(unsafe.Add(a, uint32(n)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = a9
	K = bb
	ad = ba
	aB = cs
	aC = ct
	goto Q
e:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = P
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 28
	ap = 0
	goto f
R:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	x = bi
	goto S
T:
	bk = m.G0
	ae = bk - 16
	m.G0 = ae
	U = *(*float64)(unsafe.Add(a, uint32(K+12)))
	L = base.F64_eq(U, U)
	p = ae
	e = U
	goto U
V:
	if L == 0 {
		goto ag
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	cu = Fn9788(m, e, p+8)
	a = m.M
	b = m.StepsLeft
	ag = 0
	ah = base.B2i32(o&1 == ag)
	if ah == ag {
		goto ai
	}
	cv = *(*float64)(unsafe.Add(a, uint32(p)+8))
	N = ah
	V = cv
	H = cu
	goto W
ag:
	g = 2
	goto a
ah:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aj
	}
	af = 3
ak:
	g = af
	goto a
aj:
	af = -1
	goto ak
ai:
	ai = 1
	aD = base.F64_convert_i32_s(o >> (uint(ai) % 32))
	if base.F64_gt(aD, e) != 0 {
		goto al
	}
	aj = ai
am:
	if base.F64_gt(e, aD) != 0 {
		goto an
	}
	ak = aj
ao:
	g = ak
	goto a
al:
	aj = 3
	goto am
an:
	ak = -1
	goto ao
X:
	m.StepsLeft = b - 1
	bn = Fn3299(m, V)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		O = N
		P = 0
		goto e
	}
	y = bn
	goto Y
Z:
	m.StepsLeft = b - 1
	bq = Fn3267(m, y)
	a = m.M
	b = m.StepsLeft
	am = 1
	br = m.G1
	if br == am {
		O = y
		P = am
		goto e
	}
	z = bq
	goto aa
ab:
	m.StepsLeft = b - 1
	bt = Fn3303(m, o, z)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		O = z
		P = 2
		goto e
	}
	q = bt
	goto ac
ad:
	if base.F64_eq(H, float64(0)) != 0 {
		g = q
		goto a
	}
	if q != 1 {
		g = q
		goto a
	}
	if base.F64_lt(H, float64(0)) != 0 {
		goto ap
	}
	an = -1
aq:
	ao = an
	goto ae
ap:
	an = 3
	goto aq
af:
	m.G0 = p + 16
	ap = g
	goto f
z:
	if Q == 3 {
		goto ar
	}
	ar = 0
as:
	m.StepsLeft = b
	return ar
ar:
	ar = 6
	goto as
A:
	m.StepsLeft = b - 1
	bJ = Fn5886(m, h, d, 62)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		C = h
		D = s
		E = k
		F = 2
		goto b
	}
	R = bJ
	goto B
C:
	m.StepsLeft = b
	return R
E:
	j = 2
	S = base.B2i32(i == 0)
	goto F
G:
	if S != 0 {
		B = j
		goto d
	}
	if i&2 != 0 {
		B = j
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if bO&31 != 10 {
		B = j
		goto d
	}
	goto H
I:
	bQ = m.G1
	if bQ == 2 {
		goto at
	}
	A = i
	T = d
au:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto av
	}
	au = 0
aw:
	if base.B2i32(bX == 0)|base.B2i32(au == 0) != 0 {
		goto ax
	}
	aw = A
ay:
	b7 = m.G1
	if b7 == 0 {
		ay = aw
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ch = m.G1
	if ch == 1 {
		C = i
		D = j
		E = S
		F = 3
		goto b
	}
	az = ay
	goto J
at:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(at)))
	bW = *(*int32)(unsafe.Add(a, uint32(at)+4))
	A = bV
	T = bW
	goto au
az:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = av
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = A
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = T
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	ay = 0
	goto g
av:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	au = b4
	goto aw
ax:
	av = 0
	m.StepsLeft = b - 1
	b5 = Fn3306(m, A, T, av)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto az
	}
	aw = b5
	goto ay
K:
	m.StepsLeft = b
	return B
}
func Fn5956(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aE, aF, aG, aH, aI, t, aJ, aK, aL, aM, c, d, W, k, aN int32
	var aO, aP, aQ, aR, aS, aT, l, aU, u, aV, X, Y, v, aW, Z, aX int32
	var f, aY, aZ, aa, a0, a1, J, a2, ab, w, a3, ac, a4, a5, a6, a7 int32
	var a8, n, a9, ba, bb, o, K, ad, bc, bd, be, bf, bg, bh, bi, x int32
	var bj, bk, ae, L, p, bl, af, ag, ah, ai, aj, ak, N, bm, al, bn int32
	var bo, y, bp, bq, am, br, z, bs, bt, bu, q, bv, an, ao, g, bw int32
	var O, P, bx, by, bz, bA, bB, bC, r, bD, bE, bF, ap, aq, bG, Q int32
	var bH, ar, h, s, bI, bJ, bK, R, bL, i, as, bM, j, S, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, at, bV, bW, A, T, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, au, av, b5, b6, aw, b7, b8, b9, ca, cb, cc, cd, ax int32
	var ce, cf, cg, ay, ch, az, B, ci, C, D, E, F, cj, ck, cl, cm int32
	var cn, co, G, cp, cq, cr int32
	var aA, cs, ct, aB, aC, U, e, cu, aD, cv, V, H float64
	I = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	c = l0
	d = l1
	W = I
	k = I
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	l = I
k:
	aU = m.G1
	if aU != 0 {
		goto l
	}
	u = base.B2i32(c&1 == 0)
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	v = u
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	f = v
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
s:
	aZ = m.G1
	aa = 0
	if base.B2i32(aZ == aa)|base.B2i32(l == aa) != 0 {
		goto t
	}
	J = c
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	w = J
w:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	Q = w
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	h = Q
	s = f
c:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	R = h
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	i = R
	as = s
D:
	bM = m.G1
	if bM == 0 {
		goto E
	}
	j = as
	S = k
F:
	bN = m.G1
	if bN == 0 {
		goto G
	}
H:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	az = j
J:
	B = az
d:
	ci = m.G1
	if ci == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aJ
	d = aM
	W = aK
	k = aL
	goto i
b:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = F
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	m.StepsLeft = b
	return 0
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	l = aT
	goto k
l:
	u = W
	goto m
n:
	if u != 0 {
		i = c
		as = u
		goto D
	}
	if d&1 == 0 {
		v = base.B2i32(d == 0)
		goto o
	}
	X = 1
	if d>>(uint(X)%32) <= c>>(uint(X)%32) {
		goto L
	}
	Y = 0
M:
	m.StepsLeft = b
	return Y
L:
	Y = 6
	goto M
p:
	if v != 0 {
		h = c
		s = v
		goto c
	}
	Z = d & 2
	if Z != 0 {
		h = c
		s = Z
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aX&31 - 4
	goto q
r:
	switch f {
	case 0:
		w = c
		goto w
	default:
		h = c
		s = f
		goto c
	case 6:
	}
	goto s
t:
	m.StepsLeft = b - 1
	a0 = Fn3303(m, d, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		C = c
		D = f
		E = k
		F = 0
		goto b
	}
	J = a0
	goto u
v:
	if J != 3 {
		goto N
	}
	ab = 0
O:
	m.StepsLeft = b
	return ab
N:
	ab = 6
	goto O
x:
	ac = 0
	aA = float64(0)
	a4 = m.G1
	if a4 == 2 {
		goto P
	}
	o = w
	K = d
	ad = ac
	aB = aA
	aC = aA
Q:
	bc = m.G1
	if bc == 2 {
		goto R
	}
	x = ac
S:
	bj = m.G1
	if bj == 0 {
		goto T
	}
	L = K
	p = ad
	e = aB
U:
	bl = m.G1
	if bl == 0 {
		goto V
	}
	N = L
	V = e
	H = aC
W:
	bm = m.G1
	al = 0
	if base.B2i32(bm == al)|base.B2i32(x == al) != 0 {
		goto X
	}
	y = N
Y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(x == 1) != 0 {
		goto Z
	}
	z = y
aa:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(x == 2) != 0 {
		goto ab
	}
	q = z
ac:
	bv = m.G1
	if bv == 0 {
		goto ad
	}
	ao = q
ae:
	g = ao
a:
	bw = m.G1
	if bw == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	bG = m.G1
	if bG == aq {
		C = w
		D = f
		E = k
		F = aq
		goto b
	}
	Q = ap
	goto y
P:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 28
	a8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	cs = *(*float64)(unsafe.Add(a, uint32(n)+8))
	ct = *(*float64)(unsafe.Add(a, uint32(n)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = a9
	K = bb
	ad = ba
	aB = cs
	aC = ct
	goto Q
e:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = P
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 28
	ap = 0
	goto f
R:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	x = bi
	goto S
T:
	bk = m.G0
	ae = bk - 16
	m.G0 = ae
	U = *(*float64)(unsafe.Add(a, uint32(K+12)))
	L = base.F64_eq(U, U)
	p = ae
	e = U
	goto U
V:
	if L == 0 {
		goto ag
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	cu = Fn9788(m, e, p+8)
	a = m.M
	b = m.StepsLeft
	ag = 0
	ah = base.B2i32(o&1 == ag)
	if ah == ag {
		goto ai
	}
	cv = *(*float64)(unsafe.Add(a, uint32(p)+8))
	N = ah
	V = cv
	H = cu
	goto W
ag:
	g = 2
	goto a
ah:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aj
	}
	af = 3
ak:
	g = af
	goto a
aj:
	af = -1
	goto ak
ai:
	ai = 1
	aD = base.F64_convert_i32_s(o >> (uint(ai) % 32))
	if base.F64_gt(aD, e) != 0 {
		goto al
	}
	aj = ai
am:
	if base.F64_gt(e, aD) != 0 {
		goto an
	}
	ak = aj
ao:
	g = ak
	goto a
al:
	aj = 3
	goto am
an:
	ak = -1
	goto ao
X:
	m.StepsLeft = b - 1
	bn = Fn3299(m, V)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		O = N
		P = 0
		goto e
	}
	y = bn
	goto Y
Z:
	m.StepsLeft = b - 1
	bq = Fn3267(m, y)
	a = m.M
	b = m.StepsLeft
	am = 1
	br = m.G1
	if br == am {
		O = y
		P = am
		goto e
	}
	z = bq
	goto aa
ab:
	m.StepsLeft = b - 1
	bt = Fn3303(m, o, z)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		O = z
		P = 2
		goto e
	}
	q = bt
	goto ac
ad:
	if base.F64_eq(H, float64(0)) != 0 {
		g = q
		goto a
	}
	if q != 1 {
		g = q
		goto a
	}
	if base.F64_lt(H, float64(0)) != 0 {
		goto ap
	}
	an = -1
aq:
	ao = an
	goto ae
ap:
	an = 3
	goto aq
af:
	m.G0 = p + 16
	ap = g
	goto f
z:
	if Q&-3 == 1 {
		goto ar
	}
	ar = 0
as:
	m.StepsLeft = b
	return ar
ar:
	ar = 6
	goto as
A:
	m.StepsLeft = b - 1
	bJ = Fn5886(m, h, d, 139)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		C = h
		D = s
		E = k
		F = 2
		goto b
	}
	R = bJ
	goto B
C:
	m.StepsLeft = b
	return R
E:
	j = 2
	S = base.B2i32(i == 0)
	goto F
G:
	if S != 0 {
		B = j
		goto d
	}
	if i&2 != 0 {
		B = j
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if bO&31 != 10 {
		B = j
		goto d
	}
	goto H
I:
	bQ = m.G1
	if bQ == 2 {
		goto at
	}
	A = i
	T = d
au:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto av
	}
	au = 0
aw:
	if base.B2i32(bX == 0)|base.B2i32(au == 0) != 0 {
		goto ax
	}
	aw = A
ay:
	b7 = m.G1
	if b7 == 0 {
		ay = aw
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ch = m.G1
	if ch == 1 {
		C = i
		D = j
		E = S
		F = 3
		goto b
	}
	az = ay
	goto J
at:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(at)))
	bW = *(*int32)(unsafe.Add(a, uint32(at)+4))
	A = bV
	T = bW
	goto au
az:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = A
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = T
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	ay = 0
	goto g
av:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	au = b4
	goto aw
ax:
	av = 1
	m.StepsLeft = b - 1
	b5 = Fn3306(m, A, T, av)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == av {
		goto az
	}
	aw = b5
	goto ay
K:
	m.StepsLeft = b
	return B
}
func Fn5987(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, af, ag, ah, ai, aj, D, ak, al, s, t, am, an, ao, ap, aq int32
	var ar, as, at, E, au, av, aw, ax, ay, j, az, aA, aB, aC, F, b int32
	var G, k, aD, aE, aF, aG, aH, aI, aJ, u, aK, aL, H, v, e, aM int32
	var aN, aO, I, aP, J, w, f, aQ, K, x, aR, aS, aT, aU, aV, l int32
	var aW, aX, aY, aZ, n, y, z, A, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var L, N, a8, a9, O, ba, bb, bc, bd, be, bf, bg, o, bh, bi, bj int32
	var P, bk, c, bl, Q, bm, R, S, T, U, V, W, p, B, C, bn int32
	var g, h, q, bo, X, bp, bq, Y, Z, aa, ab, br, bs, bt, bu, bv int32
	var bw, r, bx, by, bz, ac, bA, ad, bB, bC, bD, bE, bF, bG, bH, ae int32
	var bI, bJ, bK int32
	_ = aO
	i = 0
	af = m.G1
	if af == 2 {
		goto g
	}
	s = l0
	t = l1
h:
	am = m.G1
	an = m.G1
	if an == 2 {
		goto i
	}
	E = 0
j:
	if base.B2i32(am == 0)|base.B2i32(E == 0) != 0 {
		goto k
	}
	ad = s
l:
	bB = m.G1
	if bB == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 8
	aj = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	al = *(*int32)(unsafe.Add(a, uint32(D)+4))
	s = ak
	t = al
	goto h
n:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = t
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	m.StepsLeft = d
	return 0
i:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	E = at
	goto j
k:
	au = m.G1
	if au == 2 {
		goto o
	}
	F = i
	b = t
	G = i
	k = i
p:
	aD = m.G1
	if aD == 2 {
		goto q
	}
	u = i
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	v = F
	e = G
t:
	aM = m.G1
	if aM == 0 {
		goto u
	}
	w = v
	f = k
v:
	aQ = m.G1
	K = 0
	if base.B2i32(aQ == K)|base.B2i32(u == K) != 0 {
		goto w
	}
	c = w
x:
	bl = m.G1
	if bl == 0 {
		goto y
	}
	V = c
	W = b
z:
	p = V
	B = W
	C = f
c:
	bn = m.G1
	if bn == 0 {
		goto A
	}
	g = p
	h = B
	q = C
a:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(u == 1) != 0 {
		goto B
	}
C:
	bq = m.G1
	if bq == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bA = m.G1
	if bA == 1 {
		goto n
	}
	ad = ac
	goto l
o:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	F = aC
	b = az
	G = aA
	k = aB
	goto p
e:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ab
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aa
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	ac = 0
	goto d
q:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	u = aJ
	goto r
s:
	aL = m.G0
	H = aL - 16
	m.G0 = H
	v = base.B2i32(b&1 == 0)
	e = H
	goto t
u:
	if v == 0 {
		goto E
	}
	if b == 0 {
		goto b
	}
	if b&2 != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if aN&31 != 10 {
		goto b
	}
	p = b
	B = b
	C = k
	goto c
E:
	p = b
	B = b
	C = k
	goto c
b:
	aO = 18728176
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	aP = *(*int32)(unsafe.Add(a, uint32(I+8)))
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	w = J
	f = aP
	goto v
w:
	x = 0
	aR = m.G1
	if aR == 2 {
		goto F
	}
	n = b
	y = 3345
	z = x
	A = x
G:
	a0 = m.G1
	a1 = m.G1
	if a1 == 2 {
		goto H
	}
	L = x
I:
	if base.B2i32(a0 == 0)|base.B2i32(L == 0) != 0 {
		goto J
	}
	O = n
K:
	ba = m.G1
	if ba == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bk = m.G1
	if bk == 1 {
		Y = w
		Z = b
		aa = f
		ab = 0
		goto e
	}
	c = P
	goto x
F:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = aW
	y = aX
	z = aY
	A = aZ
	goto G
M:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = N
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
	P = 0
	goto f
H:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	L = a7
	goto I
J:
	N = 0
	m.StepsLeft = d - 1
	a8 = Fn8637(m, n, y, z, A, 10, N)
	a = m.M
	d = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto M
	}
	O = a8
	goto K
L:
	P = O
	goto f
y:
	switch c - 2 {
	case 0, 8:
		goto N
	default:
	}
	if c&1 == 0 {
		goto O
	}
P:
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	S = c
	T = R
Q:
	U = T + 8
	*(*int32)(unsafe.Add(a, uint32(U))) = f
	V = S
	W = U
	goto z
N:
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	S = 2
	T = Q
	goto Q
O:
	if c == 0 {
		g = c
		h = b
		q = f
		goto a
	}
	if c&2 != 0 {
		g = c
		h = b
		q = f
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm&31 != 10 {
		g = c
		h = b
		q = f
		goto a
	}
	goto P
A:
	m.G0 = e + 16
	ac = p
	goto d
B:
	m.StepsLeft = d - 1
	Fn4040(m, h, 16829761, 16789382, g)
	a = m.M
	d = m.StepsLeft
	X = 1
	bp = m.G1
	if bp == X {
		Y = g
		Z = h
		aa = q
		ab = X
		goto e
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = d
	return ad
}
func Fn6092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, a3, a4, a5, a6, a7, l, a8, a9, ba, bb, bc, bd, c, w, t int32
	var i, aw, Q, be, bf, bg, bh, bi, bj, bk, k, bl, bm, R, ax, S int32
	var ay, bn, T, U, x, V, bo, j, az, aA, bp, W, d, y, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, g, e, z, f, bC, bD int32
	var A, bE, aB, X, bF, bG, bH, bI, bJ, B, bK, bL, bM, bN, C, Y int32
	var Z, aa, bO, bP, bQ, bR, bS, bT, bU, bV, aC, aD, bW, bX, aE, bY int32
	var bZ, b0, b1, b2, b3, b4, D, b5, b6, b7, aF, b8, n, b9, ab, ca int32
	var ac, cb, cc, cd, ce, cf, ad, cg, ch, ci, u, aG, aH, cj, ck, cl int32
	var cm, cn, co, cp, aI, cq, cr, cs, ae, af, ct, aJ, aK, cu, cv, aL int32
	var cw, cx, cy, cz, cA, cB, cC, ag, cD, cE, cF, aM, aN, cG, E, cH int32
	var ah, cI, cJ, cK, cL, cM, F, cN, cO, cP, cQ, G, ai, aj, ak, cR int32
	var cS, cT, cU, cV, cW, cX, cY, aO, aP, cZ, c0, aQ, c1, c2, c3, c4 int32
	var c5, c6, c7, H, c8, c9, da, aR, db, I, dc, h, dd, de, aS, v int32
	var df, J, al, aT, aU, am, aV, aW, dg, K, an, ao, dh, di, dj, dk int32
	var dl, dm, aX, dn, do, ap, aq, dp, dq, dr, ds, dt, du, dv, dw, aY int32
	var dx, dy, dz, dA, dB, dC, dD, dE, aZ, dF, dG, dH, dI, dJ, L, N int32
	var ar, dK, dL, dM, O, as, at, dN, dO, dP, dQ, dR, dS, a0, dT, dU int32
	var au, av, dV, dW, dX, dY, dZ, d0, d1, d2, a1, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, a2, eb, ec, ed, ee, ef, o, p, q, r, eg, eh, ei int32
	var ej, ek, el, s, em, en, eo int32
	P = 0
	a3 = m.G1
	if a3 == 2 {
		goto p
	}
	c = l0
	w = l1
	t = l2
	i = l3
	aw = P
	Q = P
q:
	be = m.G1
	if be == 2 {
		goto r
	}
	k = P
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	x = aw
	V = Q
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	z = x
	f = V
w:
	bC = m.G1
	if bC == 0 {
		goto x
	}
	A = z
y:
	bE = m.G1
	aB = 0
	if base.B2i32(bE == aB)|base.B2i32(k == aB) != 0 {
		goto z
	}
	n = A
A:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	ab = n
C:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(k == 1) != 0 {
		goto D
	}
	E = ab
E:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	I = E
G:
	dc = m.G1
	if base.B2i32(dc == 0)&base.B2i32(I == 10) != 0 {
		O = c
		as = I
		at = f
		goto e
	}
	h = I
H:
	dd = m.G1
	if dd == 0 {
		goto I
	}
	aT = c
	aU = f
J:
	am = aT
	aV = h
	aW = aU
K:
	dg = m.G1
	if dg == 0 {
		goto L
	}
	K = am
	an = aV
	ao = aW
M:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 3) != 0 {
		goto N
	}
O:
	dJ = m.G1
	if dJ == 0 {
		goto P
	}
	L = K
	N = an
	ar = ao
Q:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(k == 4) != 0 {
		goto R
	}
S:
	dM = m.G1
	if dM == 0 {
		goto T
	}
	O = L
	as = N
	at = ar
e:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(k == 5) != 0 {
		goto U
	}
V:
	ef = m.G1
	if ef == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 24
	a7 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = a8
	w = bd
	t = a9
	i = ba
	aw = bb
	Q = bc
	goto q
c:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = r
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = q
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	m.StepsLeft = b
	return 0
r:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	k = bk
	goto s
t:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	T = Q
	U = bm & 31
g:
	x = base.B2i32(U == w)
	V = T
	goto u
f:
	R = base.I32_rotl(c, int32(31))
	ax = base.B2i32(5 < uint32(R))
	if ax == 0 {
		goto X
	}
	ay = ax
Y:
	T = ay
	U = c&1 | 20
	goto g
Z:
	bn = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[47])))
	T = S
	U = bn
	goto g
X:
	S = int32(base.Ui32(int32(43))>>(uint(R)%32)) & 1
	if S != 0 {
		goto Z
	}
	ay = S
	goto Y
v:
	if x != 0 {
		am = c
		aV = x
		aW = V
		goto K
	}
	j = 12
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if az != 116 {
		goto aa
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aA != 111 {
		goto ab
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	W = 95 - bp
h:
	if W != 0 {
		g = j
		goto b
	}
	d = i + 3
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y == 105 {
		goto ac
	}
	switch y - 97 {
	case 0:
		goto ad
	default:
		g = j
	case 5:
		goto i
	case 7:
		goto ae
	case 15:
		goto af
	case 17:
		goto j
	case 18:
		goto ag
	}
b:
	e = g
a:
	z = base.B2i32(11 < uint32(e))
	f = e
	goto w
aa:
	W = 116 - az
	goto h
ab:
	W = 111 - aA
	goto h
j:
	m.StepsLeft = b - 1
	bB = Fn9835(m, 17977832, d)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		g = j
		goto b
	}
	g = 11
	goto b
i:
	m.StepsLeft = b - 1
	bA = Fn9835(m, 17977824, d)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		g = j
		goto b
	}
	e = 10
	goto a
d:
	if y == 105 {
		goto ah
	}
	switch y - 102 {
	case 0:
		goto i
	default:
		g = j
		goto b
	case 12:
		goto j
	}
ai:
	m.StepsLeft = b - 1
	by = Fn9835(m, 17977808, d)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		goto d
	}
	e = 8
	goto a
aj:
	m.StepsLeft = b - 1
	bx = Fn9835(m, 17977800, d)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto d
	}
	e = 7
	goto a
ak:
	m.StepsLeft = b - 1
	bw = Fn9835(m, 17977792, d)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		goto d
	}
	e = 6
	goto a
ac:
	m.StepsLeft = b - 1
	bq = Fn9835(m, 17977744, d)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto ak
	}
	e = 0
	goto a
af:
	m.StepsLeft = b - 1
	bv = Fn9835(m, 17977784, d)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		g = j
		goto b
	}
	e = 5
	goto a
ae:
	m.StepsLeft = b - 1
	bu = Fn9835(m, 17977776, d)
	a = m.M
	b = m.StepsLeft
	if bu != 0 {
		g = j
		goto b
	}
	e = 4
	goto a
ag:
	m.StepsLeft = b - 1
	bs = Fn9835(m, 17977760, d)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	bt = Fn9835(m, 17977768, d)
	a = m.M
	b = m.StepsLeft
	if bt != 0 {
		goto ai
	}
	e = 3
	goto a
ad:
	m.StepsLeft = b - 1
	br = Fn9835(m, 17977752, d)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		goto aj
	}
	e = 1
	goto a
al:
	e = 2
	goto a
ah:
	m.StepsLeft = b - 1
	bz = Fn9835(m, 17977816, d)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		g = j
		goto b
	}
	e = 9
	goto a
x:
	if z != 0 {
		ab = z
		goto C
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[48]))))
	A = bD
	goto y
z:
	X = 0
	bF = m.G1
	if bF == 2 {
		goto am
	}
	C = c
	Y = A
	Z = X
	aa = X
an:
	bO = m.G1
	bP = m.G1
	if bP == 2 {
		goto ao
	}
	aC = X
ap:
	if base.B2i32(bO == 0)|base.B2i32(aC == 0) != 0 {
		goto aq
	}
	aE = C
ar:
	bY = m.G1
	if bY == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b8 = m.G1
	if b8 == 1 {
		o = c
		p = A
		q = f
		r = 0
		goto c
	}
	n = aF
	goto A
am:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bK
	Y = bL
	Z = bM
	aa = bN
	goto an
at:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aD
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aa
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	aF = 0
	goto k
ao:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aC = bV
	goto ap
aq:
	aD = 0
	m.StepsLeft = b - 1
	bW = Fn8637(m, C, Y, Z, aa, 10, aD)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto at
	}
	aE = bW
	goto ar
as:
	aF = aE
	goto k
B:
	if n != 10 {
		h = n
		goto H
	}
	if uint32(f) <= 6 {
		K = c
		an = n
		ao = f
		goto M
	}
	O = c
	as = n
	at = f
	goto e
D:
	ac = 0
	cb = m.G1
	if cb == 2 {
		goto au
	}
	u = i
	aG = ac
	aH = ac
av:
	cj = m.G1
	if cj == 2 {
		goto aw
	}
	aI = ac
ax:
	cq = m.G1
	if cq == 0 {
		goto ay
	}
	ae = aG
	af = aH
az:
	ct = m.G1
	aJ = 0
	if base.B2i32(ct == aJ)|base.B2i32(aI == aJ) != 0 {
		goto aA
	}
	aL = u
aB:
	cw = m.G1
	if cw == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aN = 1
	cG = m.G1
	if cG == aN {
		o = c
		p = ab
		q = f
		r = aN
		goto c
	}
	E = aM
	goto E
au:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	ch = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	u = cg
	aG = ci
	aH = ch
	goto av
aD:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aK
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = u
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ae
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	aM = 0
	goto l
aw:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aI = cp
	goto ax
ay:
	m.StepsLeft = b - 1
	cr = Fn9840(m, u)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, _consts[35]))
	ae = cr
	af = cs
	goto az
aA:
	aK = 0
	m.StepsLeft = b - 1
	cu = Fn7938(m, u, ae, af, aK)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto aD
	}
	aL = cu
	goto aB
aC:
	aM = aL
	goto l
F:
	ah = 0
	cI = m.G1
	if cI == 2 {
		goto aE
	}
	G = c
	ai = E
	aj = ah
	ak = ah
aF:
	cR = m.G1
	cS = m.G1
	if cS == 2 {
		goto aG
	}
	aO = ah
aH:
	if base.B2i32(cR == 0)|base.B2i32(aO == 0) != 0 {
		goto aI
	}
	aQ = G
aJ:
	c1 = m.G1
	if c1 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	db = m.G1
	if db == 1 {
		o = c
		p = E
		q = f
		r = 2
		goto c
	}
	I = aR
	goto G
aE:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(F)))
	cO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = cN
	ai = cO
	aj = cP
	ak = cQ
	goto aF
aL:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aP
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ak
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	aR = 0
	goto m
aG:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aO = cY
	goto aH
aI:
	aP = 0
	m.StepsLeft = b - 1
	cZ = Fn8637(m, G, ai, aj, ak, 10, aP)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aL
	}
	aQ = cZ
	goto aJ
aK:
	aR = aQ
	goto m
I:
	if h == 0 {
		goto n
	}
	if h&3 != 0 {
		goto n
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	J = f
	al = de & 31
o:
	if al != w {
		L = c
		N = h
		ar = J
		goto Q
	}
	aT = h
	aU = J
	goto J
n:
	aS = 1
	v = base.I32_rotl(h, int32(31))
	if base.B2i32(uint32(v) <= 5)&(int32(base.Ui32(int32(43))>>(uint(v)%32))&aS) == 0 {
		J = v
		al = h&aS | 20
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[47])))
	J = v
	al = df
	goto o
L:
	m.StepsLeft = b
	return am
N:
	di = m.G1
	if di == 2 {
		goto aM
	}
	ap = K
	aq = t
aN:
	dp = m.G1
	dq = m.G1
	if dq == 2 {
		goto aO
	}
	aY = 0
aP:
	if base.B2i32(dp == 0)|base.B2i32(aY == 0) != 0 {
		goto aQ
	}
aR:
	dy = m.G1
	if dy == 0 {
		goto aS
	}
aT:
	dI = m.G1
	if dI == 1 {
		o = K
		p = an
		q = ao
		r = 3
		goto c
	}
	goto O
aM:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 8
	dm = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(aX)))
	do = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ap = dn
	aq = do
	goto aN
aU:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ap
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aq
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	goto aT
aO:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	aY = dw
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn4037(m, ap, aq, 16863268)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto aU
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn4040(m, L, t, i, N)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		o = L
		p = N
		q = ar
		r = 4
		goto c
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dO = m.G1
	if dO == 2 {
		goto aV
	}
	au = O
	av = t
aW:
	dV = m.G1
	dW = m.G1
	if dW == 2 {
		goto aX
	}
	a1 = 0
aY:
	if base.B2i32(dV == 0)|base.B2i32(a1 == 0) != 0 {
		goto aZ
	}
a0:
	d4 = m.G1
	if d4 == 0 {
		goto a1
	}
a2:
	ee = m.G1
	if ee == 1 {
		o = O
		p = as
		q = at
		r = 5
		goto c
	}
	goto V
aV:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 8
	dS = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(a0)))
	dU = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	au = dT
	av = dU
	goto aW
a3:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = au
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = av
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	goto a2
aX:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	a1 = d2
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4037(m, au, av, 16787813)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto a3
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var u, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, ak, i, j int32
	var g, h, n, k, z, al, am, an, ao, ap, aq, ar, v, as, o, A int32
	var at, B, au, p, av, C, aw, ax, b, ay, D, w, E, az, aA, F int32
	var G, H, I, J, q, aB, aC, r, aD, aE, K, aF, c, aG, L, N int32
	var aH, aI, l, aJ, aK, aL, O, P, Q, R, aM, aN, aO, aP, aQ, aR int32
	var e, aS, aT, aU int32
	var S, aV, aW, x, y, aX, aY, s, t, T, U, V, W, aZ, a0, X int64
	var Y int64
	u = 0
	S = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	i = l0
	j = l1
	g = l2
	h = l3
	n = l4
	k = l5
	z = u
	x = S
	y = S
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	v = u
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	o = z
	A = u
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	p = o
	s = x
	t = y
j:
	av = m.G1
	C = 0
	if base.B2i32(av == C)|base.B2i32(v == C) != 0 {
		goto k
	}
	b = p
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	G = g
	H = h
n:
	I = G
	J = H
	q = b
	U = s
	V = t
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	r = I
q:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
	c = r
s:
	aG = m.G1
	if aG == 0 {
		goto t
	}
u:
	l = c
v:
	aJ = m.G1
	if aJ == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 44
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aV = *(*int64)(unsafe.Add(a, uint32(d)+28))
	aW = *(*int64)(unsafe.Add(a, uint32(d)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = ae
	j = ak
	g = af
	h = ag
	n = ah
	k = ai
	z = aj
	x = aV
	y = aW
	goto d
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = R
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = X
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = Y
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 44
	m.StepsLeft = f
	return 0
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	v = ar
	goto f
g:
	o = j
	A = base.B2i32(g == 0)
	goto h
i:
	if A != 0 {
		I = g
		J = h
		q = o
		U = x
		V = y
		goto o
	}
	aX = *(*int64)(unsafe.Add(a, uint32(o+4)))
	if h != 0 {
		goto x
	}
	B = g
y:
	aY = *(*int64)(unsafe.Add(a, uint32(B+12)))
	au = *(*int32)(unsafe.Add(a, uint32(i+204)))
	p = au
	s = aX
	t = aY
	goto j
x:
	B = h
	goto y
k:
	m.StepsLeft = f - 1
	aw = Fn5868(m, p, 19, 36)
	a = m.M
	f = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		O = g
		P = h
		Q = p
		X = s
		Y = t
		R = 0
		goto a
	}
	b = aw
	goto l
m:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = T
	*(*int64)(unsafe.Add(a, uint32(b+12))) = T
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 4864
	*(*int64)(unsafe.Add(a, uint32(b+12))) = t
	D = 4
	*(*int64)(unsafe.Add(a, uint32(b+D))) = s
	*(*int32)(unsafe.Add(a, uint32(b+32))) = h
	*(*int32)(unsafe.Add(a, uint32(b+28))) = g
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	w = i + 208
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = E
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = *(*int32)(unsafe.Add(a, uint32(g+D)))
	F = az&32767 | aA<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = F
	H = w
	goto n
p:
	if n != 0 {
		aC = *(*int32)(unsafe.Add(a, uint32(i+204)))
		r = aC
		goto q
	}
	l = q
	goto v
r:
	m.StepsLeft = f - 1
	aE = Fn5868(m, r, 21, 32)
	a = m.M
	f = m.StepsLeft
	K = 1
	aF = m.G1
	if aF == K {
		O = r
		P = J
		Q = q
		X = U
		Y = V
		R = K
		goto a
	}
	c = aE
	goto s
t:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = W
	*(*int64)(unsafe.Add(a, uint32(c+12))) = W
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 5376
	aZ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = a0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = n
	*(*int32)(unsafe.Add(a, uint32(c+24))) = q
	L = i + 208
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = N
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH&32767 | aI<<15
	goto u
w:
	if j == 0 {
		goto b
	}
	if l == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aK&32767 | aL&-32768
b:
	m.StepsLeft = f
	return l
}
func Fn6259(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bk, bl, bm, bn, bo, p, bp, bq, br, bs, bt, bu, f, n, T int32
	var aq, ar, A, bv, bw, bx, by, bz, bA, bB, t, bC, as, at, U, u int32
	var bD, au, bE, av, k, bF, bG, bH, bI, bJ, g, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, c, v, V, B, W, aw, ax, ay, X, bT, bU, bV int32
	var bW, bX, bY, bZ, Y, b0, b1, az, b2, b3, b4, aA, aB, b5, b6, C int32
	var D, Z, aa, b7, aC, b8, b9, aD, ca, aE, cb, cc, aF, cd, ce, cf int32
	var E, ab, ac, ad, cg, ch, aG, ci, aH, cj, aI, aJ, aK, aL, aM, ck int32
	var cl, cm, cn, co, cp, h, cq, cr, cs, ct, cu, cv, cw, aN, l, F int32
	var cx, G, w, cy, cz, ae, cA, cB, cC, cD, cE, aO, cF, cG, aP, aQ int32
	var cH, cI, cJ, cK, cL, cM, cN, aR, cO, cP, aS, cQ, aT, H, x, cR int32
	var cS, aU, cT, cU, cV, cW, cX, cY, cZ, c0, c1, aV, c2, c3, c4, aW int32
	var aX, c5, aY, y, c6, c7, o, c8, c9, da, db, dc, i, dd, de, df int32
	var dg, dh, di, dj, dk, dl, d, z, af, I, ag, aZ, a0, a1, ah, dm int32
	var dn, do, dp, dq, dr, ds, ai, dt, du, a2, dv, dw, dx, a3, a4, dy int32
	var dz, J, K, aj, ak, dA, a5, dB, dC, a6, dD, a7, dE, dF, a8, dG int32
	var dH, dI, L, al, am, an, dJ, dK, a9, dL, ba, dM, bb, bc, bd, be int32
	var bf, dN, dO, dP, dQ, dR, dS, j, dT, dU, dV, dW, dX, bg, bh, dY int32
	var dZ, ao, d0, ap, q, d1, d2, d3, d4, N, d5, d6, d7, e, d8, O int32
	var d9, ea, bi, eb, ec, P, Q, R, S, ed, ee, ef, eg, eh, ei, r int32
	var ej, ek, el int32
	var bj int64
	s = 0
	bk = m.G1
	if bk == 2 {
		goto j
	}
	f = l0
	n = l1
	T = s
	aq = s
	ar = s
	A = s
k:
	bv = m.G1
	if bv == 2 {
		goto l
	}
	t = s
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	U = aq
	u = ar
o:
	bD = m.G1
	if n != 0 {
		goto p
	}
	au = 1
q:
	if au != 0 {
		goto r
	}
s:
	cv = m.G1
	if cv == 0 {
		goto t
	}
	l = T
	F = U
u:
	cx = m.G1
	if cx == 0 {
		goto v
	}
	G = F
	w = A
w:
	cy = m.G1
	if cy == 0 {
		goto x
	}
y:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
	aY = G
A:
	y = aY
c:
	c6 = m.G1
	if c6 == 0 {
		goto B
	}
C:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(t == 2) != 0 {
		goto D
	}
E:
	dX = m.G1
	if dX == 0 {
		goto a
	}
	bg = y
	bh = w
F:
	dY = m.G1
	if dY == 0 {
		goto G
	}
	ap = l
	q = bg
H:
	d1 = m.G1
	if d1 == 0 {
		goto I
	}
	N = ap
J:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(t == 3) != 0 {
		goto K
	}
	e = N
L:
	d8 = m.G1
	if d8 == 0 {
		goto M
	}
N:
	O = e
d:
	d9 = m.G1
	if d9 == 0 {
		goto O
	}
a:
	ec = m.G1
	if ec == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	br = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = bp
	n = bu
	T = bq
	aq = br
	ar = bs
	A = bt
	goto k
b:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = S
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = R
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 24
	m.StepsLeft = b
	return 0
l:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	t = bB
	goto m
n:
	as = m.G0
	at = as - 16
	m.G0 = at
	U = as
	u = at
	goto o
p:
	au = bD
	goto q
r:
	bE = m.G1
	av = 0
	if base.B2i32(bE == av)|base.B2i32(t == av) != 0 {
		goto Q
	}
R:
	cu = m.G1
	if cu == 0 {
		goto a
	}
	goto s
Q:
	k = 0
	bF = m.G1
	if bF == 2 {
		goto S
	}
	c = f
	v = k
	V = 16885371
	B = k
	W = k
	aw = k
	ax = k
	ay = k
	X = k
T:
	bT = m.G1
	if bT == 2 {
		goto U
	}
	Y = k
V:
	b0 = m.G1
	if b0 == 0 {
		goto W
	}
	C = v
	D = aw
	Z = ax
	aa = ay
X:
	b7 = m.G1
	aC = 0
	if base.B2i32(b7 == aC)|base.B2i32(Y == aC) != 0 {
		goto Y
	}
	aD = C
Z:
	ca = m.G1
	if ca == 0 {
		goto aa
	}
	E = c
	ab = aD
	ac = W
	ad = X
ab:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(Y == 1) != 0 {
		goto ac
	}
	aH = E
ad:
	cj = m.G1
	if cj == 0 {
		goto ae
	}
e:
	ct = m.G1
	if ct == 1 {
		P = T
		Q = U
		R = A
		S = 0
		goto b
	}
	goto R
S:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 36
	bJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bK
	v = bS
	V = bL
	B = bM
	W = bN
	aw = bO
	ax = bP
	ay = bQ
	X = bR
	goto T
f:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aM
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aL
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 36
	goto e
U:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	Y = bZ
	goto V
W:
	b1 = m.G0
	az = b1 - 16
	m.G0 = az
	if v != 0 {
		goto af
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	b4 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aA = b3 - b4
	aB = c + 144
ag:
	b5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	b6 = *(*int32)(unsafe.Add(a, uint32(c+180)))
	C = b6
	D = az
	Z = aA
	aa = b5
	goto X
af:
	b2 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aA = b2
	aB = v + 8
	goto ag
Y:
	m.StepsLeft = b - 1
	b8 = Fn5032(m, C)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aI = c
		aJ = C
		aK = W
		aL = X
		aM = 0
		goto f
	}
	aD = b8
	goto Z
aa:
	aE = c + 240
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	cc = cb | 4096
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(cc)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	aF = c + 260
	cd = *(*int32)(unsafe.Add(a, uint32(aF)))
	ce = *(*int32)(unsafe.Add(a, uint32(c+152)))
	cf = *(*int32)(unsafe.Add(a, uint32(c+156)))
	E = cf
	ab = aF
	ac = cd
	ad = ce
	goto ab
ac:
	m.StepsLeft = b - 1
	ch = Fn3992(m, ac, ad, aa, Z, E, V, B)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ci = m.G1
	if ci == aG {
		aI = E
		aJ = ab
		aK = ac
		aL = ad
		aM = aG
		goto f
	}
	aH = ch
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aH
	m.G0 = D + 16
	goto e
t:
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = int32(uint32(cw)>>8) & 127
	l = aN
	F = base.B2i32(uint32(aN-14) < 3)
	goto u
v:
	if F != 0 {
		bg = F
		bh = A
		goto F
	}
	G = 16922759
	w = l - 113
	goto w
x:
	switch w {
	case 0:
		y = G
		goto c
	case 1:
		goto ah
	default:
	}
	goto y
ah:
	y = 16918203
	goto c
z:
	ae = 0
	cA = m.G1
	if cA == 2 {
		goto ai
	}
	aP = ae
	aQ = ae
aj:
	cH = m.G1
	if cH == 2 {
		goto ak
	}
	aR = ae
al:
	cO = m.G1
	if cO == 0 {
		goto am
	}
	H = aP
	x = aQ
an:
	cR = m.G1
	if cR == 0 {
		goto ao
	}
ap:
	cS = m.G1
	aU = 0
	if base.B2i32(cS == aU)|base.B2i32(aR == aU) != 0 {
		goto aq
	}
ar:
	cU = m.G1
	if cU == 0 {
		goto as
	}
at:
	cV = m.G1
	if cV == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = 1
	c5 = m.G1
	if c5 == aX {
		P = l
		Q = G
		R = w
		S = aX
		goto b
	}
	aY = aW
	goto A
ai:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(aO)))
	cG = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = cG
	aQ = cF
	goto aj
av:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = x
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = H
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 8
	aW = 0
	goto g
ak:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aR = cN
	goto al
am:
	cP = m.G0
	aS = cP - 16
	m.G0 = aS
	if uint32(l) <= 111 {
		goto aw
	}
	aT = 0
ax:
	H = aT
	x = aS
	goto an
aw:
	cQ = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[49])))
	aT = cQ
	goto ax
ao:
	if H != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4013(m, 16907063, x)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto av
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.G0 = x + 16
	aW = H
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(u))) = y
	goto C
D:
	o = 0
	c8 = m.G1
	if c8 == 2 {
		goto ay
	}
	d = f
	z = o
	af = 16818136
	I = u
	ag = o
	aZ = o
	a0 = o
	a1 = o
	ah = o
az:
	dm = m.G1
	if dm == 2 {
		goto aA
	}
	ai = o
aB:
	dt = m.G1
	if dt == 0 {
		goto aC
	}
	J = z
	K = aZ
	aj = a0
	ak = a1
aD:
	dA = m.G1
	a5 = 0
	if base.B2i32(dA == a5)|base.B2i32(ai == a5) != 0 {
		goto aE
	}
	a6 = J
aF:
	dD = m.G1
	if dD == 0 {
		goto aG
	}
	L = d
	al = a6
	am = ag
	an = ah
aH:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(ai == 1) != 0 {
		goto aI
	}
	ba = L
aJ:
	dM = m.G1
	if dM == 0 {
		goto aK
	}
h:
	dW = m.G1
	if dW == 1 {
		P = l
		Q = y
		R = w
		S = 2
		goto b
	}
	goto E
ay:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 36
	dc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	de = *(*int32)(unsafe.Add(a, uint32(i)+8))
	df = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	di = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = dd
	z = dl
	af = de
	I = df
	ag = dg
	aZ = dh
	a0 = di
	a1 = dj
	ah = dk
	goto az
i:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = bf
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = be
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 36
	goto h
aA:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	ai = ds
	goto aB
aC:
	du = m.G0
	a2 = du - 16
	m.G0 = a2
	if z != 0 {
		goto aL
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d+40)))
	dx = *(*int32)(unsafe.Add(a, uint32(d+36)))
	a3 = dw - dx
	a4 = d + 144
aM:
	dy = *(*int32)(unsafe.Add(a, uint32(a4)))
	dz = *(*int32)(unsafe.Add(a, uint32(d+180)))
	J = dz
	K = a2
	aj = a3
	ak = dy
	goto aD
aL:
	dv = *(*int32)(unsafe.Add(a, uint32(z+12)))
	a3 = dv
	a4 = z + 8
	goto aM
aE:
	m.StepsLeft = b - 1
	dB = Fn5032(m, J)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bb = d
		bc = J
		bd = ag
		be = ah
		bf = 0
		goto i
	}
	a6 = dB
	goto aF
aG:
	a7 = d + 240
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	dF = dE | 4096
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(dF)
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	a8 = d + 260
	dG = *(*int32)(unsafe.Add(a, uint32(a8)))
	dH = *(*int32)(unsafe.Add(a, uint32(d+152)))
	dI = *(*int32)(unsafe.Add(a, uint32(d+156)))
	L = dI
	al = a8
	am = dG
	an = dH
	goto aH
aI:
	m.StepsLeft = b - 1
	dK = Fn3992(m, am, an, ak, aj, L, af, I)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dL = m.G1
	if dL == a9 {
		bb = L
		bc = al
		bd = am
		be = an
		bf = a9
		goto i
	}
	ba = dK
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(al))) = ba
	m.G0 = K + 16
	goto h
G:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+224))))
	if dZ&1 != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+168)))
	if ao == 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ao+24)))
	ap = d0
	q = ao
	goto H
I:
	if ap == 0 {
		goto aN
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(f+172)))
	d3 = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if d2 <= d3 {
		goto aO
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(f+204)))
	N = d4
	goto J
aN:
	O = q
	goto d
aO:
	O = q
	goto d
K:
	m.StepsLeft = b - 1
	d6 = Fn5868(m, N, 114, 56)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		P = N
		Q = q
		R = bh
		S = 3
		goto b
	}
	e = d6
	goto L
M:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = bj
	*(*int64)(unsafe.Add(a, uint32(e+12))) = bj
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 29184
	*(*int32)(unsafe.Add(a, uint32(e+48))) = q
	*(*int32)(unsafe.Add(a, uint32(e+28))) = e
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+168))) = e
	goto N
O:
	ea = *(*int32)(unsafe.Add(a, uint32(f+172)))
	*(*int32)(unsafe.Add(a, uint32(O+52))) = ea
	bi = O + 28
	eb = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = n
	*(*int32)(unsafe.Add(a, uint32(eb+24))) = n
	goto a
P:
	m.G0 = u + 16
	m.StepsLeft = b
	return n
}
func Fn6419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aQ, aR, aS, aT, aU, c, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var i, d, F, ad, ae, af, ag, ah, ai, a4, a5, a6, a7, a8, a9, ba int32
	var r, bb, bc, n, s, bd, aj, G, be, H, ak, I, al, bf, t, bg int32
	var J, bh, bi, am, bj, an, bk, ao, u, ap, bl, bm, aq, ar, bn, bo int32
	var K, bp, as, k, at, L, j, N, O, P, Q, bq, br, bs, o, bt int32
	var au, R, bu, av, bv, bw, bx, v, by, bz, bA, bB, bC, bD, aw, bE int32
	var bF, w, S, bG, bH, bI, bJ, bK, bL, bM, bN, ax, bO, bP, ay, bQ int32
	var bR, bS, bT, bU, bV, bW, az, bX, bY, bZ, aA, aB, b0, p, b1, b2 int32
	var b3, T, b4, aC, aD, U, V, b5, x, b6, b7, b8, b9, ca, g, cb int32
	var cc, cd, ce, cf, cg, ch, ci, q, l, y, z, A, B, W, aE, cj int32
	var ck, cl, cm, cn, co, cp, X, cq, cr, C, aF, cs, ct, cu, aG, cv int32
	var D, aH, aI, cw, aJ, aK, cx, cy, Y, cz, E, cA, cB, aL, cC, aM int32
	var cD, aN, aO, cE, cF, cG, cH, cI, cJ, h, cK, cL, cM, Z, cN, aP int32
	var cO, aa, ab, ac, cP, cQ, cR, cS, cT, cU, e, cV, cW, cX int32
	f = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	i = l0
	d = l1
	F = l2
	ad = f
	ae = f
	af = f
	ag = f
	ah = f
	ai = f
h:
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	r = f
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	k = d
	at = f
	L = ad
	j = ae
	N = af
	O = ag
	P = ah
	Q = ai
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	o = N
n:
	bt = m.G1
	if o != 0 {
		goto o
	}
	au = 1
p:
	R = 0
	bu = m.G1
	if base.B2i32(bu == R)|base.B2i32(r == R) != 0 {
		goto q
	}
	av = R
r:
	if av != 0 {
		goto s
	}
t:
	bw = m.G1
	if bw == 0 {
		goto u
	}
	v = k
v:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
	p = v
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	aC = p
	aD = o
z:
	U = aC
	V = aD
A:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(r == 2) != 0 {
		goto B
	}
	aP = U
C:
	cO = m.G1
	if cO == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 36
	aU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i = aV
	d = aW
	F = aX
	ad = a3
	ae = aY
	af = aZ
	ag = a0
	ah = a1
	ai = a2
	goto h
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ac
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 36
	m.StepsLeft = b
	return 0
i:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	r = ba
	goto j
k:
	bc = m.G0
	n = bc - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s&8192 != 0 {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aj = bd
F:
	if s&2048 != 0 {
		goto G
	}
	G = 0
	be = m.G0
	H = be - 16
	m.G0 = H
	ak = *(*int32)(unsafe.Add(a, _consts[9]))
	if ak == G {
		goto H
	}
	t = ak
I:
	if t != 0 {
		goto J
	}
K:
	J = t
c:
	m.StepsLeft = b - 1
	bh = Fn4448(m, J)
	a = m.M
	b = m.StepsLeft
	am = bh
L:
	m.StepsLeft = b - 1
	Fn4543(m, am, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = H + 16
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	an = bj
M:
	if an&8192 != 0 {
		goto N
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ao = bk
O:
	u = i + 20
	ap = i + 16
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bl&1 == 0 {
		goto P
	}
	aq = u
Q:
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ar
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bn&1 == 0 {
		goto R
	}
	K = u
S:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	as = 0
	k = K
	at = base.B2i32(bp&8 == as)
	L = ar
	j = n
	N = as
	O = aq
	P = aj
	Q = ao
	goto l
E:
	aj = int32(uint32(s)>>15) & 127
	goto F
G:
	an = s
	goto M
T:
	bi = *(*int32)(unsafe.Add(a, uint32(t+328)))
	am = bi
	goto L
H:
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = I
	if I == 0 {
		J = G
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if al == 0 {
		J = G
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(al+12)))
	t = bf
	goto I
J:
	bg = *(*int32)(unsafe.Add(a, _consts[10]))
	if bg == 0 {
		goto T
	}
	goto K
N:
	ao = d + 12
	goto O
P:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	aq = bm
	goto Q
R:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	K = bo
	goto S
m:
	if at != 0 {
		U = k
		V = N
		goto A
	}
	br = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+2)))
	o = bs & 64
	goto n
o:
	au = bt
	goto p
q:
	av = au
	goto r
s:
	m.StepsLeft = b - 1
	Fn6407(m, i, k)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		aa = k
		ab = o
		ac = 0
		goto a
	}
	goto t
u:
	bx = *(*int32)(unsafe.Add(a, _consts[50]))
	v = bx
	goto v
w:
	bz = m.G1
	if bz == 2 {
		goto U
	}
	w = i
	S = v
V:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto W
	}
	ax = 0
X:
	if base.B2i32(bG == 0)|base.B2i32(ax == 0) != 0 {
		goto Y
	}
	ay = w
Z:
	bQ = m.G1
	if bQ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = 1
	b0 = m.G1
	if b0 == aB {
		aa = v
		ab = o
		ac = aB
		goto a
	}
	p = aA
	goto x
U:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	bF = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	w = bE
	S = bF
	goto V
ab:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(az))) = w
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = S
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	aA = 0
	goto d
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ax = bN
	goto X
Y:
	m.StepsLeft = b - 1
	bO = Fn8485(m, w, S, 2)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto ab
	}
	ay = bO
	goto Z
aa:
	aA = ay
	goto d
y:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if b2&32 != 0 {
		goto ac
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	T = b3
ad:
	b4 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	aC = T
	aD = b4
	goto z
ac:
	T = p + 12
	goto ad
B:
	x = 0
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	q = L
	l = O
	y = P
	z = Q
	A = F
	B = x
	W = V
	aE = x
af:
	cj = m.G1
	if cj == 2 {
		goto ag
	}
	X = x
ah:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto ai
	}
	C = l
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aF != 3 {
		goto ak
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C+4)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+20)))
	C = cu
	goto aj
b:
	cN = m.G1
	if cN == 1 {
		aa = U
		ab = V
		ac = 2
		goto a
	}
	aP = Z
	goto C
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 32
	ca = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+28))
	q = cb
	l = cc
	y = cd
	z = ce
	A = cf
	B = cg
	W = ch
	aE = ci
	goto af
e:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aO
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = D
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 32
	Z = 0
	goto b
ag:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	X = cp
	goto ah
ai:
	D = aE
	aH = x
al:
	if aH != 0 {
		goto am
	}
	aI = 1
an:
	if aI != 0 {
		goto ao
	}
	E = q
ap:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(X == 1) != 0 {
		goto aq
	}
	aM = E
ar:
	cD = m.G1
	if cD == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	D = aG
	aH = base.B2i32(cv&1 == 0)
	goto al
at:
	aG = 10
	goto f
ak:
	if aF == 2 {
		goto at
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C+4)))
	aG = cs
	goto f
am:
	aI = cq
	goto an
ao:
	cw = m.G1
	aJ = 0
	if base.B2i32(cw == aJ)|base.B2i32(X == aJ) != 0 {
		goto au
	}
	Y = q
av:
	cz = m.G1
	if cz == 0 {
		goto aw
	}
	E = Y
	goto ap
au:
	aK = 0
	m.StepsLeft = b - 1
	cx = Fn8841(m, q, l, D, y, z, A, B, aK)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aN = q
		aO = aK
		goto e
	}
	Y = cx
	goto av
aw:
	Z = Y
	goto b
aq:
	m.StepsLeft = b - 1
	cB = Fn8842(m, E, l, D, y, z, A, B, W)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cC = m.G1
	if cC == aL {
		aN = E
		aO = aL
		goto e
	}
	aM = cB
	goto ar
as:
	Z = aM
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = j + 4
	m.G0 = j + 16
	m.StepsLeft = b
	return aP
}
func Fn6430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aB, aC, aD, aE, aF, d, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, g, O, c, e, P, q, ah, ai, aj, r, aQ, aR, aS, aT, aU int32
	var aV, aW, n, aX, aY, Q, ak, o, R, D, aZ, a0, al, am, S, h int32
	var i, a1, E, T, U, a2, an, a3, a4, ao, a5, ap, a6, F, G, aq int32
	var H, a7, a8, I, J, K, a9, ba, bb, bc, bd, be, j, bf, bg, bh int32
	var bi, bj, bk, bl, L, V, W, X, Y, Z, aa, bm, bn, bo, bp, bq int32
	var br, bs, bt, ar, bu, bv, as, bw, bx, by, bz, bA, bB, bC, k, bD int32
	var bE, bF, at, au, bG, ab, bH, p, s, t, u, v, bI, bJ, bK, ac int32
	var ad, ae, af, ag, bL, bM, N, bN, bO, bP, av, aw, ax, ay, az, aA int32
	var bQ, bR, bS, w, x, y, z, A, B, C, bT, bU, bV, bW, bX, bY int32
	var f, bZ, b0, b1 int32
	l = 0
	aB = m.G1
	if aB == 2 {
		goto d
	}
	g = l0
	O = l1
	c = l2
	e = l3
	P = l4
	q = l
	ah = l
	ai = l
	aj = l
	r = l
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	n = l
g:
	aX = m.G1
	if aX == 0 {
		goto h
	}
	o = ah
	R = ai
	D = aj
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	S = q
	h = o
	i = r
k:
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	U = S
m:
	a2 = m.G1
	an = 0
	if base.B2i32(a2 == an)|base.B2i32(n == an) != 0 {
		goto n
	}
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	ao = U
q:
	a5 = m.G1
	if a5 == 0 {
		goto r
	}
	I = c
	J = e
	K = ao
s:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	ab = I
u:
	bH = m.G1
	if bH == 0 {
		goto v
	}
	p = ab
	s = J
	t = K
	u = h
	v = i
b:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	ac = p
	ad = s
	ae = t
	af = u
	ag = v
z:
	bL = m.G1
	if bL == 0 {
		goto A
	}
	N = g
B:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(n == 3) != 0 {
		goto C
	}
D:
	bP = m.G1
	if bP == 0 {
		goto E
	}
	av = N
	aw = ac
	ax = ad
	ay = ae
	az = af
	aA = ag
F:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(n == 4) != 0 {
		goto G
	}
H:
	bS = m.G1
	if bS == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 40
	aF = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aG
	O = aP
	c = aH
	e = aI
	P = aJ
	q = aK
	ah = aL
	ai = aM
	aj = aN
	r = aO
	goto e
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = C
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 40
	m.StepsLeft = b
	return 0
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	n = aW
	goto g
h:
	aY = m.G0
	Q = aY - 16
	m.G0 = Q
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ak
	o = base.B2i32(c == 0)
	R = Q
	D = ak
	goto i
j:
	if o != 0 {
		p = c
		s = e
		t = q
		u = o
		v = r
		goto b
	}
	if c&3 != 0 {
		p = c
		s = e
		t = q
		u = o
		v = r
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0&31 != 12 {
		p = c
		s = e
		t = q
		u = o
		v = r
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+16)))
	am = al & -2
	S = am
	h = am
	i = al
	goto k
l:
	E = S
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 18074624 {
		ao = E
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if T != 0 {
		E = T
		goto J
	}
	U = T
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, h, 18074624)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		w = g
		x = c
		y = e
		z = U
		A = h
		B = i
		C = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ap = c + 20
	if i&1 == 0 {
		goto K
	}
	F = ap
L:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 10 {
		ac = F
		ad = e
		ae = G
		af = h
		ag = i
		goto z
	}
	if e != 2 {
		goto M
	}
	aq = 0
N:
	*(*int32)(unsafe.Add(a, uint32(D+80))) = aq
	H = *(*int32)(unsafe.Add(a, uint32(F+16)))
	a7 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if a7 == 0 {
		av = g
		aw = H
		ax = e
		ay = G
		az = h
		aA = i
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H+12)))
	I = H
	J = a8
	K = G
	goto s
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	F = a6
	goto L
M:
	aq = e
	goto N
t:
	ba = m.G1
	if ba == 2 {
		goto O
	}
	L = D
	V = K
	W = J
	X = g
	Y = O
	Z = I
	aa = P
P:
	bm = m.G1
	bn = m.G1
	if bn == 2 {
		goto Q
	}
	ar = 0
R:
	if base.B2i32(bm == 0)|base.B2i32(ar == 0) != 0 {
		goto S
	}
	as = L
T:
	bw = m.G1
	if bw == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	au = 1
	bG = m.G1
	if bG == au {
		w = g
		x = I
		y = J
		z = K
		A = h
		B = i
		C = au
		goto a
	}
	ab = at
	goto u
O:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 28
	be = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+24))
	L = bf
	V = bg
	W = bh
	X = bi
	Y = bj
	Z = bk
	aa = bl
	goto P
V:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aa
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 28
	at = 0
	goto c
Q:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ar = bt
	goto R
S:
	m.StepsLeft = b - 1
	bu = Fn8643(m, L, V, W, X, Y, Z, aa)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto V
	}
	as = bu
	goto T
U:
	at = as
	goto c
v:
	m.G0 = R + 16
	m.StepsLeft = b
	return ab
w:
	m.StepsLeft = b - 1
	Fn4020(m, p, 16892237)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		w = g
		x = p
		y = s
		z = t
		A = u
		B = v
		C = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	N = bM
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, N, 16786094, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		w = N
		x = ac
		y = ad
		z = ae
		A = af
		B = ag
		C = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn4013(m, 16955806, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		w = av
		x = aw
		y = ax
		z = ay
		A = az
		B = aA
		C = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aN, aO, aP, aQ, aR, g, aS, aT, aU, aV, aW, aX, aY, al, l int32
	var j, x, y, am, an, aZ, a0, a1, a2, a3, a4, a5, k, a6, a7, ao int32
	var a8, a9, P, ba, ap, d, c, Q, h, bb, bc, bd, z, aq, be, ar int32
	var R, as, bf, bg, n, bh, at, S, bi, bj, bk, bl, bm, e, bn, bo int32
	var bp, bq, br, bs, bt, bu, T, U, V, W, A, X, au, av, bv, bw int32
	var bx, by, bz, bA, bB, aw, bC, bD, B, o, bE, bF, ax, C, Y, Z int32
	var aa, bG, ay, bH, bI, az, bJ, bK, bL, bM, bN, bO, bP, f, bQ, bR int32
	var bS, aA, bT, ab, bU, D, aB, bV, bW, aC, ac, aD, bX, bY, E, bZ int32
	var b0, aE, b1, aF, F, p, b2, q, b3, b4, b5, G, ad, H, I, ae int32
	var b6, b7, b8, b9, ca, cb, J, cc, cd, ce, cf, K, af, ag, ah, cg int32
	var ch, ci, cj, ck, cl, cm, cn, aG, aH, co, cp, aI, cq, cr, cs, ct int32
	var cu, cv, cw, L, cx, cy, cz, aJ, cA, ai, cB, N, r, aj, cC, cD int32
	var aK, cE, cF, ak, cG, cH, cI, aL, aM, cJ, s, t, u, v, w, cK int32
	var cL, cM, cN, cO, cP, i, cQ, cR, cS int32
	O = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	al = l0
	l = l1
	j = l2
	x = l3
	y = l4
	am = O
	an = O
g:
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	k = O
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	d = al
	c = l
	Q = am
	h = an
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	n = Q
m:
	bh = m.G1
	at = 0
	if base.B2i32(bh == at)|base.B2i32(k == at) != 0 {
		goto n
	}
	ab = d
o:
	bU = m.G1
	if bU == 0 {
		F = ab
		p = n
		goto p
	}
	D = ab
	aB = n
q:
	bV = m.G1
	if bV == 0 {
		goto r
	}
	E = aB
s:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	aF = D
u:
	F = aF
	p = E
p:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	q = j
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	I = F
	ae = p
y:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	ai = c
A:
	cB = m.G1
	if cB == 0 {
		aM = ai
		goto B
	}
	N = I
	r = ai
	aj = ae
C:
	cC = m.G1
	if cC == 0 {
		goto D
	}
E:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	ak = N
G:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(k == 4) != 0 {
		goto H
	}
	aL = r
I:
	aM = aL
B:
	cJ = m.G1
	if cJ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 28
	aR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = aS
	l = aY
	j = aT
	x = aU
	y = aV
	am = aW
	an = aX
	goto g
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = w
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 28
	m.StepsLeft = b
	return 0
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	k = a5
	goto i
j:
	a7 = m.G0
	ao = a7 - 16
	m.G0 = ao
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if a8&32 != 0 {
		goto K
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l+20)))
	P = a9
L:
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	ap = *(*int32)(unsafe.Add(a, uint32(P+4)))
	d = ap
	c = ba
	Q = base.B2i32(ap == 0)
	h = ao
	goto k
K:
	P = l + 12
	goto L
l:
	if Q != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc&31 != 12 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+16)))
	z = bd & -2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 18074496 {
		D = d
		aB = z
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if aq != 0 {
		z = aq
		goto M
	}
b:
	be = m.G0
	ar = 16
	R = be - ar
	m.G0 = R
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = as
	bf = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	bg = Fn8587(m, bf)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + ar
	n = base.B2i32(bg != 0)
	goto m
n:
	S = 0
	bi = m.G1
	if bi == 2 {
		goto N
	}
	T = d
	U = 3569
	V = j
	W = x
	A = y
	X = n
	au = S
	av = S
O:
	bv = m.G1
	if bv == 2 {
		goto P
	}
	aw = S
Q:
	bC = m.G1
	if bC == 0 {
		goto R
	}
	C = A
	Y = X
	Z = au
	aa = av
S:
	bG = m.G1
	ay = 0
	if base.B2i32(bG == ay)|base.B2i32(aw == ay) != 0 {
		goto T
	}
	az = C
U:
	bJ = m.G1
	if bJ == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bT = m.G1
	if bT == 1 {
		s = d
		t = c
		u = j
		v = n
		w = 0
		goto a
	}
	ab = aA
	goto o
N:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 32
	bm = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	T = bn
	U = bo
	V = bp
	W = bq
	A = br
	X = bs
	au = bu
	av = bt
	goto O
W:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Z
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 32
	aA = 0
	goto d
P:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aw = bB
	goto Q
R:
	bD = m.G0
	B = bD - 16
	m.G0 = B
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if A != 2 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	bE = *(*int32)(unsafe.Add(a, uint32(o+8)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	if X != 0 {
		goto Z
	}
	ax = 0
aa:
	C = o
	Y = ax
	Z = bF
	aa = B
	goto S
X:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(o+80))) = A
	goto Y
Z:
	ax = 3
	goto aa
T:
	m.StepsLeft = b - 1
	bH = Fn8768(m, C, T, U, V, W, Y, Z)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto W
	}
	az = bH
	goto U
V:
	m.G0 = aa + 16
	aA = az
	goto d
r:
	bW = m.G0
	aC = 16
	ac = bW - aC
	m.G0 = ac
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aD
	bX = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	m.StepsLeft = b - 1
	bY = Fn8587(m, bX)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aC
	E = base.B2i32(bY != 0)
	goto s
t:
	m.StepsLeft = b - 1
	b0 = Fn6421(m, D, j, x, y, E)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b1 = m.G1
	if b1 == aE {
		s = D
		t = c
		u = j
		v = E
		w = aE
		goto a
	}
	aF = b0
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	q = base.B2i32(c == 0)
	goto w
x:
	if q != 0 {
		H = p
		goto c
	}
	if c&3 != 0 {
		H = p
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b4&31 != 12 {
		H = p
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = b5 & -2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 18074496 {
		N = F
		r = c
		aj = G
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if ad != 0 {
		G = ad
		goto ab
	}
	H = ad
c:
	I = h + 12
	ae = H
	goto y
z:
	b7 = m.G1
	if b7 == 2 {
		goto ac
	}
	K = c
	af = 3569
	ag = 1
	ah = I
ad:
	cg = m.G1
	ch = m.G1
	if ch == 2 {
		goto ae
	}
	aG = 0
af:
	if base.B2i32(cg == 0)|base.B2i32(aG == 0) != 0 {
		goto ag
	}
	aI = K
ah:
	cq = m.G1
	if cq == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cA = m.G1
	if cA == 1 {
		s = I
		t = c
		u = q
		v = ae
		w = 2
		goto a
	}
	ai = aJ
	goto A
ac:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 16
	cb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(J)))
	cd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cc
	af = cd
	ag = ce
	ah = cf
	goto ad
aj:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ah
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	aJ = 0
	goto e
ae:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aG = cn
	goto af
ag:
	aH = 1
	m.StepsLeft = b - 1
	co = Fn8649(m, K, af, ag, ah, aH)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aH {
		goto aj
	}
	aI = co
	goto ah
ai:
	aJ = aI
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	goto E
F:
	aK = 1
	m.StepsLeft = b - 1
	cE = Fn3065(m, aK, h)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == aK {
		s = N
		t = r
		u = q
		v = aj
		w = 3
		goto a
	}
	ak = cE
	goto G
H:
	m.StepsLeft = b - 1
	cH = Fn6419(m, r, ak, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		s = ak
		t = r
		u = q
		v = aj
		w = 4
		goto a
	}
	aL = cH
	goto I
J:
	m.G0 = h + 16
	m.StepsLeft = b
	return aM
}
func Fn6517(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bq, br, bs, bt, bu, bv, bw, v, bx, by, bz, bA, bB, bC, bD int32
	var ay, bE, az, bF, bG, w, bH, aA, bI, Z, bJ, aB, bK, bL, x, bM int32
	var aC, bN, bO, bP, bQ, bR, l, bS, bT, bU, bV, bW, aa, ab, aD, ac int32
	var ad, bX, bY, bZ, b0, b1, b2, b3, n, b4, b5, aE, o, b6, aF, ae int32
	var b7, b8, b9, ca, cb, aG, cc, cd, aH, af, ce, cf, cg, ch, ci, cj int32
	var ck, ag, cl, cm, y, cn, aI, co, cp, d, cq, cr, ah, cs, ct, aJ int32
	var cu, cv, cw, aK, aL, aM, cx, cy, cz, cA, cB, cC, aN, cD, cE, cF int32
	var aO, cG, e, cH, aP, aQ, p, aR, ai, cI, aj, cJ, cK, cL, z, A int32
	var h, cM, q, cN, cO, cP, cQ, cR, i, cS, cT, cU, cV, cW, cX, B int32
	var ak, aS, aT, aU, aV, cY, cZ, c0, c1, c2, c3, c4, aW, c5, aX, aY int32
	var c6, aZ, a0, a1, al, a2, C, am, a3, an, c7, c8, a4, f, ao, c9 int32
	var da, db, dc, dd, a5, ap, aq, de, a6, a7, df, dg, dh, ar, a8, a9 int32
	var di, dj, dk, dl, dm, dn, do, dp, j, dq, dr, ds, D, ba, dt, bb int32
	var du, as, dv, E, bc, dw, at, bd, be, F, G, H, dx, dy, dz, au int32
	var dA, av, dB, dC, dD, dE, dF, aw, dG, dH, dI, c, bf, r, dJ, dK int32
	var dL, dM, dN, dO, dP, s, dQ, t, dR, I, J, K, dS, bg, dT, bh int32
	var dU, dV, dW, bi, k, dX, dY, L, bj, dZ, bk, d0, d1, d2, bl, d3 int32
	var N, O, d4, bm, d5, d6, d7, P, Q, d8, d9, ea, R, S, T, eb int32
	var ec, ed, ee, ef, eg, ax, eh, ei, ej, ek, el, U, V, W, X, Y int32
	var em, en, eo, ep, eq, er, u, es, et, eu, bn, ev, bo, ew, ex, ey int32
	var ez, eA, eB, bp, eC, eD, eE, eF, eG int32
	_, _ = ct, df
	g = 0
	bq = m.G1
	if bq == 2 {
		goto k
	}
	v = l0
l:
	bx = m.G1
	if bx == 2 {
		goto m
	}
	ay = g
n:
	bE = m.G1
	if bE == 0 {
		goto o
	}
	x = v
p:
	bM = m.G1
	aC = 0
	if base.B2i32(bM == aC)|base.B2i32(ay == aC) != 0 {
		goto q
	}
	bo = x
r:
	ew = m.G1
	if ew == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	v = bw
	goto l
t:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + bp
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = x
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + bp
	m.StepsLeft = b
	return 0
m:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ay = bD
	goto n
o:
	az = v + 20
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if bF&1 == 0 {
		goto u
	}
	w = az
v:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bH == 3 {
		goto w
	}
	aB = w
x:
	bK = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	x = bL
	goto p
u:
	bG = *(*int32)(unsafe.Add(a, uint32(az)))
	w = bG
	goto v
w:
	aA = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(bI+20)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bJ == 3 {
		aA = Z
		goto y
	}
	aB = Z
	goto x
q:
	bN = m.G1
	if bN == 2 {
		goto z
	}
	aa = x
	ab = g
	aD = g
	ac = g
	ad = g
A:
	bX = m.G1
	if bX == 2 {
		goto B
	}
	n = g
C:
	b4 = m.G1
	if b4 == 0 {
		goto D
	}
	o = aD
E:
	b6 = m.G1
	aF = 0
	if base.B2i32(b6 == aF)|base.B2i32(n == aF) != 0 {
		goto F
	}
	e = ab
G:
	cH = m.G1
	if cH == 0 {
		goto H
	}
	aQ = ac
I:
	p = aa
	aR = aQ
	ai = ad
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = m.G1
	if cI == 0 {
		goto K
	}
	z = p
	A = aR
	h = ai
L:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(n == 1) != 0 {
		goto M
	}
	bb = z
N:
	du = m.G1
	if du == 0 {
		goto O
	}
	bd = bb
	be = A
P:
	F = bd
	G = be
	H = h
g:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(n == 2) != 0 {
		goto Q
	}
	au = F
R:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(n == 3) != 0 {
		goto S
	}
T:
	el = m.G1
	if el == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ev = m.G1
	if ev == 1 {
		goto t
	}
	bo = bn
	goto r
z:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aa = bS
	ab = bW
	aD = bT
	ac = bU
	ad = bV
	goto A
a:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = Y
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = X
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 20
	bn = 0
	goto h
B:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	n = b3
	goto C
D:
	b5 = m.G0
	aE = b5 - 16
	m.G0 = aE
	o = aE
	goto E
F:
	ae = 0
	b7 = m.G1
	if b7 == 2 {
		goto V
	}
	aH = ae
	af = ae
W:
	ce = m.G1
	if ce == 2 {
		goto X
	}
	ag = ae
Y:
	cl = m.G1
	if cl == 0 {
		goto Z
	}
	y = aH
aa:
	cn = m.G1
	aI = 0
	if base.B2i32(cn == aI)|base.B2i32(ag == aI) != 0 {
		goto ab
	}
	d = y
ac:
	cq = m.G1
	if cq == 0 {
		goto ad
	}
	ah = af
ae:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ag == 1) != 0 {
		goto af
	}
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cG = m.G1
	if cG == 1 {
		U = aa
		V = ab
		W = ac
		X = ad
		Y = 0
		goto a
	}
	e = aO
	goto G
V:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 8
	cb = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(aG)))
	cd = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = cc
	af = cd
	goto W
j:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aM
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aK
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aL
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	aO = 0
	goto i
X:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	ag = ck
	goto Y
Z:
	cm = *(*int32)(unsafe.Add(a, _consts[51]))
	y = cm
	goto aa
ab:
	m.StepsLeft = b - 1
	co = Fn4463(m, y, 8, 40)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		aK = y
		aL = af
		aM = 0
		goto j
	}
	d = co
	goto ac
ad:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cr | 16777216
	ah = d + 16
	goto ae
af:
	m.StepsLeft = b - 1
	ct = Fn7450(m, ah, 17968592, 0)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cu = m.G1
	if cu == aJ {
		aK = d
		aL = ah
		aM = aJ
		goto j
	}
	goto ag
ah:
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cw | 32768
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	aO = d
	goto i
H:
	aP = e + 4
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	aQ = aP
	goto I
K:
	aj = p + 8
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if cK&16 != 0 {
		F = p
		G = aj
		H = ai
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p+4)))
	z = cL
	A = aj
	h = o + 12
	goto L
M:
	q = 0
	cN = m.G1
	if cN == 2 {
		goto ai
	}
	B = z
	ak = h
	aS = q
	aT = q
	aU = q
	aV = q
aj:
	cY = m.G1
	if cY == 2 {
		goto ak
	}
	aW = q
al:
	c5 = m.G1
	if c5 == 0 {
		goto am
	}
	a0 = B
	a1 = aS
	al = aT
	a2 = aV
an:
	C = a0
	am = a1
	a3 = aU
	an = a2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = m.G1
	if c7 == 0 {
		goto ap
	}
	f = am
	ao = a3
aq:
	c9 = m.G1
	if c9 == 0 {
		goto ar
	}
	ap = f
	aq = ao
as:
	de = m.G1
	a6 = 0
	if base.B2i32(de == a6)|base.B2i32(aW == a6) != 0 {
		goto at
	}
b:
	dh = m.G1
	if dh == 0 {
		goto au
	}
av:
	dj = m.G1
	if dj == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = 1
	dt = m.G1
	if dt == ba {
		U = z
		V = e
		W = A
		X = h
		Y = ba
		goto a
	}
	bb = D
	goto N
ai:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 24
	cR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(i)))
	cT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	B = cS
	ak = cT
	aS = cU
	aT = cX
	aU = cV
	aV = cW
	goto aj
ax:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = a7
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = al
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 24
	D = 0
	goto c
ak:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aW = c4
	goto al
am:
	if B == 0 {
		goto ay
	}
	aX = B + 4
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	if c6 == 0 {
		goto az
	}
	aZ = 0
	a0 = aZ
	a1 = aY
	al = aX
	a2 = aZ
	goto an
ay:
	D = 0
	goto c
az:
	D = 1
	goto c
ap:
	c8 = *(*int32)(unsafe.Add(a, uint32(am+24)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c8+C)))
	f = a4
	ao = base.B2i32(a4 == 0)
	goto aq
ar:
	if ao != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	da = Fn7954(m, f)
	a = m.M
	b = m.StepsLeft
	if da == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	db = Fn6412(m, f)
	a = m.M
	b = m.StepsLeft
	if db != 0 {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if f&1 != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	dd = Fn7945(m, f)
	a = m.M
	b = m.StepsLeft
	a5 = dd
aB:
	ap = a5
	aq = dc
	goto as
aA:
	a5 = f<<8 | 14
	goto aB
at:
	a7 = 0
	m.StepsLeft = b - 1
	df = Fn4749(m, aq, ap, 4761, a7)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto ax
	}
	goto b
au:
	ar = an + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	di = base.B2i32(uint32(ar) < uint32(a9))
	if uint32(ar) < uint32(a9) {
		C = C + 4
		am = a8
		a3 = di
		an = ar
		goto ao
	}
	goto av
aw:
	D = 1
	goto c
O:
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	E = dv & 2
	if E != 0 {
		F = as
		G = E
		H = h
		goto g
	}
	bc = 4
	dw = *(*int32)(unsafe.Add(a, uint32(as-bc)))
	at = *(*int32)(unsafe.Add(a, uint32(dw&-4+bc)))
	if at != 0 {
		p = at
		aR = E
		ai = h
		goto J
	}
	bd = at
	be = E
	goto P
Q:
	m.StepsLeft = b - 1
	dy = Fn4785(m, e)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		U = F
		V = e
		W = G
		X = H
		Y = 2
		goto a
	}
	au = dy
	goto R
S:
	av = 0
	dB = m.G1
	if dB == 2 {
		goto aC
	}
	c = e
	bf = av
	r = av
aD:
	dJ = m.G1
	if dJ == 2 {
		goto aE
	}
	s = av
aF:
	dQ = m.G1
	if dQ != 0 {
		goto aG
	}
	t = base.B2i32(c == 0)
aH:
	dR = m.G1
	if dR == 0 {
		goto aI
	}
	J = t
	K = r
aJ:
	dS = m.G1
	if K != 0 {
		goto aK
	}
	bg = 1
aL:
	if bg != 0 {
		goto aM
	}
	k = J
aN:
	dX = m.G1
	dY = m.G1
	if dY != 0 {
		goto aO
	}
	L = base.B2i32(uint32(k) < 33554432)
aP:
	if L != 0 {
		goto aQ
	}
	bj = 1
aR:
	if bj != 0 {
		goto aS
	}
aT:
	d2 = m.G1
	if d2 == 0 {
		goto aU
	}
	N = k
	O = L
aV:
	d4 = m.G1
	if O != 0 {
		goto aW
	}
	bm = 1
aX:
	if bm != 0 {
		goto aY
	}
aZ:
	d7 = m.G1
	if d7 == 0 {
		goto d
	}
	P = N
	Q = O
f:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(s == 3) != 0 {
		goto a0
	}
a1:
	ea = m.G1
	if ea == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ek = m.G1
	if ek == 1 {
		U = au
		V = e
		W = G
		X = H
		Y = 3
		goto a
	}
	goto T
aC:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 12
	dF = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	dH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	c = dG
	bf = dH
	r = dI
	goto aD
e:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = T
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = c
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = S
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 12
	goto d
aE:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	s = dP
	goto aF
aG:
	t = bf
	goto aH
aI:
	if t != 0 {
		P = t
		Q = r
		goto f
	}
	if c&3 != 0 {
		P = t
		Q = r
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&2048 != 0 {
		P = I
		Q = r
		goto f
	}
	J = I
	K = base.B2i32(I&16415 != 16389)
	goto aJ
aK:
	bg = dS
	goto aL
aM:
	dT = m.G1
	bh = 0
	if base.B2i32(dT == bh)|base.B2i32(s == bh) != 0 {
		goto a3
	}
a4:
	dV = m.G1
	if dV != 0 {
		goto a5
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = dW
a6:
	k = bi
	goto aN
a3:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		R = J
		S = K
		T = 0
		goto e
	}
	goto a4
a5:
	bi = J
	goto a6
aO:
	L = K
	goto aP
aQ:
	bj = dX
	goto aR
aS:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(s == 1) != 0 {
		goto a7
	}
a8:
	d1 = m.G1
	if d1 == 0 {
		goto d
	}
	goto aT
a7:
	m.StepsLeft = b - 1
	Fn4734(m, c, 2624, 0)
	a = m.M
	b = m.StepsLeft
	bk = 1
	d0 = m.G1
	if d0 == bk {
		R = k
		S = L
		T = bk
		goto e
	}
	goto a8
aU:
	if k&32768 != 0 {
		bl = c + 16
		m.StepsLeft = b - 1
		Fn7459(m, bl)
		a = m.M
		b = m.StepsLeft
		d3 = *(*int32)(unsafe.Add(a, uint32(c)))
		N = bl
		O = base.B2i32(d3&-33521664 != 32768)
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k & 16809983
	goto d
aW:
	bm = d4
	goto aX
aY:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(s == 2) != 0 {
		goto a9
	}
ba:
	goto aZ
a9:
	m.StepsLeft = b - 1
	Fn7491(m, N)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		R = N
		S = O
		T = 2
		goto e
	}
	goto ba
a0:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		R = P
		S = Q
		T = 3
		goto e
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = o + 16
	bn = au
	goto h
s:
	m.StepsLeft = b
	return bo
}
func Fn6563(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, am, an, ao, ap, aq, c, ar, as, at, au, av, aw, ax, ay, f int32
	var i, I, J, K, L, s, N, az, aA, aB, aC, aD, aE, aF, O, aG int32
	var t, aH, aI, aJ, P, Q, u, v, w, x, R, S, aK, T, aL, aM int32
	var U, aN, j, k, y, z, A, l, aO, V, B, aP, aQ, aR, aS, aT int32
	var n, aU, aV, aW, aX, o, C, W, X, aY, aZ, a0, a1, a2, a3, a4 int32
	var Y, a5, a6, a7, D, E, a8, Z, a9, ba, aa, bb, bc, bd, be, bf int32
	var bg, bh, p, bi, bj, bk, ab, bl, q, bm, ac, bn, bo, F, h, ad int32
	var G, g, bp, r, bq, ae, br, bs, af, ag, ah, H, bt, bu, ai, bv int32
	var aj, ak, bw, bx, al, by, bz, bA, bB, bC, bD, d, bE, bF, bG int32
	e = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	f = l0
	i = l1
	I = e
	J = e
	K = e
	L = e
	s = e
	N = e
e:
	az = m.G1
	if az == 2 {
		goto f
	}
	O = e
g:
	aG = m.G1
	if aG != 0 {
		goto h
	}
	t = base.B2i32(f == 0)
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	j = f
	k = I
	y = t
	z = K
	A = L
	l = N
k:
	aO = m.G1
	V = 0
	if base.B2i32(aO == V)|base.B2i32(O == V) != 0 {
		goto l
	}
	q = s
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
a:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 32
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
	f = ar
	i = as
	I = at
	J = au
	K = av
	L = ay
	s = aw
	N = ax
	goto e
p:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 32
	m.StepsLeft = b
	return 0
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	O = aF
	goto g
h:
	t = J
	goto i
j:
	if t != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f+32))))
	if aI&1 != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	P = 4
	Q = *(*int32)(unsafe.Add(a, uint32(aJ+P)))
	u = *(*int32)(unsafe.Add(a, uint32(f+12)))
	v = -3
	w = Q + P
	x = 3
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 1
	S = v + R
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if aK != 0 {
		v = S
		w = w + 4
		x = x + R
		goto q
	}
	T = u + 16
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if aL&32 != 0 {
		goto r
	}
	U = T
s:
	aN = *(*int32)(unsafe.Add(a, uint32(u+12)))
	j = S
	k = U
	y = v + 3
	z = aN
	A = x
	l = Q
	goto k
r:
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aM
	goto s
l:
	B = 0
	aP = m.G1
	if aP == 2 {
		goto t
	}
	o = k
	C = z
	W = B
	X = B
u:
	aY = m.G1
	if aY == 2 {
		goto v
	}
	Y = B
w:
	a5 = m.G1
	if a5 == 0 {
		goto x
	}
	D = W
	E = X
y:
	a8 = m.G1
	Z = 0
	if base.B2i32(a8 == Z)|base.B2i32(Y == Z) != 0 {
		goto z
	}
	aa = o
A:
	bb = m.G1
	if bb == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bl = m.G1
	if bl == 1 {
		goto p
	}
	q = ab
	goto m
t:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aU
	C = aV
	W = aX
	X = aW
	goto u
C:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = D
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	ab = 0
	goto b
v:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	Y = a4
	goto w
x:
	a6 = *(*int32)(unsafe.Add(a, _consts[3]))
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	D = a7
	E = a6
	goto y
z:
	m.StepsLeft = b - 1
	a9 = Fn7527(m, D, o, C, E)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto C
	}
	aa = a9
	goto A
B:
	ab = aa
	goto b
n:
	ac = q + 16
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bn&32 != 0 {
		goto D
	}
	F = ac
E:
	if y < 2 {
		goto c
	}
	h = F + (k ^ -1)
	if 3 <= uint32(j) {
		goto F
	}
	ag = 1
G:
	ah = A & 3
	H = l + ag<<2 + 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	bu = 32
	*(*uint8)(unsafe.Add(a, uint32(bt+h))) = uint8(bu)
	ai = ah - 1
	if ai != 0 {
		ah = ai
		H = H + 4
		goto H
	}
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	m.StepsLeft = b
	return F
D:
	bo = *(*int32)(unsafe.Add(a, uint32(ac)))
	F = bo
	goto E
F:
	ad = j + 1
	G = 0
	g = l + 20
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g-12)))
	r = 32
	*(*uint8)(unsafe.Add(a, uint32(bp+h))) = uint8(r)
	bq = *(*int32)(unsafe.Add(a, uint32(g-8)))
	*(*uint8)(unsafe.Add(a, uint32(bq+h))) = uint8(r)
	ae = 4
	br = *(*int32)(unsafe.Add(a, uint32(g-ae)))
	*(*uint8)(unsafe.Add(a, uint32(br+h))) = uint8(r)
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(bs+h))) = uint8(r)
	af = G + ae
	if ad&-4 != af {
		G = af
		g = g + 16
		goto I
	}
	if ad&3 == 0 {
		goto c
	}
	ag = G + 5
	goto G
o:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = aj + 16
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if bw&32 != 0 {
		goto J
	}
	al = ak
K:
	m.StepsLeft = b
	return al
J:
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bx
	goto K
}
func Fn6695(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aE, aF, aG, aH, aI, s, aJ, aK, aL, aM, aN, c, t, ac, ad int32
	var u, aO, aP, aQ, aR, aS, aT, aU, f, aV, aW, ae, h, i, aX, aY int32
	var af, ag, O, d, e, aZ, z, P, Q, a0, ah, a1, a2, ai, a3, aj int32
	var a4, R, a5, a6, A, v, a7, ak, a8, a9, al, ba, S, bb, j, bc int32
	var bd, B, be, bf, C, bg, bh, bi, k, bj, am, an, bk, T, bl, bm int32
	var bn, bo, bp, U, bq, br, bs, w, ao, ap, bt, bu, bv, bw, bx, by int32
	var bz, aq, bA, ar, bB, D, E, bC, as, V, bD, bE, g, bF, W, at int32
	var bG, au, av, bH, bI, bJ, bK, bL, bM, X, bN, bO, bP, aw, bQ, Y int32
	var bR, ax, bS, F, bT, ay, bU, bV, bW, bX, bY, G, bZ, b0, b1, b2 int32
	var H, Z, aa, ab, b3, b4, b5, b6, b7, b8, b9, ca, az, aA, cb, cc int32
	var aB, cd, ce, cf, cg, ch, ci, cj, I, ck, cl, cm, aC, cn, aD, J int32
	var co, x, K, L, N, cp, cq, cr, l, n, o, p, q, cs, ct, cu int32
	var cv, cw, cx, y, cy, cz, cA int32
	r = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	c = l0
	t = r
	ac = r
	ad = r
	u = r
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	f = r
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	h = ac
	i = ad
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	O = t
	d = i
	e = u
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	Q = O
o:
	a0 = m.G1
	ah = 0
	if base.B2i32(a0 == ah)|base.B2i32(f == ah) != 0 {
		goto p
	}
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	ai = Q
s:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
	A = c
	v = ai
u:
	a7 = m.G1
	if v != 0 {
		goto v
	}
	ak = 1
w:
	if ak != 0 {
		goto x
	}
	j = v
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	B = A
A:
	be = m.G1
	if be == 0 {
		goto B
	}
	C = B
C:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	k = C
E:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)&base.B2i32(am <= k+1073741824) != 0 {
		goto F
	}
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	Y = k
H:
	bR = m.G1
	if bR == 0 {
		J = Y
		goto c
	}
	ax = Y
I:
	bS = m.G1
	if bS != 0 {
		goto J
	}
	F = h + 12
K:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	aD = F
M:
	J = aD
c:
	co = m.G1
	if co == 0 {
		goto N
	}
	x = J
	K = j
	L = d
	N = e
b:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	cr = m.G1
	if cr == 0 {
		goto Q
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
	s = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aJ
	t = aN
	ac = aK
	ad = aL
	u = aM
	goto g
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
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
	f = aU
	goto i
j:
	aW = m.G0
	ae = aW - 16
	m.G0 = ae
	h = ae
	i = base.B2i32(c == 0)
	goto k
l:
	if i != 0 {
		x = c
		K = t
		L = i
		N = u
		goto b
	}
	if c&3 != 0 {
		x = c
		K = t
		L = i
		N = u
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		x = c
		K = t
		L = i
		N = u
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ag = af & -2
	O = ag
	d = ag
	e = af
	goto m
n:
	z = O
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 18075296 {
		ai = z
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if P != 0 {
		z = P
		goto R
	}
	Q = P
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, d, 18075296)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		l = c
		n = Q
		o = d
		p = e
		q = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aj = c + 20
	if e&1 == 0 {
		goto S
	}
	R = aj
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(R+12)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a5
	a6 = *(*int32)(unsafe.Add(a, _consts[52]))
	A = R
	v = a6
	goto u
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	R = a4
	goto T
v:
	ak = a7
	goto w
x:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 1) != 0 {
		goto U
	}
	S = v
V:
	bb = m.G1
	if bb == 0 {
		goto W
	}
X:
	j = S
	goto y
U:
	m.StepsLeft = b - 1
	a9 = Fn7939(m, 16874375, 7)
	a = m.M
	b = m.StepsLeft
	al = 1
	ba = m.G1
	if ba == al {
		l = A
		n = v
		o = d
		p = e
		q = al
		goto a
	}
	S = a9
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[52])) = S
	goto X
z:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(A+24))))
	B = base.B2i32(bd != 1)
	goto A
B:
	if B != 0 {
		ax = B
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	C = bf
	goto C
D:
	m.StepsLeft = b - 1
	bh = Fn5745(m, C)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		l = C
		n = j
		o = d
		p = e
		q = 2
		goto a
	}
	k = bh
	goto E
F:
	an = 1
	J = k<<(uint(an)%32) | an
	goto c
G:
	T = 0
	bl = m.G1
	if bl == 2 {
		goto Y
	}
	w = k
	ao = T
	ap = T
Z:
	bt = m.G1
	if bt == 2 {
		goto aa
	}
	aq = T
ab:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	D = ao
	E = ap
ad:
	bC = m.G1
	as = 0
	if base.B2i32(bC == as)|base.B2i32(aq == as) != 0 {
		goto ae
	}
	g = D
af:
	bF = m.G1
	if bF == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bQ = m.G1
	if bQ == 1 {
		l = k
		n = j
		o = d
		p = e
		q = 3
		goto a
	}
	Y = aw
	goto H
Y:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(U)))
	br = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(U)+8))
	w = bq
	ao = br
	ap = bs
	goto Z
ah:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(X))) = w
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = E
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	aw = 0
	goto d
aa:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	aq = bz
	goto ab
ac:
	ar = w >> 31
	bB = *(*int32)(unsafe.Add(a, _consts[33]))
	D = bB
	E = ar ^ w - ar
	goto ad
ae:
	V = 1
	m.StepsLeft = b - 1
	bD = Fn3252(m, D, V, V)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == V {
		goto ah
	}
	g = bD
	goto af
ag:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if W&16384 != 0 {
		goto ai
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = E
	au = W
	av = 1
aj:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = av
	if w < 0 {
		goto ak
	}
al:
	aw = g
	goto d
ai:
	at = W&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	au = at
	av = E
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(g))) = au & -8193
	goto al
J:
	F = ax
	goto K
L:
	ay = 2
	bU = m.G1
	if bU == ay {
		goto am
	}
	H = ay
	Z = j
	aa = 1
	ab = F
an:
	b3 = m.G1
	b4 = m.G1
	if b4 == 2 {
		goto ao
	}
	az = 0
ap:
	if base.B2i32(b3 == 0)|base.B2i32(az == 0) != 0 {
		goto aq
	}
	aB = H
ar:
	cd = m.G1
	if cd == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cn = m.G1
	if cn == 1 {
		l = F
		n = j
		o = d
		p = e
		q = 4
		goto a
	}
	aD = aC
	goto M
am:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = bZ
	Z = b0
	aa = b1
	ab = b2
	goto an
at:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ab
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	aC = 0
	goto e
ao:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	az = ca
	goto ap
aq:
	aA = 1
	m.StepsLeft = b - 1
	cb = Fn8649(m, H, Z, aa, ab, aA)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == aA {
		goto at
	}
	aB = cb
	goto ar
as:
	aC = aB
	goto e
N:
	m.G0 = h + 16
	m.StepsLeft = b
	return J
O:
	m.StepsLeft = b - 1
	Fn4020(m, x, 16874355)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		l = x
		n = K
		o = L
		p = N
		q = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ae, af, ag, ah, ai, o, aj, ak, al, am, an, s, t, e, C int32
	var O, ao, ap, aq, ar, as, at, au, f, av, aw, u, ax, P, ay, D int32
	var az, Q, aA, R, aB, S, E, c, d, aC, T, aD, aE, p, U, aF int32
	var aG, v, aH, aI, V, aJ, w, aK, aL, F, aM, aN, aO, x, aP, W int32
	var X, aQ, G, y, q, Y, aR, H, Z, aS, I, aT, aa, aU, ab, aV int32
	var ac, J, g, h, aW, aX, aY, z, ad, aZ, a0, A, a1, a2, a3, B int32
	var a4, a5, K, a6, a7, a8, L, a9, ba, i, j, k, l, n, bb, bc int32
	var bd, be, bf, bg, r, bh, bi, bj int32
	N = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	s = l0
	t = l1
	e = l2
	C = l3
	O = N
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	f = N
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	u = O
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	E = s
	c = t
	d = u
j:
	aC = m.G1
	T = 0
	if base.B2i32(aC == T)|base.B2i32(f == T) != 0 {
		goto k
	}
l:
	aE = m.G1
	if aE != 0 {
		goto m
	}
	p = c + 4
n:
	U = E
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = m.G1
	if aF == 0 {
		goto p
	}
	v = U
q:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	w = v
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	F = w
u:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	x = F
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	X = x
y:
	aQ = m.G1
	if aQ == 0 {
		goto a
	}
	G = X
	y = c
	q = p
	Y = d
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
	J = G
	g = y
	h = Y
B:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	aY = m.G1
	if aY != 0 {
		goto E
	}
	z = g + 4
F:
	ad = J
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	A = ad
I:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	B = A
K:
	a4 = m.G1
	if a4 == 0 {
		goto L
	}
	K = B
M:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
	L = K
O:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
a:
	m.StepsLeft = b
	return
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	am = *(*int32)(unsafe.Add(a, uint32(o)+16))
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	s = aj
	t = an
	e = ak
	C = al
	O = am
	goto d
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = n
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 20
	m.StepsLeft = b
	return
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	f = au
	goto f
g:
	aw = *(*int32)(unsafe.Add(a, uint32(t+92)))
	u = base.B2i32(aw == e)
	goto h
i:
	if u != 0 {
		G = s
		y = t
		q = e
		Y = u
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if P != 0 {
		goto Q
	}
	D = 0
R:
	az = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if az == 0 {
		goto a
	}
	Q = e + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	R = aA & 1
	if R != 0 {
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = aB
T:
	E = R
	c = S
	d = D
	goto j
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(P+12)))
	D = ay
	goto R
S:
	S = Q
	goto T
k:
	m.StepsLeft = b - 1
	Fn6746(m, d, c)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		i = E
		j = c
		k = e
		l = d
		n = 0
		goto b
	}
	goto l
m:
	p = e
	goto n
p:
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	v = aG
	goto q
r:
	m.StepsLeft = b - 1
	aI = Fn6761(m, d, v)
	a = m.M
	b = m.StepsLeft
	V = 1
	aJ = m.G1
	if aJ == V {
		i = v
		j = c
		k = p
		l = d
		n = V
		goto b
	}
	w = aI
	goto s
t:
	aL = base.B2i32(w == 0)
	if w == 0 {
		goto a
	}
	F = aL
	goto u
v:
	m.StepsLeft = b - 1
	aN = Fn6635(m, d, c)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		i = F
		j = c
		k = p
		l = d
		n = 2
		goto b
	}
	x = aN
	goto w
x:
	W = base.B2i32(x != 10)
	if x != 10 {
		U = W
		goto o
	}
	X = W
	goto y
A:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(y+96))) = uint8(H)
	if C == H {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y+92))) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(G+28)))
	if Z != 0 {
		goto U
	}
	I = H
V:
	aT = *(*int32)(unsafe.Add(a, uint32(I+84)))
	if aT == 0 {
		goto a
	}
	aa = q + 20
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	ab = aU & 1
	if ab != 0 {
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = aV
X:
	J = ab
	g = ac
	h = I
	goto B
U:
	aS = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	I = aS
	goto V
W:
	ac = aa
	goto X
C:
	m.StepsLeft = b - 1
	Fn6746(m, h, g)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		i = J
		j = g
		k = q
		l = h
		n = 3
		goto b
	}
	goto D
E:
	z = q
	goto F
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	A = a0
	goto I
J:
	m.StepsLeft = b - 1
	a2 = Fn6761(m, h, A)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		i = A
		j = g
		k = z
		l = h
		n = 4
		goto b
	}
	B = a2
	goto K
L:
	a5 = base.B2i32(B == 0)
	if B == 0 {
		goto a
	}
	K = a5
	goto M
N:
	m.StepsLeft = b - 1
	a7 = Fn6635(m, h, g)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		i = K
		j = g
		k = z
		l = h
		n = 5
		goto b
	}
	L = a7
	goto O
P:
	ba = base.B2i32(L != 10)
	if L != 10 {
		ad = ba
		goto G
	}
	goto a
	goto a
}
func Fn6923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aF, aG, aH, aI, aJ, n, aK, aL, aM, aN, aO, aP, c, x, y int32
	var ab, ac, z, aQ, aR, aS, aT, aU, aV, aW, d, aX, K, A, aY, L int32
	var ad, aZ, ae, N, af, a0, ag, ah, ai, O, a1, aj, ak, a2, a3, P int32
	var al, B, a4, am, Q, R, a5, S, a6, a7, a8, a9, ba, an, bb, bc int32
	var o, ao, bd, be, bf, bg, bh, bi, bj, T, bk, ap, C, aq, bl, D int32
	var bm, ar, bn, bo, U, bp, s, as, bq, br, V, bs, bt, at, bu, au int32
	var bv, av, aw, ax, bw, bx, by, bz, bA, bB, ay, bC, bD, bE, W, az int32
	var bF, aA, p, t, e, E, bG, bH, bI, u, bJ, q, bK, aB, aC, v int32
	var F, bL, aD, bM, bN, bO, X, bP, g, bQ, f, bR, G, bS, bT, bU int32
	var Y, bV, H, Z, bW, aE, bX, bY, I, J, bZ, b0, aa, b1, b2, b3 int32
	var h, i, j, k, l, b4, b5, b6, b7, b8, b9, r, ca, cb, cc int32
	w = 0
	aF = m.G1
	if aF == 2 {
		goto f
	}
	c = l0
	x = l1
	y = l2
	ab = w
	ac = w
	z = w
g:
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	d = w
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	K = ab
	A = ac
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	O = K
m:
	a1 = m.G1
	aj = 0
	if base.B2i32(a1 == aj)|base.B2i32(d == aj) != 0 {
		goto n
	}
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	P = O
	al = A
	B = z
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	Q = c
	R = al
s:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	aA = P
u:
	p = Q
	t = aA
	e = R
	E = B
d:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
	u = t
w:
	bJ = m.G1
	if bJ != 0 {
		goto x
	}
	q = base.B2i32(2 <= uint32(p))
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	v = p
	F = u
A:
	bL = m.G1
	if F != 0 {
		goto B
	}
	aD = 1
C:
	if aD != 0 {
		goto D
	}
	g = v
E:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	G = F
G:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	Y = g
I:
	bV = m.G1
	if bV == 0 {
		goto J
	}
	H = Y
	Z = G
K:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
M:
	bY = m.G1
	if bY == 0 {
		goto N
	}
	I = H
	J = Z
b:
	bZ = m.G1
	if bZ == 0 {
		goto O
	}
	aa = I
P:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
R:
	b3 = m.G1
	if b3 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aK
	x = aP
	y = aL
	ab = aM
	ac = aN
	z = aO
	goto g
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = l
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = k
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 24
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
	d = aW
	goto i
j:
	K = base.B2i32(c <= 0)
	A = 1
	goto k
l:
	if K == 0 {
		goto T
	}
	ah = 0
	ai = base.B2i32(c < ah)
	if ai == ah {
		goto U
	}
	O = ai
	goto m
T:
	L = 2
	ad = *(*int32)(unsafe.Add(a, uint32(c<<(uint(L)%32)+x-4)))
	aZ = m.G0
	ae = 16
	N = aZ - ae
	m.G0 = N
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = af
	a0 = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	ag = Fn8587(m, a0)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ae
	if ag != 0 {
		P = L
		al = ag
		B = ad
		goto q
	}
	p = c
	t = L
	e = 0
	E = ad
	goto d
U:
	p = 0
	t = 2
	e = A
	E = z
	goto d
n:
	ak = 0
	m.StepsLeft = b - 1
	Fn8601(m, c, ak, -1)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		h = c
		i = O
		j = A
		k = z
		l = ak
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	am = c - 1
	Q = am
	R = base.B2i32(am == 0)
	goto s
t:
	S = 0
	a6 = m.G1
	if a6 == 2 {
		goto V
	}
	o = B
	ao = S
W:
	bd = m.G1
	if bd == 2 {
		goto X
	}
	T = S
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	C = ao
	aq = S
aa:
	bl = m.G1
	if bl == 0 {
		goto ab
	}
	D = C
ac:
	bm = m.G1
	ar = 0
	if base.B2i32(bm == ar)|base.B2i32(T == ar) != 0 {
		goto ad
	}
	U = o
ae:
	bp = m.G1
	if bp == 0 {
		goto af
	}
	s = U
	as = D
ag:
	bq = m.G1
	if bq == 0 {
		goto ah
	}
	V = as
ai:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(T == 1) != 0 {
		goto aj
	}
	au = s
ak:
	bv = m.G1
	if bv == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	az = 1
	bF = m.G1
	if bF == az {
		h = Q
		i = P
		j = R
		k = B
		l = az
		goto a
	}
	aA = W
	goto u
V:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	bc = *(*int32)(unsafe.Add(a, uint32(an)+4))
	o = bb
	ao = bc
	goto W
e:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ax
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	W = 0
	goto c
X:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	T = bj
	goto Y
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	C = ap
	aq = ap & 32768
	goto aa
ab:
	if aq != 0 {
		s = o
		as = C
		goto ag
	}
	D = int32(uint32(C)>>16) & 15
	goto ac
ad:
	m.StepsLeft = b - 1
	bn = Fn4745(m, o, D)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		av = o
		aw = D
		ax = 0
		goto e
	}
	U = bn
	goto ae
af:
	W = U
	goto c
ah:
	br = *(*int32)(unsafe.Add(a, uint32(s+28)))
	V = br
	goto ai
aj:
	m.StepsLeft = b - 1
	bt = Fn4745(m, s, V)
	a = m.M
	b = m.StepsLeft
	at = 1
	bu = m.G1
	if bu == at {
		av = s
		aw = V
		ax = at
		goto e
	}
	au = bt
	goto ak
al:
	W = au
	goto c
v:
	m.StepsLeft = b - 1
	bH = Fn5877(m, t)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		h = p
		i = t
		j = e
		k = E
		l = 2
		goto a
	}
	u = bH
	goto w
x:
	q = E
	goto y
z:
	if q != 0 {
		H = p
		Z = u
		goto K
	}
	if u != 0 {
		goto am
	}
	aB = 3870
an:
	if u == 1 {
		goto ao
	}
	aC = aB
ap:
	v = aC
	F = base.B2i32(e == 0)
	goto A
am:
	aB = 3869
	goto an
ao:
	aC = 3868
	goto ap
B:
	aD = bL
	goto C
D:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 3) != 0 {
		goto aq
	}
	X = v
ar:
	bP = m.G1
	if bP == 0 {
		goto as
	}
	g = X
	goto E
aq:
	m.StepsLeft = b - 1
	bN = m.T0[v].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		h = v
		i = F
		j = e
		k = q
		l = 3
		goto a
	}
	X = bN
	goto ar
as:
	m.StepsLeft = b
	return X
F:
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	if f&1 == 0 {
		goto at
	}
au:
	G = f
	goto G
at:
	if f == 0 {
		I = g
		J = f
		goto b
	}
	if f&2 != 0 {
		I = g
		J = f
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if bR&31 != 10 {
		I = g
		J = f
		goto b
	}
	goto au
H:
	m.StepsLeft = b - 1
	bT = Fn6887(m, y, G, g)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = g
		i = G
		j = e
		k = q
		l = 4
		goto a
	}
	Y = bT
	goto I
J:
	m.StepsLeft = b
	return Y
L:
	aE = 1
	m.StepsLeft = b - 1
	Fn8601(m, H, 0, aE)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == aE {
		h = H
		i = Z
		j = e
		k = q
		l = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = b0
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3993(m, aa, 16829342, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		h = aa
		i = J
		j = e
		k = q
		l = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, aT, aU, aV, aW, aX, x, aY, aZ, a0, a1, v, o, am, e, a2 int32
	var a3, a4, a5, a6, a7, a8, w, a9, y, ba, bb, p, bc, h, bd, be int32
	var bf, bg, an, bh, bi, R, bj, ao, bk, S, bl, bm, ap, q, bn, bo int32
	var aq, bp, bq, ar, as, T, br, bs, U, z, c, bt, V, bu, r, A int32
	var bv, at, bw, bx, f, by, bz, W, X, i, bA, au, av, Y, aw, bB int32
	var Z, bC, aa, ax, bD, bE, B, ab, C, D, bF, bG, bH, bI, bJ, bK int32
	var ac, bL, bM, bN, E, ad, F, bO, bP, bQ, bR, bS, bT, bU, ae, bV int32
	var ay, bW, bX, G, bY, az, bZ, b0, aA, aB, b1, b2, b3, b4, b5, b6 int32
	var af, b7, b8, b9, aC, aD, ca, ag, cb, aE, s, d, t, cc, aF, cd int32
	var u, aG, aH, aI, j, aJ, aK, H, I, aL, aM, aN, g, k, l, n int32
	var ce, J, ah, ai, aj, cf, aO, cg, ch, aP, aQ, aR, aS, ci, cj, ak int32
	var ck, cl, cm, K, L, N, O, P, cn, co, cp, cq, cr, cs, Q, ct int32
	var cu, cv int32
	al = 0
	aT = m.G1
	if aT == 2 {
		goto j
	}
	v = l0
	o = l1
	am = l2
	e = al
k:
	a2 = m.G1
	if a2 == 2 {
		goto l
	}
	w = al
m:
	a9 = m.G1
	if a9 != 0 {
		goto n
	}
	y = base.B2i32(2 <= uint32(v))
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	z = v
	c = y
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	r = z
	A = o
s:
	bv = m.G1
	at = 0
	if base.B2i32(bv == at)|base.B2i32(w == at) != 0 {
		goto t
	}
	f = A
u:
	by = m.G1
	if by == 0 {
		goto v
	}
	B = r
	ab = f
	C = c
	D = e
w:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(w == 1) != 0 {
		goto x
	}
	ag = B
y:
	cb = m.G1
	if cb == 0 {
		goto z
	}
	aE = ag
	s = ab
	d = C
	t = D
A:
	cc = m.G1
	if cc == 0 {
		goto B
	}
	aL = aE
	aM = s
	aN = t
C:
	g = aL
	k = aM
	l = d
	n = aN
a:
	ce = m.G1
	if ce == 0 {
		goto D
	}
	J = g
	ah = k
	ai = l
	aj = n
E:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(w == 2) != 0 {
		goto F
	}
G:
	ch = m.G1
	if ch == 0 {
		goto H
	}
	aP = J
	aQ = ah
	aR = ai
	aS = aj
I:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	ak = aP
K:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(w == 3) != 0 {
		goto L
	}
M:
	cm = m.G1
	if cm == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 16
	aX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	v = aY
	o = a1
	am = aZ
	e = a0
	goto k
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = P
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = K
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	m.StepsLeft = b
	return 0
l:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	w = a8
	goto m
n:
	y = am
	goto o
p:
	if y != 0 {
		J = v
		ah = o
		ai = y
		aj = e
		goto E
	}
	bb = m.G0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bb-16)+12)) = p
	bc = *(*int32)(unsafe.Add(a, uint32(p+8)))
	h = bc
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if bd != 0 {
		goto P
	}
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg&2147418113 == 1717960705 {
		goto R
	}
	an = h + 28
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	bi = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if uint32(an) < uint32(bh+bi<<2) {
		h = an
		goto O
	}
c:
	ar = p + 68
S:
	as = 2
	T = *(*int32)(unsafe.Add(a, uint32(ar)))
	if T == 0 {
		U = as
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	if br&126976 != 8192 {
		U = as
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T+12)))
	U = bs
f:
	z = base.B2i32(v != 1)
	c = U
	goto q
g:
	ar = q - 8
	goto S
d:
	bn = *(*int32)(unsafe.Add(a, uint32(p - -64)))
	if bn == q {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = 5
	if bo&aq != aq {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+1)))
	if bq&1 == 0 {
		goto g
	}
	goto c
R:
	bm = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if ap == 0 {
		goto c
	}
	q = ap
	goto d
T:
	R = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bj&2 != 0 {
		q = R
		goto d
	}
	ao = R
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ao-4)))
	S = bk & -4
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bl&2 == 0 {
		ao = S
		goto U
	}
	q = S
	goto d
P:
	be = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if be != 0 {
		goto T
	}
	goto Q
r:
	if z != 0 {
		aE = z
		s = o
		d = c
		t = e
		goto A
	}
	V = 2
	if c == V {
		g = V
		k = o
		l = c
		n = e
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	r = V
	A = bu
	goto s
t:
	m.StepsLeft = b - 1
	bw = Fn6944(m, c, A)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		K = r
		L = A
		N = c
		O = e
		P = 0
		goto b
	}
	f = bw
	goto u
v:
	bz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bz == 0 {
		aP = r
		aQ = f
		aR = c
		aS = e
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if W <= f {
		g = r
		k = f
		l = c
		n = e
		goto a
	}
	if f < 0 {
		goto V
	}
	i = f
W:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bA&32 == 0 {
		goto X
	}
	aw = 2
	bB = *(*int32)(unsafe.Add(a, uint32(c+44)))
	Z = *(*int32)(unsafe.Add(a, uint32(bB+i<<(uint(aw)%32))))
	if Z == -1 {
		g = aw
		k = i
		l = c
		n = Z
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aa = Z
	ax = bC
Y:
	bD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(i<<2+ax)))
	B = bE - aa
	ab = i
	C = bD
	D = aa
	goto w
V:
	X = f + W
	if X <= 0 {
		g = r
		k = X
		l = c
		n = e
		goto a
	}
	i = X
	goto W
X:
	au = 2
	av = c + 36
	Y = *(*int32)(unsafe.Add(a, uint32(av+i<<(uint(au)%32))))
	if Y == -1 {
		g = au
		k = i
		l = c
		n = Y
		goto a
	}
	aa = Y
	ax = av + W<<2
	goto Y
x:
	bG = m.G1
	if bG == 2 {
		goto Z
	}
	E = C
	ad = D
	F = B
aa:
	bO = m.G1
	if bO == 2 {
		goto ab
	}
	ae = 0
ac:
	bV = m.G1
	ay = 0
	if base.B2i32(bV == ay)|base.B2i32(ae == ay) != 0 {
		goto ad
	}
	G = F
ae:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(ae == 1) != 0 {
		goto af
	}
ag:
	b0 = m.G1
	if b0 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = 1
	ca = m.G1
	if ca == aD {
		K = B
		L = ab
		N = C
		O = D
		P = aD
		goto b
	}
	ag = aC
	goto y
Z:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ac)))
	bM = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	E = bL
	ad = bM
	F = bN
	goto aa
i:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aB
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aA
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	aC = 0
	goto h
ab:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ae = bU
	goto ac
ad:
	m.StepsLeft = b - 1
	bW = Fn7622(m, E, ad, F)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aA = F
		aB = 0
		goto i
	}
	G = bW
	goto ae
af:
	m.StepsLeft = b - 1
	Fn7608(m, G, E)
	a = m.M
	b = m.StepsLeft
	az = 1
	bZ = m.G1
	if bZ == az {
		aA = G
		aB = az
		goto i
	}
	goto ag
ah:
	aC = G
	goto h
z:
	m.StepsLeft = b
	return ag
B:
	aF = 2
	if d == aF {
		g = aF
		k = s
		l = d
		n = t
		goto a
	}
	if d == 0 {
		H = s
		I = t
		goto e
	}
	if d&3 != 0 {
		H = s
		I = t
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	u = cd
	aG = s
	aH = t
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = u | 4096
	if aI == u {
		H = aG
		I = aH
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = base.B2i32(j == u)
	if j == u {
		goto aj
	}
	aK = j
ak:
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if u != j {
		u = j
		aG = j
		aH = aJ
		goto ai
	}
	H = j
	I = aJ
e:
	aL = d
	aM = H
	aN = I
	goto C
aj:
	aK = aI
	goto ak
D:
	m.StepsLeft = b
	return g
F:
	aO = 1
	m.StepsLeft = b - 1
	Fn8601(m, J, 0, aO)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == aO {
		K = J
		L = ah
		N = ai
		O = aj
		P = 2
		goto b
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = cj
	goto K
L:
	m.StepsLeft = b - 1
	Fn3993(m, ak, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		K = ak
		L = aQ
		N = aR
		O = aS
		P = 3
		goto b
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7048(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a2, a3, a4, a5, a6, d, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, c, g, ai, z, l, A, W, n, o, p, q, bi, bj, bk int32
	var bl, bm, bn, bo, r, bp, bq, B, br, aj, bs, i, j, bt, ak, al int32
	var bu, bv, bw, bx, by, am, bz, bA, C, an, bB, bC, bD, bE, bF, bG int32
	var bH, ao, bI, bJ, X, bK, ap, bL, bM, aq, bN, bO, bP, bQ, bR, bS int32
	var bT, ar, bU, bV, bW, as, bX, k, bY, D, bZ, b0, at, au, s, t int32
	var u, v, av, w, h, aw, b1, b2, Y, b3, Z, b4, b5, ax, ay, b6 int32
	var b7, aa, az, b8, E, F, b9, ca, cb, cc, cd, ce, ab, cf, cg, ch int32
	var G, ac, H, ci, cj, ck, cl, cm, cn, co, ad, cp, aA, cq, cr, I int32
	var cs, aB, ct, cu, aC, aD, cv, cw, cx, cy, cz, cA, ae, cB, cC, cD int32
	var aE, aF, cE, aG, x, y, cF, cG, cH, af, cI, aH, ag, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, cJ, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, cK, cL, ah, cM, cN, cO, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, cP, cQ, cR, cS, cT, cU, e, cV, cW, cX int32
	f = 0
	a2 = m.G1
	if a2 == 2 {
		goto f
	}
	c = l0
	g = l1
	ai = f
	z = f
	l = f
	A = f
	W = f
	n = f
	o = f
	p = f
	q = f
g:
	bi = m.G1
	if bi == 2 {
		goto h
	}
	r = f
i:
	bp = m.G1
	if bp == 0 {
		goto j
	}
	B = ai
k:
	br = m.G1
	if br == 0 {
		goto l
	}
	i = B
	j = W
m:
	bt = m.G1
	ak = 0
	if base.B2i32(bt == ak)|base.B2i32(r == ak) != 0 {
		goto n
	}
	k = A
o:
	bY = m.G1
	if bY != 0 {
		goto p
	}
	D = base.B2i32(i <= g)
q:
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	at = i
	au = D
	s = n
	t = o
	u = p
	v = q
s:
	av = g
	w = at
	h = au
	aw = l
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	Y = av
v:
	b3 = m.G1
	if b3 == 0 {
		goto w
	}
	E = Y
	F = aw
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(r == 1) != 0 {
		goto y
	}
	aG = E
z:
	x = F
	y = aG
b:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(r == 2) != 0 {
		goto A
	}
	af = y
B:
	cI = m.G1
	if cI == 0 {
		goto C
	}
	aI = w
	aJ = h
D:
	aK = af
	aL = aI
	aM = aJ
	aN = x
	aO = s
	aP = t
	aQ = u
	aR = v
E:
	cJ = m.G1
	if cJ == 0 {
		goto F
	}
	aS = aK
	aT = aL
	aU = aM
	aV = aN
	aW = k
	aX = j
	aY = aO
	aZ = aP
	a0 = aQ
	a1 = aR
G:
	cK = m.G1
	if cK == 0 {
		goto H
	}
	ah = c
I:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(r == 3) != 0 {
		goto J
	}
K:
	cO = m.G1
	if cO == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 44
	a6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	be = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = a7
	g = bh
	ai = a8
	z = a9
	l = ba
	A = bb
	W = bc
	n = bd
	o = be
	p = bf
	q = bg
	goto g
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = V
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = U
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 44
	m.StepsLeft = b
	return 0
h:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	r = bo
	goto i
j:
	bq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	B = base.B2i32(bq == 0)
	goto k
l:
	if B != 0 {
		aS = g
		aT = B
		aU = z
		aV = l
		aW = A
		aX = W
		aY = n
		aZ = o
		a0 = p
		a1 = q
		goto G
	}
	aj = c + 28
	bs = *(*int32)(unsafe.Add(a, uint32(aj)))
	i = bs
	j = aj
	goto m
n:
	al = 0
	bu = m.G1
	if bu == 2 {
		goto M
	}
	C = i
	an = al
N:
	bB = m.G1
	if bB == 2 {
		goto O
	}
	ao = al
P:
	bI = m.G1
	if bI == 0 {
		goto Q
	}
	X = an
R:
	bK = m.G1
	ap = 0
	if base.B2i32(bK == ap)|base.B2i32(ao == ap) != 0 {
		goto S
	}
	aq = C
T:
	bN = m.G1
	if bN == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bX = m.G1
	if bX == 1 {
		J = c
		K = g
		L = i
		N = z
		O = l
		P = A
		Q = j
		R = n
		S = o
		T = p
		U = q
		V = 0
		goto a
	}
	k = as
	goto o
M:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(am)))
	bA = *(*int32)(unsafe.Add(a, uint32(am)+4))
	C = bz
	an = bA
	goto N
V:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = C
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = X
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	as = 0
	goto c
O:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ao = bH
	goto P
Q:
	bJ = *(*int32)(unsafe.Add(a, _consts[22]))
	X = bJ
	goto R
S:
	m.StepsLeft = b - 1
	bL = Fn3063(m, X, C)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto V
	}
	aq = bL
	goto T
U:
	as = aq
	goto c
p:
	D = z
	goto q
r:
	if D != 0 {
		aK = g
		aL = i
		aM = D
		aN = l
		aO = n
		aP = o
		aQ = p
		aR = q
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	at = i - g
	au = g << 2
	s = b0
	t = c + 36
	u = c + 44
	v = c + 48
	goto s
u:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Y = b2 & 32
	goto v
w:
	if Y == 0 {
		goto W
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = *(*int32)(unsafe.Add(a, uint32(h+b5)))
	ay = base.B2i32(ax != -1)
	if ay == 0 {
		x = ay
		y = 2
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = ax
	az = b6
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(az+h)))
	E = aa
	F = b8 - aa
	goto x
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = Z
	az = t + b7<<2
	goto X
W:
	Z = *(*int32)(unsafe.Add(a, uint32(c+h+36)))
	b4 = base.B2i32(Z != -1)
	if Z != -1 {
		goto Y
	}
	x = b4
	y = 2
	goto b
y:
	ca = m.G1
	if ca == 2 {
		goto Z
	}
	G = s
	ac = E
	H = F
aa:
	ci = m.G1
	if ci == 2 {
		goto ab
	}
	ad = 0
ac:
	cp = m.G1
	aA = 0
	if base.B2i32(cp == aA)|base.B2i32(ad == aA) != 0 {
		goto ad
	}
	I = H
ae:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ad == 1) != 0 {
		goto af
	}
ag:
	cu = m.G1
	if cu == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = 1
	cE = m.G1
	if cE == aF {
		J = c
		K = E
		L = w
		N = h
		O = F
		P = k
		Q = j
		R = s
		S = t
		T = u
		U = v
		V = aF
		goto a
	}
	aG = aE
	goto z
Z:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	G = cf
	ac = cg
	H = ch
	goto aa
e:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aD
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = G
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aC
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 12
	aE = 0
	goto d
ab:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ad = co
	goto ac
ad:
	m.StepsLeft = b - 1
	cq = Fn7622(m, G, ac, H)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aC = H
		aD = 0
		goto e
	}
	I = cq
	goto ae
af:
	m.StepsLeft = b - 1
	Fn7608(m, I, G)
	a = m.M
	b = m.StepsLeft
	aB = 1
	ct = m.G1
	if ct == aB {
		aC = I
		aD = aB
		goto e
	}
	goto ag
ah:
	aE = I
	goto d
A:
	m.StepsLeft = b - 1
	cG = Fn3077(m, k, y)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		J = c
		K = y
		L = w
		N = h
		O = x
		P = k
		Q = j
		R = s
		S = t
		T = u
		U = v
		V = 2
		goto a
	}
	af = cG
	goto B
C:
	aH = h + 4
	ag = w - 1
	if ag != 0 {
		av = af
		w = ag
		h = aH
		aw = x
		goto t
	}
	aI = ag
	aJ = aH
	goto D
F:
	m.StepsLeft = b
	return k
H:
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = cL
	goto I
J:
	m.StepsLeft = b - 1
	Fn3993(m, ah, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		J = ah
		K = aS
		L = aT
		N = aU
		O = aV
		P = aW
		Q = aX
		R = aY
		S = aZ
		T = a0
		U = a1
		V = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ay, az, aA, aB, aC, f, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var j, k, c, r, N, O, P, Q, z, aM, aN, aO, aP, aQ, aR, aS int32
	var A, aT, aU, e, o, aV, aW, s, aX, t, aY, R, u, aZ, B, l int32
	var S, T, U, V, C, W, X, Y, D, Z, aa, a0, p, ab, a1, a2 int32
	var v, w, a3, ac, a4, a5, n, a6, E, a7, ad, x, a8, ae, a9, af int32
	var ba, y, bb, ag, ah, F, bc, ai, d, aj, bd, G, be, ak, H, bf int32
	var bg, bh, bi, bj, al, am, an, bk, ao, ap, I, J, g, bl, aq, ar int32
	var K, L, bm, as, bn, at, au, av, aw, bo, bp, bq, br, bs, bt, h int32
	var bu, bv, bw int32
	var q, ax int64
	i = 0
	ay = m.G1
	if ay == 2 {
		goto h
	}
	j = l0
	k = l1
	c = l2
	r = l3
	N = i
	O = i
	P = i
	Q = i
	z = i
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	A = i
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	e = N
	o = P
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	v = O
	w = Q
o:
	a3 = m.G1
	ac = 0
	if base.B2i32(a3 == ac)|base.B2i32(A == ac) != 0 {
		goto p
	}
	n = v
q:
	a6 = m.G1
	if a6 != 0 {
		goto r
	}
	E = base.B2i32(0 <= n)
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	x = c
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(A == 1) != 0 {
		goto v
	}
	y = n
w:
	bb = m.G1
	if bb|y == 0 {
		al = x
		am = r
		an = y
		goto x
	}
	ag = x
	ah = r
	F = y
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	al = ag
	am = ah
	an = F
x:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	aq = an
	ar = o
B:
	K = aq
	L = ar
d:
	bm = m.G1
	if bm == 0 {
		goto C
	}
D:
	as = K
E:
	bn = m.G1
	if bn == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 36
	aC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aD
	k = aL
	c = aE
	r = aF
	N = aG
	O = aH
	P = aI
	Q = aJ
	z = aK
	goto i
e:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aw
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = av
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 36
	m.StepsLeft = b
	return 0
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	A = aS
	goto k
l:
	m.StepsLeft = b - 1
	aU = Fn9848(m, 44)
	a = m.M
	b = m.StepsLeft
	e = aU
	o = 0
	goto m
n:
	if e == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	q = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = q
	*(*int64)(unsafe.Add(a, uint32(e+12))) = q
	*(*int64)(unsafe.Add(a, uint32(e+20))) = q
	*(*int64)(unsafe.Add(a, uint32(e+28))) = q
	*(*int64)(unsafe.Add(a, uint32(e+36))) = q
	if c&3 == 0 {
		l = c
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aW == 0 {
		goto H
	}
	s = c + 1
	if s&3 == 0 {
		l = s
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aX == 0 {
		p = s
		goto c
	}
	t = c + 2
	if t&3 == 0 {
		l = t
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aY == 0 {
		p = t
		goto c
	}
	R = 3
	u = c + R
	if u&R == 0 {
		l = u
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aZ == 0 {
		p = u
		goto c
	}
	B = c + 4
	if B&3 != 0 {
		p = B
		goto c
	}
	l = B
b:
	S = l - 5
	T = l - 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 4
	V = S + U
	C = T + U
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = C
		goto I
	}
	Y = V
	D = C
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = Y + Z
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a0 != 0 {
		Y = aa
		D = D + Z
		goto J
	}
	p = aa
c:
	ab = p - c
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+44)))
	v = a2
	w = ab + c
	goto o
G:
	K = -5
	L = o
	goto d
H:
	ab = 0
	goto K
p:
	m.StepsLeft = b - 1
	a4 = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, 18108848, c, w)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		at = c
		au = v
		av = z
		aw = 0
		goto e
	}
	n = a4
	goto q
r:
	E = z
	goto s
t:
	if E != 0 {
		x = 0
		goto u
	}
	ad = k + 44
	*(*int32)(unsafe.Add(a, uint32(ad))) = w
	*(*int32)(unsafe.Add(a, uint32(k+40))) = c
	ag = c
	ah = ad
	F = n
	goto y
v:
	ae = 0
	m.StepsLeft = b - 1
	a9 = Fn7185(m, e, n, ae, ae, k)
	a = m.M
	b = m.StepsLeft
	af = 1
	ba = m.G1
	if ba == af {
		at = x
		au = n
		av = E
		aw = af
		goto e
	}
	y = a9
	goto w
z:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if ai == 0 {
		goto f
	}
	d = ai
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(aj-8) {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn7158(m, be)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn9849(m, d)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		d = ak
		goto L
	}
f:
	K = F
	L = o
	goto d
a:
	m.StepsLeft = b - 1
	Fn9849(m, d)
	a = m.M
	b = m.StepsLeft
	goto f
N:
	bj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn7158(m, bj)
	a = m.M
	b = m.StepsLeft
	goto a
O:
	bi = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn9849(m, bi)
	a = m.M
	b = m.StepsLeft
	goto a
P:
	bh = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn7158(m, bh)
	a = m.M
	b = m.StepsLeft
	goto a
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn7158(m, bg)
	a = m.M
	b = m.StepsLeft
	goto a
R:
	H = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if H == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn9849(m, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, H)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	switch aj {
	case 0:
	case 1:
		goto R
	default:
		goto a
	case 4:
		goto O
	case 5:
		goto Q
	case 6:
		goto P
	case 7:
		goto N
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bd == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if G == 0 {
		goto a
	}
	if G == d+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9849(m, G)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	ao = -1
	switch am - 42 {
	case 0:
		I = al
		J = ao
	case 1:
		goto S
	default:
		as = -11
		goto E
	case 8:
		goto T
	}
g:
	m.StepsLeft = b - 1
	g = Fn9848(m, 44)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 5
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(g+24))) = ax
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 1
	*(*int32)(unsafe.Add(a, uint32(g+16))) = J
	*(*int32)(unsafe.Add(a, uint32(g+12))) = I
	*(*int64)(unsafe.Add(a, uint32(g+32))) = ax
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bl
	aq = 0
	ar = g
	goto B
T:
	ap = 2
	I = ap
	J = ap
	goto g
S:
	I = 1
	J = ao
	goto g
U:
	m.StepsLeft = b
	return -5
C:
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	goto D
F:
	m.StepsLeft = b
	return as
}
func Fn7338(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bg, bh, bi, bj, bk, r, bl, bm, bn, bo, bp, bq, c, ax, ad int32
	var ae, ay, g, br, bs, bt, bu, bv, bw, bx, f, by, bz, az, aA, x int32
	var J, bA, aB, af, bB, aC, aD, K, h, bC, aE, ag, bD, bE, bF, bG int32
	var bH, y, bI, bJ, bK, bL, bM, ah, ai, L, aF, aG, bN, bO, bP, bQ int32
	var bR, bS, bT, aH, bU, bV, aj, aI, bW, bX, bY, ak, al, bZ, aJ, b0 int32
	var b1, aK, b2, b3, b4, b5, b6, b7, b8, z, b9, ca, cb, aL, cc, e int32
	var cd, aM, ce, aN, cf, aO, am, i, cg, ch, aP, ci, aQ, cj, s, ck int32
	var cl, aR, aS, N, an, j, cm, O, ao, ap, cn, co, cp, aT, cq, aq int32
	var cr, aU, cs, A, B, ct, aV, cu, C, cv, cw, cx, cy, cz, P, cA int32
	var cB, cC, cD, d, aW, D, Q, cE, cF, cG, cH, cI, cJ, cK, E, cL int32
	var t, cM, ar, aX, aY, aZ, R, u, v, cN, as, a0, cO, a1, cP, cQ int32
	var cR, a2, cS, a3, cT, F, cU, cV, cW, a4, cX, cY, G, H, I, cZ int32
	var c0, c1, a5, a6, a7, c2, c3, at, c4, c5, c6, S, T, U, V, W int32
	var c7, c8, c9, da, db, dc, X, dd, de, df, a8, dg, a9, au, dh, ba int32
	var di, dj, dk, dl, dm, dn, do, bb, dp, dq, dr, ds, dt, du, dv, bc int32
	var dw, dx, Y, dy, bd, dz, dA, av, dB, dC, dD, dE, dF, dG, be, dH int32
	var dI, dJ, dK, dL, bf, dM, aw, dN, Z, dO, dP, dQ, aa, ab, ac, dR int32
	var dS, dT, k, l, n, o, p, dU, dV, dW, dX, dY, dZ, w, d0, d1 int32
	var d2 int32
	_ = cW
	q = 0
	bg = m.G1
	if bg == 2 {
		goto k
	}
	c = l0
	ax = q
	ad = q
	ae = q
	ay = q
	g = q
l:
	br = m.G1
	if br == 2 {
		goto m
	}
	f = q
n:
	by = m.G1
	if by == 0 {
		goto o
	}
	K = ax
	h = ay
p:
	bC = m.G1
	aE = 0
	if base.B2i32(bC == aE)|base.B2i32(f == aE) != 0 {
		goto q
	}
	e = ae
r:
	cd = m.G1
	if cd == 0 {
		goto s
	}
	am = K
	i = ad
t:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	aQ = am
v:
	cj = m.G1
	if cj != 0 {
		goto w
	}
	s = base.B2i32(c == 0)
x:
	ck = m.G1
	if ck == 0 {
		goto y
	}
	N = s
	an = i
	j = g
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	ap = an
B:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	cp = m.G1
	if cp == 0 {
		goto E
	}
	aT = ap
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	A = N
	B = aT
H:
	ct = m.G1
	if A != 0 {
		goto I
	}
	aV = 1
J:
	if aV != 0 {
		goto K
	}
	au = A
L:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
	aw = au
N:
	dN = m.G1
	if dN == 0 {
		goto O
	}
	Z = aw
P:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
R:
	dQ = m.G1
	if dQ == 0 {
		goto S
	}
	aa = Z
	ab = B
	ac = j
d:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
U:
	dT = m.G1
	if dT == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bl
	ax = bq
	ad = bm
	ae = bo
	ay = bn
	g = bp
	goto l
a:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = p
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 24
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
	az = bz - 16
	m.G0 = az
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	x = c + 4
b:
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if J == 0 {
		goto W
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if bA&8220 != 0 {
		goto X
	}
	aC = J
Y:
	aD = aC
Z:
	K = aD
	h = az
	goto p
f:
	switch c {
	case 0:
		x = 18725124
		goto b
	default:
	case 2:
		goto aa
	case 6:
		goto ab
	}
	if c&1 != 0 {
		goto ac
	}
	aA = 18726620
ad:
	x = aA
	goto b
ab:
	x = 18725120
	goto b
aa:
	x = 18725116
	goto b
ac:
	aA = 18725052
	goto ad
W:
	aD = 0
	goto Z
X:
	aB = J
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if bB&8220 != 0 {
		aB = af
		goto ae
	}
	aC = af
	goto Y
q:
	ag = 0
	bD = m.G1
	if bD == 2 {
		goto af
	}
	ah = K
	ai = 24
	L = 18081180
	aF = ag
	aG = ag
ag:
	bN = m.G1
	if bN == 2 {
		goto ah
	}
	aH = ag
ai:
	bU = m.G1
	if bU == 0 {
		goto aj
	}
	ak = aF
	al = aG
ak:
	bZ = m.G1
	aJ = 0
	if base.B2i32(bZ == aJ)|base.B2i32(aH == aJ) != 0 {
		goto al
	}
	aK = L
am:
	b2 = m.G1
	if b2 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cc = m.G1
	if cc == 1 {
		k = K
		l = ad
		n = ae
		o = g
		p = 0
		goto a
	}
	e = aL
	goto r
af:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 20
	bH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ah = bI
	ai = bJ
	L = bK
	aF = bM
	aG = bL
	goto ag
ao:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ak
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 20
	aL = 0
	goto g
ah:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aH = bT
	goto ai
aj:
	bV = m.G0
	aj = bV - 16
	m.G0 = aj
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aI
	bW = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+328)))
	ak = bY
	al = aj
	goto ak
al:
	m.StepsLeft = b - 1
	b0 = Fn4474(m, ak, ah, ai, L)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ao
	}
	aK = b0
	goto am
an:
	m.G0 = al + 16
	aL = aK
	goto g
s:
	aM = e + 20
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	aN = ce & 1
	if aN != 0 {
		goto ap
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = cf
aq:
	am = aN
	i = aO
	goto t
ap:
	aO = aM
	goto aq
u:
	m.StepsLeft = b - 1
	ch = Fn7492(m, i, 18081252, 0)
	a = m.M
	b = m.StepsLeft
	aP = 1
	ci = m.G1
	if ci == aP {
		k = am
		l = i
		n = e
		o = g
		p = aP
		goto a
	}
	aQ = ch
	goto v
w:
	s = aQ
	goto x
y:
	if s != 0 {
		aa = s
		ab = i
		ac = g
		goto d
	}
	if c&3 != 0 {
		aa = s
		ab = i
		ac = g
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if cl&31 != 12 {
		aa = s
		ab = i
		ac = g
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aS = aR & -2
	N = aS
	an = aS
	j = aR
	goto z
A:
	O = an
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 18081180 {
		aT = O
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if ao != 0 {
		O = ao
		goto ar
	}
	ap = ao
	goto B
C:
	m.StepsLeft = b - 1
	Fn4019(m, N, 18081180)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		k = N
		l = ap
		n = e
		o = j
		p = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aq = c + 20
	if j&1 != 0 {
		goto as
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	aU = cr
at:
	cs = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	A = base.B2i32(cs != 18081244)
	B = aq
	goto H
as:
	aU = aq
	goto at
I:
	aV = ct
	goto J
K:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 3) != 0 {
		goto au
	}
	a9 = A
av:
	au = a9
	goto L
au:
	C = 0
	cv = m.G1
	if cv == 2 {
		goto aw
	}
	d = e
	aW = C
	D = C
	Q = C
ax:
	cE = m.G1
	if cE == 2 {
		goto ay
	}
	E = C
az:
	cL = m.G1
	if cL != 0 {
		goto aA
	}
	t = base.B2i32(d == 0)
aB:
	cM = m.G1
	if cM == 0 {
		goto aC
	}
	aZ = C
	R = t
	u = D
	v = Q
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
aF:
	cO = m.G1
	a1 = 0
	if base.B2i32(cO == a1)|base.B2i32(E == a1) != 0 {
		goto aG
	}
aH:
	cQ = m.G1
	if cQ == 0 {
		goto aI
	}
aJ:
	cR = m.G1
	if cR == 0 {
		goto aK
	}
	F = R
aL:
	cU = m.G1
	if cU == 0 {
		goto aM
	}
aN:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(E == 1) != 0 {
		goto aO
	}
h:
	cY = m.G1
	if cY == 0 {
		goto aP
	}
	G = F
	H = u
	I = v
e:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(E == 2) != 0 {
		goto aQ
	}
aR:
	c1 = m.G1
	if c1 == 0 {
		goto aS
	}
	a5 = G
	a6 = H
	a7 = I
aT:
	c2 = m.G1
	if c2 == 0 {
		goto aU
	}
	at = d
aV:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(E == 3) != 0 {
		goto aW
	}
aX:
	c6 = m.G1
	if c6 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dg = m.G1
	if dg == 1 {
		k = A
		l = B
		n = e
		o = j
		p = 3
		goto a
	}
	a9 = a8
	goto av
aw:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(P)))
	cB = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	d = cA
	aW = cB
	D = cD
	Q = cC
	goto ax
c:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = W
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(X))) = S
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = U
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	a8 = 0
	goto i
ay:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	E = cK
	goto az
aA:
	t = aW
	goto aB
aC:
	if t != 0 {
		G = t
		H = D
		I = Q
		goto e
	}
	if d&3 != 0 {
		G = t
		H = D
		I = Q
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar&31 != 12 {
		G = t
		H = D
		I = ar
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aY = aX & -2
	aZ = aY
	R = aY
	u = aX
	v = ar
	goto aD
aE:
	as = aZ
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 18081180 {
		goto aJ
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(as+52)))
	if a0 != 0 {
		as = a0
		goto aZ
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn4019(m, R, 18081180)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		S = d
		T = R
		U = u
		V = v
		W = 0
		goto c
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	a2 = d + 20
	if u&1 != 0 {
		goto a0
	}
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cS
a1:
	cT = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	F = base.B2i32(cT == 18081244)
	goto aL
a0:
	a3 = a2
	goto a1
aM:
	if F != 0 {
		goto h
	}
	if 33554432 <= uint32(v) {
		a5 = F
		a6 = u
		a7 = v
		goto aT
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	cW = Fn7373(m, d, 18081244)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cX = m.G1
	if cX == a4 {
		S = d
		T = F
		U = u
		V = v
		W = a4
		goto c
	}
	goto h
aP:
	a8 = d
	goto i
aQ:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16796388)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		S = d
		T = G
		U = H
		V = I
		W = 2
		goto c
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	c3 = *(*int32)(unsafe.Add(a, _consts[45]))
	at = c3
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn3993(m, at, 16841481, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		S = at
		T = a5
		U = a6
		V = a7
		W = 3
		goto c
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ba = 0
	di = m.G1
	if di == 2 {
		goto a2
	}
	bb = ba
a3:
	dp = m.G1
	if dp == 2 {
		goto a4
	}
	bc = ba
a5:
	dw = m.G1
	if dw == 0 {
		goto a6
	}
	Y = bb
a7:
	dy = m.G1
	bd = 0
	if base.B2i32(dy == bd)|base.B2i32(bc == bd) != 0 {
		goto a8
	}
	av = Y
a9:
	dB = m.G1
	if dB == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dM = m.G1
	if dM == 1 {
		k = au
		l = B
		n = e
		o = j
		p = 4
		goto a
	}
	aw = bf
	goto N
a2:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bb = do
	goto a3
bb:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + be
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = Y
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + be
	bf = 0
	goto j
a4:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bc = dv
	goto a5
a6:
	dx = *(*int32)(unsafe.Add(a, _consts[51]))
	Y = dx
	goto a7
a8:
	m.StepsLeft = b - 1
	dz = Fn4463(m, Y, 8, 40)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto bb
	}
	av = dz
	goto a9
ba:
	*(*int64)(unsafe.Add(a, uint32(av+12))) = 2
	bf = av
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	Z = h + 4
	goto P
Q:
	m.StepsLeft = b - 1
	Fn7304(m, c, 4116, Z)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		k = Z
		l = B
		n = e
		o = j
		p = 5
		goto a
	}
	goto R
S:
	m.G0 = h + 16
	m.StepsLeft = b
	return e
T:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16796388)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		k = aa
		l = ab
		n = e
		o = ac
		p = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7803(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aC, aD, aE, aF, aG, f, aH, aI, aJ, aK, aL, aM, aN, d, o int32
	var ac, p, ad, j, k, aO, aP, aQ, aR, aS, aT, aU, l, aV, ae, af int32
	var ag, q, aW, O, aX, aY, ah, D, aZ, P, ai, a0, a1, Q, aj, a2 int32
	var a3, R, ak, a4, a5, al, E, a6, S, T, g, U, n, a7, am, a8 int32
	var a9, r, ba, an, bb, bc, ao, bd, h, be, ap, s, F, t, bf, bg int32
	var bh, G, bi, bj, bk, u, c, aq, ar, V, bl, bm, as, at, H, I int32
	var bn, au, bo, bp, bq, av, J, br, aw, ax, bs, bt, W, ay, bu, K int32
	var v, L, X, Y, bv, bw, bx, N, by, bz, bA, az, aA, bB, bC, Z int32
	var aB, aa, ab, bD, bE, w, x, y, z, A, B, C, bF, bG, bH, bI int32
	var bJ, bK, i, bL, bM, bN int32
	e = 0
	aC = m.G1
	if aC == 2 {
		goto i
	}
	d = l0
	o = e
	ac = e
	p = e
	ad = e
	j = e
	k = e
j:
	aO = m.G1
	if aO == 2 {
		goto k
	}
	l = e
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	g = d
	U = ac
	n = ad
n:
	a7 = m.G1
	am = 0
	if base.B2i32(a7 == am)|base.B2i32(l == am) != 0 {
		goto o
	}
	r = U
p:
	ba = m.G1
	if r != 0 {
		goto q
	}
	an = 1
r:
	if an != 0 {
		goto s
	}
	c = g
	aq = o
	ar = r
	V = p
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	H = aq
	I = ar
v:
	bn = m.G1
	if I != 0 {
		goto w
	}
	au = 1
x:
	if au != 0 {
		goto y
	}
	J = H
z:
	br = m.G1
	if br == 0 {
		goto A
	}
	K = J
	v = I
	L = V
	X = j
	Y = k
B:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(l == 4) != 0 {
		goto C
	}
	N = K
D:
	by = m.G1
	if by == 0 {
		goto E
	}
	aB = c
F:
	aa = aB
	ab = N
c:
	bD = m.G1
	if bD == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 28
	aG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = aH
	o = aN
	ac = aI
	p = aJ
	ad = aK
	j = aL
	k = aM
	goto j
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = C
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = B
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 28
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
	l = aU
	goto l
m:
	ae = m.G0
	af = 16
	ag = ae - af
	m.G0 = ag
	q = 0
	aW = m.G0
	O = aW - af
	if d == q {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX&31 != 20 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d+16)))
	T = aY
d:
	g = T
	U = ae
	n = ag
	goto n
b:
	if 44799 < uint32(d) {
		goto H
	}
	ah = 8
I:
	D = int32(uint32(d) >> (uint(ah) % 32))
	if D == 0 {
		S = q
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(aZ) <= uint32(D) {
		S = q
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = P
	ai = P + 20
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if a0&1 == 0 {
		goto J
	}
	Q = ai
K:
	aj = int32(uint32(D) >> 9)
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(a2) <= uint32(aj) {
		E = q
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = *(*int32)(unsafe.Add(a, uint32(a3+aj<<2)))
	if R == 0 {
		E = q
		goto f
	}
	ak = R + 20
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(R+16))))
	if a4&1 != 0 {
		goto L
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = a5
M:
	E = al + D&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = O + 12
	if E == 0 {
		goto N
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	S = a6
e:
	T = S
	goto d
H:
	ah = 12
	goto I
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	Q = a1
	goto K
L:
	al = ak
	goto M
N:
	T = 0
	goto d
o:
	m.StepsLeft = b - 1
	a8 = Fn7672(m, g)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		w = g
		x = o
		y = U
		z = p
		A = j
		B = k
		C = 0
		goto a
	}
	r = a8
	goto p
q:
	an = ba
	goto r
s:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(l == 1) != 0 {
		goto O
	}
	h = r
P:
	be = m.G1
	if be == 0 {
		goto Q
	}
	s = g
	F = o
	t = p
R:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 2) != 0 {
		goto S
	}
	G = F
T:
	bi = m.G1
	if bi == 0 {
		goto U
	}
	c = s
	aq = G
	ar = h
	V = t
	goto t
O:
	m.StepsLeft = b - 1
	bc = Fn7660(m, g)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bd = m.G1
	if bd == ao {
		w = g
		x = o
		y = r
		z = p
		A = j
		B = k
		C = ao
		goto a
	}
	h = bc
	goto P
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(h+12)))
	s = h + 16
	F = ap + 1
	t = ap
	goto R
S:
	m.StepsLeft = b - 1
	bg = Fn7528(m, h, F)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		w = s
		x = F
		y = h
		z = t
		A = j
		B = k
		C = 2
		goto a
	}
	G = bg
	goto T
U:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bj&32 != 0 {
		goto V
	}
	u = s
W:
	if t == 0 {
		aa = u
		ab = G
		goto c
	}
	base.MemoryCopy(m, u+1, u, t)
	aa = u
	ab = G
	goto c
V:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	u = bk
	goto W
u:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	as = 127
	at = int32(uint32(bm)>>22) & as
	H = at
	I = base.B2i32(at != as)
	goto v
w:
	au = bn
	goto x
y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 3) != 0 {
		goto X
	}
	av = H
Y:
	J = av
	goto z
X:
	m.StepsLeft = b - 1
	bp = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		w = c
		x = H
		y = I
		z = V
		A = j
		B = k
		C = 3
		goto a
	}
	av = bp
	goto Y
A:
	aw = 0
	if J < aw {
		W = aw
		goto g
	}
	ax = J & 16777215
	bs = *(*int32)(unsafe.Add(a, _consts[53]))
	if bs <= ax {
		W = 0
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ax<<4)+uint32(_consts[54])))
	W = bt
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	ay = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	K = W
	v = ay
	L = c + 16
	X = bu
	Y = ay + 1
	goto B
C:
	m.StepsLeft = b - 1
	bw = Fn7527(m, X, 0, Y, K)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		w = c
		x = K
		y = v
		z = L
		A = X
		B = Y
		C = 4
		goto a
	}
	N = bw
	goto D
E:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bz&32 != 0 {
		goto Z
	}
	az = L
aa:
	aA = N + 16
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if bB&32 != 0 {
		goto ab
	}
	Z = aA
ac:
	if v == 0 {
		goto h
	}
	if v == 0 {
		goto h
	}
	base.MemoryCopy(m, Z+1, az, v)
h:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	aB = Z
	goto F
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	az = bA
	goto aa
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	Z = bC
	goto ac
G:
	bE = 58
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bE)
	m.G0 = n + 16
	m.StepsLeft = b
	return ab
}
func Fn7825(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ai, aj, ak, al, am, p, an, ao, ap, aq, w, B, O, f, ar int32
	var as, at, au, av, aw, ax, e, ay, az, P, q, aA, Q, aB, aC, c int32
	var aD, n, aE, x, aF, aG, aH, aI, aJ, aK, aL, aM, l, aN, aO, aP int32
	var aQ, aR, aS, aT, R, aU, S, aV, C, aW, T, U, aX, aY, aZ, a0 int32
	var a1, a2, a3, V, a4, a5, a6, a7, a8, D, W, a9, r, ba, X, bb int32
	var bc, bd, y, be, bf, bg, s, bh, bi, bj, o, bk, bl, bm, t, bn int32
	var Y, bo, bp, Z, aa, ab, bq, E, F, G, br, bs, z, bt, bu, bv int32
	var ac, H, I, bw, bx, A, by, bz, bA, ad, ae, af, bB, bC, J, bD int32
	var bE, bF, g, h, i, j, bG, bH, bI, bJ, bK, bL, u, bM, bN, bO int32
	var bP, d, bQ, ag, K, L, N, ah, k int64
	v = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	w = l0
	B = v
	O = v
	f = v
	d = 0
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	e = v
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	q = O
i:
	aA = m.G1
	Q = 0
	if base.B2i32(aA == Q)|base.B2i32(e == Q) != 0 {
		goto j
	}
	c = w
k:
	aD = m.G1
	if aD != 0 {
		goto l
	}
	n = base.B2i32(c&1 == 0)
m:
	aE = m.G1
	if n|aE == 0 {
		goto n
	}
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	r = n
p:
	ba = m.G1
	if r != 0 {
		goto q
	}
	X = 1
r:
	if X == 0 {
		ac = c
		H = r
		I = f
		N = d
		goto s
	}
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	y = r
u:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 3) != 0 {
		goto v
	}
	s = y
w:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 4) != 0 {
		goto x
	}
	o = f
y:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 5) != 0 {
		goto z
	}
	t = s
A:
	bn = m.G1
	Y = 0
	if base.B2i32(bn == Y)&base.B2i32(Y < t) != 0 {
		ad = c
		ae = t
		af = o
		ah = d
		goto B
	}
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 6) != 0 {
		goto C
	}
	ag = d
D:
	Z = c
	aa = t
	ab = o
	K = ag
E:
	bq = m.G1
	if bq == 0 {
		goto F
	}
	E = Z
	F = aa
	G = ab
	L = K
G:
	br = m.G1
	if br == 0 {
		goto H
	}
	z = E
I:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 7) != 0 {
		goto J
	}
K:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	ac = z
	H = F
	I = G
	N = L
s:
	bw = m.G1
	if bw == 0 {
		goto M
	}
	A = ac
N:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 8) != 0 {
		goto O
	}
P:
	bA = m.G1
	if bA == 0 {
		goto Q
	}
	ad = A
	ae = H
	af = I
	ah = N
B:
	bB = m.G1
	if bB == 0 {
		goto R
	}
	J = ad
S:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 9) != 0 {
		goto T
	}
U:
	bF = m.G1
	if bF == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 24
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(p)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	w = an
	B = aq
	O = ao
	f = ap
	d = bP
	goto e
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = j
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 24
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
	e = ax
	goto g
h:
	az = m.G0
	P = az - 16
	m.G0 = P
	q = P
	goto i
j:
	m.StepsLeft = b - 1
	aB = Fn6098(m, w)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		g = w
		h = B
		i = f
		k = d
		j = 0
		goto a
	}
	c = aB
	goto k
l:
	n = B
	goto m
n:
	x = c >> 1
	if x < 0 {
		E = x
		F = n
		G = f
		L = d
		goto G
	}
	Z = x
	aa = n
	ab = f
	K = base.I64_extend_i32_u(x)
	goto E
o:
	aG = m.G1
	if aG == 2 {
		goto W
	}
	l = c
X:
	aN = m.G1
	if aN == 2 {
		goto Y
	}
	R = 0
Z:
	aU = m.G1
	if aU == 0 {
		goto aa
	}
	C = l
ab:
	aW = m.G1
	T = 0
	if base.B2i32(aW == T)|base.B2i32(R == T) != 0 {
		goto ac
	}
ad:
	aY = m.G1
	if aY == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	W = 1
	a9 = m.G1
	if a9 == W {
		g = c
		h = n
		i = f
		k = d
		j = W
		goto a
	}
	r = D
	goto p
W:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	l = aM
	goto X
af:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = U
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + V
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = C
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + V
	D = 0
	goto b
Y:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	R = aT
	goto Z
aa:
	if l&1 != 0 {
		goto ag
	}
	if l == 0 {
		goto c
	}
	if l&2 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S&31 != 10 {
		goto c
	}
	D = base.B2i32(S&8192 == 0)
	goto b
ag:
	D = int32(uint32(l) >> 31)
	goto b
c:
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	C = aV
	goto ab
ac:
	U = 0
	m.StepsLeft = b - 1
	Fn3993(m, C, 16829718, U)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto af
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	X = ba
	goto r
t:
	m.StepsLeft = b - 1
	bc = Fn3288(m, -1)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		g = c
		h = r
		i = f
		k = d
		j = 2
		goto a
	}
	y = bc
	goto u
v:
	m.StepsLeft = b - 1
	bf = Fn5954(m, c, y)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		g = c
		h = y
		i = f
		k = d
		j = 3
		goto a
	}
	s = bf
	goto w
x:
	m.StepsLeft = b - 1
	bi = Fn3288(m, -1)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		g = c
		h = s
		i = f
		k = d
		j = 4
		goto a
	}
	o = bi
	goto y
z:
	m.StepsLeft = b - 1
	bl = Fn3263(m, s, c, o)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		g = c
		h = s
		i = o
		k = d
		j = 5
		goto a
	}
	t = bl
	goto A
C:
	m.StepsLeft = b - 1
	bQ = Fn5929(m, c)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		g = c
		h = t
		i = o
		k = d
		j = 6
		goto a
	}
	ag = bQ
	goto D
F:
	m.G0 = q + 16
	m.StepsLeft = b
	return K
H:
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	bs = *(*int32)(unsafe.Add(a, _consts[12]))
	z = bs
	goto I
J:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16894384, q)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		g = z
		h = F
		i = G
		k = L
		j = 7
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bx = *(*int32)(unsafe.Add(a, _consts[12]))
	A = bx
	goto N
O:
	m.StepsLeft = b - 1
	Fn3993(m, A, 16856277, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		g = A
		h = H
		i = I
		k = N
		j = 8
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bC = *(*int32)(unsafe.Add(a, _consts[12]))
	J = bC
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16884459, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		g = J
		h = ae
		i = af
		k = ah
		j = 9
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a6, a7, a8, a9, ba, g, bb, bc, bd, be, bf, bg, bh, c, e int32
	var E, ai, aj, aw, h, bi, k, bj, bk, bl, bm, bn, bo, bp, l, bq int32
	var ax, F, br, bs, bt, bu, bv, G, bw, bx, by, bz, f, n, s, ay int32
	var bA, bB, bC, bD, bE, bF, bG, ak, bH, o, bI, bJ, az, aA, aB, H int32
	var I, bK, al, aC, bL, aD, bM, bN, bO, aE, bP, aF, J, K, bQ, bR int32
	var am, bS, aG, bT, bU, aH, aI, aJ, aK, bV, bW, bX, bY, bZ, b0, L int32
	var b1, b2, b3, aL, b4, d, b5, aM, p, N, b6, q, b7, aN, an, aO int32
	var b8, b9, ca, O, P, Q, R, t, i, cb, cc, aP, cd, S, ce, aQ int32
	var aR, aS, T, U, aT, u, aU, cf, V, ao, cg, ch, aV, ci, W, X int32
	var Y, Z, cj, ck, cl, aa, cm, aW, aX, ab, ac, ad, ae, af, v, ag int32
	var cn, ah, ap, aq, ar, as, at, au, co, aY, cp, cq, aZ, a0, a1, a2 int32
	var a3, a4, a5, cr, cs, av, ct, cu, cv, w, x, y, z, A, B, C int32
	var D, cw, cx, cy, cz, cA, cB, j, cC, cD, cE int32
	r = 0
	a6 = m.G1
	if a6 == 2 {
		goto f
	}
	c = l0
	e = l1
	E = l2
	ai = r
	aj = r
	aw = r
	h = r
g:
	bi = m.G1
	if bi != 0 {
		goto h
	}
	k = 0
i:
	bj = m.G1
	if bj == 2 {
		goto j
	}
	l = r
k:
	bq = m.G1
	ax = 0
	if base.B2i32(bq == ax)|base.B2i32(l == ax) != 0 {
		goto l
	}
	d = aj
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	p = E
	N = ai
o:
	b6 = m.G1
	if b6 == 0 {
		goto p
	}
	O = c
	P = e
	Q = p
	R = N
	t = k
	i = h
q:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	S = P
s:
	ce = m.G1
	if ce == 0 {
		goto t
	}
	aR = S
	aS = Q
	T = R
u:
	U = O
	aT = aR
	u = aS
	aU = d
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = m.G1
	if cf == 0 {
		goto w
	}
	W = U
	X = aT
	Y = u
	Z = aU
x:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	aa = X
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	aX = aa
B:
	ab = W
	ac = aX
	ad = Y
	ae = T
	af = Z
	v = t
	ag = i
b:
	cn = m.G1
	if cn == 0 {
		goto C
	}
	ah = ab
	ap = ac
	aq = ad
	ar = ae
	as = af
	at = v
	au = ag
D:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	aZ = ah
	a0 = ap
	a1 = aq
	a2 = ar
	a3 = as
	a4 = at
	a5 = au
H:
	cr = m.G1
	if cr == 0 {
		goto I
	}
	av = aZ
J:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(l == 4) != 0 {
		goto K
	}
L:
	cv = m.G1
	if cv == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 28
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bb
	e = bh
	E = bc
	ai = bd
	aj = be
	aw = bf
	h = bg
	goto g
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = D
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = C
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 28
	m.StepsLeft = b
	return 0
h:
	k = aw
	goto i
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	l = bp
	goto k
l:
	F = 0
	br = m.G1
	if br == 2 {
		goto N
	}
	f = E
	n = 18089328
	s = F
	ay = F
O:
	bA = m.G1
	if bA == 2 {
		goto P
	}
	ak = F
Q:
	bH = m.G1
	if bH != 0 {
		goto R
	}
	o = base.B2i32(f == 0)
S:
	bI = m.G1
	if bI == 0 {
		goto T
	}
	aB = F
	H = s
	I = o
U:
	bK = m.G1
	if bK == 0 {
		goto V
	}
W:
	bL = m.G1
	aD = 0
	if base.B2i32(bL == aD)|base.B2i32(ak == aD) != 0 {
		goto X
	}
Y:
	bN = m.G1
	if bN == 0 {
		goto Z
	}
aa:
	bO = m.G1
	if bO == 0 {
		goto ab
	}
	J = H
	K = I
c:
	bQ = m.G1
	if bQ == 0 {
		goto ac
	}
	am = n
ad:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(ak == 1) != 0 {
		goto ae
	}
af:
	bU = m.G1
	if bU == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b4 = m.G1
	if b4 == 1 {
		w = c
		x = e
		y = E
		z = ai
		A = aj
		B = k
		C = h
		D = 0
		goto a
	}
	d = aL
	goto m
N:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 16
	bv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	bx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	by = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f = bw
	n = bx
	s = bz
	ay = by
	goto O
e:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aK
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(L))) = f
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aI
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	aL = 0
	goto d
P:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ak = bG
	goto Q
R:
	o = ay
	goto S
T:
	if o != 0 {
		J = s
		K = o
		goto c
	}
	if f&3 != 0 {
		J = s
		K = o
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if bJ&31 != 12 {
		J = s
		K = o
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aA = az & -2
	aB = aA
	H = az
	I = aA
	goto U
V:
	al = aB
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == al {
		goto aa
	}
	aC = *(*int32)(unsafe.Add(a, uint32(al+52)))
	if aC != 0 {
		al = aC
		goto ah
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn4019(m, I, n)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aH = n
		aI = H
		aJ = I
		aK = 0
		goto e
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aE = f + 20
	if H&1 != 0 {
		goto ai
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = bP
aj:
	aL = aF
	goto d
ai:
	aF = aE
	goto aj
ac:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	am = bR
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4020(m, f, am)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bT = m.G1
	if bT == aG {
		aH = am
		aI = J
		aJ = K
		aK = aG
		goto e
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aM = *(*int32)(unsafe.Add(a, uint32(d+180)))
	p = aM
	N = base.B2i32(aM == 0)
	goto o
p:
	if N != 0 {
		ab = c
		ac = e
		ad = p
		ae = N
		af = d
		v = k
		ag = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q&8192 != 0 {
		goto ak
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	aN = b7
al:
	if aN == 0 {
		ab = c
		ac = e
		ad = p
		ae = q
		af = d
		v = k
		ag = h
		goto b
	}
	an = base.B2i32(2 <= uint32(c))
	if 2 <= uint32(c) {
		ah = c
		ap = e
		aq = an
		ar = q
		as = d
		at = k
		au = h
		goto D
	}
	aO = 6
	b8 = base.B2i32(c == 0)
	if c == 0 {
		ab = b8
		ac = e
		ad = an
		ae = q
		af = d
		v = aO
		ag = h
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ca = *(*int32)(unsafe.Add(a, _consts[55]))
	O = 0
	P = ca
	Q = an
	R = q
	t = aO
	i = b9
	goto q
ak:
	aN = int32(uint32(q)>>15) & 127
	goto al
r:
	m.StepsLeft = b - 1
	cc = Fn6075(m, i, P)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cd = m.G1
	if cd == aP {
		w = O
		x = P
		y = Q
		z = R
		A = d
		B = t
		C = i
		D = aP
		goto a
	}
	S = cc
	goto s
t:
	aQ = base.B2i32(S == 0)
	if S == 0 {
		aZ = O
		a0 = aQ
		a1 = Q
		a2 = R
		a3 = d
		a4 = t
		a5 = i
		goto H
	}
	aR = aQ
	aS = 0
	T = d + 180
	goto u
w:
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if ao&8192 == 0 {
		goto am
	}
	if uint32(int32(uint32(ao)>>15)&127) <= uint32(u) {
		goto an
	}
	aV = V + 12
ao:
	ci = *(*int32)(unsafe.Add(a, uint32(U+aV)))
	W = U + 4
	X = ci
	Y = u + 1
	Z = ao
	goto x
ap:
	ch = *(*int32)(unsafe.Add(a, uint32(V+20)))
	aV = ch
	goto ao
am:
	cg = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if u < cg {
		goto ap
	}
	m.StepsLeft = b
	return 0
an:
	m.StepsLeft = b
	return 0
y:
	m.StepsLeft = b - 1
	ck = Fn6075(m, X, i)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		w = W
		x = X
		y = Y
		z = T
		A = Z
		B = t
		C = i
		D = 2
		goto a
	}
	aa = ck
	goto z
A:
	aW = base.B2i32(aa == 0)
	if aa == 0 {
		U = W
		aT = aW
		u = Y
		aU = Z
		goto v
	}
	aX = aW
	goto B
C:
	m.StepsLeft = b
	return v
E:
	aY = 1
	m.StepsLeft = b - 1
	Fn8601(m, ah, 0, aY)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aY {
		w = ah
		x = ap
		y = aq
		z = ar
		A = as
		B = at
		C = au
		D = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	av = cs
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, av, 16871633, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		w = av
		x = a0
		y = a1
		z = a2
		A = a3
		B = a4
		C = a5
		D = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8226(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var L, a5, a6, a7, a8, a9, N, ba, bb, bc, b, am, y, bd, be, bf int32
	var bg, bh, bi, bj, o, bk, O, bl, bm, P, an, p, ao, ap, Q, R int32
	var bn, aq, S, bo, bp, bq, br, bs, z, bt, bu, bv, bw, A, T, U int32
	var V, bx, by, bz, bA, bB, bC, bD, bE, ar, as, bF, bG, at, bH, bI int32
	var bJ, bK, bL, bM, bN, B, bO, bP, bQ, au, bR, c, bS, av, W, bT int32
	var X, bU, bV, bW, bX, bY, C, bZ, b0, b1, b2, Y, D, aw, ax, b3 int32
	var b4, b5, b6, b7, b8, b9, ay, ca, cb, Z, az, aa, ab, cc, aA, aB int32
	var cd, ce, aC, cf, cg, ch, ci, cj, ck, cl, E, cm, cn, co, aD, aE int32
	var cp, g, cq, cr, q, F, cs, ac, ct, cu, cv, cw, cx, aF, cy, cz int32
	var d, aG, cA, cB, cC, cD, cE, cF, cG, aH, cH, ad, cI, cJ, aI, f int32
	var aJ, cK, aK, cL, cM, cN, cO, aL, aM, cP, cQ, cR, aN, cS, cT, aO int32
	var cU, cV, cW, aP, h, cX, cY, cZ, c0, c1, c2, c3, aQ, c4, c5, c6 int32
	var aR, c7, ae, c8, r, af, G, c9, aS, da, db, dc, dd, de, aT, df int32
	var dg, i, aU, dh, di, dj, dk, dl, dm, dn, aV, do, dp, ag, dq, aW int32
	var ah, dr, ds, k, dt, aX, du, aY, H, dv, dw, dx, dy, dz, dA, aZ int32
	var dB, dC, dD, s, dE, I, dF, J, t, K, dG, j, l, n, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, ai, dP, dQ, dR, dS, dT, dU, dV, dW, a0 int32
	var dX, dY, dZ, d0, d1, a1, d2, d3, aj, ak, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, a2, ec, ed, ee, ef, eg, eh, ei, ej, a3, ek, el, em, en int32
	var eo, ep, eq, er, es, et, a4, eu, ev, ew, ex, ey, ez, eA, u, v int32
	var w, x, eB, eC, eD, eE, eF, eG, al, eH, eI, eJ int32
	L = 0
	a5 = m.G1
	if a5 == 2 {
		goto q
	}
	b = l0
	am = L
	y = L
r:
	bd = m.G1
	if bd == 2 {
		goto s
	}
	o = L
t:
	bk = m.G1
	if bk != 0 {
		goto u
	}
	O = base.B2i32(b == 0)
v:
	bl = m.G1
	if bl == 0 {
		goto w
	}
	Q = O
	R = y
x:
	bn = m.G1
	aq = 0
	if base.B2i32(bn == aq)|base.B2i32(o == aq) != 0 {
		goto y
	}
	c = Q
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	W = R
B:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 1) != 0 {
		goto C
	}
	g = W
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	q = c
	F = g
h:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(o == 2) != 0 {
		goto F
	}
	ae = b
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	r = ae
	af = q
	G = F
I:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	I = af
K:
	dF = m.G1
	if base.B2i32(dF == 0)&base.B2i32(I == 2) != 0 {
		j = r
		l = I
		n = G
		goto b
	}
	J = r
	t = I
	K = G
e:
	dG = m.G1
	if dG == 0 {
		goto L
	}
	j = J
	l = t
	n = K
b:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
N:
	eA = m.G1
	if eA == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	bb = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b = ba
	am = bc
	y = bb
	goto r
c:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = x
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(al))) = u
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = w
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	m.StepsLeft = e
	return 0
s:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	o = bj
	goto t
u:
	O = am
	goto v
w:
	if O != 0 {
		goto i
	}
	if b&3 != 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	an = bm & 31
P:
	p = an - 5
	switch p {
	case 0, 12:
		j = b
		l = b
		n = p
		goto b
	default:
		ao = b
		ap = p
	case 5, 16:
		J = b
		t = b
		K = p
		goto e
	case 10:
		q = b
		F = p
		goto h
	}
Q:
	Q = ao
	R = ap
	goto x
i:
	P = base.I32_rotl(b, int32(31))
	switch P {
	case 0, 3, 5:
		ao = P
		ap = y
		goto Q
	case 1:
		j = b
		l = P
		n = y
		goto b
	default:
	}
	an = b&1 | 20
	goto P
y:
	S = 0
	bo = m.G1
	if bo == 2 {
		goto R
	}
	A = b
	T = 3521
	U = S
	V = S
S:
	bx = m.G1
	by = m.G1
	if by == 2 {
		goto T
	}
	ar = S
U:
	if base.B2i32(bx == 0)|base.B2i32(ar == 0) != 0 {
		goto V
	}
	at = A
W:
	bH = m.G1
	if bH == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bR = m.G1
	if bR == 1 {
		u = b
		v = Q
		w = R
		x = 0
		goto c
	}
	c = au
	goto z
R:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	bu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = bt
	T = bu
	U = bv
	V = bw
	goto S
Y:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = as
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	au = 0
	goto j
T:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ar = bE
	goto U
V:
	as = 0
	m.StepsLeft = e - 1
	bF = Fn8637(m, A, T, U, V, 10, as)
	a = m.M
	e = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto Y
	}
	at = bF
	goto W
X:
	au = at
	goto j
A:
	av = base.B2i32(c == 10)
	if c == 10 {
		r = b
		af = c
		G = av
		goto I
	}
	W = av
	goto B
C:
	X = 0
	bU = m.G1
	if bU == 2 {
		goto Z
	}
	Y = b
	D = 3345
	aw = X
	ax = X
aa:
	b3 = m.G1
	if b3 == 2 {
		goto ab
	}
	ay = X
ac:
	ca = m.G1
	if ca == 0 {
		goto ad
	}
	aa = aw
	ab = ax
ae:
	cc = m.G1
	aA = 0
	if base.B2i32(cc == aA)|base.B2i32(ay == aA) != 0 {
		goto af
	}
	aC = D
ag:
	cf = m.G1
	if cf == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aE = 1
	cp = m.G1
	if cp == aE {
		u = b
		v = c
		w = W
		x = aE
		goto c
	}
	g = aD
	goto D
Z:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Y = bZ
	D = b0
	aw = b2
	ax = b1
	goto aa
ai:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aB
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(E))) = Y
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aa
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	aD = 0
	goto k
ab:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ay = b9
	goto ac
ad:
	cb = m.G0
	Z = cb - 16
	m.G0 = Z
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = az
	aa = az
	ab = Z
	goto ae
af:
	aB = 0
	m.StepsLeft = e - 1
	cd = Fn8635(m, aa, Y, D, aB)
	a = m.M
	e = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto ai
	}
	aC = cd
	goto ag
ah:
	m.G0 = ab + 16
	aD = aC
	goto k
E:
	if g == 0 {
		j = b
		l = c
		n = g
		goto b
	}
	if c&1 != 0 {
		J = b
		t = c
		K = g
		goto e
	}
	if c == 0 {
		j = b
		l = c
		n = g
		goto b
	}
	if c&2 != 0 {
		j = b
		l = c
		n = g
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	switch cr&31 - 10 {
	case 0:
		J = b
		t = c
		K = g
		goto e
	default:
		j = b
		l = c
		n = g
		goto b
	case 5:
		q = c
		F = g
		goto h
	}
F:
	ac = 0
	ct = m.G1
	if ct == 2 {
		goto aj
	}
	d = q
	aG = ac
ak:
	cA = m.G1
	if cA == 2 {
		goto al
	}
	aH = ac
am:
	cH = m.G1
	if cH != 0 {
		goto an
	}
	ad = base.B2i32(d == 0)
ao:
	cI = m.G1
	if cI == 0 {
		goto ap
	}
	f = ad
	aJ = ac
aq:
	cK = m.G1
	if cK == 0 {
		goto ar
	}
as:
	cR = m.G1
	aN = 0
	if base.B2i32(cR == aN)|base.B2i32(aH == aN) != 0 {
		goto at
	}
	aO = f
au:
	cU = m.G1
	if aO|cU == 0 {
		h = d
		goto a
	}
l:
	cV = m.G1
	if cV == 0 {
		goto av
	}
	aP = d
aw:
	h = aP
a:
	cX = m.G1
	if cX == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c7 = m.G1
	if c7 == 1 {
		u = b
		v = q
		w = F
		x = 2
		goto c
	}
	ae = aR
	goto G
aj:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 8
	cx = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aF)))
	cz = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	d = cy
	aG = cz
	goto ak
ay:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = f
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 8
	aR = 0
	goto m
al:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aH = cG
	goto am
an:
	ad = aG
	goto ao
ap:
	if ad != 0 {
		h = d
		goto a
	}
	if d&3 != 0 {
		h = d
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cJ&31 != 15 {
		h = d
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	f = aI
	aJ = aI & 1
	goto aq
ar:
	if aJ != 0 {
		goto n
	}
	aK = f & 2
	if f == 0 {
		goto o
	}
	if aK != 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	switch cL&31 - 10 {
	case 0:
		goto n
	default:
	case 5:
		goto az
	}
o:
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if cO&32 != 0 {
		goto p
	}
	aL = 0
	if base.B2i32(aK == aL) == base.B2i32(f == aL) {
		h = d
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cP = *(*int32)(unsafe.Add(a, _consts[4]))
	if aM == cP {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[26]))
	if cQ == aM {
		h = d
		goto a
	}
p:
	goto as
az:
	cM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if cM != 3 {
		h = d
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if cN == 3 {
		goto l
	}
	h = d
	goto a
n:
	if f == 3 {
		goto l
	}
	h = d
	goto a
at:
	m.StepsLeft = e - 1
	cS = Fn8623(m, f, 3)
	a = m.M
	e = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto ay
	}
	aO = cS
	goto au
av:
	cW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aP = cW
	goto aw
ax:
	aR = h
	goto m
H:
	m.StepsLeft = e
	return ae
J:
	aS = 0
	da = m.G1
	if da == 2 {
		goto aA
	}
	i = r
	aU = aS
aB:
	dh = m.G1
	if dh == 2 {
		goto aC
	}
	aV = aS
aD:
	do = m.G1
	if do == 0 {
		goto aE
	}
	ag = aU
aF:
	dq = m.G1
	aW = 0
	if base.B2i32(dq == aW)|base.B2i32(aV == aW) != 0 {
		goto aG
	}
	k = i
aH:
	dt = m.G1
	if dt == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dE = m.G1
	if dE == 1 {
		u = r
		v = af
		w = G
		x = 3
		goto c
	}
	I = s
	goto K
aA:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aT)))
	dg = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	i = df
	aU = dg
	goto aB
aJ:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = ah
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ag
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	s = 0
	goto d
aC:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	aV = dn
	goto aD
aE:
	if i&1 != 0 {
		goto aK
	}
	if i == 0 {
		goto f
	}
	if i&2 != 0 {
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if dp&31 != 10 {
		goto f
	}
	s = i
	goto d
aK:
	s = i
	goto d
f:
	ag = 2
	goto aF
aG:
	ah = 0
	m.StepsLeft = e - 1
	dr = Fn8762(m, i, 3345, ah, ah)
	a = m.M
	e = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aJ
	}
	k = dr
	goto aH
aI:
	if k == 10 {
		H = ag
		goto g
	}
	if k&1 != 0 {
		goto aL
	}
	aX = 2
	if k == 0 {
		H = aX
		goto g
	}
	if k&2 != 0 {
		H = aX
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(k)))
	if du&31 != 10 {
		goto aM
	}
	aY = k
aN:
	H = aY
g:
	s = H
	goto d
aL:
	s = k
	goto d
aM:
	aY = 2
	goto aN
L:
	m.StepsLeft = e
	return t
M:
	dI = m.G1
	if dI == 2 {
		goto aO
	}
	ai = j
aP:
	dP = m.G1
	dQ = m.G1
	if dQ == 2 {
		goto aQ
	}
	a0 = 0
aR:
	if base.B2i32(dP == 0)|base.B2i32(a0 == 0) != 0 {
		goto aS
	}
aT:
	eo = m.G1
	if eo == 0 {
		goto aU
	}
aV:
	ez = m.G1
	if ez == 1 {
		u = j
		v = l
		w = n
		x = 4
		goto c
	}
	goto N
aO:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	ai = dO
	goto aP
aW:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(er))) = et + a4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ai
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + a4
	goto aV
aQ:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	a0 = dW
	goto aR
aS:
	dX = m.G1
	if dX == 2 {
		goto aX
	}
	aj = ai
	ak = 16830518
aY:
	d4 = m.G1
	d5 = m.G1
	if d5 == 2 {
		goto aZ
	}
	a2 = 0
a0:
	if base.B2i32(d4 == 0)|base.B2i32(a2 == 0) != 0 {
		goto a1
	}
a2:
	ed = m.G1
	if ed == 0 {
		goto a3
	}
a4:
	en = m.G1
	if en == 1 {
		goto aW
	}
	goto aT
aX:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 8
	d1 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	aj = d2
	ak = d3
	goto aY
a5:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = aj
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ak
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	goto a4
aZ:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	a2 = eb
	goto a0
a1:
	m.StepsLeft = e - 1
	Fn4037(m, aj, ak, 16787813)
	a = m.M
	e = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto a5
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8276(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ba, bb, bc, bd, be, i, bf, bg, bh, bi, bj, K, aw, aa, ab int32
	var t, bk, bl, bm, bn, bo, bp, bq, g, br, bs, ax, c, bt, ay, u int32
	var bu, bv, bw, bx, by, v, bz, bA, bB, bC, bD, d, w, x, az, aA int32
	var bE, bF, bG, bH, bI, bJ, bK, L, bL, bM, aB, j, y, bN, bO, aC int32
	var aD, ac, z, A, bP, N, ad, ae, bQ, aE, bR, bS, aF, bT, aG, bU int32
	var O, bV, B, C, D, bW, aH, bX, bY, aI, aJ, aK, bZ, b0, b1, af int32
	var b2, b3, b4, ag, ah, ai, aj, b5, b6, b7, b8, b9, ca, E, cb, cc int32
	var cd, aL, ce, ak, cf, P, Q, R, cg, aM, ch, ci, S, T, U, cj int32
	var ck, cl, V, F, G, H, cm, cn, co, W, cp, aN, aO, al, cq, aP int32
	var cr, cs, ct, cu, cv, am, cw, aQ, cx, cy, cz, cA, cB, cC, cD, aR int32
	var cE, aS, cF, X, cG, aT, aU, cH, cI, e, cJ, aV, aW, aX, cK, aY int32
	var cL, cM, cN, cO, cP, cQ, cR, an, cS, cT, cU, ao, cV, ap, cW, aZ int32
	var cX, a0, I, cY, cZ, c0, a1, c1, k, l, n, o, p, c2, c3, c4 int32
	var c5, c6, c7, q, c8, c9, da int32
	var db, aq, a2, a3, ar, a4, a5, as, dc, a6, at, a7, Y, Z, J, dd int64
	var de, h, a8, a9, f, au, av, r int64
	s = 0
	ba = m.G1
	if ba == 2 {
		goto g
	}
	K = l0
	aw = s
	aa = s
	ab = s
	t = s
	aq = 0
h:
	bk = m.G1
	if bk == 2 {
		goto i
	}
	g = s
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	c = aw
l:
	bt = m.G1
	ay = 0
	if base.B2i32(bt == ay)|base.B2i32(g == ay) != 0 {
		goto m
	}
	ak = K
n:
	cf = m.G1
	if cf == 0 {
		goto o
	}
	P = ak
	Q = aa
	R = ab
	ar = aq
p:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	ci = m.G1
	if ci == 0 {
		goto s
	}
	S = P
	T = Q
	U = R
	as = ar
t:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	V = S
	F = T
	G = U
	H = t
	at = as
x:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
z:
	co = m.G1
	if co == 0 {
		goto A
	}
	W = V
	Y = at
B:
	cp = m.G1
	if cp == 0 {
		goto C
	}
	al = W
	J = Y
D:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 4) != 0 {
		goto E
	}
	ap = al
F:
	cW = m.G1
	if cW == 0 {
		I = ap
		av = J
		goto e
	}
	aZ = ap
	au = J
G:
	cX = m.G1
	if cX != 0 {
		goto H
	}
	a0 = base.I32_wrap_i64(au)
I:
	I = a0
	av = au
e:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
	a1 = I
K:
	c1 = m.G1
	if c1 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 28
	be = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	db = *(*int64)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = bf
	aw = bj
	aa = bg
	ab = bh
	t = bi
	aq = db
	goto h
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = p
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 28
	m.StepsLeft = b
	return 0
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	g = bq
	goto j
k:
	bs = m.G0
	ax = bs - 112
	m.G0 = ax
	c = ax
	goto l
m:
	u = 0
	bu = m.G1
	if bu == 2 {
		goto M
	}
	d = K
	w = u
	x = u
	az = u
	aA = u
N:
	bE = m.G1
	if bE == 2 {
		goto O
	}
	L = u
P:
	bL = m.G1
	if bL == 0 {
		goto Q
	}
	j = az
	y = aA
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
	ac = w
	z = x
	A = j
T:
	bP = m.G1
	if bP == 0 {
		goto U
	}
	ae = ac
V:
	bQ = m.G1
	aE = 0
	if base.B2i32(bQ == aE)|base.B2i32(L == aE) != 0 {
		goto W
	}
X:
	bS = m.G1
	if bS == 0 {
		goto Y
	}
	aF = ae
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	B = aF
	C = z
	D = A
b:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(L == 1) != 0 {
		goto ab
	}
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	aI = B
	aJ = C
	aK = D
ae:
	bZ = m.G1
	if bZ == 0 {
		goto af
	}
	af = aI
ag:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(L == 2) != 0 {
		goto ah
	}
ai:
	b4 = m.G1
	if b4 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ce = m.G1
	if ce == 1 {
		k = K
		l = aa
		n = ab
		o = t
		r = aq
		p = 0
		goto a
	}
	ak = aL
	goto n
M:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = bz
	w = bA
	x = bD
	az = bB
	aA = bC
	goto N
c:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aj
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ah
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	aL = 0
	goto f
O:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	L = bK
	goto P
Q:
	bM = m.G0
	aB = bM - 16
	m.G0 = aB
	j = base.B2i32(d == 0)
	y = aB
	goto R
S:
	if j != 0 {
		B = w
		C = x
		D = j
		goto b
	}
	if d&3 != 0 {
		B = w
		C = x
		D = j
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO&31 != 12 {
		B = w
		C = x
		D = j
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aD = aC & -2
	ac = aD
	z = aC
	A = aD
	goto T
U:
	N = ac
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 18085776 {
		aF = N
		goto Z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if ad != 0 {
		N = ad
		goto ak
	}
	ae = ad
	goto V
W:
	m.StepsLeft = b - 1
	Fn4019(m, A, 18085776)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		ag = ae
		ah = z
		ai = A
		aj = 0
		goto c
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aG = d + 20
	if z&1 == 0 {
		goto al
	}
	O = aG
am:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(O+28))))
	if bV&14336 == 6144 {
		aI = O
		aJ = z
		aK = A
		goto ae
	}
	m.G0 = y + 16
	aL = O
	goto f
al:
	bU = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = bU
	goto am
ab:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16877298)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bX = m.G1
	if bX == aH {
		ag = B
		ah = C
		ai = D
		aj = aH
		goto c
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	b1 = Fn6057(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y))) = b1
	af = b0
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3993(m, af, 16996176, y)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		ag = af
		ah = aJ
		ai = aK
		aj = 2
		goto c
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a2 = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a2
	P = c + 80
	Q = c + 48
	R = c + 40
	ar = a3
	goto p
q:
	m.StepsLeft = b - 1
	Fn8296(m, P, Q, R)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ch = m.G1
	if ch == aM {
		k = P
		l = Q
		n = R
		o = t
		r = ar
		p = aM
		goto a
	}
	goto r
s:
	a4 = 2000001
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 2000000001
	S = c + 104
	T = c + 32
	U = c + 24
	as = a5
	goto t
u:
	m.StepsLeft = b - 1
	Fn8211(m, S, T, U)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		k = S
		l = T
		n = U
		o = t
		r = as
		p = 2
		goto a
	}
	goto v
w:
	dc = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dc
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a6
	V = c + 16
	F = c + 8
	G = c + 72
	H = c - -64
	at = a6
	goto x
y:
	m.StepsLeft = b - 1
	Fn8223(m, V, F, G, H)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		k = V
		l = F
		n = G
		o = H
		r = at
		p = 3
		goto a
	}
	goto z
A:
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	W = base.B2i32(a7&1 == 0)
	Y = a7
	goto B
C:
	if W != 0 {
		aZ = W
		au = Y
		goto G
	}
	Z = Y >> 1
	aN = base.B2i32(2147483647 < uint64(Z+1073741824))
	if aN != 0 {
		al = aN
		J = Z
		goto D
	}
	aO = 1
	I = base.I32_wrap_i64(Z)<<(uint(aO)%32) | aO
	av = Z
	goto e
E:
	aP = 0
	cr = m.G1
	if cr == 2 {
		goto an
	}
	h = J
	aQ = aP
	a8 = 0
ao:
	cx = m.G1
	if cx == 2 {
		goto ap
	}
	aR = aP
aq:
	cE = m.G1
	if cE == 0 {
		goto ar
	}
	X = aQ
	f = a8
as:
	cG = m.G1
	aT = 0
	if base.B2i32(cG == aT)|base.B2i32(aR == aT) != 0 {
		goto at
	}
	e = X
au:
	cJ = m.G1
	if cJ == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cV = m.G1
	if cV == 1 {
		k = al
		l = F
		n = G
		o = H
		r = J
		p = 4
		goto a
	}
	ap = ao
	goto F
an:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 20
	cv = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cv)))
	dd = *(*int64)(unsafe.Add(a, uint32(am)))
	de = *(*int64)(unsafe.Add(a, uint32(am)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(am)+8))
	h = dd
	aQ = cw
	a8 = de
	goto ao
aw:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(an))) = h
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(an)+12)) = f
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 20
	ao = 0
	goto d
ap:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aR = cD
	goto aq
ar:
	if !(uint64(h+1073741824) <= 2147483647) {
		a9 = h >> 63
		cF = *(*int32)(unsafe.Add(a, _consts[33]))
		X = cF
		f = a9 ^ h - a9
		goto as
	}
	aS = 1
	ao = base.I32_wrap_i64(h)<<(uint(aS)%32) | aS
	goto d
at:
	aU = 1
	m.StepsLeft = b - 1
	cH = Fn3252(m, X, 2, aU)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aU {
		goto aw
	}
	e = cH
	goto au
av:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV&16384 != 0 {
		goto ax
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(cK))) = f
	if 4294967296 <= uint64(f) {
		goto ay
	}
	aY = base.B2i32(base.I32_wrap_i64(f) != 0)
az:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aY
aA:
	if h < 0 {
		goto aB
	}
aC:
	ao = e
	goto d
ax:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = f
	if base.I32_wrap_i64(f) != 0 {
		goto aD
	}
	aW = 0
aE:
	if 4294967296 <= uint64(f) {
		goto aF
	}
	aX = aW
aG:
	*(*int32)(unsafe.Add(a, uint32(e))) = aV&-16744449 | aX
	goto aA
aD:
	aW = 32768
	goto aE
aF:
	aX = 65536
	goto aG
ay:
	aY = 2
	goto az
aB:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cL & -8193
	goto aC
H:
	a0 = aZ
	goto I
J:
	m.StepsLeft = b - 1
	cZ = Fn6098(m, I)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		k = I
		l = F
		n = G
		o = H
		r = av
		p = 5
		goto a
	}
	a1 = cZ
	goto K
L:
	m.G0 = c + 112
	m.StepsLeft = b
	return a1
}
func Fn8300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aU, aV, aW, aX, aY, j, aZ, a0, a1, a2, a3, a4, e, f, p int32
	var O, ah, ai, a5, a6, a7, a8, a9, ba, bb, k, bc, bd, aj, B, g int32
	var be, C, ak, D, q, c, bf, al, P, bg, am, Q, bh, bi, bj, bk int32
	var bl, R, bm, bn, bo, r, an, ao, bp, bq, br, bs, bt, bu, bv, ap int32
	var bw, aq, bx, E, F, by, ar, S, bz, bA, h, bB, T, as, bC, at int32
	var au, bD, bE, bF, bG, bH, bI, U, bJ, bK, bL, av, bM, G, bN, V int32
	var bO, H, s, W, X, I, aw, t, J, l, bP, u, bQ, Y, bR, bS int32
	var v, bT, ax, bU, bV, bW, bX, bY, bZ, b0, d, b1, b2, b3, b4, b5 int32
	var b6, b7, ay, b8, az, b9, ca, cb, aA, cc, cd, aB, aC, ce, cf, cg int32
	var ch, ci, cj, aD, ck, cl, cm, cn, co, aE, cp, n, cq, aF, cr, aG int32
	var aH, Z, aa, K, cs, ab, ac, ad, ct, aI, cu, cv, cw, cx, cy, cz int32
	var cA, aJ, cB, cC, cD, cE, cF, cG, cH, aK, cI, cJ, ae, cK, aL, aM int32
	var cL, cM, cN, cO, cP, cQ, cR, aN, cS, cT, cU, cV, cW, cX, cY, i int32
	var aO, aP, cZ, c0, aQ, w, L, c1, aR, af, c2, aS, aT, ag, c3, c4 int32
	var c5, x, y, z, A, c6, c7, c8, c9, da, db, o, dc, dd, de int32
	N = 0
	aU = m.G1
	if aU == 2 {
		goto k
	}
	e = l0
	f = l1
	p = l2
	O = l3
	ah = N
	ai = N
l:
	a5 = m.G1
	if a5 == 2 {
		goto m
	}
	k = N
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
	B = ah
	g = ai
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	D = e
	q = f
	c = B
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	P = D
t:
	bg = m.G1
	am = 0
	if base.B2i32(bg == am)|base.B2i32(k == am) != 0 {
		goto u
	}
	G = P
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	V = G
c:
	bO = m.G1
	if bO == 0 {
		goto x
	}
	t = V
	J = q
	l = c
d:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	u = J
z:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 1) != 0 {
		goto A
	}
	v = t
B:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	n = u
D:
	cq = m.G1
	if cq != 0 {
		goto E
	}
	if n == 2 {
		i = v
		aO = n
		aP = l
		goto F
	}
	m.StepsLeft = b - 1
	aF = Fn3087(m, n, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	m.StepsLeft = b - 1
	cr = Fn3087(m, n, 1)
	a = m.M
	b = m.StepsLeft
	aG = aF
	aH = cr
G:
	Z = aG
	aa = l
	K = aH
e:
	cs = m.G1
	if cs == 0 {
		goto H
	}
	ab = Z
	ac = K
	ad = aa
I:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(k == 3) != 0 {
		goto J
	}
K:
	cY = m.G1
	if cY == 0 {
		goto L
	}
	i = ab
	aO = ac
	aP = ad
F:
	cZ = m.G1
	if cZ == 0 {
		goto M
	}
	ag = aO
N:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(k == 4) != 0 {
		goto O
	}
P:
	c5 = m.G1
	if c5 == 0 {
		goto Q
	}
	m.StepsLeft = b
	return
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 24
	aY = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = aZ
	f = a4
	p = a0
	O = a1
	ah = a2
	ai = a3
	goto l
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = A
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = g
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 24
	m.StepsLeft = b
	return
m:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	k = bb
	goto n
o:
	bd = m.G0
	aj = bd - 32
	m.G0 = aj
	B = base.B2i32(f&1 == 0)
	g = aj
	goto p
q:
	if B != 0 {
		t = e
		J = f
		l = B
		goto d
	}
	C = f >> 1
	if C == 0 {
		ab = e
		ac = f
		ad = C
		goto I
	}
	if e&1 == 0 {
		t = e
		J = f
		l = C
		goto d
	}
	ak = e >> 1
	D = base.B2i32(ak != -1073741824)
	q = ak
	c = C
	goto r
s:
	if D != 0 {
		V = D
		goto c
	}
	al = base.B2i32(c != -1)
	if c != -1 {
		V = al
		goto c
	}
	P = al
	goto t
u:
	Q = 0
	bh = m.G1
	if bh == 2 {
		goto R
	}
	r = 1073741824
	an = Q
	ao = Q
S:
	bp = m.G1
	if bp == 2 {
		goto T
	}
	ap = Q
U:
	bw = m.G1
	if bw == 0 {
		goto V
	}
	E = an
	F = ao
W:
	by = m.G1
	ar = 0
	if base.B2i32(by == ar)|base.B2i32(ap == ar) != 0 {
		goto X
	}
	h = E
Y:
	bB = m.G1
	if bB == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bM = m.G1
	if bM == 1 {
		x = P
		y = q
		z = c
		A = 0
		goto a
	}
	G = av
	goto v
R:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 12
	bl = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	bn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(R)+8))
	r = bm
	an = bn
	ao = bo
	goto S
aa:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(U))) = r
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = F
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 12
	av = 0
	goto f
T:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ap = bv
	goto U
V:
	aq = r >> 31
	bx = *(*int32)(unsafe.Add(a, _consts[33]))
	E = bx
	F = aq ^ r - aq
	goto W
X:
	S = 1
	m.StepsLeft = b - 1
	bz = Fn3252(m, E, S, S)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == S {
		goto aa
	}
	h = bz
	goto Y
Z:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if T&16384 != 0 {
		goto ab
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = F
	at = T
	au = 1
ac:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = au
	if r < 0 {
		goto ad
	}
ae:
	av = h
	goto f
ab:
	as = T&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	at = as
	au = F
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(h))) = at & -8193
	goto ae
w:
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	Z = G
	aa = c
	K = 1
	goto e
x:
	H = base.I32_div_s(q, c)
	s = q - c*H
	if 0 < c {
		goto af
	}
	if s <= 0 {
		W = H
		X = s
		goto g
	}
ag:
	W = H - 1
	X = s + c
g:
	I = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = W<<(uint(I)%32) | I
	aw = X << (uint(I) % 32)
	Z = aw
	aa = c
	K = aw | I
	goto e
af:
	if s < 0 {
		goto ag
	}
	W = H
	X = s
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	u = g + 16
	goto z
A:
	Y = 1
	m.StepsLeft = b - 1
	bR = Fn8625(m, t, 3713, Y, u)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == Y {
		x = t
		y = u
		z = l
		A = Y
		goto a
	}
	v = bR
	goto B
C:
	ax = 0
	bU = m.G1
	if bU == 2 {
		goto ah
	}
	d = v
ai:
	b1 = m.G1
	if b1 == 2 {
		goto aj
	}
	ay = ax
ak:
	b8 = m.G1
	if b8 != 0 {
		goto al
	}
	az = base.B2i32(d == 0)
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
ao:
	cb = m.G1
	aA = 0
	if base.B2i32(cb == aA)|base.B2i32(ay == aA) != 0 {
		goto ap
	}
	aB = d
aq:
	aC = aB
ar:
	ce = m.G1
	if ce == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cp = m.G1
	if cp == 1 {
		x = v
		y = u
		z = l
		A = 2
		goto a
	}
	n = aE
	goto D
ah:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	d = b0
	goto ai
at:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aD = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aD
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = d
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + aD
	aE = 0
	goto h
aj:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ay = b7
	goto ak
al:
	az = ax
	goto am
an:
	if az != 0 {
		goto i
	}
	if d&3 != 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if ca&31 == 7 {
		aC = d
		goto ar
	}
i:
	goto ao
ap:
	m.StepsLeft = b - 1
	cc = Fn6096(m, d, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto at
	}
	aB = cc
	goto aq
as:
	aE = aC
	goto h
E:
	aG = v
	aH = n
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(O))) = K
	m.G0 = g + 32
	m.StepsLeft = b
	return
J:
	aI = 0
	cu = m.G1
	if cu == 2 {
		goto au
	}
	aJ = aI
av:
	cB = m.G1
	if cB == 2 {
		goto aw
	}
	aK = aI
ax:
	cI = m.G1
	if cI == 0 {
		goto ay
	}
	ae = aJ
az:
	cK = m.G1
	aL = 0
	if base.B2i32(cK == aL)|base.B2i32(aK == aL) != 0 {
		goto aA
	}
aB:
	cM = m.G1
	if cM == 0 {
		goto aC
	}
aD:
	cX = m.G1
	if cX == 1 {
		x = ab
		y = ac
		z = ad
		A = 3
		goto a
	}
	goto K
au:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aJ = cA
	goto av
aE:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aM
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + aN
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = ae
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aN
	goto aD
aw:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aK = cH
	goto ax
ay:
	cJ = *(*int32)(unsafe.Add(a, _consts[56]))
	ae = cJ
	goto az
aA:
	aM = 0
	m.StepsLeft = b - 1
	Fn3993(m, ae, 16951680, aM)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	if i == 0 {
		goto j
	}
	if i&3 != 0 {
		goto j
	}
	w = i + 4
b:
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if L == 0 {
		goto aF
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if c1&8220 != 0 {
		goto aG
	}
	aS = L
aH:
	aT = aS
aI:
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	ag = c0
	goto N
j:
	switch i {
	case 0:
		w = 18725124
		goto b
	default:
	case 2:
		goto aJ
	case 6:
		goto aK
	}
	if i&1 != 0 {
		goto aL
	}
	aQ = 18726620
aM:
	w = aQ
	goto b
aK:
	w = 18725120
	goto b
aJ:
	w = 18725116
	goto b
aL:
	aQ = 18725052
	goto aM
aF:
	aT = 0
	goto aI
aG:
	aR = L
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(aR+20)))
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if c2&8220 != 0 {
		aR = af
		goto aN
	}
	aS = af
	goto aH
O:
	m.StepsLeft = b - 1
	Fn3993(m, ag, 16995717, g)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		x = i
		y = ag
		z = aP
		A = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8327(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ah, ai, aj, ak, al, l, am, an, ao, ap, e, F, G, H, aq int32
	var ar, as, at, au, av, aw, n, ax, ay, I, J, K, L, v, o, w int32
	var h, az, N, aA, O, b, x, aB, P, Q, y, R, p, aC, S, T int32
	var U, q, aD, V, aE, aF, z, aG, f, i, aH, aI, A, aJ, aK, W int32
	var d, r, aL, aM, X, aN, aO, aP, Y, j, aQ, Z, s, aa, ab, ac int32
	var t, B, ad, k, aR, ae, af, ag, aS, aT, C, D, E, aU, aV, aW int32
	var aX, aY, aZ, u, a0, a1, a2 int32
	g = 0
	ah = m.G1
	if ah == 2 {
		goto f
	}
	e = l0
	F = g
	G = g
	H = g
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	n = g
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	v = F
	o = G
	w = g
	h = H
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	N = w
m:
	aA = m.G1
	if aA == 0 {
		goto n
	}
	b = v
	x = o
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	p = x
q:
	aC = m.G1
	if aC == 0 {
		goto r
	}
	q = p
s:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(n == V) != 0 {
		goto t
	}
	z = b
u:
	aG = m.G1
	if aG == 0 {
		d = z
		r = q
		goto d
	}
	f = z
	i = q
b:
	aH = m.G1
	if aH == 0 {
		goto v
	}
w:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
	W = f
y:
	d = W
	r = i
d:
	aL = m.G1
	aM = m.G1
	if aM != 0 {
		goto z
	}
	X = base.B2i32(d&1 == 0)
A:
	if aL|X != 0 {
		goto B
	}
	j = d >> 1
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
	k = j
E:
	aR = m.G1
	if aR != 0 {
		goto F
	}
	ae = 253952
	if k&ae != ae {
		goto a
	}
	af = (k+512)&7680 | k&-253441
G:
	ag = af
H:
	aS = m.G1
	if aS == 0 {
		goto I
	}
a:
	aT = m.G1
	if aT == 0 {
		goto J
	}
K:
	m.StepsLeft = c
	return
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = am
	F = ap
	G = an
	H = ao
	goto g
c:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = E
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	m.StepsLeft = c
	return
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	n = aw
	goto i
j:
	ay = m.G0
	I = 16
	J = ay - I
	m.G0 = J
	K = *(*int32)(unsafe.Add(a, uint32(e+I)))
	L = int32(uint32(K)>>9) & 15
	v = K
	o = L
	w = base.B2i32(11 < uint32(L))
	h = J
	goto k
l:
	if w != 0 {
		goto a
	}
	N = int32(1) << (uint(o) % 32) & 2640
	goto m
n:
	if N != 0 {
		k = v
		goto E
	}
	if o != 2 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	b = O
	x = base.B2i32(O&1 == 0)
	goto o
p:
	if x != 0 {
		p = base.B2i32(b == 0)
		goto q
	}
	P = 1
	Q = base.I32_rem_s(b>>(uint(P)%32), int32(400))
	y = Q << (uint(P) % 32)
	if Q < 0 {
		goto L
	}
	R = y
M:
	d = R | 1
	r = y
	goto d
L:
	R = y + 800
	goto M
r:
	if p != 0 {
		f = b
		i = p
		goto b
	}
	S = b & 2
	if S != 0 {
		f = b
		i = S
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = base.B2i32(T&31 != 10)
	if T&31 != 10 {
		f = b
		i = U
		goto b
	}
	q = U
	goto s
t:
	m.StepsLeft = c - 1
	aE = Fn3322(m, b, 801)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		C = b
		D = q
		E = 0
		goto c
	}
	z = aE
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = 801
	goto w
x:
	A = 1
	m.StepsLeft = c - 1
	aJ = Fn8625(m, f, 37, A, h)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == A {
		C = f
		D = i
		E = A
		goto c
	}
	W = aJ
	goto y
z:
	X = r
	goto A
B:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 2) != 0 {
		goto N
	}
	Y = d
O:
	j = Y
	goto C
N:
	m.StepsLeft = c - 1
	aO = Fn5901(m, d)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		C = d
		D = r
		E = 2
		goto c
	}
	Y = aO
	goto O
D:
	Z = 0
	if j < Z {
		goto P
	}
	s = j
Q:
	if s&3 == 0 {
		goto R
	}
S:
	t = 28
e:
	B = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ad = int32(uint32(B)>>13) & 31
	if uint32(ad) <= uint32(t) {
		goto a
	}
	ag = (B+512)&7680 | (B&-261633 | (ad-t)<<13)
	goto H
P:
	s = Z - j
	goto Q
R:
	aa = 29
	ab = 100
	ac = base.I32_div_u_s(s, ab)
	if ac*ab != s {
		t = aa
		goto e
	}
	if ac&3 == 0 {
		t = aa
		goto e
	}
	goto S
F:
	af = k
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ag
	goto a
J:
	m.G0 = h + 16
	goto K
}
func Fn8378(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bl, bm, bn, bo, bp, q, bq, br, bs, bt, bu, bv, c, r, aA int32
	var aB, s, aa, bw, bx, by, bz, bA, bB, bC, f, bD, aC, aD, ab, g int32
	var bE, aE, I, bF, bG, bH, bI, bJ, J, bK, bL, bM, bN, h, aF, aG int32
	var aH, bO, bP, bQ, bR, bS, bT, bU, aI, bV, bW, ac, aJ, B, bX, bY int32
	var ad, K, ae, af, bZ, aK, b0, b1, L, b2, aL, b3, b4, ag, b5, b6 int32
	var b7, b8, b9, ca, N, cb, cc, cd, aM, ce, d, cf, t, cg, ch, aN int32
	var aO, ah, O, u, ci, P, ai, aj, cj, aP, ck, cl, Q, cm, aQ, aR int32
	var cn, aS, e, R, co, cp, S, cq, cr, cs, ct, cu, C, cv, cw, cx int32
	var cy, cz, ak, T, aT, al, aU, cA, cB, cC, cD, cE, cF, cG, am, cH int32
	var aV, an, ao, ap, cI, aW, cJ, cK, v, cL, aX, cM, cN, aY, aq, cO int32
	var aZ, cP, cQ, a0, a1, a2, cR, cS, cT, cU, cV, cW, D, cX, cY, cZ int32
	var a3, c0, ar, c1, a4, c2, c3, c4, U, w, x, c5, V, c6, c7, c8 int32
	var c9, da, E, db, dc, dd, de, df, as, W, a5, at, a6, dg, dh, di int32
	var dj, dk, dl, dm, au, dn, a7, av, aw, ax, do, a8, dp, dq, y, dr int32
	var a9, ds, dt, ba, ay, du, bb, dv, dw, bc, bd, be, dx, dy, dz, dA int32
	var dB, dC, F, dD, dE, dF, bf, dG, z, dH, dI, G, dJ, dK, dL, bg int32
	var dM, dN, bh, bi, az, bj, bk, dO, H, X, Y, Z, dP, dQ, dR, i int32
	var j, k, l, n, o, dS, dT, dU, dV, dW, dX, A, dY, dZ, d0 int32
	p = 0
	bl = m.G1
	if bl == 2 {
		goto k
	}
	c = l0
	r = p
	aA = p
	aB = p
	s = p
	aa = p
l:
	bw = m.G1
	if bw == 2 {
		goto m
	}
	f = p
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	ab = aA
	g = aB
p:
	bE = m.G1
	aE = 0
	if base.B2i32(bE == aE)|base.B2i32(f == aE) != 0 {
		goto q
	}
	d = aa
r:
	cf = m.G1
	if cf != 0 {
		goto s
	}
	t = base.B2i32(c == 0)
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	ah = r
	O = t
	u = s
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	aj = ah
x:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	Q = aj
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	e = c
	R = O
D:
	co = m.G1
	if co == 0 {
		goto E
	}
F:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	ar = Q
H:
	c1 = m.G1
	if c1 == 0 {
		bi = e
		az = ar
		bj = R
		bk = u
		goto I
	}
	a4 = ar
J:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	U = a4
	w = R
	x = u
L:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	z = U
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	G = e
P:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
	bh = G
T:
	bi = bh
	az = z
	bj = w
	bk = x
I:
	dO = m.G1
	if dO == 0 {
		goto U
	}
	H = bi
	X = az
	Y = bj
	Z = bk
c:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
W:
	dR = m.G1
	if dR == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bq
	r = bv
	aA = br
	aB = bs
	s = bt
	aa = bu
	goto l
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = o
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 24
	m.StepsLeft = b
	return 0
m:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	f = bC
	goto n
o:
	aC = m.G0
	aD = aC - 32
	m.G0 = aD
	ab = aC
	g = aD
	goto p
q:
	I = 0
	bF = m.G1
	if bF == 2 {
		goto Y
	}
	h = c
	aF = I
	aG = I
	aH = I
Z:
	bO = m.G1
	if bO == 2 {
		goto aa
	}
	aI = I
ab:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	ad = h
	K = aF
	ae = aG
	af = aH
ad:
	bZ = m.G1
	aK = 0
	if base.B2i32(bZ == aK)|base.B2i32(aI == aK) != 0 {
		goto ae
	}
	L = K
af:
	b2 = m.G1
	if b2 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ce = m.G1
	if ce == 1 {
		i = c
		j = r
		k = ab
		l = s
		n = aa
		o = 0
		goto a
	}
	d = aM
	goto r
Y:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	h = bK
	aF = bL
	aG = bN
	aH = bM
	goto Z
ah:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ad
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
	aM = 0
	goto d
aa:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aI = bU
	goto ab
ac:
	bW = m.G0
	ac = bW - 16
	m.G0 = ac
	if h == 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	B = h + 4
b:
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	bY = Fn6056(m, bX)
	a = m.M
	b = m.StepsLeft
	ad = 0
	K = bY
	ae = ac + 15
	af = ac
	goto ad
e:
	switch h {
	case 0:
		B = 18725124
		goto b
	default:
	case 2:
		goto ai
	case 6:
		goto aj
	}
	if h&1 != 0 {
		goto ak
	}
	aJ = 18726620
al:
	B = aJ
	goto b
aj:
	B = 18725120
	goto b
ai:
	B = 18725116
	goto b
ak:
	aJ = 18725052
	goto al
ae:
	m.StepsLeft = b - 1
	b0 = Fn8430(m, K, ae, 4644)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ah
	}
	L = b0
	goto af
ag:
	if L == 2 {
		ag = ad
		goto f
	}
	aL = L + 16
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if b3&32 == 0 {
		ag = aL
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	ag = b4
f:
	m.G0 = af + 16
	aM = ag
	goto d
s:
	t = ab
	goto t
u:
	if t != 0 {
		H = c
		X = r
		Y = t
		Z = s
		goto c
	}
	if c&3 != 0 {
		H = c
		X = r
		Y = t
		Z = s
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if ch&31 != 12 {
		H = c
		X = r
		Y = t
		Z = s
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aO = aN & -2
	ah = aO
	O = aO
	u = aN
	goto v
w:
	P = ah
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 18087952 {
		Q = P
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if ai != 0 {
		P = ai
		goto am
	}
	aj = ai
	goto x
y:
	m.StepsLeft = b - 1
	Fn4019(m, O, 18087952)
	a = m.M
	b = m.StepsLeft
	aP = 1
	ck = m.G1
	if ck == aP {
		i = c
		j = aj
		k = O
		l = u
		n = d
		o = aP
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aQ = c + 20
	aR = u & 1
	if aR != 0 {
		goto an
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = cn
ao:
	e = aS
	R = aR
	goto D
an:
	aS = aQ
	goto ao
E:
	if e != 0 {
		a4 = Q
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	goto F
G:
	S = 0
	cq = m.G1
	if cq == 2 {
		goto ap
	}
	ak = 16941261
	T = g
	aT = S
	al = S
	aU = S
aq:
	cA = m.G1
	if cA == 2 {
		goto ar
	}
	am = S
as:
	cH = m.G1
	if cH == 0 {
		goto at
	}
	ao = aT
	ap = aU
au:
	cI = m.G1
	aW = 0
	if base.B2i32(cI == aW)|base.B2i32(am == aW) != 0 {
		goto av
	}
	v = ao
aw:
	cL = m.G1
	if cL == 0 {
		goto ax
	}
	aq = al
ay:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(am == 1) != 0 {
		goto az
	}
aA:
	cQ = m.G1
	if cQ == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c0 = m.G1
	if c0 == 1 {
		i = e
		j = Q
		k = R
		l = u
		n = d
		o = 2
		goto a
	}
	ar = a3
	goto H
ap:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 20
	cu = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ak = cv
	T = cz
	aT = cw
	al = cx
	aU = cy
	goto aq
h:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a2
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ap
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 20
	a3 = 0
	goto g
ar:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	am = cG
	goto as
at:
	aV = m.G0
	an = aV - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = T
	ao = aV
	ap = an
	goto au
av:
	m.StepsLeft = b - 1
	cJ = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		a0 = ao
		a1 = al
		a2 = 0
		goto h
	}
	v = cJ
	goto aw
ax:
	aX = v + 16
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if cM&32 != 0 {
		goto aC
	}
	aY = aX
aD:
	aq = aY
	goto ay
aC:
	cN = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cN
	goto aD
az:
	m.StepsLeft = b - 1
	Fn7445(m, v, aq, ak, T)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cP = m.G1
	if cP == aZ {
		a0 = v
		a1 = aq
		a2 = aZ
		goto h
	}
	goto aA
aB:
	m.G0 = ap + 16
	a3 = v
	goto g
K:
	c3 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	c4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	U = g + 16
	w = c4
	x = c3
	goto L
M:
	V = 0
	c6 = m.G1
	if c6 == 2 {
		goto aE
	}
	as = 16988841
	W = U
	a5 = V
	at = V
	a6 = V
aF:
	dg = m.G1
	if dg == 2 {
		goto aG
	}
	au = V
aH:
	dn = m.G1
	if dn == 0 {
		goto aI
	}
	aw = a5
	ax = a6
aJ:
	do = m.G1
	a8 = 0
	if base.B2i32(do == a8)|base.B2i32(au == a8) != 0 {
		goto aK
	}
	y = aw
aL:
	dr = m.G1
	if dr == 0 {
		goto aM
	}
	ay = at
aN:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(au == 1) != 0 {
		goto aO
	}
aP:
	dw = m.G1
	if dw == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dG = m.G1
	if dG == 1 {
		i = e
		j = U
		k = w
		l = x
		n = d
		o = 3
		goto a
	}
	z = bf
	goto N
aE:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 20
	da = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	dc = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	de = *(*int32)(unsafe.Add(a, uint32(E)+16))
	df = *(*int32)(unsafe.Add(a, uint32(E)+4))
	as = db
	W = df
	a5 = dc
	at = dd
	a6 = de
	goto aF
j:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = be
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(F))) = as
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ax
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 20
	bf = 0
	goto i
aG:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	au = dm
	goto aH
aI:
	a7 = m.G0
	av = a7 - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = W
	aw = a7
	ax = av
	goto aJ
aK:
	m.StepsLeft = b - 1
	dp = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		bc = aw
		bd = at
		be = 0
		goto j
	}
	y = dp
	goto aL
aM:
	a9 = y + 16
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if ds&32 != 0 {
		goto aR
	}
	ba = a9
aS:
	ay = ba
	goto aN
aR:
	dt = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = dt
	goto aS
aO:
	m.StepsLeft = b - 1
	Fn7445(m, y, ay, as, W)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dv = m.G1
	if dv == bb {
		bc = y
		bd = ay
		be = bb
		goto j
	}
	goto aP
aQ:
	m.G0 = ax + 16
	bf = y
	goto i
O:
	dI = *(*int32)(unsafe.Add(a, uint32(e)))
	G = dI
	goto P
Q:
	m.StepsLeft = b - 1
	Fn8356(m, w, x, G, z)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		i = G
		j = z
		k = w
		l = x
		n = d
		o = 4
		goto a
	}
	goto R
S:
	bg = 1
	m.StepsLeft = b - 1
	dM = Fn7565(m, z, 16942009, bg)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == bg {
		i = G
		j = z
		k = w
		l = x
		n = d
		o = 5
		goto a
	}
	bh = dM
	goto T
U:
	m.G0 = g + 32
	m.StepsLeft = b
	return az
V:
	m.StepsLeft = b - 1
	Fn4020(m, H, 16783904)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		i = H
		j = X
		k = Y
		l = Z
		n = d
		o = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, I, J, K, L, N, h, O, P, Q, R, S, b, d, i, t int32
	var u, T, U, V, W, X, Y, Z, v, aa, ab, r, f, ac, ad, g int32
	var w, ae, x, y, z, af, A, B, ag, s, o, C, j, c, ah, ai int32
	var D, aj, ak, E, p, F, al, q, G, am, H, k, an, ao, ap, aq int32
	var ar, as, at, l, au, av, aw int32
	n = 0
	I = m.G1
	if I == 2 {
		goto g
	}
	b = l0
	d = l1
	i = l2
	t = n
	u = n
h:
	T = m.G1
	if T == 2 {
		goto i
	}
	v = n
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
	r = n
	f = u
l:
	ac = m.G1
	if ac == 0 {
		goto m
	}
	o = i
	C = r
	j = t
	c = f
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
p:
	ai = m.G1
	D = 0
	if base.B2i32(ai == D)|base.B2i32(v == D) != 0 {
		goto q
	}
d:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	H = c
s:
	k = H
a:
	an = m.G1
	if an == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 20
	N = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b = O
	d = P
	i = Q
	t = S
	u = R
	goto h
u:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
	m.StepsLeft = e
	return 0
i:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = Z
	goto j
k:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	r = base.B2i32(ab&31 != 1)
	f = 10
	goto l
m:
	if r != 0 {
		k = f
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ad != g&-1945632769 {
		k = f
		goto a
	}
	w = int32(uint32(g)>>19) & 127
	ae = *(*int32)(unsafe.Add(a, _consts[57]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ae+g&524287*20+17))))
	if uint32(x) < uint32(w) {
		goto v
	}
	y = x
w:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(y) <= uint32(z) {
		k = f
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	A = 524287
	B = af&A | g&2146959360
	if B == A {
		k = f
		goto a
	}
	if g&1610612736 != 0 {
		goto x
	}
	s = b
y:
	*(*int32)(unsafe.Add(a, uint32(s+z<<2+12))) = d
	o = B
	C = base.B2i32(d == 0)
	j = g
	c = s
	goto n
v:
	y = w
	goto w
x:
	ag = *(*int32)(unsafe.Add(a, uint32(b+12)))
	s = ag
	goto y
o:
	if C != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	goto p
q:
	m.StepsLeft = e - 1
	Fn4467(m, c, d)
	a = m.M
	e = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto u
	}
	goto d
r:
	if o == j {
		goto b
	}
	E = o & 470286335
	if base.B2i32(b == 0)|b&3 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p&31 != 26 {
		goto e
	}
	if p&127002 == 53274 {
		goto e
	}
	if j&268435456 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p & -131078
f:
	if b == c {
		goto b
	}
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&31 != 26 {
		goto c
	}
	if q&127002 == 53274 {
		goto c
	}
	if j&268435456 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q & -131078
b:
	H = d
	goto s
e:
	F = b + 8
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = al&1677197312 | E
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = p | 131072
	goto f
c:
	G = c + 8
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = am&1677197312 | E
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = q | 131072
	goto b
t:
	m.StepsLeft = e
	return k
}
func Fn8778(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aM, aN, aO, aP, aQ, o, aR, aS, aT, aU, aV, aW, v, x, ak int32
	var al, am, an, aX, aY, aZ, a0, a1, a2, a3, w, a4, a5, ao, Q, a6 int32
	var ap, aq, c, e, d, y, z, a7, ar, a8, R, as, A, f, B, at int32
	var C, D, E, a9, au, g, ba, bb, S, bc, h, p, i, bd, av, be int32
	var T, aw, F, j, U, G, H, V, bf, W, I, bg, bh, ax, ay, X int32
	var az, bi, k, l, n, bj, aA, aB, bk, bl, bm, bn, bo, Y, bp, bq int32
	var br, J, Z, aa, bs, bt, bu, bv, bw, bx, by, ab, bz, aC, bA, bB int32
	var ac, bC, aD, bD, bE, aE, aF, bF, bG, bH, bI, bJ, bK, ad, bL, bM int32
	var bN, bO, bP, q, r, s, bQ, aG, aH, bR, bS, bT, bU, bV, ae, bW int32
	var bX, bY, K, af, ag, bZ, b0, b1, b2, b3, b4, b5, ah, b6, aI, b7 int32
	var b8, ai, b9, aJ, ca, cb, aK, aL, cc, cd, ce, cf, cg, ch, aj, ci int32
	var cj, ck, cl, cm, L, N, O, P, cn, co, cp, cq, cr, cs, t, ct int32
	var cu, cv int32
	u = 0
	aM = m.G1
	if aM == 2 {
		goto f
	}
	v = l0
	x = l1
	ak = u
	al = u
	am = u
	an = u
g:
	aX = m.G1
	if aX == 2 {
		goto h
	}
	w = u
i:
	a4 = m.G1
	if a4 == 0 {
		goto j
	}
	c = x
	e = ak
	d = al
	y = am
	z = an
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	C = c
	D = e
	E = d
m:
	a9 = m.G1
	au = 0
	if base.B2i32(a9 == au)|base.B2i32(w == au) != 0 {
		goto n
	}
	S = D
o:
	bc = m.G1
	if bc == 0 {
		ay = C
		X = S
		az = E
		goto p
	}
	h = C
	p = S
	i = E
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	G = h
	H = p
	V = i
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(w == 1) != 0 {
		goto t
	}
	ax = H
u:
	ay = G
	X = ax
	az = V
p:
	bi = m.G1
	if bi == 0 {
		goto v
	}
	k = ay
	l = X
	n = az
a:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(w == 2) != 0 {
		goto w
	}
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	q = k
	r = l
	s = n
b:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(w == 3) != 0 {
		goto z
	}
A:
	cm = m.G1
	if cm == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	v = aR
	x = aW
	ak = aS
	al = aT
	am = aU
	an = aV
	goto g
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = P
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = z
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 24
	m.StepsLeft = b
	return 0
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	w = a3
	goto i
j:
	a5 = m.G0
	ao = 16
	Q = a5 - ao
	m.G0 = Q
	a6 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(a6+ao)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = x
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	c = base.B2i32(x != 10)
	e = ap
	d = aq & 2147418113
	y = Q
	z = aq
	goto k
l:
	if c != 0 {
		h = c
		p = e
		i = d
		goto q
	}
	if d == 858980353 {
		k = c
		l = e
		n = d
		goto a
	}
	if d == 1145307137 {
		k = c
		l = e
		n = d
		goto a
	}
	if z&2 == 0 {
		goto C
	}
	A = e
	f = d
D:
	if f == 858980353 {
		k = c
		l = A
		n = f
		goto a
	}
	if f == 1145307137 {
		k = c
		l = A
		n = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(A-4)))
	at = base.B2i32(B == 0)
	if B == 0 {
		k = at
		l = B
		n = f
		goto a
	}
	C = at
	D = B
	E = f
	goto m
C:
	ar = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ar-4)))
	R = a8 & -4
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if as&2 == 0 {
		ar = R
		goto E
	}
	A = R
	f = as & 2147418113
	goto D
n:
	g = 0
	m.StepsLeft = b - 1
	ba = Fn8776(m, v, D, g, g, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		L = C
		N = D
		O = E
		P = g
		goto c
	}
	S = ba
	goto o
r:
	if i == 858980353 {
		q = h
		r = p
		s = i
		goto b
	}
	if i == 1145307137 {
		q = h
		r = p
		s = i
		goto b
	}
	if z&2 == 0 {
		goto F
	}
	F = p
	j = i
G:
	if j == 858980353 {
		q = h
		r = F
		s = j
		goto b
	}
	if j == 1145307137 {
		q = h
		r = F
		s = j
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(F-4)))
	if U == 0 {
		q = h
		r = U
		s = j
		goto b
	}
	G = y + 12
	H = U
	V = j
	goto s
F:
	av = p
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(av-4)))
	T = be & -4
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if aw&2 == 0 {
		av = T
		goto H
	}
	F = T
	j = aw & 2147418113
	goto G
t:
	W = 1
	I = 0
	m.StepsLeft = b - 1
	bg = Fn8776(m, v, H, W, G, I, I, I, I)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == W {
		L = G
		N = H
		O = V
		P = W
		goto c
	}
	ax = bg
	goto u
v:
	m.G0 = y + 16
	m.StepsLeft = b
	return X
w:
	aA = 2
	aB = 0
	bk = m.G1
	if bk == aA {
		goto I
	}
	J = 16845497
	Z = aA
	aa = aB
J:
	bs = m.G1
	if bs == 2 {
		goto K
	}
	ab = aB
L:
	bz = m.G1
	aC = 0
	if base.B2i32(bz == aC)|base.B2i32(ab == aC) != 0 {
		goto M
	}
	ac = J
N:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(ab == 1) != 0 {
		goto O
	}
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
R:
	bO = m.G1
	if bO == 1 {
		L = k
		N = l
		O = n
		P = 2
		goto c
	}
	goto x
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	bq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	br = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	J = bp
	Z = bq
	aa = br
	goto J
d:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aF
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aa
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 12
	goto R
K:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ab = by
	goto L
M:
	m.StepsLeft = b - 1
	bA = Fn8854(m, J, Z, aa)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aE = J
		aF = 0
		goto d
	}
	ac = bA
	goto N
O:
	m.StepsLeft = b - 1
	Fn4122(m, ac)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bD = m.G1
	if bD == aD {
		aE = ac
		aF = aD
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aG = 2
	aH = 0
	bR = m.G1
	if bR == aG {
		goto S
	}
	K = 16845497
	af = aG
	ag = aH
T:
	bZ = m.G1
	if bZ == 2 {
		goto U
	}
	ah = aH
V:
	b6 = m.G1
	aI = 0
	if base.B2i32(b6 == aI)|base.B2i32(ah == aI) != 0 {
		goto W
	}
	ai = K
X:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(ah == 1) != 0 {
		goto Y
	}
Z:
	cb = m.G1
	if cb == 0 {
		goto aa
	}
ab:
	cl = m.G1
	if cl == 1 {
		L = q
		N = r
		O = s
		P = 3
		goto c
	}
	goto A
S:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(ae)))
	bX = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	K = bW
	af = bX
	ag = bY
	goto T
e:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aL
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aK
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ag
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	goto ab
U:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ah = b5
	goto V
W:
	m.StepsLeft = b - 1
	b7 = Fn8854(m, K, af, ag)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aK = K
		aL = 0
		goto e
	}
	ai = b7
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4122(m, ai)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	ca = m.G1
	if ca == aJ {
		aK = ai
		aL = aJ
		goto e
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, ar, as, at, au, av, f, aw, ax, ay, az, aA, aB, aC, e, i int32
	var A, B, C, k, R, aD, aE, aF, aG, aH, aI, aJ, l, aK, aL, D int32
	var p, d, aM, w, x, aN, S, aO, aP, T, y, g, aQ, aR, E, U int32
	var V, j, F, G, aS, aT, W, aU, X, H, c, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, Y, a4, Z, aa, a5, a6, a7, ab, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, I, J, K, bh, ac, bi, bj, bk, bl, bm, bn int32
	var bo, ad, bp, bq, br, bs, bt, bu, bv, ae, bw, bx, n, L, by, af int32
	var bz, bA, bB, bC, bD, bE, bF, bG, ag, bH, bI, bJ, bK, bL, bM, bN int32
	var ah, ai, aj, bO, ak, bP, bQ, bR, bS, bT, bU, bV, al, bW, bX, bY int32
	var bZ, b0, b1, b2, am, b3, b4, o, N, b5, an, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ao, ce, cf, cg, ch, ci, cj, ck, q, r, s, t, cl int32
	var cm, cn, co, cp, cq, h, cr, cs, ct int32
	var cu, z, ap, O, cv, u, P, aq, v int64
	_, _ = bz, b6
	Q = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	e = l0
	i = l1
	A = l2
	B = l3
	C = l4
	k = 247
	R = Q
	z = 0
e:
	aD = m.G1
	if aD == 2 {
		goto f
	}
	l = Q
g:
	aK = m.G1
	if aK == 0 {
		goto h
	}
	p = C
	d = R
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	w = p
	x = k
	O = z
k:
	aN = m.G1
	S = 0
	if base.B2i32(aN == S)|base.B2i32(l == S) != 0 {
		goto l
	}
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	y = w
	g = x
	u = O
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	G = y
q:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	X = e
s:
	H = G
	c = X
t:
	aV = m.G1
	if aV == 0 {
		goto u
	}
v:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	bg = m.G1
	if bg == 0 {
		goto y
	}
	I = c
	J = H
	K = g
	P = u
z:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(l == 3) != 0 {
		goto A
	}
B:
	bN = m.G1
	if bN == 0 {
		goto C
	}
	ah = I
	ai = J
	aj = K
	aq = P
D:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(l == 4) != 0 {
		goto E
	}
F:
	ck = m.G1
	if ck == 0 {
		goto G
	}
	m.StepsLeft = b
	return
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 36
	av = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cu = *(*int64)(unsafe.Add(a, uint32(f)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = aw
	i = aC
	A = ax
	B = ay
	C = aA
	k = az
	R = aB
	z = cu
	goto e
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = t
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = v
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 36
	m.StepsLeft = b
	return
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	l = aJ
	goto g
h:
	aL = m.G0
	D = aL - 48
	m.G0 = D
	*(*uint8)(unsafe.Add(a, uint32(D)+47)) = uint8(C)
	p = base.B2i32(331 <= uint32(k))
	d = D
	goto i
j:
	if p != 0 {
		I = e
		J = p
		K = k
		P = z
		goto z
	}
	if k != 247 {
		ah = e
		ai = p
		aj = k
		aq = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 47
	w = d + 16
	x = d + 8
	O = ap
	goto k
l:
	m.StepsLeft = b - 1
	Fn9229(m, x, e, 18095268, w, 2)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		q = e
		r = w
		s = x
		v = O
		t = 0
		goto a
	}
	goto m
n:
	cv = *(*int64)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	y = base.B2i32(T == 0)
	g = T
	u = cv
	goto o
p:
	if y != 0 {
		F = y
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	E = *(*int32)(unsafe.Add(a, uint32(g+8)))
	U = aR - E
	V = E + g
	j = (-12 - V) & 3
	if uint32(U) < uint32(j) {
		F = j
		goto b
	}
	if uint32(U-j) < 24 {
		F = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = j + E + 24
	H = j
	c = j + (V + 12)
	goto t
b:
	G = F
	goto q
r:
	m.StepsLeft = b - 1
	aT = Fn9182(m, e, 24, 4)
	a = m.M
	b = m.StepsLeft
	W = 1
	aU = m.G1
	if aU == W {
		q = e
		r = G
		s = g
		v = u
		t = W
		goto a
	}
	X = aT
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 247
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto v
w:
	aX = m.G1
	if aX == 2 {
		goto H
	}
	Y = 0
I:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
K:
	a7 = m.G1
	ab = 0
	if base.B2i32(a7 == ab)|base.B2i32(Y == ab) != 0 {
		goto L
	}
M:
	a9 = m.G1
	if a9 == 0 {
		goto N
	}
c:
	bf = m.G1
	if bf == 1 {
		q = c
		r = H
		s = g
		v = u
		t = 2
		goto a
	}
	goto x
O:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	goto c
H:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	Y = a3
	goto I
J:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if Z == -1 {
		goto K
	}
	aa = i + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a5 == 0 {
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = c
Q:
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	goto Q
L:
	m.StepsLeft = b - 1
	Fn9181(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto O
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = d + 48
	m.StepsLeft = b
	return
A:
	ac = 0
	bi = m.G1
	if bi == 2 {
		goto R
	}
	ad = ac
S:
	bp = m.G1
	if bp == 2 {
		goto T
	}
	ae = ac
U:
	bw = m.G1
	if bw == 0 {
		goto V
	}
	L = ad
W:
	by = m.G1
	af = 0
	if base.B2i32(by == af)|base.B2i32(ae == af) != 0 {
		goto X
	}
Y:
	bB = m.G1
	if bB == 0 {
		goto Z
	}
aa:
	bM = m.G1
	if bM == 1 {
		q = I
		r = J
		s = K
		v = P
		t = 3
		goto a
	}
	goto B
R:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ad = bo
	goto S
ab:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ag
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = L
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ag
	goto aa
T:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ae = bv
	goto U
V:
	bx = m.G0
	n = bx - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16839551
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16908959
	*(*int32)(unsafe.Add(a, uint32(n))) = 16949801
	L = n
	goto W
X:
	m.StepsLeft = b - 1
	bz = Fn9809(m, 18694048, 17011899, L)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ak = 0
	bP = m.G1
	if bP == 2 {
		goto ac
	}
	al = ak
ad:
	bW = m.G1
	if bW == 2 {
		goto ae
	}
	am = ak
af:
	b3 = m.G1
	if b3 == 0 {
		goto ag
	}
	N = al
ah:
	b5 = m.G1
	an = 0
	if base.B2i32(b5 == an)|base.B2i32(am == an) != 0 {
		goto ai
	}
aj:
	b8 = m.G1
	if b8 == 0 {
		goto ak
	}
al:
	cj = m.G1
	if cj == 1 {
		q = ah
		r = ai
		s = aj
		v = aq
		t = 4
		goto a
	}
	goto F
ac:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	al = bV
	goto ad
am:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + ao
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = N
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + ao
	goto al
ae:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	am = b2
	goto af
ag:
	b4 = m.G0
	o = b4 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16839551
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 16908959
	*(*int32)(unsafe.Add(a, uint32(o))) = 16873996
	N = o
	goto ah
ai:
	m.StepsLeft = b - 1
	b6 = Fn9809(m, 18694048, 17011899, N)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, au, av, aw, ax, ay, d, az, aA, aB, aC, aD, aE, aF, aG, e int32
	var h, C, D, o, p, R, S, aH, aI, aJ, aK, aL, aM, aN, k, aO int32
	var aP, T, w, i, aQ, E, aR, x, y, aS, U, V, aT, aU, W, g int32
	var z, aV, aW, F, X, Y, j, G, H, aX, aY, Z, aZ, aa, I, c int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, ab, a9, ac, ad, ba, bb, bc int32
	var ae, bd, be, bf, bg, bh, bi, bj, bk, bl, J, K, L, bm, af, bn int32
	var bo, bp, bq, br, bs, bt, ag, bu, bv, bw, bx, by, bz, bA, ah, bB int32
	var bC, l, N, bD, ai, bE, bF, bG, bH, bI, bJ, bK, bL, aj, bM, bN int32
	var bO, bP, bQ, bR, bS, ak, al, am, bT, an, bU, bV, bW, bX, bY, bZ int32
	var b0, ao, b1, b2, b3, b4, b5, b6, b7, ap, b8, b9, n, O, ca, aq int32
	var cb, cc, cd, ce, cf, cg, ch, ci, ar, cj, ck, cl, cm, cn, co, cp int32
	var q, r, s, t, cq, cr, cs, ct, cu, cv, f, cw, cx, cy int32
	var cz, A, as, P, cA, u, Q, at, v int64
	_, _ = bE, cb
	B = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	e = l0
	h = l1
	C = l2
	D = l3
	o = l4
	p = l5
	R = B
	S = B
	A = 0
e:
	aH = m.G1
	if aH == 2 {
		goto f
	}
	k = B
g:
	aO = m.G1
	if aO == 0 {
		goto h
	}
	w = R
	i = S
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	x = p
	y = w
	P = A
k:
	aS = m.G1
	U = 0
	if base.B2i32(aS == U)|base.B2i32(k == U) != 0 {
		goto l
	}
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	g = x
	z = y
	u = P
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	H = z
q:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	aa = e
s:
	I = H
	c = aa
t:
	a0 = m.G1
	if a0 == 0 {
		goto u
	}
v:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	bl = m.G1
	if bl == 0 {
		goto y
	}
	J = c
	K = g
	L = I
	Q = u
z:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	bS = m.G1
	if bS == 0 {
		goto C
	}
	ak = J
	al = K
	am = L
	at = Q
D:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	m.StepsLeft = b
	return
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 40
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cz = *(*int64)(unsafe.Add(a, uint32(d)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = az
	h = aG
	C = aA
	D = aB
	o = aC
	p = aD
	R = aE
	S = aF
	A = cz
	goto e
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = t
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = v
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 40
	m.StepsLeft = b
	return
f:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	k = aN
	goto g
h:
	aP = m.G0
	T = aP - 16
	m.G0 = T
	w = base.B2i32(331 <= uint32(o))
	i = T
	goto i
j:
	if w != 0 {
		J = e
		K = p
		L = w
		Q = A
		goto z
	}
	E = o * 12
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[58]))))
	if aR != 4 {
		ak = e
		al = p
		am = E
		at = A
		goto D
	}
	as = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = as
	x = E + 18092304
	y = i + 8
	P = as
	goto k
l:
	V = 1
	m.StepsLeft = b - 1
	Fn9229(m, i, e, x, y, V)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == V {
		q = e
		r = x
		s = y
		v = P
		t = 0
		goto a
	}
	goto m
n:
	cA = *(*int64)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	g = W
	z = base.B2i32(W == 0)
	u = cA
	goto o
p:
	if z != 0 {
		G = z
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+4)))
	F = *(*int32)(unsafe.Add(a, uint32(g+8)))
	X = aW - F
	Y = g + F
	j = (-12 - Y) & 3
	if uint32(X) < uint32(j) {
		G = j
		goto b
	}
	if uint32(X-j) < 24 {
		G = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = F + j + 24
	I = j
	c = j + (Y + 12)
	goto t
b:
	H = G
	goto q
r:
	m.StepsLeft = b - 1
	aY = Fn9182(m, e, 24, 4)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aZ = m.G1
	if aZ == Z {
		q = e
		r = g
		s = H
		v = u
		t = Z
		goto a
	}
	aa = aY
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto v
w:
	a2 = m.G1
	if a2 == 2 {
		goto H
	}
	ab = 0
I:
	a9 = m.G1
	if a9 == 0 {
		goto J
	}
K:
	bc = m.G1
	ae = 0
	if base.B2i32(bc == ae)|base.B2i32(ab == ae) != 0 {
		goto L
	}
M:
	be = m.G1
	if be == 0 {
		goto N
	}
c:
	bk = m.G1
	if bk == 1 {
		q = c
		r = g
		s = I
		v = u
		t = 2
		goto a
	}
	goto x
O:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	goto c
H:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ab = a8
	goto I
J:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if ac == -1 {
		goto K
	}
	ad = h + 4
	ba = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ba == 0 {
		goto P
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = c
Q:
	*(*int32)(unsafe.Add(a, uint32(h))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = c
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(ad))) = c
	goto Q
L:
	m.StepsLeft = b - 1
	Fn9181(m)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto O
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = i + 16
	m.StepsLeft = b
	return
A:
	af = 0
	bn = m.G1
	if bn == 2 {
		goto R
	}
	ag = af
S:
	bu = m.G1
	if bu == 2 {
		goto T
	}
	ah = af
U:
	bB = m.G1
	if bB == 0 {
		goto V
	}
	N = ag
W:
	bD = m.G1
	ai = 0
	if base.B2i32(bD == ai)|base.B2i32(ah == ai) != 0 {
		goto X
	}
Y:
	bG = m.G1
	if bG == 0 {
		goto Z
	}
aa:
	bR = m.G1
	if bR == 1 {
		q = J
		r = K
		s = L
		v = Q
		t = 3
		goto a
	}
	goto B
R:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ag = bt
	goto S
ab:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + aj
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = N
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + aj
	goto aa
T:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ah = bA
	goto U
V:
	bC = m.G0
	l = bC - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16839551
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 16908959
	*(*int32)(unsafe.Add(a, uint32(l))) = 16949801
	N = l
	goto W
X:
	m.StepsLeft = b - 1
	bE = Fn9809(m, 18694048, 17011899, N)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	an = 0
	bU = m.G1
	if bU == 2 {
		goto ac
	}
	ao = an
ad:
	b1 = m.G1
	if b1 == 2 {
		goto ae
	}
	ap = an
af:
	b8 = m.G1
	if b8 == 0 {
		goto ag
	}
	O = ao
ah:
	ca = m.G1
	aq = 0
	if base.B2i32(ca == aq)|base.B2i32(ap == aq) != 0 {
		goto ai
	}
aj:
	cd = m.G1
	if cd == 0 {
		goto ak
	}
al:
	co = m.G1
	if co == 1 {
		q = ak
		r = al
		s = am
		v = at
		t = 4
		goto a
	}
	goto F
ac:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ao = b0
	goto ad
am:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + ar
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = O
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + ar
	goto al
ae:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ap = b7
	goto af
ag:
	b9 = m.G0
	n = b9 - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16839551
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16908959
	*(*int32)(unsafe.Add(a, uint32(n))) = 16873996
	O = n
	goto ah
ai:
	m.StepsLeft = b - 1
	cb = Fn9809(m, 18694048, 17011899, O)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aE, aF, aG, aH, aI, c, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, g, p, v, O, P, Q, R, S, T, U, V, W, aV int32
	var aW, aX, aY, aZ, a0, a1, X, a2, Y, w, q, Z, aa, a3, a4, a5 int32
	var a6, ab, ac, ad, ae, af, ag, k, ah, ai, x, y, z, A, aj, ak int32
	var al, l, r, a7, am, i, an, B, C, ao, ap, D, E, F, s, t int32
	var a8, aq, a9, G, H, ba, bb, bc, ar, as, at, j, u, f, au, bd int32
	var be, h, bf, av, bg, bh, bi, bj, bk, bl, bm, aw, bn, ax, ay, bo int32
	var bp, az, bq, br, aA, bs, bt, aB, aC, bu, bv, bw, I, bx, aD, by int32
	var bz, bA, bB, bC, bD, bE, n, bF, o, bG, bH, J, K, L, bI, N int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, d, bR, bS, bT int32
	e = 0
	aE = m.G1
	if aE == 2 {
		goto e
	}
	g = l0
	p = l1
	v = l2
	O = e
	P = e
	Q = e
	R = e
	S = e
	T = e
	U = e
	V = e
	W = e
f:
	aV = m.G1
	if aV == 2 {
		goto g
	}
	X = e
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	af = O
	ag = P
	k = Q
	ah = R
	ai = S
	x = T
	y = U
	z = V
	A = W
j:
	aj = g
	ak = af
	al = ag
	l = ah
	r = ai
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	F = aj
	s = ak
	t = al
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	as = F
	at = s
	j = t
	u = l
o:
	f = as
	au = at
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = m.G1
	if bd == 0 {
		goto q
	}
	h = au
r:
	bf = m.G1
	av = 0
	if base.B2i32(bf == av)|base.B2i32(X == av) != 0 {
		goto s
	}
	o = h
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
v:
	bH = m.G1
	if bH == 0 {
		goto w
	}
	J = o
	K = j
	L = u
c:
	bI = m.G1
	if bI == 0 {
		goto x
	}
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 48
	aI = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aJ
	p = aU
	v = aK
	O = aL
	P = aM
	Q = aN
	R = aO
	S = aP
	T = aT
	U = aQ
	V = aR
	W = aS
	goto f
A:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = x
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 48
	m.StepsLeft = b
	return 0
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	X = a1
	goto h
i:
	Y = g + 380
	w = *(*int32)(unsafe.Add(a, uint32(Y)))
	q = w - 1
	if q != 0 {
		goto B
	}
	ac = w
	ad = 0
C:
	ae = 0
	af = ac
	ag = q
	k = ad
	ah = ae
	ai = ae
	x = g + 176
	y = Y
	z = g + 388
	A = g + 172
	goto j
B:
	Z = 2
	aa = w - Z
	a3 = *(*int32)(unsafe.Add(a, uint32(g+176)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g+388)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+q<<(uint(Z)%32))))
	a6 = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if a3 == a5+a6 {
		goto D
	}
	ab = q
E:
	ac = aa
	ad = ab
	goto C
D:
	ab = aa
	goto E
l:
	am = 4
	i = *(*int32)(unsafe.Add(a, uint32(v+r<<(uint(am)%32)+am)))
	an = i - 2
	if uint32(an) <= uint32(i) {
		goto F
	}
	B = 0
G:
	if uint32(l) < uint32(B) {
		goto H
	}
	C = l
I:
	ao = 2
	if uint32(ao) < uint32(k-i) {
		goto J
	}
	ap = k
K:
	if uint32(i) < uint32(k) {
		goto L
	}
	D = k
M:
	if uint32(i) < uint32(D) {
		goto N
	}
	E = i
O:
	F = E
	s = C
	t = base.B2i32(uint32(E) < uint32(C))
	goto m
F:
	B = an
	goto G
H:
	C = B
	goto I
J:
	ap = i + ao
	goto K
L:
	D = ap
	goto M
N:
	E = D
	goto O
n:
	if t != 0 {
		J = s
		K = t
		L = l
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aq+s<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	H = F + 1
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if H == ba {
		goto P
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aq+H<<2)))
	ar = G + bc
Q:
	as = a9 + G
	at = G
	j = ar
	u = H
	goto o
P:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	ar = bb
	goto Q
q:
	be = base.B2i32(uint32(j) <= uint32(f))
	if uint32(j) <= uint32(f) {
		J = be
		K = j
		L = u
		goto c
	}
	h = j - f
	goto r
s:
	bg = m.G1
	if bg == 2 {
		goto R
	}
	aw = 0
S:
	bn = m.G1
	ax = 0
	if base.B2i32(bn == ax)&base.B2i32(ax <= h) != 0 {
		goto T
	}
	bx = m.G1
	aD = 0
	if base.B2i32(bx == aD)|base.B2i32(aw == aD) != 0 {
		goto U
	}
V:
	bz = m.G1
	if bz == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bF = m.G1
	if bF == 1 {
		goto A
	}
	o = n
	goto t
X:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	n = 0
	goto a
R:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	aw = bm
	goto S
T:
	ay = 0
	if h == ay {
		I = ay
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[59]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[60]))))
	if az == 0 {
		goto Y
	}
	if h == 1 {
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[59]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(br+az<<4)+uint32(_consts[60]))))
	if aA == 0 {
		goto Z
	}
	if h == 2 {
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[59]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bt+aA<<4)+uint32(_consts[60]))))
	if aB == 0 {
		goto aa
	}
	if h == 3 {
		goto b
	}
	aC = 4
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[59]))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+aB<<(uint(aC)%32))+uint32(_consts[60]))))
	if bw == 0 {
		I = aC
		goto d
	}
b:
	I = 0
d:
	n = I
	goto a
Y:
	n = 1
	goto a
Z:
	n = 2
	goto a
aa:
	n = 3
	goto a
U:
	m.StepsLeft = b - 1
	Fn9753(m, 16951989, 16908904, 365, 16856397)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto X
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if o != 0 {
		f = f + o
		au = o
		goto p
	}
	goto v
w:
	m.StepsLeft = b
	return 0
x:
	N = r + 1
	bJ = base.B2i32(N != p)
	if N != p {
		aj = bJ
		ak = J
		al = K
		l = L
		r = N
		goto k
	}
	goto y
z:
	m.StepsLeft = b
	return 1
}
func Fn9510(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aU, aV, aW, aX, aY, c, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, j, ag, k, G, au, H, x, I, J, K, a9, ba, bb, bc, bd int32
	var be, bf, A, bg, bh, L, bi, ah, bj, bk, av, bl, ai, N, B, d int32
	var e, f, bm, C, bn, O, aw, ax, ay, l, az, g, aj, bo, n, bp int32
	var aA, bq, br, bs, bt, bu, bv, bw, aB, bx, aC, aD, by, bz, aE, bA int32
	var bB, aF, bC, bD, aG, aH, bE, bF, bG, ak, bH, aI, bI, bJ, bK, bL int32
	var bM, bN, bO, D, bP, y, bQ, al, P, aJ, am, an, ao, bR, aK, aL int32
	var Q, aM, bS, aN, E, bT, R, aO, aP, aQ, o, z, aR, p, bU, S int32
	var bV, bW, aS, bX, F, bY, T, aT, ap, aq, bZ, ar, as, at, U, b0 int32
	var b1, V, W, X, b2, b3, q, r, s, t, u, v, w, b4, b5, Y int32
	var Z, aa, ab, ac, ad, ae, af, b6, b7, b8, b9, ca, cb, h, cc, cd int32
	var ce int32
	i = 0
	aU = m.G1
	if aU == 2 {
		goto h
	}
	j = l0
	ag = l1
	k = l2
	G = i
	au = i
	H = i
	x = i
	I = i
	J = i
	K = i
i:
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	A = i
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	L = au
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	ai = G
	N = L
	B = H
	d = I
	e = J
	f = K
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	ax = ai
	ay = N
	l = B
q:
	az = ax
	g = ay
	aj = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = m.G1
	if bo != 0 {
		goto s
	}
	n = l - g
t:
	bp = m.G1
	aA = 0
	if base.B2i32(bp == aA)|base.B2i32(A == aA) != 0 {
		goto u
	}
	y = n
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	am = y
	an = g
	ao = aj
x:
	bR = m.G1
	if bR == 0 {
		q = am
		r = an
		s = l
		t = ao
		u = d
		v = e
		w = f
		goto a
	}
	aK = am
	aL = an
	Q = l
	aM = ao
y:
	bS = m.G1
	if bS == 0 {
		goto z
	}
	aP = aK
	aQ = aL
	o = Q
	z = aM
A:
	aR = aP
	p = aQ
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU != 0 {
		goto C
	}
	S = o - p
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(A == 1) != 0 {
		goto E
	}
	F = S
F:
	bY = m.G1
	if bY == 0 {
		goto G
	}
	ap = F
	aq = p
H:
	bZ = m.G1
	if bZ == 0 {
		q = ap
		r = aq
		s = o
		t = z
		u = d
		v = e
		w = f
		goto a
	}
	ar = ap
	as = aq
	at = o
	U = z
e:
	b0 = m.G1
	if b0 == 0 {
		goto I
	}
	V = ar
	W = as
	X = at
J:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(A == 2) != 0 {
		goto K
	}
L:
	q = V
	r = W
	s = X
	t = U
	u = d
	v = e
	w = f
a:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(A == 3) != 0 {
		goto M
	}
f:
	m.StepsLeft = b
	return
h:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 40
	aY = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = aZ
	ag = a8
	k = a0
	G = a2
	au = a1
	H = a3
	x = a4
	I = a7
	J = a5
	K = a6
	goto i
c:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = af
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ac
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 40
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
	A = bf
	goto k
l:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	L = base.B2i32(bh != 144)
	goto m
n:
	if L != 0 {
		q = G
		r = L
		s = H
		t = x
		u = I
		v = J
		w = K
		goto a
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if ah&24 != 0 {
		q = G
		r = ah
		s = H
		t = x
		u = I
		v = J
		w = K
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k+24)))
	bk = *(*int32)(unsafe.Add(a, uint32(j+172)))
	av = k + 28
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	ai = av
	N = base.B2i32(ah&4 == 0)
	B = k + 40
	d = bl
	e = bj
	f = bk
	goto o
p:
	if N != 0 {
		aK = ai
		aL = N
		Q = B
		aM = x
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	bn = *(*int32)(unsafe.Add(a, uint32(B+4)))
	O = bn + C
	aw = base.B2i32(uint32(O) <= uint32(C))
	if uint32(O) <= uint32(C) {
		q = aw
		r = C
		s = O
		t = x
		u = d
		v = e
		w = f
		goto a
	}
	ax = aw
	ay = C
	l = O
	goto q
s:
	n = az
	goto t
u:
	bq = m.G1
	if bq == 2 {
		goto N
	}
	aB = 0
O:
	bx = m.G1
	aC = 0
	if base.B2i32(bx == aC)&base.B2i32(aC <= n) != 0 {
		goto P
	}
	bH = m.G1
	aI = 0
	if base.B2i32(bH == aI)|base.B2i32(aB == aI) != 0 {
		goto Q
	}
R:
	bJ = m.G1
	if bJ == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bP = m.G1
	if bP == 1 {
		Y = n
		Z = g
		aa = l
		ab = aj
		ac = d
		ad = e
		ae = f
		af = 0
		goto c
	}
	y = D
	goto v
T:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	D = 0
	goto b
N:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aB = bw
	goto O
P:
	aD = 0
	if n == aD {
		ak = aD
		goto g
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[59]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[60]))))
	if aE == 0 {
		goto U
	}
	if n == 1 {
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[59]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bB+aE<<4)+uint32(_consts[60]))))
	if aF == 0 {
		goto V
	}
	if n == 2 {
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[59]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bD+aF<<4)+uint32(_consts[60]))))
	if aG == 0 {
		goto W
	}
	if n == 3 {
		goto d
	}
	aH = 4
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[59]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+aG<<(uint(aH)%32))+uint32(_consts[60]))))
	if bG == 0 {
		ak = aH
		goto g
	}
d:
	ak = 0
g:
	D = ak
	goto b
U:
	D = 1
	goto b
V:
	D = 2
	goto b
W:
	D = 3
	goto b
Q:
	m.StepsLeft = b - 1
	Fn9753(m, 16951989, 16908904, 365, 16856397)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto T
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	al = base.B2i32(y == 0)
	if y == 0 {
		ar = y
		as = g
		at = l
		U = al
		goto e
	}
	P = y + g
	aJ = base.B2i32(uint32(P) < uint32(l))
	if uint32(P) < uint32(l) {
		az = aJ
		g = P
		aj = al
		goto r
	}
	am = aJ
	an = P
	ao = al
	goto x
z:
	aN = *(*int32)(unsafe.Add(a, uint32(j+336)))
	E = *(*int32)(unsafe.Add(a, uint32(Q)))
	bT = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = bT + E
	aO = base.B2i32(uint32(R) <= uint32(E))
	if uint32(R) <= uint32(E) {
		q = aO
		r = E
		s = R
		t = aN
		u = d
		v = e
		w = f
		goto a
	}
	aP = aO
	aQ = E
	o = R
	z = aN
	goto A
C:
	S = aR
	goto D
E:
	m.StepsLeft = b - 1
	bW = Fn9237(m, z, p, S)
	a = m.M
	b = m.StepsLeft
	aS = 1
	bX = m.G1
	if bX == aS {
		Y = S
		Z = p
		aa = o
		ab = z
		ac = d
		ad = e
		ae = f
		af = aS
		goto c
	}
	F = bW
	goto F
G:
	if F == 0 {
		ar = F
		as = p
		at = o
		U = z
		goto e
	}
	T = F + p
	aT = base.B2i32(uint32(T) < uint32(o))
	if uint32(T) < uint32(o) {
		aR = aT
		p = T
		goto B
	}
	ap = aT
	aq = T
	goto H
I:
	b1 = *(*int32)(unsafe.Add(a, uint32(j+172)))
	V = e + f - b1
	W = j + 4
	X = j + 276
	goto J
K:
	m.StepsLeft = b - 1
	Fn9227(m, W, X, V, d, 169)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		Y = V
		Z = W
		aa = X
		ab = U
		ac = d
		ad = e
		ae = f
		af = 2
		goto c
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn9489(m, j, ag, k)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		Y = q
		Z = r
		aa = s
		ab = t
		ac = u
		ad = v
		ae = w
		af = 3
		goto c
	}
	goto f
	goto f
}
func Fn9533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	a := m.M
	var h, bb, bc, bd, be, bf, c, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, n, o, p, q, ai, aj, ak, al, am, an, ao, ap int32
	var aq, bt, bu, bv, bw, bx, by, bz, E, bA, bB, s, ar, bC, as, at int32
	var au, av, F, aw, ax, ay, bD, r, b, G, H, t, I, u, v, J int32
	var K, bE, w, bF, az, L, bG, bH, bI, bJ, bK, x, bL, bM, bN, bO int32
	var y, z, N, aA, bP, bQ, bR, bS, bT, bU, bV, aB, bW, aC, j, aD int32
	var bX, bY, O, aE, aF, A, bZ, aG, aH, b0, b1, aI, P, b2, b3, b4 int32
	var b5, b6, b7, b8, B, b9, ca, cb, cc, cd, aJ, aK, ce, aL, aM, aN int32
	var aO, Q, R, S, T, cf, aP, cg, aQ, U, V, W, X, ch, l, ci int32
	var cj, ck, cl, cm, f, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var C, Y, Z, aa, ab, ac, ad, ae, af, aR, ag, cy, cz, cA, cB, cC int32
	var cD, cE, aS, cF, aT, k, aU, cG, cH, ah, aV, aW, D, cI, aX, cJ int32
	var cK, aY, e, cL, cM, cN, cO, cP, cQ, cR, cS, g, cT, cU, cV, aZ int32
	var a0, cW, a1, cX, a2, a3, a4, a5, a6, a7, a8, a9, cY, cZ, c0, c1 int32
	var c2, c3, d, c4, c5, c6 int32
	var ba, c7, c8, c9, da, db, dc, dd, de, df int64
	h = 0
	bb = m.G1
	if bb == 2 {
		goto f
	}
	n = l0
	o = l1
	p = l2
	q = l3
	ai = h
	aj = h
	ak = h
	al = h
	am = h
	an = h
	ao = h
	ap = h
	aq = h
g:
	bt = m.G1
	if bt == 2 {
		goto h
	}
	E = h
i:
	bA = m.G1
	if bA == 0 {
		goto j
	}
	r = n
	b = ai
	G = aj
	H = ak
	t = al
	I = am
	u = an
	v = ao
	J = ap
	K = aq
k:
	bE = m.G1
	if bE == 0 {
		goto l
	}
	w = H
m:
	bF = m.G1
	az = 0
	if base.B2i32(bF == az)|base.B2i32(E == az) != 0 {
		goto n
	}
o:
	cd = m.G1
	if cd == 0 {
		goto p
	}
	aL = w
	aM = t
	aN = u
	aO = v
q:
	Q = aL
	R = aM
	S = aN
	T = aO
r:
	cf = m.G1
	if cf == 0 {
		goto s
	}
	U = o
	V = p
	W = q
	X = Q
t:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(E == 1) != 0 {
		goto u
	}
	a1 = r
v:
	cX = m.G1
	if cX == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 52
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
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
	n = bg
	o = bh
	p = bi
	q = bj
	ai = bk
	aj = bs
	ak = bl
	al = bm
	am = bn
	an = bo
	ao = bp
	ap = bq
	aq = br
	goto g
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a9
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = G
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 52
	m.StepsLeft = i
	return 0
h:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	E = bz
	goto i
j:
	bB = m.G0
	s = bB - 80
	m.G0 = s
	ar = n + 28
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bC + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	at = q + 8
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = o + 4
	F = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = au - F
	aw = n + 172
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = F - ax
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = ay
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	r = bD
	b = s
	G = aw
	H = F
	t = au
	I = as
	u = ax
	v = ay
	J = at
	K = av
	goto k
l:
	if p != 0 {
		w = b - -64
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	Q = H
	R = t
	S = u
	T = v
	goto r
n:
	L = 0
	bG = m.G1
	if bG == 2 {
		goto x
	}
	y = w
	z = r
	N = p
	aA = L
y:
	bP = m.G1
	if bP == 2 {
		goto z
	}
	aB = L
A:
	bW = m.G1
	if bW == 0 {
		goto B
	}
	j = aA
	aD = L
C:
	bX = m.G1
	if bX == 0 {
		goto D
	}
E:
	bZ = m.G1
	aG = 0
	if base.B2i32(bZ == aG)|base.B2i32(aB == aG) != 0 {
		goto F
	}
	aI = j
G:
	P = aI
H:
	b2 = m.G1
	if b2 == 0 {
		goto I
	}
b:
	cc = m.G1
	if cc == 1 {
		a2 = o
		a3 = p
		a4 = q
		a5 = w
		a6 = t
		a7 = u
		a8 = v
		a9 = 0
		goto a
	}
	goto o
x:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 16
	bK = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = bL
	z = bO
	N = bM
	aA = bN
	goto y
J:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(B))) = y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	goto b
z:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aB = bV
	goto A
B:
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	j = aC
	aD = base.B2i32(aC == 0)
	goto C
D:
	if aD != 0 {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j+4)))
	O = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aE = bY - O
	aF = j + O
	A = (-12 - aF) & 3
	if uint32(aE) < uint32(A) {
		goto c
	}
	if !(uint32(aE-A) < 4) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = A + O + 4
		P = A + (aF + 12)
		goto H
	}
c:
	goto E
F:
	aH = 4
	m.StepsLeft = i - 1
	b0 = Fn9182(m, z, aH, aH)
	a = m.M
	i = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto J
	}
	aI = b0
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*int32)(unsafe.Add(a, uint32(P))) = N
	goto b
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	ce = *(*int32)(unsafe.Add(a, uint32(J)))
	aL = aJ
	aM = ce
	aN = aK
	aO = aJ - aK
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	aP = 8
	cg = *(*int32)(unsafe.Add(a, uint32(o+aP)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg - Q
	aQ = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R - aQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aQ - S
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = da
	U = b + 32
	V = b + 24
	W = b + 16
	X = b + aP
	goto t
u:
	l = 0
	ci = m.G1
	if ci == 2 {
		goto K
	}
	C = r
	Y = I
	Z = U
	aa = l
	ab = V
	ac = l
	ad = W
	ae = X
	af = b
	aR = l
	ag = l
L:
	cy = m.G1
	if cy == 2 {
		goto M
	}
	aS = l
N:
	cF = m.G1
	if cF == 0 {
		goto O
	}
	k = aR
	aU = l
P:
	cG = m.G1
	if cG == 0 {
		goto Q
	}
R:
	cI = m.G1
	aX = 0
	if base.B2i32(cI == aX)|base.B2i32(aS == aX) != 0 {
		goto S
	}
	aY = k
T:
	e = aY
U:
	cL = m.G1
	if cL == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a0 = 1
	cW = m.G1
	if cW == a0 {
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = R
		a7 = S
		a8 = T
		a9 = a0
		goto a
	}
	a1 = aZ
	goto v
K:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 44
	cm = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	co = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cw = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = cn
	Y = cx
	Z = cp
	aa = cq
	ab = cr
	ac = cs
	ad = ct
	ae = cu
	af = cv
	aR = cw
	ag = co
	goto L
W:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = k
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 44
	aZ = 0
	goto d
M:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aS = cE
	goto N
O:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	k = aT
	aU = base.B2i32(aT == 0)
	goto P
Q:
	if aU != 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aV = cH - ah
	aW = k + ah
	D = (-12 - aW) & 3
	if uint32(aV) < uint32(D) {
		goto e
	}
	if !(uint32(aV-D) < 56) {
		*(*int32)(unsafe.Add(a, uint32(k+8))) = D + ah + 56
		e = D + (aW + 12)
		goto U
	}
e:
	goto R
S:
	m.StepsLeft = i - 1
	cJ = Fn9182(m, C, 56, 4)
	a = m.M
	i = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto W
	}
	aY = cJ
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Y
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(ag)
	cM = 7
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cM)
	db = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = de
	df = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = df
	aZ = e
	goto d
w:
	m.G0 = b + 80
	m.StepsLeft = i
	return a1
}
func Fn9617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, Q, R, S, T, U, i, V, W, X, Y, j, k, B, C, Z int32
	var aa, ab, ac, ad, ae, af, l, ag, ah, r, c, s, ai, D, aj, ak int32
	var d, al, E, am, F, an, ao, ap, G, t, aq, g, e, ar, H, as int32
	var at, I, u, au, n, J, av, aw, K, ax, ay, f, v, o, h, az int32
	var aA, aB, p, aC, L, aD, aE, N, aF, aG, w, aH, aI, aJ, aK, O int32
	var P, aL, x, y, z, aM, aN, aO, aP, aQ, aR, q, aS, aT, aU int32
	var aV, aW, aX, aY int64
	A = 0
	Q = m.G1
	if Q == 2 {
		goto f
	}
	j = l0
	k = l1
	B = l2
	C = A
g:
	Z = m.G1
	if Z == 2 {
		goto h
	}
	l = A
i:
	ag = m.G1
	if ag == 0 {
		goto j
	}
	c = B
	s = C
k:
	ai = m.G1
	D = 0
	if base.B2i32(ai == D)|base.B2i32(l == D) != 0 {
		goto l
	}
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	o = j
	h = k
o:
	az = m.G1
	if az == 0 {
		goto p
	}
	p = o
q:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	aE = m.G1
	if aE == 0 {
		goto t
	}
	N = p
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	w = N
w:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	aJ = m.G1
	if aJ == 0 {
		goto z
	}
A:
	aK = m.G1
	if aK != 0 {
		goto B
	}
	O = 0
C:
	P = O
D:
	aL = m.G1
	if aL == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = V
	k = W
	B = X
	C = Y
	goto g
b:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = z
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = s
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	m.StepsLeft = b
	return 0
h:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	l = af
	goto i
j:
	ah = m.G0
	r = ah - 32
	m.G0 = r
	c = r
	s = r + 4
	goto k
l:
	m.StepsLeft = b - 1
	Fn9632(m, j, k, s)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		x = j
		y = k
		z = 0
		goto b
	}
	goto m
n:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ao = Fn9241(m, F, an+F)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		v = -1
		goto c
	}
	if E == 0 {
		goto d
	}
	ap = m.G0
	G = 16
	t = ap - G
	m.G0 = t
	m.StepsLeft = b - 1
	aq = Fn9308(m, E, am, t+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + G
	if aq != 0 {
		goto d
	}
	v = -2
c:
	o = v + 2
	h = 6
	goto o
d:
	g = 0
	e = al + d - d
	if uint32(e-13) < 4294967285 {
		f = g
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	H = 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(e)>>(uint(H)%32))))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e+d-H))))
	I = ar | as<<8 | at<<16 | e<<24
	u = int32(uint32(I*1979160285)>>26) * 20
	au = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[61])))
	if au != I {
		f = g
		goto a
	}
	if uint32(e) < 4 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62])))
	if 8 <= uint32(e) {
		goto F
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if av != aw {
		f = g
		goto a
	}
	K = e - 4
	ax = *(*int32)(unsafe.Add(a, uint32(d+K)))
	ay = *(*int32)(unsafe.Add(a, uint32(K+n)))
	if ax != ay {
		f = g
		goto a
	}
e:
	f = base.B2i32(u+18103840 != 0)
a:
	v = f
	goto c
F:
	aV = *(*int64)(unsafe.Add(a, uint32(d)))
	aW = *(*int64)(unsafe.Add(a, uint32(n)))
	if aV != aW {
		f = g
		goto a
	}
	J = e - 8
	aX = *(*int64)(unsafe.Add(a, uint32(d+J)))
	aY = *(*int64)(unsafe.Add(a, uint32(J+n)))
	if aX == aY {
		goto e
	}
	f = g
	goto a
p:
	switch o {
	case 0:
	case 1:
		N = o
		goto u
	default:
		goto A
	case 3:
		P = h
		goto D
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	aB = *(*int32)(unsafe.Add(a, _consts[12]))
	p = aB
	goto q
r:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16996856, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	aD = m.G1
	if aD == L {
		x = p
		y = h
		z = L
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	w = aG
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, w, 16861993, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		x = w
		y = h
		z = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	O = h
	goto C
E:
	m.G0 = c + 32
	m.StepsLeft = b
	return P
}
func Fn9692(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var p, G, H, I, J, K, j, L, N, O, h, b, q, P, Q, R int32
	var S, T, U, V, r, W, X, s, c, Y, t, Z, aa, ab, ac, ad int32
	var u, ae, af, i, k, ag, ah, ai, aj, ak, al, am, an, v, ao, ap int32
	var w, aq, ar, as, at, au, av, aw, x, ax, ay, az, y, aA, l, aB int32
	var g, aC, z, aD, n, aE, aF, aG, aH, aI, aJ, o, aK, aL, aM int32
	var d, aN, aO, aP, aQ, A, f, B, C, D, E, F, aR, aS, aT int64
	p = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	h = l0
	b = l1
	q = p
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	r = p
f:
	W = m.G1
	if W == 0 {
		goto g
	}
	c = q
h:
	Y = m.G1
	t = 0
	if base.B2i32(Y == t)|base.B2i32(r == t) != 0 {
		goto i
	}
	l = h
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	h = L
	b = N
	q = O
	goto d
l:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
	m.StepsLeft = e
	return 0
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	r = V
	goto f
g:
	X = m.G0
	s = X + -64
	m.G0 = s
	c = s
	goto h
i:
	Z = m.G1
	if Z == 2 {
		goto m
	}
	i = h
	k = c
n:
	ag = m.G1
	ah = m.G1
	if ah == 2 {
		goto o
	}
	v = 0
p:
	if base.B2i32(ag == 0)|base.B2i32(v == 0) != 0 {
		goto q
	}
	w = i
r:
	aq = m.G1
	if aq == 0 {
		y = w & 65535
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aA = m.G1
	if aA == 1 {
		goto l
	}
	l = y
	goto j
m:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 8
	ad = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	af = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = ae
	k = af
	goto n
s:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 8
	y = 0
	goto a
o:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	v = an
	goto p
q:
	m.StepsLeft = e - 1
	ao = m.Wasi_snapshot_preview1.Fd_filestat_get(m, i, k)
	a = m.M
	e = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto s
	}
	w = ao
	goto r
k:
	if l != 0 {
		goto t
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	aN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	A = *(*int64)(unsafe.Add(a, uint32(c)+56))
	f = 1000000000
	B = base.I64_div_u_s(A, f)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(c)+48))
	D = base.I64_div_u_s(C, f)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+40))
	F = base.I64_div_u_s(E, f)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	aR = E - F*f
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aR)
	aS = C - D*f
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(aS)
	aT = A - B*f
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = d
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	z = (aC - 2) & 255
	if 5 < uint32(z) {
		n = g
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aD
	n = g
b:
	m.G0 = c - -64
	m.StepsLeft = e
	return n
t:
	*(*int32)(unsafe.Add(a, _consts[38])) = l
	n = -1
	goto b
}
func Fn9778(m *base.Module, l0 float64) float64 {
	var h int64
	var e, n, i, b int32
	var o, f, g, p, a, j, q, c, r, s, t, d, u, v, k, w float64
	var x, y, l float64
	h = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if 1078159482 <= uint32(e) {
		goto d
	}
	if uint32(e) < 1071001155 {
		goto e
	}
	if 1072734897 < uint32(e) {
		goto a
	}
	if 0 <= h {
		goto f
	}
	f = float64(-1.9082149292705877e-10)
	i = -1
	g = base.F64_add(l0, float64(0.6931471803691238))
b:
	p = base.F64_sub(g, f)
	a = p
	j = base.F64_sub(base.F64_sub(g, p), f)
	b = i
g:
	q = base.F64_mul(a, float64(0.5))
	c = base.F64_mul(a, q)
	r = base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	s = base.F64_sub(float64(3), base.F64_mul(r, q))
	t = base.F64_mul(c, base.F64_div(base.F64_sub(r, s), base.F64_sub(float64(6), base.F64_mul(a, s))))
	if b == 0 {
		goto h
	}
	d = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(t, j)), j), c)
	switch b + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	v = base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023) << 52)
	if 57 <= uint32(b) {
		goto k
	}
	x = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-b) << 52)
	if uint32(b) <= 19 {
		goto l
	}
	y = base.F64_add(base.F64_sub(a, base.F64_add(d, x)), float64(1))
m:
	l = base.F64_mul(y, v)
c:
	return l
e:
	if uint32(e) < 1016070144 {
		l = l0
		goto c
	}
	a = l0
	j = float64(0)
	b = 0
	goto g
a:
	n = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), l0)))
	o = base.F64_convert_i32_s(n)
	f = base.F64_mul(o, float64(1.9082149292705877e-10))
	i = n
	g = base.F64_add(l0, base.F64_mul(o, float64(-0.6931471803691238)))
	goto b
d:
	if base.F64_ne(l0, l0) != 0 {
		l = l0
		goto c
	}
	if h < 0 {
		goto n
	}
	if base.F64_gt(l0, float64(709.782712893384)) == 0 {
		goto a
	}
	return base.F64_mul(l0, float64(8.98846567431158e+307))
n:
	return float64(-1)
f:
	f = float64(1.9082149292705877e-10)
	i = 1
	g = base.F64_add(l0, float64(-0.6931471803691238))
	goto b
h:
	return base.F64_sub(a, base.F64_sub(base.F64_mul(a, t), c))
j:
	if base.F64_lt(a, float64(-0.25)) != 0 {
		goto o
	}
	u = base.F64_sub(a, d)
	return base.F64_add(base.F64_add(u, u), float64(1))
i:
	return base.F64_add(base.F64_mul(base.F64_sub(a, d), float64(0.5)), float64(-0.5))
o:
	return base.F64_mul(base.F64_sub(d, base.F64_add(a, float64(0.5))), float64(-2))
k:
	k = base.F64_add(base.F64_sub(a, d), float64(1))
	if b == 1024 {
		goto p
	}
	w = base.F64_mul(k, v)
q:
	return base.F64_add(w, float64(-1))
p:
	w = base.F64_mul(base.F64_add(k, k), float64(8.98846567431158e+307))
	goto q
l:
	y = base.F64_add(base.F64_sub(float64(1), x), base.F64_sub(a, d))
	goto m
}
func Fn9817(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, G, H, I, J, d, K, L, N, O, P, Q, R, g int32
	var S, n, o, T, U, V, W, X, h, Y, Z, aa, c, i, p, ab int32
	var ac, ad, ae, af, ag, ah, q, ai, aj, e, ak, r, s, al, am, t int32
	var an, u, ao, ap, aq, ar, as, at, j, au, av, aw, v, ax, k, ay int32
	var w, az, f, aA, aB, x, l, aC, aD, y, aE, z, aF, A, B, aG int32
	var aH, aI, aJ, aK, C, aL, aM, aN, aO, aP int32
	D = m.G1
	if D == 2 {
		goto d
	}
	d = l0
e:
	K = m.G1
	if K == 2 {
		goto f
	}
	g = 0
g:
	S = m.G1
	n = 0
	if base.B2i32(S == n)|base.B2i32(g == n) != 0 {
		goto h
	}
	k = d
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	l = k
k:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
	z = l
m:
	aF = m.G1
	if aF == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	d = J
	goto e
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = B
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	C = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + C
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = A
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + C
	m.StepsLeft = b
	return 0
f:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	g = R
	goto g
h:
	o = 0
	T = m.G1
	if T == 2 {
		goto o
	}
	c = d
	i = 18694288
	p = o
p:
	ab = m.G1
	if ab == 2 {
		goto q
	}
	q = o
r:
	ai = m.G1
	if ai == 0 {
		goto s
	}
	e = p
t:
	ak = m.G1
	r = 0
	if base.B2i32(ak == r)|base.B2i32(q == r) != 0 {
		goto u
	}
	t = c
v:
	an = m.G1
	if an == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ax = m.G1
	if ax == 1 {
		A = d
		B = 0
		goto a
	}
	k = v
	goto i
o:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = Y
	i = Z
	p = aa
	goto p
x:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
	v = 0
	goto b
q:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	q = ah
	goto r
s:
	m.StepsLeft = b - 1
	aj = Fn9840(m, c)
	a = m.M
	b = m.StepsLeft
	e = aj
	goto t
u:
	s = 1
	m.StepsLeft = b - 1
	al = Fn9814(m, c, s, e, i)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == s {
		goto x
	}
	t = al
	goto v
w:
	if t != e {
		goto y
	}
	u = 0
z:
	v = u
	goto b
y:
	u = -1
	goto z
j:
	if k < 0 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, _consts[64]))
	az = base.B2i32(w == 10)
	if w == 10 {
		x = az
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[65]))
	aA = *(*int32)(unsafe.Add(a, _consts[66]))
	if f == aA {
		x = f
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = f + 1
	aB = 10
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aB)
	m.StepsLeft = b
	return 0
A:
	m.StepsLeft = b
	return -1
c:
	l = x
	goto k
l:
	m.StepsLeft = b - 1
	aD = Fn9810(m, 18694288, 10)
	a = m.M
	b = m.StepsLeft
	y = 1
	aE = m.G1
	if aE == y {
		A = l
		B = y
		goto a
	}
	z = aD
	goto m
n:
	m.StepsLeft = b
	return z >> 31
}
