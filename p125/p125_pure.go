package p125

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p115"
	"math"
	"unsafe"
)

func Fn1358(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, av, aw, ax, ay, az, G, aA, aB, b, H, aC, aD, aE, aF, aG int32
	var aH, aI, h, aJ, I, aK, i, J, aL, aM, aN, aO, K, aP, aQ, q int32
	var aR, aS, L, N, O, P, aT, r, aU, Q, aV, R, aW, S, g, aX int32
	var s, t, aY, aZ, a0, T, U, V, W, a1, u, a2, X, a3, a4, Y int32
	var Z, aa, ab, a5, v, a6, ac, a7, e, ad, a8, a9, ae, af, ag, ba int32
	var bb, bc, bd, be, j, f, bf, ah, w, bg, bh, ai, bi, bj, aj, ak int32
	var k, bk, x, bl, bm, bn, bo, bp, al, bq, br, y, l, bs, bt, bu int32
	var bv, bw, bx, by, n, bz, am, bA, bB, d, bC, bD, bE, an, bF, o int32
	var bG, ao, bH, ap, bI, bJ, z, bK, A, B, C, bL, bM, bN, bO, bP int32
	var bQ, aq, bR, bS, bT, ar, as, bU, D, bV, bW, bX, bY, bZ, at, E int32
	var F, b0, b1, b2, b3, b4, b5, au, b6, b7, b8 int32
	_ = bX
	p = 0
	av = m.G1
	if av == 2 {
		goto l
	}
	b = l0
	H = p
m:
	aC = m.G1
	if aC == 2 {
		goto n
	}
	h = p
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	i = H
	J = p
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
s:
	aO = m.G1
	K = 0
	if base.B2i32(aO == K)|base.B2i32(h == K) != 0 {
		goto t
	}
	q = i
u:
	aR = m.G1
	if aR == 0 {
		goto v
	}
	S = q
w:
	g = S
x:
	aX = m.G1
	if aX == 0 {
		goto y
	}
	ak = g
z:
	k = ak
e:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	D = k
B:
	bV = m.G1
	if bV == 0 {
		goto C
	}
D:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
F:
	bZ = m.G1
	if bZ == 0 {
		goto G
	}
H:
	m.StepsLeft = c
	return
l:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	aB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b = aA
	H = aB
	goto m
b:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = F
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(au))) = b
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = E
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	m.StepsLeft = c
	return
n:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	h = aI
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	i = I
	J = base.B2i32(uint32(aK) <= uint32(I))
	goto q
r:
	if J != 0 {
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if aM&64 != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(aN) < 2 {
		g = i
		goto x
	}
f:
	goto s
t:
	m.StepsLeft = c - 1
	aP = Fn1359(m, b)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		E = i
		F = 0
		goto b
	}
	q = aP
	goto u
v:
	if q == 0 {
		aW = *(*int32)(unsafe.Add(a, uint32(b)+40))
		S = aW
		goto w
	}
	aS = m.G0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if L != 0 {
		r = L
		goto g
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aS-16)+12)) = N
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if P == O {
		r = O
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(P+12)))
	r = aT
g:
	aU = *(*int32)(unsafe.Add(a, uint32(r+312)))
	if aU&-3 != 0 {
		goto I
	}
	Q = 0
J:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	R = Q | aV&63487
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(R)
	k = R
	goto e
I:
	Q = 2048
	goto J
y:
	s = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t == 13 {
		goto K
	}
	a4 = m.G0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if Y != 0 {
		v = Y
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a4-16)+12)) = Z
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	if ab == aa {
		v = aa
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	v = a5
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(v+312)))
	if a6&-3 != 0 {
		goto L
	}
	ac = 0
M:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	e = ac | a7&-2049
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(e)
	if t != 239 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ag = af + 1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ba) <= uint32(ag) {
		f = e
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bb != 187 {
		f = e
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bc != 191 {
		f = e
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = be + 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	k = j
	goto e
a:
	bf = f & 65471
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(bf)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	w = ah - 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	bg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(w) <= uint32(bg) {
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bh != 10 {
		goto c
	}
	ai = ah - 2
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bi != 13 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
c:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	ak = aj
	goto z
K:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aY) <= uint32(s) {
		goto i
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aZ != 10 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g + 2
i:
	a0 = m.G0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if T != 0 {
		u = T
		goto j
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a0-16)+12)) = U
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if W == V {
		u = V
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(W+12)))
	u = a1
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(u+312)))
	if a2&-3 != 0 {
		goto O
	}
	X = 0
P:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	f = X | a3&-2049
	goto a
O:
	X = 2048
	goto P
L:
	ac = 2048
	goto M
N:
	if t != 35 {
		f = e
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(a8) <= uint32(ad) {
		f = e
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a9 == 33 {
		goto Q
	}
	ae = e
R:
	f = ae
	goto a
Q:
	ae = e | 512
	goto R
A:
	x = 0
	bl = m.G1
	if bl == 2 {
		goto S
	}
	y = x
	l = x
T:
	bs = m.G1
	if bs == 2 {
		goto U
	}
	n = x
V:
	bz = m.G1
	am = 0
	if base.B2i32(bz == am)|base.B2i32(n == am) != 0 {
		goto W
	}
	d = y
X:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
Z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(n == 1) != 0 {
		goto aa
	}
	o = l
ab:
	bG = m.G1
	if bG == 0 {
		goto ac
	}
ad:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(n == 2) != 0 {
		goto ae
	}
	z = o
af:
	bK = m.G1
	if bK == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	as = 1
	bU = m.G1
	if bU == as {
		E = k
		F = as
		goto b
	}
	D = ar
	goto B
S:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	br = *(*int32)(unsafe.Add(a, uint32(al)+4))
	y = bq
	l = br
	goto T
d:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = C
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = A
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = B
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	ar = 0
	goto k
U:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	n = by
	goto V
W:
	m.StepsLeft = c - 1
	bA = Fn5822(m, 420)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		A = y
		B = l
		C = 0
		goto d
	}
	d = bA
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 1649267441664
	goto Z
aa:
	m.StepsLeft = c - 1
	bE = Fn5822(m, 64)
	a = m.M
	c = m.StepsLeft
	an = 1
	bF = m.G1
	if bF == an {
		A = d
		B = l
		C = an
		goto d
	}
	o = bE
	goto ab
ac:
	ao = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	goto ad
ae:
	ap = 1
	m.StepsLeft = c - 1
	bI = Fn5661(m, ap, 32)
	a = m.M
	c = m.StepsLeft
	bJ = m.G1
	if bJ == ap {
		A = d
		B = o
		C = 2
		goto d
	}
	z = bI
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	ar = z
	goto k
C:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D
	goto D
E:
	m.StepsLeft = c - 1
	bX = Fn1149(m, b)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		E = D
		F = 2
		goto b
	}
	goto F
G:
	at = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.StepsLeft = c - 1
	Fn7419(m, at)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn5750(m, at)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = 0
	goto H
}
func Fn1402(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, ay, az, aA, aB, aC, g, aD, aE, aF, aG, aH, aI, b, u, ab int32
	var L, N, O, aJ, v, aK, aL, aM, aN, aO, aP, aQ, k, aR, ac, aS int32
	var aT, P, aU, aV, Q, ad, ae, af, w, x, R, aW, ag, aX, S, y int32
	var aY, aZ, ah, a0, z, a1, a2, ai, a3, A, a4, a5, aj, ak, e, a6 int32
	var h, T, a7, al, am, U, an, ao, ap, aq, ar, d, l, n, o, a8 int32
	var a9, B, ba, as, bb, bc, at, bd, C, p, q, r, be, bf, bg, V int32
	var bh, D, au, bi, W, s, X, bj, bk, bl, E, bm, bn, Y, Z, bo int32
	var t, bp, bq, av, aa, br, bs, aw, bt, ax, f, bu, F, G, H, I int32
	var J, K, bv, bw, bx, by, bz, bA, i, bB, bC, bD int32
	j = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	b = l0
	u = l1
	ab = j
	L = j
	N = j
	O = j
h:
	aJ = m.G1
	if aJ != 0 {
		goto i
	}
	v = -1
j:
	aK = m.G1
	if aK == 2 {
		goto k
	}
	k = j
l:
	aR = m.G1
	ac = 0
	if base.B2i32(aR == ac)|base.B2i32(k == ac) != 0 {
		goto m
	}
	P = u
n:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto o
	}
	Q = base.B2i32(P == -1)
p:
	if Q != 0 {
		goto q
	}
	ad = 1
r:
	if ad == 0 {
		f = v
		goto a
	}
	ae = Q
	af = v
	w = L
	x = N
	R = O
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aW = m.G1
	if aW == 0 {
		goto t
	}
	S = ae
	y = af
u:
	aY = m.G1
	if aY == 0 {
		goto v
	}
	z = S
w:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
	A = y
y:
	a4 = m.G1
	if a4 == 0 {
		goto z
	}
	aj = A
A:
	ak = z
	e = aj
B:
	a6 = m.G1
	if a6 == 0 {
		goto C
	}
	ap = ak
	aq = w
	ar = x
D:
	d = ap
	l = e
	n = aq
	o = ar
b:
	a8 = m.G1
	if a8 == 0 {
		goto E
	}
	B = l
F:
	ba = m.G1
	if ba == 0 {
		goto G
	}
	C = B
	p = n
	q = o
	r = R
H:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(k == 2) != 0 {
		goto I
	}
	V = C
J:
	bh = m.G1
	if bh == 0 {
		goto K
	}
	s = V
	X = p
L:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(k == 3) != 0 {
		goto M
	}
	E = d
N:
	bm = m.G1
	if bm == 0 {
		goto O
	}
	Y = E
	Z = s
d:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	ax = Z
Q:
	f = ax
a:
	bu = m.G1
	if bu == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 24
	aC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = aD
	u = aI
	ab = aE
	L = aF
	N = aG
	O = aH
	goto h
c:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = K
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = J
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 24
	m.StepsLeft = c
	return 0
i:
	v = ab
	goto j
k:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	k = aQ
	goto l
m:
	m.StepsLeft = c - 1
	aS = Fn1396(m, b, u)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		F = u
		G = v
		H = L
		I = N
		J = O
		K = 0
		goto c
	}
	P = aS
	goto n
o:
	Q = P
	goto p
q:
	ad = aU
	goto r
t:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = base.B2i32(uint32(aX) <= uint32(ag))
	y = ag
	goto u
v:
	if S != 0 {
		goto e
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if aZ&64 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a0 = base.B2i32(uint32(ah) < 2)
	if uint32(ah) < 2 {
		ak = a0
		e = y
		goto B
	}
e:
	z = -1
	goto w
x:
	m.StepsLeft = c - 1
	a2 = Fn1359(m, b)
	a = m.M
	c = m.StepsLeft
	ai = 1
	a3 = m.G1
	if a3 == ai {
		F = z
		G = y
		H = w
		I = x
		J = R
		K = ai
		goto c
	}
	A = a2
	goto y
z:
	if A != 0 {
		d = z
		l = A
		n = w
		o = x
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj = a5
	goto A
C:
	h = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a7 = base.B2i32(T != 13)
	if T != 13 {
		d = T
		l = e
		n = h
		o = a7
		goto b
	}
	al = 13
	am = *(*int32)(unsafe.Add(a, uint32(b)+44))
	U = base.B2i32(uint32(am) <= uint32(h))
	if uint32(am) <= uint32(h) {
		d = al
		l = e
		n = h
		o = U
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ao = base.B2i32(an != 10)
	if an != 10 {
		d = al
		l = e
		n = ao
		o = U
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e + 2
	ap = 10
	aq = ao
	ar = U
	goto D
E:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	B = a9 & 64
	goto F
G:
	if B != 0 {
		Y = d
		Z = B
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bb = *(*int32)(unsafe.Add(a, uint32(as)+48))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	at = bc - 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	C = as
	p = at
	q = bd
	r = bb
	goto H
I:
	m.StepsLeft = c - 1
	bf = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, q, 13, C)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		F = d
		G = C
		H = p
		I = q
		J = r
		K = 2
		goto c
	}
	V = bf
	goto J
K:
	if V != 0 {
		W = p
		goto f
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	au = base.B2i32(D == 95)
	if D == 95 {
		W = au
		goto f
	}
	bi = base.B2i32(0 <= D)
	if 0 <= D {
		Y = d
		Z = bi
		goto d
	}
	W = au
f:
	s = -1
	X = W
	goto L
M:
	m.StepsLeft = c - 1
	bk = Fn1396(m, b, d)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		F = d
		G = s
		H = X
		I = q
		J = r
		K = 3
		goto c
	}
	E = bk
	goto N
O:
	bn = base.B2i32(E != -1)
	if E != -1 {
		ae = bn
		af = s
		w = X
		x = q
		R = r
		goto s
	}
	f = s
	goto a
P:
	t = 0
	if Y == -1 {
		f = t
		goto a
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	bq = bp & 65471
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(bq)
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aa = av - 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	br = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aa) <= uint32(br) {
		f = t
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bs != 10 {
		f = t
		goto a
	}
	aw = av - 2
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bt != 13 {
		f = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = t
	goto Q
R:
	m.StepsLeft = c
	return f
}
func Fn1544(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bF, bG, bH, bI, bJ, r, bK, bL, bM, bN, bO, bP, bQ, c, g int32
	var aW, aX, x, y, z, bR, bS, bT, bU, bV, bW, bX, h, bY, bZ, aY int32
	var U, e, b0, aZ, a0, a1, V, b1, a2, W, b2, b3, b4, b5, b6, H int32
	var b7, b8, b9, ca, cb, s, X, as, a3, at, cc, cd, ce, cf, cg, ch int32
	var ci, Y, cj, ck, Z, aa, ab, cl, a4, cm, cn, ac, co, a5, cp, cq int32
	var cr, au, ad, av, ae, cs, ct, a6, cu, af, cv, cw, a7, cx, aw, ax int32
	var ay, az, cy, cz, cA, cB, cC, cD, I, cE, cF, cG, a8, cH, aA, cI int32
	var ag, A, cJ, ah, cK, cL, cM, a9, cN, ba, aB, cO, ai, cP, aC, cQ int32
	var cR, cS, cT, cU, aj, cV, cW, cX, cY, ak, aD, bb, bc, cZ, c0, c1 int32
	var c2, c3, c4, c5, bd, c6, c7, c8, aE, aF, c9, be, da, db, bf, dc int32
	var dd, de, df, dg, dh, di, al, dj, dk, dl, bg, dm, bh, aG, t, dn int32
	var bi, do, dp, dq, dr, ds, bj, dt, du, d, bk, dv, dw, dx, dy, dz int32
	var dA, dB, B, dC, J, dD, aH, K, dE, bl, aI, dF, bm, dG, dH, dI int32
	var bn, dJ, u, dK, dL, dM, bo, dN, L, dO, dP, dQ, aJ, dR, dS, am int32
	var dT, dU, dV, aK, aL, dW, dX, aM, dY, dZ, d0, N, O, P, d1, d2 int32
	var d3, d4, d5, d6, bp, d7, d8, d9, bq, ea, j, eb, br, i, an, ec int32
	var ao, ed, ee, C, ef, eg, eh, ei, D, ej, bs, ek, el, em, en, eo int32
	var aN, ep, eq, er, f, Q, R, es, et, eu, ev, ew, ex, ey, E, ez int32
	var aO, eA, eB, bt, bu, bv, aP, eC, bw, eD, eE, eF, bx, eG, F, eH int32
	var eI, ap, eJ, eK, by, bz, eL, G, eM, eN, eO, bA, eP, eQ, aq, eR int32
	var eS, eT, ar, eU, eV, aQ, eW, eX, eY, S, T, eZ, e0, e1, e2, e3 int32
	var e4, aR, e5, e6, e7, e8, e9, fa, fb, fc, fd, bB, aS, aT, aU, fe int32
	var bC, bD, bE, ff, fg, aV, fh, fi, fj, k, l, n, o, p, q, fk int32
	var fl, fm, fn, fo, fp, v, fq, fr, fs int32
	var ft int64
	w = 0
	bF = m.G1
	if bF == 2 {
		goto p
	}
	c = l0
	g = l1
	aW = w
	aX = w
	x = w
	y = w
	z = w
q:
	bR = m.G1
	if bR == 2 {
		goto r
	}
	h = w
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	U = aW
	e = aX
u:
	b0 = m.G1
	if b0 == 0 {
		goto v
	}
	V = U
w:
	b1 = m.G1
	a2 = 0
	if base.B2i32(b1 == a2)|base.B2i32(h == a2) != 0 {
		goto x
	}
	aA = z
y:
	cI = m.G1
	if cI == 0 {
		aG = V
		t = aA
		goto z
	}
	ag = V
	A = aA
d:
	cJ = m.G1
	if cJ != 0 {
		goto A
	}
	ah = base.B2i32(g&1 == 0)
B:
	cK = m.G1
	if ah|cK != 0 {
		goto C
	}
	aB = g >> 1
D:
	cO = m.G1
	if cO == 0 {
		goto E
	}
	ai = aB
F:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	bh = A
H:
	aG = ai
	t = bh
z:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	j = y
J:
	eb = m.G1
	if eb == 0 {
		goto K
	}
	i = aG
	an = x
L:
	ec = m.G1
	if ec == 0 {
		goto M
	}
	C = an
N:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	eh = m.G1
	if eh == 0 {
		goto Q
	}
	D = i
R:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
T:
	e9 = m.G1
	if e9 == 0 {
		goto U
	}
V:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(h == 6) != 0 {
		goto W
	}
	bB = c
X:
	aS = bB
	aT = D
	aU = C
i:
	fe = m.G1
	if fe == 0 {
		goto Y
	}
	bC = aS
	bD = aT
	bE = aU
Z:
	ff = m.G1
	if ff == 0 {
		goto aa
	}
	aV = bC
ab:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(h == 7) != 0 {
		goto ac
	}
ad:
	fj = m.G1
	if fj == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 28
	bJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bK
	g = bQ
	aW = bL
	aX = bM
	x = bN
	y = bO
	z = bP
	goto q
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = q
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = p
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 28
	m.StepsLeft = b
	return 0
r:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	h = bX
	goto s
t:
	bZ = m.G0
	aY = bZ - 32
	m.G0 = aY
	U = base.B2i32(g == 0)
	e = aY
	goto u
v:
	if U != 0 {
		ag = U
		A = z
		goto d
	}
	aZ = g & 3
	if aZ != 0 {
		ag = aZ
		A = z
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = base.B2i32(a0&31 != 5)
	if a0&31 != 5 {
		ag = a1
		A = z
		goto d
	}
	V = a1
	goto w
x:
	W = 0
	b2 = m.G1
	if b2 == 2 {
		goto af
	}
	s = g
	X = W
	as = 1
	a3 = W
	at = W
ag:
	cc = m.G1
	if cc == 2 {
		goto ah
	}
	Y = W
ai:
	cj = m.G1
	if cj == 0 {
		goto aj
	}
	aa = as
	ab = a3
ak:
	cl = m.G1
	a4 = 0
	if base.B2i32(cl == a4)|base.B2i32(Y == a4) != 0 {
		goto al
	}
	ac = X
am:
	co = m.G1
	if co == 0 {
		goto an
	}
	ad = ac
	av = aa
	ae = at
ao:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(Y == 1) != 0 {
		goto ap
	}
	af = av
aq:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(Y == 2) != 0 {
		goto ar
	}
as:
	a7 = af
at:
	cx = m.G1
	if cx == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cH = m.G1
	if cH == 1 {
		k = c
		l = V
		n = x
		o = y
		p = z
		q = 0
		goto a
	}
	aA = a8
	goto y
af:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	s = b7
	X = cb
	as = b8
	a3 = b9
	at = ca
	goto ag
e:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = az
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ay
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	a8 = 0
	goto j
ah:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	Y = ci
	goto ai
aj:
	ck = m.G0
	Z = ck - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = as
	aa = Z + 12
	ab = Z
	goto ak
al:
	m.StepsLeft = b - 1
	cm = Fn9643(m, s, X, aa)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aw = X
		ax = aa
		ay = at
		az = 0
		goto e
	}
	ac = cm
	goto am
an:
	if ac == 0 {
		goto av
	}
	a5 = s + 16
	cp = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cq&32 != 0 {
		goto aw
	}
	au = a5
ax:
	ad = ac - au
	av = au
	ae = cp
	goto ao
av:
	a7 = 2
	goto at
aw:
	cr = *(*int32)(unsafe.Add(a, uint32(a5)))
	au = cr
	goto ax
ap:
	m.StepsLeft = b - 1
	ct = Fn9642(m, s, ad, ae)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cu = m.G1
	if cu == a6 {
		aw = ad
		ax = av
		ay = ae
		az = a6
		goto e
	}
	af = ct
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn9622(m, af, s)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aw = ad
		ax = af
		ay = ae
		az = 2
		goto e
	}
	goto as
au:
	m.G0 = ab + 16
	a8 = a7
	goto j
A:
	ah = ag
	goto B
C:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(h == 1) != 0 {
		goto ay
	}
	ba = ah
az:
	aB = ba
	goto D
ay:
	m.StepsLeft = b - 1
	cM = Fn7454(m, g)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cN = m.G1
	if cN == a9 {
		k = c
		l = ah
		n = x
		o = y
		p = A
		q = a9
		goto a
	}
	ba = cM
	goto az
E:
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aB)
	ai = e + 20
	goto F
G:
	aC = 0
	cQ = m.G1
	if cQ == 2 {
		goto aA
	}
	ak = ai
	aD = 1
	bb = aC
	bc = aC
aB:
	cZ = m.G1
	if cZ == 2 {
		goto aC
	}
	bd = aC
aD:
	c6 = m.G1
	if c6 == 0 {
		goto aE
	}
	aE = bb
	aF = bc
aF:
	c9 = m.G1
	be = 0
	if base.B2i32(c9 == be)|base.B2i32(bd == be) != 0 {
		goto aG
	}
	bf = ak
aH:
	dc = m.G1
	if dc == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dm = m.G1
	if dm == 1 {
		k = c
		l = ai
		n = x
		o = y
		p = A
		q = 2
		goto a
	}
	bh = bg
	goto H
aA:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	cW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = cV
	aD = cW
	bb = cY
	bc = cX
	goto aB
aJ:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aE
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 16
	bg = 0
	goto k
aC:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bd = c5
	goto aD
aE:
	c7 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	c8 = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	aE = c7
	aF = c8
	goto aF
aG:
	m.StepsLeft = b - 1
	da = Fn9524(m, aE, ak, aD, aF)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aJ
	}
	bf = da
	goto aH
aI:
	bg = bf
	goto k
I:
	bi = 0
	do = m.G1
	if do == 2 {
		goto aK
	}
	d = c
	bk = bi
aL:
	dv = m.G1
	if dv == 2 {
		goto aM
	}
	B = bi
aN:
	dC = m.G1
	if dC != 0 {
		goto aO
	}
	J = base.B2i32(d == 0)
aP:
	dD = m.G1
	if dD == 0 {
		goto aQ
	}
	K = J
aR:
	dE = m.G1
	if K != 0 {
		goto aS
	}
	bl = 1
aT:
	aI = 0
	dF = m.G1
	if base.B2i32(dF == aI)|base.B2i32(B == aI) != 0 {
		goto aU
	}
	bm = aI
aV:
	if bm != 0 {
		goto aW
	}
aX:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(B == 1) != 0 {
		goto aY
	}
	u = K
aZ:
	dK = m.G1
	if dK == 0 {
		goto a0
	}
	L = u
f:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(B == 2) != 0 {
		goto a1
	}
a2:
	dQ = m.G1
	if dQ == 0 {
		goto a3
	}
	aJ = L
a4:
	dR = m.G1
	if dR == 0 {
		goto a5
	}
	am = d
a6:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(B == 3) != 0 {
		goto a7
	}
a8:
	dV = m.G1
	if dV == 0 {
		goto a9
	}
	aK = am
	aL = aJ
l:
	dW = m.G1
	if dW == 0 {
		goto ba
	}
	aM = aK
bb:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(B == 4) != 0 {
		goto bc
	}
bd:
	d0 = m.G1
	if d0 == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ea = m.G1
	if ea == 1 {
		k = c
		l = aG
		n = x
		o = y
		p = t
		q = 3
		goto a
	}
	j = bq
	goto J
aK:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(bj)))
	du = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	d = dt
	bk = du
	goto aL
b:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = P
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = N
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = O
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	bq = 0
	goto m
aM:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	B = dB
	goto aN
aO:
	J = bk
	goto aP
aQ:
	if J != 0 {
		L = J
		goto f
	}
	if d&3 != 0 {
		L = J
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH&2048 != 0 {
		L = aH
		goto f
	}
	K = base.B2i32(aH&16415 != 16389)
	goto aR
aS:
	bl = dE
	goto aT
aU:
	bm = bl
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn9568(m, d)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		N = d
		O = K
		P = 0
		goto b
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	dI = Fn5128(m, d, 25746300)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dJ = m.G1
	if dJ == bn {
		N = d
		O = K
		P = bn
		goto b
	}
	u = dI
	goto aZ
a0:
	if u == 0 {
		aJ = u
		goto a4
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if dL&2 == 0 {
		aK = d
		aL = u
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+16)))
	dN = base.B2i32(bo&2 == 0)
	if bo&2 == 0 {
		aK = dN
		aL = u
		goto l
	}
	bq = u
	goto m
a1:
	m.StepsLeft = b - 1
	Fn5227(m, d)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		N = d
		O = L
		P = 2
		goto b
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	dS = *(*int32)(unsafe.Add(a, _consts[4]))
	am = dS
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5083(m, am, 25238491, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		N = am
		O = aJ
		P = 3
		goto b
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	dX = *(*int32)(unsafe.Add(a, _consts[4]))
	aM = dX
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5083(m, aM, 25249255, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		N = aM
		O = aL
		P = 4
		goto b
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	i = br
	an = base.B2i32(br == 2)
	goto L
M:
	if an != 0 {
		aS = c
		aT = i
		aU = an
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if ao&2048 != 0 {
		bC = c
		bD = i
		bE = ao
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	ed = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ed
	ee = int32(uint32(ao)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(ee)
	C = ao
	goto N
O:
	m.StepsLeft = b - 1
	Fn9568(m, i)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		k = c
		l = i
		n = C
		o = j
		p = t
		q = 4
		goto a
	}
	goto P
Q:
	ei = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ei
	ft = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ft
	D = e + 8
	goto R
S:
	bs = 0
	ek = m.G1
	if ek == 2 {
		goto bf
	}
	f = c
	Q = j
	R = D
bg:
	es = m.G1
	if es == 2 {
		goto bh
	}
	E = bs
bi:
	ez = m.G1
	if ez != 0 {
		goto bj
	}
	aO = base.B2i32(f == 0)
bk:
	eA = m.G1
	eB = m.G1
	if eB != 0 {
		goto bl
	}
	if aO != 0 {
		G = f
		goto g
	}
	if f&3 != 0 {
		G = f
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if bt&2048 != 0 {
		G = f
		goto g
	}
	bu = base.B2i32(bt&16415 != 16389)
bm:
	if bu != 0 {
		goto bn
	}
	bv = 1
bo:
	aP = 0
	eC = m.G1
	if base.B2i32(eC == aP)|base.B2i32(E == aP) != 0 {
		goto bp
	}
	bw = aP
bq:
	if bw != 0 {
		goto br
	}
bs:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(E == 1) != 0 {
		goto bt
	}
	F = f
bu:
	eH = m.G1
	if eH == 0 {
		goto bv
	}
	G = F
g:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(E == 2) != 0 {
		goto bw
	}
bx:
	eO = m.G1
	if eO == 0 {
		goto by
	}
	bA = G
bz:
	eP = m.G1
	if eP == 0 {
		goto bA
	}
	aq = bA
bB:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(E == 3) != 0 {
		goto bC
	}
bD:
	eT = m.G1
	if eT == 0 {
		goto bE
	}
	ar = aq
h:
	eU = m.G1
	if eU == 0 {
		goto bF
	}
	aQ = ar
bG:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(E == 4) != 0 {
		goto bH
	}
bI:
	eY = m.G1
	if eY == 0 {
		goto bJ
	}
n:
	e8 = m.G1
	if e8 == 1 {
		k = c
		l = D
		n = C
		o = j
		p = t
		q = 5
		goto a
	}
	goto T
bf:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(aN)))
	eq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	er = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	f = ep
	Q = eq
	R = er
	goto bg
c:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = T
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = S
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = R
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 12
	goto n
bh:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	E = ey
	goto bi
bj:
	aO = bs
	goto bk
bl:
	bu = aO
	goto bm
bn:
	bv = eA
	goto bo
bp:
	bw = bv
	goto bq
br:
	m.StepsLeft = b - 1
	Fn9568(m, f)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		S = f
		T = 0
		goto c
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	eF = Fn5128(m, f, 25746300)
	a = m.M
	b = m.StepsLeft
	bx = 1
	eG = m.G1
	if eG == bx {
		S = f
		T = bx
		goto c
	}
	F = eF
	goto bu
bv:
	if F == 0 {
		bA = F
		goto bz
	}
	eI = base.B2i32(F != Q)
	if F != Q {
		ar = eI
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if ap == 2 {
		goto o
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if eJ != ap {
		ar = ap
		goto h
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if eK != 1 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eL = base.B2i32(by != bz)
	if by != bz {
		ar = eL
		goto h
	}
o:
	goto n
bw:
	m.StepsLeft = b - 1
	Fn5227(m, G)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		S = G
		T = 2
		goto c
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	eQ = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = eQ
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn5083(m, aq, 25238491, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		S = aq
		T = 3
		goto c
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	eV = *(*int32)(unsafe.Add(a, _consts[4]))
	aQ = eV
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn5083(m, aQ, 25292183, 0)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		S = aQ
		T = 4
		goto c
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	fa = *(*int32)(unsafe.Add(a, uint32(j)))
	if fa == 2 {
		aS = c
		aT = D
		aU = C
		goto i
	}
	goto V
W:
	m.StepsLeft = b - 1
	fc = Fn1569(m, c, t)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		k = c
		l = D
		n = C
		o = j
		p = t
		q = 6
		goto a
	}
	bB = fc
	goto X
Y:
	m.G0 = e + 32
	m.StepsLeft = b
	return g
aa:
	fg = *(*int32)(unsafe.Add(a, _consts[4]))
	aV = fg
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5083(m, aV, 25250339, 0)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		k = aV
		l = bD
		n = bE
		o = j
		p = t
		q = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1617(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bz, bA, bB, bC, bD, h, bE, bF, bG, bH, bI, bJ, bK, H, p int32
	var ah, i, j, aD, k, bL, q, bM, bN, bO, bP, bQ, bR, bS, l, bT int32
	var aE, I, bU, bV, bW, bX, bY, J, bZ, b0, b1, b2, e, r, E, aF int32
	var b3, b4, b5, b6, b7, b8, b9, ai, ca, s, cb, cc, aG, aH, aI, K int32
	var L, cd, aj, aJ, ce, aK, cf, cg, ch, aL, ci, aM, N, O, cj, ck int32
	var ak, cl, aN, cm, cn, aO, aP, aQ, aR, co, cp, cq, cr, cs, ct, P int32
	var cu, cv, cw, aS, cx, c, cy, cz, Q, cA, cB, R, cC, cD, f, cE int32
	var aT, cF, cG, cH, cI, cJ, aU, cK, cL, S, aV, cM, cN, cO, cP, cQ int32
	var cR, cS, aW, cT, cU, al, cV, aX, cW, cX, aY, cY, cZ, c0, c1, c2 int32
	var c3, c4, aZ, c5, c6, c7, a0, a1, c8, n, c9, a2, a3, a4, a5, a6 int32
	var d, a7, a8, t, da, db, a9, T, U, F, dc, dd, de, df, ba, dg int32
	var dh, u, V, am, an, bb, bc, di, dj, bd, W, X, Y, dk, ao, dl int32
	var dm, dn, do, dp, Z, dq, dr, ds, dt, aa, ap, be, bf, du, dv, dw int32
	var dx, dy, dz, dA, bg, dB, dC, dD, aq, ar, dE, bh, dF, dG, bi, dH int32
	var dI, dJ, dK, dL, dM, dN, ab, dO, dP, dQ, bj, dR, ac, dS, dT, ad int32
	var dU, dV, dW, dX, dY, dZ, bk, d0, d1, as, ae, d2, d3, d4, d5, d6 int32
	var d7, d8, at, d9, bl, ea, eb, au, ec, ed, bm, ee, bn, bo, ef, eg int32
	var eh, ei, ej, ek, bp, el, em, en, eo, af, v, G, ep, eq, er, av int32
	var es, bq, aw, br, bs, ax, ay, az, aA, ag, aB, et, bt, bu, bv, bw int32
	var bx, by, eu, ev, aC, ew, ex, ey, w, x, y, z, A, B, C, D int32
	var ez, eA, eB, eC, eD, eE, o, eF, eG, eH int32
	_ = ed
	g = 0
	bz = m.G1
	if bz == 2 {
		goto k
	}
	H = l0
	p = g
	ah = g
	i = g
	j = g
	aD = g
	k = g
l:
	bL = m.G1
	if bL != 0 {
		goto m
	}
	q = 2
n:
	bM = m.G1
	if bM == 2 {
		goto o
	}
	l = g
p:
	bT = m.G1
	aE = 0
	if base.B2i32(bT == aE)|base.B2i32(l == aE) != 0 {
		goto q
	}
	c = H
r:
	cy = m.G1
	if cy == 0 {
		goto s
	}
	Q = ah
t:
	cA = m.G1
	if cA == 0 {
		goto u
	}
	R = Q
v:
	cC = m.G1
	if cC == 0 {
		goto w
	}
	f = R
x:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
	n = q
z:
	c9 = m.G1
	if c9 == 0 {
		goto A
	}
	a3 = p
	a4 = f
	a5 = k
B:
	a6 = a3
	d = a4
	a7 = i
	a8 = j
	t = a5
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = m.G1
	if da == 0 {
		goto D
	}
	T = a6
	U = a7
	F = a8
E:
	dc = m.G1
	if dc == 0 {
		goto F
	}
	W = T
	X = U
	Y = F
G:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	ac = X
I:
	dS = m.G1
	if dS == 0 {
		goto J
	}
	ad = W
K:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(l == 3) != 0 {
		goto L
	}
M:
	af = ad
	v = ac
	G = Y
c:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(l == 4) != 0 {
		goto N
	}
	av = af
O:
	es = m.G1
	if es == 0 {
		goto P
	}
	br = d
	bs = t
Q:
	ax = av
	ay = br
	az = v
	aA = G
	ag = n
	aB = bs
d:
	et = m.G1
	if et == 0 {
		goto R
	}
	bt = ax
	bu = ay
	bv = az
	bw = aA
	bx = ag
	by = aB
S:
	eu = m.G1
	if eu == 0 {
		goto T
	}
	aC = c
U:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(l == 5) != 0 {
		goto V
	}
W:
	ey = m.G1
	if ey == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 28
	bD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = bE
	p = bK
	ah = bF
	i = bG
	j = bH
	aD = bI
	k = bJ
	goto l
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = D
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = C
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 28
	m.StepsLeft = b
	return 0
m:
	q = aD
	goto n
o:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	l = bS
	goto p
q:
	I = 0
	bU = m.G1
	if bU == 2 {
		goto Y
	}
	e = H
	r = 25746364
	E = I
	aF = I
Z:
	b3 = m.G1
	if b3 == 2 {
		goto aa
	}
	ai = I
ab:
	ca = m.G1
	if ca != 0 {
		goto ac
	}
	s = base.B2i32(e == 0)
ad:
	cb = m.G1
	if cb == 0 {
		goto ae
	}
	aI = I
	K = E
	L = s
af:
	cd = m.G1
	if cd == 0 {
		goto ag
	}
ah:
	ce = m.G1
	aK = 0
	if base.B2i32(ce == aK)|base.B2i32(ai == aK) != 0 {
		goto ai
	}
aj:
	cg = m.G1
	if cg == 0 {
		goto ak
	}
al:
	ch = m.G1
	if ch == 0 {
		goto am
	}
	N = K
	O = L
b:
	cj = m.G1
	if cj == 0 {
		goto an
	}
	ak = r
ao:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(ai == 1) != 0 {
		goto ap
	}
aq:
	cn = m.G1
	if cn == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cx = m.G1
	if cx == 1 {
		w = H
		x = p
		y = ah
		z = i
		A = j
		B = q
		C = k
		D = 0
		goto a
	}
	c = aS
	goto r
Y:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	b0 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	e = bZ
	r = b0
	E = b2
	aF = b1
	goto Z
f:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aR
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(P))) = e
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aP
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	aS = 0
	goto e
aa:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ai = b9
	goto ab
ac:
	s = aF
	goto ad
ae:
	if s != 0 {
		N = E
		O = s
		goto b
	}
	if e&3 != 0 {
		N = E
		O = s
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if cc&31 != 12 {
		N = E
		O = s
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aH = aG & -2
	aI = aH
	K = aG
	L = aH
	goto af
ag:
	aj = aI
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == aj {
		goto al
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aj+52)))
	if aJ != 0 {
		aj = aJ
		goto as
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5123(m, L, r)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aO = r
		aP = K
		aQ = L
		aR = 0
		goto f
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aL = e + 20
	if K&1 != 0 {
		goto at
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = ci
au:
	aS = aM
	goto e
at:
	aM = aL
	goto au
an:
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	ak = ck
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5124(m, e, ak)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cm = m.G1
	if cm == aN {
		aO = ak
		aP = N
		aQ = O
		aR = aN
		goto f
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = base.B2i32(cz == 2)
	goto t
u:
	if Q != 0 {
		bt = p
		bu = Q
		bv = i
		bw = j
		bx = q
		by = k
		goto S
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	R = base.B2i32(cB&1 == 0)
	goto v
w:
	if R != 0 {
		ax = p
		ay = R
		az = i
		aA = j
		ag = q
		aB = k
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = cD
	goto x
y:
	aT = 0
	cF = m.G1
	if cF == 2 {
		goto av
	}
	S = f
	aV = aT
aw:
	cM = m.G1
	if cM == 2 {
		goto ax
	}
	aW = aT
ay:
	cT = m.G1
	if cT == 0 {
		goto az
	}
	al = aV
aA:
	cV = m.G1
	aX = 0
	if base.B2i32(cV == aX)|base.B2i32(aW == aX) != 0 {
		goto aB
	}
	aY = S
aC:
	cY = m.G1
	if cY == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = 1
	c8 = m.G1
	if c8 == a1 {
		w = c
		x = p
		y = f
		z = i
		A = j
		B = q
		C = k
		D = a1
		goto a
	}
	n = a0
	goto z
av:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aU)))
	cL = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	S = cK
	aV = cL
	goto aw
aE:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = S
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = al
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	a0 = 0
	goto g
ax:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aW = cS
	goto ay
az:
	cU = *(*int32)(unsafe.Add(a, _consts[5]))
	al = cU
	goto aA
aB:
	m.StepsLeft = b - 1
	cW = Fn4011(m, al, S)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto aE
	}
	aY = cW
	goto aC
aD:
	a0 = aY
	goto g
A:
	a2 = base.B2i32(f < 2)
	if f < 2 {
		ax = a2
		ay = f
		az = i
		aA = j
		ag = n
		aB = k
		goto d
	}
	a3 = a2
	a4 = 4
	a5 = f - 1
	goto B
D:
	db = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(d+db)))
	T = base.B2i32(a9 == -1)
	U = 2
	F = a9
	goto E
F:
	if T != 0 {
		af = T
		v = U
		G = F
		goto c
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if dd == 1 {
		goto aF
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+d)))
	u = F + ba
	V = dh + ba
aG:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if an < u {
		af = V
		v = U
		G = u
		goto c
	}
	if V < an {
		goto aH
	}
	bb = an
aI:
	bc = am + 16
	di = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if di&32 != 0 {
		goto aJ
	}
	bd = bc
aK:
	W = bb - u
	X = bd + u
	Y = u
	goto G
aF:
	de = *(*int32)(unsafe.Add(a, uint32(c)+28))
	df = *(*int32)(unsafe.Add(a, uint32(d+de)))
	u = F
	V = df
	goto aG
aH:
	bb = V
	goto aI
aJ:
	dj = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = dj
	goto aK
H:
	ao = 0
	dl = m.G1
	if dl == 2 {
		goto aL
	}
	aa = X
	ap = W
	be = ao
	bf = ao
aM:
	du = m.G1
	if du == 2 {
		goto aN
	}
	bg = ao
aO:
	dB = m.G1
	if dB == 0 {
		goto aP
	}
	aq = be
	ar = bf
aQ:
	dE = m.G1
	bh = 0
	if base.B2i32(dE == bh)|base.B2i32(bg == bh) != 0 {
		goto aR
	}
	bi = aa
aS:
	dH = m.G1
	if dH == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dR = m.G1
	if dR == 1 {
		w = c
		x = W
		y = d
		z = X
		A = Y
		B = n
		C = t
		D = 2
		goto a
	}
	ac = bj
	goto I
aL:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 16
	dp = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(Z)))
	dr = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = dq
	ap = dr
	be = dt
	bf = ds
	goto aM
aU:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aq
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	bj = 0
	goto h
aN:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bg = dA
	goto aO
aP:
	dC = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	dD = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	aq = dC
	ar = dD
	goto aQ
aR:
	m.StepsLeft = b - 1
	dF = Fn9524(m, aq, aa, ap, ar)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aU
	}
	bi = dF
	goto aS
aT:
	bj = bi
	goto h
J:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = dT
	goto K
L:
	dV = m.G1
	if dV == 2 {
		goto aV
	}
	as = ac
	ae = ad
aW:
	d2 = m.G1
	if d2 == 2 {
		goto aX
	}
	at = 0
aY:
	d9 = m.G1
	bl = 0
	if base.B2i32(d9 == bl)|base.B2i32(at == bl) != 0 {
		goto aZ
	}
	au = ae
a0:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(at == 1) != 0 {
		goto a1
	}
i:
	eo = m.G1
	if eo == 1 {
		w = c
		x = ad
		y = d
		z = ac
		A = Y
		B = n
		C = t
		D = 3
		goto a
	}
	goto M
aV:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 8
	dZ = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	as = d0
	ae = d1
	goto aW
j:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bo
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = as
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bn
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 8
	goto i
aX:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	at = d8
	goto aY
aZ:
	m.StepsLeft = b - 1
	ea = Fn4608(m, ae)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		bn = ae
		bo = 0
		goto j
	}
	au = ea
	goto a0
a1:
	m.StepsLeft = b - 1
	ed = Fn4640(m, as, au)
	a = m.M
	b = m.StepsLeft
	bm = 1
	ee = m.G1
	if ee == bm {
		bn = au
		bo = bm
		goto j
	}
	goto i
N:
	m.StepsLeft = b - 1
	eq = Fn4031(m, n, v)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		w = c
		x = af
		y = d
		z = v
		A = G
		B = n
		C = t
		D = 4
		goto a
	}
	av = eq
	goto O
P:
	bq = d + 4
	aw = t - 1
	if aw != 0 {
		a6 = av
		d = bq
		a7 = v
		a8 = G
		t = aw
		goto C
	}
	br = bq
	bs = aw
	goto Q
R:
	m.StepsLeft = b
	return ag
T:
	ev = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = ev
	goto U
V:
	m.StepsLeft = b - 1
	Fn5083(m, aC, 25186715, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		w = aC
		x = bt
		y = bu
		z = bv
		A = bw
		B = bx
		C = by
		D = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1927(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bg, bh, bi, bj, bk, B, bl, bm, bn, t, al, am, bo, bp, bq int32
	var br, bs, bt, bu, e, bv, bw, an, f, C, ao, u, bx, by, ap, bz int32
	var aq, ar, bA, as, D, at, bB, bC, bD, au, av, d, o, c, bE, aw int32
	var bF, ax, E, bG, bH, bI, bJ, bK, j, bL, bM, bN, bO, bP, bQ, F int32
	var G, H, v, ay, az, bR, bS, bT, bU, bV, bW, bX, aA, bY, bZ, I int32
	var aB, J, K, b0, aC, b1, b2, aD, b3, b4, b5, b6, b7, b8, b9, k int32
	var ca, cb, cc, aE, cd, aF, ce, aG, L, aH, cf, aI, N, aJ, cg, ch int32
	var ci, aK, aL, O, P, cj, Q, ck, cl, cm, cn, co, l, cp, cq, cr int32
	var cs, ct, cu, R, S, T, w, aM, aN, cv, cw, cx, cy, cz, cA, cB int32
	var aO, cC, cD, U, aP, V, W, cE, aQ, cF, cG, aR, cH, cI, cJ, cK int32
	var cL, cM, cN, n, cO, cP, cQ, aS, aT, cR, aU, cS, X, Y, cT, cU int32
	var cV, Z, cW, aV, aa, cX, cY, x, cZ, c0, c1, ab, y, c2, ac, c3 int32
	var c4, c5, c6, c7, aW, c8, c9, p, aX, da, db, dc, dd, de, df, dg int32
	var ad, dh, di, aY, q, aZ, dj, dk, a0, dl, dm, dn, do, ae, dp, a1 int32
	var dq, dr, a2, a3, ds, dt, du, dv, dw, dx, a4, dy, dz, dA, dB, dC int32
	var a5, af, dD, dE, z, dF, dG, dH, a6, ag, dI, ah, dJ, dK, dL, dM int32
	var dN, a7, dO, dP, r, a8, dQ, dR, dS, dT, dU, dV, dW, ai, dX, dY int32
	var a9, s, ba, dZ, d0, bb, d1, d2, d3, d4, aj, d5, bc, d6, d7, bd int32
	var be, d8, d9, ea, eb, ec, ed, bf, ee, ef, eg, eh, ei, g, h, i int32
	var ej, ek, el, em, en, eo, ak, ep, eq, er int32
	A = 0
	bg = m.G1
	if bg == 2 {
		goto f
	}
	t = l0
	al = A
	am = A
g:
	bo = m.G1
	if bo == 2 {
		goto h
	}
	e = A
i:
	bv = m.G1
	if bv == 0 {
		goto j
	}
	d = t
	o = al
	c = am
k:
	bE = m.G1
	if o != 0 {
		goto l
	}
	aw = 1
m:
	if aw != 0 {
		goto n
	}
	aV = d
	aa = o
o:
	cX = m.G1
	if cX == 0 {
		goto p
	}
	x = aV
q:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 3) != 0 {
		goto r
	}
s:
	c1 = m.G1
	if c1 == 0 {
		goto t
	}
	ab = x
	y = aa
u:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 4) != 0 {
		goto v
	}
w:
	dC = m.G1
	if dC == 0 {
		goto x
	}
	a5 = ab
	af = y
y:
	dD = m.G1
	if dD == 0 {
		goto z
	}
	z = a5
A:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 5) != 0 {
		goto B
	}
C:
	dH = m.G1
	if dH == 0 {
		goto D
	}
	a6 = z
	ag = af
E:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 6) != 0 {
		goto F
	}
G:
	ei = m.G1
	if ei == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(B)+8))
	t = bl
	al = bm
	am = bn
	goto g
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = i
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = c
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	m.StepsLeft = b
	return 0
h:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	e = bu
	goto i
j:
	bw = m.G0
	an = 32
	f = bw - an
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ao = C + 16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if bx&an != 0 {
		goto I
	}
	ap = ao
J:
	bz = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if ar&16 == aq {
		goto K
	}
	au = ar
	av = aq
L:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = av
	d = u
	o = au & 64
	c = f
	goto k
I:
	by = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = by
	goto J
K:
	bA = m.G0
	as = 16
	D = bA - as
	m.G0 = D
	m.StepsLeft = b - 1
	at = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = at
	bB = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.StepsLeft = b - 1
	bC = Fn10832(m, bB)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + as
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	au = bD
	av = base.B2i32(base.B2i32(bC != 0) != 0)
	goto L
l:
	aw = bE
	goto m
n:
	bF = m.G1
	ax = 0
	if base.B2i32(bF == ax)|base.B2i32(e == ax) != 0 {
		goto M
	}
	aF = o
N:
	ce = m.G1
	if ce == 0 {
		goto O
	}
	P = aF
P:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(e == 1) != 0 {
		goto Q
	}
	aU = P
R:
	cS = m.G1
	if cS == 0 {
		goto S
	}
	Y = aU
T:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 2) != 0 {
		goto U
	}
	Z = d
V:
	cW = m.G1
	if cW == 0 {
		goto W
	}
	aV = Z
	aa = Y
	goto o
M:
	E = 0
	bG = m.G1
	if bG == 2 {
		goto X
	}
	F = 1214
	G = c
	H = 1215
	v = c
	ay = E
	az = E
Y:
	bR = m.G1
	if bR == 2 {
		goto Z
	}
	aA = E
aa:
	bY = m.G1
	if bY == 0 {
		goto ab
	}
	J = ay
	K = az
ac:
	b0 = m.G1
	aC = 0
	if base.B2i32(b0 == aC)|base.B2i32(aA == aC) != 0 {
		goto ad
	}
	aD = v
ae:
	b3 = m.G1
	if b3 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cd = m.G1
	if cd == 1 {
		g = d
		h = o
		i = 0
		goto a
	}
	aF = aE
	goto N
X:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 24
	bK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	F = bL
	G = bM
	H = bN
	v = bO
	ay = bQ
	az = bP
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
	k = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = J
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 24
	aE = 0
	goto b
Z:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aA = bX
	goto aa
ab:
	bZ = m.G0
	I = bZ - 16
	m.G0 = I
	m.StepsLeft = b - 1
	aB = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aB
	J = aB
	K = I
	goto ac
ad:
	m.StepsLeft = b - 1
	b1 = Fn5300(m, J, F, G, H, v)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ag
	}
	aD = b1
	goto ae
af:
	m.G0 = K + 16
	aE = aD
	goto b
O:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aG != 0 {
		ab = d
		y = aG
		goto u
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25404709
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH&16 == L {
		goto ah
	}
	aK = aH
	aL = L
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aL
	O = aK & 64
	if O != 0 {
		a5 = d
		af = O
		goto y
	}
	P = O
	goto P
ah:
	cf = m.G0
	aI = 16
	N = cf - aI
	m.G0 = N
	m.StepsLeft = b - 1
	aJ = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aJ
	cg = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	ch = Fn10832(m, cg)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + aI
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = ci
	aL = base.B2i32(base.B2i32(ch != 0) != 0)
	goto ai
Q:
	Q = 0
	ck = m.G1
	if ck == 2 {
		goto aj
	}
	R = 1214
	S = c
	T = 1215
	w = c
	aM = Q
	aN = Q
ak:
	cv = m.G1
	if cv == 2 {
		goto al
	}
	aO = Q
am:
	cC = m.G1
	if cC == 0 {
		goto an
	}
	V = aM
	W = aN
ao:
	cE = m.G1
	aQ = 0
	if base.B2i32(cE == aQ)|base.B2i32(aO == aQ) != 0 {
		goto ap
	}
	aR = w
aq:
	cH = m.G1
	if cH == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aT = 1
	cR = m.G1
	if cR == aT {
		g = d
		h = P
		i = aT
		goto a
	}
	aU = aS
	goto R
aj:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 24
	co = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	cq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+20))
	R = cp
	S = cq
	T = cr
	w = cs
	aM = cu
	aN = ct
	goto ak
as:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = V
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 24
	aS = 0
	goto c
al:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aO = cB
	goto am
an:
	cD = m.G0
	U = cD - 16
	m.G0 = U
	m.StepsLeft = b - 1
	aP = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aP
	V = aP
	W = U
	goto ao
ap:
	m.StepsLeft = b - 1
	cF = Fn5300(m, V, R, S, T, w)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto as
	}
	aR = cF
	goto aq
ar:
	m.G0 = W + 16
	aS = aR
	goto c
S:
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if X != 0 {
		a6 = d
		ag = X
		goto E
	}
	Y = X
	goto T
U:
	m.StepsLeft = b - 1
	cU = Fn1919(m, d)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		g = d
		h = Y
		i = 2
		goto a
	}
	Z = cU
	goto V
W:
	m.G0 = c + 32
	m.StepsLeft = b
	return Z
p:
	cY = *(*int32)(unsafe.Add(a, _consts[7]))
	x = cY
	goto q
r:
	m.StepsLeft = b - 1
	Fn5083(m, x, 25191789, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		g = x
		h = aa
		i = 3
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ac = 0
	c3 = m.G1
	if c3 == 2 {
		goto at
	}
	p = y
	aX = ac
au:
	da = m.G1
	if da == 2 {
		goto av
	}
	ad = ac
aw:
	dh = m.G1
	if dh == 0 {
		goto ax
	}
	q = aX
	aZ = ac
ay:
	dj = m.G1
	if dj == 0 {
		goto az
	}
aA:
	dk = m.G1
	a0 = 0
	if base.B2i32(dk == a0)|base.B2i32(ad == a0) != 0 {
		goto aB
	}
aC:
	dm = m.G1
	if dm == 0 {
		goto aD
	}
aE:
	dn = m.G1
	if dn == 0 {
		goto aF
	}
	ae = q
aG:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(ad == 1) != 0 {
		goto aH
	}
aI:
	dr = m.G1
	if dr == 0 {
		goto aJ
	}
aK:
	dB = m.G1
	if dB == 1 {
		g = ab
		h = y
		i = 4
		goto a
	}
	goto w
at:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 8
	c7 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	p = c8
	aX = c9
	goto au
d:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = a3
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = p
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 8
	goto aK
av:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	ad = dg
	goto aw
ax:
	di = m.G0
	aY = di - 16
	m.G0 = aY
	q = aY
	aZ = base.B2i32(4294967287 < uint32(p-9))
	goto ay
az:
	if aZ != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5113(m, 25295800, q)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		a2 = q
		a3 = 0
		goto d
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	do = Fn5267(m)
	a = m.M
	b = m.StepsLeft
	ae = do
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5292(m, ae, p)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	dq = m.G1
	if dq == a1 {
		a2 = ae
		a3 = a1
		goto d
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dE = *(*int32)(unsafe.Add(a, _consts[7]))
	z = dE
	goto A
B:
	m.StepsLeft = b - 1
	Fn5083(m, z, 25191789, 0)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		g = z
		h = af
		i = 5
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ah = 0
	dJ = m.G1
	if dJ == 2 {
		goto aL
	}
	r = ag
	a8 = ah
aM:
	dQ = m.G1
	if dQ == 2 {
		goto aN
	}
	ai = ah
aO:
	dX = m.G1
	if dX == 0 {
		goto aP
	}
	s = a8
	ba = ah
aQ:
	dZ = m.G1
	if dZ == 0 {
		goto aR
	}
aS:
	d0 = m.G1
	bb = 0
	if base.B2i32(d0 == bb)|base.B2i32(ai == bb) != 0 {
		goto aT
	}
aU:
	d2 = m.G1
	if d2 == 0 {
		goto aV
	}
aW:
	d3 = m.G1
	if d3 == 0 {
		goto aX
	}
	aj = s
aY:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(ai == 1) != 0 {
		goto aZ
	}
a0:
	d7 = m.G1
	if d7 == 0 {
		goto a1
	}
a2:
	eh = m.G1
	if eh == 1 {
		g = a6
		h = ag
		i = 6
		goto a
	}
	goto G
aL:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 8
	dN = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(a7)))
	dP = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	r = dO
	a8 = dP
	goto aM
e:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = be
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = r
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bd
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	goto a2
aN:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	ai = dW
	goto aO
aP:
	dY = m.G0
	a9 = dY - 16
	m.G0 = a9
	s = a9
	ba = base.B2i32(4294967287 < uint32(r-9))
	goto aQ
aR:
	if ba != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5113(m, 25295800, s)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		bd = s
		be = 0
		goto e
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.StepsLeft = b - 1
	d4 = Fn5267(m)
	a = m.M
	b = m.StepsLeft
	aj = d4
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5292(m, aj, r)
	a = m.M
	b = m.StepsLeft
	bc = 1
	d6 = m.G1
	if d6 == bc {
		bd = aj
		be = bc
		goto e
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, a4, a5, a6, a7, a8, d, a9, ba, bb, bc, bd, be, bf, bg, b int32
	var u, e, aa, ab, F, ac, ad, bh, bi, bj, bk, bl, bm, bn, G, bo int32
	var ae, bp, af, ag, ah, H, I, J, bq, ai, v, l, n, K, L, N int32
	var aj, br, bs, O, ak, al, bt, am, P, w, h, Q, i, bu, an, R int32
	var bv, bw, bx, by, bz, ao, bA, bB, j, ap, bC, bD, bE, bF, bG, bH int32
	var bI, aq, bJ, ar, S, o, bK, bL, as, bM, bN, at, bO, bP, au, bQ int32
	var x, p, bR, av, bS, aw, bT, ax, ay, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, az, b4, b5, b6, b7, b8, y, q, b9, z, ca, aA, aB int32
	var aC, aD, aE, T, r, aF, A, B, cb, cc, cd, U, V, aG, ce, W int32
	var C, aH, cf, cg, ch, X, ci, cj, ck, cl, cm, aI, cn, co, k, aJ int32
	var cp, cq, cr, cs, ct, cu, cv, aK, cw, aL, Y, s, cx, cy, aM, cz int32
	var cA, aN, cB, cC, aO, cD, D, t, cE, aP, cF, aQ, cG, aR, aS, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, aT, cR, cS, cT, aU, cU, cV int32
	var E, Z, aV, cW, cX, cY, aW, aX, aY, aZ, a0, a1, a2, cZ, c0, c1 int32
	var c2, c3, c4, f, c5, c6, c7 int32
	var a3 int64
	_, _ = bO, cB
	g = 0
	a4 = m.G1
	if a4 == 2 {
		goto g
	}
	b = l0
	u = l1
	e = l2
	aa = g
	ab = g
	F = g
	ac = g
	ad = g
h:
	bh = m.G1
	if bh == 2 {
		goto i
	}
	G = g
j:
	bo = m.G1
	if bo == 0 {
		goto k
	}
	ah = g
	H = aa
	I = ab
	J = ac
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	ai = I
	v = F
n:
	l = u
	n = ah
	K = H
	L = ai
	N = J
	aj = ad
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	br = m.G1
	if br == 0 {
		goto p
	}
	P = l
	w = K
	h = L
	Q = N
	i = aj
q:
	bu = m.G1
	an = 0
	if base.B2i32(bu == an)|base.B2i32(G == an) != 0 {
		goto r
	}
s:
	b8 = m.G1
	if b8 == 0 {
		goto t
	}
	aB = P
	aC = w
	aD = Q
u:
	aE = aB
	T = aC
	r = h
	aF = v
	A = aD
	B = i
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	W = aE
	C = T
	aH = A
x:
	cf = m.G1
	if cf == 0 {
		goto y
	}
z:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(G == 1) != 0 {
		goto A
	}
B:
	cV = m.G1
	if cV == 0 {
		goto C
	}
c:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 32
	a8 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	be = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b = a9
	u = ba
	e = bb
	aa = bc
	ab = bd
	F = bg
	ac = be
	ad = bf
	goto h
d:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = a2
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aZ
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 32
	m.StepsLeft = c
	return 0
i:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	G = bn
	goto j
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = bp - af
	ah = ag
	H = ae
	I = base.B2i32(uint32(ag) < uint32(e))
	J = af
	goto l
m:
	if I != 0 {
		ai = e
		v = b + 8
		goto n
	}
	aE = u
	T = H
	r = e
	aF = F
	A = J
	B = u
	goto v
p:
	if l != 0 {
		goto E
	}
	O = K
	ak = 0
F:
	al = O + 8
	bt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	am = base.B2i32(al != bt)
	if am == 0 {
		goto G
	}
H:
	P = am
	w = O
	h = L - n
	Q = al
	i = ak
	goto q
E:
	if n != 0 {
		goto I
	}
J:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = bs
	ak = l + n
	goto F
I:
	base.MemoryCopy(m, l, N, n)
	goto J
G:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	goto H
r:
	R = 0
	bv = m.G1
	if bv == 2 {
		goto K
	}
	j = w
	ap = R
L:
	bC = m.G1
	if bC == 2 {
		goto M
	}
	aq = R
N:
	bJ = m.G1
	if bJ == 0 {
		goto O
	}
	S = R
	o = ap
P:
	bK = m.G1
	if bK == 0 {
		goto Q
	}
	as = S
R:
	bM = m.G1
	if bM == 0 {
		goto S
	}
T:
	bT = m.G1
	ax = 0
	if base.B2i32(bT == ax)|base.B2i32(aq == ax) != 0 {
		goto U
	}
V:
	bV = m.G1
	if bV == 0 {
		goto W
	}
X:
	bW = m.G1
	if bW == 0 {
		goto Y
	}
a:
	bX = m.G1
	if bX == 0 {
		goto Z
	}
e:
	b7 = m.G1
	if b7 == 1 {
		aW = P
		aX = w
		aY = h
		aZ = v
		a0 = Q
		a1 = i
		a2 = 0
		goto d
	}
	goto s
K:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(ao)))
	bB = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	j = bA
	ap = bB
	goto L
aa:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ay
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(az))) = j
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = o
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	goto e
M:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aq = bI
	goto N
O:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = base.B2i32(ar == 0)
	o = ar
	goto P
Q:
	if S != 0 {
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	as = base.B2i32(bL != 1)
	goto R
S:
	if as != 0 {
		goto X
	}
	bN = *(*int32)(unsafe.Add(a, _consts[8]))
	at = o - bN
	if uint32(at) <= 131071 {
		goto ab
	}
	au = *(*int32)(unsafe.Add(a, _consts[9]))
	bQ = *(*int32)(unsafe.Add(a, _consts[10]))
	x = bQ
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if x == au {
		goto T
	}
	p = x - 8
	bR = *(*int32)(unsafe.Add(a, uint32(x-4)))
	av = o - bR
	if 131071 < uint32(av) {
		x = p
		goto ac
	}
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = int32(int64(bS) | int64(int32(1)<<(uint(int32(uint32(av)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if p == au {
		goto a
	}
	if aw != -1 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn2105(m, 28484448, p)
	a = m.M
	c = m.StepsLeft
	goto a
ab:
	bO = 28484448
	bP = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = int32(int64(bP) | int64(int32(1)<<(uint(int32(uint32(at)>>12))%32)))
	goto a
U:
	ay = 0
	m.StepsLeft = c - 1
	Fn5113(m, 25330095, ay)
	a = m.M
	c = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aa
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = c - 1
	Fn5750(m, o)
	a = m.M
	c = m.StepsLeft
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto e
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y == v {
		goto ad
	}
	q = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	ca = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aA = ca - z
	if uint32(aA) < uint32(h) {
		l = i
		n = aA
		K = q
		L = h
		N = z
		aj = i
		goto o
	}
	aB = i
	aC = q
	aD = z
	goto u
ad:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	m.StepsLeft = c
	return e - h
w:
	if B != 0 {
		goto ae
	}
	U = T
	V = A
af:
	aG = r + V
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	ce = *(*int32)(unsafe.Add(a, uint32(U)+4))
	W = base.B2i32(uint32(aG) < uint32(ce))
	C = U
	aH = V
	goto x
ae:
	if r != 0 {
		goto ag
	}
ah:
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	U = cd
	V = cc
	goto af
ag:
	base.MemoryCopy(m, B, A, r)
	goto ah
y:
	if W != 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cg == C+8 {
		goto ai
	}
aj:
	goto z
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	goto aj
A:
	X = 0
	ci = m.G1
	if ci == 2 {
		goto ak
	}
	k = C
	aJ = X
al:
	cp = m.G1
	if cp == 2 {
		goto am
	}
	aK = X
an:
	cw = m.G1
	if cw == 0 {
		goto ao
	}
	Y = X
	s = aJ
ap:
	cx = m.G1
	if cx == 0 {
		goto aq
	}
	aM = Y
ar:
	cz = m.G1
	if cz == 0 {
		goto as
	}
at:
	cG = m.G1
	aR = 0
	if base.B2i32(cG == aR)|base.B2i32(aK == aR) != 0 {
		goto au
	}
av:
	cI = m.G1
	if cI == 0 {
		goto aw
	}
ax:
	cJ = m.G1
	if cJ == 0 {
		goto ay
	}
b:
	cK = m.G1
	if cK == 0 {
		goto az
	}
f:
	aU = 1
	cU = m.G1
	if cU == aU {
		aW = W
		aX = C
		aY = r
		aZ = aF
		a0 = aH
		a1 = B
		a2 = aU
		goto d
	}
	goto B
ak:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 8
	cm = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(aI)))
	co = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	k = cn
	aJ = co
	goto al
aA:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aS
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = k
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = s
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	goto f
am:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aK = cv
	goto an
ao:
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Y = base.B2i32(aL == 0)
	s = aL
	goto ap
aq:
	if Y != 0 {
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	aM = base.B2i32(cy != 1)
	goto ar
as:
	if aM != 0 {
		goto ax
	}
	cA = *(*int32)(unsafe.Add(a, _consts[8]))
	aN = s - cA
	if uint32(aN) <= 131071 {
		goto aB
	}
	aO = *(*int32)(unsafe.Add(a, _consts[9]))
	cD = *(*int32)(unsafe.Add(a, _consts[10]))
	D = cD
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D == aO {
		goto at
	}
	t = D - 8
	cE = *(*int32)(unsafe.Add(a, uint32(D-4)))
	aP = s - cE
	if 131071 < uint32(aP) {
		D = t
		goto aC
	}
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	aQ = int32(int64(cF) | int64(int32(1)<<(uint(int32(uint32(aP)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if t == aO {
		goto b
	}
	if aQ != -1 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn2105(m, 28484448, t)
	a = m.M
	c = m.StepsLeft
	goto b
aB:
	cB = 28484448
	cC = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = int32(int64(cC) | int64(int32(1)<<(uint(int32(uint32(aN)>>12))%32)))
	goto b
au:
	aS = 0
	m.StepsLeft = c - 1
	Fn5113(m, 25330095, aS)
	a = m.M
	c = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aA
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = c - 1
	Fn5750(m, s)
	a = m.M
	c = m.StepsLeft
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto f
C:
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if E != b+8 {
		aV = *(*int32)(unsafe.Add(a, uint32(E)+12))
		cW = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(E)+12)) = cW
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
		cX = *(*int32)(unsafe.Add(a, uint32(aV)))
		*(*int32)(unsafe.Add(a, uint32(b))) = cX
		goto c
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	m.StepsLeft = c
	return e
D:
	m.StepsLeft = c
	return e
}
func Fn2263(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aC, aD, aE, aF, aG, v, aH, aI, aJ, aK, c, k, r, V, aL int32
	var aM, aN, aO, aP, aQ, aR, d, aS, n, aT, aU, W, X, Y, f, e int32
	var aV, J, Z, aW, aa, aX, aY, aZ, ab, a0, w, a1, a2, K, l, ac int32
	var a3, a4, a5, a6, ad, a7, o, a8, ae, a9, af, ba, bb, bc, bd, be int32
	var ag, bf, bg, x, ah, bh, bi, bj, bk, bl, bm, bn, ai, bo, bp, y int32
	var bq, aj, L, br, bs, p, bt, ak, bu, al, bv, bw, bx, by, bz, bA int32
	var am, bB, bC, bD, an, bE, N, bF, z, bG, bH, A, bI, bJ, bK, q int32
	var s, t, bL, bM, bN, O, B, C, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var D, bW, bX, bY, bZ, b0, b1, b2, P, b3, ao, b4, b5, E, b6, b7 int32
	var ap, b8, aq, b9, ar, as, ca, cb, cc, cd, ce, at, cf, cg, ch, ci int32
	var cj, au, ck, F, cl, cm, cn, Q, R, S, co, cp, cq, cr, cs, ct int32
	var cu, cv, G, cw, cx, cy, cz, cA, cB, cC, T, cD, av, cE, cF, H int32
	var cG, cH, aw, cI, ax, cJ, ay, az, cK, cL, cM, cN, cO, aA, cP, cQ int32
	var cR, cS, cT, aB, cU, U, cV, cW, cX, g, h, i, j, cY, cZ, c0 int32
	var c1, c2, c3, I, c4, c5, c6 int32
	u = 0
	aC = m.G1
	if aC == 2 {
		goto i
	}
	c = l0
	k = l1
	r = u
	V = u
j:
	aL = m.G1
	if aL == 2 {
		goto k
	}
	d = u
l:
	aS = m.G1
	if aS != 0 {
		goto m
	}
	n = base.B2i32(c == 0)
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	Y = u
	f = r
	e = n
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
r:
	aW = m.G1
	aa = 0
	if base.B2i32(aW == aa)|base.B2i32(d == aa) != 0 {
		goto s
	}
t:
	aY = m.G1
	if aY == 0 {
		goto u
	}
v:
	aZ = m.G1
	if aZ != 0 {
		goto w
	}
	ab = c + 20
	if f&1 == 0 {
		goto x
	}
	w = ab
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+52)))
	if a2&2 != 0 {
		O = w
		B = f
		C = e
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if K == 0 {
		Q = K
		R = f
		S = e
		goto A
	}
	l = K
	ac = base.B2i32(k&255 == 14)
B:
	a3 = m.G1
	if ac|a3 == 0 {
		goto C
	}
D:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
	o = l
F:
	a8 = m.G1
	if base.B2i32(a8 == 0)&base.B2i32(uint32(o) <= 1073741823) != 0 {
		goto G
	}
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
	N = o
I:
	bF = m.G1
	if bF == 0 {
		goto J
	}
	z = N
b:
	bG = m.G1
	if bG == 0 {
		goto K
	}
	A = z
L:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
N:
	bK = m.G1
	if bK == 0 {
		goto O
	}
	q = A
	s = f
	t = e
c:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(d == 4) != 0 {
		goto P
	}
Q:
	bN = m.G1
	if bN == 0 {
		goto R
	}
	O = q
	B = s
	C = t
z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(d == 5) != 0 {
		goto S
	}
	F = O
T:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
V:
	cn = m.G1
	if cn == 0 {
		goto W
	}
	Q = F
	R = B
	S = C
A:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(d == 7) != 0 {
		goto X
	}
	U = Q
Y:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(d == 8) != 0 {
		goto Z
	}
aa:
	cX = m.G1
	if cX == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	aI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c = aH
	k = aI
	r = aK
	V = aJ
	goto j
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = j
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	m.StepsLeft = b
	return 0
k:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	d = aR
	goto l
m:
	n = V
	goto n
o:
	if n != 0 {
		q = c
		s = r
		t = n
		goto c
	}
	if c&3 != 0 {
		q = c
		s = r
		t = n
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 12 {
		q = c
		s = r
		t = n
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = W & -2
	Y = X
	f = W
	e = X
	goto p
q:
	J = Y
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 27710616 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if Z != 0 {
		J = Z
		goto ac
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn5123(m, e, 27710616)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		g = c
		h = f
		i = e
		j = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	l = c
	ac = e
	goto B
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	w = a0
	goto y
C:
	if k == 0 {
		z = l
		goto b
	}
	if k&3 != 0 {
		z = l
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a4&31 != 20 {
		z = l
		goto b
	}
	goto D
E:
	m.StepsLeft = b - 1
	a6 = Fn2266(m, k, l)
	a = m.M
	b = m.StepsLeft
	ad = 1
	a7 = m.G1
	if a7 == ad {
		g = l
		h = f
		i = e
		j = ad
		goto a
	}
	o = a6
	goto F
G:
	ae = 1
	m.StepsLeft = b
	return o<<(uint(ae)%32) | ae
H:
	af = 0
	ba = m.G1
	if ba == 2 {
		goto ad
	}
	x = o
	ah = af
ae:
	bh = m.G1
	if bh == 2 {
		goto af
	}
	ai = af
ag:
	bo = m.G1
	if bo == 0 {
		goto ah
	}
	y = ah
ai:
	bq = m.G1
	aj = 0
	if base.B2i32(bq == aj)|base.B2i32(ai == aj) != 0 {
		goto aj
	}
	p = y
ak:
	bt = m.G1
	if bt == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = m.G1
	if bE == 1 {
		g = o
		h = f
		i = e
		j = 2
		goto a
	}
	N = an
	goto I
ad:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ag)))
	bg = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	x = bf
	ah = bg
	goto ae
am:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(am))) = x
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = y
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	an = 0
	goto d
af:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ai = bn
	goto ag
ah:
	bp = *(*int32)(unsafe.Add(a, _consts[12]))
	y = bp
	goto ai
aj:
	L = 1
	m.StepsLeft = b - 1
	br = Fn4221(m, y, L, L)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == L {
		goto am
	}
	p = br
	goto ak
al:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if ak&16384 != 0 {
		goto an
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = x
	al = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = al
	an = p
	goto d
an:
	*(*int32)(unsafe.Add(a, uint32(p))) = ak&-16744449 | 32768
	al = x
	goto ao
J:
	m.StepsLeft = b
	return N
K:
	bH = *(*int32)(unsafe.Add(a, _consts[13]))
	A = bH
	goto L
M:
	m.StepsLeft = b - 1
	Fn5083(m, A, 25235428, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		g = A
		h = f
		i = e
		j = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn5124(m, q, 25181790)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		g = q
		h = s
		i = t
		j = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bP = m.G1
	if bP == 2 {
		goto ap
	}
	D = 25229267
aq:
	bW = m.G1
	if bW == 2 {
		goto ar
	}
	P = 0
as:
	b3 = m.G1
	ao = 0
	if base.B2i32(b3 == ao)|base.B2i32(P == ao) != 0 {
		goto at
	}
	E = D
au:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(P == 1) != 0 {
		goto av
	}
	aq = E
aw:
	b9 = m.G1
	if b9 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ck = m.G1
	if ck == 1 {
		g = O
		h = B
		i = C
		j = 5
		goto a
	}
	F = au
	goto T
ap:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	D = bV
	goto aq
f:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = as
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + at
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ar
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + at
	au = 0
	goto e
ar:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	P = b2
	goto as
at:
	m.StepsLeft = b - 1
	b4 = Fn9550(m, D)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		ar = D
		as = 0
		goto f
	}
	E = b4
	goto au
av:
	m.StepsLeft = b - 1
	b7 = Fn10617(m, E)
	a = m.M
	b = m.StepsLeft
	ap = 1
	b8 = m.G1
	if b8 == ap {
		ar = E
		as = ap
		goto f
	}
	aq = b7
	goto aw
ax:
	au = aq
	goto e
U:
	m.StepsLeft = b - 1
	Fn5083(m, F, 25263878, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		g = F
		h = B
		i = C
		j = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cp = m.G1
	if cp == 2 {
		goto ay
	}
	G = 25229267
az:
	cw = m.G1
	if cw == 2 {
		goto aA
	}
	T = 0
aB:
	cD = m.G1
	av = 0
	if base.B2i32(cD == av)|base.B2i32(T == av) != 0 {
		goto aC
	}
	H = G
aD:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(T == 1) != 0 {
		goto aE
	}
	ax = H
aF:
	cJ = m.G1
	if cJ == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cU = m.G1
	if cU == 1 {
		g = Q
		h = R
		i = S
		j = 7
		goto a
	}
	U = aB
	goto Y
ay:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	G = cv
	goto az
h:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = az
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + aA
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ay
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + aA
	aB = 0
	goto g
aA:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	T = cC
	goto aB
aC:
	m.StepsLeft = b - 1
	cE = Fn9550(m, G)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		ay = G
		az = 0
		goto h
	}
	H = cE
	goto aD
aE:
	m.StepsLeft = b - 1
	cH = Fn10617(m, H)
	a = m.M
	b = m.StepsLeft
	aw = 1
	cI = m.G1
	if cI == aw {
		ay = H
		az = aw
		goto h
	}
	ax = cH
	goto aF
aG:
	aB = ax
	goto g
Z:
	m.StepsLeft = b - 1
	Fn5083(m, U, 25180844, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		g = U
		h = R
		i = S
		j = 8
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, ad, ae, af, ag, ah, o, ai, aj, ak, al, am, O, d, D, f int32
	var E, an, ao, ap, aq, ar, as, at, e, au, av, g, aw, b, s, ax int32
	var ay, t, h, az, P, aA, aB, u, aC, v, p, aD, Q, aE, aF, R int32
	var w, S, T, U, V, aG, aH, aI, x, F, G, aJ, aK, aL, H, W int32
	var I, X, aM, y, z, aN, aO, A, Y, q, J, aP, B, aQ, aR, aS int32
	var Z, aT, K, aU, aV, C, aW, aX, aY, aa, aZ, a0, ab, ac, L, a1 int32
	var i, j, k, l, n, a2, a3, a4, a5, a6, a7, r, a8, a9, ba int32
	N = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	O = l0
	d = l1
	D = l2
	f = l3
	E = N
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	e = N
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	b = O
	s = D
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	t = s
	h = E
j:
	az = m.G1
	P = 0
	if base.B2i32(az == P)|base.B2i32(e == P) != 0 {
		goto k
	}
	u = t
l:
	aC = m.G1
	if aC == 0 {
		goto m
	}
	v = u
	p = f
n:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	x = d
	F = v
	G = h
r:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
t:
	aL = m.G1
	if aL == 0 {
		L = p
		goto b
	}
	H = x
	W = F
	I = p
	X = G
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
	y = W
	z = X
w:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
y:
	A = H
	Y = y
	q = I
	J = z
z:
	aP = m.G1
	if aP != 0 {
		goto A
	}
	B = b + 4172
B:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
D:
	aS = m.G1
	if aS == 0 {
		goto E
	}
	K = A
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
	C = q
H:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
J:
	aY = m.G1
	if aY == 0 {
		L = C
		goto b
	}
	aa = C
K:
	aZ = m.G1
	if aZ == 0 {
		goto L
	}
	ac = aa
M:
	L = ac
b:
	a1 = m.G1
	if a1 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+12))
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = ai
	d = am
	D = aj
	f = ak
	E = al
	goto d
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = n
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	m.StepsLeft = c
	return 0
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	e = at
	goto f
g:
	av = m.G0
	g = av - 4192
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = D
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))) = f
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	b = g
	s = base.B2i32(aw == 47)
	goto h
i:
	if s != 0 {
		A = d
		Y = s
		q = f
		J = E
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, _consts[19]))
	t = b - -64
	h = ay
	goto j
k:
	m.StepsLeft = c - 1
	aA = m.T0[h].(func(*base.Module, int32, int32) int32)(m, t, 4096)
	a = m.M
	c = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		i = d
		j = t
		k = f
		l = h
		n = 0
		goto a
	}
	u = aA
	goto l
m:
	if u != 0 {
		H = d
		W = u
		I = f
		X = h
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 48959
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25269632
	v = b + 48
	p = 14
	goto n
o:
	m.StepsLeft = c - 1
	Fn2269(m, 14, 25303602, v)
	a = m.M
	c = m.StepsLeft
	Q = 1
	aE = m.G1
	if aE == Q {
		i = d
		j = v
		k = p
		l = h
		n = Q
		goto a
	}
	goto p
q:
	R = b + 32
	w = *(*int32)(unsafe.Add(a, _consts[20]))
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	if S == 0 {
		goto O
	}
	U = S
P:
	if uint32(w) <= 76 {
		goto Q
	}
	V = 0
R:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[22]))))
	aH = *(*int32)(unsafe.Add(a, uint32(U)+20))
	m.StepsLeft = c - 1
	aI = Fn12609(m, aG+28450256, aH)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25281621
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48959
	x = b + 16
	F = w
	G = R
	goto r
O:
	T = 28749892
	*(*int32)(unsafe.Add(a, _consts[21])) = T
	U = T
	goto P
Q:
	V = w
	goto R
s:
	m.StepsLeft = c - 1
	Fn2269(m, 14, 25208657, x)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		i = x
		j = F
		k = p
		l = G
		n = 2
		goto a
	}
	goto t
v:
	y = b + 4172
	z = b - -64
	goto w
x:
	m.StepsLeft = c - 1
	Fn2323(m, y, z)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		i = H
		j = y
		k = I
		l = z
		n = 3
		goto a
	}
	goto y
A:
	B = Y
	goto B
C:
	m.StepsLeft = c - 1
	Fn2323(m, B, A)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		i = A
		j = B
		k = q
		l = J
		n = 4
		goto a
	}
	goto D
E:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(q+Z))) = uint8(aT)
	K = base.B2i32(Z < 2)
	goto F
G:
	if K == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 48965
	*(*int32)(unsafe.Add(a, uint32(b))) = 25269632
	C = 14
	goto H
S:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if aV == 0 {
		aa = q
		goto K
	}
	goto T
I:
	m.StepsLeft = c - 1
	Fn2269(m, 14, 25303602, b)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		i = K
		j = B
		k = C
		l = J
		n = 5
		goto a
	}
	goto J
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if a0 != 0 {
		goto U
	}
	ab = 0
V:
	ac = ab
	goto M
U:
	ab = 512
	goto V
N:
	m.G0 = b + 4192
	m.StepsLeft = c
	return L
}
func Fn2358(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ad, ae, af, ag, ah, h, ai, aj, ak, al, am, an, i, J, K int32
	var r, L, N, ao, ap, aq, ar, as, at, au, s, av, aw, O, j, w int32
	var d, ax, P, k, p, ay, Q, R, q, t, az, S, aA, aB, aC, T int32
	var aD, aE, e, x, aF, U, aG, f, V, aH, W, l, y, aI, X, Y int32
	var z, A, aJ, aK, aL, aM, Z, aN, aO, aa, u, aP, aQ, ab, n, aR int32
	var B, aS, v, C, aT, aU, ac, c, aV, D, E, F, G, H, I, aW int32
	var aX, aY, aZ, a0, a1, o, a2, a3, a4 int32
	g = 0
	ad = m.G1
	if ad == 2 {
		goto f
	}
	i = l0
	J = g
	K = g
	r = g
	L = g
	N = g
g:
	ao = m.G1
	if ao == 2 {
		goto h
	}
	s = g
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	j = J
	w = K
	d = L
k:
	ax = m.G1
	if ax == 0 {
		goto l
	}
	k = w
	p = N
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
	q = i
	t = k
o:
	az = m.G1
	S = 0
	if base.B2i32(az == S)|base.B2i32(s == S) != 0 {
		goto p
	}
q:
	aB = m.G1
	if aB == 0 {
		goto r
	}
s:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
u:
	aE = m.G1
	if aE == 0 {
		goto v
	}
	e = q
	x = t
c:
	aF = m.G1
	if aF == 0 {
		goto w
	}
	f = j
	V = x
x:
	aH = m.G1
	if aH == 0 {
		goto y
	}
	l = V
	y = p
z:
	aI = m.G1
	if aI == 0 {
		goto A
	}
	z = r
	A = y
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
D:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(s == 2) != 0 {
		goto E
	}
	aa = f
F:
	u = aa
G:
	aP = m.G1
	if aP == 0 {
		goto H
	}
	ab = u
I:
	n = ab
d:
	aR = m.G1
	if aR == 0 {
		goto J
	}
	v = e
	C = n
e:
	aT = m.G1
	if aT == 0 {
		goto K
	}
	ac = C
L:
	c = ac
a:
	aV = m.G1
	if aV == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(h)+16))
	an = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i = ai
	J = aj
	K = ak
	r = an
	L = al
	N = am
	goto g
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = I
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = G
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 24
	m.StepsLeft = b
	return 0
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	s = au
	goto i
j:
	aw = m.G0
	O = aw - 32
	m.G0 = O
	j = 25167726
	w = base.B2i32(i == 0)
	d = O
	goto k
l:
	if w != 0 {
		c = j
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+93)))
	k = P
	p = P - 109
	goto m
n:
	switch p {
	case 0, 9:
		e = i
		x = k
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8:
		R = k
		goto N
	default:
	}
	Q = base.B2i32(k == 186)
	if k == 186 {
		e = i
		x = Q
		goto c
	}
	R = Q
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25285498
	q = d + 16
	t = R
	goto o
p:
	m.StepsLeft = b - 1
	Fn2269(m, 21, 25215506, q)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		D = q
		E = j
		F = t
		G = r
		H = p
		I = 0
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 195365
	*(*int32)(unsafe.Add(a, uint32(d))) = 25261676
	goto s
t:
	m.StepsLeft = b - 1
	Fn2269(m, 21, 25303602, d)
	a = m.M
	b = m.StepsLeft
	T = 1
	aD = m.G1
	if aD == T {
		D = q
		E = j
		F = t
		G = r
		H = p
		I = T
		goto b
	}
	goto u
v:
	c = 25261649
	goto a
w:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if U != 0 {
		c = j
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+64))
	f = aG
	V = U
	goto x
y:
	if f != 0 {
		W = *(*int32)(unsafe.Add(a, uint32(e)+312))
		l = W
		y = base.B2i32(W == 0)
		goto z
	}
	v = 0
	C = f
	goto e
A:
	if y != 0 {
		n = f
		goto d
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	Y = 514
	z = base.B2i32(X&Y != Y)
	A = X
	goto B
C:
	if z != 0 {
		goto O
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	if aK == 1 {
		aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
		u = aL
		goto G
	}
O:
	if A&1 != 0 {
		n = f
		goto d
	}
	goto D
E:
	Z = 1
	m.StepsLeft = b - 1
	aN = Fn2296(m, l, Z)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == Z {
		D = e
		E = f
		F = l
		G = z
		H = A
		I = 2
		goto b
	}
	aa = aN
	goto F
H:
	if u != 0 {
		c = u
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ab = aQ
	goto I
J:
	switch n - 100 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	if n == 516 {
		c = 25317779
		goto a
	}
	B = n & 255
	aS = base.B2i32(uint32(B) <= 28)
	if uint32(B) <= 28 {
		v = B
		C = aS
		goto e
	}
	c = 25213434
	goto a
Q:
	c = 25271724
	goto a
P:
	c = 25271702
	goto a
K:
	if int32(1)<<(uint(v)%32)&21037060 == 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[23])))
		ac = aU
		goto L
	}
	c = 25213434
	goto a
M:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
}
func Fn2406(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ag, ah, ai, aj, ak, j, al, am, an, ao, ap, aq, c, L, N int32
	var O, P, Q, ar, as, at, au, av, aw, ax, g, ay, r, B, az, aA int32
	var R, aB, aC, aD, C, D, aE, aF, S, T, s, t, u, e, E, aG int32
	var U, aH, V, F, aI, aJ, aK, W, f, aL, X, Y, v, d, aM, aN int32
	var Z, aa, w, aO, ab, aP, aQ, aR, ac, aS, x, h, aT, aU, aV, aW int32
	var aX, y, aY, aZ, z, a0, a1, a2, G, a3, a4, a5, a6, a7, ad, ae int32
	var af, H, a8, a9, A, ba, bb, I, J, K, bc, bd, be, k, l, n int32
	var o, p, bf, bg, bh, bi, bj, bk, q, bl, bm, bn int32
	_, _ = a4, a6
	i = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	c = l0
	L = i
	N = i
	O = i
	P = i
	Q = i
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	g = i
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	s = L
	t = N
	u = O
	e = P
	E = Q
h:
	aG = m.G1
	if s != 0 {
		goto i
	}
	U = 1
j:
	if U != 0 {
		goto k
	}
	f = u
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	v = s
	d = t
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
p:
	aN = m.G1
	if aN|d == 0 {
		goto q
	}
	w = v
r:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	ac = w
v:
	aS = m.G1
	if aS == 0 {
		goto w
	}
x:
	x = ac
	h = f
y:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
A:
	aV = m.G1
	if aV == 0 {
		goto B
	}
	y = x
C:
	aY = m.G1
	if aY == 0 {
		goto D
	}
	z = y
E:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	G = e
G:
	a3 = m.G1
	if a3 == 0 {
		goto H
	}
	ae = z
I:
	af = ae
	H = G
J:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
	A = af
L:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	I = A
	J = h
	K = H
b:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
P:
	be = m.G1
	if be == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = al
	L = ap
	N = aq
	O = am
	P = an
	Q = ao
	goto d
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = p
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = E
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 24
	m.StepsLeft = b
	return 0
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	g = ax
	goto f
g:
	if c == 0 {
		goto R
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	B = *(*int32)(unsafe.Add(a, uint32(r)+4))
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R != 0 {
		goto S
	}
T:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aC != 0 {
		goto U
	}
	S = B
V:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = base.B2i32(T == 0)
	t = T
	u = R
	e = S
	E = aA
	goto h
R:
	m.StepsLeft = b
	return 0
S:
	aB = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aB - 1
	goto T
U:
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aD + 96
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	aE = base.B2i32(c != D)
	if c != D {
		C = D + 48
		goto W
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	S = aE
	goto V
i:
	U = aG
	goto j
k:
	aH = m.G1
	V = 0
	if base.B2i32(aH == V)|base.B2i32(g == V) != 0 {
		goto X
	}
Y:
	aJ = m.G1
	if aJ != 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	W = aK
aa:
	f = W
	goto l
X:
	F = 0
	m.StepsLeft = b - 1
	Fn2407(m, t, F, F)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		k = s
		l = t
		n = u
		o = e
		p = F
		goto a
	}
	goto Y
Z:
	W = u
	goto aa
m:
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if X == 101 {
		goto ab
	}
	Y = X
ac:
	v = base.B2i32(f == 0)
	d = Y
	goto n
ab:
	Y = 0
	goto ac
o:
	if v != 0 {
		I = v
		J = f
		K = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = d
	goto p
q:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+312))
	aa = base.B2i32(Z == 0)
	if Z == 0 {
		ac = aa
		goto v
	}
	w = aa
	goto r
s:
	m.StepsLeft = b - 1
	Fn2355(m, f, d)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aP = m.G1
	if aP == ab {
		k = w
		l = d
		n = f
		o = e
		p = ab
		goto a
	}
	goto t
u:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	x = w
	h = aR
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = -1
	goto x
z:
	m.StepsLeft = b - 1
	Fn2359(m, h)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		k = x
		l = d
		n = h
		o = e
		p = 2
		goto a
	}
	goto A
B:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW == 0 {
		I = x
		J = h
		K = e
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[24]))
	y = base.B2i32(aX == 0)
	goto C
D:
	if y != 0 {
		af = y
		H = e
		goto J
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[25]))
	z = aZ
	goto E
F:
	m.StepsLeft = b - 1
	a1 = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		k = z
		l = d
		n = h
		o = e
		p = 3
		goto a
	}
	G = a1
	goto G
H:
	a4 = 28484856
	a5 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = a5 - G
	a6 = 28484892
	a7 = *(*int32)(unsafe.Add(a, _consts[27]))
	ad = a7 - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = ad
	ae = ad
	goto I
K:
	a9 = *(*int32)(unsafe.Add(a, _consts[28]))
	A = a9
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		k = A
		l = d
		n = h
		o = H
		p = 4
		goto a
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn2359(m, E)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		k = I
		l = d
		n = J
		o = K
		p = 5
		goto a
	}
	goto P
Q:
	m.StepsLeft = b
	return d
}
func Fn2624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bi, bj, bk, bl, bm, d, bn, bo, bp, bq, br, bs, bt, bu, e int32
	var t, h, u, aw, V, v, W, bv, bw, bx, by, bz, bA, bB, w, bC int32
	var bD, x, bE, ax, y, bF, bG, bH, bI, bJ, l, bK, bL, bM, bN, X int32
	var Y, ay, az, bO, bP, bQ, bR, bS, bT, bU, aA, bV, bW, Z, z, aa int32
	var A, bX, aB, bY, bZ, B, b0, aC, b1, b2, b3, b4, b5, b6, n, b7 int32
	var b8, b9, ca, cb, C, cc, aD, aE, aF, aG, c, k, i, aH, cd, ce int32
	var cf, D, E, cg, ch, aI, ci, f, cj, aJ, aK, ab, aL, aM, aN, aO int32
	var ck, F, G, ac, H, ad, cl, I, cm, cn, co, cp, cq, o, cr, cs int32
	var ct, cu, ae, af, aP, aQ, cv, cw, cx, cy, cz, cA, cB, aR, cC, cD int32
	var ag, J, ah, K, cE, aS, cF, cG, L, cH, aT, cI, cJ, cK, cL, cM int32
	var cN, p, cO, cP, cQ, cR, cS, aU, aV, aW, aX, aY, cT, aZ, a0, cU int32
	var q, N, O, cV, P, a1, cW, a2, a3, a4, Q, a5, cX, a6, a7, ai int32
	var a8, cY, a9, ba, r, cZ, aj, ak, al, am, an, ao, c0, c1, c2, c3 int32
	var c4, c5, g, c6, c7, c8 int32
	var c9, da, R, ap, db, aq, dc, bb, bc, ar, s, S, bd, be, bf, T int64
	var as, dd, at, de, bg, bh, U, au, av int64
	j = 0
	bi = m.G1
	if bi == 2 {
		goto f
	}
	e = l0
	t = l1
	h = l2
	R = l3
	u = j
	aw = j
	V = j
	ap = 0
	v = j
	W = j
g:
	bv = m.G1
	if bv == 2 {
		goto h
	}
	w = j
i:
	bC = m.G1
	if bC == 0 {
		goto j
	}
	x = aw
k:
	bE = m.G1
	ax = 0
	if base.B2i32(bE == ax)|base.B2i32(w == ax) != 0 {
		goto l
	}
	ar = ap
m:
	cb = m.G1
	if cb != 0 {
		goto n
	}
	C = base.B2i32(ar < 0)
o:
	cc = m.G1
	if cc == 0 {
		goto p
	}
	aD = C
	aE = V
	aF = v
q:
	s = R
	aG = u
	c = aD
	k = aE
	S = ar
	i = aF
	aH = W
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = m.G1
	if cd == 0 {
		goto s
	}
	D = aG
	E = aH
t:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(w == 1) != 0 {
		goto u
	}
	f = D
v:
	cj = m.G1
	if cj == 0 {
		goto w
	}
	T = s
	F = f
	G = c
	ac = k
	as = S
	H = i
	ad = E
x:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(w == 2) != 0 {
		goto y
	}
	U = as
z:
	cS = m.G1
	if cS == 0 {
		goto A
	}
	aV = F
B:
	aW = aV
	aX = G
	aY = H
C:
	cT = m.G1
	if cT == 0 {
		goto D
	}
	q = aW
	N = aX
	O = aY
b:
	cV = m.G1
	if cV == 0 {
		goto E
	}
	a2 = q
	a3 = N
F:
	a4 = e
	Q = a2
	a5 = a3
G:
	cX = m.G1
	if cX == 0 {
		goto H
	}
	a7 = a4
	ai = Q
	a8 = a5
I:
	cY = m.G1
	if cY == 0 {
		goto J
	}
	ba = a8
K:
	r = ba
a:
	cZ = m.G1
	if cZ == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 48
	bm = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	br = *(*int32)(unsafe.Add(a, uint32(d)+24))
	da = *(*int64)(unsafe.Add(a, uint32(d)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+44))
	e = bn
	t = bo
	h = bp
	R = c9
	u = bq
	aw = br
	V = bu
	ap = da
	v = bs
	W = bt
	goto g
c:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = ao
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = al
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 48
	m.StepsLeft = b
	return 0
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	w = bB
	goto i
j:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = bD
	goto k
l:
	y = 0
	bF = m.G1
	if bF == 2 {
		goto M
	}
	X = x
	aq = R
	Y = y
	ay = y
	az = y
N:
	bO = m.G1
	if bO == 2 {
		goto O
	}
	aA = y
P:
	bV = m.G1
	if bV == 0 {
		goto Q
	}
	z = Y
	aa = ay
	A = az
R:
	bX = m.G1
	aB = 0
	if base.B2i32(bX == aB)|base.B2i32(aA == aB) != 0 {
		goto S
	}
	B = z
T:
	b0 = m.G1
	if b0 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ca = m.G1
	if ca == 1 {
		au = R
		aj = u
		ak = x
		al = V
		av = ap
		am = v
		an = W
		ao = 0
		goto c
	}
	ar = bc
	goto m
M:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 24
	bJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	db = *(*int64)(unsafe.Add(a, uint32(l)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+20))
	X = bK
	aq = db
	Y = bL
	ay = bN
	az = bM
	goto N
V:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aa
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 24
	bc = 0
	goto d
O:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aA = bU
	goto P
Q:
	bW = m.G0
	Z = bW - 16
	m.G0 = Z
	z = Y & 255
	aa = Z + 8
	A = Z
	goto R
S:
	m.StepsLeft = b - 1
	bY = Fn12515(m, X, aq, z, aa)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto V
	}
	B = bY
	goto T
U:
	if B != 0 {
		goto W
	}
	dc = *(*int64)(unsafe.Add(a, uint32(A)+8))
	bb = dc
X:
	m.G0 = A + 16
	bc = bb
	goto d
W:
	if B == 76 {
		goto Y
	}
	aC = B
Z:
	*(*int32)(unsafe.Add(a, _consts[20])) = aC
	bb = -1
	goto X
Y:
	aC = 70
	goto Z
n:
	C = x
	goto o
p:
	if C != 0 {
		aW = u
		aX = C
		aY = v
		goto C
	}
	aD = h
	aE = t
	aF = 0
	goto q
s:
	ce = *(*int32)(unsafe.Add(a, _consts[29]))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = cf
	E = ce
	goto t
u:
	m.StepsLeft = b - 1
	ch = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, D, k, c)
	a = m.M
	b = m.StepsLeft
	aI = 1
	ci = m.G1
	if ci == aI {
		au = s
		aj = D
		ak = c
		al = k
		av = S
		am = i
		an = E
		ao = aI
		goto c
	}
	f = ch
	goto v
w:
	if f == c {
		goto aa
	}
	aJ = 0
	aK = base.B2i32(aJ <= f)
	if aK == aJ {
		goto ab
	}
	if f == 0 {
		goto ac
	}
	bd = base.I64_extend_i32_u(f)
	be = bd + s
	aL = c - f
	aM = f + k
	bf = bd
	aN = f + i
	aO = aK
ad:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = be
	F = ck
	G = aL
	ac = aM
	as = bf
	H = aN
	ad = aO
	goto x
aa:
	q = c
	N = c
	O = i
	goto b
ab:
	ab = *(*int32)(unsafe.Add(a, _consts[20]))
	if ab == 27 {
		be = s
		aL = c
		aM = k
		bf = S
		aN = i
		aO = ab
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ab
	q = f
	N = c
	O = 0
	goto b
ac:
	q = 0
	N = c
	O = i
	goto b
y:
	I = 0
	cm = m.G1
	if cm == 2 {
		goto ae
	}
	ae = F
	at = T
	af = I
	aP = I
	aQ = I
af:
	cv = m.G1
	if cv == 2 {
		goto ag
	}
	aR = I
ah:
	cC = m.G1
	if cC == 0 {
		goto ai
	}
	J = af
	ah = aP
	K = aQ
aj:
	cE = m.G1
	aS = 0
	if base.B2i32(cE == aS)|base.B2i32(aR == aS) != 0 {
		goto ak
	}
	L = J
al:
	cH = m.G1
	if cH == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cR = m.G1
	if cR == 1 {
		au = T
		aj = F
		ak = G
		al = ac
		av = as
		am = H
		an = ad
		ao = 2
		goto c
	}
	U = bh
	goto z
ae:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 24
	cq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	dd = *(*int64)(unsafe.Add(a, uint32(o)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ae = cr
	at = dd
	af = cs
	aP = cu
	aQ = ct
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
	p = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ah
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 24
	bh = 0
	goto e
ag:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aR = cB
	goto ah
ai:
	cD = m.G0
	ag = cD - 16
	m.G0 = ag
	J = af & 255
	ah = ag + 8
	K = ag
	goto aj
ak:
	m.StepsLeft = b - 1
	cF = Fn12515(m, ae, at, J, ah)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto an
	}
	L = cF
	goto al
am:
	if L != 0 {
		goto ao
	}
	de = *(*int64)(unsafe.Add(a, uint32(K)+8))
	bg = de
ap:
	m.G0 = K + 16
	bh = bg
	goto e
ao:
	if L == 76 {
		goto aq
	}
	aT = L
ar:
	*(*int32)(unsafe.Add(a, _consts[20])) = aT
	bg = -1
	goto ap
aq:
	aT = 70
	goto ar
A:
	aU = base.B2i32(0 <= U)
	if 0 <= U {
		s = T
		aG = aU
		c = G
		k = ac
		S = U
		i = H
		aH = ad
		goto r
	}
	aV = aU
	goto B
D:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a0
	cU = base.B2i32(h == -1)
	if h == -1 {
		r = aZ
		goto a
	}
	a4 = cU
	Q = a0
	a5 = aZ
	goto G
E:
	P = q + O
	if P == h {
		r = 0
		goto a
	}
	a1 = base.B2i32(0 <= P)
	if 0 <= P {
		a7 = e
		ai = P
		a8 = a1
		goto I
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a2 = cW
	a3 = a1
	goto F
H:
	a6 = 8458
	switch Q - 60 {
	case 0, 8:
		r = a6
		goto a
	case 1, 2, 3, 4, 5, 6, 7:
		goto as
	default:
	}
	if Q == 29 {
		r = a6
		goto a
	}
as:
	m.StepsLeft = b
	return 266
J:
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = 0
	a9 = h - ai
	if a9 != 0 {
		goto at
	}
au:
	ba = 522
	goto K
at:
	base.MemoryFill(m, t+ai, int32(0), a9)
	goto au
L:
	m.StepsLeft = b
	return r
}
func Fn2627(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, az, aA, aB, aC, aD, g, aE, aF, aG, aH, aI, aJ, e, V, t int32
	var W, u, v, aK, aL, aM, aN, aO, aP, aQ, f, aR, aS, X, aT, c int32
	var w, aU, Y, aV, aW, aX, aY, aZ, a0, a1, x, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, Z, ba, bb, y, bc, aa, bd, be, bf, bg, bh, ab, bi int32
	var bj, bk, bl, bm, K, bn, L, bo, z, bp, A, ac, ad, ae, af, ag int32
	var ah, bq, br, ai, aj, B, N, C, O, bs, ak, bt, bu, d, al, am int32
	var an, bv, P, bw, bx, by, D, h, s, i, bz, bA, bB, Q, bC, bD int32
	var E, bE, bF, bG, bH, bI, bJ, bK, bL, F, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, ao, bU, bV, G, bW, ap, bX, bY, bZ, b0, b1, aq, b2, b3 int32
	var b4, b5, b6, R, b7, ar, b8, b9, ca, H, I, cb, cc, cd, S, ce int32
	var T, J, as, at, au, av, cf, cg, ch, aw, ax, ay, ci, cj, ck, cl int32
	var cm, U, cn, j, k, l, n, o, p, co, cp, cq, cr, cs, ct, q int32
	var cu, cv, cw int32
	r = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	e = l0
	V = l1
	t = r
	W = r
	u = r
	v = r
g:
	aK = m.G1
	if aK == 2 {
		goto h
	}
	f = r
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	c = V
	w = W
k:
	aU = m.G1
	Y = 0
	if base.B2i32(aU == Y)|base.B2i32(f == Y) != 0 {
		goto l
	}
	L = w
m:
	bo = m.G1
	if bo != 0 {
		goto n
	}
	z = base.B2i32(L == 0)
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	B = e
	N = t
	C = z
	O = u
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	bu = m.G1
	if bu == 0 {
		U = C
		goto e
	}
	d = B
	al = N
	am = C
	an = O
t:
	bv = m.G1
	if bv == 0 {
		goto u
	}
	D = al
	h = am
	s = an
	i = v
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	Q = D
x:
	bC = m.G1
	if bC == 0 {
		goto y
	}
	E = Q
z:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
	ar = E
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	H = ar
	I = s
D:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	S = H
F:
	ce = m.G1
	if ce == 0 {
		goto G
	}
	ax = S
	ay = I
H:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
b:
	ck = m.G1
	if ck == 0 {
		goto J
	}
K:
	U = h
e:
	cn = m.G1
	if cn == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = aE
	V = aJ
	t = aF
	W = aG
	u = aH
	v = aI
	goto g
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = p
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 24
	m.StepsLeft = b
	return 0
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	f = aQ
	goto i
j:
	aS = m.G0
	X = aS + -64
	m.G0 = X
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = X
	w = aT
	goto k
l:
	aV = m.G1
	if aV == 2 {
		goto M
	}
	x = w
N:
	a2 = m.G1
	a3 = m.G1
	if a3 == 2 {
		goto O
	}
	Z = 0
P:
	if base.B2i32(a2 == 0)|base.B2i32(Z == 0) != 0 {
		goto Q
	}
	y = x
R:
	bc = m.G1
	if bc == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		j = e
		k = t
		l = w
		n = u
		o = v
		p = 0
		goto a
	}
	L = K
	goto m
M:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	x = a1
	goto N
T:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + ab
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = x
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + ab
	K = 0
	goto c
O:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	Z = a9
	goto P
Q:
	m.StepsLeft = b - 1
	ba = Fn12516(m, x)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto T
	}
	y = ba
	goto R
S:
	if y == 0 {
		goto U
	}
	if y == 76 {
		goto V
	}
	aa = y
W:
	*(*int32)(unsafe.Add(a, _consts[20])) = aa
	K = -1
	goto c
U:
	K = 0
	goto c
V:
	aa = 28
	goto W
n:
	z = L
	goto o
p:
	if z != 0 {
		d = e
		al = t
		am = z
		an = u
		goto t
	}
	A = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	ac = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ad = c + 48
	ae = *(*int32)(unsafe.Add(a, _consts[21]))
	if ae == 0 {
		goto X
	}
	ag = ae
Y:
	if uint32(A) <= 76 {
		goto Z
	}
	ah = 0
aa:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[22]))))
	br = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	m.StepsLeft = b - 1
	ai = Fn12609(m, bq+28450256, br)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad))) = ai
	if ac != 0 {
		goto ab
	}
	aj = 25404709
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25298342
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 45852
	B = c + 32
	N = ad
	C = 1034
	O = ai
	goto q
X:
	af = 28749892
	*(*int32)(unsafe.Add(a, _consts[21])) = af
	ag = af
	goto Y
Z:
	ah = A
	goto aa
ab:
	aj = ac
	goto ac
r:
	m.StepsLeft = b - 1
	Fn2269(m, 1034, 25208657, B)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bt = m.G1
	if bt == ak {
		j = B
		k = N
		l = C
		n = O
		o = v
		p = ak
		goto a
	}
	goto s
u:
	P = 0
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bw&8 == P {
		U = P
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, _consts[30]))
	by = *(*int32)(unsafe.Add(a, uint32(d)+32))
	D = by
	h = P
	s = c + 60
	i = bx
	goto v
w:
	m.StepsLeft = b - 1
	bA = m.T0[i].(func(*base.Module, int32, int32) int32)(m, D, s)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		j = d
		k = D
		l = h
		n = s
		o = i
		p = 2
		goto a
	}
	Q = bA
	goto x
y:
	if Q != 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	E = bD
	goto z
A:
	bF = m.G1
	if bF == 2 {
		goto ad
	}
	F = E
ae:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto af
	}
	ao = 0
ag:
	if base.B2i32(bM == 0)|base.B2i32(ao == 0) != 0 {
		goto ah
	}
	G = F
ai:
	bW = m.G1
	if bW == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b7 = m.G1
	if b7 == 1 {
		j = d
		k = E
		l = h
		n = s
		o = i
		p = 3
		goto a
	}
	ar = R
	goto B
ad:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	F = bL
	goto ae
ak:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + aq
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = F
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + aq
	R = 0
	goto d
af:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ao = bT
	goto ag
ah:
	m.StepsLeft = b - 1
	bU = Fn12516(m, F)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto ak
	}
	G = bU
	goto ai
aj:
	if G == 0 {
		goto al
	}
	if G == 76 {
		goto am
	}
	ap = G
an:
	*(*int32)(unsafe.Add(a, _consts[20])) = ap
	R = -1
	goto d
al:
	R = 0
	goto d
am:
	ap = 28
	goto an
C:
	b9 = *(*int32)(unsafe.Add(a, _consts[31]))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+60))
	H = ca
	I = b9
	goto D
E:
	m.StepsLeft = b - 1
	cc = m.T0[I].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = d
		k = H
		l = h
		n = I
		o = i
		p = 4
		goto a
	}
	S = cc
	goto F
G:
	if S == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+32))
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	as = *(*int32)(unsafe.Add(a, _consts[21]))
	if as == 0 {
		goto ao
	}
	au = as
ap:
	if uint32(J) <= 76 {
		goto aq
	}
	av = 0
ar:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[22]))))
	cg = *(*int32)(unsafe.Add(a, uint32(au)+20))
	m.StepsLeft = b - 1
	ch = Fn12609(m, cf+28450256, cg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ch
	if T != 0 {
		goto as
	}
	aw = 25404709
at:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25262652
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c))) = 45866
	ax = T
	ay = J
	goto H
ao:
	at = 28749892
	*(*int32)(unsafe.Add(a, _consts[21])) = at
	au = at
	goto ap
aq:
	av = J
	goto ar
as:
	aw = T
	goto at
I:
	m.StepsLeft = b - 1
	Fn2269(m, 4106, 25208657, c)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		j = d
		k = ax
		l = h
		n = ay
		o = i
		p = 5
		goto a
	}
	goto b
J:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	cm = cl & 65527
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(cm)
	goto K
L:
	m.G0 = c - -64
	m.StepsLeft = b
	return U
}
func Fn2832(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, ab, ac, ad, ae, af, e, ag, ah, ai, aj, ak, al, am, b, j int32
	var I, J, K, B, C, an, ao, ap, aq, ar, as, at, k, au, av, L int32
	var N, D, d, q, aw, r, ax, O, ay, az, l, aA, P, Q, aB, aC int32
	var aD, aE, R, aF, aG, aH, s, i, n, o, aI, aJ, S, aK, t, aL int32
	var E, aM, aN, aO, T, aP, u, f, aQ, p, U, aR, V, aS, aT, W int32
	var X, Y, aU, F, G, aV, aW, Z, aX, aY, aa, aZ, H, a0, v, w int32
	var x, y, z, A, a1, a2, a3, a4, a5, a6, g, a7, a8, a9 int32
	h = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	b = l0
	j = l1
	I = h
	J = h
	K = h
	B = h
	C = h
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	k = h
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	D = I
	d = J
	q = K
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	r = D
j:
	ax = m.G1
	O = 0
	if base.B2i32(ax == O)|base.B2i32(k == O) != 0 {
		goto k
	}
l:
	az = m.G1
	if az == 0 {
		H = r
		goto b
	}
	l = r
m:
	aA = m.G1
	if aA == 0 {
		goto n
	}
	s = l
	i = q
	n = B
	o = C
o:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	t = s
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	u = j
	f = t
s:
	aQ = m.G1
	if aQ|u == 0 {
		goto t
	}
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 2) != 0 {
		goto u
	}
v:
	W = u
	X = f
	Y = i
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	F = W
	G = X
y:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
A:
	Z = G
B:
	aX = m.G1
	if aX == 0 {
		goto C
	}
D:
	H = Z
b:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 28
	af = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = ag
	j = am
	I = ah
	J = ai
	K = aj
	B = ak
	C = al
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = A
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 28
	m.StepsLeft = c
	return 0
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	k = at
	goto f
g:
	av = m.G0
	L = av - 32
	m.G0 = L
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+68)))
	D = N
	d = L
	q = base.B2i32(N < 19)
	goto h
i:
	if q != 0 {
		l = D
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 79632
	*(*int32)(unsafe.Add(a, uint32(d))) = 25228170
	r = 11
	goto j
k:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303602, d)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		v = j
		w = r
		x = q
		y = B
		z = C
		A = 0
		goto a
	}
	goto l
n:
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(P)
	Q = 1
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+70)))
	*(*uint16)(unsafe.Add(a, uint32(l<<(uint(Q)%32)+b+72))) = uint16(aB)
	aC = l + Q
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aE = aD & 249
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aE)
	R = b + 120
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(R+l<<2))) = aF
	*(*uint16)(unsafe.Add(a, uint32(b)+70)) = uint16(P)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = aH
	i = b + 116
	n = R
	o = aG
	goto o
p:
	m.StepsLeft = c - 1
	aJ = Fn2840(m, s, j, i, o)
	a = m.M
	c = m.StepsLeft
	S = 1
	aK = m.G1
	if aK == S {
		v = j
		w = s
		x = i
		y = n
		z = o
		A = S
		goto a
	}
	t = aJ
	goto q
r:
	if t != 0 {
		Z = t
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(E)+24)))
	if aM != 0 {
		goto F
	}
G:
	T = *(*int32)(unsafe.Add(a, uint32(E)+72))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(T)+28)))
	u = base.B2i32(aP&32 == 0)
	f = T
	goto s
F:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if aN == aO {
		H = 0
		goto b
	}
	goto G
t:
	p = *(*int32)(unsafe.Add(a, uint32(f)+20))
	U = *(*int32)(unsafe.Add(a, uint32(p)+144))
	*(*int32)(unsafe.Add(a, uint32(p)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = U
	aR = *(*int32)(unsafe.Add(a, uint32(p)+128))
	V = aR - 1
	*(*int32)(unsafe.Add(a, uint32(p)+128)) = V
	W = p
	X = V
	Y = U
	goto w
u:
	m.StepsLeft = c - 1
	Fn2340(m, f)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		v = u
		w = f
		x = i
		y = n
		z = o
		A = 2
		goto a
	}
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 79646
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25228170
	F = d + 16
	G = 11
	goto y
z:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303602, F)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		v = F
		w = G
		x = Y
		y = n
		z = o
		A = 3
		goto a
	}
	goto A
C:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	aa = aY - 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aa)
	aZ = *(*int32)(unsafe.Add(a, uint32(n+base.I32_extend8_s(aa)<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	goto D
E:
	m.G0 = d + 32
	m.StepsLeft = c
	return H
}
func Fn2886(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, al, am, an, ao, ap, f, aq, ar, as, at, au, av, y, d, Q int32
	var R, S, w, aw, ax, ay, az, aA, aB, aC, g, aD, aE, T, U, z int32
	var x, e, aF, A, aG, V, aH, aI, H, aJ, W, X, I, aK, Y, Z int32
	var l, n, aL, aM, aa, aN, c, aO, aP, B, h, aQ, aR, aS, i, aT int32
	var aU, aV, C, aW, aX, D, aY, aZ, a0, J, a1, a2, a3, a4, a5, ab int32
	var ac, ad, a6, a7, E, a8, a9, ae, K, af, ba, ag, ah, ai, bb, F int32
	var L, bc, N, aj, O, bd, be, bf, bg, bh, ak, G, bi, o, p, q int32
	var r, s, t, bj, bk, bl, bm, bn, bo, j, bp, bq, br int32
	var bs, P, k, u int64
	_, _, _ = a2, a4, be
	v = 0
	al = m.G1
	if al == 2 {
		goto c
	}
	y = l0
	d = l1
	Q = v
	R = v
	S = v
	P = 0
	w = v
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	g = v
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	z = Q
	x = R
	e = S
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	A = z
j:
	aG = m.G1
	V = 0
	if base.B2i32(aG == V)|base.B2i32(g == V) != 0 {
		goto k
	}
	H = x
l:
	aJ = m.G1
	if H != 0 {
		goto m
	}
	W = 1
n:
	if W == 0 {
		G = A
		goto b
	}
	X = A
	I = H
o:
	aK = m.G1
	if aK == 0 {
		goto p
	}
	l = y
	n = X
	k = P
q:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	c = I
s:
	aO = m.G1
	if aO == 0 {
		goto t
	}
	B = l
	h = w
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	i = n
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
	C = B
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	D = C
A:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	J = D
C:
	a1 = m.G1
	if a1 == 0 {
		goto D
	}
	ac = J
E:
	ad = ac
F:
	a6 = m.G1
	if a6 == 0 {
		goto G
	}
	E = ad
H:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	ae = E
	K = i
	af = h
K:
	ba = m.G1
	if ba == 0 {
		goto L
	}
	ag = ae
	ah = K
	ai = af
M:
	bb = m.G1
	if bb == 0 {
		goto N
	}
	N = ag
	aj = d
	O = ah
O:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	bg = m.G1
	if bg == 0 {
		goto R
	}
	ak = O
S:
	G = ak
b:
	bi = m.G1
	if bi == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 32
	ap = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bs = *(*int64)(unsafe.Add(a, uint32(f)+20))
	au = *(*int32)(unsafe.Add(a, uint32(f)+28))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = aq
	d = av
	Q = ar
	R = as
	S = at
	P = bs
	w = au
	goto d
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = t
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = s
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 32
	m.StepsLeft = b
	return 0
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto f
g:
	aE = m.G0
	T = aE - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[32]))
	z = base.B2i32(U == 0)
	x = U
	e = T
	goto h
i:
	if z != 0 {
		X = z
		I = x
		goto o
	}
	A = 3338
	goto j
k:
	m.StepsLeft = b - 1
	aH = m.T0[x].(func(*base.Module, int32) int32)(m, 202)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		o = y
		p = d
		q = A
		r = x
		u = P
		s = w
		t = 0
		goto a
	}
	H = aH
	goto l
m:
	W = aJ
	goto n
p:
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	l = Z
	n = Y
	k = base.I64_extend_i32_s(Z)
	goto q
r:
	m.StepsLeft = b - 1
	aM = Fn2287(m, k)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aN = m.G1
	if aN == aa {
		o = l
		p = d
		q = n
		r = I
		u = k
		s = w
		t = aa
		goto a
	}
	c = aM
	goto s
t:
	if c == 0 {
		goto U
	}
	if l != 0 {
		goto V
	}
W:
	aP = *(*int32)(unsafe.Add(a, uint32(n)+24))
	B = e + 12
	h = aP
	goto u
U:
	ae = l
	K = 7
	af = w
	goto K
V:
	base.MemoryFill(m, c, int32(0), l)
	goto W
v:
	m.StepsLeft = b - 1
	aR = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, 0, c, 4126, B)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		o = B
		p = d
		q = n
		r = c
		u = k
		s = h
		t = 2
		goto a
	}
	i = aR
	goto w
x:
	aU = base.B2i32(i == 0)
	if i == 0 {
		ag = aU
		ah = i
		ai = h
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, _consts[24]))
	C = base.B2i32(aV == 0)
	goto y
z:
	if C != 0 {
		ad = C
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, _consts[25]))
	D = aX
	goto A
B:
	m.StepsLeft = b - 1
	aZ = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		o = D
		p = d
		q = i
		r = c
		u = k
		s = h
		t = 3
		goto a
	}
	J = aZ
	goto C
D:
	a2 = 28484856
	a3 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = a3 - J
	a4 = 28484892
	a5 = *(*int32)(unsafe.Add(a, _consts[27]))
	ab = a5 - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = ab
	ac = ab
	goto E
G:
	a7 = *(*int32)(unsafe.Add(a, _consts[28]))
	E = a7
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		o = E
		p = d
		q = i
		r = c
		u = k
		s = h
		t = 4
		goto a
	}
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	G = K
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	F = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L == F {
		G = F
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)+40))
	N = bc
	aj = L
	O = F
	goto O
P:
	m.StepsLeft = b - 1
	be = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, c, 18, e)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		o = N
		p = aj
		q = O
		r = c
		u = k
		s = ai
		t = 5
		goto a
	}
	goto Q
R:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = bh
	goto S
T:
	m.G0 = e + 16
	m.StepsLeft = b
	return G
}
func Fn2921(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, R, S, T, U, V, l, W, X, Y, Z, x, y, D, g, aa int32
	var ab, ac, ad, ae, af, ag, e, ah, ai, h, aj, E, ak, F, al, am int32
	var n, an, G, H, ao, ap, o, aq, ar, p, as, at, I, au, f, av int32
	var aw, ax, q, ay, az, aA, c, aB, aC, r, aD, aE, aF, z, aG, aH int32
	var aI, A, aJ, aK, aL, B, aM, J, K, aN, aO, s, aP, aQ, aR, t int32
	var aS, L, u, aT, d, aU, i, j, k, aV, aW, aX, aY, aZ, a0, v int32
	var a1, a2, a3 int32
	var N, O, P, Q, C int64
	_, _ = aH, aK
	w = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	x = l0
	y = l1
	D = w
	g = w
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	e = w
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	h = D
j:
	aj = m.G1
	if h != 0 {
		goto k
	}
	E = 1
l:
	if E != 0 {
		goto m
	}
	H = h
n:
	ao = m.G1
	if ao == 0 {
		goto o
	}
	o = H
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	p = o
r:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	f = p
t:
	av = m.G1
	if av == 0 {
		goto u
	}
	q = g
v:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	c = f
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	r = q
z:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	z = r
B:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	J = c
	K = z
D:
	aN = m.G1
	if aN == 0 {
		goto E
	}
	s = J
F:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	t = s
H:
	aS = m.G1
	if t != 0 {
		goto I
	}
	L = 1
J:
	if L == 0 {
		d = t
		goto b
	}
	u = t
c:
	aT = m.G1
	if aT == 0 {
		goto K
	}
	d = u
b:
	aU = m.G1
	if aU == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	x = W
	y = Z
	D = X
	g = Y
	goto f
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = k
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	m.StepsLeft = b
	return 0
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	e = ag
	goto h
i:
	ai = *(*int32)(unsafe.Add(a, _consts[33]))
	h = ai
	goto j
k:
	E = aj
	goto l
m:
	ak = m.G1
	F = 0
	if base.B2i32(ak == F)|base.B2i32(e == F) != 0 {
		goto M
	}
	n = h
N:
	an = m.G1
	if n != 0 {
		goto O
	}
	G = 1
P:
	if G == 0 {
		u = n
		goto c
	}
	H = n
	goto n
M:
	m.StepsLeft = b - 1
	al = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		i = h
		j = g
		k = 0
		goto a
	}
	n = al
	goto N
O:
	G = an
	goto P
o:
	ap = *(*int32)(unsafe.Add(a, _consts[24]))
	o = base.B2i32(ap == 0)
	goto p
q:
	if o != 0 {
		J = o
		K = g
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, _consts[35]))
	p = ar
	goto r
s:
	m.StepsLeft = b - 1
	at = m.T0[p].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	I = 1
	au = m.G1
	if au == I {
		i = p
		j = g
		k = I
		goto a
	}
	f = at
	goto t
u:
	aw = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(aw) <= 23 {
		goto Q
	}
R:
	N = *(*int64)(unsafe.Add(a, _consts[37]))
	if N <= 0 {
		goto d
	}
	O = base.I64_extend_i32_s(f)
	P = int64(*(*uint32)(unsafe.Add(a, _consts[26])))
	if N-O <= P {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
d:
	ax = *(*int32)(unsafe.Add(a, _consts[34]))
	q = ax
	goto v
Q:
	*(*int32)(unsafe.Add(a, _consts[36])) = 24
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[38])) = 1
	Q = *(*int64)(unsafe.Add(a, _consts[39]))
	if Q == 0 {
		goto d
	}
	if P < Q-O {
		goto d
	}
	u = f
	goto c
w:
	m.StepsLeft = b - 1
	az = m.T0[q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		i = f
		j = q
		k = 2
		goto a
	}
	c = az
	goto x
y:
	if c == 0 {
		u = c
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, _consts[25]))
	r = aC
	goto z
A:
	m.StepsLeft = b - 1
	aE = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		i = c
		j = r
		k = 3
		goto a
	}
	z = aE
	goto B
C:
	aH = 28484856
	aI = *(*int32)(unsafe.Add(a, _consts[26]))
	A = aI + z
	*(*int32)(unsafe.Add(a, _consts[26])) = A
	aJ = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(aJ) < uint32(A) {
		goto T
	}
U:
	aK = 28484892
	aL = *(*int32)(unsafe.Add(a, _consts[27]))
	B = aL + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = B
	aM = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(B) <= uint32(aM) {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = B
	d = c
	goto b
T:
	*(*int32)(unsafe.Add(a, _consts[40])) = A
	goto U
E:
	aO = *(*int32)(unsafe.Add(a, _consts[34]))
	s = aO
	goto F
G:
	m.StepsLeft = b - 1
	aQ = m.T0[s].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		i = s
		j = K
		k = 4
		goto a
	}
	t = aQ
	goto H
I:
	L = aS
	goto J
K:
	m.StepsLeft = b
	return 7
L:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = C
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	m.StepsLeft = b
	return 0
}
func Fn3098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, an, ao, ap, aq, ar, e, as, at, au, av, aw, ax, ay, az, c int32
	var o, h, R, S, T, z, A, aA, aB, aC, aD, aE, aF, aG, j, aH int32
	var aI, U, V, W, B, F, f, aJ, X, aK, Y, Z, aL, aM, aN, p int32
	var aO, aa, aP, aQ, aR, G, aS, H, I, J, i, aT, aU, aV, d, aW int32
	var ab, ac, aX, aY, k, C, D, aZ, a0, a1, a2, a3, a4, a5, K, a6 int32
	var ad, ae, L, af, ag, ah, ai, N, aj, O, a7, a8, a9, P, ak, ba int32
	var bb, al, E, bc, q, r, s, t, u, v, w, x, bd, be, bf, bg int32
	var bh, bi, g, bj, bk, bl int32
	var bm, Q, am, l, y int64
	n = 0
	an = m.G1
	if an == 2 {
		goto c
	}
	c = l0
	o = l1
	h = l2
	R = n
	S = n
	T = n
	z = n
	Q = 0
	A = n
d:
	aA = m.G1
	if aA == 2 {
		goto e
	}
	j = n
f:
	aH = m.G1
	if aH == 0 {
		goto g
	}
	B = R
	F = S
	f = T
h:
	aJ = m.G1
	if B != 0 {
		goto i
	}
	X = 1
j:
	if X != 0 {
		goto k
	}
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	p = F
	l = Q
n:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	G = B
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	J = o
	i = G
t:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	d = J
v:
	aW = m.G1
	if aW == 0 {
		goto w
	}
	k = p
	C = z
	D = A
x:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
z:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(j == 4) != 0 {
		goto A
	}
B:
	a3 = m.G1
	if a3 == 0 {
		goto C
	}
	K = h
D:
	a6 = m.G1
	if a6 == 0 {
		goto E
	}
	N = c
	aj = i
	O = k
F:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 5) != 0 {
		goto G
	}
H:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
	P = N
	ak = O
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	al = ak
L:
	E = al
b:
	bc = m.G1
	if bc == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 40
	ar = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bm = *(*int64)(unsafe.Add(a, uint32(e)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+36))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = as
	o = az
	h = at
	R = au
	S = av
	T = aw
	z = ax
	Q = bm
	A = ay
	goto d
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = x
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = w
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 40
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
	j = aG
	goto f
g:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	U = aI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+140))
	B = base.B2i32(U < W)
	F = W
	f = V
	goto h
i:
	X = aJ
	goto j
k:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(j == Y) != 0 {
		goto N
	}
O:
	aM = m.G1
	if aM == 0 {
		goto P
	}
	goto l
N:
	Z = 0
	m.StepsLeft = b - 1
	Fn2347(m, c, 25223424, Z)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		q = c
		r = o
		s = h
		t = B
		u = F
		v = z
		y = Q
		w = A
		x = Z
		goto a
	}
	goto O
P:
	m.StepsLeft = b
	return 0
m:
	am = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = am&-69 | 64
	p = 0
	l = am
	goto n
o:
	m.StepsLeft = b - 1
	Fn3136(m, c, o, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aP = m.G1
	if aP == aa {
		q = c
		r = o
		s = h
		t = B
		u = p
		v = z
		y = l
		w = A
		x = aa
		goto a
	}
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = l
	aR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	G = aR
	goto r
s:
	if G != 0 {
		E = p
		goto b
	}
	H = o
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+44))
	if I != 0 {
		H = I
		goto Q
	}
	J = I
	i = H
	goto t
u:
	m.StepsLeft = b - 1
	aU = Fn2303(m, f, 80)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		q = c
		r = J
		s = h
		t = i
		u = p
		v = z
		y = l
		w = A
		x = 2
		goto a
	}
	d = aU
	goto v
w:
	if d == 0 {
		E = p
		goto b
	}
	ab = d + 4
	ac = 0
	base.MemoryFill(m, ab, ac, int32(76))
	aX = 200
	*(*uint16)(unsafe.Add(a, uint32(d)+38)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	aY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	k = ab
	C = aY
	D = d + 34
	goto x
y:
	m.StepsLeft = b - 1
	Fn3345(m, c, C, D, k)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		q = c
		r = d
		s = h
		t = i
		u = k
		v = C
		y = l
		w = D
		x = 3
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn3346(m, c, d, i, h)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		q = c
		r = d
		s = h
		t = i
		u = k
		v = C
		y = l
		w = D
		x = 4
		goto a
	}
	goto B
C:
	a4 = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	K = base.B2i32(a5 == 0)
	goto D
E:
	if K != 0 {
		P = c
		ak = k
		goto J
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+552))
	if ad == 0 {
		goto R
	}
	ag = ad
	ah = i
	ai = k
S:
	N = ag
	aj = ah
	O = ai
	goto F
R:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	L = ae - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	af = 0
	if L != 0 {
		E = af
		goto b
	}
	ag = ae
	ah = L
	ai = af
	goto S
G:
	m.StepsLeft = b - 1
	Fn2272(m, f, d)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		q = N
		r = d
		s = K
		t = aj
		u = O
		v = C
		y = l
		w = D
		x = 5
		goto a
	}
	goto H
I:
	m.StepsLeft = b
	return 0
K:
	bb = *(*int32)(unsafe.Add(a, uint32(P)+60))
	*(*int32)(unsafe.Add(a, uint32(P)+60)) = bb - 1
	al = d
	goto L
M:
	m.StepsLeft = b
	return E
}
func Fn3130(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, an, ao, b int32
	var j, l, D, w, E, x, y, ap, aq, ar, as, at, au, av, n, aw int32
	var ax, F, ay, p, f, az, G, aA, H, I, z, aB, J, aC, aD, K int32
	var g, aE, L, aF, N, O, aG, P, d, q, aH, Q, aI, R, aJ, aK int32
	var aL, S, aM, o, T, U, aN, aO, aP, A, aQ, r, aR, aS, k, V int32
	var W, aT, X, B, aU, Y, aV, aW, Z, aa, ab, aX, aY, aZ, C, a0 int32
	var s, t, u, v, a1, a2, a3, a4, a5, a6, h, a7, a8, a9 int32
	i = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	b = l0
	j = l1
	l = l2
	D = i
	w = i
	E = i
	x = i
	y = i
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	n = i
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	p = D
	f = E
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	z = p
j:
	aB = m.G1
	J = 0
	if base.B2i32(aB == J)|base.B2i32(n == J) != 0 {
		goto k
	}
	K = z
l:
	g = K
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	d = w
	q = x
o:
	aH = m.G1
	if q != 0 {
		goto p
	}
	Q = 1
q:
	if Q != 0 {
		goto r
	}
s:
	aK = m.G1
	aL = m.G1
	if aL != 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+108))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+112))
	o = S
	T = base.B2i32(S < aM)
u:
	if T != 0 {
		goto v
	}
	U = 1
w:
	if U != 0 {
		goto x
	}
	r = g
y:
	aR = m.G1
	if aR == 0 {
		goto z
	}
	V = r
A:
	W = V
B:
	aT = m.G1
	if aT == 0 {
		goto C
	}
	aa = W
	ab = o
D:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(n == 3) != 0 {
		goto E
	}
F:
	aZ = m.G1
	if aZ == 0 {
		goto G
	}
H:
	m.StepsLeft = c
	return
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 32
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	an = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = ah
	j = ao
	l = ai
	D = aj
	w = ak
	E = al
	x = am
	y = an
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = v
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = y
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 32
	m.StepsLeft = c
	return
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	n = av
	goto f
g:
	ax = m.G0
	F = ax - 16
	m.G0 = F
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = ay
	f = F
	goto h
i:
	if p != 0 {
		g = p
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto I
	}
	I = G
J:
	z = I
	goto j
I:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+27)))
	H = aA | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+27)) = uint16(H)
	I = H
	goto J
k:
	m.StepsLeft = c - 1
	aC = Fn2503(m, b)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		s = z
		t = w
		u = x
		v = 0
		goto a
	}
	K = aC
	goto l
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if L == 0 {
		goto K
	}
	O = L - 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(O)
	aG = *(*int32)(unsafe.Add(a, uint32(O&255<<2+b)+132))
	P = aG
L:
	d = P
	q = base.B2i32(1 < j)
	goto o
K:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	N = aF + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	P = N
	goto L
p:
	Q = aH
	goto q
r:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(n == 1) != 0 {
		goto M
	}
N:
	goto s
M:
	m.StepsLeft = c - 1
	Fn2347(m, b, 25301198, 0)
	a = m.M
	c = m.StepsLeft
	R = 1
	aJ = m.G1
	if aJ == R {
		s = g
		t = d
		u = q
		v = R
		goto a
	}
	goto N
t:
	o = q
	T = y
	goto u
v:
	U = aK
	goto w
x:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 2) != 0 {
		goto O
	}
	A = g
P:
	aQ = m.G1
	if aQ == 0 {
		W = A
		goto B
	}
	r = A
	goto y
O:
	m.StepsLeft = c - 1
	aO = Fn2518(m, g, 146, j, d, l)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		s = g
		t = d
		u = o
		v = 2
		goto a
	}
	A = aO
	goto P
z:
	*(*int32)(unsafe.Add(a, uint32(r)+108)) = o + 1
	aS = *(*int32)(unsafe.Add(a, uint32(r)+104))
	k = aS + o*20
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(k))) = 146
	V = k
	goto A
C:
	X = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if X != 0 {
		goto Q
	}
	B = b
R:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(B)+27)))
	Y = aU | 2
	*(*uint16)(unsafe.Add(a, uint32(B)+27)) = uint16(Y)
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(aW+l<<4)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	aa = Z
	ab = Y
	goto D
Q:
	B = X
	goto R
E:
	m.StepsLeft = c - 1
	Fn3103(m, b, 25295306, f)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		s = aa
		t = d
		u = ab
		v = 3
		goto a
	}
	goto F
G:
	if d == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if 7 < uint32(C) {
		goto b
	}
	a0 = C + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(C<<2+b)+132)) = d
b:
	m.G0 = f + 16
	goto H
}
func Fn3280(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, ax, ay, az, aA, aB, f, aC, aD, aE, aF, aG, aH, aI, b, d int32
	var T, U, V, W, X, aJ, aK, aL, aM, aN, aO, aP, k, aQ, aR, aS int32
	var aT, Y, Z, G, aa, g, y, o, l, n, aU, ab, H, aV, ac, aW int32
	var aX, ad, I, aY, ae, af, ag, J, K, e, aZ, ah, ai, a0, a1, aj int32
	var L, z, a2, a3, a4, A, B, p, ak, a5, a6, q, a7, a8, a9, N int32
	var al, am, O, P, Q, ba, bb, C, bc, an, bd, ao, ap, R, be, bf int32
	var bg, D, bh, bi, aq, ar, h, bj, bk, as, bl, E, at, au, bm, av int32
	var bn, bo, aw, bp, S, bq, br, F, r, s, t, u, v, w, x, bs int32
	var bt, bu, bv, bw, bx, i, by, bz, bA int32
	j = 0
	ax = m.G1
	if ax == 2 {
		goto d
	}
	b = l0
	d = l1
	T = j
	U = j
	V = j
	W = j
	X = j
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	k = j
g:
	aQ = m.G1
	if aQ == 0 {
		goto h
	}
	g = T
	y = U
	o = V
	l = W
	n = X
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	H = y
k:
	aV = m.G1
	ac = 0
	if base.B2i32(aV == ac)|base.B2i32(k == ac) != 0 {
		goto l
	}
	ad = H
m:
	I = ad
b:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	J = g
	K = I
	e = o
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
q:
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	L = J
	z = K
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	A = z
	B = n
u:
	p = L
	ak = l
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a5 = m.G1
	if a5 == 0 {
		goto w
	}
	q = ak
x:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	a9 = m.G1
	if a9 == 0 {
		goto A
	}
	al = p
B:
	am = al
	O = A
	P = q
	Q = B
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
	C = am
E:
	bc = m.G1
	if bc == 0 {
		goto F
	}
	R = C
G:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
	D = R
I:
	bh = m.G1
	if bh == 0 {
		goto J
	}
	aq = b
K:
	ar = aq
	h = D
L:
	bj = m.G1
	bk = m.G1
	if bk != 0 {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+108))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+112))
	E = as
	at = base.B2i32(as < bl)
N:
	if at != 0 {
		goto O
	}
	au = 1
P:
	if au != 0 {
		goto Q
	}
	S = E
R:
	bq = m.G1
	if bq == 0 {
		goto S
	}
c:
	m.StepsLeft = c
	return
d:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 28
	aB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = aC
	d = aI
	T = aD
	U = aE
	V = aF
	W = aG
	X = aH
	goto e
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = x
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = w
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 28
	m.StepsLeft = c
	return
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	k = aP
	goto g
h:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+d<<4)+12))
	Y = int32(1) << (uint(d) % 32)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z != 0 {
		goto T
	}
	G = b
U:
	aa = *(*int32)(unsafe.Add(a, uint32(G)+92))
	g = G
	y = aa
	o = Y
	l = Y & aa
	n = aT
	goto i
T:
	G = Z
	goto U
j:
	if l != 0 {
		I = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = y | o
	ab = base.B2i32(d != 1)
	if d != 1 {
		I = ab
		goto b
	}
	H = ab
	goto k
l:
	m.StepsLeft = c - 1
	aW = Fn2367(m, g)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		r = b
		s = g
		t = H
		u = o
		v = l
		w = n
		x = 0
		goto a
	}
	ad = aW
	goto m
n:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = ae | o
	af = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ag = af + 3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	J = ag
	K = ae
	e = af
	goto o
p:
	ah = 0
	m.StepsLeft = c - 1
	Fn3281(m, b, d, e, ah, ah)
	a = m.M
	c = m.StepsLeft
	ai = 1
	a0 = m.G1
	if a0 == ai {
		r = b
		s = J
		t = K
		u = e
		v = l
		w = n
		x = ai
		goto a
	}
	goto q
r:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+16))
	L = aj
	z = base.B2i32(aj == 0)
	goto s
t:
	if z != 0 {
		am = L
		O = z
		P = l
		Q = n
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = a4
	B = a3 + 1
	goto u
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = a6
	goto x
y:
	m.StepsLeft = c - 1
	Fn3282(m, b, q, 0, e, B, A)
	a = m.M
	c = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		r = b
		s = p
		t = A
		u = e
		v = q
		w = B
		x = 2
		goto a
	}
	goto z
A:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if N != 0 {
		p = N
		ak = q
		goto v
	}
	al = N
	goto B
D:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = bb
	goto E
F:
	if C != 0 {
		ar = b
		h = C
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an == 0 {
		goto V
	}
	ap = an
W:
	R = ap
	goto G
V:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+27)))
	ao = bd | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+27)) = uint16(ao)
	ap = ao
	goto W
H:
	m.StepsLeft = c - 1
	bf = Fn2503(m, b)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		r = b
		s = R
		t = O
		u = e
		v = P
		w = Q
		x = 3
		goto a
	}
	D = bf
	goto I
J:
	bi = base.B2i32(D == 0)
	if D == 0 {
		goto c
	}
	aq = bi
	goto K
M:
	E = ar
	at = e
	goto N
O:
	au = bj
	goto P
Q:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(k == 4) != 0 {
		goto X
	}
	aw = E
Y:
	bp = m.G1
	if bp == 0 {
		goto Z
	}
	S = aw
	goto R
X:
	av = 0
	m.StepsLeft = c - 1
	bn = Fn2518(m, h, 155, d, av, av)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		r = E
		s = h
		t = O
		u = e
		v = P
		w = Q
		x = 4
		goto a
	}
	aw = bn
	goto Y
Z:
	m.StepsLeft = c
	return
S:
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = S + 1
	br = *(*int32)(unsafe.Add(a, uint32(h)+104))
	F = br + S*20
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(F))) = 155
	goto c
}
func Fn3284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aF, aG, aH, aI, aJ, r, aK, aL, aM, d, J, K, aN, aO, aP int32
	var aQ, aR, aS, aT, L, aU, aV, aW, c, aX, s, aY, j, aZ, k, a0 int32
	var N, l, a1, t, e, O, P, Q, R, u, S, T, U, v, V, W int32
	var a2, g, X, h, Y, Z, n, w, aa, ab, ac, a3, ad, o, ae, a4 int32
	var a5, af, ag, ah, ai, x, aj, a6, a7, y, ak, al, am, z, an, ao int32
	var A, ap, a8, a9, aq, ar, as, at, au, av, aw, p, ba, bb, B, C int32
	var D, ax, bc, bd, ay, az, E, i, aA, aB, be, aC, F, G, H, bf int32
	var aD, bg, bh, aE, f, bi, bj, bk, bl, bm, bn, bo, I, bp, bq, br int32
	q = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	d = l0
	J = q
	K = q
h:
	aN = m.G1
	if aN == 2 {
		goto i
	}
	L = q
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	c = J
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	F = d
	G = c
	H = K
n:
	bf = m.G1
	aD = 0
	if base.B2i32(bf == aD)|base.B2i32(L == aD) != 0 {
		goto o
	}
	aE = H
p:
	f = aE
a:
	bi = m.G1
	if bi == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = aK
	J = aM
	K = aL
	goto h
r:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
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
	L = aT
	goto j
k:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if aV == 1 {
		aW = *(*int32)(unsafe.Add(a, uint32(l1)))
		c = aW
		goto l
	}
	m.StepsLeft = b
	return 0
m:
	if c == 0 {
		goto s
	}
	if c&3 == 0 {
		e = c
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aY == 0 {
		goto t
	}
	j = c + 1
	if j&3 == 0 {
		e = j
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aZ == 0 {
		g = j
		goto c
	}
	k = c + 2
	if k&3 == 0 {
		e = k
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if a0 == 0 {
		g = k
		goto c
	}
	N = 3
	l = c + N
	if l&N == 0 {
		e = l
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if a1 == 0 {
		g = l
		goto c
	}
	t = c + 4
	if t&3 != 0 {
		g = t
		goto c
	}
	e = t
b:
	O = e - 5
	P = e - 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 4
	R = O + Q
	u = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = u
		goto u
	}
	U = R
	v = u
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 1
	W = U + V
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a2 != 0 {
		U = W
		v = v + V
		goto v
	}
	g = W
c:
	X = g - c
w:
	h = X & 1073741823
	if l2 != 0 {
		goto x
	}
	Y = h
y:
	if c != 0 {
		goto z
	}
	Z = 0
A:
	ah = Y
	ai = Z
B:
	if ai == 0 {
		x = ah
		goto d
	}
	m.StepsLeft = b
	return 0
d:
	aj = l2 + x
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if a6 != 95 {
		f = 0
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	y = *(*int32)(unsafe.Add(a, uint32(a7)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ak == 0 {
		goto C
	}
	al = 0
	am = ak
	z = y + 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = (am&223 + al) * -1640531535
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ao != 0 {
		al = an
		am = ao
		z = z + 1
		goto D
	}
	A = an
E:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+424))
	if ap != 0 {
		goto F
	}
	ar = d + 416
	as = d + 420
G:
	at = 28485252
	au = *(*int32)(unsafe.Add(a, uint32(ar)))
	if au == 0 {
		E = at
		goto e
	}
	av = as
	aw = au
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(av)))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ba != A {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	B = bb
	C = y
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D == ax {
		goto J
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[42]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[42]))))
	if bc != bd {
		goto f
	}
K:
	ay = 1
	B = B + ay
	C = C + ay
	goto I
x:
	if h == 0 {
		goto L
	}
	n = c
	w = l2
	aa = h + 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ab != 0 {
		goto N
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[42]))))
	af = 0
	ag = a5
O:
	ah = h
	ai = af - ag&255
	goto B
s:
	s = 0
	if l2 == s {
		Y = s
		goto y
	}
	f = s
	goto a
t:
	X = 0
	goto w
z:
	Z = -1
	goto A
L:
	x = 0
	goto d
N:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[42]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[42]))))
	if ac != ad {
		af = ac
		ag = ad
		goto O
	}
	o = 1
	ae = aa - o
	if uint32(o) < uint32(ae) {
		n = n + o
		w = w + o
		aa = ae
		goto M
	}
	x = h
	goto d
C:
	A = 0
	goto E
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+412))
	a9 = base.I32_rem_u_s(A, a8)
	aq = ap + a9<<3
	ar = aq
	as = aq + 4
	goto G
e:
	i = 0
	aA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if aA == i {
		f = i
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	be = *(*int32)(unsafe.Add(a, uint32(aB)))
	if be < 3 {
		f = i
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	if aC == 0 {
		f = i
		goto a
	}
	F = aj + 1
	G = aC
	H = i
	goto n
P:
	E = at
	goto e
f:
	az = aw - 1
	if az != 0 {
		av = p
		aw = az
		goto H
	}
	goto P
J:
	if D != 0 {
		goto K
	}
	E = p
	goto e
o:
	m.StepsLeft = b - 1
	bg = m.T0[G].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto r
	}
	aE = bg
	goto p
q:
	m.StepsLeft = b
	return f
}
func Fn3288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, al, am, an, ao, ap, j, aq, ar, as, at, au, d, s, O, E int32
	var P, av, aw, ax, ay, az, aA, aB, k, aC, Q, t, F, g, aD, R int32
	var S, aE, aF, aG, aH, aI, u, aJ, aK, aL, aM, G, H, l, T, aN int32
	var aO, aP, aQ, aR, aS, aT, U, aU, aV, I, J, aW, V, aX, aY, W int32
	var aZ, a0, a1, a2, a3, a4, a5, v, a6, a7, a8, X, a9, c, ba, Y int32
	var h, e, Z, n, aa, bb, ab, ac, bc, bd, ad, i, w, f, be, bf int32
	var bg, bh, bi, bj, ae, af, K, bk, ag, bl, bm, o, bn, bo, x, bp int32
	var bq, y, br, bs, bt, L, bu, bv, bw, bx, by, ah, ai, aj, ak, bz int32
	var bA, N, bB, bC, p, bD, z, A, B, C, D, bE, bF, bG, bH, bI int32
	var bJ, q, bK, bL, bM int32
	var bN int64
	_, _ = bv, bx
	r = 0
	al = m.G1
	if al == 2 {
		goto g
	}
	d = l0
	s = l1
	O = r
	E = r
	P = r
h:
	av = m.G1
	if av == 2 {
		goto i
	}
	k = r
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	F = O
	g = P
l:
	aD = m.G1
	R = 0
	if base.B2i32(aD == R)|base.B2i32(k == R) != 0 {
		goto m
	}
	c = F
n:
	ba = m.G1
	if ba == 0 {
		goto o
	}
	w = s
	f = E
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	K = w
r:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	bm = m.G1
	if bm == 0 {
		p = f
		goto b
	}
	o = K
d:
	bn = m.G1
	if bn == 0 {
		goto u
	}
	x = d
v:
	bp = m.G1
	if bp == 0 {
		goto w
	}
	y = x
x:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	L = o
z:
	bu = m.G1
	if bu == 0 {
		goto A
	}
	ai = y
B:
	aj = ai
	ak = L
C:
	bz = m.G1
	if bz == 0 {
		goto D
	}
	N = aj
E:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
G:
	p = f
b:
	bD = m.G1
	if bD == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	au = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = aq
	s = ar
	O = as
	E = au
	P = at
	goto h
c:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = D
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = C
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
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
	k = aB
	goto j
k:
	Q = m.G0
	t = Q - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = l2
	F = Q
	g = t
	goto l
m:
	S = 0
	aE = m.G1
	if aE == 2 {
		goto I
	}
	G = d
	H = 25200834
	l = g
	T = S
J:
	aN = m.G1
	if aN == 2 {
		goto K
	}
	U = S
L:
	aU = m.G1
	if aU == 0 {
		goto M
	}
	J = T
N:
	aW = m.G1
	V = 0
	if base.B2i32(aW == V)|base.B2i32(U == V) != 0 {
		goto O
	}
	W = l
P:
	aZ = m.G1
	if aZ == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a9 = m.G1
	if a9 == 1 {
		z = d
		A = s
		B = F
		C = E
		D = 0
		goto c
	}
	c = X
	goto n
I:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	G = aJ
	H = aK
	l = aL
	T = aM
	goto J
R:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(v))) = G
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = J
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	X = 0
	goto e
K:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	U = aT
	goto L
M:
	aV = m.G0
	I = aV - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l
	J = I
	goto N
O:
	m.StepsLeft = b - 1
	aX = Fn2365(m, G, H, l)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto R
	}
	W = aX
	goto P
Q:
	m.G0 = J + 16
	X = W
	goto e
o:
	if c == 0 {
		goto S
	}
	Y = 0
	h = Y
	e = Y
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	Z = h + c
	m.StepsLeft = b - 1
	bN = Fn2491(m, Z, g+12)
	a = m.M
	b = m.StepsLeft
	n = base.I32_wrap_i64(bN)
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch aa - 184 {
	case 0:
		i = e
		goto a
	case 1:
		goto T
	case 2:
		goto U
	default:
	}
	if aa == 1 {
		i = e
		goto a
	}
	i = h + n
a:
	h = h + n
	e = i
	goto f
S:
	p = 0
	goto b
U:
	w = base.B2i32(d == 0)
	f = e
	goto p
T:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bb != 47 {
		i = e
		goto a
	}
	if n < 4 {
		i = e
		goto a
	}
	ab = h + n
	ac = ab + c
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ac-2))))
	if bc != 42 {
		i = e
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ac-1))))
	if bd == 47 {
		goto V
	}
	ad = e
W:
	h = h + n
	e = ad
	goto f
V:
	ad = ab
	goto W
q:
	if w != 0 {
		o = w
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(bf) <= uint32(c) {
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(bg) <= uint32(c) {
		goto Y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(bi)) {
		bj = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = bj
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		p = f
		goto b
	}
X:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+552))
	af = base.B2i32(ae == 0)
	if ae == 0 {
		o = af
		goto d
	}
	K = af
	goto r
Y:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	p = f
	goto b
s:
	m.StepsLeft = b - 1
	Fn2275(m, d, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bl = m.G1
	if bl == ag {
		z = d
		A = K
		B = c
		C = f
		D = ag
		goto c
	}
	goto t
u:
	bo = *(*int32)(unsafe.Add(a, _consts[24]))
	x = base.B2i32(bo == 0)
	goto v
w:
	if x != 0 {
		aj = x
		ak = o
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, _consts[25]))
	y = bq
	goto x
y:
	m.StepsLeft = b - 1
	bs = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		z = y
		A = o
		B = c
		C = f
		D = 2
		goto c
	}
	L = bs
	goto z
A:
	bv = 28484856
	bw = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = bw - L
	bx = 28484892
	by = *(*int32)(unsafe.Add(a, _consts[27]))
	ah = by - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = ah
	ai = ah
	goto B
D:
	bA = *(*int32)(unsafe.Add(a, _consts[28]))
	N = bA
	goto E
F:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		z = N
		A = ak
		B = c
		C = f
		D = 3
		goto c
	}
	goto G
H:
	m.G0 = g + 16
	m.StepsLeft = b
	return p
}
func Fn3576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, aK, aL, aM, aN, aO, e, aP, aQ, aR, aS, aT, aU, aV, l, I int32
	var i, g, h, t, J, aW, aX, aY, aZ, a0, a1, a2, n, a3, ab, j int32
	var a4, ac, a5, a6, c, a7, ad, a8, ae, a9, ba, bb, bc, bd, af, be int32
	var bf, k, K, bg, bh, bi, bj, bk, bl, bm, L, bn, bo, ag, bp, o int32
	var ah, ai, bq, aj, br, bs, bt, bu, bv, N, bw, ak, bx, d, O, by int32
	var bz, bA, bB, al, bC, am, P, bD, an, bE, bF, ao, ap, p, bG, aq int32
	var ar, as, at, bH, bI, bJ, bK, bL, bM, au, bN, bO, bP, av, bQ, bR int32
	var bS, u, bT, q, v, w, aw, Q, bU, ax, ay, az, bV, aA, aB, r int32
	var s, aC, R, bW, bX, aD, aE, S, x, T, bY, y, z, U, V, W int32
	var bZ, b0, A, b1, b2, b3, X, b4, b5, b6, b7, b8, aF, aG, aH, aI int32
	var b9, ca, Y, cb, cc, cd, B, C, D, E, F, G, H, ce, cf, cg int32
	var ch, ci, cj, f, ck, cl, cm int32
	var cn, aJ, Z int64
	_, _ = b5, b7
	aa = 0
	aK = m.G1
	if aK == 2 {
		goto e
	}
	l = l0
	I = l1
	i = l2
	g = l3
	h = l4
	t = l5
	J = aa
	aJ = 0
f:
	aW = m.G1
	if aW == 2 {
		goto g
	}
	n = aa
h:
	a3 = m.G1
	if a3 == 0 {
		goto i
	}
	j = I
	Z = aJ
j:
	a4 = m.G1
	ac = 0
	if base.B2i32(a4 == ac)|base.B2i32(n == ac) != 0 {
		goto k
	}
	c = J
l:
	a7 = m.G1
	if c != 0 {
		goto m
	}
	ad = 1
n:
	if ad != 0 {
		goto o
	}
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
	y = l
	z = j
	U = i
	V = g
	W = h
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	A = y
t:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	X = z
v:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
	aG = A
x:
	aH = aG
	aI = X
y:
	b9 = m.G1
	if b9 == 0 {
		goto z
	}
	Y = aH
A:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(n == 3) != 0 {
		goto B
	}
C:
	cd = m.G1
	if cd == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 36
	aO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cn = *(*int64)(unsafe.Add(a, uint32(e)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = aP
	I = aV
	i = aQ
	g = aR
	h = aS
	t = aT
	J = aU
	aJ = cn
	goto f
b:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = H
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = Z
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 36
	m.StepsLeft = b
	return 0
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	n = a2
	goto h
i:
	if I != 186 {
		ab = g + 1
		j = ab
		Z = base.I64_extend_i32_s(ab)
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	a5 = Fn2287(m, Z)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		B = l
		C = j
		D = i
		E = g
		F = h
		G = J
		H = 0
		goto b
	}
	c = a5
	goto l
m:
	ad = a7
	goto n
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(n == 1) != 0 {
		goto E
	}
F:
	bR = m.G1
	if bR == 0 {
		goto G
	}
	goto p
E:
	ae = 0
	a9 = m.G1
	if a9 == 2 {
		goto H
	}
	k = l
	K = ae
I:
	bg = m.G1
	if bg == 2 {
		goto J
	}
	L = ae
K:
	bn = m.G1
	bo = m.G1
	if bo != 0 {
		goto L
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	o = ag
	ah = base.B2i32(bp&144 == 0)
M:
	if ah != 0 {
		goto N
	}
	ai = 1
O:
	if ai != 0 {
		goto P
	}
Q:
	bu = m.G1
	if bu == 0 {
		goto R
	}
S:
	N = o
T:
	bw = m.G1
	if bw == 0 {
		goto U
	}
	d = k
	O = N
V:
	by = m.G1
	if by == 0 {
		goto W
	}
	P = O
X:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(L == 1) != 0 {
		goto Y
	}
Z:
	bF = m.G1
	if bF == 0 {
		goto aa
	}
a:
	av = 1
	bQ = m.G1
	if bQ == av {
		B = l
		C = j
		D = i
		E = g
		F = h
		G = c
		H = av
		goto b
	}
	goto F
H:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(af)))
	bf = *(*int32)(unsafe.Add(a, uint32(af)+4))
	k = be
	K = bf
	goto I
d:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = at
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 8
	goto a
J:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	L = bm
	goto K
L:
	o = K
	ah = K
	goto M
N:
	ai = bn
	goto O
P:
	bq = m.G1
	aj = 0
	if base.B2i32(bq == aj)|base.B2i32(L == aj) != 0 {
		goto ab
	}
ac:
	bs = m.G1
	if bs == 0 {
		goto ad
	}
	goto Q
ab:
	m.StepsLeft = b - 1
	Fn2352(m, o)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		ar = k
		as = o
		at = 0
		goto d
	}
	goto ac
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	N = bt
	goto T
R:
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(bv)
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 7
	ak = *(*int32)(unsafe.Add(a, uint32(N)+20))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+83)))
	d = ak
	O = bx
	goto V
W:
	if O != 0 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if bz != 0 {
		goto a
	}
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < bB {
		goto ae
	}
af:
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(al)
	bC = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = bC + 1
	am = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if am == al {
		goto a
	}
	P = am
	goto X
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto af
Y:
	m.StepsLeft = b - 1
	Fn2347(m, P, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	an = 1
	bE = m.G1
	if bE == an {
		ar = d
		as = P
		at = an
		goto d
	}
	goto Z
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 7
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+164))
	if ap == 0 {
		goto a
	}
	p = ap
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 7
	bG = *(*int32)(unsafe.Add(a, uint32(p)+40))
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = bG + 1
	aq = *(*int32)(unsafe.Add(a, uint32(p)+164))
	if aq != 0 {
		p = aq
		goto ag
	}
	goto a
G:
	m.StepsLeft = b
	return 7
q:
	if j != 0 {
		goto ah
	}
ai:
	if g != 0 {
		goto aj
	}
ak:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bT = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[43]))))
	if bT < 0 {
		goto al
	}
	aA = u
	aB = i
am:
	if h == 0 {
		goto an
	}
	r = c
	s = h
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aC == R {
		goto ap
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[42]))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[42]))))
	aD = bW - bX
	if aD != 0 {
		S = r
		x = aD
		T = s
		goto c
	}
aq:
	aE = 1
	r = r + aE
	s = s + aE
	goto ao
ah:
	base.MemoryFill(m, c, int32(0), j)
	goto ai
aj:
	base.MemoryCopy(m, c, i, g)
	goto ak
al:
	if u == 91 {
		goto ar
	}
	q = u
as:
	v = 1
	w = c
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v+c))))
	if aw == q {
		goto au
	}
	ax = aw
	ay = v
av:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ax)
	az = 1
	v = ay + az
	w = w + az
	goto at
ar:
	q = 93
	goto as
aw:
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bV)
	aA = Q
	aB = q
	goto am
au:
	Q = v + 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c+Q))))
	if q != bU {
		goto aw
	}
	ax = q
	ay = Q
	goto av
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = x
	bY = *(*int32)(unsafe.Add(a, _consts[24]))
	y = base.B2i32(bY == 0)
	z = S
	U = aB
	V = x
	W = T
	goto r
an:
	S = aA
	x = 1
	T = h
	goto c
ap:
	if R != 0 {
		goto aq
	}
	S = r
	x = 0
	T = s
	goto c
s:
	if y != 0 {
		aH = y
		aI = z
		goto y
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[25]))
	A = b0
	goto t
u:
	m.StepsLeft = b - 1
	b2 = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		B = A
		C = z
		D = U
		E = V
		F = W
		G = c
		H = 2
		goto b
	}
	X = b2
	goto v
w:
	b5 = 28484856
	b6 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = b6 - X
	b7 = 28484892
	b8 = *(*int32)(unsafe.Add(a, _consts[27]))
	aF = b8 - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = aF
	aG = aF
	goto x
z:
	ca = *(*int32)(unsafe.Add(a, _consts[28]))
	Y = ca
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		B = Y
		C = aI
		D = U
		E = V
		F = W
		G = c
		H = 3
		goto b
	}
	goto C
D:
	m.StepsLeft = b
	return 0
}
func Fn3700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aB, aC, aD, aE, aF, l, aG, aH, aI, aJ, aK, aL, h, e, v int32
	var n, ac, ad, aM, aN, aO, aP, aQ, aR, aS, i, aT, aU, N, aV, c int32
	var w, aW, ae, aX, af, aY, aZ, z, a0, a1, O, a2, P, j, a3, ag int32
	var a4, a5, ah, A, k, a6, a7, Q, ai, a8, a9, aj, x, ba, R, bb int32
	var bc, bd, be, bf, B, bg, bh, bi, d, ak, al, bj, bk, bl, bm, bn int32
	var bo, bp, C, bq, am, y, D, br, an, bs, ao, bt, bu, S, bv, T int32
	var bw, bx, ap, by, aq, f, bz, bA, bB, ar, bC, bD, bE, bF, bG, as int32
	var at, bH, bI, bJ, U, V, bK, bL, bM, bN, bO, bP, E, bQ, bR, bS int32
	var W, bT, X, bU, F, G, bV, bW, au, Y, g, bX, bY, av, bZ, b0 int32
	var H, b1, b2, I, b3, b4, J, b5, b6, b7, Z, b8, b9, ca, cb, cc int32
	var aw, ax, ay, az, cd, ce, aa, cf, cg, ab, ch, o, p, q, r, s int32
	var t, ci, cj, ck, cl, cm, cn, u, co, cp, cq int32
	var cr, aA, cs, K int64
	_, _ = b9, cb
	L = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	h = l0
	e = l1
	v = l2
	n = l3
	ac = L
	ad = L
h:
	aM = m.G1
	if aM == 2 {
		goto i
	}
	i = L
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	c = ac
	w = ad
l:
	aW = m.G1
	if w != 0 {
		goto m
	}
	ae = 1
n:
	if ae == 0 {
		O = w
		goto e
	}
	aX = m.G1
	af = 0
	if base.B2i32(aX == af)|base.B2i32(i == af) != 0 {
		goto o
	}
	z = w
p:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
	O = z
e:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	j = O
s:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	A = v
	k = n
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	x = A
y:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
	X = k
A:
	bU = m.G1
	if bU == 0 {
		Y = x
		g = X
		goto B
	}
	F = x
	G = X
b:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	au = G
D:
	Y = F
	g = au
B:
	bX = m.G1
	if bX|g == 0 {
		goto E
	}
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
	H = Y
G:
	b1 = m.G1
	if b1 == 0 {
		goto H
	}
	I = h
I:
	b3 = m.G1
	if b3 == 0 {
		goto J
	}
	J = I
K:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
	Z = e
M:
	b8 = m.G1
	if b8 == 0 {
		goto N
	}
	ax = J
O:
	ay = ax
	az = Z
P:
	cd = m.G1
	if cd == 0 {
		goto Q
	}
	aa = ay
R:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(i == 5) != 0 {
		goto S
	}
T:
	ab = H
f:
	ch = m.G1
	if ch == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h = aG
	e = aL
	v = aH
	n = aI
	ac = aJ
	ad = aK
	goto h
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = t
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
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
	i = aS
	goto j
k:
	aU = m.G0
	N = aU - 112
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = n
	aV = *(*int32)(unsafe.Add(a, _consts[33]))
	c = N
	w = aV
	goto l
m:
	ae = aW
	goto n
o:
	m.StepsLeft = b - 1
	aY = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		o = h
		p = e
		q = v
		r = n
		s = w
		t = 0
		goto a
	}
	z = aY
	goto p
q:
	a1 = base.B2i32(z == 0)
	if z == 0 {
		O = a1
		goto e
	}
	ab = 7
	goto f
r:
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	j = c + 8
	goto s
t:
	m.StepsLeft = b - 1
	Fn2292(m, j, v, n)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a4 = m.G1
	if a4 == ag {
		o = h
		p = e
		q = v
		r = n
		s = j
		t = ag
		goto a
	}
	goto u
v:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = base.B2i32(ah == 0)
	k = ah
	goto w
x:
	if A != 0 {
		F = A
		G = k
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(k+a7))) = uint8(Q)
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = base.B2i32(ai == Q)
	if ai == Q {
		F = a8
		G = k
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	aj = a9 & 4
	if aj != 0 {
		F = aj
		G = k
		goto b
	}
	x = c + 8
	goto y
z:
	R = 0
	bb = m.G1
	if bb == 2 {
		goto V
	}
	d = x
	ak = R
	al = R
	aA = 0
W:
	bj = m.G1
	if bj == 2 {
		goto X
	}
	C = R
Y:
	bq = m.G1
	if bq == 0 {
		goto Z
	}
	y = ak
	D = al
	K = aA
aa:
	br = m.G1
	if D != 0 {
		goto ab
	}
	an = 1
ac:
	if an != 0 {
		goto ad
	}
	T = y
ae:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(C == 1) != 0 {
		goto af
	}
	aq = T
ag:
	f = aq
ah:
	bz = m.G1
	bA = m.G1
	if bA != 0 {
		goto ai
	}
	if f != 0 {
		goto aj
	}
	bF = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = base.B2i32(bG == 0)
ak:
	if as != 0 {
		goto al
	}
	at = 1
am:
	if at != 0 {
		goto an
	}
ao:
	bJ = m.G1
	if bJ == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bT = m.G1
	if bT == 1 {
		o = h
		p = e
		q = x
		r = k
		s = j
		t = 2
		goto a
	}
	X = W
	goto A
V:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cr = *(*int64)(unsafe.Add(a, uint32(B)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = bg
	ak = bi
	al = bh
	aA = cr
	goto W
d:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = V
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(E)+12)) = K
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 20
	W = 0
	goto c
X:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	C = bp
	goto Y
Z:
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	y = am
	D = base.B2i32(am == 0)
	K = cs + 1
	goto aa
ab:
	an = br
	goto ac
ad:
	bs = m.G1
	ao = 0
	if base.B2i32(bs == ao)|base.B2i32(C == ao) != 0 {
		goto aq
	}
	S = y
ar:
	bv = m.G1
	if bv == 0 {
		f = S
		goto ah
	}
	T = S
	goto ae
aq:
	m.StepsLeft = b - 1
	bt = Fn2303(m, y, K)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		U = y
		V = 0
		goto d
	}
	S = bt
	goto ar
af:
	m.StepsLeft = b - 1
	bx = Fn2287(m, K)
	a = m.M
	b = m.StepsLeft
	ap = 1
	by = m.G1
	if by == ap {
		U = T
		V = ap
		goto d
	}
	aq = bx
	goto ag
ai:
	as = D
	goto ak
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = bB + 1
	if ar != 0 {
		goto as
	}
at:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	bE = bD | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	W = f
	goto c
as:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, f, bC, ar)
	goto at
al:
	at = bz
	goto am
an:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(C == 2) != 0 {
		goto au
	}
av:
	goto ao
au:
	m.StepsLeft = b - 1
	Fn2299(m, d)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		U = f
		V = 2
		goto d
	}
	goto av
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	W = f
	goto c
C:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = bW
	goto D
E:
	ab = 7
	goto f
F:
	av = 0
	m.StepsLeft = b - 1
	bZ = Fn2338(m, h, g, av, av, e)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		o = h
		p = e
		q = Y
		r = g
		s = j
		t = 3
		goto a
	}
	H = bZ
	goto G
H:
	b2 = *(*int32)(unsafe.Add(a, _consts[24]))
	I = base.B2i32(b2 == 0)
	goto I
J:
	if I != 0 {
		ay = I
		az = e
		goto P
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[25]))
	J = b4
	goto K
L:
	m.StepsLeft = b - 1
	b6 = m.T0[J].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		o = J
		p = e
		q = H
		r = g
		s = j
		t = 4
		goto a
	}
	Z = b6
	goto M
N:
	b9 = 28484856
	ca = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = ca - Z
	cb = 28484892
	cc = *(*int32)(unsafe.Add(a, _consts[27]))
	aw = cc - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = aw
	ax = aw
	goto O
Q:
	ce = *(*int32)(unsafe.Add(a, _consts[28]))
	aa = ce
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		o = aa
		p = az
		q = H
		r = g
		s = j
		t = 5
		goto a
	}
	goto T
U:
	m.G0 = c + 112
	m.StepsLeft = b
	return ab
}
func Fn3711(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, au, av, aw, ax, ay, e, az, aA, aB, aC, aD, aE, aF, k, F int32
	var G, H, v, w, x, aG, aH, aI, aJ, aK, aL, aM, g, aN, V, aO int32
	var aP, c, aQ, I, aR, W, X, Y, y, J, aS, Z, aa, h, K, ab int32
	var ac, l, aT, ad, i, j, aU, aV, z, aW, aX, A, aY, aZ, ae, a0 int32
	var L, a1, a2, af, a3, a4, ag, ah, ai, aj, N, a5, a6, B, a7, a8 int32
	var a9, ba, ak, n, O, bb, al, C, am, an, ao, ap, aq, P, Q, R int32
	var S, bc, bd, D, be, bf, E, bg, bh, bi, T, bj, bk, bl, bm, bn int32
	var ar, as, at, bo, bp, U, bq, br, bs, bt, o, p, q, r, s, t int32
	var u, bu, bv, bw, bx, by, bz, f, bA, bB, bC int32
	_, _, _, _ = a2, a3, bk, bm
	d = 0
	au = m.G1
	if au == 2 {
		goto c
	}
	k = l0
	F = d
	G = d
	H = d
	v = d
	w = d
	x = d
d:
	aG = m.G1
	if aG == 2 {
		goto e
	}
	g = d
f:
	aN = m.G1
	V = 0
	if base.B2i32(aN == V)|base.B2i32(g == V) != 0 {
		goto g
	}
	c = H
h:
	aQ = m.G1
	if aQ != 0 {
		goto i
	}
	I = base.B2i32(c == 0)
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	y = I
	J = G
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	Z = y
	aa = x
n:
	h = Z
	K = J
	ab = v
	ac = w
	l = aa
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	if aT == 0 {
		goto p
	}
	i = ab
	j = ac
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	z = K
s:
	aW = m.G1
	if aW == 0 {
		goto t
	}
	A = z
u:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	L = A
w:
	a1 = m.G1
	if a1 == 0 {
		goto x
	}
	ah = L
	ai = j
y:
	aj = ah
	N = ai
z:
	a5 = m.G1
	if a5 == 0 {
		goto A
	}
	B = aj
B:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	a9 = m.G1
	if a9 == 0 {
		goto E
	}
	ak = B
F:
	n = ak
	O = N
G:
	bb = m.G1
	if bb == 0 {
		goto H
	}
	an = h
	ao = i
	ap = l
I:
	aq = an
	P = n
	Q = ao
	R = O
	S = ap
J:
	bc = m.G1
	if bc == 0 {
		goto K
	}
	D = aq
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	E = D
N:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	T = E
P:
	bj = m.G1
	if bj == 0 {
		goto Q
	}
	as = T
R:
	at = as
S:
	bo = m.G1
	if bo == 0 {
		goto T
	}
	U = at
U:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
b:
	bs = m.G1
	if bs == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = u
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 28
	m.StepsLeft = b
	return 0
c:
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
	k = az
	F = aF
	G = aA
	H = aB
	v = aC
	w = aD
	x = aE
	goto d
e:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	g = aM
	goto f
g:
	m.StepsLeft = b - 1
	aO = Fn3733(m, k)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		o = F
		p = G
		q = H
		r = v
		s = w
		t = x
		u = 0
		goto a
	}
	c = aO
	goto h
i:
	I = F
	goto j
k:
	if I != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W - X
	if X < W {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = base.B2i32(Y <= 0)
	J = Y
	goto l
m:
	if y != 0 {
		aq = y
		P = J
		Q = v
		R = w
		S = x
		goto J
	}
	Z = c + 40
	aa = 0
	goto n
p:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	i = ad
	j = base.B2i32(ad == 0)
	goto q
r:
	if j != 0 {
		n = K
		O = j
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, _consts[24]))
	z = base.B2i32(aV == 0)
	goto s
t:
	if z != 0 {
		aj = z
		N = j
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, _consts[25]))
	A = aX
	goto u
v:
	m.StepsLeft = b - 1
	aZ = m.T0[A].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a0 = m.G1
	if a0 == ae {
		o = h
		p = A
		q = c
		r = i
		s = j
		t = l
		u = ae
		goto a
	}
	L = aZ
	goto w
x:
	a2 = 28484856
	af = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = af - L
	a3 = 28484892
	a4 = *(*int32)(unsafe.Add(a, _consts[27]))
	ag = a4 - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = ag
	ah = ag
	ai = af
	goto y
A:
	a6 = *(*int32)(unsafe.Add(a, _consts[28]))
	B = a6
	goto B
C:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		o = h
		p = B
		q = c
		r = i
		s = N
		t = l
		u = 2
		goto a
	}
	goto D
E:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = ba
	goto F
H:
	al = h + 12
	C = l + 1
	am = base.B2i32(C < n)
	if C < n {
		h = al
		K = n
		ab = am
		ac = O
		l = C
		goto o
	}
	an = al
	ao = am
	ap = C
	goto I
K:
	bd = *(*int32)(unsafe.Add(a, _consts[24]))
	D = base.B2i32(bd == 0)
	goto L
M:
	if D != 0 {
		at = D
		goto S
	}
	bf = *(*int32)(unsafe.Add(a, _consts[25]))
	E = bf
	goto N
O:
	m.StepsLeft = b - 1
	bh = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		o = E
		p = P
		q = c
		r = Q
		s = R
		t = S
		u = 3
		goto a
	}
	T = bh
	goto P
Q:
	bk = 28484856
	bl = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = bl - T
	bm = 28484892
	bn = *(*int32)(unsafe.Add(a, _consts[27]))
	ar = bn - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = ar
	as = ar
	goto R
T:
	bp = *(*int32)(unsafe.Add(a, _consts[28]))
	U = bp
	goto U
V:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		o = U
		p = P
		q = c
		r = Q
		s = R
		t = S
		u = 4
		goto a
	}
	goto b
W:
	bt = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 0
	m.StepsLeft = b
	return bt
}
func Fn3911(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, N, O, P, Q, R, v, S, T, U, c, B, f, V, W, X int32
	var Y, Z, aa, ab, d, ac, ad, g, ae, C, af, D, ag, ah, l, ai int32
	var aj, w, ak, al, n, am, an, o, ao, ap, E, aq, h, ar, as, at int32
	var p, au, av, aw, e, ax, ay, q, az, aA, aB, x, aC, aD, aE, y int32
	var aF, aG, aH, z, aI, F, G, aJ, aK, r, aL, aM, aN, s, aO, t int32
	var aP, H, i, j, k, aQ, aR, aS, aT, aU, aV, A, aW, aX, aY int32
	var I, J, K, L int64
	_, _ = aD, aG
	u = 0
	N = m.G1
	if N == 2 {
		goto e
	}
	c = l0
	B = u
	f = u
f:
	V = m.G1
	if V == 2 {
		goto g
	}
	d = u
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	g = B
j:
	ae = m.G1
	if g != 0 {
		goto k
	}
	C = 1
l:
	if C == 0 {
		w = g
		goto c
	}
	af = m.G1
	D = 0
	if base.B2i32(af == D)|base.B2i32(d == D) != 0 {
		goto m
	}
	l = g
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
	w = l
c:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	n = w
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	o = n
s:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	h = o
u:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	p = f
w:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	e = h
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
	q = p
A:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
	x = q
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
	F = e
	G = x
E:
	aJ = m.G1
	if aJ == 0 {
		goto F
	}
	r = F
G:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	s = r
I:
	aO = m.G1
	if aO == 0 {
		goto J
	}
	t = s
d:
	aP = m.G1
	if aP == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 12
	R = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = *(*int32)(unsafe.Add(a, uint32(v)+8))
	U = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = S
	B = U
	f = T
	goto f
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = k
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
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
	d = ab
	goto h
i:
	ad = *(*int32)(unsafe.Add(a, _consts[33]))
	g = ad
	goto j
k:
	C = ae
	goto l
m:
	m.StepsLeft = b - 1
	ag = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		i = g
		j = f
		k = 0
		goto a
	}
	l = ag
	goto n
o:
	aj = base.B2i32(l == 0)
	if l == 0 {
		w = aj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return 7
p:
	al = *(*int32)(unsafe.Add(a, _consts[24]))
	n = base.B2i32(al == 0)
	goto q
r:
	if n != 0 {
		F = n
		G = f
		goto E
	}
	an = *(*int32)(unsafe.Add(a, _consts[35]))
	o = an
	goto s
t:
	m.StepsLeft = b - 1
	ap = m.T0[o].(func(*base.Module, int32) int32)(m, 2048)
	a = m.M
	b = m.StepsLeft
	E = 1
	aq = m.G1
	if aq == E {
		i = o
		j = f
		k = E
		goto a
	}
	h = ap
	goto u
v:
	as = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(as) <= 2047 {
		goto L
	}
M:
	I = *(*int64)(unsafe.Add(a, _consts[37]))
	if I <= 0 {
		goto b
	}
	J = base.I64_extend_i32_s(h)
	K = int64(*(*uint32)(unsafe.Add(a, _consts[26])))
	if I-J <= K {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
b:
	at = *(*int32)(unsafe.Add(a, _consts[34]))
	p = at
	goto w
L:
	*(*int32)(unsafe.Add(a, _consts[36])) = 2048
	goto M
N:
	*(*int32)(unsafe.Add(a, _consts[38])) = 1
	L = *(*int64)(unsafe.Add(a, _consts[39]))
	if L == 0 {
		goto b
	}
	if K < L-J {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return 7
x:
	m.StepsLeft = b - 1
	av = m.T0[p].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		i = h
		j = p
		k = 2
		goto a
	}
	e = av
	goto y
z:
	if e != 0 {
		ay = *(*int32)(unsafe.Add(a, _consts[25]))
		q = ay
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return 7
B:
	m.StepsLeft = b - 1
	aA = m.T0[q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		i = e
		j = q
		k = 3
		goto a
	}
	x = aA
	goto C
D:
	aD = 28484856
	aE = *(*int32)(unsafe.Add(a, _consts[26]))
	y = aE + x
	*(*int32)(unsafe.Add(a, _consts[26])) = y
	aF = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(aF) < uint32(y) {
		goto O
	}
P:
	aG = 28484892
	aH = *(*int32)(unsafe.Add(a, _consts[27]))
	z = aH + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = z
	aI = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(aI) < uint32(z) {
		goto Q
	}
R:
	t = e
	goto d
O:
	*(*int32)(unsafe.Add(a, _consts[40])) = y
	goto P
Q:
	*(*int32)(unsafe.Add(a, _consts[41])) = z
	goto R
F:
	aK = *(*int32)(unsafe.Add(a, _consts[34]))
	r = aK
	goto G
H:
	m.StepsLeft = b - 1
	aM = m.T0[r].(func(*base.Module, int32) int32)(m, 2048)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		i = r
		j = G
		k = 4
		goto a
	}
	s = aM
	goto I
J:
	if s != 0 {
		t = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return 7
K:
	H = 0
	base.MemoryFill(m, t, H, int32(2048))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b
	return H
}
func Fn4133(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aQ, aR, aS, aT, aU, f, aV, aW, aX, aY, aZ, a0, a1, a2, d int32
	var ah, S, q, r, T, s, t, a3, a4, a5, a6, a7, a8, a9, o, ba int32
	var bb, ai, U, aj, bc, bd, u, be, bf, V, ak, bg, al, bh, bi, v int32
	var am, an, ao, bj, ap, aq, W, w, bk, ar, x, bl, bm, bn, bo, bp int32
	var j, bq, br, bs, bt, bu, bv, y, X, Y, Z, aa, as, bw, bx, by int32
	var bz, bA, bB, bC, at, bD, bE, ab, bF, au, bG, bH, av, bI, bJ, bK int32
	var bL, bM, bN, bO, k, bP, bQ, bR, aw, bS, ac, bT, ax, ay, ad, bU int32
	var az, bV, aA, bW, z, A, g, bX, bY, aB, bZ, i, b0, aC, aD, aE int32
	var p, aF, c, aG, l, b1, B, b2, b3, b4, aH, aI, b5, C, D, b6 int32
	var b7, b8, ae, b9, E, ca, af, aJ, aK, cb, n, cc, cd, aL, aM, ce int32
	var F, G, ag, H, cf, cg, ch, aN, aO, aP, ci, I, cj, J, K, L int32
	var N, O, P, Q, R, ck, cl, cm, cn, co, cp, h, cq, cr, cs int32
	e = 0
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	d = l0
	ah = e
	S = e
	q = e
	r = e
	T = e
	s = e
	t = e
f:
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	o = e
h:
	ba = m.G1
	if ba == 0 {
		goto i
	}
	u = ah
j:
	be = m.G1
	if be == 0 {
		goto k
	}
	W = u
	w = S
l:
	bk = m.G1
	ar = 0
	if base.B2i32(bk == ar)|base.B2i32(o == ar) != 0 {
		goto m
	}
	ac = r
n:
	bT = m.G1
	if bT == 0 {
		I = ac
		goto b
	}
	ax = W
	ay = w
	ad = ac
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	z = ax
	A = ay
	g = T
q:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	i = ad
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	aD = A
	aE = s
	p = t
u:
	aF = z
	c = aD
	aG = q
	l = aE
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto w
	}
	C = aF
	D = aG
x:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
	ae = C
z:
	b9 = m.G1
	if b9 != 0 {
		goto A
	}
	E = base.B2i32(ae&-3 == 0)
B:
	ca = m.G1
	if ca == 0 {
		goto C
	}
	ag = E
	H = D
D:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(o == 3) != 0 {
		goto E
	}
	aN = ag
F:
	aO = aN
	aP = H
G:
	ci = m.G1
	if ci == 0 {
		goto H
	}
	I = i
b:
	cj = m.G1
	if cj == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 32
	aU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = aV
	ah = a2
	S = aW
	q = aY
	r = a0
	T = aX
	s = aZ
	t = a1
	goto f
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = R
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Q
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 32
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
	o = a9
	goto h
i:
	bb = m.G0
	ai = 16
	U = bb - ai
	m.G0 = U
	m.StepsLeft = b - 1
	aj = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aj
	bc = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	m.StepsLeft = b - 1
	bd = Fn10832(m, bc)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + ai
	u = base.B2i32(bd != 0)
	goto j
k:
	if u != 0 {
		ax = u
		ay = S
		ad = r
		goto o
	}
	bf = m.G0
	V = bf - 16
	m.G0 = V
	m.StepsLeft = b - 1
	ak = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ak
	bg = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	m.StepsLeft = b - 1
	al = Fn10856(m, bg)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto J
	}
	v = 0
K:
	m.G0 = V + 16
	am = 0
	an = base.B2i32(v&1 == am)
	if an == am {
		goto L
	}
	m.StepsLeft = b - 1
	bj = Fn10005(m, v)
	a = m.M
	b = m.StepsLeft
	ap = an
	aq = bj
M:
	W = ap
	w = aq
	goto l
J:
	bh = *(*int32)(unsafe.Add(a, uint32(al+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+32)))
	v = bi
	goto K
L:
	ao = v << 8
	ap = ao
	aq = ao | 14
	goto M
m:
	x = 0
	bl = m.G1
	if bl == 2 {
		goto N
	}
	y = d
	X = w
	Y = x
	Z = x
	aa = 1944
	as = x
O:
	bw = m.G1
	if bw == 2 {
		goto P
	}
	at = x
Q:
	bD = m.G1
	if bD == 0 {
		goto R
	}
	ab = as
S:
	bF = m.G1
	au = 0
	if base.B2i32(bF == au)|base.B2i32(at == au) != 0 {
		goto T
	}
	av = y
U:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bS = m.G1
	if bS == 1 {
		J = W
		K = w
		L = q
		N = r
		O = T
		P = s
		Q = t
		R = 0
		goto a
	}
	ac = aw
	goto n
N:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+20))
	y = bq
	X = br
	Y = bs
	Z = bt
	aa = bu
	as = bv
	goto O
W:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ab
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 24
	aw = 0
	goto d
P:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	at = bC
	goto Q
R:
	m.StepsLeft = b - 1
	bE = Fn5294(m)
	a = m.M
	b = m.StepsLeft
	ab = bE
	goto S
T:
	m.StepsLeft = b - 1
	bG = Fn4917(m, y, X, Y, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto W
	}
	av = bG
	goto U
V:
	aw = av
	goto d
p:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az&8192 != 0 {
		goto X
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aA = bV
Y:
	bW = *(*int32)(unsafe.Add(a, _consts[5]))
	z = bW
	A = aA
	g = d + 12
	goto q
X:
	aA = int32(uint32(az)>>15) & 127
	goto Y
r:
	m.StepsLeft = b - 1
	bY = Fn4011(m, z, A)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bZ = m.G1
	if bZ == aB {
		J = z
		K = A
		L = q
		N = ad
		O = g
		P = s
		Q = t
		R = aB
		goto a
	}
	i = bY
	goto s
t:
	aC = 0
	aD = aC
	aE = aC
	p = d + 20
	goto u
w:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&8192 == 0 {
		goto Z
	}
	b4 = base.B2i32(int32(uint32(B)>>15)&127 <= c)
	if int32(uint32(B)>>15)&127 <= c {
		I = i
		goto b
	}
	aH = g
	aI = b4
aa:
	b5 = *(*int32)(unsafe.Add(a, uint32(aH+l)))
	C = b5
	D = aI
	goto x
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b2 <= c {
		I = i
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	aH = b3
	aI = B
	goto aa
y:
	m.StepsLeft = b - 1
	b7 = Fn11084(m, C)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		J = C
		K = c
		L = D
		N = i
		O = g
		P = l
		Q = p
		R = 2
		goto a
	}
	ae = b7
	goto z
A:
	E = ae
	goto B
C:
	if E != 0 {
		aO = E
		aP = D
		goto G
	}
	af = 2
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = aJ & 8192
	if aK != 0 {
		goto ab
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	n = cb
ac:
	if n == 0 {
		F = n
		G = af
		goto c
	}
	if c < 0 {
		F = n
		G = af
		goto c
	}
	cc = base.B2i32(n <= c)
	if n <= c {
		F = cc
		G = af
		goto c
	}
	if aK != 0 {
		goto ad
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	aL = cd
ae:
	aM = aL + l
	ce = *(*int32)(unsafe.Add(a, uint32(aM)))
	F = aM
	G = ce
c:
	ag = F
	H = G
	goto D
ab:
	n = int32(uint32(aJ)>>15) & 127
	goto ac
ad:
	aL = g
	goto ae
E:
	m.StepsLeft = b - 1
	cg = Fn4031(m, i, H)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		J = ag
		K = c
		L = H
		N = i
		O = g
		P = l
		Q = p
		R = 3
		goto a
	}
	aN = cg
	goto F
H:
	aF = aO
	c = c + 1
	aG = aP
	l = l + 4
	goto v
I:
	m.StepsLeft = b
	return I
}
func Fn4164(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aZ, a0, a1, a2, a3, j, a4, a5, a6, a7, a8, a9, ba, c, P int32
	var aj, Q, R, S, T, bb, bc, bd, be, bf, bg, bh, k, bi, bj, ak int32
	var U, al, bk, bl, E, bm, am, an, p, ao, ap, f, d, V, q, e int32
	var bn, aq, bo, bp, ar, bq, F, br, as, bs, bt, G, bu, at, g, bv int32
	var bw, H, au, bx, W, by, bz, bA, bB, bC, X, bD, bE, bF, C, av int32
	var aw, bG, bH, bI, bJ, bK, bL, bM, ax, bN, ay, bO, I, J, bP, az int32
	var Y, bQ, bR, l, bS, Z, aA, bT, aB, aC, bU, bV, bW, bX, bY, bZ int32
	var aa, b0, b1, b2, aD, aE, b3, aF, h, b4, n, b5, b6, b7, b8, aG int32
	var r, b9, ca, aH, aI, cb, cc, cd, ab, ce, aJ, cf, cg, K, ch, ci int32
	var cj, L, aK, aL, aM, aN, aO, aP, ck, cl, ac, aQ, cm, aR, cn, co int32
	var N, cp, aS, ad, cq, D, cr, cs, ct, cu, cv, s, cw, cx, cy, cz int32
	var cA, cB, O, ae, af, ag, ah, aT, cC, cD, cE, cF, cG, cH, cI, aU int32
	var cJ, cK, ai, cL, aV, cM, cN, aW, cO, cP, cQ, cR, cS, cT, cU, t int32
	var cV, cW, cX, aX, cY, aY, cZ, u, v, w, x, y, z, A, B, c0 int32
	var c1, c2, c3, c4, c5, o, c6, c7, c8 int32
	i = 0
	aZ = m.G1
	if aZ == 2 {
		goto e
	}
	c = l0
	P = i
	aj = i
	Q = i
	R = i
	S = i
	T = i
f:
	bb = m.G1
	if bb == 2 {
		goto g
	}
	k = i
h:
	bi = m.G1
	if bi == 0 {
		goto i
	}
	E = aj
j:
	bm = m.G1
	if bm == 0 {
		goto k
	}
	an = P
	p = E
	ao = R
	ap = S
	f = T
l:
	d = an
	V = Q
	q = ao
	e = ap
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = m.G1
	if bn == 0 {
		goto n
	}
	F = V
o:
	br = m.G1
	as = 0
	if base.B2i32(br == as)|base.B2i32(k == as) != 0 {
		goto p
	}
	G = F
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	g = G
b:
	bv = m.G1
	bw = m.G1
	if bw != 0 {
		goto s
	}
	H = base.B2i32(0 <= d+1073741824)
t:
	if H != 0 {
		goto u
	}
	au = 1
v:
	if au != 0 {
		goto w
	}
	h = q
x:
	b4 = m.G1
	if b4 != 0 {
		goto y
	}
	n = base.B2i32(h&1 == 0)
z:
	b5 = m.G1
	if n|b5 != 0 {
		goto A
	}
	r = h >> 1
B:
	b9 = m.G1
	ca = m.G1
	if ca != 0 {
		goto C
	}
	aH = base.B2i32(r < 0)
D:
	if aH != 0 {
		goto E
	}
	aI = 1
F:
	if aI != 0 {
		goto G
	}
	aJ = c
H:
	cf = m.G1
	if cf == 0 {
		goto I
	}
	K = aJ
J:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	cj = m.G1
	if cj == 0 {
		goto M
	}
	L = K
	aK = r
	aL = n
	aM = g
	aN = h
	aO = e
	aP = f
N:
	ck = m.G1
	if ck == 0 {
		goto O
	}
	ad = aK
P:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
	aY = L
R:
	cZ = m.G1
	if cZ == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 28
	a3 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = a4
	P = ba
	aj = a5
	Q = a9
	R = a6
	S = a7
	T = a8
	goto f
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = B
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = A
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 28
	m.StepsLeft = b
	return 0
g:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	k = bh
	goto h
i:
	bj = m.G0
	ak = 16
	U = bj - ak
	m.G0 = U
	m.StepsLeft = b - 1
	al = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = al
	bk = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	bl = Fn10832(m, bk)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + ak
	E = base.B2i32(base.B2i32(bl != 0) == 0)
	goto j
k:
	if E != 0 {
		L = c
		aK = P
		aL = E
		aM = Q
		aN = R
		aO = S
		aP = T
		goto N
	}
	am = 0
	an = am
	p = c + 12
	ao = 1
	ap = am
	f = c + 20
	goto l
n:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&8192 == 0 {
		goto T
	}
	if uint32(int32(uint32(aq)>>15)&127) <= uint32(d) {
		g = p
		goto b
	}
	ar = p
U:
	bq = *(*int32)(unsafe.Add(a, uint32(ar+e)))
	F = bq
	goto o
T:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if bo <= d {
		g = V
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = bp
	goto U
p:
	m.StepsLeft = b - 1
	bs = Fn11084(m, F)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		u = c
		v = d
		w = p
		x = F
		y = q
		z = e
		A = f
		B = 0
		goto a
	}
	G = bs
	goto q
r:
	at = base.B2i32(G&-3 == 0)
	if G&-3 == 0 {
		g = at
		goto b
	}
	d = d + 1
	V = at
	q = q + 2
	e = e + 4
	goto m
s:
	H = p
	goto t
u:
	au = bv
	goto v
w:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(k == 1) != 0 {
		goto V
	}
	aF = q
W:
	h = aF
	goto x
V:
	W = 0
	by = m.G1
	if by == 2 {
		goto X
	}
	C = d
	av = W
	aw = W
Y:
	bG = m.G1
	if bG == 2 {
		goto Z
	}
	ax = W
aa:
	bN = m.G1
	if bN == 0 {
		goto ab
	}
	I = av
	J = aw
ac:
	bP = m.G1
	az = 0
	if base.B2i32(bP == az)|base.B2i32(ax == az) != 0 {
		goto ad
	}
	l = I
ae:
	bS = m.G1
	if bS == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aE = 1
	b3 = m.G1
	if b3 == aE {
		u = c
		v = d
		w = H
		x = g
		y = q
		z = e
		A = f
		B = aE
		goto a
	}
	aF = aD
	goto W
X:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	bE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(X)+8))
	C = bD
	av = bE
	aw = bF
	goto Y
ag:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = C
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = J
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	aD = 0
	goto c
Z:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ax = bM
	goto aa
ab:
	ay = C >> 31
	bO = *(*int32)(unsafe.Add(a, _consts[12]))
	I = bO
	J = ay ^ C - ay
	goto ac
ad:
	Y = 1
	m.StepsLeft = b - 1
	bQ = Fn4221(m, I, Y, Y)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == Y {
		goto ag
	}
	l = bQ
	goto ae
af:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z&16384 != 0 {
		goto ah
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = J
	aB = Z
	aC = 1
ai:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aC
	if C < 0 {
		goto aj
	}
ak:
	aD = l
	goto c
ah:
	aA = Z&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	aB = aA
	aC = J
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(l))) = aB & -8193
	goto ak
y:
	n = H
	goto z
A:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(k == 2) != 0 {
		goto al
	}
	aG = d
am:
	r = aG
	goto B
al:
	m.StepsLeft = b - 1
	b7 = Fn7454(m, h)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		u = c
		v = d
		w = n
		x = g
		y = h
		z = e
		A = f
		B = 2
		goto a
	}
	aG = b7
	goto am
C:
	aH = n
	goto D
E:
	aI = b9
	goto F
G:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(k == 3) != 0 {
		goto an
	}
	ab = c
ao:
	ce = m.G1
	if ce == 0 {
		goto ap
	}
	aJ = ab
	goto H
an:
	m.StepsLeft = b - 1
	cc = Fn4042(m, c, 0, r)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		u = c
		v = r
		w = n
		x = g
		y = h
		z = e
		A = f
		B = 3
		goto a
	}
	ab = cc
	goto ao
ap:
	m.StepsLeft = b
	return ab
I:
	cg = *(*int32)(unsafe.Add(a, _consts[6]))
	K = cg
	goto J
K:
	m.StepsLeft = b - 1
	Fn5083(m, K, 25254738, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		u = K
		v = r
		w = n
		x = g
		y = h
		z = e
		A = f
		B = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cl = m.G0
	ac = cl - 16
	m.G0 = ac
	m.StepsLeft = b - 1
	aQ = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aQ
	cm = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	aR = Fn10856(m, cm)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto aq
	}
	N = 0
ar:
	m.G0 = ac + 16
	if N&1 != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	cp = Fn10005(m, N)
	a = m.M
	b = m.StepsLeft
	aS = cp
at:
	ad = aS
	goto P
aq:
	cn = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+32)))
	N = co
	goto ar
as:
	aS = N<<8 | 14
	goto at
Q:
	D = 0
	cr = m.G1
	if cr == 2 {
		goto au
	}
	O = L
	ae = ad
	af = D
	ag = D
	ah = D
	aT = D
av:
	cC = m.G1
	if cC == 2 {
		goto aw
	}
	aU = D
ax:
	cJ = m.G1
	if cJ == 0 {
		goto ay
	}
	ai = aT
az:
	cL = m.G1
	aV = 0
	if base.B2i32(cL == aV)|base.B2i32(aU == aV) != 0 {
		goto aA
	}
	aW = O
aB:
	cO = m.G1
	if cO == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cY = m.G1
	if cY == 1 {
		u = L
		v = ad
		w = aL
		x = aM
		y = aN
		z = aO
		A = aP
		B = 5
		goto a
	}
	aY = aX
	goto R
au:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 24
	cv = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(s)+20))
	O = cw
	ae = cx
	af = cy
	ag = cz
	ah = cA
	aT = cB
	goto av
aD:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(t))) = O
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ai
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
	aX = 0
	goto d
aw:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aU = cI
	goto ax
ay:
	m.StepsLeft = b - 1
	cK = Fn5294(m)
	a = m.M
	b = m.StepsLeft
	ai = cK
	goto az
aA:
	m.StepsLeft = b - 1
	cM = Fn4917(m, O, ae, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aD
	}
	aW = cM
	goto aB
aC:
	aX = aW
	goto d
S:
	m.StepsLeft = b
	return aY
}
func Fn4302(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aI, aJ, aK, aL, aM, e, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var c, d, ad, ae, C, D, E, F, t, aW, aX, aY, aZ, a0, a1, a2 int32
	var u, a3, a4, G, v, j, a5, af, a6, ag, a7, a8, X, a9, ah, ba int32
	var H, bb, w, x, bc, y, Y, bd, I, Z, z, A, l, B, be, bf int32
	var ai, bg, n, bh, bi, bj, aj, bk, bl, ak, bm, bn, al, J, K, L int32
	var bo, am, bp, bq, br, bs, bt, o, bu, bv, bw, bx, by, bz, p, q int32
	var k, f, r, i, bA, bB, bC, bD, bE, bF, bG, N, bH, an, bI, bJ int32
	var ao, bK, bL, bM, bN, ap, bO, bP, bQ, aq, bR, aa, bS, bT, bU, bV int32
	var bW, bX, s, bY, bZ, b0, b1, b2, ar, b3, as, at, au, ab, av, aw int32
	var ax, ay, az, b4, aA, aB, aC, aD, aE, aF, aG, aH, b5, b6, ac, b7 int32
	var b8, b9, O, P, Q, R, S, T, U, V, W, ca, cb, cc, cd, ce int32
	var cf, g, cg, ch, ci int32
	h = 0
	aI = m.G1
	if aI == 2 {
		goto e
	}
	c = l0
	d = l1
	ad = h
	ae = h
	C = h
	D = h
	E = h
	F = h
	t = h
f:
	aW = m.G1
	if aW == 2 {
		goto g
	}
	u = h
h:
	a3 = m.G1
	if a3 == 0 {
		goto i
	}
	v = ad
	j = ae
j:
	a5 = m.G1
	if v != 0 {
		goto k
	}
	af = 1
l:
	if af != 0 {
		goto m
	}
	ah = v
n:
	ba = m.G1
	if ba == 0 {
		goto o
	}
	I = ah
	Z = C
	z = D
	A = E
	l = F
	B = t
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(u == 1) != 0 {
		goto q
	}
	n = I
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	J = c
	K = d
	L = Z
t:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(u == 2) != 0 {
		goto u
	}
v:
	b2 = m.G1
	if b2 == 0 {
		goto w
	}
	as = J
x:
	at = as
	au = K
	ab = n
	av = L
	aw = z
	ax = A
	ay = l
	az = B
y:
	b4 = m.G1
	if b4 == 0 {
		goto z
	}
	aA = at
	aB = au
	aC = ab
	aD = av
	aE = aw
	aF = ax
	aG = ay
	aH = az
A:
	b5 = m.G1
	if b5 == 0 {
		goto B
	}
	ac = aA
C:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(u == 3) != 0 {
		goto D
	}
E:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 36
	aM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aN
	d = aV
	ad = aO
	ae = aP
	C = aQ
	D = aR
	E = aS
	F = aT
	t = aU
	goto f
b:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = W
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = V
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 36
	m.StepsLeft = b
	return 0
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	u = a2
	goto h
i:
	a4 = m.G0
	G = a4 - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c
	v = base.B2i32(c != d)
	j = G
	goto j
k:
	af = a5
	goto l
m:
	a6 = m.G1
	ag = 0
	if base.B2i32(a6 == ag)|base.B2i32(u == ag) != 0 {
		goto G
	}
	X = v
H:
	a9 = m.G1
	if a9 == 0 {
		at = c
		au = d
		ab = X
		av = C
		aw = D
		ax = E
		ay = F
		az = t
		goto y
	}
	ah = X
	goto n
G:
	m.StepsLeft = b - 1
	a7 = Fn4303(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		O = c
		P = d
		Q = v
		R = C
		S = D
		T = E
		U = F
		V = t
		W = 0
		goto b
	}
	X = a7
	goto H
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H&16384 == 0 {
		goto I
	}
	w = int32(uint32(H)>>15) & 511
J:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&16384 == 0 {
		goto K
	}
	y = int32(uint32(x)>>15) & 511
L:
	Y = w + y
	if base.B2i32(y < 0) != base.B2i32(Y < w) {
		aA = c
		aB = d
		aC = H
		aD = x
		aE = w
		aF = y
		aG = Y
		aH = t
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, _consts[12]))
	I = int32(uint32(H^x^-1)>>13) & 1
	Z = x
	z = w
	A = y
	l = Y
	B = bd
	goto p
I:
	bb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	w = bb
	goto J
K:
	bc = *(*int32)(unsafe.Add(a, uint32(d+12)))
	y = bc
	goto L
q:
	m.StepsLeft = b - 1
	bf = Fn4221(m, B, l, I)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bg = m.G1
	if bg == ai {
		O = c
		P = d
		Q = I
		R = Z
		S = z
		T = A
		U = l
		V = B
		W = ai
		goto b
	}
	n = bf
	goto r
s:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bi&64 != 0 {
		goto M
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aj = bj
N:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bk&64 != 0 {
		goto O
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ak = bl
P:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if bm&64 != 0 {
		goto Q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n+16)))
	al = bn
R:
	J = aj
	K = ak
	L = al
	goto t
M:
	aj = c + 12
	goto N
O:
	ak = d + 12
	goto P
Q:
	al = n + 12
	goto R
u:
	am = 0
	bp = m.G1
	if bp == 2 {
		goto S
	}
	p = L
	q = l
	k = J
	f = z
	r = K
	i = A
T:
	bA = m.G1
	if bA == 2 {
		goto U
	}
	N = am
V:
	bH = m.G1
	if bH != 0 {
		goto W
	}
	an = base.B2i32(uint32(i) < uint32(f))
X:
	bI = m.G1
	if bI == 0 {
		goto Y
	}
Z:
	bJ = m.G1
	ao = 0
	if base.B2i32(bJ == ao)|base.B2i32(N == ao) != 0 {
		goto aa
	}
ab:
	bL = m.G1
	if bL == 0 {
		goto a
	}
ac:
	bM = m.G1
	if base.B2i32(bM == 0)&base.B2i32(69 < uint32(i)) != 0 {
		goto d
	}
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(N == 1) != 0 {
		goto ad
	}
ae:
	bP = m.G1
	if bP == 0 {
		goto a
	}
d:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(N == 2) != 0 {
		goto af
	}
a:
	b1 = m.G1
	if b1 == 1 {
		O = J
		P = K
		Q = n
		R = L
		S = z
		T = A
		U = l
		V = B
		W = 2
		goto b
	}
	goto v
S:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	by = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+20))
	p = bu
	q = bv
	k = bw
	f = bx
	r = by
	i = bz
	goto T
c:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aa
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(s))) = p
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = i
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	goto a
U:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	N = bG
	goto V
W:
	an = am
	goto X
Y:
	if an != 0 {
		goto ac
	}
	if 69 < uint32(f) {
		goto d
	}
	if k != r {
		goto ag
	}
	if f == i {
		m.StepsLeft = b - 1
		Fn4222(m, p, q, k, f)
		a = m.M
		b = m.StepsLeft
		goto a
	}
ag:
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4332(m, p, q, k, f, r, i)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		aa = 0
		goto c
	}
	goto ab
ad:
	m.StepsLeft = b - 1
	Fn4332(m, p, q, r, i, k, f)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bO = m.G1
	if bO == ap {
		aa = ap
		goto c
	}
	goto ae
af:
	aq = 0
	m.StepsLeft = b - 1
	Fn4223(m, p, q, k, f, r, i, aq, aq)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aa = 2
		goto c
	}
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 12
	ar = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ar
	b3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = b3
	goto x
z:
	m.G0 = j + 16
	m.StepsLeft = b
	return ab
B:
	b6 = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = b6
	goto C
D:
	m.StepsLeft = b - 1
	Fn5083(m, ac, 25172026, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		O = ac
		P = aB
		Q = aC
		R = aD
		S = aE
		T = aF
		U = aG
		V = aH
		W = 3
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4382(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aK, aL, aM, aN, aO, n, aP, aQ, aR, aS, aT, o, Z, p, aa int32
	var B, aU, aV, aW, aX, aY, aZ, a0, e, a1, ab, ac, v, q, a2, ad int32
	var a3, ae, af, a4, a5, a6, a7, a8, C, a9, ba, bb, w, D, ag, bc int32
	var bd, be, bf, bg, bh, bi, ah, bj, bk, E, bl, ai, aj, bm, bn, ak int32
	var bo, bp, bq, br, bs, bt, bu, F, bv, bw, bx, al, by, G, bz, x int32
	var bA, bB, am, bC, c, bD, an, H, bE, y, bF, bG, bH, bI, bJ, r int32
	var bK, bL, bM, bN, bO, I, z, ao, J, ap, bP, bQ, bR, bS, bT, bU int32
	var bV, K, bW, aq, L, N, O, bX, ar, bY, bZ, j, b0, as, b1, b2 int32
	var at, P, b3, au, b4, b5, av, aw, ax, b6, b7, b8, b9, ca, cb, s int32
	var cc, cd, ce, ay, cf, d, cg, ch, A, ci, Q, R, cj, ck, cl, az int32
	var cm, aA, aB, aC, S, cn, co, cp, aD, T, cq, cr, aE, cs, k, aF int32
	var aG, ct, aH, cu, cv, cw, cx, U, V, cy, cz, cA, W, cB, t, cC int32
	var cD, X, cE, cF, cG, Y, cH, aI, cI, cJ, aJ, cK, f, g, h, i int32
	var cL, cM, cN, cO, cP, cQ, u, cR, cS, cT int32
	_, _, _ = cu, cF, cI
	l = 0
	aK = m.G1
	if aK == 2 {
		goto h
	}
	o = l0
	Z = l
	p = l
	aa = l
	B = l
i:
	aU = m.G1
	if aU == 2 {
		goto j
	}
	e = l
k:
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	v = Z
	q = aa
m:
	a2 = m.G1
	if o != 0 {
		goto n
	}
	ad = 1
o:
	if ad != 0 {
		goto p
	}
	x = o
q:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	c = v
s:
	bD = m.G1
	if bD == 0 {
		goto t
	}
	H = x
u:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
	d = H
w:
	cg = m.G1
	if cg == 0 {
		goto x
	}
	A = p
y:
	ci = m.G1
	if ci == 0 {
		goto z
	}
	R = A
A:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	az = R
C:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	aC = az
E:
	S = aC
F:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	aD = S
H:
	T = aD
b:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto I
	}
	aE = c + 73
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	k = aE
	aF = base.B2i32(cs != 1)
J:
	if aF != 0 {
		goto K
	}
	aG = 1
L:
	if aG == 0 {
		t = c
		goto c
	}
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
N:
	cw = m.G1
	if cw == 0 {
		goto O
	}
	V = c
P:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
	W = V
R:
	cB = m.G1
	if cB == 0 {
		Y = W
		goto d
	}
	t = W
c:
	cC = m.G1
	if cC == 0 {
		goto S
	}
T:
	X = t
U:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 7) != 0 {
		goto V
	}
W:
	Y = X
d:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 8) != 0 {
		goto X
	}
Y:
	aJ = d
Z:
	cK = m.G1
	if cK == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 20
	aO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = aP
	Z = aT
	p = aQ
	aa = aR
	B = aS
	goto i
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = i
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = B
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
	m.StepsLeft = b
	return 0
j:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	e = a0
	goto k
l:
	ab = m.G0
	ac = ab - 16
	m.G0 = ac
	v = ab
	q = ac
	goto m
n:
	ad = a2
	goto o
p:
	a3 = m.G1
	ae = 0
	if base.B2i32(a3 == ae)|base.B2i32(e == ae) != 0 {
		goto ab
	}
	G = o
ac:
	bz = m.G1
	if bz == 0 {
		aJ = G
		goto Z
	}
	x = G
	goto q
ab:
	af = 0
	a4 = m.G1
	if a4 == 2 {
		goto ad
	}
	w = 25331752
	D = 19
	ag = af
ae:
	bc = m.G1
	if bc == 2 {
		goto af
	}
	ah = af
ag:
	bj = m.G1
	if bj == 0 {
		goto ah
	}
	E = ag
ai:
	bl = m.G1
	ai = 0
	if base.B2i32(bl == ai)|base.B2i32(ah == ai) != 0 {
		goto aj
	}
	ak = w
ak:
	bo = m.G1
	if bo == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	by = m.G1
	if by == 1 {
		f = o
		g = v
		h = p
		i = 0
		goto a
	}
	G = al
	goto ac
ad:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(C)+8))
	w = a9
	D = ba
	ag = bb
	goto ae
am:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = aj
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(F))) = w
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 12
	al = 0
	goto e
af:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ah = bi
	goto ag
ah:
	bk = *(*int32)(unsafe.Add(a, _consts[3]))
	E = bk
	goto ai
aj:
	aj = 0
	m.StepsLeft = b - 1
	bm = Fn9555(m, E, w, D, aj)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto am
	}
	ak = bm
	goto ak
al:
	al = ak
	goto e
r:
	m.StepsLeft = b - 1
	bB = Fn4355(m, x)
	a = m.M
	b = m.StepsLeft
	am = 1
	bC = m.G1
	if bC == am {
		f = x
		g = v
		h = p
		i = am
		goto a
	}
	c = bB
	goto s
t:
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	H = an
	goto u
v:
	y = 0
	bF = m.G1
	if bF == 2 {
		goto an
	}
	I = 25284333
	z = q
	ao = y
	J = y
	ap = y
ao:
	bP = m.G1
	if bP == 2 {
		goto ap
	}
	K = y
aq:
	bW = m.G1
	if bW == 0 {
		goto ar
	}
	N = ao
	O = ap
as:
	bX = m.G1
	ar = 0
	if base.B2i32(bX == ar)|base.B2i32(K == ar) != 0 {
		goto at
	}
	j = N
au:
	b0 = m.G1
	if b0 == 0 {
		goto av
	}
	P = J
aw:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(K == 1) != 0 {
		goto ax
	}
ay:
	b5 = m.G1
	if b5 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cf = m.G1
	if cf == 1 {
		f = H
		g = c
		h = p
		i = 2
		goto a
	}
	d = ay
	goto w
an:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	I = bK
	z = bO
	ao = bL
	J = bM
	ap = bN
	goto ao
g:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ax
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = O
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	ay = 0
	goto f
ap:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	K = bV
	goto aq
ar:
	aq = m.G0
	L = aq - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = z
	N = aq
	O = L
	goto as
at:
	m.StepsLeft = b - 1
	bY = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		av = N
		aw = J
		ax = 0
		goto g
	}
	j = bY
	goto au
av:
	as = j + 16
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if b1&32 != 0 {
		goto aA
	}
	at = as
aB:
	P = at
	goto aw
aA:
	b2 = *(*int32)(unsafe.Add(a, uint32(as)))
	at = b2
	goto aB
ax:
	m.StepsLeft = b - 1
	Fn9413(m, j, P, I, z)
	a = m.M
	b = m.StepsLeft
	au = 1
	b4 = m.G1
	if b4 == au {
		av = j
		aw = P
		ax = au
		goto g
	}
	goto ay
az:
	m.G0 = O + 16
	ay = j
	goto f
x:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c+72))))
	A = ch
	goto y
z:
	if A != 0 {
		S = A
		goto F
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+73))))
	if Q != 0 {
		T = Q
		goto b
	}
	R = Q
	goto A
B:
	m.StepsLeft = b - 1
	ck = Fn9569(m, d, 25215399, 7)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		f = d
		g = c
		h = R
		i = 3
		goto a
	}
	az = ck
	goto C
D:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c+72))))
	aB = base.B2i32(aA != 1)
	if aA != 1 {
		T = aB
		goto b
	}
	aC = aB
	goto E
G:
	m.StepsLeft = b - 1
	co = Fn9569(m, d, 25177209, 5)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		f = d
		g = c
		h = S
		i = 4
		goto a
	}
	aD = co
	goto H
I:
	k = T
	aF = B
	goto J
K:
	aG = cq
	goto L
M:
	aH = 5
	m.StepsLeft = b - 1
	cu = Fn9569(m, d, 25217369, aH)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		f = d
		g = c
		h = k
		i = aH
		goto a
	}
	goto N
O:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cx != 1 {
		t = c
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c+74))))
	if U != 0 {
		X = U
		goto U
	}
	V = U
	goto P
Q:
	m.StepsLeft = b - 1
	cz = Fn9569(m, d, 25234905, 5)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		f = d
		g = V
		h = k
		i = 6
		goto a
	}
	W = cz
	goto R
S:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(t+74))))
	if cD != 1 {
		Y = t
		goto d
	}
	goto T
V:
	m.StepsLeft = b - 1
	cF = Fn9569(m, d, 25241806, 9)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		f = d
		g = X
		h = k
		i = 7
		goto a
	}
	goto W
X:
	aI = 1
	m.StepsLeft = b - 1
	cI = Fn9569(m, d, 25332739, aI)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == aI {
		f = d
		g = Y
		h = k
		i = 8
		goto a
	}
	goto Y
aa:
	m.G0 = q + 16
	m.StepsLeft = b
	return aJ
}
func Fn4515(m *base.Module, l0 float64, l1 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cs, ct, cu, cv, cw, e, cx, cy, cz, cA, bj, aG, bk, bl, cB int32
	var cC, cD, cE, cF, cG, cH, l, cI, cJ, W, X, aH, bm, E, F, cK int32
	var bn, Y, aI, bo, cL, bp, bq, aJ, aK, G, cM, br, Z, cN, cO, cP int32
	var cQ, cR, aa, cS, cT, cU, bs, bt, bu, cV, cW, cX, cY, cZ, c0, c1 int32
	var aL, c2, c3, aM, bv, c4, ab, ac, aN, c5, bw, c6, c7, f, c8, aO int32
	var c9, da, db, bx, dc, dd, by, bz, bA, de, df, dg, dh, di, dj, ad int32
	var dk, dl, dm, bB, dn, ae, do, dp, af, dq, dr, bC, ds, aP, dt, bD int32
	var H, I, du, ag, dv, ah, aQ, bE, bF, aR, dw, ai, dx, dy, dz, dA int32
	var dB, aj, dC, dD, dE, bG, bH, bI, dF, dG, dH, dI, dJ, dK, dL, aS int32
	var dM, dN, aT, bJ, dO, ak, al, aU, dP, bK, dQ, dR, g, dS, aV, dT int32
	var dU, dV, bL, dW, dX, bM, bN, bO, dY, dZ, d0, d1, d2, d3, am, d4 int32
	var d5, d6, bP, d7, aW, d8, aX, d9, ea, J, aY, eb, ec, K, aZ, ed int32
	var ee, an, ef, eg, eh, ei, ej, ao, ek, el, em, bQ, bR, bS, en, eo int32
	var ep, eq, er, es, et, a0, eu, ev, a1, bT, ew, ap, aq, a2, ex, bU int32
	var ey, ez, h, eA, a3, eB, eC, eD, bV, eE, eF, bW, bX, bY, eG, eH int32
	var eI, eJ, eK, eL, ar, eM, eN, eO, bZ, eP, L, eQ, eR, as, eS, eT int32
	var eU, eV, eW, at, eX, eY, eZ, b0, b1, b2, e0, e1, e2, e3, e4, e5 int32
	var e6, a4, e7, e8, a5, b3, e9, au, av, a6, fa, b4, fb, fc, i, fd int32
	var a7, fe, ff, fg, b5, fh, fi, b6, b7, b8, fj, fk, fl, fm, fn, fo int32
	var aw, fp, fq, fr, b9, fs, a8, ft, fu, a9, fv, fw, fx, ca, ba, fy int32
	var s, t, u, v, fz, fA, fB, fC, fD, fE, j, fF, fG, fH int32
	var cb, fI, fJ, fK, fL, N, d, cc, cd, ce, O, fM, k, ax, w, cf float64
	var P, cg, ch, Q, ay, az, fN, bb, R, bc, x, ci, y, cj, S, ck float64
	var aA, bd, be, fO, bf, T, bg, cl, c, fP, aB, aC, fQ, fR, fS, fT float64
	var n, fU, aD, aE, fV, fW, fX, fY, o, U, V, fZ, bh, aF, f0, bi float64
	var z, A, B, C float64
	var p, cm, cn, q, co, cp, r, cq, cr int64
	D = 0
	cb = float64(0)
	cs = m.G1
	if cs == 2 {
		goto t
	}
	N = l0
	d = l1
	bj = D
	cc = cb
	aG = D
	bk = D
	bl = D
	cd = cb
u:
	cB = m.G1
	if cB == 2 {
		goto v
	}
	l = D
w:
	cI = m.G1
	if cI == 0 {
		goto x
	}
	E = bj
	k = cc
	F = bk
	ax = cd
y:
	cK = m.G1
	if cK == 0 {
		goto z
	}
	Q = N
	ay = d
	aJ = E
	aK = aG
	G = bl
	az = ax
A:
	cM = m.G1
	br = 0
	if base.B2i32(cM == br)|base.B2i32(l == br) != 0 {
		goto B
	}
	ae = aJ
C:
	do = m.G1
	if do == 0 {
		goto D
	}
	af = aK
E:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(l == 1) != 0 {
		goto F
	}
	aP = ae
G:
	dt = m.G1
	if dt == 0 {
		ba = aP
		goto k
	}
	R = Q
	bc = ay
	bD = aP
	H = af
	I = G
	x = az
H:
	du = m.G1
	if du != 0 {
		goto I
	}
	ag = base.F64_ne(k, float64(0))
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	aA = R
	bd = bc
	aR = ag
	be = k
L:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(l == 2) != 0 {
		goto M
	}
	aW = aR
N:
	d8 = m.G1
	if d8 == 0 {
		ba = aW
		goto k
	}
	T = aA
	bg = bd
	aX = aW
	cl = be
O:
	d9 = m.G1
	if d9 == 0 {
		goto P
	}
	U = bg
	V = cl
Q:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
	L = aX
S:
	eQ = m.G1
	if eQ != 0 {
		goto T
	}
	aF = base.F64_mul(T, U)
U:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(l == 4) != 0 {
		goto V
	}
	a8 = I
W:
	ft = m.G1
	if ft == 0 {
		goto X
	}
	a9 = H
Y:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(l == 5) != 0 {
		goto Z
	}
	ca = L
aa:
	ba = ca
k:
	fy = m.G1
	if fy == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 48
	cw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cw)))
	fI = *(*float64)(unsafe.Add(a, uint32(e)))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fJ = *(*float64)(unsafe.Add(a, uint32(e)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+36))
	fK = *(*float64)(unsafe.Add(a, uint32(e)+40))
	fL = *(*float64)(unsafe.Add(a, uint32(e)+8))
	N = fI
	d = fL
	bj = cx
	cc = fJ
	aG = cy
	bk = cz
	bl = cA
	cd = fK
	goto u
a:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = v
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*float64)(unsafe.Add(a, uint32(j))) = z
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	*(*float64)(unsafe.Add(a, uint32(j)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = u
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = C
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 48
	m.StepsLeft = b
	return 0
v:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	l = cH
	goto w
x:
	cJ = m.G0
	W = cJ - 32
	m.G0 = W
	X = W + 24
	p = base.I64_reinterpret_f64(d)
	aH = base.I32_wrap_i64(int64(uint64(p)>>52)) & 2047
	bm = aH - 1023
	if 1075 <= uint32(aH) {
		goto ac
	}
	if uint32(aH) <= 1022 {
		goto ad
	}
	cm = base.I64_extend_i32_u(bm)
	if p<<(uint(cm)%64)&4503599627370495 == 0 {
		goto ae
	}
	cn = int64(-4503599627370496) >> (uint(cm) % 64) & p
	*(*int64)(unsafe.Add(a, uint32(X))) = cn
	ce = base.F64_sub(d, base.F64_reinterpret_i64(cn))
af:
	O = ce
h:
	fM = *(*float64)(unsafe.Add(a, uint32(W)+24))
	E = base.F64_eq(O, float64(0.5))
	k = O
	F = W
	ax = fM
	goto y
ac:
	*(*float64)(unsafe.Add(a, uint32(X))) = d
	if base.B2i32(bm == 1024)&base.B2i32(p&4503599627370495 != 0) != 0 {
		ce = d
		goto af
	}
	O = base.F64_reinterpret_i64(p & int64(-9223372036854775807-1))
	goto h
ad:
	*(*int64)(unsafe.Add(a, uint32(X))) = p & int64(-9223372036854775807-1)
	O = d
	goto h
ae:
	*(*float64)(unsafe.Add(a, uint32(X))) = d
	O = base.F64_reinterpret_i64(p & int64(-9223372036854775807-1))
	goto h
z:
	if E == 0 {
		goto ag
	}
ah:
	w = base.F64_mul(ax, float64(0.5))
	Y = F + 8
	q = base.I64_reinterpret_f64(w)
	aI = base.I32_wrap_i64(int64(uint64(q)>>52)) & 2047
	bo = aI - 1023
	if 1075 <= uint32(aI) {
		goto ai
	}
	if uint32(aI) <= 1022 {
		goto aj
	}
	co = base.I64_extend_i32_u(bo)
	if q<<(uint(co)%64)&4503599627370495 == 0 {
		goto ak
	}
	cp = int64(-4503599627370496) >> (uint(co) % 64) & q
	*(*int64)(unsafe.Add(a, uint32(Y))) = cp
	cf = base.F64_sub(w, base.F64_reinterpret_i64(cp))
al:
	P = cf
i:
	cL = *(*int32)(unsafe.Add(a, _consts[44]))
	cg = base.F64_neg(N)
	bp = base.F64_ne(P, k)
	bq = bp ^ E
	if bq != 0 {
		goto am
	}
	ch = N
an:
	Q = ch
	ay = P
	aJ = bq
	aK = bp
	G = cL
	az = cg
	goto A
ag:
	bn = base.F64_ne(k, float64(-0.5))
	if bn != 0 {
		R = N
		bc = d
		bD = E
		H = aG
		I = bn
		x = ax
		goto H
	}
	goto ah
ai:
	*(*float64)(unsafe.Add(a, uint32(Y))) = w
	if base.B2i32(bo == 1024)&base.B2i32(q&4503599627370495 != 0) != 0 {
		cf = w
		goto al
	}
	P = base.F64_reinterpret_i64(q & int64(-9223372036854775807-1))
	goto i
aj:
	*(*int64)(unsafe.Add(a, uint32(Y))) = q & int64(-9223372036854775807-1)
	P = w
	goto i
ak:
	*(*float64)(unsafe.Add(a, uint32(Y))) = w
	P = base.F64_reinterpret_i64(q & int64(-9223372036854775807-1))
	goto i
am:
	ch = cg
	goto an
B:
	Z = 0
	cN = m.G1
	if cN == 2 {
		goto ao
	}
	bb = Q
	bs = Z
	bt = Z
	bu = Z
ap:
	cV = m.G1
	if cV == 2 {
		goto aq
	}
	aL = Z
ar:
	c2 = m.G1
	if c2 == 0 {
		goto as
	}
	ab = bs
	ac = bt
	aN = bu
at:
	c5 = m.G1
	bw = 0
	if base.B2i32(c5 == bw)|base.B2i32(aL == bw) != 0 {
		goto au
	}
	f = ab
av:
	c8 = m.G1
	if c8 == 0 {
		goto aw
	}
	aO = ac
ax:
	c9 = m.G1
	if c9 == 0 {
		goto ay
	}
az:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(aL == 1) != 0 {
		goto aA
	}
d:
	dd = m.G1
	if dd == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dn = m.G1
	if dn == 1 {
		z = Q
		A = ay
		s = aJ
		B = k
		t = aK
		u = G
		C = az
		v = 0
		goto a
	}
	ae = bB
	goto C
ao:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 20
	cR = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cR)))
	fN = *(*float64)(unsafe.Add(a, uint32(aa)))
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bb = fN
	bs = cU
	bt = cS
	bu = cT
	goto ap
m:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bA
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*float64)(unsafe.Add(a, uint32(ad))) = bb
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = aN
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	bB = 0
	goto l
aq:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aL = c1
	goto ar
as:
	c3 = m.G0
	aM = c3 - 16
	m.G0 = aM
	m.StepsLeft = b - 1
	bv = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bv
	c4 = *(*int32)(unsafe.Add(a, _consts[45]))
	ab = bv
	ac = c4
	aN = aM
	goto at
au:
	m.StepsLeft = b - 1
	c6 = Fn5648(m, ab, ac, 4, 20)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		by = ab
		bz = ac
		bA = 0
		goto m
	}
	f = c6
	goto av
aw:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = bb
	aO = base.B2i32(f == 0)
	goto ax
ay:
	if aO != 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if da&8 != 0 {
		goto d
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn10611(m, f)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dc = m.G1
	if dc == bx {
		by = f
		bz = aO
		bA = bx
		goto m
	}
	goto d
aB:
	m.G0 = aN + 16
	bB = f
	goto l
D:
	dp = *(*int32)(unsafe.Add(a, _consts[46]))
	af = dp
	goto E
F:
	m.StepsLeft = b - 1
	dr = Fn4516(m, af, G, ae)
	a = m.M
	b = m.StepsLeft
	bC = 1
	ds = m.G1
	if ds == bC {
		z = Q
		A = ay
		s = ae
		B = k
		t = af
		u = G
		C = az
		v = bC
		goto a
	}
	aP = dr
	goto G
I:
	ag = bD
	goto J
K:
	if ag != 0 {
		T = R
		bg = bc
		aX = ag
		cl = k
		goto O
	}
	ci = base.F64_neg(R)
	y = base.F64_mul(x, float64(0.5))
	ah = F + 16
	r = base.I64_reinterpret_f64(y)
	aQ = base.I32_wrap_i64(int64(uint64(r)>>52)) & 2047
	bE = aQ - 1023
	if 1075 <= uint32(aQ) {
		goto aC
	}
	if uint32(aQ) <= 1022 {
		goto aD
	}
	cq = base.I64_extend_i32_u(bE)
	if r<<(uint(cq)%64)&4503599627370495 == 0 {
		goto aE
	}
	cr = int64(-4503599627370496) >> (uint(cq) % 64) & r
	*(*int64)(unsafe.Add(a, uint32(ah))) = cr
	cj = base.F64_sub(y, base.F64_reinterpret_i64(cr))
aF:
	S = cj
j:
	bF = base.F64_ne(S, float64(0))
	if bF != 0 {
		goto aG
	}
	ck = R
aH:
	aA = ck
	bd = ci
	aR = bF
	be = S
	goto L
aC:
	*(*float64)(unsafe.Add(a, uint32(ah))) = y
	if base.B2i32(bE == 1024)&base.B2i32(r&4503599627370495 != 0) != 0 {
		cj = y
		goto aF
	}
	S = base.F64_reinterpret_i64(r & int64(-9223372036854775807-1))
	goto j
aD:
	*(*int64)(unsafe.Add(a, uint32(ah))) = r & int64(-9223372036854775807-1)
	S = y
	goto j
aE:
	*(*float64)(unsafe.Add(a, uint32(ah))) = y
	S = base.F64_reinterpret_i64(r & int64(-9223372036854775807-1))
	goto j
aG:
	ck = ci
	goto aH
M:
	ai = 0
	dx = m.G1
	if dx == 2 {
		goto aI
	}
	bf = aA
	bG = ai
	bH = ai
	bI = ai
aJ:
	dF = m.G1
	if dF == 2 {
		goto aK
	}
	aS = ai
aL:
	dM = m.G1
	if dM == 0 {
		goto aM
	}
	ak = bG
	al = bH
	aU = bI
aN:
	dP = m.G1
	bK = 0
	if base.B2i32(dP == bK)|base.B2i32(aS == bK) != 0 {
		goto aO
	}
	g = ak
aP:
	dS = m.G1
	if dS == 0 {
		goto aQ
	}
	aV = al
aR:
	dT = m.G1
	if dT == 0 {
		goto aS
	}
aT:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aS == 1) != 0 {
		goto aU
	}
e:
	dX = m.G1
	if dX == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d7 = m.G1
	if d7 == 1 {
		z = aA
		A = bd
		s = aR
		B = be
		t = H
		u = I
		C = x
		v = 2
		goto a
	}
	aW = bP
	goto N
aI:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 20
	dB = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dB)))
	fO = *(*float64)(unsafe.Add(a, uint32(aj)))
	dC = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	bf = fO
	bG = dE
	bH = dC
	bI = dD
	goto aJ
o:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bO
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*float64)(unsafe.Add(a, uint32(am))) = bf
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = aU
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 20
	bP = 0
	goto n
aK:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	aS = dL
	goto aL
aM:
	dN = m.G0
	aT = dN - 16
	m.G0 = aT
	m.StepsLeft = b - 1
	bJ = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bJ
	dO = *(*int32)(unsafe.Add(a, _consts[45]))
	ak = bJ
	al = dO
	aU = aT
	goto aN
aO:
	m.StepsLeft = b - 1
	dQ = Fn5648(m, ak, al, 4, 20)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		bM = ak
		bN = al
		bO = 0
		goto o
	}
	g = dQ
	goto aP
aQ:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = bf
	aV = base.B2i32(g == 0)
	goto aR
aS:
	if aV != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if dU&8 != 0 {
		goto e
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn10611(m, g)
	a = m.M
	b = m.StepsLeft
	bL = 1
	dW = m.G1
	if dW == bL {
		bM = g
		bN = aV
		bO = bL
		goto o
	}
	goto e
aV:
	m.G0 = aU + 16
	bP = g
	goto n
P:
	c = base.F64_mul(bg, float64(3.141592653589793))
	ea = m.G0
	J = ea - 16
	m.G0 = J
	aY = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(aY) <= 1072243195 {
		goto aW
	}
	if 2146435072 <= uint32(aY) {
		goto aX
	}
	m.StepsLeft = b - 1
	eb = Fn12623(m, c, J)
	a = m.M
	b = m.StepsLeft
	aB = *(*float64)(unsafe.Add(a, uint32(J)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(J)))
	switch eb&3 - 1 {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	default:
	}
	m.StepsLeft = b - 1
	fQ = Fn12624(m, aC, aB, 1)
	a = m.M
	b = m.StepsLeft
	n = fQ
b:
	m.G0 = J + 16
	ec = m.G0
	K = ec - 16
	m.G0 = K
	aZ = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(aZ) <= 1072243195 {
		goto a1
	}
	if 2146435072 <= uint32(aZ) {
		o = base.F64_sub(c, c)
		goto c
	}
	m.StepsLeft = b - 1
	ed = Fn12623(m, c, K)
	a = m.M
	b = m.StepsLeft
	aD = *(*float64)(unsafe.Add(a, uint32(K)+8))
	aE = *(*float64)(unsafe.Add(a, uint32(K)))
	switch ed&3 - 1 {
	case 0:
		goto a2
	case 1:
		goto a3
	case 2:
		goto a4
	default:
	}
	m.StepsLeft = b - 1
	fV = Fn12621(m, aE, aD)
	a = m.M
	b = m.StepsLeft
	o = fV
c:
	m.G0 = K + 16
	U = n
	V = base.F64_mul(T, o)
	goto Q
aW:
	if uint32(aY) < 1045430272 {
		n = c
		goto b
	}
	m.StepsLeft = b - 1
	fP = Fn12624(m, c, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	n = fP
	goto b
aX:
	n = base.F64_sub(c, c)
	goto b
a0:
	m.StepsLeft = b - 1
	fT = Fn12621(m, aC, aB)
	a = m.M
	b = m.StepsLeft
	n = base.F64_neg(fT)
	goto b
aZ:
	m.StepsLeft = b - 1
	fS = Fn12624(m, aC, aB, 1)
	a = m.M
	b = m.StepsLeft
	n = base.F64_neg(fS)
	goto b
aY:
	m.StepsLeft = b - 1
	fR = Fn12621(m, aC, aB)
	a = m.M
	b = m.StepsLeft
	n = fR
	goto b
a1:
	if uint32(aZ) < 1044816030 {
		o = float64(1)
		goto c
	}
	m.StepsLeft = b - 1
	fU = Fn12621(m, c, float64(0))
	a = m.M
	b = m.StepsLeft
	o = fU
	goto c
a4:
	m.StepsLeft = b - 1
	fY = Fn12624(m, aE, aD, 1)
	a = m.M
	b = m.StepsLeft
	o = fY
	goto c
a3:
	m.StepsLeft = b - 1
	fX = Fn12621(m, aE, aD)
	a = m.M
	b = m.StepsLeft
	o = base.F64_neg(fX)
	goto c
a2:
	m.StepsLeft = b - 1
	fW = Fn12624(m, aE, aD, 1)
	a = m.M
	b = m.StepsLeft
	o = base.F64_neg(fW)
	goto c
R:
	an = 0
	ef = m.G1
	if ef == 2 {
		goto a5
	}
	bh = V
	bQ = an
	bR = an
	bS = an
a6:
	en = m.G1
	if en == 2 {
		goto a7
	}
	a0 = an
a8:
	eu = m.G1
	if eu == 0 {
		goto a9
	}
	ap = bQ
	aq = bR
	a2 = bS
ba:
	ex = m.G1
	bU = 0
	if base.B2i32(ex == bU)|base.B2i32(a0 == bU) != 0 {
		goto bb
	}
	h = ap
bc:
	eA = m.G1
	if eA == 0 {
		goto bd
	}
	a3 = aq
be:
	eB = m.G1
	if eB == 0 {
		goto bf
	}
bg:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(a0 == 1) != 0 {
		goto bh
	}
f:
	eF = m.G1
	if eF == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eP = m.G1
	if eP == 1 {
		z = T
		A = U
		s = aX
		B = V
		t = H
		u = I
		C = x
		v = 3
		goto a
	}
	L = bZ
	goto S
a5:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 20
	ej = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ej)))
	fZ = *(*float64)(unsafe.Add(a, uint32(ao)))
	ek = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	el = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	em = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	bh = fZ
	bQ = em
	bR = ek
	bS = el
	goto a6
q:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bY
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*float64)(unsafe.Add(a, uint32(ar))) = bh
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = a2
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 20
	bZ = 0
	goto p
a7:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	a0 = et
	goto a8
a9:
	ev = m.G0
	a1 = ev - 16
	m.G0 = a1
	m.StepsLeft = b - 1
	bT = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = bT
	ew = *(*int32)(unsafe.Add(a, _consts[45]))
	ap = bT
	aq = ew
	a2 = a1
	goto ba
bb:
	m.StepsLeft = b - 1
	ey = Fn5648(m, ap, aq, 4, 20)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		bW = ap
		bX = aq
		bY = 0
		goto q
	}
	h = ey
	goto bc
bd:
	*(*float64)(unsafe.Add(a, uint32(h+12))) = bh
	a3 = base.B2i32(h == 0)
	goto be
bf:
	if a3 != 0 {
		goto f
	}
	if h&3 != 0 {
		goto f
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if eC&8 != 0 {
		goto f
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn10611(m, h)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eE = m.G1
	if eE == bV {
		bW = h
		bX = a3
		bY = bV
		goto q
	}
	goto f
bi:
	m.G0 = a2 + 16
	bZ = h
	goto p
T:
	aF = T
	goto U
V:
	as = 0
	eS = m.G1
	if eS == 2 {
		goto bj
	}
	bi = aF
	b0 = as
	b1 = as
	b2 = as
bk:
	e0 = m.G1
	if e0 == 2 {
		goto bl
	}
	a4 = as
bm:
	e7 = m.G1
	if e7 == 0 {
		goto bn
	}
	au = b0
	av = b1
	a6 = b2
bo:
	fa = m.G1
	b4 = 0
	if base.B2i32(fa == b4)|base.B2i32(a4 == b4) != 0 {
		goto bp
	}
	i = au
bq:
	fd = m.G1
	if fd == 0 {
		goto br
	}
	a7 = av
bs:
	fe = m.G1
	if fe == 0 {
		goto bt
	}
bu:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(a4 == 1) != 0 {
		goto bv
	}
g:
	fi = m.G1
	if fi == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fs = m.G1
	if fs == 1 {
		z = aF
		A = U
		s = L
		B = V
		t = H
		u = I
		C = x
		v = 4
		goto a
	}
	a8 = b9
	goto W
bj:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 20
	eW = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(eW)))
	f0 = *(*float64)(unsafe.Add(a, uint32(at)))
	eX = *(*int32)(unsafe.Add(a, uint32(at)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(at)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(at)+8))
	bi = f0
	b0 = eZ
	b1 = eX
	b2 = eY
	goto bk
s:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = b8
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*float64)(unsafe.Add(a, uint32(aw))) = bi
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = a6
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 20
	b9 = 0
	goto r
bl:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	a4 = e6
	goto bm
bn:
	e8 = m.G0
	a5 = e8 - 16
	m.G0 = a5
	m.StepsLeft = b - 1
	b3 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = b3
	e9 = *(*int32)(unsafe.Add(a, _consts[45]))
	au = b3
	av = e9
	a6 = a5
	goto bo
bp:
	m.StepsLeft = b - 1
	fb = Fn5648(m, au, av, 4, 20)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		b6 = au
		b7 = av
		b8 = 0
		goto s
	}
	i = fb
	goto bq
br:
	*(*float64)(unsafe.Add(a, uint32(i+12))) = bi
	a7 = base.B2i32(i == 0)
	goto bs
bt:
	if a7 != 0 {
		goto g
	}
	if i&3 != 0 {
		goto g
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ff&8 != 0 {
		goto g
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn10611(m, i)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	fh = m.G1
	if fh == b5 {
		b6 = i
		b7 = a7
		b8 = b5
		goto s
	}
	goto g
bw:
	m.G0 = a6 + 16
	b9 = i
	goto r
X:
	fu = *(*int32)(unsafe.Add(a, _consts[46]))
	a9 = fu
	goto Y
Z:
	m.StepsLeft = b - 1
	fw = Fn4516(m, a9, L, a8)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		z = aF
		A = U
		s = L
		B = V
		t = a9
		u = a8
		C = x
		v = 5
		goto a
	}
	ca = fw
	goto aa
ab:
	m.G0 = F + 32
	m.StepsLeft = b
	return ba
}
func Fn4522(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bl, bm, bn, bo, bp, t, bq, br, bs, bt, bu, c, e, aH, aI int32
	var r, bv, bw, bx, by, bz, bA, bB, i, bC, bD, aJ, aj, u, bE, bF int32
	var aK, aL, bG, bH, L, bI, aM, aN, bJ, bK, bL, bM, bN, ak, bO, bP int32
	var bQ, v, al, aO, bR, bS, bT, bU, bV, bW, bX, aP, bY, w, bZ, aQ int32
	var aR, b0, b1, N, b2, aS, b3, b4, O, b5, b6, b7, b8, b9, ca, am int32
	var cb, cc, cd, an, ce, P, cf, cg, aT, ao, ch, ap, ci, cj, ck, cl int32
	var cm, Q, cn, co, cp, cq, s, k, aU, aV, cr, cs, ct, cu, cv, cw int32
	var cx, x, cy, cz, aW, f, R, cA, aX, cB, aY, cC, cD, aq, cE, g int32
	var cF, y, cG, cH, cI, cJ, aZ, cK, ar, cL, z, cM, S, T, cN, a0 int32
	var cO, cP, cQ, cR, U, cS, a1, cT, cU, a2, as, cV, V, W, X, Y int32
	var cW, cX, cY, cZ, c0, c1, Z, c2, c3, c4, a3, a4, c5, at, c6, d int32
	var A, c7, B, c8, a5, au, h, c9, da, aa, db, a6, dc, dd, de, df int32
	var dg, av, dh, di, dj, C, aw, a7, dk, dl, dm, dn, do, dp, dq, a8 int32
	var dr, D, ds, a9, ba, dt, du, ab, dv, bb, dw, dx, ac, dy, dz, dA int32
	var dB, dC, dD, ax, dE, dF, dG, ay, dH, ad, dI, dJ, bc, ae, dK, dL int32
	var af, dM, bd, dN, dO, dP, dQ, dR, az, dS, dT, dU, E, aA, be, dV int32
	var dW, dX, dY, dZ, d0, d1, bf, d2, F, d3, bg, bh, d4, d5, ag, d6 int32
	var bi, d7, d8, ah, d9, ea, eb, ec, ed, ee, aB, ef, eg, eh, aC, ei int32
	var G, ej, aD, ek, el, em, en, aE, eo, ai, aF, ep, eq, er, aG, es int32
	var l, H, I, et, eu, bj, ev, ew, bk, j, ex, n, o, p, q, ey int32
	var ez, eA, eB, eC, eD, J, eE, eF, eG int32
	K = 0
	bl = m.G1
	if bl == 2 {
		goto o
	}
	c = l0
	e = l1
	aH = K
	aI = K
	r = K
p:
	bv = m.G1
	if bv == 2 {
		goto q
	}
	i = K
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	aj = aH
	u = aI
t:
	bE = m.G1
	if bE == 0 {
		goto u
	}
	L = aj
v:
	bI = m.G1
	aM = 0
	if base.B2i32(bI == aM)|base.B2i32(i == aM) != 0 {
		goto w
	}
	P = L
x:
	cf = m.G1
	if cf == 0 {
		goto y
	}
	ao = P
z:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
	at = e
B:
	c6 = m.G1
	if c6 == 0 {
		j = at
		goto a
	}
	d = at
	A = ao
c:
	c7 = m.G1
	if c7 != 0 {
		goto C
	}
	B = base.B2i32(c == 0)
D:
	c8 = m.G1
	if c8 == 0 {
		goto E
	}
	au = B
	h = r
F:
	c9 = m.G1
	if c9 == 0 {
		goto G
	}
	aa = au
H:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
	ad = aa
J:
	dI = m.G1
	if dI == 0 {
		goto K
	}
	bc = ad
L:
	ae = bc
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	af = ae
O:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(i == 3) != 0 {
		goto P
	}
	G = af
Q:
	ej = m.G1
	if ej == 0 {
		goto R
	}
	aD = G
S:
	ek = m.G1
	if base.B2i32(ek == 0)&base.B2i32(d == 1) != 0 {
		goto T
	}
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(i == 4) != 0 {
		goto U
	}
	aE = d
V:
	eo = m.G1
	if eo == 0 {
		j = aE
		goto a
	}
	ai = aE
	aF = aD
W:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(i == 5) != 0 {
		goto X
	}
	aG = ai
Y:
	es = m.G1
	if es == 0 {
		j = aG
		goto a
	}
	l = aG
	H = aF
	I = h
d:
	et = m.G1
	if et == 0 {
		goto Z
	}
aa:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(i == 6) != 0 {
		goto ab
	}
	bk = l
ac:
	j = bk
a:
	ex = m.G1
	if ex == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	br = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bq
	e = bu
	aH = br
	aI = bs
	r = bt
	goto p
b:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = q
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 20
	m.StepsLeft = b
	return 0
q:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	i = bB
	goto r
s:
	bD = m.G0
	aJ = bD - 16
	m.G0 = aJ
	aj = c & 1
	u = aJ
	goto t
u:
	if aj == 0 {
		goto ae
	}
af:
	bH = *(*int32)(unsafe.Add(a, _consts[12]))
	L = bH
	goto v
ae:
	bF = base.B2i32(c == 0)
	if c == 0 {
		d = e
		A = bF
		goto c
	}
	aK = c & 2
	if aK != 0 {
		d = e
		A = aK
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = base.B2i32(aL&31 != 10)
	if aL&31 != 10 {
		d = e
		A = bG
		goto c
	}
	goto af
w:
	aN = 0
	bJ = m.G1
	if bJ == 2 {
		goto ag
	}
	v = L
	al = 43
	aO = aN
ah:
	bR = m.G1
	if bR == 2 {
		goto ai
	}
	aP = aN
aj:
	bY = m.G1
	if bY == 0 {
		goto ak
	}
	w = aO
al:
	bZ = m.G1
	aQ = 0
	if base.B2i32(bZ == aQ)|base.B2i32(aP == aQ) != 0 {
		goto am
	}
	N = v
an:
	b2 = m.G1
	if b2 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ce = m.G1
	if ce == 1 {
		n = e
		o = L
		p = r
		q = 0
		goto b
	}
	P = an
	goto x
ag:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(ak)))
	bP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	v = bO
	al = bP
	aO = bQ
	goto ah
ap:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aR
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(am))) = v
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = w
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 12
	an = 0
	goto f
ai:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aP = bX
	goto aj
ak:
	if v != 0 {
		w = 0
		goto al
	}
	an = 1
	goto f
am:
	aR = 0
	m.StepsLeft = b - 1
	b0 = Fn10876(m, v, al, aR)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ap
	}
	N = b0
	goto an
ao:
	if N == 0 {
		O = w
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if aS == 0 {
		O = w
		goto g
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if b3&15 == 7 {
		O = w
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	O = int32(uint32(b4)>>20) & 1
g:
	an = O
	goto f
y:
	cg = base.B2i32(P == 0)
	if P == 0 {
		d = e
		A = cg
		goto c
	}
	if c == 1 {
		j = e
		goto a
	}
	aT = base.B2i32(e != 1)
	if aT != 0 {
		ao = aT
		goto z
	}
	j = c
	goto a
A:
	ap = 0
	ci = m.G1
	if ci == 2 {
		goto aq
	}
	s = c
	k = e
	aU = ap
	aV = ap
ar:
	cr = m.G1
	if cr == 2 {
		goto as
	}
	x = ap
at:
	cy = m.G1
	if cy == 0 {
		goto au
	}
	f = aU
	R = aV
av:
	cA = m.G1
	if R != 0 {
		goto aw
	}
	aX = 1
ax:
	if aX != 0 {
		goto ay
	}
	g = s
az:
	cF = m.G1
	if cF != 0 {
		goto aA
	}
	y = base.B2i32(g == 0)
aB:
	cG = m.G1
	if cG == 0 {
		goto aC
	}
aD:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(x == 1) != 0 {
		goto aE
	}
	ar = g
aF:
	cL = m.G1
	if cL == 0 {
		as = ar
		goto m
	}
	z = ar
h:
	cM = m.G1
	if cM == 0 {
		goto aG
	}
	S = z
	T = k
aH:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(x == 2) != 0 {
		goto aI
	}
aJ:
	cP = m.G1
	if cP == 0 {
		goto aK
	}
	U = S
aL:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(x == 3) != 0 {
		goto aM
	}
	a2 = U
aN:
	as = a2
m:
	cV = m.G1
	if cV == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a4 = 1
	c5 = m.G1
	if c5 == a4 {
		n = e
		o = ao
		p = r
		q = a4
		goto b
	}
	at = a3
	goto B
aq:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 16
	cm = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(Q)))
	co = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	s = cn
	k = cq
	aU = co
	aV = cp
	goto ar
e:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = Y
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = X
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 16
	a3 = 0
	goto n
as:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	x = cx
	goto at
au:
	cz = m.G0
	aW = cz - 16
	m.G0 = aW
	f = aW
	R = base.B2i32(s&1 == 0)
	goto av
aw:
	aX = cA
	goto ax
ay:
	cB = m.G1
	aY = 0
	if base.B2i32(cB == aY)|base.B2i32(x == aY) != 0 {
		goto aP
	}
	aq = s
aQ:
	cE = m.G1
	if cE == 0 {
		as = aq
		goto m
	}
	g = aq
	goto az
aP:
	m.StepsLeft = b - 1
	cC = Fn7472(m, s, k)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		V = s
		W = k
		X = R
		Y = 0
		goto e
	}
	aq = cC
	goto aQ
aA:
	y = R
	goto aB
aC:
	if y != 0 {
		z = g
		goto h
	}
	if g&2 != 0 {
		z = g
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if cH&31 != 10 {
		z = g
		goto h
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	cJ = Fn4295(m, g, k)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cK = m.G1
	if cK == aZ {
		V = g
		W = k
		X = y
		Y = aZ
		goto e
	}
	ar = cJ
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	S = f + 12
	T = f + 8
	goto aH
aI:
	a0 = 1
	m.StepsLeft = b - 1
	Fn7433(m, S, T, a0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == a0 {
		V = S
		W = T
		X = y
		Y = 2
		goto e
	}
	goto aJ
aK:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = cR
	goto aL
aM:
	a1 = 1
	m.StepsLeft = b - 1
	cT = Fn10885(m, U, 43, a1, f)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == a1 {
		V = U
		W = T
		X = y
		Y = 3
		goto e
	}
	a2 = cT
	goto aN
aO:
	m.G0 = f + 16
	a3 = as
	goto n
C:
	B = A
	goto D
E:
	if B != 0 {
		l = d
		H = B
		I = r
		goto d
	}
	if c&3 != 0 {
		l = d
		H = B
		I = r
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	au = a5
	h = base.B2i32(a5&31 != 4)
	goto F
G:
	if h != 0 {
		ae = au
		goto M
	}
	da = *(*int32)(unsafe.Add(a, _consts[45]))
	aa = da
	goto H
I:
	a6 = 0
	dc = m.G1
	if dc == 2 {
		goto aR
	}
	C = aa
	aw = 43
	a7 = a6
aS:
	dk = m.G1
	if dk == 2 {
		goto aT
	}
	a8 = a6
aU:
	dr = m.G1
	if dr == 0 {
		goto aV
	}
	D = a7
aW:
	ds = m.G1
	a9 = 0
	if base.B2i32(ds == a9)|base.B2i32(a8 == a9) != 0 {
		goto aX
	}
	ab = C
aY:
	dv = m.G1
	if dv == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dH = m.G1
	if dH == 1 {
		n = d
		o = aa
		p = h
		q = 2
		goto b
	}
	ad = ay
	goto J
aR:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(av)))
	di = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(av)+8))
	C = dh
	aw = di
	a7 = dj
	goto aS
a0:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = ba
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = C
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = D
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 12
	ay = 0
	goto i
aT:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	a8 = dq
	goto aU
aV:
	if C != 0 {
		D = 0
		goto aW
	}
	ay = 1
	goto i
aX:
	ba = 0
	m.StepsLeft = b - 1
	dt = Fn10876(m, C, aw, ba)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto a0
	}
	ab = dt
	goto aY
aZ:
	if ab == 0 {
		ac = D
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if bb == 0 {
		ac = D
		goto j
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if dw&15 == 7 {
		ac = D
		goto j
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = int32(uint32(dx)>>20) & 1
j:
	ay = ac
	goto i
K:
	if ad != 0 {
		aD = ad
		goto S
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = dJ
	goto L
N:
	if ae&31 != 15 {
		l = d
		H = ae
		I = h
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, _consts[47]))
	af = dL
	goto O
P:
	bd = 0
	dN = m.G1
	if dN == 2 {
		goto a1
	}
	E = af
	aA = 43
	be = bd
a2:
	dV = m.G1
	if dV == 2 {
		goto a3
	}
	bf = bd
a4:
	d2 = m.G1
	if d2 == 0 {
		goto a5
	}
	F = be
a6:
	d3 = m.G1
	bg = 0
	if base.B2i32(d3 == bg)|base.B2i32(bf == bg) != 0 {
		goto a7
	}
	ag = E
a8:
	d6 = m.G1
	if d6 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ei = m.G1
	if ei == 1 {
		n = d
		o = af
		p = h
		q = 3
		goto b
	}
	G = aC
	goto Q
a1:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(az)))
	dT = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(az)+8))
	E = dS
	aA = dT
	be = dU
	goto a2
ba:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bh
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = E
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = F
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 12
	aC = 0
	goto k
a3:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bf = d1
	goto a4
a5:
	if E != 0 {
		F = 0
		goto a6
	}
	aC = 1
	goto k
a7:
	bh = 0
	m.StepsLeft = b - 1
	d4 = Fn10876(m, E, aA, bh)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto ba
	}
	ag = d4
	goto a8
a9:
	if ag == 0 {
		ah = F
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if bi == 0 {
		ah = F
		goto l
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if d7&15 == 7 {
		ah = F
		goto l
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = int32(uint32(d8)>>20) & 1
l:
	aC = ah
	goto k
R:
	if G == 0 {
		l = d
		H = G
		I = h
		goto d
	}
	if d != 1 {
		ai = d
		aF = G
		goto W
	}
	j = c
	goto a
T:
	j = c
	goto a
U:
	m.StepsLeft = b - 1
	em = Fn7442(m, c, d)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		n = d
		o = aD
		p = h
		q = 4
		goto b
	}
	aE = em
	goto V
X:
	m.StepsLeft = b - 1
	eq = Fn8670(m, c, ai)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		n = ai
		o = aF
		p = h
		q = 5
		goto b
	}
	aG = eq
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	goto aa
ab:
	bj = 1
	m.StepsLeft = b - 1
	ev = Fn10885(m, c, 43, bj, u)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == bj {
		n = l
		o = H
		p = I
		q = 6
		goto b
	}
	bk = ev
	goto ac
ad:
	m.G0 = u + 16
	m.StepsLeft = b
	return j
}
func Fn4609(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bl, bm, bn, bo, bp, q, bq, br, bs, bt, bu, d, aC, aa, aD int32
	var B, bv, bw, bx, by, bz, bA, bB, h, bC, bD, aE, bE, C, c, bF int32
	var D, bG, aF, r, bH, bI, bJ, bK, bL, E, bM, bN, bO, bP, F, aG int32
	var aH, aI, bQ, bR, bS, bT, bU, bV, bW, aJ, bX, bY, ab, aK, aL, aM int32
	var aN, aO, bZ, G, b0, aP, H, aQ, I, b1, aR, b2, aS, aT, aU, aV int32
	var aW, b3, ac, ad, b4, aX, ae, b5, b6, b7, b8, b9, ca, cb, cc, J int32
	var cd, ce, cf, cg, aY, ch, aZ, K, L, ci, N, a0, O, P, af, cj int32
	var ck, a1, cl, ag, cm, a2, a3, a4, a5, ah, e, Q, cn, co, f, cp int32
	var a6, cq, cr, ai, cs, a7, ct, s, cu, a8, cv, cw, cx, aj, cy, a9 int32
	var cz, ba, cA, ak, R, cB, bb, al, bc, S, cC, cD, T, am, an, ao int32
	var cE, cF, cG, U, bd, t, u, cH, cI, cJ, v, cK, cL, cM, ap, cN int32
	var aq, cO, V, cP, cQ, cR, cS, cT, w, cU, cV, cW, cX, cY, x, i int32
	var be, bf, ar, cZ, c0, c1, c2, c3, c4, c5, W, c6, c7, bg, c8, c9 int32
	var as, g, da, X, db, bh, dc, dd, Y, de, df, Z, dg, dh, bi, di int32
	var at, dj, dk, dl, au, av, aw, dm, bj, dn, do, dp, ax, ay, az, aA int32
	var aB, dq, dr, ds, dt, du, dv, y, dw, dx, dy, dz, dA, bk, z, dB int32
	var j, k, l, n, o, dC, dD, dE, dF, dG, dH, A, dI, dJ, dK int32
	_ = dn
	p = 0
	bl = m.G1
	if bl == 2 {
		goto l
	}
	d = l0
	aC = p
	aa = p
	aD = p
	B = p
m:
	bv = m.G1
	if bv == 2 {
		goto n
	}
	h = p
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	C = aC
	c = aD
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	D = C
s:
	bG = m.G1
	aF = 0
	if base.B2i32(bG == aF)|base.B2i32(h == aF) != 0 {
		goto t
	}
u:
	aY = D
v:
	ch = m.G1
	if ch == 0 {
		goto w
	}
	K = aY
	L = aa
x:
	ci = m.G1
	if ci == 0 {
		goto y
	}
	O = K
	P = L
	af = B
z:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	ag = P
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	a4 = O
	a5 = ag
D:
	ah = a4
	e = a5
	Q = af
d:
	cn = m.G1
	if cn == 0 {
		goto E
	}
	s = ah
F:
	cu = m.G1
	if s != 0 {
		goto G
	}
	a8 = 1
H:
	if a8 != 0 {
		goto I
	}
	a9 = s
J:
	cz = m.G1
	if cz == 0 {
		goto K
	}
	ak = a9
	R = Q
L:
	cB = m.G1
	if cB == 0 {
		goto M
	}
	T = d
	am = ak
	an = e
	ao = R
N:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
P:
	cG = m.G1
	if cG == 0 {
		goto Q
	}
	U = T
	bd = am
	t = an
	u = ao
R:
	cH = m.G1
	if cH == 0 {
		goto S
	}
	v = bd
T:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
	ap = t
V:
	cN = m.G1
	if cN == 0 {
		goto W
	}
	aq = U
X:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 5) != 0 {
		goto Y
	}
Z:
	dA = m.G1
	if dA != 0 {
		goto aa
	}
	bk = 0
ab:
	z = bk
b:
	dB = m.G1
	if dB == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	br = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = bq
	aC = bu
	aa = bt
	aD = br
	B = bs
	goto m
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = o
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 20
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
	h = bB
	goto o
p:
	bD = m.G0
	aE = bD - 32
	m.G0 = aE
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	C = bE
	c = aE
	goto q
r:
	if C != 0 {
		aY = C
		goto v
	}
	D = c + 24
	goto s
t:
	r = 0
	bH = m.G1
	if bH == 2 {
		goto ad
	}
	F = D
	aG = r
	aH = r
	aI = r
ae:
	bQ = m.G1
	if bQ == 2 {
		goto af
	}
	aJ = r
ag:
	bX = m.G1
	if bX == 0 {
		goto ah
	}
	aP = r
	H = aG
	aQ = aH
	I = aI
ai:
	b1 = m.G1
	if b1 == 0 {
		goto aj
	}
	ad = aQ
ak:
	b4 = m.G1
	aX = 0
	if base.B2i32(b4 == aX)|base.B2i32(aJ == aX) != 0 {
		goto al
	}
e:
	b6 = m.G1
	if b6 == 0 {
		goto am
	}
f:
	cg = m.G1
	if cg == 1 {
		j = d
		k = D
		l = aa
		n = B
		o = 0
		goto a
	}
	goto u
ad:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 16
	bL = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(E)))
	bN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = bM
	aG = bP
	aH = bN
	aI = bO
	goto ae
an:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ae
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(J))) = F
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = H
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	goto f
af:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aJ = bW
	goto ag
ah:
	bY = m.G0
	ab = bY - 16
	m.G0 = ab
	aK = *(*int32)(unsafe.Add(a, _consts[48]))
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	if aL != 0 {
		G = aL
		goto g
	}
	m.StepsLeft = b - 1
	aM = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aM
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	if aO == aN {
		G = aN
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	G = bZ
g:
	b0 = *(*int32)(unsafe.Add(a, uint32(aK+44)))
	aP = base.B2i32(G != b0)
	H = ab
	aQ = G
	I = aK
	goto ai
aj:
	if aP == 0 {
		goto ao
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	if aT != 0 {
		ac = aT
		goto h
	}
	m.StepsLeft = b - 1
	aU = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aU
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	if aW == aV {
		ac = aV
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	ac = b3
h:
	ad = ac
	goto ak
ao:
	aR = I + 48
	b2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	goto e
al:
	ae = 0
	m.StepsLeft = b - 1
	Fn11488(m, ad, I, ae, ae, F)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto an
	}
	goto e
am:
	m.G0 = H + 16
	goto f
w:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aZ
	K = base.B2i32(d == aZ)
	L = -1
	goto x
y:
	if K != 0 {
		ah = K
		e = L
		Q = B
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[52]))
	a0 = base.B2i32(N == 0)
	if N == 0 {
		ah = N
		e = L
		Q = a0
		goto d
	}
	O = N
	P = c + 28
	af = a0
	goto z
A:
	m.StepsLeft = b - 1
	ck = Fn9434(m, O, d, P)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cl = m.G1
	if cl == a1 {
		j = d
		k = O
		l = P
		n = af
		o = a1
		goto a
	}
	ag = ck
	goto B
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ag != 0 {
		goto ap
	}
	a3 = -1
aq:
	a4 = a2
	a5 = a3
	goto D
ap:
	a3 = a2
	goto aq
E:
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	if co == 0 {
		goto ar
	}
as:
	s = base.B2i32(0 <= e)
	goto F
ar:
	f = *(*int32)(unsafe.Add(a, _consts[48]))
	cp = *(*int32)(unsafe.Add(a, uint32(f+184)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if cp != a6 {
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f+188)))
	cr = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if cq != cr {
		goto i
	}
	m.StepsLeft = b - 1
	Fn10103(m, f, a6)
	a = m.M
	b = m.StepsLeft
i:
	ai = f + 48
	cs = *(*int32)(unsafe.Add(a, uint32(ai)))
	a7 = cs - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7
	*(*int32)(unsafe.Add(a, uint32(c+24))) = a7
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ct == 0 {
		goto at
	}
au:
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 0
	m.StepsLeft = b - 1
	Fn10085(m, f+40)
	a = m.M
	b = m.StepsLeft
	goto au
G:
	a8 = cu
	goto H
I:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 2) != 0 {
		goto av
	}
	aj = s
aw:
	cy = m.G1
	if cy == 0 {
		z = aj
		goto b
	}
	a9 = aj
	goto J
av:
	m.StepsLeft = b - 1
	cw = Fn4611(m, d)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		j = d
		k = s
		l = e
		n = Q
		o = 2
		goto a
	}
	aj = cw
	goto aw
K:
	ba = e & 16777215
	cA = *(*int32)(unsafe.Add(a, _consts[49]))
	ak = ba
	R = base.B2i32(cA <= ba)
	goto L
M:
	if R == 0 {
		goto ax
	}
	bc = R
ay:
	S = 2147483647
	cC = base.B2i32(e == S)
	if e == S {
		z = S
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	cD = *(*int32)(unsafe.Add(a, _consts[6]))
	T = cD
	am = S
	an = cC
	ao = bc
	goto N
ax:
	bb = ak << 4
	al = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[50])))
	if al != 0 {
		U = d
		bd = bb + 28499124
		t = e
		u = al
		goto R
	}
	bc = al
	goto ay
O:
	m.StepsLeft = b - 1
	Fn5083(m, T, 25290114, c)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		j = T
		k = am
		l = an
		n = ao
		o = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cI = *(*int32)(unsafe.Add(a, uint32(u+68)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI&16777215<<4)+uint32(_consts[51])))
	if cJ == 0 {
		v = t
		goto T
	}
	z = t
	goto b
U:
	m.StepsLeft = b - 1
	cL = Fn4607(m, u)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		j = U
		k = v
		l = t
		n = u
		o = 4
		goto a
	}
	ap = cL
	goto V
W:
	if 0 <= ap {
		z = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	aq = c + 16
	goto X
Y:
	V = 0
	cP = m.G1
	if cP == 2 {
		goto az
	}
	x = 25293728
	i = aq
	be = V
	bf = V
	ar = V
aA:
	cZ = m.G1
	if cZ == 2 {
		goto aB
	}
	W = V
aC:
	c6 = m.G1
	if c6 == 0 {
		goto aD
	}
	as = be
	g = bf
aE:
	da = m.G1
	if da == 0 {
		goto aF
	}
	X = as
aG:
	db = m.G1
	bh = 0
	if base.B2i32(db == bh)|base.B2i32(W == bh) != 0 {
		goto aH
	}
	Y = X
aI:
	de = m.G1
	if de == 0 {
		goto aJ
	}
	Z = ar
aK:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(W == 1) != 0 {
		goto aL
	}
	at = i
aM:
	dj = m.G1
	if dj == 0 {
		goto aN
	}
	au = x
	av = at
	aw = Y
aO:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(W == 2) != 0 {
		goto aP
	}
j:
	dp = m.G1
	if dp == 0 {
		goto aQ
	}
k:
	dz = m.G1
	if dz == 1 {
		j = aq
		k = v
		l = ap
		n = u
		o = 5
		goto a
	}
	goto Z
az:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 20
	cT = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = cU
	i = cY
	be = cV
	bf = cW
	ar = cX
	goto aA
c:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aB
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aA
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 20
	goto k
aB:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	W = c5
	goto aC
aD:
	c7 = m.G0
	bg = c7 - 16
	m.G0 = bg
	m.StepsLeft = b - 1
	c8 = Fn11027(m)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	as = base.B2i32(c9 == 2)
	g = bg
	goto aE
aF:
	if as != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	X = g + 8
	goto aG
aH:
	m.StepsLeft = b - 1
	dc = Fn11149(m, X)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		ax = x
		ay = i
		az = X
		aA = ar
		aB = 0
		goto c
	}
	Y = dc
	goto aI
aJ:
	df = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = df
	goto aK
aL:
	m.StepsLeft = b - 1
	dh = Fn5091(m, 0, Y, Z, x, i)
	a = m.M
	b = m.StepsLeft
	bi = 1
	di = m.G1
	if di == bi {
		ax = x
		ay = i
		az = Y
		aA = Z
		aB = bi
		goto c
	}
	at = dh
	goto aM
aN:
	dk = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = at
	dl = *(*int32)(unsafe.Add(a, _consts[54]))
	au = dk
	av = dl
	aw = g + 12
	goto aO
aP:
	bj = 1
	m.StepsLeft = b - 1
	dn = Fn11004(m, au, av, bj, aw)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == bj {
		ax = au
		ay = av
		az = aw
		aA = Z
		aB = 2
		goto c
	}
	goto j
aQ:
	m.G0 = g + 16
	goto k
aa:
	bk = v
	goto ab
ac:
	m.G0 = c + 32
	m.StepsLeft = b
	return z
}
func Fn4779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, aU, aV, aW, aX, aY, r, aZ, a0, a1, a2, a3, a4, al, e, x int32
	var y, am, V, a5, a6, a7, a8, a9, ba, bb, g, bc, bd, an, D, h int32
	var be, bf, bg, ao, W, bh, bi, bj, bk, bl, E, bm, bn, bo, bp, i int32
	var F, ap, X, bq, br, bs, bt, bu, bv, bw, Y, bx, by, G, bz, aq int32
	var bA, bB, f, bC, Z, bD, bE, ar, bF, bG, as, bH, at, au, av, bI int32
	var bJ, bK, bL, bM, bN, H, bO, bP, bQ, aa, bR, aw, c, bS, ax, ay int32
	var I, s, J, bT, az, ab, bU, aA, bV, bW, aB, bX, aC, d, t, bY int32
	var aD, aE, aF, j, ac, bZ, b0, b1, K, b2, b3, L, z, b4, b5, b6 int32
	var b7, b8, b9, N, ca, cb, cc, cd, O, ad, ae, af, ce, cf, cg, ch int32
	var ci, cj, ck, cl, aG, aH, cm, cn, aI, co, cp, cq, cr, cs, ct, cu int32
	var P, cv, cw, cx, aJ, cy, k, cz, aK, ag, cA, cB, cC, A, B, u int32
	var C, cD, aL, Q, R, cE, aM, aN, cF, cG, cH, cI, cJ, S, cK, cL int32
	var cM, cN, T, ah, ai, aO, cO, cP, cQ, cR, cS, cT, cU, aP, cV, cW int32
	var aQ, aj, cX, aR, cY, cZ, aS, c0, c1, c2, c3, c4, c5, c6, U, c7 int32
	var c8, c9, aT, da, v, db, dc, dd, de, l, n, o, p, q, df, dg int32
	var dh, di, dj, dk, w, dl, dm, dn int32
	ak = 0
	aU = m.G1
	if aU == 2 {
		goto j
	}
	al = l0
	e = l1
	x = l2
	y = l3
	am = l4
	V = ak
k:
	a5 = m.G1
	if a5 == 2 {
		goto l
	}
	g = ak
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	D = al
	h = am
o:
	be = m.G1
	if be == 0 {
		goto p
	}
q:
	bg = m.G1
	ao = 0
	if base.B2i32(bg == ao)|base.B2i32(g == ao) != 0 {
		goto r
	}
	aw = D
s:
	c = aw
f:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	I = x
	s = y
	J = V
u:
	bT = m.G1
	if bT == 0 {
		goto v
	}
	ab = I
w:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
y:
	bW = m.G1
	if bW == 0 {
		goto a
	}
	aB = ab
z:
	bX = m.G1
	if bX == 0 {
		goto A
	}
	d = aB
	t = J
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	j = s
	ac = t
D:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	K = c
F:
	b2 = m.G1
	if b2 == 0 {
		goto G
	}
	L = d
	z = ac
H:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	k = K
J:
	cz = m.G1
	if cz == 0 {
		goto K
	}
	ag = L
L:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	cC = m.G1
	if cC == 0 {
		goto a
	}
	A = k
	B = ag
	u = j
	C = z
c:
	cD = m.G1
	if cD == 0 {
		goto O
	}
	Q = A
	R = B
P:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
	v = Q
R:
	db = m.G1
	if db == 0 {
		goto S
	}
T:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(g == 6) != 0 {
		goto U
	}
a:
	de = m.G1
	if de == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 24
	aY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	al = aZ
	e = a4
	x = a0
	y = a1
	am = a2
	V = a3
	goto k
b:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = q
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 24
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
	g = bb
	goto m
n:
	bd = m.G0
	an = bd - 16
	m.G0 = an
	D = 2
	h = an
	goto o
p:
	switch x {
	case 0:
		c = D
		goto f
	case 1:
		goto W
	default:
	}
	goto q
W:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	c = bf
	goto f
r:
	W = 0
	bh = m.G1
	if bh == 2 {
		goto X
	}
	i = x
	F = y
	ap = W
	X = W
Y:
	bq = m.G1
	if bq == 2 {
		goto Z
	}
	Y = W
aa:
	bx = m.G1
	if bx == 0 {
		goto ab
	}
	G = ap
ac:
	bz = m.G1
	aq = 0
	if base.B2i32(bz == aq)|base.B2i32(Y == aq) != 0 {
		goto ad
	}
	f = G
ae:
	bC = m.G1
	if bC != 0 {
		goto af
	}
	Z = base.B2i32(i <= 0)
ag:
	bD = m.G1
	if bD == 0 {
		goto ah
	}
ai:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(Y == 1) != 0 {
		goto aj
	}
ak:
	bG = m.G1
	if bG == 0 {
		goto al
	}
d:
	bH = m.G1
	if bH == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bR = m.G1
	if bR == 1 {
		l = D
		n = x
		o = y
		p = V
		q = 0
		goto b
	}
	aw = aa
	goto s
X:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	bn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = bm
	F = bp
	ap = bn
	X = bo
	goto Y
g:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = av
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = au
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	aa = 0
	goto e
Z:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	Y = bw
	goto aa
ab:
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	G = by
	goto ac
ad:
	m.StepsLeft = b - 1
	bA = Fn4011(m, G, i)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		at = G
		au = X
		av = 0
		goto g
	}
	f = bA
	goto ae
af:
	Z = X
	goto ag
ah:
	if Z != 0 {
		goto d
	}
	if F == 0 {
		goto d
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4015(m, f, 0, i, F, f)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bF = m.G1
	if bF == ar {
		at = f
		au = Z
		av = ar
		goto g
	}
	goto ak
al:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if as&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f+12))) = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as&-4161537 | i<<15
	aa = f
	goto e
am:
	aa = f
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	ax = e + 4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	I = ax
	s = ay
	J = base.B2i32(ay != 10)
	goto u
v:
	if J != 0 {
		aB = I
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	if c == 0 {
		goto a
	}
	az = c & 3
	if az != 0 {
		goto a
	}
	ab = az
	goto w
x:
	m.StepsLeft = b - 1
	Fn5653(m, e, c)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bV = m.G1
	if bV == aA {
		l = c
		n = ab
		o = s
		p = J
		q = aA
		goto b
	}
	goto y
A:
	aC = *(*int32)(unsafe.Add(a, uint32(e+12)))
	d = aC
	t = base.B2i32(aC&255 == 14)
	goto B
C:
	if t == 0 {
		goto an
	}
	aF = t
ao:
	j = e + 4
	ac = aF
	goto D
an:
	if d == 0 {
		A = c
		B = d
		u = s
		C = t
		goto c
	}
	if d&3 != 0 {
		A = c
		B = d
		u = s
		C = t
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = base.B2i32(aD&31 != 20)
	if aD&31 != 20 {
		A = c
		B = d
		u = s
		C = aE
		goto c
	}
	aF = aE
	goto ao
E:
	m.StepsLeft = b - 1
	b0 = Fn9987(m, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		l = c
		n = d
		o = j
		p = ac
		q = 2
		goto b
	}
	K = b0
	goto F
G:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	L = b3
	z = h + 12
	goto H
I:
	b5 = m.G1
	if b5 == 2 {
		goto ap
	}
	O = L
	ad = K
	ae = 1
	af = z
aq:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto ar
	}
	aG = 0
as:
	if base.B2i32(ce == 0)|base.B2i32(aG == 0) != 0 {
		goto at
	}
	aI = O
au:
	co = m.G1
	if co == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cy = m.G1
	if cy == 1 {
		l = K
		n = L
		o = j
		p = z
		q = 3
		goto b
	}
	k = aJ
	goto J
ap:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	cb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = ca
	ad = cb
	ae = cc
	af = cd
	goto aq
aw:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aH
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = af
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	aJ = 0
	goto h
ar:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aG = cl
	goto as
at:
	aH = 0
	m.StepsLeft = b - 1
	cm = Fn10918(m, O, ad, ae, af, aH)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto aw
	}
	aI = cm
	goto au
av:
	aJ = aI
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k == 0 {
		goto a
	}
	aK = k & 3
	if aK != 0 {
		goto a
	}
	ag = aK
	goto L
M:
	m.StepsLeft = b - 1
	Fn5653(m, e, k)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		l = k
		n = ag
		o = j
		p = z
		q = 4
		goto b
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	aL = 4
	Q = h + aL
	R = e + aL
	goto P
Q:
	aM = 2
	aN = 0
	cF = m.G1
	if cF == aM {
		goto ax
	}
	T = aM
	ah = Q
	ai = u
	aO = aN
ay:
	cO = m.G1
	if cO == 2 {
		goto az
	}
	aP = aN
aA:
	cV = m.G1
	if cV == 0 {
		goto aB
	}
	aj = aO
aC:
	cX = m.G1
	aR = 0
	if base.B2i32(cX == aR)|base.B2i32(aP == aR) != 0 {
		goto aD
	}
	aS = T
aE:
	c0 = m.G1
	if c0 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	da = m.G1
	if da == 1 {
		l = Q
		n = R
		o = u
		p = C
		q = 5
		goto b
	}
	v = aT
	goto R
ax:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 16
	cJ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	cL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = cK
	ah = cL
	ai = cM
	aO = cN
	goto ay
aG:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aj
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	aT = 0
	goto i
az:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aP = cU
	goto aA
aB:
	m.StepsLeft = b - 1
	cW = Fn5294(m)
	a = m.M
	b = m.StepsLeft
	if cW != 0 {
		goto aH
	}
	aQ = 1
aI:
	aj = aQ
	goto aC
aH:
	aQ = 4
	goto aI
aD:
	m.StepsLeft = b - 1
	cY = Fn11082(m, T, ah, ai, aj)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aG
	}
	aS = cY
	goto aE
aF:
	aT = aS
	goto i
S:
	*(*int32)(unsafe.Add(a, uint32(R))) = v
	if v == 0 {
		goto a
	}
	if v&3 != 0 {
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn5653(m, e, v)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		l = v
		n = R
		o = u
		p = C
		q = 6
		goto b
	}
	goto a
V:
	m.G0 = h + 16
	m.StepsLeft = b
	return 2
}
func Fn4799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, a4, a5, a6, a7, x, a8, a9, ba, bb, aw, i, p, q, bc, bd int32
	var be, bf, bg, bh, bi, n, bj, ax, Q, bk, R, ay, S, az, bl, y int32
	var bm, T, bn, bo, aA, bp, aB, bq, aC, o, z, br, bs, bt, aD, U int32
	var bu, bv, bw, bx, by, A, bz, bA, bB, bC, j, B, aE, V, bD, bE int32
	var bF, bG, bH, bI, bJ, W, bK, bL, C, bM, aF, bN, bO, h, bP, X int32
	var bQ, bR, aG, bS, bT, aH, bU, aI, aJ, aK, bV, bW, bX, bY, bZ, b0 int32
	var D, b1, b2, b3, Y, b4, aL, d, b5, aM, c, Z, b6, b7, E, b8 int32
	var aN, b9, r, ca, k, cb, cc, aO, cd, ce, aa, ab, cf, cg, aP, ch int32
	var ac, ci, g, aQ, cj, ck, aR, aS, cl, cm, ad, ae, cn, af, co, cp int32
	var cq, cr, cs, F, ct, cu, cv, cw, s, G, ag, ah, cx, cy, cz, cA int32
	var cB, cC, cD, H, cE, aT, cF, cG, l, cH, I, cI, aU, aV, ai, cJ int32
	var cK, aW, cL, aj, cM, ak, cN, cO, cP, al, am, an, ao, cQ, cR, cS int32
	var cT, cU, cV, J, cW, cX, cY, ap, cZ, aq, c0, e, f, c1, c2, c3 int32
	var c4, c5, c6, K, c7, c8, c9, da, L, ar, as, at, db, dc, dd, de int32
	var df, dg, dh, di, aX, aY, dj, dk, aZ, dl, dm, dn, do, dp, dq, dr int32
	var N, ds, dt, du, a0, dv, O, dw, dx, au, dy, dz, dA, a1, av, dB int32
	var a2, dC, dD, t, u, v, w, dE, dF, dG, dH, dI, dJ, P, dK, dL int32
	var dM int32
	a3 = m.G1
	if a3 == 2 {
		goto o
	}
	aw = l0
	i = l1
	p = l2
	q = l3
p:
	bc = m.G1
	if bc == 2 {
		goto q
	}
	n = 0
r:
	bj = m.G1
	if bj == 0 {
		goto s
	}
	o = aw
	z = i
t:
	br = m.G1
	if br == 0 {
		goto u
	}
v:
	bt = m.G1
	aD = 0
	if base.B2i32(bt == aD)|base.B2i32(n == aD) != 0 {
		goto w
	}
	aL = z
x:
	d = aL
h:
	b5 = m.G1
	if b5 == 0 {
		goto y
	}
	c = p
	Z = q
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	E = Z
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	r = E
D:
	ca = m.G1
	if ca == 0 {
		goto E
	}
	ab = r
F:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(n == 1) != 0 {
		goto G
	}
	ac = c
H:
	ci = m.G1
	if ci == 0 {
		av = ac
		goto i
	}
	g = ac
	aQ = ab
I:
	cj = m.G1
	if cj == 0 {
		goto J
	}
	ae = aQ
K:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(n == 2) != 0 {
		goto L
	}
	aq = g
M:
	c0 = m.G1
	if c0 == 0 {
		av = aq
		goto i
	}
	e = aq
	f = ae
a:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(n == 3) != 0 {
		goto N
	}
	O = e
O:
	dw = m.G1
	if dw == 0 {
		goto P
	}
	au = f
Q:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(n == 4) != 0 {
		goto R
	}
	a1 = O
S:
	av = a1
i:
	dB = m.G1
	a2 = 0
	if base.B2i32(dB == a2)&base.B2i32(av <= a2) != 0 {
		goto c
	}
j:
	dC = m.G1
	if dC == 0 {
		goto T
	}
c:
	dD = m.G1
	if dD == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aw = a8
	i = a9
	p = ba
	q = bb
	goto p
b:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = w
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = v
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	m.StepsLeft = b
	return 0
q:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	n = bi
	goto r
s:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if ax&2048 != 0 {
		goto V
	}
	Q = 0
	bk = m.G0
	R = bk - 16
	m.G0 = R
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if ay == Q {
		goto W
	}
	y = ay
X:
	if y != 0 {
		goto Y
	}
Z:
	T = y
k:
	m.StepsLeft = b - 1
	bn = Fn5629(m, T)
	a = m.M
	b = m.StepsLeft
	aA = bn
aa:
	m.StepsLeft = b - 1
	Fn5754(m, aA, i)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + 16
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = bp
ab:
	if aB&8192 != 0 {
		goto ac
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aC = bq
ad:
	o = aC
	z = 2
	goto t
V:
	aB = ax
	goto ab
ae:
	bo = *(*int32)(unsafe.Add(a, uint32(y+328)))
	aA = bo
	goto aa
W:
	m.StepsLeft = b - 1
	S = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	if S == 0 {
		T = Q
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if az == 0 {
		T = Q
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(az+12)))
	y = bl
	goto X
Y:
	bm = *(*int32)(unsafe.Add(a, _consts[55]))
	if bm == 0 {
		goto ae
	}
	goto Z
ac:
	aC = i + 12
	goto ad
u:
	switch p {
	case 0:
		d = z
		goto h
	case 1:
		goto af
	default:
	}
	goto v
af:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	d = bs
	goto h
w:
	U = 0
	bu = m.G1
	if bu == 2 {
		goto ag
	}
	j = p
	B = q
	aE = U
	V = U
ah:
	bD = m.G1
	if bD == 2 {
		goto ai
	}
	W = U
aj:
	bK = m.G1
	if bK == 0 {
		goto ak
	}
	C = aE
al:
	bM = m.G1
	aF = 0
	if base.B2i32(bM == aF)|base.B2i32(W == aF) != 0 {
		goto am
	}
	h = C
an:
	bP = m.G1
	if bP != 0 {
		goto ao
	}
	X = base.B2i32(j <= 0)
ap:
	bQ = m.G1
	if bQ == 0 {
		goto aq
	}
ar:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(W == 1) != 0 {
		goto as
	}
at:
	bT = m.G1
	if bT == 0 {
		goto au
	}
d:
	bU = m.G1
	if bU == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b4 = m.G1
	if b4 == 1 {
		t = z
		u = p
		v = q
		w = 0
		goto b
	}
	aL = Y
	goto x
ag:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 16
	by = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = bz
	B = bC
	aE = bA
	V = bB
	goto ah
l:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aK
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aJ
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	Y = 0
	goto e
ai:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	W = bJ
	goto aj
ak:
	bL = *(*int32)(unsafe.Add(a, _consts[5]))
	C = bL
	goto al
am:
	m.StepsLeft = b - 1
	bN = Fn4011(m, C, j)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		aI = C
		aJ = V
		aK = 0
		goto l
	}
	h = bN
	goto an
ao:
	X = V
	goto ap
aq:
	if X != 0 {
		goto d
	}
	if B == 0 {
		goto d
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4015(m, h, 0, j, B, h)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bS = m.G1
	if bS == aG {
		aI = h
		aJ = X
		aK = aG
		goto l
	}
	goto at
au:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if aH&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(h+12))) = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aH&-4161537 | j<<15
	Y = h
	goto e
av:
	Y = h
	goto e
y:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	c = aM
	Z = base.B2i32(aM == 10)
	goto z
A:
	if Z != 0 {
		goto j
	}
	if d&c&1 == 0 {
		goto m
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if b7&1 != 0 {
		goto m
	}
	if c < d {
		goto j
	}
	goto c
m:
	E = base.B2i32(d == 0)
	goto B
C:
	if E != 0 {
		e = c
		f = E
		goto a
	}
	aN = d & 3
	if aN != 0 {
		e = c
		f = aN
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	r = b9&31 - 4
	goto D
E:
	switch r {
	case 0:
		g = c
		aQ = r
		goto I
	case 1:
	default:
		e = c
		f = r
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cb = *(*int32)(unsafe.Add(a, _consts[3]))
	if k != cb {
		e = c
		f = k
		goto a
	}
	if c == 0 {
		e = c
		f = k
		goto a
	}
	if c&3 != 0 {
		e = c
		f = k
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if cc&31 != 5 {
		e = c
		f = k
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cd = base.B2i32(aO != k)
	if aO != k {
		e = c
		f = cd
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	aa = ce & 4
	if aa != 0 {
		e = c
		f = aa
		goto a
	}
	ab = aa
	goto F
G:
	m.StepsLeft = b - 1
	cg = Fn9668(m, d, c)
	a = m.M
	b = m.StepsLeft
	aP = 1
	ch = m.G1
	if ch == aP {
		t = d
		u = c
		v = ab
		w = aP
		goto b
	}
	ac = cg
	goto H
J:
	ck = base.B2i32(g == 0)
	if g == 0 {
		e = g
		f = ck
		goto a
	}
	aR = g & 3
	if aR != 0 {
		e = g
		f = aR
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	cl = base.B2i32(aS&31 != 4)
	if aS&31 != 4 {
		e = g
		f = cl
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	ad = cm & 2
	if ad != 0 {
		e = g
		f = ad
		goto a
	}
	ae = ad
	goto K
L:
	af = 0
	co = m.G1
	if co == 2 {
		goto aw
	}
	s = d
	G = g
	ag = af
	ah = af
ax:
	cx = m.G1
	if cx == 2 {
		goto ay
	}
	H = af
az:
	cE = m.G1
	aT = 0
	if base.B2i32(cE == aT)|base.B2i32(H == aT) != 0 {
		goto aA
	}
	l = ag
aB:
	cH = m.G1
	if cH != 0 {
		goto aC
	}
	I = base.B2i32(l == 2)
aD:
	cI = m.G1
	if cI == 0 {
		goto aE
	}
	ai = s
aF:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(H == 1) != 0 {
		goto aG
	}
	aj = ai
aH:
	cM = m.G1
	if cM == 0 {
		goto aI
	}
	ak = aj
aJ:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(H == 2) != 0 {
		goto aK
	}
aL:
	cP = m.G1
	if cP == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cZ = m.G1
	if cZ == 1 {
		t = d
		u = g
		v = ae
		w = 2
		goto b
	}
	aq = ap
	goto M
aw:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(F)))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	s = ct
	G = cw
	ag = cu
	ah = cv
	goto ax
g:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = ao
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(J))) = al
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = an
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	ap = 0
	goto f
ay:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	H = cD
	goto az
aA:
	m.StepsLeft = b - 1
	cF = Fn7453(m, s, G)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		al = s
		am = ag
		an = ah
		ao = 0
		goto g
	}
	l = cF
	goto aB
aC:
	I = ah
	goto aD
aE:
	if I != 0 {
		ak = s
		goto aJ
	}
	aU = 0
	aV = base.B2i32(l&1 == aU)
	if aV != aU {
		ai = aV
		goto aF
	}
	ap = l >> 1
	goto f
aG:
	m.StepsLeft = b - 1
	cK = Fn7454(m, l)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cL = m.G1
	if cL == aW {
		al = ai
		am = l
		an = I
		ao = aW
		goto g
	}
	aj = cK
	goto aH
aI:
	ap = aj
	goto f
aK:
	m.StepsLeft = b - 1
	Fn4503(m, ak, G, 25240266)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		al = ak
		am = l
		an = I
		ao = 2
		goto g
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	c2 = m.G1
	if c2 == 2 {
		goto aN
	}
	L = d
	ar = 135
	as = 1
	at = o
aO:
	db = m.G1
	dc = m.G1
	if dc == 2 {
		goto aP
	}
	aX = 0
aQ:
	if base.B2i32(db == 0)|base.B2i32(aX == 0) != 0 {
		goto aR
	}
	aZ = L
aS:
	dl = m.G1
	if dl == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dv = m.G1
	if dv == 1 {
		t = d
		u = e
		v = f
		w = 3
		goto b
	}
	O = a0
	goto O
aN:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 16
	c6 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(K)))
	c8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	da = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = c7
	ar = c8
	as = c9
	at = da
	goto aO
aU:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = 0
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = at
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 16
	a0 = 0
	goto n
aP:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aX = di
	goto aQ
aR:
	aY = 1
	m.StepsLeft = b - 1
	dj = Fn10918(m, L, ar, as, at, aY)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == aY {
		goto aU
	}
	aZ = dj
	goto aS
aT:
	a0 = aZ
	goto n
P:
	dx = *(*int32)(unsafe.Add(a, uint32(o)))
	au = dx
	goto Q
R:
	m.StepsLeft = b - 1
	dz = Fn4236(m, O, d, au)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		t = d
		u = O
		v = au
		w = 4
		goto b
	}
	a1 = dz
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	goto c
U:
	m.StepsLeft = b
	return 2
}
func Fn4986(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a0, a1, a2, a3, a4, f, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var c, aF, t, g, u, h, v, l, j, be, bf, bg, bh, bi, bj, bk int32
	var w, bl, p, bm, bn, aG, aH, C, at, n, bo, x, aI, au, av, aw int32
	var bp, aJ, bq, br, aK, y, bs, aL, bt, ax, z, q, bu, ay, aM, aN int32
	var D, E, r, F, bv, s, aO, k, az, d, o, aP, bw, G, bx, by int32
	var aQ, bz, bA, H, I, bB, aA, bC, bD, bE, bF, bG, J, bH, bI, bJ int32
	var bK, aB, aC, aD, aE, bL, bM, bN, bO, bP, bQ, bR, bS, aR, aS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, K, b2, b3, b4, aT, b5, b6, A int32
	var aU, aV, aW, aX, aY, aZ, L, N, O, P, Q, R, b7, S, T, U int32
	var V, W, X, Y, Z, b8, b9, aa, ca, cb, cc, B, ab, ac, ad, ae int32
	var af, ag, ah, ai, cd, ce, cf, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, cg, ch, ci, cj, ck, cl, i, cm, cn, co int32
	_ = bT
	e = 0
	a0 = m.G1
	if a0 == 2 {
		goto f
	}
	c = l0
	aF = e
	t = e
	g = e
	u = e
	h = e
	v = e
	l = e
	j = e
g:
	be = m.G1
	if be == 2 {
		goto h
	}
	w = e
i:
	bl = m.G1
	if bl != 0 {
		goto j
	}
	p = base.B2i32(c == 0)
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	C = p
	at = t
	n = u
m:
	bo = m.G1
	if bo == 0 {
		goto n
	}
	av = at
	aw = v
o:
	bp = m.G1
	aJ = 0
	if base.B2i32(bp == aJ)|base.B2i32(w == aJ) != 0 {
		goto p
	}
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	aK = av
	y = aw
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	z = C
	q = aK
u:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	D = z
	E = q
	r = l
	F = j
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	s = g
	aO = n
	k = y
y:
	az = D
	d = E
	o = aO
	aP = h
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto A
	}
	H = az
	I = aP
B:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(w == 1) != 0 {
		goto C
	}
D:
	b6 = m.G1
	if b6 == 0 {
		goto E
	}
	aW = H
	aX = d
	aY = o
	aZ = I
F:
	L = aW
	N = aX
	O = s
	P = aY
	Q = aZ
	R = k
b:
	b7 = m.G1
	if b7 == 0 {
		goto G
	}
	S = L
	T = N
	U = O
	V = P
	W = Q
	X = R
	Y = r
	Z = F
d:
	b8 = m.G1
	if b8 == 0 {
		goto H
	}
	aa = c
I:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(w == 2) != 0 {
		goto J
	}
K:
	cc = m.G1
	if cc == 0 {
		goto L
	}
	B = aa
	ab = S
	ac = T
	ad = U
	ae = V
	af = W
	ag = X
	ah = Y
	ai = Z
c:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(w == 3) != 0 {
		goto M
	}
N:
	cf = m.G1
	if cf == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 36
	a4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+32))
	c = a5
	aF = a6
	t = a7
	g = bd
	u = a8
	h = a9
	v = ba
	l = bb
	j = bc
	goto g
a:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = as
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = am
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 36
	m.StepsLeft = b
	return 0
h:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	w = bk
	goto i
j:
	p = aF
	goto k
l:
	if p != 0 {
		B = c
		ab = p
		ac = t
		ad = g
		ae = u
		af = h
		ag = v
		ah = l
		ai = j
		goto c
	}
	if c&3 != 0 {
		B = c
		ab = p
		ac = t
		ad = g
		ae = u
		af = h
		ag = v
		ah = l
		ai = j
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if bn&31 != 12 {
		B = c
		ab = p
		ac = t
		ad = g
		ae = u
		af = h
		ag = v
		ah = l
		ai = j
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aH = aG & -2
	C = aH
	at = aH
	n = aG
	goto m
n:
	x = at
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = base.B2i32(x == 27752148)
	if x == 27752148 {
		aK = x
		y = aI
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if au != 0 {
		x = au
		goto P
	}
	av = au
	aw = aI
	goto o
p:
	m.StepsLeft = b - 1
	Fn5123(m, C, 27752148)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		aj = c
		ak = C
		al = av
		am = g
		an = n
		ao = h
		ap = aw
		aq = l
		ar = j
		as = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aL = c + 20
	if n&1 == 0 {
		goto Q
	}
	ax = aL
R:
	z = base.B2i32(ax == 0)
	q = ax
	goto u
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(aL)))
	ax = bt
	goto R
v:
	if z != 0 {
		S = z
		T = q
		U = g
		V = n
		W = h
		X = y
		Y = l
		Z = j
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if ay == 10 {
		S = z
		T = q
		U = g
		V = n
		W = h
		X = y
		Y = ay
		Z = j
		goto d
	}
	aM = q + 4
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	D = base.B2i32(aN < 0)
	E = aN
	r = ay
	F = aM
	goto w
x:
	if D != 0 {
		L = D
		N = E
		O = g
		P = n
		Q = h
		R = y
		goto b
	}
	s = r + 20
	aO = E << 2
	k = r + 12
	goto y
A:
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G&8192 == 0 {
		goto S
	}
	if uint32(int32(uint32(G)>>15)&127) <= uint32(d) {
		L = k
		N = d
		O = s
		P = o
		Q = G
		R = k
		goto b
	}
	aQ = k
T:
	bz = *(*int32)(unsafe.Add(a, _consts[57]))
	bA = *(*int32)(unsafe.Add(a, uint32(aQ+o)))
	H = bA
	I = bz
	goto B
S:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if bx <= d {
		L = az
		N = d
		O = s
		P = o
		Q = G
		R = k
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	aQ = by
	goto T
C:
	aA = 0
	bC = m.G1
	if bC == 2 {
		goto U
	}
	aB = H
	aC = I
	aD = aA
	aE = aA
V:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto W
	}
	aR = aA
X:
	if base.B2i32(bL == 0)|base.B2i32(aR == 0) != 0 {
		goto Y
	}
Z:
	bV = m.G1
	if bV == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = 1
	b5 = m.G1
	if b5 == aT {
		aj = c
		ak = H
		al = d
		am = s
		an = o
		ao = I
		ap = k
		aq = r
		ar = F
		as = aT
		goto a
	}
	goto D
U:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	bI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aB = bH
	aC = bI
	aD = bJ
	aE = bK
	goto V
aa:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aS
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aB
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aE
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	goto e
W:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aR = bS
	goto X
Y:
	aS = 0
	m.StepsLeft = b - 1
	bT = Fn10900(m, aB, aC, aD, aE, 10, aS)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aa
	}
	goto Z
E:
	A = d - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	aU = o - 4
	aV = base.B2i32(0 < d)
	if 0 < d {
		az = A
		d = A
		o = aU
		aP = aV
		goto z
	}
	aW = A
	aX = A
	aY = aU
	aZ = aV
	goto F
G:
	m.StepsLeft = b
	return c
H:
	b9 = *(*int32)(unsafe.Add(a, _consts[6]))
	aa = b9
	goto I
J:
	m.StepsLeft = b - 1
	Fn5083(m, aa, 25234943, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aj = aa
		ak = S
		al = T
		am = U
		an = V
		ao = W
		ap = X
		aq = Y
		ar = Z
		as = 2
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn5124(m, B, 25234975)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aj = B
		ak = ab
		al = ac
		am = ad
		an = ae
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cg, ch, ci, cj, ck, i, cl, cm, cn, co, cp, cq, cr, c, a4 int32
	var d, a5, a6, y, z, cs, ct, cu, cv, cw, cx, cy, h, cz, cA, a7 int32
	var a8, A, K, cB, a9, ar, cC, ba, bb, s, e, L, cD, cE, bc, bd int32
	var as, f, g, cF, N, at, au, cG, be, cH, cI, bf, cJ, bg, cK, av int32
	var B, aw, cL, bh, bi, C, cM, O, cN, cO, cP, cQ, cR, P, cS, cT int32
	var cU, cV, Q, bj, bk, bl, cW, cX, cY, cZ, c0, c1, c2, ax, c3, c4 int32
	var ay, R, S, az, c5, bm, c6, c7, T, c8, c9, bn, bo, da, db, bp int32
	var dc, bq, br, dd, bs, bt, de, df, dg, dh, di, dj, U, dk, dl, dm int32
	var bu, bv, dn, V, do, dp, W, dq, dr, ds, dt, du, D, dv, dw, dx int32
	var dy, dz, aA, X, bw, aB, bx, dA, dB, dC, dD, dE, dF, dG, aC, dH int32
	var by, aD, aE, aF, dI, bz, dJ, dK, t, dL, bA, dM, dN, bB, aG, dO int32
	var bC, dP, dQ, bD, bE, bF, dR, dS, dT, dU, dV, dW, E, dX, dY, dZ int32
	var bG, d0, aH, d1, Y, aI, d2, Z, d3, d4, d5, d6, d7, aa, d8, d9 int32
	var ea, eb, ab, bH, bI, bJ, ec, ed, ee, ef, eg, eh, ei, aJ, ej, ek int32
	var aK, ac, ad, aL, el, bK, em, en, ae, eo, ep, bL, bM, eq, er, bN int32
	var es, bO, bP, et, bQ, bR, eu, ev, ew, ex, ey, ez, af, eA, eB, eC int32
	var bS, eD, j, eE, u, eF, ag, eG, ah, eH, eI, eJ, eK, eL, F, eM int32
	var eN, eO, eP, eQ, aM, ai, bT, aN, bU, eR, eS, eT, eU, eV, eW, eX int32
	var aO, eY, bV, aP, aQ, aR, eZ, bW, e0, e1, v, e2, bX, e3, e4, bY int32
	var aS, e5, bZ, e6, e7, b0, b1, b2, e8, e9, fa, fb, fc, fd, G, fe int32
	var ff, fg, b3, fh, aT, fi, aU, fj, fk, aj, fl, ak, fm, fn, fo, fp int32
	var fq, H, fr, fs, ft, fu, fv, aV, al, b4, aW, b5, fw, fx, fy, fz int32
	var fA, fB, fC, aX, fD, b6, aY, aZ, a0, fE, b7, fF, fG, w, fH, b8 int32
	var fI, fJ, b9, a1, fK, ca, fL, fM, cb, cc, cd, fN, fO, fP, fQ, fR int32
	var fS, I, fT, fU, fV, ce, fW, cf, am, a2, a3, fX, J, an, ao, ap int32
	var aq, fY, fZ, f0, k, l, n, o, p, q, f1, f2, f3, f4, f5, f6 int32
	var r, f7, f8, f9 int32
	x = 0
	cg = m.G1
	if cg == 2 {
		goto p
	}
	c = l0
	a4 = l1
	d = l2
	a5 = x
	a6 = x
	y = x
	z = x
q:
	cs = m.G1
	if cs == 2 {
		goto r
	}
	h = x
s:
	cz = m.G1
	if cz == 0 {
		goto t
	}
	s = a4
	e = a5
	L = a6
u:
	cD = m.G1
	if cD == 0 {
		goto v
	}
	as = s
	f = y
	g = z
w:
	cF = m.G1
	if cF == 0 {
		goto x
	}
	au = as
y:
	cG = m.G1
	be = 0
	if base.B2i32(cG == be)|base.B2i32(h == be) != 0 {
		goto z
	}
A:
	cI = m.G1
	if cI == 0 {
		goto B
	}
	bf = au
C:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	B = c
	aw = bf
E:
	cL = m.G1
	if cL|aw == 0 {
		goto F
	}
	C = aw
G:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
	V = B
I:
	do = m.G1
	if do == 0 {
		goto J
	}
K:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	aH = V
M:
	d1 = m.G1
	if d1 == 0 {
		am = aH
		a2 = C
		a3 = d
		goto d
	}
	Y = aH
	aI = C
N:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	j = aI
P:
	eE = m.G1
	if eE != 0 {
		goto Q
	}
	u = base.B2i32(d == 0)
R:
	eF = m.G1
	if eF == 0 {
		goto S
	}
	ag = Y
T:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
	aT = ag
V:
	fi = m.G1
	if fi == 0 {
		am = aT
		a2 = j
		a3 = u
		goto d
	}
	aU = aT
W:
	fj = m.G1
	if fj == 0 {
		goto X
	}
	aj = aU
Y:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
	cf = aj
aa:
	am = cf
	a2 = j
	a3 = u
d:
	fX = m.G1
	if fX == 0 {
		goto ab
	}
	J = am
	an = a2
	ao = a3
	ap = f
	aq = g
c:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(h == 6) != 0 {
		goto ac
	}
ad:
	f0 = m.G1
	if f0 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 28
	ck = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	co = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = cl
	a4 = cr
	d = cm
	a5 = cn
	a6 = co
	y = cp
	z = cq
	goto q
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = q
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 28
	m.StepsLeft = b
	return 0
r:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	h = cy
	goto s
t:
	cA = m.G0
	a7 = cA - 48
	m.G0 = a7
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	A = c + 4
b:
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if K == 0 {
		goto af
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if cB&8220 != 0 {
		goto ag
	}
	ba = K
ah:
	bb = ba
ai:
	s = base.B2i32(c == 0)
	e = a7
	L = bb
	goto u
e:
	switch c {
	case 0:
		A = 28510708
		goto b
	default:
	case 2:
		goto aj
	case 6:
		goto ak
	}
	if c&1 != 0 {
		goto al
	}
	a8 = 28512220
am:
	A = a8
	goto b
ak:
	A = 28510704
	goto b
aj:
	A = 28510700
	goto b
al:
	a8 = 28510636
	goto am
af:
	bb = 0
	goto ai
ag:
	a9 = K
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(a9+20)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if cC&8220 != 0 {
		a9 = ar
		goto an
	}
	ba = ar
	goto ah
v:
	if s != 0 {
		J = c
		an = s
		ao = d
		ap = y
		aq = z
		goto c
	}
	if c&3 != 0 {
		J = c
		an = s
		ao = d
		ap = y
		aq = z
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if cE&31 != 12 {
		J = c
		an = s
		ao = d
		ap = y
		aq = z
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bd = bc & -2
	as = bd
	f = bc
	g = bd
	goto w
x:
	N = as
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 27752148 {
		bf = N
		goto C
	}
	at = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if at != 0 {
		N = at
		goto ao
	}
	au = at
	goto y
z:
	m.StepsLeft = b - 1
	Fn5123(m, g, 27752148)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		k = c
		l = au
		n = d
		o = f
		p = g
		q = 0
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bg = c + 20
	if f&1 == 0 {
		goto ap
	}
	av = bg
aq:
	B = av
	aw = base.B2i32(av == 0)
	goto E
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(bg)))
	av = cK
	goto aq
F:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = base.B2i32(bh != 10)
	if bh != 10 {
		Y = B
		aI = bi
		goto N
	}
	C = bi
	goto G
H:
	O = 0
	cN = m.G1
	if cN == 2 {
		goto ar
	}
	Q = L
	bj = O
	bk = O
	bl = O
as:
	cW = m.G1
	if cW == 2 {
		goto at
	}
	ax = O
au:
	c3 = m.G1
	if c3 == 0 {
		goto av
	}
	R = bj
	S = bk
	az = bl
aw:
	c5 = m.G1
	bm = 0
	if base.B2i32(c5 == bm)|base.B2i32(ax == bm) != 0 {
		goto ax
	}
	T = Q
ay:
	c8 = m.G1
	c9 = m.G1
	if c9 != 0 {
		goto az
	}
	bn = base.B2i32(T == 2)
aA:
	if bn != 0 {
		goto aB
	}
	bo = 1
aC:
	if bo != 0 {
		goto aD
	}
	br = R
aE:
	dd = m.G1
	if dd == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = 1
	dn = m.G1
	if dn == bv {
		k = B
		l = C
		n = d
		o = f
		p = g
		q = bv
		goto a
	}
	V = bu
	goto I
ar:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 16
	cR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(P)))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = cS
	bj = cU
	bk = cV
	bl = cT
	goto as
g:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bt
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bs
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = R
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	bu = 0
	goto f
at:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ax = c2
	goto au
av:
	c4 = m.G0
	ay = c4 - 16
	m.G0 = ay
	R = 2
	S = ay + 15
	az = ay
	goto aw
ax:
	m.StepsLeft = b - 1
	c6 = Fn10610(m, Q, S, 4957)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		bs = Q
		bt = 0
		goto g
	}
	T = c6
	goto ay
az:
	bn = S
	goto aA
aB:
	bo = c8
	goto aC
aD:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ax == 1) != 0 {
		goto aG
	}
	bq = R
aH:
	br = bq
	goto aE
aG:
	m.StepsLeft = b - 1
	db = Fn9564(m, T)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dc = m.G1
	if dc == bp {
		bs = T
		bt = bp
		goto g
	}
	bq = db
	goto aH
aF:
	m.G0 = az + 16
	bu = br
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	goto K
L:
	W = 0
	dq = m.G1
	if dq == 2 {
		goto aI
	}
	aA = 25332035
	X = e
	bw = W
	aB = W
	bx = W
aJ:
	dA = m.G1
	if dA == 2 {
		goto aK
	}
	aC = W
aL:
	dH = m.G1
	if dH == 0 {
		goto aM
	}
	aE = bw
	aF = bx
aN:
	dI = m.G1
	bz = 0
	if base.B2i32(dI == bz)|base.B2i32(aC == bz) != 0 {
		goto aO
	}
	t = aE
aP:
	dL = m.G1
	if dL == 0 {
		goto aQ
	}
	aG = aB
aR:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aC == 1) != 0 {
		goto aS
	}
aT:
	dQ = m.G1
	if dQ == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d0 = m.G1
	if d0 == 1 {
		k = V
		l = C
		n = d
		o = f
		p = g
		q = 2
		goto a
	}
	aH = bG
	goto M
aI:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(D)))
	dw = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aA = dv
	X = dz
	bw = dw
	aB = dx
	bx = dy
	goto aJ
i:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bF
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aA
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aF
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 20
	bG = 0
	goto h
aK:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aC = dG
	goto aL
aM:
	by = m.G0
	aD = by - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = X
	aE = by
	aF = aD
	goto aN
aO:
	m.StepsLeft = b - 1
	dJ = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bD = aE
		bE = aB
		bF = 0
		goto i
	}
	t = dJ
	goto aP
aQ:
	bA = t + 16
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if dM&32 != 0 {
		goto aV
	}
	bB = bA
aW:
	aG = bB
	goto aR
aV:
	dN = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dN
	goto aW
aS:
	m.StepsLeft = b - 1
	Fn9413(m, t, aG, aA, X)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dP = m.G1
	if dP == bC {
		bD = t
		bE = aG
		bF = bC
		goto i
	}
	goto aT
aU:
	m.G0 = aF + 16
	bG = t
	goto h
O:
	Z = 0
	d3 = m.G1
	if d3 == 2 {
		goto aX
	}
	ab = L
	bH = Z
	bI = Z
	bJ = Z
aY:
	ec = m.G1
	if ec == 2 {
		goto aZ
	}
	aJ = Z
a0:
	ej = m.G1
	if ej == 0 {
		goto a1
	}
	ac = bH
	ad = bI
	aL = bJ
a2:
	el = m.G1
	bK = 0
	if base.B2i32(el == bK)|base.B2i32(aJ == bK) != 0 {
		goto a3
	}
	ae = ab
a4:
	eo = m.G1
	ep = m.G1
	if ep != 0 {
		goto a5
	}
	bL = base.B2i32(ae == 2)
a6:
	if bL != 0 {
		goto a7
	}
	bM = 1
a8:
	if bM != 0 {
		goto a9
	}
	bP = ac
ba:
	et = m.G1
	if et == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eD = m.G1
	if eD == 1 {
		k = Y
		l = aI
		n = d
		o = f
		p = g
		q = 3
		goto a
	}
	j = bS
	goto P
aX:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 16
	d7 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = d8
	bH = ea
	bI = eb
	bJ = d9
	goto aY
k:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bR
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bQ
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ac
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 16
	bS = 0
	goto j
aZ:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aJ = ei
	goto a0
a1:
	ek = m.G0
	aK = ek - 16
	m.G0 = aK
	ac = 2
	ad = aK + 15
	aL = aK
	goto a2
a3:
	m.StepsLeft = b - 1
	em = Fn10610(m, ab, ad, 4957)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bQ = ab
		bR = 0
		goto k
	}
	ae = em
	goto a4
a5:
	bL = ad
	goto a6
a7:
	bM = eo
	goto a8
a9:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(aJ == 1) != 0 {
		goto bc
	}
	bO = ac
bd:
	bP = bO
	goto ba
bc:
	m.StepsLeft = b - 1
	er = Fn9564(m, ae)
	a = m.M
	b = m.StepsLeft
	bN = 1
	es = m.G1
	if es == bN {
		bQ = ae
		bR = bN
		goto k
	}
	bO = er
	goto bd
bb:
	m.G0 = aL + 16
	bS = bP
	goto j
Q:
	u = d
	goto R
S:
	if u != 0 {
		aU = Y
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = j
	ag = e + 32
	goto T
U:
	ah = 0
	eH = m.G1
	if eH == 2 {
		goto be
	}
	aM = 25332332
	ai = ag
	bT = ah
	aN = ah
	bU = ah
bf:
	eR = m.G1
	if eR == 2 {
		goto bg
	}
	aO = ah
bh:
	eY = m.G1
	if eY == 0 {
		goto bi
	}
	aQ = bT
	aR = bU
bj:
	eZ = m.G1
	bW = 0
	if base.B2i32(eZ == bW)|base.B2i32(aO == bW) != 0 {
		goto bk
	}
	v = aQ
bl:
	e2 = m.G1
	if e2 == 0 {
		goto bm
	}
	aS = aN
bn:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(aO == 1) != 0 {
		goto bo
	}
bp:
	e7 = m.G1
	if e7 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fh = m.G1
	if fh == 1 {
		k = ag
		l = j
		n = u
		o = f
		p = g
		q = 4
		goto a
	}
	aT = b3
	goto V
be:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 20
	eL = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(F)))
	eN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aM = eM
	ai = eQ
	bT = eN
	aN = eO
	bU = eP
	goto bf
m:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = b2
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aR
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	b3 = 0
	goto l
bg:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aO = eX
	goto bh
bi:
	bV = m.G0
	aP = bV - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = ai
	aQ = bV
	aR = aP
	goto bj
bk:
	m.StepsLeft = b - 1
	e0 = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		b0 = aQ
		b1 = aN
		b2 = 0
		goto m
	}
	v = e0
	goto bl
bm:
	bX = v + 16
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if e3&32 != 0 {
		goto br
	}
	bY = bX
bs:
	aS = bY
	goto bn
br:
	e4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = e4
	goto bs
bo:
	m.StepsLeft = b - 1
	Fn9413(m, v, aS, aM, ai)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	e6 = m.G1
	if e6 == bZ {
		b0 = v
		b1 = aS
		b2 = bZ
		goto m
	}
	goto bp
bq:
	m.G0 = aR + 16
	b3 = v
	goto l
X:
	fk = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fk
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	aj = e + 16
	goto Y
Z:
	ak = 0
	fm = m.G1
	if fm == 2 {
		goto bt
	}
	aV = 25332545
	al = aj
	b4 = ak
	aW = ak
	b5 = ak
bu:
	fw = m.G1
	if fw == 2 {
		goto bv
	}
	aX = ak
bw:
	fD = m.G1
	if fD == 0 {
		goto bx
	}
	aZ = b4
	a0 = b5
by:
	fE = m.G1
	b7 = 0
	if base.B2i32(fE == b7)|base.B2i32(aX == b7) != 0 {
		goto bz
	}
	w = aZ
bA:
	fH = m.G1
	if fH == 0 {
		goto bB
	}
	a1 = aW
bC:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(aX == 1) != 0 {
		goto bD
	}
bE:
	fM = m.G1
	if fM == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fW = m.G1
	if fW == 1 {
		k = aj
		l = j
		n = u
		o = f
		p = g
		q = 5
		goto a
	}
	cf = ce
	goto aa
bt:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 20
	fq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(H)))
	fs = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aV = fr
	al = fv
	b4 = fs
	aW = ft
	b5 = fu
	goto bu
o:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = cd
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aV
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = a0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 20
	ce = 0
	goto n
bv:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	aX = fC
	goto bw
bx:
	b6 = m.G0
	aY = b6 - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = al
	aZ = b6
	a0 = aY
	goto by
bz:
	m.StepsLeft = b - 1
	fF = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		cb = aZ
		cc = aW
		cd = 0
		goto o
	}
	w = fF
	goto bA
bB:
	b8 = w + 16
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if fI&32 != 0 {
		goto bG
	}
	b9 = b8
bH:
	a1 = b9
	goto bC
bG:
	fJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = fJ
	goto bH
bD:
	m.StepsLeft = b - 1
	Fn9413(m, w, a1, aV, al)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fL = m.G1
	if fL == ca {
		cb = w
		cc = a1
		cd = ca
		goto o
	}
	goto bE
bF:
	m.G0 = a0 + 16
	ce = w
	goto n
ab:
	m.G0 = e + 48
	m.StepsLeft = b
	return am
ac:
	m.StepsLeft = b - 1
	Fn5124(m, J, 25234975)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		k = J
		l = an
		n = ao
		o = ap
		p = aq
		q = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cg, ch, ci, cj, ck, i, cl, cm, cn, co, cp, cq, cr, c, a4 int32
	var d, a5, a6, y, z, cs, ct, cu, cv, cw, cx, cy, h, cz, cA, a7 int32
	var a8, A, K, cB, a9, ar, cC, ba, bb, s, e, L, cD, cE, bc, bd int32
	var as, f, g, cF, N, at, au, cG, be, cH, cI, bf, cJ, bg, cK, av int32
	var B, aw, cL, bh, bi, C, cM, O, cN, cO, cP, cQ, cR, P, cS, cT int32
	var cU, cV, Q, bj, bk, bl, cW, cX, cY, cZ, c0, c1, c2, ax, c3, c4 int32
	var ay, R, S, az, c5, bm, c6, c7, T, c8, c9, bn, bo, da, db, bp int32
	var dc, bq, br, dd, bs, bt, de, df, dg, dh, di, dj, U, dk, dl, dm int32
	var bu, bv, dn, V, do, dp, W, dq, dr, ds, dt, du, D, dv, dw, dx int32
	var dy, dz, aA, X, bw, aB, bx, dA, dB, dC, dD, dE, dF, dG, aC, dH int32
	var by, aD, aE, aF, dI, bz, dJ, dK, t, dL, bA, dM, dN, bB, aG, dO int32
	var bC, dP, dQ, bD, bE, bF, dR, dS, dT, dU, dV, dW, E, dX, dY, dZ int32
	var bG, d0, aH, d1, Y, aI, d2, Z, d3, d4, d5, d6, d7, aa, d8, d9 int32
	var ea, eb, ab, bH, bI, bJ, ec, ed, ee, ef, eg, eh, ei, aJ, ej, ek int32
	var aK, ac, ad, aL, el, bK, em, en, ae, eo, ep, bL, bM, eq, er, bN int32
	var es, bO, bP, et, bQ, bR, eu, ev, ew, ex, ey, ez, af, eA, eB, eC int32
	var bS, eD, j, eE, u, eF, ag, eG, ah, eH, eI, eJ, eK, eL, F, eM int32
	var eN, eO, eP, eQ, aM, ai, bT, aN, bU, eR, eS, eT, eU, eV, eW, eX int32
	var aO, eY, bV, aP, aQ, aR, eZ, bW, e0, e1, v, e2, bX, e3, e4, bY int32
	var aS, e5, bZ, e6, e7, b0, b1, b2, e8, e9, fa, fb, fc, fd, G, fe int32
	var ff, fg, b3, fh, aT, fi, aU, fj, fk, aj, fl, ak, fm, fn, fo, fp int32
	var fq, H, fr, fs, ft, fu, fv, aV, al, b4, aW, b5, fw, fx, fy, fz int32
	var fA, fB, fC, aX, fD, b6, aY, aZ, a0, fE, b7, fF, fG, w, fH, b8 int32
	var fI, fJ, b9, a1, fK, ca, fL, fM, cb, cc, cd, fN, fO, fP, fQ, fR int32
	var fS, I, fT, fU, fV, ce, fW, cf, am, a2, a3, fX, J, an, ao, ap int32
	var aq, fY, fZ, f0, k, l, n, o, p, q, f1, f2, f3, f4, f5, f6 int32
	var r, f7, f8, f9 int32
	x = 0
	cg = m.G1
	if cg == 2 {
		goto p
	}
	c = l0
	a4 = l1
	d = l2
	a5 = x
	a6 = x
	y = x
	z = x
q:
	cs = m.G1
	if cs == 2 {
		goto r
	}
	h = x
s:
	cz = m.G1
	if cz == 0 {
		goto t
	}
	s = a4
	e = a5
	L = a6
u:
	cD = m.G1
	if cD == 0 {
		goto v
	}
	as = s
	f = y
	g = z
w:
	cF = m.G1
	if cF == 0 {
		goto x
	}
	au = as
y:
	cG = m.G1
	be = 0
	if base.B2i32(cG == be)|base.B2i32(h == be) != 0 {
		goto z
	}
A:
	cI = m.G1
	if cI == 0 {
		goto B
	}
	bf = au
C:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	B = c
	aw = bf
E:
	cL = m.G1
	if cL|aw == 0 {
		goto F
	}
	C = aw
G:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
	V = B
I:
	do = m.G1
	if do == 0 {
		goto J
	}
K:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	aH = V
M:
	d1 = m.G1
	if d1 == 0 {
		am = aH
		a2 = C
		a3 = d
		goto d
	}
	Y = aH
	aI = C
N:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	j = aI
P:
	eE = m.G1
	if eE != 0 {
		goto Q
	}
	u = base.B2i32(d == 0)
R:
	eF = m.G1
	if eF == 0 {
		goto S
	}
	ag = Y
T:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
	aT = ag
V:
	fi = m.G1
	if fi == 0 {
		am = aT
		a2 = j
		a3 = u
		goto d
	}
	aU = aT
W:
	fj = m.G1
	if fj == 0 {
		goto X
	}
	aj = aU
Y:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
	cf = aj
aa:
	am = cf
	a2 = j
	a3 = u
d:
	fX = m.G1
	if fX == 0 {
		goto ab
	}
	J = am
	an = a2
	ao = a3
	ap = f
	aq = g
c:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(h == 6) != 0 {
		goto ac
	}
ad:
	f0 = m.G1
	if f0 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 28
	ck = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	co = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = cl
	a4 = cr
	d = cm
	a5 = cn
	a6 = co
	y = cp
	z = cq
	goto q
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = q
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 28
	m.StepsLeft = b
	return 0
r:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	h = cy
	goto s
t:
	cA = m.G0
	a7 = cA - 48
	m.G0 = a7
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	A = c + 4
b:
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if K == 0 {
		goto af
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if cB&8220 != 0 {
		goto ag
	}
	ba = K
ah:
	bb = ba
ai:
	s = base.B2i32(c == 0)
	e = a7
	L = bb
	goto u
e:
	switch c {
	case 0:
		A = 28510708
		goto b
	default:
	case 2:
		goto aj
	case 6:
		goto ak
	}
	if c&1 != 0 {
		goto al
	}
	a8 = 28512220
am:
	A = a8
	goto b
ak:
	A = 28510704
	goto b
aj:
	A = 28510700
	goto b
al:
	a8 = 28510636
	goto am
af:
	bb = 0
	goto ai
ag:
	a9 = K
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(a9+20)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if cC&8220 != 0 {
		a9 = ar
		goto an
	}
	ba = ar
	goto ah
v:
	if s != 0 {
		J = c
		an = s
		ao = d
		ap = y
		aq = z
		goto c
	}
	if c&3 != 0 {
		J = c
		an = s
		ao = d
		ap = y
		aq = z
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if cE&31 != 12 {
		J = c
		an = s
		ao = d
		ap = y
		aq = z
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bd = bc & -2
	as = bd
	f = bc
	g = bd
	goto w
x:
	N = as
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 27752212 {
		bf = N
		goto C
	}
	at = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if at != 0 {
		N = at
		goto ao
	}
	au = at
	goto y
z:
	m.StepsLeft = b - 1
	Fn5123(m, g, 27752212)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		k = c
		l = au
		n = d
		o = f
		p = g
		q = 0
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bg = c + 20
	if f&1 == 0 {
		goto ap
	}
	av = bg
aq:
	B = av
	aw = base.B2i32(av == 0)
	goto E
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(bg)))
	av = cK
	goto aq
F:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = base.B2i32(bh != 10)
	if bh != 10 {
		Y = B
		aI = bi
		goto N
	}
	C = bi
	goto G
H:
	O = 0
	cN = m.G1
	if cN == 2 {
		goto ar
	}
	Q = L
	bj = O
	bk = O
	bl = O
as:
	cW = m.G1
	if cW == 2 {
		goto at
	}
	ax = O
au:
	c3 = m.G1
	if c3 == 0 {
		goto av
	}
	R = bj
	S = bk
	az = bl
aw:
	c5 = m.G1
	bm = 0
	if base.B2i32(c5 == bm)|base.B2i32(ax == bm) != 0 {
		goto ax
	}
	T = Q
ay:
	c8 = m.G1
	c9 = m.G1
	if c9 != 0 {
		goto az
	}
	bn = base.B2i32(T == 2)
aA:
	if bn != 0 {
		goto aB
	}
	bo = 1
aC:
	if bo != 0 {
		goto aD
	}
	br = R
aE:
	dd = m.G1
	if dd == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = 1
	dn = m.G1
	if dn == bv {
		k = B
		l = C
		n = d
		o = f
		p = g
		q = bv
		goto a
	}
	V = bu
	goto I
ar:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 16
	cR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(P)))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = cS
	bj = cU
	bk = cV
	bl = cT
	goto as
g:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bt
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bs
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = R
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	bu = 0
	goto f
at:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ax = c2
	goto au
av:
	c4 = m.G0
	ay = c4 - 16
	m.G0 = ay
	R = 2
	S = ay + 15
	az = ay
	goto aw
ax:
	m.StepsLeft = b - 1
	c6 = Fn10610(m, Q, S, 4957)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		bs = Q
		bt = 0
		goto g
	}
	T = c6
	goto ay
az:
	bn = S
	goto aA
aB:
	bo = c8
	goto aC
aD:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ax == 1) != 0 {
		goto aG
	}
	bq = R
aH:
	br = bq
	goto aE
aG:
	m.StepsLeft = b - 1
	db = Fn9564(m, T)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dc = m.G1
	if dc == bp {
		bs = T
		bt = bp
		goto g
	}
	bq = db
	goto aH
aF:
	m.G0 = az + 16
	bu = br
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	goto K
L:
	W = 0
	dq = m.G1
	if dq == 2 {
		goto aI
	}
	aA = 25332035
	X = e
	bw = W
	aB = W
	bx = W
aJ:
	dA = m.G1
	if dA == 2 {
		goto aK
	}
	aC = W
aL:
	dH = m.G1
	if dH == 0 {
		goto aM
	}
	aE = bw
	aF = bx
aN:
	dI = m.G1
	bz = 0
	if base.B2i32(dI == bz)|base.B2i32(aC == bz) != 0 {
		goto aO
	}
	t = aE
aP:
	dL = m.G1
	if dL == 0 {
		goto aQ
	}
	aG = aB
aR:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aC == 1) != 0 {
		goto aS
	}
aT:
	dQ = m.G1
	if dQ == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d0 = m.G1
	if d0 == 1 {
		k = V
		l = C
		n = d
		o = f
		p = g
		q = 2
		goto a
	}
	aH = bG
	goto M
aI:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(D)))
	dw = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aA = dv
	X = dz
	bw = dw
	aB = dx
	bx = dy
	goto aJ
i:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bF
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aA
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aF
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 20
	bG = 0
	goto h
aK:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aC = dG
	goto aL
aM:
	by = m.G0
	aD = by - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = X
	aE = by
	aF = aD
	goto aN
aO:
	m.StepsLeft = b - 1
	dJ = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bD = aE
		bE = aB
		bF = 0
		goto i
	}
	t = dJ
	goto aP
aQ:
	bA = t + 16
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if dM&32 != 0 {
		goto aV
	}
	bB = bA
aW:
	aG = bB
	goto aR
aV:
	dN = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dN
	goto aW
aS:
	m.StepsLeft = b - 1
	Fn9413(m, t, aG, aA, X)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dP = m.G1
	if dP == bC {
		bD = t
		bE = aG
		bF = bC
		goto i
	}
	goto aT
aU:
	m.G0 = aF + 16
	bG = t
	goto h
O:
	Z = 0
	d3 = m.G1
	if d3 == 2 {
		goto aX
	}
	ab = L
	bH = Z
	bI = Z
	bJ = Z
aY:
	ec = m.G1
	if ec == 2 {
		goto aZ
	}
	aJ = Z
a0:
	ej = m.G1
	if ej == 0 {
		goto a1
	}
	ac = bH
	ad = bI
	aL = bJ
a2:
	el = m.G1
	bK = 0
	if base.B2i32(el == bK)|base.B2i32(aJ == bK) != 0 {
		goto a3
	}
	ae = ab
a4:
	eo = m.G1
	ep = m.G1
	if ep != 0 {
		goto a5
	}
	bL = base.B2i32(ae == 2)
a6:
	if bL != 0 {
		goto a7
	}
	bM = 1
a8:
	if bM != 0 {
		goto a9
	}
	bP = ac
ba:
	et = m.G1
	if et == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eD = m.G1
	if eD == 1 {
		k = Y
		l = aI
		n = d
		o = f
		p = g
		q = 3
		goto a
	}
	j = bS
	goto P
aX:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 16
	d7 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = d8
	bH = ea
	bI = eb
	bJ = d9
	goto aY
k:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bR
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bQ
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ac
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 16
	bS = 0
	goto j
aZ:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aJ = ei
	goto a0
a1:
	ek = m.G0
	aK = ek - 16
	m.G0 = aK
	ac = 2
	ad = aK + 15
	aL = aK
	goto a2
a3:
	m.StepsLeft = b - 1
	em = Fn10610(m, ab, ad, 4957)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bQ = ab
		bR = 0
		goto k
	}
	ae = em
	goto a4
a5:
	bL = ad
	goto a6
a7:
	bM = eo
	goto a8
a9:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(aJ == 1) != 0 {
		goto bc
	}
	bO = ac
bd:
	bP = bO
	goto ba
bc:
	m.StepsLeft = b - 1
	er = Fn9564(m, ae)
	a = m.M
	b = m.StepsLeft
	bN = 1
	es = m.G1
	if es == bN {
		bQ = ae
		bR = bN
		goto k
	}
	bO = er
	goto bd
bb:
	m.G0 = aL + 16
	bS = bP
	goto j
Q:
	u = d
	goto R
S:
	if u != 0 {
		aU = Y
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = j
	ag = e + 32
	goto T
U:
	ah = 0
	eH = m.G1
	if eH == 2 {
		goto be
	}
	aM = 25332332
	ai = ag
	bT = ah
	aN = ah
	bU = ah
bf:
	eR = m.G1
	if eR == 2 {
		goto bg
	}
	aO = ah
bh:
	eY = m.G1
	if eY == 0 {
		goto bi
	}
	aQ = bT
	aR = bU
bj:
	eZ = m.G1
	bW = 0
	if base.B2i32(eZ == bW)|base.B2i32(aO == bW) != 0 {
		goto bk
	}
	v = aQ
bl:
	e2 = m.G1
	if e2 == 0 {
		goto bm
	}
	aS = aN
bn:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(aO == 1) != 0 {
		goto bo
	}
bp:
	e7 = m.G1
	if e7 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fh = m.G1
	if fh == 1 {
		k = ag
		l = j
		n = u
		o = f
		p = g
		q = 4
		goto a
	}
	aT = b3
	goto V
be:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 20
	eL = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(F)))
	eN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aM = eM
	ai = eQ
	bT = eN
	aN = eO
	bU = eP
	goto bf
m:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = b2
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aR
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	b3 = 0
	goto l
bg:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aO = eX
	goto bh
bi:
	bV = m.G0
	aP = bV - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = ai
	aQ = bV
	aR = aP
	goto bj
bk:
	m.StepsLeft = b - 1
	e0 = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		b0 = aQ
		b1 = aN
		b2 = 0
		goto m
	}
	v = e0
	goto bl
bm:
	bX = v + 16
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if e3&32 != 0 {
		goto br
	}
	bY = bX
bs:
	aS = bY
	goto bn
br:
	e4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = e4
	goto bs
bo:
	m.StepsLeft = b - 1
	Fn9413(m, v, aS, aM, ai)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	e6 = m.G1
	if e6 == bZ {
		b0 = v
		b1 = aS
		b2 = bZ
		goto m
	}
	goto bp
bq:
	m.G0 = aR + 16
	b3 = v
	goto l
X:
	fk = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fk
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	aj = e + 16
	goto Y
Z:
	ak = 0
	fm = m.G1
	if fm == 2 {
		goto bt
	}
	aV = 25332545
	al = aj
	b4 = ak
	aW = ak
	b5 = ak
bu:
	fw = m.G1
	if fw == 2 {
		goto bv
	}
	aX = ak
bw:
	fD = m.G1
	if fD == 0 {
		goto bx
	}
	aZ = b4
	a0 = b5
by:
	fE = m.G1
	b7 = 0
	if base.B2i32(fE == b7)|base.B2i32(aX == b7) != 0 {
		goto bz
	}
	w = aZ
bA:
	fH = m.G1
	if fH == 0 {
		goto bB
	}
	a1 = aW
bC:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(aX == 1) != 0 {
		goto bD
	}
bE:
	fM = m.G1
	if fM == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fW = m.G1
	if fW == 1 {
		k = aj
		l = j
		n = u
		o = f
		p = g
		q = 5
		goto a
	}
	cf = ce
	goto aa
bt:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 20
	fq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(H)))
	fs = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aV = fr
	al = fv
	b4 = fs
	aW = ft
	b5 = fu
	goto bu
o:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = cd
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aV
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = a0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 20
	ce = 0
	goto n
bv:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	aX = fC
	goto bw
bx:
	b6 = m.G0
	aY = b6 - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = al
	aZ = b6
	a0 = aY
	goto by
bz:
	m.StepsLeft = b - 1
	fF = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		cb = aZ
		cc = aW
		cd = 0
		goto o
	}
	w = fF
	goto bA
bB:
	b8 = w + 16
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if fI&32 != 0 {
		goto bG
	}
	b9 = b8
bH:
	a1 = b9
	goto bC
bG:
	fJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = fJ
	goto bH
bD:
	m.StepsLeft = b - 1
	Fn9413(m, w, a1, aV, al)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fL = m.G1
	if fL == ca {
		cb = w
		cc = a1
		cd = ca
		goto o
	}
	goto bE
bF:
	m.G0 = a0 + 16
	ce = w
	goto n
ab:
	m.G0 = e + 48
	m.StepsLeft = b
	return am
ac:
	m.StepsLeft = b - 1
	Fn5124(m, J, 25186109)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		k = J
		l = an
		n = ao
		o = ap
		p = aq
		q = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5065(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a0, a1, a2, a3, a4, j, a5, a6, a7, a8, a9, ba, d, c, v int32
	var ao, ap, w, bb, bc, bd, be, bf, bg, bh, g, bi, bj, aq, k, x int32
	var bk, bl, ar, as, W, F, f, bm, G, X, Y, bn, at, bo, bp, Z int32
	var bq, au, br, av, aw, y, H, bs, bt, bu, ax, bv, ay, e, bw, az int32
	var aa, l, bx, I, by, ab, aA, J, aB, aC, ac, z, bz, ad, bA, bB int32
	var bC, bD, bE, ae, bF, bG, bH, A, aD, aE, bI, bJ, bK, bL, bM, bN int32
	var bO, aF, bP, aG, bQ, K, L, bR, aH, af, bS, bT, h, bU, ag, aI int32
	var bV, aJ, aK, bW, bX, bY, bZ, b0, b1, ah, b2, b3, b4, aL, b5, ai int32
	var b6, aM, B, b7, N, b8, b9, aj, ca, cb, cc, cd, ce, ak, cf, cg int32
	var ch, C, aN, aO, ci, cj, ck, cl, cm, cn, co, aP, cp, aQ, cq, O int32
	var P, cr, aR, al, cs, ct, i, cu, am, aS, cv, aT, aU, cw, cx, cy int32
	var cz, cA, cB, an, cC, cD, cE, aV, cF, aW, aX, Q, cG, cH, aY, cI int32
	var cJ, aZ, D, R, cK, E, S, T, U, V, cL, cM, cN, n, o, p int32
	var q, r, s, cO, cP, cQ, cR, cS, cT, t, cU, cV, cW int32
	u = 0
	a0 = m.G1
	if a0 == 2 {
		goto f
	}
	d = l0
	c = l1
	v = u
	ao = u
	ap = u
	w = u
g:
	bb = m.G1
	if bb == 2 {
		goto h
	}
	g = u
i:
	bi = m.G1
	if bi == 0 {
		goto j
	}
	k = ao
	x = ap
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	W = v
	F = k
	f = w
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	Y = W
o:
	bn = m.G1
	at = 0
	if base.B2i32(bn == at)|base.B2i32(g == at) != 0 {
		goto p
	}
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	Z = Y
s:
	bq = m.G1
	if bq == 0 {
		goto t
	}
	y = d
	H = F
u:
	bs = m.G1
	if bs|H == 0 {
		e = y >> 1
		goto v
	}
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	ay = Z
x:
	e = ay
v:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	aa = y
	l = H
z:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	I = aa
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	ac = I
	z = c
D:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	ai = ac
F:
	b6 = m.G1
	if b6 == 0 {
		D = ai
		R = z
		goto b
	}
	aM = ai
	B = z
G:
	b7 = m.G1
	if b7 != 0 {
		goto H
	}
	N = base.B2i32(e+1073741824 < 0)
I:
	b8 = m.G1
	if N|b8 != 0 {
		goto J
	}
	aX = 1
	Q = e<<(uint(aX)%32) | aX
K:
	cG = m.G1
	if cG == 0 {
		goto L
	}
M:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
	aZ = Q
O:
	D = aZ
	R = B
b:
	cK = m.G1
	if cK == 0 {
		goto P
	}
	E = D
	S = R
	T = e
	U = l
	V = f
c:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
R:
	cN = m.G1
	if cN == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 24
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = a5
	c = ba
	v = a6
	ao = a7
	ap = a8
	w = a9
	goto g
a:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = s
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(t))) = n
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 24
	m.StepsLeft = b
	return 0
h:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	g = bh
	goto i
j:
	bj = m.G0
	aq = bj - 16
	m.G0 = aq
	k = base.B2i32(d == 0)
	x = aq
	goto k
l:
	if k != 0 {
		E = d
		S = c
		T = v
		U = k
		V = w
		goto c
	}
	if d&3 != 0 {
		E = d
		S = c
		T = v
		U = k
		V = w
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl&31 != 12 {
		E = d
		S = c
		T = v
		U = k
		V = w
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+16)))
	as = ar & -2
	W = as
	F = as
	f = ar
	goto m
n:
	G = W
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 27751704 {
		Z = G
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if X != 0 {
		G = X
		goto T
	}
	Y = X
	goto o
p:
	m.StepsLeft = b - 1
	Fn5123(m, F, 27751704)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		n = d
		o = c
		p = Y
		q = F
		r = f
		s = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	au = d + 20
	if f&1 != 0 {
		goto U
	}
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	av = br
V:
	aw = *(*int32)(unsafe.Add(a, uint32(av+4)))
	y = aw
	H = base.B2i32(aw&1 == 0)
	goto u
U:
	av = au
	goto V
w:
	m.StepsLeft = b - 1
	bu = Fn7454(m, y)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bv = m.G1
	if bv == ax {
		n = y
		o = c
		p = Z
		q = H
		r = f
		s = ax
		goto a
	}
	ay = bu
	goto x
y:
	az = 2
	aa = az
	l = base.B2i32(c == az)
	goto z
A:
	if l != 0 {
		D = aa
		R = c
		goto b
	}
	I = base.B2i32(c&1 == 0)
	goto B
C:
	if I != 0 {
		aM = I
		B = c
		goto G
	}
	ab = c>>1 - e
	aA = 0
	if aA < ab {
		goto W
	}
	J = aA
X:
	aB = base.B2i32(1073741823 < ab)
	if aB == 0 {
		goto Y
	}
	ac = aB
	z = J
	goto D
W:
	J = ab
	goto X
Y:
	aC = 1
	D = J<<(uint(aC)%32) | aC
	R = J
	goto b
E:
	ad = 0
	bA = m.G1
	if bA == 2 {
		goto Z
	}
	A = z
	aD = ad
	aE = ad
aa:
	bI = m.G1
	if bI == 2 {
		goto ab
	}
	aF = ad
ac:
	bP = m.G1
	if bP == 0 {
		goto ad
	}
	K = aD
	L = aE
ae:
	bR = m.G1
	aH = 0
	if base.B2i32(bR == aH)|base.B2i32(aF == aH) != 0 {
		goto af
	}
	h = K
ag:
	bU = m.G1
	if bU == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b5 = m.G1
	if b5 == 1 {
		n = ac
		o = z
		p = e
		q = l
		r = f
		s = 2
		goto a
	}
	ai = aL
	goto F
Z:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ae)))
	bG = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	A = bF
	aD = bG
	aE = bH
	goto aa
ai:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = A
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = L
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	aL = 0
	goto d
ab:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aF = bO
	goto ac
ad:
	aG = A >> 31
	bQ = *(*int32)(unsafe.Add(a, _consts[12]))
	K = bQ
	L = aG ^ A - aG
	goto ae
af:
	af = 1
	m.StepsLeft = b - 1
	bS = Fn4221(m, K, af, af)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == af {
		goto ai
	}
	h = bS
	goto ag
ah:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if ag&16384 != 0 {
		goto aj
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = L
	aJ = ag
	aK = 1
ak:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = aK
	if A < 0 {
		goto al
	}
am:
	aL = h
	goto d
aj:
	aI = ag&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	aJ = aI
	aK = L
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ & -8193
	goto am
H:
	N = aM
	goto I
J:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 3) != 0 {
		goto an
	}
	aW = N
ao:
	Q = aW
	goto K
an:
	aj = 0
	ca = m.G1
	if ca == 2 {
		goto ap
	}
	C = e
	aN = aj
	aO = aj
aq:
	ci = m.G1
	if ci == 2 {
		goto ar
	}
	aP = aj
as:
	cp = m.G1
	if cp == 0 {
		goto at
	}
	O = aN
	P = aO
au:
	cr = m.G1
	aR = 0
	if base.B2i32(cr == aR)|base.B2i32(aP == aR) != 0 {
		goto av
	}
	i = O
aw:
	cu = m.G1
	if cu == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cF = m.G1
	if cF == 1 {
		n = N
		o = B
		p = e
		q = l
		r = f
		s = 3
		goto a
	}
	aW = aV
	goto ao
ap:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(ak)))
	cg = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	C = cf
	aN = cg
	aO = ch
	goto aq
ay:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(an))) = C
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = P
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
	aV = 0
	goto e
ar:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aP = co
	goto as
at:
	aQ = C >> 31
	cq = *(*int32)(unsafe.Add(a, _consts[12]))
	O = cq
	P = aQ ^ C - aQ
	goto au
av:
	al = 1
	m.StepsLeft = b - 1
	cs = Fn4221(m, O, al, al)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == al {
		goto ay
	}
	i = cs
	goto aw
ax:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if am&16384 != 0 {
		goto az
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = P
	aT = am
	aU = 1
aA:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aU
	if C < 0 {
		goto aB
	}
aC:
	aV = i
	goto e
az:
	aS = am&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	aT = aS
	aU = P
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(i))) = aT & -8193
	goto aC
L:
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	goto M
N:
	aY = 1
	m.StepsLeft = b - 1
	cI = Fn10885(m, B, 45, aY, x)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == aY {
		n = Q
		o = B
		p = e
		q = l
		r = f
		s = 4
		goto a
	}
	aZ = cI
	goto O
P:
	m.G0 = x + 16
	m.StepsLeft = b
	return D
Q:
	m.StepsLeft = b - 1
	Fn5124(m, E, 25166915)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		n = E
		o = S
		p = T
		q = U
		r = V
		s = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5268(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a5, a6, a7, a8, a9, f, ba, bb, bc, bd, be, bf, bg, bh, j int32
	var k, ae, af, ag, ah, ai, aj, bi, bj, bk, bl, bm, bn, bo, l, bp int32
	var bq, e, v, A, ak, al, am, K, br, bs, an, ao, bt, ap, L, c int32
	var g, B, N, n, O, bu, aq, bv, bw, d, bx, by, ar, bz, bA, bB int32
	var bC, bD, as, bE, bF, C, at, bG, bH, P, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, au, bQ, bR, av, bS, bT, bU, bV, bW, bX, bY, aw, bZ, b0 int32
	var b1, ax, ay, b2, D, b3, az, Q, b4, b5, b6, R, b7, b8, b9, E int32
	var aA, ca, cb, o, cc, w, cd, ce, cf, cg, ch, F, ci, cj, ck, cl int32
	var x, aB, aC, aD, cm, cn, co, cp, cq, cr, cs, aE, ct, cu, aF, aG int32
	var aH, aI, cv, aJ, aK, aL, cw, cx, cy, S, aM, T, U, V, aN, aO int32
	var W, cz, aP, cA, cB, cC, cD, cE, cF, cG, cH, G, cI, cJ, cK, aQ int32
	var cL, H, cM, aR, cN, cO, cP, cQ, cR, aS, cS, cT, I, aT, cU, cV int32
	var cW, cX, cY, cZ, c0, aU, c1, c2, X, c3, aV, aW, c4, c5, c6, c7 int32
	var c8, c9, da, db, aX, dc, dd, de, df, dg, aY, dh, Y, Z, di, dj int32
	var dk, aa, dl, aZ, a0, a1, y, a2, dm, dn, ab, do, a3, ac, ad, a4 int32
	var dp, z, dq, dr, J, ds, dt, p, q, r, s, t, u, du, dv, dw int32
	var dx, dy, dz, h, dA, dB, dC int32
	_ = c4
	i = 0
	a5 = m.G1
	if a5 == 2 {
		goto g
	}
	j = l0
	k = l1
	ae = i
	af = i
	ag = i
	ah = i
	ai = i
	aj = i
h:
	bi = m.G1
	if bi == 2 {
		goto i
	}
	l = i
j:
	bp = m.G1
	if bp == 0 {
		goto k
	}
	c = ae
	g = af
	B = ag
	N = ah
	n = ai
	O = aj
l:
	bu = m.G1
	aq = 0
	if base.B2i32(bu == aq)|base.B2i32(l == aq) != 0 {
		goto m
	}
	d = N
n:
	bx = m.G1
	if bx == 0 {
		goto o
	}
p:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	D = B
r:
	b3 = m.G1
	if b3 == 0 {
		goto s
	}
	Q = D
t:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(l == 2) != 0 {
		goto u
	}
	R = j
v:
	b7 = m.G1
	if b7 == 0 {
		goto w
	}
	E = R
	aA = Q
x:
	ca = m.G1
	if ca == 0 {
		goto y
	}
	o = aA
z:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(l == 3) != 0 {
		goto A
	}
	H = k
B:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(l == 4) != 0 {
		goto C
	}
D:
	dg = m.G1
	if dg == 0 {
		goto E
	}
	Y = E
	Z = n
F:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(l == 5) != 0 {
		goto G
	}
	aa = g
H:
	dl = m.G1
	if dl == 0 {
		goto I
	}
	a0 = aa
J:
	a1 = a0
	y = d
	a2 = O
K:
	dm = m.G1
	if dm == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 32
	a9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	be = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = ba
	k = bh
	ae = bb
	af = bc
	ag = bd
	ah = be
	ai = bf
	aj = bg
	goto h
a:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = u
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = O
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 32
	m.StepsLeft = b
	return 0
i:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	l = bo
	goto j
k:
	bq = m.G0
	e = bq - 32
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	A = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(e))) = 10
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	ak = 12
	al = *(*int32)(unsafe.Add(a, uint32(v+ak)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = al
	am = *(*int32)(unsafe.Add(a, uint32(v+28)))
	K = *(*int32)(unsafe.Add(a, uint32(am+16)))
	br = *(*int32)(unsafe.Add(a, uint32(K+44)))
	bs = *(*int32)(unsafe.Add(a, uint32(am+ak)))
	an = base.B2i32(br != bs)
	if an == A {
		goto M
	}
	ap = an
	L = A
N:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	c = e
	g = v
	B = ap
	N = L
	n = K
	O = al
	goto l
M:
	ao = K + 48
	bt = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = ao
	L = bt
	goto N
m:
	m.StepsLeft = b - 1
	bv = Fn5822(m, 98328)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		p = j
		q = k
		r = B
		s = N
		t = n
		u = 0
		goto a
	}
	d = bv
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	goto p
q:
	ar = 0
	bz = m.G1
	if bz == 2 {
		goto O
	}
	C = d
	at = ar
P:
	bG = m.G0
	bH = m.G1
	if bH != 0 {
		goto Q
	}
	P = bG
R:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto S
	}
	au = ar
T:
	if base.B2i32(bI == 0)|base.B2i32(au == 0) != 0 {
		goto U
	}
	av = C
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ay = 1
	b2 = m.G1
	if b2 == ay {
		p = j
		q = k
		r = B
		s = d
		t = n
		u = ay
		goto a
	}
	D = ax
	goto r
X:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = C
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = P
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	ax = 0
	goto d
O:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(as)))
	bF = *(*int32)(unsafe.Add(a, uint32(as)+4))
	C = bE
	at = bF
	goto P
Q:
	P = at
	goto R
S:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	au = bP
	goto T
U:
	m.StepsLeft = b - 1
	bQ = Fn12409(m, C)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto X
	}
	av = bQ
	goto V
W:
	m.G0 = P
	ax = av
	goto d
s:
	if D != 0 {
		E = j
		aA = D
		goto x
	}
	az = g + 12
	*(*int32)(unsafe.Add(a, uint32(az))) = c
	Q = az
	goto t
u:
	m.StepsLeft = b - 1
	b5 = Fn9109(m, j, k)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		p = j
		q = k
		r = Q
		s = d
		t = n
		u = 2
		goto a
	}
	R = b5
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = g
	y = b8
	a2 = b9
	goto K
y:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = cb
	goto z
A:
	w = 0
	cd = m.G1
	if cd == 2 {
		goto Y
	}
	x = o
	aB = w
	aC = w
	aD = w
Z:
	cm = m.G1
	if cm == 2 {
		goto aa
	}
	aE = w
ab:
	ct = m.G1
	cu = m.G1
	if cu != 0 {
		goto ac
	}
	aF = 12
	aG = *(*int32)(unsafe.Add(a, uint32(x+aF)))
	aH = 16
	aI = aG + aH
	cv = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(x+28)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+aH)))
	cw = *(*int32)(unsafe.Add(a, uint32(aL+44)))
	cx = *(*int32)(unsafe.Add(a, uint32(aK+aF)))
	if cw == cx {
		goto ad
	}
	S = aJ
ae:
	aM = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	T = cv
	U = aM
	V = S
	aN = base.B2i32(S == aM)
af:
	if aN != 0 {
		goto ag
	}
	aO = 1
ah:
	W = 0
	cz = m.G1
	if base.B2i32(cz == W)|base.B2i32(aE == W) != 0 {
		goto ai
	}
	aP = W
aj:
	if aP != 0 {
		goto ak
	}
al:
	cB = m.G1
	if cB == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cL = m.G1
	if cL == 1 {
		p = E
		q = k
		r = o
		s = d
		t = n
		u = 3
		goto a
	}
	H = aQ
	goto B
Y:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 16
	ch = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	cj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(F)+12))
	x = ci
	aB = cl
	aC = cj
	aD = ck
	goto Z
an:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(G))) = x
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = T
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	aQ = 0
	goto e
aa:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aE = cs
	goto ab
ac:
	T = aB
	U = aC
	V = aD
	aN = w
	goto af
ad:
	cy = *(*int32)(unsafe.Add(a, uint32(aL+48)))
	S = cy
	goto ae
ag:
	aO = ct
	goto ah
ai:
	aP = aO
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn11495(m, x, U, V)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto an
	}
	goto al
am:
	aQ = T
	goto e
C:
	aR = 0
	cN = m.G1
	if cN == 2 {
		goto ao
	}
	I = g
	aT = aR
ap:
	cU = m.G1
	if cU == 2 {
		goto aq
	}
	aU = aR
ar:
	c1 = m.G1
	if c1 == 0 {
		goto as
	}
	X = aT
at:
	c3 = m.G1
	aV = 0
	if base.B2i32(c3 == aV)|base.B2i32(aU == aV) != 0 {
		goto au
	}
f:
	df = m.G1
	if df == 1 {
		p = E
		q = H
		r = o
		s = d
		t = n
		u = 4
		goto a
	}
	goto D
ao:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(aS)))
	cT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	I = cS
	aT = cT
	goto ap
av:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aW
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = I
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = X
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	goto f
aq:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aU = c0
	goto ar
as:
	c2 = *(*int32)(unsafe.Add(a, uint32(I+28)))
	X = c2
	goto at
au:
	aW = 0
	m.StepsLeft = b - 1
	c4 = Fn11505(m, I, X, aW, 10)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto av
	}
	goto f
E:
	aY = g + 76
	dh = *(*int32)(unsafe.Add(a, uint32(aY)))
	Y = aY
	Z = dh
	goto F
G:
	m.StepsLeft = b - 1
	dj = Fn5269(m, g, Z, H, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		p = Y
		q = H
		r = o
		s = d
		t = Z
		u = 5
		goto a
	}
	aa = dj
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 2
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa<<(uint(aZ)%32) | aZ
	a0 = o
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(a1+12))) = a2
	dn = m.G0
	ab = dn - 16
	m.G0 = ab
	if y == 0 {
		goto c
	}
	do = *(*int32)(unsafe.Add(a, _consts[48]))
	if do != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn12744(m, y)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = ab + 16
	dt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.G0 = c + 32
	m.StepsLeft = b
	return dt
aw:
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if a3 == 0 {
		goto ax
	}
	z = a3
ay:
	if z == 0 {
		J = z
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, _consts[55]))
	if dq != 0 {
		J = z
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(z+328)))
	m.StepsLeft = b - 1
	Fn5747(m, dr, y)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	ds = Fn5629(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5747(m, ds, y)
	a = m.M
	b = m.StepsLeft
	goto c
ax:
	m.StepsLeft = b - 1
	ac = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ac
	ad = 0
	if ac == ad {
		J = ad
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if a4 == 0 {
		J = ad
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	z = dp
	goto ay
}
func Fn5515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, bB, bC, bD, bE, bF, ab, bG, bH, bI, aJ, e, aK, bJ, bK, bL int32
	var bM, bN, bO, bP, g, bQ, bR, ac, c, ad, bS, aL, bT, bU, s, bV int32
	var aM, bW, aN, bX, bY, ae, bZ, t, b0, af, b1, b2, b3, b4, b5, u int32
	var b6, b7, b8, b9, ca, I, ag, ah, ai, aj, cb, cc, cd, ce, cf, cg int32
	var ch, ci, aO, aP, cj, ck, aQ, cl, cm, cn, co, cp, cq, cr, v, cs int32
	var ct, cu, aR, aS, cv, J, cw, cx, ak, cy, cz, cA, cB, cC, aT, cD int32
	var cE, K, aU, cF, cG, cH, cI, cJ, cK, cL, aV, cM, aW, h, aX, cN int32
	var cO, cP, aY, cQ, cR, al, cS, aZ, cT, cU, cV, cW, cX, cY, cZ, a0 int32
	var c0, c1, c2, a1, c3, a2, c4, c5, a3, L, am, c6, N, c7, c8, c9 int32
	var da, db, O, dc, dd, de, df, d, a4, a5, w, dg, dh, di, dj, dk int32
	var dl, dm, o, dn, do, a6, a7, P, an, dp, a8, ao, dq, a9, dr, ds int32
	var f, dt, Q, du, R, ba, bb, x, ap, dv, dw, bc, dx, y, dy, dz int32
	var dA, S, T, dB, dC, dD, bd, i, p, q, r, dE, dF, dG, U, dH int32
	var dI, dJ, be, dK, z, A, B, C, D, dL, dM, dN, dO, dP, dQ, V int32
	var dR, dS, dT, bf, dU, aq, dV, bg, bh, bi, bj, dW, dX, bk, W, E int32
	var dY, bl, dZ, d0, ar, d1, X, d2, d3, Y, d4, as, d5, d6, d7, d8 int32
	var d9, F, ea, eb, ec, ed, ee, at, au, Z, bm, bn, ef, eg, eh, ei int32
	var ej, ek, el, bo, em, en, av, bp, eo, ep, eq, aw, ax, er, bq, es int32
	var et, br, eu, ev, ew, ex, ey, ez, eA, G, eB, eC, eD, bs, eE, H int32
	var eF, bt, eG, eH, ay, bu, eI, bv, bw, eJ, eK, eL, az, aA, eM, eN int32
	var eO, eP, eQ, eR, aB, eS, eT, eU, aa, aC, aD, eV, eW, eX, eY, eZ int32
	var e0, e1, aE, e2, bx, e3, e4, aF, e5, by, e6, e7, bz, bA, e8, e9 int32
	var fa, fb, fc, fd, aG, fe, ff, fg, fh, fi, j, k, l, n, fj, fk int32
	var fl, fm, fn, fo, aH, fp, fq, fr int32
	aI = 0
	bB = m.G1
	if bB == 2 {
		goto k
	}
	aJ = l0
	e = l1
	aK = aI
l:
	bJ = m.G1
	if bJ == 2 {
		goto m
	}
	g = aI
n:
	bQ = m.G1
	if bQ == 0 {
		goto o
	}
	c = aJ
	ad = aK
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
	s = ad
r:
	bV = m.G1
	if s != 0 {
		goto s
	}
	aM = 1
t:
	if aM != 0 {
		goto u
	}
	t = s
v:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	J = e
x:
	cw = m.G1
	if cw == 0 {
		goto y
	}
z:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	a2 = J
B:
	c4 = m.G1
	if c4 == 0 {
		goto C
	}
	a3 = a2
D:
	L = a3
	am = t
E:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	aq = L
G:
	dV = m.G1
	if dV == 0 {
		goto H
	}
	W = aq
	E = am
I:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	ar = W
K:
	d1 = m.G1
	if d1 != 0 {
		goto L
	}
	X = base.B2i32(ar < 0)
M:
	d2 = m.G1
	if d2 == 0 {
		goto N
	}
	Y = X
O:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
	H = E
Q:
	eF = m.G1
	if eF == 0 {
		goto R
	}
	bv = Y
	bw = H
S:
	eJ = m.G1
	if eJ == 0 {
		goto T
	}
	az = c
	aA = bv
U:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	fi = m.G1
	if fi == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(ab)))
	bH = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aJ = bG
	e = bI
	aK = bH
	goto l
a:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = n
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = j
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = l
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 12
	m.StepsLeft = b
	return 0
m:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	g = bP
	goto n
o:
	bR = m.G0
	ac = bR - 160
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+148)) = e
	c = ac
	ad = base.B2i32(e == 0)
	goto p
q:
	if ad != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = base.B2i32(aL&31 == 5)
	if aL&31 == 5 {
		L = e
		am = bT
		goto E
	}
d:
	bU = *(*int32)(unsafe.Add(a, _consts[59]))
	s = bU
	goto r
s:
	aM = bV
	goto t
u:
	bW = m.G1
	aN = 0
	if base.B2i32(bW == aN)|base.B2i32(g == aN) != 0 {
		goto Y
	}
	ae = s
Z:
	bZ = m.G1
	if bZ == 0 {
		goto aa
	}
ab:
	t = ae
	goto v
Y:
	m.StepsLeft = b - 1
	bX = Fn9997(m, 25246681, 7)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		j = c
		k = e
		l = s
		n = 0
		goto a
	}
	ae = bX
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[59])) = ae
	goto ab
w:
	af = 0
	b1 = m.G1
	if b1 == 2 {
		goto ac
	}
	I = e
	ag = t
	ah = af
	ai = af
	aj = e
ad:
	cb = m.G1
	cc = m.G1
	if cc == 2 {
		goto ae
	}
	aO = af
af:
	if base.B2i32(cb == 0)|base.B2i32(aO == 0) != 0 {
		goto ag
	}
	aQ = I
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aS = 1
	cv = m.G1
	if cv == aS {
		j = c
		k = e
		l = t
		n = aS
		goto a
	}
	J = aR
	goto x
ac:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 20
	b5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+16))
	I = b6
	ag = b7
	ah = b8
	ai = b9
	aj = ca
	goto ad
aj:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aP
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aj
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	aR = 0
	goto e
ae:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aO = ci
	goto af
ag:
	aP = 0
	m.StepsLeft = b - 1
	cj = Fn10900(m, I, ag, ah, ai, aj, aP)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto aj
	}
	aQ = cj
	goto ah
ai:
	aR = aQ
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	goto z
A:
	ak = 0
	cy = m.G1
	if cy == 2 {
		goto ak
	}
	K = c
	aU = ak
al:
	cF = m.G1
	if cF == 2 {
		goto am
	}
	aV = ak
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	h = aU
	aX = ak
ap:
	cN = m.G1
	if cN == 0 {
		goto aq
	}
ar:
	cP = m.G1
	aY = 0
	if base.B2i32(cP == aY)|base.B2i32(aV == aY) != 0 {
		goto as
	}
	al = h
at:
	cS = m.G1
	if cS == 0 {
		goto au
	}
av:
	aZ = al
aw:
	cT = m.G1
	if cT == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c3 = m.G1
	if c3 == 1 {
		j = c
		k = J
		l = t
		n = 2
		goto a
	}
	a2 = a1
	goto B
ak:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aT)))
	cE = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	K = cD
	aU = cE
	goto al
ay:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = K
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = h
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	a1 = 0
	goto f
am:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aV = cL
	goto an
ao:
	aW = *(*int32)(unsafe.Add(a, uint32(K)))
	h = aW
	aX = base.B2i32(aW == 0)
	goto ap
aq:
	if aX != 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if cO&31 == 5 {
		aZ = h
		goto aw
	}
g:
	goto ar
as:
	m.StepsLeft = b - 1
	cQ = Fn7669(m, h, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto ay
	}
	al = cQ
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(K))) = al
	goto av
ax:
	a1 = aZ
	goto f
C:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = c5
	goto D
F:
	N = 0
	c7 = m.G1
	if c7 == 2 {
		goto az
	}
	d = L
	a4 = N
	a5 = N
	w = N
aA:
	dg = m.G1
	if dg == 2 {
		goto aB
	}
	o = N
aC:
	dn = m.G1
	if dn == 0 {
		goto aD
	}
	P = a4
	an = a5
aE:
	dp = m.G1
	if P != 0 {
		goto aF
	}
	a8 = 1
aG:
	ao = 0
	dq = m.G1
	if base.B2i32(dq == ao)|base.B2i32(o == ao) != 0 {
		goto aH
	}
	a9 = ao
aI:
	if a9 != 0 {
		goto aJ
	}
	f = an
aK:
	dt = m.G1
	if dt != 0 {
		goto aL
	}
	Q = base.B2i32(f&-3 == 0)
aM:
	du = m.G1
	if du == 0 {
		goto aN
	}
	x = Q
	ap = w
aO:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(o == 1) != 0 {
		goto aP
	}
	y = ap
aQ:
	dy = m.G1
	if dy == 0 {
		goto aR
	}
	S = x
	T = f
aS:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(o == 2) != 0 {
		goto aT
	}
	bd = d
aU:
	i = bd
	p = S
	q = T
	r = y
c:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(o == 3) != 0 {
		goto aV
	}
	U = i
aW:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(o == 4) != 0 {
		goto aX
	}
	be = U
aY:
	dK = m.G1
	if dK == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dU = m.G1
	if dU == 1 {
		j = c
		k = L
		l = am
		n = 3
		goto a
	}
	aq = bf
	goto G
az:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(O)))
	dd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	de = *(*int32)(unsafe.Add(a, uint32(O)+8))
	df = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d = dc
	a4 = df
	a5 = de
	w = dd
	goto aA
b:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = D
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = C
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bf = 0
	goto h
aB:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	o = dm
	goto aC
aD:
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = 127
	a7 = int32(uint32(do)>>22) & a6
	P = base.B2i32(a7 != a6)
	an = a7
	goto aE
aF:
	a8 = dp
	goto aG
aH:
	a9 = a8
	goto aI
aJ:
	m.StepsLeft = b - 1
	dr = Fn4608(m, d)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		z = d
		A = P
		B = an
		C = w
		D = 0
		goto b
	}
	f = dr
	goto aK
aL:
	Q = P
	goto aM
aN:
	if Q != 0 {
		i = d
		p = Q
		q = f
		r = w
		goto c
	}
	m.StepsLeft = b - 1
	R = Fn4664(m)
	a = m.M
	b = m.StepsLeft
	if R == f {
		i = d
		p = R
		q = f
		r = w
		goto c
	}
	m.StepsLeft = b - 1
	ba = Fn4670(m)
	a = m.M
	b = m.StepsLeft
	bb = base.B2i32(ba == 0)
	if ba == 0 {
		i = d
		p = R
		q = f
		r = bb
		goto c
	}
	x = R
	ap = bb
	goto aO
aP:
	m.StepsLeft = b - 1
	dw = Fn9545(m, d)
	a = m.M
	b = m.StepsLeft
	bc = 1
	dx = m.G1
	if dx == bc {
		z = d
		A = x
		B = f
		C = ap
		D = bc
		goto b
	}
	y = dw
	goto aQ
aR:
	if y != 0 {
		i = d
		p = x
		q = f
		r = y
		goto c
	}
	m.StepsLeft = b - 1
	dz = Fn4615(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dA = Fn4615(m, x)
	a = m.M
	b = m.StepsLeft
	S = dA
	T = dz
	goto aS
aT:
	m.StepsLeft = b - 1
	dC = Fn9570(m, d, T, S)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		z = d
		A = S
		B = T
		C = y
		D = 2
		goto b
	}
	bd = dC
	goto aU
aV:
	m.StepsLeft = b - 1
	dF = Fn5445(m, i)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		z = i
		A = p
		B = q
		C = r
		D = 3
		goto b
	}
	U = dF
	goto aW
aX:
	m.StepsLeft = b - 1
	dI = Fn9578(m, U)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		z = U
		A = p
		B = q
		C = r
		D = 4
		goto b
	}
	be = dI
	goto aY
aZ:
	bf = be
	goto h
H:
	bg = c + 148
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	*(*int32)(unsafe.Add(a, uint32(bg))) = aq
	bh = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bi = bh + 16
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	dW = base.B2i32(bj&32 == 0)
	if bj&32 == 0 {
		goto a0
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = dX
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c
	W = c + 152
	E = dW
	goto I
a0:
	bk = bi
	goto a1
J:
	bl = 4
	m.StepsLeft = b - 1
	dZ = Fn10202(m, 2700, W, -1, 0, bl)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		j = c
		k = W
		l = E
		n = bl
		goto a
	}
	ar = dZ
	goto K
L:
	X = ar
	goto M
N:
	if X != 0 {
		bv = X
		bw = E
		goto S
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[60]))
	Y = d3
	goto O
P:
	as = 0
	d5 = m.G1
	if d5 == 2 {
		goto a2
	}
	at = Y
	au = 152
	Z = 27753320
	bm = as
	bn = as
a3:
	ef = m.G1
	if ef == 2 {
		goto a4
	}
	bo = as
a5:
	em = m.G1
	if em == 0 {
		goto a6
	}
	aw = bm
	ax = bn
a7:
	er = m.G1
	bq = 0
	if base.B2i32(er == bq)|base.B2i32(bo == bq) != 0 {
		goto a8
	}
	br = Z
a9:
	eu = m.G1
	if eu == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eE = m.G1
	if eE == 1 {
		j = c
		k = Y
		l = E
		n = 5
		goto a
	}
	H = bs
	goto Q
a2:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 20
	d9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(F)))
	eb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(F)+16))
	at = ea
	au = eb
	Z = ec
	bm = ee
	bn = ed
	goto a3
bb:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(G))) = at
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aw
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 20
	bs = 0
	goto i
a4:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bo = el
	goto a5
a6:
	en = m.G0
	av = en - 16
	m.G0 = av
	m.StepsLeft = b - 1
	bp = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bp
	eo = *(*int32)(unsafe.Add(a, uint32(bp+28)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+12)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep+328)))
	aw = eq
	ax = av
	goto a7
a8:
	m.StepsLeft = b - 1
	es = Fn5660(m, aw, at, au, Z)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto bb
	}
	br = es
	goto a9
ba:
	m.G0 = ax + 16
	bs = br
	goto i
R:
	bt = H + 20
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	if eG&1 == 0 {
		goto bc
	}
	ay = bt
bd:
	bu = 144
	base.MemoryCopy(m, ay, c, bu)
	eI = 1
	*(*uint8)(unsafe.Add(a, uint32(ay+bu))) = uint8(eI)
	m.G0 = c + 160
	m.StepsLeft = b
	return H
bc:
	eH = *(*int32)(unsafe.Add(a, uint32(bt)))
	ay = eH
	goto bd
T:
	eK = *(*int32)(unsafe.Add(a, _consts[20]))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+148))
	az = eL
	aA = eK
	goto U
V:
	eN = m.G1
	if eN == 2 {
		goto be
	}
	aa = 25187635
	aC = aA
	aD = az
bf:
	eV = m.G1
	if eV == 2 {
		goto bg
	}
	aE = 0
bh:
	e2 = m.G1
	bx = 0
	if base.B2i32(e2 == bx)|base.B2i32(aE == bx) != 0 {
		goto bi
	}
	aF = aa
bj:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(aE == 1) != 0 {
		goto bk
	}
bl:
	e7 = m.G1
	if e7 == 0 {
		goto bm
	}
bn:
	fh = m.G1
	if fh == 1 {
		j = az
		k = aA
		l = bw
		n = 6
		goto a
	}
	goto W
be:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aB)))
	eT = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aa = eS
	aC = eT
	aD = eU
	goto bf
j:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bA
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bz
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aD
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 12
	goto bn
bg:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	aE = e1
	goto bh
bi:
	m.StepsLeft = b - 1
	e3 = Fn5219(m, aa, aC, aD)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		bz = aa
		bA = 0
		goto j
	}
	aF = e3
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn5257(m, aF)
	a = m.M
	b = m.StepsLeft
	by = 1
	e6 = m.G1
	if e6 == by {
		bz = aF
		bA = by
		goto j
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5517(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, b2, b3, b4, b5, b6, aq, b7, b8, b9, a7, e, a8, ca, cb, cc int32
	var cd, ce, cf, cg, h, ch, ci, ar, c, N, cj, ck, cl, w, cm, a9 int32
	var cn, ba, co, cp, as, cq, x, cr, at, cs, ct, cu, cv, cw, y, cx int32
	var cy, cz, cA, cB, O, au, av, aw, ax, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, bb, bc, cK, cL, bd, cM, cN, cO, cP, cQ, cR, cS, z, cT, cU int32
	var cV, be, bf, cW, P, cX, cY, ay, cZ, c0, c1, c2, c3, bg, c4, c5 int32
	var Q, bh, c6, c7, c8, c9, da, db, dc, bi, dd, bj, n, bk, de, df int32
	var dg, bl, dh, di, az, dj, bm, dk, dl, dm, dn, do, dp, dq, bn, dr int32
	var ds, dt, bo, du, bp, dv, dw, bq, R, q, dx, S, dy, dz, dA, dB int32
	var dC, T, dD, dE, dF, dG, d, br, bs, A, dH, dI, dJ, dK, dL, dM int32
	var dN, r, dO, dP, bt, bu, U, aA, dQ, bv, aB, dR, bw, dS, dT, f int32
	var dU, V, dV, W, bx, by, B, aC, dW, dX, bz, dY, C, dZ, d0, d1 int32
	var X, Y, d2, d3, d4, bA, o, s, t, u, d5, d6, d7, Z, d8, d9 int32
	var ea, bB, eb, D, E, F, G, H, ec, ed, ee, ef, eg, eh, aa, ei int32
	var ej, ek, bC, el, aD, em, aE, ab, en, ac, eo, ep, eq, er, es, aF int32
	var et, eu, ev, I, bD, bE, ew, ex, ey, ez, eA, eB, eC, J, eD, eE int32
	var bF, bG, p, bH, K, eF, eG, eH, bI, eI, eJ, aG, eK, ad, eL, L int32
	var eM, eN, bJ, eO, ae, eP, bK, eQ, af, eR, eS, eT, aH, eU, aI, eV int32
	var eW, eX, ag, ah, ai, eY, eZ, e0, e1, e2, e3, aJ, e4, e5, e6, bL int32
	var e7, aK, e8, aj, e9, fa, fb, aL, fc, ak, fd, fe, aM, ff, bM, al int32
	var aN, fg, aO, fh, fi, fj, fk, fl, aP, fm, fn, fo, am, bN, bO, fp int32
	var fq, fr, fs, ft, fu, fv, aQ, fw, fx, g, aR, fy, fz, an, v, aS int32
	var fA, bP, fB, fC, aT, fD, ao, aU, fE, fF, bQ, fG, bR, fH, bS, bT int32
	var bU, fI, fJ, fK, fL, fM, fN, aV, fO, fP, fQ, bV, fR, aW, fS, bW int32
	var bX, fT, fU, fV, aX, aY, fW, fX, fY, fZ, f0, f1, aZ, f2, f3, f4 int32
	var ap, a0, a1, f5, f6, f7, f8, f9, ga, gb, a2, gc, bY, gd, ge, a3 int32
	var gf, bZ, gg, gh, b0, b1, gi, gj, gk, gl, gm, gn, a4, gp, gq, gr int32
	var gs, gt, i, j, k, l, gu, gv, gw, gx, gy, gz, a5, gA, gB, gC int32
	a6 = 0
	b2 = m.G1
	if b2 == 2 {
		goto o
	}
	a7 = l0
	e = l1
	a8 = a6
p:
	ca = m.G1
	if ca == 2 {
		goto q
	}
	h = a6
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	c = a7
	N = a8
t:
	cj = m.G1
	if cj == 0 {
		goto u
	}
	w = N
v:
	cm = m.G1
	if w != 0 {
		goto w
	}
	a9 = 1
x:
	if a9 != 0 {
		goto y
	}
	x = w
z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	P = e
B:
	cX = m.G1
	if cX == 0 {
		goto C
	}
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	bp = P
F:
	dv = m.G1
	if dv == 0 {
		goto G
	}
	bq = bp
H:
	R = bq
	q = x
I:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	aD = R
K:
	em = m.G1
	if em == 0 {
		goto L
	}
	ab = aD
M:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(h == 4) != 0 {
		goto N
	}
	aK = ab
O:
	e8 = m.G1
	if e8 == 0 {
		goto P
	}
	aj = aK
Q:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(h == 5) != 0 {
		goto R
	}
	aL = aj
S:
	fc = m.G1
	if fc != 0 {
		goto T
	}
	ak = base.B2i32(aL == -1)
U:
	fd = m.G1
	if fd == 0 {
		goto V
	}
	al = ak
	aN = q
W:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
	aW = al
Y:
	fS = m.G1
	if fS == 0 {
		goto Z
	}
	bW = aW
	bX = aN
aa:
	fT = m.G1
	if fT == 0 {
		goto ab
	}
	aX = c
	aY = bW
ac:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(h == 7) != 0 {
		goto ad
	}
ae:
	gt = m.G1
	if gt == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	a7 = b7
	e = b9
	a8 = b8
	goto p
a:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = l
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = i
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = k
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 12
	m.StepsLeft = b
	return 0
q:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	h = cg
	goto r
s:
	ci = m.G0
	ar = ci - 160
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+148)) = e
	c = ar
	N = base.B2i32(e == 0)
	goto t
u:
	if N != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if ck&31 == 5 {
		R = e
		q = N
		goto I
	}
e:
	cl = *(*int32)(unsafe.Add(a, _consts[59]))
	w = cl
	goto v
w:
	a9 = cm
	goto x
y:
	cn = m.G1
	ba = 0
	if base.B2i32(cn == ba)|base.B2i32(h == ba) != 0 {
		goto ag
	}
	as = w
ah:
	cq = m.G1
	if cq == 0 {
		goto ai
	}
aj:
	x = as
	goto z
ag:
	m.StepsLeft = b - 1
	co = Fn9997(m, 25246681, 7)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		i = c
		j = e
		k = w
		l = 0
		goto a
	}
	as = co
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[59])) = as
	goto aj
A:
	at = 0
	cs = m.G1
	if cs == 2 {
		goto ak
	}
	O = e
	au = x
	av = at
	aw = at
	ax = e
al:
	cC = m.G1
	cD = m.G1
	if cD == 2 {
		goto am
	}
	bb = at
an:
	if base.B2i32(cC == 0)|base.B2i32(bb == 0) != 0 {
		goto ao
	}
	bd = O
ap:
	cM = m.G1
	if cM == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bf = 1
	cW = m.G1
	if cW == bf {
		i = c
		j = e
		k = x
		l = bf
		goto a
	}
	P = be
	goto B
ak:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 20
	cw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(y)))
	cy = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	O = cx
	au = cy
	av = cz
	aw = cA
	ax = cB
	goto al
ar:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = bc
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(z))) = O
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ax
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
	be = 0
	goto f
am:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	bb = cJ
	goto an
ao:
	bc = 0
	m.StepsLeft = b - 1
	cK = Fn10900(m, O, au, av, aw, ax, bc)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto ar
	}
	bd = cK
	goto ap
aq:
	be = bd
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto D
E:
	ay = 0
	cZ = m.G1
	if cZ == 2 {
		goto as
	}
	Q = c
	bh = ay
at:
	c6 = m.G1
	if c6 == 2 {
		goto au
	}
	bi = ay
av:
	dd = m.G1
	if dd == 0 {
		goto aw
	}
	n = bh
	bk = ay
ax:
	de = m.G1
	if de == 0 {
		goto ay
	}
az:
	dg = m.G1
	bl = 0
	if base.B2i32(dg == bl)|base.B2i32(bi == bl) != 0 {
		goto aA
	}
	az = n
aB:
	dj = m.G1
	if dj == 0 {
		goto aC
	}
aD:
	bm = az
aE:
	dk = m.G1
	if dk == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	du = m.G1
	if du == 1 {
		i = c
		j = P
		k = x
		l = 2
		goto a
	}
	bp = bo
	goto F
as:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Q = c4
	bh = c5
	goto at
aG:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = Q
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = n
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	bo = 0
	goto g
au:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bi = dc
	goto av
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	n = bj
	bk = base.B2i32(bj == 0)
	goto ax
ay:
	if bk != 0 {
		goto h
	}
	if n&3 != 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	if df&31 == 5 {
		bm = n
		goto aE
	}
h:
	goto az
aA:
	m.StepsLeft = b - 1
	dh = Fn7669(m, n, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aG
	}
	az = dh
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(Q))) = az
	goto aD
aF:
	bo = bm
	goto g
G:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = dw
	goto H
J:
	S = 0
	dy = m.G1
	if dy == 2 {
		goto aH
	}
	d = R
	br = S
	bs = S
	A = S
aI:
	dH = m.G1
	if dH == 2 {
		goto aJ
	}
	r = S
aK:
	dO = m.G1
	if dO == 0 {
		goto aL
	}
	U = br
	aA = bs
aM:
	dQ = m.G1
	if U != 0 {
		goto aN
	}
	bv = 1
aO:
	aB = 0
	dR = m.G1
	if base.B2i32(dR == aB)|base.B2i32(r == aB) != 0 {
		goto aP
	}
	bw = aB
aQ:
	if bw != 0 {
		goto aR
	}
	f = aA
aS:
	dU = m.G1
	if dU != 0 {
		goto aT
	}
	V = base.B2i32(f&-3 == 0)
aU:
	dV = m.G1
	if dV == 0 {
		goto aV
	}
	B = V
	aC = A
aW:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(r == 1) != 0 {
		goto aX
	}
	C = aC
aY:
	dZ = m.G1
	if dZ == 0 {
		goto aZ
	}
	X = B
	Y = f
a0:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(r == 2) != 0 {
		goto a1
	}
	bA = d
a2:
	o = bA
	s = X
	t = Y
	u = C
c:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(r == 3) != 0 {
		goto a3
	}
	Z = o
a4:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(r == 4) != 0 {
		goto a5
	}
	bB = Z
a6:
	eb = m.G1
	if eb == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	el = m.G1
	if el == 1 {
		i = c
		j = R
		k = q
		l = 3
		goto a
	}
	aD = bC
	goto K
aH:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(T)))
	dE = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d = dD
	br = dG
	bs = dF
	A = dE
	goto aI
b:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = H
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = D
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = G
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 16
	bC = 0
	goto i
aJ:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	r = dN
	goto aK
aL:
	dP = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = 127
	bu = int32(uint32(dP)>>22) & bt
	U = base.B2i32(bu != bt)
	aA = bu
	goto aM
aN:
	bv = dQ
	goto aO
aP:
	bw = bv
	goto aQ
aR:
	m.StepsLeft = b - 1
	dS = Fn4608(m, d)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		D = d
		E = U
		F = aA
		G = A
		H = 0
		goto b
	}
	f = dS
	goto aS
aT:
	V = U
	goto aU
aV:
	if V != 0 {
		o = d
		s = V
		t = f
		u = A
		goto c
	}
	m.StepsLeft = b - 1
	W = Fn4664(m)
	a = m.M
	b = m.StepsLeft
	if W == f {
		o = d
		s = W
		t = f
		u = A
		goto c
	}
	m.StepsLeft = b - 1
	bx = Fn4670(m)
	a = m.M
	b = m.StepsLeft
	by = base.B2i32(bx == 0)
	if bx == 0 {
		o = d
		s = W
		t = f
		u = by
		goto c
	}
	B = W
	aC = by
	goto aW
aX:
	m.StepsLeft = b - 1
	dX = Fn9545(m, d)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dY = m.G1
	if dY == bz {
		D = d
		E = B
		F = f
		G = aC
		H = bz
		goto b
	}
	C = dX
	goto aY
aZ:
	if C != 0 {
		o = d
		s = B
		t = f
		u = C
		goto c
	}
	m.StepsLeft = b - 1
	d0 = Fn4615(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d1 = Fn4615(m, B)
	a = m.M
	b = m.StepsLeft
	X = d1
	Y = d0
	goto a0
a1:
	m.StepsLeft = b - 1
	d3 = Fn9570(m, d, Y, X)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		D = d
		E = X
		F = Y
		G = C
		H = 2
		goto b
	}
	bA = d3
	goto a2
a3:
	m.StepsLeft = b - 1
	d6 = Fn5445(m, o)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		D = o
		E = s
		F = t
		G = u
		H = 3
		goto b
	}
	Z = d6
	goto a4
a5:
	m.StepsLeft = b - 1
	d9 = Fn9578(m, Z)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		D = Z
		E = s
		F = t
		G = u
		H = 4
		goto b
	}
	bB = d9
	goto a6
a7:
	bC = bB
	goto i
L:
	aE = c + 148
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	ab = aE
	goto M
N:
	ac = 0
	eo = m.G1
	if eo == 2 {
		goto a8
	}
	I = ab
	bD = ac
	bE = ac
a9:
	ew = m.G1
	if ew == 2 {
		goto ba
	}
	J = ac
bb:
	eD = m.G1
	if eD == 0 {
		goto bc
	}
	p = bD
	bH = ac
	K = bE
bd:
	eF = m.G1
	if eF == 0 {
		goto be
	}
bf:
	eH = m.G1
	bI = 0
	if base.B2i32(eH == bI)|base.B2i32(J == bI) != 0 {
		goto bg
	}
	aG = p
bh:
	eK = m.G1
	if eK == 0 {
		goto bi
	}
bj:
	ad = aG
bk:
	eL = m.G1
	if eL != 0 {
		goto bl
	}
	L = K + 12
bm:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(J == 1) != 0 {
		goto bn
	}
	ae = ad
bo:
	eP = m.G1
	if eP == 0 {
		goto bp
	}
	af = ae
bq:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(J == 2) != 0 {
		goto br
	}
bs:
	eT = m.G1
	if eT == 0 {
		goto bt
	}
	aH = af
bu:
	eU = m.G1
	if eU == 0 {
		goto bv
	}
	aI = aH
bw:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(J == 3) != 0 {
		goto bx
	}
by:
	eX = m.G1
	if eX == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e7 = m.G1
	if e7 == 1 {
		i = c
		j = ab
		k = q
		l = 4
		goto a
	}
	aK = bL
	goto O
a8:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 12
	es = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(aF)))
	eu = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	I = et
	bD = eu
	bE = ev
	goto a9
d:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ai
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ag
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = K
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 12
	bL = 0
	goto j
ba:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	J = eC
	goto bb
bc:
	eE = m.G0
	bF = eE - 16
	m.G0 = bF
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	p = bG
	bH = base.B2i32(bG == 0)
	K = bF
	goto bd
be:
	if bH != 0 {
		goto k
	}
	if p&3 != 0 {
		goto k
	}
	eG = *(*int32)(unsafe.Add(a, uint32(p)))
	if eG&31 == 5 {
		ad = p
		goto bk
	}
k:
	goto bf
bg:
	m.StepsLeft = b - 1
	eI = Fn7669(m, p, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		ag = I
		ah = p
		ai = 0
		goto d
	}
	aG = eI
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(I))) = aG
	goto bj
bl:
	L = I
	goto bm
bn:
	m.StepsLeft = b - 1
	eN = Fn9629(m, ad, L)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	eO = m.G1
	if eO == bJ {
		ag = L
		ah = ad
		ai = bJ
		goto d
	}
	ae = eN
	goto bo
bp:
	if ae != 0 {
		aH = ae
		goto bu
	}
	bK = *(*int32)(unsafe.Add(a, _consts[6]))
	eQ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if eQ != 0 {
		aI = bK
		goto bw
	}
	af = bK
	goto bq
br:
	m.StepsLeft = b - 1
	Fn5083(m, af, 25258182, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		ag = L
		ah = af
		ai = 2
		goto d
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	m.G0 = K + 16
	bL = aH
	goto j
bx:
	m.StepsLeft = b - 1
	Fn5083(m, aI, 25221152, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		ag = L
		ah = aI
		ai = 3
		goto d
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c
	aj = c + 152
	goto Q
R:
	m.StepsLeft = b - 1
	fa = Fn10202(m, 2811, aj, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		i = c
		j = aj
		k = q
		l = 5
		goto a
	}
	aL = fa
	goto S
T:
	ak = aL
	goto U
V:
	if ak != 0 {
		bW = ak
		bX = q
		goto aa
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aM = fe&61440 - 4096
	if uint32(aM) <= 49151 {
		goto bA
	}
	bM = 25227133
bB:
	al = bM
	aN = aM
	goto W
bA:
	ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>10))+uint32(_consts[61])))
	bM = ff
	goto bB
X:
	aO = 0
	fh = m.G1
	if fh == 2 {
		goto bC
	}
	am = al
	bN = aO
	bO = aO
bD:
	fp = m.G1
	if fp == 2 {
		goto bE
	}
	aQ = aO
bF:
	fw = m.G1
	if fw == 0 {
		goto bG
	}
	an = am
	v = bN
	aS = bO
bH:
	fA = m.G1
	bP = 0
	if base.B2i32(fA == bP)|base.B2i32(aQ == bP) != 0 {
		goto bI
	}
	aT = an
bJ:
	fD = m.G1
	if fD == 0 {
		goto bK
	}
	ao = aT
	aU = aS
bL:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(aQ == 1) != 0 {
		goto bM
	}
	bR = ao
bN:
	fH = m.G1
	if fH == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fR = m.G1
	if fR == 1 {
		i = c
		j = al
		k = aN
		l = 6
		goto a
	}
	aW = bV
	goto Y
bC:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 12
	fl = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(aP)))
	fn = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	am = fm
	bN = fo
	bO = fn
	goto bD
m:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = bU
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bS
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = bT
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 12
	bV = 0
	goto l
bE:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	aQ = fv
	goto bF
bG:
	fx = m.G0
	g = fx - 32
	m.G0 = g
	m.StepsLeft = b - 1
	aR = Fn12728(m, am)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aR
	fy = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fy
	fz = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+30)) = uint16(fz)
	an = g + 4
	v = g
	aS = aR
	goto bH
bI:
	m.StepsLeft = b - 1
	fB = Fn9528(m, an)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		bS = an
		bT = aS
		bU = 0
		goto m
	}
	aT = fB
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = aT
	ao = v + 4
	aU = v + 30
	goto bL
bM:
	m.StepsLeft = b - 1
	fF = Fn9502(m, 28512176, ao, aU)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	fG = m.G1
	if fG == bQ {
		bS = ao
		bT = aU
		bU = bQ
		goto m
	}
	bR = fF
	goto bN
bO:
	m.G0 = v + 32
	bV = bR
	goto l
Z:
	m.G0 = c + 160
	m.StepsLeft = b
	return aW
ab:
	fU = *(*int32)(unsafe.Add(a, _consts[20]))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+148))
	aX = fV
	aY = fU
	goto ac
ad:
	fX = m.G1
	if fX == 2 {
		goto bP
	}
	ap = 25265211
	a0 = aY
	a1 = aX
bQ:
	f5 = m.G1
	if f5 == 2 {
		goto bR
	}
	a2 = 0
bS:
	gc = m.G1
	bY = 0
	if base.B2i32(gc == bY)|base.B2i32(a2 == bY) != 0 {
		goto bT
	}
	a3 = ap
bU:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(a2 == 1) != 0 {
		goto bV
	}
bW:
	gh = m.G1
	if gh == 0 {
		goto bX
	}
bY:
	gs = m.G1
	if gs == 1 {
		i = aX
		j = aY
		k = bX
		l = 7
		goto a
	}
	goto ae
bP:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 12
	f1 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	f3 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ap = f2
	a0 = f3
	a1 = f4
	goto bQ
n:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = b1
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = b0
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a1
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 12
	goto bY
bR:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	a2 = gb
	goto bS
bT:
	m.StepsLeft = b - 1
	gd = Fn5219(m, ap, a0, a1)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		b0 = ap
		b1 = 0
		goto n
	}
	a3 = gd
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn5257(m, a3)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	gg = m.G1
	if gg == bZ {
		b0 = a3
		b1 = bZ
		goto n
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, bI, bJ, bK, bL, bM, O, bN, bO, bP, aV, e, r, bQ, bR, bS int32
	var bT, bU, bV, bW, g, bX, bY, ap, c, aW, bZ, aX, b0, aY, b1, aZ int32
	var b2, P, b3, b4, b5, w, b6, a0, b7, b8, a1, b9, aq, ca, x, cb int32
	var ar, cc, cd, ce, cf, cg, y, ch, ci, cj, ck, cl, Q, as, at, au int32
	var av, cm, cn, co, cp, cq, cr, cs, ct, a2, a3, cu, cv, a4, cw, cx int32
	var cy, cz, cA, cB, cC, z, cD, cE, cF, a5, cG, aw, cH, R, cI, ax int32
	var cJ, cK, cL, cM, cN, a6, cO, cP, S, a7, cQ, cR, cS, cT, cU, cV int32
	var cW, a8, cX, a9, o, ba, cY, cZ, c0, bb, c1, c2, ay, c3, bc, c4 int32
	var c5, c6, c7, c8, c9, da, bd, db, dc, dd, be, de, bf, df, dg, bg int32
	var T, A, dh, U, di, dj, dk, dl, dm, V, dn, do, dp, dq, d, bh int32
	var bi, B, dr, ds, dt, du, dv, dw, dx, s, dy, dz, bj, bk, W, az int32
	var dA, bl, aA, dB, bm, dC, dD, f, dE, X, dF, Y, bn, bo, C, aB int32
	var dG, dH, bp, dI, D, dJ, dK, dL, Z, aa, dM, dN, dO, bq, p, t int32
	var u, v, dP, dQ, dR, ab, dS, dT, dU, br, dV, E, F, G, H, I int32
	var dW, dX, dY, dZ, d0, d1, ac, d2, d3, d4, bs, d5, aC, d6, aD, ad int32
	var d7, ae, d8, d9, ea, eb, ec, aE, ed, ee, ef, J, bt, bu, eg, eh int32
	var ei, ej, ek, el, em, K, en, eo, bv, bw, q, bx, L, ep, eq, er int32
	var by, es, et, aF, eu, af, ev, N, ew, ex, bz, ey, ag, ez, bA, eA int32
	var ah, eB, eC, eD, aG, eE, aH, eF, eG, eH, ai, aj, ak, eI, eJ, eK int32
	var eL, eM, eN, aI, eO, eP, eQ, bB, eR, aJ, eS, al, eT, eU, eV, aK int32
	var eW, aL, eX, eY, eZ, am, aM, e0, e1, e2, e3, e4, e5, aN, e6, e7 int32
	var e8, an, aO, aP, e9, fa, fb, fc, fd, fe, ff, aQ, fg, bC, fh, fi int32
	var aR, fj, bD, fk, fl, bE, bF, fm, fn, fo, fp, fq, fr, aS, fs, ft int32
	var fu, fv, fw, bG, fx, i, j, k, l, fy, fz, fA, fB, fC, fD, ao int32
	var fE, fF, fG int32
	var fH, aT, fI, bH, h, n int64
	aU = 0
	bI = m.G1
	if bI == 2 {
		goto m
	}
	aV = l0
	e = l1
	r = l2
	aT = 0
n:
	bQ = m.G1
	if bQ == 2 {
		goto o
	}
	g = aU
p:
	bX = m.G1
	if bX != 0 {
		goto q
	}
	bY = m.G0
	ap = bY - 32
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = e
	c = ap
	aW = base.B2i32(r&1 == 0)
r:
	bZ = m.G1
	if aW|bZ == 0 {
		goto s
	}
	b0 = m.G1
	aY = 0
	if base.B2i32(b0 == aY)|base.B2i32(g == aY) != 0 {
		goto t
	}
	bH = aT
u:
	aZ = r
	h = bH
v:
	b2 = m.G1
	if b2 == 0 {
		goto w
	}
	P = aZ
x:
	b3 = m.G1
	if b3 == 0 {
		goto y
	}
	w = P
z:
	b6 = m.G1
	if w != 0 {
		goto A
	}
	a0 = 1
B:
	if a0 != 0 {
		goto C
	}
	x = w
D:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	aw = e
F:
	cH = m.G1
	if cH == 0 {
		goto G
	}
	R = aw
H:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	bf = R
J:
	df = m.G1
	if df == 0 {
		goto K
	}
	bg = bf
L:
	T = bg
	A = x
M:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
	aC = T
O:
	d6 = m.G1
	if d6 == 0 {
		goto P
	}
	ad = aC
Q:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	aJ = ad
S:
	eS = m.G1
	if eS == 0 {
		goto T
	}
	al = aJ
U:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
	aK = al
W:
	eW = m.G1
	if eW != 0 {
		goto X
	}
	aL = base.B2i32(0 <= aK)
Y:
	eX = m.G1
	if eX == 0 {
		goto Z
	}
	am = c
	aM = aL
aa:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
ac:
	fw = m.G1
	if fw == 0 {
		goto ad
	}
	bG = am
ae:
	fx = m.G1
	if fx == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 20
	bM = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	bO = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fH = *(*int64)(unsafe.Add(a, uint32(O)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aV = bN
	e = bP
	r = bO
	aT = fH
	goto n
a:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = l
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = i
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(ao)+12)) = n
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 20
	m.StepsLeft = b
	return 0
o:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	g = bW
	goto p
q:
	c = aV
	aW = aU
	goto r
s:
	aX = r >> 1
	aZ = aX
	h = base.I64_extend_i32_s(aX)
	goto v
t:
	m.StepsLeft = b - 1
	fI = Fn7482(m, r)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		i = c
		j = e
		k = r
		n = aT
		l = 0
		goto a
	}
	bH = fI
	goto u
w:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	P = base.B2i32(e == 0)
	goto x
y:
	if P != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b4&31 == 5 {
		T = e
		A = P
		goto M
	}
e:
	b5 = *(*int32)(unsafe.Add(a, _consts[59]))
	w = b5
	goto z
A:
	a0 = b6
	goto B
C:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(g == 1) != 0 {
		goto ag
	}
	aq = w
ah:
	ca = m.G1
	if ca == 0 {
		goto ai
	}
aj:
	x = aq
	goto D
ag:
	m.StepsLeft = b - 1
	b8 = Fn9997(m, 25246681, 7)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	b9 = m.G1
	if b9 == a1 {
		i = c
		j = e
		k = w
		n = h
		l = a1
		goto a
	}
	aq = b8
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[59])) = aq
	goto aj
E:
	ar = 0
	cc = m.G1
	if cc == 2 {
		goto ak
	}
	Q = e
	as = x
	at = ar
	au = ar
	av = e
al:
	cm = m.G1
	cn = m.G1
	if cn == 2 {
		goto am
	}
	a2 = ar
an:
	if base.B2i32(cm == 0)|base.B2i32(a2 == 0) != 0 {
		goto ao
	}
	a4 = Q
ap:
	cw = m.G1
	if cw == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cG = m.G1
	if cG == 1 {
		i = c
		j = e
		k = x
		n = h
		l = 2
		goto a
	}
	aw = a5
	goto F
ak:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(y)))
	ci = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Q = ch
	as = ci
	at = cj
	au = ck
	av = cl
	goto al
ar:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = a3
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = av
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 20
	a5 = 0
	goto f
am:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	a2 = ct
	goto an
ao:
	a3 = 0
	m.StepsLeft = b - 1
	cu = Fn10900(m, Q, as, at, au, av, a3)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto ar
	}
	a4 = cu
	goto ap
aq:
	a5 = a4
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aw
	R = c + 28
	goto H
I:
	ax = 0
	cJ = m.G1
	if cJ == 2 {
		goto as
	}
	S = R
	a7 = ax
at:
	cQ = m.G1
	if cQ == 2 {
		goto au
	}
	a8 = ax
av:
	cX = m.G1
	if cX == 0 {
		goto aw
	}
	o = a7
	ba = ax
ax:
	cY = m.G1
	if cY == 0 {
		goto ay
	}
az:
	c0 = m.G1
	bb = 0
	if base.B2i32(c0 == bb)|base.B2i32(a8 == bb) != 0 {
		goto aA
	}
	ay = o
aB:
	c3 = m.G1
	if c3 == 0 {
		goto aC
	}
aD:
	bc = ay
aE:
	c4 = m.G1
	if c4 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	de = m.G1
	if de == 1 {
		i = c
		j = R
		k = x
		n = h
		l = 3
		goto a
	}
	bf = be
	goto J
as:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(a6)))
	cP = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	S = cO
	a7 = cP
	goto at
aG:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = S
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = o
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	be = 0
	goto g
au:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a8 = cW
	goto av
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(S)))
	o = a9
	ba = base.B2i32(a9 == 0)
	goto ax
ay:
	if ba != 0 {
		goto h
	}
	if o&3 != 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if cZ&31 == 5 {
		bc = o
		goto aE
	}
h:
	goto az
aA:
	m.StepsLeft = b - 1
	c1 = Fn7669(m, o, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto aG
	}
	ay = c1
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(S))) = ay
	goto aD
aF:
	be = bc
	goto g
K:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = dg
	goto L
N:
	U = 0
	di = m.G1
	if di == 2 {
		goto aH
	}
	d = T
	bh = U
	bi = U
	B = U
aI:
	dr = m.G1
	if dr == 2 {
		goto aJ
	}
	s = U
aK:
	dy = m.G1
	if dy == 0 {
		goto aL
	}
	W = bh
	az = bi
aM:
	dA = m.G1
	if W != 0 {
		goto aN
	}
	bl = 1
aO:
	aA = 0
	dB = m.G1
	if base.B2i32(dB == aA)|base.B2i32(s == aA) != 0 {
		goto aP
	}
	bm = aA
aQ:
	if bm != 0 {
		goto aR
	}
	f = az
aS:
	dE = m.G1
	if dE != 0 {
		goto aT
	}
	X = base.B2i32(f&-3 == 0)
aU:
	dF = m.G1
	if dF == 0 {
		goto aV
	}
	C = X
	aB = B
aW:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(s == 1) != 0 {
		goto aX
	}
	D = aB
aY:
	dJ = m.G1
	if dJ == 0 {
		goto aZ
	}
	Z = C
	aa = f
a0:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(s == 2) != 0 {
		goto a1
	}
	bq = d
a2:
	p = bq
	t = Z
	u = aa
	v = D
c:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(s == 3) != 0 {
		goto a3
	}
	ab = p
a4:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(s == 4) != 0 {
		goto a5
	}
	br = ab
a6:
	dV = m.G1
	if dV == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d5 = m.G1
	if d5 == 1 {
		i = c
		j = T
		k = A
		n = h
		l = 4
		goto a
	}
	aC = bs
	goto O
aH:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 16
	dm = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(V)))
	do = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d = dn
	bh = dq
	bi = dp
	B = do
	goto aI
b:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = I
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = E
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = H
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	bs = 0
	goto i
aJ:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	s = dx
	goto aK
aL:
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = 127
	bk = int32(uint32(dz)>>22) & bj
	W = base.B2i32(bk != bj)
	az = bk
	goto aM
aN:
	bl = dA
	goto aO
aP:
	bm = bl
	goto aQ
aR:
	m.StepsLeft = b - 1
	dC = Fn4608(m, d)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		E = d
		F = W
		G = az
		H = B
		I = 0
		goto b
	}
	f = dC
	goto aS
aT:
	X = W
	goto aU
aV:
	if X != 0 {
		p = d
		t = X
		u = f
		v = B
		goto c
	}
	m.StepsLeft = b - 1
	Y = Fn4664(m)
	a = m.M
	b = m.StepsLeft
	if Y == f {
		p = d
		t = Y
		u = f
		v = B
		goto c
	}
	m.StepsLeft = b - 1
	bn = Fn4670(m)
	a = m.M
	b = m.StepsLeft
	bo = base.B2i32(bn == 0)
	if bn == 0 {
		p = d
		t = Y
		u = f
		v = bo
		goto c
	}
	C = Y
	aB = bo
	goto aW
aX:
	m.StepsLeft = b - 1
	dH = Fn9545(m, d)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dI = m.G1
	if dI == bp {
		E = d
		F = C
		G = f
		H = aB
		I = bp
		goto b
	}
	D = dH
	goto aY
aZ:
	if D != 0 {
		p = d
		t = C
		u = f
		v = D
		goto c
	}
	m.StepsLeft = b - 1
	dK = Fn4615(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dL = Fn4615(m, C)
	a = m.M
	b = m.StepsLeft
	Z = dL
	aa = dK
	goto a0
a1:
	m.StepsLeft = b - 1
	dN = Fn9570(m, d, aa, Z)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		E = d
		F = Z
		G = aa
		H = D
		I = 2
		goto b
	}
	bq = dN
	goto a2
a3:
	m.StepsLeft = b - 1
	dQ = Fn5445(m, p)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		E = p
		F = t
		G = u
		H = v
		I = 3
		goto b
	}
	ab = dQ
	goto a4
a5:
	m.StepsLeft = b - 1
	dT = Fn9578(m, ab)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		E = ab
		F = t
		G = u
		H = v
		I = 4
		goto b
	}
	br = dT
	goto a6
a7:
	bs = br
	goto i
P:
	aD = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	ad = aD
	goto Q
R:
	ae = 0
	d8 = m.G1
	if d8 == 2 {
		goto a8
	}
	J = ad
	bt = ae
	bu = ae
a9:
	eg = m.G1
	if eg == 2 {
		goto ba
	}
	K = ae
bb:
	en = m.G1
	if en == 0 {
		goto bc
	}
	q = bt
	bx = ae
	L = bu
bd:
	ep = m.G1
	if ep == 0 {
		goto be
	}
bf:
	er = m.G1
	by = 0
	if base.B2i32(er == by)|base.B2i32(K == by) != 0 {
		goto bg
	}
	aF = q
bh:
	eu = m.G1
	if eu == 0 {
		goto bi
	}
bj:
	af = aF
bk:
	ev = m.G1
	if ev != 0 {
		goto bl
	}
	N = L + 12
bm:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(K == 1) != 0 {
		goto bn
	}
	ag = af
bo:
	ez = m.G1
	if ez == 0 {
		goto bp
	}
	ah = ag
bq:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(K == 2) != 0 {
		goto br
	}
bs:
	eD = m.G1
	if eD == 0 {
		goto bt
	}
	aG = ah
bu:
	eE = m.G1
	if eE == 0 {
		goto bv
	}
	aH = aG
bw:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(K == 3) != 0 {
		goto bx
	}
by:
	eH = m.G1
	if eH == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eR = m.G1
	if eR == 1 {
		i = c
		j = ad
		k = A
		n = h
		l = 5
		goto a
	}
	aJ = bB
	goto S
a8:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	ee = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	J = ed
	bt = ee
	bu = ef
	goto a9
d:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ak
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = ai
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = L
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 12
	bB = 0
	goto j
ba:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	K = em
	goto bb
bc:
	eo = m.G0
	bv = eo - 16
	m.G0 = bv
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	q = bw
	bx = base.B2i32(bw == 0)
	L = bv
	goto bd
be:
	if bx != 0 {
		goto k
	}
	if q&3 != 0 {
		goto k
	}
	eq = *(*int32)(unsafe.Add(a, uint32(q)))
	if eq&31 == 5 {
		af = q
		goto bk
	}
k:
	goto bf
bg:
	m.StepsLeft = b - 1
	es = Fn7669(m, q, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		ai = J
		aj = q
		ak = 0
		goto d
	}
	aF = es
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(J))) = aF
	goto bj
bl:
	N = J
	goto bm
bn:
	m.StepsLeft = b - 1
	ex = Fn9629(m, af, N)
	a = m.M
	b = m.StepsLeft
	bz = 1
	ey = m.G1
	if ey == bz {
		ai = N
		aj = af
		ak = bz
		goto d
	}
	ag = ex
	goto bo
bp:
	if ag != 0 {
		aG = ag
		goto bu
	}
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	eA = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if eA != 0 {
		aH = bA
		goto bw
	}
	ah = bA
	goto bq
br:
	m.StepsLeft = b - 1
	Fn5083(m, ah, 25258182, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		ai = N
		aj = ah
		ak = 2
		goto d
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	m.G0 = L + 16
	bB = aG
	goto j
bx:
	m.StepsLeft = b - 1
	Fn5083(m, aH, 25221152, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		ai = N
		aj = aH
		ak = 3
		goto d
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aJ
	al = c + 8
	goto U
V:
	m.StepsLeft = b - 1
	eU = Fn10202(m, 2818, al, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		i = c
		j = al
		k = A
		n = h
		l = 6
		goto a
	}
	aK = eU
	goto W
X:
	aL = aK
	goto Y
Z:
	if aL != 0 {
		bG = c
		goto ae
	}
	eY = *(*int32)(unsafe.Add(a, _consts[20]))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	am = eZ
	aM = eY
	goto aa
ab:
	e1 = m.G1
	if e1 == 2 {
		goto bA
	}
	an = 25261373
	aO = aM
	aP = am
bB:
	e9 = m.G1
	if e9 == 2 {
		goto bC
	}
	aQ = 0
bD:
	fg = m.G1
	bC = 0
	if base.B2i32(fg == bC)|base.B2i32(aQ == bC) != 0 {
		goto bE
	}
	aR = an
bF:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(aQ == 1) != 0 {
		goto bG
	}
bH:
	fl = m.G1
	if fl == 0 {
		goto bI
	}
bJ:
	fv = m.G1
	if fv == 1 {
		i = am
		j = aM
		k = A
		n = h
		l = 7
		goto a
	}
	goto ac
bA:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 12
	e5 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	an = e6
	aO = e7
	aP = e8
	goto bB
l:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = bF
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bE
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aP
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 12
	goto bJ
bC:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	aQ = ff
	goto bD
bE:
	m.StepsLeft = b - 1
	fh = Fn5219(m, an, aO, aP)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		bE = an
		bF = 0
		goto l
	}
	aR = fh
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn5257(m, aR)
	a = m.M
	b = m.StepsLeft
	bD = 1
	fk = m.G1
	if fk == bD {
		bE = aR
		bF = bD
		goto l
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.G0 = bG + 32
	m.StepsLeft = b
	return 1
}
func Fn6437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bg, bh, bi, bj, bk, j, bl, bm, bn, bo, bp, h, c, aw, ax int32
	var S, bq, br, bs, bt, bu, bv, bw, o, bx, by, T, ay, az, d, E int32
	var bz, U, bA, r, F, bB, V, aA, bC, bD, G, f, e, bE, aB, aC int32
	var aD, W, bF, aE, bG, X, bH, H, bI, aF, aG, aH, Y, bJ, aI, bK int32
	var Z, bL, aJ, I, s, bM, aa, bN, bO, bP, bQ, bR, p, bS, bT, bU int32
	var bV, bW, bX, ab, ac, ad, J, aK, aL, bY, bZ, b0, b1, b2, b3, b4 int32
	var aM, b5, b6, ae, aN, af, ag, b7, aO, b8, b9, aP, ca, cb, cc, cd int32
	var ce, cf, cg, q, ch, ci, cj, aQ, ck, aR, cl, K, aS, cm, cn, aT int32
	var co, cp, cq, cr, cs, ah, ct, aU, cu, cv, cw, cx, cy, cz, cA, aV int32
	var cB, aW, cC, L, cD, aX, aY, cE, cF, g, cG, aZ, a0, a1, cH, a2 int32
	var cI, cJ, cK, cL, cM, cN, cO, ai, cP, cQ, cR, aj, cS, a3, ak, cT int32
	var N, al, am, an, cU, a4, cV, cW, cX, cY, cZ, ao, c0, c1, c2, O int32
	var ap, aq, c3, c4, c5, c6, c7, c8, c9, ar, da, a5, db, dc, as, dd int32
	var a6, de, df, a7, a8, dg, dh, di, dj, dk, dl, at, dm, dn, do, dp int32
	var dq, t, u, v, w, x, dr, ds, dt, du, dv, dw, k, dx, dy, dz int32
	var a9, dA, dB, P, Q, ba, y, R, dC, bb, l, dD, bc, z, bd, A int64
	var dE, dF, n, be, bf, i, au, av, B, C int64
	D = 0
	a9 = 0
	bg = m.G1
	if bg == 2 {
		goto h
	}
	h = l0
	c = l1
	aw = D
	P = a9
	ax = D
	S = D
	Q = a9
i:
	bq = m.G1
	if bq == 2 {
		goto j
	}
	o = D
k:
	bx = m.G1
	if bx == 0 {
		goto l
	}
	az = l2
	d = aw
	E = ax
m:
	bz = m.G1
	if bz == 0 {
		goto n
	}
	G = h
	y = P
	f = E
	e = S
	R = Q
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	W = G
q:
	bF = m.G1
	aE = 0
	if base.B2i32(bF == aE)|base.B2i32(o == aE) != 0 {
		goto r
	}
	bb = R
s:
	X = W
	l = bb
c:
	bH = m.G1
	if bH == 0 {
		goto t
	}
	H = X
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
	Y = H
w:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	bc = y
y:
	Z = Y
	z = bc
d:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	I = Z
	s = c
A:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	aR = I
C:
	cl = m.G1
	if cl == 0 {
		goto D
	}
	K = aR
	A = z
E:
	aS = 1
	cm = m.G1
	if cm|K == 0 {
		ak = base.I32_wrap_i64(A)<<(uint(aS)%32) | aS
		goto F
	}
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
	a3 = K
H:
	ak = a3
F:
	cT = m.G1
	if cT == 0 {
		goto I
	}
	N = ak
	al = s
	au = A
	am = f
	an = e
	av = l
e:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(o == 4) != 0 {
		goto J
	}
K:
	dq = m.G1
	if dq == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 36
	bk = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dA = *(*int64)(unsafe.Add(a, uint32(j)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dB = *(*int64)(unsafe.Add(a, uint32(j)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = bl
	c = bp
	aw = bm
	P = dA
	ax = bn
	S = bo
	Q = dB
	goto i
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = x
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = C
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 36
	m.StepsLeft = b
	return 0
j:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	o = bw
	goto k
l:
	by = m.G0
	T = by - 368
	m.G0 = T
	base.MemoryFill(m, T+16, int32(0), int32(352))
	ay = 2
	az = base.B2i32(h < ay)
	d = T
	E = ay
	goto m
n:
	if az != 0 {
		N = h
		al = c
		au = P
		am = E
		an = S
		av = Q
		goto e
	}
	U = 2
	if h != U {
		goto M
	}
	r = U
	F = E
N:
	if uint32(h) <= uint32(r) {
		V = U
		aA = r
		goto O
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r<<2+c)))
	V = bB
	aA = r + 1
O:
	if aA != h {
		N = h
		al = c
		au = P
		am = F
		an = V
		av = Q
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bD
	ba = -1
	G = base.B2i32(F == 2)
	y = ba
	f = F
	e = V
	R = ba
	goto o
M:
	bA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	r = 3
	F = bA
	goto N
p:
	if G != 0 {
		X = G
		l = R
		goto c
	}
	aB = 0
	aC = base.B2i32(f&1 == aB)
	if aC != aB {
		W = aC
		goto q
	}
	aD = f >> 1
	X = aD
	l = base.I64_extend_i32_s(aD)
	goto c
r:
	m.StepsLeft = b - 1
	dC = Fn7482(m, f)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		t = W
		u = c
		B = y
		v = f
		w = e
		C = R
		x = 0
		goto a
	}
	bb = dC
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	H = base.B2i32(e == 2)
	goto u
v:
	if H != 0 {
		Z = H
		z = y
		goto d
	}
	aF = 0
	aG = base.B2i32(e&1 == aF)
	if aG != aF {
		Y = aG
		goto w
	}
	aH = e >> 1
	Z = aH
	z = base.I64_extend_i32_s(aH)
	goto d
x:
	m.StepsLeft = b - 1
	dD = Fn7482(m, e)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bK = m.G1
	if bK == aI {
		t = Y
		u = c
		B = y
		v = f
		w = e
		C = l
		x = aI
		goto a
	}
	bc = dD
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = z
	aJ = d + 8
	I = aJ
	s = aJ
	goto A
B:
	aa = 0
	bN = m.G1
	if bN == 2 {
		goto P
	}
	ab = 3306
	ac = I
	ad = 3307
	J = s
	aK = aa
	aL = aa
Q:
	bY = m.G1
	if bY == 2 {
		goto R
	}
	aM = aa
S:
	b5 = m.G1
	if b5 == 0 {
		goto T
	}
	af = aK
	ag = aL
U:
	b7 = m.G1
	aO = 0
	if base.B2i32(b7 == aO)|base.B2i32(aM == aO) != 0 {
		goto V
	}
	aP = J
W:
	ca = m.G1
	if ca == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ck = m.G1
	if ck == 1 {
		t = I
		u = s
		B = z
		v = f
		w = e
		C = l
		x = 2
		goto a
	}
	aR = aQ
	goto C
P:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 24
	bR = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ab = bS
	ac = bT
	ad = bU
	J = bV
	aK = bX
	aL = bW
	goto Q
Y:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = af
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 24
	aQ = 0
	goto f
R:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aM = b4
	goto S
T:
	b6 = m.G0
	ae = b6 - 16
	m.G0 = ae
	m.StepsLeft = b - 1
	aN = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aN
	af = aN
	ag = ae
	goto U
V:
	m.StepsLeft = b - 1
	b8 = Fn5300(m, af, ab, ac, ad, J)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto Y
	}
	aP = b8
	goto W
X:
	m.G0 = ag + 16
	aQ = aP
	goto f
D:
	bd = *(*int64)(unsafe.Add(a, uint32(d)+56))
	K = base.B2i32(2147483647 < uint64(bd+1073741824))
	A = bd
	goto E
G:
	aT = 0
	co = m.G1
	if co == 2 {
		goto Z
	}
	n = A
	aU = aT
	be = 0
aa:
	cu = m.G1
	if cu == 2 {
		goto ab
	}
	aV = aT
ac:
	cB = m.G1
	if cB == 0 {
		goto ad
	}
	L = aU
	i = be
ae:
	cD = m.G1
	aX = 0
	if base.B2i32(cD == aX)|base.B2i32(aV == aX) != 0 {
		goto af
	}
	g = L
ag:
	cG = m.G1
	if cG == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cS = m.G1
	if cS == 1 {
		t = K
		u = s
		B = A
		v = f
		w = e
		C = l
		x = 3
		goto a
	}
	a3 = aj
	goto H
Z:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cs)))
	dE = *(*int64)(unsafe.Add(a, uint32(ah)))
	dF = *(*int64)(unsafe.Add(a, uint32(ah)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	n = dE
	aU = ct
	be = dF
	goto aa
ai:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = n
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(ai)+12)) = i
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	aj = 0
	goto b
ab:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aV = cA
	goto ac
ad:
	if !(uint64(n+1073741824) <= 2147483647) {
		bf = n >> 63
		cC = *(*int32)(unsafe.Add(a, _consts[12]))
		L = cC
		i = bf ^ n - bf
		goto ae
	}
	aW = 1
	aj = base.I32_wrap_i64(n)<<(uint(aW)%32) | aW
	goto b
af:
	aY = 1
	m.StepsLeft = b - 1
	cE = Fn4221(m, L, 2, aY)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == aY {
		goto ai
	}
	g = cE
	goto ag
ah:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aZ&16384 != 0 {
		goto aj
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int64)(unsafe.Add(a, uint32(cH))) = i
	if 4294967296 <= uint64(i) {
		goto ak
	}
	a2 = base.B2i32(base.I32_wrap_i64(i) != 0)
al:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a2
am:
	if n < 0 {
		goto an
	}
ao:
	aj = g
	goto b
aj:
	*(*int64)(unsafe.Add(a, uint32(g+12))) = i
	if base.I32_wrap_i64(i) != 0 {
		goto ap
	}
	a0 = 0
aq:
	if 4294967296 <= uint64(i) {
		goto ar
	}
	a1 = a0
as:
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ&-16744449 | a1
	goto am
ap:
	a0 = 32768
	goto aq
ar:
	a1 = 65536
	goto as
ak:
	a2 = 2
	goto al
an:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cI & -8193
	goto ao
I:
	m.G0 = d + 368
	m.StepsLeft = b
	return ak
J:
	a4 = 2
	cV = m.G1
	if cV == a4 {
		goto at
	}
	O = N
	ap = a4
	aq = 4
au:
	c3 = m.G1
	if c3 == 2 {
		goto av
	}
	ar = 0
aw:
	da = m.G1
	a5 = 0
	if base.B2i32(da == a5)|base.B2i32(ar == a5) != 0 {
		goto ax
	}
	as = O
ay:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(ar == 1) != 0 {
		goto az
	}
aA:
	df = m.G1
	if df == 0 {
		goto aB
	}
aC:
	dp = m.G1
	if dp == 1 {
		t = N
		u = al
		B = au
		v = am
		w = an
		C = av
		x = 4
		goto a
	}
	goto K
at:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	O = c0
	ap = c1
	aq = c2
	goto au
g:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = a8
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a7
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 12
	goto aC
av:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	ar = c9
	goto aw
ax:
	m.StepsLeft = b - 1
	db = Fn10851(m, O, ap, aq)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		a7 = O
		a8 = 0
		goto g
	}
	as = db
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5257(m, as)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	de = m.G1
	if de == a6 {
		a7 = as
		a8 = a6
		goto g
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6660(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, al, am, an, ao, ap, g, aq, ar, as, at, au, av, c, h, t int32
	var U, V, u, aw, ax, ay, az, aA, aB, aC, e, aD, aE, W, i, v int32
	var aF, aG, X, Y, G, w, f, aH, B, H, I, aI, Z, aJ, aK, aa int32
	var aL, ab, aM, C, J, ac, d, j, D, aN, aO, ad, aP, x, aQ, K int32
	var L, aR, ae, k, y, z, A, aS, aT, aU, af, N, O, P, aV, aW int32
	var E, aX, aY, aZ, ag, Q, R, S, a0, a1, F, a2, a3, a4, ah, ai int32
	var aj, ak, a5, a6, T, a7, a8, a9, l, n, o, p, q, ba, bb, bc int32
	var bd, be, bf, r, bg, bh, bi int32
	s = 0
	al = m.G1
	if al == 2 {
		goto c
	}
	c = l0
	h = l1
	t = s
	U = s
	V = s
	u = s
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	e = s
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	i = U
	v = V
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	G = t
	w = i
	f = u
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	I = G
l:
	aI = m.G1
	Z = 0
	if base.B2i32(aI == Z)|base.B2i32(e == Z) != 0 {
		goto m
	}
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	aa = I
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
	d = c
	j = aa
	D = w
r:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	x = D
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	k = d
	y = j
	z = x
	A = f
b:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	af = k
	N = y
	O = z
	P = A
y:
	aV = m.G1
	if aV == 0 {
		goto z
	}
	E = af
A:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	aZ = m.G1
	if aZ == 0 {
		goto D
	}
	ag = E
	Q = N
	R = O
	S = P
E:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	F = ag
G:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
	ah = F
	ai = Q
	aj = R
	ak = S
K:
	a5 = m.G1
	if a5 == 0 {
		goto L
	}
	T = ah
M:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
	m.StepsLeft = b
	return
c:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 24
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	au = *(*int32)(unsafe.Add(a, uint32(g)+20))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aq
	h = av
	t = ar
	U = as
	V = at
	u = au
	goto d
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = q
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 24
	m.StepsLeft = b
	return
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	e = aC
	goto f
g:
	aE = m.G0
	W = aE - 16
	m.G0 = W
	i = base.B2i32(c == 0)
	v = W
	goto h
i:
	if i != 0 {
		k = c
		y = t
		z = i
		A = u
		goto b
	}
	if c&3 != 0 {
		k = c
		y = t
		z = i
		A = u
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 != 12 {
		k = c
		y = t
		z = i
		A = u
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = X & -2
	G = Y
	w = Y
	f = X
	goto j
k:
	B = G
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 27754928 {
		aa = B
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if H != 0 {
		B = H
		goto Q
	}
	I = H
	goto l
m:
	m.StepsLeft = b - 1
	Fn5123(m, w, 27754928)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		l = c
		n = I
		o = w
		p = f
		q = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ab = c + 20
	if f&1 == 0 {
		goto R
	}
	C = ab
S:
	J = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if J&6 != 0 {
		goto T
	}
	ac = 1
U:
	if ac == 0 {
		af = C
		N = J
		O = w
		P = f
		goto y
	}
	d = C
	j = v + 12
	D = v + 8
	goto r
R:
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	C = aM
	goto S
T:
	ac = J & 512
	goto U
s:
	m.StepsLeft = b - 1
	aO = Fn6644(m, d, j, D)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aP = m.G1
	if aP == ad {
		l = d
		n = j
		o = D
		p = f
		q = ad
		goto a
	}
	x = aO
	goto t
u:
	if x == 0 {
		ag = d
		Q = j
		R = x
		S = f
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(K) < uint32(h) {
		ah = d
		ai = j
		aj = x
		ak = K
		goto K
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aR != 2 {
		goto V
	}
	if L == 0 {
		goto W
	}
	ae = h + L
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
W:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = K - h
	m.G0 = v + 16
	m.StepsLeft = b
	return
V:
	ae = h + L
	goto X
v:
	m.StepsLeft = b - 1
	Fn5124(m, k, 25219068)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		l = k
		n = y
		o = z
		p = A
		q = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aW = *(*int32)(unsafe.Add(a, _consts[62]))
	E = aW
	goto A
B:
	m.StepsLeft = b - 1
	Fn5083(m, E, 25375658, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		l = E
		n = N
		o = O
		p = P
		q = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a1 = *(*int32)(unsafe.Add(a, _consts[63]))
	F = a1
	goto G
H:
	m.StepsLeft = b - 1
	Fn5083(m, F, 25377407, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		l = F
		n = Q
		o = R
		p = S
		q = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	T = a6
	goto M
N:
	m.StepsLeft = b - 1
	Fn5083(m, T, 25376350, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		l = T
		n = ai
		o = aj
		p = ak
		q = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bM, bN, bO, bP, bQ, c, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, A, f, d, aj, aR, H, aS, I, aT, J, K, b2, b3, b4 int32
	var b5, b6, b7, b8, k, b9, ca, aU, aV, cb, cc, L, w, N, cd, aW int32
	var ce, cf, g, cg, ch, O, ci, aX, aY, i, aZ, P, l, ak, cj, ck int32
	var cl, Q, cm, cn, a0, co, n, cp, cq, cr, x, cs, al, ct, cu, cv int32
	var cw, cx, R, cy, cz, cA, cB, B, S, am, T, cC, cD, cE, cF, cG int32
	var cH, cI, U, cJ, a1, cK, cL, V, cM, cN, a2, cO, an, cP, cQ, cR int32
	var a3, cS, ao, ap, aq, cT, cU, cV, cW, cX, cY, W, cZ, c0, c1, a4 int32
	var c2, X, c3, a5, Y, c4, c5, c6, a6, c7, a7, Z, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, c8, bi, C, aa, ab, D, c9, da, ac, y int32
	var bj, z, ar, as, j, bk, db, at, au, dc, bl, av, aw, E, bm, bn int32
	var bo, bp, bq, ax, ay, az, dd, br, F, G, de, bs, df, dg, dh, di int32
	var dj, bt, dk, dl, ad, bu, dm, aA, dn, do, dp, dq, dr, ds, dt, du int32
	var bv, dv, dw, aB, dx, bw, dy, dz, aC, dA, dB, dC, dD, dE, dF, bx int32
	var dG, dH, dI, by, dJ, aD, dK, bz, dL, aE, ae, dM, bA, dN, dO, dP int32
	var dQ, dR, bB, dS, dT, af, bC, dU, aF, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, bD, d3, d4, aG, d5, bE, d6, d7, aH, d8, d9, ea, eb, ec, ed int32
	var bF, ee, ef, eg, bG, eh, aI, ei, ej, ek, el, em, en, eo, ep, ag int32
	var eq, er, es, et, aJ, aK, aL, aM, eu, ev, ew, ex, ey, ez, eA, aN int32
	var eB, eC, aO, eD, eE, ah, aP, eF, bH, bI, eG, eH, aQ, eI, bJ, eJ int32
	var eK, bK, bL, eL, eM, eN, eO, eP, eQ, ai, eR, eS, eT, eU, eV, o int32
	var p, q, r, s, t, u, v, eW, eX, eY, eZ, e0, e1, e, e2, e3 int32
	var e4 int32
	h = 0
	bM = m.G1
	if bM == 2 {
		goto k
	}
	A = l0
	f = l1
	d = l2
	aj = h
	aR = h
	H = h
	aS = h
	I = h
	aT = h
	J = h
	K = h
l:
	b2 = m.G1
	if b2 == 2 {
		goto m
	}
	k = h
n:
	b9 = m.G1
	if b9 == 0 {
		goto o
	}
	L = aR
	w = aS
	N = aT
p:
	cd = m.G1
	aW = 0
	if base.B2i32(cd == aW)|base.B2i32(k == aW) != 0 {
		goto q
	}
	g = L
r:
	cg = m.G1
	if cg == 0 {
		goto s
	}
	O = aj
t:
	ci = m.G1
	if ci == 0 {
		goto u
	}
	aX = O
	aY = J
v:
	i = aX
	aZ = H
	P = I
	l = aY
	ak = K
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto x
	}
	Q = aZ
y:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	n = Q
A:
	cp = m.G1
	if cp == 0 {
		goto B
	}
	x = ak
C:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	X = P
E:
	c3 = m.G1
	if c3 == 0 {
		goto F
	}
	Y = X
G:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
	a6 = n
I:
	c7 = m.G1
	if c7 == 0 {
		goto J
	}
	ba = i
	bb = a6
	bc = l
K:
	bd = ba
	be = bb
	bf = Y
	bg = bc
	bh = x
L:
	c8 = m.G1
	if c8 == 0 {
		goto M
	}
	bi = bd
	C = be
	aa = bf
	ab = bg
	D = bh
N:
	c9 = m.G1
	if c9 == 0 {
		goto O
	}
	G = bi
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(k == 4) != 0 {
		goto Q
	}
	aD = f
R:
	dK = m.G1
	if dK == 0 {
		goto S
	}
	aE = aD
	ae = g
T:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(k == 5) != 0 {
		goto U
	}
	aI = aE
V:
	ei = m.G1
	if ei == 0 {
		goto W
	}
X:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(k == 6) != 0 {
		goto Y
	}
Z:
	eV = m.G1
	if eV == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 44
	bQ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = bR
	f = b1
	d = bS
	aj = bT
	aR = bU
	H = bV
	aS = bW
	I = b0
	aT = bX
	J = bY
	K = bZ
	goto l
a:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = v
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = s
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 44
	m.StepsLeft = b
	return 0
m:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	k = b8
	goto n
o:
	ca = m.G0
	aU = ca - 16
	m.G0 = aU
	aV = f + 4
	cb = *(*int32)(unsafe.Add(a, uint32(aV)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	w = aU
	N = aV
	goto p
q:
	m.StepsLeft = b - 1
	ce = Fn7079(m, A, L, d)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		o = f
		p = aj
		q = L
		r = H
		s = I
		t = J
		u = K
		v = 0
		goto a
	}
	g = ce
	goto r
s:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	O = base.B2i32(uint32(ch) < 2)
	goto t
u:
	if O != 0 {
		bd = O
		be = H
		bf = I
		bg = J
		bh = K
		goto L
	}
	aX = 4
	aY = 1
	goto v
x:
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	cl = *(*int32)(unsafe.Add(a, uint32(i+ck)))
	Q = cl
	goto y
z:
	m.StepsLeft = b - 1
	cn = Fn7079(m, A, Q, d)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	co = m.G1
	if co == a0 {
		o = f
		p = i
		q = g
		r = Q
		s = P
		t = l
		u = ak
		v = a0
		goto a
	}
	n = cn
	goto A
B:
	cq = *(*int32)(unsafe.Add(a, uint32(N)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+i)))
	x = cr
	goto C
D:
	al = 0
	ct = m.G1
	if ct == 2 {
		goto ab
	}
	B = g
	S = n
	am = al
	T = al
ac:
	cC = m.G1
	if cC == 2 {
		goto ad
	}
	U = al
ae:
	cJ = m.G1
	a1 = 0
	if base.B2i32(cJ == a1)|base.B2i32(U == a1) != 0 {
		goto af
	}
	V = am
ag:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(U == 1) != 0 {
		goto ah
	}
	an = T
ai:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(U == 2) != 0 {
		goto aj
	}
	a3 = B
ak:
	cS = m.G1
	if cS == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c2 = m.G1
	if c2 == 1 {
		o = f
		p = i
		q = g
		r = n
		s = P
		t = l
		u = x
		v = 2
		goto a
	}
	X = a4
	goto E
ab:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 16
	cx = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(R)))
	cz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	B = cy
	S = cB
	am = cz
	T = cA
	goto ac
c:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aq
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(W))) = B
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ap
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	a4 = 0
	goto e
ad:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	U = cI
	goto ae
af:
	m.StepsLeft = b - 1
	cK = Fn4608(m, B)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		ao = am
		ap = T
		aq = 0
		goto c
	}
	V = cK
	goto ag
ah:
	m.StepsLeft = b - 1
	cN = Fn4608(m, S)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cO = m.G1
	if cO == a2 {
		ao = V
		ap = T
		aq = a2
		goto c
	}
	an = cN
	goto ai
aj:
	m.StepsLeft = b - 1
	cQ = Fn4644(m, B, S, V, an)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		ao = V
		ap = an
		aq = 2
		goto c
	}
	a3 = cQ
	goto ak
al:
	a4 = a3
	goto e
F:
	a5 = base.B2i32(X == 0)
	if X == 0 {
		bi = i
		C = n
		aa = a5
		ab = l
		D = x
		goto N
	}
	Y = a5
	goto G
H:
	m.StepsLeft = b - 1
	c5 = Fn9658(m, g, n)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		o = f
		p = i
		q = g
		r = n
		s = Y
		t = l
		u = x
		v = 3
		goto a
	}
	a6 = c5
	goto I
J:
	a7 = i + 4
	Z = l + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = base.B2i32(uint32(Z) < uint32(a8))
	if uint32(Z) < uint32(a8) {
		i = a7
		aZ = a9
		P = Y
		l = Z
		ak = x
		goto w
	}
	ba = a7
	bb = a9
	bc = Z
	goto K
M:
	m.G0 = w + 16
	m.StepsLeft = b
	return g
O:
	da = m.G0
	ac = da - 16
	m.G0 = ac
	y = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	bj = 8
	z = *(*int32)(unsafe.Add(a, uint32(D+bj)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+60)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+bj)))
	j = *(*int32)(unsafe.Add(a, uint32(d+112)))
	bk = as + j<<2
	db = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uint32(db) <= uint32(z) {
		goto am
	}
	bp = j - 8
	if uint32(bp) <= uint32(j) {
		goto an
	}
	bq = 0
ao:
	ax = bk - 4
	ay = j
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ay) <= uint32(bq) {
		goto d
	}
	az = ay - 1
	dd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(z) < uint32(dd) {
		ax = ax - 4
		ay = az
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d+112))) = az
	F = az + y
b:
	m.G0 = ac + 16
	G = F
	goto P
d:
	m.StepsLeft = b - 1
	Fn11713(m, ac+8, ar, z, y)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(d+112))) = br - y
	F = br
	goto b
am:
	at = j + 1
	au = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(at) < uint32(au) {
		goto aq
	}
ar:
	F = j + y
	goto b
as:
	bl = j + 9
	if uint32(bl) < uint32(au) {
		goto at
	}
	av = au
au:
	if uint32(av) <= uint32(at) {
		goto d
	}
	aw = j<<2 + as + 4
	E = j
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(z) < uint32(bm) {
		goto aw
	}
	if bm == z {
		goto ax
	}
	bo = E + 1
	if av-1 != bo {
		aw = aw + 4
		E = bo
		goto av
	}
	goto d
aq:
	dc = *(*int32)(unsafe.Add(a, uint32(as+at<<2)))
	if uint32(dc) <= uint32(z) {
		goto as
	}
	goto ar
at:
	av = bl
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(d+112))) = E
	F = E + y
	goto b
ax:
	bn = E + 1
	*(*int32)(unsafe.Add(a, uint32(d+112))) = bn
	F = bn + y
	goto b
an:
	bq = bp
	goto ao
Q:
	bs = 0
	df = m.G1
	if df == 2 {
		goto ay
	}
	ad = g
	bu = bs
az:
	dm = m.G1
	if dm != 0 {
		goto aA
	}
	aA = 0
aB:
	dn = m.G1
	do = m.G1
	if do == 2 {
		goto aC
	}
	bv = bs
aD:
	if base.B2i32(dn == 0)|base.B2i32(bv == 0) != 0 {
		goto aE
	}
	aB = ad
aF:
	dx = m.G1
	if dx == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dJ = m.G1
	if dJ == 1 {
		o = f
		p = G
		q = g
		r = C
		s = aa
		t = ab
		u = D
		v = 4
		goto a
	}
	aD = by
	goto R
aH:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ad
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = aA
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 8
	by = 0
	goto f
ay:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 8
	dj = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(bt)))
	dl = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ad = dk
	bu = dl
	goto az
aA:
	aA = bu
	goto aB
aC:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bv = du
	goto aD
aE:
	m.StepsLeft = b - 1
	dv = Fn4608(m, ad)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aH
	}
	aB = dv
	goto aF
aG:
	if aB < 0 {
		aC = aA
		goto g
	}
	bw = aB & 16777215
	dy = *(*int32)(unsafe.Add(a, _consts[49]))
	if dy <= bw {
		aC = 0
		goto g
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bw<<4)+uint32(_consts[50])))
	aC = dz
g:
	by = aC
	goto f
S:
	bz = aD + 4
	dL = *(*int32)(unsafe.Add(a, uint32(bz)))
	aE = bz
	ae = dL
	goto T
U:
	bA = 0
	dN = m.G1
	if dN == 2 {
		goto aI
	}
	af = C
	bC = bA
aJ:
	dU = m.G1
	if dU != 0 {
		goto aK
	}
	aF = 0
aL:
	dV = m.G1
	dW = m.G1
	if dW == 2 {
		goto aM
	}
	bD = bA
aN:
	if base.B2i32(dV == 0)|base.B2i32(bD == 0) != 0 {
		goto aO
	}
	aG = af
aP:
	d5 = m.G1
	if d5 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eh = m.G1
	if eh == 1 {
		o = aE
		p = G
		q = ae
		r = C
		s = aa
		t = ab
		u = D
		v = 5
		goto a
	}
	aI = bG
	goto V
aR:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = af
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = aF
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	bG = 0
	goto h
aI:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 8
	dR = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(bB)))
	dT = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	af = dS
	bC = dT
	goto aJ
aK:
	aF = bC
	goto aL
aM:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bD = d2
	goto aN
aO:
	m.StepsLeft = b - 1
	d3 = Fn4608(m, af)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto aR
	}
	aG = d3
	goto aP
aQ:
	if aG < 0 {
		aH = aF
		goto i
	}
	bE = aG & 16777215
	d6 = *(*int32)(unsafe.Add(a, _consts[49]))
	if d6 <= bE {
		aH = 0
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bE<<4)+uint32(_consts[50])))
	aH = d7
i:
	bG = aH
	goto h
W:
	ej = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	goto X
Y:
	el = m.G1
	if el == 2 {
		goto aS
	}
	aJ = A
	aK = G
	aL = 25354108
	aM = w
aT:
	eu = m.G1
	if eu == 2 {
		goto aU
	}
	aN = 0
aV:
	eB = m.G1
	if eB == 0 {
		goto aW
	}
	ah = aJ
	aP = aM
aX:
	eF = m.G1
	bH = 0
	if base.B2i32(eF == bH)|base.B2i32(aN == bH) != 0 {
		goto aY
	}
	aQ = ah
aZ:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(aN == 1) != 0 {
		goto a0
	}
a1:
	eK = m.G1
	if eK == 0 {
		goto a2
	}
a3:
	eU = m.G1
	if eU == 1 {
		o = aI
		p = G
		q = ae
		r = C
		s = aa
		t = ab
		u = D
		v = 6
		goto a
	}
	goto Z
aS:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 16
	ep = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(ag)))
	er = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	et = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aJ = eq
	aK = er
	aL = es
	aM = et
	goto aT
j:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bL
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bK
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aP
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 16
	goto a3
aU:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aN = eA
	goto aV
aW:
	eC = m.G0
	aO = eC - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aM
	m.StepsLeft = b - 1
	eD = Fn7156(m, aJ)
	a = m.M
	b = m.StepsLeft
	eE = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ah = eD
	aP = eE
	goto aX
aY:
	bI = 0
	m.StepsLeft = b - 1
	eG = Fn5082(m, 2, ah, aK, -1, bI, aL, aP)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		bK = ah
		bL = bI
		goto j
	}
	aQ = eG
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5257(m, aQ)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	eJ = m.G1
	if eJ == bJ {
		bK = aQ
		bL = bJ
		goto j
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7002(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bK, bL, bM, bN, bO, f, bP, bQ, bR, bS, bT, bU, bV, bW, R int32
	var aL, aM, aN, aO, aP, aQ, aR, bX, bY, bZ, b0, b1, b2, b3, x, b4 int32
	var b5, aS, aT, aU, aV, k, g, y, d, aW, c, aX, z, b6, b7, aY int32
	var l, r, b8, S, b9, ca, T, U, aZ, a0, A, V, h, n, cb, a1 int32
	var a2, B, C, cc, a3, t, cd, ce, cf, cg, ch, o, ci, cj, ck, cl int32
	var cm, cn, co, W, u, X, a4, a5, D, E, cp, cq, cr, cs, ct, cu int32
	var cv, F, cw, cx, a6, G, H, cy, cz, I, cA, a7, a8, cB, cC, v int32
	var cD, a9, J, cE, ba, cF, bb, cG, p, cH, bc, cI, bd, Y, Z, cJ int32
	var cK, cL, aa, cM, ab, ac, ad, ae, af, cN, cO, cP, cQ, cR, cS, q int32
	var cT, cU, cV, be, cW, bf, bg, s, cX, i, w, bh, cY, bi, bj, bk int32
	var bl, cZ, K, ag, bm, ah, ai, aj, L, N, c0, c1, bn, c2, ak, c3 int32
	var O, c4, al, bo, c5, bp, c6, bq, br, bs, bt, bu, bv, bw, c7, bx int32
	var am, P, an, ao, ap, aq, ar, c8, as, at, au, av, aw, ax, ay, c9 int32
	var da, by, bz, bA, bB, bC, az, bD, db, bE, dc, dd, de, df, dg, bF int32
	var dh, di, aA, bG, dj, dk, dl, dm, dn, do, dp, bH, dq, dr, Q, ds int32
	var aB, aC, dt, bI, du, dv, dw, dx, dy, dz, dA, dB, bJ, dC, dD, dE int32
	var dF, dG, aD, aE, aF, aG, aH, aI, aJ, aK, dH, dI, dJ, dK, dL, dM int32
	var j, dN, dO, dP int32
	e = 0
	bK = m.G1
	if bK == 2 {
		goto g
	}
	R = l0
	aL = e
	aM = e
	aN = e
	aO = e
	aP = e
	aQ = e
	aR = e
h:
	bX = m.G1
	if bX == 2 {
		goto i
	}
	x = e
j:
	b4 = m.G1
	if b4 == 0 {
		goto k
	}
	aT = aL
	aU = aM
	aV = aO
	k = aQ
l:
	g = R
	y = aT
	d = aU
	aW = aN
	c = aV
	aX = aP
	z = aR
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = m.G1
	if b6 == 0 {
		goto n
	}
	l = aW
	r = aX
o:
	b8 = m.G1
	if b8 == 0 {
		goto p
	}
	S = y
q:
	b9 = m.G1
	if b9 == 0 {
		goto r
	}
	A = S
	V = l
	h = r
	n = z
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	B = A
	C = V
u:
	cc = m.G1
	a3 = 0
	if base.B2i32(cc == a3)|base.B2i32(x == a3) != 0 {
		goto v
	}
	bf = C
w:
	bg = B
	s = bf
x:
	cX = m.G1
	if cX == 0 {
		goto y
	}
	ai = g
	aj = bg
	L = d
	N = c
z:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(x == 1) != 0 {
		goto A
	}
	ak = aj
B:
	c3 = m.G1
	if c3 == 0 {
		goto C
	}
	bq = ai
	br = ak
	bs = L
	bt = s
	bu = N
	bv = h
	bw = n
D:
	c7 = m.G1
	if c7 != 0 {
		goto E
	}
	bx = 0
F:
	am = bq
	P = bx
	an = bs
	ao = bt
	ap = bu
	aq = bv
	ar = bw
c:
	c8 = m.G1
	if c8 == 0 {
		goto G
	}
	as = am
	at = P
	au = an
	av = ao
	aw = ap
	ax = aq
	ay = ar
H:
	c9 = m.G1
	if c9 == 0 {
		goto I
	}
	by = as
	bz = at
	bA = au
	bB = av
	bC = aw
	az = ax
	bD = ay
J:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(x == 2) != 0 {
		goto K
	}
L:
	dG = m.G1
	if dG == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 32
	bO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = bP
	aL = bW
	aM = bQ
	aN = bR
	aO = bS
	aP = bT
	aQ = bU
	aR = bV
	goto h
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = aK
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aJ
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 32
	m.StepsLeft = b
	return 0
i:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	x = b3
	goto j
k:
	b5 = m.G0
	aS = b5 - 16
	m.G0 = aS
	aT = R
	aU = 0
	aV = -1
	k = aS
	goto l
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	aY = int32(uint32(b7)>>8) & 127
	l = aY
	r = base.B2i32(aY == 88)
	goto o
p:
	if r != 0 {
		as = g
		at = y
		au = d
		av = l
		aw = c
		ax = r
		ay = z
		goto H
	}
	S = base.B2i32(l == 52)
	goto q
r:
	if S == 0 {
		goto N
	}
	T = 0
O:
	U = 0
	aZ = base.B2i32(c == U)
	if c == U {
		am = g
		P = U
		an = d
		ao = aZ
		ap = c
		aq = r
		ar = T
		goto c
	}
	a0 = 0 - c
	A = base.B2i32(255 < uint32(a0))
	V = aZ
	h = a0
	n = T
	goto s
N:
	ca = base.B2i32(l != 89)
	if l != 89 {
		bq = g
		br = ca
		bs = d
		bt = l
		bu = c
		bv = r
		bw = z
		goto D
	}
	T = 1
	goto O
t:
	if A == 0 {
		goto P
	}
	if 1073741824 <= uint32(h) {
		by = g
		bz = A
		bA = d
		bB = V
		bC = c
		az = h
		bD = n
		goto J
	}
	B = k + 12
	C = 4 - d
	goto u
P:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	a1 = (19 - d) & -16
	a2 = k - a1
	m.G0 = a2
	bg = a1
	s = a2
	goto x
v:
	t = 0
	cd = m.G1
	if cd == 2 {
		goto Q
	}
	W = B
	u = C
	X = 1
	a4 = t
	a5 = t
	D = t
	E = t
R:
	cp = m.G1
	if cp == 2 {
		goto S
	}
	F = t
T:
	cw = m.G1
	if cw == 0 {
		goto U
	}
	G = a4
	H = a5
V:
	cy = m.G1
	if cy == 0 {
		goto W
	}
	I = W
X:
	cA = m.G1
	a7 = 0
	if base.B2i32(cA == a7)|base.B2i32(F == a7) != 0 {
		goto Y
	}
Z:
	cC = m.G1
	if cC == 0 {
		goto aa
	}
	v = I
ab:
	cD = m.G1
	if cD == 0 {
		goto ac
	}
	J = G
ad:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(F == 1) != 0 {
		goto ae
	}
	p = J
af:
	cH = m.G1
	if cH == 0 {
		goto ag
	}
	Y = D
	Z = E
ah:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(F == 2) != 0 {
		goto ai
	}
	aa = v
aj:
	cM = m.G1
	if cM == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cW = m.G1
	if cW == 1 {
		aD = g
		aE = B
		aF = d
		aG = C
		aH = c
		aI = h
		aJ = n
		aK = 0
		goto a
	}
	bf = be
	goto w
Q:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 28
	ch = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	cj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+24))
	co = *(*int32)(unsafe.Add(a, uint32(o)+4))
	W = ci
	u = co
	X = cj
	a4 = ck
	a5 = cl
	D = cm
	E = cn
	goto R
b:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = af
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = ae
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 28
	be = 0
	goto d
S:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	F = cv
	goto T
U:
	cx = m.G0
	a6 = cx - 16
	m.G0 = a6
	G = base.B2i32(0 <= u)
	H = a6
	goto V
W:
	if G != 0 {
		v = W
		goto ab
	}
	cz = *(*int32)(unsafe.Add(a, _consts[6]))
	I = cz
	goto X
Y:
	a8 = 0
	m.StepsLeft = b - 1
	Fn5083(m, I, 25357308, a8)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ab = I
		ac = G
		ad = D
		ae = E
		af = a8
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	a9 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a9
	J = a9
	goto ad
ae:
	ba = 0
	m.StepsLeft = b - 1
	cF = Fn5645(m, J, ba, 32794, 1610612736, ba, 16)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cG = m.G1
	if cG == bb {
		ab = v
		ac = J
		ad = D
		ae = E
		af = bb
		goto b
	}
	p = cF
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5655(m, p)
	a = m.M
	b = m.StepsLeft
	bc = p + 12
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(cI)
	bd = p + 4
	*(*int64)(unsafe.Add(a, uint32(bd))) = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = p
	Y = bc
	Z = bd
	goto ah
ai:
	m.StepsLeft = b - 1
	cK = Fn5822(m, u)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		ab = v
		ac = p
		ad = Y
		ae = Z
		af = 2
		goto b
	}
	aa = cK
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = u
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(X)
	m.G0 = H + 16
	be = aa
	goto d
y:
	i = g
	w = s - d
	bh = c
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	bi = int32(uint32(cY)>>8) & 127
	if bi != 89 {
		goto am
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i+24)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	K = i
	ag = bk
e:
	bm = w - 4
	ah = bh + 1
	if ah != 0 {
		i = K
		w = bm
		bh = ah
		goto al
	}
	ai = K
	aj = bm
	L = ag
	N = ah
	goto z
an:
	bl = *(*int32)(unsafe.Add(a, uint32(i+28)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bl
	cZ = *(*int32)(unsafe.Add(a, uint32(i+24)))
	K = cZ
	ag = bl
	goto e
am:
	if bi != 52 {
		goto an
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i+24)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	K = i
	ag = bj
	goto e
A:
	m.StepsLeft = b - 1
	c1 = Fn5239(m, n, s, h)
	a = m.M
	b = m.StepsLeft
	bn = 1
	c2 = m.G1
	if c2 == bn {
		aD = ai
		aE = aj
		aF = L
		aG = s
		aH = N
		aI = h
		aJ = n
		aK = bn
		goto a
	}
	ak = c1
	goto B
C:
	O = k + 12
	c4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if c4 == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if al == bo {
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(al+8)))
	bp = al + 4
	c6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(bp))) = 0
	m.StepsLeft = b - 1
	Fn5847(m, c6, c5)
	a = m.M
	b = m.StepsLeft
f:
	am = O
	P = ak
	an = L
	ao = s
	ap = N
	aq = h
	ar = n
	goto c
E:
	bx = br
	goto F
G:
	m.G0 = k + 16
	m.StepsLeft = b
	return P
I:
	da = *(*int32)(unsafe.Add(a, uint32(at+24)))
	g = as
	y = da
	d = au - 4
	aW = av
	c = aw - 1
	aX = ax
	z = ay
	goto m
K:
	bE = 0
	dc = m.G1
	if dc == 2 {
		goto ao
	}
	aA = az
	bG = bE
ap:
	dj = m.G1
	if dj == 2 {
		goto aq
	}
	bH = bE
ar:
	dq = m.G1
	if dq == 0 {
		goto as
	}
	aB = aA
	aC = bG
at:
	dt = m.G1
	bI = 0
	if base.B2i32(dt == bI)|base.B2i32(bH == bI) != 0 {
		goto au
	}
av:
	dv = m.G1
	if dv == 0 {
		goto aw
	}
ax:
	dF = m.G1
	if dF == 1 {
		aD = by
		aE = bz
		aF = bA
		aG = bB
		aH = bC
		aI = az
		aJ = bD
		aK = 2
		goto a
	}
	goto L
ao:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 8
	dg = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(bF)))
	di = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aA = dh
	bG = di
	goto ap
ay:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aB
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aC
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 8
	goto ax
aq:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bH = dp
	goto ar
as:
	dr = m.G0
	Q = dr - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q))) = aA
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 4
	ds = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = ds
	aC = Q
	goto at
au:
	m.StepsLeft = b - 1
	Fn5083(m, aB, 25350481, aC)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto ay
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bD, bE, bF, bG, bH, l, bI, bJ, bK, bL, bM, bN, e, d, w int32
	var aJ, aK, aL, bO, bP, bQ, bR, bS, bT, bU, j, bV, bW, aj, bX, bY int32
	var bZ, c, H, n, b0, b1, ak, aM, aN, aO, x, b2, aP, I, b3, b4 int32
	var b5, b6, b7, J, b8, b9, ca, cb, K, al, am, an, cc, cd, ce, cf int32
	var cg, ch, ci, ao, cj, ck, L, cl, aQ, aR, cm, cn, y, co, cp, cq int32
	var cr, ap, aq, ar, cs, ct, aS, cu, aT, cv, aU, aV, aW, aX, aY, cw int32
	var cx, cy, cz, cA, cB, N, cC, cD, cE, aZ, cF, O, cG, as, cH, cI int32
	var cJ, cK, cL, at, cM, cN, cO, f, a0, a1, cP, cQ, cR, cS, cT, cU int32
	var cV, z, cW, cX, a2, P, o, cY, cZ, c0, A, c1, a3, c2, a4, c3 int32
	var c4, au, c5, B, c6, a5, c7, a6, c8, av, c9, Q, da, db, dc, a7 int32
	var dd, de, a8, R, a9, df, dg, dh, ba, di, S, T, U, dj, dk, dl int32
	var dm, dn, do, aw, dp, dq, dr, bb, bc, ds, V, dt, bd, du, dv, dw int32
	var dx, dy, be, dz, dA, W, X, dB, dC, dD, dE, dF, dG, dH, ax, dI int32
	var bf, Y, dJ, dK, C, dL, dM, ay, dN, dO, bg, dP, dQ, bh, bi, bj int32
	var dR, dS, dT, dU, dV, dW, bk, dX, dY, dZ, bl, d0, D, d1, bm, bn int32
	var bo, d2, bp, bq, g, E, d3, F, d4, br, bs, d5, bt, az, Z, aA int32
	var aB, aC, aa, bu, ab, ac, h, d6, bv, d7, bw, d8, d9, aD, ea, k int32
	var eb, aE, ad, aF, aG, aH, ae, bx, af, ag, ec, ed, ee, ef, by, eg int32
	var eh, aI, ei, i, p, ej, ah, ek, bz, bA, el, em, bB, en, bC, ai int32
	var eo, q, r, s, t, u, ep, eq, er, es, et, eu, v, ev, ew, ex int32
	_ = dO
	G = 0
	bD = m.G1
	if bD == 2 {
		goto n
	}
	e = l0
	d = l1
	w = l2
	aJ = G
	aK = G
	aL = G
o:
	bO = m.G1
	if bO == 2 {
		goto p
	}
	j = G
q:
	bV = m.G1
	if bV == 0 {
		goto r
	}
	c = aJ
	H = aK
	n = aL
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	x = H
u:
	b2 = m.G1
	aP = 0
	if base.B2i32(b2 == aP)|base.B2i32(j == aP) != 0 {
		goto v
	}
	O = d
w:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	V = O
y:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	D = x
A:
	d1 = m.G1
	if d1 == 0 {
		goto B
	}
	bp = V
	bq = D
C:
	g = bp
	E = bq
c:
	d3 = m.G1
	if d3 != 0 {
		goto D
	}
	F = base.B2i32(c == 0)
E:
	d4 = m.G1
	if d4 == 0 {
		goto F
	}
	h = F
G:
	d6 = m.G1
	if h != 0 {
		goto H
	}
	bv = 1
I:
	if bv != 0 {
		goto J
	}
	k = e
K:
	eb = m.G1
	if eb == 0 {
		goto L
	}
M:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(j == 4) != 0 {
		goto N
	}
	aI = k
O:
	ei = m.G1
	if ei == 0 {
		goto P
	}
	i = aI
	p = h
b:
	ej = m.G1
	if ej != 0 {
		goto Q
	}
	ah = 1
R:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
	bB = i
T:
	en = m.G1
	if en == 0 {
		goto U
	}
	bC = ah
V:
	ai = bC
e:
	eo = m.G1
	if eo == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 24
	bH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = bI
	d = bN
	w = bJ
	aJ = bK
	aK = bL
	aL = bM
	goto o
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = u
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 24
	m.StepsLeft = b
	return 0
p:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	j = bU
	goto q
r:
	bW = m.G0
	aj = bW - 16
	m.G0 = aj
	m.StepsLeft = b - 1
	bX = Fn12728(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bY = Fn12716(m, d, 46, bX+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 0
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c = bY
	H = base.B2i32(bZ != 46)
	n = aj
	goto s
t:
	if H != 0 {
		g = d
		E = H
		goto c
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ak = b1 - 46
	switch ak {
	case 0:
		goto X
	case 1:
		aO = ak
	default:
		g = d
		E = ak
		goto c
	}
Y:
	x = aO
	goto u
X:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	aN = base.B2i32(aM != 47)
	if aM != 47 {
		g = d
		E = aN
		goto c
	}
	aO = aN
	goto Y
v:
	I = 0
	b3 = m.G1
	if b3 == 2 {
		goto Z
	}
	K = d
	al = I
	am = I
	an = I
aa:
	cc = m.G1
	if cc == 2 {
		goto ab
	}
	ao = I
ac:
	cj = m.G1
	if cj == 0 {
		goto ad
	}
	L = K
ae:
	cl = m.G1
	aQ = 0
	if base.B2i32(cl == aQ)|base.B2i32(ao == aQ) != 0 {
		goto af
	}
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	y = L
ai:
	co = m.G1
	if co == 0 {
		goto aj
	}
	ap = al
	aq = am
	ar = an
ak:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ao == 1) != 0 {
		goto al
	}
	aT = y
am:
	cv = m.G1
	if cv == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cF = m.G1
	if cF == 1 {
		q = e
		r = d
		s = c
		t = x
		u = 0
		goto a
	}
	O = aZ
	goto w
Z:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = b8
	al = cb
	am = b9
	an = ca
	goto aa
i:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aY
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aU
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aV
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	aZ = 0
	goto h
ab:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ao = ci
	goto ac
ad:
	if K != 0 {
		y = K
		goto ai
	}
	ck = *(*int32)(unsafe.Add(a, _consts[6]))
	L = ck
	goto ae
af:
	aR = 0
	m.StepsLeft = b - 1
	Fn5083(m, L, 25235409, aR)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aU = L
		aV = al
		aW = am
		aX = an
		aY = aR
		goto i
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cp = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	cq = Fn12728(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cr = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	ap = cq
	aq = cr
	ar = cp
	goto ak
al:
	m.StepsLeft = b - 1
	ct = Fn9524(m, ar, y, ap, aq)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cu = m.G1
	if cu == aS {
		aU = y
		aV = ap
		aW = aq
		aX = ar
		aY = aS
		goto i
	}
	aT = ct
	goto am
an:
	aZ = aT
	goto h
x:
	as = 0
	cH = m.G1
	if cH == 2 {
		goto ao
	}
	f = O
	a0 = as
	a1 = as
ap:
	cP = m.G1
	if cP == 2 {
		goto aq
	}
	z = as
ar:
	cW = m.G1
	if cW == 0 {
		goto as
	}
	P = a0
	o = a1
at:
	cY = m.G1
	if cY == 0 {
		goto au
	}
	A = P
av:
	c1 = m.G1
	if A != 0 {
		goto aw
	}
	a3 = 1
ax:
	if a3 != 0 {
		goto ay
	}
	B = A
az:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(z == 1) != 0 {
		goto aA
	}
	av = f
aB:
	c9 = m.G1
	if c9 == 0 {
		goto aC
	}
	Q = av
aD:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(z == 2) != 0 {
		goto aE
	}
	a7 = Q
aF:
	dd = m.G1
	if dd == 0 {
		goto aG
	}
	a8 = a7
aH:
	R = a8
	a9 = B
aI:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(z == 3) != 0 {
		goto aJ
	}
	ba = R
aK:
	di = m.G1
	if di == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bc = 1
	ds = m.G1
	if ds == bc {
		q = e
		r = O
		s = c
		t = x
		u = bc
		goto a
	}
	V = bb
	goto y
ao:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 12
	cL = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(at)))
	cN = *(*int32)(unsafe.Add(a, uint32(at)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(at)+4))
	f = cM
	a0 = cO
	a1 = cN
	goto ap
d:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = U
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = S
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = o
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	bb = 0
	goto j
aq:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	z = cV
	goto ar
as:
	cX = m.G0
	a2 = cX - 16
	m.G0 = a2
	P = base.B2i32(f == 0)
	o = a2
	goto at
au:
	if P != 0 {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if cZ&31 == 5 {
		R = f
		a9 = P
		goto aI
	}
k:
	c0 = *(*int32)(unsafe.Add(a, _consts[59]))
	A = c0
	goto av
aw:
	a3 = c1
	goto ax
ay:
	c2 = m.G1
	a4 = 0
	if base.B2i32(c2 == a4)|base.B2i32(z == a4) != 0 {
		goto aM
	}
	au = A
aN:
	c5 = m.G1
	if c5 == 0 {
		goto aO
	}
aP:
	B = au
	goto az
aM:
	m.StepsLeft = b - 1
	c3 = Fn9997(m, 25246681, 7)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		S = f
		T = A
		U = 0
		goto d
	}
	au = c3
	goto aN
aO:
	*(*int32)(unsafe.Add(a, _consts[59])) = au
	goto aP
aA:
	a5 = 0
	m.StepsLeft = b - 1
	c7 = Fn11066(m, f, B, a5, a5, f)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	c8 = m.G1
	if c8 == a6 {
		S = f
		T = B
		U = a6
		goto d
	}
	av = c7
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = av
	Q = o + 12
	goto aD
aE:
	m.StepsLeft = b - 1
	db = Fn9619(m, Q)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		S = Q
		T = B
		U = 2
		goto d
	}
	a7 = db
	goto aF
aG:
	de = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a8 = de
	goto aH
aJ:
	m.StepsLeft = b - 1
	dg = Fn5444(m, R)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		S = R
		T = a9
		U = 3
		goto d
	}
	ba = dg
	goto aK
aL:
	m.G0 = o + 16
	bb = ba
	goto j
z:
	bd = 2
	du = m.G1
	if du == bd {
		goto aQ
	}
	W = V
	X = bd
aR:
	dB = m.G1
	if dB == 2 {
		goto aS
	}
	ax = 0
aT:
	dI = m.G1
	bf = 0
	if base.B2i32(dI == bf)|base.B2i32(ax == bf) != 0 {
		goto aU
	}
	C = X
aV:
	dL = m.G1
	if dL == 0 {
		goto aW
	}
	ay = W
aX:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(ax == 1) != 0 {
		goto aY
	}
aZ:
	dQ = m.G1
	if dQ == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d0 = m.G1
	if d0 == 1 {
		q = e
		r = V
		s = c
		t = x
		u = 2
		goto a
	}
	D = bl
	goto A
aQ:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(be)))
	dA = *(*int32)(unsafe.Add(a, uint32(be)+4))
	W = dz
	X = dA
	goto aR
m:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bj
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 8
	bl = 0
	goto l
aS:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	ax = dH
	goto aT
aU:
	Y = 0
	m.StepsLeft = b - 1
	dJ = Fn5465(m, W, X, Y, Y, Y)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bh = W
		bi = X
		bj = Y
		goto m
	}
	C = dJ
	goto aV
aW:
	dM = *(*int32)(unsafe.Add(a, uint32(C+12)))
	ay = dM
	goto aX
aY:
	m.StepsLeft = b - 1
	dO = Fn9527(m, C, ay)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dP = m.G1
	if dP == bg {
		bh = ay
		bi = C
		bj = bg
		goto m
	}
	goto aZ
a0:
	bl = C
	goto l
B:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = D
	bm = D + 16
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	bo = base.B2i32(bn&32 == 0)
	if bn&32 == 0 {
		g = bm
		E = bo
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	bp = d2
	bq = bo
	goto C
D:
	F = E
	goto E
F:
	if F != 0 {
		i = e
		p = F
		goto b
	}
	br = 47
	m.StepsLeft = b - 1
	bs = Fn12720(m, c, br)
	a = m.M
	b = m.StepsLeft
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if d5 == br {
		goto a1
	}
	bt = 0
a2:
	if bt != 0 {
		i = e
		p = F
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Z == 0 {
		ab = az
		ac = Z
		goto f
	}
	if az != Z {
		ab = az
		ac = Z
		goto f
	}
	aA = c + 1
	aB = 25300268
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if aa == 0 {
		ab = aC
		ac = aa
		goto f
	}
	bu = 1
	if aC == aa {
		aA = aA + bu
		aB = aB + bu
		goto a3
	}
	ab = aC
	ac = aa
f:
	h = ac - ab
	goto G
a1:
	bt = bs
	goto a2
H:
	bv = d6
	goto I
J:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(j == 3) != 0 {
		goto a4
	}
	aD = e
a5:
	ea = m.G1
	if ea == 0 {
		goto a6
	}
	k = aD
	goto K
a4:
	bw = 1
	m.StepsLeft = b - 1
	d8 = Fn7246(m, e, g, c, bw, 0, w)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == bw {
		q = e
		r = g
		s = c
		t = h
		u = 3
		goto a
	}
	aD = d8
	goto a5
a6:
	ai = base.B2i32(aD != 0)
	goto e
L:
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ad == 0 {
		af = aE
		ag = ad
		goto g
	}
	if aE != ad {
		af = aE
		ag = ad
		goto g
	}
	aF = c + 1
	aG = 25226395
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if ae == 0 {
		af = aH
		ag = ae
		goto g
	}
	bx = 1
	if aH == ae {
		aF = aF + bx
		aG = aG + bx
		goto a7
	}
	af = aH
	ag = ae
g:
	if ag-af != 0 {
		goto a8
	}
a9:
	goto M
a8:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ec != 46 {
		i = k
		p = h
		goto b
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ed != 111 {
		i = k
		p = h
		goto b
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ee != 0 {
		i = k
		p = h
		goto b
	}
	goto a9
N:
	by = 0
	m.StepsLeft = b - 1
	eg = Fn7246(m, k, g, c, by, by, w)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		q = k
		r = g
		s = c
		t = h
		u = 4
		goto a
	}
	aI = eg
	goto O
P:
	ai = base.B2i32(aI != 0)
	goto e
Q:
	ah = c
	goto R
S:
	bz = 0
	bA = 1
	m.StepsLeft = b - 1
	el = Fn7246(m, i, g, bz, bA, bz, w)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == bA {
		q = i
		r = g
		s = ah
		t = p
		u = 5
		goto a
	}
	bB = el
	goto T
U:
	if bB != 0 {
		ai = ah
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	bC = 0
	goto V
W:
	m.G0 = n + 16
	m.StepsLeft = b
	return ai
}
func Fn7290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bE, bF, bG, bH, bI, f, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, d, i, j, c, V, t, aB, aC, aD, aE, bT, bU, bV, bW, bX int32
	var bY, bZ, aF, b0, b1, aG, W, h, n, b2, aH, aI, b3, aJ, aK, aL int32
	var aM, aN, X, o, Y, u, aO, Z, aP, aQ, y, z, aR, aS, b4, aT int32
	var aa, aU, aV, aW, ab, b5, aX, ac, aY, aZ, a0, a1, ad, p, ae, v int32
	var a2, af, a3, a4, A, B, a5, a6, b6, a7, k, b7, a8, ag, C, ah int32
	var ai, aj, D, a9, E, F, ba, ak, G, al, am, an, H, bb, I, J int32
	var ao, bc, K, ap, q, bd, w, be, L, bf, b8, bg, bh, b9, ca, bi int32
	var cb, N, aq, cc, bj, ar, cd, ce, cf, cg, ch, as, ci, cj, ck, O int32
	var bk, bl, cl, cm, cn, co, cp, cq, cr, bm, cs, bn, P, l, ct, bo int32
	var at, au, av, cu, bp, cv, cw, Q, cx, cy, bq, br, bs, cz, bt, cA int32
	var bu, cB, cC, cD, cE, cF, cG, aw, cH, cI, cJ, bv, cK, R, cL, S int32
	var cM, bw, bx, ax, r, ay, x, by, az, bz, bA, T, U, bB, bC, cN int32
	var aA, cO, bD, e, cP, cQ, cR, cS, cT, cU, cV, g, cW, cX, cY int32
	s = 0
	bE = m.G1
	if bE == 2 {
		goto j
	}
	d = l0
	i = l1
	j = l2
	c = l3
	V = l4
	t = l5
	aB = s
	aC = s
	aD = s
	aE = s
k:
	bT = m.G1
	if bT == 2 {
		goto l
	}
	aF = s
m:
	b0 = m.G1
	if b0 == 0 {
		goto n
	}
	W = aC
	h = aD
	n = aE
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	bc = i
	K = j
	ap = V
	q = aB
	bd = W
q:
	w = bc
	be = c
	L = bd
	bf = h
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	N = be
	aq = bf
t:
	cc = m.G1
	bj = 0
	if base.B2i32(cc == bj)|base.B2i32(aF == bj) != 0 {
		goto u
	}
	R = N
v:
	cL = m.G1
	if cL == 0 {
		goto w
	}
	e = aq
a:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 40
	bI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bJ
	i = bS
	j = bK
	c = bL
	V = bM
	t = bN
	aB = bO
	aC = bP
	aD = bQ
	aE = bR
	goto k
y:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = n
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 40
	m.StepsLeft = b
	return 0
l:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aF = bZ
	goto m
n:
	b1 = m.G0
	aG = b1 - 16
	m.G0 = aG
	W = base.B2i32(i < c+1)
	h = 0
	n = aG
	goto o
p:
	if W != 0 {
		e = h
		goto a
	}
	aH = 46
	m.StepsLeft = b - 1
	aI = Fn12720(m, j, aH)
	a = m.M
	b = m.StepsLeft
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if b3 == aH {
		goto z
	}
	aJ = 0
A:
	if aJ != 0 {
		goto B
	}
C:
	if i != 0 {
		goto D
	}
	ab = d + i
E:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aX = b5
	ac = ab
F:
	if aX&255 != 46 {
		e = h
		goto a
	}
	aY = ac - d
	if aY < c {
		e = h
		goto a
	}
	aZ = ac - c
	if c == 0 {
		goto G
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if a0 == 0 {
		goto H
	}
	a1 = 1
	ad = aZ + a1
	p = j
	ae = c - a1
	v = a0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if v != a2 {
		A = p
		B = v
		goto b
	}
	if a2 == 0 {
		A = p
		B = v
		goto b
	}
	if ae == 0 {
		A = p
		B = v
		goto b
	}
	af = 1
	a3 = p + af
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a4 != 0 {
		ad = ad + af
		p = a3
		ae = ae - af
		v = a4
		goto I
	}
	A = a3
	B = 0
b:
	a5 = A
	a6 = B
J:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a7 = a6 - b6
K:
	if a7 != 0 {
		e = h
		goto a
	}
	k = aY - c
L:
	if 0 < k {
		goto M
	}
N:
	switch V - 114 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
g:
	ao = 0
	bc = ao
	K = t + 12
	ap = t + 20
	q = k - base.B2i32(ao < k)
	bd = ao
	goto q
z:
	aJ = aI
	goto A
B:
	aK = i - c
	aL = aK + d
	if c == 0 {
		goto Q
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if aM == 0 {
		goto R
	}
	aN = 1
	X = aL + aN
	o = j
	Y = c - aN
	u = aM
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if u != aO {
		y = o
		z = u
		goto c
	}
	if aO == 0 {
		y = o
		z = u
		goto c
	}
	if Y == 0 {
		y = o
		z = u
		goto c
	}
	Z = 1
	aP = o + Z
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aQ != 0 {
		X = X + Z
		o = aP
		Y = Y - Z
		u = aQ
		goto S
	}
	y = aP
	z = 0
c:
	aR = y
	aS = z
T:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aT = aS - b4
U:
	if aT == 0 {
		k = aK
		goto L
	}
	goto C
Q:
	aT = 0
	goto U
R:
	aR = j
	aS = 0
	goto T
D:
	aa = i
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = d + aa
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if aV&254 == 46 {
		aX = aV
		ac = aU
		goto F
	}
	aW = aa - 1
	if aW != 0 {
		aa = aW
		goto V
	}
	ab = d
	goto E
G:
	a7 = 0
	goto K
H:
	a5 = j
	a6 = 0
	goto J
M:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+k-1))))
	if b7 != 47 {
		e = h
		goto a
	}
	goto N
P:
	ba = c + (d + k)
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if G == 0 {
		I = ak
		J = G
		goto d
	}
	if ak != G {
		I = ak
		J = G
		goto d
	}
	al = ba + 1
	am = 25226395
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if H == 0 {
		I = an
		J = H
		goto d
	}
	bb = 1
	if an == H {
		al = al + bb
		am = am + bb
		goto W
	}
	I = an
	J = H
d:
	if J-I != 0 {
		e = h
		goto a
	}
	goto g
O:
	a8 = c + (d + k)
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if C == 0 {
		E = ag
		F = C
		goto e
	}
	if ag != C {
		E = ag
		F = C
		goto e
	}
	ah = a8 + 1
	ai = 25300268
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if D == 0 {
		E = aj
		F = D
		goto e
	}
	a9 = 1
	if aj == D {
		ah = ah + a9
		ai = ai + a9
		goto X
	}
	E = aj
	F = D
e:
	if F-E != 0 {
		e = h
		goto a
	}
	goto g
s:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	bh = bg & 8192
	if bh == 0 {
		goto Y
	}
	if uint32(int32(uint32(bg)>>15)&127) <= uint32(w) {
		goto Z
	}
	bi = K
aa:
	cb = *(*int32)(unsafe.Add(a, uint32(bi+L)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cb
	N = n + 12
	aq = bh
	goto t
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(ap)))
	bi = ca
	goto aa
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if w < b9 {
		goto ab
	}
	e = 0
	goto a
Z:
	e = 0
	goto a
u:
	ar = 0
	cd = m.G1
	if cd == 2 {
		goto ac
	}
	O = N
	bk = ar
	bl = ar
ad:
	cl = m.G1
	if cl == 2 {
		goto ae
	}
	bm = ar
af:
	cs = m.G1
	if cs == 0 {
		goto ag
	}
	P = bk
	l = bl
ah:
	ct = m.G1
	if ct == 0 {
		goto ai
	}
	av = P
aj:
	cu = m.G1
	bp = 0
	if base.B2i32(cu == bp)|base.B2i32(bm == bp) != 0 {
		goto ak
	}
	Q = l
al:
	cx = m.G1
	if cx == 0 {
		goto am
	}
	bq = av
an:
	br = bq
	bs = Q
ao:
	cz = m.G1
	if cz == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cK = m.G1
	if cK == 1 {
		goto y
	}
	R = bv
	goto v
ac:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(as)))
	cj = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(as)+8))
	O = ci
	bk = ck
	bl = cj
	goto ad
aq:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = O
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = av
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 12
	bv = 0
	goto h
ae:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	bm = cr
	goto af
ag:
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	P = base.B2i32(bn == 0)
	l = bn
	goto ah
ai:
	if P != 0 {
		au = P
		goto i
	}
	bo = l & 3
	if bo != 0 {
		au = bo
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if at&31 == 5 {
		br = at
		bs = l
		goto ao
	}
	au = at
i:
	av = au
	goto aj
ak:
	m.StepsLeft = b - 1
	cv = Fn7669(m, l, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aq
	}
	Q = cv
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(O))) = Q
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	bq = cy
	goto an
ap:
	bt = bs + 16
	if br&8192 != 0 {
		goto ar
	}
	bu = bt
as:
	bv = bu
	goto h
ar:
	cA = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = cA
	goto as
w:
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if q == cM {
		goto at
	}
	bD = R
au:
	w = w + 1
	be = bD
	L = L + 4
	bf = S
	goto r
at:
	if q == 0 {
		e = S
		goto a
	}
	if q == 0 {
		goto av
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bw == 0 {
		goto aw
	}
	bx = 1
	ax = d + bx
	r = R
	ay = q - bx
	x = bw
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if x != by {
		T = r
		U = x
		goto f
	}
	if by == 0 {
		T = r
		U = x
		goto f
	}
	if ay == 0 {
		T = r
		U = x
		goto f
	}
	az = 1
	bz = r + az
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bA != 0 {
		ax = ax + az
		r = bz
		ay = ay - az
		x = bA
		goto ax
	}
	T = bz
	U = 0
f:
	bB = T
	bC = U
ay:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	aA = bC - cN
az:
	cO = base.B2i32(aA == 0)
	if aA == 0 {
		e = S
		goto a
	}
	bD = cO
	goto au
av:
	aA = 0
	goto az
aw:
	bB = R
	bC = 0
	goto ay
x:
	m.G0 = n + 16
	m.StepsLeft = b
	return e
}
func Fn7294(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bG, bH, bI, bJ, bK, k, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var c, aG, ah, aH, x, aI, N, B, f, bU, bV, bW, bX, bY, bZ, b0 int32
	var g, b1, b2, aJ, aK, b3, ai, v, C, b4, aL, O, b5, b6, b7, b8 int32
	var b9, D, ca, cb, cc, cd, ce, P, Q, aj, ak, al, cf, cg, ch, ci int32
	var cj, ck, cl, am, cm, aM, aN, cn, co, E, cp, cq, aO, aP, cr, cs int32
	var aQ, ct, aR, aS, cu, aT, aU, cv, cw, cx, cy, cz, cA, F, cB, cC int32
	var cD, aV, cE, y, cF, G, cG, aW, e, cH, aX, cI, cJ, cK, cL, cM int32
	var an, cN, cO, cP, R, w, aY, cQ, cR, cS, cT, cU, cV, cW, S, cX int32
	var cY, ao, d, cZ, aZ, ap, c0, a0, c1, c2, T, c3, c4, c5, U, c6 int32
	var c7, a1, c8, aq, c9, V, ar, da, db, dc, a2, dd, as, at, au, de int32
	var df, dg, dh, di, dj, av, dk, dl, dm, a3, a4, dn, h, do, a5, dp int32
	var aw, i, dq, dr, ds, H, dt, du, z, a6, dv, a7, a8, dw, dx, dy int32
	var dz, dA, W, dB, dC, dD, dE, X, Y, Z, ax, dF, dG, dH, dI, dJ int32
	var dK, dL, ay, dM, a9, dN, dO, az, ba, dP, aA, dQ, dR, bb, dS, bc int32
	var dT, bd, be, bf, dU, dV, dW, dX, dY, dZ, aa, d0, d1, d2, bg, d3 int32
	var A, d4, d5, d6, I, d7, d8, d9, ab, ea, eb, ec, bh, ac, bi, ad int32
	var ae, ed, af, J, ee, ef, eg, ag, eh, aB, bj, bk, bl, bm, bn, bo int32
	var bp, bq, ei, aC, br, bs, bt, bu, bv, bw, ej, aD, ek, el, em, en int32
	var eo, bx, ep, eq, K, by, er, es, et, eu, ev, ew, ex, aE, ey, ez int32
	var bz, L, bA, eA, eB, bB, eC, eD, eE, eF, aF, eG, bC, eH, eI, bD int32
	var bE, eJ, eK, eL, eM, eN, eO, bF, eP, eQ, eR, eS, eT, l, n, o int32
	var p, q, r, s, t, eU, eV, eW, eX, eY, eZ, u, e0, e1, e2 int32
	j = 0
	bG = m.G1
	if bG == 2 {
		goto j
	}
	c = l0
	aG = j
	ah = j
	aH = j
	x = j
	aI = j
	N = j
	B = j
	f = j
k:
	bU = m.G1
	if bU == 2 {
		goto l
	}
	g = j
m:
	b1 = m.G1
	if b1 == 0 {
		goto n
	}
	ai = aG
	v = aH
	C = aI
o:
	b4 = m.G1
	aL = 0
	if base.B2i32(b4 == aL)|base.B2i32(g == aL) != 0 {
		goto p
	}
	y = ai
q:
	cF = m.G1
	if cF != 0 {
		goto r
	}
	G = base.B2i32(y == 2)
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	e = N
u:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	h = B
w:
	do = m.G1
	if do == 0 {
		goto x
	}
	aw = y
	i = G
y:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	H = aw
A:
	dt = m.G1
	du = m.G1
	if du != 0 {
		goto B
	}
	z = H & -3
C:
	if z != 0 {
		goto D
	}
	a6 = 1
E:
	if a6 != 0 {
		goto F
	}
	ac = H
	bi = i
	ad = z
	ae = f
G:
	ed = m.G1
	if ed == 0 {
		goto H
	}
	af = c
	J = bi
I:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 7) != 0 {
		goto J
	}
	ag = ac
K:
	eh = m.G1
	if eh == 0 {
		goto L
	}
	bj = af
M:
	bk = bj
	bl = ag
	bm = J
	bn = ad
	bo = e
	bp = h
	bq = ae
N:
	ei = m.G1
	if ei == 0 {
		goto O
	}
	aC = bk
	br = bl
	bs = bm
	bt = bn
	bu = bo
	bv = bp
	bw = bq
P:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 8) != 0 {
		goto Q
	}
R:
	eT = m.G1
	if eT == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 36
	bK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = bL
	aG = bT
	ah = bM
	aH = bN
	x = bP
	aI = bO
	N = bQ
	B = bR
	f = bS
	goto k
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = t
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = s
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 36
	m.StepsLeft = b
	return 0
l:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	g = b0
	goto m
n:
	b2 = m.G0
	aJ = b2 - 16
	m.G0 = aJ
	aK = c + 160
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	ai = aK
	v = b3
	C = aJ
	goto o
p:
	O = 0
	b5 = m.G1
	if b5 == 2 {
		goto T
	}
	P = c
	Q = v
	aj = O
	ak = O
	al = O
U:
	cf = m.G1
	if cf == 2 {
		goto V
	}
	am = O
W:
	cm = m.G1
	aM = 0
	if base.B2i32(cm == aM)|base.B2i32(am == aM) != 0 {
		goto X
	}
	E = ak
Y:
	cp = m.G1
	cq = m.G1
	if cq != 0 {
		goto Z
	}
	aO = base.B2i32(E != 2)
aa:
	if aO != 0 {
		goto ab
	}
	aP = 1
ac:
	if aP != 0 {
		goto ad
	}
	aS = E
ae:
	cu = m.G1
	if cu == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cE = m.G1
	if cE == 1 {
		l = c
		n = ai
		o = ah
		p = x
		q = N
		r = B
		s = f
		t = 0
		goto a
	}
	y = aV
	goto q
T:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 20
	b9 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	cb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(D)+4))
	P = ca
	Q = ce
	aj = cb
	ak = cc
	al = cd
	goto U
d:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aU
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(F))) = P
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = al
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	aV = 0
	goto c
V:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	am = cl
	goto W
X:
	aN = 0
	m.StepsLeft = b - 1
	cn = Fn6896(m, P, Q, aN)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aT = ak
		aU = aN
		goto d
	}
	E = cn
	goto Y
Z:
	aO = al
	goto aa
ab:
	aP = cp
	goto ac
ad:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(am == 1) != 0 {
		goto ag
	}
	aR = E
ah:
	aS = aR
	goto ae
ag:
	m.StepsLeft = b - 1
	cs = Fn6899(m, P, Q, aj)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	ct = m.G1
	if ct == aQ {
		aT = E
		aU = aQ
		goto d
	}
	aR = cs
	goto ah
af:
	aV = aS
	goto c
r:
	G = ah
	goto s
t:
	if G != 0 {
		e = c + 32
		goto u
	}
	aW = c + 172
	*(*int32)(unsafe.Add(a, uint32(aW))) = y
	bk = aW
	bl = y
	bm = G
	bn = x
	bo = N
	bp = B
	bq = f
	goto N
v:
	aX = 0
	cI = m.G1
	if cI == 2 {
		goto ai
	}
	R = 25332419
	w = 16
	aY = aX
aj:
	cQ = m.G1
	if cQ == 2 {
		goto ak
	}
	S = aX
al:
	cX = m.G1
	if cX == 0 {
		goto am
	}
	d = aY
an:
	cZ = m.G1
	if cZ == 0 {
		goto ao
	}
	ap = R
ap:
	c0 = m.G1
	a0 = 0
	if base.B2i32(c0 == a0)|base.B2i32(S == a0) != 0 {
		goto aq
	}
ar:
	c2 = m.G1
	if c2 == 0 {
		goto as
	}
	T = ap
e:
	c3 = m.G1
	if c3 == 0 {
		goto at
	}
	U = T
au:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(S == 1) != 0 {
		goto av
	}
	aq = U
aw:
	c9 = m.G1
	if c9 == 0 {
		goto ax
	}
	V = aq
	ar = w
ay:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(S == 2) != 0 {
		goto az
	}
	a2 = V
aA:
	dd = m.G1
	if dd == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = 1
	dn = m.G1
	if dn == a4 {
		l = c
		n = y
		o = G
		p = x
		q = e
		r = B
		s = f
		t = a4
		goto a
	}
	h = a3
	goto w
ai:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(an)))
	cO = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	R = cN
	w = cP
	aY = cO
	goto aj
b:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = au
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(av))) = as
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = d
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 12
	a3 = 0
	goto f
ak:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	S = cW
	goto al
am:
	cY = m.G0
	ao = cY - 32
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 1610612736
	d = ao
	goto an
ao:
	if R != 0 {
		T = R
		goto e
	}
	aZ = 25404709
	if w == 0 {
		T = aZ
		goto e
	}
	ap = aZ
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5119(m, 25299445, 755, 25209531, 25342892)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		as = ap
		at = w
		au = 0
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	c4 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c4
	c5 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(c5)
	U = d + 4
	goto au
av:
	m.StepsLeft = b - 1
	c7 = Fn9528(m, U)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	c8 = m.G1
	if c8 == a1 {
		as = U
		at = w
		au = a1
		goto b
	}
	aq = c7
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aq
	V = d + 4
	ar = d + 30
	goto ay
az:
	m.StepsLeft = b - 1
	db = Fn9502(m, 28512176, V, ar)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		as = V
		at = ar
		au = 2
		goto b
	}
	a2 = db
	goto aA
aB:
	m.G0 = d + 32
	a3 = a2
	goto f
x:
	a5 = c + 164
	dp = *(*int32)(unsafe.Add(a, uint32(a5)))
	aw = a5
	i = dp
	goto y
z:
	m.StepsLeft = b - 1
	dr = Fn6021(m, i, v)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		l = c
		n = aw
		o = i
		p = x
		q = e
		r = h
		s = f
		t = 2
		goto a
	}
	H = dr
	goto A
B:
	z = x
	goto C
D:
	a6 = dt
	goto E
F:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 3) != 0 {
		goto aC
	}
	A = H
aD:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 4) != 0 {
		goto aE
	}
	I = z
aF:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(g == 5) != 0 {
		goto aG
	}
	ab = f
aH:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(g == 6) != 0 {
		goto aI
	}
	bh = i
aJ:
	ac = A
	bi = bh
	ad = I
	ae = ab
	goto G
aC:
	a7 = 2
	a8 = 0
	dw = m.G1
	if dw == a7 {
		goto aK
	}
	X = a7
	Y = v
	Z = 1
	ax = a8
aL:
	dF = m.G1
	if dF == 2 {
		goto aM
	}
	ay = a8
aN:
	dM = m.G1
	a9 = 0
	if base.B2i32(dM == a9)|base.B2i32(ay == a9) != 0 {
		goto aO
	}
	az = ax
aP:
	if Z != 0 {
		goto aQ
	}
	ba = 1
aR:
	dP = m.G1
	if dP != 0 {
		goto aS
	}
	aA = ba
aT:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(ay == 1) != 0 {
		goto aU
	}
	bc = X
aV:
	dT = m.G1
	if dT == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d3 = m.G1
	if d3 == 1 {
		l = c
		n = H
		o = i
		p = z
		q = e
		r = h
		s = f
		t = 3
		goto a
	}
	A = bg
	goto aD
aK:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 16
	dA = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(W)))
	dC = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = dB
	Y = dE
	Z = dC
	ax = dD
	goto aL
h:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bf
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = be
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	bg = 0
	goto g
aM:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	ay = dL
	goto aN
aO:
	m.StepsLeft = b - 1
	dN = Fn4610(m, Y)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		bd = Z
		be = ax
		bf = 0
		goto h
	}
	az = dN
	goto aP
aQ:
	ba = 2
	goto aR
aS:
	aA = Z
	goto aT
aU:
	m.StepsLeft = b - 1
	dR = Fn5472(m, X, Y, az, aA)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dS = m.G1
	if dS == bb {
		bd = aA
		be = az
		bf = bb
		goto h
	}
	bc = dR
	goto aV
aW:
	bg = bc
	goto g
aE:
	m.StepsLeft = b - 1
	d5 = Fn9523(m, v)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		l = c
		n = A
		o = i
		p = z
		q = e
		r = h
		s = f
		t = 4
		goto a
	}
	I = d5
	goto aF
aG:
	m.StepsLeft = b - 1
	d8 = Fn9523(m, A)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		l = c
		n = A
		o = i
		p = I
		q = e
		r = h
		s = f
		t = 5
		goto a
	}
	ab = d8
	goto aH
aI:
	m.StepsLeft = b - 1
	eb = Fn6037(m, i, I, ab)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		l = c
		n = A
		o = i
		p = I
		q = e
		r = h
		s = ab
		t = 6
		goto a
	}
	bh = eb
	goto aJ
H:
	af = c + 168
	J = C + 12
	goto I
J:
	m.StepsLeft = b - 1
	ef = Fn7141(m, e, h, v, ac, 0, J)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		l = af
		n = ac
		o = J
		p = ad
		q = e
		r = h
		s = ae
		t = 7
		goto a
	}
	ag = ef
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	aB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aB != 0 {
		aC = aB
		br = ag
		bs = J
		bt = ad
		bu = e
		bv = h
		bw = ae
		goto P
	}
	bj = aB
	goto M
O:
	m.G0 = C + 16
	m.StepsLeft = b
	return 2
Q:
	aD = 0
	ek = m.G1
	if ek == 2 {
		goto aX
	}
	K = aC
	by = aD
aY:
	er = m.G1
	if er == 2 {
		goto aZ
	}
	aE = aD
a0:
	ey = m.G1
	if ey == 0 {
		goto a1
	}
	L = by
	bA = aD
a2:
	eA = m.G1
	if eA == 0 {
		goto a3
	}
a4:
	eB = m.G1
	bB = 0
	if base.B2i32(eB == bB)|base.B2i32(aE == bB) != 0 {
		goto a5
	}
a6:
	eD = m.G1
	if eD == 0 {
		goto a7
	}
a8:
	eE = m.G1
	if eE == 0 {
		goto a9
	}
	aF = L
ba:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(aE == 1) != 0 {
		goto bb
	}
bc:
	eI = m.G1
	if eI == 0 {
		goto bd
	}
be:
	eS = m.G1
	if eS == 1 {
		l = aC
		n = br
		o = bs
		p = bt
		q = bu
		r = bv
		s = bw
		t = 8
		goto a
	}
	goto R
aX:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 8
	eo = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bx)))
	eq = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	K = ep
	by = eq
	goto aY
i:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = bE
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = K
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bD
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 8
	goto be
aZ:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aE = ex
	goto a0
a1:
	ez = m.G0
	bz = ez - 16
	m.G0 = bz
	L = bz
	bA = base.B2i32(4294967287 < uint32(K-9))
	goto a2
a3:
	if bA != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5113(m, 25295800, L)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		bD = L
		bE = 0
		goto i
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	m.StepsLeft = b - 1
	eF = Fn5267(m)
	a = m.M
	b = m.StepsLeft
	aF = eF
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5292(m, aF, K)
	a = m.M
	b = m.StepsLeft
	bC = 1
	eH = m.G1
	if eH == bC {
		bD = aF
		bE = bC
		goto i
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7472(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, a9, ba, bb, bc, bd, u, be, bf, bg, bh, v, w, au, av, bi int32
	var bj, bk, bl, bm, bn, bo, h, bp, bq, aw, H, c, br, ax, ay, I int32
	var J, Z, aa, bs, az, ab, bt, bu, bv, bw, bx, ac, by, bz, bA, x int32
	var aA, aB, bB, bC, bD, bE, bF, bG, bH, aC, bI, aD, bJ, K, L, bK int32
	var aE, ad, bL, bM, k, bN, ae, aF, bO, aG, aH, bP, bQ, bR, bS, bT int32
	var bU, af, bV, bW, bX, aI, bY, ag, bZ, f, d, aJ, b0, y, b1, b2 int32
	var r, b3, b4, b5, aK, b6, ah, b7, ai, b8, aL, b9, N, z, ca, aj int32
	var cb, cc, cd, ce, cf, s, cg, ch, ci, cj, ck, cl, ak, O, P, Q int32
	var aM, aN, cm, cn, co, cp, cq, cr, cs, al, ct, cu, am, aO, cv, cw int32
	var cx, R, S, an, cy, aP, aQ, cz, cA, i, cB, cC, aR, T, U, ao int32
	var cD, aS, aT, aU, cE, aV, aW, aX, aY, cF, aZ, cG, cH, a0, a1, a2 int32
	var a3, cI, cJ, cK, cL, cM, cN, t, cO, cP, cQ, a4, cR, e, cS, cT int32
	var a5, ap, cU, cV, cW, V, W, aq, cX, cY, cZ, ar, c0, A, B, C int32
	var c1, X, D, c2, a6, c3, c4, c5, c6, as, c7, a7, c8, c9, a8, g int32
	var da, l, n, o, p, db, dc, dd, de, df, dg, E, dh, di, dj int32
	var dk, j, dl, F, at, G, q float64
	Y = 0
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	v = l0
	w = l1
	au = Y
	av = Y
	j = float64(0)
i:
	bi = m.G1
	if bi == 2 {
		goto j
	}
	h = Y
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	H = au
	c = av
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	J = v
	Z = w
	aa = H
o:
	bs = m.G1
	az = 0
	if base.B2i32(bs == az)|base.B2i32(h == az) != 0 {
		goto p
	}
	ag = Z
q:
	bZ = m.G1
	if bZ == 0 {
		g = ag
		goto a
	}
	f = J
	d = ag
	aJ = aa
r:
	b0 = m.G1
	if b0 != 0 {
		goto s
	}
	y = base.B2i32(d == 0)
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	r = y
v:
	b3 = m.G1
	if b3 == 0 {
		goto w
	}
x:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	ah = d
z:
	b7 = m.G1
	if b7 == 0 {
		g = ah
		goto a
	}
	ai = ah
A:
	b8 = m.G1
	if b8 == 0 {
		goto B
	}
	N = ai
	z = r
	F = j
C:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	e = N
E:
	cS = m.G1
	if cS == 0 {
		goto F
	}
	ap = f
G:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	cW = m.G1
	if cW == 0 {
		g = e
		goto a
	}
	V = ap
	W = e
	aq = z
	at = F
J:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	ar = W
L:
	c0 = m.G1
	if c0 == 0 {
		g = ar
		goto a
	}
	A = V
	B = ar
	C = aq
	G = at
c:
	c1 = m.G1
	if c1 == 0 {
		goto M
	}
	X = A
	D = B
N:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
P:
	c4 = m.G1
	if c4 == 0 {
		goto Q
	}
	as = X
R:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(h == 6) != 0 {
		goto S
	}
	a8 = D
T:
	g = a8
a:
	da = m.G1
	if da == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 24
	bd = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	bf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dk = *(*float64)(unsafe.Add(a, uint32(u)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = be
	w = bh
	au = bf
	av = bg
	j = dk
	goto i
b:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = p
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = c
	*(*float64)(unsafe.Add(a, uint32(E)+16)) = q
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 24
	m.StepsLeft = b
	return 0
j:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	h = bo
	goto k
l:
	bq = m.G0
	aw = bq - 16
	m.G0 = aw
	H = base.B2i32(w&1 == 0)
	c = aw
	goto m
n:
	if H != 0 {
		f = v
		d = w
		aJ = H
		goto r
	}
	ax = w - 1
	ay = base.B2i32(ax < 0)
	I = v + ax
	if ay == base.B2i32(I < v) {
		g = I
		goto a
	}
	J = I>>1 ^ -2147483648
	Z = I
	aa = ay
	goto o
p:
	ab = 0
	bt = m.G1
	if bt == 2 {
		goto V
	}
	x = J
	aA = ab
	aB = ab
W:
	bB = m.G1
	if bB == 2 {
		goto X
	}
	aC = ab
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
	K = aA
	L = aB
aa:
	bK = m.G1
	aE = 0
	if base.B2i32(bK == aE)|base.B2i32(aC == aE) != 0 {
		goto ab
	}
	k = K
ac:
	bN = m.G1
	if bN == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bY = m.G1
	if bY == 1 {
		l = J
		n = Z
		o = aa
		q = j
		p = 0
		goto b
	}
	ag = aI
	goto q
V:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 12
	bx = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(ac)))
	bz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	x = by
	aA = bz
	aB = bA
	goto W
ae:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(af))) = x
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = L
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
	aI = 0
	goto e
X:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	aC = bH
	goto Y
Z:
	aD = x >> 31
	bJ = *(*int32)(unsafe.Add(a, _consts[12]))
	K = bJ
	L = aD ^ x - aD
	goto aa
ab:
	ad = 1
	m.StepsLeft = b - 1
	bL = Fn4221(m, K, ad, ad)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == ad {
		goto ae
	}
	k = bL
	goto ac
ad:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if ae&16384 != 0 {
		goto af
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = L
	aG = ae
	aH = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aH
	if x < 0 {
		goto ah
	}
ai:
	aI = k
	goto e
af:
	aF = ae&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	aG = aF
	aH = L
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(k))) = aG & -8193
	goto ai
s:
	y = aJ
	goto t
u:
	if y != 0 {
		A = f
		B = d
		C = y
		G = j
		goto c
	}
	if d&2 != 0 {
		A = f
		B = d
		C = y
		G = j
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	r = b2&31 - 4
	goto v
w:
	switch r {
	case 0:
		ai = d
		goto A
	default:
		A = f
		B = d
		C = r
		G = j
		goto c
	case 6:
	case 10:
		V = f
		W = d
		aq = r
		at = j
		goto J
	}
	goto x
y:
	m.StepsLeft = b - 1
	b5 = Fn4295(m, d, f)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b6 = m.G1
	if b6 == aK {
		l = f
		n = d
		o = r
		q = j
		p = aK
		goto b
	}
	ah = b5
	goto z
B:
	dl = *(*float64)(unsafe.Add(a, uint32(ai+12)))
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	b9 = *(*int32)(unsafe.Add(a, _consts[45]))
	N = aL
	z = b9
	F = dl
	goto C
D:
	aj = 0
	cb = m.G1
	if cb == 2 {
		goto aj
	}
	ak = N
	O = z
	P = 4
	Q = 20
	aM = aj
	aN = aj
ak:
	cm = m.G1
	if cm == 2 {
		goto al
	}
	al = aj
am:
	ct = m.G1
	if ct == 0 {
		goto an
	}
	R = ak
	S = aM
	an = aN
ao:
	cy = m.G1
	aP = 0
	if base.B2i32(cy == aP)|base.B2i32(al == aP) != 0 {
		goto ap
	}
	i = R
aq:
	cB = m.G1
	cC = m.G1
	if cC != 0 {
		goto ar
	}
	aR = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if i&3 != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T&31 != 26 {
		goto d
	}
	if T&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T & -131078
	aT = T
	aU = aR
as:
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	aV = aT
	aW = aU
	aX = base.B2i32(cE&64 == 0)
at:
	if aX != 0 {
		goto au
	}
	aY = 1
av:
	if aY != 0 {
		goto aw
	}
ax:
	cH = m.G1
	if cH == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		l = f
		n = N
		o = z
		q = F
		p = 2
		goto b
	}
	e = a4
	goto E
aj:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 24
	cf = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ak = cg
	O = cl
	P = ch
	Q = ci
	aM = cj
	aN = ck
	goto ak
g:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a3
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = an
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 24
	a4 = 0
	goto f
al:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	al = cs
	goto am
an:
	cu = m.G0
	am = cu - 16
	m.G0 = am
	aO = 12
	cv = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+aO)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+328)))
	R = cx
	S = am
	an = am + aO
	goto ao
ap:
	aQ = 1
	m.StepsLeft = b - 1
	cz = Fn5646(m, R, O, P, aQ, Q, an)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == aQ {
		a0 = R
		a1 = P
		a2 = Q
		a3 = 0
		goto g
	}
	i = cz
	goto aq
ar:
	aV = P
	aW = Q
	aX = O
	goto at
d:
	U = int32(uint32(aR-12) >> 2)
	ao = 127
	cD = base.B2i32(uint32(U) < uint32(ao))
	if uint32(U) < uint32(ao) {
		goto az
	}
	aS = ao
aA:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aS<<19 | 1610612736
	aT = cD
	aU = U
	goto as
az:
	aS = U
	goto aA
au:
	aY = cB
	goto av
aw:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(al == 1) != 0 {
		goto aB
	}
aC:
	goto ax
aB:
	m.StepsLeft = b - 1
	Fn5647(m, i)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cG = m.G1
	if cG == aZ {
		a0 = i
		a1 = aV
		a2 = aW
		a3 = aZ
		goto g
	}
	goto aC
ay:
	m.G0 = S + 16
	a4 = i
	goto f
F:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = base.F64_add(F, base.F64_convert_i32_s(f>>1))
	if e == 0 {
		g = e
		goto a
	}
	if e&3 != 0 {
		g = e
		goto a
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	a5 = cT & 8
	if a5 != 0 {
		g = e
		goto a
	}
	ap = a5
	goto G
H:
	m.StepsLeft = b - 1
	Fn10611(m, e)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		l = ap
		n = e
		o = z
		q = F
		p = 3
		goto b
	}
	goto I
K:
	m.StepsLeft = b - 1
	cY = Fn4524(m, W, V)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		l = V
		n = W
		o = aq
		q = at
		p = 4
		goto b
	}
	ar = cY
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	X = c + 12
	D = c + 8
	goto N
O:
	a6 = 1
	m.StepsLeft = b - 1
	Fn7433(m, X, D, a6)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == a6 {
		l = X
		n = D
		o = C
		q = G
		p = 5
		goto b
	}
	goto P
Q:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = c6
	goto R
S:
	a7 = 1
	m.StepsLeft = b - 1
	c8 = Fn10885(m, as, 43, a7, c)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == a7 {
		l = as
		n = D
		o = C
		q = G
		p = 6
		goto b
	}
	a8 = c8
	goto T
U:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
}
func Fn7473(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, bp, bq, br, bs, bt, v, bu, bv, bw, bx, w, x, aB, aC, by int32
	var bz, bA, bB, bC, bD, bE, f, bF, bG, aD, J, c, bH, aE, aF, K int32
	var L, ae, af, bI, aG, ag, bJ, bK, bL, bM, bN, ah, bO, bP, bQ, y int32
	var aH, aI, bR, bS, bT, bU, bV, bW, bX, aJ, bY, aK, bZ, N, O, b0 int32
	var aL, ai, b1, b2, j, b3, aj, aM, b4, aN, aO, b5, b6, b7, b8, b9 int32
	var ca, ak, cb, cc, cd, aP, ce, al, cf, k, d, aQ, cg, z, ch, ci int32
	var s, cj, P, ck, am, cl, cm, cn, co, cp, an, cq, cr, cs, A, aR int32
	var aS, ct, cu, cv, cw, cx, cy, cz, aT, cA, aU, cB, Q, R, cC, aV int32
	var ao, cD, cE, l, cF, ap, aW, cG, aX, aY, cH, cI, cJ, cK, cL, cM int32
	var aq, cN, cO, cP, aZ, a0, cQ, S, cR, cS, cT, ar, cU, T, as, cV int32
	var a1, cW, U, B, cX, at, cY, cZ, c0, c1, c2, t, c3, c4, c5, c6 int32
	var c7, c8, au, V, W, X, a2, a3, c9, da, db, dc, dd, de, df, av int32
	var dg, dh, aw, a4, di, dj, dk, Y, Z, ax, dl, a5, a6, dm, dn, g int32
	var do, dp, a7, aa, ab, ay, dq, a8, a9, ba, dr, bb, bc, bd, be, ds int32
	var bf, dt, du, bg, bh, bi, bj, dv, dw, dx, dy, dz, dA, u, dB, dC int32
	var dD, bk, dE, e, dF, dG, bl, az, dH, dI, dJ, C, D, E, dK, ac int32
	var F, dL, bm, dM, dN, dO, dP, aA, dQ, bn, dR, dS, bo, h, dT, n int32
	var o, p, q, dU, dV, dW, dX, dY, dZ, G, d0, d1, d2 int32
	var d3, i, d4, H, I, r float64
	ad = 0
	bp = m.G1
	if bp == 2 {
		goto i
	}
	w = l0
	x = l1
	aB = ad
	aC = ad
	i = float64(0)
j:
	by = m.G1
	if by == 2 {
		goto k
	}
	f = ad
l:
	bF = m.G1
	if bF == 0 {
		goto m
	}
	J = aB
	c = aC
n:
	bH = m.G1
	if bH == 0 {
		goto o
	}
	L = w
	ae = x
	af = J
p:
	bI = m.G1
	aG = 0
	if base.B2i32(bI == aG)|base.B2i32(f == aG) != 0 {
		goto q
	}
	al = ae
r:
	cf = m.G1
	if cf == 0 {
		h = al
		goto a
	}
	k = L
	d = al
	aQ = af
s:
	cg = m.G1
	if cg != 0 {
		goto t
	}
	z = base.B2i32(d == 0)
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	s = z
w:
	cj = m.G1
	if cj == 0 {
		goto x
	}
	P = k
y:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	S = P
A:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	ar = d
C:
	cU = m.G1
	if cU == 0 {
		h = ar
		goto a
	}
	T = S
	as = ar
D:
	cV = m.G1
	if cV == 0 {
		goto E
	}
	U = as
	B = s
	H = i
F:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	e = U
H:
	dF = m.G1
	if dF == 0 {
		goto I
	}
	az = T
J:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
L:
	dJ = m.G1
	if dJ == 0 {
		h = e
		goto a
	}
	C = az
	D = e
	E = B
	I = H
c:
	dK = m.G1
	if dK == 0 {
		goto M
	}
	ac = C
	F = D
N:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	dN = m.G1
	if dN == 0 {
		goto Q
	}
	aA = ac
R:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
	bo = F
T:
	h = bo
a:
	dT = m.G1
	if dT == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d3 = *(*float64)(unsafe.Add(a, uint32(v)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = bu
	x = bx
	aB = bv
	aC = bw
	i = d3
	goto j
b:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = q
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c
	*(*float64)(unsafe.Add(a, uint32(G)+16)) = r
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 24
	m.StepsLeft = b
	return 0
k:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	f = bE
	goto l
m:
	bG = m.G0
	aD = bG - 16
	m.G0 = aD
	J = base.B2i32(x&1 == 0)
	c = aD
	goto n
o:
	if J != 0 {
		k = w
		d = x
		aQ = J
		goto s
	}
	aE = x - 1
	aF = base.B2i32(0 < aE)
	K = w - aE
	if aF == base.B2i32(K < w) {
		h = K
		goto a
	}
	L = K>>1 ^ -2147483648
	ae = K
	af = aF
	goto p
q:
	ag = 0
	bJ = m.G1
	if bJ == 2 {
		goto V
	}
	y = L
	aH = ag
	aI = ag
W:
	bR = m.G1
	if bR == 2 {
		goto X
	}
	aJ = ag
Y:
	bY = m.G1
	if bY == 0 {
		goto Z
	}
	N = aH
	O = aI
aa:
	b0 = m.G1
	aL = 0
	if base.B2i32(b0 == aL)|base.B2i32(aJ == aL) != 0 {
		goto ab
	}
	j = N
ac:
	b3 = m.G1
	if b3 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ce = m.G1
	if ce == 1 {
		n = L
		o = ae
		p = af
		r = i
		q = 0
		goto b
	}
	al = aP
	goto r
V:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(ah)))
	bP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	y = bO
	aH = bP
	aI = bQ
	goto W
ae:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = y
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = O
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 12
	aP = 0
	goto e
X:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aJ = bX
	goto Y
Z:
	aK = y >> 31
	bZ = *(*int32)(unsafe.Add(a, _consts[12]))
	N = bZ
	O = aK ^ y - aK
	goto aa
ab:
	ai = 1
	m.StepsLeft = b - 1
	b1 = Fn4221(m, N, ai, ai)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == ai {
		goto ae
	}
	j = b1
	goto ac
ad:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj&16384 != 0 {
		goto af
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = O
	aN = aj
	aO = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = aO
	if y < 0 {
		goto ah
	}
ai:
	aP = j
	goto e
af:
	aM = aj&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	aN = aM
	aO = O
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(j))) = aN & -8193
	goto ai
t:
	z = aQ
	goto u
v:
	if z != 0 {
		C = k
		D = d
		E = z
		I = i
		goto c
	}
	if d&2 != 0 {
		C = k
		D = d
		E = z
		I = i
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	s = ci&31 - 4
	goto w
x:
	switch s {
	case 0:
		T = k
		as = d
		goto D
	default:
		C = k
		D = d
		E = s
		I = i
		goto c
	case 6:
	}
	P = k >> 1
	goto y
z:
	am = 0
	cl = m.G1
	if cl == 2 {
		goto aj
	}
	A = P
	aR = am
	aS = am
ak:
	ct = m.G1
	if ct == 2 {
		goto al
	}
	aT = am
am:
	cA = m.G1
	if cA == 0 {
		goto an
	}
	Q = aR
	R = aS
ao:
	cC = m.G1
	aV = 0
	if base.B2i32(cC == aV)|base.B2i32(aT == aV) != 0 {
		goto ap
	}
	l = Q
aq:
	cF = m.G1
	if cF == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = 1
	cQ = m.G1
	if cQ == a0 {
		n = P
		o = d
		p = s
		r = i
		q = a0
		goto b
	}
	S = aZ
	goto A
aj:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 12
	cp = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(an)))
	cr = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(an)+8))
	A = cq
	aR = cr
	aS = cs
	goto ak
as:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = A
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = R
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	aZ = 0
	goto f
al:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aT = cz
	goto am
an:
	aU = A >> 31
	cB = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = cB
	R = aU ^ A - aU
	goto ao
ap:
	ao = 1
	m.StepsLeft = b - 1
	cD = Fn4221(m, Q, ao, ao)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == ao {
		goto as
	}
	l = cD
	goto aq
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if ap&16384 != 0 {
		goto at
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = R
	aX = ap
	aY = 1
au:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aY
	if A < 0 {
		goto av
	}
aw:
	aZ = l
	goto f
at:
	aW = ap&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	aX = aW
	aY = R
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(l))) = aX & -8193
	goto aw
B:
	m.StepsLeft = b - 1
	cS = Fn4300(m, S, d)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		n = S
		o = d
		p = s
		r = i
		q = 2
		goto b
	}
	ar = cS
	goto C
E:
	d4 = *(*float64)(unsafe.Add(a, uint32(as+12)))
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1
	cW = *(*int32)(unsafe.Add(a, _consts[45]))
	U = a1
	B = cW
	H = d4
	goto F
G:
	at = 0
	cY = m.G1
	if cY == 2 {
		goto ax
	}
	au = U
	V = B
	W = 4
	X = 20
	a2 = at
	a3 = at
ay:
	c9 = m.G1
	if c9 == 2 {
		goto az
	}
	av = at
aA:
	dg = m.G1
	if dg == 0 {
		goto aB
	}
	Y = au
	Z = a2
	ax = a3
aC:
	dl = m.G1
	a5 = 0
	if base.B2i32(dl == a5)|base.B2i32(av == a5) != 0 {
		goto aD
	}
	g = Y
aE:
	do = m.G1
	dp = m.G1
	if dp != 0 {
		goto aF
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if g&3 != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if aa&31 != 26 {
		goto d
	}
	if aa&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa & -131078
	a9 = aa
	ba = a7
aG:
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	bb = a9
	bc = ba
	bd = base.B2i32(dr&64 == 0)
aH:
	if bd != 0 {
		goto aI
	}
	be = 1
aJ:
	if be != 0 {
		goto aK
	}
aL:
	du = m.G1
	if du == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dE = m.G1
	if dE == 1 {
		n = T
		o = U
		p = B
		r = H
		q = 3
		goto b
	}
	e = bk
	goto H
ax:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 24
	c2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	au = c3
	V = c8
	W = c4
	X = c5
	a2 = c6
	a3 = c7
	goto ay
h:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bj
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ax
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 24
	bk = 0
	goto g
az:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	av = df
	goto aA
aB:
	dh = m.G0
	aw = dh - 16
	m.G0 = aw
	a4 = 12
	di = *(*int32)(unsafe.Add(a, uint32(au+28)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+a4)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+328)))
	Y = dk
	Z = aw
	ax = aw + a4
	goto aC
aD:
	a6 = 1
	m.StepsLeft = b - 1
	dm = Fn5646(m, Y, V, W, a6, X, ax)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == a6 {
		bg = Y
		bh = W
		bi = X
		bj = 0
		goto h
	}
	g = dm
	goto aE
aF:
	bb = W
	bc = X
	bd = V
	goto aH
d:
	ab = int32(uint32(a7-12) >> 2)
	ay = 127
	dq = base.B2i32(uint32(ab) < uint32(ay))
	if uint32(ab) < uint32(ay) {
		goto aN
	}
	a8 = ay
aO:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = a8<<19 | 1610612736
	a9 = dq
	ba = ab
	goto aG
aN:
	a8 = ab
	goto aO
aI:
	be = do
	goto aJ
aK:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(av == 1) != 0 {
		goto aP
	}
aQ:
	goto aL
aP:
	m.StepsLeft = b - 1
	Fn5647(m, g)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dt = m.G1
	if dt == bf {
		bg = g
		bh = bb
		bi = bc
		bj = bf
		goto h
	}
	goto aQ
aM:
	m.G0 = Z + 16
	bk = g
	goto g
I:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = base.F64_sub(base.F64_convert_i32_s(T>>1), H)
	if e == 0 {
		h = e
		goto a
	}
	if e&3 != 0 {
		h = e
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bl = dG & 8
	if bl != 0 {
		h = e
		goto a
	}
	az = bl
	goto J
K:
	m.StepsLeft = b - 1
	Fn10611(m, e)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		n = az
		o = e
		p = B
		r = H
		q = 4
		goto b
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	ac = c + 12
	F = c + 8
	goto N
O:
	bm = 1
	m.StepsLeft = b - 1
	Fn7433(m, ac, F, bm)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == bm {
		n = ac
		o = F
		p = E
		r = I
		q = 5
		goto b
	}
	goto P
Q:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = dP
	goto R
S:
	bn = 1
	m.StepsLeft = b - 1
	dR = Fn10885(m, aA, 45, bn, c)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == bn {
		n = aA
		o = F
		p = E
		r = I
		q = 6
		goto b
	}
	bo = dR
	goto T
U:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
}
func Fn7645(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bf, bg, bh, bi, bj, K, bk, bl, bm, h, c, ap, bn, bo, bp int32
	var bq, br, bs, bt, i, bu, aq, v, ar, d, L, g, bv, N, bw, bx int32
	var as, O, at, by, j, bz, au, av, bA, bB, bC, bD, aw, k, bE, bF int32
	var bG, bH, bI, l, bJ, bK, bL, bM, bN, bO, e, ax, P, ay, Q, R int32
	var bP, bQ, bR, bS, bT, bU, bV, S, bW, bX, az, bY, T, w, bZ, aA int32
	var U, b0, aB, b1, b2, n, b3, b4, b5, b6, aC, o, V, b7, aD, b8 int32
	var E, W, X, b9, ca, aE, cb, aF, cc, cd, aG, x, aH, ce, aI, Y int32
	var cf, aJ, aK, aL, aM, aN, cg, ch, ci, cj, ck, cl, p, cm, cn, co int32
	var aO, cp, Z, cq, cr, F, cs, ct, aP, cu, aa, cv, aQ, aR, cw, aS int32
	var aT, cx, cy, cz, aU, G, cA, cB, H, cC, cD, cE, ab, cF, q, cG int32
	var cH, cI, cJ, cK, r, cL, cM, cN, cO, cP, cQ, f, aV, ac, aW, ad int32
	var ae, cR, cS, cT, cU, cV, cW, cX, af, cY, cZ, aX, c0, ag, y, c1 int32
	var aY, ah, c2, aZ, c3, c4, s, c5, c6, c7, c8, a0, t, ai, c9, a1 int32
	var da, I, aj, ak, db, dc, a2, dd, a3, de, df, a4, z, a5, dg, a6 int32
	var al, dh, a7, a8, a9, ba, bb, di, dj, dk, dl, dm, dn, u, do, dp int32
	var dq, bc, dr, am, ds, dt, J, du, dv, dw, an, bd, dx, be, A, dy int32
	var B, C, dz, dA, dB, dC, dD, dE, ao, dF, dG, dH int32
	D = 0
	bf = m.G1
	if bf == 2 {
		goto q
	}
	h = l0
	c = l1
	ap = D
r:
	bn = m.G1
	if bn == 2 {
		goto s
	}
	i = D
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	d = h
	L = D
	g = ap
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	N = L
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	O = N
	at = D
z:
	by = m.G1
	if by == 0 {
		goto A
	}
B:
	bD = m.G1
	aw = 0
	if base.B2i32(bD == aw)|base.B2i32(i == aw) != 0 {
		goto C
	}
	Z = d
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	F = Z
F:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 1) != 0 {
		goto G
	}
	aa = F
H:
	cv = m.G1
	if cv == 0 {
		goto I
	}
	aR = aa
J:
	cw = m.G1
	if cw == 0 {
		goto K
	}
	G = aR
e:
	cA = m.G1
	if cA == 0 {
		goto L
	}
	H = G
M:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(i == 2) != 0 {
		goto N
	}
O:
	cE = m.G1
	if cE == 0 {
		goto P
	}
	ab = H
Q:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
	am = ab
S:
	ds = m.G1
	if ds == 0 {
		goto T
	}
	J = am
U:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(i == 4) != 0 {
		goto V
	}
	an = J
W:
	if an != 0 {
		goto X
	}
	bd = 0
Y:
	dx = m.G1
	if dx != 0 {
		goto Z
	}
	be = bd
aa:
	A = be
b:
	dy = m.G1
	if dy == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 12
	bj = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	bl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	h = bk
	c = bl
	ap = bm
	goto r
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = C
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = B
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = g
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	m.StepsLeft = b
	return 0
s:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	i = bt
	goto t
u:
	if h == 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	v = h + 4
c:
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	d = 6
	L = base.B2i32(ar == c)
	g = ar
	goto v
h:
	switch h {
	case 0:
		v = 28510708
		goto c
	default:
	case 2:
		goto ac
	case 6:
		goto ad
	}
	if h&1 != 0 {
		goto ae
	}
	aq = 28512220
af:
	v = aq
	goto c
ad:
	v = 28510704
	goto c
ac:
	v = 28510700
	goto c
ae:
	aq = 28510636
	goto af
w:
	if L != 0 {
		A = d
		goto b
	}
	N = base.B2i32(c == 0)
	goto x
y:
	if N != 0 {
		G = d
		goto e
	}
	if c&3 != 0 {
		G = d
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bx & 31
	O = as
	at = base.B2i32(as == 2)
	goto z
A:
	if at != 0 {
		aR = d
		goto J
	}
	if O == 3 {
		ab = d
		goto Q
	}
	if O != 28 {
		G = d
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if g == j {
		A = d
		goto b
	}
	if j == 0 {
		goto d
	}
	if j&3 != 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if bz&31 != 2 {
		goto d
	}
	au = 88
	av = int32(*(*uint16)(unsafe.Add(a, uint32(j+au))))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(g+au))))
	if uint32(bA) <= uint32(av) {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g+52)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+av<<2)))
	if j == bC {
		A = d
		goto b
	}
d:
	goto B
C:
	k = 0
	bE = m.G1
	if bE == 2 {
		goto ag
	}
	e = c
	ax = k
	P = k
	ay = k
	Q = k
	R = k
ah:
	bP = m.G1
	if bP == 2 {
		goto ai
	}
	S = k
aj:
	bW = m.G1
	if bW == 0 {
		goto ak
	}
	T = ax
	w = ay
al:
	bZ = m.G1
	if bZ == 0 {
		goto am
	}
	U = T
an:
	b0 = m.G1
	aB = 0
	if base.B2i32(b0 == aB)|base.B2i32(S == aB) != 0 {
		goto ao
	}
	n = U
ap:
	b3 = m.G1
	if b3 == 0 {
		goto aq
	}
	o = P
	V = Q
ar:
	b7 = m.G1
	if b7 == 0 {
		goto as
	}
	E = n
	W = V
	X = R
at:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(S == 1) != 0 {
		goto au
	}
	aF = E
av:
	cc = m.G1
	if cc == 0 {
		goto aw
	}
	aG = o
ax:
	x = aG
f:
	if x != 0 {
		goto ay
	}
	aH = e + 16
az:
	ce = m.G1
	if ce != 0 {
		goto aA
	}
	aI = aH
aB:
	Y = aI
i:
	cf = m.G1
	if cf == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cp = m.G1
	if cp == 1 {
		B = d
		C = 0
		goto a
	}
	Z = aO
	goto D
ag:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 24
	bI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = bJ
	ax = bO
	P = bK
	ay = bL
	Q = bM
	R = bN
	goto ah
k:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aN
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aM
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 24
	aO = 0
	goto j
ai:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	S = bV
	goto aj
ak:
	bX = m.G0
	az = bX - 16
	m.G0 = az
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	T = base.B2i32(bY&1 == 0)
	w = az
	goto al
am:
	if T == 0 {
		goto aD
	}
aE:
	Y = e + 16
	goto i
aF:
	U = aA
	goto an
aD:
	aA = *(*int32)(unsafe.Add(a, uint32(e+96)))
	if aA != 0 {
		goto aF
	}
	goto aE
ao:
	m.StepsLeft = b - 1
	b1 = Fn4348(m)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		aJ = U
		aK = P
		aL = Q
		aM = R
		aN = 0
		goto k
	}
	n = b1
	goto ap
aq:
	if n == 0 {
		goto l
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(n+72))))
	if b4 != 0 {
		goto l
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+73))))
	if b5 == 0 {
		Y = e + 16
		goto i
	}
l:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aC = 0
	o = aC
	V = base.B2i32(b6&1 == aC)
	goto ar
as:
	if V != 0 {
		x = o
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+96)))
	if aD == 0 {
		x = o
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	E = b8
	W = aD
	X = w + 12
	goto at
au:
	m.StepsLeft = b - 1
	ca = Fn9434(m, W, E, X)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cb = m.G1
	if cb == aE {
		aJ = E
		aK = o
		aL = W
		aM = X
		aN = aE
		goto k
	}
	aF = ca
	goto av
aw:
	if aF == 0 {
		x = o
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aG = cd
	goto ax
ay:
	aH = x
	goto az
aA:
	aI = e
	goto aB
aC:
	m.G0 = w + 16
	aO = Y
	goto j
E:
	cr = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	F = cr
	goto F
G:
	m.StepsLeft = b - 1
	ct = Fn7647(m, g, F)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cu = m.G1
	if cu == aP {
		B = F
		C = aP
		goto a
	}
	aa = ct
	goto H
I:
	if aa != 0 {
		goto aG
	}
	aQ = 0
aH:
	m.StepsLeft = b
	return aQ
aG:
	aQ = 6
	goto aH
K:
	aS = 88
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+aS))))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(g+aS))))
	if uint32(cx) <= uint32(aT) {
		A = 0
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g+52)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+aT<<2)))
	if c == cz {
		goto aI
	}
	aU = 0
aJ:
	m.StepsLeft = b
	return aU
aI:
	aU = 6
	goto aJ
L:
	cB = *(*int32)(unsafe.Add(a, _consts[13]))
	H = cB
	goto M
N:
	m.StepsLeft = b - 1
	Fn5083(m, H, 25290002, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		B = H
		C = 2
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	q = 0
	cG = m.G1
	if cG == 2 {
		goto aK
	}
	f = c
	aV = q
	ac = q
	aW = q
	ad = q
	ae = q
aL:
	cR = m.G1
	if cR == 2 {
		goto aM
	}
	af = q
aN:
	cY = m.G1
	if cY == 0 {
		goto aO
	}
	ag = aV
	y = aW
aP:
	c1 = m.G1
	if c1 == 0 {
		goto aQ
	}
	ah = ag
aR:
	c2 = m.G1
	aZ = 0
	if base.B2i32(c2 == aZ)|base.B2i32(af == aZ) != 0 {
		goto aS
	}
	s = ah
aT:
	c5 = m.G1
	if c5 == 0 {
		goto aU
	}
	t = ac
	ai = ad
aV:
	c9 = m.G1
	if c9 == 0 {
		goto aW
	}
	I = s
	aj = ai
	ak = ae
aX:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(af == 1) != 0 {
		goto aY
	}
	a3 = I
aZ:
	de = m.G1
	if de == 0 {
		goto a0
	}
	a4 = t
a1:
	z = a4
g:
	if z != 0 {
		goto a2
	}
	a5 = f + 16
a3:
	dg = m.G1
	if dg != 0 {
		goto a4
	}
	a6 = a5
a5:
	al = a6
m:
	dh = m.G1
	if dh == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dr = m.G1
	if dr == 1 {
		B = ab
		C = 3
		goto a
	}
	am = bc
	goto S
aK:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 24
	cK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(r)))
	cM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = cL
	aV = cQ
	ac = cM
	aW = cN
	ad = cO
	ae = cP
	goto aL
o:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bb
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ba
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 24
	bc = 0
	goto n
aM:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	af = cX
	goto aN
aO:
	cZ = m.G0
	aX = cZ - 16
	m.G0 = aX
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	ag = base.B2i32(c0&1 == 0)
	y = aX
	goto aP
aQ:
	if ag == 0 {
		goto a7
	}
a8:
	al = f + 16
	goto m
a9:
	ah = aY
	goto aR
a7:
	aY = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if aY != 0 {
		goto a9
	}
	goto a8
aS:
	m.StepsLeft = b - 1
	c3 = Fn4348(m)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		a7 = ah
		a8 = ac
		a9 = ad
		ba = ae
		bb = 0
		goto o
	}
	s = c3
	goto aT
aU:
	if s == 0 {
		goto p
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(s+72))))
	if c6 != 0 {
		goto p
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(s+73))))
	if c7 == 0 {
		al = f + 16
		goto m
	}
p:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	a0 = 0
	t = a0
	ai = base.B2i32(c8&1 == a0)
	goto aV
aW:
	if ai != 0 {
		z = t
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if a1 == 0 {
		z = t
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	I = da
	aj = a1
	ak = y + 12
	goto aX
aY:
	m.StepsLeft = b - 1
	dc = Fn9434(m, aj, I, ak)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dd = m.G1
	if dd == a2 {
		a7 = I
		a8 = t
		a9 = aj
		ba = ak
		bb = a2
		goto o
	}
	a3 = dc
	goto aZ
a0:
	if a3 == 0 {
		z = t
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a4 = df
	goto a1
a2:
	a5 = z
	goto a3
a4:
	a6 = f
	goto a5
a6:
	m.G0 = y + 16
	bc = al
	goto n
T:
	dt = *(*int32)(unsafe.Add(a, uint32(am+44)))
	J = dt
	goto U
V:
	m.StepsLeft = b - 1
	dv = Fn7647(m, g, J)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		B = J
		C = 4
		goto a
	}
	an = dv
	goto W
X:
	bd = 6
	goto Y
Z:
	be = an
	goto aa
ab:
	m.StepsLeft = b
	return A
}
func Fn7648(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aO, aP, aQ, aR, aS, g, aT, aU, aV, aW, aX, aY, aZ, e, b int32
	var aq, h, i, ar, d, a0, a1, a2, a3, a4, a5, a6, l, a7, a8, as int32
	var p, q, a9, ba, r, at, ai, H, au, aj, av, aw, I, J, s, bb int32
	var ak, ax, K, bc, ay, al, bd, be, bf, bg, bh, az, bi, bj, aA, aB int32
	var bk, bl, bm, bn, bo, bp, bq, aC, br, bs, aD, bt, L, N, bu, bv int32
	var aE, O, bw, aF, bx, by, aG, am, bz, bA, bB, bC, bD, bE, bF, aH int32
	var bG, bH, bI, aI, bJ, f, bK, bL, bM, bN, aJ, n, P, bO, an, bP int32
	var Q, t, u, bQ, bR, aK, bS, R, bT, bU, aL, o, S, T, U, aM int32
	var bV, aN, V, W, X, Y, Z, bW, bX, aa, bY, bZ, b0, ao, b1, v int32
	var w, x, y, z, b2, b3, ab, b4, b5, b6, ac, ad, ae, af, ag, ah int32
	var b7, b8, ap, b9, ca, cb, A, B, C, D, E, F, G, cc, cd, ce int32
	var cf, cg, ch, j, ci, cj, ck int32
	k = 0
	aO = m.G1
	if aO == 2 {
		goto i
	}
	e = l0
	b = l1
	aq = k
	h = k
	i = k
	ar = k
	d = k
j:
	a0 = m.G1
	if a0 == 2 {
		goto k
	}
	l = k
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	p = aq
	q = ar
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	I = p
	J = h
	s = i
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	K = I
r:
	bc = m.G1
	ay = 0
	if base.B2i32(bc == ay)|base.B2i32(l == ay) != 0 {
		goto s
	}
	f = J
t:
	bK = m.G1
	if bK == 0 {
		goto u
	}
	n = K
	P = s
v:
	bO = m.G1
	if bO == 0 {
		goto w
	}
	Q = f
	t = P
	u = d
x:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
	R = Q
z:
	bT = m.G1
	if bT == 0 {
		goto A
	}
	aL = n
B:
	o = aL
	S = R
	T = t
	U = u
b:
	if o != 0 {
		goto C
	}
	aM = b + 16
D:
	bV = m.G1
	if bV != 0 {
		goto E
	}
	aN = aM
F:
	V = o
	W = S
	X = T
	Y = U
	Z = aN
e:
	bW = m.G1
	if bW == 0 {
		goto G
	}
	aa = Z
H:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(l == 2) != 0 {
		goto I
	}
	ao = aa
J:
	b1 = m.G1
	if b1 == 0 {
		goto K
	}
	v = ao
	w = V
	x = W
	y = X
	z = Y
c:
	b2 = m.G1
	if b2 == 0 {
		goto L
	}
	ab = e
M:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
O:
	b6 = m.G1
	if b6 == 0 {
		goto P
	}
	ac = ab
	ad = v
	ae = w
	af = x
	ag = y
	ah = z
d:
	b7 = m.G1
	if b7 == 0 {
		goto Q
	}
	ap = ac
R:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(l == 4) != 0 {
		goto S
	}
T:
	cb = m.G1
	if cb == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 28
	aS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = aT
	b = aZ
	aq = aU
	h = aV
	i = aW
	ar = aX
	d = aY
	goto j
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = G
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = F
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 28
	m.StepsLeft = c
	return 0
k:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	l = a6
	goto l
m:
	a8 = m.G0
	as = a8 - 16
	m.G0 = as
	p = base.B2i32(e == 0)
	q = as
	goto n
o:
	if p != 0 {
		v = b
		w = p
		x = h
		y = i
		z = d
		goto c
	}
	if e&3 != 0 {
		v = b
		w = p
		x = h
		y = i
		z = d
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	r = ba & 31
	at = 2
	if base.B2i32(uint32(at) <= uint32(r-at))&base.B2i32(r != 28) != 0 {
		v = b
		w = r
		x = h
		y = i
		z = d
		goto c
	}
	if b == 0 {
		ac = e
		ad = b
		ae = r
		af = h
		ag = i
		ah = d
		goto d
	}
	if b&3 != 0 {
		ac = e
		ad = b
		ae = r
		af = h
		ag = i
		ah = d
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	H = ai & 31
	au = 2
	aj = base.B2i32(uint32(H-au) < uint32(au))
	if aj == 0 {
		goto V
	}
	aw = H
W:
	I = base.B2i32(ai&65536 == 0)
	J = aw
	s = aj
	goto p
V:
	av = base.B2i32(H != 28)
	if H != 28 {
		ac = e
		ad = b
		ae = ai
		af = av
		ag = aj
		ah = d
		goto d
	}
	aw = av
	goto W
q:
	if I == 0 {
		goto X
	}
	ax = I
Y:
	V = ax
	W = J
	X = s
	Y = d
	Z = b + 16
	goto e
Z:
	K = ak
	goto r
X:
	ak = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if ak != 0 {
		goto Z
	}
	ax = ak
	goto Y
s:
	al = 0
	bd = m.G1
	if bd == 2 {
		goto aa
	}
	aA = al
	aB = al
ab:
	bk = m.G1
	if bk == 2 {
		goto ac
	}
	aC = al
ad:
	br = m.G1
	if br == 0 {
		goto ae
	}
	L = aA
	N = aB
af:
	bu = m.G1
	if bu == 0 {
		goto ag
	}
	O = L
ah:
	bw = m.G1
	aF = 0
	if base.B2i32(bw == aF)|base.B2i32(aC == aF) != 0 {
		goto ai
	}
	aG = O
aj:
	am = aG
f:
	bz = m.G1
	if bz == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bJ = m.G1
	if bJ == 1 {
		A = e
		B = b
		C = K
		D = J
		E = s
		F = d
		G = 0
		goto a
	}
	f = aI
	goto t
aa:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(az)))
	bj = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = bi
	aB = bj
	goto ab
al:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = O
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = N
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	aI = 0
	goto g
ac:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	aC = bq
	goto ad
ae:
	bs = m.G0
	aD = bs - 16
	m.G0 = aD
	bt = *(*int32)(unsafe.Add(a, _consts[67]))
	L = bt
	N = aD
	goto af
ag:
	if L == 0 {
		goto am
	}
	bv = *(*int32)(unsafe.Add(a, _consts[68]))
	if bv == 0 {
		am = L
		goto f
	}
	m.StepsLeft = c - 1
	aE = Fn11144(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aE
	O = aE
	goto ah
am:
	am = 28494832
	goto f
ai:
	m.StepsLeft = c - 1
	bx = Fn11198(m, O)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto al
	}
	aG = bx
	goto aj
ak:
	m.G0 = N + 16
	aI = am
	goto g
u:
	if f == 0 {
		goto h
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if bL != 0 {
		goto h
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if bM == 0 {
		V = K
		W = f
		X = s
		Y = d
		Z = b + 16
		goto e
	}
h:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aJ = 0
	n = aJ
	P = base.B2i32(bN&1 == aJ)
	goto v
w:
	if P != 0 {
		o = n
		S = f
		T = P
		U = d
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if an == 0 {
		o = n
		S = f
		T = an
		U = d
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = bP
	t = an
	u = q + 12
	goto x
y:
	m.StepsLeft = c - 1
	bR = Fn9434(m, t, Q, u)
	a = m.M
	c = m.StepsLeft
	aK = 1
	bS = m.G1
	if bS == aK {
		A = e
		B = b
		C = n
		D = Q
		E = t
		F = u
		G = aK
		goto a
	}
	R = bR
	goto z
A:
	if R == 0 {
		o = n
		S = R
		T = t
		U = u
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aL = bU
	goto B
C:
	aM = o
	goto D
E:
	aN = b
	goto F
G:
	bX = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	aa = bX
	goto H
I:
	m.StepsLeft = c - 1
	bZ = Fn7647(m, e, aa)
	a = m.M
	c = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		A = e
		B = aa
		C = V
		D = W
		E = X
		F = Y
		G = 2
		goto a
	}
	ao = bZ
	goto J
K:
	m.G0 = q + 16
	m.StepsLeft = c
	return ao
L:
	b3 = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = b3
	goto M
N:
	m.StepsLeft = c - 1
	Fn5083(m, ab, 25290002, 0)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		A = ab
		B = v
		C = w
		D = x
		E = y
		F = z
		G = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	b8 = *(*int32)(unsafe.Add(a, _consts[13]))
	ap = b8
	goto R
S:
	m.StepsLeft = c - 1
	Fn5083(m, ap, 25290002, 0)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		A = ap
		B = ad
		C = ae
		D = af
		E = ag
		F = ah
		G = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7694(m *base.Module, l0 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, a8, a9, ba, bb, bc, L, bd, be, c, ap, bf, bg, bh, bi, bj int32
	var bk, bl, d, bm, N, bn, bo, w, bp, bq, x, br, aq, ar, bs, bt int32
	var bu, bv, bw, O, bx, by, bz, l, P, as, bA, bB, bC, bD, bE, bF int32
	var bG, at, bH, n, bI, au, av, bJ, bK, y, bL, aw, bM, bN, z, bO int32
	var bP, bQ, bR, bS, bT, Q, bU, bV, bW, R, bX, A, bY, bZ, S, b0 int32
	var b1, b2, b3, b4, b5, ax, b6, b7, T, U, b8, b9, ca, cb, cc, cd int32
	var ce, cf, ay, cg, ch, ci, cj, ck, cl, cm, cn, az, co, cp, cq, aA int32
	var cr, cs, aB, ct, cu, o, cv, cw, B, cx, aC, cy, cz, cA, cB, cC int32
	var V, cD, cE, cF, p, W, aD, cG, cH, cI, cJ, cK, cL, cM, aE, cN int32
	var q, cO, aF, aG, cP, cQ, C, cR, aH, cS, cT, D, cU, cV, cW, cX int32
	var cY, cZ, X, c0, c1, c2, Y, c3, E, c4, aI, Z, c5, c6, c7, c8 int32
	var c9, da, aJ, db, F, dc, dd, de, df, dg, dh, di, aa, dj, aK, dk int32
	var dl, dm, aL, aM, dn, aN, do, dp, dq, aO, dr, ds, dt, du, dv, dw int32
	var aP, dx, dy, dz, dA, dB, aQ, dC, dD, G, dE, aR, dF, dG, dH, dI int32
	var dJ, ab, dK, dL, dM, r, ac, aS, dN, dO, dP, dQ, dR, dS, dT, aT int32
	var dU, s, dV, aU, aV, dW, dX, H, dY, aW, dZ, d0, I, d1, d2, d3 int32
	var d4, d5, d6, ad, d7, d8, d9, ae, ea, J, eb, aX, af, ec, ed, ee int32
	var t, ef, eg, K, eh, ei, ej, u, ek, el, aY, aZ, em, en, eo, ag int32
	var ep, ah, eq, er, es, et, eu, ev, a0, ew, ex, ai, aj, ey, ez, eA int32
	var eB, eC, eD, eE, eF, a1, eG, eH, eI, eJ, eK, eL, eM, eN, a2, eO int32
	var eP, eQ, eR, eS, f, g, h, eT, eU, eV, eW, eX, eY, ak, eZ, e0 int32
	var e1 int32
	var e2, e, e3, e4, al, e5, k, a3, a4, a5, a6, a7, am, v, e6, an float64
	var j, e7, i float64
	ao = 0
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	c = l0
	ap = ao
	e = float64(0)
l:
	bf = m.G1
	if bf == 2 {
		goto m
	}
	d = ao
n:
	bm = m.G1
	if bm != 0 {
		goto o
	}
	N = base.B2i32(c == 0)
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	w = N
r:
	bp = m.G1
	if bp == 0 {
		goto s
	}
	x = w
t:
	br = m.G1
	aq = 0
	if base.B2i32(br == aq)|base.B2i32(d == aq) != 0 {
		goto u
	}
	A = x
v:
	bY = m.G1
	if bY == 0 {
		goto w
	}
	S = A
x:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
z:
	cs = m.G1
	if cs == 0 {
		goto A
	}
	aB = S
B:
	ct = m.G1
	if ct == 0 {
		goto C
	}
	o = aB
D:
	cv = m.G1
	if cv == 0 {
		goto E
	}
	B = o
F:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
	E = B
H:
	c4 = m.G1
	if c4 == 0 {
		goto I
	}
	Z = E
J:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
	am = e
L:
	dB = m.G1
	if dB == 0 {
		goto M
	}
	aQ = Z
	v = am
N:
	dC = m.G1
	if dC == 0 {
		goto O
	}
	G = aQ
P:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
	J = G
R:
	eb = m.G1
	if eb == 0 {
		goto S
	}
	af = J
T:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	an = v
V:
	ee = m.G1
	if ee == 0 {
		goto W
	}
	t = af
	j = an
b:
	ef = m.G1
	if ef == 0 {
		goto X
	}
	K = t
Y:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(d == 6) != 0 {
		goto Z
	}
	u = K
aa:
	ek = m.G1
	el = m.G1
	if el != 0 {
		goto ab
	}
	aY = base.B2i32(u == 0)
ac:
	if aY != 0 {
		goto ad
	}
	aZ = 1
ae:
	if aZ != 0 {
		goto af
	}
	ah = c
ag:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 8) != 0 {
		goto ah
	}
ai:
	eS = m.G1
	if eS == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	e2 = *(*float64)(unsafe.Add(a, uint32(L)+8))
	be = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c = bd
	ap = be
	e = e2
	goto l
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = h
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = f
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = g
	*(*float64)(unsafe.Add(a, uint32(ak)+8)) = i
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 16
	m.StepsLeft = b
	return float64(0)
m:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	d = bl
	goto n
o:
	N = ap
	goto p
q:
	if N == 0 {
		goto ak
	}
al:
	w = base.B2i32(c&1 == 0)
	goto r
ak:
	bo = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		aB = bo
		goto B
	}
	goto al
s:
	if w != 0 {
		S = w
		goto x
	}
	bq = *(*int32)(unsafe.Add(a, _consts[12]))
	x = bq
	goto t
u:
	ar = 0
	bs = m.G1
	if bs == 2 {
		goto am
	}
	l = x
	P = 3505
	as = ar
an:
	bA = m.G1
	if bA == 2 {
		goto ao
	}
	at = ar
ap:
	bH = m.G1
	if bH == 0 {
		goto aq
	}
	n = as
ar:
	bI = m.G1
	au = 0
	if base.B2i32(bI == au)|base.B2i32(at == au) != 0 {
		goto as
	}
	y = l
at:
	bL = m.G1
	if bL == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bX = m.G1
	if bX == 1 {
		f = c
		g = x
		i = e
		h = 0
		goto a
	}
	A = R
	goto v
am:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 12
	bw = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	by = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(O)+8))
	l = bx
	P = by
	as = bz
	goto an
av:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = av
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = n
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	R = 0
	goto c
ao:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	at = bG
	goto ap
aq:
	if l != 0 {
		n = 0
		goto ar
	}
	R = 1
	goto c
as:
	av = 0
	m.StepsLeft = b - 1
	bJ = Fn10876(m, l, P, av)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto av
	}
	y = bJ
	goto at
au:
	if y == 0 {
		z = n
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if aw == 0 {
		z = n
		goto d
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bM&15 == 7 {
		z = n
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	z = int32(uint32(bN)>>20) & 1
d:
	R = z
	goto c
w:
	bZ = base.B2i32(A == 0)
	if A == 0 {
		t = bZ
		j = e
		goto b
	}
	m.StepsLeft = b
	return base.F64_convert_i32_s(c >> 1)
y:
	b1 = m.G1
	if b1 == 2 {
		goto aw
	}
	T = c
	U = 25187828
ax:
	b8 = m.G1
	b9 = m.G1
	if b9 == 2 {
		goto ay
	}
	ay = 0
az:
	if base.B2i32(b8 == 0)|base.B2i32(ay == 0) != 0 {
		goto aA
	}
aB:
	ch = m.G1
	if ch == 0 {
		goto aC
	}
aD:
	aA = 1
	cr = m.G1
	if cr == aA {
		f = c
		g = S
		i = e
		h = aA
		goto a
	}
	goto z
aw:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 8
	b5 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	b7 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	T = b6
	U = b7
	goto ax
aE:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(az))) = T
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = U
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	goto aD
ay:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ay = cf
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5146(m, T, U, 25176534)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	o = cu&31 - 4
	goto D
E:
	switch o {
	case 0:
		goto aF
	default:
		t = o
		j = e
		goto b
	case 6:
	case 11:
		aQ = o
		v = e
		goto N
	}
	cw = *(*int32)(unsafe.Add(a, _consts[12]))
	B = cw
	goto F
aF:
	e3 = *(*float64)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b
	return e3
G:
	aC = 0
	cy = m.G1
	if cy == 2 {
		goto aG
	}
	p = B
	W = 3505
	aD = aC
aH:
	cG = m.G1
	if cG == 2 {
		goto aI
	}
	aE = aC
aJ:
	cN = m.G1
	if cN == 0 {
		goto aK
	}
	q = aD
aL:
	cO = m.G1
	aF = 0
	if base.B2i32(cO == aF)|base.B2i32(aE == aF) != 0 {
		goto aM
	}
	C = p
aN:
	cR = m.G1
	if cR == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c3 = m.G1
	if c3 == 1 {
		f = c
		g = B
		i = e
		h = 2
		goto a
	}
	E = Y
	goto H
aG:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	cE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(V)+8))
	p = cD
	W = cE
	aD = cF
	goto aH
aP:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aG
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(X))) = p
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = q
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	Y = 0
	goto e
aI:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aE = cM
	goto aJ
aK:
	if p != 0 {
		q = 0
		goto aL
	}
	Y = 1
	goto e
aM:
	aG = 0
	m.StepsLeft = b - 1
	cP = Fn10876(m, p, W, aG)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aP
	}
	C = cP
	goto aN
aO:
	if C == 0 {
		D = q
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if aH == 0 {
		D = q
		goto f
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cS&15 == 7 {
		D = q
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C)))
	D = int32(uint32(cT)>>20) & 1
f:
	Y = D
	goto e
I:
	aI = base.B2i32(E == 0)
	if E == 0 {
		t = aI
		j = e
		goto b
	}
	Z = aI
	goto J
K:
	c6 = m.G1
	if c6 == 2 {
		goto aQ
	}
	F = c
	al = float64(0)
aR:
	dc = m.G1
	if dc == 2 {
		goto aS
	}
	aa = 0
aT:
	dj = m.G1
	aK = 0
	if base.B2i32(dj == aK)|base.B2i32(aa == aK) != 0 {
		goto aU
	}
	k = al
aV:
	dl = m.G1
	dm = m.G1
	if dm != 0 {
		goto aW
	}
	aL = base.F64_ne(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000)))
aX:
	if aL != 0 {
		goto aY
	}
	aM = 1
aZ:
	if aM != 0 {
		goto a0
	}
	a5 = k
a1:
	dq = m.G1
	if dq == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dA = m.G1
	if dA == 1 {
		f = c
		g = Z
		i = e
		h = 3
		goto a
	}
	am = a7
	goto L
aQ:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 12
	da = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(aJ)))
	e4 = *(*float64)(unsafe.Add(a, uint32(aJ)+4))
	F = db
	al = e4
	goto aR
j:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = aO
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = F
	*(*float64)(unsafe.Add(a, uint32(aP)+4)) = a6
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 12
	a7 = float64(0)
	goto i
aS:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aa = di
	goto aT
aU:
	m.StepsLeft = b - 1
	e5 = Fn4281(m, F)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		a6 = al
		aO = 0
		goto j
	}
	k = e5
	goto aV
aW:
	aL = F
	goto aX
aY:
	aM = dl
	goto aZ
a0:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(aa == 1) != 0 {
		goto a3
	}
a4:
	dp = m.G1
	if dp != 0 {
		goto a5
	}
	if base.F64_lt(k, float64(0)) != 0 {
		goto a6
	}
	a3 = math.Float64frombits(uint64(0x7ff0000000000000))
a7:
	a4 = a3
a8:
	a5 = a4
	goto a1
a3:
	m.StepsLeft = b - 1
	Fn5101(m, 25273810, 0)
	a = m.M
	b = m.StepsLeft
	aN = 1
	do = m.G1
	if do == aN {
		a6 = k
		aO = aN
		goto j
	}
	goto a4
a5:
	a4 = k
	goto a8
a6:
	a3 = math.Float64frombits(uint64(0xfff0000000000000))
	goto a7
a2:
	a7 = a5
	goto i
M:
	m.StepsLeft = b
	return am
O:
	dD = *(*int32)(unsafe.Add(a, _consts[47]))
	G = dD
	goto P
Q:
	aR = 0
	dF = m.G1
	if dF == 2 {
		goto a9
	}
	r = G
	ac = 3505
	aS = aR
ba:
	dN = m.G1
	if dN == 2 {
		goto bb
	}
	aT = aR
bc:
	dU = m.G1
	if dU == 0 {
		goto bd
	}
	s = aS
be:
	dV = m.G1
	aU = 0
	if base.B2i32(dV == aU)|base.B2i32(aT == aU) != 0 {
		goto bf
	}
	H = r
bg:
	dY = m.G1
	if dY == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ea = m.G1
	if ea == 1 {
		f = c
		g = G
		i = v
		h = 4
		goto a
	}
	J = ae
	goto R
a9:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 12
	dJ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(ab)))
	dL = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	r = dK
	ac = dL
	aS = dM
	goto ba
bi:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aV
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = r
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = s
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	ae = 0
	goto g
bb:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aT = dT
	goto bc
bd:
	if r != 0 {
		s = 0
		goto be
	}
	ae = 1
	goto g
bf:
	aV = 0
	m.StepsLeft = b - 1
	dW = Fn10876(m, r, ac, aV)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto bi
	}
	H = dW
	goto bg
bh:
	if H == 0 {
		I = s
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if aW == 0 {
		I = s
		goto h
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if dZ&15 == 7 {
		I = s
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	I = int32(uint32(d0)>>20) & 1
h:
	ae = I
	goto g
S:
	aX = base.B2i32(J == 0)
	if J == 0 {
		t = aX
		j = v
		goto b
	}
	af = aX
	goto T
U:
	m.StepsLeft = b - 1
	e6 = Fn7692(m, c)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		f = c
		g = af
		i = v
		h = 5
		goto a
	}
	an = e6
	goto V
W:
	m.StepsLeft = b
	return an
X:
	eg = *(*int32)(unsafe.Add(a, _consts[69]))
	K = eg
	goto Y
Z:
	m.StepsLeft = b - 1
	ei = Fn7645(m, c, K)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		f = c
		g = K
		i = j
		h = 6
		goto a
	}
	u = ei
	goto aa
ab:
	aY = u
	goto ac
ad:
	aZ = ek
	goto ae
af:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(d == 7) != 0 {
		goto bj
	}
	ag = c
bk:
	ep = m.G1
	if ep == 0 {
		goto bl
	}
	ah = ag
	goto ag
bj:
	m.StepsLeft = b - 1
	en = Fn7669(m, c, 4, 25187828, 3505)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		f = c
		g = u
		i = j
		h = 7
		goto a
	}
	ag = en
	goto bk
bl:
	e7 = *(*float64)(unsafe.Add(a, uint32(ag+12)))
	m.StepsLeft = b
	return e7
ah:
	er = m.G1
	if er == 2 {
		goto bm
	}
	ai = ah
	aj = 25187828
bn:
	ey = m.G1
	ez = m.G1
	if ez == 2 {
		goto bo
	}
	a1 = 0
bp:
	if base.B2i32(ey == 0)|base.B2i32(a1 == 0) != 0 {
		goto bq
	}
br:
	eH = m.G1
	if eH == 0 {
		goto bs
	}
bt:
	eR = m.G1
	if eR == 1 {
		f = ah
		g = u
		i = j
		h = 8
		goto a
	}
	goto ai
bm:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 8
	ev = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(a0)))
	ex = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ai = ew
	aj = ex
	goto bn
bu:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ai
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aj
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 8
	goto bt
bo:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	a1 = eF
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn5146(m, ai, aj, 25176534)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto bu
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8064(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO, aP, b, y int32
	var ac, ad, ae, af, K, aQ, aR, aS, aT, aU, aV, aW, h, aX, aY, z int32
	var ag, ah, L, N, ai, O, i, j, aZ, P, aj, A, Q, ak, B, R int32
	var a0, C, l, S, d, T, a1, a2, al, am, D, k, E, a3, an, ao int32
	var ap, n, o, p, F, a4, a5, G, a6, aq, U, a7, a8, a9, ar, ba int32
	var bb, as, at, au, V, W, X, bc, av, bd, be, aw, ax, Y, Z, H int32
	var q, I, bf, bg, bh, ay, bi, az, aA, aa, bj, r, J, bk, bl, bm int32
	var bn, bo, aB, ab, aC, bp, bq, aD, br, s, t, u, v, w, x, bs int32
	var bt, bu, bv, bw, bx, f, by, bz, bA int32
	g = 0
	aE = m.G1
	if aE == 2 {
		goto d
	}
	b = l0
	y = l1
	ac = g
	ad = g
	ae = g
	af = g
	K = g
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	h = g
g:
	aX = m.G1
	if aX == 0 {
		goto h
	}
	C = y
	l = ac
	S = ad
	d = ae
	T = af
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	D = C
	k = l
	E = T
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	n = D
	o = S
	p = E
	F = K
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	G = F
o:
	a6 = m.G1
	aq = 0
	if base.B2i32(a6 == aq)|base.B2i32(h == aq) != 0 {
		goto p
	}
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
	at = n
	au = k
s:
	V = at
	W = au
	X = G
t:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
v:
	be = m.G1
	if be == 0 {
		goto w
	}
	ax = V
x:
	Y = ax
	Z = W
	H = o
	q = p
	I = X
y:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
A:
	bh = m.G1
	if bh == 0 {
		goto B
	}
	r = Y
	J = Z
C:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
G:
	bo = m.G1
	if bo == 0 {
		goto H
	}
	aB = r
	ab = J
	aC = q
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
K:
	aD = aC
L:
	br = m.G1
	if br == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 28
	aI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b = aJ
	y = aK
	ac = aL
	ad = aP
	ae = aM
	af = aN
	K = aO
	goto e
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = x
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 28
	m.StepsLeft = c
	return 0
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	h = aW
	goto g
h:
	aY = m.G0
	z = aY - 32
	m.G0 = z
	ag = b + 40
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	L = 16
	N = z + 12
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = ai
	O = 2
	i = ah
	j = ai
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[70]))))
	if P == -1 {
		goto N
	}
	if L <= P {
		goto O
	}
	aj = L * j
	A = aj + P
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(L)*base.I64_extend_i32_u(j))>>32) == 0)&base.B2i32(uint32(aj) <= uint32(A)) == 0 {
		goto P
	}
Q:
	Q = i + 1
	if O < 0 {
		i = Q
		j = A
		goto b
	}
	ak = O - 1
	if ak != 0 {
		O = ak
		i = Q
		j = A
		goto b
	}
	B = A
	R = Q
c:
	*(*int32)(unsafe.Add(a, uint32(y))) = R - ah
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = B
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	C = a0
	l = ag
	S = N
	d = z
	T = B
	goto i
N:
	B = j
	R = i
	goto c
O:
	B = j
	R = i
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	goto Q
j:
	if C != 0 {
		aB = C
		ab = l
		aC = T
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	al = a2 - 2
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	am = *(*int32)(unsafe.Add(a, uint32(b+184)))
	D = al
	k = am
	E = base.B2i32(am == 0)
	goto k
l:
	if E != 0 {
		Y = D
		Z = k
		H = S
		q = E
		I = K
		goto y
	}
	an = b + 48
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = D - ao
	n = ap
	o = ao
	p = an
	F = base.B2i32(ap <= 0)
	goto m
n:
	if F != 0 {
		V = n
		W = k
		X = F
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b+156)))
	G = a5
	goto o
p:
	U = 0
	m.StepsLeft = c - 1
	Fn8038(m, b, k, o, n, G, U, U)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		s = n
		t = k
		u = o
		v = p
		w = G
		x = U
		goto a
	}
	goto q
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(b+196))) = a9
	ar = b + 200
	ba = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+36)))
	as = ba - bb
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	at = ar
	au = as
	goto s
u:
	m.StepsLeft = c - 1
	Fn7806(m, b, 321, 8863)
	a = m.M
	c = m.StepsLeft
	av = 1
	bd = m.G1
	if bd == av {
		s = V
		t = W
		u = o
		v = p
		w = X
		x = av
		goto a
	}
	goto v
w:
	aw = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	ax = aw
	goto x
z:
	m.StepsLeft = c - 1
	Fn7807(m, b, 321, 8866)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		s = Y
		t = Z
		u = H
		v = q
		w = I
		x = 2
		goto a
	}
	goto A
B:
	ay = b + 40
	bi = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bi + 2
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	aa = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = az - aa
	bj = *(*int32)(unsafe.Add(a, uint32(b+48)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bj - aa
	r = d + 16
	J = aa
	goto C
D:
	m.StepsLeft = c - 1
	Fn7821(m, b, r, 25265798)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		s = r
		t = J
		u = H
		v = q
		w = I
		x = 3
		goto a
	}
	goto E
F:
	m.StepsLeft = c - 1
	Fn7807(m, b, 321, 8126)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		s = r
		t = J
		u = H
		v = q
		w = I
		x = 4
		goto a
	}
	goto G
H:
	aD = 0
	goto L
J:
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + bq
	goto K
M:
	m.G0 = d + 32
	m.StepsLeft = c
	return aD
}
func Fn8177(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aU, aV, aW, aX, aY, j, aZ, a0, a1, a2, a3, a4, a5, c, e int32
	var aa, ab, E, ac, F, a6, a7, a8, a9, ba, bb, bc, G, bd, ad, H int32
	var d, be, bf, bg, I, ae, af, p, J, ag, bh, K, L, bi, ah, r int32
	var bj, bk, bl, bm, bn, s, bo, bp, bq, br, g, n, q, ai, bs, bt int32
	var bu, bv, bw, bx, by, N, bz, o, bA, bB, aj, ak, al, t, u, bC int32
	var O, am, bD, an, bE, bF, bG, ao, bH, ap, v, w, bI, bJ, P, bK int32
	var aq, bL, bM, ar, as, at, au, bN, bO, bP, bQ, bR, bS, x, bT, bU int32
	var bV, av, bW, aw, bX, ax, bY, bZ, Q, ay, b0, b1, R, S, az, b2 int32
	var h, T, aA, b3, i, b4, b5, y, b6, b7, z, U, V, A, B, C int32
	var W, b8, b9, ca, cb, cc, cd, aB, ce, cf, X, Y, cg, ch, ci, cj int32
	var ck, cl, cm, aC, cn, aD, co, cp, D, Z, cq, aE, cr, cs, aF, ct int32
	var cu, cv, cw, cx, cy, cz, aG, cA, cB, cC, aH, aI, cD, aJ, cE, aK int32
	var cF, cG, cH, cI, aL, aM, f, cJ, aN, aO, aP, aQ, aR, aS, aT, cK int32
	var cL, cM, cN, cO, cP, k, cQ, cR, cS int32
	l = 0
	aU = m.G1
	if aU == 2 {
		goto k
	}
	c = l0
	e = l1
	aa = l
	ab = l
	E = l
	ac = l
	F = l
l:
	a6 = m.G1
	if a6 == 2 {
		goto m
	}
	G = l
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
	H = aa
	d = ac
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	K = H
	L = ab
r:
	bi = m.G1
	ah = 0
	if base.B2i32(bi == ah)|base.B2i32(G == ah) != 0 {
		goto s
	}
	aw = K
t:
	bX = m.G1
	if bX == 0 {
		goto u
	}
	U = c
	V = e
	A = aw
	B = L
	C = E
	W = F
v:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(G == 1) != 0 {
		goto w
	}
	aJ = C
x:
	cE = m.G1
	if cE == 0 {
		goto y
	}
	aM = d
z:
	f = aM
a:
	cJ = m.G1
	if cJ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 28
	aY = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = aZ
	e = a5
	aa = a0
	ab = a1
	E = a2
	ac = a3
	F = a4
	goto l
f:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aT
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aS
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 28
	m.StepsLeft = b
	return 0
m:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	G = bc
	goto n
o:
	ad = 0
	H = base.B2i32(e == ad)
	d = ad
	goto p
q:
	if H != 0 {
		f = d
		goto a
	}
	if e&3 != 0 {
		f = d
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if bf&31 != 12 {
		f = d
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e+16)))
	I = bg & -2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 27860000 {
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if ae != 0 {
		I = ae
		goto B
	}
	f = d
	goto a
C:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	p = c + 4
b:
	J = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	bh = base.B2i32(J != ag)
	if J != ag {
		f = d
		goto a
	}
	K = bh
	L = J
	goto r
g:
	switch c {
	case 0:
		p = 28510708
		goto b
	default:
	case 2:
		goto D
	case 6:
		goto E
	}
	if c&1 != 0 {
		goto F
	}
	af = 28512220
G:
	p = af
	goto b
E:
	p = 28510704
	goto b
D:
	p = 28510700
	goto b
F:
	af = 28510636
	goto G
s:
	r = 0
	bj = m.G1
	if bj == 2 {
		goto H
	}
	g = c
	n = 27860000
	q = r
	ai = r
I:
	bs = m.G1
	if bs == 2 {
		goto J
	}
	N = r
K:
	bz = m.G1
	if bz != 0 {
		goto L
	}
	o = base.B2i32(g == 0)
M:
	bA = m.G1
	if bA == 0 {
		goto N
	}
	al = r
	t = q
	u = o
O:
	bC = m.G1
	if bC == 0 {
		goto P
	}
Q:
	bD = m.G1
	an = 0
	if base.B2i32(bD == an)|base.B2i32(N == an) != 0 {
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
	v = t
	w = u
c:
	bI = m.G1
	if bI == 0 {
		goto W
	}
	P = n
X:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(N == 1) != 0 {
		goto Y
	}
Z:
	bM = m.G1
	if bM == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bW = m.G1
	if bW == 1 {
		aN = c
		aO = e
		aP = K
		aQ = L
		aR = E
		aS = F
		aT = 0
		goto f
	}
	aw = av
	goto t
H:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	br = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g = bo
	n = bp
	q = br
	ai = bq
	goto I
i:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = au
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = as
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	av = 0
	goto h
J:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	N = by
	goto K
L:
	o = ai
	goto M
N:
	if o != 0 {
		v = q
		w = o
		goto c
	}
	if g&3 != 0 {
		v = q
		w = o
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if bB&31 != 12 {
		v = q
		w = o
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ak = aj & -2
	al = ak
	t = aj
	u = ak
	goto O
P:
	O = al
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == O {
		goto U
	}
	am = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if am != 0 {
		O = am
		goto ab
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5123(m, u, n)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		ar = n
		as = t
		at = u
		au = 0
		goto i
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ao = g + 20
	if t&1 != 0 {
		goto ac
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bH
ad:
	av = ap
	goto h
ac:
	ap = ao
	goto ad
W:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	P = bJ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5124(m, g, P)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bL = m.G1
	if bL == aq {
		ar = P
		as = v
		at = w
		au = aq
		goto i
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ax = c + 20
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bY&1 == 0 {
		goto ae
	}
	Q = ax
af:
	ay = e + 20
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if b0&1 == 0 {
		goto ag
	}
	R = ay
ah:
	S = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	az = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if az == 0 {
		goto ai
	}
	h = az
aj:
	T = *(*int32)(unsafe.Add(a, uint32(R+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if aA == 0 {
		goto ak
	}
	i = aA
al:
	if h == 0 {
		y = h
		goto d
	}
	if h&3 != 0 {
		y = h
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b4&31 != 28 {
		y = h
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	y = b5
d:
	if i == 0 {
		z = i
		goto e
	}
	if i&3 != 0 {
		z = i
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b6&31 != 28 {
		z = i
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	z = b7
e:
	U = z
	V = y
	A = Q
	B = R
	C = S
	W = T
	goto v
ae:
	bZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	Q = bZ
	goto af
ag:
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	R = b1
	goto ah
ai:
	b2 = *(*int32)(unsafe.Add(a, uint32(S+16)))
	h = b2
	goto aj
ak:
	b3 = *(*int32)(unsafe.Add(a, uint32(T+16)))
	i = b3
	goto al
w:
	b9 = m.G1
	if b9 == 2 {
		goto am
	}
	X = C
	Y = W
an:
	cg = m.G1
	if cg == 2 {
		goto ao
	}
	aC = 0
ap:
	cn = m.G1
	if cn == 0 {
		goto aq
	}
	D = X
	Z = Y
ar:
	cq = m.G1
	aE = 0
	if base.B2i32(cq == aE)|base.B2i32(aC == aE) != 0 {
		goto as
	}
	aF = D
at:
	ct = m.G1
	if ct == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aI = 1
	cD = m.G1
	if cD == aI {
		aN = U
		aO = V
		aP = A
		aQ = B
		aR = C
		aS = W
		aT = aI
		goto f
	}
	aJ = aH
	goto x
am:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aB)))
	cf = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	X = ce
	Y = cf
	goto an
av:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = D
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = Z
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aH = 0
	goto j
ao:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aC = cm
	goto ap
aq:
	aD = 8
	co = *(*int32)(unsafe.Add(a, uint32(Y+aD)))
	cp = *(*int32)(unsafe.Add(a, uint32(X+aD)))
	D = cp
	Z = co
	goto ar
as:
	m.StepsLeft = b - 1
	cr = Fn10993(m, D, Z)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto av
	}
	aF = cr
	goto at
au:
	aH = aF
	goto j
y:
	if aJ == 0 {
		f = d
		goto a
	}
	if U != V {
		f = d
		goto a
	}
	aK = 4
	cF = *(*int32)(unsafe.Add(a, uint32(A+aK)))
	cG = *(*int32)(unsafe.Add(a, uint32(B+aK)))
	if cF != cG {
		f = d
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	cI = *(*int32)(unsafe.Add(a, uint32(B)))
	if cH == cI {
		goto aw
	}
	aL = 0
ax:
	aM = aL
	goto z
aw:
	aL = 6
	goto ax
A:
	m.StepsLeft = b
	return f
}
func Fn8455(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aO, aP, aQ, aR, aS, s, aT, aU, aV, aW, aX, aY, y, e, U int32
	var al, t, p, aZ, a0, a1, a2, a3, a4, a5, c, a6, a7, V, q, a8 int32
	var am, W, a9, ba, bb, bc, bd, X, be, bf, bg, f, an, ao, bh, bi int32
	var bj, bk, bl, bm, bn, z, bo, bp, ap, J, u, bq, br, bs, A, bt int32
	var aq, bu, ar, bv, bw, Y, bx, B, by, as, bz, at, bA, Z, bB, K int32
	var bC, bD, bE, au, bF, bG, av, L, aw, bH, bI, bJ, ax, bK, N, O int32
	var P, bL, bM, bN, bO, bP, bQ, aa, bR, bS, bT, ay, bU, C, bV, ab int32
	var D, bW, bX, az, bY, E, bZ, b0, b1, b2, Q, b3, aA, b4, R, b5 int32
	var b6, b7, b8, b9, F, ca, cb, cc, cd, ce, ac, ad, S, aB, aC, cf int32
	var cg, ch, ci, cj, ck, cl, aD, cm, cn, ae, aE, co, cp, cq, af, ag int32
	var cr, aF, cs, ct, aG, cu, cv, cw, cx, cy, cz, cA, G, cB, cC, cD int32
	var aH, cE, d, cF, aI, cG, aJ, cH, aK, n, ah, cI, cJ, cK, ai, o int32
	var r, cL, cM, cN, cO, aL, cP, H, cQ, cR, cS, v, cT, cU, cV, T int32
	var cW, cX, cY, I, cZ, c0, c1, c2, c3, c4, c5, c6, c7, aj, c8, c9 int32
	var da, db, dc, dd, de, df, aM, dg, dh, di, dj, dk, dl, dm, aN, dn int32
	var do, dp, dq, dr, ds, dt, ak, du, g, h, i, j, k, l, dv, dw int32
	var dx, dy, dz, dA, w, dB, dC, dD int32
	x = 0
	aO = m.G1
	if aO == 2 {
		goto h
	}
	y = l0
	e = l1
	U = x
	al = x
	t = x
	p = x
i:
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	c = x
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	q = al
m:
	a8 = m.G1
	am = 0
	if base.B2i32(a8 == am)|base.B2i32(c == am) != 0 {
		goto n
	}
	C = y
o:
	bV = m.G1
	if bV == 0 {
		goto p
	}
	D = U
q:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(c == 1) != 0 {
		goto r
	}
	E = C
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
u:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(c == 2) != 0 {
		goto v
	}
	Q = E
w:
	b3 = m.G1
	if Q != 0 {
		goto x
	}
	aA = 1
y:
	if aA == 0 {
		ak = e
		goto d
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(c == 3) != 0 {
		goto z
	}
	d = D
A:
	cF = m.G1
	if cF == 0 {
		goto B
	}
	n = Q
	ah = t
C:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(c == 4) != 0 {
		goto D
	}
E:
	cK = m.G1
	if cK == 0 {
		goto F
	}
	o = ah
	r = p
G:
	cL = m.G1
	if cL == 0 {
		goto H
	}
I:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(c == 5) != 0 {
		goto J
	}
c:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	H = e
L:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(c == 6) != 0 {
		goto M
	}
	v = n
N:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(c == 7) != 0 {
		goto O
	}
	T = d
P:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(c == 8) != 0 {
		goto Q
	}
	I = H
R:
	cZ = m.G1
	if cZ|T&-3 == 0 {
		ak = I
		goto d
	}
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(c == 9) != 0 {
		goto S
	}
T:
	dt = m.G1
	if dt == 0 {
		goto U
	}
	ak = I
d:
	du = m.G1
	if du == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	y = aT
	e = aY
	U = aU
	al = aV
	t = aW
	p = aX
	goto i
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = l
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 24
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
	c = a5
	goto k
l:
	a7 = m.G0
	V = a7 - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = y
	q = V
	goto m
n:
	W = 0
	a9 = m.G1
	if a9 == 2 {
		goto W
	}
	f = y
	an = W
	ao = W
X:
	bh = m.G1
	if bh == 2 {
		goto Y
	}
	z = W
Z:
	bo = m.G1
	if bo == 0 {
		goto aa
	}
	J = an
	u = ao
ab:
	bq = m.G1
	if bq == 0 {
		goto ac
	}
	A = J
ad:
	bt = m.G1
	if A != 0 {
		goto ae
	}
	aq = 1
af:
	if aq != 0 {
		goto ag
	}
	B = A
ah:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(z == 1) != 0 {
		goto ai
	}
	Z = f
aj:
	bB = m.G1
	if bB == 0 {
		goto ak
	}
	K = Z
al:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(z == 2) != 0 {
		goto am
	}
	au = K
an:
	bF = m.G1
	if bF == 0 {
		goto ao
	}
	av = au
ap:
	L = av
	aw = B
aq:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(z == 3) != 0 {
		goto ar
	}
	ax = L
as:
	bK = m.G1
	if bK == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bU = m.G1
	if bU == 1 {
		g = y
		h = e
		i = U
		j = t
		k = p
		l = 0
		goto a
	}
	C = ay
	goto o
W:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	bf = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(X)+4))
	f = be
	an = bg
	ao = bf
	goto X
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = P
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = N
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = u
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	ay = 0
	goto e
Y:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	z = bn
	goto Z
aa:
	bp = m.G0
	ap = bp - 16
	m.G0 = ap
	J = base.B2i32(f == 0)
	u = ap
	goto ab
ac:
	if J != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if br&31 == 5 {
		L = f
		aw = J
		goto aq
	}
f:
	bs = *(*int32)(unsafe.Add(a, _consts[59]))
	A = bs
	goto ad
ae:
	aq = bt
	goto af
ag:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(z == ar) != 0 {
		goto au
	}
	Y = A
av:
	bx = m.G1
	if bx == 0 {
		goto aw
	}
ax:
	B = Y
	goto ah
au:
	m.StepsLeft = b - 1
	bv = Fn9997(m, 25246681, 7)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		N = f
		O = A
		P = 0
		goto b
	}
	Y = bv
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[59])) = Y
	goto ax
ai:
	as = 0
	m.StepsLeft = b - 1
	bz = Fn11066(m, f, B, as, as, f)
	a = m.M
	b = m.StepsLeft
	at = 1
	bA = m.G1
	if bA == at {
		N = f
		O = B
		P = at
		goto b
	}
	Z = bz
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Z
	K = u + 12
	goto al
am:
	m.StepsLeft = b - 1
	bD = Fn9619(m, K)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		N = K
		O = B
		P = 2
		goto b
	}
	au = bD
	goto an
ao:
	bG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	av = bG
	goto ap
ar:
	m.StepsLeft = b - 1
	bI = Fn5444(m, L)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		N = L
		O = aw
		P = 3
		goto b
	}
	ax = bI
	goto as
at:
	m.G0 = u + 16
	ay = ax
	goto e
p:
	ab = q + 12
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ab))) = C
	D = ab
	goto q
r:
	m.StepsLeft = b - 1
	bX = Fn9523(m, C)
	a = m.M
	b = m.StepsLeft
	az = 1
	bY = m.G1
	if bY == az {
		g = C
		h = e
		i = D
		j = t
		k = p
		l = az
		goto a
	}
	E = bX
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	goto u
v:
	m.StepsLeft = b - 1
	b1 = Fn7242(m, E)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = E
		h = e
		i = D
		j = t
		k = p
		l = 2
		goto a
	}
	Q = b1
	goto w
x:
	aA = b3
	goto y
z:
	R = 0
	b5 = m.G1
	if b5 == 2 {
		goto ay
	}
	ac = R
	ad = 28
	S = 27860672
	aB = R
	aC = R
az:
	cf = m.G1
	if cf == 2 {
		goto aA
	}
	aD = R
aB:
	cm = m.G1
	if cm == 0 {
		goto aC
	}
	af = aB
	ag = aC
aD:
	cr = m.G1
	aF = 0
	if base.B2i32(cr == aF)|base.B2i32(aD == aF) != 0 {
		goto aE
	}
	aG = S
aF:
	cu = m.G1
	if cu == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cE = m.G1
	if cE == 1 {
		g = Q
		h = e
		i = D
		j = t
		k = p
		l = 3
		goto a
	}
	d = aH
	goto A
ay:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 20
	b9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	cb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ac = ca
	ad = cb
	S = cc
	aB = ce
	aC = cd
	goto az
aH:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = af
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	aH = 0
	goto g
aA:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aD = cl
	goto aB
aC:
	cn = m.G0
	ae = cn - 16
	m.G0 = ae
	m.StepsLeft = b - 1
	aE = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aE
	co = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+12)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+328)))
	af = cq
	ag = ae
	goto aD
aE:
	m.StepsLeft = b - 1
	cs = Fn5660(m, af, ac, ad, S)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto aH
	}
	aG = cs
	goto aF
aG:
	m.G0 = ag + 16
	aH = aG
	goto g
B:
	aI = d + 20
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	aJ = cG & 1
	if aJ != 0 {
		goto aI
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = cH
aJ:
	n = aK
	ah = aJ
	goto C
aI:
	aK = aI
	goto aJ
D:
	m.StepsLeft = b - 1
	Fn8365(m, d)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = n
		h = e
		i = d
		j = ah
		k = p
		l = 4
		goto a
	}
	goto E
F:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = ai
	o = ai
	r = base.B2i32(ai == 0)
	goto G
H:
	if r != 0 {
		goto c
	}
	if o&3 != 0 {
		goto c
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn5653(m, d, o)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		g = n
		h = e
		i = d
		j = o
		k = r
		l = 5
		goto a
	}
	goto c
K:
	*(*uint8)(unsafe.Add(a, uint32(n+24))) = uint8(e)
	aL = n + 8
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(cP)
	H = aL
	goto L
M:
	m.StepsLeft = b - 1
	cR = Fn8457(m, d, n, 4039)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		g = n
		h = H
		i = d
		j = o
		k = r
		l = 6
		goto a
	}
	v = cR
	goto N
O:
	m.StepsLeft = b - 1
	cU = Fn4034(m, v)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		g = v
		h = H
		i = d
		j = o
		k = r
		l = 7
		goto a
	}
	T = cU
	goto P
Q:
	m.StepsLeft = b - 1
	cX = Fn4034(m, v)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		g = v
		h = H
		i = T
		j = o
		k = r
		l = 8
		goto a
	}
	I = cX
	goto R
S:
	c1 = m.G1
	if c1 == 2 {
		goto aK
	}
	aj = I
aL:
	c8 = m.G1
	c9 = m.G1
	if c9 == 2 {
		goto aM
	}
	aM = 0
aN:
	if base.B2i32(c8 == 0)|base.B2i32(aM == 0) != 0 {
		goto aO
	}
aP:
	dh = m.G1
	if dh == 0 {
		goto aQ
	}
aR:
	ds = m.G1
	if ds == 1 {
		g = v
		h = I
		i = T
		j = o
		k = r
		l = 9
		goto a
	}
	goto T
aK:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aj = c7
	goto aL
aS:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + aN
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aj
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + aN
	goto aR
aM:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	aM = df
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5281(m, aj, 6, 10)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aS
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.G0 = q + 16
	m.StepsLeft = b
	return ak
}
func Fn8574(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, at, au, av, aw, ax, l, ay, az, aA, aB, aC, aD, d, c, ad int32
	var f, g, h, aE, aF, aG, aH, aI, aJ, aK, i, aL, aM, x, ae, aN int32
	var af, aO, aP, y, aQ, aR, ag, ah, R, j, k, aS, z, ai, S, T int32
	var U, aT, aj, aU, aV, ak, A, aW, al, aX, B, aY, am, an, e, V int32
	var n, o, aZ, L, W, X, a0, a1, a2, ao, a3, ap, a4, aq, ar, C int32
	var D, a5, a6, a7, a8, E, a9, ba, as, Y, Z, aa, ab, ac, bb, F int32
	var G, H, I, J, bc, bd, be, K, N, O, P, Q, bf, bg, bh, p int32
	var q, r, s, t, u, bi, bj, bk, bl, bm, bn, v, bo, bp, bq int32
	w = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	d = l0
	c = l1
	ad = w
	f = w
	g = w
	h = w
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	i = w
i:
	aL = m.G1
	aM = m.G1
	if aM != 0 {
		goto j
	}
	x = base.B2i32(d == c)
k:
	if x != 0 {
		goto l
	}
	ae = 1
m:
	if ae == 0 {
		Y = c
		Z = x
		aa = f
		ab = g
		ac = h
		goto e
	}
	aN = m.G1
	af = 0
	if base.B2i32(aN == af)|base.B2i32(i == af) != 0 {
		goto n
	}
	y = x
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	R = y
	j = f
	k = g
q:
	aS = m.G1
	if aS == 0 {
		goto r
	}
	T = R
	U = h
s:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	aV = m.G1
	if aV == 0 {
		goto v
	}
	ak = T
	A = U
w:
	aW = m.G1
	if aW == 0 {
		goto x
	}
	e = ak
	V = j
	n = k
	o = A
y:
	aZ = m.G1
	if aZ == 0 {
		goto z
	}
	X = V
A:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
C:
	a2 = m.G1
	if a2 == 0 {
		goto D
	}
	ao = X
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	C = c
	D = ao
G:
	a5 = m.G1
	if a5 == 0 {
		goto H
	}
I:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
b:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
	as = C
L:
	Y = as
	Z = e
	aa = D
	ab = n
	ac = o
e:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	F = Y
	G = Z
	H = aa
	I = ab
	J = ac
c:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
O:
	be = m.G1
	if be == 0 {
		goto P
	}
	K = F
	N = G
	O = H
	P = I
	Q = J
d:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
R:
	bh = m.G1
	if bh == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = ay
	c = aD
	ad = az
	f = aA
	g = aB
	h = aC
	goto g
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = u
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = t
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 24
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
	x = ad
	goto k
l:
	ae = aL
	goto m
n:
	m.StepsLeft = b - 1
	aO = Fn7640(m, d, c)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		p = c
		q = x
		r = f
		s = g
		t = h
		u = 0
		goto a
	}
	y = aO
	goto o
p:
	if d == 0 {
		F = c
		G = y
		H = f
		I = g
		J = h
		goto c
	}
	if d&3 != 0 {
		F = c
		G = y
		H = f
		I = g
		J = h
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR&31 != 12 {
		F = c
		G = y
		H = f
		I = g
		J = h
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ah = ag & -2
	R = ah
	j = ag
	k = ah
	goto q
r:
	z = R
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = base.B2i32(z == 27861512)
	if z == 27861512 {
		ak = z
		A = ai
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if S != 0 {
		z = S
		goto T
	}
	T = S
	U = ai
	goto s
t:
	m.StepsLeft = b - 1
	Fn5123(m, k, 27861512)
	a = m.M
	b = m.StepsLeft
	aj = 1
	aU = m.G1
	if aU == aj {
		p = c
		q = T
		r = j
		s = k
		t = U
		u = aj
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	al = d + 20
	if j&1 == 0 {
		goto U
	}
	B = al
V:
	if c == 0 {
		K = c
		N = B
		O = j
		P = k
		Q = A
		goto d
	}
	if c&3 != 0 {
		K = c
		N = B
		O = j
		P = k
		Q = A
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		K = c
		N = B
		O = j
		P = k
		Q = A
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = am & -2
	e = B
	V = an
	n = am
	o = an
	goto y
U:
	aX = *(*int32)(unsafe.Add(a, uint32(al)))
	B = aX
	goto V
z:
	L = V
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 27861512 {
		ao = L
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if W != 0 {
		L = W
		goto W
	}
	X = W
	goto A
B:
	m.StepsLeft = b - 1
	Fn5123(m, o, 27861512)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		p = c
		q = e
		r = X
		s = n
		t = o
		u = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ap = c + 20
	if n&1 != 0 {
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = a4
Y:
	base.MemoryCopy(m, e, aq, int32(2508))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	C = ar
	D = base.B2i32(ar == 0)
	goto G
X:
	aq = ap
	goto Y
H:
	if D != 0 {
		goto b
	}
	if C&3 != 0 {
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn5653(m, d, C)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		p = C
		q = e
		r = D
		s = n
		t = o
		u = 3
		goto a
	}
	goto b
K:
	E = e + 2500
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a9 == 0 {
		Y = E
		Z = e
		aa = D
		ab = n
		ac = o
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e+2504)))
	*(*int32)(unsafe.Add(a, uint32(E))) = E - ba<<2 + 4
	as = E
	goto L
M:
	m.StepsLeft = b
	return d
N:
	m.StepsLeft = b - 1
	Fn5124(m, d, 25307532)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		p = F
		q = G
		r = H
		s = I
		t = J
		u = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn5124(m, K, 25307532)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		p = K
		q = N
		r = O
		s = P
		t = Q
		u = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aG, aH, aI, aJ, aK, d, aL, aM, aN, aO, aP, aQ, aR, aS, c int32
	var N, O, P, ai, aj, p, g, aT, aU, aV, aW, aX, aY, aZ, f, a0 int32
	var a1, v, q, a2, ak, a3, a4, Q, a5, R, a6, al, a7, w, S, a8 int32
	var a9, ba, x, bb, bc, am, bd, T, be, bf, y, z, bg, U, bh, bi int32
	var bj, bk, bl, A, bm, bn, bo, bp, B, V, W, X, bq, br, bs, bt int32
	var bu, bv, bw, bx, an, ao, by, bz, ap, bA, bB, bC, bD, bE, bF, bG int32
	var C, bH, bI, bJ, aq, bK, h, bL, bM, D, E, bN, Y, bO, bP, bQ int32
	var bR, bS, F, bT, bU, bV, bW, G, Z, aa, ab, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, ar, as, b5, b6, at, b7, b8, b9, ca, cb, cc, cd, H int32
	var ce, cf, cg, au, ch, r, ci, cj, s, t, ck, av, cl, cm, cn, ac int32
	var co, ad, cp, ae, cq, cr, cs, ct, cu, I, cv, cw, cx, cy, J, af int32
	var ag, ah, cz, cA, cB, cC, cD, cE, cF, cG, aw, ax, cH, cI, ay, cJ int32
	var cK, cL, cM, cN, cO, cP, K, cQ, cR, cS, az, cT, L, cU, aA, aB int32
	var aC, aD, aE, cV, aF, u, cW, i, j, k, l, n, cX, cY, cZ, c0 int32
	var c1, c2, e, c3, c4, c5 int32
	o = 0
	aG = m.G1
	if aG == 2 {
		goto f
	}
	c = l0
	N = l1
	O = l2
	P = l3
	ai = o
	aj = o
	p = o
	g = o
g:
	aT = m.G1
	if aT == 2 {
		goto h
	}
	f = o
i:
	a0 = m.G1
	if a0 == 0 {
		goto j
	}
	v = ai
	q = aj
k:
	a2 = m.G1
	ak = 0
	if base.B2i32(a2 == ak)|base.B2i32(f == ak) != 0 {
		goto l
	}
	Q = v
m:
	a5 = m.G1
	if a5 != 0 {
		goto n
	}
	R = base.B2i32(Q == 0)
o:
	a6 = m.G1
	if a6 == 0 {
		goto p
	}
	x = R
q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	T = x
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	y = T
	z = q
u:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	h = y
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	D = z
	E = p
y:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
	r = g
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	s = D
	t = E
C:
	ck = m.G1
	if t != 0 {
		goto D
	}
	av = 1
E:
	if av != 0 {
		goto F
	}
	ad = t
G:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	L = c
I:
	cU = m.G1
	if cU == 0 {
		goto J
	}
	aA = L
K:
	aB = aA
	aC = h
	aD = s
	aE = r
L:
	cV = m.G1
	if cV == 0 {
		goto M
	}
	aF = aD
N:
	u = aF
b:
	cW = m.G1
	if cW == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 32
	aK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aL
	N = aS
	O = aM
	P = aN
	ai = aO
	aj = aP
	p = aQ
	g = aR
	goto g
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = n
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 32
	m.StepsLeft = b
	return 0
h:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	f = aZ
	goto i
j:
	a1 = *(*int32)(unsafe.Add(a, _consts[71]))
	v = a1
	q = 0
	goto k
l:
	m.StepsLeft = b - 1
	a3 = Fn7645(m, c, v)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		i = v
		j = q
		k = p
		l = g
		n = 0
		goto a
	}
	Q = a3
	goto m
n:
	R = Q
	goto o
p:
	if R != 0 {
		ba = *(*int32)(unsafe.Add(a, _consts[72]))
		x = ba
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al&1040384 != 0 {
		goto P
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	w = a7
Q:
	S = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	aB = base.B2i32(c&3 == S) & base.B2i32(c != S) & base.B2i32(al < S)
	aC = a9
	aD = w
	aE = a8
	goto L
P:
	w = c + 16
	goto Q
r:
	m.StepsLeft = b - 1
	bc = Fn7645(m, c, x)
	a = m.M
	b = m.StepsLeft
	am = 1
	bd = m.G1
	if bd == am {
		i = x
		j = q
		k = p
		l = g
		n = am
		goto a
	}
	T = bc
	goto s
t:
	if T&-3 != 0 {
		u = q
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, _consts[73]))
	y = bf
	z = 0
	goto u
v:
	U = 0
	bh = m.G1
	if bh == 2 {
		goto R
	}
	B = c
	V = y
	W = U
	X = U
S:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto T
	}
	an = U
U:
	if base.B2i32(bq == 0)|base.B2i32(an == 0) != 0 {
		goto V
	}
	ap = B
W:
	bA = m.G1
	if bA == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bK = m.G1
	if bK == 1 {
		i = y
		j = z
		k = p
		l = g
		n = 2
		goto a
	}
	h = aq
	goto w
R:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bm
	V = bn
	W = bo
	X = bp
	goto S
Y:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ao
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = X
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	aq = 0
	goto c
T:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	an = bx
	goto U
V:
	ao = 0
	m.StepsLeft = b - 1
	by = Fn10900(m, B, V, W, X, 10, ao)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto Y
	}
	ap = by
	goto W
X:
	aq = ap
	goto c
x:
	if h == 10 {
		u = z
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, _consts[74]))
	D = 0
	E = bM
	goto y
z:
	Y = 0
	bO = m.G1
	if bO == 2 {
		goto Z
	}
	G = c
	Z = E
	aa = Y
	ab = Y
aa:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto ab
	}
	ar = Y
ac:
	if base.B2i32(bX == 0)|base.B2i32(ar == 0) != 0 {
		goto ad
	}
	at = G
ae:
	b7 = m.G1
	if b7 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ch = m.G1
	if ch == 1 {
		i = h
		j = D
		k = E
		l = g
		n = 3
		goto a
	}
	r = au
	goto A
Z:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	bU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = bT
	Z = bU
	aa = bV
	ab = bW
	goto aa
ag:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = as
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ab
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 16
	au = 0
	goto d
ab:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ar = b4
	goto ac
ad:
	as = 0
	m.StepsLeft = b - 1
	b5 = Fn10900(m, G, Z, aa, ab, 10, as)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ag
	}
	at = b5
	goto ae
af:
	au = at
	goto d
B:
	if r == 10 {
		u = D
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, _consts[75]))
	s = 0
	t = cj
	goto C
D:
	av = ck
	goto E
F:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 4) != 0 {
		goto ah
	}
	ac = t
ai:
	co = m.G1
	if co == 0 {
		goto aj
	}
ak:
	ad = ac
	goto G
ah:
	m.StepsLeft = b - 1
	cm = Fn9997(m, 25330773, 12)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		i = h
		j = s
		k = t
		l = r
		n = 4
		goto a
	}
	ac = cm
	goto ai
aj:
	*(*int32)(unsafe.Add(a, _consts[75])) = ac
	goto ak
H:
	ae = 0
	cq = m.G1
	if cq == 2 {
		goto al
	}
	J = c
	af = ad
	ag = ae
	ah = ae
am:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto an
	}
	aw = ae
ao:
	if base.B2i32(cz == 0)|base.B2i32(aw == 0) != 0 {
		goto ap
	}
	ay = J
aq:
	cJ = m.G1
	if cJ == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cT = m.G1
	if cT == 1 {
		i = h
		j = s
		k = ad
		l = r
		n = 5
		goto a
	}
	L = az
	goto I
al:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(I)))
	cw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = cv
	af = cw
	ag = cx
	ah = cy
	goto am
as:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = ax
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ah
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	az = 0
	goto e
an:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aw = cG
	goto ao
ap:
	ax = 0
	m.StepsLeft = b - 1
	cH = Fn10900(m, J, af, ag, ah, 10, ax)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto as
	}
	ay = cH
	goto aq
ar:
	az = ay
	goto e
J:
	if L == 10 {
		u = s
		goto b
	}
	aA = base.B2i32(L&-3 != 0)
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(N))) = aC
	*(*int32)(unsafe.Add(a, uint32(P))) = aB
	*(*int32)(unsafe.Add(a, uint32(O))) = aE
	aF = 6
	goto N
O:
	m.StepsLeft = b
	return u
}
func Fn8824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, a0, a1, a2, a3, a4, k, a5, a6, a7, a8, a9, z, c, e, af int32
	var ag, ba, bb, bc, bd, be, bf, bg, h, bh, bi, K, L, d, ah, bj int32
	var A, bk, bl, ai, aj, ak, al, l, bm, N, bn, bo, am, B, bp, O int32
	var an, bq, br, P, ao, bs, bt, Q, ap, bu, bv, aq, C, bw, R, S int32
	var T, D, U, bx, ar, V, by, bz, bA, bB, bC, as, bD, bE, E, at int32
	var bF, bG, bH, bI, bJ, bK, bL, au, bM, av, f, aw, bN, bO, bP, ax int32
	var bQ, bR, W, bS, ay, bT, bU, bV, bW, bX, bY, bZ, az, b0, b1, b2 int32
	var aA, b3, aB, aC, g, b4, b5, aD, n, b6, aE, b7, b8, b9, ca, cb int32
	var cc, cd, ce, F, cf, cg, ch, ci, cj, ck, cl, X, cm, aF, aG, cn int32
	var co, i, cp, aH, aI, cq, cr, aJ, cs, aK, ct, aL, aM, cu, cv, cw int32
	var cx, cy, aN, cz, cA, cB, cC, cD, Y, aO, cE, j, aP, cF, G, cG int32
	var cH, cI, cJ, aQ, Z, cK, aa, H, aR, o, p, ab, cL, q, cM, cN int32
	var cO, I, cP, ac, aS, cQ, cR, aT, aU, aV, r, ad, s, cS, cT, ae int32
	var cU, cV, cW, aW, cX, aX, aY, cY, aZ, J, cZ, t, u, v, w, c0 int32
	var c1, c2, c3, c4, c5, x, c6, c7, c8 int32
	y = 0
	a0 = m.G1
	if a0 == 2 {
		goto n
	}
	z = l0
	c = l1
	e = l2
	af = y
	ag = y
o:
	ba = m.G1
	if ba == 2 {
		goto p
	}
	h = y
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	L = af
	d = ag
	ah = y
s:
	bj = m.G1
	if bj == 0 {
		goto t
	}
	A = L
u:
	bk = m.G1
	if bk == 0 {
		goto v
	}
	D = c
	U = A
w:
	bx = m.G1
	ar = 0
	if base.B2i32(bx == ar)|base.B2i32(h == ar) != 0 {
		goto x
	}
	aB = D
y:
	aC = U
	g = aB
z:
	b4 = m.G1
	if b4 == 0 {
		goto A
	}
B:
	b5 = m.G1
	if b5 == 0 {
		goto C
	}
	n = aC
D:
	b6 = m.G1
	if n != 0 {
		goto E
	}
	aE = 1
F:
	if aE == 0 {
		o = g
		p = e
		ab = n
		goto f
	}
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
	j = g
H:
	aP = 1
	cF = m.G1
	if cF != 0 {
		goto I
	}
	G = base.B2i32(j&aP == 0)
J:
	cG = m.G1
	if G|cG == 0 {
		Z = j >> (uint(aP) % 32)
		goto K
	}
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	aQ = j
M:
	Z = aQ
K:
	cK = m.G1
	if cK == 0 {
		goto N
	}
	o = Z
	p = e
	ab = G
f:
	cL = m.G1
	if cL == 0 {
		goto O
	}
	q = ab
P:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
	I = p
R:
	cP = m.G1
	if cP != 0 {
		goto S
	}
	if I == 0 {
		aY = q
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = ac + 16
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if cQ&32 != 0 {
		goto U
	}
	aT = aS
V:
	aU = ac
	aV = I - aT
W:
	r = aU
	ad = I
	s = aV
g:
	cS = m.G1
	if cS == 0 {
		goto X
	}
	ae = ad
Y:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 4) != 0 {
		goto Z
	}
	aW = z
aa:
	cX = m.G1
	if cX == 0 {
		goto ab
	}
	aY = s
T:
	cY = m.G1
	if cY != 0 {
		goto ac
	}
	aZ = 0
ad:
	J = aZ
b:
	cZ = m.G1
	if cZ == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	z = a5
	c = a6
	e = a7
	af = a8
	ag = a9
	goto o
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = w
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = d
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 20
	m.StepsLeft = b
	return 0
p:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	h = bg
	goto q
r:
	bi = m.G0
	K = bi - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	L = 0
	d = K
	ah = base.B2i32(c == 2)
	goto s
t:
	if ah != 0 {
		J = L
		goto b
	}
	A = base.B2i32(c&255 == 14)
	goto u
v:
	if A == 0 {
		goto af
	}
	al = A
ag:
	l = 0
	bm = m.G0
	N = bm - 16
	if c == l {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if bn&31 != 20 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+16)))
	S = bo
h:
	aC = al
	g = S
	goto z
d:
	D = d + 12
	U = T
	goto w
af:
	bl = base.B2i32(c == 0)
	if c == 0 {
		T = bl
		goto d
	}
	ai = c & 3
	if ai != 0 {
		T = ai
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = base.B2i32(aj&31 != 20)
	if aj&31 != 20 {
		T = ak
		goto d
	}
	al = ak
	goto ag
c:
	if 44799 < uint32(c) {
		goto ah
	}
	am = 8
ai:
	B = int32(uint32(c) >> (uint(am) % 32))
	if B == 0 {
		R = l
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(bp) <= uint32(B) {
		R = l
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = O
	an = O + 20
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if bq&1 == 0 {
		goto aj
	}
	P = an
ak:
	ao = int32(uint32(B) >> 9)
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(bs) <= uint32(ao) {
		C = l
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(bt+ao<<2)))
	if Q == 0 {
		C = l
		goto j
	}
	ap = Q + 20
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Q+16))))
	if bu&1 == 0 {
		goto al
	}
	aq = ap
am:
	C = aq + B&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = N + 12
	if C == 0 {
		goto an
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C+4)))
	R = bw
i:
	S = R
	goto h
ah:
	am = 12
	goto ai
aj:
	br = *(*int32)(unsafe.Add(a, uint32(an)))
	P = br
	goto ak
al:
	bv = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bv
	goto am
an:
	S = 0
	goto h
x:
	V = 0
	by = m.G1
	if by == 2 {
		goto ao
	}
	E = D
	at = V
ap:
	bF = m.G1
	if bF == 2 {
		goto aq
	}
	au = V
ar:
	bM = m.G1
	if bM == 0 {
		goto as
	}
	f = at
	aw = V
at:
	bN = m.G1
	if bN == 0 {
		goto au
	}
av:
	bP = m.G1
	ax = 0
	if base.B2i32(bP == ax)|base.B2i32(au == ax) != 0 {
		goto aw
	}
	W = f
ax:
	bS = m.G1
	if bS == 0 {
		goto ay
	}
az:
	ay = W
aA:
	bT = m.G1
	if bT == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b3 = m.G1
	if b3 == 1 {
		t = D
		u = e
		v = U
		w = 0
		goto a
	}
	aB = aA
	goto y
ao:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 8
	bC = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(as)))
	bE = *(*int32)(unsafe.Add(a, uint32(as)+4))
	E = bD
	at = bE
	goto ap
aC:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(az))) = E
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = f
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 8
	aA = 0
	goto k
aq:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	au = bL
	goto ar
as:
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	f = av
	aw = base.B2i32(av == 0)
	goto at
au:
	if aw != 0 {
		goto l
	}
	if f&3 != 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if bO&31 == 5 {
		ay = f
		goto aA
	}
l:
	goto av
aw:
	m.StepsLeft = b - 1
	bQ = Fn7669(m, f, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto aC
	}
	W = bQ
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(E))) = W
	goto az
aB:
	aA = ay
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	goto B
C:
	aD = 0
	if e == aD {
		r = g
		ad = e
		s = aD
		goto g
	}
	n = base.B2i32(0 <= e)
	goto D
E:
	aE = b6
	goto F
G:
	b8 = m.G1
	if b8 == 2 {
		goto aD
	}
	F = g
aE:
	cf = m.G1
	if cf == 2 {
		goto aF
	}
	X = 0
aG:
	cm = m.G1
	aF = 0
	if base.B2i32(cm == aF)|base.B2i32(X == aF) != 0 {
		goto aH
	}
	i = F
aI:
	cp = m.G1
	aH = 0
	if base.B2i32(cp == aH)&base.B2i32(aH <= i+1073741824) != 0 {
		goto aJ
	}
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(X == 1) != 0 {
		goto aK
	}
	aK = i
aL:
	ct = m.G1
	if ct == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aO = 1
	cE = m.G1
	if cE == aO {
		t = g
		u = e
		v = n
		w = aO
		goto a
	}
	j = Y
	goto H
aD:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	F = ce
	goto aE
m:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aM
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aN
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aL
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + aN
	Y = 0
	goto e
aF:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	X = cl
	goto aG
aH:
	aG = 0
	m.StepsLeft = b - 1
	cn = Fn9614(m, F, aG)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aL = F
		aM = aG
		goto m
	}
	i = cn
	goto aI
aJ:
	aI = 1
	Y = i<<(uint(aI)%32) | aI
	goto e
aK:
	m.StepsLeft = b - 1
	cr = Fn4242(m, i)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cs = m.G1
	if cs == aJ {
		aL = i
		aM = aJ
		goto m
	}
	aK = cr
	goto aL
aM:
	Y = aK
	goto e
I:
	G = n
	goto J
L:
	m.StepsLeft = b - 1
	cI = Fn7454(m, j)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		t = j
		u = e
		v = G
		w = 2
		goto a
	}
	aQ = cI
	goto M
N:
	aa = 0
	H = Z + e
	if H < aa {
		J = aa
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H != 0 {
		o = aR
		p = H
		ab = aa
		goto f
	}
	r = aR
	ad = H
	s = 0
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	q = d + 4
	goto P
Q:
	m.StepsLeft = b - 1
	cN = Fn9643(m, o, p, q)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		t = o
		u = p
		v = q
		w = 3
		goto a
	}
	I = cN
	goto R
S:
	aU = o
	aV = q
	goto W
U:
	cR = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cR
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	cT = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cT
	ae = d + 4
	goto Y
Z:
	m.StepsLeft = b - 1
	cV = Fn8786(m, z, r, 4234, ae, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		t = r
		u = ae
		v = s
		w = 4
		goto a
	}
	aW = cV
	goto aa
ab:
	if aW != -1 {
		goto aN
	}
	aX = 0
aO:
	J = aX
	goto b
aN:
	aX = 6
	goto aO
ac:
	aZ = aY
	goto ad
ae:
	m.G0 = d + 16
	m.StepsLeft = b
	return J
}
func Fn8888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bj, bk, bl, bm, bn, t, bo, bp, bq, br, bs, bt, bu, r, c int32
	var e, j, av, aw, x, bv, bw, bx, by, bz, bA, bB, h, bC, bD, ax int32
	var y, s, bE, ay, bF, az, aA, bG, bH, bI, bJ, bK, aB, bL, bM, H int32
	var aC, bN, aa, bO, bP, bQ, bR, bS, bT, bU, bV, aD, bW, bX, ab, bY int32
	var aE, bZ, b0, ac, b1, b2, b3, b4, b5, b6, aF, b7, b8, b9, aG, ca int32
	var I, cb, aH, cc, cd, ce, aI, J, d, cf, aJ, cg, aK, ch, f, ci int32
	var aL, cj, aM, ck, cl, cm, cn, co, aN, cp, cq, K, aO, cr, ad, cs int32
	var ct, cu, cv, cw, cx, cy, cz, aP, cA, cB, ae, cC, aQ, cD, cE, af int32
	var cF, cG, cH, cI, cJ, cK, aR, cL, cM, cN, aS, cO, g, cP, cQ, z int32
	var aT, cR, aU, cS, cT, cU, cV, cW, aV, cX, cY, A, aW, cZ, c0, c1 int32
	var c2, c3, c4, c5, aX, c6, c7, ag, c8, aY, c9, da, aZ, db, dc, dd int32
	var de, df, dg, dh, a0, di, dj, dk, a1, dl, L, dm, dn, do, dp, dq int32
	var dr, a2, ds, dt, B, C, du, dv, dw, dx, dy, dz, dA, ah, dB, a3 int32
	var dC, a4, a5, dD, dE, ai, dF, N, dG, dH, aj, dI, dJ, a6, dK, a7 int32
	var dL, a8, a9, ba, dM, dN, dO, dP, dQ, dR, bb, dS, dT, dU, ak, dV int32
	var bc, O, dW, D, dX, dY, dZ, i, d0, al, P, d1, d2, d3, v, Q int32
	var w, E, F, d4, d5, bd, d6, d7, R, d8, be, S, T, U, V, W int32
	var d9, X, am, Y, an, ao, ea, eb, ec, ed, ee, ef, ap, eg, eh, ei int32
	var Z, aq, ar, ej, ek, el, em, en, eo, ep, as, eq, bf, er, es, at int32
	var et, bg, eu, ev, bh, bi, ew, ex, ey, ez, eA, eB, au, eC, eD, eE int32
	var eF, eG, k, l, n, o, p, q, eH, eI, eJ, eK, eL, eM, u, eN int32
	var eO, eP int32
	G = 0
	bj = m.G1
	if bj == 2 {
		goto m
	}
	r = l0
	c = l1
	e = l2
	j = l3
	av = G
	aw = G
	x = G
n:
	bv = m.G1
	if bv == 2 {
		goto o
	}
	h = G
p:
	bC = m.G1
	if bC == 0 {
		goto q
	}
	y = av
	s = aw
r:
	bE = m.G1
	if y != 0 {
		goto s
	}
	ay = 1
t:
	if ay == 0 {
		v = c
		Q = e
		w = j
		E = y
		F = x
		goto d
	}
	bF = m.G1
	az = 0
	if base.B2i32(bF == az)|base.B2i32(h == az) != 0 {
		goto u
	}
	I = y
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	J = I
	d = x
x:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	f = J
z:
	ci = m.G1
	if f != 0 {
		goto A
	}
	aL = 1
B:
	if aL == 0 {
		X = c
		am = e
		Y = j
		an = f
		ao = d
		goto e
	}
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	g = j
D:
	cP = m.G1
	cQ = m.G1
	if cQ != 0 {
		goto E
	}
	z = base.B2i32(e == g)
F:
	if z != 0 {
		goto G
	}
	aT = 1
H:
	if aT != 0 {
		goto I
	}
	O = c
J:
	dW = m.G1
	if dW != 0 {
		goto K
	}
	D = r + 12
L:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(h == 5) != 0 {
		goto M
	}
	i = O
N:
	d0 = m.G1
	if d0 == 0 {
		goto O
	}
	P = D
P:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(h == 6) != 0 {
		goto Q
	}
R:
	d3 = m.G1
	if d3 == 0 {
		S = i
		T = P
		U = g
		V = f
		W = d
		goto b
	}
	v = i
	Q = P
	w = g
	E = f
	F = d
d:
	d4 = m.G1
	if d4 == 0 {
		goto S
	}
T:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(h == 7) != 0 {
		goto U
	}
	R = Q
V:
	d8 = m.G1
	if R != 0 {
		goto W
	}
	be = 1
X:
	if be == 0 {
		X = v
		am = R
		Y = w
		an = E
		ao = F
		goto e
	}
	S = v
	T = R
	U = w
	V = E
	W = F
b:
	d9 = m.G1
	if d9 == 0 {
		goto Y
	}
	X = S
	am = T
	Y = U
	an = V
	ao = W
e:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(h == 8) != 0 {
		goto Z
	}
aa:
	eG = m.G1
	if eG == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 28
	bn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	br = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	r = bo
	c = bu
	e = bp
	j = bq
	av = br
	aw = bs
	x = bt
	goto n
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = q
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = p
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 28
	m.StepsLeft = b
	return 0
o:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	h = bB
	goto p
q:
	bD = m.G0
	ax = bD - 96
	m.G0 = ax
	y = base.B2i32(e == 0)
	s = ax
	goto r
s:
	ay = bE
	goto t
u:
	aA = 0
	bG = m.G1
	if bG == 2 {
		goto ac
	}
	H = c
	aC = aA
ad:
	bN = m.G1
	if bN != 0 {
		goto ae
	}
	aa = 0
af:
	bO = m.G1
	bP = m.G1
	if bP == 2 {
		goto ag
	}
	aD = aA
ah:
	if base.B2i32(bO == 0)|base.B2i32(aD == 0) != 0 {
		goto ai
	}
	ab = H
aj:
	bY = m.G1
	if bY == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ca = m.G1
	if ca == 1 {
		k = c
		l = e
		n = j
		o = y
		p = x
		q = 0
		goto a
	}
	I = aG
	goto v
al:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = H
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aa
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	aG = 0
	goto f
ac:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 8
	bK = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(aB)))
	bM = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	H = bL
	aC = bM
	goto ad
ae:
	aa = aC
	goto af
ag:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aD = bV
	goto ah
ai:
	m.StepsLeft = b - 1
	bW = Fn4608(m, H)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto al
	}
	ab = bW
	goto aj
ak:
	if ab < 0 {
		ac = aa
		goto g
	}
	aE = ab & 16777215
	bZ = *(*int32)(unsafe.Add(a, _consts[49]))
	if bZ <= aE {
		ac = 0
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aE<<4)+uint32(_consts[50])))
	ac = b0
g:
	aG = ac
	goto f
w:
	if e == I {
		v = c
		Q = e
		w = j
		E = I
		F = x
		goto d
	}
	base.MemoryFill(m, s, int32(0), int32(90))
	aH = c + 16
	cc = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cd&32 != 0 {
		goto am
	}
	aI = aH
an:
	J = aI
	d = cc
	goto x
am:
	ce = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = ce
	goto an
y:
	aJ = 0
	m.StepsLeft = b - 1
	cg = Fn8812(m, r, J, d, e, j, s, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	aK = 1
	ch = m.G1
	if ch == aK {
		k = c
		l = e
		n = j
		o = J
		p = d
		q = aK
		goto a
	}
	f = cg
	goto z
A:
	aL = ci
	goto B
C:
	aM = 0
	ck = m.G1
	if ck == 2 {
		goto ao
	}
	K = r
	aO = aM
ap:
	cr = m.G1
	if cr != 0 {
		goto aq
	}
	ad = 0
ar:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto as
	}
	aP = aM
at:
	if base.B2i32(cs == 0)|base.B2i32(aP == 0) != 0 {
		goto au
	}
	ae = K
av:
	cC = m.G1
	if cC == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cO = m.G1
	if cO == 1 {
		k = c
		l = e
		n = j
		o = f
		p = d
		q = 2
		goto a
	}
	g = aS
	goto D
ax:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = K
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ad
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aS = 0
	goto h
ao:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aN)))
	cq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	K = cp
	aO = cq
	goto ap
aq:
	ad = aO
	goto ar
as:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aP = cz
	goto at
au:
	m.StepsLeft = b - 1
	cA = Fn4608(m, K)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto ax
	}
	ae = cA
	goto av
aw:
	if ae < 0 {
		af = ad
		goto i
	}
	aQ = ae & 16777215
	cD = *(*int32)(unsafe.Add(a, _consts[49]))
	if cD <= aQ {
		af = 0
		goto i
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aQ<<4)+uint32(_consts[50])))
	af = cE
i:
	aS = af
	goto h
E:
	z = e
	goto F
G:
	aT = cP
	goto H
I:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 3) != 0 {
		goto ay
	}
	L = c
az:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 4) != 0 {
		goto aA
	}
	bc = L
aB:
	O = bc
	goto J
ay:
	aU = 0
	cS = m.G1
	if cS == 2 {
		goto aC
	}
	A = c
	aW = aU
aD:
	cZ = m.G1
	if cZ == 2 {
		goto aE
	}
	aX = aU
aF:
	c6 = m.G1
	if c6 == 0 {
		goto aG
	}
	ag = aW
aH:
	c8 = m.G1
	aY = 0
	if base.B2i32(c8 == aY)|base.B2i32(aX == aY) != 0 {
		goto aI
	}
	aZ = A
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dl = m.G1
	if dl == 1 {
		k = c
		l = z
		n = g
		o = f
		p = d
		q = 3
		goto a
	}
	L = a1
	goto az
aC:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(aV)))
	cY = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	A = cX
	aW = cY
	goto aD
aL:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = A
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = ag
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	a1 = 0
	goto j
aE:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aX = c5
	goto aF
aG:
	m.StepsLeft = b - 1
	c7 = Fn7626(m, A)
	a = m.M
	b = m.StepsLeft
	ag = c7
	goto aH
aI:
	m.StepsLeft = b - 1
	c9 = Fn9561(m, ag, A)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aL
	}
	aZ = c9
	goto aJ
aK:
	a1 = aZ
	goto j
aA:
	dn = m.G1
	if dn == 2 {
		goto aM
	}
	B = L
	C = g
aN:
	du = m.G1
	if du == 2 {
		goto aO
	}
	ah = 0
aP:
	dB = m.G1
	if C != 0 {
		goto aQ
	}
	a3 = 1
aR:
	if a3 != 0 {
		goto aS
	}
	N = B
aT:
	dG = m.G1
	if dG == 0 {
		goto aU
	}
	aj = C
aV:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(ah == 1) != 0 {
		goto aW
	}
	a7 = N
aX:
	dL = m.G1
	if dL == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dV = m.G1
	if dV == 1 {
		k = L
		l = z
		n = g
		o = f
		p = d
		q = 4
		goto a
	}
	bc = ak
	goto aB
aM:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(a2)))
	dt = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	B = ds
	C = dt
	goto aN
k:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ba
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	ak = 0
	goto c
aO:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	ah = dA
	goto aP
aQ:
	a3 = dB
	goto aR
aS:
	dC = m.G1
	a4 = 0
	if base.B2i32(dC == a4)|base.B2i32(ah == a4) != 0 {
		goto aZ
	}
	ai = B
a0:
	dF = m.G1
	if dF == 0 {
		goto a1
	}
	N = ai
	goto aT
aZ:
	a5 = 0
	m.StepsLeft = b - 1
	dD = Fn4640(m, B, a5)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		a8 = B
		a9 = C
		ba = a5
		goto k
	}
	ai = dD
	goto a0
a1:
	ak = ai
	goto c
aU:
	dH = *(*int32)(unsafe.Add(a, uint32(C+68)))
	aj = dH & 16777215
	goto aV
aW:
	m.StepsLeft = b - 1
	dJ = Fn4640(m, N, aj)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dK = m.G1
	if dK == a6 {
		a8 = N
		a9 = aj
		ba = a6
		goto k
	}
	a7 = dJ
	goto aX
aY:
	ak = a7
	goto c
K:
	D = z
	goto L
M:
	m.StepsLeft = b - 1
	dY = Fn9523(m, O)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		k = O
		l = D
		n = g
		o = f
		p = d
		q = 5
		goto a
	}
	i = dY
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	if i == 0 {
		S = i
		T = D
		U = g
		V = f
		W = d
		goto b
	}
	al = i & 3
	if al != 0 {
		S = i
		T = al
		U = g
		V = f
		W = d
		goto b
	}
	P = al
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5653(m, r, i)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = i
		l = P
		n = g
		o = f
		p = d
		q = 6
		goto a
	}
	goto R
S:
	base.MemoryFill(m, s, int32(0), int32(90))
	goto T
U:
	bd = 0
	m.StepsLeft = b - 1
	d6 = Fn8809(m, r, v, w, s, bd, bd)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		k = v
		l = Q
		n = w
		o = E
		p = F
		q = 7
		goto a
	}
	R = d6
	goto V
W:
	be = d8
	goto X
Y:
	m.G0 = s + 96
	m.StepsLeft = b
	return r
Z:
	eb = m.G1
	if eb == 2 {
		goto a2
	}
	Z = X
	aq = Y
	ar = s
a3:
	ej = m.G1
	if ej == 2 {
		goto a4
	}
	as = 0
a5:
	eq = m.G1
	bf = 0
	if base.B2i32(eq == bf)|base.B2i32(as == bf) != 0 {
		goto a6
	}
	at = Z
a7:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(as == 1) != 0 {
		goto a8
	}
a9:
	ev = m.G1
	if ev == 0 {
		goto ba
	}
bb:
	eF = m.G1
	if eF == 1 {
		k = X
		l = am
		n = Y
		o = an
		p = ao
		q = 8
		goto a
	}
	goto aa
a2:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 12
	ef = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(ap)))
	eh = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Z = eg
	aq = eh
	ar = ei
	goto a3
l:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = bi
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bh
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ar
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 12
	goto bb
a4:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	as = ep
	goto a5
a6:
	m.StepsLeft = b - 1
	er = Fn8807(m, Z, aq, ar)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		bh = Z
		bi = 0
		goto l
	}
	at = er
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5257(m, at)
	a = m.M
	b = m.StepsLeft
	bg = 1
	eu = m.G1
	if eu == bg {
		bh = at
		bi = bg
		goto l
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, av, aw, ax, ay, az, c, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, g, i, k, e, u, L, N, O, P, v, Q, aL, aM, aN int32
	var aO, aP, aQ, aR, w, aS, aT, x, y, R, S, aU, aV, T, aW, aX int32
	var z, U, aY, aZ, l, n, o, h, p, A, a0, V, a1, a2, j, a3 int32
	var B, a4, W, C, q, D, X, r, E, Y, Z, a5, a6, a7, F, s int32
	var G, a8, a9, aa, ba, bb, t, H, ab, bc, ac, ad, ae, bd, be, I int32
	var af, ag, ah, J, ai, aj, ak, bf, al, K, bg, am, an, ao, ap, aq int32
	var ar, as, at, au, bh, bi, bj, bk, bl, bm, d, bn, bo, bp int32
	_ = a9
	f = 0
	av = m.G1
	if av == 2 {
		goto g
	}
	g = l0
	i = l1
	k = l2
	e = l3
	u = l4
	L = f
	N = f
	O = f
	P = f
	v = f
	Q = f
h:
	aL = m.G1
	if aL == 2 {
		goto i
	}
	w = f
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	l = u
	n = L
	o = N
	h = O
	p = P
	A = Q
l:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(w == V) != 0 {
		goto m
	}
	j = l
n:
	a3 = m.G1
	if a3 != 0 {
		goto o
	}
	B = base.B2i32(0 <= j)
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	W = B
	C = k
	q = o
	D = p
r:
	X = g
	r = W
	E = j
	Y = n
	Z = v
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	F = X
	s = Y
	G = Z
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(w == 1) != 0 {
		goto v
	}
w:
	bb = m.G1
	if bb == 0 {
		goto x
	}
	ak = s
y:
	bf = m.G1
	if bf != 0 {
		goto z
	}
	al = 0
A:
	K = al
a:
	bg = m.G1
	if bg == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 44
	az = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aA
	i = aK
	k = aB
	e = aC
	u = aD
	L = aE
	N = aF
	O = aG
	P = aH
	v = aI
	Q = aJ
	goto h
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = au
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 44
	m.StepsLeft = b
	return 0
i:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	w = aR
	goto j
k:
	aT = m.G0
	x = aT - 288
	m.G0 = x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	R = g + 24
	S = y + R
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aU == 0 {
		goto C
	}
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(e+40)))
	l = u & -1073741825
	n = 0
	o = x + 16
	h = x
	p = aZ
	A = R
	goto l
C:
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aV)
	T = base.I32_extend8_s(y)
	if T < 0 {
		z = 4
		goto c
	}
	if T != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aW <= 1 {
		goto d
	}
	z = 20
c:
	U = g + 20
	aY = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = z + aY
	goto D
d:
	aX = int32(*(*int16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[78]))))
	z = aX
	goto c
m:
	m.StepsLeft = b - 1
	a1 = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, i, k, o, e)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		am = g
		an = i
		ao = k
		ap = l
		aq = n
		ar = o
		as = p
		at = v
		au = 0
		goto b
	}
	j = a1
	goto n
o:
	B = i
	goto p
q:
	if B == 0 {
		goto E
	}
	if j == 0 {
		K = n
		goto a
	}
	W = h + 16 | 8
	C = e + 28
	q = g + 20
	D = e + 12
	goto r
E:
	K = j
	goto a
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	F = a7
	s = h + 9
	G = a6
	goto u
v:
	m.StepsLeft = b - 1
	a9 = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, F, s, e)
	a = m.M
	b = m.StepsLeft
	aa = 1
	ba = m.G1
	if ba == aa {
		am = F
		an = r
		ao = C
		ap = E
		aq = s
		ar = q
		as = D
		at = G
		au = aa
		goto b
	}
	goto w
x:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	H = A + t
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ab == 0 {
		goto F
	}
	ah = t
	J = H
	ai = ab
G:
	aj = E - 1
	if aj != 0 {
		X = ah
		r = r + 20
		E = aj
		Y = J
		Z = ai
		goto s
	}
	ak = J
	goto y
F:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bc)
	ac = base.I32_extend8_s(t)
	ad = 0
	ae = base.B2i32(ad <= ac)
	if ae == ad {
		I = 4
		goto e
	}
	if ac != 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if bd <= 1 {
		goto f
	}
	I = 20
e:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = I + af
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	ah = ag
	J = af
	ai = ae
	goto G
f:
	be = int32(*(*int16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[78]))))
	I = be
	goto e
z:
	al = ak
	goto A
B:
	m.G0 = h + 288
	m.StepsLeft = b
	return K
}
func Fn9336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aI, aJ, aK, aL, aM, n, aN, aO, aP, aQ, aR, aS, e, c, j int32
	var ae, o, p, aT, aU, aV, aW, aX, aY, aZ, k, a0, V, a1, h, a2 int32
	var af, ag, W, P, Q, i, a3, R, X, Y, a4, ah, a5, a6, ai, a7 int32
	var aj, a8, ak, a9, ba, S, d, l, bb, bc, al, bd, f, be, g, bf int32
	var am, an, bg, ao, ap, Z, T, A, B, bh, U, aa, ab, bi, bj, bk int32
	var aq, bl, ar, bm, C, as, at, au, av, aw, ax, ay, az, ac, aA, aB int32
	var bn, D, E, F, q, G, H, bo, bp, bq, I, r, J, K, L, N int32
	var br, bs, bt, aC, aD, aE, aF, aG, aH, bu, bv, ad, bw, bx, by, s int32
	var t, u, v, w, x, y, bz, bA, bB, bC, bD, bE, z, bF, bG, bH int32
	O = 0
	aI = m.G1
	if aI == 2 {
		goto d
	}
	e = l0
	c = l1
	j = l2
	ae = O
	o = O
	p = O
e:
	aT = m.G1
	if aT == 2 {
		goto f
	}
	k = O
g:
	a0 = m.G1
	if a0 != 0 {
		goto h
	}
	V = 1
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	W = j
	P = V
	Q = o
	i = p
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	Y = W
m:
	a4 = m.G1
	ah = 0
	if base.B2i32(a4 == ah)|base.B2i32(k == ah) != 0 {
		goto n
	}
o:
	a6 = m.G1
	if a6 == 0 {
		goto p
	}
	ai = Y
q:
	a7 = m.G1
	if a7 == 0 {
		goto r
	}
	S = ai
	d = P
	l = Q
s:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	f = S
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	Z = e
	T = c
	A = l
	B = i
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	ab = Z
y:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
A:
	bk = m.G1
	if bk == 0 {
		goto B
	}
	aq = ab
C:
	bl = m.G1
	if bl == 0 {
		goto D
	}
	au = aq
	av = T
	aw = d
E:
	ax = au
	ay = av
	az = f
	ac = aw
	aA = A
	aB = B
F:
	bn = m.G1
	if bn == 0 {
		goto G
	}
	D = ax
	E = ay
	F = az
	q = ac
	G = aA
	H = aB
b:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
I:
	bq = m.G1
	if bq == 0 {
		goto J
	}
	I = D
	r = E
	J = F
	K = q
	L = G
	N = H
c:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	bt = m.G1
	if bt == 0 {
		goto M
	}
	aC = I
	aD = r
	aE = J
	aF = K
	aG = L
	aH = N
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
	ad = aC
P:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
R:
	by = m.G1
	if by == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = aN
	c = aS
	j = aO
	ae = aP
	o = aQ
	p = aR
	goto e
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = y
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = s
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = x
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 24
	m.StepsLeft = b
	return 0
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	k = aZ
	goto g
h:
	V = ae
	goto i
j:
	if j != 0 {
		ax = e
		ay = c
		az = j
		ac = V
		aA = o
		aB = p
		goto F
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		D = e
		E = c
		F = j
		q = h
		G = o
		H = p
		goto b
	}
	if h&3 != 0 {
		D = e
		E = c
		F = j
		q = h
		G = o
		H = p
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a2&31 != 12 {
		D = e
		E = c
		F = j
		q = h
		G = o
		H = p
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ag = af & -2
	W = ag
	P = h
	Q = ag
	i = af
	goto k
l:
	R = W
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 27866556 {
		ai = R
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if X != 0 {
		R = X
		goto T
	}
	Y = X
	goto m
n:
	m.StepsLeft = b - 1
	Fn5123(m, Q, 27866556)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		s = e
		t = c
		u = Y
		v = P
		w = Q
		x = i
		y = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aj = P + 20
	if i&1 == 0 {
		goto U
	}
	ak = aj
V:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(c+8)))
	S = ba
	d = ak
	l = a9
	goto s
U:
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a8
	goto V
t:
	m.StepsLeft = b - 1
	bc = m.T0[l].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	b = m.StepsLeft
	al = 1
	bd = m.G1
	if bd == al {
		s = e
		t = c
		u = S
		v = d
		w = l
		x = i
		y = al
		goto a
	}
	f = bc
	goto u
v:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = base.B2i32(g == 0)
	if g == 0 {
		I = bf
		r = g
		J = f
		K = d
		L = l
		N = i
		goto c
	}
	am = g & 3
	if am != 0 {
		I = am
		r = g
		J = f
		K = d
		L = l
		N = i
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = base.B2i32(an&31 != 12)
	if an&31 != 12 {
		I = bg
		r = g
		J = f
		K = d
		L = l
		N = i
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ap = ao & -2
	Z = ap
	T = g
	A = ap
	B = ao
	goto w
x:
	U = Z
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 27866556 {
		aq = U
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aa != 0 {
		U = aa
		goto W
	}
	ab = aa
	goto y
z:
	m.StepsLeft = b - 1
	Fn5123(m, A, 27866556)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		s = ab
		t = T
		u = f
		v = d
		w = A
		x = B
		y = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ar = T + 20
	if B&1 == 0 {
		goto X
	}
	C = ar
Y:
	as = base.B2i32(C != d)
	if C != d {
		aC = as
		aD = C
		aE = f
		aF = d
		aG = A
		aH = B
		goto N
	}
	if f != 0 {
		goto Z
	}
	at = 3
aa:
	au = as
	av = C
	aw = at
	goto E
X:
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	C = bm
	goto Y
Z:
	at = f
	goto aa
G:
	m.StepsLeft = b
	return ac
H:
	m.StepsLeft = b - 1
	Fn5124(m, q, 25185337)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		s = D
		t = E
		u = F
		v = q
		w = G
		x = H
		y = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn5124(m, r, 25185337)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		s = I
		t = r
		u = J
		v = K
		w = L
		x = N
		y = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bv = *(*int32)(unsafe.Add(a, _consts[79]))
	ad = bv
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5083(m, ad, 25231755, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		s = ad
		t = aD
		u = aE
		v = aF
		w = aG
		x = aH
		y = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9440(m *base.Module, l0 int32, l1 int32) {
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
func Fn9472(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aQ, aR, aS, aT, aU, i, aV, aW, aX, aY, aZ, d, V, W, X int32
	var Y, a0, a1, a2, a3, a4, a5, a6, s, a7, a8, Z, a9, aa, ab, t int32
	var j, c, u, ba, v, bb, ac, ad, w, ae, bc, x, f, k, bd, be int32
	var y, g, bf, af, bg, bh, z, bi, ag, l, bj, A, H, I, bk, bl int32
	var ah, bm, J, bn, B, C, D, bo, ai, aj, ak, al, bp, am, bq, an int32
	var ao, ap, n, o, K, p, br, L, bs, aq, ar, bt, bu, as, at, au int32
	var bv, q, e, bw, bx, by, bz, E, av, F, aw, bA, ax, ay, az, N int32
	var bB, G, bC, aA, aB, bD, aC, bE, bF, bG, O, bH, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, bI, aM, aN, aO, aP, bJ, bK, P, bL, bM, bN int32
	var Q, R, S, T, U, bO, bP, bQ, bR, bS, bT, r, bU, bV, bW int32
	var bX int64
	h = 0
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	d = l0
	V = h
	W = h
	X = h
	Y = h
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	s = h
h:
	a7 = m.G1
	if a7 == 0 {
		goto i
	}
	t = V
	j = W
	c = X
	u = Y
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	x = t
	f = j
	k = u
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	y = x
	g = k
n:
	bf = m.G1
	af = 0
	if base.B2i32(bf == af)|base.B2i32(s == af) != 0 {
		goto o
	}
	z = y
p:
	bi = m.G1
	if bi == 0 {
		goto q
	}
	H = z
	I = g
r:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	J = H
t:
	bn = m.G1
	if bn == 0 {
		goto u
	}
v:
	B = J
	C = f
	D = I
b:
	bo = m.G1
	if bo == 0 {
		goto w
	}
	aE = d
	aF = B
	aG = C
	aH = D
x:
	aI = aE
	aJ = aF
	aK = aG
	aL = aH
y:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	aM = aI
	aN = aJ
	aO = aK
	aP = aL
A:
	bJ = m.G1
	if bJ == 0 {
		goto B
	}
	P = aM
C:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(s == 2) != 0 {
		goto D
	}
E:
	bN = m.G1
	if bN == 0 {
		goto F
	}
	m.StepsLeft = b
	return
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = aV
	V = aZ
	W = aW
	X = aX
	Y = aY
	goto f
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = U
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = T
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	m.StepsLeft = b
	return
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	s = a6
	goto h
i:
	a8 = m.G0
	Z = a8 - 32
	m.G0 = Z
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aa = int32(1) << (uint(a9) % 32)
	ab = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = ab
	j = base.B2i32(uint32(aa) < uint32(ab<<2))
	c = Z
	u = aa
	goto j
k:
	if j != 0 {
		aI = d
		aJ = t
		aK = j
		aL = u
		goto y
	}
	v = t << 1
	if 134217728 <= uint32(v) {
		aM = d
		aN = v
		aO = j
		aP = u
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb
	ac = 32 - base.I32_clz(v)
	ad = 2
	if uint32(ad) < uint32(ac) {
		goto G
	}
	w = ad
H:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(w)
	ae = w << 3
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+uint32(_consts[80]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(bc)
	x = base.B2i32(uint32(v) < 16)
	f = int32(12) << (uint(w) % 32)
	k = ae
	goto l
G:
	w = ac
	goto H
m:
	if x != 0 {
		H = x
		I = k
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	y = f + be<<2
	g = k + 27868148
	goto n
o:
	m.StepsLeft = b - 1
	bg = Fn5822(m, y)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		Q = d
		R = y
		S = f
		T = g
		U = 0
		goto c
	}
	z = bg
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	l = z + f
	if l == ag {
		B = l
		C = f
		D = g
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	A = bj << 2
	if A == 0 {
		B = l
		C = A
		D = g
		goto b
	}
	base.MemoryFill(m, l, int32(0), A)
	B = l
	C = A
	D = g
	goto b
s:
	m.StepsLeft = b - 1
	bl = Fn5822(m, f)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bm = m.G1
	if bm == ah {
		Q = d
		R = H
		S = f
		T = I
		U = ah
		goto c
	}
	J = bl
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto v
w:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ai)
	aj = c + 8
	ak = *(*int32)(unsafe.Add(a, uint32(d+4)))
	al = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if uint32(ak) < uint32(al) {
		goto I
	}
J:
	N = d + 20
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 5 <= uint32(G) {
		goto K
	}
	aA = 0
L:
	aB = 12
	m.StepsLeft = b - 1
	Fn5847(m, bB, int32(int64(aA)+int64(aB<<(uint(G)%32))))
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bD)
	aC = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+9)))
	*(*uint16)(unsafe.Add(a, uint32(d+aC))) = uint16(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d+aB)))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = bG
	O = d + 3
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aD = bH + aC
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aD)
	aE = O
	aF = aD
	aG = G
	aH = N
	goto x
I:
	bp = *(*int32)(unsafe.Add(a, uint32(d+20)))
	am = c + 10
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ao = c + 28
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	n = int32(int64(ap) + int64(int32(12)<<(uint(an)%32)))
	o = ai
	K = ak
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = bp + K*12
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if br != -1 {
		goto N
	}
	ay = o
O:
	az = K + 1
	if az != al {
		o = ay
		K = az
		goto M
	}
	goto J
N:
	L = ap + o*12
	if p != L {
		goto P
	}
Q:
	if base.B2i32(uint32(an) < 5)|base.B2i32(n == 0) != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ar = -1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	at = as
	au = as
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 5 <= uint32(aq) {
		goto S
	}
	q = 0
T:
	e = at & int32(int64(ar<<(uint(bt)%32))^int64(ar))
	switch bu {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	default:
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q+e<<2)))
	E = bz
d:
	if 2 <= uint32(E) {
		goto X
	}
	F = o + 2
	switch bq {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(n+e<<2))) = F
a:
	aw = c + 20
	bA = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bA + ax
	ay = o + ax
	goto O
P:
	bs = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bs
	bX = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(L))) = bX
	goto Q
S:
	bv = *(*int32)(unsafe.Add(a, uint32(ao)))
	q = int32(int64(bv) + int64(int32(12)<<(uint(aq)%32)))
	goto T
W:
	by = *(*int32)(unsafe.Add(a, uint32(q+e<<2)))
	E = by
	goto d
V:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(q+e<<1))))
	E = bx
	goto d
U:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e+q))))
	E = bw
	goto d
X:
	av = int32(uint32(au) >> 11)
	at = av + e*5 + 1
	au = av
	goto R
aa:
	*(*int32)(unsafe.Add(a, uint32(n+e<<2))) = F
	goto a
Z:
	*(*uint16)(unsafe.Add(a, uint32(n+e<<1))) = uint16(F)
	goto a
Y:
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(F)
	goto a
K:
	bC = *(*int32)(unsafe.Add(a, uint32(G<<3)+uint32(_consts[81])))
	aA = bC << 2
	goto L
z:
	m.G0 = c + 32
	m.StepsLeft = b
	return
B:
	bK = *(*int32)(unsafe.Add(a, _consts[79]))
	P = bK
	goto C
D:
	m.StepsLeft = b - 1
	Fn5083(m, P, 25252810, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		Q = P
		R = aN
		S = aO
		T = aP
		U = 2
		goto c
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aS, aT, aU, aV, aW, p, aX, aY, aZ, a0, a1, a2, a3, d, e int32
	var c, ad, ae, af, h, a4, a5, a6, a7, a8, a9, ba, f, bb, bc, ag int32
	var ah, g, C, x, bd, D, be, ai, aj, ak, K, L, bf, al, bg, u int32
	var v, bh, bi, bj, bk, bl, bm, bn, bo, y, bp, bq, br, bs, bt, bu int32
	var bv, am, bw, bx, by, N, bz, an, ao, bA, bB, bC, bD, bE, bF, bG int32
	var ap, bH, bI, bJ, bK, bL, aq, bM, bN, ar, bO, bP, bQ, bR, bS, bT int32
	var bU, q, bV, bW, bX, bY, bZ, b0, b1, O, b2, P, b3, b4, as, at int32
	var au, Q, b5, av, b6, b7, b8, aw, b9, ca, ax, cb, cc, cd, ce, cf int32
	var ay, cg, ch, ci, cj, ck, cl, az, E, cm, R, cn, co, cp, z, cq int32
	var S, cr, cs, r, ct, cu, cv, cw, cx, cy, aA, cz, cA, T, F, cB int32
	var cC, cD, cE, cF, cG, cH, U, cI, aB, cJ, cK, V, cL, cM, aC, cN int32
	var aD, aE, cO, cP, cQ, cR, cS, cT, aF, cU, cV, cW, cX, A, B, aG int32
	var aH, cY, W, s, G, cZ, aI, aJ, aK, X, Y, c0, aL, c1, c2, Z int32
	var c3, H, I, c4, J, c5, c6, c7, aa, c8, ab, aM, aN, aO, ac, aP int32
	var aQ, c9, aR, da, db, i, j, k, l, n, o, dc, dd, de, df, dg int32
	var dh, t, di, dj, dk int32
	_ = cM
	w = 0
	aS = m.G1
	if aS == 2 {
		goto k
	}
	d = l0
	e = l1
	c = l2
	ad = w
	ae = w
	af = w
	h = w
l:
	a4 = m.G1
	if a4 == 2 {
		goto m
	}
	f = w
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	g = ad
	C = ae
	x = af
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	D = C
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	K = g
	L = D
t:
	bf = m.G1
	al = 0
	if base.B2i32(bf == al)|base.B2i32(f == al) != 0 {
		goto u
	}
v:
	u = K
	v = L
c:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	az = u
	E = v
A:
	cm = m.G1
	if cm != 0 {
		goto B
	}
	R = base.B2i32(d != 1)
C:
	cn = m.G1
	if cn == 0 {
		goto D
	}
	z = R
E:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	r = E
G:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	A = d
	B = e
	aG = z
	aH = h
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = m.G1
	if cY == 0 {
		goto K
	}
	s = aG
	G = aH
L:
	cZ = m.G1
	if cZ == 0 {
		goto M
	}
	Y = G
N:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
	Z = s
P:
	c3 = m.G1
	if c3 == 0 {
		goto Q
	}
R:
	H = Z
	I = Y
S:
	c4 = m.G1
	if c4 != 0 {
		goto T
	}
	J = B + 4
U:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
	aa = H
W:
	c8 = m.G1
	if c8 == 0 {
		goto X
	}
	aM = A
Y:
	aN = aM
	aO = J
	ac = aa
	aP = r
	aQ = I
Z:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
e:
	db = m.G1
	if db == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 28
	aW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = aX
	e = a3
	c = aY
	ad = aZ
	ae = a0
	af = a1
	h = a2
	goto l
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = o
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = n
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 28
	m.StepsLeft = b
	return 0
m:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	f = ba
	goto n
o:
	bc = m.G0
	ag = bc - 16
	m.G0 = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	g = ah
	C = base.B2i32(ah&542720 == 0)
	x = ag
	goto p
q:
	if C != 0 {
		az = g
		E = C
		goto A
	}
	D = base.B2i32(c == 0)
	goto r
s:
	if D != 0 {
		u = g
		v = D
		goto c
	}
	ai = c & 3
	if ai != 0 {
		u = g
		v = ai
		goto c
	}
	aj = base.B2i32(g&16415 != 16389)
	if g&16415 != 16389 {
		u = g
		v = aj
		goto c
	}
	ak = g & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	K = ak
	L = aj
	goto t
u:
	m.StepsLeft = b - 1
	Fn5229(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		i = d
		j = e
		k = K
		l = L
		n = h
		o = 0
		goto a
	}
	goto v
w:
	bi = m.G1
	if bi == 2 {
		goto ac
	}
	y = c
ad:
	bp = m.G1
	if bp == 2 {
		goto ae
	}
	am = 0
af:
	bw = m.G1
	if bw == 0 {
		goto ag
	}
	N = y
ah:
	bz = m.G1
	an = 0
	if base.B2i32(bz == an)|base.B2i32(am == an) != 0 {
		goto ai
	}
aj:
	bB = m.G1
	if bB == 0 {
		goto ak
	}
b:
	aq = 1
	bM = m.G1
	if bM == aq {
		i = d
		j = e
		k = u
		l = v
		n = h
		o = aq
		goto a
	}
	goto x
ac:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	y = bo
	goto ad
al:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ao
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ap
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = N
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ap
	goto b
ae:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	am = bv
	goto af
ag:
	if y == 0 {
		goto b
	}
	if y&3 != 0 {
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if bx&8 == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, _consts[79]))
	N = by
	goto ah
ai:
	ao = 0
	m.StepsLeft = b - 1
	Fn5083(m, N, 25291803, ao)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto al
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ar = 0
	bO = m.G1
	if bO == 2 {
		goto am
	}
	q = c
an:
	bV = m.G1
	if bV == 2 {
		goto ao
	}
	O = ar
ap:
	b2 = m.G1
	if b2 != 0 {
		goto aq
	}
	P = base.B2i32(q == 0)
ar:
	b3 = m.G1
	b4 = m.G1
	if b4 != 0 {
		goto as
	}
	if P != 0 {
		goto d
	}
	if q&3 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if as&2048 != 0 {
		goto d
	}
	at = base.B2i32(as&16415 != 16389)
at:
	if at != 0 {
		goto au
	}
	au = 1
av:
	Q = 0
	b5 = m.G1
	if base.B2i32(b5 == Q)|base.B2i32(O == Q) != 0 {
		goto aw
	}
	av = Q
ax:
	if av != 0 {
		goto ay
	}
az:
	b7 = m.G1
	if b7 == 0 {
		goto f
	}
d:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(O == 1) != 0 {
		goto aA
	}
aB:
	ca = m.G1
	if ca == 0 {
		goto aC
	}
f:
	cl = m.G1
	if cl == 1 {
		i = d
		j = e
		k = u
		l = v
		n = h
		o = 2
		goto a
	}
	goto z
am:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	q = bU
	goto an
g:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ax
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + ay
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = q
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + ay
	goto f
ao:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	O = b1
	goto ap
aq:
	P = ar
	goto ar
as:
	at = P
	goto at
au:
	au = b3
	goto av
aw:
	av = au
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn9568(m, q)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		ax = 0
		goto g
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5227(m, q)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b9 = m.G1
	if b9 == aw {
		ax = aw
		goto g
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	R = az
	goto C
D:
	if R == 0 {
		goto aD
	}
	if d < 2 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, _consts[82]))
	z = cp
	goto E
aD:
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = d
	aO = e
	ac = co
	aP = E
	aQ = h
	goto Z
F:
	S = 0
	m.StepsLeft = b - 1
	cr = Fn9524(m, S, S, S, z)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		i = d
		j = e
		k = z
		l = E
		n = h
		o = 3
		goto a
	}
	r = cr
	goto G
H:
	cu = m.G1
	if cu == 2 {
		goto aE
	}
	T = r
	F = c
aF:
	cB = m.G1
	if cB == 2 {
		goto aG
	}
	U = 0
aH:
	cI = m.G1
	aB = 0
	if base.B2i32(cI == aB)|base.B2i32(U == aB) != 0 {
		goto aI
	}
	V = F
aJ:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(U == 1) != 0 {
		goto aK
	}
h:
	cX = m.G1
	if cX == 1 {
		i = d
		j = e
		k = z
		l = r
		n = h
		o = 4
		goto a
	}
	goto I
aE:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aA)))
	cA = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	T = cz
	F = cA
	goto aF
i:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aE
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = T
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 8
	goto h
aG:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	U = cH
	goto aH
aI:
	m.StepsLeft = b - 1
	cJ = Fn4608(m, F)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		aD = F
		aE = 0
		goto i
	}
	V = cJ
	goto aJ
aK:
	m.StepsLeft = b - 1
	cM = Fn4640(m, T, V)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cN = m.G1
	if cN == aC {
		aD = V
		aE = aC
		goto i
	}
	goto h
K:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = W
	s = W
	G = base.B2i32(W == 0)
	goto L
M:
	if G != 0 {
		X = G
		goto j
	}
	aI = s & 3
	if aI != 0 {
		X = aI
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = base.B2i32(aJ&31 == 5)
	if aJ&31 == 5 {
		H = s
		I = aK
		goto S
	}
	X = aK
j:
	Y = X
	goto N
O:
	aL = 5
	m.StepsLeft = b - 1
	c1 = Fn7669(m, s, aL, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = A
		j = B
		k = s
		l = r
		n = Y
		o = aL
		goto a
	}
	Z = c1
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Z
	goto R
T:
	J = B
	goto U
V:
	m.StepsLeft = b - 1
	c6 = Fn9658(m, r, H)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		i = A
		j = J
		k = H
		l = r
		n = I
		o = 6
		goto a
	}
	aa = c6
	goto W
X:
	ab = A - 1
	if ab != 0 {
		A = ab
		B = J
		aG = aa
		aH = I
		goto J
	}
	aM = ab
	goto Y
aa:
	aR = 0
	m.StepsLeft = b - 1
	Fn9682(m, c, aR, aR, ac)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		i = aN
		j = aO
		k = ac
		l = aP
		n = aQ
		o = 7
		goto a
	}
	goto e
ab:
	m.G0 = x + 16
	m.StepsLeft = b
	return c
}
func Fn9883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bv, bw, bx, by, bz, c, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, l, n, aa, ab, A, f, ay, az, aA, aB, aC, bL, bM, bN int32
	var bO, bP, bQ, bR, o, bS, bT, aD, aE, B, ac, r, bU, aF, aG, ad int32
	var i, j, bV, C, bW, aH, bX, bY, g, bZ, D, b0, E, b1, aI, aJ int32
	var b2, aK, b3, b4, b5, b6, b7, aL, b8, b9, F, aM, ca, cb, cc, cd int32
	var ce, cf, cg, aN, ch, ci, G, cj, aO, ae, ck, cl, p, cm, aP, cn int32
	var aQ, co, cp, cq, cr, cs, ct, aR, cu, cv, cw, aS, aT, cx, aU, aV int32
	var e, cy, H, cz, h, cA, af, cB, cC, cD, cE, cF, I, cG, cH, cI int32
	var cJ, ag, J, aW, aX, cK, cL, cM, cN, cO, cP, cQ, aY, cR, cS, ah int32
	var ai, K, cT, aZ, cU, cV, a0, cW, cX, a1, cY, cZ, c0, c1, c2, c3 int32
	var L, c4, c5, c6, a2, c7, N, c8, c9, a3, s, da, aj, db, dc, dd int32
	var de, df, O, dg, dh, di, dj, ak, P, a4, a5, dk, dl, dm, dn, do int32
	var dp, dq, a6, dr, ds, al, am, Q, dt, a7, du, dv, a8, dw, dx, a9 int32
	var dy, dz, dA, dB, dC, dD, R, dE, dF, dG, ba, dH, S, dI, bb, bc int32
	var t, bd, dJ, be, bf, T, an, dK, ao, dL, dM, dN, dO, dP, U, dQ int32
	var dR, dS, dT, ap, V, bg, bh, dU, dV, dW, dX, dY, dZ, d0, bi, d1 int32
	var d2, aq, ar, W, d3, bj, d4, d5, bk, d6, d7, bl, d8, d9, ea, eb int32
	var ec, ed, X, ee, ef, eg, bm, eh, Y, ei, ej, bn, q, u, v, ek int32
	var bo, bp, bq, as, at, au, el, em, Z, br, bs, bt, av, aw, en, bu int32
	var ax, eo, w, x, y, z, ep, eq, er, es, et, eu, d, ev, ew, ex int32
	k = 0
	bv = m.G1
	if bv == 2 {
		goto j
	}
	l = l0
	n = l1
	aa = l2
	ab = l3
	A = l4
	f = l5
	ay = k
	az = k
	aA = k
	aB = k
	aC = k
k:
	bL = m.G1
	if bL == 2 {
		goto l
	}
	o = k
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	B = ay
	ac = aA
	r = aC
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	aF = ac
q:
	aG = B
	ad = az
	i = aF
	j = aB
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = m.G1
	if bV != 0 {
		goto s
	}
	C = r + 12
t:
	bW = m.G1
	aH = 0
	if base.B2i32(bW == aH)|base.B2i32(o == aH) != 0 {
		goto u
	}
	g = C
v:
	bZ = m.G1
	if bZ != 0 {
		goto w
	}
	D = base.B2i32(uint32(g) < 256)
x:
	b0 = m.G1
	if b0 == 0 {
		goto y
	}
	E = D
z:
	b1 = m.G1
	if b1|E == 0 {
		goto A
	}
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(o == 1) != 0 {
		goto B
	}
	aU = E
C:
	aV = g
	e = aU
D:
	cy = m.G1
	if cy != 0 {
		goto E
	}
	H = base.B2i32(A == 0)
F:
	cz = m.G1
	if cz == 0 {
		goto G
	}
	h = H
H:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(o == 2) != 0 {
		goto I
	}
	N = j
J:
	c8 = m.G1
	if c8 == 0 {
		goto K
	}
	s = N
L:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(o == 3) != 0 {
		goto M
	}
	S = e
N:
	dI = m.G1
	if dI == 0 {
		goto O
	}
	bc = h
	t = S
	bd = s
P:
	dJ = m.G1
	if dJ == 0 {
		goto Q
	}
	T = bc
	an = bd
R:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(o == 4) != 0 {
		goto S
	}
	Y = t
T:
	ei = m.G1
	if ei == 0 {
		goto U
	}
	bn = Y
V:
	q = T
	u = bn
	v = an
b:
	ek = m.G1
	if ek == 0 {
		goto W
	}
	bq = q
X:
	as = bq
	at = u
	au = v
c:
	el = m.G1
	if el == 0 {
		goto Y
	}
	bs = as
	bt = i
Z:
	av = bs
	aw = bt
d:
	en = m.G1
	if en != 0 {
		goto aa
	}
	bu = aw - l
ab:
	ax = bu
e:
	eo = m.G1
	if eo == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 44
	bz = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = bA
	n = bK
	aa = bB
	ab = bC
	A = bD
	f = bE
	ay = bF
	az = bG
	aA = bH
	aB = bI
	aC = bJ
	goto k
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = z
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = r
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 44
	m.StepsLeft = b
	return 0
l:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	o = bR
	goto m
n:
	bT = m.G0
	aD = bT - 16
	m.G0 = aD
	aE = 0
	B = aE
	ac = base.B2i32(l == aE)
	r = aD
	goto o
p:
	if ac != 0 {
		ax = B
		goto e
	}
	if uint32(n) <= uint32(l) {
		ax = B
		goto e
	}
	aF = l
	goto q
s:
	C = aG
	goto t
u:
	m.StepsLeft = b - 1
	bX = Fn4654(m, i, n, C, aa)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		w = C
		x = ad
		y = j
		z = 0
		goto a
	}
	g = bX
	goto v
w:
	D = ad
	goto x
y:
	if D != 0 {
		q = g
		u = D
		v = j
		goto b
	}
	E = base.B2i32(1073741823 < uint32(g))
	goto z
A:
	aI = 1
	aJ = g << (uint(aI) % 32)
	aV = aJ
	e = aJ | aI
	goto D
B:
	aK = 0
	b3 = m.G1
	if b3 == 2 {
		goto ad
	}
	F = g
	aM = aK
ae:
	ca = m.G1
	if ca == 2 {
		goto af
	}
	aN = aK
ag:
	ch = m.G1
	if ch == 0 {
		goto ah
	}
	G = aM
ai:
	cj = m.G1
	aO = 0
	if base.B2i32(cj == aO)|base.B2i32(aN == aO) != 0 {
		goto aj
	}
	p = G
ak:
	cm = m.G1
	if cm == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = 1
	cx = m.G1
	if cx == aT {
		w = g
		x = E
		y = j
		z = aT
		goto a
	}
	aU = aS
	goto C
ad:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 8
	b7 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	F = b8
	aM = b9
	goto ae
am:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = F
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = G
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	aS = 0
	goto f
af:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aN = cg
	goto ag
ah:
	ci = *(*int32)(unsafe.Add(a, _consts[12]))
	G = ci
	goto ai
aj:
	ae = 1
	m.StepsLeft = b - 1
	ck = Fn4221(m, G, ae, ae)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == ae {
		goto am
	}
	p = ck
	goto ak
al:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if aP&16384 != 0 {
		goto an
	}
	cn = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = F
	aQ = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = aQ
	aS = p
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(p))) = aP&-16744449 | 32768
	aQ = F
	goto ao
E:
	H = aV
	goto F
G:
	if H != 0 {
		bc = H
		t = e
		bd = j
		goto P
	}
	h = 256
	goto H
I:
	af = 0
	cB = m.G1
	if cB == 2 {
		goto ap
	}
	ag = A
	J = e
	aW = af
	aX = af
aq:
	cK = m.G1
	if cK == 2 {
		goto ar
	}
	aY = af
as:
	cR = m.G1
	if cR == 0 {
		goto at
	}
	ai = aW
	K = aX
au:
	cT = m.G1
	aZ = 0
	if base.B2i32(cT == aZ)|base.B2i32(aY == aZ) != 0 {
		goto av
	}
	a0 = J
aw:
	cW = m.G1
	if cW == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c7 = m.G1
	if c7 == 1 {
		w = h
		x = e
		y = j
		z = 2
		goto a
	}
	N = a2
	goto J
ap:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(I)))
	cH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ag = cG
	J = cH
	aW = cJ
	aX = cI
	goto aq
ay:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ag
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ai
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	a2 = 0
	goto g
ar:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aY = cQ
	goto as
at:
	cS = m.G0
	ah = cS - 16
	m.G0 = ah
	ai = ah + 12
	K = ah
	goto au
av:
	m.StepsLeft = b - 1
	cU = Fn6020(m, ag, J, ai)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto ay
	}
	a0 = cU
	goto aw
ax:
	cX = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.G0 = K + 16
	if a0 != 0 {
		goto az
	}
	a1 = 2
aA:
	a2 = a1
	goto g
az:
	a1 = cX
	goto aA
K:
	c9 = base.B2i32(N == 2)
	if N == 2 {
		q = h
		u = e
		v = c9
		goto b
	}
	a3 = base.B2i32(f == 0)
	if f == 0 {
		as = h
		at = e
		au = a3
		goto c
	}
	s = a3
	goto L
M:
	aj = 0
	db = m.G1
	if db == 2 {
		goto aB
	}
	ak = f
	P = e
	a4 = aj
	a5 = aj
aC:
	dk = m.G1
	if dk == 2 {
		goto aD
	}
	a6 = aj
aE:
	dr = m.G1
	if dr == 0 {
		goto aF
	}
	am = a4
	Q = a5
aG:
	dt = m.G1
	a7 = 0
	if base.B2i32(dt == a7)|base.B2i32(a6 == a7) != 0 {
		goto aH
	}
	a8 = P
aI:
	dw = m.G1
	if dw == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dH = m.G1
	if dH == 1 {
		w = h
		x = e
		y = s
		z = 3
		goto a
	}
	S = ba
	goto N
aB:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 16
	df = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(O)))
	dh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	di = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ak = dg
	P = dh
	a4 = dj
	a5 = di
	goto aC
aK:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ak
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = am
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	ba = 0
	goto h
aD:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	a6 = dq
	goto aE
aF:
	ds = m.G0
	al = ds - 16
	m.G0 = al
	am = al + 12
	Q = al
	goto aG
aH:
	m.StepsLeft = b - 1
	du = Fn6020(m, ak, P, am)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aK
	}
	a8 = du
	goto aI
aJ:
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	m.G0 = Q + 16
	if a8 != 0 {
		goto aL
	}
	a9 = 2
aM:
	ba = a9
	goto h
aL:
	a9 = dx
	goto aM
O:
	bb = base.B2i32(S != 2)
	if S != 2 {
		q = h
		u = bb
		v = s
		goto b
	}
	as = h
	at = bb
	au = s
	goto c
Q:
	be = 256
	bf = base.B2i32(f == 0)
	if f == 0 {
		q = be
		u = t
		v = bf
		goto b
	}
	T = be
	an = bf
	goto R
S:
	ao = 0
	dL = m.G1
	if dL == 2 {
		goto aN
	}
	ap = f
	V = t
	bg = ao
	bh = ao
aO:
	dU = m.G1
	if dU == 2 {
		goto aP
	}
	bi = ao
aQ:
	d1 = m.G1
	if d1 == 0 {
		goto aR
	}
	ar = bg
	W = bh
aS:
	d3 = m.G1
	bj = 0
	if base.B2i32(d3 == bj)|base.B2i32(bi == bj) != 0 {
		goto aT
	}
	bk = V
aU:
	d6 = m.G1
	if d6 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eh = m.G1
	if eh == 1 {
		w = T
		x = t
		y = an
		z = 4
		goto a
	}
	Y = bm
	goto T
aN:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 16
	dP = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(U)))
	dR = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ap = dQ
	V = dR
	bg = dT
	bh = dS
	goto aO
aW:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ap
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ar
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 16
	bm = 0
	goto i
aP:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bi = d0
	goto aQ
aR:
	d2 = m.G0
	aq = d2 - 16
	m.G0 = aq
	ar = aq + 12
	W = aq
	goto aS
aT:
	m.StepsLeft = b - 1
	d4 = Fn6020(m, ap, V, ar)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto aW
	}
	bk = d4
	goto aU
aV:
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	m.G0 = W + 16
	if bk != 0 {
		goto aX
	}
	bl = 2
aY:
	bm = bl
	goto i
aX:
	bl = d7
	goto aY
U:
	ej = base.B2i32(Y != 2)
	if Y != 2 {
		av = T
		aw = i
		goto d
	}
	bn = ej
	goto V
W:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ab+q))))
	bp = base.B2i32(bo == 0)
	if bo == 0 {
		av = bp
		aw = i
		goto d
	}
	bq = bp
	goto X
Y:
	em = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Z = i + em
	br = base.B2i32(uint32(Z) < uint32(n))
	if uint32(Z) < uint32(n) {
		aG = br
		ad = at
		i = Z
		j = au
		goto r
	}
	bs = br
	bt = Z
	goto Z
aa:
	bu = av
	goto ab
ac:
	m.G0 = r + 16
	m.StepsLeft = b
	return ax
}
func Fn9937(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, be, bf, bg, bh, bi, f, bj, bk, bl, bm, bn, bo, bp, j, k int32
	var n, ai, aj, D, p, bq, br, bs, bt, bu, bv, bw, q, bx, ak, al int32
	var g, c, by, am, bz, bA, bB, bC, bD, bE, bF, an, bG, bH, E, bI int32
	var F, bJ, G, bK, ao, H, ap, bL, bM, I, r, J, bN, bO, aq, ar int32
	var bP, bQ, bR, bS, bT, bU, bV, K, bW, d, bX, bY, as, at, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, s, b7, b8, b9, ca, cb, cc, cd, ce, au int32
	var av, cf, cg, aw, ch, ci, cj, ck, cl, cm, ax, cn, co, cp, cq, cr int32
	var ay, az, cs, e, ct, t, aA, L, cu, N, aB, O, aC, cv, u, cw int32
	var P, cx, cy, aD, cz, aE, v, cA, aF, aG, Q, aH, aI, cB, cC, aJ int32
	var aK, aL, aM, cD, aN, aO, aP, o, cE, aQ, aR, aS, w, aT, x, l int32
	var R, aU, y, cF, aV, aW, cG, aX, aY, cH, aZ, cI, S, T, a0, a1 int32
	var U, V, a2, a3, z, cJ, a4, a5, a6, a7, a8, A, W, X, B, cK int32
	var cL, cM, cN, cO, cP, Y, cQ, cR, cS, C, Z, aa, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, a9, ba, c1, c2, bb, c3, c4, c5, c6, c7, c8, c9 int32
	var ab, da, db, dc, bc, dd, bd, de, ac, ad, ae, af, ag, ah, df, dg int32
	var dh, di, dj, dk, h, dl, dm, dn int32
	i = 0
	be = m.G1
	if be == 2 {
		goto h
	}
	j = l0
	k = l1
	n = i
	ai = i
	aj = i
	D = i
	p = i
i:
	bq = m.G1
	if bq == 2 {
		goto j
	}
	q = i
k:
	bx = m.G1
	if bx == 0 {
		goto l
	}
	g = ai
	c = aj
m:
	by = m.G1
	am = 0
	if base.B2i32(by == am)|base.B2i32(q == am) != 0 {
		goto n
	}
	d = D
o:
	bX = m.G1
	bY = m.G1
	if bY != 0 {
		goto p
	}
	as = base.B2i32(d < 17)
q:
	if as != 0 {
		goto r
	}
	at = 1
s:
	if at != 0 {
		goto t
	}
	v = n
u:
	cA = m.G1
	if cA == 0 {
		goto v
	}
	Q = v
	aH = g
	aI = p
w:
	cB = m.G1
	if cB != 0 {
		goto x
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	aJ = cC
y:
	aK = Q
	aL = aH
	aM = aJ
z:
	cD = m.G1
	if cD == 0 {
		goto A
	}
B:
	aN = k
	aO = aK
	aP = aL
	o = aM
C:
	cE = m.G1
	if cE == 0 {
		goto D
	}
	a6 = aN
	a7 = aO
	a8 = aP
E:
	A = a6
	W = a7
	X = a8
	B = o
d:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(q == 2) != 0 {
		goto F
	}
	bd = A
G:
	de = m.G1
	if de == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 28
	bi = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = bj
	k = bp
	n = bk
	ai = bl
	aj = bm
	D = bn
	p = bo
	goto i
b:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ah
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ag
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 28
	m.StepsLeft = b
	return 0
j:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	q = bw
	goto k
l:
	ak = m.G0
	al = ak - 80
	m.G0 = al
	g = ak
	c = al
	goto m
n:
	bz = m.G1
	if bz == 2 {
		goto I
	}
	an = 0
J:
	bG = m.G1
	if bG == 0 {
		goto K
	}
L:
	bO = m.G1
	aq = 0
	if base.B2i32(bO == aq)|base.B2i32(an == aq) != 0 {
		goto M
	}
N:
	bQ = m.G1
	if bQ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		ac = k
		ad = n
		ae = g
		af = D
		ag = p
		ah = 0
		goto b
	}
	d = K
	goto o
P:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ar
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	K = 0
	goto c
I:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	an = bF
	goto J
K:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(j+94))))
	if bH&32 == 0 {
		goto Q
	}
	G = j
R:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if bK&1 != 0 {
		goto S
	}
	ao = 96
T:
	H = *(*int32)(unsafe.Add(a, uint32(ao+G)))
	if H == 2 {
		goto a
	}
	ap = H + 20
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	if bL&1 == 0 {
		goto U
	}
	I = ap
V:
	if I == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(I)))
	if r == 0 {
		goto a
	}
	if r&3 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if J&31 != 7 {
		goto a
	}
	if J&8192 != 0 {
		goto W
	}
	bN = *(*int32)(unsafe.Add(a, uint32(r+12)))
	K = bN
	goto c
a:
	goto L
Q:
	E = j
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	if bI&8223 != 8194 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn7625(m, E)
	a = m.M
	b = m.StepsLeft
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(F+94))))
	if bJ&32 == 0 {
		E = F
		goto X
	}
	G = F
	goto R
S:
	ao = 104
	goto T
U:
	bM = *(*int32)(unsafe.Add(a, uint32(ap)))
	I = bM
	goto V
W:
	K = int32(uint32(J)>>15) & 127
	goto c
M:
	ar = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25194482, ar)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto P
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	as = g
	goto q
r:
	at = bX
	goto s
t:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(q == 1) != 0 {
		goto Y
	}
	e = n
Z:
	ct = m.G1
	if ct == 0 {
		goto aa
	}
	v = e
	goto u
Y:
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	s = d
ac:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	au = 0
ae:
	if base.B2i32(b7 == 0)|base.B2i32(au == 0) != 0 {
		goto af
	}
	aw = s
ag:
	ch = m.G1
	if ch == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = 1
	cs = m.G1
	if cs == az {
		ac = k
		ad = n
		ae = g
		af = d
		ag = p
		ah = az
		goto b
	}
	e = ay
	goto Z
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	s = b6
	goto ac
ai:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = av
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + ax
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = s
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + ax
	ay = 0
	goto e
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	au = ce
	goto ae
af:
	av = 0
	m.StepsLeft = b - 1
	cf = Fn4011(m, av, s)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto ai
	}
	aw = cf
	goto ag
ah:
	ay = aw
	goto e
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = t & 2048
	if aA != 0 {
		goto aj
	}
	L = 0
	cu = m.G0
	N = cu - 16
	m.G0 = N
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	if aB == L {
		goto ak
	}
	u = aB
al:
	if u != 0 {
		goto am
	}
an:
	P = u
f:
	m.StepsLeft = b - 1
	cx = Fn5629(m, P)
	a = m.M
	b = m.StepsLeft
	aD = cx
ao:
	m.StepsLeft = b - 1
	Fn5754(m, aD, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + 16
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = cz
ap:
	if aE&8192 == 0 {
		Q = e
		aH = t
		aI = aA
		goto w
	}
	aK = e
	aL = t
	aM = e + 12
	goto z
aj:
	aE = t
	goto ap
aq:
	cy = *(*int32)(unsafe.Add(a, uint32(u+328)))
	aD = cy
	goto ao
ak:
	m.StepsLeft = b - 1
	O = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = O
	if O == 0 {
		P = L
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O+28)))
	if aC == 0 {
		P = L
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	u = cv
	goto al
am:
	cw = *(*int32)(unsafe.Add(a, _consts[55]))
	if cw == 0 {
		goto aq
	}
	goto an
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	aF = c + 16
	aG = base.B2i32(0 < d)
	if 0 < d {
		aN = aG
		aO = v
		aP = g
		o = aF
		goto C
	}
	A = aG
	W = v
	X = g
	B = aF
	goto d
x:
	aJ = aI
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	goto B
D:
	aQ = 3
	aR = d & aQ
	aS = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aQ) <= uint32(d-1) {
		goto ar
	}
	a0 = w
	a1 = aS
as:
	U = a0
	V = o + a1<<2
	a2 = aR
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 4
	z = U + a3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = cJ
	a4 = V + a3
	a5 = a2 - 1
	if a5 != 0 {
		U = z
		V = a4
		a2 = a5
		goto at
	}
	a6 = z
	a7 = a4
	a8 = z
	goto E
ar:
	aT = aS
	x = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = w + x
	R = 4
	aU = l + R
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aU
	y = x + o
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	aV = 8
	aW = l + aV
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	cG = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(y+R))) = cG
	aX = 12
	aY = l + aX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	cH = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(y+aV))) = cH
	aZ = 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + aZ
	cI = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(y+aX))) = cI
	S = x + aZ
	T = aT + R
	if d&-4 != T {
		aT = T
		x = S
		goto au
	}
	if aR == 0 {
		A = w
		W = l
		X = S
		B = o
		goto d
	}
	a0 = w + S
	a1 = T
	goto as
F:
	cL = m.G1
	if cL == 2 {
		goto av
	}
	C = d
	Z = B
	aa = j
aw:
	cT = m.G1
	cU = m.G1
	if cU == 2 {
		goto ax
	}
	a9 = 0
ay:
	if base.B2i32(cT == 0)|base.B2i32(a9 == 0) != 0 {
		goto az
	}
	bb = C
aA:
	c3 = m.G1
	if c3 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dd = m.G1
	if dd == 1 {
		ac = A
		ad = W
		ae = X
		af = d
		ag = B
		ah = 2
		goto b
	}
	bd = bc
	goto G
av:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 12
	cP = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	cR = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	C = cQ
	Z = cR
	aa = cS
	goto aw
aC:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = ba
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = C
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aa
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	bc = 0
	goto g
ax:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a9 = c0
	goto ay
az:
	ba = 0
	m.StepsLeft = b - 1
	c1 = Fn7659(m, C, Z, aa, ba)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto aC
	}
	bb = c1
	goto aA
aB:
	bc = bb
	goto g
H:
	m.G0 = c + 80
	m.StepsLeft = b
	return bd
}
func Fn9940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, aT, aU, aV, aW, aX, w, aY, aZ, a0, a1, e, f, g, O, a2 int32
	var a3, a4, a5, a6, a7, a8, h, a9, ai, d, aj, ba, bb, bc, ak, bd int32
	var be, P, bf, q, bg, al, am, x, bh, an, r, ao, bi, y, bj, bk int32
	var bl, ap, bm, aq, c, bn, ar, bo, as, z, A, bp, B, at, au, av int32
	var Q, C, bq, R, br, bs, bt, bu, bv, S, bw, bx, by, s, aw, ax int32
	var bz, bA, bB, bC, bD, bE, bF, ay, bG, az, bH, D, E, bI, aA, T int32
	var bJ, bK, i, bL, U, aB, bM, aC, aD, bN, bO, bP, bQ, bR, bS, V int32
	var bT, bU, bV, aE, bW, F, bX, W, X, bY, G, bZ, aF, aG, b0, Y int32
	var b1, b2, b3, b4, b5, Z, b6, b7, b8, t, aH, aI, b9, ca, cb, cc int32
	var cd, ce, cf, aJ, cg, aK, ch, H, I, ci, aL, aa, cj, ck, j, cl int32
	var ab, aM, cm, aN, aO, cn, co, cp, cq, cr, cs, ac, ct, cu, cv, aP int32
	var cw, aQ, aR, ad, cx, ae, af, ag, cy, k, J, u, cz, v, cA, cB int32
	var cC, K, cD, cE, cF, cG, aS, cH, L, cI, l, n, o, p, cJ, cK int32
	var cL, cM, cN, cO, N, cP, cQ, cR int32
	ah = 0
	aT = m.G1
	if aT == 2 {
		goto h
	}
	e = l0
	f = l1
	g = l2
	O = ah
i:
	a2 = m.G1
	if a2 == 2 {
		goto j
	}
	h = ah
k:
	a9 = m.G1
	if a9 != 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	d = ai
	aj = base.B2i32(ai&255 == 14)
m:
	ba = m.G1
	if aj|ba == 0 {
		goto n
	}
o:
	bc = m.G1
	ak = 0
	if base.B2i32(bc == ak)|base.B2i32(h == ak) != 0 {
		goto p
	}
	P = e
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	q = P
s:
	bg = m.G1
	if bg == 0 {
		goto t
	}
	x = q
d:
	bh = m.G1
	if g != 0 {
		goto u
	}
	an = 1
v:
	if an == 0 {
		k = x
		J = g
		u = d
		goto b
	}
	r = x
	ao = g
w:
	bi = m.G1
	if bi != 0 {
		goto x
	}
	y = base.B2i32(d&1 == 0)
y:
	bj = m.G1
	if y|bj != 0 {
		goto z
	}
	c = d >> 1
A:
	bn = m.G1
	if bn == 0 {
		goto B
	}
	z = r
	A = y
C:
	bp = m.G1
	if bp == 0 {
		goto D
	}
	Q = z
	C = A
E:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	F = Q
G:
	bX = m.G1
	if bX == 0 {
		goto H
	}
	W = F
	X = C
I:
	bY = m.G1
	if bY == 0 {
		goto J
	}
	G = W
K:
	bZ = m.G1
	if bZ|G == 0 {
		goto L
	}
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	aQ = c
N:
	aR = G
	ad = aQ
O:
	cx = m.G1
	if cx == 0 {
		goto P
	}
Q:
	ae = aR
	af = X
	ag = ad
e:
	cy = m.G1
	if cy == 0 {
		goto R
	}
	k = ae
	J = af
	u = ag
b:
	cz = m.G1
	if cz != 0 {
		goto S
	}
	v = -1
T:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
	K = u
V:
	cD = m.G1
	if base.B2i32(cD == 0)&base.B2i32(K == 2) != 0 {
		L = v
		goto c
	}
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
	aS = k
X:
	cH = m.G1
	if cH == 0 {
		goto Y
	}
	L = v
c:
	cI = m.G1
	if cI == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 16
	aX = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = aY
	f = a1
	g = aZ
	O = a0
	goto i
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = p
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(N))) = l
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = o
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 16
	m.StepsLeft = b
	return 0
j:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	h = a8
	goto k
l:
	d = O
	aj = O
	goto m
n:
	if d == 0 {
		x = e
		goto d
	}
	if d&3 != 0 {
		x = e
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if bb&31 != 20 {
		q = e
		goto s
	}
	goto o
p:
	m.StepsLeft = b - 1
	bd = Fn9917(m, e, d)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		l = e
		n = g
		o = d
		p = 0
		goto a
	}
	P = bd
	goto q
r:
	m.StepsLeft = b
	return P
t:
	if g != 0 {
		k = q
		J = g
		u = d
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = base.B2i32(al&31 != 5)
	if al&31 != 5 {
		r = q
		ao = am
		goto w
	}
	k = q
	J = am
	u = d
	goto b
u:
	an = bh
	goto v
x:
	y = ao
	goto y
z:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 1) != 0 {
		goto aa
	}
	aq = d
ab:
	c = aq
	goto A
aa:
	m.StepsLeft = b - 1
	bl = Fn7454(m, d)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bm = m.G1
	if bm == ap {
		l = r
		n = y
		o = d
		p = ap
		goto a
	}
	aq = bl
	goto ab
B:
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if ar&1040384 != 0 {
		goto ac
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r+16)))
	as = bo
ad:
	z = as
	A = base.B2i32(0 <= c)
	goto C
ac:
	as = int32(uint32(ar)>>13) & 127
	goto ad
D:
	if A != 0 {
		W = z
		X = A
		goto I
	}
	B = z + c
	if 0 <= B {
		L = B
		goto c
	}
	at = base.B2i32(uint32(c) < 3221225472)
	if at != 0 {
		Q = at
		C = B
		goto E
	}
	au = 1
	av = c<<(uint(au)%32) | au
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	ae = av
	af = B
	ag = c
	goto e
F:
	R = 0
	br = m.G1
	if br == 2 {
		goto ae
	}
	s = c
	aw = R
	ax = R
af:
	bz = m.G1
	if bz == 2 {
		goto ag
	}
	ay = R
ah:
	bG = m.G1
	if bG == 0 {
		goto ai
	}
	D = aw
	E = ax
aj:
	bI = m.G1
	aA = 0
	if base.B2i32(bI == aA)|base.B2i32(ay == aA) != 0 {
		goto ak
	}
	i = D
al:
	bL = m.G1
	if bL == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bW = m.G1
	if bW == 1 {
		l = Q
		n = C
		o = c
		p = 2
		goto a
	}
	F = aE
	goto G
ae:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	bx = *(*int32)(unsafe.Add(a, uint32(S)+4))
	by = *(*int32)(unsafe.Add(a, uint32(S)+8))
	s = bw
	aw = bx
	ax = by
	goto af
an:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(V))) = s
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = E
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 12
	aE = 0
	goto f
ag:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ay = bF
	goto ah
ai:
	az = s >> 31
	bH = *(*int32)(unsafe.Add(a, _consts[12]))
	D = bH
	E = az ^ s - az
	goto aj
ak:
	T = 1
	m.StepsLeft = b - 1
	bJ = Fn4221(m, D, T, T)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == T {
		goto an
	}
	i = bJ
	goto al
am:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U&16384 != 0 {
		goto ao
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = E
	aC = U
	aD = 1
ap:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aD
	if s < 0 {
		goto aq
	}
ar:
	aE = i
	goto f
ao:
	aB = U&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	aC = aB
	aD = E
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(i))) = aC & -8193
	goto ar
H:
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	ae = F
	af = C
	ag = c
	goto e
J:
	if !(c < W) {
		G = base.B2i32(1073741823 < uint32(c))
		goto K
	}
	m.StepsLeft = b
	return c
L:
	aF = 1
	aG = c << (uint(aF) % 32)
	aR = aG
	ad = aG | aF
	goto O
M:
	Y = 0
	b1 = m.G1
	if b1 == 2 {
		goto as
	}
	t = c
	aH = Y
	aI = Y
at:
	b9 = m.G1
	if b9 == 2 {
		goto au
	}
	aJ = Y
av:
	cg = m.G1
	if cg == 0 {
		goto aw
	}
	H = aH
	I = aI
ax:
	ci = m.G1
	aL = 0
	if base.B2i32(ci == aL)|base.B2i32(aJ == aL) != 0 {
		goto ay
	}
	j = H
az:
	cl = m.G1
	if cl == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cw = m.G1
	if cw == 1 {
		l = G
		n = X
		o = c
		p = 3
		goto a
	}
	aQ = aP
	goto N
as:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 12
	b5 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	t = b6
	aH = b7
	aI = b8
	goto at
aB:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = t
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = I
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 12
	aP = 0
	goto g
au:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aJ = cf
	goto av
aw:
	aK = t >> 31
	ch = *(*int32)(unsafe.Add(a, _consts[12]))
	H = ch
	I = aK ^ t - aK
	goto ax
ay:
	aa = 1
	m.StepsLeft = b - 1
	cj = Fn4221(m, H, aa, aa)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == aa {
		goto aB
	}
	j = cj
	goto az
aA:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab&16384 != 0 {
		goto aC
	}
	cm = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = I
	aN = ab
	aO = 1
aD:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = aO
	if t < 0 {
		goto aE
	}
aF:
	aP = j
	goto g
aC:
	aM = ab&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	aN = aM
	aO = I
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(j))) = aN & -8193
	goto aF
P:
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	goto Q
R:
	L = -1
	goto c
S:
	v = J
	goto T
U:
	m.StepsLeft = b - 1
	cB = Fn10022(m, f)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		l = k
		n = v
		o = u
		p = 4
		goto a
	}
	K = cB
	goto V
W:
	m.StepsLeft = b - 1
	cF = Fn9917(m, k, K)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		l = k
		n = v
		o = K
		p = 5
		goto a
	}
	aS = cF
	goto X
Y:
	m.StepsLeft = b
	return aS
Z:
	m.StepsLeft = b
	return L
}
func Fn10309(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, cn, co, cp, cq, cr, s, cs, ct, cu, cv, cw, cx, d, a8, av int32
	var a9, aw, J, cy, cz, cA, cB, cC, cD, cE, g, cF, cG, ba, bb, z int32
	var K, cH, bc, ax, cI, bd, be, A, c, cJ, bf, L, cK, cL, cM, cN int32
	var cO, N, cP, cQ, cR, cS, O, bg, bh, bi, cT, cU, cV, cW, cX, cY int32
	var cZ, ay, c0, c1, az, P, Q, aA, c2, bj, c3, c4, R, c5, c6, bk int32
	var bl, c7, c8, bm, c9, bn, bo, da, bp, bq, db, dc, dd, de, df, dg int32
	var S, dh, di, dj, br, dk, B, dl, T, dm, U, dn, do, dp, dq, dr int32
	var V, ds, dt, du, dv, h, t, C, bs, dw, dx, dy, dz, dA, dB, dC int32
	var aB, dD, u, dE, dF, bt, bu, bv, W, X, dG, aC, bw, dH, bx, dI int32
	var dJ, dK, by, dL, bz, Y, Z, dM, dN, aD, dO, bA, dP, dQ, bB, bC int32
	var bD, bE, dR, dS, dT, dU, dV, dW, aa, dX, dY, dZ, bF, bG, d0, e int32
	var d1, aE, bH, ab, ac, i, aF, d2, ad, d3, d4, d5, d6, d7, D, d8 int32
	var d9, ea, eb, ec, aG, ae, bI, aH, bJ, ed, ee, ef, eg, eh, ei, ej int32
	var aI, ek, bK, aJ, aK, aL, el, bL, em, en, v, eo, bM, ep, eq, bN int32
	var aM, er, bO, es, et, bP, bQ, bR, eu, ev, ew, ex, ey, ez, E, eA int32
	var eB, eC, bS, eD, f, eE, bT, af, w, eF, ag, eG, bU, eH, eI, eJ int32
	var eK, eL, ah, eM, eN, eO, eP, aN, aO, F, bV, eQ, eR, eS, eT, eU int32
	var eV, eW, bW, eX, eY, aP, aQ, eZ, bX, e0, e1, bY, e2, e3, e4, e5 int32
	var e6, e7, e8, ai, e9, fa, fb, bZ, fc, b0, b1, fd, fe, G, ff, fg int32
	var aj, fh, aR, fi, fj, fk, fl, fm, aS, fn, fo, fp, ak, b2, aT, fq int32
	var fr, fs, ft, fu, fv, fw, al, fx, fy, b3, x, fz, b4, b5, fA, fB int32
	var H, fC, fD, fE, b6, I, am, b7, fF, fG, fH, b8, fI, b9, aU, fJ int32
	var an, fK, ca, fL, fM, cb, cc, fN, aV, aW, aX, fO, fP, fQ, fR, fS int32
	var fT, aY, fU, fV, fW, cd, fX, j, fY, fZ, f0, ce, ao, f1, cf, f2 int32
	var f3, f4, f5, f6, ap, f7, f8, f9, ga, aZ, a0, aq, cg, gb, gc, gd int32
	var ge, gf, gg, gh, ch, gi, gj, a1, a2, gk, ci, gl, gm, gn, gp, gq int32
	var gr, gs, gt, gu, ar, gv, gw, gx, gy, a3, gz, gA, cj, gB, gC, gD int32
	var gE, gF, as, gG, gH, gI, gJ, a4, a5, at, ck, gK, gL, gM, gN, gO int32
	var gP, gQ, cl, gR, gS, a6, a7, gT, cm, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, au, g3, g4, g5, g6, g7, k, l, n, o, p, q, g8, g9 int32
	var ha, hb, hc, hd, y, he, hf, hg int32
	var hh int64
	_, _ = gl, gU
	r = 0
	cn = m.G1
	if cn == 2 {
		goto r
	}
	d = l0
	a8 = r
	av = r
	a9 = r
	aw = r
	J = r
s:
	cy = m.G1
	if cy == 2 {
		goto t
	}
	g = r
u:
	cF = m.G1
	if cF == 0 {
		goto v
	}
	A = a8
	c = a9
w:
	cJ = m.G1
	bf = 0
	if base.B2i32(cJ == bf)|base.B2i32(g == bf) != 0 {
		goto x
	}
	B = av
y:
	dl = m.G1
	if dl != 0 {
		goto z
	}
	T = 25294512
A:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	e = A
C:
	d1 = m.G1
	if d1 == 0 {
		goto D
	}
	ac = d
	i = T
	aF = J
E:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	f = ac
G:
	eE = m.G1
	if eE == 0 {
		goto H
	}
	af = B
	w = aF
I:
	eF = m.G1
	if eF == 0 {
		goto J
	}
	ag = af
K:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
	b0 = ag
M:
	b1 = b0
N:
	fd = m.G1
	if fd == 0 {
		goto O
	}
	G = b1
P:
	ff = m.G1
	if ff == 0 {
		goto Q
	}
	aj = e
R:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	j = aj
T:
	fY = m.G1
	if fY == 0 {
		goto U
	}
	ao = j
V:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	a3 = ao
f:
	gz = m.G1
	if gz == 0 {
		goto Y
	}
Z:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
ab:
	g7 = m.G1
	if g7 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 24
	cr = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = cs
	a8 = cx
	av = cu
	a9 = ct
	aw = cv
	J = cw
	goto s
a:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = q
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 24
	m.StepsLeft = b
	return 0
t:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	g = cE
	goto u
v:
	cG = m.G0
	ba = cG + -64
	m.G0 = ba
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	z = d + 4
b:
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if K == 0 {
		goto ad
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if cH&8220 != 0 {
		goto ae
	}
	bd = K
af:
	be = bd
ag:
	A = be
	c = ba
	goto w
g:
	switch d {
	case 0:
		z = 28510708
		goto b
	default:
	case 2:
		goto ah
	case 6:
		goto ai
	}
	if d&1 != 0 {
		goto aj
	}
	bb = 28512220
ak:
	z = bb
	goto b
ai:
	z = 28510704
	goto b
ah:
	z = 28510700
	goto b
aj:
	bb = 28510636
	goto ak
ad:
	be = 0
	goto ag
ae:
	bc = K
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(bc+20)))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if cI&8220 != 0 {
		bc = ax
		goto al
	}
	bd = ax
	goto af
x:
	L = 0
	cK = m.G1
	if cK == 2 {
		goto am
	}
	O = A
	bg = L
	bh = L
	bi = L
an:
	cT = m.G1
	if cT == 2 {
		goto ao
	}
	ay = L
ap:
	c0 = m.G1
	if c0 == 0 {
		goto aq
	}
	P = bg
	Q = bh
	aA = bi
ar:
	c2 = m.G1
	bj = 0
	if base.B2i32(c2 == bj)|base.B2i32(ay == bj) != 0 {
		goto as
	}
	R = O
at:
	c5 = m.G1
	c6 = m.G1
	if c6 != 0 {
		goto au
	}
	bk = base.B2i32(R == 2)
av:
	if bk != 0 {
		goto aw
	}
	bl = 1
ax:
	if bl != 0 {
		goto ay
	}
	bo = P
az:
	da = m.G1
	if da == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dk = m.G1
	if dk == 1 {
		k = d
		l = A
		n = av
		o = aw
		p = J
		q = 0
		goto a
	}
	B = br
	goto y
am:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	cQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = cP
	bg = cR
	bh = cS
	bi = cQ
	goto an
i:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bq
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = P
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 16
	br = 0
	goto h
ao:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	ay = cZ
	goto ap
aq:
	c1 = m.G0
	az = c1 - 16
	m.G0 = az
	P = 2
	Q = az + 15
	aA = az
	goto ar
as:
	m.StepsLeft = b - 1
	c3 = Fn10610(m, O, Q, 4957)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bp = O
		bq = 0
		goto i
	}
	R = c3
	goto at
au:
	bk = Q
	goto av
aw:
	bl = c5
	goto ax
ay:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(ay == 1) != 0 {
		goto aB
	}
	bn = P
aC:
	bo = bn
	goto az
aB:
	m.StepsLeft = b - 1
	c8 = Fn9564(m, R)
	a = m.M
	b = m.StepsLeft
	bm = 1
	c9 = m.G1
	if c9 == bm {
		bp = R
		bq = bm
		goto i
	}
	bn = c8
	goto aC
aA:
	m.G0 = aA + 16
	br = bo
	goto h
z:
	T = aw
	goto A
B:
	U = 0
	dn = m.G1
	if dn == 2 {
		goto aD
	}
	h = d
	t = 27874704
	C = U
	bs = U
aE:
	dw = m.G1
	if dw == 2 {
		goto aF
	}
	aB = U
aG:
	dD = m.G1
	if dD != 0 {
		goto aH
	}
	u = base.B2i32(h == 0)
aI:
	dE = m.G1
	if dE == 0 {
		goto aJ
	}
	bv = U
	W = C
	X = u
aK:
	dG = m.G1
	if dG == 0 {
		goto aL
	}
aM:
	dH = m.G1
	bx = 0
	if base.B2i32(dH == bx)|base.B2i32(aB == bx) != 0 {
		goto aN
	}
aO:
	dJ = m.G1
	if dJ == 0 {
		goto aP
	}
aQ:
	dK = m.G1
	if dK == 0 {
		goto aR
	}
	Y = W
	Z = X
c:
	dM = m.G1
	if dM == 0 {
		goto aS
	}
	aD = t
aT:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aB == 1) != 0 {
		goto aU
	}
aV:
	dQ = m.G1
	if dQ == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bG = 1
	d0 = m.G1
	if d0 == bG {
		k = d
		l = A
		n = B
		o = T
		p = J
		q = bG
		goto a
	}
	e = bF
	goto C
aD:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 16
	dr = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(V)))
	dt = *(*int32)(unsafe.Add(a, uint32(V)+4))
	du = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(V)+12))
	h = ds
	t = dt
	C = dv
	bs = du
	goto aE
k:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bE
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = h
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bC
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	bF = 0
	goto j
aF:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aB = dC
	goto aG
aH:
	u = bs
	goto aI
aJ:
	if u != 0 {
		Y = C
		Z = u
		goto c
	}
	if h&3 != 0 {
		Y = C
		Z = u
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)))
	if dF&31 != 12 {
		Y = C
		Z = u
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bu = bt & -2
	bv = bu
	W = bt
	X = bu
	goto aK
aL:
	aC = bv
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == aC {
		goto aQ
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aC+52)))
	if bw != 0 {
		aC = bw
		goto aX
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5123(m, X, t)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		bB = t
		bC = W
		bD = X
		bE = 0
		goto k
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	by = h + 20
	if W&1 != 0 {
		goto aY
	}
	dL = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = dL
aZ:
	bF = bz
	goto j
aY:
	bz = by
	goto aZ
aS:
	dN = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = dN
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5124(m, h, aD)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dP = m.G1
	if dP == bA {
		bB = aD
		bC = Y
		bD = Z
		bE = bA
		goto k
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e+160))))
	switch aE&3 - 1 {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		ab = T
		goto d
	default:
	}
	if aE&16 != 0 {
		goto a2
	}
	bH = 25227229
a3:
	ab = bH
d:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	ac = c + 48
	i = ab
	aF = aE
	goto E
a0:
	ab = 25223258
	goto d
a1:
	ab = 25215193
	goto d
a2:
	bH = 25249137
	goto a3
F:
	ad = 0
	d3 = m.G1
	if d3 == 2 {
		goto a4
	}
	aG = 25224347
	ae = ac
	bI = ad
	aH = ad
	bJ = ad
a5:
	ed = m.G1
	if ed == 2 {
		goto a6
	}
	aI = ad
a7:
	ek = m.G1
	if ek == 0 {
		goto a8
	}
	aK = bI
	aL = bJ
a9:
	el = m.G1
	bL = 0
	if base.B2i32(el == bL)|base.B2i32(aI == bL) != 0 {
		goto ba
	}
	v = aK
bb:
	eo = m.G1
	if eo == 0 {
		goto bc
	}
	aM = aH
bd:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(aI == 1) != 0 {
		goto be
	}
bf:
	et = m.G1
	if et == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eD = m.G1
	if eD == 1 {
		k = ac
		l = e
		n = B
		o = i
		p = aF
		q = 2
		goto a
	}
	f = bS
	goto G
a4:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 20
	d7 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(D)))
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aG = d8
	ae = ec
	bI = d9
	aH = ea
	bJ = eb
	goto a5
m:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bR
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aG
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aL
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 20
	bS = 0
	goto l
a6:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	aI = ej
	goto a7
a8:
	bK = m.G0
	aJ = bK - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ae
	aK = bK
	aL = aJ
	goto a9
ba:
	m.StepsLeft = b - 1
	em = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bP = aK
		bQ = aH
		bR = 0
		goto m
	}
	v = em
	goto bb
bc:
	bM = v + 16
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if ep&32 != 0 {
		goto bh
	}
	bN = bM
bi:
	aM = bN
	goto bd
bh:
	eq = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = eq
	goto bi
be:
	m.StepsLeft = b - 1
	Fn9413(m, v, aM, aG, ae)
	a = m.M
	b = m.StepsLeft
	bO = 1
	es = m.G1
	if es == bO {
		bP = v
		bQ = aM
		bR = bO
		goto m
	}
	goto bf
bg:
	m.G0 = aL + 16
	bS = v
	goto l
H:
	bT = *(*int32)(unsafe.Add(a, uint32(e+252)))
	af = bT
	w = base.B2i32(bT == 2)
	goto I
J:
	if w != 0 {
		b1 = af
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	ag = c + 32
	goto K
L:
	bU = 0
	eH = m.G1
	if eH == 2 {
		goto bj
	}
	aN = f
	aO = 25385582
	F = ag
	bV = bU
bk:
	eQ = m.G1
	if eQ == 2 {
		goto bl
	}
	bW = bU
bm:
	eX = m.G1
	if eX == 0 {
		goto bn
	}
	aQ = bV
bo:
	eZ = m.G1
	bX = 0
	if base.B2i32(eZ == bX)|base.B2i32(bW == bX) != 0 {
		goto bp
	}
	bY = F
bq:
	e2 = m.G1
	if e2 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fc = m.G1
	if fc == 1 {
		k = f
		l = e
		n = ag
		o = i
		p = w
		q = 3
		goto a
	}
	b0 = bZ
	goto M
bj:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(ah)))
	eN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aN = eM
	aO = eN
	F = eO
	bV = eP
	goto bk
bs:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aN
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aQ
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	bZ = 0
	goto n
bl:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	bW = eW
	goto bm
bn:
	eY = m.G0
	aP = eY - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = F
	aQ = aP
	goto bo
bp:
	m.StepsLeft = b - 1
	e0 = Fn9408(m, aN, aO, F)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto bs
	}
	bY = e0
	goto bq
br:
	m.G0 = aQ + 16
	bZ = bY
	goto n
O:
	fe = *(*int32)(unsafe.Add(a, uint32(e+236)))
	G = base.B2i32(fe != 1)
	goto P
Q:
	if G != 0 {
		a3 = e
		goto f
	}
	fg = *(*int32)(unsafe.Add(a, uint32(e+224)))
	aj = fg
	goto R
S:
	aR = 0
	fi = m.G1
	if fi == 2 {
		goto bt
	}
	ak = aj
	b2 = aR
	aT = aR
bu:
	fq = m.G1
	if fq == 2 {
		goto bv
	}
	al = aR
bw:
	fx = m.G1
	if fx == 0 {
		goto bx
	}
	x = b2
by:
	fz = m.G1
	b4 = 0
	if base.B2i32(fz == b4)|base.B2i32(al == b4) != 0 {
		goto bz
	}
	H = ak
bA:
	fC = m.G1
	if fC == 0 {
		goto bB
	}
	I = H
	am = aT
bC:
	b7 = 1
	fF = m.G1
	if fF|am == 0 {
		aU = I<<(uint(b7)%32) | b7
		goto bD
	}
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(al == 1) != 0 {
		goto bE
	}
	b9 = I
bF:
	aU = b9
bD:
	fJ = m.G1
	if fJ == 0 {
		goto bG
	}
	an = aU
bH:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(al == 2) != 0 {
		goto bI
	}
	cb = an
bJ:
	cc = cb
bK:
	fN = m.G1
	if fN == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fX = m.G1
	if fX == 1 {
		k = f
		l = aj
		n = G
		o = i
		p = w
		q = 4
		goto a
	}
	j = cd
	goto T
bt:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 12
	fm = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(aS)))
	fo = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ak = fn
	b2 = fp
	aT = fo
	goto bu
e:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = aX
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aV
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aW
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 12
	cd = 0
	goto o
bv:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	al = fw
	goto bw
bx:
	fy = m.G0
	b3 = fy - 16
	m.G0 = b3
	x = b3
	goto by
bz:
	b5 = 0
	m.StepsLeft = b - 1
	fA = Fn8114(m, ak, b5)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		aV = ak
		aW = aT
		aX = b5
		goto e
	}
	H = fA
	goto bA
bB:
	if H == 0 {
		cc = 2
		goto bK
	}
	m.StepsLeft = b - 1
	fD = Fn7156(m, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(H+4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(fE+36)))
	I = b6
	am = base.B2i32(b6+1073741824 < 0)
	goto bC
bE:
	m.StepsLeft = b - 1
	fH = Fn4242(m, I)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	fI = m.G1
	if fI == b8 {
		aV = I
		aW = am
		aX = b8
		goto e
	}
	b9 = fH
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aU
	an = x + 8
	goto bH
bI:
	ca = 2
	m.StepsLeft = b - 1
	fL = Fn4016(m, ca, an)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		aV = an
		aW = am
		aX = ca
		goto e
	}
	cb = fL
	goto bJ
bL:
	m.G0 = x + 16
	cd = cc
	goto o
U:
	if j == 2 {
		a3 = j
		goto f
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if fZ&32 != 0 {
		goto bM
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	ce = f0
bN:
	hh = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hh
	ao = c + 16
	goto V
bM:
	ce = j + 12
	goto bN
W:
	cf = 0
	f2 = m.G1
	if f2 == 2 {
		goto bO
	}
	aZ = f
	a0 = 25385656
	aq = ao
	cg = cf
bP:
	gb = m.G1
	if gb == 2 {
		goto bQ
	}
	ch = cf
bR:
	gi = m.G1
	if gi == 0 {
		goto bS
	}
	a2 = cg
bT:
	gk = m.G1
	ci = 0
	if base.B2i32(gk == ci)|base.B2i32(ch == ci) != 0 {
		goto bU
	}
bV:
	gn = m.G1
	if gn == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gy = m.G1
	if gy == 1 {
		k = f
		l = ao
		n = G
		o = i
		p = w
		q = 5
		goto a
	}
	goto X
bO:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 16
	f6 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	f8 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aZ = f7
	a0 = f8
	aq = f9
	cg = ga
	goto bP
bX:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a2
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	goto p
bQ:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	ch = gh
	goto bR
bS:
	gj = m.G0
	a1 = gj - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = aq
	a2 = a1
	goto bT
bU:
	m.StepsLeft = b - 1
	gl = Fn9408(m, aZ, a0, aq)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		goto bX
	}
	goto bV
bW:
	m.G0 = a2 + 16
	goto p
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	goto Z
aa:
	cj = 0
	gB = m.G1
	if gB == 2 {
		goto bY
	}
	a4 = f
	a5 = 25331730
	at = c
	ck = cj
bZ:
	gK = m.G1
	if gK == 2 {
		goto b0
	}
	cl = cj
b1:
	gR = m.G1
	if gR == 0 {
		goto b2
	}
	a7 = ck
b3:
	gT = m.G1
	cm = 0
	if base.B2i32(gT == cm)|base.B2i32(cl == cm) != 0 {
		goto b4
	}
b5:
	gW = m.G1
	if gW == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g6 = m.G1
	if g6 == 1 {
		k = f
		l = a3
		n = G
		o = i
		p = w
		q = 6
		goto a
	}
	goto ab
bY:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 16
	gF = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(as)))
	gH = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(as)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	a4 = gG
	a5 = gH
	at = gI
	ck = gJ
	goto bZ
b7:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = 0
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a4
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a7
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 16
	goto q
b0:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cl = gQ
	goto b1
b2:
	gS = m.G0
	a6 = gS - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = at
	a7 = a6
	goto b3
b4:
	m.StepsLeft = b - 1
	gU = Fn9408(m, a4, a5, at)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto b7
	}
	goto b5
b6:
	m.G0 = a7 + 16
	goto q
ac:
	m.G0 = c - -64
	m.StepsLeft = b
	return f
}
func Fn10332(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a9, ba, bb, bc, bd, l, be, bf, bg, bh, bi, bj, an, x, ao int32
	var ap, aq, ar, bk, bl, bm, bn, bo, bp, bq, e, br, bs, O, as, at int32
	var au, bt, bu, av, bv, P, f, y, Q, R, bw, aw, ax, bx, ay, S int32
	var by, d, T, U, bz, az, n, bA, bB, bC, bD, bE, V, bF, bG, bH int32
	var aA, aB, aC, bI, bJ, bK, bL, bM, bN, bO, aD, bP, bQ, W, D, bR int32
	var bS, aE, aF, aG, z, X, Y, aH, bT, E, bU, bV, aI, Z, bW, aJ int32
	var bX, bY, aK, aa, bZ, b0, b1, b2, b3, b4, b5, ab, b6, b7, b8, aL int32
	var b9, c, ca, cb, cc, g, cd, ce, cf, F, h, cg, aM, ch, ci, G int32
	var cj, aN, H, ck, cl, cm, aO, cn, A, ac, co, ad, cp, cq, cr, cs int32
	var ct, ae, cu, cv, cw, B, aP, aQ, cx, cy, cz, cA, cB, cC, cD, aR int32
	var cE, aS, cF, I, J, cG, aT, af, cH, cI, i, cJ, ag, aU, cK, aV int32
	var aW, cL, cM, cN, cO, cP, cQ, ah, cR, cS, cT, aX, cU, K, cV, cW int32
	var cX, aY, cY, j, aZ, a0, cZ, L, a1, c0, c1, a2, ai, N, aj, c2 int32
	var a3, c3, c4, c5, c6, c7, ak, c8, c9, da, k, o, a4, db, dc, dd int32
	var de, df, dg, dh, a5, di, dj, al, dk, dl, a6, a7, C, dm, dn, a8 int32
	var do, dp, dq, dr, ds, dt, du, dv, am, dw, dx, dy, dz, dA, p, q int32
	var r, s, t, u, dB, dC, dD, dE, dF, dG, v, dH, dI, dJ int32
	w = 0
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	an = l0
	x = l1
	ao = w
	ap = w
	aq = w
	ar = w
i:
	bk = m.G1
	if bk == 2 {
		goto j
	}
	e = w
k:
	br = m.G1
	if br == 0 {
		goto l
	}
	f = an
	y = ao
	Q = ap
	R = aq
m:
	bw = m.G1
	if bw == 0 {
		goto n
	}
	d = f
	T = Q
	U = ar
o:
	bz = m.G1
	az = 0
	if base.B2i32(bz == az)|base.B2i32(e == az) != 0 {
		goto p
	}
	c = T
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	g = U
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	F = x
	h = y
u:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	ci = m.G1
	if ci != 0 {
		goto x
	}
	G = base.B2i32(c+1073741824 < 0)
y:
	cj = m.G1
	if cj == 0 {
		goto z
	}
	H = G
A:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	aO = d
C:
	cn = m.G1
	if cn == 0 {
		goto a
	}
	A = aO
	ac = H
D:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	K = ac
F:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	aY = A
H:
	cY = m.G1
	if cY == 0 {
		goto a
	}
	j = aY
	aZ = K
	a0 = h
I:
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	N = aZ
	aj = a0
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
a:
	dA = m.G1
	if dA == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
h:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 24
	bd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	an = be
	x = bj
	ao = bf
	ap = bg
	aq = bh
	ar = bi
	goto i
b:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = u
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(v))) = p
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = t
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 24
	m.StepsLeft = b
	return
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
	bs = m.G0
	O = bs - 16
	m.G0 = O
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = as
	at = 8
	au = *(*int32)(unsafe.Add(a, uint32(as+at)))
	bt = *(*int32)(unsafe.Add(a, uint32(au+at)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bu+80)))
	if av == 0 {
		goto O
	}
	bv = *(*int32)(unsafe.Add(a, uint32(av+8)))
	P = bv
P:
	f = P
	y = au
	Q = base.B2i32(P == 0)
	R = O
	goto m
O:
	P = 0
	goto P
n:
	if Q != 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aw&31 != 7 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ax != 0 {
		goto a
	}
	if aw&8192 != 0 {
		goto Q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ay = bx
R:
	S = *(*int32)(unsafe.Add(a, uint32(ay)))
	by = base.B2i32(S == 0)
	if S == 0 {
		goto a
	}
	d = S
	T = by
	U = ax
	goto o
Q:
	ay = f + 12
	goto R
p:
	n = 0
	bA = m.G1
	if bA == 2 {
		goto S
	}
	aA = n
	aB = n
	aC = n
T:
	bI = m.G1
	if bI == 2 {
		goto U
	}
	aD = n
V:
	bP = m.G1
	if bP == 0 {
		goto W
	}
	aG = n
	z = aA
	X = aB
	Y = aC
	aH = n
X:
	bT = m.G1
	if bT == 0 {
		goto Y
	}
	Z = X
Z:
	bW = m.G1
	aJ = 0
	if base.B2i32(bW == aJ)|base.B2i32(aD == aJ) != 0 {
		goto aa
	}
	aK = z
ab:
	aa = aK
d:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b9 = m.G1
	if b9 == 1 {
		p = d
		q = x
		r = y
		s = T
		t = U
		u = 0
		goto b
	}
	c = aL
	goto q
S:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	bG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aA = bH
	aB = bF
	aC = bG
	goto T
ad:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = z
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 12
	aL = 0
	goto e
U:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aD = bO
	goto V
W:
	bQ = m.G0
	W = bQ - 16
	m.G0 = W
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = D
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	bS = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aE = bR + bS<<2
	aF = *(*int32)(unsafe.Add(a, uint32(D+8)))
	aG = aE
	z = 0
	X = aF
	Y = W
	aH = base.B2i32(uint32(aE) <= uint32(aF))
	goto X
Y:
	if aH != 0 {
		aa = z
		goto d
	}
	E = X
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(E+16)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if bV&128 == 0 {
		goto af
	}
	aI = E + 28
	if uint32(aI) < uint32(aG) {
		E = aI
		goto ae
	}
	aa = z
	goto d
af:
	Z = E
	goto Z
aa:
	m.StepsLeft = b - 1
	bX = Fn11427(m, Z)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto ad
	}
	aK = bX
	goto ab
ac:
	m.G0 = Y + 16
	aL = aa
	goto e
r:
	cb = *(*int32)(unsafe.Add(a, _consts[48]))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+572))))
	g = base.B2i32(cc&8 == 0)
	goto s
t:
	if g != 0 {
		j = d
		aZ = x
		a0 = y
		goto I
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(x+28)))
	F = cf >> 1
	h = ce
	goto u
v:
	m.StepsLeft = b - 1
	Fn7174(m, h, F, 1024)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ch = m.G1
	if ch == aM {
		p = d
		q = F
		r = h
		s = c
		t = g
		u = aM
		goto b
	}
	goto w
x:
	G = F
	goto y
z:
	if G != 0 {
		A = d
		ac = G
		goto D
	}
	aN = 1
	H = c<<(uint(aN)%32) | aN
	goto A
B:
	m.StepsLeft = b - 1
	cl = Fn4031(m, d, H)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		p = d
		q = H
		r = h
		s = c
		t = g
		u = 2
		goto b
	}
	aO = cl
	goto C
E:
	ad = 0
	cp = m.G1
	if cp == 2 {
		goto ag
	}
	B = c
	aP = ad
	aQ = ad
ah:
	cx = m.G1
	if cx == 2 {
		goto ai
	}
	aR = ad
aj:
	cE = m.G1
	if cE == 0 {
		goto ak
	}
	I = aP
	J = aQ
al:
	cG = m.G1
	aT = 0
	if base.B2i32(cG == aT)|base.B2i32(aR == aT) != 0 {
		goto am
	}
	i = I
an:
	cJ = m.G1
	if cJ == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cU = m.G1
	if cU == 1 {
		p = A
		q = ac
		r = h
		s = c
		t = g
		u = 3
		goto b
	}
	K = aX
	goto F
ag:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(ae)))
	cv = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	B = cu
	aP = cv
	aQ = cw
	goto ah
ap:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = J
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	aX = 0
	goto f
ai:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aR = cD
	goto aj
ak:
	aS = B >> 31
	cF = *(*int32)(unsafe.Add(a, _consts[12]))
	I = cF
	J = aS ^ B - aS
	goto al
am:
	af = 1
	m.StepsLeft = b - 1
	cH = Fn4221(m, I, af, af)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == af {
		goto ap
	}
	i = cH
	goto an
ao:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if ag&16384 != 0 {
		goto aq
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = J
	aV = ag
	aW = 1
ar:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aW
	if B < 0 {
		goto as
	}
at:
	aX = i
	goto f
aq:
	aU = ag&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	aV = aU
	aW = J
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(i))) = aV & -8193
	goto at
G:
	m.StepsLeft = b - 1
	cW = Fn4031(m, A, K)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		p = A
		q = K
		r = h
		s = c
		t = g
		u = 4
		goto b
	}
	aY = cW
	goto H
J:
	L = c - 1
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1&8192 == 0 {
		goto au
	}
	if int32(uint32(a1)>>15)&127 <= L {
		goto a
	}
	a2 = j + 12
av:
	ai = *(*int32)(unsafe.Add(a, uint32(a2+L<<2)))
	if 2147483645 < ai {
		goto a
	}
	if ai&1 == 0 {
		goto a
	}
	N = L
	aj = ai + 2
	goto K
au:
	c0 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if c0 <= L {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	a2 = c1
	goto av
L:
	a3 = 0
	c3 = m.G1
	if c3 == 2 {
		goto aw
	}
	k = j
	o = aj
	a4 = a3
ax:
	db = m.G1
	if db == 2 {
		goto ay
	}
	a5 = a3
az:
	di = m.G1
	if di == 0 {
		goto aA
	}
	a7 = N
	C = a4
aB:
	dm = m.G1
	if dm == 0 {
		goto aC
	}
aD:
	dn = m.G1
	a8 = 0
	if base.B2i32(dn == a8)|base.B2i32(a5 == a8) != 0 {
		goto aE
	}
c:
	dp = m.G1
	if dp == 0 {
		goto aF
	}
g:
	dz = m.G1
	if dz == 1 {
		p = j
		q = N
		r = aj
		s = c
		t = g
		u = 5
		goto b
	}
	goto a
aw:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	da = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	k = c8
	o = c9
	a4 = da
	goto ax
aG:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(am))) = k
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = C
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	goto g
ay:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a5 = dh
	goto az
aA:
	dj = m.G0
	al = dj - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = k
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if dk&32 != 0 {
		goto aH
	}
	dl = *(*int32)(unsafe.Add(a, uint32(k+20)))
	a6 = dl
aI:
	*(*int32)(unsafe.Add(a, uint32(a6+N<<2))) = o
	a7 = base.B2i32(o == 0)
	C = al
	goto aB
aH:
	a6 = k + 12
	goto aI
aC:
	if a7 != 0 {
		goto c
	}
	if o&3 != 0 {
		goto c
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5653(m, k, o)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aG
	}
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = C + 12
	m.G0 = C + 16
	goto g
M:
	m.G0 = R + 16
	goto N
}
func Fn10393(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, by, bz, bA, bB, bC, r, bD, bE, bF, bG, bH, p, s, aH, aI int32
	var W, bI, bJ, bK, bL, bM, bN, bO, d, bP, aJ, aK, X, f, bQ, aL int32
	var aM, bR, bS, bT, bU, bV, bW, bX, l, bY, bZ, b0, b1, b2, b3, b4 int32
	var aN, b5, aO, b6, b7, b8, aP, b9, ca, aQ, aR, cb, cc, cd, ce, cf int32
	var cg, aS, ch, ci, cj, ck, cl, aT, cm, D, cn, e, co, cp, E, cq int32
	var cr, aU, cs, F, ct, cu, t, cv, aV, cw, cx, cy, Y, cz, G, cA int32
	var H, cB, cC, cD, cE, cF, cG, I, cH, cI, cJ, cK, J, Z, aa, ab int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, aW, aX, cT, cU, aY, cV, cW, cX int32
	var cY, cZ, c0, c1, K, c2, c3, c4, aZ, c5, u, c6, c7, v, a0, c8 int32
	var a1, a2, c9, da, db, dc, dd, ac, de, df, dg, L, n, a3, dh, di int32
	var dj, dk, dl, dm, dn, N, do, dp, ad, c, dq, a4, ae, dr, a5, ds int32
	var dt, O, du, dv, dw, P, dx, dy, a6, dz, af, dA, Q, ag, dB, dC int32
	var dD, a7, dE, ah, ai, aj, dF, dG, dH, dI, dJ, dK, ak, dL, dM, dN int32
	var a8, dO, al, dP, a9, dQ, am, w, dR, ba, dS, dT, dU, an, dV, R int32
	var dW, q, dX, bb, dY, dZ, d0, d1, d2, S, d3, d4, d5, d6, T, ao int32
	var ap, aq, d7, d8, d9, ea, eb, ec, ed, ee, bc, bd, ef, eg, be, eh int32
	var ei, ej, ek, el, em, en, U, eo, ep, eq, bf, er, x, es, et, ar int32
	var bg, eu, ev, ew, ex, ey, y, ez, eA, eB, eC, eD, V, as, at, au int32
	var av, eE, eF, eG, eH, eI, eJ, eK, eL, bh, bi, eM, eN, bj, eO, eP int32
	var eQ, eR, eS, eT, eU, z, eV, eW, eX, bk, eY, bl, aw, A, eZ, ax int32
	var e0, e1, e2, e3, e4, ay, e5, e6, e7, g, bm, az, e8, e9, fa, fb int32
	var fc, fd, fe, aA, ff, fg, bn, bo, fh, aB, aC, fi, bp, aD, fj, fk int32
	var o, fl, aE, fm, fn, fo, fp, bq, fq, br, bs, fr, bt, bu, bv, fs int32
	var ft, fu, fv, fw, fx, aF, fy, fz, fA, aG, fB, bw, bx, fC, h, i int32
	var j, k, fD, fE, fF, fG, fH, fI, B, fJ, fK, fL int32
	C = 0
	by = m.G1
	if by == 2 {
		goto o
	}
	p = l0
	s = l1
	aH = C
	aI = C
	W = C
p:
	bI = m.G1
	if bI == 2 {
		goto q
	}
	d = C
r:
	bP = m.G1
	if bP == 0 {
		goto s
	}
	X = aH
	f = aI
t:
	bQ = m.G1
	aL = 0
	if base.B2i32(bQ == aL)|base.B2i32(d == aL) != 0 {
		goto u
	}
	D = X
v:
	cn = m.G1
	if cn != 0 {
		goto w
	}
	e = base.B2i32(D != 2)
x:
	co = m.G1
	if co == 0 {
		goto y
	}
	E = D
z:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
	F = s
B:
	ct = m.G1
	if ct == 0 {
		goto C
	}
	t = E
D:
	cv = m.G1
	if t != 0 {
		goto E
	}
	aV = 1
F:
	if aV != 0 {
		goto G
	}
	G = t
H:
	cA = m.G1
	if cA != 0 {
		goto I
	}
	H = f + 12
J:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
	u = G
L:
	c6 = m.G1
	c7 = m.G1
	if c7 != 0 {
		goto M
	}
	v = base.B2i32(u != 10)
N:
	if v != 0 {
		goto O
	}
	a0 = 1
P:
	if a0 == 0 {
		aw = v
		A = u
		goto e
	}
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
	al = v
R:
	dP = m.G1
	if dP == 0 {
		goto S
	}
	am = al
	w = u
T:
	dR = m.G1
	if w != 0 {
		goto U
	}
	ba = 1
V:
	if ba != 0 {
		goto W
	}
	R = w
X:
	dW = m.G1
	if dW != 0 {
		goto Y
	}
	q = f + 4
Z:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
	x = R
ab:
	es = m.G1
	if base.B2i32(es == 0)&base.B2i32(x != 10) != 0 {
		aw = q
		A = x
		goto e
	}
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(d == 7) != 0 {
		goto ac
	}
	bl = x
ad:
	aw = q
	A = bl
e:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(d == 8) != 0 {
		goto ae
	}
	bw = A
af:
	bx = bw
ag:
	fC = m.G1
	if fC == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	bE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	p = bD
	s = bH
	aH = bE
	aI = bF
	W = bG
	goto p
a:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = k
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = j
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 20
	m.StepsLeft = b
	return 0
q:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	d = bO
	goto r
s:
	aJ = m.G0
	aK = aJ - 16
	m.G0 = aK
	X = aJ
	f = aK
	goto t
u:
	aM = 0
	bR = m.G1
	if bR == 2 {
		goto ai
	}
	l = p
aj:
	bY = m.G1
	if bY == 2 {
		goto ak
	}
	aN = aM
al:
	b5 = m.G1
	if b5 != 0 {
		goto am
	}
	aO = base.B2i32(l == 0)
an:
	b6 = m.G1
	if b6 == 0 {
		goto ao
	}
ap:
	b8 = m.G1
	aP = 0
	if base.B2i32(b8 == aP)|base.B2i32(aN == aP) != 0 {
		goto aq
	}
	aQ = l
ar:
	aR = aQ
as:
	cb = m.G1
	if cb == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cm = m.G1
	if cm == 1 {
		h = s
		i = X
		j = W
		k = 0
		goto a
	}
	D = aT
	goto v
ai:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	l = bX
	goto aj
au:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aS
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = l
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aS
	aT = 0
	goto f
ak:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aN = b4
	goto al
am:
	aO = aM
	goto an
ao:
	if aO != 0 {
		goto g
	}
	if l&3 != 0 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b7&31 == 5 {
		aR = l
		goto as
	}
g:
	goto ap
aq:
	m.StepsLeft = b - 1
	b9 = Fn7672(m, l, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto au
	}
	aQ = b9
	goto ar
at:
	aT = aR
	goto f
w:
	e = W
	goto x
y:
	if e != 0 {
		bx = D
		goto ag
	}
	cp = *(*int32)(unsafe.Add(a, _consts[83]))
	E = cp
	goto z
A:
	m.StepsLeft = b - 1
	cr = Fn10382(m, E, s)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cs = m.G1
	if cs == aU {
		h = s
		i = E
		j = e
		k = aU
		goto a
	}
	F = cr
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	cu = *(*int32)(unsafe.Add(a, _consts[84]))
	t = cu
	goto D
E:
	aV = cv
	goto F
G:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(d == 2) != 0 {
		goto av
	}
	Y = t
aw:
	cz = m.G1
	if cz == 0 {
		goto ax
	}
ay:
	G = Y
	goto H
av:
	m.StepsLeft = b - 1
	cx = Fn9997(m, 25220464, 4)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		h = F
		i = t
		j = e
		k = 2
		goto a
	}
	Y = cx
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[84])) = Y
	goto ay
I:
	H = F
	goto J
K:
	cC = m.G1
	if cC == 2 {
		goto az
	}
	J = p
	Z = G
	aa = 1
	ab = H
aA:
	cL = m.G1
	cM = m.G1
	if cM == 2 {
		goto aB
	}
	aW = 0
aC:
	if base.B2i32(cL == 0)|base.B2i32(aW == 0) != 0 {
		goto aD
	}
	aY = J
aE:
	cV = m.G1
	if cV == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c5 = m.G1
	if c5 == 1 {
		h = H
		i = G
		j = e
		k = 3
		goto a
	}
	u = aZ
	goto L
az:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 16
	cG = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(I)))
	cI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = cH
	Z = cI
	aa = cJ
	ab = cK
	goto aA
aG:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aX
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ab
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 16
	aZ = 0
	goto h
aB:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aW = cS
	goto aC
aD:
	aX = 0
	m.StepsLeft = b - 1
	cT = Fn10900(m, J, Z, aa, ab, 10, aX)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aG
	}
	aY = cT
	goto aE
aF:
	aZ = aY
	goto h
M:
	v = H
	goto N
O:
	a0 = c6
	goto P
Q:
	a1 = 2
	a2 = 0
	c9 = m.G1
	if c9 == a1 {
		goto aH
	}
	L = 25303952
	n = a1
	a3 = a2
aI:
	dh = m.G1
	if dh == 2 {
		goto aJ
	}
	N = a2
aK:
	do = m.G1
	if do == 0 {
		goto aL
	}
	c = a3
aM:
	dq = m.G1
	if dq == 0 {
		goto aN
	}
	ae = L
aO:
	dr = m.G1
	a5 = 0
	if base.B2i32(dr == a5)|base.B2i32(N == a5) != 0 {
		goto aP
	}
aQ:
	dt = m.G1
	if dt == 0 {
		goto aR
	}
	O = ae
i:
	du = m.G1
	if du == 0 {
		goto aS
	}
	P = O
aT:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(N == 1) != 0 {
		goto aU
	}
	af = P
aV:
	dA = m.G1
	if dA == 0 {
		goto aW
	}
	Q = af
	ag = n
aX:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(N == 2) != 0 {
		goto aY
	}
	a7 = Q
aZ:
	dE = m.G1
	if dE == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dO = m.G1
	if dO == 1 {
		h = v
		i = u
		j = e
		k = 4
		goto a
	}
	al = a8
	goto R
aH:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(ac)))
	df = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	L = de
	n = dg
	a3 = df
	goto aI
b:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aj
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ah
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = c
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	a8 = 0
	goto j
aJ:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	N = dn
	goto aK
aL:
	dp = m.G0
	ad = dp - 32
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 1610612736
	c = ad
	goto aM
aN:
	if L != 0 {
		O = L
		goto i
	}
	a4 = 25404709
	if n == 0 {
		O = a4
		goto i
	}
	ae = a4
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5119(m, 25299445, 755, 25209531, 25342892)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		ah = ae
		ai = n
		aj = 0
		goto b
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	dv = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dv
	dw = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(dw)
	P = c + 4
	goto aT
aU:
	m.StepsLeft = b - 1
	dy = Fn9528(m, P)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dz = m.G1
	if dz == a6 {
		ah = P
		ai = n
		aj = a6
		goto b
	}
	af = dy
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	Q = c + 4
	ag = c + 30
	goto aX
aY:
	m.StepsLeft = b - 1
	dC = Fn9502(m, 28512176, Q, ag)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		ah = Q
		ai = ag
		aj = 2
		goto b
	}
	a7 = dC
	goto aZ
a0:
	m.G0 = c + 32
	a8 = a7
	goto j
S:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = al
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a9
	dQ = *(*int32)(unsafe.Add(a, _consts[85]))
	am = a9
	w = dQ
	goto T
U:
	ba = dR
	goto V
W:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(d == 5) != 0 {
		goto a1
	}
	an = w
a2:
	dV = m.G1
	if dV == 0 {
		goto a3
	}
a4:
	R = an
	goto X
a1:
	m.StepsLeft = b - 1
	dT = Fn9997(m, 25267315, 8)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		h = am
		i = w
		j = e
		k = 5
		goto a
	}
	an = dT
	goto a2
a3:
	*(*int32)(unsafe.Add(a, _consts[85])) = an
	goto a4
Y:
	q = am
	goto Z
aa:
	bb = 2
	dY = m.G1
	if dY == bb {
		goto a5
	}
	T = p
	ao = R
	ap = bb
	aq = q
a6:
	d7 = m.G1
	d8 = m.G1
	if d8 == 2 {
		goto a7
	}
	bc = 0
a8:
	if base.B2i32(d7 == 0)|base.B2i32(bc == 0) != 0 {
		goto a9
	}
	be = T
ba:
	eh = m.G1
	if eh == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	er = m.G1
	if er == 1 {
		h = q
		i = R
		j = e
		k = 6
		goto a
	}
	x = bf
	goto ab
a5:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 16
	d2 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(S)))
	d4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = d3
	ao = d4
	ap = d5
	aq = d6
	goto a6
bc:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = bd
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aq
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 16
	bf = 0
	goto k
a7:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bc = ee
	goto a8
a9:
	bd = 0
	m.StepsLeft = b - 1
	ef = Fn10900(m, T, ao, ap, aq, 10, bd)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto bc
	}
	be = ef
	goto ba
bb:
	bf = be
	goto k
ac:
	ar = 0
	bg = 2
	eu = m.G1
	if eu == bg {
		goto bd
	}
	V = p
	as = 3761
	at = ar
	au = ar
	av = bg
be:
	eE = m.G1
	eF = m.G1
	if eF == 2 {
		goto bf
	}
	bh = ar
bg:
	if base.B2i32(eE == 0)|base.B2i32(bh == 0) != 0 {
		goto bh
	}
	bj = V
bi:
	eO = m.G1
	if eO == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eY = m.G1
	if eY == 1 {
		h = q
		i = x
		j = e
		k = 7
		goto a
	}
	bl = bk
	goto ad
bd:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 20
	ey = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(y)))
	eA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	V = ez
	as = eA
	at = eB
	au = eC
	av = eD
	goto be
bk:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bi
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = av
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 20
	bk = 0
	goto l
bf:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	bh = eL
	goto bg
bh:
	bi = 0
	m.StepsLeft = b - 1
	eM = Fn10900(m, V, as, at, au, av, bi)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto bk
	}
	bj = eM
	goto bi
bj:
	bk = bj
	goto l
ae:
	ax = 0
	e0 = m.G1
	if e0 == 2 {
		goto bl
	}
	g = A
	bm = ax
	az = ax
bm:
	e8 = m.G1
	if e8 == 2 {
		goto bn
	}
	aA = ax
bo:
	ff = m.G1
	if ff == 0 {
		goto bp
	}
	aC = bm
bq:
	fi = m.G1
	bp = 0
	if base.B2i32(fi == bp)|base.B2i32(aA == bp) != 0 {
		goto br
	}
	o = aC
bs:
	fl = m.G1
	if fl != 0 {
		goto bt
	}
	aE = base.B2i32(o == 0)
bu:
	fm = m.G1
	if fm == 0 {
		goto bv
	}
bw:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(aA == 1) != 0 {
		goto bx
	}
	br = o
by:
	bs = br
bz:
	fr = m.G1
	if fr == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fB = m.G1
	if fB == 1 {
		h = aw
		i = A
		j = e
		k = 8
		goto a
	}
	bw = aG
	goto af
bl:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 12
	e4 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	e6 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	g = e5
	bm = e7
	az = e6
	goto bm
m:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = bv
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = g
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bu
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 12
	aG = 0
	goto c
bn:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	aA = fe
	goto bo
bp:
	fg = base.B2i32(g == 0)
	if g == 0 {
		aB = fg
		goto d
	}
	bn = g & 3
	if bn != 0 {
		aB = bn
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	fh = base.B2i32(bo&31 != 5)
	if bo&31 != 5 {
		aB = fh
		goto d
	}
	aG = g
	goto c
d:
	aC = aB
	goto bq
br:
	aD = 0
	m.StepsLeft = b - 1
	fj = Fn10885(m, g, 3473, aD, aD)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		bt = aC
		bu = az
		bv = aD
		goto m
	}
	o = fj
	goto bs
bt:
	aE = az
	goto bu
bv:
	if aE != 0 {
		goto n
	}
	if o&3 != 0 {
		goto n
	}
	fn = *(*int32)(unsafe.Add(a, uint32(o)))
	if fn&31 == 5 {
		bs = o
		goto bz
	}
n:
	goto bw
bx:
	m.StepsLeft = b - 1
	fp = Fn7642(m, g)
	a = m.M
	b = m.StepsLeft
	bq = 1
	fq = m.G1
	if fq == bq {
		bt = o
		bu = aE
		bv = bq
		goto m
	}
	br = fp
	goto by
bA:
	aG = bs
	goto c
ah:
	m.G0 = f + 16
	m.StepsLeft = b
	return bx
}
func Fn10506(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aE, aF, aG, aH, aI, c, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var e, q, h, ab, ac, ad, ae, L, N, aS, aT, aU, aV, aW, aX, aY int32
	var k, aZ, af, ag, ah, a0, i, l, n, r, a1, ai, a2, s, o, t int32
	var a3, aj, a4, a5, O, a6, P, u, p, v, a7, a8, ak, a9, g, ba int32
	var bb, al, w, Q, bc, am, an, R, bd, S, ao, x, y, T, U, be int32
	var bf, bg, V, bh, ap, j, aq, z, bi, bj, ar, W, as, bk, bl, bm int32
	var at, au, X, av, aw, bn, ax, bo, bp, bq, br, bs, ay, bt, bu, Y int32
	var az, bv, bw, bx, by, bz, bA, bB, aA, bC, bD, A, bE, Z, aa, bF int32
	var aB, bG, bH, bI, bJ, bK, bL, bM, bN, aC, bO, bP, bQ, bR, bS, B int32
	var C, D, E, F, G, H, bT, bU, bV, bW, bX, bY, d, bZ, b0, b1 int32
	var b2, I, aD, J, K int64
	f = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	e = l0
	q = l1
	h = l2
	ab = f
	ac = f
	ad = f
	ae = f
	L = f
	N = f
	I = 0
d:
	aS = m.G1
	if aS == 2 {
		goto e
	}
	k = f
f:
	aZ = m.G1
	if aZ == 0 {
		goto g
	}
	i = ab
	l = ac
	n = ad
	r = ae
h:
	a1 = m.G1
	if a1 == 0 {
		goto i
	}
	s = r
	o = L
	t = N
j:
	a3 = m.G1
	aj = 0
	if base.B2i32(a3 == aj)|base.B2i32(k == aj) != 0 {
		goto k
	}
	O = i
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
n:
	P = O
	u = s
	p = o
	v = t
o:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	g = n
q:
	ba = m.G1
	if ba == 0 {
		goto r
	}
	w = P
	Q = l
	J = I
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
	x = w
	y = Q
	T = u
	U = p
u:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
	V = T
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	au = x
	X = y
	av = V
	aw = U
y:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
A:
	bS = m.G1
	if bS == 0 {
		goto B
	}
	m.StepsLeft = b
	return
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 44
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
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aJ
	q = aR
	h = aK
	ab = aL
	ac = aM
	ad = aN
	ae = aO
	L = aP
	N = aQ
	I = b2
	goto d
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = H
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = K
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 44
	m.StepsLeft = b
	return
e:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	k = aY
	goto f
g:
	af = e + 60
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = e + 56
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	i = ag
	l = af
	n = ah
	r = base.B2i32(ag != a0)
	goto h
i:
	if r != 0 {
		P = i
		u = r
		p = L
		v = N
		goto o
	}
	ai = e + 48
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	s = ai
	o = i << 1
	t = a2
	goto j
k:
	m.StepsLeft = b - 1
	a4 = Fn5845(m, t, o, 24, i)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		B = i
		C = l
		D = n
		E = s
		F = o
		G = t
		K = I
		H = 0
		goto a
	}
	O = a4
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	goto n
p:
	m.StepsLeft = b - 1
	a8 = Fn5822(m, 4096)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a9 = m.G1
	if a9 == ak {
		B = P
		C = l
		D = n
		E = u
		F = p
		G = v
		K = I
		H = ak
		goto a
	}
	g = a8
	goto q
r:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	al = bb - h
	aD = base.I64_extend_i32_u(al) * 24
	w = base.I32_wrap_i64(int64(uint64(aD) >> 32))
	Q = al
	J = aD
	goto s
t:
	if w != 0 {
		au = w
		X = Q
		av = u
		aw = p
		goto y
	}
	am = h * 24
	an = e + 48
	R = base.I32_wrap_i64(J)
	if R != 0 {
		goto C
	}
	ao = p
D:
	x = an
	y = am
	T = R
	U = ao
	goto u
C:
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	S = bd + am
	base.MemoryCopy(m, S+24, S, R)
	ao = S
	goto D
v:
	m.StepsLeft = b - 1
	bf = Fn10514(m, q)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		B = x
		C = y
		D = g
		E = T
		F = U
		G = v
		K = J
		H = 2
		goto a
	}
	V = bf
	goto w
x:
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	j = ap + y
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	aq = e + 60
	z = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = z + 1
	*(*int32)(unsafe.Add(a, uint32(j+16))) = g + 4096
	*(*int32)(unsafe.Add(a, uint32(j+4))) = g
	*(*int32)(unsafe.Add(a, uint32(j+20))) = 3
	*(*int32)(unsafe.Add(a, uint32(j+12))) = g
	*(*int32)(unsafe.Add(a, uint32(j+8))) = g
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if bj == 0 {
		goto b
	}
	if z < h {
		goto b
	}
	ar = z
	W = ap + z*24
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	bk = *(*int32)(unsafe.Add(a, uint32(as)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if bm == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e+68))) = as
b:
	m.StepsLeft = b
	return
F:
	at = ar - 1
	if h <= at {
		ar = at
		W = W - 24
		goto E
	}
	goto b
z:
	ax = 0
	bo = m.G1
	if bo == 2 {
		goto G
	}
	Y = 24
	az = ax
H:
	bv = m.G1
	if bv == 2 {
		goto I
	}
	aA = ax
J:
	bC = m.G1
	if bC == 0 {
		goto K
	}
	Z = Y
	aa = az
L:
	bF = m.G1
	aB = 0
	if base.B2i32(bF == aB)|base.B2i32(aA == aB) != 0 {
		goto M
	}
N:
	bH = m.G1
	if bH == 0 {
		goto O
	}
P:
	bR = m.G1
	if bR == 1 {
		B = au
		C = X
		D = g
		E = av
		F = aw
		G = v
		K = J
		H = 3
		goto a
	}
	goto A
G:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(ay)))
	bu = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Y = bt
	az = bu
	goto H
Q:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = Z
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aa
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 8
	goto P
I:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aA = bB
	goto J
K:
	bD = m.G0
	A = bD - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = X
	bE = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = bE
	aa = A
	goto L
M:
	m.StepsLeft = b - 1
	Fn5083(m, Z, 25350481, aa)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto Q
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10557(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aA, aB, aC, aD, aE, w, aF, aG, aH, aI, aJ, c, x, Y, y int32
	var Z, aK, aL, aM, aN, aO, aP, aQ, f, aR, aS, aa, h, q, aT, aU int32
	var ab, ac, L, r, d, aV, E, N, O, aW, ad, aX, aY, ae, aZ, af int32
	var a0, F, i, a1, G, a2, a3, a4, a5, a6, P, a7, a8, a9, H, Q int32
	var ag, ba, bb, bc, bd, be, bf, bg, ah, bh, bi, R, bj, ai, aj, bk int32
	var bl, ak, bm, bn, bo, bp, bq, br, bs, S, bt, bu, bv, al, am, bw int32
	var g, bx, by, bz, bA, e, bB, bC, bD, bE, bF, s, z, A, B, bG int32
	var bH, bI, an, T, U, V, bJ, bK, I, bL, bM, bN, C, p, t, u int32
	var bO, bP, bQ, J, bR, bS, bT, bU, bV, bW, bX, bY, W, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, ao, b7, b8, b9, ca, cb, cc, cd, ap, ce, cf int32
	var cg, ch, ci, cj, ck, aq, ar, as, at, cl, au, cm, cn, co, cp, cq int32
	var av, cr, cs, X, K, ct, cu, cv, cw, cx, cy, cz, aw, cA, cB, ax int32
	var cC, ay, cD, cE, cF, cG, cH, cI, cJ, cK, az, cL, cM, cN, cO, cP int32
	var j, k, l, n, o, cQ, cR, cS, cT, cU, cV, D, cW, cX, cY int32
	v = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	c = l0
	x = v
	Y = v
	y = v
	Z = v
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	f = v
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	h = Y
	q = Z
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	L = x
	r = y
	d = q
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	O = L
n:
	aW = m.G1
	ad = 0
	if base.B2i32(aW == ad)|base.B2i32(f == ad) != 0 {
		goto o
	}
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	ae = O
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	i = ae
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	g = r
v:
	bx = m.G1
	if bx == 0 {
		goto w
	}
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	e = c
z:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	s = e
	z = i
	A = g
	B = d
b:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	bI = m.G1
	if bI == 0 {
		goto D
	}
	an = s
	T = z
	U = A
	V = B
E:
	bJ = m.G1
	if bJ == 0 {
		goto F
	}
	I = an
G:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	bN = m.G1
	if bN == 0 {
		goto J
	}
	C = I
	p = T
	t = U
	u = V
c:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 5) != 0 {
		goto K
	}
	J = C
L:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 6) != 0 {
		goto M
	}
N:
	ck = m.G1
	if ck == 0 {
		goto O
	}
	aq = J
	ar = p
	as = t
	at = u
P:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 7) != 0 {
		goto Q
	}
R:
	cP = m.G1
	if cP == 0 {
		goto S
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
	w = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = aF
	x = aJ
	Y = aG
	y = aI
	Z = aH
	goto f
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = o
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = l
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 20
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
	aa = aS - 32
	m.G0 = aa
	h = aa
	q = base.B2i32(c == 0)
	goto j
k:
	if q != 0 {
		s = c
		z = x
		A = y
		B = q
		goto b
	}
	if c&3 != 0 {
		s = c
		z = x
		A = y
		B = q
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 12 {
		s = c
		z = x
		A = y
		B = q
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = ab & -2
	L = ac
	r = ab
	d = ac
	goto l
m:
	E = L
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 27873328 {
		ae = E
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if N != 0 {
		E = N
		goto T
	}
	O = N
	goto n
o:
	m.StepsLeft = b - 1
	Fn5123(m, d, 27873328)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		j = c
		k = O
		l = r
		n = d
		o = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	af = c + 20
	if r&1 == 0 {
		goto U
	}
	F = af
V:
	if F == 0 {
		an = c
		T = F
		U = r
		V = d
		goto E
	}
	i = F
	goto t
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(af)))
	F = a0
	goto V
u:
	G = 0
	a2 = m.G1
	if a2 == 2 {
		goto W
	}
	H = G
	Q = G
	ag = G
X:
	ba = m.G1
	if ba == 2 {
		goto Y
	}
	ah = G
Z:
	bh = m.G1
	if bh == 0 {
		goto aa
	}
	R = ag
ab:
	bj = m.G1
	ai = 0
	if base.B2i32(bj == ai)|base.B2i32(ah == ai) != 0 {
		goto ac
	}
	ak = H
ad:
	bm = m.G1
	if bm == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = 1
	bw = m.G1
	if bw == am {
		j = c
		k = i
		l = r
		n = d
		o = am
		goto a
	}
	g = al
	goto v
W:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	a8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	H = a7
	Q = a8
	ag = a9
	goto X
af:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = aj
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(S))) = H
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	al = 0
	goto d
Y:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ah = bg
	goto Z
aa:
	bi = *(*int32)(unsafe.Add(a, _consts[3]))
	R = bi
	goto ab
ac:
	aj = 0
	m.StepsLeft = b - 1
	bk = Fn9555(m, R, H, Q, aj)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto af
	}
	ak = bk
	goto ad
ae:
	al = ak
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	goto x
y:
	m.StepsLeft = b - 1
	bz = Fn10555(m, 5, h, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		j = c
		k = i
		l = g
		n = d
		o = 2
		goto a
	}
	e = bz
	goto z
A:
	bC = *(*int32)(unsafe.Add(a, _consts[86]))
	if bC == e {
		C = e
		p = i
		t = g
		u = d
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, _consts[87]))
	if bD == e {
		C = e
		p = i
		t = g
		u = d
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, _consts[88]))
	if bE == e {
		C = e
		p = i
		t = g
		u = d
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, _consts[89]))
	if bF != e {
		aq = e
		ar = i
		as = g
		at = d
		goto P
	}
	m.G0 = h + 32
	m.StepsLeft = b
	return g
B:
	m.StepsLeft = b - 1
	Fn5124(m, s, 25172602)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		j = s
		k = z
		l = A
		n = B
		o = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bK = *(*int32)(unsafe.Add(a, _consts[13]))
	I = bK
	goto G
H:
	m.StepsLeft = b - 1
	Fn5083(m, I, 25215444, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		j = I
		k = T
		l = U
		n = V
		o = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	bP = Fn10522(m, p)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		j = C
		k = p
		l = t
		n = u
		o = 5
		goto a
	}
	J = bP
	goto L
M:
	bS = m.G1
	if bS == 2 {
		goto ag
	}
	W = J
ah:
	bZ = m.G1
	b0 = m.G1
	if b0 == 2 {
		goto ai
	}
	ao = 0
aj:
	if base.B2i32(bZ == 0)|base.B2i32(ao == 0) != 0 {
		goto ak
	}
al:
	b8 = m.G1
	if b8 == 0 {
		goto am
	}
an:
	cj = m.G1
	if cj == 1 {
		j = J
		k = p
		l = t
		n = u
		o = 6
		goto a
	}
	goto N
ag:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	W = bY
	goto ah
ao:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + ap
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = W
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + ap
	goto an
ai:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	ao = b6
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5281(m, W, 6, 10)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto ao
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	au = 0
	cm = m.G1
	if cm == 2 {
		goto ap
	}
	X = 25176489
	K = au
aq:
	ct = m.G1
	if ct == 2 {
		goto ar
	}
	aw = au
as:
	cA = m.G1
	if cA == 0 {
		goto at
	}
au:
	cC = m.G1
	ay = 0
	if base.B2i32(cC == ay)|base.B2i32(aw == ay) != 0 {
		goto av
	}
aw:
	cE = m.G1
	if cE == 0 {
		goto ax
	}
ay:
	cO = m.G1
	if cO == 1 {
		j = aq
		k = ar
		l = as
		n = at
		o = 7
		goto a
	}
	goto R
ap:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(av)))
	cs = *(*int32)(unsafe.Add(a, uint32(av)+4))
	X = cr
	K = cs
	goto aq
az:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(az))) = X
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = K
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	goto ay
ar:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aw = cz
	goto as
at:
	cB = m.G0
	ax = cB - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = K
	goto au
av:
	m.StepsLeft = b - 1
	Fn5111(m, X, K)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto az
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10563(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aH, aI, aJ, aK, aL, n, aM, aN, aO, aP, aQ, aR, c, D, ab int32
	var t, u, ac, aS, aT, aU, aV, aW, aX, aY, d, aZ, a0, ad, o, e int32
	var a1, a2, ae, af, v, N, f, a3, E, O, P, a4, ag, a5, a6, w int32
	var a7, ah, a8, F, p, G, a9, Q, ba, bb, bc, bd, be, ai, bf, bg int32
	var H, aj, bh, bi, bj, bk, bl, bm, bn, ak, bo, al, g, am, bp, bq int32
	var br, an, bs, bt, R, bu, ao, bv, bw, bx, by, bz, bA, bB, ap, bC int32
	var bD, bE, aq, ar, bF, as, bG, bH, I, bI, at, bJ, bK, bL, bM, bN int32
	var au, bO, bP, J, av, bQ, S, bR, bS, bT, bU, bV, bW, bX, bY, aw int32
	var bZ, b0, T, b1, ax, b2, b3, U, b4, b5, b6, b7, b8, b9, ay, ca int32
	var cb, cc, az, cd, V, ce, W, aA, cf, cg, aB, ch, ci, x, y, z int32
	var cj, ck, cl, K, cm, cn, q, A, B, C, co, cp, cq, aC, X, Y int32
	var Z, cr, cs, L, ct, cu, cv, aD, aE, aF, aG, cw, cx, aa, cy, cz int32
	var cA, h, i, j, k, l, cB, cC, cD, cE, cF, cG, r, cH, cI, cJ int32
	s = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	c = l0
	D = l1
	ab = s
	t = s
	u = s
	ac = s
h:
	aS = m.G1
	if aS == 2 {
		goto i
	}
	d = s
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	o = ab
	e = ac
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	v = o
	N = t
	f = u
n:
	a3 = m.G1
	if a3 == 0 {
		goto o
	}
	P = N
p:
	a4 = m.G1
	ag = 0
	if base.B2i32(a4 == ag)|base.B2i32(d == ag) != 0 {
		goto q
	}
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
	w = P
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	p = c
	G = v
v:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	as = G
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	I = as
z:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	V = I
B:
	ce = m.G1
	if ce == 0 {
		goto C
	}
	x = V
	y = w
	z = f
D:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	K = p
F:
	cm = m.G1
	if cm == 0 {
		goto G
	}
	q = K
	A = x
	B = y
	C = z
b:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	cq = m.G1
	if cq == 0 {
		goto J
	}
	aC = q
	X = A
	Y = B
	Z = C
K:
	cr = m.G1
	if cr == 0 {
		goto L
	}
	L = aC
M:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
O:
	cv = m.G1
	if cv == 0 {
		goto P
	}
	aD = L
	aE = X
	aF = Y
	aG = Z
Q:
	cw = m.G1
	if cw == 0 {
		goto R
	}
	aa = aD
S:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
U:
	cA = m.G1
	if cA == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 24
	aL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aM
	D = aR
	ab = aN
	t = aO
	u = aP
	ac = aQ
	goto h
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = l
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = e
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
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
	d = aY
	goto j
k:
	a0 = m.G0
	ad = a0 - 16
	m.G0 = ad
	o = base.B2i32(c == 0)
	e = ad
	goto l
m:
	if o != 0 {
		q = c
		A = o
		B = t
		C = u
		goto b
	}
	if c&3 != 0 {
		q = c
		A = o
		B = t
		C = u
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a2&31 != 12 {
		q = c
		A = o
		B = t
		C = u
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+16)))
	af = ae & -2
	v = af
	N = af
	f = ae
	goto n
o:
	E = N
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 27873328 {
		w = E
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if O != 0 {
		E = O
		goto W
	}
	P = O
	goto p
q:
	m.StepsLeft = b - 1
	Fn5123(m, v, 27873328)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		h = c
		i = v
		j = P
		k = f
		l = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ah = c + 20
	if f&1 == 0 {
		goto X
	}
	F = ah
Y:
	if F == 0 {
		aC = F
		X = v
		Y = w
		Z = f
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	p = F
	G = e + 12
	goto v
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	F = a8
	goto Y
w:
	Q = 0
	ba = m.G1
	if ba == 2 {
		goto Z
	}
	H = G
	aj = Q
aa:
	bh = m.G1
	if bh == 2 {
		goto ab
	}
	ak = Q
ac:
	bo = m.G1
	if bo == 0 {
		goto ad
	}
	g = aj
	am = Q
ae:
	bp = m.G1
	if bp == 0 {
		goto af
	}
ag:
	br = m.G1
	an = 0
	if base.B2i32(br == an)|base.B2i32(ak == an) != 0 {
		goto ah
	}
	R = g
ai:
	bu = m.G1
	if bu == 0 {
		goto aj
	}
ak:
	ao = R
al:
	bv = m.G1
	if bv == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = 1
	bF = m.G1
	if bF == ar {
		h = p
		i = G
		j = w
		k = f
		l = ar
		goto a
	}
	as = aq
	goto x
Z:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	H = bf
	aj = bg
	goto aa
an:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = H
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = g
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	aq = 0
	goto c
ab:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ak = bn
	goto ac
ad:
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	g = al
	am = base.B2i32(al == 0)
	goto ae
af:
	if am != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if bq&31 == 5 {
		ao = g
		goto al
	}
d:
	goto ag
ah:
	m.StepsLeft = b - 1
	bs = Fn7669(m, g, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto an
	}
	R = bs
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(H))) = R
	goto ak
am:
	aq = ao
	goto c
y:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = bH
	goto z
A:
	at = 0
	bJ = m.G1
	if bJ == 2 {
		goto ao
	}
	J = I
	av = at
ap:
	bQ = m.G1
	if bQ != 0 {
		goto aq
	}
	S = 0
ar:
	bR = m.G1
	bS = m.G1
	if bS == 2 {
		goto as
	}
	aw = at
at:
	if base.B2i32(bR == 0)|base.B2i32(aw == 0) != 0 {
		goto au
	}
	T = J
av:
	b1 = m.G1
	if b1 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cd = m.G1
	if cd == 1 {
		h = p
		i = I
		j = w
		k = f
		l = 2
		goto a
	}
	V = az
	goto B
ax:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = S
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	az = 0
	goto e
ao:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 8
	bN = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(au)))
	bP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	J = bO
	av = bP
	goto ap
aq:
	S = av
	goto ar
as:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aw = bY
	goto at
au:
	m.StepsLeft = b - 1
	bZ = Fn4608(m, J)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ax
	}
	T = bZ
	goto av
aw:
	if T < 0 {
		U = S
		goto f
	}
	ax = T & 16777215
	b2 = *(*int32)(unsafe.Add(a, _consts[49]))
	if b2 <= ax {
		U = 0
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ax<<4)+uint32(_consts[50])))
	U = b3
f:
	az = U
	goto e
C:
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = W + 16
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if cf&32 != 0 {
		goto ay
	}
	aB = aA
az:
	ch = *(*int32)(unsafe.Add(a, uint32(W+12)))
	ci = *(*int32)(unsafe.Add(a, uint32(V+4)))
	x = ci
	y = ch
	z = aB
	goto D
ay:
	cg = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = cg
	goto az
E:
	m.StepsLeft = b - 1
	ck = Fn10528(m, p, z, y, x)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		h = p
		i = x
		j = y
		k = z
		l = 3
		goto a
	}
	K = ck
	goto F
G:
	cn = base.B2i32(K == -1)
	if K == -1 {
		aD = cn
		aE = x
		aF = y
		aG = z
		goto Q
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return D
H:
	m.StepsLeft = b - 1
	Fn5124(m, q, 25172602)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		h = q
		i = A
		j = B
		k = C
		l = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cs = *(*int32)(unsafe.Add(a, _consts[13]))
	L = cs
	goto M
N:
	m.StepsLeft = b - 1
	Fn5083(m, L, 25215444, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		h = L
		i = X
		j = Y
		k = Z
		l = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cx = *(*int32)(unsafe.Add(a, _consts[90]))
	aa = cx
	goto S
T:
	m.StepsLeft = b - 1
	Fn5083(m, aa, 25291467, 0)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		h = aa
		i = aE
		j = aF
		k = aG
		l = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10664(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bZ, b0, b1, b2, b3, u, b4, b5, b6, b7, b8, b9, r, aj, a1 int32
	var ak, al, v, ca, cb, cc, cd, ce, cf, cg, g, ch, ci, a2, d, cj int32
	var a3, w, ck, cl, cm, cn, co, C, cp, cq, cr, cs, ct, a4, a5, a6 int32
	var am, O, cu, cv, cw, cx, cy, cz, cA, P, cB, cC, a7, cD, cE, D int32
	var Q, R, cF, a8, cG, a9, cH, cI, an, cJ, S, cK, ba, T, cL, cM int32
	var bb, cN, E, cO, bc, bd, ao, ap, cP, cQ, cR, be, cS, bf, cT, aq int32
	var ar, as, at, cU, cV, cW, cX, cY, cZ, F, c0, c1, c2, bg, c3, f int32
	var c4, c5, x, c6, s, c7, c8, c9, da, bh, db, dc, au, dd, bi, de int32
	var av, df, dg, bj, y, dh, di, bk, dj, dk, bl, bm, aw, dl, dm, ax int32
	var dn, U, c, do, dp, ay, az, bn, bo, dq, dr, ds, dt, V, du, bp int32
	var dv, dw, G, dx, dy, W, dz, bq, h, aA, e, dA, dB, dC, dD, dE int32
	var dF, dG, dH, z, dI, dJ, dK, dL, dM, dN, dO, br, dP, X, dQ, bs int32
	var bt, bu, dR, dS, bv, dT, bw, Y, dU, aB, dV, bx, by, dW, dX, dY int32
	var dZ, d0, d1, d2, bz, d3, d4, d5, d6, d7, bA, d8, aC, d9, Z, ea int32
	var aa, eb, ec, ab, ed, ee, ef, H, eg, eh, aD, ei, ej, ac, ek, el int32
	var em, en, eo, I, ep, eq, er, es, et, aE, ad, bB, aF, bC, eu, ev int32
	var ew, ex, ey, ez, eA, aG, eB, bD, aH, aI, aJ, eC, bE, eD, eE, A int32
	var eF, bF, eG, eH, bG, aK, eI, bH, eJ, eK, bI, bJ, bK, eL, eM, eN int32
	var eO, eP, eQ, J, eR, eS, eT, bL, eU, ae, eV, aL, eW, eX, eY, eZ int32
	var e0, aM, e1, e2, e3, aN, bM, aO, e4, e5, e6, e7, e8, e9, fa, af int32
	var fb, fc, K, ag, aP, fd, bN, bO, fe, ff, L, fg, ah, fh, aQ, aR int32
	var fi, bP, fj, fk, t, fl, fm, fn, fo, fp, aS, fq, aT, aU, aV, fr int32
	var fs, ft, fu, fv, fw, aW, fx, fy, fz, bQ, fA, bR, N, fB, fC, fD int32
	var bS, fE, ai, bT, bU, bV, aX, aY, aZ, fF, bW, bX, bY, fG, fH, a0 int32
	var fI, fJ, fK, i, j, k, l, n, o, p, fL, fM, fN, fO, fP, fQ int32
	var B, fR, fS, fT int32
	_ = fC
	q = 0
	bZ = m.G1
	if bZ == 2 {
		goto r
	}
	r = q
	aj = q
	a1 = q
	ak = q
	al = q
	v = q
s:
	ca = m.G1
	if ca == 2 {
		goto t
	}
	g = q
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	d = a1
w:
	cj = m.G1
	a3 = 0
	if base.B2i32(cj == a3)|base.B2i32(g == a3) != 0 {
		goto x
	}
	f = ak
y:
	c4 = m.G1
	if c4 == 0 {
		goto z
	}
	U = aj
	c = al
A:
	do = m.G1
	if do == 0 {
		goto B
	}
	V = U
C:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	dw = m.G1
	if dw != 0 {
		goto F
	}
	G = base.B2i32(c == 2)
G:
	dx = m.G1
	if dx == 0 {
		goto H
	}
	bq = G
	h = v
I:
	aA = r
	e = bq
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	aC = aA
L:
	d9 = m.G1
	if d9 != 0 {
		goto M
	}
	Z = base.B2i32(aC&-3 == 0)
N:
	ea = m.G1
	if ea == 0 {
		goto O
	}
	aa = Z
P:
	eb = m.G1
	if eb == 0 {
		goto Q
	}
	ab = aa
R:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	H = ab
T:
	eg = m.G1
	if eg == 0 {
		goto U
	}
	aD = H
V:
	ei = m.G1
	if ei == 0 {
		goto W
	}
X:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto Y
	}
	ae = aD
Z:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	bR = ae
ab:
	N = bR
g:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
ad:
	bS = N
ae:
	fE = m.G1
	if fE == 0 {
		goto af
	}
	bU = bS
	bV = e
ag:
	aX = bU
	aY = bV
	aZ = h
h:
	fF = m.G1
	if fF == 0 {
		goto ah
	}
	bW = aX
	bX = aY
	bY = aZ
ai:
	fG = m.G1
	if fG == 0 {
		goto aj
	}
	a0 = d
ak:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
am:
	fK = m.G1
	if fK == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 24
	b3 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(u)))
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	r = b4
	aj = b9
	a1 = b5
	ak = b8
	al = b6
	v = b7
	goto s
a:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = p
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = o
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 24
	m.StepsLeft = b
	return 0
t:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	g = cg
	goto u
v:
	ci = m.G0
	a2 = ci - 16
	m.G0 = a2
	d = a2
	goto w
x:
	w = 0
	ck = m.G1
	if ck == 2 {
		goto ao
	}
	a4 = w
	a5 = w
	a6 = w
	am = w
	O = w
ap:
	cu = m.G1
	if cu == 2 {
		goto aq
	}
	P = w
ar:
	cB = m.G1
	if cB == 0 {
		goto as
	}
	D = a4
	Q = a5
	R = a6
at:
	cF = m.G1
	if Q != 0 {
		goto au
	}
	a8 = 1
av:
	if a8 != 0 {
		goto aw
	}
	S = D
ax:
	cK = m.G1
	if cK == 0 {
		goto ay
	}
	T = Q
az:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(P == 1) != 0 {
		goto aA
	}
	E = S
aB:
	cO = m.G1
	if cO == 0 {
		goto aC
	}
	ao = T
	ap = O
aD:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(P == 2) != 0 {
		goto aE
	}
	be = am
aF:
	cS = m.G1
	if cS == 0 {
		goto aG
	}
aH:
	bf = E
aI:
	cT = m.G1
	if cT == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c3 = m.G1
	if c3 == 1 {
		i = r
		j = aj
		k = d
		l = ak
		n = al
		o = v
		p = 0
		goto a
	}
	f = bg
	goto y
ao:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 20
	co = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(C)))
	cq = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a4 = cp
	a5 = ct
	a6 = cq
	am = cs
	O = cr
	goto ap
b:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = at
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aq
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = am
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 20
	bg = 0
	goto i
aq:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	P = cA
	goto ar
as:
	cC = m.G0
	a7 = cC - 16
	m.G0 = a7
	cD = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	cE = Fn5802(m, 24)
	a = m.M
	b = m.StepsLeft
	D = cD
	Q = base.B2i32(cE == 0)
	R = a7
	goto at
au:
	a8 = cF
	goto av
aw:
	cG = m.G1
	a9 = 0
	if base.B2i32(cG == a9)|base.B2i32(P == a9) != 0 {
		goto aK
	}
	an = D
aL:
	cJ = m.G1
	if cJ == 0 {
		bf = an
		goto aI
	}
	S = an
	goto ax
aK:
	m.StepsLeft = b - 1
	cH = Fn5649(m, D, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aq = D
		ar = Q
		as = O
		at = 0
		goto b
	}
	an = cH
	goto aL
ay:
	m.StepsLeft = b - 1
	ba = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ba
	T = ba
	goto az
aA:
	m.StepsLeft = b - 1
	cM = Fn5648(m, T, S, 7, 24)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cN = m.G1
	if cN == bb {
		aq = S
		ar = T
		as = O
		at = bb
		goto b
	}
	E = cM
	goto aB
aC:
	bc = E + 20
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = E + 12
	*(*int64)(unsafe.Add(a, uint32(bd))) = 0
	ao = bc
	ap = bd
	goto aD
aE:
	m.StepsLeft = b - 1
	cQ = Fn5746(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		aq = E
		ar = ao
		as = ap
		at = 2
		goto b
	}
	be = cQ
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = be
	goto aH
aJ:
	m.G0 = R + 16
	bg = bf
	goto i
z:
	c5 = m.G0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c5-16)+12)) = x
	c6 = *(*int32)(unsafe.Add(a, uint32(x+8)))
	s = c6
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c7 != 0 {
		goto aN
	}
aO:
	c9 = *(*int32)(unsafe.Add(a, uint32(s+16)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if da&2147418113 == 1717960705 {
		goto aP
	}
	bh = s + 28
	db = *(*int32)(unsafe.Add(a, uint32(x)))
	dc = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if uint32(bh) < uint32(db+dc<<2) {
		s = bh
		goto aM
	}
c:
	bl = x + 68
aQ:
	bm = 2
	aw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if aw == 0 {
		ax = bm
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dl&126976 != 8192 {
		ax = bm
		goto j
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	ax = dm
j:
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	U = dn
	c = ax
	goto A
k:
	bl = y - 8
	goto aQ
d:
	dh = *(*int32)(unsafe.Add(a, uint32(x - -64)))
	if dh == y {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(y)))
	bk = 5
	if di&bk != bk {
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(y+4)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+1)))
	if dk&1 == 0 {
		goto k
	}
	goto c
aP:
	dg = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	if bj == 0 {
		goto c
	}
	y = bj
	goto d
aR:
	au = *(*int32)(unsafe.Add(a, uint32(s+16)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if dd&2 != 0 {
		y = au
		goto d
	}
	bi = au
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(bi-4)))
	av = de & -4
	df = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if df&2 == 0 {
		bi = av
		goto aS
	}
	y = av
	goto d
aN:
	c8 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if c8 != 0 {
		goto aR
	}
	goto aO
B:
	if U == 0 {
		goto aT
	}
aU:
	dt = *(*int32)(unsafe.Add(a, _consts[91]))
	V = dt
	goto C
aT:
	dp = m.G0
	ay = 16
	az = dp - ay
	m.G0 = az
	m.StepsLeft = b - 1
	bn = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	dq = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	dr = *(*int32)(unsafe.Add(a, uint32(bo+ay)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+32)))
	m.G0 = az + ay
	if base.B2i32(ds == dq) == 0 {
		bW = r
		bX = U
		bY = v
		goto ai
	}
	goto aU
D:
	m.StepsLeft = b - 1
	Fn10043(m, V, 4976, f)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dv = m.G1
	if dv == bp {
		i = r
		j = V
		k = d
		l = f
		n = c
		o = v
		p = bp
		goto a
	}
	goto E
F:
	G = V
	goto G
H:
	if G != 0 {
		aX = r
		aY = G
		aZ = v
		goto h
	}
	if c != 2 {
		goto aV
	}
	W = -1
aW:
	dz = 36
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(dz)
	if W <= 0 {
		aX = r
		aY = G
		aZ = W
		goto h
	}
	bq = 1
	h = W
	goto I
aV:
	dy = *(*int32)(unsafe.Add(a, uint32(c+28)))
	W = dy
	goto aW
K:
	dB = m.G1
	if dB == 2 {
		goto aX
	}
	z = e
aY:
	dI = m.G1
	if dI == 2 {
		goto aZ
	}
	br = 0
a0:
	dP = m.G1
	if dP == 0 {
		goto a1
	}
	aB = z
a2:
	dV = m.G1
	bx = 0
	if base.B2i32(dV == bx)|base.B2i32(br == bx) != 0 {
		goto a3
	}
a4:
	dX = m.G1
	if dX == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d8 = m.G1
	if d8 == 1 {
		i = aA
		j = e
		k = d
		l = f
		n = c
		o = h
		p = 2
		goto a
	}
	aC = bA
	goto L
aX:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	z = dH
	goto aY
a6:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = by
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + bz
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = aB
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + bz
	bA = 0
	goto l
aZ:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	br = dO
	goto a0
a1:
	X = 2
	if c == X {
		Y = X
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if dQ == 0 {
		goto a7
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bs <= z {
		Y = X
		goto e
	}
	if z < 0 {
		goto a8
	}
	bu = z
a9:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dR&32 != 0 {
		goto ba
	}
	bv = c + 36
bb:
	dT = *(*int32)(unsafe.Add(a, uint32(bv+bu<<2)))
	if dT != -1 {
		goto bc
	}
	bw = 0
bd:
	Y = bw
e:
	bA = Y
	goto l
a7:
	dU = *(*int32)(unsafe.Add(a, _consts[13]))
	aB = dU
	goto a2
a8:
	bt = z + bs
	if bt <= 0 {
		Y = X
		goto e
	}
	bu = bt
	goto a9
ba:
	dS = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bv = dS
	goto bb
bc:
	bw = 6
	goto bd
a3:
	by = 0
	m.StepsLeft = b - 1
	Fn5083(m, aB, 25300618, by)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto a6
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Z = aC
	goto N
O:
	if Z != 0 {
		bS = Z
		goto ae
	}
	aa = base.B2i32(9 < e)
	goto P
Q:
	if aa != 0 {
		aD = aa
		goto V
	}
	ec = e + 48
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ec)
	ab = d + 14
	goto R
S:
	m.StepsLeft = b - 1
	ee = Fn9997(m, ab, 2)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		i = ab
		j = e
		k = d
		l = f
		n = c
		o = h
		p = 3
		goto a
	}
	H = ee
	goto T
U:
	if H&1 != 0 {
		N = H<<8 | 14
		goto g
	}
	m.StepsLeft = b - 1
	eh = Fn10005(m, H)
	a = m.M
	b = m.StepsLeft
	N = eh
	goto g
W:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto X
Y:
	ac = 0
	ek = m.G1
	if ek == 2 {
		goto be
	}
	aE = 25295302
	ad = d
	bB = ac
	aF = ac
	bC = ac
bf:
	eu = m.G1
	if eu == 2 {
		goto bg
	}
	aG = ac
bh:
	eB = m.G1
	if eB == 0 {
		goto bi
	}
	aI = bB
	aJ = bC
bj:
	eC = m.G1
	bE = 0
	if base.B2i32(eC == bE)|base.B2i32(aG == bE) != 0 {
		goto bk
	}
	A = aI
bl:
	eF = m.G1
	if eF == 0 {
		goto bm
	}
	aK = aF
bn:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(aG == 1) != 0 {
		goto bo
	}
bp:
	eK = m.G1
	if eK == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eU = m.G1
	if eU == 1 {
		i = aD
		j = e
		k = d
		l = f
		n = c
		o = h
		p = 4
		goto a
	}
	ae = bL
	goto Z
be:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 20
	eo = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(I)))
	eq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	er = *(*int32)(unsafe.Add(a, uint32(I)+12))
	es = *(*int32)(unsafe.Add(a, uint32(I)+16))
	et = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aE = ep
	ad = et
	bB = eq
	aF = er
	bC = es
	goto bf
n:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bK
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aE
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aJ
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 20
	bL = 0
	goto m
bg:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aG = eA
	goto bh
bi:
	bD = m.G0
	aH = bD - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = ad
	aI = bD
	aJ = aH
	goto bj
bk:
	m.StepsLeft = b - 1
	eD = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		bI = aI
		bJ = aF
		bK = 0
		goto n
	}
	A = eD
	goto bl
bm:
	bF = A + 16
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if eG&32 != 0 {
		goto br
	}
	bG = bF
bs:
	aK = bG
	goto bn
br:
	eH = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = eH
	goto bs
bo:
	m.StepsLeft = b - 1
	Fn9413(m, A, aK, aE, ad)
	a = m.M
	b = m.StepsLeft
	bH = 1
	eJ = m.G1
	if eJ == bH {
		bI = A
		bJ = aK
		bK = bH
		goto n
	}
	goto bp
bq:
	m.G0 = aJ + 16
	bL = A
	goto m
aa:
	aL = 0
	eW = m.G1
	if eW == 2 {
		goto bt
	}
	aN = ae
	bM = aL
	aO = aL
bu:
	e4 = m.G1
	if e4 == 2 {
		goto bv
	}
	af = aL
bw:
	fb = m.G1
	if fb == 0 {
		goto bx
	}
	ag = aN
	aP = bM
by:
	fd = m.G1
	bN = 0
	if base.B2i32(fd == bN)|base.B2i32(af == bN) != 0 {
		goto bz
	}
	L = ag
bA:
	fg = m.G1
	if fg != 0 {
		goto bB
	}
	ah = base.B2i32(L&1 == 0)
bC:
	fh = m.G1
	if fh == 0 {
		goto bD
	}
	aR = L
bE:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(af == 1) != 0 {
		goto bF
	}
bG:
	fk = m.G1
	if fk == 0 {
		goto bH
	}
	t = aR
bI:
	fl = m.G1
	if fl == 0 {
		goto bJ
	}
bK:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(af == 2) != 0 {
		goto bL
	}
bM:
	fp = m.G1
	if fp == 0 {
		goto bN
	}
	aS = t
o:
	fq = m.G1
	if fq == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fA = m.G1
	if fA == 1 {
		i = ae
		j = e
		k = d
		l = f
		n = c
		o = h
		p = 5
		goto a
	}
	bR = bQ
	goto ab
bt:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 12
	e0 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = e1
	bM = e3
	aO = e2
	goto bu
f:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = aV
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aT
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aU
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 12
	bQ = 0
	goto p
bv:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	af = fa
	goto bw
bx:
	fc = m.G0
	K = fc - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	ag = K + 8 | 1
	aP = K
	goto by
bz:
	bO = 1
	m.StepsLeft = b - 1
	fe = Fn9502(m, 28477080, ag, bO)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == bO {
		aT = ag
		aU = aO
		aV = 0
		goto f
	}
	L = fe
	goto bA
bB:
	ah = aO
	goto bC
bD:
	if ah != 0 {
		t = L
		goto bI
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(L&-2)))
	if aQ&255 == 14 {
		aS = aQ
		goto o
	}
	aR = aQ
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn5113(m, 25237102, 0)
	a = m.M
	b = m.StepsLeft
	bP = 1
	fj = m.G1
	if fj == bP {
		aT = aR
		aU = ah
		aV = bP
		goto f
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	if t == 0 {
		goto q
	}
	if t&2 != 0 {
		goto q
	}
	fm = *(*int32)(unsafe.Add(a, uint32(t)))
	if fm&31 == 20 {
		aS = t
		goto o
	}
q:
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn5113(m, 25237102, 0)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		aT = t
		aU = ah
		aV = 2
		goto f
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	m.G0 = aP + 16
	bQ = aS
	goto p
ac:
	m.StepsLeft = b - 1
	fC = Fn4031(m, f, N)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		i = N
		j = e
		k = d
		l = f
		n = c
		o = h
		p = 6
		goto a
	}
	goto ad
af:
	ai = e + 1
	bT = base.B2i32(ai <= h)
	if ai <= h {
		aA = bT
		e = ai
		goto J
	}
	bU = bT
	bV = ai
	goto ag
ah:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
aj:
	fH = *(*int32)(unsafe.Add(a, _consts[92]))
	a0 = fH
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5083(m, a0, 25193292, 0)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		i = bW
		j = bX
		k = a0
		l = f
		n = c
		o = bY
		p = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bs, bt, bu, bv, bw, p, bx, by, bz, bA, bB, bC, d, c, q int32
	var az, aA, aB, bD, bE, bF, bG, bH, bI, bJ, g, bK, bL, aC, aD, aE int32
	var C, aF, e, D, bM, af, x, E, bN, aG, r, F, G, H, aH, bO int32
	var aI, aJ, y, aK, aL, aM, bP, aN, aO, aP, ag, aQ, bQ, aR, aS, aT int32
	var aU, bR, h, I, J, bS, bT, K, bU, aV, bV, bW, ah, bX, L, ai int32
	var bY, bZ, aW, b0, aX, N, O, aj, b1, b2, b3, ak, b4, s, al, P int32
	var b5, am, b6, b7, b8, b9, ca, Q, cb, cc, cd, ce, i, z, aY, aZ int32
	var cf, cg, ch, ci, cj, ck, cl, R, cm, cn, a0, an, t, co, a1, a2 int32
	var a3, ao, ap, cp, a4, cq, S, cr, a5, cs, ct, cu, T, U, cv, cw int32
	var a6, cx, aq, cy, cz, cA, cB, ar, as, at, au, cC, cD, cE, cF, cG int32
	var cH, V, cI, cJ, cK, cL, cM, W, cN, cO, cP, av, cQ, f, aw, X int32
	var cR, a7, cS, Y, A, Z, cT, u, aa, ab, ac, a8, cU, a9, ba, B int32
	var bb, bc, bd, cV, be, bf, bg, ax, bh, cW, bi, bj, bk, bl, cX, j int32
	var bm, bn, cY, ay, cZ, c0, c1, bo, ad, c2, c3, c4, bp, ae, c5, k int32
	var l, n, o, c6, c7, c8, c9, da, db, v, dc, dd, de int32
	var bq, br int64
	w = 0
	bs = m.G1
	if bs == 2 {
		goto n
	}
	d = l0
	c = l1
	q = l2
	az = w
	aA = w
	aB = w
o:
	bD = m.G1
	if bD == 2 {
		goto p
	}
	g = w
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	C = az
	aF = w
	e = aA
	D = aB
s:
	bM = m.G1
	if bM == 0 {
		goto t
	}
	x = C
	E = D
u:
	bN = m.G1
	if bN == 0 {
		goto v
	}
	I = x
	J = E
w:
	bS = m.G1
	if bS == 0 {
		goto x
	}
	K = I
y:
	bU = m.G1
	aV = 0
	if base.B2i32(bU == aV)|base.B2i32(g == aV) != 0 {
		goto z
	}
	ah = d
A:
	bX = m.G1
	if bX == 0 {
		ae = ah
		goto e
	}
	L = ah
	ai = K
B:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	aX = ai
D:
	N = L
	O = aX
	aj = J
E:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	ak = N
G:
	b4 = m.G1
	if b4 == 0 {
		ae = ak
		goto e
	}
	s = ak
	al = O
	P = aj
H:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
J:
	cM = m.G1
	if cM != 0 {
		goto K
	}
	W = e + 7
L:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
	av = s
N:
	cQ = m.G1
	if cQ == 0 {
		ae = av
		goto e
	}
	f = av
	aw = W
	X = P
O:
	cR = m.G1
	if cR == 0 {
		goto P
	}
	A = aw
	Z = X
Q:
	cT = m.G1
	if cT == 0 {
		goto R
	}
	ay = A
S:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
	bo = ay
U:
	ad = bo
h:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
	bp = f
W:
	ae = bp
e:
	c5 = m.G1
	if c5 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 24
	bw = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	by = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+20))
	d = bx
	c = by
	q = bz
	az = bA
	aA = bC
	aB = bB
	goto o
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = o
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = e
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 24
	m.StepsLeft = b
	return 0
p:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	g = bJ
	goto q
r:
	bL = m.G0
	aC = bL - 16
	m.G0 = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = aD & 31
	C = aE
	aF = aE - 1
	e = aC
	D = aD
	goto s
t:
	switch aF {
	case 0:
	case 1, 2:
		s = d
		al = C
		P = D
		goto H
	default:
		f = d
		aw = C
		X = D
		goto O
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	x = af
	E = af & 67108864
	goto u
v:
	if E != 0 {
		N = d
		O = x
		aj = E
		goto E
	}
	aG = e + 8
	r = 0
	if 174 < uint32(c) {
		goto Y
	}
	F = c
Z:
	G = *(*int32)(unsafe.Add(a, _consts[93]))
	H = G + x&524287*20
	aH = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if aH == 0 {
		goto i
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	if uint32(bO) < 10 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, _consts[94]))
	aJ = aI + aH<<4 - 16
	if aJ == 0 {
		h = r
		goto b
	}
	y = aJ
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if F != aK {
		goto ab
	}
	bP = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aU = G + bP&524287*20
ac:
	bR = base.I32_div_s(aU-G, int32(20))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bR | x&2146959360
	h = 1
b:
	I = base.B2i32(h == 0)
	J = aG
	goto w
Y:
	F = int32(uint32(c) >> 4)
	goto Z
i:
	aP = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if aP == 524287 {
		h = r
		goto b
	}
	ag = H
	aQ = aP
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if bQ == F {
		aU = ag
		goto ac
	}
	aR = 524287
	aS = G + aQ&aR*20
	aT = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	if aT != aR {
		ag = aS
		aQ = aT
		goto ad
	}
	h = r
	goto b
ae:
	h = r
	goto b
j:
	aO = aI + aN<<4 - 16
	if aO != 0 {
		y = aO
		goto aa
	}
	goto ae
ab:
	if uint32(F) < uint32(aK) {
		goto af
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if aM != 0 {
		aN = aM
		goto j
	}
	h = r
	goto b
af:
	aL = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if aL == 0 {
		h = r
		goto b
	}
	aN = aL
	goto j
x:
	if I != 0 {
		L = d
		ai = I
		goto B
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = bT
	goto y
z:
	m.StepsLeft = b - 1
	bV = Fn10711(m, d, K, c, q)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		k = d
		l = K
		n = J
		o = 0
		goto a
	}
	ah = bV
	goto A
C:
	m.StepsLeft = b - 1
	bZ = Fn9354(m, L, c)
	a = m.M
	b = m.StepsLeft
	aW = 1
	b0 = m.G1
	if b0 == aW {
		k = L
		l = ai
		n = J
		o = aW
		goto a
	}
	aX = bZ
	goto D
F:
	m.StepsLeft = b - 1
	b2 = Fn10711(m, N, O, c, q)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		k = N
		l = O
		n = aj
		o = 2
		goto a
	}
	ak = b2
	goto G
I:
	am = 0
	b6 = m.G1
	if b6 == 2 {
		goto ag
	}
	i = s
	z = c
	aY = am
	aZ = am
ah:
	cf = m.G1
	if cf == 2 {
		goto ai
	}
	R = am
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
	an = aY
	t = aZ
	br = 0
al:
	co = m.G1
	if co == 0 {
		goto am
	}
	ap = an
an:
	cp = m.G1
	a4 = 0
	if base.B2i32(cp == a4)|base.B2i32(R == a4) != 0 {
		goto ao
	}
ap:
	S = ap
f:
	cr = m.G1
	if cr == 0 {
		goto aq
	}
	a5 = S
ar:
	cs = m.G1
	if cs == 0 {
		goto as
	}
	T = z
	U = a5
at:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(R == 1) != 0 {
		goto au
	}
	aq = i
av:
	cy = m.G1
	if cy == 0 {
		goto aw
	}
ax:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(R == 2) != 0 {
		goto ay
	}
az:
	cB = m.G1
	if cB == 0 {
		goto aA
	}
k:
	cL = m.G1
	if cL == 1 {
		k = s
		l = al
		n = P
		o = 3
		goto a
	}
	goto J
ag:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(Q)))
	cc = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i = cb
	z = ce
	aY = cc
	aZ = cd
	goto ah
g:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = au
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ar
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = t
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	goto k
ai:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	R = cl
	goto aj
ak:
	cn = m.G0
	a0 = cn - 16
	m.G0 = a0
	bq = *(*int64)(unsafe.Add(a, uint32(i+80)))
	an = base.B2i32(bq != 0)
	t = a0
	br = bq
	goto al
am:
	if an == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	a3 = Fn4408(m, br)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		S = a3
		goto f
	}
aC:
	m.StepsLeft = b - 1
	ao = Fn10015(m, z)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		a5 = ao
		goto ar
	}
	ap = ao
	goto an
aB:
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if a1 != 0 {
		S = a1
		goto f
	}
	m.StepsLeft = b - 1
	a2 = Fn8379(m)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		S = a2
		goto f
	}
	goto aC
ao:
	m.StepsLeft = b - 1
	Fn4410(m, i)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		ar = i
		as = z
		at = ap
		au = 0
		goto g
	}
	goto ap
aq:
	m.G0 = t + 16
	goto k
as:
	ct = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	cu = Fn9984(m, z)
	a = m.M
	b = m.StepsLeft
	T = cu
	U = ct
	goto at
au:
	m.StepsLeft = b - 1
	cw = Fn10608(m, i)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cx = m.G1
	if cx == a6 {
		ar = i
		as = T
		at = U
		au = a6
		goto g
	}
	aq = cw
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5083(m, U, 25367141, t)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		ar = aq
		as = T
		at = U
		au = 2
		goto g
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	W = al
	goto L
M:
	m.StepsLeft = b - 1
	cO = Fn10714(m, s, c, q, W)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		k = s
		l = W
		n = P
		o = 4
		goto a
	}
	av = cO
	goto N
P:
	if f == 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	if aw != 26 {
		goto d
	}
	if X&127002 == 53274 {
		goto d
	}
	if X&131072 != 0 {
		goto aD
	}
	a7 = 1610612736
aE:
	Y = a7
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	A = Y
	Z = Y & 67108864
	goto Q
d:
	cS = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Y = cS
	goto aF
aD:
	a7 = 1879048193
	goto aE
R:
	if Z != 0 {
		ad = A
		goto h
	}
	u = 0
	if 174 < uint32(c) {
		goto aG
	}
	aa = c
aH:
	ab = *(*int32)(unsafe.Add(a, _consts[93]))
	ac = ab + A&524287*20
	a8 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if a8 == 0 {
		goto l
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	if uint32(cU) < 10 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[94]))
	ba = a9 + a8<<4 - 16
	if ba == 0 {
		j = u
		goto c
	}
	B = ba
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa != bb {
		goto aJ
	}
	cV = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bl = ab + cV&524287*20
aK:
	cX = base.I32_div_s(bl-ab, int32(20))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = cX | A&2146959360
	j = 1
c:
	bm = 0
	bn = base.B2i32(j == bm)
	if bn == bm {
		goto aL
	}
	ay = bn
	goto S
aG:
	aa = int32(uint32(c) >> 4)
	goto aH
l:
	bg = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if bg == 524287 {
		j = u
		goto c
	}
	ax = ac
	bh = bg
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if cW == aa {
		bl = ax
		goto aK
	}
	bi = 524287
	bj = ab + bh&bi*20
	bk = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	if bk != bi {
		ax = bj
		bh = bk
		goto aM
	}
	j = u
	goto c
aN:
	j = u
	goto c
m:
	bf = a9 + be<<4 - 16
	if bf != 0 {
		B = bf
		goto aI
	}
	goto aN
aJ:
	if uint32(aa) < uint32(bb) {
		goto aO
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if bd != 0 {
		be = bd
		goto m
	}
	j = u
	goto c
aO:
	bc = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if bc == 0 {
		j = u
		goto c
	}
	be = bc
	goto m
aL:
	cY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = cY
	goto h
T:
	m.StepsLeft = b - 1
	c0 = Fn9354(m, f, c)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		k = f
		l = ay
		n = Z
		o = 5
		goto a
	}
	bo = c0
	goto U
V:
	m.StepsLeft = b - 1
	c3 = Fn10715(m, f, ad, c, q)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		k = f
		l = ad
		n = Z
		o = 6
		goto a
	}
	bp = c3
	goto W
X:
	m.G0 = e + 16
	m.StepsLeft = b
	return ae
}
func Fn10753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cx, cy, cz, cA, cB, j, cC, cD, cE, cF, cG, cH, S, T, U int32
	var C, bc, bd, cI, cJ, cK, cL, cM, cN, cO, i, cP, be, bf, k, aJ int32
	var cQ, bg, cR, cS, D, cT, aK, cU, cV, V, aL, cW, aM, E, d, cX int32
	var W, cY, cZ, c0, c1, c2, X, c3, c4, c5, c6, e, l, F, bh, c7 int32
	var c8, c9, da, db, dc, dd, aN, de, n, df, dg, bi, bj, bk, Y, Z int32
	var dh, aO, bl, di, bm, dj, dk, dl, bn, dm, bo, aa, ab, dn, do, aP int32
	var dp, bp, dq, dr, bq, br, bs, bt, ds, dt, du, dv, dw, dx, ac, dy int32
	var dz, dA, bu, bv, dB, aQ, dC, dD, ad, dE, ae, dF, dG, dH, dI, dJ int32
	var af, dK, dL, dM, dN, f, o, G, bw, dO, dP, dQ, dR, dS, dT, dU int32
	var aR, dV, p, dW, dX, bx, by, bz, ag, ah, dY, aS, bA, dZ, bB, d0 int32
	var d1, d2, bC, d3, bD, ai, aj, d4, d5, aT, d6, bE, d7, d8, bF, bG int32
	var bH, bI, d9, ea, eb, ec, ed, ee, ak, ef, eg, eh, bJ, ei, c, ej int32
	var ek, bK, bL, el, em, aU, al, q, en, bM, eo, ep, eq, er, es, aV int32
	var et, eu, ev, r, H, bN, ew, ex, ey, ez, eA, eB, eC, I, eD, eE int32
	var am, eF, bO, bP, bQ, an, eG, bR, eH, eI, ao, eJ, eK, bS, eL, aW int32
	var eM, s, ap, eN, eO, eP, aX, eQ, eR, eS, bT, eT, aq, ar, as, eU int32
	var eV, eW, eX, eY, eZ, aY, e0, e1, e2, aZ, e3, a0, e4, at, e5, e6 int32
	var bU, J, bV, bW, e7, au, e8, e9, fa, fb, fc, a1, fd, fe, ff, g int32
	var K, bX, fg, fh, fi, fj, fk, fl, fm, a2, fn, t, fo, fp, bY, bZ int32
	var b0, av, aw, fq, a3, b1, fr, b2, fs, ft, fu, b3, fv, b4, b5, ax int32
	var ay, fw, b6, fx, fy, b7, b8, b9, fz, fA, fB, fC, fD, fE, a4, fF int32
	var fG, fH, ca, fI, az, fJ, cb, fK, aA, aB, fL, L, fM, fN, fO, fP int32
	var fQ, N, fR, fS, fT, fU, h, O, cc, cd, fV, fW, fX, fY, fZ, f0 int32
	var f1, a5, f2, f3, a6, ce, a7, u, a8, f4, f5, cf, cg, ch, aC, aD int32
	var f6, a9, ci, f7, cj, f8, f9, ga, ck, gb, cl, cm, aE, aF, gc, cn int32
	var gd, ge, co, cp, cq, gf, gg, gh, gi, gj, gk, P, gl, gm, gn, cr int32
	var gp, cs, gq, ba, gr, aG, ct, cu, bb, gs, cv, v, gt, w, x, y int32
	var z, A, gu, gv, gw, gx, gy, gz, B, gA, gB, gC int32
	var gD, gE, gF, gG, Q, gH, aH, gI, aI, cw int64
	R = 0
	cx = m.G1
	if cx == 2 {
		goto t
	}
	S = l0
	T = l1
	U = l2
	C = R
	bc = R
	bd = R
u:
	cI = m.G1
	if cI == 2 {
		goto v
	}
	i = R
w:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	k = bc
	aJ = bd
y:
	cQ = m.G1
	bg = 0
	if base.B2i32(cQ == bg)|base.B2i32(i == bg) != 0 {
		goto z
	}
	D = S
A:
	cT = m.G1
	if cT != 0 {
		goto B
	}
	aK = base.B2i32(D == 0)
C:
	cU = m.G1
	if cU == 0 {
		goto D
	}
	aM = D
	E = aK
	d = aJ
E:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	aQ = aM
G:
	dC = m.G1
	if dC == 0 {
		goto H
	}
	ad = aQ
I:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	c = ad
K:
	ej = m.G1
	if ej == 0 {
		goto L
	}
	al = E
	q = C
M:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	a0 = al
O:
	e4 = m.G1
	if e4 != 0 {
		goto P
	}
	at = base.B2i32(a0 == 0)
Q:
	e5 = m.G1
	e6 = m.G1
	if e6 != 0 {
		goto R
	}
	if at != 0 {
		bb = at
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	J = bU
	bV = base.B2i32(bU == 2)
S:
	if bV != 0 {
		goto T
	}
	bW = 1
U:
	if bW == 0 {
		ba = J
		goto j
	}
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(i == 4) != 0 {
		goto V
	}
	az = J
W:
	fJ = m.G1
	if fJ == 0 {
		goto X
	}
	aA = c
	aB = az
Y:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(i == 5) != 0 {
		goto Z
	}
	cs = aA
aa:
	gq = m.G1
	if cs|gq == 0 {
		bb = aB
		goto i
	}
	ba = aB
j:
	gr = m.G1
	if gr == 0 {
		goto ab
	}
	cu = ba
ac:
	bb = cu
i:
	gs = m.G1
	if gs != 0 {
		goto ad
	}
	cv = d
ae:
	v = cv
b:
	gt = m.G1
	if gt == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 24
	cB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	S = cC
	T = cH
	U = cD
	C = cE
	bc = cF
	bd = cG
	goto u
a:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = A
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(B))) = w
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = z
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 24
	m.StepsLeft = b
	return 0
v:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	i = cO
	goto w
x:
	be = m.G0
	bf = be - 16
	m.G0 = bf
	k = bf
	aJ = be
	goto y
z:
	m.StepsLeft = b - 1
	cR = Fn10744(m, S, T)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		w = S
		x = T
		y = C
		z = aJ
		A = 0
		goto a
	}
	D = cR
	goto A
B:
	aK = T
	goto C
D:
	if aK == 0 {
		goto ag
	}
ah:
	v = 0
	goto b
ai:
	V = 0
	aL = *(*int32)(unsafe.Add(a, uint32(D+12)))
	cW = base.B2i32(aL == V)
	if aL == V {
		v = V
		goto b
	}
	aM = cW
	E = V
	d = aL
	goto E
ag:
	cV = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if cV == 10 {
		goto ai
	}
	goto ah
F:
	W = 0
	cY = m.G1
	if cY == 2 {
		goto aj
	}
	e = d
	l = 27874024
	F = W
	bh = W
ak:
	c7 = m.G1
	if c7 == 2 {
		goto al
	}
	aN = W
am:
	de = m.G1
	if de != 0 {
		goto an
	}
	n = base.B2i32(e == 0)
ao:
	df = m.G1
	if df == 0 {
		goto ap
	}
	bk = W
	Y = F
	Z = n
aq:
	dh = m.G1
	if dh == 0 {
		goto ar
	}
as:
	di = m.G1
	bm = 0
	if base.B2i32(di == bm)|base.B2i32(aN == bm) != 0 {
		goto at
	}
au:
	dk = m.G1
	if dk == 0 {
		goto av
	}
aw:
	dl = m.G1
	if dl == 0 {
		goto ax
	}
	aa = Y
	ab = Z
d:
	dn = m.G1
	if dn == 0 {
		goto ay
	}
	aP = l
az:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(aN == 1) != 0 {
		goto aA
	}
aB:
	dr = m.G1
	if dr == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bv = 1
	dB = m.G1
	if dB == bv {
		w = aM
		x = E
		y = C
		z = d
		A = bv
		goto a
	}
	aQ = bu
	goto G
aj:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 16
	c2 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	c4 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	e = c3
	l = c4
	F = c6
	bh = c5
	goto ak
l:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bt
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = e
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = br
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	bu = 0
	goto k
al:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aN = dd
	goto am
an:
	n = bh
	goto ao
ap:
	if n != 0 {
		aa = F
		ab = n
		goto d
	}
	if e&3 != 0 {
		aa = F
		ab = n
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if dg&31 != 12 {
		aa = F
		ab = n
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bj = bi & -2
	bk = bj
	Y = bi
	Z = bj
	goto aq
ar:
	aO = bk
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == aO {
		goto aw
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aO+52)))
	if bl != 0 {
		aO = bl
		goto aD
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn5123(m, Z, l)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		bq = l
		br = Y
		bs = Z
		bt = 0
		goto l
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bn = e + 20
	if Y&1 != 0 {
		goto aE
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = dm
aF:
	bu = bo
	goto k
aE:
	bo = bn
	goto aF
ay:
	do = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = do
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5124(m, e, aP)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dq = m.G1
	if dq == bp {
		bq = aP
		br = aa
		bs = ab
		bt = bp
		goto l
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dD = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	ad = dD
	goto I
J:
	ae = 0
	dF = m.G1
	if dF == 2 {
		goto aG
	}
	f = ad
	o = 27874088
	G = ae
	bw = ae
aH:
	dO = m.G1
	if dO == 2 {
		goto aI
	}
	aR = ae
aJ:
	dV = m.G1
	if dV != 0 {
		goto aK
	}
	p = base.B2i32(f == 0)
aL:
	dW = m.G1
	if dW == 0 {
		goto aM
	}
	bz = ae
	ag = G
	ah = p
aN:
	dY = m.G1
	if dY == 0 {
		goto aO
	}
aP:
	dZ = m.G1
	bB = 0
	if base.B2i32(dZ == bB)|base.B2i32(aR == bB) != 0 {
		goto aQ
	}
aR:
	d1 = m.G1
	if d1 == 0 {
		goto aS
	}
aT:
	d2 = m.G1
	if d2 == 0 {
		goto aU
	}
	ai = ag
	aj = ah
e:
	d4 = m.G1
	if d4 == 0 {
		goto aV
	}
	aT = o
aW:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aR == 1) != 0 {
		goto aX
	}
aY:
	d8 = m.G1
	if d8 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ei = m.G1
	if ei == 1 {
		w = ad
		x = E
		y = C
		z = d
		A = 2
		goto a
	}
	c = bJ
	goto K
aG:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 16
	dJ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(af)))
	dL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(af)+12))
	f = dK
	o = dL
	G = dN
	bw = dM
	goto aH
n:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bI
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = f
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bG
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 16
	bJ = 0
	goto m
aI:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	aR = dU
	goto aJ
aK:
	p = bw
	goto aL
aM:
	if p != 0 {
		ai = G
		aj = p
		goto e
	}
	if f&3 != 0 {
		ai = G
		aj = p
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)))
	if dX&31 != 12 {
		ai = G
		aj = p
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f+16)))
	by = bx & -2
	bz = by
	ag = bx
	ah = by
	goto aN
aO:
	aS = bz
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == aS {
		goto aT
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aS+52)))
	if bA != 0 {
		aS = bA
		goto a0
	}
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5123(m, ah, o)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		bF = o
		bG = ag
		bH = ah
		bI = 0
		goto n
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	bC = f + 20
	if ag&1 != 0 {
		goto a1
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = d3
a2:
	bJ = bD
	goto m
a1:
	bD = bC
	goto a2
aV:
	d5 = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = d5
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5124(m, f, aT)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d7 = m.G1
	if d7 == bE {
		bF = aT
		bG = ai
		bH = aj
		bI = bE
		goto n
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if c == 0 {
		v = E
		goto b
	}
	gD = *(*int64)(unsafe.Add(a, uint32(c+8)))
	ek = *(*int32)(unsafe.Add(a, _consts[48]))
	gE = *(*int64)(unsafe.Add(a, uint32(ek+192)))
	if gD != gE {
		goto a3
	}
a4:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = bK + 16
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+1)))
	if el&32 != 0 {
		goto a5
	}
	aU = bL
a6:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aU
	al = aU
	q = k + 12
	goto M
a3:
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 2
	goto a4
a5:
	em = *(*int32)(unsafe.Add(a, uint32(bL)))
	aU = em
	goto a6
N:
	bM = 0
	eo = m.G1
	if eo == 2 {
		goto a7
	}
	r = al
	H = q
	bN = bM
a8:
	ew = m.G1
	if ew == 2 {
		goto a9
	}
	I = bM
ba:
	eD = m.G1
	if eD == 0 {
		goto bb
	}
	am = bN
bc:
	eF = m.G1
	if eF == 0 {
		goto bd
	}
	an = am
be:
	eG = m.G1
	bR = 0
	if base.B2i32(eG == bR)|base.B2i32(I == bR) != 0 {
		goto bf
	}
	ao = r
bg:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(I == 1) != 0 {
		goto bh
	}
	aW = ao
bi:
	eM = m.G1
	if eM == 0 {
		goto bj
	}
	s = aW
	ap = an
o:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(I == 2) != 0 {
		goto bk
	}
	aX = ap
bl:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(I == 3) != 0 {
		goto bm
	}
	bT = s
bn:
	eT = m.G1
	if eT == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e3 = m.G1
	if e3 == 1 {
		w = c
		x = al
		y = q
		z = d
		A = 3
		goto a
	}
	a0 = aZ
	goto O
a7:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 12
	es = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(aV)))
	eu = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	r = et
	H = ev
	bN = eu
	goto a8
c:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = as
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aq
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = ar
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 12
	aZ = 0
	goto f
a9:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	I = eC
	goto ba
bb:
	eE = *(*int32)(unsafe.Add(a, _consts[0]))
	am = eE
	goto bc
bd:
	if am != 0 {
		s = r
		ap = am
		goto o
	}
	m.StepsLeft = b - 1
	bO = Fn8379(m)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		s = r
		ap = bO
		goto o
	}
	bP = 0
	bQ = base.B2i32(H == bP)
	if bQ == bP {
		goto bp
	}
bq:
	an = bQ
	goto be
bp:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	goto bq
bf:
	m.StepsLeft = b - 1
	eH = Fn9550(m, r)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		aq = r
		ar = an
		as = 0
		goto c
	}
	ao = eH
	goto bg
bh:
	m.StepsLeft = b - 1
	eK = Fn7242(m, ao)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eL = m.G1
	if eL == bS {
		aq = ao
		ar = an
		as = bS
		goto c
	}
	aW = eK
	goto bi
bj:
	aZ = aW
	goto f
bk:
	m.StepsLeft = b - 1
	eO = Fn4348(m)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		aq = s
		ar = ap
		as = 2
		goto c
	}
	aX = eO
	goto bl
bm:
	m.StepsLeft = b - 1
	eR = Fn7243(m, aX, s, H)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		aq = s
		ar = aX
		as = 3
		goto c
	}
	bT = eR
	goto bn
bo:
	aZ = bT
	goto f
P:
	at = a0
	goto Q
R:
	J = at
	bV = q
	goto S
T:
	bW = e5
	goto U
V:
	au = 0
	e8 = m.G1
	if e8 == 2 {
		goto br
	}
	g = J
	K = au
	bX = au
bs:
	fg = m.G1
	if fg == 2 {
		goto bt
	}
	a2 = au
bu:
	fn = m.G1
	if fn != 0 {
		goto bv
	}
	t = base.B2i32(g == 0)
bw:
	fo = m.G1
	if fo == 0 {
		goto bx
	}
	b0 = au
	av = K
	aw = t
by:
	fq = m.G1
	if fq == 0 {
		goto bz
	}
bA:
	fr = m.G1
	b2 = 0
	if base.B2i32(fr == b2)|base.B2i32(a2 == b2) != 0 {
		goto bB
	}
bC:
	ft = m.G1
	if ft == 0 {
		goto bD
	}
bE:
	fu = m.G1
	if fu == 0 {
		goto bF
	}
	ax = av
	ay = aw
g:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(a2 == 1) != 0 {
		goto bG
	}
bH:
	fy = m.G1
	if fy == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fI = m.G1
	if fI == 1 {
		w = c
		x = J
		y = q
		z = d
		A = 4
		goto a
	}
	az = ca
	goto W
br:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 12
	fc = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(a1)))
	fe = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	g = fd
	K = ff
	bX = fe
	goto bs
q:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = b9
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = g
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = b7
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 12
	ca = 0
	goto p
bt:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	a2 = fm
	goto bu
bv:
	t = bX
	goto bw
bx:
	if t != 0 {
		ax = K
		ay = t
		goto g
	}
	if g&3 != 0 {
		ax = K
		ay = t
		goto g
	}
	fp = *(*int32)(unsafe.Add(a, uint32(g)))
	if fp&31 != 12 {
		ax = K
		ay = t
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bZ = bY & -2
	b0 = bZ
	av = bY
	aw = bZ
	goto by
bz:
	a3 = b0
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 == 27869888 {
		goto bE
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(a3+52)))
	if b1 != 0 {
		a3 = b1
		goto bJ
	}
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn5123(m, aw, 27869888)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		b7 = av
		b8 = aw
		b9 = 0
		goto q
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	b3 = g + 20
	if av&1 != 0 {
		goto bK
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = fv
bL:
	gF = *(*int64)(unsafe.Add(a, uint32(b4)))
	if gF == 0 {
		goto bM
	}
	b5 = 6
bN:
	ca = b5
	goto p
bK:
	b4 = b3
	goto bL
bM:
	b5 = 0
	goto bN
bG:
	m.StepsLeft = b - 1
	Fn5124(m, g, 25171224)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	fx = m.G1
	if fx == b6 {
		b7 = ax
		b8 = ay
		b9 = b6
		goto q
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cb = base.B2i32(az&-3 == 0)
	if az&-3 == 0 {
		ba = cb
		goto j
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aA = fK
	aB = cb
	goto Y
Z:
	L = 0
	fM = m.G1
	if fM == 2 {
		goto bO
	}
	h = aA
	O = L
	cc = L
	cd = L
	Q = 0
bP:
	fV = m.G1
	if fV == 2 {
		goto bQ
	}
	a5 = L
bR:
	f2 = m.G1
	if f2 == 0 {
		goto bS
	}
	a7 = L
	u = cc
	a8 = cd
bT:
	f4 = m.G1
	if f4 == 0 {
		goto bU
	}
	ch = a7
	aC = O
	aD = u
	aH = Q
bV:
	f6 = m.G1
	if f6 == 0 {
		goto bW
	}
bX:
	f7 = m.G1
	cj = 0
	if base.B2i32(f7 == cj)|base.B2i32(a5 == cj) != 0 {
		goto bY
	}
bZ:
	f9 = m.G1
	if f9 == 0 {
		goto b0
	}
b1:
	ga = m.G1
	if ga == 0 {
		goto b2
	}
	aE = aC
	aF = aD
	aI = aH
h:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(a5 == 1) != 0 {
		goto b3
	}
b4:
	ge = m.G1
	if ge == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gp = m.G1
	if gp == 1 {
		w = aA
		x = aB
		y = q
		z = d
		A = 5
		goto a
	}
	cs = cr
	goto aa
bO:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 24
	fQ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(N)))
	fS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gG = *(*int64)(unsafe.Add(a, uint32(N)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(N)+20))
	h = fR
	O = fU
	cc = fS
	cd = fT
	Q = gG
	goto bP
s:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = cq
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(P))) = h
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(P)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = co
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 24
	cr = 0
	goto r
bQ:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	a5 = f1
	goto bR
bS:
	f3 = m.G0
	a6 = f3 - 16
	m.G0 = a6
	m.StepsLeft = b - 1
	ce = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ce
	a7 = ce
	u = base.B2i32(h == 0)
	a8 = a6
	goto bT
bU:
	if u != 0 {
		aE = O
		aF = u
		aI = Q
		goto h
	}
	if h&3 != 0 {
		aE = O
		aF = u
		aI = Q
		goto h
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if f5&31 != 12 {
		aE = O
		aF = u
		aI = Q
		goto h
	}
	gH = *(*int64)(unsafe.Add(a, uint32(a7+32)))
	cf = *(*int32)(unsafe.Add(a, uint32(h+16)))
	cg = cf & -2
	ch = cg
	aC = cf
	aD = cg
	aH = gH
	goto bV
bW:
	a9 = ch
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 == 27869888 {
		goto b1
	}
	ci = *(*int32)(unsafe.Add(a, uint32(a9+52)))
	if ci != 0 {
		a9 = ci
		goto b6
	}
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn5123(m, aD, 27869888)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		co = aC
		cp = aD
		cw = aH
		cq = 0
		goto s
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	ck = h + 20
	if aC&1 != 0 {
		goto b7
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = gb
b8:
	gI = *(*int64)(unsafe.Add(a, uint32(cl)))
	m.G0 = a8 + 16
	if aH == gI {
		goto b9
	}
	cm = 0
ca:
	cr = cm
	goto r
b7:
	cl = ck
	goto b8
b9:
	cm = 6
	goto ca
b3:
	m.StepsLeft = b - 1
	Fn5124(m, h, 25171224)
	a = m.M
	b = m.StepsLeft
	cn = 1
	gd = m.G1
	if gd == cn {
		co = aE
		cp = aF
		cw = aI
		cq = cn
		goto s
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aG = 0
	if U == aG {
		v = aG
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ct == 0 {
		v = aG
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ct
	cu = aG
	goto ac
ad:
	cv = bb
	goto ae
af:
	m.G0 = k + 16
	m.StepsLeft = b
	return v
}
func Fn10854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ap, aq, ar, as, at, f, au, av, aw, ax, ay, az, aA, i, e int32
	var j, D, R, S, T, aB, aC, aD, aE, aF, aG, aH, h, aI, U, aJ int32
	var aK, V, aL, aM, w, k, l, aN, x, aO, W, X, aP, aQ, Y, Z int32
	var E, aR, y, aS, aT, aU, aV, aW, aX, aa, aY, aZ, z, F, a0, a1 int32
	var a2, a3, a4, a5, a6, ab, a7, ac, G, a8, ad, a9, ba, ae, bb, bc int32
	var bd, be, bf, bg, bh, af, bi, bj, bk, ag, ah, bl, c, bm, ai, H int32
	var d, A, n, bn, I, J, bo, bp, K, bq, L, B, o, br, N, O int32
	var bs, bt, P, bu, aj, ak, al, Q, C, bv, bw, bx, by, bz, bA, am int32
	var an, p, bB, bC, ao, q, r, s, t, u, bD, bE, bF, bG, bH, bI int32
	var g, bJ, bK, bL int32
	v = 0
	ap = m.G1
	if ap == 2 {
		goto h
	}
	i = l0
	e = l1
	j = l2
	D = l3
	R = v
	S = v
	T = v
i:
	aB = m.G1
	if aB == 2 {
		goto j
	}
	h = v
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	w = R
	k = S
	l = T
m:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	x = w
o:
	aO = m.G1
	W = 0
	if base.B2i32(aO == W)|base.B2i32(h == W) != 0 {
		goto p
	}
	Y = i
q:
	Z = Y
	E = x
r:
	aR = m.G1
	if aR != 0 {
		goto s
	}
	y = base.B2i32(l != 7)
t:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	c = y
v:
	bm = m.G1
	if bm == 0 {
		goto w
	}
	d = j
	A = E
	n = k
x:
	bn = m.G1
	if bn == 0 {
		goto y
	}
	J = A
z:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	K = J
e:
	bq = m.G1
	if bq == 0 {
		goto C
	}
	B = K
	o = n
D:
	br = m.G1
	if br == 0 {
		goto E
	}
	O = B
F:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	P = O
f:
	bu = m.G1
	if bu == 0 {
		goto I
	}
	Q = P
	C = o
J:
	bv = m.G1
	if bv == 0 {
		goto K
	}
L:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
b:
	by = m.G1
	if by == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 28
	at = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = au
	e = aA
	j = av
	D = aw
	R = ax
	S = ay
	T = az
	goto i
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = u
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 28
	m.StepsLeft = b
	return 0
j:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	h = aH
	goto k
l:
	U = e + 8
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	V = 4
	aL = *(*int32)(unsafe.Add(a, uint32(e+V)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	w = aM & V
	k = U
	l = int32(uint32(aK)>>12) & 31
	goto m
n:
	if w != 0 {
		Z = i
		E = w
		goto r
	}
	x = e - 12
	goto o
p:
	X = 0
	m.StepsLeft = b - 1
	aP = Fn11103(m, i, x, X)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		q = i
		r = j
		s = x
		t = k
		u = X
		goto a
	}
	Y = aP
	goto q
s:
	y = Z
	goto t
u:
	aT = m.G1
	if aT == 2 {
		goto O
	}
	z = j
	F = y
P:
	a0 = m.G1
	if a0 == 2 {
		goto Q
	}
	ab = 0
R:
	a7 = m.G1
	if a7 == 0 {
		goto S
	}
	G = F
T:
	a8 = m.G1
	ad = 0
	if base.B2i32(a8 == ad)|base.B2i32(ab == ad) != 0 {
		goto U
	}
	ae = z
V:
	bb = m.G1
	if bb == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = 1
	bl = m.G1
	if bl == ah {
		q = y
		r = j
		s = E
		t = k
		u = ah
		goto a
	}
	c = ag
	goto v
O:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 8
	aX = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(aa)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	z = aY
	F = aZ
	goto P
X:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(af))) = z
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = G
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	ag = 0
	goto g
Q:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ab = a6
	goto R
S:
	if F&-2 == 2 {
		goto Y
	}
	ac = 16
Z:
	G = ac
	goto T
Y:
	ac = 8
	goto Z
U:
	m.StepsLeft = b - 1
	a9 = Fn5659(m, z, G, 27859872)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto X
	}
	ae = a9
	goto V
W:
	ag = ae
	goto g
w:
	ai = *(*int32)(unsafe.Add(a, uint32(c+20)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = H
	d = ai
	A = base.B2i32(H == 0)
	n = H
	goto x
y:
	if A != 0 {
		K = A
		goto e
	}
	I = n & 3
	if I != 0 {
		K = I
		goto e
	}
	J = I
	goto z
A:
	m.StepsLeft = b - 1
	Fn5653(m, c, n)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		q = c
		r = d
		s = J
		t = n
		u = 2
		goto a
	}
	goto B
C:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = L
	B = base.B2i32(L == 0)
	o = L
	goto D
E:
	if B != 0 {
		P = B
		goto f
	}
	N = o & 3
	if N != 0 {
		P = N
		goto f
	}
	O = N
	goto F
G:
	m.StepsLeft = b - 1
	Fn5653(m, c, o)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		q = c
		r = d
		s = O
		t = o
		u = 3
		goto a
	}
	goto H
I:
	aj = 4
	ak = *(*int32)(unsafe.Add(a, uint32(e+aj)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(ak+aj)))
	Q = base.B2i32(al == 0)
	C = al
	goto J
K:
	if Q != 0 {
		goto b
	}
	if C&3 != 0 {
		goto b
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn5653(m, c, C)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		q = c
		r = d
		s = Q
		t = C
		u = 4
		goto a
	}
	goto b
N:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(base.B2i32(l != 7))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	bA = bz&64767 | D&1<<9
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bA)
	if l != 4 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+8)))
	an = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if an == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(an)))
	if p == 0 {
		goto d
	}
	if p&3 != 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if bB&127007 != 26 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ao = bC
aa:
	*(*int32)(unsafe.Add(a, uint32(am+4))) = ao
c:
	m.StepsLeft = b
	return c
d:
	if p&4 != 0 {
		goto c
	}
	ao = 0
	goto aa
}
func Fn10877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aH, aI, aJ, aK, aL, f, aM, aN, aO, aP, aQ, aR, aS, g, c int32
	var j, ab, I, k, l, aT, aU, aV, aW, aX, aY, aZ, n, a0, a1, a2 int32
	var J, a3, t, ac, ad, u, a4, ae, a5, a6, af, a7, K, ag, ah, a8 int32
	var ai, a9, ba, aj, d, bb, ak, al, bc, bd, e, be, L, bf, bg, bh int32
	var bi, bj, v, bk, bl, bm, bn, o, N, am, an, bo, bp, bq, br, bs int32
	var bt, bu, ao, bv, bw, ap, O, aq, bx, by, ar, as, P, Q, p, bz int32
	var at, bA, bB, bC, bD, bE, bF, bG, bH, w, bI, bJ, bK, au, av, bL int32
	var aw, bM, ax, q, x, bN, R, S, bO, bP, T, bQ, ay, U, bR, az int32
	var V, aA, aB, aC, aD, W, y, r, aE, bS, aF, z, A, bT, X, Y int32
	var bU, bV, bW, bX, aG, s, Z, bY, aa, bZ, b0, B, C, D, E, F int32
	var G, H, b1, b2, b3, b4, b5, b6, h, b7, b8, b9 int32
	i = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	g = l0
	c = l1
	j = l2
	ab = i
	I = i
	k = i
	l = i
h:
	aT = m.G1
	if aT == 2 {
		goto i
	}
	n = i
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	J = ab
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	d = J
n:
	bb = m.G1
	ak = 0
	if base.B2i32(bb == ak)|base.B2i32(n == ak) != 0 {
		goto o
	}
	e = I
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	aw = g
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	q = aw
	x = c
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	S = x
v:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	T = S
c:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	az = q
	V = T
	aA = d
	aB = e
	aC = k
z:
	aD = az
	W = aA
	y = aB
	r = aC
	aE = l
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = m.G1
	if bS == 0 {
		goto B
	}
	z = aD
	A = aE
C:
	bT = m.G1
	if bT == 0 {
		goto D
	}
	Y = A
E:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(n == 3) != 0 {
		goto F
	}
G:
	bW = m.G1
	if bW == 0 {
		goto H
	}
	aG = r
I:
	s = aG
	Z = Y
d:
	bY = m.G1
	if bY == 0 {
		goto J
	}
a:
	b0 = m.G1
	if b0 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 28
	aL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = aM
	c = aS
	j = aN
	ab = aO
	I = aP
	k = aQ
	l = aR
	goto h
b:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = H
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = G
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 28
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
	n = aZ
	goto j
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+2)))
	J = base.B2i32(a2&128 == 0)
	goto l
m:
	if J != 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(c)))
		aj = 12
		d = ba*aj + aj
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if t <= 0 {
		goto a
	}
	ac = 0
	if t != 1 {
		goto L
	}
	ag = ac
M:
	ah = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(c+ah+ag*ah)))
	ai = a8 + 4
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a9 == 10 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 10
	m.StepsLeft = b
	return 0
L:
	ad = ac
	u = c + 24
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u-12)))
	ae = a4 + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if a5 != 10 {
		goto O
	}
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	af = a6 + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a7 != 10 {
		goto Q
	}
R:
	K = ad + 2
	if t&2147483646 != K {
		ad = K
		u = u + 24
		goto N
	}
	if t&1 == 0 {
		goto a
	}
	ag = K
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 10
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(af))) = 10
	goto R
o:
	al = 1
	m.StepsLeft = b - 1
	bc = Fn5661(m, al, d)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == al {
		B = g
		C = c
		D = d
		E = I
		F = k
		G = l
		H = 0
		goto b
	}
	e = bc
	goto p
q:
	L = 0
	bf = m.G1
	if bf == 2 {
		goto S
	}
	o = j
	N = e
	am = L
	an = L
T:
	bo = m.G1
	if bo == 2 {
		goto U
	}
	ao = L
V:
	bv = m.G1
	if bv == 0 {
		goto W
	}
	P = o
	Q = am
	p = an
X:
	bz = m.G1
	at = 0
	if base.B2i32(bz == at)|base.B2i32(ao == at) != 0 {
		goto Y
	}
Z:
	bB = m.G1
	if bB == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = 1
	bL = m.G1
	if bL == av {
		B = g
		C = c
		D = d
		E = e
		F = k
		G = l
		H = av
		goto b
	}
	aw = au
	goto r
S:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	o = bk
	N = bl
	am = bn
	an = bm
	goto T
ab:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(w))) = P
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = Q
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	au = 0
	goto e
U:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ao = bu
	goto V
W:
	bw = m.G0
	ap = 16
	O = bw - ap
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = o
	aq = o + 20
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(o+ap))))
	if bx&1 == 0 {
		goto ac
	}
	ar = aq
ad:
	if 174 < uint32(g) {
		goto ae
	}
	as = g
af:
	P = as
	Q = ar
	p = O
	goto X
ac:
	by = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = by
	goto ad
ae:
	as = int32(uint32(g) >> 4)
	goto af
Y:
	m.StepsLeft = b - 1
	Fn10041(m, Q, P, N)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto ab
	}
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 12
	m.G0 = p + 16
	au = 1
	goto e
s:
	if d == 0 {
		goto f
	}
	if d == 0 {
		goto f
	}
	base.MemoryCopy(m, e, c, d)
f:
	ax = *(*int32)(unsafe.Add(a, uint32(e+8)))
	q = ax
	x = base.B2i32(ax == 0)
	goto t
u:
	if x != 0 {
		T = x
		goto c
	}
	R = q & 3
	if R != 0 {
		T = R
		goto c
	}
	S = R
	goto v
w:
	m.StepsLeft = b - 1
	Fn5653(m, j, q)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		B = q
		C = S
		D = d
		E = e
		F = k
		G = l
		H = 2
		goto b
	}
	goto x
y:
	ay = e + 4
	U = *(*int32)(unsafe.Add(a, uint32(ay)))
	bR = base.B2i32(U <= 0)
	if U <= 0 {
		goto a
	}
	az = bR
	V = ay
	aA = 0
	aB = e + 12
	aC = U
	goto z
B:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aF
	A = base.B2i32(aF == 0)
	goto C
D:
	if A != 0 {
		s = r
		Z = A
		goto d
	}
	X = z & 3
	if X != 0 {
		s = r
		Z = X
		goto d
	}
	Y = X
	goto E
F:
	m.StepsLeft = b - 1
	Fn5653(m, j, z)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		B = z
		C = V
		D = W
		E = y
		F = r
		G = Y
		H = 3
		goto b
	}
	goto G
H:
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	aG = bX
	goto I
J:
	aa = W + 1
	bZ = base.B2i32(aa < s)
	if aa < s {
		aD = bZ
		W = aa
		y = y + 12
		r = s
		aE = Z
		goto A
	}
	goto a
K:
	m.StepsLeft = b
	return 0
}
func Fn10969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aK, aL, aM, aN, aO, f, aP, aQ, aR, aS, aT, aU, aV, aW, c int32
	var o, x, y, af, ag, ah, z, aX, aY, aZ, a0, a1, a2, a3, j, a4 int32
	var a5, P, ai, p, a6, A, B, e, a7, aj, ak, a8, a9, d, ba, C int32
	var bb, D, Q, al, am, R, S, E, F, bc, T, bd, be, U, bf, k int32
	var an, V, bg, bh, G, bi, bj, bk, H, I, bl, bm, bn, ao, ap, q int32
	var J, bo, h, bp, aq, W, X, ar, as, at, Y, K, bq, br, bs, au int32
	var Z, av, aw, ax, bt, ay, L, az, aA, bu, aa, bv, aB, aC, aD, bw int32
	var ab, bx, by, bz, bA, bB, aE, bC, bD, i, l, bE, bF, bG, bH, bI int32
	var bJ, bK, N, bL, bM, aF, bN, O, bO, aG, bP, bQ, ac, bR, aH, bS int32
	var bT, aI, bU, bV, bW, bX, bY, bZ, b0, b1, ad, ae, b2, b3, b4, b5 int32
	var b6, b7, aJ, b8, b9, ca, cb, cc, r, s, t, u, v, w, cd, ce int32
	var cf, cg, ch, ci, g, cj, ck, cl int32
	n = 0
	aK = m.G1
	if aK == 2 {
		goto g
	}
	c = l0
	o = l1
	x = l2
	y = l3
	af = n
	ag = n
	ah = n
	z = n
h:
	aX = m.G1
	if aX == 2 {
		goto i
	}
	j = n
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	A = af
	B = ag
	e = ah
l:
	a7 = m.G1
	aj = 0
	if base.B2i32(a7 == aj)|base.B2i32(j == aj) != 0 {
		goto m
	}
	d = B
n:
	ba = m.G1
	if ba != 0 {
		goto o
	}
	C = base.B2i32(d == 0)
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	E = C
	F = z
r:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	U = c
t:
	bf = m.G1
	if bf == 0 {
		Z = U
		av = E
		aw = d
		ax = F
		goto u
	}
	k = U
	an = E
	V = F
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	G = an
x:
	bi = m.G1
	if bi == 0 {
		goto y
	}
	H = G
	I = V
z:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	ao = d
B:
	ap = H
	q = ao
	J = I
C:
	bo = m.G1
	if bo == 0 {
		goto D
	}
	K = ap
E:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	au = k
G:
	Z = au
	av = K
	aw = q
	ax = J
u:
	bt = m.G1
	if bt == 0 {
		goto H
	}
	ay = Z
	L = av
	az = aw
	aA = ax
I:
	bu = m.G1
	if bu == 0 {
		goto J
	}
	aC = ay
	aD = e
K:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(j == 4) != 0 {
		goto L
	}
M:
	cc = m.G1
	if cc == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 32
	aO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aP
	o = aW
	x = aQ
	y = aR
	af = aS
	ag = aT
	ah = aU
	z = aV
	goto h
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = w
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = v
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 32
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
	j = a3
	goto j
k:
	a5 = m.G0
	P = a5 - 16
	m.G0 = P
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	p = c + 4
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	A = P + 8
	B = a6
	e = P
	goto l
d:
	switch c {
	case 0:
		p = 28510708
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
	ai = 28512220
R:
	p = ai
	goto b
P:
	p = 28510704
	goto b
O:
	p = 28510700
	goto b
Q:
	ai = 28510636
	goto R
m:
	ak = 0
	m.StepsLeft = b - 1
	a8 = Fn10948(m, B, o, A, ak)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		r = c
		s = A
		t = B
		u = e
		v = z
		w = ak
		goto a
	}
	d = a8
	goto n
o:
	C = A
	goto p
q:
	if C != 0 {
		R = C
		S = z
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Q = base.B2i32(D == 0)
	if D == 0 {
		R = D
		S = Q
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	am = base.B2i32(al&15 != 7)
	if al&15 != 7 {
		k = c
		an = am
		V = Q
		goto v
	}
	R = am
	S = Q
e:
	E = R
	F = S
	goto r
s:
	T = 1
	m.StepsLeft = b - 1
	bd = Fn10918(m, c, o, x, y, T)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == T {
		r = c
		s = E
		t = d
		u = e
		v = F
		w = T
		goto a
	}
	U = bd
	goto t
w:
	bh = *(*int32)(unsafe.Add(a, uint32(d+4)))
	G = bh
	goto x
y:
	if G != 0 {
		ap = G
		q = d
		J = V
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(d+12)))
	H = bk
	I = bj
	goto z
A:
	m.StepsLeft = b - 1
	bm = Fn10889(m, d, H, I)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		r = k
		s = H
		t = d
		u = e
		v = I
		w = 2
		goto a
	}
	ao = bm
	goto B
D:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h+84))))
	if bp&2 == 0 {
		goto S
	}
T:
	K = h
	goto E
S:
	aq = h + 104
	m.StepsLeft = b - 1
	Fn10201(m, aq)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(aq)))
	X = *(*int32)(unsafe.Add(a, uint32(h+100)))
	if uint32(W) < uint32(X) {
		goto U
	}
	ar = (W-X)>>2 + 1
V:
	as = *(*int32)(unsafe.Add(a, uint32(h+108)))
	at = int32(uint32(as) >> 2)
	if at == 0 {
		goto W
	}
	if uint32(as) < 8196 {
		goto X
	}
	Y = base.B2i32(uint32(at-2048) < uint32(ar))
f:
	if Y != 0 {
		ay = k
		L = h
		az = q
		aA = J
		goto I
	}
	goto T
U:
	ar = (X - W) >> 2
	goto V
W:
	Y = 0
	goto f
X:
	Y = 1
	goto f
F:
	m.StepsLeft = b - 1
	br = Fn10909(m, K, k, o, x, y, q, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		r = k
		s = K
		t = q
		u = e
		v = J
		w = 3
		goto a
	}
	au = br
	goto G
H:
	m.G0 = e + 16
	m.StepsLeft = b
	return Z
J:
	aa = L + 84
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aB = bv | 2
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aB)
	aC = aB
	aD = aa
	goto K
L:
	ab = 0
	bx = m.G1
	if bx == 2 {
		goto Y
	}
	i = L
	l = ab
Z:
	bE = m.G1
	if bE == 2 {
		goto aa
	}
	N = ab
ab:
	bL = m.G1
	if bL == 0 {
		goto ac
	}
	aF = ab
ad:
	bN = m.G1
	if bN == 0 {
		goto ae
	}
	O = l
af:
	bO = m.G1
	aG = 0
	if base.B2i32(bO == aG)|base.B2i32(N == aG) != 0 {
		goto ag
	}
ah:
	bQ = m.G1
	if bQ == 0 {
		goto ai
	}
	ac = O
aj:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(N == 1) != 0 {
		goto ak
	}
al:
	bT = m.G1
	if bT == 0 {
		goto am
	}
	aI = ac
an:
	bU = m.G1
	if bU == 0 {
		goto ao
	}
ap:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(N == 2) != 0 {
		goto aq
	}
ar:
	b1 = m.G1
	if b1 == 0 {
		goto as
	}
at:
	cb = m.G1
	if cb == 1 {
		r = aC
		s = L
		t = az
		u = aD
		v = aA
		w = 4
		goto a
	}
	goto M
Y:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(aE)))
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	i = bC
	l = bD
	goto Z
c:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ae
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ad
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	goto at
aa:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	N = bK
	goto ab
ac:
	m.StepsLeft = b - 1
	bM = Fn5632(m)
	a = m.M
	b = m.StepsLeft
	aF = bM
	goto ad
ae:
	if aF != 0 {
		ac = l
		goto aj
	}
	if 2 <= uint32(l) {
		aI = l
		goto an
	}
	O = l ^ 1
	goto af
ag:
	m.StepsLeft = b - 1
	Fn10843(m, i, O)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ad = O
		ae = 0
		goto c
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	Fn5113(m, 25329724, 0)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bS = m.G1
	if bS == aH {
		ad = ac
		ae = aH
		goto c
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bV = 2
	*(*uint8)(unsafe.Add(a, uint32(i+84))) = uint8(bV)
	bW = *(*int32)(unsafe.Add(a, uint32(i+28)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+16)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+216)))
	*(*int32)(unsafe.Add(a, uint32(i+76))) = bY
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn10844(m, i, 6)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		ad = aI
		ae = 2
		goto c
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bf, bg, bh, bi, bj, f, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var T, U, d, V, W, ar, as, at, au, bt, bu, bv, bw, bx, by, bz int32
	var j, bA, bB, X, x, bC, bD, av, aw, ax, y, D, e, E, bE, F int32
	var bF, bG, Y, ay, bH, G, Z, bI, az, aA, bJ, bK, H, I, bL, bM int32
	var aB, aC, aa, k, bN, bO, aD, bP, g, bQ, bR, z, aE, bS, bT, ab int32
	var bU, ac, J, bV, aF, bW, aG, bX, ad, bY, aH, l, A, bZ, aI, b0 int32
	var b1, K, b2, aJ, b3, b4, h, n, aK, ae, L, b5, b6, b7, aL, B int32
	var u, C, b8, b9, ca, N, cb, cc, cd, ce, cf, O, cg, ch, ci, cj int32
	var v, aM, aN, aO, ck, cl, cm, cn, co, cp, cq, af, cr, cs, w, aP int32
	var aQ, aR, ct, aS, aT, cu, cv, cw, ag, c, ah, P, cx, aU, cy, cz int32
	var ai, cA, aV, aW, cB, aj, ak, cC, aX, cD, cE, cF, cG, cH, aY, aZ int32
	var a0, cI, cJ, cK, cL, cM, cN, Q, cO, cP, cQ, a1, cR, al, cS, a2 int32
	var am, an, ao, cT, cU, R, cV, cW, cX, cY, cZ, c0, c1, c2, ap, c3 int32
	var c4, c5, c6, c7, c8, c9, da, a3, db, dc, dd, de, df, dg, dh, a4 int32
	var di, dj, dk, dl, dm, dn, do, a5, a6, a7, a8, dp, a9, dq, dr, ds int32
	var dt, du, ba, dv, dw, aq, S, dx, dy, dz, dA, dB, dC, dD, bb, dE int32
	var dF, bc, dG, bd, dH, dI, dJ, dK, dL, dM, dN, dO, be, dP, dQ, dR int32
	var dS, dT, o, p, q, r, s, dU, dV, dW, dX, dY, dZ, i, d0, d1 int32
	var d2 int32
	var d3 int64
	t = 0
	bf = m.G1
	if bf == 2 {
		goto h
	}
	T = l0
	U = l1
	d = l2
	V = l3
	W = l4
	ar = t
	as = t
	at = t
	au = t
i:
	bt = m.G1
	if bt == 2 {
		goto j
	}
	j = t
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	ax = t
	y = ar
	D = as
	e = at
	E = au
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	G = T
	Z = D
o:
	bI = m.G1
	az = 0
	if base.B2i32(bI == az)|base.B2i32(j == az) != 0 {
		goto p
	}
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	H = G
	I = Z
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
	aa = I
	k = E
u:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	g = aa
w:
	bQ = m.G1
	bR = m.G1
	if bR != 0 {
		goto x
	}
	z = base.B2i32(g == 0)
y:
	if z != 0 {
		goto z
	}
	aE = 1
A:
	if aE != 0 {
		goto B
	}
	a2 = z
	am = d
	an = g
	ao = k
C:
	cT = m.G1
	if cT == 0 {
		goto D
	}
	R = a2
E:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(j == 5) != 0 {
		goto F
	}
G:
	do = m.G1
	if do == 0 {
		goto H
	}
	a5 = R
	a6 = am
	a7 = an
	a8 = ao
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(j == 6) != 0 {
		goto J
	}
K:
	dT = m.G1
	if dT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 36
	bj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	br = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+32))
	T = bk
	U = bl
	d = bm
	V = bn
	W = bo
	ar = bs
	as = bp
	at = bq
	au = br
	goto i
b:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = s
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = y
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 36
	m.StepsLeft = b
	return 0
j:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	j = bz
	goto k
l:
	bB = m.G0
	X = bB - 16
	m.G0 = X
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(X))) = x
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	bD = *(*int32)(unsafe.Add(a, uint32(x+4)))
	av = bC + bD<<2
	aw = *(*int32)(unsafe.Add(a, uint32(x+8)))
	ax = base.B2i32(uint32(av) <= uint32(aw))
	y = x
	D = aw
	e = X
	E = av
	goto m
n:
	if ax == 0 {
		goto M
	}
	ay = D
N:
	bH = *(*int32)(unsafe.Add(a, _consts[79]))
	G = bH
	Z = ay
	goto o
M:
	F = D
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F+16)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if bG&128 == 0 {
		H = T
		I = F
		goto s
	}
	Y = F + 28
	if uint32(Y) < uint32(E) {
		F = Y
		goto O
	}
	ay = Y
	goto N
p:
	aA = 0
	m.StepsLeft = b - 1
	Fn5083(m, G, 25294281, aA)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		o = G
		p = d
		q = Z
		r = E
		s = aA
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d3 = *(*int64)(unsafe.Add(a, uint32(I+12)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = d3
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bM)
	aB = I + 8
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	aa = aB
	k = aC
	goto u
v:
	m.StepsLeft = b - 1
	bO = Fn11101(m, U, V, W, e)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bP = m.G1
	if bP == aD {
		o = H
		p = d
		q = aa
		r = k
		s = aD
		goto b
	}
	g = bO
	goto w
x:
	z = H
	goto y
z:
	aE = bQ
	goto A
B:
	bS = m.G1
	if bS == 0 {
		goto P
	}
	ae = z
	L = k
Q:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 2) != 0 {
		goto R
	}
	aL = d
S:
	B = ae
	u = aL
	C = L
e:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(j == 3) != 0 {
		goto T
	}
U:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(j == 4) != 0 {
		goto V
	}
	al = g
W:
	cS = m.G1
	if cS == 0 {
		goto X
	}
	a2 = B
	am = u
	an = al
	ao = C
	goto C
P:
	if d != 0 {
		B = z
		u = d
		C = k
		goto e
	}
	bT = base.B2i32(k == 0)
	if k == 0 {
		B = bT
		u = d
		C = k
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bU&2 == 0 {
		goto Y
	}
	aH = ab
Z:
	l = 0
	A = *(*int32)(unsafe.Add(a, uint32(aH-8)))
	if A == l {
		h = l
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	switch int32(uint32(bZ)>>12)&31 - 1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		h = l
	case 5:
		goto ac
	}
a:
	n = h
c:
	aK = base.B2i32(n == 0)
	if n == 0 {
		a5 = aK
		a6 = d
		a7 = g
		a8 = n
		goto I
	}
	ae = aK
	L = n
	goto Q
Y:
	ac = ab
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(ac-8)))
	if J == 0 {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	switch int32(uint32(bV)>>12)&31 - 1 {
	case 0:
		h = J
		goto a
	default:
	case 5:
		goto ae
	}
d:
	bX = *(*int32)(unsafe.Add(a, uint32(ac-4)))
	ad = bX & -4
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bY&2 == 0 {
		ac = ad
		goto ad
	}
	aH = ad
	goto Z
ae:
	aF = *(*int32)(unsafe.Add(a, uint32(J+8)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bW&15 != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if aG != 0 {
		h = aG
		goto a
	}
	goto d
ab:
	K = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if K == 0 {
		h = l
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	switch int32(uint32(b2)>>12)&31 - 1 {
	case 0:
		goto af
	default:
		h = l
		goto a
	case 5:
		goto ag
	}
aa:
	n = A
	goto c
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(A+8)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if b0&15 != 0 {
		h = l
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	n = b1
	goto c
af:
	h = K
	goto a
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(K+8)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if b3&15 != 0 {
		h = l
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	n = b4
	goto c
R:
	m.StepsLeft = b - 1
	b6 = Fn10833(m, L)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		o = ae
		p = d
		q = g
		r = L
		s = 2
		goto b
	}
	aL = b6
	goto S
T:
	m.StepsLeft = b - 1
	Fn11102(m, y, g, u, e)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		o = B
		p = u
		q = g
		r = C
		s = 3
		goto b
	}
	goto U
V:
	N = 0
	cb = m.G1
	if cb == 2 {
		goto ah
	}
	v = y
	aM = N
	aN = N
	aO = N
ai:
	ck = m.G1
	if ck == 2 {
		goto aj
	}
	af = N
ak:
	cr = m.G1
	if cr == 0 {
		goto al
	}
	c = aM
	ah = aN
	P = aO
am:
	cx = m.G1
	aU = 0
	if base.B2i32(cx == aU)|base.B2i32(af == aU) != 0 {
		goto an
	}
	ai = ah
ao:
	cA = m.G1
	if cA == 0 {
		goto ap
	}
	aj = v
	ak = ai
aq:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(af == 1) != 0 {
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
	cR = m.G1
	if cR == 1 {
		o = B
		p = u
		q = g
		r = C
		s = 4
		goto b
	}
	al = a1
	goto W
ah:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 16
	cf = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(O)))
	ch = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	v = cg
	aM = cj
	aN = ci
	aO = ch
	goto ai
g:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = P
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	a1 = 0
	goto f
aj:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	af = cq
	goto ak
al:
	cs = m.G0
	w = cs + -64
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = 10
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = aP
	aQ = 12
	aR = v + aQ
	ct = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(w)+52)) = ct
	aS = *(*int32)(unsafe.Add(a, uint32(v+28)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	cu = *(*int32)(unsafe.Add(a, uint32(aT+44)))
	cv = *(*int32)(unsafe.Add(a, uint32(aS+aQ)))
	if cu == cv {
		goto au
	}
	ag = aP
av:
	*(*int32)(unsafe.Add(a, uint32(w)+60)) = ag
	c = w
	ah = ag
	P = aR
	goto am
au:
	cw = *(*int32)(unsafe.Add(a, uint32(aT+48)))
	ag = cw
	goto av
an:
	m.StepsLeft = b - 1
	cy = Fn5822(m, 98328)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aY = v
		aZ = ah
		a0 = 0
		goto g
	}
	ai = cy
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	aV = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(P))) = aV
	aW = c + 8
	m.StepsLeft = b - 1
	Fn12411(m, aW, 5015, 5016, c+28)
	a = m.M
	b = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aj = aW
	ak = cB
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn12412(m, aj, ak)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cD = m.G1
	if cD == aX {
		aY = aj
		aZ = ak
		a0 = aX
		goto g
	}
	goto as
at:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(P))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5750(m, cH)
	a = m.M
	b = m.StepsLeft
	m.G0 = c - -64
	a1 = cG
	goto f
X:
	m.G0 = e + 16
	m.StepsLeft = b
	return al
D:
	cU = *(*int32)(unsafe.Add(a, uint32(y+76)))
	R = cU
	goto E
F:
	cW = m.G1
	if cW == 2 {
		goto aw
	}
	ap = R
ax:
	c3 = m.G1
	c4 = m.G1
	if c4 == 2 {
		goto ay
	}
	a3 = 0
az:
	if base.B2i32(c3 == 0)|base.B2i32(a3 == 0) != 0 {
		goto aA
	}
aB:
	dc = m.G1
	if dc == 0 {
		goto aC
	}
aD:
	dn = m.G1
	if dn == 1 {
		o = R
		p = am
		q = an
		r = ao
		s = 5
		goto b
	}
	goto G
aw:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ap = c2
	goto ax
aE:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + a4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = ap
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + a4
	goto aD
ay:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a3 = da
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5281(m, ap, 6, 10)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a9 = 0
	dq = m.G1
	if dq == 2 {
		goto aF
	}
	aq = 25272778
	S = a9
aG:
	dx = m.G1
	if dx == 2 {
		goto aH
	}
	bb = a9
aI:
	dE = m.G1
	if dE == 0 {
		goto aJ
	}
aK:
	dG = m.G1
	bd = 0
	if base.B2i32(dG == bd)|base.B2i32(bb == bd) != 0 {
		goto aL
	}
aM:
	dI = m.G1
	if dI == 0 {
		goto aN
	}
aO:
	dS = m.G1
	if dS == 1 {
		o = a5
		p = a6
		q = a7
		r = a8
		s = 6
		goto b
	}
	goto K
aF:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(ba)))
	dw = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	aq = dv
	S = dw
	goto aG
aP:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(be))) = aq
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = S
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 8
	goto aO
aH:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bb = dD
	goto aI
aJ:
	dF = m.G0
	bc = dF - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = S
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5111(m, aq, S)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto aP
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, ap, aq, ar, as, at, au, B, av, aw, C, D, E, F, e, f int32
	var G, H, I, J, ax, K, ay, L, N, O, P, Q, i, R, j, k int32
	var S, l, n, az, o, T, U, p, q, c, V, r, s, g, aA, aB int32
	var aC, aD, t, u, W, X, d, Y, Z, v, aa, w, x, ab, ac, y int32
	var ad, ae, aE, af, ag, aF, aG, aH, aI, aJ, aK, aL, ah, aM, aN, aO int32
	var aP, aQ, aR, aS, ai, aT, aU, aj, ak, z, aV, al, am, aW, aX, aY int32
	var aZ, a0, a1, a2, an, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be int32
	var A, h int64
	ao = m.G1
	if ao == 2 {
		goto b
	}
	B = 0
c:
	av = m.G1
	if av == 0 {
		goto d
	}
e:
	aE = m.G1
	af = 0
	if base.B2i32(aE == af)|base.B2i32(B == af) != 0 {
		goto f
	}
g:
	a9 = m.G1
	if a9 == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	m.StepsLeft = b
	return 0
b:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	B = au
	goto c
d:
	aw = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = 8
	D = *(*int32)(unsafe.Add(a, uint32(aw+C)))
	E = *(*int32)(unsafe.Add(a, uint32(D+C)))
	F = 16
	e = *(*int32)(unsafe.Add(a, uint32(E+F)))
	A = *(*int64)(unsafe.Add(a, uint32(e+F)))
	f = base.I32_wrap_i64(A)
	if f&1 == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = base.I32_wrap_i64(int64(uint64(A) >> 56))
	O = 2
	P = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	Q = P - int32(uint32(f)>>24)
	i = N
	R = L + (N^-1)<<(uint(O)%32) + Q<<(uint(O)%32)
	j = P
	k = Q
	S = L
	l = base.I32_wrap_i64(int64(uint64(A)>>40)) & 255
k:
	n = 8
	az = *(*int32)(unsafe.Add(a, uint32(E+n)))
	o = 4
	T = l1 + o
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	p = 2
	q = U - j<<(uint(p)%32)
	*(*int32)(unsafe.Add(a, uint32(T))) = q - o
	c = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	V = 28
	r = c - V
	s = *(*int32)(unsafe.Add(a, uint32(e+n)))
	g = q + s<<(uint(p)%32)
	aA = *(*int32)(unsafe.Add(a, uint32(e+o)))
	if uint32(g+aA<<(uint(p)%32)+V) < uint32(r) {
		goto l
	}
	goto e
j:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(f+12)))
	I = 2
	J = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	K = J - ax
	ay = *(*int32)(unsafe.Add(a, uint32(f+4)))
	i = H
	R = G + (H^-1)<<(uint(I)%32) + K<<(uint(I)%32)
	j = J
	k = K
	S = G
	l = ay
	goto k
l:
	aB = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	t = l + (k - i)
	u = s - t
	if u <= 0 {
		goto a
	}
	W = u & 7
	if uint32(k+(l-(i+s))) <= 4294967288 {
		goto m
	}
	aa = 0
n:
	w = 2
	x = U + (aa<<(uint(w)%32) + t<<(uint(w)%32) - j<<(uint(w)%32))
	ab = W
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 2
	ac = ab - 1
	if ac != 0 {
		x = x + 4
		ab = ac
		goto o
	}
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	y = 8
	ad = g + y
	*(*int32)(unsafe.Add(a, uint32(ad))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(g+4))) = aB
	*(*int64)(unsafe.Add(a, uint32(c-y))) = 0
	ae = 12
	*(*int32)(unsafe.Add(a, uint32(c-ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(c-20))) = az
	*(*int32)(unsafe.Add(a, uint32(c-24))) = g + ae
	*(*int32)(unsafe.Add(a, uint32(r))) = S + aD<<2
	*(*int32)(unsafe.Add(a, uint32(c-16))) = aC
	*(*int32)(unsafe.Add(a, uint32(l0+y))) = r
	m.StepsLeft = b
	return 10
m:
	X = 0
	d = q + t<<2
	Y = X
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 8589934594
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	*(*int64)(unsafe.Add(a, uint32(d+24))) = h
	*(*int64)(unsafe.Add(a, uint32(d+16))) = h
	Z = 8
	*(*int64)(unsafe.Add(a, uint32(d+Z))) = h
	v = Y - Z
	if X-u&2147483640 != v {
		d = d + 32
		Y = v
		goto p
	}
	if W == 0 {
		goto a
	}
	aa = 0 - v
	goto n
f:
	ag = 0
	aF = m.G1
	if aF == 2 {
		goto q
	}
	ah = ag
r:
	aM = m.G1
	if aM == 2 {
		goto s
	}
	ai = ag
t:
	aT = m.G1
	if aT == 0 {
		goto u
	}
	z = ah
v:
	aV = m.G1
	al = 0
	if base.B2i32(aV == al)|base.B2i32(ai == al) != 0 {
		goto w
	}
x:
	aX = m.G1
	if aX == 0 {
		goto y
	}
z:
	a8 = m.G1
	if a8 == 1 {
		goto i
	}
	goto g
q:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	ah = aL
	goto r
A:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + an
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = z
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + an
	goto z
s:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	ai = aS
	goto t
u:
	aU = m.G0
	aj = aU - 16
	m.G0 = aj
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ak
	z = ak
	goto v
w:
	am = 1
	m.StepsLeft = b - 1
	Fn10843(m, z, am)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == am {
		goto A
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var k, ah, ai, aj, ak, al, c, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, g, d, l, u, v, h, i, n, L, N, O, ax, ay, az int32
	var aA, aB, aC, aD, o, aE, aF, P, aG, Q, R, j, p, b, w, q int32
	var aH, S, aI, T, aJ, r, s, aK, U, V, aL, aM, W, X, Y, Z int32
	var aa, ab, x, aN, y, aO, ac, aP, z, t, A, aQ, aR, ad, aS, B int32
	var aT, ae, aU, af, aV, ag, aW, C, D, E, aX, aY, aZ, a0, a1, F int32
	var G, H, I, J, K, a2, a3, a4, a5, a6, a7, e, a8, a9, ba int32
	k = 0
	ah = m.G1
	if ah == 2 {
		goto c
	}
	g = l0
	d = l1
	l = l2
	u = l3
	v = l4
	h = l5
	i = l6
	n = l7
	L = k
	N = k
	O = k
d:
	ax = m.G1
	if ax == 2 {
		goto e
	}
	o = k
f:
	aE = m.G1
	if aE == 0 {
		goto g
	}
	j = u
	p = v
	b = L
	w = N
	q = O
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	r = p
	s = w
j:
	aK = m.G1
	U = 0
	if base.B2i32(aK == U)|base.B2i32(o == U) != 0 {
		goto k
	}
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	Y = r
	Z = h
n:
	aa = Y
	ab = Z
	x = s
o:
	aN = m.G1
	if aN != 0 {
		goto p
	}
	y = base.B2i32(i == 0)
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	t = y
	A = ab
s:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	B = t
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	C = g
	D = A
	E = i
w:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
y:
	aZ = m.G1
	if aZ == 0 {
		goto z
	}
a:
	a1 = m.G1
	if a1 == 0 {
		goto A
	}
B:
	m.StepsLeft = f
	return
c:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 44
	al = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	au = *(*int32)(unsafe.Add(a, uint32(c)+36))
	av = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = am
	d = aw
	l = an
	u = ao
	v = ap
	h = aq
	i = ar
	n = as
	L = at
	N = au
	O = av
	goto d
b:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = K
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = q
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 44
	m.StepsLeft = f
	return
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	o = aD
	goto f
g:
	aF = m.G0
	P = aF - 48
	m.G0 = P
	aG = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Q = u & v
	R = *(*int32)(unsafe.Add(a, uint32(h+4)))
	j = Q
	p = base.B2i32(Q&R == 0)
	b = P
	w = R
	q = aG
	goto h
i:
	if p != 0 {
		aa = p
		ab = h
		x = w
		goto o
	}
	S = l << 2
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = S + aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	aJ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	r = S
	s = b + 4
	goto j
k:
	V = 0
	m.StepsLeft = f - 1
	Fn11509(m, s, h, V)
	a = m.M
	f = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		F = g
		G = r
		H = h
		I = i
		J = s
		K = V
		goto b
	}
	goto l
m:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = W - r
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	Y = X
	Z = W
	goto n
p:
	y = aa
	goto q
r:
	if y != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if ac != 0 {
		goto C
	}
	z = 0
D:
	t = z + 36
	A = z
	goto s
C:
	aP = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	z = aP
	goto D
t:
	m.StepsLeft = f - 1
	aR = Fn9434(m, t, i, b)
	a = m.M
	f = m.StepsLeft
	ad = 1
	aS = m.G1
	if aS == ad {
		F = g
		G = t
		H = A
		I = i
		J = x
		K = ad
		goto b
	}
	B = aR
	goto u
v:
	if B == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	aU = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if aU&j == 0 {
		goto a
	}
	af = l << 2
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af + aV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	aW = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	C = b + 4
	D = ae
	E = af
	goto w
x:
	m.StepsLeft = f - 1
	Fn11509(m, C, D, 0)
	a = m.M
	f = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		F = C
		G = B
		H = D
		I = E
		J = x
		K = 2
		goto b
	}
	goto y
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 - E
	goto a
A:
	m.G0 = b + 48
	goto B
}
func Fn12036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aj, ak, al, am, an, c, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, e, k, J, f, L, i, ab, ac, Y, l, n, o, aA int32
	var aB, aC, aD, aE, aF, aG, j, aH, aI, ad, N, g, aJ, ae, af, O int32
	var Z, K, aK, p, aL, aM, aN, P, Q, R, S, aO, ag, aP, T, U int32
	var V, W, aQ, X, q, r, s, t, u, aR, ah, aS, aT, ai, aU, aa int32
	var aV, aW, v, w, x, y, aX, aY, aZ, a0, a1, a2, a3, a4, a5, z int32
	var A, B, C, D, E, F, G, H, I, a6, a7, a8, a9, ba, bb, d int32
	var bc, bd, be int32
	var bf int64
	h = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	e = l0
	k = l1
	J = l2
	f = l3
	L = l4
	i = l5
	ab = h
	ac = h
	Y = h
	l = h
	n = h
	o = h
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	j = h
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	N = ab
	g = ac
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	O = J
	Z = N
	K = Y
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	P = Z
	Q = l
	R = n
	S = o
n:
	aO = m.G1
	ag = 0
	if base.B2i32(aO == ag)|base.B2i32(j == ag) != 0 {
		goto o
	}
p:
	T = P
	U = Q
	V = R
	W = S
b:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
r:
	X = O
	q = T
	r = K
	s = U
	t = V
	u = W
s:
	aR = m.G1
	if X != 0 {
		goto t
	}
	ah = 1
u:
	if ah == 0 {
		goto c
	}
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	aa = X
w:
	aV = m.G1
	if aV == 0 {
		goto x
	}
	v = e
	w = aa
	x = f
	y = i
y:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
A:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
E:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(j == 5) != 0 {
		goto F
	}
c:
	a5 = m.G1
	if a5 == 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 48
	an = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+44))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = ao
	k = az
	J = ap
	f = aq
	L = ar
	i = as
	ab = at
	ac = au
	Y = av
	l = aw
	n = ax
	o = ay
	goto f
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = I
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = H
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 48
	m.StepsLeft = b
	return
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	j = aG
	goto h
i:
	aI = m.G0
	ad = aI - 16
	m.G0 = ad
	N = J & 4
	g = ad
	goto j
k:
	if N != 0 {
		af = N
		goto d
	}
	ae = base.B2i32(127 < uint32(i))
	if 127 < uint32(i) {
		af = ae
		goto d
	}
	X = J & 8
	q = ae
	r = Y
	s = l
	t = n
	u = o
	goto s
d:
	O = J & 8
	Z = af
	K = e + 456
	goto l
m:
	if O != 0 {
		T = Z
		U = l
		V = n
		W = o
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	if p == 0 {
		T = p
		U = l
		V = n
		W = o
		goto b
	}
	if p == 27883920 {
		T = p
		U = l
		V = n
		W = o
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p+9))))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e+172)))
	bf = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = bf
	P = f - aN
	Q = e + 4
	R = e + 276
	S = L - f
	goto n
o:
	m.StepsLeft = b - 1
	Fn11688(m, Q, R, P, S, 187, g)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		z = e
		A = O
		B = f
		C = i
		D = P
		E = K
		F = Q
		G = R
		H = S
		I = 0
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(K))) = 27883920
	goto r
t:
	ah = aR
	goto u
v:
	m.StepsLeft = b - 1
	aT = Fn11641(m, k, i)
	a = m.M
	b = m.StepsLeft
	ai = 1
	aU = m.G1
	if aU == ai {
		z = e
		A = X
		B = f
		C = i
		D = q
		E = r
		F = s
		G = t
		H = u
		I = ai
		goto a
	}
	aa = aT
	goto w
x:
	if aa != 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e+172)))
	v = f - aW
	w = e + 4
	x = L - f
	y = e + 276
	goto y
z:
	m.StepsLeft = b - 1
	Fn11682(m, w, y, v, x, 83)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		z = v
		A = w
		B = x
		C = y
		D = q
		E = r
		F = s
		G = t
		H = u
		I = 2
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn11636(m, k, 239)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		z = v
		A = w
		B = x
		C = y
		D = q
		E = r
		F = s
		G = t
		H = u
		I = 3
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn11636(m, k, 191)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		z = v
		A = w
		B = x
		C = y
		D = q
		E = r
		F = s
		G = t
		H = u
		I = 4
		goto a
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn11636(m, k, 189)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		z = v
		A = w
		B = x
		C = y
		D = q
		E = r
		F = s
		G = t
		H = u
		I = 5
		goto a
	}
	goto c
G:
	m.G0 = g + 16
	goto H
}
func Fn12067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a5, a6, a7, a8, a9, g, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var c, h, e, av, aw, S, T, U, V, bj, bk, bl, bm, bn, bo, bp int32
	var v, bq, br, ax, bs, w, d, bt, ay, bu, az, bv, aA, aB, bw, bx int32
	var x, y, z, l, n, by, aC, W, bz, bA, bB, bC, bD, p, bE, bF int32
	var bG, bH, bI, bJ, A, X, Y, Z, B, aD, bK, bL, bM, bN, bO, bP int32
	var bQ, aE, bR, aF, o, aG, bS, bT, aa, aH, aI, C, bU, aJ, bV, bW int32
	var aK, j, bX, bY, bZ, b0, b1, b2, b3, b4, q, b5, b6, b7, aL, b8 int32
	var f, b9, aM, ca, r, s, cb, aN, aO, aP, ab, cc, cd, ce, D, E int32
	var F, G, cf, aQ, cg, aR, aS, aT, aU, ch, ac, ad, ae, af, ag, ah int32
	var ai, aj, ci, aV, cj, ck, cl, cm, cn, co, cp, aW, cq, cr, cs, ct int32
	var cu, cv, cw, aX, cx, cy, t, ak, cz, aY, cA, cB, cC, cD, cE, cF int32
	var cG, cH, aZ, cI, cJ, cK, cL, cM, cN, cO, al, am, an, ao, ap, aq int32
	var ar, as, cP, a0, cQ, cR, cS, cT, cU, cV, cW, a1, cX, cY, cZ, c0 int32
	var c1, c2, c3, a2, c4, c5, u, at, c6, a3, c7, c8, c9, da, db, dc int32
	var dd, de, a4, df, dg, dh, di, dj, dk, dl, H, I, J, K, L, N int32
	var O, P, Q, dm, dn, do, dp, dq, dr, i, ds, dt, du int32
	var R, dv, dw, dx, dy, au int64
	_, _ = cA, c7
	k = 0
	a5 = m.G1
	if a5 == 2 {
		goto e
	}
	c = l0
	h = l1
	e = l2
	av = k
	aw = k
	S = k
	T = k
	U = k
	V = k
f:
	bj = m.G1
	if bj == 2 {
		goto g
	}
	v = k
h:
	bq = m.G1
	if bq == 0 {
		goto i
	}
	w = av
	d = aw
j:
	bt = m.G1
	if bt == 0 {
		goto k
	}
	x = w
	y = S
	z = T
	l = U
	n = V
l:
	by = m.G1
	aC = 0
	if base.B2i32(by == aC)|base.B2i32(v == aC) != 0 {
		goto m
	}
	f = x
n:
	b9 = m.G1
	if b9 == 0 {
		goto o
	}
	r = y
	s = z
p:
	cb = m.G1
	if cb == 0 {
		goto q
	}
	D = c
	E = h
	F = e
	G = r
r:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(v == 1) != 0 {
		goto s
	}
t:
	aR = D
	aS = E
	aT = F
	aU = G
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	ac = aR
	ad = aS
	ae = aT
	af = f
	ag = aU
	ah = s
	ai = l
	aj = n
w:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(v == 2) != 0 {
		goto x
	}
y:
	cO = m.G1
	if cO == 0 {
		goto z
	}
	al = ac
	am = ad
	an = ae
	ao = af
	ap = ag
	aq = ah
	ar = ai
	as = aj
b:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(v == 3) != 0 {
		goto A
	}
B:
	dl = m.G1
	if dl == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 36
	a9 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	be = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ba
	h = bi
	e = bb
	av = bc
	aw = bd
	S = be
	T = bf
	U = bg
	V = bh
	goto f
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = Q
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = P
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 36
	m.StepsLeft = b
	return 0
g:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	v = bp
	goto h
i:
	br = m.G0
	ax = br - 48
	m.G0 = ax
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	w = base.B2i32(bs != 72)
	d = ax
	goto j
k:
	if w != 0 {
		ac = c
		ad = h
		ae = e
		af = w
		ag = S
		ah = T
		ai = U
		aj = V
		goto w
	}
	ay = c + 28
	bu = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bu + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	bv = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aA = e + 4
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bv - aB
	bw = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aB - bw
	R = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = R
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = R
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	dv = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dv
	x = az
	y = bx
	z = aA
	l = h | 2
	n = d + 16
	goto l
m:
	W = 0
	bz = m.G1
	if bz == 2 {
		goto D
	}
	A = y
	X = x
	Y = l
	Z = n
	B = d
	aD = W
E:
	bK = m.G1
	if bK == 2 {
		goto F
	}
	aE = W
G:
	bR = m.G1
	if bR == 0 {
		goto H
	}
	o = aD
	aG = W
I:
	bS = m.G1
	if bS == 0 {
		goto J
	}
K:
	bU = m.G1
	aJ = 0
	if base.B2i32(bU == aJ)|base.B2i32(aE == aJ) != 0 {
		goto L
	}
	aK = o
M:
	j = aK
N:
	bX = m.G1
	if bX == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b8 = m.G1
	if b8 == 1 {
		H = c
		I = h
		J = e
		K = x
		L = y
		N = z
		O = l
		P = n
		Q = 0
		goto a
	}
	f = aL
	goto n
D:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 24
	bD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	A = bE
	X = bJ
	Y = bF
	Z = bG
	B = bH
	aD = bI
	goto E
P:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 24
	aL = 0
	goto c
F:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aE = bQ
	goto G
H:
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	o = aF
	aG = base.B2i32(aF == 0)
	goto I
J:
	if aG != 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aH = bT - aa
	aI = o + aa
	C = (-12 - aI) & 3
	if uint32(aH) < uint32(C) {
		goto d
	}
	if !(uint32(aH-C) < 32) {
		*(*int32)(unsafe.Add(a, uint32(o+8))) = C + aa + 32
		j = C + (aI + 12)
		goto N
	}
d:
	goto K
L:
	m.StepsLeft = b - 1
	bV = Fn11616(m, A, 32, 4)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto P
	}
	aK = bV
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = X
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(Y)
	bY = 83
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bY)
	dw = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dy
	aL = j
	goto c
o:
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	ca = *(*int32)(unsafe.Add(a, uint32(c+408)))
	r = base.B2i32(aM != ca)
	s = aM
	goto p
q:
	if r == 0 {
		goto Q
	}
	if base.I32_popcnt(h) != 1 {
		al = c
		am = h
		an = e
		ao = f
		ap = r
		aq = s
		ar = l
		as = n
		goto b
	}
	ab = base.I32_ctz(h) - 2
	if 4 <= uint32(ab) {
		al = c
		am = ab
		an = e
		ao = f
		ap = r
		aq = s
		ar = l
		as = n
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[95])))
	cd = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ce
	E = cc
	F = cd
	G = f + 16
	goto r
Q:
	au = *(*int64)(unsafe.Add(a, uint32(c+400)))
	*(*int64)(unsafe.Add(a, uint32(f+24))) = au
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aN
	if uint64(au) < 4294967296 {
		goto R
	}
	aO = 2
S:
	if au == 0 {
		goto T
	}
	aP = aO
U:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aP
	aR = c
	aS = h
	aT = e
	aU = r
	goto u
R:
	aO = 1
	goto S
T:
	aP = aN
	goto U
s:
	m.StepsLeft = b - 1
	Fn11956(m, D, G, E, s, F)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cg = m.G1
	if cg == aQ {
		H = D
		I = E
		J = F
		K = f
		L = G
		N = s
		O = l
		P = n
		Q = aQ
		goto a
	}
	goto t
v:
	m.G0 = d + 48
	m.StepsLeft = b
	return f
x:
	aV = 0
	cj = m.G1
	if cj == 2 {
		goto V
	}
	aW = aV
W:
	cq = m.G1
	if cq == 2 {
		goto X
	}
	aX = aV
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
	ak = aW
aa:
	cz = m.G1
	aY = 0
	if base.B2i32(cz == aY)|base.B2i32(aX == aY) != 0 {
		goto ab
	}
ac:
	cC = m.G1
	if cC == 0 {
		goto ad
	}
ae:
	cN = m.G1
	if cN == 1 {
		H = ac
		I = ad
		J = ae
		K = af
		L = ag
		N = ah
		O = ai
		P = aj
		Q = 2
		goto a
	}
	goto y
V:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aW = cp
	goto W
af:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + aZ
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ak
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + aZ
	goto ae
X:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aX = cw
	goto Y
Z:
	cy = m.G0
	t = cy - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 4773
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 25259909
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 25299373
	*(*int32)(unsafe.Add(a, uint32(t))) = 25312167
	ak = t
	goto aa
ab:
	m.StepsLeft = b - 1
	cA = Fn12680(m, 28479440, 25402732, ak)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto af
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a0 = 0
	cQ = m.G1
	if cQ == 2 {
		goto ag
	}
	a1 = a0
ah:
	cX = m.G1
	if cX == 2 {
		goto ai
	}
	a2 = a0
aj:
	c4 = m.G1
	if c4 == 0 {
		goto ak
	}
	at = a1
al:
	c6 = m.G1
	a3 = 0
	if base.B2i32(c6 == a3)|base.B2i32(a2 == a3) != 0 {
		goto am
	}
an:
	c9 = m.G1
	if c9 == 0 {
		goto ao
	}
ap:
	dk = m.G1
	if dk == 1 {
		H = al
		I = am
		J = an
		K = ao
		L = ap
		N = aq
		O = ar
		P = as
		Q = 3
		goto a
	}
	goto B
ag:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a1 = cW
	goto ah
aq:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + a4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = at
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + a4
	goto ap
ai:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a2 = c3
	goto aj
ak:
	c5 = m.G0
	u = c5 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 4793
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 25259909
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 25299373
	*(*int32)(unsafe.Add(a, uint32(u))) = 25373835
	at = u
	goto al
am:
	m.StepsLeft = b - 1
	c7 = Fn12680(m, 28479440, 25402732, at)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aq
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aB, aC, aD, aE, aF, f, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, A, d, S, k, l, T, U, V, af, W, X, Y, aS int32
	var aT, aU, aV, aW, aX, aY, n, aZ, a0, ag, B, e, a1, a2, a3, a4 int32
	var a5, o, C, D, p, E, a6, ah, ai, a7, a8, a9, ba, bb, aj, bc int32
	var bd, F, G, be, bf, bg, bh, bi, bj, bk, ak, bl, bm, al, am, bn int32
	var an, bo, bp, bq, ao, br, ap, bs, bt, bu, bv, bw, bx, aq, by, bz int32
	var bA, bB, bC, H, I, J, K, bD, ar, bE, as, L, Z, aa, N, bF int32
	var bG, at, q, bH, bI, bJ, bK, bL, O, P, Q, R, bM, bN, bO, bP int32
	var ab, ac, bQ, bR, bS, ad, bT, bU, bV, b, r, au, bW, bX, av, aw int32
	var bY, bZ, b0, ax, b1, b2, ay, b3, ae, b4, b5, az, b6, b7, b8, b9 int32
	var ca, cb, i, h, aA, s, t, u, v, w, x, y, z, cc, cd, ce int32
	var cf, cg, ch, g, ci, cj, ck int32
	var cl, cm int64
	j = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	A = l0
	d = l1
	S = l2
	k = l3
	l = l4
	T = l5
	U = l6
	V = j
	af = j
	W = j
	X = j
	Y = j
h:
	aS = m.G1
	if aS == 2 {
		goto i
	}
	n = j
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	B = S
	e = af
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	o = B
	C = V
	D = W
	p = X
	E = Y
n:
	a6 = m.G1
	ah = 0
	if base.B2i32(a6 == ah)|base.B2i32(n == ah) != 0 {
		goto o
	}
p:
	bC = m.G1
	if bC == 0 {
		goto q
	}
	H = o
	I = C
	J = D
	K = E
r:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	as = H
	L = I
	Z = J
	aa = p
	N = K
u:
	bF = m.G1
	if bF == 0 {
		goto v
	}
	q = as
w:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
y:
	bJ = m.G1
	if bJ == 0 {
		goto z
	}
	O = k
	P = l
	Q = Z
	R = aa
A:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(n == 3) != 0 {
		goto B
	}
C:
	bO = m.G1
	if bO == 0 {
		goto D
	}
	ab = O
	ac = P
E:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(n == 4) != 0 {
		goto F
	}
	ad = d
G:
	bT = m.G1
	if bT == 0 {
		goto H
	}
I:
	m.StepsLeft = c
	return
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 48
	aF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+44))
	A = aG
	d = aH
	S = aI
	k = aJ
	l = aK
	T = aL
	U = aM
	V = aR
	af = aN
	W = aO
	X = aP
	Y = aQ
	goto h
c:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = z
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = v
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 48
	m.StepsLeft = c
	return
i:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	n = aY
	goto j
k:
	a0 = m.G0
	ag = a0 - 32
	m.G0 = ag
	B = base.B2i32(uint32(S) < 47)
	e = ag
	goto l
m:
	if B != 0 {
		as = B
		L = V
		Z = W
		aa = X
		N = Y
		goto u
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d+204)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d+196)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+200)))
	o = a5
	C = a4
	D = a2
	p = a3
	E = e + 16
	goto n
o:
	ai = 0
	a7 = m.G1
	if a7 == 2 {
		goto J
	}
	F = E
	G = C
K:
	be = m.G1
	if be == 2 {
		goto L
	}
	ak = ai
M:
	bl = m.G1
	bm = m.G1
	if bm != 0 {
		goto N
	}
	al = base.B2i32(4294967125 < uint32(G-171))
O:
	if al != 0 {
		goto P
	}
	am = 1
Q:
	if am != 0 {
		goto R
	}
S:
	bq = m.G1
	if bq == 0 {
		goto T
	}
e:
	bB = m.G1
	if bB == 1 {
		s = o
		t = k
		u = l
		v = C
		w = D
		x = p
		y = E
		z = 0
		goto c
	}
	goto p
J:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 8
	bb = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(aj)))
	bd = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	F = bc
	G = bd
	goto K
U:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = G
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 8
	goto e
L:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ak = bk
	goto M
N:
	al = ai
	goto O
P:
	am = bl
	goto Q
R:
	bn = m.G1
	an = 0
	if base.B2i32(bn == an)|base.B2i32(ak == an) != 0 {
		goto V
	}
W:
	bp = m.G1
	if bp == 0 {
		goto X
	}
	goto S
V:
	m.StepsLeft = c - 1
	Fn12590(m, 25373835, 25299046, 723, 25249551)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto U
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ao = G << 1
	br = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+uint32(_consts[96]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+uint32(_consts[97]))))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = br - ap
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + 27892848
	goto e
q:
	cl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cl
	H = p - o
	I = d + 276
	J = o - D
	K = d + 4
	goto r
s:
	m.StepsLeft = c - 1
	Fn11688(m, K, I, J, H, 281, e)
	a = m.M
	c = m.StepsLeft
	ar = 1
	bE = m.G1
	if bE == ar {
		s = H
		t = k
		u = l
		v = I
		w = J
		x = p
		y = K
		z = ar
		goto c
	}
	goto t
v:
	bG = *(*int32)(unsafe.Add(a, uint32(d+204)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bG
	at = d + 196
	cm = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cm
	q = at
	goto w
x:
	m.StepsLeft = c - 1
	Fn11987(m, d)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		s = q
		t = k
		u = l
		v = L
		w = Z
		x = aa
		y = N
		z = 2
		goto c
	}
	goto y
z:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(bK*12)+uint32(_consts[98])))
	O = k & 4
	P = (l + 1) & 65535
	Q = e + 8
	R = bL
	goto A
B:
	m.StepsLeft = c - 1
	Fn12027(m, Q, d, R, O, 282, P)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		s = q
		t = O
		u = P
		v = L
		w = Q
		x = R
		y = N
		z = 3
		goto c
	}
	goto C
D:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = e + 16
	ac = bP
	goto E
F:
	m.StepsLeft = c - 1
	bR = Fn12181(m, d, ab, ac, T, U)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		s = q
		t = ab
		u = ac
		v = L
		w = Q
		x = R
		y = N
		z = 4
		goto c
	}
	ad = bR
	goto G
H:
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU*12)+uint32(_consts[99])))
	if 9 <= uint32(bV) {
		goto Y
	}
Z:
	aA = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	m.G0 = e + 32
	goto I
Y:
	b = ad
	r = 0
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	switch au - 107 {
	case 0:
		goto ab
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 37, 38, 39, 40, 41, 42, 43, 44:
		i = r
		goto b
	case 22:
		goto ac
	case 26:
		goto ad
	case 36:
		goto ae
	case 45:
		goto af
	default:
	}
	switch au - 17 {
	case 0:
		goto ag
	default:
		i = r
	case 2:
		goto ah
	}
b:
	h = i
a:
	if h != 0 {
		aA = 2
		goto aa
	}
	goto Z
ad:
	cb = *(*int32)(unsafe.Add(a, uint32(b+24)))
	i = base.B2i32(cb != 0)
	goto b
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(b+16)))
	b = ca
	goto f
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if b8 != 0 {
		i = r
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	h = base.B2i32(b9 != 0)
	goto a
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if b5 != 0 {
		i = r
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if az == 0 {
		goto ai
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	h = base.B2i32(b7 != 14)
	goto a
ah:
	av = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if av != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if aw != 0 {
		goto aj
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if bZ == 0 {
		goto d
	}
ak:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if b0&16 != 0 {
		goto d
	}
	ax = 1
	b1 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if b1 == 0 {
		i = ax
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if b2 != 0 {
		i = ax
		goto b
	}
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ay == 0 {
		goto al
	}
	if av != 0 {
		goto am
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if b3 != 0 {
		goto an
	}
	ae = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if b4 == ae {
		b = ay
		r = ae
		goto f
	}
	i = ae
	goto b
ab:
	bX = *(*int32)(unsafe.Add(a, uint32(b+16)))
	h = base.B2i32(bX != 0)
	goto a
ag:
	bW = *(*int32)(unsafe.Add(a, uint32(b+16)))
	h = base.B2i32(bW != 0)
	goto a
aj:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if bY == 12 {
		goto ak
	}
	goto d
al:
	h = 0
	goto a
am:
	h = 0
	goto a
an:
	h = 0
	goto a
ai:
	b6 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	h = base.B2i32(b6 != 0)
	goto a
}
func Fn12127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aN, aO, aP, aQ, aR, e, aS, aT, aU, aV, aW, aX, aY, aZ, c int32
	var d, f, ac, ad, l, L, ae, a0, a1, a2, a3, a4, a5, a6, n, a7 int32
	var a8, af, ag, j, N, g, a9, ba, O, P, ah, ai, v, Q, R, bb int32
	var bc, bd, o, p, q, r, be, aj, bf, bg, ak, al, am, an, bh, ao int32
	var k, S, bi, ap, w, s, aq, T, ar, bj, as, at, U, au, x, y int32
	var z, A, bk, av, bl, V, W, X, Y, bm, bn, aw, t, ax, Z, aa int32
	var bo, B, bp, ay, az, u, C, D, bq, E, br, bs, aA, bt, aB, aC int32
	var aD, aE, bu, aF, bv, bw, bx, by, bz, bA, bB, aG, bC, bD, bE, bF int32
	var bG, bH, bI, aH, bJ, bK, ab, bL, aI, aJ, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, aK, bU, bV, bW, bX, bY, bZ, b0, F, G, H, I, J, K int32
	var b1, b2, b3, b4, b5, b6, h, b7, b8, b9 int32
	var ca, aL, aM, cb int64
	_ = bM
	i = 0
	aN = m.G1
	if aN == 2 {
		goto c
	}
	c = l0
	d = l1
	f = l2
	ac = i
	ad = i
	l = i
	L = i
	ae = i
d:
	a0 = m.G1
	if a0 == 2 {
		goto e
	}
	n = i
f:
	a7 = m.G1
	if a7 == 0 {
		goto g
	}
	j = ac
	N = ad
	g = ae
h:
	a9 = m.G1
	if a9 == 0 {
		goto i
	}
	v = j
	Q = N
	R = L
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	o = v
	p = Q
	q = l
	r = R
l:
	be = m.G1
	aj = 0
	if base.B2i32(be == aj)|base.B2i32(n == aj) != 0 {
		goto m
	}
n:
	bg = m.G1
	if bg == 0 {
		V = o
		W = p
		X = q
		Y = r
		goto b
	}
	ak = o
	al = p
	am = q
	an = r
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	x = ak
	y = al
	z = am
	A = an
q:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	V = x
	W = y
	X = z
	Y = A
b:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	aw = V
u:
	t = aw
	ax = W
	Z = X
	aa = Y
v:
	bo = m.G1
	if bo != 0 {
		goto w
	}
	B = base.B2i32(t == -1)
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	u = B
	C = Z
	D = aa
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	E = c
B:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
D:
	aA = E
E:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	aB = aA
	aC = u
	aD = C
	aE = D
G:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
I:
	b0 = m.G1
	if b0 == 0 {
		goto J
	}
	m.StepsLeft = b
	return
c:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c = aS
	d = aT
	f = aU
	ac = aV
	ad = aW
	l = aZ
	L = aX
	ae = aY
	goto d
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = K
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = I
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 32
	m.StepsLeft = b
	return
e:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	n = a6
	goto f
g:
	a8 = m.G0
	af = a8 - 16
	m.G0 = af
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	j = ag
	N = base.B2i32(ag == 140)
	g = af
	goto h
i:
	if N == 0 {
		goto K
	}
L:
	O = d + 8
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto M
	}
	v = base.B2i32(j != 140)
	Q = O
	R = P
	goto j
K:
	ba = base.B2i32(j != 71)
	if j != 71 {
		V = j
		W = ba
		X = l
		Y = L
		goto b
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	ah = d + 12
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	t = ai
	ax = ah
	Z = l
	aa = P
	goto v
k:
	if v != 0 {
		ak = v
		al = Q
		am = l
		an = R
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(f+12)))
	o = c + 4
	p = c + 276
	q = bd
	r = bc
	goto l
m:
	m.StepsLeft = b - 1
	Fn11682(m, o, p, r, q, 191)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		F = c
		G = o
		H = p
		I = q
		J = r
		K = 0
		goto a
	}
	goto n
p:
	ao = *(*int32)(unsafe.Add(a, uint32(c+204)))
	k = *(*int32)(unsafe.Add(a, uint32(c+200)))
	S = ao - k
	bi = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if k == ao {
		goto N
	}
	ap = 0
	w = k
	s = S
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) < 8 {
		goto P
	}
	aq = 8
	ca = *(*int64)(unsafe.Add(a, uint32(w)))
	aL = ca ^ base.I64_extend_i32_u(ap)*72340172838076673
	aM = -9187201950435737472
	if (72340172838076672-aL|aL)&aM == aM {
		w = w + aq
		s = s - aq
		goto O
	}
Q:
	T = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = T + w
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bj == ap {
		at = ar
		goto S
	}
	as = T + 1
	if s != as {
		T = as
		goto R
	}
T:
	at = 0
S:
	U = at
U:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	if U != 0 {
		goto V
	}
	au = S
W:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = au
	cb = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = cb
	x = c + 4
	y = S
	z = k - bi
	A = c + 276
	goto q
N:
	U = 0
	goto U
P:
	if s == 0 {
		goto T
	}
	goto Q
V:
	au = U - k
	goto W
r:
	m.StepsLeft = b - 1
	Fn11688(m, x, A, z, y, 192, g)
	a = m.M
	b = m.StepsLeft
	av = 1
	bl = m.G1
	if bl == av {
		F = c
		G = x
		H = y
		I = z
		J = A
		K = av
		goto a
	}
	goto s
t:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = bn
	goto u
w:
	B = ax
	goto x
y:
	if B != 0 {
		aB = c
		aC = B
		aD = Z
		aE = aa
		goto G
	}
	ay = d + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	u = az
	C = base.B2i32(az&31 == 0)
	D = ay
	goto z
A:
	if C != 0 {
		E = c + 156
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(D))) = u + 4
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	aA = c
	goto E
C:
	m.StepsLeft = b - 1
	Fn11724(m, E, d, f)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		F = E
		G = t
		H = u
		I = C
		J = D
		K = 2
		goto a
	}
	goto D
F:
	m.G0 = g + 16
	m.StepsLeft = b
	return
H:
	aF = 0
	bv = m.G1
	if bv == 2 {
		goto X
	}
	aG = aF
Y:
	bC = m.G1
	if bC == 2 {
		goto Z
	}
	aH = aF
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
	ab = aG
ac:
	bL = m.G1
	aI = 0
	if base.B2i32(bL == aI)|base.B2i32(aH == aI) != 0 {
		goto ad
	}
ae:
	bO = m.G1
	if bO == 0 {
		goto af
	}
ag:
	bZ = m.G1
	if bZ == 1 {
		F = aB
		G = t
		H = aC
		I = aD
		J = aE
		K = 3
		goto a
	}
	goto I
X:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aG = bB
	goto Y
ah:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + aK
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ab
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + aK
	goto ag
Z:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aH = bI
	goto aa
ab:
	bK = *(*int32)(unsafe.Add(a, _consts[100]))
	ab = bK
	goto ac
ad:
	aJ = 1
	m.StepsLeft = b - 1
	bM = Fn12686(m, 25393853, 33, aJ, ab)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == aJ {
		goto ah
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
