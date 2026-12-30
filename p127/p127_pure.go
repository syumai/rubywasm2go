package p127

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p117"
	"math"
	"unsafe"
)

func Fn202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if J == 25588944 {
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
	Fn5088(m, q, 25588944)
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
	S = 190
	T = x
	U = 191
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
	m.StepsLeft = c - 1
	aw = Fn11105(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aw
	W = aw
	X = V
	goto L
M:
	m.StepsLeft = c - 1
	bt = Fn5265(m, W, S, T, U, z)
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
	Fn5089(m, s, 25258620)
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
func Fn499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 float64, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var t, ag, ah, ai, aj, ak, b, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, o, f, u, v, d, w, x, y, z, A int32
	var B, C, D, E, F, aA, aB, aC, aD, aE, aF, aG, p, aH, W, G int32
	var aI, aJ, aK, aL, aM, k, aN, aO, aP, aQ, aR, H, I, q, X, Y int32
	var aS, aT, aU, aV, aW, aX, aY, Z, aZ, a0, J, aa, a1, a2, a3, K int32
	var L, a4, ab, a5, a6, ac, a7, a8, a9, ba, bb, bc, bd, l, be, bf int32
	var bg, ad, bh, h, bi, ae, bj, bk, N, bl, bm, bn, i, g, n, r int32
	var bo, bp, af, bq, br, bs, bt, bu, j, O, s, bv, bw, bx, by, P int32
	var Q, R, S, T, U, bz, bA, bB, bC, bD, bE, c, bF, bG, bH int32
	var bI, V float64
	t = 0
	ag = m.G1
	if ag == 2 {
		goto g
	}
	o = l0
	f = l1
	u = l2
	v = l3
	d = l4
	w = l5
	V = l6
	x = l7
	y = l8
	z = l9
	A = l10
	B = l11
	C = l12
	D = l13
	E = t
	F = t
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	p = t
j:
	aH = m.G1
	W = 0
	if base.B2i32(aH == W)|base.B2i32(p == W) != 0 {
		goto k
	}
	h = E
l:
	bi = m.G1
	if bi == 0 {
		goto m
	}
	g = o
	n = f
	r = F
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
p:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
c:
	br = m.G1
	if br == 0 {
		goto r
	}
	O = n
	s = d
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
u:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
d:
	by = m.G1
	if by == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 68
	ak = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = al
	f = az
	u = am
	v = an
	d = ao
	w = ap
	V = bI
	x = aq
	y = ar
	z = as
	A = at
	B = au
	C = av
	D = aw
	E = ax
	F = ay
	goto h
e:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = U
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = T
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 68
	m.StepsLeft = e
	return 0
i:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	p = aG
	goto j
k:
	G = 0
	aI = m.G1
	if aI == 2 {
		goto x
	}
	H = o
	I = 36
	q = 25600836
	X = G
	Y = G
y:
	aS = m.G1
	if aS == 2 {
		goto z
	}
	Z = G
A:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
	K = X
	L = Y
C:
	a4 = m.G1
	ab = 0
	if base.B2i32(a4 == ab)|base.B2i32(Z == ab) != 0 {
		goto D
	}
	ac = q
E:
	a7 = m.G1
	if a7 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bh = m.G1
	if bh == 1 {
		P = o
		Q = f
		R = d
		S = E
		T = F
		U = 0
		goto e
	}
	h = ad
	goto l
x:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	H = aN
	I = aO
	q = aP
	X = aR
	Y = aQ
	goto y
G:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = K
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 20
	ad = 0
	goto f
z:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	Z = aY
	goto A
B:
	a0 = m.G0
	J = a0 - 16
	m.G0 = J
	m.StepsLeft = e - 1
	aa = Fn11105(m)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aa
	a1 = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+328)))
	K = a3
	L = J
	goto C
D:
	m.StepsLeft = e - 1
	a5 = Fn5625(m, K, H, I, q)
	a = m.M
	e = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto G
	}
	ac = a5
	goto E
F:
	m.G0 = L + 16
	ad = ac
	goto f
m:
	ae = h + 20
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bj&1 == 0 {
		goto H
	}
	N = ae
I:
	if f == 0 {
		i = f
		goto a
	}
	if f&3 != 0 {
		i = f
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if bl&31 != 15 {
		i = f
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if bm != 3 {
		i = f
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f+12)))
	i = bn
a:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = i
	g = N
	n = i
	r = base.B2i32(i == 0)
	goto n
H:
	bk = *(*int32)(unsafe.Add(a, uint32(ae)))
	N = bk
	goto I
o:
	if r != 0 {
		goto c
	}
	if n&3 != 0 {
		goto c
	}
	goto p
q:
	m.StepsLeft = e - 1
	Fn5618(m, h, n)
	a = m.M
	e = m.StepsLeft
	af = 1
	bq = m.G1
	if bq == af {
		P = g
		Q = n
		R = d
		S = h
		T = r
		U = af
		goto e
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	if d == 0 {
		j = d
		goto b
	}
	if d&3 != 0 {
		j = d
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs&31 != 15 {
		j = d
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bt != 3 {
		j = d
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	j = bu
b:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = j
	O = base.B2i32(j == 0)
	s = j
	goto s
t:
	if O != 0 {
		goto d
	}
	if s&3 != 0 {
		goto d
	}
	goto u
v:
	m.StepsLeft = e - 1
	Fn5618(m, h, s)
	a = m.M
	e = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		P = g
		Q = O
		R = s
		S = h
		T = r
		U = 2
		goto e
	}
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = w
	*(*float32)(unsafe.Add(a, uint32(g)+12)) = base.F32_demote_f64(V)
	*(*int32)(unsafe.Add(a, uint32(g))) = D | 128
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C | (z<<17 | y<<22 | A<<12 | B<<6)
	m.StepsLeft = e
	return h
}
func Fn651(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ad, ae, af, ag, ah, g, ai, aj, ak, al, am, an, ao, z, u int32
	var R, S, F, A, h, ap, aq, ar, as, at, au, av, i, aw, ax, G int32
	var c, e, ay, T, U, V, az, aA, W, aB, B, f, aC, H, aD, aE int32
	var I, aF, X, aG, Y, aH, C, J, l, aI, aJ, aK, d, aL, v, aM int32
	var aN, Z, aa, K, w, x, aO, D, L, N, aP, aQ, aR, ab, aS, ac int32
	var aT, y, aU, E, aV, aW, aX, O, P, Q, aY, aZ, a0, n, o, p int32
	var q, r, s, t, a1, a2, a3, a4, a5, a6, j, a7, a8, a9 int32
	k = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	z = l0
	u = l1
	R = k
	S = k
	F = k
	A = k
	h = k
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	i = k
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	c = R
	e = S
h:
	ay = m.G1
	T = 0
	if base.B2i32(ay == T)|base.B2i32(i == T) != 0 {
		goto i
	}
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	B = z
	f = F
l:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(i == 1) != 0 {
		goto m
	}
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	C = B
	J = u
	l = A
p:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(i == 2) != 0 {
		goto q
	}
	d = J
r:
	aL = m.G1
	if aL != 0 {
		goto s
	}
	v = d & 3
t:
	aM = m.G1
	if aM == 0 {
		goto u
	}
	K = v
	w = e
	x = h
v:
	aO = m.G1
	if aO == 0 {
		goto w
	}
	N = K
x:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(i == 3) != 0 {
		goto y
	}
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
	ab = N
B:
	aS = m.G1
	if aS == 0 {
		goto C
	}
	E = ab
D:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(i == 4) != 0 {
		goto E
	}
F:
	aX = m.G1
	if aX == 0 {
		goto G
	}
	O = E
	P = w
	Q = x
b:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(i == 5) != 0 {
		goto H
	}
I:
	a0 = m.G1
	if a0 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 28
	ah = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = *(*int32)(unsafe.Add(a, uint32(g)+20))
	an = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = ai
	u = ao
	R = aj
	S = ak
	F = al
	A = am
	h = an
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = t
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = s
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 28
	m.StepsLeft = b
	return 0
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	i = av
	goto f
g:
	ax = m.G0
	G = ax - 32
	m.G0 = G
	c = G
	e = G + 24
	goto h
i:
	U = 0
	V = 1
	m.StepsLeft = b - 1
	Fn633(m, e, z, U, V)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == V {
		n = z
		o = u
		p = e
		q = F
		r = A
		s = h
		t = U
		goto a
	}
	goto j
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB
	B = c + 24
	f = W
	goto l
m:
	H = 1
	m.StepsLeft = b - 1
	Fn633(m, B, u, 0, H)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == H {
		n = B
		o = u
		p = e
		q = f
		r = A
		s = h
		t = H
		goto a
	}
	goto n
o:
	I = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Y = 9
	aH = base.I32_div_u_s((X+aG)*Y+8, Y)
	C = aH
	J = X
	l = I
	goto p
q:
	m.StepsLeft = b - 1
	aJ = Fn634(m, C)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		n = C
		o = J
		p = e
		q = f
		r = l
		s = h
		t = 2
		goto a
	}
	d = aJ
	goto r
s:
	v = C
	goto t
u:
	if v != 0 {
		O = v
		P = e
		Q = h
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if aN&31 != 12 {
		O = v
		P = e
		Q = h
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = Z & -2
	K = aa
	w = aa
	x = Z
	goto v
w:
	D = K
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 25612608 {
		ab = D
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if L != 0 {
		D = L
		goto K
	}
	N = L
	goto x
y:
	m.StepsLeft = b - 1
	Fn5088(m, w, 25612608)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		n = N
		o = d
		p = w
		q = f
		r = l
		s = x
		t = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ac = d + 20
	if x&1 == 0 {
		goto L
	}
	y = ac
M:
	aU = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+12)) = uint16(aU)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	E = y
	goto D
L:
	aT = *(*int32)(unsafe.Add(a, uint32(ac)))
	y = aT
	goto M
E:
	m.StepsLeft = b - 1
	Fn652(m, E, f, l)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		n = E
		o = d
		p = w
		q = f
		r = l
		s = x
		t = 4
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 8
	m.G0 = c + 32
	m.StepsLeft = b
	return d
H:
	m.StepsLeft = b - 1
	Fn5089(m, d, 25241863)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		n = O
		o = d
		p = P
		q = f
		r = l
		s = Q
		t = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bZ, b0, b1, b2, b3, h, b4, b5, b6, b7, b8, b9, ca, d, c int32
	var e, l, bb, bc, bd, cb, cc, cd, ce, cf, cg, ch, i, ci, cj, be int32
	var ck, g, f, n, cl, cm, bf, S, cn, co, cp, cq, cr, t, cs, ct int32
	var cu, cv, cw, T, U, u, bg, aw, cx, cy, cz, cA, cB, cC, cD, V int32
	var cE, cF, ax, v, cG, bh, cH, cI, W, cJ, cK, cL, w, X, cM, bi int32
	var cN, cO, bj, cP, ay, cQ, az, cR, cS, bk, cT, cU, cV, aA, aB, aC int32
	var aD, cW, cX, cY, cZ, c0, c1, x, c2, c3, c4, c5, c6, c7, Y, c8 int32
	var c9, da, db, dc, y, dd, de, df, dg, dh, Z, aa, z, bl, aE, di int32
	var dj, dk, dl, dm, dn, do, ab, dp, dq, aF, A, dr, bm, ds, dt, ac int32
	var du, dv, dw, B, ad, dx, bn, dy, dz, bo, dA, aG, dB, aH, dC, dD int32
	var bp, dE, dF, dG, aI, aJ, aK, aL, dH, dI, dJ, dK, dL, dM, C, dN int32
	var dO, dP, bq, dQ, dR, dS, ae, dT, dU, dV, dW, dX, D, dY, dZ, d0 int32
	var d1, d2, af, ag, E, br, aM, d3, d4, d5, d6, d7, d8, d9, ah, ea int32
	var eb, aN, F, ec, bs, ed, ee, ai, ef, eg, eh, G, aj, ei, bt, ej int32
	var ek, bu, el, aO, em, aP, en, eo, bv, ep, eq, er, aQ, aR, aS, aT int32
	var es, et, eu, ev, ew, ex, H, ey, ez, eA, eB, eC, eD, o, eE, eF int32
	var eG, eH, eI, I, eJ, eK, eL, eM, eN, aU, bw, bx, by, bz, eO, eP int32
	var eQ, eR, eS, eT, eU, aV, eV, eW, bA, eX, bB, aW, ak, al, J, bC int32
	var eY, eZ, e0, e1, e2, e3, bD, e4, e5, bE, am, e6, e7, bF, e8, p int32
	var e9, bG, bH, fa, fb, fc, fd, fe, ff, K, fg, fh, fi, bI, fj, j int32
	var fk, an, fl, aX, bJ, bK, aY, aZ, fm, ao, fn, fo, fp, fq, fr, L int32
	var fs, ft, fu, fv, fw, ap, aq, N, bL, a0, fx, fy, fz, fA, fB, fC int32
	var fD, ar, fE, fF, a1, O, fG, bM, fH, fI, as, fJ, fK, fL, P, at int32
	var fM, bN, fN, fO, bO, fP, a2, fQ, a3, fR, fS, bP, fT, fU, fV, a4 int32
	var a5, a6, a7, fW, fX, fY, fZ, f0, f1, Q, f2, f3, f4, f5, au, av int32
	var f6, bQ, bR, f7, bS, a8, bT, f8, bU, bV, a9, ba, f9, ga, gb, bW int32
	var gc, gd, bX, bY, ge, q, r, s, gf, gg, gh, gi, gj, gk, k, gl int32
	var gm, gn int32
	var gp, gq, gr, gs, gt int64
	_, _, _, _ = cT, dE, ep, fT
	R = 0
	bZ = m.G1
	if bZ == 2 {
		goto p
	}
	d = l0
	c = l1
	e = l2
	l = l3
	bb = R
	bc = R
	bd = R
q:
	cb = m.G1
	if cb == 2 {
		goto r
	}
	i = R
s:
	ci = m.G1
	if ci == 0 {
		goto t
	}
	g = bb
	f = bc
	n = bd
u:
	cl = m.G1
	if cl == 0 {
		goto v
	}
w:
	cm = m.G1
	bf = 0
	if base.B2i32(cm == bf)|base.B2i32(i == bf) != 0 {
		goto x
	}
y:
	c6 = m.G1
	if c6 == 0 {
		goto c
	}
z:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
B:
	dR = m.G1
	if dR == 0 {
		goto c
	}
C:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
E:
	eC = m.G1
	if eC == 0 {
		goto c
	}
F:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
	j = g
H:
	fk = m.G1
	if fk != 0 {
		goto I
	}
	an = base.B2i32(e == 0)
J:
	fl = m.G1
	if fl == 0 {
		goto K
	}
	aY = j
	aZ = an
L:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	au = aY
	av = aZ
d:
	f6 = m.G1
	if f6 == 0 {
		goto O
	}
	bQ = au
	bR = av
P:
	f7 = m.G1
	if f7 != 0 {
		goto Q
	}
	bS = 28
R:
	a8 = bS
	bT = bR
S:
	f8 = m.G1
	if f8 == 0 {
		goto T
	}
	a9 = a8
	ba = bT
U:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(i == 5) != 0 {
		goto V
	}
	bW = d
W:
	gc = m.G1
	if gc == 0 {
		goto X
	}
c:
	gd = m.G1
	if gd != 0 {
		goto Y
	}
	bX = c
Z:
	bY = bX
aa:
	ge = m.G1
	if ge == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 28
	b3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = b4
	c = ca
	e = b5
	l = b6
	bb = b7
	bc = b8
	bd = b9
	goto q
a:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = s
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = n
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 28
	m.StepsLeft = b
	return 0
r:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	i = ch
	goto s
t:
	cj = m.G0
	be = cj - 16
	m.G0 = be
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	g = 24
	f = int32(uint32(ck)>>8)&127 - 14
	n = be
	goto u
v:
	switch f {
	case 0, 1:
		bQ = g
		bR = f
		goto P
	case 2:
		goto z
	case 3:
		goto C
	default:
		goto F
	case 32:
		a8 = g
		bT = f
		goto S
	case 33:
	}
	goto w
x:
	S = 0
	cn = m.G1
	if cn == 2 {
		goto ac
	}
	T = d
	U = 25283591
	u = S
	bg = S
	aw = S
ad:
	cx = m.G1
	if cx == 2 {
		goto ae
	}
	V = S
af:
	cE = m.G1
	if cE == 0 {
		goto ag
	}
	v = bg
ah:
	cG = m.G1
	bh = 0
	if base.B2i32(cG == bh)|base.B2i32(V == bh) != 0 {
		goto ai
	}
	W = U
aj:
	cJ = m.G1
	if cJ == 0 {
		goto ak
	}
	w = u
	X = aw
al:
	cM = m.G1
	if w != 0 {
		goto am
	}
	bi = 1
an:
	if bi != 0 {
		goto ao
	}
	az = w
ap:
	cR = m.G1
	if cR == 0 {
		goto aq
	}
ar:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(V == 2) != 0 {
		goto as
	}
at:
	cV = m.G1
	if cV == 0 {
		goto au
	}
i:
	c5 = m.G1
	if c5 == 1 {
		q = g
		r = f
		s = 0
		goto a
	}
	goto y
ac:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 20
	cr = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	ct = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	T = cs
	U = cw
	u = ct
	bg = cu
	aw = cv
	goto ad
e:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aD
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(x))) = T
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aC
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 20
	goto i
ae:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	V = cD
	goto af
ag:
	cF = m.G0
	ax = cF - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = u
	v = ax
	goto ah
ai:
	m.StepsLeft = b - 1
	cH = Fn9377(m, U, u)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aA = U
		aB = u
		aC = aw
		aD = 0
		goto e
	}
	W = cH
	goto aj
ak:
	m.StepsLeft = b - 1
	cK = Fn1351(m, T)
	a = m.M
	b = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	w = cL
	X = cK
	goto al
am:
	bi = cM
	goto an
ao:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(V == 1) != 0 {
		goto av
	}
	ay = w
aw:
	cQ = m.G1
	if cQ == 0 {
		goto ax
	}
ay:
	az = ay
	goto ap
av:
	m.StepsLeft = b - 1
	cO = Fn9958(m, 25213041, 13)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cP = m.G1
	if cP == bj {
		aA = W
		aB = w
		aC = X
		aD = bj
		goto e
	}
	ay = cO
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[0])) = ay
	goto ay
aq:
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	goto ar
as:
	bk = 1
	m.StepsLeft = b - 1
	cT = Fn10846(m, X, az, bk, v)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == bk {
		aA = W
		aB = az
		aC = X
		aD = 2
		goto e
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn1302(m, T)
	a = m.M
	b = m.StepsLeft
	m.G0 = v + 16
	goto i
A:
	Y = 0
	c8 = m.G1
	if c8 == 2 {
		goto az
	}
	Z = d
	aa = 25313630
	z = Y
	bl = Y
	aE = Y
aA:
	di = m.G1
	if di == 2 {
		goto aB
	}
	ab = Y
aC:
	dp = m.G1
	if dp == 0 {
		goto aD
	}
	A = bl
aE:
	dr = m.G1
	bm = 0
	if base.B2i32(dr == bm)|base.B2i32(ab == bm) != 0 {
		goto aF
	}
	ac = aa
aG:
	du = m.G1
	if du == 0 {
		goto aH
	}
	B = z
	ad = aE
aI:
	dx = m.G1
	if B != 0 {
		goto aJ
	}
	bn = 1
aK:
	if bn != 0 {
		goto aL
	}
	aH = B
aM:
	dC = m.G1
	if dC == 0 {
		goto aN
	}
aO:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(ab == 2) != 0 {
		goto aP
	}
aQ:
	dG = m.G1
	if dG == 0 {
		goto aR
	}
j:
	bq = 1
	dQ = m.G1
	if dQ == bq {
		q = g
		r = f
		s = bq
		goto a
	}
	goto B
az:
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
	Z = dd
	aa = dh
	z = de
	bl = df
	aE = dg
	goto aA
f:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = aL
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aK
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 20
	goto j
aB:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ab = do
	goto aC
aD:
	dq = m.G0
	aF = dq - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = z
	A = aF
	goto aE
aF:
	m.StepsLeft = b - 1
	ds = Fn9377(m, aa, z)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aI = aa
		aJ = z
		aK = aE
		aL = 0
		goto f
	}
	ac = ds
	goto aG
aH:
	m.StepsLeft = b - 1
	dv = Fn1351(m, Z)
	a = m.M
	b = m.StepsLeft
	dw = *(*int32)(unsafe.Add(a, _consts[0]))
	B = dw
	ad = dv
	goto aI
aJ:
	bn = dx
	goto aK
aL:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(ab == 1) != 0 {
		goto aS
	}
	aG = B
aT:
	dB = m.G1
	if dB == 0 {
		goto aU
	}
aV:
	aH = aG
	goto aM
aS:
	m.StepsLeft = b - 1
	dz = Fn9958(m, 25213041, 13)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dA = m.G1
	if dA == bo {
		aI = ac
		aJ = B
		aK = ad
		aL = bo
		goto f
	}
	aG = dz
	goto aT
aU:
	*(*int32)(unsafe.Add(a, _consts[0])) = aG
	goto aV
aN:
	*(*int32)(unsafe.Add(a, uint32(A))) = ac
	goto aO
aP:
	bp = 1
	m.StepsLeft = b - 1
	dE = Fn10846(m, ad, aH, bp, A)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == bp {
		aI = ac
		aJ = aH
		aK = ad
		aL = 2
		goto f
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn1302(m, Z)
	a = m.M
	b = m.StepsLeft
	m.G0 = A + 16
	goto j
D:
	ae = 0
	dT = m.G1
	if dT == 2 {
		goto aW
	}
	af = d
	ag = 25303547
	E = ae
	br = ae
	aM = ae
aX:
	d3 = m.G1
	if d3 == 2 {
		goto aY
	}
	ah = ae
aZ:
	ea = m.G1
	if ea == 0 {
		goto a0
	}
	F = br
a1:
	ec = m.G1
	bs = 0
	if base.B2i32(ec == bs)|base.B2i32(ah == bs) != 0 {
		goto a2
	}
	ai = ag
a3:
	ef = m.G1
	if ef == 0 {
		goto a4
	}
	G = E
	aj = aM
a5:
	ei = m.G1
	if G != 0 {
		goto a6
	}
	bt = 1
a7:
	if bt != 0 {
		goto a8
	}
	aP = G
a9:
	en = m.G1
	if en == 0 {
		goto ba
	}
bb:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(ah == 2) != 0 {
		goto bc
	}
bd:
	er = m.G1
	if er == 0 {
		goto be
	}
k:
	eB = m.G1
	if eB == 1 {
		q = g
		r = f
		s = 2
		goto a
	}
	goto E
aW:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 20
	dX = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	dZ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	af = dY
	ag = d2
	E = dZ
	br = d0
	aM = d1
	goto aX
g:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = aT
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(H))) = af
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aS
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 20
	goto k
aY:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ah = d9
	goto aZ
a0:
	eb = m.G0
	aN = eb - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = E
	F = aN
	goto a1
a2:
	m.StepsLeft = b - 1
	ed = Fn9377(m, ag, E)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		aQ = ag
		aR = E
		aS = aM
		aT = 0
		goto g
	}
	ai = ed
	goto a3
a4:
	m.StepsLeft = b - 1
	eg = Fn1351(m, af)
	a = m.M
	b = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, _consts[0]))
	G = eh
	aj = eg
	goto a5
a6:
	bt = ei
	goto a7
a8:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(ah == 1) != 0 {
		goto bf
	}
	aO = G
bg:
	em = m.G1
	if em == 0 {
		goto bh
	}
bi:
	aP = aO
	goto a9
bf:
	m.StepsLeft = b - 1
	ek = Fn9958(m, 25213041, 13)
	a = m.M
	b = m.StepsLeft
	bu = 1
	el = m.G1
	if el == bu {
		aQ = ai
		aR = G
		aS = aj
		aT = bu
		goto g
	}
	aO = ek
	goto bg
bh:
	*(*int32)(unsafe.Add(a, _consts[0])) = aO
	goto bi
ba:
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	goto bb
bc:
	bv = 1
	m.StepsLeft = b - 1
	ep = Fn10846(m, aj, aP, bv, F)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == bv {
		aQ = ai
		aR = aP
		aS = aj
		aT = 2
		goto g
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn1302(m, af)
	a = m.M
	b = m.StepsLeft
	m.G0 = F + 16
	goto k
G:
	o = 0
	eE = m.G1
	if eE == 2 {
		goto bj
	}
	aU = d
	bw = o
	bx = o
	by = o
	bz = o
bk:
	eO = m.G1
	if eO == 2 {
		goto bl
	}
	aV = o
bm:
	eV = m.G1
	if eV == 0 {
		goto bn
	}
	aW = bw
	ak = bx
	al = by
	J = bz
	bC = o
bo:
	eY = m.G1
	if eY == 0 {
		goto bp
	}
bq:
	e3 = m.G1
	bD = 0
	if base.B2i32(e3 == bD)|base.B2i32(aV == bD) != 0 {
		goto br
	}
	bE = al
bs:
	am = bE
l:
	e6 = m.G1
	if e6 == 0 {
		goto bt
	}
bu:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(aV == 1) != 0 {
		goto bv
	}
bw:
	p = ak
b:
	e9 = m.G1
	if e9 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fj = m.G1
	if fj == 1 {
		q = g
		r = f
		s = 3
		goto a
	}
	j = bI
	goto H
bj:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 20
	eI = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(I)))
	eK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aU = eJ
	bw = eN
	bx = eK
	by = eM
	bz = eL
	goto bk
n:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = bH
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aU
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aW
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 20
	bI = 0
	goto m
bl:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	aV = eU
	goto bm
bn:
	eW = m.G0
	bA = eW - 16
	m.G0 = bA
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = int32(uint32(eX)>>8) & 127
	aW = bB
	ak = 0
	al = 25312880
	J = bA
	bC = bB - 14
	goto bo
bp:
	switch bC {
	case 0, 1, 25, 28, 32, 33:
		p = ak
		goto b
	default:
	case 22, 23:
		goto by
	case 24:
		goto bz
	case 26:
		goto bA
	case 27:
		goto bB
	case 99:
		am = al
		goto l
	case 100:
		goto bC
	}
	goto bq
bC:
	am = 25308308
	goto l
bB:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = e2
	goto b
bA:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p = e1
	goto b
bz:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = e0
	goto b
by:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p = eZ
	goto b
br:
	m.StepsLeft = b - 1
	e4 = Fn7377(m, aW)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		bG = al
		bH = 0
		goto n
	}
	bE = e4
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(J))) = am
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn1403(m, aU, 25207070, J)
	a = m.M
	b = m.StepsLeft
	bF = 1
	e8 = m.G1
	if e8 == bF {
		bG = am
		bH = bF
		goto n
	}
	goto bw
bx:
	m.G0 = J + 16
	bI = p
	goto m
I:
	an = f
	goto J
K:
	if an != 0 {
		au = j
		av = an
		goto d
	}
	aX = base.B2i32(j == 0)
	if j == 0 {
		au = j
		av = aX
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	bK = base.B2i32(bJ&32512 != 20224)
	if bJ&32512 != 20224 {
		au = bK
		av = aX
		goto d
	}
	aY = bK
	aZ = aX
	goto L
M:
	ao = 0
	fn = m.G1
	if fn == 2 {
		goto bD
	}
	ap = d
	aq = 25235206
	N = ao
	bL = ao
	a0 = ao
bE:
	fx = m.G1
	if fx == 2 {
		goto bF
	}
	ar = ao
bG:
	fE = m.G1
	if fE == 0 {
		goto bH
	}
	O = bL
bI:
	fG = m.G1
	bM = 0
	if base.B2i32(fG == bM)|base.B2i32(ar == bM) != 0 {
		goto bJ
	}
	as = aq
bK:
	fJ = m.G1
	if fJ == 0 {
		goto bL
	}
	P = N
	at = a0
bM:
	fM = m.G1
	if P != 0 {
		goto bN
	}
	bN = 1
bO:
	if bN != 0 {
		goto bP
	}
	a3 = P
bQ:
	fR = m.G1
	if fR == 0 {
		goto bR
	}
bS:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(ar == 2) != 0 {
		goto bT
	}
bU:
	fV = m.G1
	if fV == 0 {
		goto bV
	}
o:
	f5 = m.G1
	if f5 == 1 {
		q = aY
		r = aZ
		s = 4
		goto a
	}
	goto N
bD:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 20
	fr = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(L)))
	ft = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(L)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ap = fs
	aq = fw
	N = ft
	bL = fu
	a0 = fv
	goto bE
h:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = a7
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = a6
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 20
	goto o
bF:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	ar = fD
	goto bG
bH:
	fF = m.G0
	a1 = fF - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = N
	O = a1
	goto bI
bJ:
	m.StepsLeft = b - 1
	fH = Fn9377(m, aq, N)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		a4 = aq
		a5 = N
		a6 = a0
		a7 = 0
		goto h
	}
	as = fH
	goto bK
bL:
	m.StepsLeft = b - 1
	fK = Fn1351(m, ap)
	a = m.M
	b = m.StepsLeft
	fL = *(*int32)(unsafe.Add(a, _consts[0]))
	P = fL
	at = fK
	goto bM
bN:
	bN = fM
	goto bO
bP:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(ar == 1) != 0 {
		goto bW
	}
	a2 = P
bX:
	fQ = m.G1
	if fQ == 0 {
		goto bY
	}
bZ:
	a3 = a2
	goto bQ
bW:
	m.StepsLeft = b - 1
	fO = Fn9958(m, 25213041, 13)
	a = m.M
	b = m.StepsLeft
	bO = 1
	fP = m.G1
	if fP == bO {
		a4 = as
		a5 = P
		a6 = at
		a7 = bO
		goto h
	}
	a2 = fO
	goto bX
bY:
	*(*int32)(unsafe.Add(a, _consts[0])) = a2
	goto bZ
bR:
	*(*int32)(unsafe.Add(a, uint32(O))) = as
	goto bS
bT:
	bP = 1
	m.StepsLeft = b - 1
	fT = Fn10846(m, at, a3, bP, O)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == bP {
		a4 = as
		a5 = a3
		a6 = at
		a7 = 2
		goto h
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn1302(m, ap)
	a = m.M
	b = m.StepsLeft
	m.G0 = O + 16
	goto o
O:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c
	gp = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = gq
	bY = e
	goto aa
Q:
	bS = bQ
	goto R
T:
	gr = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = gr
	bU = c + a8
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	gs = *(*int64)(unsafe.Add(a, uint32(bV)+4))
	*(*int64)(unsafe.Add(a, uint32(n))) = gs
	a9 = bU
	ba = bV
	goto U
V:
	m.StepsLeft = b - 1
	ga = Fn1259(m, d, ba, e, n)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		q = a9
		r = ba
		s = 5
		goto a
	}
	bW = ga
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(a9))) = bW
	gt = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = gt
	goto c
Y:
	bX = e
	goto Z
ab:
	m.G0 = n + 16
	m.StepsLeft = b
	return bY
}
func Fn1284(m *base.Module, l0 int32, l1 int32) int32 {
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
	aX = Fn1322(m, i, w)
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
	a2 = Fn1320(m, p, l, i)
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
func Fn1465(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var q, i, v, S, w, x, h, y, r, s, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, t, z, ad, A, j, B, ae, C int64
	var d, D, k, E, l, F, e, G, c, af, ag, ah, ai, aj, ak, al int64
	var am, aw, an, ao, ap, u, H, n, I, aq, J, f, K, o, L, g int64
	var N, p, O, ar, P, ax, ay, Q, R, as, az, at, au, av int64
	q = l0 + 80
	V = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	W = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	X = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	z = X
	v = 0
	A = Z
	B = ab
	C = V
	D = W
	E = Y
	F = aa
	G = ac
	t = z
	i = v
	ad = A
	j = B
	ae = C
	d = D
	k = E
	l = F
	e = G
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		c = *(*int64)(unsafe.Add(a, uint32(l1+i)))
		af = 56
		ag = 65280
		ah = 40
		ai = 16711680
		aj = 24
		ak = 4278190080
		al = 8
		am = c<<(uint(af)%64) | c&ag<<(uint(ah)%64) | (c&ai<<(uint(aj)%64) | c&ak<<(uint(al)%64)) | (int64(uint64(c)>>(uint(al)%64))&ak | int64(uint64(c)>>(uint(aj)%64))&ai | (int64(uint64(c)>>(uint(ah)%64))&ag | int64(uint64(c)>>(uint(af)%64))))
		*(*int64)(unsafe.Add(a, uint32(l0+i+80))) = am
		aw = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[1])))
		an = aw + (ad + (base.I64_rotl(d, int64(50)) ^ base.I64_rotl(d, int64(46)) ^ base.I64_rotl(d, int64(23))) + (k ^ (k^t)&d) + am)
		ao = an + (base.I64_rotl(e, int64(36)) ^ base.I64_rotl(e, int64(30)) ^ base.I64_rotl(e, int64(25)) + (e&(j^l) ^ j&l))
		ap = ae + an
		S = i + 8
		if S != 128 {
			z = d
			v = S
			A = k
			B = e
			C = l
			D = ap
			E = t
			F = j
			G = ao
			t = z
			i = v
			ad = A
			j = B
			ae = C
			d = D
			k = E
			l = F
			e = G
			continue
		}
		break
		break
	}
	x = 25740080
	H = d
	y = 30
	I = e
	J = k
	K = ap
	L = t
	N = ao
	O = j
	P = l
	w = x
	u = H
	h = y
	n = I
	aq = J
	f = K
	o = L
	g = N
	p = O
	ar = P
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		r = 15
		s = 3
		T = q + (h-14)&r<<(uint(s)%32)
		ax = *(*int64)(unsafe.Add(a, uint32(T)))
		ay = *(*int64)(unsafe.Add(a, uint32(q+(h-5)&r<<(uint(s)%32))))
		Q = *(*int64)(unsafe.Add(a, uint32(q+(h-13)&r<<(uint(s)%32))))
		R = *(*int64)(unsafe.Add(a, uint32(q+h&r<<(uint(s)%32))))
		as = ax + (ay + (base.I64_rotl(Q, int64(63)) ^ base.I64_rotl(Q, int64(56)) ^ int64(uint64(Q)>>7)) + (base.I64_rotl(R, int64(45)) ^ base.I64_rotl(R, int64(3)) ^ int64(uint64(R)>>6)))
		*(*int64)(unsafe.Add(a, uint32(T))) = as
		az = *(*int64)(unsafe.Add(a, uint32(w)))
		at = az + (aq + (base.I64_rotl(f, int64(50)) ^ base.I64_rotl(f, int64(46)) ^ base.I64_rotl(f, int64(23))) + (o ^ (o^u)&f)) + as
		au = base.I64_rotl(g, int64(36)) ^ base.I64_rotl(g, int64(30)) ^ base.I64_rotl(g, int64(25)) + (g&(n^p) ^ n&p) + at
		av = at + ar
		U = h + 1
		if U != 94 {
			x = w + 8
			H = f
			y = U
			I = g
			J = o
			K = av
			L = u
			N = au
			O = n
			P = p
			w = x
			u = H
			h = y
			n = I
			aq = J
			f = K
			o = L
			g = N
			p = O
			ar = P
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = o + Z
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = u + Y
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = f + X
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = av + W
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p + V
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n + aa
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g + ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = au + ac
	m.StepsLeft = b
	return
}
func Fn1582(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bJ, bK, bL, bM, bN, j, bO, bP, bQ, bR, bS, s, ab, ac, t int32
	var aA, bT, f, bU, bV, bW, bX, bY, bZ, b0, k, b1, aB, u, b2, b3 int32
	var b4, b5, b6, v, b7, b8, b9, ca, d, g, l, aC, cb, cc, cd, ce int32
	var cf, cg, ch, ad, ci, h, cj, ck, aD, aE, aF, w, x, cl, ae, aG int32
	var cm, aH, cn, co, cp, aI, cq, aJ, y, z, cr, cs, af, ct, aK, cu int32
	var cv, aL, aM, aN, aO, cw, cx, cy, cz, cA, cB, A, cC, cD, cE, aP int32
	var cF, c, cG, aQ, B, C, cH, aR, aS, cI, D, n, E, cJ, aT, ag int32
	var ah, F, aU, aV, aW, G, aX, H, e, I, ai, aY, aZ, aj, a0, a1 int32
	var ak, al, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, cK, bc, bd, be int32
	var cL, bf, bg, cM, cN, bh, cO, bi, cP, cQ, bj, cR, cS, cT, cU, bk int32
	var cV, cW, bl, cX, cY, cZ, c0, bm, bn, c1, c2, o, J, p, am, an int32
	var bo, c3, c4, bp, q, K, L, N, c5, ao, c6, c7, c8, c9, da, O int32
	var db, dc, dd, de, P, ap, bq, br, df, dg, dh, di, dj, dk, dl, bs int32
	var dm, dn, do, aq, ar, dp, bt, dq, dr, bu, ds, dt, du, dv, dw, dx int32
	var dy, Q, dz, dA, dB, bv, bw, dC, R, dD, dE, S, dF, dG, dH, dI int32
	var dJ, dK, bx, dL, dM, as, T, dN, dO, dP, dQ, dR, dS, dT, at, dU int32
	var by, dV, dW, au, dX, dY, bz, dZ, bA, bB, d0, d1, d2, d3, d4, d5 int32
	var bC, d6, d7, d8, d9, av, aw, ax, U, ay, ea, bD, bE, bF, bG, bH int32
	var eb, ec, az, ed, ee, ef, V, W, X, Y, Z, aa, eg, eh, ei, ej int32
	var ek, el, r, em, en, eo int32
	var bI int64
	_ = dY
	i = 0
	bJ = m.G1
	if bJ == 2 {
		goto l
	}
	s = l0
	ab = i
	ac = i
	t = i
	aA = i
m:
	bT = m.G1
	if bT != 0 {
		goto n
	}
	f = 2
o:
	bU = m.G1
	if bU == 2 {
		goto p
	}
	k = i
q:
	b1 = m.G1
	aB = 0
	if base.B2i32(b1 == aB)|base.B2i32(k == aB) != 0 {
		goto r
	}
	c = s
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	B = ab
	C = ac
u:
	cH = m.G1
	if cH == 0 {
		goto v
	}
	D = B
	n = C
	E = t
w:
	cJ = m.G1
	if cJ == 0 {
		goto x
	}
	q = D
	K = n
	L = f
	N = E
y:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	R = L
A:
	dD = m.G1
	if dD == 0 {
		goto B
	}
	S = c
C:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
E:
	av = S
	aw = q
	ax = K
	U = R
	ay = N
d:
	ea = m.G1
	if ea == 0 {
		goto F
	}
	bD = av
	bE = aw
	bF = ax
	bG = U
	bH = ay
G:
	eb = m.G1
	if eb == 0 {
		goto H
	}
	az = bD
I:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(k == 3) != 0 {
		goto J
	}
K:
	ef = m.G1
	if ef == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = aa
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Z
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 20
	m.StepsLeft = b
	return 0
l:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 20
	bN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = bO
	ab = bP
	ac = bQ
	t = bR
	aA = bS
	goto m
n:
	f = aA
	goto o
p:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	k = b0
	goto q
r:
	u = 0
	b2 = m.G1
	if b2 == 2 {
		goto M
	}
	d = s
	g = 25743804
	l = u
	aC = u
N:
	cb = m.G1
	if cb == 2 {
		goto O
	}
	ad = u
P:
	ci = m.G1
	if ci != 0 {
		goto Q
	}
	h = base.B2i32(d == 0)
R:
	cj = m.G1
	if cj == 0 {
		goto S
	}
	aF = u
	w = l
	x = h
T:
	cl = m.G1
	if cl == 0 {
		goto U
	}
V:
	cm = m.G1
	aH = 0
	if base.B2i32(cm == aH)|base.B2i32(ad == aH) != 0 {
		goto W
	}
X:
	co = m.G1
	if co == 0 {
		goto Y
	}
Z:
	cp = m.G1
	if cp == 0 {
		goto aa
	}
	y = w
	z = x
c:
	cr = m.G1
	if cr == 0 {
		goto ab
	}
	af = g
ac:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(ad == 1) != 0 {
		goto ad
	}
ae:
	cv = m.G1
	if cv == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cF = m.G1
	if cF == 1 {
		V = s
		W = ab
		X = ac
		Y = f
		Z = t
		aa = 0
		goto a
	}
	c = aP
	goto s
M:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 16
	b6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d = b7
	g = b8
	l = ca
	aC = b9
	goto N
f:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aO
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aM
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	aP = 0
	goto e
O:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ad = ch
	goto P
Q:
	h = aC
	goto R
S:
	if h != 0 {
		y = l
		z = h
		goto c
	}
	if d&3 != 0 {
		y = l
		z = h
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if ck&31 != 12 {
		y = l
		z = h
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aE = aD & -2
	aF = aE
	w = aD
	x = aE
	goto T
U:
	ae = aF
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == ae {
		goto Z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if aG != 0 {
		ae = aG
		goto ag
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn5088(m, x, g)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aL = g
		aM = w
		aN = x
		aO = 0
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aI = d + 20
	if w&1 != 0 {
		goto ah
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cq
ai:
	aP = aJ
	goto e
ah:
	aJ = aI
	goto ai
ab:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	af = cs
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5089(m, d, af)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cu = m.G1
	if cu == aK {
		aL = af
		aM = y
		aN = z
		aO = aK
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = aQ
	C = base.B2i32(aQ == 2)
	goto u
v:
	if C != 0 {
		bD = c
		bE = B
		bF = C
		bG = f
		bH = t
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aR & -2
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = base.B2i32(cI <= aS)
	n = aS
	E = aR
	goto w
x:
	if D != 0 {
		av = c
		aw = D
		ax = n
		U = f
		ay = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + aT
	*(*int32)(unsafe.Add(a, uint32(c))) = E | aT
	ag = c + 16
	ah = 0
	F = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if F <= ah {
		goto g
	}
	aU = F & 3
	aV = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aW = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if 4 <= uint32(F) {
		goto aj
	}
	a0 = ah
ak:
	a1 = a0 << 2
	ak = aW + a1
	al = a1 + aV
	a2 = aU
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3
	*(*int32)(unsafe.Add(a, uint32(al))) = a3
	a4 = 4
	a5 = a2 - 1
	if a5 != 0 {
		ak = ak + a4
		al = al + a4
		a2 = a5
		goto al
	}
g:
	a6 = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a7 == 0 {
		goto am
	}
	if a6 <= a7 {
		goto an
	}
	bb = c + 24
	cK = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = 16
	m.StepsLeft = b - 1
	bd = Fn12707(m, cK, bc)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd
	be = c + 28
	cL = *(*int32)(unsafe.Add(a, uint32(be)))
	m.StepsLeft = b - 1
	bf = Fn12707(m, cL, bc)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
ao:
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6
an:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 1
	bh = 0
ap:
	if bh != 0 {
		goto aq
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if cQ != 1 {
		goto ar
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = cU
as:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	o = bk
	J = cW
at:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if am < o {
		av = c
		aw = o
		ax = J
		U = f
		ay = p
		goto d
	}
	if J < am {
		goto au
	}
	an = am
av:
	bo = p + 16
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if c3&32 != 0 {
		goto aw
	}
	bp = bo
ax:
	q = an - o
	K = an
	L = bp + o
	N = p
	goto y
aj:
	G = 0
	aX = ah
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = G + aW
	e = -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	I = G + aV
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(H+ai))) = e
	*(*int32)(unsafe.Add(a, uint32(I+ai))) = e
	aY = 8
	*(*int32)(unsafe.Add(a, uint32(H+aY))) = e
	*(*int32)(unsafe.Add(a, uint32(I+aY))) = e
	aZ = 12
	*(*int32)(unsafe.Add(a, uint32(H+aZ))) = e
	*(*int32)(unsafe.Add(a, uint32(I+aZ))) = e
	aj = aX + ai
	if F&2147483644 != aj {
		G = G + 16
		aX = aj
		goto ay
	}
	if aU == 0 {
		goto g
	}
	a0 = aj
	goto ak
h:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	o = bn + bm
	J = c2 + bn
	goto at
ar:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY - cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = c0
	goto h
b:
	bg = c + 24
	cM = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.StepsLeft = b - 1
	Fn12704(m, cM)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(c+28)))
	m.StepsLeft = b - 1
	Fn12704(m, cN)
	a = m.M
	b = m.StepsLeft
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(bg))) = bI
	*(*int64)(unsafe.Add(a, uint32(ag))) = bI
	bh = -5
	goto ap
am:
	a8 = 16
	m.StepsLeft = b - 1
	a9 = Fn12701(m, a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+24))) = a9
	m.StepsLeft = b - 1
	ba = Fn12701(m, a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+28))) = ba
	if a9 == 0 {
		goto b
	}
	if ba != 0 {
		goto ao
	}
	goto b
aq:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if cP != 0 {
		bk = bi
		goto as
	}
	bm = bi
	goto h
au:
	an = J
	goto av
aw:
	c4 = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = c4
	goto ax
z:
	ao = 0
	c6 = m.G1
	if c6 == 2 {
		goto az
	}
	P = L
	ap = q
	bq = ao
	br = ao
aA:
	df = m.G1
	if df == 2 {
		goto aB
	}
	bs = ao
aC:
	dm = m.G1
	if dm == 0 {
		goto aD
	}
	aq = bq
	ar = br
aE:
	dp = m.G1
	bt = 0
	if base.B2i32(dp == bt)|base.B2i32(bs == bt) != 0 {
		goto aF
	}
	bu = P
aG:
	ds = m.G1
	if ds == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bw = 1
	dC = m.G1
	if dC == bw {
		V = c
		W = q
		X = K
		Y = L
		Z = N
		aa = bw
		goto a
	}
	R = bv
	goto A
az:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(O)))
	dc = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(O)+8))
	de = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = db
	ap = dc
	bq = de
	br = dd
	goto aA
aI:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aq
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	bv = 0
	goto i
aB:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bs = dl
	goto aC
aD:
	dn = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	do = Fn4591(m)
	a = m.M
	b = m.StepsLeft
	aq = dn
	ar = do
	goto aE
aF:
	m.StepsLeft = b - 1
	dq = Fn9485(m, aq, P, ap, ar)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aI
	}
	bu = dq
	goto aG
aH:
	bv = bu
	goto i
B:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = dE
	goto C
D:
	dG = m.G1
	if dG == 2 {
		goto aJ
	}
	as = R
	T = S
aK:
	dN = m.G1
	if dN == 2 {
		goto aL
	}
	at = 0
aM:
	dU = m.G1
	by = 0
	if base.B2i32(dU == by)|base.B2i32(at == by) != 0 {
		goto aN
	}
	au = T
aO:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(at == 1) != 0 {
		goto aP
	}
j:
	d9 = m.G1
	if d9 == 1 {
		V = S
		W = q
		X = K
		Y = R
		Z = N
		aa = 2
		goto a
	}
	goto E
aJ:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 8
	dK = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(bx)))
	dM = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	as = dL
	T = dM
	goto aK
k:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = bB
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = as
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bA
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 8
	goto j
aL:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	at = dT
	goto aM
aN:
	m.StepsLeft = b - 1
	dV = Fn4573(m, T)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bA = T
		bB = 0
		goto k
	}
	au = dV
	goto aO
aP:
	m.StepsLeft = b - 1
	dY = Fn4605(m, as, au)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dZ = m.G1
	if dZ == bz {
		bA = au
		bB = bz
		goto k
	}
	goto j
F:
	m.StepsLeft = b
	return U
H:
	ec = *(*int32)(unsafe.Add(a, _consts[3]))
	az = ec
	goto I
J:
	m.StepsLeft = b - 1
	Fn5048(m, az, 25186602, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		V = az
		W = bE
		X = bF
		Y = bG
		Z = bH
		aa = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, aI, aJ, aK, aL, aM, d, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var N, ab, O, b, ac, ad, ae, af, p, aW, aX, aY, aZ, a0, a1, a2 int32
	var q, a3, P, ag, ah, ai, a4, aj, u, i, e, v, j, a5, ak, al int32
	var w, r, a6, am, a7, an, a8, a9, ao, ba, bb, ap, x, g, bc, aq int32
	var bd, ar, be, bf, as, bg, s, y, k, t, bh, at, bi, bj, bk, bl int32
	var bm, au, bn, bo, z, av, bp, Q, bq, br, bs, bt, bu, bv, bw, bx int32
	var aw, by, bz, R, bA, ax, bB, bC, S, bD, bE, bF, bG, bH, bI, ay int32
	var bJ, bK, bL, az, aA, bM, A, bN, B, bO, bP, bQ, T, bR, bS, aB int32
	var U, l, V, W, X, Y, bT, n, bU, aC, bV, aD, bW, aE, bX, o int32
	var C, bY, bZ, D, Z, aa, aF, b0, b1, b2, aG, aH, b3, E, F, G int32
	var H, I, J, K, L, b4, b5, b6, b7, b8, b9, f, ca, cb, cc int32
	h = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	N = l0
	ab = l1
	O = l2
	b = l3
	ac = h
	ad = h
	ae = h
	af = h
	p = h
g:
	aW = m.G1
	if aW == 2 {
		goto h
	}
	q = h
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	u = ab
	i = ac
	e = ad
	v = ae
	j = af
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	w = u
	r = v
m:
	a6 = m.G1
	if r != 0 {
		goto n
	}
	am = 1
o:
	if am != 0 {
		goto p
	}
	x = w
	g = i
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	s = x
	y = r
	k = j
	t = p
s:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	A = g
u:
	bN = m.G1
	if bN != 0 {
		goto v
	}
	B = y + t
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(q == 2) != 0 {
		goto x
	}
	T = e
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	aB = A
A:
	U = s
	l = aB
	V = T
	W = B
	X = k
	Y = t
c:
	bT = m.G1
	if bT == 0 {
		goto B
	}
	D = U
	Z = b
	aa = l
	aF = V
C:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(q == 3) != 0 {
		goto D
	}
	aG = D
E:
	aH = aG
F:
	b3 = m.G1
	if b3 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 36
	aM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = aN
	ab = aV
	O = aO
	b = aP
	ac = aQ
	ad = aR
	ae = aS
	af = aT
	p = aU
	goto g
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = L
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = K
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 36
	m.StepsLeft = c
	return 0
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	q = a2
	goto i
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = P + 16
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if ai&8192 != 0 {
		goto H
	}
	aj = ag
I:
	u = ai
	i = P
	e = aj
	v = base.B2i32(ah == 0)
	j = ah
	goto k
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aj = a4
	goto I
l:
	if v != 0 {
		U = u
		l = i
		V = e
		W = v
		X = j
		Y = p
		goto c
	}
	ak = 127
	al = int32(uint32(u)>>22) & ak
	w = al
	r = base.B2i32(al != ak)
	goto m
n:
	am = a6
	goto o
p:
	a7 = m.G1
	an = 0
	if base.B2i32(a7 == an)|base.B2i32(q == an) != 0 {
		goto J
	}
	ao = w
K:
	ba = m.G1
	if ba != 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = bb
M:
	x = ao
	g = ap
	goto q
J:
	m.StepsLeft = c - 1
	a8 = Fn4573(m, i)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		E = w
		F = b
		G = i
		H = e
		I = r
		J = j
		K = p
		L = 0
		goto a
	}
	ao = a8
	goto K
L:
	ap = i
	goto M
r:
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	bd = base.B2i32(aq == x)
	if aq == x {
		U = bd
		l = g
		V = e
		W = r
		X = j
		Y = p
		goto c
	}
	ar = g + 16
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if be&32 != 0 {
		goto N
	}
	as = ar
O:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = -1
	y = as
	k = e + j
	t = bg
	goto s
N:
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bf
	goto O
t:
	at = 0
	bi = m.G1
	if bi == 2 {
		goto P
	}
	z = g
	av = at
Q:
	bp = m.G1
	if bp != 0 {
		goto R
	}
	Q = 0
S:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto T
	}
	aw = at
U:
	if base.B2i32(bq == 0)|base.B2i32(aw == 0) != 0 {
		goto V
	}
	R = z
W:
	bA = m.G1
	if bA == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = 1
	bM = m.G1
	if bM == aA {
		E = s
		F = b
		G = g
		H = e
		I = y
		J = k
		K = t
		L = aA
		goto a
	}
	A = az
	goto u
Y:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = z
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = Q
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	az = 0
	goto d
P:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(au)))
	bo = *(*int32)(unsafe.Add(a, uint32(au)+4))
	z = bn
	av = bo
	goto Q
R:
	Q = av
	goto S
T:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aw = bx
	goto U
V:
	m.StepsLeft = c - 1
	by = Fn4573(m, z)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto Y
	}
	R = by
	goto W
X:
	if R < 0 {
		S = Q
		goto e
	}
	ax = R & 16777215
	bB = *(*int32)(unsafe.Add(a, _consts[5]))
	if bB <= ax {
		S = 0
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ax<<4)+uint32(_consts[6])))
	S = bC
e:
	az = S
	goto d
v:
	B = y
	goto w
x:
	m.StepsLeft = c - 1
	bP = Fn8928(m, A, e, k, B)
	a = m.M
	c = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		E = s
		F = b
		G = A
		H = e
		I = B
		J = k
		K = t
		L = 2
		goto a
	}
	T = bP
	goto y
z:
	if T != k {
		aH = s
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = bS
	goto A
B:
	n = l + 16
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	aC = bU & 8192
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if bV == 1 {
		goto Z
	}
	if aC == 0 {
		goto aa
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = aE
	C = aE + bX
b:
	bY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = C
	Z = o + bZ
	aa = bY + o
	aF = o
	goto C
Z:
	if aC == 0 {
		o = n
		C = n
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	o = aD
	C = aD
	goto b
aa:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = n
	C = n + bW
	goto b
D:
	m.StepsLeft = c - 1
	b1 = Fn8967(m, N, D, aa, Z, O, 0)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		E = D
		F = Z
		G = aa
		H = aF
		I = W
		J = X
		K = Y
		L = 3
		goto a
	}
	aG = b1
	goto E
G:
	m.StepsLeft = c
	return aH
}
func Fn1641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, n, z, o, p, A, B, C, c, q, D, i, E, r, F, G int32
	var H, s, I, J, b, j, K, d, t, L, N, O, P, g, Q, R int32
	var S, T, U, u, V, k, v, W, X, Y, Z, aa, h, e, l, ab int32
	var ac, w, x, ad, ae, f, af, ag, ah, ai int32
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if y != 3 {
		b = l3
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if n == 0 {
		b = l3
		goto b
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(z)
	o = n & 127
	p = o << 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if A != 2 {
		goto f
	}
	c = l3
g:
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
	i = p + 26857840 - 65
	if l2 != q {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E != 142 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if r == 222 {
		goto h
	}
	if r != 223 {
		goto a
	}
	if 4 < uint32((o-74)&255) {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = 2
	I = H + s
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(I)
	return c + s - l3
b:
	j = 1
	switch l2 - j {
	case 0:
		h = l1
		e = 0
		l = j
		goto c
	case 1:
		goto i
	default:
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aa != 142 {
		goto d
	}
	h = l1 + 1
	e = 3
	l = j
c:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ab != e {
		goto j
	}
	f = b
k:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ag = af & 127
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ag)
	if l != 0 {
		goto l
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ai = ah & 127
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ai)
	return f + 2 - l3
f:
	B = 66
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(B)
	C = 9243
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(C)
	c = l3 + 3
	goto g
a:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(J)
	b = c + 2
	goto b
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	G = F + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(G)
	return c + 2 - l3
d:
	h = l1
	e = 2
	l = 0
	goto c
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K != 142 {
		goto d
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((d+49)&255) < 17 {
		goto e
	}
	if uint32((d+95)&255) < 21 {
		goto e
	}
	if 4 < uint32((d+59)&255) {
		goto m
	}
e:
	t = d << 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if L != 2 {
		goto n
	}
	g = b
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t+26857840-321))))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(R)
	return g + 2 - l3
m:
	if 224 <= uint32(d) {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(d)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	Z = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(Y)
	return b - l3
n:
	N = 66
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(N)
	O = 9243
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(O)
	P = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	g = b + 3
	goto o
p:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S != 3 {
		goto q
	}
	k = b
	v = d
r:
	W = v & 127
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(W)
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(X)
	return k + 1 - l3
q:
	T = 73
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(T)
	U = 10267
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(U)
	u = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	k = b + u
	v = V
	goto r
j:
	ac = 27
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ac)
	w = 3
	x = e << (uint(w) % 32)
	ad = int32(base.Ui32(int32(1229062210)) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ad)
	ae = int32(base.Ui32(int32(673447976)) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	f = b + w
	goto k
l:
	return f + 1 - l3
}
func Fn1877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, bi, bj, bk, bl, bm, p, bn, bo, bp, bq, br, bs, h, O, P int32
	var aB, q, aC, bt, bu, bv, bw, bx, by, bz, f, bA, aD, aE, ac, A int32
	var bB, aF, Q, bC, bD, bE, bF, bG, ad, bH, bI, bJ, d, B, aG, bK int32
	var bL, bM, bN, bO, bP, bQ, C, bR, r, bS, bT, aH, aI, aJ, s, t int32
	var bU, ae, aK, bV, aL, bW, bX, bY, aM, bZ, D, aN, E, F, b0, aO int32
	var b1, b2, aP, af, ag, b3, b4, R, b5, b6, b7, aQ, aR, aS, b8, b9 int32
	var ah, ca, cb, cc, S, T, U, V, cd, ce, cf, cg, ch, ci, ai, cj int32
	var ck, cl, aT, cm, c, cn, co, u, aU, cp, aV, cq, cr, aW, cs, aj int32
	var ct, G, cu, v, w, i, cv, ak, H, g, e, cw, aX, cx, cy, cz int32
	var al, cA, aY, cB, W, cC, cD, cE, cF, aZ, x, cG, a0, cH, cI, cJ int32
	var a1, X, am, an, cK, I, Y, Z, cL, a2, a3, cM, cN, cO, cP, cQ int32
	var ao, cR, cS, cT, aa, ap, aq, cU, cV, cW, cX, cY, cZ, c0, ar, c1 int32
	var a4, c2, c3, as, c4, a5, c5, c6, a6, a7, c7, c8, c9, da, db, dc int32
	var at, dd, de, df, dg, dh, y, J, K, di, a8, dj, dk, dl, dm, dn int32
	var au, do, dp, dq, L, av, a9, dr, ds, dt, du, dv, dw, dx, aw, dy int32
	var dz, ab, ba, dA, bb, bc, dB, dC, dD, dE, ax, dF, bd, dG, dH, be int32
	var bf, dI, dJ, dK, dL, dM, dN, ay, dO, dP, dQ, dR, dS, az, bg, bh int32
	var dT, dU, aA, dV, dW, dX, j, k, l, n, o, dY, dZ, d0, d1, d2 int32
	var d3, z, d4, d5, d6 int32
	N = 0
	bi = m.G1
	if bi == 2 {
		goto k
	}
	h = l0
	O = l1
	P = l2
	aB = N
	q = N
	aC = N
l:
	bt = m.G1
	if bt == 2 {
		goto m
	}
	f = N
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	ac = aB
	A = aC
p:
	bB = m.G1
	aF = 0
	if base.B2i32(bB == aF)|base.B2i32(f == aF) != 0 {
		goto q
	}
	c = P
r:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto s
	}
	u = base.B2i32(h < 0)
t:
	if u != 0 {
		goto u
	}
	aU = 1
v:
	if aU == 0 {
		I = h
		Y = u
		Z = q
		goto e
	}
	cp = m.G1
	if h != 0 {
		goto w
	}
	aV = 1
x:
	if aV != 0 {
		goto y
	}
	G = h
z:
	cu = m.G1
	if cu == 0 {
		goto A
	}
	H = G
	g = u
	e = q
B:
	cw = m.G1
	if H != 0 {
		goto C
	}
	aX = 1
D:
	if aX != 0 {
		goto E
	}
	aY = H
F:
	cB = m.G1
	if cB != 0 {
		goto G
	}
	W = base.B2i32(e&1 == 0)
H:
	cC = m.G1
	if W|cC != 0 {
		goto I
	}
	x = e >> 1
J:
	cG = m.G1
	a0 = 0
	if base.B2i32(cG == a0)&base.B2i32(x < a0) != 0 {
		az = x
		bg = g
		bh = e
		goto K
	}
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	a1 = x
M:
	X = a1
	am = g
	an = e
f:
	cK = m.G1
	if cK == 0 {
		goto N
	}
	I = X
	Y = am
	Z = an
e:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	dh = m.G1
	if dh == 0 {
		goto Q
	}
	y = I
	J = Y
	K = Z
c:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
S:
	dS = m.G1
	if dS == 0 {
		goto T
	}
	az = y
	bg = J
	bh = K
K:
	dT = m.G1
	if dT == 0 {
		goto U
	}
	aA = az
V:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 7) != 0 {
		goto W
	}
X:
	dX = m.G1
	if dX == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 24
	bm = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	br = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = bn
	O = bs
	P = bo
	aB = bp
	q = bq
	aC = br
	goto l
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = o
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = A
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 24
	m.StepsLeft = b
	return 0
m:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	f = bz
	goto n
o:
	aD = m.G0
	aE = aD - 16
	m.G0 = aE
	ac = aD
	A = aE
	goto p
q:
	Q = 0
	bC = m.G1
	if bC == 2 {
		goto Z
	}
	d = P
	B = Q
	aG = Q
aa:
	bK = m.G1
	if bK == 2 {
		goto ab
	}
	C = Q
ac:
	bR = m.G1
	if bR != 0 {
		goto ad
	}
	r = base.B2i32(d == 0)
ae:
	bS = m.G1
	if bS == 0 {
		goto af
	}
	aJ = Q
	s = B
	t = r
ag:
	bU = m.G1
	if bU == 0 {
		goto ah
	}
ai:
	bV = m.G1
	aL = 0
	if base.B2i32(bV == aL)|base.B2i32(C == aL) != 0 {
		goto aj
	}
ak:
	bX = m.G1
	if bX == 0 {
		goto al
	}
am:
	bY = m.G1
	if bY == 0 {
		goto an
	}
	E = s
	F = t
d:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(C == 1) != 0 {
		goto ao
	}
ap:
	b2 = m.G1
	if b2 == 0 {
		goto aq
	}
	aP = d
	af = E
	ag = F
ar:
	b3 = m.G1
	if b3 == 0 {
		goto as
	}
	R = aP
at:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(C == 2) != 0 {
		goto au
	}
av:
	b7 = m.G1
	if b7 == 0 {
		goto aw
	}
	aQ = R
	aR = af
	aS = ag
ax:
	b8 = m.G1
	if b8 == 0 {
		goto ay
	}
	ah = aQ
az:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(C == 3) != 0 {
		goto aA
	}
aB:
	cc = m.G1
	if cc == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cm = m.G1
	if cm == 1 {
		j = h
		k = P
		l = ac
		n = q
		o = 0
		goto a
	}
	c = aT
	goto r
Z:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 12
	bG = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(ad)))
	bI = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d = bH
	B = bJ
	aG = bI
	goto aa
b:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = V
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = S
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = T
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 12
	aT = 0
	goto g
ab:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	C = bQ
	goto ac
ad:
	r = aG
	goto ae
af:
	if r != 0 {
		E = B
		F = r
		goto d
	}
	if d&3 != 0 {
		E = B
		F = r
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if bT&31 != 12 {
		E = B
		F = r
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = aH & -2
	aJ = aI
	s = aH
	t = aI
	goto ag
ah:
	ae = aJ
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 27705872 {
		goto am
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	if aK != 0 {
		ae = aK
		goto aD
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5088(m, t, 27705872)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		S = d
		T = s
		U = t
		V = 0
		goto b
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aM = d + 20
	if s&1 == 0 {
		goto aE
	}
	D = aM
aF:
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if aN&1 == 0 {
		aP = D
		af = s
		ag = t
		goto ar
	}
	if aN&64 != 0 {
		aQ = D
		aR = s
		aS = t
		goto ax
	}
	aT = D
	goto g
aE:
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	D = bZ
	goto aF
ao:
	m.StepsLeft = b - 1
	Fn5089(m, d, 25269142)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b1 = m.G1
	if b1 == aO {
		S = d
		T = E
		U = F
		V = aO
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	b4 = *(*int32)(unsafe.Add(a, _consts[9]))
	R = b4
	goto at
au:
	m.StepsLeft = b - 1
	Fn5048(m, R, 25238136, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		S = R
		T = af
		U = ag
		V = 2
		goto b
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	b9 = *(*int32)(unsafe.Add(a, _consts[10]))
	ah = b9
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5048(m, ah, 25191544, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		S = ah
		T = aR
		U = aS
		V = 3
		goto b
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	u = ac
	goto t
u:
	aU = cn
	goto v
w:
	aV = cp
	goto x
y:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 1) != 0 {
		goto aG
	}
	aj = h
aH:
	ct = m.G1
	if ct == 0 {
		X = aj
		am = u
		an = q
		goto f
	}
	G = aj
	goto z
aG:
	m.StepsLeft = b - 1
	cr = Fn1920(m, c, 2)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cs = m.G1
	if cs == aW {
		j = h
		k = c
		l = u
		n = q
		o = aW
		goto a
	}
	aj = cr
	goto aH
A:
	v = *(*int32)(unsafe.Add(a, uint32(O)))
	w = 2
	if G == 1 {
		ak = w
		goto h
	}
	if G != 2 {
		I = G
		Y = w
		Z = v
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if i == 2 {
		ak = w
		goto h
	}
	if i == 0 {
		y = i
		J = w
		K = v
		goto c
	}
	if i&3 != 0 {
		y = i
		J = w
		K = v
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if cv&31 != 5 {
		y = i
		J = w
		K = v
		goto c
	}
	ak = i
h:
	H = base.B2i32(v != 2)
	g = ak
	e = v
	goto B
C:
	aX = cw
	goto D
E:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 2) != 0 {
		goto aI
	}
	al = H
aJ:
	cA = m.G1
	if cA == 0 {
		X = al
		am = g
		an = e
		goto f
	}
	aY = al
	goto F
aI:
	m.StepsLeft = b - 1
	cy = Fn1920(m, c, g)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		j = H
		k = c
		l = g
		n = e
		o = 2
		goto a
	}
	al = cy
	goto aJ
G:
	W = aY
	goto H
I:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 3) != 0 {
		goto aK
	}
	aZ = W
aL:
	x = aZ
	goto J
aK:
	m.StepsLeft = b - 1
	cE = Fn7419(m, e)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		j = W
		k = c
		l = g
		n = e
		o = 3
		goto a
	}
	aZ = cE
	goto aL
L:
	m.StepsLeft = b - 1
	cI = Fn1924(m, c, x, g)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		j = x
		k = c
		l = g
		n = e
		o = 4
		goto a
	}
	a1 = cI
	goto M
N:
	m.G0 = A + 16
	m.StepsLeft = b
	return X
O:
	a2 = 0
	a3 = 2
	cM = m.G1
	if cM == a3 {
		goto aM
	}
	aa = I
	ap = a2
	aq = a3
aN:
	cU = m.G1
	if cU == 2 {
		goto aO
	}
	ar = a2
aP:
	c1 = m.G1
	a4 = 0
	if base.B2i32(c1 == a4)|base.B2i32(ar == a4) != 0 {
		goto aQ
	}
	as = aa
aR:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(ar == 1) != 0 {
		goto aS
	}
aT:
	c6 = m.G1
	if c6 == 0 {
		goto aU
	}
aV:
	dg = m.G1
	if dg == 1 {
		j = I
		k = c
		l = Y
		n = Z
		o = 5
		goto a
	}
	goto P
aM:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 12
	cQ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(ao)))
	cS = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aa = cR
	ap = cS
	aq = cT
	goto aN
i:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = a7
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a6
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	goto aV
aO:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ar = c0
	goto aP
aQ:
	m.StepsLeft = b - 1
	c2 = Fn10812(m, aa, ap, aq)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		a6 = aa
		a7 = 0
		goto i
	}
	as = c2
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5222(m, as)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	c5 = m.G1
	if c5 == a5 {
		a6 = as
		a7 = a5
		goto i
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	a8 = 0
	dj = m.G1
	if dj == 2 {
		goto aW
	}
	L = y
	av = 5
	a9 = a8
aX:
	dr = m.G1
	if dr == 2 {
		goto aY
	}
	aw = a8
aZ:
	dy = m.G1
	dz = m.G1
	if dz != 0 {
		goto a0
	}
	ab = base.B2i32(L != 10)
a1:
	if ab != 0 {
		goto a2
	}
	ba = 1
a3:
	if ba != 0 {
		goto a4
	}
a5:
	dD = m.G1
	if dD == 0 {
		goto a6
	}
	ax = ab
a7:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(aw == 1) != 0 {
		goto a8
	}
a9:
	dH = m.G1
	if dH == 0 {
		goto ba
	}
bb:
	dR = m.G1
	if dR == 1 {
		j = y
		k = c
		l = J
		n = K
		o = 6
		goto a
	}
	goto S
aW:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 12
	dn = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(au)))
	dp = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(au)+8))
	L = do
	av = dp
	a9 = dq
	goto aX
j:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bf
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = L
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = be
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 12
	goto bb
aY:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aw = dx
	goto aZ
a0:
	ab = a9
	goto a1
a2:
	ba = dy
	goto a3
a4:
	dA = m.G1
	bb = 0
	if base.B2i32(dA == bb)|base.B2i32(aw == bb) != 0 {
		goto bc
	}
bd:
	dC = m.G1
	if dC == 0 {
		goto be
	}
	goto a5
bc:
	bc = 0
	m.StepsLeft = b - 1
	Fn5078(m, 25280699, bc)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		be = ab
		bf = bc
		goto j
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	m.StepsLeft = b - 1
	dE = Fn5092(m, L)
	a = m.M
	b = m.StepsLeft
	ax = dE
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5091(m, L, ax, av)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dG = m.G1
	if dG == bd {
		be = ax
		bf = bd
		goto j
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(A))) = az
	dU = *(*int32)(unsafe.Add(a, _consts[3]))
	aA = dU
	goto V
W:
	m.StepsLeft = b - 1
	Fn5048(m, aA, 25235443, A)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		j = aA
		k = c
		l = bg
		n = bh
		o = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1949(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, am, an, ao, ap, aq, l, ar, as, at, au, b, L, N, O, av int32
	var aw, ax, ay, az, aA, aB, e, aC, aD, P, aE, C, aF, Q, aG, s int32
	var t, d, aH, aI, R, u, aJ, aK, aL, aM, aN, D, aO, aP, aQ, v int32
	var S, T, aR, aS, aT, aU, aV, aW, aX, U, aY, aZ, w, E, x, a0 int32
	var V, W, a1, a2, a3, a4, a5, a6, a7, a8, a9, F, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, X, G, Y, y, H, bj, Z, bk, bl, aa, g int32
	var z, bm, ab, bn, bo, ac, bp, n, o, bq, br, bs, ad, bt, ae, af int32
	var bu, ag, p, I, bv, ah, bw, bx, ai, by, A, B, bz, bA, bB, aj int32
	var bC, bD, bE, h, i, j, bF, bG, bH, bI, bJ, bK, q, bL, bM, bN int32
	var bO, J, bP, bQ, ak, al, K, f, k int64
	_ = a1
	r = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	b = l0
	L = r
	N = r
	O = r
	J = 0
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	e = r
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	s = L
	t = N
	d = O
i:
	aH = m.G1
	if aH|t == 0 {
		goto j
	}
	aI = m.G1
	R = 0
	if base.B2i32(aI == R)|base.B2i32(e == R) != 0 {
		goto k
	}
	K = J
l:
	be = m.G1
	if be == 0 {
		goto m
	}
n:
	f = K
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	y = s
	H = t
q:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	g = y
	z = H
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	n = g
	o = z
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
A:
	ae = n
	af = o
B:
	bu = m.G1
	if bu == 0 {
		goto C
	}
	p = ae
	I = af
D:
	bv = m.G1
	if bv == 0 {
		goto E
	}
	A = p
	B = I
F:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
b:
	bD = m.G1
	if bD == 0 {
		goto J
	}
K:
	m.StepsLeft = c
	return
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(l)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bO = *(*int64)(unsafe.Add(a, uint32(l)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = ar
	L = au
	N = as
	O = at
	J = bO
	goto e
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = j
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = k
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 24
	m.StepsLeft = c
	return
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	e = aB
	goto g
h:
	aD = m.G0
	P = aD - 16
	m.G0 = P
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE != 2 {
		goto L
	}
	C = 0
M:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aF == 2 {
		goto N
	}
	Q = C | 16
O:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	s = Q
	t = base.B2i32(aG&4 == 0)
	d = P
	goto i
L:
	C = 8
	goto M
N:
	Q = C
	goto O
j:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+96))
	f = bP
	goto o
k:
	u = 0
	aJ = m.G1
	if aJ == 2 {
		goto P
	}
	v = u
	S = u
	T = u
Q:
	aR = m.G1
	if aR == 2 {
		goto R
	}
	U = u
S:
	aY = m.G1
	if aY == 0 {
		goto T
	}
	E = S
	x = T
U:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(U == V) != 0 {
		goto V
	}
W:
	a3 = m.G1
	if a3 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bd = m.G1
	if bd == 1 {
		h = s
		i = t
		k = J
		j = 0
		goto a
	}
	K = al
	goto l
P:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	v = aO
	S = aQ
	T = aP
	goto Q
Y:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = W
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(F))) = v
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	al = 0
	goto c
R:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	U = aX
	goto S
T:
	aZ = m.G0
	w = aZ - 16
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	E = w + 8
	x = w
	goto U
V:
	W = 0
	m.StepsLeft = c - 1
	a1 = Fn12463(m, W, 1000000000, E)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto Y
	}
	goto W
X:
	bQ = *(*int64)(unsafe.Add(a, uint32(x)+8))
	ak = base.I64_div_u_s(bQ, int64(1000000000))
	if v != 0 {
		goto Z
	}
aa:
	m.G0 = x + 16
	al = ak
	goto c
Z:
	*(*int64)(unsafe.Add(a, uint32(v))) = ak
	goto aa
m:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	goto n
p:
	*(*uint32)(unsafe.Add(a, uint32(d)+10)) = uint32(f)
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(s)
	bg = 8
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bg)
	bh = 35615
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(bi)
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 9 {
		goto ab
	}
	G = 0
ac:
	if X == 1 {
		goto ad
	}
	Y = G
ae:
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(Y)
	y = d + 6
	H = G
	goto q
ab:
	G = 2
	goto ac
ad:
	Y = 4
	goto ae
r:
	m.StepsLeft = c - 1
	Fn1908(m, b, y, 10)
	a = m.M
	c = m.StepsLeft
	Z = 1
	bk = m.G1
	if bk == Z {
		h = y
		i = H
		k = f
		j = Z
		goto a
	}
	goto s
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = aa
	z = base.B2i32(aa == 2)
	goto u
v:
	if z != 0 {
		ae = g
		af = z
		goto B
	}
	ab = g + 16
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bn&32 != 0 {
		goto af
	}
	ac = ab
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = bp
	o = ac
	goto w
af:
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bo
	goto ag
x:
	m.StepsLeft = c - 1
	Fn1908(m, b, o, n)
	a = m.M
	c = m.StepsLeft
	br = m.G1
	if br == 1 {
		h = n
		i = o
		k = f
		j = 2
		goto a
	}
	goto y
z:
	ad = 1
	m.StepsLeft = c - 1
	Fn1908(m, b, 27705936, ad)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == ad {
		h = n
		i = o
		k = f
		j = 3
		goto a
	}
	goto A
C:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	p = ag
	I = base.B2i32(ag == 2)
	goto D
E:
	if I != 0 {
		goto b
	}
	ah = p + 16
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if bw&32 != 0 {
		goto ah
	}
	ai = ah
ai:
	by = *(*int32)(unsafe.Add(a, uint32(p)+12))
	A = by
	B = ai
	goto F
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bx
	goto ai
G:
	m.StepsLeft = c - 1
	Fn1908(m, b, B, A)
	a = m.M
	c = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		h = A
		i = B
		k = f
		j = 4
		goto a
	}
	goto H
I:
	aj = 1
	m.StepsLeft = c - 1
	Fn1908(m, b, 27705936, aj)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == aj {
		h = A
		i = B
		k = f
		j = 5
		goto a
	}
	goto b
J:
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bE | 256
	m.G0 = d + 16
	goto K
}
func Fn2002(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bo, bp, bq, br, bs, F, bt, bu, bv, bw, f, G, aB, aC, bx int32
	var by, bz, bA, bB, bC, bD, g, bE, bF, aD, e, h, bG, bH, u, bI int32
	var aE, bJ, aF, bK, bL, H, bM, ab, bN, bO, bP, bQ, bR, ac, bS, bT int32
	var bU, d, aG, aH, bV, bW, bX, bY, bZ, b0, b1, aI, b2, b3, aJ, ad int32
	var I, b4, b5, b6, aK, b7, b8, J, ae, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, af, ci, cj, ck, aL, cl, cm, ag, cn, p, co, cp, cq, cr int32
	var cs, v, ct, cu, cv, cw, cx, K, aM, aN, aO, aP, cy, cz, cA, cB int32
	var cC, cD, cE, L, cF, cG, aQ, aR, aS, ah, cH, cI, w, x, y, N int32
	var cJ, aT, O, cK, aU, cL, cM, z, cN, aV, q, aW, cO, aX, P, cP int32
	var cQ, aY, cR, r, cS, ai, cT, Q, cU, cV, aj, cW, cX, aZ, cY, ak int32
	var al, am, an, cZ, c0, c1, c2, c3, c4, A, c5, c6, c7, a0, c8, ao int32
	var c9, R, da, db, dc, a1, o, a2, dd, de, S, df, ap, dg, a3, T int32
	var U, dh, a4, di, dj, dk, dl, dm, s, dn, do, dp, dq, dr, ds, aq int32
	var ar, as, at, B, a5, dt, du, dv, dw, dx, dy, dz, a6, dA, dB, au int32
	var av, dC, a7, dD, dE, a8, dF, dG, dH, dI, dJ, dK, dL, t, dM, dN int32
	var dO, a9, dP, ba, dQ, i, bb, dR, C, dS, dT, dU, dV, V, dW, bc int32
	var dX, dY, dZ, bd, d0, D, d1, W, d2, be, d3, d4, d5, d6, d7, bf int32
	var d8, d9, c, bg, ea, eb, ec, ed, ee, ef, eg, bh, eh, ei, bi, aw int32
	var ej, bj, ek, el, X, ax, ay, bk, em, en, eo, ep, eq, er, es, et int32
	var bl, eu, ev, ew, az, ex, bm, ey, aA, Y, ez, eA, eB, E, eC, j int32
	var k, l, n, eD, eE, eF, eG, eH, eI, Z, eJ, eK, eL int32
	var bn int64
	_ = eA
	aa = 0
	bo = m.G1
	if bo == 2 {
		goto h
	}
	f = l0
	G = l1
	aB = aa
	aC = aa
i:
	bx = m.G1
	if bx == 2 {
		goto j
	}
	g = aa
k:
	bE = m.G1
	if bE == 0 {
		goto l
	}
	e = aB
	h = aC
m:
	bG = m.G1
	if bG == 0 {
		goto n
	}
	u = G
o:
	bI = m.G1
	if u != 0 {
		goto p
	}
	aE = 1
q:
	if aE != 0 {
		goto r
	}
	ag = u
s:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
	ao = ag
u:
	c9 = m.G1
	if c9 == 0 {
		o = ao
		a2 = h
		goto v
	}
	R = ao
w:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
	a1 = h
y:
	o = R
	a2 = a1
v:
	dd = m.G1
	if dd == 0 {
		goto z
	}
	S = a2
A:
	df = m.G1
	if df == 0 {
		goto B
	}
	T = f
	U = S
C:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 4) != 0 {
		goto D
	}
	ba = T
E:
	dQ = m.G1
	if dQ == 0 {
		E = o
		goto b
	}
	i = ba
	bb = U
F:
	dR = m.G1
	if dR != 0 {
		goto G
	}
	C = base.B2i32(o != 2)
H:
	dS = m.G1
	if dS == 0 {
		goto I
	}
	V = o
J:
	dW = m.G1
	if V != 0 {
		goto K
	}
	bc = 1
L:
	if bc != 0 {
		goto M
	}
	D = i
N:
	d1 = m.G1
	if d1 == 0 {
		goto O
	}
	W = V
P:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 6) != 0 {
		goto Q
	}
	bm = D
R:
	ey = m.G1
	if ey == 0 {
		E = W
		goto b
	}
	aA = bm
	Y = W
S:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(g == 7) != 0 {
		goto T
	}
U:
	E = Y
b:
	eC = m.G1
	if eC == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	bu = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	f = bt
	G = bw
	aB = bu
	aC = bv
	goto i
a:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = n
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = l
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 16
	m.StepsLeft = b
	return 0
j:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	g = bD
	goto k
l:
	bF = m.G0
	aD = bF - 48
	m.G0 = aD
	e = aD
	h = base.B2i32(G != 2)
	goto m
n:
	if h != 0 {
		R = G
		goto w
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+52))
	u = base.B2i32(bH != 2)
	goto o
p:
	aE = bI
	goto q
r:
	bJ = m.G1
	aF = 0
	if base.B2i32(bJ == aF)|base.B2i32(g == aF) != 0 {
		goto W
	}
	H = u
X:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 1) != 0 {
		goto Y
	}
Z:
	cm = m.G1
	if cm == 0 {
		E = H
		goto b
	}
	ag = H
	goto s
W:
	m.StepsLeft = b - 1
	bK = Fn1975(m, f)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		j = f
		k = u
		l = h
		n = 0
		goto a
	}
	H = bK
	goto X
Y:
	ab = 0
	bN = m.G1
	if bN == 2 {
		goto aa
	}
	d = f
	aG = ab
	aH = ab
ab:
	bV = m.G1
	if bV == 2 {
		goto ac
	}
	aI = ab
ad:
	b2 = m.G1
	if b2 == 0 {
		goto ae
	}
	aJ = aG
	ad = aH
af:
	I = aJ
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
ai:
	b6 = m.G1
	aK = 0
	if base.B2i32(b6 == aK)|base.B2i32(aI == aK) != 0 {
		goto aj
	}
ak:
	b8 = m.G1
	if b8 == 0 {
		goto al
	}
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
e:
	aL = 1
	cl = m.G1
	if cl == aL {
		j = f
		k = H
		l = h
		n = aL
		goto a
	}
	goto Z
aa:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(ac)))
	bT = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	d = bS
	aG = bT
	aH = bU
	goto ab
ao:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(af))) = d
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ad
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	goto e
ac:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aI = b1
	goto ad
ae:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aJ = b3
	ad = d + 8
	goto af
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if b5 == I+8 {
		goto ap
	}
aq:
	goto ai
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	goto aq
aj:
	m.StepsLeft = b - 1
	Fn1962(m, I)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto ao
	}
	goto ak
al:
	J = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if J == ad {
		goto am
	}
	ae = *(*int32)(unsafe.Add(a, uint32(J)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ae
	ca = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	I = ae
	goto ag
an:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = bn
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bn
	goto e
t:
	p = 0
	co = m.G1
	if co == 2 {
		goto ar
	}
	K = p
	aM = p
	aN = p
	aO = p
	aP = p
as:
	cy = m.G1
	if cy == 2 {
		goto at
	}
	L = p
au:
	cF = m.G1
	if cF == 0 {
		goto av
	}
	w = aM
	x = aN
	y = aO
	N = aP
aw:
	cJ = m.G1
	if cJ == 0 {
		goto ax
	}
	O = K
ay:
	cK = m.G1
	aU = 0
	if base.B2i32(cK == aU)|base.B2i32(L == aU) != 0 {
		goto az
	}
	z = w
aA:
	cN = m.G1
	if cN == 0 {
		goto aB
	}
	q = O
	aW = z
aC:
	cO = m.G1
	if cO == 0 {
		goto aD
	}
	P = aW
aE:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(L == 1) != 0 {
		goto aF
	}
	r = P
aG:
	cS = m.G1
	if cS == 0 {
		goto aH
	}
	ai = x
aI:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(L == 2) != 0 {
		goto aJ
	}
	aj = q
aK:
	cW = m.G1
	if cW == 0 {
		goto aL
	}
aM:
	aZ = r
aN:
	cY = m.G1
	if cY == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c8 = m.G1
	if c8 == 1 {
		j = f
		k = ag
		l = h
		n = 2
		goto a
	}
	ao = a0
	goto u
ar:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	K = ct
	aM = cx
	aN = cu
	aO = cv
	aP = cw
	goto as
c:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = an
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = N
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 20
	a0 = 0
	goto f
at:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	L = cE
	goto au
av:
	cG = m.G0
	aQ = cG - 16
	m.G0 = aQ
	aR = K + 17
	aS = 24
	if uint32(aS) < uint32(aR) {
		goto aP
	}
	ah = aS
aQ:
	m.StepsLeft = b - 1
	cH = Fn5767(m, ah)
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, _consts[2]))
	w = base.B2i32(cH == 0)
	x = ah
	y = aQ
	N = cI
	goto aw
aP:
	ah = aR
	goto aQ
ax:
	if w != 0 {
		q = K
		aW = w
		goto aC
	}
	m.StepsLeft = b - 1
	aT = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aT
	O = aT
	goto ay
az:
	m.StepsLeft = b - 1
	cL = Fn5613(m, O, N, 5, x)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		ak = O
		al = w
		am = x
		an = 0
		goto c
	}
	z = cL
	goto aA
aB:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(z+16))) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(z+12))) = aV
	aZ = z
	goto aN
aD:
	m.StepsLeft = b - 1
	aX = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aX
	P = aX
	goto aE
aF:
	m.StepsLeft = b - 1
	cQ = Fn5613(m, P, N, 8197, 24)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cR = m.G1
	if cR == aY {
		ak = q
		al = P
		am = x
		an = aY
		goto c
	}
	r = cQ
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(r+20))) = q
	*(*int64)(unsafe.Add(a, uint32(r+12))) = 0
	ai = r + 16
	goto aI
aJ:
	Q = 1
	m.StepsLeft = b - 1
	cU = Fn5815(m, Q, q, Q, Q)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == Q {
		ak = q
		al = r
		am = ai
		an = 2
		goto c
	}
	aj = cU
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(cX)
	goto aM
aO:
	m.G0 = y + 16
	a0 = aZ
	goto f
x:
	m.StepsLeft = b - 1
	db = Fn9488(m, R, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		j = f
		k = R
		l = h
		n = 3
		goto a
	}
	a1 = db
	goto y
z:
	de = *(*int32)(unsafe.Add(a, uint32(f)+52))
	S = base.B2i32(de == 2)
	goto A
B:
	if S != 0 {
		i = f
		bb = S
		goto F
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ap
	dg = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(e))) = dg
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = e + 44
	a3 = e + 16
	T = a3
	U = a3
	goto C
D:
	a4 = 0
	di = m.G1
	if di == 2 {
		goto aR
	}
	aq = 1259
	ar = T
	as = 1260
	at = U
	B = e
	a5 = a4
aS:
	dt = m.G1
	if dt == 2 {
		goto aT
	}
	a6 = a4
aU:
	dA = m.G1
	if dA == 0 {
		goto aV
	}
	av = a5
aW:
	dC = m.G1
	a7 = 0
	if base.B2i32(dC == a7)|base.B2i32(a6 == a7) != 0 {
		goto aX
	}
	a8 = B
aY:
	dF = m.G1
	if dF == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dP = m.G1
	if dP == 1 {
		j = T
		k = o
		l = U
		n = 4
		goto a
	}
	ba = a9
	goto E
aR:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 24
	dm = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	do = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aq = dn
	ar = do
	as = dp
	at = dq
	B = dr
	a5 = ds
	goto aS
a0:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = av
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 24
	a9 = 0
	goto g
aT:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	a6 = dz
	goto aU
aV:
	dB = m.G0
	au = dB - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = B
	av = au
	goto aW
aX:
	m.StepsLeft = b - 1
	dD = Fn5262(m, aq, ar, as, at, B)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a0
	}
	a8 = dD
	goto aY
aZ:
	m.G0 = av + 16
	a9 = a8
	goto g
G:
	C = bb
	goto H
I:
	if C != 0 {
		aA = i
		Y = o
		goto S
	}
	dT = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(i)))
	V = base.B2i32(dU-dV == -1)
	goto J
K:
	bc = dW
	goto L
M:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 5) != 0 {
		goto a1
	}
	bd = i
a2:
	d0 = m.G1
	if d0 == 0 {
		goto a3
	}
	D = bd
	goto N
a1:
	m.StepsLeft = b - 1
	dY = Fn1968(m, i, 0, -1)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		j = i
		k = V
		l = C
		n = 5
		goto a
	}
	bd = dY
	goto a2
a3:
	E = 2
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(D))) = -1
	W = 2
	goto P
Q:
	be = 0
	d3 = m.G1
	if d3 == 2 {
		goto a4
	}
	c = D
	bg = be
a5:
	ea = m.G1
	if ea == 2 {
		goto a6
	}
	bh = be
a7:
	eh = m.G1
	if eh == 0 {
		goto a8
	}
	aw = bg
a9:
	ej = m.G1
	bj = 0
	if base.B2i32(ej == bj)|base.B2i32(bh == bj) != 0 {
		goto ba
	}
bb:
	el = m.G1
	if el == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ex = m.G1
	if ex == 1 {
		j = D
		k = W
		l = C
		n = 6
		goto a
	}
	bm = az
	goto R
a4:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 8
	d7 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	c = d8
	bg = d9
	goto a5
bd:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = 0
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = c
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aw
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 8
	az = 0
	goto d
a6:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bh = eg
	goto a7
a8:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ei == bi+8 {
		goto be
	}
bf:
	aw = bi
	goto a9
be:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto bf
ba:
	m.StepsLeft = b - 1
	Fn1962(m, aw)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto bd
	}
	goto bb
bc:
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ax = base.B2i32(X != c+8)
	if ax != 0 {
		bk = *(*int32)(unsafe.Add(a, uint32(X)+12))
		em = *(*int32)(unsafe.Add(a, uint32(c)+36))
		*(*int32)(unsafe.Add(a, uint32(X)+12)) = em
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = X
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = bk
		en = *(*int32)(unsafe.Add(a, uint32(bk)))
		*(*int32)(unsafe.Add(a, uint32(c))) = en
		az = ax
		goto d
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	az = ax
	goto d
T:
	m.StepsLeft = b - 1
	eA = Fn1967(m, aA, Y, -1)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		j = aA
		k = Y
		l = C
		n = 7
		goto a
	}
	goto U
V:
	m.G0 = e + 48
	m.StepsLeft = b
	return E
}
func Fn2020(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aa, ab, ac, ad, ae, g, af, ag, ah, ai, b, d, z, v, aj int32
	var ak, al, am, an, ao, ap, e, aq, h, ar, A, as, i, j, at, B int32
	var au, C, D, w, av, aw, ax, E, k, ay, az, F, f, aA, l, aB int32
	var aC, G, aD, H, n, I, J, aE, x, aF, aG, aH, K, o, aI, L int32
	var aJ, aK, aL, N, aM, O, P, Q, aN, aO, aP, p, aQ, R, aR, S int32
	var aS, aT, T, aU, aV, U, aW, aX, y, aY, aZ, a0, a1, V, W, a2 int32
	var X, a3, a4, Y, a5, a6, Z, a7, q, r, s, a8, a9, ba, bb, bc int32
	var bd, t, be, bf, bg int32
	u = 0
	aa = m.G1
	if aa == 2 {
		goto b
	}
	b = l0
	d = l1
	z = u
	v = u
c:
	aj = m.G1
	if aj == 2 {
		goto d
	}
	e = u
e:
	aq = m.G1
	if aq != 0 {
		goto f
	}
	h = base.B2i32(31 < uint32(d))
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	i = h
	j = v
i:
	at = m.G1
	B = 0
	if j&base.B2i32(at == B) == B {
		goto j
	}
	k = i
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	F = k
	f = j
m:
	aA = m.G1
	if aA != 0 {
		goto n
	}
	l = base.B2i32(255 < uint32(d))
o:
	aB = m.G1
	aC = m.G1
	if aC != 0 {
		goto p
	}
	if l != 0 {
		N = l
		goto q
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if G != 0 {
		Q = G
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = H
	I = base.B2i32(1 < uint32(aD-H))
s:
	if I != 0 {
		goto t
	}
	J = 1
u:
	if J != 0 {
		goto v
	}
	o = n
w:
	aI = m.G1
	if aI == 0 {
		goto x
	}
	N = o
q:
	aM = m.G1
	if aM == 0 {
		goto y
	}
	P = N
z:
	Q = P
r:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	p = Q
B:
	aQ = m.G1
	if p != 0 {
		goto C
	}
	R = 1
D:
	if R != 0 {
		goto E
	}
F:
	aT = m.G1
	if aT == 0 {
		goto G
	}
	y = p
H:
	aY = m.G1
	aZ = m.G1
	if aZ != 0 {
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = base.B2i32(4 < uint32(a0-a1))
J:
	if V != 0 {
		goto K
	}
	W = 1
L:
	if W != 0 {
		goto M
	}
N:
	a4 = m.G1
	if a4 == 0 {
		goto O
	}
P:
	m.StepsLeft = c
	return
b:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = af
	d = ag
	z = ah
	v = ai
	goto c
a:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = s
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	m.StepsLeft = c
	return
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	e = ap
	goto e
f:
	h = z
	goto g
h:
	if h != 0 {
		F = h
		f = v
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = A
	j = base.B2i32(A != as)
	goto i
j:
	au = m.G1
	C = 0
	if base.B2i32(au == C)|base.B2i32(e == C) != 0 {
		goto Q
	}
R:
	aw = m.G1
	if aw != 0 {
		goto S
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = ax
T:
	k = E
	goto k
Q:
	D = 0
	w = 1
	m.StepsLeft = c - 1
	Fn1974(m, b, D, w, w)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == w {
		q = i
		r = j
		s = D
		goto a
	}
	goto R
S:
	E = i
	goto T
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 1
	az = d | 160
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(az)
	m.StepsLeft = c
	return
n:
	l = F
	goto o
p:
	n = l
	I = f
	goto s
t:
	J = aB
	goto u
v:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 1) != 0 {
		goto U
	}
V:
	aG = m.G1
	if aG != 0 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = aH
X:
	o = K
	goto w
U:
	x = 1
	m.StepsLeft = c - 1
	Fn1974(m, b, 0, 2, x)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == x {
		q = n
		r = f
		s = x
		goto a
	}
	goto V
W:
	K = n
	goto X
x:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + L
	aJ = 217
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(d)
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL + L
	m.StepsLeft = c
	return
y:
	O = base.B2i32(65535 < uint32(d))
	if 65535 < uint32(d) {
		y = O
		goto H
	}
	P = O
	goto z
A:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = base.B2i32(2 < uint32(aO-aP))
	goto B
C:
	R = aQ
	goto D
E:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 2) != 0 {
		goto Y
	}
Z:
	goto F
Y:
	S = 1
	m.StepsLeft = c - 1
	Fn1974(m, b, 0, 3, S)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == S {
		q = p
		r = f
		s = 2
		goto a
	}
	goto Z
G:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 1
	aU = 218
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = 8
	aW = (d<<(uint(U)%32) | int32(uint32(d)>>(uint(U)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 2
	m.StepsLeft = c
	return
I:
	V = y
	goto J
K:
	W = aY
	goto L
M:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 3) != 0 {
		goto aa
	}
ab:
	goto N
aa:
	X = 1
	m.StepsLeft = c - 1
	Fn1974(m, b, 0, 5, X)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == X {
		q = y
		r = f
		s = 3
		goto a
	}
	goto ab
O:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 1
	a5 = 219
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = 16711935
	*(*int32)(unsafe.Add(a, uint32(a6))) = base.I32_rotr(d, int32(24))&Z | base.I32_rotr(d&Z, int32(8))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + 4
	goto P
}
func Fn2040(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aQ, aR, aS, aT, aU, k, aV, aW, aX, aY, aZ, d, f, s, ae int32
	var t, a0, a1, a2, a3, a4, a5, a6, l, a7, n, a8, a9, af, ag, S int32
	var L, i, ba, N, T, U, bb, ah, bc, bd, ai, be, aj, ak, O, al int32
	var am, an, e, u, bf, ao, bg, bh, bi, bj, bk, V, bl, bm, c, ap int32
	var bn, bo, bp, bq, br, bs, bt, o, bu, W, bv, bw, aq, ar, X, bx int32
	var as, by, bz, at, bA, bB, p, bC, bD, au, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, av, bN, bO, aw, bP, v, w, bQ, bR, bS, bT, bU, bV int32
	var Y, bW, bX, bY, ax, bZ, b0, b1, b2, ay, P, az, aA, b3, aB, b4 int32
	var b5, b6, aC, Q, b7, b8, b9, ca, x, y, z, A, cb, cc, cd, aD int32
	var aE, aF, aG, ce, cf, Z, cg, ch, ci, B, C, D, E, F, G, cj int32
	var ck, cl, cm, cn, co, q, cp, cq, cr int32
	var cs, g, ct, j, cu, cv, aa, ab, cw, ac, ad, aH, cx, H, r, R float64
	var I, aI, J float64
	var h, aJ, aK, aL, aM, aN, aO, aP int64
	K = 0
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	d = l0
	f = l1
	s = K
	ae = K
	g = float64(0)
	t = K
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	l = K
h:
	a7 = m.G1
	if a7 != 0 {
		goto i
	}
	n = base.B2i32(d == 0)
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	S = s
	L = n
	i = t
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	U = S
n:
	bb = m.G1
	ah = 0
	if base.B2i32(bb == ah)|base.B2i32(l == ah) != 0 {
		goto o
	}
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	ai = U
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	e = ai
	u = L
t:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	R = g
v:
	b0 = m.G1
	b1 = m.G1
	if b1 != 0 {
		goto w
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = ay
	az = base.B2i32(8 < uint32(b2-ay))
x:
	if az != 0 {
		goto y
	}
	aA = 1
z:
	if aA != 0 {
		goto A
	}
	Q = P
B:
	b7 = m.G1
	if b7 == 0 {
		goto C
	}
	x = Q
	y = e
	z = u
	I = R
	A = i
d:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
E:
	cd = m.G1
	if cd == 0 {
		goto F
	}
	aD = x
	aE = y
	aF = z
	aI = I
	aG = A
G:
	ce = m.G1
	if ce == 0 {
		goto H
	}
	Z = d
I:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(l == 4) != 0 {
		goto J
	}
K:
	ci = m.G1
	if ci == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cs = *(*float64)(unsafe.Add(a, uint32(k)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = aV
	f = aZ
	s = aW
	ae = aX
	g = cs
	t = aY
	goto f
b:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = G
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = F
	*(*float64)(unsafe.Add(a, uint32(q)+20)) = J
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 28
	m.StepsLeft = b
	return 0
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	l = a6
	goto h
i:
	n = ae
	goto j
k:
	if n != 0 {
		x = f
		y = s
		z = n
		I = g
		A = t
		goto d
	}
	if d&3 != 0 {
		x = f
		y = s
		z = n
		I = g
		A = t
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a9&31 != 12 {
		x = f
		y = s
		z = n
		I = g
		A = t
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = af & -2
	S = ag
	L = ag
	i = af
	goto l
m:
	N = S
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 27706132 {
		ai = N
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(N)+52))
	if T != 0 {
		N = T
		goto M
	}
	U = T
	goto n
o:
	m.StepsLeft = b - 1
	Fn5088(m, L, 27706132)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		B = d
		C = f
		D = U
		E = L
		J = g
		F = i
		G = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aj = d + 20
	ak = i & 1
	if ak == 0 {
		goto N
	}
	am = aj
	an = ak
O:
	e = am
	u = an
	goto t
N:
	O = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = base.B2i32(O == 0)
	if O == 0 {
		aD = f
		aE = O
		aF = al
		aI = g
		aG = i
		goto G
	}
	am = O
	an = al
	goto O
u:
	ao = 0
	bg = m.G1
	if bg == 2 {
		goto P
	}
	c = f
	ap = ao
	j = float64(0)
Q:
	bn = m.G1
	if bn == 2 {
		goto R
	}
	o = ao
S:
	bu = m.G1
	if bu != 0 {
		goto T
	}
	W = base.B2i32(c == 0)
U:
	bv = m.G1
	if bv == 0 {
		goto V
	}
	X = W
W:
	bx = m.G1
	as = 0
	if base.B2i32(bx == as)|base.B2i32(o == as) != 0 {
		goto X
	}
Y:
	bz = m.G1
	if bz == 0 {
		goto Z
	}
	at = X
aa:
	bA = m.G1
	if bA == 0 {
		goto ab
	}
	p = at
ac:
	bC = m.G1
	if bC == 0 {
		goto ad
	}
ae:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(o == 1) != 0 {
		goto af
	}
	aa = j
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
	ab = aa
ai:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(o == 2) != 0 {
		goto aj
	}
	ac = ab
ak:
	bI = m.G1
	if bI == 0 {
		goto al
	}
	ad = ac
am:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(o == 3) != 0 {
		goto an
	}
ao:
	bL = m.G1
	if bL == 0 {
		goto ap
	}
	aH = ad
aq:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(o == 4) != 0 {
		goto ar
	}
	aw = c
as:
	bP = m.G1
	if bP == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ax = 1
	bZ = m.G1
	if bZ == ax {
		B = d
		C = f
		D = e
		E = u
		J = g
		F = i
		G = ax
		goto b
	}
	R = r
	goto v
P:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 16
	bk = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(V)))
	ct = *(*float64)(unsafe.Add(a, uint32(V)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c = bl
	ap = bm
	j = ct
	goto Q
c:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = w
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = c
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = v
	*(*float64)(unsafe.Add(a, uint32(Y)+8)) = H
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 16
	r = float64(0)
	goto a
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
	W = ap
	goto U
V:
	if W == 0 {
		goto au
	}
av:
	aq = 0
	ar = base.B2i32(c&1 == aq)
	if ar == aq {
		goto aw
	}
	X = ar
	goto W
au:
	bw = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		at = bw
		goto aa
	}
	goto av
aw:
	r = base.F64_convert_i32_s(c >> 1)
	goto a
X:
	m.StepsLeft = b - 1
	Fn5110(m, c, 25187715)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		v = X
		H = j
		w = 0
		goto c
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	p = bB&31 - 4
	goto ac
ad:
	switch p {
	case 0:
		goto ax
	case 1:
		ad = j
		goto am
	default:
		aH = j
		goto aq
	case 6:
	case 11:
		ab = j
		goto ai
	}
	goto ae
ax:
	cu = *(*float64)(unsafe.Add(a, uint32(c+12)))
	r = cu
	goto a
af:
	m.StepsLeft = b - 1
	cv = Fn4245(m, c)
	a = m.M
	b = m.StepsLeft
	au = 1
	bE = m.G1
	if bE == au {
		v = p
		H = j
		w = au
		goto c
	}
	aa = cv
	goto ag
ah:
	r = aa
	goto a
aj:
	m.StepsLeft = b - 1
	cw = Fn7657(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		v = p
		H = ab
		w = 2
		goto c
	}
	ac = cw
	goto ak
al:
	r = ac
	goto a
an:
	m.StepsLeft = b - 1
	Fn5110(m, c, 25187715)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		v = p
		H = ad
		w = 3
		goto c
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	av = 4
	m.StepsLeft = b - 1
	bN = Fn7634(m, c, av, 25187715, 3505)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		v = p
		H = aH
		w = av
		goto c
	}
	aw = bN
	goto as
at:
	cx = *(*float64)(unsafe.Add(a, uint32(aw+12)))
	r = cx
	goto a
w:
	P = f
	az = u
	goto x
y:
	aA = b0
	goto z
A:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(l == 2) != 0 {
		goto ay
	}
az:
	b5 = m.G1
	if b5 != 0 {
		goto aA
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = b6
aB:
	Q = aC
	goto B
ay:
	aB = 1
	m.StepsLeft = b - 1
	Fn1974(m, e, 0, 9, aB)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == aB {
		B = d
		C = P
		D = e
		E = u
		J = R
		F = i
		G = 2
		goto b
	}
	goto az
aA:
	aC = P
	goto aB
C:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q + 1
	b8 = 203
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(b8)
	h = base.I64_reinterpret_f64(R)
	aJ = 56
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = 40
	aL = 65280
	aM = 24
	aN = 16711680
	aO = 8
	aP = 4278190080
	*(*int64)(unsafe.Add(a, uint32(b9))) = int64(uint64(h)>>(uint(aK)%64))&aL | int64(uint64(h)>>(uint(aJ)%64)) | (int64(uint64(h)>>(uint(aM)%64))&aN | int64(uint64(h)>>(uint(aO)%64))&aP) | (h&aP<<(uint(aO)%64) | h&aN<<(uint(aM)%64) | (h<<(uint(aJ)%64) | h&aL<<(uint(aK)%64)))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ca + 8
	m.StepsLeft = b
	return d
D:
	m.StepsLeft = b - 1
	Fn5089(m, d, 25217746)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		B = d
		C = x
		D = y
		E = z
		J = I
		F = A
		G = 3
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cf = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = cf
	goto I
J:
	m.StepsLeft = b - 1
	Fn5048(m, Z, 25186667, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		B = Z
		C = aD
		D = aE
		E = aF
		J = aI
		F = aG
		G = 4
		goto b
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aw, ax, ay, az, aA, r, aB, aC, aD, aE, aF, aG, c, d, I int32
	var X, Y, u, aH, aI, aJ, aK, aL, aM, aN, f, aO, Z, J, s, v int32
	var g, aP, aQ, aa, ab, K, w, e, aR, D, L, N, aS, ac, aT, aU int32
	var ad, aV, ae, O, af, h, x, aW, aX, aY, ag, aZ, ah, i, a0, E int32
	var a1, P, a2, a3, a4, a5, a6, ai, a7, a8, F, aj, a9, ba, bb, bc int32
	var bd, be, bf, ak, bg, al, j, am, bh, bi, bj, an, bk, bl, Q, bm int32
	var ao, bn, bo, bp, bq, br, bs, bt, ap, bu, bv, bw, aq, bx, ar, by int32
	var bz, G, bA, bB, bC, y, z, A, B, bD, bE, bF, R, S, T, U int32
	var bG, bH, H, bI, bJ, bK, as, V, at, au, av, bL, bM, W, bN, bO int32
	var bP, k, l, n, o, p, q, bQ, bR, bS, bT, bU, bV, t, bW, bX int32
	var bY int32
	C = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	c = l0
	d = l1
	I = l2
	X = C
	Y = C
	u = C
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	f = C
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	s = I
	v = X
	g = Y
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	K = s
	w = v
	e = u
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	N = K
n:
	aS = m.G1
	ac = 0
	if base.B2i32(aS == ac)|base.B2i32(f == ac) != 0 {
		goto o
	}
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	ad = N
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	h = ad
	x = w
t:
	aW = m.G1
	if aW|x != 0 {
		goto u
	}
	i = d >> 1
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	E = x
x:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	ar = E
z:
	by = m.G1
	if by == 0 {
		goto A
	}
	G = ar
B:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	bC = m.G1
	if bC == 0 {
		goto E
	}
	y = i
	z = h
	A = G
	B = e
b:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	bF = m.G1
	if bF == 0 {
		goto H
	}
	R = y
	S = z
	T = A
	U = B
I:
	bG = m.G1
	if bG == 0 {
		goto J
	}
	H = c
K:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	bK = m.G1
	if bK == 0 {
		goto N
	}
	as = H
	V = R
	at = S
	au = T
	av = U
O:
	bL = m.G1
	if bL == 0 {
		goto P
	}
	W = as
Q:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
S:
	bP = m.G1
	if bP == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 24
	aA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = aB
	d = aG
	I = aC
	X = aD
	Y = aE
	u = aF
	goto f
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = q
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 24
	m.StepsLeft = b
	return 0
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	f = aN
	goto h
i:
	Z = m.G0
	J = Z - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = I
	s = base.B2i32(c == 0)
	v = Z
	g = J
	goto j
k:
	if s != 0 {
		y = d
		z = s
		A = v
		B = u
		goto b
	}
	if c&3 != 0 {
		y = d
		z = s
		A = v
		B = u
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&31 != 12 {
		y = d
		z = s
		A = v
		B = u
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = aa & -2
	K = ab
	w = ab
	e = aa
	goto l
m:
	D = K
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 27706132 {
		ad = D
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if L != 0 {
		D = L
		goto U
	}
	N = L
	goto n
o:
	m.StepsLeft = b - 1
	Fn5088(m, w, 27706132)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		k = c
		l = d
		n = N
		o = w
		p = e
		q = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ae = c + 20
	if e&1 == 0 {
		goto V
	}
	af = ae
W:
	h = af
	x = base.B2i32(d&1 == 0)
	goto t
V:
	O = *(*int32)(unsafe.Add(a, uint32(ae)))
	if O == 0 {
		R = d
		S = O
		T = w
		U = e
		goto I
	}
	af = O
	goto W
u:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 1) != 0 {
		goto X
	}
	ah = d
Y:
	i = ah
	goto v
X:
	m.StepsLeft = b - 1
	aY = Fn7419(m, d)
	a = m.M
	b = m.StepsLeft
	ag = 1
	aZ = m.G1
	if aZ == ag {
		k = c
		l = d
		n = h
		o = x
		p = e
		q = ag
		goto a
	}
	ah = aY
	goto Y
w:
	if uint32(i-128) <= 4294967039 {
		as = c
		V = i
		at = h
		au = x
		av = e
		goto O
	}
	E = g + 12
	goto x
y:
	P = 0
	a2 = m.G1
	if a2 == 2 {
		goto Z
	}
	F = E
	aj = P
aa:
	a9 = m.G1
	if a9 == 2 {
		goto ab
	}
	ak = P
ac:
	bg = m.G1
	if bg == 0 {
		goto ad
	}
	j = aj
	am = P
ae:
	bh = m.G1
	if bh == 0 {
		goto af
	}
ag:
	bj = m.G1
	an = 0
	if base.B2i32(bj == an)|base.B2i32(ak == an) != 0 {
		goto ah
	}
	Q = j
ai:
	bm = m.G1
	if bm == 0 {
		goto aj
	}
ak:
	ao = Q
al:
	bn = m.G1
	if bn == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bx = m.G1
	if bx == 1 {
		k = c
		l = i
		n = h
		o = E
		p = e
		q = 2
		goto a
	}
	ar = aq
	goto z
Z:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	F = a7
	aj = a8
	goto aa
an:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = F
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = j
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	aq = 0
	goto c
ab:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ak = bf
	goto ac
ad:
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	j = al
	am = base.B2i32(al == 0)
	goto ae
af:
	if am != 0 {
		goto d
	}
	if j&3 != 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if bi&31 == 5 {
		ao = j
		goto al
	}
d:
	goto ag
ah:
	m.StepsLeft = b - 1
	bk = Fn7634(m, j, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto an
	}
	Q = bk
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(F))) = Q
	goto ak
am:
	aq = ao
	goto c
A:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = bz
	goto B
C:
	m.StepsLeft = b - 1
	Fn2063(m, h, i, G)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		k = c
		l = i
		n = h
		o = G
		p = e
		q = 3
		goto a
	}
	goto D
E:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
F:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25217746)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		k = c
		l = y
		n = z
		o = A
		p = B
		q = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bH = *(*int32)(unsafe.Add(a, _consts[3]))
	H = bH
	goto K
L:
	m.StepsLeft = b - 1
	Fn5048(m, H, 25186667, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		k = H
		l = R
		n = S
		o = T
		p = U
		q = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	bM = *(*int32)(unsafe.Add(a, _consts[12]))
	W = bM
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5048(m, W, 25368635, g)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		k = W
		l = V
		n = at
		o = au
		p = av
		q = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2065(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aa, ab, ac, ad, ae, g, af, ag, ah, ai, b, d, z, v, aj int32
	var ak, al, am, an, ao, ap, e, aq, h, ar, A, as, i, j, at, B int32
	var au, C, D, w, av, aw, ax, E, k, ay, az, F, f, aA, l, aB int32
	var aC, G, aD, H, n, I, J, aE, x, aF, aG, aH, K, o, aI, L int32
	var aJ, aK, aL, N, aM, O, P, Q, aN, aO, aP, p, aQ, R, aR, S int32
	var aS, aT, T, aU, aV, U, aW, aX, y, aY, aZ, a0, a1, V, W, a2 int32
	var X, a3, a4, Y, a5, a6, Z, a7, q, r, s, a8, a9, ba, bb, bc int32
	var bd, t, be, bf, bg int32
	u = 0
	aa = m.G1
	if aa == 2 {
		goto b
	}
	b = l0
	d = l1
	z = u
	v = u
c:
	aj = m.G1
	if aj == 2 {
		goto d
	}
	e = u
e:
	aq = m.G1
	if aq != 0 {
		goto f
	}
	h = base.B2i32(31 < uint32(d))
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	i = h
	j = v
i:
	at = m.G1
	B = 0
	if j&base.B2i32(at == B) == B {
		goto j
	}
	k = i
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	F = k
	f = j
m:
	aA = m.G1
	if aA != 0 {
		goto n
	}
	l = base.B2i32(255 < uint32(d))
o:
	aB = m.G1
	aC = m.G1
	if aC != 0 {
		goto p
	}
	if l != 0 {
		N = l
		goto q
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if G != 0 {
		Q = G
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = H
	I = base.B2i32(1 < uint32(aD-H))
s:
	if I != 0 {
		goto t
	}
	J = 1
u:
	if J != 0 {
		goto v
	}
	o = n
w:
	aI = m.G1
	if aI == 0 {
		goto x
	}
	N = o
q:
	aM = m.G1
	if aM == 0 {
		goto y
	}
	P = N
z:
	Q = P
r:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	p = Q
B:
	aQ = m.G1
	if p != 0 {
		goto C
	}
	R = 1
D:
	if R != 0 {
		goto E
	}
F:
	aT = m.G1
	if aT == 0 {
		goto G
	}
	y = p
H:
	aY = m.G1
	aZ = m.G1
	if aZ != 0 {
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = base.B2i32(4 < uint32(a0-a1))
J:
	if V != 0 {
		goto K
	}
	W = 1
L:
	if W != 0 {
		goto M
	}
N:
	a4 = m.G1
	if a4 == 0 {
		goto O
	}
P:
	m.StepsLeft = c
	return
b:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = af
	d = ag
	z = ah
	v = ai
	goto c
a:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = s
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	m.StepsLeft = c
	return
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	e = ap
	goto e
f:
	h = z
	goto g
h:
	if h != 0 {
		F = h
		f = v
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = A
	j = base.B2i32(A != as)
	goto i
j:
	au = m.G1
	C = 0
	if base.B2i32(au == C)|base.B2i32(e == C) != 0 {
		goto Q
	}
R:
	aw = m.G1
	if aw != 0 {
		goto S
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = ax
T:
	k = E
	goto k
Q:
	D = 0
	w = 1
	m.StepsLeft = c - 1
	Fn1974(m, b, D, w, w)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == w {
		q = i
		r = j
		s = D
		goto a
	}
	goto R
S:
	E = i
	goto T
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 1
	az = d | 160
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(az)
	m.StepsLeft = c
	return
n:
	l = F
	goto o
p:
	n = l
	I = f
	goto s
t:
	J = aB
	goto u
v:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 1) != 0 {
		goto U
	}
V:
	aG = m.G1
	if aG != 0 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = aH
X:
	o = K
	goto w
U:
	x = 1
	m.StepsLeft = c - 1
	Fn1974(m, b, 0, 2, x)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == x {
		q = n
		r = f
		s = x
		goto a
	}
	goto V
W:
	K = n
	goto X
x:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + L
	aJ = 217
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(d)
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL + L
	m.StepsLeft = c
	return
y:
	O = base.B2i32(65535 < uint32(d))
	if 65535 < uint32(d) {
		y = O
		goto H
	}
	P = O
	goto z
A:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = base.B2i32(2 < uint32(aO-aP))
	goto B
C:
	R = aQ
	goto D
E:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 2) != 0 {
		goto Y
	}
Z:
	goto F
Y:
	S = 1
	m.StepsLeft = c - 1
	Fn1974(m, b, 0, 3, S)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == S {
		q = p
		r = f
		s = 2
		goto a
	}
	goto Z
G:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 1
	aU = 218
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = 8
	aW = (d<<(uint(U)%32) | int32(uint32(d)>>(uint(U)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 2
	m.StepsLeft = c
	return
I:
	V = y
	goto J
K:
	W = aY
	goto L
M:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 3) != 0 {
		goto aa
	}
ab:
	goto N
aa:
	X = 1
	m.StepsLeft = c - 1
	Fn1974(m, b, 0, 5, X)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == X {
		q = y
		r = f
		s = 3
		goto a
	}
	goto ab
O:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 1
	a5 = 219
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = 16711935
	*(*int32)(unsafe.Add(a, uint32(a6))) = base.I32_rotr(d, int32(24))&Z | base.I32_rotr(d&Z, int32(8))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + 4
	goto P
}
func Fn2129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	aG = Fn5787(m, 1028)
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
	aK = *(*int32)(unsafe.Add(a, _consts[13]))
	if aK != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn12704(m, c)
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
	aa = *(*int32)(unsafe.Add(a, _consts[14]))
	if aa == 0 {
		goto K
	}
	n = aa
L:
	if n == 0 {
		u = n
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, _consts[15]))
	if aM != 0 {
		u = n
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n+328)))
	m.StepsLeft = b - 1
	Fn5712(m, aN, c)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	aO = Fn5594(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5712(m, aO, c)
	a = m.M
	b = m.StepsLeft
	goto e
K:
	m.StepsLeft = b - 1
	N = Fn11105(m)
	a = m.M
	b = m.StepsLeft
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
	aR = Fn5787(m, 1028)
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
	aX = Fn3978(m, 3, f)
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
	Fn5618(m, G, i)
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
func Fn2131(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, ar, as, at, au, av, B, aw, ax, ay, S, d, n, az, aA, aB int32
	var aC, aD, aE, aF, e, aG, o, T, aH, b, p, aI, U, aJ, aK, aL int32
	var aM, aN, aO, aP, q, aQ, aR, aS, aT, aU, aV, aW, C, aX, V, aY int32
	var aZ, r, a0, a1, W, a2, X, a3, Y, Z, a4, a5, a6, a7, a8, aa int32
	var a9, ba, bb, bc, bd, ab, be, s, bf, ac, bg, t, bh, D, bi, bj int32
	var bk, bl, bm, u, bn, bo, bp, bq, E, g, ad, ae, br, bs, bt, bu int32
	var bv, bw, bx, F, by, bz, af, bA, h, G, bB, ag, bC, bD, H, bE int32
	var v, bF, I, bG, bH, ah, bI, ai, aj, bJ, bK, bL, bM, bN, bO, w int32
	var bP, bQ, bR, ak, al, bS, f, am, bT, i, bU, bV, bW, bX, bY, bZ int32
	var J, b0, b1, b2, x, y, K, b3, b4, b5, b6, b7, b8, b9, z, ca int32
	var an, cb, cc, A, cd, ao, ce, cf, cg, ch, ci, L, N, cj, ck, cl int32
	var cm, cn, co, O, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, P, cD, cE, cF, cG, cH, cI, cJ, cK, ap, cL, cM, cN, cO int32
	var cP, cQ, cR, aq, cS, cT, cU, cV, cW, cX, cY, j, k, l, cZ, c0 int32
	var c1, c2, c3, c4, Q, c5, c6, c7 int32
	_ = cg
	R = 0
	ar = m.G1
	if ar == 2 {
		goto i
	}
	S = l0
	d = l1
	n = l2
j:
	az = m.G1
	if az == 2 {
		goto k
	}
	e = R
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	o = S
	T = R
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	p = o
p:
	aI = m.G1
	U = 0
	if base.B2i32(aI == U)|base.B2i32(e == U) != 0 {
		goto q
	}
	s = p
r:
	bf = m.G1
	if base.B2i32(bf == 0)&base.B2i32(s != 2) != 0 {
		t = s
		goto s
	}
	ac = s
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	t = ac
s:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	f = t
w:
	am = 1
	bT = m.G1
	if bT != 0 {
		goto x
	}
	i = d<<(uint(am)%32) | am
y:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
E:
	cY = m.G1
	if cY == 0 {
		goto F
	}
	m.StepsLeft = c
	return
i:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 12
	av = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	ax = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(B)+8))
	S = aw
	d = ax
	n = ay
	goto j
b:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = l
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = n
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	m.StepsLeft = c
	return
k:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	e = aF
	goto l
m:
	o = 25228950
	T = d & 255
	goto n
o:
	switch T {
	case 0:
		ac = o
		goto t
	case 1:
		b = o
		goto a
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto L
	case 8:
		goto M
	case 9:
		goto N
	case 10:
		goto O
	case 11:
		goto P
	case 12:
		goto Q
	case 13:
		goto R
	case 14:
		goto S
	case 15:
		goto T
	case 16:
		goto U
	case 17:
		goto V
	case 18:
		goto W
	case 19:
		goto X
	case 20:
		goto Y
	case 21:
		goto Z
	case 22:
		goto aa
	case 23:
		goto ab
	case 24:
		goto ac
	case 25:
		goto ad
	case 26:
		goto ae
	default:
	}
	b = 25228972
a:
	p = b
	goto p
ae:
	b = 25228760
	goto a
ad:
	b = 25228791
	goto a
ac:
	b = 25228477
	goto a
ab:
	b = 25228502
	goto a
aa:
	b = 25228842
	goto a
Z:
	b = 25228735
	goto a
Y:
	b = 25228683
	goto a
X:
	b = 25228448
	goto a
W:
	b = 25228710
	goto a
V:
	b = 25228897
	goto a
U:
	b = 25228271
	goto a
T:
	b = 25228590
	goto a
S:
	b = 25228563
	goto a
R:
	b = 25228617
	goto a
Q:
	b = 25228815
	goto a
P:
	b = 25228394
	goto a
O:
	b = 25228929
	goto a
N:
	b = 25228420
	goto a
M:
	b = 25228343
	goto a
L:
	b = 25228318
	goto a
K:
	b = 25228872
	goto a
J:
	b = 25228295
	goto a
I:
	b = 25228370
	goto a
H:
	b = 25228534
	goto a
G:
	b = 25228640
	goto a
q:
	aJ = m.G1
	if aJ == 2 {
		goto af
	}
	q = p
ag:
	aQ = m.G1
	if aQ == 2 {
		goto ah
	}
	C = 0
ai:
	aX = m.G1
	V = 0
	if base.B2i32(aX == V)|base.B2i32(C == V) != 0 {
		goto aj
	}
	r = q
ak:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(C == 1) != 0 {
		goto al
	}
	X = r
am:
	a3 = m.G1
	if a3 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	be = m.G1
	if be == 1 {
		j = p
		k = d
		l = 0
		goto b
	}
	s = ab
	goto r
af:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	q = aP
	goto ag
e:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + aa
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Y
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + aa
	ab = 0
	goto d
ah:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	C = aW
	goto ai
aj:
	m.StepsLeft = c - 1
	aY = Fn9511(m, q)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Y = q
		Z = 0
		goto e
	}
	r = aY
	goto ak
al:
	m.StepsLeft = c - 1
	a1 = Fn10578(m, r)
	a = m.M
	c = m.StepsLeft
	W = 1
	a2 = m.G1
	if a2 == W {
		Y = r
		Z = W
		goto e
	}
	X = a1
	goto am
an:
	ab = X
	goto d
u:
	m.StepsLeft = c
	return
v:
	D = 0
	bi = m.G1
	if bi == 2 {
		goto ao
	}
	E = t
	g = n
	ad = D
	ae = D
ap:
	br = m.G1
	if br == 2 {
		goto aq
	}
	F = D
ar:
	by = m.G1
	if by == 0 {
		goto as
	}
	h = ad
	G = ae
at:
	bB = m.G1
	ag = 0
	if base.B2i32(bB == ag)|base.B2i32(F == ag) != 0 {
		goto au
	}
	H = g
av:
	bE = m.G1
	if bE == 0 {
		goto aw
	}
	v = H
ax:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(F == 1) != 0 {
		goto ay
	}
	ah = v
az:
	bI = m.G1
	if bI == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = 1
	bS = m.G1
	if bS == al {
		j = t
		k = d
		l = al
		goto b
	}
	f = ak
	goto w
ao:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 16
	bm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	E = bn
	g = bq
	ad = bo
	ae = bp
	goto ap
g:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aj
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(w))) = E
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = G
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	ak = 0
	goto f
aq:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	F = bx
	goto ar
as:
	bz = m.G0
	af = bz - 16
	m.G0 = af
	m.StepsLeft = c - 1
	bA = Fn12688(m, g)
	a = m.M
	c = m.StepsLeft
	h = af
	G = bA
	goto at
au:
	m.StepsLeft = c - 1
	bC = Fn9507(m, g, G)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		ai = g
		aj = 0
		goto g
	}
	H = bC
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	v = h + 12
	goto ax
ay:
	I = 1
	m.StepsLeft = c - 1
	bG = Fn7625(m, I, v, E)
	a = m.M
	c = m.StepsLeft
	bH = m.G1
	if bH == I {
		ai = v
		aj = I
		goto g
	}
	ah = bG
	goto az
aA:
	m.G0 = h + 16
	ak = ah
	goto f
x:
	i = d
	goto y
z:
	bV = m.G1
	if bV == 2 {
		goto aB
	}
	x = f
	y = 25275798
	K = i
aC:
	b3 = m.G1
	if b3 == 2 {
		goto aD
	}
	z = 0
aE:
	ca = m.G1
	an = 0
	if base.B2i32(ca == an)|base.B2i32(z == an) != 0 {
		goto aF
	}
	A = y
aG:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(z == 1) != 0 {
		goto aH
	}
aI:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(z == 2) != 0 {
		goto aJ
	}
aK:
	ci = m.G1
	if ci == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cs = m.G1
	if cs == 1 {
		j = f
		k = i
		l = 2
		goto b
	}
	goto A
aB:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 12
	bZ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(J)))
	b1 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	x = b0
	y = b1
	K = b2
	goto aC
c:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = N
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = K
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	goto h
aD:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	z = b9
	goto aE
aF:
	m.StepsLeft = c - 1
	cb = Fn9959(m, y)
	a = m.M
	c = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		L = y
		N = 0
		goto c
	}
	A = cb
	goto aG
aH:
	m.StepsLeft = c - 1
	Fn10670(m, x)
	a = m.M
	c = m.StepsLeft
	ao = 1
	ce = m.G1
	if ce == ao {
		L = A
		N = ao
		goto c
	}
	goto aI
aJ:
	m.StepsLeft = c - 1
	cg = Fn10674(m, x, A, K)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		L = A
		N = 2
		goto c
	}
	goto aK
B:
	m.StepsLeft = c - 1
	Fn2265(m, n)
	a = m.M
	c = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		j = f
		k = i
		l = 3
		goto b
	}
	goto C
D:
	cw = m.G1
	if cw == 2 {
		goto aL
	}
	P = f
aM:
	cD = m.G1
	cE = m.G1
	if cE == 2 {
		goto aN
	}
	ap = 0
aO:
	if base.B2i32(cD == 0)|base.B2i32(ap == 0) != 0 {
		goto aP
	}
aQ:
	cM = m.G1
	if cM == 0 {
		goto aR
	}
aS:
	cX = m.G1
	if cX == 1 {
		j = f
		k = i
		l = 4
		goto b
	}
	goto E
aL:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	P = cC
	goto aM
aT:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + aq
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = P
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aq
	goto aS
aN:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ap = cK
	goto aO
aP:
	m.StepsLeft = c - 1
	Fn5246(m, P, 6, 10)
	a = m.M
	c = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto aT
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bq, br, bs, bt, bu, f, bv, bw, bx, by, bz, bA, bB, T, d int32
	var y, ay, az, aA, aB, bC, bD, bE, bF, bG, bH, bI, g, bJ, bK, U int32
	var aC, bL, V, aD, bM, bN, bO, z, A, B, h, bP, aE, aF, bQ, bR int32
	var bS, bT, bU, W, bV, bW, bX, C, D, aG, bY, bZ, b0, b1, b2, b3 int32
	var b4, aH, b5, b6, aI, v, b7, aJ, b8, b9, X, ca, cb, cc, cd, aK int32
	var ce, cf, aL, Y, cg, ch, ci, cj, ck, cl, Z, cm, cn, co, aM, cp int32
	var i, cq, aN, cr, cs, aa, aO, aP, aQ, ct, n, cu, aR, ab, aS, cv int32
	var cw, cx, e, c, E, cy, aT, cz, cA, cB, cC, cD, ac, cE, cF, cG int32
	var F, G, aU, cH, cI, cJ, cK, cL, cM, cN, aV, cO, cP, aW, w, cQ int32
	var aX, cR, cS, ad, cT, cU, cV, cW, aY, cX, cY, aZ, ae, cZ, c0, c1 int32
	var c2, c3, c4, af, c5, c6, c7, a0, a1, c8, ag, c9, H, da, o, db int32
	var dc, dd, a2, de, a3, a4, ah, df, a5, ai, dg, dh, di, dj, dk, aj int32
	var dl, dm, dn, j, a6, a7, do, dp, dq, dr, ds, dt, du, ak, dv, dw int32
	var a8, al, I, dx, dy, J, dz, a9, dA, dB, am, dC, dD, K, dE, ba int32
	var dF, dG, an, dH, bb, bc, bd, be, dI, dJ, dK, dL, dM, dN, ao, dO int32
	var dP, dQ, dR, ap, L, dS, aq, dT, dU, N, dV, dW, dX, x, dY, O int32
	var bf, dZ, bg, ar, d0, d1, d2, d3, d4, as, d5, d6, d7, k, bh, bi int32
	var d8, d9, ea, eb, ec, ed, ee, at, ef, eg, bj, au, P, eh, ei, Q int32
	var ej, bk, ek, el, av, em, en, R, eo, bl, ep, eq, aw, er, bm, bn int32
	var bo, bp, es, et, eu, ev, ew, ex, ax, ey, ez, eA, eB, S, eC, p int32
	var q, r, s, t, eD, eE, eF, eG, eH, eI, l, eJ, eK, eL int32
	u = 0
	bq = m.G1
	if bq == 2 {
		goto o
	}
	T = l0
	d = l1
	y = l2
	ay = u
	az = u
	aA = u
	aB = u
p:
	bC = m.G1
	if bC == 2 {
		goto q
	}
	g = u
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	z = ay
	A = az
	B = aA
	h = aB
t:
	bP = m.G1
	aE = 0
	if base.B2i32(bP == aE)|base.B2i32(g == aE) != 0 {
		goto u
	}
	i = z
v:
	cq = m.G1
	if cq == 0 {
		goto w
	}
	e = i
	c = A
	E = B
x:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	ag = E
z:
	c9 = m.G1
	if c9 != 0 {
		goto A
	}
	H = base.B2i32(e == ag)
B:
	da = m.G1
	if da == 0 {
		goto C
	}
	o = H
D:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	a2 = e
F:
	de = m.G1
	if de == 0 {
		goto G
	}
	ah = a2
H:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
J:
	ap = ah
	L = o
d:
	dS = m.G1
	if dS != 0 {
		goto K
	}
	aq = base.B2i32(c == 0)
L:
	dT = m.G1
	if dT == 0 {
		goto M
	}
	N = aq
N:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
	x = N
P:
	dY = m.G1
	if dY == 0 {
		goto Q
	}
	bf = d
R:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
T:
	S = x
c:
	eC = m.G1
	if eC == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 28
	bu = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = bv
	d = bB
	y = bw
	ay = bx
	az = by
	aA = bz
	aB = bA
	goto p
a:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = t
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = h
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 28
	m.StepsLeft = b
	return 0
q:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	g = bI
	goto r
s:
	bK = m.G0
	U = 16
	aC = bK - U
	m.G0 = aC
	bL = m.G0
	V = bL - U
	m.G0 = V
	m.StepsLeft = b - 1
	aD = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aD
	bM = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+8)))
	m.G0 = V + U
	bO = *(*int32)(unsafe.Add(a, _consts[16]))
	z = bN
	A = 0
	B = bO
	h = aC
	goto t
u:
	aF = 0
	bQ = m.G1
	if bQ == 2 {
		goto V
	}
	C = z
	D = B
	aG = aF
W:
	bY = m.G1
	if bY == 2 {
		goto X
	}
	aH = aF
Y:
	b5 = m.G1
	if b5 == 0 {
		goto Z
	}
	v = aG
aa:
	b7 = m.G1
	aJ = 0
	if base.B2i32(b7 == aJ)|base.B2i32(aH == aJ) != 0 {
		goto ab
	}
	X = C
ac:
	ca = m.G1
	if ca == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cp = m.G1
	if cp == 1 {
		p = d
		q = z
		r = A
		s = B
		t = 0
		goto a
	}
	i = aM
	goto v
V:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	bW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(W)+8))
	C = bV
	D = bW
	aG = bX
	goto W
ae:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = C
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = v
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 12
	aM = 0
	goto e
X:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aH = b4
	goto Y
Z:
	b6 = m.G0
	aI = b6 - 16
	m.G0 = aI
	v = aI
	goto aa
ab:
	m.StepsLeft = b - 1
	b8 = Fn5093(m, C, 27870608)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto ae
	}
	X = b8
	goto ac
ad:
	if D == 3249 {
		goto af
	}
	cd = *(*int32)(unsafe.Add(a, uint32(X+24)))
	aK = *(*int32)(unsafe.Add(a, uint32(cd+48)))
	if aK == 0 {
		Y = 2
		goto f
	}
	m.StepsLeft = b - 1
	ce = Fn10000(m, aK, D, v+12)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ce != 0 {
		goto ag
	}
	aL = 2
ah:
	Y = aL
f:
	m.G0 = v + 16
	aM = Y
	goto e
af:
	cb = *(*int32)(unsafe.Add(a, uint32(X+24)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+52)))
	Y = cc
	goto f
ag:
	aL = cf
	goto ah
w:
	if i == 0 {
		n = A
		goto b
	}
	aN = 0
	if i&3 != 0 {
		n = aN
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if cr&31 != 12 {
		n = aN
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aa = cs & -2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 27706324 {
		goto aj
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	if aO != 0 {
		aa = aO
		goto ai
	}
	n = 0
b:
	cu = m.G0
	aR = 16
	ab = cu - aR
	m.G0 = ab
	m.StepsLeft = b - 1
	aS = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aS
	cv = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+8)))
	m.G0 = ab + aR
	cx = *(*int32)(unsafe.Add(a, _consts[17]))
	e = cw
	c = n
	E = cx
	goto x
aj:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aQ == aP {
		n = aP
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aQ)))
	n = ct
	goto b
y:
	aT = 0
	cz = m.G1
	if cz == 2 {
		goto ak
	}
	F = e
	G = E
	aU = aT
al:
	cH = m.G1
	if cH == 2 {
		goto am
	}
	aV = aT
an:
	cO = m.G1
	if cO == 0 {
		goto ao
	}
	w = aU
ap:
	cQ = m.G1
	aX = 0
	if base.B2i32(cQ == aX)|base.B2i32(aV == aX) != 0 {
		goto aq
	}
	ad = F
ar:
	cT = m.G1
	if cT == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = 1
	c8 = m.G1
	if c8 == a1 {
		p = d
		q = e
		r = c
		s = E
		t = a1
		goto a
	}
	ag = a0
	goto z
ak:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	cF = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	F = cE
	G = cF
	aU = cG
	goto al
at:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(af))) = F
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = w
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	a0 = 0
	goto g
am:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aV = cN
	goto an
ao:
	cP = m.G0
	aW = cP - 16
	m.G0 = aW
	w = aW
	goto ap
aq:
	m.StepsLeft = b - 1
	cR = Fn5093(m, F, 27870608)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto at
	}
	ad = cR
	goto ar
as:
	if G == 3249 {
		goto au
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	aY = *(*int32)(unsafe.Add(a, uint32(cW+48)))
	if aY == 0 {
		ae = 2
		goto h
	}
	m.StepsLeft = b - 1
	cX = Fn10000(m, aY, G, w+12)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cX != 0 {
		goto av
	}
	aZ = 2
aw:
	ae = aZ
h:
	m.G0 = w + 16
	a0 = ae
	goto g
au:
	cU = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+52)))
	ae = cV
	goto h
av:
	aZ = cY
	goto aw
A:
	H = ag
	goto B
C:
	if H != 0 {
		ap = e
		L = H
		goto d
	}
	o = h + 12
	goto D
E:
	m.StepsLeft = b - 1
	dc = Fn5264(m, 1338, e, o)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		p = d
		q = e
		r = c
		s = o
		t = 2
		goto a
	}
	a2 = dc
	goto F
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = base.B2i32(a3 == 0)
	if a3 == 0 {
		ap = a4
		L = o
		goto d
	}
	ah = a4
	goto H
I:
	a5 = 2
	ai = 0
	dg = m.G1
	if dg == a5 {
		goto ax
	}
	j = a5
	a6 = ai
	a7 = ai
ay:
	do = m.G1
	if do == 2 {
		goto az
	}
	ak = ai
aA:
	dv = m.G1
	if dv == 0 {
		goto aB
	}
	al = a6
	I = a7
aC:
	dx = m.G1
	if dx == 0 {
		goto aD
	}
	J = al
aE:
	dz = m.G1
	a9 = 0
	if base.B2i32(dz == a9)|base.B2i32(ak == a9) != 0 {
		goto aF
	}
	am = J
aG:
	dC = m.G1
	if dC == 0 {
		goto aH
	}
	K = j
aI:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(ak == 1) != 0 {
		goto aJ
	}
aK:
	dG = m.G1
	if dG == 0 {
		goto aL
	}
	an = K
i:
	dH = m.G1
	if dH == 0 {
		goto aM
	}
j:
	dR = m.G1
	if dR == 1 {
		p = d
		q = ah
		r = c
		s = o
		t = 3
		goto a
	}
	goto J
ax:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(aj)))
	dm = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	j = dl
	a6 = dn
	a7 = dm
	goto ay
k:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = be
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = I
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 12
	goto j
az:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	ak = du
	goto aA
aB:
	dw = m.G0
	a8 = dw - 16
	m.G0 = a8
	al = base.B2i32(j == 2)
	I = a8
	goto aC
aD:
	if al != 0 {
		an = j
		goto i
	}
	dy = *(*int32)(unsafe.Add(a, _consts[18]))
	J = dy
	goto aE
aF:
	m.StepsLeft = b - 1
	dA = Fn7610(m, j, J)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		bc = j
		bd = J
		be = 0
		goto k
	}
	am = dA
	goto aG
aH:
	if am != 0 {
		an = j
		goto i
	}
	dD = *(*int32)(unsafe.Add(a, _consts[19]))
	K = dD
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5048(m, K, 25377274, 0)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dF = m.G1
	if dF == ba {
		bc = K
		bd = am
		be = ba
		goto k
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.StepsLeft = b - 1
	bb = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(bb+76))) = an
	m.G0 = I + 16
	goto j
K:
	aq = ap
	goto L
M:
	if aq != 0 {
		goto aN
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if dU != 0 {
		*(*int32)(unsafe.Add(a, uint32(y))) = 1
		S = 2
		goto c
	}
aN:
	N = h + 8
	goto N
O:
	m.StepsLeft = b - 1
	dW = Fn5264(m, T, d, N)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		p = d
		q = N
		r = c
		s = L
		t = 4
		goto a
	}
	x = dW
	goto P
Q:
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = base.B2i32(O != 0)
	if c != 0 {
		goto aO
	}
	if O == 0 {
		S = x
		goto c
	}
	bf = O
	goto R
aO:
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	S = x
	goto c
S:
	bg = 2
	ar = 0
	d0 = m.G1
	if d0 == bg {
		goto aP
	}
	k = bg
	bh = ar
	bi = ar
aQ:
	d8 = m.G1
	if d8 == 2 {
		goto aR
	}
	at = ar
aS:
	ef = m.G1
	if ef == 0 {
		goto aT
	}
	au = bh
	P = bi
aU:
	eh = m.G1
	if eh == 0 {
		goto aV
	}
	Q = au
aW:
	ej = m.G1
	bk = 0
	if base.B2i32(ej == bk)|base.B2i32(at == bk) != 0 {
		goto aX
	}
	av = Q
aY:
	em = m.G1
	if em == 0 {
		goto aZ
	}
	R = k
a0:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(at == 1) != 0 {
		goto a1
	}
a2:
	eq = m.G1
	if eq == 0 {
		goto a3
	}
	aw = R
l:
	er = m.G1
	if er == 0 {
		goto a4
	}
m:
	eB = m.G1
	if eB == 1 {
		p = bf
		q = x
		r = c
		s = L
		t = 5
		goto a
	}
	goto T
aP:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 12
	d4 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(as)))
	d6 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	k = d5
	bh = d7
	bi = d6
	goto aQ
n:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bp
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bn
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = P
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 12
	goto m
aR:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	at = ee
	goto aS
aT:
	eg = m.G0
	bj = eg - 16
	m.G0 = bj
	au = base.B2i32(k == 2)
	P = bj
	goto aU
aV:
	if au != 0 {
		aw = k
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, _consts[18]))
	Q = ei
	goto aW
aX:
	m.StepsLeft = b - 1
	ek = Fn7610(m, k, Q)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		bn = k
		bo = Q
		bp = 0
		goto n
	}
	av = ek
	goto aY
aZ:
	if av != 0 {
		aw = k
		goto l
	}
	en = *(*int32)(unsafe.Add(a, _consts[19]))
	R = en
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5048(m, R, 25377274, 0)
	a = m.M
	b = m.StepsLeft
	bl = 1
	ep = m.G1
	if ep == bl {
		bn = R
		bo = av
		bp = bl
		goto n
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	m.StepsLeft = b - 1
	bm = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(bm+76))) = aw
	m.G0 = P + 16
	goto m
U:
	m.G0 = h + 16
	m.StepsLeft = b
	return S
}
func Fn2159(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, cU, cV, cW, cX, cY, O, cZ, c0, d, bf, c1, c2, c3, c4, c5 int32
	var c6, c7, e, c8, c9, da, l, bg, db, ar, dc, bh, dd, bi, de, df int32
	var dg, dh, di, bj, dj, x, dk, dl, dm, dn, do, dp, dq, bk, dr, as int32
	var ds, bl, dt, du, dv, dw, dx, dy, dz, dA, bm, dB, dC, dD, dE, dF int32
	var P, dG, dH, dI, dJ, dK, Q, dL, dM, dN, bn, bo, bp, dO, dP, dQ int32
	var dR, dS, dT, dU, at, dV, dW, au, bq, dX, R, S, av, dY, br, dZ int32
	var d0, o, d1, aw, d2, d3, d4, bs, d5, d6, bt, bu, bv, d7, d8, d9 int32
	var ea, eb, ec, T, ed, ee, ef, bw, bx, eg, ax, eh, y, ei, ay, ej int32
	var ek, el, em, en, by, eo, ep, t, bz, eq, er, es, et, eu, ev, ew int32
	var bA, ex, bB, G, bC, ey, bD, bE, ez, eA, eB, bF, bG, eC, eD, bH int32
	var az, eE, eF, eG, eH, eI, eJ, eK, bI, eL, eM, eN, aA, eO, z, eP int32
	var aB, eQ, eR, eS, eT, eU, bJ, eV, eW, p, bK, eX, eY, eZ, e0, e1 int32
	var e2, e3, bL, e4, aC, e5, e6, aD, aE, e7, bM, e8, bN, aF, e9, bO int32
	var bP, fa, fb, bQ, aG, fc, fd, fe, ff, fg, fh, fi, bR, fj, fk, fl int32
	var U, fm, V, fn, aH, fo, fp, fq, fr, fs, W, ft, fu, fv, fw, X int32
	var aI, bS, bT, fx, fy, fz, fA, fB, fC, fD, bU, fE, fF, fG, aJ, aK int32
	var fH, bV, fI, fJ, bW, fK, fL, fM, fN, fO, fP, fQ, Y, fR, fS, fT int32
	var bX, fU, H, fV, fW, fX, bY, fY, A, aL, fZ, aM, f0, f1, f2, f3 int32
	var f4, bZ, f5, f6, q, b0, f7, f8, f9, ga, gb, gc, gd, b1, ge, aN int32
	var gf, gg, aO, aP, gh, b2, gi, b3, aQ, gj, b4, b5, gk, gl, b6, aR int32
	var gm, gn, gp, gq, gr, gs, gt, b7, gu, gv, gw, Z, gx, B, gy, I int32
	var gz, gA, gB, gC, gD, J, gE, gF, gG, gH, gI, c, b8, b9, aS, aa int32
	var gJ, gK, gL, gM, gN, gO, gP, aT, gQ, ca, r, ab, gR, gS, C, ac int32
	var gT, aU, gU, cb, cc, cd, ad, ae, gV, ce, cf, gW, gX, aV, gY, cg int32
	var gZ, g0, g1, g2, ch, g3, ci, cj, af, ag, aW, aX, g4, g5, g6, ah int32
	var ck, cl, aY, g7, cm, g8, g9, ha, aZ, hb, hc, cn, co, hd, cp, cq int32
	var cr, cs, ct, he, hf, hg, hh, hi, hj, K, hk, hl, hm, D, hn, ai int32
	var ho, a0, hp, hq, hr, hs, ht, aj, hu, hv, hw, hx, ak, a1, cu, cv int32
	var hy, hz, hA, hB, hC, hD, hE, cw, hF, hG, hH, a2, a3, hI, cx, hJ int32
	var hK, cy, hL, hM, hN, hO, hP, hQ, hR, al, hS, hT, hU, cz, hV, L int32
	var hW, hX, hY, cA, hZ, cB, a4, h0, h1, am, h2, h3, h4, cC, a5, h5 int32
	var cD, h6, h7, h8, h9, ia, a6, ib, cE, ic, id, ie, ig, ih, ii, ij int32
	var cF, ik, cG, il, an, im, cH, cI, in, io, n, ip, cJ, cK, cL, iq int32
	var cM, ir, is, it, iu, iv, iw, ix, a7, iy, iz, iA, a8, iB, cN, cO int32
	var iC, g, h, i, iD, iE, iF, iG, iH, iI, ao, iJ, iK, iL int32
	var iM, f, cP, iN, iO, a9, u, iP, ba, iQ, iR, v, cQ, cR, s, j int64
	var iS, w, bb, iT, bc, iU, iV, cS, N, ap, iW, bd, E, F, be, cT float64
	var k float64
	aq = 0
	cU = m.G1
	if cU == 2 {
		goto t
	}
	d = l0
	bf = aq
	f = 0
	w = float64(0)
u:
	c1 = m.G1
	if c1 == 2 {
		goto v
	}
	e = aq
w:
	c8 = m.G1
	if c8 == 0 {
		goto x
	}
	l = bf
	bg = aq
y:
	db = m.G1
	if db == 0 {
		goto z
	}
A:
	dd = m.G1
	bi = 0
	if base.B2i32(dd == bi)|base.B2i32(e == bi) != 0 {
		goto B
	}
	ap = w
C:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	ax = d
E:
	eh = m.G1
	if eh == 0 {
		goto F
	}
	y = ax
	E = ap
G:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	z = l
I:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	V = y
K:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	H = V
M:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
	bY = z
O:
	fY = m.G1
	if fY == 0 {
		goto P
	}
	A = H
	aL = bY
	F = E
Q:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
	B = aL
S:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(e == 7) != 0 {
		goto T
	}
	ai = A
U:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(e == 8) != 0 {
		goto V
	}
	L = ai
W:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(e == 9) != 0 {
		goto X
	}
	cA = B
Y:
	hZ = m.G1
	if hZ == 0 {
		goto Z
	}
	cB = L
	a4 = cA
	be = F
aa:
	h0 = m.G1
	if h0 == 0 {
		goto ab
	}
	am = cB
ac:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(e == 10) != 0 {
		goto ad
	}
ae:
	h4 = m.G1
	if h4 == 0 {
		goto af
	}
	cC = am
	a5 = a4
	ba = f
	cT = be
ag:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(e == 11) != 0 {
		goto ah
	}
	cN = a5
ai:
	cO = cN
aj:
	iC = m.G1
	if iC == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 24
	cY = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	iM = *(*int64)(unsafe.Add(a, uint32(O)+8))
	iS = *(*float64)(unsafe.Add(a, uint32(O)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d = cZ
	bf = c0
	f = iM
	w = iS
	goto u
a:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = i
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = g
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(ao)+16)) = k
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 24
	m.StepsLeft = b
	return 0
v:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	e = c7
	goto w
x:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9&63)+uint32(_consts[20]))))
	l = 2
	bg = da - 1
	goto y
z:
	switch bg {
	case 0:
		goto al
	case 1:
	case 2:
		y = d
		E = w
		goto G
	case 3:
		A = d
		aL = l
		F = w
		goto Q
	case 4:
		cO = l
		goto aj
	default:
		cB = d
		a4 = l
		be = w
		goto aa
	}
	goto A
al:
	cP = 0
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if ar&36 != 0 {
		goto am
	}
	if ar&8 != 0 {
		goto an
	}
	if ar&18 == 0 {
		a9 = cP
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dc == 0 {
		a9 = cP
		goto j
	}
	m.StepsLeft = b - 1
	iO = Fn2270(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = iO
j:
	u = a9
d:
	if 2147483647 < uint64(u+1073741824) {
		cC = d
		a5 = l
		ba = u
		cT = w
		goto ag
	}
	bh = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(u)<<(uint(bh)%32) | bh
am:
	iN = *(*int64)(unsafe.Add(a, uint32(d)))
	u = iN
	goto d
an:
	bb = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bb, float64(-9.223372036854775e+18)) != 0 {
		goto ao
	}
	if base.F64_gt(bb, float64(9.223372036854775e+18)) != 0 {
		goto ap
	}
	u = base.I64_trunc_sat_f64_s(bb)
	goto d
ao:
	u = int64(-9223372036854775807 - 1)
	goto d
ap:
	u = 9223372036854775807
	goto d
B:
	de = m.G1
	if de == 2 {
		goto aq
	}
	x = d
	bc = float64(0)
ar:
	dk = m.G1
	if dk == 2 {
		goto as
	}
	bk = 0
at:
	dr = m.G1
	if dr == 0 {
		goto au
	}
av:
	ds = m.G1
	bl = 0
	if base.B2i32(ds == bl)|base.B2i32(bk == bl) != 0 {
		goto aw
	}
	cS = bc
ax:
	du = m.G1
	if du == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dE = m.G1
	if dE == 1 {
		g = d
		h = l
		j = f
		k = w
		i = 0
		goto a
	}
	ap = N
	goto C
aq:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 12
	di = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bj)))
	iT = *(*float64)(unsafe.Add(a, uint32(bj)+4))
	x = dj
	bc = iT
	goto ar
az:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = x
	*(*float64)(unsafe.Add(a, uint32(bm)+4)) = bc
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	N = float64(0)
	goto c
as:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bk = dq
	goto at
au:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	if as&8 != 0 {
		goto aA
	}
	if as&36 != 0 {
		goto aB
	}
	if as&18 == 0 {
		goto aC
	}
	goto av
aA:
	iU = *(*float64)(unsafe.Add(a, uint32(x)))
	N = iU
	goto c
aB:
	iP = *(*int64)(unsafe.Add(a, uint32(x)))
	N = base.F64_convert_i64_s(iP)
	goto c
aC:
	N = float64(0)
	goto c
aw:
	m.StepsLeft = b - 1
	iV = Fn2271(m, x)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto az
	}
	cS = iV
	goto ax
ay:
	N = cS
	goto c
D:
	P = 0
	dG = m.G1
	if dG == 2 {
		goto aD
	}
	bd = ap
	bn = P
	bo = P
	bp = P
aE:
	dO = m.G1
	if dO == 2 {
		goto aF
	}
	at = P
aG:
	dV = m.G1
	if dV == 0 {
		goto aH
	}
	R = bn
	S = bo
	av = bp
aI:
	dY = m.G1
	br = 0
	if base.B2i32(dY == br)|base.B2i32(at == br) != 0 {
		goto aJ
	}
	o = R
aK:
	d1 = m.G1
	if d1 == 0 {
		goto aL
	}
	aw = S
aM:
	d2 = m.G1
	if d2 == 0 {
		goto aN
	}
aO:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(at == 1) != 0 {
		goto aP
	}
e:
	d6 = m.G1
	if d6 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bx = 1
	eg = m.G1
	if eg == bx {
		g = d
		h = l
		j = f
		k = ap
		i = bx
		goto a
	}
	ax = bw
	goto E
aD:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dK)))
	iW = *(*float64)(unsafe.Add(a, uint32(Q)))
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bd = iW
	bn = dN
	bo = dL
	bp = dM
	goto aE
l:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bv
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*float64)(unsafe.Add(a, uint32(T))) = bd
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = av
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 20
	bw = 0
	goto k
aF:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	at = dU
	goto aG
aH:
	dW = m.G0
	au = dW - 16
	m.G0 = au
	m.StepsLeft = b - 1
	bq = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bq
	dX = *(*int32)(unsafe.Add(a, _consts[22]))
	R = bq
	S = dX
	av = au
	goto aI
aJ:
	m.StepsLeft = b - 1
	dZ = Fn5613(m, R, S, 4, 20)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		bt = R
		bu = S
		bv = 0
		goto l
	}
	o = dZ
	goto aK
aL:
	*(*float64)(unsafe.Add(a, uint32(o+12))) = bd
	aw = base.B2i32(o == 0)
	goto aM
aN:
	if aw != 0 {
		goto e
	}
	if o&3 != 0 {
		goto e
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if d3&8 != 0 {
		goto e
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn10572(m, o)
	a = m.M
	b = m.StepsLeft
	bs = 1
	d5 = m.G1
	if d5 == bs {
		bt = o
		bu = aw
		bv = bs
		goto l
	}
	goto e
aQ:
	m.G0 = av + 16
	bw = o
	goto k
F:
	m.StepsLeft = b
	return ax
H:
	ay = 0
	ej = m.G1
	if ej == 2 {
		goto aR
	}
	t = y
	bz = ay
aS:
	eq = m.G1
	if eq == 2 {
		goto aT
	}
	bA = ay
aU:
	ex = m.G1
	if ex == 0 {
		goto aV
	}
	G = bz
	bC = ay
aW:
	ey = m.G1
	if ey == 0 {
		goto aX
	}
aY:
	eB = m.G1
	bF = 0
	if base.B2i32(eB == bF)|base.B2i32(bA == bF) != 0 {
		goto aZ
	}
	bH = G
a0:
	az = bH
m:
	eE = m.G1
	if eE == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eO = m.G1
	if eO == 1 {
		g = y
		h = l
		j = f
		k = E
		i = 2
		goto a
	}
	z = aA
	goto I
aR:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 8
	en = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(by)))
	ep = *(*int32)(unsafe.Add(a, uint32(by)+4))
	t = eo
	bz = ep
	goto aS
a2:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = t
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = G
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	aA = 0
	goto h
aT:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bA = ew
	goto aU
aV:
	bB = 0
	G = bB
	bC = base.B2i32(t == bB)
	goto aW
aX:
	if bC != 0 {
		az = G
		goto m
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	bE = 514
	if bD&bE != bE {
		goto a3
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(t)+18)))
	if ez == 1 {
		eA = *(*int32)(unsafe.Add(a, uint32(t)+8))
		aA = eA
		goto h
	}
a3:
	if bD&1 != 0 {
		az = G
		goto m
	}
	goto aY
aZ:
	bG = 1
	m.StepsLeft = b - 1
	eC = Fn2272(m, t, bG)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == bG {
		goto a2
	}
	bH = eC
	goto a0
a1:
	aA = az
	goto h
J:
	aB = 0
	eQ = m.G1
	if eQ == 2 {
		goto a4
	}
	p = y
	bK = aB
a5:
	eX = m.G1
	if eX == 2 {
		goto a6
	}
	bL = aB
a7:
	e4 = m.G1
	if e4 == 0 {
		goto a8
	}
	aD = bK
	aE = aB
a9:
	e7 = m.G1
	if e7 == 0 {
		goto ba
	}
	aF = aD
bb:
	e9 = m.G1
	bO = 0
	if base.B2i32(e9 == bO)|base.B2i32(bL == bO) != 0 {
		goto bc
	}
	bQ = aF
bd:
	aG = bQ
n:
	fc = m.G1
	if fc == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fm = m.G1
	if fm == 1 {
		g = y
		h = z
		j = f
		k = E
		i = 3
		goto a
	}
	V = U
	goto K
a4:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 8
	eU = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(bJ)))
	eW = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	p = eV
	bK = eW
	goto a5
bf:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = 0
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = p
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aF
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 8
	U = 0
	goto f
a6:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bL = e3
	goto a7
a8:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	if aC&2 == 0 {
		goto bg
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+18)))
	if e5 == 1 {
		e6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
		U = e6
		goto f
	}
bg:
	aD = base.B2i32(aC&16 == 0)
	aE = aC
	goto a9
ba:
	if aD == 0 {
		goto bh
	}
	bN = 0
	if aE&1 != 0 {
		aG = bN
		goto n
	}
	aF = bN
	goto bb
bh:
	bM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aE&1024 == 0 {
		aG = bM
		goto n
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(p)))
	U = bM + e8
	goto f
bc:
	bP = 1
	m.StepsLeft = b - 1
	fa = Fn2401(m, p, bP)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == bP {
		goto bf
	}
	bQ = fa
	goto bd
be:
	U = aG
	goto f
L:
	aH = 0
	fo = m.G1
	if fo == 2 {
		goto bi
	}
	X = z
	aI = V
	bS = aH
	bT = aH
bj:
	fx = m.G1
	if fx == 2 {
		goto bk
	}
	bU = aH
bl:
	fE = m.G1
	if fE == 0 {
		goto bm
	}
	aJ = bS
	aK = bT
bn:
	fH = m.G1
	bV = 0
	if base.B2i32(fH == bV)|base.B2i32(bU == bV) != 0 {
		goto bo
	}
	bW = X
bp:
	fK = m.G1
	if fK == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fU = m.G1
	if fU == 1 {
		g = V
		h = z
		j = f
		k = E
		i = 4
		goto a
	}
	H = bX
	goto M
bi:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 16
	fs = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(W)))
	fu = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = ft
	aI = fu
	bS = fw
	bT = fv
	goto bj
br:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = 0
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aJ
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 16
	bX = 0
	goto o
bk:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	bU = fD
	goto bl
bm:
	fF = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	fG = Fn4623(m)
	a = m.M
	b = m.StepsLeft
	aJ = fF
	aK = fG
	goto bn
bo:
	m.StepsLeft = b - 1
	fI = Fn9485(m, aJ, X, aI, aK)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto br
	}
	bW = fI
	goto bp
bq:
	bX = bW
	goto o
N:
	m.StepsLeft = b - 1
	fW = Fn7614(m, H)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		g = H
		h = z
		j = f
		k = E
		i = 5
		goto a
	}
	bY = fW
	goto O
P:
	m.StepsLeft = b
	return H
R:
	aM = 0
	f0 = m.G1
	if f0 == 2 {
		goto bs
	}
	q = A
	b0 = aM
bt:
	f7 = m.G1
	if f7 == 2 {
		goto bu
	}
	b1 = aM
bv:
	ge = m.G1
	if ge == 0 {
		goto bw
	}
	aO = b0
	aP = aM
bx:
	gh = m.G1
	if gh == 0 {
		goto by
	}
	aQ = aO
bz:
	gj = m.G1
	b4 = 0
	if base.B2i32(gj == b4)|base.B2i32(b1 == b4) != 0 {
		goto bA
	}
	b6 = aQ
bB:
	aR = b6
p:
	gm = m.G1
	if gm == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gx = m.G1
	if gx == 1 {
		g = A
		h = aL
		j = f
		k = F
		i = 6
		goto a
	}
	B = Z
	goto S
bs:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 8
	f4 = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	f6 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	q = f5
	b0 = f6
	goto bt
bD:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = q
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = aQ
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 8
	Z = 0
	goto g
bu:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	b1 = gd
	goto bv
bw:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(q)+16)))
	if aN&2 == 0 {
		goto bE
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	if gf == 1 {
		gg = *(*int32)(unsafe.Add(a, uint32(q)+12))
		Z = gg
		goto g
	}
bE:
	aO = base.B2i32(aN&16 == 0)
	aP = aN
	goto bx
by:
	if aO == 0 {
		goto bF
	}
	b3 = 0
	if aP&1 != 0 {
		aR = b3
		goto p
	}
	aQ = b3
	goto bz
bF:
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aP&1024 == 0 {
		aR = b2
		goto p
	}
	gi = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = b2 + gi
	goto g
bA:
	b5 = 1
	m.StepsLeft = b - 1
	gk = Fn2401(m, q, b5)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == b5 {
		goto bD
	}
	b6 = gk
	goto bB
bC:
	Z = aR
	goto g
T:
	I = 0
	gz = m.G1
	if gz == 2 {
		goto bG
	}
	c = A
	b8 = I
	b9 = I
	aS = I
	aa = I
bH:
	gJ = m.G1
	if gJ == 2 {
		goto bI
	}
	aT = I
bJ:
	gQ = m.G1
	if gQ == 0 {
		goto bK
	}
	r = b8
	ab = b9
bL:
	gR = m.G1
	if gR == 0 {
		goto bM
	}
	C = ab
	ac = aS
bN:
	gT = m.G1
	if gT == 0 {
		goto bO
	}
	ad = ac
	ae = aa
bP:
	gV = m.G1
	ce = 0
	if base.B2i32(gV == ce)|base.B2i32(aT == ce) != 0 {
		goto bQ
	}
	aV = r
bR:
	gY = m.G1
	if gY == 0 {
		goto bS
	}
	ci = aV
	cj = C
bT:
	af = ci
	ag = cj
	aW = ad
	aX = ae
q:
	g4 = m.G1
	if g4 == 0 {
		goto bU
	}
	ah = af
	ck = ag
	cl = aW
	aY = aX
bV:
	g7 = m.G1
	if g7 == 0 {
		goto bW
	}
bX:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(aT == 1) != 0 {
		goto bY
	}
	cn = aY
bZ:
	co = cn
b0:
	hd = m.G1
	if hd == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	hn = m.G1
	if hn == 1 {
		g = A
		h = B
		j = f
		k = F
		i = 7
		goto a
	}
	ai = D
	goto U
bG:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 20
	gD = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(J)))
	gF = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(J)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c = gE
	b8 = gI
	b9 = gF
	aS = gG
	aa = gH
	goto bH
r:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = ct
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = cs
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 20
	D = 0
	goto b
bI:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	aT = gP
	goto bJ
bK:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	r = ca
	ab = base.B2i32(ca&18 == 0)
	goto bL
bM:
	if ab != 0 {
		ah = r
		ck = ab
		cl = aS
		aY = aa
		goto bV
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = gS
	ac = base.B2i32(r&1024 == 0)
	goto bN
bO:
	if ac != 0 {
		af = r
		ag = C
		aW = ac
		aX = aa
		goto q
	}
	aU = 0
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = gU + C
	if cb <= aU {
		goto b2
	}
	cd = cb
b3:
	ad = cd
	ae = aU
	goto bP
b2:
	cc = 1
	if r&16 == 0 {
		af = r
		ag = C
		aW = cc
		aX = aU
		goto q
	}
	cd = cc
	goto b3
bQ:
	cf = 1
	m.StepsLeft = b - 1
	gW = Fn2324(m, c, ad, cf)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == cf {
		cp = r
		cq = C
		cr = ad
		cs = ae
		ct = 0
		goto r
	}
	aV = gW
	goto bR
bS:
	if aV != 0 {
		co = ae
		goto b0
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg != 0 {
		goto b4
	}
b5:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = g1 + g2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ch
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	ci = g3 & -1537
	cj = ch
	goto bT
b4:
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, gZ+g0, int32(0), cg)
	goto b5
bU:
	g5 = af | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(g5)
	if ag != 0 {
		g6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		D = g6
		goto b
	}
	D = 0
	goto b
bW:
	cm = 514
	if ah&cm != cm {
		goto b6
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if g8 == 1 {
		g9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		D = g9
		goto b
	}
b6:
	if ah&1 == 0 {
		goto bX
	}
	D = 0
	goto b
bY:
	aZ = 1
	m.StepsLeft = b - 1
	hb = Fn2272(m, c, aZ)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == aZ {
		cp = ah
		cq = ck
		cr = cl
		cs = aY
		ct = aZ
		goto r
	}
	cn = hb
	goto bZ
b1:
	D = co
	goto b
V:
	a0 = 0
	hp = m.G1
	if hp == 2 {
		goto b7
	}
	ak = ai
	a1 = B
	cu = a0
	cv = a0
b8:
	hy = m.G1
	if hy == 2 {
		goto b9
	}
	cw = a0
ca:
	hF = m.G1
	if hF == 0 {
		goto cb
	}
	a2 = cu
	a3 = cv
cc:
	hI = m.G1
	cx = 0
	if base.B2i32(hI == cx)|base.B2i32(cw == cx) != 0 {
		goto cd
	}
	cy = ak
ce:
	hL = m.G1
	if hL == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hV = m.G1
	if hV == 1 {
		g = ai
		h = B
		j = f
		k = F
		i = 8
		goto a
	}
	L = cz
	goto W
b7:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 16
	ht = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(aj)))
	hv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = hu
	a1 = hv
	cu = hx
	cv = hw
	goto b8
cg:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = 0
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a2
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 16
	cz = 0
	goto s
b9:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	cw = hE
	goto ca
cb:
	hG = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	hH = Fn4591(m)
	a = m.M
	b = m.StepsLeft
	a2 = hG
	a3 = hH
	goto cc
cd:
	m.StepsLeft = b - 1
	hJ = Fn9485(m, a2, ak, a1, a3)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		goto cg
	}
	cy = hJ
	goto ce
cf:
	cz = cy
	goto s
X:
	m.StepsLeft = b - 1
	hX = Fn7614(m, L)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		g = L
		h = B
		j = f
		k = F
		i = 9
		goto a
	}
	cA = hX
	goto Y
Z:
	m.StepsLeft = b
	return L
ab:
	h1 = *(*int32)(unsafe.Add(a, _consts[23]))
	am = h1
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5048(m, am, 25265238, 0)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		g = am
		h = a4
		j = f
		k = be
		i = 10
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cD = 0
	h6 = m.G1
	if h6 == 2 {
		goto ch
	}
	v = ba
	cE = cD
	cQ = 0
ci:
	ic = m.G1
	if ic == 2 {
		goto cj
	}
	cF = cD
ck:
	ik = m.G1
	if ik == 0 {
		goto cl
	}
	an = cE
	s = cQ
cm:
	im = m.G1
	cH = 0
	if base.B2i32(im == cH)|base.B2i32(cF == cH) != 0 {
		goto cn
	}
	n = an
co:
	ip = m.G1
	if ip == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iB = m.G1
	if iB == 1 {
		g = cC
		h = a5
		j = ba
		k = cT
		i = 11
		goto a
	}
	cN = a8
	goto ai
ch:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 20
	ia = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ia)))
	iQ = *(*int64)(unsafe.Add(a, uint32(a6)))
	iR = *(*int64)(unsafe.Add(a, uint32(a6)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	v = iQ
	cE = ib
	cQ = iR
	goto ci
cq:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = 0
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int64)(unsafe.Add(a, uint32(a7))) = v
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(a7)+12)) = s
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 20
	a8 = 0
	goto i
cj:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	cF = ij
	goto ck
cl:
	if !(uint64(v+1073741824) <= 2147483647) {
		cR = v >> 63
		il = *(*int32)(unsafe.Add(a, _consts[21]))
		an = il
		s = cR ^ v - cR
		goto cm
	}
	cG = 1
	a8 = base.I32_wrap_i64(v)<<(uint(cG)%32) | cG
	goto i
cn:
	cI = 1
	m.StepsLeft = b - 1
	in = Fn4186(m, an, 2, cI)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == cI {
		goto cq
	}
	n = in
	goto co
cp:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if cJ&16384 != 0 {
		goto cr
	}
	iq = *(*int32)(unsafe.Add(a, uint32(n+16)))
	*(*int64)(unsafe.Add(a, uint32(iq))) = s
	if 4294967296 <= uint64(s) {
		goto cs
	}
	cM = base.B2i32(base.I32_wrap_i64(s) != 0)
ct:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = cM
cu:
	if v < 0 {
		goto cv
	}
cw:
	a8 = n
	goto i
cr:
	*(*int64)(unsafe.Add(a, uint32(n+12))) = s
	if base.I32_wrap_i64(s) != 0 {
		goto cx
	}
	cK = 0
cy:
	if 4294967296 <= uint64(s) {
		goto cz
	}
	cL = cK
cA:
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ&-16744449 | cL
	goto cu
cx:
	cK = 32768
	goto cy
cz:
	cL = 65536
	goto cA
cs:
	cM = 2
	goto ct
cv:
	ir = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ir & -8193
	goto cw
ak:
	m.StepsLeft = b
	return cO
}
func Fn2163(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bg, bh, bi, bj, bk, o, bl, bm, bn, bo, bp, bq, l, as, L int32
	var at, au, av, br, bs, bt, bu, bv, bw, bx, d, by, bz, aw, N, ax int32
	var ay, bA, bB, O, P, bC, bD, B, C, c, p, bE, az, Q, bF, bG int32
	var bH, bI, bJ, D, bK, bL, bM, bN, E, R, aA, aB, bO, bP, bQ, bR int32
	var bS, bT, bU, aC, bV, bW, bX, S, T, bY, aD, bZ, b0, aE, b1, b2 int32
	var b3, b4, b5, b6, b7, F, b8, b9, ca, aF, cb, e, cc, cd, ce, G int32
	var H, cf, U, cg, ch, ci, cj, ck, I, cl, cm, cn, co, J, V, aG int32
	var aH, cp, cq, cr, cs, ct, cu, cv, aI, cw, cx, cy, W, X, cz, aJ int32
	var cA, cB, aK, cC, cD, cE, cF, cG, cH, cI, K, cJ, cK, cL, aL, aM int32
	var cM, f, cN, q, cO, cP, cQ, cR, cS, cT, aN, cU, cV, v, aO, cW int32
	var aP, cX, cY, cZ, c0, c1, Y, c2, c3, c4, r, Z, aa, c5, c6, c7 int32
	var c8, c9, da, db, ab, dc, dd, de, aQ, aR, ac, aS, aT, ad, df, aU int32
	var dg, dh, ae, di, dj, af, dk, dl, aV, dm, aW, dn, aX, aY, do, dp int32
	var dq, dr, ds, dt, ag, du, dv, dw, aZ, dx, ah, dy, a0, dz, dA, dB int32
	var dC, dD, ai, dE, dF, dG, s, aj, ak, dH, dI, dJ, dK, dL, dM, dN int32
	var al, dO, dP, dQ, a1, a2, am, a3, a4, an, dR, a5, dS, dT, ao, dU int32
	var dV, ap, dW, dX, a6, dY, a7, dZ, a8, a9, d0, d1, d2, d3, d4, d5 int32
	var aq, d6, d7, d8, ba, d9, bb, w, x, ea, eb, ec, y, z, ed, bc int32
	var ee, ef, eg, ar, eh, A, ei, ej, ek, el, t, em, en, bd, eo, ep int32
	var eq, be, bf, er, g, h, i, j, k, es, et, eu, ev, ew, ex, u int32
	var ey, ez, eA int32
	_ = cP
	n = 0
	bg = m.G1
	if bg == 2 {
		goto i
	}
	l = l0
	as = n
	L = n
	at = n
	au = n
	av = n
j:
	br = m.G1
	if br == 2 {
		goto k
	}
	d = n
l:
	by = m.G1
	if by == 0 {
		goto m
	}
	B = as
	C = at
	c = au
	p = av
n:
	bE = m.G1
	az = 0
	if base.B2i32(bE == az)|base.B2i32(d == az) != 0 {
		goto o
	}
	e = B
p:
	cc = m.G1
	if cc == 0 {
		goto q
	}
	G = L
	H = C
r:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
	f = H
t:
	cN = m.G1
	if cN == 0 {
		goto u
	}
	q = G
v:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 3) != 0 {
		goto y
	}
	aN = q
z:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto A
	}
	v = base.B2i32(c == 0)
B:
	if v != 0 {
		goto C
	}
	aO = 1
D:
	if aO != 0 {
		goto E
	}
	w = e
	x = f
F:
	ea = m.G1
	if ea == 0 {
		goto G
	}
	y = v
	z = c
H:
	ed = m.G1
	if z != 0 {
		goto I
	}
	bc = 1
J:
	if bc != 0 {
		goto K
	}
	A = z
L:
	ei = m.G1
	if ei == 0 {
		goto M
	}
N:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 7) != 0 {
		goto O
	}
	t = w
P:
	em = m.G1
	en = m.G1
	if en != 0 {
		goto Q
	}
	bd = base.B2i32(t&1 == 0)
R:
	if em|bd != 0 {
		goto S
	}
	bf = t >> 1
T:
	er = m.G1
	if er == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	l = bl
	as = bq
	L = bm
	at = bo
	au = bn
	av = bp
	goto j
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = k
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 24
	m.StepsLeft = b
	return 0
k:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	d = bx
	goto l
m:
	bz = m.G0
	aw = bz - 16
	m.G0 = aw
	N = *(*int32)(unsafe.Add(a, _consts[24]))
	if N != 0 {
		P = N
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[25]))
	if ax < 0 {
		P = N
		goto b
	}
	ay = ax & 16777215
	bA = *(*int32)(unsafe.Add(a, _consts[5]))
	if ay < bA {
		goto V
	}
	O = 0
W:
	*(*int32)(unsafe.Add(a, _consts[24])) = O
	P = O
b:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	B = bD
	C = bC
	c = P
	p = aw
	goto n
V:
	bB = *(*int32)(unsafe.Add(a, uint32(ay<<4)+uint32(_consts[6])))
	O = bB
	goto W
o:
	Q = 0
	bF = m.G1
	if bF == 2 {
		goto X
	}
	E = B
	R = C
	aA = Q
	aB = Q
Y:
	bO = m.G1
	if bO == 2 {
		goto Z
	}
	aC = Q
aa:
	bV = m.G1
	if bV == 0 {
		goto ab
	}
	S = aA
	T = aB
ac:
	bY = m.G1
	aD = 0
	if base.B2i32(bY == aD)|base.B2i32(aC == aD) != 0 {
		goto ad
	}
	aE = E
ae:
	b1 = m.G1
	if b1 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cb = m.G1
	if cb == 1 {
		g = B
		h = L
		i = C
		j = c
		k = 0
		goto a
	}
	e = aF
	goto p
X:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	bL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bK
	R = bL
	aA = bN
	aB = bM
	goto Y
ag:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = S
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	aF = 0
	goto c
Z:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aC = bU
	goto aa
ab:
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bX = Fn4591(m)
	a = m.M
	b = m.StepsLeft
	S = bW
	T = bX
	goto ac
ad:
	m.StepsLeft = b - 1
	bZ = Fn9485(m, S, E, R, T)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ag
	}
	aE = bZ
	goto ae
af:
	aF = aE
	goto c
q:
	cd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+12))
	G = ce
	H = cd
	goto r
s:
	U = 0
	cg = m.G1
	if cg == 2 {
		goto ah
	}
	J = H
	V = G
	aG = U
	aH = U
ai:
	cp = m.G1
	if cp == 2 {
		goto aj
	}
	aI = U
ak:
	cw = m.G1
	if cw == 0 {
		goto al
	}
	W = aG
	X = aH
am:
	cz = m.G1
	aJ = 0
	if base.B2i32(cz == aJ)|base.B2i32(aI == aJ) != 0 {
		goto an
	}
	aK = J
ao:
	cC = m.G1
	if cC == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aM = 1
	cM = m.G1
	if cM == aM {
		g = e
		h = G
		i = H
		j = c
		k = aM
		goto a
	}
	f = aL
	goto t
ah:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(I)))
	cm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(I)+8))
	co = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = cl
	V = cm
	aG = co
	aH = cn
	goto ai
aq:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = W
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	aL = 0
	goto d
aj:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aI = cv
	goto ak
al:
	cx = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	cy = Fn4591(m)
	a = m.M
	b = m.StepsLeft
	W = cx
	X = cy
	goto am
an:
	m.StepsLeft = b - 1
	cA = Fn9485(m, W, J, V, X)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aq
	}
	aK = cA
	goto ao
ap:
	aL = aK
	goto d
u:
	q = 1
	goto v
w:
	m.StepsLeft = b - 1
	cP = Fn4605(m, e, q)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		g = e
		h = q
		i = f
		j = c
		k = 2
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	cS = Fn4605(m, f, q)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		g = e
		h = q
		i = f
		j = c
		k = 3
		goto a
	}
	aN = cS
	goto z
A:
	v = aN
	goto B
C:
	aO = cU
	goto D
E:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 4) != 0 {
		goto ar
	}
	ah = e
as:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(d == 5) != 0 {
		goto at
	}
	bb = f
au:
	w = ah
	x = bb
	goto F
ar:
	aP = 0
	cX = m.G1
	if cX == 2 {
		goto av
	}
	r = e
	Z = c
	aa = aP
aw:
	c5 = m.G1
	if c5 == 2 {
		goto ax
	}
	ab = aP
ay:
	dc = m.G1
	dd = m.G1
	if dd != 0 {
		goto az
	}
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	aQ = 127
	aR = int32(uint32(de)>>22) & aQ
	ac = aR
	aS = base.B2i32(aR != aQ)
aA:
	if aS != 0 {
		goto aB
	}
	aT = 1
aC:
	ad = 0
	df = m.G1
	if base.B2i32(df == ad)|base.B2i32(ab == ad) != 0 {
		goto aD
	}
	aU = ad
aE:
	if aU != 0 {
		goto aF
	}
	ae = ac
aG:
	di = m.G1
	if di == 0 {
		goto aH
	}
	af = ae
aI:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(ab == 1) != 0 {
		goto aJ
	}
	aW = r
aK:
	dn = m.G1
	if dn == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dx = m.G1
	if dx == 1 {
		g = e
		h = v
		i = f
		j = c
		k = 4
		goto a
	}
	ah = aZ
	goto as
av:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	c3 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	r = c2
	Z = c4
	aa = c3
	goto aw
f:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = aY
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = r
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aX
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	aZ = 0
	goto e
ax:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	ab = db
	goto ay
az:
	ac = aa
	aS = aa
	goto aA
aB:
	aT = dc
	goto aC
aD:
	aU = aT
	goto aE
aF:
	m.StepsLeft = b - 1
	dg = Fn4573(m, r)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		aX = ac
		aY = 0
		goto f
	}
	ae = dg
	goto aG
aH:
	m.StepsLeft = b - 1
	dj = Fn4580(m, ae)
	a = m.M
	b = m.StepsLeft
	af = dj
	goto aI
aJ:
	m.StepsLeft = b - 1
	dl = Fn9521(m, r, af, Z, 0, 2)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dm = m.G1
	if dm == aV {
		aX = af
		aY = aV
		goto f
	}
	aW = dl
	goto aK
aL:
	aZ = aW
	goto e
at:
	a0 = 0
	dz = m.G1
	if dz == 2 {
		goto aM
	}
	s = f
	aj = c
	ak = a0
aN:
	dH = m.G1
	if dH == 2 {
		goto aO
	}
	al = a0
aP:
	dO = m.G1
	dP = m.G1
	if dP != 0 {
		goto aQ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	a1 = 127
	a2 = int32(uint32(dQ)>>22) & a1
	am = a2
	a3 = base.B2i32(a2 != a1)
aR:
	if a3 != 0 {
		goto aS
	}
	a4 = 1
aT:
	an = 0
	dR = m.G1
	if base.B2i32(dR == an)|base.B2i32(al == an) != 0 {
		goto aU
	}
	a5 = an
aV:
	if a5 != 0 {
		goto aW
	}
	ao = am
aX:
	dU = m.G1
	if dU == 0 {
		goto aY
	}
	ap = ao
aZ:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(al == 1) != 0 {
		goto a0
	}
	a7 = s
a1:
	dZ = m.G1
	if dZ == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d9 = m.G1
	if d9 == 1 {
		g = ah
		h = v
		i = f
		j = c
		k = 5
		goto a
	}
	bb = ba
	goto au
aM:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(ai)))
	dF = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	s = dE
	aj = dG
	ak = dF
	goto aN
h:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = a9
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = s
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = a8
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 12
	ba = 0
	goto g
aO:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	al = dN
	goto aP
aQ:
	am = ak
	a3 = ak
	goto aR
aS:
	a4 = dO
	goto aT
aU:
	a5 = a4
	goto aV
aW:
	m.StepsLeft = b - 1
	dS = Fn4573(m, s)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		a8 = am
		a9 = 0
		goto h
	}
	ao = dS
	goto aX
aY:
	m.StepsLeft = b - 1
	dV = Fn4580(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = dV
	goto aZ
a0:
	m.StepsLeft = b - 1
	dX = Fn9521(m, s, ap, aj, 0, 2)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dY = m.G1
	if dY == a6 {
		a8 = ap
		a9 = a6
		goto h
	}
	a7 = dX
	goto a1
a2:
	ba = a7
	goto g
G:
	eb = *(*int32)(unsafe.Add(a, _consts[26]))
	ec = *(*int32)(unsafe.Add(a, uint32(l)))
	y = ec
	z = eb
	goto H
I:
	bc = ed
	goto J
K:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 6) != 0 {
		goto a3
	}
	ar = z
a4:
	eh = m.G1
	if eh == 0 {
		goto a5
	}
a6:
	A = ar
	goto L
a3:
	m.StepsLeft = b - 1
	ef = Fn9958(m, 25264774, 7)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		g = w
		h = y
		i = x
		j = z
		k = 6
		goto a
	}
	ar = ef
	goto a4
a5:
	*(*int32)(unsafe.Add(a, _consts[26])) = ar
	goto a6
M:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	goto N
O:
	m.StepsLeft = b - 1
	ek = Fn10846(m, y, A, 2, p)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		g = w
		h = y
		i = x
		j = A
		k = 7
		goto a
	}
	t = ek
	goto P
Q:
	bd = A
	goto R
S:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(d == 8) != 0 {
		goto a7
	}
	be = t
a8:
	bf = be
	goto T
a7:
	m.StepsLeft = b - 1
	ep = Fn7419(m, t)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		g = t
		h = y
		i = x
		j = A
		k = 8
		goto a
	}
	be = ep
	goto a8
U:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bf
	m.G0 = p + 16
	m.StepsLeft = b
	return 2
}
func Fn2816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, ac, ad, ae, af, ag, f, ah, ai, aj, ak, al, am, an, ao, g int32
	var d, i, H, O, P, I, J, ap, aq, ar, as, at, au, av, o, aw int32
	var ax, Q, ay, q, e, az, r, aA, R, aB, aC, s, aD, S, aE, t int32
	var u, p, aF, aG, T, aH, v, aI, U, V, aJ, j, b, w, aK, aL int32
	var aM, K, W, x, aN, aO, aP, k, aQ, X, aR, l, Y, aS, y, Z int32
	var aT, aU, aV, aa, aW, L, N, aX, ab, z, aY, A, B, C, D, E int32
	var F, G, aZ, a0, a1, a2, a3, a4, h, a5, a6, a7 int32
	n = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	g = l0
	d = l1
	i = l2
	H = l3
	O = n
	P = n
	I = n
	J = n
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	o = n
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	q = O
	e = P
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	r = H
k:
	aA = m.G1
	R = 0
	if base.B2i32(aA == R)|base.B2i32(o == R) != 0 {
		goto l
	}
m:
	aC = m.G1
	if aC == 0 {
		z = r
		goto b
	}
	s = r
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	t = q
	u = I
	p = J
p:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	v = s
r:
	aI = m.G1
	if aI == 0 {
		goto s
	}
	j = v
	b = t
	w = u
t:
	aK = m.G1
	if aK == 0 {
		goto u
	}
	x = g
v:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(o == 2) != 0 {
		goto w
	}
	k = j
x:
	aQ = m.G1
	if aQ != 0 {
		goto y
	}
	if k == 0 {
		L = k
		N = b
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(X)+28)))
	l = X
	Y = base.B2i32(aR&32 == 0)
z:
	aS = m.G1
	if Y|aS == 0 {
		goto A
	}
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(o == 3) != 0 {
		goto B
	}
C:
	aa = b
D:
	aW = m.G1
	if aW == 0 {
		goto E
	}
	L = k
	N = aa
c:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	ab = L
G:
	z = ab
b:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 32
	ag = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	al = *(*int32)(unsafe.Add(a, uint32(f)+20))
	am = *(*int32)(unsafe.Add(a, uint32(f)+24))
	an = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = ah
	d = ao
	i = ai
	H = aj
	O = ak
	P = al
	I = am
	J = an
	goto e
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = G
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = F
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 32
	m.StepsLeft = c
	return 0
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	o = av
	goto g
h:
	ax = m.G0
	Q = ax - 16
	m.G0 = Q
	ay = *(*int32)(unsafe.Add(a, uint32(g)+48))
	q = base.B2i32(uint32(d) <= uint32(ay))
	e = Q
	goto i
j:
	if q != 0 {
		s = H
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25337530
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 76555
	*(*int32)(unsafe.Add(a, uint32(e))) = 25227875
	r = 11
	goto k
l:
	m.StepsLeft = c - 1
	Fn2248(m, 11, 25303109, e)
	a = m.M
	c = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		A = g
		B = d
		C = r
		D = q
		E = I
		F = J
		G = 0
		goto a
	}
	goto m
o:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = *(*int32)(unsafe.Add(a, uint32(S)+220))
	t = S
	u = e + 12
	p = aE
	goto p
q:
	m.StepsLeft = c - 1
	aG = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, d, u, s)
	a = m.M
	c = m.StepsLeft
	T = 1
	aH = m.G1
	if aH == T {
		A = g
		B = d
		C = s
		D = t
		E = u
		F = p
		G = T
		goto a
	}
	v = aG
	goto r
s:
	if v == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(e)+12))
		V = *(*int32)(unsafe.Add(a, uint32(U)+8))
		aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
		j = U
		b = V
		w = aJ
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	z = v
	goto b
u:
	if w != 0 {
		L = j
		N = b
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != aL {
		goto I
	}
	W = g
J:
	x = W
	goto v
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	aM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	if d == 1 {
		goto K
	}
	K = 0
L:
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(K)
	W = K
	goto J
K:
	K = 100
	goto L
w:
	m.StepsLeft = c - 1
	aO = Fn2709(m, b)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		A = x
		B = d
		C = j
		D = b
		E = w
		F = p
		G = 2
		goto a
	}
	k = aO
	goto x
y:
	l = d
	Y = x
	goto z
A:
	y = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(y)+144))
	*(*int32)(unsafe.Add(a, uint32(y)+144)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Z
	aT = *(*int32)(unsafe.Add(a, uint32(y)+128))
	*(*int32)(unsafe.Add(a, uint32(y)+128)) = aT - 1
	aa = Z
	goto D
B:
	m.StepsLeft = c - 1
	Fn2316(m, l)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		A = x
		B = l
		C = k
		D = b
		E = w
		F = p
		G = 3
		goto a
	}
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	z = k
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	ab = 0
	goto G
H:
	m.G0 = e + 16
	m.StepsLeft = c
	return z
}
func Fn2858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, am, an, ao, ap, aq, c, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, e, q, h, w, i, x, K, y, L, N, aB, aC, aD, aE, aF int32
	var aG, aH, z, aI, aJ, aK, O, P, f, r, s, k, t, aL, Q, R int32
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
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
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
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))))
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
	Fn2789(m, x, i, n)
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
	a0 = Fn2773(m, w, h, n, I)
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
func Fn2911(m *base.Module, l0 int32, l1 int32) int32 {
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
	b8 = Fn2324(m, b, H, aF)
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
	cn = Fn2272(m, b, ad)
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
	cV = Fn2272(m, N, O)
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
	du = Fn2925(m, c, bj, d, 1)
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
func Fn2927(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, av, aw, ax, ay, az, t, aA, aB, aC, aD, e, n, D, U, aE int32
	var aF, aG, aH, aI, aJ, aK, f, aL, aM, V, k, l, aN, q, aO, W int32
	var aP, aQ, E, aR, u, F, aS, aT, X, aU, G, aV, v, H, aW, aX int32
	var aY, I, aZ, w, J, a0, a1, a2, a3, Y, x, c, a4, K, a5, o int32
	var a6, a7, y, a8, Z, a9, ba, aa, bb, bc, z, bd, be, A, bf, bg int32
	var bh, L, bi, bj, bk, bl, bm, ab, ac, ad, bn, bo, B, bp, bq, br int32
	var N, bs, ae, bt, bu, bv, bw, bx, af, by, bz, p, O, bA, bB, bC int32
	var bD, bE, bF, bG, P, bH, bI, ag, bJ, r, ah, ai, bK, aj, bL, bM int32
	var bN, bO, bP, Q, bQ, ak, bR, d, R, bS, bT, bU, bV, al, bW, am int32
	var S, bX, an, bY, bZ, ao, ap, s, b0, aq, ar, as, at, b1, b2, b3 int32
	var b4, b5, b6, au, b7, b8, b9, ca, cb, g, h, i, j, cc, cd, ce int32
	var cf, cg, ch, C, ci, cj, ck int32
	_, _ = bj, bl
	T = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	e = l0
	n = l1
	D = l2
	U = T
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	f = T
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	k = D
	l = U
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	q = n
m:
	aO = m.G1
	W = 0
	if base.B2i32(aO == W)|base.B2i32(f == W) != 0 {
		goto n
	}
	E = k
o:
	aR = m.G1
	if aR == 0 {
		x = q
		c = E
		goto c
	}
	u = q
	F = E
p:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	G = F
r:
	aV = m.G1
	if aV == 0 {
		x = u
		c = G
		goto c
	}
	v = u
	H = G
s:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
	I = H
u:
	aZ = m.G1
	if aZ == 0 {
		x = v
		c = I
		goto c
	}
	w = v
	J = I
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
x:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
	Y = J
z:
	x = w
	c = Y
c:
	a4 = m.G1
	if a4 != 0 {
		goto A
	}
	K = base.B2i32(e == 0)
B:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	o = K
D:
	a6 = m.G1
	if a6 == 0 {
		goto E
	}
	y = e
F:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
	aa = y
H:
	bb = m.G1
	if bb == 0 {
		goto I
	}
	z = aa
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	A = z
L:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
	L = A
N:
	bi = m.G1
	if bi == 0 {
		goto O
	}
	ac = L
P:
	ad = ac
Q:
	bn = m.G1
	if bn == 0 {
		goto R
	}
	B = ad
S:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
U:
	br = m.G1
	if br == 0 {
		goto d
	}
	N = B
V:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 7) != 0 {
		goto W
	}
d:
	cb = m.G1
	if cb == 0 {
		goto X
	}
Y:
	m.StepsLeft = b
	return
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = aA
	n = aD
	D = aB
	U = aC
	goto g
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = j
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	m.StepsLeft = b
	return
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	f = aK
	goto i
j:
	aM = m.G0
	V = aM - 32
	m.G0 = V
	k = D + 4
	l = V
	goto k
l:
	switch k {
	case 0:
		v = n
		H = k
		goto s
	case 1:
	default:
		w = n
		J = k
		goto v
	case 3:
		u = n
		F = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = n
	q = l + 16
	goto m
n:
	m.StepsLeft = b - 1
	aP = Fn2284(m, 25312557, q)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		g = e
		h = q
		i = k
		j = 0
		goto a
	}
	E = aP
	goto o
q:
	m.StepsLeft = b - 1
	aT = Fn2284(m, 25314026, 0)
	a = m.M
	b = m.StepsLeft
	X = 1
	aU = m.G1
	if aU == X {
		g = e
		h = u
		i = F
		j = X
		goto a
	}
	G = aT
	goto r
t:
	m.StepsLeft = b - 1
	aX = Fn2284(m, 25223068, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		g = e
		h = v
		i = H
		j = 2
		goto a
	}
	I = aX
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	goto x
y:
	m.StepsLeft = b - 1
	a2 = Fn2284(m, 25312582, l)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		g = e
		h = w
		i = J
		j = 3
		goto a
	}
	Y = a2
	goto z
A:
	K = x
	goto B
C:
	if K != 0 {
		goto d
	}
	o = base.B2i32(c == 0)
	goto D
E:
	if o != 0 {
		N = e
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	y = a7
	goto F
G:
	Z = 1
	m.StepsLeft = b - 1
	a9 = Fn2327(m, y, c, -1, Z, -1)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == Z {
		g = y
		h = o
		i = c
		j = 4
		goto a
	}
	aa = a9
	goto H
I:
	bc = *(*int32)(unsafe.Add(a, _consts[28]))
	z = base.B2i32(bc == 0)
	goto J
K:
	if z != 0 {
		ad = z
		goto Q
	}
	be = *(*int32)(unsafe.Add(a, _consts[29]))
	A = be
	goto L
M:
	m.StepsLeft = b - 1
	bg = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		g = A
		h = o
		i = c
		j = 5
		goto a
	}
	L = bg
	goto N
O:
	bj = 28480744
	bk = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = bk - L
	bl = 28480780
	bm = *(*int32)(unsafe.Add(a, _consts[31]))
	ab = bm - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = ab
	ac = ab
	goto P
R:
	bo = *(*int32)(unsafe.Add(a, _consts[32]))
	B = bo
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		g = B
		h = o
		i = c
		j = 6
		goto a
	}
	goto U
W:
	ae = 0
	bt = m.G1
	if bt == 2 {
		goto Z
	}
	p = N
	O = ae
aa:
	bA = m.G1
	if bA == 2 {
		goto ab
	}
	P = ae
ac:
	bH = m.G1
	bI = m.G1
	if bI != 0 {
		goto ad
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	r = ag
	ah = base.B2i32(bJ&144 == 0)
ae:
	if ah != 0 {
		goto af
	}
	ai = 1
ag:
	if ai != 0 {
		goto ah
	}
ai:
	bO = m.G1
	if bO == 0 {
		goto aj
	}
ak:
	Q = r
al:
	bQ = m.G1
	if bQ == 0 {
		goto am
	}
	d = p
	R = Q
an:
	bS = m.G1
	if bS == 0 {
		goto ao
	}
	S = R
ap:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(P == 1) != 0 {
		goto aq
	}
ar:
	bZ = m.G1
	if bZ == 0 {
		goto as
	}
b:
	ca = m.G1
	if ca == 1 {
		g = N
		h = o
		i = c
		j = 7
		goto a
	}
	goto d
Z:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(af)))
	bz = *(*int32)(unsafe.Add(a, uint32(af)+4))
	p = by
	O = bz
	goto aa
e:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = at
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	goto b
ab:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	P = bG
	goto ac
ad:
	r = O
	ah = O
	goto ae
af:
	ai = bH
	goto ag
ah:
	bK = m.G1
	aj = 0
	if base.B2i32(bK == aj)|base.B2i32(P == aj) != 0 {
		goto at
	}
au:
	bM = m.G1
	if bM == 0 {
		goto av
	}
	goto ai
at:
	m.StepsLeft = b - 1
	Fn2328(m, r)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		ar = p
		as = r
		at = 0
		goto e
	}
	goto au
av:
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = bN
	goto al
aj:
	bP = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(bP)
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 7
	ak = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+83)))
	d = ak
	R = bR
	goto an
ao:
	if R != 0 {
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if bT != 0 {
		goto b
	}
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < bV {
		goto aw
	}
ax:
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(al)
	bW = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = bW + 1
	am = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if am == al {
		goto b
	}
	S = am
	goto ap
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto ax
aq:
	m.StepsLeft = b - 1
	Fn2323(m, S, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	an = 1
	bY = m.G1
	if bY == an {
		ar = d
		as = S
		at = an
		goto e
	}
	goto ar
as:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 7
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+164))
	if ap == 0 {
		goto b
	}
	s = ap
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 7
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+40))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = b0 + 1
	aq = *(*int32)(unsafe.Add(a, uint32(s)+164))
	if aq != 0 {
		s = aq
		goto ay
	}
	goto b
X:
	m.G0 = l + 32
	goto Y
}
func Fn3031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, ak, al, am, an, ao, e, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, c, J, j, p, Q, g, u, K, X, Y, az, aA, aB, aC, aD int32
	var aE, aF, q, aG, aH, Z, aI, v, F, aJ, aa, aK, aL, d, aM, k int32
	var aN, aO, ab, aP, aQ, R, aR, aS, ac, l, h, aT, G, S, T, L int32
	var aU, ad, U, V, ae, af, N, O, aV, aW, aX, w, H, n, I, aY int32
	var aZ, a0, ag, W, a1, a2, o, r, i, s, t, a3, a4, ah, ai, a5 int32
	var aj, a6, a7, x, y, z, A, B, C, D, E, a8, a9, ba, bb, bc int32
	var bd, f, be, bf, bg int32
	P = 0
	ak = m.G1
	if ak == 2 {
		goto c
	}
	c = l0
	J = l1
	j = l2
	p = l3
	Q = l4
	g = l5
	u = l6
	K = l7
	X = P
	Y = P
d:
	az = m.G1
	if az == 2 {
		goto e
	}
	q = P
f:
	aG = m.G1
	if aG == 0 {
		goto g
	}
	v = X
	F = Y
h:
	aJ = m.G1
	aa = 0
	if base.B2i32(aJ == aa)|base.B2i32(q == aa) != 0 {
		goto i
	}
	d = K
j:
	aM = m.G1
	if aM != 0 {
		goto k
	}
	k = base.B2i32(d == 0)
l:
	aN = m.G1
	if aN != 0 {
		goto m
	}
	if k != 0 {
		w = j
		H = p
		n = g
		I = u
		goto n
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	ab = base.B2i32(uint32(aO) <= 1)
o:
	aP = m.G1
	if ab|aP == 0 {
		goto p
	}
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(q == 1) != 0 {
		goto q
	}
	ac = u
r:
	l = p
	h = ac
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	N = j
	O = g
u:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
w:
	aX = m.G1
	if aX == 0 {
		o = c
		r = N
		i = l
		s = O
		t = h
		goto a
	}
	w = N
	H = l
	n = O
	I = h
n:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(q == 3) != 0 {
		goto x
	}
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
	W = c
A:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(q == 4) != 0 {
		goto B
	}
C:
	o = W
	r = w
	i = H
	s = n
	t = I
a:
	a3 = m.G1
	a4 = m.G1
	if a4 != 0 {
		goto D
	}
	ah = base.B2i32(i == 0)
E:
	if ah != 0 {
		goto F
	}
	ai = 1
G:
	if ai != 0 {
		goto H
	}
I:
	a7 = m.G1
	if a7 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 40
	ao = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+20))
	au = *(*int32)(unsafe.Add(a, uint32(e)+24))
	av = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ap
	J = ay
	j = aq
	p = ar
	Q = as
	g = at
	u = au
	K = av
	X = aw
	Y = ax
	goto d
b:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = E
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = F
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 40
	m.StepsLeft = b
	return 0
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	q = aF
	goto f
g:
	aH = m.G0
	Z = aH - 16
	m.G0 = Z
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	v = aI
	F = Z
	goto h
i:
	m.StepsLeft = b - 1
	aK = Fn3254(m, c, 128, J, u, K)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		x = c
		y = J
		z = j
		A = p
		B = g
		C = u
		D = K
		E = 0
		goto b
	}
	d = aK
	goto j
k:
	k = J
	goto l
m:
	ab = k
	goto o
p:
	l = 0
	h = p
	goto s
q:
	R = 1
	m.StepsLeft = b - 1
	aR = Fn3107(m, v, p, R)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == R {
		x = c
		y = k
		z = j
		A = p
		B = g
		C = u
		D = d
		E = R
		goto b
	}
	ac = aR
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(Q)
	if g == 0 {
		o = c
		r = j
		i = l
		s = g
		t = h
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G == 0 {
		o = c
		r = j
		i = l
		s = G
		t = h
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if S <= 0 {
		o = c
		r = S
		i = l
		s = G
		t = h
		goto a
	}
	T = S
	L = G + 16
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	if aU&32 == 0 {
		goto L
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if V == 3 {
		goto M
	}
	ae = 25306347
N:
	if V != 0 {
		goto O
	}
	af = 25306260
P:
	*(*int32)(unsafe.Add(a, uint32(F))) = af
	N = T
	O = V
	goto u
L:
	ad = L + 16
	U = T - 1
	if U != 0 {
		T = U
		L = ad
		goto K
	}
	o = c
	r = U
	i = l
	s = ad
	t = h
	goto a
M:
	ae = 25306260
	goto N
O:
	af = ae
	goto P
v:
	m.StepsLeft = b - 1
	Fn2323(m, c, 25203940, F)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		x = c
		y = k
		z = N
		A = l
		B = O
		C = h
		D = d
		E = 2
		goto b
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn2256(m, v, w)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		x = c
		y = k
		z = w
		A = H
		B = n
		C = I
		D = d
		E = 3
		goto b
	}
	goto y
z:
	ag = base.B2i32(n == 0)
	if n == 0 {
		o = ag
		r = w
		i = H
		s = n
		t = I
		goto a
	}
	W = ag
	goto A
B:
	m.StepsLeft = b - 1
	Fn2957(m, v, n)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		x = W
		y = k
		z = w
		A = H
		B = n
		C = I
		D = d
		E = 4
		goto b
	}
	goto C
D:
	ah = o
	goto E
F:
	ai = a3
	goto G
H:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(q == 5) != 0 {
		goto Q
	}
R:
	goto I
Q:
	aj = 1
	m.StepsLeft = b - 1
	Fn2844(m, v, i, aj)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == aj {
		x = o
		y = k
		z = r
		A = i
		B = s
		C = t
		D = d
		E = 5
		goto b
	}
	goto R
J:
	m.G0 = F + 16
	m.StepsLeft = b
	return d
}
func Fn3196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = 25291789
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
	l = 25291789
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
	l = 25291789
	n = d
	p = c
	goto b
n:
	m.StepsLeft = b - 1
	Fn2323(m, f, 25372458, x)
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
	Y = 25172505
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
	Fn2323(m, f, l, k)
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
func Fn3261(m *base.Module, l0 int32, l1 int32) int32 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	a := m.M
	var p, K, L, N, O, P, r, Q, R, S, q, j, B, T, U, V int32
	var W, X, Y, Z, C, aa, ab, D, E, F, b, l, ac, c, s, t int32
	var u, v, w, x, y, g, h, ad, d, e, ae, af, G, H, f, n int32
	var ag, ah, ai, aj, ak, o, z, al, I, am, an, J, k, ao, ap, aq int32
	var ar, as, at, au, A, av, aw, ax int32
	p = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	q = l0
	j = l1
	B = p
f:
	T = m.G1
	if T == 2 {
		goto g
	}
	C = p
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	F = p
	b = p
	l = B
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	z = j
l:
	al = m.G1
	I = 0
	if base.B2i32(al == I)|base.B2i32(C == I) != 0 {
		goto m
	}
n:
	an = m.G1
	if an != 0 {
		goto o
	}
	J = 1
p:
	k = J
c:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(r)+8))
	S = *(*int32)(unsafe.Add(a, uint32(r)+4))
	q = Q
	j = S
	B = R
	goto f
r:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	m.StepsLeft = i
	return 0
g:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	C = Z
	goto h
i:
	ab = m.G0
	D = ab - 16
	m.G0 = D
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = base.B2i32(E == 0)
	b = E
	l = D
	goto j
k:
	if F == 0 {
		goto s
	}
t:
	G = *(*int32)(unsafe.Add(a, uint32(j)+28))
	H = G & 32768
	if H != 0 {
		o = H
		goto d
	}
	f = 0
	if G&4096 == f {
		k = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+35)))
	if ag&16 == 0 {
		k = f
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+428))
	if ah != 0 {
		k = f
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)+220))
	if ai != 0 {
		k = f
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+408))
	if aj <= 0 {
		o = f
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+432))
	if ak == 0 {
		k = f
		goto c
	}
	o = f
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	z = o
	goto l
s:
	c = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if s == c {
		goto u
	}
	if s&223 != 83 {
		goto v
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if t == 0 {
		goto w
	}
	if t&223 != 81 {
		goto x
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if u == 0 {
		goto y
	}
	if u&223 != 76 {
		goto z
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if v == 0 {
		goto A
	}
	if v&223 != 73 {
		goto B
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if w == 0 {
		goto C
	}
	if w&223 != 84 {
		goto D
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if x == 0 {
		goto E
	}
	if x&223 != 69 {
		goto F
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if y == 0 {
		goto G
	}
	if y == 95 {
		o = j
		goto d
	}
	g = y + 27706832
	h = 25302483
b:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	d = h
	e = ad
a:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[33]))))
	if e == af {
		o = j
		goto d
	}
	goto t
u:
	d = 25302477
	e = c
	goto a
v:
	g = s + 27706832
	h = 25302477
	goto b
w:
	d = 25302478
	e = c
	goto a
x:
	g = t + 27706832
	h = 25302478
	goto b
y:
	d = 25302479
	e = c
	goto a
z:
	g = u + 27706832
	h = 25302479
	goto b
A:
	d = 25302480
	e = c
	goto a
B:
	g = v + 27706832
	h = 25302480
	goto b
C:
	d = 25302481
	e = c
	goto a
D:
	g = w + 27706832
	h = 25302481
	goto b
E:
	d = 25302482
	e = c
	goto a
F:
	g = x + 27706832
	h = 25302482
	goto b
G:
	d = 25302483
	e = c
	goto a
m:
	m.StepsLeft = i - 1
	Fn2323(m, q, 25290024, l)
	a = m.M
	i = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto r
	}
	goto n
o:
	J = z
	goto p
q:
	m.G0 = l + 16
	m.StepsLeft = i
	return k
}
func Fn3300(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, g, A, k, B int32
	var C, an, ao, ap, aq, ar, as, at, t, au, av, h, D, aw, E, F int32
	var ax, G, ay, az, u, aA, aB, H, I, v, c, i, l, J, K, aC int32
	var L, aD, aE, w, aF, x, aG, aH, N, aI, O, j, aJ, n, o, P int32
	var y, aK, Q, R, aL, S, aM, aN, aO, aP, T, aQ, aR, z, p, aS int32
	var aT, q, U, V, W, X, r, aU, Y, Z, aV, aa, ab, aW, aX, aY int32
	var aZ, a0, a1, e, a2, a3, a4 int32
	var a5, ac, s int64
	f = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	g = l1
	A = f
	k = f
	B = f
	C = f
	ac = 0
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	t = f
h:
	au = m.G1
	av = m.G1
	if av != 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D == 176 {
		goto j
	}
	E = D
k:
	F = E & 255
	if F != 177 {
		goto l
	}
	G = h
m:
	ay = *(*int32)(unsafe.Add(a, uint32(G)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	u = az
n:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if aA&16 != 0 {
		goto o
	}
	H = 0
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = I
	c = h
	i = u
	l = H
	s = base.I64_extend_i32_s(u) + 1
	J = base.B2i32(I == 0)
q:
	if J != 0 {
		goto r
	}
	K = 1
s:
	if K != 0 {
		goto t
	}
	x = k
u:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(t == 1) != 0 {
		goto v
	}
	O = x
w:
	j = O
x:
	aJ = m.G1
	if aJ == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 28
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ai
	A = am
	k = aj
	B = ak
	C = al
	ac = a5
	goto f
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ab
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = s
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 28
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
	t = at
	goto h
i:
	v = g
	c = A
	i = B
	l = C
	s = ac
	J = l0
	goto q
j:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	E = aw
	goto k
l:
	if F != 139 {
		u = 1
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+20))
	G = ax
	goto m
o:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = aB
	goto p
r:
	K = au
	goto s
t:
	aC = m.G1
	L = 0
	if base.B2i32(aC == L)|base.B2i32(t == L) != 0 {
		goto z
	}
	w = k
A:
	aF = m.G1
	if aF == 0 {
		j = w
		goto x
	}
	x = w
	goto u
z:
	m.StepsLeft = b - 1
	aD = Fn2279(m, v, s)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		aa = k
		ab = 0
		goto a
	}
	w = aD
	goto A
v:
	m.StepsLeft = b - 1
	aH = Fn2263(m, s)
	a = m.M
	b = m.StepsLeft
	N = 1
	aI = m.G1
	if aI == N {
		aa = x
		ab = N
		goto a
	}
	O = aH
	goto w
y:
	if j != 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return j
B:
	if 0 < i {
		goto D
	}
E:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(j+i))) = uint8(aV)
	goto C
D:
	n = 8
	o = j
	P = i
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y == 176 {
		goto G
	}
	Q = y
H:
	R = Q & 255
	if R != 177 {
		goto I
	}
	S = c
J:
	aM = *(*int32)(unsafe.Add(a, uint32(S)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN < 2 {
		z = c
		goto b
	}
	if y != 139 {
		goto K
	}
L:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = aP
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+n)))
	z = aR
b:
	m.StepsLeft = b - 1
	p = Fn3191(m, z)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		r = p
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+n)))
	m.StepsLeft = b - 1
	q = Fn3191(m, aT)
	a = m.M
	b = m.StepsLeft
	if p < 65 {
		goto d
	}
	if q < 65 {
		goto d
	}
	U = 67
	if 66 < uint32(q) {
		goto N
	}
	V = 65
O:
	if 66 < uint32(p) {
		goto P
	}
	W = V
Q:
	r = W
c:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(r)
	if r == 69 {
		goto R
	}
S:
	Y = 1
	Z = P - Y
	if Z != 0 {
		n = n + 16
		o = o + Y
		P = Z
		goto F
	}
	goto E
G:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Q = aK
	goto H
I:
	if R != 139 {
		z = c
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = aL
	goto J
K:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aO != 139 {
		T = c
		goto M
	}
	goto L
d:
	if q < 65 {
		goto T
	}
	X = q
U:
	r = X | 64
	goto c
N:
	V = U
	goto O
P:
	W = U
	goto Q
T:
	X = p
	goto U
R:
	aU = 67
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aU)
	goto S
}
func Fn3332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var F, p, q, r, s, t, u, v, e, f, N, c, d, O, P, w int32
	var G, x, g, y, z, A, h, H, i, j, k, B, I, Q, R, l int32
	var C, J, S, T, n, D, K, U, V, o, E, L, W, X int32
	F = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == F {
		goto f
	}
	if p&223 != 83 {
		goto g
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if q == 0 {
		goto h
	}
	if q&223 != 81 {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if r == 0 {
		goto j
	}
	if r&223 != 76 {
		goto k
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if s == 0 {
		goto l
	}
	if s&223 != 73 {
		goto m
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if t == 0 {
		goto n
	}
	if t&223 != 84 {
		goto o
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if u == 0 {
		goto p
	}
	if u&223 != 69 {
		goto q
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if v == 0 {
		goto r
	}
	if v == 95 {
		goto s
	}
	e = 25302483
	f = v + 27706832
b:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c = e
	d = N
a:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[33]))))
	if d != P {
		goto c
	}
s:
	w = 7
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(G+w))))
	if g == 0 {
		i = x
		j = g
		goto d
	}
	if x != g {
		i = x
		j = g
		goto d
	}
	y = G + 8
	z = 25215129
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if h == 0 {
		i = A
		j = h
		goto d
	}
	H = 1
	if A == h {
		y = y + H
		z = z + H
		goto t
	}
	i = A
	j = h
d:
	if j-i == 0 {
		goto u
	}
	o = w
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[35]))))
	if E == L {
		goto w
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[33]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[33]))))
	if W != X {
		goto c
	}
x:
	o = o + 1
	goto v
c:
	m.StepsLeft = b
	return F
f:
	c = 25302477
	d = 0
	goto a
g:
	e = 25302477
	f = p + 27706832
	goto b
h:
	c = 25302478
	d = 0
	goto a
i:
	e = 25302478
	f = q + 27706832
	goto b
j:
	c = 25302479
	d = 0
	goto a
k:
	e = 25302479
	f = r + 27706832
	goto b
l:
	c = 25302480
	d = 0
	goto a
m:
	e = 25302480
	f = s + 27706832
	goto b
n:
	c = 25302481
	d = 0
	goto a
o:
	e = 25302481
	f = t + 27706832
	goto b
p:
	c = 25302482
	d = 0
	goto a
q:
	e = 25302482
	f = u + 27706832
	goto b
r:
	c = 25302483
	d = 0
	goto a
u:
	k = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[36]))))
	if B == I {
		goto z
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[33]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[33]))))
	if Q != R {
		goto A
	}
B:
	k = k + 1
	goto y
A:
	if l2 == 0 {
		goto c
	}
	l = 7
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[37]))))
	if C == J {
		goto D
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[33]))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[33]))))
	if S == T {
		goto e
	}
	n = 7
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+n))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[35]))))
	if D == K {
		goto F
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[33]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[33]))))
	if U != V {
		goto c
	}
G:
	n = n + 1
	goto E
z:
	if B != 0 {
		goto B
	}
	m.StepsLeft = b
	return 1
e:
	l = l + 1
	goto C
D:
	if C != 0 {
		goto e
	}
	m.StepsLeft = b
	return 1
F:
	if D != 0 {
		goto G
	}
	m.StepsLeft = b
	return 1
w:
	if E != 0 {
		goto x
	}
	m.StepsLeft = b
	return 1
}
func Fn3400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aU, aV, aW, aX, aY, e, aZ, a0, a1, a2, a3, a4, a5, c, g int32
	var k, u, am, an, v, a6, a7, a8, a9, ba, bb, bc, w, bd, be, ao int32
	var ap, bf, N, d, bg, bh, bi, x, bj, aq, O, bk, bl, bm, bn, bo int32
	var y, bp, bq, br, bs, n, h, ar, P, bt, bu, bv, bw, bx, by, bz int32
	var z, bA, bB, A, bC, o, bD, B, as, at, bE, Q, au, R, p, C int32
	var bF, av, bG, bH, q, bI, r, aw, ax, bJ, s, bK, D, ay, az, bL int32
	var S, aA, T, E, U, bM, bN, aB, bO, F, bP, aC, i, l, j, bQ int32
	var bR, bS, aD, V, bT, W, X, Y, Z, bU, bV, bW, bX, bY, bZ, G int32
	var b0, b1, b2, aE, b3, H, b4, aF, aG, b5, b6, aH, I, aa, b7, J int32
	var b8, b9, aI, ca, aJ, cb, aK, aL, aM, cc, ab, cd, ce, ac, aN, aO int32
	var cf, cg, ch, aP, ci, aQ, aR, cj, ck, cl, ad, ae, af, cm, cn, co int32
	var K, cp, cq, aS, cr, ag, ah, ai, aj, cs, ct, cu, cv, cw, cx, f int32
	var cy, cz, cA int32
	var cB, L, aT, ak, al int64
	t = 0
	aU = m.G1
	if aU == 2 {
		goto g
	}
	c = l0
	g = l1
	k = l2
	u = l3
	am = t
	an = t
	v = t
	L = 0
h:
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	w = t
j:
	bd = m.G1
	if bd == 0 {
		goto k
	}
	N = am
	d = an
l:
	bg = m.G1
	if bg == 0 {
		goto m
	}
	x = N
n:
	bj = m.G1
	aq = 0
	if base.B2i32(bj == aq)|base.B2i32(w == aq) != 0 {
		goto o
	}
	H = u
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	I = H
	aa = x
r:
	b7 = m.G1
	if b7 == 0 {
		goto s
	}
	J = I
t:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(w == 1) != 0 {
		goto u
	}
	aJ = J
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	aL = aJ
x:
	aM = aL
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	ad = aM
	ae = aa
	af = v
	ak = L
A:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(w == 2) != 0 {
		goto B
	}
	K = ad
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
a:
	cr = m.G1
	if cr == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 36
	aY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cB = *(*int64)(unsafe.Add(a, uint32(e)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aZ
	g = a5
	k = a0
	u = a1
	am = a2
	an = a3
	v = a4
	L = cB
	goto h
c:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aj
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = al
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 36
	m.StepsLeft = b
	return
i:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	w = bc
	goto j
k:
	be = m.G0
	ao = 32
	ap = be - ao
	m.G0 = ap
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	N = bf & ao
	d = ap
	goto l
m:
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bh = Fn3191(m, k)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	x = bi
	goto n
o:
	O = 0
	bk = m.G1
	if bk == 2 {
		goto G
	}
	n = x
	h = u
	ar = O
	P = O
H:
	bt = m.G1
	if bt == 2 {
		goto I
	}
	z = O
J:
	bA = m.G1
	if bA == 0 {
		goto K
	}
	A = ar
L:
	bC = m.G1
	if bC == 0 {
		goto M
	}
	R = h
	p = A
	C = P
N:
	bF = m.G1
	av = 0
	if base.B2i32(bF == av)|base.B2i32(z == av) != 0 {
		goto O
	}
	q = R
P:
	bI = m.G1
	if bI == 0 {
		goto Q
	}
	r = q
	aw = p
	ax = C
R:
	bJ = m.G1
	if bJ == 0 {
		goto S
	}
	T = r
	E = aw
	U = ax
T:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(z == 1) != 0 {
		goto U
	}
	F = T
V:
	bP = m.G1
	if F != 0 {
		goto W
	}
	aC = 1
X:
	if aC == 0 {
		V = F
		goto e
	}
	i = F
	l = E
	j = U
b:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(z == 2) != 0 {
		goto Y
	}
	aD = i
Z:
	V = aD
e:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b3 = m.G1
	if b3 == 1 {
		ag = u
		ah = x
		ai = v
		al = L
		aj = 0
		goto c
	}
	H = aE
	goto p
G:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	br = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = bp
	h = bs
	ar = bq
	P = br
	goto H
d:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = Z
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = Y
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	aE = 0
	goto f
I:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	z = bz
	goto J
K:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	A = base.B2i32(bB&4 == 0)
	goto L
M:
	if A != 0 {
		r = h
		aw = A
		ax = P
		goto R
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if bD&2 != 0 {
		goto ab
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = 0
	at = base.B2i32(B == as)
	if at == as {
		goto ac
	}
	au = at
ad:
	R = au
	p = o
	C = B
	goto N
ab:
	i = h
	l = o
	j = o
	goto b
ac:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	Q = bE & 2
	if Q != 0 {
		i = Q
		l = o
		j = B
		goto b
	}
	au = Q
	goto ad
O:
	m.StepsLeft = b - 1
	bG = Fn2526(m, n, p)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		W = R
		X = p
		Y = C
		Z = 0
		goto d
	}
	q = bG
	goto P
Q:
	if q == 0 {
		i = q
		l = p
		j = C
		goto b
	}
	V = q
	goto e
S:
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if bK&2 != 0 {
		goto ae
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ay = 0
	az = base.B2i32(D == ay)
	if az == ay {
		goto af
	}
	aA = az
ag:
	T = aA
	E = s
	U = D
	goto T
ae:
	i = r
	l = s
	j = s
	goto b
af:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(D)+5)))
	S = bL & 2
	if S != 0 {
		i = S
		l = s
		j = D
		goto b
	}
	aA = S
	goto ag
U:
	m.StepsLeft = b - 1
	bN = Fn2526(m, n, E)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bO = m.G1
	if bO == aB {
		W = T
		X = E
		Y = U
		Z = aB
		goto d
	}
	F = bN
	goto V
W:
	aC = bP
	goto X
Y:
	m.StepsLeft = b - 1
	bR = Fn2526(m, n, j)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		W = i
		X = l
		Y = j
		Z = 2
		goto d
	}
	aD = bR
	goto Z
aa:
	aE = V
	goto f
q:
	aF = 0
	aG = base.B2i32(H == aF)
	if aG == aF {
		goto ah
	}
ai:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aH
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aT
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1507
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b6
	I = base.B2i32(k == aH)
	aa = aG
	goto r
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if b5 != 1446 {
		goto a
	}
	goto ai
s:
	if I != 0 {
		aM = I
		goto y
	}
	J = d + 4
	goto t
u:
	m.StepsLeft = b - 1
	b9 = Fn2478(m, J, k)
	a = m.M
	b = m.StepsLeft
	aI = 1
	ca = m.G1
	if ca == aI {
		ag = J
		ah = aa
		ai = v
		al = L
		aj = aI
		goto c
	}
	aJ = b9
	goto v
w:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if aK != 0 {
		goto a
	}
	aL = aK
	goto x
z:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < ab {
		goto aj
	}
ak:
	m.StepsLeft = b - 1
	ci = Fn3191(m, g)
	a = m.M
	b = m.StepsLeft
	if ci <= 65 {
		goto al
	}
am:
	aQ = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	aR = aQ << 3
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	ad = aR
	ae = cl
	af = cj
	ak = base.I64_extend_i32_u(aR)
	goto A
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = ce
	aN = ab
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	cf = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	if cf == cd {
		goto ao
	}
ap:
	aP = aN - 1
	if aP != 0 {
		ac = ac + 8
		aN = aP
		goto an
	}
	goto ak
ao:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+32)))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(g)+32)))
	if cg == ch {
		goto a
	}
	goto ap
al:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto am
B:
	m.StepsLeft = b - 1
	cn = Fn2733(m, ae, af, ak)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		ag = ad
		ah = ae
		ai = af
		al = ak
		aj = 2
		goto c
	}
	K = cn
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	if K != 0 {
		cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
		aS = K + cq<<3
		*(*int32)(unsafe.Add(a, uint32(aS-4))) = k
		*(*int32)(unsafe.Add(a, uint32(aS-8))) = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto a
E:
	m.G0 = d + 32
	goto F
}
func Fn3410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, U, V, W, X, Y, f, Z, aa, ab, ac, ad, ae, c, e, l int32
	var F, v, G, af, ag, ah, ai, aj, ak, al, i, am, an, w, x, ao int32
	var H, I, J, y, n, z, ap, K, aq, ar, g, as, at, L, au, N int32
	var b, A, av, j, aw, ax, ay, az, aA, aB, aC, aD, O, aE, aF, aG int32
	var aH, o, aI, aJ, p, aK, aL, aM, B, aN, aO, aP, aQ, aR, P, Q int32
	var R, aS, aT, C, aU, aV, aW, S, D, aX, q, r, s, t, u, aY int32
	var aZ, a0, a1, a2, a3, h, a4, a5, a6 int32
	var a7, T, E int64
	_, _ = aO, aQ
	k = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	c = l0
	e = l1
	l = l2
	F = k
	v = k
	G = k
	T = 0
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	i = k
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	w = F
	x = G
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	y = l
	n = w
	z = x
	E = T
l:
	ap = m.G1
	K = 0
	if base.B2i32(ap == K)|base.B2i32(i == K) != 0 {
		goto m
	}
	g = y
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	b = n
	A = v
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	j = A
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
t:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	aF = m.G1
	if aF == 0 {
		goto a
	}
c:
	aG = m.G1
	if aG == 0 {
		goto w
	}
	o = c
x:
	aI = m.G1
	if aI == 0 {
		goto y
	}
	p = o
z:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	B = p
B:
	aN = m.G1
	if aN == 0 {
		goto C
	}
	Q = B
D:
	R = Q
E:
	aS = m.G1
	if aS == 0 {
		goto F
	}
	C = R
G:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
a:
	aW = m.G1
	if aW == 0 {
		goto I
	}
	S = b
J:
	D = S
d:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 32
	Y = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a7 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = Z
	e = ae
	l = aa
	F = ab
	v = ac
	G = ad
	T = a7
	goto f
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = u
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = E
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 32
	m.StepsLeft = d
	return 0
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	i = al
	goto h
i:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(e)+48)))
	w = 0
	x = base.B2i32(l <= an)
	goto j
k:
	if x != 0 {
		D = w
		goto d
	}
	H = 7
	I = (l + H) & -8
	J = I << 2
	y = J
	n = H
	z = I
	E = base.I64_extend_i32_u(J)
	goto l
m:
	m.StepsLeft = d - 1
	aq = Fn2279(m, c, E)
	a = m.M
	d = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		q = c
		r = y
		s = n
		t = v
		u = 0
		goto b
	}
	g = aq
	goto n
o:
	if g == 0 {
		D = n
		goto d
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(e)+48)))
	L = at << 2
	if L != 0 {
		goto L
	}
M:
	N = *(*int32)(unsafe.Add(a, uint32(e)+52))
	b = N
	A = base.B2i32(N == e+60)
	goto p
L:
	au = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, g, au, L)
	goto M
q:
	if A != 0 {
		goto a
	}
	j = base.B2i32(c == 0)
	goto r
s:
	if j != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(ax) <= uint32(b) {
		goto N
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(ay) <= uint32(b) {
		goto O
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(b) < uint32(aA)) {
		aB = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = aB
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = b
		goto a
	}
N:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if aC == 0 {
		goto c
	}
	goto t
O:
	az = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = b
	goto a
u:
	m.StepsLeft = d - 1
	Fn2254(m, c, b)
	a = m.M
	d = m.StepsLeft
	O = 1
	aE = m.G1
	if aE == O {
		q = c
		r = g
		s = b
		t = j
		u = O
		goto b
	}
	goto v
w:
	if b == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[28]))
	o = base.B2i32(aH == 0)
	goto x
y:
	if o != 0 {
		R = o
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[29]))
	p = aJ
	goto z
A:
	m.StepsLeft = d - 1
	aL = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	d = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		q = p
		r = g
		s = b
		t = j
		u = 2
		goto b
	}
	B = aL
	goto B
C:
	aO = 28480744
	aP = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = aP - B
	aQ = 28480780
	aR = *(*int32)(unsafe.Add(a, _consts[31]))
	P = aR - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = P
	Q = P
	goto D
F:
	aT = *(*int32)(unsafe.Add(a, _consts[32]))
	C = aT
	goto G
H:
	m.StepsLeft = d - 1
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	d = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		q = C
		r = g
		s = b
		t = j
		u = 3
		goto b
	}
	goto a
I:
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = g
	S = 0
	goto J
K:
	m.StepsLeft = d
	return D
}
func Fn3588(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, aw, ax, ay, az, aA, f, aB, aC, aD, aE, aF, aG, l, n, o int32
	var I, J, v, aH, aI, aJ, aK, aL, aM, aN, w, aO, K, L, b, p int32
	var aP, N, aQ, aR, x, aS, aT, aU, aV, aW, c, aX, aY, q, y, aZ int32
	var a0, O, a1, a2, e, r, s, P, a3, a4, a5, Q, R, a6, S, T int32
	var a7, U, a8, a9, ba, bb, bc, V, W, bd, be, bf, X, z, Y, Z int32
	var aa, ab, A, B, ac, ad, g, ae, bg, t, bh, af, bi, bj, bk, bl int32
	var bm, j, u, ag, bn, C, bo, bp, bq, br, bs, bt, bu, ah, bv, D int32
	var E, ai, F, aj, bw, ak, bx, by, bz, al, am, an, G, bA, H, bB int32
	var bC, ao, ap, aq, ar, as, bD, bE, bF, bG, bH, bI, h, bJ, bK, bL int32
	var i, at, au, bM, bN int64
	var bO, av float64
	k = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	l = l0
	n = l1
	o = l2
	I = k
	J = k
	v = k
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	w = k
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	b = I
	p = J
j:
	aP = m.G1
	N = 0
	if base.B2i32(aP == N)|base.B2i32(w == N) != 0 {
		goto k
	}
	x = n
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	al = x
	am = o
	an = p
	G = v
n:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(w == 1) != 0 {
		goto o
	}
c:
	bC = m.G1
	if bC == 0 {
		goto p
	}
q:
	m.StepsLeft = d
	return
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 24
	aA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = aB
	n = aG
	o = aC
	I = aD
	J = aE
	v = aF
	goto f
d:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = as
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ar
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 24
	m.StepsLeft = d
	return
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	w = aN
	goto h
i:
	K = m.G0
	L = K + -64
	m.G0 = L
	b = L
	p = K + -48
	goto j
k:
	m.StepsLeft = d - 1
	aQ = Fn3584(m, l, n, o, p)
	a = m.M
	d = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		ao = n
		ap = o
		aq = p
		ar = v
		as = 0
		goto d
	}
	x = aQ
	goto l
m:
	if x != 0 {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	if aT != 0 {
		goto r
	}
	c = b + 16
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if aY == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(O-10000) < 4294952583 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = a1
	r = O
	s = a2
b:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if P&1 == 0 {
		goto u
	}
t:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	a3 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(a3)
v:
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+58)) = uint8(be)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	X = bf & -2
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(X)
	bM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bN = base.I64_rem_s(bM+43200000, int64(86400000))
	z = base.I32_wrap_i64(bN)
	Y = base.I32_div_s(z, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = 60000
	aa = base.I32_div_s(z, Z)
	ab = base.I32_rem_s(base.I32_extend16_s(aa), int32(60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_div(base.F64_convert_i32_s(z-aa*Z), float64(1000))
	A = Y
	B = ab
	ac = X
w:
	ad = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ad)
	g = 10
	ae = base.I32_div_s(B, g)
	bg = base.I32_rem_s(ae, g)
	t = 48
	bh = bg + t
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bh)
	af = base.I32_div_s(A, g)
	bi = base.I32_rem_s(af, g)
	bj = bi + t
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bj)
	bk = B - ae*g + t
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bk)
	bl = A - af*g + t
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bl)
	av = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if ac&4 != 0 {
		goto x
	}
	ah = base.I32_trunc_sat_f64_s(av)
	bv = base.I32_div_s(ah, int32(10))
	D = ah
	E = 0
	ai = 8
	F = bv
y:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(E)
	aj = 10
	bw = base.I32_rem_s(D, aj)
	ak = 48
	bx = bw + ak
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bx)
	by = base.I32_rem_s(F, aj)
	bz = by + ak
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bz)
	al = D
	am = F
	an = E
	G = ai
	goto n
r:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	A = aW
	B = aV
	ac = aU
	goto w
a:
	goto v
u:
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(a4)
	a5 = base.B2i32(e < 3)
	if e < 3 {
		goto z
	}
	Q = e
A:
	R = 306001
	a6 = base.I32_div_s(Q*R+R, int32(10000))
	S = r - a5
	T = 100
	a7 = base.I32_div_u_s(S*36525+172251900, T)
	U = (S + 4800) & 65535
	a8 = base.I32_div_u_s(U, T)
	a9 = base.I32_div_u_s(U, int32(400))
	at = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(s+a6+a7-a8+a9+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(c))) = at
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if ba == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bO = *(*float64)(unsafe.Add(a, uint32(c)+32))
	au = base.I64_extend_i32_s(bb*60000+bc*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(bO, float64(1000)), float64(0.5))) + at)
	*(*int64)(unsafe.Add(a, uint32(c))) = au
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if V == 0 {
		goto a
	}
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+41)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	bd = P&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(c))) = au - base.I64_extend_i32_s(V*60000)
	goto a
s:
	q = 1
	y = 2000
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if aZ == 0 {
		e = q
		r = y
		s = q
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a0 != 24 {
		e = q
		r = y
		s = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	e = q
	r = y
	s = 2
	goto b
z:
	Q = e + 12
	goto A
x:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bm)
	j = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(av, float64(1000)), float64(0.5)))
	u = 10
	ag = base.I32_div_s(j, u)
	bn = base.I32_rem_s(ag, u)
	C = 48
	bo = bn + C
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bo)
	bp = base.I32_div_s(j, int32(100))
	bq = base.I32_rem_s(bp, u)
	br = bq + C
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(br)
	bs = j - ag*u + C
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bs)
	bt = base.I32_div_s(j, int32(1000))
	bu = base.I32_div_s(j, int32(10000))
	D = bt
	E = 46
	ai = 12
	F = bu
	goto y
o:
	H = 1
	m.StepsLeft = d - 1
	Fn2412(m, l, b, G, H, -1)
	a = m.M
	d = m.StepsLeft
	bB = m.G1
	if bB == H {
		ao = al
		ap = am
		aq = an
		ar = G
		as = H
		goto d
	}
	goto c
p:
	m.G0 = b - -64
	goto q
}
func Fn3682(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aD, aE, aF, aG, aH, h, aI, aJ, aK, aL, aM, aN, w, f, J int32
	var ab, ac, l, aO, aP, aQ, aR, aS, aT, aU, i, aV, aW, K, ad, j int32
	var x, c, aX, aY, y, aZ, a0, z, a1, ae, a2, a3, L, a4, a5, af int32
	var a6, a7, ag, ah, ai, aj, N, a8, a9, A, ba, ak, bb, al, am, bc int32
	var bd, be, B, n, o, bf, an, bg, bh, bi, O, bj, ao, P, bk, Q int32
	var C, bl, bm, bn, ap, R, g, bo, bp, aq, bq, br, S, bs, T, bt int32
	var bu, bv, bw, bx, D, by, bz, bA, d, ar, as, bB, bC, bD, bE, bF int32
	var bG, bH, E, bI, at, p, F, bJ, au, bK, av, bL, bM, U, bN, V int32
	var bO, bP, aw, bQ, ax, e, bR, bS, bT, ay, bU, bV, bW, bX, bY, az int32
	var aA, bZ, b0, b1, W, X, b2, b3, b4, b5, b6, b7, G, b8, b9, ca int32
	var Y, cb, Z, cc, H, cd, ce, aB, aa, cf, q, r, s, t, u, cg int32
	var ch, ci, cj, ck, cl, k, cm, cn, co int32
	var cp, aC, cq, I int64
	_, _ = a5, a6
	v = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	w = l0
	f = l1
	J = l2
	ab = v
	ac = v
	l = v
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	i = v
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	j = J
	x = ab
	c = ac
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	y = x
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	z = y
o:
	a1 = m.G1
	ae = 0
	if base.B2i32(a1 == ae)|base.B2i32(i == ae) != 0 {
		goto p
	}
	L = z
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	ah = L
	ai = l
s:
	aj = ah
	N = ai
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
	A = aj
v:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
x:
	al = A
	am = N
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	B = j
	n = al
	o = am
A:
	bf = m.G1
	if o != 0 {
		goto B
	}
	an = 1
C:
	if an != 0 {
		goto D
	}
	P = o
E:
	bk = m.G1
	if bk == 0 {
		goto F
	}
	C = B
G:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
I:
	bn = m.G1
	if bn == 0 {
		goto J
	}
	R = f
	g = C
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	S = R
M:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
	Z = g
O:
	cc = m.G1
	if cc == 0 {
		aa = Z
		goto e
	}
	H = Z
b:
	cd = m.G1
	if cd == 0 {
		goto P
	}
	aB = H
Q:
	aa = aB
e:
	cf = m.G1
	if cf == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = aI
	f = aN
	J = aJ
	ab = aL
	ac = aK
	l = aM
	goto g
a:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = u
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 24
	m.StepsLeft = b
	return
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	i = aU
	goto i
j:
	aW = m.G0
	K = aW - 112
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	ad = *(*int32)(unsafe.Add(a, uint32(w)+8))
	j = ad
	x = base.B2i32(ad == 0)
	c = K
	goto k
l:
	if x != 0 {
		al = x
		am = l
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, _consts[28]))
	y = base.B2i32(aY == 0)
	goto m
n:
	if y != 0 {
		aj = y
		N = l
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[29]))
	z = a0
	goto o
p:
	m.StepsLeft = b - 1
	a2 = m.T0[z].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		q = f
		r = j
		s = z
		t = l
		u = 0
		goto a
	}
	L = a2
	goto q
r:
	a5 = 28480744
	af = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = af - L
	a6 = 28480780
	a7 = *(*int32)(unsafe.Add(a, _consts[31]))
	ag = a7 - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = ag
	ah = ag
	ai = af
	goto s
u:
	a9 = *(*int32)(unsafe.Add(a, _consts[32]))
	A = a9
	goto v
w:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bb = m.G1
	if bb == ak {
		q = f
		r = j
		s = A
		t = N
		u = ak
		goto a
	}
	goto x
z:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, _consts[38]))
	B = 0
	n = bd
	o = be
	goto A
B:
	an = bf
	goto C
D:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 2) != 0 {
		goto T
	}
	O = o
U:
	bj = m.G1
	if O != 0 {
		goto V
	}
	ao = 1
W:
	if ao == 0 {
		aa = B
		goto e
	}
	P = O
	goto E
T:
	m.StepsLeft = b - 1
	bh = Fn2259(m)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		q = f
		r = B
		s = n
		t = o
		u = 2
		goto a
	}
	O = bh
	goto U
V:
	ao = bj
	goto W
F:
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	C = c + 8
	goto G
H:
	m.StepsLeft = b - 1
	Fn2268(m, C, f, n)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		q = f
		r = C
		s = n
		t = P
		u = 3
		goto a
	}
	goto I
J:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = base.B2i32(ap == 0)
	g = ap
	goto K
L:
	if R != 0 {
		H = g
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(g+bp))) = uint8(aq)
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bq == aq {
		H = g
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if br&4 != 0 {
		H = g
		goto b
	}
	S = c + 8
	goto M
N:
	T = 0
	bt = m.G1
	if bt == 2 {
		goto X
	}
	d = S
	ar = T
	as = T
	aC = 0
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	E = T
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	p = ar
	F = as
	I = aC
ac:
	bJ = m.G1
	if F != 0 {
		goto ad
	}
	au = 1
ae:
	if au != 0 {
		goto af
	}
	V = p
ag:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(E == 1) != 0 {
		goto ah
	}
	ax = V
ai:
	e = ax
aj:
	bR = m.G1
	bS = m.G1
	if bS != 0 {
		goto ak
	}
	if e != 0 {
		goto al
	}
	bX = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bX)
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = base.B2i32(bY == 0)
am:
	if az != 0 {
		goto an
	}
	aA = 1
ao:
	if aA != 0 {
		goto ap
	}
aq:
	b1 = m.G1
	if b1 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cb = m.G1
	if cb == 1 {
		q = S
		r = g
		s = n
		t = P
		u = 4
		goto a
	}
	Z = Y
	goto O
X:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	bz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(D)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = by
	ar = bA
	as = bz
	aC = cp
	goto Y
d:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = X
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = I
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	Y = 0
	goto c
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	E = bH
	goto aa
ab:
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	p = at
	F = base.B2i32(at == 0)
	I = cq + 1
	goto ac
ad:
	au = bJ
	goto ae
af:
	bK = m.G1
	av = 0
	if base.B2i32(bK == av)|base.B2i32(E == av) != 0 {
		goto as
	}
	U = p
at:
	bN = m.G1
	if bN == 0 {
		e = U
		goto aj
	}
	V = U
	goto ag
as:
	m.StepsLeft = b - 1
	bL = Fn2279(m, p, I)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		W = p
		X = 0
		goto d
	}
	U = bL
	goto at
ah:
	m.StepsLeft = b - 1
	bP = Fn2263(m, I)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bQ = m.G1
	if bQ == aw {
		W = V
		X = aw
		goto d
	}
	ax = bP
	goto ai
ak:
	az = F
	goto am
al:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = bT + 1
	if ay != 0 {
		goto au
	}
av:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	bW = bV | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	Y = e
	goto c
au:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, e, bU, ay)
	goto av
an:
	aA = bR
	goto ao
ap:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(E == 2) != 0 {
		goto aw
	}
ax:
	goto aq
aw:
	m.StepsLeft = b - 1
	Fn2275(m, d)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		W = e
		X = 2
		goto d
	}
	goto ax
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	Y = e
	goto c
P:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = ce
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aa
	m.G0 = c + 112
	goto S
}
func Fn3982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bv, bw, bx, by, bz, k, bA, bB, bC, bD, bE, bF, f, c, d int32
	var aA, y, D, bG, bH, bI, bJ, bK, bL, bM, i, bN, z, bO, bP, E int32
	var j, bQ, aB, aC, aD, F, aE, A, G, bR, aF, ac, bS, bT, bU, bV int32
	var bW, l, bX, bY, bZ, b0, b1, b2, ad, H, I, J, aG, aH, b3, b4 int32
	var b5, b6, b7, b8, b9, ae, ca, cb, af, aI, cc, cd, ce, K, L, ag int32
	var cf, aJ, aK, cg, ch, g, ci, cj, aL, N, O, ah, ck, aM, aN, aO int32
	var cl, aP, aQ, aR, aS, cm, aT, cn, co, aU, aV, aW, aX, cp, cq, cr int32
	var cs, ct, cu, n, cv, cw, cx, aY, cy, ai, cz, B, P, Q, cA, aj int32
	var cB, cC, cD, cE, cF, o, cG, cH, cI, cJ, cK, cL, ak, R, S, T int32
	var aZ, a0, cM, cN, cO, cP, cQ, cR, cS, al, cT, cU, am, a1, cV, cW int32
	var cX, U, V, an, cY, a2, a3, cZ, c0, h, c1, c2, a4, W, X, ao int32
	var c3, a5, a6, a7, c4, a8, a9, ba, bb, c5, bc, c6, c7, bd, be, bf int32
	var bg, c8, c9, da, db, dc, dd, p, de, df, dg, bh, bi, dh, q, di int32
	var bj, bk, bl, bm, Y, ap, Z, dj, dk, dl, aq, dm, e, bn, ar, as int32
	var dn, aa, do, dp, dq, dr, at, bo, au, ds, bp, av, aw, ax, ay, dt int32
	var du, ab, dv, dw, dx, bq, br, bs, bt, bu, dy, dz, az, dA, dB, dC int32
	var r, s, t, u, v, w, dD, dE, dF, dG, dH, dI, x, dJ, dK, dL int32
	C = 0
	bv = m.G1
	if bv == 2 {
		goto j
	}
	f = l0
	c = l1
	d = l2
	aA = C
	y = C
	D = C
k:
	bG = m.G1
	if bG == 2 {
		goto l
	}
	i = C
m:
	bN = m.G1
	if bN != 0 {
		goto n
	}
	z = base.B2i32(c < 0)
o:
	bO = m.G1
	if bO == 0 {
		goto p
	}
	E = z
	j = D
q:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	A = E
	G = y
s:
	bR = m.G1
	aF = 0
	if base.B2i32(bR == aF)|base.B2i32(i == aF) != 0 {
		goto t
	}
	ai = f
u:
	cz = m.G1
	if cz == 0 {
		e = ai
		bn = A
		ar = G
		as = j
		goto v
	}
	B = ai
	P = A
	Q = G
d:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	q = B
x:
	di = m.G1
	if di == 0 {
		goto y
	}
	Y = P
	ap = Q
	Z = j
z:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	aq = ap
B:
	dm = m.G1
	if dm == 0 {
		goto C
	}
D:
	e = q
	bn = Y
	ar = aq
	as = Z
v:
	dn = m.G1
	if dn != 0 {
		goto E
	}
	aa = base.B2i32(c == 0)
F:
	do = m.G1
	if do == 0 {
		goto G
	}
H:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
J:
	dr = m.G1
	if dr == 0 {
		goto K
	}
	bo = d
L:
	au = bo
e:
	ds = m.G1
	if ds == 0 {
		goto M
	}
	bp = e
	av = au
	aw = aa
	ax = ar
	ay = as
N:
	dt = m.G1
	if dt == 0 {
		goto O
	}
	ab = bp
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
	bq = ab
	br = av
	bs = aw
	bt = ax
	bu = ay
T:
	dy = m.G1
	if dy == 0 {
		goto U
	}
	az = bq
V:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
X:
	dC = m.G1
	if dC == 0 {
		goto Y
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
	k = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = bA
	c = bF
	d = bB
	aA = bC
	y = bD
	D = bE
	goto k
a:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = w
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 24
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
	i = bM
	goto m
n:
	z = aA
	goto o
p:
	if z != 0 {
		bp = f
		av = d
		aw = z
		ax = y
		ay = D
		goto N
	}
	if 536870912 <= uint32(c) {
		bq = f
		br = d
		bs = z
		bt = y
		bu = D
		goto T
	}
	bP = *(*int32)(unsafe.Add(a, _consts[39]))
	E = base.B2i32(127 < uint32(c))
	j = bP
	goto q
r:
	if E != 0 {
		B = f
		P = E
		Q = y
		goto d
	}
	aB = c << 2
	aC = 12
	if uint32(aC) < uint32(aB) {
		goto Z
	}
	aD = aC
aa:
	F = aD + 12
	aE = base.B2i32(base.B2i32(uint32(F) < 513) == 0)
	if base.B2i32(uint32(F) < 513) == 0 {
		B = f
		P = F
		Q = aE
		goto d
	}
	A = F
	G = aE
	goto s
Z:
	aD = aB
	goto aa
t:
	ac = 0
	bS = m.G1
	if bS == 2 {
		goto ab
	}
	ad = f
	H = j
	I = 8199
	J = A
	aG = ac
	aH = ac
ac:
	b3 = m.G1
	if b3 == 2 {
		goto ad
	}
	ae = ac
ae:
	ca = m.G1
	if ca == 0 {
		goto af
	}
	K = ad
	L = aG
	ag = aH
ag:
	cf = m.G1
	aJ = 0
	if base.B2i32(cf == aJ)|base.B2i32(ae == aJ) != 0 {
		goto ah
	}
	g = K
ai:
	ci = m.G1
	cj = m.G1
	if cj != 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if g&3 != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if N&31 != 26 {
		goto b
	}
	if N&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N & -131078
	aN = N
	aO = aL
ak:
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	aP = aN
	aQ = aO
	aR = base.B2i32(cl&64 == 0)
al:
	if aR != 0 {
		goto am
	}
	aS = 1
an:
	if aS != 0 {
		goto ao
	}
ap:
	co = m.G1
	if co == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cy = m.G1
	if cy == 1 {
		r = f
		s = d
		t = A
		u = G
		v = j
		w = 0
		goto a
	}
	ai = aY
	goto u
ab:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 24
	bW = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	bY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = bX
	H = b2
	I = bY
	J = bZ
	aG = b0
	aH = b1
	goto ac
g:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aX
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ag
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 24
	aY = 0
	goto f
ad:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ae = b9
	goto ae
af:
	cb = m.G0
	af = cb - 16
	m.G0 = af
	aI = 12
	cc = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+aI)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+328)))
	K = ce
	L = af
	ag = af + aI
	goto ag
ah:
	aK = 1
	m.StepsLeft = b - 1
	cg = Fn5611(m, K, H, I, aK, J, ag)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == aK {
		aU = K
		aV = I
		aW = J
		aX = 0
		goto g
	}
	g = cg
	goto ai
aj:
	aP = I
	aQ = J
	aR = H
	goto al
b:
	O = int32(uint32(aL-12) >> 2)
	ah = 127
	ck = base.B2i32(uint32(O) < uint32(ah))
	if uint32(O) < uint32(ah) {
		goto ar
	}
	aM = ah
as:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = aM<<19 | 1610612736
	aN = ck
	aO = O
	goto ak
ar:
	aM = O
	goto as
am:
	aS = ci
	goto an
ao:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(ae == 1) != 0 {
		goto at
	}
au:
	goto ap
at:
	m.StepsLeft = b - 1
	Fn5612(m, g)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cn = m.G1
	if cn == aT {
		aU = g
		aV = aP
		aW = aQ
		aX = aT
		goto g
	}
	goto au
aq:
	m.G0 = L + 16
	aY = g
	goto f
w:
	aj = 0
	cB = m.G1
	if cB == 2 {
		goto av
	}
	ak = B
	R = j
	S = 7
	T = 24
	aZ = aj
	a0 = aj
aw:
	cM = m.G1
	if cM == 2 {
		goto ax
	}
	al = aj
ay:
	cT = m.G1
	if cT == 0 {
		goto az
	}
	U = ak
	V = aZ
	an = a0
aA:
	cY = m.G1
	a2 = 0
	if base.B2i32(cY == a2)|base.B2i32(al == a2) != 0 {
		goto aB
	}
	h = U
aC:
	c1 = m.G1
	c2 = m.G1
	if c2 != 0 {
		goto aD
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if h&3 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W&31 != 26 {
		goto c
	}
	if W&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W & -131078
	a6 = W
	a7 = a4
aE:
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	a8 = a6
	a9 = a7
	ba = base.B2i32(c4&64 == 0)
aF:
	if ba != 0 {
		goto aG
	}
	bb = 1
aH:
	if bb != 0 {
		goto aI
	}
aJ:
	c7 = m.G1
	if c7 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bi = 1
	dh = m.G1
	if dh == bi {
		r = B
		s = d
		t = P
		u = Q
		v = j
		w = bi
		goto a
	}
	q = bh
	goto x
av:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 24
	cF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(o)))
	cH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ak = cG
	R = cL
	S = cH
	T = cI
	aZ = cJ
	a0 = cK
	goto aw
i:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bg
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = an
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 24
	bh = 0
	goto h
ax:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	al = cS
	goto ay
az:
	cU = m.G0
	am = cU - 16
	m.G0 = am
	a1 = 12
	cV = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+a1)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+328)))
	U = cX
	V = am
	an = am + a1
	goto aA
aB:
	a3 = 1
	m.StepsLeft = b - 1
	cZ = Fn5611(m, U, R, S, a3, T, an)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == a3 {
		bd = U
		be = S
		bf = T
		bg = 0
		goto i
	}
	h = cZ
	goto aC
aD:
	a8 = S
	a9 = T
	ba = R
	goto aF
c:
	X = int32(uint32(a4-12) >> 2)
	ao = 127
	c3 = base.B2i32(uint32(X) < uint32(ao))
	if uint32(X) < uint32(ao) {
		goto aL
	}
	a5 = ao
aM:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = a5<<19 | 1610612736
	a6 = c3
	a7 = X
	goto aE
aL:
	a5 = X
	goto aM
aG:
	bb = c1
	goto aH
aI:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(al == 1) != 0 {
		goto aN
	}
aO:
	goto aJ
aN:
	m.StepsLeft = b - 1
	Fn5612(m, h)
	a = m.M
	b = m.StepsLeft
	bc = 1
	c6 = m.G1
	if c6 == bc {
		bd = h
		be = a8
		bf = a9
		bg = bc
		goto i
	}
	goto aO
aK:
	m.G0 = V + 16
	bh = h
	goto h
y:
	bj = q + 20
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	bl = q + 12
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk
	bm = q + 16
	*(*int32)(unsafe.Add(a, uint32(bm))) = c
	Y = bl
	ap = bm
	Z = bj
	goto z
A:
	m.StepsLeft = b - 1
	dk = Fn5711(m, c, 4)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		r = q
		s = d
		t = Y
		u = ap
		v = Z
		w = 2
		goto a
	}
	aq = dk
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq
	goto D
E:
	aa = bn
	goto F
G:
	if aa != 0 {
		au = d
		goto e
	}
	if d == 0 {
		au = d
		goto e
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn3980(m, e, 0, c, d, e)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		r = e
		s = d
		t = aa
		u = ar
		v = as
		w = 3
		goto a
	}
	goto J
K:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = c
		bo = at
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at&-4161537 | c<<15
	m.StepsLeft = b
	return e
M:
	m.StepsLeft = b
	return e
O:
	du = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = du
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5048(m, ab, 25356773, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		r = ab
		s = av
		t = aw
		u = ax
		v = ay
		w = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dz = *(*int32)(unsafe.Add(a, _consts[3]))
	az = dz
	goto V
W:
	m.StepsLeft = b - 1
	Fn5048(m, az, 25252444, 0)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		r = az
		s = br
		t = bs
		u = bt
		v = bu
		w = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aY, aZ, a0, a1, a2, h, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var e, k, d, c, f, g, l, y, S, bc, bd, be, bf, bg, bh, bi int32
	var p, bj, z, bk, T, U, V, bl, W, X, bm, r, bn, bo, Y, Z int32
	var bp, aa, ab, ac, bq, D, n, ad, ae, br, bs, bt, bu, af, bv, bw int32
	var bx, by, ag, ah, bz, ai, bA, bB, bC, bD, bE, s, bF, A, bG, aj int32
	var ak, q, al, i, E, F, o, am, G, t, an, ao, H, B, ap, I int32
	var aq, ar, bH, as, J, at, bI, C, au, av, aw, ax, bJ, bK, K, bL int32
	var bM, bN, bO, bP, ay, bQ, bR, az, aA, bS, bT, bU, bV, bW, bX, bY int32
	var aB, bZ, b0, L, aC, N, O, b1, aD, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, aE, ca, cb, cc, cd, ce, cf, cg, u, v, w, ch, ci, cj, ck int32
	var cl, cm, j, cn, co, cp int32
	var cq, aF, aG, aH, P, cr, aI, aJ, aK, Q, aL, cs, aM, aN, ct, aO int64
	var aP, aQ, aR, aS, R, cu, aT, aU, cv, aV, aW, aX int64
	_ = bH
	x = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	e = l0
	k = l1
	d = l2
	c = l3
	f = l4
	g = l5
	l = l6
	y = l7
	S = x
k:
	bc = m.G1
	if bc == 2 {
		goto l
	}
	p = x
m:
	bj = m.G1
	if bj != 0 {
		goto n
	}
	z = base.B2i32(uint32(c) < 70)
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	n = z
	ad = x
	ae = x
q:
	br = m.G1
	if br == 0 {
		goto r
	}
s:
	bu = m.G1
	af = 0
	if base.B2i32(bu == af)|base.B2i32(p == af) != 0 {
		goto t
	}
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
e:
	bx = m.G1
	by = m.G1
	if by != 0 {
		goto w
	}
	ag = base.B2i32(uint32(n) < uint32(c))
x:
	if ag != 0 {
		goto y
	}
	ah = 1
z:
	if ah != 0 {
		goto A
	}
B:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(p == 2) != 0 {
		goto C
	}
D:
	bE = m.G1
	if bE == 0 {
		goto E
	}
	s = n
b:
	bF = m.G1
	if bF != 0 {
		goto F
	}
	A = base.B2i32(d != f)
G:
	bG = m.G1
	if bG == 0 {
		goto H
	}
I:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(p == 3) != 0 {
		goto J
	}
K:
	ce = m.G1
	if ce == 0 {
		goto L
	}
f:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(p == 4) != 0 {
		goto M
	}
g:
	m.StepsLeft = b
	return
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 36
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+32))
	e = a3
	k = a4
	d = a5
	c = a6
	f = a7
	g = a8
	l = a9
	y = ba
	S = bb
	goto k
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = w
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = v
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 36
	m.StepsLeft = b
	return
l:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	p = bi
	goto m
n:
	z = S
	goto o
p:
	if z != 0 {
		s = z
		goto b
	}
	T = 2
	U = 1
	V = c << (uint(U) % 32)
	bl = base.I32_div_u_s(V, int32(5))
	W = *(*int32)(unsafe.Add(a, uint32(bl<<(uint(T)%32)+d)))
	if W != 0 {
		goto N
	}
	X = U
O:
	bm = *(*int32)(unsafe.Add(a, uint32(V&-4+d)))
	if bm != 0 {
		goto P
	}
	r = base.B2i32(W != 0)
Q:
	if uint32(r) <= 1 {
		goto R
	}
S:
	Y = 2
	Z = 1
	bp = base.I32_div_u_s(g<<(uint(Z)%32), int32(5))
	aa = *(*int32)(unsafe.Add(a, uint32(bp<<(uint(Y)%32)+f)))
	if aa != 0 {
		goto T
	}
	ab = Z
U:
	ac = int32(uint32(g) >> 1)
	bq = *(*int32)(unsafe.Add(a, uint32(ac<<2+f)))
	if bq != 0 {
		goto V
	}
	D = base.B2i32(aa != 0)
W:
	n = ac
	ad = D
	ae = base.B2i32(1 < uint32(D))
	goto q
N:
	X = T
	goto O
P:
	r = X
	goto Q
R:
	bn = base.I32_div_u_s(c*3, int32(5))
	if r != 1 {
		s = r
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn<<2+d)))
	if bo == 0 {
		s = r
		goto b
	}
	goto S
T:
	ab = Y
	goto U
V:
	D = ab
	goto W
r:
	if ae != 0 {
		goto e
	}
	bs = base.I32_div_u_s(g*3, int32(5))
	if ad == 1 {
		goto X
	}
Y:
	goto s
X:
	bt = *(*int32)(unsafe.Add(a, uint32(bs<<2+f)))
	if bt != 0 {
		goto e
	}
	goto Y
t:
	m.StepsLeft = b - 1
	Fn4297(m, e, k, f, g, d, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		u = l
		v = n
		w = 0
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return
w:
	ag = n
	goto x
y:
	ah = bx
	goto z
A:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(p == 1) != 0 {
		goto Z
	}
aa:
	bB = m.G1
	if bB == 0 {
		goto ab
	}
	goto B
Z:
	m.StepsLeft = b - 1
	Fn4189(m, e, k, d, c, f, g, l, y, 2064)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bA = m.G1
	if bA == ai {
		u = l
		v = n
		w = ai
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b
	return
C:
	m.StepsLeft = b - 1
	Fn4194(m, e, k, d, c, f, g, l, y)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		u = l
		v = n
		w = 2
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return
F:
	A = l
	goto G
H:
	if A != 0 {
		goto f
	}
	if c != g {
		goto f
	}
	aj = 0
	if k == aj {
		goto h
	}
	ak = k << 2
	if ak == 0 {
		goto h
	}
	base.MemoryFill(m, e, int32(0), ak)
h:
	if c == 0 {
		goto c
	}
	q = c - 1
	if q != 0 {
		goto ac
	}
ad:
	au = *(*int32)(unsafe.Add(a, uint32(d+q<<2)))
	if au == 0 {
		goto c
	}
	av = e + q<<3
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(av))))
	aV = base.I64_extend_i32_u(au)
	aW = cv + aV*aV
	*(*uint32)(unsafe.Add(a, uint32(av))) = uint32(aW)
	aX = int64(uint64(aW) >> 32)
	if aX == 0 {
		goto c
	}
	aw = 2
	ax = e + q<<(uint(aw)%32) + c<<(uint(aw)%32)
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bJ + base.I32_wrap_i64(aX)
c:
	goto I
ac:
	al = 2
	i = aj
	E = e
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = i << 2
	o = *(*int32)(unsafe.Add(a, uint32(d+F)))
	if o == 0 {
		goto af
	}
	am = e + i<<3
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	aF = base.I64_extend_i32_u(o)
	aG = cq + aF*aF
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(aG)
	G = 1
	t = i + G
	aH = int64(uint64(aG) >> 32)
	P = base.I64_extend_i32_u(o << (uint(G) % 32))
	if (q-i)&G != 0 {
		goto ag
	}
	Q = aH
	H = t
ah:
	if i != c-al {
		goto ai
	}
	R = Q
aj:
	if R == 0 {
		C = t
		goto d
	}
	J = F + (e + c<<(uint(al)%32))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(J))))
	aT = R + cu
	*(*uint32)(unsafe.Add(a, uint32(J))) = uint32(aT)
	aU = int64(uint64(aT) >> 32)
	if aU == 0 {
		C = t
		goto d
	}
	at = J + 4
	bI = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bI + base.I32_wrap_i64(aU)
	C = t
d:
	if q != C {
		i = i + 1
		E = E + 4
		goto ae
	}
	goto ad
af:
	C = i + 1
	goto d
ag:
	an = t << 2
	ao = an + (e + F)
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(ao))))
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(an+d))))
	aJ = aH + cr + aI*P
	*(*uint32)(unsafe.Add(a, uint32(ao))) = uint32(aJ)
	if o < 0 {
		goto ak
	}
	aK = 0
al:
	Q = int64(uint64(aJ)>>32) + aK
	H = i + 2
	goto ah
ak:
	aK = aI
	goto al
ai:
	B = H << 2
	aL = Q
	ap = c - H
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = B + E
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	aq = B + d
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(aq))))
	aN = aL + cs + aM*P
	*(*uint32)(unsafe.Add(a, uint32(I))) = uint32(aN)
	ar = I + 4
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(ar))))
	bH = base.B2i32(o < 0)
	if o < 0 {
		goto an
	}
	aO = 0
ao:
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(aq+4))))
	aQ = ct + (int64(uint64(aN)>>32) + aO) + aP*P
	*(*uint32)(unsafe.Add(a, uint32(ar))) = uint32(aQ)
	if o < 0 {
		goto ap
	}
	aR = 0
aq:
	aS = int64(uint64(aQ)>>32) + aR
	as = ap - 2
	if as != 0 {
		B = B + 8
		aL = aS
		ap = as
		goto am
	}
	R = aS
	goto aj
an:
	aO = aM
	goto ao
ap:
	aR = aP
	goto aq
J:
	K = 0
	bL = m.G1
	if bL == 2 {
		goto ar
	}
	az = K
	aA = K
as:
	bS = m.G1
	if bS == 2 {
		goto at
	}
	aB = K
au:
	bZ = m.G1
	if bZ == 0 {
		goto av
	}
	N = az
	O = aA
aw:
	b1 = m.G1
	aD = 0
	if base.B2i32(b1 == aD)|base.B2i32(aB == aD) != 0 {
		goto ax
	}
ay:
	b3 = m.G1
	if b3 == 0 {
		goto az
	}
i:
	cd = m.G1
	if cd == 1 {
		u = A
		v = s
		w = 3
		goto a
	}
	goto K
ar:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	bR = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = bR
	aA = bQ
	goto as
aA:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = O
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = N
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	goto i
at:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aB = bY
	goto au
av:
	b0 = m.G0
	L = b0 - 16
	m.G0 = L
	m.StepsLeft = b - 1
	aC = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aC
	N = aC
	O = L
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn10157(m, N)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto aA
	}
	goto ay
az:
	m.G0 = O + 16
	goto i
L:
	m.StepsLeft = b
	return
M:
	m.StepsLeft = b - 1
	Fn4297(m, e, k, d, c, f, g)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		u = A
		v = s
		w = 4
		goto a
	}
	goto g
	goto g
}
func Fn4326(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, aw, ax, ay, az, aA, N, aB, aC, b, O, aD, aE, aF, aG, aH int32
	var aI, aJ, P, aK, aL, Q, k, R, aM, aN, aO, S, T, U, V, W int32
	var aP, aQ, d, B, X, Y, C, Z, q, aa, ab, D, ac, r, ad, E int32
	var F, ae, s, af, ag, f, e, g, l, aR, t, u, G, H, ah, I int32
	var ai, aj, J, n, o, p, h, i, j, v, w, ak, al, K, am, an int32
	var ao, x, y, aS, aT, aU, ap, aV, aW, aX, aY, aZ, aq, a0, a1, L int32
	var z, a2, a3, a4, a5, a6, a7, a8, ar, a9, ba, as, bb, at, bc, bd int32
	var be, bf, bg, bh, bi, bj, au, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, av, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	_ = aT
	A = 0
	aw = m.G1
	if aw == 2 {
		goto f
	}
	b = l0
	O = A
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	P = A
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	k = O
	R = A
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
m:
	aU = m.G1
	ap = 0
	if base.B2i32(aU == ap)|base.B2i32(P == ap) != 0 {
		goto n
	}
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
a:
	bq = m.G1
	if bq == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 8
	aA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b = aB
	O = aC
	goto g
t:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = b
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = k
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	m.StepsLeft = c
	return 0
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	P = aJ
	goto i
j:
	aL = m.G0
	Q = aL - 16
	m.G0 = Q
	k = Q
	R = l1 - 1
	goto k
l:
	switch R {
	case 0:
		goto q
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	goto m
z:
	S = *(*int32)(unsafe.Add(a, _consts[41]))
	T = *(*int32)(unsafe.Add(a, _consts[42]))
	if T == 0 {
		goto A
	}
	V = T
B:
	if uint32(S) <= 76 {
		goto C
	}
	W = 0
D:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[43]))))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+20))
	m.StepsLeft = c - 1
	d = Fn12572(m, aP+28446160, aQ)
	a = m.M
	c = m.StepsLeft
	B = 1023
	if (b^d)&3 != 0 {
		goto E
	}
	if d&3 == 0 {
		goto F
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(X)
	if X == 0 {
		goto G
	}
	Y = 1
	C = b + Y
	Z = 1022
	q = d + Y
	if q&3 == 0 {
		f = C
		e = q
		g = Z
		l = 1
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aa)
	if aa == 0 {
		h = C
		i = q
		j = Z
		goto b
	}
	ab = 2
	D = b + ab
	ac = 1021
	r = d + ab
	if r&3 == 0 {
		f = D
		e = r
		g = ac
		l = 1
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ad)
	if ad == 0 {
		h = D
		i = r
		j = ac
		goto b
	}
	E = 3
	F = b + E
	ae = 1020
	s = d + E
	if s&E == 0 {
		f = F
		e = s
		g = ae
		l = 1
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(af)
	if af == 0 {
		h = F
		i = s
		j = ae
		goto b
	}
	ag = 4
	f = b + ag
	e = d + ag
	g = 1019
	l = 1
c:
	if l == 0 {
		x = f
		y = e
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aR == 0 {
		n = f
		o = e
		p = g
		goto e
	}
	if uint32(g) < 4 {
		n = f
		o = e
		p = g
		goto e
	}
	t = f
	u = e
	G = g
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = -2139062144
	if (16843008-H|H)&ah != ah {
		h = t
		i = u
		j = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	I = 4
	ai = t + I
	aj = u + I
	J = G - I
	if 3 < uint32(J) {
		t = ai
		u = aj
		G = J
		goto H
	}
	n = ai
	o = aj
	p = J
e:
	if p == 0 {
		x = n
		y = o
		goto d
	}
	h = n
	i = o
	j = p
b:
	v = h
	w = i
	ak = j
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(al)
	if al == 0 {
		x = v
		y = w
		goto d
	}
	K = 1
	am = v + K
	an = w + K
	ao = ak - K
	if ao != 0 {
		v = am
		w = an
		ak = ao
		goto I
	}
	x = am
	y = an
d:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aS)
	m.StepsLeft = c - 1
	aT = Fn12688(m, y)
	a = m.M
	c = m.StepsLeft
	goto a
y:
	bT = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+47)) = bT
	bU = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	goto a
x:
	bM = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+46)) = bM
	bN = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bS
	goto a
w:
	aO = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+31)) = aO
	bI = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	goto a
v:
	aN = int32(*(*uint16)(unsafe.Add(a, _consts[63])))
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(aN)
	bE = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	goto a
u:
	bA = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	goto a
A:
	U = 28745668
	*(*int32)(unsafe.Add(a, _consts[42])) = U
	V = U
	goto B
C:
	W = S
	goto D
E:
	n = b
	o = d
	p = B
	goto e
F:
	f = b
	e = d
	g = B
	l = 1
	goto c
G:
	h = b
	i = d
	j = B
	goto b
n:
	aV = m.G1
	if aV == 2 {
		goto J
	}
	L = 25297002
	z = k
K:
	a2 = m.G1
	if a2 == 2 {
		goto L
	}
	ar = 0
M:
	a9 = m.G1
	if a9 == 0 {
		goto N
	}
O:
	bb = m.G1
	at = 0
	if base.B2i32(bb == at)|base.B2i32(ar == at) != 0 {
		goto P
	}
Q:
	bd = m.G1
	if bd == 0 {
		goto R
	}
S:
	bn = m.G1
	if bn == 1 {
		goto t
	}
	goto o
J:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 8
	aZ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	L = a0
	z = a1
	goto K
T:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(au))) = L
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = z
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	goto S
L:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ar = a8
	goto M
N:
	ba = m.G0
	as = ba - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = z
	goto O
P:
	m.StepsLeft = c - 1
	Fn5076(m, L, z)
	a = m.M
	c = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto T
	}
	goto Q
R:
	m.StepsLeft = c - 1
	Fn5079(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b0 = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+22)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b))) = b3
	goto a
s:
	m.G0 = k + 16
	m.StepsLeft = c
	return b
}
func Fn4665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aO, aP, aQ, aR, aS, j, aT, aU, aV, aW, aX, I, J, s, ak int32
	var al, aY, aZ, a0, a1, a2, a3, a4, h, a5, a6, K, am, an, e, c int32
	var L, k, a7, ao, a8, ap, t, a9, aq, ba, l, bb, f, bc, bd, ar int32
	var be, bf, N, O, bg, as, bh, bi, P, bj, at, bk, bl, au, av, bm int32
	var bn, Q, R, bo, S, bp, bq, br, bs, bt, u, bu, bv, bw, bx, n int32
	var v, T, U, by, bz, bA, bB, bC, bD, bE, w, bF, aw, bG, bH, g int32
	var bI, x, bJ, ax, ay, V, bK, bL, az, bM, W, bN, X, bO, bP, bQ int32
	var Y, Z, aa, ab, bR, bS, bT, bU, bV, bW, y, bX, bY, bZ, ac, aA int32
	var b0, ad, b1, d, b2, z, b3, b4, b5, b6, b7, b8, A, b9, ca, cb int32
	var cc, B, ae, af, ag, cd, ce, cf, cg, ch, ci, cj, ck, aB, aC, cl int32
	var cm, aD, cn, co, cp, cq, cr, cs, ct, C, cu, cv, cw, aE, cx, D int32
	var cy, cz, E, cA, cB, cC, F, cD, cE, cF, cG, aF, cH, cI, cJ, cK int32
	var cL, aG, cM, cN, ah, aH, cO, cP, cQ, cR, cS, cT, cU, aI, cV, cW int32
	var G, aJ, aK, aL, cX, ai, aj, cY, aM, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, aN, c7, c8, c9, da, db, i, dc, o, p, q, dd, de, df, dg int32
	var dh, di, r, dj, dk, dl int32
	H = 0
	aO = m.G1
	if aO == 2 {
		goto h
	}
	I = l0
	J = l1
	s = l2
	ak = H
	al = H
i:
	aY = m.G1
	if aY == 2 {
		goto j
	}
	h = H
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	e = I
	c = J
	L = ak
	k = al
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	t = L
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	l = t
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	O = l
s:
	bg = m.G1
	as = 0
	if base.B2i32(bg == as)|base.B2i32(h == as) != 0 {
		goto t
	}
	P = O
u:
	bj = m.G1
	if bj == 0 {
		i = P
		goto b
	}
	at = P
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
	R = at
x:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	ad = R
z:
	b1 = m.G1
	if b1 == 0 {
		i = ad
		goto b
	}
	d = ad
a:
	b2 = m.G1
	if b2 != 0 {
		goto A
	}
	z = k + 12
B:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	D = z
D:
	cy = m.G1
	if cy == 0 {
		goto E
	}
	E = d
F:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	F = E
H:
	cD = m.G1
	if cD == 0 {
		goto I
	}
J:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
L:
	db = m.G1
	if db == 0 {
		goto M
	}
	i = F
b:
	dc = m.G1
	if dc == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = aT
	J = aX
	s = aU
	ak = aV
	al = aW
	goto i
c:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = q
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = k
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	m.StepsLeft = b
	return 0
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	h = a4
	goto k
l:
	a6 = m.G0
	K = a6 - 16
	m.G0 = K
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = an
	e = am
	c = an
	L = base.B2i32(am&1 == 0)
	k = K
	goto m
n:
	if L != 0 {
		goto d
	}
	if c&1 == 0 {
		goto d
	}
	ao = 1
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if a8&ao != 0 {
		goto d
	}
	if c < e {
		i = ao
		goto b
	}
	if e < c {
		goto O
	}
	ap = 0
P:
	i = ap
	goto b
d:
	t = base.B2i32(e == 0)
	goto o
O:
	ap = -1
	goto P
p:
	if t != 0 {
		d = t
		goto a
	}
	aq = e & 3
	if aq != 0 {
		d = aq
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	l = ba&31 - 4
	goto q
r:
	switch l {
	case 0:
		at = l
		goto v
	case 1:
	default:
		d = l
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	if f != bc {
		d = f
		goto a
	}
	if c == 0 {
		d = f
		goto a
	}
	if c&3 != 0 {
		d = f
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&31 != 5 {
		d = f
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	be = base.B2i32(ar != f)
	if ar != f {
		d = be
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	N = bf & 4
	if N != 0 {
		d = N
		goto a
	}
	O = N
	goto s
t:
	m.StepsLeft = b - 1
	bh = Fn9629(m, e, c)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		o = c
		p = O
		q = 0
		goto c
	}
	P = bh
	goto u
w:
	bl = base.B2i32(c == 0)
	if c == 0 {
		d = bl
		goto a
	}
	au = c & 3
	if au != 0 {
		d = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = base.B2i32(av&31 != 4)
	if av&31 != 4 {
		d = bm
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	Q = bn & 2
	if Q != 0 {
		d = Q
		goto a
	}
	R = Q
	goto x
y:
	S = 0
	bp = m.G1
	if bp == 2 {
		goto Q
	}
	n = e
	v = c
	T = S
	U = S
R:
	by = m.G1
	if by == 2 {
		goto S
	}
	w = S
T:
	bF = m.G1
	aw = 0
	if base.B2i32(bF == aw)|base.B2i32(w == aw) != 0 {
		goto U
	}
	g = T
V:
	bI = m.G1
	if bI != 0 {
		goto W
	}
	x = base.B2i32(g == 2)
X:
	bJ = m.G1
	if bJ == 0 {
		goto Y
	}
	V = n
Z:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(w == 1) != 0 {
		goto aa
	}
	W = V
ab:
	bN = m.G1
	if bN == 0 {
		goto ac
	}
	X = W
ad:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(w == 2) != 0 {
		goto ae
	}
af:
	bQ = m.G1
	if bQ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = 1
	b0 = m.G1
	if b0 == aA {
		o = c
		p = R
		q = aA
		goto c
	}
	ad = ac
	goto z
Q:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	n = bu
	v = bx
	T = bv
	U = bw
	goto R
f:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ab
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aa
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
	ac = 0
	goto e
S:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	w = bE
	goto T
U:
	m.StepsLeft = b - 1
	bG = Fn7418(m, n, v)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		Y = n
		Z = T
		aa = U
		ab = 0
		goto f
	}
	g = bG
	goto V
W:
	x = U
	goto X
Y:
	if x != 0 {
		X = n
		goto ad
	}
	ax = 0
	ay = base.B2i32(g&1 == ax)
	if ay != ax {
		V = ay
		goto Z
	}
	ac = g >> 1
	goto e
aa:
	m.StepsLeft = b - 1
	bL = Fn7419(m, g)
	a = m.M
	b = m.StepsLeft
	az = 1
	bM = m.G1
	if bM == az {
		Y = V
		Z = g
		aa = x
		ab = az
		goto f
	}
	W = bL
	goto ab
ac:
	ac = W
	goto e
ae:
	m.StepsLeft = b - 1
	Fn4468(m, X, v, 25239939)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		Y = X
		Z = g
		aa = x
		ab = 2
		goto f
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	z = c
	goto B
C:
	b4 = m.G1
	if b4 == 2 {
		goto ah
	}
	B = e
	ae = 135
	af = 1
	ag = z
ai:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto aj
	}
	aB = 0
ak:
	if base.B2i32(cd == 0)|base.B2i32(aB == 0) != 0 {
		goto al
	}
	aD = B
am:
	cn = m.G1
	if cn == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cx = m.G1
	if cx == 1 {
		o = z
		p = d
		q = 2
		goto c
	}
	D = aE
	goto D
ah:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = b9
	ae = ca
	af = cb
	ag = cc
	goto ai
ao:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ag
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	aE = 0
	goto g
aj:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aB = ck
	goto ak
al:
	aC = 1
	m.StepsLeft = b - 1
	cl = Fn10879(m, B, ae, af, ag, aC)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == aC {
		goto ao
	}
	aD = cl
	goto am
an:
	aE = aD
	goto g
E:
	cz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	E = cz
	goto F
G:
	m.StepsLeft = b - 1
	cB = Fn4201(m, D, e, E)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		o = D
		p = E
		q = 3
		goto c
	}
	F = cB
	goto H
I:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+4)))
	if cF == 0 {
		i = F
		goto b
	}
	goto J
K:
	aF = 0
	cH = m.G1
	if cH == 2 {
		goto ap
	}
	ah = s
	aH = aF
aq:
	cO = m.G1
	if cO == 2 {
		goto ar
	}
	aI = aF
as:
	cV = m.G1
	if cV == 0 {
		goto at
	}
	ai = ah
	aj = aH
au:
	cY = m.G1
	aM = 0
	if base.B2i32(cY == aM)|base.B2i32(aI == aM) != 0 {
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
		o = D
		p = F
		q = 4
		goto c
	}
	goto L
ap:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aG)))
	cN = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ah = cM
	aH = cN
	goto aq
az:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ai
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aj
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	goto ay
ar:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aI = cU
	goto as
at:
	cW = m.G0
	G = cW - 16
	m.G0 = G
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah+28))))
	if aJ&1 != 0 {
		goto aA
	}
	aK = 25234344
aB:
	*(*int32)(unsafe.Add(a, uint32(G))) = aK
	if aJ&2 != 0 {
		goto aC
	}
	aL = 25404212
aD:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aL
	cX = *(*int32)(unsafe.Add(a, _consts[23]))
	ai = cX
	aj = G
	goto au
aA:
	aK = 25171663
	goto aB
aC:
	aL = 25169781
	goto aD
av:
	m.StepsLeft = b - 1
	Fn5048(m, ai, 25289830, aj)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto az
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.G0 = k + 16
	m.StepsLeft = b
	return i
}
func Fn4788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bS, bT, bU, bV, bW, g, bX, bY, bZ, b0, b1, b2, b3, l, h int32
	var aL, Y, aM, Z, F, b4, b5, b6, b7, b8, b9, ca, i, cb, aN, aO int32
	var aa, n, cc, aP, ab, cd, ce, cf, cg, ch, ac, ci, cj, ck, d, ad int32
	var aQ, cl, cm, cn, co, cp, cq, cr, aR, cs, ct, aS, o, cu, aT, aU int32
	var cv, cw, e, cx, cy, cz, ae, aV, af, aW, aX, aY, aZ, a0, p, a1 int32
	var a2, a3, a4, cA, cB, cC, cD, cE, cF, ag, cG, cH, cI, a5, cJ, c int32
	var cK, a6, ah, cL, ai, a7, aj, a8, cM, G, cN, ak, cO, cP, a9, cQ int32
	var ba, cR, bb, cS, f, H, cT, cU, cV, cW, cX, cY, bc, cZ, c0, I int32
	var al, c1, c2, c3, c4, c5, c6, c7, c8, bd, c9, da, be, db, dc, dd int32
	var de, df, dg, dh, bf, di, dj, dk, bg, bh, dl, q, dm, dn, r, do int32
	var dp, dq, dr, ds, dt, bi, du, dv, J, am, dw, dx, dy, dz, dA, dB int32
	var dC, dD, bj, dE, dF, bk, dG, dH, dI, dJ, dK, dL, dM, bl, dN, dO int32
	var dP, bm, dQ, B, dR, bn, an, dS, K, dT, dU, dV, dW, dX, s, dY int32
	var dZ, d0, d1, d2, d3, ao, L, ap, C, aq, bo, d4, d5, d6, d7, d8 int32
	var d9, ea, ar, eb, ec, j, as, N, at, D, ed, bp, au, ee, bq, br int32
	var ef, eg, av, eh, bs, aw, ax, ei, ej, bt, ek, bu, el, bv, bw, bx int32
	var by, em, en, eo, ep, eq, er, t, es, et, eu, bz, ev, bA, ew, bB int32
	var ay, ex, az, bC, aA, bD, ey, O, ez, aB, eA, eB, bE, eC, bF, eD int32
	var aC, bG, aD, E, P, eE, eF, Q, eG, bH, eH, eI, eJ, eK, eL, bI int32
	var eM, eN, R, bJ, eO, eP, eQ, eR, eS, eT, eU, bK, eV, eW, S, T int32
	var eX, bL, eY, eZ, bM, e0, e1, e2, e3, e4, e5, e6, bN, e7, e8, e9 int32
	var bO, fa, aE, fb, bP, fc, aF, aG, fd, fe, ff, fg, fh, fi, U, fj int32
	var fk, fl, fm, aH, aI, aJ, aK, fn, fo, fp, fq, fr, fs, ft, fu, bQ int32
	var bR, fv, fw, fx, fy, fz, fA, fB, fC, fD, V, fE, fF, fG, fH, fI int32
	var u, v, w, x, y, z, A, fJ, fK, fL, fM, fN, fO, k, fP, fQ int32
	var fR int32
	var W int64
	_ = fv
	X = 0
	bS = m.G1
	if bS == 2 {
		goto m
	}
	l = l0
	h = l1
	aL = l2
	Y = l3
	aM = l4
	Z = X
	F = X
n:
	b4 = m.G1
	if b4 == 2 {
		goto o
	}
	i = X
p:
	cb = m.G1
	if cb == 0 {
		goto q
	}
	aa = aL
	n = aM
r:
	cc = m.G1
	aP = 0
	if base.B2i32(cc == aP)|base.B2i32(i == aP) != 0 {
		goto s
	}
	c = aa
t:
	cK = m.G1
	if cK == 0 {
		goto u
	}
	f = Y
	H = Z
v:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	q = H
x:
	dm = m.G1
	if dm == 0 {
		goto y
	}
	r = F
z:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	B = h
B:
	dR = m.G1
	if dR == 0 {
		goto C
	}
	an = l
D:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	bA = an
F:
	ew = m.G1
	if ew == 0 {
		goto G
	}
	aD = bA
	E = c
	P = f
H:
	eE = m.G1
	if eE == 0 {
		goto I
	}
	Q = aD
J:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
	aE = Q
L:
	fb = m.G1
	if fb == 0 {
		goto M
	}
	aF = aE
	aG = B
N:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(i == 5) != 0 {
		goto O
	}
b:
	fI = m.G1
	if fI == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 28
	bW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = bX
	h = b3
	aL = bY
	Y = bZ
	aM = b0
	Z = b1
	F = b2
	goto n
a:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = A
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = z
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 28
	m.StepsLeft = b
	return 0
o:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	i = ca
	goto p
q:
	aN = m.G0
	aO = aN - 16
	m.G0 = aO
	aa = aN
	n = aO
	goto r
s:
	ab = 0
	cd = m.G1
	if cd == 2 {
		goto Q
	}
	d = 4
	ad = ab
	aQ = ab
R:
	cl = m.G1
	if cl == 2 {
		goto S
	}
	aR = ab
T:
	cs = m.G1
	if cs == 0 {
		goto U
	}
	o = aQ
V:
	cu = m.G1
	aT = 0
	if base.B2i32(cu == aT)|base.B2i32(aR == aT) != 0 {
		goto W
	}
	e = ad
X:
	cx = m.G1
	if cx == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cJ = m.G1
	if cJ == 1 {
		u = l
		v = h
		w = aa
		x = Y
		y = Z
		z = F
		A = 0
		goto a
	}
	c = a5
	goto t
Q:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	cj = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	d = ci
	ad = ck
	aQ = cj
	goto R
Z:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aU
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = o
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	a5 = 0
	goto c
S:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aR = cr
	goto T
U:
	ct = m.G0
	aS = ct - 16
	m.G0 = aS
	o = aS
	goto V
W:
	aU = 0
	m.StepsLeft = b - 1
	cv = Fn3976(m, aU, d)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto Z
	}
	e = cv
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cy&32 != 0 {
		goto aa
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ae = cz
ab:
	if d == 0 {
		goto d
	}
	aV = d & 7
	if aV == 0 {
		goto ac
	}
	af = ae
	aW = aV
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 2
	aX = af + 4
	aY = aW - 1
	if aY != 0 {
		af = aX
		aW = aY
		goto ad
	}
	aZ = aX
	a0 = d & -8
ae:
	if uint32(d) < 8 {
		goto d
	}
	p = aZ
	a1 = a0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 8589934594
	*(*int64)(unsafe.Add(a, uint32(p))) = W
	*(*int64)(unsafe.Add(a, uint32(p+24))) = W
	*(*int64)(unsafe.Add(a, uint32(p+16))) = W
	a2 = 8
	*(*int64)(unsafe.Add(a, uint32(p+a2))) = W
	a3 = a1 - a2
	if a3 != 0 {
		p = p + 32
		a1 = a3
		goto af
	}
d:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4&8192 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d
ah:
	m.G0 = o + 16
	a5 = e
	goto c
aa:
	ae = e + 12
	goto ab
ac:
	aZ = ae
	a0 = d
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(e))) = a4&-4161537 | d<<15
	goto ah
u:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&2048 != 0 {
		goto ai
	}
	ah = 0
	cL = m.G0
	ai = cL - 16
	m.G0 = ai
	a7 = *(*int32)(unsafe.Add(a, _consts[14]))
	if a7 == ah {
		goto aj
	}
	G = a7
ak:
	if G != 0 {
		goto al
	}
am:
	ak = G
e:
	m.StepsLeft = b - 1
	cO = Fn5594(m, ak)
	a = m.M
	b = m.StepsLeft
	a9 = cO
an:
	m.StepsLeft = b - 1
	Fn5719(m, a9, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + 16
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = cQ
ao:
	if ba&8192 != 0 {
		goto ap
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bb = cR
aq:
	cS = *(*int32)(unsafe.Add(a, _consts[77]))
	f = bb
	H = cS
	goto v
ai:
	ba = a6
	goto ao
ar:
	cP = *(*int32)(unsafe.Add(a, uint32(G+328)))
	a9 = cP
	goto an
aj:
	m.StepsLeft = b - 1
	aj = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aj
	if aj == 0 {
		ak = ah
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if a8 == 0 {
		ak = ah
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	G = cM
	goto ak
al:
	cN = *(*int32)(unsafe.Add(a, _consts[15]))
	if cN == 0 {
		goto ar
	}
	goto am
ap:
	bb = c + 12
	goto aq
w:
	cU = m.G1
	if cU == 2 {
		goto as
	}
	I = h
	al = H
at:
	c1 = m.G1
	c2 = m.G1
	if c2 == 2 {
		goto au
	}
	bd = 0
av:
	if base.B2i32(c1 == 0)|base.B2i32(bd == 0) != 0 {
		goto aw
	}
	be = I
ax:
	db = m.G1
	if db == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bh = 1
	dl = m.G1
	if dl == bh {
		u = l
		v = h
		w = c
		x = f
		y = H
		z = F
		A = bh
		goto a
	}
	q = bg
	goto x
as:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 8
	cY = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	I = cZ
	al = c0
	goto at
az:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = I
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = al
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	bg = 0
	goto f
au:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bd = c8
	goto av
aw:
	m.StepsLeft = b - 1
	c9 = Fn10654(m, I, al, 2)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto az
	}
	be = c9
	goto ax
ay:
	bg = be
	goto f
y:
	dn = *(*int32)(unsafe.Add(a, _consts[78]))
	r = dn
	goto z
A:
	dp = m.G1
	if dp == 2 {
		goto aA
	}
	J = h
	am = r
aB:
	dw = m.G1
	dx = m.G1
	if dx == 2 {
		goto aC
	}
	bj = 0
aD:
	if base.B2i32(dw == 0)|base.B2i32(bj == 0) != 0 {
		goto aE
	}
	bk = J
aF:
	dG = m.G1
	if dG == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dQ = m.G1
	if dQ == 1 {
		u = l
		v = h
		w = c
		x = f
		y = q
		z = r
		A = 2
		goto a
	}
	B = bm
	goto B
aA:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 8
	dt = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(bi)))
	dv = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	J = du
	am = dv
	goto aB
aH:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = J
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = am
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	bm = 0
	goto g
aC:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bj = dD
	goto aD
aE:
	m.StepsLeft = b - 1
	dE = Fn10654(m, J, am, 2)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aH
	}
	bk = dE
	goto aF
aG:
	bm = bk
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l
	bn = f + 4
	*(*int64)(unsafe.Add(a, uint32(bn))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	an = bn
	goto D
E:
	K = 0
	dT = m.G1
	if dT == 2 {
		goto aI
	}
	ao = q
	L = 3169
	ap = K
	C = 2332
	aq = c
	bo = K
aJ:
	d4 = m.G1
	if d4 == 2 {
		goto aK
	}
	ar = K
aL:
	eb = m.G1
	if eb == 0 {
		goto aM
	}
	N = ao
	at = ap
	D = bo
aN:
	ed = m.G1
	if N != 0 {
		goto aO
	}
	bp = 1
aP:
	au = 0
	ee = m.G1
	if base.B2i32(ee == au)|base.B2i32(ar == au) != 0 {
		goto aQ
	}
	bq = au
aR:
	if bq != 0 {
		goto aS
	}
	av = at
aT:
	eh = m.G1
	if eh == 0 {
		goto aU
	}
	aw = N
	ax = L
aV:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(ar == 1) != 0 {
		goto aW
	}
	bu = C
aX:
	el = m.G1
	if el == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ev = m.G1
	if ev == 1 {
		u = an
		v = B
		w = c
		x = f
		y = q
		z = r
		A = 3
		goto a
	}
	bA = bz
	goto F
aI:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 24
	dX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(s)))
	dZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ao = dY
	L = dZ
	ap = d0
	C = d1
	aq = d2
	bo = d3
	goto aJ
i:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = by
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = D
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 24
	bz = 0
	goto h
aK:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ar = ea
	goto aL
aM:
	ec = m.G0
	j = ec - 32
	m.G0 = j
	as = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ao
	N = base.B2i32(C == as)
	at = as
	D = j
	goto aN
aO:
	bp = ed
	goto aP
aQ:
	bq = bp
	goto aR
aS:
	br = 0
	m.StepsLeft = b - 1
	ef = Fn8062(m, C, aq, br, -1)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		bv = N
		bw = L
		bx = at
		by = br
		goto i
	}
	av = ef
	goto aT
aU:
	bs = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = bs
	aw = D + 8
	ax = bs
	goto aV
aW:
	m.StepsLeft = b - 1
	ej = Fn11053(m, 5030, aw, av, ax)
	a = m.M
	b = m.StepsLeft
	bt = 1
	ek = m.G1
	if ek == bt {
		bv = aw
		bw = ax
		bx = av
		by = bt
		goto i
	}
	bu = ej
	goto aX
aY:
	m.G0 = D + 32
	bz = bu
	goto h
G:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB&2048 != 0 {
		goto aZ
	}
	ay = 0
	ex = m.G0
	az = ex - 16
	m.G0 = az
	bC = *(*int32)(unsafe.Add(a, _consts[14]))
	if bC == ay {
		goto a0
	}
	O = bC
a1:
	if O != 0 {
		goto a2
	}
a3:
	aB = O
j:
	m.StepsLeft = b - 1
	eA = Fn5594(m, aB)
	a = m.M
	b = m.StepsLeft
	bE = eA
a4:
	m.StepsLeft = b - 1
	Fn5719(m, bE, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + 16
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = eC
a5:
	if bF&8192 != 0 {
		goto a6
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aC = eD
a7:
	bG = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	aD = base.B2i32(bG == 2)
	E = aC
	P = bG
	goto H
aZ:
	bF = bB
	goto a5
a8:
	eB = *(*int32)(unsafe.Add(a, uint32(O+328)))
	bE = eB
	goto a4
a0:
	m.StepsLeft = b - 1
	aA = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	if aA == 0 {
		aB = ay
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	if bD == 0 {
		aB = ay
		goto j
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	O = ey
	goto a1
a2:
	ez = *(*int32)(unsafe.Add(a, _consts[15]))
	if ez == 0 {
		goto a8
	}
	goto a3
a6:
	aC = c + 12
	goto a7
I:
	if aD != 0 {
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(E+4)))
	Q = eF
	goto J
K:
	bH = 0
	eH = m.G1
	if eH == 2 {
		goto a9
	}
	R = P
	bJ = bH
ba:
	eO = m.G1
	if eO == 2 {
		goto bb
	}
	bK = bH
bc:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
	T = bJ
be:
	eX = m.G1
	bL = 0
	if base.B2i32(eX == bL)|base.B2i32(bK == bL) != 0 {
		goto bf
	}
	bM = R
bg:
	e0 = m.G1
	if e0 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fa = m.G1
	if fa == 1 {
		u = Q
		v = B
		w = E
		x = P
		y = q
		z = r
		A = 4
		goto a
	}
	aE = bO
	goto L
a9:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 8
	eL = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(bI)))
	eN = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	R = eM
	bJ = eN
	goto ba
bi:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = R
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = T
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 8
	bO = 0
	goto k
bb:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bK = eU
	goto bc
bd:
	eW = m.G0
	S = eW - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = Q
	T = S
	goto be
bf:
	m.StepsLeft = b - 1
	eY = Fn3978(m, 2, T)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto bi
	}
	bM = eY
	goto bg
bh:
	m.G0 = T + 16
	bO = bM
	goto k
M:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aE
	bP = 12
	fc = *(*int32)(unsafe.Add(a, uint32(E+bP)))
	aF = fc
	aG = n + bP
	goto N
O:
	fe = m.G1
	if fe == 2 {
		goto bj
	}
	aH = aF
	aI = 136
	aJ = 1
	aK = aG
bk:
	fn = m.G1
	fo = m.G1
	if fo == 2 {
		goto bl
	}
	bQ = 0
bm:
	if base.B2i32(fn == 0)|base.B2i32(bQ == 0) != 0 {
		goto bn
	}
bo:
	fx = m.G1
	if fx == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fH = m.G1
	if fH == 1 {
		u = aF
		v = aG
		w = E
		x = P
		y = q
		z = r
		A = 5
		goto a
	}
	goto b
bj:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 16
	fi = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(U)))
	fk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aH = fj
	aI = fk
	aJ = fl
	aK = fm
	goto bk
bp:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aH
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aK
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 16
	goto l
bl:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bQ = fu
	goto bm
bn:
	bR = 1
	m.StepsLeft = b - 1
	fv = Fn10879(m, aH, aI, aJ, aK, bR)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == bR {
		goto bp
	}
	goto bo
P:
	m.G0 = n + 16
	m.StepsLeft = b
	return 2
}
func Fn4790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, bM, bN, bO, bP, bQ, h, bR, bS, bT, bU, bV, bW, bX, i, f int32
	var aJ, U, aK, D, V, bY, bZ, b0, b1, b2, b3, b4, j, b5, aL, aM int32
	var W, n, b6, aN, X, b7, b8, b9, ca, cb, Y, cc, cd, ce, d, Z int32
	var aO, cf, cg, ch, ci, cj, ck, cl, aP, cm, cn, aQ, o, co, aR, aS int32
	var cp, cq, g, cr, cs, ct, aa, aT, ab, aU, aV, aW, aX, aY, p, aZ int32
	var a0, a1, a2, cu, cv, cw, cx, cy, cz, ac, cA, cB, cC, a3, cD, c int32
	var cE, a4, ad, cF, ae, a5, af, a6, cG, E, cH, ag, cI, cJ, a7, cK int32
	var a8, cL, a9, cM, e, F, cN, cO, cP, cQ, cR, cS, ba, cT, cU, G int32
	var ah, cV, cW, cX, cY, cZ, c0, c1, c2, bb, c3, c4, bc, c5, c6, c7 int32
	var c8, c9, da, db, bd, dc, dd, de, be, bf, df, q, dg, dh, H, di int32
	var dj, dk, dl, dm, dn, bg, do, dp, I, ai, dq, dr, ds, dt, du, dv int32
	var dw, dx, bh, dy, dz, bi, dA, dB, dC, dD, dE, dF, dG, bj, dH, dI int32
	var dJ, bk, dK, aj, dL, dM, A, dN, dO, dP, dQ, dR, dS, bl, dT, dU int32
	var J, ak, dV, dW, dX, dY, dZ, d0, d1, d2, bm, d3, d4, bn, d5, d6 int32
	var d7, d8, d9, ea, eb, bo, ec, ed, ee, bp, ef, K, eg, bq, al, eh int32
	var L, ei, ej, ek, el, em, r, en, eo, ep, eq, er, es, am, N, an int32
	var B, ao, br, et, eu, ev, ew, ex, ey, ez, ap, eA, eB, k, aq, O int32
	var ar, C, eC, bs, as, eD, bt, bu, eE, eF, at, eG, bv, au, av, eH int32
	var eI, bw, eJ, bx, eK, by, bz, bA, bB, eL, eM, eN, eO, eP, eQ, s int32
	var eR, eS, eT, bC, eU, bD, eV, bE, aw, eW, ax, bF, ay, bG, eX, P int32
	var eY, az, eZ, e0, bH, e1, bI, e2, aA, bJ, e3, aB, aC, aD, e4, e5 int32
	var aE, e6, e7, e8, e9, fa, fb, Q, fc, fd, fe, ff, aF, aG, aH, aI int32
	var fg, fh, fi, fj, fk, fl, fm, fn, bK, bL, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, R, fx, fy, fz, fA, fB, t, u, v, w, x, y, z int32
	var fC, fD, fE, fF, fG, fH, l, fI, fJ, fK int32
	var S int64
	_ = fo
	T = 0
	bM = m.G1
	if bM == 2 {
		goto m
	}
	i = l0
	f = l1
	aJ = l2
	U = l3
	aK = l4
	D = T
	V = T
n:
	bY = m.G1
	if bY == 2 {
		goto o
	}
	j = T
p:
	b5 = m.G1
	if b5 == 0 {
		goto q
	}
	W = aJ
	n = aK
r:
	b6 = m.G1
	aN = 0
	if base.B2i32(b6 == aN)|base.B2i32(j == aN) != 0 {
		goto s
	}
	c = W
t:
	cE = m.G1
	if cE == 0 {
		goto u
	}
	e = U
	F = V
v:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	q = F
x:
	dg = m.G1
	if dg == 0 {
		goto y
	}
	H = D
z:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	aj = H
B:
	dL = m.G1
	if dL == 0 {
		goto C
	}
	A = aj
D:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
	K = f
F:
	eg = m.G1
	if eg == 0 {
		goto G
	}
	al = i
H:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(j == 4) != 0 {
		goto I
	}
	bD = al
J:
	eV = m.G1
	if eV == 0 {
		goto K
	}
	aB = bD
	aC = c
	aD = e
L:
	e4 = m.G1
	if e4 == 0 {
		goto M
	}
	aE = aB
N:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(j == 5) != 0 {
		goto O
	}
b:
	fB = m.G1
	if fB == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 28
	bQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = bR
	f = bX
	aJ = bS
	U = bT
	aK = bU
	D = bV
	V = bW
	goto n
a:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = z
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = y
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 28
	m.StepsLeft = b
	return 0
o:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	j = b4
	goto p
q:
	aL = m.G0
	aM = aL - 16
	m.G0 = aM
	W = aL
	n = aM
	goto r
s:
	X = 0
	b7 = m.G1
	if b7 == 2 {
		goto Q
	}
	d = 4
	Z = X
	aO = X
R:
	cf = m.G1
	if cf == 2 {
		goto S
	}
	aP = X
T:
	cm = m.G1
	if cm == 0 {
		goto U
	}
	o = aO
V:
	co = m.G1
	aR = 0
	if base.B2i32(co == aR)|base.B2i32(aP == aR) != 0 {
		goto W
	}
	g = Z
X:
	cr = m.G1
	if cr == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cD = m.G1
	if cD == 1 {
		t = i
		u = f
		v = W
		w = U
		x = D
		y = V
		z = 0
		goto a
	}
	c = a3
	goto t
Q:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	cd = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	d = cc
	Z = ce
	aO = cd
	goto R
Z:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aS
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = d
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = o
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 12
	a3 = 0
	goto c
S:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aP = cl
	goto T
U:
	cn = m.G0
	aQ = cn - 16
	m.G0 = aQ
	o = aQ
	goto V
W:
	aS = 0
	m.StepsLeft = b - 1
	cp = Fn3976(m, aS, d)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto Z
	}
	g = cp
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cs&32 != 0 {
		goto aa
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aa = ct
ab:
	if d == 0 {
		goto d
	}
	aT = d & 7
	if aT == 0 {
		goto ac
	}
	ab = aa
	aU = aT
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 2
	aV = ab + 4
	aW = aU - 1
	if aW != 0 {
		ab = aV
		aU = aW
		goto ad
	}
	aX = aV
	aY = d & -8
ae:
	if uint32(d) < 8 {
		goto d
	}
	p = aX
	aZ = aY
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 8589934594
	*(*int64)(unsafe.Add(a, uint32(p))) = S
	*(*int64)(unsafe.Add(a, uint32(p+24))) = S
	*(*int64)(unsafe.Add(a, uint32(p+16))) = S
	a0 = 8
	*(*int64)(unsafe.Add(a, uint32(p+a0))) = S
	a1 = aZ - a0
	if a1 != 0 {
		p = p + 32
		aZ = a1
		goto af
	}
d:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a2&8192 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = d
ah:
	m.G0 = o + 16
	a3 = g
	goto c
aa:
	aa = g + 12
	goto ab
ac:
	aX = aa
	aY = d
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(g))) = a2&-4161537 | d<<15
	goto ah
u:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4&2048 != 0 {
		goto ai
	}
	ad = 0
	cF = m.G0
	ae = cF - 16
	m.G0 = ae
	a5 = *(*int32)(unsafe.Add(a, _consts[14]))
	if a5 == ad {
		goto aj
	}
	E = a5
ak:
	if E != 0 {
		goto al
	}
am:
	ag = E
e:
	m.StepsLeft = b - 1
	cI = Fn5594(m, ag)
	a = m.M
	b = m.StepsLeft
	a7 = cI
an:
	m.StepsLeft = b - 1
	Fn5719(m, a7, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + 16
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = cK
ao:
	if a8&8192 != 0 {
		goto ap
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a9 = cL
aq:
	cM = *(*int32)(unsafe.Add(a, _consts[80]))
	e = a9
	F = cM
	goto v
ai:
	a8 = a4
	goto ao
ar:
	cJ = *(*int32)(unsafe.Add(a, uint32(E+328)))
	a7 = cJ
	goto an
aj:
	m.StepsLeft = b - 1
	af = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = af
	if af == 0 {
		ag = ad
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(af+28)))
	if a6 == 0 {
		ag = ad
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	E = cG
	goto ak
al:
	cH = *(*int32)(unsafe.Add(a, _consts[15]))
	if cH == 0 {
		goto ar
	}
	goto am
ap:
	a9 = c + 12
	goto aq
w:
	cO = m.G1
	if cO == 2 {
		goto as
	}
	G = f
	ah = F
at:
	cV = m.G1
	cW = m.G1
	if cW == 2 {
		goto au
	}
	bb = 0
av:
	if base.B2i32(cV == 0)|base.B2i32(bb == 0) != 0 {
		goto aw
	}
	bc = G
ax:
	c5 = m.G1
	if c5 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bf = 1
	df = m.G1
	if df == bf {
		t = i
		u = f
		v = c
		w = e
		x = D
		y = F
		z = bf
		goto a
	}
	q = be
	goto x
as:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(ba)))
	cU = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	G = cT
	ah = cU
	goto at
az:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = G
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ah
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	be = 0
	goto f
au:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	bb = c2
	goto av
aw:
	m.StepsLeft = b - 1
	c3 = Fn10654(m, G, ah, 2)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto az
	}
	bc = c3
	goto ax
ay:
	be = bc
	goto f
y:
	dh = *(*int32)(unsafe.Add(a, _consts[81]))
	H = dh
	goto z
A:
	dj = m.G1
	if dj == 2 {
		goto aA
	}
	I = f
	ai = H
aB:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto aC
	}
	bh = 0
aD:
	if base.B2i32(dq == 0)|base.B2i32(bh == 0) != 0 {
		goto aE
	}
	bi = I
aF:
	dA = m.G1
	if dA == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dK = m.G1
	if dK == 1 {
		t = i
		u = f
		v = c
		w = e
		x = H
		y = q
		z = 2
		goto a
	}
	aj = bk
	goto B
aA:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 8
	dn = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bg)))
	dp = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	I = do
	ai = dp
	goto aB
aH:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = I
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ai
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 8
	bk = 0
	goto g
aC:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bh = dx
	goto aD
aE:
	m.StepsLeft = b - 1
	dy = Fn10654(m, I, ai, 2)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto aH
	}
	bi = dy
	goto aF
aG:
	bk = bi
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	dM = *(*int32)(unsafe.Add(a, _consts[82]))
	A = dM
	goto D
E:
	dO = m.G1
	if dO == 2 {
		goto aI
	}
	J = f
	ak = A
aJ:
	dV = m.G1
	dW = m.G1
	if dW == 2 {
		goto aK
	}
	bm = 0
aL:
	if base.B2i32(dV == 0)|base.B2i32(bm == 0) != 0 {
		goto aM
	}
	bn = J
aN:
	d5 = m.G1
	if d5 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ef = m.G1
	if ef == 1 {
		t = i
		u = f
		v = c
		w = e
		x = A
		y = q
		z = 3
		goto a
	}
	K = bp
	goto F
aI:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 8
	dS = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(bl)))
	dU = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	J = dT
	ak = dU
	goto aJ
aP:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = J
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = ak
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 8
	bp = 0
	goto h
aK:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bm = d2
	goto aL
aM:
	m.StepsLeft = b - 1
	d3 = Fn10654(m, J, ak, 2)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto aP
	}
	bn = d3
	goto aN
aO:
	bp = bn
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = i
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 2
	bq = e + 4
	*(*int32)(unsafe.Add(a, uint32(bq))) = K
	al = bq
	goto H
I:
	L = 0
	ei = m.G1
	if ei == 2 {
		goto aQ
	}
	am = q
	N = 3169
	an = L
	B = 2334
	ao = c
	br = L
aR:
	et = m.G1
	if et == 2 {
		goto aS
	}
	ap = L
aT:
	eA = m.G1
	if eA == 0 {
		goto aU
	}
	O = am
	ar = an
	C = br
aV:
	eC = m.G1
	if O != 0 {
		goto aW
	}
	bs = 1
aX:
	as = 0
	eD = m.G1
	if base.B2i32(eD == as)|base.B2i32(ap == as) != 0 {
		goto aY
	}
	bt = as
aZ:
	if bt != 0 {
		goto a0
	}
	at = ar
a1:
	eG = m.G1
	if eG == 0 {
		goto a2
	}
	au = O
	av = N
a3:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(ap == 1) != 0 {
		goto a4
	}
	bx = B
a5:
	eK = m.G1
	if eK == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eU = m.G1
	if eU == 1 {
		t = al
		u = K
		v = c
		w = e
		x = A
		y = q
		z = 4
		goto a
	}
	bD = bC
	goto J
aQ:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 24
	em = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(r)))
	eo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	er = *(*int32)(unsafe.Add(a, uint32(r)+16))
	es = *(*int32)(unsafe.Add(a, uint32(r)+20))
	am = en
	N = eo
	an = ep
	B = eq
	ao = er
	br = es
	goto aR
j:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bB
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = by
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = C
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 24
	bC = 0
	goto i
aS:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	ap = ez
	goto aT
aU:
	eB = m.G0
	k = eB - 32
	m.G0 = k
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = am
	O = base.B2i32(B == aq)
	ar = aq
	C = k
	goto aV
aW:
	bs = eC
	goto aX
aY:
	bt = bs
	goto aZ
a0:
	bu = 0
	m.StepsLeft = b - 1
	eE = Fn8062(m, B, ao, bu, -1)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		by = O
		bz = N
		bA = ar
		bB = bu
		goto j
	}
	at = eE
	goto a1
a2:
	bv = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bv
	au = C + 8
	av = bv
	goto a3
a4:
	m.StepsLeft = b - 1
	eI = Fn11053(m, 5030, au, at, av)
	a = m.M
	b = m.StepsLeft
	bw = 1
	eJ = m.G1
	if eJ == bw {
		by = au
		bz = av
		bA = at
		bB = bw
		goto j
	}
	bx = eI
	goto a5
a6:
	m.G0 = C + 32
	bC = bx
	goto i
K:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&2048 != 0 {
		goto a7
	}
	aw = 0
	eW = m.G0
	ax = eW - 16
	m.G0 = ax
	bF = *(*int32)(unsafe.Add(a, _consts[14]))
	if bF == aw {
		goto a8
	}
	P = bF
a9:
	if P != 0 {
		goto ba
	}
bb:
	az = P
k:
	m.StepsLeft = b - 1
	eZ = Fn5594(m, az)
	a = m.M
	b = m.StepsLeft
	bH = eZ
bc:
	m.StepsLeft = b - 1
	Fn5719(m, bH, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + 16
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = e1
bd:
	if bI&8192 != 0 {
		goto be
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aA = e2
bf:
	bJ = aA + 8
	e3 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aB = base.B2i32(e3 == 2)
	aC = aA
	aD = bJ
	goto L
a7:
	bI = bE
	goto bd
bg:
	e0 = *(*int32)(unsafe.Add(a, uint32(P+328)))
	bH = e0
	goto bc
a8:
	m.StepsLeft = b - 1
	ay = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ay
	if ay == 0 {
		az = aw
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if bG == 0 {
		az = aw
		goto k
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bG+12)))
	P = eX
	goto a9
ba:
	eY = *(*int32)(unsafe.Add(a, _consts[15]))
	if eY == 0 {
		goto bg
	}
	goto bb
be:
	aA = c + 12
	goto bf
M:
	if aB != 0 {
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aE = e5
	goto N
O:
	e7 = m.G1
	if e7 == 2 {
		goto bh
	}
	aF = aE
	aG = 136
	aH = 1
	aI = aD
bi:
	fg = m.G1
	fh = m.G1
	if fh == 2 {
		goto bj
	}
	bK = 0
bk:
	if base.B2i32(fg == 0)|base.B2i32(bK == 0) != 0 {
		goto bl
	}
bm:
	fq = m.G1
	if fq == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fA = m.G1
	if fA == 1 {
		t = aE
		u = K
		v = aC
		w = aD
		x = A
		y = q
		z = 5
		goto a
	}
	goto b
bh:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 16
	fb = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(Q)))
	fd = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aF = fc
	aG = fd
	aH = fe
	aI = ff
	goto bi
bn:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aF
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aI
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 16
	goto l
bj:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bK = fn
	goto bk
bl:
	bL = 1
	m.StepsLeft = b - 1
	fo = Fn10879(m, aF, aG, aH, aI, bL)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == bL {
		goto bn
	}
	goto bm
P:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	m.G0 = n + 16
	m.StepsLeft = b
	return 2
}
func Fn5136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bx, by, bz, bA, bB, o, bC, bD, bE, bF, bG, bH, d, c, r int32
	var aF, aG, W, bI, bJ, bK, bL, bM, bN, bO, h, bP, bQ, aH, e, y int32
	var bR, X, aI, bS, aJ, Y, aK, bT, bU, s, Z, bV, aL, aa, bW, bX int32
	var bY, bZ, b0, aM, b1, b2, p, aN, b3, b4, b5, b6, b7, b8, b9, ab int32
	var ca, aO, z, aP, cb, A, cc, aQ, cd, ce, ac, cf, t, aR, cg, ch int32
	var ad, ci, cj, aS, ck, aT, cl, aU, aV, aW, cm, cn, co, cp, cq, cr int32
	var aX, cs, ct, cu, ae, cv, B, cw, af, aY, u, cx, aZ, C, cy, cz int32
	var cA, cB, cC, cD, a0, cE, cF, D, ag, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, a1, a2, cO, cP, a3, cQ, cR, cS, cT, cU, cV, cW, a4, cX, cY int32
	var cZ, a5, a6, c0, ah, c1, v, ai, E, c2, aj, a7, ak, g, f, c3 int32
	var c4, c5, c6, c7, c8, a8, c9, da, F, al, db, dc, dd, de, df, dg int32
	var dh, di, a9, ba, dj, dk, bb, dl, dm, dn, do, dp, dq, dr, bc, ds int32
	var dt, du, bd, dv, be, dw, dx, dy, dz, G, dA, dB, dC, bf, dD, bg int32
	var w, H, dE, dF, I, dG, dH, dI, dJ, dK, dL, am, dM, dN, dO, J int32
	var an, K, dP, dQ, dR, dS, dT, dU, dV, ao, dW, bh, dX, dY, dZ, bi int32
	var d0, d1, bj, d2, d3, d4, d5, d6, d7, ap, d8, d9, ea, bk, eb, bl int32
	var bm, aq, ec, ar, ed, L, N, ee, ef, eg, eh, ei, ej, as, ek, el int32
	var em, O, at, P, en, eo, ep, eq, er, es, et, au, eu, bn, ev, ew int32
	var ex, bo, ey, ez, bp, eA, eB, eC, eD, eE, eF, av, eG, eH, eI, bq int32
	var eJ, br, Q, R, S, T, eK, U, aw, ax, ay, eL, bs, eM, eN, eO int32
	var eP, eQ, az, eR, eS, eT, V, aA, aB, eU, eV, eW, eX, eY, eZ, e0 int32
	var aC, e1, bt, e2, e3, aD, e4, bu, e5, e6, bv, bw, e7, e8, e9, fa int32
	var fb, fc, aE, fd, fe, ff, fg, fh, i, j, k, l, n, fi, fj, fk int32
	var fl, fm, fn, q, fo, fp, fq int32
	_, _ = dZ, ex
	x = 0
	bx = m.G1
	if bx == 2 {
		goto n
	}
	d = l0
	c = l1
	r = l2
	aF = x
	aG = x
	W = x
o:
	bI = m.G1
	if bI == 2 {
		goto p
	}
	h = x
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	e = aF
	y = aG
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
	s = y
	Z = W
u:
	bV = m.G1
	aL = 0
	if base.B2i32(bV == aL)|base.B2i32(h == aL) != 0 {
		goto v
	}
	B = Z
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	aY = s
	u = B
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	C = aY
A:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	ah = d
C:
	c1 = m.G1
	if c1 == 0 {
		Q = ah
		R = c
		S = C
		T = u
		goto b
	}
	v = ah
	ai = C
	E = u
d:
	c2 = m.G1
	if c2 == 0 {
		goto D
	}
	a7 = ai
E:
	ak = v
	g = a7
	f = E
F:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	be = ak
H:
	dw = m.G1
	if dw == 0 {
		goto I
	}
	G = be
J:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	bf = G
L:
	dD = m.G1
	if dD == 0 {
		goto M
	}
	w = bf
	H = c
N:
	dE = m.G1
	if dE == 0 {
		goto O
	}
	I = H
P:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	bl = w
R:
	bm = bl
	aq = I
S:
	ec = m.G1
	if ec == 0 {
		goto T
	}
	L = bm
	N = aq
U:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
	br = L
W:
	Q = br
	R = N
	S = g
	T = f
b:
	eK = m.G1
	if eK == 0 {
		goto X
	}
	U = Q
	aw = R
	ax = S
	ay = T
e:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
Z:
	fh = m.G1
	if fh == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 24
	bB = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	bD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = bC
	c = bH
	r = bD
	aF = bE
	aG = bF
	W = bG
	goto o
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = n
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	m.StepsLeft = b
	return 0
p:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	h = bO
	goto q
r:
	bQ = m.G0
	aH = bQ - 16
	m.G0 = aH
	e = aH
	y = base.B2i32(d <= 0)
	goto s
t:
	if y != 0 {
		aY = y
		u = W
		goto y
	}
	X = 2
	aI = *(*int32)(unsafe.Add(a, uint32(d<<(uint(X)%32)+c-4)))
	bS = m.G0
	aJ = 16
	Y = bS - aJ
	m.G0 = Y
	m.StepsLeft = b - 1
	aK = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aK
	bT = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	m.StepsLeft = b - 1
	bU = Fn10792(m, bT)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + aJ
	if bU == 0 {
		v = d
		ai = aI
		E = X
		goto d
	}
	s = aI
	Z = X
	goto u
v:
	aa = 0
	bW = m.G1
	if bW == 2 {
		goto ab
	}
	p = s
	aN = aa
ac:
	b3 = m.G1
	if b3 == 2 {
		goto ad
	}
	ab = aa
ae:
	ca = m.G1
	if ca == 0 {
		goto af
	}
	z = aN
	aP = aa
ag:
	cb = m.G1
	if cb == 0 {
		goto ah
	}
	A = z
ai:
	cc = m.G1
	aQ = 0
	if base.B2i32(cc == aQ)|base.B2i32(ab == aQ) != 0 {
		goto aj
	}
	ac = p
ak:
	cf = m.G1
	if cf == 0 {
		goto al
	}
	t = ac
	aR = A
am:
	cg = m.G1
	if cg == 0 {
		goto an
	}
	ad = aR
ao:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(ab == 1) != 0 {
		goto ap
	}
	aT = t
aq:
	cl = m.G1
	if cl == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cv = m.G1
	if cv == 1 {
		i = d
		j = c
		k = s
		l = Z
		n = 0
		goto a
	}
	B = ae
	goto w
ab:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	p = b1
	aN = b2
	goto ac
f:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aW
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 8
	ae = 0
	goto c
ad:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ab = b9
	goto ae
af:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	z = aO
	aP = aO & 32768
	goto ag
ah:
	if aP != 0 {
		t = p
		aR = z
		goto am
	}
	A = int32(uint32(z)>>16) & 15
	goto ai
aj:
	m.StepsLeft = b - 1
	cd = Fn5968(m, p, A)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aU = p
		aV = A
		aW = 0
		goto f
	}
	ac = cd
	goto ak
al:
	ae = ac
	goto c
an:
	ch = *(*int32)(unsafe.Add(a, uint32(t+28)))
	ad = ch
	goto ao
ap:
	m.StepsLeft = b - 1
	cj = Fn5968(m, t, ad)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ck = m.G1
	if ck == aS {
		aU = t
		aV = ad
		aW = aS
		goto f
	}
	aT = cj
	goto aq
ar:
	ae = aT
	goto c
x:
	af = d - 1
	if af != 0 {
		v = af
		ai = s
		E = B
		goto d
	}
	ak = af
	g = 0
	f = B
	goto F
z:
	aZ = base.B2i32(d < 0)
	if d < 0 {
		U = d
		aw = c
		ax = aZ
		ay = u
		goto e
	}
	C = aZ
	goto A
B:
	cz = m.G1
	if cz == 2 {
		goto as
	}
	D = d
	ag = c
at:
	cG = m.G1
	cH = m.G1
	if cH == 2 {
		goto au
	}
	a1 = 0
av:
	if base.B2i32(cG == 0)|base.B2i32(a1 == 0) != 0 {
		goto aw
	}
	a3 = D
ax:
	cQ = m.G1
	if cQ == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = 1
	c0 = m.G1
	if c0 == a6 {
		i = d
		j = c
		k = C
		l = u
		n = a6
		goto a
	}
	ah = a5
	goto C
as:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(a0)))
	cF = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	D = cE
	ag = cF
	goto at
az:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a2
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = D
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ag
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 8
	a5 = 0
	goto g
au:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	a1 = cN
	goto av
aw:
	a2 = 0
	m.StepsLeft = b - 1
	cO = Fn10948(m, D, ag, a2)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto az
	}
	a3 = cO
	goto ax
ay:
	a5 = a3
	goto g
D:
	aj = 1
	if v != aj {
		U = v
		aw = c
		ax = aj
		ay = E
		goto e
	}
	a7 = aj
	goto E
G:
	c4 = m.G1
	if c4 == 2 {
		goto aA
	}
	F = g
	al = c
aB:
	db = m.G1
	dc = m.G1
	if dc == 2 {
		goto aC
	}
	a9 = 0
aD:
	if base.B2i32(db == 0)|base.B2i32(a9 == 0) != 0 {
		goto aE
	}
	bb = F
aF:
	dl = m.G1
	if dl == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dv = m.G1
	if dv == 1 {
		i = ak
		j = c
		k = g
		l = f
		n = 2
		goto a
	}
	be = bd
	goto H
aA:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 8
	c8 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	da = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	F = c9
	al = da
	goto aB
aH:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = ba
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = F
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = al
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 8
	bd = 0
	goto h
aC:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a9 = di
	goto aD
aE:
	ba = 0
	m.StepsLeft = b - 1
	dj = Fn10948(m, F, al, ba)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aH
	}
	bb = dj
	goto aF
aG:
	bd = bb
	goto h
I:
	dx = base.B2i32(f == 2)
	if f == 2 {
		Q = dx
		R = c
		S = g
		T = f
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dy
	dz = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dz
	G = e + 8
	goto J
K:
	m.StepsLeft = b - 1
	dB = Fn4464(m, f, G, 0, 2, e)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		i = G
		j = c
		k = g
		l = f
		n = 3
		goto a
	}
	bf = dB
	goto L
M:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	w = bg
	H = base.B2i32(bg == 10)
	goto N
O:
	if H != 0 {
		bm = w
		aq = H
		goto S
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = dF
	goto P
Q:
	dH = m.G1
	if dH == 2 {
		goto aI
	}
	J = r
	an = I
	K = w
aJ:
	dP = m.G1
	if dP == 2 {
		goto aK
	}
	ao = 0
aL:
	dW = m.G1
	bh = 0
	if base.B2i32(dW == bh)|base.B2i32(ao == bh) != 0 {
		goto aM
	}
aN:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(ao == 1) != 0 {
		goto aO
	}
aP:
	d1 = m.G1
	if d1 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eb = m.G1
	if eb == 1 {
		i = w
		j = I
		k = g
		l = f
		n = 4
		goto a
	}
	bl = bk
	goto R
aI:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 12
	dL = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(am)))
	dN = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(am)+8))
	J = dM
	an = dN
	K = dO
	goto aJ
j:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bj
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = J
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = K
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	bk = 0
	goto i
aK:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ao = dV
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn10670(m, J)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bj = 0
		goto j
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	dZ = Fn10674(m, J, an, K)
	a = m.M
	b = m.StepsLeft
	bi = 1
	d0 = m.G1
	if d0 == bi {
		bj = bi
		goto j
	}
	goto aP
aQ:
	bk = K
	goto i
T:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar == 10 {
		Q = ar
		R = aq
		S = g
		T = f
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = ar
	N = ed
	goto U
V:
	ef = m.G1
	if ef == 2 {
		goto aR
	}
	O = r
	at = N
	P = L
aS:
	en = m.G1
	if en == 2 {
		goto aT
	}
	au = 0
aU:
	eu = m.G1
	bn = 0
	if base.B2i32(eu == bn)|base.B2i32(au == bn) != 0 {
		goto aV
	}
aW:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(au == 1) != 0 {
		goto aX
	}
aY:
	ez = m.G1
	if ez == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eJ = m.G1
	if eJ == 1 {
		i = L
		j = N
		k = g
		l = f
		n = 5
		goto a
	}
	br = bq
	goto W
aR:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 12
	ej = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(as)))
	el = *(*int32)(unsafe.Add(a, uint32(as)+4))
	em = *(*int32)(unsafe.Add(a, uint32(as)+8))
	O = ek
	at = el
	P = em
	goto aS
l:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bp
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = P
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 12
	bq = 0
	goto k
aT:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	au = et
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn10670(m, O)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		bp = 0
		goto l
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	ex = Fn10674(m, O, at, P)
	a = m.M
	b = m.StepsLeft
	bo = 1
	ey = m.G1
	if ey == bo {
		bp = bo
		goto l
	}
	goto aY
aZ:
	bq = P
	goto k
X:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
Y:
	bs = 0
	eM = m.G1
	if eM == 2 {
		goto a0
	}
	V = U
	aA = bs
	aB = 1
a1:
	eU = m.G1
	if eU == 2 {
		goto a2
	}
	aC = bs
a3:
	e1 = m.G1
	bt = 0
	if base.B2i32(e1 == bt)|base.B2i32(aC == bt) != 0 {
		goto a4
	}
	aD = V
a5:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(aC == 1) != 0 {
		goto a6
	}
a7:
	e6 = m.G1
	if e6 == 0 {
		goto a8
	}
a9:
	fg = m.G1
	if fg == 1 {
		i = U
		j = aw
		k = ax
		l = ay
		n = 6
		goto a
	}
	goto Z
a0:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 12
	eQ = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(az)))
	eS = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(az)+8))
	V = eR
	aA = eS
	aB = eT
	goto a1
m:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bw
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bv
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aB
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 12
	goto a9
a2:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aC = e0
	goto a3
a4:
	m.StepsLeft = b - 1
	e2 = Fn10812(m, V, aA, aB)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		bv = V
		bw = 0
		goto m
	}
	aD = e2
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn5222(m, aD)
	a = m.M
	b = m.StepsLeft
	bu = 1
	e5 = m.G1
	if e5 == bu {
		bv = aD
		bw = bu
		goto m
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bx, by, bz, bA, bB, o, bC, bD, bE, bF, bG, bH, d, c, r int32
	var aF, aG, W, bI, bJ, bK, bL, bM, bN, bO, h, bP, bQ, aH, e, y int32
	var bR, X, aI, bS, aJ, Y, aK, bT, bU, s, Z, bV, aL, aa, bW, bX int32
	var bY, bZ, b0, aM, b1, b2, p, aN, b3, b4, b5, b6, b7, b8, b9, ab int32
	var ca, aO, z, aP, cb, A, cc, aQ, cd, ce, ac, cf, t, aR, cg, ch int32
	var ad, ci, cj, aS, ck, aT, cl, aU, aV, aW, cm, cn, co, cp, cq, cr int32
	var aX, cs, ct, cu, ae, cv, B, cw, af, aY, u, cx, aZ, C, cy, cz int32
	var cA, cB, cC, cD, a0, cE, cF, D, ag, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, a1, a2, cO, cP, a3, cQ, cR, cS, cT, cU, cV, cW, a4, cX, cY int32
	var cZ, a5, a6, c0, ah, c1, v, ai, E, c2, aj, a7, ak, g, f, c3 int32
	var c4, c5, c6, c7, c8, a8, c9, da, F, al, db, dc, dd, de, df, dg int32
	var dh, di, a9, ba, dj, dk, bb, dl, dm, dn, do, dp, dq, dr, bc, ds int32
	var dt, du, bd, dv, be, dw, dx, dy, dz, G, dA, dB, dC, bf, dD, bg int32
	var w, H, dE, dF, I, dG, dH, dI, dJ, dK, dL, am, dM, dN, dO, J int32
	var an, K, dP, dQ, dR, dS, dT, dU, dV, ao, dW, bh, dX, dY, dZ, bi int32
	var d0, d1, bj, d2, d3, d4, d5, d6, d7, ap, d8, d9, ea, bk, eb, bl int32
	var bm, aq, ec, ar, ed, L, N, ee, ef, eg, eh, ei, ej, as, ek, el int32
	var em, O, at, P, en, eo, ep, eq, er, es, et, au, eu, bn, ev, ew int32
	var ex, bo, ey, ez, bp, eA, eB, eC, eD, eE, eF, av, eG, eH, eI, bq int32
	var eJ, br, Q, R, S, T, eK, U, aw, ax, ay, eL, bs, eM, eN, eO int32
	var eP, eQ, az, eR, eS, eT, V, aA, aB, eU, eV, eW, eX, eY, eZ, e0 int32
	var aC, e1, bt, e2, e3, aD, e4, bu, e5, e6, bv, bw, e7, e8, e9, fa int32
	var fb, fc, aE, fd, fe, ff, fg, fh, i, j, k, l, n, fi, fj, fk int32
	var fl, fm, fn, q, fo, fp, fq int32
	_, _ = dZ, ex
	x = 0
	bx = m.G1
	if bx == 2 {
		goto n
	}
	d = l0
	c = l1
	r = l2
	aF = x
	aG = x
	W = x
o:
	bI = m.G1
	if bI == 2 {
		goto p
	}
	h = x
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	e = aF
	y = aG
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
	s = y
	Z = W
u:
	bV = m.G1
	aL = 0
	if base.B2i32(bV == aL)|base.B2i32(h == aL) != 0 {
		goto v
	}
	B = Z
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	aY = s
	u = B
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	C = aY
A:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	ah = d
C:
	c1 = m.G1
	if c1 == 0 {
		Q = ah
		R = c
		S = C
		T = u
		goto b
	}
	v = ah
	ai = C
	E = u
d:
	c2 = m.G1
	if c2 == 0 {
		goto D
	}
	a7 = ai
E:
	ak = v
	g = a7
	f = E
F:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	be = ak
H:
	dw = m.G1
	if dw == 0 {
		goto I
	}
	G = be
J:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	bf = G
L:
	dD = m.G1
	if dD == 0 {
		goto M
	}
	w = bf
	H = c
N:
	dE = m.G1
	if dE == 0 {
		goto O
	}
	I = H
P:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	bl = w
R:
	bm = bl
	aq = I
S:
	ec = m.G1
	if ec == 0 {
		goto T
	}
	L = bm
	N = aq
U:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
	br = L
W:
	Q = br
	R = N
	S = g
	T = f
b:
	eK = m.G1
	if eK == 0 {
		goto X
	}
	U = Q
	aw = R
	ax = S
	ay = T
e:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
Z:
	fh = m.G1
	if fh == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 24
	bB = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	bD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = bC
	c = bH
	r = bD
	aF = bE
	aG = bF
	W = bG
	goto o
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = n
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	m.StepsLeft = b
	return 0
p:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	h = bO
	goto q
r:
	bQ = m.G0
	aH = bQ - 16
	m.G0 = aH
	e = aH
	y = base.B2i32(d <= 0)
	goto s
t:
	if y != 0 {
		aY = y
		u = W
		goto y
	}
	X = 2
	aI = *(*int32)(unsafe.Add(a, uint32(d<<(uint(X)%32)+c-4)))
	bS = m.G0
	aJ = 16
	Y = bS - aJ
	m.G0 = Y
	m.StepsLeft = b - 1
	aK = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aK
	bT = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	m.StepsLeft = b - 1
	bU = Fn10792(m, bT)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + aJ
	if bU == 0 {
		v = d
		ai = aI
		E = X
		goto d
	}
	s = aI
	Z = X
	goto u
v:
	aa = 0
	bW = m.G1
	if bW == 2 {
		goto ab
	}
	p = s
	aN = aa
ac:
	b3 = m.G1
	if b3 == 2 {
		goto ad
	}
	ab = aa
ae:
	ca = m.G1
	if ca == 0 {
		goto af
	}
	z = aN
	aP = aa
ag:
	cb = m.G1
	if cb == 0 {
		goto ah
	}
	A = z
ai:
	cc = m.G1
	aQ = 0
	if base.B2i32(cc == aQ)|base.B2i32(ab == aQ) != 0 {
		goto aj
	}
	ac = p
ak:
	cf = m.G1
	if cf == 0 {
		goto al
	}
	t = ac
	aR = A
am:
	cg = m.G1
	if cg == 0 {
		goto an
	}
	ad = aR
ao:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(ab == 1) != 0 {
		goto ap
	}
	aT = t
aq:
	cl = m.G1
	if cl == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cv = m.G1
	if cv == 1 {
		i = d
		j = c
		k = s
		l = Z
		n = 0
		goto a
	}
	B = ae
	goto w
ab:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	p = b1
	aN = b2
	goto ac
f:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aW
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 8
	ae = 0
	goto c
ad:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ab = b9
	goto ae
af:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	z = aO
	aP = aO & 32768
	goto ag
ah:
	if aP != 0 {
		t = p
		aR = z
		goto am
	}
	A = int32(uint32(z)>>16) & 15
	goto ai
aj:
	m.StepsLeft = b - 1
	cd = Fn5968(m, p, A)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aU = p
		aV = A
		aW = 0
		goto f
	}
	ac = cd
	goto ak
al:
	ae = ac
	goto c
an:
	ch = *(*int32)(unsafe.Add(a, uint32(t+28)))
	ad = ch
	goto ao
ap:
	m.StepsLeft = b - 1
	cj = Fn5968(m, t, ad)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ck = m.G1
	if ck == aS {
		aU = t
		aV = ad
		aW = aS
		goto f
	}
	aT = cj
	goto aq
ar:
	ae = aT
	goto c
x:
	af = d - 1
	if af != 0 {
		v = af
		ai = s
		E = B
		goto d
	}
	ak = af
	g = 0
	f = B
	goto F
z:
	aZ = base.B2i32(d < 0)
	if d < 0 {
		U = d
		aw = c
		ax = aZ
		ay = u
		goto e
	}
	C = aZ
	goto A
B:
	cz = m.G1
	if cz == 2 {
		goto as
	}
	D = d
	ag = c
at:
	cG = m.G1
	cH = m.G1
	if cH == 2 {
		goto au
	}
	a1 = 0
av:
	if base.B2i32(cG == 0)|base.B2i32(a1 == 0) != 0 {
		goto aw
	}
	a3 = D
ax:
	cQ = m.G1
	if cQ == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = 1
	c0 = m.G1
	if c0 == a6 {
		i = d
		j = c
		k = C
		l = u
		n = a6
		goto a
	}
	ah = a5
	goto C
as:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(a0)))
	cF = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	D = cE
	ag = cF
	goto at
az:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a2
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = D
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ag
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 8
	a5 = 0
	goto g
au:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	a1 = cN
	goto av
aw:
	a2 = 0
	m.StepsLeft = b - 1
	cO = Fn10948(m, D, ag, a2)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto az
	}
	a3 = cO
	goto ax
ay:
	a5 = a3
	goto g
D:
	aj = 1
	if v != aj {
		U = v
		aw = c
		ax = aj
		ay = E
		goto e
	}
	a7 = aj
	goto E
G:
	c4 = m.G1
	if c4 == 2 {
		goto aA
	}
	F = g
	al = c
aB:
	db = m.G1
	dc = m.G1
	if dc == 2 {
		goto aC
	}
	a9 = 0
aD:
	if base.B2i32(db == 0)|base.B2i32(a9 == 0) != 0 {
		goto aE
	}
	bb = F
aF:
	dl = m.G1
	if dl == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dv = m.G1
	if dv == 1 {
		i = ak
		j = c
		k = g
		l = f
		n = 2
		goto a
	}
	be = bd
	goto H
aA:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 8
	c8 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	da = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	F = c9
	al = da
	goto aB
aH:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = ba
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = F
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = al
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 8
	bd = 0
	goto h
aC:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a9 = di
	goto aD
aE:
	ba = 0
	m.StepsLeft = b - 1
	dj = Fn10948(m, F, al, ba)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aH
	}
	bb = dj
	goto aF
aG:
	bd = bb
	goto h
I:
	dx = base.B2i32(f == 2)
	if f == 2 {
		Q = dx
		R = c
		S = g
		T = f
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dy
	dz = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dz
	G = e + 8
	goto J
K:
	m.StepsLeft = b - 1
	dB = Fn4464(m, f, G, 0, 2, e)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		i = G
		j = c
		k = g
		l = f
		n = 3
		goto a
	}
	bf = dB
	goto L
M:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	w = bg
	H = base.B2i32(bg == 10)
	goto N
O:
	if H != 0 {
		bm = w
		aq = H
		goto S
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = dF
	goto P
Q:
	dH = m.G1
	if dH == 2 {
		goto aI
	}
	J = r
	an = I
	K = w
aJ:
	dP = m.G1
	if dP == 2 {
		goto aK
	}
	ao = 0
aL:
	dW = m.G1
	bh = 0
	if base.B2i32(dW == bh)|base.B2i32(ao == bh) != 0 {
		goto aM
	}
aN:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(ao == 1) != 0 {
		goto aO
	}
aP:
	d1 = m.G1
	if d1 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eb = m.G1
	if eb == 1 {
		i = w
		j = I
		k = g
		l = f
		n = 4
		goto a
	}
	bl = bk
	goto R
aI:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 12
	dL = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(am)))
	dN = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(am)+8))
	J = dM
	an = dN
	K = dO
	goto aJ
j:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bj
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = J
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = K
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	bk = 0
	goto i
aK:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ao = dV
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn10670(m, J)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bj = 0
		goto j
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	dZ = Fn10674(m, J, an, K)
	a = m.M
	b = m.StepsLeft
	bi = 1
	d0 = m.G1
	if d0 == bi {
		bj = bi
		goto j
	}
	goto aP
aQ:
	bk = K
	goto i
T:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar == 10 {
		Q = ar
		R = aq
		S = g
		T = f
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = ar
	N = ed
	goto U
V:
	ef = m.G1
	if ef == 2 {
		goto aR
	}
	O = r
	at = N
	P = L
aS:
	en = m.G1
	if en == 2 {
		goto aT
	}
	au = 0
aU:
	eu = m.G1
	bn = 0
	if base.B2i32(eu == bn)|base.B2i32(au == bn) != 0 {
		goto aV
	}
aW:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(au == 1) != 0 {
		goto aX
	}
aY:
	ez = m.G1
	if ez == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eJ = m.G1
	if eJ == 1 {
		i = L
		j = N
		k = g
		l = f
		n = 5
		goto a
	}
	br = bq
	goto W
aR:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 12
	ej = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(as)))
	el = *(*int32)(unsafe.Add(a, uint32(as)+4))
	em = *(*int32)(unsafe.Add(a, uint32(as)+8))
	O = ek
	at = el
	P = em
	goto aS
l:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bp
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = P
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 12
	bq = 0
	goto k
aT:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	au = et
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn10670(m, O)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		bp = 0
		goto l
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	ex = Fn10674(m, O, at, P)
	a = m.M
	b = m.StepsLeft
	bo = 1
	ey = m.G1
	if ey == bo {
		bp = bo
		goto l
	}
	goto aY
aZ:
	bq = P
	goto k
X:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
Y:
	bs = 0
	eM = m.G1
	if eM == 2 {
		goto a0
	}
	V = U
	aA = bs
	aB = 1
a1:
	eU = m.G1
	if eU == 2 {
		goto a2
	}
	aC = bs
a3:
	e1 = m.G1
	bt = 0
	if base.B2i32(e1 == bt)|base.B2i32(aC == bt) != 0 {
		goto a4
	}
	aD = V
a5:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(aC == 1) != 0 {
		goto a6
	}
a7:
	e6 = m.G1
	if e6 == 0 {
		goto a8
	}
a9:
	fg = m.G1
	if fg == 1 {
		i = U
		j = aw
		k = ax
		l = ay
		n = 6
		goto a
	}
	goto Z
a0:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 12
	eQ = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(az)))
	eS = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(az)+8))
	V = eR
	aA = eS
	aB = eT
	goto a1
m:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bw
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bv
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aB
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 12
	goto a9
a2:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aC = e0
	goto a3
a4:
	m.StepsLeft = b - 1
	e2 = Fn10812(m, V, aA, aB)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		bv = V
		bw = 0
		goto m
	}
	aD = e2
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn5222(m, aD)
	a = m.M
	b = m.StepsLeft
	bu = 1
	e5 = m.G1
	if e5 == bu {
		bv = aD
		bw = bu
		goto m
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aI, aJ, aK, aL, aM, e, aN, aO, aP, aQ, aR, aS, aT, W, X int32
	var F, Y, Z, aa, ab, aU, aV, aW, aX, aY, aZ, a0, s, a1, ac, ad int32
	var ae, l, af, c, ag, ah, g, a2, ai, n, aj, ak, h, t, G, a3 int32
	var al, a4, o, u, a5, am, a6, a7, an, a8, a9, H, ba, I, ao, ap int32
	var J, i, bb, K, bc, bd, be, bf, bg, aq, bh, bi, ar, as, bj, bk int32
	var bl, bm, bn, bo, bp, at, bq, br, au, bs, v, w, bt, bu, av, x int32
	var bv, aw, bw, bx, ax, L, by, bz, bA, bB, bC, bD, bE, ay, bF, bG int32
	var bH, az, aA, bI, d, bJ, bK, bL, bM, aB, j, y, bN, z, bO, bP int32
	var A, p, q, bQ, bR, bS, B, bT, aC, bU, aD, aE, r, C, D, E int32
	var aF, bV, aG, N, O, P, Q, bW, aH, bX, bY, R, S, T, U, V int32
	var bZ, b0, b1, b2, b3, b4, f, b5, b6, b7 int32
	k = 0
	aI = m.G1
	if aI == 2 {
		goto j
	}
	W = l0
	X = l1
	F = l2
	Y = k
	Z = k
	aa = k
	ab = k
k:
	aU = m.G1
	if aU == 2 {
		goto l
	}
	s = k
m:
	a1 = m.G1
	if a1 == 0 {
		goto n
	}
	ae = W
	l = ab
o:
	af = ae
	c = X
	ag = Y
	ah = Z
	g = aa
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	h = af
	t = ag
	G = ah
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	o = t
	u = G
t:
	a5 = m.G1
	am = 0
	if base.B2i32(a5 == am)|base.B2i32(s == am) != 0 {
		goto u
	}
	an = h
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	H = an
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	J = H
	i = u
z:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(s == 1) != 0 {
		goto A
	}
	d = o
B:
	bJ = m.G1
	if bJ == 0 {
		goto C
	}
	j = J
	y = g
D:
	bN = m.G1
	if bN == 0 {
		goto E
	}
	A = d
	p = i
	q = y
F:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(s == 2) != 0 {
		goto G
	}
	B = A
H:
	bT = m.G1
	if bT == 0 {
		goto I
	}
	aD = j
	aE = B
J:
	r = aD
	C = aE
	D = p
	E = q
c:
	if r != 0 {
		goto K
	}
	aF = c + 16
L:
	bV = m.G1
	if bV != 0 {
		goto M
	}
	aG = aF
N:
	N = C
	O = D
	P = E
	Q = aG
e:
	bW = m.G1
	if bW == 0 {
		goto O
	}
a:
	bY = m.G1
	if bY == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = aN
	X = aT
	F = aO
	Y = aP
	Z = aQ
	aa = aR
	ab = aS
	goto k
d:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = V
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 28
	m.StepsLeft = b
	return 0
l:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	s = a0
	goto m
n:
	ac = m.G0
	ad = ac - 16
	m.G0 = ad
	ae = ac
	l = ad
	goto o
q:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	n = c + 4
b:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	h = aj
	t = ak
	G = base.B2i32(ak&31 != 3)
	goto r
f:
	switch c {
	case 0:
		n = 28506500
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
	ai = 28507996
T:
	n = ai
	goto b
R:
	n = 28506496
	goto b
Q:
	n = 28506492
	goto b
S:
	ai = 28506428
	goto T
s:
	if G != 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	al = h & 3
	if al != 0 {
		goto a
	}
	a4 = base.B2i32(t&8192 == 0)
	if t&8192 == 0 {
		goto a
	}
	o = a4
	u = al
	goto t
u:
	m.StepsLeft = b - 1
	a6 = Fn3996(m, F, h)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		R = h
		S = o
		T = u
		U = g
		V = 0
		goto d
	}
	an = a6
	goto v
w:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	H = base.B2i32(a9&1 == 0)
	goto x
y:
	if H == 0 {
		goto U
	}
	ap = u
V:
	N = o
	O = ap
	P = g
	Q = c + 16
	goto e
W:
	J = ao
	i = I
	goto z
U:
	I = c + 96
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if ao != 0 {
		goto W
	}
	ap = I
	goto V
A:
	K = 0
	bc = m.G1
	if bc == 2 {
		goto X
	}
	ar = K
	as = K
Y:
	bj = m.G1
	if bj == 2 {
		goto Z
	}
	at = K
aa:
	bq = m.G1
	if bq == 0 {
		goto ab
	}
	v = ar
	w = as
ac:
	bt = m.G1
	if bt == 0 {
		goto ad
	}
	x = v
ae:
	bv = m.G1
	aw = 0
	if base.B2i32(bv == aw)|base.B2i32(at == aw) != 0 {
		goto af
	}
	ax = x
ag:
	L = ax
g:
	by = m.G1
	if by == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = 1
	bI = m.G1
	if bI == aA {
		R = J
		S = o
		T = i
		U = g
		V = aA
		goto d
	}
	d = az
	goto B
X:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(aq)))
	bi = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = bh
	as = bi
	goto Y
ai:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = x
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = w
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	az = 0
	goto h
Z:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	at = bp
	goto aa
ab:
	br = m.G0
	au = br - 16
	m.G0 = au
	bs = *(*int32)(unsafe.Add(a, _consts[86]))
	v = bs
	w = au
	goto ac
ad:
	if v == 0 {
		goto aj
	}
	bu = *(*int32)(unsafe.Add(a, _consts[87]))
	if bu == 0 {
		L = v
		goto g
	}
	m.StepsLeft = b - 1
	av = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = av
	x = av
	goto ae
aj:
	L = 28490624
	goto g
af:
	m.StepsLeft = b - 1
	bw = Fn11159(m, x)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto ai
	}
	ax = bw
	goto ag
ah:
	m.G0 = w + 16
	az = L
	goto h
C:
	if d == 0 {
		goto i
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bK != 0 {
		goto i
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if bL == 0 {
		N = d
		O = i
		P = g
		Q = c + 16
		goto e
	}
i:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aB = 0
	j = aB
	y = base.B2i32(bM&1 == aB)
	goto D
E:
	if y != 0 {
		r = j
		C = d
		D = i
		E = y
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = base.B2i32(z == 0)
	if z == 0 {
		r = j
		C = d
		D = z
		E = bO
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	A = bP
	p = z
	q = l + 12
	goto F
G:
	m.StepsLeft = b - 1
	bR = Fn9395(m, p, A, q)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		R = j
		S = A
		T = p
		U = q
		V = 2
		goto d
	}
	B = bR
	goto H
I:
	aC = base.B2i32(B == 0)
	if B == 0 {
		r = j
		C = aC
		D = p
		E = q
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aD = bU
	aE = aC
	goto J
K:
	aF = r
	goto L
M:
	aG = c
	goto N
O:
	aH = Q + 4
	bX = *(*int32)(unsafe.Add(a, uint32(aH)))
	af = aH
	c = bX
	ag = N
	ah = O
	g = P
	goto p
P:
	m.G0 = l + 16
	m.StepsLeft = b
	return 0
}
func Fn5386(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bU, bV, bW, bX, bY, q, bZ, b0, b1, b2, b3, c, aJ, aK, D int32
	var aL, b4, b5, b6, b7, b8, b9, ca, h, cb, cc, aM, cd, ce, E, F int32
	var r, cf, aN, aO, cg, ch, ci, cj, ck, aj, cl, cm, cn, s, t, G int32
	var co, cp, cq, cr, cs, ct, cu, ak, cv, cw, aP, cx, cy, aQ, aR, cz int32
	var cA, al, cB, H, cC, cD, aS, cE, aT, cF, aU, aV, cG, cH, cI, cJ int32
	var cK, cL, am, cM, cN, cO, an, cP, f, cQ, cR, u, aW, cS, I, cT int32
	var cU, cV, cW, cX, J, cY, cZ, c0, c1, K, aX, aY, aZ, c2, c3, c4 int32
	var c5, c6, c7, c8, a0, c9, a1, a2, ao, d, ap, da, aq, L, ar, db int32
	var a3, dc, dd, N, de, df, a4, a5, dg, dh, di, dj, dk, dl, dm, O int32
	var dn, do, dp, P, a6, dq, Q, dr, a7, a8, ds, a9, dt, v, g, du int32
	var ba, dv, as, dw, dx, dy, dz, dA, dB, dC, bb, dD, dE, dF, dG, dH int32
	var dI, dJ, bc, dK, bd, be, w, bf, dL, dM, bg, dN, dO, bh, at, dP int32
	var dQ, dR, dS, dT, dU, bi, dV, dW, dX, dY, dZ, bj, d0, x, d1, bk int32
	var d2, R, d3, d4, d5, S, d6, bl, bm, bn, d7, o, d8, d9, ea, T int32
	var U, eb, bo, ec, ed, ee, ef, eg, au, eh, ei, ej, y, z, V, ek int32
	var el, em, en, eo, ep, eq, av, er, es, bp, et, eu, bq, br, ev, ew int32
	var aw, ex, W, ey, ez, bs, eA, bt, eB, bu, bv, eC, eD, eE, eF, eG int32
	var eH, ax, eI, eJ, eK, ay, eL, A, eM, bw, bx, az, X, eN, Y, eO int32
	var eP, eQ, eR, eS, Z, eT, eU, eV, eW, aa, by, bz, bA, eX, eY, eZ int32
	var e0, e1, e2, e3, bB, e4, bC, bD, aA, e, aB, e5, aC, ab, aD, e6 int32
	var bE, e7, e8, ac, e9, fa, bF, bG, fb, fc, fd, fe, ff, fg, fh, ad int32
	var fi, fj, fk, ae, fl, af, fm, bH, bI, bJ, bK, fn, fo, fp, bL, bM int32
	var ag, aE, B, ah, fq, fr, bN, aF, bO, bP, fs, ft, fu, fv, fw, fx int32
	var fy, fz, ai, fA, fB, fC, fD, fE, fF, fG, aG, fH, bQ, fI, fJ, fK int32
	var bR, fL, aH, fM, bS, fN, fO, fP, fQ, fR, bT, fS, fT, fU, fV, fW int32
	var fX, fY, aI, fZ, i, j, k, l, n, f0, f1, f2, f3, f4, f5, C int32
	var f6, f7, f8 int32
	p = 0
	bU = m.G1
	if bU == 2 {
		goto n
	}
	c = l0
	aJ = p
	aK = p
	D = p
	aL = p
o:
	b4 = m.G1
	if b4 == 2 {
		goto p
	}
	h = p
q:
	cb = m.G1
	if cb == 0 {
		goto r
	}
	E = aJ
	F = aK
	r = aL
s:
	cf = m.G1
	aN = 0
	if base.B2i32(cf == aN)|base.B2i32(h == aN) != 0 {
		goto t
	}
	f = F
u:
	cQ = m.G1
	cR = m.G1
	if cR != 0 {
		goto v
	}
	u = base.B2i32(f < 0)
w:
	if u != 0 {
		goto x
	}
	aW = 1
y:
	if aW != 0 {
		goto z
	}
	a8 = u
A:
	ds = m.G1
	if ds == 0 {
		goto B
	}
	v = a8
	g = D
C:
	du = m.G1
	if v != 0 {
		goto D
	}
	ba = 1
E:
	if ba != 0 {
		goto F
	}
	bk = v
G:
	d2 = m.G1
	if d2 != 0 {
		goto H
	}
	R = r + 12
I:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	S = R
K:
	d6 = m.G1
	if d6 == 0 {
		goto L
	}
	bm = S
M:
	bn = bm
N:
	d7 = m.G1
	if d7 != 0 {
		goto O
	}
	o = base.B2i32(0 <= f)
P:
	d8 = m.G1
	if d8 == 0 {
		goto Q
	}
	T = c
	U = f
R:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
	A = U
T:
	eM = m.G1
	if eM == 0 {
		goto U
	}
	bx = T
V:
	az = bx
	X = A
W:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
	af = o
Y:
	fm = m.G1
	if af != 0 {
		goto Z
	}
	bH = 1
aa:
	if bH == 0 {
		aI = af
		goto g
	}
	bI = az
	bJ = af
	bK = X
ab:
	fn = m.G1
	if fn == 0 {
		goto ac
	}
	bL = bI
	bM = g
ad:
	ag = bL
	aE = bJ
	B = bK
	ah = bM
h:
	fq = m.G1
	fr = m.G1
	if fr != 0 {
		goto ae
	}
	bN = 0
	aF = bN
	bO = base.B2i32(B < bN)
af:
	if bO != 0 {
		goto ag
	}
	bP = 1
ah:
	if bP != 0 {
		goto ai
	}
aj:
	fY = m.G1
	if fY == 0 {
		goto ak
	}
al:
	aI = aF
g:
	fZ = m.G1
	if fZ == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 20
	bY = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bZ
	aJ = b3
	aK = b0
	D = b1
	aL = b2
	goto o
a:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = n
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = r
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 20
	m.StepsLeft = b
	return 0
p:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	h = ca
	goto q
r:
	cc = m.G0
	aM = cc - 16
	m.G0 = aM
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = *(*int32)(unsafe.Add(a, uint32(c+4)))
	E = ce
	F = cd
	r = aM
	goto s
t:
	aO = 0
	cg = m.G1
	if cg == 2 {
		goto an
	}
	s = F
	t = E
	G = 67117056
ao:
	co = m.G1
	if co == 2 {
		goto ap
	}
	ak = aO
aq:
	cv = m.G1
	cw = m.G1
	if cw != 0 {
		goto ar
	}
	aP = base.B2i32(s == -2)
as:
	if cv|aP == 0 {
		goto at
	}
au:
	cy = m.G1
	aQ = 0
	if base.B2i32(cy == aQ)|base.B2i32(ak == aQ) != 0 {
		goto av
	}
	al = s
aw:
	cB = m.G1
	if cB == 0 {
		goto ax
	}
	H = al
ay:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ak == 1) != 0 {
		goto az
	}
	aT = H
aA:
	cF = m.G1
	if cF == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cP = m.G1
	if cP == 1 {
		i = c
		j = E
		k = F
		l = D
		n = 0
		goto a
	}
	f = an
	goto u
an:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aj)))
	cm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	s = cl
	t = cm
	G = cn
	goto ao
i:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aV
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aU
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = G
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	an = 0
	goto d
ap:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	ak = cu
	goto aq
ar:
	aP = aO
	goto as
at:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cx != 47 {
		H = s
		goto ay
	}
	goto au
av:
	aR = 0
	m.StepsLeft = b - 1
	cz = Fn12523(m, t, G, aR)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		aU = s
		aV = aR
		goto i
	}
	al = cz
	goto aw
ax:
	an = al
	goto d
az:
	m.StepsLeft = b - 1
	cD = Fn12497(m, H, t, G)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cE = m.G1
	if cE == aS {
		aU = H
		aV = aS
		goto i
	}
	aT = cD
	goto aA
aB:
	an = aT
	goto d
v:
	u = E
	goto w
x:
	aW = cQ
	goto y
z:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 1) != 0 {
		goto aC
	}
	Q = u
aD:
	dr = m.G1
	if Q != 0 {
		goto aE
	}
	a7 = 1
aF:
	if a7 == 0 {
		aI = Q
		goto g
	}
	a8 = Q
	goto A
aC:
	I = 0
	cT = m.G1
	if cT == 2 {
		goto aG
	}
	K = f
	aX = I
	aY = I
	aZ = I
aH:
	c2 = m.G1
	if c2 == 2 {
		goto aI
	}
	a0 = I
aJ:
	c9 = m.G1
	if c9 == 0 {
		goto aK
	}
	ao = aX
	d = aY
	ap = aZ
aL:
	da = m.G1
	if da == 0 {
		goto aM
	}
	L = ao
	ar = ap
aN:
	db = m.G1
	a3 = 0
	if base.B2i32(db == a3)|base.B2i32(a0 == a3) != 0 {
		goto aO
	}
	N = L
aP:
	de = m.G1
	if de == 0 {
		goto aQ
	}
	a4 = N
aR:
	a5 = a4
aS:
	dg = m.G1
	if dg == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a6 = 1
	dq = m.G1
	if dq == a6 {
		i = c
		j = u
		k = f
		l = D
		n = a6
		goto a
	}
	Q = P
	goto aD
aG:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	cZ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cY
	aX = c0
	aY = cZ
	aZ = c1
	goto aH
aU:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(O))) = K
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ar
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 16
	P = 0
	goto b
aI:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	a0 = c8
	goto aJ
aK:
	m.StepsLeft = b - 1
	a1 = Fn12701(m, 40)
	a = m.M
	b = m.StepsLeft
	a2 = 0
	ao = a2
	d = a1
	ap = base.B2i32(a1 == a2)
	goto aL
aM:
	if ap != 0 {
		a5 = ao
		goto aS
	}
	m.StepsLeft = b - 1
	aq = Fn12701(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	if aq != 0 {
		L = aq
		ar = d + 28
		goto aN
	}
	m.StepsLeft = b - 1
	Fn12704(m, d)
	a = m.M
	b = m.StepsLeft
	P = 0
	goto b
aO:
	m.StepsLeft = b - 1
	dc = Fn12476(m, K, L, 4096, 0, ar)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto aU
	}
	N = dc
	goto aP
aQ:
	if N == 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(d)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(d))) = K
		a4 = d
		goto aR
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn12704(m, df)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12704(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[41])) = N
	P = 0
	goto b
aT:
	P = a5
	goto b
aE:
	a7 = dr
	goto aF
B:
	a9 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a9
	dt = *(*int32)(unsafe.Add(a, _consts[88]))
	v = dt
	g = a9
	goto C
D:
	ba = du
	goto E
F:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(h == 2) != 0 {
		goto aV
	}
	x = v
aW:
	d1 = m.G1
	if d1 == 0 {
		goto aX
	}
	bk = x
	goto G
aV:
	as = 0
	dw = m.G1
	if dw == 2 {
		goto aY
	}
	bb = as
aZ:
	dD = m.G1
	if dD == 2 {
		goto a0
	}
	bc = as
a1:
	dK = m.G1
	if dK == 0 {
		goto a2
	}
	be = g
	w = bb
	bf = as
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
a5:
	dM = m.G1
	bg = 0
	if base.B2i32(dM == bg)|base.B2i32(bc == bg) != 0 {
		goto a6
	}
a7:
	dO = m.G1
	if dO != 0 {
		goto a8
	}
	bh = 1
a9:
	at = bh
j:
	dP = m.G1
	if dP == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d0 = m.G1
	if d0 == 1 {
		i = c
		j = v
		k = f
		l = g
		n = 2
		goto a
	}
	x = bj
	goto aW
aY:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bb = dC
	goto aZ
bb:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bi = 4
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + bi
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = w
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + bi
	bj = 0
	goto k
a0:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bc = dJ
	goto a1
a2:
	bd = g - 33
	be = bd
	w = 0
	bf = base.B2i32(15 < uint32(bd))
	goto a3
a4:
	if bf != 0 {
		at = w
		goto j
	}
	if int32(1)<<(uint(be)%32)&33025 == 0 {
		at = w
		goto j
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn5769(m)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto bb
	}
	goto a7
a8:
	bh = w
	goto a9
ba:
	bj = at
	goto k
aX:
	if x != 0 {
		bn = x
		goto N
	}
	ag = c
	aE = x
	B = f
	ah = g
	goto h
H:
	R = bk
	goto I
J:
	m.StepsLeft = b - 1
	d4 = Fn10177(m, 2654, R)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		i = c
		j = R
		k = f
		l = g
		n = 3
		goto a
	}
	S = d4
	goto K
L:
	bl = base.B2i32(S == 0)
	if S == 0 {
		ag = c
		aE = bl
		B = f
		ah = g
		goto h
	}
	bm = bl
	goto M
O:
	o = bn
	goto P
Q:
	if o != 0 {
		az = c
		X = f
		goto W
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ea = *(*int32)(unsafe.Add(a, uint32(c+4)))
	T = ea
	U = d9
	goto R
S:
	bo = 0
	ec = m.G1
	if ec == 2 {
		goto bc
	}
	y = U
	z = T
	V = 67117056
bd:
	ek = m.G1
	if ek == 2 {
		goto be
	}
	av = bo
bf:
	er = m.G1
	es = m.G1
	if es != 0 {
		goto bg
	}
	bp = base.B2i32(y == -2)
bh:
	if er|bp == 0 {
		goto bi
	}
bj:
	eu = m.G1
	bq = 0
	if base.B2i32(eu == bq)|base.B2i32(av == bq) != 0 {
		goto bk
	}
	aw = y
bl:
	ex = m.G1
	if ex == 0 {
		goto bm
	}
	W = aw
bn:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(av == 1) != 0 {
		goto bo
	}
	bt = W
bp:
	eB = m.G1
	if eB == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eL = m.G1
	if eL == 1 {
		i = T
		j = o
		k = U
		l = g
		n = 4
		goto a
	}
	A = ay
	goto T
bc:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 12
	eg = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(au)))
	ei = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(au)+8))
	y = eh
	z = ei
	V = ej
	goto bd
l:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = bv
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bu
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = V
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 12
	ay = 0
	goto e
be:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	av = eq
	goto bf
bg:
	bp = bo
	goto bh
bi:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if et != 47 {
		W = y
		goto bn
	}
	goto bj
bk:
	br = 0
	m.StepsLeft = b - 1
	ev = Fn12523(m, z, V, br)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		bu = y
		bv = br
		goto l
	}
	aw = ev
	goto bl
bm:
	ay = aw
	goto e
bo:
	m.StepsLeft = b - 1
	ez = Fn12497(m, W, z, V)
	a = m.M
	b = m.StepsLeft
	bs = 1
	eA = m.G1
	if eA == bs {
		bu = W
		bv = bs
		goto l
	}
	bt = ez
	goto bp
bq:
	ay = bt
	goto e
U:
	bw = base.B2i32(A < 0)
	if A < 0 {
		bI = bw
		bJ = o
		bK = A
		goto ab
	}
	bx = bw
	goto V
X:
	Y = 0
	eO = m.G1
	if eO == 2 {
		goto br
	}
	aa = X
	by = Y
	bz = Y
	bA = Y
bs:
	eX = m.G1
	if eX == 2 {
		goto bt
	}
	bB = Y
bu:
	e4 = m.G1
	if e4 == 0 {
		goto bv
	}
	aA = by
	e = bz
	aB = bA
bw:
	e5 = m.G1
	if e5 == 0 {
		goto bx
	}
	ab = aA
	aD = aB
by:
	e6 = m.G1
	bE = 0
	if base.B2i32(e6 == bE)|base.B2i32(bB == bE) != 0 {
		goto bz
	}
	ac = ab
bA:
	e9 = m.G1
	if e9 == 0 {
		goto bB
	}
	bF = ac
bC:
	bG = bF
bD:
	fb = m.G1
	if fb == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fl = m.G1
	if fl == 1 {
		i = az
		j = o
		k = X
		l = g
		n = 5
		goto a
	}
	af = ae
	goto Y
br:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 16
	eS = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(Z)))
	eU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = eT
	by = eV
	bz = eU
	bA = eW
	goto bs
bF:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aD
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 16
	ae = 0
	goto c
bt:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bB = e3
	goto bu
bv:
	m.StepsLeft = b - 1
	bC = Fn12701(m, 40)
	a = m.M
	b = m.StepsLeft
	bD = 0
	aA = bD
	e = bC
	aB = base.B2i32(bC == bD)
	goto bw
bx:
	if aB != 0 {
		bG = aA
		goto bD
	}
	m.StepsLeft = b - 1
	aC = Fn12701(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aC
	if aC != 0 {
		ab = aC
		aD = e + 28
		goto by
	}
	m.StepsLeft = b - 1
	Fn12704(m, e)
	a = m.M
	b = m.StepsLeft
	ae = 0
	goto c
bz:
	m.StepsLeft = b - 1
	e7 = Fn12476(m, aa, ab, 4096, 0, aD)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto bF
	}
	ac = e7
	goto bA
bB:
	if ac == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(e)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(e))) = aa
		bF = e
		goto bC
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn12704(m, fa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12704(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[41])) = ac
	ae = 0
	goto c
bE:
	ae = bG
	goto c
Z:
	bH = fm
	goto aa
ac:
	fo = 28745588
	fp = *(*int32)(unsafe.Add(a, _consts[41]))
	bL = fo
	bM = fp
	goto ad
ae:
	aF = aE
	bO = ag
	goto af
ag:
	bP = fq
	goto ah
ai:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(h == 6) != 0 {
		goto bG
	}
bH:
	goto aj
bG:
	ft = m.G1
	if ft == 2 {
		goto bI
	}
	ai = B
bJ:
	fA = m.G1
	if fA == 2 {
		goto bK
	}
	aG = 0
bL:
	fH = m.G1
	bQ = 0
	if base.B2i32(fH == bQ)|base.B2i32(aG == bQ) != 0 {
		goto bM
	}
bN:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(aG == 1) != 0 {
		goto bO
	}
	aH = ai
bP:
	fM = m.G1
	if fM == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fX = m.G1
	if fX == 1 {
		i = ag
		j = aF
		k = B
		l = ah
		n = 6
		goto a
	}
	goto bH
bI:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	ai = fz
	goto bJ
m:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = bS
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + bT
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = ai
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + bT
	goto f
bK:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	aG = fG
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn12541(m)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		bS = 0
		goto m
	}
	goto bN
bO:
	m.StepsLeft = b - 1
	fK = Fn12465(m, ai)
	a = m.M
	b = m.StepsLeft
	bR = 1
	fL = m.G1
	if fL == bR {
		bS = bR
		goto m
	}
	aH = fK
	goto bP
bQ:
	if aH == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = aH
	goto f
ak:
	*(*int32)(unsafe.Add(a, _consts[41])) = ah
	goto al
am:
	m.G0 = r + 16
	m.StepsLeft = b
	return aI
}
func Fn5622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aK, aL, aM, aN, aO, f, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var t, c, O, P, l, j, ae, af, u, aY, aZ, a0, a1, a2, a3, a4 int32
	var n, a5, a6, ag, v, g, a7, ah, a8, ai, Q, aj, w, a9, ak, al int32
	var ba, bb, bc, bd, be, bf, bg, d, bh, bi, bj, bk, bl, bm, bn, R int32
	var bo, am, bp, bq, br, o, an, x, ao, bs, ap, bt, bu, bv, aq, bw int32
	var bx, ar, by, bz, bA, bB, bC, as, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var y, bL, bM, bN, bO, bP, p, bQ, bR, bS, bT, bU, q, k, at, au int32
	var S, bV, bW, bX, bY, bZ, b0, b1, z, b2, b3, av, b4, b5, T, i int32
	var b6, A, b7, aw, b8, b9, B, ca, cb, C, cc, cd, ax, ce, U, cf int32
	var cg, ch, V, W, X, ci, ay, cj, ck, cl, Y, Z, aa, ab, ac, cm int32
	var cn, co, cp, cq, cr, r, cs, ct, cu, az, cv, D, cw, cx, cy, aA int32
	var cz, E, F, cA, cB, cC, e, cD, cE, aB, G, H, ad, cF, aC, aD int32
	var aE, cG, aF, aG, aH, aI, cH, cI, cJ, cK, cL, aJ, I, J, K, L int32
	var N, cM, cN, cO, cP, cQ, cR, h, cS, cT, cU int32
	_ = cj
	s = 0
	aK = m.G1
	if aK == 2 {
		goto j
	}
	t = l0
	c = l1
	O = l2
	P = l3
	l = l4
	j = l5
	ae = s
	af = s
	u = s
k:
	aY = m.G1
	if aY == 2 {
		goto l
	}
	n = s
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	v = ae
	g = af
o:
	a7 = m.G1
	if a7 == 0 {
		goto p
	}
	w = v
q:
	a9 = m.G1
	ak = 0
	if base.B2i32(a9 == ak)|base.B2i32(n == ak) != 0 {
		goto r
	}
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
u:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
w:
	D = w
b:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	E = D
	F = u
y:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	e = c
A:
	cD = m.G1
	cE = m.G1
	if cE != 0 {
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e&3 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if G&31 != 26 {
		goto c
	}
	if G&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G & -131078
	aD = G
	aE = aB
C:
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	aF = aD
	aG = aE
	aH = base.B2i32(cG&64 == 0)
D:
	if aH != 0 {
		goto E
	}
	aI = 1
F:
	if aI != 0 {
		goto G
	}
H:
	cJ = m.G1
	if cJ == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 36
	aO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = aP
	c = aX
	O = aQ
	P = aR
	l = aS
	j = aT
	ae = aU
	af = aV
	u = aW
	goto k
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = N
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = L
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 36
	m.StepsLeft = b
	return 0
l:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	n = a4
	goto m
n:
	a6 = m.G0
	ag = a6 - 16
	m.G0 = ag
	v = base.B2i32(c == 0)
	g = ag
	goto o
p:
	if v != 0 {
		D = v
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[89]))
	a8 = base.B2i32(ah == c)
	if ah == c {
		D = a8
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if ai != -1 {
		goto J
	}
	Q = 0
K:
	aj = base.B2i32(Q != 2106)
	if Q != 2106 {
		D = aj
		goto b
	}
	w = aj
	goto q
J:
	Q = ai
	goto K
r:
	al = 0
	ba = m.G1
	if ba == 2 {
		goto L
	}
	d = c
M:
	bh = m.G1
	if bh == 2 {
		goto N
	}
	R = al
O:
	bo = m.G1
	if bo != 0 {
		goto P
	}
	am = base.B2i32(d == 0)
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
S:
	bs = m.G1
	ap = 0
	if base.B2i32(bs == ap)|base.B2i32(R == ap) != 0 {
		goto T
	}
U:
	bu = m.G1
	if bu == 0 {
		goto f
	}
d:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(R == 1) != 0 {
		goto V
	}
W:
	bx = m.G1
	if bx == 0 {
		goto X
	}
f:
	bI = m.G1
	if bI == 1 {
		I = c
		J = j
		K = w
		L = u
		N = 0
		goto a
	}
	goto s
L:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	d = bg
	goto M
g:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ar
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + as
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = d
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + as
	goto f
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	R = bn
	goto O
P:
	am = al
	goto Q
R:
	if am != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq&31 != 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d+68))) = -1
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	o = br
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = o | 131072
	if o != an {
		goto Z
	}
aa:
	goto S
Z:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == x {
		goto ab
	}
	ao = x
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if o != x {
		o = x
		goto Y
	}
	goto aa
ab:
	ao = an
	goto ac
T:
	m.StepsLeft = b - 1
	Fn4372(m, d, 5008, -1)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ar = 0
		goto g
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn5051(m, d, 2)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bw = m.G1
	if bw == aq {
		ar = aq
		goto g
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	goto u
v:
	y = 0
	bL = m.G1
	if bL == 2 {
		goto ad
	}
	q = 25385802
	k = g
	at = y
	au = y
	S = y
ae:
	bV = m.G1
	if bV == 2 {
		goto af
	}
	z = y
ag:
	b2 = m.G1
	if b2 == 0 {
		goto ah
	}
	T = at
	i = au
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
	A = T
ak:
	b7 = m.G1
	aw = 0
	if base.B2i32(b7 == aw)|base.B2i32(z == aw) != 0 {
		goto al
	}
	B = A
am:
	ca = m.G1
	if ca == 0 {
		goto an
	}
	C = S
ao:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(z == 1) != 0 {
		goto ap
	}
	U = k
aq:
	cf = m.G1
	if cf == 0 {
		goto ar
	}
	V = q
	W = U
	X = B
as:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(z == 2) != 0 {
		goto at
	}
h:
	cl = m.G1
	if cl == 0 {
		goto au
	}
i:
	az = 1
	cv = m.G1
	if cv == az {
		I = c
		J = j
		K = w
		L = u
		N = az
		goto a
	}
	goto w
ad:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = bQ
	k = bU
	at = bR
	au = bS
	S = bT
	goto ae
e:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ac
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ab
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	goto i
af:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	z = b1
	goto ag
ah:
	b3 = m.G0
	av = b3 - 16
	m.G0 = av
	m.StepsLeft = b - 1
	b4 = Fn10988(m)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	T = base.B2i32(b5 == 2)
	i = av
	goto ai
aj:
	if T != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	A = i + 8
	goto ak
al:
	m.StepsLeft = b - 1
	b8 = Fn11110(m, A)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		Y = q
		Z = k
		aa = A
		ab = S
		ac = 0
		goto e
	}
	B = b8
	goto am
an:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	C = cb
	goto ao
ap:
	m.StepsLeft = b - 1
	cd = Fn5056(m, 0, B, C, q, k)
	a = m.M
	b = m.StepsLeft
	ax = 1
	ce = m.G1
	if ce == ax {
		Y = q
		Z = k
		aa = B
		ab = C
		ac = ax
		goto e
	}
	U = cd
	goto aq
ar:
	cg = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	ch = *(*int32)(unsafe.Add(a, _consts[91]))
	V = cg
	W = ch
	X = i + 12
	goto as
at:
	ay = 1
	m.StepsLeft = b - 1
	cj = Fn10965(m, V, W, ay, X)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == ay {
		Y = V
		Z = W
		aa = X
		ab = C
		ac = 2
		goto e
	}
	goto h
au:
	m.G0 = i + 16
	goto i
x:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l+60))))
	if cx&32 == 0 {
		goto av
	}
	aA = 1
aw:
	cz = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cz
	E = aA
	F = g + 12
	goto y
av:
	cy = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aA = base.B2i32(cy == 0)
	goto aw
z:
	m.StepsLeft = b - 1
	cB = Fn5611(m, t, c, 12, E, j, F)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		I = c
		J = j
		K = E
		L = F
		N = 2
		goto a
	}
	e = cB
	goto A
B:
	aF = j
	aG = E
	aH = t
	goto D
c:
	H = int32(uint32(aB-12) >> 2)
	ad = 127
	cF = base.B2i32(uint32(H) < uint32(ad))
	if uint32(H) < uint32(ad) {
		goto ax
	}
	aC = ad
ay:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aC<<19 | 1073741824
	aD = cF
	aE = H
	goto C
ax:
	aC = H
	goto ay
E:
	aI = cD
	goto F
G:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(n == 3) != 0 {
		goto az
	}
aA:
	goto H
az:
	m.StepsLeft = b - 1
	Fn5612(m, e)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		I = e
		J = aF
		K = aG
		L = F
		N = 3
		goto a
	}
	goto aA
I:
	cK = *(*int32)(unsafe.Add(a, _consts[14]))
	if cK == 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = P
	aJ = 16
	*(*int32)(unsafe.Add(a, uint32(e+aJ))) = O | l
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	m.G0 = g + aJ
	m.StepsLeft = b
	return e
aB:
	cL = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cL
	goto aC
}
func Fn5681(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, at, au, av, aw, ax, h, ay, az, aA, aB, aC, aD, c, P, x int32
	var Q, R, S, aE, aF, aG, aH, aI, aJ, aK, y, aL, aM, T, z, q int32
	var aN, A, U, r, V, aO, B, W, aP, o, C, X, aQ, D, s, E int32
	var aR, aS, Y, aT, aU, aV, aW, Z, aX, aa, aY, ab, F, ac, aZ, t int32
	var G, e, f, a0, b, a1, a2, ad, ae, a3, u, H, af, a4, a5, a6 int32
	var i, a7, ag, ah, v, ai, aj, I, a8, ak, j, k, l, J, K, L int32
	var a9, al, ba, bb, p, am, w, bc, bd, be, N, O, bf, an, bg, bh int32
	var bi, ao, ap, aq, ar, as, bj, bk, bl, bm, bn, bo, n, bp, bq, br int32
	var bs int64
	g = 0
	at = m.G1
	if at == 2 {
		goto e
	}
	c = l0
	P = g
	x = g
	Q = g
	R = g
	S = g
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	y = g
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	z = Q
	q = S
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	t = P
	G = x
	e = z
	f = R
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	J = t
	K = G
	L = f
n:
	a9 = m.G1
	al = 0
	if base.B2i32(a9 == al)|base.B2i32(y == al) != 0 {
		goto o
	}
p:
	bb = m.G1
	if bb == 0 {
		goto b
	}
	p = J
	am = K
	w = L
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	N = am
	O = e
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(y == 1) != 0 {
		goto t
	}
u:
	bh = m.G1
	if bh == 0 {
		goto v
	}
b:
	bi = m.G1
	if bi == 0 {
		goto w
	}
x:
	m.StepsLeft = d
	return
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = ay
	P = aD
	x = az
	Q = aC
	R = aA
	S = aB
	goto f
c:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = as
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = q
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	m.StepsLeft = d
	return
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	y = aK
	goto h
i:
	aM = m.G0
	T = aM - 16
	m.G0 = T
	z = base.B2i32(c == 0)
	q = T
	goto j
k:
	if z != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	A = 0
	U = *(*int32)(unsafe.Add(a, _consts[14]))
	if U == A {
		goto y
	}
	o = U
	C = x
z:
	X = o + 156
	if o != 0 {
		goto A
	}
B:
	D = C
	s = o
	E = X
d:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if aR == 1 {
		goto C
	}
D:
	if s == 0 {
		goto E
	}
	Z = s + 328
F:
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aX
G:
	ab = D
	F = E
	ac = aa
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	t = aZ
	G = ab
	e = ac
	f = F
	goto l
I:
	aY = *(*int32)(unsafe.Add(a, uint32(o+328)))
	ab = C
	F = X
	ac = aY
	goto H
y:
	r = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = r
	V = 156
	aO = base.B2i32(r == 0)
	if r == 0 {
		D = aO
		s = A
		E = V
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(r+28)))
	W = base.B2i32(B == 0)
	if B == 0 {
		D = W
		s = A
		E = V
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B+12)))
	o = aP
	C = W
	goto z
A:
	aQ = *(*int32)(unsafe.Add(a, _consts[15]))
	if aQ == 0 {
		goto I
	}
	goto B
C:
	aS = *(*int32)(unsafe.Add(a, _consts[13]))
	Y = aS + 616
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aT != 0 {
		Z = Y
		goto F
	}
	goto D
E:
	aU = *(*int32)(unsafe.Add(a, _consts[13]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	aa = aW
	goto G
m:
	if t != 0 {
		p = t
		am = G
		w = f
		goto q
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(e+16))))
	a1 = base.B2i32(b&256 == 0)
	if b&256 == 0 {
		j = b
		k = a1
		l = f
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	ad = 0
	ae = base.B2i32(a2 == ad)
	if ae == ad {
		goto J
	}
	a5 = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		j = a5
		k = ae
		l = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	i = a6
K:
	bs = *(*int64)(unsafe.Add(a, uint32(i+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ag = base.I32_wrap_i64(int64(uint64(bs*base.I64_extend_i32_u(c-a7)) >> 48))
	ah = int32(1) << (uint(ag) % 32)
	v = i + int32(uint32(ag)>>3)&8188 + 1852
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	aj = ah & ai
	if aj != 0 {
		j = i
		k = aj
		l = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = int32(int64(ah) | int64(ai))
	I = i + 24
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	ak = a8 + 1
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(ak)
	j = I
	k = ak
	l = v
a:
	J = j
	K = k
	L = l
	goto n
J:
	a3 = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		j = b
		k = a3
		l = f
		goto a
	}
	u = 0
	H = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	af = *(*int32)(unsafe.Add(a, uint32(H+36)))
	a4 = base.B2i32(base.B2i32(b&128 == u)&base.B2i32(e != af) == u)
	if base.B2i32(b&128 == u)&base.B2i32(e != af) == u {
		i = H
		goto K
	}
	j = H
	k = a4
	l = f
	goto a
o:
	m.StepsLeft = d - 1
	Fn5678(m, e, c)
	a = m.M
	d = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		ao = J
		ap = K
		aq = e
		ar = L
		as = 0
		goto c
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(p+4)))
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	N = be
	O = bd
	goto s
t:
	m.StepsLeft = d - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, c, N)
	a = m.M
	d = m.StepsLeft
	an = 1
	bg = m.G1
	if bg == an {
		ao = p
		ap = N
		aq = O
		ar = w
		as = an
		goto c
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	goto b
w:
	m.G0 = q + 16
	goto x
}
func Fn6348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bg, bh, bi, bj, bk, i, bl, bm, bn, bo, bp, bq, c, d, g int32
	var ar, as, e, br, bs, bt, bu, bv, bw, bx, j, by, bz, at, y, f int32
	var bA, bB, z, bC, au, bD, bE, bF, bG, bH, av, bI, bJ, h, R, bK int32
	var bL, bM, bN, bO, bP, bQ, aw, bR, ax, l, bS, A, bT, ay, bU, bV int32
	var az, bW, bX, bY, bZ, b0, b1, b2, aA, b3, b4, b5, aB, b6, B, b7 int32
	var aC, S, b8, C, b9, ca, cb, cc, cd, T, ce, cf, cg, aD, aE, aF int32
	var ch, ci, cj, ck, cl, cm, cn, aG, co, cp, aH, cq, D, U, n, cr int32
	var aI, aJ, cs, ct, cu, aK, aL, cv, cw, aM, V, aN, E, W, cx, aO int32
	var cy, cz, aP, cA, F, cB, cC, cD, cE, cF, cG, cH, cI, X, cJ, cK int32
	var cL, aQ, aR, cM, Y, cN, G, cO, cP, aS, aT, aU, aV, cQ, Z, aW int32
	var cR, aX, o, aY, aa, cS, aZ, ab, ac, ad, cT, a0, cU, ae, af, H int32
	var p, a1, a2, cV, cW, cX, I, q, cY, cZ, c0, c1, c2, c3, J, c4 int32
	var c5, c6, c7, K, ag, ah, ai, c8, c9, da, db, dc, dd, de, df, a3 int32
	var a4, dg, dh, a5, di, dj, dk, dl, dm, dn, do, L, dp, dq, dr, a6 int32
	var ds, aj, dt, a7, ak, a8, a9, du, N, r, al, am, dv, dw, an, dx int32
	var dy, dz, dA, dB, dC, O, dD, dE, dF, dG, P, ao, ap, aq, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, ba, bb, dP, dQ, bc, dR, dS, dT, dU, dV int32
	var dW, dX, Q, dY, dZ, d0, bd, d1, be, bf, d2, s, t, u, v, w int32
	var d3, d4, d5, d6, d7, d8, k, d9, ea, eb int32
	x = 0
	bg = m.G1
	if bg == 2 {
		goto n
	}
	c = l0
	d = l1
	g = l2
	ar = x
	as = x
	e = x
o:
	br = m.G1
	if br == 2 {
		goto p
	}
	j = x
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	y = ar
	f = as
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
	z = y
u:
	bC = m.G1
	au = 0
	if base.B2i32(bC == au)|base.B2i32(j == au) != 0 {
		goto v
	}
	B = z
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	S = B
y:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	Y = S
A:
	cN = m.G1
	if cN != 0 {
		goto B
	}
	G = base.B2i32(c == Y)
C:
	cO = m.G1
	if cO == 0 {
		goto D
	}
	ac = G
	ad = e
E:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(j == 2) != 0 {
		goto F
	}
G:
	ae = ac
	af = ad
e:
	H = d
	p = g
	a1 = ae
	a2 = af
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto I
	}
	I = a1
	q = a2
J:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(j == 3) != 0 {
		goto K
	}
	aj = I
L:
	dt = m.G1
	if dt == 0 {
		goto M
	}
	a8 = H
	a9 = p
N:
	du = m.G1
	if du == 0 {
		bf = 2
		goto O
	}
	N = a8
	r = a9
	al = aj
	am = q
f:
	dv = m.G1
	if dv == 0 {
		goto P
	}
	an = al
Q:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(j == 4) != 0 {
		goto R
	}
	be = r
S:
	bf = be
O:
	d2 = m.G1
	if d2 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = bl
	d = bq
	g = bm
	ar = bn
	as = bo
	e = bp
	goto o
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = w
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 24
	m.StepsLeft = b
	return 0
p:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	j = bx
	goto q
r:
	bz = m.G0
	at = bz - 16
	m.G0 = at
	y = base.B2i32(d < 2)
	f = at
	goto s
t:
	if y != 0 {
		N = d
		r = g
		al = y
		am = e
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, _consts[94]))
	z = bB
	goto u
v:
	bD = m.G1
	if bD == 2 {
		goto U
	}
	h = c
	R = z
V:
	bK = m.G1
	if bK == 2 {
		goto W
	}
	aw = 0
X:
	bR = m.G1
	if bR == 0 {
		goto Y
	}
	A = h
Z:
	bT = m.G1
	ay = 0
	if base.B2i32(bT == ay)|base.B2i32(aw == ay) != 0 {
		goto aa
	}
	az = A
ab:
	bW = m.G1
	if bW == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b6 = m.G1
	if b6 == 1 {
		s = d
		t = g
		u = z
		v = e
		w = 0
		goto a
	}
	B = aB
	goto w
U:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 8
	bH = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(av)))
	bJ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	h = bI
	R = bJ
	goto V
ad:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = A
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = R
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	aB = 0
	goto g
W:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aw = bQ
	goto X
Y:
	if h == 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	l = h + 4
b:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	A = bS
	goto Z
h:
	switch h {
	case 0:
		l = 28506500
		goto b
	default:
	case 2:
		goto ae
	case 6:
		goto af
	}
	if h&1 != 0 {
		goto ag
	}
	ax = 28507996
ah:
	l = ax
	goto b
af:
	l = 28506496
	goto b
ae:
	l = 28506492
	goto b
ag:
	ax = 28506428
	goto ah
aa:
	m.StepsLeft = b - 1
	bU = Fn8103(m, A, R)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto ad
	}
	az = bU
	goto ab
ac:
	aB = az
	goto g
x:
	aC = base.B2i32(B != 1)
	if B != 1 {
		N = d
		r = g
		al = aC
		am = e
		goto f
	}
	S = aC
	goto y
z:
	C = 0
	b9 = m.G1
	if b9 == 2 {
		goto ai
	}
	aD = C
	aE = C
	aF = C
aj:
	ch = m.G1
	if ch == 2 {
		goto ak
	}
	aG = C
al:
	co = m.G1
	if co == 0 {
		goto am
	}
	D = aD
	U = aE
	n = aF
an:
	cr = m.G1
	if cr == 0 {
		goto ao
	}
	E = D
	W = U
ap:
	cx = m.G1
	aO = 0
	if base.B2i32(cx == aO)|base.B2i32(aG == aO) != 0 {
		goto aq
	}
	aP = W
ar:
	cA = m.G1
	if cA == 0 {
		goto as
	}
at:
	F = E
d:
	cB = m.G1
	if cB == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aR = 1
	cM = m.G1
	if cM == aR {
		s = d
		t = g
		u = S
		v = e
		w = aR
		goto a
	}
	Y = aQ
	goto A
ai:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 12
	cd = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	cf = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aD = ce
	aE = cg
	aF = cf
	goto aj
av:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(X))) = E
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = n
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 12
	aQ = 0
	goto i
ak:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aG = cn
	goto al
am:
	cp = m.G0
	aH = cp - 16
	m.G0 = aH
	cq = *(*int32)(unsafe.Add(a, _consts[14]))
	D = 28503044
	U = cq
	n = aH
	goto an
ao:
	if U != 0 {
		F = D
		goto d
	}
	m.StepsLeft = b - 1
	aI = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	cs = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	ct = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+32)))
	if cs == cu {
		F = D
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, _consts[14]))
	if aK != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	aL = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aL
	cv = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	aM = cw
ax:
	V = aM + 308
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	if aN != 0 {
		F = V
		goto d
	}
	E = V
	W = aN
	goto ap
aw:
	aM = aK
	goto ax
aq:
	m.StepsLeft = b - 1
	cy = Fn6363(m)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto av
	}
	aP = cy
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	goto at
au:
	cC = *(*int32)(unsafe.Add(a, uint32(F)))
	m.G0 = n + 16
	aQ = cC
	goto i
B:
	G = Y
	goto C
D:
	if G != 0 {
		ae = G
		af = e
		goto e
	}
	cP = m.G0
	aS = *(*int32)(unsafe.Add(a, _consts[14]))
	if aS != 0 {
		Z = aS
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(cP-16)+12)) = aT
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	if aV == aU {
		Z = aU
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	Z = cQ
j:
	aW = *(*int32)(unsafe.Add(a, uint32(Z+312)))
	cR = base.B2i32(aW&-3 == 0)
	if aW&-3 == 0 {
		ae = cR
		af = e
		goto e
	}
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	o = c + 4
c:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(aY)))
	cS = base.B2i32(aa&8223 == 8194)
	if aa&8223 == 8194 {
		goto ay
	}
	aZ = 35
az:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aZ
	if aa&8223 == 8194 {
		goto aA
	}
	ab = aY
aB:
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	ac = ab
	ad = cS
	goto E
k:
	switch c {
	case 0:
		o = 28506500
		goto c
	default:
	case 2:
		goto aC
	case 6:
		goto aD
	}
	if c&1 != 0 {
		goto aE
	}
	aX = 28507996
aF:
	o = aX
	goto c
aD:
	o = 28506496
	goto c
aC:
	o = 28506492
	goto c
aE:
	aX = 28506428
	goto aF
ay:
	aZ = 46
	goto az
aA:
	ab = c
	goto aB
F:
	a0 = 1
	m.StepsLeft = b - 1
	Fn5067(m, a0, 25179631, f)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == a0 {
		s = d
		t = g
		u = ac
		v = ad
		w = 2
		goto a
	}
	goto G
I:
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cW
	cX = *(*int32)(unsafe.Add(a, _consts[94]))
	I = cX
	q = f + 12
	goto J
K:
	cZ = m.G1
	if cZ == 2 {
		goto aG
	}
	K = c
	ag = I
	ah = 1
	ai = q
aH:
	c8 = m.G1
	c9 = m.G1
	if c9 == 2 {
		goto aI
	}
	a3 = 0
aJ:
	if base.B2i32(c8 == 0)|base.B2i32(a3 == 0) != 0 {
		goto aK
	}
	a5 = K
aL:
	di = m.G1
	if di == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ds = m.G1
	if ds == 1 {
		s = H
		t = p
		u = I
		v = q
		w = 3
		goto a
	}
	aj = a6
	goto L
aG:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(J)))
	c5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = c4
	ag = c5
	ah = c6
	ai = c7
	goto aH
aN:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ai
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	a6 = 0
	goto l
aI:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	a3 = df
	goto aJ
aK:
	a4 = 1
	m.StepsLeft = b - 1
	dg = Fn10879(m, K, ag, ah, ai, a4)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == a4 {
		goto aN
	}
	a5 = dg
	goto aL
aM:
	a6 = a5
	goto l
M:
	a7 = p + 4
	ak = H - 1
	if ak != 0 {
		H = ak
		p = a7
		a1 = aj
		a2 = q
		goto H
	}
	a8 = ak
	a9 = a7
	goto N
P:
	dw = *(*int32)(unsafe.Add(a, _consts[94]))
	an = dw
	goto Q
R:
	dy = m.G1
	if dy == 2 {
		goto aO
	}
	P = c
	ao = an
	ap = N
	aq = r
aP:
	dH = m.G1
	dI = m.G1
	if dI == 2 {
		goto aQ
	}
	ba = 0
aR:
	if base.B2i32(dH == 0)|base.B2i32(ba == 0) != 0 {
		goto aS
	}
	bc = P
aT:
	dR = m.G1
	if dR == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d1 = m.G1
	if d1 == 1 {
		s = N
		t = r
		u = an
		v = am
		w = 4
		goto a
	}
	be = bd
	goto S
aO:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(O)))
	dE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = dD
	ao = dE
	ap = dF
	aq = dG
	goto aP
aV:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aq
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bd = 0
	goto m
aQ:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	ba = dO
	goto aR
aS:
	bb = 1
	m.StepsLeft = b - 1
	dP = Fn10879(m, P, ao, ap, aq, bb)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == bb {
		goto aV
	}
	bc = dP
	goto aT
aU:
	bd = bc
	goto m
T:
	m.G0 = f + 16
	m.StepsLeft = b
	return bf
}
func Fn6384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, bi, bj, bk, bl, bm, n, bn, bo, bp, bq, br, d, f, ax, ay int32
	var az, bs, bt, bu, bv, bw, bx, by, o, bz, bA, aA, bB, V, aB, aC int32
	var bC, bD, W, c, p, q, bE, aD, bF, aE, aF, bG, bH, bI, bJ, bK int32
	var z, bL, bM, bN, bO, A, X, Y, aG, bP, bQ, bR, bS, bT, bU, bV int32
	var aH, bW, bX, Z, bY, aI, bZ, b0, aJ, b1, b2, b3, b4, b5, b6, b7 int32
	var B, b8, b9, ca, aK, cb, r, cc, cd, aL, aM, aN, ce, C, D, cf int32
	var cg, ch, s, aO, ci, aa, e, E, cj, ck, ab, ac, g, cl, cm, aP int32
	var aQ, cn, ad, F, t, G, ae, co, aR, cp, cq, cr, cs, ct, af, cu int32
	var cv, cw, H, ag, aS, cx, cy, cz, cA, cB, cC, cD, aT, cE, cF, aU int32
	var h, cG, aV, aW, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, ah, cR int32
	var cS, cT, aX, cU, cV, u, aY, aZ, cW, a0, a1, a2, a3, v, I, J int32
	var K, cX, cY, cZ, c0, c1, c2, ai, c3, c4, c5, L, aj, ak, c6, c7 int32
	var c8, c9, da, db, dc, al, dd, a4, de, df, am, dg, a5, dh, di, a6 int32
	var a7, dj, dk, dl, dm, dn, do, an, dp, dq, dr, ds, dt, w, x, i int32
	var j, du, N, a8, ao, ap, dv, aq, dw, dx, dy, dz, dA, k, dB, dC int32
	var dD, dE, dF, dG, ar, as, at, O, a9, ba, dH, dI, dJ, dK, dL, dM int32
	var dN, bb, dO, dP, au, bc, av, aw, dQ, bd, dR, dS, be, dT, dU, dV int32
	var dW, dX, dY, dZ, l, d0, d1, d2, bf, d3, bg, bh, d4, P, Q, R int32
	var S, T, d5, d6, d7, d8, d9, ea, y, eb, ec, ed int32
	var ee float64
	var ef int64
	U = 0
	bi = m.G1
	if bi == 2 {
		goto i
	}
	d = l0
	f = l1
	ax = l2
	ay = U
	az = U
j:
	bs = m.G1
	if bs == 2 {
		goto k
	}
	o = U
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	c = ax
	p = ay
	q = az
n:
	bE = m.G1
	if q != 0 {
		goto o
	}
	aD = 1
p:
	if aD != 0 {
		goto q
	}
	aM = p
	aN = q
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	C = aM
	D = aN
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	e = C
	E = D
v:
	cj = m.G1
	if cj == 0 {
		goto w
	}
	t = d
	G = f
	ae = E
x:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
z:
	cV = m.G1
	if cV == 0 {
		goto A
	}
	u = t
	aY = G
	aZ = ae
B:
	cW = m.G1
	if cW == 0 {
		goto C
	}
	a2 = aY
	a3 = aZ
D:
	v = u
	I = a2
	J = e
	K = a3
d:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(o == 2) != 0 {
		goto E
	}
F:
	dt = m.G1
	if dt == 0 {
		goto G
	}
	w = v
	x = I
	i = J
	j = K
a:
	du = m.G1
	if du == 0 {
		goto H
	}
	ao = w
	ap = x
I:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	bg = i
K:
	bh = bg
L:
	d4 = m.G1
	if d4 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	br = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = bn
	f = br
	ax = bo
	ay = bq
	az = bp
	goto j
b:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = T
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(y))) = P
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = R
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 20
	m.StepsLeft = b
	return 0
k:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	o = by
	goto l
m:
	bA = m.G0
	aA = bA - 16432
	m.G0 = aA
	bB = m.G0
	V = bB - 16
	m.G0 = V
	m.StepsLeft = b - 1
	aB = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	bC = *(*int32)(unsafe.Add(a, uint32(aC+248)))
	if bC == 0 {
		goto N
	}
	W = 2
O:
	m.G0 = V + 16
	c = aA
	p = W
	q = base.B2i32(W == 2)
	goto n
N:
	bD = *(*int32)(unsafe.Add(a, uint32(aC+244)))
	W = bD
	goto O
o:
	aD = bE
	goto p
q:
	bF = m.G1
	aE = 0
	if base.B2i32(bF == aE)|base.B2i32(o == aE) != 0 {
		goto P
	}
	r = p
Q:
	cc = m.G1
	if cc == 0 {
		goto R
	}
	aL = q
S:
	aM = r
	aN = aL
	goto r
P:
	aF = 0
	bG = m.G1
	if bG == 2 {
		goto T
	}
	A = p
	X = d
	Y = f
	aG = aF
U:
	bP = m.G1
	if bP == 2 {
		goto V
	}
	aH = aF
W:
	bW = m.G1
	if bW == 0 {
		goto X
	}
	Z = aG
Y:
	bY = m.G1
	aI = 0
	if base.B2i32(bY == aI)|base.B2i32(aH == aI) != 0 {
		goto Z
	}
	aJ = A
aa:
	b1 = m.G1
	if b1 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cb = m.G1
	if cb == 1 {
		P = d
		Q = f
		R = p
		S = q
		T = 0
		goto b
	}
	r = aK
	goto Q
T:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 16
	bK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	bM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = bL
	X = bM
	Y = bN
	aG = bO
	goto U
ac:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Z
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	aK = 0
	goto e
V:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aH = bV
	goto W
X:
	bX = *(*int32)(unsafe.Add(a, _consts[95]))
	Z = bX
	goto Y
Z:
	m.StepsLeft = b - 1
	bZ = Fn11026(m, A, Z, X, Y)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ac
	}
	aJ = bZ
	goto aa
ab:
	aK = aJ
	goto e
R:
	cd = base.B2i32(r != 10)
	if r != 10 {
		bh = r
		goto L
	}
	aL = cd
	goto S
s:
	C = 1
	D = base.B2i32(d <= 0)
	goto t
u:
	if D != 0 {
		v = d
		I = f
		J = C
		K = D
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cg
	if d != 1 {
		goto ad
	}
	s = C
	aO = 2
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aO
	if uint32(d) <= uint32(s) {
		goto af
	}
	ci = *(*int32)(unsafe.Add(a, uint32(s<<2+f)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ci
	aa = s + 1
ag:
	e = aa
	E = base.B2i32(uint32(d) <= uint32(aa))
	goto v
ad:
	ch = *(*int32)(unsafe.Add(a, uint32(f+4)))
	s = 2
	aO = ch
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	aa = s
	goto ag
w:
	if E != 0 {
		u = d
		aY = f
		aZ = E
		goto B
	}
	ck = base.B2i32(e+1 != d)
	if e+1 != d {
		v = d
		I = f
		J = e
		K = ck
		goto d
	}
	ab = 0
	ac = 2
	g = *(*int32)(unsafe.Add(a, uint32(f+e<<(uint(ac)%32))))
	cl = base.B2i32(g == ac)
	if g == ac {
		w = g
		x = cl
		i = e
		j = ab
		goto a
	}
	cm = base.B2i32(g == 0)
	if g == 0 {
		F = cm
		goto c
	}
	aP = g & 3
	if aP != 0 {
		F = aP
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	cn = base.B2i32(aQ&31 != 4)
	if aQ&31 != 4 {
		F = cn
		goto c
	}
	ee = *(*float64)(unsafe.Add(a, uint32(g+12)))
	ad = base.F64_eq(ee, math.Float64frombits(uint64(0x7ff0000000000000)))
	if ad != 0 {
		w = g
		x = ad
		i = e
		j = ab
		goto a
	}
	F = ad
c:
	t = g
	G = F
	ae = ab
	goto x
y:
	aR = 0
	cp = m.G1
	if cp == 2 {
		goto ah
	}
	H = c
	ag = t
	aS = aR
ai:
	cx = m.G1
	if cx == 2 {
		goto aj
	}
	aT = aR
ak:
	cE = m.G1
	if cE == 0 {
		goto al
	}
	h = aS
am:
	cG = m.G1
	aV = 0
	if base.B2i32(cG == aV)|base.B2i32(aT == aV) != 0 {
		goto an
	}
ao:
	cI = m.G1
	if cI == 0 {
		goto ap
	}
f:
	aX = 1
	cU = m.G1
	if cU == aX {
		P = t
		Q = G
		R = e
		S = ae
		T = aX
		goto b
	}
	goto z
ah:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	cv = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(af)+8))
	H = cu
	ag = cv
	aS = cw
	goto ai
aq:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = H
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = h
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	goto f
aj:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aT = cD
	goto ak
al:
	cF = m.G0
	aU = cF - 16
	m.G0 = aU
	h = aU
	goto am
an:
	aW = 1
	m.StepsLeft = b - 1
	Fn10347(m, h, ag, aW)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == aW {
		goto aq
	}
	goto ao
ap:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ef = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(H))) = ef
	cK = base.I32_div_s(cJ, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_s(cK)
	m.G0 = h + 16
	goto f
A:
	w = t
	x = G
	i = e
	j = c
	goto a
C:
	a0 = 0
	a1 = base.B2i32(u == e)
	if u == e {
		w = u
		x = a1
		i = e
		j = a0
		goto a
	}
	a2 = a1
	a3 = a0
	goto D
E:
	cY = m.G1
	if cY == 2 {
		goto ar
	}
	L = v
	aj = 1
	ak = 4
as:
	c6 = m.G1
	if c6 == 2 {
		goto at
	}
	al = 0
au:
	dd = m.G1
	a4 = 0
	if base.B2i32(dd == a4)|base.B2i32(al == a4) != 0 {
		goto av
	}
	am = L
aw:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(al == 1) != 0 {
		goto ax
	}
ay:
	di = m.G1
	if di == 0 {
		goto az
	}
aA:
	ds = m.G1
	if ds == 1 {
		P = v
		Q = I
		R = J
		S = K
		T = 2
		goto b
	}
	goto F
ar:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 12
	c2 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	L = c3
	aj = c4
	ak = c5
	goto as
g:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = a7
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a6
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ak
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	goto aA
at:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	al = dc
	goto au
av:
	m.StepsLeft = b - 1
	de = Fn10812(m, L, aj, ak)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		a6 = L
		a7 = 0
		goto g
	}
	am = de
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5222(m, am)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	dh = m.G1
	if dh == a5 {
		a6 = am
		a7 = a5
		goto g
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	a8 = c + 16
	ao = a8
	ap = a8
	goto I
J:
	aq = 0
	dw = m.G1
	if dw == 2 {
		goto aB
	}
	ar = 3269
	as = ao
	at = 3270
	O = ap
	a9 = aq
	ba = aq
aC:
	dH = m.G1
	if dH == 2 {
		goto aD
	}
	bb = aq
aE:
	dO = m.G1
	if dO == 0 {
		goto aF
	}
	av = a9
	aw = ba
aG:
	dQ = m.G1
	bd = 0
	if base.B2i32(dQ == bd)|base.B2i32(bb == bd) != 0 {
		goto aH
	}
	be = O
aI:
	dT = m.G1
	if dT == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d3 = m.G1
	if d3 == 1 {
		P = ao
		Q = ap
		R = i
		S = j
		T = 3
		goto b
	}
	bg = bf
	goto K
aB:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 24
	dA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(k)))
	dC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ar = dB
	as = dC
	at = dD
	O = dE
	a9 = dG
	ba = dF
	goto aC
aK:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = av
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 24
	bf = 0
	goto h
aD:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bb = dN
	goto aE
aF:
	dP = m.G0
	au = dP - 16
	m.G0 = au
	m.StepsLeft = b - 1
	bc = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bc
	av = bc
	aw = au
	goto aG
aH:
	m.StepsLeft = b - 1
	dR = Fn5265(m, av, ar, as, at, O)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto aK
	}
	be = dR
	goto aI
aJ:
	m.G0 = aw + 16
	bf = be
	goto h
M:
	m.G0 = c + 16432
	m.StepsLeft = b
	return bh
}
func Fn6436(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aT, aU, aV, aW, aX, x, aY, aZ, a0, a1, c, ab, y, E, a2 int32
	var a3, a4, a5, a6, a7, a8, f, a9, p, ba, F, G, z, A, bb, ac int32
	var H, bc, ad, bd, be, q, ae, af, d, I, bf, ag, bg, bh, bi, bj int32
	var ah, bk, ai, bl, bm, aj, ak, al, r, s, am, an, bn, k, bo, bp int32
	var bq, br, bs, l, bt, bu, bv, bw, bx, by, e, ao, J, ap, aq, ar int32
	var bz, bA, bB, bC, bD, bE, bF, as, bG, bH, bI, at, au, av, bJ, K int32
	var aw, L, bK, ax, ay, B, t, N, az, bL, bM, bN, O, bO, aA, bP int32
	var bQ, bR, aB, aC, bS, P, aD, bT, bU, bV, aE, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, n, b4, b5, b6, b7, b8, aF, Q, b9, aG, aH, aI, aJ int32
	var aK, ca, o, u, v, cb, cc, cd, aL, R, S, ce, cf, C, cg, ch int32
	var ci, T, U, V, cj, W, ck, cl, cm, cn, co, aM, cp, cq, aN, aO int32
	var cr, cs, ct, cu, cv, cw, cx, aP, cy, cz, X, aQ, Y, Z, cA, aR int32
	var cB, cC, cD, cE, cF, cG, cH, cI, aS, cJ, cK, cL, cM, cN, cO, aa int32
	var cP, cQ, cR, g, h, i, j, cS, cT, cU, cV, cW, cX, D, cY, cZ int32
	var c0 int32
	var c1 int64
	_ = c1
	w = 0
	aT = m.G1
	if aT == 2 {
		goto f
	}
	c = l0
	ab = w
	y = w
	E = w
g:
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	f = w
i:
	a9 = m.G1
	if a9 != 0 {
		goto j
	}
	p = base.B2i32(c == 0)
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	z = p
	A = y
m:
	bb = m.G1
	if z != 0 {
		goto n
	}
	ac = 1
o:
	H = 0
	bc = m.G1
	if base.B2i32(bc == H)|base.B2i32(f == H) != 0 {
		goto p
	}
	ad = H
q:
	if ad != 0 {
		goto r
	}
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	d = z
	I = A
u:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	bh = m.G1
	bi = m.G1
	if bi != 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, _consts[99]))
	ah = *(*int32)(unsafe.Add(a, uint32(bj+20)))
	bk = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if c == bk {
		goto y
	}
z:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aj
	ak = d + 84
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	r = ak
	s = al
	am = base.B2i32(al == aj)
A:
	if am != 0 {
		goto B
	}
	an = 1
C:
	if an != 0 {
		goto D
	}
	aJ = r
	aK = s
E:
	ca = m.G1
	if ca == 0 {
		goto F
	}
	o = aJ
	u = d
	v = aK
b:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
H:
	cd = m.G1
	if cd == 0 {
		goto I
	}
	aL = o
	R = u
	S = v
J:
	ce = m.G1
	if ce == 0 {
		goto K
	}
	C = aL
L:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	ci = m.G1
	if ci == 0 {
		goto O
	}
	T = C
	U = R
	V = S
P:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
R:
	cN = m.G1
	if cN == 0 {
		goto S
	}
	aa = T
T:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	cR = m.G1
	if cR == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 16
	aX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c = aY
	ab = aZ
	y = a0
	E = a1
	goto g
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = j
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = E
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	m.StepsLeft = b
	return 0
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	f = a8
	goto i
j:
	p = ab
	goto k
l:
	if p != 0 {
		o = c
		u = p
		v = y
		goto b
	}
	if c&3 != 0 {
		o = c
		u = p
		v = y
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = F & 2048
	if G != 0 {
		o = c
		u = F
		v = G
		goto b
	}
	z = base.B2i32(F&16415 != 16389)
	A = G
	goto m
n:
	ac = bb
	goto o
p:
	ad = ac
	goto q
r:
	m.StepsLeft = b - 1
	Fn9529(m, c)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		g = c
		h = z
		i = A
		j = 0
		goto a
	}
	goto s
t:
	q = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if q == 0 {
		aL = c
		R = q
		S = A
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q+8)))
	af = base.B2i32(ae < 0)
	if ae < 0 {
		T = c
		U = q
		V = af
		goto P
	}
	d = q
	I = af
	goto u
v:
	m.StepsLeft = b - 1
	c1 = Fn6547(m, d, 0, 0)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bg = m.G1
	if bg == ag {
		g = c
		h = d
		i = I
		j = ag
		goto a
	}
	goto w
x:
	r = c
	s = I
	am = E
	goto A
y:
	ai = ah + 12
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	bm = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bl - bm
	goto z
B:
	an = bh
	goto C
D:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(f == 2) != 0 {
		goto X
	}
Y:
	b8 = m.G1
	if b8 == 0 {
		goto Z
	}
	aH = r
	aI = s
aa:
	aJ = aH
	aK = aI
	goto E
X:
	k = 0
	bo = m.G1
	if bo == 2 {
		goto ab
	}
	e = s
	ao = k
	J = k
	ap = k
	aq = k
	ar = k
ac:
	bz = m.G1
	if bz == 2 {
		goto ad
	}
	as = k
ae:
	bG = m.G1
	if bG == 0 {
		goto af
	}
	K = ao
	aw = J
	L = ar
ag:
	bK = m.G1
	if bK == 0 {
		goto ah
	}
	ax = K
	ay = aw
	B = aq
ai:
	t = ax
	N = ay
	az = ap
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL == 0 {
		goto ak
	}
	O = az
al:
	bO = m.G1
	aA = 0
	if base.B2i32(bO == aA)|base.B2i32(as == aA) != 0 {
		goto am
	}
an:
	bQ = m.G1
	if bQ == 0 {
		goto ao
	}
c:
	bU = m.G1
	if bU == 0 {
		goto ap
	}
d:
	b7 = m.G1
	if b7 == 1 {
		g = r
		h = d
		i = s
		j = 2
		goto a
	}
	goto Y
ab:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 24
	bs = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+20))
	by = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = bt
	ao = by
	J = bu
	ap = bv
	aq = bw
	ar = bx
	goto ac
aq:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = L
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
	goto d
ad:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	as = bF
	goto ae
af:
	bH = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if bH != 0 {
		goto ar
	}
	au = J
as:
	av = e + 60
	bJ = *(*int32)(unsafe.Add(a, uint32(av)))
	K = base.B2i32(bJ <= 0)
	aw = au
	L = av
	goto ag
ar:
	bI = *(*int32)(unsafe.Add(a, uint32(e+16)))
	at = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn5812(m, bI, at)
	a = m.M
	b = m.StepsLeft
	au = at
	goto as
ah:
	if K != 0 {
		goto c
	}
	ax = 16
	ay = 0
	B = e + 48
	goto ai
ak:
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+t-16)))
	O = bN
	goto al
am:
	m.StepsLeft = b - 1
	Fn10470(m, O)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto aq
	}
	goto an
ao:
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	aB = bR + t
	aC = *(*int32)(unsafe.Add(a, uint32(aB-12)))
	bS = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.StepsLeft = b - 1
	Fn5812(m, aC, bS-aC)
	a = m.M
	b = m.StepsLeft
	P = N + 1
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	bT = base.B2i32(P < aD)
	if P < aD {
		t = t + 24
		N = P
		az = bT
		goto aj
	}
	goto c
ap:
	bV = *(*int32)(unsafe.Add(a, uint32(e+44)))
	aE = *(*int32)(unsafe.Add(a, uint32(e+32)))
	m.StepsLeft = b - 1
	Fn5812(m, aE, bV-aE)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(e+48)))
	bX = *(*int32)(unsafe.Add(a, uint32(e+56)))
	m.StepsLeft = b - 1
	Fn5812(m, bW, bX*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5812(m, e, 108)
	a = m.M
	b = m.StepsLeft
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	aF = d + 88
	Q = *(*int32)(unsafe.Add(a, uint32(aF)))
	if Q != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(d+100))) = 0
	aG = d + 92
	*(*int64)(unsafe.Add(a, uint32(aG))) = 0
	aH = aG
	aI = Q
	goto aa
at:
	b9 = *(*int32)(unsafe.Add(a, uint32(d+100)))
	m.StepsLeft = b - 1
	Fn5812(m, Q, b9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	goto au
F:
	m.StepsLeft = b
	return 1
G:
	m.StepsLeft = b - 1
	Fn5192(m, o)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		g = o
		h = u
		i = v
		j = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cf = *(*int32)(unsafe.Add(a, _consts[100]))
	C = cf
	goto L
M:
	m.StepsLeft = b - 1
	Fn5048(m, C, 25238196, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		g = C
		h = R
		i = S
		j = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	W = 0
	ck = m.G1
	if ck == 2 {
		goto av
	}
	aN = W
	aO = W
aw:
	cr = m.G1
	if cr == 2 {
		goto ax
	}
	aP = W
ay:
	cy = m.G1
	if cy == 0 {
		goto az
	}
	Y = aN
	Z = aO
aA:
	cA = m.G1
	aR = 0
	if base.B2i32(cA == aR)|base.B2i32(aP == aR) != 0 {
		goto aB
	}
aC:
	cC = m.G1
	if cC == 0 {
		goto aD
	}
e:
	cM = m.G1
	if cM == 1 {
		g = T
		h = U
		i = V
		j = 5
		goto a
	}
	goto R
av:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aM)))
	cq = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = cq
	aO = cp
	goto aw
aE:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = Z
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = Y
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	goto e
ax:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aP = cx
	goto ay
az:
	cz = m.G0
	X = cz - 16
	m.G0 = X
	m.StepsLeft = b - 1
	aQ = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aQ
	Y = aQ
	Z = X
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn10157(m, Y)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aE
	}
	goto aC
aD:
	m.G0 = Z + 16
	goto e
S:
	cO = *(*int32)(unsafe.Add(a, _consts[100]))
	aa = cO
	goto T
U:
	m.StepsLeft = b - 1
	Fn5048(m, aa, 27750608, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		g = aa
		h = U
		i = V
		j = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6525(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ax, ay, az, aA, aB, s, aC, aD, aE, aF, c, ac, ad, B, aG int32
	var aH, aI, aJ, aK, aL, aM, f, aN, ae, t, d, aO, H, I, o, u int32
	var aP, af, J, aQ, ag, aR, aS, p, aT, ah, C, g, q, aU, ai, aV int32
	var aj, aW, aX, aY, ak, D, al, am, aZ, a0, a1, an, a2, K, a3, ao int32
	var a4, E, L, N, a5, a6, a7, v, w, r, x, a8, a9, ba, ap, O int32
	var P, Q, bb, bc, F, bd, be, bf, R, S, T, U, bg, V, bh, bi int32
	var bj, bk, bl, aq, bm, bn, ar, as, bo, bp, bq, br, bs, bt, bu, at int32
	var bv, bw, W, au, X, Y, bx, av, by, bz, bA, bB, bC, bD, bE, bF int32
	var aw, bG, bH, bI, bJ, bK, bL, Z, bM, bN, bO, h, i, j, k, l int32
	var bP, bQ, bR, bS, bT, bU, y, bV, bW, bX int32
	var bY, e, bZ, G, b0, z, aa, ab, n int64
	_ = b0
	A = 0
	ax = m.G1
	if ax == 2 {
		goto d
	}
	c = l0
	ac = A
	ad = A
	B = A
	e = 0
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	f = A
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	t = ac
	d = ad
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	o = t
	u = B
k:
	aP = m.G1
	if o != 0 {
		goto l
	}
	af = 1
m:
	J = 0
	aQ = m.G1
	if base.B2i32(aQ == J)|base.B2i32(f == J) != 0 {
		goto n
	}
	ag = J
o:
	if ag != 0 {
		goto p
	}
q:
	aS = m.G1
	if aS == 0 {
		goto r
	}
	C = o
	g = d
	q = u
s:
	aU = m.G1
	if q != 0 {
		goto t
	}
	ai = 1
u:
	if ai != 0 {
		goto v
	}
w:
	aX = m.G1
	aY = m.G1
	if aY != 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+104)))
	D = ak
	al = base.B2i32(ak == 0)
y:
	if al != 0 {
		goto z
	}
	am = 1
A:
	if am != 0 {
		goto B
	}
C:
	a1 = m.G1
	if a1 == 0 {
		goto D
	}
	E = c
	L = D
	N = q
	G = e
E:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	a7 = m.G1
	if a7 == 0 {
		goto H
	}
	v = E
	w = L
	r = g
	x = N
	z = G
b:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	ap = v
	O = w
	P = r
	Q = x
	aa = z
L:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	F = ap
N:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	bf = m.G1
	if bf == 0 {
		goto Q
	}
	R = F
	S = O
	T = P
	U = Q
	ab = aa
R:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	bK = m.G1
	if bK == 0 {
		goto U
	}
	Z = R
V:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(f == 7) != 0 {
		goto W
	}
X:
	bO = m.G1
	if bO == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 24
	aB = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bY = *(*int64)(unsafe.Add(a, uint32(s)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aC
	ac = aF
	ad = aD
	B = aE
	e = bY
	goto e
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = l
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = n
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 24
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
	f = aM
	goto g
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	t = base.B2i32(ae == 0)
	d = ae
	goto i
j:
	if t != 0 {
		v = c
		w = t
		r = d
		x = B
		z = e
		goto b
	}
	if d&3 != 0 {
		v = c
		w = t
		r = d
		x = B
		z = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = H & 2048
	if I != 0 {
		v = c
		w = H
		r = d
		x = I
		z = e
		goto b
	}
	o = base.B2i32(H&16415 != 16389)
	u = I
	goto k
l:
	af = aP
	goto m
n:
	ag = af
	goto o
p:
	m.StepsLeft = b - 1
	Fn9529(m, d)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		h = c
		i = o
		j = d
		k = u
		n = e
		l = 0
		goto a
	}
	goto q
r:
	p = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if p == 0 {
		ap = c
		O = o
		P = p
		Q = u
		aa = e
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if aT < 0 {
		R = c
		S = o
		T = p
		U = u
		ab = e
		goto R
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p+84)))
	C = ah
	g = p
	q = base.B2i32(ah == 0)
	goto s
t:
	ai = aU
	goto u
v:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 1) != 0 {
		goto Z
	}
aa:
	goto w
Z:
	m.StepsLeft = b - 1
	Fn10486(m, C)
	a = m.M
	b = m.StepsLeft
	aj = 1
	aW = m.G1
	if aW == aj {
		h = c
		i = C
		j = g
		k = q
		n = e
		l = aj
		goto a
	}
	goto aa
x:
	D = C
	al = q
	goto y
z:
	am = aX
	goto A
B:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(f == 2) != 0 {
		goto ab
	}
ac:
	goto C
ab:
	m.StepsLeft = b - 1
	Fn10486(m, D)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		h = c
		i = D
		j = g
		k = q
		n = e
		l = 2
		goto a
	}
	goto ac
D:
	an = g + 116
	a2 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a2 & -32513
	K = g + 12
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	ao = a3&-4101 | 4
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	bZ = *(*int64)(unsafe.Add(a, uint32(c+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = a4
	L = K
	N = ao
	G = bZ
	goto E
F:
	m.StepsLeft = b - 1
	b0 = Fn6547(m, g, G, E)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		h = E
		i = L
		j = g
		k = N
		n = G
		l = 3
		goto a
	}
	goto G
H:
	m.StepsLeft = b
	return 2
I:
	m.StepsLeft = b - 1
	Fn5192(m, r)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		h = v
		i = w
		j = r
		k = x
		n = z
		l = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bc = *(*int32)(unsafe.Add(a, _consts[100]))
	F = bc
	goto N
O:
	m.StepsLeft = b - 1
	Fn5048(m, F, 25238196, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		h = F
		i = O
		j = P
		k = Q
		n = aa
		l = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	V = 0
	bh = m.G1
	if bh == 2 {
		goto ad
	}
	ar = V
	as = V
ae:
	bo = m.G1
	if bo == 2 {
		goto af
	}
	at = V
ag:
	bv = m.G1
	if bv == 0 {
		goto ah
	}
	X = ar
	Y = as
ai:
	bx = m.G1
	av = 0
	if base.B2i32(bx == av)|base.B2i32(at == av) != 0 {
		goto aj
	}
ak:
	bz = m.G1
	if bz == 0 {
		goto al
	}
c:
	bJ = m.G1
	if bJ == 1 {
		h = R
		i = S
		j = T
		k = U
		n = ab
		l = 6
		goto a
	}
	goto T
ad:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(aq)))
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = bn
	as = bm
	goto ae
am:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = Y
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = X
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	goto c
af:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	at = bu
	goto ag
ah:
	bw = m.G0
	W = bw - 16
	m.G0 = W
	m.StepsLeft = b - 1
	au = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = au
	X = au
	Y = W
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn10157(m, X)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto am
	}
	goto ak
al:
	m.G0 = Y + 16
	goto c
U:
	bL = *(*int32)(unsafe.Add(a, _consts[100]))
	Z = bL
	goto V
W:
	m.StepsLeft = b - 1
	Fn5048(m, Z, 27750608, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		h = Z
		i = S
		j = T
		k = U
		n = ab
		l = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, a0, a1, a2, a3, a4, r, a5, a6, a7, a8, a9, ba, ah, w, c int32
	var D, e, ai, bb, bc, bd, be, bf, bg, bh, d, bi, bj, R, aj, l int32
	var S, x, bk, y, ak, bl, bm, al, am, bn, bo, bp, bq, br, bs, bt int32
	var f, bu, bv, bw, bx, by, bz, bA, an, bB, ao, bC, bD, bE, ap, bF int32
	var bG, aq, ar, bH, bI, bJ, bK, bL, bM, as, bN, bO, bP, bQ, bR, at int32
	var bS, z, bT, E, bU, bV, bW, au, bX, av, aw, bY, bZ, ax, F, A int32
	var b0, n, B, b1, G, b2, H, b3, T, b4, b5, b6, b7, b8, ay, b9 int32
	var ca, I, az, cb, cc, cd, ce, cf, cg, ch, aA, ci, aB, o, aC, cj int32
	var ck, cl, aD, cm, cn, U, co, aE, cp, cq, cr, cs, ct, cu, cv, aF int32
	var cw, cx, cy, aG, cz, aH, aI, cA, aJ, V, W, cB, cC, cD, aK, X int32
	var p, s, cE, J, cF, cG, cH, cI, K, C, cJ, cK, cL, t, cM, Y int32
	var cN, cO, cP, cQ, cR, L, cS, cT, cU, cV, Z, aa, aL, aM, cW, cX int32
	var cY, cZ, c0, c1, c2, aN, c3, c4, N, u, c5, q, c6, c7, c8, c9 int32
	var da, db, aO, dc, dd, ab, de, aP, df, ac, dg, O, ad, ae, af, dh int32
	var aQ, aR, di, dj, dk, dl, dm, dn, do, dp, P, dq, dr, ds, dt, du int32
	var dv, aS, aT, dw, aU, dx, dy, dz, dA, dB, dC, dD, aV, dE, dF, dG int32
	var dH, dI, dJ, dK, aW, dL, dM, ag, dN, aX, aY, dO, dP, dQ, dR, dS int32
	var dT, dU, aZ, dV, dW, dX, dY, dZ, d0, d1, d2, g, h, i, j, k int32
	var d3, d4, d5, d6, d7, d8, v, d9, ea, eb int32
	Q = 0
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	ah = l0
	w = l1
	c = l2
	D = l3
	e = l4
	ai = Q
k:
	bb = m.G1
	if bb == 2 {
		goto l
	}
	d = Q
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	l = ah
	S = Q
	x = ai
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	y = D
	ak = S
q:
	bl = m.G1
	if ak&base.B2i32(bl == 0) != 0 {
		F = y
		A = x
		goto c
	}
	bm = m.G1
	al = 0
	if base.B2i32(bm == al)|base.B2i32(d == al) != 0 {
		goto r
	}
	z = x
s:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	E = y
u:
	bU = m.G1
	if bU|E != 0 {
		goto v
	}
	aw = c >> 1
w:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	ax = z
y:
	F = aw
	A = ax
c:
	b0 = m.G1
	if b0 == 0 {
		goto z
	}
	n = F
	B = A
A:
	b1 = m.G1
	if b1 != 0 {
		goto B
	}
	G = base.B2i32(c == 2)
C:
	b2 = m.G1
	if b2 == 0 {
		goto D
	}
	H = G
E:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
	aH = H
G:
	aI = aH
H:
	cA = m.G1
	if cA == 0 {
		goto I
	}
	W = aI
J:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
	aK = n
L:
	X = W
	p = aK
	s = B
d:
	cE = m.G1
	if cE != 0 {
		goto M
	}
	J = l + 12
N:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 4) != 0 {
		goto O
	}
P:
	cH = m.G1
	if cH == 0 {
		goto Q
	}
	K = J
	C = e
R:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 5) != 0 {
		goto S
	}
	t = K
T:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
V:
	du = m.G1
	dv = m.G1
	if dv != 0 {
		goto W
	}
	aS = base.B2i32(t != 2)
X:
	if aS != 0 {
		goto Y
	}
	aT = 1
Z:
	if aT != 0 {
		goto aa
	}
ab:
	d2 = m.G1
	if d2 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 24
	a4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ah = a5
	w = a6
	c = a7
	D = a8
	e = a9
	ai = ba
	goto k
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = k
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = j
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 24
	m.StepsLeft = b
	return 0
l:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	d = bh
	goto m
n:
	bj = m.G0
	R = bj - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = c
	aj = 2
	l = R
	S = base.B2i32(D != aj)
	x = aj
	goto o
p:
	if S != 0 {
		n = D
		B = x
		goto A
	}
	y = -1
	ak = base.B2i32(c == 2)
	goto q
r:
	am = 0
	bn = m.G1
	if bn == 2 {
		goto ad
	}
	f = c
ae:
	bu = m.G1
	if bu == 2 {
		goto af
	}
	an = am
ag:
	bB = m.G1
	if bB != 0 {
		goto ah
	}
	ao = base.B2i32(f == 0)
ai:
	bC = m.G1
	if bC == 0 {
		goto aj
	}
ak:
	bE = m.G1
	ap = 0
	if base.B2i32(bE == ap)|base.B2i32(an == ap) != 0 {
		goto al
	}
	aq = f
am:
	ar = aq
an:
	bH = m.G1
	if bH == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bS = m.G1
	if bS == 1 {
		g = c
		h = y
		i = e
		j = x
		k = 0
		goto a
	}
	z = at
	goto s
ad:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	f = bt
	goto ae
ap:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + as
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = f
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + as
	at = 0
	goto e
af:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	an = bA
	goto ag
ah:
	ao = am
	goto ai
aj:
	if ao != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if bD&31 == 5 {
		ar = f
		goto an
	}
f:
	goto ak
al:
	m.StepsLeft = b - 1
	bF = Fn7637(m, f, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto ap
	}
	aq = bF
	goto am
ao:
	at = ar
	goto e
t:
	if z != 2 {
		F = y
		A = z
		goto c
	}
	E = base.B2i32(c&1 == 0)
	goto u
v:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 1) != 0 {
		goto aq
	}
	av = E
ar:
	aw = av
	goto w
aq:
	m.StepsLeft = b - 1
	bW = Fn7419(m, c)
	a = m.M
	b = m.StepsLeft
	au = 1
	bX = m.G1
	if bX == au {
		g = c
		h = E
		i = e
		j = z
		k = au
		goto a
	}
	av = bW
	goto ar
x:
	bZ = *(*int32)(unsafe.Add(a, _consts[101]))
	ax = bZ
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	X = c
	p = F
	s = A
	goto d
B:
	G = c
	goto C
D:
	if G != 0 {
		aI = G
		goto H
	}
	H = l + 12
	goto E
F:
	T = 0
	b4 = m.G1
	if b4 == 2 {
		goto as
	}
	I = H
	az = T
at:
	cb = m.G1
	if cb == 2 {
		goto au
	}
	aA = T
av:
	ci = m.G1
	if ci == 0 {
		goto aw
	}
	o = az
	aC = T
ax:
	cj = m.G1
	if cj == 0 {
		goto ay
	}
az:
	cl = m.G1
	aD = 0
	if base.B2i32(cl == aD)|base.B2i32(aA == aD) != 0 {
		goto aA
	}
	U = o
aB:
	co = m.G1
	if co == 0 {
		goto aC
	}
aD:
	aE = U
aE:
	cp = m.G1
	if cp == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cz = m.G1
	if cz == 1 {
		g = H
		h = n
		i = e
		j = B
		k = 2
		goto a
	}
	aH = aG
	goto G
as:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 8
	b8 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	ca = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	I = b9
	az = ca
	goto at
aG:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = I
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = o
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
	aG = 0
	goto g
au:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aA = ch
	goto av
aw:
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	o = aB
	aC = base.B2i32(aB == 0)
	goto ax
ay:
	if aC != 0 {
		goto h
	}
	if o&3 != 0 {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o)))
	if ck&31 == 5 {
		aE = o
		goto aE
	}
h:
	goto az
aA:
	m.StepsLeft = b - 1
	cm = Fn7634(m, o, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto aG
	}
	U = cm
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(I))) = U
	goto aD
aF:
	aG = aE
	goto g
I:
	aJ = 0
	V = base.B2i32(n&1 == aJ)
	if V != aJ {
		W = V
		goto J
	}
	X = V
	p = n >> 1
	s = B
	goto d
K:
	m.StepsLeft = b - 1
	cC = Fn7419(m, n)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		g = W
		h = n
		i = e
		j = B
		k = 3
		goto a
	}
	aK = cC
	goto L
M:
	J = X
	goto N
O:
	m.StepsLeft = b - 1
	Fn6522(m, J, w)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		g = J
		h = p
		i = e
		j = s
		k = 4
		goto a
	}
	goto P
Q:
	cI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	K = cI
	C = base.B2i32(e&-3 != 0)
	goto R
S:
	m.StepsLeft = b - 1
	cK = Fn6300(m, K, p, C, w)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		g = K
		h = p
		i = C
		j = s
		k = 5
		goto a
	}
	t = cK
	goto T
U:
	Y = 0
	cN = m.G1
	if cN == 2 {
		goto aH
	}
	Z = t
	aa = 1
	aL = Y
	aM = Y
aI:
	cW = m.G1
	if cW == 2 {
		goto aJ
	}
	aN = Y
aK:
	c3 = m.G1
	if c3 == 0 {
		goto aL
	}
	ad = aa
	ae = aL
	af = aM
aM:
	dh = m.G1
	aQ = 0
	if base.B2i32(dh == aQ)|base.B2i32(aN == aQ) != 0 {
		goto aN
	}
aO:
	dj = m.G1
	if dj == 0 {
		goto aP
	}
i:
	dt = m.G1
	if dt == 1 {
		g = t
		h = p
		i = C
		j = s
		k = 6
		goto a
	}
	goto V
aH:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 16
	cR = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(L)))
	cT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Z = cS
	aa = cT
	aL = cV
	aM = cU
	goto aI
aQ:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = aR
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Z
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ae
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	goto i
aJ:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aN = c2
	goto aK
aL:
	c4 = m.G0
	N = c4 - 16
	m.G0 = N
	u = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = u
	c5 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = u
	q = c5 + aa*28
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if c6 != 0 {
		goto aS
	}
aT:
	c8 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if c9&2147418113 == 1717960705 {
		goto aU
	}
	aO = q + 28
	dc = *(*int32)(unsafe.Add(a, uint32(u)))
	dd = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if uint32(aO) < uint32(dc+dd<<2) {
		q = aO
		goto aR
	}
	O = 0
b:
	ad = O
	ae = u
	af = N
	goto aM
aV:
	ab = *(*int32)(unsafe.Add(a, uint32(q+16)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if de&2 != 0 {
		O = ab
		goto b
	}
	aP = ab
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = *(*int32)(unsafe.Add(a, uint32(aP-4)))
	ac = df & -4
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if dg&2 == 0 {
		aP = ac
		goto aW
	}
	O = ac
	goto b
aS:
	c7 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if c7 != 0 {
		goto aV
	}
	goto aT
aU:
	da = *(*int32)(unsafe.Add(a, uint32(q+8)))
	db = *(*int32)(unsafe.Add(a, uint32(da+4)))
	O = db
	goto b
aN:
	aR = 0
	m.StepsLeft = b - 1
	Fn10887(m, ae, ad, aR, Z)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aQ
	}
	goto aO
aP:
	m.G0 = af + 16
	goto i
W:
	aS = w
	goto X
Y:
	aT = du
	goto Z
aa:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 7) != 0 {
		goto aX
	}
aY:
	d1 = m.G1
	if d1 == 0 {
		goto aZ
	}
	goto ab
aX:
	aU = 0
	dx = m.G1
	if dx == 2 {
		goto a0
	}
	aV = aU
a1:
	dE = m.G1
	if dE == 2 {
		goto a2
	}
	aW = aU
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
	ag = aV
a5:
	dN = m.G1
	aX = 0
	if base.B2i32(dN == aX)|base.B2i32(aW == aX) != 0 {
		goto a6
	}
a7:
	dP = m.G1
	if dP == 0 {
		goto a8
	}
a9:
	d0 = m.G1
	if d0 == 1 {
		g = t
		h = p
		i = C
		j = s
		k = 7
		goto a
	}
	goto aY
a0:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	aV = dD
	goto a1
ba:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aY
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + aZ
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = ag
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + aZ
	goto a9
a2:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aW = dK
	goto a3
a4:
	dM = *(*int32)(unsafe.Add(a, _consts[11]))
	ag = dM
	goto a5
a6:
	aY = 0
	m.StepsLeft = b - 1
	Fn5048(m, ag, 25292633, aY)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto ba
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.G0 = l + 16
	m.StepsLeft = b
	return t
}
func Fn6621(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bw, bx, by, bz, bA, q, bB, bC, bD, bE, bF, bG, c, z, aS int32
	var aT, A, B, bH, bI, bJ, bK, bL, bM, bN, e, bO, bP, aU, r, C int32
	var bQ, bR, aV, aW, ah, L, g, bS, D, aX, ai, aj, ak, bT, aY, bU int32
	var bV, aZ, a0, bW, a1, bX, a2, h, N, f, bY, bZ, a3, b0, O, b1 int32
	var a4, al, b2, P, b3, b4, b5, b6, b7, Q, b8, b9, ca, cb, R, am int32
	var a5, an, cc, cd, ce, cf, cg, ch, ci, S, cj, ck, T, cl, a6, ao int32
	var s, t, u, cm, d, cn, a7, a8, U, E, V, ap, co, W, aq, ar int32
	var cp, a9, cq, cr, as, cs, ba, ct, X, cu, at, bb, bc, au, bd, be int32
	var bf, cv, bg, av, aw, ax, cw, cx, Y, cy, bh, cz, cA, F, Z, aa int32
	var ab, cB, cC, cD, ay, az, aA, aB, aC, cE, cF, cG, cH, cI, cJ, ac int32
	var cK, cL, cM, bi, cN, G, cO, ad, ae, aD, aE, cP, aF, cQ, cR, cS int32
	var cT, cU, v, cV, cW, cX, cY, cZ, c0, aG, aH, aI, af, bj, bk, c1 int32
	var c2, c3, c4, c5, c6, c7, bl, c8, c9, aJ, bm, aK, aL, da, bn, db int32
	var dc, bo, dd, de, df, dg, dh, di, dj, w, dk, dl, dm, bp, dn, aM int32
	var do, x, H, I, J, K, dp, dq, dr, bq, aN, aO, aP, aQ, ds, dt int32
	var ag, du, dv, dw, br, bs, bt, bu, bv, dx, dy, aR, dz, dA, dB, i int32
	var j, k, l, n, o, dC, dD, dE, dF, dG, dH, y, dI, dJ, dK int32
	p = 0
	bw = m.G1
	if bw == 2 {
		goto g
	}
	c = l0
	z = p
	aS = p
	aT = p
	A = p
	B = p
h:
	bH = m.G1
	if bH == 2 {
		goto i
	}
	e = p
j:
	bO = m.G1
	if bO == 0 {
		goto k
	}
	r = aS
	C = aT
l:
	bQ = m.G1
	if bQ == 0 {
		goto m
	}
	ah = z
	L = r
	g = A
n:
	bS = m.G1
	if bS == 0 {
		goto o
	}
	aj = ah
	ak = B
p:
	bT = m.G1
	aY = 0
	if base.B2i32(bT == aY)|base.B2i32(e == aY) != 0 {
		goto q
	}
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	aZ = aj
	a0 = ak
t:
	bW = m.G1
	if bW == 0 {
		goto u
	}
	h = aZ
	N = L
	f = a0
v:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	O = N
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	al = O
z:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	G = al
B:
	cO = m.G1
	if cO == 0 {
		goto C
	}
	aD = h
	aE = g
D:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	aM = c
F:
	do = m.G1
	if do == 0 {
		goto G
	}
	x = aM
	H = aD
	I = G
	J = aE
	K = f
b:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	dr = m.G1
	if dr == 0 {
		goto J
	}
	bq = x
	aN = H
	aO = I
	aP = J
	aQ = K
K:
	ds = m.G1
	if ds == 0 {
		goto L
	}
	ag = bq
M:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	dw = m.G1
	if dw == 0 {
		goto P
	}
	br = ag
	bs = aN
	bt = aO
	bu = aP
	bv = aQ
Q:
	dx = m.G1
	if dx == 0 {
		goto R
	}
	aR = br
S:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	dB = m.G1
	if dB == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 24
	bA = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = bB
	z = bG
	aS = bF
	aT = bC
	A = bD
	B = bE
	goto h
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = o
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 24
	m.StepsLeft = b
	return 0
i:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	e = bN
	goto j
k:
	bP = m.G0
	aU = bP - 16
	m.G0 = aU
	r = base.B2i32(c == 0)
	C = aU
	goto l
m:
	if r != 0 {
		x = c
		H = z
		I = r
		J = A
		K = B
		goto b
	}
	if c&3 != 0 {
		x = c
		H = z
		I = r
		J = A
		K = B
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if bR&31 != 12 {
		x = c
		H = z
		I = r
		J = A
		K = B
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aW = aV & -2
	ah = aW
	L = aW
	g = aV
	goto n
o:
	D = ah
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = base.B2i32(D == 27750832)
	if D == 27750832 {
		aZ = D
		a0 = aX
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if ai != 0 {
		D = ai
		goto W
	}
	aj = ai
	ak = aX
	goto p
q:
	m.StepsLeft = b - 1
	Fn5088(m, L, 27750832)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		i = c
		j = aj
		k = L
		l = g
		n = ak
		o = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a1 = c + 20
	if g&1 != 0 {
		goto X
	}
	bX = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = bX
Y:
	h = a2
	N = C + 8
	f = C + 12
	goto v
X:
	a2 = a1
	goto Y
w:
	m.StepsLeft = b - 1
	bZ = Fn6609(m, h, f, N)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	b0 = m.G1
	if b0 == a3 {
		i = c
		j = h
		k = N
		l = g
		n = f
		o = a3
		goto a
	}
	O = bZ
	goto x
y:
	a4 = base.B2i32(O == 0)
	if O == 0 {
		bq = c
		aN = h
		aO = a4
		aP = g
		aQ = f
		goto K
	}
	al = a4
	goto z
A:
	P = 0
	b3 = m.G1
	if b3 == 2 {
		goto Z
	}
	R = h
	am = P
	a5 = P
	an = P
aa:
	cc = m.G1
	if cc == 2 {
		goto ab
	}
	S = P
ac:
	cj = m.G1
	if cj == 0 {
		goto ad
	}
	T = a5
ae:
	cl = m.G1
	if T != 0 {
		goto af
	}
	a6 = 1
ag:
	if a6 != 0 {
		goto ah
	}
	au = R
	bd = am
	be = T
	bf = an
ai:
	cv = m.G1
	if cv == 0 {
		goto aj
	}
	bg = au
	av = bd
	aw = be
	ax = bf
ak:
	cw = m.G1
	if cw == 0 {
		goto al
	}
	Y = bg
am:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(S == 1) != 0 {
		goto an
	}
ao:
	cA = m.G1
	if cA == 0 {
		goto ap
	}
	F = Y
	Z = av
	aa = aw
	ab = ax
c:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(S == 2) != 0 {
		goto aq
	}
ar:
	cD = m.G1
	if cD == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cN = m.G1
	if cN == 1 {
		i = c
		j = h
		k = al
		l = g
		n = f
		o = 2
		goto a
	}
	G = bi
	goto B
Z:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = b8
	am = cb
	a5 = b9
	an = ca
	goto aa
d:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aC
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ay
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = az
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	bi = 0
	goto e
ab:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	S = ci
	goto ac
ad:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(R+9))))
	T = base.B2i32(ck&2 == 0)
	goto ae
af:
	a6 = cl
	goto ag
ah:
	ao = R
	s = am
	t = T
	u = an
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = m.G1
	if cm == 0 {
		goto au
	}
	U = ao
	E = s
	V = t
	ap = u
av:
	co = m.G1
	if co == 0 {
		goto aw
	}
	ar = ap
ax:
	cp = m.G1
	a9 = 0
	if base.B2i32(cp == a9)|base.B2i32(S == a9) != 0 {
		goto ay
	}
az:
	cr = m.G1
	if cr == 0 {
		goto aA
	}
	as = ar
aB:
	cs = m.G1
	if cs == 0 {
		goto aC
	}
	bb = U
	bc = V
aD:
	au = bb
	bd = E
	be = bc
	bf = as
	goto ai
au:
	d = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if d == 2 {
		bg = d
		av = s
		aw = t
		ax = u
		goto ak
	}
	if d == 0 {
		F = d
		Z = s
		aa = t
		ab = u
		goto c
	}
	if d&3 != 0 {
		F = d
		Z = s
		aa = t
		ab = u
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if cn&31 != 12 {
		F = d
		Z = s
		aa = t
		ab = u
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	a8 = a7 & -2
	U = d
	E = a7
	V = a8
	ap = a8
	goto av
aw:
	W = ap
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 27750832 {
		as = W
		goto aB
	}
	aq = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if aq != 0 {
		W = aq
		goto aE
	}
	ar = aq
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5088(m, V, 27750832)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		ay = U
		az = E
		aA = V
		aB = ar
		aC = 0
		goto d
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	ba = U + 20
	if E&1 == 0 {
		goto aF
	}
	X = ba
aG:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(X+9))))
	at = cu & 2
	if at != 0 {
		ao = X
		s = E
		t = at
		u = as
		goto at
	}
	bb = X
	bc = at
	goto aD
aF:
	ct = *(*int32)(unsafe.Add(a, uint32(ba)))
	X = ct
	goto aG
aj:
	bi = au
	goto e
al:
	cx = *(*int32)(unsafe.Add(a, _consts[102]))
	Y = cx
	goto am
an:
	m.StepsLeft = b - 1
	Fn5048(m, Y, 25376721, 0)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cz = m.G1
	if cz == bh {
		ay = Y
		az = av
		aA = aw
		aB = ax
		aC = bh
		goto d
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	Fn5089(m, F, 25218823)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		ay = F
		az = Z
		aA = aa
		aB = ab
		aC = 2
		goto d
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ad = G + 16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == -1 {
		br = c
		bs = ad
		bt = G
		bu = ae
		bv = f
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae + 1
	aD = ad
	aE = ae
	goto D
E:
	aF = 0
	cQ = m.G1
	if cQ == 2 {
		goto aH
	}
	aG = 461
	aH = c
	aI = 3317
	af = c
	bj = aF
	bk = aF
aI:
	c1 = m.G1
	if c1 == 2 {
		goto aJ
	}
	bl = aF
aK:
	c8 = m.G1
	if c8 == 0 {
		goto aL
	}
	aK = bj
	aL = bk
aM:
	da = m.G1
	bn = 0
	if base.B2i32(da == bn)|base.B2i32(bl == bn) != 0 {
		goto aN
	}
	bo = af
aO:
	dd = m.G1
	if dd == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dn = m.G1
	if dn == 1 {
		i = c
		j = aD
		k = G
		l = aE
		n = f
		o = 3
		goto a
	}
	aM = bp
	goto F
aH:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 24
	cU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	cW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aG = cV
	aH = cW
	aI = cX
	af = cY
	bj = c0
	bk = cZ
	goto aI
aQ:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aK
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	bp = 0
	goto f
aJ:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bl = c7
	goto aK
aL:
	c9 = m.G0
	aJ = c9 - 16
	m.G0 = aJ
	m.StepsLeft = b - 1
	bm = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bm
	aK = bm
	aL = aJ
	goto aM
aN:
	m.StepsLeft = b - 1
	db = Fn5265(m, aK, aG, aH, aI, af)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto aQ
	}
	bo = db
	goto aO
aP:
	m.G0 = aL + 16
	bp = bo
	goto f
G:
	m.G0 = C + 16
	m.StepsLeft = b
	return aM
H:
	m.StepsLeft = b - 1
	Fn5089(m, x, 25218823)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		i = x
		j = H
		k = I
		l = J
		n = K
		o = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dt = *(*int32)(unsafe.Add(a, _consts[102]))
	ag = dt
	goto M
N:
	m.StepsLeft = b - 1
	Fn5048(m, ag, 25376910, 0)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		i = ag
		j = aN
		k = aO
		l = aP
		n = aQ
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dy = *(*int32)(unsafe.Add(a, _consts[103]))
	aR = dy
	goto S
T:
	m.StepsLeft = b - 1
	Fn5048(m, aR, 25375629, 0)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		i = aR
		j = bs
		k = bt
		l = bu
		n = bv
		o = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6623(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bH, bI, bJ, bK, bL, u, bM, bN, bO, bP, bQ, d, v, aK, w int32
	var aL, bR, bS, bT, bU, bV, bW, bX, g, bY, bZ, aM, i, x, b0, b1 int32
	var aN, aO, ag, y, z, b2, J, ah, ai, b3, aP, b4, b5, aQ, b6, aR int32
	var b7, j, b8, K, aS, e, aj, L, b9, N, ca, cb, cc, cd, ce, O int32
	var cf, cg, ch, ci, P, ak, aT, al, cj, ck, cl, cm, cn, co, cp, Q int32
	var cq, cr, R, cs, aU, am, k, l, n, ct, f, cu, aV, aW, S, A int32
	var T, an, cv, U, ao, ap, cw, aX, cx, cy, aq, cz, aY, cA, V, cB int32
	var ar, aZ, a0, as, a1, a2, a3, cC, a4, at, au, av, cD, cE, W, cF int32
	var a5, cG, cH, B, X, Y, Z, cI, cJ, cK, aw, ax, ay, az, aA, cL int32
	var cM, cN, cO, cP, cQ, aa, cR, cS, cT, a6, a7, cU, ab, cV, ac, cW int32
	var cX, cY, cZ, c0, a8, c1, c2, c, a9, c3, c4, c5, c6, c7, c8, c9 int32
	var aB, da, ba, bb, aC, C, bc, db, bd, be, dc, h, dd, bf, bg, bh int32
	var de, bi, df, dg, dh, bj, aD, ad, di, bk, dj, dk, bl, D, E, dl int32
	var bm, bn, dm, dn, aE, do, bo, dp, dq, bp, bq, br, dr, ds, dt, du int32
	var dv, dw, bs, dx, dy, dz, dA, dB, bt, bu, bv, dC, bw, bx, dD, dE int32
	var by, F, G, H, dF, dG, dH, aF, aG, aH, dI, dJ, ae, dK, dL, dM int32
	var bz, bA, bB, aI, dN, dO, dP, dQ, dR, dS, dT, bC, dU, dV, aJ, af int32
	var dW, dX, dY, dZ, d0, d1, d2, bD, d3, d4, bE, d5, bF, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, bG, ee, ef, eg, eh, ei, o, p, q, r, s int32
	var ej, ek, el, em, en, eo, I, ep, eq, er int32
	_ = dh
	t = 0
	bH = m.G1
	if bH == 2 {
		goto k
	}
	d = l0
	v = t
	aK = t
	w = t
	aL = t
l:
	bR = m.G1
	if bR == 2 {
		goto m
	}
	g = t
n:
	bY = m.G1
	if bY == 0 {
		goto o
	}
	i = aK
	x = aL
p:
	b0 = m.G1
	if b0 == 0 {
		goto q
	}
	ag = v
	y = i
	z = w
r:
	b2 = m.G1
	if b2 == 0 {
		goto s
	}
	ai = ag
t:
	b3 = m.G1
	aP = 0
	if base.B2i32(b3 == aP)|base.B2i32(g == aP) != 0 {
		goto u
	}
v:
	b5 = m.G1
	if b5 == 0 {
		goto w
	}
	aQ = ai
x:
	b6 = m.G1
	if b6 == 0 {
		goto y
	}
	e = aQ
	aj = y
	L = z
z:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	ab = aj
B:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	dB = m.G1
	if dB == 0 {
		goto E
	}
	F = e
	G = ab
	H = L
c:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	dH = m.G1
	if dH == 0 {
		goto H
	}
	aF = F
	aG = G
	aH = H
I:
	dI = m.G1
	if dI == 0 {
		goto J
	}
	ae = d
K:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	dM = m.G1
	if dM == 0 {
		goto N
	}
	bz = ae
	bA = aF
	bB = aG
	aI = aH
O:
	dN = m.G1
	if dN == 0 {
		goto P
	}
Q:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	ei = m.G1
	if ei == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 20
	bL = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = bM
	v = bQ
	aK = bP
	w = bN
	aL = bO
	goto l
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = s
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(I))) = o
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = x
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 20
	m.StepsLeft = b
	return 0
m:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	g = bX
	goto n
o:
	bZ = m.G0
	aM = bZ - 16
	m.G0 = aM
	i = base.B2i32(d == 0)
	x = aM
	goto p
q:
	if i != 0 {
		F = v
		G = i
		H = w
		goto c
	}
	if d&3 != 0 {
		F = v
		G = i
		H = w
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1&31 != 12 {
		F = v
		G = i
		H = w
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aO = aN & -2
	ag = aO
	y = aO
	z = aN
	goto r
s:
	J = ag
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 27750832 {
		aQ = J
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if ah != 0 {
		J = ah
		goto U
	}
	ai = ah
	goto t
u:
	m.StepsLeft = b - 1
	Fn5088(m, y, 27750832)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		o = d
		p = ai
		q = y
		r = z
		s = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aR = d + 20
	if z&1 == 0 {
		goto V
	}
	j = aR
W:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if b8&2 != 0 {
		aF = j
		aG = y
		aH = z
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(j+16)))
	aS = base.B2i32(K != 1)
	if K != 1 {
		bz = d
		bA = j
		bB = aS
		aI = K
		goto O
	}
	e = j
	aj = aS
	L = K
	goto z
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	j = b7
	goto W
A:
	N = 0
	ca = m.G1
	if ca == 2 {
		goto X
	}
	P = e
	ak = N
	aT = N
	al = N
Y:
	cj = m.G1
	if cj == 2 {
		goto Z
	}
	Q = N
aa:
	cq = m.G1
	if cq == 0 {
		goto ab
	}
	R = aT
ac:
	cs = m.G1
	if R != 0 {
		goto ad
	}
	aU = 1
ae:
	if aU != 0 {
		goto af
	}
	as = P
	a1 = ak
	a2 = R
	a3 = al
ag:
	cC = m.G1
	if cC == 0 {
		goto ah
	}
	a4 = as
	at = a1
	au = a2
	av = a3
ai:
	cD = m.G1
	if cD == 0 {
		goto aj
	}
	W = a4
ak:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(Q == 1) != 0 {
		goto al
	}
am:
	cH = m.G1
	if cH == 0 {
		goto an
	}
	B = W
	X = at
	Y = au
	Z = av
d:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(Q == 2) != 0 {
		goto ao
	}
ap:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a7 = 1
	cU = m.G1
	if cU == a7 {
		o = d
		p = e
		q = aj
		r = L
		s = a7
		goto a
	}
	ab = a6
	goto B
X:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(O)))
	cg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = cf
	ak = ci
	aT = cg
	al = ch
	goto Y
e:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aA
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ax
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
	a6 = 0
	goto g
Z:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	Q = cp
	goto aa
ab:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(P+9))))
	R = base.B2i32(cr&2 == 0)
	goto ac
ad:
	aU = cs
	goto ae
af:
	am = P
	k = ak
	l = R
	n = al
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = m.G1
	if ct == 0 {
		goto as
	}
	S = am
	A = k
	T = l
	an = n
at:
	cv = m.G1
	if cv == 0 {
		goto au
	}
	ap = an
av:
	cw = m.G1
	aX = 0
	if base.B2i32(cw == aX)|base.B2i32(Q == aX) != 0 {
		goto aw
	}
ax:
	cy = m.G1
	if cy == 0 {
		goto ay
	}
	aq = ap
az:
	cz = m.G1
	if cz == 0 {
		goto aA
	}
	aZ = S
	a0 = T
aB:
	as = aZ
	a1 = A
	a2 = a0
	a3 = aq
	goto ag
as:
	f = *(*int32)(unsafe.Add(a, uint32(am+12)))
	if f == 2 {
		a4 = f
		at = k
		au = l
		av = n
		goto ai
	}
	if f == 0 {
		B = f
		X = k
		Y = l
		Z = n
		goto d
	}
	if f&3 != 0 {
		B = f
		X = k
		Y = l
		Z = n
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if cu&31 != 12 {
		B = f
		X = k
		Y = l
		Z = n
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aW = aV & -2
	S = f
	A = aV
	T = aW
	an = aW
	goto at
au:
	U = an
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 27750832 {
		aq = U
		goto az
	}
	ao = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if ao != 0 {
		U = ao
		goto aC
	}
	ap = ao
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5088(m, T, 27750832)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		aw = S
		ax = A
		ay = T
		az = ap
		aA = 0
		goto e
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aY = S + 20
	if A&1 == 0 {
		goto aD
	}
	V = aY
aE:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(V+9))))
	ar = cB & 2
	if ar != 0 {
		am = V
		k = A
		l = ar
		n = aq
		goto ar
	}
	aZ = V
	a0 = ar
	goto aB
aD:
	cA = *(*int32)(unsafe.Add(a, uint32(aY)))
	V = cA
	goto aE
ah:
	a6 = as
	goto g
aj:
	cE = *(*int32)(unsafe.Add(a, _consts[102]))
	W = cE
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5048(m, W, 25376721, 0)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cG = m.G1
	if cG == a5 {
		aw = W
		ax = at
		ay = au
		az = av
		aA = a5
		goto e
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn5089(m, B, 25218823)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aw = B
		ax = X
		ay = Y
		az = Z
		aA = 2
		goto e
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ac = 0
	cW = m.G1
	if cW == 2 {
		goto aF
	}
	c = ab
	a9 = ac
aG:
	c3 = m.G1
	if c3 == 2 {
		goto aH
	}
	aB = ac
aI:
	da = m.G1
	if da == 0 {
		goto aJ
	}
	aC = ac
	C = a9
	bc = ac
aK:
	db = m.G1
	if db == 0 {
		goto aL
	}
	be = aC
aM:
	dc = m.G1
	if dc == 0 {
		goto aN
	}
	aD = c
	ad = C
aO:
	di = m.G1
	bk = 0
	if base.B2i32(di == bk)|base.B2i32(aB == bk) != 0 {
		goto aP
	}
	bl = aD
aQ:
	D = bl
	E = ad
b:
	dl = m.G1
	if dl == 0 {
		goto h
	}
	bm = D
	bn = E
aR:
	dm = m.G1
	if dm == 0 {
		goto aS
	}
	aE = bm
aT:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(aB == 1) != 0 {
		goto aU
	}
aV:
	dq = m.G1
	if dq == 0 {
		goto aW
	}
h:
	dA = m.G1
	if dA == 1 {
		o = d
		p = e
		q = ab
		r = L
		s = 2
		goto a
	}
	goto D
aF:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	c2 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	c = c1
	a9 = c2
	goto aG
i:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = br
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bp
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bq
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 8
	goto h
aH:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aB = c9
	goto aI
aJ:
	ba = c + 16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	aC = bb
	C = ba
	bc = base.B2i32(bb == 0)
	goto aK
aL:
	if bc != 0 {
		bm = c
		bn = C
		goto aR
	}
	bd = aC - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	be = bd
	goto aM
aN:
	if be != 0 {
		D = c
		E = C
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if h == 0 {
		D = c
		E = h
		goto b
	}
	if h&3 != 0 {
		D = c
		E = h
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if dd&2079 != 5 {
		D = c
		E = h
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf == 0 {
		goto j
	}
	bg = c + 8
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh&2 != 0 {
		goto aX
	}
	bi = bh
aY:
	if bi&4 == 0 {
		goto j
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	dg = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	dh = Fn12394(m, df, dg)
	a = m.M
	b = m.StepsLeft
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 0
	bj = c + 8
	*(*int64)(unsafe.Add(a, uint32(bj))) = 8589934592
	aD = bj
	ad = h
	goto aO
aX:
	m.StepsLeft = b - 1
	Fn12704(m, bf)
	a = m.M
	b = m.StepsLeft
	de = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = de
	goto aY
aP:
	m.StepsLeft = b - 1
	dj = Fn9610(m, ad)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		bp = aD
		bq = ad
		br = 0
		goto i
	}
	bl = dj
	goto aQ
aS:
	dn = *(*int32)(unsafe.Add(a, _consts[103]))
	aE = dn
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5048(m, aE, 25376939, 0)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dp = m.G1
	if dp == bo {
		bp = aE
		bq = bn
		br = bo
		goto i
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if bt == 0 {
		goto f
	}
	bu = e + 8
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv&2 != 0 {
		goto aZ
	}
	bw = bv
a0:
	if bw&4 == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	dD = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dE = *(*int32)(unsafe.Add(a, uint32(bx-8)))
	if dD != dE {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn12704(m, bx-24)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	by = 16
	*(*int32)(unsafe.Add(a, uint32(e+by))) = 0
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 8589934592
	m.G0 = x + by
	m.StepsLeft = b
	return d
aZ:
	m.StepsLeft = b - 1
	Fn12705(m, bt)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = dC
	goto a0
a1:
	*(*int32)(unsafe.Add(a, _consts[41])) = 28
	goto f
F:
	m.StepsLeft = b - 1
	Fn5089(m, d, 25218823)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		o = d
		p = F
		q = G
		r = H
		s = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dJ = *(*int32)(unsafe.Add(a, _consts[104]))
	ae = dJ
	goto K
L:
	m.StepsLeft = b - 1
	Fn5048(m, ae, 25375658, 0)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		o = ae
		p = aF
		q = aG
		r = aH
		s = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	goto Q
R:
	dP = m.G1
	if dP == 2 {
		goto a2
	}
	aJ = 25172731
	af = x
a3:
	dW = m.G1
	if dW == 2 {
		goto a4
	}
	bD = 0
a5:
	d3 = m.G1
	if d3 == 0 {
		goto a6
	}
a7:
	d5 = m.G1
	bF = 0
	if base.B2i32(d5 == bF)|base.B2i32(bD == bF) != 0 {
		goto a8
	}
a9:
	d7 = m.G1
	if d7 == 0 {
		goto ba
	}
bb:
	eh = m.G1
	if eh == 1 {
		o = bz
		p = bA
		q = bB
		r = aI
		s = 5
		goto a
	}
	goto S
a2:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 8
	dT = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(bC)))
	dV = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	aJ = dU
	af = dV
	goto a3
bc:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aJ
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = af
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	goto bb
a4:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bD = d2
	goto a5
a6:
	d4 = m.G0
	bE = d4 - 16
	m.G0 = bE
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = af
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5076(m, aJ, af)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto bc
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5079(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6683(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aU, aV, aW, aX, aY, n, aZ, a0, a1, a2, a3, c, ah, v, o int32
	var ai, a4, a5, a6, a7, a8, a9, ba, f, bb, aj, ak, O, d, bc, al int32
	var bd, be, e, bf, w, bg, bh, bi, bj, bk, x, bl, bm, bn, bo, P int32
	var am, an, ao, bp, bq, br, bs, bt, bu, bv, Q, bw, bx, R, S, by int32
	var ap, T, aq, ar, as, bz, at, p, U, q, y, V, z, bA, bB, au int32
	var bC, bD, bE, av, aw, W, A, X, bF, B, Y, Z, bG, ax, bH, bI int32
	var ay, bJ, az, aa, bK, ab, aA, bL, aB, C, bM, aC, aD, aE, aF, bN int32
	var bO, bP, bQ, bR, bS, D, bT, bU, bV, r, aG, bW, E, bX, F, s int32
	var bY, bZ, b0, G, b1, H, I, b2, b3, b4, b5, J, aH, aI, aJ, ac int32
	var t, b6, K, b7, aK, b8, b9, aL, ca, cb, aM, cc, cd, ad, aN, L int32
	var aO, ce, cf, aP, aQ, ae, af, cg, ch, N, ci, cj, ck, aR, aS, aT int32
	var cl, cm, ag, cn, co, cp, g, h, i, j, k, cq, cr, cs, ct, cu int32
	var cv, u, cw, cx, cy int32
	_ = b3
	l = 0
	aU = m.G1
	if aU == 2 {
		goto f
	}
	c = l0
	ah = l
	v = l
	o = l
	ai = l
g:
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	f = l
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	O = ah
	d = ai
k:
	bc = m.G1
	al = 0
	if base.B2i32(bc == al)|base.B2i32(f == al) != 0 {
		goto l
	}
	e = O
m:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	E = v
o:
	bX = m.G1
	if bX == 0 {
		goto p
	}
	F = E
	s = o
q:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
	G = F
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	H = G
	I = s
u:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 3) != 0 {
		goto v
	}
w:
	b5 = m.G1
	if b5 == 0 {
		goto x
	}
	ae = H
	af = I
y:
	cg = m.G1
	if cg == 0 {
		goto z
	}
	N = c
A:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 4) != 0 {
		goto B
	}
C:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	aR = N
	aS = ae
	aT = af
E:
	cl = m.G1
	if cl == 0 {
		goto F
	}
	ag = aR
G:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	cp = m.G1
	if cp == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aZ
	ah = a3
	v = a2
	o = a0
	ai = a1
	goto g
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = k
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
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
	f = ba
	goto i
j:
	aj = m.G0
	ak = aj - 16
	m.G0 = ak
	O = aj
	d = ak
	goto k
l:
	m.StepsLeft = b - 1
	bd = Fn6619(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		g = c
		h = O
		i = v
		j = o
		k = 0
		goto a
	}
	e = bd
	goto m
n:
	w = 0
	bg = m.G1
	if bg == 2 {
		goto K
	}
	P = e
	am = w
	an = w
	ao = w
L:
	bp = m.G1
	if bp == 2 {
		goto M
	}
	Q = w
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	R = am
	S = ao
P:
	by = m.G1
	if S != 0 {
		goto Q
	}
	ap = 1
R:
	if ap == 0 {
		C = R
		goto c
	}
	T = P
	aq = R
	ar = an
	as = S
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = m.G1
	if bz == 0 {
		goto T
	}
	q = T
	y = aq
	V = ar
	z = as
U:
	bA = m.G1
	if bA == 0 {
		goto V
	}
W:
	bB = m.G1
	au = 0
	if base.B2i32(bB == au)|base.B2i32(Q == au) != 0 {
		goto X
	}
Y:
	bD = m.G1
	if bD == 0 {
		goto Z
	}
aa:
	bE = m.G1
	if bE == 0 {
		goto ab
	}
	W = y
	A = V
	X = z
ac:
	bF = m.G1
	if bF == 0 {
		goto ad
	}
	Z = W
ae:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(Q == 1) != 0 {
		goto af
	}
ag:
	bI = m.G1
	if bI == 0 {
		goto ah
	}
	ay = Z
ai:
	bJ = m.G1
	if bJ == 0 {
		goto aj
	}
	aB = ay
ak:
	C = aB
c:
	bM = m.G1
	if bM == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aG = 1
	bW = m.G1
	if bW == aG {
		g = c
		h = e
		i = v
		j = o
		k = aG
		goto a
	}
	E = r
	goto o
K:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 16
	bk = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(x)+12))
	P = bl
	am = bm
	an = bo
	ao = bn
	goto L
d:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aF
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aD
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	r = 0
	goto b
M:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	Q = bv
	goto N
O:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(P+8))))
	R = 1
	S = bx & 128
	goto P
Q:
	ap = by
	goto R
T:
	at = 0
	p = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if p == 2 {
		C = at
		goto c
	}
	if p == 0 {
		goto am
	}
	if p&3 != 0 {
		goto an
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if U&2048 != 0 {
		goto ao
	}
	q = p
	y = at
	V = U
	z = U&31 - 5
	goto U
am:
	r = 1
	goto b
an:
	r = 1
	goto b
ao:
	r = 1
	goto b
V:
	switch z {
	case 0:
		C = y
		goto c
	default:
	case 7:
		goto aa
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn5089(m, q, 25218823)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		aC = y
		aD = V
		aE = z
		aF = 0
		goto d
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	av = *(*int32)(unsafe.Add(a, uint32(q+16)))
	aw = av & -2
	W = aw
	A = av
	X = aw
	goto ac
ad:
	B = W
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 27750832 {
		ay = B
		goto ai
	}
	Y = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if Y != 0 {
		B = Y
		goto ap
	}
	Z = Y
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5088(m, X, 27750832)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bH = m.G1
	if bH == ax {
		aC = Z
		aD = A
		aE = X
		aF = ax
		goto d
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	az = q + 20
	aa = 1
	if A&aa == 0 {
		goto aq
	}
	ab = az
ar:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(ab+8))))
	bL = base.B2i32(aA&128 == 0)
	if aA&128 == 0 {
		T = ab
		aq = aa
		ar = A
		as = bL
		goto S
	}
	aB = aa
	goto ak
aq:
	bK = *(*int32)(unsafe.Add(a, uint32(az)))
	ab = bK
	goto ar
al:
	r = C
	goto b
p:
	if E != 0 {
		ae = E
		af = o
		goto y
	}
	F = d + 12
	s = d + 8
	goto q
r:
	m.StepsLeft = b - 1
	bZ = Fn6609(m, e, F, s)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		g = c
		h = e
		i = F
		j = s
		k = 2
		goto a
	}
	G = bZ
	goto s
t:
	if G == 0 {
		aR = c
		aS = G
		aT = s
		goto E
	}
	H = d + 12
	I = d + 8
	goto u
v:
	m.StepsLeft = b - 1
	b3 = Fn6609(m, e, H, I)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		g = c
		h = e
		i = H
		j = I
		k = 3
		goto a
	}
	goto w
x:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = J & 3
	aJ = 0
	if 4 <= uint32(J) {
		goto as
	}
	aN = aJ
at:
	L = aN + aH
	aO = aI
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	cf = ce ^ -1
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cf)
	aP = 1
	aQ = aO - aP
	if aQ != 0 {
		L = L + aP
		aO = aQ
		goto au
	}
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
as:
	ac = aJ
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = ac + aH
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	K = -1
	b7 = b6 ^ K
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(b7)
	aK = t + 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	b9 = b8 ^ K
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(b9)
	aL = t + 2
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	cb = ca ^ K
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(cb)
	aM = t + 3
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cd = cc ^ K
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cd)
	ad = ac + 4
	if J&-4 != ad {
		ac = ad
		goto av
	}
	if aI == 0 {
		goto e
	}
	aN = ad
	goto at
z:
	ch = *(*int32)(unsafe.Add(a, _consts[104]))
	N = ch
	goto A
B:
	m.StepsLeft = b - 1
	Fn5048(m, N, 25376519, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		g = N
		h = e
		i = ae
		j = af
		k = 4
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cm = *(*int32)(unsafe.Add(a, _consts[102]))
	ag = cm
	goto G
H:
	m.StepsLeft = b - 1
	Fn5048(m, ag, 25376815, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		g = ag
		h = e
		i = aS
		j = aT
		k = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch int32(uint32(d)>>8)&127 - 59 {
	case 0, 1, 2, 3, 9, 36, 37, 38, 42, 50, 52:
		b = c
		goto a
	case 4:
		goto b
	default:
	}
	b = 0
a:
	return b
b:
	if l2 != 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	f = *(*int32)(unsafe.Add(a, uint32(e+100)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	return base.B2i32(g&192 == 64)
}
func Fn6953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, af, ag, ah, ai, aj, c, ak, al, am, an, ao, ap, aq, ar, as int32
	var o, p, i, f, q, N, O, P, Q, at, au, av, aw, ax, ay, az int32
	var j, aA, aB, E, aC, R, S, aD, r, s, t, F, aE, T, U, aF int32
	var aG, e, aH, u, V, W, X, Y, aI, aJ, aK, aL, k, l, n, v int32
	var aM, G, H, aN, aO, Z, aP, w, aQ, aa, aR, I, J, aS, aT, aU int32
	var K, aV, g, aW, L, aX, ab, ac, aY, aZ, x, a0, ad, ae, y, z int32
	var A, B, C, D, a1, a2, a3, a4, a5, a6, d, a7, a8, a9 int32
	h = 0
	af = m.G1
	if af == 2 {
		goto c
	}
	o = l0
	p = l1
	i = l2
	f = l3
	q = l4
	N = h
	O = h
	P = h
	Q = h
d:
	at = m.G1
	if at == 2 {
		goto e
	}
	j = h
f:
	aA = m.G1
	if aA == 0 {
		goto g
	}
	r = N
	s = O
	t = P
	F = Q
h:
	aE = m.G1
	T = 0
	if base.B2i32(aE == T)|base.B2i32(j == T) != 0 {
		goto i
	}
	e = r
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	k = i
	l = f
	n = q
	v = s
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	H = e
n:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	w = H
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	aa = w
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	J = aa
t:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	K = J
v:
	aV = m.G1
	if aV == 0 {
		goto w
	}
x:
	g = K
b:
	aW = m.G1
	if aW != 0 {
		goto y
	}
	L = l >> 15
z:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
	x = g
B:
	a0 = m.G1
	if a0 == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
c:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 36
	aj = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+32))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = ak
	p = as
	i = al
	f = am
	q = an
	N = ao
	O = ap
	P = aq
	Q = ar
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
	d = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = F
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 36
	m.StepsLeft = b
	return
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	j = az
	goto f
g:
	aB = m.G0
	E = aB - 16
	m.G0 = E
	if f != 0 {
		goto E
	}
	R = -1
F:
	S = f + 20
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 3
	r = R
	s = aD
	t = E
	F = S
	goto h
E:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	R = aC >> 15
	goto F
i:
	U = 1
	m.StepsLeft = b - 1
	aF = Fn6748(m, o, r, s, 16, U, t)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == U {
		y = i
		z = f
		A = q
		B = r
		C = s
		D = 0
		goto a
	}
	e = aF
	goto j
k:
	u = p + 12
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(V+W))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = V
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	X = i + W
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		goto G
	}
H:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	k = aL
	l = aK
	n = base.B2i32(q == 0)
	v = u
	goto l
G:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = Y
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(aJ+8))) = e
	goto H
m:
	if n != 0 {
		aa = e
		goto r
	}
	G = *(*int32)(unsafe.Add(a, _consts[106]))
	if G != 0 {
		g = G
		goto b
	}
	H = G
	goto n
o:
	m.StepsLeft = b - 1
	aO = Fn9958(m, 25168218, 19)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aP = m.G1
	if aP == Z {
		y = k
		z = l
		A = n
		B = H
		C = v
		D = Z
		goto a
	}
	w = aO
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[106])) = w
	g = w
	goto b
s:
	I = *(*int32)(unsafe.Add(a, _consts[105]))
	if I != 0 {
		g = I
		goto b
	}
	J = I
	goto t
u:
	m.StepsLeft = b - 1
	aT = Fn9958(m, 25272639, 14)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		y = k
		z = l
		A = n
		B = J
		C = v
		D = 2
		goto a
	}
	K = aT
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[105])) = K
	goto x
y:
	L = l
	goto z
A:
	ab = 3
	ac = 0
	m.StepsLeft = b - 1
	aY = Fn6812(m, o, L, k, g, ab, ac, 33, ac)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		y = k
		z = L
		A = n
		B = g
		C = v
		D = ab
		goto a
	}
	x = aY
	goto B
C:
	ad = p + 12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = ae
	*(*int32)(unsafe.Add(a, uint32(ad))) = x
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = x
	m.G0 = t + 16
	goto D
}
func Fn6963(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bE, bF, bG, bH, bI, l, bJ, bK, bL, bM, bN, bO, W, c, aN int32
	var p, aO, aP, bP, bQ, bR, bS, bT, bU, bV, q, bW, bX, X, r, B int32
	var s, bY, bZ, t, C, b0, aQ, u, b1, b2, b3, b4, b5, f, b6, b7 int32
	var b8, b9, ca, cb, cc, Y, v, Z, aR, aS, D, E, cd, ce, cf, cg int32
	var ch, ci, cj, F, ck, cl, aT, G, H, cm, cn, I, co, aU, aV, cp int32
	var cq, w, cr, aW, J, cs, aX, ct, aY, cu, g, cv, aZ, cw, a0, aa int32
	var ab, cx, cy, cz, ac, cA, ad, ae, af, ag, ah, cB, cC, cD, cE, cF int32
	var cG, h, cH, cI, cJ, a1, cK, ai, cL, aj, a2, cM, x, ak, a3, a4 int32
	var a5, a6, a7, a8, y, cN, i, al, am, cO, an, ao, ap, aq, cP, a9 int32
	var ba, ar, as, cQ, at, au, av, cR, bb, cS, cT, cU, cV, cW, bc, cX int32
	var cY, aw, bd, cZ, c0, c1, c2, c3, c4, c5, be, c6, c7, K, c8, ax int32
	var ay, c9, bf, da, db, dc, dd, de, df, dg, dh, bg, di, dj, dk, bh int32
	var dl, dm, L, d, z, dn, bi, A, do, dp, dq, dr, ds, N, dt, du int32
	var dv, dw, j, bj, bk, az, dx, dy, dz, dA, dB, dC, dD, O, dE, dF int32
	var bl, dG, aA, e, bm, dH, bn, aB, aC, dI, aD, dJ, bo, dK, dL, P int32
	var dM, dN, bp, dO, aE, dP, bq, br, dQ, dR, dS, aF, aG, aH, dT, dU int32
	var dV, dW, dX, dY, Q, dZ, d0, d1, bs, d2, n, d3, bt, aI, d4, aJ int32
	var bu, d5, bv, d6, d7, bw, d8, d9, ea, eb, ec, bx, ed, ee, aK, by int32
	var ef, eg, eh, ei, ej, ek, el, bz, em, en, R, eo, aL, aM, ep, bA int32
	var eq, er, es, et, eu, ev, ew, ex, bB, ey, ez, eA, eB, eC, S, T int32
	var U, V, eD, eE, eF, eG, eH, eI, o, eJ, eK, eL int32
	var bC, bD int64
	k = 0
	bE = m.G1
	if bE == 2 {
		goto j
	}
	W = l0
	c = l1
	aN = k
	p = k
	aO = k
	aP = k
k:
	bP = m.G1
	if bP == 2 {
		goto l
	}
	q = k
m:
	bW = m.G1
	if bW == 0 {
		goto n
	}
	r = aN
	B = aO
	s = aP
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	t = r
	C = B
q:
	b0 = m.G1
	aQ = 0
	if base.B2i32(b0 == aQ)|base.B2i32(q == aQ) != 0 {
		goto r
	}
	ai = C
s:
	cL = m.G1
	if cL == 0 {
		a7 = t
		a8 = p
		y = ai
		goto t
	}
	aj = t
	a2 = ai
u:
	cM = m.G1
	if cM == 0 {
		goto v
	}
	a4 = aj
	a5 = p
	a6 = a2
w:
	a7 = a4
	a8 = a5
	y = a6
t:
	cN = m.G1
	if cN == 0 {
		goto x
	}
	at = a7
	au = a8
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
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(q == 3) != 0 {
		goto G
	}
H:
	eC = m.G1
	if eC == 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	W = bJ
	c = bO
	aN = bK
	p = bL
	aO = bM
	aP = bN
	goto k
a:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = V
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = s
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 24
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
		a2 = B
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
	aR = u
	aS = u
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
	G = aR
	H = aS
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	I = Y
Q:
	co = m.G1
	aU = 0
	if base.B2i32(co == aU)|base.B2i32(F == aU) != 0 {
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
	g = J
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
	ai = a1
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
	aR = b8
	aS = b9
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
	h = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ag
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 28
	a1 = 0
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
	aT = cl - 16
	m.G0 = aT
	G = base.B2i32(0 <= v)
	H = aT
	goto O
P:
	if G != 0 {
		w = Y
		goto U
	}
	cn = *(*int32)(unsafe.Add(a, _consts[3]))
	I = cn
	goto Q
R:
	aV = 0
	m.StepsLeft = b - 1
	Fn5048(m, I, 25356811, aV)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		ad = I
		ae = G
		af = D
		ag = E
		ah = aV
		goto b
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	aW = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aW
	J = aW
	goto W
X:
	aX = 0
	m.StepsLeft = b - 1
	ct = Fn5610(m, J, aX, 32794, 1610612736, aX, 16)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cu = m.G1
	if cu == aY {
		ad = w
		ae = J
		af = D
		ag = E
		ah = aY
		goto b
	}
	g = ct
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5620(m, g)
	a = m.M
	b = m.StepsLeft
	aZ = g + 12
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cw)
	a0 = g + 4
	*(*int64)(unsafe.Add(a, uint32(a0))) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	aa = aZ
	ab = a0
	goto aa
ab:
	m.StepsLeft = b - 1
	cy = Fn5787(m, v)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		ad = w
		ae = g
		af = aa
		ag = ab
		ah = 2
		goto b
	}
	ac = cy
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = v
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(Z)
	m.G0 = H + 16
	a1 = ac
	goto e
v:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = x
	ak = aj - (c<<2+15)&-16
	m.G0 = ak
	a3 = base.B2i32(c == x)
	if c == x {
		L = a3
		d = x
		z = ak
		goto d
	}
	a4 = a3
	a5 = x
	a6 = ak
	goto w
x:
	i = 0
	al = k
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
	cO = Fn9966(m, am)
	a = m.M
	b = m.StepsLeft
	an = cO
ag:
	ao = 0
	if i <= ao {
		ba = ao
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
		ba = aq
		goto f
	}
	a9 = aq + 1
	if a9 != i {
		ap = ap + 4
		aq = a9
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(y+i<<2))) = an
	ar = i + 1
aj:
	as = al + 1
	cQ = base.B2i32(as != c)
	if as != c {
		i = ar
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
	if i != ba {
		ar = i
		goto aj
	}
	goto ai
z:
	bb = 0
	cS = m.G1
	if cS == 2 {
		goto ak
	}
	aw = c
	bd = bb
al:
	cZ = m.G1
	if cZ == 2 {
		goto am
	}
	be = bb
an:
	c6 = m.G1
	if c6 == 0 {
		goto ao
	}
	ax = aw
	ay = bd
ap:
	c9 = m.G1
	bf = 0
	if base.B2i32(c9 == bf)|base.B2i32(be == bf) != 0 {
		goto aq
	}
ar:
	db = m.G1
	if db == 0 {
		goto as
	}
at:
	bh = 1
	dl = m.G1
	if dl == bh {
		S = at
		T = au
		U = av
		V = bh
		goto a
	}
	goto A
ak:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(bc)))
	cY = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	aw = cX
	bd = cY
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
	bg = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ax
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = ay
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
	be = c5
	goto an
ao:
	c7 = m.G0
	K = c7 - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K))) = aw
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 4
	c8 = *(*int32)(unsafe.Add(a, _consts[3]))
	ax = c8
	ay = K
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5048(m, ax, 25349984, ay)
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
	bi = 8
	A = 0
	do = m.G1
	if do == 2 {
		goto av
	}
	j = 4
	bj = A
	bk = A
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
	aA = bj
	e = bk
	bm = A
	bD = 0
aA:
	dH = m.G1
	if dH == 0 {
		goto aB
	}
	aD = az
aC:
	dJ = m.G1
	bo = 0
	if base.B2i32(dJ == bo)|base.B2i32(O == bo) != 0 {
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
	aE = j
aI:
	dP = m.G1
	if dP == 0 {
		goto aJ
	}
	bq = aE
	br = P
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
	n = bs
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
	j = dt
	bj = dw
	bk = du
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
	bs = 0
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
	bl = dF - 16
	m.G0 = bl
	bC = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(j)
	dG = *(*int32)(unsafe.Add(a, _consts[3]))
	aA = dG
	e = bl
	bm = base.I32_wrap_i64(int64(uint64(bC) >> 32))
	bD = bC
	goto aA
aB:
	if bm == 0 {
		goto aO
	}
	aC = az
aP:
	m.StepsLeft = b - 1
	dI = Fn5597(m)
	a = m.M
	b = m.StepsLeft
	if dI != 0 {
		bq = j
		br = aC
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	aD = aC
	goto aC
aO:
	bn = base.I32_wrap_i64(bD)
	aB = bn + bi
	if uint32(bn) <= uint32(aB) {
		P = aB
		goto aG
	}
	aC = aB
	goto aP
aD:
	m.StepsLeft = b - 1
	Fn5598(m, aA, 25172830, e)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		aF = j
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
	dN = Fn5787(m, P)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dO = m.G1
	if dO == bp {
		aF = j
		aG = P
		aH = bp
		goto c
	}
	aE = dN
	goto aI
aJ:
	m.G0 = e + 16
	bs = aE
	goto g
aL:
	m.StepsLeft = b - 1
	Fn5599(m)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		aF = bq
		aG = br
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
	bt = d << 2
	if bt == 0 {
		goto h
	}
	base.MemoryCopy(m, n+8, z, bt)
h:
	aI = s + 12
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if d4 == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(aI))) = bu
	if aJ == bu {
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	bv = aJ + 4
	d6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(bv))) = 0
	m.StepsLeft = b - 1
	Fn5812(m, d6, d5)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = s + 16
	m.StepsLeft = b
	return n
G:
	bw = 0
	d8 = m.G1
	if d8 == 2 {
		goto aQ
	}
	aK = 4
	by = bw
aR:
	ef = m.G1
	if ef == 2 {
		goto aS
	}
	bz = bw
aT:
	em = m.G1
	if em == 0 {
		goto aU
	}
	aL = aK
	aM = by
aV:
	ep = m.G1
	bA = 0
	if base.B2i32(ep == bA)|base.B2i32(bz == bA) != 0 {
		goto aW
	}
aX:
	er = m.G1
	if er == 0 {
		goto aY
	}
aZ:
	eB = m.G1
	if eB == 1 {
		S = n
		T = d
		U = z
		V = 3
		goto a
	}
	goto H
aQ:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 8
	ec = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(bx)))
	ee = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	aK = ed
	by = ee
	goto aR
a0:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aL
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aM
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 8
	goto aZ
aS:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bz = el
	goto aT
aU:
	en = m.G0
	R = en - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R))) = aK
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = d
	eo = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = eo
	aM = R
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5048(m, aL, 25349984, aM)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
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
func Fn7023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ax, ay, az, aA, aB, d, aC, aD, aE, aF, aG, aH, aI, k, W int32
	var y, z, X, A, B, aJ, aK, aL, aM, aN, aO, aP, p, aQ, aR, l int32
	var g, q, r, aS, Y, aT, aU, Z, aa, ab, ac, ad, c, h, s, e int32
	var n, t, aV, i, C, aW, ae, aX, af, ag, ah, D, E, ai, aj, ak int32
	var al, am, F, an, ao, aY, ap, aq, ar, G, H, as, at, au, aZ, a0 int32
	var I, a1, u, v, w, x, a2, a3, av, a4, o, a5, a6, aw, J, K int32
	var L, N, a7, a8, O, a9, ba, bb, P, Q, R, S, T, U, V, bc int32
	var bd, be, bf, bg, bh, f, bi, bj, bk int32
	j = 0
	ax = m.G1
	if ax == 2 {
		goto e
	}
	k = l0
	W = l1
	y = l2
	z = j
	X = j
	A = j
	B = j
f:
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	p = j
h:
	aQ = m.G1
	if aQ == 0 {
		goto i
	}
	g = W
	q = y
	r = X
j:
	aS = m.G1
	Y = 0
	if base.B2i32(aS == Y)|base.B2i32(p == Y) != 0 {
		goto k
	}
l:
	aU = m.G1
	if aU == 0 {
		goto m
	}
	c = k
	h = q
	s = z
	e = r
	n = A
	t = B
n:
	aV = m.G1
	if aV == 0 {
		goto o
	}
	u = c
	v = h
	w = s
	x = e
p:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
	o = u
r:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	J = o
	K = v
	L = w
	N = x
b:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	O = J
u:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
w:
	bb = m.G1
	if bb == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 28
	aB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = aC
	W = aI
	y = aD
	z = aE
	X = aF
	A = aG
	B = aH
	goto f
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = V
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = U
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 28
	m.StepsLeft = b
	return 0
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	p = aP
	goto h
i:
	aR = m.G0
	l = aR - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	g = l
	q = l + 4
	r = l + 12
	goto j
k:
	m.StepsLeft = b - 1
	Fn7015(m, q, k, r)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		P = k
		Q = q
		R = z
		S = r
		T = A
		U = B
		V = 0
		goto a
	}
	goto l
m:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(k - -64)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = Z + ab
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	c = ad
	h = aa
	s = ad & 1
	e = Z
	n = ab
	t = ac
	goto n
o:
	if s == 0 {
		goto y
	}
	ae = e + 1
	aX = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(aX) < uint32(ae) {
		J = c
		K = h
		L = s
		N = e
		goto b
	}
	G = int32(uint32(c) >> 1)
	H = ae
c:
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = 0
	if as < at {
		I = at
		goto d
	}
	au = as & 16777215
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
	if aZ <= au {
		I = 0
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(au<<4)+uint32(_consts[6])))
	I = a0
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = n + H
	v = G
	w = a1
	x = I
	goto p
z:
	af = i - 1
	ag = 3
	ah = af & ag
	if uint32(i-2) < uint32(ag) {
		goto A
	}
	D = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = D + 4
	if af&-4 != E {
		D = E
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(E+t-3)))
	aj = 16711935
	ak = base.I32_rotr(ai&aj, int32(8)) | base.I32_rotr(ai, int32(24))&aj
	if ah == 0 {
		G = ak
		H = C
		goto c
	}
	al = ak
	am = D + 5
C:
	F = n + (am + e)
	an = al
	ao = ah
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ap = aY | an<<8
	aq = 1
	ar = ao - aq
	if ar != 0 {
		F = F + aq
		an = ap
		ao = ar
		goto D
	}
	G = ap
	H = C
	goto c
y:
	if c != 0 {
		goto E
	}
	i = 9
F:
	C = e + i
	aW = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(C) <= uint32(aW) {
		goto z
	}
	J = c
	K = h
	L = i
	N = e
	goto b
E:
	i = base.I32_ctz(c) + 1
	goto F
A:
	al = int32(uint32(c) >> (uint(i) % 32))
	am = 1
	goto C
q:
	m.StepsLeft = b - 1
	a3 = Fn9957(m, u, v, x, w)
	a = m.M
	b = m.StepsLeft
	av = 1
	a4 = m.G1
	if a4 == av {
		P = u
		Q = v
		R = w
		S = x
		T = n
		U = t
		V = av
		goto a
	}
	o = a3
	goto r
s:
	if o&1 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	a6 = Fn9966(m, o)
	a = m.M
	b = m.StepsLeft
	aw = a6
H:
	m.G0 = g + 16
	m.StepsLeft = b
	return aw
G:
	aw = o<<8 | 14
	goto H
t:
	a8 = *(*int32)(unsafe.Add(a, _consts[23]))
	O = a8
	goto u
v:
	m.StepsLeft = b - 1
	Fn5048(m, O, 25279188, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		P = O
		Q = K
		R = L
		S = N
		T = n
		U = t
		V = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7152(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, az, aA, aB, aC, aD, f, aE, aF, aG, aH, aI, aJ, aK, aL, P int32
	var z, A, B, C, D, E, F, aM, aN, aO, aP, aQ, aR, aS, i, aT int32
	var V, W, aU, aV, aW, aX, aY, aZ, a0, X, a1, a2, a3, a4, a5, a6 int32
	var a7, Y, a8, a9, G, ba, n, H, Z, aa, ab, ac, Q, bb, ad, bc int32
	var bd, be, bf, bg, bh, bi, ae, bj, bk, bl, bm, bn, af, bo, c, bp int32
	var bq, br, bs, bt, bu, bv, bw, I, bx, by, bz, bA, bB, bC, bD, bE int32
	var ag, bF, bG, ah, bH, bI, bJ, bK, bL, bM, ai, bN, bO, bP, bQ, bR int32
	var aj, ak, bS, R, bT, al, am, an, ao, g, d, ap, j, aq, ar, as int32
	var bU, bV, at, bW, bX, bY, J, o, k, l, bZ, b0, b1, b2, p, b3 int32
	var b4, b5, au, av, K, aw, ax, ay, S, T, b6, b7, b8, b9, ca, cb int32
	var L, N, O, cc, cd, ce, cf, U, cg, ch, q, r, s, t, u, v int32
	var w, x, y, ci, cj, ck, cl, cm, cn, h, co, cp, cq int32
	e = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	P = e
	z = e
	A = e
	B = e
	C = e
	D = e
	E = e
	F = e
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	i = e
i:
	aT = m.G1
	V = 0
	if base.B2i32(aT == V)|base.B2i32(i == V) != 0 {
		goto j
	}
	c = P
k:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 1) != 0 {
		goto l
	}
	R = z
m:
	bT = m.G1
	if bT == 0 {
		goto n
	}
	am = R
	an = A
	ao = C
o:
	g = am
	d = an
	ap = B
	j = ao
	aq = D
	ar = E
	as = F
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto q
	}
	J = ap
	o = aq
	k = ar
	l = as
r:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	p = J
v:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 3) != 0 {
		goto w
	}
x:
	b5 = m.G1
	if b5 == 0 {
		goto y
	}
	ax = g
	ay = d
	S = j
	T = o
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	L = c
	N = ax
	O = ay
B:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 4) != 0 {
		goto C
	}
D:
	ce = m.G1
	if ce == 0 {
		goto E
	}
	U = L
F:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 5) != 0 {
		goto G
	}
b:
	m.StepsLeft = b
	return
f:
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
	P = aE
	z = aL
	A = aF
	B = aH
	C = aG
	D = aI
	E = aJ
	F = aK
	goto g
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = y
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = x
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 32
	m.StepsLeft = b
	return
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	i = aS
	goto i
j:
	W = 0
	aU = m.G1
	if aU == 2 {
		goto H
	}
	X = W
I:
	a1 = m.G1
	if a1 == 2 {
		goto J
	}
	Y = W
K:
	a8 = m.G1
	if a8 == 0 {
		goto L
	}
	Q = X
M:
	bb = m.G1
	ad = 0
	if base.B2i32(bb == ad)|base.B2i32(Y == ad) != 0 {
		goto N
	}
O:
	bd = m.G1
	if bd == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bo = m.G1
	if bo == 1 {
		q = P
		r = z
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = 0
		goto a
	}
	c = af
	goto k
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
Q:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + ae
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = Q
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + ae
	af = 0
	goto c
J:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Y = a7
	goto K
L:
	a9 = m.G0
	G = a9 - 16
	m.G0 = G
	ba = *(*int32)(unsafe.Add(a, _consts[107]))
	if ba == 0 {
		goto R
	}
S:
	m.G0 = G + 16
	af = 28508608
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(G))) = ac
	Q = G
	goto M
R:
	n = -904
	H = 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	if Z == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	if aa == 0 {
		ac = H
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111]))) = aa
	ab = n + 8
	if ab != 0 {
		n = ab
		H = H + 2
		goto T
	}
	goto S
U:
	ac = H - 1
	goto d
N:
	m.StepsLeft = b - 1
	Fn5078(m, 25263652, Q)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto Q
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bq = m.G1
	if bq == 2 {
		goto V
	}
	I = 113
W:
	bx = m.G1
	by = m.G1
	if by == 2 {
		goto X
	}
	ag = 0
Y:
	if base.B2i32(bx == 0)|base.B2i32(ag == 0) != 0 {
		goto Z
	}
	ah = I
aa:
	bH = m.G1
	if bH == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = 1
	bS = m.G1
	if bS == ak {
		q = c
		r = z
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = ak
		goto a
	}
	R = aj
	goto m
V:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	I = bw
	goto W
ac:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + ai
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = I
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + ai
	aj = 0
	goto e
X:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ag = bE
	goto Y
Z:
	m.StepsLeft = b - 1
	bF = Fn9381(m, 27864016, I)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto ac
	}
	ah = bF
	goto aa
ab:
	aj = ah
	goto e
n:
	*(*int32)(unsafe.Add(a, _consts[112])) = R
	al = 0
	am = c
	an = al
	ao = al
	goto o
q:
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113]))) = bV
	at = *(*int32)(unsafe.Add(a, uint32(g+452)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114]))) = at
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115]))) = j
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[116]))))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117]))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	bY = *(*int32)(unsafe.Add(a, _consts[112]))
	J = bY
	o = d + 28503664
	k = bX
	l = at
	goto r
s:
	m.StepsLeft = b - 1
	Fn9404(m, J, k, o)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		q = c
		r = g
		s = d
		t = J
		u = j
		v = o
		w = k
		x = l
		y = 2
		goto a
	}
	goto t
u:
	b2 = *(*int32)(unsafe.Add(a, _consts[112]))
	p = b2
	goto v
w:
	m.StepsLeft = b - 1
	Fn9404(m, p, l, o)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		q = c
		r = g
		s = d
		t = p
		u = j
		v = o
		w = k
		x = l
		y = 3
		goto a
	}
	goto x
y:
	au = g + 4
	av = j + 1
	K = d + 16
	aw = base.B2i32(K != 1792)
	if K != 1792 {
		g = au
		d = K
		ap = p
		j = av
		aq = aw
		ar = k
		as = l
		goto p
	}
	ax = au
	ay = K
	S = av
	T = aw
	goto z
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(c+444)))
	*(*int32)(unsafe.Add(a, _consts[118])) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c+896)))
	*(*int32)(unsafe.Add(a, _consts[119])) = b8
	*(*int64)(unsafe.Add(a, _consts[120])) = 12884902000
	b9 = *(*int32)(unsafe.Add(a, uint32(c+900)))
	ca = *(*int32)(unsafe.Add(a, _consts[112]))
	cb = *(*int32)(unsafe.Add(a, uint32(c+448)))
	L = cb
	N = ca
	O = b9
	goto B
C:
	m.StepsLeft = b - 1
	Fn9404(m, N, L, 28505456)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		q = L
		r = N
		s = O
		t = p
		u = S
		v = T
		w = k
		x = l
		y = 4
		goto a
	}
	goto D
E:
	cf = *(*int32)(unsafe.Add(a, _consts[112]))
	U = cf
	goto F
G:
	m.StepsLeft = b - 1
	Fn9404(m, U, O, 28505456)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		q = U
		r = N
		s = O
		t = p
		u = S
		v = T
		w = k
		x = l
		y = 5
		goto a
	}
	goto b
	goto b
}
func Fn7189(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, a1, a2, a3, a4, a5, J, a6, a7, a8, ad, c, k, a9, ba, bb int32
	var bc, bd, be, bf, i, bg, bh, bi, K, ae, af, r, bj, ag, bk, ah int32
	var z, bl, bm, bn, bo, bp, L, bq, br, bs, j, s, ai, bt, bu, bv int32
	var bw, bx, by, bz, N, bA, q, bB, bC, aj, ak, al, A, B, bD, O int32
	var am, bE, an, bF, bG, bH, ao, bI, ap, bJ, bK, C, D, bL, aq, bM int32
	var bN, ar, as, at, bO, bP, bQ, bR, bS, bT, P, bU, bV, bW, au, bX int32
	var t, bY, av, bZ, b0, b1, Q, aw, ax, u, b2, ay, b3, b4, az, b5 int32
	var e, b6, b7, aA, aB, aC, aD, b8, b9, ca, R, aE, aF, v, cb, aG int32
	var cc, cd, ce, w, cf, aH, cg, ch, aI, aJ, ci, aK, aL, aM, f, g int32
	var cj, aN, aO, S, ck, h, E, cl, cm, F, cn, T, co, cp, cq, cr int32
	var cs, x, ct, cu, cv, cw, cx, U, V, G, aP, aQ, cy, cz, cA, cB int32
	var cC, cD, cE, aR, cF, cG, W, aS, cH, cI, cJ, X, Y, cK, aT, cL int32
	var cM, aU, cN, cO, cP, cQ, cR, cS, cT, y, cU, cV, cW, aV, cX, d int32
	var cY, cZ, Z, c0, c1, aW, H, aX, aY, c2, c3, c4, I, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, aa, dh, di, dj, dk, dl, dm int32
	var dn, do, aZ, dp, dq, dr, ds, dt, du, dv, a0, dw, dx, dy, dz, dA int32
	var dB, dC, l, n, o, p, dD, dE, dF, dG, dH, dI, ab, dJ, dK, dL int32
	ac = 0
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	ad = l0
	c = l1
	k = ac
n:
	a9 = m.G1
	if a9 == 2 {
		goto o
	}
	i = ac
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	r = ad
r:
	bj = m.G1
	if r != 0 {
		goto s
	}
	ag = 1
t:
	if ag != 0 {
		goto u
	}
	av = r
v:
	bZ = m.G1
	if bZ == 0 {
		goto w
	}
	u = av
x:
	b2 = m.G1
	if u != 0 {
		goto y
	}
	ay = 1
z:
	if ay != 0 {
		goto A
	}
	aD = u
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	v = aD
D:
	cb = m.G1
	if v != 0 {
		goto E
	}
	aG = 1
F:
	if aG != 0 {
		goto G
	}
	aH = v
H:
	cg = m.G1
	if cg == 0 {
		goto I
	}
	aM = aH
J:
	f = aM
	g = c
a:
	cj = m.G1
	if cj != 0 {
		goto K
	}
	aN = 2
L:
	aO = f
	S = aN
M:
	ck = m.G1
	if ck == 0 {
		goto N
	}
	h = aO
	E = S
d:
	cl = m.G1
	if cl == 0 {
		goto O
	}
	F = E
P:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(i == 3) != 0 {
		goto Q
	}
	d = F
R:
	cY = m.G1
	cZ = m.G1
	if cZ != 0 {
		goto S
	}
	Z = d + 20
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if c0&1 != 0 {
		goto T
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aW = c1
U:
	*(*int32)(unsafe.Add(a, uint32(aW))) = h
	H = Z
	aX = h & 3
V:
	if aX != 0 {
		goto W
	}
	aY = 1
X:
	if aY != 0 {
		goto Y
	}
Z:
	c4 = m.G1
	if c4 != 0 {
		goto aa
	}
	I = base.B2i32(d == 0)
ab:
	c5 = m.G1
	if c5 == 0 {
		goto ac
	}
ad:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(i == 5) != 0 {
		goto ae
	}
c:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(i == 6) != 0 {
		goto af
	}
ag:
	dC = m.G1
	if dC == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = a6
	c = a8
	k = a7
	goto n
b:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = p
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = o
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 12
	m.StepsLeft = b
	return 0
o:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	i = bf
	goto p
q:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh&31 != 12 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = bi & -2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 27872248 {
		af = 1
		goto aj
	}
	ae = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if ae != 0 {
		K = ae
		goto ai
	}
e:
	af = 0
aj:
	r = base.B2i32(af == 0)
	goto r
s:
	ag = bj
	goto t
u:
	bk = m.G1
	ah = 0
	if base.B2i32(bk == ah)|base.B2i32(i == ah) != 0 {
		goto ak
	}
	t = r
al:
	bY = m.G1
	if bY == 0 {
		goto am
	}
	av = t
	goto v
ak:
	z = 0
	bl = m.G1
	if bl == 2 {
		goto an
	}
	j = c
	s = z
	ai = z
ao:
	bt = m.G1
	if bt == 2 {
		goto ap
	}
	N = z
aq:
	bA = m.G1
	if bA != 0 {
		goto ar
	}
	q = base.B2i32(j == 0)
as:
	bB = m.G1
	if bB == 0 {
		goto at
	}
	al = z
	A = s
	B = q
au:
	bD = m.G1
	if bD == 0 {
		goto av
	}
aw:
	bE = m.G1
	an = 0
	if base.B2i32(bE == an)|base.B2i32(N == an) != 0 {
		goto ax
	}
ay:
	bG = m.G1
	if bG == 0 {
		goto az
	}
aA:
	bH = m.G1
	if bH == 0 {
		goto aB
	}
	C = A
	D = B
f:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(N == 1) != 0 {
		goto aC
	}
aD:
	bN = m.G1
	if bN == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bX = m.G1
	if bX == 1 {
		l = r
		n = c
		o = k
		p = 0
		goto b
	}
	t = au
	goto al
an:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	br = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(L)+8))
	j = bq
	s = bs
	ai = br
	goto ao
j:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = at
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(P))) = j
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ar
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	au = 0
	goto i
ap:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	N = bz
	goto aq
ar:
	q = ai
	goto as
at:
	if q != 0 {
		C = s
		D = q
		goto f
	}
	if j&3 != 0 {
		C = s
		D = q
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if bC&31 != 12 {
		C = s
		D = q
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j+16)))
	ak = aj & -2
	al = ak
	A = aj
	B = ak
	goto au
av:
	O = al
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 27872248 {
		goto aA
	}
	am = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if am != 0 {
		O = am
		goto aF
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5088(m, B, 27872248)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		ar = A
		as = B
		at = 0
		goto j
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	ao = j + 20
	if A&1 != 0 {
		goto aG
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bI
aH:
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	au = bK
	goto i
aG:
	ap = ao
	goto aH
aC:
	m.StepsLeft = b - 1
	Fn5089(m, j, 25226640)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bM = m.G1
	if bM == aq {
		ar = C
		as = D
		at = aq
		goto j
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if t != 0 {
		h = t
		E = c
		goto d
	}
	f = t
	g = c
	goto a
w:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0&31 != 12 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = b1 & -2
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 27855776 {
		ax = 6
		goto aJ
	}
	aw = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if aw != 0 {
		Q = aw
		goto aI
	}
g:
	ax = 0
aJ:
	u = base.B2i32(ax == 0)
	goto x
y:
	ay = b2
	goto z
A:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 1) != 0 {
		goto aK
	}
	e = u
aL:
	b6 = m.G1
	if b6 == 0 {
		goto aM
	}
	aD = e
	goto B
aK:
	m.StepsLeft = b - 1
	b4 = Fn8079(m, c, 0)
	a = m.M
	b = m.StepsLeft
	az = 1
	b5 = m.G1
	if b5 == az {
		l = u
		n = c
		o = k
		p = az
		goto b
	}
	e = b4
	goto aL
aM:
	b7 = base.B2i32(e == 0)
	if e == 0 {
		f = e
		g = b7
		goto a
	}
	aA = e & 3
	if aA != 0 {
		f = e
		g = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = base.B2i32(aB&127007 != 28698)
	if aB&127007 != 28698 {
		f = e
		g = aC
		goto a
	}
	h = e
	E = aC
	goto d
C:
	if c == 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b9&31 != 12 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+16)))
	R = ca & -2
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 27855904 {
		aF = 6
		goto aO
	}
	aE = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if aE != 0 {
		R = aE
		goto aN
	}
h:
	aF = 0
aO:
	v = base.B2i32(aF == 0)
	goto D
E:
	aG = cb
	goto F
G:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 2) != 0 {
		goto aP
	}
	w = v
aQ:
	cf = m.G1
	if cf == 0 {
		goto aR
	}
	aH = w
	goto H
aP:
	m.StepsLeft = b - 1
	cd = Fn8081(m, c)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		l = v
		n = c
		o = k
		p = 2
		goto b
	}
	w = cd
	goto aQ
aR:
	if w != 0 {
		h = w
		E = c
		goto d
	}
	f = w
	g = c
	goto a
I:
	ch = base.B2i32(c == 0)
	if c == 0 {
		f = ch
		g = c
		goto a
	}
	aI = c & 3
	if aI != 0 {
		f = aI
		g = c
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = base.B2i32(aJ&31 != 12)
	if aJ&31 != 12 {
		f = ci
		g = c
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = base.B2i32(aK&-2 == 27757044)
	if aK&-2 == 27757044 {
		aO = aL
		S = c
		goto M
	}
	aM = aL
	goto J
K:
	aN = g
	goto L
N:
	m.StepsLeft = b
	return S
O:
	cm = *(*int32)(unsafe.Add(a, _consts[121]))
	F = cm
	goto P
Q:
	T = 0
	co = m.G1
	if co == 2 {
		goto aS
	}
	U = F
	V = 4
	G = 27757044
	aP = T
	aQ = T
aT:
	cy = m.G1
	if cy == 2 {
		goto aU
	}
	aR = T
aV:
	cF = m.G1
	if cF == 0 {
		goto aW
	}
	X = aP
	Y = aQ
aX:
	cK = m.G1
	aT = 0
	if base.B2i32(cK == aT)|base.B2i32(aR == aT) != 0 {
		goto aY
	}
	aU = G
aZ:
	cN = m.G1
	if cN == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cX = m.G1
	if cX == 1 {
		l = h
		n = F
		o = k
		p = 3
		goto b
	}
	d = aV
	goto R
aS:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(x)))
	cu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(x)+16))
	U = ct
	V = cu
	G = cv
	aP = cx
	aQ = cw
	goto aT
a1:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = X
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	aV = 0
	goto k
aU:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aR = cE
	goto aV
aW:
	cG = m.G0
	W = cG - 16
	m.G0 = W
	m.StepsLeft = b - 1
	aS = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aS
	cH = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+12)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+328)))
	X = cJ
	Y = W
	goto aX
aY:
	m.StepsLeft = b - 1
	cL = Fn5625(m, X, U, V, G)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto a1
	}
	aU = cL
	goto aZ
a0:
	m.G0 = Y + 16
	aV = aU
	goto k
S:
	H = k
	aX = k
	goto V
T:
	aW = Z
	goto U
W:
	aY = cY
	goto X
Y:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 4) != 0 {
		goto a2
	}
a3:
	goto Z
a2:
	m.StepsLeft = b - 1
	Fn5618(m, d, h)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		l = h
		n = d
		o = H
		p = 4
		goto b
	}
	goto a3
aa:
	I = h
	goto ab
ac:
	if I != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c6&8 != 0 {
		goto c
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn10572(m, d)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		l = I
		n = d
		o = H
		p = 5
		goto b
	}
	goto c
af:
	da = m.G1
	if da == 2 {
		goto a4
	}
	aa = d
a5:
	dh = m.G1
	di = m.G1
	if di == 2 {
		goto a6
	}
	aZ = 0
a7:
	if base.B2i32(dh == 0)|base.B2i32(aZ == 0) != 0 {
		goto a8
	}
a9:
	dq = m.G1
	if dq == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dB = m.G1
	if dB == 1 {
		l = I
		n = d
		o = H
		p = 6
		goto b
	}
	goto ag
a4:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aa = dg
	goto a5
ba:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	a0 = 4
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + a0
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = aa
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + a0
	goto l
a6:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aZ = do
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn8328(m, aa)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto ba
	}
	goto a9
ah:
	m.StepsLeft = b
	return d
}
func Fn7294(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aL, aM, aN, aO, aP, g, aQ, aR, aS, aT, aU, aV, aW, c, ae int32
	var P, af, Q, R, A, aX, aY, aZ, a0, a1, a2, a3, h, a4, a5, ag int32
	var e, x, a6, ah, B, a7, a8, a9, ba, bb, C, bc, bd, be, bf, D int32
	var ai, aj, ak, bg, bh, bi, bj, bk, bl, bm, S, bn, bo, T, E, F int32
	var U, bp, al, bq, br, G, bs, bt, am, an, bu, bv, ao, bw, ap, aq int32
	var bx, ar, as, by, bz, bA, bB, bC, bD, H, bE, bF, bG, at, bH, d int32
	var bI, bJ, au, V, av, aw, bK, bL, ax, i, j, W, bM, ay, bN, bO int32
	var bP, bQ, bR, az, bS, bT, I, aA, bU, X, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, aB, b3, b4, Y, b5, aC, b6, b7, Z, b8, b9, ca, cb, cc int32
	var cd, aD, ce, cf, cg, aE, aF, ch, k, ci, cj, n, ck, cl, cm, cn int32
	var co, cp, y, cq, cr, aG, aa, cs, aH, ab, ct, z, cu, cv, J, K int32
	var cw, cx, cy, aI, o, L, cz, cA, N, cB, cC, cD, aJ, O, aK, cE int32
	var cF, ac, ad, cG, cH, cI, p, q, r, s, t, u, v, w, cJ, cK int32
	var cL, cM, cN, cO, l, cP, cQ, cR int32
	f = 0
	aL = m.G1
	if aL == 2 {
		goto h
	}
	c = l0
	ae = f
	P = f
	af = f
	Q = f
	R = f
	A = f
i:
	aX = m.G1
	if aX == 2 {
		goto j
	}
	h = f
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	e = ae
	x = af
m:
	a6 = m.G1
	ah = 0
	if base.B2i32(a6 == ah)|base.B2i32(h == ah) != 0 {
		goto n
	}
	d = P
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	i = x
	j = Q
	W = R
q:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	k = W
s:
	ci = m.G1
	if ci == 0 {
		goto t
	}
	n = A
u:
	ck = m.G1
	if ck == 0 {
		goto v
	}
w:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	y = i
y:
	cq = m.G1
	if cq == 0 {
		goto z
	}
	z = y
b:
	cu = m.G1
	if cu == 0 {
		goto A
	}
	J = c
	K = e
B:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	cy = m.G1
	if cy == 0 {
		goto E
	}
	aI = J
	o = K
	L = z
F:
	cz = m.G1
	if cz == 0 {
		goto G
	}
	N = aI
H:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	aJ = N
	O = o
	aK = L
L:
	cE = m.G1
	if cE == 0 {
		goto M
	}
	ac = aJ
	ad = O
N:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
P:
	cI = m.G1
	if cI == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 28
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aQ
	ae = aW
	P = aV
	af = aR
	Q = aS
	R = aT
	A = aU
	goto i
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = w
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 28
	m.StepsLeft = b
	return 0
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	h = a3
	goto k
l:
	a5 = m.G0
	ag = a5 - 48
	m.G0 = ag
	e = ag
	x = 25268948
	goto m
n:
	B = 0
	a7 = m.G1
	if a7 == 2 {
		goto R
	}
	D = c
	ai = B
	aj = B
	ak = B
S:
	bg = m.G1
	if bg == 2 {
		goto T
	}
	S = B
U:
	bn = m.G1
	if bn == 0 {
		goto V
	}
	E = ai
	F = aj
	U = ak
W:
	bp = m.G1
	al = 0
	if base.B2i32(bp == al)|base.B2i32(S == al) != 0 {
		goto X
	}
	G = D
Y:
	bs = m.G1
	bt = m.G1
	if bt != 0 {
		goto Z
	}
	am = base.B2i32(G == 2)
aa:
	if am != 0 {
		goto ab
	}
	an = 1
ac:
	if an != 0 {
		goto ad
	}
	aq = E
ae:
	bx = m.G1
	if bx == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bH = m.G1
	if bH == 1 {
		p = c
		q = e
		r = P
		s = x
		t = Q
		u = R
		v = A
		w = 0
		goto a
	}
	d = at
	goto o
R:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	bd = *(*int32)(unsafe.Add(a, uint32(C)+8))
	be = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = bc
	ai = be
	aj = bf
	ak = bd
	goto S
d:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = as
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ar
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = E
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	at = 0
	goto c
T:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	S = bm
	goto U
V:
	bo = m.G0
	T = bo - 16
	m.G0 = T
	E = 2
	F = T + 15
	U = T
	goto W
X:
	m.StepsLeft = b - 1
	bq = Fn10571(m, D, F, 4931)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		ar = D
		as = 0
		goto d
	}
	G = bq
	goto Y
Z:
	am = F
	goto aa
ab:
	an = bs
	goto ac
ad:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(S == 1) != 0 {
		goto ag
	}
	ap = E
ah:
	aq = ap
	goto ae
ag:
	m.StepsLeft = b - 1
	bv = Fn9525(m, G)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bw = m.G1
	if bw == ao {
		ar = G
		as = ao
		goto d
	}
	ap = bv
	goto ah
af:
	m.G0 = U + 16
	at = aq
	goto c
p:
	if c == 0 {
		V = x
		goto e
	}
	if c&3 != 0 {
		V = x
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bJ&31 == 2 {
		goto ai
	}
	au = 25268948
aj:
	V = au
e:
	av = d + 16
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bK = base.B2i32(aw&32 == 0)
	if aw&32 == 0 {
		goto ak
	}
	bL = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = bL
al:
	i = V
	j = ax
	W = bK
	goto q
ai:
	au = 25192830
	goto aj
ak:
	ax = av
	goto al
r:
	ay = 0
	bN = m.G1
	if bN == 2 {
		goto am
	}
	I = d
	aA = ay
an:
	bU = m.G1
	if bU != 0 {
		goto ao
	}
	X = 0
ap:
	bV = m.G1
	bW = m.G1
	if bW == 2 {
		goto aq
	}
	aB = ay
ar:
	if base.B2i32(bV == 0)|base.B2i32(aB == 0) != 0 {
		goto as
	}
	Y = I
at:
	b5 = m.G1
	if b5 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = 1
	ch = m.G1
	if ch == aF {
		p = c
		q = e
		r = d
		s = i
		t = j
		u = W
		v = A
		w = aF
		goto a
	}
	k = aE
	goto s
av:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = I
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = X
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	aE = 0
	goto f
am:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(az)))
	bT = *(*int32)(unsafe.Add(a, uint32(az)+4))
	I = bS
	aA = bT
	goto an
ao:
	X = aA
	goto ap
aq:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aB = b2
	goto ar
as:
	m.StepsLeft = b - 1
	b3 = Fn4573(m, I)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto av
	}
	Y = b3
	goto at
au:
	if Y < 0 {
		Z = X
		goto g
	}
	aC = Y & 16777215
	b6 = *(*int32)(unsafe.Add(a, _consts[5]))
	if b6 <= aC {
		Z = 0
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aC<<4)+uint32(_consts[6])))
	Z = b7
g:
	aE = Z
	goto f
t:
	cj = *(*int32)(unsafe.Add(a, uint32(k+12)))
	n = base.B2i32(cj != 1)
	goto u
v:
	if n != 0 {
		z = i
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(k+71))))
	if cl&1 != 0 {
		z = i
		goto b
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cm == 35 {
		aI = c
		o = e
		L = i
		goto F
	}
	goto w
x:
	m.StepsLeft = b - 1
	co = Fn10578(m, d)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		p = c
		q = e
		r = d
		s = i
		t = j
		u = k
		v = n
		w = 2
		goto a
	}
	y = co
	goto y
z:
	if c == 0 {
		goto aw
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if cr&8220 != 0 {
		goto ax
	}
	aH = c
ay:
	ab = aH
az:
	ct = base.B2i32(ab != y)
	if ab != y {
		aJ = ct
		O = e
		aK = y
		goto L
	}
	m.G0 = e + 48
	m.StepsLeft = b
	return d
aw:
	ab = 0
	goto az
ax:
	aG = c
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if cs&8220 != 0 {
		aG = aa
		goto aA
	}
	aH = aa
	goto ay
A:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = d
	cv = *(*int32)(unsafe.Add(a, _consts[19]))
	J = cv
	K = e + 32
	goto B
C:
	m.StepsLeft = b - 1
	Fn5048(m, J, 25388154, K)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		p = J
		q = K
		r = d
		s = z
		t = j
		u = k
		v = n
		w = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	cA = *(*int32)(unsafe.Add(a, _consts[19]))
	N = cA
	goto H
I:
	m.StepsLeft = b - 1
	Fn5048(m, N, 25388039, o)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		p = N
		q = o
		r = d
		s = L
		t = j
		u = k
		v = n
		w = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = d
	cF = *(*int32)(unsafe.Add(a, _consts[19]))
	ac = cF
	ad = O + 16
	goto N
O:
	m.StepsLeft = b - 1
	Fn5048(m, ac, 25224459, ad)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		p = ac
		q = ad
		r = d
		s = aK
		t = j
		u = k
		v = n
		w = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aG, aH, aI, aJ, aK, n, aL, aM, aN, aO, aP, aQ, B, h, u int32
	var al, v, w, aR, aS, aT, aU, aV, aW, aX, j, aY, aZ, am, e, a0 int32
	var an, a1, a2, c, a3, a4, C, a5, D, E, F, a6, a7, a8, a9, ba int32
	var bb, T, bc, bd, be, G, U, V, bf, bg, bh, bi, bj, bk, bl, bm int32
	var ao, bn, bo, ap, bp, bq, br, bs, bt, bu, bv, W, bw, bx, by, aq int32
	var ar, bz, as, at, X, k, bA, bB, H, bC, f, x, bD, bE, I, J int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, K, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, au, bV, bW, av, bX, bY, bZ, b0, b1, b2, aw, b3, b4, b5, b6 int32
	var b7, ax, b8, Y, b9, d, L, ca, N, cb, Z, aa, ab, cc, cd, g int32
	var l, i, ce, ac, cf, O, y, z, cg, ch, ci, cj, ck, cl, P, cm int32
	var cn, co, cp, Q, ad, ae, af, cq, cr, cs, ct, cu, cv, cw, cx, ay int32
	var az, cy, cz, aA, cA, cB, cC, cD, cE, cF, cG, R, cH, cI, cJ, aB int32
	var cK, ag, cL, cM, S, ah, ai, aj, cN, aC, aD, aE, aF, cO, cP, ak int32
	var cQ, cR, cS, o, p, q, r, s, cT, cU, cV, cW, cX, cY, t, cZ int32
	var c0, c1 int32
	A = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	B = l0
	h = l1
	u = l2
	al = A
	v = A
	w = A
i:
	aR = m.G1
	if aR == 2 {
		goto j
	}
	j = A
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	e = al
m:
	a0 = m.G1
	an = 0
	if base.B2i32(a0 == an)|base.B2i32(j == an) != 0 {
		goto n
	}
	c = B
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	C = u
q:
	a5 = m.G1
	if a5 == 0 {
		goto r
	}
	D = C
	E = v
	F = w
s:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	as = D
u:
	at = as
	X = E
	k = F
v:
	bA = m.G1
	if bA == 0 {
		goto w
	}
	H = at
x:
	bC = m.G1
	if bC == 0 {
		goto y
	}
	f = H
	x = X
z:
	bD = m.G1
	if bD == 0 {
		goto A
	}
	J = x
B:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	Y = c
D:
	b9 = m.G1
	if b9 == 0 {
		g = Y
		l = f
		i = J
		goto a
	}
	d = Y
	L = J
c:
	ca = m.G1
	if ca == 0 {
		goto E
	}
	aa = f
	ab = L
F:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(j == 3) != 0 {
		goto G
	}
H:
	g = d
	l = aa
	i = ab
a:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	O = g
	y = l
	z = i
J:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(j == 4) != 0 {
		goto K
	}
	ag = O
L:
	cL = m.G1
	if cL == 0 {
		goto M
	}
N:
	S = ag
	ah = y
	ai = z
	aj = k
d:
	cN = m.G1
	if cN == 0 {
		goto O
	}
	aC = S
	aD = ah
	aE = ai
	aF = aj
P:
	cO = m.G1
	if cO == 0 {
		goto Q
	}
	ak = aC
R:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
T:
	cS = m.G1
	if cS == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 24
	aK = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	B = aL
	h = aQ
	u = aM
	al = aN
	v = aO
	w = aP
	goto i
b:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = s
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 24
	m.StepsLeft = b
	return 0
j:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	j = aX
	goto k
l:
	aZ = m.G0
	am = aZ - 16
	m.G0 = am
	e = am
	goto m
n:
	m.StepsLeft = b - 1
	a1 = Fn7323(m, B, h)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		o = B
		p = u
		q = v
		r = w
		s = 0
		goto b
	}
	c = a1
	goto o
p:
	if u != 0 {
		S = c
		ah = u
		ai = v
		aj = w
		goto d
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h+126))))
	C = base.B2i32(a4 != 1)
	goto q
r:
	if C != 0 {
		at = C
		X = v
		k = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	D = h + 72
	E = e + 8
	F = e + 12
	goto s
t:
	a7 = m.G1
	if a7 == 2 {
		goto V
	}
	G = D
	U = E
	V = F
W:
	bf = m.G1
	bg = m.G1
	if bg == 2 {
		goto X
	}
	ao = 0
Y:
	if base.B2i32(bf == 0)|base.B2i32(ao == 0) != 0 {
		goto Z
	}
	ap = G
aa:
	bp = m.G1
	if bp == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = 1
	bz = m.G1
	if bz == ar {
		o = c
		p = D
		q = E
		r = F
		s = ar
		goto b
	}
	as = aq
	goto u
V:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	bd = *(*int32)(unsafe.Add(a, uint32(T)+4))
	be = *(*int32)(unsafe.Add(a, uint32(T)+8))
	G = bc
	U = bd
	V = be
	goto W
ac:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(W))) = G
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	aq = 0
	goto e
X:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ao = bm
	goto Y
Z:
	m.StepsLeft = b - 1
	bn = Fn9409(m, G, U, V)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto ac
	}
	ap = bn
	goto aa
ab:
	aq = ap
	goto e
w:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(h+128))))
	H = base.B2i32(bB != 1)
	goto x
y:
	if H != 0 {
		g = c
		l = H
		i = X
		goto a
	}
	f = c & 3
	x = base.B2i32(c == 0)
	goto z
A:
	if x != 0 {
		d = c
		L = x
		goto c
	}
	if f != 0 {
		d = c
		L = x
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	I = bE&31 - 2
	switch I {
	case 0, 1:
		g = c
		l = f
		i = I
		goto a
	default:
		d = c
		L = I
		goto c
	case 3:
	}
	J = I
	goto B
C:
	bG = m.G1
	if bG == 2 {
		goto ad
	}
	K = c
ae:
	bN = m.G1
	bO = m.G1
	if bO == 2 {
		goto af
	}
	au = 0
ag:
	if base.B2i32(bN == 0)|base.B2i32(au == 0) != 0 {
		goto ah
	}
	av = K
ai:
	bX = m.G1
	if bX == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b8 = m.G1
	if b8 == 1 {
		o = c
		p = f
		q = J
		r = k
		s = 2
		goto b
	}
	Y = ax
	goto D
ad:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	K = bM
	goto ae
ak:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + aw
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = K
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + aw
	ax = 0
	goto f
af:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	au = bU
	goto ag
ah:
	m.StepsLeft = b - 1
	bV = Fn9484(m, K)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto ak
	}
	av = bV
	goto ai
aj:
	ax = av
	goto f
E:
	N = base.B2i32(d == 0)
	if d == 0 {
		g = d
		l = f
		i = N
		goto a
	}
	if f != 0 {
		g = d
		l = f
		i = N
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	Z = cb & 8
	if Z != 0 {
		g = d
		l = Z
		i = N
		goto a
	}
	aa = Z
	ab = N
	goto F
G:
	m.StepsLeft = b - 1
	Fn10572(m, d)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		o = d
		p = aa
		q = ab
		r = k
		s = 3
		goto b
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	ac = *(*int32)(unsafe.Add(a, uint32(h+96)))
	if ac == 0 {
		S = g
		ah = ac
		ai = i
		aj = k
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, _consts[122]))
	O = cf
	y = ac
	z = e + 12
	goto J
K:
	ch = m.G1
	if ch == 2 {
		goto al
	}
	Q = y
	ad = O
	ae = 1
	af = z
am:
	cq = m.G1
	cr = m.G1
	if cr == 2 {
		goto an
	}
	ay = 0
ao:
	if base.B2i32(cq == 0)|base.B2i32(ay == 0) != 0 {
		goto ap
	}
	aA = Q
aq:
	cA = m.G1
	if cA == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cK = m.G1
	if cK == 1 {
		o = O
		p = y
		q = z
		r = k
		s = 4
		goto b
	}
	ag = aB
	goto L
al:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 16
	cl = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(P)))
	cn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	co = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = cm
	ad = cn
	ae = co
	af = cp
	goto am
as:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = af
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	aB = 0
	goto g
an:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	ay = cx
	goto ao
ap:
	az = 1
	m.StepsLeft = b - 1
	cy = Fn10879(m, Q, ad, ae, af, az)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == az {
		goto as
	}
	aA = cy
	goto aq
ar:
	aB = aA
	goto g
M:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(h+124))))
	if cM == 0 {
		aC = ag
		aD = y
		aE = z
		aF = k
		goto P
	}
	goto N
O:
	m.G0 = e + 16
	m.StepsLeft = b
	return S
Q:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25239476
	cP = *(*int32)(unsafe.Add(a, _consts[23]))
	ak = cP
	goto R
S:
	m.StepsLeft = b - 1
	Fn5048(m, ak, 25201820, e)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		o = ak
		p = aD
		q = aE
		r = aF
		s = 5
		goto b
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7392(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ba, bb, bc, bd, be, E, bf, bg, bh, bi, i, aA, aB, aC, bj int32
	var bk, bl, bm, bn, bo, bp, l, bq, br, aD, F, f, d, bs, bt, r int32
	var bu, aE, bv, aF, bw, bx, V, by, aG, bz, s, bA, W, bB, bC, G int32
	var bD, bE, aH, c, j, bF, bG, t, bH, X, bI, bJ, aI, H, bK, Y int32
	var aJ, bL, bM, Z, aK, bN, bO, aa, aL, bP, bQ, aM, I, bR, ab, ac int32
	var bS, bT, aN, bU, bV, bW, bX, bY, bZ, b0, g, b1, b2, b3, b4, b5 int32
	var b6, b7, aO, b8, aP, b9, ca, cb, aQ, cc, cd, aR, aS, ce, cf, cg int32
	var ch, ci, cj, aT, ck, cl, cm, cn, co, aU, cp, J, cq, h, cr, ad int32
	var cs, ct, cu, cv, cw, ae, cx, cy, cz, K, aV, af, cA, cB, cC, cD int32
	var cE, cF, cG, L, cH, cI, aW, u, cJ, aX, cK, cL, v, cM, N, cN int32
	var O, cO, cP, cQ, P, cR, aY, cS, cT, Q, cU, cV, cW, ag, cX, cY int32
	var cZ, ah, ai, aj, c0, c1, c2, c3, c4, c5, ak, c6, c7, c8, c9, da int32
	var aZ, db, dc, e, dd, a0, al, am, an, de, df, ao, dg, dh, a1, ap int32
	var a2, a3, aq, n, ar, o, as, di, dj, at, a4, a5, a6, R, S, dk int32
	var dl, dm, au, av, aw, ax, dn, do, ay, dp, dq, a7, T, a8, a9, p int32
	var q, k, dr, w, x, y, ds, dt, du, az, dv, dw, dx, z, A, B int32
	var C, dy, dz, dA, dB, dC, dD, U, dE, dF, dG int32
	D = 0
	ba = m.G1
	if ba == 2 {
		goto q
	}
	i = l0
	aA = D
	aB = D
	aC = D
r:
	bj = m.G1
	if bj == 2 {
		goto s
	}
	l = D
t:
	bq = m.G1
	if bq == 0 {
		goto u
	}
	F = aA
	f = aB
	d = aC
v:
	bs = m.G1
	if bs == 0 {
		goto w
	}
	r = F
x:
	bu = m.G1
	if r != 0 {
		goto y
	}
	aE = 1
z:
	if aE != 0 {
		goto A
	}
	aG = r
B:
	bz = m.G1
	if bz != 0 {
		goto C
	}
	s = f + 12
D:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(l == 1) != 0 {
		goto E
	}
	G = i
F:
	bD = m.G1
	if bD == 0 {
		goto G
	}
	c = G
	j = s
H:
	bF = m.G1
	if bF == 0 {
		goto I
	}
J:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(l == 2) != 0 {
		goto K
	}
	J = c
L:
	cq = m.G1
	if base.B2i32(cq == 0)&base.B2i32(J == 2) != 0 {
		w = J
		x = j
		y = d
		goto c
	}
	h = J
g:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(l == 3) != 0 {
		goto M
	}
N:
	da = m.G1
	if da == 0 {
		goto O
	}
	a8 = h
	a9 = j
P:
	p = a8
	q = a9
	k = d
a:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	w = p
	x = q
	y = k
c:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	az = w
S:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(l == 4) != 0 {
		goto T
	}
U:
	dx = m.G1
	if dx == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	bg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = bf
	aA = bi
	aB = bg
	aC = bh
	goto r
b:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = C
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(U))) = z
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = B
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	m.StepsLeft = b
	return 0
s:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	l = bp
	goto t
u:
	br = m.G0
	aD = br - 16
	m.G0 = aD
	F = base.B2i32(i == 2)
	f = aD
	d = 0
	goto v
w:
	if F != 0 {
		p = i
		q = F
		k = d
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[123]))
	r = bt
	goto x
y:
	aE = bu
	goto z
A:
	bv = m.G1
	aF = 0
	if base.B2i32(bv == aF)|base.B2i32(l == aF) != 0 {
		goto W
	}
	V = r
X:
	by = m.G1
	if by == 0 {
		goto Y
	}
Z:
	aG = V
	goto B
W:
	m.StepsLeft = b - 1
	bw = Fn9958(m, 25253266, 4)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		z = i
		A = r
		B = d
		C = 0
		goto b
	}
	V = bw
	goto X
Y:
	*(*int32)(unsafe.Add(a, _consts[123])) = V
	goto Z
C:
	s = aG
	goto D
E:
	W = 1
	m.StepsLeft = b - 1
	bB = Fn4464(m, i, 28506352, 0, W, s)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == W {
		z = i
		A = s
		B = d
		C = W
		goto b
	}
	G = bB
	goto F
G:
	bE = base.B2i32(G == 0)
	if G == 0 {
		p = bE
		q = s
		k = d
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = aH
	j = base.B2i32(aH&255 == 14)
	goto H
I:
	if j == 0 {
		goto aa
	}
ab:
	t = 0
	bH = m.G0
	X = bH - 16
	if c == t {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if bI&31 != 20 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = bJ
h:
	h = ac
	goto g
i:
	goto J
ac:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS&31 == 5 {
		h = c
		goto g
	}
	goto i
j:
	if c != 2 {
		goto i
	}
	p = c
	q = j
	k = d
	goto a
aa:
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&31 != 20 {
		goto ac
	}
	goto ab
d:
	if 44799 < uint32(c) {
		goto ad
	}
	aI = 8
ae:
	H = int32(uint32(c) >> (uint(aI) % 32))
	if H == 0 {
		ab = t
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, _consts[124]))
	if uint32(bK) <= uint32(H) {
		ab = t
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = Y
	aJ = Y + 20
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(Y+16))))
	if bL&1 == 0 {
		goto af
	}
	Z = aJ
ag:
	aK = int32(uint32(H) >> 9)
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(bN) <= uint32(aK) {
		I = t
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(bO+aK<<2)))
	if aa == 0 {
		I = t
		goto l
	}
	aL = aa + 20
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aa+16))))
	if bP&1 == 0 {
		goto ah
	}
	aM = aL
ai:
	I = aM + H&511<<3 + 8
l:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = X + 12
	if I == 0 {
		goto aj
	}
	bR = *(*int32)(unsafe.Add(a, uint32(I+4)))
	ab = bR
k:
	ac = ab
	goto h
ad:
	aI = 12
	goto ae
af:
	bM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Z = bM
	goto ag
ah:
	bQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = bQ
	goto ai
aj:
	ac = 0
	goto h
K:
	aN = 0
	bU = m.G1
	if bU == 2 {
		goto ak
	}
	g = c
al:
	b1 = m.G1
	if b1 == 2 {
		goto am
	}
	aO = aN
an:
	b8 = m.G1
	if b8 != 0 {
		goto ao
	}
	aP = base.B2i32(g == 0)
ap:
	b9 = m.G1
	if b9 == 0 {
		goto aq
	}
ar:
	cb = m.G1
	aQ = 0
	if base.B2i32(cb == aQ)|base.B2i32(aO == aQ) != 0 {
		goto as
	}
	aR = g
at:
	aS = aR
au:
	ce = m.G1
	if ce == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cp = m.G1
	if cp == 1 {
		z = c
		A = j
		B = d
		C = 2
		goto b
	}
	J = aU
	goto L
ak:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	g = b0
	goto al
aw:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aT = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aT
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = g
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + aT
	aU = 0
	goto m
am:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aO = b7
	goto an
ao:
	aP = aN
	goto ap
aq:
	if aP != 0 {
		goto n
	}
	if g&3 != 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if ca&31 == 5 {
		aS = g
		goto au
	}
n:
	goto ar
as:
	m.StepsLeft = b - 1
	cc = Fn7637(m, g, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto aw
	}
	aR = cc
	goto at
av:
	aU = aS
	goto m
M:
	ad = 0
	cs = m.G1
	if cs == 2 {
		goto ax
	}
	K = h
	aV = ad
	af = ad
ay:
	cA = m.G1
	if cA == 2 {
		goto az
	}
	L = ad
aA:
	cH = m.G1
	if cH == 0 {
		goto aB
	}
	u = aV
aC:
	cJ = m.G1
	aX = 0
	if base.B2i32(cJ == aX)|base.B2i32(L == aX) != 0 {
		goto aD
	}
	v = K
aE:
	cM = m.G1
	if cM != 0 {
		goto aF
	}
	N = base.B2i32(v == -1)
aG:
	cN = m.G1
	if cN == 0 {
		goto aH
	}
	P = v
aI:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(L == 1) != 0 {
		goto aJ
	}
aK:
	cT = m.G1
	if cT == 0 {
		goto aL
	}
	Q = P
o:
	cU = m.G1
	if cU == 0 {
		goto aM
	}
	ag = Q
aN:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(L == 2) != 0 {
		goto aO
	}
aP:
	cZ = m.G1
	if cZ == 0 {
		goto aQ
	}
p:
	c9 = m.G1
	if c9 == 1 {
		z = h
		A = j
		B = d
		C = 3
		goto b
	}
	goto N
ax:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 12
	cw = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(ae)))
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	K = cx
	aV = cz
	af = cy
	goto ay
e:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aj
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ah
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ai
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 12
	goto p
az:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	L = cG
	goto aA
aB:
	cI = m.G0
	aW = cI - 16
	m.G0 = aW
	u = aW
	goto aC
aD:
	m.StepsLeft = b - 1
	cK = Fn4573(m, K)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		ah = K
		ai = af
		aj = 0
		goto e
	}
	v = cK
	goto aE
aF:
	N = af
	goto aG
aH:
	if N != 0 {
		cQ = *(*int32)(unsafe.Add(a, _consts[19]))
		P = cQ
		goto aI
	}
	if 3 <= uint32(v) {
		goto aR
	}
aS:
	m.G0 = u + 16
	goto p
aR:
	m.StepsLeft = b - 1
	O = Fn4580(m, v)
	a = m.M
	b = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if cO != 1 {
		Q = O
		goto o
	}
	m.StepsLeft = b - 1
	cP = Fn4570(m, O)
	a = m.M
	b = m.StepsLeft
	if cP != 0 {
		Q = O
		goto o
	}
	goto aS
aJ:
	m.StepsLeft = b - 1
	Fn5048(m, P, 25186925, 0)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cS = m.G1
	if cS == aY {
		ah = P
		ai = N
		aj = aY
		goto e
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	cV = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cV
	cW = *(*int32)(unsafe.Add(a, _consts[126]))
	ag = cW
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5048(m, ag, 25205882, u)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		ah = ag
		ai = N
		aj = 2
		goto e
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aZ = h + 16
	db = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if db&32 != 0 {
		goto aT
	}
	e = aZ
aU:
	dd = *(*int32)(unsafe.Add(a, uint32(h+12)))
	a0 = dd - 2
	switch a0 {
	case 0:
		goto aV
	default:
		w = a0
		x = e
		y = d
		goto c
	case 2:
		goto aW
	}
aT:
	dc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	e = dc
	goto aU
aV:
	av = e
	aw = 25221863
	ax = 2
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 0 {
		goto aY
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	ay = 1
	dp = int32(*(*int8)(unsafe.Add(a, uint32(do)+uint32(_consts[127]))))
	dq = int32(*(*int8)(unsafe.Add(a, uint32(dn)+uint32(_consts[127]))))
	a7 = dp - dq
	if a7 == 0 {
		av = av + ay
		aw = aw + ay
		ax = ax - ay
		goto aX
	}
	T = a7
aZ:
	if T != 0 {
		w = T
		x = e
		y = d
		goto c
	}
	a8 = T
	a9 = e
	goto P
aW:
	al = e
	am = 25235746
	an = 4
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 0 {
		goto a1
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	ao = 1
	dg = int32(*(*int8)(unsafe.Add(a, uint32(df)+uint32(_consts[127]))))
	dh = int32(*(*int8)(unsafe.Add(a, uint32(de)+uint32(_consts[127]))))
	a1 = dg - dh
	if a1 == 0 {
		al = al + ao
		am = am + ao
		an = an - ao
		goto a0
	}
	ap = a1
a2:
	if ap == 0 {
		goto a3
	}
	a2 = 25226879
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a3 != 0 {
		goto a4
	}
	a6 = a2
a5:
	R = a6
	S = 0
f:
	m.StepsLeft = b - 1
	dk = Fn12677(m, S)
	a = m.M
	b = m.StepsLeft
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	m.StepsLeft = b - 1
	dm = Fn12677(m, dl)
	a = m.M
	b = m.StepsLeft
	au = dk - dm
	if au != 0 {
		w = au
		x = e
		y = d
		goto c
	}
	p = au
	q = e
	k = 2
	goto a
a1:
	ap = 0
	goto a2
a3:
	p = ap
	q = e
	k = 1
	goto a
a4:
	aq = e + 1
	n = a2
	ar = 3
	o = a3
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if as == 0 {
		R = n
		S = o
		goto f
	}
	if ar == 0 {
		R = n
		S = o
		goto f
	}
	if o != as {
		goto a7
	}
a8:
	at = 1
	a4 = n + at
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if a5 != 0 {
		aq = aq + at
		n = a4
		ar = ar - at
		o = a5
		goto a6
	}
	a6 = a4
	goto a5
a7:
	m.StepsLeft = b - 1
	di = Fn12677(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dj = Fn12677(m, as)
	a = m.M
	b = m.StepsLeft
	if di != dj {
		R = n
		S = o
		goto f
	}
	goto a8
aY:
	T = 0
	goto aZ
Q:
	m.G0 = f + 16
	m.StepsLeft = b
	return k
R:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	du = *(*int32)(unsafe.Add(a, _consts[3]))
	az = du
	goto S
T:
	m.StepsLeft = b - 1
	Fn5048(m, az, 25388278, f)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		z = az
		A = x
		B = y
		C = 4
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7411(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aU, aV, aW, aX, aY, h, aZ, a0, a1, o, c, af, a2, a3, a4 int32
	var a5, a6, a7, a8, i, a9, ba, ag, P, d, bb, ah, ai, bc, bd, aj int32
	var z, p, be, ak, al, bf, bg, bh, bi, A, bj, Q, bk, bl, R, bm int32
	var S, B, bn, bo, bp, bq, br, bs, am, bt, C, bu, bv, bw, bx, by int32
	var bz, bA, T, bB, an, bC, bD, bE, ao, ap, bF, aq, bG, bH, bI, ar int32
	var bJ, bK, bL, bM, bN, bO, as, bP, bQ, bR, bS, U, V, bT, at, bU int32
	var D, E, bV, W, bW, bX, bY, bZ, b0, j, b1, b2, b3, b4, b5, b6 int32
	var X, F, G, H, au, av, b7, b8, b9, ca, cb, cc, cd, Y, ce, cf int32
	var Z, aw, cg, ch, ci, I, J, aa, cj, ax, ay, ck, cl, f, cm, cn int32
	var az, K, L, ab, co, aA, aB, aC, cp, aD, aE, aF, aG, cq, aH, cr int32
	var cs, aI, aJ, aK, aL, ct, cu, cv, cw, cx, cy, k, cz, cA, cB, aM int32
	var cC, e, cD, cE, cF, cG, q, cH, r, s, t, cI, cJ, cK, cL, cM int32
	var cN, l, cO, cP, cQ int32
	var ac, cR, cS, cT, u, aN, v, cU, w, cV, cW, ad, cX, n, aO, aP float64
	var aQ, aR, aS, aT, g, ae, N, x, y float64
	O = 0
	ac = float64(0)
	aU = m.G1
	if aU == 2 {
		goto k
	}
	o = l0
	c = l1
	af = O
	u = ac
	aN = ac
	v = ac
l:
	a2 = m.G1
	if a2 == 2 {
		goto m
	}
	i = O
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	P = O
	d = af
	w = aN
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	ai = P
r:
	bc = m.G1
	if bc == 0 {
		goto s
	}
	z = o
	p = c
t:
	be = m.G1
	ak = 0
	if base.B2i32(be == ak)|base.B2i32(i == ak) != 0 {
		goto u
	}
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	A = z
x:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	R = p
z:
	bm = m.G1
	if bm == 0 {
		q = R
		goto b
	}
	S = A
	B = R
A:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	aT = u
C:
	U = S
	V = B
	g = aT
d:
	bT = m.G1
	if bT == 0 {
		goto D
	}
	D = U
	E = V
	N = v
E:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
	e = E
G:
	cD = m.G1
	if cD == 0 {
		goto H
	}
I:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(i == 4) != 0 {
		goto J
	}
K:
	q = e
b:
	cH = m.G1
	if cH == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 36
	aY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cR = *(*float64)(unsafe.Add(a, uint32(h)+12))
	cS = *(*float64)(unsafe.Add(a, uint32(h)+20))
	cT = *(*float64)(unsafe.Add(a, uint32(h)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = aZ
	c = a1
	af = a0
	u = cR
	aN = cS
	v = cT
	goto l
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = t
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l)+12)) = x
	*(*float64)(unsafe.Add(a, uint32(l)+20)) = w
	*(*float64)(unsafe.Add(a, uint32(l)+28)) = y
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 36
	m.StepsLeft = b
	return 0
m:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	i = a8
	goto n
o:
	ba = m.G0
	ag = ba - 16
	m.G0 = ag
	cU = *(*float64)(unsafe.Add(a, uint32(o+12)))
	P = base.B2i32(c&1 == 0)
	d = ag
	w = cU
	goto p
q:
	if P != 0 {
		ai = base.B2i32(c == 0)
		goto r
	}
	ah = c >> 1
	U = ah
	V = c
	g = base.F64_convert_i32_s(ah)
	goto d
s:
	if ai != 0 {
		goto e
	}
	if c&2 != 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bd&31 - 4 {
	case 0:
		goto M
	default:
	case 6:
		S = o
		B = c
		goto A
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	z = d + 12
	p = d + 8
	goto t
M:
	aj = c + 12
	cV = *(*float64)(unsafe.Add(a, uint32(aj)))
	U = aj
	V = c
	g = cV
	goto d
u:
	al = 1
	m.StepsLeft = b - 1
	Fn7398(m, z, p, al)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == al {
		r = z
		s = p
		x = u
		y = v
		t = 0
		goto a
	}
	goto v
w:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = bi
	goto x
y:
	Q = 1
	m.StepsLeft = b - 1
	bk = Fn10846(m, A, 47, Q, d)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == Q {
		r = A
		s = p
		x = u
		y = v
		t = Q
		goto a
	}
	R = bk
	goto z
B:
	bo = m.G1
	if bo == 2 {
		goto N
	}
	C = B
	ad = float64(0)
O:
	bu = m.G1
	if bu == 2 {
		goto P
	}
	T = 0
Q:
	bB = m.G1
	an = 0
	if base.B2i32(bB == an)|base.B2i32(T == an) != 0 {
		goto R
	}
	n = ad
S:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto T
	}
	ao = base.F64_ne(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000)))
U:
	if ao != 0 {
		goto V
	}
	ap = 1
W:
	if ap != 0 {
		goto X
	}
	aQ = n
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bS = m.G1
	if bS == 1 {
		r = S
		s = B
		x = u
		y = v
		t = 2
		goto a
	}
	aT = aS
	goto C
N:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 12
	bs = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(am)))
	cW = *(*float64)(unsafe.Add(a, uint32(am)+4))
	C = bt
	ad = cW
	goto O
g:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ar
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(as))) = C
	*(*float64)(unsafe.Add(a, uint32(as)+4)) = aR
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	aS = float64(0)
	goto f
P:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	T = bA
	goto Q
R:
	m.StepsLeft = b - 1
	cX = Fn4246(m, C)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		aR = ad
		ar = 0
		goto g
	}
	n = cX
	goto S
T:
	ao = C
	goto U
V:
	ap = bD
	goto W
X:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(T == 1) != 0 {
		goto aa
	}
ab:
	bH = m.G1
	if bH != 0 {
		goto ac
	}
	if base.F64_lt(n, float64(0)) != 0 {
		goto ad
	}
	aO = math.Float64frombits(uint64(0x7ff0000000000000))
ae:
	aP = aO
af:
	aQ = aP
	goto Y
aa:
	m.StepsLeft = b - 1
	Fn5066(m, 25273452, 0)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bG = m.G1
	if bG == aq {
		aR = n
		ar = aq
		goto g
	}
	goto ab
ac:
	aP = n
	goto af
ad:
	aO = math.Float64frombits(uint64(0xfff0000000000000))
	goto ae
Z:
	aS = aQ
	goto f
D:
	if base.F64_ne(g, float64(0)) != 0 {
		ae = base.F64_div(w, g)
		goto h
	}
	if base.F64_eq(w, float64(0)) != 0 {
		ae = math.Float64frombits(uint64(0x7ff8000000000000))
		goto h
	}
	ae = base.F64_mul(base.F64_mul(w, base.F64_copysign(float64(1), g)), math.Float64frombits(uint64(0x7ff0000000000000)))
h:
	at = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	bU = *(*int32)(unsafe.Add(a, _consts[22]))
	D = at
	E = bU
	N = ae
	goto E
F:
	W = 0
	bW = m.G1
	if bW == 2 {
		goto ag
	}
	X = D
	F = E
	G = 4
	H = 20
	au = W
	av = W
ah:
	b7 = m.G1
	if b7 == 2 {
		goto ai
	}
	Y = W
aj:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
	I = X
	J = au
	aa = av
al:
	cj = m.G1
	ax = 0
	if base.B2i32(cj == ax)|base.B2i32(Y == ax) != 0 {
		goto am
	}
	f = I
an:
	cm = m.G1
	cn = m.G1
	if cn != 0 {
		goto ao
	}
	az = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if f&3 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if K&31 != 26 {
		goto c
	}
	if K&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K & -131078
	aB = K
	aC = az
ap:
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	aD = aB
	aE = aC
	aF = base.B2i32(cp&64 == 0)
aq:
	if aF != 0 {
		goto ar
	}
	aG = 1
as:
	if aG != 0 {
		goto at
	}
au:
	cs = m.G1
	if cs == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cC = m.G1
	if cC == 1 {
		r = D
		s = E
		x = g
		y = N
		t = 3
		goto a
	}
	e = aM
	goto G
ag:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 24
	b0 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = b1
	F = b6
	G = b2
	H = b3
	au = b4
	av = b5
	goto ah
j:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aL
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aa
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 24
	aM = 0
	goto i
ai:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	Y = cd
	goto aj
ak:
	cf = m.G0
	Z = cf - 16
	m.G0 = Z
	aw = 12
	cg = *(*int32)(unsafe.Add(a, uint32(X+28)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+aw)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+328)))
	I = ci
	J = Z
	aa = Z + aw
	goto al
am:
	ay = 1
	m.StepsLeft = b - 1
	ck = Fn5611(m, I, F, G, ay, H, aa)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == ay {
		aI = I
		aJ = G
		aK = H
		aL = 0
		goto j
	}
	f = ck
	goto an
ao:
	aD = G
	aE = H
	aF = F
	goto aq
c:
	L = int32(uint32(az-12) >> 2)
	ab = 127
	co = base.B2i32(uint32(L) < uint32(ab))
	if uint32(L) < uint32(ab) {
		goto aw
	}
	aA = ab
ax:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aA<<19 | 1610612736
	aB = co
	aC = L
	goto ap
aw:
	aA = L
	goto ax
ar:
	aG = cm
	goto as
at:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(Y == 1) != 0 {
		goto ay
	}
az:
	goto au
ay:
	m.StepsLeft = b - 1
	Fn5612(m, f)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cr = m.G1
	if cr == aH {
		aI = f
		aJ = aD
		aK = aE
		aL = aH
		goto j
	}
	goto az
av:
	m.G0 = J + 16
	aM = f
	goto i
H:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = N
	if e == 0 {
		q = e
		goto b
	}
	if e&3 != 0 {
		q = e
		goto b
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cE&8 != 0 {
		q = e
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn10572(m, e)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		r = D
		s = e
		x = g
		y = N
		t = 4
		goto a
	}
	goto K
L:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
}
func Fn7418(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aT, aU, aV, aW, aX, k, aY, aZ, a0, a1, h, c, ae, N, a2 int32
	var a3, a4, a5, a6, a7, a8, i, a9, O, ba, bb, af, ag, ah, P, bc int32
	var ai, aj, bd, be, bf, bg, bh, l, bi, bj, bk, n, Q, ak, bl, bm int32
	var bn, bo, bp, bq, br, A, bs, bt, al, R, o, bu, am, an, ao, ap int32
	var aq, ar, S, bv, as, bw, bx, B, by, bz, at, bA, C, bB, bC, bD int32
	var p, bE, au, av, j, bF, T, U, bG, bH, bI, bJ, bK, bL, q, bM int32
	var bN, bO, aw, bP, r, bQ, s, ax, bR, ay, bS, az, d, D, bT, E int32
	var bU, bV, t, bW, aA, bX, bY, aB, bZ, V, b0, F, b1, W, b2, b3 int32
	var b4, b5, b6, G, b7, b8, b9, ca, H, X, Y, Z, cb, cc, cd, ce int32
	var cf, cg, ch, ci, aC, aD, cj, ck, aE, cl, cm, cn, co, cp, cq, cr int32
	var I, cs, ct, cu, aF, cv, f, cw, cx, aG, aH, cy, cz, cA, J, cB int32
	var aI, aJ, aK, cC, aL, u, aa, cD, cE, cF, aM, aN, cG, v, w, x int32
	var cH, cI, cJ, cK, cL, cM, y, cN, cO, cP int32
	var cQ, aO, ab, e, aP, cR, cS, aQ, aR, ac, g, cT, aS, cU, ad, K float64
	var z float64
	L = 0
	aT = m.G1
	if aT == 2 {
		goto h
	}
	h = l0
	c = l1
	ae = L
	aO = float64(0)
	N = L
i:
	a2 = m.G1
	if a2 == 2 {
		goto j
	}
	i = L
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	O = ae
	e = aO
m:
	ba = m.G1
	if ba|O == 0 {
		goto n
	}
	P = O
o:
	bc = m.G1
	ai = 0
	if base.B2i32(bc == ai)|base.B2i32(i == ai) != 0 {
		goto p
	}
	r = c
q:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	s = r
	ax = P
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
	d = s
	D = ax
c:
	bT = m.G1
	if bT != 0 {
		goto u
	}
	E = base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000)))
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	t = E
x:
	bW = m.G1
	if t != 0 {
		goto y
	}
	aA = 1
z:
	if aA != 0 {
		goto A
	}
	F = t
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	f = F
D:
	cw = m.G1
	cx = m.G1
	if cx != 0 {
		goto E
	}
	if f == 10 {
		u = d
		aa = f
		goto e
	}
	aG = base.B2i32(f&-3 == 0)
F:
	if aG != 0 {
		goto G
	}
	aH = 1
H:
	if aH != 0 {
		goto I
	}
	aK = d
J:
	cC = m.G1
	if cC == 0 {
		goto K
	}
	u = aK
	aa = f
e:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
	aM = u
M:
	aN = aM
N:
	cG = m.G1
	if cG == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cQ = *(*float64)(unsafe.Add(a, uint32(k)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = aY
	c = a1
	ae = aZ
	aO = cQ
	N = a0
	goto i
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = x
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(y)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = N
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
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
	i = a8
	goto k
l:
	ab = *(*float64)(unsafe.Add(a, uint32(h+12)))
	if base.F64_ne(ab, ab) == 0 {
		O = c & 1
		e = ab
		goto m
	}
	m.StepsLeft = b
	return 2
n:
	bb = base.B2i32(c == 0)
	if c == 0 {
		d = c
		D = bb
		goto c
	}
	af = c & 2
	if af != 0 {
		d = c
		D = af
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = base.B2i32(ag&31 != 10)
	if ag&31 != 10 {
		s = c
		ax = ah
		goto s
	}
	P = ah
	goto o
p:
	aj = 0
	aP = float64(0)
	bd = m.G1
	if bd == 2 {
		goto P
	}
	n = c
	Q = h
	aQ = aP
	aR = aP
	ak = aj
Q:
	bl = m.G1
	if bl == 2 {
		goto R
	}
	A = aj
S:
	bs = m.G1
	if bs == 0 {
		goto T
	}
	R = Q
	g = aQ
	o = ak
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
	S = R
	ad = g
	K = aR
W:
	bv = m.G1
	as = 0
	if base.B2i32(bv == as)|base.B2i32(A == as) != 0 {
		goto X
	}
	B = S
Y:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(A == 1) != 0 {
		goto Z
	}
	C = B
aa:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(A == 2) != 0 {
		goto ab
	}
	p = C
ac:
	bE = m.G1
	if bE == 0 {
		goto ad
	}
	av = p
ae:
	j = av
b:
	bF = m.G1
	if bF == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bP = m.G1
	if bP == 1 {
		v = c
		w = P
		x = 0
		goto a
	}
	r = aw
	goto q
P:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 28
	bh = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	cR = *(*float64)(unsafe.Add(a, uint32(l)+8))
	cS = *(*float64)(unsafe.Add(a, uint32(l)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = bi
	Q = bk
	aQ = cR
	aR = cS
	ak = bj
	goto Q
d:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = U
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = T
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = ad
	*(*float64)(unsafe.Add(a, uint32(q)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 28
	aw = 0
	goto f
R:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	A = br
	goto S
T:
	bt = m.G0
	al = bt - 16
	m.G0 = al
	ac = *(*float64)(unsafe.Add(a, uint32(Q+12)))
	R = base.F64_eq(ac, ac)
	g = ac
	o = al
	goto U
V:
	if R == 0 {
		goto ag
	}
	if base.F64_eq(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	cT = Fn12612(m, g, o+8)
	a = m.M
	b = m.StepsLeft
	an = 0
	ao = base.B2i32(n&1 == an)
	if ao == an {
		goto ai
	}
	cU = *(*float64)(unsafe.Add(a, uint32(o)+8))
	S = ao
	ad = cU
	K = cT
	goto W
ag:
	j = 2
	goto b
ah:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aj
	}
	am = 3
ak:
	j = am
	goto b
aj:
	am = -1
	goto ak
ai:
	ap = 1
	aS = base.F64_convert_i32_s(n >> (uint(ap) % 32))
	if base.F64_gt(aS, g) != 0 {
		goto al
	}
	aq = ap
am:
	if base.F64_gt(g, aS) != 0 {
		goto an
	}
	ar = aq
ao:
	j = ar
	goto b
al:
	aq = 3
	goto am
an:
	ar = -1
	goto ao
X:
	m.StepsLeft = b - 1
	bw = Fn4244(m, ad)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		T = S
		U = 0
		goto d
	}
	B = bw
	goto Y
Z:
	m.StepsLeft = b - 1
	bz = Fn4205(m, B)
	a = m.M
	b = m.StepsLeft
	at = 1
	bA = m.G1
	if bA == at {
		T = B
		U = at
		goto d
	}
	C = bz
	goto aa
ab:
	m.StepsLeft = b - 1
	bC = Fn4248(m, n, C)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		T = C
		U = 2
		goto d
	}
	p = bC
	goto ac
ad:
	if base.F64_eq(K, float64(0)) != 0 {
		j = p
		goto b
	}
	if p != 1 {
		j = p
		goto b
	}
	if base.F64_lt(K, float64(0)) != 0 {
		goto ap
	}
	au = -1
aq:
	av = au
	goto ae
ap:
	au = 3
	goto aq
af:
	m.G0 = o + 16
	aw = j
	goto f
r:
	if r&1 == 0 {
		aN = r
		goto N
	}
	m.StepsLeft = b
	return 1 - r&-2
t:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	bS = base.B2i32(ay&31 != 4)
	if ay&31 != 4 {
		d = s
		D = bS
		goto c
	}
	z = *(*float64)(unsafe.Add(a, uint32(s+12)))
	if base.F64_ne(z, z) != 0 {
		goto ar
	}
	if base.F64_eq(e, z) != 0 {
		goto as
	}
	if base.F64_gt(e, z) != 0 {
		goto at
	}
	if base.F64_lt(e, z) != 0 {
		goto au
	}
	az = 2
av:
	m.StepsLeft = b
	return az
ar:
	m.StepsLeft = b
	return 2
as:
	m.StepsLeft = b
	return 1
at:
	m.StepsLeft = b
	return 3
au:
	az = -1
	goto av
u:
	E = D
	goto v
w:
	if E != 0 {
		u = d
		aa = E
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, _consts[128]))
	t = bV
	goto x
y:
	aA = bW
	goto z
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(i == 1) != 0 {
		goto aw
	}
	V = t
ax:
	b0 = m.G1
	if b0 == 0 {
		goto ay
	}
az:
	F = V
	goto B
aw:
	m.StepsLeft = b - 1
	bY = Fn9958(m, 25329890, 9)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bZ = m.G1
	if bZ == aB {
		v = d
		w = t
		x = aB
		goto a
	}
	V = bY
	goto ax
ay:
	*(*int32)(unsafe.Add(a, _consts[128])) = V
	goto az
C:
	W = 0
	b2 = m.G1
	if b2 == 2 {
		goto aA
	}
	H = d
	X = F
	Y = W
	Z = W
aB:
	cb = m.G1
	cc = m.G1
	if cc == 2 {
		goto aC
	}
	aC = W
aD:
	if base.B2i32(cb == 0)|base.B2i32(aC == 0) != 0 {
		goto aE
	}
	aE = H
aF:
	cl = m.G1
	if cl == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cv = m.G1
	if cv == 1 {
		v = d
		w = F
		x = 2
		goto a
	}
	f = aF
	goto D
aA:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 16
	b6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	b8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = b7
	X = b8
	Y = b9
	Z = ca
	goto aB
aH:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aD
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Z
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 16
	aF = 0
	goto g
aC:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aC = ci
	goto aD
aE:
	aD = 0
	m.StepsLeft = b - 1
	cj = Fn10861(m, H, X, Y, Z, 10, aD)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto aH
	}
	aE = cj
	goto aF
aG:
	aF = aE
	goto g
E:
	aG = N
	goto F
G:
	aH = cw
	goto H
I:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 3) != 0 {
		goto aI
	}
	J = d
aJ:
	cB = m.G1
	if cB == 0 {
		goto aK
	}
	aK = J
	goto J
aI:
	m.StepsLeft = b - 1
	cz = Fn4201(m, f, h, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		v = d
		w = f
		x = 3
		goto a
	}
	J = cz
	goto aJ
aK:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aL
	}
	aI = (J ^ -1) >> 31
aM:
	aJ = 1
	m.StepsLeft = b
	return aI<<(uint(aJ)%32) | aJ
aL:
	aI = base.B2i32(J <= 0)
	goto aM
K:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aN
	}
	aL = -1
aO:
	m.StepsLeft = b
	return aL
aN:
	aL = 3
	goto aO
L:
	m.StepsLeft = b - 1
	cE = Fn7400(m, h, u, 135)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		v = u
		w = aa
		x = 4
		goto a
	}
	aM = cE
	goto M
O:
	m.StepsLeft = b
	return aN
}
func Fn7541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, as, at, au, av, aw, z, ax, ay, az, h, j, g, aA, aB, aC int32
	var aD, aE, aF, aG, c, aH, X, aI, aJ, Y, aK, Z, aa, aL, aM, A int32
	var aN, ab, aO, ac, o, k, aP, p, aQ, aR, ad, aS, B, aT, q, aU int32
	var aV, aW, r, aX, aY, aZ, C, a0, i, n, a1, a2, ae, a3, a4, a5 int32
	var D, a6, af, a7, ag, s, l, a8, t, a9, ba, bb, E, bc, u, bd int32
	var be, bf, v, bg, bh, bi, F, bj, w, G, bk, ah, bl, bm, bn, bo int32
	var bp, H, bq, br, bs, x, I, J, bt, bu, bv, bw, bx, by, bz, K int32
	var bA, ai, bB, bC, L, bD, aj, bE, bF, ak, al, bG, bH, bI, bJ, bK int32
	var bL, N, bM, bN, bO, bP, bQ, O, am, bR, an, bS, bT, bU, bV, bW int32
	var P, bX, bY, bZ, y, Q, R, b0, b1, b2, b3, b4, b5, b6, S, b7 int32
	var ao, b8, b9, T, ca, ap, cb, cc, aq, ar, cd, ce, cf, cg, ch, ci int32
	var U, cj, ck, cl, cm, cn, d, e, f, co, cp, cq, cr, cs, ct, V int32
	var cu, cv, cw int32
	var cx int64
	W = 0
	as = m.G1
	if as == 2 {
		goto d
	}
	h = l0
	j = l1
	g = l2
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	c = W
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	X = W
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
k:
	aJ = m.G1
	if h != 0 {
		goto l
	}
	Y = 1
m:
	if Y != 0 {
		goto n
	}
	ab = h
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	o = ab
	k = j
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	p = o
s:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(c == 1) != 0 {
		goto t
	}
	B = p
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	q = B
w:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(c == 2) != 0 {
		goto x
	}
	r = q
y:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(c == 3) != 0 {
		goto z
	}
	C = r
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	i = C
	n = k
C:
	a1 = m.G1
	if base.B2i32(a1 == 0)&base.B2i32(2 <= uint32(i)) != 0 {
		O = i
		am = n
		goto D
	}
	a2 = m.G1
	if i != 0 {
		goto E
	}
	ae = 1
F:
	if ae != 0 {
		goto G
	}
	af = i
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	s = af
	l = n
J:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
	t = s
L:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(c == 5) != 0 {
		goto M
	}
	E = t
N:
	bc = m.G1
	if bc == 0 {
		goto O
	}
	u = E
P:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(c == 6) != 0 {
		goto Q
	}
	v = u
R:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(c == 7) != 0 {
		goto S
	}
	F = v
T:
	bj = m.G1
	if bj == 0 {
		goto U
	}
	w = F
	G = l
V:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(c == 8) != 0 {
		goto W
	}
X:
	bQ = m.G1
	if bQ == 0 {
		goto Y
	}
	O = w
	am = G
D:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(c == 9) != 0 {
		goto Z
	}
aa:
	cn = m.G1
	if cn == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	ay = *(*int32)(unsafe.Add(a, uint32(z)+4))
	az = *(*int32)(unsafe.Add(a, uint32(z)+8))
	h = ax
	j = ay
	g = az
	goto e
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = f
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = g
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 12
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
	c = aG
	goto g
h:
	cx = *(*int64)(unsafe.Add(a, uint32(g+12)))
	X = base.B2i32(0 <= cx)
	goto i
j:
	if X != 0 {
		i = h
		n = j
		goto C
	}
	if 2 <= uint32(h) {
		w = h
		G = j
		goto V
	}
	goto k
l:
	Y = aJ
	goto m
n:
	aK = m.G1
	Z = 0
	if base.B2i32(aK == Z)|base.B2i32(c == Z) != 0 {
		goto ac
	}
	A = h
ad:
	aN = m.G1
	if aN == 0 {
		goto ae
	}
	ab = A
	goto o
ac:
	aa = 0
	m.StepsLeft = b - 1
	aL = Fn7432(m, g, aa)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		d = h
		e = j
		f = aa
		goto a
	}
	A = aL
	goto ad
ae:
	m.StepsLeft = b
	return A
p:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	o = ac
	k = base.B2i32(ac&1 == 0)
	goto q
r:
	if k != 0 {
		q = o
		goto w
	}
	p = o >> 1
	goto s
t:
	m.StepsLeft = b - 1
	aR = Fn7432(m, g, p)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aS = m.G1
	if aS == ad {
		d = p
		e = k
		f = ad
		goto a
	}
	B = aR
	goto u
v:
	m.StepsLeft = b
	return B
x:
	m.StepsLeft = b - 1
	aV = Fn7419(m, q)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		d = q
		e = k
		f = 2
		goto a
	}
	r = aV
	goto y
z:
	m.StepsLeft = b - 1
	aY = Fn7432(m, g, r)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		d = r
		e = k
		f = 3
		goto a
	}
	C = aY
	goto A
B:
	m.StepsLeft = b
	return C
E:
	ae = a2
	goto F
G:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(c == 4) != 0 {
		goto af
	}
	D = i
ag:
	a6 = m.G1
	if a6 == 0 {
		goto ah
	}
	af = D
	goto H
af:
	m.StepsLeft = b - 1
	a4 = Fn7425(m, g, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		d = i
		e = n
		f = 4
		goto a
	}
	D = a4
	goto ag
ah:
	m.StepsLeft = b
	return D
I:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	s = ag
	l = base.B2i32(ag&1 == 0)
	goto J
K:
	if l != 0 {
		u = s
		goto P
	}
	t = s >> 1
	goto L
M:
	m.StepsLeft = b - 1
	ba = Fn7425(m, g, t)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		d = t
		e = l
		f = 5
		goto a
	}
	E = ba
	goto N
O:
	m.StepsLeft = b
	return E
Q:
	m.StepsLeft = b - 1
	be = Fn7419(m, u)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		d = u
		e = l
		f = 6
		goto a
	}
	v = be
	goto R
S:
	m.StepsLeft = b - 1
	bh = Fn7425(m, g, v)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		d = v
		e = l
		f = 7
		goto a
	}
	F = bh
	goto T
U:
	m.StepsLeft = b
	return F
W:
	ah = 0
	bl = m.G1
	if bl == 2 {
		goto ai
	}
	x = w
	I = ah
	J = 1
aj:
	bt = m.G1
	if bt == 2 {
		goto ak
	}
	K = ah
al:
	bA = m.G1
	ai = 0
	if base.B2i32(bA == ai)|base.B2i32(K == ai) != 0 {
		goto am
	}
	L = x
an:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(K == 1) != 0 {
		goto ao
	}
ap:
	bF = m.G1
	if bF == 0 {
		goto aq
	}
ar:
	bP = m.G1
	if bP == 1 {
		d = w
		e = G
		f = 8
		goto a
	}
	goto X
ai:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	br = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(H)+8))
	x = bq
	I = br
	J = bs
	goto aj
b:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = al
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ak
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
	goto ar
ak:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	K = bz
	goto al
am:
	m.StepsLeft = b - 1
	bB = Fn10812(m, x, I, J)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		ak = x
		al = 0
		goto b
	}
	L = bB
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5222(m, L)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bE = m.G1
	if bE == aj {
		ak = L
		al = aj
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	an = 0
	bS = m.G1
	if bS == 2 {
		goto as
	}
	y = O
	Q = an
	R = 1
at:
	b0 = m.G1
	if b0 == 2 {
		goto au
	}
	S = an
av:
	b7 = m.G1
	ao = 0
	if base.B2i32(b7 == ao)|base.B2i32(S == ao) != 0 {
		goto aw
	}
	T = y
ax:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(S == 1) != 0 {
		goto ay
	}
az:
	cc = m.G1
	if cc == 0 {
		goto aA
	}
aB:
	cm = m.G1
	if cm == 1 {
		d = O
		e = am
		f = 9
		goto a
	}
	goto aa
as:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 12
	bW = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(P)))
	bY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	y = bX
	Q = bY
	R = bZ
	goto at
c:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ar
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = R
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 12
	goto aB
au:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	S = b6
	goto av
aw:
	m.StepsLeft = b - 1
	b8 = Fn10812(m, y, Q, R)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aq = y
		ar = 0
		goto c
	}
	T = b8
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5222(m, T)
	a = m.M
	b = m.StepsLeft
	ap = 1
	cb = m.G1
	if cb == ap {
		aq = T
		ar = ap
		goto c
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7758(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bv, bw, bx, by, bz, l, bA, bB, bC, bD, bE, bF, bG, aG, c int32
	var aH, h, x, i, j, bH, bI, bJ, bK, bL, bM, bN, k, bO, bP, am int32
	var d, y, bQ, aI, aJ, an, bR, aK, bS, bT, aL, bU, aM, J, g, bV int32
	var z, bW, aN, bX, bY, bZ, b0, b1, aO, b2, b3, K, aP, b4, ao, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, aQ, cd, ce, ap, cf, aR, cg, ch, aq int32
	var ci, cj, ck, cl, cm, cn, aS, co, cp, cq, aT, aU, cr, e, cs, ct int32
	var cu, aV, n, L, N, cv, aW, cw, cx, cy, cz, cA, A, cB, cC, cD int32
	var cE, cF, O, ar, as, P, aX, cG, cH, cI, cJ, cK, cL, cM, aY, cN int32
	var cO, at, cP, aZ, cQ, cR, a0, cS, cT, cU, cV, cW, cX, cY, B, cZ int32
	var c0, c1, a1, c2, f, c3, C, c4, Q, D, c5, a2, c6, c7, c8, c9 int32
	var da, au, db, dc, dd, R, av, S, de, df, dg, dh, di, dj, dk, aw int32
	var dl, a3, dm, dn, T, do, a4, dp, dq, a5, a6, dr, ds, dt, du, dv int32
	var dw, ax, dx, dy, dz, a7, dA, E, dB, dC, F, dD, a8, dE, dF, dG int32
	var dH, dI, U, dJ, dK, dL, dM, V, ay, az, a9, dN, dO, dP, dQ, dR int32
	var dS, dT, ba, dU, dV, aA, dW, bb, dX, dY, bc, dZ, d0, d1, d2, d3 int32
	var d4, d5, W, d6, d7, d8, bd, d9, X, ea, eb, be, ec, ed, ee, ef int32
	var eg, bf, eh, ei, Y, bg, ej, ek, el, em, en, eo, ep, bh, eq, er int32
	var Z, aa, es, bi, et, eu, bj, ev, ew, ex, ey, ez, eA, eB, bk, eC int32
	var eD, eE, bl, eF, bm, ab, ac, ad, G, ae, af, eG, H, ag, ah, ai int32
	var aj, ak, eH, bn, eI, eJ, eK, eL, eM, aB, eN, eO, eP, I, aC, bo int32
	var eQ, eR, eS, eT, eU, eV, eW, aD, eX, eY, al, bp, eZ, bq, br, e0 int32
	var e1, e2, e3, aE, e4, bs, e5, e6, bt, bu, e7, e8, e9, fa, fb, fc int32
	var aF, fd, fe, ff, fg, fh, o, p, q, r, s, t, u, fi, fj, fk int32
	var fl, fm, fn, v, fo, fp, fq int32
	w = 0
	bv = m.G1
	if bv == 2 {
		goto l
	}
	aG = l0
	c = l1
	aH = w
	h = w
	x = w
	i = w
	j = w
m:
	bH = m.G1
	if bH == 2 {
		goto n
	}
	k = w
o:
	bO = m.G1
	if bO == 0 {
		goto p
	}
	d = aG
	y = aH
q:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	an = y
s:
	bR = m.G1
	aK = 0
	if base.B2i32(bR == aK)|base.B2i32(k == aK) != 0 {
		goto t
	}
	aL = an
u:
	bU = m.G1
	if bU == 0 {
		goto v
	}
	J = aL
	g = x
w:
	bV = m.G1
	if bV == 0 {
		goto x
	}
	z = J
y:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	e = j
A:
	cs = m.G1
	if cs == 0 {
		goto B
	}
	n = z
	L = h
	N = i
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	f = L
E:
	c3 = m.G1
	if c3 == 0 {
		goto F
	}
	Q = n
	D = N
G:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
	E = c
I:
	dB = m.G1
	if dB == 0 {
		goto J
	}
	F = Q
K:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(k == 4) != 0 {
		goto L
	}
	X = g
M:
	ea = m.G1
	if ea == 0 {
		goto N
	}
O:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(k == 5) != 0 {
		goto P
	}
	bm = X
Q:
	ab = E
	ac = F
	ad = f
	G = bm
	ae = D
	af = e
b:
	eG = m.G1
	if eG == 0 {
		goto R
	}
	H = ab
	ag = ac
	ah = ad
	ai = G
	aj = ae
	ak = af
c:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(k == 6) != 0 {
		goto S
	}
T:
	fh = m.G1
	if fh == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 28
	bz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aG = bA
	c = bG
	aH = bB
	h = bC
	x = bD
	i = bE
	j = bF
	goto m
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = u
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = t
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 28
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
	k = bN
	goto o
p:
	bP = m.G0
	am = bP - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = c
	d = am
	y = base.B2i32(c == 0)
	goto q
r:
	if y != 0 {
		H = c
		ag = y
		ah = h
		ai = x
		aj = i
		ak = j
		goto c
	}
	if c&3 != 0 {
		H = c
		ag = y
		ah = h
		ai = x
		aj = i
		ak = j
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = base.B2i32(aI&31 != 5)
	if aI&31 != 5 {
		H = c
		ag = aJ
		ah = h
		ai = x
		aj = i
		ak = j
		goto c
	}
	an = aJ
	goto s
t:
	m.StepsLeft = b - 1
	bS = Fn5410(m, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		o = c
		p = an
		q = h
		r = x
		s = i
		t = j
		u = 0
		goto a
	}
	aL = bS
	goto u
v:
	aM = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aM
	J = base.B2i32(aM <= 0)
	g = 2
	goto w
x:
	if J != 0 {
		ab = c
		ac = J
		ad = h
		G = g
		ae = i
		af = j
		goto b
	}
	z = c + 16
	goto y
z:
	aN = 0
	bX = m.G1
	if bX == 2 {
		goto V
	}
	K = c
	aP = aN
W:
	b4 = m.G1
	if b4 != 0 {
		goto X
	}
	ao = 0
Y:
	b5 = m.G1
	b6 = m.G1
	if b6 == 2 {
		goto Z
	}
	aQ = aN
aa:
	if base.B2i32(b5 == 0)|base.B2i32(aQ == 0) != 0 {
		goto ab
	}
	ap = K
ac:
	cf = m.G1
	if cf == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = 1
	cr = m.G1
	if cr == aU {
		o = c
		p = z
		q = h
		r = g
		s = i
		t = j
		u = aU
		goto a
	}
	e = aT
	goto A
ae:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = K
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ao
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	aT = 0
	goto d
V:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	K = b2
	aP = b3
	goto W
X:
	ao = aP
	goto Y
Z:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aQ = cc
	goto aa
ab:
	m.StepsLeft = b - 1
	cd = Fn4573(m, K)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto ae
	}
	ap = cd
	goto ac
ad:
	if ap < 0 {
		aq = ao
		goto e
	}
	aR = ap & 16777215
	cg = *(*int32)(unsafe.Add(a, _consts[5]))
	if cg <= aR {
		aq = 0
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aR<<4)+uint32(_consts[6])))
	aq = ch
e:
	aT = aq
	goto d
B:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ct&32 != 0 {
		goto af
	}
	aV = z
ag:
	n = aV
	L = d + 8
	N = d + 4
	goto C
af:
	cu = *(*int32)(unsafe.Add(a, uint32(z)))
	aV = cu
	goto ag
D:
	aW = 0
	cw = m.G1
	if cw == 2 {
		goto ah
	}
	O = n
	ar = L
	as = N
	P = e
	aX = aW
ai:
	cG = m.G1
	if cG == 2 {
		goto aj
	}
	aY = aW
ak:
	cN = m.G1
	if cN == 0 {
		goto al
	}
	at = aX
am:
	cP = m.G1
	aZ = 0
	if base.B2i32(cP == aZ)|base.B2i32(aY == aZ) != 0 {
		goto an
	}
	a0 = O
ao:
	cS = m.G1
	if cS == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c2 = m.G1
	if c2 == 1 {
		o = c
		p = n
		q = L
		r = g
		s = N
		t = e
		u = 2
		goto a
	}
	f = a1
	goto E
ah:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 20
	cA = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	cC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(A)+16))
	O = cB
	ar = cC
	as = cD
	P = cE
	aX = cF
	goto ai
aq:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(B))) = O
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = at
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 20
	a1 = 0
	goto f
aj:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aY = cM
	goto ak
al:
	m.StepsLeft = b - 1
	cO = Fn4569(m, P)
	a = m.M
	b = m.StepsLeft
	at = base.B2i32(2 < uint32(cO))
	goto am
an:
	m.StepsLeft = b - 1
	cQ = Fn5442(m, O, ar, as, at, P)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aq
	}
	a0 = cQ
	goto ao
ap:
	a1 = a0
	goto f
F:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C <= 0 {
		ab = c
		ac = n
		ad = f
		G = g
		ae = C
		af = e
		goto b
	}
	if C == 1 {
		goto ar
	}
as:
	Q = f - n
	D = C
	goto G
ar:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if c4 == 47 {
		ab = c
		ac = n
		ad = f
		G = g
		ae = C
		af = e
		goto b
	}
	goto as
H:
	a2 = 0
	c6 = m.G1
	if c6 == 2 {
		goto at
	}
	R = c
	av = a2
	S = Q
au:
	de = m.G1
	if de == 2 {
		goto av
	}
	aw = a2
aw:
	dl = m.G1
	a3 = 0
	if base.B2i32(dl == a3)|base.B2i32(aw == a3) != 0 {
		goto ax
	}
	T = S
ay:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(aw == 1) != 0 {
		goto az
	}
aA:
	dq = m.G1
	if dq == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dA = m.G1
	if dA == 1 {
		o = c
		p = Q
		q = f
		r = g
		s = D
		t = e
		u = 3
		goto a
	}
	E = a7
	goto I
at:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 12
	da = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	dc = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(au)+8))
	R = db
	av = dc
	S = dd
	goto au
h:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = a6
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = R
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = a5
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 12
	a7 = 0
	goto g
av:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aw = dk
	goto aw
ax:
	m.StepsLeft = b - 1
	dm = Fn9603(m, R, av, S)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		a5 = S
		a6 = 0
		goto h
	}
	T = dm
	goto ay
az:
	m.StepsLeft = b - 1
	Fn9583(m, T, R)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	dp = m.G1
	if dp == a4 {
		a5 = T
		a6 = a4
		goto h
	}
	goto aA
aB:
	a7 = T
	goto g
J:
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = dC
	goto K
L:
	a8 = 0
	dE = m.G1
	if dE == 2 {
		goto aC
	}
	V = f
	ay = F
	az = e
	a9 = a8
aD:
	dN = m.G1
	if dN == 2 {
		goto aE
	}
	ba = a8
aF:
	dU = m.G1
	if dU == 0 {
		goto aG
	}
	aA = a9
aH:
	dW = m.G1
	bb = 0
	if base.B2i32(dW == bb)|base.B2i32(ba == bb) != 0 {
		goto aI
	}
	bc = V
aJ:
	dZ = m.G1
	if dZ == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d9 = m.G1
	if d9 == 1 {
		o = E
		p = F
		q = f
		r = g
		s = D
		t = e
		u = 4
		goto a
	}
	X = bd
	goto M
aC:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 16
	dI = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(U)))
	dK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = dJ
	ay = dK
	az = dL
	a9 = dM
	goto aD
aL:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aA
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	bd = 0
	goto i
aE:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	ba = dT
	goto aF
aG:
	dV = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = dV
	goto aH
aI:
	m.StepsLeft = b - 1
	dX = Fn9485(m, aA, V, ay, az)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aL
	}
	bc = dX
	goto aJ
aK:
	bd = bc
	goto i
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	goto O
P:
	be = 0
	ec = m.G1
	if ec == 2 {
		goto aM
	}
	Y = X
	bg = be
aN:
	ej = m.G1
	if ej == 2 {
		goto aO
	}
	bh = be
aP:
	eq = m.G1
	if eq == 0 {
		goto aQ
	}
	aa = bg
aR:
	es = m.G1
	bi = 0
	if base.B2i32(es == bi)|base.B2i32(bh == bi) != 0 {
		goto aS
	}
	bj = Y
aT:
	ev = m.G1
	if ev == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eF = m.G1
	if eF == 1 {
		o = E
		p = F
		q = f
		r = X
		s = D
		t = e
		u = 5
		goto a
	}
	bm = bl
	goto Q
aM:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 8
	eg = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(bf)))
	ei = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	Y = eh
	bg = ei
	goto aN
aV:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = Y
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = aa
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 8
	bl = 0
	goto j
aO:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bh = ep
	goto aP
aQ:
	er = m.G0
	Z = er - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = E
	aa = Z
	goto aR
aS:
	m.StepsLeft = b - 1
	et = Fn3978(m, 2, aa)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto aV
	}
	bj = et
	goto aT
aU:
	m.G0 = aa + 16
	bl = bj
	goto j
R:
	m.G0 = d + 16
	m.StepsLeft = b
	return G
S:
	bn = 0
	eI = m.G1
	if eI == 2 {
		goto aW
	}
	I = H
	aC = 5
	bo = bn
aX:
	eQ = m.G1
	if eQ == 2 {
		goto aY
	}
	aD = bn
aZ:
	eX = m.G1
	eY = m.G1
	if eY != 0 {
		goto a0
	}
	al = base.B2i32(I != 10)
a1:
	if al != 0 {
		goto a2
	}
	bp = 1
a3:
	if bp != 0 {
		goto a4
	}
a5:
	e2 = m.G1
	if e2 == 0 {
		goto a6
	}
	aE = al
a7:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(aD == 1) != 0 {
		goto a8
	}
a9:
	e6 = m.G1
	if e6 == 0 {
		goto ba
	}
bb:
	fg = m.G1
	if fg == 1 {
		o = H
		p = ag
		q = ah
		r = ai
		s = aj
		t = ak
		u = 6
		goto a
	}
	goto T
aW:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 12
	eM = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(aB)))
	eO = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	I = eN
	aC = eO
	bo = eP
	goto aX
k:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bu
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = I
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bt
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 12
	goto bb
aY:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	aD = eW
	goto aZ
a0:
	al = bo
	goto a1
a2:
	bp = eX
	goto a3
a4:
	eZ = m.G1
	bq = 0
	if base.B2i32(eZ == bq)|base.B2i32(aD == bq) != 0 {
		goto bc
	}
bd:
	e1 = m.G1
	if e1 == 0 {
		goto be
	}
	goto a5
bc:
	br = 0
	m.StepsLeft = b - 1
	Fn5078(m, 25280699, br)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		bt = al
		bu = br
		goto k
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	m.StepsLeft = b - 1
	e3 = Fn5092(m, I)
	a = m.M
	b = m.StepsLeft
	aE = e3
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5091(m, I, aE, aC)
	a = m.M
	b = m.StepsLeft
	bs = 1
	e5 = m.G1
	if e5 == bs {
		bt = aE
		bu = bs
		goto k
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7832(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bj, bk, bl, bm, bn, p, bo, bp, bq, br, bs, bt, f, l, T int32
	var aq, ar, A, bu, bv, bw, bx, by, bz, bA, t, bB, as, at, U, u int32
	var bC, au, bD, av, k, bE, bF, bG, bH, bI, g, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, c, v, V, B, W, aw, ax, ay, X, bS, bT, bU int32
	var bV, bW, bX, bY, Y, bZ, b0, az, b1, b2, b3, aA, aB, b4, b5, C int32
	var D, Z, aa, b6, aC, b7, b8, aD, b9, aE, ca, cb, aF, cc, cd, ce int32
	var E, ab, ac, ad, cf, cg, aG, ch, aH, ci, aI, aJ, aK, aL, aM, cj int32
	var ck, cl, cm, cn, co, h, cp, cq, cr, cs, ct, cu, cv, aN, n, F int32
	var cw, G, w, cx, cy, ae, cz, cA, cB, cC, cD, aO, cE, cF, aP, aQ int32
	var cG, cH, cI, cJ, cK, cL, cM, aR, cN, cO, aS, cP, H, x, cQ, cR int32
	var aT, cS, cT, cU, cV, cW, cX, cY, cZ, c0, aU, c1, c2, c3, aV, aW int32
	var c4, aX, y, c5, c6, o, c7, c8, c9, da, db, i, dc, dd, de, df int32
	var dg, dh, di, dj, dk, d, z, af, I, ag, aY, aZ, a0, ah, dl, dm int32
	var dn, do, dp, dq, dr, ai, ds, dt, a1, du, dv, dw, a2, a3, dx, dy int32
	var J, K, aj, ak, dz, a4, dA, dB, a5, dC, a6, dD, dE, a7, dF, dG int32
	var dH, L, al, am, an, dI, dJ, a8, dK, a9, dL, ba, bb, bc, bd, be int32
	var dM, dN, dO, dP, dQ, dR, j, dS, dT, dU, dV, dW, bf, bg, dX, dY int32
	var ao, dZ, ap, q, d0, d1, d2, d3, N, d4, d5, d6, e, d7, O, d8 int32
	var d9, bh, ea, eb, P, Q, R, S, ec, ed, ee, ef, eg, eh, r, ei int32
	var ej, ek int32
	var bi int64
	s = 0
	bj = m.G1
	if bj == 2 {
		goto j
	}
	f = l0
	l = l1
	T = s
	aq = s
	ar = s
	A = s
k:
	bu = m.G1
	if bu == 2 {
		goto l
	}
	t = s
m:
	bB = m.G1
	if bB == 0 {
		goto n
	}
	U = aq
	u = ar
o:
	bC = m.G1
	if l != 0 {
		goto p
	}
	au = 1
q:
	if au != 0 {
		goto r
	}
s:
	cu = m.G1
	if cu == 0 {
		goto t
	}
	n = T
	F = U
u:
	cw = m.G1
	if cw == 0 {
		goto v
	}
	G = F
	w = A
w:
	cx = m.G1
	if cx == 0 {
		goto x
	}
y:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
	aX = G
A:
	y = aX
c:
	c5 = m.G1
	if c5 == 0 {
		goto B
	}
C:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(t == 2) != 0 {
		goto D
	}
E:
	dW = m.G1
	if dW == 0 {
		goto a
	}
	bf = y
	bg = w
F:
	dX = m.G1
	if dX == 0 {
		goto G
	}
	ap = n
	q = bf
H:
	d0 = m.G1
	if d0 == 0 {
		goto I
	}
	N = ap
J:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(t == 3) != 0 {
		goto K
	}
	e = N
L:
	d7 = m.G1
	if d7 == 0 {
		goto M
	}
N:
	O = e
d:
	d8 = m.G1
	if d8 == 0 {
		goto O
	}
a:
	eb = m.G1
	if eb == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	br = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = bo
	l = bt
	T = bp
	aq = bq
	ar = br
	A = bs
	goto k
b:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = S
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = R
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 24
	m.StepsLeft = b
	return 0
l:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	t = bA
	goto m
n:
	as = m.G0
	at = as - 16
	m.G0 = at
	U = as
	u = at
	goto o
p:
	au = bC
	goto q
r:
	bD = m.G1
	av = 0
	if base.B2i32(bD == av)|base.B2i32(t == av) != 0 {
		goto Q
	}
R:
	ct = m.G1
	if ct == 0 {
		goto a
	}
	goto s
Q:
	k = 0
	bE = m.G1
	if bE == 2 {
		goto S
	}
	c = f
	v = k
	V = 25275258
	B = k
	W = k
	aw = k
	ax = k
	ay = k
	X = k
T:
	bS = m.G1
	if bS == 2 {
		goto U
	}
	Y = k
V:
	bZ = m.G1
	if bZ == 0 {
		goto W
	}
	C = v
	D = aw
	Z = ax
	aa = ay
X:
	b6 = m.G1
	aC = 0
	if base.B2i32(b6 == aC)|base.B2i32(Y == aC) != 0 {
		goto Y
	}
	aD = C
Z:
	b9 = m.G1
	if b9 == 0 {
		goto aa
	}
	E = c
	ab = aD
	ac = W
	ad = X
ab:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(Y == 1) != 0 {
		goto ac
	}
	aH = E
ad:
	ci = m.G1
	if ci == 0 {
		goto ae
	}
e:
	cs = m.G1
	if cs == 1 {
		P = T
		Q = U
		R = A
		S = 0
		goto b
	}
	goto R
S:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 36
	bI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bJ
	v = bR
	V = bK
	B = bL
	W = bM
	aw = bN
	ax = bO
	ay = bP
	X = bQ
	goto T
f:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aM
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aL
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 36
	goto e
U:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	Y = bY
	goto V
W:
	b0 = m.G0
	az = b0 - 16
	m.G0 = az
	if v != 0 {
		goto af
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	b3 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aA = b2 - b3
	aB = c + 144
ag:
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c+180)))
	C = b5
	D = az
	Z = aA
	aa = b4
	goto X
af:
	b1 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aA = b1
	aB = v + 8
	goto ag
Y:
	m.StepsLeft = b - 1
	b7 = Fn6290(m, C)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aI = c
		aJ = C
		aK = W
		aL = X
		aM = 0
		goto f
	}
	aD = b7
	goto Z
aa:
	aE = c + 240
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	cb = ca | 4096
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(cb)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	aF = c + 260
	cc = *(*int32)(unsafe.Add(a, uint32(aF)))
	cd = *(*int32)(unsafe.Add(a, uint32(c+152)))
	ce = *(*int32)(unsafe.Add(a, uint32(c+156)))
	E = ce
	ab = aF
	ac = cc
	ad = cd
	goto ab
ac:
	m.StepsLeft = b - 1
	cg = Fn5047(m, ac, ad, aa, Z, E, V, B)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ch = m.G1
	if ch == aG {
		aI = E
		aJ = ab
		aK = ac
		aL = ad
		aM = aG
		goto f
	}
	aH = cg
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aH
	m.G0 = D + 16
	goto e
t:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	aN = int32(uint32(cv)>>8) & 127
	n = aN
	F = base.B2i32(uint32(aN-14) < 3)
	goto u
v:
	if F != 0 {
		bf = F
		bg = A
		goto F
	}
	G = 25312880
	w = n - 113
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
	y = 25308308
	goto c
z:
	ae = 0
	cz = m.G1
	if cz == 2 {
		goto ai
	}
	aP = ae
	aQ = ae
aj:
	cG = m.G1
	if cG == 2 {
		goto ak
	}
	aR = ae
al:
	cN = m.G1
	if cN == 0 {
		goto am
	}
	H = aP
	x = aQ
an:
	cQ = m.G1
	if cQ == 0 {
		goto ao
	}
ap:
	cR = m.G1
	aT = 0
	if base.B2i32(cR == aT)|base.B2i32(aR == aT) != 0 {
		goto aq
	}
ar:
	cT = m.G1
	if cT == 0 {
		goto as
	}
at:
	cU = m.G1
	if cU == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = 1
	c4 = m.G1
	if c4 == aW {
		P = n
		Q = G
		R = w
		S = aW
		goto b
	}
	aX = aV
	goto A
ai:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aO)))
	cF = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = cF
	aQ = cE
	goto aj
av:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = x
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = H
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	aV = 0
	goto g
ak:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aR = cM
	goto al
am:
	cO = m.G0
	aS = cO - 16
	m.G0 = aS
	m.StepsLeft = b - 1
	cP = Fn7376(m, n)
	a = m.M
	b = m.StepsLeft
	H = cP
	x = aS
	goto an
ao:
	if H != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5078(m, 25297126, x)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto av
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.G0 = x + 16
	aV = H
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(u))) = y
	goto C
D:
	o = 0
	c7 = m.G1
	if c7 == 2 {
		goto aw
	}
	d = f
	z = o
	af = 25207034
	I = u
	ag = o
	aY = o
	aZ = o
	a0 = o
	ah = o
ax:
	dl = m.G1
	if dl == 2 {
		goto ay
	}
	ai = o
az:
	ds = m.G1
	if ds == 0 {
		goto aA
	}
	J = z
	K = aY
	aj = aZ
	ak = a0
aB:
	dz = m.G1
	a4 = 0
	if base.B2i32(dz == a4)|base.B2i32(ai == a4) != 0 {
		goto aC
	}
	a5 = J
aD:
	dC = m.G1
	if dC == 0 {
		goto aE
	}
	L = d
	al = a5
	am = ag
	an = ah
aF:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(ai == 1) != 0 {
		goto aG
	}
	a9 = L
aH:
	dL = m.G1
	if dL == 0 {
		goto aI
	}
h:
	dV = m.G1
	if dV == 1 {
		P = n
		Q = y
		R = w
		S = 2
		goto b
	}
	goto E
aw:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 36
	db = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(i)))
	dd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	de = *(*int32)(unsafe.Add(a, uint32(i)+12))
	df = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(i)+24))
	di = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dj = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = dc
	z = dk
	af = dd
	I = de
	ag = df
	aY = dg
	aZ = dh
	a0 = di
	ah = dj
	goto ax
i:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = be
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = bd
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 36
	goto h
ay:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ai = dr
	goto az
aA:
	dt = m.G0
	a1 = dt - 16
	m.G0 = a1
	if z != 0 {
		goto aJ
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d+40)))
	dw = *(*int32)(unsafe.Add(a, uint32(d+36)))
	a2 = dv - dw
	a3 = d + 144
aK:
	dx = *(*int32)(unsafe.Add(a, uint32(a3)))
	dy = *(*int32)(unsafe.Add(a, uint32(d+180)))
	J = dy
	K = a1
	aj = a2
	ak = dx
	goto aB
aJ:
	du = *(*int32)(unsafe.Add(a, uint32(z+12)))
	a2 = du
	a3 = z + 8
	goto aK
aC:
	m.StepsLeft = b - 1
	dA = Fn6290(m, J)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		ba = d
		bb = J
		bc = ag
		bd = ah
		be = 0
		goto i
	}
	a5 = dA
	goto aD
aE:
	a6 = d + 240
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	dE = dD | 4096
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(dE)
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	a7 = d + 260
	dF = *(*int32)(unsafe.Add(a, uint32(a7)))
	dG = *(*int32)(unsafe.Add(a, uint32(d+152)))
	dH = *(*int32)(unsafe.Add(a, uint32(d+156)))
	L = dH
	al = a7
	am = dF
	an = dG
	goto aF
aG:
	m.StepsLeft = b - 1
	dJ = Fn5047(m, am, an, ak, aj, L, af, I)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dK = m.G1
	if dK == a8 {
		ba = L
		bb = al
		bc = am
		bd = an
		be = a8
		goto i
	}
	a9 = dJ
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(al))) = a9
	m.G0 = K + 16
	goto h
G:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f+224))))
	if dY&1 != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+168)))
	if ao == 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ao+24)))
	ap = dZ
	q = ao
	goto H
I:
	if ap == 0 {
		goto aL
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(f+172)))
	d2 = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if d1 <= d2 {
		goto aM
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(f+204)))
	N = d3
	goto J
aL:
	O = q
	goto d
aM:
	O = q
	goto d
K:
	m.StepsLeft = b - 1
	d5 = Fn7378(m, N, 114, 56, 4)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		P = N
		Q = q
		R = bg
		S = 3
		goto b
	}
	e = d5
	goto L
M:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = bi
	*(*int64)(unsafe.Add(a, uint32(e+12))) = bi
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 29184
	*(*int32)(unsafe.Add(a, uint32(e+48))) = q
	*(*int32)(unsafe.Add(a, uint32(e+28))) = e
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+168))) = e
	goto N
O:
	d9 = *(*int32)(unsafe.Add(a, uint32(f+172)))
	*(*int32)(unsafe.Add(a, uint32(O+52))) = d9
	bh = O + 28
	ea = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = l
	*(*int32)(unsafe.Add(a, uint32(ea+24))) = l
	goto a
P:
	m.G0 = u + 16
	m.StepsLeft = b
	return l
}
func Fn8210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bd, be, bf, bg, bh, e, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var J, c, R, v, w, K, S, x, y, br, bs, bt, bu, bv, bw, bx int32
	var h, by, aw, bz, ax, z, bA, bB, bC, bD, bE, L, bF, bG, bH, bI int32
	var bJ, ay, az, aA, ak, T, bK, bL, bM, bN, bO, bP, bQ, U, bR, bS int32
	var aB, bT, bU, N, V, W, bV, aC, bW, aD, bX, bY, al, bZ, X, b0 int32
	var aE, Y, b1, b2, aF, b3, O, b4, aG, aH, am, an, b5, b6, b7, aI int32
	var b8, aJ, b9, ao, ap, aq, ar, ca, cb, cc, cd, ce, cf, P, cg, ch int32
	var ci, aK, cj, as, ck, aL, aM, d, aN, cl, A, cm, at, aO, aP, aQ int32
	var j, aR, B, aS, f, C, k, cn, co, cp, cq, aT, aU, cr, Z, aa int32
	var cs, ct, aV, cu, ab, cv, aW, cw, cx, cy, cz, cA, aX, cB, cC, ac int32
	var aY, cD, cE, cF, cG, cH, cI, cJ, aZ, cK, cL, ad, ae, cM, a0, cN int32
	var cO, a1, cP, cQ, cR, cS, cT, cU, cV, a2, cW, cX, cY, a3, cZ, Q int32
	var c0, a4, au, c1, c2, c3, av, c4, c5, D, E, F, G, H, I, c6 int32
	var c7, c8, af, c9, a5, da, db, dc, dd, de, a6, df, dg, ag, a7, dh int32
	var di, dj, dk, dl, dm, dn, a8, do, dp, ah, ai, dq, a9, dr, ds, ba int32
	var dt, du, dv, dw, dx, dy, dz, bb, dA, dB, dC, bc, dD, aj, dE, dF int32
	var dG, dH, dI, l, n, o, p, q, r, s, t, u, dJ, dK, dL, dM int32
	var dN, dO, g, dP, dQ, dR int32
	_ = dG
	i = 0
	bd = m.G1
	if bd == 2 {
		goto h
	}
	J = l0
	c = l1
	R = l2
	v = i
	w = i
	K = i
	S = i
	x = i
	y = i
i:
	br = m.G1
	if br == 2 {
		goto j
	}
	h = i
k:
	by = m.G1
	if J != 0 {
		goto l
	}
	aw = 1
m:
	if aw != 0 {
		goto n
	}
	d = J
	aN = S
o:
	cl = m.G1
	if cl != 0 {
		goto p
	}
	A = base.B2i32(c == 0)
q:
	cm = m.G1
	if cm == 0 {
		goto r
	}
	aP = w
	aQ = K
	j = A
	aR = x
	B = y
s:
	aS = v
	f = aP
	C = aQ
	k = aR
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = m.G1
	if cn == 0 {
		goto u
	}
	Z = aS
	aa = C
v:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	ab = Z
x:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	Q = aa
z:
	c0 = m.G1
	if c0 == 0 {
		goto A
	}
	au = ab
B:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	av = au
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	D = av
	E = f
	F = Q
	G = j
	H = k
	I = B
b:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
	af = c
G:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(h == 5) != 0 {
		goto H
	}
	aj = E
I:
	dE = m.G1
	if dE == 0 {
		goto J
	}
K:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(h == 6) != 0 {
		goto L
	}
c:
	dI = m.G1
	if dI == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 36
	bh = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = bi
	c = bq
	R = bj
	v = bk
	w = bn
	K = bm
	S = bl
	x = bo
	y = bp
	goto i
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = u
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = t
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 36
	m.StepsLeft = b
	return 0
j:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	h = bx
	goto k
l:
	aw = by
	goto m
n:
	bz = m.G1
	ax = 0
	if base.B2i32(bz == ax)|base.B2i32(h == ax) != 0 {
		goto N
	}
	as = J
O:
	ck = m.G1
	if ck == 0 {
		goto P
	}
	aM = S
Q:
	d = as
	aN = aM
	goto o
N:
	z = 0
	bA = m.G1
	if bA == 2 {
		goto R
	}
	ay = z
	az = z
	aA = z
	ak = z
	T = z
S:
	bK = m.G1
	if bK == 2 {
		goto T
	}
	U = z
U:
	bR = m.G1
	if bR == 0 {
		goto V
	}
	N = ay
	V = az
	W = aA
W:
	bV = m.G1
	if V != 0 {
		goto X
	}
	aC = 1
Y:
	if aC != 0 {
		goto Z
	}
	X = N
aa:
	b0 = m.G1
	if b0 == 0 {
		goto ab
	}
	Y = V
ac:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(U == 1) != 0 {
		goto ad
	}
	O = X
ae:
	b4 = m.G1
	if b4 == 0 {
		goto af
	}
	am = Y
	an = T
ag:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(U == 2) != 0 {
		goto ah
	}
	aI = ak
ai:
	b8 = m.G1
	if b8 == 0 {
		goto aj
	}
ak:
	aJ = O
al:
	b9 = m.G1
	if b9 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cj = m.G1
	if cj == 1 {
		l = J
		n = c
		o = v
		p = w
		q = K
		r = S
		s = x
		t = y
		u = 0
		goto a
	}
	as = aK
	goto O
R:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 20
	bE = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	bG = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(L)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ay = bF
	az = bJ
	aA = bG
	ak = bI
	T = bH
	goto S
d:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ar
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = ak
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 20
	aK = 0
	goto e
T:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	U = bQ
	goto U
V:
	bS = m.G0
	aB = bS - 16
	m.G0 = aB
	bT = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	bU = Fn5767(m, 24)
	a = m.M
	b = m.StepsLeft
	N = bT
	V = base.B2i32(bU == 0)
	W = aB
	goto W
X:
	aC = bV
	goto Y
Z:
	bW = m.G1
	aD = 0
	if base.B2i32(bW == aD)|base.B2i32(U == aD) != 0 {
		goto an
	}
	al = N
ao:
	bZ = m.G1
	if bZ == 0 {
		aJ = al
		goto al
	}
	X = al
	goto aa
an:
	m.StepsLeft = b - 1
	bX = Fn5614(m, N, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		ao = N
		ap = V
		aq = T
		ar = 0
		goto d
	}
	al = bX
	goto ao
ab:
	m.StepsLeft = b - 1
	aE = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aE
	Y = aE
	goto ac
ad:
	m.StepsLeft = b - 1
	b2 = Fn5613(m, Y, X, 7, 24)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b3 = m.G1
	if b3 == aF {
		ao = X
		ap = Y
		aq = T
		ar = aF
		goto d
	}
	O = b2
	goto ae
af:
	aG = O + 20
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = O + 12
	*(*int64)(unsafe.Add(a, uint32(aH))) = 0
	am = aG
	an = aH
	goto ag
ah:
	m.StepsLeft = b - 1
	b6 = Fn5711(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ao = O
		ap = am
		aq = an
		ar = 2
		goto d
	}
	aI = b6
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = aI
	goto ak
am:
	m.G0 = W + 16
	aK = aJ
	goto e
P:
	aL = as + 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = aL
	goto Q
p:
	A = aN
	goto q
r:
	if A != 0 {
		D = v
		E = w
		F = K
		G = A
		H = x
		I = y
		goto b
	}
	if c&3 != 0 {
		D = v
		E = w
		F = K
		G = A
		H = x
		I = y
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 7 {
		D = v
		E = w
		F = at
		G = A
		H = x
		I = y
		goto b
	}
	aO = 0
	aP = aO
	aQ = at
	j = c + 12
	aR = aO
	B = c + 20
	goto s
u:
	if C&8192 == 0 {
		goto ap
	}
	cq = base.B2i32(uint32(int32(uint32(C)>>15)&127) <= uint32(f))
	if uint32(int32(uint32(C)>>15)&127) <= uint32(f) {
		goto c
	}
	aT = j
	aU = cq
aq:
	cr = *(*int32)(unsafe.Add(a, uint32(aT+k)))
	Z = cr
	aa = aU
	goto v
ap:
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if co <= f {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = cp
	aU = C
	goto aq
w:
	m.StepsLeft = b - 1
	ct = Fn8211(m, Z)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cu = m.G1
	if cu == aV {
		l = d
		n = c
		o = Z
		p = f
		q = aa
		r = j
		s = k
		t = B
		u = aV
		goto a
	}
	ab = ct
	goto x
y:
	aW = 0
	cw = m.G1
	if cw == 2 {
		goto ar
	}
	ac = R
	aY = aW
as:
	cD = m.G1
	if cD == 2 {
		goto at
	}
	aZ = aW
au:
	cK = m.G1
	if cK == 0 {
		goto av
	}
	ae = aY
aw:
	cM = m.G1
	a0 = 0
	if base.B2i32(cM == a0)|base.B2i32(aZ == a0) != 0 {
		goto ax
	}
	a1 = ac
ay:
	cP = m.G1
	if cP == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cZ = m.G1
	if cZ == 1 {
		l = d
		n = c
		o = ab
		p = f
		q = aa
		r = j
		s = k
		t = B
		u = 2
		goto a
	}
	Q = a3
	goto z
ar:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aX)))
	cC = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ac = cB
	aY = cC
	goto as
aA:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ac
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ae
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	a3 = 0
	goto f
at:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aZ = cJ
	goto au
av:
	cL = m.G0
	ad = cL - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = ab
	ae = ad
	goto aw
ax:
	m.StepsLeft = b - 1
	cN = Fn3978(m, 2, ae)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto aA
	}
	a1 = cN
	goto ay
az:
	m.G0 = ae + 16
	a3 = a1
	goto f
A:
	a4 = Q + 4
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	au = a4
	goto B
C:
	m.StepsLeft = b - 1
	c2 = Fn3996(m, d, Q)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		l = d
		n = c
		o = au
		p = f
		q = Q
		r = j
		s = k
		t = B
		u = 3
		goto a
	}
	av = c2
	goto D
E:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = av
	f = f + 1
	C = c5
	k = k + 4
	goto t
F:
	m.StepsLeft = b - 1
	c7 = Fn8211(m, c)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		l = d
		n = c
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		u = 4
		goto a
	}
	af = c7
	goto G
H:
	a5 = 0
	da = m.G1
	if da == 2 {
		goto aB
	}
	ag = R
	a7 = a5
aC:
	dh = m.G1
	if dh == 2 {
		goto aD
	}
	a8 = a5
aE:
	do = m.G1
	if do == 0 {
		goto aF
	}
	ai = a7
aG:
	dq = m.G1
	a9 = 0
	if base.B2i32(dq == a9)|base.B2i32(a8 == a9) != 0 {
		goto aH
	}
	ba = ag
aI:
	dt = m.G1
	if dt == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dD = m.G1
	if dD == 1 {
		l = d
		n = af
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		u = 5
		goto a
	}
	aj = bc
	goto I
aB:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(a6)))
	dg = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ag = df
	a7 = dg
	goto aC
aK:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ag
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ai
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 8
	bc = 0
	goto g
aD:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	a8 = dn
	goto aE
aF:
	dp = m.G0
	ah = dp - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = af
	ai = ah
	goto aG
aH:
	m.StepsLeft = b - 1
	dr = Fn3978(m, 2, ai)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aK
	}
	ba = dr
	goto aI
aJ:
	m.G0 = ai + 16
	bc = ba
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = 0
	goto K
L:
	m.StepsLeft = b - 1
	dG = Fn3996(m, d, aj)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		l = d
		n = af
		o = D
		p = aj
		q = F
		r = G
		s = H
		t = I
		u = 6
		goto a
	}
	goto c
M:
	m.StepsLeft = b
	return d
}
func Fn8211(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aD, aE, aF, aG, aH, E, aI, aJ, aK, c, U, V, aL, aM, aN int32
	var aO, aP, aQ, aR, f, aS, aT, F, r, s, aU, n, aV, aW, t, u int32
	var aX, W, aY, aZ, d, a0, a1, a2, X, a3, o, e, a4, Y, a5, a6 int32
	var a7, a8, a9, ba, bb, g, bc, bd, be, bf, bg, bh, bi, Z, bj, aa int32
	var bk, bl, bm, ab, bn, bo, ac, ad, bp, bq, br, bs, bt, bu, ae, bv int32
	var bw, bx, by, bz, af, ag, bA, p, bB, bC, ah, bD, bE, bF, bG, bH int32
	var bI, bJ, h, bK, bL, bM, bN, bO, bP, bQ, G, bR, H, bS, bT, ai int32
	var aj, ak, I, bU, al, bV, bW, bX, am, bY, bZ, an, b0, b1, b2, b3 int32
	var b4, ao, b5, b6, b7, b8, b9, ap, ca, J, cb, cc, i, cd, aq, ce int32
	var cf, cg, ch, ci, cj, ck, v, cl, cm, cn, co, cp, cq, cr, w, cs int32
	var ar, ct, as, cu, cv, x, cw, at, au, cx, cy, K, cz, av, cA, cB int32
	var cC, L, cD, cE, cF, N, O, cG, cH, cI, cJ, cK, aw, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, ax, P, y, cU, ay, q, z, cV, az, Q int32
	var A, cW, cX, B, cY, cZ, c0, aA, R, c1, c2, C, c3, c4, c5, aB int32
	var aC, c6, c7, S, c8, c9, da, j, k, l, db, dc, dd, de, df, dg int32
	var T, dh, di, dj int32
	D = 0
	aD = m.G1
	if aD == 2 {
		goto l
	}
	c = l0
	U = D
	V = D
m:
	aL = m.G1
	if aL == 2 {
		goto n
	}
	f = D
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	r = U
	s = V
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	n = r
s:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	t = c
	u = n
u:
	aX = m.G1
	W = 0
	if base.B2i32(aX == W)|base.B2i32(f == W) != 0 {
		goto v
	}
	d = u
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	o = t
	e = d
b:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	p = o
z:
	bB = m.G1
	if base.B2i32(bB == 0)&base.B2i32(p == 2) != 0 {
		Q = p
		A = e
		goto f
	}
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	J = p
B:
	cb = m.G1
	if cb == 0 {
		goto C
	}
	i = J
D:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	cR = m.G1
	if cR != 0 {
		goto G
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	if cS != 0 {
		aA = i
		R = e
		goto H
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ax = cT
I:
	P = e
	y = ax
J:
	cU = m.G1
	ay = 0
	if base.B2i32(cU == ay)&base.B2i32(y < ay) != 0 {
		aB = y
		aC = P
		goto K
	}
	q = y
	z = P
c:
	cV = m.G1
	if cV == 0 {
		goto L
	}
	Q = q
	A = z
f:
	cW = m.G1
	if cW == 0 {
		goto M
	}
	B = Q
N:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
P:
	c0 = m.G1
	if c0 == 0 {
		goto Q
	}
	aA = B
	R = A
H:
	c1 = m.G1
	if c1 == 0 {
		goto R
	}
	C = aA
S:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
U:
	c5 = m.G1
	if c5 == 0 {
		goto V
	}
	aB = C
	aC = R
K:
	c6 = m.G1
	if c6 == 0 {
		goto W
	}
	S = aB
X:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 6) != 0 {
		goto Y
	}
Z:
	da = m.G1
	if da == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = aI
	U = aK
	V = aJ
	goto m
a:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = l
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(T))) = j
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = s
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	m.StepsLeft = b
	return 0
n:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f = aR
	goto o
p:
	aT = m.G0
	F = aT - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	r = base.B2i32(c&1 == 0)
	s = F
	goto q
r:
	if r == 0 {
		P = r
		y = c >> 1
		goto J
	}
	n = base.B2i32(c&254 == 14)
	goto s
t:
	if n == 0 {
		goto ab
	}
ac:
	t = 0
	u = s + 12
	goto u
ab:
	if c == 0 {
		o = c
		e = n
		goto b
	}
	if c&2 != 0 {
		o = c
		e = n
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW&31 != 20 {
		o = c
		e = n
		goto b
	}
	goto ac
v:
	m.StepsLeft = b - 1
	aY = Fn9981(m, u)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		j = t
		k = u
		l = 0
		goto a
	}
	d = aY
	goto w
x:
	a1 = *(*int32)(unsafe.Add(a, _consts[129]))
	if a1 == d {
		q = t
		z = d
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[130]))
	if a2 == d {
		goto ad
	}
	X = *(*int32)(unsafe.Add(a, _consts[131]))
	a3 = base.B2i32(d != X)
	if d != X {
		Q = a3
		A = d
		goto f
	}
	q = 2
	z = d
	goto c
ad:
	q = 1
	z = d
	goto c
y:
	Y = 0
	a5 = m.G1
	if a5 == 2 {
		goto ae
	}
	g = o
af:
	bc = m.G1
	if bc == 2 {
		goto ag
	}
	Z = Y
ah:
	bj = m.G1
	if bj != 0 {
		goto ai
	}
	aa = base.B2i32(g == 0)
aj:
	bk = m.G1
	if bk == 0 {
		goto ak
	}
al:
	bm = m.G1
	ab = 0
	if base.B2i32(bm == ab)|base.B2i32(Z == ab) != 0 {
		goto am
	}
	ac = g
an:
	ad = ac
ao:
	bp = m.G1
	if bp == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = 1
	bA = m.G1
	if bA == ag {
		j = o
		k = e
		l = ag
		goto a
	}
	p = af
	goto z
ae:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	g = bb
	goto af
aq:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + ae
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = g
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + ae
	af = 0
	goto g
ag:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	Z = bi
	goto ah
ai:
	aa = Y
	goto aj
ak:
	if aa != 0 {
		goto h
	}
	if g&3 != 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if bl&31 == 11 {
		ad = g
		goto ao
	}
h:
	goto al
am:
	m.StepsLeft = b - 1
	bn = Fn7637(m, g, 11, 25313576, 3441)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto aq
	}
	ac = bn
	goto an
ap:
	af = ad
	goto g
A:
	ah = 0
	bD = m.G1
	if bD == 2 {
		goto ar
	}
	h = p
as:
	bK = m.G1
	if bK == 2 {
		goto at
	}
	G = ah
au:
	bR = m.G1
	if bR != 0 {
		goto av
	}
	H = base.B2i32(h == 0)
aw:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto ax
	}
	if H != 0 {
		goto d
	}
	if h&3 != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if ai&2048 != 0 {
		goto d
	}
	aj = base.B2i32(ai&16415 != 16389)
ay:
	if aj != 0 {
		goto az
	}
	ak = 1
aA:
	I = 0
	bU = m.G1
	if base.B2i32(bU == I)|base.B2i32(G == I) != 0 {
		goto aB
	}
	al = I
aC:
	if al != 0 {
		goto aD
	}
aE:
	bW = m.G1
	if bW == 0 {
		goto aF
	}
d:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(G == 1) != 0 {
		goto aG
	}
aH:
	bZ = m.G1
	if bZ == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ca = m.G1
	if ca == 1 {
		j = p
		k = e
		l = 2
		goto a
	}
	J = ap
	goto B
ar:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	h = bJ
	goto as
j:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = an
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + ao
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = h
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + ao
	ap = 0
	goto i
at:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	G = bQ
	goto au
av:
	H = ah
	goto aw
ax:
	aj = H
	goto ay
az:
	ak = bS
	goto aA
aB:
	al = ak
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn9529(m, h)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		an = 0
		goto j
	}
	goto aE
aF:
	ap = h
	goto i
aG:
	m.StepsLeft = b - 1
	Fn5192(m, h)
	a = m.M
	b = m.StepsLeft
	am = 1
	bY = m.G1
	if bY == am {
		an = am
		goto j
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cc = *(*int32)(unsafe.Add(a, uint32(J+12)))
	i = cc
	goto D
E:
	aq = 0
	ce = m.G1
	if ce == 2 {
		goto aJ
	}
	v = i
aK:
	cl = m.G1
	if cl == 2 {
		goto aL
	}
	w = aq
aM:
	cs = m.G1
	if cs != 0 {
		goto aN
	}
	ar = base.B2i32(v == 0)
aO:
	ct = m.G1
	if ct == 0 {
		goto aP
	}
	x = v
aQ:
	cw = m.G1
	at = 0
	if base.B2i32(cw == at)|base.B2i32(w == at) != 0 {
		goto aR
	}
aS:
	cy = m.G1
	if cy == 0 {
		goto aT
	}
	K = x
aU:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(w == 1) != 0 {
		goto aV
	}
aW:
	cB = m.G1
	if cB == 0 {
		goto aX
	}
	L = K
aY:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(w == 2) != 0 {
		goto aZ
	}
a0:
	cF = m.G1
	if cF == 0 {
		goto a1
	}
k:
	cQ = m.G1
	if cQ == 1 {
		j = i
		k = e
		l = 3
		goto a
	}
	goto F
aJ:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	v = ck
	goto aK
e:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = O
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + aw
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = N
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + aw
	goto k
aL:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	w = cr
	goto aM
aN:
	ar = aq
	goto aO
aP:
	if ar != 0 {
		cv = *(*int32)(unsafe.Add(a, _consts[100]))
		x = cv
		goto aQ
	}
	as = *(*int32)(unsafe.Add(a, uint32(v+8)))
	cu = base.B2i32(as < 0)
	if as < 0 {
		K = cu
		goto aU
	}
	goto k
aR:
	au = 0
	m.StepsLeft = b - 1
	Fn5048(m, x, 25238196, au)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		N = x
		O = au
		goto e
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.StepsLeft = b - 1
	Fn10158(m)
	a = m.M
	b = m.StepsLeft
	av = 1
	cA = m.G1
	if cA == av {
		N = K
		O = av
		goto e
	}
	goto aW
aX:
	cC = *(*int32)(unsafe.Add(a, _consts[100]))
	L = cC
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5048(m, L, 27750608, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		N = L
		O = 2
		goto e
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ax = i
	goto I
L:
	m.G0 = s + 16
	az = 1
	m.StepsLeft = b
	return q<<(uint(az)%32) | az
M:
	cX = *(*int32)(unsafe.Add(a, _consts[3]))
	B = cX
	goto N
O:
	m.StepsLeft = b - 1
	Fn5048(m, B, 25186096, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		j = B
		k = A
		l = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c2 = *(*int32)(unsafe.Add(a, _consts[3]))
	C = c2
	goto S
T:
	m.StepsLeft = b - 1
	Fn5048(m, C, 25230163, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		j = C
		k = R
		l = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	c7 = *(*int32)(unsafe.Add(a, _consts[3]))
	S = c7
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5048(m, S, 25209490, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		j = S
		k = aC
		l = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8241(m *base.Module, l0 int32, l1 int32) int32 {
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
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	a7 = Fn4591(m)
	a = m.M
	b = m.StepsLeft
	D = a6
	E = a7
	goto y
z:
	m.StepsLeft = b - 1
	a9 = Fn9485(m, D, o, C, E)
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
func Fn8261(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bC, bD, bE, bF, bG, v, bH, bI, bJ, bK, bL, c, aC, q, r int32
	var aa, bM, bN, bO, bP, bQ, bR, bS, e, bT, bU, I, bV, aD, aE, aF int32
	var bW, bX, bY, bZ, b0, aG, b1, b2, w, f, b3, b4, b5, b6, b7, b8 int32
	var b9, ab, ca, cb, cc, aH, aI, cd, aJ, ce, cf, ac, cg, J, ch, aK int32
	var aL, aM, aN, ad, ci, cj, aO, ck, aP, cl, aQ, aR, aS, cm, cn, co int32
	var cp, cq, cr, aT, cs, ct, cu, ae, cv, d, cw, s, cx, cy, aU, aV int32
	var af, x, y, cz, K, ag, ah, cA, aW, cB, cC, aX, cD, aY, cE, ai int32
	var cF, g, L, cG, aZ, cH, z, A, N, cI, a0, a1, cJ, aj, cK, cL int32
	var cM, cN, cO, ak, cP, cQ, cR, B, a2, a3, cS, cT, cU, cV, cW, cX int32
	var cY, a4, cZ, a5, c0, O, P, c1, a6, al, c2, c3, h, c4, am, a7 int32
	var c5, a8, a9, c6, c7, c8, c9, da, db, an, dc, dd, de, ba, df, bb int32
	var ao, t, dg, dh, di, dj, dk, dl, ap, dm, dn, do, Q, aq, R, dp int32
	var dq, dr, ds, dt, du, dv, ar, dw, bc, dx, dy, dz, bd, dA, dB, be int32
	var dC, dD, dE, dF, dG, dH, as, dI, dJ, dK, bf, dL, bg, dM, bh, dN int32
	var C, D, E, dO, dP, at, dQ, dR, dS, dT, dU, au, dV, dW, dX, F int32
	var bi, bj, dY, dZ, d0, d1, d2, d3, d4, bk, d5, bl, d6, S, T, d7 int32
	var bm, av, d8, d9, i, ea, aw, bn, eb, bo, bp, ec, ed, ee, ef, eg int32
	var eh, ax, ei, ej, ek, bq, el, br, bs, U, em, en, eo, ep, eq, er int32
	var ay, es, et, eu, V, az, W, ev, ew, ex, ey, ez, eA, eB, aA, eC int32
	var bt, eD, eE, eF, bu, eG, eH, bv, eI, eJ, eK, eL, eM, eN, aB, eO int32
	var eP, eQ, bw, eR, bx, by, bz, bA, bB, eS, G, X, Y, Z, eT, eU int32
	var eV, j, k, l, n, o, p, eW, eX, eY, eZ, e0, e1, H, e2, e3 int32
	var e4 int32
	_, _ = dz, eF
	u = 0
	bC = m.G1
	if bC == 2 {
		goto k
	}
	c = l0
	aC = u
	q = u
	r = u
	aa = u
l:
	bM = m.G1
	if bM == 2 {
		goto m
	}
	e = u
n:
	bT = m.G1
	if bT == 0 {
		goto o
	}
	I = aC
p:
	bV = m.G1
	aD = 0
	if base.B2i32(bV == aD)|base.B2i32(e == aD) != 0 {
		goto q
	}
	d = aa
r:
	cw = m.G1
	if cw != 0 {
		goto s
	}
	s = base.B2i32(c == 0)
t:
	cx = m.G1
	if cx == 0 {
		goto u
	}
	af = s
	x = q
	y = r
v:
	cz = m.G1
	if cz == 0 {
		goto w
	}
	ah = af
x:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
z:
	cC = m.G1
	if cC == 0 {
		goto A
	}
	aX = ah
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
	g = c
	L = aX
D:
	cG = m.G1
	if cG == 0 {
		goto E
	}
	z = L
	A = x
	N = y
F:
	cI = m.G1
	if cI|N == 0 {
		goto G
	}
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	bb = A
I:
	ao = N
	t = bb
J:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	bg = z
L:
	dM = m.G1
	if dM == 0 {
		goto M
	}
	C = g
	D = bg
	E = ao
N:
	dO = m.G1
	if dO|E != 0 {
		goto O
	}
	bs = 1
	U = C<<(uint(bs)%32) | bs
P:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
	bx = U
R:
	by = bx
	bz = D
	bA = t
	bB = E
S:
	eS = m.G1
	if eS == 0 {
		goto T
	}
	G = by
	X = bz
	Y = bA
	Z = bB
b:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
V:
	eV = m.G1
	if eV == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 20
	bG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bH
	aC = bL
	q = bI
	r = bJ
	aa = bK
	goto l
a:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = p
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = o
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 20
	m.StepsLeft = b
	return 0
m:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	e = bS
	goto n
o:
	bU = *(*int32)(unsafe.Add(a, _consts[89]))
	I = bU
	goto p
q:
	aE = 2
	aF = 0
	bW = m.G1
	if bW == aE {
		goto X
	}
	w = I
	f = aE
Y:
	b3 = m.G1
	if b3 == 2 {
		goto Z
	}
	ab = aF
aa:
	ca = m.G1
	cb = m.G1
	if cb != 0 {
		goto ab
	}
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	aH = base.B2i32(uint32(f) <= uint32(cc))
ac:
	if aH != 0 {
		goto ad
	}
	aI = 1
ae:
	if aI != 0 {
		goto af
	}
	J = w
ag:
	ch = m.G1
	if ch == 0 {
		goto ah
	}
	ad = f
ai:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(ab == 1) != 0 {
		goto aj
	}
	aP = J
ak:
	cl = m.G1
	if cl == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cv = m.G1
	if cv == 1 {
		j = c
		k = I
		l = q
		n = r
		o = aa
		p = 0
		goto a
	}
	d = ae
	goto r
X:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	w = b1
	f = b2
	goto Y
d:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aS
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aR
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 8
	ae = 0
	goto c
Z:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ab = b9
	goto aa
ab:
	aH = aF
	goto ac
ad:
	aI = ca
	goto ae
af:
	cd = m.G1
	aJ = 0
	if base.B2i32(cd == aJ)|base.B2i32(ab == aJ) != 0 {
		goto am
	}
	ac = w
an:
	cg = m.G1
	if cg == 0 {
		goto ao
	}
	J = ac
	goto ag
am:
	m.StepsLeft = b - 1
	ce = Fn5616(m, w, f)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aQ = w
		aR = f
		aS = 0
		goto d
	}
	ac = ce
	goto an
ao:
	ae = ac
	goto c
ah:
	aK = 4
	aL = f << 2
	if uint32(aL) <= uint32(aK) {
		goto ap
	}
	aM = aL
aq:
	if 126 <= uint32(f) {
		goto ar
	}
	aN = aM + 12
as:
	ad = aN
	goto ai
ap:
	aM = aK
	goto aq
ar:
	aN = 16
	goto as
aj:
	m.StepsLeft = b - 1
	cj = Fn5617(m, J, 0, ad)
	a = m.M
	b = m.StepsLeft
	aO = 1
	ck = m.G1
	if ck == aO {
		aQ = J
		aR = ad
		aS = aO
		goto d
	}
	aP = cj
	goto ak
al:
	ae = aP
	goto c
s:
	s = I
	goto t
u:
	if s != 0 {
		G = c
		X = s
		Y = q
		Z = r
		goto b
	}
	if c&3 != 0 {
		G = c
		X = s
		Y = q
		Z = r
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if cy&31 != 12 {
		G = c
		X = s
		Y = q
		Z = r
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aV = aU & -2
	af = aV
	x = aU
	y = aV
	goto v
w:
	K = af
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 27856108 {
		aX = K
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if ag != 0 {
		K = ag
		goto at
	}
	ah = ag
	goto x
y:
	m.StepsLeft = b - 1
	Fn5088(m, y, 27856108)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cB = m.G1
	if cB == aW {
		j = c
		k = ah
		l = x
		n = y
		o = d
		p = aW
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aY = c + 20
	if x&1 == 0 {
		goto au
	}
	ai = aY
av:
	cF = *(*int32)(unsafe.Add(a, uint32(ai)))
	g = ai
	L = base.B2i32(cF == 0)
	goto D
au:
	cE = *(*int32)(unsafe.Add(a, uint32(aY)))
	ai = cE
	goto av
E:
	if L != 0 {
		by = g
		bz = L
		bA = x
		bB = y
		goto S
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cH = *(*int32)(unsafe.Add(a, _consts[133]))
	z = cH
	A = aZ
	N = base.B2i32(aZ+1073741824 < 0)
	goto F
G:
	a0 = 1
	a1 = A << (uint(a0) % 32)
	ao = a1
	t = a1 | a0
	goto J
H:
	aj = 0
	cK = m.G1
	if cK == 2 {
		goto aw
	}
	B = A
	a2 = aj
	a3 = aj
ax:
	cS = m.G1
	if cS == 2 {
		goto ay
	}
	a4 = aj
az:
	cZ = m.G1
	if cZ == 0 {
		goto aA
	}
	O = a2
	P = a3
aB:
	c1 = m.G1
	a6 = 0
	if base.B2i32(c1 == a6)|base.B2i32(a4 == a6) != 0 {
		goto aC
	}
	h = O
aD:
	c4 = m.G1
	if c4 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	df = m.G1
	if df == 1 {
		j = g
		k = z
		l = A
		n = N
		o = d
		p = 2
		goto a
	}
	bb = ba
	goto I
aw:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(ak)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	B = cP
	a2 = cQ
	a3 = cR
	goto ax
aF:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(an))) = B
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = P
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 12
	ba = 0
	goto e
ay:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	a4 = cY
	goto az
aA:
	a5 = B >> 31
	c0 = *(*int32)(unsafe.Add(a, _consts[21]))
	O = c0
	P = a5 ^ B - a5
	goto aB
aC:
	al = 1
	m.StepsLeft = b - 1
	c2 = Fn4186(m, O, al, al)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == al {
		goto aF
	}
	h = c2
	goto aD
aE:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if am&16384 != 0 {
		goto aG
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = P
	a8 = am
	a9 = 1
aH:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = a9
	if B < 0 {
		goto aI
	}
aJ:
	ba = h
	goto e
aG:
	a7 = am&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	a8 = a7
	a9 = P
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(h))) = a8 & -8193
	goto aJ
K:
	dh = m.G1
	if dh == 2 {
		goto aK
	}
	Q = d
	aq = z
	R = t
aL:
	dp = m.G1
	if dp == 2 {
		goto aM
	}
	ar = 0
aN:
	dw = m.G1
	bc = 0
	if base.B2i32(dw == bc)|base.B2i32(ar == bc) != 0 {
		goto aO
	}
aP:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(ar == 1) != 0 {
		goto aQ
	}
aR:
	dB = m.G1
	if dB == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dL = m.G1
	if dL == 1 {
		j = g
		k = z
		l = t
		n = ao
		o = d
		p = 3
		goto a
	}
	bg = bf
	goto L
aK:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(ap)))
	dn = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	do = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Q = dm
	aq = dn
	R = do
	goto aL
g:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = be
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(as))) = Q
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = R
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	bf = 0
	goto f
aM:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	ar = dv
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn10670(m, Q)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		be = 0
		goto g
	}
	goto aP
aQ:
	m.StepsLeft = b - 1
	dz = Fn10674(m, Q, aq, R)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dA = m.G1
	if dA == bd {
		be = bd
		goto g
	}
	goto aR
aS:
	bf = R
	goto f
M:
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	dN = *(*int32)(unsafe.Add(a, _consts[134]))
	C = bh
	D = dN
	E = base.B2i32(bh+1073741824 < 0)
	goto N
O:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(e == 4) != 0 {
		goto aT
	}
	br = C
aU:
	U = br
	goto P
aT:
	at = 0
	dQ = m.G1
	if dQ == 2 {
		goto aV
	}
	F = C
	bi = at
	bj = at
aW:
	dY = m.G1
	if dY == 2 {
		goto aX
	}
	bk = at
aY:
	d5 = m.G1
	if d5 == 0 {
		goto aZ
	}
	S = bi
	T = bj
a0:
	d7 = m.G1
	bm = 0
	if base.B2i32(d7 == bm)|base.B2i32(bk == bm) != 0 {
		goto a1
	}
	i = S
a2:
	ea = m.G1
	if ea == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	el = m.G1
	if el == 1 {
		j = C
		k = D
		l = t
		n = E
		o = d
		p = 4
		goto a
	}
	br = bq
	goto aU
aV:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 12
	dU = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(au)))
	dW = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(au)+8))
	F = dV
	bi = dW
	bj = dX
	goto aW
a4:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = F
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = T
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	bq = 0
	goto h
aX:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bk = d4
	goto aY
aZ:
	bl = F >> 31
	d6 = *(*int32)(unsafe.Add(a, _consts[21]))
	S = d6
	T = bl ^ F - bl
	goto a0
a1:
	av = 1
	m.StepsLeft = b - 1
	d8 = Fn4186(m, S, av, av)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == av {
		goto a4
	}
	i = d8
	goto a2
a3:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if aw&16384 != 0 {
		goto a5
	}
	eb = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = T
	bo = aw
	bp = 1
a6:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bp
	if F < 0 {
		goto a7
	}
a8:
	bq = i
	goto h
a5:
	bn = aw&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	bo = bn
	bp = T
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(i))) = bo & -8193
	goto a8
Q:
	en = m.G1
	if en == 2 {
		goto a9
	}
	V = d
	az = D
	W = U
ba:
	ev = m.G1
	if ev == 2 {
		goto bb
	}
	aA = 0
bc:
	eC = m.G1
	bt = 0
	if base.B2i32(eC == bt)|base.B2i32(aA == bt) != 0 {
		goto bd
	}
be:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(aA == 1) != 0 {
		goto bf
	}
bg:
	eH = m.G1
	if eH == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eR = m.G1
	if eR == 1 {
		j = U
		k = D
		l = t
		n = E
		o = d
		p = 5
		goto a
	}
	bx = bw
	goto R
a9:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 12
	er = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(ay)))
	et = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	V = es
	az = et
	W = eu
	goto ba
j:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bv
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = V
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = W
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 12
	bw = 0
	goto i
bb:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aA = eB
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn10670(m, V)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		bv = 0
		goto j
	}
	goto be
bf:
	m.StepsLeft = b - 1
	eF = Fn10674(m, V, az, W)
	a = m.M
	b = m.StepsLeft
	bu = 1
	eG = m.G1
	if eG == bu {
		bv = bu
		goto j
	}
	goto bg
bh:
	bw = W
	goto i
T:
	m.StepsLeft = b
	return d
U:
	m.StepsLeft = b - 1
	Fn5089(m, G, 25188835)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		j = G
		k = X
		l = Y
		n = Z
		o = d
		p = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8572(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aI, aJ, aK, aL, aM, w, aN, aO, aP, aQ, aR, d, c, ad, f int32
	var e, aS, aT, aU, aV, aW, aX, aY, g, aZ, h, a0, a1, a2, a3, F int32
	var G, p, a4, ae, a5, af, a6, a7, a8, ag, H, a9, ba, I, bb, bc int32
	var bd, be, bf, bg, ah, bh, bi, J, S, bj, bk, bl, bm, bn, bo, bp int32
	var bq, ai, br, bs, aj, bt, bu, bv, bw, bx, by, bz, ak, bA, bB, bC int32
	var al, am, bD, q, bE, bF, K, bG, bH, bI, bJ, bK, bL, an, bM, bN int32
	var L, T, bO, bP, bQ, bR, bS, bT, bU, bV, ao, bW, bX, ap, bY, bZ int32
	var b0, b1, b2, b3, b4, aq, b5, b6, b7, ar, b8, x, b9, ca, N, cb int32
	var cc, cd, ce, cf, cg, as, ch, ci, O, U, cj, ck, cl, cm, cn, co int32
	var cp, cq, at, cr, cs, au, ct, cu, cv, cw, cx, cy, cz, av, cA, cB int32
	var cC, aw, cD, y, cE, P, cF, ax, Q, cG, cH, ay, cI, r, s, t int32
	var u, cJ, cK, R, cL, cM, cN, v, z, A, B, C, cO, cP, cQ, V int32
	var az, aA, aB, aC, cR, aD, cS, cT, cU, cV, cW, W, cX, cY, cZ, X int32
	var Y, Z, c0, c1, c2, c3, c4, c5, c6, aa, c7, aE, c8, c9, ab, da int32
	var aF, db, dc, aG, aH, dd, de, df, dg, dh, di, ac, dj, dk, dl, dm int32
	var dn, i, j, k, l, n, o, do, dp, dq, dr, ds, dt, D, du, dv int32
	var dw int32
	E = 0
	aI = m.G1
	if aI == 2 {
		goto h
	}
	d = l0
	c = l1
	ad = E
	f = E
	e = E
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	g = E
k:
	aZ = m.G1
	if aZ != 0 {
		goto l
	}
	h = base.B2i32(c == 0)
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	G = h
	p = f
o:
	a4 = m.G1
	if p != 0 {
		goto p
	}
	ae = 1
q:
	if ae != 0 {
		goto r
	}
	H = G
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	I = H
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	q = I
w:
	bE = m.G1
	if bE == 0 {
		goto x
	}
	K = p
y:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	x = K
A:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	N = e
C:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	y = c
E:
	cE = m.G1
	if cE != 0 {
		goto F
	}
	P = base.B2i32(y == 2)
G:
	cF = m.G1
	if cF == 0 {
		goto H
	}
	Q = y
I:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	ay = Q
L:
	cI = m.G1
	if cI == 0 {
		goto M
	}
	r = ay
	s = q
	t = x
	u = P
b:
	cJ = m.G1
	if cJ == 0 {
		goto N
	}
	R = d
O:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	cN = m.G1
	if cN == 0 {
		goto R
	}
	v = R
	z = r
	A = s
	B = t
	C = u
c:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(g == 6) != 0 {
		goto S
	}
T:
	cQ = m.G1
	if cQ == 0 {
		goto U
	}
	V = v
	az = z
	aA = A
	aB = B
	aC = C
V:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 7) != 0 {
		goto W
	}
X:
	dn = m.G1
	if dn == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = aN
	c = aR
	ad = aO
	f = aP
	e = aQ
	goto i
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = o
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = n
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 20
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
	g = aY
	goto k
l:
	h = ad
	goto m
n:
	if h != 0 {
		r = c
		s = h
		t = f
		u = e
		goto b
	}
	if c&3 != 0 {
		r = c
		s = h
		t = f
		u = e
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&31 != 1 {
		r = c
		s = h
		t = f
		u = e
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a3 = *(*int32)(unsafe.Add(a, _consts[89]))
	if a2 != a3 {
		r = c
		s = h
		t = f
		u = e
		goto b
	}
	if d == 0 {
		v = d
		z = c
		A = h
		B = f
		C = e
		goto c
	}
	if d&3 != 0 {
		v = d
		z = c
		A = h
		B = f
		C = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&2048 != 0 {
		v = d
		z = c
		A = F
		B = f
		C = e
		goto c
	}
	G = F
	p = base.B2i32(F&16415 != 16389)
	goto o
p:
	ae = a4
	goto q
r:
	a5 = m.G1
	af = 0
	if base.B2i32(a5 == af)|base.B2i32(g == af) != 0 {
		goto Z
	}
aa:
	a7 = m.G1
	if a7 != 0 {
		goto ab
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = a8
ac:
	H = ag
	goto s
Z:
	m.StepsLeft = b - 1
	Fn9529(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		i = d
		j = c
		k = G
		l = p
		n = e
		o = 0
		goto a
	}
	goto aa
ab:
	ag = G
	goto ac
t:
	if H&1073741824 != 0 {
		V = d
		az = c
		aA = H
		aB = p
		aC = e
		goto V
	}
	ba = *(*int32)(unsafe.Add(a, _consts[135]))
	I = ba
	goto u
v:
	bc = m.G1
	if bc == 2 {
		goto ad
	}
	J = c
	S = I
ae:
	bj = m.G1
	bk = m.G1
	if bk == 2 {
		goto af
	}
	ai = 0
ag:
	if base.B2i32(bj == 0)|base.B2i32(ai == 0) != 0 {
		goto ah
	}
	aj = J
ai:
	bt = m.G1
	if bt == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = 1
	bD = m.G1
	if bD == am {
		i = d
		j = c
		k = I
		l = p
		n = e
		o = am
		goto a
	}
	q = al
	goto w
ad:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	J = bh
	S = bi
	goto ae
ak:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = J
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = S
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	al = 0
	goto d
af:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ai = bq
	goto ag
ah:
	m.StepsLeft = b - 1
	br = Fn10654(m, J, S, 2)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto ak
	}
	aj = br
	goto ai
aj:
	al = aj
	goto d
x:
	bF = *(*int32)(unsafe.Add(a, _consts[136]))
	K = bF
	goto y
z:
	bH = m.G1
	if bH == 2 {
		goto al
	}
	L = c
	T = K
am:
	bO = m.G1
	bP = m.G1
	if bP == 2 {
		goto an
	}
	ao = 0
ao:
	if base.B2i32(bO == 0)|base.B2i32(ao == 0) != 0 {
		goto ap
	}
	ap = L
aq:
	bY = m.G1
	if bY == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b8 = m.G1
	if b8 == 1 {
		i = d
		j = c
		k = q
		l = K
		n = e
		o = 2
		goto a
	}
	x = ar
	goto A
al:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(an)))
	bN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	L = bM
	T = bN
	goto am
as:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = L
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = T
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	ar = 0
	goto e
an:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ao = bV
	goto ao
ap:
	m.StepsLeft = b - 1
	bW = Fn10654(m, L, T, 2)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto as
	}
	ap = bW
	goto aq
ar:
	ar = ap
	goto e
B:
	ca = *(*int32)(unsafe.Add(a, _consts[137]))
	N = ca
	goto C
D:
	cc = m.G1
	if cc == 2 {
		goto at
	}
	O = c
	U = N
au:
	cj = m.G1
	ck = m.G1
	if ck == 2 {
		goto av
	}
	at = 0
aw:
	if base.B2i32(cj == 0)|base.B2i32(at == 0) != 0 {
		goto ax
	}
	au = O
ay:
	ct = m.G1
	if ct == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cD = m.G1
	if cD == 1 {
		i = d
		j = c
		k = q
		l = x
		n = N
		o = 3
		goto a
	}
	y = aw
	goto E
at:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(as)))
	ci = *(*int32)(unsafe.Add(a, uint32(as)+4))
	O = ch
	U = ci
	goto au
aA:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = U
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aw = 0
	goto f
av:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	at = cq
	goto aw
ax:
	m.StepsLeft = b - 1
	cr = Fn10654(m, O, U, 2)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto aA
	}
	au = cr
	goto ay
az:
	aw = au
	goto f
F:
	P = N
	goto G
H:
	if P != 0 {
		ay = y
		goto L
	}
	if y&-3 != 0 {
		goto aB
	}
	ax = 0
aC:
	Q = ax
	goto I
aB:
	ax = 6
	goto aC
J:
	m.StepsLeft = b - 1
	Fn8565(m, d, q, x, Q)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		i = d
		j = Q
		k = q
		l = x
		n = P
		o = 4
		goto a
	}
	goto K
M:
	m.StepsLeft = b
	return d
N:
	cK = *(*int32)(unsafe.Add(a, _consts[19]))
	R = cK
	goto O
P:
	m.StepsLeft = b - 1
	Fn5048(m, R, 25186953, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = R
		j = r
		k = s
		l = t
		n = u
		o = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn5192(m, v)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		i = v
		j = z
		k = A
		l = B
		n = C
		o = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aD = 0
	cS = m.G1
	if cS == 2 {
		goto aD
	}
	X = V
	Y = 839950
	Z = aD
aE:
	c0 = m.G1
	if c0 == 2 {
		goto aF
	}
	aa = aD
aG:
	c7 = m.G1
	aE = 0
	if base.B2i32(c7 == aE)|base.B2i32(aa == aE) != 0 {
		goto aH
	}
	ab = Z
aI:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aa == 1) != 0 {
		goto aJ
	}
aK:
	dc = m.G1
	if dc == 0 {
		goto aL
	}
aM:
	dm = m.G1
	if dm == 1 {
		i = V
		j = az
		k = aA
		l = aB
		n = aC
		o = 7
		goto a
	}
	goto X
aD:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(W)))
	cY = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = cX
	Y = cZ
	Z = cY
	goto aE
g:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aH
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = X
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aG
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	goto aM
aF:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aa = c6
	goto aG
aH:
	m.StepsLeft = b - 1
	c8 = Fn9501(m, 25280134)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aG = Z
		aH = 0
		goto g
	}
	ab = c8
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn8623(m, ab, X, Y)
	a = m.M
	b = m.StepsLeft
	aF = 1
	db = m.G1
	if db == aF {
		aG = ab
		aH = aF
		goto g
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, a7, a8, a9, ba, bb, k, bc, bd, be, bf, bg, i, l, j, ag int32
	var I, bh, bi, bj, bk, bl, bm, bn, d, bo, bp, n, ah, bq, ai, br int32
	var bs, bt, bu, bv, aj, bw, bx, t, J, by, bz, bA, bB, bC, bD, bE int32
	var bF, ak, al, bG, bH, am, bI, bJ, bK, bL, bM, bN, bO, an, bP, bQ int32
	var bR, ao, bS, K, bT, ap, bU, bV, aq, L, ar, bW, bX, o, bY, as int32
	var bZ, at, b0, b1, b2, b3, b4, au, b5, b6, u, N, b7, b8, b9, ca int32
	var cb, cc, cd, ce, av, aw, cf, cg, ax, ch, ci, cj, ck, cl, cm, cn int32
	var ay, co, cp, cq, az, aA, cr, O, cs, aB, ct, cu, cv, P, aC, Q int32
	var c, aD, cw, aE, aF, R, cx, v, cy, cz, cA, cB, cC, w, cD, cE int32
	var cF, aG, aH, aI, cG, cH, cI, cJ, cK, cL, cM, S, cN, cO, T, aJ int32
	var cP, x, y, U, cQ, aK, cR, cS, e, cT, V, cU, cV, cW, aL, cX int32
	var cY, aM, aN, aO, cZ, c0, c1, c2, c3, c4, z, c5, c6, c7, aP, c8 int32
	var W, c9, aQ, da, A, db, aR, dc, dd, p, de, aS, df, dg, dh, X int32
	var di, B, dj, Y, dk, dl, dm, dn, do, C, dp, dq, dr, ds, D, Z int32
	var aa, ab, dt, du, dv, dw, dx, dy, dz, dA, aT, aU, dB, dC, aV, dD int32
	var dE, dF, dG, dH, dI, dJ, E, dK, dL, dM, aW, dN, q, dO, ac, aX int32
	var r, dP, dQ, dR, F, dS, ad, dT, aY, dU, dV, dW, dX, dY, aZ, dZ int32
	var d0, G, ae, d1, d2, d3, d4, d5, d6, d7, d8, a0, a1, d9, ea, a2 int32
	var eb, ec, ed, ee, ef, eg, eh, a3, ei, ej, ek, a4, el, a5, a6, em int32
	var f, g, h, en, eo, ep, eq, er, es, s, et, eu, ev int32
	var ew, af float64
	H = 0
	a7 = m.G1
	if a7 == 2 {
		goto k
	}
	i = l0
	l = l1
	j = l2
	ag = H
	I = H
l:
	bh = m.G1
	if bh == 2 {
		goto m
	}
	d = H
n:
	bo = m.G1
	bp = m.G1
	if bp != 0 {
		goto o
	}
	n = base.B2i32(i == 0)
p:
	if n != 0 {
		goto q
	}
	ah = 1
r:
	if ah != 0 {
		goto s
	}
	ap = i
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	o = ap
v:
	bY = m.G1
	if o != 0 {
		goto w
	}
	as = 1
x:
	if as != 0 {
		goto y
	}
	aB = o
z:
	ct = m.G1
	if ct != 0 {
		goto A
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if cu&4064 != 0 {
		goto B
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j+20)))
	P = cv
C:
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = P
	c = aC
	aD = base.B2i32(aC == 2)
D:
	cw = m.G1
	if aD|cw == 0 {
		goto E
	}
	R = Q
F:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
	W = R
H:
	c9 = m.G1
	if c9 == 0 {
		goto I
	}
	aQ = W
J:
	da = m.G1
	if da != 0 {
		goto K
	}
	A = c & 1
L:
	db = m.G1
	if db == 0 {
		goto M
	}
	p = A
N:
	de = m.G1
	if p != 0 {
		goto O
	}
	aS = 1
P:
	if aS != 0 {
		goto Q
	}
	B = p
R:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	q = B
T:
	dO = m.G1
	if dO == 0 {
		goto U
	}
	aX = q
V:
	r = aX
c:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
	F = r
X:
	dS = m.G1
	if base.B2i32(dS == 0)&base.B2i32(F != 2) != 0 {
		a6 = F
		goto Y
	}
	ad = F
Z:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
	a5 = ad
ab:
	a6 = a5
Y:
	em = m.G1
	if em == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	be = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i = bc
	l = bg
	j = bd
	ag = be
	I = bf
	goto l
a:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = h
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = I
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 20
	m.StepsLeft = b
	return 0
m:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	d = bn
	goto n
o:
	n = ag
	goto p
q:
	ah = bo
	goto r
s:
	bq = m.G1
	ai = 0
	if base.B2i32(bq == ai)|base.B2i32(d == ai) != 0 {
		goto ad
	}
	K = i
ae:
	bT = m.G1
	if bT == 0 {
		goto af
	}
	ap = K
	goto t
ad:
	br = m.G1
	if br == 2 {
		goto ag
	}
	t = i
	J = l
ah:
	by = m.G1
	bz = m.G1
	if bz == 2 {
		goto ai
	}
	ak = 0
aj:
	if base.B2i32(by == 0)|base.B2i32(ak == 0) != 0 {
		goto ak
	}
	am = t
al:
	bI = m.G1
	if bI == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bS = m.G1
	if bS == 1 {
		f = i
		g = n
		h = 0
		goto a
	}
	K = ao
	goto ae
ag:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	bx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	t = bw
	J = bx
	goto ah
an:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = al
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(an))) = t
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = J
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
	ao = 0
	goto d
ai:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ak = bF
	goto aj
ak:
	al = 0
	m.StepsLeft = b - 1
	bG = Fn10948(m, t, J, al)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto an
	}
	am = bG
	goto al
am:
	ao = am
	goto d
af:
	m.StepsLeft = b
	return K
u:
	bV = m.G0
	aq = 16
	L = bV - aq
	m.G0 = L
	m.StepsLeft = b - 1
	ar = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ar
	bW = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	m.StepsLeft = b - 1
	bX = Fn10793(m, bW)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + aq
	o = base.B2i32(base.B2i32(bX != 0) == 0)
	goto v
w:
	as = bY
	goto x
y:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(d == 1) != 0 {
		goto ao
	}
	O = o
ap:
	cs = m.G1
	if cs == 0 {
		goto aq
	}
	aB = O
	goto z
ao:
	at = 0
	b0 = m.G1
	if b0 == 2 {
		goto ar
	}
	u = at
	N = l
as:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto at
	}
	av = at
au:
	if base.B2i32(b7 == 0)|base.B2i32(av == 0) != 0 {
		goto av
	}
	ax = u
aw:
	ch = m.G1
	if ch == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = 1
	cr = m.G1
	if cr == aA {
		f = o
		g = n
		h = aA
		goto a
	}
	O = az
	goto ap
ar:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(au)))
	b6 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	u = b5
	N = b6
	goto as
ay:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aw
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = u
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = N
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	az = 0
	goto e
at:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	av = ce
	goto au
av:
	aw = 0
	m.StepsLeft = b - 1
	cf = Fn10948(m, u, N, aw)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto ay
	}
	ax = cf
	goto aw
ax:
	az = ax
	goto e
aq:
	m.StepsLeft = b
	return O
A:
	Q = aB
	c = n
	aD = I
	goto D
B:
	P = j + 16
	goto C
E:
	aE = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	aF = base.B2i32(aE != 2)
	if aE != 2 {
		aQ = aF
		goto J
	}
	R = aF
	goto F
G:
	v = 0
	cy = m.G1
	if cy == 2 {
		goto az
	}
	af = math.Float64frombits(uint64(0x7ff0000000000000))
	aG = v
	aH = v
	aI = v
aA:
	cG = m.G1
	if cG == 2 {
		goto aB
	}
	S = v
aC:
	cN = m.G1
	if cN == 0 {
		goto aD
	}
	x = aG
	y = aH
	U = aI
aE:
	cQ = m.G1
	aK = 0
	if base.B2i32(cQ == aK)|base.B2i32(S == aK) != 0 {
		goto aF
	}
	e = x
aG:
	cT = m.G1
	if cT == 0 {
		goto aH
	}
	V = y
aI:
	cU = m.G1
	if cU == 0 {
		goto aJ
	}
aK:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(S == 1) != 0 {
		goto aL
	}
b:
	cY = m.G1
	if cY == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c8 = m.G1
	if c8 == 1 {
		f = R
		g = c
		h = 2
		goto a
	}
	W = aP
	goto H
az:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 20
	cC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cC)))
	ew = *(*float64)(unsafe.Add(a, uint32(w)))
	cD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	af = ew
	aG = cF
	aH = cD
	aI = cE
	goto aA
g:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aO
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*float64)(unsafe.Add(a, uint32(z))) = af
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = U
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 20
	aP = 0
	goto f
aB:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	S = cM
	goto aC
aD:
	cO = m.G0
	T = cO - 16
	m.G0 = T
	m.StepsLeft = b - 1
	aJ = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aJ
	cP = *(*int32)(unsafe.Add(a, _consts[22]))
	x = aJ
	y = cP
	U = T
	goto aE
aF:
	m.StepsLeft = b - 1
	cR = Fn5613(m, x, y, 4, 20)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aM = x
		aN = y
		aO = 0
		goto g
	}
	e = cR
	goto aG
aH:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = af
	V = base.B2i32(e == 0)
	goto aI
aJ:
	if V != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cV&8 != 0 {
		goto b
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn10572(m, e)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cX = m.G1
	if cX == aL {
		aM = e
		aN = V
		aO = aL
		goto g
	}
	goto b
aM:
	m.G0 = U + 16
	aP = e
	goto f
I:
	m.StepsLeft = b
	return W
K:
	A = aQ
	goto L
M:
	if A != 0 {
		r = A
		goto c
	}
	if c == 0 {
		goto h
	}
	if c&2 != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	dc = base.B2i32(aR&31 == 10)
	if aR&31 == 10 {
		r = dc
		goto c
	}
h:
	dd = *(*int32)(unsafe.Add(a, _consts[138]))
	p = dd
	goto N
O:
	aS = de
	goto P
Q:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 3) != 0 {
		goto aN
	}
	X = p
aO:
	di = m.G1
	if di == 0 {
		goto aP
	}
aQ:
	B = X
	goto R
aN:
	m.StepsLeft = b - 1
	dg = Fn9958(m, 25329097, 8)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		f = p
		g = c
		h = 3
		goto a
	}
	X = dg
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[138])) = X
	goto aQ
S:
	Y = 0
	dk = m.G1
	if dk == 2 {
		goto aR
	}
	D = c
	Z = B
	aa = Y
	ab = Y
aS:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto aT
	}
	aT = Y
aU:
	if base.B2i32(dt == 0)|base.B2i32(aT == 0) != 0 {
		goto aV
	}
	aV = D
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
		f = B
		g = c
		h = 4
		goto a
	}
	q = aW
	goto T
aR:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	dq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = dp
	Z = dq
	aa = dr
	ab = ds
	goto aS
aY:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aU
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ab
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	aW = 0
	goto i
aT:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aT = dA
	goto aU
aV:
	aU = 0
	m.StepsLeft = b - 1
	dB = Fn10861(m, D, Z, aa, ab, 10, aU)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto aY
	}
	aV = dB
	goto aW
aX:
	aW = aV
	goto i
U:
	if 10 < uint32(q) {
		r = q
		goto c
	}
	ac = int32(1) << (uint(q) % 32) & 1029
	if ac != 0 {
		ad = ac
		goto Z
	}
	aX = ac
	goto V
W:
	m.StepsLeft = b - 1
	dQ = Fn8589(m, j)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		f = r
		g = c
		h = 5
		goto a
	}
	F = dQ
	goto X
aa:
	aY = 0
	dU = m.G1
	if dU == 2 {
		goto aZ
	}
	G = aY
	ae = l
a0:
	d1 = m.G1
	d2 = m.G1
	if d2 == 2 {
		goto a1
	}
	a0 = aY
a2:
	if base.B2i32(d1 == 0)|base.B2i32(a0 == 0) != 0 {
		goto a3
	}
	a2 = G
a4:
	eb = m.G1
	if eb == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	el = m.G1
	if el == 1 {
		f = ad
		g = c
		h = 6
		goto a
	}
	a5 = a4
	goto ab
aZ:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 8
	dY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	G = dZ
	ae = d0
	goto a0
a6:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = a1
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = G
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ae
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 8
	a4 = 0
	goto j
a1:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	a0 = d8
	goto a2
a3:
	a1 = 0
	m.StepsLeft = b - 1
	d9 = Fn10948(m, G, ae, a1)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto a6
	}
	a2 = d9
	goto a4
a5:
	a4 = a2
	goto j
ac:
	m.StepsLeft = b
	return a6
}
func Fn8641(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, aX, aY, aZ, a0, a1, R, a2, a3, a4, d, c, ao, a5, a6, a7 int32
	var a8, a9, ba, bb, h, bc, r, bd, k, be, bf, ap, B, bg, aq, ar int32
	var S, T, bh, as, C, bi, bj, bk, bl, bm, v, bn, bo, bp, bq, br int32
	var s, D, at, au, av, bs, bt, bu, bv, bw, bx, by, U, bz, bA, l int32
	var aw, w, E, F, bB, ax, bC, bD, x, bE, V, bF, W, G, bG, bH int32
	var ay, H, az, bI, X, bJ, bK, Y, bL, aA, aB, aC, bM, aD, aE, aF int32
	var bN, bO, bP, bQ, bR, bS, y, bT, bU, bV, aG, bW, z, bX, I, bY int32
	var Z, bZ, b0, aH, b1, aa, b2, ab, ac, b3, b4, g, e, b5, b6, b7 int32
	var f, b8, J, b9, aI, ca, K, ad, cb, cc, cd, ae, ce, A, cf, aJ int32
	var cg, ch, aK, aL, af, ci, i, t, u, cj, L, ck, cl, cm, cn, co int32
	var N, cp, cq, cr, aM, aN, aO, cs, ct, cu, cv, cw, cx, cy, ag, cz int32
	var cA, ah, aP, cB, O, P, ai, cC, aQ, cD, cE, j, cF, aj, cG, cH int32
	var cI, aR, cJ, cK, aS, aT, aU, cL, cM, cN, cO, cP, cQ, Q, cR, cS int32
	var cT, aV, cU, ak, cV, cW, cX, aW, cY, n, o, p, q, cZ, c0, c1 int32
	var c2, c3, c4, al, c5, c6, c7 int32
	var c8, c9, am float64
	an = 0
	aX = m.G1
	if aX == 2 {
		goto m
	}
	d = l0
	c = l1
	ao = an
n:
	a5 = m.G1
	if a5 == 2 {
		goto o
	}
	h = an
p:
	bc = m.G1
	if bc != 0 {
		goto q
	}
	r = c & 1
r:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	T = r
t:
	bh = m.G1
	as = 0
	if base.B2i32(bh == as)|base.B2i32(h == as) != 0 {
		goto u
	}
	z = T
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	I = z
x:
	bY = m.G1
	if bY == 0 {
		goto y
	}
	Z = I
z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	aa = d
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	ab = aa
	ac = Z
D:
	b3 = m.G1
	if b3 == 0 {
		goto E
	}
F:
	g = ab
	e = ac
b:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	f = c
H:
	b8 = m.G1
	if b8 != 0 {
		goto I
	}
	J = base.B2i32(f == 0)
J:
	b9 = m.G1
	if b9 == 0 {
		goto K
	}
	ad = J
L:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	ae = ad
N:
	ce = m.G1
	if ce == 0 {
		goto O
	}
	A = ae
f:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
	aK = f
Q:
	aL = A
	af = aK
R:
	ci = m.G1
	if ci == 0 {
		goto S
	}
	i = aL
	t = af
	u = e
c:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(h == 5) != 0 {
		goto T
	}
	ak = t
U:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 6) != 0 {
		goto V
	}
	aW = i
W:
	cY = m.G1
	if cY == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(R)))
	a3 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	d = a2
	c = a4
	ao = a3
	goto n
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = q
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(al))) = n
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = p
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	m.StepsLeft = b
	return 0
o:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	h = bb
	goto p
q:
	r = ao
	goto r
s:
	if r == 0 {
		goto Y
	}
	switch c - 1 {
	case 0:
		i = d
		t = c
		u = r
		goto c
	default:
		g = d
		e = r
		goto b
	case 2:
		Z = r
		goto z
	}
g:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if bf&32 != 0 {
		S = k
		goto h
	}
	ap = 0
	if base.B2i32(k == ap) == base.B2i32(c == ap) {
		g = d
		e = k
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	if B == bg {
		S = B
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, _consts[140]))
	ar = base.B2i32(aq == B)
	if aq == B {
		g = d
		e = ar
		goto b
	}
	S = ar
h:
	T = S
	goto t
Y:
	k = c & 2
	if c == 0 {
		goto g
	}
	if k != 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	switch be&31 - 4 {
	case 0:
		I = k
		goto x
	default:
		goto g
	case 6:
		g = d
		e = k
		goto b
	case 11:
		ab = d
		ac = k
		goto D
	}
u:
	C = 0
	bi = m.G1
	if bi == 2 {
		goto Z
	}
	s = c
	D = 1
	at = C
	au = C
	av = C
aa:
	bs = m.G1
	if bs == 2 {
		goto ab
	}
	U = C
ac:
	bz = m.G1
	if bz == 0 {
		goto ad
	}
	w = at
	E = au
	F = av
ae:
	bB = m.G1
	ax = 0
	if base.B2i32(bB == ax)|base.B2i32(U == ax) != 0 {
		goto af
	}
	x = E
ag:
	bE = m.G1
	if bE != 0 {
		goto ah
	}
	V = base.B2i32(x == 0)
ai:
	bF = m.G1
	if bF == 0 {
		goto aj
	}
	az = x
ak:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(U == 1) != 0 {
		goto al
	}
	Y = s
am:
	bL = m.G1
	if bL != 0 {
		goto an
	}
	if Y&-3 != 0 {
		goto ao
	}
	aA = 0
ap:
	aB = aA
aq:
	aC = aB
ar:
	bM = m.G1
	if bM == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bW = m.G1
	if bW == 1 {
		n = d
		o = c
		p = T
		q = 0
		goto a
	}
	z = aG
	goto v
Z:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	bo = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	br = *(*int32)(unsafe.Add(a, uint32(v)+4))
	s = bn
	D = br
	at = bo
	au = bp
	av = bq
	goto aa
j:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aF
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(y))) = s
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aE
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	aG = 0
	goto i
ab:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	U = by
	goto ac
ad:
	bA = m.G0
	l = bA - 32
	m.G0 = l
	aw = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 303130
	w = l
	E = aw
	F = l + 8
	goto ae
af:
	m.StepsLeft = b - 1
	bC = Fn10845(m, E, s, 140, F)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		aD = E
		aE = F
		aF = 0
		goto j
	}
	x = bC
	goto ag
ah:
	V = F
	goto ai
aj:
	if V != 0 {
		H = x
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if W == 0 {
		H = W
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(W+8)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bG&15 != 1 {
		H = G
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if bH != 3689 {
		H = G
		goto d
	}
	if s == D {
		goto at
	}
	ay = 0
au:
	aC = ay
	goto ar
d:
	*(*int32)(unsafe.Add(a, uint32(w))) = D
	az = H
	goto ak
at:
	ay = 6
	goto au
al:
	X = 1
	m.StepsLeft = b - 1
	bJ = Fn10846(m, s, 140, X, w)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == X {
		aD = az
		aE = V
		aF = X
		goto j
	}
	Y = bJ
	goto am
an:
	aB = Y
	goto aq
ao:
	aA = 6
	goto ap
as:
	m.G0 = w + 32
	aG = aC
	goto i
w:
	if z != 0 {
		i = d
		t = c
		u = z
		goto c
	}
	g = d
	e = z
	goto b
y:
	c8 = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_ne(c8, float64(0)) != 0 {
		g = d
		e = I
		goto b
	}
	i = d
	t = c
	u = I
	goto c
A:
	m.StepsLeft = b - 1
	b0 = Fn8640(m, d)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b1 = m.G1
	if b1 == aH {
		n = d
		o = c
		p = Z
		q = aH
		goto a
	}
	aa = b0
	goto B
C:
	m.StepsLeft = b
	return aa
E:
	b4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if b4 == 1 {
		i = ab
		t = c
		u = ac
		goto c
	}
	goto F
G:
	m.StepsLeft = b - 1
	b6 = Fn8639(m, g, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		n = g
		o = c
		p = e
		q = 2
		goto a
	}
	f = b6
	goto H
I:
	J = g
	goto J
K:
	if J != 0 {
		A = J
		goto f
	}
	aI = f & 3
	if aI != 0 {
		A = aI
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	K = ca&31 - 4
	switch K {
	case 0:
		aL = K
		af = f
		goto R
	default:
		A = K
		goto f
	case 11:
	}
	ad = K
	goto L
M:
	m.StepsLeft = b - 1
	cc = Fn8640(m, f)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		n = ad
		o = f
		p = e
		q = 3
		goto a
	}
	ae = cc
	goto N
O:
	m.StepsLeft = b
	return ae
P:
	aJ = 0
	m.StepsLeft = b - 1
	cg = Fn10846(m, f, 3505, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		n = A
		o = f
		p = e
		q = 4
		goto a
	}
	aK = cg
	goto Q
S:
	m.StepsLeft = b
	return af
T:
	L = 0
	ck = m.G1
	if ck == 2 {
		goto av
	}
	am = float64(0)
	aM = L
	aN = L
	aO = L
aw:
	cs = m.G1
	if cs == 2 {
		goto ax
	}
	ag = L
ay:
	cz = m.G1
	if cz == 0 {
		goto az
	}
	O = aM
	P = aN
	ai = aO
aA:
	cC = m.G1
	aQ = 0
	if base.B2i32(cC == aQ)|base.B2i32(ag == aQ) != 0 {
		goto aB
	}
	j = O
aC:
	cF = m.G1
	if cF == 0 {
		goto aD
	}
	aj = P
aE:
	cG = m.G1
	if cG == 0 {
		goto aF
	}
aG:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(ag == 1) != 0 {
		goto aH
	}
e:
	cK = m.G1
	if cK == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cU = m.G1
	if cU == 1 {
		n = i
		o = t
		p = u
		q = 5
		goto a
	}
	ak = aV
	goto U
av:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 20
	co = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(co)))
	c9 = *(*float64)(unsafe.Add(a, uint32(N)))
	cp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(N)+8))
	am = c9
	aM = cr
	aN = cp
	aO = cq
	goto aw
l:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aU
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*float64)(unsafe.Add(a, uint32(Q))) = am
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ai
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
	aV = 0
	goto k
ax:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	ag = cy
	goto ay
az:
	cA = m.G0
	ah = cA - 16
	m.G0 = ah
	m.StepsLeft = b - 1
	aP = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aP
	cB = *(*int32)(unsafe.Add(a, _consts[22]))
	O = aP
	P = cB
	ai = ah
	goto aA
aB:
	m.StepsLeft = b - 1
	cD = Fn5613(m, O, P, 4, 20)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		aS = O
		aT = P
		aU = 0
		goto l
	}
	j = cD
	goto aC
aD:
	*(*float64)(unsafe.Add(a, uint32(j+12))) = am
	aj = base.B2i32(j == 0)
	goto aE
aF:
	if aj != 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cH&8 != 0 {
		goto e
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn10572(m, j)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cJ = m.G1
	if cJ == aR {
		aS = j
		aT = aj
		aU = aR
		goto l
	}
	goto e
aI:
	m.G0 = ai + 16
	aV = j
	goto k
V:
	m.StepsLeft = b - 1
	cW = Fn8639(m, i, ak)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		n = i
		o = ak
		p = u
		q = 6
		goto a
	}
	aW = cW
	goto W
X:
	m.StepsLeft = b
	return aW
}
func Fn8808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ, aR, E, F, d, ag int32
	var ah, aS, aT, aU, aV, aW, aX, aY, f, aZ, a0, P, e, t, a1, ai int32
	var a2, a3, G, a4, H, a5, a6, a7, a8, I, u, v, a9, ba, aj, bb int32
	var Q, bc, R, J, S, bd, be, bf, ak, al, am, K, bg, an, w, x int32
	var bh, ao, bi, ap, bj, bk, bl, bm, bn, T, bo, bp, c, aq, bq, br int32
	var bs, bt, bu, bv, bw, i, bx, U, by, bz, ar, as, V, bA, at, bB int32
	var bC, au, bD, bE, j, bF, bG, av, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, aw, bQ, bR, ax, bS, y, z, bT, bU, bV, bW, bX, bY, W, bZ int32
	var b0, b1, b2, b3, ay, az, aA, b4, aB, b5, L, X, b6, b7, aC, b8 int32
	var Y, Z, b9, ca, A, cb, aD, aa, cc, cd, ab, ce, cf, cg, k, l int32
	var n, o, ch, ci, cj, ck, cl, cm, p, cn, co, cp int32
	var cq, B, N, cr, g, cs, ct, ac, ad, cu, ae, af, aE, cv, C, q float64
	var D, r, aF, s float64
	var aG, aH int64
	O = 0
	aI = m.G1
	if aI == 2 {
		goto e
	}
	E = l0
	F = l1
	d = l2
	ag = O
	B = float64(0)
	ah = O
f:
	aS = m.G1
	if aS == 2 {
		goto g
	}
	f = O
h:
	aZ = m.G1
	if aZ == 0 {
		goto i
	}
	e = ag
	t = ah
j:
	a1 = m.G1
	ai = 0
	if base.B2i32(a1 == ai)|base.B2i32(f == ai) != 0 {
		goto k
	}
	G = F
l:
	a4 = m.G1
	if a4 != 0 {
		goto m
	}
	H = base.B2i32(G != 2)
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	I = H
	u = G
	v = t
p:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	Q = I
r:
	bc = m.G1
	if bc == 0 {
		al = Q
		am = u
		K = v
		goto s
	}
	R = Q
	J = u
	S = v
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	ak = R
v:
	al = ak
	am = J
	K = S
s:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	w = al
	x = am
	N = B
x:
	bh = m.G1
	if w != 0 {
		goto y
	}
	ao = 1
z:
	if ao != 0 {
		goto A
	}
	aA = w
	r = N
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	L = aA
	X = x
D:
	b6 = m.G1
	if b6 == 0 {
		goto E
	}
	Z = L
F:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	A = Z
d:
	cb = m.G1
	if cb == 0 {
		goto I
	}
	aD = A
	aa = X
	aF = r
J:
	cc = m.G1
	if cc == 0 {
		goto K
	}
	ab = aD
L:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	cg = m.G1
	if cg == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cq = *(*float64)(unsafe.Add(a, uint32(h)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = aN
	F = aR
	d = aO
	ag = aP
	B = cq
	ah = aQ
	goto f
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = o
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 28
	m.StepsLeft = b
	return 0
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	f = aY
	goto h
i:
	a0 = m.G0
	P = a0 - 32
	m.G0 = P
	e = P
	t = P + 16
	goto j
k:
	m.StepsLeft = b - 1
	a2 = Fn8848(m, E, F, t)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		k = E
		l = F
		s = B
		n = t
		o = 0
		goto a
	}
	G = a2
	goto l
m:
	H = E
	goto n
o:
	if H != 0 {
		R = H
		J = G
		S = t
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = a8
	u = a6
	v = a7
	goto p
q:
	m.StepsLeft = b - 1
	ba = Fn8849(m, d, I, u, v)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bb = m.G1
	if bb == aj {
		k = I
		l = u
		s = B
		n = v
		o = aj
		goto a
	}
	Q = ba
	goto r
u:
	m.StepsLeft = b - 1
	be = Fn8789(m, d, J)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		k = R
		l = J
		s = B
		n = S
		o = 2
		goto a
	}
	ak = be
	goto v
w:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = base.B2i32(an == 2)
	x = an
	N = float64(0)
	goto x
y:
	ao = bh
	goto z
A:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	D = N
Q:
	b3 = m.G1
	if b3 == 0 {
		goto R
	}
	az = w
S:
	aA = az
	r = D
	goto B
P:
	ap = 0
	bj = m.G1
	if bj == 2 {
		goto T
	}
	c = x
	aq = ap
	g = float64(0)
U:
	bq = m.G1
	if bq == 2 {
		goto V
	}
	i = ap
W:
	bx = m.G1
	if bx != 0 {
		goto X
	}
	U = base.B2i32(c == 0)
Y:
	by = m.G1
	if by == 0 {
		goto Z
	}
	V = U
aa:
	bA = m.G1
	at = 0
	if base.B2i32(bA == at)|base.B2i32(i == at) != 0 {
		goto ab
	}
ac:
	bC = m.G1
	if bC == 0 {
		goto ad
	}
	au = V
ae:
	bD = m.G1
	if bD == 0 {
		goto af
	}
	j = au
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
ai:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(i == 1) != 0 {
		goto aj
	}
	ac = g
ak:
	bI = m.G1
	if bI == 0 {
		goto al
	}
	ad = ac
am:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(i == 2) != 0 {
		goto an
	}
	ae = ad
ao:
	bL = m.G1
	if bL == 0 {
		goto ap
	}
	af = ae
aq:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 3) != 0 {
		goto ar
	}
as:
	bO = m.G1
	if bO == 0 {
		goto at
	}
	aE = af
au:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 4) != 0 {
		goto av
	}
	ax = c
aw:
	bS = m.G1
	if bS == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b2 = m.G1
	if b2 == 1 {
		k = w
		l = x
		s = N
		n = K
		o = 3
		goto a
	}
	D = q
	goto Q
T:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(T)))
	cr = *(*float64)(unsafe.Add(a, uint32(T)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c = bo
	aq = bp
	g = cr
	goto U
c:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = z
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(W))) = c
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = y
	*(*float64)(unsafe.Add(a, uint32(W)+8)) = C
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	q = float64(0)
	goto b
V:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	i = bw
	goto W
X:
	U = aq
	goto Y
Z:
	if U == 0 {
		goto ay
	}
az:
	ar = 0
	as = base.B2i32(c&1 == ar)
	if as == ar {
		goto aA
	}
	V = as
	goto aa
ay:
	bz = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		au = bz
		goto ae
	}
	goto az
aA:
	q = base.F64_convert_i32_s(c >> 1)
	goto b
ab:
	m.StepsLeft = b - 1
	Fn5110(m, c, 25187715)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		y = V
		C = g
		z = 0
		goto c
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	j = bE&31 - 4
	goto ag
ah:
	switch j {
	case 0:
		goto aB
	case 1:
		af = g
		goto aq
	default:
		aE = g
		goto au
	case 6:
	case 11:
		ad = g
		goto am
	}
	goto ai
aB:
	cs = *(*float64)(unsafe.Add(a, uint32(c+12)))
	q = cs
	goto b
aj:
	m.StepsLeft = b - 1
	ct = Fn4245(m, c)
	a = m.M
	b = m.StepsLeft
	av = 1
	bH = m.G1
	if bH == av {
		y = j
		C = g
		z = av
		goto c
	}
	ac = ct
	goto ak
al:
	q = ac
	goto b
an:
	m.StepsLeft = b - 1
	cu = Fn7657(m, c)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		y = j
		C = ad
		z = 2
		goto c
	}
	ae = cu
	goto ao
ap:
	q = ae
	goto b
ar:
	m.StepsLeft = b - 1
	Fn5110(m, c, 25187715)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		y = j
		C = af
		z = 3
		goto c
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	aw = 4
	m.StepsLeft = b - 1
	bQ = Fn7634(m, c, aw, 25187715, 3505)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		y = j
		C = aE
		z = aw
		goto c
	}
	ax = bQ
	goto aw
ax:
	cv = *(*float64)(unsafe.Add(a, uint32(ax+12)))
	q = cv
	goto b
R:
	ay = base.B2i32(base.F64_gt(D, float64(0)) == 0)
	if base.F64_gt(D, float64(0)) == 0 {
		aD = ay
		aa = x
		aF = D
		goto J
	}
	az = ay
	goto S
C:
	if base.F64_le(r, float64(0)) != 0 {
		goto aC
	}
	aG = base.I64_trunc_sat_f64_u(base.F64_mul(r, float64(1e+09)))
aD:
	if base.F64_ge(r, float64(9.223372036854776e+18)) != 0 {
		goto aE
	}
	aH = aG
aF:
	*(*int64)(unsafe.Add(a, uint32(d+404))) = aH
	aB = *(*int32)(unsafe.Add(a, _consts[141]))
	b5 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	L = base.B2i32(aB != b5)
	X = aB
	goto D
aC:
	aG = 0
	goto aD
aE:
	aH = -1
	goto aF
E:
	if L != 0 {
		A = L
		goto d
	}
	b7 = base.B2i32(d == 0)
	if d == 0 {
		A = b7
		goto d
	}
	aC = d & 3
	if aC != 0 {
		A = aC
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	Y = b8 & 8
	if Y != 0 {
		A = Y
		goto d
	}
	Z = Y
	goto F
G:
	m.StepsLeft = b - 1
	Fn10572(m, d)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		k = Z
		l = X
		s = r
		n = K
		o = 4
		goto a
	}
	goto H
I:
	m.G0 = e + 32
	m.StepsLeft = b
	return d
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	cd = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = cd
	goto L
M:
	m.StepsLeft = b - 1
	Fn5048(m, ab, 25386707, e)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		k = ab
		l = aa
		s = aF
		n = K
		o = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, av, aw, ax, ay, az, h, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var l, v, o, w, x, y, S, B, T, aJ, aK, aL, aM, aN, aO, aP int32
	var C, aQ, aR, D, z, g, aS, U, aT, aU, j, aV, E, aW, V, c int32
	var W, aX, F, aY, X, G, aZ, a0, a1, a2, a3, a4, H, p, Y, d int32
	var Z, a5, I, a6, aa, J, a7, a8, a9, ba, bb, ab, ac, ad, ae, af int32
	var s, n, bc, K, bd, be, ag, bf, q, bg, t, e, ah, bh, L, bi int32
	var ai, N, bj, bk, bl, bm, bn, bo, bp, A, O, r, aj, ak, f, al int32
	var bq, P, br, am, Q, bs, bt, bu, bv, bw, R, an, ao, ap, bx, aq int32
	var k, by, ar, as, at, au, bz, bA, bB, bC, bD, bE, i, bF, bG, bH int32
	u = 0
	av = m.G1
	if av == 2 {
		goto l
	}
	l = l0
	v = l1
	o = l2
	w = l3
	x = l4
	y = l5
	S = u
	B = u
	T = u
m:
	aJ = m.G1
	if aJ == 2 {
		goto n
	}
	C = u
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	z = S
	g = T
q:
	aS = m.G1
	U = 0
	if base.B2i32(aS == U)|base.B2i32(C == U) != 0 {
		goto r
	}
	j = B
s:
	aV = m.G1
	if aV != 0 {
		goto t
	}
	E = base.B2i32(0 <= j)
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
	ad = l
	ae = E
w:
	af = ad
	s = ae
	n = j
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto y
	}
	K = af
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(C == 1) != 0 {
		goto A
	}
	q = n
B:
	bg = m.G1
	if bg == 0 {
		goto C
	}
D:
	bx = m.G1
	if bx != 0 {
		goto E
	}
	aq = 0
F:
	k = aq
e:
	by = m.G1
	if by == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 36
	az = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = aA
	v = aI
	o = aB
	w = aC
	x = aD
	y = aE
	S = aF
	B = aG
	T = aH
	goto m
f:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = au
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = g
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 36
	m.StepsLeft = b
	return 0
n:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	C = aP
	goto o
p:
	aR = m.G0
	D = aR - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	z = D + 12
	g = D
	goto q
r:
	m.StepsLeft = b - 1
	aT = Fn9024(m, z, v, o, w, x, y)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		ar = l
		as = z
		at = B
		au = 0
		goto f
	}
	j = aT
	goto s
t:
	E = z
	goto u
v:
	if E == 0 {
		goto H
	}
	if j == 0 {
		goto g
	}
	if o == j {
		goto g
	}
	if j != 13 {
		goto I
	}
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	k = j
	goto e
H:
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if V == 0 {
		goto h
	}
	c = V
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= uint32(W-8) {
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	Fn8997(m, aY)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn12704(m, c)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		c = X
		goto J
	}
h:
	k = j
	goto e
a:
	m.StepsLeft = b - 1
	Fn12704(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn8997(m, a3)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn12704(m, a2)
	a = m.M
	b = m.StepsLeft
	goto a
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn8997(m, a1)
	a = m.M
	b = m.StepsLeft
	goto a
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn8997(m, a0)
	a = m.M
	b = m.StepsLeft
	goto a
P:
	G = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if G == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn12704(m, aZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12704(m, G)
	a = m.M
	b = m.StepsLeft
	goto a
K:
	switch W {
	case 0:
	case 1:
		goto P
	default:
		goto a
	case 4:
		goto M
	case 5:
		goto O
	case 6:
		goto N
	case 7:
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aX == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if F == 0 {
		goto a
	}
	if F == c+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12704(m, F)
	a = m.M
	b = m.StepsLeft
	goto a
I:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	p = Fn12702(m, 44)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		ab = 8
		*(*int32)(unsafe.Add(a, uint32(p))) = ab
		*(*int32)(unsafe.Add(a, uint32(l))) = p
		*(*int32)(unsafe.Add(a, uint32(p+ab))) = 0
		ac = p + 4
		*(*int32)(unsafe.Add(a, uint32(ac))) = H
		ad = ac
		ae = p
		goto w
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if H == Y {
		goto i
	}
	d = H
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(Z-8) {
		goto R
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn8997(m, a6)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn12704(m, d)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		d = aa
		goto Q
	}
i:
	k = -5
	goto e
b:
	m.StepsLeft = b - 1
	Fn12704(m, d)
	a = m.M
	b = m.StepsLeft
	goto i
S:
	bb = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8997(m, bb)
	a = m.M
	b = m.StepsLeft
	goto b
T:
	ba = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn12704(m, ba)
	a = m.M
	b = m.StepsLeft
	goto b
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn8997(m, a9)
	a = m.M
	b = m.StepsLeft
	goto b
V:
	a8 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8997(m, a8)
	a = m.M
	b = m.StepsLeft
	goto b
W:
	J = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if J == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn12704(m, a7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12704(m, J)
	a = m.M
	b = m.StepsLeft
	goto b
R:
	switch Z {
	case 0:
	case 1:
		goto W
	default:
		goto b
	case 4:
		goto T
	case 5:
		goto V
	case 6:
		goto U
	case 7:
		goto S
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if a5 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if I == 0 {
		goto b
	}
	if I == d+20 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn12704(m, I)
	a = m.M
	b = m.StepsLeft
	goto b
y:
	if o == n {
		k = n
		goto e
	}
	if n == 13 {
		k = n
		goto e
	}
	K = g + 12
	goto z
A:
	m.StepsLeft = b - 1
	be = Fn9024(m, K, v, o, w, x, y)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bf = m.G1
	if bf == ag {
		ar = K
		as = s
		at = n
		au = ag
		goto f
	}
	q = be
	goto B
C:
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q < 0 {
		goto X
	}
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if bo == 8 {
		goto Y
	}
	m.StepsLeft = b - 1
	r = Fn12702(m, 44)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto Z
	}
	R = 8
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	*(*int32)(unsafe.Add(a, uint32(r+R))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	an = s + R
	*(*int32)(unsafe.Add(a, uint32(an))) = r
	ao = an
	ap = r
aa:
	if q != 0 {
		af = ao
		s = ap
		n = q
		goto x
	}
	goto D
X:
	if t == 0 {
		goto j
	}
	e = t
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(ah-8) {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b - 1
	Fn8997(m, bi)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn12704(m, e)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		e = ai
		goto ab
	}
j:
	k = q
	goto e
c:
	m.StepsLeft = b - 1
	Fn12704(m, e)
	a = m.M
	b = m.StepsLeft
	goto j
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn8997(m, bn)
	a = m.M
	b = m.StepsLeft
	goto c
ae:
	bm = *(*int32)(unsafe.Add(a, uint32(e+36)))
	m.StepsLeft = b - 1
	Fn12704(m, bm)
	a = m.M
	b = m.StepsLeft
	goto c
af:
	bl = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn8997(m, bl)
	a = m.M
	b = m.StepsLeft
	goto c
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn8997(m, bk)
	a = m.M
	b = m.StepsLeft
	goto c
ah:
	N = *(*int32)(unsafe.Add(a, uint32(e+40)))
	if N == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn12704(m, bj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12704(m, N)
	a = m.M
	b = m.StepsLeft
	goto c
ac:
	switch ah {
	case 0:
	case 1:
		goto ah
	default:
		goto c
	case 4:
		goto ae
	case 5:
		goto ag
	case 6:
		goto af
	case 7:
		goto ad
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if bh == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if L == 0 {
		goto c
	}
	if L == e+20 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12704(m, L)
	a = m.M
	b = m.StepsLeft
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = t
	bp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = bp
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if O != 0 {
		A = O
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	ao = O
	ap = A
	goto aa
Z:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(s+8))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ak == aj {
		goto k
	}
	f = ak
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 <= uint32(al-8) {
		goto ak
	}
	br = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m.StepsLeft = b - 1
	Fn8997(m, br)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn12704(m, f)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		f = am
		goto aj
	}
k:
	k = -5
	goto e
d:
	m.StepsLeft = b - 1
	Fn12704(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
al:
	bw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn8997(m, bw)
	a = m.M
	b = m.StepsLeft
	goto d
am:
	bv = *(*int32)(unsafe.Add(a, uint32(f+36)))
	m.StepsLeft = b - 1
	Fn12704(m, bv)
	a = m.M
	b = m.StepsLeft
	goto d
an:
	bu = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b - 1
	Fn8997(m, bu)
	a = m.M
	b = m.StepsLeft
	goto d
ao:
	bt = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn8997(m, bt)
	a = m.M
	b = m.StepsLeft
	goto d
ap:
	Q = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if Q == 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn12704(m, bs)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12704(m, Q)
	a = m.M
	b = m.StepsLeft
	goto d
ak:
	switch al {
	case 0:
	case 1:
		goto ap
	default:
		goto d
	case 4:
		goto am
	case 5:
		goto ao
	case 6:
		goto an
	case 7:
		goto al
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if bq == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if P == 0 {
		goto d
	}
	if P == f+20 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn12704(m, P)
	a = m.M
	b = m.StepsLeft
	goto d
E:
	aq = q
	goto F
G:
	m.G0 = g + 16
	m.StepsLeft = b
	return k
}
func Fn9239(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aG, aH, aI, aJ, aK, q, aL, aM, aN, aO, aP, aQ, c, aa, I int32
	var J, ab, f, aR, aS, aT, aU, aV, aW, aX, e, aY, aZ, ac, ad, t int32
	var y, a0, ae, K, a1, af, ag, z, g, a2, ah, L, a3, a4, a5, a6 int32
	var a7, u, a8, a9, ba, bb, bc, N, O, A, ai, aj, bd, be, bf, bg int32
	var bh, bi, bj, ak, bk, bl, P, al, bm, bn, bo, Q, R, bp, am, bq int32
	var br, an, bs, bt, bu, bv, bw, bx, by, v, bz, bA, bB, ao, bC, d int32
	var bD, ap, bE, aq, bF, ar, S, h, bG, bH, as, bI, at, bJ, r, bK int32
	var bL, au, av, B, T, i, bM, C, U, V, bN, bO, bP, aw, bQ, W int32
	var bR, ax, bS, w, x, bT, ay, bU, bV, bW, az, X, bX, aA, bY, bZ int32
	var b0, b1, b2, b3, b4, aB, b5, b6, b7, b8, b9, ca, cb, aC, cc, cd int32
	var D, ce, aD, cf, cg, Y, ch, ci, cj, ck, cl, cm, aE, cn, co, cp int32
	var cq, cr, aF, cs, Z, ct, E, cu, cv, cw, F, G, H, cx, cy, cz int32
	var j, k, l, n, o, cA, cB, cC, cD, cE, cF, s, cG, cH, cI int32
	p = 0
	aG = m.G1
	if aG == 2 {
		goto g
	}
	c = l0
	aa = p
	I = p
	J = p
	ab = p
	f = p
h:
	aR = m.G1
	if aR == 2 {
		goto i
	}
	e = p
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	z = aa
	g = ab
l:
	a2 = m.G1
	ah = 0
	if base.B2i32(a2 == ah)|base.B2i32(e == ah) != 0 {
		goto m
	}
	d = J
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	S = z
	h = I
p:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	at = S
r:
	bJ = m.G1
	if bJ != 0 {
		goto s
	}
	r = base.B2i32(c == 0)
t:
	bK = m.G1
	if bK == 0 {
		goto u
	}
	B = r
	T = h
	i = f
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	V = T
x:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	bP = m.G1
	if bP == 0 {
		goto A
	}
	aw = V
B:
	bQ = m.G1
	if bQ == 0 {
		goto C
	}
	w = B
	x = aw
D:
	bT = m.G1
	if w != 0 {
		goto E
	}
	ay = 1
F:
	if ay != 0 {
		goto G
	}
	X = w
H:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	Z = X
J:
	ct = m.G1
	if ct == 0 {
		goto K
	}
	E = Z
L:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
N:
	cw = m.G1
	if cw == 0 {
		goto O
	}
	F = E
	G = x
	H = i
c:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
Q:
	cz = m.G1
	if cz == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 24
	aK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aL
	aa = aQ
	I = aM
	J = aO
	ab = aN
	f = aP
	goto h
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = o
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = n
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	m.StepsLeft = b
	return 0
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	e = aX
	goto j
k:
	aZ = m.G0
	ac = aZ - 16
	m.G0 = ac
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	t = c + 4
b:
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if y == 0 {
		goto S
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if a0&8220 != 0 {
		goto T
	}
	af = y
U:
	ag = af
V:
	z = ag
	g = ac
	goto l
d:
	switch c {
	case 0:
		t = 28506500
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
	ad = 28507996
Z:
	t = ad
	goto b
X:
	t = 28506496
	goto b
W:
	t = 28506492
	goto b
Y:
	ad = 28506428
	goto Z
S:
	ag = 0
	goto V
T:
	ae = y
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if a1&8220 != 0 {
		ae = K
		goto aa
	}
	af = K
	goto U
m:
	L = 0
	a3 = m.G1
	if a3 == 2 {
		goto ab
	}
	N = z
	O = 24
	A = 27862460
	ai = L
	aj = L
ac:
	bd = m.G1
	if bd == 2 {
		goto ad
	}
	ak = L
ae:
	bk = m.G1
	if bk == 0 {
		goto af
	}
	Q = ai
	R = aj
ag:
	bp = m.G1
	am = 0
	if base.B2i32(bp == am)|base.B2i32(ak == am) != 0 {
		goto ah
	}
	an = A
ai:
	bs = m.G1
	if bs == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bC = m.G1
	if bC == 1 {
		j = z
		k = I
		l = J
		n = f
		o = 0
		goto a
	}
	d = ao
	goto n
ab:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	N = a8
	O = a9
	A = ba
	ai = bc
	aj = bb
	goto ac
ak:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Q
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
	ao = 0
	goto e
ad:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ak = bj
	goto ae
af:
	bl = m.G0
	P = bl - 16
	m.G0 = P
	m.StepsLeft = b - 1
	al = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = al
	bm = *(*int32)(unsafe.Add(a, uint32(al+28)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+328)))
	Q = bo
	R = P
	goto ag
ah:
	m.StepsLeft = b - 1
	bq = Fn5625(m, Q, N, O, A)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto ak
	}
	an = bq
	goto ai
aj:
	m.G0 = R + 16
	ao = an
	goto e
o:
	ap = d + 20
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	aq = bE & 1
	if aq != 0 {
		goto al
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = bF
am:
	S = aq
	h = ar
	goto p
al:
	ar = ap
	goto am
q:
	m.StepsLeft = b - 1
	bH = Fn9434(m, h, 27862532, 0)
	a = m.M
	b = m.StepsLeft
	as = 1
	bI = m.G1
	if bI == as {
		j = S
		k = h
		l = d
		n = f
		o = as
		goto a
	}
	at = bH
	goto r
s:
	r = at
	goto t
u:
	if r != 0 {
		F = r
		G = h
		H = f
		goto c
	}
	if c&3 != 0 {
		F = r
		G = h
		H = f
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL&31 != 12 {
		F = r
		G = h
		H = f
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	B = av
	T = av
	i = au
	goto v
w:
	C = T
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27862460 {
		aw = C
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if U != 0 {
		C = U
		goto an
	}
	V = U
	goto x
y:
	m.StepsLeft = b - 1
	Fn5088(m, B, 27862460)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		j = B
		k = V
		l = d
		n = i
		o = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	W = c + 20
	if i&1 != 0 {
		goto ao
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	ax = bR
ap:
	bS = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	w = base.B2i32(bS != 27862524)
	x = W
	goto D
ao:
	ax = W
	goto ap
E:
	ay = bT
	goto F
G:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 3) != 0 {
		goto aq
	}
	az = w
ar:
	X = az
	goto H
aq:
	m.StepsLeft = b - 1
	bV = Fn9231(m, d)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		j = w
		k = x
		l = d
		n = i
		o = 3
		goto a
	}
	az = bV
	goto ar
I:
	aA = 0
	bY = m.G1
	if bY == 2 {
		goto as
	}
	aB = aA
at:
	b5 = m.G1
	if b5 == 2 {
		goto au
	}
	aC = aA
av:
	cc = m.G1
	if cc == 0 {
		goto aw
	}
	D = aB
ax:
	ce = m.G1
	aD = 0
	if base.B2i32(ce == aD)|base.B2i32(aC == aD) != 0 {
		goto ay
	}
	Y = D
az:
	ch = m.G1
	if ch == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cs = m.G1
	if cs == 1 {
		j = X
		k = x
		l = d
		n = i
		o = 4
		goto a
	}
	Z = aF
	goto J
as:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aB = b4
	goto at
aB:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + aE
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = D
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + aE
	aF = 0
	goto f
au:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aC = cb
	goto av
aw:
	cd = *(*int32)(unsafe.Add(a, _consts[142]))
	D = cd
	goto ax
ay:
	m.StepsLeft = b - 1
	cf = Fn5614(m, D, 8, 40)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto aB
	}
	Y = cf
	goto az
aA:
	*(*int64)(unsafe.Add(a, uint32(Y+12))) = 2
	aF = Y
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	E = g + 4
	goto L
M:
	m.StepsLeft = b - 1
	Fn9201(m, c, 4399, E)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		j = E
		k = x
		l = d
		n = i
		o = 5
		goto a
	}
	goto N
O:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
P:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25185224)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		j = F
		k = G
		l = d
		n = H
		o = 6
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9455(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aU, aV, aW, aX, aY, g, aZ, a0, a1, a2, a3, a4, a5, c, K int32
	var L, N, O, o, p, a6, a7, a8, a9, ba, bb, bc, C, bd, be, P int32
	var Q, R, bf, q, j, r, d, bg, i, bh, S, T, s, D, bi, E int32
	var bj, bk, U, t, u, F, v, w, bl, V, bm, bn, x, bo, W, bp int32
	var X, Y, Z, aa, ab, ac, bq, ad, br, ae, af, ag, k, ah, l, G int32
	var y, bs, ai, aj, ak, bt, bu, al, am, an, bv, n, e, bw, bx, by int32
	var bz, z, ao, A, bA, ap, aq, ar, B, H, as, bB, bC, at, bD, bE int32
	var au, bF, bG, I, bH, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var bI, aG, aH, aI, aJ, aK, aL, bJ, bK, J, bL, aM, bM, bN, aN, aO int32
	var aP, aQ, aR, aS, aT, bO, bP, bQ, bR, bS, bT, h, bU, bV, bW int32
	var bX int64
	f = 0
	aU = m.G1
	if aU == 2 {
		goto e
	}
	c = l0
	K = f
	L = f
	N = f
	O = f
	o = f
	p = f
f:
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	C = f
h:
	bd = m.G1
	if bd == 0 {
		goto i
	}
	q = K
	j = L
	r = N
	d = O
j:
	bg = m.G1
	if bg == 0 {
		goto k
	}
	t = q
	u = j
	F = r
	v = o
	w = p
l:
	bl = m.G1
	V = 0
	if base.B2i32(bl == V)|base.B2i32(C == V) != 0 {
		goto m
	}
	x = F
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	aw = c
	ax = t
	ay = u
	az = x
p:
	aA = aw
	aB = ax
	aC = ay
	aD = az
	aE = v
	aF = w
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	aG = aA
	aH = aB
	aI = aC
	aJ = aD
	aK = aE
	aL = aF
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	J = aG
u:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(C == 1) != 0 {
		goto v
	}
w:
	bN = m.G1
	if bN == 0 {
		goto x
	}
	m.StepsLeft = b
	return
e:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 28
	aY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aZ
	K = a5
	L = a0
	N = a4
	O = a1
	o = a2
	p = a3
	goto f
d:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aT
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aS
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 28
	m.StepsLeft = b
	return
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	C = bc
	goto h
i:
	be = m.G0
	P = be - 32
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, uint32(c+12)))
	R = Q << 2
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	q = R
	j = base.B2i32(uint32(int32(1)<<(uint(bf)%32)) < uint32(R))
	r = Q
	d = P
	goto j
k:
	if j != 0 {
		aA = c
		aB = q
		aC = j
		aD = r
		aE = o
		aF = p
		goto q
	}
	i = r << 1
	if 134217728 <= uint32(i) {
		aG = c
		aH = q
		aI = j
		aJ = i
		aK = o
		aL = p
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bh
	S = 32 - base.I32_clz(i)
	T = 2
	if uint32(T) < uint32(S) {
		goto y
	}
	s = T
z:
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(s)
	D = s << 3
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(D)+uint32(_consts[143]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(bi)
	E = int32(8) << (uint(s) % 32)
	bj = base.B2i32(uint32(i) < 16)
	if uint32(i) < 16 {
		goto A
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[144])))
	U = int32(int64(bk<<2) + int64(E))
B:
	t = U
	u = E
	F = i
	v = D + 27864048
	w = bj
	goto l
y:
	s = S
	goto z
A:
	U = E
	goto B
m:
	m.StepsLeft = b - 1
	bm = Fn5787(m, t)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		aN = c
		aO = t
		aP = u
		aQ = F
		aR = v
		aS = w
		aT = 0
		goto d
	}
	x = bm
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if w != 0 {
		goto b
	}
	W = u + x
	if W == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v+4)))
	X = bp << 2
	if X == 0 {
		goto b
	}
	base.MemoryFill(m, W, int32(0), X)
b:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(Y)
	Z = d + 8
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(aa) < uint32(ab) {
		goto C
	}
D:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	H = int32(8) << (uint(B) % 32)
	as = c + 20
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 5 <= uint32(B) {
		goto E
	}
	at = H
F:
	m.StepsLeft = b - 1
	Fn5812(m, bB, at)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(as))) = bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bE)
	au = 1
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+9)))
	*(*uint16)(unsafe.Add(a, uint32(c+au))) = uint16(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bG
	I = c + 3
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	av = bH + au
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(av)
	aw = I
	ax = B
	ay = av
	az = H
	goto p
C:
	ac = 20
	bq = *(*int32)(unsafe.Add(a, uint32(c+ac)))
	ad = d + 10
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	af = d + 28
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	k = int32(int64(ag) + int64(int32(8)<<(uint(ae)%32)))
	ah = d + ac
	l = Y
	G = aa
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = bq + G<<3
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if bs != -1 {
		goto H
	}
	aq = l
I:
	ar = G + 1
	if ar != ab {
		l = aq
		G = ar
		goto G
	}
	goto D
H:
	ai = ag + l<<3
	if y != ai {
		goto J
	}
K:
	if base.B2i32(uint32(ae) < 5)|base.B2i32(k == 0) != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ak = -1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	am = al
	an = al
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 5 <= uint32(aj) {
		goto M
	}
	n = 0
N:
	e = am & int32(int64(ak<<(uint(bt)%32))^int64(ak))
	switch bu {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n+e<<2)))
	z = bz
c:
	if 2 <= uint32(z) {
		goto R
	}
	A = l + 2
	switch br {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k+e<<2))) = A
a:
	bA = *(*int32)(unsafe.Add(a, uint32(ah)))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bA + ap
	aq = l + ap
	goto I
J:
	bX = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = bX
	goto K
M:
	bv = *(*int32)(unsafe.Add(a, uint32(af)))
	n = int32(int64(bv) + int64(int32(8)<<(uint(aj)%32)))
	goto N
Q:
	by = *(*int32)(unsafe.Add(a, uint32(n+e<<2)))
	z = by
	goto c
P:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(n+e<<1))))
	z = bx
	goto c
O:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e+n))))
	z = bw
	goto c
R:
	ao = int32(uint32(an) >> 11)
	am = ao + e*5 + 1
	an = ao
	goto L
U:
	*(*int32)(unsafe.Add(a, uint32(k+e<<2))) = A
	goto a
T:
	*(*uint16)(unsafe.Add(a, uint32(k+e<<1))) = uint16(A)
	goto a
S:
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(A)
	goto a
E:
	bC = *(*int32)(unsafe.Add(a, uint32(B<<3)+uint32(_consts[144])))
	at = int32(int64(H) + int64(bC<<2))
	goto F
r:
	m.G0 = d + 32
	m.StepsLeft = b
	return
t:
	bK = *(*int32)(unsafe.Add(a, _consts[23]))
	J = bK
	goto u
v:
	m.StepsLeft = b - 1
	Fn5048(m, J, 25252483, 0)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bM = m.G1
	if bM == aM {
		aN = J
		aO = aH
		aP = aI
		aQ = aJ
		aR = aK
		aS = aL
		aT = aM
		goto d
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10116(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ad, ae, af, ag, ah, f, ai, aj, ak, al, am, an, I, d, g int32
	var h, J, K, ao, ap, aq, ar, as, at, au, i, av, aw, L, N, w int32
	var l, n, ax, ay, O, az, P, Q, C, e, x, aA, y, D, E, aB int32
	var R, aC, aD, S, aE, T, aF, c, aG, F, z, U, G, aH, o, A int32
	var aI, V, aJ, aK, B, aL, aM, W, X, Y, aN, p, q, r, aO, aP int32
	var aQ, Z, aa, ab, aR, aS, H, aT, aU, aV, s, t, u, v, aW, aX int32
	var aY, aZ, a0, a1, j, a2, a3, a4 int32
	var ac, a5 int64
	k = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	I = l0
	d = l1
	g = k
	h = k
	J = k
	K = k
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	i = k
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	w = I
	l = J
	n = K
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	C = w
	e = g
	x = h
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	E = C
l:
	aB = m.G1
	R = 0
	if base.B2i32(aB == R)|base.B2i32(i == R) != 0 {
		goto m
	}
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	S = E
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	o = S
	A = x
r:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
t:
	aK = m.G1
	if aK != 0 {
		goto u
	}
	B = o + 44
v:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	W = B
	X = e
	Y = A
y:
	aN = m.G1
	if aN == 0 {
		goto z
	}
	p = W
	q = X
	r = Y
b:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	Z = p
	aa = q
	ab = r
D:
	aR = m.G1
	if aR == 0 {
		goto E
	}
	H = Z
F:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(f)+20))
	I = ai
	d = aj
	g = an
	h = ak
	J = al
	K = am
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = v
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 24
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
	i = au
	goto f
g:
	aw = m.G0
	L = aw - 16
	m.G0 = L
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	w = N & 131072
	l = L
	n = N
	goto h
i:
	if w != 0 {
		W = w
		X = g
		Y = h
		goto y
	}
	ay = base.B2i32(d == 0)
	if d == 0 {
		p = ay
		q = g
		r = h
		goto b
	}
	O = d & 3
	if O != 0 {
		p = O
		q = g
		r = h
		goto b
	}
	az = base.B2i32(n&31 != 12)
	if n&31 != 12 {
		p = az
		q = g
		r = h
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+16)))
	Q = P & -2
	C = Q
	e = Q
	x = P
	goto j
k:
	y = C
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 27866560 {
		S = y
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if D != 0 {
		y = D
		goto J
	}
	E = D
	goto l
m:
	m.StepsLeft = b - 1
	Fn5088(m, e, 27866560)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		s = E
		t = e
		u = x
		v = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	T = d + 20
	if x&1 == 0 {
		goto K
	}
	c = T
L:
	aG = *(*int32)(unsafe.Add(a, _consts[13]))
	ac = *(*int64)(unsafe.Add(a, uint32(aG+192)))
	F = c + 8
	a5 = *(*int64)(unsafe.Add(a, uint32(F)))
	if ac != a5 {
		goto M
	}
	G = F
N:
	aH = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aH == 0 {
		Z = c
		aa = e
		ab = G
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n | 131072
	o = c
	A = G
	goto r
K:
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	c = aF
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int64)(unsafe.Add(a, uint32(F))) = ac
	z = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+48))) = z
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = U
	*(*int32)(unsafe.Add(a, uint32(c+40))) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	*(*int32)(unsafe.Add(a, uint32(z))) = z
	G = z
	goto N
s:
	m.StepsLeft = b - 1
	Fn10103(m, o, 2147483647)
	a = m.M
	b = m.StepsLeft
	V = 1
	aJ = m.G1
	if aJ == V {
		s = o
		t = e
		u = A
		v = V
		goto a
	}
	goto t
u:
	B = o
	goto v
w:
	m.StepsLeft = b - 1
	Fn10103(m, B, 2147483647)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		s = B
		t = e
		u = A
		v = 2
		goto a
	}
	goto x
z:
	m.G0 = l + 16
	m.StepsLeft = b
	return d
A:
	m.StepsLeft = b - 1
	Fn5089(m, d, 25257572)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		s = p
		t = q
		u = r
		v = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	aS = *(*int32)(unsafe.Add(a, _consts[19]))
	H = aS
	goto F
G:
	m.StepsLeft = b - 1
	Fn5048(m, H, 25285955, l)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		s = H
		t = aa
		u = ab
		v = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10338(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, Z, aa, ab, ac, ad, t, ae, af, ag, ah, b, H, p, I, ai int32
	var aj, ak, al, am, an, ao, e, ap, aq, J, k, f, ar, K, d, C int32
	var as, at, u, au, L, N, av, aw, v, ax, ay, O, az, l, aA, P int32
	var w, aB, aC, aD, x, aE, Q, R, S, q, aF, T, U, D, aG, aH int32
	var aI, E, aJ, y, r, aK, aL, V, aM, aN, z, aO, aP, aQ, W, X int32
	var F, aR, Y, n, o, aS, aT, A, aU, aV, aW, G, aX, g, h, i int32
	var j, aY, aZ, a0, a1, a2, a3, B, a4, a5, a6 int32
	s = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	b = l0
	H = s
	p = s
	I = s
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	e = s
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	k = H
	f = I
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	d = k
	C = p
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	u = C
n:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(e == L) != 0 {
		goto o
	}
	v = u
p:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	l = v
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	w = l
t:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	x = d
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	R = x
x:
	S = R
	q = w
y:
	aF = m.G1
	if aF == 0 {
		goto z
	}
	D = S
A:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	E = D
C:
	aJ = m.G1
	if aJ == 0 {
		X = q
		F = E >> 1
		goto D
	}
	y = E
	r = q
c:
	aK = m.G1
	if aK == 0 {
		goto E
	}
F:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	z = y
H:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
	W = z
J:
	X = r
	F = W
D:
	aR = m.G1
	Y = 0
	if base.B2i32(aR == Y)&base.B2i32(F < Y) != 0 {
		G = b
		goto d
	}
	n = F
	o = X
b:
	aS = m.G1
	if aS == 0 {
		goto K
	}
	A = b
L:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 6) != 0 {
		goto M
	}
N:
	aW = m.G1
	if aW == 0 {
		goto O
	}
	G = A
d:
	aX = m.G1
	if aX == 0 {
		goto P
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
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	af = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = ae
	H = ah
	p = af
	I = ag
	goto f
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
	m.StepsLeft = c
	return 0
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	e = ao
	goto h
i:
	aq = m.G0
	J = aq - 32
	m.G0 = J
	k = base.B2i32(b&1 == 0)
	f = J
	goto j
k:
	if k != 0 {
		K = int32(uint32(b&2) >> 1)
		d = K | base.B2i32(b == 0)
		C = K
		goto l
	}
	if b < -172799 {
		n = k
		o = p
		goto b
	}
	if b == -172799 {
		n = k
		o = p
		goto b
	}
	if 172801 <= b {
		n = k
		o = p
		goto b
	}
	G = b
	goto d
m:
	if d == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -172799
	u = f + 16
	goto n
Q:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if at&31 == 10 {
		w = C
		goto t
	}
	goto R
o:
	N = 1
	m.StepsLeft = c - 1
	av = Fn10846(m, b, 135, N, u)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == N {
		g = b
		h = d
		i = u
		j = 0
		goto a
	}
	v = av
	goto p
q:
	m.StepsLeft = c - 1
	ay = Fn4201(m, v, b, -172799)
	a = m.M
	c = m.StepsLeft
	O = 1
	az = m.G1
	if az == O {
		g = b
		h = d
		i = v
		j = O
		goto a
	}
	l = ay
	goto r
s:
	if l <= 0 {
		n = d
		o = l
		goto b
	}
	P = base.B2i32(d == 0)
	if d == 0 {
		S = P
		q = l
		goto y
	}
	y = P
	r = l
	goto c
u:
	m.StepsLeft = c - 1
	aC = Fn4248(m, b, -172799)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		g = b
		h = d
		i = w
		j = 2
		goto a
	}
	x = aC
	goto v
w:
	Q = base.B2i32(x < 2)
	if x < 2 {
		n = Q
		o = w
		goto b
	}
	R = Q
	goto x
z:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = base.B2i32(T&31 != 10)
	if T&31 != 10 {
		y = U
		r = q
		goto c
	}
	D = U
	goto A
B:
	m.StepsLeft = c - 1
	aH = Fn4248(m, b, 172801)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		g = b
		h = D
		i = q
		j = 3
		goto a
	}
	E = aH
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(f))) = 172801
	goto F
G:
	V = 1
	m.StepsLeft = c - 1
	aM = Fn10846(m, b, 135, V, f)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == V {
		g = b
		h = y
		i = r
		j = 4
		goto a
	}
	z = aM
	goto H
I:
	m.StepsLeft = c - 1
	aP = Fn4201(m, z, b, 172801)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		g = b
		h = z
		i = r
		j = 5
		goto a
	}
	W = aP
	goto J
K:
	aT = *(*int32)(unsafe.Add(a, _consts[3]))
	A = aT
	goto L
M:
	m.StepsLeft = c - 1
	Fn5048(m, A, 25273959, 0)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		g = A
		h = n
		i = o
		j = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.G0 = f + 32
	m.StepsLeft = c
	return G
}
func Fn10366(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bk, bl, bm, bn, bo, t, bp, bq, br, bs, bt, d, h, aH, u int32
	var v, bu, bv, bw, bx, by, bz, bA, e, bB, bC, Y, aI, bD, aJ, bE int32
	var bF, ai, bG, w, bH, bI, bJ, bK, bL, x, bM, bN, bO, bP, bQ, f int32
	var y, z, aK, aL, bR, bS, bT, bU, bV, bW, bX, Z, bY, bZ, aM, q int32
	var A, b0, b1, aN, aO, aj, B, C, b2, aa, ak, al, b3, aP, b4, b5 int32
	var aQ, b6, aR, b7, ab, b8, D, E, F, b9, aS, ca, cb, aT, aU, aV int32
	var cc, cd, ce, am, cf, cg, ch, an, ao, ap, aq, ci, cj, ck, cl, cm int32
	var cn, G, co, cp, cq, aW, aX, cr, i, cs, H, ct, cu, cv, cw, cx int32
	var I, cy, cz, cA, cB, cC, g, J, K, aY, aZ, cD, cE, cF, cG, cH int32
	var cI, cJ, ac, cK, cL, a0, r, L, cM, cN, a1, a2, ar, N, O, cO int32
	var ad, as, at, cP, a3, cQ, cR, a4, cS, a5, cT, ae, cU, P, Q, R int32
	var cV, a6, cW, cX, a7, a8, a9, cY, cZ, c0, au, c1, c2, c3, av, aw int32
	var ax, ay, c4, c5, c6, c7, c8, c9, S, da, db, dc, ba, dd, c, de int32
	var bb, s, p, df, dg, dh, di, bc, bd, be, bf, T, af, dj, az, aA int32
	var dk, dl, aB, dm, bg, U, ag, dn, aC, aD, do, dp, aE, dq, bh, V int32
	var ah, dr, ds, dt, du, aF, aG, dv, dw, dx, j, k, l, n, o, dy int32
	var dz, dA, dB, dC, dD, W, dE, dF, dG int32
	var bi, bj, dH, dI int64
	X = 0
	bk = m.G1
	if bk == 2 {
		goto m
	}
	d = l0
	h = l1
	aH = X
	u = X
	v = X
n:
	bu = m.G1
	if bu == 2 {
		goto o
	}
	e = X
p:
	bB = m.G1
	bC = m.G1
	if bC != 0 {
		goto q
	}
	Y = base.B2i32(d == h)
r:
	if Y != 0 {
		goto s
	}
	aI = 1
t:
	if aI == 0 {
		goto b
	}
	bD = m.G1
	aJ = 0
	if base.B2i32(bD == aJ)|base.B2i32(e == aJ) != 0 {
		goto u
	}
	ai = Y
v:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	i = ai
x:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
	c = h
z:
	de = m.G1
	if de == 0 {
		goto A
	}
	s = u
	p = v
B:
	df = m.G1
	if df == 0 {
		goto C
	}
D:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
c:
	di = m.G1
	if di == 0 {
		goto F
	}
	T = i
	af = s
G:
	dj = m.G1
	if dj == 0 {
		goto H
	}
	aA = af
I:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	aB = aA
i:
	dm = m.G1
	if dm == 0 {
		goto L
	}
	U = T
	ag = aB
M:
	dn = m.G1
	if dn == 0 {
		goto N
	}
	aD = ag
O:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	aE = aD
j:
	dq = m.G1
	if dq == 0 {
		goto R
	}
	V = U
	ah = aE
S:
	dr = m.G1
	if dr == 0 {
		goto T
	}
U:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
d:
	du = m.G1
	if du == 0 {
		goto W
	}
	aG = c
X:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
b:
	dx = m.G1
	if dx == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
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
	d = bp
	h = bt
	aH = bq
	u = br
	v = bs
	goto n
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = o
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = n
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 20
	m.StepsLeft = b
	return 0
o:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	e = bA
	goto p
q:
	Y = aH
	goto r
s:
	aI = bB
	goto t
u:
	m.StepsLeft = b - 1
	bE = Fn7605(m, d, h)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = h
		k = Y
		l = u
		n = v
		o = 0
		goto a
	}
	ai = bE
	goto v
w:
	w = 0
	bH = m.G1
	if bH == 2 {
		goto aa
	}
	f = h
	y = w
	z = w
	aK = w
	aL = w
ab:
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	Z = w
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	q = aK
	A = aL
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
	aj = y
	B = z
	C = q
ah:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
	al = aj
aj:
	b3 = m.G1
	aP = 0
	if base.B2i32(b3 == aP)|base.B2i32(Z == aP) != 0 {
		goto ak
	}
al:
	b5 = m.G1
	if b5 == 0 {
		goto am
	}
	aQ = al
an:
	b6 = m.G1
	if b6 == 0 {
		goto ao
	}
	D = aQ
	E = B
	F = C
e:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(Z == 1) != 0 {
		goto ap
	}
aq:
	cb = m.G1
	if cb == 0 {
		goto ar
	}
	aT = D
	aU = E
	aV = F
as:
	cc = m.G1
	if cc == 0 {
		goto at
	}
	am = aT
au:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(Z == 2) != 0 {
		goto av
	}
aw:
	ch = m.G1
	if ch == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aX = 1
	cr = m.G1
	if cr == aX {
		j = h
		k = ai
		l = u
		n = v
		o = aX
		goto a
	}
	i = aW
	goto x
aa:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 20
	bL = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	f = bM
	y = bN
	z = bQ
	aK = bO
	aL = bP
	goto ab
f:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aq
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ao
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	aW = 0
	goto k
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	Z = bX
	goto ad
ae:
	bZ = m.G0
	aM = bZ - 16
	m.G0 = aM
	q = base.B2i32(f == 0)
	A = aM
	goto af
ag:
	if q != 0 {
		D = y
		E = z
		F = q
		goto e
	}
	if f&3 != 0 {
		D = y
		E = z
		F = q
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b1&31 != 12 {
		D = y
		E = z
		F = q
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aO = aN & -2
	aj = aO
	B = aN
	C = aO
	goto ah
ai:
	aa = aj
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 27867056 {
		aQ = aa
		goto an
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if ak != 0 {
		aa = ak
		goto ay
	}
	al = ak
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5088(m, C, 27867056)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		an = al
		ao = B
		ap = C
		aq = 0
		goto f
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aR = f + 20
	if B&1 == 0 {
		goto az
	}
	ab = aR
aA:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(ab+28))))
	if b8&14336 == 6144 {
		aT = ab
		aU = B
		aV = C
		goto as
	}
	m.G0 = A + 16
	aW = ab
	goto k
az:
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	ab = b7
	goto aA
ap:
	m.StepsLeft = b - 1
	Fn5089(m, f, 25267125)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ca = m.G1
	if ca == aS {
		an = D
		ao = E
		ap = F
		aq = aS
		goto f
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cd = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	ce = Fn7591(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A))) = ce
	am = cd
	goto au
av:
	m.StepsLeft = b - 1
	Fn5048(m, am, 25386467, A)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		an = am
		ao = aU
		ap = aV
		aq = 2
		goto f
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	H = 0
	ct = m.G1
	if ct == 2 {
		goto aB
	}
	g = d
	J = H
	K = H
	aY = H
	aZ = H
aC:
	cD = m.G1
	if cD == 2 {
		goto aD
	}
	ac = H
aE:
	cK = m.G1
	if cK == 0 {
		goto aF
	}
	r = aY
	L = aZ
aG:
	cM = m.G1
	if cM == 0 {
		goto aH
	}
	ar = J
	N = K
	O = r
aI:
	cO = m.G1
	if cO == 0 {
		goto aJ
	}
	at = ar
aK:
	cP = m.G1
	a3 = 0
	if base.B2i32(cP == a3)|base.B2i32(ac == a3) != 0 {
		goto aL
	}
aM:
	cR = m.G1
	if cR == 0 {
		goto aN
	}
	a4 = at
aO:
	cS = m.G1
	if cS == 0 {
		goto aP
	}
	P = a4
	Q = N
	R = O
g:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(ac == 1) != 0 {
		goto aQ
	}
aR:
	cX = m.G1
	if cX == 0 {
		goto aS
	}
	a7 = P
	a8 = Q
	a9 = R
aT:
	cY = m.G1
	if cY == 0 {
		goto aU
	}
	au = a7
aV:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(ac == 2) != 0 {
		goto aW
	}
aX:
	c3 = m.G1
	if c3 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dd = m.G1
	if dd == 1 {
		j = h
		k = i
		l = u
		n = v
		o = 2
		goto a
	}
	c = ba
	goto z
aB:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 20
	cx = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	cz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+16))
	g = cy
	J = cz
	K = cC
	aY = cA
	aZ = cB
	goto aC
h:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = ay
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(S))) = g
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aw
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 20
	ba = 0
	goto l
aD:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ac = cJ
	goto aE
aF:
	cL = m.G0
	a0 = cL - 16
	m.G0 = a0
	r = base.B2i32(g == 0)
	L = a0
	goto aG
aH:
	if r != 0 {
		P = J
		Q = K
		R = r
		goto g
	}
	if g&3 != 0 {
		P = J
		Q = K
		R = r
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if cN&31 != 12 {
		P = J
		Q = K
		R = r
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	a2 = a1 & -2
	ar = a2
	N = a1
	O = a2
	goto aI
aJ:
	ad = ar
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 27867056 {
		a4 = ad
		goto aO
	}
	as = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if as != 0 {
		ad = as
		goto aZ
	}
	at = as
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5088(m, O, 27867056)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		av = at
		aw = N
		ax = O
		ay = 0
		goto h
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	a5 = g + 20
	if N&1 == 0 {
		goto a0
	}
	ae = a5
a1:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(ae+28))))
	if cU&14336 != 6144 {
		a7 = ae
		a8 = N
		a9 = O
		goto aT
	}
	m.G0 = L + 16
	ba = ae
	goto l
a0:
	cT = *(*int32)(unsafe.Add(a, uint32(a5)))
	ae = cT
	goto a1
aQ:
	m.StepsLeft = b - 1
	Fn5089(m, g, 25267125)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cW = m.G1
	if cW == a6 {
		av = P
		aw = Q
		ax = R
		ay = a6
		goto h
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	cZ = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	c0 = Fn7591(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L))) = c0
	au = cZ
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5048(m, au, 25386486, L)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		av = au
		aw = a8
		ax = a9
		ay = 2
		goto h
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bi = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bi
	bb = base.I32_wrap_i64(bi)
	s = bb
	p = bb & 1
	goto B
C:
	if p != 0 {
		goto c
	}
	if s == 0 {
		goto c
	}
	if s&2 != 0 {
		goto c
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn5618(m, d, s)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		j = c
		k = i
		l = s
		n = p
		o = 3
		goto a
	}
	goto c
F:
	bc = 8
	bj = *(*int64)(unsafe.Add(a, uint32(i+bc)))
	bd = 16
	dH = *(*int64)(unsafe.Add(a, uint32(i+bd)))
	be = 24
	dI = *(*int64)(unsafe.Add(a, uint32(i+be)))
	*(*int64)(unsafe.Add(a, uint32(c+be))) = dI
	*(*int64)(unsafe.Add(a, uint32(c+bd))) = dH
	*(*int64)(unsafe.Add(a, uint32(c+bc))) = bj
	bf = base.I32_wrap_i64(bj)
	T = bf
	af = base.B2i32(bf == 0)
	goto G
H:
	if af != 0 {
		aB = af
		goto i
	}
	az = T & 3
	if az != 0 {
		aB = az
		goto i
	}
	aA = az
	goto I
J:
	m.StepsLeft = b - 1
	Fn5618(m, d, T)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		j = c
		k = T
		l = aA
		n = p
		o = 4
		goto a
	}
	goto K
L:
	bg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	U = bg
	ag = base.B2i32(bg == 0)
	goto M
N:
	if ag != 0 {
		aE = ag
		goto j
	}
	aC = U & 3
	if aC != 0 {
		aE = aC
		goto j
	}
	aD = aC
	goto O
P:
	m.StepsLeft = b - 1
	Fn5618(m, d, U)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		j = c
		k = U
		l = aD
		n = p
		o = 5
		goto a
	}
	goto Q
R:
	bh = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = bh
	ah = base.B2i32(bh == 0)
	goto S
T:
	if ah != 0 {
		goto d
	}
	if V&3 != 0 {
		goto d
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn5618(m, d, V)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = c
		k = V
		l = ah
		n = p
		o = 6
		goto a
	}
	goto d
W:
	aF = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aF == 0 {
		goto b
	}
	if aF&3 != 0 {
		goto b
	}
	aG = aF
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5618(m, d, aG)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		j = aG
		k = V
		l = ah
		n = p
		o = 7
		goto a
	}
	goto b
Z:
	m.StepsLeft = b
	return d
}
func Fn10763(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aM, aN, aO, aP, aQ, e, aR, aS, aT, aU, aV, aW, aX, f, z int32
	var ah, T, A, B, ai, aY, aZ, a0, a1, a2, a3, a4, i, a5, a6, aj int32
	var C, o, a7, p, a8, ak, al, a9, ba, U, bb, am, an, V, bc, bd int32
	var ao, be, D, bf, bg, ap, c, W, E, q, j, bh, bi, bj, X, bk int32
	var bl, F, bm, Y, Z, aq, ar, aa, k, bn, ab, bo, bp, bq, br, bs int32
	var as, bt, bu, at, au, bv, bw, bx, by, bz, bA, bB, av, bC, bD, aw int32
	var bE, G, H, bF, bG, ax, I, bH, ay, bI, bJ, az, ac, bK, bL, bM int32
	var bN, bO, bP, bQ, aA, bR, bS, bT, aB, bU, d, bV, bW, aC, bX, aD int32
	var l, J, bY, K, bZ, b0, L, r, s, b1, b2, b3, N, b4, aE, b5 int32
	var aF, aG, n, O, P, Q, aH, b6, aI, R, ad, ae, af, ag, b7, aJ int32
	var aK, b8, aL, S, b9, t, u, v, w, x, y, ca, cb, cc, cd, ce int32
	var cf, g, cg, ch, ci int32
	h = 0
	aM = m.G1
	if aM == 2 {
		goto h
	}
	f = l0
	z = l1
	ah = h
	T = h
	A = h
	B = h
	ai = h
i:
	aY = m.G1
	if aY == 2 {
		goto j
	}
	i = h
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	C = ah
	o = ai
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	p = C
o:
	a8 = m.G1
	ak = 0
	if base.B2i32(a8 == ak)|base.B2i32(i == ak) != 0 {
		goto p
	}
	U = T
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	V = U
s:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	D = f
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	ap = V
w:
	c = D
	W = p
	E = ap
	q = A
	j = B
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
	X = W
z:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	F = X
B:
	bm = m.G1
	if bm == 0 {
		goto C
	}
	aa = F
	k = E
D:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	d = q
F:
	bV = m.G1
	if bV == 0 {
		goto G
	}
	l = aa
	J = j
H:
	bY = m.G1
	if bY == 0 {
		goto I
	}
	L = k
	r = d
	s = J
J:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
	N = L
L:
	b4 = m.G1
	if b4 == 0 {
		goto M
	}
	aF = l
	aG = N
N:
	n = aF
	O = aG
	P = r
	Q = s
b:
	if n != 0 {
		goto O
	}
	aH = c + 16
P:
	b6 = m.G1
	if b6 != 0 {
		goto Q
	}
	aI = aH
R:
	R = n
	ad = O
	ae = P
	af = Q
	ag = aI
d:
	b7 = m.G1
	if b7 == 0 {
		goto S
	}
T:
	aK = R
U:
	b8 = m.G1
	if b8 != 0 {
		goto V
	}
	aL = 0
W:
	S = aL
c:
	b9 = m.G1
	if b9 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 28
	aQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aR
	z = aX
	ah = aS
	T = aT
	A = aU
	B = aV
	ai = aW
	goto i
a:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = y
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 28
	m.StepsLeft = b
	return 0
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	i = a4
	goto k
l:
	a6 = m.G0
	aj = a6 - 16
	m.G0 = aj
	C = base.B2i32(f == 0)
	o = aj
	goto m
n:
	if C != 0 {
		aK = C
		goto U
	}
	p = 0
	goto o
p:
	al = 0
	m.StepsLeft = b - 1
	a9 = Fn10756(m, f, z, al)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		t = f
		u = p
		v = T
		w = A
		x = B
		y = al
		goto a
	}
	U = a9
	goto q
r:
	am = 0
	an = base.B2i32(U == am)
	if an != am {
		V = an
		goto s
	}
	S = 6
	goto c
t:
	m.StepsLeft = b - 1
	bd = Fn10757(m, f)
	a = m.M
	b = m.StepsLeft
	ao = 1
	be = m.G1
	if be == ao {
		t = f
		u = p
		v = V
		w = A
		x = B
		y = ao
		goto a
	}
	D = bd
	goto u
v:
	bg = base.B2i32(D == 0)
	if D == 0 {
		S = p
		goto c
	}
	ap = bg
	goto w
y:
	m.StepsLeft = b - 1
	bi = Fn10756(m, c, z, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		t = c
		u = W
		v = E
		w = q
		x = j
		y = 2
		goto a
	}
	X = bi
	goto z
A:
	if X == 0 {
		bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		F = base.B2i32(bl&1 == 0)
		goto B
	}
	S = 6
	goto c
C:
	if F == 0 {
		goto Y
	}
	aq = F
	ar = E
Z:
	R = aq
	ad = ar
	ae = q
	af = j
	ag = c + 16
	goto d
aa:
	aa = Z
	k = Y
	goto D
Y:
	Y = c + 96
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		goto aa
	}
	aq = Z
	ar = Y
	goto Z
E:
	ab = 0
	bo = m.G1
	if bo == 2 {
		goto ab
	}
	at = ab
	au = ab
ac:
	bv = m.G1
	if bv == 2 {
		goto ad
	}
	av = ab
ae:
	bC = m.G1
	if bC == 0 {
		goto af
	}
	G = at
	H = au
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
	I = G
ai:
	bH = m.G1
	ay = 0
	if base.B2i32(bH == ay)|base.B2i32(av == ay) != 0 {
		goto aj
	}
	az = I
ak:
	ac = az
e:
	bK = m.G1
	if bK == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bU = m.G1
	if bU == 1 {
		t = c
		u = aa
		v = k
		w = q
		x = j
		y = 3
		goto a
	}
	d = aB
	goto F
ab:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(as)))
	bu = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = bt
	au = bu
	goto ac
am:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = I
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = H
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	aB = 0
	goto f
ad:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	av = bB
	goto ae
af:
	bD = m.G0
	aw = bD - 16
	m.G0 = aw
	bE = *(*int32)(unsafe.Add(a, _consts[86]))
	G = bE
	H = aw
	goto ag
ah:
	if G == 0 {
		goto an
	}
	bG = *(*int32)(unsafe.Add(a, _consts[87]))
	if bG == 0 {
		ac = G
		goto e
	}
	m.StepsLeft = b - 1
	ax = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ax
	I = ax
	goto ai
an:
	ac = 28490624
	goto e
aj:
	m.StepsLeft = b - 1
	bI = Fn11159(m, I)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto am
	}
	az = bI
	goto ak
al:
	m.G0 = H + 16
	aB = ac
	goto f
G:
	if d == 0 {
		goto g
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bW != 0 {
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if aC == 0 {
		R = aC
		ad = k
		ae = d
		af = j
		ag = c + 16
		goto d
	}
g:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aD = 0
	l = aD
	J = base.B2i32(bX&1 == aD)
	goto H
I:
	if J != 0 {
		n = l
		O = k
		P = d
		Q = J
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	bZ = base.B2i32(K == 0)
	if K == 0 {
		n = l
		O = K
		P = d
		Q = bZ
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	L = K
	r = b0
	s = o + 12
	goto J
K:
	m.StepsLeft = b - 1
	b2 = Fn9395(m, L, r, s)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		t = c
		u = l
		v = L
		w = r
		x = s
		y = 4
		goto a
	}
	N = b2
	goto L
M:
	aE = base.B2i32(N == 0)
	if N == 0 {
		n = l
		O = aE
		P = r
		Q = s
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aF = b5
	aG = aE
	goto N
O:
	aH = n
	goto P
Q:
	aI = c
	goto R
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if aJ != 0 {
		c = aJ
		W = R
		E = ad
		q = ae
		j = af
		goto x
	}
	goto T
V:
	aL = aK
	goto W
X:
	m.G0 = o + 16
	m.StepsLeft = b
	return S
}
func Fn11161(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aA, aB, aC, aD, aE, t, aF, aG, aH, aI, f, W, X, Y, aJ int32
	var aK, aL, aM, aN, aO, aP, g, aQ, aR, Z, aa, ab, aS, aT, ac, u int32
	var v, j, aU, ad, r, ae, D, h, aV, af, aW, aX, E, aY, ag, ah int32
	var e, aZ, ai, s, w, a0, aj, F, a1, ak, G, al, am, a2, x, H int32
	var a3, an, a4, a5, I, a6, d, J, ao, c, a7, a8, ap, aq, K, a9 int32
	var ba, ar, bb, y, bc, as, L, bd, be, bf, N, bg, O, P, bh, bi int32
	var bj, Q, bk, at, z, au, av, aw, k, i, bl, bm, bn, R, bo, S int32
	var T, U, bp, A, bq, ax, B, V, ay, br, bs, bt, az, bu, l, n int32
	var o, p, bv, bw, bx, by, bz, bA, C, bB, bC, bD int32
	q = 0
	aA = m.G1
	if aA == 2 {
		goto f
	}
	f = l0
	W = q
	X = q
	Y = q
g:
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	g = q
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	u = W
	v = X
	j = Y
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	ad = v
m:
	r = f
	ae = q
	D = u
	h = ad
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = m.G1
	if aV == 0 {
		goto o
	}
	E = ae
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	ah = E
	e = D
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	x = r
	H = e
t:
	a3 = m.G1
	an = 0
	if base.B2i32(a3 == an)|base.B2i32(g == an) != 0 {
		goto u
	}
	I = x
v:
	a6 = m.G1
	if a6 == 0 {
		goto w
	}
	d = I
	J = H
d:
	ao = J
	c = h
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	K = ao
z:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	y = K
B:
	bc = m.G1
	if bc == 0 {
		goto C
	}
	L = y
D:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	N = L
F:
	bg = m.G1
	if bg == 0 {
		goto G
	}
	P = N
H:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	Q = P
J:
	bk = m.G1
	if bk == 0 {
		goto K
	}
	av = Q
	aw = c
L:
	k = av
	i = aw
b:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
	R = d
N:
	bo = m.G1
	if bo == 0 {
		goto O
	}
	S = R
	T = k
	U = i
P:
	bp = m.G1
	if bp == 0 {
		goto Q
	}
	ax = U
R:
	B = S
	V = T
	ay = ax
S:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
	az = B
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = aF
	W = aG
	X = aH
	Y = aI
	goto g
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = p
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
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
	g = aP
	goto i
j:
	if f != 0 {
		goto W
	}
X:
	Z = *(*int32)(unsafe.Add(a, _consts[86]))
	if Z != 0 {
		goto Y
	}
	aa = 28490624
Z:
	m.StepsLeft = b
	return aa
aa:
	ab = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ac = aS + aT<<2
	u = ab
	v = base.B2i32(uint32(ac) <= uint32(ab))
	j = ac
	goto k
W:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if aR&1 != 0 {
		goto aa
	}
	goto X
Y:
	aa = Z
	goto Z
l:
	if v != 0 {
		B = f
		V = u
		ay = v
		goto S
	}
	ad = u
	goto m
o:
	af = 16
	aW = *(*int32)(unsafe.Add(a, uint32(h+af)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	E = base.B2i32(aX&af == 0)
	goto p
q:
	if E != 0 {
		S = r
		T = D
		U = h
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ah = base.B2i32(ag&-3 == 0)
	e = ag
	goto r
s:
	if ah != 0 {
		d = r
		J = e
		goto d
	}
	if e == 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	s = e + 4
c:
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if w == 0 {
		goto ab
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if a0&8220 != 0 {
		goto ac
	}
	ak = w
ad:
	G = ak
ae:
	al = *(*int32)(unsafe.Add(a, _consts[146]))
	am = base.B2i32(G != al)
	if G != al {
		d = r
		J = am
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	x = a2
	H = am
	goto t
e:
	switch e {
	case 0:
		s = 28506500
		goto c
	default:
	case 2:
		goto af
	case 6:
		goto ag
	}
	if e&1 != 0 {
		goto ah
	}
	ai = 28507996
ai:
	s = ai
	goto c
ag:
	s = 28506496
	goto c
af:
	s = 28506492
	goto c
ah:
	ai = 28506428
	goto ai
ab:
	G = 0
	goto ae
ac:
	aj = w
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(aj+20)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if a1&8220 != 0 {
		aj = F
		goto aj
	}
	ak = F
	goto ad
u:
	m.StepsLeft = b - 1
	a4 = Fn4320(m, x)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		l = x
		n = H
		o = h
		p = 0
		goto a
	}
	I = a4
	goto v
w:
	m.StepsLeft = b
	return I
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(a8)))
	aq = base.B2i32(ap&2147418113 != 1431633921)
	if ap&2147418113 != 1431633921 {
		k = aq
		i = c
		goto b
	}
	K = aq
	goto z
A:
	m.StepsLeft = b - 1
	ba = Fn11160(m, d, c)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bb = m.G1
	if bb == ar {
		l = d
		n = K
		o = c
		p = ar
		goto a
	}
	y = ba
	goto B
C:
	as = base.B2i32(y == 0)
	if y == 0 {
		k = as
		i = c
		goto b
	}
	L = as
	goto D
E:
	m.StepsLeft = b - 1
	be = Fn11160(m, d, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		l = d
		n = L
		o = c
		p = 2
		goto a
	}
	N = be
	goto F
G:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+72))))
	if O != 0 {
		k = O
		i = c
		goto b
	}
	P = O
	goto H
I:
	m.StepsLeft = b - 1
	bi = Fn11160(m, d, c)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = d
		n = P
		o = c
		p = 3
		goto a
	}
	Q = bi
	goto J
K:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(Q+73))))
	if at != 0 {
		k = at
		i = c
		goto b
	}
	z = c + 28
	au = base.B2i32(uint32(z) < uint32(j))
	if uint32(z) < uint32(j) {
		ao = au
		c = z
		goto x
	}
	av = au
	aw = z
	goto L
M:
	m.StepsLeft = b - 1
	bm = Fn11160(m, d, i)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		l = d
		n = k
		o = i
		p = 4
		goto a
	}
	R = bm
	goto N
O:
	m.StepsLeft = b
	return R
Q:
	A = U + 28
	bq = base.B2i32(uint32(A) < uint32(j))
	if uint32(A) < uint32(j) {
		r = S
		ae = bq
		D = T
		h = A
		goto n
	}
	ax = A
	goto R
T:
	m.StepsLeft = b - 1
	bs = Fn11160(m, B, V)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		l = B
		n = V
		o = ay
		p = 5
		goto a
	}
	az = bs
	goto U
V:
	m.StepsLeft = b
	return az
}
func Fn11648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aH, aI, aJ, aK, aL, f, aM, aN, aO, aP, aQ, aR, aS, e, i int32
	var G, H, k, j, W, aT, aU, aV, aW, aX, aY, aZ, l, a0, a1, X int32
	var c, Y, a2, Z, aa, x, y, I, ab, a3, J, a4, ac, ad, ae, af int32
	var z, A, K, ag, a5, L, a6, ah, ai, B, C, a7, aj, a8, a9, ak int32
	var g, D, ba, bb, n, al, am, E, N, O, bc, bd, an, be, ao, P int32
	var d, bf, bg, bh, bi, bj, bk, bl, bm, bn, ap, bo, aq, ar, bp, bq int32
	var br, as, bs, bt, bu, bv, bw, bx, by, bz, bA, Q, R, S, bB, at int32
	var bC, bD, bE, bF, bG, bH, bI, au, bJ, bK, bL, bM, bN, bO, bP, av int32
	var bQ, bR, o, T, bS, aw, bT, bU, bV, bW, bX, bY, bZ, b0, ax, b1 int32
	var b2, b3, b4, b5, b6, b7, ay, az, aA, b8, aB, b9, ca, cb, cc, cd int32
	var ce, cf, aC, cg, ch, ci, cj, ck, cl, cm, aD, cn, co, p, U, cp int32
	var aE, cq, cr, cs, ct, cu, cv, cw, cx, aF, cy, cz, cA, cB, cC, cD int32
	var cE, q, r, s, t, cF, cG, cH, cI, cJ, cK, h, cL, cM, cN int32
	var cO, u, cP, v, V, aG, w int64
	_, _ = bT, cq
	F = 0
	aH = m.G1
	if aH == 2 {
		goto d
	}
	e = l0
	i = l1
	G = l2
	H = l3
	k = l4
	j = l5
	W = F
	u = 0
e:
	aT = m.G1
	if aT == 2 {
		goto f
	}
	l = F
g:
	a0 = m.G1
	if a0 == 0 {
		goto h
	}
	c = W
	Y = F
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	B = k
	C = j
k:
	a7 = m.G1
	aj = 0
	if base.B2i32(a7 == aj)|base.B2i32(l == aj) != 0 {
		goto l
	}
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	g = B
	D = C
	v = u
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	O = D
q:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	ao = e
s:
	P = O
	d = ao
t:
	bf = m.G1
	if bf == 0 {
		goto u
	}
v:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	bA = m.G1
	if bA == 0 {
		goto y
	}
	Q = d
	R = g
	S = P
	V = v
z:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 3) != 0 {
		goto A
	}
B:
	b7 = m.G1
	if b7 == 0 {
		goto C
	}
	ay = Q
	az = R
	aA = S
	aG = V
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(l == 4) != 0 {
		goto E
	}
F:
	cE = m.G1
	if cE == 0 {
		goto G
	}
	m.StepsLeft = b
	return
d:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 36
	aL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cO = *(*int64)(unsafe.Add(a, uint32(f)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = aM
	i = aS
	G = aN
	H = aO
	k = aP
	j = aQ
	W = aR
	u = cO
	goto e
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = t
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = w
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 36
	m.StepsLeft = b
	return
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	l = aZ
	goto g
h:
	a1 = m.G0
	X = a1 + -64
	m.G0 = X
	c = X
	Y = base.B2i32(331 <= uint32(k))
	goto i
j:
	if Y != 0 {
		Q = e
		R = k
		S = j
		V = u
		goto z
	}
	if k != 314 {
		ay = e
		az = k
		aA = j
		aG = u
		goto D
	}
	Z = c + 53
	aa = j >> 31
	x = j ^ aa - aa
	y = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 10
	ab = base.I32_div_u_s(x, I)
	a3 = x - ab*I | 48
	*(*uint8)(unsafe.Add(a, uint32(Z-y&255+I))) = uint8(a3)
	J = y + 1
	if 9 < uint32(x) {
		x = ab
		y = J
		goto H
	}
	if j < 0 {
		goto I
	}
	ac = J
J:
	ad = ac & 255
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c - ad - -64
	ae = c + 42
	af = l6 >> 31
	z = l6 ^ af - af
	A = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 10
	ag = base.I32_div_u_s(z, K)
	a5 = z - ag*K | 48
	*(*uint8)(unsafe.Add(a, uint32(ae-A&255+K))) = uint8(a5)
	L = A + 1
	if 9 < uint32(z) {
		z = ag
		A = L
		goto K
	}
	if l6 < 0 {
		goto L
	}
	ah = L
M:
	ai = ah & 255
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c - ai + 53
	B = c + 8
	C = c + 16
	goto k
I:
	a4 = 45
	*(*uint8)(unsafe.Add(a, uint32(Z-J&255+10))) = uint8(a4)
	ac = y + 2
	goto J
L:
	a6 = 45
	*(*uint8)(unsafe.Add(a, uint32(ae-L&255+10))) = uint8(a6)
	ah = A + 2
	goto M
l:
	m.StepsLeft = b - 1
	Fn11645(m, B, e, 27877352, C, 2)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		q = e
		r = B
		s = C
		w = u
		t = 0
		goto a
	}
	goto m
n:
	cP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	g = ak
	D = base.B2i32(ak == 0)
	v = cP
	goto o
p:
	if D != 0 {
		N = D
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g+4)))
	n = *(*int32)(unsafe.Add(a, uint32(g+8)))
	al = bb - n
	am = g + n
	E = (-12 - am) & 3
	if uint32(al) < uint32(E) {
		N = n
		goto b
	}
	if uint32(al-E) < 24 {
		N = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = n + E + 24
	P = n
	d = E + (am + 12)
	goto t
b:
	O = N
	goto q
r:
	m.StepsLeft = b - 1
	bd = Fn11577(m, e, 24, 4)
	a = m.M
	b = m.StepsLeft
	an = 1
	be = m.G1
	if be == an {
		q = e
		r = g
		s = O
		w = v
		t = an
		goto a
	}
	ao = bd
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 314
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto v
w:
	bh = m.G1
	if bh == 2 {
		goto N
	}
	ap = 0
O:
	bo = m.G1
	if bo == 0 {
		goto P
	}
Q:
	br = m.G1
	as = 0
	if base.B2i32(br == as)|base.B2i32(ap == as) != 0 {
		goto R
	}
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
c:
	bz = m.G1
	if bz == 1 {
		q = d
		r = g
		s = P
		w = v
		t = 2
		goto a
	}
	goto x
U:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	goto c
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ap = bn
	goto O
P:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if aq == -1 {
		goto Q
	}
	ar = i + 4
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bp == 0 {
		goto V
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = d
W:
	*(*int32)(unsafe.Add(a, uint32(i))) = aq + 1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = d
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(ar))) = d
	goto W
R:
	m.StepsLeft = b - 1
	Fn11677(m)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto U
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = c - -64
	m.StepsLeft = b
	return
A:
	at = 0
	bC = m.G1
	if bC == 2 {
		goto X
	}
	au = at
Y:
	bJ = m.G1
	if bJ == 2 {
		goto Z
	}
	av = at
aa:
	bQ = m.G1
	if bQ == 0 {
		goto ab
	}
	T = au
ac:
	bS = m.G1
	aw = 0
	if base.B2i32(bS == aw)|base.B2i32(av == aw) != 0 {
		goto ad
	}
ae:
	bV = m.G1
	if bV == 0 {
		goto af
	}
ag:
	b6 = m.G1
	if b6 == 1 {
		q = Q
		r = R
		s = S
		w = V
		t = 3
		goto a
	}
	goto B
X:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	au = bI
	goto Y
ah:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + ax
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = T
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + ax
	goto ag
Z:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	av = bP
	goto aa
ab:
	bR = m.G0
	o = bR - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25229245
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25299022
	*(*int32)(unsafe.Add(a, uint32(o))) = 25340031
	T = o
	goto ac
ad:
	m.StepsLeft = b - 1
	bT = Fn12643(m, 28475344, 25402235, T)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto ah
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aB = 0
	b9 = m.G1
	if b9 == 2 {
		goto ai
	}
	aC = aB
aj:
	cg = m.G1
	if cg == 2 {
		goto ak
	}
	aD = aB
al:
	cn = m.G1
	if cn == 0 {
		goto am
	}
	U = aC
an:
	cp = m.G1
	aE = 0
	if base.B2i32(cp == aE)|base.B2i32(aD == aE) != 0 {
		goto ao
	}
ap:
	cs = m.G1
	if cs == 0 {
		goto aq
	}
ar:
	cD = m.G1
	if cD == 1 {
		q = ay
		r = az
		s = aA
		w = aG
		t = 4
		goto a
	}
	goto F
ai:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aC = cf
	goto aj
as:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aF
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = U
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + aF
	goto ar
ak:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aD = cm
	goto al
am:
	co = m.G0
	p = co - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 25229245
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25299022
	*(*int32)(unsafe.Add(a, uint32(p))) = 25263823
	U = p
	goto an
ao:
	m.StepsLeft = b - 1
	cq = Fn12643(m, 28475344, 25402235, U)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto as
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aA, aB, aC, aD, aE, f, aF, aG, aH, aI, aJ, aK, aL, e, i int32
	var E, F, j, o, U, aM, aN, aO, aP, aQ, aR, aS, k, aT, aU, V int32
	var c, W, aV, X, Y, w, x, G, Z, aW, H, aX, aa, ab, y, z int32
	var aY, ac, aZ, a0, ad, g, A, a1, a2, I, p, ae, B, J, K, a3 int32
	var a4, af, a5, ag, L, d, a6, a7, a8, a9, ba, bb, bc, bd, be, ah int32
	var bf, ai, aj, bg, bh, bi, ak, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var N, O, P, bs, al, bt, bu, bv, bw, bx, by, bz, am, bA, bB, bC int32
	var bD, bE, bF, bG, an, bH, bI, l, Q, bJ, ao, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, ap, bS, bT, bU, bV, bW, bX, bY, aq, ar, as, bZ, at int32
	var b0, b1, b2, b3, b4, b5, b6, au, b7, b8, b9, ca, cb, cc, cd, av int32
	var ce, cf, n, R, cg, aw, ch, ci, cj, ck, cl, cm, cn, co, ax, cp int32
	var cq, cr, cs, ct, cu, cv, q, r, s, t, cw, cx, cy, cz, cA, cB int32
	var h, cC, cD, cE int32
	var cF, C, cG, ay, S, cH, u, T, az, v int64
	_, _ = bK, ch
	D = 0
	aA = m.G1
	if aA == 2 {
		goto d
	}
	e = l0
	i = l1
	E = l2
	F = l3
	j = l4
	o = l5
	U = D
	C = 0
e:
	aM = m.G1
	if aM == 2 {
		goto f
	}
	k = D
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	c = U
	W = D
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	y = j
	z = o
	S = C
k:
	aY = m.G1
	ac = 0
	if base.B2i32(aY == ac)|base.B2i32(k == ac) != 0 {
		goto l
	}
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	g = y
	A = z
	u = S
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	K = A
q:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	ag = e
s:
	L = K
	d = ag
t:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	br = m.G1
	if br == 0 {
		goto y
	}
	N = d
	O = g
	P = L
	T = u
z:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	aq = N
	ar = O
	as = P
	az = T
D:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
F:
	cv = m.G1
	if cv == 0 {
		goto G
	}
	m.StepsLeft = b
	return
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 36
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cF = *(*int64)(unsafe.Add(a, uint32(f)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = aF
	i = aL
	E = aG
	F = aH
	j = aI
	o = aJ
	U = aK
	C = cF
	goto e
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = t
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = v
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 36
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
	k = aS
	goto g
h:
	aU = m.G0
	V = aU + -64
	m.G0 = V
	c = V
	W = base.B2i32(331 <= uint32(j))
	goto i
j:
	if W != 0 {
		N = e
		O = j
		P = o
		T = C
		goto z
	}
	if j != 317 {
		aq = e
		ar = j
		as = o
		az = C
		goto D
	}
	cG = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cG
	ay = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ay
	X = c + 53
	Y = l7 >> 31
	w = l7 ^ Y - Y
	x = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 10
	Z = base.I32_div_u_s(w, G)
	aW = w - Z*G | 48
	*(*uint8)(unsafe.Add(a, uint32(X-x&255+G))) = uint8(aW)
	H = x + 1
	if 9 < uint32(w) {
		w = Z
		x = H
		goto H
	}
	if l7 < 0 {
		goto I
	}
	aa = H
J:
	ab = aa & 255
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c - ab - -64
	y = c + 8
	z = c + 16
	S = ay
	goto k
I:
	aX = 45
	*(*uint8)(unsafe.Add(a, uint32(X-H&255+10))) = uint8(aX)
	aa = x + 2
	goto J
l:
	m.StepsLeft = b - 1
	Fn11645(m, y, e, 27877388, z, 3)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		q = e
		r = y
		s = z
		v = S
		t = 0
		goto a
	}
	goto m
n:
	cH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	g = ad
	A = base.B2i32(ad == 0)
	u = cH
	goto o
p:
	if A != 0 {
		J = A
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	I = *(*int32)(unsafe.Add(a, uint32(g+8)))
	p = a2 - I
	ae = g + I
	B = (-12 - ae) & 3
	if uint32(p) < uint32(B) {
		J = p
		goto b
	}
	if uint32(p-B) < 24 {
		J = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = I + B + 24
	L = p
	d = B + (ae + 12)
	goto t
b:
	K = J
	goto q
r:
	m.StepsLeft = b - 1
	a4 = Fn11577(m, e, 24, 4)
	a = m.M
	b = m.StepsLeft
	af = 1
	a5 = m.G1
	if a5 == af {
		q = e
		r = g
		s = K
		v = u
		t = af
		goto a
	}
	ag = a4
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 317
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto v
w:
	a8 = m.G1
	if a8 == 2 {
		goto K
	}
	ah = 0
L:
	bf = m.G1
	if bf == 0 {
		goto M
	}
N:
	bi = m.G1
	ak = 0
	if base.B2i32(bi == ak)|base.B2i32(ah == ak) != 0 {
		goto O
	}
P:
	bk = m.G1
	if bk == 0 {
		goto Q
	}
c:
	bq = m.G1
	if bq == 1 {
		q = d
		r = g
		s = L
		v = u
		t = 2
		goto a
	}
	goto x
R:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	goto c
K:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ah = be
	goto L
M:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai == -1 {
		goto N
	}
	aj = i + 4
	bg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bg == 0 {
		goto S
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = d
T:
	*(*int32)(unsafe.Add(a, uint32(i))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = d
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(aj))) = d
	goto T
O:
	m.StepsLeft = b - 1
	Fn11677(m)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto R
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = c - -64
	m.StepsLeft = b
	return
A:
	al = 0
	bt = m.G1
	if bt == 2 {
		goto U
	}
	am = al
V:
	bA = m.G1
	if bA == 2 {
		goto W
	}
	an = al
X:
	bH = m.G1
	if bH == 0 {
		goto Y
	}
	Q = am
Z:
	bJ = m.G1
	ao = 0
	if base.B2i32(bJ == ao)|base.B2i32(an == ao) != 0 {
		goto aa
	}
ab:
	bM = m.G1
	if bM == 0 {
		goto ac
	}
ad:
	bX = m.G1
	if bX == 1 {
		q = N
		r = O
		s = P
		v = T
		t = 3
		goto a
	}
	goto B
U:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	am = bz
	goto V
ae:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + ap
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = Q
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + ap
	goto ad
W:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	an = bG
	goto X
Y:
	bI = m.G0
	l = bI - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 25229245
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 25299022
	*(*int32)(unsafe.Add(a, uint32(l))) = 25340031
	Q = l
	goto Z
aa:
	m.StepsLeft = b - 1
	bK = Fn12643(m, 28475344, 25402235, Q)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto ae
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	at = 0
	b0 = m.G1
	if b0 == 2 {
		goto af
	}
	au = at
ag:
	b7 = m.G1
	if b7 == 2 {
		goto ah
	}
	av = at
ai:
	ce = m.G1
	if ce == 0 {
		goto aj
	}
	R = au
ak:
	cg = m.G1
	aw = 0
	if base.B2i32(cg == aw)|base.B2i32(av == aw) != 0 {
		goto al
	}
am:
	cj = m.G1
	if cj == 0 {
		goto an
	}
ao:
	cu = m.G1
	if cu == 1 {
		q = aq
		r = ar
		s = as
		v = az
		t = 4
		goto a
	}
	goto F
af:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	au = b6
	goto ag
ap:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + ax
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = R
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + ax
	goto ao
ah:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	av = cd
	goto ai
aj:
	cf = m.G0
	n = cf - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25229245
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25299022
	*(*int32)(unsafe.Add(a, uint32(n))) = 25263823
	R = n
	goto ak
al:
	m.StepsLeft = b - 1
	ch = Fn12643(m, 28475344, 25402235, R)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto ap
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aE, aF, aG, aH, aI, c, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, g, p, v, P, Q, R, S, T, U, V, W, X, aV int32
	var aW, aX, aY, aZ, a0, a1, Y, a2, w, Z, x, q, aa, ab, a3, a4 int32
	var a5, a6, ac, ad, ae, af, ag, k, ah, ai, y, z, A, B, aj, ak int32
	var al, l, r, a7, am, i, an, C, D, ao, ap, E, F, G, s, t int32
	var a8, aq, a9, H, I, ba, bb, bc, ar, as, at, j, u, f, au, bd int32
	var be, h, bf, av, bg, bh, bi, bj, bk, bl, bm, aw, bn, ax, ay, bo int32
	var bp, az, bq, br, aA, bs, bt, aB, aC, bu, bv, bw, J, bx, aD, by int32
	var bz, bA, bB, bC, bD, bE, n, bF, o, bG, bH, K, L, N, bI, O int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, d, bR, bS, bT int32
	e = 0
	aE = m.G1
	if aE == 2 {
		goto e
	}
	g = l0
	p = l1
	v = l2
	P = e
	Q = e
	R = e
	S = e
	T = e
	U = e
	V = e
	W = e
	X = e
f:
	aV = m.G1
	if aV == 2 {
		goto g
	}
	Y = e
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	af = P
	ag = Q
	k = R
	ah = S
	ai = T
	y = U
	z = V
	A = W
	B = X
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
	G = aj
	s = ak
	t = al
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	as = G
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
	if base.B2i32(bf == av)|base.B2i32(Y == av) != 0 {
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
	K = o
	L = j
	N = u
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
	P = aL
	Q = aM
	R = aN
	S = aO
	T = aP
	U = aQ
	V = aR
	W = aS
	X = aT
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
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B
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
	Y = a1
	goto h
i:
	w = 0
	Z = g + 380
	x = *(*int32)(unsafe.Add(a, uint32(Z)))
	q = x - 1
	if q != 0 {
		goto B
	}
	ad = x
	ae = w
C:
	af = ad
	ag = q
	k = ae
	ah = w
	ai = w
	y = Z
	z = g + 388
	A = g + 172
	B = g + 176
	goto j
B:
	aa = 2
	ab = x - aa
	a3 = *(*int32)(unsafe.Add(a, uint32(g+176)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g+388)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+q<<(uint(aa)%32))))
	a6 = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if a3 == a5+a6 {
		goto D
	}
	ac = q
E:
	ad = ab
	ae = ac
	goto C
D:
	ac = ab
	goto E
l:
	am = 4
	i = *(*int32)(unsafe.Add(a, uint32(v+r<<(uint(am)%32)+am)))
	an = i - 2
	if uint32(an) <= uint32(i) {
		goto F
	}
	C = 0
G:
	if uint32(l) < uint32(C) {
		goto H
	}
	D = l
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
	E = k
M:
	if uint32(i) < uint32(E) {
		goto N
	}
	F = i
O:
	G = F
	s = D
	t = base.B2i32(uint32(F) < uint32(D))
	goto m
F:
	C = an
	goto G
H:
	D = C
	goto I
J:
	ap = i + ao
	goto K
L:
	E = ap
	goto M
N:
	F = E
	goto O
n:
	if t != 0 {
		K = s
		L = t
		N = l
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aq+s<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	I = G + 1
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if I == ba {
		goto P
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aq+I<<2)))
	ar = H + bc
Q:
	as = a9 + H
	at = H
	j = ar
	u = I
	goto o
P:
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	ar = bb
	goto Q
q:
	be = base.B2i32(uint32(j) <= uint32(f))
	if uint32(j) <= uint32(f) {
		K = be
		L = j
		N = u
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
		J = ay
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[147]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[148]))))
	if az == 0 {
		goto Y
	}
	if h == 1 {
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[147]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(br+az<<4)+uint32(_consts[148]))))
	if aA == 0 {
		goto Z
	}
	if h == 2 {
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[147]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bt+aA<<4)+uint32(_consts[148]))))
	if aB == 0 {
		goto aa
	}
	if h == 3 {
		goto b
	}
	aC = 4
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[147]))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+aB<<(uint(aC)%32))+uint32(_consts[148]))))
	if bw == 0 {
		J = aC
		goto d
	}
b:
	J = 0
d:
	n = J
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
	Fn12553(m, 25342232, 25298967, 365, 25246120)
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
	O = r + 1
	bJ = base.B2i32(O != p)
	if O != p {
		aj = bJ
		ak = K
		al = L
		l = N
		r = O
		goto k
	}
	goto y
z:
	m.StepsLeft = b
	return 1
}
func Fn12030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bN = Fn11577(m, y, 48, 4)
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
	b2 = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[149])))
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
	Fn11917(m, C, F, D, G, E)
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
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 25259061
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 25298886
	*(*int32)(unsafe.Add(a, uint32(t))) = 25316912
	al = t
	goto S
T:
	m.StepsLeft = c - 1
	cr = Fn12643(m, 28475344, 25402235, al)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto X
	}
	goto U
V:
	m.StepsLeft = c - 1
	Fn12496(m)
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
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 25259061
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 25298886
	*(*int32)(unsafe.Add(a, uint32(u))) = 25373338
	au = u
	goto ad
ae:
	m.StepsLeft = c - 1
	cY = Fn12643(m, 28475344, 25402235, au)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto ai
	}
	goto af
ag:
	m.StepsLeft = c - 1
	Fn12496(m)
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
func Fn12243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aN, aO, aP, aQ, aR, c, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var i, e, j, ag, o, t, u, A, p, a1, a2, a3, a4, a5, a6, a7 int32
	var v, a8, q, a9, f, ba, ah, bb, bc, g, bd, ai, w, k, be, B int32
	var C, x, bf, D, aj, bg, ak, E, al, bh, F, am, an, G, H, bi int32
	var ao, y, I, r, ap, bj, bk, l, bl, aq, bm, bn, J, ar, bo, as int32
	var K, at, bp, z, L, N, bq, au, av, O, P, Q, R, S, br, aw int32
	var ax, ay, az, aA, aB, aC, bs, aD, bt, bu, bv, bw, bx, by, bz, aE int32
	var bA, bB, bC, bD, bE, bF, bG, aF, bH, bI, T, bJ, aG, aH, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, aI, bS, bT, bU, bV, bW, bX, bY, U, V int32
	var W, X, Y, Z, aa, ab, bZ, b0, b1, b2, b3, b4, d, b5, b6, b7 int32
	var b8, n, aJ, aK, aL, ac, ad, b9, s, ae, aM, af int64
	_ = bK
	h = 0
	aN = m.G1
	if aN == 2 {
		goto c
	}
	i = l0
	e = l1
	j = l2
	ag = h
	o = h
	t = h
	u = h
	A = h
	n = 0
	p = h
d:
	a1 = m.G1
	if a1 == 2 {
		goto e
	}
	v = h
f:
	a8 = m.G1
	if a8 != 0 {
		goto g
	}
	q = base.B2i32(268435456 <= uint32(j))
h:
	a9 = m.G1
	if a9 == 0 {
		goto i
	}
	f = A
j:
	ba = m.G1
	ah = 0
	if base.B2i32(ba == ah)|base.B2i32(v == ah) != 0 {
		goto k
	}
	g = u
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	w = q
	k = t
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	ao = o
	y = p
p:
	I = w
	r = ao
	ap = k
	ad = n
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto r
	}
	l = ap
s:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
	s = ad
u:
	bn = m.G1
	if bn == 0 {
		goto v
	}
	au = I
	av = r
w:
	O = i
	P = au
	Q = av
	R = l
	ae = s
	S = y
b:
	br = m.G1
	if br == 0 {
		goto x
	}
	aw = O
	ax = P
	ay = Q
	az = R
	aA = g
	aB = f
	aM = ae
	aC = S
y:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(v == 2) != 0 {
		goto z
	}
A:
	bY = m.G1
	if bY == 0 {
		goto B
	}
	m.StepsLeft = b
	return
c:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 44
	aR = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = aS
	e = a0
	j = aT
	ag = aU
	o = aV
	t = aW
	u = aY
	A = aX
	n = b8
	p = aZ
	goto d
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ab
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aa
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 44
	m.StepsLeft = b
	return
e:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	v = a7
	goto f
g:
	q = ag
	goto h
i:
	if q != 0 {
		aw = i
		ax = q
		ay = o
		az = t
		aA = u
		aB = A
		aM = n
		aC = p
		goto y
	}
	f = j - 1
	goto j
k:
	m.StepsLeft = b - 1
	bb = Fn5626(m, j, 16)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		U = i
		V = q
		W = o
		X = t
		Y = u
		Z = f
		af = n
		aa = p
		ab = 0
		goto a
	}
	g = bb
	goto l
m:
	ai = *(*int32)(unsafe.Add(a, uint32(e+24)))
	w = base.B2i32(ai == 0)
	k = ai
	goto n
o:
	if w == 0 {
		goto C
	}
	H = e + 20
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if bi == 0 {
		O = i
		P = w
		Q = o
		R = k
		ae = n
		S = H
		goto b
	}
	ao = 0
	y = H
	goto p
C:
	B = *(*int32)(unsafe.Add(a, uint32(e+16)))
	C = 0
	aJ = n
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = C<<4 + B
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if bf != 0 {
		goto E
	}
	an = x
	ac = aJ
F:
	G = C + 1
	if k != G {
		C = G
		aJ = ac
		goto D
	}
	m.StepsLeft = b - 1
	Fn5812(m, B, k<<4)
	a = m.M
	b = m.StepsLeft
	O = B
	P = an
	Q = G
	R = k
	ae = ac
	S = p
	goto b
E:
	aK = *(*int64)(unsafe.Add(a, uint32(x)))
	aL = *(*int64)(unsafe.Add(a, uint32(x)+8))
	D = f & base.I32_wrap_i64(aL)
	aj = g + D<<4
	bg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bg != 0 {
		goto G
	}
	F = aj
	am = D
H:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(F))) = aK
	an = am
	ac = aK
	goto F
G:
	ak = D
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = f & (ak + 1)
	al = g + E<<4
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if bh != 0 {
		ak = E
		goto I
	}
	F = al
	am = E
	goto H
r:
	bk = *(*int32)(unsafe.Add(a, uint32(r<<2+e)))
	l = bk
	goto s
t:
	m.StepsLeft = b - 1
	b9 = Fn12244(m, i, l)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bm = m.G1
	if bm == aq {
		U = i
		V = I
		W = r
		X = l
		Y = g
		Z = f
		af = ad
		aa = y
		ab = aq
		goto a
	}
	s = b9
	goto u
v:
	J = f & base.I32_wrap_i64(s)
	ar = g + J<<4
	bo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bo != 0 {
		goto J
	}
	z = ar
	L = J
K:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	N = r + 1
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(N) < uint32(bq) {
		I = L
		r = N
		ap = l
		ad = s
		goto q
	}
	au = L
	av = N
	goto w
J:
	as = J
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = f & (as + 1)
	at = g + K<<4
	bp = *(*int32)(unsafe.Add(a, uint32(at)))
	if bp != 0 {
		as = K
		goto L
	}
	z = at
	L = K
	goto K
x:
	*(*int32)(unsafe.Add(a, uint32(e+24))) = j
	*(*int32)(unsafe.Add(a, uint32(e+16))) = g
	m.StepsLeft = b
	return
z:
	aD = 0
	bt = m.G1
	if bt == 2 {
		goto M
	}
	aE = aD
N:
	bA = m.G1
	if bA == 2 {
		goto O
	}
	aF = aD
P:
	bH = m.G1
	if bH == 0 {
		goto Q
	}
	T = aE
R:
	bJ = m.G1
	aG = 0
	if base.B2i32(bJ == aG)|base.B2i32(aF == aG) != 0 {
		goto S
	}
T:
	bM = m.G1
	if bM == 0 {
		goto U
	}
V:
	bX = m.G1
	if bX == 1 {
		U = aw
		V = ax
		W = ay
		X = az
		Y = aA
		Z = aB
		af = aM
		aa = aC
		ab = 2
		goto a
	}
	goto A
M:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	aE = bz
	goto N
W:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aI = 4
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + aI
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = T
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + aI
	goto V
O:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aF = bG
	goto P
Q:
	bI = *(*int32)(unsafe.Add(a, _consts[150]))
	T = bI
	goto R
S:
	aH = 1
	m.StepsLeft = b - 1
	bK = Fn12649(m, 25393356, 33, aH, T)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == aH {
		goto W
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, X, Y, Z, aa, ab, f, ac, ad, ae, af, ag, j, x, e, E int32
	var F, ah, ai, aj, ak, al, am, an, k, ao, ap, G, l, n, b, aq int32
	var H, I, o, p, q, ar, J, as, at, r, au, K, L, N, g, O int32
	var av, P, Q, h, R, y, aw, s, ax, ay, S, az, t, aA, T, aB int32
	var aC, aD, U, V, u, v, aE, aF, aG, z, aH, W, aI, d, aJ, A int32
	var B, C, D, aK, aL, aM, aN, aO, aP, i, aQ, aR, aS int32
	var aT int64
	w = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	j = l0
	x = l1
	e = l2
	E = w
	F = w
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	k = w
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	l = x
	n = E
	b = F
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	o = j
	p = l
	q = n
k:
	ar = m.G1
	J = 0
	if base.B2i32(ar == J)|base.B2i32(k == J) != 0 {
		goto l
	}
	r = q
m:
	au = m.G1
	if au == 0 {
		goto n
	}
	h = o
	R = p
	y = r
o:
	aw = m.G1
	if aw != 0 {
		goto p
	}
	s = b + 80
q:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	t = y
s:
	aA = m.G1
	if aA == 0 {
		goto t
	}
	u = s
	v = t
u:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
	z = u
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	W = v
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
A:
	d = W
a:
	aJ = m.G1
	if aJ == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = ac
	x = ag
	e = ad
	E = ae
	F = af
	goto e
b:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = D
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = b
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
	m.StepsLeft = c
	return 0
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	k = an
	goto g
h:
	ap = m.G0
	G = ap - 176
	m.G0 = G
	l = x - 1
	n = -1
	b = G
	goto i
j:
	switch l {
	case 0:
	case 1:
		h = j
		R = l
		y = n
		goto o
	default:
		W = n
		goto y
	}
	H = b + 80
	base.MemoryFill(m, H, int32(0), int32(96))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(I)
	o = H
	p = b + 16
	q = b + 12
	goto k
l:
	m.StepsLeft = c - 1
	as = Fn12492(m, o, p, 2, q)
	a = m.M
	c = m.StepsLeft
	at = m.G1
	if at == 1 {
		A = o
		B = p
		C = q
		D = 0
		goto b
	}
	r = as
	goto m
n:
	if r != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e + 4
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if L == 0 {
		goto c
	}
	N = L
	g = b + 32
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g-8))))
	if O != 0 {
		goto E
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g-6))))
	if av != 1 {
		goto F
	}
	aT = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*uint32)(unsafe.Add(a, uint32(K))) = uint32(aT)
	d = 0
	goto a
C:
	*(*int32)(unsafe.Add(a, _consts[41])) = r
	d = -1
	goto a
c:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = Q
	d = Q
	goto a
E:
	*(*int32)(unsafe.Add(a, _consts[41])) = O
	d = -1
	goto a
F:
	P = N - 1
	if P == 0 {
		goto c
	}
	N = P
	g = g + 32
	goto D
p:
	s = R
	goto q
r:
	m.StepsLeft = c - 1
	ay = Fn12467(m, h, s)
	a = m.M
	c = m.StepsLeft
	S = 1
	az = m.G1
	if az == S {
		A = h
		B = s
		C = y
		D = S
		goto b
	}
	t = ay
	goto s
t:
	if t != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	T = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + T
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+82)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != 0 {
		goto H
	}
	U = 0
I:
	V = aB&65531 | U
	*(*uint16)(unsafe.Add(a, uint32(b)+82)) = uint16(V)
	u = V
	v = 0
	goto u
G:
	*(*int32)(unsafe.Add(a, _consts[41])) = t
	d = -1
	goto a
H:
	U = T
	goto I
v:
	m.StepsLeft = c - 1
	aF = Fn12468(m, h, u)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		A = h
		B = u
		C = v
		D = 2
		goto b
	}
	z = aF
	goto w
x:
	if z == 0 {
		d = v
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = z
	d = -1
	goto a
z:
	*(*int32)(unsafe.Add(a, _consts[41])) = 28
	goto A
B:
	m.G0 = b + 176
	m.StepsLeft = c
	return d
}
func Fn12516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bu, bv, bw, bx, by, g, bz, bA, bB, bC, bD, bE, bF, f, Q int32
	var q, B, R, at, au, bG, bH, bI, bJ, bK, bL, bM, av, bN, bO, aw int32
	var ax, ay, S, i, bP, az, bQ, aA, T, c, aB, d, bR, C, bS, D int32
	var bT, aC, E, bU, U, j, aD, aE, aF, aG, V, aH, aI, aJ, W, aK int32
	var aL, bV, r, s, bW, F, bX, G, bY, aM, H, bZ, X, k, aN, aO int32
	var aP, aQ, Y, aR, aS, aT, Z, aU, aV, b0, t, aW, aX, aY, aZ, aa int32
	var b1, ab, b2, u, a0, b3, b4, b5, ac, I, ad, b6, a1, a2, b7, b8 int32
	var b9, ca, cb, ae, cc, cd, ce, af, ag, ah, cf, ai, cg, ch, ci, cj int32
	var ck, cl, cm, cn, a3, co, cp, a4, l, cq, a5, cr, aj, v, w, a6 int32
	var J, n, a7, cs, K, ct, a8, a9, cu, ba, bb, cv, o, x, bc, bd int32
	var ak, be, bf, cw, cx, cy, cz, cA, cB, al, cC, cD, cE, am, cF, L int32
	var cG, an, cH, bg, cI, cJ, e, cK, N, cL, O, cM, bh, P, cN, ao int32
	var p, bi, bj, bk, bl, ap, bm, bn, bo, aq, bp, bq, cO, y, br, ar int32
	var cP, cQ, as, cR, bs, bt, cS, z, cT, cU, cV, cW, cX, cY, cZ, h int32
	var c0, c1, c2 int32
	_, _, _ = b3, b5, cS
	A = 0
	bu = m.G1
	if bu == 2 {
		goto o
	}
	f = l0
	Q = l1
	q = l2
	B = l3
	R = l4
	at = A
	au = A
p:
	bG = m.G1
	if bG == 2 {
		goto q
	}
	av = A
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	ay = A
	S = at
	i = au
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	I = f
	ad = S
v:
	b6 = m.G1
	a1 = 0
	if base.B2i32(b6 == a1)|base.B2i32(av == a1) != 0 {
		goto w
	}
	L = I
x:
	cG = m.G1
	if cG == 0 {
		goto y
	}
	an = L
k:
	cH = m.G1
	if cH == 0 {
		goto z
	}
	bg = an
A:
	cI = m.G1
	if cI == 0 {
		goto B
	}
C:
	z = bg
a:
	cT = m.G1
	if cT == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+24))
	f = bz
	Q = bA
	q = bB
	B = bC
	R = bD
	at = bE
	au = bF
	goto p
E:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = i
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 28
	m.StepsLeft = b
	return 0
q:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	av = bM
	goto r
s:
	bO = m.G0
	aw = bO - 16
	m.G0 = aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ay = ax
	S = ax - 46
	i = aw
	goto t
u:
	switch S {
	case 0:
		goto F
	case 1:
		ac = f
		goto h
	default:
	}
	if ay != 0 {
		c = f
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, _consts[151]))
	if T != 0 {
		ac = T
		goto h
	}
	an = T
	goto k
h:
	I = ac
	ad = i + 12
	goto v
l:
	aB = *(*int32)(unsafe.Add(a, _consts[152]))
	d = *(*int32)(unsafe.Add(a, _consts[151]))
	if d&3 == 0 {
		j = d
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bR == 0 {
		goto G
	}
	C = d + 1
	if C&3 == 0 {
		j = C
		goto b
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bS == 0 {
		r = C
		goto c
	}
	D = d + 2
	if D&3 == 0 {
		j = D
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bT == 0 {
		r = D
		goto c
	}
	aC = 3
	E = d + aC
	if E&aC == 0 {
		j = E
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bU == 0 {
		r = E
		goto c
	}
	U = d + 4
	if U&3 != 0 {
		r = U
		goto c
	}
	j = U
b:
	aD = j - 5
	aE = j - 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 4
	aG = aD + aF
	V = aE + aF
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	aI = -2139062144
	if (16843008-aH|aH)&aI == aI {
		aD = aG
		aE = V
		goto H
	}
	aJ = aG
	W = V
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 1
	aL = aJ + aK
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bV != 0 {
		aJ = aL
		W = W + aK
		goto I
	}
	r = aL
c:
	s = r - d
J:
	if c&3 == 0 {
		k = c
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bW == 0 {
		goto K
	}
	F = c + 1
	if F&3 == 0 {
		k = F
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bX == 0 {
		t = F
		goto e
	}
	G = c + 2
	if G&3 == 0 {
		k = G
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bY == 0 {
		t = G
		goto e
	}
	aM = 3
	H = c + aM
	if H&aM == 0 {
		k = H
		goto d
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bZ == 0 {
		t = H
		goto e
	}
	X = c + 4
	if X&3 != 0 {
		t = X
		goto e
	}
	k = X
d:
	aN = k - 5
	aO = k - 4
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 4
	aQ = aN + aP
	Y = aO + aP
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	aS = -2139062144
	if (16843008-aR|aR)&aS == aS {
		aN = aQ
		aO = Y
		goto L
	}
	aT = aQ
	Z = Y
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = 1
	aV = aT + aU
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if b0 != 0 {
		aT = aV
		Z = Z + aU
		goto M
	}
	t = aV
e:
	aW = t - c
N:
	aX = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(s+d-aX))))
	aZ = base.B2i32(aY != 47)
	aa = s + aW + aZ + aX
	b1 = *(*int32)(unsafe.Add(a, _consts[153]))
	if uint32(b1) < uint32(aa) {
		goto O
	}
	u = aB
	a0 = d
P:
	m.StepsLeft = b - 1
	b3 = Fn12682(m, u, a0)
	a = m.M
	b = m.StepsLeft
	if aY != 47 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	b5 = Fn12682(m, aZ+(s+u), c)
	a = m.M
	b = m.StepsLeft
	ac = u
	goto h
F:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if az == 0 {
		goto m
	}
	if az != 47 {
		goto S
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bQ == 0 {
		goto m
	}
	aA = 2
T:
	c = aA + f
	goto l
S:
	aA = 0
	goto T
G:
	s = 0
	goto J
K:
	aW = 0
	goto N
O:
	m.StepsLeft = b - 1
	ab = Fn12707(m, aB, aa)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		an = c
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = aa
	*(*int32)(unsafe.Add(a, _consts[152])) = ab
	b2 = *(*int32)(unsafe.Add(a, _consts[151]))
	u = ab
	a0 = b2
	goto P
Q:
	b4 = 47
	*(*uint16)(unsafe.Add(a, uint32(s+u))) = uint16(b4)
	goto R
w:
	a2 = 0
	b7 = m.G1
	if b7 == 2 {
		goto U
	}
	af = I
	ag = Q
	ah = ad
V:
	cf = m.G1
	if cf != 0 {
		goto W
	}
	ai = af - 1
X:
	cg = m.G1
	ch = m.G1
	if ch == 2 {
		goto Y
	}
	a3 = a2
Z:
	if base.B2i32(cg == 0)|base.B2i32(a3 == 0) != 0 {
		goto aa
	}
ab:
	cp = m.G1
	if cp == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cF = m.G1
	if cF == 1 {
		goto E
	}
	L = am
	goto x
U:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(ae)))
	cd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = cc
	ag = cd
	ah = ce
	goto V
ad:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ah
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
	am = 0
	goto i
W:
	ai = af
	goto X
Y:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	a3 = cn
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn12541(m)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto ad
	}
	goto ab
ac:
	a4 = ai
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = a4 + 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cq == 47 {
		a4 = l
		goto ae
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[154]))
	if a5 != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, _consts[41])) = 44
	am = -1
	goto i
ah:
	bd = l + x - 1
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = bd + 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if be == 47 {
		bd = ak
		goto ai
	}
	if be != 0 {
		goto aj
	}
	bf = 25348837
ak:
	*(*int32)(unsafe.Add(a, uint32(ah))) = bf
	am = o
	goto i
af:
	cr = *(*int32)(unsafe.Add(a, _consts[155]))
	aj = a5
	v = -1
	w = a2
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = cr + aj<<3
	J = *(*int32)(unsafe.Add(a, uint32(a6-8)))
	m.StepsLeft = b - 1
	n = Fn12688(m, J)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(v != -1)&base.B2i32(uint32(n) <= uint32(w)) != 0 {
		o = v
		x = w
		goto j
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(n == 0)&base.B2i32(a7 != 47) != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	cs = Fn12338(m, l, J, n)
	a = m.M
	b = m.StepsLeft
	if cs != 0 {
		o = v
		x = w
		goto j
	}
	if n != 0 {
		goto am
	}
	ba = a7
an:
	bb = ba & 255
	if bb == 47 {
		goto n
	}
	if bb != 0 {
		o = v
		x = w
		goto j
	}
n:
	*(*int32)(unsafe.Add(a, uint32(ag))) = J
	cv = *(*int32)(unsafe.Add(a, uint32(a6-4)))
	o = cv
	x = n
j:
	bc = aj - 1
	if bc != 0 {
		aj = bc
		v = o
		w = x
		goto al
	}
	if o != -1 {
		goto ah
	}
	goto ag
am:
	K = n
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(K+(J-1)))))
	if ct != 47 {
		a9 = K
		goto ap
	}
	a8 = K - 1
	if a8 != 0 {
		K = a8
		goto ao
	}
	a9 = 0
ap:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l+a9))))
	ba = cu
	goto an
aj:
	bf = ak
	goto ak
y:
	if L != -1 {
		bg = L
		goto A
	}
	z = -1
	goto a
z:
	*(*int32)(unsafe.Add(a, _consts[41])) = 48
	z = -1
	goto a
B:
	cJ = *(*int32)(unsafe.Add(a, uint32(B)))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if e&3 == 0 {
		p = e
		goto f
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cK == 0 {
		goto aq
	}
	N = e + 1
	if N&3 == 0 {
		p = N
		goto f
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cL == 0 {
		y = N
		goto g
	}
	O = e + 2
	if O&3 == 0 {
		p = O
		goto f
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cM == 0 {
		y = O
		goto g
	}
	bh = 3
	P = e + bh
	if P&bh == 0 {
		p = P
		goto f
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cN == 0 {
		y = P
		goto g
	}
	ao = e + 4
	if ao&3 != 0 {
		y = ao
		goto g
	}
	p = ao
f:
	bi = p - 5
	bj = p - 4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 4
	bl = bi + bk
	ap = bj + bk
	bm = *(*int32)(unsafe.Add(a, uint32(ap)))
	bn = -2139062144
	if (16843008-bm|bm)&bn == bn {
		bi = bl
		bj = ap
		goto ar
	}
	bo = bl
	aq = ap
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 1
	bq = bo + bp
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cO != 0 {
		bo = bq
		aq = aq + bp
		goto as
	}
	y = bq
g:
	br = y - e
at:
	ar = br + 1
	if uint32(ar) <= uint32(cJ) {
		goto au
	}
	if R == 0 {
		goto av
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	as = Fn12707(m, cQ, ar)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ar
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	cR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bs = cR
	bt = as
ax:
	m.StepsLeft = b - 1
	cS = Fn12682(m, bt, bs)
	a = m.M
	b = m.StepsLeft
	goto C
aq:
	br = 0
	goto at
au:
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	bs = e
	bt = cP
	goto ax
av:
	*(*int32)(unsafe.Add(a, _consts[41])) = 68
	z = -1
	goto a
aw:
	*(*int32)(unsafe.Add(a, _consts[41])) = 48
	z = -1
	goto a
D:
	m.G0 = i + 16
	m.StepsLeft = b
	return z
}
func Fn12576(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var h, c, i, b, j, k, l, a, g, f, n, o float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>32)) & 2147483647
	if 1072693248 <= uint32(e) {
		goto a
	}
	if uint32(e) <= 1071644671 {
		goto b
	}
	if d < 0 {
		goto c
	}
	l = float64(1)
	a = base.F64_mul(base.F64_sub(l, l0), float64(0.5))
	g = base.F64_sqrt(a)
	f = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	n = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), l)), g), base.F64_div(base.F64_sub(a, base.F64_mul(f, f)), base.F64_add(g, f))), f)
	o = base.F64_add(n, n)
d:
	return o
a:
	if base.I32_wrap_i64(d)|(e-1072693248) != 0 {
		return base.F64_div(float64(0), base.F64_sub(l0, l0))
	}
	if 0 <= d {
		goto e
	}
	h = float64(3.141592653589793)
f:
	return h
e:
	h = float64(0)
	goto f
b:
	if uint32(e) < 1012924417 {
		o = float64(1.5707963267948966)
		goto d
	}
	c = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(l0, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), l0), float64(1.5707963267948966))
c:
	i = float64(1)
	b = base.F64_mul(base.F64_add(l0, i), float64(0.5))
	j = base.F64_sqrt(b)
	k = base.F64_sub(float64(1.5707963267948966), base.F64_add(j, base.F64_add(base.F64_mul(j, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), i))), float64(-6.123233995736766e-17))))
	return base.F64_add(k, k)
}
