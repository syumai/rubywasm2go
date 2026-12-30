package p141

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p131"
	"math"
	"unsafe"
)

func Fn91(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, L, N, O, P, Q, k, R, S, T, c, f, C, U, V, W int32
	var X, Y, Z, aa, l, ab, d, ac, ad, D, E, F, g, h, ae, t int32
	var G, af, H, ag, ah, ai, I, aj, u, ak, al, n, J, v, am, an int32
	var K, ao, w, ap, i, o, p, aq, ar, as, x, y, z, A, at, au int32
	var av, aw, ax, ay, q, az, aA, aB int32
	var aC, e, r, s, B int64
	j = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	c = l0
	f = j
	C = j
	e = 0
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	l = j
f:
	ab = m.G1
	if ab != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	F = j
	g = f
	h = d
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
l:
	af = m.G1
	H = 0
	if base.B2i32(af == H)|base.B2i32(l == H) != 0 {
		goto m
	}
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
	v = c
	r = e
r:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	w = v
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	i = w
	o = g
	p = h
	s = r
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	as = m.G1
	if as == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 20
	Q = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = *(*int64)(unsafe.Add(a, uint32(k)+8))
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = R
	f = T
	C = S
	e = aC
	goto d
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = A
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = z
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = y
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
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
	l = aa
	goto f
g:
	d = C
	goto h
i:
	if d != 0 {
		i = c
		o = f
		p = d
		s = e
		goto a
	}
	if c&3 != 0 {
		i = c
		o = f
		p = d
		s = e
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad&31 != 12 {
		i = c
		o = f
		p = d
		s = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = D & -2
	F = E
	g = D
	h = E
	goto j
k:
	t = F
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17198480 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if G != 0 {
		t = G
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, h, 17198480)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		x = c
		y = g
		z = h
		B = e
		A = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = c + 20
	if g&1 == 0 {
		goto z
	}
	u = I
A:
	ak = *(*int32)(unsafe.Add(a, uint32(u)+364))
	al = *(*int32)(unsafe.Add(a, uint32(u)+368))
	n = ak + al
	if uint32(n) <= 1073741823 {
		goto B
	}
	v = n
	r = base.I64_extend_i32_u(n)
	goto r
z:
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	u = aj
	goto A
B:
	J = 1
	m.StepsLeft = b
	return n<<(uint(J)%32) | J
s:
	m.StepsLeft = b - 1
	an = Fn3288(m, r)
	a = m.M
	b = m.StepsLeft
	K = 1
	ao = m.G1
	if ao == K {
		x = v
		y = g
		z = h
		B = r
		A = K
		goto b
	}
	w = an
	goto t
u:
	m.StepsLeft = b
	return w
v:
	m.StepsLeft = b - 1
	Fn4020(m, i, 16828288)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		x = i
		y = o
		z = p
		B = s
		A = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn142(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ao, ap, aq, ar, as, x, at, au, av, d, h, K, aw, ax, ay int32
	var az, aA, aB, aC, i, aD, e, aE, aF, L, N, O, f, g, aG, y int32
	var P, aH, Q, aI, aJ, aK, R, aL, S, aM, j, aN, T, aO, z, aP int32
	var aQ, aR, aS, aT, A, aU, aV, aW, n, B, U, aX, aY, aZ, a0, a1 int32
	var a2, a3, V, a4, a5, C, a6, W, X, a7, a8, Y, a9, ba, bb, bc int32
	var bd, be, bf, D, bg, bh, bi, Z, aa, bj, o, bk, E, bl, bm, bn int32
	var bo, bp, ab, bq, br, c, ac, bs, bt, bu, bv, bw, bx, by, F, bz int32
	var ad, ae, af, G, bA, bB, bC, H, bD, ag, bE, bF, p, bG, bH, ah int32
	var bI, ai, q, bJ, aj, ak, bK, bL, bM, bN, bO, bP, al, bQ, bR, bS int32
	var am, bT, an, I, bU, k, r, s, bV, bW, bX, t, u, v, w, bY int32
	var bZ, b0, b1, b2, b3, J, b4, b5, b6 int32
	l = 0
	ao = m.G1
	if ao == 2 {
		goto h
	}
	d = l0
	h = l
	K = l
i:
	aw = m.G1
	if aw == 2 {
		goto j
	}
	i = l
k:
	aD = m.G1
	if aD != 0 {
		goto l
	}
	e = base.B2i32(d == 0)
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	O = l
	f = h
	g = e
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
q:
	aH = m.G1
	Q = 0
	if base.B2i32(aH == Q)|base.B2i32(i == Q) != 0 {
		goto r
	}
s:
	aJ = m.G1
	if aJ == 0 {
		goto t
	}
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	j = d
w:
	aN = m.G1
	if j != 0 {
		goto x
	}
	T = 1
y:
	if T != 0 {
		goto z
	}
	I = j
A:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	k = I
	r = f
	s = g
b:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	au = *(*int32)(unsafe.Add(a, uint32(x)+4))
	av = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d = at
	h = av
	K = au
	goto i
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = w
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = u
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
	m.StepsLeft = b
	return 0
j:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	i = aC
	goto k
l:
	e = K
	goto m
n:
	if e != 0 {
		k = d
		r = h
		s = e
		goto b
	}
	if d&3 != 0 {
		k = d
		r = h
		s = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF&31 != 12 {
		k = d
		r = h
		s = e
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = L & -2
	O = N
	f = L
	g = N
	goto o
p:
	y = O
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 17198544 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if P != 0 {
		y = P
		goto F
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17198544)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		t = d
		u = f
		v = g
		w = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	R = d + 20
	if f&1 != 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aL
H:
	aM = *(*int32)(unsafe.Add(a, uint32(S)))
	j = aM
	goto w
G:
	S = R
	goto H
x:
	T = aN
	goto y
z:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
	o = j
J:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
	an = o
L:
	I = an
	goto A
I:
	z = 0
	aP = m.G1
	if aP == 2 {
		goto M
	}
	n = 17013876
	B = z
	U = z
N:
	aX = m.G1
	if aX == 2 {
		goto O
	}
	V = z
P:
	a4 = m.G1
	if a4 == 0 {
		goto Q
	}
	C = U
R:
	a6 = m.G1
	W = 0
	if base.B2i32(a6 == W)|base.B2i32(V == W) != 0 {
		goto S
	}
	Y = n
T:
	a9 = m.G1
	if a9 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = 1
	bj = m.G1
	if bj == aa {
		t = j
		u = f
		v = g
		w = aa
		goto a
	}
	o = Z
	goto J
M:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	n = aU
	B = aV
	U = aW
	goto N
V:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	Z = 0
	goto e
O:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	V = a3
	goto P
Q:
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	C = a5
	goto R
S:
	X = 1
	m.StepsLeft = b - 1
	a7 = Fn7552(m, C, n, B, X)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == X {
		goto V
	}
	Y = a7
	goto T
U:
	Z = Y
	goto e
K:
	E = 0
	bl = m.G1
	if bl == 2 {
		goto W
	}
	c = o
	ac = E
X:
	bs = m.G1
	if bs == 2 {
		goto Y
	}
	F = E
Z:
	bz = m.G1
	if bz == 0 {
		goto aa
	}
	af = E
	G = ac
ab:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	H = G
ad:
	bD = m.G1
	ag = 0
	if base.B2i32(bD == ag)|base.B2i32(F == ag) != 0 {
		goto ae
	}
	p = c
af:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(F == 1) != 0 {
		goto ag
	}
	ai = p
ah:
	q = ai
c:
	bJ = m.G1
	if bJ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bT = m.G1
	if bT == 1 {
		t = o
		u = f
		v = g
		w = 2
		goto a
	}
	an = am
	goto L
W:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	br = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c = bq
	ac = br
	goto X
g:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ak
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = H
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	am = 0
	goto f
Y:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	F = by
	goto Z
aa:
	ad = c & 3
	if c == 0 {
		goto d
	}
	if ad != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae&16415 != 16389 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae & -16411
d:
	af = base.B2i32(c == 0)
	G = ad
	goto ab
ac:
	if af != 0 {
		q = c
		goto c
	}
	if G != 0 {
		q = c
		goto c
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bB&8 != 0 {
		q = c
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	H = bC
	goto ad
ae:
	m.StepsLeft = b - 1
	bE = Fn7528(m, c, H)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		aj = c
		ak = 0
		goto g
	}
	p = bE
	goto af
ag:
	m.StepsLeft = b - 1
	bH = Fn6077(m, p)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bI = m.G1
	if bI == ah {
		aj = p
		ak = ah
		goto g
	}
	ai = bH
	goto ah
ai:
	am = q
	goto f
B:
	m.StepsLeft = b
	return I
C:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16868816)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		t = k
		u = r
		v = s
		w = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn144(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ao, ap, aq, ar, as, x, at, au, av, d, h, K, aw, ax, ay int32
	var az, aA, aB, aC, i, aD, e, aE, aF, L, N, O, f, g, aG, y int32
	var P, aH, Q, aI, aJ, aK, R, aL, S, aM, j, aN, T, aO, z, aP int32
	var aQ, aR, aS, aT, A, aU, aV, aW, n, B, U, aX, aY, aZ, a0, a1 int32
	var a2, a3, V, a4, a5, C, a6, W, X, a7, a8, Y, a9, ba, bb, bc int32
	var bd, be, bf, D, bg, bh, bi, Z, aa, bj, o, bk, E, bl, bm, bn int32
	var bo, bp, ab, bq, br, c, ac, bs, bt, bu, bv, bw, bx, by, F, bz int32
	var ad, ae, af, G, bA, bB, bC, H, bD, ag, bE, bF, p, bG, bH, ah int32
	var bI, ai, q, bJ, aj, ak, bK, bL, bM, bN, bO, bP, al, bQ, bR, bS int32
	var am, bT, an, I, bU, k, r, s, bV, bW, bX, t, u, v, w, bY int32
	var bZ, b0, b1, b2, b3, J, b4, b5, b6 int32
	l = 0
	ao = m.G1
	if ao == 2 {
		goto h
	}
	d = l0
	h = l
	K = l
i:
	aw = m.G1
	if aw == 2 {
		goto j
	}
	i = l
k:
	aD = m.G1
	if aD != 0 {
		goto l
	}
	e = base.B2i32(d == 0)
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	O = l
	f = h
	g = e
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
q:
	aH = m.G1
	Q = 0
	if base.B2i32(aH == Q)|base.B2i32(i == Q) != 0 {
		goto r
	}
s:
	aJ = m.G1
	if aJ == 0 {
		goto t
	}
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	j = d
w:
	aN = m.G1
	if j != 0 {
		goto x
	}
	T = 1
y:
	if T != 0 {
		goto z
	}
	I = j
A:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	k = I
	r = f
	s = g
b:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	au = *(*int32)(unsafe.Add(a, uint32(x)+4))
	av = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d = at
	h = av
	K = au
	goto i
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = w
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = u
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
	m.StepsLeft = b
	return 0
j:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	i = aC
	goto k
l:
	e = K
	goto m
n:
	if e != 0 {
		k = d
		r = h
		s = e
		goto b
	}
	if d&3 != 0 {
		k = d
		r = h
		s = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF&31 != 12 {
		k = d
		r = h
		s = e
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = L & -2
	O = N
	f = L
	g = N
	goto o
p:
	y = O
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 17198544 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if P != 0 {
		y = P
		goto F
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17198544)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		t = d
		u = f
		v = g
		w = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	R = d + 20
	if f&1 != 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aL
H:
	aM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	j = aM
	goto w
G:
	S = R
	goto H
x:
	T = aN
	goto y
z:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
	o = j
J:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
	an = o
L:
	I = an
	goto A
I:
	z = 0
	aP = m.G1
	if aP == 2 {
		goto M
	}
	n = 17013876
	B = z
	U = z
N:
	aX = m.G1
	if aX == 2 {
		goto O
	}
	V = z
P:
	a4 = m.G1
	if a4 == 0 {
		goto Q
	}
	C = U
R:
	a6 = m.G1
	W = 0
	if base.B2i32(a6 == W)|base.B2i32(V == W) != 0 {
		goto S
	}
	Y = n
T:
	a9 = m.G1
	if a9 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = 1
	bj = m.G1
	if bj == aa {
		t = j
		u = f
		v = g
		w = aa
		goto a
	}
	o = Z
	goto J
M:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	n = aU
	B = aV
	U = aW
	goto N
V:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	Z = 0
	goto e
O:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	V = a3
	goto P
Q:
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	C = a5
	goto R
S:
	X = 1
	m.StepsLeft = b - 1
	a7 = Fn7552(m, C, n, B, X)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == X {
		goto V
	}
	Y = a7
	goto T
U:
	Z = Y
	goto e
K:
	E = 0
	bl = m.G1
	if bl == 2 {
		goto W
	}
	c = o
	ac = E
X:
	bs = m.G1
	if bs == 2 {
		goto Y
	}
	F = E
Z:
	bz = m.G1
	if bz == 0 {
		goto aa
	}
	af = E
	G = ac
ab:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	H = G
ad:
	bD = m.G1
	ag = 0
	if base.B2i32(bD == ag)|base.B2i32(F == ag) != 0 {
		goto ae
	}
	p = c
af:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(F == 1) != 0 {
		goto ag
	}
	ai = p
ah:
	q = ai
c:
	bJ = m.G1
	if bJ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bT = m.G1
	if bT == 1 {
		t = o
		u = f
		v = g
		w = 2
		goto a
	}
	an = am
	goto L
W:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	br = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c = bq
	ac = br
	goto X
g:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ak
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = H
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	am = 0
	goto f
Y:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	F = by
	goto Z
aa:
	ad = c & 3
	if c == 0 {
		goto d
	}
	if ad != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae&16415 != 16389 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae & -16411
d:
	af = base.B2i32(c == 0)
	G = ad
	goto ab
ac:
	if af != 0 {
		q = c
		goto c
	}
	if G != 0 {
		q = c
		goto c
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bB&8 != 0 {
		q = c
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	H = bC
	goto ad
ae:
	m.StepsLeft = b - 1
	bE = Fn7528(m, c, H)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		aj = c
		ak = 0
		goto g
	}
	p = bE
	goto af
ag:
	m.StepsLeft = b - 1
	bH = Fn6077(m, p)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bI = m.G1
	if bI == ah {
		aj = p
		ak = ah
		goto g
	}
	ai = bH
	goto ah
ai:
	am = q
	goto f
B:
	m.StepsLeft = b
	return I
C:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16868816)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		t = k
		u = r
		v = s
		w = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn146(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ao, ap, aq, ar, as, x, at, au, av, d, h, K, aw, ax, ay int32
	var az, aA, aB, aC, i, aD, e, aE, aF, L, N, O, f, g, aG, y int32
	var P, aH, Q, aI, aJ, aK, R, aL, S, aM, j, aN, T, aO, z, aP int32
	var aQ, aR, aS, aT, A, aU, aV, aW, n, B, U, aX, aY, aZ, a0, a1 int32
	var a2, a3, V, a4, a5, C, a6, W, X, a7, a8, Y, a9, ba, bb, bc int32
	var bd, be, bf, D, bg, bh, bi, Z, aa, bj, o, bk, E, bl, bm, bn int32
	var bo, bp, ab, bq, br, c, ac, bs, bt, bu, bv, bw, bx, by, F, bz int32
	var ad, ae, af, G, bA, bB, bC, H, bD, ag, bE, bF, p, bG, bH, ah int32
	var bI, ai, q, bJ, aj, ak, bK, bL, bM, bN, bO, bP, al, bQ, bR, bS int32
	var am, bT, an, I, bU, k, r, s, bV, bW, bX, t, u, v, w, bY int32
	var bZ, b0, b1, b2, b3, J, b4, b5, b6 int32
	l = 0
	ao = m.G1
	if ao == 2 {
		goto h
	}
	d = l0
	h = l
	K = l
i:
	aw = m.G1
	if aw == 2 {
		goto j
	}
	i = l
k:
	aD = m.G1
	if aD != 0 {
		goto l
	}
	e = base.B2i32(d == 0)
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	O = l
	f = h
	g = e
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
q:
	aH = m.G1
	Q = 0
	if base.B2i32(aH == Q)|base.B2i32(i == Q) != 0 {
		goto r
	}
s:
	aJ = m.G1
	if aJ == 0 {
		goto t
	}
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	j = d
w:
	aN = m.G1
	if j != 0 {
		goto x
	}
	T = 1
y:
	if T != 0 {
		goto z
	}
	I = j
A:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	k = I
	r = f
	s = g
b:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	au = *(*int32)(unsafe.Add(a, uint32(x)+4))
	av = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d = at
	h = av
	K = au
	goto i
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = w
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = u
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
	m.StepsLeft = b
	return 0
j:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	i = aC
	goto k
l:
	e = K
	goto m
n:
	if e != 0 {
		k = d
		r = h
		s = e
		goto b
	}
	if d&3 != 0 {
		k = d
		r = h
		s = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF&31 != 12 {
		k = d
		r = h
		s = e
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = L & -2
	O = N
	f = L
	g = N
	goto o
p:
	y = O
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 17198544 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if P != 0 {
		y = P
		goto F
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17198544)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		t = d
		u = f
		v = g
		w = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	R = d + 20
	if f&1 != 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aL
H:
	aM = *(*int32)(unsafe.Add(a, uint32(S)+8))
	j = aM
	goto w
G:
	S = R
	goto H
x:
	T = aN
	goto y
z:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
	o = j
J:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
	an = o
L:
	I = an
	goto A
I:
	z = 0
	aP = m.G1
	if aP == 2 {
		goto M
	}
	n = 17013876
	B = z
	U = z
N:
	aX = m.G1
	if aX == 2 {
		goto O
	}
	V = z
P:
	a4 = m.G1
	if a4 == 0 {
		goto Q
	}
	C = U
R:
	a6 = m.G1
	W = 0
	if base.B2i32(a6 == W)|base.B2i32(V == W) != 0 {
		goto S
	}
	Y = n
T:
	a9 = m.G1
	if a9 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = 1
	bj = m.G1
	if bj == aa {
		t = j
		u = f
		v = g
		w = aa
		goto a
	}
	o = Z
	goto J
M:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	n = aU
	B = aV
	U = aW
	goto N
V:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	Z = 0
	goto e
O:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	V = a3
	goto P
Q:
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	C = a5
	goto R
S:
	X = 1
	m.StepsLeft = b - 1
	a7 = Fn7552(m, C, n, B, X)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == X {
		goto V
	}
	Y = a7
	goto T
U:
	Z = Y
	goto e
K:
	E = 0
	bl = m.G1
	if bl == 2 {
		goto W
	}
	c = o
	ac = E
X:
	bs = m.G1
	if bs == 2 {
		goto Y
	}
	F = E
Z:
	bz = m.G1
	if bz == 0 {
		goto aa
	}
	af = E
	G = ac
ab:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	H = G
ad:
	bD = m.G1
	ag = 0
	if base.B2i32(bD == ag)|base.B2i32(F == ag) != 0 {
		goto ae
	}
	p = c
af:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(F == 1) != 0 {
		goto ag
	}
	ai = p
ah:
	q = ai
c:
	bJ = m.G1
	if bJ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bT = m.G1
	if bT == 1 {
		t = o
		u = f
		v = g
		w = 2
		goto a
	}
	an = am
	goto L
W:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	br = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c = bq
	ac = br
	goto X
g:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ak
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = H
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	am = 0
	goto f
Y:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	F = by
	goto Z
aa:
	ad = c & 3
	if c == 0 {
		goto d
	}
	if ad != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae&16415 != 16389 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae & -16411
d:
	af = base.B2i32(c == 0)
	G = ad
	goto ab
ac:
	if af != 0 {
		q = c
		goto c
	}
	if G != 0 {
		q = c
		goto c
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bB&8 != 0 {
		q = c
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	H = bC
	goto ad
ae:
	m.StepsLeft = b - 1
	bE = Fn7528(m, c, H)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		aj = c
		ak = 0
		goto g
	}
	p = bE
	goto af
ag:
	m.StepsLeft = b - 1
	bH = Fn6077(m, p)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bI = m.G1
	if bI == ah {
		aj = p
		ak = ah
		goto g
	}
	ai = bH
	goto ah
ai:
	am = q
	goto f
B:
	m.StepsLeft = b
	return I
C:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16868816)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		t = k
		u = r
		v = s
		w = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn148(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ao, ap, aq, ar, as, x, at, au, av, d, h, K, aw, ax, ay int32
	var az, aA, aB, aC, i, aD, e, aE, aF, L, N, O, f, g, aG, y int32
	var P, aH, Q, aI, aJ, aK, R, aL, S, aM, j, aN, T, aO, z, aP int32
	var aQ, aR, aS, aT, A, aU, aV, aW, n, B, U, aX, aY, aZ, a0, a1 int32
	var a2, a3, V, a4, a5, C, a6, W, X, a7, a8, Y, a9, ba, bb, bc int32
	var bd, be, bf, D, bg, bh, bi, Z, aa, bj, o, bk, E, bl, bm, bn int32
	var bo, bp, ab, bq, br, c, ac, bs, bt, bu, bv, bw, bx, by, F, bz int32
	var ad, ae, af, G, bA, bB, bC, H, bD, ag, bE, bF, p, bG, bH, ah int32
	var bI, ai, q, bJ, aj, ak, bK, bL, bM, bN, bO, bP, al, bQ, bR, bS int32
	var am, bT, an, I, bU, k, r, s, bV, bW, bX, t, u, v, w, bY int32
	var bZ, b0, b1, b2, b3, J, b4, b5, b6 int32
	l = 0
	ao = m.G1
	if ao == 2 {
		goto h
	}
	d = l0
	h = l
	K = l
i:
	aw = m.G1
	if aw == 2 {
		goto j
	}
	i = l
k:
	aD = m.G1
	if aD != 0 {
		goto l
	}
	e = base.B2i32(d == 0)
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	O = l
	f = h
	g = e
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
q:
	aH = m.G1
	Q = 0
	if base.B2i32(aH == Q)|base.B2i32(i == Q) != 0 {
		goto r
	}
s:
	aJ = m.G1
	if aJ == 0 {
		goto t
	}
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	j = d
w:
	aN = m.G1
	if j != 0 {
		goto x
	}
	T = 1
y:
	if T != 0 {
		goto z
	}
	I = j
A:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	k = I
	r = f
	s = g
b:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	au = *(*int32)(unsafe.Add(a, uint32(x)+4))
	av = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d = at
	h = av
	K = au
	goto i
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = w
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = u
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
	m.StepsLeft = b
	return 0
j:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	i = aC
	goto k
l:
	e = K
	goto m
n:
	if e != 0 {
		k = d
		r = h
		s = e
		goto b
	}
	if d&3 != 0 {
		k = d
		r = h
		s = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF&31 != 12 {
		k = d
		r = h
		s = e
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = L & -2
	O = N
	f = L
	g = N
	goto o
p:
	y = O
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 17198544 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if P != 0 {
		y = P
		goto F
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17198544)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		t = d
		u = f
		v = g
		w = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	R = d + 20
	if f&1 != 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aL
H:
	aM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	j = aM
	goto w
G:
	S = R
	goto H
x:
	T = aN
	goto y
z:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
	o = j
J:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
	an = o
L:
	I = an
	goto A
I:
	z = 0
	aP = m.G1
	if aP == 2 {
		goto M
	}
	n = 17013876
	B = z
	U = z
N:
	aX = m.G1
	if aX == 2 {
		goto O
	}
	V = z
P:
	a4 = m.G1
	if a4 == 0 {
		goto Q
	}
	C = U
R:
	a6 = m.G1
	W = 0
	if base.B2i32(a6 == W)|base.B2i32(V == W) != 0 {
		goto S
	}
	Y = n
T:
	a9 = m.G1
	if a9 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = 1
	bj = m.G1
	if bj == aa {
		t = j
		u = f
		v = g
		w = aa
		goto a
	}
	o = Z
	goto J
M:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	n = aU
	B = aV
	U = aW
	goto N
V:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	Z = 0
	goto e
O:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	V = a3
	goto P
Q:
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	C = a5
	goto R
S:
	X = 1
	m.StepsLeft = b - 1
	a7 = Fn7552(m, C, n, B, X)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == X {
		goto V
	}
	Y = a7
	goto T
U:
	Z = Y
	goto e
K:
	E = 0
	bl = m.G1
	if bl == 2 {
		goto W
	}
	c = o
	ac = E
X:
	bs = m.G1
	if bs == 2 {
		goto Y
	}
	F = E
Z:
	bz = m.G1
	if bz == 0 {
		goto aa
	}
	af = E
	G = ac
ab:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	H = G
ad:
	bD = m.G1
	ag = 0
	if base.B2i32(bD == ag)|base.B2i32(F == ag) != 0 {
		goto ae
	}
	p = c
af:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(F == 1) != 0 {
		goto ag
	}
	ai = p
ah:
	q = ai
c:
	bJ = m.G1
	if bJ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bT = m.G1
	if bT == 1 {
		t = o
		u = f
		v = g
		w = 2
		goto a
	}
	an = am
	goto L
W:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	br = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c = bq
	ac = br
	goto X
g:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ak
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = H
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	am = 0
	goto f
Y:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	F = by
	goto Z
aa:
	ad = c & 3
	if c == 0 {
		goto d
	}
	if ad != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae&16415 != 16389 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae & -16411
d:
	af = base.B2i32(c == 0)
	G = ad
	goto ab
ac:
	if af != 0 {
		q = c
		goto c
	}
	if G != 0 {
		q = c
		goto c
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bB&8 != 0 {
		q = c
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	H = bC
	goto ad
ae:
	m.StepsLeft = b - 1
	bE = Fn7528(m, c, H)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		aj = c
		ak = 0
		goto g
	}
	p = bE
	goto af
ag:
	m.StepsLeft = b - 1
	bH = Fn6077(m, p)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bI = m.G1
	if bI == ah {
		aj = p
		ak = ah
		goto g
	}
	ai = bH
	goto ah
ai:
	am = q
	goto f
B:
	m.StepsLeft = b
	return I
C:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16868816)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		t = k
		u = r
		v = s
		w = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn150(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ao, ap, aq, ar, as, x, at, au, av, d, h, K, aw, ax, ay int32
	var az, aA, aB, aC, i, aD, e, aE, aF, L, N, O, f, g, aG, y int32
	var P, aH, Q, aI, aJ, aK, R, aL, S, aM, j, aN, T, aO, z, aP int32
	var aQ, aR, aS, aT, A, aU, aV, aW, n, B, U, aX, aY, aZ, a0, a1 int32
	var a2, a3, V, a4, a5, C, a6, W, X, a7, a8, Y, a9, ba, bb, bc int32
	var bd, be, bf, D, bg, bh, bi, Z, aa, bj, o, bk, E, bl, bm, bn int32
	var bo, bp, ab, bq, br, c, ac, bs, bt, bu, bv, bw, bx, by, F, bz int32
	var ad, ae, af, G, bA, bB, bC, H, bD, ag, bE, bF, p, bG, bH, ah int32
	var bI, ai, q, bJ, aj, ak, bK, bL, bM, bN, bO, bP, al, bQ, bR, bS int32
	var am, bT, an, I, bU, k, r, s, bV, bW, bX, t, u, v, w, bY int32
	var bZ, b0, b1, b2, b3, J, b4, b5, b6 int32
	l = 0
	ao = m.G1
	if ao == 2 {
		goto h
	}
	d = l0
	h = l
	K = l
i:
	aw = m.G1
	if aw == 2 {
		goto j
	}
	i = l
k:
	aD = m.G1
	if aD != 0 {
		goto l
	}
	e = base.B2i32(d == 0)
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	O = l
	f = h
	g = e
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
q:
	aH = m.G1
	Q = 0
	if base.B2i32(aH == Q)|base.B2i32(i == Q) != 0 {
		goto r
	}
s:
	aJ = m.G1
	if aJ == 0 {
		goto t
	}
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	j = d
w:
	aN = m.G1
	if j != 0 {
		goto x
	}
	T = 1
y:
	if T != 0 {
		goto z
	}
	I = j
A:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	k = I
	r = f
	s = g
b:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	au = *(*int32)(unsafe.Add(a, uint32(x)+4))
	av = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d = at
	h = av
	K = au
	goto i
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = w
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = u
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
	m.StepsLeft = b
	return 0
j:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	i = aC
	goto k
l:
	e = K
	goto m
n:
	if e != 0 {
		k = d
		r = h
		s = e
		goto b
	}
	if d&3 != 0 {
		k = d
		r = h
		s = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF&31 != 12 {
		k = d
		r = h
		s = e
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = L & -2
	O = N
	f = L
	g = N
	goto o
p:
	y = O
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 17198544 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if P != 0 {
		y = P
		goto F
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17198544)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		t = d
		u = f
		v = g
		w = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	R = d + 20
	if f&1 != 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aL
H:
	aM = *(*int32)(unsafe.Add(a, uint32(S)+16))
	j = aM
	goto w
G:
	S = R
	goto H
x:
	T = aN
	goto y
z:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
	o = j
J:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
	an = o
L:
	I = an
	goto A
I:
	z = 0
	aP = m.G1
	if aP == 2 {
		goto M
	}
	n = 17013876
	B = z
	U = z
N:
	aX = m.G1
	if aX == 2 {
		goto O
	}
	V = z
P:
	a4 = m.G1
	if a4 == 0 {
		goto Q
	}
	C = U
R:
	a6 = m.G1
	W = 0
	if base.B2i32(a6 == W)|base.B2i32(V == W) != 0 {
		goto S
	}
	Y = n
T:
	a9 = m.G1
	if a9 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = 1
	bj = m.G1
	if bj == aa {
		t = j
		u = f
		v = g
		w = aa
		goto a
	}
	o = Z
	goto J
M:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	n = aU
	B = aV
	U = aW
	goto N
V:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	Z = 0
	goto e
O:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	V = a3
	goto P
Q:
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	C = a5
	goto R
S:
	X = 1
	m.StepsLeft = b - 1
	a7 = Fn7552(m, C, n, B, X)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == X {
		goto V
	}
	Y = a7
	goto T
U:
	Z = Y
	goto e
K:
	E = 0
	bl = m.G1
	if bl == 2 {
		goto W
	}
	c = o
	ac = E
X:
	bs = m.G1
	if bs == 2 {
		goto Y
	}
	F = E
Z:
	bz = m.G1
	if bz == 0 {
		goto aa
	}
	af = E
	G = ac
ab:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	H = G
ad:
	bD = m.G1
	ag = 0
	if base.B2i32(bD == ag)|base.B2i32(F == ag) != 0 {
		goto ae
	}
	p = c
af:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(F == 1) != 0 {
		goto ag
	}
	ai = p
ah:
	q = ai
c:
	bJ = m.G1
	if bJ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bT = m.G1
	if bT == 1 {
		t = o
		u = f
		v = g
		w = 2
		goto a
	}
	an = am
	goto L
W:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	br = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c = bq
	ac = br
	goto X
g:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ak
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = H
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	am = 0
	goto f
Y:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	F = by
	goto Z
aa:
	ad = c & 3
	if c == 0 {
		goto d
	}
	if ad != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae&16415 != 16389 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae & -16411
d:
	af = base.B2i32(c == 0)
	G = ad
	goto ab
ac:
	if af != 0 {
		q = c
		goto c
	}
	if G != 0 {
		q = c
		goto c
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bB&8 != 0 {
		q = c
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	H = bC
	goto ad
ae:
	m.StepsLeft = b - 1
	bE = Fn7528(m, c, H)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		aj = c
		ak = 0
		goto g
	}
	p = bE
	goto af
ag:
	m.StepsLeft = b - 1
	bH = Fn6077(m, p)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bI = m.G1
	if bI == ah {
		aj = p
		ak = ah
		goto g
	}
	ai = bH
	goto ah
ai:
	am = q
	goto f
B:
	m.StepsLeft = b
	return I
C:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16868816)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		t = k
		u = r
		v = s
		w = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn222(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	g := m.M
	var k, a, n, b, D, o, E, l, p, q, d, r, e, j, s, t int32
	var u, v, w, x, y, z, A, F, B, C, h, i, c int32
	_, _ = D, E
	if l1 != 0 {
		goto e
	}
f:
	c = 1
a:
	m.StepsLeft = f
	return c
e:
	k = l0 + l1
	a = l0
g:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	n = int32(*(*int8)(unsafe.Add(g, uint32(a))))
	if n < 0 {
		goto h
	}
	s = a + 1
	if uint32(s) <= uint32(k) {
		i = s
		goto b
	}
	m.StepsLeft = f
	return 0
b:
	if uint32(i) < uint32(k) {
		a = i
		goto g
	}
	goto f
i:
	t = int32(*(*uint8)(unsafe.Add(g, uint32(a)+1)))
	if t&192 != 128 {
		c = e
		goto a
	}
	u = r << 6
	if d == 2 {
		h = u
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(g, uint32(a)+2)))
	if v&192 != 128 {
		c = e
		goto a
	}
	w = (t&63 | u) << 6
	if d == 3 {
		h = w
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(g, uint32(a)+3)))
	if x&192 != 128 {
		c = e
		goto a
	}
	y = (v&63 | w) << 6
	if d == 4 {
		h = y
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(g, uint32(a)+4)))
	if z&192 != 128 {
		c = e
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(g, uint32(a)+5)))
	if A&192 != 128 {
		c = e
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(g, uint32(a)+6)))
	if -65 < F {
		c = e
		goto a
	}
	B = 63
	C = 6
	h = (A&B | (z<<(uint(C)%32)&4032 | (x&B|y)<<12)) << (uint(C) % 32)
c:
	if d != 2 {
		goto d
	}
	if uint32(h) <= 127 {
		goto d
	}
	i = j
	goto b
h:
	b = n & 255
	if b&224 != 192 {
		goto j
	}
	d = 2
	r = b & 31
k:
	e = 0
	j = a + d
	if uint32(k) < uint32(j) {
		c = e
		goto a
	}
	if 2 <= uint32(d) {
		goto i
	}
	i = j
	goto b
j:
	D = base.B2i32(b&248 == 240)
	if b&248 == 240 {
		goto l
	}
	o = 0
m:
	E = base.B2i32(b&240 == 224)
	if b&240 == 224 {
		goto n
	}
	l = o
o:
	if b&240 == 224 {
		goto p
	}
	if b&248 == 240 {
		goto q
	}
	p = 0
r:
	q = p
s:
	if l != 0 {
		d = l
		r = q
		goto k
	}
	m.StepsLeft = f
	return 0
l:
	o = 4
	goto m
n:
	l = 3
	goto o
p:
	q = b & 15
	goto s
q:
	p = b & 7
	goto r
d:
	if d != 3 {
		goto t
	}
	if !(uint32(h) <= 2047) {
		i = j
		goto b
	}
t:
	if d != 4 {
		c = e
		goto a
	}
	if uint32(h) < 65536 {
		c = e
		goto a
	}
	i = j
	goto b
}
func Fn230(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, G, H, I, J, K, f, L, N, O, P, v, d, w, g, Q int32
	var R, S, T, U, V, W, h, X, Y, x, Z, c, i, aa, y, ab int32
	var ac, p, ad, j, ae, k, l, af, z, ag, ah, e, ai, A, aj, ak int32
	var B, C, D, E, F, al, am, q, an, ao, ap, r, s, t, u, aq int32
	var ar, as, at, au, av, n, aw, ax, ay int32
	o = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	v = l0
	d = l1
	w = o
	g = o
c:
	Q = m.G1
	if Q == 2 {
		goto d
	}
	h = o
e:
	X = m.G1
	if X == 0 {
		goto f
	}
	c = v
	i = w
g:
	aa = m.G1
	y = 0
	if base.B2i32(aa == y)|base.B2i32(h == y) != 0 {
		goto h
	}
	p = i
i:
	ad = m.G1
	if ad != 0 {
		goto j
	}
	j = base.B2i32(p&-3 == 0)
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
	k = j
	l = g
m:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
o:
	ah = m.G1
	if ah == 0 {
		goto p
	}
	E = k
	F = l
q:
	al = m.G1
	if al == 0 {
		goto r
	}
	q = d
s:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
u:
	ap = m.G1
	if ap == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = L
	d = P
	w = N
	g = O
	goto c
a:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	m.StepsLeft = b
	return 0
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	h = W
	goto e
f:
	Y = m.G0
	x = Y - 16
	m.G0 = x
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	c = x
	i = Z
	goto g
h:
	m.StepsLeft = b - 1
	ab = Fn6075(m, d, i)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		r = d
		s = i
		t = g
		u = 0
		goto a
	}
	p = ab
	goto i
j:
	j = p
	goto k
l:
	if j != 0 {
		E = j
		F = g
		goto q
	}
	k = c + 12
	l = c + 8
	goto m
n:
	m.StepsLeft = b - 1
	Fn350(m, d, float64(-1), k, l)
	a = m.M
	b = m.StepsLeft
	z = 1
	ag = m.G1
	if ag == z {
		r = d
		s = k
		t = l
		u = z
		goto a
	}
	goto o
p:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = base.I32_rem_s(e, int32(100))
	m.G0 = c + 16
	if e&3 == 0 {
		goto w
	}
x:
	A = 0
	if e < A {
		goto y
	}
	ak = base.I32_rem_u_s(e, int32(400))
	B = ak
z:
	if B != 0 {
		goto A
	}
	C = 6
B:
	D = C
C:
	m.StepsLeft = b
	return D
w:
	if ai != 0 {
		D = 6
		goto C
	}
	goto x
y:
	aj = base.I32_rem_u_s(e^-1, int32(400))
	B = 399 - aj
	goto z
A:
	C = A
	goto B
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16832027
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	q = am
	goto s
t:
	m.StepsLeft = b - 1
	Fn3993(m, q, 16970428, c)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		r = q
		s = E
		t = F
		u = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn387(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var T, aI, c, U, V, W, X, aJ, aK, B, C, q, D, r, s, k int32
	var E, l, aL, f, aM, aN, aO, Y, Z, aP, n, aa, aQ, aR, F, ab int32
	var ac, ad, G, aS, ae, aT, aU, aV, aW, H, aX, aY, aZ, a0, h, af int32
	var a1, ag, ah, ai, aj, a2, d, I, t, a3, a4, u, a5, a6, J, ak int32
	var al, am, an, a7, a8, K, i, v, w, x, L, o, a9, g, ba, bb int32
	var bc, ao, ap, bd, p, aq, be, bf, N, ar, as, at, O, bg, au, bh int32
	var bi, bj, bk, P, bl, bm, bn, bo, j, bp, y, bq, br, Q, av, aw int32
	var ax, ay, az, aA, aB, aC, bs, e, R, z, bt, bu, A, bv, bw, S int32
	var aD, aE, aF, aG, bx, by, aH int32
	T = 0
	aI = m.G0
	c = aI - 32
	m.G0 = c
	if l1 < T {
		goto d
	}
	K = l1
e:
	if base.F64_ne(l2, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	y = l0 - 1
	if y < 0 {
		goto g
	}
	br = base.I32_div_u_s(y, int32(100))
	Q = br
h:
	av = y * 1461
	aw = 2
	if y < 0 {
		goto i
	}
	ax = int32(uint32(av) >> (uint(aw) % 32))
j:
	ay = ax - Q + Q>>2 + 1721426
k:
	az = ay + K - 1
	*(*int32)(unsafe.Add(b, uint32(l3))) = az
	*(*int32)(unsafe.Add(b, uint32(l4))) = base.B2i32(base.F64_gt(l2, base.F64_convert_i32_s(az)) == 0)
	aA = *(*int32)(unsafe.Add(b, uint32(l3)))
	aB = 16
	aC = c + aB
	bs = m.G0
	e = bs - 32
	m.G0 = e
	m.StepsLeft = a - 1
	Fn367(m, aA, l2, aC, e+20, e+aB)
	b = m.M
	a = m.StepsLeft
	R = *(*int32)(unsafe.Add(b, uint32(aC)))
	if base.F64_ne(l2, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto l
	}
	A = R - 1
	if A < 0 {
		goto m
	}
	bw = base.I32_div_u_s(A, int32(100))
	S = bw
n:
	aD = A * 1461
	aE = 2
	if A < 0 {
		goto o
	}
	aF = int32(uint32(aD) >> (uint(aE) % 32))
p:
	aG = aF - S + S>>2 + 1721426
q:
	*(*int32)(unsafe.Add(b, uint32(c+12))) = aA - aG + 1
	m.G0 = e + 32
	bx = *(*int32)(unsafe.Add(b, uint32(c)+16))
	by = *(*int32)(unsafe.Add(b, uint32(c)+12))
	aH = base.B2i32(bx == l0) & base.B2i32(by == K)
r:
	m.G0 = c + 32
	m.StepsLeft = a
	return aH
c:
	aH = 0
	goto r
d:
	if base.F64_ne(l2, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto s
	}
	U = l0 * 1461
	V = 2
	if l0 < 0 {
		goto t
	}
	W = int32(uint32(U) >> (uint(V) % 32))
u:
	if l0 < 0 {
		goto v
	}
	aK = base.I32_div_u_s(l0, int32(100))
	B = aK
w:
	ag = W - B + B>>2 + 1721425
x:
	ah = ag + l1 + 1
	ai = 16
	aj = c + ai
	a2 = m.G0
	d = a2 - 32
	m.G0 = d
	m.StepsLeft = a - 1
	Fn367(m, ah, l2, aj, d+20, d+ai)
	b = m.M
	a = m.StepsLeft
	I = *(*int32)(unsafe.Add(b, uint32(aj)))
	if base.F64_ne(l2, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto y
	}
	u = I - 1
	if u < 0 {
		goto z
	}
	a6 = base.I32_div_u_s(u, int32(100))
	J = a6
A:
	ak = u * 1461
	al = 2
	if u < 0 {
		goto B
	}
	am = int32(uint32(ak) >> (uint(al) % 32))
C:
	an = am - J + J>>2 + 1721426
D:
	*(*int32)(unsafe.Add(b, uint32(c+12))) = ah - an + 1
	m.G0 = d + 32
	a7 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if a7 != l0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	K = a8
	goto e
s:
	C = T
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 12
	D = C ^ 31
	r = c + 28
	s = c + 24
	k = c + 20
	E = c + 8
	l = 0
	aL = m.G0
	f = aL - 16
	m.G0 = f
	if D < 0 {
		goto F
	}
	H = D
G:
	m.StepsLeft = a - 1
	Fn373(m, l0, q, H, l2, k, E)
	b = m.M
	a = m.StepsLeft
	aX = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	Fn367(m, aX, l2, f+4, r, s)
	b = m.M
	a = m.StepsLeft
	aY = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if aY != l0 {
		h = l
		goto a
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(r)))
	if aZ != q {
		h = l
		goto a
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(s)))
	h = base.B2i32(a0 == H)
a:
	m.G0 = f + 16
	if h == 0 {
		goto H
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	ag = a1
	goto x
t:
	W = U >> (uint(V) % 32)
	goto u
v:
	X = -1
	aJ = base.I32_div_u_s(l0^X, int32(100))
	B = aJ ^ X
	goto w
I:
	h = l
	goto a
F:
	if base.F64_ne(l2, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto J
	}
	aM = base.I32_rem_s(l0, int32(100))
	if l0&3 == 0 {
		goto K
	}
L:
	if l0 < 0 {
		goto M
	}
	aO = base.I32_rem_u_s(l0, int32(400))
	Y = aO
N:
	Z = base.B2i32(Y == 0)
O:
	aP = *(*int32)(unsafe.Add(b, uint32(Z*52)+uint32(_consts[3])))
	n = l0 - 0
	if n < 0 {
		goto P
	}
	aR = base.I32_div_u_s(n, int32(100))
	F = aR
Q:
	ab = n * 1461
	ac = 2
	if n < 0 {
		goto R
	}
	ad = int32(uint32(ab) >> (uint(ac) % 32))
S:
	*(*int32)(unsafe.Add(b, uint32(k))) = aP + (275 + ad) - F + F>>2 + 1721119
	*(*int32)(unsafe.Add(b, uint32(E))) = 1
T:
	aT = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	Fn367(m, D+aT+1, l2, f+4, r, s)
	b = m.M
	a = m.StepsLeft
	aU = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if aU != l0 {
		h = l
		goto a
	}
	aV = *(*int32)(unsafe.Add(b, uint32(r)))
	if aV != q {
		h = l
		goto a
	}
	aW = *(*int32)(unsafe.Add(b, uint32(s)))
	H = aW
	goto G
J:
	G = 0
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aS = Fn388(m, l0, q, G^31, l2, f+12, f+8, k, E)
	b = m.M
	a = m.StepsLeft
	if aS != 0 {
		goto T
	}
	ae = G + 1
	if ae != 30 {
		G = ae
		goto U
	}
	goto I
K:
	if aM != 0 {
		Z = 1
		goto O
	}
	goto L
M:
	aN = base.I32_rem_u_s(l0^-1, int32(400))
	Y = 399 - aN
	goto N
P:
	aa = -1
	aQ = base.I32_div_u_s(n^aa, int32(100))
	F = aQ ^ aa
	goto Q
R:
	ad = ab >> (uint(ac) % 32)
	goto S
H:
	af = C + 1
	if af != 30 {
		C = af
		goto E
	}
	goto c
y:
	t = 1
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a3 = Fn388(m, I, 1, t, l2, d+28, d+24, d+12, d+8)
	b = m.M
	a = m.StepsLeft
	if a3 == 0 {
		goto W
	}
X:
	a4 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	an = a4
	goto D
W:
	if t != 30 {
		t = t + 1
		goto V
	}
	goto X
z:
	a5 = base.I32_div_u_s(0-I, int32(100))
	J = a5 ^ -1
	goto A
B:
	am = ak >> (uint(al) % 32)
	goto C
f:
	i = 1
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	w = c + 28
	x = c + 24
	L = c + 20
	o = 0
	a9 = m.G0
	g = a9 - 16
	m.G0 = g
	if i < 0 {
		goto Z
	}
	P = i
aa:
	m.StepsLeft = a - 1
	Fn373(m, l0, v, P, l2, l3, L)
	b = m.M
	a = m.StepsLeft
	bl = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	Fn367(m, bl, l2, g+4, w, x)
	b = m.M
	a = m.StepsLeft
	bm = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if bm != l0 {
		j = o
		goto b
	}
	bn = *(*int32)(unsafe.Add(b, uint32(w)))
	if bn != v {
		j = o
		goto b
	}
	bo = *(*int32)(unsafe.Add(b, uint32(x)))
	j = base.B2i32(bo == P)
b:
	m.G0 = g + 16
	if j == 0 {
		goto ab
	}
ac:
	bp = *(*int32)(unsafe.Add(b, uint32(l3)))
	ay = bp
	goto k
ad:
	j = o
	goto b
Z:
	if base.F64_ne(l2, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto ae
	}
	ba = base.I32_rem_s(l0, int32(100))
	if l0&3 == 0 {
		goto af
	}
ag:
	if l0 < 0 {
		goto ah
	}
	bc = base.I32_rem_u_s(l0, int32(400))
	ao = bc
ai:
	ap = base.B2i32(ao == 0)
aj:
	bd = *(*int32)(unsafe.Add(b, uint32(ap*52)+uint32(_consts[4])))
	p = l0 - 1
	if p < 0 {
		goto ak
	}
	bf = base.I32_div_u_s(p, int32(100))
	N = bf
al:
	ar = p * 1461
	as = 2
	if p < 0 {
		goto am
	}
	at = int32(uint32(ar) >> (uint(as) % 32))
an:
	*(*int32)(unsafe.Add(b, uint32(l3))) = bd + (306 + at) - N + N>>2 + 1721119
	*(*int32)(unsafe.Add(b, uint32(L))) = 1
ao:
	bh = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	Fn367(m, i+bh+1, l2, g+4, w, x)
	b = m.M
	a = m.StepsLeft
	bi = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if bi != l0 {
		j = o
		goto b
	}
	bj = *(*int32)(unsafe.Add(b, uint32(w)))
	if bj != v {
		j = o
		goto b
	}
	bk = *(*int32)(unsafe.Add(b, uint32(x)))
	P = bk
	goto aa
ae:
	O = 0
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bg = Fn388(m, l0, v, O^31, l2, g+12, g+8, l3, L)
	b = m.M
	a = m.StepsLeft
	if bg != 0 {
		goto ao
	}
	au = O + 1
	if au != 30 {
		O = au
		goto ap
	}
	goto ad
af:
	if ba != 0 {
		ap = 1
		goto aj
	}
	goto ag
ah:
	bb = base.I32_rem_u_s(l0^-1, int32(400))
	ao = 399 - bb
	goto ai
ak:
	aq = -1
	be = base.I32_div_u_s(p^aq, int32(100))
	N = be ^ aq
	goto al
am:
	at = ar >> (uint(as) % 32)
	goto an
ab:
	if i != 30 {
		i = i + 1
		goto Y
	}
	goto ac
g:
	bq = base.I32_div_u_s(0-l0, int32(100))
	Q = bq ^ -1
	goto h
i:
	ax = av >> (uint(aw) % 32)
	goto j
l:
	z = 1
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bt = Fn388(m, R, 1, z, l2, e+28, e+24, e+12, e+8)
	b = m.M
	a = m.StepsLeft
	if bt == 0 {
		goto ar
	}
as:
	bu = *(*int32)(unsafe.Add(b, uint32(e)+12))
	aG = bu
	goto q
ar:
	if z != 30 {
		z = z + 1
		goto aq
	}
	goto as
m:
	bv = base.I32_div_u_s(0-R, int32(100))
	S = bv ^ -1
	goto n
o:
	aF = aD >> (uint(aE) % 32)
	goto p
}
func Fn388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, a8, f, b, a9, ba, bb, K, L, bc, l, N, bd, be, u, O int32
	var P, Q, R, v, w, p, q, i, bf, g, d, bg, bh, bi, S, T int32
	var bj, n, U, bk, bl, x, V, W, X, Y, y, bm, Z, bn, bo, bp int32
	var bq, z, br, bs, bt, bu, j, aa, bv, ab, A, ac, ad, B, ae, af int32
	var ag, ah, ai, aj, ak, C, bw, bx, al, am, an, by, ao, bz, bA, bB int32
	var o, bC, e, ap, bD, aq, ar, as, at, bE, bF, D, E, bG, au, av int32
	var aw, ax, bH, bI, F, ay, az, aA, aB, aC, r, aD, aE, G, aF, aG int32
	var aH, aI, aJ, aK, aL, H, bJ, bK, aM, aN, aO, bL, aP, bM, bN, bO int32
	var k int32
	var s, aQ, aR, aS, aT, aU, aV, I, aW, aX, t, aY, aZ, a0, a1, a2 float64
	var a3, J, a4, a5 float64
	var a6, a7 int64
	h = 0
	a8 = m.G0
	f = a8 - 16
	m.G0 = f
	if l1 < h {
		goto e
	}
	b = l1
f:
	if uint32(b-13) < 4294967284 {
		k = h
		goto a
	}
	if l2 < 0 {
		goto g
	}
	o = l2
h:
	bC = base.B2i32(b < 3)
	e = l0 - bC
	if base.F64_eq(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto i
	}
	if b < 3 {
		goto j
	}
	E = b
k:
	bG = base.I32_div_s(E*979-2919, int32(32))
	au = e * 1461
	av = 2
	if e < 0 {
		goto l
	}
	aw = int32(uint32(au) >> (uint(av) % 32))
m:
	if e < 0 {
		goto n
	}
	bI = base.I32_div_u_s(e, int32(100))
	F = bI
o:
	ay = o + bG + aw - F + F>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(ay), l3) != 0 {
		goto p
	}
	aB = ay
	aC = 1
q:
	*(*int32)(unsafe.Add(a, uint32(l7))) = aC
	*(*int32)(unsafe.Add(a, uint32(l6))) = aB
r:
	r = *(*int32)(unsafe.Add(a, uint32(l6)))
	aD = f + 4
	t = base.F64_convert_i32_s(r)
	if uint32(r-538000001) < 3392967295 {
		goto c
	}
	if base.B2i32(base.F64_le(l3, t) == 0)&base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	aE = r << 2
	G = aE - 6884477
	if G < 0 {
		goto s
	}
	aI = 146097
	aJ = base.I32_div_u_s(G, aI)
	aK = G - aJ*aI
	aL = aJ
t:
	a7 = base.I64_extend_i32_u(aK|3) * 2939745
	H = base.I32_wrap_i64(a7)
	bJ = base.B2i32(3598247879 < uint32(H))
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.I32_wrap_i64(int64(uint64(a7)>>32)) + aL*100 + bJ
	bK = base.I32_div_u_s(H, int32(11758980))
	aM = bK*2141 + 197913
	aN = int32(uint32(aM) >> 16)
	if 3598247879 < uint32(H) {
		goto u
	}
	aO = aN
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aO
	bL = base.I32_div_u_s(aM&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bL + 1
w:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bM != l0 {
		k = h
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bN != b {
		k = h
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l5)))
	k = base.B2i32(bO == o)
a:
	m.G0 = f + 16
	m.StepsLeft = c
	return k
e:
	b = l1 + 13
	goto f
x:
	k = h
	goto a
g:
	if base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto y
	}
	a9 = base.I32_rem_s(l0, int32(100))
	if l0&3 == 0 {
		goto z
	}
A:
	if l0 < 0 {
		goto B
	}
	bb = base.I32_rem_u_s(l0, int32(400))
	K = bb
C:
	L = base.B2i32(K == 0)
D:
	bc = *(*int32)(unsafe.Add(a, uint32(L*52+b<<2)+uint32(_consts[5])))
	l = l0 - base.B2i32(uint32(b) < 3)
	if l < 0 {
		goto E
	}
	be = base.I32_div_u_s(l, int32(100))
	u = be
F:
	if uint32(b) < 3 {
		goto G
	}
	O = b
H:
	P = l * 1461
	Q = 2
	if l < 0 {
		goto I
	}
	R = int32(uint32(P) >> (uint(Q) % 32))
J:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bc + (int32(uint32(O*979+62617)>>5)&2047 + R) - u + u>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
K:
	bv = *(*int32)(unsafe.Add(a, uint32(l6)))
	ab = l2 + bv
	A = ab + 1
	ac = f + 4
	s = base.F64_convert_i32_s(A)
	if uint32(A-538000001) < 3392967295 {
		goto d
	}
	if base.B2i32(base.F64_le(l3, s) == 0)&base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	ad = A << 2
	B = ad - 6884477
	if B < 0 {
		goto L
	}
	ah = 146097
	ai = base.I32_div_u_s(B, ah)
	aj = B - ai*ah
	ak = ai
M:
	a6 = base.I64_extend_i32_u(aj|3) * 2939745
	C = base.I32_wrap_i64(a6)
	bw = base.B2i32(3598247879 < uint32(C))
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.I32_wrap_i64(int64(uint64(a6)>>32)) + ak*100 + bw
	bx = base.I32_div_u_s(C, int32(11758980))
	al = bx*2141 + 197913
	am = int32(uint32(al) >> 16)
	if 3598247879 < uint32(C) {
		goto N
	}
	an = am
O:
	*(*int32)(unsafe.Add(a, uint32(l4))) = an
	by = base.I32_div_u_s(al&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(l5))) = by + 1
P:
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bz != l0 {
		k = h
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bA != b {
		k = h
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l5)))
	o = bB
	goto h
y:
	v = 0
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = v ^ 31
	p = f + 12
	q = f + 8
	i = 0
	bf = m.G0
	g = bf - 16
	m.G0 = g
	if b < i {
		goto R
	}
	d = b
S:
	if uint32(d-13) < 4294967284 {
		j = i
		goto b
	}
	if w < 0 {
		goto T
	}
	z = w
U:
	m.StepsLeft = c - 1
	Fn373(m, l0, d, z, l3, l6, l7)
	a = m.M
	c = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.StepsLeft = c - 1
	Fn367(m, br, l3, g+4, p, q)
	a = m.M
	c = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bs != l0 {
		j = i
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if bt != d {
		j = i
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	j = base.B2i32(bu == z)
b:
	m.G0 = g + 16
	if j != 0 {
		goto K
	}
	aa = v + 1
	if aa != 30 {
		v = aa
		goto Q
	}
	goto x
z:
	if a9 != 0 {
		L = 1
		goto D
	}
	goto A
B:
	ba = base.I32_rem_u_s(l0^-1, int32(400))
	K = 399 - ba
	goto C
E:
	N = -1
	bd = base.I32_div_u_s(l^N, int32(100))
	u = bd ^ N
	goto F
G:
	O = b + 12
	goto H
I:
	R = P >> (uint(Q) % 32)
	goto J
R:
	d = b + 13
	goto S
V:
	j = i
	goto b
T:
	if base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto W
	}
	bg = base.I32_rem_s(l0, int32(100))
	if l0&3 == 0 {
		goto X
	}
Y:
	if l0 < 0 {
		goto Z
	}
	bi = base.I32_rem_u_s(l0, int32(400))
	S = bi
aa:
	T = base.B2i32(S == 0)
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(T*52+d<<2)+uint32(_consts[5])))
	n = l0 - base.B2i32(uint32(d) < 3)
	if n < 0 {
		goto ac
	}
	bl = base.I32_div_u_s(n, int32(100))
	x = bl
ad:
	if uint32(d) < 3 {
		goto ae
	}
	V = d
af:
	W = n * 1461
	X = 2
	if n < 0 {
		goto ag
	}
	Y = int32(uint32(W) >> (uint(X) % 32))
ah:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bj + (int32(uint32(V*979+62617)>>5)&2047 + Y) - x + x>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.StepsLeft = c - 1
	Fn367(m, w+bn+1, l3, g+4, p, q)
	a = m.M
	c = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bo != l0 {
		j = i
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if bp != d {
		j = i
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	z = bq
	goto U
W:
	y = 0
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	bm = Fn388(m, l0, d, y^31, l3, g+12, g+8, l6, l7)
	a = m.M
	c = m.StepsLeft
	if bm != 0 {
		goto ai
	}
	Z = y + 1
	if Z != 30 {
		y = Z
		goto aj
	}
	goto V
X:
	if bg != 0 {
		T = 1
		goto ab
	}
	goto Y
Z:
	bh = base.I32_rem_u_s(l0^-1, int32(400))
	S = 399 - bh
	goto aa
ac:
	U = -1
	bk = base.I32_div_u_s(n^U, int32(100))
	x = bk ^ U
	goto ad
ae:
	V = d + 12
	goto af
ag:
	Y = W >> (uint(X) % 32)
	goto ah
d:
	if base.F64_gt(l3, s) != 0 {
		goto ak
	}
	aQ = base.F64_floor(base.F64_div(base.F64_add(s, float64(-1.86721625e+06)), float64(36524.25)))
	aR = base.F64_sub(base.F64_add(aQ, base.F64_convert_i32_s(ab+2)), base.F64_floor(base.F64_mul(aQ, float64(0.25))))
al:
	aS = base.F64_add(aR, float64(1524))
	aT = float64(365.25)
	aU = base.F64_floor(base.F64_div(base.F64_add(aS, float64(-122.1)), aT))
	aV = base.F64_sub(aS, base.F64_floor(base.F64_mul(aU, aT)))
	I = base.F64_floor(base.F64_div(aV, float64(30.6001)))
	ao = base.F64_le(I, float64(13))
	if ao != 0 {
		goto am
	}
	aW = float64(-4715)
an:
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.I32_trunc_sat_f64_s(base.F64_add(aU, aW))
	if ao != 0 {
		goto ao
	}
	aX = float64(-13)
ap:
	*(*int32)(unsafe.Add(a, uint32(l4))) = base.I32_trunc_sat_f64_s(base.F64_add(I, aX))
	*(*int32)(unsafe.Add(a, uint32(l5))) = base.I32_trunc_sat_f64_s(base.F64_sub(aV, base.F64_floor(base.F64_mul(I, float64(30.6001)))))
	goto P
L:
	ae = 6884476 - ad
	af = 146097
	ag = base.I32_div_u_s(ae, af)
	aj = ag*af - ae + 146096
	ak = ag ^ -1
	goto M
N:
	an = am - 12
	goto O
ak:
	aR = s
	goto al
am:
	aW = float64(-4716)
	goto an
ao:
	aX = float64(-1)
	goto ap
i:
	if b < 3 {
		goto aq
	}
	ap = b
ar:
	bD = base.I32_div_s(ap*979-2919, int32(32))
	aq = e * 1461
	ar = 2
	if e < 0 {
		goto as
	}
	as = int32(uint32(aq) >> (uint(ar) % 32))
at:
	if e < 0 {
		goto au
	}
	bF = base.I32_div_u_s(e, int32(100))
	D = bF
av:
	*(*int32)(unsafe.Add(a, uint32(l6))) = o + bD + as - D + D>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto r
aq:
	ap = b + 12
	goto ar
as:
	as = aq >> (uint(ar) % 32)
	goto at
au:
	at = -1
	bE = base.I32_div_u_s(e^at, int32(100))
	D = bE ^ at
	goto av
j:
	E = b + 12
	goto k
l:
	aw = au >> (uint(av) % 32)
	goto m
n:
	ax = -1
	bH = base.I32_div_u_s(e^ax, int32(100))
	F = bH ^ ax
	goto o
p:
	az = 0
	if b < 3 {
		goto aw
	}
	aA = az
ax:
	aB = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(l0+aA+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(E+1), float64(30.6001)))), base.F64_convert_i32_s(o)), float64(-1524)))
	aC = az
	goto q
aw:
	aA = -1
	goto ax
c:
	if base.F64_gt(l3, t) != 0 {
		goto ay
	}
	aY = base.F64_floor(base.F64_div(base.F64_add(t, float64(-1.86721625e+06)), float64(36524.25)))
	aZ = base.F64_sub(base.F64_add(aY, base.F64_convert_i32_s(r+1)), base.F64_floor(base.F64_mul(aY, float64(0.25))))
az:
	a0 = base.F64_add(aZ, float64(1524))
	a1 = float64(365.25)
	a2 = base.F64_floor(base.F64_div(base.F64_add(a0, float64(-122.1)), a1))
	a3 = base.F64_sub(a0, base.F64_floor(base.F64_mul(a2, a1)))
	J = base.F64_floor(base.F64_div(a3, float64(30.6001)))
	aP = base.F64_le(J, float64(13))
	if aP != 0 {
		goto aA
	}
	a4 = float64(-4715)
aB:
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.I32_trunc_sat_f64_s(base.F64_add(a2, a4))
	if aP != 0 {
		goto aC
	}
	a5 = float64(-13)
aD:
	*(*int32)(unsafe.Add(a, uint32(l4))) = base.I32_trunc_sat_f64_s(base.F64_add(J, a5))
	*(*int32)(unsafe.Add(a, uint32(l5))) = base.I32_trunc_sat_f64_s(base.F64_sub(a3, base.F64_floor(base.F64_mul(J, float64(30.6001)))))
	goto w
s:
	aF = 6884476 - aE
	aG = 146097
	aH = base.I32_div_u_s(aF, aG)
	aK = aH*aG - aF + 146096
	aL = aH ^ -1
	goto t
u:
	aO = aN - 12
	goto v
ay:
	aZ = t
	goto az
aA:
	a4 = float64(-4716)
	goto aB
aC:
	a5 = float64(-1)
	goto aD
}
func Fn535(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, az, aA, aB, aC, aD, i, aE, aF, aG, aH, aI, w, N, O, j int32
	var k, aJ, aK, aL, aM, aN, aO, aP, x, aQ, aR, y, aS, ag, l, aT int32
	var aU, aV, aW, aX, n, aY, aZ, a0, a1, a2, f, ah, P, ai, g, a3 int32
	var a4, a5, a6, a7, a8, a9, o, ba, bb, aj, ak, z, e, bc, al, bd int32
	var be, c, bf, h, bg, bh, am, an, Q, p, q, bi, A, R, S, bj int32
	var ao, bk, bl, ap, bm, bn, T, bo, aq, bp, U, ar, as, bq, br, bs int32
	var B, C, D, bt, bu, bv, E, F, G, H, I, bw, bx, by, bz, bA int32
	var bB, r, bC, bD, bE, at, bF, d, bG, s, bH, bI, au, av, V, J int32
	var K, bJ, L, W, X, bK, aw, bL, bM, ax, bN, ay, bO, t, bP, Y int32
	var Z, aa, bQ, bR, bS, ab, ac, ad, ae, af, bT, bU, bV, bW, bX, bY int32
	var u, bZ, b0, b1 int32
	v = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	w = l0
	N = l1
	O = v
	j = v
	k = v
g:
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	x = v
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	y = N
k:
	aS = m.G1
	ag = 0
	if base.B2i32(aS == ag)|base.B2i32(x == ag) != 0 {
		goto l
	}
	d = O
m:
	bG = m.G1
	if bG != 0 {
		goto n
	}
	s = d & 3
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	V = s
	J = j
	K = k
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	X = V
s:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(x == 1) != 0 {
		goto t
	}
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	ax = X
w:
	bN = m.G1
	if bN == 0 {
		goto x
	}
	Y = ax
	Z = J
	aa = K
d:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(x == 2) != 0 {
		goto y
	}
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	m.StepsLeft = b
	return
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = aE
	N = aI
	O = aF
	j = aG
	k = aH
	goto g
b:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = af
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ae
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 20
	m.StepsLeft = b
	return
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	x = aP
	goto i
j:
	aR = base.I32_div_u_s(N+8, int32(9))
	y = aR
	goto k
l:
	l = 0
	aT = m.G1
	if aT == 2 {
		goto B
	}
	f = y
	ah = l
	P = l
	ai = l
	g = l
C:
	a3 = m.G1
	if a3 == 2 {
		goto D
	}
	o = l
E:
	ba = m.G1
	if ba == 0 {
		goto F
	}
	z = ah
	e = ai
G:
	bc = m.G1
	al = 0
	if base.B2i32(bc == al)|base.B2i32(o == al) != 0 {
		goto H
	}
	c = P
I:
	bf = m.G1
	if bf != 0 {
		goto J
	}
	h = base.B2i32(c == 0)
K:
	bg = m.G1
	if bg == 0 {
		goto L
	}
	Q = h
	p = e
	q = g
M:
	bi = m.G1
	if bi == 0 {
		goto N
	}
	S = Q
O:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 1) != 0 {
		goto P
	}
Q:
	bl = m.G1
	if bl == 0 {
		goto R
	}
	ap = S
S:
	bm = m.G1
	bn = m.G1
	if bn != 0 {
		goto T
	}
	T = c + 20
	if q&1 != 0 {
		goto U
	}
	bo = *(*int32)(unsafe.Add(a, uint32(T)))
	aq = bo
V:
	*(*int32)(unsafe.Add(a, uint32(aq))) = f
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	U = T
	ar = bp & 8
W:
	if ar != 0 {
		goto X
	}
	as = 1
Y:
	if as != 0 {
		goto Z
	}
aa:
	bs = m.G1
	if bs == 0 {
		goto ab
	}
	B = U
	C = p
	D = q
c:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(o == 3) != 0 {
		goto ac
	}
ad:
	bv = m.G1
	if bv == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bF = m.G1
	if bF == 1 {
		ab = y
		ac = O
		ad = j
		ae = k
		af = 0
		goto b
	}
	d = at
	goto m
B:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = aY
	ah = aZ
	P = a2
	ai = a0
	g = a1
	goto C
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = I
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = H
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	at = 0
	goto e
D:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	o = a9
	goto E
F:
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = 1
	if uint32(f) <= uint32(aj) {
		goto af
	}
	ak = f
ag:
	z = bb
	e = ak<<2 + 16
	goto G
af:
	ak = aj
	goto ag
H:
	m.StepsLeft = b - 1
	bd = Fn4473(m, z, e, 17212784)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		E = z
		F = P
		G = e
		H = g
		I = 0
		goto a
	}
	c = bd
	goto I
J:
	h = z
	goto K
L:
	if h != 0 {
		B = h
		C = e
		D = g
		goto c
	}
	if c&3 != 0 {
		B = h
		C = e
		D = g
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh&31 != 12 {
		B = h
		C = e
		D = g
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = am & -2
	Q = an
	p = an
	q = am
	goto M
N:
	A = Q
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17212784 {
		ap = A
		goto S
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if R != 0 {
		A = R
		goto ah
	}
	S = R
	goto O
P:
	m.StepsLeft = b - 1
	Fn4019(m, p, 17212784)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bk = m.G1
	if bk == ao {
		E = S
		F = c
		G = p
		H = q
		I = ao
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	U = ap
	ar = f
	goto W
U:
	aq = T
	goto V
X:
	as = bm
	goto Y
Z:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(o == 2) != 0 {
		goto ai
	}
aj:
	goto aa
ai:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		E = U
		F = c
		G = p
		H = q
		I = 2
		goto a
	}
	goto aj
ab:
	at = c
	goto e
ac:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16852159)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		E = B
		F = c
		G = C
		H = D
		I = 3
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	s = y
	goto o
p:
	if s != 0 {
		Y = s
		Z = j
		aa = k
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if bI&31 != 12 {
		Y = s
		Z = j
		aa = k
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = au & -2
	V = av
	J = au
	K = av
	goto q
r:
	L = V
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 17212784 {
		ax = L
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if W != 0 {
		L = W
		goto ak
	}
	X = W
	goto s
t:
	m.StepsLeft = b - 1
	Fn4019(m, K, 17212784)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bL = m.G1
	if bL == aw {
		ab = X
		ac = d
		ad = J
		ae = K
		af = aw
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ay = d + 20
	if J&1 == 0 {
		goto al
	}
	t = ay
am:
	bP = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+12)) = uint16(bP)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	m.StepsLeft = b
	return
al:
	bO = *(*int32)(unsafe.Add(a, uint32(ay)))
	t = bO
	goto am
y:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16852159)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		ab = Y
		ac = d
		ad = Z
		ae = aa
		af = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, X, Y, Z, aa, ab, s, ac, ad, ae, d, j, B, af, ag, ah int32
	var ai, aj, ak, al, h, am, an, t, c, C, ao, e, D, u, k, ap int32
	var E, aq, ar, F, v, f, as, l, at, G, au, av, H, i, I, aw int32
	var J, ax, K, ay, az, aA, aB, aC, L, aD, aE, n, N, aF, aG, aH int32
	var aI, aJ, aK, aL, O, aM, aN, o, aO, P, w, aP, aQ, g, aR, Q int32
	var aS, R, aT, aU, aV, aW, aX, aY, S, aZ, a0, a1, T, a2, U, x int32
	var a3, y, V, a4, W, a5, a6, p, q, r, a7, a8, a9, ba, bb, bc int32
	var z, bd, be, bf int32
	A = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	d = l0
	j = l1
	B = l2
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	h = A
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	c = B
	C = A
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	u = d
	k = j
k:
	ap = m.G1
	E = 0
	if base.B2i32(ap == E)|base.B2i32(h == E) != 0 {
		goto l
	}
	F = u
m:
	v = F
	f = k
b:
	as = m.G1
	if as == 0 {
		goto n
	}
	l = v
o:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
q:
	av = m.G1
	if av != 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	i = H
	I = base.B2i32(1073741823 < uint32(H))
s:
	aw = m.G1
	if I|aw == 0 {
		goto t
	}
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
	U = i
v:
	x = U
w:
	a3 = m.G1
	if a3 == 0 {
		goto x
	}
	y = x
	V = f
y:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
A:
	a6 = m.G1
	if a6 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	ad = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d = ac
	j = ad
	B = ae
	goto e
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = r
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	m.StepsLeft = b
	return 0
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	h = al
	goto g
h:
	an = m.G0
	t = an - 16
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	c = t
	C = base.B2i32(d <= 0)
	goto i
j:
	if C != 0 {
		v = d
		f = j
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if d != 1 {
		y = d
		V = e
		goto y
	}
	D = base.B2i32(e == 2)
	if e == 2 {
		v = D
		f = e
		goto b
	}
	u = D
	k = e
	goto k
l:
	m.StepsLeft = b - 1
	aq = Fn6075(m, 2, k)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		p = u
		q = k
		r = 0
		goto a
	}
	F = aq
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 494
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	l = c + 8
	goto o
p:
	m.StepsLeft = b - 1
	Fn4557(m, 495, l)
	a = m.M
	b = m.StepsLeft
	G = 1
	au = m.G1
	if au == G {
		p = l
		q = f
		r = G
		goto a
	}
	goto q
r:
	i = l
	I = f
	goto s
t:
	J = 1
	x = i<<(uint(J)%32) | J
	goto w
u:
	K = 0
	ay = m.G1
	if ay == 2 {
		goto C
	}
	n = i
	N = K
D:
	aF = m.G1
	if aF == 2 {
		goto E
	}
	O = K
F:
	aM = m.G1
	if aM == 0 {
		goto G
	}
	o = N
H:
	aO = m.G1
	P = 0
	if base.B2i32(aO == P)|base.B2i32(O == P) != 0 {
		goto I
	}
	g = o
J:
	aR = m.G1
	if aR == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a2 = m.G1
	if a2 == 1 {
		p = i
		q = f
		r = 2
		goto a
	}
	U = T
	goto v
C:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 8
	aC = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	aE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = aD
	N = aE
	goto D
L:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = o
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 8
	T = 0
	goto c
E:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	O = aL
	goto F
G:
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	o = aN
	goto H
I:
	w = 1
	m.StepsLeft = b - 1
	aP = Fn3252(m, o, w, w)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == w {
		goto L
	}
	g = aP
	goto J
K:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q&16384 != 0 {
		goto M
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = n
	R = 1
N:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = R
	T = g
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(g))) = Q&-16744449 | 32768
	R = n
	goto N
x:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
z:
	W = 1
	m.StepsLeft = b - 1
	Fn8601(m, y, 0, W)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == W {
		p = y
		q = V
		r = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, B, C, D, E, F, c, G, H, I, J, K, L, N, h, o int32
	var p, q, g, t, u, O, P, Q, R, S, T, U, r, V, W, i int32
	var e, X, v, j, k, s, Y, w, Z, aa, ab, f, ac, ad, x, ae int32
	var l, af, ag, ah, y, ai, z, A, aj, ak, al, am, an, ao, d, ap int32
	var aq, ar int32
	n = 0
	B = m.G1
	if B == 2 {
		goto d
	}
	h = l0
	o = l1
	p = l2
	q = l3
	g = l4
	t = n
	u = n
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	r = n
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	j = p
	k = t
	s = u
i:
	Y = m.G1
	w = 0
	if base.B2i32(Y == w)|base.B2i32(r == w) != 0 {
		goto j
	}
k:
	aa = m.G1
	if aa == 0 {
		goto l
	}
	f = s
m:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	l = j
o:
	af = m.G1
	if af == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 28
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = G
	o = H
	p = I
	q = J
	g = K
	t = N
	u = L
	goto e
a:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = A
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 28
	m.StepsLeft = b
	return 0
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	r = U
	goto g
h:
	W = m.G0
	i = W - 16
	m.G0 = i
	e = p
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X&32512 != 4608 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if v != 0 {
		e = v
		goto q
	}
b:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	j = i + 12
	k = i
	s = e
	goto i
j:
	m.StepsLeft = b - 1
	Fn890(m, h, j)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		z = s
		A = 0
		goto a
	}
	goto k
l:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = ab
	goto m
n:
	m.StepsLeft = b - 1
	ad = Fn774(m, h, o, f, q, g)
	a = m.M
	b = m.StepsLeft
	x = 1
	ae = m.G1
	if ae == x {
		z = f
		A = x
		goto a
	}
	l = ad
	goto o
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag&32767 | ah<<15
	if f == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	switch int32(uint32(y)>>8)&127 - 19 {
	case 0, 2:
		goto r
	default:
	}
c:
	m.G0 = k + 16
	m.StepsLeft = b
	return l
r:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y&32767 | ai<<15
	goto c
}
func Fn804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var p, v, w, x, y, z, c, A, B, C, D, E, F, G, H, I int32
	var f, l, n, o, g, h, i, j, q, J, K, L, N, O, P, Q int32
	var r, R, S, k, T, s, U, V, b, W, t, X, Y, Z, aa, ab int32
	var ac, ad, ae, d, af, ag, ah int32
	var u, ai, aj, ak, al, am, an, ao, ap int64
	p = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	f = l0
	l = l1
	n = l2
	o = l3
	g = l4
	h = l5
	i = l6
	j = l7
	q = p
b:
	J = m.G1
	if J == 2 {
		goto c
	}
	r = p
d:
	R = m.G1
	if R == 0 {
		goto e
	}
	k = q
f:
	T = m.G1
	s = 0
	if base.B2i32(T == s)|base.B2i32(r == s) != 0 {
		goto g
	}
	b = k
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 36
	z = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	I = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = A
	l = B
	n = C
	o = D
	g = E
	h = F
	i = G
	j = H
	q = I
	goto b
j:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 36
	m.StepsLeft = e
	return 0
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	r = Q
	goto d
e:
	S = *(*int32)(unsafe.Add(a, uint32(f)+204))
	k = S
	goto f
g:
	m.StepsLeft = e - 1
	U = Fn5868(m, k, 8, 84)
	a = m.M
	e = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto j
	}
	b = U
	goto h
i:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = u
	*(*int64)(unsafe.Add(a, uint32(b+12))) = u
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 2048
	ai = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	t = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = t + 1
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = X&32767 | Y<<15
	ak = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = al
	am = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = am
	an = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ap
	m.StepsLeft = e
	return b
}
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, w, x, y, z, A, f, B, C, D, E, F, g, j, e, h int32
	var l, G, H, I, J, K, L, N, p, O, n, P, Q, k, R, q int32
	var S, T, b, U, r, s, V, W, c, X, t, Y, u, Z, aa, ab int32
	var ac, ad, ae, af, i, ag, ah, ai int32
	var v, aj, ak, al int64
	o = 0
	w = m.G1
	if w == 2 {
		goto b
	}
	g = l0
	j = l1
	e = l2
	h = l3
	l = o
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	p = o
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	n = l
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	k = n
i:
	R = m.G1
	q = 0
	if base.B2i32(R == q)|base.B2i32(p == q) != 0 {
		goto j
	}
	b = k
k:
	U = m.G1
	if U == 0 {
		goto l
	}
a:
	Z = m.G1
	if Z == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 20
	A = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = B
	j = D
	e = E
	h = F
	l = C
	goto c
n:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 20
	m.StepsLeft = d
	return 0
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	p = N
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	n = base.B2i32(j == 0)
	goto g
h:
	if n != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+204))
	k = Q
	goto i
j:
	m.StepsLeft = d - 1
	S = Fn5868(m, k, 43, 36)
	a = m.M
	d = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto n
	}
	b = S
	goto k
l:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = v
	*(*int64)(unsafe.Add(a, uint32(b+12))) = v
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	aj = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ak
	r = *(*int32)(unsafe.Add(a, uint32(g)+208))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = r + s
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W&32767 | V<<15
	c = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if c != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b
	goto a
o:
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X + 1
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if t != 0 {
		goto q
	}
	u = c
r:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	al = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = al
	goto p
q:
	Y = *(*int32)(unsafe.Add(a, uint32(t)+28))
	u = Y
	goto r
m:
	m.StepsLeft = d
	return e
}
func Fn968(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, I, J, K, L, N, k, O, P, Q, R, c, e, w, o, S int32
	var T, U, V, W, X, Y, l, Z, d, aa, ab, x, y, f, g, z int32
	var ac, p, A, ad, B, ae, af, ag, C, ah, D, q, ai, h, i, aj int32
	var E, ak, al, F, G, H, am, an, r, ao, ap, aq, s, t, u, v int32
	var ar, as, at, au, av, aw, n, ax, ay, az int32
	j = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	e = j
	w = j
	o = 1
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	l = j
f:
	Z = m.G1
	if Z != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	f = e
	g = d
	z = j
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
l:
	ad = m.G1
	B = 0
	if base.B2i32(ad == B)|base.B2i32(l == B) != 0 {
		goto m
	}
n:
	af = m.G1
	if af == 0 {
		goto o
	}
p:
	ag = m.G1
	if ag == 0 {
		goto q
	}
	h = f
	i = g
a:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	al = m.G1
	if al == 0 {
		goto t
	}
	F = c
	G = h
	H = i
u:
	am = m.G1
	if am == 0 {
		goto v
	}
	r = F
w:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	aq = m.G1
	if aq == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c = O
	e = R
	w = Q
	o = P
	goto d
b:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = v
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 16
	m.StepsLeft = b
	return 0
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	l = Y
	goto f
g:
	d = w
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab&31 != 12 {
		h = e
		i = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = x & -2
	f = x
	g = y
	z = y
	goto j
k:
	p = z
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 17313032 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if A != 0 {
		p = A
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17313032)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		s = c
		t = f
		u = g
		v = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C = c + 20
	if f&1 != 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ah
C:
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	if o != 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return q
B:
	D = C
	goto C
D:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ai == 0 {
		F = q
		G = f
		H = g
		goto u
	}
	goto E
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16828354)
	a = m.M
	b = m.StepsLeft
	E = 1
	ak = m.G1
	if ak == E {
		s = c
		t = h
		u = i
		v = E
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	r = an
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, r, 16798143, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		s = r
		t = G
		u = H
		v = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1298(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ae, af, ag, ah, ai, t, aj, ak, al, l, u, v, am, an, ao int32
	var ap, aq, ar, as, e, at, J, w, au, av, aw, ax, ay, K, az, aA int32
	var n, x, aB, aC, aD, aE, aF, aG, aH, aI, L, N, aJ, aK, O, aL int32
	var aM, aN, aO, aP, aQ, aR, P, aS, aT, aU, Q, aV, c, aW, aX, o int32
	var aY, aZ, a0, a1, a2, a3, R, a4, a5, p, y, a6, a7, a8, a9, ba int32
	var bb, bc, bd, S, be, bf, T, bg, bh, bi, bj, bk, bl, bm, U, bn int32
	var bo, bp, V, W, bq, f, br, z, bs, bt, g, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, q, bD, A, bE, bF, bG, bH, bI, B, bJ, bK, bL int32
	var C, d, X, bM, bN, bO, bP, bQ, bR, bS, D, bT, bU, E, Y, r int32
	var bV, bW, bX, Z, bY, bZ, F, b0, G, b1, b2, aa, b3, b4, ab, ac int32
	var b5, b6, b7, b8, b9, ca, H, cb, cc, cd, ce, cf, ad, cg, ch, ci int32
	var h, i, j, k, cj, ck, cl, cm, cn, co, I, cp, cq, cr int32
	_, _, _, _ = bv, by, b2, cg
	s = 0
	ae = m.G1
	if ae == 2 {
		goto h
	}
	l = l0
	u = s
	v = s
i:
	am = m.G1
	if am == 2 {
		goto j
	}
	e = s
k:
	at = m.G1
	J = 0
	if base.B2i32(at == J)|base.B2i32(e == J) != 0 {
		goto l
	}
	c = u
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	o = v
o:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 1) != 0 {
		goto p
	}
	f = l
q:
	br = m.G1
	if br != 0 {
		goto r
	}
	z = base.B2i32(f == 2)
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	g = z
u:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
w:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
y:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 4) != 0 {
		goto z
	}
	q = f
A:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 5) != 0 {
		goto B
	}
C:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(e == 6) != 0 {
		goto D
	}
b:
	ci = m.G1
	if ci == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 12
	ai = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+4))
	al = *(*int32)(unsafe.Add(a, uint32(t)+8))
	l = aj
	u = al
	v = ak
	goto i
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = k
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(I))) = h
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = i
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	m.StepsLeft = b
	return 0
j:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	e = as
	goto k
l:
	w = 0
	au = m.G1
	if au == 2 {
		goto F
	}
	n = w
	x = w
G:
	aB = m.G1
	aC = m.G1
	if aC == 2 {
		goto H
	}
	L = w
I:
	if base.B2i32(aB == 0)|base.B2i32(L == 0) != 0 {
		goto J
	}
	O = n
K:
	aL = m.G1
	if aL == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = m.G1
	if aV == 1 {
		h = l
		i = u
		j = v
		k = 0
		goto a
	}
	c = Q
	goto m
F:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = az
	x = aA
	goto G
M:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = N
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = x
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	Q = 0
	goto c
H:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	L = aI
	goto I
J:
	N = 0
	m.StepsLeft = b - 1
	aJ = Fn8697(m, n, x, N)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto M
	}
	O = aJ
	goto K
L:
	Q = O
	goto c
n:
	aX = *(*int32)(unsafe.Add(a, _consts[9]))
	o = aX
	goto o
p:
	aZ = m.G1
	if aZ == 2 {
		goto N
	}
	p = l
	y = o
O:
	a6 = m.G1
	a7 = m.G1
	if a7 == 2 {
		goto P
	}
	S = 0
Q:
	if base.B2i32(a6 == 0)|base.B2i32(S == 0) != 0 {
		goto R
	}
	T = p
S:
	bg = m.G1
	if bg == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = 1
	bq = m.G1
	if bq == W {
		h = l
		i = c
		j = o
		k = W
		goto a
	}
	f = V
	goto q
N:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	a5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	p = a4
	y = a5
	goto O
U:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(U))) = p
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = y
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 8
	V = 0
	goto d
P:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	S = bd
	goto Q
R:
	m.StepsLeft = b - 1
	be = Fn8485(m, p, y, 2)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto U
	}
	T = be
	goto S
T:
	V = T
	goto d
r:
	z = o
	goto s
t:
	if z != 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = bt - 1
	goto u
v:
	m.StepsLeft = b - 1
	bv = Fn7528(m, c, g)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		h = f
		i = c
		j = g
		k = 2
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	by = Fn7565(m, c, 16942047, 8)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		h = f
		i = c
		j = g
		k = 3
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	bB = Fn7660(m, f)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = f
		i = c
		j = g
		k = 4
		goto a
	}
	q = bB
	goto A
B:
	A = 0
	bE = m.G1
	if bE == 2 {
		goto V
	}
	C = c
	d = q
	X = A
W:
	bM = m.G1
	if bM == 2 {
		goto X
	}
	D = A
Y:
	bT = m.G1
	if bT == 0 {
		goto Z
	}
	Y = A
	r = X
aa:
	bV = m.G1
	if bV == 0 {
		goto ab
	}
ac:
	bX = m.G1
	Z = 0
	if base.B2i32(bX == Z)|base.B2i32(D == Z) != 0 {
		goto ad
	}
	F = d
ae:
	b0 = m.G1
	if b0 == 0 {
		goto af
	}
ag:
	G = F
ah:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(D == 1) != 0 {
		goto ai
	}
aj:
	b4 = m.G1
	if b4 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ce = m.G1
	if ce == 1 {
		h = q
		i = c
		j = g
		k = 5
		goto a
	}
	goto C
V:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 12
	bI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	bK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = bJ
	d = bK
	X = bL
	goto W
f:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = ac
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(H))) = C
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = r
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 12
	goto e
X:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	D = bS
	goto Y
Z:
	bU = m.G0
	E = bU - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = d
	Y = base.B2i32(d == 0)
	r = E
	goto aa
ab:
	if Y != 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if bW&31 == 5 {
		G = d
		goto ah
	}
g:
	goto ac
ad:
	m.StepsLeft = b - 1
	bY = Fn6094(m, d, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		ab = d
		ac = 0
		goto f
	}
	F = bY
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
	goto ag
ai:
	m.StepsLeft = b - 1
	b2 = Fn7633(m, C, G)
	a = m.M
	b = m.StepsLeft
	aa = 1
	b3 = m.G1
	if b3 == aa {
		ab = G
		ac = aa
		goto f
	}
	goto aj
ak:
	m.G0 = r + 16
	goto e
D:
	ad = 1
	m.StepsLeft = b - 1
	cg = Fn7565(m, c, 16942009, ad)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == ad {
		h = q
		i = c
		j = g
		k = 6
		goto a
	}
	goto b
E:
	m.StepsLeft = b
	return c
}
func Fn1344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, X, Y, Z, aa, ab, i, ac, ad, ae, af, ag, j, d, e, I int32
	var v, ah, ai, aj, ak, al, am, an, f, ao, ap, J, w, K, aq, ar int32
	var p, as, at, x, L, au, N, av, aw, O, ax, q, ay, P, y, az int32
	var aA, aB, aC, aD, g, aE, aF, aG, aH, aI, aJ, r, z, A, B, C int32
	var Q, aK, aL, aM, aN, aO, aP, aQ, R, aR, aS, D, aT, S, aU, aV int32
	var T, aW, aX, aY, aZ, a0, a1, a2, h, a3, a4, a5, U, a6, E, a7 int32
	var c, s, a8, V, a9, ba, bb, bc, F, bd, be, W, t, bf, bg, bh int32
	var G, bi, bj, bk, H, bl, bm, k, l, n, bn, bo, bp, bq, br, bs int32
	var o, bt, bu, bv int32
	u = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	j = l0
	d = l1
	e = l2
	I = u
	v = u
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	f = u
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	p = I
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	q = p
j:
	ay = m.G1
	P = 0
	if base.B2i32(ay == P)|base.B2i32(f == P) != 0 {
		goto k
	}
	E = j
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	c = E
	s = q
n:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
p:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(f == 2) != 0 {
		goto q
	}
	F = s
r:
	bd = m.G1
	be = m.G1
	if be != 0 {
		goto s
	}
	W = base.B2i32(F == 2)
t:
	if base.B2i32(bd == 0)&W == 0 {
		goto u
	}
v:
	bm = m.G1
	if bm == 0 {
		goto w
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
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = ac
	d = ag
	e = ad
	I = ae
	v = af
	goto d
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = n
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = v
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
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
	f = an
	goto f
g:
	ap = m.G0
	J = 16
	w = ap - J
	m.G0 = w
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	aq = *(*int32)(unsafe.Add(a, uint32(K+8)))
	m.StepsLeft = b - 1
	ar = Fn8588(m, aq)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + J
	p = base.B2i32(ar != 0)
	goto h
i:
	if p != 0 {
		c = j
		s = p
		goto n
	}
	at = m.G0
	x = at - 16
	m.G0 = x
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = L
	au = *(*int32)(unsafe.Add(a, uint32(L+8)))
	m.StepsLeft = b - 1
	N = Fn8605(m, au)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto x
	}
	O = 0
y:
	m.G0 = x + 16
	m.StepsLeft = b - 1
	ax = Fn7945(m, O)
	a = m.M
	b = m.StepsLeft
	q = ax
	goto j
x:
	av = *(*int32)(unsafe.Add(a, uint32(N+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+32)))
	O = aw
	goto y
k:
	y = 0
	az = m.G1
	if az == 2 {
		goto z
	}
	r = e
	z = q
	A = j
	B = d
	C = y
	Q = y
A:
	aK = m.G1
	if aK == 2 {
		goto B
	}
	R = y
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
	D = Q
E:
	aT = m.G1
	S = 0
	if base.B2i32(aT == S)|base.B2i32(R == S) != 0 {
		goto F
	}
	T = r
G:
	aW = m.G1
	if aW == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a6 = m.G1
	if a6 == 1 {
		k = j
		l = q
		n = 0
		goto a
	}
	E = U
	goto l
z:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	r = aE
	z = aF
	A = aG
	B = aH
	C = aI
	Q = aJ
	goto A
I:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 24
	U = 0
	goto b
B:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	R = aQ
	goto C
D:
	m.StepsLeft = b - 1
	aS = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	D = aS
	goto E
F:
	m.StepsLeft = b - 1
	aU = Fn3843(m, r, z, A, B, C, D)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto I
	}
	T = aU
	goto G
H:
	U = T
	goto b
m:
	m.StepsLeft = b
	return E
o:
	m.StepsLeft = b - 1
	Fn1384(m, c, d, 16876474)
	a = m.M
	b = m.StepsLeft
	V = 1
	a9 = m.G1
	if a9 == V {
		k = c
		l = s
		n = V
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	bb = Fn1383(m, c, d, e)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		k = c
		l = s
		n = 2
		goto a
	}
	F = bb
	goto r
s:
	W = v
	goto t
u:
	t = F
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	G = t
L:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
	H = G
N:
	bl = m.G1
	if base.B2i32(bl == 0)&base.B2i32(H != 2) != 0 {
		t = H
		goto J
	}
	goto v
K:
	m.StepsLeft = b - 1
	bg = Fn8777(m, t)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		k = c
		l = t
		n = 3
		goto a
	}
	G = bg
	goto L
M:
	m.StepsLeft = b - 1
	bj = Fn1383(m, c, d, e)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		k = c
		l = G
		n = 4
		goto a
	}
	H = bj
	goto N
w:
	m.StepsLeft = b
	return e
}
func Fn1498(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Y, Z, aa, ab, ac, v, ad, ae, af, d, i, F, ag, ah, ai int32
	var aj, ak, al, am, j, an, e, ao, ap, G, H, f, g, I, aq, w int32
	var J, ar, K, as, at, au, L, x, N, o, av, y, aw, ax, ay, az int32
	var aA, z, aB, aC, aD, c, O, P, aE, aF, aG, aH, aI, aJ, aK, Q int32
	var aL, aM, R, A, p, aN, aO, aP, S, aQ, aR, q, B, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, C, a1, a2, a3, T, a4, a5, h, k, l int32
	var a6, a7, a8, U, V, W, a9, ba, D, bb, bc, bd, r, s, t, u int32
	var be, bf, bg, bh, bi, bj, E, bk, bl, bm int32
	var X int64
	n = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	d = l0
	i = n
	F = n
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	j = n
g:
	an = m.G1
	if an != 0 {
		goto h
	}
	e = base.B2i32(d == 0)
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	f = i
	g = e
	I = n
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
m:
	ar = m.G1
	K = 0
	if base.B2i32(ar == K)|base.B2i32(j == K) != 0 {
		goto n
	}
o:
	at = m.G1
	if at == 0 {
		goto p
	}
q:
	au = m.G1
	if au == 0 {
		goto r
	}
	o = d
s:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	h = o
	k = f
	l = g
b:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	U = h
	V = k
	W = l
z:
	a9 = m.G1
	if a9 == 0 {
		goto A
	}
	D = U
B:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	bd = m.G1
	if bd == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 12
	ac = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	ae = *(*int32)(unsafe.Add(a, uint32(v)+4))
	af = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d = ad
	i = af
	F = ae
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
	E = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = s
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 12
	m.StepsLeft = b
	return 0
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	j = am
	goto g
h:
	e = F
	goto i
j:
	if e != 0 {
		h = d
		k = i
		l = e
		goto b
	}
	if d&3 != 0 {
		h = d
		k = i
		l = e
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap&31 != 12 {
		h = d
		k = i
		l = e
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = G & -2
	f = G
	g = H
	I = H
	goto k
l:
	w = I
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 17924852 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)+52))
	if J != 0 {
		w = J
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17924852)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		r = d
		s = f
		t = g
		u = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	L = d + 20
	if f&1 == 0 {
		goto G
	}
	N = L
H:
	o = N
	goto s
G:
	x = *(*int32)(unsafe.Add(a, uint32(L)))
	if x == 0 {
		U = x
		V = f
		W = g
		goto z
	}
	N = x
	goto H
t:
	y = 0
	aw = m.G1
	if aw == 2 {
		goto I
	}
	c = o
	O = y
	P = y
J:
	aE = m.G1
	if aE == 2 {
		goto K
	}
	Q = y
L:
	aL = m.G1
	if aL == 0 {
		goto M
	}
	R = O
	A = P
N:
	p = R
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if aN == 0 {
		goto P
	}
Q:
	aP = m.G1
	S = 0
	if base.B2i32(aP == S)|base.B2i32(Q == S) != 0 {
		goto R
	}
S:
	aR = m.G1
	if aR == 0 {
		goto T
	}
U:
	aU = m.G1
	if aU == 0 {
		goto V
	}
c:
	T = 1
	a4 = m.G1
	if a4 == T {
		r = o
		s = f
		t = g
		u = T
		goto a
	}
	goto u
I:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	aC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = aB
	O = aC
	P = aD
	goto J
W:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	goto c
K:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Q = aK
	goto L
M:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	R = aM
	A = c + 8
	goto N
P:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aO == p+8 {
		goto X
	}
Y:
	goto Q
X:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto Y
R:
	m.StepsLeft = b - 1
	Fn1416(m, p)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto W
	}
	goto S
T:
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if q == A {
		goto U
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	p = B
	goto O
V:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = X
	goto c
v:
	m.StepsLeft = b
	return 2
w:
	m.StepsLeft = b - 1
	Fn4020(m, h, 16828834)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		r = h
		s = k
		t = l
		u = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ba = *(*int32)(unsafe.Add(a, _consts[8]))
	D = ba
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, D, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		r = D
		s = V
		t = W
		u = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1502(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, K, L, N, O, P, s, Q, R, S, c, h, y, T, U, V int32
	var W, X, Y, Z, i, aa, d, ab, ac, z, A, B, e, f, ad, t int32
	var C, ae, D, af, ag, ah, E, u, F, n, ai, aj, G, ak, v, al int32
	var g, j, k, am, an, ao, H, I, J, ap, aq, w, ar, as, at, o int32
	var p, q, r, au, av, aw, ax, ay, az, x, aA, aB, aC int32
	l = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	c = l0
	h = l
	y = l
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	i = l
f:
	aa = m.G1
	if aa != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	B = l
	e = h
	f = d
j:
	ad = m.G1
	if ad == 0 {
		goto k
	}
l:
	ae = m.G1
	D = 0
	if base.B2i32(ae == D)|base.B2i32(i == D) != 0 {
		goto m
	}
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
p:
	ah = m.G1
	if ah == 0 {
		goto q
	}
	n = c
r:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	v = n
t:
	al = m.G1
	if al == 0 {
		goto u
	}
	g = v
	j = e
	k = f
b:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 0 {
		goto x
	}
	H = g
	I = j
	J = k
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	w = H
A:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	at = m.G1
	if at == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = *(*int32)(unsafe.Add(a, uint32(s)+4))
	S = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = Q
	h = S
	y = R
	goto d
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = r
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 12
	m.StepsLeft = b
	return 0
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	i = Z
	goto f
g:
	d = y
	goto h
i:
	if d != 0 {
		g = c
		j = h
		k = d
		goto b
	}
	if c&3 != 0 {
		g = c
		j = h
		k = d
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&31 != 12 {
		g = c
		j = h
		k = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = z & -2
	B = A
	e = z
	f = A
	goto j
k:
	t = B
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17924852 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if C != 0 {
		t = C
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17924852)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		o = c
		p = e
		q = f
		r = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	E = c + 20
	if e&1 == 0 {
		goto F
	}
	F = E
G:
	n = F
	goto r
F:
	u = *(*int32)(unsafe.Add(a, uint32(E)))
	if u == 0 {
		H = u
		I = e
		J = f
		goto y
	}
	F = u
	goto G
s:
	m.StepsLeft = b - 1
	aj = Fn1429(m, n)
	a = m.M
	b = m.StepsLeft
	G = 1
	ak = m.G1
	if ak == G {
		o = n
		p = e
		q = f
		r = G
		goto a
	}
	v = aj
	goto t
u:
	m.StepsLeft = b
	return v
v:
	m.StepsLeft = b - 1
	Fn4020(m, g, 16828834)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		o = g
		p = j
		q = k
		r = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	w = aq
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, w, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		o = w
		p = I
		q = J
		r = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1503(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, K, L, N, O, P, s, Q, R, S, c, h, y, T, U, V int32
	var W, X, Y, Z, i, aa, d, ab, ac, z, A, B, e, f, ad, t int32
	var C, ae, D, af, ag, ah, E, u, F, n, ai, aj, G, ak, v, al int32
	var g, j, k, am, an, ao, H, I, J, ap, aq, w, ar, as, at, o int32
	var p, q, r, au, av, aw, ax, ay, az, x, aA, aB, aC int32
	l = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	c = l0
	h = l
	y = l
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	i = l
f:
	aa = m.G1
	if aa != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	B = l
	e = h
	f = d
j:
	ad = m.G1
	if ad == 0 {
		goto k
	}
l:
	ae = m.G1
	D = 0
	if base.B2i32(ae == D)|base.B2i32(i == D) != 0 {
		goto m
	}
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
p:
	ah = m.G1
	if ah == 0 {
		goto q
	}
	n = c
r:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	v = n
t:
	al = m.G1
	if al == 0 {
		goto u
	}
	g = v
	j = e
	k = f
b:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 0 {
		goto x
	}
	H = g
	I = j
	J = k
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	w = H
A:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	at = m.G1
	if at == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = *(*int32)(unsafe.Add(a, uint32(s)+4))
	S = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = Q
	h = S
	y = R
	goto d
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = r
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 12
	m.StepsLeft = b
	return 0
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	i = Z
	goto f
g:
	d = y
	goto h
i:
	if d != 0 {
		g = c
		j = h
		k = d
		goto b
	}
	if c&3 != 0 {
		g = c
		j = h
		k = d
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&31 != 12 {
		g = c
		j = h
		k = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = z & -2
	B = A
	e = z
	f = A
	goto j
k:
	t = B
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17924852 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if C != 0 {
		t = C
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17924852)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		o = c
		p = e
		q = f
		r = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	E = c + 20
	if e&1 == 0 {
		goto F
	}
	F = E
G:
	n = F
	goto r
F:
	u = *(*int32)(unsafe.Add(a, uint32(E)))
	if u == 0 {
		H = u
		I = e
		J = f
		goto y
	}
	F = u
	goto G
s:
	m.StepsLeft = b - 1
	aj = Fn1430(m, n)
	a = m.M
	b = m.StepsLeft
	G = 1
	ak = m.G1
	if ak == G {
		o = n
		p = e
		q = f
		r = G
		goto a
	}
	v = aj
	goto t
u:
	m.StepsLeft = b
	return v
v:
	m.StepsLeft = b - 1
	Fn4020(m, g, 16828834)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		o = g
		p = j
		q = k
		r = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	w = aq
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, w, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		o = w
		p = I
		q = J
		r = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1558(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aZ, a0, a1, a2, a3, w, a4, a5, a6, a7, f, as, at, g, a8 int32
	var a9, ba, bb, bc, bd, be, x, bf, bg, au, S, av, bh, bi, bj, y int32
	var z, bk, aw, ax, bl, bm, bn, bo, bp, T, bq, br, bs, A, B, ay int32
	var bt, bu, bv, bw, bx, by, bz, az, bA, bB, aA, j, bC, aB, bD, bE int32
	var U, bF, bG, bH, bI, aC, bJ, bK, aD, V, bL, bM, bN, bO, bP, bQ int32
	var W, bR, bS, bT, aE, bU, e, bV, C, bW, aF, aG, bX, bY, D, bZ int32
	var X, E, F, b0, G, Y, Z, b1, aa, b2, b3, b4, b5, b6, k, b7 int32
	var b8, b9, ca, cb, ab, ac, H, aH, aI, cc, cd, ce, cf, cg, ch, ci int32
	var aJ, cj, ck, ad, aK, cl, cm, cn, ae, af, co, aL, cp, cq, aM, cr int32
	var cs, ct, cu, cv, cw, cx, l, cy, cz, cA, aN, aO, cB, I, cC, cD int32
	var aP, ag, aQ, cE, cF, cG, ah, ai, cH, aj, cI, cJ, cK, cL, cM, n int32
	var cN, cO, cP, cQ, cR, c, o, p, aR, h, cS, cT, cU, cV, cW, cX int32
	var cY, q, cZ, r, c0, c1, ak, al, c2, aS, c3, c4, i, c5, aT, c6 int32
	var d, s, c7, c8, c9, aU, da, db, aV, dc, am, dd, de, J, df, dg int32
	var dh, aW, aX, di, t, K, L, dj, dk, dl, N, O, P, Q, dm, dn int32
	var do, dp, dq, dr, u, ds, dt, du, dv, an, dw, aY, dx, ao, ap, aq int32
	var ar, dy, dz, dA, dB, dC, dD, R, dE, dF, dG int32
	_ = c8
	v = 0
	aZ = m.G1
	if aZ == 2 {
		goto i
	}
	f = l0
	as = v
	at = v
	g = v
j:
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	x = v
l:
	bf = m.G1
	if bf == 0 {
		goto m
	}
	y = as
	z = at
n:
	bk = m.G1
	aw = 0
	if base.B2i32(bk == aw)|base.B2i32(x == aw) != 0 {
		goto o
	}
	e = y
p:
	bV = m.G1
	if bV != 0 {
		goto q
	}
	C = base.B2i32(e == 0)
r:
	bW = m.G1
	if bW == 0 {
		goto s
	}
	G = e
	Y = C
	Z = g
t:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(x == 1) != 0 {
		goto u
	}
	I = G
v:
	cC = m.G1
	if cC == 0 {
		goto w
	}
	ah = Y
	ai = Z
x:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(x == 2) != 0 {
		goto y
	}
z:
	an = I
A:
	dw = m.G1
	if dw == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
i:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = a4
	as = a7
	at = a5
	g = a6
	goto j
c:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = ar
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(R))) = f
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aq
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	m.StepsLeft = b
	return
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	x = be
	goto l
m:
	bg = m.G0
	au = 16
	S = bg - au
	m.G0 = S
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = av
	bh = *(*int32)(unsafe.Add(a, uint32(av+28)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	m.G0 = S + au
	bj = *(*int32)(unsafe.Add(a, _consts[11]))
	y = bi
	z = bj
	goto n
o:
	ax = 0
	bl = m.G1
	if bl == 2 {
		goto D
	}
	A = y
	B = z
	ay = ax
E:
	bt = m.G1
	if bt == 2 {
		goto F
	}
	az = ax
G:
	bA = m.G1
	if bA == 0 {
		goto H
	}
	j = ay
I:
	bC = m.G1
	aB = 0
	if base.B2i32(bC == aB)|base.B2i32(az == aB) != 0 {
		goto J
	}
	U = A
K:
	bF = m.G1
	if bF == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bU = m.G1
	if bU == 1 {
		ao = y
		ap = z
		aq = g
		ar = 0
		goto c
	}
	e = aE
	goto p
D:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(T)))
	br = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(T)+8))
	A = bq
	B = br
	ay = bs
	goto E
M:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(W))) = A
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = j
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	aE = 0
	goto f
F:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	az = bz
	goto G
H:
	bB = m.G0
	aA = bB - 16
	m.G0 = aA
	j = aA
	goto I
J:
	m.StepsLeft = b - 1
	bD = Fn4021(m, A, 18089328)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto M
	}
	U = bD
	goto K
L:
	if B == 3249 {
		goto N
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U+24)))
	aC = *(*int32)(unsafe.Add(a, uint32(bI+48)))
	if aC == 0 {
		V = 2
		goto g
	}
	m.StepsLeft = b - 1
	bJ = Fn7974(m, aC, B, j+12)
	a = m.M
	b = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bJ != 0 {
		goto O
	}
	aD = 2
P:
	V = aD
g:
	m.G0 = j + 16
	aE = V
	goto f
N:
	bG = *(*int32)(unsafe.Add(a, uint32(U+24)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+52)))
	V = bH
	goto g
O:
	aD = bK
	goto P
q:
	C = z
	goto r
s:
	if C != 0 {
		E = C
		F = g
		goto d
	}
	aF = e & 3
	if aF != 0 {
		E = aF
		F = g
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	bX = base.B2i32(aG&31 != 12)
	if aG&31 != 12 {
		E = bX
		F = g
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = bY & -2
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = base.B2i32(D == 17925044)
	if D == 17925044 {
		an = e
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if X != 0 {
		D = X
		goto Q
	}
	E = X
	F = bZ
d:
	b0 = *(*int32)(unsafe.Add(a, _consts[12]))
	G = b0
	Y = E
	Z = F
	goto t
u:
	aa = 0
	b2 = m.G1
	if b2 == 2 {
		goto R
	}
	ab = G
	ac = 4
	H = 17925044
	aH = aa
	aI = aa
S:
	cc = m.G1
	if cc == 2 {
		goto T
	}
	aJ = aa
U:
	cj = m.G1
	if cj == 0 {
		goto V
	}
	ae = aH
	af = aI
W:
	co = m.G1
	aL = 0
	if base.B2i32(co == aL)|base.B2i32(aJ == aL) != 0 {
		goto X
	}
	aM = H
Y:
	cr = m.G1
	if cr == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = 1
	cB = m.G1
	if cB == aO {
		ao = G
		ap = Y
		aq = Z
		ar = aO
		goto c
	}
	I = aN
	goto v
R:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ab = b7
	ac = b8
	H = b9
	aH = cb
	aI = ca
	goto S
aa:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ae
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
	aN = 0
	goto h
T:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aJ = ci
	goto U
V:
	ck = m.G0
	ad = ck - 16
	m.G0 = ad
	aK = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aK
	cl = *(*int32)(unsafe.Add(a, uint32(aK+28)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+328)))
	ae = cn
	af = ad
	goto W
X:
	m.StepsLeft = b - 1
	cp = Fn4474(m, ae, ab, ac, H)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto aa
	}
	aM = cp
	goto Y
Z:
	m.G0 = af + 16
	aN = aM
	goto h
w:
	cD = m.G0
	aP = 16
	ag = cD - aP
	m.G0 = ag
	aQ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aQ
	cE = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+8)))
	m.G0 = ag + aP
	cG = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = cF
	ai = cG
	goto x
y:
	aj = 0
	cI = m.G1
	if cI == 2 {
		goto ab
	}
	c = ah
	o = ai
	p = I
	aR = aj
	h = aj
ac:
	cS = m.G1
	if cS == 2 {
		goto ad
	}
	q = aj
ae:
	cZ = m.G1
	if cZ != 0 {
		goto af
	}
	r = base.B2i32(c == 0)
ag:
	c0 = m.G1
	if c0 == 0 {
		goto ah
	}
	al = r
ai:
	c2 = m.G1
	aS = 0
	if base.B2i32(c2 == aS)|base.B2i32(q == aS) != 0 {
		goto aj
	}
	i = al
ak:
	c5 = m.G1
	if c5 == 0 {
		goto al
	}
	d = c
	s = h
am:
	c7 = m.G1
	if c7|s == 0 {
		goto an
	}
	c9 = m.G1
	if d != 0 {
		goto ao
	}
	aU = 1
ap:
	if aU != 0 {
		goto aq
	}
	J = d
ar:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(q == 2) != 0 {
		goto as
	}
	aW = J
at:
	aX = aW
au:
	di = m.G1
	if di == 0 {
		goto a
	}
	t = aX
	K = i
	L = s
e:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(q == 3) != 0 {
		goto av
	}
aw:
	dl = m.G1
	if dl == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	dv = m.G1
	if dv == 1 {
		ao = I
		ap = ah
		aq = ai
		ar = 2
		goto c
	}
	goto z
ab:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 20
	cM = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	cO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = cN
	o = cR
	p = cO
	aR = cP
	h = cQ
	goto ac
b:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = Q
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = P
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 20
	goto a
ad:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	q = cY
	goto ae
af:
	r = aR
	goto ag
ah:
	if r != 0 {
		t = c
		K = r
		L = h
		goto e
	}
	if c&3 != 0 {
		t = c
		K = r
		L = h
		goto e
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ak = c1 & 8
	if ak != 0 {
		t = c
		K = ak
		L = h
		goto e
	}
	al = ak
	goto ai
aj:
	m.StepsLeft = b - 1
	c3 = Fn4021(m, c, 18089328)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		N = c
		O = al
		P = h
		Q = 0
		goto b
	}
	i = c3
	goto ak
al:
	aT = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if o != 3249 {
		c6 = *(*int32)(unsafe.Add(a, uint32(aT+48)))
		d = c6
		s = base.B2i32(p != 2)
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aT+52))) = p
	goto a
an:
	if d == 0 {
		aX = d
		goto au
	}
	m.StepsLeft = b - 1
	c8 = Fn7977(m, d, o)
	a = m.M
	b = m.StepsLeft
	goto a
ao:
	aU = c9
	goto ap
aq:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(q == 1) != 0 {
		goto ay
	}
	am = d
az:
	dd = m.G1
	if dd == 0 {
		goto aA
	}
aB:
	J = am
	goto ar
ay:
	m.StepsLeft = b - 1
	db = Fn7969(m, 0)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dc = m.G1
	if dc == aV {
		N = d
		O = i
		P = s
		Q = aV
		goto b
	}
	am = db
	goto az
aA:
	de = *(*int32)(unsafe.Add(a, uint32(i+24)))
	*(*int32)(unsafe.Add(a, uint32(de+48))) = am
	goto aB
as:
	m.StepsLeft = b - 1
	dg = Fn7975(m, J, o, p)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		N = J
		O = i
		P = s
		Q = 2
		goto b
	}
	aW = dg
	goto at
av:
	m.StepsLeft = b - 1
	Fn4102(m, t)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		N = t
		O = K
		P = L
		Q = 3
		goto b
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	aY = *(*int32)(unsafe.Add(a, uint32(an)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dx
	goto C
}
func Fn1595(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, R, S, T, U, V, s, W, X, Y, c, e, z, Z, aa, ab int32
	var ac, ad, ae, af, f, ag, d, ah, ai, A, B, C, g, h, aj, t int32
	var D, ak, E, al, am, an, F, ao, G, H, i, j, ap, I, aq, ar int32
	var u, v, as, at, au, av, aw, ax, ay, az, l, aA, aB, aC, aD, aE int32
	var aF, aG, w, aH, J, aI, aJ, n, aK, aL, K, aM, L, aN, N, O int32
	var aO, aP, aQ, aR, aS, P, aT, aU, aV, aW, aX, Q, aY, x, aZ, a0 int32
	var a1, o, p, q, r, a2, a3, a4, a5, a6, a7, y, a8, a9, ba int32
	k = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	c = l0
	e = k
	z = k
f:
	Z = m.G1
	if Z == 2 {
		goto g
	}
	f = k
h:
	ag = m.G1
	if ag != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
	C = k
	g = e
	h = d
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
n:
	ak = m.G1
	E = 0
	if base.B2i32(ak == E)|base.B2i32(f == E) != 0 {
		goto o
	}
p:
	am = m.G1
	if am == 0 {
		goto q
	}
r:
	an = m.G1
	if an == 0 {
		goto s
	}
	i = g
	j = h
b:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	u = i
	v = j
w:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	x = c
y:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	a1 = m.G1
	if a1 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 12
	V = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	X = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = W
	e = Y
	z = X
	goto f
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = r
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(y))) = o
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = p
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
	m.StepsLeft = b
	return 0
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	f = af
	goto h
i:
	d = z
	goto j
k:
	if d != 0 {
		i = e
		j = d
		goto b
	}
	if c&3 != 0 {
		i = e
		j = d
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&31 != 12 {
		i = e
		j = d
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = A & -2
	C = B
	g = A
	h = B
	goto l
m:
	t = C
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17925172 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if D != 0 {
		t = D
		goto C
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, h, 17925172)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		o = c
		p = g
		q = h
		r = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	F = c + 20
	if g&1 != 0 {
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ao
E:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		u = g
		v = h
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H)+320)) = 1
	m.StepsLeft = b
	return c
D:
	G = F
	goto E
t:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16873807)
	a = m.M
	b = m.StepsLeft
	I = 1
	aq = m.G1
	if aq == I {
		o = c
		p = i
		q = j
		r = I
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	at = m.G1
	if at == 2 {
		goto F
	}
	l = 16839278
G:
	aA = m.G1
	if aA == 2 {
		goto H
	}
	w = 0
I:
	aH = m.G1
	J = 0
	if base.B2i32(aH == J)|base.B2i32(w == J) != 0 {
		goto J
	}
	n = l
K:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(w == 1) != 0 {
		goto L
	}
	L = n
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aY = m.G1
	if aY == 1 {
		o = c
		p = u
		q = v
		r = 2
		goto a
	}
	x = Q
	goto y
F:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	l = az
	goto G
d:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = O
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + P
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = N
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + P
	Q = 0
	goto c
H:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	w = aG
	goto I
J:
	m.StepsLeft = b - 1
	aI = Fn7547(m, l)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		N = l
		O = 0
		goto d
	}
	n = aI
	goto K
L:
	m.StepsLeft = b - 1
	aL = Fn8435(m, n)
	a = m.M
	b = m.StepsLeft
	K = 1
	aM = m.G1
	if aM == K {
		N = n
		O = K
		goto d
	}
	L = aL
	goto M
N:
	Q = L
	goto c
z:
	m.StepsLeft = b - 1
	Fn3993(m, x, 16873695, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		o = x
		p = u
		q = v
		r = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1605(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, T, U, V, W, X, s, Y, Z, aa, c, e, B, ab, ac, ad int32
	var ae, af, ag, ah, f, ai, d, aj, ak, C, D, E, g, h, al, t int32
	var F, am, G, an, ao, ap, H, aq, I, u, ar, J, i, j, as, K int32
	var at, au, v, w, x, av, aw, ax, ay, az, aA, aB, aC, l, aD, aE int32
	var aF, aG, aH, aI, aJ, y, aK, L, aL, aM, n, aN, aO, N, aP, O int32
	var aQ, P, Q, aR, aS, aT, aU, aV, R, aW, aX, aY, aZ, a0, S, a1 int32
	var z, a2, a3, a4, o, p, q, r, a5, a6, a7, a8, a9, ba, A, bb int32
	var bc, bd int32
	k = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	c = l0
	e = k
	B = k
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	f = k
h:
	ai = m.G1
	if ai != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	E = k
	g = e
	h = d
l:
	al = m.G1
	if al == 0 {
		goto m
	}
n:
	am = m.G1
	G = 0
	if base.B2i32(am == G)|base.B2i32(f == G) != 0 {
		goto o
	}
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	i = g
	j = h
b:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	au = m.G1
	if au == 0 {
		goto v
	}
	v = c
	w = i
	x = j
w:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	z = v
y:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	a4 = m.G1
	if a4 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = Y
	e = aa
	B = Z
	goto f
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = r
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = p
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 12
	m.StepsLeft = b
	return 0
g:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	f = ah
	goto h
i:
	d = B
	goto j
k:
	if d != 0 {
		i = e
		j = d
		goto b
	}
	if c&3 != 0 {
		i = e
		j = d
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&31 != 12 {
		i = e
		j = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = C & -2
	E = D
	g = C
	h = D
	goto l
m:
	t = E
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17925172 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if F != 0 {
		t = F
		goto C
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, h, 17925172)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		o = c
		p = g
		q = h
		r = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	H = c + 20
	if g&1 != 0 {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aq
E:
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	if u == 0 {
		v = u
		w = g
		x = h
		goto w
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(u)+81)))
	if ar != 0 {
		goto F
	}
	J = 6
G:
	m.StepsLeft = b
	return J
D:
	I = H
	goto E
F:
	J = 0
	goto G
t:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16873807)
	a = m.M
	b = m.StepsLeft
	K = 1
	at = m.G1
	if at == K {
		o = c
		p = i
		q = j
		r = K
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aw = m.G1
	if aw == 2 {
		goto H
	}
	l = 16839278
I:
	aD = m.G1
	if aD == 2 {
		goto J
	}
	y = 0
K:
	aK = m.G1
	L = 0
	if base.B2i32(aK == L)|base.B2i32(y == L) != 0 {
		goto L
	}
	n = l
M:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(y == 1) != 0 {
		goto N
	}
	O = n
O:
	aQ = m.G1
	if aQ == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = m.G1
	if a1 == 1 {
		o = v
		p = w
		q = x
		r = 2
		goto a
	}
	z = S
	goto y
H:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	l = aC
	goto I
d:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = Q
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + R
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = P
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + R
	S = 0
	goto c
J:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	y = aJ
	goto K
L:
	m.StepsLeft = b - 1
	aL = Fn7547(m, l)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		P = l
		Q = 0
		goto d
	}
	n = aL
	goto M
N:
	m.StepsLeft = b - 1
	aO = Fn8435(m, n)
	a = m.M
	b = m.StepsLeft
	N = 1
	aP = m.G1
	if aP == N {
		P = n
		Q = N
		goto d
	}
	O = aO
	goto O
P:
	S = O
	goto c
z:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16873695, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		o = z
		p = w
		q = x
		r = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1682(m *base.Module, l0 int64, l1 int64) float64 {
	a := m.M
	var B, f float64
	var aD, g, C, c, D, l, n, h, E, F, o, G, H, I, J, p int32
	var K, L, aE, N, O, P, Q, R, S, q, T, aF, U int32
	var V, aG, aH, W, X, aI, r, Y, d, s, b, Z, aa, t, ab, ac int64
	var ad, ae, af, u, ag, v, ah, ai, i, aj, e, ak, al, j, w, am int64
	var x, an, ao, y, z, ap, aq, ar, as, at, au, av, k, aw, ax, A int64
	var ay, az, aA, aB, aC int64
	B = float64(0)
	aD = m.G0
	g = aD - 16
	m.G0 = g
	if l1 < -348 {
		f = B
		goto a
	}
	if 347 < l1 {
		goto d
	}
	V = base.I64_clz(l0)
	C = base.I32_wrap_i64(V)
	c = base.I32_wrap_i64(l1)
	D = c * 108853 >> 15
	l = C - D - 11
	if 1075 <= l {
		goto e
	}
	n = l
f:
	h = g + 12
	if c < 0 {
		goto g
	}
	if uint32(c) <= 26 {
		goto h
	}
	I = 27
	J = base.I32_div_u_s(c, I)
	p = J + 13
	W = *(*int64)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[13])))
	K = c - J*I
	if K != 0 {
		O = K
		r = W
		P = p
		goto c
	}
	X = W
	L = p
i:
	aE = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	i = X
b:
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = i + base.I64_extend_i32_u(base.B2i32(q != 0))
	e = 32
	ak = int64(uint64(aj) >> (uint(e) % 64))
	al = l0 << (uint(V) % 64)
	j = 4294967295
	w = al & j
	am = ak * w
	x = int64(uint64(al) >> (uint(e) % 64))
	an = aj & j
	ao = an * x
	y = am&j + int64(uint64(w*an)>>(uint(e)%64)) + ao&j
	z = int64(uint64(am)>>(uint(e)%64)) + ak*x + int64(uint64(ao)>>(uint(e)%64)) + int64(uint64(y)>>(uint(e)%64))
	ap = -1
	aq = base.I64_extend_i32_u(C - (n + D) - 3)
	if z&(ap<<(uint(aq)%64)^ap) != 0 {
		goto j
	}
	if q != 0 {
		goto k
	}
	T = 0
l:
	ar = base.I64_extend_i32_u(T)
	as = 32
	at = int64(uint64(int64(uint64(w*ar)>>(uint(as)%64))+ar*x) >> (uint(as) % 64))
	au = z - base.I64_extend_i32_u(base.B2i32(uint64(y&4294967295) < uint64(at)))
	av = base.I64_extend_i32_u(base.B2i32(1 < uint32(base.I32_wrap_i64(y)-base.I32_wrap_i64(at))))
m:
	k = int64(uint64(au) >> (uint(aq) % 64))
	aF = base.B2i32(36028797018963965 < uint64(k))
	U = n - aF
	if U < -971 {
		f = math.Float64frombits(uint64(0x7ff0000000000000))
		goto a
	}
	aw = av | k
	ax = 1
	if 36028797018963965 < uint64(k) {
		goto n
	}
	A = aw
o:
	ay = 2
	az = 1
	aA = A + int64(uint64(A)>>(uint(ay)%64))&az + az
	aB = int64(uint64(aA) >> (uint(ay) % 64))
	if aA&18014398509481984 != 0 {
		goto p
	}
	aC = aB
q:
	f = base.F64_reinterpret_i64(aC)
a:
	m.G0 = g + 16
	return f
d:
	f = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a
e:
	if 1129 < uint32(l) {
		f = B
		goto a
	}
	n = 1074
	goto f
c:
	Y = *(*int64)(unsafe.Add(a, uint32(O<<3)+uint32(_consts[14])))
	d = 4294967295
	s = Y & d
	b = 32
	Z = int64(uint64(r) >> (uint(b) % 64))
	aa = s * Z
	t = int64(uint64(Y) >> (uint(b) % 64))
	ab = r & d
	ac = t * ab
	ad = ab * s
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[15]))))
	af = t * ae
	u = aa&d + ac&d + int64(uint64(ad)>>(uint(b)%64)) + int64(uint64(af)>>(uint(b)%64)) + int64(uint64(ad&d+af&d+int64(uint64(s*ae)>>(uint(b)%64)))>>(uint(b)%64))
	Q = base.I32_wrap_i64(u)
	ag = t * Z
	v = ag&d + int64(uint64(aa)>>(uint(b)%64)) + int64(uint64(ac)>>(uint(b)%64)) + ag&-4294967296 + int64(uint64(u)>>(uint(b)%64))
	if 0 <= v {
		goto r
	}
	ai = v
	S = Q
s:
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	i = ai
	goto b
t:
	N = 12 - o
	aI = *(*int64)(unsafe.Add(a, uint32(N<<3)+uint32(_consts[13])))
	O = 27 - G
	r = aI
	P = N
	goto c
g:
	if c == -1 {
		goto u
	}
	E = 0 - c
	F = 27
	o = base.I32_div_u_s(E, F)
	G = E - o*F
	if G != 0 {
		goto t
	}
	H = 13 - o
	aG = *(*int64)(unsafe.Add(a, uint32(H<<3)+uint32(_consts[13])))
	X = aG
	L = H
	goto i
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = -858993460
	i = -3689348814741910324
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	aH = *(*int64)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[14])))
	i = aH
	goto b
r:
	ah = 1
	R = 1
	ai = int64(uint64(u)>>31)&ah | v<<(uint(ah)%64)
	S = Q<<(uint(R)%32) | R
	goto s
j:
	au = z
	av = 1
	goto m
k:
	T = q ^ -1
	goto l
n:
	A = aw&ax | int64(uint64(k)>>(uint(ax)%64))
	goto o
p:
	aC = aB&4607182418800017407 | base.I64_extend_i32_u(1075-U)<<52
	goto q
}
func Fn1948(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, A, B, C, D, E, e, F, G, H, I, c, f, o, p, J int32
	var K, L, N, O, P, Q, k, R, S, T, d, g, U, V, q, r int32
	var W, X, s, Y, h, Z, aa, l, ab, ac, t, ad, n, ae, u, v int32
	var w, x, y, z, af, ag, ah, ai, aj, ak, i, al, am, an int32
	j = 0
	A = m.G1
	if A == 2 {
		goto b
	}
	c = l0
	f = l1
	o = j
	p = j
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	k = j
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	d = o
	g = p
g:
	U = m.G1
	if U == 0 {
		goto h
	}
i:
	V = m.G1
	q = 0
	if base.B2i32(V == q)|base.B2i32(k == q) != 0 {
		goto j
	}
	s = c
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	h = s
m:
	Z = m.G1
	if Z == 0 {
		goto n
	}
	l = g
o:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	n = d
q:
	ae = m.G1
	if ae == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 16
	E = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = F
	f = I
	o = H
	p = G
	goto c
a:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = z
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 16
	m.StepsLeft = b
	return 0
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	k = Q
	goto e
f:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = T
	g = base.B2i32(S == 0)
	goto g
h:
	if g != 0 {
		h = c
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	goto i
j:
	r = 0
	m.StepsLeft = b - 1
	W = Fn9740(m, d, r)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		x = c
		y = g
		z = r
		goto a
	}
	s = W
	goto k
l:
	m.StepsLeft = b
	return 0
n:
	aa = *(*int32)(unsafe.Add(a, _consts[16]))
	l = aa
	goto o
p:
	m.StepsLeft = b - 1
	ac = m.T0[l].(func(*base.Module, int32, int32) int32)(m, d, 511)
	a = m.M
	b = m.StepsLeft
	t = 1
	ad = m.G1
	if ad == t {
		x = h
		y = l
		z = t
		goto a
	}
	n = ac
	goto q
r:
	if n < 0 {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(f)
	w = n
t:
	m.StepsLeft = b
	return w
s:
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	switch u - 2 {
	case 0, 4, 8, 18, 25, 44, 71:
		w = 5
		goto t
	default:
	case 61:
		v = 3
		goto u
	}
	v = 3850
u:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = u
	m.StepsLeft = b
	return v
}
func Fn1993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	a := m.M
	var t, V, W, d, e, i, f, u, j, v, g, k, w, x, l, y int32
	var z, h, A, n, X, o, Y, B, C, b, D, p, Z, aa, E, F int32
	var ab, ac, G, H, ad, ae, I, J, af, ag, K, L, ah, ai, N, O int32
	var aj, ak, P, Q, al, am, R, S, an, ao, q, T, U, r, s int32
	t = 0
	if l3 == t {
		d = t
		e = 0
	} else {
		V = *(*int32)(unsafe.Add(a, uint32(l3)+4))
		W = *(*int32)(unsafe.Add(a, uint32(l3)))
		d = V
		e = W
	}
	i = l1 + l2
	if l0 == 0 {
		f = l1
		u = e
		j = d
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			v = *(*int32)(unsafe.Add(a, uint32(f+4)))
			g = 16711935
			k = 8
			w = 24
			x = *(*int32)(unsafe.Add(a, uint32(f)))
			l = u + j + (base.I32_rotr(x&g, k) | base.I32_rotr(x, w)&g)
			y = base.I32_rotr(v&g, k) | base.I32_rotr(v, w)&g + j + l
			z = f + k
			if uint32(z) < uint32(i) {
				f = z
				u = l
				j = y
				continue
			}
			break
			break
		}
		r = l
		s = y
	} else {
		if l2&63 != 0 {
			h = l1
			A = e
			n = d
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				X = *(*int32)(unsafe.Add(a, uint32(h)))
				o = X + (A + n)
				Y = *(*int32)(unsafe.Add(a, uint32(h+4)))
				B = o + (Y + n)
				C = h + 8
				if uint32(C) < uint32(i) {
					h = C
					A = o
					n = B
					continue
				}
				break
				break
			}
			r = o
			s = B
		} else {
			b = l1
			D = e
			p = d
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
				aa = *(*int32)(unsafe.Add(a, uint32(b)))
				E = aa + (D + p)
				F = Z + p + E
				ab = *(*int32)(unsafe.Add(a, uint32(b+12)))
				ac = *(*int32)(unsafe.Add(a, uint32(b+8)))
				G = E + ac + F
				H = F + ab + G
				ad = *(*int32)(unsafe.Add(a, uint32(b+20)))
				ae = *(*int32)(unsafe.Add(a, uint32(b+16)))
				I = G + ae + H
				J = H + ad + I
				af = *(*int32)(unsafe.Add(a, uint32(b+28)))
				ag = *(*int32)(unsafe.Add(a, uint32(b+24)))
				K = I + ag + J
				L = J + af + K
				ah = *(*int32)(unsafe.Add(a, uint32(b+36)))
				ai = *(*int32)(unsafe.Add(a, uint32(b+32)))
				N = K + ai + L
				O = L + ah + N
				aj = *(*int32)(unsafe.Add(a, uint32(b+44)))
				ak = *(*int32)(unsafe.Add(a, uint32(b+40)))
				P = N + ak + O
				Q = O + aj + P
				al = *(*int32)(unsafe.Add(a, uint32(b+52)))
				am = *(*int32)(unsafe.Add(a, uint32(b+48)))
				R = P + am + Q
				S = Q + al + R
				an = *(*int32)(unsafe.Add(a, uint32(b+60)))
				ao = *(*int32)(unsafe.Add(a, uint32(b+56)))
				q = R + ao + S
				T = S + an + q
				U = b - -64
				if uint32(U) < uint32(i) {
					b = U
					D = q
					p = T
					continue
				}
				break
				break
			}
			r = q
			s = T
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	m.StepsLeft = c
	return
}
func Fn2040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, Y, Z, aa, ab, ac, e, ad, ae, af, ag, ah, ai, aj, ak, g int32
	var t, u, l, C, D, E, n, al, am, an, ao, ap, aq, ar, v, as int32
	var at, F, au, av, w, b, x, aw, G, o, p, ax, H, y, ay, az int32
	var aA, aB, aC, i, aD, aE, aF, aG, aH, q, j, z, r, I, aI, aJ int32
	var aK, aL, aM, aN, aO, J, aP, aQ, K, c, L, aR, N, A, aS, O int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, k, a4, a5, a6, P int32
	var a7, Q, B, s, a8, R, a9, S, ba, T, bb, bc, U, V, W, X int32
	var bd, be, bf, bg, bh, bi, f, bj, bk, bl int32
	h = 0
	Y = m.G1
	if Y == 2 {
		goto e
	}
	g = l0
	t = l1
	u = l2
	l = l3
	C = h
	D = h
	E = h
	n = h
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	v = h
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	w = C
	b = D
	x = E
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	o = w
	p = n
l:
	ax = m.G1
	H = 0
	if base.B2i32(ax == H)|base.B2i32(v == H) != 0 {
		goto m
	}
	Q = o
n:
	B = p
	s = Q
a:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	S = g
p:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	bc = m.G1
	if bc == 0 {
		goto s
	}
t:
	m.StepsLeft = d
	return
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 32
	ac = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = ad
	t = ak
	u = ae
	l = af
	C = ag
	D = ah
	E = ai
	n = aj
	goto f
b:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = X
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = W
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 32
	m.StepsLeft = d
	return
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	v = ar
	goto h
i:
	at = m.G0
	F = at - 144
	m.G0 = F
	au = *(*int32)(unsafe.Add(a, uint32(g)+200))
	av = *(*int32)(unsafe.Add(a, uint32(g)+208))
	w = av
	b = F
	x = au
	goto j
k:
	if w == 0 {
		B = n
		s = 17013876
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if G == 0 {
		B = n
		s = 16993978
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + 3
	o = b + 32
	p = b + 16
	goto l
m:
	y = 0
	ay = m.G1
	if ay == 2 {
		goto u
	}
	q = 100
	j = o
	z = 16993968
	r = p
	I = y
v:
	aI = m.G1
	if aI == 2 {
		goto w
	}
	J = y
x:
	aP = m.G1
	if aP == 0 {
		goto y
	}
	c = I
	L = y
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
	A = q
B:
	aS = m.G1
	O = 0
	if base.B2i32(aS == O)|base.B2i32(J == O) != 0 {
		goto C
	}
D:
	aU = m.G1
	if aU == 0 {
		goto E
	}
c:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a7 = m.G1
	if a7 == 1 {
		U = g
		V = o
		W = p
		X = 0
		goto b
	}
	Q = P
	goto n
u:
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
	q = aD
	j = aE
	z = aF
	r = aG
	I = aH
	goto v
G:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 20
	P = 0
	goto d
w:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	J = aO
	goto x
y:
	aQ = m.G0
	K = aQ - 32
	m.G0 = K
	c = K
	L = base.B2i32(q <= 0)
	goto z
A:
	if L != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	A = c + 8
	goto B
C:
	m.StepsLeft = d - 1
	Fn1673(m, A, z, r)
	a = m.M
	d = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto G
	}
	goto D
E:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(j+aV))) = uint8(aW)
	goto c
F:
	m.G0 = c + 32
	P = j
	goto d
o:
	R = *(*int32)(unsafe.Add(a, uint32(g)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	a9 = base.I32_div_s(u-l, int32(20))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	S = R
	goto p
q:
	m.StepsLeft = d - 1
	Fn1658(m, t, 16913098, b)
	a = m.M
	d = m.StepsLeft
	T = 1
	bb = m.G1
	if bb == T {
		U = S
		V = s
		W = B
		X = T
		goto b
	}
	goto r
s:
	m.G0 = b + 144
	goto t
}
func Fn2078(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, H, I, J, K, L, i, N, O, P, c, e, j, Q, R, S int32
	var T, U, V, W, k, X, r, Y, Z, f, aa, s, t, ab, g, ac int32
	var ad, ae, u, af, v, w, h, l, ag, ah, x, ai, d, aj, y, z int32
	var ak, al, am, A, n, an, o, ao, ap, aq, ar, as, B, at, C, D int32
	var au, E, F, G, av, aw, ax, ay, az, aA, p, aB, aC, aD int32
	q = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	c = l0
	e = l1
	j = q
c:
	Q = m.G1
	if Q == 2 {
		goto d
	}
	k = q
e:
	X = m.G1
	r = 0
	if base.B2i32(X == r)|base.B2i32(k == r) != 0 {
		goto f
	}
	f = j
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
i:
	s = e
	t = f
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = m.G1
	if ab == 0 {
		goto k
	}
	h = s
	l = t
l:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
	d = l
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	z = h
p:
	ak = m.G1
	if ak == 0 {
		goto q
	}
	A = z
	n = d
r:
	an = m.G1
	if an == 0 {
		goto s
	}
	o = n
t:
	ao = m.G1
	if ao == 0 {
		goto u
	}
v:
	B = o
w:
	at = m.G1
	if at != 0 {
		goto x
	}
	C = 0
y:
	D = C
z:
	au = m.G1
	if au == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = N
	e = P
	j = O
	goto c
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = G
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = F
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 12
	m.StepsLeft = b
	return 0
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	k = W
	goto e
f:
	m.StepsLeft = b - 1
	Y = Fn2072(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		E = e
		F = j
		G = 0
		goto a
	}
	f = Y
	goto g
h:
	switch f {
	case 0:
	default:
		D = f
		goto z
	case 16:
		A = e
		n = f
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto i
k:
	g = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ac != 0 {
		o = g
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	u = *(*int32)(unsafe.Add(a, uint32(ad+ae)+8))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	*(*uint16)(unsafe.Add(a, uint32(c)+70)) = uint16(af)
	v = 16711935
	w = base.I32_rotr(u&v, int32(8))
	h = w | base.I32_rotr(u, int32(24))&v
	l = w
	goto l
m:
	m.StepsLeft = b - 1
	ah = Fn2088(m, c, h)
	a = m.M
	b = m.StepsLeft
	x = 1
	ai = m.G1
	if ai == x {
		E = h
		F = l
		G = x
		goto a
	}
	d = ah
	goto n
o:
	y = base.B2i32(d == 0)
	if d == 0 {
		s = y
		t = d
		goto j
	}
	z = y
	goto p
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	am = al & 247
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(am)
	m.StepsLeft = b
	return d
s:
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	B = n
	goto w
u:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(o)+24)))
	aq = ap - 1
	*(*uint16)(unsafe.Add(a, uint32(c)+70)) = uint16(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	as = ar | 8
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(as)
	goto v
x:
	C = B
	goto y
A:
	m.StepsLeft = b
	return D
}
func Fn2086(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aK, aL, aM, aN, aO, x, aP, aQ, aR, c, y, ab, aS, aT, aU int32
	var aV, aW, aX, aY, ac, aZ, a0, a1, ad, ae, p, l, af, ag, a2, ah int32
	var a3, a4, z, a5, q, A, ai, B, aj, C, D, ak, r, al, am, E int32
	var F, G, an, ao, d, H, s, f, h, ap, a6, I, J, i, g, t int32
	var a7, K, e, u, a8, L, N, O, aq, ar, as, at, n, P, au, a9 int32
	var ba, av, j, aw, v, Q, R, S, bb, bc, T, ax, ay, U, az, aA int32
	var V, bd, aB, aC, be, bf, bg, bh, bi, bj, bk, bl, W, bm, bn, bo int32
	var aD, X, aE, Y, aF, Z, aG, aH, aI, aJ, bp, k, aa int64
	var o float64
	w = 0
	aK = m.G1
	if aK == 2 {
		goto m
	}
	c = l0
	y = w
	ab = w
n:
	aS = m.G1
	if aS == 2 {
		goto o
	}
	ac = w
p:
	aZ = m.G1
	a0 = m.G1
	if a0 != 0 {
		goto q
	}
	a1 = m.G0
	ad = a1 - 16
	m.G0 = ad
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	p = ae
	l = ad
	af = ae & 45
r:
	if af != 0 {
		goto s
	}
	ag = 1
t:
	if ag != 0 {
		goto u
	}
	aC = p
v:
	be = m.G1
	if be == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
m:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c = aP
	y = aQ
	ab = aR
	goto n
y:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(W))) = c
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = l
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	m.StepsLeft = b
	return
o:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	ac = aY
	goto p
q:
	p = y
	l = ab
	af = y
	goto r
s:
	ag = aZ
	goto t
u:
	a2 = m.G1
	ah = 0
	if base.B2i32(a2 == ah)|base.B2i32(ac == ah) != 0 {
		goto z
	}
	z = p
A:
	a5 = m.G1
	if a5 != 0 {
		goto B
	}
	if z&2 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = l + 8
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	aj = 0
	aD = 0
	C = 1
	if B == C {
		goto C
	}
	D = 3 - B
	ak = ai & -2
	if ak <= D {
		F = D
		G = aj
		goto c
	}
	r = D
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q+r))))
	am = base.B2i32(al != 0)
	if al != 0 {
		F = r
		G = am
		goto c
	}
	E = r + 2
	if E < ak {
		r = E
		goto D
	}
	F = E
	G = am
c:
	an = 1
	ao = F ^ an
	d = 2
	H = G
	s = q + B&an
E:
	f = q + ao
	if uint32(f) <= uint32(s) {
		i = s
		g = C
		goto d
	}
	h = s
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[18]))))
	if a6&1 != 0 {
		goto G
	}
	switch ap - 43 {
	case 0:
		goto H
	default:
		J = h
	case 2:
		goto I
	}
e:
	i = J
	g = C
d:
	if uint32(f) <= uint32(i) {
		e = i
		goto f
	}
	t = i
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a7 != 48 {
		e = t
		goto f
	}
	K = t + d
	if uint32(K) < uint32(f) {
		t = K
		goto J
	}
	e = K
f:
	if uint32(f) <= uint32(e) {
		goto K
	}
	u = 0
	X = aD
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(u+e))))
	L = a8 - 48
	if uint32(L) <= 9 {
		goto M
	}
	O = u
	Y = X
N:
	aq = base.B2i32(uint32(L) < 10)
	if 0 <= Y {
		ar = aq
		as = O
		Z = Y
		goto g
	}
	if g != 0 {
		goto O
	}
	aF = int64(-9223372036854775807 - 1)
P:
	at = aq
	n = O
	aH = aF
Q:
	*(*int64)(unsafe.Add(a, uint32(A))) = aH
	if n != 0 {
		goto h
	}
	if i != e {
		goto h
	}
	j = -1
a:
	aw = d * 19
	if uint32(n) < uint32(aw) {
		U = j
		goto i
	}
	if uint32(aw) < uint32(n) {
		goto R
	}
	v = 0
	Q = e
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[19]))))
	bb = base.B2i32(R != S)
	if bb == 0 {
		goto T
	}
U:
	if R != S {
		goto V
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(e+d*18))))
	T = bc - 56
W:
	if T < 0 {
		U = j
		goto i
	}
	if g != 0 {
		goto X
	}
	aI = int64(-9223372036854775807 - 1)
Y:
	*(*int64)(unsafe.Add(a, uint32(A))) = aI
	if g != 0 {
		goto Z
	}
	ax = j
aa:
	if T != 0 {
		goto ab
	}
	ay = ax
ac:
	U = ay
i:
	az = U
ad:
	if 1 < az {
		goto b
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aa = bp
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	V = 4
k:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aB = bd&-3520 | V
ae:
	aC = aB
	goto v
z:
	m.StepsLeft = b - 1
	a3 = Fn1837(m, c, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto y
	}
	z = a3
	goto A
B:
	aB = z
	goto ae
b:
	o = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(o, float64(-9.223372036854775e+18)) != 0 {
		k = int64(-9223372036854775807 - 1)
		goto l
	}
	if base.F64_gt(o, float64(9.223372036854775e+18)) != 0 {
		k = 9223372036854775807
		goto l
	}
	k = base.I64_trunc_sat_f64_s(o)
l:
	if base.F64_eq(o, float64(0)) != 0 {
		aa = k
		goto j
	}
	aA = 8
	if uint64(k-2251799813685248) < 18442240474082181120 {
		V = aA
		goto k
	}
	if base.I64_reinterpret_f64(o) != base.I64_reinterpret_f64(base.F64_convert_i64_s(k)) {
		V = aA
		goto k
	}
	aa = k
	goto j
C:
	ao = ai
	d = 1
	H = aj
	s = q
	goto E
G:
	I = h + d
	if uint32(I) < uint32(f) {
		h = I
		goto F
	}
	J = I
	goto e
H:
	J = h + d
	goto e
I:
	i = h + d
	g = 0
	goto d
g:
	if g != 0 {
		goto af
	}
	aG = 0 - Z
ag:
	at = ar
	n = as
	aH = aG
	goto Q
K:
	ar = 1
	as = 0
	Z = aD
	goto g
M:
	aE = base.I64_extend_i32_u(L) + X*10
	N = u + d
	if uint32(e+N) < uint32(f) {
		u = N
		X = aE
		goto L
	}
	O = N
	Y = aE
	goto N
O:
	aF = 9223372036854775807
	goto P
af:
	aG = Z
	goto ag
h:
	if at|H != 0 {
		j = H
		goto a
	}
	P = n + e
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[18]))))
	if ba&au == 0 {
		j = au
		goto a
	}
	av = P + d
	if uint32(av) < uint32(f) {
		P = av
		goto ah
	}
	j = 0
	goto a
R:
	if g != 0 {
		goto ai
	}
	aJ = int64(-9223372036854775807 - 1)
aj:
	*(*int64)(unsafe.Add(a, uint32(A))) = aJ
	az = 2
	goto ad
T:
	if uint32(v) < 17 {
		v = v + 1
		Q = Q + d
		goto S
	}
	goto U
V:
	T = (base.I32_extend8_s(R) - base.I32_extend8_s(S)) * 10
	goto W
X:
	aI = 9223372036854775807
	goto Y
Z:
	ax = 3
	goto aa
ab:
	ay = 2
	goto ac
ai:
	aJ = 9223372036854775807
	goto aj
w:
	bf = aC & 64493
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bf)
	m.G0 = l + 16
	goto x
}
func Fn2214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var u, g, j, d, k, b, v, w int64
	var h, e, f, x, y, G, H, l, n, I, z, A, o, B, J, C int32
	var D, K, i int32
	var p, q, r, s, t, E, F float64
	_ = J
	u = 0
	if l1 == 0 {
		goto d
	}
	h = 2
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	f = base.B2i32(e == 43) | base.B2i32(e == 45)
	x = f | h
	if uint32(l1) <= uint32(x) {
		goto b
	}
	y = l0 + f
	G = int32(*(*uint8)(unsafe.Add(c, uint32(y))))
	if G != 48 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(c, uint32(y)+1)))
	if H|32 != 120 {
		goto b
	}
	g = u
	l = x
	p = float64(1)
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(c, uint32(l0+l))))
	I = int32(*(*uint8)(unsafe.Add(c, uint32(n)+uint32(_consts[18]))))
	if I&8 == 0 {
		i = h
		goto a
	}
	if 1152921504606846976 <= uint64(g) {
		goto f
	}
	j = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(n<<1))>>7)&9+n)&15) | g<<4
	q = p
g:
	z = l + 1
	if uint32(z) < uint32(l1) {
		g = j
		l = z
		p = q
		goto e
	}
	b = j
	t = q
h:
	if base.F64_gt(t, float64(1)) == 0 {
		goto i
	}
j:
	E = base.F64_mul(t, base.F64_convert_i64_u(b))
	if e != 45 {
		goto k
	}
	F = base.F64_neg(E)
l:
	*(*float64)(unsafe.Add(c, uint32(l3))) = F
	m.StepsLeft = a
	return 1
d:
	m.StepsLeft = a
	return 2
a:
	m.StepsLeft = a
	return i
b:
	if uint32(l1) <= uint32(f) {
		i = h
		goto a
	}
	A = l1 - f
	d = u
	o = l0 + f
	r = float64(1)
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(c, uint32(o))))
	if uint32((B-58)&255) < 246 {
		i = h
		goto a
	}
	J = base.B2i32(uint64(d) < 1152921504606846976)
	if uint64(d) < 1152921504606846976 {
		goto n
	}
	s = base.F64_mul(r, float64(10))
o:
	if uint64(d) < 1152921504606846976 {
		goto p
	}
	k = d
q:
	C = 1
	D = A - C
	if D != 0 {
		A = D
		d = k
		o = o + C
		r = s
		goto m
	}
	b = k
	t = s
	goto h
f:
	j = g
	q = base.F64_mul(p, float64(16))
	goto g
n:
	s = r
	goto o
p:
	k = d*10 + base.I64_extend_i32_u(B)&255 - 48
	goto q
c:
	if b == int64(-9223372036854775807-1) {
		goto r
	}
	v = 0 - b
s:
	if e != 45 {
		goto t
	}
	w = v
u:
	*(*int64)(unsafe.Add(c, uint32(l2))) = w
	i = 0
	goto a
i:
	K = base.B2i32(e != 45)
	if 0 <= b {
		goto c
	}
	if K|base.B2i32(b != int64(-9223372036854775807-1)) == 0 {
		goto c
	}
	goto j
k:
	F = E
	goto l
r:
	v = b
	goto s
t:
	w = b
	goto u
}
func Fn2251(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, K, L, N, O, P, d, Q, R, S, T, U, o, g, v, w int32
	var x, V, W, X, Y, Z, aa, ab, y, ac, z, p, e, ad, q, ae int32
	var A, h, r, s, af, B, ag, ah, c, ai, C, t, aj, j, k, l int32
	var D, E, ak, F, G, H, al, I, n, am, an, ao, ap, aq, ar, as int32
	var f, at, au, av int32
	var aw, J, u int64
	i = 0
	K = m.G1
	if K == 2 {
		goto b
	}
	o = l0
	g = l1
	v = i
	w = i
	x = i
	J = 0
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	y = i
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	p = v
	e = w
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	h = g
	r = p
	s = x
	u = J
i:
	af = m.G1
	B = 0
	if base.B2i32(af == B)|base.B2i32(y == B) != 0 {
		goto j
	}
	c = r
k:
	ai = m.G1
	if ai == 0 {
		goto l
	}
	I = e
m:
	n = I
a:
	am = m.G1
	if am == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 28
	P = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int64)(unsafe.Add(a, uint32(d)+20))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = Q
	g = U
	v = R
	w = S
	x = T
	J = aw
	goto c
o:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = u
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 28
	m.StepsLeft = b
	return 0
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = ab
	goto e
f:
	z = 0
	p = base.B2i32(g == z)
	e = z
	goto g
h:
	if p != 0 {
		n = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = base.B2i32(q == 0)
	if q == 0 {
		n = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = A
	r = ae
	s = q
	u = base.I64_extend_i32_u(A) + 1
	goto i
j:
	m.StepsLeft = b - 1
	ag = Fn1684(m, o, u)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto o
	}
	c = ag
	goto k
l:
	if c == 0 {
		n = e
		goto a
	}
	if h != 0 {
		goto p
	}
q:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(h+c))) = uint8(C)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[18]))))
	if aj < C {
		goto r
	}
s:
	I = c
	goto m
p:
	base.MemoryCopy(m, c, s, h)
	goto q
r:
	if t == 91 {
		goto t
	}
	j = t
u:
	k = 1
	l = c
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k+c))))
	if D == j {
		goto w
	}
	F = D
	G = k
x:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(F)
	H = 1
	k = G + H
	l = l + H
	goto v
t:
	j = 93
	goto u
y:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(al)
	goto s
w:
	E = k + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+E))))
	if j != ak {
		goto y
	}
	F = j
	G = E
	goto x
n:
	m.StepsLeft = b
	return n
}
func Fn2292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, J, K, L, N, O, b, P, Q, R, S, T, U, V, W, X int32
	var e, k, l, n, o, w, x, y, z, Y, Z, aa, ab, ac, ad, ae int32
	var p, af, ag, q, r, ah, A, ai, aj, ak, h, i, s, t, al, B int32
	var am, an, g, ao, C, D, j, u, ap, E, aq, ar, F, v, as, G int32
	var H, I, at, au, av, aw, ax, ay, c, az, aA, aB int32
	f = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	e = l0
	k = l1
	l = l2
	n = l3
	o = l4
	w = f
	x = f
	y = f
	z = f
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	p = f
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	q = w
	r = x
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	h = q
	i = r
	s = y
	t = z
j:
	al = m.G1
	B = 0
	if base.B2i32(al == B)|base.B2i32(p == B) != 0 {
		goto k
	}
	g = h
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
	j = g
	u = i
n:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(p == 1) != 0 {
		goto o
	}
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	F = j
r:
	v = F
a:
	as = m.G1
	if as == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 36
	O = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = P
	k = X
	l = Q
	n = R
	o = S
	w = T
	x = U
	y = V
	z = W
	goto d
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = I
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 36
	m.StepsLeft = d
	return 0
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	p = ae
	goto f
g:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+242)))
	q = 0
	r = ag
	goto h
i:
	if r != 0 {
		v = q
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(A)+392))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+280))
	ak = *(*int32)(unsafe.Add(a, uint32(A)+388))
	h = ak
	i = 1
	s = ai
	t = aj
	goto j
k:
	m.StepsLeft = d - 1
	am = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, s, k, l, n, o, t)
	a = m.M
	d = m.StepsLeft
	an = m.G1
	if an == 1 {
		G = h
		H = i
		I = 0
		goto b
	}
	g = am
	goto l
m:
	if g == 1 {
		goto t
	}
	if g&-3 == 0 {
		v = g
		goto a
	}
	C = i
	D = 16840283
u:
	j = D
	u = C
	goto n
t:
	C = 23
	D = 16895619
	goto u
o:
	m.StepsLeft = d - 1
	Fn1725(m, e, j, 0)
	a = m.M
	d = m.StepsLeft
	E = 1
	aq = m.G1
	if aq == E {
		G = j
		H = u
		I = E
		goto b
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	F = 1
	goto r
s:
	m.StepsLeft = d
	return v
}
func Fn2363(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, L, N, O, P, Q, d, R, S, T, U, V, W, X, Y, l int32
	var g, t, u, v, w, x, y, Z, aa, ab, ac, ad, ae, af, z, ag int32
	var ah, A, n, c, ai, B, C, D, E, o, h, F, p, G, aj, H int32
	var q, r, i, ak, j, al, I, am, an, J, ao, ap, K, k, aq, s int32
	var ar, as, at, au, av, aw, ax, ay, e, az, aA, aB int32
	f = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	l = l0
	g = l1
	t = f
	u = f
	v = f
	w = f
	x = f
	y = f
c:
	Z = m.G1
	if Z == 2 {
		goto d
	}
	z = f
e:
	ag = m.G1
	if ag == 0 {
		goto f
	}
	n = t
	c = u
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	C = n
	D = v
	E = x
i:
	o = C
	h = D
	F = w
	p = E
	G = y
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = m.G1
	if aj == 0 {
		goto k
	}
	r = F
	i = G
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	j = o
n:
	al = m.G1
	I = 0
	if base.B2i32(al == I)|base.B2i32(z == I) != 0 {
		goto o
	}
	J = j
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	K = J
r:
	k = K
s:
	aq = m.G1
	if aq == 0 {
		goto t
	}
a:
	as = m.G1
	if as == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
b:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 32
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	X = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = R
	g = Y
	t = S
	u = T
	v = U
	w = V
	x = W
	y = X
	goto c
w:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 32
	m.StepsLeft = b
	return
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	z = af
	goto e
f:
	ah = m.G0
	A = ah - 32
	m.G0 = A
	n = base.B2i32(g == 0)
	c = A
	goto g
h:
	if n != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B <= 0 {
		goto a
	}
	C = B
	D = g + 8
	E = 0
	goto i
k:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1196
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1197
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1206
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	r = H
	i = base.B2i32(H == q)
	goto l
m:
	if i != 0 {
		k = o
		goto s
	}
	j = c + 4
	goto n
o:
	m.StepsLeft = b - 1
	am = Fn1844(m, j, r)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto w
	}
	J = am
	goto p
q:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	K = ap
	goto r
t:
	s = p + 1
	ar = base.B2i32(s < k)
	if s < k {
		o = k
		h = h + 16
		F = ar
		p = s
		G = i
		goto j
	}
	goto a
u:
	m.G0 = c + 32
	goto v
}
func Fn2430(m *base.Module, l0 int32, l1 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, J, K, L, N, O, g, P, Q, R, S, b, s, t, u, T int32
	var U, V, W, X, Y, Z, o, aa, v, ab, h, i, f, w, ac, x int32
	var ad, y, z, ae, af, p, ag, j, ah, A, ai, d, B, C, aj, ak int32
	var D, al, k, E, F, am, l, an, ao, G, ap, q, aq, ar, r, H int32
	var I, as, at, au, av, aw, ax, n, ay, az, aA int32
	e = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	b = l0
	s = e
	t = e
	u = e
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	o = e
e:
	aa = m.G1
	if aa != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+112))
	h = v
	i = base.I32_wrap_i64(l1)
	f = base.I32_wrap_i64(int64(uint64(l1) >> 32))
	w = base.B2i32(v < ab)
g:
	ac = m.G1
	x = 0
	if w&base.B2i32(ac == x) == x {
		goto h
	}
	j = h
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	B = j
k:
	C = B
l:
	aj = m.G1
	ak = m.G1
	if ak != 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	k = D
	E = base.B2i32(D < al)
n:
	if E != 0 {
		goto o
	}
	F = 1
p:
	if F != 0 {
		goto q
	}
	q = b
r:
	aq = m.G1
	if aq == 0 {
		goto s
	}
t:
	m.StepsLeft = c
	return
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = P
	s = Q
	t = S
	u = R
	goto c
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = I
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 16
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
	o = Z
	goto e
f:
	h = s
	i = t
	f = u
	w = e
	goto g
h:
	ad = m.G1
	y = 0
	if base.B2i32(ad == y)|base.B2i32(o == y) != 0 {
		goto u
	}
	p = h
v:
	ag = m.G1
	if ag == 0 {
		C = p
		goto l
	}
	j = p
	goto i
u:
	z = 1
	m.StepsLeft = c - 1
	ae = Fn1858(m, b, 73, i, z, f)
	a = m.M
	c = m.StepsLeft
	af = m.G1
	if af == z {
		H = h
		I = 0
		goto a
	}
	p = ae
	goto v
j:
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j + A
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = ai + j*20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = 73
	B = d
	goto k
m:
	k = C
	E = f
	goto n
o:
	F = aj
	goto p
q:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	G = b
x:
	ap = m.G1
	if ap == 0 {
		goto y
	}
	q = G
	goto r
w:
	l = 1
	m.StepsLeft = c - 1
	an = Fn1858(m, b, 85, l, l, 0)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == l {
		H = k
		I = l
		goto a
	}
	G = an
	goto x
y:
	m.StepsLeft = c
	return
s:
	*(*int32)(unsafe.Add(a, uint32(q)+108)) = k + 1
	ar = *(*int32)(unsafe.Add(a, uint32(q)+104))
	r = ar + k*20
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(r))) = 4294967381
	goto t
}
func Fn2610(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, x, y, z, A, B, n, C, D, c, o, E, F, G, H, I int32
	var J, K, e, L, p, d, q, N, O, P, Q, R, S, T, U, r int32
	var V, W, X, Y, f, Z, aa, g, ab, ac, s, ad, i, ae, af, ag int32
	var ah, ai, t, u, v, aj, ak, j, al, am, k, l, an, ao, ap, aq int32
	var ar, as, w, at, au, av int32
	_, _ = af, ah
	h = 0
	x = m.G1
	if x == 2 {
		goto d
	}
	c = l0
	o = h
e:
	E = m.G1
	if E == 2 {
		goto f
	}
	e = h
g:
	L = m.G1
	if L == 0 {
		goto h
	}
	d = o
	q = h
i:
	N = m.G1
	if N == 0 {
		goto j
	}
k:
	U = m.G1
	r = 0
	if base.B2i32(U == r)|base.B2i32(e == r) != 0 {
		goto l
	}
m:
	W = m.G1
	if W == 0 {
		goto n
	}
b:
	X = m.G1
	if X == 0 {
		goto o
	}
	f = d
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	g = f
r:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	i = g
t:
	ae = m.G1
	if ae == 0 {
		goto u
	}
	u = i
v:
	v = u
w:
	aj = m.G1
	if aj == 0 {
		goto x
	}
	j = v
y:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
c:
	m.StepsLeft = b
	return
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 8
	B = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	D = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = C
	o = D
	goto e
a:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = l
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 8
	m.StepsLeft = b
	return
f:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	e = K
	goto g
h:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	d = p
	q = base.B2i32(p == 0)
	goto i
j:
	if q != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(O) <= uint32(c) {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(P) <= uint32(c) {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(R)) {
		S = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = S
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return
	}
A:
	T = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if T == 0 {
		goto b
	}
	goto k
B:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn1663(m, d, c)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		k = d
		l = 0
		goto a
	}
	goto m
n:
	m.StepsLeft = b
	return
o:
	Y = *(*int32)(unsafe.Add(a, _consts[20]))
	f = base.B2i32(Y == 0)
	goto p
q:
	if f != 0 {
		v = f
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, _consts[22]))
	g = aa
	goto r
s:
	m.StepsLeft = b - 1
	ac = m.T0[g].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	s = 1
	ad = m.G1
	if ad == s {
		k = g
		l = s
		goto a
	}
	i = ac
	goto t
u:
	af = 18699368
	ag = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ag - i
	ah = 18699404
	ai = *(*int32)(unsafe.Add(a, _consts[24]))
	t = ai - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = t
	u = t
	goto v
x:
	ak = *(*int32)(unsafe.Add(a, _consts[21]))
	j = ak
	goto y
z:
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		k = j
		l = 2
		goto a
	}
	goto c
	goto c
}
func Fn2795(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, y, z, A, B, C, q, D, E, c, r, F, G, H, I, J int32
	var K, L, d, N, l, O, P, g, Q, s, R, S, T, h, U, t int32
	var V, W, X, i, Y, Z, aa, ab, j, ac, ad, k, ae, af, ag, n int32
	var ah, ai, aj, ak, al, u, v, w, am, an, o, ao, ap, aq, e, f int32
	var ar, as, at, au, av, aw, x, ax, ay, az int32
	_, _ = ai, ak
	p = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	c = l0
	r = p
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	d = p
f:
	N = m.G1
	if N != 0 {
		goto g
	}
	l = base.B2i32(c == 0)
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	g = l
j:
	Q = m.G1
	s = 0
	if base.B2i32(Q == s)|base.B2i32(d == s) != 0 {
		goto k
	}
l:
	S = m.G1
	if S == 0 {
		goto m
	}
	h = g
n:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
p:
	W = m.G1
	if W == 0 {
		goto q
	}
	i = h
r:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
t:
	aa = m.G1
	if aa == 0 {
		goto u
	}
	j = i
v:
	ac = m.G1
	if ac == 0 {
		goto w
	}
	k = j
x:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(d == 3) != 0 {
		goto y
	}
	n = k
z:
	ah = m.G1
	if ah == 0 {
		goto A
	}
	v = n
B:
	w = v
C:
	am = m.G1
	if am == 0 {
		goto D
	}
	o = w
E:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(d == 4) != 0 {
		goto F
	}
b:
	aq = m.G1
	if aq == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 8
	C = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = D
	r = E
	goto d
a:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = f
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 8
	m.StepsLeft = b
	return 0
e:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	d = L
	goto f
g:
	l = r
	goto h
i:
	if l != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = P
	goto j
k:
	m.StepsLeft = b - 1
	Fn2796(m, g)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		e = g
		f = 0
		goto a
	}
	goto l
m:
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = T
	goto n
o:
	m.StepsLeft = b - 1
	Fn2797(m, h)
	a = m.M
	b = m.StepsLeft
	t = 1
	V = m.G1
	if V == t {
		e = h
		f = t
		goto a
	}
	goto p
q:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = X
	goto r
s:
	m.StepsLeft = b - 1
	Fn2798(m, i)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		e = i
		f = 2
		goto a
	}
	goto t
u:
	ab = *(*int32)(unsafe.Add(a, _consts[20]))
	j = base.B2i32(ab == 0)
	goto v
w:
	if j != 0 {
		w = j
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, _consts[22]))
	k = ad
	goto x
y:
	m.StepsLeft = b - 1
	af = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		e = k
		f = 3
		goto a
	}
	n = af
	goto z
A:
	ai = 18699368
	aj = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = aj - n
	ak = 18699404
	al = *(*int32)(unsafe.Add(a, _consts[24]))
	u = al - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = u
	v = u
	goto B
D:
	an = *(*int32)(unsafe.Add(a, _consts[21]))
	o = an
	goto E
F:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		e = o
		f = 4
		goto a
	}
	goto b
G:
	m.StepsLeft = b
	return 0
}
func Fn3277(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, B, C, D, E, F, i, G, H, I, g, d, r, J, K, L int32
	var N, O, P, Q, s, R, S, t, e, T, u, U, V, c, W, v int32
	var w, X, Y, j, x, h, k, f, l, y, z, Z, n, aa, A, o int32
	var ab, ac, ad, ae, af, ag, p, ah, ai, aj int32
	q = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	g = l0
	d = l1
	r = q
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	s = q
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	e = r
g:
	T = m.G1
	u = 0
	if base.B2i32(T == u)|base.B2i32(s == u) != 0 {
		goto h
	}
	c = g
i:
	W = m.G1
	if W == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 12
	F = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = G
	d = I
	r = H
	goto c
k:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = e
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 12
	m.StepsLeft = b
	return 0
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	s = Q
	goto e
f:
	S = m.G0
	t = S - 16
	m.G0 = t
	e = t
	goto g
h:
	m.StepsLeft = b - 1
	U = Fn6098(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto k
	}
	c = U
	goto i
j:
	if c&1 != 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w&16384 == 0 {
		goto m
	}
	j = c + 12
	x = int32(uint32(w)>>15) & 511
n:
	h = j
	k = x<<2 + j
o:
	f = k
	l = h - k
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(h) {
		goto q
	}
	y = 4
	z = f - y
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if Z == 0 {
		f = z
		l = l + y
		goto p
	}
q:
	if f == h {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f-4)))
	A = base.I32_clz(aa)
	if d != 0 {
		goto s
	}
t:
	o = 0 - (l + int32(uint32(A)>>3))
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return o
l:
	v = c >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c>>1 ^ v - v
	h = e + 12
	k = e + 16
	goto o
m:
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+12)))
	j = X
	x = Y
	goto n
r:
	n = 0
	if d == n {
		o = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	o = n
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = A & 7
	goto t
}
func Fn3409(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ai, aj, ak, al, am, k, an, ao, ap, aq, d, H, I, J, ar int32
	var as, at, au, av, aw, ax, h, ay, K, az, aA, l, g, i, aB, L int32
	var N, aC, aD, c, aE, n, aF, aG, aH, aI, aJ, x, aK, aL, aM, e int32
	var y, z, aN, aO, aP, aQ, aR, aS, aT, A, aU, O, aV, aW, f, aX int32
	var B, aY, C, P, Q, R, S, T, U, V, W, o, X, aZ, D, a0 int32
	var a1, Y, a2, a3, Z, aa, ab, ac, a4, a5, a6, a7, a8, a9, E, ba int32
	var bb, bc, ad, ae, bd, p, be, bf, bg, bh, bi, F, bj, bk, af, bl int32
	var ag, q, G, bm, bn, bo, r, s, t, u, v, bp, bq, br, bs, bt int32
	var bu, w, bv, bw, bx int32
	var ah int64
	j = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	d = l0
	H = j
	I = j
	J = j
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	h = j
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	l = H
	g = I
	i = J
k:
	aB = m.G1
	L = 0
	if base.B2i32(aB == L)|base.B2i32(h == L) != 0 {
		goto l
	}
	c = l
m:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	p = i
o:
	be = m.G1
	if be == 0 {
		goto p
	}
q:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
s:
	bh = m.G1
	if bh == 0 {
		goto t
	}
	F = g
u:
	bj = m.G1
	if bj == 0 {
		goto v
	}
	G = d
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
a:
	bo = m.G1
	if bo == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = an
	H = aq
	I = ao
	J = ap
	goto g
b:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = v
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 16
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
	h = ax
	goto i
j:
	K = d + 94
	az = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aA = *(*int32)(unsafe.Add(a, _consts[25]))
	l = aA
	g = K
	i = int32(uint32(az&32) >> 5)
	goto k
l:
	N = 0
	m.StepsLeft = b - 1
	aC = Fn3405(m, 2, l, N, i)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		r = d
		s = l
		t = g
		u = i
		v = N
		goto b
	}
	c = aC
	goto m
n:
	n = 0
	aF = m.G1
	if aF == 2 {
		goto z
	}
	e = n
	y = n
	z = n
A:
	aN = m.G1
	if aN == 2 {
		goto B
	}
	A = n
C:
	aU = m.G1
	O = 0
	if base.B2i32(aU == O)|base.B2i32(A == O) != 0 {
		goto D
	}
	f = z
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	B = y
G:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	o = e
	X = B
I:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(A == 1) != 0 {
		goto J
	}
	Y = o
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
c:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = 1
	bd = m.G1
	if bd == ae {
		r = d
		s = c
		t = g
		u = i
		v = ae
		goto b
	}
	p = ad
	goto o
z:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e = aK
	y = aL
	z = aM
	goto A
e:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ac
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(E))) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ab
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	ad = 0
	goto d
B:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	A = aT
	goto C
D:
	m.StepsLeft = b - 1
	aV = Fn4592(m, 16)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		Z = e
		aa = y
		ab = z
		ac = 0
		goto e
	}
	f = aV
	goto E
F:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	B = base.B2i32(e <= 0)
	goto G
H:
	if B != 0 {
		goto c
	}
	C = 2
	P = 3
	Q = int32(uint32(e) >> (uint(P) % 32))
	R = Q | int32(uint32(int32(uint32(e)>>(uint(C)%32))|e|Q)>>(uint(C)%32))
	S = 4
	T = R | int32(uint32(R)>>(uint(S)%32))
	U = T | int32(uint32(T)>>8)
	V = int32(uint32(U) >> 16)
	W = (U|V)<<(uint(C)%32) + S
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	o = W << (uint(P) % 32)
	X = V
	goto I
J:
	D = 1
	m.StepsLeft = b - 1
	a0 = Fn4475(m, D, o)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == D {
		Z = o
		aa = X
		ab = f
		ac = D
		goto e
	}
	Y = a0
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	goto c
M:
	ad = f
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = p
	goto q
r:
	m.StepsLeft = b - 1
	Fn3404(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		r = d
		s = c
		t = g
		u = p
		v = 2
		goto b
	}
	goto s
t:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	F = base.B2i32(bi&32 == 0)
	goto u
v:
	if F != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk&65536 != 0 {
		goto N
	}
	af = 96
O:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl&65536 != 0 {
		goto P
	}
	ag = 96
Q:
	q = *(*int32)(unsafe.Add(a, uint32(ag+d)))
	*(*int32)(unsafe.Add(a, uint32(c+af))) = q
	if q == 0 {
		goto a
	}
	if q&3 != 0 {
		goto a
	}
	G = q
	goto w
N:
	af = 104
	goto O
P:
	ag = 104
	goto Q
x:
	m.StepsLeft = b - 1
	Fn4467(m, c, G)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		r = G
		s = c
		t = F
		u = p
		v = 3
		goto b
	}
	goto a
y:
	m.StepsLeft = b
	return c
}
func Fn3425(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, a6, a7, a8, a9, ba, F, bb, bc, bd, c, ad, ae, be, bf, bg int32
	var bh, bi, bj, bk, f, bl, bm, G, h, bn, p, bo, af, H, bp, bq int32
	var br, bs, bt, ag, bu, bv, ah, ai, bw, bx, by, bz, bA, bB, bC, aj int32
	var bD, bE, ak, bF, q, r, bG, bH, al, s, bI, am, bJ, bK, an, I int32
	var bL, bM, bN, bO, bP, bQ, bR, ao, bS, bT, bU, ap, bV, t, bW, aq int32
	var i, J, bX, K, bY, bZ, b0, b1, b2, ar, b3, b4, as, at, b5, b6 int32
	var b7, b8, b9, ca, cb, au, cc, cd, av, ce, u, v, cf, cg, aw, w int32
	var ch, ax, ci, cj, ay, L, ck, cl, cm, cn, co, cp, cq, az, cr, cs int32
	var ct, aA, aB, cu, N, cv, O, P, cw, Q, cx, cy, cz, cA, cB, aC int32
	var cC, cD, aD, aE, cE, cF, cG, cH, cI, cJ, cK, aF, cL, cM, aG, cN int32
	var x, y, cO, cP, aH, z, cQ, aI, cR, cS, aJ, R, cT, cU, cV, cW int32
	var cX, cY, cZ, aK, c0, c1, c2, aL, c3, S, c4, c5, aM, j, g, c6 int32
	var A, c7, aN, c8, c9, B, da, T, db, C, dc, dd, de, df, dg, U int32
	var dh, di, dj, d, V, W, dk, dl, dm, dn, do, dp, dq, X, dr, aO int32
	var ds, dt, e, du, Y, dv, Z, aP, aQ, aR, aS, aT, aU, aV, aW, D int32
	var aX, dw, aa, dx, dy, aY, dz, dA, aZ, a0, a1, a2, dB, dC, dD, dE int32
	var dF, dG, ab, dH, dI, dJ, a3, dK, a4, dL, k, l, n, o, dM, dN int32
	var dO, dP, dQ, dR, ac, dS, dT, dU int32
	var a5 int64
	E = 0
	a6 = m.G1
	if a6 == 2 {
		goto l
	}
	c = l0
	ad = E
	ae = E
m:
	be = m.G1
	if be == 2 {
		goto n
	}
	f = E
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	G = ad
	h = ae
q:
	bn = m.G1
	if bn == 0 {
		goto r
	}
	p = G
s:
	bo = m.G1
	af = 0
	if base.B2i32(bo == af)|base.B2i32(f == af) != 0 {
		goto t
	}
	t = h
u:
	bW = m.G1
	if bW == 0 {
		goto v
	}
	i = p
	J = t
w:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	N = J
y:
	cv = m.G1
	if cv == 0 {
		goto z
	}
	P = N
A:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	S = i
C:
	c4 = m.G1
	if c4 == 0 {
		goto D
	}
	aM = S
E:
	j = aM
	g = P
b:
	c6 = m.G1
	if c6 != 0 {
		goto F
	}
	A = j & 1
G:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	B = A
I:
	da = m.G1
	if da != 0 {
		goto J
	}
	T = B + 32
K:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	a4 = g
M:
	dL = m.G1
	if dL == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	bc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c = bb
	ad = bc
	ae = bd
	goto m
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = o
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = k
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = n
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	m.StepsLeft = b
	return 0
n:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	f = bk
	goto o
p:
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	G = 0
	h = base.B2i32(bm != 1)
	goto q
r:
	if h != 0 {
		j = G
		g = h
		goto b
	}
	p = 0
	goto s
t:
	H = 0
	bp = m.G1
	if bp == 2 {
		goto O
	}
	ah = H
	ai = H
P:
	bw = m.G1
	if bw == 2 {
		goto Q
	}
	aj = H
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	q = ah
	r = ai
T:
	bG = m.G1
	if bG == 0 {
		goto U
	}
	s = q
V:
	bI = m.G1
	am = 0
	if base.B2i32(bI == am)|base.B2i32(aj == am) != 0 {
		goto W
	}
	an = s
X:
	I = an
c:
	bL = m.G1
	if bL == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G1
	if bV == 1 {
		k = c
		l = p
		n = h
		o = 0
		goto a
	}
	t = ap
	goto u
O:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(ag)))
	bv = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = bu
	ai = bv
	goto P
Z:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = s
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = r
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 8
	ap = 0
	goto d
Q:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	aj = bC
	goto R
S:
	bE = m.G0
	ak = bE - 16
	m.G0 = ak
	bF = *(*int32)(unsafe.Add(a, _consts[27]))
	q = bF
	r = ak
	goto T
U:
	if q == 0 {
		goto aa
	}
	bH = *(*int32)(unsafe.Add(a, _consts[28]))
	if bH == 0 {
		I = q
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = al
	s = al
	goto V
aa:
	I = 18709248
	goto c
W:
	m.StepsLeft = b - 1
	bJ = Fn8865(m, s)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto Z
	}
	an = bJ
	goto X
Y:
	m.G0 = r + 16
	ap = I
	goto d
v:
	aq = base.B2i32(t == 0)
	if t == 0 {
		j = p
		g = aq
		goto b
	}
	i = 0
	J = aq
	goto w
x:
	K = 0
	bY = m.G1
	if bY == 2 {
		goto ab
	}
	as = K
	at = K
ac:
	b5 = m.G1
	if b5 == 2 {
		goto ad
	}
	au = K
ae:
	cc = m.G1
	if cc == 0 {
		goto af
	}
	u = as
	v = at
ag:
	cf = m.G1
	if cf == 0 {
		goto ah
	}
	w = u
ai:
	ch = m.G1
	ax = 0
	if base.B2i32(ch == ax)|base.B2i32(au == ax) != 0 {
		goto aj
	}
	ay = w
ak:
	L = ay
e:
	ck = m.G1
	if ck == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = 1
	cu = m.G1
	if cu == aB {
		k = c
		l = i
		n = J
		o = aB
		goto a
	}
	N = aA
	goto y
ab:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 8
	b2 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = b3
	at = b4
	goto ac
am:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(az))) = w
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = v
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	aA = 0
	goto f
ad:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	au = cb
	goto ae
af:
	cd = m.G0
	av = cd - 16
	m.G0 = av
	ce = *(*int32)(unsafe.Add(a, _consts[27]))
	u = ce
	v = av
	goto ag
ah:
	if u == 0 {
		goto an
	}
	cg = *(*int32)(unsafe.Add(a, _consts[28]))
	if cg == 0 {
		L = u
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aw
	w = aw
	goto ai
an:
	L = 18709248
	goto e
aj:
	m.StepsLeft = b - 1
	ci = Fn8865(m, w)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto am
	}
	ay = ci
	goto ak
al:
	m.G0 = v + 16
	aA = L
	goto f
z:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+72))))
	if O != 0 {
		j = i
		g = O
		goto b
	}
	P = O
	goto A
B:
	Q = 0
	cx = m.G1
	if cx == 2 {
		goto ao
	}
	aD = Q
	aE = Q
ap:
	cE = m.G1
	if cE == 2 {
		goto aq
	}
	aF = Q
ar:
	cL = m.G1
	if cL == 0 {
		goto as
	}
	x = aD
	y = aE
at:
	cO = m.G1
	if cO == 0 {
		goto au
	}
	z = x
av:
	cQ = m.G1
	aI = 0
	if base.B2i32(cQ == aI)|base.B2i32(aF == aI) != 0 {
		goto aw
	}
	aJ = z
ax:
	R = aJ
g:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c3 = m.G1
	if c3 == 1 {
		k = c
		l = i
		n = P
		o = 2
		goto a
	}
	S = aL
	goto C
ao:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 8
	cB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = cC
	aE = cD
	goto ap
az:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = z
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = y
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	aL = 0
	goto h
aq:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aF = cK
	goto ar
as:
	cM = m.G0
	aG = cM - 16
	m.G0 = aG
	cN = *(*int32)(unsafe.Add(a, _consts[27]))
	x = cN
	y = aG
	goto at
au:
	if x == 0 {
		goto aA
	}
	cP = *(*int32)(unsafe.Add(a, _consts[28]))
	if cP == 0 {
		R = x
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aH
	z = aH
	goto av
aA:
	R = 18709248
	goto g
aw:
	m.StepsLeft = b - 1
	cR = Fn8865(m, z)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto az
	}
	aJ = cR
	goto ax
ay:
	m.G0 = y + 16
	aL = R
	goto h
D:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(S+73))))
	aM = c5 ^ 1
	goto E
F:
	A = j
	goto G
H:
	aN = 3
	m.StepsLeft = b - 1
	c8 = Fn3405(m, aN, c, A, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		k = c
		l = A
		n = g
		o = aN
		goto a
	}
	B = c8
	goto I
J:
	T = c
	goto K
L:
	C = 0
	dc = m.G1
	if dc == 2 {
		goto aB
	}
	d = C
	V = C
	W = C
aC:
	dk = m.G1
	if dk == 2 {
		goto aD
	}
	X = C
aE:
	dr = m.G1
	aO = 0
	if base.B2i32(dr == aO)|base.B2i32(X == aO) != 0 {
		goto aF
	}
	e = W
aG:
	du = m.G1
	if du == 0 {
		goto aH
	}
	Y = V
aI:
	dv = m.G1
	if dv == 0 {
		goto aJ
	}
	D = d
	aX = Y
aK:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(X == 1) != 0 {
		goto aL
	}
	aY = D
aM:
	dz = m.G1
	if dz == 0 {
		goto aN
	}
i:
	dA = m.G1
	if dA == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dK = m.G1
	if dK == 1 {
		k = T
		l = B
		n = g
		o = 4
		goto a
	}
	a4 = a3
	goto M
aB:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(U)))
	di = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(U)+8))
	d = dh
	V = di
	W = dj
	goto aC
k:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = a2
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = a1
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	a3 = 0
	goto j
aD:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	X = dq
	goto aE
aF:
	m.StepsLeft = b - 1
	ds = Fn4592(m, 16)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aZ = d
		a0 = V
		a1 = W
		a2 = 0
		goto k
	}
	e = ds
	goto aG
aH:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(e))) = a5
	Y = base.B2i32(d <= 0)
	goto aI
aJ:
	if Y != 0 {
		goto i
	}
	Z = 2
	aP = 3
	aQ = int32(uint32(d) >> (uint(aP) % 32))
	aR = aQ | int32(uint32(int32(uint32(d)>>(uint(Z)%32))|d|aQ)>>(uint(Z)%32))
	aS = 4
	aT = aR | int32(uint32(aR)>>(uint(aS)%32))
	aU = aT | int32(uint32(aT)>>8)
	aV = int32(uint32(aU) >> 16)
	aW = (aU|aV)<<(uint(Z)%32) + aS
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	D = aW << (uint(aP) % 32)
	aX = aV
	goto aK
aL:
	aa = 1
	m.StepsLeft = b - 1
	dx = Fn4475(m, aa, D)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == aa {
		aZ = D
		a0 = aX
		a1 = e
		a2 = aa
		goto k
	}
	aY = dx
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	goto i
aO:
	a3 = e
	goto j
N:
	*(*int32)(unsafe.Add(a, uint32(T))) = a4
	m.StepsLeft = b
	return B
}
func Fn3461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, B, C, D, E, F, j, G, H, I, d, e, c, J, K, L int32
	var N, O, P, Q, h, R, k, S, v, T, U, V, w, x, W, X int32
	var l, Y, f, Z, y, g, aa, i, ab, n, ac, ad, o, ae, p, z int32
	var af, A, ag, ah, q, r, s, ai, aj, ak, al, am, an, t, ao, ap int32
	var aq int32
	u = 0
	B = m.G1
	if B == 2 {
		goto e
	}
	d = l0
	e = l1
	c = l2
f:
	J = m.G1
	if J == 2 {
		goto g
	}
	h = u
h:
	R = m.G1
	if R != 0 {
		goto i
	}
	k = base.B2i32(2 <= uint32(d))
j:
	S = m.G1
	if S == 0 {
		goto k
	}
	v = k
l:
	T = m.G1
	if T == 0 {
		goto m
	}
n:
	V = m.G1
	w = 0
	if base.B2i32(V == w)|base.B2i32(h == w) != 0 {
		goto o
	}
	l = d
p:
	Y = m.G1
	if Y == 0 {
		goto q
	}
	f = l
c:
	Z = m.G1
	if Z == 0 {
		goto r
	}
	i = c
s:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	o = f
u:
	ae = m.G1
	if ae == 0 {
		goto v
	}
	p = o
	z = i
w:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
y:
	ah = m.G1
	if ah == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 12
	F = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = G
	e = H
	c = I
	goto f
b:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = s
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(t))) = q
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = r
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 12
	m.StepsLeft = b
	return 0
g:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	h = Q
	goto h
i:
	k = u
	goto j
k:
	if k != 0 {
		p = d
		z = c
		goto w
	}
	v = base.B2i32(d != 1)
	goto l
m:
	if v != 0 {
		f = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if U&-3 != 0 {
		f = d
		goto c
	}
	goto n
o:
	x = 1
	m.StepsLeft = b - 1
	W = Fn3462(m, x, e, c)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == x {
		q = d
		r = c
		s = 0
		goto b
	}
	l = W
	goto p
q:
	m.StepsLeft = b
	return l
r:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	g = c + 4
a:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	i = aa
	goto s
d:
	switch c {
	case 0:
		g = 18725124
		goto a
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	if c&1 != 0 {
		goto C
	}
	y = 18726620
D:
	g = y
	goto a
B:
	g = 18725120
	goto a
A:
	g = 18725116
	goto a
C:
	y = 18725052
	goto D
t:
	n = 1
	m.StepsLeft = b - 1
	ac = Fn3451(m, f, e, i, n, 1828)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == n {
		q = f
		r = i
		s = n
		goto b
	}
	o = ac
	goto u
v:
	m.StepsLeft = b
	return o
x:
	A = 1
	m.StepsLeft = b - 1
	Fn8601(m, p, 0, A)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == A {
		q = p
		r = z
		s = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ab, ac, ad, ae, af, d, ag, ah, ai, aj, ak, al, c, e, k int32
	var I, J, K, am, an, ao, ap, aq, ar, as, g, at, au, l, h, n int32
	var o, av, L, aw, ax, ay, az, aA, p, aB, aC, aD, aE, q, z, A int32
	var B, aF, aG, aH, aI, aJ, aK, aL, aM, N, O, aN, aO, P, aP, aQ int32
	var aR, aS, aT, aU, aV, r, aW, aX, aY, Q, aZ, i, a0, a1, R, a2 int32
	var C, a3, D, a4, s, a5, a6, a7, a8, a9, ba, t, bb, bc, bd, be int32
	var u, E, F, G, bf, bg, bh, bi, bj, bk, bl, bm, S, T, bn, bo int32
	var U, bp, bq, br, bs, bt, bu, bv, v, bw, bx, by, V, bz, H, bA int32
	var bB, bC, W, bD, X, Y, Z, aa, bE, w, x, y, bF, bG, bH, bI int32
	var bJ, bK, f, bL, bM, bN int32
	j = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	c = l0
	e = l1
	k = l2
	I = j
	J = j
	K = j
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	g = j
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	h = I
	n = J
	o = K
i:
	av = m.G1
	L = 0
	if base.B2i32(av == L)|base.B2i32(g == L) != 0 {
		goto j
	}
	i = n
k:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
	C = e
m:
	a3 = m.G1
	if a3 != 0 {
		goto n
	}
	D = base.B2i32(C < 0)
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	s = D
q:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	H = s
s:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto t
	}
	W = c
u:
	bD = m.G1
	if bD == 0 {
		goto v
	}
	Z = o
w:
	aa = Z
x:
	bE = m.G1
	if bE == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 24
	af = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ag
	e = al
	k = ah
	I = ai
	J = aj
	K = ak
	goto e
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = y
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 24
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
	g = as
	goto g
h:
	au = m.G0
	l = au - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e
	h = l
	n = l + 8
	o = 0
	goto i
j:
	aw = m.G1
	if aw == 2 {
		goto z
	}
	q = c
	z = 135
	A = 1
	B = n
A:
	aF = m.G1
	aG = m.G1
	if aG == 2 {
		goto B
	}
	N = 0
C:
	if base.B2i32(aF == 0)|base.B2i32(N == 0) != 0 {
		goto D
	}
	P = q
E:
	aP = m.G1
	if aP == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aZ = m.G1
	if aZ == 1 {
		w = e
		x = n
		y = 0
		goto a
	}
	i = Q
	goto k
z:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aB
	z = aC
	A = aD
	B = aE
	goto A
G:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = B
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	Q = 0
	goto b
B:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	N = aM
	goto C
D:
	O = 1
	m.StepsLeft = b - 1
	aN = Fn8649(m, q, z, A, B, O)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == O {
		goto G
	}
	P = aN
	goto E
F:
	Q = P
	goto b
l:
	m.StepsLeft = b - 1
	a1 = Fn3263(m, i, c, e)
	a = m.M
	b = m.StepsLeft
	R = 1
	a2 = m.G1
	if a2 == R {
		w = e
		x = i
		y = R
		goto a
	}
	C = a1
	goto m
n:
	D = C
	goto o
p:
	if D != 0 {
		aa = o
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	s = h + 12
	goto q
r:
	a6 = m.G1
	if a6 == 2 {
		goto H
	}
	u = c
	E = 135
	F = 1
	G = s
I:
	bf = m.G1
	bg = m.G1
	if bg == 2 {
		goto J
	}
	S = 0
K:
	if base.B2i32(bf == 0)|base.B2i32(S == 0) != 0 {
		goto L
	}
	U = u
M:
	bp = m.G1
	if bp == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bz = m.G1
	if bz == 1 {
		w = s
		x = i
		y = 2
		goto a
	}
	H = V
	goto s
H:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	be = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bb
	E = bc
	F = bd
	G = be
	goto I
O:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = G
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 16
	V = 0
	goto c
J:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	S = bm
	goto K
L:
	T = 1
	m.StepsLeft = b - 1
	bn = Fn8649(m, u, E, F, G, T)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == T {
		goto O
	}
	U = bn
	goto M
N:
	V = U
	goto c
t:
	m.StepsLeft = b - 1
	bB = Fn3263(m, H, c, k)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		w = H
		x = i
		y = 3
		goto a
	}
	W = bB
	goto u
v:
	X = 0
	if W <= X {
		goto P
	}
	Y = X
Q:
	Z = Y
	goto w
P:
	Y = 6
	goto Q
y:
	m.G0 = h + 16
	m.StepsLeft = b
	return aa
}
func Fn3642(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, R, S, T, U, V, o, W, X, Y, c, h, w, Z, aa, ab int32
	var ac, ad, ae, af, p, ag, d, ah, ai, aj, x, l, ak, e, y, al int32
	var q, am, an, z, ao, ap, j, i, A, B, aq, C, ar, as, n, at int32
	var D, E, au, av, aw, F, f, g, ax, r, ay, az, aA, aB, aC, G int32
	var aD, aE, H, I, aF, aG, aH, aI, aJ, aK, aL, J, aM, aN, s, aO int32
	var aP, t, u, aQ, K, aR, aS, aT, aU, aV, aW, aX, aY, L, aZ, a0 int32
	var a1, N, a2, a3, O, P, Q, a4, a5, a6, a7, a8, a9, v, ba, bb int32
	var bc int32
	k = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	h = k
	w = k
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	p = k
f:
	ag = m.G1
	if ag != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ah = m.G1
	ai = m.G1
	if ai != 0 {
		goto i
	}
	if d != 0 {
		f = h
		g = d
		goto a
	}
	if c&3 != 0 {
		f = h
		g = d
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&31 != 12 {
		f = h
		g = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if x&-2 != 17965872 {
		f = h
		g = d
		goto a
	}
	l = c + 20
	if x&1 == 0 {
		goto j
	}
	e = l
k:
	y = 0
	if e != 0 {
		goto l
	}
	q = y
m:
	am = *(*int32)(unsafe.Add(a, _consts[29]))
	if q < am {
		goto n
	}
	z = y
o:
	if z != e {
		f = e
		g = l
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+68)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao&16777215<<4)+uint32(_consts[30])))
	j = e
	i = l
	A = ap
p:
	if A != 0 {
		goto q
	}
	B = 1
r:
	if B != 0 {
		goto s
	}
	E = j
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	f = E
	g = i
a:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
w:
	a3 = m.G1
	if a3 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 12
	V = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	X = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = W
	h = Y
	w = X
	goto d
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Q
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = P
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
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
	p = af
	goto f
g:
	d = w
	goto h
i:
	j = h
	i = d
	A = k
	goto p
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	e = ak
	goto k
l:
	al = *(*int32)(unsafe.Add(a, uint32(e+68)))
	q = al & 16777215
	goto m
n:
	an = *(*int32)(unsafe.Add(a, uint32(q<<4)+uint32(_consts[31])))
	z = an
	goto o
q:
	B = ah
	goto r
s:
	aq = m.G1
	C = 0
	if base.B2i32(aq == C)|base.B2i32(p == C) != 0 {
		goto y
	}
	n = j
z:
	at = m.G1
	D = 0
	if base.B2i32(at == D)&base.B2i32(n < D) != 0 {
		f = n
		g = i
		goto a
	}
	E = n
	goto t
y:
	m.StepsLeft = b - 1
	ar = Fn3567(m, j)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		O = j
		P = i
		Q = 0
		goto b
	}
	n = ar
	goto z
u:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if av&1 != 0 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	F = aw
B:
	m.StepsLeft = b
	return F
A:
	F = i
	goto B
v:
	r = 0
	ay = m.G1
	if ay == 2 {
		goto C
	}
	H = r
	I = r
D:
	aF = m.G1
	if aF == 2 {
		goto E
	}
	J = r
F:
	aM = m.G1
	if aM == 0 {
		goto G
	}
	t = H
	u = I
H:
	aQ = m.G1
	K = 0
	if base.B2i32(aQ == K)|base.B2i32(J == K) != 0 {
		goto I
	}
J:
	aS = m.G1
	if aS == 0 {
		goto K
	}
L:
	N = 1
	a2 = m.G1
	if a2 == N {
		O = f
		P = g
		Q = N
		goto b
	}
	goto w
C:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 8
	aC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	aE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = aE
	I = aD
	goto D
M:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(L))) = u
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = t
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 8
	goto L
E:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	J = aL
	goto F
G:
	aN = m.G0
	s = aN - 16
	m.G0 = s
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aP = Fn6057(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	t = aO
	u = s
	goto H
I:
	m.StepsLeft = b - 1
	Fn3993(m, t, 16966427, u)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto M
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3698(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aQ, aR, aS, aT, aU, s, aV, aW, aX, aY, g, I, t, J, aZ int32
	var a0, a1, a2, a3, a4, a5, d, a6, ai, aj, a7, a8, a9, ba, bb, bc int32
	var bd, ak, be, bf, bg, bh, bi, bj, bk, al, bl, bm, u, bn, am, an int32
	var bo, bp, ao, bq, br, bs, bt, bu, bv, ap, bw, bx, by, bz, bA, aq int32
	var bB, e, bC, bD, v, bE, bF, ar, bG, c, bH, bI, h, bJ, bK, bL int32
	var bM, bN, bO, K, bP, bQ, bR, w, L, x, bS, bT, bU, bV, bW, bX int32
	var bY, N, bZ, as, b0, b1, b2, at, b3, b4, au, b5, b6, b7, b8, b9 int32
	var ca, O, cb, cc, cd, av, ce, aw, cf, cg, y, ch, ci, cj, ck, cl int32
	var cm, P, cn, co, cp, z, Q, A, cq, cr, cs, ct, cu, cv, cw, R int32
	var cx, ax, cy, cz, cA, ay, cB, cC, az, cD, cE, cF, cG, cH, cI, S int32
	var cJ, cK, cL, aA, cM, aB, cN, cO, B, cP, aC, cQ, cR, cS, cT, cU int32
	var T, cV, cW, cX, C, U, V, cY, cZ, c0, c1, c2, c3, c4, W, c5 int32
	var aD, c6, c7, c8, aE, c9, da, aF, db, dc, dd, de, df, dg, X, dh int32
	var di, dj, dk, dl, D, dm, dn, do, dp, dq, i, dr, ds, dt, du, dv int32
	var dw, Y, E, Z, F, aa, aG, dx, dy, dz, dA, dB, dC, dD, ab, dE int32
	var dF, f, ac, G, ad, q, dG, aH, ae, dH, aI, aJ, dI, dJ, af, dK int32
	var aK, ag, ah, dL, dM, aL, dN, dO, aM, aN, aO, aP, dP, dQ, dR, dS int32
	var dT, dU, j, dV, dW, dX, dY, dZ, k, l, n, o, p, d0, d1, d2 int32
	var d3, d4, d5, H, d6, d7, d8 int32
	_, _, _, _ = b2, cA, c8, dM
	r = 0
	aQ = m.G1
	if aQ == 2 {
		goto k
	}
	g = l0
	I = r
	t = r
	J = r
l:
	aZ = m.G1
	if aZ == 2 {
		goto m
	}
	d = r
n:
	a6 = m.G1
	ai = 0
	if base.B2i32(a6 == ai)|base.B2i32(d == ai) != 0 {
		goto o
	}
	e = J
p:
	bC = m.G1
	if bC == 0 {
		goto q
	}
	v = I
r:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
	c = v
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	h = t
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
	aw = g
x:
	cf = m.G1
	if cf == 0 {
		goto y
	}
	y = aw
z:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	aB = y
B:
	cN = m.G1
	if cN == 0 {
		goto C
	}
	B = aB
D:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
F:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(d == 5) != 0 {
		goto G
	}
H:
	dZ = m.G1
	if dZ == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 16
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = aV
	I = aY
	t = aW
	J = aX
	goto l
a:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = p
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = o
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	m.StepsLeft = b
	return 0
m:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	d = a5
	goto n
o:
	aj = 0
	a7 = m.G1
	if a7 == 2 {
		goto J
	}
	ak = aj
K:
	be = m.G1
	if be == 2 {
		goto L
	}
	al = aj
M:
	bl = m.G1
	if bl == 0 {
		goto N
	}
	u = ak
O:
	bn = m.G1
	am = 0
	if base.B2i32(bn == am)|base.B2i32(al == am) != 0 {
		goto P
	}
	ao = u
Q:
	bq = m.G1
	if bq == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bB = m.G1
	if bB == 1 {
		k = g
		l = I
		n = t
		o = J
		p = 0
		goto a
	}
	e = aq
	goto p
J:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ak = bd
	goto K
S:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = an
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + ap
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = u
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + ap
	aq = 0
	goto b
L:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	al = bk
	goto M
N:
	bm = *(*int32)(unsafe.Add(a, _consts[32]))
	u = bm
	goto O
P:
	an = 0
	m.StepsLeft = b - 1
	bo = Fn6416(m, u, an)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto S
	}
	ao = bo
	goto Q
R:
	aq = ao
	goto b
q:
	bD = *(*int32)(unsafe.Add(a, _consts[33]))
	v = bD
	goto r
s:
	m.StepsLeft = b - 1
	bF = Fn6068(m, v)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bG = m.G1
	if bG == ar {
		k = g
		l = v
		n = t
		o = e
		p = ar
		goto a
	}
	c = bF
	goto t
u:
	bI = *(*int32)(unsafe.Add(a, _consts[34]))
	h = bI
	goto v
w:
	bK = m.G1
	if bK == 2 {
		goto T
	}
	w = c
	L = h
	x = g
U:
	bS = m.G1
	if bS == 2 {
		goto V
	}
	N = 0
W:
	bZ = m.G1
	as = 0
	if base.B2i32(bZ == as)|base.B2i32(N == as) != 0 {
		goto X
	}
Y:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(N == 1) != 0 {
		goto Z
	}
aa:
	b4 = m.G1
	if b4 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ce = m.G1
	if ce == 1 {
		k = g
		l = c
		n = h
		o = e
		p = 2
		goto a
	}
	aw = av
	goto x
T:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 12
	bO = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(K)+8))
	w = bP
	L = bQ
	x = bR
	goto U
d:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = au
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(O))) = w
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = x
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 12
	av = 0
	goto c
V:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	N = bY
	goto W
X:
	m.StepsLeft = b - 1
	Fn8498(m, w)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		au = 0
		goto d
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	b2 = Fn8501(m, w, L, x)
	a = m.M
	b = m.StepsLeft
	at = 1
	b3 = m.G1
	if b3 == at {
		au = at
		goto d
	}
	goto aa
ab:
	av = x
	goto c
y:
	cg = *(*int32)(unsafe.Add(a, _consts[35]))
	y = cg
	goto z
A:
	ci = m.G1
	if ci == 2 {
		goto ac
	}
	z = c
	Q = y
	A = e
ad:
	cq = m.G1
	if cq == 2 {
		goto ae
	}
	R = 0
af:
	cx = m.G1
	ax = 0
	if base.B2i32(cx == ax)|base.B2i32(R == ax) != 0 {
		goto ag
	}
ah:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(R == 1) != 0 {
		goto ai
	}
aj:
	cC = m.G1
	if cC == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cM = m.G1
	if cM == 1 {
		k = y
		l = c
		n = h
		o = e
		p = 3
		goto a
	}
	aB = aA
	goto B
ac:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 12
	cm = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	co = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(P)+8))
	z = cn
	Q = co
	A = cp
	goto ad
f:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = az
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(S))) = z
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = A
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 12
	aA = 0
	goto e
ae:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	R = cw
	goto af
ag:
	m.StepsLeft = b - 1
	Fn8498(m, z)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		az = 0
		goto f
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	cA = Fn8501(m, z, Q, A)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cB = m.G1
	if cB == ay {
		az = ay
		goto f
	}
	goto aj
ak:
	aA = A
	goto e
C:
	cO = *(*int32)(unsafe.Add(a, _consts[36]))
	B = cO
	goto D
E:
	aC = 0
	cQ = m.G1
	if cQ == 2 {
		goto al
	}
	C = c
	U = B
	V = aC
am:
	cY = m.G1
	if cY == 2 {
		goto an
	}
	W = aC
ao:
	c5 = m.G1
	aD = 0
	if base.B2i32(c5 == aD)|base.B2i32(W == aD) != 0 {
		goto ap
	}
aq:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(W == 1) != 0 {
		goto ar
	}
as:
	da = m.G1
	if da == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dk = m.G1
	if dk == 1 {
		k = B
		l = c
		n = h
		o = e
		p = 4
		goto a
	}
	goto F
al:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(T)))
	cW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(T)+8))
	C = cV
	U = cW
	V = cX
	goto am
h:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aF
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(X))) = C
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	goto g
an:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	W = c4
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn8498(m, C)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		aF = 0
		goto h
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	c8 = Fn8501(m, C, U, V)
	a = m.M
	b = m.StepsLeft
	aE = 1
	c9 = m.G1
	if c9 == aE {
		aF = aE
		goto h
	}
	goto as
G:
	D = 0
	dm = m.G1
	if dm == 2 {
		goto at
	}
	Y = c
	E = 3281
	Z = D
	F = 2038
	aa = c
	aG = D
au:
	dx = m.G1
	if dx == 2 {
		goto av
	}
	ab = D
aw:
	dE = m.G1
	if dE == 0 {
		goto ax
	}
	G = Y
	ad = Z
	q = aG
ay:
	dG = m.G1
	if G != 0 {
		goto az
	}
	aH = 1
aA:
	ae = 0
	dH = m.G1
	if base.B2i32(dH == ae)|base.B2i32(ab == ae) != 0 {
		goto aB
	}
	aI = ae
aC:
	if aI != 0 {
		goto aD
	}
	af = ad
aE:
	dK = m.G1
	if dK == 0 {
		goto aF
	}
	ag = G
	ah = E
aG:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(ab == 1) != 0 {
		goto aH
	}
aI:
	dO = m.G1
	if dO == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dY = m.G1
	if dY == 1 {
		k = B
		l = c
		n = h
		o = e
		p = 5
		goto a
	}
	goto H
at:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 24
	dq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	ds = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	du = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Y = dr
	E = ds
	Z = dt
	F = du
	aa = dv
	aG = dw
	goto au
j:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aP
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 24
	goto i
av:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	ab = dD
	goto aw
ax:
	dF = m.G0
	f = dF - 32
	m.G0 = f
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	G = base.B2i32(F == ac)
	ad = ac
	q = f
	goto ay
az:
	aH = dG
	goto aA
aB:
	aI = aH
	goto aC
aD:
	aJ = 0
	m.StepsLeft = b - 1
	dI = Fn6413(m, F, aa, aJ, -1)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		aM = G
		aN = E
		aO = ad
		aP = aJ
		goto j
	}
	af = dI
	goto aE
aF:
	aK = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = aK
	ag = q + 8
	ah = aK
	goto aG
aH:
	m.StepsLeft = b - 1
	dM = Fn8784(m, 4743, ag, af, ah)
	a = m.M
	b = m.StepsLeft
	aL = 1
	dN = m.G1
	if dN == aL {
		aM = ag
		aN = ah
		aO = af
		aP = aL
		goto j
	}
	goto aI
aJ:
	m.G0 = q + 32
	goto i
I:
	m.StepsLeft = b
	return c
}
func Fn3699(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aP, aQ, aR, aS, aT, s, aU, aV, aW, aX, g, I, t, J, aY int32
	var aZ, a0, a1, a2, a3, a4, d, a5, ai, aj, a6, a7, a8, a9, ba, bb int32
	var bc, ak, bd, be, bf, bg, bh, bi, bj, al, bk, bl, u, bm, am, an int32
	var bn, bo, ao, bp, bq, br, bs, bt, bu, ap, bv, bw, bx, by, bz, aq int32
	var bA, e, bB, bC, v, bD, bE, ar, bF, c, bG, bH, h, bI, bJ, bK int32
	var bL, bM, bN, K, bO, bP, bQ, w, L, x, bR, bS, bT, bU, bV, bW int32
	var bX, N, bY, as, bZ, b0, b1, at, b2, b3, au, b4, b5, b6, b7, b8 int32
	var b9, O, ca, cb, cc, av, cd, aw, ce, cf, y, cg, ch, ci, cj, ck int32
	var cl, P, cm, cn, co, z, Q, A, cp, cq, cr, cs, ct, cu, cv, R int32
	var cw, ax, cx, cy, cz, ay, cA, cB, az, cC, cD, cE, cF, cG, cH, S int32
	var cI, cJ, cK, aA, cL, aB, cM, cN, B, cO, cP, cQ, cR, cS, cT, T int32
	var cU, cV, cW, C, U, V, cX, cY, cZ, c0, c1, c2, c3, W, c4, aC int32
	var c5, c6, c7, aD, c8, c9, aE, da, db, dc, dd, de, df, X, dg, dh int32
	var di, dj, dk, D, dl, dm, dn, do, dp, i, dq, dr, ds, dt, du, dv int32
	var Y, E, Z, F, aa, aF, dw, dx, dy, dz, dA, dB, dC, ab, dD, dE int32
	var f, ac, G, ad, q, dF, aG, ae, dG, aH, aI, dH, dI, af, dJ, aJ int32
	var ag, ah, dK, dL, aK, dM, dN, aL, aM, aN, aO, dO, dP, dQ, dR, dS int32
	var dT, j, dU, dV, dW, dX, dY, k, l, n, o, p, dZ, d0, d1, d2 int32
	var d3, d4, H, d5, d6, d7 int32
	_, _, _, _ = b1, cz, c7, dL
	r = 0
	aP = m.G1
	if aP == 2 {
		goto k
	}
	g = l0
	I = r
	t = r
	J = r
l:
	aY = m.G1
	if aY == 2 {
		goto m
	}
	d = r
n:
	a5 = m.G1
	ai = 0
	if base.B2i32(a5 == ai)|base.B2i32(d == ai) != 0 {
		goto o
	}
	e = J
p:
	bB = m.G1
	if bB == 0 {
		goto q
	}
	v = I
r:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
	c = v
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	h = t
v:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
	aw = g
x:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	y = aw
z:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	aB = y
B:
	cM = m.G1
	if cM == 0 {
		goto C
	}
	B = aB
D:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
F:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 5) != 0 {
		goto G
	}
H:
	dY = m.G1
	if dY == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = aU
	I = aX
	t = aV
	J = aW
	goto l
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = p
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = o
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	m.StepsLeft = b
	return 0
m:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	d = a4
	goto n
o:
	aj = 0
	a6 = m.G1
	if a6 == 2 {
		goto J
	}
	ak = aj
K:
	bd = m.G1
	if bd == 2 {
		goto L
	}
	al = aj
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
	u = ak
O:
	bm = m.G1
	am = 0
	if base.B2i32(bm == am)|base.B2i32(al == am) != 0 {
		goto P
	}
	ao = u
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bA = m.G1
	if bA == 1 {
		k = g
		l = I
		n = t
		o = J
		p = 0
		goto a
	}
	e = aq
	goto p
J:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ak = bc
	goto K
S:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = an
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + ap
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = u
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + ap
	aq = 0
	goto b
L:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	al = bj
	goto M
N:
	bl = *(*int32)(unsafe.Add(a, _consts[32]))
	u = bl
	goto O
P:
	an = 0
	m.StepsLeft = b - 1
	bn = Fn6416(m, u, an)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto S
	}
	ao = bn
	goto Q
R:
	aq = ao
	goto b
q:
	bC = *(*int32)(unsafe.Add(a, _consts[33]))
	v = bC
	goto r
s:
	m.StepsLeft = b - 1
	bE = Fn6068(m, v)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bF = m.G1
	if bF == ar {
		k = g
		l = v
		n = t
		o = e
		p = ar
		goto a
	}
	c = bE
	goto t
u:
	bH = *(*int32)(unsafe.Add(a, _consts[34]))
	h = bH
	goto v
w:
	bJ = m.G1
	if bJ == 2 {
		goto T
	}
	w = c
	L = h
	x = g
U:
	bR = m.G1
	if bR == 2 {
		goto V
	}
	N = 0
W:
	bY = m.G1
	as = 0
	if base.B2i32(bY == as)|base.B2i32(N == as) != 0 {
		goto X
	}
Y:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(N == 1) != 0 {
		goto Z
	}
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cd = m.G1
	if cd == 1 {
		k = g
		l = c
		n = h
		o = e
		p = 2
		goto a
	}
	aw = av
	goto x
T:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	bP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	w = bO
	L = bP
	x = bQ
	goto U
d:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = au
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(O))) = w
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = x
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	av = 0
	goto c
V:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	N = bX
	goto W
X:
	m.StepsLeft = b - 1
	Fn8498(m, w)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		au = 0
		goto d
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	b1 = Fn8501(m, w, L, x)
	a = m.M
	b = m.StepsLeft
	at = 1
	b2 = m.G1
	if b2 == at {
		au = at
		goto d
	}
	goto aa
ab:
	av = x
	goto c
y:
	cf = *(*int32)(unsafe.Add(a, _consts[35]))
	y = cf
	goto z
A:
	ch = m.G1
	if ch == 2 {
		goto ac
	}
	z = c
	Q = y
	A = e
ad:
	cp = m.G1
	if cp == 2 {
		goto ae
	}
	R = 0
af:
	cw = m.G1
	ax = 0
	if base.B2i32(cw == ax)|base.B2i32(R == ax) != 0 {
		goto ag
	}
ah:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(R == 1) != 0 {
		goto ai
	}
aj:
	cB = m.G1
	if cB == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cL = m.G1
	if cL == 1 {
		k = y
		l = c
		n = h
		o = e
		p = 3
		goto a
	}
	aB = aA
	goto B
ac:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 12
	cl = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(P)))
	cn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	co = *(*int32)(unsafe.Add(a, uint32(P)+8))
	z = cm
	Q = cn
	A = co
	goto ad
f:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = az
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(S))) = z
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = A
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 12
	aA = 0
	goto e
ae:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	R = cv
	goto af
ag:
	m.StepsLeft = b - 1
	Fn8498(m, z)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		az = 0
		goto f
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	cz = Fn8501(m, z, Q, A)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cA = m.G1
	if cA == ay {
		az = ay
		goto f
	}
	goto aj
ak:
	aA = A
	goto e
C:
	cN = *(*int32)(unsafe.Add(a, _consts[36]))
	B = cN
	goto D
E:
	cP = m.G1
	if cP == 2 {
		goto al
	}
	C = c
	U = B
	V = 6
am:
	cX = m.G1
	if cX == 2 {
		goto an
	}
	W = 0
ao:
	c4 = m.G1
	aC = 0
	if base.B2i32(c4 == aC)|base.B2i32(W == aC) != 0 {
		goto ap
	}
aq:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(W == 1) != 0 {
		goto ar
	}
as:
	c9 = m.G1
	if c9 == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dj = m.G1
	if dj == 1 {
		k = B
		l = c
		n = h
		o = e
		p = 4
		goto a
	}
	goto F
al:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 12
	cT = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(T)))
	cV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(T)+8))
	C = cU
	U = cV
	V = cW
	goto am
h:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aE
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(X))) = C
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	goto g
an:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	W = c3
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn8498(m, C)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		aE = 0
		goto h
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	c7 = Fn8501(m, C, U, V)
	a = m.M
	b = m.StepsLeft
	aD = 1
	c8 = m.G1
	if c8 == aD {
		aE = aD
		goto h
	}
	goto as
G:
	D = 0
	dl = m.G1
	if dl == 2 {
		goto at
	}
	Y = c
	E = 3281
	Z = D
	F = 2038
	aa = c
	aF = D
au:
	dw = m.G1
	if dw == 2 {
		goto av
	}
	ab = D
aw:
	dD = m.G1
	if dD == 0 {
		goto ax
	}
	G = Y
	ad = Z
	q = aF
ay:
	dF = m.G1
	if G != 0 {
		goto az
	}
	aG = 1
aA:
	ae = 0
	dG = m.G1
	if base.B2i32(dG == ae)|base.B2i32(ab == ae) != 0 {
		goto aB
	}
	aH = ae
aC:
	if aH != 0 {
		goto aD
	}
	af = ad
aE:
	dJ = m.G1
	if dJ == 0 {
		goto aF
	}
	ag = G
	ah = E
aG:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(ab == 1) != 0 {
		goto aH
	}
aI:
	dN = m.G1
	if dN == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dX = m.G1
	if dX == 1 {
		k = B
		l = c
		n = h
		o = e
		p = 5
		goto a
	}
	goto H
at:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 24
	dp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	dr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	du = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Y = dq
	E = dr
	Z = ds
	F = dt
	aa = du
	aF = dv
	goto au
j:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = aO
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 24
	goto i
av:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	ab = dC
	goto aw
ax:
	dE = m.G0
	f = dE - 32
	m.G0 = f
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	G = base.B2i32(F == ac)
	ad = ac
	q = f
	goto ay
az:
	aG = dF
	goto aA
aB:
	aH = aG
	goto aC
aD:
	aI = 0
	m.StepsLeft = b - 1
	dH = Fn6413(m, F, aa, aI, -1)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		aL = G
		aM = E
		aN = ad
		aO = aI
		goto j
	}
	af = dH
	goto aE
aF:
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = aJ
	ag = q + 8
	ah = aJ
	goto aG
aH:
	m.StepsLeft = b - 1
	dL = Fn8784(m, 4743, ag, af, ah)
	a = m.M
	b = m.StepsLeft
	aK = 1
	dM = m.G1
	if dM == aK {
		aL = ag
		aM = ah
		aN = af
		aO = aK
		goto j
	}
	goto aI
aJ:
	m.G0 = q + 32
	goto i
I:
	m.StepsLeft = b
	return c
}
func Fn3817(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, P, Q, R, S, T, i, U, V, W, X, f, g, E, F, Y int32
	var Z, aa, ab, ac, ad, ae, j, af, ag, G, ah, ai, k, c, aj, l int32
	var d, ak, al, am, e, n, o, an, h, ao, H, p, ap, aq, u, ar int32
	var I, v, as, q, at, au, J, av, K, L, w, aw, x, r, y, ax int32
	var ay, az, aA, aB, aC, aD, aE, z, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var N, aN, aO, aP, aQ, aR, aS, aT, O, aU, aV, aW, aX, aY, aZ, a0 int32
	var A, B, C, D, a1, a2, a3, a4, a5, a6, s, a7, a8, a9 int32
	t = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	f = l0
	g = l1
	E = t
	F = t
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	j = t
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	k = E
	c = F
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	e = f
	n = g
	o = k
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	h = n
l:
	ao = m.G1
	H = 0
	if base.B2i32(ao == H)|base.B2i32(j == H) != 0 {
		goto m
	}
	u = o
n:
	ar = m.G1
	if ar == 0 {
		L = h
		w = u
		goto o
	}
	I = h
	v = u
p:
	as = m.G1
	if as != 0 {
		goto q
	}
	q = c + 12
r:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	K = v
t:
	L = q
	w = K
o:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	x = e
	r = L
	y = w
b:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = U
	g = X
	E = V
	F = W
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = D
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(s))) = A
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
	m.StepsLeft = b
	return 0
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	j = ae
	goto f
g:
	ag = m.G0
	G = ag - 16
	m.G0 = G
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	k = base.B2i32(ai == f)
	c = G
	goto h
i:
	if k != 0 {
		x = f
		r = g
		y = k
		goto b
	}
	l = f
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
		am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[38]))))
		e = l
		n = base.B2i32(am&7 != 2)
		o = d
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	if d != al {
		l = d
		goto y
	}
	x = d
	r = g
	y = d
	goto b
k:
	if n != 0 {
		I = n
		v = o
		goto p
	}
	h = c + 12
	goto l
m:
	p = 0
	m.StepsLeft = b - 1
	ap = Fn3802(m, e, -1, h, p, p, p)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		A = e
		B = h
		C = o
		D = p
		goto a
	}
	u = ap
	goto n
q:
	q = I
	goto r
s:
	m.StepsLeft = b - 1
	au = Fn3813(m, e, -1, q, 0)
	a = m.M
	b = m.StepsLeft
	J = 1
	av = m.G1
	if av == J {
		A = e
		B = q
		C = v
		D = J
		goto a
	}
	K = au
	goto t
u:
	m.G0 = c + 16
	m.StepsLeft = b
	return w
v:
	ay = m.G1
	if ay == 2 {
		goto z
	}
	z = r
A:
	aF = m.G1
	aG = m.G1
	if aG == 2 {
		goto B
	}
	N = 0
C:
	if base.B2i32(aF == 0)|base.B2i32(N == 0) != 0 {
		goto D
	}
E:
	aO = m.G1
	if aO == 0 {
		goto F
	}
G:
	aZ = m.G1
	if aZ == 1 {
		A = x
		B = r
		C = y
		D = 2
		goto a
	}
	goto w
z:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	z = aE
	goto A
H:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + O
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = z
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + O
	goto G
B:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	N = aM
	goto C
D:
	m.StepsLeft = b - 1
	Fn4134(m, z, 6, 10)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto H
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, c, l, K, f int32
	var g, aj, ak, al, am, an, ao, ap, n, aq, d, ar, as, L, N, x int32
	var h, i, at, o, y, z, au, O, av, aw, P, ax, Q, ay, R, az int32
	var p, q, aA, S, aB, aC, aD, aE, aF, r, aG, aH, aI, aJ, s, A int32
	var B, C, aK, aL, aM, aN, aO, aP, aQ, aR, T, U, aS, aT, V, aU int32
	var aV, aW, aX, aY, aZ, a0, t, a1, a2, a3, W, X, a4, D, a5, Y int32
	var j, u, v, w, a6, a7, a8, E, F, G, H, I, a9, ba, bb, bc int32
	var bd, be, k, bf, bg, bh int32
	J = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	c = l0
	l = l1
	K = l2
	f = l3
	g = J
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	n = J
g:
	aq = m.G1
	if aq != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	x = d
	h = f
	i = g
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	z = x
m:
	au = m.G1
	O = 0
	if base.B2i32(au == O)|base.B2i32(n == O) != 0 {
		goto n
	}
o:
	aw = m.G1
	if aw == 0 {
		goto p
	}
	P = z
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	p = c
	q = P
s:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	D = p
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	j = D
	u = q
	v = h
	w = i
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ae
	l = ai
	K = af
	f = ag
	g = ah
	goto e
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = I
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = H
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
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
	n = ap
	goto g
h:
	d = K
	goto i
j:
	if d != 0 {
		j = c
		u = d
		v = f
		w = g
		goto a
	}
	if c&3 != 0 {
		j = c
		u = d
		v = f
		w = g
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as&31 != 12 {
		j = c
		u = d
		v = f
		w = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+16)))
	N = L & -2
	x = N
	h = N
	i = L
	goto k
l:
	o = x
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17966328 {
		P = o
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if y != 0 {
		o = y
		goto z
	}
	z = y
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, h, 17966328)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		E = c
		F = z
		G = h
		H = i
		I = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Q = c + 20
	if i&1 != 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ay
B:
	az = *(*int32)(unsafe.Add(a, uint32(R)))
	p = az
	q = l + 8
	goto s
A:
	R = Q
	goto B
t:
	S = 2
	aB = m.G1
	if aB == S {
		goto C
	}
	s = p
	A = 1
	B = q
	C = S
D:
	aK = m.G1
	aL = m.G1
	if aL == 2 {
		goto E
	}
	T = 0
F:
	if base.B2i32(aK == 0)|base.B2i32(T == 0) != 0 {
		goto G
	}
	V = s
H:
	aU = m.G1
	if aU == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = 1
	a4 = m.G1
	if a4 == X {
		E = p
		F = q
		G = h
		H = i
		I = X
		goto b
	}
	D = W
	goto u
C:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = aG
	A = aH
	B = aI
	C = aJ
	goto D
J:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = U
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = C
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	W = 0
	goto c
E:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	T = aR
	goto F
G:
	U = 0
	m.StepsLeft = b - 1
	aS = Fn6421(m, s, A, B, C, U)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto J
	}
	V = aS
	goto H
I:
	W = V
	goto c
v:
	if D&-3 != 0 {
		goto K
	}
	Y = 0
L:
	m.StepsLeft = b
	return Y
K:
	Y = l
	goto L
w:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16778307)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		E = j
		F = u
		G = v
		H = w
		I = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, c, l, K, f int32
	var g, aj, ak, al, am, an, ao, ap, n, aq, d, ar, as, L, N, x int32
	var h, i, at, o, y, z, au, O, av, aw, P, ax, Q, ay, R, az int32
	var p, q, aA, S, aB, aC, aD, aE, aF, r, aG, aH, aI, aJ, s, A int32
	var B, C, aK, aL, aM, aN, aO, aP, aQ, aR, T, U, aS, aT, V, aU int32
	var aV, aW, aX, aY, aZ, a0, t, a1, a2, a3, W, X, a4, D, a5, Y int32
	var j, u, v, w, a6, a7, a8, E, F, G, H, I, a9, ba, bb, bc int32
	var bd, be, k, bf, bg, bh int32
	J = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	c = l0
	l = l1
	K = l2
	f = l3
	g = J
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	n = J
g:
	aq = m.G1
	if aq != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	x = d
	h = f
	i = g
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	z = x
m:
	au = m.G1
	O = 0
	if base.B2i32(au == O)|base.B2i32(n == O) != 0 {
		goto n
	}
o:
	aw = m.G1
	if aw == 0 {
		goto p
	}
	P = z
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	p = c
	q = P
s:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	D = p
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	j = D
	u = q
	v = h
	w = i
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ae
	l = ai
	K = af
	f = ag
	g = ah
	goto e
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = I
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = H
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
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
	n = ap
	goto g
h:
	d = K
	goto i
j:
	if d != 0 {
		j = c
		u = d
		v = f
		w = g
		goto a
	}
	if c&3 != 0 {
		j = c
		u = d
		v = f
		w = g
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as&31 != 12 {
		j = c
		u = d
		v = f
		w = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+16)))
	N = L & -2
	x = N
	h = N
	i = L
	goto k
l:
	o = x
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17966328 {
		P = o
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if y != 0 {
		o = y
		goto z
	}
	z = y
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, h, 17966328)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		E = c
		F = z
		G = h
		H = i
		I = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Q = c + 20
	if i&1 != 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ay
B:
	az = *(*int32)(unsafe.Add(a, uint32(R)))
	p = az
	q = l + 8
	goto s
A:
	R = Q
	goto B
t:
	S = 2
	aB = m.G1
	if aB == S {
		goto C
	}
	s = p
	A = 1
	B = q
	C = S
D:
	aK = m.G1
	aL = m.G1
	if aL == 2 {
		goto E
	}
	T = 0
F:
	if base.B2i32(aK == 0)|base.B2i32(T == 0) != 0 {
		goto G
	}
	V = s
H:
	aU = m.G1
	if aU == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = 1
	a4 = m.G1
	if a4 == X {
		E = p
		F = q
		G = h
		H = i
		I = X
		goto b
	}
	D = W
	goto u
C:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = aG
	A = aH
	B = aI
	C = aJ
	goto D
J:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = U
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = C
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	W = 0
	goto c
E:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	T = aR
	goto F
G:
	U = 0
	m.StepsLeft = b - 1
	aS = Fn6421(m, s, A, B, C, U)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto J
	}
	V = aS
	goto H
I:
	W = V
	goto c
v:
	if D&-3 != 0 {
		goto K
	}
	Y = l
L:
	m.StepsLeft = b
	return Y
K:
	Y = 0
	goto L
w:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16778307)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		E = j
		F = u
		G = v
		H = w
		I = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4094(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aR, aS, aT, aU, aV, v, aW, aX, aY, aZ, d, Q, am, an, a0 int32
	var a1, a2, a3, a4, a5, a6, n, a7, a8, w, a9, x, e, R, ba, ao int32
	var bb, bc, y, bd, z, be, S, bf, bg, bh, bi, bj, i, bk, bl, bm int32
	var bn, bo, bp, h, A, T, B, ap, aq, bq, br, bs, bt, bu, bv, bw int32
	var ar, bx, by, as, C, c, bz, at, au, bA, av, U, V, W, bB, aw int32
	var bC, bD, X, bE, bF, bG, Y, bH, bI, bJ, bK, bL, bM, bN, j, bO int32
	var bP, bQ, ax, ay, bR, az, bS, o, bT, Z, bU, bV, bW, bX, bY, D int32
	var bZ, b0, b1, b2, f, p, aA, aB, b3, b4, b5, b6, b7, b8, b9, k int32
	var ca, cb, cc, q, E, cd, aC, ce, cf, F, cg, ch, l, ci, cj, aD int32
	var ck, g, cl, aa, cm, ab, aE, ac, cn, co, cp, ad, cq, ae, aF, cr int32
	var aG, G, cs, ct, cu, cv, af, cw, cx, cy, r, s, t, u, cz, cA int32
	var cB, cC, cD, cE, H, cF, cG, cH, aH, cI, ag, cJ, aI, aJ, cK, cL int32
	var aK, I, aL, cM, ah, cN, cO, cP, cQ, cR, cS, ai, cT, cU, cV, J int32
	var aj, ak, cW, cX, cY, cZ, c0, c1, c2, c3, aM, aN, c4, c5, aO, c6 int32
	var c7, c8, c9, da, db, dc, al, dd, de, df, aP, dg, aQ, dh, K, L int32
	var N, di, dj, dk, dl, dm, dn, O, do, dp, dq int32
	P = 0
	aR = m.G1
	if aR == 2 {
		goto h
	}
	d = l0
	Q = l1
	am = P
	an = P
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	n = P
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	x = Q
	e = am
	R = an
m:
	ba = m.G1
	ao = 0
	if base.B2i32(ba == ao)|base.B2i32(n == ao) != 0 {
		goto n
	}
	y = x
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	z = y
q:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	az = z
s:
	bS = m.G1
	if bS != 0 {
		goto t
	}
	o = e + 15
u:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
	ag = d
w:
	cJ = m.G1
	if cJ == 0 {
		I = ag
		aL = o
		goto x
	}
	aI = ag
	aJ = o
y:
	cK = m.G1
	if cK == 0 {
		goto z
	}
	aK = aI
A:
	I = aK
	aL = aJ
x:
	cM = m.G1
	if cM != 0 {
		goto B
	}
	ah = e + 8
C:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(n == 3) != 0 {
		goto D
	}
	aQ = I
E:
	dh = m.G1
	if dh == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	aX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = aW
	Q = aZ
	am = aX
	an = aY
	goto i
b:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = N
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(O))) = K
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = R
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 16
	m.StepsLeft = b
	return 0
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	n = a6
	goto k
l:
	a8 = m.G0
	w = a8 - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Q
	a9 = *(*int32)(unsafe.Add(a, _consts[39]))
	x = a9
	e = w
	R = w + 28
	goto m
n:
	m.StepsLeft = b - 1
	bb = Fn7464(m, x, d, R)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		K = d
		L = x
		N = 0
		goto b
	}
	y = bb
	goto o
p:
	if y != 0 {
		aI = d
		aJ = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	z = e + 15
	goto q
r:
	S = 0
	bf = m.G1
	if bf == 2 {
		goto G
	}
	h = z
	A = 13
	T = 16904115
	B = e
	ap = S
	aq = S
H:
	bq = m.G1
	if bq == 2 {
		goto I
	}
	ar = S
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	C = ap
	c = aq
L:
	bz = m.G1
	if bz == 0 {
		goto M
	}
	V = A
	W = C
N:
	bB = m.G1
	aw = 0
	if base.B2i32(bB == aw)|base.B2i32(ar == aw) != 0 {
		goto O
	}
	X = W
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
R:
	Y = X
c:
	bH = m.G1
	if bH == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ay = 1
	bR = m.G1
	if bR == ay {
		K = d
		L = z
		N = ay
		goto b
	}
	az = ax
	goto s
G:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+20))
	h = bk
	A = bl
	T = bm
	B = bn
	ap = bp
	aq = bo
	goto H
T:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = W
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
	ax = 0
	goto d
I:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ar = bw
	goto J
K:
	by = m.G0
	as = by - 32
	m.G0 = as
	C = base.B2i32(h == 0)
	c = as
	goto L
M:
	if C == 0 {
		goto U
	}
	au = C
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	bA = 520
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4155
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = av
	if h != 0 {
		goto W
	}
	U = av
X:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	V = c + 4
	W = au
	goto N
U:
	at = -1
	if A <= 0 {
		Y = at
		goto c
	}
	au = at
	goto V
W:
	U = A - 1
	goto X
O:
	m.StepsLeft = b - 1
	bC = Fn7443(m, V, T, B)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto T
	}
	X = bC
	goto P
Q:
	if h == 0 {
		Y = X
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(bG)
	goto R
S:
	m.G0 = c + 32
	ax = Y
	goto d
t:
	o = az
	goto u
v:
	Z = 0
	bU = m.G1
	if bU == 2 {
		goto Y
	}
	f = d
	p = o
	aA = Z
	aB = Z
Z:
	b3 = m.G1
	if b3 == 2 {
		goto aa
	}
	k = Z
ab:
	ca = m.G1
	if ca == 0 {
		goto ac
	}
	q = aA
	E = aB
ad:
	cd = m.G1
	aC = 0
	if base.B2i32(cd == aC)|base.B2i32(k == aC) != 0 {
		goto ae
	}
	F = p
af:
	cg = m.G1
	if cg == 0 {
		goto ag
	}
	l = E
ah:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(k == 1) != 0 {
		goto ai
	}
	g = F
aj:
	cl = m.G1
	if cl != 0 {
		goto ak
	}
	aa = base.B2i32(f != 26)
al:
	cm = m.G1
	if cm == 0 {
		goto am
	}
	ac = aa
an:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(k == 2) != 0 {
		goto ao
	}
	ad = ac
ap:
	cq = m.G1
	if cq == 0 {
		G = ad
		goto aq
	}
	ae = ad
e:
	aF = 1
	cr = m.G1
	if cr != 0 {
		goto ar
	}
	aG = f<<(uint(aF)%32) | aF
as:
	G = aG
aq:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(k == 3) != 0 {
		goto at
	}
au:
	cu = m.G1
	if cu == 0 {
		goto av
	}
	af = G
aw:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(k == 4) != 0 {
		goto ax
	}
ay:
	cy = m.G1
	if cy == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cI = m.G1
	if cI == 1 {
		K = d
		L = o
		N = 2
		goto b
	}
	ag = aH
	goto w
Y:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f = bZ
	p = b2
	aA = b0
	aB = b1
	goto Z
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = u
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = t
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	aH = 0
	goto f
aa:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	k = b9
	goto ab
ac:
	cb = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	cc = Fn9840(m, p)
	a = m.M
	b = m.StepsLeft
	q = cb
	E = cc
	goto ad
ae:
	m.StepsLeft = b - 1
	ce = Fn7939(m, p, E)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		r = p
		s = q
		t = E
		u = 0
		goto a
	}
	F = ce
	goto af
ag:
	ch = *(*int32)(unsafe.Add(a, _consts[41]))
	l = ch
	goto ah
ai:
	m.StepsLeft = b - 1
	cj = Fn3424(m, q, F, l)
	a = m.M
	b = m.StepsLeft
	aD = 1
	ck = m.G1
	if ck == aD {
		r = F
		s = q
		t = l
		u = aD
		goto a
	}
	g = cj
	goto aj
ak:
	aa = q
	goto al
am:
	if aa != 0 {
		goto aA
	}
	ab = 18720248
aB:
	*(*int32)(unsafe.Add(a, uint32(ab))) = g
	ae = ab
	goto e
aC:
	aE = base.B2i32(0 <= f+1073741824)
	if 0 <= f+1073741824 {
		ae = aE
		goto e
	}
	ac = aE
	goto an
aA:
	if f != 6 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = g
	ab = 18720244
	goto aB
ao:
	m.StepsLeft = b - 1
	co = Fn3269(m, f)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		r = g
		s = ac
		t = l
		u = 2
		goto a
	}
	ad = co
	goto ap
ar:
	aG = ae
	goto as
at:
	m.StepsLeft = b - 1
	Fn8558(m, g, 16836610, G)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		r = g
		s = G
		t = l
		u = 3
		goto a
	}
	goto au
av:
	cv = *(*int32)(unsafe.Add(a, _consts[39]))
	af = cv
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn7471(m, af, f, g)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		r = g
		s = af
		t = l
		u = 4
		goto a
	}
	goto ay
az:
	aH = g
	goto f
z:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aK = cL
	goto A
B:
	ah = aL
	goto C
D:
	cO = m.G1
	if cO == 2 {
		goto aD
	}
	J = 1
	aj = ah
	ak = I
aE:
	cW = m.G1
	cX = m.G1
	if cX == 2 {
		goto aF
	}
	aM = 0
aG:
	if base.B2i32(cW == 0)|base.B2i32(aM == 0) != 0 {
		goto aH
	}
	aO = J
aI:
	c6 = m.G1
	if c6 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dg = m.G1
	if dg == 1 {
		K = I
		L = ah
		N = 3
		goto b
	}
	aQ = aP
	goto E
aD:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 12
	cS = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(ai)))
	cU = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	J = cT
	aj = cU
	ak = cV
	goto aE
aK:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = aN
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(al))) = J
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	aP = 0
	goto g
aF:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aM = c3
	goto aG
aH:
	aN = 0
	m.StepsLeft = b - 1
	c4 = Fn6086(m, J, aj, ak, aN)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aK
	}
	aO = c4
	goto aI
aJ:
	aP = aO
	goto g
F:
	m.G0 = e + 32
	m.StepsLeft = b
	return aQ
}
func Fn4126(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ai, aj, ak, al, am, s, an, ao, ap, E, F, e, aq, ar, as int32
	var at, au, av, aw, f, ax, ay, G, t, H, az, i, u, I, v, J int32
	var aA, w, K, L, x, aB, g, y, j, aC, aD, k, aE, N, O, aF int32
	var aG, c, aH, z, aI, aJ, aK, aL, aM, P, aN, aO, A, Q, aP, aQ int32
	var aR, aS, aT, aU, aV, R, aW, aX, S, aY, d, T, aZ, U, V, a0 int32
	var a1, a2, a3, B, a4, W, a5, a6, a7, a8, a9, ba, bb, bc, bd, X int32
	var be, bf, bg, Y, bh, bi, Z, bj, bk, bl, bm, bn, bo, bp, aa, bq int32
	var br, bs, bt, bu, bv, bw, ab, bx, by, l, bz, ac, ad, bA, bB, ae int32
	var bC, bD, bE, bF, bG, bH, af, bI, bJ, bK, bL, bM, ag, bN, n, bO int32
	var bP, bQ, h, bR, ah, bS, bT, C, bU, o, p, q, bV, bW, bX, bY int32
	var bZ, b0, D, b1, b2, b3 int32
	r = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	E = l0
	F = r
	e = r
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	f = r
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	y = E
	j = F
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	k = y
m:
	aE = m.G1
	N = 0
	if base.B2i32(aE == N)|base.B2i32(f == N) != 0 {
		goto n
	}
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	c = k
q:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
	n = e
u:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 3) != 0 {
		goto v
	}
	h = j
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	E = an
	F = ap
	e = ao
	goto g
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = q
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = p
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	m.StepsLeft = b
	return 0
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	f = aw
	goto i
j:
	ay = m.G0
	G = 16
	t = ay - G
	m.G0 = t
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = H
	az = *(*int32)(unsafe.Add(a, uint32(H+8)))
	i = 0
	u = *(*int32)(unsafe.Add(a, uint32(az+G)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	v = I & 2147418113
	if v == 858980353 {
		g = i
		goto b
	}
	if v == 1145307137 {
		g = i
		goto b
	}
	if I&2 == 0 {
		goto y
	}
	L = u
	x = v
z:
	if x == 858980353 {
		g = i
		goto b
	}
	if x == 1145307137 {
		g = i
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(L-4)))
	g = aB
b:
	y = t
	j = g
	goto k
y:
	J = u
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(J-4)))
	w = aA & -4
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if K&2 == 0 {
		J = w
		goto A
	}
	L = w
	x = K & 2147418113
	goto z
l:
	if j != 0 {
		c = y
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	k = aD
	goto m
n:
	O = 0
	m.StepsLeft = b - 1
	Fn3993(m, k, 16854555, O)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		o = k
		p = e
		q = O
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	z = 0
	aI = m.G1
	if aI == 2 {
		goto B
	}
	A = 16804168
	Q = z
C:
	aP = m.G1
	if aP == 2 {
		goto D
	}
	R = z
E:
	aW = m.G1
	if aW == 0 {
		goto F
	}
	d = Q
	T = z
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	B = A
I:
	a4 = m.G1
	W = 0
	if base.B2i32(a4 == W)|base.B2i32(R == W) != 0 {
		goto J
	}
K:
	a6 = m.G1
	if a6 == 0 {
		goto L
	}
c:
	a7 = m.G1
	if a7 == 0 {
		goto M
	}
d:
	Y = 1
	bh = m.G1
	if bh == Y {
		o = c
		p = e
		q = Y
		goto a
	}
	goto s
B:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 8
	aM = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	aO = *(*int32)(unsafe.Add(a, uint32(P)+4))
	A = aN
	Q = aO
	goto C
N:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(X))) = B
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = d
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 8
	goto d
D:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	R = aV
	goto E
F:
	aX = m.G0
	S = aX - 16
	m.G0 = S
	aY = *(*int32)(unsafe.Add(a, _consts[43]))
	d = S
	T = aY
	goto G
H:
	if T != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	V = *(*int32)(unsafe.Add(a, uint32(U+28)))
	a0 = *(*int32)(unsafe.Add(a, uint32(V+12)))
	a1 = *(*int32)(unsafe.Add(a, uint32(V+16)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+32)))
	if a0 == a2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	a3 = *(*int32)(unsafe.Add(a, _consts[44]))
	B = a3
	goto I
J:
	m.StepsLeft = b - 1
	Fn3993(m, B, 16819710, d)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto N
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.G0 = d + 16
	goto d
t:
	Z = 0
	bj = m.G1
	if bj == 2 {
		goto O
	}
	aa = Z
P:
	bq = m.G1
	if bq == 2 {
		goto Q
	}
	ab = Z
R:
	bx = m.G1
	if bx == 0 {
		goto S
	}
	l = aa
T:
	bz = m.G1
	ac = 0
	if base.B2i32(bz == ac)|base.B2i32(ab == ac) != 0 {
		goto U
	}
	ae = l
V:
	bC = m.G1
	if bC == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bN = m.G1
	if bN == 1 {
		o = c
		p = e
		q = 2
		goto a
	}
	n = ag
	goto u
O:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	aa = bp
	goto P
X:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ad
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + af
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = l
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + af
	ag = 0
	goto e
Q:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ab = bw
	goto R
S:
	by = *(*int32)(unsafe.Add(a, _consts[32]))
	l = by
	goto T
U:
	ad = 0
	m.StepsLeft = b - 1
	bA = Fn6416(m, l, ad)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto X
	}
	ae = bA
	goto V
W:
	ag = ae
	goto e
v:
	m.StepsLeft = b - 1
	bP = Fn4592(m, 12)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		o = c
		p = n
		q = 3
		goto a
	}
	h = bP
	goto w
x:
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h))) = 2289
	bS = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+156)))
	if bT != 0 {
		goto Y
	}
	C = 18720288
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	m.G0 = c + 16
	m.StepsLeft = b
	return n
Y:
	C = 18720284
	goto Z
}
func Fn4133(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, k, Q, R, S, d, f, g, T, U, V, W int32
	var X, Y, Z, z, aa, A, ab, ac, B, h, l, ad, ae, C, af, ag int32
	var n, i, ah, D, e, E, ai, o, p, c, aj, ak, F, q, al, r int32
	var s, am, G, an, ao, ap, aq, ar, t, as, at, au, j, u, v, av int32
	var aw, ax, ay, az, aA, aB, w, aC, H, aD, aE, aF, I, aG, aH, J int32
	var aI, aJ, aK, aL, aM, aN, x, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, y, aY, aZ, a0 int32
	_ = aF
	K = m.G1
	if K == 2 {
		goto h
	}
	d = l0
	f = l1
	g = l2
i:
	T = m.G1
	if T == 2 {
		goto j
	}
	z = 0
k:
	aa = m.G1
	if aa == 0 {
		goto l
	}
	p = d
	c = g
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	r = p
	s = c
o:
	am = m.G1
	G = 0
	if base.B2i32(am == G)|base.B2i32(z == G) != 0 {
		goto p
	}
d:
	m.StepsLeft = b
	return
h:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = Q
	f = R
	g = S
	goto i
q:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = s
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 12
	m.StepsLeft = b
	return
j:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	z = Z
	goto k
l:
	if g == 10 {
		goto r
	}
	o = g
s:
	p = base.B2i32(f == o)
	c = o
	goto m
r:
	A = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	B = ab + ac<<2
	if uint32(A) < uint32(B) {
		goto t
	}
u:
	e = 0
a:
	if e != 0 {
		goto v
	}
	E = d + 76
w:
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	o = ai
	goto s
t:
	h = A
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ad&128 != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h+8)))
	C = 4
	af = *(*int32)(unsafe.Add(a, uint32(ae+C)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+84))))
	switch ag&31 - C {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
b:
	D = h + 28
	if uint32(D) < uint32(B) {
		h = D
		goto x
	}
	goto u
z:
	n = l - 12
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	if i == 0 {
		goto e
	}
	if i&3 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if ah&31 == 26 {
		goto b
	}
	e = n
	goto a
y:
	e = l - 12
	goto a
e:
	if i&1 == 0 {
		e = n
		goto a
	}
	goto b
v:
	E = e
	goto w
n:
	if p != 0 {
		goto d
	}
	if c == 0 {
		q = c
		goto f
	}
	if c&3 != 0 {
		q = c
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&31 == 26 {
		goto A
	}
	F = c
B:
	q = F
f:
	al = *(*int32)(unsafe.Add(a, _consts[45]))
	r = al
	s = q
	goto o
A:
	F = 2
	goto B
p:
	an = m.G1
	if an == 2 {
		goto C
	}
	j = f
	u = r
	v = s
D:
	av = m.G1
	if av == 2 {
		goto E
	}
	w = 0
F:
	aC = m.G1
	H = 0
	if base.B2i32(aC == H)|base.B2i32(w == H) != 0 {
		goto G
	}
H:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(w == 1) != 0 {
		goto I
	}
J:
	aH = m.G1
	if aH == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aR = m.G1
	if aR == 1 {
		goto q
	}
	goto d
C:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	at = *(*int32)(unsafe.Add(a, uint32(t)+4))
	au = *(*int32)(unsafe.Add(a, uint32(t)+8))
	j = as
	u = at
	v = au
	goto D
g:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = J
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 12
	goto c
E:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	w = aB
	goto F
G:
	m.StepsLeft = b - 1
	Fn8498(m, j)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		J = 0
		goto g
	}
	goto H
I:
	m.StepsLeft = b - 1
	aF = Fn8501(m, j, u, v)
	a = m.M
	b = m.StepsLeft
	I = 1
	aG = m.G1
	if aG == I {
		J = I
		goto g
	}
	goto J
	goto c
}
func Fn4283(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, a5, a6, a7, a8, a9, F, ba, bb, bc, bd, c, ap, aq, q, be int32
	var bf, bg, bh, bi, bj, bk, h, bl, bm, ar, as, G, Y, bn, at, Z int32
	var bo, au, bp, bq, d, br, H, bs, I, aa, av, aw, bt, bu, ab, J int32
	var ax, i, ac, bv, bw, ay, bx, r, by, az, aA, bz, bA, ad, aB, aC int32
	var bB, bC, ae, K, L, bD, bE, bF, bG, bH, bI, af, bJ, bK, bL, N int32
	var ag, ah, bM, bN, bO, bP, bQ, bR, bS, bT, aD, aE, bU, bV, aF, bW int32
	var bX, bY, bZ, b0, b1, b2, ai, b3, b4, b5, aG, b6, aH, f, j, k int32
	var l, b7, O, b8, b9, ca, cb, cc, P, cd, ce, cf, cg, e, aI, aJ int32
	var Q, ch, ci, cj, ck, cl, cm, cn, n, co, cp, aK, cq, s, o, cr int32
	var aL, cs, aM, ct, cu, p, cv, aN, cw, aj, aO, ak, R, cx, cy, aP int32
	var cz, S, cA, T, al, cB, cC, cD, t, u, cE, cF, cG, U, cH, cI int32
	var cJ, cK, aQ, aR, aS, cL, cM, am, cN, cO, cP, v, w, x, y, cQ int32
	var cR, cS, cT, cU, cV, V, cW, cX, cY, aT, cZ, W, c0, aU, c1, c2 int32
	var c3, c4, c5, aV, c6, c7, g, aW, c8, c9, da, db, dc, dd, de, aX int32
	var df, dg, an, dh, di, ao, dj, aY, aZ, dk, dl, a0, a1, dm, dn, do int32
	var dp, dq, dr, ds, a2, dt, du, dv, a3, dw, a4, dx, z, A, B, C int32
	var D, dy, dz, dA, dB, dC, dD, X, dE, dF, dG int32
	E = 0
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	c = l0
	ap = E
	aq = E
	q = E
l:
	be = m.G1
	if be == 2 {
		goto m
	}
	h = E
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	G = ap
	Y = aq
p:
	bn = m.G1
	if G != 0 {
		goto q
	}
	at = 1
r:
	Z = 0
	bo = m.G1
	if base.B2i32(bo == Z)|base.B2i32(h == Z) != 0 {
		goto s
	}
	au = Z
t:
	if au != 0 {
		goto u
	}
	d = Y
v:
	br = m.G1
	if br != 0 {
		goto w
	}
	H = base.B2i32(d&-3 == 0)
x:
	bs = m.G1
	if bs == 0 {
		goto y
	}
	i = H
	ac = q
z:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	r = ac
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	K = i
	L = d
D:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	aH = c
F:
	f = aH
	j = K
	k = L
	l = r
c:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	W = f
H:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
	a4 = W
J:
	dx = m.G1
	if dx == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 16
	a9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	bb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c = ba
	ap = bb
	aq = bd
	q = bc
	goto l
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = D
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(X))) = z
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = C
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	m.StepsLeft = b
	return 0
m:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	h = bk
	goto n
o:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = 127
	as = int32(uint32(bm)>>22) & ar
	G = base.B2i32(as != ar)
	Y = as
	goto p
q:
	at = bn
	goto r
s:
	au = at
	goto t
u:
	m.StepsLeft = b - 1
	bp = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		z = c
		A = G
		B = Y
		C = q
		D = 0
		goto a
	}
	d = bp
	goto v
w:
	H = G
	goto x
y:
	if H != 0 {
		f = c
		j = H
		k = d
		l = q
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[46]))
	if I == d {
		f = c
		j = I
		k = d
		l = q
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[47]))
	if aa != 0 {
		J = aa
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[48]))
	if av < 0 {
		J = aa
		goto d
	}
	aw = av & 16777215
	bt = *(*int32)(unsafe.Add(a, _consts[29]))
	if aw < bt {
		goto L
	}
	ab = 0
M:
	*(*int32)(unsafe.Add(a, _consts[47])) = ab
	J = ab
d:
	ax = base.B2i32(J == 0)
	if J == 0 {
		f = c
		j = I
		k = d
		l = ax
		goto c
	}
	i = I
	ac = ax
	goto z
L:
	bu = *(*int32)(unsafe.Add(a, uint32(aw<<4)+uint32(_consts[31])))
	ab = bu
	goto M
A:
	m.StepsLeft = b - 1
	bw = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bx = m.G1
	if bx == ay {
		z = c
		A = i
		B = d
		C = ac
		D = ay
		goto a
	}
	r = bw
	goto B
C:
	if r != 0 {
		f = c
		j = i
		k = d
		l = r
		goto c
	}
	az = 0
	if d < az {
		ad = az
		goto e
	}
	aA = d & 16777215
	bz = *(*int32)(unsafe.Add(a, _consts[29]))
	if bz <= aA {
		ad = 0
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aA<<4)+uint32(_consts[31])))
	ad = bA
e:
	aB = 0
	if i < aB {
		ae = aB
		goto f
	}
	aC = i & 16777215
	bB = *(*int32)(unsafe.Add(a, _consts[29]))
	if bB <= aC {
		ae = 0
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aC<<4)+uint32(_consts[31])))
	ae = bC
f:
	K = ae
	L = ad
	goto D
E:
	bE = m.G1
	if bE == 2 {
		goto N
	}
	N = c
	ag = L
	ah = K
O:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto P
	}
	aD = 0
Q:
	if base.B2i32(bM == 0)|base.B2i32(aD == 0) != 0 {
		goto R
	}
	aF = N
S:
	bW = m.G1
	if bW == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b6 = m.G1
	if b6 == 1 {
		z = c
		A = K
		B = L
		C = r
		D = 2
		goto a
	}
	aH = aG
	goto F
N:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 12
	bI = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(af)))
	bK = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(af)+8))
	N = bJ
	ag = bK
	ah = bL
	goto O
U:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aE
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = N
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ah
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	aG = 0
	goto g
P:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aD = bT
	goto Q
R:
	aE = 0
	m.StepsLeft = b - 1
	bU = Fn7556(m, N, ag, ah, aE, 2)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto U
	}
	aF = bU
	goto S
T:
	aG = aF
	goto g
G:
	O = 0
	b8 = m.G1
	if b8 == 2 {
		goto V
	}
	e = f
	aI = O
	aJ = O
	Q = O
W:
	ch = m.G1
	if ch == 2 {
		goto X
	}
	n = O
Y:
	co = m.G1
	if co == 0 {
		goto Z
	}
	s = aI
	o = aJ
aa:
	cr = m.G1
	if s != 0 {
		goto ab
	}
	aL = 1
ac:
	if aL != 0 {
		goto ad
	}
	ak = s
	R = Q
ae:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(n == 1) != 0 {
		goto af
	}
	S = ak
ag:
	cA = m.G1
	if cA == 0 {
		goto ah
	}
	T = S
	al = R
h:
	cB = m.G1
	if cB == 0 {
		goto ai
	}
	t = T
	u = al
aj:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(n == 2) != 0 {
		goto ak
	}
	U = e
al:
	cH = m.G1
	if cH == 0 {
		goto am
	}
an:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(n == 3) != 0 {
		goto ao
	}
ap:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
	aQ = U
	aR = t
	aS = u
ar:
	cL = m.G1
	if cL == 0 {
		goto as
	}
	am = aQ
at:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(n == 4) != 0 {
		goto au
	}
av:
	cP = m.G1
	if cP == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cZ = m.G1
	if cZ == 1 {
		z = f
		A = j
		B = k
		C = l
		D = 3
		goto a
	}
	W = aT
	goto H
V:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	ce = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(P)+4))
	e = cd
	aI = cg
	aJ = ce
	Q = cf
	goto W
b:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = y
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = x
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	aT = 0
	goto i
X:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	n = cn
	goto Y
Z:
	cp = m.G0
	aK = cp - 16
	m.G0 = aK
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	s = base.B2i32(uint32(cq&532676608) < 12582912)
	o = aK
	goto aa
ab:
	aL = cr
	goto ac
ad:
	cs = m.G1
	aM = 0
	if base.B2i32(cs == aM)|base.B2i32(n == aM) != 0 {
		goto ax
	}
	p = s
ay:
	cv = m.G1
	if cv == 0 {
		goto az
	}
	aO = Q
aA:
	ak = p
	R = aO
	goto ae
ax:
	m.StepsLeft = b - 1
	ct = Fn4285(m, e)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		v = e
		w = s
		x = Q
		y = 0
		goto b
	}
	p = ct
	goto ay
az:
	aN = *(*int32)(unsafe.Add(a, uint32(p+12)))
	cw = base.B2i32(aN != 1)
	if aN != 1 {
		T = p
		al = cw
		goto h
	}
	m.StepsLeft = b - 1
	aj = Fn3565(m, p)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		T = p
		al = aj
		goto h
	}
	aO = aj
	goto aA
af:
	m.StepsLeft = b - 1
	cy = Fn7615(m, e)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cz = m.G1
	if cz == aP {
		v = e
		w = ak
		x = R
		y = aP
		goto b
	}
	S = cy
	goto ag
ah:
	if S == 0 {
		aQ = e
		aR = S
		aS = R
		goto ar
	}
	m.G0 = o + 16
	aT = e
	goto i
ai:
	cC = *(*int32)(unsafe.Add(a, _consts[49]))
	cD = *(*int32)(unsafe.Add(a, uint32(T+4)))
	t = cD
	u = cC
	goto aj
ak:
	m.StepsLeft = b - 1
	cF = Fn7660(m, e)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		v = e
		w = t
		x = u
		y = 2
		goto b
	}
	U = cF
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3993(m, u, 16997357, o)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		v = U
		w = t
		x = u
		y = 3
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cM = *(*int32)(unsafe.Add(a, _consts[8]))
	am = cM
	goto at
au:
	m.StepsLeft = b - 1
	Fn3993(m, am, 16868077, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		v = am
		w = aR
		x = aS
		y = 4
		goto b
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aU = 0
	c1 = m.G1
	if c1 == 2 {
		goto aB
	}
	g = W
	aW = aU
aC:
	c8 = m.G1
	if c8 == 2 {
		goto aD
	}
	aX = aU
aE:
	df = m.G1
	if df == 0 {
		goto aF
	}
	an = aW
aG:
	dh = m.G1
	if dh == 0 {
		goto aH
	}
	ao = an
aI:
	dj = m.G1
	aY = 0
	if base.B2i32(dj == aY)|base.B2i32(aX == aY) != 0 {
		goto aJ
	}
	a0 = g
aK:
	a1 = a0
aL:
	dm = m.G1
	if dm == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dw = m.G1
	if dw == 1 {
		z = W
		A = j
		B = k
		C = l
		D = 4
		goto a
	}
	a4 = a3
	goto J
aB:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 8
	c5 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	g = c6
	aW = c7
	goto aC
aN:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = g
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ao
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 8
	a3 = 0
	goto j
aD:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aX = de
	goto aE
aF:
	dg = *(*int32)(unsafe.Add(a, uint32(g)))
	an = base.B2i32(dg&18432 == 2048)
	goto aG
aH:
	if an != 0 {
		a1 = g
		goto aL
	}
	m.StepsLeft = b - 1
	di = Fn6057(m, g)
	a = m.M
	b = m.StepsLeft
	ao = di
	goto aI
aJ:
	aZ = 1
	m.StepsLeft = b - 1
	dk = Fn7532(m, ao, g, aZ)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == aZ {
		goto aN
	}
	a0 = dk
	goto aK
aM:
	a3 = a1
	goto j
K:
	m.StepsLeft = b
	return a4
}
func Fn4317(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, E, F, G, H, I, q, J, K, L, c, d, r, N, O, P int32
	var Q, R, S, T, e, U, x, V, W, s, X, Y, k, Z, aa, y int32
	var ab, z, ac, ad, l, ae, af, ag, A, ah, B, f, n, ai, C, t int32
	var aj, D, o, g, p, ak, al, am, an, u, ao, ap, aq, ar, as, h int32
	var i, j, at, au, av, aw, ax, ay, v, az, aA, aB int32
	w = 0
	E = m.G1
	if E == 2 {
		goto f
	}
	c = l0
	d = l1
	r = w
g:
	N = m.G1
	if N == 2 {
		goto h
	}
	e = w
i:
	U = m.G1
	x = 0
	if base.B2i32(U == x)|base.B2i32(e == x) != 0 {
		goto j
	}
	s = r
k:
	X = m.G1
	if X|s&-3 == 0 {
		goto l
	}
	k = s
m:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	z = k
o:
	ac = m.G1
	if ac == 0 {
		goto p
	}
	l = z
q:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	A = l
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
	g = d
	p = A
u:
	ak = m.G1
	if ak == 0 {
		goto v
	}
w:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
d:
	an = m.G1
	if an != 0 {
		goto y
	}
	u = base.B2i32(c == 0)
z:
	ao = m.G1
	if ao == 0 {
		goto A
	}
B:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
b:
	as = m.G1
	if as == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = J
	d = L
	r = K
	goto g
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
	m.StepsLeft = b
	return 0
h:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	e = T
	goto i
j:
	m.StepsLeft = b - 1
	V = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		h = d
		i = r
		j = 0
		goto a
	}
	s = V
	goto k
l:
	Y = *(*int32)(unsafe.Add(a, _consts[46]))
	k = Y
	goto m
n:
	m.StepsLeft = b - 1
	aa = Fn3597(m, c, k)
	a = m.M
	b = m.StepsLeft
	y = 1
	ab = m.G1
	if ab == y {
		h = d
		i = k
		j = y
		goto a
	}
	z = aa
	goto o
p:
	ad = *(*int32)(unsafe.Add(a, uint32(c+12)))
	l = ad
	goto q
r:
	m.StepsLeft = b - 1
	af = Fn7528(m, c, l)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		h = d
		i = l
		j = 2
		goto a
	}
	A = af
	goto s
t:
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	f = d + 4
c:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto E
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if ai&8220 != 0 {
		goto F
	}
	D = n
G:
	o = D
H:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = o
	g = o
	p = base.B2i32(o == 0)
	goto u
e:
	switch d {
	case 0:
		f = 18725124
		goto c
	default:
	case 2:
		goto I
	case 6:
		goto J
	}
	if d&1 != 0 {
		goto K
	}
	B = 18726620
L:
	f = B
	goto c
J:
	f = 18725120
	goto c
I:
	f = 18725116
	goto c
K:
	B = 18725052
	goto L
E:
	o = 0
	goto H
F:
	C = n
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(C+20)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if aj&8220 != 0 {
		C = t
		goto M
	}
	D = t
	goto G
v:
	if p != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn4467(m, c, g)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		h = g
		i = p
		j = 3
		goto a
	}
	goto d
y:
	u = g
	goto z
A:
	if u != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ap&8 != 0 {
		goto b
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		h = u
		i = p
		j = 4
		goto a
	}
	goto b
D:
	m.StepsLeft = b
	return c
}
func Fn4348(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, av, aw, ax, ay, az, o, aA, aB, aC, X, d, Y, aD, aE, aF int32
	var aG, aH, aI, aJ, g, aK, aL, p, e, q, aM, Z, aN, aO, I, aP int32
	var r, aQ, aR, h, aS, J, aT, aU, aV, aW, aX, K, aY, aZ, a0, c int32
	var aa, ab, a1, a2, a3, a4, a5, a6, a7, i, a8, a9, ac, s, f, ba int32
	var bb, bc, j, bd, ad, be, ae, bf, bg, L, bh, k, bi, af, bj, ag int32
	var bk, N, bl, t, bm, bn, bo, ah, bp, bq, ai, u, aj, br, bs, bt int32
	var ak, bu, v, w, x, bv, bw, bx, by, bz, bA, O, bB, bC, bD, al int32
	var am, bE, y, bF, an, bG, z, bH, bI, bJ, bK, bL, bM, P, bN, bO int32
	var bP, A, Q, R, bQ, bR, bS, bT, bU, bV, bW, S, bX, ao, bY, bZ int32
	var T, b0, ap, b1, b2, aq, ar, b3, b4, b5, b6, b7, b8, U, b9, ca int32
	var cb, cc, cd, l, as, at, ce, cf, B, cg, ch, ci, au, cj, C, D int32
	var E, F, ck, cl, cm, cn, co, cp, G, cq, cr, cs int32
	var ct, n, cu, V, H int64
	W = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	X = l0
	d = l1
	Y = W
	n = 0
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	g = W
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	e = X
	q = Y
k:
	aM = m.G1
	Z = 0
	if base.B2i32(aM == Z)|base.B2i32(g == Z) != 0 {
		goto l
	}
	I = q
m:
	aP = m.G1
	if aP != 0 {
		goto n
	}
	r = base.B2i32(0 <= I)
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	h = r
q:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	y = d
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	z = e
u:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	l = z
	as = y
	at = h
y:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	B = as
	V = n
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	au = B
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(o)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = aA
	d = aC
	Y = aB
	n = ct
	goto g
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = F
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = H
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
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
	g = aJ
	goto i
j:
	aL = m.G0
	p = aL - 160
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = d
	e = p
	q = p + 8
	goto k
l:
	m.StepsLeft = b - 1
	aN = Fn4289(m, d, q)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		C = e
		D = d
		E = q
		H = n
		F = 0
		goto a
	}
	I = aN
	goto m
n:
	r = I
	goto o
p:
	if r != 0 {
		l = e
		as = d
		at = r
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, _consts[17]))
	h = aR
	goto q
r:
	J = 0
	aT = m.G1
	if aT == 2 {
		goto E
	}
	c = d
	aa = J
	ab = J
F:
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	i = J
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
	s = aa
	f = ab
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	j = s
L:
	bd = m.G1
	if j != 0 {
		goto M
	}
	ad = 1
N:
	if ad != 0 {
		goto O
	}
	k = j
P:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 1) != 0 {
		goto Q
	}
	N = c
R:
	bl = m.G1
	if bl == 0 {
		goto S
	}
	t = N
T:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
	ah = t
V:
	bp = m.G1
	if bp == 0 {
		goto W
	}
	ai = ah
X:
	u = ai
	aj = k
Y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 3) != 0 {
		goto Z
	}
	ak = u
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = 1
	bE = m.G1
	if bE == am {
		C = e
		D = d
		E = h
		H = n
		F = am
		goto a
	}
	y = al
	goto s
E:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = aY
	aa = a0
	ab = aZ
	goto F
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = x
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = f
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	al = 0
	goto c
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	i = a7
	goto H
I:
	a9 = m.G0
	ac = a9 - 16
	m.G0 = ac
	s = base.B2i32(c == 0)
	f = ac
	goto J
K:
	if s != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb&31 == 5 {
		u = c
		aj = s
		goto Y
	}
d:
	bc = *(*int32)(unsafe.Add(a, _consts[50]))
	j = bc
	goto L
M:
	ad = bd
	goto N
O:
	be = m.G1
	ae = 0
	if base.B2i32(be == ae)|base.B2i32(i == ae) != 0 {
		goto ac
	}
	L = j
ad:
	bh = m.G1
	if bh == 0 {
		goto ae
	}
af:
	k = L
	goto P
ac:
	m.StepsLeft = b - 1
	bf = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		v = c
		w = j
		x = 0
		goto b
	}
	L = bf
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[50])) = L
	goto af
Q:
	af = 0
	m.StepsLeft = b - 1
	bj = Fn8763(m, c, k, af, af, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bk = m.G1
	if bk == ag {
		v = c
		w = k
		x = ag
		goto b
	}
	N = bj
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	t = f + 12
	goto T
U:
	m.StepsLeft = b - 1
	bn = Fn7606(m, t)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		v = t
		w = k
		x = 2
		goto b
	}
	ah = bn
	goto V
W:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = bq
	goto X
Z:
	m.StepsLeft = b - 1
	bs = Fn4283(m, u)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		v = u
		w = aj
		x = 3
		goto b
	}
	ak = bs
	goto aa
ab:
	m.G0 = f + 16
	al = ak
	goto c
t:
	an = e + 156
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(an))) = y
	bG = *(*int32)(unsafe.Add(a, uint32(e)+156))
	z = bG
	goto u
v:
	bI = m.G1
	if bI == 2 {
		goto ag
	}
	A = 16877204
	Q = h
	R = z
ah:
	bQ = m.G1
	if bQ == 2 {
		goto ai
	}
	S = 0
aj:
	bX = m.G1
	ao = 0
	if base.B2i32(bX == ao)|base.B2i32(S == ao) != 0 {
		goto ak
	}
	T = A
al:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(S == 1) != 0 {
		goto am
	}
an:
	b2 = m.G1
	if b2 == 0 {
		goto ao
	}
ap:
	cc = m.G1
	if cc == 1 {
		C = z
		D = y
		E = h
		H = n
		F = 2
		goto a
	}
	goto w
ag:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	bO = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	A = bN
	Q = bO
	R = bP
	goto ah
e:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ar
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = R
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	goto ap
ai:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	S = bW
	goto aj
ak:
	m.StepsLeft = b - 1
	bY = Fn4099(m, A, Q, R)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		aq = A
		ar = 0
		goto e
	}
	T = bY
	goto al
am:
	m.StepsLeft = b - 1
	Fn4122(m, T)
	a = m.M
	b = m.StepsLeft
	ap = 1
	b1 = m.G1
	if b1 == ap {
		aq = T
		ar = ap
		goto e
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cu = *(*int64)(unsafe.Add(a, uint32(l)+80))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+88))
	B = cf
	V = cu
	goto A
B:
	m.StepsLeft = b - 1
	ch = Fn8213(m, V, B)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		C = l
		D = B
		E = at
		H = V
		F = 3
		goto a
	}
	au = ch
	goto C
D:
	m.G0 = l + 160
	m.StepsLeft = b
	return au
}
func Fn4349(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, av, aw, ax, ay, az, o, aA, aB, aC, X, d, Y, aD, aE, aF int32
	var aG, aH, aI, aJ, g, aK, aL, p, e, q, aM, Z, aN, aO, I, aP int32
	var r, aQ, aR, h, aS, J, aT, aU, aV, aW, aX, K, aY, aZ, a0, c int32
	var aa, ab, a1, a2, a3, a4, a5, a6, a7, i, a8, a9, ac, s, f, ba int32
	var bb, bc, j, bd, ad, be, ae, bf, bg, L, bh, k, bi, af, bj, ag int32
	var bk, N, bl, t, bm, bn, bo, ah, bp, bq, ai, u, aj, br, bs, bt int32
	var ak, bu, v, w, x, bv, bw, bx, by, bz, bA, O, bB, bC, bD, al int32
	var am, bE, y, bF, an, bG, z, bH, bI, bJ, bK, bL, bM, P, bN, bO int32
	var bP, A, Q, R, bQ, bR, bS, bT, bU, bV, bW, S, bX, ao, bY, bZ int32
	var T, b0, ap, b1, b2, aq, ar, b3, b4, b5, b6, b7, b8, U, b9, ca int32
	var cb, cc, cd, l, as, at, ce, cf, B, cg, ch, ci, au, cj, C, D int32
	var E, F, ck, cl, cm, cn, co, cp, G, cq, cr, cs int32
	var ct, n, cu, V, H int64
	W = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	X = l0
	d = l1
	Y = W
	n = 0
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	g = W
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	e = X
	q = Y
k:
	aM = m.G1
	Z = 0
	if base.B2i32(aM == Z)|base.B2i32(g == Z) != 0 {
		goto l
	}
	I = q
m:
	aP = m.G1
	if aP != 0 {
		goto n
	}
	r = base.B2i32(0 <= I)
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	h = r
q:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	y = d
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	z = e
u:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	l = z
	as = y
	at = h
y:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	B = as
	V = n
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	au = B
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(o)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = aA
	d = aC
	Y = aB
	n = ct
	goto g
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = F
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = H
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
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
	g = aJ
	goto i
j:
	aL = m.G0
	p = aL - 160
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = d
	e = p
	q = p + 8
	goto k
l:
	m.StepsLeft = b - 1
	aN = Fn4289(m, d, q)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		C = e
		D = d
		E = q
		H = n
		F = 0
		goto a
	}
	I = aN
	goto m
n:
	r = I
	goto o
p:
	if r != 0 {
		l = e
		as = d
		at = r
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, _consts[17]))
	h = aR
	goto q
r:
	J = 0
	aT = m.G1
	if aT == 2 {
		goto E
	}
	c = d
	aa = J
	ab = J
F:
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	i = J
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
	s = aa
	f = ab
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	j = s
L:
	bd = m.G1
	if j != 0 {
		goto M
	}
	ad = 1
N:
	if ad != 0 {
		goto O
	}
	k = j
P:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 1) != 0 {
		goto Q
	}
	N = c
R:
	bl = m.G1
	if bl == 0 {
		goto S
	}
	t = N
T:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
	ah = t
V:
	bp = m.G1
	if bp == 0 {
		goto W
	}
	ai = ah
X:
	u = ai
	aj = k
Y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 3) != 0 {
		goto Z
	}
	ak = u
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = 1
	bE = m.G1
	if bE == am {
		C = e
		D = d
		E = h
		H = n
		F = am
		goto a
	}
	y = al
	goto s
E:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = aY
	aa = a0
	ab = aZ
	goto F
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = x
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = f
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	al = 0
	goto c
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	i = a7
	goto H
I:
	a9 = m.G0
	ac = a9 - 16
	m.G0 = ac
	s = base.B2i32(c == 0)
	f = ac
	goto J
K:
	if s != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb&31 == 5 {
		u = c
		aj = s
		goto Y
	}
d:
	bc = *(*int32)(unsafe.Add(a, _consts[50]))
	j = bc
	goto L
M:
	ad = bd
	goto N
O:
	be = m.G1
	ae = 0
	if base.B2i32(be == ae)|base.B2i32(i == ae) != 0 {
		goto ac
	}
	L = j
ad:
	bh = m.G1
	if bh == 0 {
		goto ae
	}
af:
	k = L
	goto P
ac:
	m.StepsLeft = b - 1
	bf = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		v = c
		w = j
		x = 0
		goto b
	}
	L = bf
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[50])) = L
	goto af
Q:
	af = 0
	m.StepsLeft = b - 1
	bj = Fn8763(m, c, k, af, af, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bk = m.G1
	if bk == ag {
		v = c
		w = k
		x = ag
		goto b
	}
	N = bj
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	t = f + 12
	goto T
U:
	m.StepsLeft = b - 1
	bn = Fn7606(m, t)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		v = t
		w = k
		x = 2
		goto b
	}
	ah = bn
	goto V
W:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = bq
	goto X
Z:
	m.StepsLeft = b - 1
	bs = Fn4283(m, u)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		v = u
		w = aj
		x = 3
		goto b
	}
	ak = bs
	goto aa
ab:
	m.G0 = f + 16
	al = ak
	goto c
t:
	an = e + 156
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(an))) = y
	bG = *(*int32)(unsafe.Add(a, uint32(e)+156))
	z = bG
	goto u
v:
	bI = m.G1
	if bI == 2 {
		goto ag
	}
	A = 16877088
	Q = h
	R = z
ah:
	bQ = m.G1
	if bQ == 2 {
		goto ai
	}
	S = 0
aj:
	bX = m.G1
	ao = 0
	if base.B2i32(bX == ao)|base.B2i32(S == ao) != 0 {
		goto ak
	}
	T = A
al:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(S == 1) != 0 {
		goto am
	}
an:
	b2 = m.G1
	if b2 == 0 {
		goto ao
	}
ap:
	cc = m.G1
	if cc == 1 {
		C = z
		D = y
		E = h
		H = n
		F = 2
		goto a
	}
	goto w
ag:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	bO = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	A = bN
	Q = bO
	R = bP
	goto ah
e:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ar
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = R
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	goto ap
ai:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	S = bW
	goto aj
ak:
	m.StepsLeft = b - 1
	bY = Fn4099(m, A, Q, R)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		aq = A
		ar = 0
		goto e
	}
	T = bY
	goto al
am:
	m.StepsLeft = b - 1
	Fn4122(m, T)
	a = m.M
	b = m.StepsLeft
	ap = 1
	b1 = m.G1
	if b1 == ap {
		aq = T
		ar = ap
		goto e
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cu = *(*int64)(unsafe.Add(a, uint32(l)+96))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+104))
	B = cf
	V = cu
	goto A
B:
	m.StepsLeft = b - 1
	ch = Fn8213(m, V, B)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		C = l
		D = B
		E = at
		H = V
		F = 3
		goto a
	}
	au = ch
	goto C
D:
	m.G0 = l + 160
	m.StepsLeft = b
	return au
}
func Fn4350(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, av, aw, ax, ay, az, o, aA, aB, aC, X, d, Y, aD, aE, aF int32
	var aG, aH, aI, aJ, g, aK, aL, p, e, q, aM, Z, aN, aO, I, aP int32
	var r, aQ, aR, h, aS, J, aT, aU, aV, aW, aX, K, aY, aZ, a0, c int32
	var aa, ab, a1, a2, a3, a4, a5, a6, a7, i, a8, a9, ac, s, f, ba int32
	var bb, bc, j, bd, ad, be, ae, bf, bg, L, bh, k, bi, af, bj, ag int32
	var bk, N, bl, t, bm, bn, bo, ah, bp, bq, ai, u, aj, br, bs, bt int32
	var ak, bu, v, w, x, bv, bw, bx, by, bz, bA, O, bB, bC, bD, al int32
	var am, bE, y, bF, an, bG, z, bH, bI, bJ, bK, bL, bM, P, bN, bO int32
	var bP, A, Q, R, bQ, bR, bS, bT, bU, bV, bW, S, bX, ao, bY, bZ int32
	var T, b0, ap, b1, b2, aq, ar, b3, b4, b5, b6, b7, b8, U, b9, ca int32
	var cb, cc, cd, l, as, at, ce, cf, B, cg, ch, ci, au, cj, C, D int32
	var E, F, ck, cl, cm, cn, co, cp, G, cq, cr, cs int32
	var ct, n, cu, V, H int64
	W = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	X = l0
	d = l1
	Y = W
	n = 0
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	g = W
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	e = X
	q = Y
k:
	aM = m.G1
	Z = 0
	if base.B2i32(aM == Z)|base.B2i32(g == Z) != 0 {
		goto l
	}
	I = q
m:
	aP = m.G1
	if aP != 0 {
		goto n
	}
	r = base.B2i32(0 <= I)
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	h = r
q:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	y = d
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	z = e
u:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	l = z
	as = y
	at = h
y:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	B = as
	V = n
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	au = B
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(o)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = aA
	d = aC
	Y = aB
	n = ct
	goto g
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = F
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = H
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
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
	g = aJ
	goto i
j:
	aL = m.G0
	p = aL - 160
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = d
	e = p
	q = p + 8
	goto k
l:
	m.StepsLeft = b - 1
	aN = Fn4289(m, d, q)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		C = e
		D = d
		E = q
		H = n
		F = 0
		goto a
	}
	I = aN
	goto m
n:
	r = I
	goto o
p:
	if r != 0 {
		l = e
		as = d
		at = r
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, _consts[17]))
	h = aR
	goto q
r:
	J = 0
	aT = m.G1
	if aT == 2 {
		goto E
	}
	c = d
	aa = J
	ab = J
F:
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	i = J
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
	s = aa
	f = ab
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	j = s
L:
	bd = m.G1
	if j != 0 {
		goto M
	}
	ad = 1
N:
	if ad != 0 {
		goto O
	}
	k = j
P:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 1) != 0 {
		goto Q
	}
	N = c
R:
	bl = m.G1
	if bl == 0 {
		goto S
	}
	t = N
T:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
	ah = t
V:
	bp = m.G1
	if bp == 0 {
		goto W
	}
	ai = ah
X:
	u = ai
	aj = k
Y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 3) != 0 {
		goto Z
	}
	ak = u
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = 1
	bE = m.G1
	if bE == am {
		C = e
		D = d
		E = h
		H = n
		F = am
		goto a
	}
	y = al
	goto s
E:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = aY
	aa = a0
	ab = aZ
	goto F
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = x
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = f
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	al = 0
	goto c
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	i = a7
	goto H
I:
	a9 = m.G0
	ac = a9 - 16
	m.G0 = ac
	s = base.B2i32(c == 0)
	f = ac
	goto J
K:
	if s != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb&31 == 5 {
		u = c
		aj = s
		goto Y
	}
d:
	bc = *(*int32)(unsafe.Add(a, _consts[50]))
	j = bc
	goto L
M:
	ad = bd
	goto N
O:
	be = m.G1
	ae = 0
	if base.B2i32(be == ae)|base.B2i32(i == ae) != 0 {
		goto ac
	}
	L = j
ad:
	bh = m.G1
	if bh == 0 {
		goto ae
	}
af:
	k = L
	goto P
ac:
	m.StepsLeft = b - 1
	bf = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		v = c
		w = j
		x = 0
		goto b
	}
	L = bf
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[50])) = L
	goto af
Q:
	af = 0
	m.StepsLeft = b - 1
	bj = Fn8763(m, c, k, af, af, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bk = m.G1
	if bk == ag {
		v = c
		w = k
		x = ag
		goto b
	}
	N = bj
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	t = f + 12
	goto T
U:
	m.StepsLeft = b - 1
	bn = Fn7606(m, t)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		v = t
		w = k
		x = 2
		goto b
	}
	ah = bn
	goto V
W:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = bq
	goto X
Z:
	m.StepsLeft = b - 1
	bs = Fn4283(m, u)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		v = u
		w = aj
		x = 3
		goto b
	}
	ak = bs
	goto aa
ab:
	m.G0 = f + 16
	al = ak
	goto c
t:
	an = e + 156
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(an))) = y
	bG = *(*int32)(unsafe.Add(a, uint32(e)+156))
	z = bG
	goto u
v:
	bI = m.G1
	if bI == 2 {
		goto ag
	}
	A = 16877174
	Q = h
	R = z
ah:
	bQ = m.G1
	if bQ == 2 {
		goto ai
	}
	S = 0
aj:
	bX = m.G1
	ao = 0
	if base.B2i32(bX == ao)|base.B2i32(S == ao) != 0 {
		goto ak
	}
	T = A
al:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(S == 1) != 0 {
		goto am
	}
an:
	b2 = m.G1
	if b2 == 0 {
		goto ao
	}
ap:
	cc = m.G1
	if cc == 1 {
		C = z
		D = y
		E = h
		H = n
		F = 2
		goto a
	}
	goto w
ag:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	bO = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	A = bN
	Q = bO
	R = bP
	goto ah
e:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ar
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = R
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	goto ap
ai:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	S = bW
	goto aj
ak:
	m.StepsLeft = b - 1
	bY = Fn4099(m, A, Q, R)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		aq = A
		ar = 0
		goto e
	}
	T = bY
	goto al
am:
	m.StepsLeft = b - 1
	Fn4122(m, T)
	a = m.M
	b = m.StepsLeft
	ap = 1
	b1 = m.G1
	if b1 == ap {
		aq = T
		ar = ap
		goto e
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cu = *(*int64)(unsafe.Add(a, uint32(l)+112))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+120))
	B = cf
	V = cu
	goto A
B:
	m.StepsLeft = b - 1
	ch = Fn8213(m, V, B)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		C = l
		D = B
		E = at
		H = V
		F = 3
		goto a
	}
	au = ch
	goto C
D:
	m.G0 = l + 160
	m.StepsLeft = b
	return au
}
func Fn4403(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, n, N, O, P, c, e, v, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, w, x, f, g, y, aa, o int32
	var z, ab, A, ac, ad, ae, B, af, l, ag, ah, C, h, i, ai, D int32
	var aj, ak, E, F, G, al, am, p, an, ao, ap, q, r, s, t, aq int32
	var ar, as, at, au, av, u, aw, ax, ay int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	k = j
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	f = e
	g = d
	y = j
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	A = 0
	if base.B2i32(ab == A)|base.B2i32(k == A) != 0 {
		goto m
	}
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
p:
	ae = m.G1
	if ae == 0 {
		goto q
	}
	h = f
	i = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	E = c
	F = h
	G = i
u:
	al = m.G1
	if al == 0 {
		goto v
	}
	p = E
w:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = N
	e = P
	v = O
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = t
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
	m.StepsLeft = b
	return 0
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	k = W
	goto f
g:
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	o = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17967944 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17967944)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		q = c
		r = f
		s = g
		t = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	B = c + 20
	if f&1 == 0 {
		goto B
	}
	l = B
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l+144))))
	if ag == 0 {
		E = l
		F = f
		G = g
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if ah&61440 == 16384 {
		goto D
	}
	C = 0
E:
	m.StepsLeft = b
	return C
B:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	l = af
	goto C
D:
	C = 6
	goto E
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16798736)
	a = m.M
	b = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		q = c
		r = h
		s = i
		t = D
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	p = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		q = p
		r = F
		s = G
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4405(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, J, K, L, N, O, n, P, Q, R, c, e, v, S, T, U int32
	var V, W, X, Y, k, Z, d, aa, ab, w, x, f, g, y, ac, o int32
	var z, ad, A, ae, af, ag, B, ah, l, ai, C, D, E, h, i, aj int32
	var F, ak, al, G, H, I, am, an, p, ao, ap, aq, q, r, s, t int32
	var ar, as, at, au, av, aw, u, ax, ay, az int32
	j = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	k = j
f:
	Z = m.G1
	if Z != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	f = e
	g = d
	y = j
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
l:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(k == A) != 0 {
		goto m
	}
n:
	af = m.G1
	if af == 0 {
		goto o
	}
p:
	ag = m.G1
	if ag == 0 {
		goto q
	}
	h = f
	i = g
a:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	al = m.G1
	if al == 0 {
		goto t
	}
	G = c
	H = h
	I = i
u:
	am = m.G1
	if am == 0 {
		goto v
	}
	p = G
w:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	aq = m.G1
	if aq == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 12
	O = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = P
	e = R
	v = Q
	goto d
b:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = t
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 12
	m.StepsLeft = b
	return 0
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	k = Y
	goto f
g:
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	o = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17967944 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17967944)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		q = c
		r = f
		s = g
		t = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	B = c + 20
	if f&1 == 0 {
		goto B
	}
	l = B
C:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l+144))))
	if ai == 0 {
		G = l
		H = f
		I = g
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l+24)))
	D = 1
	if C&4 != 0 {
		goto D
	}
	E = 2
E:
	m.StepsLeft = b
	return E
B:
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	l = ah
	goto C
D:
	E = C<<(uint(D)%32)&1022 | D
	goto E
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16798736)
	a = m.M
	b = m.StepsLeft
	F = 1
	ak = m.G1
	if ak == F {
		q = c
		r = h
		s = i
		t = F
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	p = an
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		q = p
		r = H
		s = I
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4407(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, K, L, N, O, P, n, Q, R, S, c, e, v, T, U, V int32
	var W, X, Y, Z, k, aa, d, ab, ac, w, x, f, g, y, ad, o int32
	var z, ae, A, af, ag, ah, B, ai, l, aj, C, D, E, F, h, i int32
	var ak, G, al, am, H, I, J, an, ao, p, ap, aq, ar, q, r, s int32
	var t, as, at, au, av, aw, ax, u, ay, az, aA int32
	j = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	k = j
f:
	aa = m.G1
	if aa != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	f = e
	g = d
	y = j
j:
	ad = m.G1
	if ad == 0 {
		goto k
	}
l:
	ae = m.G1
	A = 0
	if base.B2i32(ae == A)|base.B2i32(k == A) != 0 {
		goto m
	}
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
p:
	ah = m.G1
	if ah == 0 {
		goto q
	}
	h = f
	i = g
a:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	am = m.G1
	if am == 0 {
		goto t
	}
	H = c
	I = h
	J = i
u:
	an = m.G1
	if an == 0 {
		goto v
	}
	p = H
w:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	ar = m.G1
	if ar == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	R = *(*int32)(unsafe.Add(a, uint32(n)+4))
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = Q
	e = S
	v = R
	goto d
b:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = t
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
	m.StepsLeft = b
	return 0
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	k = Z
	goto f
g:
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	o = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17967944 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17967944)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		q = c
		r = f
		s = g
		t = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	B = c + 20
	if f&1 == 0 {
		goto B
	}
	l = B
C:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l+144))))
	if aj == 0 {
		H = l
		I = f
		J = g
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l+24)))
	D = 1
	E = 2
	if C&E != 0 {
		goto D
	}
	F = E
E:
	m.StepsLeft = b
	return F
B:
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	l = ai
	goto C
D:
	F = C<<(uint(D)%32)&1022 | D
	goto E
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16798736)
	a = m.M
	b = m.StepsLeft
	G = 1
	al = m.G1
	if al == G {
		q = c
		r = h
		s = i
		t = G
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	p = ao
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		q = p
		r = I
		s = J
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4409(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, n, N, O, P, c, e, v, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, w, x, f, g, y, aa, o int32
	var z, ab, A, ac, ad, ae, B, af, l, ag, ah, C, h, i, ai, D int32
	var aj, ak, E, F, G, al, am, p, an, ao, ap, q, r, s, t, aq int32
	var ar, as, at, au, av, u, aw, ax, ay int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	k = j
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	f = e
	g = d
	y = j
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	A = 0
	if base.B2i32(ab == A)|base.B2i32(k == A) != 0 {
		goto m
	}
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
p:
	ae = m.G1
	if ae == 0 {
		goto q
	}
	h = f
	i = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	E = c
	F = h
	G = i
u:
	al = m.G1
	if al == 0 {
		goto v
	}
	p = E
w:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = N
	e = P
	v = O
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = t
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
	m.StepsLeft = b
	return 0
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	k = W
	goto f
g:
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	o = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17967944 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17967944)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		q = c
		r = f
		s = g
		t = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	B = c + 20
	if f&1 == 0 {
		goto B
	}
	l = B
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l+144))))
	if ag == 0 {
		E = l
		F = f
		G = g
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if ah&61440 == 32768 {
		goto D
	}
	C = 0
E:
	m.StepsLeft = b
	return C
B:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	l = af
	goto C
D:
	C = 6
	goto E
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16798736)
	a = m.M
	b = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		q = c
		r = h
		s = i
		t = D
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	p = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		q = p
		r = F
		s = G
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4414(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, n, N, O, P, c, e, v, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, w, x, f, g, y, aa, o int32
	var z, ab, A, ac, ad, ae, B, af, l, ag, ah, C, h, i, ai, D int32
	var aj, ak, E, F, G, al, am, p, an, ao, ap, q, r, s, t, aq int32
	var ar, as, at, au, av, u, aw, ax, ay int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	k = j
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	f = e
	g = d
	y = j
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	A = 0
	if base.B2i32(ab == A)|base.B2i32(k == A) != 0 {
		goto m
	}
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
p:
	ae = m.G1
	if ae == 0 {
		goto q
	}
	h = f
	i = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	E = c
	F = h
	G = i
u:
	al = m.G1
	if al == 0 {
		goto v
	}
	p = E
w:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = N
	e = P
	v = O
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = t
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
	m.StepsLeft = b
	return 0
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	k = W
	goto f
g:
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	o = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17967944 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17967944)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		q = c
		r = f
		s = g
		t = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	B = c + 20
	if f&1 == 0 {
		goto B
	}
	l = B
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l+144))))
	if ag == 0 {
		E = l
		F = f
		G = g
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if ah&61440 == 4096 {
		goto D
	}
	C = 0
E:
	m.StepsLeft = b
	return C
B:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	l = af
	goto C
D:
	C = 6
	goto E
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16798736)
	a = m.M
	b = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		q = c
		r = h
		s = i
		t = D
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	p = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		q = p
		r = F
		s = G
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4415(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, n, N, O, P, c, e, v, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, w, x, f, g, y, aa, o int32
	var z, ab, A, ac, ad, ae, B, af, l, ag, ah, C, h, i, ai, D int32
	var aj, ak, E, F, G, al, am, p, an, ao, ap, q, r, s, t, aq int32
	var ar, as, at, au, av, u, aw, ax, ay int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	k = j
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	f = e
	g = d
	y = j
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	A = 0
	if base.B2i32(ab == A)|base.B2i32(k == A) != 0 {
		goto m
	}
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
p:
	ae = m.G1
	if ae == 0 {
		goto q
	}
	h = f
	i = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	E = c
	F = h
	G = i
u:
	al = m.G1
	if al == 0 {
		goto v
	}
	p = E
w:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = N
	e = P
	v = O
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = t
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
	m.StepsLeft = b
	return 0
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	k = W
	goto f
g:
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	o = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17967944 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17967944)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		q = c
		r = f
		s = g
		t = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	B = c + 20
	if f&1 == 0 {
		goto B
	}
	l = B
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l+144))))
	if ag == 0 {
		E = l
		F = f
		G = g
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if ah&61440 == 40960 {
		goto D
	}
	C = 0
E:
	m.StepsLeft = b
	return C
B:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	l = af
	goto C
D:
	C = 6
	goto E
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16798736)
	a = m.M
	b = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		q = c
		r = h
		s = i
		t = D
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	p = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		q = p
		r = F
		s = G
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4416(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, n, N, O, P, c, e, v, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, w, x, f, g, y, aa, o int32
	var z, ab, A, ac, ad, ae, B, af, l, ag, ah, C, h, i, ai, D int32
	var aj, ak, E, F, G, al, am, p, an, ao, ap, q, r, s, t, aq int32
	var ar, as, at, au, av, u, aw, ax, ay int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	k = j
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	f = e
	g = d
	y = j
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	A = 0
	if base.B2i32(ab == A)|base.B2i32(k == A) != 0 {
		goto m
	}
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
p:
	ae = m.G1
	if ae == 0 {
		goto q
	}
	h = f
	i = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	E = c
	F = h
	G = i
u:
	al = m.G1
	if al == 0 {
		goto v
	}
	p = E
w:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = N
	e = P
	v = O
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = t
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
	m.StepsLeft = b
	return 0
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	k = W
	goto f
g:
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	o = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17967944 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17967944)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		q = c
		r = f
		s = g
		t = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	B = c + 20
	if f&1 == 0 {
		goto B
	}
	l = B
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l+144))))
	if ag == 0 {
		E = l
		F = f
		G = g
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if ah&61440 == 49152 {
		goto D
	}
	C = 0
E:
	m.StepsLeft = b
	return C
B:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	l = af
	goto C
D:
	C = 6
	goto E
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16798736)
	a = m.M
	b = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		q = c
		r = h
		s = i
		t = D
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	p = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		q = p
		r = F
		s = G
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4417(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, n, N, O, P, c, e, v, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, w, x, f, g, y, aa, o int32
	var z, ab, A, ac, ad, ae, B, af, l, ag, ah, C, h, i, ai, D int32
	var aj, ak, E, F, G, al, am, p, an, ao, ap, q, r, s, t, aq int32
	var ar, as, at, au, av, u, aw, ax, ay int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	k = j
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	f = e
	g = d
	y = j
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	A = 0
	if base.B2i32(ab == A)|base.B2i32(k == A) != 0 {
		goto m
	}
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
p:
	ae = m.G1
	if ae == 0 {
		goto q
	}
	h = f
	i = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	E = c
	F = h
	G = i
u:
	al = m.G1
	if al == 0 {
		goto v
	}
	p = E
w:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = N
	e = P
	v = O
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = t
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
	m.StepsLeft = b
	return 0
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	k = W
	goto f
g:
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	o = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17967944 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17967944)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		q = c
		r = f
		s = g
		t = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	B = c + 20
	if f&1 == 0 {
		goto B
	}
	l = B
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l+144))))
	if ag == 0 {
		E = l
		F = f
		G = g
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if ah&61440 == 24576 {
		goto D
	}
	C = 0
E:
	m.StepsLeft = b
	return C
B:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	l = af
	goto C
D:
	C = 6
	goto E
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16798736)
	a = m.M
	b = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		q = c
		r = h
		s = i
		t = D
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	p = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		q = p
		r = F
		s = G
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4418(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, n, N, O, P, c, e, v, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, w, x, f, g, y, aa, o int32
	var z, ab, A, ac, ad, ae, B, af, l, ag, ah, C, h, i, ai, D int32
	var aj, ak, E, F, G, al, am, p, an, ao, ap, q, r, s, t, aq int32
	var ar, as, at, au, av, u, aw, ax, ay int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	k = j
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	f = e
	g = d
	y = j
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	A = 0
	if base.B2i32(ab == A)|base.B2i32(k == A) != 0 {
		goto m
	}
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
p:
	ae = m.G1
	if ae == 0 {
		goto q
	}
	h = f
	i = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	E = c
	F = h
	G = i
u:
	al = m.G1
	if al == 0 {
		goto v
	}
	p = E
w:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = N
	e = P
	v = O
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = t
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
	m.StepsLeft = b
	return 0
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	k = W
	goto f
g:
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	o = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17967944 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17967944)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		q = c
		r = f
		s = g
		t = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	B = c + 20
	if f&1 == 0 {
		goto B
	}
	l = B
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l+144))))
	if ag == 0 {
		E = l
		F = f
		G = g
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if ah&61440 == 8192 {
		goto D
	}
	C = 0
E:
	m.StepsLeft = b
	return C
B:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	l = af
	goto C
D:
	C = 6
	goto E
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16798736)
	a = m.M
	b = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		q = c
		r = h
		s = i
		t = D
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	p = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		q = p
		r = F
		s = G
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4419(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, G, H, I, J, K, n, L, N, O, c, e, v, P, Q, R int32
	var S, T, U, V, k, W, d, X, Y, w, x, f, g, y, Z, o int32
	var z, aa, A, ab, ac, ad, B, ae, l, af, ag, h, i, ah, C, ai int32
	var aj, D, E, F, ak, al, p, am, an, ao, q, r, s, t, ap, aq int32
	var ar, as, at, au, u, av, aw, ax int32
	j = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	k = j
f:
	W = m.G1
	if W != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	f = e
	g = d
	y = j
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
l:
	aa = m.G1
	A = 0
	if base.B2i32(aa == A)|base.B2i32(k == A) != 0 {
		goto m
	}
n:
	ac = m.G1
	if ac == 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	h = f
	i = g
a:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	aj = m.G1
	if aj == 0 {
		goto t
	}
	D = c
	E = h
	F = i
u:
	ak = m.G1
	if ak == 0 {
		goto v
	}
	p = D
w:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	ao = m.G1
	if ao == 0 {
		goto z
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
	n = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	O = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = L
	e = O
	v = N
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = t
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	m.StepsLeft = b
	return 0
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	k = V
	goto f
g:
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	o = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17967944 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17967944)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		q = c
		r = f
		s = g
		t = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	B = c + 20
	if f&1 == 0 {
		goto B
	}
	l = B
C:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l+144))))
	if af == 0 {
		D = l
		E = f
		F = g
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l+24)))
	m.StepsLeft = b
	return ag << 20 >> 31 & 6
B:
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	l = ae
	goto C
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16798736)
	a = m.M
	b = m.StepsLeft
	C = 1
	ai = m.G1
	if ai == C {
		q = c
		r = h
		s = i
		t = C
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	p = al
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		q = p
		r = E
		s = F
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4420(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, G, H, I, J, K, n, L, N, O, c, e, v, P, Q, R int32
	var S, T, U, V, k, W, d, X, Y, w, x, f, g, y, Z, o int32
	var z, aa, A, ab, ac, ad, B, ae, l, af, ag, h, i, ah, C, ai int32
	var aj, D, E, F, ak, al, p, am, an, ao, q, r, s, t, ap, aq int32
	var ar, as, at, au, u, av, aw, ax int32
	j = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	k = j
f:
	W = m.G1
	if W != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	f = e
	g = d
	y = j
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
l:
	aa = m.G1
	A = 0
	if base.B2i32(aa == A)|base.B2i32(k == A) != 0 {
		goto m
	}
n:
	ac = m.G1
	if ac == 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	h = f
	i = g
a:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	aj = m.G1
	if aj == 0 {
		goto t
	}
	D = c
	E = h
	F = i
u:
	ak = m.G1
	if ak == 0 {
		goto v
	}
	p = D
w:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	ao = m.G1
	if ao == 0 {
		goto z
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
	n = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	O = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = L
	e = O
	v = N
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = t
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	m.StepsLeft = b
	return 0
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	k = V
	goto f
g:
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	o = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17967944 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17967944)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		q = c
		r = f
		s = g
		t = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	B = c + 20
	if f&1 == 0 {
		goto B
	}
	l = B
C:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l+144))))
	if af == 0 {
		D = l
		E = f
		F = g
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l+24)))
	m.StepsLeft = b
	return ag << 21 >> 31 & 6
B:
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	l = ae
	goto C
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16798736)
	a = m.M
	b = m.StepsLeft
	C = 1
	ai = m.G1
	if ai == C {
		q = c
		r = h
		s = i
		t = C
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	p = al
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		q = p
		r = E
		s = F
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4421(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, G, H, I, J, K, n, L, N, O, c, e, v, P, Q, R int32
	var S, T, U, V, k, W, d, X, Y, w, x, f, g, y, Z, o int32
	var z, aa, A, ab, ac, ad, B, ae, l, af, ag, h, i, ah, C, ai int32
	var aj, D, E, F, ak, al, p, am, an, ao, q, r, s, t, ap, aq int32
	var ar, as, at, au, u, av, aw, ax int32
	j = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	k = j
f:
	W = m.G1
	if W != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	f = e
	g = d
	y = j
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
l:
	aa = m.G1
	A = 0
	if base.B2i32(aa == A)|base.B2i32(k == A) != 0 {
		goto m
	}
n:
	ac = m.G1
	if ac == 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	h = f
	i = g
a:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	aj = m.G1
	if aj == 0 {
		goto t
	}
	D = c
	E = h
	F = i
u:
	ak = m.G1
	if ak == 0 {
		goto v
	}
	p = D
w:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	ao = m.G1
	if ao == 0 {
		goto z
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
	n = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	O = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = L
	e = O
	v = N
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = t
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	m.StepsLeft = b
	return 0
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	k = V
	goto f
g:
	d = v
	goto h
i:
	if d != 0 {
		h = e
		i = d
		goto a
	}
	if c&3 != 0 {
		h = e
		i = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	o = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17967944 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17967944)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		q = c
		r = f
		s = g
		t = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	B = c + 20
	if f&1 == 0 {
		goto B
	}
	l = B
C:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l+144))))
	if af == 0 {
		D = l
		E = f
		F = g
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l+24)))
	m.StepsLeft = b
	return ag << 22 >> 31 & 6
B:
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	l = ae
	goto C
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16798736)
	a = m.M
	b = m.StepsLeft
	C = 1
	ai = m.G1
	if ai == C {
		q = c
		r = h
		s = i
		t = C
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	p = al
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		q = p
		r = E
		s = F
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4495(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var k, D, E, F, G, H, f, I, J, K, L, N, g, b, t, u int32
	var v, O, P, Q, R, S, T, U, w, V, W, h, n, X, Y, l int32
	var x, Z, y, o, d, p, q, aa, z, ab, ac, r, ad, i, A, s int32
	var ae, af, B, c, ag, ah, ai, aj, ak, al, am, j, an, ao, ap int32
	var C int64
	k = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	g = l0
	b = l1
	t = k
	u = k
	v = k
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	w = k
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	h = t
	n = u
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	o = g
	d = h
	p = n
	q = v
i:
	aa = m.G1
	z = 0
	if base.B2i32(aa == z)|base.B2i32(w == z) != 0 {
		goto j
	}
	r = o
k:
	ad = m.G1
	if ad == 0 {
		goto l
	}
	B = d
m:
	c = B
a:
	ag = m.G1
	if ag == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 20
	H = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = I
	b = J
	t = N
	u = K
	v = L
	goto c
o:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 20
	m.StepsLeft = e
	return 0
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	w = U
	goto e
f:
	W = *(*int32)(unsafe.Add(a, uint32(g+536)))
	h = 0
	n = base.B2i32(uint32(b) < uint32(W))
	goto g
h:
	if n != 0 {
		c = h
		goto a
	}
	if b&3 != 0 {
		c = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g+540)))
	if uint32(Y) < uint32(b) {
		c = h
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g+524)))
	x = 0
	if l != 0 {
		goto p
	}
	y = x
q:
	o = l
	d = x
	p = l + 8
	q = y
	goto i
p:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	y = Z
	goto q
j:
	m.StepsLeft = e - 1
	ab = Fn9821(m, b, p, q, 4, 2528)
	a = m.M
	e = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		goto o
	}
	r = ab
	goto k
l:
	if r == 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	if i == 0 {
		c = d
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(i+18))))
	if A == 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(b) < uint32(s) {
		c = d
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(i+16))))
	if uint32(ae*A+s) <= uint32(b) {
		c = d
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(i+8)))
	if uint64(C) <= uint64(C*base.I64_extend_i32_u(b-s)&281474976710655) {
		c = d
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	B = int32(base.Ui32(int32(-1610612738)) >> (uint(af) % 32))
	goto m
n:
	m.StepsLeft = e
	return c & 1
}
func Fn4521(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, L, N, O, P, Q, d, R, S, T, U, V, e, f, w, x int32
	var y, W, X, Y, Z, aa, ab, ac, n, ad, o, z, ae, p, c, j int32
	var af, q, r, A, B, ag, ah, ai, aj, C, k, s, t, ak, D, al int32
	var am, E, l, g, an, ao, ap, u, v, aq, F, ar, as, G, H, I int32
	var J, K, at, au, av, aw, ax, ay, h, az, aA, aB int32
	i = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	e = l0
	f = l1
	w = i
	x = i
	y = i
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	n = i
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	p = w
	c = x
	j = y
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	k = e
	s = p
	t = j
k:
	ak = m.G1
	D = 0
	if base.B2i32(ak == D)|base.B2i32(n == D) != 0 {
		goto l
	}
m:
	am = m.G1
	if am == 0 {
		goto n
	}
	E = k
	l = s
	g = t
o:
	an = m.G1
	if an == 0 {
		goto p
	}
	u = E
	v = f
q:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	as = m.G1
	if as == 0 {
		goto t
	}
a:
	m.StepsLeft = b
	return
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 20
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = R
	f = S
	w = V
	x = T
	y = U
	goto e
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = K
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
	m.StepsLeft = b
	return
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	n = ac
	goto g
h:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto a
	}
	if o&3 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	p = z
	c = o
	j = ae
	goto i
j:
	if j != 0 {
		E = e
		l = p
		g = j
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q+16))))
	A = 0
	B = base.B2i32(r&1024 == A)
	if B != A {
		k = q
		s = B
		t = r
		goto k
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if ag == 0 {
		goto c
	}
	if r&128 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+36)))
	if ai != q {
		goto a
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&31 != 30 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if c == C {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn4512(m, k, c)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		G = k
		H = f
		I = s
		J = t
		K = 0
		goto b
	}
	goto m
n:
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	u = ap
	v = ao
	goto q
r:
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, c, u)
	a = m.M
	b = m.StepsLeft
	F = 1
	ar = m.G1
	if ar == F {
		G = u
		H = v
		I = l
		J = g
		K = F
		goto b
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	goto a
}
func Fn4702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, j, k, l, n, o, p, f, c, q, r, s, t, u, v, g int32
	var d, w, x, y, z, A, B, h, e, C, D, E, F, G, H, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if b == 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j&31 != 30 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	n = *(*int32)(unsafe.Add(a, uint32(l+36)))
	if n == l0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if o&128 == 0 {
		f = b
		goto i
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b+8)))
	f = p
i:
	*(*int32)(unsafe.Add(a, uint32(l1+44))) = f
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&31 != 30 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if r == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	t = *(*int32)(unsafe.Add(a, uint32(s+36)))
	if t == l0 {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if u&128 == 0 {
		g = c
		goto j
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g = v
j:
	*(*int32)(unsafe.Add(a, uint32(l1+48))) = g
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w&31 != 30 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if x == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	z = *(*int32)(unsafe.Add(a, uint32(y+36)))
	if z == l0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if A&128 == 0 {
		h = d
		goto k
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(d+8)))
	h = B
k:
	*(*int32)(unsafe.Add(a, uint32(l1+56))) = h
d:
	if l2 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if e == 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C&31 != 30 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if D == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	F = *(*int32)(unsafe.Add(a, uint32(E+36)))
	if F == l0 {
		goto h
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if G&128 == 0 {
		i = e
		goto l
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(e+8)))
	i = H
l:
	*(*int32)(unsafe.Add(a, uint32(l1+52))) = i
a:
	return
}
func Fn4745(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ay, az, aA, aB, aC, k, aD, aE, aF, aG, aH, c, l, P, Q int32
	var R, aI, aJ, aK, aL, aM, aN, aO, n, aP, aQ, S, o, t, aR, T int32
	var H, aS, U, V, aT, W, u, d, v, I, aU, X, w, aV, aW, aX int32
	var aY, aZ, g, a0, a1, a2, a3, a4, a5, h, x, y, Y, Z, aa, a6 int32
	var a7, a8, a9, ba, bb, bc, J, bd, be, z, ab, ac, bf, bg, bh, A int32
	var p, K, bi, ad, ae, bj, bk, e, bl, bm, af, i, L, B, N, bn int32
	var ag, ah, ai, aj, bo, ak, al, am, an, ao, bp, ap, bq, br, aq, ar int32
	var as, at, au, bs, bt, bu, bv, bw, bx, j, by, bz, bA, av, bB, f int32
	var bC, q, bD, bE, aw, bF, bG, ax, O, bH, bI, bJ, C, bK, bL, bM int32
	var D, E, F, G, bN, bO, bP, bQ, bR, bS, r, bT, bU, bV int32
	s = 0
	ay = m.G1
	if ay == 2 {
		goto i
	}
	c = l0
	l = l1
	P = s
	Q = s
	R = s
j:
	aI = m.G1
	if aI == 2 {
		goto k
	}
	n = s
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	u = l
	d = P
	v = Q
	I = R
n:
	aU = m.G1
	X = 0
	if base.B2i32(aU == X)|base.B2i32(n == X) != 0 {
		goto o
	}
	f = u
p:
	bC = m.G1
	if bC == 0 {
		goto q
	}
	q = v
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
t:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
c:
	bG = m.G1
	if bG == 0 {
		goto v
	}
	O = d
w:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
	C = O
y:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(n == 3) != 0 {
		goto z
	}
A:
	bM = m.G1
	if bM == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aD
	l = aH
	P = aE
	Q = aF
	R = aG
	goto j
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = G
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = I
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	m.StepsLeft = b
	return 0
k:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	n = aO
	goto l
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	o = c + 4
b:
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if t == 0 {
		goto C
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if aR&8220 != 0 {
		goto D
	}
	U = t
E:
	V = U
F:
	aT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if 4 < uint32(l) {
		goto f
	}
	if uint32(l) <= 2 {
		goto f
	}
	W = l<<3 + 20
G:
	u = W
	d = aT
	v = aQ&16384 | 8
	I = V
	goto n
e:
	switch c {
	case 0:
		o = 18725124
		goto b
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	if c&1 != 0 {
		goto J
	}
	S = 18726620
K:
	o = S
	goto b
I:
	o = 18725120
	goto b
H:
	o = 18725116
	goto b
J:
	S = 18725052
	goto K
C:
	V = 0
	goto F
D:
	T = t
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(T+20)))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if aS&8220 != 0 {
		T = H
		goto L
	}
	U = H
	goto E
f:
	W = 40
	goto G
o:
	w = 0
	aV = m.G1
	if aV == 2 {
		goto M
	}
	h = I
	x = v
	y = u
	Y = w
	Z = w
	aa = w
N:
	a6 = m.G1
	if a6 == 2 {
		goto O
	}
	J = w
P:
	bd = m.G1
	if bd == 0 {
		goto Q
	}
	A = Y
	p = Z
	K = aa
R:
	bi = m.G1
	ad = 0
	if base.B2i32(bi == ad)|base.B2i32(J == ad) != 0 {
		goto S
	}
	e = y
T:
	bl = m.G1
	bm = m.G1
	if bm != 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if e&3 != 0 {
		L = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i&31 != 26 {
		L = i
		goto d
	}
	if i&127002 == 53274 {
		L = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i & -131078
	ah = i
	ai = af
	aj = p
V:
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	ak = ah
	al = ai
	am = aj
	an = base.B2i32(bo&64 == 0)
W:
	if an != 0 {
		goto X
	}
	ao = 1
Y:
	if ao != 0 {
		goto Z
	}
aa:
	br = m.G1
	if br == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bB = m.G1
	if bB == 1 {
		D = u
		E = d
		F = v
		G = 0
		goto a
	}
	f = av
	goto p
M:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = a0
	x = a5
	y = a1
	Y = a2
	Z = a3
	aa = a4
	goto N
h:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = au
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	av = 0
	goto g
O:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	J = bc
	goto P
Q:
	be = m.G0
	z = be - 16
	m.G0 = z
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ab
	ac = 12
	bf = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+ac)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+328)))
	A = z
	p = bh
	K = z + ac
	goto R
S:
	ae = 1
	m.StepsLeft = b - 1
	bj = Fn4460(m, p, h, x, ae, y, K)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == ae {
		aq = h
		ar = x
		as = y
		at = p
		au = 0
		goto h
	}
	e = bj
	goto T
U:
	ak = h
	al = x
	am = p
	an = h
	goto W
d:
	B = int32(uint32(af-12) >> 2)
	N = 127
	bn = base.B2i32(uint32(B) < uint32(N))
	if uint32(B) < uint32(N) {
		goto ac
	}
	ag = N
ad:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ag<<19 | 1610612736
	ah = L
	ai = B
	aj = bn
	goto V
ac:
	ag = B
	goto ad
X:
	ao = bl
	goto Y
Z:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(J == 1) != 0 {
		goto ae
	}
af:
	goto aa
ae:
	m.StepsLeft = b - 1
	Fn4461(m, e)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bq = m.G1
	if bq == ap {
		aq = ak
		ar = al
		as = e
		at = am
		au = ap
		goto h
	}
	goto af
ab:
	m.G0 = A + 16
	av = e
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = d
	q = base.B2i32(d == 0)
	goto r
s:
	if q != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn4467(m, f, d)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bF = m.G1
	if bF == aw {
		D = f
		E = d
		F = q
		G = aw
		goto a
	}
	goto c
v:
	ax = f + 16
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	O = ax
	goto w
x:
	m.StepsLeft = b - 1
	bI = Fn4746(m, f, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		D = f
		E = O
		F = q
		G = 2
		goto a
	}
	C = bI
	goto y
z:
	m.StepsLeft = b - 1
	Fn8509(m, C, c)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		D = f
		E = C
		F = q
		G = 3
		goto a
	}
	goto A
B:
	m.StepsLeft = b
	return C
}
func Fn4788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, G, H, I, J, K, i, L, N, O, P, d, p, e, z, Q int32
	var R, S, T, U, V, W, j, X, Y, c, q, Z, A, f, k, g int32
	var aa, B, ab, ac, C, ad, D, l, h, ae, r, s, af, E, ag, t int32
	var ah, F, u, n, ai, aj, ak, al, v, w, x, am, an, ao, ap, aq int32
	var ar, o, as, at, au int32
	y = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	d = l0
	p = l1
	e = l2
	z = y
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	j = y
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	f = p
	k = e
	g = z
i:
	aa = m.G1
	B = 0
	if base.B2i32(aa == B)|base.B2i32(j == B) != 0 {
		goto j
	}
	C = d
k:
	ad = m.G1
	if ad == 0 {
		goto l
	}
	l = C
	h = k
m:
	ae = m.G1
	if ae == 0 {
		goto n
	}
	s = l
o:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
q:
	t = s
c:
	ah = m.G1
	if ah == 0 {
		goto r
	}
	u = t
	n = h
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
u:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
a:
	al = m.G1
	if al == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = L
	p = P
	e = N
	z = O
	goto e
b:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = x
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 16
	m.StepsLeft = b
	return 0
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	j = W
	goto g
h:
	Y = m.G0
	c = Y - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(e+4))) = p
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if 33554431 < uint32(Z) {
		goto x
	}
	A = 2633
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	f = q
	k = c + 12
	g = c
	goto i
x:
	A = 2632
	goto y
j:
	m.StepsLeft = b - 1
	ab = Fn4749(m, f, d, 2627, k)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		v = d
		w = k
		x = 0
		goto b
	}
	C = ab
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(g)+24))
	l = base.B2i32(D == 0)
	h = D
	goto m
n:
	if l != 0 {
		t = l
		goto c
	}
	r = h & 3
	if r != 0 {
		t = r
		goto c
	}
	s = r
	goto o
p:
	m.StepsLeft = b - 1
	Fn4467(m, f, h)
	a = m.M
	b = m.StepsLeft
	E = 1
	ag = m.G1
	if ag == E {
		v = s
		w = h
		x = E
		goto b
	}
	goto q
r:
	F = *(*int32)(unsafe.Add(a, uint32(g)+28))
	u = base.B2i32(F == 0)
	n = F
	goto s
t:
	if u != 0 {
		goto a
	}
	if n&3 != 0 {
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn4467(m, f, n)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		v = u
		w = n
		x = 2
		goto b
	}
	goto a
w:
	m.G0 = g + 32
	m.StepsLeft = b
	return 0
}
func Fn4846(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ae, af, ag, ah, ai, F, aj, ak, al, d, L, N, am, an, ao int32
	var ap, aq, ar, as, h, at, O, P, au, Q, q, G, av, R, r, aw int32
	var ax, ay, az, aA, i, aB, aC, aD, aE, aF, g, j, S, T, U, aG int32
	var aH, aI, aJ, aK, aL, aM, k, aN, aO, aP, aQ, V, s, e, t, H int32
	var aR, W, aS, aT, f, aU, l, aV, aW, X, aX, aY, Y, I, aZ, a0 int32
	var a1, u, a2, a3, a4, v, w, x, y, a5, a6, a7, a8, a9, ba, n int32
	var bb, bc, bd, Z, be, c, bf, J, bg, aa, o, p, bh, ab, bi, ac int32
	var bj, bk, bl, z, bm, bn, bo, ad, bp, bq, br, bs, bt, A, B, C int32
	var D, bu, bv, bw, bx, by, bz, K, bA, bB, bC int32
	_ = br
	E = 0
	ae = m.G1
	if ae == 2 {
		goto g
	}
	d = l0
	L = E
	N = E
h:
	am = m.G1
	if am == 2 {
		goto i
	}
	h = E
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	q = L
	G = N
l:
	av = m.G1
	R = 0
	if base.B2i32(av == R)|base.B2i32(h == R) != 0 {
		goto m
	}
	c = q
n:
	bf = m.G1
	if bf == 0 {
		goto o
	}
	o = d
	p = G
p:
	bh = m.G1
	if o != 0 {
		goto q
	}
	ab = 1
r:
	if ab != 0 {
		goto s
	}
	ad = o
t:
	bp = m.G1
	if bp|p&16777216 == 0 {
		goto c
	}
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(h == 3) != 0 {
		goto u
	}
c:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 12
	ai = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = *(*int32)(unsafe.Add(a, uint32(F)+8))
	al = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d = aj
	L = al
	N = ak
	goto h
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = D
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(K))) = A
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = C
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	m.StepsLeft = b
	return 0
i:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	h = as
	goto j
k:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = O & 32768
	if P == 0 {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+28)))
	Q = au
x:
	q = Q
	G = P
	goto l
w:
	Q = int32(uint32(O)>>16) & 15
	goto x
m:
	r = 0
	aw = m.G1
	if aw == 2 {
		goto y
	}
	g = d
	j = q
	S = r
	T = r
	U = r
z:
	aG = m.G1
	if aG == 2 {
		goto A
	}
	k = r
B:
	aN = m.G1
	if aN == 0 {
		goto C
	}
	s = j
	e = S
	t = T
	H = U
D:
	aR = m.G1
	W = 0
	if base.B2i32(aR == W)|base.B2i32(k == W) != 0 {
		goto E
	}
	f = s
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
	l = t
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
J:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(k == 1) != 0 {
		goto K
	}
d:
	aY = m.G1
	if aY == 0 {
		goto L
	}
	I = e
M:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(k == 2) != 0 {
		goto N
	}
	u = I
O:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(k == 3) != 0 {
		goto P
	}
Q:
	a4 = m.G1
	if a4 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = m.G1
	if be == 1 {
		A = d
		B = q
		C = G
		D = 0
		goto a
	}
	c = Z
	goto n
y:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = aB
	j = aF
	S = aC
	T = aD
	U = aE
	goto z
b:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = y
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = H
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 20
	Z = 0
	goto e
A:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	k = aM
	goto B
C:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	aP = Fn6057(m, g)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if 4 < uint32(j) {
		goto f
	}
	if uint32(j) <= 2 {
		goto f
	}
	V = j<<3 + 20
S:
	s = V
	e = aQ
	t = aO&16384 | 8
	H = aP
	goto D
f:
	V = 40
	goto S
E:
	m.StepsLeft = b - 1
	aS = Fn4463(m, H, t, s)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		v = s
		w = e
		x = t
		y = 0
		goto b
	}
	f = aS
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = e
	l = base.B2i32(e == 0)
	goto H
I:
	if l != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn4467(m, f, e)
	a = m.M
	b = m.StepsLeft
	X = 1
	aX = m.G1
	if aX == X {
		v = f
		w = e
		x = l
		y = X
		goto b
	}
	goto d
L:
	Y = f + 16
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	I = Y
	goto M
N:
	m.StepsLeft = b - 1
	a0 = Fn4746(m, f, g)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		v = f
		w = I
		x = l
		y = 2
		goto b
	}
	u = a0
	goto O
P:
	m.StepsLeft = b - 1
	Fn8509(m, u, g)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		v = f
		w = u
		x = l
		y = 3
		goto b
	}
	goto Q
R:
	Z = u
	goto e
o:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if J&32768 == 0 {
		goto T
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aa = bg
U:
	o = base.B2i32(aa == 0)
	p = J
	goto p
T:
	aa = int32(uint32(J)>>16) & 15
	goto U
q:
	ab = bh
	goto r
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(h == 1) != 0 {
		goto V
	}
W:
	bk = m.G1
	if bk == 0 {
		goto X
	}
	z = o
Y:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 2) != 0 {
		goto Z
	}
aa:
	bo = m.G1
	if bo == 0 {
		goto ab
	}
	ad = z
	goto t
V:
	m.StepsLeft = b - 1
	Fn4734(m, c, 2764, c)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bj = m.G1
	if bj == ac {
		A = o
		B = c
		C = p
		D = ac
		goto a
	}
	goto W
X:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl&-33521664 != 32768 {
		goto c
	}
	z = c + 16
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn7491(m, z)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		A = z
		B = c
		C = p
		D = 2
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b
	return c
u:
	m.StepsLeft = b - 1
	br = Fn4792(m, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		A = ad
		B = c
		C = p
		D = 3
		goto a
	}
	goto c
v:
	m.StepsLeft = b
	return c
}
func Fn4889(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, bw, bx, by, bz, bA, Y, bB, bC, bD, aD, Z, B, bE, bF, bG int32
	var bH, bI, bJ, bK, h, bL, bM, C, i, D, bN, aE, aa, bO, bP, bQ int32
	var bR, bS, aF, bT, bU, E, aG, bV, bW, bX, bY, bZ, b0, b1, aH, b2 int32
	var aI, e, aJ, b3, b4, b5, aK, b6, b7, ab, b8, aL, b9, ca, cb, cc int32
	var cd, ce, cf, aM, cg, ch, ci, aN, cj, aO, ck, cl, F, cm, G, cn int32
	var co, cp, cq, cr, l, cs, ct, cu, cv, cw, c, j, ac, aP, ad, cx int32
	var cy, cz, cA, cB, cC, cD, n, cE, cF, aQ, d, cG, aR, cH, cI, k int32
	var cJ, cK, o, cL, cM, aS, cN, cO, aT, cP, ae, af, cQ, cR, aU, cS int32
	var ag, cT, ah, p, cU, cV, cW, H, I, cX, cY, cZ, aV, ai, aW, c0 int32
	var c1, aj, c2, c3, c4, J, K, L, N, O, c5, c6, c7, c8, c9, da int32
	var q, db, dc, dd, aX, aY, de, r, df, dg, P, dh, aZ, di, s, dj int32
	var dk, dl, dm, dn, do, dp, f, dq, dr, ds, dt, du, dv, dw, dx, a0 int32
	var dy, dz, a1, ak, dA, al, a2, am, an, dB, a3, dC, a4, t, dD, dE int32
	var dF, dG, dH, a5, dI, dJ, dK, dL, dM, ao, dN, ap, dO, u, dP, Q int32
	var dQ, v, dR, dS, dT, dU, dV, R, dW, dX, dY, dZ, S, a6, a7, a8 int32
	var d0, d1, d2, d3, d4, d5, d6, a9, d7, d8, aq, ba, bb, bc, bd, be int32
	var d9, T, ea, bf, U, bg, V, eb, bh, ec, bi, bj, bk, bl, bm, ed int32
	var ar, as, ee, bn, ef, eg, eh, ei, ej, ek, el, em, W, en, eo, ep int32
	var eq, er, w, es, et, eu, ev, ew, ex, ey, g, ez, eA, eB, eC, eD int32
	var eE, eF, eG, bo, eH, eI, bp, at, eJ, au, bq, av, aw, eK, br, eL int32
	var bs, x, eM, eN, eO, eP, eQ, bt, eR, eS, eT, eU, eV, ax, eW, ay int32
	var eX, eY, X, eZ, e0, az, e1, bu, e2, aA, e3, bv, y, z, A, e4 int32
	var e5, e6, e7, e8, e9, aB, fa, fb, fc int32
	aC = 0
	bw = m.G1
	if bw == 2 {
		goto p
	}
	aD = l0
	Z = l1
	B = aC
q:
	bE = m.G1
	if bE == 2 {
		goto r
	}
	h = aC
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
	i = aD
	D = Z
u:
	bN = m.G1
	aE = 0
	if base.B2i32(bN == aE)|base.B2i32(h == aE) != 0 {
		goto v
	}
	aO = D
w:
	ck = m.G1
	if ck == 0 {
		goto x
	}
	F = aO
y:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	r = F
A:
	df = m.G1
	if df == 0 {
		goto B
	}
	P = B
C:
	dh = m.G1
	if P != 0 {
		goto D
	}
	aZ = 1
E:
	if aZ != 0 {
		goto F
	}
	u = r
G:
	dP = m.G1
	if dP != 0 {
		goto H
	}
	Q = i + 12
I:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
K:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(h == 4) != 0 {
		goto L
	}
	ay = u
M:
	eX = m.G1
	if eX == 0 {
		goto N
	}
O:
	aA = ay
g:
	e3 = m.G1
	if e3 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 12
	bA = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aD = bB
	Z = bD
	B = bC
	goto q
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = A
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = i
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = z
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 12
	m.StepsLeft = b
	return 0
r:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	h = bK
	goto s
t:
	bM = m.G0
	C = bM - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Z
	i = C
	D = C + 8
	goto u
v:
	aa = 0
	bO = m.G1
	if bO == 2 {
		goto Q
	}
	E = D
	aG = aa
R:
	bV = m.G1
	if bV == 2 {
		goto S
	}
	aH = aa
T:
	b2 = m.G1
	if b2 == 0 {
		goto U
	}
	e = aG
	aJ = aa
V:
	b3 = m.G1
	if b3 == 0 {
		goto W
	}
X:
	b5 = m.G1
	aK = 0
	if base.B2i32(b5 == aK)|base.B2i32(aH == aK) != 0 {
		goto Y
	}
	ab = e
Z:
	b8 = m.G1
	if b8 == 0 {
		goto aa
	}
ab:
	aL = ab
ac:
	b9 = m.G1
	if b9 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cj = m.G1
	if cj == 1 {
		y = D
		z = B
		A = 0
		goto a
	}
	aO = aN
	goto w
Q:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 8
	bS = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	bU = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	E = bT
	aG = bU
	goto R
ae:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = E
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = e
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 8
	aN = 0
	goto h
S:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aH = b1
	goto T
U:
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	e = aI
	aJ = base.B2i32(aI == 0)
	goto V
W:
	if aJ != 0 {
		goto i
	}
	if e&3 != 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b4&31 == 5 {
		aL = e
		goto ac
	}
i:
	goto X
Y:
	m.StepsLeft = b - 1
	b6 = Fn6094(m, e, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto ae
	}
	ab = b6
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	goto ab
ad:
	aN = aL
	goto h
x:
	cl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	F = cl
	goto y
z:
	G = 0
	cn = m.G1
	if cn == 2 {
		goto af
	}
	c = F
	j = 16878833
	ac = G
	aP = G
	ad = G
ag:
	cx = m.G1
	if cx == 2 {
		goto ah
	}
	n = G
ai:
	cE = m.G1
	if cE == 0 {
		goto aj
	}
	d = aP
ak:
	cG = m.G1
	aR = 0
	if base.B2i32(cG == aR)|base.B2i32(n == aR) != 0 {
		goto al
	}
	k = ac
am:
	cJ = m.G1
	if cJ == 0 {
		goto an
	}
	o = ad
ao:
	cL = m.G1
	if cL == 0 {
		goto ap
	}
	af = k
aq:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(n == 1) != 0 {
		goto ar
	}
	ag = c
as:
	cT = m.G1
	if cT == 0 {
		goto at
	}
	ah = ag
	p = af
j:
	cU = m.G1
	if cU == 0 {
		goto au
	}
	H = ah
	I = j
av:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(n == 2) != 0 {
		goto aw
	}
ax:
	cZ = m.G1
	if cZ == 0 {
		goto ay
	}
	aV = H
	ai = I
	aW = p
az:
	c0 = m.G1
	if c0 == 0 {
		goto aA
	}
	aj = aV
aB:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(n == 3) != 0 {
		goto aC
	}
aD:
	c4 = m.G1
	if c4 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aY = 1
	de = m.G1
	if de == aY {
		y = F
		z = B
		A = aY
		goto a
	}
	r = aX
	goto A
af:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 20
	cr = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = cs
	j = cw
	ac = ct
	aP = cu
	ad = cv
	goto ag
b:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = O
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = N
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	aX = 0
	goto k
ah:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	n = cD
	goto ai
aj:
	cF = m.G0
	aQ = cF - 32
	m.G0 = aQ
	d = aQ
	goto ak
al:
	m.StepsLeft = b - 1
	cH = Fn3570(m, c)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		J = c
		K = j
		L = ac
		N = ad
		O = 0
		goto b
	}
	k = cH
	goto am
an:
	cK = *(*int32)(unsafe.Add(a, uint32(k+12)))
	o = base.B2i32(cK != 1)
	goto ao
ap:
	if o != 0 {
		ah = c
		p = k
		goto j
	}
	m.StepsLeft = b - 1
	cM = Fn3565(m, k)
	a = m.M
	b = m.StepsLeft
	if cM != 0 {
		ah = c
		p = k
		goto j
	}
	aS = c + 16
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cN&32 != 0 {
		goto aF
	}
	aT = aS
aG:
	cP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	ae = Fn9830(m, aT, 0, cP)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		aV = c
		ai = j
		aW = ae
		goto az
	}
	af = ae
	goto aq
aF:
	cO = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cO
	goto aG
ar:
	m.StepsLeft = b - 1
	cR = Fn7617(m, c)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cS = m.G1
	if cS == aU {
		J = c
		K = j
		L = af
		N = o
		O = aU
		goto b
	}
	ag = cR
	goto as
at:
	m.G0 = d + 32
	aX = ag
	goto k
au:
	cV = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cV
	cW = *(*int32)(unsafe.Add(a, _consts[8]))
	H = cW
	I = d + 16
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16816955, I)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		J = H
		K = I
		L = p
		N = o
		O = 2
		goto b
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	c1 = *(*int32)(unsafe.Add(a, _consts[8]))
	aj = c1
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3993(m, aj, 16868106, d)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		J = aj
		K = ai
		L = aW
		N = o
		O = 3
		goto b
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dg = *(*int32)(unsafe.Add(a, _consts[43]))
	P = base.B2i32(dg == 0)
	goto C
D:
	aZ = dh
	goto E
F:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 2) != 0 {
		goto aH
	}
	ap = r
aI:
	dO = m.G1
	if dO == 0 {
		aA = ap
		goto g
	}
	u = ap
	goto G
aH:
	s = 0
	dj = m.G1
	if dj == 2 {
		goto aJ
	}
	f = r
aK:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto aL
	}
	a0 = s
aM:
	if base.B2i32(dq == 0)|base.B2i32(a0 == 0) != 0 {
		goto aN
	}
aO:
	dz = m.G1
	if dz == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dN = m.G1
	if dN == 1 {
		y = r
		z = P
		A = 2
		goto a
	}
	ap = ao
	goto aI
aJ:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	f = dp
	goto aK
aQ:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + a5
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = f
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + a5
	ao = 0
	goto e
aL:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	a0 = dx
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn9730(m)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aQ
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	a1 = Fn9834(m, f, 61)
	a = m.M
	b = m.StepsLeft
	if f == a1 {
		goto aR
	}
	ak = a1 - f
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(ak+f))))
	if dA != 0 {
		t = s
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[53]))
	if al == 0 {
		t = s
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a2 == 0 {
		t = s
		goto c
	}
	am = a2
	an = al + 4
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dB = Fn9842(m, f, am, ak)
	a = m.M
	b = m.StepsLeft
	if dB == 0 {
		goto aT
	}
aU:
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if a4 != 0 {
		am = a4
		an = an + 4
		goto aS
	}
	t = s
c:
	ao = t
	goto e
aR:
	ao = 0
	goto e
aV:
	t = a3 + 1
	goto c
aT:
	a3 = am + ak
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if dC == 61 {
		goto aV
	}
	goto aU
H:
	Q = P
	goto I
J:
	v = 0
	dR = m.G1
	if dR == 2 {
		goto aW
	}
	S = Q
	a6 = v
	a7 = v
	a8 = v
aX:
	d0 = m.G1
	if d0 == 2 {
		goto aY
	}
	a9 = v
aZ:
	d7 = m.G1
	if d7 == 0 {
		goto a0
	}
	bf = v
	U = a6
	bg = a7
	V = a8
a1:
	eb = m.G1
	if eb == 0 {
		goto a2
	}
	as = bg
a3:
	ee = m.G1
	bn = 0
	if base.B2i32(ee == bn)|base.B2i32(a9 == bn) != 0 {
		goto a4
	}
l:
	eg = m.G1
	if eg == 0 {
		goto a5
	}
m:
	eq = m.G1
	if eq == 1 {
		y = u
		z = Q
		A = 3
		goto a
	}
	goto K
aW:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(R)))
	dX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = dW
	a6 = dZ
	a7 = dX
	a8 = dY
	goto aX
a6:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(W))) = S
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	goto m
aY:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	a9 = d6
	goto aZ
a0:
	d8 = m.G0
	aq = d8 - 16
	m.G0 = aq
	ba = *(*int32)(unsafe.Add(a, _consts[54]))
	bb = *(*int32)(unsafe.Add(a, _consts[43]))
	if bb != 0 {
		T = bb
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bc
	bd = 0
	be = *(*int32)(unsafe.Add(a, uint32(bc+28)))
	if be == bd {
		T = bd
		goto n
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(be+12)))
	T = d9
n:
	ea = *(*int32)(unsafe.Add(a, uint32(ba+44)))
	bf = base.B2i32(T != ea)
	U = aq
	bg = T
	V = ba
	goto a1
a2:
	if bf == 0 {
		goto a7
	}
	bj = *(*int32)(unsafe.Add(a, _consts[43]))
	if bj != 0 {
		ar = bj
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bk
	bl = 0
	bm = *(*int32)(unsafe.Add(a, uint32(bk+28)))
	if bm == bl {
		ar = bl
		goto o
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	ar = ed
o:
	as = ar
	goto a3
a7:
	bh = V + 48
	ec = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = ec + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	*(*int32)(unsafe.Add(a, uint32(S))) = bi
	goto l
a4:
	m.StepsLeft = b - 1
	Fn9086(m, as, V, S)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto a6
	}
	goto l
a5:
	m.G0 = U + 16
	goto m
L:
	w = 0
	es = m.G1
	if es == 2 {
		goto a8
	}
	g = u
a9:
	ez = m.G1
	eA = m.G1
	if eA == 2 {
		goto ba
	}
	bo = w
bb:
	if base.B2i32(ez == 0)|base.B2i32(bo == 0) != 0 {
		goto bc
	}
bd:
	eI = m.G1
	if eI == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eW = m.G1
	if eW == 1 {
		y = u
		z = Q
		A = 4
		goto a
	}
	ay = ax
	goto M
a8:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	g = ey
	goto a9
bf:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + bt
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = g
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + bt
	ax = 0
	goto f
ba:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bo = eG
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn9730(m)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto bf
	}
	goto bd
be:
	m.StepsLeft = b - 1
	bp = Fn9834(m, g, 61)
	a = m.M
	b = m.StepsLeft
	if g == bp {
		goto bg
	}
	at = bp - g
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(at+g))))
	if eJ != 0 {
		x = w
		goto d
	}
	au = *(*int32)(unsafe.Add(a, _consts[53]))
	if au == 0 {
		x = w
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	if bq == 0 {
		x = w
		goto d
	}
	av = bq
	aw = au + 4
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eK = Fn9842(m, g, av, at)
	a = m.M
	b = m.StepsLeft
	if eK == 0 {
		goto bi
	}
bj:
	bs = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bs != 0 {
		av = bs
		aw = aw + 4
		goto bh
	}
	x = w
d:
	ax = x
	goto f
bg:
	ax = 0
	goto f
bk:
	x = br + 1
	goto d
bi:
	br = av + at
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if eL == 61 {
		goto bk
	}
	goto bj
N:
	eY = *(*int32)(unsafe.Add(a, _consts[43]))
	if eY != 0 {
		aA = ay
		goto g
	}
	X = *(*int32)(unsafe.Add(a, _consts[54]))
	eZ = *(*int32)(unsafe.Add(a, uint32(X+184)))
	e0 = *(*int32)(unsafe.Add(a, uint32(X+44)))
	if eZ == e0 {
	}
	az = X + 48
	e1 = *(*int32)(unsafe.Add(a, uint32(az)))
	bu = e1 - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = bu
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bu
	e2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if e2 == 0 {
		goto bl
	}
bm:
	goto O
bl:
	*(*int32)(unsafe.Add(a, uint32(X+44))) = 0
	goto bm
P:
	m.G0 = i + 16
	if aA != 0 {
		goto bn
	}
	bv = 0
bo:
	m.StepsLeft = b
	return bv
bn:
	bv = 6
	goto bo
}
func Fn4940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, G, H, I, J, K, c, L, N, O, P, Q, R, h, i, d int32
	var y, z, A, S, T, U, V, W, X, Y, j, Z, aa, p, ab, k int32
	var l, q, ac, B, ad, ae, r, af, s, ag, ah, ai, f, n, aj, C int32
	var ak, al, D, am, t, an, o, ao, ap, aq, E, ar, as, F, u, at int32
	var v, w, x, au, av, aw, ax, ay, az, e, aA, aB, aC int32
	g = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	h = l0
	i = l1
	d = l2
	y = g
	z = g
	A = g
e:
	S = m.G1
	if S == 2 {
		goto f
	}
	j = g
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
	k = y
	l = z
	q = A
i:
	ac = m.G1
	B = 0
	if base.B2i32(ac == B)|base.B2i32(j == B) != 0 {
		goto j
	}
	r = h
k:
	af = m.G1
	if af != 0 {
		goto l
	}
	s = base.B2i32(r == 0)
m:
	ag = m.G1
	if ag == 0 {
		goto n
	}
	f = s
	n = k
o:
	aj = m.G1
	if n != 0 {
		goto p
	}
	C = 1
q:
	if C != 0 {
		goto r
	}
	o = f
s:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
	E = o
u:
	ar = m.G1
	if ar == 0 {
		goto v
	}
a:
	as = m.G1
	if as != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	F = 1
x:
	u = F
c:
	at = m.G1
	if at == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 24
	K = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = L
	i = R
	d = N
	y = O
	z = P
	A = Q
	goto e
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = x
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 24
	m.StepsLeft = b
	return 0
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	j = Y
	goto g
h:
	aa = m.G0
	p = aa - 16
	m.G0 = p
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	k = ab
	l = p
	q = p + 12
	goto i
j:
	m.StepsLeft = b - 1
	ad = Fn4759(m, k, h, q)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		v = h
		w = k
		x = 0
		goto b
	}
	r = ad
	goto k
l:
	s = r
	goto m
n:
	if s != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	f = ai
	n = base.B2i32(ah == 0)
	goto o
p:
	C = aj
	goto q
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	t = f
A:
	an = m.G1
	if an == 0 {
		goto B
	}
	o = t
	goto s
z:
	m.StepsLeft = b - 1
	al = Fn3138(m, i, f)
	a = m.M
	b = m.StepsLeft
	D = 1
	am = m.G1
	if am == D {
		v = f
		w = n
		x = D
		goto b
	}
	t = al
	goto A
B:
	if t == 0 {
		goto a
	}
	u = 0
	goto c
t:
	m.StepsLeft = b - 1
	ap = Fn3123(m, i, o)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		v = o
		w = n
		x = 2
		goto b
	}
	E = ap
	goto u
v:
	if E == 0 {
		goto a
	}
	u = 0
	goto c
w:
	F = d
	goto x
y:
	m.G0 = l + 16
	m.StepsLeft = b
	return u
}
func Fn4944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, G, H, I, J, K, i, L, N, O, P, d, p, e, z, Q int32
	var R, S, T, U, V, W, j, X, Y, c, q, Z, A, f, k, g int32
	var aa, B, ab, ac, C, ad, D, l, h, ae, r, s, af, E, ag, t int32
	var ah, F, u, n, ai, aj, ak, al, v, w, x, am, an, ao, ap, aq int32
	var ar, o, as, at, au int32
	y = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	d = l0
	p = l1
	e = l2
	z = y
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	j = y
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	f = p
	k = e
	g = z
i:
	aa = m.G1
	B = 0
	if base.B2i32(aa == B)|base.B2i32(j == B) != 0 {
		goto j
	}
	C = d
k:
	ad = m.G1
	if ad == 0 {
		goto l
	}
	l = C
	h = k
m:
	ae = m.G1
	if ae == 0 {
		goto n
	}
	s = l
o:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
q:
	t = s
c:
	ah = m.G1
	if ah == 0 {
		goto r
	}
	u = t
	n = h
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
u:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
a:
	al = m.G1
	if al == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = L
	p = P
	e = N
	z = O
	goto e
b:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = x
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 16
	m.StepsLeft = b
	return 0
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	j = W
	goto g
h:
	Y = m.G0
	c = Y - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(e+4))) = p
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if 33554431 < uint32(Z) {
		goto x
	}
	A = 2783
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	f = q
	k = c + 12
	g = c
	goto i
x:
	A = 2782
	goto y
j:
	m.StepsLeft = b - 1
	ab = Fn4749(m, f, d, 2627, k)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		v = d
		w = k
		x = 0
		goto b
	}
	C = ab
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(g)+24))
	l = base.B2i32(D == 0)
	h = D
	goto m
n:
	if l != 0 {
		t = l
		goto c
	}
	r = h & 3
	if r != 0 {
		t = r
		goto c
	}
	s = r
	goto o
p:
	m.StepsLeft = b - 1
	Fn4467(m, f, h)
	a = m.M
	b = m.StepsLeft
	E = 1
	ag = m.G1
	if ag == E {
		v = s
		w = h
		x = E
		goto b
	}
	goto q
r:
	F = *(*int32)(unsafe.Add(a, uint32(g)+28))
	u = base.B2i32(F == 0)
	n = F
	goto s
t:
	if u != 0 {
		goto a
	}
	if n&3 != 0 {
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn4467(m, f, n)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		v = u
		w = n
		x = 2
		goto b
	}
	goto a
w:
	m.G0 = g + 32
	m.StepsLeft = b
	return 0
}
func Fn4975(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aj, ak, al, am, an, l, ao, ap, aq, ar, O, c, f, g, as int32
	var at, au, av, aw, ax, ay, n, az, e, aA, aB, P, Q, x, h, i int32
	var aC, o, y, z, aD, R, aE, aF, S, aG, T, aH, U, V, aI, A int32
	var W, X, Y, B, p, aJ, C, aK, aL, aM, aN, aO, D, aP, aQ, aR int32
	var j, Z, aa, aS, aT, aU, aV, aW, aX, aY, ab, aZ, ac, a0, q, r int32
	var a1, ad, E, a2, a3, d, a4, F, ae, a5, af, ag, a6, a7, a8, a9 int32
	var ba, bb, G, bc, bd, be, ah, ai, bf, H, bg, s, k, t, u, bh int32
	var bi, bj, I, J, K, L, N, bk, bl, bm, bn, bo, bp, v, bq, br int32
	var bs int32
	w = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	O = l0
	c = l1
	f = w
	g = w
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	n = w
g:
	az = m.G1
	if az != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	x = e
	h = f
	i = g
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	z = x
m:
	aD = m.G1
	R = 0
	if base.B2i32(aD == R)|base.B2i32(n == R) != 0 {
		goto n
	}
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	S = z
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	B = S
	p = c
s:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	H = B
u:
	bg = m.G1
	if bg == 0 {
		goto v
	}
	s = H
	k = p
	t = h
	u = i
a:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	bj = m.G1
	if bj == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = ao
	c = ar
	f = ap
	g = aq
	goto e
b:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = N
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
	m.StepsLeft = b
	return 0
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	n = ay
	goto g
h:
	e = O
	goto i
j:
	if e != 0 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	if c&3 != 0 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&31 != 12 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	x = Q
	h = P
	i = Q
	goto k
l:
	o = x
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17968780 {
		S = o
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if y != 0 {
		o = y
		goto z
	}
	z = y
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, i, 17968780)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		I = z
		J = c
		K = h
		L = i
		N = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	T = c + 20
	if h&1 != 0 {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aH
B:
	V = 4
	aI = *(*int32)(unsafe.Add(a, uint32(U+V)))
	A = *(*int32)(unsafe.Add(a, uint32(aI+V)))
	W = 0
	X = base.B2i32(A+1073741824 < W)
	if X == W {
		goto C
	}
	B = X
	p = A
	goto s
A:
	U = T
	goto B
C:
	Y = 1
	m.StepsLeft = b
	return A<<(uint(Y)%32) | Y
t:
	C = 0
	aK = m.G1
	if aK == 2 {
		goto D
	}
	j = p
	Z = C
	aa = C
E:
	aS = m.G1
	if aS == 2 {
		goto F
	}
	ab = C
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	q = Z
	r = aa
I:
	a1 = m.G1
	ad = 0
	if base.B2i32(a1 == ad)|base.B2i32(ab == ad) != 0 {
		goto J
	}
	d = q
K:
	a4 = m.G1
	if a4 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = 1
	bf = m.G1
	if bf == ai {
		I = B
		J = p
		K = h
		L = i
		N = ai
		goto b
	}
	H = ah
	goto u
D:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	j = aP
	Z = aQ
	aa = aR
	goto E
M:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	ah = 0
	goto c
F:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	ab = aY
	goto G
H:
	ac = j >> 31
	a0 = *(*int32)(unsafe.Add(a, _consts[7]))
	q = a0
	r = ac ^ j - ac
	goto I
J:
	E = 1
	m.StepsLeft = b - 1
	a2 = Fn3252(m, q, E, E)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == E {
		goto M
	}
	d = a2
	goto K
L:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&16384 != 0 {
		goto N
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = r
	af = F
	ag = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ag
	if j < 0 {
		goto P
	}
Q:
	ah = d
	goto c
N:
	ae = F&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	af = ae
	ag = r
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = af & -8193
	goto Q
v:
	m.StepsLeft = b
	return H
w:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16885251)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		I = s
		J = k
		K = t
		L = u
		N = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4976(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ai, aj, ak, al, am, l, an, ao, ap, aq, O, c, f, g, ar int32
	var as, at, au, av, aw, ax, n, ay, e, az, aA, P, Q, x, h, i int32
	var aB, o, y, z, aC, R, aD, aE, S, aF, T, aG, U, aH, A, V int32
	var W, X, B, p, aI, C, aJ, aK, aL, aM, aN, D, aO, aP, aQ, j int32
	var Y, Z, aR, aS, aT, aU, aV, aW, aX, aa, aY, ab, aZ, q, r, a0 int32
	var ac, E, a1, a2, d, a3, F, ad, a4, ae, af, a5, a6, a7, a8, a9 int32
	var ba, G, bb, bc, bd, ag, ah, be, H, bf, s, k, t, u, bg, bh int32
	var bi, I, J, K, L, N, bj, bk, bl, bm, bn, bo, v, bp, bq, br int32
	w = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	O = l0
	c = l1
	f = w
	g = w
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	n = w
g:
	ay = m.G1
	if ay != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	x = e
	h = f
	i = g
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	z = x
m:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(n == R) != 0 {
		goto n
	}
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	S = z
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	B = S
	p = c
s:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	H = B
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	s = H
	k = p
	t = h
	u = i
a:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	bi = m.G1
	if bi == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = an
	c = aq
	f = ao
	g = ap
	goto e
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = N
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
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
	n = ax
	goto g
h:
	e = O
	goto i
j:
	if e != 0 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	if c&3 != 0 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 12 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	x = Q
	h = P
	i = Q
	goto k
l:
	o = x
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17968780 {
		S = o
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if y != 0 {
		o = y
		goto z
	}
	z = y
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, i, 17968780)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		I = z
		J = c
		K = h
		L = i
		N = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	T = c + 20
	if h&1 != 0 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aG
B:
	aH = *(*int32)(unsafe.Add(a, uint32(U+4)))
	A = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	V = 0
	W = base.B2i32(A+1073741824 < V)
	if W == V {
		goto C
	}
	B = W
	p = A
	goto s
A:
	U = T
	goto B
C:
	X = 1
	m.StepsLeft = b
	return A<<(uint(X)%32) | X
t:
	C = 0
	aJ = m.G1
	if aJ == 2 {
		goto D
	}
	j = p
	Y = C
	Z = C
E:
	aR = m.G1
	if aR == 2 {
		goto F
	}
	aa = C
G:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	q = Y
	r = Z
I:
	a0 = m.G1
	ac = 0
	if base.B2i32(a0 == ac)|base.B2i32(aa == ac) != 0 {
		goto J
	}
	d = q
K:
	a3 = m.G1
	if a3 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	be = m.G1
	if be == ah {
		I = B
		J = p
		K = h
		L = i
		N = ah
		goto b
	}
	H = ag
	goto u
D:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	j = aO
	Y = aP
	Z = aQ
	goto E
M:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 12
	ag = 0
	goto c
F:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aa = aX
	goto G
H:
	ab = j >> 31
	aZ = *(*int32)(unsafe.Add(a, _consts[7]))
	q = aZ
	r = ab ^ j - ab
	goto I
J:
	E = 1
	m.StepsLeft = b - 1
	a1 = Fn3252(m, q, E, E)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == E {
		goto M
	}
	d = a1
	goto K
L:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&16384 != 0 {
		goto N
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = r
	ae = F
	af = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	if j < 0 {
		goto P
	}
Q:
	ag = d
	goto c
N:
	ad = F&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	ae = ad
	af = r
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae & -8193
	goto Q
v:
	m.StepsLeft = b
	return H
w:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16885251)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		I = s
		J = k
		K = t
		L = u
		N = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4977(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ai, aj, ak, al, am, l, an, ao, ap, aq, O, c, f, g, ar int32
	var as, at, au, av, aw, ax, n, ay, e, az, aA, P, Q, x, h, i int32
	var aB, o, y, z, aC, R, aD, aE, S, aF, T, aG, U, aH, A, V int32
	var W, X, B, p, aI, C, aJ, aK, aL, aM, aN, D, aO, aP, aQ, j int32
	var Y, Z, aR, aS, aT, aU, aV, aW, aX, aa, aY, ab, aZ, q, r, a0 int32
	var ac, E, a1, a2, d, a3, F, ad, a4, ae, af, a5, a6, a7, a8, a9 int32
	var ba, G, bb, bc, bd, ag, ah, be, H, bf, s, k, t, u, bg, bh int32
	var bi, I, J, K, L, N, bj, bk, bl, bm, bn, bo, v, bp, bq, br int32
	w = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	O = l0
	c = l1
	f = w
	g = w
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	n = w
g:
	ay = m.G1
	if ay != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	x = e
	h = f
	i = g
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	z = x
m:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(n == R) != 0 {
		goto n
	}
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	S = z
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	B = S
	p = c
s:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	H = B
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	s = H
	k = p
	t = h
	u = i
a:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	bi = m.G1
	if bi == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = an
	c = aq
	f = ao
	g = ap
	goto e
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = N
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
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
	n = ax
	goto g
h:
	e = O
	goto i
j:
	if e != 0 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	if c&3 != 0 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 12 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	x = Q
	h = P
	i = Q
	goto k
l:
	o = x
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17968780 {
		S = o
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if y != 0 {
		o = y
		goto z
	}
	z = y
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, i, 17968780)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		I = z
		J = c
		K = h
		L = i
		N = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	T = c + 20
	if h&1 != 0 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aG
B:
	aH = *(*int32)(unsafe.Add(a, uint32(U+4)))
	A = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	V = 0
	W = base.B2i32(A+1073741824 < V)
	if W == V {
		goto C
	}
	B = W
	p = A
	goto s
A:
	U = T
	goto B
C:
	X = 1
	m.StepsLeft = b
	return A<<(uint(X)%32) | X
t:
	C = 0
	aJ = m.G1
	if aJ == 2 {
		goto D
	}
	j = p
	Y = C
	Z = C
E:
	aR = m.G1
	if aR == 2 {
		goto F
	}
	aa = C
G:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	q = Y
	r = Z
I:
	a0 = m.G1
	ac = 0
	if base.B2i32(a0 == ac)|base.B2i32(aa == ac) != 0 {
		goto J
	}
	d = q
K:
	a3 = m.G1
	if a3 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	be = m.G1
	if be == ah {
		I = B
		J = p
		K = h
		L = i
		N = ah
		goto b
	}
	H = ag
	goto u
D:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	j = aO
	Y = aP
	Z = aQ
	goto E
M:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 12
	ag = 0
	goto c
F:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aa = aX
	goto G
H:
	ab = j >> 31
	aZ = *(*int32)(unsafe.Add(a, _consts[7]))
	q = aZ
	r = ab ^ j - ab
	goto I
J:
	E = 1
	m.StepsLeft = b - 1
	a1 = Fn3252(m, q, E, E)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == E {
		goto M
	}
	d = a1
	goto K
L:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&16384 != 0 {
		goto N
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = r
	ae = F
	af = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	if j < 0 {
		goto P
	}
Q:
	ag = d
	goto c
N:
	ad = F&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	ae = ad
	af = r
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae & -8193
	goto Q
v:
	m.StepsLeft = b
	return H
w:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16885251)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		I = s
		J = k
		K = t
		L = u
		N = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4978(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ai, aj, ak, al, am, l, an, ao, ap, aq, O, c, f, g, ar int32
	var as, at, au, av, aw, ax, n, ay, e, az, aA, P, Q, x, h, i int32
	var aB, o, y, z, aC, R, aD, aE, S, aF, T, aG, U, aH, A, V int32
	var W, X, B, p, aI, C, aJ, aK, aL, aM, aN, D, aO, aP, aQ, j int32
	var Y, Z, aR, aS, aT, aU, aV, aW, aX, aa, aY, ab, aZ, q, r, a0 int32
	var ac, E, a1, a2, d, a3, F, ad, a4, ae, af, a5, a6, a7, a8, a9 int32
	var ba, G, bb, bc, bd, ag, ah, be, H, bf, s, k, t, u, bg, bh int32
	var bi, I, J, K, L, N, bj, bk, bl, bm, bn, bo, v, bp, bq, br int32
	w = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	O = l0
	c = l1
	f = w
	g = w
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	n = w
g:
	ay = m.G1
	if ay != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	x = e
	h = f
	i = g
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	z = x
m:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(n == R) != 0 {
		goto n
	}
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	S = z
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	B = S
	p = c
s:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	H = B
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	s = H
	k = p
	t = h
	u = i
a:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	bi = m.G1
	if bi == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = an
	c = aq
	f = ao
	g = ap
	goto e
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = N
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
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
	n = ax
	goto g
h:
	e = O
	goto i
j:
	if e != 0 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	if c&3 != 0 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 12 {
		s = e
		k = c
		t = f
		u = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	x = Q
	h = P
	i = Q
	goto k
l:
	o = x
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17968780 {
		S = o
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if y != 0 {
		o = y
		goto z
	}
	z = y
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, i, 17968780)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		I = z
		J = c
		K = h
		L = i
		N = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	T = c + 20
	if h&1 != 0 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aG
B:
	aH = *(*int32)(unsafe.Add(a, uint32(U+4)))
	A = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	V = 0
	W = base.B2i32(A+1073741824 < V)
	if W == V {
		goto C
	}
	B = W
	p = A
	goto s
A:
	U = T
	goto B
C:
	X = 1
	m.StepsLeft = b
	return A<<(uint(X)%32) | X
t:
	C = 0
	aJ = m.G1
	if aJ == 2 {
		goto D
	}
	j = p
	Y = C
	Z = C
E:
	aR = m.G1
	if aR == 2 {
		goto F
	}
	aa = C
G:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	q = Y
	r = Z
I:
	a0 = m.G1
	ac = 0
	if base.B2i32(a0 == ac)|base.B2i32(aa == ac) != 0 {
		goto J
	}
	d = q
K:
	a3 = m.G1
	if a3 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	be = m.G1
	if be == ah {
		I = B
		J = p
		K = h
		L = i
		N = ah
		goto b
	}
	H = ag
	goto u
D:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	j = aO
	Y = aP
	Z = aQ
	goto E
M:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 12
	ag = 0
	goto c
F:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aa = aX
	goto G
H:
	ab = j >> 31
	aZ = *(*int32)(unsafe.Add(a, _consts[7]))
	q = aZ
	r = ab ^ j - ab
	goto I
J:
	E = 1
	m.StepsLeft = b - 1
	a1 = Fn3252(m, q, E, E)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == E {
		goto M
	}
	d = a1
	goto K
L:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&16384 != 0 {
		goto N
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = r
	ae = F
	af = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	if j < 0 {
		goto P
	}
Q:
	ag = d
	goto c
N:
	ad = F&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	ae = ad
	af = r
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae & -8193
	goto Q
v:
	m.StepsLeft = b
	return H
w:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16885251)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		I = s
		J = k
		K = t
		L = u
		N = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ap, aq, ar, as, at, d, au, av, aw, ax, ay, az, c, i, A int32
	var T, B, C, aA, aB, aC, aD, aE, aF, aG, p, aH, q, aI, U, aJ int32
	var aK, V, D, W, aL, aM, j, r, k, aN, aO, X, E, aP, aQ, aR int32
	var aS, aT, Y, aU, aV, e, Z, aW, aX, aY, aZ, a0, a1, a2, F, a3 int32
	var aa, s, ab, a4, t, a5, ac, a6, a7, G, a8, l, ad, a9, ba, H int32
	var bb, bc, ae, bd, af, be, ag, ah, ai, bf, bg, bh, bi, bj, bk, aj int32
	var bl, bm, bn, I, bo, u, bp, ak, f, g, bq, J, br, K, al, bs int32
	var v, L, w, bt, bu, am, bv, N, bw, n, x, y, z, bx, an, ao int32
	var by, bz, O, P, Q, R, S, bA, bB, bC, bD, bE, bF, h, bG, bH int32
	var bI int32
	o = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	c = l0
	i = l1
	A = l2
	T = o
	B = o
	C = o
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	p = o
i:
	aH = m.G1
	if aH != 0 {
		goto j
	}
	q = base.B2i32(c <= 0)
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	j = q
	r = B
	k = C
m:
	aN = m.G1
	if aN|r == 0 {
		goto n
	}
	aO = m.G1
	X = 0
	if base.B2i32(aO == X)|base.B2i32(p == X) != 0 {
		goto o
	}
	u = r
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	f = c
	g = u
d:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	v = f
	L = j
	w = k
s:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
	N = v
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
	n = N
	x = L
	y = g
	z = w
a:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
x:
	bz = m.G1
	if bz == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = au
	i = az
	A = av
	T = aw
	B = ax
	C = ay
	goto g
b:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = S
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = R
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 24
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
	p = aG
	goto i
j:
	q = T
	goto k
l:
	if q != 0 {
		n = c
		x = q
		y = B
		z = C
		goto a
	}
	U = 2
	aJ = *(*int32)(unsafe.Add(a, uint32(c<<(uint(U)%32)+i-4)))
	aK = m.G0
	V = 16
	D = aK - V
	m.G0 = D
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = W
	aL = *(*int32)(unsafe.Add(a, uint32(W+8)))
	m.StepsLeft = b - 1
	aM = Fn8587(m, aL)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + V
	j = aJ
	r = aM
	k = U
	goto m
n:
	f = c
	g = 2
	goto d
o:
	E = 0
	aP = m.G1
	if aP == 2 {
		goto z
	}
	e = j
	Z = E
A:
	aW = m.G1
	if aW == 2 {
		goto B
	}
	F = E
C:
	a3 = m.G1
	if a3 == 0 {
		goto D
	}
	s = Z
	ab = E
E:
	a4 = m.G1
	if a4 == 0 {
		goto F
	}
	t = s
G:
	a5 = m.G1
	ac = 0
	if base.B2i32(a5 == ac)|base.B2i32(F == ac) != 0 {
		goto H
	}
	G = e
I:
	a8 = m.G1
	if a8 == 0 {
		goto J
	}
	l = G
	ad = t
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
	}
	H = ad
M:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(F == 1) != 0 {
		goto N
	}
	af = l
O:
	be = m.G1
	if be == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bo = m.G1
	if bo == 1 {
		O = c
		P = j
		Q = r
		R = k
		S = 0
		goto b
	}
	u = I
	goto p
z:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 8
	aT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	e = aU
	Z = aV
	goto A
e:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ai
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 8
	I = 0
	goto c
B:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	F = a2
	goto C
D:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	s = aa
	ab = aa & 32768
	goto E
F:
	if ab != 0 {
		l = e
		ad = s
		goto K
	}
	t = int32(uint32(s)>>16) & 15
	goto G
H:
	m.StepsLeft = b - 1
	a6 = Fn4745(m, e, t)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		ag = e
		ah = t
		ai = 0
		goto e
	}
	G = a6
	goto I
J:
	I = G
	goto c
L:
	ba = *(*int32)(unsafe.Add(a, uint32(l+28)))
	H = ba
	goto M
N:
	m.StepsLeft = b - 1
	bc = Fn4745(m, l, H)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bd = m.G1
	if bd == ae {
		ag = l
		ah = H
		ai = ae
		goto e
	}
	af = bc
	goto O
P:
	I = af
	goto c
q:
	ak = c - 1
	if ak != 0 {
		f = ak
		g = u
		goto d
	}
	n = 0
	x = j
	y = u
	z = k
	goto a
r:
	J = 1
	if 2 <= uint32(f) {
		goto Q
	}
	K = k
	al = J
R:
	if al != f {
		n = f
		x = J
		y = g
		z = K
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	v = bs
	L = J
	w = K
	goto s
Q:
	br = *(*int32)(unsafe.Add(a, uint32(i+4)))
	K = br
	al = 2
	goto R
t:
	m.StepsLeft = b - 1
	bu = Fn5240(m, A, v, w, g)
	a = m.M
	b = m.StepsLeft
	am = 1
	bv = m.G1
	if bv == am {
		O = v
		P = L
		Q = g
		R = w
		S = am
		goto b
	}
	N = bu
	goto u
v:
	m.StepsLeft = b
	return N
w:
	an = 1
	ao = 2
	m.StepsLeft = b - 1
	Fn8601(m, n, an, ao)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == an {
		O = n
		P = x
		Q = y
		R = z
		S = ao
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5191(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, F, G, H, I, J, j, K, L, N, O, c, f, x, u, P int32
	var Q, R, S, T, U, V, h, W, X, k, y, Y, z, Z, aa, A int32
	var ab, B, C, d, e, ac, v, w, i, ad, D, ae, af, ag, E, ah int32
	var l, n, ai, aj, ak, g, al, am, an, ao, o, p, q, r, ap, aq int32
	var ar, as, at, au, s, av, aw, ax int32
	var ay, az, aA, aB, aC int64
	t = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	f = l1
	x = t
	u = t
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	h = t
f:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto g
	}
	k = base.B2i32(c == f)
h:
	if k != 0 {
		goto i
	}
	y = 1
j:
	if y == 0 {
		goto a
	}
	Y = m.G1
	z = 0
	if base.B2i32(Y == z)|base.B2i32(h == z) != 0 {
		goto k
	}
	A = k
l:
	ab = m.G1
	if ab == 0 {
		goto m
	}
	v = f
	w = A
	i = u
n:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
p:
	af = m.G1
	if af == 0 {
		goto q
	}
	l = v
	n = w
r:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(h == 2) != 0 {
		goto s
	}
	g = l
t:
	al = m.G1
	if al == 0 {
		goto u
	}
v:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(h == 3) != 0 {
		goto w
	}
a:
	ao = m.G1
	if ao == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 16
	J = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = K
	f = O
	x = L
	u = N
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = r
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
	m.StepsLeft = b
	return 0
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	h = V
	goto f
g:
	k = x
	goto h
i:
	y = W
	goto j
k:
	m.StepsLeft = b - 1
	Z = Fn6070(m, c, f)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		o = f
		p = k
		q = u
		r = 0
		goto b
	}
	A = Z
	goto l
m:
	B = 20
	C = c + B
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	e = *(*int32)(unsafe.Add(a, uint32(f+B)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ac
	ay = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aC
	v = e
	w = d
	i = C
	goto n
o:
	m.StepsLeft = b - 1
	Fn4544(m, c)
	a = m.M
	b = m.StepsLeft
	D = 1
	ae = m.G1
	if ae == D {
		o = v
		p = w
		q = i
		r = D
		goto b
	}
	goto p
q:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	E = ag + 16
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	l = ah
	n = E
	goto r
s:
	m.StepsLeft = b - 1
	aj = Fn6067(m, l)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		o = l
		p = n
		q = i
		r = 2
		goto b
	}
	g = aj
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	if g == 0 {
		goto a
	}
	if g&3 != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn4467(m, c, g)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		o = g
		p = n
		q = i
		r = 3
		goto b
	}
	goto a
x:
	m.StepsLeft = b
	return c
}
func Fn5196(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ap, aq, ar, as, at, r, au, av, aw, s, R, h, ax, ay, az int32
	var aA, aB, aC, aD, i, aE, aF, S, c, j, aG, k, aH, aI, aJ, t int32
	var T, aK, U, aL, aM, V, aN, W, u, X, aO, aP, l, n, aQ, Y int32
	var f, aR, aS, aT, aU, aV, d, aW, aX, aY, aZ, a0, a1, a2, a3, v int32
	var w, x, y, z, Z, aa, ab, a4, a5, a6, a7, a8, a9, ba, ac, bb int32
	var bc, A, B, bd, be, ad, o, C, D, E, bf, ae, bg, bh, af, bi int32
	var bj, bk, bl, bm, bn, bo, e, bp, bq, br, ag, bs, F, bt, g, ah int32
	var G, bu, H, ai, aj, ak, I, J, bv, bw, p, bx, al, by, bz, am int32
	var an, ao, bA, bB, K, bC, bD, bE, L, N, O, P, bF, bG, bH, bI int32
	var bJ, bK, Q, bL, bM, bN int32
	q = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	s = l0
	R = q
	h = q
d:
	ax = m.G1
	if ax == 2 {
		goto e
	}
	i = q
f:
	aE = m.G1
	if aE == 0 {
		goto g
	}
	c = s
	j = R
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	k = j
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	l = k
	n = h
l:
	aQ = m.G1
	Y = 0
	if base.B2i32(aQ == Y)|base.B2i32(i == Y) != 0 {
		goto m
	}
	F = c
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	g = F
	ah = l
	G = n
p:
	bu = m.G1
	if bu == 0 {
		goto q
	}
	ak = g
	I = ah
	J = G
r:
	bv = m.G1
	if bv == 0 {
		goto s
	}
	p = ak
t:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	am = p
	an = I
	ao = J
x:
	bA = m.G1
	if bA == 0 {
		goto y
	}
	K = am
z:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 2) != 0 {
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
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	av = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = au
	R = aw
	h = av
	goto d
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = P
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = O
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 12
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
	i = aD
	goto f
g:
	aF = *(*int32)(unsafe.Add(a, uint32(s+20)))
	S = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	c = S
	j = base.B2i32(S&-3 == 0)
	goto h
i:
	if j != 0 {
		ak = c
		I = j
		J = h
		goto r
	}
	k = c & 3
	goto j
k:
	if k == 0 {
		goto D
	}
E:
	aJ = m.G0
	t = aJ - 16
	m.G0 = t
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = T
	aK = *(*int32)(unsafe.Add(a, uint32(T+8)))
	m.StepsLeft = b - 1
	U = Fn8605(m, aK)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto F
	}
	V = 0
G:
	m.G0 = t + 16
	aN = m.G0
	W = 16
	u = aN - W
	m.G0 = u
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = X
	aO = *(*int32)(unsafe.Add(a, uint32(X+8)))
	m.StepsLeft = b - 1
	aP = Fn8587(m, aO)
	a = m.M
	b = m.StepsLeft
	m.G0 = u + W
	l = V
	n = base.B2i32(aP != 0)
	goto l
D:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI&31 == 11 {
		g = c
		ah = k
		G = h
		goto p
	}
	goto E
F:
	aL = *(*int32)(unsafe.Add(a, uint32(U+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+32)))
	V = aM
	goto G
m:
	f = 0
	aR = m.G1
	if aR == 2 {
		goto H
	}
	v = c
	w = l
	x = f
	y = f
	z = n
	Z = f
	aa = f
	ab = f
I:
	a4 = m.G1
	if a4 == 2 {
		goto J
	}
	ac = f
K:
	bb = m.G1
	if bb == 0 {
		goto L
	}
	o = z
	C = Z
	D = aa
	E = ab
M:
	bf = m.G1
	ae = 0
	if base.B2i32(bf == ae)|base.B2i32(ac == ae) != 0 {
		goto N
	}
	af = o
O:
	bi = m.G1
	if bi == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bs = m.G1
	if bs == 1 {
		L = c
		N = l
		O = n
		P = 0
		goto a
	}
	F = ag
	goto n
H:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 32
	aV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = aW
	w = aX
	x = aY
	y = aZ
	z = a0
	Z = a3
	aa = a1
	ab = a2
	goto I
Q:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 32
	ag = 0
	goto b
J:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ac = ba
	goto K
L:
	bc = m.G0
	A = bc - 16
	m.G0 = A
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	bd = *(*int32)(unsafe.Add(a, uint32(B+8)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	if z != 0 {
		goto R
	}
	ad = 0
S:
	o = ad
	C = be
	D = A
	E = B
	goto M
R:
	ad = 3
	goto S
N:
	m.StepsLeft = b - 1
	bg = Fn8768(m, E, v, w, x, y, o, C)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto Q
	}
	af = bg
	goto O
P:
	m.G0 = D + 16
	ag = af
	goto b
o:
	m.StepsLeft = b
	return F
q:
	H = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if H == 0 {
		am = g
		an = H
		ao = G
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H - -64)))
	if ai != 0 {
		goto T
	}
	aj = g
U:
	m.StepsLeft = b
	return aj
T:
	aj = ai
	goto U
s:
	bw = *(*int32)(unsafe.Add(a, _consts[55]))
	p = bw
	goto t
u:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16859205, 0)
	a = m.M
	b = m.StepsLeft
	al = 1
	by = m.G1
	if by == al {
		L = p
		N = I
		O = J
		P = al
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bB = *(*int32)(unsafe.Add(a, _consts[55]))
	K = bB
	goto z
A:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		L = K
		N = an
		O = ao
		P = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5342(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, at, au, av, aw, ax, g, ay, az, aA, aB, d, N, O, P, aC int32
	var aD, aE, aF, aG, aH, aI, k, aJ, aK, aL, aM, Q, w, l, n, x int32
	var aN, R, aO, aP, o, aQ, p, q, aR, y, S, T, U, V, z, r int32
	var aS, A, aT, aU, aV, aW, aX, B, aY, aZ, a0, h, W, X, a1, a2 int32
	var a3, a4, a5, a6, a7, Y, a8, Z, a9, s, t, ba, aa, C, bb, bc int32
	var c, bd, D, ab, be, ac, ad, bf, bg, bh, bi, bj, bk, E, bl, bm int32
	var bn, ae, af, bo, F, bp, e, ag, bq, ah, br, ai, bs, bt, bu, bv int32
	var bw, aj, bx, by, u, ak, bz, bA, bB, bC, bD, bE, bF, al, bG, bH int32
	var v, bI, am, G, bJ, bK, f, bL, an, bM, ao, bN, bO, bP, bQ, bR int32
	var bS, ap, bT, bU, bV, aq, bW, ar, bX, H, I, J, K, bY, bZ, b0 int32
	var b1, b2, b3, i, b4, b5, b6 int32
	var b7, as, b8, L int64
	j = 0
	at = m.G1
	if at == 2 {
		goto d
	}
	d = l0
	N = j
	O = j
	P = j
	as = 0
e:
	aC = m.G1
	if aC == 2 {
		goto f
	}
	k = j
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	w = d
	l = N
	n = O
	x = P
	L = as
i:
	aN = m.G1
	R = 0
	if base.B2i32(aN == R)|base.B2i32(k == R) != 0 {
		goto j
	}
	o = w
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	p = l
	q = n
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	z = o
	r = p
o:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	F = z
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	e = F
	ag = r
s:
	bq = m.G1
	if base.B2i32(bq == 0)&base.B2i32(uint32(e) <= 1073741823) != 0 {
		goto t
	}
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(k == 2) != 0 {
		goto u
	}
	ar = e
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b7 = *(*int64)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ay
	N = aB
	O = az
	P = aA
	as = b7
	goto e
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = K
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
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
	k = aI
	goto g
h:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Q = d + 16
	b8 = *(*int64)(unsafe.Add(a, uint32(Q)))
	w = Q
	l = aK
	n = aL
	x = aM
	L = b8
	goto i
j:
	m.StepsLeft = b - 1
	aO = Fn9702(m, l, n, x, L)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		H = w
		I = l
		J = n
		K = 0
		goto a
	}
	o = aO
	goto k
l:
	p = 18890484
	q = base.B2i32(o != -1)
	goto m
n:
	if q != 0 {
		e = o
		ag = p
		goto s
	}
	y = 0
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	T = y - S
	U = base.B2i32(y <= S-1073741825)
	if U != y {
		z = U
		r = T
		goto o
	}
	V = 1
	m.StepsLeft = b
	return T<<(uint(V)%32) | V
p:
	A = 0
	aT = m.G1
	if aT == 2 {
		goto x
	}
	h = r
	W = A
	X = A
y:
	a1 = m.G1
	if a1 == 2 {
		goto z
	}
	Y = A
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	s = W
	t = X
C:
	ba = m.G1
	aa = 0
	if base.B2i32(ba == aa)|base.B2i32(Y == aa) != 0 {
		goto D
	}
	c = s
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	af = 1
	bo = m.G1
	if bo == af {
		H = z
		I = r
		J = q
		K = af
		goto a
	}
	F = ae
	goto q
x:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	h = aY
	W = aZ
	X = a0
	goto y
G:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = t
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	ae = 0
	goto b
z:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Y = a7
	goto A
B:
	Z = h >> 31
	a9 = *(*int32)(unsafe.Add(a, _consts[7]))
	s = a9
	t = Z ^ h - Z
	goto C
D:
	C = 1
	m.StepsLeft = b - 1
	bb = Fn3252(m, s, C, C)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == C {
		goto G
	}
	c = bb
	goto E
F:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&16384 != 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(be))) = t
	ac = D
	ad = 1
I:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ad
	if h < 0 {
		goto J
	}
K:
	ae = c
	goto b
H:
	ab = D&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	ac = ab
	ad = t
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = ac & -8193
	goto K
r:
	m.StepsLeft = b
	return F
t:
	ah = 1
	m.StepsLeft = b
	return e<<(uint(ah)%32) | ah
u:
	ai = 0
	bs = m.G1
	if bs == 2 {
		goto L
	}
	u = e
	ak = ai
M:
	bz = m.G1
	if bz == 2 {
		goto N
	}
	al = ai
O:
	bG = m.G1
	if bG == 0 {
		goto P
	}
	v = ak
Q:
	bI = m.G1
	am = 0
	if base.B2i32(bI == am)|base.B2i32(al == am) != 0 {
		goto R
	}
	f = v
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		H = e
		I = ag
		J = q
		K = 2
		goto a
	}
	ar = aq
	goto v
L:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(aj)))
	by = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	u = bx
	ak = by
	goto M
U:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = v
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 8
	aq = 0
	goto c
N:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	al = bF
	goto O
P:
	bH = *(*int32)(unsafe.Add(a, _consts[7]))
	v = bH
	goto Q
R:
	G = 1
	m.StepsLeft = b - 1
	bJ = Fn3252(m, v, G, G)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == G {
		goto U
	}
	f = bJ
	goto S
T:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if an&16384 != 0 {
		goto V
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = u
	ao = 1
W:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = ao
	aq = f
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(f))) = an&-16744449 | 32768
	ao = u
	goto W
w:
	m.StepsLeft = b
	return ar
}
func Fn5344(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, at, au, av, aw, ax, g, ay, az, aA, aB, d, N, O, P, aC int32
	var aD, aE, aF, aG, aH, aI, k, aJ, aK, aL, aM, Q, w, l, n, x int32
	var aN, R, aO, aP, o, aQ, p, q, aR, y, S, T, U, V, z, r int32
	var aS, A, aT, aU, aV, aW, aX, B, aY, aZ, a0, h, W, X, a1, a2 int32
	var a3, a4, a5, a6, a7, Y, a8, Z, a9, s, t, ba, aa, C, bb, bc int32
	var c, bd, D, ab, be, ac, ad, bf, bg, bh, bi, bj, bk, E, bl, bm int32
	var bn, ae, af, bo, F, bp, e, ag, bq, ah, br, ai, bs, bt, bu, bv int32
	var bw, aj, bx, by, u, ak, bz, bA, bB, bC, bD, bE, bF, al, bG, bH int32
	var v, bI, am, G, bJ, bK, f, bL, an, bM, ao, bN, bO, bP, bQ, bR int32
	var bS, ap, bT, bU, bV, aq, bW, ar, bX, H, I, J, K, bY, bZ, b0 int32
	var b1, b2, b3, i, b4, b5, b6 int32
	var b7, as, b8, L int64
	j = 0
	at = m.G1
	if at == 2 {
		goto d
	}
	d = l0
	N = j
	O = j
	P = j
	as = 0
e:
	aC = m.G1
	if aC == 2 {
		goto f
	}
	k = j
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	w = d
	l = N
	n = O
	x = P
	L = as
i:
	aN = m.G1
	R = 0
	if base.B2i32(aN == R)|base.B2i32(k == R) != 0 {
		goto j
	}
	o = w
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	p = l
	q = n
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	z = o
	r = p
o:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	F = z
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	e = F
	ag = r
s:
	bq = m.G1
	if base.B2i32(bq == 0)&base.B2i32(uint32(e) <= 1073741823) != 0 {
		goto t
	}
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(k == 2) != 0 {
		goto u
	}
	ar = e
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b7 = *(*int64)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ay
	N = aB
	O = az
	P = aA
	as = b7
	goto e
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = K
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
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
	k = aI
	goto g
h:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Q = d + 16
	b8 = *(*int64)(unsafe.Add(a, uint32(Q)))
	w = Q
	l = aK
	n = aL
	x = aM
	L = b8
	goto i
j:
	m.StepsLeft = b - 1
	aO = Fn9703(m, l, n, x, L)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		H = w
		I = l
		J = n
		K = 0
		goto a
	}
	o = aO
	goto k
l:
	p = 18890484
	q = base.B2i32(o != -1)
	goto m
n:
	if q != 0 {
		e = o
		ag = p
		goto s
	}
	y = 0
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	T = y - S
	U = base.B2i32(y <= S-1073741825)
	if U != y {
		z = U
		r = T
		goto o
	}
	V = 1
	m.StepsLeft = b
	return T<<(uint(V)%32) | V
p:
	A = 0
	aT = m.G1
	if aT == 2 {
		goto x
	}
	h = r
	W = A
	X = A
y:
	a1 = m.G1
	if a1 == 2 {
		goto z
	}
	Y = A
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	s = W
	t = X
C:
	ba = m.G1
	aa = 0
	if base.B2i32(ba == aa)|base.B2i32(Y == aa) != 0 {
		goto D
	}
	c = s
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	af = 1
	bo = m.G1
	if bo == af {
		H = z
		I = r
		J = q
		K = af
		goto a
	}
	F = ae
	goto q
x:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	h = aY
	W = aZ
	X = a0
	goto y
G:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = t
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	ae = 0
	goto b
z:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Y = a7
	goto A
B:
	Z = h >> 31
	a9 = *(*int32)(unsafe.Add(a, _consts[7]))
	s = a9
	t = Z ^ h - Z
	goto C
D:
	C = 1
	m.StepsLeft = b - 1
	bb = Fn3252(m, s, C, C)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == C {
		goto G
	}
	c = bb
	goto E
F:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&16384 != 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(be))) = t
	ac = D
	ad = 1
I:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ad
	if h < 0 {
		goto J
	}
K:
	ae = c
	goto b
H:
	ab = D&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	ac = ab
	ad = t
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = ac & -8193
	goto K
r:
	m.StepsLeft = b
	return F
t:
	ah = 1
	m.StepsLeft = b
	return e<<(uint(ah)%32) | ah
u:
	ai = 0
	bs = m.G1
	if bs == 2 {
		goto L
	}
	u = e
	ak = ai
M:
	bz = m.G1
	if bz == 2 {
		goto N
	}
	al = ai
O:
	bG = m.G1
	if bG == 0 {
		goto P
	}
	v = ak
Q:
	bI = m.G1
	am = 0
	if base.B2i32(bI == am)|base.B2i32(al == am) != 0 {
		goto R
	}
	f = v
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		H = e
		I = ag
		J = q
		K = 2
		goto a
	}
	ar = aq
	goto v
L:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(aj)))
	by = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	u = bx
	ak = by
	goto M
U:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = v
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 8
	aq = 0
	goto c
N:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	al = bF
	goto O
P:
	bH = *(*int32)(unsafe.Add(a, _consts[7]))
	v = bH
	goto Q
R:
	G = 1
	m.StepsLeft = b - 1
	bJ = Fn3252(m, v, G, G)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == G {
		goto U
	}
	f = bJ
	goto S
T:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if an&16384 != 0 {
		goto V
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = u
	ao = 1
W:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = ao
	aq = f
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(f))) = an&-16744449 | 32768
	ao = u
	goto W
w:
	m.StepsLeft = b
	return ar
}
func Fn5485(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, W, X, Y, Z, aa, d, ab, ac, ad, ae, af, ag, e, q, A int32
	var B, i, j, ah, ai, aj, ak, al, am, an, k, ao, ap, C, D, l int32
	var g, aq, E, F, ar, as, at, au, av, aw, ax, r, ay, az, aA, aB int32
	var aC, aD, aE, aF, G, H, aG, aH, I, aI, aJ, aK, aL, aM, aN, J int32
	var aO, aP, aQ, aR, aS, K, aT, n, aU, h, aV, L, aW, aX, aY, aZ int32
	var a0, a1, a2, s, a3, a4, a5, a6, a7, a8, a9, ba, N, O, bb, bc int32
	var o, bd, be, bf, bg, bh, bi, P, bj, bk, bl, bm, bn, Q, R, bo int32
	var p, bp, bq, S, t, u, br, bs, bt, bu, bv, T, U, bw, V, bx int32
	var by, v, w, x, y, z, bz, bA, bB, bC, bD, bE, f, bF, bG, bH int32
	c = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	e = l0
	q = c
	A = c
	B = c
	i = c
	j = c
f:
	ah = m.G1
	if ah == 2 {
		goto g
	}
	k = c
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	l = A
	g = B
j:
	aq = m.G1
	E = 0
	if base.B2i32(aq == E)|base.B2i32(k == E) != 0 {
		goto k
	}
	n = q
l:
	aU = m.G1
	if aU == 0 {
		goto m
	}
	h = e
n:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
	p = n
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	t = i
	u = j
r:
	br = m.G1
	if br == 0 {
		goto s
	}
t:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(k == 2) != 0 {
		goto u
	}
v:
	bu = m.G1
	if bu == 0 {
		goto w
	}
x:
	bv = m.G1
	if bv != 0 {
		goto y
	}
	T = 1
z:
	U = T
A:
	bw = m.G1
	if bw == 0 {
		goto B
	}
b:
	bx = m.G1
	if bx == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = ab
	q = ag
	A = ac
	B = ad
	i = ae
	j = af
	goto f
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = z
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 24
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
	k = an
	goto h
i:
	ap = m.G0
	C = ap - 16
	m.G0 = C
	D = 0
	base.MemoryFill(m, e, D, int32(160))
	l = D
	g = C
	goto j
k:
	F = 0
	ar = m.G1
	if ar == 2 {
		goto E
	}
	r = F
F:
	ay = m.G1
	az = m.G1
	if az == 2 {
		goto G
	}
	G = F
H:
	if base.B2i32(ay == 0)|base.B2i32(G == 0) != 0 {
		goto I
	}
	I = r
J:
	aI = m.G1
	if aI == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aT = m.G1
	if aT == 1 {
		v = e
		w = q
		x = i
		y = j
		z = 0
		goto a
	}
	n = K
	goto l
E:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	r = ax
	goto F
L:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + J
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = r
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + J
	K = 0
	goto c
G:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	G = aF
	goto H
I:
	H = 1
	m.StepsLeft = b - 1
	aG = Fn4475(m, H, 12)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == H {
		goto L
	}
	I = aG
	goto J
K:
	K = I
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	h = e + 8
	goto n
o:
	L = 0
	aW = m.G1
	if aW == 2 {
		goto M
	}
	s = L
N:
	a3 = m.G1
	a4 = m.G1
	if a4 == 2 {
		goto O
	}
	N = L
P:
	if base.B2i32(a3 == 0)|base.B2i32(N == 0) != 0 {
		goto Q
	}
	o = s
R:
	bd = m.G1
	if bd == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = 1
	bo = m.G1
	if bo == R {
		v = h
		w = n
		x = i
		y = j
		z = R
		goto a
	}
	p = Q
	goto p
M:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	s = a2
	goto N
T:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + P
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = s
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + P
	Q = 0
	goto d
O:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	N = ba
	goto P
Q:
	O = 1
	m.StepsLeft = b - 1
	bb = Fn4475(m, O, 52)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == O {
		goto T
	}
	o = bb
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	Q = o
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	bq = int32(*(*uint16)(unsafe.Add(a, _consts[56])))
	S = base.I32_extend16_s(bq<<8) >> 14
	t = S + 1
	u = S
	goto r
s:
	switch t {
	case 0:
		goto b
	case 1:
		U = l
		goto A
	case 2:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	goto t
u:
	m.StepsLeft = b - 1
	Fn4013(m, 16904414, g)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		v = h
		w = p
		x = t
		y = u
		z = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	T = l
	goto z
B:
	if U != 0 {
		goto U
	}
	V = -1
V:
	*(*uint8)(unsafe.Add(a, uint32(p+45))) = uint8(V)
	goto b
U:
	V = 1
	goto V
C:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(by+16))) = 1
	m.G0 = g + 16
	goto D
}
func Fn5660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, au, av, aw, ax, ay, d, az, aA, aB, aC, aD, aE, aF, aG, k int32
	var H, s, I, J, K, L, N, aH, aI, aJ, aK, aL, aM, aN, l, aO int32
	var Z, t, aP, aQ, aR, aS, aT, u, aU, aV, aW, aX, c, aa, g, ab int32
	var aY, aZ, a0, a1, a2, a3, a4, O, a5, h, f, a6, a7, ac, ad, P int32
	var n, o, a8, v, Q, R, a9, ae, ba, bb, af, bc, ag, S, bd, ah int32
	var ai, T, w, U, V, be, p, x, y, z, bf, aj, bg, bh, ak, al int32
	var am, an, ao, bi, bj, bk, bl, bm, bn, A, bo, bp, bq, ap, br, W int32
	var bs, aq, bt, bu, q, i, r, bv, bw, bx, ar, B, by, bz, as, bA int32
	var C, bB, bC, bD, X, bE, Y, bF, bG, at, bH, D, E, F, G, bI int32
	var bJ, bK, bL, bM, bN, e, bO, bP, bQ int32
	_ = bC
	j = 0
	au = m.G1
	if au == 2 {
		goto g
	}
	k = l0
	H = l1
	s = l2
	I = l3
	J = j
	K = j
	L = j
	N = j
h:
	aH = m.G1
	if aH == 2 {
		goto i
	}
	l = j
j:
	aO = m.G1
	Z = 0
	if base.B2i32(aO == Z)|base.B2i32(l == Z) != 0 {
		goto k
	}
	W = J
l:
	bs = m.G1
	if bs == 0 {
		goto m
	}
	q = W
	i = K
	r = N
n:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	B = q
p:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	C = B
r:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 2) != 0 {
		goto s
	}
t:
	X = C
c:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 3) != 0 {
		goto u
	}
	at = k
v:
	bH = m.G1
	if bH == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 32
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = az
	H = aG
	s = aA
	I = aB
	J = aD
	K = aE
	L = aC
	N = aF
	goto h
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = G
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = F
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 32
	m.StepsLeft = b
	return 0
i:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	l = aN
	goto j
k:
	t = 0
	aP = m.G1
	if aP == 2 {
		goto x
	}
	c = k
	aa = t
	g = t
	ab = t
y:
	aY = m.G1
	if aY == 2 {
		goto z
	}
	O = t
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	h = aa
	f = ab
C:
	a6 = m.G1
	if a6 == 0 {
		goto D
	}
	P = h
	n = g
	o = f
E:
	a8 = m.G1
	if a8 == 0 {
		goto F
	}
	R = P
G:
	a9 = m.G1
	ae = 0
	if base.B2i32(a9 == ae)|base.B2i32(O == ae) != 0 {
		goto H
	}
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	af = R
K:
	bc = m.G1
	if bc == 0 {
		goto L
	}
	ah = c
	ai = af
M:
	T = ah
	w = ai
	U = n
	V = o
d:
	be = m.G1
	if be == 0 {
		goto N
	}
	p = T
	x = w
	y = U
	z = V
b:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(O == 1) != 0 {
		goto O
	}
P:
	bh = m.G1
	if bh == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	br = m.G1
	if br == 1 {
		D = J
		E = K
		F = N
		G = 0
		goto a
	}
	W = ap
	goto l
x:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c = aU
	aa = aV
	g = aX
	ab = aW
	goto y
f:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ao
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = am
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 16
	ap = 0
	goto e
z:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	O = a4
	goto A
B:
	h = 0
	f = base.B2i32(c == 2)
	goto C
D:
	if f != 0 {
		T = c
		w = h
		U = g
		V = f
		goto d
	}
	if c == 0 {
		p = c
		x = h
		y = g
		z = f
		goto b
	}
	if c&3 != 0 {
		p = c
		x = h
		y = g
		z = f
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&31 != 12 {
		p = c
		x = h
		y = g
		z = f
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = ac & -2
	P = ad
	n = ac
	o = ad
	goto E
F:
	v = P
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 18080988 {
		af = v
		goto K
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if Q != 0 {
		v = Q
		goto R
	}
	R = Q
	goto G
H:
	m.StepsLeft = b - 1
	Fn4019(m, o, 18080988)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		ak = c
		al = R
		am = n
		an = o
		ao = 0
		goto f
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ag = c + 20
	S = n & 1
	if S != 0 {
		T = S
		w = ag
		U = n
		V = o
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = S
	ai = bd
	goto M
N:
	ap = w
	goto e
O:
	m.StepsLeft = b - 1
	Fn4020(m, p, 16916253)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bg = m.G1
	if bg == aj {
		ak = p
		al = x
		am = y
		an = z
		ao = aj
		goto f
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aq = *(*int32)(unsafe.Add(a, uint32(W+16)))
	bt = *(*int32)(unsafe.Add(a, _consts[54]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+560)))
	q = aq
	i = bu
	r = base.B2i32(aq < 0)
	goto n
o:
	if r != 0 {
		X = q
		goto c
	}
	if i&-3 == 0 {
		X = q
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, _consts[54]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+572)))
	if bx&8 != 0 {
		goto S
	}
	ar = q
T:
	B = ar
	goto p
S:
	ar = 0
	goto T
q:
	m.StepsLeft = b - 1
	bz = Fn8193(m, B)
	a = m.M
	b = m.StepsLeft
	as = 1
	bA = m.G1
	if bA == as {
		D = B
		E = i
		F = r
		G = as
		goto a
	}
	C = bz
	goto r
s:
	m.StepsLeft = b - 1
	bC = Fn4775(m, i, s, C)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		D = C
		E = i
		F = r
		G = 2
		goto a
	}
	goto t
u:
	Y = 0
	m.StepsLeft = b - 1
	bF = Fn5656(m, k, H, s, I, Y, L, Y, Y, 18691296, 2)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		D = X
		E = i
		F = r
		G = 3
		goto a
	}
	at = bF
	goto v
w:
	m.StepsLeft = b
	return at
}
func Fn5761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, bv, bw, bx, by, bz, C, bA, bB, bC, bD, aG, i, f, aa, bE int32
	var bF, bG, bH, bI, bJ, bK, j, bL, bM, aH, D, bN, aI, p, bO, bP int32
	var bQ, bR, bS, ab, bT, bU, bV, aJ, aK, aL, bW, bX, bY, bZ, b0, b1 int32
	var b2, E, b3, b4, ac, F, b5, b6, aM, aN, G, ad, ae, af, b7, H int32
	var aO, b8, ag, b9, aP, ca, ah, I, cb, aQ, aR, cc, cd, ai, aS, ce int32
	var aT, J, k, cf, cg, ch, ci, q, aU, aV, cj, ck, aW, cl, aX, aj int32
	var cm, aY, cn, co, cp, ak, al, am, cq, cr, cs, ct, cu, cv, an, cw int32
	var cx, cy, aZ, cz, l, cA, cB, a0, ao, cC, a1, a2, g, cD, cE, K int32
	var cF, a3, cG, cH, e, cI, cJ, ap, cK, cL, cM, cN, cO, aq, cP, cQ int32
	var cR, c, a4, a5, cS, cT, cU, cV, cW, cX, cY, r, cZ, c0, a6, ar int32
	var s, c1, c2, a7, a8, a9, L, c3, ba, c4, c5, as, c6, n, bb, c7 int32
	var bc, c8, h, t, c9, da, bd, db, N, dc, at, O, dd, de, df, be int32
	var au, bf, dg, av, bg, dh, di, aw, dj, dk, dl, P, Q, R, dm, dn int32
	var do, dp, dq, dr, ax, ds, dt, du, bh, dv, S, dw, ay, dx, dy, dz int32
	var dA, dB, az, dC, dD, dE, d, bi, bj, dF, dG, dH, dI, dJ, dK, dL int32
	var u, dM, dN, bk, T, o, dO, dP, dQ, v, dR, bl, dS, bm, dT, dU int32
	var aA, dV, w, dW, bn, dX, bo, dY, aB, dZ, U, d0, d1, d2, bp, d3 int32
	var d4, bq, V, br, d5, d6, d7, bs, d8, W, X, Y, d9, ea, eb, ec int32
	var ed, ee, aC, ef, eg, eh, bt, ei, aD, ej, bu, ek, aE, el, em, en int32
	var x, y, z, A, B, eo, ep, eq, er, es, et, Z, eu, ev, ew int32
	aF = 0
	bv = m.G1
	if bv == 2 {
		goto j
	}
	aG = l0
	i = l1
	f = l2
	aa = aF
k:
	bE = m.G1
	if bE == 2 {
		goto l
	}
	j = aF
m:
	bL = m.G1
	if bL == 0 {
		goto n
	}
	D = aG
o:
	bN = m.G1
	aI = 0
	if base.B2i32(bN == aI)|base.B2i32(j == aI) != 0 {
		goto p
	}
	l = aa
q:
	cA = m.G1
	if cA == 0 {
		goto r
	}
	g = l
s:
	cD = m.G1
	if cD == 0 {
		goto t
	}
	K = D
u:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
w:
	cH = m.G1
	if cH == 0 {
		goto x
	}
	e = K
y:
	cI = m.G1
	if cI == 0 {
		goto z
	}
A:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	S = i
C:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
	aD = f
E:
	ej = m.G1
	if ej == 0 {
		goto F
	}
	aE = aD
G:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	en = m.G1
	if en == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	bB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aG = bA
	i = bD
	f = bB
	aa = bC
	goto k
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = B
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = x
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = A
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 16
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
	j = bK
	goto m
n:
	bM = m.G0
	aH = bM - 16
	m.G0 = aH
	D = aH
	goto o
p:
	p = 0
	bO = m.G1
	if bO == 2 {
		goto K
	}
	aJ = p
	aK = p
	aL = p
L:
	bW = m.G1
	if bW == 2 {
		goto M
	}
	E = p
N:
	b3 = m.G1
	if b3 == 0 {
		goto O
	}
	G = aJ
	ad = aK
	ae = aL
	af = p
P:
	b7 = m.G1
	if b7 == 0 {
		goto Q
	}
	ah = G
	I = ad
R:
	cb = m.G1
	aQ = 0
	if base.B2i32(cb == aQ)|base.B2i32(E == aQ) != 0 {
		goto S
	}
T:
	cd = m.G1
	if cd == 0 {
		goto U
	}
	ai = ah
	aS = I
V:
	ce = m.G1
	if ce == 0 {
		goto W
	}
	J = ai
	k = aS
X:
	cf = m.G1
	cg = m.G1
	if cg != 0 {
		goto Y
	}
	if J != 0 {
		aY = J
		goto Z
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k+8)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	q = ch
	aU = base.B2i32(ci&32 == 0)
aa:
	if aU != 0 {
		goto ab
	}
	aV = 1
ac:
	if aV != 0 {
		goto ad
	}
	aj = q
ae:
	cm = m.G1
	if cm == 0 {
		goto af
	}
	aY = aj
Z:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(E == 2) != 0 {
		goto ag
	}
ah:
	cp = m.G1
	if cp == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cz = m.G1
	if cz == 1 {
		x = D
		y = i
		z = f
		A = aa
		B = 0
		goto a
	}
	l = aZ
	goto q
K:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	bU = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aJ = bV
	aK = bT
	aL = bU
	goto L
d:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = am
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(an))) = al
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ae
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 12
	aZ = 0
	goto f
M:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	E = b2
	goto N
O:
	b4 = m.G0
	ac = b4 - 16
	m.G0 = ac
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = F
	b5 = *(*int32)(unsafe.Add(a, uint32(F)))
	b6 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aM = b5 + b6<<2
	aN = *(*int32)(unsafe.Add(a, uint32(F+8)))
	G = base.B2i32(uint32(aM) <= uint32(aN))
	ad = aN
	ae = ac
	af = aM
	goto P
Q:
	if G == 0 {
		goto aj
	}
	aP = G
ak:
	ca = *(*int32)(unsafe.Add(a, _consts[57]))
	ah = aP
	I = ca
	goto R
aj:
	H = ad
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(H+16)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if b8&128 == 0 {
		ai = aO
		aS = H
		goto V
	}
	ag = H + 28
	b9 = base.B2i32(uint32(ag) < uint32(af))
	if uint32(ag) < uint32(af) {
		H = ag
		goto al
	}
	aP = b9
	goto ak
S:
	aR = 0
	m.StepsLeft = b - 1
	Fn3993(m, I, 16903816, aR)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		ak = ah
		al = I
		am = aR
		goto d
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	aT = Fn8607(m, ai)
	a = m.M
	b = m.StepsLeft
	J = base.B2i32(aT == 0)
	k = aT
	goto X
Y:
	q = J
	aU = k
	goto aa
ab:
	aV = cf
	goto ac
ad:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(E == 1) != 0 {
		goto am
	}
	aX = q
an:
	aj = aX
	goto ae
am:
	m.StepsLeft = b - 1
	ck = Fn3467(m, q)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cl = m.G1
	if cl == aW {
		ak = q
		al = k
		am = aW
		goto d
	}
	aX = ck
	goto an
af:
	m.G0 = ae + 16
	aZ = aj
	goto f
ag:
	m.StepsLeft = b - 1
	Fn4013(m, 16882559, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		ak = aY
		al = k
		am = 2
		goto d
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if l == 0 {
		goto ao
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if cB&8220 != 0 {
		goto ap
	}
	a1 = l
aq:
	a2 = a1
ar:
	g = a2
	goto s
ao:
	a2 = 0
	goto ar
ap:
	a0 = l
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(a0+20)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if cC&8220 != 0 {
		a0 = ao
		goto as
	}
	a1 = ao
	goto aq
t:
	if g != 0 {
		e = D
		goto y
	}
	cE = *(*int32)(unsafe.Add(a, _consts[2]))
	K = cE
	goto u
v:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16803647, 0)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cG = m.G1
	if cG == a3 {
		x = K
		y = i
		z = f
		A = g
		B = a3
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	goto A
B:
	ap = 0
	cK = m.G1
	if cK == 2 {
		goto at
	}
	c = i
	a4 = ap
	a5 = ap
au:
	cS = m.G1
	if cS == 2 {
		goto av
	}
	r = ap
aw:
	cZ = m.G1
	if cZ == 0 {
		goto ax
	}
	ar = a4
	s = a5
ay:
	c1 = m.G1
	if c1|ar == 0 {
		goto az
	}
	L = ar
aA:
	c3 = m.G1
	ba = 0
	if base.B2i32(c3 == ba)|base.B2i32(r == ba) != 0 {
		goto aB
	}
	as = c
aC:
	c6 = m.G1
	if c6 == 0 {
		au = as
		bf = L
		goto aD
	}
	n = as
	bb = L
aE:
	c7 = m.G1
	if c7 == 0 {
		goto aF
	}
	h = n
	t = bb
e:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(r == 1) != 0 {
		goto aG
	}
	N = t
aH:
	dc = m.G1
	if base.B2i32(dc == 0)&base.B2i32(N == 2) != 0 {
		av = h
		bg = N
		goto aI
	}
	at = h
	O = N
aJ:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(r == 2) != 0 {
		goto aK
	}
	be = at
aL:
	au = be
	bf = O
aD:
	dg = m.G1
	if dg == 0 {
		goto aM
	}
	av = au
	bg = bf
aI:
	dh = m.G1
	if dh == 0 {
		goto aN
	}
	aw = av
aO:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(r == 3) != 0 {
		goto aP
	}
aQ:
	dl = m.G1
	if dl == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dv = m.G1
	if dv == 1 {
		x = e
		y = i
		z = f
		A = g
		B = 2
		goto a
	}
	S = bh
	goto C
at:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(aq)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	c = cP
	a4 = cR
	a5 = cQ
	goto au
b:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = R
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = P
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = s
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 12
	bh = 0
	goto g
av:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	r = cY
	goto aw
ax:
	c0 = m.G0
	a6 = c0 - 16
	m.G0 = a6
	ar = base.B2i32(c&255 == 14)
	s = a6
	goto ay
az:
	c2 = base.B2i32(c == 0)
	if c == 0 {
		h = c
		t = c2
		goto e
	}
	a7 = c & 3
	if a7 != 0 {
		h = c
		t = a7
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = base.B2i32(a8&31 != 20)
	if a8&31 != 20 {
		n = c
		bb = a9
		goto aE
	}
	L = a9
	goto aA
aB:
	m.StepsLeft = b - 1
	c4 = Fn7932(m, c)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		P = c
		Q = L
		R = 0
		goto b
	}
	as = c4
	goto aC
aF:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	c8 = base.B2i32(bc&31 != 5)
	if bc&31 != 5 {
		h = n
		t = c8
		goto e
	}
	at = n
	O = n
	goto aJ
aG:
	m.StepsLeft = b - 1
	da = Fn6096(m, h, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bd = 1
	db = m.G1
	if db == bd {
		P = h
		Q = t
		R = bd
		goto b
	}
	N = da
	goto aH
aK:
	m.StepsLeft = b - 1
	de = Fn7941(m, O)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		P = at
		Q = O
		R = 2
		goto b
	}
	be = de
	goto aL
aM:
	m.G0 = s + 16
	bh = au
	goto g
aN:
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	di = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = di
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3993(m, aw, 16860708, s)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		P = aw
		Q = bg
		R = 3
		goto b
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ay = 0
	dx = m.G1
	if dx == 2 {
		goto aS
	}
	d = f
	bi = ay
	bj = ay
aT:
	dF = m.G1
	if dF == 2 {
		goto aU
	}
	u = ay
aV:
	dM = m.G1
	if dM == 0 {
		goto aW
	}
	T = bi
	o = bj
aX:
	dO = m.G1
	if dO == 0 {
		goto aY
	}
	v = T
aZ:
	dR = m.G1
	if v != 0 {
		goto a0
	}
	bl = 1
a1:
	if bl != 0 {
		goto a2
	}
	w = v
a3:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(u == 1) != 0 {
		goto a4
	}
	aB = d
a5:
	dZ = m.G1
	if dZ == 0 {
		goto a6
	}
	U = aB
a7:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(u == 2) != 0 {
		goto a8
	}
	bp = U
a9:
	d3 = m.G1
	if d3 == 0 {
		goto ba
	}
	bq = bp
bb:
	V = bq
	br = w
bc:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(u == 3) != 0 {
		goto bd
	}
	bs = V
be:
	d8 = m.G1
	if d8 == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ei = m.G1
	if ei == 1 {
		x = e
		y = S
		z = f
		A = g
		B = 3
		goto a
	}
	aD = bt
	goto E
aS:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(az)))
	dD = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(az)+4))
	d = dC
	bi = dE
	bj = dD
	goto aT
c:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = Y
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = W
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = o
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 12
	bt = 0
	goto h
aU:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	u = dL
	goto aV
aW:
	dN = m.G0
	bk = dN - 16
	m.G0 = bk
	T = base.B2i32(d == 0)
	o = bk
	goto aX
aY:
	if T != 0 {
		goto i
	}
	if d&3 != 0 {
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)))
	if dP&31 == 5 {
		V = d
		br = T
		goto bc
	}
i:
	dQ = *(*int32)(unsafe.Add(a, _consts[50]))
	v = dQ
	goto aZ
a0:
	bl = dR
	goto a1
a2:
	dS = m.G1
	bm = 0
	if base.B2i32(dS == bm)|base.B2i32(u == bm) != 0 {
		goto bg
	}
	aA = v
bh:
	dV = m.G1
	if dV == 0 {
		goto bi
	}
bj:
	w = aA
	goto a3
bg:
	m.StepsLeft = b - 1
	dT = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		W = d
		X = v
		Y = 0
		goto c
	}
	aA = dT
	goto bh
bi:
	*(*int32)(unsafe.Add(a, _consts[50])) = aA
	goto bj
a4:
	bn = 0
	m.StepsLeft = b - 1
	dX = Fn8763(m, d, w, bn, bn, d)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dY = m.G1
	if dY == bo {
		W = d
		X = w
		Y = bo
		goto c
	}
	aB = dX
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aB
	U = o + 12
	goto a7
a8:
	m.StepsLeft = b - 1
	d1 = Fn7606(m, U)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		W = U
		X = w
		Y = 2
		goto c
	}
	bp = d1
	goto a9
ba:
	d4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bq = d4
	goto bb
bd:
	m.StepsLeft = b - 1
	d6 = Fn4283(m, V)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		W = V
		X = br
		Y = 3
		goto c
	}
	bs = d6
	goto be
bf:
	m.G0 = o + 16
	bt = bs
	goto h
F:
	bu = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu))) = aD
	ek = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = ek
	goto G
H:
	m.StepsLeft = b - 1
	Fn8521(m, g, S, aE)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		x = e
		y = S
		z = aE
		A = g
		B = 4
		goto a
	}
	goto I
J:
	m.G0 = e + 16
	m.StepsLeft = b
	return 2
}
func Fn5846(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var bg, bh, bi, bj, bk, P, bl, bm, Q, R, bn, bo, bp, bq, br, bs int32
	var bt, S, bu, aq, bv, bw, y, ar, T, k, z, as, U, l, A, at int32
	var V, n, bx, B, by, bz, bA, bB, bC, C, bD, bE, bF, au, av, aw int32
	var bG, bH, bI, bJ, bK, bL, bM, W, bN, bO, X, ax, bP, D, E, Y int32
	var bQ, ay, bR, bS, o, bT, Z, bU, bV, bW, az, bX, bY, aA, aB, aC int32
	var bZ, b0, b1, b2, b3, b4, F, b5, b6, b7, aD, aE, b8, aF, b9, aG int32
	var ca, cb, cc, cd, ce, cf, aa, cg, ch, ci int32
	var cj, ab, ck, G, p, e, aH, H, I, aI, b, ac, aJ, q, aK, aL float64
	var aM, u, aN, aO, ad, aP, aQ, aR, ae, r, f, aS, J, K, aT, c float64
	var af, aU, s, aV, aW, aX, v, aY, aZ, ag, a0, a1, a2, ah, i, g float64
	var a3, L, N, a4, d, ai, a5, t, a6, a7, a8, w, a9, ba, aj, bb float64
	var bc, bd, ak, j, x, be, al, cl, am, bf float64
	var O, an, ao, ap int64
	bg = m.G1
	if bg == 2 {
		goto r
	}
	Q = l0
	R = l1
	ab = float64(0)
s:
	bn = m.G1
	if bn == 2 {
		goto t
	}
	S = 0
u:
	bu = m.G1
	aq = 0
	if base.B2i32(bu == aq)|base.B2i32(S == aq) != 0 {
		goto v
	}
	G = ab
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	al = G
y:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(S == 1) != 0 {
		goto z
	}
	aF = Q
A:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 16
	bk = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	cj = *(*float64)(unsafe.Add(a, uint32(P)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = bl
	R = bm
	ab = cj
	goto s
f:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aG
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Q
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = R
	*(*float64)(unsafe.Add(a, uint32(aa)+8)) = bf
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	m.StepsLeft = h
	return 0
t:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	S = bt
	goto u
v:
	m.StepsLeft = h - 1
	ck = Fn6117(m, R)
	a = m.M
	h = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		bf = ab
		aG = 0
		goto f
	}
	G = ck
	goto w
x:
	p = base.F64_abs(G)
	O = base.I64_reinterpret_f64(p)
	if 4603122931675955200 <= uint64(O) {
		goto C
	}
	if 4598272728187797504 <= uint64(O) {
		goto D
	}
	if uint64(O) < 4503599627370496 {
		x = p
		goto d
	}
	g = base.F64_mul(p, float64(-2))
	ap = base.I64_reinterpret_f64(g)
	A = base.I32_wrap_i64(int64(uint64(ap)>>32)) & 2147483647
	if 1078159482 <= uint32(A) {
		goto E
	}
	if uint32(A) < 1071001155 {
		goto F
	}
	if 1072734897 < uint32(A) {
		goto g
	}
	if 0 <= ap {
		goto G
	}
	L = float64(-1.9082149292705877e-10)
	V = -1
	N = base.F64_add(g, float64(0.6931471803691238))
h:
	a4 = base.F64_sub(N, L)
	d = a4
	ai = base.F64_sub(base.F64_sub(N, a4), L)
	n = V
H:
	a5 = base.F64_mul(d, float64(0.5))
	t = base.F64_mul(d, a5)
	a6 = base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	a7 = base.F64_sub(float64(3), base.F64_mul(a6, a5))
	a8 = base.F64_mul(t, base.F64_div(base.F64_sub(a6, a7), base.F64_sub(float64(6), base.F64_mul(d, a7))))
	if n == 0 {
		goto I
	}
	w = base.F64_sub(base.F64_sub(base.F64_mul(d, base.F64_sub(a8, ai)), ai), t)
	switch n + 1 {
	case 0:
		goto J
	default:
	case 2:
		goto K
	}
	ba = base.F64_reinterpret_i64(base.I64_extend_i32_u(n+1023) << 52)
	if 57 <= uint32(n) {
		goto L
	}
	bc = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-n) << 52)
	if uint32(n) <= 19 {
		goto M
	}
	bd = base.F64_add(base.F64_sub(d, base.F64_add(w, bc)), float64(1))
N:
	ak = base.F64_mul(bd, ba)
i:
	j = ak
a:
	x = base.F64_div(base.F64_neg(j), base.F64_add(j, float64(2)))
d:
	if base.I64_reinterpret_f64(G) < 0 {
		goto O
	}
	be = x
P:
	al = be
	goto y
C:
	if 4626322721511309312 <= uint64(O) {
		goto Q
	}
	e = base.F64_add(p, p)
	an = base.I64_reinterpret_f64(e)
	y = base.I32_wrap_i64(int64(uint64(an)>>32)) & 2147483647
	if 1078159482 <= uint32(y) {
		goto R
	}
	if uint32(y) < 1071001155 {
		goto S
	}
	if 1072734897 < uint32(y) {
		goto j
	}
	if 0 <= an {
		goto T
	}
	H = float64(-1.9082149292705877e-10)
	T = -1
	I = base.F64_add(e, float64(0.6931471803691238))
k:
	aI = base.F64_sub(I, H)
	b = aI
	ac = base.F64_sub(base.F64_sub(I, aI), H)
	k = T
U:
	aJ = base.F64_mul(b, float64(0.5))
	q = base.F64_mul(b, aJ)
	aK = base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aL = base.F64_sub(float64(3), base.F64_mul(aK, aJ))
	aM = base.F64_mul(q, base.F64_div(base.F64_sub(aK, aL), base.F64_sub(float64(6), base.F64_mul(b, aL))))
	if k == 0 {
		goto V
	}
	u = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(aM, ac)), ac), q)
	switch k + 1 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
	aO = base.F64_reinterpret_i64(base.I64_extend_i32_u(k+1023) << 52)
	if 57 <= uint32(k) {
		goto Y
	}
	aQ = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-k) << 52)
	if uint32(k) <= 19 {
		goto Z
	}
	aR = base.F64_add(base.F64_sub(b, base.F64_add(u, aQ)), float64(1))
aa:
	ae = base.F64_mul(aR, aO)
l:
	r = ae
b:
	x = base.F64_sub(float64(1), base.F64_div(float64(2), base.F64_add(r, float64(2))))
	goto d
Q:
	x = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), p), float64(1))
	goto d
S:
	if uint32(y) < 1016070144 {
		ae = e
		goto l
	}
	b = e
	ac = float64(0)
	k = 0
	goto U
j:
	ar = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(e, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), e)))
	aH = base.F64_convert_i32_s(ar)
	H = base.F64_mul(aH, float64(1.9082149292705877e-10))
	T = ar
	I = base.F64_add(e, base.F64_mul(aH, float64(-0.6931471803691238)))
	goto k
R:
	if base.F64_ne(e, e) != 0 {
		ae = e
		goto l
	}
	if an < 0 {
		goto ab
	}
	if base.F64_gt(e, float64(709.782712893384)) == 0 {
		goto j
	}
	r = base.F64_mul(e, float64(8.98846567431158e+307))
	goto b
ab:
	r = float64(-1)
	goto b
T:
	H = float64(1.9082149292705877e-10)
	T = 1
	I = base.F64_add(e, float64(-0.6931471803691238))
	goto k
V:
	r = base.F64_sub(b, base.F64_sub(base.F64_mul(b, aM), q))
	goto b
X:
	if base.F64_lt(b, float64(-0.25)) != 0 {
		goto ac
	}
	aN = base.F64_sub(b, u)
	r = base.F64_add(base.F64_add(aN, aN), float64(1))
	goto b
W:
	r = base.F64_add(base.F64_mul(base.F64_sub(b, u), float64(0.5)), float64(-0.5))
	goto b
ac:
	r = base.F64_mul(base.F64_sub(u, base.F64_add(b, float64(0.5))), float64(-2))
	goto b
Y:
	ad = base.F64_add(base.F64_sub(b, u), float64(1))
	if k == 1024 {
		goto ad
	}
	aP = base.F64_mul(ad, aO)
ae:
	r = base.F64_add(aP, float64(-1))
	goto b
ad:
	aP = base.F64_mul(base.F64_add(ad, ad), float64(8.98846567431158e+307))
	goto ae
Z:
	aR = base.F64_add(base.F64_sub(float64(1), aQ), base.F64_sub(b, u))
	goto aa
D:
	f = base.F64_add(p, p)
	ao = base.I64_reinterpret_f64(f)
	z = base.I32_wrap_i64(int64(uint64(ao)>>32)) & 2147483647
	if 1078159482 <= uint32(z) {
		goto af
	}
	if uint32(z) < 1071001155 {
		goto ag
	}
	if 1072734897 < uint32(z) {
		goto m
	}
	if 0 <= ao {
		goto ah
	}
	J = float64(-1.9082149292705877e-10)
	U = -1
	K = base.F64_add(f, float64(0.6931471803691238))
n:
	aT = base.F64_sub(K, J)
	c = aT
	af = base.F64_sub(base.F64_sub(K, aT), J)
	l = U
ai:
	aU = base.F64_mul(c, float64(0.5))
	s = base.F64_mul(c, aU)
	aV = base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aW = base.F64_sub(float64(3), base.F64_mul(aV, aU))
	aX = base.F64_mul(s, base.F64_div(base.F64_sub(aV, aW), base.F64_sub(float64(6), base.F64_mul(c, aW))))
	if l == 0 {
		goto aj
	}
	v = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(aX, af)), af), s)
	switch l + 1 {
	case 0:
		goto ak
	default:
	case 2:
		goto al
	}
	aZ = base.F64_reinterpret_i64(base.I64_extend_i32_u(l+1023) << 52)
	if 57 <= uint32(l) {
		goto am
	}
	a1 = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-l) << 52)
	if uint32(l) <= 19 {
		goto an
	}
	a2 = base.F64_add(base.F64_sub(c, base.F64_add(v, a1)), float64(1))
ao:
	ah = base.F64_mul(a2, aZ)
o:
	i = ah
c:
	x = base.F64_div(i, base.F64_add(i, float64(2)))
	goto d
ag:
	if uint32(z) < 1016070144 {
		ah = f
		goto o
	}
	c = f
	af = float64(0)
	l = 0
	goto ai
m:
	as = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(f, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), f)))
	aS = base.F64_convert_i32_s(as)
	J = base.F64_mul(aS, float64(1.9082149292705877e-10))
	U = as
	K = base.F64_add(f, base.F64_mul(aS, float64(-0.6931471803691238)))
	goto n
af:
	if base.F64_ne(f, f) != 0 {
		ah = f
		goto o
	}
	if ao < 0 {
		goto ap
	}
	if base.F64_gt(f, float64(709.782712893384)) == 0 {
		goto m
	}
	i = base.F64_mul(f, float64(8.98846567431158e+307))
	goto c
ap:
	i = float64(-1)
	goto c
ah:
	J = float64(1.9082149292705877e-10)
	U = 1
	K = base.F64_add(f, float64(-0.6931471803691238))
	goto n
aj:
	i = base.F64_sub(c, base.F64_sub(base.F64_mul(c, aX), s))
	goto c
al:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto aq
	}
	aY = base.F64_sub(c, v)
	i = base.F64_add(base.F64_add(aY, aY), float64(1))
	goto c
ak:
	i = base.F64_add(base.F64_mul(base.F64_sub(c, v), float64(0.5)), float64(-0.5))
	goto c
aq:
	i = base.F64_mul(base.F64_sub(v, base.F64_add(c, float64(0.5))), float64(-2))
	goto c
am:
	ag = base.F64_add(base.F64_sub(c, v), float64(1))
	if l == 1024 {
		goto ar
	}
	a0 = base.F64_mul(ag, aZ)
as:
	i = base.F64_add(a0, float64(-1))
	goto c
ar:
	a0 = base.F64_mul(base.F64_add(ag, ag), float64(8.98846567431158e+307))
	goto as
an:
	a2 = base.F64_add(base.F64_sub(float64(1), a1), base.F64_sub(c, v))
	goto ao
F:
	if uint32(A) < 1016070144 {
		ak = g
		goto i
	}
	d = g
	ai = float64(0)
	n = 0
	goto H
g:
	at = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(g, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), g)))
	a3 = base.F64_convert_i32_s(at)
	L = base.F64_mul(a3, float64(1.9082149292705877e-10))
	V = at
	N = base.F64_add(g, base.F64_mul(a3, float64(-0.6931471803691238)))
	goto h
E:
	if base.F64_ne(g, g) != 0 {
		ak = g
		goto i
	}
	if ap < 0 {
		goto at
	}
	if base.F64_gt(g, float64(709.782712893384)) == 0 {
		goto g
	}
	j = base.F64_mul(g, float64(8.98846567431158e+307))
	goto a
at:
	j = float64(-1)
	goto a
G:
	L = float64(1.9082149292705877e-10)
	V = 1
	N = base.F64_add(g, float64(-0.6931471803691238))
	goto h
I:
	j = base.F64_sub(d, base.F64_sub(base.F64_mul(d, a8), t))
	goto a
K:
	if base.F64_lt(d, float64(-0.25)) != 0 {
		goto au
	}
	a9 = base.F64_sub(d, w)
	j = base.F64_add(base.F64_add(a9, a9), float64(1))
	goto a
J:
	j = base.F64_add(base.F64_mul(base.F64_sub(d, w), float64(0.5)), float64(-0.5))
	goto a
au:
	j = base.F64_mul(base.F64_sub(w, base.F64_add(d, float64(0.5))), float64(-2))
	goto a
L:
	aj = base.F64_add(base.F64_sub(d, w), float64(1))
	if n == 1024 {
		goto av
	}
	bb = base.F64_mul(aj, ba)
aw:
	j = base.F64_add(bb, float64(-1))
	goto a
av:
	bb = base.F64_mul(base.F64_add(aj, aj), float64(8.98846567431158e+307))
	goto aw
M:
	bd = base.F64_add(base.F64_sub(float64(1), bc), base.F64_sub(d, w))
	goto N
O:
	be = base.F64_neg(x)
	goto P
z:
	B = 0
	by = m.G1
	if by == 2 {
		goto ax
	}
	am = al
	au = B
	av = B
	aw = B
ay:
	bG = m.G1
	if bG == 2 {
		goto az
	}
	W = B
aA:
	bN = m.G1
	if bN == 0 {
		goto aB
	}
	D = au
	E = av
	Y = aw
aC:
	bQ = m.G1
	ay = 0
	if base.B2i32(bQ == ay)|base.B2i32(W == ay) != 0 {
		goto aD
	}
	o = D
aE:
	bT = m.G1
	if bT == 0 {
		goto aF
	}
	Z = E
aG:
	bU = m.G1
	if bU == 0 {
		goto aH
	}
aI:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(W == 1) != 0 {
		goto aJ
	}
e:
	bY = m.G1
	if bY == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aE = 1
	b8 = m.G1
	if b8 == aE {
		bf = al
		aG = aE
		goto f
	}
	aF = aD
	goto A
ax:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bC)))
	cl = *(*float64)(unsafe.Add(a, uint32(C)))
	bD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	am = cl
	au = bF
	av = bD
	aw = bE
	goto ay
q:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aC
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*float64)(unsafe.Add(a, uint32(F))) = am
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = Y
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	aD = 0
	goto p
az:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	W = bM
	goto aA
aB:
	bO = m.G0
	X = bO - 16
	m.G0 = X
	ax = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ax
	bP = *(*int32)(unsafe.Add(a, _consts[58]))
	D = ax
	E = bP
	Y = X
	goto aC
aD:
	m.StepsLeft = h - 1
	bR = Fn4462(m, D, E, 4, 20)
	a = m.M
	h = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aA = D
		aB = E
		aC = 0
		goto q
	}
	o = bR
	goto aE
aF:
	*(*float64)(unsafe.Add(a, uint32(o+12))) = am
	Z = base.B2i32(o == 0)
	goto aG
aH:
	if Z != 0 {
		goto e
	}
	if o&3 != 0 {
		goto e
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if bV&8 != 0 {
		goto e
	}
	goto aI
aJ:
	m.StepsLeft = h - 1
	Fn8431(m, o)
	a = m.M
	h = m.StepsLeft
	az = 1
	bX = m.G1
	if bX == az {
		aA = o
		aB = Z
		aC = az
		goto q
	}
	goto e
aK:
	m.G0 = Y + 16
	aD = o
	goto p
B:
	m.StepsLeft = h
	return aF
}
func Fn6145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, S, T, U, V, W, h, X, Y, Z, aa, ab, i, w, r, x int32
	var y, ac, ad, ae, af, ag, ah, ai, e, aj, C, D, ak, al, am, an int32
	var ao, E, ap, aq, s, F, ar, as, at, au, av, aw, ax, G, ay, az int32
	var z, aA, H, aB, aC, I, aD, aE, aF, aG, aH, aI, aJ, J, aK, aL int32
	var aM, K, aN, c, aO, aP, A, L, f, d, N, aQ, aR, t, aS, aT int32
	var O, aU, g, aV, B, aW, aX, aY, aZ, j, a0, a1, P, u, a2, a3 int32
	var a4, Q, a5, R, a6, k, l, n, o, p, a7, a8, a9, ba, bb, bc int32
	var q, bd, be, bf int32
	v = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	i = l0
	w = l1
	r = l2
	x = v
	y = v
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	e = v
f:
	aj = m.G1
	C = 0
	if base.B2i32(aj == C)|base.B2i32(e == C) != 0 {
		goto g
	}
	c = y
h:
	aO = m.G1
	aP = m.G1
	if aP != 0 {
		goto i
	}
	A = base.B2i32(i <= 0)
j:
	if A != 0 {
		goto k
	}
	L = 1
l:
	if L != 0 {
		goto m
	}
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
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
	h = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = X
	w = ab
	r = Y
	x = Z
	y = aa
	goto d
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = p
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = o
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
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
	D = 0
	ak = m.G1
	if ak == 2 {
		goto p
	}
	s = i
	F = D
q:
	ar = m.G1
	if ar == 2 {
		goto r
	}
	G = D
s:
	ay = m.G1
	if ay == 0 {
		goto t
	}
	z = F
u:
	aA = m.G1
	H = 0
	if base.B2i32(aA == H)|base.B2i32(G == H) != 0 {
		goto v
	}
	I = s
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aN = m.G1
	if aN == 1 {
		k = i
		l = w
		n = x
		o = y
		p = 0
		goto a
	}
	c = K
	goto h
p:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 8
	ao = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	aq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	s = ap
	F = aq
	goto q
y:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = s
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = z
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 8
	K = 0
	goto b
r:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	G = ax
	goto s
t:
	az = *(*int32)(unsafe.Add(a, _consts[59]))
	z = az
	goto u
v:
	m.StepsLeft = b - 1
	aB = Fn3063(m, z, s)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		goto y
	}
	I = aB
	goto w
x:
	K = I
	goto b
i:
	A = x
	goto j
k:
	L = aO
	goto l
m:
	f = i
	d = w
	N = A
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = m.G1
	if aQ == 0 {
		goto A
	}
	t = N
B:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	g = t
D:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
F:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	j = g
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	u = j
J:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	Q = u
L:
	a5 = m.G1
	if a5 == 0 {
		goto M
	}
N:
	goto n
A:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aR
	goto B
C:
	m.StepsLeft = b - 1
	aT = Fn6090(m, r, t)
	a = m.M
	b = m.StepsLeft
	O = 1
	aU = m.G1
	if aU == O {
		k = f
		l = d
		n = t
		o = c
		p = O
		goto a
	}
	g = aT
	goto D
E:
	B = 1
	m.StepsLeft = b - 1
	Fn8722(m, r, g, 0, B, B)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == B {
		k = f
		l = d
		n = g
		o = c
		p = 2
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	aY = Fn7929(m, g)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		k = f
		l = d
		n = g
		o = c
		p = 3
		goto a
	}
	j = aY
	goto H
I:
	if j&1 != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	a1 = Fn7945(m, j)
	a = m.M
	b = m.StepsLeft
	P = a1
P:
	u = P
	goto J
O:
	P = j<<8 | 14
	goto P
K:
	m.StepsLeft = b - 1
	a3 = Fn3077(m, c, u)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		k = f
		l = d
		n = u
		o = c
		p = 4
		goto a
	}
	Q = a3
	goto L
M:
	R = f - 1
	if R != 0 {
		f = R
		d = d + 4
		N = Q
		goto z
	}
	goto N
o:
	m.StepsLeft = b
	return c
}
func Fn6193(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aN, aO, aP, aQ, aR, Q, aS, aT, aU, u, ae, e, aV, aW, aX int32
	var aY, aZ, a0, a1, k, a2, a3, v, a4, af, a5, a6, a7, a8, a9, ag int32
	var ba, bb, w, R, bc, bd, be, bf, bg, bh, bi, bj, ah, bk, bl, ai int32
	var bm, bn, bo, bp, bq, br, bs, aj, bt, bu, bv, ak, bw, c, bx, l int32
	var by, al, am, S, bz, x, bA, bB, bC, bD, bE, y, bF, bG, bH, bI int32
	var d, an, ao, z, bJ, bK, bL, bM, bN, bO, bP, g, bQ, bR, ap, bS int32
	var n, h, bT, aq, bU, ar, bV, bW, i, bX, as, bY, T, at, U, A int32
	var bZ, b0, au, b1, B, b2, C, V, b3, b4, b5, o, p, b6, b7, b8 int32
	var D, b9, ca, cb, cc, av, aw, ax, cd, ce, W, cf, cg, ch, q, r int32
	var s, t, ci, cj, ck, cl, cm, cn, E, co, cp, cq, ay, az, cr, aA int32
	var cs, aB, aC, ct, cu, X, f, j, cv, aD, cw, cx, cy, cz, cA, aE int32
	var cB, cC, F, aF, cD, Y, cE, cF, cG, cH, cI, cJ, cK, cL, aG, cM int32
	var cN, Z, cO, aH, cP, cQ, aa, cR, cS, cT, cU, cV, cW, aI, cX, cY int32
	var cZ, aJ, c0, aK, c1, G, c2, aL, ab, aM, H, I, J, c3, c4, ac int32
	var c5, c6, c7, K, L, N, O, c8, c9, da, db, dc, dd, ad, de, df int32
	var dg int32
	P = 0
	aN = m.G1
	if aN == 2 {
		goto j
	}
	u = l0
	ae = P
	e = P
k:
	aV = m.G1
	if aV == 2 {
		goto l
	}
	k = P
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	v = ae
o:
	a4 = m.G1
	af = 0
	if base.B2i32(a4 == af)|base.B2i32(k == af) != 0 {
		goto p
	}
	c = u
q:
	bx = m.G1
	if bx != 0 {
		goto r
	}
	l = base.B2i32(c == 0)
s:
	by = m.G1
	if by == 0 {
		goto t
	}
	S = l
u:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	aA = S
w:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	f = aA
	j = e
y:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	aK = c
A:
	c1 = m.G1
	if c1 == 0 {
		goto B
	}
	H = aK
	I = f
	J = j
c:
	c3 = m.G1
	if c3 == 0 {
		goto C
	}
	ac = H
D:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	c7 = m.G1
	if c7 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 12
	aR = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	aT = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	u = aS
	ae = aU
	e = aT
	goto k
b:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = O
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = K
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = N
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 12
	m.StepsLeft = b
	return 0
l:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	k = a1
	goto m
n:
	a3 = *(*int32)(unsafe.Add(a, _consts[60]))
	v = a3
	goto o
p:
	a5 = m.G1
	if a5 == 2 {
		goto H
	}
	w = u
	R = v
I:
	bc = m.G1
	bd = m.G1
	if bd == 2 {
		goto J
	}
	ah = 0
K:
	if base.B2i32(bc == 0)|base.B2i32(ah == 0) != 0 {
		goto L
	}
	ai = w
M:
	bm = m.G1
	if bm == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bw = m.G1
	if bw == 1 {
		K = u
		L = v
		N = e
		O = 0
		goto b
	}
	c = ak
	goto q
H:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 8
	a9 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(ag)))
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	w = ba
	R = bb
	goto I
O:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = w
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = R
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 8
	ak = 0
	goto d
J:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ah = bj
	goto K
L:
	m.StepsLeft = b - 1
	bk = Fn8485(m, w, R, 2)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto O
	}
	ai = bk
	goto M
N:
	ak = ai
	goto d
r:
	l = v
	goto s
t:
	if l != 0 {
		H = c
		I = l
		J = e
		goto c
	}
	if c&3 != 0 {
		H = c
		I = l
		J = e
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = base.B2i32(al&31 != 5)
	if al&31 != 5 {
		H = c
		I = am
		J = e
		goto c
	}
	S = am
	goto u
v:
	x = 0
	bA = m.G1
	if bA == 2 {
		goto P
	}
	d = c
	an = x
	ao = x
	z = x
Q:
	bJ = m.G1
	if bJ == 2 {
		goto R
	}
	g = x
S:
	bQ = m.G1
	if bQ == 0 {
		goto T
	}
	n = an
	h = ao
U:
	bT = m.G1
	if n != 0 {
		goto V
	}
	aq = 1
W:
	if aq != 0 {
		goto X
	}
	U = n
	A = z
Y:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 1) != 0 {
		goto Z
	}
	B = U
aa:
	b2 = m.G1
	if b2 == 0 {
		goto ab
	}
	C = B
	V = A
e:
	b3 = m.G1
	if b3 == 0 {
		goto ac
	}
	o = C
	p = V
ad:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 2) != 0 {
		goto ae
	}
	D = d
af:
	b9 = m.G1
	if b9 == 0 {
		goto ag
	}
ah:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 3) != 0 {
		goto ai
	}
aj:
	cc = m.G1
	if cc == 0 {
		goto ak
	}
	av = D
	aw = o
	ax = p
al:
	cd = m.G1
	if cd == 0 {
		goto am
	}
	W = av
an:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 4) != 0 {
		goto ao
	}
ap:
	ch = m.G1
	if ch == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = 1
	cr = m.G1
	if cr == az {
		K = c
		L = S
		N = e
		O = az
		goto b
	}
	aA = ay
	goto w
P:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = bF
	an = bI
	ao = bG
	z = bH
	goto Q
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = t
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = s
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	ay = 0
	goto f
R:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	g = bP
	goto S
T:
	bR = m.G0
	ap = bR - 16
	m.G0 = ap
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	n = base.B2i32(uint32(bS&532676608) < 12582912)
	h = ap
	goto U
V:
	aq = bT
	goto W
X:
	bU = m.G1
	ar = 0
	if base.B2i32(bU == ar)|base.B2i32(g == ar) != 0 {
		goto ar
	}
	i = n
as:
	bX = m.G1
	if bX == 0 {
		goto at
	}
	at = z
au:
	U = i
	A = at
	goto Y
ar:
	m.StepsLeft = b - 1
	bV = Fn4285(m, d)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		q = d
		r = n
		s = z
		t = 0
		goto a
	}
	i = bV
	goto as
at:
	as = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bY = base.B2i32(as != 1)
	if as != 1 {
		C = i
		V = bY
		goto e
	}
	m.StepsLeft = b - 1
	T = Fn3565(m, i)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		C = i
		V = T
		goto e
	}
	at = T
	goto au
Z:
	m.StepsLeft = b - 1
	b0 = Fn7615(m, d)
	a = m.M
	b = m.StepsLeft
	au = 1
	b1 = m.G1
	if b1 == au {
		q = d
		r = U
		s = A
		t = au
		goto a
	}
	B = b0
	goto aa
ab:
	if B == 0 {
		av = d
		aw = B
		ax = A
		goto al
	}
	m.G0 = h + 16
	ay = d
	goto f
ac:
	b4 = *(*int32)(unsafe.Add(a, _consts[49]))
	b5 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	o = b5
	p = b4
	goto ad
ae:
	m.StepsLeft = b - 1
	b7 = Fn7660(m, d)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		q = d
		r = o
		s = p
		t = 2
		goto a
	}
	D = b7
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16997357, h)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		q = D
		r = o
		s = p
		t = 3
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ce = *(*int32)(unsafe.Add(a, _consts[8]))
	W = ce
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16868077, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		q = W
		r = aw
		s = ax
		t = 4
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aB == 0 {
		goto av
	}
	aC = c + 16
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ct&32 != 0 {
		goto aw
	}
	X = aC
ax:
	f = aB + X
	j = X
	goto y
av:
	m.StepsLeft = b
	return 0
aw:
	cu = *(*int32)(unsafe.Add(a, uint32(aC)))
	X = cu
	goto ax
z:
	aD = 0
	cw = m.G1
	if cw == 2 {
		goto ay
	}
	F = c
	aF = aD
az:
	cD = m.G1
	if cD != 0 {
		goto aA
	}
	Y = 0
aB:
	cE = m.G1
	cF = m.G1
	if cF == 2 {
		goto aC
	}
	aG = aD
aD:
	if base.B2i32(cE == 0)|base.B2i32(aG == 0) != 0 {
		goto aE
	}
	Z = F
aF:
	cO = m.G1
	if cO == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c0 = m.G1
	if c0 == 1 {
		K = c
		L = f
		N = j
		O = 2
		goto b
	}
	aK = aJ
	goto A
aH:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = F
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = Y
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 8
	aJ = 0
	goto g
ay:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aE)))
	cC = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	F = cB
	aF = cC
	goto az
aA:
	Y = aF
	goto aB
aC:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aG = cL
	goto aD
aE:
	m.StepsLeft = b - 1
	cM = Fn3568(m, F)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aH
	}
	Z = cM
	goto aF
aG:
	if Z < 0 {
		aa = Y
		goto h
	}
	aH = Z & 16777215
	cP = *(*int32)(unsafe.Add(a, _consts[29]))
	if cP <= aH {
		aa = 0
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aH<<4)+uint32(_consts[31])))
	aa = cQ
h:
	aJ = aa
	goto g
B:
	if uint32(f) <= uint32(j) {
		ab = j
		goto i
	}
	G = j
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if c2 != 47 {
		ab = G
		goto i
	}
	aL = G + 1
	if aL != f {
		G = aL
		goto aI
	}
	ab = f
i:
	if ab == f {
		goto aJ
	}
	aM = 0
aK:
	m.StepsLeft = b
	return aM
aJ:
	aM = 6
	goto aK
C:
	c4 = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = c4
	goto D
E:
	m.StepsLeft = b - 1
	Fn3993(m, ac, 16856707, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		K = ac
		L = I
		N = J
		O = 3
		goto b
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6249(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, L, N, O, P, Q, i, R, S, T, U, e, g, v, o, V int32
	var W, X, Y, Z, aa, ab, p, ac, ad, f, ae, w, af, ag, d, ah int32
	var x, ai, y, aj, z, ak, al, A, am, q, an, B, r, s, C, ao int32
	var h, ap, aq, j, ar, as, D, at, au, k, t, u, av, aw, E, ax int32
	var c, ay, F, G, H, I, J, az, aA, aB, aC, aD, aE, l, aF, aG int32
	var aH int32
	var aI, K int64
	n = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	e = l0
	g = l1
	v = n
	o = n
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	p = n
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	f = v
i:
	ae = m.G1
	w = 0
	if base.B2i32(ae == w)|base.B2i32(p == w) != 0 {
		goto j
	}
	d = o
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	k = e
	t = f
	u = d
m:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	c = k
o:
	ay = m.G1
	if ay == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = R
	g = U
	v = S
	o = T
	goto e
c:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = J
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = I
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 16
	m.StepsLeft = b
	return 0
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	p = ab
	goto g
h:
	ad = *(*int32)(unsafe.Add(a, uint32(e+128)))
	f = ad
	goto i
j:
	m.StepsLeft = b - 1
	af = Fn4592(m, 8)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		G = e
		H = f
		I = o
		J = 0
		goto c
	}
	d = af
	goto k
l:
	x = f + 20
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	y = f + 28
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aj
	z = f + 16
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if ak == 0 {
		goto q
	}
r:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	aI = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g+36))) = aI
	am = m.G0
	q = am - 16
	m.G0 = q
	if d == A {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[54]))
	if an != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn9849(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = q + 16
	as = *(*int32)(unsafe.Add(a, uint32(e+216)))
	*(*int32)(unsafe.Add(a, uint32(g+32))) = as
	D = e + 168
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	au = *(*int32)(unsafe.Add(a, uint32(e+204)))
	k = au
	t = D
	u = at
	goto m
q:
	al = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	goto r
s:
	B = *(*int32)(unsafe.Add(a, _consts[43]))
	if B == 0 {
		goto t
	}
	h = B
u:
	if h == 0 {
		j = h
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[61]))
	if ap != 0 {
		j = h
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h+328)))
	m.StepsLeft = b - 1
	Fn4538(m, aq, d)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	ar = Fn4448(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, ar, d)
	a = m.M
	b = m.StepsLeft
	goto b
t:
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = r
	s = 0
	if r == s {
		j = s
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if C == 0 {
		j = s
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(C+12)))
	h = ao
	goto u
n:
	m.StepsLeft = b - 1
	aw = Fn5868(m, k, 114, 56)
	a = m.M
	b = m.StepsLeft
	E = 1
	ax = m.G1
	if ax == E {
		G = k
		H = t
		I = u
		J = E
		goto c
	}
	c = aw
	goto o
p:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = K
	*(*int64)(unsafe.Add(a, uint32(c+12))) = K
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 29184
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c+48))) = F
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c
	*(*int32)(unsafe.Add(a, uint32(c+24))) = F
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(g+44))) = u
	m.StepsLeft = b
	return g
}
func Fn6253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, u, v, w, x, y, c, z, A, B, C, D, E, F, g, l int32
	var f, h, i, j, o, G, H, I, J, K, L, N, p, O, P, k int32
	var Q, q, R, S, b, T, r, s, U, V, W, X, Y, Z, aa, ab int32
	var d, ac, ad, ae int32
	var t, af, ag, ah, ai, aj, ak, al, am int64
	n = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	g = l0
	l = l1
	f = l2
	h = l3
	i = l4
	j = l5
	o = n
b:
	G = m.G1
	if G == 2 {
		goto c
	}
	p = n
d:
	O = m.G1
	if O == 0 {
		goto e
	}
	k = o
f:
	Q = m.G1
	q = 0
	if base.B2i32(Q == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	b = k
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 28
	y = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = z
	l = A
	f = B
	h = C
	i = D
	j = E
	o = F
	goto b
j:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 28
	m.StepsLeft = e
	return 0
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	p = N
	goto d
e:
	P = *(*int32)(unsafe.Add(a, uint32(g+204)))
	k = P
	goto f
g:
	m.StepsLeft = e - 1
	R = Fn5868(m, k, 41, 76)
	a = m.M
	e = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto j
	}
	b = R
	goto h
i:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = t
	*(*int64)(unsafe.Add(a, uint32(b+12))) = t
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 10496
	af = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l
	r = g + 208
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U&32767 | V<<15
	ah = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+28))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = al
	am = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b+68))) = am
	m.StepsLeft = e
	return b
}
func Fn6268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, E, F, G, H, I, f, J, K, L, N, O, d, l, e, n int32
	var q, P, Q, R, S, T, U, V, o, W, X, r, s, h, i, t int32
	var u, Y, v, Z, aa, ab, w, p, ac, ad, j, ae, af, x, ag, b int32
	var ah, y, z, ai, aj, A, B, C, ak, al, am, an, ao, ap, g, aq int32
	var ar, as int32
	var D, at, au int64
	k = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	d = l0
	l = l1
	e = l2
	n = k
	q = k
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	o = k
e:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto f
	}
	r = d + 224
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	h = r
	i = s
	t = base.B2i32(s&8 == 0)
g:
	if t != 0 {
		goto h
	}
	u = 1
i:
	if u != 0 {
		goto j
	}
	p = i
k:
	ac = m.G1
	if ac == 0 {
		goto l
	}
	j = h
m:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(o == 1) != 0 {
		goto n
	}
	b = j
o:
	ah = m.G1
	if ah == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 20
	I = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d = J
	l = K
	e = L
	n = N
	q = O
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = C
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 20
	m.StepsLeft = c
	return 0
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	o = V
	goto e
f:
	h = n
	i = q
	t = n
	goto g
h:
	u = W
	goto i
j:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(o == v) != 0 {
		goto q
	}
r:
	aa = m.G1
	if aa != 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	w = ab
t:
	p = w
	goto k
q:
	m.StepsLeft = c - 1
	Fn6219(m, d, e, 16791318)
	a = m.M
	c = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		A = h
		B = i
		C = 0
		goto a
	}
	goto r
s:
	w = i
	goto t
l:
	ad = *(*int32)(unsafe.Add(a, uint32(d+204)))
	j = ad
	goto m
n:
	m.StepsLeft = c - 1
	af = Fn5868(m, j, 29, 40)
	a = m.M
	c = m.StepsLeft
	x = 1
	ag = m.G1
	if ag == x {
		A = j
		B = p
		C = x
		goto a
	}
	b = af
	goto o
p:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = D
	*(*int64)(unsafe.Add(a, uint32(b+12))) = D
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 7424
	at = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = at
	au = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = au
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(p)>>6) & 3
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 0
	y = d + 208
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = z
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai&32767 | aj<<15
	m.StepsLeft = c
	return b
}
func Fn6277(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ax, ay, az, aA, aB, N, aC, aD, g, O, aE, aF, aG, aH, aI int32
	var aJ, aK, P, aL, Q, aM, aN, t, u, aO, v, w, l, R, S, h int32
	var i, T, aP, x, U, aQ, V, W, aR, y, X, aS, Y, Z, n, z int32
	var aT, aU, aV, A, aa, aW, B, ab, aX, ac, o, C, aY, ad, f, aZ int32
	var a0, a1, a2, a3, d, a4, a5, a6, a7, a8, a9, ba, bb, bc, c, j int32
	var D, p, E, ae, af, ag, F, bd, be, bf, bg, bh, bi, bj, G, bk int32
	var bl, ah, bm, bn, bo, ai, aj, bp, bq, q, r, H, I, br, ak, bs int32
	var bt, al, bu, am, bv, bw, an, bx, by, bz, s, J, K, L, bA, bB int32
	var ao, bC, ap, bD, aq, ar, as, at, au, bE, bF, bG, bH, bI, bJ, e int32
	var bK, bL, bM, bN, av, bO, bP, bQ, bR, bS, bT, bU, aw, bV, bW, bX int32
	k = 0
	ax = m.G1
	if ax == 2 {
		goto g
	}
	g = l0
	O = k
h:
	aE = m.G1
	if aE == 2 {
		goto i
	}
	P = k
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	t = k
	u = k
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	C = O
n:
	aY = m.G1
	ad = 0
	if base.B2i32(aY == ad)|base.B2i32(P == ad) != 0 {
		goto o
	}
p:
	av = C
q:
	bO = m.G1
	if bO == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 8
	aB = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = aC
	O = aD
	goto h
s:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = g
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = C
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
	m.StepsLeft = b
	return 0
i:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	P = aK
	goto j
k:
	Q = *(*int32)(unsafe.Add(a, uint32(g+128)))
	aM = *(*int32)(unsafe.Add(a, uint32(Q)))
	aN = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	t = aN
	u = aM
	goto l
m:
	if t == 0 {
		goto t
	}
	v = t
	w = u
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if uint32(l) < 2 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if l != 0 {
		v = l
		w = R
		goto u
	}
	h = 0
	i = R
c:
	if uint32(i) < 2 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if T <= 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	x = aP
	U = T
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if aQ == 129 {
		goto x
	}
	V = U - 1
	if V != 0 {
		x = x + 4
		U = V
		goto w
	}
d:
	if uint32(h) < 2 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if W <= 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	y = aR
	X = W
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if aS == 129 {
		goto z
	}
	Y = X - 1
	if Y != 0 {
		y = y + 4
		X = Y
		goto y
	}
a:
	C = 0
	goto n
A:
	Z = *(*int32)(unsafe.Add(a, uint32(g+236)))
	n = 0
	if Z == n {
		o = n
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(z+86))))
	if aT&32 != 0 {
		goto B
	}
	A = z
C:
	aa = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if aa == 0 {
		o = n
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A+24)))
	B = aW
	ab = aa
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 129 != aX {
		goto E
	}
	o = 1
b:
	if o != 0 {
		av = S
		goto q
	}
	goto a
t:
	h = 0
	i = u
	goto c
v:
	S = 1
	if l == S {
		goto A
	}
	h = v
	i = w
	goto c
x:
	m.StepsLeft = b
	return 1
z:
	m.StepsLeft = b
	return 1
B:
	aU = *(*int32)(unsafe.Add(a, uint32(z+108)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	A = aV
	goto C
E:
	ac = ab - 1
	if ac != 0 {
		B = B + 4
		ab = ac
		goto D
	}
	o = n
	goto b
o:
	f = 0
	aZ = m.G1
	if aZ == 2 {
		goto F
	}
	c = g
	j = f
	D = 16957721
	p = f
	E = f
	ae = f
	af = f
	ag = f
	F = f
G:
	bd = m.G1
	if bd == 2 {
		goto H
	}
	G = f
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	q = j
	r = ae
	H = af
	I = ag
K:
	br = m.G1
	ak = 0
	if base.B2i32(br == ak)|base.B2i32(G == ak) != 0 {
		goto L
	}
	al = q
M:
	bu = m.G1
	if bu == 0 {
		goto N
	}
	s = c
	J = al
	K = E
	L = F
O:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(G == 1) != 0 {
		goto P
	}
	ap = s
Q:
	bD = m.G1
	if bD == 0 {
		goto R
	}
e:
	bN = m.G1
	if bN == 1 {
		goto s
	}
	goto p
F:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 36
	a3 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = a4
	j = bc
	D = a5
	p = a6
	E = a7
	ae = a8
	af = a9
	ag = ba
	F = bb
	goto G
f:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = au
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = at
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 36
	goto e
H:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	G = bj
	goto I
J:
	bl = m.G0
	ah = bl - 16
	m.G0 = ah
	if j != 0 {
		goto S
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bo = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ai = bn - bo
	aj = c + 144
T:
	bp = *(*int32)(unsafe.Add(a, uint32(aj)))
	bq = *(*int32)(unsafe.Add(a, uint32(c+180)))
	q = bq
	r = ah
	H = ai
	I = bp
	goto K
S:
	bm = *(*int32)(unsafe.Add(a, uint32(j+12)))
	ai = bm
	aj = j + 8
	goto T
L:
	m.StepsLeft = b - 1
	bs = Fn5032(m, q)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		aq = c
		ar = q
		as = E
		at = F
		au = 0
		goto f
	}
	al = bs
	goto M
N:
	am = c + 240
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	bw = bv | 4096
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	an = c + 260
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	by = *(*int32)(unsafe.Add(a, uint32(c+152)))
	bz = *(*int32)(unsafe.Add(a, uint32(c+156)))
	s = bz
	J = an
	K = bx
	L = by
	goto O
P:
	m.StepsLeft = b - 1
	bB = Fn3992(m, K, L, I, H, s, D, p)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bC = m.G1
	if bC == ao {
		aq = s
		ar = J
		as = K
		at = L
		au = ao
		goto f
	}
	ap = bB
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(J))) = ap
	m.G0 = r + 16
	goto e
r:
	m.StepsLeft = b
	return av
}
func Fn6293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, v, w, x, y, e, z, A, B, f, d, b, C, D, E, F int32
	var G, H, I, i, J, K, j, k, l, L, N, n, o, p, O, P int32
	var Q, q, r, s, R, S, g, T, t, U, V, W, X, Y, Z, aa int32
	var ab, h, ac, ad, ae int32
	var af, ag int64
	u = m.G1
	if u == 2 {
		goto a
	}
	f = l0
	d = l1
	b = l5
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	i = 0
d:
	J = m.G1
	if J == 0 {
		goto e
	}
	g = d
f:
	T = m.G1
	t = 0
	if base.B2i32(T == t)|base.B2i32(i == t) != 0 {
		goto g
	}
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 12
	y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = z
	d = A
	b = B
	goto b
j:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 12
	m.StepsLeft = c
	return 0
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = I
	goto d
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b - -64))))
	if K&4 != 0 {
		goto k
	}
	j = l3
l:
	k = 0
	if d == k {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+32)))
	N = *(*int32)(unsafe.Add(a, uint32(d+28)))
	n = L
	o = N
n:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = n
	*(*int32)(unsafe.Add(a, uint32(b+32))) = o
	if l4 == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4+24)))
	P = *(*int32)(unsafe.Add(a, uint32(l4+28)))
	Q = *(*int32)(unsafe.Add(a, uint32(l4+32)))
	q = P
	r = O
	s = Q
p:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+44))) = j
	*(*int32)(unsafe.Add(a, uint32(b+40))) = r
	*(*int32)(unsafe.Add(a, uint32(b+28))) = s
	*(*int32)(unsafe.Add(a, uint32(b+36))) = q
	af = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ag
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R&32767 | S<<15
	m.StepsLeft = c
	return b
q:
	g = b + 4
	goto f
k:
	if l3 != 0 {
		goto q
	}
	j = 42
	goto l
m:
	l = 0
	n = l
	o = l
	goto n
o:
	p = 0
	q = k
	r = p
	s = p
	goto p
g:
	m.StepsLeft = c - 1
	Fn6219(m, f, g, 16790301)
	a = m.M
	c = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto j
	}
	goto h
i:
	m.StepsLeft = c
	return b
}
func Fn6313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, E, F, G, H, I, f, J, K, L, N, O, g, l, d, e int32
	var r, P, Q, R, S, T, U, V, n, W, i, X, s, o, Y, t int32
	var u, Z, aa, p, ab, v, ac, w, j, ad, ae, k, af, ag, x, ah int32
	var b, ai, y, z, aj, ak, A, B, C, al, am, an, ao, ap, aq, h int32
	var ar, as, at int32
	var D, au, av int64
	q = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	g = l0
	l = l1
	d = l2
	e = l3
	r = q
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	n = q
f:
	W = m.G1
	if W != 0 {
		goto g
	}
	i = base.B2i32(d == 0)
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	o = i
j:
	Y = m.G1
	t = 0
	if base.B2i32(Y == t)|base.B2i32(n == t) != 0 {
		goto k
	}
	p = o
l:
	ab = m.G1
	if ab == 0 {
		j = p
		goto a
	}
	v = p
m:
	ac = m.G1
	if ac != 0 {
		goto n
	}
	w = 0
o:
	j = w
a:
	ad = m.G1
	if ad == 0 {
		goto p
	}
	k = d
q:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	b = k
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 20
	I = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = J
	l = O
	d = K
	e = L
	r = N
	goto d
b:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = C
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 20
	m.StepsLeft = c
	return 0
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	n = V
	goto f
g:
	i = r
	goto h
i:
	if i != 0 {
		v = i
		goto m
	}
	s = -1
	if d == 3777 {
		j = s
		goto a
	}
	o = s
	goto j
k:
	u = 0
	m.StepsLeft = c - 1
	Z = Fn6265(m, g, d, u, e)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		A = d
		B = o
		C = u
		goto b
	}
	p = Z
	goto l
n:
	w = v
	goto o
p:
	ae = *(*int32)(unsafe.Add(a, uint32(g+204)))
	k = ae
	goto q
r:
	m.StepsLeft = c - 1
	ag = Fn5868(m, k, 106, 36)
	a = m.M
	c = m.StepsLeft
	x = 1
	ah = m.G1
	if ah == x {
		A = k
		B = j
		C = x
		goto b
	}
	b = ag
	goto s
t:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = D
	*(*int64)(unsafe.Add(a, uint32(b+12))) = D
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 27136
	au = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = au
	av = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = av
	*(*int32)(unsafe.Add(a, uint32(b+32))) = j
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	y = g + 208
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = z
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj&32767 | ak<<15
	m.StepsLeft = c
	return b
}
func Fn6335(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, K, L, N, O, P, o, Q, R, S, i, d, v, T, U, V int32
	var W, X, Y, Z, p, aa, w, x, q, y, ab, z, j, ac, k, r int32
	var f, A, ad, l, B, C, ae, D, E, e, af, ag, n, s, ah, F int32
	var ai, g, c, aj, t, ak, G, al, H, I, J, am, an, ao, ap, aq int32
	var ar, u, as, at, au int32
	h = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	i = l0
	d = l1
	v = h
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	p = h
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	x = h
	q = v
	y = h
i:
	ab = m.G1
	if ab == 0 {
		goto j
	}
	n = d
	s = q
k:
	ah = m.G1
	F = 0
	if base.B2i32(ah == F)|base.B2i32(p == F) != 0 {
		goto l
	}
m:
	g = n
	c = s
a:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	t = g
o:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
b:
	m.StepsLeft = b
	return
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	i = Q
	d = R
	v = S
	goto e
c:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = J
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
	m.StepsLeft = b
	return
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	p = Z
	goto g
h:
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = w
	q = 0
	y = base.B2i32(w&32512 == 20224)
	goto i
j:
	if y != 0 {
		goto q
	}
	k = d
	r = x
	f = q
r:
	switch int32(uint32(r)>>8)&127 - 76 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		l = k
		B = r
	}
u:
	if B&32512 != 11008 {
		g = l
		c = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if C != 0 {
		goto v
	}
	D = l
w:
	E = D + 24
x:
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	if e == 0 {
		g = e
		c = f
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af&32512 != 11520 {
		g = e
		c = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if ag != 0 {
		g = e
		c = f
		goto a
	}
	n = e + 4
	s = f
	goto k
q:
	z = *(*int32)(unsafe.Add(a, uint32(d+28)))
	j = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if j == 0 {
		g = j
		c = z
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	k = j
	r = ac
	f = z
	goto r
s:
	A = *(*int32)(unsafe.Add(a, uint32(k+28)))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	l = A
	B = ad
	goto u
t:
	E = k + 28
	goto x
v:
	ae = *(*int32)(unsafe.Add(a, uint32(C+28)))
	D = ae
	goto w
l:
	m.StepsLeft = b - 1
	Fn6219(m, i, n, 16791280)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		H = n
		I = s
		J = 0
		goto c
	}
	goto m
n:
	if c == 0 {
		goto b
	}
	t = c + 4
	goto o
p:
	m.StepsLeft = b - 1
	Fn6219(m, i, t, 16791244)
	a = m.M
	b = m.StepsLeft
	G = 1
	al = m.G1
	if al == G {
		H = t
		I = c
		J = G
		goto c
	}
	goto b
	goto b
}
func Fn6338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, j, I, J, c, f, d, u, K, k, v, L, w, x, N, g int32
	var y, O, z, l, n, P, o, Q, A, B, p, C, D, q, h, R int32
	var E, F, S, G, r, T, H, U, s, t, V, e int32
	i = *(*int32)(unsafe.Add(b, uint32(l0+128)))
	j = *(*int32)(unsafe.Add(b, uint32(i+4)))
	if 2 <= uint32(j) {
		goto g
	}
	A = j
h:
	B = 0
	if A != 1 {
		e = B
		goto a
	}
	if uint32(l1) < 3904 {
		goto c
	}
	if l1&14 != 0 {
		goto c
	}
	if 4294967285 < uint32(int32(uint32(l1)>>4)-253) {
		e = B
		goto a
	}
c:
	p = 0
	C = *(*int32)(unsafe.Add(b, uint32(l0+236)))
	if C == p {
		s = p
		goto d
	}
	D = C
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 4
	h = *(*int32)(unsafe.Add(b, uint32(D+q)))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(h+84))))
	E = R & 31
	if base.B2i32(uint32(q) <= uint32(E-q))&base.B2i32(E != 2) != 0 {
		s = p
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(h+8)))
	if F == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(h+24)))
	G = F
	r = S
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = *(*int32)(unsafe.Add(b, uint32(r)))
	if l1 != T {
		goto k
	}
	s = 1
d:
	m.StepsLeft = a
	return s
a:
	m.StepsLeft = a
	return e
l:
	t = 1
	if l2 == 0 {
		e = t
		goto a
	}
	if c == 0 {
		e = t
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = V + g
	e = t
	goto a
g:
	I = *(*int32)(unsafe.Add(b, uint32(i+8)))
	J = *(*int32)(unsafe.Add(b, uint32(i)))
	c = I
	f = j
	d = J
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < 2 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(d+4)))
	if u <= 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)))
	k = K
	v = u
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = *(*int32)(unsafe.Add(b, uint32(k)))
	if l1 == L {
		goto o
	}
	w = v - 1
	if w != 0 {
		k = k + 4
		v = w
		goto n
	}
e:
	x = *(*int32)(unsafe.Add(b, uint32(f+4)))
	if 0 < x {
		goto p
	}
q:
	l = *(*int32)(unsafe.Add(b, uint32(f+12)))
	n = 0
	if l2 == n {
		o = n
		goto f
	}
	if c == 0 {
		o = n
		goto f
	}
	P = *(*int32)(unsafe.Add(b, uint32(c+12)))
	o = P
f:
	Q = *(*int32)(unsafe.Add(b, uint32(d+12)))
	if 1 < uint32(l) {
		c = o
		f = l
		d = Q
		goto m
	}
	A = l
	goto h
o:
	m.StepsLeft = a
	return 1
p:
	N = *(*int32)(unsafe.Add(b, uint32(f)))
	g = 0
	y = x
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(g+N)))
	if O == l1 {
		goto l
	}
	z = y - 1
	if z != 0 {
		g = g + 4
		y = z
		goto r
	}
	goto q
b:
	U = *(*int32)(unsafe.Add(b, uint32(h+104)))
	D = U
	goto i
k:
	H = G - 1
	if H != 0 {
		G = H
		r = r + 4
		goto j
	}
	goto b
	goto b
}
func Fn6340(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, at, au, av, aw, ax, i, ay, az, aA, aB, aC, g, f, T, p int32
	var U, aD, aE, aF, aG, aH, aI, aJ, q, aK, aL, V, r, j, aM, W int32
	var k, X, A, B, aN, Y, h, aO, aP, aQ, aR, aS, d, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, c, l, C, s, D, Z, aa, ab, E, a2 int32
	var a3, a4, a5, a6, a7, a8, F, a9, ba, ac, bb, bc, bd, ad, ae, be int32
	var bf, t, u, G, H, bg, af, bh, bi, ag, bj, ah, bk, bl, ai, bm int32
	var bn, bo, v, I, J, K, bp, bq, aj, br, ak, bs, al, am, an, ao int32
	var ap, bt, bu, bv, bw, bx, by, e, bz, bA, bB, bC, w, x, bD, aq int32
	var bE, bF, y, z, bG, ar, bH, bI, bJ, as, L, N, bK, bL, O, bM int32
	var bN, bO, P, Q, R, S, bP, bQ, bR, bS, bT, bU, n, bV, bW, bX int32
	o = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	g = l0
	f = l1
	T = o
	p = o
	U = o
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	q = o
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	r = T
	j = U
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	A = r
	B = p
m:
	aN = m.G1
	Y = 0
	if base.B2i32(aN == Y)|base.B2i32(q == Y) != 0 {
		goto n
	}
o:
	w = A
	x = B
a:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	y = w
	z = x
q:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
s:
	bI = m.G1
	if bI == 0 {
		goto t
	}
	L = f
	N = y
u:
	bK = m.G1
	if bK == 0 {
		goto v
	}
	O = N
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(q == 2) != 0 {
		goto x
	}
c:
	bO = m.G1
	if bO == 0 {
		goto y
	}
z:
	m.StepsLeft = b
	return
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	g = ay
	f = az
	T = aA
	p = aC
	U = aB
	goto g
b:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = S
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = R
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 20
	m.StepsLeft = b
	return
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	q = aJ
	goto i
j:
	aL = m.G0
	V = aL - 16
	m.G0 = V
	r = base.B2i32(uint32(f) < 3904)
	j = V
	goto k
l:
	if r != 0 {
		w = r
		x = p
		goto a
	}
	W = f & 14
	if W != 0 {
		w = W
		x = p
		goto a
	}
	k = int32(uint32(f)>>4) - 243
	X = base.B2i32(9 < uint32(k))
	if 9 < uint32(k) {
		w = k
		x = X
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	A = k
	B = X
	goto m
n:
	h = 0
	aO = m.G1
	if aO == 2 {
		goto A
	}
	c = g
	l = h
	C = 16827576
	s = j
	D = h
	Z = h
	aa = h
	ab = h
	E = h
B:
	a2 = m.G1
	if a2 == 2 {
		goto C
	}
	F = h
D:
	a9 = m.G1
	if a9 == 0 {
		goto E
	}
	t = l
	u = Z
	G = aa
	H = ab
F:
	bg = m.G1
	af = 0
	if base.B2i32(bg == af)|base.B2i32(F == af) != 0 {
		goto G
	}
	ag = t
H:
	bj = m.G1
	if bj == 0 {
		goto I
	}
	v = c
	I = ag
	J = D
	K = E
J:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(F == 1) != 0 {
		goto K
	}
	ak = v
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
d:
	bC = m.G1
	if bC == 1 {
		P = f
		Q = A
		R = B
		S = 0
		goto b
	}
	goto o
A:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 36
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aT
	l = a1
	C = aU
	s = aV
	D = aW
	Z = aX
	aa = aY
	ab = aZ
	E = a0
	goto B
e:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ap
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ao
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 36
	goto d
C:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	F = a8
	goto D
E:
	ba = m.G0
	ac = ba - 16
	m.G0 = ac
	if l != 0 {
		goto N
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bd = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ad = bc - bd
	ae = c + 144
O:
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	bf = *(*int32)(unsafe.Add(a, uint32(c+180)))
	t = bf
	u = ac
	G = ad
	H = be
	goto F
N:
	bb = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ad = bb
	ae = l + 8
	goto O
G:
	m.StepsLeft = b - 1
	bh = Fn5032(m, t)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		al = c
		am = t
		an = D
		ao = E
		ap = 0
		goto e
	}
	ag = bh
	goto H
I:
	ah = c + 240
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	bl = bk | 4096
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	ai = c + 260
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	bn = *(*int32)(unsafe.Add(a, uint32(c+152)))
	bo = *(*int32)(unsafe.Add(a, uint32(c+156)))
	v = bo
	I = ai
	J = bm
	K = bn
	goto J
K:
	m.StepsLeft = b - 1
	bq = Fn3992(m, J, K, H, G, v, C, s)
	a = m.M
	b = m.StepsLeft
	aj = 1
	br = m.G1
	if br == aj {
		al = v
		am = I
		an = J
		ao = K
		ap = aj
		goto e
	}
	ak = bq
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(I))) = ak
	m.G0 = u + 16
	goto d
p:
	aq = g + 128
	bE = *(*int32)(unsafe.Add(a, uint32(aq)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	y = aq
	z = bF
	goto q
r:
	m.StepsLeft = b - 1
	Fn6328(m, g, 15527, 16805433, z, f)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bH = m.G1
	if bH == ar {
		P = f
		Q = y
		R = z
		S = ar
		goto b
	}
	goto s
t:
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	as = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	L = as
	N = base.B2i32(as == 0)
	goto u
v:
	if N != 0 {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g+144)))
	O = bL
	goto w
x:
	m.StepsLeft = b - 1
	Fn6328(m, g, 15529, 16898614, L, O)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		P = L
		Q = O
		R = z
		S = 2
		goto b
	}
	goto c
y:
	m.G0 = j + 16
	goto z
}
func Fn6353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var y, T, g, k, c, e, d, f, h, n, s, i, U, z, t, A int32
	var V, B, C, W, D, X, Y, E, Z, u, aa, o, F, G, ab, p int32
	var ac, q, ad, H, r, ae, v, j, I, J, K, L, w, N, O, P int32
	var x, Q, R, af, l, S int32
	y = 0
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if T != 34 {
		goto a
	}
	k = y
	e = y
	f = l1
	g = k
	c = e
	d = f
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = d + 1
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	switch n - 34 {
	case 0:
		goto h
	case 1, 2, 3, 4, 6, 7, 8, 9:
		u = h
		goto e
	case 5:
		goto i
	case 10:
		goto a
	default:
	}
	if n == 92 {
		goto j
	}
	if n != 0 {
		u = h
		goto e
	}
a:
	if l0 != 0 {
		goto k
	}
	if l1&3 == 0 {
		j = l1
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if ab == 0 {
		goto l
	}
	p = l1 + 1
	if p&3 == 0 {
		j = p
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ac == 0 {
		l = p
		goto d
	}
	q = l1 + 2
	if q&3 == 0 {
		j = q
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if ad == 0 {
		l = q
		goto d
	}
	H = 3
	r = l1 + H
	if r&H == 0 {
		j = r
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ae == 0 {
		l = r
		goto d
	}
	v = l1 + 4
	if v&3 != 0 {
		l = v
		goto d
	}
	j = v
c:
	I = j - 5
	J = j - 4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 4
	L = I + K
	w = J + K
	N = *(*int32)(unsafe.Add(b, uint32(w)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = w
		goto m
	}
	P = L
	x = w
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = 1
	R = P + Q
	af = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if af != 0 {
		P = R
		x = x + Q
		goto n
	}
	l = R
d:
	S = l - l1
o:
	m.StepsLeft = a
	return S
h:
	if l0 != 0 {
		goto p
	}
q:
	m.StepsLeft = a
	return c
e:
	if l0 != 0 {
		goto r
	}
s:
	e = c + 1
	f = u
	c = e
	d = f
	goto b
j:
	E = d + 2
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if Z != 92 {
		goto a
	}
	u = E
	goto e
i:
	if g == 0 {
		goto t
	}
	z = d + 2
	t = 0
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = t + 1
	V = int32(*(*uint8)(unsafe.Add(b, uint32(t+z))))
	if V == 39 {
		t = A
		goto u
	}
	if A == g {
		goto v
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if B == 0 {
		goto a
	}
	if B == 39 {
		goto a
	}
	C = d + 3
	W = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if W != 39 {
		goto a
	}
	if l0 != 0 {
		goto w
	}
x:
	e = c + 3
	f = C
	c = e
	d = f
	goto b
t:
	s = 0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = s + 1
	U = int32(*(*uint8)(unsafe.Add(b, uint32(s+d+2))))
	if U == 39 {
		s = i
		goto y
	}
	if l0 == 0 {
		goto f
	}
	if i == 0 {
		goto f
	}
	if i == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+c, h, i)
f:
	k = i
	e = i + c
	f = i + d
	g = k
	c = e
	d = f
	goto b
v:
	if l0 == 0 {
		goto g
	}
	if g == 0 {
		goto g
	}
	base.MemoryCopy(m, l0+c, h, g)
g:
	k = 0
	e = g + c
	f = g + d
	g = k
	c = e
	d = f
	goto b
w:
	D = l0 + c
	X = int32(*(*uint8)(unsafe.Add(b, uint32(h)+2)))
	*(*uint8)(unsafe.Add(b, uint32(D)+2)) = uint8(X)
	Y = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	*(*uint16)(unsafe.Add(b, uint32(D))) = uint16(Y)
	goto x
r:
	*(*uint8)(unsafe.Add(b, uint32(l0+c))) = uint8(n)
	goto s
p:
	aa = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+c))) = uint8(aa)
	goto q
k:
	o = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l1+o))))
	*(*uint8)(unsafe.Add(b, uint32(l0+o))) = uint8(F)
	G = o + 1
	if F != 0 {
		o = G
		goto z
	}
	m.StepsLeft = a
	return G - 1
l:
	S = 0
	goto o
}
func Fn6471(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a5, a6, a7, a8, a9, k, ba, bb, bc, bd, be, e, s, av, P int32
	var t, bf, bg, bh, bi, bj, bk, bl, u, bm, bn, aw, h, bo, ax, ay int32
	var bp, bq, br, bs, bt, az, bu, bv, c, aA, bw, bx, by, bz, bA, bB int32
	var bC, l, bD, v, bE, aB, aC, bF, bG, Q, aD, bH, R, S, w, T int32
	var bI, aE, aF, bJ, bK, x, bL, aG, bM, bN, aH, bO, y, bP, bQ, z int32
	var bR, bS, bT, A, bU, bV, bW, B, bX, C, D, E, bY, bZ, b0, b1 int32
	var b2, b3, aI, b4, b5, b6, aJ, b7, U, b8, n, F, b9, aK, V, ca int32
	var cb, cc, cd, ce, G, cf, cg, ch, ci, f, H, I, W, cj, ck, cl int32
	var cm, cn, co, cp, X, cq, aL, cr, cs, d, ct, Y, cu, cv, aM, cw int32
	var cx, aN, cy, aO, aP, aQ, cz, cA, cB, cC, cD, cE, J, cF, cG, cH int32
	var Z, aR, cI, aa, cJ, cK, cL, ab, cM, cN, ac, ad, ae, cO, K, cP int32
	var cQ, cR, cS, cT, i, cU, cV, cW, cX, cY, cZ, af, L, ag, o, ah int32
	var aS, c0, c1, c2, c3, c4, c5, c6, ai, c7, c8, g, aj, N, ak, p int32
	var c9, aT, al, da, aU, aV, db, dc, am, dd, aW, an, ao, de, df, aX int32
	var dg, aY, dh, aZ, a0, a1, a2, di, dj, dk, dl, dm, dn, j, do, dp int32
	var dq, a3, dr, O, ds, a4, dt, du, ap, dv, dw, aq, ar, as, at, au int32
	var dx, dy, dz, dA, dB, dC, q, dD, dE, dF int32
	r = 0
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	e = l0
	s = l1
	av = r
	P = r
	t = r
l:
	bf = m.G1
	if bf == 2 {
		goto m
	}
	u = r
n:
	bm = m.G1
	if bm == 0 {
		goto o
	}
	h = av
p:
	bo = m.G1
	ax = 0
	if base.B2i32(bo == ax)|base.B2i32(u == ax) != 0 {
		goto q
	}
	U = s
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	n = U
	F = P
t:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(u == 1) != 0 {
		goto u
	}
	aa = F
v:
	cJ = m.G1
	if cJ == 0 {
		goto w
	}
	ac = e
	ad = n
	ae = t
x:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(u == 2) != 0 {
		goto y
	}
	O = ad
z:
	ds = m.G1
	if ds == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = ba
	s = be
	av = bb
	P = bc
	t = bd
	goto l
b:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = au
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = at
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 20
	m.StepsLeft = b
	return 0
m:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	u = bl
	goto n
o:
	bn = m.G0
	aw = bn - 16
	m.G0 = aw
	h = aw
	goto p
q:
	ay = 0
	bp = m.G1
	if bp == 2 {
		goto B
	}
	c = s
	aA = ay
C:
	bw = m.G1
	if bw == 2 {
		goto D
	}
	l = ay
E:
	bD = m.G1
	if bD != 0 {
		goto F
	}
	v = base.B2i32(c == 0)
G:
	bE = m.G1
	if bE == 0 {
		goto H
	}
	T = v
I:
	bI = m.G1
	aE = 0
	if base.B2i32(bI == aE)|base.B2i32(l == aE) != 0 {
		goto J
	}
	x = T
K:
	bL = m.G1
	if x != 0 {
		goto L
	}
	aG = 1
M:
	if aG == 0 {
		B = c
		goto c
	}
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(l == 1) != 0 {
		goto N
	}
	y = c
O:
	bP = m.G1
	if bP == 0 {
		goto P
	}
	z = x
Q:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(l == 2) != 0 {
		goto R
	}
	A = y
S:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(l == 3) != 0 {
		goto T
	}
U:
	bW = m.G1
	if bW == 0 {
		goto V
	}
	B = A
c:
	bX = m.G1
	if bX == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b7 = m.G1
	if b7 == 1 {
		aq = e
		ar = s
		as = P
		at = t
		au = 0
		goto b
	}
	U = aJ
	goto r
B:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(az)))
	bv = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c = bu
	aA = bv
	goto C
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = E
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = C
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = D
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	aJ = 0
	goto g
D:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	l = bC
	goto E
F:
	v = aA
	goto G
H:
	if v != 0 {
		w = v
		goto d
	}
	aB = c & 3
	if aB != 0 {
		w = aB
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = base.B2i32(aC&31 != 12)
	if aC&31 != 12 {
		w = bF
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = bG & -2
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 18074496 {
		B = c
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if aD != 0 {
		Q = aD
		goto X
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	R = bH & -2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 18074624 {
		B = c
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if S != 0 {
		R = S
		goto Y
	}
	w = S
d:
	T = w
	goto I
J:
	aF = 1
	m.StepsLeft = b - 1
	bJ = Fn8731(m, c, 3569, aF)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == aF {
		C = c
		D = T
		E = 0
		goto a
	}
	x = bJ
	goto K
L:
	aG = bL
	goto M
N:
	m.StepsLeft = b - 1
	bN = Fn7536(m, 16897857, 27)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bO = m.G1
	if bO == aH {
		C = c
		D = x
		E = aH
		goto a
	}
	y = bN
	goto O
P:
	bQ = *(*int32)(unsafe.Add(a, _consts[2]))
	z = bQ
	goto Q
R:
	m.StepsLeft = b - 1
	bS = Fn3997(m, z, y)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		C = y
		D = z
		E = 2
		goto a
	}
	A = bS
	goto S
T:
	m.StepsLeft = b - 1
	Fn4122(m, A)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		C = A
		D = z
		E = 3
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aJ = B
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	n = e + 20
	F = h + 8
	goto t
u:
	aK = 2
	V = 0
	ca = m.G1
	if ca == aK {
		goto Z
	}
	f = aK
	H = F
	I = V
	W = V
aa:
	cj = m.G1
	if cj == 2 {
		goto ab
	}
	X = V
ac:
	cq = m.G1
	aL = 0
	if base.B2i32(cq == aL)|base.B2i32(X == aL) != 0 {
		goto ad
	}
	d = I
ae:
	ct = m.G1
	if ct != 0 {
		goto af
	}
	Y = base.B2i32(f <= 0)
ag:
	cu = m.G1
	if cu == 0 {
		goto ah
	}
ai:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(X == 1) != 0 {
		goto aj
	}
ak:
	cx = m.G1
	if cx == 0 {
		goto al
	}
e:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = 1
	cI = m.G1
	if cI == aR {
		aq = e
		ar = n
		as = F
		at = t
		au = aR
		goto b
	}
	aa = Z
	goto v
Z:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	cg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f = ci
	H = cg
	I = cf
	W = ch
	goto aa
h:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aQ
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aP
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	Z = 0
	goto f
ab:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	X = cp
	goto ac
ad:
	m.StepsLeft = b - 1
	cr = Fn3063(m, I, f)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		aO = I
		aP = W
		aQ = 0
		goto h
	}
	d = cr
	goto ae
af:
	Y = W
	goto ag
ah:
	if Y != 0 {
		goto e
	}
	if H == 0 {
		goto e
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3067(m, d, 0, f, H, d)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cw = m.G1
	if cw == aM {
		aO = d
		aP = Y
		aQ = aM
		goto h
	}
	goto ak
al:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if aN&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN&-4161537 | f<<15
	Z = d
	goto f
am:
	Z = d
	goto f
w:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if cK&1 == 0 {
		goto an
	}
	ab = n
ao:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	cN = *(*int32)(unsafe.Add(a, _consts[62]))
	ac = cN
	ad = ab
	ae = cM
	goto x
an:
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = cL
	goto ao
y:
	K = 0
	cP = m.G1
	if cP == 2 {
		goto ap
	}
	af = ac
	L = 3185
	ag = K
	o = 3610
	ah = aa
	aS = K
aq:
	c0 = m.G1
	if c0 == 2 {
		goto ar
	}
	ai = K
as:
	c7 = m.G1
	if c7 == 0 {
		goto at
	}
	N = af
	ak = ag
	p = aS
au:
	c9 = m.G1
	if N != 0 {
		goto av
	}
	aT = 1
aw:
	al = 0
	da = m.G1
	if base.B2i32(da == al)|base.B2i32(ai == al) != 0 {
		goto ax
	}
	aU = al
ay:
	if aU != 0 {
		goto az
	}
	am = ak
aA:
	dd = m.G1
	if dd == 0 {
		goto aB
	}
	an = N
	ao = L
aC:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(ai == 1) != 0 {
		goto aD
	}
	aY = o
aE:
	dh = m.G1
	if dh == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dr = m.G1
	if dr == 1 {
		aq = ac
		ar = ad
		as = aa
		at = ae
		au = 2
		goto b
	}
	O = a3
	goto z
ap:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 24
	cT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	af = cU
	L = cV
	ag = cW
	o = cX
	ah = cY
	aS = cZ
	goto aq
j:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = a2
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = p
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 24
	a3 = 0
	goto i
ar:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ai = c6
	goto as
at:
	c8 = m.G0
	g = c8 - 32
	m.G0 = g
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = af
	N = base.B2i32(o == aj)
	ak = aj
	p = g
	goto au
av:
	aT = c9
	goto aw
ax:
	aU = aT
	goto ay
az:
	aV = 0
	m.StepsLeft = b - 1
	db = Fn6413(m, o, ah, aV, -1)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		aZ = N
		a0 = L
		a1 = ak
		a2 = aV
		goto j
	}
	am = db
	goto aA
aB:
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = aW
	an = p + 8
	ao = aW
	goto aC
aD:
	m.StepsLeft = b - 1
	df = Fn8784(m, 4743, an, am, ao)
	a = m.M
	b = m.StepsLeft
	aX = 1
	dg = m.G1
	if dg == aX {
		aZ = an
		a0 = ao
		a1 = am
		a2 = aX
		goto j
	}
	aY = df
	goto aE
aF:
	m.G0 = p + 32
	a3 = aY
	goto i
A:
	a4 = O + 20
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if dt&1 == 0 {
		goto aG
	}
	ap = a4
aH:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	dw = dv&65023 | ae&512
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(dw)
	m.G0 = h + 16
	m.StepsLeft = b
	return O
aG:
	du = *(*int32)(unsafe.Add(a, uint32(a4)))
	ap = du
	goto aH
}
func Fn6506(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, aM, aN, aO, aP, aQ, af, aR, aS, c, ag, aT, aU, aV, aW, aX int32
	var aY, aZ, f, a0, j, a1, ah, ai, a2, a3, D, aj, a4, E, F, k int32
	var G, a5, ak, H, a6, a7, a8, a9, ba, g, bb, bc, bd, be, bf, I int32
	var J, l, al, am, bg, bh, bi, bj, bk, bl, bm, an, bn, bo, K, ao int32
	var L, N, bp, ap, bq, br, aq, bs, bt, bu, bv, bw, bx, by, h, bz int32
	var bA, bB, ar, bC, n, bD, as, bE, at, bF, bG, bH, bI, bJ, O, bK int32
	var bL, bM, o, e, au, bN, bO, bP, bQ, bR, bS, bT, p, bU, bV, P int32
	var d, bW, av, Q, bX, aw, bY, bZ, q, b0, b1, b2, r, b3, b4, ax int32
	var b5, R, b6, s, S, b7, b8, b9, ay, ca, T, U, V, cb, cc, cd int32
	var ce, cf, cg, W, ch, ci, cj, az, aA, ck, t, cl, cm, u, cn, aB int32
	var co, cp, cq, cr, cs, X, ct, cu, cv, Y, Z, aC, cw, cx, cy, cz int32
	var cA, cB, cC, aa, cD, cE, i, cF, v, w, cG, aD, cH, cI, aE, cJ int32
	var x, cK, ab, cL, cM, aF, cN, aG, aH, cO, cP, cQ, cR, cS, cT, ac int32
	var cU, cV, cW, aI, cX, y, cY, cZ, c0, c1, c2, c3, c4, c5, ad, c6 int32
	var c7, c8, c9, da, db, dc, dd, aJ, de, df, dg, dh, di, dj, dk, aK int32
	var dl, dm, dn, do, dp, dq, dr, z, ds, A, B, C, dt, du, dv, dw int32
	var dx, dy, aL, dz, dA, dB int32
	ae = 0
	aM = m.G1
	if aM == 2 {
		goto j
	}
	c = l0
	ag = ae
k:
	aT = m.G1
	if aT == 2 {
		goto l
	}
	f = ae
m:
	a0 = m.G1
	if a0 != 0 {
		goto n
	}
	j = base.B2i32(c == 0)
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	G = j
q:
	a5 = m.G1
	ak = 0
	if base.B2i32(a5 == ak)|base.B2i32(f == ak) != 0 {
		goto r
	}
	n = G
s:
	bD = m.G1
	if n != 0 {
		goto t
	}
	as = 1
u:
	if as == 0 {
		z = c
		goto b
	}
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	t = c
w:
	cl = m.G1
	if cl == 0 {
		goto x
	}
	u = n
y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	y = t
A:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	dr = m.G1
	if dr == 0 {
		goto D
	}
	z = y
b:
	ds = m.G1
	if ds == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 8
	aQ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	aS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	c = aR
	ag = aS
	goto k
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = C
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = A
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = B
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	m.StepsLeft = b
	return 0
l:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	f = aZ
	goto m
n:
	j = ag
	goto o
p:
	if j != 0 {
		k = j
		goto c
	}
	ah = c & 3
	if ah != 0 {
		k = ah
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = base.B2i32(ai&31 != 12)
	if ai&31 != 12 {
		k = a2
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = a3 & -2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 18074496 {
		z = c
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if aj != 0 {
		D = aj
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = a4 & -2
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 18074624 {
		z = c
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if F != 0 {
		E = F
		goto G
	}
	k = F
c:
	G = k
	goto q
r:
	H = 0
	a6 = m.G1
	if a6 == 2 {
		goto H
	}
	I = c
	J = 3569
	l = 1
	al = H
	am = H
I:
	bg = m.G1
	if bg == 2 {
		goto J
	}
	an = H
K:
	bn = m.G1
	if bn == 0 {
		goto L
	}
	L = al
	N = am
M:
	bp = m.G1
	ap = 0
	if base.B2i32(bp == ap)|base.B2i32(an == ap) != 0 {
		goto N
	}
	aq = l
O:
	bs = m.G1
	if bs == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bC = m.G1
	if bC == 1 {
		A = c
		B = G
		C = 0
		goto a
	}
	n = ar
	goto s
H:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 20
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	be = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	I = bb
	J = bc
	l = bd
	al = bf
	am = be
	goto I
Q:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
	ar = 0
	goto e
J:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	an = bm
	goto K
L:
	bo = m.G0
	K = bo - 16
	m.G0 = K
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ao
	L = ao
	N = K
	goto M
N:
	m.StepsLeft = b - 1
	bq = Fn8635(m, L, I, J, l)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto Q
	}
	aq = bq
	goto O
P:
	m.G0 = N + 16
	ar = aq
	goto e
t:
	as = bD
	goto u
v:
	at = 0
	bF = m.G1
	if bF == 2 {
		goto R
	}
	o = 16897857
	e = 27
	au = at
S:
	bN = m.G1
	if bN == 2 {
		goto T
	}
	p = at
U:
	bU = m.G1
	if bU == 0 {
		goto V
	}
	d = au
W:
	bW = m.G1
	if bW == 0 {
		goto X
	}
	Q = o
Y:
	bX = m.G1
	aw = 0
	if base.B2i32(bX == aw)|base.B2i32(p == aw) != 0 {
		goto Z
	}
aa:
	bZ = m.G1
	if bZ == 0 {
		goto ab
	}
	q = Q
f:
	b0 = m.G1
	if b0 == 0 {
		goto ac
	}
	r = q
ad:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(p == 1) != 0 {
		goto ae
	}
	R = r
af:
	b6 = m.G1
	if b6 == 0 {
		goto ag
	}
	s = R
	S = e
ah:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(p == 2) != 0 {
		goto ai
	}
	ay = s
aj:
	ca = m.G1
	if ca == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aA = 1
	ck = m.G1
	if ck == aA {
		A = c
		B = n
		C = aA
		goto a
	}
	t = az
	goto w
R:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	bL = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	o = bK
	e = bM
	au = bL
	goto S
d:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = V
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(W))) = T
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = d
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 12
	az = 0
	goto g
T:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	p = bT
	goto U
V:
	bV = m.G0
	P = bV - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 1610612736
	d = P
	goto W
X:
	if o != 0 {
		q = o
		goto f
	}
	av = 17013876
	if e == 0 {
		q = av
		goto f
	}
	Q = av
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		T = Q
		U = e
		V = 0
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b1
	b2 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(b2)
	r = d + 4
	goto ad
ae:
	m.StepsLeft = b - 1
	b4 = Fn7529(m, r)
	a = m.M
	b = m.StepsLeft
	ax = 1
	b5 = m.G1
	if b5 == ax {
		T = r
		U = e
		V = ax
		goto d
	}
	R = b4
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	s = d + 4
	S = d + 30
	goto ah
ai:
	m.StepsLeft = b - 1
	b8 = Fn7513(m, 18726576, s, S)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		T = s
		U = S
		V = 2
		goto d
	}
	ay = b8
	goto aj
ak:
	m.G0 = d + 32
	az = ay
	goto g
x:
	cm = *(*int32)(unsafe.Add(a, _consts[2]))
	u = cm
	goto y
z:
	aB = 0
	co = m.G1
	if co == 2 {
		goto al
	}
	Y = u
	Z = t
	aC = aB
am:
	cw = m.G1
	if cw == 2 {
		goto an
	}
	aa = aB
ao:
	cD = m.G1
	if cD == 0 {
		goto ap
	}
	v = Z
	w = aC
aq:
	cG = m.G1
	aD = 0
	if base.B2i32(cG == aD)|base.B2i32(aa == aD) != 0 {
		goto ar
	}
	aE = v
as:
	cJ = m.G1
	if cJ != 0 {
		goto at
	}
	x = w + 8
au:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(aa == 1) != 0 {
		goto av
	}
	aF = x
aw:
	cN = m.G1
	if cN == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cX = m.G1
	if cX == 1 {
		A = t
		B = u
		C = 2
		goto a
	}
	y = aI
	goto A
al:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 12
	cs = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(X)))
	cu = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = ct
	Z = cv
	aC = cu
	goto am
i:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aH
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = w
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	aI = 0
	goto h
an:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aa = cC
	goto ao
ap:
	cE = m.G0
	i = cE - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	cF = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cF
	v = i + 8
	w = i
	goto aq
ar:
	m.StepsLeft = b - 1
	cH = Fn7606(m, v)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aG = v
		aH = 0
		goto i
	}
	aE = cH
	goto as
at:
	x = aE
	goto au
av:
	ab = 1
	m.StepsLeft = b - 1
	cL = Fn6087(m, ab, x, Y)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == ab {
		aG = x
		aH = ab
		goto i
	}
	aF = cL
	goto aw
ax:
	m.G0 = w + 16
	aI = aF
	goto h
B:
	cZ = m.G1
	if cZ == 2 {
		goto ay
	}
	ad = y
az:
	c6 = m.G1
	c7 = m.G1
	if c7 == 2 {
		goto aA
	}
	aJ = 0
aB:
	if base.B2i32(c6 == 0)|base.B2i32(aJ == 0) != 0 {
		goto aC
	}
aD:
	df = m.G1
	if df == 0 {
		goto aE
	}
aF:
	dq = m.G1
	if dq == 1 {
		A = y
		B = u
		C = 3
		goto a
	}
	goto C
ay:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	ad = c5
	goto az
aG:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + aK
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = ad
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + aK
	goto aF
aA:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aJ = dd
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4134(m, ad, 6, 10)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aG
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b
	return z
}
func Fn6623(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, P, Q, R, S, T, U, V, r, W, X, Y, Z, aa, ab, ac int32
	var h, ad, s, e, t, ae, i, u, j, af, v, c, w, ag, k, x int32
	var ah, ai, d, y, z, A, aj, B, l, ak, C, D, al, am, n, an int32
	var E, ao, ap, aq, ar, as, F, at, au, o, G, av, aw, ax, ay, az int32
	var aA, aB, H, aC, aD, f, aE, p, q, aF, I, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, J, aO, aP, aQ, K, aR, aS, L, N, aT, aU, aV, aW int32
	var aX, O, aY, aZ, a0, a1, a2 int32
	g = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	r = g
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	h = g
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	e = r
	t = g
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	l = e
j:
	ak = m.G1
	C = 0
	if base.B2i32(ak == C)|base.B2i32(h == C) != 0 {
		goto k
	}
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	n = l
n:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
p:
	aS = m.G1
	if aS == 0 {
		goto q
	}
	m.StepsLeft = b
	return
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	r = V
	goto d
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = N
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + O
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = L
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + O
	m.StepsLeft = b
	return
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	h = ac
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(l1+132)))
	e = s
	t = base.B2i32(s == 0)
	goto h
i:
	if t == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
t:
	l = c
	goto j
r:
	i = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	j = u + e
	if uint32(j) <= uint32(i) {
		goto u
	}
	if i != 0 {
		goto v
	}
	v = 64
w:
	c = v
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(j) {
		c = c << 1
		goto x
	}
	w = l0 + 128
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	k = Fn9851(m, ag, c<<2)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+136))) = c
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	x = 132
	ah = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	d = ah
	y = k
	z = ai
y:
	if 1073741824 <= uint32(d) {
		n = d
		goto n
	}
	if d == 0 {
		goto b
	}
	A = d << 2
	if A == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1+128)))
	base.MemoryCopy(m, z<<2+y, aj, A)
b:
	B = 132
	*(*int32)(unsafe.Add(a, uint32(l0+B))) = j
	*(*int32)(unsafe.Add(a, uint32(l1+B))) = 0
	goto s
u:
	af = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	d = e
	y = af
	z = u
	goto y
v:
	v = i
	goto w
k:
	D = 0
	m.StepsLeft = b - 1
	Fn4013(m, 16778882, D)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		L = l
		N = D
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	E = 0
	ao = m.G1
	if ao == 2 {
		goto z
	}
	o = 4
	G = E
A:
	av = m.G1
	if av == 2 {
		goto B
	}
	H = E
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
	p = o
	q = G
E:
	aF = m.G1
	I = 0
	if base.B2i32(aF == I)|base.B2i32(H == I) != 0 {
		goto F
	}
G:
	aH = m.G1
	if aH == 0 {
		goto H
	}
I:
	K = 1
	aR = m.G1
	if aR == K {
		L = n
		N = K
		goto a
	}
	goto p
z:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	au = *(*int32)(unsafe.Add(a, uint32(F)+4))
	o = at
	G = au
	goto A
J:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(J))) = p
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = q
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 8
	goto I
B:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	H = aB
	goto C
D:
	aD = m.G0
	f = aD - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	p = aE
	q = f
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16959708, q)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto J
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, T, U, V, W, X, e, Y, Z, aa, ab, ac, A, p, c, B int32
	var f, ad, ae, af, ag, ah, ai, aj, q, ak, al, r, d, s, am, an int32
	var t, i, C, j, ao, D, g, k, ap, E, u, aq, F, v, w, l int32
	var x, ar, G, as, at, y, H, z, au, I, av, J, n, aw, ax, K int32
	var ay, L, az, N, O, P, Q, R, S, aA, aB, aC, aD, aE, aF, h int32
	var aG, aH, aI int32
	o = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	A = l0
	p = l1
	c = l2
	B = o
	f = o
f:
	ad = m.G1
	if ad == 2 {
		goto g
	}
	q = o
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	d = A
	s = B
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	w = p
	l = s
	x = f
l:
	ar = m.G1
	G = 0
	if base.B2i32(ar == G)|base.B2i32(q == G) != 0 {
		goto m
	}
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	y = w
	H = l
	z = x
p:
	au = m.G1
	if au == 0 {
		goto q
	}
	n = c
r:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	L = n
t:
	az = m.G1
	if az == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = Y
	p = Z
	c = aa
	B = ab
	f = ac
	goto f
c:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = S
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = R
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
	m.StepsLeft = b
	return 0
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	q = aj
	goto h
i:
	al = m.G0
	r = al - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	d = r
	s = base.B2i32(c == 0)
	goto j
k:
	if s != 0 {
		j = f
		goto b
	}
	if c&3 != 0 {
		j = f
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 12 {
		j = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+16)))
	i = t & -2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 18075872 {
		y = p
		H = i
		z = t
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(i+52)))
	if C != 0 {
		i = C
		goto v
	}
	j = t
b:
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	g = c + 4
a:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto w
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ap&8220 != 0 {
		goto x
	}
	F = k
y:
	v = F
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	w = v
	l = ao
	x = j
	goto l
d:
	switch c {
	case 0:
		g = 18725124
		goto a
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	if c&1 != 0 {
		goto C
	}
	D = 18726620
D:
	g = D
	goto a
B:
	g = 18725120
	goto a
A:
	g = 18725116
	goto a
C:
	D = 18725052
	goto D
w:
	v = 0
	goto z
x:
	E = k
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(E+20)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aq&8220 != 0 {
		E = u
		goto E
	}
	F = u
	goto y
m:
	m.StepsLeft = b - 1
	Fn3993(m, l, 16960316, d)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		O = w
		P = c
		Q = l
		R = x
		S = 0
		goto c
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = c + 20
	if z&1 != 0 {
		goto F
	}
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	J = av
G:
	n = J
	goto r
F:
	J = I
	goto G
s:
	m.StepsLeft = b - 1
	ax = Fn6737(m, y, n)
	a = m.M
	b = m.StepsLeft
	K = 1
	ay = m.G1
	if ay == K {
		O = y
		P = n
		Q = H
		R = z
		S = K
		goto c
	}
	L = ax
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.G0 = d + 16
	if L != 0 {
		goto H
	}
	N = 0
I:
	m.StepsLeft = b
	return N
H:
	N = 6
	goto I
}
func Fn6778(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, y, z, A, B, C, g, D, E, F, G, d, h, q, r, H int32
	var I, J, K, L, N, O, f, P, Q, s, R, i, c, S, t, T int32
	var u, U, V, v, W, X, w, j, Y, Z, x, aa, k, ab, ac, ad int32
	var ae, e, af, ag, ah, ai, l, n, aj, ak, al, am, an, ao, o, ap int32
	var aq, ar int32
	p = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	d = l0
	h = l1
	q = p
	r = p
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	f = p
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	i = q
	c = r
h:
	S = m.G1
	if i != 0 {
		goto i
	}
	t = 1
j:
	if t == 0 {
		goto a
	}
	T = m.G1
	u = 0
	if base.B2i32(T == u)|base.B2i32(f == u) != 0 {
		goto k
	}
	v = i
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	j = v
n:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
	k = j
p:
	ab = m.G1
	if ab == 0 {
		goto q
	}
r:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(f == 2) != 0 {
		goto s
	}
	e = k
t:
	af = m.G1
	if af == 0 {
		goto u
	}
v:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(f == 3) != 0 {
		goto w
	}
a:
	ai = m.G1
	if ai == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = D
	h = G
	q = E
	r = F
	goto d
b:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = n
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	m.StepsLeft = b
	return 0
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	f = O
	goto f
g:
	Q = m.G0
	s = Q - 32
	m.G0 = s
	R = *(*int32)(unsafe.Add(a, uint32(d+2500)))
	i = R
	c = s
	goto h
i:
	t = S
	goto j
k:
	m.StepsLeft = b - 1
	U = Fn6775(m, c, 16, d)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		l = i
		n = 0
		goto b
	}
	v = U
	goto l
m:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(X) <= 1 {
		goto y
	}
	w = 4
z:
	j = w
	goto n
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	w = 5
	goto z
o:
	m.StepsLeft = b - 1
	Z = Fn3274(m, c, j, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	x = 1
	aa = m.G1
	if aa == x {
		l = j
		n = x
		goto b
	}
	k = Z
	goto p
q:
	base.MemoryFill(m, c, int32(0), int32(16))
	goto r
s:
	m.StepsLeft = b - 1
	ad = Fn6776(m, 18076100, d, k)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		l = k
		n = 2
		goto b
	}
	e = ad
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if h == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn4467(m, h, e)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		l = e
		n = 3
		goto b
	}
	goto a
x:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
}
func Fn6950(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, af, ag, ah, ai, aj, g, ak, al, am, an, ao, ap, e, I, J int32
	var K, L, N, aq, ar, as, at, au, av, aw, O, ax, ay, v, P, f int32
	var az, Q, R, o, S, w, j, p, aA, T, aB, aC, U, V, W, aD int32
	var aE, X, aF, Y, q, aG, aH, aI, aJ, aK, k, aL, aM, aN, aO, aP int32
	var l, h, Z, aa, x, aQ, aR, aS, aT, aU, aV, aW, r, aX, aY, ab int32
	var aZ, a0, y, c, a1, s, a2, ac, a3, a4, t, a5, a6, u, a7, a8 int32
	var ad, a9, z, ba, bb, bc, A, B, C, bd, ae, be, bf, bg, D, E int32
	var F, G, H, bh, bi, bj, bk, bl, bm, n, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, i, bz, bA, bB int32
	_ = be
	d = 0
	af = m.G1
	if af == 2 {
		goto f
	}
	e = l0
	I = d
	J = d
	K = d
	L = d
	N = d
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	O = d
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	P = d
	f = I
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	R = J
	o = K
	S = L
	w = N
m:
	j = R
	p = S
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = m.G1
	if aA == 0 {
		goto o
	}
p:
	aF = m.G1
	Y = 0
	if base.B2i32(aF == Y)|base.B2i32(O == Y) != 0 {
		goto q
	}
r:
	br = m.G1
	if br == 0 {
		goto s
	}
b:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 24
	aj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = ak
	I = al
	J = am
	K = ap
	L = an
	N = ao
	goto g
u:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
	m.StepsLeft = b
	return 0
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	O = aw
	goto i
j:
	ay = m.G0
	v = ay - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	P = base.B2i32(e == 0)
	f = v
	goto k
l:
	if P != 0 {
		goto b
	}
	Q = 0
	R = Q
	o = e + 12
	S = Q
	w = e + 20
	goto m
o:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if T&8192 == 0 {
		goto v
	}
	if uint32(j) < uint32(int32(uint32(T)>>15)&127) {
		U = o
		goto c
	}
w:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	goto b
c:
	V = *(*int32)(unsafe.Add(a, uint32(U+p)))
	W = V + 16
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if aD&32 != 0 {
		goto x
	}
	X = W
y:
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	goto p
v:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if aB <= j {
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	U = aC
	goto c
x:
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aE
	goto y
q:
	q = 0
	aG = m.G1
	if aG == 2 {
		goto z
	}
	l = 16819710
	h = f
	Z = q
	aa = q
	x = q
A:
	aQ = m.G1
	if aQ == 2 {
		goto B
	}
	r = q
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	y = Z
	c = aa
E:
	a1 = m.G1
	if a1 == 0 {
		goto F
	}
	s = y
G:
	a2 = m.G1
	ac = 0
	if base.B2i32(a2 == ac)|base.B2i32(r == ac) != 0 {
		goto H
	}
	t = s
I:
	a5 = m.G1
	if a5 == 0 {
		goto J
	}
	u = x
K:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(r == 1) != 0 {
		goto L
	}
	z = h
M:
	ba = m.G1
	if ba == 0 {
		goto N
	}
	A = l
	B = z
	C = t
O:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(r == 2) != 0 {
		goto P
	}
d:
	bg = m.G1
	if bg == 0 {
		goto Q
	}
e:
	bq = m.G1
	if bq == 1 {
		goto u
	}
	goto r
z:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = aL
	h = aP
	Z = aM
	aa = aN
	x = aO
	goto A
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = H
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = G
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 20
	goto e
B:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	r = aW
	goto C
D:
	aY = m.G0
	ab = aY - 16
	m.G0 = ab
	m.StepsLeft = b - 1
	aZ = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	y = base.B2i32(a0 == 2)
	c = ab
	goto E
F:
	if y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	s = c + 8
	goto G
H:
	m.StepsLeft = b - 1
	a3 = Fn8830(m, s)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		D = l
		E = h
		F = s
		G = x
		H = 0
		goto a
	}
	t = a3
	goto I
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = a6
	goto K
L:
	m.StepsLeft = b - 1
	a8 = Fn4000(m, 0, t, u, l, h)
	a = m.M
	b = m.StepsLeft
	ad = 1
	a9 = m.G1
	if a9 == ad {
		D = l
		E = h
		F = t
		G = u
		H = ad
		goto a
	}
	z = a8
	goto M
N:
	bb = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	bc = *(*int32)(unsafe.Add(a, _consts[64]))
	A = bb
	B = bc
	C = c + 12
	goto O
P:
	ae = 1
	m.StepsLeft = b - 1
	be = Fn8712(m, A, B, ae, C)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == ae {
		D = A
		E = B
		F = C
		G = u
		H = 2
		goto a
	}
	goto d
Q:
	m.G0 = c + 16
	goto e
s:
	j = j + 1
	p = p + 4
	goto n
t:
	m.G0 = f + 16
	m.StepsLeft = b
	return 2
}
func Fn7243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ag, ah, ai, aj, ak, j, al, am, an, ao, e, v, w, I, ap int32
	var aq, ar, as, at, au, av, h, aw, ax, x, J, k, i, f, ay, l int32
	var az, K, y, aA, aB, aC, aD, aE, L, aF, aG, n, N, aH, aI, aJ int32
	var aK, aL, aM, aN, O, aO, P, c, Q, aP, aQ, aR, R, aS, aT, z int32
	var aU, S, aV, aW, aX, aY, aZ, a0, a1, T, a2, a3, a4, U, a5, V int32
	var a6, a7, g, a8, W, a9, ba, bb, bc, bd, X, be, bf, o, Y, bg int32
	var A, bh, bi, bj, bk, bl, bm, bn, bo, Z, bp, bq, B, br, aa, bs int32
	var bt, C, bu, bv, bw, bx, by, bz, ab, bA, bB, bC, ac, ad, bD, d int32
	var bE, bF, bG, bH, p, bI, bJ, bK, ae, af, D, bL, E, F, bM, bN int32
	var G, bO, bP, bQ, q, r, s, t, bR, bS, bT, bU, bV, bW, u, bX int32
	var bY, bZ int32
	H = 0
	ag = m.G1
	if ag == 2 {
		goto g
	}
	e = l0
	v = l1
	w = l2
	I = H
h:
	ap = m.G1
	if ap == 2 {
		goto i
	}
	h = H
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	k = v
	i = w
	f = I
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	l = k
n:
	az = m.G1
	K = 0
	if base.B2i32(az == K)|base.B2i32(h == K) != 0 {
		goto o
	}
	V = l
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	g = V
r:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	d = i
t:
	bE = m.G1
	if bE == 0 {
		goto u
	}
	p = g
v:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	ae = d
x:
	af = p
	D = ae
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	E = af
	F = D
b:
	bM = m.G1
	if bM == 0 {
		goto A
	}
	G = e
B:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	bQ = m.G1
	if bQ == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = al
	v = ao
	w = am
	I = an
	goto h
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = t
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = f
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
	m.StepsLeft = b
	return 0
i:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	h = av
	goto j
k:
	ax = m.G0
	x = ax - 16
	m.G0 = x
	m.StepsLeft = b - 1
	J = Fn3087(m, v, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = J
	k = base.B2i32(J == 2)
	i = 0
	f = x
	goto l
m:
	if k != 0 {
		af = k
		D = i
		goto y
	}
	l = f + 12
	goto n
o:
	y = 0
	aA = m.G1
	if aA == 2 {
		goto F
	}
	n = l
	N = y
G:
	aH = m.G1
	if aH == 2 {
		goto H
	}
	O = y
I:
	aO = m.G1
	if aO == 0 {
		goto J
	}
	c = N
	Q = y
K:
	aP = m.G1
	if aP == 0 {
		goto L
	}
M:
	aR = m.G1
	R = 0
	if base.B2i32(aR == R)|base.B2i32(O == R) != 0 {
		goto N
	}
	z = c
O:
	aU = m.G1
	if aU == 0 {
		goto P
	}
Q:
	S = z
R:
	aV = m.G1
	if aV == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G1
	if a5 == 1 {
		q = e
		r = l
		s = i
		t = 0
		goto a
	}
	V = U
	goto p
F:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 8
	aE = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	aG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = aF
	N = aG
	goto G
T:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(T))) = n
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = c
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	U = 0
	goto c
H:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	O = aN
	goto I
J:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	c = P
	Q = base.B2i32(P == 0)
	goto K
L:
	if Q != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&31 == 5 {
		S = c
		goto R
	}
d:
	goto M
N:
	m.StepsLeft = b - 1
	aS = Fn6094(m, c, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto T
	}
	z = aS
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	goto Q
S:
	U = S
	goto c
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = a7
	goto r
s:
	W = 0
	a9 = m.G1
	if a9 == 2 {
		goto U
	}
	o = g
	Y = W
V:
	bg = m.G1
	if bg != 0 {
		goto W
	}
	A = 0
X:
	bh = m.G1
	bi = m.G1
	if bi == 2 {
		goto Y
	}
	Z = W
Z:
	if base.B2i32(bh == 0)|base.B2i32(Z == 0) != 0 {
		goto aa
	}
	B = o
ab:
	br = m.G1
	if br == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = 1
	bD = m.G1
	if bD == ad {
		q = e
		r = g
		s = i
		t = ad
		goto a
	}
	d = ac
	goto t
ad:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = A
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	ac = 0
	goto e
U:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	bf = *(*int32)(unsafe.Add(a, uint32(X)+4))
	o = be
	Y = bf
	goto V
W:
	A = Y
	goto X
Y:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	Z = bo
	goto Z
aa:
	m.StepsLeft = b - 1
	bp = Fn3568(m, o)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto ad
	}
	B = bp
	goto ab
ac:
	if B < 0 {
		C = A
		goto f
	}
	aa = B & 16777215
	bs = *(*int32)(unsafe.Add(a, _consts[29]))
	if bs <= aa {
		C = 0
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[31])))
	C = bt
f:
	ac = C
	goto e
u:
	bF = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bF != 1 {
		E = g
		F = d
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	if bG&1 != 0 {
		E = g
		F = d
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p = bH
	goto v
w:
	m.StepsLeft = b - 1
	bJ = Fn6202(m, e, p)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		q = e
		r = p
		s = d
		t = 2
		goto a
	}
	ae = bJ
	goto x
z:
	m.G0 = f + 16
	m.StepsLeft = b
	return D
A:
	bN = *(*int32)(unsafe.Add(a, _consts[8]))
	G = bN
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, G, 16862129, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		q = G
		r = E
		s = F
		t = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7273(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ax, ay, az, aA, aB, r, aC, aD, aE, aF, c, g, Z, h, aG int32
	var aH, aI, aJ, aK, aL, aM, s, aN, e, aO, aP, aa, ab, G, t, i int32
	var aQ, u, H, I, aR, ac, aS, aT, ad, aU, ae, af, aV, J, aW, v int32
	var w, x, aX, aY, y, aZ, z, a0, a1, a2, a3, a4, K, a5, a6, a7 int32
	var d, j, ag, a8, a9, ba, bb, bc, bd, be, A, bf, f, bg, bh, ah int32
	var ai, k, l, aj, bi, L, ak, bj, al, bk, bl, bm, am, bn, B, bo int32
	var an, ao, n, o, bp, ap, bq, br, aq, ar, as, bs, bt, N, bu, bv int32
	var bw, O, P, Q, R, bx, by, bz, bA, bB, bC, S, bD, bE, bF, at int32
	var au, bG, av, aw, T, bH, p, C, D, E, bI, bJ, bK, U, V, W int32
	var X, Y, bL, bM, bN, bO, bP, bQ, F, bR, bS, bT int32
	q = 0
	ax = m.G1
	if ax == 2 {
		goto f
	}
	c = l0
	g = q
	Z = q
	h = q
g:
	aG = m.G1
	if aG == 2 {
		goto h
	}
	s = q
i:
	aN = m.G1
	if aN != 0 {
		goto j
	}
	e = base.B2i32(c == 0)
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	G = g
	t = e
	i = h
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	I = G
o:
	aR = m.G1
	ac = 0
	if base.B2i32(aR == ac)|base.B2i32(s == ac) != 0 {
		goto p
	}
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	ad = I
s:
	aU = m.G1
	if aU == 0 {
		goto t
	}
	v = c
	w = ad
	x = t
u:
	aX = m.G1
	if aX == 0 {
		goto v
	}
	y = v
w:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(s == 1) != 0 {
		goto x
	}
	av = w
y:
	aw = y
	T = av
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	p = aw
	C = T
	D = x
	E = i
a:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(s == 2) != 0 {
		goto B
	}
C:
	bK = m.G1
	if bK == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c = aC
	g = aF
	Z = aD
	h = aE
	goto g
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = Y
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = U
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = X
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	m.StepsLeft = b
	return 0
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	s = aM
	goto i
j:
	e = Z
	goto k
l:
	if e != 0 {
		p = c
		C = g
		D = e
		E = h
		goto a
	}
	if c&3 != 0 {
		p = c
		C = g
		D = e
		E = h
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP&31 != 12 {
		p = c
		C = g
		D = e
		E = h
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = aa & -2
	G = ab
	t = ab
	i = aa
	goto m
n:
	u = G
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 18081052 {
		ad = u
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if H != 0 {
		u = H
		goto E
	}
	I = H
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, t, 18081052)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		U = c
		V = I
		W = t
		X = i
		Y = 0
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ae = c + 20
	af = 0
	if i&1 == af {
		goto F
	}
	J = ae
G:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(J+8))))
	v = J
	w = af
	x = base.B2i32(aW != 1)
	goto u
F:
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	J = aV
	goto G
v:
	if x != 0 {
		aw = v
		T = w
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	y = aY
	goto w
x:
	z = 0
	a0 = m.G1
	if a0 == 2 {
		goto H
	}
	d = y
	j = z
	ag = z
I:
	a8 = m.G1
	if a8 == 2 {
		goto J
	}
	A = z
K:
	bf = m.G1
	if bf != 0 {
		goto L
	}
	f = base.B2i32(d == 0)
M:
	bg = m.G1
	if bg == 0 {
		goto N
	}
	k = j
	l = f
	aj = z
O:
	bi = m.G1
	if bi == 0 {
		goto P
	}
Q:
	bj = m.G1
	al = 0
	if base.B2i32(bj == al)|base.B2i32(A == al) != 0 {
		goto R
	}
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
U:
	bm = m.G1
	if bm == 0 {
		goto V
	}
	n = k
	o = l
c:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(A == 1) != 0 {
		goto W
	}
X:
	br = m.G1
	if br == 0 {
		goto Y
	}
	aq = d
	ar = n
	as = o
Z:
	bs = m.G1
	if bs == 0 {
		goto aa
	}
	N = aq
ab:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(A == 2) != 0 {
		goto ac
	}
ad:
	bw = m.G1
	if bw == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = 1
	bG = m.G1
	if bG == au {
		U = y
		V = w
		W = x
		X = i
		Y = au
		goto b
	}
	av = at
	goto y
H:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	d = a5
	j = a7
	ag = a6
	goto I
d:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = R
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(S))) = O
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = P
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 12
	at = 0
	goto e
J:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	A = be
	goto K
L:
	f = ag
	goto M
N:
	if f != 0 {
		n = j
		o = f
		goto c
	}
	if d&3 != 0 {
		n = j
		o = f
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh&31 != 12 {
		n = j
		o = f
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ai = ah & -2
	k = ah
	l = ai
	aj = ai
	goto O
P:
	L = aj
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 17965940 {
		goto U
	}
	ak = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if ak != 0 {
		L = ak
		goto af
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4019(m, l, 17965940)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		O = d
		P = k
		Q = l
		R = 0
		goto d
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	am = d + 20
	if k&1 == 0 {
		goto ag
	}
	B = am
ah:
	if B == 0 {
		aq = B
		ar = k
		as = l
		goto Z
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[38]))))
	an = 3
	if bo&an != an {
		goto ai
	}
	ao = 0
aj:
	at = ao
	goto e
ag:
	bn = *(*int32)(unsafe.Add(a, uint32(am)))
	B = bn
	goto ah
ai:
	ao = 6
	goto aj
W:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16831287)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bq = m.G1
	if bq == ap {
		O = d
		P = n
		Q = o
		R = ap
		goto d
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bt = *(*int32)(unsafe.Add(a, _consts[65]))
	N = bt
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, N, 16831196, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		O = N
		P = ar
		Q = as
		R = 2
		goto d
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b
	return T
B:
	m.StepsLeft = b - 1
	Fn4020(m, p, 16796625)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		U = p
		V = C
		W = D
		X = E
		Y = 2
		goto b
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7470(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var l, n, o, D, p, E, q, r, s, d, e, j, f, F, k, G int32
	var t, u, H, I, v, w, x, J, g, b, K, L, N, O, h, y int32
	var i, z, P, A, B, C int32
	var Q int64
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if uint32(l) < uint32(n) {
		o = 20
		D = *(*int32)(unsafe.Add(a, uint32(l1+o)))
		p = l0 + 2
		E = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		r = l0 + o
		s = *(*int32)(unsafe.Add(a, uint32(r)))
		d = int32(int64(s) + int64(int32(12)<<(uint(q)%32)))
		e = 0
		j = l
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			f = D + j*12
			F = *(*int32)(unsafe.Add(a, uint32(f)))
			if F != -1 {
				k = s + e*12
				if f != k {
					G = *(*int32)(unsafe.Add(a, uint32(f)+8))
					*(*int32)(unsafe.Add(a, uint32(k)+8)) = G
					Q = *(*int64)(unsafe.Add(a, uint32(f)))
					*(*int64)(unsafe.Add(a, uint32(k))) = Q
				} else {
				}
				if base.B2i32(uint32(q) < 5)|base.B2i32(d == 0) != 0 {
				} else {
					t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
					u = -1
					H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
					I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
					v = *(*int32)(unsafe.Add(a, uint32(f)))
					w = v
					x = v
					for {
						c--
						if c < 0 {
							c = base.StepsOut(m, c)
						}
						if 5 <= uint32(t) {
							J = *(*int32)(unsafe.Add(a, uint32(r)))
							g = int32(int64(J) + int64(int32(12)<<(uint(t)%32)))
						} else {
							g = 0
						}
						b = w & int32(int64(u<<(uint(H)%32))^int64(u))
						switch I {
						case 0:
							K = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
							h = K
						case 1:
							L = int32(*(*uint16)(unsafe.Add(a, uint32(g+b<<1))))
							h = L
						case 2:
							N = *(*int32)(unsafe.Add(a, uint32(g+b<<2)))
							h = N
						default:
							O = *(*int32)(unsafe.Add(a, uint32(g+b<<2)))
							h = O
						}
						if 2 <= uint32(h) {
							y = int32(uint32(x) >> 11)
							w = y + b*5 + 1
							x = y
							continue
						}
						break
						break
					}
					i = e + 2
					switch E {
					case 0:
						*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(i)
					case 1:
						*(*uint16)(unsafe.Add(a, uint32(d+b<<1))) = uint16(i)
					case 2:
						*(*int32)(unsafe.Add(a, uint32(d+b<<2))) = i
					default:
						*(*int32)(unsafe.Add(a, uint32(d+b<<2))) = i
					}
				}
				z = l0 + 12
				P = *(*int32)(unsafe.Add(a, uint32(z)))
				A = 1
				*(*int32)(unsafe.Add(a, uint32(z))) = P + A
				B = e + A
			} else {
				B = e
			}
			C = j + 1
			if C != n {
				e = B
				j = C
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = c
	return
}
func Fn7523(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, G, H, I, J, K, i, L, N, O, b, r, s, P, Q, R int32
	var S, T, U, V, t, W, u, f, j, v, X, w, x, k, g, Y int32
	var y, l, Z, z, aa, ab, h, ac, A, B, ad, ae, n, af, ag, C int32
	var D, d, o, ah, E, ai, p, F, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, q, at, au, av int32
	e = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	b = l0
	r = e
	s = e
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	t = e
f:
	W = m.G1
	if W == 0 {
		goto g
	}
	f = r
	j = s
	v = e
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	k = f
	g = j
j:
	Y = m.G1
	if g != 0 {
		goto k
	}
	y = 1
l:
	l = 0
	Z = m.G1
	if base.B2i32(Z == l)|base.B2i32(t == l) != 0 {
		goto m
	}
	z = l
n:
	if z != 0 {
		goto o
	}
	h = k
p:
	ac = m.G1
	if ac == 0 {
		goto q
	}
	C = h
	D = g
r:
	d = C
	o = D
s:
	ah = m.G1
	if ah == 0 {
		goto t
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
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b = L
	r = N
	s = O
	goto d
u:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
	m.StepsLeft = c
	return 0
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	t = V
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	f = u
	j = -17
	v = base.B2i32(uint32(u&532676608) < 12582912)
	goto h
i:
	if v != 0 {
		d = f
		o = j
		goto s
	}
	w = 127
	x = int32(uint32(f)>>22) & w
	k = x
	g = base.B2i32(x != w)
	goto j
k:
	y = Y
	goto l
m:
	z = y
	goto n
o:
	m.StepsLeft = c - 1
	aa = Fn3568(m, b)
	a = m.M
	c = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto u
	}
	h = aa
	goto p
q:
	A = 0
	if h < A {
		n = A
		goto b
	}
	B = h & 16777215
	ad = *(*int32)(unsafe.Add(a, _consts[29]))
	if ad <= B {
		n = 0
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(B<<4)+uint32(_consts[31])))
	n = ae
b:
	af = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	C = ag
	D = -16 - af
	goto r
t:
	if d&8192 == 0 {
		goto v
	}
	if d&1073745920 != 0 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+20)))
	m.StepsLeft = c
	return am
v:
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	if d&31 != 26 {
		goto a
	}
	if d&118810 == 53274 {
		goto a
	}
	if d&131072 != 0 {
		goto x
	}
	E = 1610612736
y:
	p = E
z:
	F = 66584576
	if p&F != F {
		goto A
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj+16))))
	m.StepsLeft = c
	return ak + o
a:
	ai = *(*int32)(unsafe.Add(a, uint32(b+8)))
	p = ai
	goto z
x:
	E = 1879048193
	goto y
A:
	m.StepsLeft = c
	return o + (int32(uint32(p)>>17)&508 + 12)
w:
	al = *(*int32)(unsafe.Add(a, uint32(b+12)))
	m.StepsLeft = c
	return al
}
func Fn7616(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, C, D, E, F, G, p, H, I, J, d, u, v, K, L, N int32
	var O, P, Q, R, e, S, T, w, x, c, y, f, U, V, W, z int32
	var X, Y, q, Z, i, aa, g, ab, ac, A, ad, j, ae, B, af, k int32
	var ag, ah, ai, r, aj, s, ak, al, am, l, n, o, an, ao, ap, aq int32
	var ar, as, t, at, au, av int32
	h = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	d = l0
	u = h
	v = h
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	e = h
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	c = u
	y = h
	f = v
h:
	U = m.G1
	if U == 0 {
		goto i
	}
j:
	W = m.G1
	z = 0
	if base.B2i32(W == z)|base.B2i32(e == z) != 0 {
		goto k
	}
	q = c
l:
	Z = m.G1
	if Z == 0 {
		goto m
	}
n:
	i = q
o:
	aa = m.G1
	if aa != 0 {
		goto p
	}
	g = f + 12
q:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	j = i
s:
	ae = m.G1
	if ae == 0 {
		goto t
	}
	k = j
u:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
w:
	ai = m.G1
	if ai == 0 {
		goto x
	}
	r = k
y:
	aj = m.G1
	if aj == 0 {
		goto z
	}
	s = r
A:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	am = m.G1
	if am == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d = H
	u = I
	v = J
	goto d
a:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = o
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
	m.StepsLeft = b
	return 0
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = R
	goto f
g:
	T = m.G0
	w = T - 16
	m.G0 = w
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	c = x
	y = base.B2i32(x == 0)
	f = w
	goto h
i:
	if y != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&31 == 5 {
		i = c
		goto o
	}
b:
	goto j
k:
	m.StepsLeft = b - 1
	X = Fn6094(m, c, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		l = d
		n = c
		o = 0
		goto a
	}
	q = X
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	goto n
p:
	g = d
	goto q
r:
	m.StepsLeft = b - 1
	ac = Fn7614(m, i, g)
	a = m.M
	b = m.StepsLeft
	A = 1
	ad = m.G1
	if ad == A {
		l = g
		n = i
		o = A
		goto a
	}
	j = ac
	goto s
t:
	if j != 0 {
		r = j
		goto y
	}
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if af != 0 {
		s = B
		goto A
	}
	k = B
	goto u
v:
	m.StepsLeft = b - 1
	Fn3993(m, k, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		l = g
		n = k
		o = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.G0 = f + 16
	m.StepsLeft = b
	return r
B:
	m.StepsLeft = b - 1
	Fn3993(m, s, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		l = g
		n = s
		o = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, V, W, X, Y, Z, k, aa, ab, ac, ad, b, u, v, F, ae int32
	var af, ag, ah, ai, aj, ak, h, al, i, am, an, l, n, G, H, ao int32
	var I, ap, aq, ar, J, d, as, at, w, au, av, aw, ax, ay, e, az int32
	var aA, aB, aC, aD, aE, x, y, z, o, K, L, aF, aG, aH, aI, aJ int32
	var aK, aL, N, aM, aN, A, O, B, C, aO, P, aP, aQ, Q, aR, aS int32
	var aT, aU, aV, aW, aX, f, aY, aZ, a0, R, S, a1, D, a2, g, j int32
	var a3, a4, a5, T, U, a6, a7, E, a8, a9, ba, p, q, r, bb, bc int32
	var bd, be, bf, bg, s, bh, bi, bj int32
	t = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	b = l0
	u = l1
	v = l2
	F = t
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	h = t
g:
	al = m.G1
	if al != 0 {
		goto h
	}
	i = base.B2i32(b == 0)
i:
	am = m.G1
	an = m.G1
	if an != 0 {
		goto j
	}
	if i != 0 {
		g = b
		j = i
		goto b
	}
	if b&3 != 0 {
		g = b
		j = i
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l&2048 != 0 {
		g = b
		j = l
		goto b
	}
	n = l
	G = base.B2i32(l&16415 != 16389)
k:
	if G != 0 {
		goto l
	}
	H = 1
m:
	if H != 0 {
		goto n
	}
	d = n
o:
	as = m.G1
	if as == 0 {
		goto p
	}
q:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	D = b
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	g = D
	j = d
b:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
v:
	a5 = m.G1
	if a5 == 0 {
		goto w
	}
	T = g
	U = j
x:
	a6 = m.G1
	if a6 == 0 {
		goto y
	}
	E = T
z:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
B:
	ba = m.G1
	if ba == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b = aa
	u = ab
	v = ac
	F = ad
	goto e
a:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = r
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(s))) = p
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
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
	h = ak
	goto g
h:
	i = F
	goto i
j:
	n = i
	G = t
	goto k
l:
	H = am
	goto m
n:
	ao = m.G1
	I = 0
	if base.B2i32(ao == I)|base.B2i32(h == I) != 0 {
		goto D
	}
E:
	aq = m.G1
	if aq != 0 {
		goto F
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	J = ar
G:
	d = J
	goto o
D:
	m.StepsLeft = c - 1
	Fn7564(m, b)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		p = b
		q = n
		r = 0
		goto a
	}
	goto E
F:
	J = n
	goto G
p:
	if d&524288 != 0 {
		T = b
		U = d
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d | 524288
	goto q
r:
	w = 0
	au = m.G1
	if au == 2 {
		goto H
	}
	x = u
	y = v
	z = 3003
	o = b
	K = w
	L = w
I:
	aF = m.G1
	if aF == 2 {
		goto J
	}
	N = w
K:
	aM = m.G1
	if aM == 0 {
		goto L
	}
	B = K
	C = L
M:
	aO = m.G1
	P = 0
	if base.B2i32(aO == P)|base.B2i32(N == P) != 0 {
		goto N
	}
	Q = o
O:
	aR = m.G1
	if aR == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = 1
	a1 = m.G1
	if a1 == S {
		p = b
		q = d
		r = S
		goto a
	}
	D = R
	goto s
H:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = az
	y = aA
	z = aB
	o = aC
	K = aE
	L = aD
	goto I
Q:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 24
	R = 0
	goto c
J:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	N = aL
	goto K
L:
	aN = m.G0
	A = aN - 16
	m.G0 = A
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = O
	B = O
	C = A
	goto M
N:
	m.StepsLeft = c - 1
	aP = Fn4149(m, B, x, y, z, o)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto Q
	}
	Q = aP
	goto O
P:
	m.G0 = C + 16
	R = Q
	goto c
t:
	m.StepsLeft = c
	return D
u:
	m.StepsLeft = c - 1
	Fn4103(m, g)
	a = m.M
	c = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		p = g
		q = j
		r = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a7 = *(*int32)(unsafe.Add(a, _consts[57]))
	E = a7
	goto z
A:
	m.StepsLeft = c - 1
	Fn3993(m, E, 16860669, 0)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		p = E
		q = U
		r = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ak, al, am, an, ao, f, ap, aq, ar, as, at, c, g, k, Q int32
	var R, au, av, aw, ax, ay, az, aA, l, aB, n, h, aC, aD, u, S int32
	var aE, aF, T, v, U, aG, aH, w, V, x, aI, aJ, y, W, aK, X int32
	var aL, aM, o, Y, Z, aN, aa, z, p, aO, ab, A, aP, aQ, aR, aS int32
	var aT, d, aU, aV, aW, aX, aY, aZ, q, B, C, D, E, ac, a0, a1 int32
	var a2, a3, a4, a5, a6, ad, a7, a8, F, a9, ae, ba, bb, af, bc, bd int32
	var be, bf, bg, bh, bi, e, bj, bk, bl, ag, bm, G, bn, H, r, s int32
	var bo, bp, ah, bq, I, br, t, J, K, bs, ai, aj, bt, bu, L, N int32
	var O, P, bv, bw, bx, by, bz, bA, i, bB, bC, bD int32
	j = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	c = l0
	g = l1
	k = l2
	Q = j
	R = j
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	l = j
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	n = Q
	h = R
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	w = n
	V = j
	x = h
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	z = w
	p = x
m:
	aO = m.G1
	ab = 0
	if base.B2i32(aO == ab)|base.B2i32(l == ab) != 0 {
		goto n
	}
	G = c
o:
	bn = m.G1
	if bn == 0 {
		goto p
	}
	H = G
	r = z
	s = p
q:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	I = H
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	t = I
	J = r
	K = s
b:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(l == 2) != 0 {
		goto u
	}
v:
	bu = m.G1
	if bu == 0 {
		goto w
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
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = ap
	g = aq
	k = ar
	Q = at
	R = as
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = P
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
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
	l = aA
	goto g
h:
	n = base.B2i32(c <= 0)
	h = 1
	goto i
j:
	if n != 0 {
		t = c
		J = n
		K = h
		goto b
	}
	if c != 1 {
		goto x
	}
	u = 0
	S = h
y:
	if S == 0 {
		t = c
		J = u
		K = h
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = m.G0
	T = 16
	v = aF - T
	m.G0 = v
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = U
	aG = *(*int32)(unsafe.Add(a, uint32(U+8)))
	m.StepsLeft = b - 1
	aH = Fn8588(m, aG)
	a = m.M
	b = m.StepsLeft
	m.G0 = v + T
	w = u
	V = base.B2i32(aH != 0)
	x = aE
	goto k
x:
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	u = base.B2i32(aD&-3 != 0)
	S = base.B2i32(c == 2)
	goto y
l:
	if V != 0 {
		H = c
		r = w
		s = x
		goto q
	}
	aJ = m.G0
	y = aJ - 16
	m.G0 = y
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = W
	aK = *(*int32)(unsafe.Add(a, uint32(W+8)))
	m.StepsLeft = b - 1
	X = Fn8605(m, aK)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto z
	}
	o = 0
A:
	m.G0 = y + 16
	Y = 0
	Z = base.B2i32(o&1 == Y)
	if Z == Y {
		goto B
	}
	m.StepsLeft = b - 1
	aN = Fn7945(m, o)
	a = m.M
	b = m.StepsLeft
	aa = aN
C:
	z = Z
	p = aa
	goto m
z:
	aL = *(*int32)(unsafe.Add(a, uint32(X+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+32)))
	o = aM
	goto A
B:
	aa = o<<8 | 14
	goto C
n:
	A = 0
	aP = m.G1
	if aP == 2 {
		goto D
	}
	q = k
	B = p
	C = c
	D = g
	E = A
	ac = A
E:
	a0 = m.G1
	if a0 == 2 {
		goto F
	}
	ad = A
G:
	a7 = m.G1
	if a7 == 0 {
		goto H
	}
	F = ac
I:
	a9 = m.G1
	ae = 0
	if base.B2i32(a9 == ae)|base.B2i32(ad == ae) != 0 {
		goto J
	}
	af = q
K:
	bc = m.G1
	if bc == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bm = m.G1
	if bm == 1 {
		L = c
		N = z
		O = p
		P = 0
		goto a
	}
	G = ag
	goto o
D:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = aU
	B = aV
	C = aW
	D = aX
	E = aY
	ac = aZ
	goto E
M:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 24
	ag = 0
	goto c
F:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ad = a6
	goto G
H:
	m.StepsLeft = b - 1
	a8 = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	F = a8
	goto I
J:
	m.StepsLeft = b - 1
	ba = Fn3843(m, q, B, C, D, E, F)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto M
	}
	af = ba
	goto K
L:
	ag = af
	goto c
p:
	m.StepsLeft = b
	return G
r:
	m.StepsLeft = b - 1
	bp = Fn7648(m, k, s, r, 4327, 2)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bq = m.G1
	if bq == ah {
		L = H
		N = r
		O = s
		P = ah
		goto a
	}
	I = bp
	goto s
t:
	m.StepsLeft = b
	return I
u:
	ai = 1
	aj = 2
	m.StepsLeft = b - 1
	Fn8601(m, t, ai, aj)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == ai {
		L = t
		N = J
		O = K
		P = aj
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7749(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, a5, a6, a7, a8, a9, ao, ba, bb, c, ap, bc, bd, be, bf, bg int32
	var bh, bi, j, bj, bk, k, bl, aq, bm, ar, bn, bo, Q, bp, bq, l int32
	var as, br, n, bs, bt, bu, bv, bw, o, bx, by, bz, bA, bB, d, at int32
	var au, R, S, bC, bD, bE, bF, bG, bH, bI, v, bJ, av, w, x, bK int32
	var aw, bL, ax, bM, bN, f, bO, y, T, z, A, bP, ay, az, B, C int32
	var bQ, aA, bR, bS, aB, bT, aC, U, bU, bV, aD, bW, aE, aF, V, W int32
	var bX, bY, bZ, b0, aG, h, b1, aH, X, Y, Z, aa, ab, b2, b3, b4 int32
	var b5, b6, b7, p, b8, b9, ca, aI, cb, cc, aJ, cd, ce, D, cf, aK int32
	var E, F, cg, ch, aL, aM, aN, ci, cj, ck, G, cl, cm, cn, aO, co int32
	var q, cp, cq, cr, cs, ct, r, cu, cv, cw, cx, cy, e, aP, aQ, ac int32
	var ad, cz, cA, cB, cC, cD, cE, cF, H, cG, aR, I, J, cH, aS, cI int32
	var aT, cJ, cK, g, cL, K, ae, L, N, cM, aU, aV, O, P, cN, aW int32
	var cO, cP, aX, cQ, aY, af, cR, cS, aZ, cT, a0, a1, ag, ah, cU, cV int32
	var cW, cX, a2, i, cY, a3, ai, aj, ak, al, am, cZ, c0, c1, c2, c3 int32
	var c4, s, c5, c6, c7, c8, c9, t, u, da, db, dc, dd, de, df, a4 int32
	var dg, dh, di int32
	an = 0
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	c = l0
	ap = an
j:
	bc = m.G1
	if bc == 2 {
		goto k
	}
	j = an
l:
	bj = m.G1
	if bj == 0 {
		goto m
	}
	k = ap
n:
	bl = m.G1
	if k != 0 {
		goto o
	}
	aq = 1
p:
	if aq != 0 {
		goto q
	}
	aO = k
r:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 4) != 0 {
		goto s
	}
d:
	c9 = m.G1
	if c9 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 8
	a9 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(ao)))
	bb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c = ba
	ap = bb
	goto j
a:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = u
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = c
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = t
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	m.StepsLeft = b
	return 0
k:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	j = bi
	goto l
m:
	bk = *(*int32)(unsafe.Add(a, uint32(c+12)))
	k = base.B2i32(bk < 2)
	goto n
o:
	aq = bl
	goto p
q:
	bm = m.G1
	ar = 0
	if base.B2i32(bm == ar)|base.B2i32(j == ar) != 0 {
		goto u
	}
	Q = k
v:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto w
	}
	l = base.B2i32(Q == 0)
x:
	if l != 0 {
		goto y
	}
	as = 1
z:
	if as != 0 {
		goto A
	}
B:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	G = l
D:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	cn = m.G1
	if cn == 0 {
		goto G
	}
	aO = G
	goto r
u:
	m.StepsLeft = b - 1
	bn = Fn7602(m, c)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		t = k
		u = 0
		goto a
	}
	Q = bn
	goto v
w:
	l = Q
	goto x
y:
	as = bp
	goto z
A:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(j == 1) != 0 {
		goto H
	}
I:
	cc = m.G1
	if cc == 0 {
		goto J
	}
	goto B
H:
	n = 0
	bs = m.G1
	if bs == 2 {
		goto K
	}
	d = c
	at = n
	au = n
	R = n
	S = n
L:
	bC = m.G1
	if bC == 2 {
		goto M
	}
	v = n
N:
	bJ = m.G1
	if bJ == 0 {
		goto O
	}
	w = at
	x = au
P:
	bK = m.G1
	if x != 0 {
		goto Q
	}
	aw = 1
R:
	if aw == 0 {
		h = w
		goto b
	}
	bL = m.G1
	ax = 0
	if base.B2i32(bL == ax)|base.B2i32(v == ax) != 0 {
		goto S
	}
T:
	bN = m.G1
	if bN == 0 {
		goto U
	}
	y = w
	T = x
	z = R
	A = S
V:
	bP = m.G1
	if bP == 0 {
		goto W
	}
	B = y
	C = T
X:
	bQ = m.G1
	if C != 0 {
		goto Y
	}
	aA = 1
Z:
	if aA != 0 {
		goto aa
	}
	U = B
ab:
	bU = m.G1
	if bU == 0 {
		goto ac
	}
	aE = U
	aF = C
ad:
	V = aE
	W = aF
ae:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(v == 2) != 0 {
		goto af
	}
ag:
	bZ = m.G1
	if bZ == 0 {
		goto ah
	}
	aG = V
ai:
	h = aG
b:
	b1 = m.G1
	aH = 3145728
	if base.B2i32(b1 == 0)&base.B2i32(h&aH == aH) != 0 {
		goto aj
	}
g:
	aI = 1
	cb = m.G1
	if cb == aI {
		t = l
		u = aI
		goto a
	}
	goto I
K:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 20
	bw = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	by = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = bx
	at = bB
	au = by
	R = bA
	S = bz
	goto L
e:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Z
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	goto g
M:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	v = bI
	goto N
O:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	w = av
	x = base.B2i32(av&1074288640 == 0)
	goto P
Q:
	aw = bK
	goto R
S:
	m.StepsLeft = b - 1
	Fn7531(m, d)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		X = w
		Y = x
		Z = R
		aa = S
		ab = 0
		goto e
	}
	goto T
U:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f&8192 == 0 {
		h = f
		goto b
	}
	if d == 0 {
		h = f
		goto b
	}
	if d&3 != 0 {
		h = f
		goto b
	}
	if f&1073745920 == 0 {
		h = f
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d+12)))
	y = f
	T = 1
	z = base.B2i32(uint32(f&532676608) < 12582912)
	A = bO
	goto V
W:
	if z != 0 {
		V = y
		W = T
		goto ae
	}
	ay = 127
	az = int32(uint32(y)>>22) & ay
	B = az
	C = base.B2i32(az != ay)
	goto X
Y:
	aA = bQ
	goto Z
aa:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(v == 1) != 0 {
		goto ak
	}
	aC = B
al:
	U = aC
	goto ab
ak:
	m.StepsLeft = b - 1
	bS = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bT = m.G1
	if bT == aB {
		X = B
		Y = C
		Z = z
		aa = A
		ab = aB
		goto e
	}
	aC = bS
	goto al
ac:
	m.StepsLeft = b - 1
	bV = Fn3575(m, U)
	a = m.M
	b = m.StepsLeft
	aD = bV + 12
	bW = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = aD
	aF = bW
	goto ad
af:
	m.StepsLeft = b - 1
	Fn7521(m, d, A, 0, W)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		X = V
		Y = W
		Z = z
		aa = A
		ab = 2
		goto e
	}
	goto ag
ah:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = b0
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(d))) = h & -3145729
	goto g
J:
	aJ = c + 16
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cd&32 != 0 {
		goto am
	}
	D = aJ
an:
	cf = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aK = cf + D - 1
	if uint32(aK) <= uint32(D) {
		goto d
	}
	E = D
	F = aK
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(cg)
	aL = 1
	aM = E + aL
	aN = F - aL
	if uint32(aM) < uint32(aN) {
		E = aM
		F = aN
		goto ao
	}
	goto d
am:
	ce = *(*int32)(unsafe.Add(a, uint32(aJ)))
	D = ce
	goto an
C:
	m.StepsLeft = b - 1
	cj = Fn7748(m, c)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		t = l
		u = 2
		goto a
	}
	G = cj
	goto D
E:
	m.StepsLeft = b - 1
	Fn7584(m, c, G)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		t = G
		u = 3
		goto a
	}
	goto F
G:
	m.StepsLeft = b
	return c
s:
	q = 0
	cp = m.G1
	if cp == 2 {
		goto ap
	}
	e = c
	aP = q
	aQ = q
	ac = q
	ad = q
aq:
	cz = m.G1
	if cz == 2 {
		goto ar
	}
	H = q
as:
	cG = m.G1
	if cG == 0 {
		goto at
	}
	I = aP
	J = aQ
au:
	cH = m.G1
	if J != 0 {
		goto av
	}
	aS = 1
aw:
	if aS == 0 {
		i = I
		goto c
	}
	cI = m.G1
	aT = 0
	if base.B2i32(cI == aT)|base.B2i32(H == aT) != 0 {
		goto ax
	}
ay:
	cK = m.G1
	if cK == 0 {
		goto az
	}
	K = I
	ae = J
	L = ac
	N = ad
aA:
	cM = m.G1
	if cM == 0 {
		goto aB
	}
	O = K
	P = ae
aC:
	cN = m.G1
	if P != 0 {
		goto aD
	}
	aW = 1
aE:
	if aW != 0 {
		goto aF
	}
	af = O
aG:
	cR = m.G1
	if cR == 0 {
		goto aH
	}
	a0 = af
	a1 = P
aI:
	ag = a0
	ah = a1
aJ:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(H == 2) != 0 {
		goto aK
	}
aL:
	cW = m.G1
	if cW == 0 {
		goto aM
	}
	a2 = ag
aN:
	i = a2
c:
	cY = m.G1
	a3 = 3145728
	if base.B2i32(cY == 0)&base.B2i32(i&a3 == a3) != 0 {
		goto aO
	}
h:
	c8 = m.G1
	if c8 == 1 {
		t = aO
		u = 4
		goto a
	}
	goto d
ap:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 20
	ct = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = cu
	aP = cy
	aQ = cv
	ac = cx
	ad = cw
	goto aq
f:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = am
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ak
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 20
	goto h
ar:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	H = cF
	goto as
at:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	I = aR
	J = base.B2i32(aR&1074288640 == 0)
	goto au
av:
	aS = cH
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn7531(m, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		ai = I
		aj = J
		ak = ac
		al = ad
		am = 0
		goto f
	}
	goto ay
az:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g&8192 == 0 {
		i = g
		goto c
	}
	if e == 0 {
		i = g
		goto c
	}
	if e&3 != 0 {
		i = g
		goto c
	}
	if g&1073745920 == 0 {
		i = g
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	K = g
	ae = 1
	L = base.B2i32(uint32(g&532676608) < 12582912)
	N = cL
	goto aA
aB:
	if L != 0 {
		ag = K
		ah = ae
		goto aJ
	}
	aU = 127
	aV = int32(uint32(K)>>22) & aU
	O = aV
	P = base.B2i32(aV != aU)
	goto aC
aD:
	aW = cN
	goto aE
aF:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(H == 1) != 0 {
		goto aP
	}
	aY = O
aQ:
	af = aY
	goto aG
aP:
	m.StepsLeft = b - 1
	cP = Fn3568(m, e)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cQ = m.G1
	if cQ == aX {
		ai = O
		aj = P
		ak = L
		al = N
		am = aX
		goto f
	}
	aY = cP
	goto aQ
aH:
	m.StepsLeft = b - 1
	cS = Fn3575(m, af)
	a = m.M
	b = m.StepsLeft
	aZ = cS + 12
	cT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = aZ
	a1 = cT
	goto aI
aK:
	m.StepsLeft = b - 1
	Fn7521(m, e, N, 0, ah)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		ai = ag
		aj = ah
		ak = L
		al = N
		am = 2
		goto f
	}
	goto aL
aM:
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = cX
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(e))) = i & -3145729
	goto h
t:
	m.StepsLeft = b
	return c
}
func Fn7788(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ao, ap, aq, ar, as, g, at, au, av, aw, ax, h, I, r, s int32
	var t, ay, az, aA, aB, aC, aD, aE, u, aF, aG, J, v, K, aH, aI int32
	var j, aJ, aK, w, L, aL, N, aM, aN, k, O, P, Q, aO, R, S int32
	var x, l, aP, T, n, aQ, aR, aS, aT, aU, c, aV, aW, aX, aY, aZ int32
	var a0, o, y, z, A, B, U, a1, a2, a3, a4, a5, a6, a7, V, a8 int32
	var a9, C, ba, W, bb, bc, X, bd, be, bf, bg, bh, bi, bj, d, bk int32
	var bl, bm, Y, bn, D, bo, e, Z, aa, bp, ab, bq, E, F, br, p int32
	var ac, q, ad, bs, bt, bu, ae, bv, af, G, bw, bx, ag, by, bz, H int32
	var ah, bA, bB, ai, aj, ak, al, am, an, bC, bD, bE, bF, bG, bH, i int32
	var bI, bJ, bK int32
	_ = bx
	f = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	h = l0
	I = f
	r = f
	s = f
	t = f
e:
	ay = m.G1
	if ay == 2 {
		goto f
	}
	u = f
g:
	aF = m.G1
	if aF == 0 {
		goto h
	}
	j = I
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	x = j
	l = r
k:
	aP = m.G1
	T = 0
	if base.B2i32(aP == T)|base.B2i32(u == T) != 0 {
		goto l
	}
	D = h
m:
	bo = m.G1
	if bo == 0 {
		goto n
	}
	e = D
	Z = x
	aa = l
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	E = Z
	F = t
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	p = E
	ac = aa
s:
	q = ac
	ad = s
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	if bs == 0 {
		goto u
	}
	G = ad
v:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
x:
	bz = m.G1
	if bz == 0 {
		goto y
	}
a:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	av = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = at
	I = ax
	r = au
	s = aw
	t = av
	goto e
b:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = an
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = am
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	m.StepsLeft = b
	return 0
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	u = aE
	goto g
h:
	aG = m.G0
	J = 16
	v = aG - J
	m.G0 = v
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	aH = *(*int32)(unsafe.Add(a, uint32(K+8)))
	m.StepsLeft = b - 1
	aI = Fn8588(m, aH)
	a = m.M
	b = m.StepsLeft
	m.G0 = v + J
	j = base.B2i32(aI != 0)
	goto i
j:
	if j != 0 {
		e = h
		Z = j
		aa = r
		goto o
	}
	aK = m.G0
	w = aK - 16
	m.G0 = w
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = L
	aL = *(*int32)(unsafe.Add(a, uint32(L+8)))
	m.StepsLeft = b - 1
	N = Fn8605(m, aL)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto A
	}
	k = 0
B:
	m.G0 = w + 16
	O = 0
	P = base.B2i32(k&1 == O)
	if P == O {
		goto C
	}
	m.StepsLeft = b - 1
	aO = Fn7945(m, k)
	a = m.M
	b = m.StepsLeft
	R = P
	S = aO
D:
	x = R
	l = S
	goto k
A:
	aM = *(*int32)(unsafe.Add(a, uint32(N+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+32)))
	k = aN
	goto B
C:
	Q = k << 8
	R = Q
	S = Q | 14
	goto D
l:
	n = 0
	aQ = m.G1
	if aQ == 2 {
		goto E
	}
	o = h
	y = l
	z = n
	A = n
	B = 4328
	U = n
F:
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	V = n
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
	C = U
J:
	ba = m.G1
	W = 0
	if base.B2i32(ba == W)|base.B2i32(V == W) != 0 {
		goto K
	}
	X = o
L:
	bd = m.G1
	if bd == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		ai = h
		aj = x
		ak = l
		al = s
		am = t
		an = 0
		goto b
	}
	D = Y
	goto m
E:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = aV
	y = aW
	z = aX
	A = aY
	B = aZ
	U = a0
	goto F
N:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 24
	Y = 0
	goto c
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	V = a7
	goto H
I:
	m.StepsLeft = b - 1
	a9 = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	C = a9
	goto J
K:
	m.StepsLeft = b - 1
	bb = Fn3843(m, o, y, z, A, B, C)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto N
	}
	X = bb
	goto L
M:
	Y = X
	goto c
n:
	m.StepsLeft = b
	return D
p:
	ab = e + 12
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	E = base.B2i32(bq <= 0)
	F = ab
	goto q
r:
	if E != 0 {
		goto a
	}
	p = e + 16
	ac = 0
	goto s
u:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bt&32 != 0 {
		goto O
	}
	ae = p
P:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ae+q))))
	af = 1
	G = bv<<(uint(af)%32) | af
	goto v
O:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = bu
	goto P
w:
	m.StepsLeft = b - 1
	bx = Fn8777(m, G)
	a = m.M
	b = m.StepsLeft
	ag = 1
	by = m.G1
	if by == ag {
		ai = e
		aj = p
		ak = q
		al = G
		am = F
		an = ag
		goto b
	}
	goto x
y:
	H = q + 1
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	bA = base.B2i32(H < ah)
	if H < ah {
		q = H
		ad = bA
		goto t
	}
	goto a
z:
	m.StepsLeft = b
	return e
}
func Fn7804(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ax, ay, az, aA, aB, k, aC, aD, aE, aF, aG, c, Z, aa, ab int32
	var ac, aH, aI, aJ, aK, aL, aM, aN, g, aO, l, aP, D, aQ, aR, ad int32
	var v, aS, E, ae, aT, aU, F, af, aV, aW, G, ag, aX, aY, ah, w int32
	var aZ, H, h, ai, aj, a0, ak, a1, a2, al, am, d, an, n, I, J int32
	var K, a3, x, a4, a5, a6, y, a7, ao, ap, a8, a9, L, i, ba, bb int32
	var aq, bc, j, bd, be, bf, bg, bh, z, bi, N, bj, bk, bl, bm, bn int32
	var O, bo, bp, bq, P, ar, Q, br, bs, bt, bu, bv, bw, bx, A, by int32
	var bz, o, B, R, bA, as, at, bB, bC, p, bD, C, bE, S, T, bF int32
	var au, bG, bH, e, bI, bJ, bK, bL, bM, U, bN, V, W, X, bO, bP int32
	var bQ, bR, bS, bT, Y, bU, bV, bW, av, bX, aw, bY, q, r, s, t int32
	var bZ, b0, b1, b2, b3, b4, u, b5, b6, b7 int32
	f = 0
	ax = m.G1
	if ax == 2 {
		goto k
	}
	c = l0
	Z = f
	aa = f
	ab = f
	ac = f
l:
	aH = m.G1
	if aH == 2 {
		goto m
	}
	g = f
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	d = c
	an = f
	n = Z
	I = aa
	J = ab
	K = ac
p:
	a3 = m.G1
	x = 0
	a4 = m.G1
	if base.B2i32(an&base.B2i32(a3 == x) == x)&(base.B2i32(a4 == x)|base.B2i32(g == x)) != 0 {
		goto q
	}
	y = I
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	i = y
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	j = n
v:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	z = d
z:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 4) != 0 {
		goto A
	}
	aw = z
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = aC
	Z = aD
	aa = aE
	ab = aG
	ac = aF
	goto l
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = t
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = J
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	m.StepsLeft = b
	return 0
m:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	g = aN
	goto n
o:
	l = 0
	aP = m.G0
	D = aP - 16
	if c == l {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&31 != 20 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	h = aR
d:
	ai = h + 16
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if aj&8192 != 0 {
		goto D
	}
	ak = ai
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	al = 127
	am = int32(uint32(aj)>>22) & al
	d = h
	an = base.B2i32(am != al)
	n = ak
	I = am
	J = a1
	K = a2
	goto p
b:
	if 44799 < uint32(c) {
		goto F
	}
	ad = 8
G:
	v = int32(uint32(c) >> (uint(ad) % 32))
	if v == 0 {
		H = l
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(aS) <= uint32(v) {
		H = l
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = E
	ae = E + 20
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if aT&1 == 0 {
		goto H
	}
	F = ae
I:
	af = int32(uint32(v) >> 9)
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(aV) <= uint32(af) {
		w = l
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aW+af<<2)))
	if G == 0 {
		w = l
		goto f
	}
	ag = G + 20
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(G+16))))
	if aX&1 != 0 {
		goto J
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = aY
K:
	w = ah + v&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = D + 12
	if w == 0 {
		goto L
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	H = aZ
e:
	h = H
	goto d
F:
	ad = 12
	goto G
H:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	F = aU
	goto I
J:
	ah = ag
	goto K
L:
	h = 0
	goto d
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = a0
	goto E
q:
	m.StepsLeft = b - 1
	a5 = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		q = d
		r = n
		s = I
		t = 0
		goto a
	}
	y = a5
	goto r
s:
	ao = 0
	if y < ao {
		L = ao
		goto g
	}
	ap = y & 16777215
	a8 = *(*int32)(unsafe.Add(a, _consts[29]))
	if a8 <= ap {
		L = 0
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ap<<4)+uint32(_consts[31])))
	L = a9
g:
	i = L
	goto t
u:
	m.StepsLeft = b - 1
	bb = Fn7527(m, K, n, J, i)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bc = m.G1
	if bc == aq {
		q = d
		r = n
		s = i
		t = aq
		goto a
	}
	j = bb
	goto v
w:
	m.StepsLeft = b - 1
	Fn7608(m, j, d)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		q = d
		r = j
		s = i
		t = 2
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	bg = Fn7646(m, j)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		q = d
		r = j
		s = i
		t = 3
		goto a
	}
	z = bg
	goto z
A:
	N = 0
	bj = m.G1
	if bj == 2 {
		goto M
	}
	P = z
	ar = N
	Q = N
N:
	br = m.G1
	if br == 2 {
		goto O
	}
	A = N
P:
	by = m.G1
	if by == 0 {
		goto Q
	}
	B = P
	R = ar
R:
	bA = m.G1
	as = 0
	if base.B2i32(bA == as)|base.B2i32(A == as) != 0 {
		goto S
	}
	p = B
T:
	bD = m.G1
	if bD != 0 {
		goto U
	}
	C = base.B2i32(p&1 == 0)
V:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	T = p
X:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(A == 1) != 0 {
		goto Y
	}
Z:
	bH = m.G1
	if bH == 0 {
		goto aa
	}
	e = T
ab:
	bI = m.G1
	if bI == 0 {
		goto ac
	}
ad:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(A == 2) != 0 {
		goto ae
	}
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
	U = e
h:
	bN = m.G1
	if bN == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bX = m.G1
	if bX == 1 {
		q = z
		r = j
		s = i
		t = 4
		goto a
	}
	aw = av
	goto B
M:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 12
	bn = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	bp = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = bo
	ar = bq
	Q = bp
	goto N
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = X
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = W
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	av = 0
	goto i
O:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	A = bx
	goto P
Q:
	bz = m.G0
	o = bz - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	B = o + 8 | 1
	R = o
	goto R
S:
	at = 1
	m.StepsLeft = b - 1
	bB = Fn7513(m, 18691688, B, at)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == at {
		V = B
		W = Q
		X = 0
		goto c
	}
	p = bB
	goto T
U:
	C = Q
	goto V
W:
	if C != 0 {
		e = p
		goto ab
	}
	S = *(*int32)(unsafe.Add(a, uint32(p&-2)))
	if S&255 == 14 {
		U = S
		goto h
	}
	T = S
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	au = 1
	bG = m.G1
	if bG == au {
		V = T
		W = C
		X = au
		goto c
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if e == 0 {
		goto j
	}
	if e&2 != 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bJ&31 == 20 {
		U = e
		goto h
	}
j:
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		V = e
		W = C
		X = 2
		goto c
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.G0 = R + 16
	av = U
	goto i
C:
	m.StepsLeft = b
	return aw
}
func Fn7936(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, E, F, G, H, I, h, J, K, L, b, s, t, N, O, P int32
	var Q, R, S, T, u, U, V, v, i, d, W, X, j, Y, k, w int32
	var Z, aa, l, x, y, ab, ac, n, z, ad, ae, A, f, B, o, af int32
	var C, ag, ah, p, ai, e, aj, D, q, ak, al, am, an, ao, ap, aq int32
	var r, ar, as, at int32
	g = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	b = l0
	s = g
	t = g
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	u = g
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	i = s
	d = t
i:
	W = m.G1
	if W == 0 {
		goto j
	}
	j = i
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	o = j
m:
	af = m.G1
	C = 0
	if base.B2i32(af == C)|base.B2i32(u == C) != 0 {
		goto n
	}
	p = b
o:
	ai = m.G1
	if ai == 0 {
		q = p
		goto b
	}
	e = p
a:
	aj = m.G1
	if aj != 0 {
		goto p
	}
	D = e<<4 | 15
q:
	q = D
b:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = J
	s = L
	t = K
	goto e
s:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
	m.StepsLeft = c
	return 0
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	u = T
	goto g
h:
	V = m.G0
	v = V - 16
	m.G0 = v
	i = base.B2i32(uint32(b) < 175)
	d = v
	goto i
j:
	if i != 0 {
		q = b
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[66]))
	j = base.B2i32(uint32(X) <= uint32(b))
	goto k
l:
	if j != 0 {
		e = b
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	w = k + 20
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if Z&1 == 0 {
		goto t
	}
	l = w
u:
	x = 0
	y = int32(uint32(b) >> 9)
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(ab) <= uint32(y) {
		f = x
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = *(*int32)(unsafe.Add(a, uint32(ac+y<<2)))
	if n == 0 {
		f = x
		goto c
	}
	z = n + 20
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if ad&1 != 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ae
w:
	f = A + b&511<<3 + 8
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	if f == 0 {
		e = b
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B == 0 {
		e = b
		goto a
	}
	o = B
	goto m
t:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	l = aa
	goto u
v:
	A = z
	goto w
n:
	m.StepsLeft = c - 1
	ag = Fn7932(m, o)
	a = m.M
	c = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto s
	}
	p = ag
	goto o
p:
	D = e
	goto q
r:
	m.G0 = d + 16
	m.StepsLeft = c
	return q
}
func Fn8017(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, H, I, J, K, L, h, N, O, P, Q, i, c, f, r, R int32
	var S, T, U, V, W, X, p, Y, d, Z, aa, s, t, u, j, k int32
	var ab, q, v, ac, w, ad, ae, af, x, y, ag, e, z, A, B, C int32
	var l, n, ah, D, ai, aj, E, F, G, ak, al, am, an, ao, ap, o int32
	var aq, ar, as int32
	var at, au int64
	g = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	i = l0
	c = l1
	f = g
	r = g
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	p = g
f:
	Y = m.G1
	if Y != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	u = g
	j = f
	k = d
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
l:
	ac = m.G1
	w = 0
	if base.B2i32(ac == w)|base.B2i32(p == w) != 0 {
		goto m
	}
n:
	ae = m.G1
	if ae == 0 {
		goto o
	}
p:
	af = m.G1
	if af == 0 {
		goto q
	}
	l = j
	n = k
a:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	aj = m.G1
	if aj == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 16
	L = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = N
	c = O
	f = Q
	r = P
	goto d
b:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = G
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = E
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 16
	m.StepsLeft = b
	return 0
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	p = X
	goto f
g:
	d = r
	goto h
i:
	if d != 0 {
		l = f
		n = d
		goto a
	}
	if c&3 != 0 {
		l = f
		n = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&31 != 12 {
		l = f
		n = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+16)))
	t = s & -2
	u = t
	j = s
	k = t
	goto j
k:
	q = u
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 18084512 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if v != 0 {
		q = v
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, k, 18084512)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		E = j
		F = k
		G = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	x = c + 20
	y = 0
	if j&1 == y {
		goto v
	}
	e = x
w:
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	if at == 0 {
		goto x
	}
	C = y
y:
	m.StepsLeft = b
	return C
v:
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	e = ag
	goto w
x:
	z = *(*int32)(unsafe.Add(a, uint32(i+28)))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = z
	au = *(*int64)(unsafe.Add(a, uint32(i+32)))
	*(*int64)(unsafe.Add(a, uint32(e))) = au
	A = z + 208
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	C = 6
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = B
	goto A
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16782526)
	a = m.M
	b = m.StepsLeft
	D = 1
	ai = m.G1
	if ai == D {
		E = l
		F = n
		G = D
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8025(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, L, N, O, P, Q, f, R, S, T, U, c, g, v, w, V int32
	var W, X, Y, Z, aa, ab, q, ac, ad, r, x, s, d, t, ae, af int32
	var y, z, A, j, k, ag, u, B, ah, C, ai, aj, ak, D, al, E int32
	var F, l, n, am, G, an, ao, H, I, J, ap, aq, ar, as, at, au int32
	var h, av, aw, ax int32
	var ay, i, az, o, aA, p, K int64
	e = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	c = l0
	g = e
	v = e
	w = e
	i = 0
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	q = e
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	s = e
	d = v
	t = w
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	A = s
	j = g
	k = d
	o = i
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
l:
	ah = m.G1
	C = 0
	if base.B2i32(ah == C)|base.B2i32(q == C) != 0 {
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
	l = j
	n = k
	p = o
a:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 24
	Q = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c = R
	g = U
	v = S
	w = T
	i = ay
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = J
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = H
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 24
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
	q = ab
	goto f
g:
	ad = m.G0
	r = ad - 16
	m.G0 = r
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = x
	s = x
	d = base.B2i32(c == 0)
	t = r
	goto h
i:
	if d != 0 {
		l = g
		n = d
		p = i
		goto a
	}
	if c&3 != 0 {
		l = g
		n = d
		p = i
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 12 {
		l = g
		n = d
		p = i
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(s+32)))
	y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	z = y & -2
	A = z
	j = y
	k = z
	o = az
	goto j
k:
	u = A
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 18084512 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if B != 0 {
		u = B
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, k, 18084512)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		H = j
		I = k
		K = o
		J = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	D = c + 20
	if j&1 != 0 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	E = al
w:
	aA = *(*int64)(unsafe.Add(a, uint32(E)))
	m.G0 = t + 16
	if o == aA {
		goto x
	}
	F = 0
y:
	m.StepsLeft = b
	return F
v:
	E = D
	goto w
x:
	F = 6
	goto y
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16782526)
	a = m.M
	b = m.StepsLeft
	G = 1
	an = m.G1
	if an == G {
		H = l
		I = n
		K = p
		J = G
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8034(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, G, H, I, J, K, i, L, N, O, f, q, r, P, Q, R int32
	var S, T, U, V, j, W, X, s, t, u, c, d, Y, v, Z, k int32
	var g, w, x, l, aa, y, n, ab, z, ac, ad, h, ae, af, o, ag int32
	var A, ah, ai, B, C, aj, ak, al, am, an, ao, p, ap, aq, ar int32
	var D, E, F int64
	e = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	f = l0
	q = e
	r = e
e:
	P = m.G1
	if P == 2 {
		goto f
	}
	j = e
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	u = e
	c = q
	d = r
	E = 0
i:
	Y = m.G1
	if Y == 0 {
		goto j
	}
	n = f
k:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(j == z) != 0 {
		goto l
	}
m:
	ad = m.G1
	if ad == 0 {
		goto n
	}
	h = n
a:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	o = h
p:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
r:
	ai = m.G1
	if ai == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	f = L
	q = N
	r = O
	goto e
b:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = C
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 12
	m.StepsLeft = b
	return 0
f:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	j = V
	goto g
h:
	X = m.G0
	s = X - 16
	m.G0 = s
	t = *(*int32)(unsafe.Add(a, uint32(f+4)))
	D = *(*int64)(unsafe.Add(a, uint32(t)))
	u = base.B2i32(D != 0)
	c = t
	d = s
	E = D
	goto i
j:
	if u == 0 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(v+28)))
	F = *(*int64)(unsafe.Add(a, uint32(v+32)))
	if F == 0 {
		goto c
	}
	if E == F {
		goto c
	}
	h = 16830901
	goto a
t:
	h = 16901415
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	k = Z + 208
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if g != 0 {
		goto v
	}
w:
	w = 0
	x = base.B2i32(g == w)
	if x == w {
		goto x
	}
	y = x
y:
	n = y
	goto k
v:
	if g != c {
		k = g + 12
		goto u
	}
	goto w
x:
	l = c + 12
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	y = l
	goto y
l:
	m.StepsLeft = b - 1
	Fn8028(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		B = n
		C = 0
		goto b
	}
	goto m
n:
	m.G0 = d + 16
	m.StepsLeft = b
	return 2
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	af = *(*int32)(unsafe.Add(a, _consts[68]))
	o = af
	goto p
q:
	m.StepsLeft = b - 1
	Fn3993(m, o, 16819710, d)
	a = m.M
	b = m.StepsLeft
	A = 1
	ah = m.G1
	if ah == A {
		B = o
		C = A
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8076(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, L, N, O, P, Q, l, R, S, T, U, e, c, f, x, V int32
	var W, X, Y, Z, aa, ab, n, ac, d, ad, ae, y, z, g, h, A int32
	var af, p, B, ag, C, ah, ai, aj, q, ak, D, al, i, j, am, E int32
	var an, ao, F, G, H, I, ap, aq, r, ar, as, at, s, t, u, v int32
	var w, au, av, aw, ax, ay, az, o, aA, aB, aC int32
	var J, K int64
	k = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	e = l0
	c = l1
	f = k
	x = k
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	n = k
f:
	ac = m.G1
	if ac != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	g = f
	h = d
	A = k
j:
	af = m.G1
	if af == 0 {
		goto k
	}
l:
	ag = m.G1
	C = 0
	if base.B2i32(ag == C)|base.B2i32(n == C) != 0 {
		goto m
	}
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	i = g
	j = h
a:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	F = e
	G = c
	H = i
	I = j
u:
	ap = m.G1
	if ap == 0 {
		goto v
	}
	r = F
w:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
y:
	at = m.G1
	if at == 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e = R
	c = S
	f = U
	x = T
	goto d
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = w
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(o))) = s
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = u
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 16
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
	n = ab
	goto f
g:
	d = x
	goto h
i:
	if d != 0 {
		i = f
		j = d
		goto a
	}
	if c&3 != 0 {
		i = f
		j = d
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae&31 != 12 {
		i = f
		j = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	z = y & -2
	g = y
	h = z
	A = z
	goto j
k:
	p = A
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 18085408 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if B != 0 {
		p = B
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, h, 18085408)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		s = e
		t = c
		u = g
		v = h
		w = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	q = c + 20
	if g&1 != 0 {
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	D = ak
C:
	J = *(*int64)(unsafe.Add(a, uint32(D+8)))
	K = *(*int64)(unsafe.Add(a, uint32(e+32)))
	al = base.B2i32(J != K)
	if J != K {
		F = al
		G = q
		H = g
		I = h
		goto u
	}
	m.StepsLeft = b
	return 2
B:
	D = q
	goto C
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16820694)
	a = m.M
	b = m.StepsLeft
	E = 1
	an = m.G1
	if an == E {
		s = e
		t = c
		u = i
		v = j
		w = E
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aq = *(*int32)(unsafe.Add(a, _consts[68]))
	r = aq
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, r, 16828465, 0)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		s = r
		t = G
		u = H
		v = I
		w = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8116(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ao, ap, aq, ar, as, j, at, au, av, aw, e, A, B, k, ax int32
	var ay, az, aA, aB, aC, aD, l, aE, N, n, aF, aG, aH, aI, aJ, o int32
	var aK, aL, aM, aN, d, f, h, O, aO, aP, aQ, aR, aS, aT, aU, C int32
	var aV, g, aW, aX, P, Q, R, p, q, aY, D, S, aZ, T, a0, a1 int32
	var a2, U, a3, V, r, s, a4, a5, E, a6, W, a7, a8, X, Y, Z int32
	var aa, a9, ba, bb, bc, bd, be, t, bf, bg, bh, ab, bi, c, bj, bk int32
	var ac, u, bl, bm, ad, bn, ae, v, w, bo, bp, x, bq, af, br, ag int32
	var bs, F, G, ah, bt, ai, aj, ak, al, am, bu, bv, y, bw, bx, by int32
	var an, bz, H, I, J, K, L, bA, bB, bC, bD, bE, bF, z, bG, bH int32
	var bI int32
	i = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	e = l0
	A = i
	B = i
	k = i
f:
	ax = m.G1
	if ax == 2 {
		goto g
	}
	l = i
h:
	aE = m.G1
	N = 0
	if base.B2i32(aE == N)|base.B2i32(l == N) != 0 {
		goto i
	}
	c = A
j:
	bj = m.G1
	if bj == 0 {
		goto k
	}
	u = B
l:
	bl = m.G1
	if bl == 0 {
		goto m
	}
	v = u
	w = k
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	x = w
p:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
r:
	ag = x
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	ai = c
	aj = v
u:
	ak = ai
	al = aj
	am = ag
v:
	bu = m.G1
	if bu == 0 {
		goto w
	}
	y = e
x:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	by = m.G1
	if by == 0 {
		goto A
	}
	an = y
B:
	bz = m.G1
	if bz == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	au = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = at
	A = aw
	B = au
	k = av
	goto f
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = L
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(z))) = H
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = K
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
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
	l = aD
	goto h
i:
	n = 0
	aF = m.G1
	if aF == 2 {
		goto D
	}
	d = e
	f = 18089328
	h = n
	O = n
E:
	aO = m.G1
	if aO == 2 {
		goto F
	}
	C = n
G:
	aV = m.G1
	if aV != 0 {
		goto H
	}
	g = base.B2i32(d == 0)
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	R = n
	p = h
	q = g
K:
	aY = m.G1
	if aY == 0 {
		goto L
	}
M:
	aZ = m.G1
	T = 0
	if base.B2i32(aZ == T)|base.B2i32(C == T) != 0 {
		goto N
	}
O:
	a1 = m.G1
	if a1 == 0 {
		goto P
	}
Q:
	a2 = m.G1
	if a2 == 0 {
		goto R
	}
	r = p
	s = q
b:
	a4 = m.G1
	if a4 == 0 {
		goto S
	}
	E = f
T:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(C == 1) != 0 {
		goto U
	}
V:
	a8 = m.G1
	if a8 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bi = m.G1
	if bi == 1 {
		H = e
		I = A
		J = B
		K = k
		L = 0
		goto a
	}
	c = ab
	goto j
D:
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
	d = aK
	f = aL
	h = aN
	O = aM
	goto E
d:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = aa
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Y
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	ab = 0
	goto c
F:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	C = aU
	goto G
H:
	g = O
	goto I
J:
	if g != 0 {
		r = h
		s = g
		goto b
	}
	if d&3 != 0 {
		r = h
		s = g
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX&31 != 12 {
		r = h
		s = g
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+16)))
	Q = P & -2
	R = Q
	p = P
	q = Q
	goto K
L:
	D = R
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == D {
		goto Q
	}
	S = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if S != 0 {
		D = S
		goto X
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn4019(m, q, f)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		X = f
		Y = p
		Z = q
		aa = 0
		goto d
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	U = d + 20
	if p&1 != 0 {
		goto Y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	V = a3
Z:
	ab = V
	goto c
Y:
	V = U
	goto Z
S:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	E = a5
	goto T
U:
	m.StepsLeft = b - 1
	Fn4020(m, d, E)
	a = m.M
	b = m.StepsLeft
	W = 1
	a7 = m.G1
	if a7 == W {
		X = E
		Y = r
		Z = s
		aa = W
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c+160))))
	ac = 3
	u = base.B2i32(bk&ac == ac)
	goto l
m:
	if u != 0 {
		ak = c
		al = u
		am = k
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ad = bm + 16
	bn = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bn | 2
	ae = *(*int32)(unsafe.Add(a, uint32(c+192)))
	v = ae
	w = base.B2i32(ae == 0)
	goto n
o:
	if w != 0 {
		ag = w
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+196)))
	x = bp
	goto p
q:
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	af = 1
	br = m.G1
	if br == af {
		H = e
		I = c
		J = v
		K = x
		L = af
		goto a
	}
	goto r
t:
	F = c + 160
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ah = 1
	if uint32(G&3-ah) <= uint32(ah) {
		goto aa
	}
ab:
	if e&-3 != 0 {
		an = e
		goto B
	}
	ai = F
	aj = G
	goto u
aa:
	bt = G & 252
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bt)
	goto ab
w:
	bv = *(*int32)(unsafe.Add(a, _consts[68]))
	y = bv
	goto x
y:
	m.StepsLeft = b - 1
	Fn3993(m, y, 16903783, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		H = y
		I = ak
		J = al
		K = am
		L = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b
	return an
}
func Fn8231(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, at, au, av, aw, ax, i, ay, az, aA, aB, aC, d, Y, L, N int32
	var O, aD, z, aE, aF, aG, aH, aI, aJ, aK, j, aL, Z, k, aM, aN int32
	var aO, aP, aQ, l, aR, aS, aT, aU, aV, c, n, o, aa, ab, aW, aX int32
	var aY, aZ, a0, a1, a2, A, a3, a4, ac, e, p, a5, a6, ad, ae, P int32
	var q, r, a7, B, Q, R, a8, af, a9, ba, ag, bb, ah, bc, C, bd int32
	var s, t, u, be, ai, bf, bg, aj, ak, al, bh, bi, bj, S, bk, bl int32
	var bm, T, U, V, W, bn, bo, bp, bq, br, bs, v, bt, bu, bv, am int32
	var bw, f, bx, an, D, w, by, g, bz, x, bA, bB, bC, ao, bD, ap int32
	var bE, E, bF, bG, bH, aq, bI, X, bJ, bK, bL, bM, bN, ar, as, bO int32
	var F, G, H, I, J, K, bP, bQ, bR, bS, bT, bU, y, bV, bW, bX int32
	_ = bK
	h = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	d = l0
	Y = h
	L = h
	N = h
	O = h
g:
	aD = m.G1
	if aD != 0 {
		goto h
	}
	z = 1
i:
	aE = m.G1
	if aE == 2 {
		goto j
	}
	j = h
k:
	aL = m.G1
	Z = 0
	if base.B2i32(aL == Z)|base.B2i32(j == Z) != 0 {
		goto l
	}
	f = N
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	D = L
	w = O
o:
	by = m.G1
	if by == 0 {
		goto p
	}
	g = z
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	x = D
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
u:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	ap = d
w:
	bE = m.G1
	if bE == 0 {
		goto a
	}
	E = ap
x:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
	aq = E
z:
	bI = m.G1
	if bI == 0 {
		goto a
	}
	X = aq
A:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
a:
	bM = m.G1
	if bM == 0 {
		goto C
	}
	ar = g
D:
	as = ar
E:
	bO = m.G1
	if bO == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = ay
	Y = az
	L = aA
	N = aC
	O = aB
	goto g
b:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = K
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(y))) = F
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = J
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 20
	m.StepsLeft = b
	return 0
h:
	z = Y
	goto i
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	j = aK
	goto k
l:
	k = 0
	aM = m.G1
	if aM == 2 {
		goto G
	}
	c = d
	n = k
	o = k
	aa = k
	ab = k
H:
	aW = m.G1
	if aW == 2 {
		goto I
	}
	A = k
J:
	a3 = m.G1
	if a3 == 0 {
		goto K
	}
	e = aa
	p = ab
L:
	a5 = m.G1
	if a5 == 0 {
		goto M
	}
	P = n
	q = o
	r = e
N:
	a7 = m.G1
	if a7 == 0 {
		goto O
	}
	R = P
P:
	a8 = m.G1
	af = 0
	if base.B2i32(a8 == af)|base.B2i32(A == af) != 0 {
		goto Q
	}
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
	ag = R
T:
	bb = m.G1
	if bb == 0 {
		goto U
	}
	s = ag
	t = q
	u = r
c:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(A == 1) != 0 {
		goto V
	}
W:
	bg = m.G1
	if bg == 0 {
		goto X
	}
	aj = s
	ak = t
	al = u
Y:
	bh = m.G1
	if bh == 0 {
		goto Z
	}
	S = aj
aa:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(A == 2) != 0 {
		goto ab
	}
ac:
	bm = m.G1
	if bm == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bw = m.G1
	if bw == 1 {
		F = d
		G = z
		H = L
		I = N
		J = O
		K = 0
		goto b
	}
	f = am
	goto m
G:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = aR
	n = aS
	o = aV
	aa = aT
	ab = aU
	goto H
d:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = W
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = U
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
	am = 0
	goto e
I:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	A = a2
	goto J
K:
	a4 = m.G0
	ac = a4 - 16
	m.G0 = ac
	e = base.B2i32(c == 0)
	p = ac
	goto L
M:
	if e != 0 {
		s = n
		t = o
		u = e
		goto c
	}
	if c&3 != 0 {
		s = n
		t = o
		u = e
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&31 != 12 {
		s = n
		t = o
		u = e
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ae = ad & -2
	P = ae
	q = ad
	r = ae
	goto N
O:
	B = P
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 18085776 {
		ag = B
		goto T
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if Q != 0 {
		B = Q
		goto ae
	}
	R = Q
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4019(m, r, 18085776)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		T = R
		U = q
		V = r
		W = 0
		goto d
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ah = c + 20
	if q&1 == 0 {
		goto af
	}
	C = ah
ag:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(C+28))))
	if bd&14336 == 6144 {
		aj = C
		ak = q
		al = r
		goto Y
	}
	m.G0 = p + 16
	am = C
	goto e
af:
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	C = bc
	goto ag
V:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16877298)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bf = m.G1
	if bf == ai {
		T = s
		U = t
		V = u
		W = ai
		goto d
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bj = Fn6057(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	S = bi
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16996176, p)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		T = S
		U = ak
		V = al
		W = 2
		goto d
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(f+28))))
	D = an
	w = base.B2i32(an&14336 == 2048)
	goto o
p:
	if w != 0 {
		as = z
		goto E
	}
	g = D & 16384
	goto q
r:
	if g != 0 {
		goto a
	}
	x = int32(uint32(D)>>11)&7 - 1
	goto s
t:
	switch x {
	case 0:
	case 1:
		E = d
		goto x
	default:
		X = d
		goto A
	}
	goto u
v:
	m.StepsLeft = b - 1
	bC = Fn8215(m, d)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bD = m.G1
	if bD == ao {
		F = d
		G = g
		H = x
		I = f
		J = w
		K = ao
		goto b
	}
	ap = bC
	goto w
y:
	m.StepsLeft = b - 1
	bG = Fn8232(m, E)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		F = E
		G = g
		H = x
		I = f
		J = w
		K = 2
		goto b
	}
	aq = bG
	goto z
B:
	m.StepsLeft = b - 1
	bK = Fn8233(m, X)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		F = X
		G = g
		H = x
		I = f
		J = w
		K = 3
		goto b
	}
	goto a
C:
	bN = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ar = bN
	goto D
F:
	m.StepsLeft = b
	return as
}
func Fn8429(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aV, aW, aX, aY, aZ, E, a0, a1, a2, i, e, aj, a3, a4, a5 int32
	var a6, a7, a8, a9, j, ba, bb, ak, c, bc, k, bd, al, t, be, bf int32
	var bg, bh, bi, l, bj, bk, bl, bm, bn, F, u, am, G, an, bo, bp int32
	var bq, br, bs, bt, bu, H, bv, ao, I, J, K, bw, ap, bx, by, f int32
	var bz, aq, bA, bB, ar, L, bC, as, bD, bE, at, au, av, bF, bG, bH int32
	var bI, bJ, bK, n, bL, bM, bN, aw, bO, N, bP, O, P, bQ, o, bR int32
	var v, bS, bT, bU, bV, bW, p, bX, bY, bZ, b0, b1, Q, w, ax, R int32
	var ay, b2, b3, b4, b5, b6, b7, b8, S, b9, az, T, U, V, ca, aA int32
	var cb, cc, g, cd, aB, ce, cf, aC, W, cg, aD, ch, ci, aE, aF, aG int32
	var cj, ck, cl, cm, cn, co, q, cp, cq, cr, aH, aI, cs, X, ct, x int32
	var y, cu, cv, z, cw, cx, cy, cz, cA, r, cB, cC, cD, cE, cF, Y int32
	var A, aJ, Z, aK, cG, cH, cI, cJ, cK, cL, cM, aa, cN, aL, ab, ac int32
	var ad, cO, aM, cP, cQ, h, cR, aN, cS, cT, aO, ae, cU, aP, cV, cW int32
	var aQ, aR, aS, cX, cY, cZ, c0, c1, c2, s, c3, c4, c5, aT, c6, aU int32
	var af, d, c7, ag, c8, c9, da, db, dc, B, C, D, dd, de, df, dg int32
	var dh, di, ah, dj, dk, dl int32
	ai = 0
	aV = m.G1
	if aV == 2 {
		goto j
	}
	i = l0
	e = l1
	aj = ai
k:
	a3 = m.G1
	if a3 == 2 {
		goto l
	}
	j = ai
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	c = aj
o:
	bc = m.G1
	if bc == 0 {
		goto p
	}
	k = i
q:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(j == al) != 0 {
		goto r
	}
	N = e
s:
	bP = m.G1
	if bP == 0 {
		af = k
		d = N
		goto c
	}
	O = k
	P = N
t:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
	o = O
v:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	X = P
x:
	ct = m.G1
	if ct == 0 {
		af = o
		d = X
		goto c
	}
	x = o
	y = X
y:
	cu = m.G1
	if cu == 0 {
		goto z
	}
A:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	aU = y
C:
	af = x
	d = aU
c:
	c7 = m.G1
	if c7 != 0 {
		goto D
	}
	ag = base.B2i32(d == 0)
E:
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
G:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(j == 3) != 0 {
		goto H
	}
a:
	dc = m.G1
	if dc == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 12
	aZ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = a0
	e = a2
	aj = a1
	goto k
b:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = D
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = c
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	m.StepsLeft = b
	return 0
l:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	j = a9
	goto m
n:
	bb = m.G0
	ak = bb - 48
	m.G0 = ak
	c = ak
	goto o
p:
	switch e {
	case 0:
		O = i
		P = e
		goto t
	default:
		x = i
		y = e
		goto y
	case 2:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	k = c + 16
	goto q
r:
	t = 0
	be = m.G1
	if be == 2 {
		goto J
	}
	F = 16941067
	u = k
	am = t
	G = t
	an = t
K:
	bo = m.G1
	if bo == 2 {
		goto L
	}
	H = t
M:
	bv = m.G1
	if bv == 0 {
		goto N
	}
	J = am
	K = an
O:
	bw = m.G1
	ap = 0
	if base.B2i32(bw == ap)|base.B2i32(H == ap) != 0 {
		goto P
	}
	f = J
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
	L = G
S:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(H == 1) != 0 {
		goto T
	}
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bO = m.G1
	if bO == 1 {
		B = k
		C = e
		D = 0
		goto b
	}
	N = aw
	goto s
J:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = bj
	u = bn
	am = bk
	G = bl
	an = bm
	goto K
e:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = av
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = K
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	aw = 0
	goto d
L:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	H = bu
	goto M
N:
	ao = m.G0
	I = ao - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = u
	J = ao
	K = I
	goto O
P:
	m.StepsLeft = b - 1
	bx = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		at = J
		au = G
		av = 0
		goto e
	}
	f = bx
	goto Q
R:
	aq = f + 16
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bA&32 != 0 {
		goto W
	}
	ar = aq
X:
	L = ar
	goto S
W:
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bB
	goto X
T:
	m.StepsLeft = b - 1
	Fn7445(m, f, L, F, u)
	a = m.M
	b = m.StepsLeft
	as = 1
	bD = m.G1
	if bD == as {
		at = f
		au = L
		av = as
		goto e
	}
	goto U
V:
	m.G0 = K + 16
	aw = f
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	o = c + 32
	goto v
w:
	v = 0
	bS = m.G1
	if bS == 2 {
		goto Y
	}
	Q = 16941079
	w = o
	ax = v
	R = v
	ay = v
Z:
	b2 = m.G1
	if b2 == 2 {
		goto aa
	}
	S = v
ab:
	b9 = m.G1
	if b9 == 0 {
		goto ac
	}
	U = ax
	V = ay
ad:
	ca = m.G1
	aA = 0
	if base.B2i32(ca == aA)|base.B2i32(S == aA) != 0 {
		goto ae
	}
	g = U
af:
	cd = m.G1
	if cd == 0 {
		goto ag
	}
	W = R
ah:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(S == 1) != 0 {
		goto ai
	}
aj:
	ci = m.G1
	if ci == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aI = 1
	cs = m.G1
	if cs == aI {
		B = o
		C = P
		D = aI
		goto b
	}
	X = aH
	goto x
Y:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 20
	bW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	bY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Q = bX
	w = b1
	ax = bY
	R = bZ
	ay = b0
	goto Z
g:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aG
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = V
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 20
	aH = 0
	goto f
aa:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	S = b8
	goto ab
ac:
	az = m.G0
	T = az - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = w
	U = az
	V = T
	goto ad
ae:
	m.StepsLeft = b - 1
	cb = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aE = U
		aF = R
		aG = 0
		goto g
	}
	g = cb
	goto af
ag:
	aB = g + 16
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ce&32 != 0 {
		goto al
	}
	aC = aB
am:
	W = aC
	goto ah
al:
	cf = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = cf
	goto am
ai:
	m.StepsLeft = b - 1
	Fn7445(m, g, W, Q, w)
	a = m.M
	b = m.StepsLeft
	aD = 1
	ch = m.G1
	if ch == aD {
		aE = g
		aF = W
		aG = aD
		goto g
	}
	goto aj
ak:
	m.G0 = V + 16
	aH = g
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto A
B:
	z = 0
	cw = m.G1
	if cw == 2 {
		goto an
	}
	Y = 16941092
	A = c
	aJ = z
	Z = z
	aK = z
ao:
	cG = m.G1
	if cG == 2 {
		goto ap
	}
	aa = z
aq:
	cN = m.G1
	if cN == 0 {
		goto ar
	}
	ac = aJ
	ad = aK
as:
	cO = m.G1
	aM = 0
	if base.B2i32(cO == aM)|base.B2i32(aa == aM) != 0 {
		goto at
	}
	h = ac
au:
	cR = m.G1
	if cR == 0 {
		goto av
	}
	ae = Z
aw:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(aa == 1) != 0 {
		goto ax
	}
ay:
	cW = m.G1
	if cW == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c6 = m.G1
	if c6 == 1 {
		B = x
		C = y
		D = 2
		goto b
	}
	aU = aT
	goto C
an:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 20
	cA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	cC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Y = cB
	A = cF
	aJ = cC
	Z = cD
	aK = cE
	goto ao
i:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aS
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ad
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 20
	aT = 0
	goto h
ap:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aa = cM
	goto aq
ar:
	aL = m.G0
	ab = aL - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = A
	ac = aL
	ad = ab
	goto as
at:
	m.StepsLeft = b - 1
	cP = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		aQ = ac
		aR = Z
		aS = 0
		goto i
	}
	h = cP
	goto au
av:
	aN = h + 16
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cS&32 != 0 {
		goto aA
	}
	aO = aN
aB:
	ae = aO
	goto aw
aA:
	cT = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = cT
	goto aB
ax:
	m.StepsLeft = b - 1
	Fn7445(m, h, ae, Y, A)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cV = m.G1
	if cV == aP {
		aQ = h
		aR = ae
		aS = aP
		goto i
	}
	goto ay
az:
	m.G0 = ad + 16
	aT = h
	goto h
D:
	ag = af
	goto E
F:
	if ag != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c9&8 != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		B = ag
		C = d
		D = 3
		goto b
	}
	goto a
I:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
}
func Fn8476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ar, as, at, au, av, h, aw, ax, ay, az, aA, aB, A, d, B int32
	var s, C, V, aC, aD, aE, aF, aG, aH, aI, D, aJ, W, t, E, aK int32
	var X, aL, F, Y, aM, G, H, aN, Z, k, aO, aP, aQ, aR, aS, l int32
	var aT, aU, aV, aW, aX, I, n, aa, ab, ac, aY, aZ, a0, a1, a2, a3 int32
	var a4, u, a5, a6, ad, a7, e, J, a8, o, a9, K, ae, ba, L, N int32
	var v, af, bb, w, p, bc, ag, bd, be, O, bf, x, ah, bg, y, bh int32
	var bi, ai, bj, aj, ak, bk, bl, bm, bn, bo, bp, P, Q, R, bq, br int32
	var bs, bt, bu, bv, q, bw, bx, by, bz, bA, f, c, bB, i, bC, al int32
	var g, S, T, bD, am, bE, r, bF, U, bG, an, ao, ap, aq, bH, bI int32
	var bJ, bK, bL, bM, j, bN, bO, bP int32
	_, _ = bi, bn
	z = 0
	ar = m.G1
	if ar == 2 {
		goto i
	}
	A = l0
	d = l1
	B = l2
	s = l3
	C = l4
	V = z
j:
	aC = m.G1
	if aC == 2 {
		goto k
	}
	D = z
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	t = V
	E = z
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	X = E
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
	G = B
	H = C
r:
	aN = m.G1
	Z = 0
	if base.B2i32(aN == Z)|base.B2i32(D == Z) != 0 {
		goto s
	}
t:
	bA = m.G1
	if bA == 0 {
		goto u
	}
	f = G
	c = H
v:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	S = d
	T = c
x:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(D == 1) != 0 {
		goto y
	}
z:
	r = S
a:
	bF = m.G1
	if bF == 0 {
		goto A
	}
	U = r
f:
	bG = m.G1
	if bG == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
i:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 24
	av = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	A = aw
	d = ax
	B = ay
	s = az
	C = aA
	V = aB
	goto j
g:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aq
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 24
	m.StepsLeft = b
	return
k:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	D = aI
	goto l
m:
	W = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = W
	E = base.B2i32(W == 0)
	goto n
o:
	if E != 0 {
		r = d
		goto a
	}
	X = base.B2i32(s == 255)
	goto p
q:
	if l5|X == 0 {
		f = B
		c = C
		goto v
	}
	F = d + 12
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	aM = base.B2i32(Y == 0)
	if Y == 0 {
		r = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = aM
	H = F
	goto r
s:
	k = 0
	aO = m.G1
	if aO == 2 {
		goto D
	}
	I = A
	n = d
	aa = k
	ab = k
	ac = k
E:
	aY = m.G1
	if aY == 2 {
		goto F
	}
	u = k
G:
	a5 = m.G1
	if a5 == 0 {
		goto H
	}
	e = aa
	J = ab
I:
	a8 = m.G1
	if a8 == 0 {
		goto J
	}
	N = J
	v = ac
	af = k
K:
	bb = m.G1
	if bb == 0 {
		goto L
	}
	w = N
	p = v
M:
	bc = m.G1
	ag = 0
	if base.B2i32(bc == ag)|base.B2i32(u == ag) != 0 {
		goto N
	}
	O = w
O:
	bf = m.G1
	if bf == 0 {
		aj = O
		ak = p
		goto P
	}
	x = O
	ah = p
Q:
	bg = m.G1
	if bg != 0 {
		goto R
	}
	y = e + 15
S:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(u == 1) != 0 {
		goto T
	}
U:
	aj = x
	ak = y
P:
	bk = m.G1
	if bk == 0 {
		goto V
	}
W:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(u == 2) != 0 {
		goto X
	}
b:
	bp = m.G1
	if bp == 0 {
		goto Y
	}
h:
	bz = m.G1
	if bz == 1 {
		an = d
		ao = G
		ap = H
		aq = 0
		goto g
	}
	goto t
D:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	I = aT
	n = aU
	aa = aX
	ab = aV
	ac = aW
	goto E
c:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = R
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = e
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	goto h
F:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	u = a4
	goto G
H:
	a6 = m.G0
	ad = a6 - 16
	m.G0 = ad
	a7 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	e = ad
	J = a7
	goto I
J:
	if J != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if o == 0 {
		goto b
	}
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(a9)
	if o&3 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if K&31 != 26 {
		goto d
	}
	if K&127002 == 53274 {
		goto d
	}
	if K&131072 != 0 {
		goto Z
	}
	ae = 1610612736
aa:
	L = ae
ab:
	N = L
	v = o
	af = base.B2i32(L&67108864 == 0)
	goto K
d:
	ba = *(*int32)(unsafe.Add(a, uint32(o+8)))
	L = ba
	goto ab
Z:
	ae = 1879048193
	goto aa
L:
	if af != 0 {
		x = N
		ah = v
		goto Q
	}
	w = v + 12
	p = e + 15
	goto M
N:
	m.StepsLeft = b - 1
	bd = Fn7480(m, w, 4666, p)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		P = w
		Q = p
		R = 0
		goto c
	}
	O = bd
	goto O
R:
	y = ah
	goto S
T:
	m.StepsLeft = b - 1
	bi = Fn7412(m, x, 4667, y)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bj = m.G1
	if bj == ai {
		P = x
		Q = y
		R = ai
		goto c
	}
	goto U
V:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if bl != 1 {
		goto b
	}
	goto W
X:
	m.StepsLeft = b - 1
	bn = Fn8470(m, I, n)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		P = aj
		Q = ak
		R = 2
		goto c
	}
	goto b
Y:
	m.G0 = e + 16
	goto h
u:
	m.StepsLeft = b
	return
w:
	i = t + s<<2 + 12
	if c == 0 {
		g = c
		goto e
	}
	if c&3 != 0 {
		g = c
		goto e
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bC&1 != 0 {
		g = c
		goto e
	}
	if f == 0 {
		U = i
		goto f
	}
	if base.B2i32(f&14 == 2)&base.B2i32(174 < uint32(f)) != 0 {
		U = i
		goto f
	}
	if base.B2i32(f&14 == 12)&base.B2i32(174 < uint32(f)) != 0 {
		goto ac
	}
	al = c
ad:
	g = al
e:
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	if g == 0 {
		r = i
		goto a
	}
	if g&3 != 0 {
		r = i
		goto a
	}
	S = i
	T = g
	goto x
ac:
	al = 18
	goto ad
y:
	m.StepsLeft = b - 1
	Fn4467(m, t, T)
	a = m.M
	b = m.StepsLeft
	am = 1
	bE = m.G1
	if bE == am {
		an = S
		ao = f
		ap = T
		aq = am
		goto g
	}
	goto z
A:
	m.StepsLeft = b
	return
B:
	*(*int32)(unsafe.Add(a, uint32(U))) = 18
	goto C
}
func Fn8482(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ah, ai, aj, ak, al, j, am, an, ao, ap, c, k, F, G, aq int32
	var ar, as, at, au, av, aw, d, ax, ay, H, az, I, x, J, e, aA int32
	var K, aB, l, aC, n, aD, L, f, aE, aF, aG, aH, aI, o, aJ, aK int32
	var aL, aM, p, N, O, P, aN, aO, aP, aQ, aR, aS, aT, Q, aU, aV int32
	var y, R, S, T, U, V, aW, q, aX, W, r, X, s, aY, Y, aZ int32
	var Z, aa, ab, ac, ad, a0, z, A, a1, ae, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, t, ba, bb, bc, bd, B, be, bf, af, bg, u, bh, bi, bj int32
	var bk, v, bl, bm, C, bn, ag, bo, D, bp, bq, br, E, bs, bt, bu int32
	var g, h, bv, bw, bx, by, bz, bA, w, bB, bC, bD int32
	i = 0
	ah = m.G1
	if ah == 2 {
		goto g
	}
	c = l0
	k = l1
	F = i
	G = i
h:
	aq = m.G1
	if aq == 2 {
		goto i
	}
	d = i
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	x = F
	J = i
	e = G
l:
	aA = m.G1
	if aA == 0 {
		goto m
	}
	l = x
n:
	aC = m.G1
	if aC == 0 {
		goto o
	}
	n = l
p:
	aD = m.G1
	L = 0
	if base.B2i32(aD == L)|base.B2i32(d == L) != 0 {
		goto q
	}
r:
	B = n
s:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	u = B
u:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
w:
	bj = m.G1
	if bj == 0 {
		goto x
	}
	D = u
y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(d == 3) != 0 {
		goto z
	}
	E = D
A:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(d == 4) != 0 {
		goto B
	}
b:
	bu = m.G1
	if bu == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = am
	k = an
	F = ao
	G = ap
	goto h
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = h
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	m.StepsLeft = b
	return
i:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	d = aw
	goto j
k:
	ay = m.G0
	H = ay - 16
	m.G0 = H
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	I = az & 31
	x = I
	J = base.B2i32(12 < uint32(I))
	e = H
	goto l
m:
	if J == 0 {
		goto E
	}
F:
	aB = *(*int32)(unsafe.Add(a, _consts[43]))
	l = aB
	goto n
E:
	K = int32(1) << (uint(x) % 32) & 4622
	if K != 0 {
		D = K
		goto y
	}
	goto F
o:
	if l != 0 {
		B = l
		goto s
	}
	n = e + 12
	goto p
q:
	f = 0
	aE = m.G1
	if aE == 2 {
		goto G
	}
	p = n
	N = f
	O = f
	P = f
H:
	aN = m.G1
	if aN == 2 {
		goto I
	}
	Q = f
J:
	aU = m.G1
	if aU == 0 {
		goto K
	}
	W = f
	r = N
	X = O
	s = P
L:
	aY = m.G1
	if aY == 0 {
		goto M
	}
	A = X
N:
	a1 = m.G1
	ae = 0
	if base.B2i32(a1 == ae)|base.B2i32(Q == ae) != 0 {
		goto O
	}
c:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
d:
	bd = m.G1
	if bd == 1 {
		g = n
		h = 0
		goto a
	}
	goto r
G:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = aJ
	N = aM
	O = aK
	P = aL
	goto H
Q:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	goto d
I:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	Q = aT
	goto J
K:
	aV = m.G0
	y = aV - 16
	m.G0 = y
	R = *(*int32)(unsafe.Add(a, _consts[54]))
	S = *(*int32)(unsafe.Add(a, _consts[43]))
	if S != 0 {
		q = S
		goto e
	}
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = T
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if V == U {
		q = U
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(V+12)))
	q = aW
e:
	aX = *(*int32)(unsafe.Add(a, uint32(R+44)))
	W = base.B2i32(q != aX)
	r = y
	X = q
	s = R
	goto L
M:
	if W == 0 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, _consts[43]))
	if aa != 0 {
		z = aa
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ab
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	if ad == ac {
		z = ac
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	z = a0
f:
	A = z
	goto N
R:
	Y = s + 48
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	goto c
O:
	m.StepsLeft = b - 1
	Fn9086(m, A, s, p)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto Q
	}
	goto c
P:
	m.G0 = r + 16
	goto d
t:
	m.StepsLeft = b - 1
	bf = Fn8478(m, c)
	a = m.M
	b = m.StepsLeft
	af = 1
	bg = m.G1
	if bg == af {
		g = B
		h = af
		goto a
	}
	u = bf
	goto u
v:
	m.StepsLeft = b - 1
	Fn8483(m, c, k, u)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = u
		h = 2
		goto a
	}
	goto w
x:
	bk = *(*int32)(unsafe.Add(a, _consts[43]))
	if bk != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[54]))
	bl = *(*int32)(unsafe.Add(a, uint32(v+184)))
	bm = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if bl == bm {
	}
	C = v + 48
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	ag = bn - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ag
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if bo == 0 {
		goto S
	}
T:
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(v+44))) = 0
	goto T
z:
	m.StepsLeft = b - 1
	bq = Fn8478(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		g = D
		h = 3
		goto a
	}
	E = bq
	goto A
B:
	m.StepsLeft = b - 1
	Fn8483(m, c, k, E)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		g = E
		h = 4
		goto a
	}
	goto b
C:
	m.G0 = e + 16
	goto D
}
func Fn8581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, aH, aI, aJ, aK, aL, s, aM, aN, aO, aP, z, k, l, W, aQ int32
	var aR, aS, aT, aU, aV, aW, e, aX, A, aY, aZ, n, a0, a1, X, B int32
	var a2, a3, a4, a5, a6, C, a7, a8, a9, o, D, f, ba, bb, bc, bd int32
	var be, bf, bg, Y, bh, Z, aa, ab, bi, ac, ad, bj, bk, ae, af, bl int32
	var bm, ag, bn, bo, bp, bq, br, bs, bt, E, bu, bv, bw, p, bx, t int32
	var by, ah, F, u, bz, G, q, bA, H, ai, bB, bC, I, aj, bD, bE int32
	var J, ak, bF, bG, al, v, bH, K, am, g, bI, an, bJ, bK, bL, bM int32
	var bN, ao, bO, bP, r, ap, bQ, bR, bS, bT, bU, bV, bW, aq, bX, bY int32
	var L, bZ, ar, b0, b1, as, b2, b3, b4, b5, b6, b7, b8, at, b9, ca int32
	var cb, au, av, cc, d, cd, aw, ce, cf, cg, N, ch, ci, cj, ck, cl int32
	var O, cm, cn, co, P, c, ax, cp, cq, cr, cs, ct, cu, cv, Q, cw int32
	var cx, R, ay, w, cy, cz, cA, az, cB, cC, S, cD, T, cE, cF, aA int32
	var cG, cH, aB, aC, cI, cJ, cK, cL, cM, cN, U, cO, cP, cQ, cR, cS int32
	var cT, cU, aD, aE, x, cV, cW, cX, aF, aG, cY, h, i, j, cZ, c0 int32
	var c1, c2, c3, c4, y, c5, c6, c7 int32
	_, _ = ce, cF
	V = 0
	aH = m.G1
	if aH == 2 {
		goto i
	}
	z = l0
	k = l1
	l = l2
	W = V
j:
	aQ = m.G1
	if aQ == 2 {
		goto k
	}
	e = V
l:
	aX = m.G1
	if aX != 0 {
		goto m
	}
	A = 0
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	n = A
p:
	a0 = m.G1
	if a0|n != 0 {
		goto q
	}
	aE = l
	x = 0
r:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 5) != 0 {
		goto s
	}
t:
	cX = m.G1
	if cX != 0 {
		goto u
	}
	aF = 6
v:
	aG = aF
w:
	cY = m.G1
	if cY == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 16
	aL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	z = aM
	k = aP
	l = aN
	W = aO
	goto j
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = j
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	m.StepsLeft = b
	return 0
k:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	e = aW
	goto l
m:
	A = W
	goto n
o:
	if l != 0 {
		aG = A
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	n = aZ
	goto p
q:
	a1 = m.G1
	X = 0
	if base.B2i32(a1 == X)|base.B2i32(e == X) != 0 {
		goto y
	}
	t = n
z:
	by = m.G1
	if by == 0 {
		goto A
	}
	g = l
B:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	d = t
D:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
F:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
H:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	aD = d
J:
	aE = g
	x = aD
	goto r
y:
	B = 0
	a2 = m.G1
	if a2 == 2 {
		goto K
	}
	o = B
	D = B
	f = n
L:
	ba = m.G1
	if ba == 2 {
		goto M
	}
	Y = B
N:
	bh = m.G1
	if bh|o == 0 {
		goto O
	}
	bk = m.G1
	ae = 0
	if base.B2i32(bk == ae)|base.B2i32(Y == ae) != 0 {
		goto P
	}
	ag = o
Q:
	bn = m.G1
	if bn == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bx = m.G1
	if bx == 1 {
		h = l
		i = n
		j = 0
		goto a
	}
	t = p
	goto z
K:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	o = a7
	D = a8
	f = a9
	goto L
S:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = f
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
	p = 0
	goto b
M:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	Y = bg
	goto N
O:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z&8192 == 0 {
		goto T
	}
	ab = int32(uint32(Z)>>15) & 127
	if ab == 0 {
		goto U
	}
	ac = ab
	ad = f + 12
V:
	bj = *(*int32)(unsafe.Add(a, uint32(ad+ac<<2-4)))
	p = bj
	goto b
W:
	bi = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ac = aa
	ad = bi
	goto V
T:
	aa = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aa != 0 {
		goto W
	}
	p = 2
	goto b
U:
	p = 2
	goto b
P:
	af = 1
	m.StepsLeft = b - 1
	bl = Fn3094(m, o, D, f, af)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == af {
		goto S
	}
	ag = bl
	goto Q
R:
	p = ag
	goto b
A:
	ah = 4
	F = *(*int32)(unsafe.Add(a, uint32(k+ah)))
	u = 0
	bz = m.G0
	G = bz - 16
	if 174 < uint32(F) {
		goto X
	}
	q = F
Y:
	if q == 0 {
		K = u
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(bA) <= uint32(q) {
		K = u
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = H
	ai = H + 20
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	if bB&1 == 0 {
		goto Z
	}
	I = ai
aa:
	aj = int32(uint32(q) >> 9)
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(bD) <= uint32(aj) {
		v = u
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = *(*int32)(unsafe.Add(a, uint32(bE+aj<<2)))
	if J == 0 {
		v = u
		goto d
	}
	ak = J + 20
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(J+16))))
	if bF&1 != 0 {
		goto ab
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bG
ac:
	v = al + q&511<<3 + 8
d:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = G + 12
	if v == 0 {
		goto ad
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v+4)))
	K = bH
c:
	am = K
ae:
	g = am
	goto B
X:
	q = int32(uint32(F) >> (uint(ah) % 32))
	goto Y
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	I = bC
	goto aa
ab:
	al = ak
	goto ac
ad:
	am = 0
	goto ae
C:
	an = 0
	bJ = m.G1
	if bJ == 2 {
		goto af
	}
	r = t
	ap = an
ag:
	bQ = m.G1
	if bQ == 2 {
		goto ah
	}
	aq = an
ai:
	bX = m.G1
	if bX == 0 {
		goto aj
	}
	L = ap
ak:
	bZ = m.G1
	ar = 0
	if base.B2i32(bZ == ar)|base.B2i32(aq == ar) != 0 {
		goto al
	}
	as = r
am:
	b2 = m.G1
	if b2 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = 1
	cc = m.G1
	if cc == av {
		h = g
		i = t
		j = av
		goto a
	}
	d = au
	goto D
af:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 8
	bN = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(ao)))
	bP = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	r = bO
	ap = bP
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
	at = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(at))) = r
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = L
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	au = 0
	goto e
ah:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aq = bW
	goto ai
aj:
	m.StepsLeft = b - 1
	bY = Fn6057(m, r)
	a = m.M
	b = m.StepsLeft
	L = bY
	goto ak
al:
	m.StepsLeft = b - 1
	b0 = Fn7557(m, L, r)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ao
	}
	as = b0
	goto am
an:
	au = as
	goto e
E:
	aw = 2
	m.StepsLeft = b - 1
	ce = Fn7565(m, d, 16945407, aw)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		h = g
		i = d
		j = aw
		goto a
	}
	goto F
G:
	N = 0
	ch = m.G1
	if ch == 2 {
		goto ap
	}
	P = d
	c = g
	ax = N
aq:
	cp = m.G1
	if cp == 2 {
		goto ar
	}
	Q = N
as:
	cw = m.G1
	if cw == 0 {
		goto at
	}
	ay = N
	w = ax
au:
	cy = m.G1
	if cy == 0 {
		goto av
	}
aw:
	cA = m.G1
	az = 0
	if base.B2i32(cA == az)|base.B2i32(Q == az) != 0 {
		goto ax
	}
	S = c
ay:
	cD = m.G1
	if cD == 0 {
		goto az
	}
aA:
	T = S
aB:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(Q == 1) != 0 {
		goto aC
	}
aD:
	cH = m.G1
	if cH == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		h = g
		i = d
		j = 3
		goto a
	}
	goto H
ap:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 12
	cl = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(O)))
	cn = *(*int32)(unsafe.Add(a, uint32(O)+4))
	co = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = cm
	c = cn
	ax = co
	goto aq
g:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aC
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(U))) = P
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = w
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	goto f
ar:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	Q = cv
	goto as
at:
	cx = m.G0
	R = cx - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = c
	ay = base.B2i32(c == 0)
	w = R
	goto au
av:
	if ay != 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if cz&31 == 5 {
		T = c
		goto aB
	}
h:
	goto aw
ax:
	m.StepsLeft = b - 1
	cB = Fn6094(m, c, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		aB = c
		aC = 0
		goto g
	}
	S = cB
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = S
	goto aA
aC:
	m.StepsLeft = b - 1
	cF = Fn7633(m, P, T)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cG = m.G1
	if cG == aA {
		aB = T
		aC = aA
		goto g
	}
	goto aD
aE:
	m.G0 = w + 16
	goto f
I:
	m.StepsLeft = b - 1
	cT = Fn7526(m, d)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		h = g
		i = d
		j = 4
		goto a
	}
	aD = cT
	goto J
s:
	m.StepsLeft = b - 1
	Fn8579(m, z, k, x)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		h = aE
		i = x
		j = 5
		goto a
	}
	goto t
u:
	aF = x
	goto v
x:
	m.StepsLeft = b
	return aG
}
func Fn8767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, aT, aU, aV, aW, aX, f, aY, aZ, a0, a1, a2, a3, a4, x, y int32
	var n, z, Y, A, au, a5, a6, a7, a8, a9, ba, bb, o, bc, bd, B int32
	var be, av, Z, bf, aw, ax, bg, bh, bi, bj, bk, aa, bl, bm, bn, C int32
	var g, ay, bo, bp, bq, br, bs, bt, bu, D, bv, bw, ab, c, bx, az int32
	var ac, by, aA, bz, bA, E, bB, bC, bD, F, bE, bF, aB, bG, ad, bH int32
	var G, ae, bI, bJ, bK, aC, bL, af, ag, ah, bM, bN, bO, bP, bQ, bR int32
	var ai, bS, bT, bU, aD, bV, j, bW, bX, H, bY, I, p, bZ, aj, b0 int32
	var b1, b2, b3, b4, J, b5, b6, b7, b8, h, K, aE, ak, b9, ca, cb int32
	var cc, cd, ce, cf, al, cg, ch, L, ci, aF, cj, ck, d, cl, am, cm int32
	var cn, aG, co, cp, aH, cq, aI, aJ, aK, cr, cs, ct, cu, cv, cw, N int32
	var cx, cy, cz, an, aL, cA, O, cB, cC, cD, ao, cE, ap, aM, cF, aq int32
	var cG, cH, cI, cJ, cK, q, cL, cM, cN, cO, cP, r, P, Q, aN, ar int32
	var cQ, cR, cS, cT, cU, cV, cW, k, cX, cY, R, cZ, aO, c0, c1, e int32
	var c2, c3, l, c4, c5, aP, c6, S, c7, c8, c9, as, da, db, dc, at int32
	var dd, de, df, aQ, dg, s, t, u, v, dh, di, dj, dk, dl, dm, w int32
	var dn, do, dp, aR, dq, aS, dr, T, U, V, W, ds, dt, du, dv, dw int32
	var dx, i, dy, dz, dA int32
	X = 0
	aT = m.G1
	if aT == 2 {
		goto j
	}
	x = l0
	y = l1
	n = l2
	z = l3
	Y = l4
	A = X
	au = X
k:
	a5 = m.G1
	if a5 == 2 {
		goto l
	}
	o = X
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	B = au
o:
	be = m.G1
	if A != 0 {
		goto p
	}
	av = 1
q:
	Z = 0
	bf = m.G1
	if base.B2i32(bf == Z)|base.B2i32(o == Z) != 0 {
		goto r
	}
	aw = Z
s:
	if aw != 0 {
		goto t
	}
	j = A
u:
	bW = m.G1
	if bW == 0 {
		goto v
	}
	H = x
w:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	I = H
	p = n
y:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(o == 1) != 0 {
		goto z
	}
	O = I
A:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	ao = O
C:
	cE = m.G1
	if cE == 0 {
		goto D
	}
	ap = ao
	aM = p
E:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
	aS = ap
G:
	dr = m.G1
	if dr == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 28
	aX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	x = aY
	y = a4
	n = aZ
	z = a0
	Y = a1
	A = a3
	au = a2
	goto k
b:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = W
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = B
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 28
	m.StepsLeft = b
	return 0
l:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	o = bb
	goto m
n:
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	B = bd
	goto o
p:
	av = be
	goto q
r:
	aw = av
	goto s
t:
	ax = 0
	bg = m.G1
	if bg == 2 {
		goto I
	}
	C = 16819902
	g = 36
	ay = ax
J:
	bo = m.G1
	if bo == 2 {
		goto K
	}
	D = ax
L:
	bv = m.G1
	if bv == 0 {
		goto M
	}
	c = ay
N:
	bx = m.G1
	if bx == 0 {
		goto O
	}
	ac = C
P:
	by = m.G1
	aA = 0
	if base.B2i32(by == aA)|base.B2i32(D == aA) != 0 {
		goto Q
	}
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	E = ac
f:
	bB = m.G1
	if bB == 0 {
		goto T
	}
	F = E
U:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(D == 1) != 0 {
		goto V
	}
	ad = F
W:
	bH = m.G1
	if bH == 0 {
		goto X
	}
	G = ad
	ae = g
Y:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(D == 2) != 0 {
		goto Z
	}
	aC = G
aa:
	bL = m.G1
	if bL == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bV = m.G1
	if bV == 1 {
		T = x
		U = n
		V = A
		W = 0
		goto b
	}
	j = aD
	goto u
I:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	C = bl
	g = bn
	ay = bm
	goto J
c:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ah
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = af
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = c
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 12
	aD = 0
	goto g
K:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	D = bu
	goto L
M:
	bw = m.G0
	ab = bw - 32
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 1610612736
	c = ab
	goto N
O:
	if C != 0 {
		E = C
		goto f
	}
	az = 17013876
	if g == 0 {
		E = az
		goto f
	}
	ac = az
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		af = ac
		ag = g
		ah = 0
		goto c
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bC
	bD = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(bD)
	F = c + 4
	goto U
V:
	m.StepsLeft = b - 1
	bF = Fn7529(m, F)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bG = m.G1
	if bG == aB {
		af = F
		ag = g
		ah = aB
		goto c
	}
	ad = bF
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	G = c + 4
	ae = c + 30
	goto Y
Z:
	m.StepsLeft = b - 1
	bJ = Fn7513(m, 18726576, G, ae)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		af = G
		ag = ae
		ah = 2
		goto c
	}
	aC = bJ
	goto aa
ab:
	m.G0 = c + 32
	aD = aC
	goto g
v:
	bX = *(*int32)(unsafe.Add(a, _consts[69]))
	H = base.B2i32(bX != x)
	goto w
x:
	if H != 0 {
		ap = H
		aM = n
		goto E
	}
	I = n - 1
	p = z + 4
	goto y
z:
	aj = 0
	b0 = m.G1
	if b0 == 2 {
		goto ac
	}
	h = I
	K = p
	aE = aj
	ak = aj
ad:
	b9 = m.G1
	if b9 == 2 {
		goto ae
	}
	al = aj
af:
	cg = m.G1
	if cg == 0 {
		goto ag
	}
	L = aE
ah:
	ci = m.G1
	aF = 0
	if base.B2i32(ci == aF)|base.B2i32(al == aF) != 0 {
		goto ai
	}
	d = L
aj:
	cl = m.G1
	if cl != 0 {
		goto ak
	}
	am = base.B2i32(h <= 0)
al:
	cm = m.G1
	if cm == 0 {
		goto am
	}
an:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(al == 1) != 0 {
		goto ao
	}
ap:
	cp = m.G1
	if cp == 0 {
		goto aq
	}
d:
	cq = m.G1
	if cq == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = 1
	cA = m.G1
	if cA == aL {
		T = I
		U = p
		V = j
		W = aL
		goto b
	}
	O = an
	goto A
ac:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 16
	b4 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	b6 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	h = b5
	K = b8
	aE = b6
	ak = b7
	goto ad
h:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aK
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aJ
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	an = 0
	goto e
ae:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	al = cf
	goto af
ag:
	ch = *(*int32)(unsafe.Add(a, _consts[59]))
	L = ch
	goto ah
ai:
	m.StepsLeft = b - 1
	cj = Fn3063(m, L, h)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		aI = L
		aJ = ak
		aK = 0
		goto h
	}
	d = cj
	goto aj
ak:
	am = ak
	goto al
am:
	if am != 0 {
		goto d
	}
	if K == 0 {
		goto d
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3067(m, d, 0, h, K, d)
	a = m.M
	b = m.StepsLeft
	aG = 1
	co = m.G1
	if co == aG {
		aI = d
		aJ = am
		aK = aG
		goto h
	}
	goto ap
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH&-4161537 | h<<15
	an = d
	goto e
ar:
	an = d
	goto e
B:
	m.StepsLeft = b - 1
	cC = Fn4035(m, j, y, B, O, Y)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		T = O
		U = p
		V = j
		W = 2
		goto b
	}
	ao = cC
	goto C
D:
	m.StepsLeft = b
	return ao
F:
	aq = 0
	cG = m.G1
	if cG == 2 {
		goto as
	}
	r = j
	P = y
	Q = B
	aN = aq
	ar = aq
at:
	cQ = m.G1
	if cQ == 2 {
		goto au
	}
	k = aq
av:
	cX = m.G1
	if cX == 0 {
		goto aw
	}
	R = aN
ax:
	cZ = m.G1
	aO = 0
	if base.B2i32(cZ == aO)|base.B2i32(k == aO) != 0 {
		goto ay
	}
	e = R
az:
	c2 = m.G1
	if c2 == 0 {
		goto aA
	}
	l = ar
aB:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(k == 1) != 0 {
		goto aC
	}
	S = r
aD:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(k == 2) != 0 {
		goto aE
	}
	as = S
aF:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(k == 3) != 0 {
		goto aG
	}
	at = as
aH:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(k == 4) != 0 {
		goto aI
	}
	aQ = at
aJ:
	dg = m.G1
	if dg == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dq = m.G1
	if dq == 1 {
		T = ap
		U = aM
		V = j
		W = 3
		goto b
	}
	aS = aR
	goto G
as:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 20
	cK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	cM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = cL
	P = cP
	Q = cM
	aN = cN
	ar = cO
	goto at
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = v
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 20
	aR = 0
	goto i
au:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	k = cW
	goto av
aw:
	cY = *(*int32)(unsafe.Add(a, _consts[70]))
	R = cY
	goto ax
ay:
	m.StepsLeft = b - 1
	c0 = Fn6068(m, R)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		s = r
		t = R
		u = ar
		v = 0
		goto a
	}
	e = c0
	goto az
aA:
	c3 = *(*int32)(unsafe.Add(a, _consts[71]))
	l = c3
	goto aB
aC:
	m.StepsLeft = b - 1
	c5 = Fn4033(m, l, r, P, Q)
	a = m.M
	b = m.StepsLeft
	aP = 1
	c6 = m.G1
	if c6 == aP {
		s = r
		t = e
		u = l
		v = aP
		goto a
	}
	S = c5
	goto aD
aE:
	m.StepsLeft = b - 1
	c8 = Fn8500(m, e, 3601, S)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		s = S
		t = e
		u = l
		v = 2
		goto a
	}
	as = c8
	goto aF
aG:
	m.StepsLeft = b - 1
	db = Fn8500(m, e, 3537, 2)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		s = as
		t = e
		u = l
		v = 3
		goto a
	}
	at = db
	goto aH
aI:
	m.StepsLeft = b - 1
	de = Fn4034(m, e, P, Q)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		s = at
		t = e
		u = l
		v = 4
		goto a
	}
	aQ = de
	goto aJ
aK:
	aR = aQ
	goto i
H:
	m.StepsLeft = b
	return aS
}
func Fn8810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, R, S, T, U, V, i, W, X, Y, Z, d, e, C, D, aa int32
	var ab, ac, ad, ae, af, ag, f, ah, ai, E, c, g, aj, u, ak, al int32
	var am, j, an, F, ao, ap, G, k, aq, H, h, l, ar, as, I, at int32
	var n, au, J, o, v, w, av, K, aw, ax, L, x, y, ay, az, aA int32
	var aB, aC, aD, aE, aF, z, aG, aH, aI, aJ, aK, aL, aM, N, aN, O int32
	var aO, A, aP, P, aQ, aR, aS, aT, aU, aV, aW, Q, aX, aY, aZ, a0 int32
	var a1, a2, a3, p, q, r, s, a4, a5, a6, a7, a8, a9, t, ba, bb int32
	var bc int32
	B = 0
	R = m.G1
	if R == 2 {
		goto b
	}
	d = l0
	e = l1
	C = l2
	D = B
c:
	aa = m.G1
	if aa == 2 {
		goto d
	}
	f = B
e:
	ah = m.G1
	if ah == 0 {
		goto f
	}
	c = C
	g = D
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	u = d
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	j = u
k:
	an = m.G1
	F = 0
	if base.B2i32(an == F)|base.B2i32(f == F) != 0 {
		goto l
	}
	G = j
m:
	k = G
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	h = e
	l = g
p:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	n = k
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	o = n
	v = h
	w = l
t:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
v:
	ax = m.G1
	if ax == 0 {
		goto w
	}
	L = o
	x = v
	y = w
x:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
z:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = W
	e = Z
	C = X
	D = Y
	goto c
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = s
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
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
	E = ai - 16
	m.G0 = E
	c = E
	g = base.B2i32(2 <= uint32(d))
	goto g
h:
	if g != 0 {
		o = d
		v = e
		w = g
		goto t
	}
	u = base.B2i32(d == 0)
	goto i
j:
	if u != 0 {
		am = *(*int32)(unsafe.Add(a, _consts[12]))
		j = am
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	k = al
	goto n
l:
	m.StepsLeft = b - 1
	ao = Fn6068(m, j)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		p = j
		q = e
		r = g
		s = 0
		goto a
	}
	G = ao
	goto m
o:
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	h = H
	l = c + 8
	goto p
q:
	m.StepsLeft = b - 1
	as = Fn8804(m, k, 4762, 0, l, h)
	a = m.M
	b = m.StepsLeft
	I = 1
	at = m.G1
	if at == I {
		p = k
		q = h
		r = l
		s = I
		goto a
	}
	n = as
	goto r
s:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J != 0 {
		L = n
		x = h
		y = J
		goto x
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return n
u:
	K = 1
	m.StepsLeft = b - 1
	Fn8601(m, o, 0, K)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == K {
		p = o
		q = v
		r = w
		s = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	az = m.G1
	if az == 2 {
		goto B
	}
	z = x
C:
	aG = m.G1
	if aG == 2 {
		goto D
	}
	N = 0
E:
	aN = m.G1
	if aN == 0 {
		goto F
	}
	A = z
G:
	aP = m.G1
	P = 0
	if base.B2i32(aP == P)|base.B2i32(N == P) != 0 {
		goto H
	}
I:
	aR = m.G1
	if aR == 0 {
		goto J
	}
K:
	a2 = m.G1
	if a2 == 1 {
		p = L
		q = x
		r = y
		s = 3
		goto a
	}
	goto z
B:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	z = aF
	goto C
L:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + Q
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = A
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + Q
	goto K
D:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	N = aM
	goto E
F:
	O = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(O+16))) = y
	aO = *(*int32)(unsafe.Add(a, uint32(O+8)))
	A = aO
	goto G
H:
	m.StepsLeft = b - 1
	Fn9661(m, A)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto L
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8830(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, as, at, au, av, aw, h, ax, ay, az, aA, aB, d, L, N, O int32
	var P, aC, aD, aE, aF, aG, aH, aI, Q, aJ, aK, A, q, aL, aM, R int32
	var S, B, C, i, D, T, aN, r, aO, aP, U, V, s, t, aQ, W int32
	var aR, X, u, aS, aT, aU, aV, aW, E, aX, aY, aZ, j, Y, Z, a0 int32
	var a1, a2, a3, a4, a5, a6, F, a7, a8, a9, v, G, ba, w, bb, bc int32
	var bd, e, f, k, aa, be, bf, bg, ab, l, ac, bh, x, bi, ad, bj int32
	var bk, H, bl, ae, I, bm, bn, af, bo, ag, n, bp, bq, ah, J, br int32
	var bs, ai, y, bt, aj, ak, al, bu, bv, bw, bx, by, bz, K, bA, bB int32
	var bC, am, bD, an, bE, bF, bG, bH, g, ao, bI, ap, bJ, z, aq, bK int32
	var bL, ar, o, bM, bN, bO, bP, bQ, bR, bS, p, bT, bU, bV int32
	c = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	d = l0
	L = c
	N = c
	O = c
	P = c
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	Q = c
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	B = L
	C = N
	i = O
	D = P
	T = c
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	s = B
	t = C
n:
	aQ = m.G1
	if t != 0 {
		goto o
	}
	W = 1
p:
	if W != 0 {
		goto q
	}
r:
	bF = m.G1
	if bF == 0 {
		goto s
	}
	ar = i
t:
	o = ar
a:
	bM = m.G1
	if bM == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = ax
	L = ay
	N = aB
	O = az
	P = aA
	goto h
v:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = D
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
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
	Q = aI
	goto j
k:
	aK = m.G0
	A = aK - 16
	m.G0 = A
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = q
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	aM = *(*int32)(unsafe.Add(a, uint32(q+4)))
	R = aL + aM<<2
	S = *(*int32)(unsafe.Add(a, uint32(q+8)))
	B = S
	C = R
	i = 0
	D = A
	T = base.B2i32(uint32(R) <= uint32(S))
	goto l
m:
	if T == 0 {
		goto w
	}
x:
	if d == 0 {
		o = i
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	o = V
	goto a
y:
	s = r
	t = base.B2i32(d == 0)
	goto n
w:
	r = B
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r+16)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if aP&128 == 0 {
		goto y
	}
	U = r + 28
	if uint32(U) < uint32(C) {
		r = U
		goto z
	}
	goto x
o:
	W = aQ
	goto p
q:
	aR = m.G1
	X = 0
	if base.B2i32(aR == X)|base.B2i32(Q == X) != 0 {
		goto A
	}
	an = t
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
D:
	goto r
A:
	u = 0
	aS = m.G1
	if aS == 2 {
		goto E
	}
	j = s
	Y = u
	Z = u
F:
	a0 = m.G1
	if a0 == 2 {
		goto G
	}
	F = u
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	v = Y
	G = Z
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	e = j
	f = v
	k = G
	aa = u
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	l = f
	ac = aa
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
	x = e
P:
	bi = m.G1
	ad = 0
	if base.B2i32(bi == ad)|base.B2i32(F == ad) != 0 {
		goto Q
	}
	H = l
R:
	bl = m.G1
	if bl == 0 {
		n = H
		goto c
	}
	ae = x
	I = H
S:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(F == 1) != 0 {
		goto T
	}
	ag = I
U:
	n = ag
c:
	bp = m.G1
	if bp == 0 {
		goto V
	}
	ah = n
W:
	J = ah
X:
	br = m.G1
	if br == 0 {
		goto Y
	}
	ai = J
Z:
	y = ai
b:
	bt = m.G1
	if bt == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G1
	if bD == 1 {
		goto v
	}
	an = am
	goto B
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	aY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	j = aX
	Y = aY
	Z = aZ
	goto F
e:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = al
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	am = 0
	goto d
G:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	F = a6
	goto H
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	v = 0
	G = a9 & 128
	goto J
K:
	if G != 0 {
		y = v
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bb = base.B2i32(w == 0)
	if w == 0 {
		y = v
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	e = bd
	f = bc
	k = w
	aa = bb
	goto L
M:
	if e != 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(f)))
		l = ab
		ac = base.B2i32(ab == e)
		goto N
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if bf&31 == 0 {
		J = f
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+36)))
	n = bg
	goto c
O:
	if ac != 0 {
		ae = e
		I = l
		goto S
	}
	x = (e - l) >> 2
	goto P
Q:
	m.StepsLeft = b - 1
	bj = Fn5675(m, k, x)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		aj = x
		ak = l
		al = 0
		goto e
	}
	H = bj
	goto R
T:
	m.StepsLeft = b - 1
	bn = Fn5674(m, k, 0)
	a = m.M
	b = m.StepsLeft
	af = 1
	bo = m.G1
	if bo == af {
		aj = ae
		ak = I
		al = af
		goto e
	}
	ag = bn
	goto U
V:
	if n != 0 {
		y = n
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ah = bq
	goto W
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(J+36)))
	ai = bs
	goto Z
aa:
	am = y
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	goto D
s:
	bG = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	g = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if g == 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	if ao&31 == 5 {
		z = g
		goto ab
	}
f:
	if ao&8192 != 0 {
		goto ac
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ap = bI
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	z = bJ
ab:
	if z == 2 {
		o = i
		goto a
	}
	aq = z + 16
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if bK&32 == 0 {
		o = aq
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bL
	goto t
ac:
	ap = g + 12
	goto ad
u:
	m.G0 = D + 16
	m.StepsLeft = b
	return o
}
func Fn8837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, aC, aD, aE, aF, aG, q, aH, aI, aJ, aK, c, r, f, X, aL int32
	var aM, aN, aO, aP, aQ, aR, g, aS, aT, h, aU, Y, aV, Z, aW, aX int32
	var H, aY, I, aZ, a0, J, aa, a1, i, j, k, a2, ab, a3, d, a4 int32
	var a5, a6, a7, a8, l, a9, ba, bb, bc, bd, ac, ad, ae, K, s, be int32
	var bf, bg, bh, bi, bj, bk, t, bl, bm, af, bn, bo, n, u, v, bp int32
	var ag, bq, ah, br, bs, L, bt, w, bu, ai, x, bv, bw, aj, bx, o int32
	var by, ak, al, N, O, bz, bA, bB, am, bC, an, bD, P, Q, R, S int32
	var bE, bF, bG, bH, bI, bJ, p, bK, bL, bM, ao, ap, bN, T, bO, y int32
	var bP, bQ, aq, bR, ar, bS, bT, bU, bV, bW, as, bX, bY, z, at, bZ int32
	var b0, b1, b2, b3, b4, b5, au, b6, b7, A, b8, av, U, b9, ca, e int32
	var cb, aw, cc, ax, cd, ce, cf, cg, ch, ci, ay, cj, ck, cl, az, cm int32
	var aA, aB, V, cn, co, cp, cq, B, C, D, E, F, cr, cs, ct, cu int32
	var cv, cw, G, cx, cy, cz int32
	_ = co
	W = 0
	aC = m.G1
	if aC == 2 {
		goto e
	}
	c = l0
	r = l1
	f = l2
	X = W
f:
	aL = m.G1
	if aL == 2 {
		goto g
	}
	g = W
h:
	aS = m.G1
	if aS == 0 {
		goto i
	}
	h = X
j:
	aU = m.G1
	if h != 0 {
		goto k
	}
	Y = 1
l:
	if Y != 0 {
		goto m
	}
	I = h
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	i = r
	j = f
	k = I
p:
	a2 = m.G1
	if k != 0 {
		goto q
	}
	ab = 1
r:
	if ab != 0 {
		goto s
	}
	y = k
t:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto u
	}
	aq = base.B2i32(1073741823 < uint32(c))
v:
	if bP|aq != 0 {
		goto w
	}
	aB = 1
	V = c<<(uint(aB)%32) | aB
x:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
z:
	cq = m.G1
	if cq == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aH
	r = aK
	f = aI
	X = aJ
	goto f
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = F
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	m.StepsLeft = b
	return 0
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	g = aR
	goto h
i:
	aT = *(*int32)(unsafe.Add(a, _consts[72]))
	h = aT
	goto j
k:
	Y = aU
	goto l
m:
	aV = m.G1
	Z = 0
	if base.B2i32(aV == Z)|base.B2i32(g == Z) != 0 {
		goto B
	}
	H = h
C:
	aY = m.G1
	if aY == 0 {
		goto D
	}
E:
	I = H
	goto n
B:
	m.StepsLeft = b - 1
	aW = Fn7939(m, 16893691, 5)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		B = c
		C = r
		D = f
		E = h
		F = 0
		goto a
	}
	H = aW
	goto C
D:
	*(*int32)(unsafe.Add(a, _consts[72])) = H
	goto E
o:
	if c == I {
		goto F
	}
	if r != 0 {
		goto G
	}
	J = 4
H:
	aa = f + J
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	i = J
	j = aa
	k = a1
	goto p
F:
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(f+8))) = uint8(a0)
	m.StepsLeft = b
	return 0
G:
	J = 0
	goto H
q:
	ab = a2
	goto r
s:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(g == 1) != 0 {
		goto I
	}
	T = k
J:
	bO = m.G1
	if bO == 0 {
		goto K
	}
L:
	y = T
	goto t
I:
	d = 0
	a4 = m.G1
	if a4 == 2 {
		goto M
	}
	ac = d
	ad = d
	ae = d
	K = d
	s = d
N:
	be = m.G1
	if be == 2 {
		goto O
	}
	t = d
P:
	bl = m.G1
	if bl == 0 {
		goto Q
	}
	n = ac
	u = ad
	v = ae
R:
	bp = m.G1
	if u != 0 {
		goto S
	}
	ag = 1
T:
	if ag != 0 {
		goto U
	}
	w = n
V:
	bu = m.G1
	if bu == 0 {
		goto W
	}
	x = u
X:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(t == 1) != 0 {
		goto Y
	}
	o = w
Z:
	by = m.G1
	if by == 0 {
		goto aa
	}
	N = x
	O = s
ab:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(t == 2) != 0 {
		goto ac
	}
	am = K
ad:
	bC = m.G1
	if bC == 0 {
		goto ae
	}
af:
	an = o
ag:
	bD = m.G1
	if bD == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ap = 1
	bN = m.G1
	if bN == ap {
		B = c
		C = i
		D = j
		E = k
		F = ap
		goto a
	}
	T = ao
	goto J
M:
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
	ac = a9
	ad = ba
	ae = bb
	K = bd
	s = bc
	goto N
b:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = S
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = K
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	ao = 0
	goto c
O:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	t = bk
	goto P
Q:
	bm = m.G0
	af = bm - 16
	m.G0 = af
	bn = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	bo = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	n = bn
	u = base.B2i32(bo == 0)
	v = af
	goto R
S:
	ag = bp
	goto T
U:
	bq = m.G1
	ah = 0
	if base.B2i32(bq == ah)|base.B2i32(t == ah) != 0 {
		goto ai
	}
	L = n
aj:
	bt = m.G1
	if bt == 0 {
		an = L
		goto ag
	}
	w = L
	goto V
ai:
	m.StepsLeft = b - 1
	br = Fn4463(m, n, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		P = n
		Q = u
		R = s
		S = 0
		goto b
	}
	L = br
	goto aj
W:
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ai
	x = ai
	goto X
Y:
	m.StepsLeft = b - 1
	bw = Fn4462(m, x, w, 7, 24)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bx = m.G1
	if bx == aj {
		P = w
		Q = x
		R = s
		S = aj
		goto b
	}
	o = bw
	goto Z
aa:
	ak = o + 20
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = o + 12
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
	N = ak
	O = al
	goto ab
ac:
	m.StepsLeft = b - 1
	bA = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		P = o
		Q = N
		R = O
		S = 2
		goto b
	}
	am = bA
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = am
	goto af
ah:
	m.G0 = v + 16
	ao = an
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	goto L
u:
	aq = i
	goto v
w:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 2) != 0 {
		goto ak
	}
	aA = c
al:
	V = aA
	goto x
ak:
	ar = 0
	bS = m.G1
	if bS == 2 {
		goto am
	}
	z = c
	at = ar
an:
	bZ = m.G1
	if bZ == 2 {
		goto ao
	}
	au = ar
ap:
	b6 = m.G1
	if b6 == 0 {
		goto aq
	}
	A = at
ar:
	b8 = m.G1
	av = 0
	if base.B2i32(b8 == av)|base.B2i32(au == av) != 0 {
		goto as
	}
	e = A
at:
	cb = m.G1
	if cb == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cm = m.G1
	if cm == 1 {
		B = c
		C = i
		D = j
		E = y
		F = 2
		goto a
	}
	aA = az
	goto al
am:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 8
	bW = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(as)))
	bY = *(*int32)(unsafe.Add(a, uint32(as)+4))
	z = bX
	at = bY
	goto an
av:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = z
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = A
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	az = 0
	goto d
ao:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	au = b5
	goto ap
aq:
	b7 = *(*int32)(unsafe.Add(a, _consts[7]))
	A = b7
	goto ar
as:
	U = 1
	m.StepsLeft = b - 1
	b9 = Fn3252(m, A, U, U)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == U {
		goto av
	}
	e = b9
	goto at
au:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw&16384 != 0 {
		goto aw
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = z
	ax = 1
ax:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ax
	az = e
	goto d
aw:
	*(*int32)(unsafe.Add(a, uint32(e))) = aw&-16744449 | 32768
	ax = z
	goto ax
y:
	m.StepsLeft = b - 1
	co = Fn3077(m, y, V)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		B = V
		C = i
		D = j
		E = y
		F = 3
		goto a
	}
	goto z
A:
	m.StepsLeft = b
	return 0
}
func Fn8868(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, al, am, an, ao, ap, p, aq, ar, as, at, x, g, d, K, au int32
	var av, aw, ax, ay, az, aA, f, aB, aC, L, y, aD, aE, aF, N, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, z, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, O, aX, aY, aZ, a0, a1, a2, a3, P, a4, a5, a6, a7, a8, Q int32
	var a9, ba, R, bb, bc, bd, be, bf, A, bg, bh, bi, B, C, S, bj int32
	var bk, bl, bm, bn, bo, bp, D, bq, br, l, bs, q, r, bt, T, bu int32
	var bv, U, bw, s, bx, E, by, bz, V, bA, W, X, bB, bC, bD, bE int32
	var bF, bG, F, bH, bI, bJ, Y, bK, c, bL, n, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, G, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var Z, b6, b7, b8, b9, ca, cb, cc, aa, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, ab, cs, ct, h, ac, cu, o, ad int32
	var t, ae, af, ag, cv, cw, e, u, cx, cy, ah, cz, H, I, cA, J int32
	var ai, cB, aj, ak, cC, cD, cE, cF, cG, cH, cI, cJ, i, j, k, cK int32
	var cL, cM, cN, cO, cP, v, cQ, cR, cS int32
	w = 0
	al = m.G1
	if al == 2 {
		goto k
	}
	x = l0
	g = l1
	d = l2
	K = w
l:
	au = m.G1
	if au == 2 {
		goto m
	}
	f = w
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	L = w
	y = K
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
r:
	aF = m.G1
	N = 0
	if base.B2i32(aF == N)|base.B2i32(f == N) != 0 {
		goto s
	}
b:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	c = d
w:
	bL = m.G1
	if bL != 0 {
		goto x
	}
	n = base.B2i32(c == 0)
y:
	bM = m.G1
	if bM == 0 {
		goto z
	}
A:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
c:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 4) != 0 {
		goto C
	}
D:
	cj = m.G1
	if cj == 0 {
		goto E
	}
F:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 5) != 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
k:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	x = aq
	g = ar
	d = as
	K = at
	goto l
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = k
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = y
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	m.StepsLeft = b
	return
m:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	f = aA
	goto n
o:
	aC = *(*int32)(unsafe.Add(a, _consts[54]))
	L = base.B2i32(d == 0)
	y = aC
	goto p
q:
	if L != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aE&8 != 0 {
		goto b
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		i = g
		j = d
		k = 0
		goto a
	}
	goto b
t:
	aI = m.G1
	if aI == 2 {
		goto I
	}
	z = d
J:
	aP = m.G1
	aQ = m.G1
	if aQ == 2 {
		goto K
	}
	O = 0
L:
	if base.B2i32(aP == 0)|base.B2i32(O == 0) != 0 {
		goto M
	}
N:
	aY = m.G1
	if aY == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = 1
	a9 = m.G1
	if a9 == Q {
		i = g
		j = d
		k = Q
		goto a
	}
	goto u
I:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	z = aO
	goto J
O:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + P
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + P
	goto e
K:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	O = aW
	goto L
M:
	m.StepsLeft = b - 1
	Fn6630(m, z)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto O
	}
	goto N
v:
	R = 0
	bb = m.G1
	if bb == 2 {
		goto P
	}
	B = g
	C = d
	S = R
Q:
	bj = m.G1
	if bj == 2 {
		goto R
	}
	D = R
S:
	bq = m.G1
	if bq == 0 {
		goto T
	}
	q = C
	r = S
U:
	bt = m.G1
	T = 0
	if base.B2i32(bt == T)|base.B2i32(D == T) != 0 {
		goto V
	}
	U = q
W:
	bw = m.G1
	if bw != 0 {
		goto X
	}
	s = r + 8
Y:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(D == 1) != 0 {
		goto Z
	}
	V = s
aa:
	bA = m.G1
	if bA == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bK = m.G1
	if bK == 1 {
		i = g
		j = d
		k = 2
		goto a
	}
	c = Y
	goto w
P:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 12
	bf = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	bh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = bg
	C = bi
	S = bh
	goto Q
g:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = X
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = r
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
	Y = 0
	goto f
R:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	D = bp
	goto S
T:
	br = m.G0
	l = br - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = C
	bs = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bs
	q = l + 8
	r = l
	goto U
V:
	m.StepsLeft = b - 1
	bu = Fn7606(m, q)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		W = q
		X = 0
		goto g
	}
	U = bu
	goto W
X:
	s = U
	goto Y
Z:
	E = 1
	m.StepsLeft = b - 1
	by = Fn6087(m, E, s, B)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == E {
		W = s
		X = E
		goto g
	}
	V = by
	goto aa
ab:
	m.G0 = r + 16
	Y = V
	goto f
x:
	n = g
	goto y
z:
	if n != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bN&8 != 0 {
		goto c
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		i = n
		j = c
		k = 3
		goto a
	}
	goto c
C:
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	G = c
ad:
	bY = m.G1
	bZ = m.G1
	if bZ == 2 {
		goto ae
	}
	Z = 0
af:
	if base.B2i32(bY == 0)|base.B2i32(Z == 0) != 0 {
		goto ag
	}
ah:
	b7 = m.G1
	if b7 == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ci = m.G1
	if ci == 1 {
		i = n
		j = c
		k = 4
		goto a
	}
	goto D
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	G = bX
	goto ad
ai:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + aa
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = G
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + aa
	goto h
ae:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	Z = b5
	goto af
ag:
	m.StepsLeft = b - 1
	Fn6630(m, G)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ai
	}
	goto ah
E:
	*(*int32)(unsafe.Add(a, uint32(y+x<<2+204))) = c
	goto F
G:
	cl = m.G1
	if cl == 2 {
		goto aj
	}
	ab = 0
ak:
	cs = m.G1
	if cs == 0 {
		goto al
	}
am:
	cB = m.G1
	aj = 0
	if base.B2i32(cB == aj)|base.B2i32(ab == aj) != 0 {
		goto an
	}
ao:
	cD = m.G1
	if cD == 0 {
		goto ap
	}
i:
	cJ = m.G1
	if cJ == 1 {
		i = n
		j = c
		k = 5
		goto a
	}
	goto H
aq:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ak
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	goto i
aj:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	ab = cr
	goto ak
al:
	ct = m.G0
	h = ct - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&30 != 2 {
		goto j
	}
	if ac&4096 != 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	o = cu
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = o | 4096
	if ad == o {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == t {
		goto as
	}
	ae = t
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if o != t {
		o = t
		goto ar
	}
j:
	af = *(*int32)(unsafe.Add(a, _consts[43]))
	if af == 0 {
		goto au
	}
	e = af
av:
	u = *(*int32)(unsafe.Add(a, uint32(e+132)))
	cx = *(*int32)(unsafe.Add(a, uint32(e+136)))
	if u != cx {
		goto aw
	}
	ah = e + 128
	cz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if u != 0 {
		goto ax
	}
	H = 64
ay:
	m.StepsLeft = b - 1
	I = Fn9851(m, cz, H<<2)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e+136))) = H
	*(*int32)(unsafe.Add(a, uint32(ah))) = I
	cA = *(*int32)(unsafe.Add(a, uint32(e+132)))
	J = cA
	ai = I
az:
	*(*int32)(unsafe.Add(a, uint32(e+132))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(ai+J<<2))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 8
d:
	m.G0 = h + 16
	goto i
as:
	ae = ad
	goto at
au:
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ag
	cv = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	e = cw
	goto av
aw:
	cy = *(*int32)(unsafe.Add(a, uint32(e+128)))
	J = u
	ai = cy
	goto az
ax:
	H = u << 1
	goto ay
an:
	ak = 0
	m.StepsLeft = b - 1
	Fn4013(m, 16778800, ak)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aq
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, O, P, Q, R, S, c, T, U, V, W, X, Y, q, h, g int32
	var r, s, t, Z, aa, ab, ac, ad, ae, af, n, ag, u, o, ah, ai int32
	var v, w, aj, x, ak, y, z, A, i, d, B, C, j, al, D, E int32
	var k, am, F, an, ao, G, ap, aq, H, ar, l, as, at, au, I, av int32
	var p, aw, J, ax, ay, K, az, L, N, aA, aB, aC, aD, aE, aF, e int32
	var aG, aH, aI int32
	f = 0
	O = m.G1
	if O == 2 {
		goto b
	}
	q = l0
	h = l1
	g = l2
	r = f
	s = f
	t = f
c:
	Z = m.G1
	if Z == 2 {
		goto d
	}
	n = f
e:
	ag = m.G1
	if ag == 0 {
		goto f
	}
	z = f
	A = s
	i = t
g:
	d = q
	B = z
	C = r
	j = A
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = m.G1
	if al == 0 {
		goto i
	}
	E = B
	k = C
j:
	am = m.G1
	F = 0
	if k&base.B2i32(am == F) == F {
		goto k
	}
	J = d
l:
	ax = m.G1
	if ax == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = T
	h = U
	g = V
	r = Y
	s = W
	t = X
	goto c
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = N
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 24
	m.StepsLeft = b
	return 0
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	n = af
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(g+4)))
	o = 8
	ah = *(*int32)(unsafe.Add(a, uint32(u+o)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+o)))
	v = *(*int32)(unsafe.Add(a, uint32(ai+o)))
	w = v + 20
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	x = aj & 1
	if x != 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	y = ak
o:
	z = x
	A = y
	i = u
	goto g
n:
	y = w
	goto o
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	E = D
	k = base.B2i32(D == 3)
	goto j
k:
	an = m.G1
	if an == 0 {
		goto p
	}
q:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(n == G) != 0 {
		goto r
	}
	H = d
s:
	ar = m.G1
	if ar == 0 {
		goto t
	}
	l = H
u:
	as = m.G1
	if as == 0 {
		goto v
	}
w:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
	p = l
y:
	aw = m.G1
	if aw == 0 {
		goto z
	}
	J = p
	goto l
p:
	if E != 0 {
		l = d
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 4793
	goto q
r:
	m.StepsLeft = b - 1
	ap = Fn8913(m, d, h, g)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		L = d
		N = 0
		goto a
	}
	H = ap
	goto s
t:
	m.StepsLeft = b
	return 10
v:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 4794
	goto w
x:
	m.StepsLeft = b - 1
	au = Fn8914(m, l, h, g)
	a = m.M
	b = m.StepsLeft
	I = 1
	av = m.G1
	if av == I {
		L = l
		N = I
		goto a
	}
	p = au
	goto y
z:
	m.StepsLeft = b
	return p
m:
	ay = *(*int32)(unsafe.Add(a, uint32(j+4)))
	K = ay + 20
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	d = J
	B = K
	C = k
	j = az
	goto h
}
func Fn8973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, O, P, Q, R, S, d, T, U, V, W, X, Y, Z, aa, h int32
	var f, b, i, l, j, n, o, ab, ac, ad, ae, af, ag, ah, p, ai int32
	var z, aj, ak, g, A, al, am, an, B, q, r, C, ao, ap, aq, ar int32
	var s, t, u, v, w, x, y, as, at, D, au, E, av, F, G, H int32
	var I, J, K, L, N, aw, ax, ay, az, aA, aB, e, aC, aD, aE int32
	k = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	h = l0
	f = l1
	b = l2
	i = l3
	l = l4
	j = l5
	n = k
	o = k
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	p = k
f:
	ai = m.G1
	z = 0
	if base.B2i32(ai == z)|base.B2i32(p == z) != 0 {
		goto g
	}
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	s = f
	t = b
	u = i
	v = l
	w = j
	x = n
	y = o
j:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(p == 1) != 0 {
		goto k
	}
	E = h
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 32
	S = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+28))
	h = T
	f = U
	b = V
	i = W
	l = X
	j = Y
	n = aa
	o = Z
	goto d
a:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = N
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = K
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 32
	m.StepsLeft = c
	return 0
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	p = ah
	goto f
g:
	m.StepsLeft = c - 1
	Fn8908(m, f, b, i, -3)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		F = f
		G = b
		H = i
		I = l
		J = j
		K = n
		L = o
		N = 0
		goto a
	}
	goto h
i:
	g = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if g != 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(f+4)))
	B = *(*int32)(unsafe.Add(a, uint32(b+16)))
	q = B
	r = an - B<<2
b:
	C = j & -4
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	aq = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(b+16)))
	s = q
	t = ar
	u = r
	v = ao
	w = C
	x = aq
	y = ap
	goto j
n:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A&8192 == 0 {
		al = *(*int32)(unsafe.Add(a, uint32(g+12)))
		am = *(*int32)(unsafe.Add(a, uint32(g+20)))
		q = al
		r = am
		goto b
	}
	q = int32(uint32(A)>>15) & 127
	r = g + 12
	goto b
k:
	m.StepsLeft = c - 1
	at = Fn8634(m, h, w, v, s, u, y, x, 0, t)
	a = m.M
	c = m.StepsLeft
	D = 1
	au = m.G1
	if au == D {
		F = s
		G = t
		H = u
		I = v
		J = w
		K = x
		L = y
		N = D
		goto a
	}
	E = at
	goto l
m:
	m.StepsLeft = c
	return E
}
func Fn9012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, X, Y, Z, aa, ab, c, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var h, D, b, k, l, n, o, p, q, al, am, an, ao, ap, aq, ar int32
	var r, as, at, i, au, av, s, t, E, F, G, aw, H, I, ax, j int32
	var u, ay, J, K, az, aA, g, v, aB, aC, aD, aE, aF, aG, aH, aI int32
	var w, x, y, z, A, B, C, aJ, aK, L, aL, N, aM, O, P, Q int32
	var R, S, T, U, V, W, aN, aO, aP, aQ, aR, aS, d, aT, aU, aV int32
	f = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	h = l0
	D = l1
	b = l2
	k = l3
	l = f
	n = f
	o = f
	p = f
	q = f
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	r = f
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	i = D
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	j = h
	u = i
j:
	ay = m.G1
	J = 0
	if base.B2i32(ay == J)|base.B2i32(r == J) != 0 {
		goto k
	}
l:
	aA = m.G1
	if aA == 0 {
		goto m
	}
	g = j
	v = u
a:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	w = v
	x = b
	y = l
	z = n
	A = o
	B = p
	C = q
o:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
	N = g
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 36
	ab = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	h = ac
	D = ad
	b = ae
	k = af
	l = ak
	n = ag
	o = ah
	p = ai
	q = aj
	goto d
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = W
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = R
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 36
	m.StepsLeft = e
	return 0
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	r = ar
	goto f
g:
	at = *(*int32)(unsafe.Add(a, _consts[43]))
	i = at
	goto h
i:
	if i != 0 {
		g = h
		v = i
		goto a
	}
	av = m.G0
	s = 16
	t = av - s
	m.G0 = t
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = E
	F = *(*int32)(unsafe.Add(a, uint32(E+28)))
	G = *(*int32)(unsafe.Add(a, uint32(F+12)))
	aw = *(*int32)(unsafe.Add(a, uint32(F+s)))
	H = *(*int32)(unsafe.Add(a, uint32(aw+32)))
	m.G0 = t + s
	I = base.B2i32(H == G)
	if H == G {
		g = h
		v = I
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[73]))
	j = ax
	u = I
	goto j
k:
	K = 0
	m.StepsLeft = e - 1
	Fn3993(m, j, 16820765, K)
	a = m.M
	e = m.StepsLeft
	az = m.G1
	if az == 1 {
		O = j
		P = u
		Q = b
		R = l
		S = n
		T = o
		U = p
		V = q
		W = K
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aF = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aH = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+24)))
	w = aC
	x = aI
	y = aH
	z = aD
	A = aE
	B = aF
	C = aG
	goto o
p:
	m.StepsLeft = e - 1
	aK = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, w, z, A, B, C, y, x)
	a = m.M
	e = m.StepsLeft
	L = 1
	aL = m.G1
	if aL == L {
		O = g
		P = w
		Q = x
		R = y
		S = z
		T = A
		U = B
		V = C
		W = L
		goto b
	}
	N = aK
	goto q
r:
	m.StepsLeft = e
	return N
}
func Fn9032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, F, G, H, I, J, b, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, g, t, c, h, u, v, w, x, y, z, A, B, X int32
	var Y, Z, aa, ab, ac, ad, C, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, i, j, k, l, n, o, p, q, r, s, ap, D, aq, ar int32
	var E, as, at, au, av, aw, ax, ay, d, az, aA, aB int32
	e = 0
	F = m.G1
	if F == 2 {
		goto a
	}
	g = l0
	t = l1
	c = l2
	h = l3
	u = e
	v = e
	w = e
	x = e
	y = e
	z = e
	A = e
	B = e
b:
	X = m.G1
	if X == 2 {
		goto c
	}
	C = e
d:
	ae = m.G1
	if ae == 0 {
		goto e
	}
	i = t
	j = c
	k = u
	l = v
	n = w
	o = x
	p = y
	q = z
	r = A
	s = B
f:
	ap = m.G1
	D = 0
	if base.B2i32(ap == D)|base.B2i32(C == D) != 0 {
		goto g
	}
	E = g
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 48
	J = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = K
	t = L
	c = N
	h = O
	u = W
	v = P
	w = Q
	x = R
	y = S
	z = T
	A = U
	B = V
	goto b
j:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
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
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = k
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 48
	m.StepsLeft = f
	return 0
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	C = ad
	goto d
e:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = *(*int32)(unsafe.Add(a, uint32(c+20)))
	al = *(*int32)(unsafe.Add(a, uint32(c+24)))
	am = *(*int32)(unsafe.Add(a, uint32(c+28)))
	an = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+36)))
	i = af
	j = ao
	k = an
	l = ag
	n = ah
	o = ai
	p = aj
	q = ak
	r = al
	s = am
	goto f
g:
	m.StepsLeft = f - 1
	aq = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, r, s, k, j)
	a = m.M
	f = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto j
	}
	E = aq
	goto h
i:
	m.StepsLeft = f
	return E
}
func Fn9086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, H, I, J, K, L, d, N, O, P, Q, R, S, T, h, f int32
	var j, r, k, s, l, U, V, W, X, Y, Z, aa, t, ab, ac, u int32
	var i, ad, v, ae, af, w, ag, x, y, ah, z, n, o, p, ai, A int32
	var aj, ak, al, am, an, B, ao, ap, c, C, aq, ar, q, as, at, au int32
	var av, aw, ax, ay, az, D, aA, aB, aC, aD, aE, aF, aG, aH, aI, E int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, F, aU, G, aV, aW int32
	var aX, aY, aZ, a0, e, a1, a2, a3 int32
	g = 0
	H = m.G1
	if H == 2 {
		goto e
	}
	h = l0
	f = l1
	j = l2
	r = g
	k = g
	s = g
	l = g
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	t = g
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	i = r
j:
	ad = m.G1
	if ad == 0 {
		goto k
	}
	v = k
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	n = v
	o = s
	p = l
n:
	ai = m.G1
	A = 0
	if base.B2i32(ai == A)|base.B2i32(t == A) != 0 {
		goto o
	}
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
a:
	aS = m.G1
	if aS == 0 {
		goto r
	}
c:
	aT = m.G1
	if aT == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 28
	L = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h = N
	f = O
	j = R
	r = T
	k = P
	s = S
	l = Q
	goto f
u:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 28
	m.StepsLeft = b
	return
g:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	t = aa
	goto h
i:
	ac = m.G0
	u = ac - 16
	m.G0 = u
	i = u
	goto j
k:
	if k != 0 {
		goto c
	}
	v = f + 40
	goto l
m:
	if l != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h+184)))
	if af == 0 {
		goto a
	}
	w = f + 168
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if ag == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	y = x + 28
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[74]))) = 0
	n = w
	o = z + 112
	p = y
	goto n
o:
	aj = m.G1
	if aj == 2 {
		goto v
	}
	c = o
	C = 0
w:
	aq = m.G0
	ar = m.G1
	if ar != 0 {
		goto x
	}
	q = aq
y:
	as = m.G1
	at = m.G1
	if at == 2 {
		goto z
	}
	D = 0
A:
	if base.B2i32(as == 0)|base.B2i32(D == 0) != 0 {
		goto B
	}
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aM = m.G1
	if aM == 1 {
		goto u
	}
	goto p
E:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = q
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 8
	goto d
v:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 8
	an = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	ap = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = ao
	C = ap
	goto w
x:
	q = C
	goto y
z:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	D = az
	goto A
B:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	switch aA {
	case 0:
		goto F
	case 1:
		goto G
	default:
	case 3:
		goto H
	}
	m.StepsLeft = b - 1
	Fn9753(m, 16982940, 16908789, 108, 16851700)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aB = m.G1
	if aB == 1 {
		goto E
	}
	goto C
F:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 24584
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[79])) = c
	m.StepsLeft = b - 1
	Fn9862(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
H:
	m.StepsLeft = b - 1
	Fn9863(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = 2
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
	goto b
G:
	m.StepsLeft = b - 1
	Fn9863(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = 2
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
	goto b
D:
	m.G0 = q
	goto d
q:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+24)))
	aQ = m.G0
	*(*int32)(unsafe.Add(a, uint32(aP+104))) = aQ - 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if aR != 0 {
		goto I
	}
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = h
	goto c
s:
	F = f + 48
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aU + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	m.G0 = i + 16
	goto t
}
func Fn9384(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, J, K, L, N, O, c, P, Q, R, S, T, U, g, j, n int32
	var v, w, x, V, W, X, Y, Z, aa, ab, y, ac, ad, d, z, e int32
	var o, ae, A, k, h, B, p, C, af, D, E, q, F, r, s, l int32
	var t, u, ag, G, ah, ai, aj, ak, al, am, an, ao, f, ap, aq, ar int32
	var as, H, I, at int64
	i = 0
	J = m.G1
	if J == 2 {
		goto a
	}
	g = l0
	j = l1
	n = l2
	v = i
	w = i
	x = i
b:
	V = m.G1
	if V == 2 {
		goto c
	}
	y = i
d:
	ac = m.G1
	if ac == 0 {
		goto e
	}
	r = g
	s = j
	l = v
	t = w
	u = x
f:
	ag = m.G1
	G = 0
	if base.B2i32(ag == G)|base.B2i32(y == G) != 0 {
		goto g
	}
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 24
	O = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = P
	j = U
	n = Q
	v = R
	w = S
	x = T
	goto b
k:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 24
	m.StepsLeft = b
	return
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = ab
	goto d
e:
	ad = m.G0
	d = ad - 16
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(j+8)))
	e = *(*int32)(unsafe.Add(a, uint32(j+4)))
	o = z - e
	ae = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if e == z {
		goto l
	}
	A = 0
	k = e
	h = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < 8 {
		goto n
	}
	B = 8
	as = *(*int64)(unsafe.Add(a, uint32(k)))
	H = as ^ base.I64_extend_i32_u(A)*72340172838076673
	I = -9187201950435737472
	if (72340172838076672-H|H)&I == I {
		k = k + B
		h = h - B
		goto m
	}
o:
	p = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = p + k
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if af == A {
		E = C
		goto q
	}
	D = p + 1
	if h != D {
		p = D
		goto p
	}
r:
	E = 0
q:
	q = E
s:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	if q != 0 {
		goto t
	}
	F = o
u:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	at = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = at
	r = g + 276
	s = g + 4
	l = d
	t = o
	u = e - ae
	goto f
l:
	q = 0
	goto s
n:
	if h == 0 {
		goto r
	}
	goto o
t:
	F = q - e
	goto u
g:
	m.StepsLeft = b - 1
	Fn9231(m, s, r, u, t, n, l)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto k
	}
	goto h
i:
	m.G0 = l + 16
	goto j
}
func Fn9396(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, W, X, Y, Z, aa, f, ab, ac, ad, ae, af, c, n, D, s int32
	var t, ag, ah, ai, aj, ak, al, am, o, an, ao, p, ap, aq, g, q int32
	var ar, E, as, F, at, au, av, aw, ax, G, ay, az, h, i, aA, aB int32
	var aC, aD, aE, aF, aG, H, aH, u, aI, I, aJ, aK, J, aL, aM, aN int32
	var aO, aP, aQ, aR, K, aS, aT, aU, aV, aW, aX, aY, aZ, L, d, N int32
	var a0, a1, O, r, j, a2, P, a3, Q, a4, a5, a6, a7, a8, a9, ba int32
	var R, bb, bc, bd, be, bf, bg, bh, S, bi, bj, e, v, bk, T, bl int32
	var bm, bn, bo, bp, bq, br, bs, U, bt, bu, bv, bw, bx, V, by, bz int32
	var bA, w, x, bB, bC, bD, y, z, A, B, C, bE, bF, bG, bH, bI int32
	var bJ, k, bK, bL, bM int32
	_ = bl
	l = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	c = l0
	n = l1
	D = l
	s = l
	t = l
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	o = l
g:
	an = m.G1
	if an == 0 {
		goto h
	}
	p = D
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	g = p
	q = t
k:
	ar = m.G1
	if q != 0 {
		goto l
	}
	E = 1
m:
	if E != 0 {
		goto n
	}
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
b:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	L = g
r:
	d = L
	N = q
s:
	a0 = m.G1
	if a0 == 0 {
		goto t
	}
	r = s
	j = N
u:
	a2 = m.G1
	if r != 0 {
		goto v
	}
	P = 1
w:
	if P != 0 {
		goto x
	}
y:
	bA = m.G1
	if bA == 0 {
		goto z
	}
	w = c
	x = r
A:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
C:
	bD = m.G1
	if bD == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
d:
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
	c = ab
	n = ac
	D = ad
	s = af
	t = ae
	goto e
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = C
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = A
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	m.StepsLeft = b
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	o = am
	goto g
h:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	p = ao
	goto i
j:
	if p != 0 {
		d = p
		N = t
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+428)))
	g = c + 424
	q = aq
	goto k
l:
	E = ar
	goto m
n:
	as = m.G1
	F = 0
	if base.B2i32(as == F)|base.B2i32(o == F) != 0 {
		goto F
	}
G:
	aW = m.G1
	if aW == 0 {
		goto b
	}
	goto o
F:
	at = m.G1
	if at == 2 {
		goto H
	}
	h = g
	i = 16
I:
	aA = m.G1
	if aA == 2 {
		goto J
	}
	H = 0
K:
	aH = m.G1
	if aH == 0 {
		goto L
	}
	u = h
M:
	aI = m.G1
	I = 0
	if base.B2i32(aI == I)|base.B2i32(H == I) != 0 {
		goto N
	}
	J = i
O:
	aL = m.G1
	if aL == 0 {
		goto P
	}
c:
	aV = m.G1
	if aV == 1 {
		y = c
		z = g
		A = s
		B = q
		C = 0
		goto a
	}
	goto G
H:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 8
	ax = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	az = *(*int32)(unsafe.Add(a, uint32(G)+4))
	h = ay
	i = az
	goto I
Q:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = i
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	goto c
J:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	H = aG
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+4))) = i
	u = h + 8
	goto M
N:
	m.StepsLeft = b - 1
	aJ = Fn4592(m, i)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto Q
	}
	J = aJ
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto b
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(c+200)))
	L = aZ
	goto r
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+204)))
	O = a1 - 1
	r = base.B2i32(uint32(d) <= uint32(O))
	j = O
	goto u
v:
	P = a2
	goto w
x:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(o == 1) != 0 {
		goto R
	}
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
	goto y
R:
	Q = 0
	a4 = m.G1
	if a4 == 2 {
		goto U
	}
	R = Q
V:
	bb = m.G1
	if bb == 2 {
		goto W
	}
	S = Q
X:
	bi = m.G1
	if bi == 0 {
		goto Y
	}
	v = R
Z:
	bk = m.G1
	T = 0
	if base.B2i32(bk == T)|base.B2i32(S == T) != 0 {
		goto aa
	}
ab:
	bn = m.G1
	if bn == 0 {
		goto ac
	}
ad:
	V = 1
	by = m.G1
	if by == V {
		y = c
		z = d
		A = r
		B = j
		C = V
		goto a
	}
	goto S
U:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	R = ba
	goto V
ae:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + U
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = v
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + U
	goto ad
W:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	S = bh
	goto X
Y:
	bj = m.G0
	e = bj - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 10027
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16875555
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(e))) = 16788113
	v = e
	goto Z
aa:
	m.StepsLeft = b - 1
	bl = Fn9809(m, 18694048, 17011899, v)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto ae
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	w = c + 424
	x = j - d
	goto A
B:
	m.StepsLeft = b - 1
	Fn9192(m, w, d, x)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		y = w
		z = d
		A = x
		B = j
		C = 2
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	goto E
}
func Fn9623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, Z, aa, ab, ac, ad, j, ae, af, ag, ah, c, e, v, w, ai int32
	var aj, ak, al, am, an, ao, n, ap, aq, x, y, ar, z, as, A, k int32
	var d, B, at, f, au, C, av, aw, o, ax, ay, D, p, az, E, F int32
	var aA, G, H, aB, q, I, aC, aD, J, aE, aF, aG, r, aH, s, aI int32
	var aJ, aK, aL, aM, K, aN, aO, g, L, aP, aQ, aR, aS, aT, aU, aV int32
	var t, aW, aX, N, h, O, aY, aZ, P, a0, a1, a2, a3, u, a4, Q int32
	var a5, a6, R, S, a7, a8, a9, ba, bb, bc, T, bd, be, bf, U, bg int32
	var bh, V, W, X, Y, bi, bj, bk, bl, bm, bn, l, bo, bp, bq int32
	i = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	c = l0
	e = l1
	v = i
	w = i
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	n = i
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	k = v
	d = w
	B = i
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	f = e
l:
	au = m.G1
	C = 0
	if base.B2i32(au == C)|base.B2i32(n == C) != 0 {
		goto m
	}
	o = k
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
p:
	D = f
	p = o
q:
	az = m.G1
	if az == 0 {
		goto r
	}
	E = D
	F = p
s:
	aA = m.G1
	if aA == 0 {
		goto t
	}
	r = c
u:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = ae
	e = af
	v = ah
	w = ag
	goto f
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = Y
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = X
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 16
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
	n = ao
	goto h
i:
	aq = m.G0
	x = 16
	y = aq - x
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(c+x))) = 1
	m.StepsLeft = b - 1
	ar = Fn9308(m, 18088788, 3, c+40)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto b
	}
	z = int32(*(*int8)(unsafe.Add(a, _consts[80])))
	if 51 <= z {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 1
b:
	A = 2
	k = A
	d = y
	B = base.B2i32(e != A)
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 4
	goto b
y:
	if z != 51 {
		goto c
	}
	as = int32(*(*int8)(unsafe.Add(a, _consts[81])))
	if 50 < as {
		goto c
	}
	goto z
k:
	if base.B2i32(B == 0)&base.B2i32(l2 == 2) != 0 {
		D = e
		p = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	f = d + 4
	goto l
m:
	m.StepsLeft = b - 1
	av = Fn4148(m, 5035, f, d)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		V = c
		W = f
		X = k
		Y = 0
		goto a
	}
	o = av
	goto n
o:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay != 0 {
		E = f
		F = o
		goto s
	}
	goto p
r:
	m.G0 = d + 16
	m.StepsLeft = b
	return p
t:
	G = 0
	H = c + 32
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if aB != 0 {
		goto A
	}
B:
	aF = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn4615(m, aF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, c)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aG
	goto u
A:
	q = G
	I = G
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+q+4)))
	m.StepsLeft = b - 1
	Fn4615(m, aD)
	a = m.M
	b = m.StepsLeft
	J = I + 1
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(J) < uint32(aE) {
		q = q + 12
		I = J
		goto C
	}
	goto B
v:
	s = 0
	aI = m.G1
	if aI == 2 {
		goto D
	}
	g = r
	L = s
E:
	aP = m.G1
	if aP == 2 {
		goto F
	}
	t = s
G:
	aW = m.G1
	if aW == 0 {
		goto H
	}
	h = L
	O = s
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
K:
	aZ = m.G1
	P = 0
	if base.B2i32(aZ == P)|base.B2i32(t == P) != 0 {
		goto L
	}
M:
	a1 = m.G1
	if a1 == 0 {
		goto N
	}
O:
	a2 = m.G1
	if a2 == 0 {
		goto P
	}
	u = h
Q:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(t == 1) != 0 {
		goto R
	}
S:
	a6 = m.G1
	if a6 == 0 {
		goto T
	}
U:
	U = 1
	bg = m.G1
	if bg == U {
		V = r
		W = E
		X = F
		Y = U
		goto a
	}
	goto w
D:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 8
	aM = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	aO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	g = aN
	L = aO
	goto E
d:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = S
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(T))) = g
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 8
	goto U
F:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	t = aV
	goto G
H:
	aX = m.G0
	N = aX - 16
	m.G0 = N
	h = N
	O = base.B2i32(4294967287 < uint32(g-9))
	goto I
J:
	if O != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	goto K
L:
	m.StepsLeft = b - 1
	Fn4013(m, 16905361, h)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		R = h
		S = 0
		goto d
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	a3 = Fn4127(m)
	a = m.M
	b = m.StepsLeft
	u = a3
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4142(m, u, g)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a5 = m.G1
	if a5 == Q {
		R = u
		S = Q
		goto d
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9718(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, y, z, A, B, C, h, D, E, F, c, n, o, G, H, I int32
	var J, K, L, N, p, O, P, i, j, d, Q, q, R, S, T, U int32
	var V, r, W, X, e, k, Y, Z, aa, ab, ac, ad, ae, af, s, ag int32
	var ah, t, ai, aj, ak, al, am, an, ao, u, ap, aq, ar, v, as, f int32
	var at, w, au, av, aw, ax, ay, az, l, aA, aB, aC int32
	var aD, x int64
	g = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	c = l0
	n = g
	o = g
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	p = g
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	j = n
	d = o
g:
	Q = m.G1
	q = 0
	if base.B2i32(Q == q)|base.B2i32(p == q) != 0 {
		goto h
	}
	f = c
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = D
	n = F
	o = E
	goto c
k:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 12
	m.StepsLeft = b
	return 0
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	p = N
	goto e
f:
	P = m.G0
	i = P - 16
	m.G0 = i
	j = i + 8
	d = i
	goto g
h:
	R = m.G1
	if R == 2 {
		goto l
	}
	e = c
	k = j
m:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto n
	}
	s = 0
o:
	if base.B2i32(Y == 0)|base.B2i32(s == 0) != 0 {
		goto p
	}
	t = e
q:
	ai = m.G1
	if ai == 0 {
		v = t & 65535
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	as = m.G1
	if as == 1 {
		goto k
	}
	f = v
	goto i
l:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = W
	k = X
	goto m
r:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 8
	v = 0
	goto a
n:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = af
	goto o
p:
	m.StepsLeft = b - 1
	ag = m.Wasi_snapshot_preview1.Fd_tell(m, e, k)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto r
	}
	t = ag
	goto q
j:
	if f != 0 {
		goto s
	}
	aD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	x = aD
t:
	m.G0 = d + 16
	m.StepsLeft = b
	return x
s:
	if f == 76 {
		goto u
	}
	w = f
v:
	*(*int32)(unsafe.Add(a, _consts[17])) = w
	x = -1
	goto t
u:
	w = 70
	goto v
}
func Fn9734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ak, al, am, an, ao, c, ap, aq, ar, as, at, d, z, N, O int32
	var j, au, av, aw, ax, ay, az, aA, k, aB, aC, P, e, l, aD, f int32
	var aE, Q, R, aF, aG, A, aH, n, S, aI, aJ, o, p, aK, T, aL int32
	var aM, aN, aO, aP, g, aQ, aR, aS, aT, aU, q, r, s, B, U, aV int32
	var aW, aX, aY, aZ, a0, a1, C, a2, a3, D, t, u, a4, v, a5, V int32
	var W, a6, a7, E, a8, F, a9, ba, X, bb, Y, Z, bc, aa, ab, bd int32
	var be, bf, bg, bh, bi, h, bj, bk, bl, ac, ad, bm, ae, w, af, ag int32
	var bn, ah, G, H, bo, bp, x, bq, br, bs, ai, aj, bt, I, J, K int32
	var L, bu, bv, bw, bx, by, bz, i, bA, bB, bC int32
	y = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	d = l0
	z = l1
	N = l2
	O = y
	j = y
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	k = y
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	e = N
	l = O
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	f = l
k:
	aE = m.G1
	Q = 0
	if base.B2i32(aE == Q)|base.B2i32(k == Q) != 0 {
		goto l
	}
	A = d
m:
	aH = m.G1
	if aH == 0 {
		w = A
		af = f
		ag = j
		goto n
	}
	n = A
	S = f
o:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	o = S
	p = j
q:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	ae = n
s:
	w = ae
	af = o
	ag = p
n:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	G = af
	H = ag
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	x = G
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	ai = x
y:
	aj = ai
z:
	bt = m.G1
	if bt == 0 {
		goto A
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
	c = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = ap
	z = at
	N = aq
	O = ar
	j = as
	goto e
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = L
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = K
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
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
	k = aA
	goto g
h:
	aC = m.G0
	P = aC - 16
	m.G0 = P
	e = P
	l = 0
	goto i
j:
	if l != 0 {
		n = d
		S = l
		goto o
	}
	f = e + 12
	goto k
l:
	R = 1
	m.StepsLeft = b - 1
	aF = Fn9729(m, d, f, 18890516, 18890520, R)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == R {
		I = d
		J = f
		K = j
		L = 0
		goto a
	}
	A = aF
	goto m
p:
	aJ = *(*int32)(unsafe.Add(a, _consts[82]))
	o = e + 12
	p = aJ
	goto q
r:
	T = 0
	aL = m.G1
	if aL == 2 {
		goto B
	}
	q = n
	r = o
	s = 18890516
	B = p
	U = T
C:
	aV = m.G1
	if aV == 2 {
		goto D
	}
	C = T
E:
	a2 = m.G1
	if a2 == 0 {
		goto F
	}
	t = B
	u = U
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	v = t
I:
	a5 = m.G1
	V = 0
	if base.B2i32(a5 == V)|base.B2i32(C == V) != 0 {
		goto J
	}
	E = v
K:
	a8 = m.G1
	if a8 == 0 {
		Z = E
		goto L
	}
	F = E
M:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(C == 1) != 0 {
		goto N
	}
	Y = F
O:
	Z = Y
L:
	bc = m.G1
	if bc == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = 1
	bm = m.G1
	if bm == ad {
		I = n
		J = o
		K = p
		L = ad
		goto a
	}
	ae = ac
	goto s
B:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = aQ
	r = aU
	s = aR
	B = aS
	U = aT
	goto C
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ab
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 20
	ac = 0
	goto b
D:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	C = a1
	goto E
F:
	a3 = m.G0
	D = a3 - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	t = 0
	u = D
	goto G
H:
	if t != 0 {
		F = t
		goto M
	}
	v = u + 12
	goto I
J:
	W = 0
	m.StepsLeft = b - 1
	a6 = Fn9729(m, q, r, s, v, W)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		aa = v
		ab = W
		goto c
	}
	E = a6
	goto K
N:
	m.StepsLeft = b - 1
	ba = Fn9749(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	X = 1
	bb = m.G1
	if bb == X {
		aa = F
		ab = X
		goto c
	}
	Y = ba
	goto O
P:
	m.G0 = u + 16
	ac = Z
	goto b
t:
	ah = -1
	G = ah
	H = base.B2i32(w != ah)
	goto u
v:
	if H != 0 {
		bp = *(*int32)(unsafe.Add(a, _consts[83]))
		x = bp
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 44
	aj = G
	goto z
x:
	m.StepsLeft = b - 1
	br = Fn9719(m, w, x, z)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		I = w
		J = x
		K = H
		L = 2
		goto a
	}
	ai = br
	goto y
A:
	m.G0 = e + 16
	m.StepsLeft = b
	return aj
}
func Fn9735(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ak, al, am, an, ao, c, ap, aq, ar, as, at, d, z, N, O int32
	var k, au, av, aw, ax, ay, az, aA, l, aB, aC, P, n, e, aD, f int32
	var aE, Q, R, aF, aG, A, aH, o, S, aI, aJ, p, q, aK, T, aL int32
	var aM, aN, aO, aP, g, aQ, aR, aS, aT, aU, r, s, t, B, U, aV int32
	var aW, aX, aY, aZ, a0, a1, C, a2, a3, D, u, v, a4, w, a5, V int32
	var W, a6, a7, E, a8, F, a9, ba, X, bb, Y, Z, bc, aa, ab, bd int32
	var be, bf, bg, bh, bi, h, bj, bk, bl, ac, ad, bm, ae, x, af, ag int32
	var bn, ah, G, H, bo, bp, y, bq, br, bs, ai, aj, bt, I, J, K int32
	var L, bu, bv, bw, bx, by, bz, i, bA, bB, bC int32
	j = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	d = l0
	z = l1
	N = j
	O = j
	k = j
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	l = j
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	n = N
	e = O
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	f = n
k:
	aE = m.G1
	Q = 0
	if base.B2i32(aE == Q)|base.B2i32(l == Q) != 0 {
		goto l
	}
	A = d
m:
	aH = m.G1
	if aH == 0 {
		x = A
		af = f
		ag = k
		goto n
	}
	o = A
	S = f
o:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	p = S
	q = k
q:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	ae = o
s:
	x = ae
	af = p
	ag = q
n:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	G = af
	H = ag
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	y = G
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	ai = y
y:
	aj = ai
z:
	bt = m.G1
	if bt == 0 {
		goto A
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
	c = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = ap
	z = at
	N = aq
	O = ar
	k = as
	goto e
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = L
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = K
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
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
	l = aA
	goto g
h:
	aC = m.G0
	P = aC - 16
	m.G0 = P
	n = 0
	e = P
	goto i
j:
	if n != 0 {
		o = d
		S = n
		goto o
	}
	f = e + 12
	goto k
l:
	R = 1
	m.StepsLeft = b - 1
	aF = Fn9729(m, d, f, 18890516, 18890520, R)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == R {
		I = d
		J = f
		K = k
		L = 0
		goto a
	}
	A = aF
	goto m
p:
	aJ = *(*int32)(unsafe.Add(a, _consts[82]))
	p = e + 12
	q = aJ
	goto q
r:
	T = 0
	aL = m.G1
	if aL == 2 {
		goto B
	}
	r = o
	s = p
	t = 18890516
	B = q
	U = T
C:
	aV = m.G1
	if aV == 2 {
		goto D
	}
	C = T
E:
	a2 = m.G1
	if a2 == 0 {
		goto F
	}
	u = B
	v = U
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	w = u
I:
	a5 = m.G1
	V = 0
	if base.B2i32(a5 == V)|base.B2i32(C == V) != 0 {
		goto J
	}
	E = w
K:
	a8 = m.G1
	if a8 == 0 {
		Z = E
		goto L
	}
	F = E
M:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(C == 1) != 0 {
		goto N
	}
	Y = F
O:
	Z = Y
L:
	bc = m.G1
	if bc == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = 1
	bm = m.G1
	if bm == ad {
		I = o
		J = p
		K = q
		L = ad
		goto a
	}
	ae = ac
	goto s
B:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = aQ
	s = aU
	t = aR
	B = aS
	U = aT
	goto C
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ab
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 20
	ac = 0
	goto b
D:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	C = a1
	goto E
F:
	a3 = m.G0
	D = a3 - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	u = 0
	v = D
	goto G
H:
	if u != 0 {
		F = u
		goto M
	}
	w = v + 12
	goto I
J:
	W = 0
	m.StepsLeft = b - 1
	a6 = Fn9729(m, r, s, t, w, W)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		aa = w
		ab = W
		goto c
	}
	E = a6
	goto K
N:
	m.StepsLeft = b - 1
	ba = Fn9749(m, r, s, t)
	a = m.M
	b = m.StepsLeft
	X = 1
	bb = m.G1
	if bb == X {
		aa = F
		ab = X
		goto c
	}
	Y = ba
	goto O
P:
	m.G0 = v + 16
	ac = Z
	goto b
t:
	ah = -1
	G = ah
	H = base.B2i32(x != ah)
	goto u
v:
	if H != 0 {
		bp = *(*int32)(unsafe.Add(a, _consts[83]))
		y = bp
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 44
	aj = G
	goto z
x:
	m.StepsLeft = b - 1
	br = Fn9719(m, x, y, z)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		I = x
		J = y
		K = H
		L = 2
		goto a
	}
	ai = br
	goto y
A:
	m.G0 = e + 16
	m.StepsLeft = b
	return aj
}
func Fn9738(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ak, al, am, an, ao, c, ap, aq, ar, as, at, d, z, N, O int32
	var k, au, av, aw, ax, ay, az, aA, l, aB, aC, P, n, e, aD, f int32
	var aE, Q, R, aF, aG, A, aH, o, S, aI, aJ, p, q, aK, T, aL int32
	var aM, aN, aO, aP, g, aQ, aR, aS, aT, aU, r, s, t, B, U, aV int32
	var aW, aX, aY, aZ, a0, a1, C, a2, a3, D, u, v, a4, w, a5, V int32
	var W, a6, a7, E, a8, F, a9, ba, X, bb, Y, Z, bc, aa, ab, bd int32
	var be, bf, bg, bh, bi, h, bj, bk, bl, ac, ad, bm, ae, x, af, ag int32
	var bn, ah, G, H, bo, bp, y, bq, br, bs, ai, aj, bt, I, J, K int32
	var L, bu, bv, bw, bx, by, bz, i, bA, bB, bC int32
	j = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	d = l0
	z = l1
	N = j
	O = j
	k = j
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	l = j
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	n = N
	e = O
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	f = n
k:
	aE = m.G1
	Q = 0
	if base.B2i32(aE == Q)|base.B2i32(l == Q) != 0 {
		goto l
	}
	A = d
m:
	aH = m.G1
	if aH == 0 {
		x = A
		af = f
		ag = k
		goto n
	}
	o = A
	S = f
o:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	p = S
	q = k
q:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	ae = o
s:
	x = ae
	af = p
	ag = q
n:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	G = af
	H = ag
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	y = G
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	ai = y
y:
	aj = ai
z:
	bt = m.G1
	if bt == 0 {
		goto A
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
	c = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = ap
	z = at
	N = aq
	O = ar
	k = as
	goto e
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = L
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = K
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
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
	l = aA
	goto g
h:
	aC = m.G0
	P = aC - 16
	m.G0 = P
	n = 0
	e = P
	goto i
j:
	if n != 0 {
		o = d
		S = n
		goto o
	}
	f = e + 12
	goto k
l:
	R = 1
	m.StepsLeft = b - 1
	aF = Fn9729(m, d, f, 18890516, 18890520, R)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == R {
		I = d
		J = f
		K = k
		L = 0
		goto a
	}
	A = aF
	goto m
p:
	aJ = *(*int32)(unsafe.Add(a, _consts[82]))
	p = e + 12
	q = aJ
	goto q
r:
	T = 0
	aL = m.G1
	if aL == 2 {
		goto B
	}
	r = o
	s = p
	t = 18890516
	B = q
	U = T
C:
	aV = m.G1
	if aV == 2 {
		goto D
	}
	C = T
E:
	a2 = m.G1
	if a2 == 0 {
		goto F
	}
	u = B
	v = U
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	w = u
I:
	a5 = m.G1
	V = 0
	if base.B2i32(a5 == V)|base.B2i32(C == V) != 0 {
		goto J
	}
	E = w
K:
	a8 = m.G1
	if a8 == 0 {
		Z = E
		goto L
	}
	F = E
M:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(C == 1) != 0 {
		goto N
	}
	Y = F
O:
	Z = Y
L:
	bc = m.G1
	if bc == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = 1
	bm = m.G1
	if bm == ad {
		I = o
		J = p
		K = q
		L = ad
		goto a
	}
	ae = ac
	goto s
B:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = aQ
	s = aU
	t = aR
	B = aS
	U = aT
	goto C
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ab
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 20
	ac = 0
	goto b
D:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	C = a1
	goto E
F:
	a3 = m.G0
	D = a3 - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	u = 0
	v = D
	goto G
H:
	if u != 0 {
		F = u
		goto M
	}
	w = v + 12
	goto I
J:
	W = 0
	m.StepsLeft = b - 1
	a6 = Fn9729(m, r, s, t, w, W)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		aa = w
		ab = W
		goto c
	}
	E = a6
	goto K
N:
	m.StepsLeft = b - 1
	ba = Fn9749(m, r, s, t)
	a = m.M
	b = m.StepsLeft
	X = 1
	bb = m.G1
	if bb == X {
		aa = F
		ab = X
		goto c
	}
	Y = ba
	goto O
P:
	m.G0 = v + 16
	ac = Z
	goto b
t:
	ah = -1
	G = ah
	H = base.B2i32(x != ah)
	goto u
v:
	if H != 0 {
		bp = *(*int32)(unsafe.Add(a, _consts[83]))
		y = bp
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 44
	aj = G
	goto z
x:
	m.StepsLeft = b - 1
	br = Fn9721(m, x, y, z, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		I = x
		J = y
		K = H
		L = 2
		goto a
	}
	ai = br
	goto y
A:
	m.G0 = e + 16
	m.StepsLeft = b
	return aj
}
func Fn9739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, al, am, an, ao, ap, c, aq, ar, as, at, au, d, z, N, O int32
	var k, av, aw, ax, ay, az, aA, aB, l, aC, aD, P, n, e, aE, f int32
	var aF, Q, R, aG, aH, A, aI, o, S, aJ, aK, p, q, aL, T, aM int32
	var aN, aO, aP, aQ, g, aR, aS, aT, aU, aV, r, s, t, B, U, aW int32
	var aX, aY, aZ, a0, a1, a2, C, a3, a4, D, u, v, a5, w, a6, V int32
	var W, a7, a8, E, a9, F, ba, bb, X, bc, Y, Z, bd, aa, ab, be int32
	var bf, bg, bh, bi, bj, h, bk, bl, bm, ac, ad, bn, ae, x, af, ag int32
	var bo, ah, G, H, bp, bq, y, br, ai, bs, bt, aj, ak, bu, I, J int32
	var K, L, bv, bw, bx, by, bz, bA, i, bB, bC, bD int32
	j = 0
	al = m.G1
	if al == 2 {
		goto d
	}
	d = l0
	z = l1
	N = j
	O = j
	k = j
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	l = j
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	n = N
	e = O
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	f = n
k:
	aF = m.G1
	Q = 0
	if base.B2i32(aF == Q)|base.B2i32(l == Q) != 0 {
		goto l
	}
	A = d
m:
	aI = m.G1
	if aI == 0 {
		x = A
		af = f
		ag = k
		goto n
	}
	o = A
	S = f
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	p = S
	q = k
q:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	ae = o
s:
	x = ae
	af = p
	ag = q
n:
	bo = m.G1
	if bo == 0 {
		goto t
	}
	G = af
	H = ag
u:
	bp = m.G1
	if bp == 0 {
		goto v
	}
	y = G
w:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	aj = y
y:
	ak = aj
z:
	bu = m.G1
	if bu == 0 {
		goto A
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
	c = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = aq
	z = au
	N = ar
	O = as
	k = at
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = L
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = K
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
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
	l = aB
	goto g
h:
	aD = m.G0
	P = aD - 16
	m.G0 = P
	n = 0
	e = P
	goto i
j:
	if n != 0 {
		o = d
		S = n
		goto o
	}
	f = e + 12
	goto k
l:
	R = 1
	m.StepsLeft = b - 1
	aG = Fn9729(m, d, f, 18890516, 18890520, R)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == R {
		I = d
		J = f
		K = k
		L = 0
		goto a
	}
	A = aG
	goto m
p:
	aK = *(*int32)(unsafe.Add(a, _consts[82]))
	p = e + 12
	q = aK
	goto q
r:
	T = 0
	aM = m.G1
	if aM == 2 {
		goto B
	}
	r = o
	s = p
	t = 18890516
	B = q
	U = T
C:
	aW = m.G1
	if aW == 2 {
		goto D
	}
	C = T
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	u = B
	v = U
G:
	a5 = m.G1
	if a5 == 0 {
		goto H
	}
	w = u
I:
	a6 = m.G1
	V = 0
	if base.B2i32(a6 == V)|base.B2i32(C == V) != 0 {
		goto J
	}
	E = w
K:
	a9 = m.G1
	if a9 == 0 {
		Z = E
		goto L
	}
	F = E
M:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(C == 1) != 0 {
		goto N
	}
	Y = F
O:
	Z = Y
L:
	bd = m.G1
	if bd == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = 1
	bn = m.G1
	if bn == ad {
		I = o
		J = p
		K = q
		L = ad
		goto a
	}
	ae = ac
	goto s
B:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = aR
	s = aV
	t = aS
	B = aT
	U = aU
	goto C
c:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ab
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	ac = 0
	goto b
D:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	C = a2
	goto E
F:
	a4 = m.G0
	D = a4 - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	u = 0
	v = D
	goto G
H:
	if u != 0 {
		F = u
		goto M
	}
	w = v + 12
	goto I
J:
	W = 0
	m.StepsLeft = b - 1
	a7 = Fn9729(m, r, s, t, w, W)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		aa = w
		ab = W
		goto c
	}
	E = a7
	goto K
N:
	m.StepsLeft = b - 1
	bb = Fn9749(m, r, s, t)
	a = m.M
	b = m.StepsLeft
	X = 1
	bc = m.G1
	if bc == X {
		aa = F
		ab = X
		goto c
	}
	Y = bb
	goto O
P:
	m.G0 = v + 16
	ac = Z
	goto b
t:
	ah = -1
	G = ah
	H = base.B2i32(x != ah)
	goto u
v:
	if H != 0 {
		bq = *(*int32)(unsafe.Add(a, _consts[83]))
		y = bq
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 44
	ak = G
	goto z
x:
	ai = 1
	m.StepsLeft = b - 1
	bs = Fn9721(m, x, y, z, ai)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == ai {
		I = x
		J = y
		K = H
		L = 2
		goto a
	}
	aj = bs
	goto y
A:
	m.G0 = e + 16
	m.StepsLeft = b
	return ak
}
