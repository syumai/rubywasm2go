package p124

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p114"
	"unsafe"
)

func Fn137(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7533(m, d)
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
	if F == 17196624 {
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
	Fn3988(m, q, 17196624)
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
	be = Fn6026(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn7501(m, O, h, al)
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
	Fn4436(m, d, i)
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
	Fn4072(m, d)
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
	Fn3989(m, d, 16868283)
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
	Fn3965(m, H, 5)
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
func Fn139(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7533(m, d)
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
	if F == 17196624 {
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
	Fn3988(m, q, 17196624)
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
	be = Fn6026(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn7501(m, O, h, al)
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
	Fn4436(m, d, i)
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
	Fn4072(m, d)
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
	Fn3989(m, d, 16868283)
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
	Fn3965(m, H, 5)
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
func Fn141(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7533(m, d)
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
	if F == 17196624 {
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
	Fn3988(m, q, 17196624)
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
	be = Fn6026(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn7501(m, O, h, al)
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
	Fn4436(m, d, i)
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
	Fn4072(m, d)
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
	Fn3989(m, d, 16868283)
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
	Fn3965(m, H, 5)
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
	Fn7533(m, d)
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
	if F == 17196624 {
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
	Fn3988(m, q, 17196624)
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
	be = Fn6026(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn7501(m, O, h, al)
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
	Fn4436(m, d, i)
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
	Fn4072(m, d)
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
	Fn3989(m, d, 16868283)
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
	Fn3965(m, H, 5)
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
	Fn7533(m, d)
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
	if F == 17196624 {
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
	Fn3988(m, q, 17196624)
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
	be = Fn6026(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn7501(m, O, h, al)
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
	Fn4436(m, d, i)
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
	Fn4072(m, d)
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
	Fn3989(m, d, 16868283)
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
	Fn3965(m, H, 5)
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
func Fn166(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7533(m, c)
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
	if G == 17196624 {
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
	Fn3988(m, F, 17196624)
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
	if P == 18067936 {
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
	Fn4436(m, c, H)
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
	Fn3962(m, K, 16906832, 0)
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
	Fn4072(m, k)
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
	Fn3989(m, T, 16868283)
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
func Fn504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn514(m, F, u, az, aA)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	b7 = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = b7
	ae = b6
	goto V
W:
	m.StepsLeft = b - 1
	b9 = Fn7496(m, ad, L, ac, ae)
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
	ah = 16941757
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 4132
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
	cQ = Fn7412(m, aj, ah, Q)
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
	Fn520(m, g, B, A, a8, a8)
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
	do = Fn7497(m, Z, Y)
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
	Fn8570(m, au, 0, bo)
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
func Fn655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aA = 16903348
T:
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = aA
	w = i - -64
	d = i
	S = az
	goto p
S:
	aA = 16865805
	goto T
q:
	aC = 0
	bK = m.G1
	if bK == 2 {
		goto U
	}
	T = f
	U = 16992303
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
	b3 = Fn9645(m, T, U, q)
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
	Y = 16818722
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
	cC = Fn9645(m, X, Y, r)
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
	ad = 16835042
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
	dc = Fn9645(m, ac, ad, s)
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
	a1 = 17012021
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
	ah = 16784363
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
	dL = Fn9645(m, ag, ah, t)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(d3) <= uint32(K) {
		ao = u
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[5]))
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
	au = 16960586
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
	ex = Fn9645(m, at, au, O)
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
	eL = Fn9797(m, 17011258, 2, bo, f)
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
func Fn874(m *base.Module, l0 int32, l1 int32) int32 {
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
	aX = Fn896(m, i, w)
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
	a2 = Fn895(m, p, l, i)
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
func Fn1235(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = -4294967295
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
func Fn1289(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ah, ai, aj, ak, al, A, am, an, ao, ap, c, l, n, R, aq int32
	var ar, as, at, au, av, aw, f, ax, g, ay, az, S, T, I, h, e int32
	var aA, B, J, K, aB, U, aC, aD, V, aE, W, aF, i, C, j, o int32
	var aG, aH, D, aI, X, aJ, d, p, E, q, aK, aL, F, aM, Y, aN int32
	var aO, Z, aP, aa, ab, L, aQ, k, r, s, t, aR, aS, aT, ac, N int32
	var O, P, aU, aV, G, aW, aX, aY, ad, ae, af, ag, aZ, a0, Q, a1 int32
	var a2, a3, u, v, w, x, y, a4, a5, a6, a7, a8, a9, H, ba, bb int32
	var bc int32
	z = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	c = l0
	l = z
	n = z
	R = z
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	f = z
g:
	ax = m.G1
	if ax != 0 {
		goto h
	}
	g = base.B2i32(c == 0)
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	I = l
	h = n
	e = g
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	K = I
m:
	aB = m.G1
	U = 0
	if base.B2i32(aB == U)|base.B2i32(f == U) != 0 {
		goto n
	}
o:
	aD = m.G1
	if aD == 0 {
		goto p
	}
	V = K
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	p = c
	E = V
	q = h
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	F = p
u:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
	Z = F
y:
	aP = m.G1
	if aP != 0 {
		goto z
	}
	aa = 0
A:
	ab = Z
	L = aa
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	k = ab
	r = L
	s = q
	t = e
c:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	aT = m.G1
	if aT == 0 {
		goto F
	}
	ac = k
	N = r
	O = s
	P = t
G:
	aU = m.G1
	if aU == 0 {
		goto H
	}
	G = ac
I:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	aY = m.G1
	if aY == 0 {
		goto L
	}
	ad = G
	ae = N
	af = O
	ag = P
M:
	aZ = m.G1
	if aZ == 0 {
		goto N
	}
	Q = ad
O:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	a3 = m.G1
	if a3 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	an = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c = am
	l = an
	n = ap
	R = ao
	goto e
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = y
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(H))) = u
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = w
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	m.StepsLeft = b
	return 0
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	f = aw
	goto g
h:
	g = R
	goto i
j:
	if g != 0 {
		k = c
		r = l
		s = n
		t = g
		goto c
	}
	if c&3 != 0 {
		k = c
		r = l
		s = n
		t = g
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az&31 != 12 {
		k = c
		r = l
		s = n
		t = g
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = S & -2
	I = T
	h = S
	e = T
	goto k
l:
	B = I
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17922584 {
		V = B
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if J != 0 {
		B = J
		goto S
	}
	K = J
	goto m
n:
	m.StepsLeft = b - 1
	Fn3988(m, e, 17922584)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		u = c
		v = K
		w = h
		x = e
		y = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	W = c + 20
	if h&1 == 0 {
		goto T
	}
	i = W
U:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if C&1 == 0 {
		ac = i
		N = C
		O = h
		P = e
		goto G
	}
	if C&64 != 0 {
		ad = i
		ae = C
		af = h
		ag = e
		goto M
	}
	j = -2
	o = i + 20
	if o == 0 {
		d = j
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if aG == 0 {
		d = j
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if aH == 0 {
		d = j
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if D == 0 {
		d = j
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI != o {
		d = j
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if 31 < uint32(X-16180) {
		d = j
		goto a
	}
	if X != 16193 {
		d = 0
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+64))
	d = base.B2i32(aJ == 0)
a:
	p = i
	E = 6
	q = d
	goto s
T:
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	i = aF
	goto U
t:
	switch q {
	case 0:
		Z = p
		goto y
	case 1:
		ab = p
		L = E
		goto B
	default:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+44))
	F = aL
	goto u
v:
	m.StepsLeft = b - 1
	Fn1343(m, q, F)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aN = m.G1
	if aN == Y {
		u = F
		v = E
		w = q
		x = e
		y = Y
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aa = E
	goto A
C:
	m.StepsLeft = b
	return L
D:
	m.StepsLeft = b - 1
	Fn3989(m, k, 16847934)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		u = k
		v = r
		w = s
		x = t
		y = 2
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aV = *(*int32)(unsafe.Add(a, _consts[7]))
	G = aV
	goto I
J:
	m.StepsLeft = b - 1
	Fn3962(m, G, 16780901, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		u = G
		v = N
		w = O
		x = P
		y = 3
		goto b
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	a0 = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = a0
	goto O
P:
	m.StepsLeft = b - 1
	Fn3962(m, Q, 16802482, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		u = Q
		v = ae
		w = af
		x = ag
		y = 4
		goto b
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1341(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ae, aR, aS, aT, aU, aV, B, aW, aX, aY, af, C, g, aZ, a0, a1 int32
	var a2, a3, a4, a5, e, a6, a7, p, b, q, a8, ag, D, a9, ba, bb int32
	var bc, bd, ah, be, bf, r, ai, bg, bh, bi, bj, bk, bl, bm, aj, bn int32
	var ak, f, al, bo, bp, bq, am, br, bs, E, bt, an, bu, bv, bw, bx int32
	var by, bz, bA, ao, bB, bC, bD, ap, bE, F, bF, bG, G, bH, bI, bJ int32
	var bK, bL, aq, bM, bN, ar, H, bO, bP, bQ, bR, bS, bT, bU, as, bV int32
	var bW, I, bX, at, bY, bZ, s, b0, au, b1, b2, J, K, b3, b4, b5 int32
	var b6, b7, b8, av, b9, ca, cb, aw, ax, cc, L, cd, ay, N, ce, O int32
	var cf, cg, ch, ci, cj, az, ck, cl, aA, aB, cm, cn, co, cp, cq, cr int32
	var cs, aC, ct, cu, t, cv, P, aD, cw, cx, Q, R, u, cy, aE, cz int32
	var cA, S, cB, aF, cC, cD, aG, v, cE, cF, cG, cH, cI, cJ, cK, aH int32
	var cL, cM, cN, T, cO, U, cP, w, cQ, cR, cS, o, cT, x, cU, cV int32
	var y, cW, cX, cY, d, cZ, c0, c1, aI, V, c2, W, c3, c4, c5, c6 int32
	var c7, h, c8, c9, da, db, dc, dd, X, Y, Z, z, aJ, aK, de, df int32
	var dg, dh, di, dj, dk, aL, dl, dm, aa, aM, ab, ac, dn, aN, do, dp int32
	var aO, dq, dr, ds, dt, du, dv, dw, i, dx, dy, dz, aP, dA, aQ, dB int32
	var j, k, l, n, dC, dD, dE, dF, dG, dH, ad, dI, dJ, dK int32
	var A int64
	ae = 0
	aR = m.G1
	if aR == 2 {
		goto h
	}
	af = l0
	C = l1
	g = ae
i:
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	e = ae
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	b = af
	q = C
m:
	a8 = m.G1
	ag = 0
	if base.B2i32(a8 == ag)|base.B2i32(e == ag) != 0 {
		goto n
	}
	F = q
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
q:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	L = F
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	N = L
u:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
	U = N
w:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	w = U
y:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	o = w
A:
	cT = m.G1
	if cT != 0 {
		goto B
	}
	x = base.B2i32(o == 0)
C:
	cU = m.G1
	if cU == 0 {
		goto D
	}
	y = b
E:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	cY = m.G1
	if cY == 0 {
		goto H
	}
	d = y
I:
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	V = o
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	aQ = V
M:
	dB = m.G1
	if dB == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	af = aW
	C = aY
	g = aX
	goto i
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = n
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = j
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = l
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	m.StepsLeft = c
	return 0
j:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	e = a5
	goto k
l:
	a7 = m.G0
	p = a7 - 160
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = C
	b = p
	q = p + 156
	goto m
n:
	D = 0
	a9 = m.G1
	if a9 == 2 {
		goto O
	}
	r = q
	ai = D
P:
	bg = m.G1
	if bg == 2 {
		goto Q
	}
	aj = D
R:
	bn = m.G1
	if bn == 0 {
		goto S
	}
	f = ai
	al = D
T:
	bo = m.G1
	if bo == 0 {
		goto U
	}
V:
	bq = m.G1
	am = 0
	if base.B2i32(bq == am)|base.B2i32(aj == am) != 0 {
		goto W
	}
	E = f
X:
	bt = m.G1
	if bt == 0 {
		goto Y
	}
Z:
	an = E
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = m.G1
	if bE == 1 {
		j = b
		k = q
		l = g
		n = 0
		goto a
	}
	F = ap
	goto o
O:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(ah)))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	r = be
	ai = bf
	goto P
ac:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = r
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = f
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	ap = 0
	goto d
Q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	aj = bm
	goto R
S:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	f = ak
	al = base.B2i32(ak == 0)
	goto T
U:
	if al != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if bp&31 == 5 {
		an = f
		goto aa
	}
e:
	goto V
W:
	m.StepsLeft = c - 1
	br = Fn6063(m, f, 5, 16860276, 3377)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto ac
	}
	E = br
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	goto Z
ab:
	ap = an
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 2
	goto q
r:
	G = 0
	bH = m.G1
	if bH == 2 {
		goto ad
	}
	ar = G
	H = G
ae:
	bO = m.G1
	if bO == 2 {
		goto af
	}
	as = G
ag:
	bV = m.G1
	if bV == 0 {
		goto ah
	}
	I = ar
ai:
	bX = m.G1
	at = 0
	if base.B2i32(bX == at)|base.B2i32(as == at) != 0 {
		goto aj
	}
	s = H
ak:
	b0 = m.G1
	if b0 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = 1
	cc = m.G1
	if cc == ax {
		j = b
		k = F
		l = g
		n = ax
		goto a
	}
	L = aw
	goto s
ad:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(aq)))
	bN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = bM
	H = bN
	goto ae
am:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = H
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	aw = 0
	goto f
af:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	as = bU
	goto ag
ah:
	bW = *(*int32)(unsafe.Add(a, _consts[9]))
	I = bW
	goto ai
aj:
	m.StepsLeft = c - 1
	bY = Fn4442(m, I, 24, 18077952)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto am
	}
	s = bY
	goto ak
al:
	au = s + 20
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if b1&1 == 0 {
		goto an
	}
	J = au
ao:
	K = J + 16
	*(*int32)(unsafe.Add(a, uint32(J+20))) = K
	*(*int32)(unsafe.Add(a, uint32(K))) = K
	aw = s
	goto f
an:
	b2 = *(*int32)(unsafe.Add(a, uint32(au)))
	J = b2
	goto ao
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 910
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 911
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 17922660
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 16
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 924
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	N = ay
	goto u
v:
	O = 0
	cf = m.G1
	if cf == 2 {
		goto ap
	}
	aA = O
	aB = O
aq:
	cm = m.G1
	if cm == 2 {
		goto ar
	}
	aC = O
as:
	ct = m.G1
	if ct == 0 {
		goto at
	}
	t = aB
au:
	cv = m.G1
	if cv == 0 {
		goto av
	}
	R = aA
	u = t
aw:
	cy = m.G1
	aE = 0
	if base.B2i32(cy == aE)|base.B2i32(aC == aE) != 0 {
		goto ax
	}
	S = R
ay:
	cB = m.G1
	if cB == 0 {
		goto az
	}
	aG = u
aA:
	v = aG
b:
	cE = m.G1
	if cE == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cO = m.G1
	if cO == 1 {
		j = b
		k = N
		l = g
		n = 2
		goto a
	}
	U = T
	goto w
ap:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	cl = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = cl
	aB = ck
	goto aq
aC:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = u
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = R
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	T = 0
	goto c
ar:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aC = cs
	goto as
at:
	cu = *(*int32)(unsafe.Add(a, _consts[10]))
	t = cu
	goto au
av:
	if t != 0 {
		v = t
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	if !(0 <= P) {
		R = P
		u = 0
		goto aw
	}
	aD = P & 16777215
	cw = *(*int32)(unsafe.Add(a, _consts[12]))
	if aD < cw {
		goto aD
	}
	Q = 0
aE:
	*(*int32)(unsafe.Add(a, _consts[10])) = Q
	T = Q
	goto c
aD:
	cx = *(*int32)(unsafe.Add(a, uint32(aD<<4)+uint32(_consts[13])))
	Q = cx
	goto aE
ax:
	m.StepsLeft = c - 1
	cz = Fn3583(m)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aC
	}
	S = cz
	goto ay
az:
	if S < 0 {
		v = u
		goto b
	}
	aF = S & 16777215
	cC = *(*int32)(unsafe.Add(a, _consts[12]))
	if cC <= aF {
		v = 0
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[13])))
	aG = cD
	goto aA
aB:
	T = v
	goto c
x:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	w = b + 20
	goto y
z:
	m.StepsLeft = c - 1
	cR = Fn1236(m, w, -15)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = b
		k = w
		l = g
		n = 3
		goto a
	}
	o = cR
	goto A
B:
	x = g
	goto C
D:
	if x != 0 {
		d = b
		goto I
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = cV
	goto E
F:
	m.StepsLeft = c - 1
	Fn1343(m, o, y)
	a = m.M
	c = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		j = y
		k = o
		l = x
		n = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 10
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = c1 | 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	V = aI
	goto K
L:
	W = 0
	c3 = m.G1
	if c3 == 2 {
		goto aF
	}
	X = 925
	Y = d
	Z = 923
	z = d
	aJ = W
	aK = W
aG:
	de = m.G1
	if de == 2 {
		goto aH
	}
	aL = W
aI:
	dl = m.G1
	if dl == 0 {
		goto aJ
	}
	ab = aJ
	ac = aK
aK:
	dn = m.G1
	aN = 0
	if base.B2i32(dn == aN)|base.B2i32(aL == aN) != 0 {
		goto aL
	}
	aO = z
aM:
	dq = m.G1
	if dq == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dA = m.G1
	if dA == 1 {
		j = d
		k = V
		l = x
		n = 5
		goto a
	}
	aQ = aP
	goto M
aF:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 24
	c7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	db = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	X = c8
	Y = c9
	Z = da
	z = db
	aJ = dd
	aK = dc
	goto aG
aO:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ab
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 24
	aP = 0
	goto g
aH:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aL = dk
	goto aI
aJ:
	dm = m.G0
	aa = dm - 16
	m.G0 = aa
	aM = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aM
	ab = aM
	ac = aa
	goto aK
aL:
	m.StepsLeft = c - 1
	do = Fn4118(m, ab, X, Y, Z, z)
	a = m.M
	c = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aO
	}
	aO = do
	goto aM
aN:
	m.G0 = ac + 16
	aP = aO
	goto g
N:
	m.G0 = d + 160
	m.StepsLeft = c
	return aQ
}
func Fn1422(m *base.Module, l0 int32) int32 {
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
	cB = Fn4548(m, an)
	a = m.M
	b = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, _consts[3]))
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
	bc = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bc
	G = bc
	goto U
V:
	m.StepsLeft = b - 1
	cF = Fn4431(m, G, F, 5, t)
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
	bg = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bg
	H = bg
	goto aa
ab:
	m.StepsLeft = b - 1
	cK = Fn4431(m, H, F, 8197, 24)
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
	cO = Fn4586(m, j, bi)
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
	ds = Fn7592(m, f, K, O)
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
	dz = Fn7591(m, f, R, S)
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
	Fn7577(m, T, f)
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
	d7 = *(*int32)(unsafe.Add(a, _consts[2]))
	d8 = *(*int32)(unsafe.Add(a, _consts[3]))
	aI = d8
	aJ = d7
	goto aL
aM:
	m.StepsLeft = b - 1
	ea = Fn7496(m, aI, V, aH, aJ)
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
	eI = *(*int32)(unsafe.Add(a, _consts[2]))
	eJ = *(*int32)(unsafe.Add(a, _consts[3]))
	aO = eJ
	aP = eI
	goto aW
aX:
	m.StepsLeft = b - 1
	eL = Fn7496(m, aO, aa, aN, aP)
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
func Fn1636(m *base.Module, l0 int32, l1 int32) int32 {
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
	if Y == 17923320 {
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
	Fn3988(m, f, 17923320)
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
	bO = Fn5870(m, c)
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
	ce = Fn1670(m, aa, aQ)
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
	aX = *(*int32)(unsafe.Add(a, _consts[15]))
	cP = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	ai = aX
	L = base.B2i32(cP == 1)
	goto ay
az:
	if L != 0 {
		y = af
		goto aE
	}
	cR = *(*int32)(unsafe.Add(a, _consts[16]))
	N = cR
	goto aA
aB:
	aZ = 0
	m.StepsLeft = b - 1
	Fn3962(m, N, 16845251, aZ)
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
	cW = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	cX = Fn9825(m, y)
	a = m.M
	b = m.StepsLeft
	aj = cW
	ak = cX
	goto aG
aH:
	m.StepsLeft = b - 1
	cZ = Fn7496(m, aj, y, ak, ai)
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
	Fn3989(m, s, 16792991)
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
	S = 16838931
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
	dw = Fn7516(m, S)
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
	dz = Fn8404(m, T)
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
	Fn3962(m, U, 16873179, 0)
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
	V = 16838931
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
	d6 = Fn7516(m, V)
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
	d9 = Fn8404(m, W)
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
	Fn3962(m, at, 16792045, 0)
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
func Fn2037(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1829(m, b, E)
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
	at = Fn1719(m, b, 32, 0)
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
	Fn2030(m, p, b)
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
	aD = Fn1796(m, b, e)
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
func Fn2249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = Fn2375(m, g, f, p, q)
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
	Fn2112(m, r, c)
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
	Fn1656(m, d, c)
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
	aG = *(*int32)(unsafe.Add(a, _consts[17]))
	t = base.B2i32(aG == 0)
	goto y
z:
	if t != 0 {
		N = t
		O = d
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, _consts[19]))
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
	aN = 18705640
	aO = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = aO - z
	aP = 18705676
	aQ = *(*int32)(unsafe.Add(a, _consts[21]))
	K = aQ - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = K
	L = K
	goto E
G:
	aS = *(*int32)(unsafe.Add(a, _consts[18]))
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
func Fn2380(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aS, aT, aU, aV, aW, c, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, j, u, ai, aj, Q, R, S, T, ak, al, U, V, a9 int32
	var ba, bb, bc, bd, be, bf, p, bg, bh, W, bi, X, v, w, x, k int32
	var bj, am, an, bk, bl, f, bm, Y, bn, bo, ao, ap, aq, ar, as, g int32
	var at, l, n, q, au, bp, av, aw, bq, r, h, o, br, ax, bs, bt int32
	var ay, bu, Z, bv, az, bw, bx, y, by, aa, bz, bA, bB, bC, bD, z int32
	var bE, bF, bG, bH, A, i, s, aA, bI, bJ, bK, bL, bM, bN, bO, ab int32
	var bP, bQ, aB, t, aC, aD, bR, aE, bS, bT, B, bU, aF, aG, bV, ac int32
	var aH, bW, bX, bY, bZ, b0, ad, ae, b1, b2, aI, b3, aJ, C, b4, aK int32
	var aL, aM, b5, b6, b7, b8, b9, ca, D, cb, cc, cd, aN, ce, E, cf int32
	var cg, af, ch, ag, F, ci, cj, ck, aO, cl, aP, aQ, cm, cn, aR, ah int32
	var co, cp, G, H, I, J, K, L, N, O, P, cq, cr, cs, ct, cu int32
	var cv, d, cw, cx, cy int32
	e = 0
	aS = m.G1
	if aS == 2 {
		goto f
	}
	j = l0
	u = l1
	ai = e
	aj = e
	Q = e
	R = e
	S = e
	T = e
	ak = e
	al = e
	U = e
	V = e
g:
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	p = e
i:
	bg = m.G1
	if bg == 0 {
		goto j
	}
	v = ai
	w = aj
	x = ak
	k = al
k:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)|base.B2i32(p == am) != 0 {
		goto l
	}
	f = R
m:
	bm = m.G1
	if bm != 0 {
		goto n
	}
	Y = base.B2i32(f == 0)
o:
	bn = m.G1
	if bn == 0 {
		goto p
	}
	ao = Y
	ap = w
	aq = S
	ar = T
q:
	as = ao
	g = ap
	at = Q
	l = aq
	n = ar
	q = U
	au = V
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = m.G1
	if bp == 0 {
		goto s
	}
	r = as
	h = at
	o = au
t:
	br = m.G1
	if r != 0 {
		goto u
	}
	ax = 1
v:
	if ax != 0 {
		goto w
	}
	az = r
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	y = az
z:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(p == 2) != 0 {
		goto A
	}
	E = y
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	ag = E
	F = q
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(p == 3) != 0 {
		goto E
	}
	aO = h
F:
	cl = m.G1
	if cl == 0 {
		goto G
	}
H:
	aP = ag
	aQ = F
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
b:
	cp = m.G1
	if cp == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 48
	aW = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = aX
	u = a8
	ai = aY
	aj = aZ
	Q = a0
	R = a1
	S = a2
	T = a3
	ak = a4
	al = a5
	U = a6
	V = a7
	goto g
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = P
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = O
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 48
	m.StepsLeft = b
	return 0
h:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	p = bf
	goto i
j:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if W != 0 {
		goto L
	}
	X = 0
M:
	v = X + 1
	w = W
	x = bh
	k = X
	goto k
L:
	bi = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bi
	goto M
l:
	an = 1
	m.StepsLeft = b - 1
	bk = Fn2381(m, x, v, an)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == an {
		G = v
		H = w
		I = Q
		J = R
		K = S
		L = T
		N = U
		O = V
		P = 0
		goto a
	}
	f = bk
	goto m
n:
	Y = v
	goto o
p:
	if Y != 0 {
		goto b
	}
	bo = base.B2i32(k <= 0)
	if k <= 0 {
		goto b
	}
	ao = bo
	ap = w + 16
	aq = f + 20
	ar = 0
	goto q
s:
	av = g - 8
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+5)))
	r = base.B2i32(bq&2 == 0)
	h = aw
	o = av
	goto t
u:
	ax = br
	goto v
w:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(p == 1) != 0 {
		goto N
	}
	Z = r
O:
	bv = m.G1
	if bv == 0 {
		aP = Z
		aQ = q
		goto I
	}
	az = Z
	goto x
N:
	m.StepsLeft = b - 1
	bt = Fn1875(m, j, h)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bu = m.G1
	if bu == ay {
		G = r
		H = g
		I = h
		J = f
		K = l
		L = n
		N = q
		O = o
		P = ay
		goto a
	}
	Z = bt
	goto O
y:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	y = bx - 1
	goto z
A:
	aa = 0
	bz = m.G1
	if bz == 2 {
		goto P
	}
	A = j
	i = u
	s = y
	aA = aa
Q:
	bI = m.G1
	if bI == 2 {
		goto R
	}
	ab = aa
S:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto T
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+44))
	t = aB
	aC = base.B2i32(aB == 0)
U:
	if aC != 0 {
		goto V
	}
	aD = 1
W:
	if aD != 0 {
		goto X
	}
	aG = t
Y:
	bV = m.G1
	if bV == 0 {
		goto Z
	}
	ad = i
	ae = aG
aa:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(ab == 1) != 0 {
		goto ab
	}
	aJ = ae
ac:
	C = aJ
c:
	b4 = m.G1
	if b4 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ce = m.G1
	if ce == 1 {
		G = y
		H = g
		I = h
		J = f
		K = l
		L = n
		N = q
		O = o
		P = 2
		goto a
	}
	E = aN
	goto B
P:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = bE
	i = bF
	s = bG
	aA = bH
	goto Q
e:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aM
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(D))) = A
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aL
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
	aN = 0
	goto d
R:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ab = bO
	goto S
T:
	t = aA
	aC = aa
	goto U
V:
	aD = bP
	goto W
X:
	bR = m.G1
	aE = 0
	if base.B2i32(bR == aE)|base.B2i32(ab == aE) != 0 {
		goto ae
	}
	B = t
af:
	bU = m.G1
	if B != 0 {
		goto ag
	}
	aF = 1
ah:
	if aF == 0 {
		C = B
		goto c
	}
	aG = B
	goto Y
ae:
	m.StepsLeft = b - 1
	bS = Fn2382(m, A, t, s)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		aK = i
		aL = t
		aM = 0
		goto e
	}
	B = bS
	goto af
ag:
	aF = bU
	goto ah
Z:
	ac = 0
	aH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bW <= s {
		C = ac
		goto c
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if bX&2 != 0 {
		goto ai
	}
aj:
	b0 = *(*int32)(unsafe.Add(a, uint32(aH+s<<4+8)))
	ad = b0
	ae = ac
	goto aa
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ != 0 {
		C = ac
		goto c
	}
	goto aj
ab:
	m.StepsLeft = b - 1
	b2 = Fn1875(m, A, ad)
	a = m.M
	b = m.StepsLeft
	aI = 1
	b3 = m.G1
	if b3 == aI {
		aK = ad
		aL = ae
		aM = aI
		goto e
	}
	aJ = b2
	goto ac
ad:
	aN = C
	goto d
C:
	if E == 0 {
		goto ak
	}
	af = E
al:
	ch = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = af
	F = ch
	goto D
ak:
	cg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	af = cg
	goto al
E:
	m.StepsLeft = b - 1
	cj = Fn2497(m, j, h, F)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		G = ag
		H = g
		I = h
		J = f
		K = l
		L = n
		N = F
		O = o
		P = 3
		goto a
	}
	aO = cj
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	cn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(n+cn))) = uint8(aR)
	ah = n + 1
	co = base.B2i32(ah != k)
	if ah != k {
		as = co
		g = g + 16
		at = aR
		l = l + 4
		n = ah
		q = aQ
		au = o
		goto r
	}
	goto b
K:
	m.StepsLeft = b
	return f
}
func Fn2411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aR = Fn1677(m, s, 52)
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
	Fn1718(m, c, 16968314, n)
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
	a9 = Fn2304(m, K, o, ap, ap)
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
func Fn2457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1152
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1153
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	aJ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(aJ)
	t = d + 4
	goto o
p:
	m.StepsLeft = b - 1
	aL = Fn1837(m, t, f)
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
	aT = Fn2415(m, c, k, e)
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
	aZ = Fn2460(m, c, E, -1)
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
func Fn2458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, ai, aj, ak, al, am, e, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, g, c, d, y, z, A, B, C, D, Q, ax, ay, az, aA, aB int32
	var aC, aD, j, aE, R, n, E, aF, aG, F, aH, G, S, k, H, aI int32
	var T, aJ, aK, l, aL, U, V, aM, aN, I, aO, J, W, o, K, aP int32
	var aQ, X, aR, p, aS, Y, h, i, aT, aU, aV, Z, L, q, aW, r int32
	var s, aa, ab, ac, ad, ae, aX, N, O, af, aY, aZ, a0, a1, ag, ah int32
	var a2, a3, t, u, v, w, x, a4, a5, a6, a7, a8, a9, f, ba, bb int32
	var bc int32
	_ = aZ
	P = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	g = l0
	c = l1
	d = l2
	y = l3
	z = l4
	A = l5
	B = l6
	C = l7
	D = l8
	Q = P
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	j = P
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	n = D
	E = Q
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	k = n
	H = E
m:
	aI = m.G1
	T = 0
	if base.B2i32(aI == T)|base.B2i32(j == T) != 0 {
		goto n
	}
	l = H
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	U = k
	V = l
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	o = U
	K = V
s:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	p = K
u:
	aS = m.G1
	if p != 0 {
		goto v
	}
	Y = 1
w:
	if Y == 0 {
		L = o
		q = p
		goto d
	}
	h = o
	i = p
a:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	Z = i
y:
	L = h
	q = Z
d:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	N = c
	O = d
	af = L
A:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	a1 = m.G1
	if a1 == 0 {
		goto D
	}
c:
	m.StepsLeft = b
	return
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 40
	am = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+20))
	as = *(*int32)(unsafe.Add(a, uint32(e)+24))
	at = *(*int32)(unsafe.Add(a, uint32(e)+28))
	au = *(*int32)(unsafe.Add(a, uint32(e)+32))
	av = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = an
	c = aw
	d = ao
	y = ap
	z = aq
	A = ar
	B = as
	C = at
	D = au
	Q = av
	goto g
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = x
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 40
	m.StepsLeft = b
	return
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	j = aD
	goto i
j:
	R = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if R != 0 {
		goto c
	}
	n = base.B2i32(D == 0)
	E = R
	goto k
l:
	if n != 0 {
		U = n
		V = E
		goto q
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	F = aG & 2
	if F != 0 {
		h = d
		i = F
		goto a
	}
	if c != 0 {
		goto E
	}
	S = F
F:
	k = c
	H = S
	goto m
E:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	G = aH & 2
	if G != 0 {
		h = c
		i = G
		goto a
	}
	S = G
	goto F
n:
	m.StepsLeft = b - 1
	aJ = Fn1875(m, g, d)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		t = c
		u = d
		v = k
		w = H
		x = 0
		goto b
	}
	l = aJ
	goto o
p:
	if l == 0 {
		h = k
		i = l
		goto a
	}
	L = k
	q = l
	goto d
r:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	I = aN & 2
	if I != 0 {
		h = c
		i = I
		goto a
	}
	if d != 0 {
		goto G
	}
	W = I
H:
	o = d
	K = W
	goto s
G:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	J = aO & 2
	if J != 0 {
		h = d
		i = J
		goto a
	}
	W = J
	goto H
t:
	m.StepsLeft = b - 1
	aQ = Fn1875(m, g, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	aR = m.G1
	if aR == X {
		t = c
		u = d
		v = o
		w = K
		x = X
		goto b
	}
	p = aQ
	goto u
v:
	Y = aS
	goto w
x:
	m.StepsLeft = b - 1
	aU = Fn1875(m, g, h)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		t = c
		u = d
		v = h
		w = i
		x = 2
		goto b
	}
	Z = aU
	goto y
z:
	m.StepsLeft = b - 1
	r = Fn2385(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn2385(m, c)
	a = m.M
	b = m.StepsLeft
	if r < 65 {
		goto e
	}
	if s < 65 {
		goto e
	}
	aa = 67
	if 66 < uint32(s) {
		goto I
	}
	ab = 65
J:
	if 66 < uint32(r) {
		goto K
	}
	ac = ab
L:
	ae = ac
M:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = aX
	O = ae
	af = r
	goto A
e:
	if s < 65 {
		goto N
	}
	ad = s
O:
	ae = ad | 64
	goto M
I:
	ab = aa
	goto J
K:
	ac = aa
	goto L
N:
	ad = r
	goto O
B:
	m.StepsLeft = b - 1
	aZ = Fn2282(m, N, y, A, B, z, q, -2)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		t = N
		u = O
		v = af
		w = q
		x = 3
		goto b
	}
	goto C
D:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+108))
	if ah <= 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)+104))
	a3 = (O | C) & 255
	*(*uint16)(unsafe.Add(a, uint32(a2+ah*20-18))) = uint16(a3)
	goto c
}
func Fn2496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aH = Fn1682(m, 16812018, n)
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
	aM = Fn1682(m, 16777465, z)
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
	Fn1718(m, g, 16896693, c)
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
	Fn1718(m, g, 16839936, 0)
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
func Fn2597(m *base.Module, l0 int32, l1 int32) int32 {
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
	bb = Fn2465(m, ab, p, n, -1)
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
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[22]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[22]))))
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
	br = Fn2465(m, 0, H, u, -1)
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
func Fn2678(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aq, ar, as, at, au, p, av, aw, ax, ay, az, f, u, q, P int32
	var Q, aA, aB, aC, aD, aE, aF, aG, g, aH, aI, B, aJ, aK, c, C int32
	var aL, R, aM, aN, d, aO, h, aP, aQ, v, aR, D, aS, aT, S, aU int32
	var w, aV, aW, aX, aY, aZ, a0, T, U, E, a1, a2, a3, F, a4, a5 int32
	var x, a6, a7, y, a8, a9, ba, G, bb, bc, bd, be, bf, V, W, X int32
	var H, bg, bh, z, bi, bj, bk, I, Y, bl, Z, bm, bn, bo, bp, bq int32
	var aa, br, bs, i, J, bt, bu, bv, bw, bx, by, bz, K, bA, bB, ab int32
	var bC, r, ac, ad, bD, ae, bE, bF, bG, bH, bI, L, bJ, af, bK, e int32
	var N, bL, bM, bN, bO, ag, bP, ah, O, bQ, ai, bR, bS, aj, ak, s int32
	var bT, al, am, an, ao, bU, bV, bW, bX, bY, bZ, ap, b0, b1, b2, b3 int32
	var b4, j, k, l, n, o, b5, b6, b7, b8, b9, ca, t, cb, cc, cd int32
	_, _ = bc, be
	A = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	f = l0
	u = l1
	q = l2
	P = A
	Q = A
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	g = A
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	c = P
	C = Q
k:
	aL = m.G1
	R = 0
	if base.B2i32(aL == R)|base.B2i32(g == R) != 0 {
		goto l
	}
	d = q
m:
	aO = m.G1
	if aO != 0 {
		goto n
	}
	h = base.B2i32(d == 0)
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	v = f
q:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	S = v
s:
	aU = m.G1
	if aU != 0 {
		goto t
	}
	w = base.B2i32(c == 0)
u:
	aV = m.G1
	if aV == 0 {
		goto v
	}
	E = w
w:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	a3 = m.G1
	if a3 == 0 {
		goto c
	}
	F = E
d:
	a4 = m.G1
	if a4 == 0 {
		goto z
	}
	x = F
A:
	a6 = m.G1
	if a6 == 0 {
		goto B
	}
	y = x
C:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	G = c
E:
	bb = m.G1
	if bb == 0 {
		goto F
	}
	W = y
G:
	X = W
	H = G
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	z = X
J:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
L:
	bk = m.G1
	if bk == 0 {
		goto c
	}
	I = z
	Y = H
M:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
c:
	b4 = m.G1
	if b4 == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+16))
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = av
	u = az
	q = aw
	P = ax
	Q = ay
	goto g
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = o
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = C
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	m.StepsLeft = b
	return
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	g = aG
	goto i
j:
	aI = m.G0
	B = aI - 16
	m.G0 = B
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = q
	c = aK
	C = B
	goto k
l:
	m.StepsLeft = b - 1
	aM = Fn1733(m, c, u, q)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		j = f
		k = u
		l = q
		n = c
		o = 0
		goto a
	}
	d = aM
	goto m
n:
	h = u
	goto o
p:
	if h != 0 {
		I = f
		Y = c
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	v = aQ
	goto q
r:
	D = 1
	m.StepsLeft = b - 1
	aS = Fn1722(m, v, d, -1, D, -1)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == D {
		j = v
		k = h
		l = d
		n = c
		o = D
		goto a
	}
	S = aS
	goto s
t:
	w = S
	goto u
v:
	if w != 0 {
		F = w
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(aW) <= uint32(d) {
		goto Q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(aX) <= uint32(d) {
		goto R
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(aZ)) {
		a0 = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = a0
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		goto c
	}
Q:
	T = *(*int32)(unsafe.Add(a, uint32(c)+552))
	U = base.B2i32(T == 0)
	if T == 0 {
		F = U
		goto d
	}
	E = U
	goto w
R:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	goto c
x:
	m.StepsLeft = b - 1
	Fn1656(m, c, d)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		j = E
		k = h
		l = d
		n = c
		o = 2
		goto a
	}
	goto y
z:
	a5 = *(*int32)(unsafe.Add(a, _consts[17]))
	x = base.B2i32(a5 == 0)
	goto A
B:
	if x != 0 {
		X = x
		H = c
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[19]))
	y = a7
	goto C
D:
	m.StepsLeft = b - 1
	a9 = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		j = y
		k = h
		l = d
		n = c
		o = 3
		goto a
	}
	G = a9
	goto E
F:
	bc = 18705640
	bd = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = bd - G
	be = 18705676
	bf = *(*int32)(unsafe.Add(a, _consts[21]))
	V = bf - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = V
	W = V
	goto G
I:
	bh = *(*int32)(unsafe.Add(a, _consts[18]))
	z = bh
	goto J
K:
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		j = z
		k = h
		l = d
		n = H
		o = 4
		goto a
	}
	goto L
N:
	Z = 0
	bm = m.G1
	if bm == 2 {
		goto S
	}
	i = I
	J = Z
T:
	bt = m.G1
	if bt == 2 {
		goto U
	}
	K = Z
V:
	bA = m.G1
	bB = m.G1
	if bB != 0 {
		goto W
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+17)))
	r = ab
	ac = base.B2i32(bC&144 == 0)
X:
	if ac != 0 {
		goto Y
	}
	ad = 1
Z:
	if ad != 0 {
		goto aa
	}
ab:
	bH = m.G1
	if bH == 0 {
		goto ac
	}
ad:
	L = r
ae:
	bJ = m.G1
	if bJ == 0 {
		goto af
	}
	e = i
	N = L
ag:
	bL = m.G1
	if bL == 0 {
		goto ah
	}
	O = N
ai:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(K == 1) != 0 {
		goto aj
	}
ak:
	bS = m.G1
	if bS == 0 {
		goto al
	}
b:
	b3 = m.G1
	if b3 == 1 {
		j = I
		k = h
		l = d
		n = Y
		o = 5
		goto a
	}
	goto c
S:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 8
	bq = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(aa)))
	bs = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	i = br
	J = bs
	goto T
e:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ao
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = am
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 8
	goto b
U:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	K = bz
	goto V
W:
	r = J
	ac = J
	goto X
Y:
	ad = bA
	goto Z
aa:
	bD = m.G1
	ae = 0
	if base.B2i32(bD == ae)|base.B2i32(K == ae) != 0 {
		goto am
	}
an:
	bF = m.G1
	if bF == 0 {
		goto ao
	}
	goto ab
am:
	m.StepsLeft = b - 1
	Fn1723(m, r)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		am = i
		an = r
		ao = 0
		goto e
	}
	goto an
ao:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	L = bG
	goto ae
ac:
	bI = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(bI)
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 7
	af = *(*int32)(unsafe.Add(a, uint32(L)+20))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(af)+83)))
	e = af
	N = bK
	goto ag
ah:
	if N != 0 {
		goto b
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if bM != 0 {
		goto b
	}
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < bO {
		goto ap
	}
aq:
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(ag)
	bP = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = bP + 1
	ah = *(*int32)(unsafe.Add(a, uint32(e)+288))
	if ah == ag {
		goto b
	}
	O = ah
	goto ai
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 1
	goto aq
aj:
	m.StepsLeft = b - 1
	Fn1718(m, O, 16779097, 0)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bR = m.G1
	if bR == ai {
		am = e
		an = O
		ao = ai
		goto e
	}
	goto ak
al:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 7
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+164))
	if ak == 0 {
		goto b
	}
	s = ak
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 7
	bT = *(*int32)(unsafe.Add(a, uint32(s)+40))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = bT + 1
	al = *(*int32)(unsafe.Add(a, uint32(s)+164))
	if al != 0 {
		s = al
		goto ar
	}
	goto b
O:
	m.G0 = C + 16
	goto P
}
func Fn2719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var x, R, S, T, U, V, W, X, Y, l float64
	var e, c, a4, n, y, i, f, a5, a6, a7, Z, aa, ab, D, E, ac int32
	var ad, ae, af, F, o, ag, a8, a9, ah, ai, ba, aj, p, bb, bc, q int32
	var z, j, g, bd, be, bf, ak, al, am, G, H, an, ao, ap, aq, I int32
	var r, ar, bg, bh, as, at, bi, au, s, av, bj, aw, ax, ay, az, J int32
	var aA, t, aB, aC, aD, aE, bk, bl, aF, aG, aH, K, aI, bm, aJ, A int32
	var aK, B, bn, bo, L, aL, bp, u, C, k, h, bq, br, bs, aM, aN int32
	var aO, N, O, aP, aQ, aR, aS, P, v, aT, bt, bu, aU, aV, bv, aW int32
	var w, bw, bx, aX, aY, by, aZ, a0, bz, a1, Q, a2, a3, bA, d int32
	x = float64(0)
	e = m.G0
	c = e + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e + -12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e + -16
	a4 = m.G0
	n = a4 - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e + -32
	y = l0
	i = 16890426
	f = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[23]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aa == 48 {
		goto j
	}
	ab = aa - 49
	D = y
	E = ab
	ac = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if uint32((ad-58)&255) < 246 {
		p = f
		goto b
	}
	ae = 1
	af = ac*10 + ad - 48
	if E&255 != 0 {
		D = D + ae
		E = E - ae
		ac = af
		goto k
	}
	F = y + ab&255 + 1
	o = af
l:
	if o < base.I32_extend8_s(a5-48) {
		p = f
		goto b
	}
	if a7 < o {
		p = f
		goto b
	}
	if Z == 0 {
		goto m
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if Z != a9 {
		p = f
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ah + ai
	ba = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = o
	aj = 1
	y = F + aj
	i = i + ai
	f = f + aj
	goto i
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
n:
	if p != 2 {
		d = 1
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if bb == 58 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	t = l0 + 5
	l = x
e:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aD == 24 {
		goto p
	}
q:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(aE)
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+42)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aD
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	aF = bl & -2
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(l1)+32)) = base.F64_add(l, base.F64_convert_i32_s(aB))
	if l2 == aE {
		goto r
	}
	aJ = t
s:
	A = aJ
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 1
	B = A + aK
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[24]))))
	if bo&aK != 0 {
		A = B
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(B-1))))
	switch L - 43 {
	case 0:
		goto u
	default:
	case 2:
		aL = -1
		goto f
	}
	if L&223 == 90 {
		aZ = B
		a0 = aF
		goto g
	}
	d = base.B2i32(L != 0)
	goto a
b:
	goto n
j:
	F = y
	o = 0
	goto l
m:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ag + 4
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = o
	p = f + 1
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + -20
	bc = m.G0
	q = bc - 16
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e + -48
	z = l0 + 6
	j = 16890438
	g = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	be = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[23]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if al == 48 {
		goto w
	}
	am = al - 49
	G = z
	H = am
	an = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if uint32((ao-58)&255) < 246 {
		s = g
		goto c
	}
	ap = 1
	aq = an*10 + ao - 48
	if H&255 != 0 {
		G = G + ap
		H = H - ap
		an = aq
		goto x
	}
	I = z + am&255 + 1
	r = aq
y:
	if r < base.I32_extend8_s(bd-48) {
		s = g
		goto c
	}
	if bf < r {
		s = g
		goto c
	}
	if ak == 0 {
		goto z
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ak != bh {
		s = g
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+12))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = as + at
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = r
	au = 1
	z = I + au
	j = j + at
	g = g + au
	goto v
A:
	if s != 1 {
		d = 1
		goto a
	}
	av = l0 + 8
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bj != 46 {
		t = av
		l = x
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if uint32((aw-58)&255) < 246 {
		t = av
		l = x
		goto e
	}
	ax = l0 + 9
	ay = aw
	R = x
	S = float64(1)
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = float64(10)
	az = 255
	U = base.F64_add(base.F64_add(base.F64_mul(R, T), base.F64_convert_i32_u(ay&az)), float64(-48))
	V = base.F64_mul(S, T)
	J = ax + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if 245 < uint32((aA-58)&az) {
		ax = J
		ay = aA
		R = U
		S = V
		goto B
	}
	W = float64(0.999)
	X = base.F64_div(U, V)
	if base.F64_gt(X, W) != 0 {
		goto C
	}
	Y = X
D:
	t = J
	l = Y
	goto e
c:
	goto A
w:
	I = z
	r = 0
	goto y
z:
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ar + 4
	bg = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = r
	s = g + 1
	goto c
C:
	Y = W
	goto D
p:
	if base.F64_ne(l, float64(0)) != 0 {
		d = 1
		goto a
	}
	if aC != 0 {
		d = 1
		goto a
	}
	if aB != 0 {
		d = 1
		goto a
	}
	goto q
r:
	aG = t - 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 1
	K = aG + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[24]))))
	if bm&aH != 0 {
		aG = K
		goto E
	}
	if aI != 0 {
		d = 1
		goto a
	}
	aJ = K
	goto s
h:
	Q = a1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	a3 = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[24]))))
	if bA&a3 != 0 {
		Q = Q + a3
		goto F
	}
	d = base.B2i32(a2 != 0)
	goto a
g:
	bz = a0&231 | 8
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(bz)
	a1 = aZ
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + -8
	*(*int32)(unsafe.Add(a, uint32(c))) = e + -4
	bp = m.G0
	u = bp - 16
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	C = B
	k = 16890434
	h = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	br = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[23]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aN == 48 {
		goto H
	}
	aO = aN - 49
	N = C
	O = aO
	aP = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if uint32((aQ-58)&255) < 246 {
		w = h
		goto d
	}
	aR = 1
	aS = aP*10 + aQ - 48
	if O&255 != 0 {
		N = N + aR
		O = O - aR
		aP = aS
		goto I
	}
	P = C + aO&255 + 1
	v = aS
J:
	if v < base.I32_extend8_s(bq-48) {
		w = h
		goto d
	}
	if bs < v {
		w = h
		goto d
	}
	if aM == 0 {
		goto K
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aM != bu {
		w = h
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aU + aV
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = v
	aW = 1
	C = P + aW
	k = k + aV
	h = h + aW
	goto G
u:
	aL = 1
	goto f
L:
	if w != 2 {
		d = 1
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aX = bw + bx*60
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aX * aL
	aY = A + 6
	if aX != 0 {
		a1 = aY
		goto h
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	aZ = aY
	a0 = by
	goto g
d:
	goto L
H:
	P = C
	v = 0
	goto J
K:
	aT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aT + 4
	bt = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = v
	w = h + 1
	goto d
}
func Fn2840(m *base.Module, l0 int32, l1 int64) int32 {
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
	aL = Fn2807(m, e, 3, v)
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
	aQ = Fn1820(m, b, F, U)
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
	aV = Fn1707(m, b)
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
	Fn1715(m, f, b)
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
	a6 = Fn1716(m, b)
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
	Fn1725(m, d, 7)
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
func Fn2879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ae, af, ag, ah, ai, d, aj, ak, al, am, an, ao, ap, aq, p int32
	var c, j, H, I, J, K, L, ar, as, at, au, av, aw, ax, N, ay int32
	var O, P, z, A, Q, R, az, aA, S, s, k, T, B, aB, U, aC int32
	var l, t, aD, aE, aF, aG, V, W, C, aH, u, D, aI, X, aJ, aK int32
	var E, aL, aM, Y, f, q, aN, F, aO, aP, Z, g, G, aa, v, aQ int32
	var aR, aS, aT, n, ab, ac, r, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var e, a3, a4, a5 int32
	var a6, a7, h, ad, a8, w, o, x, y, a9 int64
	i = 0
	ae = m.G1
	if ae == 2 {
		goto f
	}
	p = l0
	c = l1
	j = l2
	h = l3
	H = i
	I = i
	J = i
	K = i
	L = i
	ad = 0
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	N = i
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	z = H
	A = I
	Q = J
	R = L
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	w = ad
m:
	S = z
	s = A
	k = Q
	T = K
	B = R
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = m.G1
	if aB == 0 {
		goto o
	}
	l = S
	t = T
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
	u = k
	D = t
r:
	aI = m.G1
	X = 0
	if base.B2i32(aI == X)|base.B2i32(N == X) != 0 {
		goto s
	}
	E = l
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
	Y = u
v:
	f = Y
	q = D
a:
	aN = m.G1
	if aN == 0 {
		goto w
	}
x:
	aP = m.G1
	if aP == 0 {
		goto y
	}
	ac = j
z:
	r = ac
d:
	aU = m.G1
	if aU == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 48
	ai = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = aj
	c = aq
	j = ak
	h = a6
	H = al
	I = am
	J = an
	K = ao
	L = ap
	ad = a7
	goto g
B:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = w
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 48
	m.StepsLeft = b
	return 0
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	N = ax
	goto i
j:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = base.B2i32(O < P)
	A = c + 40
	Q = P
	R = O
	goto k
l:
	if z != 0 {
		a8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
		w = a8
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	r = aA
	goto d
o:
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = *(*int32)(unsafe.Add(a, uint32(U)+4))
	l = U
	t = aC
	goto p
q:
	if t != 0 {
		f = k
		q = t
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(l)+24))
	aE = base.B2i32(w == o)
	if w == o {
		C = aE
		goto e
	}
	aF = base.B2i32(j == 0)
	if j == 0 {
		f = k
		q = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aG == 0 {
		goto C
	}
	W = base.B2i32(o <= h)
	if o <= h {
		f = k
		q = W
		goto a
	}
	C = W
e:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	u = aH
	D = C
	goto r
C:
	V = base.B2i32(o < h)
	if o < h {
		C = V
		goto e
	}
	f = k
	q = V
	goto a
s:
	m.StepsLeft = b - 1
	aJ = m.T0[u].(func(*base.Module, int32, int32, int32, int64) int32)(m, p, l, j, h)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto B
	}
	E = aJ
	goto t
u:
	if E == 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(c)+36))
		Y = aM
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b
	return E
w:
	F = B + 1
	aO = base.B2i32(F < f)
	if F < f {
		S = aO
		s = s + 4
		k = f
		T = q
		B = F
		goto n
	}
	goto x
y:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if f < 2 {
		r = Z
		goto d
	}
	g = Z
	G = c + 44
	aa = f - 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(G)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aQ != 0 {
		n = g
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aR != 0 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(v)+24))
	y = *(*int64)(unsafe.Add(a, uint32(g)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aS == 0 {
		goto E
	}
	if x < y {
		n = g
		goto b
	}
	if y < x {
		goto c
	}
F:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aT != 0 {
		n = g
		goto b
	}
c:
	n = v
b:
	ab = aa - 1
	if ab != 0 {
		g = n
		G = G + 4
		aa = ab
		goto D
	}
	ac = n
	goto z
E:
	if y < x {
		n = g
		goto b
	}
	if y <= x {
		goto F
	}
	goto c
A:
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	a9 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a9
	aW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW
	m.StepsLeft = b
	return 0
}
func Fn2884(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, b, e, C, D int32
	var E, al, am, an, ao, ap, aq, ar, q, as, at, F, g, r, d, au int32
	var av, aw, s, G, ax, ay, az, j, k, aA, aB, l, aC, H, aD, aE int32
	var t, aF, aG, aH, aI, aJ, I, J, u, K, aK, aL, v, aM, L, aN int32
	var aO, N, w, aP, O, P, n, aQ, Q, R, x, aR, aS, S, y, T int32
	var z, A, U, o, aT, aU, V, p, aV, aW, W, B, X, Y, Z, aa int32
	var aX, aY, aZ, a0, a1, a2, h, a3, a4, a5 int32
	_, _ = aG, aI
	i = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	b = l0
	e = l1
	C = i
	D = i
	E = i
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	q = i
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	g = C
	r = D
	d = E
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	j = g
	k = r
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	l = k
m:
	aC = m.G1
	H = 0
	if base.B2i32(aC == H)|base.B2i32(q == H) != 0 {
		goto n
	}
	t = j
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	J = l
q:
	u = t
	K = J
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	v = K
t:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
v:
	aO = m.G1
	if aO == 0 {
		goto w
	}
	w = u
b:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	P = w
y:
	n = P
z:
	aQ = m.G1
	if aQ == 0 {
		goto A
	}
a:
	m.StepsLeft = c
	return
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = ag
	e = ah
	C = ak
	D = aj
	E = ai
	goto e
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aa
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	m.StepsLeft = c
	return
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	q = ar
	goto g
h:
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	g = F
	r = base.B2i32(F == 3)
	d = at
	goto i
j:
	if r != 0 {
		w = g
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if g != av {
		w = g
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+36))
	s = aw << 2
	if s != 0 {
		goto B
	}
C:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + ay
	az = *(*int32)(unsafe.Add(a, _consts[17]))
	j = s
	k = base.B2i32(az == 0)
	goto k
B:
	G = 40
	base.MemoryCopy(m, d<<2+b+G, e+G, s)
	goto C
l:
	if k != 0 {
		u = j
		K = k
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, _consts[19]))
	l = aB
	goto m
n:
	m.StepsLeft = c - 1
	aD = m.T0[l].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		Y = j
		Z = l
		aa = 0
		goto c
	}
	t = aD
	goto o
p:
	aG = 18705640
	aH = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = aH - t
	aI = 18705676
	aJ = *(*int32)(unsafe.Add(a, _consts[21]))
	I = aJ - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = I
	J = I
	goto q
s:
	aL = *(*int32)(unsafe.Add(a, _consts[18]))
	v = aL
	goto t
u:
	m.StepsLeft = c - 1
	m.T0[v].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	L = 1
	aN = m.G1
	if aN == L {
		Y = u
		Z = v
		aa = L
		goto c
	}
	goto v
w:
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if N <= d {
		goto a
	}
	n = N
	goto z
x:
	O = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(d<<2+b+40))) = e
	P = O
	goto y
A:
	Q = 1
	R = d + Q
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if (n-d)&Q != 0 {
		goto D
	}
	T = x
	z = d
E:
	if n == R {
		goto a
	}
	A = T
	U = n - z
	o = z<<2 + b + 44
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o-4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	V = aU + 1
	if V < A {
		goto G
	}
	p = V
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	W = aW + 1
	if W < p {
		goto I
	}
	B = W
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	X = U - 2
	if X != 0 {
		A = B
		U = X
		o = o + 8
		goto F
	}
	goto a
D:
	aR = *(*int32)(unsafe.Add(a, uint32(b+40+d<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	S = aS + 1
	if S < x {
		goto K
	}
	y = S
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	T = y
	z = R
	goto E
K:
	y = x
	goto L
G:
	p = A
	goto H
I:
	B = p
	goto J
}
func Fn2988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	au = Fn1682(m, 16975681, p)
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
	az = Fn1706(m, x, c, -1, 160, P, q, P)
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
	aE = Fn1707(m, f)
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
	bf = Fn1708(m, f, 0)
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
	aM = Fn1713(m, f)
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
	aP = *(*int32)(unsafe.Add(a, _consts[17]))
	B = base.B2i32(aP == 0)
	goto B
C:
	if B != 0 {
		V = B
		W = A
		goto I
	}
	aR = *(*int32)(unsafe.Add(a, _consts[19]))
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
	aW = 18705640
	aX = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = aX - F
	aY = 18705676
	aZ = *(*int32)(unsafe.Add(a, _consts[21]))
	T = aZ - 1
	*(*int32)(unsafe.Add(a, _consts[21])) = T
	U = T
	goto H
J:
	a1 = *(*int32)(unsafe.Add(a, _consts[18]))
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
func Fn3093(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, au, av, aw, ax, ay, i, az, aA, aB, aC, aD, b, f, T, U int32
	var V, aE, aF, aG, aH, aI, aJ, aK, j, aL, aM, W, H, aN, I, p int32
	var k, d, g, X, aO, aP, J, q, K, e, r, Y, Z, L, aQ, aa int32
	var aR, aS, ab, aT, aU, aV, ac, aW, ad, aX, aY, aZ, ae, s, N, t int32
	var af, u, O, a0, ag, ah, ai, aj, ak, v, w, l, x, a1, n, y int32
	var z, A, a2, a3, a4, al, am, an, P, a5, ao, a6, a7, a8, a9, ba int32
	var ap, bb, bc, Q, aq, bd, be, bf, bg, bh, bi, bj, ar, bk, bl, B int32
	var bm, R, S, bn, as, bo, bp, bq, br, bs, bt, bu, bv, at, bw, bx int32
	var by, bz, bA, C, D, E, F, G, bB, bC, bD, bE, bF, bG, o, bH int32
	var bI, bJ int32
	h = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	b = l0
	f = l1
	T = h
	U = h
	V = h
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	j = h
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	p = h
	k = T
	d = U
	g = V
	X = h
i:
	aO = m.G1
	aP = m.G1
	if aP != 0 {
		goto j
	}
	if X != 0 {
		v = b
		w = f
		l = k
		x = d
		goto b
	}
	if f < 0 {
		goto k
	}
	q = f
l:
	if b == 0 {
		n = b
		y = q
		z = k
		A = d
		goto c
	}
	K = p&2048 | b&3
	if K != 0 {
		n = b
		y = q
		z = K
		A = d
		goto c
	}
	e = q
	r = K
	Y = base.B2i32(p&16415 != 16389)
m:
	if Y != 0 {
		goto n
	}
	Z = 1
o:
	L = 0
	aQ = m.G1
	if base.B2i32(aQ == L)|base.B2i32(j == L) != 0 {
		goto p
	}
	aa = L
q:
	if aa != 0 {
		goto r
	}
s:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	ah = b
	ai = e
	aj = r
	ak = d
w:
	v = ah
	w = ai
	l = aj
	x = ak
b:
	a1 = m.G1
	if a1 == 0 {
		goto x
	}
	n = v
	y = w
	z = l
	A = x
c:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
z:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	al = n
	am = y
	an = z
	P = A
B:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 3) != 0 {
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
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b = az
	f = aA
	T = aD
	U = aB
	V = aC
	goto e
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = G
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
	m.StepsLeft = c
	return 0
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	j = aK
	goto g
h:
	aM = m.G0
	W = aM - 16
	m.G0 = W
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H&8192 != 0 {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = aN
G:
	p = H
	k = 2
	d = I
	g = W
	X = base.B2i32(I <= f)
	goto i
F:
	I = int32(uint32(H)>>15) & 127
	goto G
j:
	e = f
	r = k
	Y = p
	goto m
k:
	J = f + d
	if J < 0 {
		v = b
		w = J
		l = k
		x = d
		goto b
	}
	q = J
	goto l
n:
	Z = aO
	goto o
p:
	aa = Z
	goto q
r:
	m.StepsLeft = c - 1
	Fn7533(m, b)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		C = b
		D = e
		E = r
		F = d
		G = 0
		goto a
	}
	goto s
t:
	m.StepsLeft = c - 1
	Fn3027(m, b)
	a = m.M
	c = m.StepsLeft
	ab = 1
	aT = m.G1
	if aT == ab {
		C = b
		D = e
		E = r
		F = d
		G = ab
		goto a
	}
	goto u
v:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aV&32 != 0 {
		goto H
	}
	ad = b + 20
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+e<<2)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aZ
	s = aY
I:
	N = e ^ -1 + d
	if 1073741824 <= uint32(N) {
		al = b
		am = e
		an = s
		P = N
		goto B
	}
	t = N << 2
	if t != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u&8192 != 0 {
		goto L
	}
	O = b + 12
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	ag = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = ag
	ah = O
	ai = ag
	aj = s
	ak = t
	goto w
H:
	ac = b + 12
	aW = *(*int32)(unsafe.Add(a, uint32(ac+e<<2)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	ae = ac
	s = aW
	goto I
J:
	af = ae + e<<2
	base.MemoryCopy(m, af, af+4, t)
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = u&4161536 - 32768 | u&-4161537
	v = b
	w = u
	l = s
	x = t
	goto b
x:
	m.G0 = g + 16
	m.StepsLeft = c
	return l
y:
	m.StepsLeft = c - 1
	Fn4072(m, n)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		C = n
		D = y
		E = z
		F = A
		G = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ao = 0
	a6 = m.G1
	if a6 == 2 {
		goto M
	}
	Q = 4
	aq = ao
N:
	bd = m.G1
	if bd == 2 {
		goto O
	}
	ar = ao
P:
	bk = m.G1
	if bk == 0 {
		goto Q
	}
	R = Q
	S = aq
R:
	bn = m.G1
	as = 0
	if base.B2i32(bn == as)|base.B2i32(ar == as) != 0 {
		goto S
	}
T:
	bp = m.G1
	if bp == 0 {
		goto U
	}
V:
	bz = m.G1
	if bz == 1 {
		C = al
		D = am
		E = an
		F = P
		G = 3
		goto a
	}
	goto D
M:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	bc = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	Q = bb
	aq = bc
	goto N
W:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(at))) = R
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = S
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 8
	goto V
O:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ar = bj
	goto P
Q:
	bl = m.G0
	B = bl - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B))) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = P
	bm = *(*int32)(unsafe.Add(a, _consts[16]))
	R = bm
	S = B
	goto R
S:
	m.StepsLeft = c - 1
	Fn3962(m, R, 16957968, S)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto W
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3263(m *base.Module, l0 int32, l1 int32) int32 {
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
	aL = Fn6067(m, b)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[25]))
	H = aZ
	goto z
A:
	m.StepsLeft = c - 1
	Fn3962(m, H, 16975774, e)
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
func Fn3293(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aO, aP, aQ, aR, aS, l, aT, aU, aV, aW, aX, aY, e, n, ah int32
	var S, ai, T, aZ, a0, a1, a2, a3, a4, a5, f, a6, a7, aj, A, g int32
	var a8, ak, al, am, a9, B, U, z, h, ba, an, V, bb, bc, c, bd int32
	var W, ao, be, X, ap, aq, ar, d, as, C, D, bf, bg, at, au, av int32
	var Y, Z, bh, aw, bi, bj, bk, bl, bm, E, bn, bo, bp, bq, aa, ab int32
	var ac, ax, br, bs, bt, bu, bv, bw, bx, ad, by, bz, o, F, G, i int32
	var bA, ay, bB, bC, bD, bE, ae, bF, af, bG, bH, az, bI, aA, aB, bJ int32
	var bK, bL, bM, bN, bO, H, bP, bQ, bR, aC, aD, bS, ag, bT, j, I int32
	var J, k, bU, p, q, bV, bW, bX, bY, K, bZ, b0, b1, L, b2, b3 int32
	var N, b4, b5, b6, O, b7, aE, b8, b9, ca, cb, cc, aF, cd, ce, P int32
	var aG, cf, cg, ch, ci, cj, ck, cl, aH, cm, cn, Q, R, co, aI, cp int32
	var cq, aJ, cr, cs, ct, cu, cv, cw, cx, aK, cy, cz, cA, aL, cB, aM int32
	var aN, cC, r, s, t, u, v, w, cD, cE, cF, cG, cH, cI, x, cJ int32
	var cK, cL int32
	y = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	e = l0
	n = l1
	ah = y
	S = y
	ai = y
	T = y
h:
	aZ = m.G1
	if aZ == 2 {
		goto i
	}
	f = y
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	A = ah
	g = ai
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	B = n
	U = A
	z = S
	h = T
n:
	ba = m.G1
	an = 0
	if base.B2i32(ba == an)|base.B2i32(f == an) != 0 {
		goto o
	}
	c = B
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	d = c
	as = U
	C = z
	D = h
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	Z = as
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	ag = d
v:
	bT = m.G1
	if bT == 0 {
		aN = ag
		goto w
	}
	j = ag
	I = Z
	J = C
	k = D
b:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	p = I
	q = J
y:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
A:
	bX = m.G1
	if bX == 0 {
		goto B
	}
	K = e
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	L = K
E:
	b2 = m.G1
	if b2 == 0 {
		goto F
	}
	N = j
G:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	O = N
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
	aM = O
K:
	aN = aM
w:
	cC = m.G1
	if cC == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = aT
	n = aY
	ah = aU
	S = aV
	ai = aW
	T = aX
	goto h
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = w
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 24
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
	f = a5
	goto j
k:
	a7 = m.G0
	aj = a7 - 16
	m.G0 = aj
	A = base.B2i32(n&1 == 0)
	g = aj
	goto l
m:
	if A != 0 {
		d = n
		as = A
		C = S
		D = T
		goto r
	}
	ak = n >> 1
	al = n >> 31
	am = ak ^ al
	a9 = *(*int32)(unsafe.Add(a, _consts[26]))
	B = a9
	U = am
	z = am - al
	h = ak
	goto n
o:
	V = 1
	m.StepsLeft = b - 1
	bb = Fn3221(m, B, V, V)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == V {
		r = e
		s = B
		t = U
		u = z
		v = h
		w = 0
		goto a
	}
	c = bb
	goto p
q:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&16384 != 0 {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(be))) = z
	X = W
	ap = 1
N:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ap
	aq = base.B2i32(0 <= h)
	if 0 <= h {
		j = c
		I = X
		J = aq
		k = h
		goto b
	}
	ar = X & -8193
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	j = c
	I = ar
	J = aq
	k = h
	goto b
M:
	ao = W&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	X = ao
	ap = z
	goto N
s:
	bg = base.B2i32(d == 0)
	if d == 0 {
		Y = bg
		goto c
	}
	at = d & 2
	if at != 0 {
		Y = at
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = base.B2i32(au&31 == 10)
	if au&31 == 10 {
		j = d
		I = av
		J = C
		k = D
		goto b
	}
	Y = av
c:
	Z = Y
	goto t
u:
	aw = 0
	bi = m.G1
	if bi == 2 {
		goto O
	}
	aa = e
	ab = d
	ac = 3713
	ax = aw
P:
	br = m.G1
	if br == 2 {
		goto Q
	}
	ad = aw
R:
	by = m.G1
	if by == 0 {
		goto S
	}
	F = aa
	G = ab
	i = ax
T:
	bA = m.G1
	ay = 0
	if base.B2i32(bA == ay)|base.B2i32(ad == ay) != 0 {
		goto U
	}
V:
	bC = m.G1
	if bC == 0 {
		goto W
	}
	ae = F
X:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(ad == 1) != 0 {
		goto Y
	}
	az = G
Z:
	bI = m.G1
	if bI == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = 1
	bS = m.G1
	if bS == aD {
		r = e
		s = d
		t = Z
		u = C
		v = D
		w = aD
		goto a
	}
	ag = aC
	goto v
O:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 16
	bm = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	bo = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aa = bn
	ab = bo
	ac = bp
	ax = bq
	goto P
e:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aB
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aA
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	aC = 0
	goto d
Q:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ad = bx
	goto R
S:
	bz = m.G0
	o = bz - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	F = o + 12
	G = o + 8
	i = o
	goto T
U:
	m.StepsLeft = b - 1
	Fn5852(m, F, G)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aA = F
		aB = 0
		goto e
	}
	goto V
W:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ae = bE
	goto X
Y:
	af = 1
	m.StepsLeft = b - 1
	bG = Fn8594(m, ae, ac, af, i)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == af {
		aA = ae
		aB = af
		goto e
	}
	az = bG
	goto Z
aa:
	m.G0 = i + 16
	aC = az
	goto d
x:
	p = g + 12
	q = g + 8
	goto y
z:
	m.StepsLeft = b - 1
	Fn3289(m, e, j, p, q)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		r = e
		s = j
		t = p
		u = q
		v = k
		w = 2
		goto a
	}
	goto A
B:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = bY
	goto C
D:
	m.StepsLeft = b - 1
	b0 = Fn3236(m, K)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		r = K
		s = j
		t = p
		u = q
		v = k
		w = 3
		goto a
	}
	L = b0
	goto E
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = b3
	goto G
H:
	m.StepsLeft = b - 1
	b5 = Fn3236(m, N)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		r = L
		s = N
		t = p
		u = q
		v = k
		w = 4
		goto a
	}
	O = b5
	goto I
J:
	aE = 0
	b8 = m.G1
	if b8 == 2 {
		goto ab
	}
	P = O
	aG = aE
ac:
	cf = m.G1
	if cf == 2 {
		goto ad
	}
	aH = aE
ae:
	cm = m.G1
	if cm == 0 {
		goto af
	}
	R = aG
ag:
	co = m.G1
	aI = 0
	if base.B2i32(co == aI)|base.B2i32(aH == aI) != 0 {
		goto ah
	}
	aJ = P
ai:
	cr = m.G1
	if cr == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cB = m.G1
	if cB == 1 {
		r = L
		s = O
		t = p
		u = q
		v = k
		w = 5
		goto a
	}
	aM = aL
	goto K
ab:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 8
	cc = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aF)))
	ce = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	P = cd
	aG = ce
	goto ac
ak:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = P
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = R
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	aL = 0
	goto f
ad:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aH = cl
	goto ae
af:
	cn = m.G0
	Q = cn - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	R = Q
	goto ag
ah:
	m.StepsLeft = b - 1
	cp = Fn3034(m, 2, R)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ak
	}
	aJ = cp
	goto ai
aj:
	m.G0 = R + 16
	aL = aJ
	goto f
L:
	m.G0 = g + 16
	m.StepsLeft = b
	return aN
}
func Fn3361(m *base.Module, l0 int32, l1 int32) int32 {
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
	bd = Fn7433(m, w, l, n)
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
	bh = *(*int32)(unsafe.Add(a, _consts[27]))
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
	as = *(*int32)(unsafe.Add(a, _consts[28]))
	at = *(*int32)(unsafe.Add(a, _consts[27]))
	if at != 0 {
		D = at
		goto h
	}
	au = *(*int32)(unsafe.Add(a, _consts[14]))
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
	aB = *(*int32)(unsafe.Add(a, _consts[27]))
	if aB != 0 {
		ab = aB
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, _consts[14]))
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
	Fn9054(m, ac, F, C)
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
	b0 = Fn7433(m, J, p, q)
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
	b5 = Fn3358(m, ae, c, j, P)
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
	cb = *(*int32)(unsafe.Add(a, _consts[27]))
	if cb != 0 {
		ag = s
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[28]))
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
func Fn3445(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 16820071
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
	am = 16811077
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
	cx = Fn7527(m, 120)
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
	Fn7414(m, v, as, am, T)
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
	cS = Fn7534(m, d, 16992110, 2)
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
	dg = Fn8681(m, V, 2865, av, av)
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
	dj = Fn7555(m, X)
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
	dm = Fn3590(m)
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
	dp = Fn3586(m)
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
	bq = Fn3534(m, w)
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
	dv = Fn7511(m, c)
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
	dz = Fn3539(m, c)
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
	dE = Fn7511(m, c)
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
	dI = Fn7628(m, c)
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
	eg = Fn6063(m, f, 5, 16860276, 3377)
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
	ek = Fn7602(m, aD, ad)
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
	ez = Fn7534(m, d, 16992332, 2)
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
	eD = *(*int32)(unsafe.Add(a, _consts[16]))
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
	eW = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = eW
	af = Q + 8
	ag = Q
	goto bh
bi:
	m.StepsLeft = b - 1
	eY = Fn7575(m, af)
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
	e2 = Fn6056(m, aT, ah, aQ)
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
func Fn3494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8570(m, g, ag, 2)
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
	a3 = Fn3481(m, y)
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
	a9 = Fn3481(m, A)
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
	bc = Fn3481(m, u)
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
	ak = *(*int32)(unsafe.Add(a, _consts[14]))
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
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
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
	bE = Fn4429(m, F, C, D, ap, E, V)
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
	Fn4430(m, i)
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
	Fn4436(m, c, f)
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
	Fn4436(m, c, e)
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
	Fn8400(m, c)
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
func Fn3507(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = 18731348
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
	x = 18732892
C:
	h = x
	goto b
A:
	h = 18731344
	goto b
z:
	h = 18731340
	goto b
B:
	x = 18731276
	goto C
g:
	switch i {
	case 0:
		j = 18731348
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
	y = 18732892
G:
	j = y
	goto c
E:
	j = 18731344
	goto c
D:
	j = 18731340
	goto c
F:
	y = 18731276
	goto G
h:
	switch k {
	case 0:
		l = 18731348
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
	z = 18732892
K:
	l = z
	goto d
I:
	l = 18731344
	goto d
H:
	l = 18731340
	goto d
J:
	z = 18731276
	goto K
i:
	switch n {
	case 0:
		o = 18731348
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
	A = 18732892
O:
	o = A
	goto e
M:
	o = 18731344
	goto e
L:
	o = 18731340
	goto e
N:
	A = 18731276
	goto O
r:
	m.StepsLeft = d - 1
	ac = Fn3479(m, e, b)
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
func Fn3515(m *base.Module, l0 int32) int32 {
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
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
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
	bD = *(*int32)(unsafe.Add(a, _consts[3]))
	if aG == bD {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, _consts[31]))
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
	aL = *(*int32)(unsafe.Add(a, _consts[14]))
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
	b0 = Fn8593(m, D, j, 140, E)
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
	if b5 != 3383 {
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
	b7 = Fn8594(m, j, 140, am, t)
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
	cM = Fn7575(m, Q)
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
	Fn7579(m, R)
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
	cX = Fn3250(m, T, S, U, 0, l, 7)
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
	Fn3255(m, V)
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
	di = Fn8594(m, o, 3489, bd, bd)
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
	dm = *(*int32)(unsafe.Add(a, _consts[25]))
	av = dm
	goto S
T:
	m.StepsLeft = b - 1
	Fn3962(m, av, 16829410, r)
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
func Fn3518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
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
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	if am == ba {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, _consts[31]))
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
	ar = *(*int32)(unsafe.Add(a, _consts[14]))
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
	bx = Fn8593(m, y, j, 140, z)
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
	if bC != 3383 {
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
	bE = Fn8594(m, j, 140, U, q)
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
	bW = *(*int32)(unsafe.Add(a, _consts[32]))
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
	cg = Fn8618(m, H, Y, Z, aa, aG)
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
	Fn8570(m, f, 0, aK)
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
	cy = *(*int32)(unsafe.Add(a, _consts[25]))
	ae = cy
	goto O
P:
	m.StepsLeft = c - 1
	Fn3962(m, ae, 16851390, o)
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
func Fn3583(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aC, aD, aE, aF, aG, j, aH, aI, aJ, aK, E, F, P, k, aL int32
	var aM, aN, aO, aP, aQ, aR, f, aS, aT, Q, c, aU, R, aV, aW, aX int32
	var aY, aZ, a0, a1, S, a2, a3, a4, a5, a6, a7, a8, T, a9, U, V int32
	var W, ba, X, l, bb, Y, bc, bd, Z, be, bf, bg, bh, bi, bj, aa int32
	var bk, bl, bm, bn, bo, ab, bp, n, bq, ac, br, G, e, bs, bt, o int32
	var bu, p, bv, g, bw, bx, by, bz, bA, q, bB, bC, bD, bE, r, ad int32
	var ae, af, bF, bG, bH, bI, bJ, bK, bL, ag, bM, bN, H, ah, ai, aj int32
	var ak, al, bO, s, bP, am, t, an, u, bQ, ao, bR, ap, aq, ar, as int32
	var at, bS, I, J, bT, au, bU, bV, bW, bX, bY, bZ, b0, b1, v, b2 int32
	var b3, b4, av, b5, aw, b6, ax, ay, h, w, b7, i, b8, b9, ca, x int32
	var cb, cc, az, cd, aA, K, L, ce, cf, N, cg, ch, ci, cj, ck, y int32
	var cl, cm, O, cn, aB, co, cp, z, A, B, C, cq, cr, cs, ct, cu int32
	var cv, D, cw, cx, cy int32
	_ = ch
	d = 0
	aC = m.G1
	if aC == 2 {
		goto j
	}
	E = d
	F = d
	P = d
	k = d
k:
	aL = m.G1
	if aL == 2 {
		goto l
	}
	f = d
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	c = P
o:
	aU = m.G1
	R = 0
	if base.B2i32(aU == R)|base.B2i32(f == R) != 0 {
		goto p
	}
	n = F
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	G = E
	e = n
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	o = G
u:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	p = o
w:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	aw = p
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	h = aw
	w = k
B:
	b7 = m.G1
	if b7 == 0 {
		goto C
	}
	i = w
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	x = h
F:
	cb = m.G1
	if cb == 0 {
		goto G
	}
	aA = x
H:
	K = aA
	L = i
c:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	N = K
J:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
d:
	cj = m.G1
	if cj == 0 {
		goto L
	}
b:
	cp = m.G1
	if cp == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	E = aH
	F = aK
	P = aI
	k = aJ
	goto k
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = C
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(D))) = z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	m.StepsLeft = b
	return 0
l:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f = aR
	goto m
n:
	aT = m.G0
	Q = aT - 16
	m.G0 = Q
	c = Q
	goto o
p:
	aV = m.G1
	if aV == 2 {
		goto N
	}
	S = 0
O:
	a2 = m.G1
	if a2 == 2 {
		goto P
	}
	T = d
Q:
	a9 = m.G1
	if a9 == 0 {
		goto R
	}
	l = S
S:
	bb = m.G1
	Y = 0
	if base.B2i32(bb == Y)|base.B2i32(T == Y) != 0 {
		goto T
	}
	Z = l
U:
	be = m.G1
	if be == 0 {
		ab = Z
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = m.G1
	if bp == 1 {
		z = E
		A = F
		B = k
		C = 0
		goto a
	}
	n = ab
	goto q
N:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	S = a1
	goto O
V:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + aa
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = l
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + aa
	ab = 0
	goto e
P:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	T = a8
	goto Q
R:
	U = *(*int32)(unsafe.Add(a, _consts[33]))
	if U != 0 {
		goto W
	}
	V = 18896836
	*(*int32)(unsafe.Add(a, _consts[33])) = V
	W = V
X:
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	if ba != 0 {
		goto Y
	}
	X = 16925732
Z:
	l = X
	goto S
W:
	W = U
	goto X
Y:
	X = 16944982
	goto Z
T:
	m.StepsLeft = b - 1
	bc = Fn3538(m, l)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto V
	}
	Z = bc
	goto U
r:
	if n < 0 {
		goto aa
	}
	ac = n
ab:
	br = *(*int32)(unsafe.Add(a, _consts[34]))
	G = br
	e = ac
	goto s
aa:
	ac = 1
	goto ab
t:
	if G != 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, _consts[27]))
	o = bt
	goto u
v:
	if o != 0 {
		aw = o
		goto z
	}
	p = c + 8
	goto w
x:
	g = 0
	bw = m.G1
	if bw == 2 {
		goto ac
	}
	r = p
	ad = g
	ae = g
	af = g
ad:
	bF = m.G1
	if bF == 2 {
		goto ae
	}
	ag = g
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
	am = g
	t = ad
	an = ae
	u = af
ah:
	bQ = m.G1
	if bQ == 0 {
		goto ai
	}
	J = an
aj:
	bT = m.G1
	au = 0
	if base.B2i32(bT == au)|base.B2i32(ag == au) != 0 {
		goto ak
	}
f:
	bV = m.G1
	if bV == 0 {
		goto al
	}
g:
	av = 1
	b5 = m.G1
	if b5 == av {
		z = p
		A = e
		B = k
		C = av
		goto a
	}
	goto y
ac:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 16
	bA = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = bB
	ad = bE
	ae = bC
	af = bD
	goto ad
am:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	goto g
ae:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ag = bL
	goto af
ag:
	bN = m.G0
	H = bN - 16
	m.G0 = H
	ah = *(*int32)(unsafe.Add(a, _consts[28]))
	ai = *(*int32)(unsafe.Add(a, _consts[27]))
	if ai != 0 {
		s = ai
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if al == ak {
		s = ak
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(al+12)))
	s = bO
h:
	bP = *(*int32)(unsafe.Add(a, uint32(ah+44)))
	am = base.B2i32(s != bP)
	t = H
	an = s
	u = ah
	goto ah
ai:
	if am == 0 {
		goto an
	}
	aq = *(*int32)(unsafe.Add(a, _consts[27]))
	if aq != 0 {
		I = aq
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ar
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if at == as {
		I = as
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(at+12)))
	I = bS
i:
	J = I
	goto aj
an:
	ao = u + 48
	bR = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bR + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	goto f
ak:
	m.StepsLeft = b - 1
	Fn9054(m, J, u, r)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto am
	}
	goto f
al:
	m.G0 = t + 16
	goto g
A:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[35]))
	h = ay
	w = base.B2i32(ay == ax)
	goto B
C:
	if w != 0 {
		K = h
		L = w
		goto c
	}
	i = c + 12
	goto D
E:
	m.StepsLeft = b - 1
	b9 = Fn7433(m, h, 16882471, i)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		z = h
		A = e
		B = i
		C = 2
		goto a
	}
	x = b9
	goto F
G:
	cc = base.B2i32(x == 0)
	if x == 0 {
		K = cc
		L = i
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cd = base.B2i32(0 <= az)
	if 0 <= az {
		goto d
	}
	aA = cd
	goto H
I:
	cf = *(*int32)(unsafe.Add(a, _consts[35]))
	N = cf
	goto J
K:
	m.StepsLeft = b - 1
	ch = Fn7441(m, N, 16882471, e)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		z = N
		A = e
		B = L
		C = 3
		goto a
	}
	goto d
L:
	*(*int32)(unsafe.Add(a, _consts[34])) = 1
	ck = *(*int32)(unsafe.Add(a, _consts[27]))
	if ck != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[28]))
	cl = *(*int32)(unsafe.Add(a, uint32(y+184)))
	cm = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if cl == cm {
	}
	O = y + 48
	cn = *(*int32)(unsafe.Add(a, uint32(O)))
	aB = cn - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aB
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aB
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if co == 0 {
		goto ao
	}
ap:
	goto b
ao:
	*(*int32)(unsafe.Add(a, uint32(y+44))) = 0
	goto ap
M:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
}
func Fn3656(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, br, bs, bt, bu, bv, u, bw, bx, by, bz, bA, l, n, aG, f int32
	var aH, bB, bC, bD, bE, bF, bG, bH, e, bI, bJ, Y, F, G, bK, bL int32
	var aI, bM, bN, aJ, v, bO, H, bP, bQ, aK, Z, aL, bR, bS, I, bT int32
	var bU, aa, aM, bV, aN, bW, bX, J, bY, aO, w, x, bZ, aP, b0, b1 int32
	var b2, b3, b4, q, b5, b6, b7, b8, b9, ca, K, ab, ac, ad, ae, aQ int32
	var cb, cc, cd, ce, cf, cg, ch, aR, ci, cj, af, ck, aS, cl, cm, aT int32
	var cn, co, cp, cq, cr, cs, ct, r, cu, cv, cw, aU, aV, cx, ag, cy int32
	var d, c, ah, cz, cA, cB, o, cC, ai, cD, cE, cF, cG, cH, L, cI int32
	var cJ, cK, cL, N, aj, ak, al, cM, cN, cO, cP, cQ, cR, cS, cT, aW int32
	var aX, cU, cV, aY, cW, cX, cY, cZ, c0, c1, c2, O, c3, c4, c5, aZ int32
	var c6, y, c7, a0, am, c8, a1, c9, da, db, dc, dd, a2, de, df, P int32
	var a3, dg, dh, di, dj, dk, dl, dm, a4, dn, do, an, dp, a5, dq, dr int32
	var a6, ds, dt, du, dv, dw, dx, dy, a7, dz, dA, dB, a8, dC, z, dD int32
	var A, dE, a9, dF, dG, dH, dI, dJ, Q, dK, dL, dM, dN, ao, ap, aq int32
	var ar, dO, dP, dQ, dR, dS, dT, dU, dV, ba, bb, dW, dX, B, dY, dZ int32
	var d0, d1, d2, d3, d4, R, d5, d6, d7, bc, d8, S, d9, T, ea, eb int32
	var ec, ed, ee, s, ef, eg, eh, ei, ej, ek, as, U, at, V, au, bd int32
	var el, em, en, eo, ep, eq, er, av, es, et, p, aw, W, ax, C, eu int32
	var be, ay, ev, bf, bg, ew, ex, az, ey, bh, aA, aB, ez, eA, bi, eB int32
	var eC, bj, bk, bl, bm, eD, eE, eF, eG, eH, eI, t, eJ, eK, eL, eM int32
	var X, aC, aD, aE, eN, bn, bo, bp, bq, eO, eP, aF, eQ, eR, eS, g int32
	var h, i, j, k, eT, eU, eV, eW, eX, eY, D, eZ, e0, e1 int32
	_ = eA
	E = 0
	br = m.G1
	if br == 2 {
		goto i
	}
	l = l0
	n = l1
	aG = E
	f = E
	aH = E
j:
	bB = m.G1
	if bB == 2 {
		goto k
	}
	e = E
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	F = aG
	G = aH
n:
	bK = m.G1
	if bK|F != 0 {
		goto o
	}
	v = n >> 1
p:
	bO = m.G1
	if bO != 0 {
		goto q
	}
	H = base.B2i32(v <= 0)
r:
	bP = m.G1
	if bP == 0 {
		goto s
	}
	I = H
t:
	bT = m.G1
	if bT == 0 {
		goto u
	}
	w = v
	x = I
v:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	ag = l
x:
	cy = m.G1
	if cy == 0 {
		X = ag
		aC = w
		aD = x
		aE = f
		goto b
	}
	d = ag
	c = w
	ah = x
y:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	o = ah
A:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	y = f
C:
	c7 = m.G1
	if base.B2i32(c7 == 0)&(y&1) != 0 {
		goto D
	}
	am = y
E:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	z = am
G:
	dD = m.G1
	if dD == 0 {
		goto H
	}
	A = o
I:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
	S = c
K:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(e == 6) != 0 {
		goto L
	}
M:
	X = d
	aC = S
	aD = A
	aE = z
b:
	eN = m.G1
	if eN == 0 {
		goto N
	}
	bn = X
	bo = aC
	bp = aD
	bq = aE
O:
	eO = m.G1
	if eO == 0 {
		goto P
	}
	aF = bn
Q:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(e == 7) != 0 {
		goto R
	}
S:
	eS = m.G1
	if eS == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	by = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	l = bw
	n = bA
	aG = bx
	f = by
	aH = bz
	goto j
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = k
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = G
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 20
	m.StepsLeft = b
	return 0
k:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	e = bH
	goto l
m:
	bJ = m.G0
	Y = bJ - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = n
	F = base.B2i32(n&1 == 0)
	G = Y
	goto n
o:
	bL = m.G1
	aI = 0
	if base.B2i32(bL == aI)|base.B2i32(e == aI) != 0 {
		goto U
	}
	aJ = n
V:
	v = aJ
	goto p
U:
	m.StepsLeft = b - 1
	bM = Fn5870(m, n)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		g = l
		h = n
		i = F
		j = f
		k = 0
		goto a
	}
	aJ = bM
	goto V
q:
	H = F
	goto r
s:
	if H != 0 {
		bn = l
		bo = v
		bp = H
		bq = f
		goto O
	}
	bQ = m.G0
	aK = 16
	Z = bQ - aK
	m.G0 = Z
	aL = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aL
	bR = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	bS = Fn8557(m, bR)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + aK
	I = base.B2i32(bS != 0)
	goto t
u:
	if I != 0 {
		d = l
		c = v
		ah = I
		goto y
	}
	bU = m.G0
	aa = bU - 16
	m.G0 = aa
	aM = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aM
	bV = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	m.StepsLeft = b - 1
	aN = Fn8574(m, bV)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto W
	}
	J = 0
X:
	m.G0 = aa + 16
	if J&1 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bY = Fn7914(m, J)
	a = m.M
	b = m.StepsLeft
	aO = bY
Z:
	w = aO
	x = G + 12
	goto v
W:
	bW = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+32)))
	J = bX
	goto X
Y:
	aO = J<<8 | 14
	goto Z
w:
	aP = 0
	b0 = m.G1
	if b0 == 2 {
		goto aa
	}
	K = l
	ab = w
	ac = 1
	ad = x
	ae = 2001
	aQ = aP
ab:
	cb = m.G1
	if cb == 2 {
		goto ac
	}
	aR = aP
ad:
	ci = m.G1
	if ci == 0 {
		goto ae
	}
	af = aQ
af:
	ck = m.G1
	aS = 0
	if base.B2i32(ck == aS)|base.B2i32(aR == aS) != 0 {
		goto ag
	}
	aT = K
ah:
	cn = m.G1
	if cn == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = 1
	cx = m.G1
	if cx == aV {
		g = l
		h = w
		i = x
		j = f
		k = aV
		goto a
	}
	ag = aU
	goto x
aa:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 24
	b4 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(q)+20))
	K = b5
	ab = b6
	ac = b7
	ad = b8
	ae = b9
	aQ = ca
	goto ab
aj:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = af
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 24
	aU = 0
	goto c
ac:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aR = ch
	goto ad
ae:
	m.StepsLeft = b - 1
	cj = Fn4113(m)
	a = m.M
	b = m.StepsLeft
	af = cj
	goto af
ag:
	m.StepsLeft = b - 1
	cl = Fn3812(m, K, ab, ac, ad, ae, af)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto aj
	}
	aT = cl
	goto ah
ai:
	aU = aT
	goto c
z:
	m.StepsLeft = b - 1
	cA = Fn6397(m)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = d
		h = c
		i = ah
		j = f
		k = 2
		goto a
	}
	o = cA
	goto A
B:
	ai = 0
	cD = m.G1
	if cD == 2 {
		goto ak
	}
	N = d
	aj = 3121
	ak = ai
	al = ai
al:
	cM = m.G1
	cN = m.G1
	if cN == 2 {
		goto am
	}
	aW = ai
an:
	if base.B2i32(cM == 0)|base.B2i32(aW == 0) != 0 {
		goto ao
	}
	aY = N
ap:
	cW = m.G1
	if cW == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c6 = m.G1
	if c6 == 1 {
		g = d
		h = c
		i = o
		j = f
		k = 3
		goto a
	}
	y = aZ
	goto C
ak:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	cJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = cI
	aj = cJ
	ak = cK
	al = cL
	goto al
ar:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aX
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = al
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	aZ = 0
	goto d
am:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aW = cT
	goto an
ao:
	aX = 0
	m.StepsLeft = b - 1
	cU = Fn8606(m, N, aj, ak, al, 10, aX)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto ar
	}
	aY = cU
	goto ap
aq:
	aZ = aY
	goto d
D:
	a0 = base.B2i32(uint32(y>>1) < uint32(c))
	if uint32(y>>1) < uint32(c) {
		X = d
		aC = c
		aD = o
		aE = a0
		goto b
	}
	am = a0
	goto E
F:
	a1 = 0
	c9 = m.G1
	if c9 == 2 {
		goto as
	}
	P = c
	a3 = a1
at:
	dg = m.G1
	if dg == 2 {
		goto au
	}
	a4 = a1
av:
	dn = m.G1
	if dn == 0 {
		goto aw
	}
	an = a3
ax:
	dp = m.G1
	a5 = 0
	if base.B2i32(dp == a5)|base.B2i32(a4 == a5) != 0 {
		goto ay
	}
	a6 = P
az:
	ds = m.G1
	if ds == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dC = m.G1
	if dC == 1 {
		g = d
		h = c
		i = o
		j = am
		k = 4
		goto a
	}
	z = a8
	goto G
as:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(a2)))
	df = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	P = de
	a3 = df
	goto at
aB:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = P
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = an
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	a8 = 0
	goto e
au:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	a4 = dm
	goto av
aw:
	do = *(*int32)(unsafe.Add(a, _consts[36]))
	an = do
	goto ax
ay:
	m.StepsLeft = b - 1
	dq = Fn3032(m, an, P)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aB
	}
	a6 = dq
	goto az
aA:
	a8 = a6
	goto e
H:
	A = base.B2i32(o == 1) | base.B2i32(o < 0)
	goto I
J:
	a9 = 0
	dF = m.G1
	if dF == 2 {
		goto aC
	}
	ao = z
	ap = A
	aq = c
	ar = a9
aD:
	dO = m.G1
	dP = m.G1
	if dP == 2 {
		goto aE
	}
	ba = a9
aF:
	if base.B2i32(dO == 0)|base.B2i32(ba == 0) != 0 {
		goto aG
	}
	B = ar
aH:
	dY = m.G1
	if dY == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d8 = m.G1
	if d8 == 1 {
		g = d
		h = c
		i = A
		j = z
		k = 5
		goto a
	}
	S = bc
	goto K
aC:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 16
	dJ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(Q)))
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ao = dK
	ap = dL
	aq = dM
	ar = dN
	goto aD
aJ:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bb
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ao
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ar
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bc = 0
	goto f
aE:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ba = dV
	goto aF
aG:
	bb = 0
	m.StepsLeft = b - 1
	dW = Fn4432(m, bb, 20506, 16)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto aJ
	}
	B = dW
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = aq
	*(*int32)(unsafe.Add(a, uint32(B+8))) = ap
	*(*int32)(unsafe.Add(a, uint32(B+4))) = ao
	bc = B
	goto f
L:
	T = 0
	ea = m.G1
	if ea == 2 {
		goto aK
	}
	as = d
	U = 3169
	at = T
	V = 2002
	au = S
	bd = T
aL:
	el = m.G1
	if el == 2 {
		goto aM
	}
	av = T
aN:
	es = m.G1
	if es == 0 {
		goto aO
	}
	W = as
	ax = at
	C = bd
aP:
	eu = m.G1
	if W != 0 {
		goto aQ
	}
	be = 1
aR:
	ay = 0
	ev = m.G1
	if base.B2i32(ev == ay)|base.B2i32(av == ay) != 0 {
		goto aS
	}
	bf = ay
aT:
	if bf != 0 {
		goto aU
	}
	az = ax
aV:
	ey = m.G1
	if ey == 0 {
		goto aW
	}
	aA = W
	aB = U
aX:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(av == 1) != 0 {
		goto aY
	}
aZ:
	eC = m.G1
	if eC == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eM = m.G1
	if eM == 1 {
		g = d
		h = S
		i = A
		j = z
		k = 6
		goto a
	}
	goto M
aK:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 24
	ee = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(s)))
	eg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(s)+20))
	as = ef
	U = eg
	at = eh
	V = ei
	au = ej
	bd = ek
	goto aL
h:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = bm
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = C
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 24
	goto g
aM:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	av = er
	goto aN
aO:
	et = m.G0
	p = et - 32
	m.G0 = p
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = as
	W = base.B2i32(V == aw)
	ax = aw
	C = p
	goto aP
aQ:
	be = eu
	goto aR
aS:
	bf = be
	goto aT
aU:
	bg = 0
	m.StepsLeft = b - 1
	ew = Fn6382(m, V, au, bg, -1)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bj = W
		bk = U
		bl = ax
		bm = bg
		goto h
	}
	az = ew
	goto aV
aW:
	bh = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bh
	aA = C + 8
	aB = bh
	goto aX
aY:
	m.StepsLeft = b - 1
	eA = Fn8753(m, 4720, aA, az, aB)
	a = m.M
	b = m.StepsLeft
	bi = 1
	eB = m.G1
	if eB == bi {
		bj = aA
		bk = aB
		bl = az
		bm = bi
		goto h
	}
	goto aZ
a0:
	m.G0 = C + 32
	goto g
N:
	m.G0 = G + 16
	m.StepsLeft = b
	return X
P:
	eP = *(*int32)(unsafe.Add(a, _consts[16]))
	aF = eP
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3962(m, aF, 16864152, 0)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		g = aF
		h = bo
		i = bp
		j = bq
		k = 7
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	ab = *(*int32)(unsafe.Add(a, _consts[14]))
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
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if ae != 0 {
		G = c
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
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
	ah = Fn3771(m, c, i, r, s, c, B)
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
	al = *(*int32)(unsafe.Add(a, _consts[38]))
	k = al
	goto o
p:
	m.StepsLeft = b - 1
	Fn3962(m, k, 16830727, 0)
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
	aq = *(*int32)(unsafe.Add(a, _consts[38]))
	l = aq
	goto u
v:
	m.StepsLeft = b - 1
	Fn3962(m, l, 16830940, 0)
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
	av = *(*int32)(unsafe.Add(a, _consts[38]))
	n = av
	goto A
B:
	m.StepsLeft = b - 1
	Fn3962(m, n, 16830691, 0)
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
	aA = *(*int32)(unsafe.Add(a, _consts[38]))
	o = aA
	goto G
H:
	m.StepsLeft = b - 1
	Fn3962(m, o, 16965529, 0)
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
	aF = *(*int32)(unsafe.Add(a, _consts[38]))
	p = aF
	goto M
N:
	m.StepsLeft = b - 1
	Fn3962(m, p, 16830845, 0)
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
	aK = *(*int32)(unsafe.Add(a, _consts[38]))
	u = aK
	goto S
T:
	m.StepsLeft = b - 1
	Fn3962(m, u, 16830766, 0)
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
func Fn3873(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aU, aV, aW, aX, aY, v, aZ, a0, a1, a2, a3, c, e, F, ar int32
	var g, a4, a5, a6, a7, a8, a9, ba, f, bb, q, bc, G, H, w, bd int32
	var as, be, at, bf, bg, bh, au, I, bi, av, aw, V, J, h, bj, K int32
	var W, X, bk, ax, bl, bm, ay, bn, az, bo, x, aA, r, Y, bp, s int32
	var bq, br, bs, bt, bu, t, bv, bw, bx, by, bz, bA, d, aB, aC, L int32
	var Z, N, bB, bC, bD, bE, bF, bG, bH, aa, bI, ab, bJ, aD, aE, O int32
	var ac, bK, ad, ae, af, aF, bL, y, P, Q, R, S, bM, aG, bN, bO int32
	var ag, bP, ah, ai, aj, ak, al, bQ, bR, aH, bS, aI, T, bT, aJ, aK int32
	var aL, aM, aN, aO, bU, bV, bW, bX, bY, bZ, u, b0, b1, b2, aP, b3 int32
	var i, b4, U, b5, b6, b7, b8, z, A, B, C, b9, ca, cb, am, an int32
	var ao, ap, cc, cd, ce, aQ, aR, aS, aT, cf, cg, aq, ch, ci, cj, j int32
	var k, l, n, o, p, ck, cl, cm, cn, co, cp, D, cq, cr, cs int32
	E = 0
	aU = m.G1
	if aU == 2 {
		goto h
	}
	c = l0
	e = l1
	F = E
	ar = E
	g = E
i:
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	f = E
k:
	bb = m.G1
	if bb != 0 {
		goto l
	}
	q = base.B2i32(c == 0)
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	H = F
	w = q
o:
	bd = m.G1
	if w != 0 {
		goto p
	}
	as = 1
q:
	if as != 0 {
		goto r
	}
	I = H
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	V = I
	J = w
	h = g
u:
	bj = m.G1
	if bj == 0 {
		goto v
	}
	X = V
w:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	bm = m.G1
	if bm == 0 {
		goto z
	}
	ay = X
A:
	bn = m.G1
	if bn == 0 {
		goto B
	}
	r = ay
	Y = J
C:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	i = e
E:
	b4 = m.G1
	if b4 == 0 {
		goto F
	}
	U = Y
G:
	b5 = m.G1
	if b5 == 0 {
		goto H
	}
I:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
b:
	b8 = m.G1
	if b8 == 0 {
		goto K
	}
	z = i
	A = r
	B = U
	C = h
c:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	cb = m.G1
	if cb == 0 {
		goto N
	}
	am = z
	an = A
	ao = B
	ap = C
O:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	ce = m.G1
	if ce == 0 {
		goto R
	}
	aQ = am
	aR = an
	aS = ao
	aT = ap
S:
	cf = m.G1
	if cf == 0 {
		goto T
	}
	aq = c
U:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
W:
	cj = m.G1
	if cj == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = aZ
	e = a3
	F = a0
	ar = a1
	g = a2
	goto i
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = p
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
	m.StepsLeft = b
	return 0
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	f = ba
	goto k
l:
	q = ar
	goto m
n:
	if q != 0 {
		z = e
		A = F
		B = q
		C = g
		goto c
	}
	if c&3 != 0 {
		z = e
		A = F
		B = q
		C = g
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&2048 != 0 {
		z = e
		A = G
		B = q
		C = g
		goto c
	}
	H = G
	w = base.B2i32(G&16415 != 16389)
	goto o
p:
	as = bd
	goto q
r:
	be = m.G1
	at = 0
	if base.B2i32(be == at)|base.B2i32(f == at) != 0 {
		goto Y
	}
Z:
	bg = m.G1
	if bg != 0 {
		goto aa
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	au = bh
ab:
	I = au
	goto s
Y:
	m.StepsLeft = b - 1
	Fn7533(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = c
		k = e
		l = H
		n = w
		o = g
		p = 0
		goto a
	}
	goto Z
aa:
	au = H
	goto ab
t:
	if I&31 != 12 {
		am = e
		an = I
		ao = w
		ap = g
		goto O
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aw = av & -2
	V = aw
	J = aw
	h = av
	goto u
v:
	K = V
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 17960212 {
		ay = K
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if W != 0 {
		K = W
		goto ac
	}
	X = W
	goto w
x:
	m.StepsLeft = b - 1
	Fn3988(m, J, 17960212)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bl = m.G1
	if bl == ax {
		j = c
		k = e
		l = X
		n = J
		o = h
		p = ax
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	az = c + 20
	if h&1 == 0 {
		goto ad
	}
	x = az
ae:
	aA = base.B2i32(x == 0)
	if x == 0 {
		aQ = e
		aR = x
		aS = aA
		aT = h
		goto S
	}
	r = x
	Y = aA
	goto C
ad:
	bo = *(*int32)(unsafe.Add(a, uint32(az)))
	x = bo
	goto ae
D:
	s = 0
	bq = m.G1
	if bq == 2 {
		goto af
	}
	d = e
	aB = s
	aC = s
	L = s
	Z = s
	N = s
ag:
	bB = m.G1
	if bB == 2 {
		goto ah
	}
	aa = s
ai:
	bI = m.G1
	if bI != 0 {
		goto aj
	}
	ab = base.B2i32(d == 0)
ak:
	bJ = m.G1
	if bJ == 0 {
		goto al
	}
	O = ab
	ac = aC
am:
	bK = m.G1
	if bK == 0 {
		goto an
	}
	y = O
	P = ac
	Q = L
	R = Z
	S = N
ao:
	bM = m.G1
	aG = 0
	if base.B2i32(bM == aG)|base.B2i32(aa == aG) != 0 {
		goto ap
	}
	ag = P
aq:
	bP = m.G1
	if bP == 0 {
		goto ar
	}
as:
	ah = y
	ai = ag
	aj = Q
	ak = R
	al = S
e:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(aa == 1) != 0 {
		goto at
	}
	aI = d
au:
	T = aI
d:
	bT = m.G1
	if bT == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b3 = m.G1
	if b3 == 1 {
		j = c
		k = e
		l = r
		n = Y
		o = h
		p = 2
		goto a
	}
	i = aP
	goto E
af:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 24
	bu = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	by = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d = bv
	aB = bw
	aC = bA
	L = bx
	Z = by
	N = bz
	goto ag
g:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aO
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aN
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	aP = 0
	goto f
ah:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	aa = bH
	goto ai
aj:
	ab = aB
	goto ak
al:
	if ab != 0 {
		T = d
		goto d
	}
	if d&3 != 0 {
		T = d
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = aD & 2048
	if aE != 0 {
		T = d
		goto d
	}
	O = aD & 16789504
	ac = aE
	goto am
an:
	if O != 0 {
		ah = O
		ai = ac
		aj = L
		ak = Z
		al = N
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ae = d + 16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af <= ad {
		ah = ad
		ai = af
		aj = L
		ak = ae
		al = N
		goto e
	}
	aF = d + 20
	bL = *(*int32)(unsafe.Add(a, uint32(aF)))
	y = ad
	P = af
	Q = bL
	R = ae
	S = aF
	goto ao
ap:
	m.StepsLeft = b - 1
	bN = Fn4582(m, Q, y, 4, P)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		aJ = y
		aK = P
		aL = Q
		aM = R
		aN = S
		aO = 0
		goto g
	}
	ag = bN
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(R))) = y
	*(*int32)(unsafe.Add(a, uint32(S))) = ag
	goto as
at:
	m.StepsLeft = b - 1
	bR = Fn6046(m, d)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bS = m.G1
	if bS == aH {
		aJ = ah
		aK = ai
		aL = aj
		aM = ak
		aN = al
		aO = aH
		goto g
	}
	aI = bR
	goto au
av:
	aP = T
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	U = base.B2i32(i == 0)
	goto G
H:
	if U != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn4436(m, c, i)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		j = c
		k = i
		l = r
		n = U
		o = h
		p = 3
		goto a
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = -1
	m.StepsLeft = b
	return c
L:
	m.StepsLeft = b - 1
	Fn4072(m, c)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		j = c
		k = z
		l = A
		n = B
		o = C
		p = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16844624)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = c
		k = am
		l = an
		n = ao
		o = ap
		p = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cg = *(*int32)(unsafe.Add(a, _consts[16]))
	aq = cg
	goto U
V:
	m.StepsLeft = b - 1
	Fn3962(m, aq, 16844612, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		j = aq
		k = aQ
		l = aR
		n = aS
		o = aT
		p = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aw = base.B2i32(v == 17959472)
	if v == 17959472 {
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
	Fn3988(m, k, 17959472)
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
	bL = Fn6382(m, w, ac, aG, -1)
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
	aH = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = aH
	ai = x + 8
	aj = aH
	goto Z
aa:
	m.StepsLeft = b - 1
	bP = Fn8753(m, 4720, ai, ah, aj)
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
	Fn3989(m, p, 16823382)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[16]))
	aq = b7
	goto D
E:
	m.StepsLeft = b - 1
	Fn3962(m, aq, 16823345, 0)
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
func Fn3907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	P = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = P
	aG = *(*int32)(unsafe.Add(a, uint32(P+8)))
	m.StepsLeft = b - 1
	aH = Fn8556(m, aG)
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
	v = *(*int32)(unsafe.Add(a, _consts[14]))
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
	j = 16845135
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
	bn = Fn8822(m, j, E, F)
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
	Fn4091(m, H)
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
	bE = Fn8745(m, w, k, s, r, q, J, J, J)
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
func Fn3937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, as, at, au, av, aw, h, ax, ay, az, aA, aB, aC, c, d, Z int32
	var n, aa, o, aD, aE, aF, aG, aH, aI, aJ, i, aK, aL, L, j, e int32
	var aM, aN, ab, ac, N, y, z, aO, A, O, P, aP, ad, aQ, aR, ae int32
	var aS, af, aT, Q, aU, ag, ah, p, f, R, k, aV, S, aW, aX, T int32
	var aY, q, aZ, a0, B, a1, ai, a2, a3, a4, a5, a6, C, a7, a8, a9 int32
	var ba, D, U, V, W, bb, bc, bd, be, bf, bg, bh, bi, aj, ak, bj int32
	var bk, al, bl, bm, bn, bo, bp, bq, br, E, bs, bt, bu, am, bv, g int32
	var bw, F, bx, by, bz, bA, X, bB, an, ao, ap, aq, Y, ar, bC, r int32
	var G, H, I, J, bD, bE, bF, s, t, u, v, w, x, bG, bH, bI int32
	var bJ, bK, bL, l, bM, bN, bO int32
	K = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	c = l0
	d = l1
	Z = l2
	n = l3
	aa = K
	o = K
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	i = K
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	j = Z
	e = aa
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	N = j
	y = n
	z = o
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	P = N
n:
	aP = m.G1
	ad = 0
	if base.B2i32(aP == ad)|base.B2i32(i == ad) != 0 {
		goto o
	}
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	ae = P
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	p = c
	f = ae
	R = y
	k = z
t:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	T = R
v:
	aY = m.G1
	if aY != 0 {
		goto w
	}
	q = T & -3
x:
	aZ = m.G1
	if aZ == 0 {
		goto y
	}
	B = p
z:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	g = B
B:
	bw = m.G1
	if bw == 0 {
		goto C
	}
	F = f
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
F:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
b:
	bA = m.G1
	if bA == 0 {
		goto H
	}
	ao = g
	ap = F
I:
	aq = ao
	Y = d
	ar = ap
J:
	bC = m.G1
	if bC == 0 {
		goto K
	}
	r = aq
	G = Y
	H = ar
	I = q
	J = k
c:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
M:
	bF = m.G1
	if bF == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 24
	aw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = ax
	d = aC
	Z = ay
	n = az
	aa = aA
	o = aB
	goto f
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = x
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = w
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 24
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
	i = aJ
	goto h
i:
	aL = m.G0
	L = aL - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c
	j = base.B2i32(c == 0)
	e = L
	goto j
k:
	if j != 0 {
		r = c
		G = d
		H = j
		I = n
		J = o
		goto c
	}
	if c&3 != 0 {
		r = c
		G = d
		H = j
		I = n
		J = o
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN&31 != 12 {
		r = c
		G = d
		H = j
		I = n
		J = o
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = ab & -2
	N = ac
	y = ac
	z = ab
	goto l
m:
	A = N
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17959768 {
		ae = A
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if O != 0 {
		A = O
		goto O
	}
	P = O
	goto n
o:
	m.StepsLeft = b - 1
	Fn3988(m, y, 17959768)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		s = c
		t = d
		u = P
		v = y
		w = z
		x = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	af = c + 20
	if z&1 == 0 {
		goto P
	}
	Q = af
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	ag = d + 8
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	p = Q
	f = ag
	R = ah
	k = aU
	goto t
P:
	aT = *(*int32)(unsafe.Add(a, uint32(af)))
	Q = aT
	goto Q
u:
	S = 1
	m.StepsLeft = b - 1
	aW = Fn8594(m, k, 141, S, e)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == S {
		s = p
		t = d
		u = f
		v = R
		w = k
		x = S
		goto a
	}
	T = aW
	goto v
w:
	q = T
	goto x
y:
	if q != 0 {
		a0 = *(*int32)(unsafe.Add(a, uint32(p)))
		B = a0
		goto z
	}
	aq = p
	Y = 0
	ar = f
	goto J
A:
	ai = 2
	a2 = m.G1
	if a2 == ai {
		goto R
	}
	D = B
	U = 1
	V = f
	W = ai
S:
	bb = m.G1
	bc = m.G1
	if bc == 2 {
		goto T
	}
	aj = 0
U:
	if base.B2i32(bb == 0)|base.B2i32(aj == 0) != 0 {
		goto V
	}
	al = D
W:
	bl = m.G1
	if bl == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bv = m.G1
	if bv == 1 {
		s = B
		t = d
		u = f
		v = q
		w = k
		x = 2
		goto a
	}
	g = am
	goto B
R:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = a7
	U = a8
	V = a9
	W = ba
	goto S
Y:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ak
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = W
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	am = 0
	goto d
T:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	aj = bi
	goto U
V:
	ak = 0
	m.StepsLeft = b - 1
	bj = Fn6390(m, D, U, V, W, ak)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto Y
	}
	al = bj
	goto W
X:
	am = al
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	F = base.B2i32(g == 0)
	goto D
E:
	if F != 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn4436(m, d, g)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		s = g
		t = d
		u = F
		v = q
		w = k
		x = 3
		goto a
	}
	goto b
H:
	X = d + 12
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	an = bB & -3
	*(*int32)(unsafe.Add(a, uint32(X))) = an
	ao = X
	ap = an
	goto I
K:
	m.G0 = e + 16
	m.StepsLeft = b
	return Y
L:
	m.StepsLeft = b - 1
	Fn3989(m, r, 16778286)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		s = r
		t = G
		u = H
		v = I
		w = J
		x = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aq, ar, as, at, au, g, av, aw, ax, ay, az, aA, c, h, aa int32
	var l, n, ab, aB, aC, aD, aE, aF, aG, aH, i, aI, aJ, K, j, d int32
	var aK, aL, ac, ad, L, x, y, aM, z, N, O, aN, ae, aO, aP, af int32
	var aQ, ag, aR, P, aS, ah, aT, o, p, e, A, aU, Q, aV, aW, R int32
	var aX, q, aY, aZ, B, a0, ai, a1, a2, a3, a4, a5, C, a6, a7, a8 int32
	var a9, D, S, T, U, ba, bb, bc, bd, be, bf, bg, bh, aj, ak, bi int32
	var bj, al, bk, bl, bm, bn, bo, bp, bq, E, br, bs, bt, am, bu, f int32
	var bv, F, bw, V, W, bx, by, X, bz, Y, bA, an, ao, ap, Z, bB int32
	var r, G, H, I, bC, bD, bE, s, t, u, v, w, bF, bG, bH, bI int32
	var bJ, bK, k, bL, bM, bN int32
	J = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	c = l0
	h = l1
	aa = l2
	l = l3
	n = J
	ab = J
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	i = J
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	j = aa
	d = ab
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	L = j
	x = l
	y = n
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	O = L
n:
	aN = m.G1
	ae = 0
	if base.B2i32(aN == ae)|base.B2i32(i == ae) != 0 {
		goto o
	}
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	af = O
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
	o = c
	p = af
	e = x
	A = y
t:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	R = A
v:
	aX = m.G1
	if aX != 0 {
		goto w
	}
	q = R & -3
x:
	aY = m.G1
	if aY == 0 {
		goto y
	}
	B = o
z:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	f = B
B:
	bv = m.G1
	if bv == 0 {
		goto C
	}
	F = p
D:
	bw = m.G1
	if bw == 0 {
		goto E
	}
	W = F
F:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	X = W
c:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	an = f
	ao = X
J:
	ap = an
	Z = ao
K:
	bB = m.G1
	if bB == 0 {
		goto L
	}
	r = ap
	G = Z
	H = e
	I = q
b:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	bE = m.G1
	if bE == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = av
	h = aA
	aa = aw
	l = ax
	n = ay
	ab = az
	goto f
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = w
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 24
	m.StepsLeft = b
	return 0
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	i = aH
	goto h
i:
	aJ = m.G0
	K = aJ - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	j = base.B2i32(c == 0)
	d = K
	goto j
k:
	if j != 0 {
		r = c
		G = j
		H = l
		I = n
		goto b
	}
	if c&3 != 0 {
		r = c
		G = j
		H = l
		I = n
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL&31 != 12 {
		r = c
		G = j
		H = l
		I = n
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = ac & -2
	L = ad
	x = ad
	y = ac
	goto l
m:
	z = L
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17959768 {
		af = z
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if N != 0 {
		z = N
		goto P
	}
	O = N
	goto n
o:
	m.StepsLeft = b - 1
	Fn3988(m, x, 17959768)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		s = c
		t = O
		u = x
		v = y
		w = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ag = c + 20
	if y&1 == 0 {
		goto Q
	}
	P = ag
R:
	aS = *(*int32)(unsafe.Add(a, uint32(P+4)))
	ah = h + 8
	aT = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	o = P
	p = 0
	e = ah
	A = aS
	goto t
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	P = aR
	goto R
u:
	Q = 1
	m.StepsLeft = b - 1
	aV = Fn8594(m, A, 141, Q, d)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == Q {
		s = o
		t = p
		u = e
		v = A
		w = Q
		goto a
	}
	R = aV
	goto v
w:
	q = R
	goto x
y:
	if q != 0 {
		ap = o
		Z = p
		goto K
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	B = aZ
	goto z
A:
	ai = 2
	a1 = m.G1
	if a1 == ai {
		goto S
	}
	D = B
	S = 1
	T = e
	U = ai
T:
	ba = m.G1
	bb = m.G1
	if bb == 2 {
		goto U
	}
	aj = 0
V:
	if base.B2i32(ba == 0)|base.B2i32(aj == 0) != 0 {
		goto W
	}
	al = D
X:
	bk = m.G1
	if bk == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		s = B
		t = p
		u = e
		v = q
		w = 2
		goto a
	}
	f = am
	goto B
S:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = a6
	S = a7
	T = a8
	U = a9
	goto T
Z:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = U
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	am = 0
	goto d
U:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	aj = bh
	goto V
W:
	ak = 0
	m.StepsLeft = b - 1
	bi = Fn6390(m, D, S, T, U, ak)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto Z
	}
	al = bi
	goto X
Y:
	am = al
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	F = base.B2i32(f == 0)
	goto D
E:
	if F != 0 {
		X = F
		goto c
	}
	V = f & 3
	if V != 0 {
		X = V
		goto c
	}
	W = V
	goto F
G:
	m.StepsLeft = b - 1
	Fn4436(m, h, f)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		s = f
		t = W
		u = e
		v = q
		w = 3
		goto a
	}
	goto H
I:
	Y = h + 12
	bA = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bA & -3
	an = Y
	ao = h
	goto J
L:
	m.G0 = d + 16
	m.StepsLeft = b
	return Z
M:
	m.StepsLeft = b - 1
	Fn3989(m, r, 16778286)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		s = r
		t = G
		u = H
		v = I
		w = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aB, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK, aL, aM, c, t int32
	var d, e, u, ac, v, aN, aO, aP, aQ, aR, aS, aT, i, aU, l, aV int32
	var aW, ad, ae, O, C, f, aX, D, P, Q, aY, af, aZ, a0, ag, a1 int32
	var ah, a2, R, ai, a3, a4, aj, E, S, ak, al, a5, w, a6, T, x int32
	var U, n, a7, a8, a9, am, ba, an, y, bb, g, bc, ao, bd, ap, be int32
	var aq, ar, F, V, bf, bg, bh, W, G, bi, X, bj, bk, bl, bm, bn int32
	var Y, bo, bp, bq, z, as, at, br, bs, bt, bu, bv, bw, bx, au, by int32
	var av, bz, H, I, bA, aw, Z, bB, bC, j, bD, aa, ax, bE, ay, az int32
	var bF, bG, bH, bI, bJ, bK, ab, bL, bM, bN, aA, bO, J, bP, bQ, bR int32
	var A, K, L, N, bS, bT, bU, o, p, q, r, s, bV, bW, bX, bY int32
	var bZ, b0, k, b1, b2, b3 int32
	B = 0
	aB = m.G1
	if aB == 2 {
		goto e
	}
	c = l0
	t = l1
	d = l2
	e = l3
	u = B
	ac = B
	v = B
f:
	aN = m.G1
	if aN == 2 {
		goto g
	}
	i = B
h:
	aU = m.G1
	if aU != 0 {
		goto i
	}
	l = base.B2i32(c == 0)
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	O = u
	C = l
	f = v
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	Q = O
n:
	aY = m.G1
	af = 0
	if base.B2i32(aY == af)|base.B2i32(i == af) != 0 {
		goto o
	}
p:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
	ag = Q
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	x = c
	U = ag
	n = C
t:
	a7 = m.G1
	if a7|n == 0 {
		y = x >> 1
		goto u
	}
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	an = x
w:
	y = an
u:
	bb = m.G1
	if bb != 0 {
		goto x
	}
	g = y - 1
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	F = y
	V = n
A:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
C:
	bh = m.G1
	if bh == 0 {
		goto D
	}
	W = F
	G = V
E:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
	J = W
G:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
I:
	bR = m.G1
	if bR == 0 {
		goto J
	}
	A = J
	K = g
	L = G
	N = f
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 5) != 0 {
		goto K
	}
L:
	bU = m.G1
	if bU == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 28
	aF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aG
	t = aM
	d = aH
	e = aI
	u = aJ
	ac = aK
	v = aL
	goto f
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = s
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = r
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 28
	m.StepsLeft = b
	return 0
g:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	i = aT
	goto h
i:
	l = ac
	goto j
k:
	if l != 0 {
		A = c
		K = u
		L = l
		N = v
		goto b
	}
	if c&3 != 0 {
		A = c
		K = u
		L = l
		N = v
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW&31 != 12 {
		A = c
		K = u
		L = l
		N = v
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ae = ad & -2
	O = ae
	C = ae
	f = ad
	goto l
m:
	D = O
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17959768 {
		ag = D
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if P != 0 {
		D = P
		goto N
	}
	Q = P
	goto n
o:
	m.StepsLeft = b - 1
	Fn3988(m, C, 17959768)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		o = c
		p = Q
		q = C
		r = f
		s = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ah = c + 20
	if f&1 == 0 {
		goto O
	}
	R = ah
P:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai&8192 != 0 {
		goto Q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aj = a3
	E = a4
R:
	S = 2
	if E == 0 {
		w = S
		goto c
	}
	if e < 0 {
		goto S
	}
	if E <= e {
		w = S
		goto c
	}
	al = e
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+al<<2)))
	w = a5
c:
	if w == 2 {
		goto U
	}
	T = w
V:
	x = T
	U = R
	n = base.B2i32(T&1 == 0)
	goto t
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	R = a2
	goto P
Q:
	aj = d + 12
	E = int32(uint32(ai)>>15) & 127
	goto R
S:
	ak = E + e
	if 0 <= ak {
		al = ak
		goto T
	}
	w = S
	goto c
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	T = a6
	goto V
v:
	m.StepsLeft = b - 1
	a9 = Fn5870(m, x)
	a = m.M
	b = m.StepsLeft
	am = 1
	ba = m.G1
	if ba == am {
		o = x
		p = U
		q = n
		r = f
		s = am
		goto a
	}
	an = a9
	goto w
x:
	g = U
	goto y
z:
	if g == 0 {
		goto W
	}
	be = base.B2i32(y+1073741823 < 0)
	if y+1073741823 < 0 {
		W = be
		G = n
		goto E
	}
	aq = n
X:
	ar = 1
	F = g<<(uint(ar)%32) | ar
	V = aq
	goto A
W:
	ao = t + 12
	bd = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bd | 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	aq = ap
	goto X
B:
	m.StepsLeft = b - 1
	Fn3044(m, d, e, F)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		o = F
		p = g
		q = V
		r = f
		s = 2
		goto a
	}
	goto C
D:
	m.StepsLeft = b
	return t
F:
	X = 0
	bj = m.G1
	if bj == 2 {
		goto Y
	}
	z = g
	as = X
	at = X
Z:
	br = m.G1
	if br == 2 {
		goto aa
	}
	au = X
ab:
	by = m.G1
	if by == 0 {
		goto ac
	}
	H = as
	I = at
ad:
	bA = m.G1
	aw = 0
	if base.B2i32(bA == aw)|base.B2i32(au == aw) != 0 {
		goto ae
	}
	j = H
af:
	bD = m.G1
	if bD == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bO = m.G1
	if bO == 1 {
		o = W
		p = g
		q = G
		r = f
		s = 3
		goto a
	}
	J = aA
	goto G
Y:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 12
	bn = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(Y)))
	bp = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	z = bo
	as = bp
	at = bq
	goto Z
ah:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = z
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = I
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 12
	aA = 0
	goto d
aa:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	au = bx
	goto ab
ac:
	av = z >> 31
	bz = *(*int32)(unsafe.Add(a, _consts[26]))
	H = bz
	I = av ^ z - av
	goto ad
ae:
	Z = 1
	m.StepsLeft = b - 1
	bB = Fn3221(m, H, Z, Z)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == Z {
		goto ah
	}
	j = bB
	goto af
ag:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa&16384 != 0 {
		goto ai
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = I
	ay = aa
	az = 1
aj:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = az
	if z < 0 {
		goto ak
	}
al:
	aA = j
	goto d
ai:
	ax = aa&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	ay = ax
	az = I
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(j))) = ay & -8193
	goto al
H:
	m.StepsLeft = b - 1
	Fn3044(m, d, e, J)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		o = J
		p = g
		q = G
		r = f
		s = 4
		goto a
	}
	goto I
J:
	m.StepsLeft = b
	return t
K:
	m.StepsLeft = b - 1
	Fn3989(m, A, 16778286)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		o = A
		p = K
		q = L
		r = N
		s = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4107(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aQ, aR, aS, aT, aU, s, aV, aW, aX, aY, aZ, e, p, am, t int32
	var q, a0, a1, a2, a3, a4, a5, a6, f, a7, u, a8, z, an, A, R int32
	var a9, ao, ap, ba, bb, bc, bd, be, bf, bg, h, bh, bi, bj, bk, bl int32
	var bm, bn, aq, bo, ar, bp, bq, br, as, bs, bt, at, au, bu, bv, bw int32
	var bx, by, bz, av, bA, bB, bC, bD, bE, aw, bF, o, bG, ax, bH, B int32
	var S, bI, ay, bJ, bK, bL, bM, bN, T, bO, bP, bQ, U, V, az, bR int32
	var bS, bT, bU, bV, bW, bX, W, bY, bZ, v, b0, C, D, b1, aA, b2 int32
	var b3, aB, b4, E, b5, X, b6, b7, aC, b8, aD, aE, b9, ca, cb, cc int32
	var cd, ce, Y, cf, cg, ch, aF, aG, ci, Z, cj, F, aa, ab, ck, cl int32
	var cm, c, G, H, cn, co, I, w, g, cp, cq, cr, cs, ct, cu, J int32
	var cv, cw, cx, cy, K, ac, ad, ae, cz, cA, cB, cC, cD, cE, cF, cG int32
	var aH, aI, cH, cI, aJ, cJ, cK, cL, cM, cN, cO, cP, L, cQ, cR, cS int32
	var aK, cT, d, cU, cV, N, cW, cX, cY, r, cZ, c0, c1, O, c2, c3 int32
	var af, P, ag, ah, c4, aL, ai, aj, ak, c5, c6, Q, c7, c8, c9, aM int32
	var aN, aO, aP, da, db, al, dc, dd, de, i, j, k, l, n, df, dg int32
	var dh, di, dj, dk, x, dl, dm, dn int32
	y = 0
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	e = l0
	p = l1
	am = y
	t = y
	q = y
j:
	a0 = m.G1
	if a0 == 2 {
		goto k
	}
	f = y
l:
	a7 = m.G1
	if a7 != 0 {
		goto m
	}
	u = 2
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	A = u
	R = t
p:
	a9 = m.G1
	ao = 0
	if base.B2i32(a9 == ao)|base.B2i32(f == ao) != 0 {
		goto q
	}
	o = A
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	B = e
	S = R
t:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	Z = B
v:
	cj = m.G1
	if cj == 0 {
		goto w
	}
	F = Z
	aa = o
	ab = S
x:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	c = F
	G = aa
	H = ab
b:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	I = G
	w = H
	g = q
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	d = I
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	N = w
G:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	r = N
I:
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	O = c
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	af = O
	P = d
	ag = r
	ah = g
c:
	c4 = m.G1
	if c4 == 0 {
		goto N
	}
	aL = af
	ai = P
	aj = ag
	ak = ah
O:
	c5 = m.G1
	if c5 == 0 {
		goto P
	}
	Q = aL
Q:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
S:
	c9 = m.G1
	if c9 == 0 {
		goto T
	}
	aM = Q
	aN = ai
	aO = aj
	aP = ak
U:
	da = m.G1
	if da == 0 {
		goto V
	}
	al = aM
W:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
Y:
	de = m.G1
	if de == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = aV
	p = aZ
	am = aW
	t = aX
	q = aY
	goto j
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = n
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	m.StepsLeft = b
	return 0
k:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	f = a6
	goto l
m:
	u = am
	goto n
o:
	switch e {
	case 0:
		af = e
		P = u
		ag = t
		ah = q
		goto c
	case 1:
	case 2, 3:
		c = e
		G = u
		H = t
		goto b
	default:
		F = e
		aa = u
		ab = t
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	an = base.B2i32(z == 2)
	if z == 2 {
		c = e
		G = z
		H = an
		goto b
	}
	A = z
	R = an
	goto p
q:
	ap = 0
	ba = m.G1
	if ba == 2 {
		goto aa
	}
	h = A
ab:
	bh = m.G1
	if bh == 2 {
		goto ac
	}
	aq = ap
ad:
	bo = m.G1
	if bo != 0 {
		goto ae
	}
	ar = base.B2i32(h == 0)
af:
	bp = m.G1
	if bp == 0 {
		goto ag
	}
ah:
	br = m.G1
	as = 0
	if base.B2i32(br == as)|base.B2i32(aq == as) != 0 {
		goto ai
	}
	at = h
aj:
	au = at
ak:
	bu = m.G1
	if bu == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bF = m.G1
	if bF == 1 {
		i = e
		j = A
		k = R
		l = q
		n = 0
		goto a
	}
	o = aw
	goto r
aa:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	h = bg
	goto ab
am:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	av = 4
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + av
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = h
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + av
	aw = 0
	goto d
ac:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	aq = bn
	goto ad
ae:
	ar = ap
	goto af
ag:
	if ar != 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if bq&31 == 5 {
		au = h
		goto ak
	}
e:
	goto ah
ai:
	m.StepsLeft = b - 1
	bs = Fn6065(m, h, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto am
	}
	at = bs
	goto aj
al:
	aw = au
	goto d
s:
	ax = base.B2i32(o == 2)
	if o == 2 {
		c = e
		G = o
		H = ax
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, _consts[41]))
	B = bH
	S = ax
	goto t
u:
	ay = 0
	bJ = m.G1
	if bJ == 2 {
		goto an
	}
	U = B
	V = o
	az = ay
ao:
	bR = m.G1
	if bR == 2 {
		goto ap
	}
	W = ay
aq:
	bY = m.G1
	if bY == 0 {
		goto ar
	}
	C = V
	D = az
as:
	b1 = m.G1
	aA = 0
	if base.B2i32(b1 == aA)|base.B2i32(W == aA) != 0 {
		goto at
	}
	aB = C
au:
	b4 = m.G1
	if b4 != 0 {
		goto av
	}
	E = D + 8
aw:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(W == 1) != 0 {
		goto ax
	}
	aC = E
ay:
	b8 = m.G1
	if b8 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = 1
	ci = m.G1
	if ci == aG {
		i = B
		j = o
		k = S
		l = q
		n = aG
		goto a
	}
	Z = aF
	goto v
an:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	bP = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = bO
	V = bQ
	az = bP
	goto ao
g:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aE
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = D
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	aF = 0
	goto f
ap:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	W = bX
	goto aq
ar:
	bZ = m.G0
	v = bZ - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = V
	b0 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b0
	C = v + 8
	D = v
	goto as
at:
	m.StepsLeft = b - 1
	b2 = Fn7575(m, C)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		aD = C
		aE = 0
		goto g
	}
	aB = b2
	goto au
av:
	E = aB
	goto aw
ax:
	X = 1
	m.StepsLeft = b - 1
	b6 = Fn6056(m, X, E, U)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == X {
		aD = E
		aE = X
		goto g
	}
	aC = b6
	goto ay
az:
	m.G0 = D + 16
	aF = aC
	goto f
w:
	m.StepsLeft = b
	return Z
y:
	m.StepsLeft = b - 1
	Fn8570(m, F, 0, 3)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		i = F
		j = aa
		k = ab
		l = q
		n = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	I = co
	w = base.B2i32(c != 1)
	g = p + 4
	goto C
D:
	cq = m.G1
	if cq == 2 {
		goto aA
	}
	K = I
	ac = 3617
	ad = w
	ae = g
aB:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto aC
	}
	aH = 0
aD:
	if base.B2i32(cz == 0)|base.B2i32(aH == 0) != 0 {
		goto aE
	}
	aJ = K
aF:
	cJ = m.G1
	if cJ == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cT = m.G1
	if cT == 1 {
		i = c
		j = I
		k = w
		l = g
		n = 3
		goto a
	}
	d = aK
	goto E
aA:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(J)))
	cw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cv
	ac = cw
	ad = cx
	ae = cy
	goto aB
aH:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aI
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ae
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	aK = 0
	goto h
aC:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aH = cG
	goto aD
aE:
	aI = 0
	m.StepsLeft = b - 1
	cH = Fn8606(m, K, ac, ad, ae, 10, aI)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aH
	}
	aJ = cH
	goto aF
aG:
	aK = aJ
	goto h
F:
	if d == 10 {
		aL = c
		ai = d
		aj = w
		ak = g
		goto O
	}
	cV = *(*int32)(unsafe.Add(a, _consts[42]))
	N = cV
	goto G
H:
	m.StepsLeft = b - 1
	cX = Fn6044(m, d, N)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		i = c
		j = d
		k = N
		l = g
		n = 4
		goto a
	}
	r = cX
	goto I
J:
	if r == 0 {
		aM = c
		aN = d
		aO = r
		aP = g
		goto U
	}
	c0 = base.B2i32(c != 3)
	if c != 3 {
		af = c0
		P = d
		ag = r
		ah = g
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	O = c1
	goto K
L:
	m.StepsLeft = b - 1
	Fn4108(m, d, O)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		i = O
		j = d
		k = r
		l = g
		n = 5
		goto a
	}
	goto M
N:
	m.StepsLeft = b
	return P
P:
	c6 = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = c6
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3962(m, Q, 16897065, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = Q
		j = ai
		k = aj
		l = ak
		n = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	al = db
	goto W
X:
	m.StepsLeft = b - 1
	Fn3962(m, al, 16897097, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		i = al
		j = aN
		k = aO
		l = aP
		n = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4180(m *base.Module, l0 int32) int32 {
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
	if w == 17961296 {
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
	Fn3988(m, d, 17961296)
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
	y = 16941175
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
	ce = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = ce
	goto al
am:
	aS = 0
	m.StepsLeft = b - 1
	cg = Fn7521(m, ac, y, ab, aS)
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
	cO = Fn6025(m, ae)
	a = m.M
	b = m.StepsLeft
	C = cO
	D = 2
	ah = ag
	E = ag + 15
	goto av
aw:
	m.StepsLeft = b - 1
	cQ = Fn8399(m, C, E, 4621)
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
	cV = Fn7529(m, F)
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
	dt = Fn6063(m, h, 5, 16860276, 3377)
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
	dx = Fn7602(m, ak, J)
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
	dL = Fn7534(m, e, 16944122, bg)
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
	ea = Fn6063(m, i, 5, 16860276, 3377)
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
	ee = Fn7602(m, as, N)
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
	es = Fn7534(m, e, 16940310, bq)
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
	eN = Fn8618(m, Q, aA, aB, aC, bt)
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
	Fn3989(m, s, 16825512)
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
func Fn4216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cv = *(*int32)(unsafe.Add(a, _consts[43]))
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
	cy = Fn7908(m, 16856143, 7)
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
	*(*int32)(unsafe.Add(a, _consts[43])) = ai
	goto aG
ar:
	a0 = 0
	m.StepsLeft = b - 1
	cC = Fn8732(m, f, w, a0, a0, f)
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
	cG = Fn7575(m, J)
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
	cL = Fn4252(m, K)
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
	di = Fn7583(m, Q, aq)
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
	dw = *(*int32)(unsafe.Add(a, _consts[44]))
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
	dQ = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	au = Fn3056(m, dQ, at)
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
	Fn3982(m, 16795082, x)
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
	d6 = Fn3571(m, n, U)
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
	es = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	et = Fn4548(m, 24)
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
	ew = Fn4432(m, z, 8199, 24)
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
	bv = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bv
	aa = bv
	goto bi
bj:
	m.StepsLeft = b - 1
	eB = Fn4431(m, aa, Z, 7, 24)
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
	eF = Fn4506(m, 0, 4)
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
	eW = Fn4249(m, C, s, c, d)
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
	Fn3982(m, 16904625, F)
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
	fm = Fn4096(m)
	a = m.M
	b = m.StepsLeft
	aK = fm
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn4111(m, aK, E)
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
	fD = *(*int32)(unsafe.Add(a, _consts[16]))
	ab = fD
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3962(m, ab, 16897752, 0)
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
	Fn4421(m)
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
func Fn4217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cf = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	cg = Fn4548(m, 24)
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
	cj = Fn4432(m, u, 8199, 24)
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
	aU = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aU
	Q = aU
	goto aa
ab:
	m.StepsLeft = b - 1
	co = Fn4431(m, Q, P, 7, 24)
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
	cs = Fn4506(m, 0, 4)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[43]))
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
	c7 = Fn7908(m, 16856143, 7)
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
	*(*int32)(unsafe.Add(a, _consts[43])) = aw
	goto aQ
aB:
	bb = 0
	m.StepsLeft = b - 1
	db = Fn8732(m, e, z, bb, bb, e)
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
	df = Fn7575(m, V)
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
	dk = Fn4252(m, W)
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
	dA = Fn4249(m, k, aa, ab, ac)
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
	Fn3982(m, 16904625, B)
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
	d0 = Fn4096(m)
	a = m.M
	b = m.StepsLeft
	aF = d0
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4111(m, aF, A)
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
	Fn4421(m)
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
func Fn4244(m *base.Module, l0 int32) int32 {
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
	a0 = Fn8061(m, 2304, v, -1, ah, 4)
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
	bg = Fn7536(m, i, j, u)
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
	bs = Fn8061(m, 2304, F, -1, 0, 4)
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
func Fn4349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bI = Fn5895(m, z, at)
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
	ce = Fn5895(m, B, aA)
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
	Fn7533(m, e)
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
	Fn4072(m, e)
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
		dl = *(*int32)(unsafe.Add(a, _consts[46]))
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
	Fn3962(m, E, 16848051, aU)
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
	Fn8057(m)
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
	ds = *(*int32)(unsafe.Add(a, _consts[46]))
	W = ds
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn3962(m, W, 17962768, 0)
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
	dM = Fn8061(m, 2490, H, -1, 0, a1)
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
	dQ = *(*int32)(unsafe.Add(a, _consts[47]))
	ab = dQ
	J = dP
	goto P
Q:
	dS = m.G1
	if dS == 2 {
		goto aX
	}
	K = 16836833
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
	d8 = Fn4068(m, K, ad, ae)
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
	Fn4091(m, ag)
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
func Fn4702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a9, ba, bb, bc, bd, d, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, c, v, w, T, aw, ax, o, p, q, r, bo, bp, bq, br, bs int32
	var bt, bu, x, bv, ay, i, k, bw, y, az, aA, aB, l, aC, U, f int32
	var aD, z, j, bx, aE, by, A, h, bz, bA, bB, s, B, bC, aF, bD int32
	var bE, C, bF, D, aG, V, bG, W, aH, X, aI, aJ, Y, aK, aL, aM int32
	var aN, E, n, Z, F, bH, aO, G, aP, aQ, aR, aS, bI, aa, ab, ac int32
	var ad, ae, af, ag, bJ, H, bK, aT, bL, bM, bN, bO, bP, I, bQ, bR int32
	var bS, bT, ah, ai, J, aU, bU, bV, bW, bX, bY, bZ, b0, aV, b1, b2 int32
	var t, aj, ak, b3, aW, al, b4, b5, aX, b6, b7, b8, b9, ca, cb, cc int32
	var K, cd, ce, cf, aY, aZ, cg, a0, L, u, N, O, P, Q, R, S int32
	var ch, a1, a2, a3, a4, a5, a6, a7, a8, ci, cj, am, ck, cl, cm, an int32
	var ao, ap, aq, ar, as, at, au, av, cn, co, cp, cq, cr, cs, e, ct int32
	var cu, cv int32
	g = 0
	a9 = m.G1
	if a9 == 2 {
		goto e
	}
	c = l0
	v = l1
	w = l2
	T = g
	aw = g
	ax = g
	o = g
	p = g
	q = g
	r = g
f:
	bo = m.G1
	if bo == 2 {
		goto g
	}
	x = g
h:
	bv = m.G1
	if bv == 0 {
		goto i
	}
	i = aw
	k = ax
j:
	bw = m.G1
	if bw == 0 {
		goto k
	}
	az = T
	aA = k
	aB = q
	l = r
l:
	aC = az
	U = i
	f = aA
	aD = o
	z = p
	j = aB
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = m.G1
	if bx == 0 {
		goto n
	}
	A = aC
	h = aD
o:
	bz = m.G1
	if bz == 0 {
		goto p
	}
	s = A
	B = U
q:
	bC = m.G1
	aF = 0
	if base.B2i32(bC == aF)|base.B2i32(x == aF) != 0 {
		goto r
	}
	C = z
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	aK = s
	aL = B
	aM = h
	aN = C
u:
	E = aK
	n = aL
	Z = aM
	F = aN
c:
	bH = m.G1
	if bH == 0 {
		goto v
	}
	aQ = f
	aR = Z
	aS = j
w:
	bI = m.G1
	if bI == 0 {
		goto x
	}
	aa = E
	ab = n
	ac = aQ
	ad = aR
	ae = F
	af = aS
	ag = l
y:
	bJ = m.G1
	if bJ != 0 {
		goto z
	}
	H = c + 16
A:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(x == 1) != 0 {
		goto B
	}
	a0 = aa
C:
	L = H
	u = a0
	N = ab
	O = ac
	P = ad
	Q = ae
	R = af
	S = ag
a:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	a1 = L
	a2 = u
	a3 = N
	a4 = O
	a5 = P
	a6 = Q
	a7 = R
	a8 = S
E:
	ci = m.G1
	if ci == 0 {
		goto F
	}
	am = a1
G:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(x == 2) != 0 {
		goto H
	}
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 40
	bd = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = be
	v = bn
	w = bf
	T = bh
	aw = bg
	ax = bi
	o = bj
	p = bl
	q = bk
	r = bm
	goto f
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = av
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = au
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 40
	m.StepsLeft = b
	return 0
g:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	x = bu
	goto h
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	i = ay
	k = ay & 32768
	goto j
k:
	if k != 0 {
		aa = T
		ab = i
		ac = k
		ad = o
		ae = p
		af = q
		ag = r
		goto y
	}
	y = 0
	if i&983040 == y {
		L = c
		u = y
		N = i
		O = k
		P = o
		Q = p
		R = q
		S = r
		goto a
	}
	if i&15728640 == 0 {
		L = c
		u = y
		N = i
		O = k
		P = o
		Q = p
		R = q
		S = r
		goto a
	}
	az = y
	aA = c + 20
	aB = 0
	l = c + 16
	goto l
n:
	aE = j + l
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	A = base.B2i32(by == 0)
	h = aE
	goto o
p:
	if A != 0 {
		E = A
		n = U
		Z = h
		F = z
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f+4)))
	s = bB
	B = bA
	goto q
r:
	m.StepsLeft = b - 1
	bD = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, B, s, w)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		an = c
		ao = s
		ap = B
		aq = f
		ar = h
		as = z
		at = j
		au = l
		av = 0
		goto b
	}
	C = bD
	goto s
t:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&32768 != 0 {
		a1 = c
		a2 = s
		a3 = D
		a4 = f
		a5 = h
		a6 = C
		a7 = j
		a8 = l
		goto E
	}
	aG = 0
	V = C - 1
	switch V {
	case 0, 2:
		L = c
		u = aG
		N = D
		O = f
		P = h
		Q = V
		R = j
		S = l
		goto a
	case 1:
	default:
		E = aG
		n = D
		Z = h
		F = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 10
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bG)
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 16
	X = int32(uint32(W)>>(uint(aH)%32))&15 - 1
	aI = W & -983041
	aJ = X<<(uint(aH)%32) | aI
	if X != 0 {
		goto K
	}
	Y = W & -16711681
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	aK = aJ
	aL = Y
	aM = X
	aN = aI
	goto u
K:
	Y = aJ
	goto L
v:
	aO = f + 8
	G = j + 1
	aP = base.B2i32(uint32(G) < uint32(int32(uint32(n)>>20)&15))
	if uint32(G) < uint32(int32(uint32(n)>>20)&15) {
		aC = E
		U = n
		f = aO
		aD = aP
		z = F
		j = G
		goto m
	}
	aQ = aO
	aR = aP
	aS = G
	goto w
x:
	m.StepsLeft = b
	return 0
z:
	H = c
	goto A
B:
	aT = 0
	bL = m.G1
	if bL == 2 {
		goto M
	}
	ah = H
	ai = v
	J = w
	aU = aT
N:
	bU = m.G1
	if bU == 2 {
		goto O
	}
	aV = aT
P:
	b1 = m.G1
	if b1 == 0 {
		goto Q
	}
	aj = ai
	ak = aU
R:
	b3 = m.G1
	aW = 0
	if base.B2i32(b3 == aW)|base.B2i32(aV == aW) != 0 {
		goto S
	}
	aX = J
T:
	b6 = m.G1
	if b6 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = 1
	cg = m.G1
	if cg == aZ {
		an = H
		ao = aa
		ap = ab
		aq = ac
		ar = ad
		as = ae
		at = af
		au = ag
		av = aZ
		goto b
	}
	a0 = aY
	goto C
M:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	bR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ah = bQ
	ai = bR
	J = bS
	aU = bT
	goto N
V:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = al
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ah
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ak
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	aY = 0
	goto d
O:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aV = b0
	goto P
Q:
	b2 = m.G0
	t = b2 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ai
	aj = t + 8
	ak = t
	goto R
S:
	al = 0
	m.StepsLeft = b - 1
	b4 = Fn7448(m, ah, 4135, al, aj, al)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto V
	}
	aX = b4
	goto T
U:
	m.G0 = ak + 16
	aY = aX
	goto d
D:
	m.StepsLeft = b
	return u
F:
	cj = *(*int32)(unsafe.Add(a, _consts[41]))
	am = cj
	goto G
H:
	m.StepsLeft = b - 1
	Fn3962(m, am, 16841530, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		an = am
		ao = a2
		ap = a3
		aq = a4
		ar = a5
		as = a6
		at = a7
		au = a8
		av = 2
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aQ, aR, aS, aT, aU, f, aV, aW, aX, aY, aZ, a0, a1, e, c int32
	var n, ag, ah, ai, v, a2, a3, a4, a5, a6, a7, a8, o, a9, ba, aj int32
	var L, g, i, bb, w, bc, ak, x, al, N, O, P, p, bd, am, Q int32
	var be, bf, bg, bh, bi, y, bj, bk, bl, bm, R, z, an, ao, bn, bo int32
	var bp, bq, br, bs, bt, ap, bu, bv, S, aq, T, U, bw, ar, as, bx int32
	var by, at, bz, bA, bB, bC, bD, bE, bF, A, bG, bH, bI, au, bJ, q int32
	var bK, r, bL, av, bM, bN, aw, bO, V, bP, ax, B, bQ, bR, bS, W int32
	var bT, j, X, ay, C, k, bU, s, az, bV, aA, aB, bW, aC, bX, aD int32
	var bY, aE, aF, Y, aG, Z, bZ, aH, b0, b1, b2, b3, b4, t, b5, b6 int32
	var b7, b8, b9, D, aa, E, ab, ac, ca, cb, cc, cd, ce, cf, cg, ad int32
	var ch, aI, ci, cj, ae, ck, cl, af, cm, cn, aJ, co, aK, cp, aL, aM int32
	var aN, cq, cr, cs, ct, cu, cv, u, cw, cx, cy, aO, cz, aP, d, cA int32
	var F, G, H, I, J, K, cB, cC, cD, cE, cF, cG, h, cH, cI, cJ int32
	l = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	e = l0
	c = l1
	n = l2
	ag = l
	ah = l
	ai = l
	v = l
h:
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	o = l
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	L = ag
	g = ah
	i = ai
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	w = L
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
	P = w
	p = v
p:
	bd = m.G1
	am = 0
	if base.B2i32(bd == am)|base.B2i32(o == am) != 0 {
		goto q
	}
	q = P
r:
	bK = m.G1
	if bK == 0 {
		goto s
	}
	r = n
t:
	bL = m.G1
	if r != 0 {
		goto u
	}
	av = 1
v:
	if av != 0 {
		goto w
	}
	B = e
x:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
	W = g
z:
	bT = m.G1
	if bT == 0 {
		d = W
		goto a
	}
	j = B
	X = r
	ay = q
	C = W
	k = p
A:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	Y = X
	aG = ay
	Z = C
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(o == 3) != 0 {
		goto D
	}
	aP = Z
E:
	d = aP
a:
	cA = m.G1
	if cA == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = aV
	c = a1
	n = aW
	ag = aX
	ah = aY
	ai = aZ
	v = a0
	goto h
b:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = K
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = J
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 28
	m.StepsLeft = b
	return 0
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	o = a8
	goto j
k:
	ba = m.G0
	aj = ba - 16
	m.G0 = aj
	L = base.B2i32(e == c)
	g = 6
	i = aj
	goto l
m:
	if L != 0 {
		d = g
		goto a
	}
	w = base.B2i32(c == 0)
	goto n
o:
	if w != 0 {
		N = w
		O = v
		goto c
	}
	ak = c & 3
	if ak != 0 {
		N = ak
		O = v
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	al = base.B2i32(x&31 == 8)
	if x&31 == 8 {
		j = e
		X = n
		ay = al
		C = g
		k = x
		goto A
	}
	N = al
	O = x
c:
	P = N
	p = O
	goto p
q:
	Q = 0
	be = m.G1
	if be == 2 {
		goto G
	}
	R = c
	z = 3409
	an = Q
	ao = Q
H:
	bn = m.G1
	if bn == 2 {
		goto I
	}
	ap = Q
J:
	bu = m.G1
	if bu == 0 {
		goto K
	}
	T = an
	U = ao
L:
	bw = m.G1
	ar = 0
	if base.B2i32(bw == ar)|base.B2i32(ap == ar) != 0 {
		goto M
	}
	at = z
N:
	bz = m.G1
	if bz == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bJ = m.G1
	if bJ == 1 {
		F = e
		G = n
		H = P
		I = g
		J = p
		K = 0
		goto b
	}
	q = au
	goto r
G:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	bk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	R = bj
	z = bk
	an = bm
	ao = bl
	goto H
P:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = as
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(A))) = R
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = T
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
	au = 0
	goto d
I:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ap = bt
	goto J
K:
	bv = m.G0
	S = bv - 16
	m.G0 = S
	aq = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aq
	T = aq
	U = S
	goto L
M:
	as = 0
	m.StepsLeft = b - 1
	bx = Fn8604(m, T, R, z, as)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto P
	}
	at = bx
	goto N
O:
	m.G0 = U + 16
	au = at
	goto d
s:
	if q != 0 {
		r = base.B2i32(n == 0)
		goto t
	}
	d = 0
	goto a
u:
	av = bL
	goto v
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(o == 1) != 0 {
		goto Q
	}
	V = e
R:
	bP = m.G1
	if bP == 0 {
		goto S
	}
	B = V
	goto x
Q:
	m.StepsLeft = b - 1
	bN = Fn3107(m, c, e)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bO = m.G1
	if bO == aw {
		F = e
		G = r
		H = q
		I = g
		J = p
		K = aw
		goto b
	}
	V = bN
	goto R
S:
	if V != 0 {
		goto T
	}
	ax = 0
U:
	d = ax
	goto a
T:
	ax = 6
	goto U
y:
	m.StepsLeft = b - 1
	bR = Fn3092(m, c, B)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		F = B
		G = r
		H = q
		I = g
		J = p
		K = 2
		goto b
	}
	W = bR
	goto z
B:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	az = s & 32768
	if az == 0 {
		goto V
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aA = bV
W:
	aB = k & 32768
	if aB != 0 {
		goto X
	}
	aC = int32(uint32(k)>>16) & 15
Y:
	if aA != aC {
		goto Z
	}
	if az != 0 {
		goto aa
	}
	aD = int32(uint32(s)>>16) & 15
ab:
	if aD == 0 {
		d = C
		goto a
	}
	if aB != 0 {
		goto ac
	}
	aE = int32(uint32(k)>>16) & 15
ad:
	if aE == 0 {
		d = C
		goto a
	}
	aF = 0
	if (s^k)&16777216 != 0 {
		d = aF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	Y = i + 4
	aG = s
	Z = aF
	goto C
V:
	aA = int32(uint32(s)>>16) & 15
	goto W
X:
	bW = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aC = bW
	goto Y
Z:
	d = 0
	goto a
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aD = bX
	goto ab
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aE = bY
	goto ad
D:
	aH = 0
	b0 = m.G1
	if b0 == 2 {
		goto ae
	}
	D = 2753
	aa = j
	E = c
	ab = Y
	ac = aH
af:
	ca = m.G1
	if ca == 2 {
		goto ag
	}
	ad = aH
ah:
	ch = m.G1
	aI = 0
	if base.B2i32(ch == aI)|base.B2i32(ad == aI) != 0 {
		goto ai
	}
	ae = E
aj:
	ck = m.G1
	if ck == 0 {
		goto ak
	}
	af = ac
al:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(ad == 1) != 0 {
		goto am
	}
	aK = D
an:
	cp = m.G1
	if cp == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cz = m.G1
	if cz == 1 {
		F = j
		G = Y
		H = aG
		I = Z
		J = k
		K = 3
		goto b
	}
	aP = aO
	goto E
ae:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 20
	b4 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	D = b5
	aa = b9
	E = b6
	ab = b7
	ac = b8
	goto af
f:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aN
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(u))) = D
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aM
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	aO = 0
	goto e
ag:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ad = cg
	goto ah
ai:
	m.StepsLeft = b - 1
	ci = Fn4469(m, E)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		aL = E
		aM = ac
		aN = 0
		goto f
	}
	ae = ci
	goto aj
ak:
	m.StepsLeft = b - 1
	cl = Fn4122(m)
	a = m.M
	b = m.StepsLeft
	af = cl
	goto al
am:
	m.StepsLeft = b - 1
	cn = Fn8096(m, D, aa, ae, ab, 0, af)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	co = m.G1
	if co == aJ {
		aL = ae
		aM = af
		aN = aJ
		goto f
	}
	aK = cn
	goto an
ao:
	aO = aK
	goto e
F:
	m.G0 = i + 16
	m.StepsLeft = b
	return d
}
func Fn5010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, an, ao, ap, aq, ar, e, as, at, au, av, aw, ax, ay, f, C int32
	var D, c, W, d, w, az, aA, aB, aC, aD, aE, aF, g, aG, p, aH int32
	var E, F, x, q, aI, X, G, aJ, Y, aK, aL, i, aM, Z, aN, y int32
	var r, z, aO, aP, aa, aQ, A, aR, H, aS, I, aT, ab, ac, aU, aV int32
	var ad, aW, ae, af, s, t, u, aX, aY, aZ, J, K, L, a0, a1, B int32
	var a2, a3, a4, N, O, P, Q, a5, R, a6, a7, a8, a9, ba, ag, bb int32
	var bc, ah, ai, bd, be, bf, bg, bh, bi, bj, aj, bk, bl, S, ak, T int32
	var U, bm, al, bn, bo, bp, bq, br, bs, bt, bu, am, bv, bw, bx, by int32
	var bz, bA, V, bB, bC, bD, j, k, l, n, o, bE, bF, bG, bH, bI int32
	var bJ, h, bK, bL, bM int32
	v = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	f = l0
	C = l1
	D = l2
	c = l3
	W = v
	d = v
	w = v
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	g = v
h:
	aG = m.G1
	if aG != 0 {
		goto i
	}
	p = base.B2i32(c == 0)
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	x = p
	q = w
l:
	aI = m.G1
	if x != 0 {
		goto m
	}
	X = 1
n:
	G = 0
	aJ = m.G1
	if base.B2i32(aJ == G)|base.B2i32(g == G) != 0 {
		goto o
	}
	Y = G
p:
	if Y != 0 {
		goto q
	}
r:
	aL = m.G1
	if aL == 0 {
		goto s
	}
	y = x
	r = d
	z = q
t:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	A = y
v:
	aR = m.G1
	if aR == 0 {
		goto w
	}
	s = A
	t = r
	u = z
b:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	aZ = m.G1
	if aZ == 0 {
		goto z
	}
	J = s
	K = t
	L = u
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	B = f
C:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	a4 = m.G1
	if a4 == 0 {
		goto F
	}
	N = B
	O = J
	P = K
	Q = L
G:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	bz = m.G1
	if bz == 0 {
		goto J
	}
	V = N
K:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	bD = m.G1
	if bD == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 28
	ar = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = as
	C = ay
	D = at
	c = au
	W = av
	d = aw
	w = ax
	goto f
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = o
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 28
	m.StepsLeft = b
	return 0
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	g = aF
	goto h
i:
	p = W
	goto j
k:
	if p != 0 {
		s = p
		t = d
		u = w
		goto b
	}
	if c&3 != 0 {
		s = p
		t = d
		u = w
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = E & 2048
	if F != 0 {
		s = E
		t = d
		u = F
		goto b
	}
	x = base.B2i32(E&16415 != 16389)
	q = F
	goto l
m:
	X = aI
	goto n
o:
	Y = X
	goto p
q:
	m.StepsLeft = b - 1
	Fn7533(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		j = f
		k = x
		l = d
		n = q
		o = 0
		goto a
	}
	goto r
s:
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if i == 0 {
		J = i
		K = d
		L = q
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aM < 0 {
		N = f
		O = i
		P = d
		Q = q
		goto G
	}
	Z = i + 20
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	y = i
	r = aN
	z = Z
	goto t
u:
	m.StepsLeft = b - 1
	aP = Fn5011(m, f, C, D, y)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aQ = m.G1
	if aQ == aa {
		j = f
		k = y
		l = r
		n = z
		o = aa
		goto a
	}
	A = aP
	goto v
w:
	if A == 2 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if r == H {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, _consts[48]))
	I = *(*int32)(unsafe.Add(a, uint32(aS+20)))
	aT = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if aT == c {
		goto O
	}
	ae = I
	af = H
P:
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = af
c:
	m.StepsLeft = b
	return A
O:
	ab = 12
	ac = I + ab
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aU + (H - r)
	aV = *(*int32)(unsafe.Add(a, _consts[48]))
	ad = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	aW = *(*int32)(unsafe.Add(a, uint32(ad+ab)))
	ae = ad
	af = aW
	goto P
x:
	m.StepsLeft = b - 1
	Fn4072(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		j = f
		k = s
		l = t
		n = u
		o = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a1 = *(*int32)(unsafe.Add(a, _consts[46]))
	B = a1
	goto C
D:
	m.StepsLeft = b - 1
	Fn3962(m, B, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		j = B
		k = J
		l = K
		n = L
		o = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	R = 0
	a6 = m.G1
	if a6 == 2 {
		goto Q
	}
	ah = R
	ai = R
R:
	bd = m.G1
	if bd == 2 {
		goto S
	}
	aj = R
T:
	bk = m.G1
	if bk == 0 {
		goto U
	}
	T = ah
	U = ai
V:
	bm = m.G1
	al = 0
	if base.B2i32(bm == al)|base.B2i32(aj == al) != 0 {
		goto W
	}
X:
	bo = m.G1
	if bo == 0 {
		goto Y
	}
d:
	by = m.G1
	if by == 1 {
		j = N
		k = O
		l = P
		n = Q
		o = 4
		goto a
	}
	goto I
Q:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(ag)))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = bc
	ai = bb
	goto R
Z:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(am))) = U
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = T
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 8
	goto d
S:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aj = bj
	goto T
U:
	bl = m.G0
	S = bl - 16
	m.G0 = S
	ak = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ak
	T = ak
	U = S
	goto V
W:
	m.StepsLeft = b - 1
	Fn8056(m, T)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto Z
	}
	goto X
Y:
	m.G0 = U + 16
	goto d
J:
	bA = *(*int32)(unsafe.Add(a, _consts[46]))
	V = bA
	goto K
L:
	m.StepsLeft = b - 1
	Fn3962(m, V, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = V
		k = O
		l = P
		n = Q
		o = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5036(m *base.Module, l0 int32, l1 int32) {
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
	ak = *(*int32)(unsafe.Add(a, _consts[49]))
	n = ak
	goto k
l:
	m.StepsLeft = b - 1
	am = Fn4729(m, c, n)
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
	ap = *(*int32)(unsafe.Add(a, _consts[50]))
	o = ap
	goto o
p:
	m.StepsLeft = b - 1
	ar = Fn4729(m, c, o)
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
	aw = *(*int32)(unsafe.Add(a, _consts[16]))
	r = aw
	goto x
y:
	m.StepsLeft = b - 1
	Fn3962(m, r, 16889868, 0)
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
	aB = *(*int32)(unsafe.Add(a, _consts[16]))
	s = aB
	goto D
E:
	m.StepsLeft = b - 1
	Fn3962(m, s, 16901518, 0)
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
	aG = *(*int32)(unsafe.Add(a, _consts[16]))
	t = aG
	goto J
K:
	m.StepsLeft = b - 1
	Fn3962(m, t, 16889893, 0)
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
	aL = *(*int32)(unsafe.Add(a, _consts[16]))
	u = aL
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3962(m, u, 16901518, 0)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[16]))
	B = aQ
	goto V
W:
	m.StepsLeft = b - 1
	Fn3962(m, B, 16901518, 0)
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
func Fn5044(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[47])) = 58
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
	aZ = *(*int32)(unsafe.Add(a, _consts[51]))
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
	p = 18068268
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
	Z = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Z
	bk = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+328)))
	E = bm
	F = D
	goto L
M:
	m.StepsLeft = b - 1
	bo = Fn4443(m, E, B, C, p)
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
	bF = Fn6046(m, e)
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
	ag = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ag
	bI = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	*(*int32)(unsafe.Add(a, uint32(bI+144))) = e
	m.G0 = o + 16
	goto c
o:
	q = *(*int32)(unsafe.Add(a, _consts[52]))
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
	bY = *(*int32)(unsafe.Add(a, _consts[28]))
	if bY != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn9834(m, f)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = H + 16
f:
	goto p
S:
	f = q
	ak = 18728000
	goto U
V:
	al = *(*int32)(unsafe.Add(a, _consts[27]))
	if al == 0 {
		goto W
	}
	l = al
X:
	if l == 0 {
		s = l
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[53]))
	if b0 != 0 {
		s = l
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l+328)))
	m.StepsLeft = b - 1
	Fn4507(m, b1, f)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	b2 = Fn4417(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, b2, f)
	a = m.M
	b = m.StepsLeft
	goto b
W:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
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
func Fn5074(m *base.Module, l0 int32, l1 int32) int32 {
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
	bG = Fn6616(m)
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
	b6 = Fn7592(m, j, z, C)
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
	cd = Fn7591(m, j, F, G)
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
	Fn7577(m, H, j)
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
	cw = Fn5870(m, c)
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
	cR = *(*int32)(unsafe.Add(a, _consts[2]))
	cS = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = cS
	ap = cR
	goto ax
ay:
	m.StepsLeft = b - 1
	cU = Fn7496(m, ao, N, an, ap)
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
	c8 = *(*int32)(unsafe.Add(a, _consts[55]))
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
	dr = Fn8618(m, S, ar, as, at, a5)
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
	dG = *(*int32)(unsafe.Add(a, _consts[54]))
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
	dJ = Fn7908(m, 16906432, 4)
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
	*(*int32)(unsafe.Add(a, _consts[54])) = aw
	goto aN
S:
	dN = m.G0
	ba = 16
	ax = dN - ba
	m.G0 = ax
	bb = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bb
	dO = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	m.StepsLeft = b - 1
	dP = Fn8556(m, dO)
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
	aG = *(*int32)(unsafe.Add(a, _consts[14]))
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
	eg = Fn8737(m, aJ, aA, aB, aC, aD, X, aH)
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
func Fn5237(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, bb, bc, bd, be, bf, u, bg, bh, bi, bj, c, g, ax, h, bk int32
	var bl, bm, bn, bo, bp, bq, e, br, bs, O, bt, ay, bu, bv, P, bw int32
	var bx, v, az, by, Q, bz, bA, bB, w, bC, bD, bE, aA, aB, aC, x int32
	var y, z, bF, aD, bG, r, bH, bI, bJ, bK, bL, s, bM, bN, bO, bP int32
	var bQ, bR, d, aE, R, aF, aG, aH, bS, bT, bU, bV, bW, bX, bY, aI int32
	var bZ, b0, b1, b2, aJ, aK, b3, S, aL, T, b4, aM, aN, E, A, U int32
	var aO, b5, b6, b7, V, b8, aP, b9, ca, cb, cc, W, aQ, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, t, cn, co, cp, cq, cr, aR, X, aS int32
	var aT, aU, aV, Y, cs, F, ct, aW, aX, Z, cu, cv, cw, aY, aa, ab int32
	var cx, G, ac, ad, ae, cy, af, cz, cA, cB, cC, cD, ag, cE, cF, cG int32
	var i, aZ, a0, cH, cI, cJ, cK, cL, cM, cN, H, cO, cP, cQ, I, B int32
	var cR, a1, cS, cT, C, cU, J, cV, cW, cX, K, cY, cZ, a2, c0, ah int32
	var c1, c2, c3, ai, aj, ak, al, c4, c5, c6, c7, c8, c9, am, da, db int32
	var dc, dd, de, an, a3, a4, a5, df, dg, dh, ao, ap, di, dj, dk, dl int32
	var dm, dn, aq, do, dp, dq, L, ar, as, dr, ds, dt, du, dv, dw, dx int32
	var at, dy, a6, dz, dA, au, dB, a7, dC, dD, a8, a9, dE, dF, dG, dH int32
	var dI, dJ, av, dK, dL, dM, dN, dO, j, k, l, n, o, dP, dQ, dR int32
	var dS, dT, dU, D, dV, dW, dX int32
	var dY, p, dZ, f, aw, ba, q int64
	_ = cZ
	N = 0
	bb = m.G1
	if bb == 2 {
		goto h
	}
	c = l0
	p = l1
	g = l2
	ax = N
	h = N
i:
	bk = m.G1
	if bk == 2 {
		goto j
	}
	e = N
k:
	br = m.G1
	if br == 0 {
		goto l
	}
	O = ax
m:
	bt = m.G1
	ay = 0
	if base.B2i32(bt == ay)|base.B2i32(e == ay) != 0 {
		goto n
	}
	P = O
o:
	bw = m.G1
	bx = m.G1
	if bx != 0 {
		goto p
	}
	v = base.B2i32(P < 0)
q:
	if v != 0 {
		goto r
	}
	az = 1
s:
	if az != 0 {
		goto t
	}
	G = c
	aw = p
	ac = g
	ad = v
	ae = h
u:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 5) != 0 {
		goto v
	}
w:
	de = m.G1
	if de == 0 {
		goto x
	}
	an = G
	ba = aw
	a3 = ac
	a4 = ad
	a5 = ae
y:
	df = m.G1
	if df == 0 {
		goto z
	}
	ao = an
	ap = a3
A:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(e == 6) != 0 {
		goto B
	}
C:
	dO = m.G1
	if dO == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dY = *(*int64)(unsafe.Add(a, uint32(u)+4))
	c = bg
	p = dY
	g = bh
	ax = bi
	h = bj
	goto i
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = o
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = n
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 24
	m.StepsLeft = b
	return 0
j:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	e = bq
	goto k
l:
	bs = 18896756
	*(*int32)(unsafe.Add(a, _consts[47])) = 0
	O = bs
	goto m
n:
	m.StepsLeft = b - 1
	bu = Fn4986(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		j = c
		q = p
		k = g
		l = O
		n = h
		o = 0
		goto a
	}
	P = bu
	goto o
p:
	v = P
	goto q
r:
	az = bw
	goto s
t:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
F:
	bA = m.G1
	if bA == 0 {
		goto G
	}
	w = v
H:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	f = p
J:
	bE = m.G1
	if bE == 0 {
		goto K
	}
	x = g
	y = w
	z = h
L:
	bF = m.G1
	aD = 0
	if z&base.B2i32(bF == aD) == aD {
		goto M
	}
	aV = x
	Y = y
N:
	cs = m.G1
	if cs != 0 {
		goto O
	}
	F = base.B2i32(f != 0)
P:
	ct = m.G1
	if ct == 0 {
		goto Q
	}
	Z = F
R:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	aY = c
T:
	aa = aY
	ab = Z
c:
	cx = m.G1
	if cx == 0 {
		goto U
	}
	G = aa
	aw = f
	ac = ab
	ad = Y
	ae = z
	goto u
E:
	Q = 1
	m.StepsLeft = b - 1
	Fn4991(m, c, Q)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == Q {
		j = c
		q = p
		k = g
		l = v
		n = h
		o = Q
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[47])) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	w = bB
	goto H
I:
	m.StepsLeft = b - 1
	dZ = Fn9669(m, w, p, g)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = c
		q = p
		k = g
		l = w
		n = h
		o = 2
		goto a
	}
	f = dZ
	goto J
K:
	if f < 0 {
		goto V
	}
W:
	aB = c + 84
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	x = aB
	y = aC
	z = base.B2i32(aC == 0)
	goto L
V:
	aA = *(*int32)(unsafe.Add(a, _consts[47]))
	if aA != 0 {
		an = c
		ba = f
		a3 = aA
		a4 = w
		a5 = h
		goto y
	}
	goto W
M:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 3) != 0 {
		goto X
	}
Y:
	cr = m.G1
	if cr == 0 {
		goto Z
	}
	aT = x
	aU = y
aa:
	aV = aT
	Y = aU
	goto N
X:
	r = 0
	bH = m.G1
	if bH == 2 {
		goto ab
	}
	d = y
	aE = r
	R = r
	aF = r
	aG = r
	aH = r
ac:
	bS = m.G1
	if bS == 2 {
		goto ad
	}
	aI = r
ae:
	bZ = m.G1
	if bZ == 0 {
		goto af
	}
	S = aE
	aL = R
	T = aH
ag:
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
	aM = S
	aN = aL
	E = aG
ai:
	A = aM
	U = aN
	aO = aF
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	V = aO
al:
	b8 = m.G1
	aP = 0
	if base.B2i32(b8 == aP)|base.B2i32(aI == aP) != 0 {
		goto am
	}
an:
	ca = m.G1
	if ca == 0 {
		goto ao
	}
d:
	ce = m.G1
	if ce == 0 {
		goto ap
	}
e:
	cq = m.G1
	if cq == 1 {
		j = c
		q = f
		k = x
		l = y
		n = z
		o = 3
		goto a
	}
	goto Y
ab:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 24
	bL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = bM
	aE = bR
	R = bN
	aF = bO
	aG = bP
	aH = bQ
	goto ac
aq:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = T
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 24
	goto e
ad:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aI = bY
	goto ae
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if b0 != 0 {
		goto ar
	}
	aJ = R
as:
	aK = d + 60
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	S = base.B2i32(b3 <= 0)
	aL = aJ
	T = aK
	goto ag
ar:
	b1 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn4584(m, b1)
	a = m.M
	b = m.StepsLeft
	aJ = b2
	goto as
ah:
	if S != 0 {
		goto d
	}
	aM = 16
	aN = 0
	E = d + 48
	goto ai
ak:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+A-16)))
	V = b7
	goto al
am:
	m.StepsLeft = b - 1
	Fn8310(m, V)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aq
	}
	goto an
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+A-12)))
	m.StepsLeft = b - 1
	Fn4584(m, cc)
	a = m.M
	b = m.StepsLeft
	W = U + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	cd = base.B2i32(W < aQ)
	if W < aQ {
		A = A + 24
		U = W
		aO = cd
		goto aj
	}
	goto d
ap:
	cf = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn4584(m, cf)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(d+48)))
	m.StepsLeft = b - 1
	Fn4584(m, cg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
Z:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	aR = c + 88
	X = *(*int32)(unsafe.Add(a, uint32(aR)))
	if X != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(c+100))) = 0
	aS = c + 92
	*(*int64)(unsafe.Add(a, uint32(aS))) = 0
	aT = aS
	aU = X
	goto aa
at:
	m.StepsLeft = b - 1
	Fn4584(m, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	goto au
O:
	F = aV
	goto P
Q:
	if F != 0 {
		aa = c
		ab = F
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	aX = base.B2i32(aW&16 == 0)
	if aW&16 == 0 {
		aa = c
		ab = aX
		goto c
	}
	Z = aX
	goto R
S:
	m.StepsLeft = b - 1
	cv = Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		j = c
		q = f
		k = Z
		l = Y
		n = z
		o = 4
		goto a
	}
	aY = cv
	goto T
U:
	m.StepsLeft = b
	return f
v:
	af = 0
	cz = m.G1
	if cz == 2 {
		goto av
	}
	i = G
	aZ = af
	a0 = af
aw:
	cH = m.G1
	if cH == 2 {
		goto ax
	}
	H = af
ay:
	cO = m.G1
	if cO == 0 {
		goto az
	}
	I = aZ
	B = a0
aA:
	cR = m.G1
	a1 = 0
	if base.B2i32(cR == a1)|base.B2i32(H == a1) != 0 {
		goto aB
	}
	C = I
aC:
	cU = m.G1
	if cU != 0 {
		goto aD
	}
	J = base.B2i32(B != 64)
aE:
	cV = m.G1
	if cV == 0 {
		goto aF
	}
	K = i
aG:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(H == 1) != 0 {
		goto aH
	}
aI:
	ah = K
f:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(H == 2) != 0 {
		goto aJ
	}
aK:
	c3 = m.G1
	if c3 == 0 {
		goto aL
	}
aM:
	dd = m.G1
	if dd == 1 {
		j = G
		q = aw
		k = ac
		l = ad
		n = ae
		o = 5
		goto a
	}
	goto w
av:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	cF = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	i = cE
	aZ = cG
	a0 = cF
	goto aw
b:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = al
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aj
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	goto aM
ax:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	H = cN
	goto ay
az:
	cP = *(*int32)(unsafe.Add(a, _consts[47]))
	cQ = *(*int32)(unsafe.Add(a, uint32(i+24)))
	I = cQ
	B = cP
	goto aA
aB:
	m.StepsLeft = b - 1
	cS = Fn4068(m, 16867785, B, I)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		ai = i
		aj = I
		ak = B
		al = 0
		goto b
	}
	C = cS
	goto aC
aD:
	J = B
	goto aE
aF:
	if J != 0 {
		ah = i
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if cW&131072 == 0 {
		ah = i
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, _consts[56]))
	K = cX
	goto aG
aH:
	m.StepsLeft = b - 1
	cZ = Fn8469(m, C, K, 27)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	c0 = m.G1
	if c0 == a2 {
		ai = K
		aj = C
		ak = J
		al = a2
		goto b
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4091(m, C)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ai = ah
		aj = C
		ak = J
		al = 2
		goto b
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dg = *(*int32)(unsafe.Add(a, _consts[47]))
	dh = *(*int32)(unsafe.Add(a, uint32(an+24)))
	ao = dh
	ap = dg
	goto A
B:
	dj = m.G1
	if dj == 2 {
		goto aN
	}
	L = 16805380
	ar = ap
	as = ao
aO:
	dr = m.G1
	if dr == 2 {
		goto aP
	}
	at = 0
aQ:
	dy = m.G1
	a6 = 0
	if base.B2i32(dy == a6)|base.B2i32(at == a6) != 0 {
		goto aR
	}
	au = L
aS:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(at == 1) != 0 {
		goto aT
	}
aU:
	dD = m.G1
	if dD == 0 {
		goto aV
	}
aW:
	dN = m.G1
	if dN == 1 {
		j = ao
		q = ba
		k = ap
		l = a4
		n = a5
		o = 6
		goto a
	}
	goto C
aN:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 12
	dn = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(aq)))
	dp = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	L = do
	ar = dp
	as = dq
	goto aO
g:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = a9
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a8
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = as
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 12
	goto aW
aP:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	at = dx
	goto aQ
aR:
	m.StepsLeft = b - 1
	dz = Fn4068(m, L, ar, as)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		a8 = L
		a9 = 0
		goto g
	}
	au = dz
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4091(m, au)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dC = m.G1
	if dC == a7 {
		a8 = au
		a9 = a7
		goto g
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, _consts[14]))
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
	bE = Fn5289(m, y, u, 128)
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
	bI = Fn4119(m, 4022, d, 4021, z)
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
	*(*int32)(unsafe.Add(a, _consts[47])) = 0 - e>>1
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
	cc = Fn5895(m, A, ay)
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
	Fn8197(m, q, ac, aM)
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
	c5 = Fn8071(m, g, 2998, ae, 2)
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
func Fn5296(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, az, aA, aB, aC, aD, j, aE, aF, aG, aH, aI, aJ, c, ag, x int32
	var ah, y, z, aK, aL, aM, aN, aO, aP, aQ, f, aR, aS, ai, k, d int32
	var aT, aU, aj, ak, T, E, g, aV, A, al, U, V, W, aW, am, aX int32
	var aY, an, X, aZ, ao, ap, a0, aq, e, Y, a1, a2, ar, a3, h, a4 int32
	var F, l, a5, a6, a7, Z, a8, B, a9, aa, as, ab, ba, at, n, o int32
	var G, p, bb, au, bc, bd, C, be, bf, bg, av, bh, bi, bj, bk, bl int32
	var H, bm, bn, bo, bp, ac, ad, I, aw, bq, br, bs, bt, bu, bv, bw int32
	var ax, bx, by, ae, af, bz, ay, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var J, bJ, bK, bL, bM, K, L, N, O, bN, D, P, Q, R, S, bO int32
	var bP, bQ, q, r, s, t, u, v, bR, bS, bT, bU, bV, bW, w, bX int32
	var bY, bZ int32
	_ = bA
	i = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	c = l0
	ag = i
	x = i
	ah = i
	y = i
	z = i
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	f = i
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	k = ag
	d = ah
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	T = k
	E = x
	g = y
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	V = T
	W = z
n:
	aW = m.G1
	am = 0
	if base.B2i32(aW == am)|base.B2i32(f == am) != 0 {
		goto o
	}
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	an = V
	X = W
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	e = an
	Y = E
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	h = c
v:
	a4 = m.G1
	if a4 == 0 {
		goto w
	}
	F = Y
	l = X
x:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	Z = F
z:
	a8 = m.G1
	if a8 != 0 {
		goto A
	}
	B = base.B2i32(Z == 0)
B:
	a9 = m.G1
	if a9 == 0 {
		goto C
	}
	n = e
	o = B
	G = g
	p = l
D:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	C = G
F:
	be = m.G1
	if be == 0 {
		goto G
	}
H:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	K = n
	L = o
	N = C
	O = p
b:
	bN = m.G1
	if bN == 0 {
		goto K
	}
	D = h
	P = K
	Q = L
	R = N
	S = O
c:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	bQ = m.G1
	if bQ == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = aE
	ag = aF
	x = aJ
	ah = aG
	y = aH
	z = aI
	goto f
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = v
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = u
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 24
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
	f = aQ
	goto h
i:
	aS = m.G0
	ai = aS - 16
	m.G0 = ai
	k = base.B2i32(c == 0)
	d = ai
	goto j
k:
	if k != 0 {
		D = c
		P = k
		Q = x
		R = y
		S = z
		goto c
	}
	if c&3 != 0 {
		D = c
		P = k
		Q = x
		R = y
		S = z
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 12 {
		D = c
		P = k
		Q = x
		R = y
		S = z
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = aj & -2
	T = ak
	E = ak
	g = aj
	goto l
m:
	A = T
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = base.B2i32(A == 17962992)
	if A == 17962992 {
		an = A
		X = al
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if U != 0 {
		A = U
		goto O
	}
	V = U
	W = al
	goto n
o:
	m.StepsLeft = b - 1
	Fn3988(m, E, 17962992)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		q = c
		r = V
		s = E
		t = g
		u = W
		v = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ao = c + 20
	ap = g & 1
	if ap != 0 {
		goto P
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = a0
Q:
	e = aq
	Y = ap
	goto t
P:
	aq = ao
	goto Q
u:
	m.StepsLeft = b - 1
	a2 = Fn5295(m, c)
	a = m.M
	b = m.StepsLeft
	ar = 1
	a3 = m.G1
	if a3 == ar {
		q = c
		r = e
		s = Y
		t = g
		u = X
		v = ar
		goto a
	}
	h = a2
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	F = d + 12
	l = d + 8
	goto x
y:
	m.StepsLeft = b - 1
	a6 = Fn5293(m, e, F, l)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		q = h
		r = e
		s = F
		t = g
		u = l
		v = 2
		goto a
	}
	Z = a6
	goto z
A:
	B = Z
	goto B
C:
	if B != 0 {
		K = e
		L = B
		N = g
		O = l
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aa == 0 {
		K = e
		L = B
		N = aa
		O = l
		goto b
	}
	as = e + 4
	ab = *(*int32)(unsafe.Add(a, uint32(as)))
	ba = base.B2i32(uint32(ab) < 257)
	if uint32(ab) < 257 {
		goto R
	}
	at = 256
S:
	n = ba
	o = as
	G = aa
	p = at
	goto D
R:
	at = ab
	goto S
E:
	au = 0
	m.StepsLeft = b - 1
	bc = Fn5297(m, h, 16, G, p, au, au)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		q = h
		r = n
		s = o
		t = G
		u = p
		v = 3
		goto a
	}
	C = bc
	goto F
G:
	if n != 0 {
		K = n
		L = o
		N = C
		O = p
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bf - 256
	goto H
I:
	av = 0
	bh = m.G1
	if bh == 2 {
		goto T
	}
	ac = C
	ad = 16967120
	I = d
	aw = av
U:
	bq = m.G1
	if bq == 2 {
		goto V
	}
	ax = av
W:
	bx = m.G1
	if bx == 0 {
		goto X
	}
	af = aw
Y:
	bz = m.G1
	ay = 0
	if base.B2i32(bz == ay)|base.B2i32(ax == ay) != 0 {
		goto Z
	}
aa:
	bC = m.G1
	if bC == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bM = m.G1
	if bM == 1 {
		q = h
		r = n
		s = o
		t = C
		u = p
		v = 4
		goto a
	}
	goto J
T:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	bn = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ac = bm
	ad = bn
	I = bo
	aw = bp
	goto U
ac:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = af
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	goto d
V:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ax = bw
	goto W
X:
	by = m.G0
	ae = by - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = I
	af = ae
	goto Y
Z:
	m.StepsLeft = b - 1
	bA = Fn7409(m, ac, ad, I)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ac
	}
	goto aa
ab:
	m.G0 = af + 16
	goto d
K:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
L:
	m.StepsLeft = b - 1
	Fn3989(m, D, 16829635)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		q = D
		r = P
		s = Q
		t = R
		u = S
		v = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	ap = 16985213
M:
	aq = K + q
	ar = ap
	goto m
L:
	ap = 16985214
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
	bB = Fn7409(m, R, S, o)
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
	Z = 16782995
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
	ca = Fn7409(m, Y, Z, z)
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
	cp = Fn7534(m, h, 16992368, 3)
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
	af = 16819397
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
	cN = Fn7409(m, ae, af, E)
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
		s = 16985213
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
func Fn5508(m *base.Module, l0 int32, l1 int32) int32 {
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
	cn = *(*int32)(unsafe.Add(a, _consts[16]))
	I = cn
	goto Q
R:
	aU = 0
	m.StepsLeft = b - 1
	Fn3962(m, I, 16964780, aU)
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
	aV = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aV
	J = aV
	goto W
X:
	aW = 0
	m.StepsLeft = b - 1
	ct = Fn4428(m, J, aW, 32794, 1610612736, aW, 16)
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
	Fn4438(m)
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
	cy = Fn4561(m, v)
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
	cO = Fn7914(m, am)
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
	c8 = *(*int32)(unsafe.Add(a, _consts[16]))
	ax = c8
	ay = K
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3962(m, ax, 16957968, ay)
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
	dG = *(*int32)(unsafe.Add(a, _consts[16]))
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
	dI = Fn4419(m)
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
	Fn4420(m, aA, 16784114, e)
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
	dN = Fn4561(m, P)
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
	Fn4421(m)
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
	Fn4584(m, d5)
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
	en = *(*int32)(unsafe.Add(a, _consts[16]))
	aK = en
	aL = R
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn3962(m, aK, 16957968, aL)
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
func Fn5554(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aU = Fn5404(m, c, n)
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
	a0 = Fn3538(m, u)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[41]))
	G = a5
	goto y
z:
	m.StepsLeft = b - 1
	Fn3962(m, G, 16888684, 0)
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
func Fn5956(m *base.Module, l0 int32, l1 int32) int32 {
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
	aO = 18734448
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	aP = *(*int32)(unsafe.Add(a, uint32(I+8)))
	J = *(*int32)(unsafe.Add(a, _consts[14]))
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
	a8 = Fn8606(m, n, y, z, A, 10, N)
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
	R = *(*int32)(unsafe.Add(a, _consts[14]))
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
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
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
	Fn4009(m, h, 16829485, 16789348, g)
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
func Fn6170(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, br, bs, bt, bu, bv, n, bw, bx, by, bz, bA, bB, bC, aP, c int32
	var h, t, o, i, j, bD, bE, bF, bG, bH, bI, bJ, u, bK, D, bL int32
	var aQ, aR, aA, bM, aS, ad, bN, bO, bP, bQ, bR, ae, bS, bT, bU, bV int32
	var e, aT, aU, af, bW, bX, bY, bZ, b0, b1, b2, v, b3, b4, aV, b5 int32
	var E, w, b6, aW, b7, aX, b8, b9, x, ca, aY, cb, aB, aZ, aC, ag int32
	var cc, cd, a0, ce, ah, cf, ai, aD, cg, ch, ci, F, G, cj, ck, cl int32
	var aj, cm, cn, co, cp, a1, a2, a3, cq, cr, aE, cs, ct, cu, H, I int32
	var J, K, cv, cw, cx, cy, cz, cA, ak, cB, cC, cD, a4, cE, a5, cF int32
	var a6, y, p, cG, L, cH, a7, cI, cJ, cK, cL, cM, a8, cN, cO, al int32
	var a9, cP, aF, cQ, cR, cS, cT, cU, cV, cW, cX, ba, cY, cZ, aG, c0 int32
	var bb, c1, c2, aH, c3, c4, c5, c6, c7, c8, bc, c9, da, db, bd, be int32
	var dc, k, dd, de, df, f, z, bf, bg, bh, A, aI, q, l, dg, am int32
	var d, dh, di, dj, B, an, dk, dl, dm, aJ, bi, dn, bj, N, g, ao int32
	var do, ap, aq, aK, dp, bk, dq, dr, ds, dt, du, aL, dv, dw, dx, ar int32
	var aM, as, dy, dz, dA, dB, dC, dD, dE, aN, dF, bl, dG, dH, at, dI int32
	var bm, dJ, dK, bn, bo, dL, dM, dN, dO, dP, dQ, aO, dR, dS, dT, bp int32
	var dU, bq, O, C, P, Q, R, S, T, dV, au, U, av, aw, ax, ay int32
	var az, dW, dX, dY, V, W, X, Y, Z, aa, ab, ac, dZ, d0, d1, d2 int32
	var d3, d4, r, d5, d6, d7 int32
	s = 0
	br = m.G1
	if br == 2 {
		goto l
	}
	aP = l0
	c = l1
	h = s
	t = s
	o = s
	i = s
	j = s
m:
	bD = m.G1
	if bD == 2 {
		goto n
	}
	u = s
o:
	bK = m.G1
	if bK != 0 {
		goto p
	}
	D = base.B2i32(c == 0)
q:
	bL = m.G1
	if bL == 0 {
		goto r
	}
	aA = D
s:
	bM = m.G1
	aS = 0
	if base.B2i32(bM == aS)|base.B2i32(u == aS) != 0 {
		goto t
	}
	a5 = aA
u:
	cF = m.G1
	if cF == 0 {
		goto v
	}
	y = a5
	p = t
w:
	cG = m.G1
	if cG == 0 {
		goto x
	}
	L = o
y:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(u == 1) != 0 {
		goto z
	}
	k = j
A:
	dd = m.G1
	if dd == 0 {
		goto B
	}
	bh = y
	A = h
	aI = p
	q = L
	l = i
C:
	dg = m.G1
	if dg == 0 {
		goto D
	}
	B = bh
	an = aI
E:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(u == 2) != 0 {
		goto F
	}
	aJ = A
G:
	if B == aJ {
		goto H
	}
	bi = an
I:
	dn = m.G1
	if dn != 0 {
		goto J
	}
	bj = bi
K:
	N = B
	g = bj
	ao = an
d:
	do = m.G1
	if do == 0 {
		goto L
	}
	aq = N
	aK = ao
M:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(u == 3) != 0 {
		goto N
	}
	bq = c
O:
	O = aq
	C = bq
	P = g
	Q = aK
	R = q
	S = l
	T = k
c:
	dV = m.G1
	if dV == 0 {
		goto P
	}
	au = O
	U = C
	av = P
	aw = Q
	ax = R
	ay = S
	az = T
e:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(u == 4) != 0 {
		goto Q
	}
R:
	dY = m.G1
	if dY == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 28
	bv = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	by = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aP = bw
	c = bC
	h = by
	t = bx
	o = bz
	i = bA
	j = bB
	goto m
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = ac
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ab
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 28
	m.StepsLeft = b
	return 0
n:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	u = bJ
	goto o
p:
	D = aP
	goto q
r:
	if D != 0 {
		au = D
		U = c
		av = h
		aw = t
		ax = o
		ay = i
		az = j
		goto e
	}
	if c&3 != 0 {
		au = D
		U = c
		av = h
		aw = t
		ax = o
		ay = i
		az = j
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = base.B2i32(aQ&31 != 5)
	if aQ&31 != 5 {
		au = aR
		U = c
		av = h
		aw = t
		ax = o
		ay = i
		az = j
		goto e
	}
	aA = aR
	goto s
t:
	ad = 0
	bN = m.G1
	if bN == 2 {
		goto T
	}
	e = c
	aT = ad
	aU = ad
	af = ad
U:
	bW = m.G1
	if bW == 2 {
		goto V
	}
	v = ad
W:
	b3 = m.G1
	if b3 == 0 {
		goto X
	}
	E = aT
	w = aU
Y:
	b6 = m.G1
	if E != 0 {
		goto Z
	}
	aW = 1
aa:
	if aW != 0 {
		goto ab
	}
	aC = E
	ag = af
ac:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(v == 1) != 0 {
		goto ad
	}
	ah = aC
ae:
	cf = m.G1
	if cf == 0 {
		goto af
	}
	ai = ah
	aD = ag
f:
	cg = m.G1
	if cg == 0 {
		goto ag
	}
	F = ai
	G = aD
ah:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(v == 2) != 0 {
		goto ai
	}
	aj = e
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
al:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(v == 3) != 0 {
		goto am
	}
an:
	cp = m.G1
	if cp == 0 {
		goto ao
	}
	a1 = aj
	a2 = F
	a3 = G
ap:
	cq = m.G1
	if cq == 0 {
		goto aq
	}
	aE = a1
ar:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(v == 4) != 0 {
		goto as
	}
at:
	cu = m.G1
	if cu == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cE = m.G1
	if cE == 1 {
		V = aA
		W = c
		X = h
		Y = t
		Z = o
		aa = i
		ab = j
		ac = 0
		goto a
	}
	a5 = a4
	goto u
T:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 16
	bR = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(ae)))
	bT = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	e = bS
	aT = bV
	aU = bT
	af = bU
	goto U
b:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = K
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = H
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = J
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 16
	a4 = 0
	goto g
V:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	v = b2
	goto W
X:
	b4 = m.G0
	aV = b4 - 16
	m.G0 = aV
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	E = base.B2i32(uint32(b5&532676608) < 12582912)
	w = aV
	goto Y
Z:
	aW = b6
	goto aa
ab:
	b7 = m.G1
	aX = 0
	if base.B2i32(b7 == aX)|base.B2i32(v == aX) != 0 {
		goto av
	}
	x = E
aw:
	ca = m.G1
	if ca == 0 {
		goto ax
	}
	aZ = af
ay:
	aC = x
	ag = aZ
	goto ac
av:
	m.StepsLeft = b - 1
	b8 = Fn4254(m, e)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		H = e
		I = E
		J = af
		K = 0
		goto b
	}
	x = b8
	goto aw
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(x+12)))
	cb = base.B2i32(aY != 1)
	if aY != 1 {
		ai = x
		aD = cb
		goto f
	}
	m.StepsLeft = b - 1
	aB = Fn3534(m, x)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		ai = x
		aD = aB
		goto f
	}
	aZ = aB
	goto ay
ad:
	m.StepsLeft = b - 1
	cd = Fn7584(m, e)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	ce = m.G1
	if ce == a0 {
		H = e
		I = aC
		J = ag
		K = a0
		goto b
	}
	ah = cd
	goto ae
af:
	if ah == 0 {
		a1 = e
		a2 = ah
		a3 = ag
		goto ap
	}
	m.G0 = w + 16
	a4 = e
	goto g
ag:
	ch = *(*int32)(unsafe.Add(a, _consts[57]))
	ci = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	F = ci
	G = ch
	goto ah
ai:
	m.StepsLeft = b - 1
	ck = Fn7629(m, e)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		H = e
		I = F
		J = G
		K = 2
		goto b
	}
	aj = ck
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(w))) = F
	goto al
am:
	m.StepsLeft = b - 1
	Fn3962(m, G, 16995502, w)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		H = aj
		I = F
		J = G
		K = 3
		goto b
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	cr = *(*int32)(unsafe.Add(a, _consts[16]))
	aE = cr
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3962(m, aE, 16867560, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		H = aE
		I = a2
		J = a3
		K = 4
		goto b
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	y = base.B2i32(a6 <= 0)
	p = a6
	goto w
x:
	if y != 0 {
		O = y
		C = c
		P = h
		Q = p
		R = o
		S = i
		T = j
		goto c
	}
	L = c + 16
	goto y
z:
	a7 = 0
	cI = m.G1
	if cI == 2 {
		goto az
	}
	al = c
	a9 = a7
aA:
	cP = m.G1
	if cP != 0 {
		goto aB
	}
	aF = 0
aC:
	cQ = m.G1
	cR = m.G1
	if cR == 2 {
		goto aD
	}
	ba = a7
aE:
	if base.B2i32(cQ == 0)|base.B2i32(ba == 0) != 0 {
		goto aF
	}
	aG = al
aG:
	c0 = m.G1
	if c0 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	be = 1
	dc = m.G1
	if dc == be {
		V = y
		W = c
		X = h
		Y = p
		Z = L
		aa = i
		ab = j
		ac = be
		goto a
	}
	k = bd
	goto A
aI:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = al
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = aF
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	bd = 0
	goto h
az:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(a8)))
	cO = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	al = cN
	a9 = cO
	goto aA
aB:
	aF = a9
	goto aC
aD:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	ba = cX
	goto aE
aF:
	m.StepsLeft = b - 1
	cY = Fn3537(m, al)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aI
	}
	aG = cY
	goto aG
aH:
	if aG < 0 {
		aH = aF
		goto i
	}
	bb = aG & 16777215
	c1 = *(*int32)(unsafe.Add(a, _consts[12]))
	if c1 <= bb {
		aH = 0
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bb<<4)+uint32(_consts[13])))
	aH = c2
i:
	bd = aH
	goto h
B:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if de&32 != 0 {
		goto aJ
	}
	f = L
aK:
	z = f + p
	if uint32(z) <= uint32(f) {
		O = y
		C = c
		P = f
		Q = p
		R = f
		S = z
		T = k
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z-1))))
	bg = base.B2i32(bf != 47)
	if bf != 47 {
		O = bg
		C = c
		P = f
		Q = p
		R = f
		S = z
		T = k
		goto c
	}
	bh = bg
	A = f
	aI = z
	q = f
	l = z
	goto C
aJ:
	df = *(*int32)(unsafe.Add(a, uint32(L)))
	f = df
	goto aK
D:
	am = aI
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = am - 1
	if uint32(d) <= uint32(A) {
		N = d
		g = A
		ao = am
		goto d
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(am-2))))
	if dh == 47 {
		am = d
		goto aL
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if di == 47 {
		goto aM
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dj&532676608) < 12582912 {
		goto aN
	}
	B = d
	an = d + 1
	goto E
aM:
	N = d
	g = d
	ao = d
	goto d
aN:
	N = d
	g = d
	ao = d
	goto d
F:
	m.StepsLeft = b - 1
	dl = Fn7078(m, k, A, B, l)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		V = B
		W = c
		X = A
		Y = an
		Z = q
		aa = l
		ab = k
		ac = 2
		goto a
	}
	aJ = dl
	goto G
H:
	bi = B
	goto I
J:
	bj = aJ
	goto K
L:
	ap = g + base.B2i32(g == q)&base.B2i32(uint32(g) < uint32(l))
	if l == ap {
		O = N
		C = c
		P = g
		Q = ap
		R = q
		S = l
		T = k
		goto c
	}
	aq = ap - q
	aK = ap
	goto M
N:
	bk = 0
	dq = m.G1
	if dq == 2 {
		goto aO
	}
	ar = c
	aM = bk
	as = aq
aP:
	dy = m.G1
	if dy == 2 {
		goto aQ
	}
	aN = bk
aR:
	dF = m.G1
	bl = 0
	if base.B2i32(dF == bl)|base.B2i32(aN == bl) != 0 {
		goto aS
	}
	at = as
aT:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(aN == 1) != 0 {
		goto aU
	}
aV:
	dK = m.G1
	if dK == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dU = m.G1
	if dU == 1 {
		V = aq
		W = c
		X = g
		Y = aK
		Z = q
		aa = l
		ab = k
		ac = 3
		goto a
	}
	bq = bp
	goto O
aO:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 12
	du = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(aL)))
	dw = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	ar = dv
	aM = dw
	as = dx
	goto aP
k:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bo
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ar
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bn
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 12
	bp = 0
	goto j
aQ:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aN = dE
	goto aR
aS:
	m.StepsLeft = b - 1
	dG = Fn7591(m, ar, aM, as)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		bn = as
		bo = 0
		goto k
	}
	at = dG
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn7577(m, at, ar)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dJ = m.G1
	if dJ == bm {
		bn = at
		bo = bm
		goto k
	}
	goto aV
aW:
	bp = at
	goto j
P:
	m.StepsLeft = b
	return C
Q:
	m.StepsLeft = b - 1
	Fn3965(m, U, 5)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		V = au
		W = U
		X = av
		Y = aw
		Z = ax
		aa = ay
		ab = az
		ac = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aw = Fn5837(m, p, 19, 36)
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
	aE = Fn5837(m, r, 21, 32)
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
func Fn6232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, al, am, i, k int32
	var e, l, o, p, q, an, ao, ap, aq, ar, as, at, r, au, av, n int32
	var aw, y, ax, ay, b, az, z, A, B, C, D, E, aA, aB, g, F int32
	var aC, G, H, aD, I, s, aE, aF, t, u, v, w, aG, aH, J, aI int32
	var c, aJ, x, K, L, N, O, P, Q, R, aK, S, aL, aM, T, U int32
	var V, W, X, Y, aN, aO, aP, aQ, aR, aS, h, aT, aU, aV int32
	var Z, aW, aX, aa, aY, aZ, a0 int64
	j = 0
	ab = m.G1
	if ab == 2 {
		goto b
	}
	i = l0
	k = l1
	e = l2
	l = j
	o = j
	p = j
	q = j
c:
	an = m.G1
	if an == 2 {
		goto d
	}
	r = j
e:
	au = m.G1
	if au == 0 {
		goto f
	}
	n = k
g:
	aw = m.G1
	y = 0
	if base.B2i32(aw == y)|base.B2i32(r == y) != 0 {
		goto h
	}
	b = l
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	g = n
	F = b
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	t = F
	u = o
	v = p
	w = q
m:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	c = t
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 28
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+20))
	al = *(*int32)(unsafe.Add(a, uint32(f)+24))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = ag
	k = am
	e = ah
	l = ai
	o = aj
	p = ak
	q = al
	goto c
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = Y
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = X
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 28
	m.StepsLeft = d
	return 0
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	r = at
	goto e
f:
	if k != 0 {
		g = k
		F = l
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(i+204)))
	n = av
	goto g
h:
	m.StepsLeft = d - 1
	ax = Fn5837(m, n, 43, 36)
	a = m.M
	d = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		T = n
		U = l
		V = o
		W = p
		X = q
		Y = 0
		goto a
	}
	b = ax
	goto i
j:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = Z
	*(*int64)(unsafe.Add(a, uint32(b+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	z = 12
	aW = *(*int64)(unsafe.Add(a, uint32(e+z)))
	*(*int64)(unsafe.Add(a, uint32(b+z))) = aW
	A = 4
	B = e + A
	aX = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b+A))) = aX
	C = i + 208
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D + E
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = e
	*(*int32)(unsafe.Add(a, uint32(b+20))) = D
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA&32767 | aB<<15
	*(*int32)(unsafe.Add(a, uint32(b+28))) = E
	m.StepsLeft = d
	return b
l:
	G = g + 32
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		goto q
	}
	I = g
r:
	s = g + 28
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aE + 1
	aF = *(*int32)(unsafe.Add(a, uint32(i+204)))
	t = s
	u = aF
	v = I
	w = G
	goto m
q:
	aD = *(*int32)(unsafe.Add(a, uint32(H+28)))
	I = aD
	goto r
n:
	m.StepsLeft = d - 1
	aH = Fn5837(m, u, 43, 36)
	a = m.M
	d = m.StepsLeft
	J = 1
	aI = m.G1
	if aI == J {
		T = g
		U = t
		V = u
		W = v
		X = w
		Y = J
		goto a
	}
	c = aH
	goto o
p:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aa
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aa
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	x = 12
	K = e + x
	aY = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(c+x))) = aY
	L = 4
	N = e + L
	aZ = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = aZ
	O = i + 208
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P + Q
	R = 32
	*(*int32)(unsafe.Add(a, uint32(c+R))) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	S = 28
	*(*int32)(unsafe.Add(a, uint32(c+S))) = Q
	*(*int32)(unsafe.Add(a, uint32(v+R))) = c
	*(*int32)(unsafe.Add(a, uint32(c+24))) = e
	*(*int32)(unsafe.Add(a, uint32(c+20))) = P
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aL&32767 | aK<<15
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(aM+S))) = c
	a0 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(g+x))) = a0
	m.StepsLeft = d
	return g
}
func Fn6388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, _consts[27]))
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
	bh = Fn4417(m, J)
	a = m.M
	b = m.StepsLeft
	am = bh
L:
	m.StepsLeft = b - 1
	Fn4512(m, am, d)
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
	ar = *(*int32)(unsafe.Add(a, _consts[14]))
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
	I = *(*int32)(unsafe.Add(a, _consts[14]))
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
	bg = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn6376(m, i, k)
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
	bx = *(*int32)(unsafe.Add(a, _consts[58]))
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
	bO = Fn8454(m, w, S, 2)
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
	cx = Fn8809(m, q, l, D, y, z, A, B, aK)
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
	cB = Fn8810(m, E, l, D, y, z, A, B, W)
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
func Fn6481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, P, Q, R, S, T, e, U, V, W, X, Y, Z, aa, b, j int32
	var p, q, B, r, C, ab, ac, ad, ae, af, ag, ah, s, ai, aj, k int32
	var l, n, ak, D, al, am, an, ao, ap, t, aq, ar, as, o, u, v int32
	var at, au, av, aw, ax, ay, az, aA, E, F, aB, aC, G, aD, aE, aF int32
	var aG, aH, aI, aJ, w, aK, aL, aM, H, aN, h, aO, f, x, aP, aQ int32
	var y, I, J, c, z, aR, A, aS, aT, K, aU, L, N, O, aV, aW int32
	var aX, aY, aZ, a0, g, a1, a2, a3 int32
	i = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	b = l0
	j = l1
	p = l2
	q = l3
	B = i
	r = i
	C = i
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	s = i
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	l = B
	n = C
i:
	ak = m.G1
	D = 0
	if base.B2i32(ak == D)|base.B2i32(s == D) != 0 {
		goto j
	}
	h = r
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	z = l
m:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(s == 1) != 0 {
		goto n
	}
	K = h
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 28
	T = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = U
	j = aa
	p = V
	q = W
	B = X
	r = Y
	C = Z
	goto e
b:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = O
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 28
	m.StepsLeft = d
	return 0
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	s = ah
	goto g
h:
	aj = m.G0
	k = aj - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 2
	l = k + 12
	n = k
	goto i
j:
	al = m.G1
	if al == 2 {
		goto q
	}
	o = b
	u = j
	v = l
r:
	at = m.G1
	au = m.G1
	if au == 2 {
		goto s
	}
	E = 0
t:
	if base.B2i32(at == 0)|base.B2i32(E == 0) != 0 {
		goto u
	}
	G = o
v:
	aD = m.G1
	if aD == 0 {
		H = G
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aN = m.G1
	if aN == 1 {
		L = l
		N = r
		O = 0
		goto b
	}
	h = H
	goto k
q:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 12
	ap = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+4))
	as = *(*int32)(unsafe.Add(a, uint32(t)+8))
	o = aq
	u = ar
	v = as
	goto r
w:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
	H = 0
	goto c
s:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	E = aA
	goto t
u:
	F = 1
	m.StepsLeft = d - 1
	aB = Fn8684(m, o, u, F, v)
	a = m.M
	d = m.StepsLeft
	aC = m.G1
	if aC == F {
		goto w
	}
	G = aB
	goto v
l:
	f = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if h == 0 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if x == 0 {
		goto y
	}
	if x&3 != 0 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if aP&8223 != 8195 {
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ&31 != 28 {
		c = b
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if y == 0 {
		c = b
		goto a
	}
	if y&3 != 0 {
		c = b
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if I&31 != 3 {
		c = b
		goto a
	}
	if I&8192 != 0 {
		goto B
	}
	J = b
C:
	c = J
a:
	z = c
	goto m
x:
	c = f
	goto a
y:
	c = f
	goto a
z:
	c = f
	goto a
A:
	c = f
	goto a
B:
	J = f
	goto C
n:
	A = 1
	m.StepsLeft = d - 1
	aS = Fn6411(m, h, b, z, 10, j, p, q, A)
	a = m.M
	d = m.StepsLeft
	aT = m.G1
	if aT == A {
		L = z
		N = h
		O = A
		goto b
	}
	K = aS
	goto o
p:
	m.G0 = n + 16
	m.StepsLeft = d
	return K
}
func Fn6664(m *base.Module, l0 int32) int32 {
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
	if z == 18068736 {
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
	Fn3988(m, d, 18068736)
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
	a6 = *(*int32)(unsafe.Add(a, _consts[59]))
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
	a9 = Fn7908(m, 16873830, 7)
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
	*(*int32)(unsafe.Add(a, _consts[59])) = S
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
	bh = Fn5714(m, C)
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
	bB = *(*int32)(unsafe.Add(a, _consts[26]))
	D = bB
	E = ar ^ w - ar
	goto ad
ae:
	V = 1
	m.StepsLeft = b - 1
	bD = Fn3221(m, D, V, V)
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
	cb = Fn8618(m, H, Z, aa, ab, aA)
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
	Fn3989(m, x, 16873810)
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
func Fn6892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = af
	a0 = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	ag = Fn8556(m, a0)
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
	Fn8570(m, c, ak, -1)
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
	bn = Fn4714(m, o, D)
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
	bt = Fn4714(m, s, V)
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
	bH = Fn5846(m, t)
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
	aB = 3847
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
	aB = 3846
	goto an
ao:
	aC = 3845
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
	bT = Fn6856(m, y, G, g)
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
	Fn8570(m, H, 0, aE)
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
	Fn3962(m, aa, 16829066, 0)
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
func Fn6969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[14]))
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
	bw = Fn6913(m, c, A)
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
	bW = Fn7591(m, E, ad, F)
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
	Fn7577(m, G, E)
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
	Fn8570(m, J, 0, aO)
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
	Fn3962(m, ak, 16909283, 0)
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
func Fn7017(m *base.Module, l0 int32, l1 int32) int32 {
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
	bJ = *(*int32)(unsafe.Add(a, _consts[36]))
	X = bJ
	goto R
S:
	m.StepsLeft = b - 1
	bL = Fn3032(m, X, C)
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
	cq = Fn7591(m, G, ac, H)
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
	Fn7577(m, I, G)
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
	cG = Fn3046(m, k, y)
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
	Fn3962(m, ah, 16909283, 0)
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
func Fn7157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = Fn9833(m, 44)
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
	a4 = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, 18102288, c, w)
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
	a9 = Fn7154(m, e, n, ae, ae, k)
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
	Fn7127(m, be)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn9834(m, d)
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
	Fn9834(m, d)
	a = m.M
	b = m.StepsLeft
	goto f
N:
	bj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn7127(m, bj)
	a = m.M
	b = m.StepsLeft
	goto a
O:
	bi = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn9834(m, bi)
	a = m.M
	b = m.StepsLeft
	goto a
P:
	bh = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn7127(m, bh)
	a = m.M
	b = m.StepsLeft
	goto a
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn7127(m, bg)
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
	Fn9834(m, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, H)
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
	Fn9834(m, G)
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
	g = Fn9833(m, 44)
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
func Fn7208(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, W, X, Y, Z, aa, q, ab, ac, ad, c, g, D, ae, af, ag int32
	var ah, ai, aj, ak, k, al, e, am, an, E, F, G, h, i, ao, r int32
	var H, ap, I, aq, ar, as, J, at, K, au, l, av, aw, ax, ay, az int32
	var aA, s, aB, aC, aD, L, N, n, aE, aF, aG, aH, aI, aJ, aK, t int32
	var aL, u, aM, O, v, w, aN, P, Q, aO, aP, f, aQ, aR, aS, R int32
	var aT, S, aU, T, U, aV, aW, aX, aY, aZ, a0, x, a1, a2, a3, V int32
	var a4, a5, j, o, p, a6, a7, a8, y, z, A, B, a9, ba, bb, bc int32
	var bd, be, C, bf, bg, bh int32
	d = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	c = l0
	g = d
	D = d
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	k = d
h:
	al = m.G1
	if al != 0 {
		goto i
	}
	e = base.B2i32(c == 0)
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	G = d
	h = g
	i = e
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
n:
	ap = m.G1
	I = 0
	if base.B2i32(ap == I)|base.B2i32(k == I) != 0 {
		goto o
	}
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
r:
	as = m.G1
	if as == 0 {
		goto s
	}
	l = c
t:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	a5 = m.G1
	if a5 == 0 {
		goto w
	}
	j = l
	o = h
	p = i
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	a8 = m.G1
	if a8 == 0 {
		goto z
	}
	m.StepsLeft = b
	return
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = ab
	g = ad
	D = ac
	goto f
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = B
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
	m.StepsLeft = b
	return
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	k = ak
	goto h
i:
	e = D
	goto j
k:
	if e != 0 {
		j = c
		o = g
		p = e
		goto a
	}
	if c&3 != 0 {
		j = c
		o = g
		p = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 12 {
		j = c
		o = g
		p = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	G = F
	h = E
	i = F
	goto l
m:
	r = G
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 18074364 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if H != 0 {
		r = H
		goto A
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn3988(m, i, 18074364)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		y = c
		z = h
		A = i
		B = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	J = c + 20
	if h&1 != 0 {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	K = at
C:
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	l = au
	goto t
B:
	K = J
	goto C
u:
	aw = m.G1
	if aw == 2 {
		goto D
	}
	L = d
	N = d
	n = l
E:
	aE = m.G1
	if aE == 2 {
		goto F
	}
	t = d
G:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	v = L
	w = N
I:
	aN = m.G1
	P = 0
	if base.B2i32(aN == P)|base.B2i32(t == P) != 0 {
		goto J
	}
	f = v
K:
	aQ = m.G1
	if aQ == 0 {
		goto L
	}
M:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(t == 1) != 0 {
		goto N
	}
	S = w
O:
	aU = m.G1
	if aU == 0 {
		goto P
	}
c:
	V = 1
	a4 = m.G1
	if a4 == V {
		y = l
		z = h
		A = i
		B = V
		goto b
	}
	goto v
D:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	L = aD
	N = aC
	n = aB
	goto E
d:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = U
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	goto c
F:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	t = aK
	goto G
H:
	u = n + 256
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	O = aM | 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(O)
	v = u
	w = O
	goto I
J:
	Q = 1
	m.StepsLeft = b - 1
	aO = Fn4444(m, Q, 16)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == Q {
		T = v
		U = 0
		goto d
	}
	f = aO
	goto K
L:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 42949672960
	goto M
N:
	m.StepsLeft = b - 1
	aS = Fn4444(m, 10, 4)
	a = m.M
	b = m.StepsLeft
	R = 1
	aT = m.G1
	if aT == R {
		T = f
		U = R
		goto d
	}
	S = aS
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(n+276))) = f
	goto c
w:
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn3989(m, j, 16828005)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		y = j
		z = o
		A = p
		B = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ca, cb, cc, cd, ce, f, cf, cg, ch, ci, cj, ck, cl, c, g int32
	var e, a3, ao, a4, a5, cm, cn, co, cp, cq, cr, cs, h, ct, cu, ap int32
	var O, A, o, cv, cw, P, cx, Q, cy, a6, R, cz, aq, p, a7, a8 int32
	var a9, ba, ar, bb, bc, bd, as, be, bf, cA, B, at, au, av, cB, i int32
	var cC, bg, cD, aw, bh, S, ax, T, cE, bi, q, cF, cG, cH, cI, cJ int32
	var j, cK, cL, cM, cN, cO, cP, cQ, ay, C, az, bj, bk, U, V, cR int32
	var cS, cT, cU, cV, cW, cX, W, cY, cZ, bl, X, Y, c0, c1, Z, c2 int32
	var bm, bn, c3, c4, D, c5, bo, aa, c6, bp, c7, bq, c8, r, c9, br int32
	var da, bs, aA, aB, db, dc, dd, aC, de, aD, aE, aF, aG, aH, df, dg int32
	var dh, di, dj, dk, k, dl, dm, dn, bt, do, bu, l, d, bv, dp, ab int32
	var bw, dq, aI, s, dr, ac, ds, dt, du, dv, dw, E, dx, dy, dz, dA int32
	var dB, ad, ae, F, bx, by, dC, dD, dE, dF, dG, dH, dI, aJ, dJ, dK int32
	var aK, bz, aL, aM, dL, bA, bB, dM, dN, G, dO, aN, dP, dQ, bC, dR int32
	var dS, dT, bD, bE, bF, bG, dU, dV, dW, dX, dY, dZ, H, d0, d1, d2 int32
	var bH, bI, d3, I, d4, d5, d6, d7, d8, d9, bJ, ea, eb, af, aO, ec int32
	var ed, ee, ef, eg, eh, ei, ej, bK, ek, el, bL, em, en, eo, ep, eq int32
	var er, es, bM, et, eu, ev, bN, ew, ag, ex, bO, ey, ez, eA, eB, eC int32
	var aP, eD, eE, eF, ah, aQ, bP, eG, eH, eI, eJ, eK, eL, eM, bQ, eN int32
	var eO, aR, eP, bR, eQ, eR, bS, eS, eT, eU, eV, eW, eX, eY, aS, eZ int32
	var e0, e1, bT, e2, aT, e3, aU, e4, bU, bV, bW, e5, ai, aj, ak, aV int32
	var aW, e6, al, e7, e8, e9, fa, fb, J, fc, fd, fe, ff, fg, am, an int32
	var K, bX, bY, fh, fi, fj, fk, fl, fm, fn, aX, fo, fp, aY, bZ, aZ int32
	var a0, fq, b0, b1, fr, fs, L, ft, a1, fu, fv, b2, fw, fx, fy, b3 int32
	var b4, b5, b6, fz, fA, fB, fC, fD, fE, N, fF, fG, fH, b7, fI, a2 int32
	var fJ, fK, fL, b8, b9, fM, t, u, v, w, x, y, fN, fO, fP, fQ int32
	var fR, fS, n, fT, fU, fV int32
	z = 0
	ca = m.G1
	if ca == 2 {
		goto p
	}
	c = l0
	g = l1
	e = l2
	a3 = z
	ao = z
	a4 = z
	a5 = z
q:
	cm = m.G1
	if cm == 2 {
		goto r
	}
	h = z
s:
	ct = m.G1
	if ct == 0 {
		goto t
	}
	O = a3
	A = a4
	o = a5
u:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	au = O
	av = ao
w:
	cB = m.G1
	if cB == 0 {
		goto x
	}
	S = au
	ax = av
	T = A
y:
	cE = m.G1
	bi = 0
	if base.B2i32(cE == bi)|base.B2i32(h == bi) != 0 {
		goto z
	}
	bu = ax
A:
	l = S
	d = bu
	bv = T
B:
	dp = m.G1
	if dp == 0 {
		goto C
	}
	aI = c
	s = bv
D:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	I = aI
F:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	ag = g
H:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	aT = l
J:
	e3 = m.G1
	if e3 == 0 {
		goto K
	}
	ai = I
	aj = ag
	ak = aT
	aV = d
	aW = s
L:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	a2 = ai
N:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
	b8 = ak
P:
	b9 = b8
Q:
	fM = m.G1
	if fM == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 28
	ce = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = cf
	g = cl
	e = cg
	a3 = ch
	ao = ci
	a4 = cj
	a5 = ck
	goto q
a:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = y
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = o
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 28
	m.StepsLeft = b
	return 0
r:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	h = cs
	goto s
t:
	cu = m.G0
	ap = cu - 16
	m.G0 = ap
	O = base.B2i32(e <= 0)
	A = ap
	o = ap
	goto u
v:
	if O != 0 {
		ai = c
		aj = g
		ak = O
		aV = ao
		aW = A
		goto L
	}
	if c&3 == 0 {
		p = c
		goto b
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cw == 0 {
		goto S
	}
	P = c + 1
	if P&3 == 0 {
		p = P
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cx == 0 {
		B = P
		goto c
	}
	Q = c + 2
	if Q&3 == 0 {
		p = Q
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cy == 0 {
		B = Q
		goto c
	}
	a6 = 3
	R = c + a6
	if R&a6 == 0 {
		p = R
		goto b
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cz == 0 {
		B = R
		goto c
	}
	aq = c + 4
	if aq&3 != 0 {
		B = aq
		goto c
	}
	p = aq
b:
	a7 = p - 5
	a8 = p - 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 4
	ba = a7 + a9
	ar = a8 + a9
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	bc = -2139062144
	if (16843008-bb|bb)&bc == bc {
		a7 = ba
		a8 = ar
		goto T
	}
	bd = ba
	as = ar
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = 1
	bf = bd + be
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cA != 0 {
		bd = bf
		as = as + be
		goto U
	}
	B = bf
c:
	at = B - c
V:
	au = at
	av = base.B2i32(at == 0)
	goto w
S:
	at = 0
	goto V
x:
	if av == 0 {
		goto W
	}
X:
	aw = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	bh = A - (aw+15)&-16
	m.G0 = bh
	l = aw
	d = bh
	bv = A
	goto B
Z:
	S = i
	ax = cD
	T = o + 12
	goto y
aa:
	cD = base.B2i32(1023 < uint32(i))
	if 1023 < uint32(i) {
		goto Z
	}
	aw = i
	goto Y
W:
	i = au
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(i+(c-1)))))
	if cC != 48 {
		goto aa
	}
	bg = i - 1
	if bg != 0 {
		i = bg
		goto ab
	}
	goto X
z:
	q = 0
	cF = m.G1
	if cF == 2 {
		goto ac
	}
	ay = T
	C = S
	az = q
	bj = q
	bk = q
	U = q
	V = q
ad:
	cR = m.G1
	if cR == 2 {
		goto ae
	}
	W = q
af:
	cY = m.G1
	if cY == 0 {
		goto ag
	}
	X = bj
	Y = bk
ah:
	c0 = m.G1
	if c0 == 0 {
		goto ai
	}
	Z = ay
aj:
	c2 = m.G1
	bm = 0
	if base.B2i32(c2 == bm)|base.B2i32(W == bm) != 0 {
		goto ak
	}
al:
	c4 = m.G1
	if c4 == 0 {
		goto am
	}
	D = Z
an:
	c5 = m.G1
	if c5 == 0 {
		goto ao
	}
	aa = X
ap:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(W == 1) != 0 {
		goto aq
	}
	r = aa
ar:
	c9 = m.G1
	if c9 == 0 {
		goto as
	}
	aA = U
	aB = V
at:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(W == 2) != 0 {
		goto au
	}
	aC = D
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
		t = c
		u = g
		v = S
		w = ax
		x = T
		y = 0
		goto a
	}
	bu = bt
	goto A
ac:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 28
	cJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = cK
	C = cQ
	az = cL
	bj = cM
	bk = cN
	U = cO
	V = cP
	goto ad
d:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aH
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aG
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 28
	bt = 0
	goto e
ae:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	W = cX
	goto af
ag:
	cZ = m.G0
	bl = cZ - 16
	m.G0 = bl
	X = base.B2i32(0 <= C)
	Y = bl
	goto ah
ai:
	if X != 0 {
		D = ay
		goto an
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[16]))
	Z = c1
	goto aj
ak:
	bn = 0
	m.StepsLeft = b - 1
	Fn3962(m, Z, 16964780, bn)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		aD = Z
		aE = X
		aF = U
		aG = V
		aH = bn
		goto d
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bo = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bo
	aa = bo
	goto ap
aq:
	bp = 0
	m.StepsLeft = b - 1
	c7 = Fn4428(m, aa, bp, 32794, 1610612736, bp, 16)
	a = m.M
	b = m.StepsLeft
	bq = 1
	c8 = m.G1
	if c8 == bq {
		aD = D
		aE = aa
		aF = U
		aG = V
		aH = bq
		goto d
	}
	r = c7
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4438(m)
	a = m.M
	b = m.StepsLeft
	br = r + 12
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(da)
	bs = r + 4
	*(*int64)(unsafe.Add(a, uint32(bs))) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	aA = br
	aB = bs
	goto at
au:
	m.StepsLeft = b - 1
	dc = Fn4561(m, C)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aD = D
		aE = r
		aF = aA
		aG = aB
		aH = 2
		goto d
	}
	aC = dc
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = C
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(az)
	m.G0 = Y + 16
	bt = aC
	goto e
C:
	if e != 0 {
		goto ax
	}
ay:
	ab = l + (e ^ -1)
	if ab == 0 {
		goto f
	}
	if ab == 0 {
		goto f
	}
	base.MemoryCopy(m, e+d, c+e+1, ab)
f:
	bw = l + d - 1
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(dq)
	aI = bw
	s = ab
	goto D
ax:
	base.MemoryCopy(m, d, c, e)
	goto ay
E:
	ac = 0
	ds = m.G1
	if ds == 2 {
		goto az
	}
	ad = d
	ae = g
	F = ac
	bx = ac
	by = ac
aA:
	dC = m.G1
	if dC == 2 {
		goto aB
	}
	aJ = ac
aC:
	dJ = m.G1
	if dJ == 0 {
		goto aD
	}
	aL = bx
	aM = by
aE:
	dL = m.G1
	bA = 0
	if base.B2i32(dL == bA)|base.B2i32(aJ == bA) != 0 {
		goto aF
	}
	G = ae
aG:
	dO = m.G1
	if dO != 0 {
		goto aH
	}
	aN = base.B2i32(F == 0)
aI:
	dP = m.G1
	if dP == 0 {
		goto aJ
	}
aK:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(aJ == 1) != 0 {
		goto aL
	}
aM:
	dS = m.G1
	if dS == 0 {
		goto aN
	}
g:
	dT = m.G1
	if dT == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bI = 1
	d3 = m.G1
	if d3 == bI {
		t = aI
		u = g
		v = l
		w = d
		x = s
		y = bI
		goto a
	}
	I = bH
	goto F
az:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 20
	dw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(E)))
	dy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ad = dx
	ae = dB
	F = dy
	bx = dz
	by = dA
	goto aA
i:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bG
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aM
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 20
	bH = 0
	goto h
aB:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aJ = dI
	goto aC
aD:
	dK = m.G0
	aK = dK - 16
	m.G0 = aK
	if F != 0 {
		goto aP
	}
	bz = aK + 12
aQ:
	aL = aK
	aM = bz
	goto aE
aP:
	bz = 0
	goto aQ
aF:
	bB = 0
	m.StepsLeft = b - 1
	dM = Fn3250(m, ad, -1, aM, bB, ae, 7)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bE = ae
		bF = F
		bG = bB
		goto i
	}
	G = dM
	goto aG
aH:
	aN = F
	goto aI
aJ:
	if aN != 0 {
		goto g
	}
	if G != 2 {
		goto g
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4010(m, ad)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dR = m.G1
	if dR == bC {
		bE = G
		bF = aN
		bG = bC
		goto i
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.G0 = aL + 16
	if G == 2 {
		goto aR
	}
	bD = G
aS:
	bH = bD
	goto h
aR:
	bD = 1
	goto aS
G:
	d5 = m.G1
	if d5 == 2 {
		goto aT
	}
	af = 10
	aO = s
aU:
	ec = m.G1
	ed = m.G1
	if ed == 2 {
		goto aV
	}
	bK = 0
aW:
	if base.B2i32(ec == 0)|base.B2i32(bK == 0) != 0 {
		goto aX
	}
	bL = af
aY:
	em = m.G1
	if em == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ew = m.G1
	if ew == 1 {
		t = I
		u = g
		v = l
		w = d
		x = s
		y = 2
		goto a
	}
	ag = bN
	goto H
aT:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bJ)))
	eb = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	af = ea
	aO = eb
	goto aU
a0:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = af
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aO
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 8
	bN = 0
	goto j
aV:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bK = ej
	goto aW
aX:
	m.StepsLeft = b - 1
	ek = Fn5878(m, af, aO)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto a0
	}
	bL = ek
	goto aY
aZ:
	bN = bL
	goto j
I:
	bO = 0
	ey = m.G1
	if ey == 2 {
		goto a1
	}
	ah = I
	aQ = ag
	bP = bO
a2:
	eG = m.G1
	if eG == 2 {
		goto a3
	}
	bQ = bO
a4:
	eN = m.G1
	if eN == 0 {
		goto a5
	}
	aR = bP
a6:
	eP = m.G1
	bR = 0
	if base.B2i32(eP == bR)|base.B2i32(bQ == bR) != 0 {
		goto a7
	}
	bS = ah
a8:
	eS = m.G1
	if eS == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e2 = m.G1
	if e2 == 1 {
		t = I
		u = ag
		v = l
		w = d
		x = s
		y = 3
		goto a
	}
	aT = bT
	goto J
a1:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(aP)))
	eE = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ah = eD
	aQ = eE
	bP = eF
	goto a2
ba:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ah
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 12
	bT = 0
	goto k
a3:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bQ = eM
	goto a4
a5:
	eO = *(*int32)(unsafe.Add(a, _consts[60]))
	aR = eO
	goto a6
a7:
	m.StepsLeft = b - 1
	eQ = Fn6839(m, aR, ah, aQ)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		goto ba
	}
	bS = eQ
	goto a8
a9:
	bT = bS
	goto k
K:
	aU = o + 12
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if e4 == 0 {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aU)))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(aU))) = bV
	if bU == bV {
		goto l
	}
	bW = bU + 4
	e5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(bW))) = 0
	m.StepsLeft = b - 1
	Fn4584(m, e5)
	a = m.M
	b = m.StepsLeft
l:
	b9 = aT
	goto Q
M:
	al = 0
	e7 = m.G1
	if e7 == 2 {
		goto bb
	}
	am = ai
	an = aj
	K = al
	bX = al
	bY = al
bc:
	fh = m.G1
	if fh == 2 {
		goto bd
	}
	aX = al
be:
	fo = m.G1
	if fo == 0 {
		goto bf
	}
	aZ = bX
	a0 = bY
bg:
	fq = m.G1
	b0 = 0
	if base.B2i32(fq == b0)|base.B2i32(aX == b0) != 0 {
		goto bh
	}
	L = an
bi:
	ft = m.G1
	if ft != 0 {
		goto bj
	}
	a1 = base.B2i32(K == 0)
bk:
	fu = m.G1
	if fu == 0 {
		goto bl
	}
bm:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(aX == 1) != 0 {
		goto bn
	}
bo:
	fx = m.G1
	if fx == 0 {
		goto bp
	}
m:
	fy = m.G1
	if fy == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fI = m.G1
	if fI == 1 {
		t = ai
		u = aj
		v = ak
		w = aV
		x = aW
		y = 4
		goto a
	}
	a2 = b7
	goto N
bb:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 20
	fb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(J)))
	fd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	am = fc
	an = fg
	K = fd
	bX = fe
	bY = ff
	goto bc
o:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = b6
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(N))) = am
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = a0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 20
	b7 = 0
	goto n
bd:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	aX = fn
	goto be
bf:
	fp = m.G0
	aY = fp - 16
	m.G0 = aY
	if K != 0 {
		goto br
	}
	bZ = aY + 12
bs:
	aZ = aY
	a0 = bZ
	goto bg
br:
	bZ = 0
	goto bs
bh:
	b1 = 0
	m.StepsLeft = b - 1
	fr = Fn3250(m, am, -1, a0, b1, an, 7)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		b4 = an
		b5 = K
		b6 = b1
		goto o
	}
	L = fr
	goto bi
bj:
	a1 = K
	goto bk
bl:
	if a1 != 0 {
		goto m
	}
	if L != 2 {
		goto m
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn4010(m, am)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	fw = m.G1
	if fw == b2 {
		b4 = L
		b5 = a1
		b6 = b2
		goto o
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	m.G0 = aZ + 16
	if L == 2 {
		goto bt
	}
	b3 = L
bu:
	b7 = b3
	goto n
bt:
	b3 = 1
	goto bu
O:
	m.StepsLeft = b - 1
	fK = Fn6871(m, a2, 3)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		t = a2
		u = aj
		v = ak
		w = aV
		x = aW
		y = 5
		goto a
	}
	b8 = fK
	goto P
R:
	m.G0 = o + 16
	m.StepsLeft = b
	return b9
}
func Fn7772(m *base.Module, l0 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(aZ) <= uint32(D) {
		S = q
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[5]))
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
	a8 = Fn7641(m, g)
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
	bc = Fn7629(m, g)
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
	bg = Fn7497(m, h, F)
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
	bp = Fn3537(m, c)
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
	bs = *(*int32)(unsafe.Add(a, _consts[12]))
	if bs <= ax {
		W = 0
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ax<<4)+uint32(_consts[13])))
	W = bt
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	ay = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bu = *(*int32)(unsafe.Add(a, _consts[3]))
	K = W
	v = ay
	L = c + 16
	X = bu
	Y = ay + 1
	goto B
C:
	m.StepsLeft = b - 1
	bw = Fn7496(m, X, 0, Y, K)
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
func Fn7928(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, am, an, ao, ap, aq, w, ar, as, at, au, d, P, Q, R, av int32
	var aw, ax, ay, az, aA, aB, h, aC, aD, S, T, c, x, f, aE, y int32
	var aF, U, aG, z, F, G, aH, V, W, aI, aJ, aK, aL, aM, aN, aO int32
	var g, aP, aQ, aR, aS, aT, aU, aV, X, aW, Y, aX, aY, aZ, Z, a0 int32
	var a1, aa, ab, a2, a3, a4, a5, a6, a7, ac, a8, a9, ba, bb, bc, ad int32
	var bd, i, be, ae, j, e, bf, bg, af, bh, ag, bi, s, bj, bk, bl int32
	var k, bm, A, bn, B, ah, H, I, bo, bp, bq, J, l, br, ai, aj int32
	var ak, t, n, u, bs, al, C, K, bt, bu, D, bv, bw, bx, L, N int32
	var O, by, bz, bA, o, p, q, r, bB, bC, bD, bE, bF, bG, E, bH int32
	var bI, bJ int32
	v = 0
	am = m.G1
	if am == 2 {
		goto g
	}
	d = l0
	P = v
	Q = v
	R = v
h:
	av = m.G1
	if av == 2 {
		goto i
	}
	h = v
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	c = P
	x = Q
	f = R
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	y = x
n:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	G = y
p:
	aH = m.G1
	V = 0
	if base.B2i32(aH == V)|base.B2i32(h == V) != 0 {
		goto q
	}
	i = G
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	ae = c
t:
	j = ae
	e = i
u:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	ag = d
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	s = ag
y:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	k = j
A:
	bm = m.G1
	if bm == 0 {
		goto B
	}
	A = s
C:
	bn = m.G1
	if bn == 0 {
		goto D
	}
	H = A
	I = k
E:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	bq = m.G1
	if bq == 0 {
		goto H
	}
	J = H
	l = I
I:
	br = m.G1
	if br == 0 {
		goto J
	}
	ak = J
K:
	t = ak
	n = l
	u = e
b:
	bs = m.G1
	if bs == 0 {
		goto L
	}
	al = t
	C = n
	K = u
M:
	bt = m.G1
	if bt == 0 {
		goto N
	}
	D = al
O:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
Q:
	bx = m.G1
	if bx == 0 {
		goto R
	}
	L = D
	N = C
	O = K
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
T:
	bA = m.G1
	if bA == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	au = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = ar
	P = at
	Q = au
	R = as
	goto h
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = r
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = f
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	m.StepsLeft = b
	return 0
i:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	h = aB
	goto j
k:
	aD = m.G0
	S = aD - 16
	m.G0 = S
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	c = T
	x = base.B2i32(T&255 == 14)
	f = S
	goto l
m:
	if x != 0 {
		t = d
		n = c
		u = x
		goto b
	}
	y = base.B2i32(c == 0)
	goto n
o:
	if y != 0 {
		F = y
		goto d
	}
	U = c & 3
	if U != 0 {
		F = U
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	z = aG&31 - 5
	switch z {
	case 0:
		j = c
		e = z
		goto u
	default:
		F = z
	case 15:
		t = d
		n = c
		u = z
		goto b
	}
d:
	G = F
	goto p
q:
	W = 0
	aI = m.G1
	if aI == 2 {
		goto V
	}
	g = c
W:
	aP = m.G1
	if aP == 2 {
		goto X
	}
	X = W
Y:
	aW = m.G1
	if aW != 0 {
		goto Z
	}
	Y = base.B2i32(g == 0)
aa:
	aX = m.G1
	if aX == 0 {
		goto ab
	}
ac:
	aZ = m.G1
	Z = 0
	if base.B2i32(aZ == Z)|base.B2i32(X == Z) != 0 {
		goto ad
	}
	aa = g
ae:
	ab = aa
af:
	a2 = m.G1
	if a2 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bd = m.G1
	if bd == 1 {
		o = d
		p = c
		q = G
		r = 0
		goto a
	}
	i = ad
	goto r
V:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	g = aO
	goto W
ah:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + ac
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = g
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + ac
	ad = 0
	goto e
X:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	X = aV
	goto Y
Z:
	Y = W
	goto aa
ab:
	if Y != 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if aY&31 == 5 {
		ab = g
		goto af
	}
f:
	goto ac
ad:
	m.StepsLeft = b - 1
	a0 = Fn6065(m, g, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto ah
	}
	aa = a0
	goto ae
ag:
	ad = ab
	goto e
s:
	if i == 2 {
		al = d
		C = c
		K = i
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	ae = i
	goto t
v:
	m.StepsLeft = b - 1
	bg = Fn7900(m, j, 0)
	a = m.M
	b = m.StepsLeft
	af = 1
	bh = m.G1
	if bh == af {
		o = d
		p = j
		q = e
		r = af
		goto a
	}
	ag = bg
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	s = f + 8 | 1
	goto y
z:
	m.StepsLeft = b - 1
	bk = Fn7481(m, 18697976, s)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		o = s
		p = j
		q = e
		r = 2
		goto a
	}
	k = bk
	goto A
B:
	if k != 0 {
		A = base.B2i32(k&1 == 0)
		goto C
	}
	t = s
	n = 2
	u = e
	goto b
D:
	if A != 0 {
		J = A
		l = k
		goto I
	}
	B = *(*int32)(unsafe.Add(a, uint32(k&-2)))
	ah = base.B2i32(B&255 == 14)
	if B&255 == 14 {
		t = ah
		n = B
		u = e
		goto b
	}
	H = ah
	I = B
	goto E
F:
	m.StepsLeft = b - 1
	Fn3982(m, 16846666, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		o = H
		p = I
		q = e
		r = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if l&2 != 0 {
		L = J
		N = l
		O = e
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = base.B2i32(ai&31 != 20)
	if ai&31 != 20 {
		L = aj
		N = l
		O = e
		goto c
	}
	ak = aj
	goto K
L:
	m.G0 = f + 16
	m.StepsLeft = b
	return n
N:
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	D = bu
	goto O
P:
	m.StepsLeft = b - 1
	Fn3962(m, D, 16860219, f)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		o = D
		p = C
		q = K
		r = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn3982(m, 16846666, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		o = L
		p = N
		q = O
		r = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = 18082768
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
	Fn3988(m, I, n)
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
	Fn3989(m, f, am)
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
	ca = *(*int32)(unsafe.Add(a, _consts[61]))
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
	cc = Fn6044(m, i, P)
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
	ck = Fn6044(m, X, i)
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
	Fn8570(m, ah, 0, aY)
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
	Fn3962(m, av, 16871100, 0)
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
func Fn8195(m *base.Module, l0 int32) int32 {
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
	bF = Fn8606(m, A, T, U, V, 10, as)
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
	az = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = az
	aa = az
	ab = Z
	goto ae
af:
	aB = 0
	m.StepsLeft = e - 1
	cd = Fn8604(m, aa, Y, D, aB)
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
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if cO&32 != 0 {
		goto p
	}
	aL = 0
	if base.B2i32(aK == aL) == base.B2i32(f == aL) {
		h = d
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cP = *(*int32)(unsafe.Add(a, _consts[3]))
	if aM == cP {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[31]))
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
	cS = Fn8592(m, f, 3)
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
	dr = Fn8731(m, i, 3345, ah, ah)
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
	ak = 16830242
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
	Fn4006(m, aj, ak, 16787816)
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
func Fn8269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, a3, a4, a5, a6, a7, k, a8, a9, ba, bb, bc, bd, f, g, p int32
	var P, al, am, be, bf, bg, bh, bi, bj, bk, l, bl, bm, an, B, h int32
	var bn, C, ao, D, q, d, bo, ap, Q, bp, aq, R, bq, br, bs, bt int32
	var bu, S, bv, bw, bx, r, ar, as, by, bz, bA, bB, bC, bD, bE, at int32
	var bF, au, bG, E, F, bH, av, T, bI, bJ, i, bK, U, aw, bL, ax int32
	var ay, bM, bN, bO, bP, bQ, bR, V, bS, bT, bU, az, bV, G, bW, W int32
	var bX, H, s, X, Y, I, aA, t, J, n, bY, u, bZ, Z, b0, b1 int32
	var v, b2, aB, b3, b4, b5, b6, b7, b8, b9, e, ca, cb, cc, cd, ce int32
	var cf, cg, aC, ch, aD, ci, cj, ck, aE, cl, cm, aF, aG, cn, co, cp int32
	var cq, cr, cs, aH, ct, cu, cv, cw, cx, aI, cy, c, cz, aJ, cA, cB int32
	var aK, aa, aL, cC, K, aM, cD, cE, aN, ab, aO, cF, ac, aP, aQ, ad int32
	var ae, L, cG, af, ag, ah, cH, aR, cI, cJ, cK, cL, cM, cN, cO, aS int32
	var cP, cQ, cR, cS, cT, cU, cV, aT, cW, cX, ai, cY, aU, aV, cZ, c0 int32
	var c1, c2, c3, c4, c5, aW, c6, c7, c8, c9, da, db, dc, j, aX, aY int32
	var dd, de, aZ, w, N, df, a0, aj, dg, a1, a2, ak, dh, di, dj, x int32
	var y, z, A, dk, dl, dm, dn, do, dp, o, dq, dr, ds int32
	O = 0
	a3 = m.G1
	if a3 == 2 {
		goto m
	}
	f = l0
	g = l1
	p = l2
	P = l3
	al = O
	am = O
n:
	be = m.G1
	if be == 2 {
		goto o
	}
	l = O
p:
	bl = m.G1
	if bl == 0 {
		goto q
	}
	B = al
	h = am
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	D = f
	q = g
	d = B
t:
	bo = m.G1
	if bo == 0 {
		goto u
	}
	Q = D
v:
	bp = m.G1
	aq = 0
	if base.B2i32(bp == aq)|base.B2i32(l == aq) != 0 {
		goto w
	}
	G = Q
x:
	bW = m.G1
	if bW == 0 {
		goto y
	}
	W = G
c:
	bX = m.G1
	if bX == 0 {
		goto z
	}
	t = W
	J = q
	n = d
d:
	bY = m.G1
	if bY == 0 {
		goto A
	}
	u = J
B:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
	v = t
D:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
	c = u
F:
	cz = m.G1
	if cz != 0 {
		goto G
	}
	if c == 2 {
		j = v
		aX = c
		aY = n
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&8192 != 0 {
		goto I
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aK = cA
	aa = cB
J:
	aL = 2
	if aa == 0 {
		K = aL
		goto e
	}
	if aa <= 0 {
		K = aL
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aK+0)))
	K = cC
e:
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM&8192 != 0 {
		goto K
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aN = cD
	ab = cE
L:
	aO = 2
	if ab == 0 {
		ac = aO
		goto f
	}
	if ab <= 1 {
		ac = aO
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	ac = cF
f:
	aP = K
	aQ = ac
M:
	ad = aP
	ae = n
	L = aQ
g:
	cG = m.G1
	if cG == 0 {
		goto N
	}
	af = ad
	ag = L
	ah = ae
O:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(l == 3) != 0 {
		goto P
	}
Q:
	dc = m.G1
	if dc == 0 {
		goto R
	}
	j = af
	aX = ag
	aY = ah
H:
	dd = m.G1
	if dd == 0 {
		goto S
	}
	ak = aX
T:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(l == 4) != 0 {
		goto U
	}
V:
	dj = m.G1
	if dj == 0 {
		goto W
	}
	m.StepsLeft = b
	return
m:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 24
	a7 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = a8
	g = bd
	p = a9
	P = ba
	al = bb
	am = bc
	goto n
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = A
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 24
	m.StepsLeft = b
	return
o:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	l = bk
	goto p
q:
	bm = m.G0
	an = bm - 32
	m.G0 = an
	B = base.B2i32(g&1 == 0)
	h = an
	goto r
s:
	if B != 0 {
		t = f
		J = g
		n = B
		goto d
	}
	C = g >> 1
	if C == 0 {
		af = f
		ag = g
		ah = C
		goto O
	}
	if f&1 == 0 {
		t = f
		J = g
		n = C
		goto d
	}
	ao = f >> 1
	D = base.B2i32(ao != -1073741824)
	q = ao
	d = C
	goto t
u:
	if D != 0 {
		W = D
		goto c
	}
	ap = base.B2i32(d != -1)
	if d != -1 {
		W = ap
		goto c
	}
	Q = ap
	goto v
w:
	R = 0
	bq = m.G1
	if bq == 2 {
		goto X
	}
	r = 1073741824
	ar = R
	as = R
Y:
	by = m.G1
	if by == 2 {
		goto Z
	}
	at = R
aa:
	bF = m.G1
	if bF == 0 {
		goto ab
	}
	E = ar
	F = as
ac:
	bH = m.G1
	av = 0
	if base.B2i32(bH == av)|base.B2i32(at == av) != 0 {
		goto ad
	}
	i = E
ae:
	bK = m.G1
	if bK == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bV = m.G1
	if bV == 1 {
		x = Q
		y = q
		z = d
		A = 0
		goto a
	}
	G = az
	goto x
X:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 12
	bu = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	bw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(S)+8))
	r = bv
	ar = bw
	as = bx
	goto Y
ag:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(V))) = r
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = F
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 12
	az = 0
	goto h
Z:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	at = bE
	goto aa
ab:
	au = r >> 31
	bG = *(*int32)(unsafe.Add(a, _consts[26]))
	E = bG
	F = au ^ r - au
	goto ac
ad:
	T = 1
	m.StepsLeft = b - 1
	bI = Fn3221(m, E, T, T)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == T {
		goto ag
	}
	i = bI
	goto ae
af:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U&16384 != 0 {
		goto ah
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = F
	ax = U
	ay = 1
ai:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ay
	if r < 0 {
		goto aj
	}
ak:
	az = i
	goto h
ah:
	aw = U&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	ax = aw
	ay = F
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(i))) = ax & -8193
	goto ak
y:
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	ad = G
	ae = d
	L = 1
	goto g
z:
	H = base.I32_div_s(q, d)
	s = q - d*H
	if 0 < d {
		goto al
	}
	if s <= 0 {
		X = H
		Y = s
		goto i
	}
am:
	X = H - 1
	Y = s + d
i:
	I = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = X<<(uint(I)%32) | I
	aA = Y << (uint(I) % 32)
	ad = aA
	ae = d
	L = aA | I
	goto g
al:
	if s < 0 {
		goto am
	}
	X = H
	Y = s
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = J
	u = h + 16
	goto B
C:
	Z = 1
	m.StepsLeft = b - 1
	b0 = Fn8594(m, t, 3713, Z, u)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == Z {
		x = t
		y = u
		z = n
		A = Z
		goto a
	}
	v = b0
	goto D
E:
	aB = 0
	b3 = m.G1
	if b3 == 2 {
		goto an
	}
	e = v
ao:
	ca = m.G1
	if ca == 2 {
		goto ap
	}
	aC = aB
aq:
	ch = m.G1
	if ch != 0 {
		goto ar
	}
	aD = base.B2i32(e == 0)
as:
	ci = m.G1
	if ci == 0 {
		goto at
	}
au:
	ck = m.G1
	aE = 0
	if base.B2i32(ck == aE)|base.B2i32(aC == aE) != 0 {
		goto av
	}
	aF = e
aw:
	aG = aF
ax:
	cn = m.G1
	if cn == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cy = m.G1
	if cy == 1 {
		x = v
		y = u
		z = n
		A = 2
		goto a
	}
	c = aI
	goto F
an:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	e = b9
	goto ao
az:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + aH
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = e
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aH
	aI = 0
	goto j
ap:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aC = cg
	goto aq
ar:
	aD = aB
	goto as
at:
	if aD != 0 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if cj&31 == 7 {
		aG = e
		goto ax
	}
k:
	goto au
av:
	m.StepsLeft = b - 1
	cl = Fn6065(m, e, 7, 16781379, 3361)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto az
	}
	aF = cl
	goto aw
ay:
	aI = aG
	goto j
G:
	aP = v
	aQ = c
	goto M
I:
	aK = c + 12
	aa = int32(uint32(aJ)>>15) & 127
	goto J
K:
	aN = c + 12
	ab = int32(uint32(aM)>>15) & 127
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	m.G0 = h + 32
	m.StepsLeft = b
	return
P:
	aR = 0
	cI = m.G1
	if cI == 2 {
		goto aA
	}
	aS = aR
aB:
	cP = m.G1
	if cP == 2 {
		goto aC
	}
	aT = aR
aD:
	cW = m.G1
	if cW == 0 {
		goto aE
	}
	ai = aS
aF:
	cY = m.G1
	aU = 0
	if base.B2i32(cY == aU)|base.B2i32(aT == aU) != 0 {
		goto aG
	}
aH:
	c0 = m.G1
	if c0 == 0 {
		goto aI
	}
aJ:
	db = m.G1
	if db == 1 {
		x = af
		y = ag
		z = ah
		A = 3
		goto a
	}
	goto Q
aA:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aS = cO
	goto aB
aK:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aV
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + aW
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ai
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + aW
	goto aJ
aC:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aT = cV
	goto aD
aE:
	cX = *(*int32)(unsafe.Add(a, _consts[62]))
	ai = cX
	goto aF
aG:
	aV = 0
	m.StepsLeft = b - 1
	Fn3962(m, ai, 16949946, aV)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aK
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	de = *(*int32)(unsafe.Add(a, _consts[1]))
	if j == 0 {
		goto l
	}
	if j&3 != 0 {
		goto l
	}
	w = j + 4
b:
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N == 0 {
		goto aL
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if df&8220 != 0 {
		goto aM
	}
	a1 = N
aN:
	a2 = a1
aO:
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	ak = de
	goto T
l:
	switch j {
	case 0:
		w = 18731348
		goto b
	default:
	case 2:
		goto aP
	case 6:
		goto aQ
	}
	if j&1 != 0 {
		goto aR
	}
	aZ = 18732892
aS:
	w = aZ
	goto b
aQ:
	w = 18731344
	goto b
aP:
	w = 18731340
	goto b
aR:
	aZ = 18731276
	goto aS
aL:
	a2 = 0
	goto aO
aM:
	a0 = N
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(a0+20)))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if dg&8220 != 0 {
		a0 = aj
		goto aT
	}
	a1 = aj
	goto aN
U:
	m.StepsLeft = b - 1
	Fn3962(m, ak, 16993862, h)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		x = j
		y = ak
		z = aY
		A = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8296(m *base.Module, l0 int32) {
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
	aE = Fn3291(m, b, 801)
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
	aJ = Fn8594(m, f, 37, A, h)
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
	aO = Fn5870(m, d)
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
func Fn8347(m *base.Module, l0 int32) int32 {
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
	bY = Fn6025(m, bX)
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
		B = 18731348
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
	aJ = 18732892
al:
	B = aJ
	goto b
aj:
	B = 18731344
	goto b
ai:
	B = 18731340
	goto b
ak:
	aJ = 18731276
	goto al
ae:
	m.StepsLeft = b - 1
	b0 = Fn8399(m, K, ae, 4621)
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
	if P == 18081392 {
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
	Fn3988(m, O, 18081392)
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
	ak = 16939562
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
	cJ = Fn7527(m, 120)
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
	Fn7414(m, v, aq, ak, T)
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
	as = 16986986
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
	dp = Fn7527(m, 120)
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
	Fn7414(m, y, ay, as, W)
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
	Fn8325(m, w, x, G, z)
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
	dM = Fn7534(m, z, 16940310, bg)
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
	Fn3989(m, H, 16783886)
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
func Fn8578(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, Q, R, S, T, U, V, W, f, X, Y, Z, aa, ab, ac, ad int32
	var n, ae, t, u, v, af, h, o, i, p, w, c, x, y, z, A int32
	var j, ag, B, ah, C, d, ai, aj, D, q, ak, E, F, G, g, H int32
	var e, r, al, k, am, I, J, an, ao, K, ap, aq, s, ar, L, as int32
	var at, N, O, au, av, aw, ax, ay, P, az, aA, aB, aC, aD int32
	l = 0
	Q = m.G1
	if Q == 2 {
		goto g
	}
	f = l0
h:
	X = m.G1
	if X == 2 {
		goto i
	}
	n = l
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
	u = l
	v = l
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	k = f
n:
	am = m.G1
	I = 0
	if base.B2i32(am == I)|base.B2i32(n == I) != 0 {
		goto o
	}
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	K = k
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	s = K
t:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
v:
	at = m.G1
	if at == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	f = W
	goto h
e:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + P
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = N
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + P
	m.StepsLeft = b
	return 0
i:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	n = ad
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(f+12)))
	u = base.B2i32(t == 0)
	v = t
	goto l
m:
	if u == 0 {
		goto x
	}
	q = f
y:
	if l1 != 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	E = q
	F = ak & 2097152
A:
	G = E + 8
	if F == 0 {
		e = G
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	if g == 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	e = g + 4
b:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == 2 {
		K = r
		goto r
	}
	m.StepsLeft = b
	return r
z:
	al = *(*int32)(unsafe.Add(a, _consts[41]))
	k = al
	goto n
x:
	o = f
	p = v
	h = o
	i = p
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = h + 8
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = x & 2097152
	if y != 0 {
		goto C
	}
	if c != 2 {
		d = w
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if D != 0 {
		o = i
		p = D
		h = o
		i = p
		goto B
	}
	q = i
	goto y
a:
	if x&2621440 != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj&8223 != 8194 {
		E = h
		F = y
		goto A
	}
	goto c
D:
	if c&1 != 0 {
		goto E
	}
	C = 18732892
F:
	d = C
	goto a
G:
	d = 18731344
	goto a
H:
	d = 18731340
	goto a
I:
	B = c + 4
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if ah != 2 {
		d = B
		goto a
	}
	goto c
C:
	z = 0
	if base.B2i32(c&3 == z)&base.B2i32(c != z) != 0 {
		goto I
	}
	switch c {
	case 0:
		j = 18731348
		goto d
	default:
	case 2:
		goto J
	case 6:
		goto K
	}
	if c&1 != 0 {
		goto L
	}
	A = 18732892
M:
	j = A
d:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if ag == 2 {
		goto c
	}
	switch c {
	case 0:
		d = 18731348
		goto a
	default:
		goto D
	case 2:
		goto H
	case 6:
		goto G
	}
K:
	j = 18731344
	goto d
J:
	j = 18731340
	goto d
L:
	A = 18731276
	goto M
E:
	C = 18731276
	goto F
f:
	switch g {
	case 0:
		e = 18731348
		goto b
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	if g&1 != 0 {
		goto P
	}
	H = 18732892
Q:
	e = H
	goto b
O:
	e = 18731344
	goto b
N:
	e = 18731340
	goto b
P:
	H = 18731276
	goto Q
o:
	J = 0
	m.StepsLeft = b - 1
	Fn3962(m, k, 16850012, J)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		N = k
		O = J
		goto e
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	s = aq
	goto t
u:
	m.StepsLeft = b - 1
	Fn3962(m, s, 16881025, 0)
	a = m.M
	b = m.StepsLeft
	L = 1
	as = m.G1
	if as == L {
		N = s
		O = L
		goto e
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ae = *(*int32)(unsafe.Add(a, _consts[63]))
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
	Fn4436(m, c, d)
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
func Fn8747(m *base.Module, l0 int32, l1 int32) int32 {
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
	ba = Fn8745(m, v, D, g, g, g, g, g, g)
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
	bg = Fn8745(m, v, H, W, G, I, I, I, I)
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
	J = 16845135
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
	bA = Fn8822(m, J, Z, aa)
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
	Fn4091(m, ac)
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
	K = 16845135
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
	b7 = Fn8822(m, K, af, ag)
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
	Fn4091(m, ai)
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
func Fn8909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, ag, ah, ai, aj, ak, al, v, am, an, w, x, j, y, z, A int32
	var ao, e, k, ap, g, aq, l, n, B, o, C, ar, D, E, F, h int32
	var G, c, H, p, I, f, as, at, au, av, q, J, K, L, d, N int32
	var O, r, P, Q, s, R, S, t, T, U, aw, V, W, ax, ay, az int32
	var aA, aB, aC, aD, X, aE, aF, aG, aH, aI, aJ, aK, Y, aL, aM, Z int32
	var aa, u, aN, ab, ac, aO, aP, aQ, aR, aS, aT, aU, ad, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var ae, i int64
	af = m.G1
	if af == 2 {
		goto b
	}
	v = 0
c:
	am = m.G1
	if am == 0 {
		goto d
	}
e:
	aw = m.G1
	V = 0
	if base.B2i32(aw == V)|base.B2i32(v == V) != 0 {
		goto f
	}
g:
	a1 = m.G1
	if a1 == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	m.StepsLeft = b
	return 0
b:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	v = al
	goto c
d:
	an = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(an+w)))
	j = *(*int32)(unsafe.Add(a, uint32(x+w)))
	y = 16
	z = *(*int32)(unsafe.Add(a, uint32(j+y)))
	ae = *(*int64)(unsafe.Add(a, uint32(z+y)))
	A = base.I32_wrap_i64(ae)
	if A&1 == 0 {
		goto j
	}
	e = base.I32_wrap_i64(int64(uint64(ae)>>40)) & 255
k:
	k = *(*int32)(unsafe.Add(a, uint32(z+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	if g&1 != 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	l = aq
m:
	n = 4
	B = l1 + n
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	C = 8
	ar = *(*int32)(unsafe.Add(a, uint32(j+C)))
	D = 16
	E = *(*int32)(unsafe.Add(a, uint32(j+D)))
	F = *(*int32)(unsafe.Add(a, uint32(l2+D)))
	h = 2
	G = o - F<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(B))) = G - n
	c = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	H = 28
	p = c - H
	I = l<<(uint(h)%32) + G
	f = I + k<<(uint(h)%32)
	as = *(*int32)(unsafe.Add(a, uint32(E+n)))
	if uint32(f+as<<(uint(h)%32)+H) < uint32(p) {
		goto n
	}
	goto e
j:
	ao = *(*int32)(unsafe.Add(a, uint32(A+4)))
	e = ao
	goto k
l:
	l = int32(uint32(g)>>1) & 7
	goto m
n:
	at = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	au = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	q = k - e
	if q <= 0 {
		goto a
	}
	J = q & 7
	K = 2
	if uint32(e-k) <= 4294967288 {
		goto o
	}
	P = 0
p:
	Q = 2
	s = o + (e<<(uint(K)%32) + l<<(uint(K)%32) + P<<(uint(Q)%32) - F<<(uint(Q)%32))
	R = J
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 2
	S = R - 1
	if S != 0 {
		s = s + 4
		R = S
		goto q
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	t = 8
	T = f + t
	*(*int32)(unsafe.Add(a, uint32(T))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(f+4))) = at
	*(*int64)(unsafe.Add(a, uint32(c-t))) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	U = 12
	*(*int32)(unsafe.Add(a, uint32(c-U))) = T
	*(*int32)(unsafe.Add(a, uint32(c-20))) = ar
	*(*int32)(unsafe.Add(a, uint32(c-24))) = f + U
	*(*int32)(unsafe.Add(a, uint32(c-16))) = au
	*(*int32)(unsafe.Add(a, uint32(l0+t))) = p
	m.StepsLeft = b
	return 10
o:
	L = 0
	d = I + e<<2
	N = L
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 8589934594
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	*(*int64)(unsafe.Add(a, uint32(d+24))) = i
	*(*int64)(unsafe.Add(a, uint32(d+16))) = i
	O = 8
	*(*int64)(unsafe.Add(a, uint32(d+O))) = i
	r = N - O
	if r != L-q&2147483640 {
		d = d + 32
		N = r
		goto r
	}
	if J == 0 {
		goto a
	}
	P = 0 - r
	goto p
f:
	W = 0
	ax = m.G1
	if ax == 2 {
		goto s
	}
	X = W
t:
	aE = m.G1
	if aE == 2 {
		goto u
	}
	Y = W
v:
	aL = m.G1
	if aL == 0 {
		goto w
	}
	u = X
x:
	aN = m.G1
	ab = 0
	if base.B2i32(aN == ab)|base.B2i32(Y == ab) != 0 {
		goto y
	}
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
B:
	a0 = m.G1
	if a0 == 1 {
		goto i
	}
	goto g
s:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	X = aD
	goto t
C:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + ad
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = u
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + ad
	goto B
u:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Y = aK
	goto v
w:
	aM = m.G0
	Z = aM - 16
	m.G0 = Z
	aa = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	u = aa
	goto x
y:
	ac = 1
	m.StepsLeft = b - 1
	Fn8566(m, u, ac)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == ac {
		goto C
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9108(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, i, d, e, f, g, h, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = b + 244
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(int64(i) | int64(int32(1)<<(uint(l0)%32)))
	d = *(*int32)(unsafe.Add(a, uint32(b+228)))
	if d == 0 {
		goto b
	}
	g = d
c:
	h = g + 16
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j | 4
a:
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(b+232)))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if f == 0 {
		goto a
	}
	g = f
	goto c
}
func Fn9211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[64]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[65]))))
	if az == 0 {
		goto Y
	}
	if h == 1 {
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[64]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(br+az<<4)+uint32(_consts[65]))))
	if aA == 0 {
		goto Z
	}
	if h == 2 {
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[64]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bt+aA<<4)+uint32(_consts[65]))))
	if aB == 0 {
		goto aa
	}
	if h == 3 {
		goto b
	}
	aC = 4
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[64]))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+aB<<(uint(aC)%32))+uint32(_consts[65]))))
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
	Fn9721(m, 16950255, 16908125, 365, 16855909)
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
func Fn9478(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[64]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[65]))))
	if aE == 0 {
		goto U
	}
	if n == 1 {
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[64]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bB+aE<<4)+uint32(_consts[65]))))
	if aF == 0 {
		goto V
	}
	if n == 2 {
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[64]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bD+aF<<4)+uint32(_consts[65]))))
	if aG == 0 {
		goto W
	}
	if n == 3 {
		goto d
	}
	aH = 4
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[64]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+aG<<(uint(aH)%32))+uint32(_consts[65]))))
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
	Fn9721(m, 16950255, 16908125, 365, 16855909)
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
	bW = Fn9205(m, z, p, S)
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
	Fn9195(m, W, X, V, d, 169)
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
	Fn9457(m, j, ag, k)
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
func Fn9501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b0 = Fn9150(m, z, aH, aH)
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
	cJ = Fn9150(m, C, 56, 4)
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
func Fn9585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9600(m, j, k, s)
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
	ao = Fn9209(m, F, an+F)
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
	aq = Fn9276(m, E, am, t+12)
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
	au = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	if au != I {
		f = g
		goto a
	}
	if uint32(e) < 4 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67])))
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
	f = base.B2i32(u+18097280 != 0)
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
	aB = *(*int32)(unsafe.Add(a, _consts[16]))
	p = aB
	goto q
r:
	m.StepsLeft = b - 1
	Fn3962(m, p, 16995001, c)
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
	aG = *(*int32)(unsafe.Add(a, _consts[16]))
	w = aG
	goto w
x:
	m.StepsLeft = b - 1
	Fn3962(m, w, 16861504, 0)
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
func Fn9594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, az, aA, aB, aC, aD, f, aE, aF, aG, aH, aI, aJ, aK, aL, E int32
	var u, F, q, U, G, V, H, aM, aN, aO, aP, aQ, aR, aS, h, aT int32
	var aU, W, X, I, v, c, aV, Y, d, Z, aa, e, aW, aX, aY, w int32
	var aZ, x, y, a0, ab, a1, a2, a3, a4, a5, J, a6, a7, a8, z, K int32
	var L, a9, ba, bb, bc, bd, be, bf, bg, ac, ad, bh, bi, ae, bj, bk int32
	var bl, bm, bn, bo, bp, N, bq, br, bs, af, bt, r, bu, bv, s, ag int32
	var bw, bx, ah, by, ai, aj, bz, bA, ak, bB, A, B, bC, bD, bE, bF int32
	var bG, bH, O, bI, bJ, bK, C, P, Q, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, al, am, bT, bU, an, bV, bW, bX, bY, bZ, b0, b1, R, b2, b3 int32
	var b4, ao, b5, i, b6, b7, t, ap, b8, b9, ca, aq, D, cb, cc, cd int32
	var ar, S, as, at, T, au, av, aw, ce, cf, ax, ay, cg, ch, ci, cj int32
	var j, k, l, n, o, ck, cl, cm, cn, co, cp, g, cq, cr, cs int32
	var ct, cu int64
	_ = ch
	p = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	E = l0
	u = l1
	F = l2
	q = l3
	U = p
	G = p
	V = p
	H = p
e:
	aM = m.G1
	if aM == 2 {
		goto f
	}
	h = p
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	I = E
	v = U
	c = V
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	Y = H
k:
	d = I
	Z = v
	aa = G
	e = Y
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = m.G1
	if aW == 0 {
		goto m
	}
	x = Z
	y = aa
n:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(h == ab) != 0 {
		goto o
	}
	r = x
p:
	bu = m.G1
	bv = m.G1
	if bv != 0 {
		goto q
	}
	s = base.B2i32(q == 0)
r:
	if s != 0 {
		goto s
	}
	ag = 1
t:
	if ag != 0 {
		goto u
	}
	aj = s
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	A = r
	B = aj
x:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	i = A
z:
	b6 = m.G1
	b7 = m.G1
	if b7 != 0 {
		goto A
	}
	t = base.B2i32(q == 0)
B:
	if t != 0 {
		goto C
	}
	ap = 1
D:
	if ap != 0 {
		goto E
	}
	D = t
F:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	cd = m.G1
	if cd == 0 {
		goto I
	}
	as = d
	at = e
J:
	T = as
	au = i
	av = D
	aw = at
K:
	ce = m.G1
	cf = m.G1
	if cf != 0 {
		goto L
	}
	ax = base.B2i32(q == 0)
M:
	if ax != 0 {
		goto N
	}
	ay = 1
O:
	if ay != 0 {
		goto P
	}
Q:
	cj = m.G1
	if cj == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 32
	aD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = aE
	u = aL
	F = aF
	q = aG
	U = aH
	G = aJ
	V = aI
	H = aK
	goto e
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = o
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 32
	m.StepsLeft = b
	return
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	h = aS
	goto g
h:
	aU = m.G0
	W = aU - 32
	m.G0 = W
	X = *(*int32)(unsafe.Add(a, uint32(E+220)))
	I = X
	v = base.B2i32(X == 0)
	c = W
	goto i
j:
	if v != 0 {
		T = I
		au = v
		av = G
		aw = H
		goto K
	}
	Y = 0
	goto k
m:
	ct = *(*int64)(unsafe.Add(a, uint32(d+4)))
	*(*int64)(unsafe.Add(a, uint32(c+8))) = ct
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(d+4)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cu
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX<<(uint(w)%32) | w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aY<<(uint(w)%32) | w
	aZ = *(*int32)(unsafe.Add(a, _consts[68]))
	x = c + 20
	y = aZ
	goto n
o:
	a1 = m.G1
	if a1 == 2 {
		goto T
	}
	z = 3
	K = x
	L = y
U:
	a9 = m.G1
	ba = m.G1
	if ba == 2 {
		goto V
	}
	ac = 0
W:
	if base.B2i32(a9 == 0)|base.B2i32(ac == 0) != 0 {
		goto X
	}
	ae = z
Y:
	bj = m.G1
	if bj == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bt = m.G1
	if bt == 1 {
		j = d
		k = x
		l = y
		n = e
		o = 0
		goto a
	}
	r = af
	goto p
T:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	z = a6
	K = a7
	L = a8
	goto U
aa:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ad
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(N))) = z
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	af = 0
	goto b
V:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ac = bg
	goto W
X:
	ad = 0
	m.StepsLeft = b - 1
	bh = Fn6055(m, z, K, L, ad)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto aa
	}
	ae = bh
	goto Y
Z:
	af = ae
	goto b
q:
	s = y
	goto r
s:
	ag = bu
	goto t
u:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 1) != 0 {
		goto ab
	}
	ai = s
ac:
	aj = ai
	goto v
ab:
	m.StepsLeft = b - 1
	bx = Fn6046(m, r)
	a = m.M
	b = m.StepsLeft
	ah = 1
	by = m.G1
	if by == ah {
		j = d
		k = r
		l = s
		n = e
		o = ah
		goto a
	}
	ai = bx
	goto ac
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	bA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bA == 1 {
		goto ad
	}
	ak = 18740552
ae:
	bB = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = c + 16
	B = bB
	goto x
ad:
	ak = 18740556
	goto ae
y:
	bD = m.G1
	if bD == 2 {
		goto af
	}
	C = 1
	P = A
	Q = B
ag:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto ah
	}
	al = 0
ai:
	if base.B2i32(bL == 0)|base.B2i32(al == 0) != 0 {
		goto aj
	}
	an = C
ak:
	bV = m.G1
	if bV == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b5 = m.G1
	if b5 == 1 {
		j = d
		k = A
		l = B
		n = e
		o = 2
		goto a
	}
	i = ao
	goto z
af:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	C = bI
	P = bJ
	Q = bK
	goto ag
am:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = am
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(R))) = C
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	ao = 0
	goto c
ah:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	al = bS
	goto ai
aj:
	am = 0
	m.StepsLeft = b - 1
	bT = Fn6055(m, C, P, Q, am)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto am
	}
	an = bT
	goto ak
al:
	ao = an
	goto c
A:
	t = B
	goto B
C:
	ap = b6
	goto D
E:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 3) != 0 {
		goto an
	}
	aq = t
ao:
	D = aq
	goto F
an:
	m.StepsLeft = b - 1
	b9 = Fn6046(m, i)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		j = d
		k = i
		l = t
		n = e
		o = 3
		goto a
	}
	aq = b9
	goto ao
G:
	m.StepsLeft = b - 1
	Fn3044(m, u, e, i)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		j = d
		k = i
		l = D
		n = e
		o = 4
		goto a
	}
	goto H
I:
	ar = e + 1
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S != 0 {
		d = S
		Z = i
		aa = D
		e = ar
		goto l
	}
	as = S
	at = ar
	goto J
L:
	ax = T
	goto M
N:
	ay = ce
	goto O
P:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 5) != 0 {
		goto ap
	}
aq:
	goto Q
ap:
	m.StepsLeft = b - 1
	ch = Fn6046(m, u)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		j = T
		k = au
		l = av
		n = aw
		o = 5
		goto a
	}
	goto aq
R:
	m.G0 = c + 32
	goto S
}
func Fn9660(m *base.Module, l0 int32, l1 int32) int32 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aD
	n = g
b:
	m.G0 = c - -64
	m.StepsLeft = e
	return n
t:
	*(*int32)(unsafe.Add(a, _consts[47])) = l
	n = -1
	goto b
}
func Fn9761(m *base.Module, l0 float64) float64 {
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
