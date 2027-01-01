package p140

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p130"
	"math"
	"unsafe"
)

func Fn121(m *base.Module, l0 int32) int32 {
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
	ag = base.B2i32(o == 25589584)
	if o == 25589584 {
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
	Fn5139(m, f, 25589584)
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
	s = 25404899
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
	bl = Fn9585(m, T, s, S, ao)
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
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bY = Fn4674(m)
	a = m.M
	b = m.StepsLeft
	aa = bX
	ab = bY
	goto ad
ae:
	m.StepsLeft = b - 1
	b0 = Fn9554(m, aa, x, Z, ab)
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
	Fn5140(m, p, 25217607)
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
func Fn214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, ag, ah, ai, aj, ak, e, al, am, an, ao, ap, aq, F, k, l int32
	var j, G, H, ar, as, at, au, av, aw, ax, q, ay, az, c, I, b int32
	var r, n, aA, J, K, aB, aC, L, s, t, N, O, P, aD, Q, u int32
	var v, w, R, aE, x, aF, aG, aH, aI, aJ, f, aK, aL, aM, aN, aO int32
	var aP, y, z, A, o, S, T, aQ, aR, aS, aT, aU, aV, aW, U, aX int32
	var aY, B, V, C, D, aZ, W, a0, a1, X, a2, a3, a4, a5, a6, a7 int32
	var a8, g, a9, ba, bb, Y, Z, bc, aa, bd, ab, ac, ad, ae, af, be int32
	var bf, bg, bh, bi, bj, h, bk, bl, bm int32
	var i, E int64
	p = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	F = l0
	k = l1
	l = l2
	j = l3
	G = p
	H = p
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	q = p
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	b = F
	r = G
	n = H
h:
	aA = m.G1
	J = 0
	if base.B2i32(aA == J)|base.B2i32(q == J) != 0 {
		goto i
	}
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	u = k
	v = l
	w = j
	R = n
l:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(q == 1) != 0 {
		goto m
	}
	aa = w
n:
	bd = m.G1
	if bd == 0 {
		goto o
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
	e = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	F = al
	k = am
	l = an
	j = ao
	G = aq
	H = ap
	goto d
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = af
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 24
	m.StepsLeft = d
	return 0
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	q = ax
	goto f
g:
	az = m.G0
	c = az - 624
	m.G0 = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = i
	I = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 100
	b = c
	r = c + 576
	n = I
	goto h
i:
	K = 0
	m.StepsLeft = d - 1
	Fn216(m, r, K, l)
	a = m.M
	d = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		ab = k
		ac = l
		ad = j
		ae = n
		af = K
		goto a
	}
	goto j
k:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	L = *(*int32)(unsafe.Add(a, uint32(b)+608))
	if j&-3 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b - -64
	s = 512
	t = n
	N = b + 52
q:
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	if L != 0 {
		goto r
	}
	O = t
s:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 195
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	aD = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 576
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	Q = b + 12
	u = Q
	v = Q
	w = s
	R = t
	goto l
p:
	s = j
	t = 16383
	N = b + 60
	goto q
r:
	O = L
	goto s
m:
	x = 0
	aF = m.G1
	if aF == 2 {
		goto t
	}
	y = 197
	z = u
	A = 198
	o = v
	S = x
	T = x
u:
	aQ = m.G1
	if aQ == 2 {
		goto v
	}
	U = x
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	C = S
	D = T
y:
	aZ = m.G1
	W = 0
	if base.B2i32(aZ == W)|base.B2i32(U == W) != 0 {
		goto z
	}
	X = o
A:
	a2 = m.G1
	if a2 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Z = 1
	bc = m.G1
	if bc == Z {
		ab = u
		ac = v
		ad = w
		ae = R
		af = Z
		goto a
	}
	aa = Y
	goto n
t:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	y = aK
	z = aL
	A = aM
	o = aN
	S = aP
	T = aO
	goto u
C:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 24
	Y = 0
	goto b
v:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	U = aW
	goto w
x:
	aY = m.G0
	B = aY - 16
	m.G0 = B
	m.StepsLeft = d - 1
	V = Fn11174(m)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	C = V
	D = B
	goto y
z:
	m.StepsLeft = d - 1
	a0 = Fn5316(m, C, y, z, A, o)
	a = m.M
	d = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto C
	}
	X = a0
	goto A
B:
	m.G0 = D + 16
	Y = X
	goto b
o:
	m.G0 = b + 624
	m.StepsLeft = d
	return aa
}
func Fn215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, ag, ah, ai, aj, ak, e, al, am, an, ao, ap, aq, F, k, l int32
	var j, G, H, ar, as, at, au, av, aw, ax, q, ay, az, c, I, b int32
	var r, n, aA, J, K, aB, aC, L, s, t, N, O, P, aD, Q, u int32
	var v, w, R, aE, x, aF, aG, aH, aI, aJ, f, aK, aL, aM, aN, aO int32
	var aP, y, z, A, o, S, T, aQ, aR, aS, aT, aU, aV, aW, U, aX int32
	var aY, B, V, C, D, aZ, W, a0, a1, X, a2, a3, a4, a5, a6, a7 int32
	var a8, g, a9, ba, bb, Y, Z, bc, aa, bd, ab, ac, ad, ae, af, be int32
	var bf, bg, bh, bi, bj, h, bk, bl, bm int32
	var i, E int64
	p = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	F = l0
	k = l1
	l = l2
	j = l3
	G = p
	H = p
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	q = p
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	b = F
	r = G
	n = H
h:
	aA = m.G1
	J = 0
	if base.B2i32(aA == J)|base.B2i32(q == J) != 0 {
		goto i
	}
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	u = k
	v = l
	w = j
	R = n
l:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(q == 1) != 0 {
		goto m
	}
	aa = w
n:
	bd = m.G1
	if bd == 0 {
		goto o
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
	e = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	F = al
	k = am
	l = an
	j = ao
	G = aq
	H = ap
	goto d
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = af
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 24
	m.StepsLeft = d
	return 0
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	q = ax
	goto f
g:
	az = m.G0
	c = az - 624
	m.G0 = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = i
	I = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 100
	b = c
	r = c + 576
	n = I
	goto h
i:
	K = 0
	m.StepsLeft = d - 1
	Fn216(m, r, K, l)
	a = m.M
	d = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		ab = k
		ac = l
		ad = j
		ae = n
		af = K
		goto a
	}
	goto j
k:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	L = *(*int32)(unsafe.Add(a, uint32(b)+608))
	if j&-3 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b - -64
	s = 512
	t = n
	N = b + 52
q:
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	if L != 0 {
		goto r
	}
	O = t
s:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 196
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	aD = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 576
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	Q = b + 12
	u = Q
	v = Q
	w = s
	R = t
	goto l
p:
	s = j
	t = 16383
	N = b + 60
	goto q
r:
	O = L
	goto s
m:
	x = 0
	aF = m.G1
	if aF == 2 {
		goto t
	}
	y = 197
	z = u
	A = 198
	o = v
	S = x
	T = x
u:
	aQ = m.G1
	if aQ == 2 {
		goto v
	}
	U = x
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	C = S
	D = T
y:
	aZ = m.G1
	W = 0
	if base.B2i32(aZ == W)|base.B2i32(U == W) != 0 {
		goto z
	}
	X = o
A:
	a2 = m.G1
	if a2 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Z = 1
	bc = m.G1
	if bc == Z {
		ab = u
		ac = v
		ad = w
		ae = R
		af = Z
		goto a
	}
	aa = Y
	goto n
t:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	y = aK
	z = aL
	A = aM
	o = aN
	S = aP
	T = aO
	goto u
C:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 24
	Y = 0
	goto b
v:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	U = aW
	goto w
x:
	aY = m.G0
	B = aY - 16
	m.G0 = B
	m.StepsLeft = d - 1
	V = Fn11174(m)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	C = V
	D = B
	goto y
z:
	m.StepsLeft = d - 1
	a0 = Fn5316(m, C, y, z, A, o)
	a = m.M
	d = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto C
	}
	X = a0
	goto A
B:
	m.G0 = D + 16
	Y = X
	goto b
o:
	m.G0 = b + 624
	m.StepsLeft = d
	return aa
}
func Fn237(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ap, aq, ar, as, at, d, au, av, aw, ax, ay, az, c, e, P int32
	var y, Q, z, aA, aB, aC, aD, aE, aF, aG, r, aH, aI, aJ, f, g int32
	var aK, aL, R, s, aM, aN, aO, aP, aQ, t, aR, aS, aT, aU, h, S int32
	var T, U, aV, aW, aX, aY, aZ, a0, a1, A, a2, a3, a4, a5, u, B int32
	var C, a6, V, a7, a8, D, a9, ba, W, bb, bc, X, Y, bd, be, bf int32
	var bg, bh, bi, v, bj, bk, bl, bm, bn, E, bo, Z, aa, ab, i, bp int32
	var ac, ad, ae, af, ag, ah, bq, br, ai, aj, F, o, w, bs, bt, p int32
	var bu, bv, j, k, q, bw, ak, bx, G, by, bz, x, bA, al, H, am int32
	var bB, an, bC, bD, ao, bE, bF, I, J, K, L, N, O, bG, bH, bI int32
	var bJ, bK, bL, l, bM, bN, bO int32
	_ = ba
	n = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	c = l0
	e = l1
	P = n
	y = n
	Q = n
	z = n
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	r = n
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	f = P
	g = Q
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
m:
	aL = m.G1
	R = 0
	if base.B2i32(aL == R)|base.B2i32(r == R) != 0 {
		goto n
	}
o:
	bn = m.G1
	if bn == 0 {
		goto p
	}
	Z = f
	aa = g
q:
	ab = Z
	i = aa
r:
	bp = m.G1
	if bp == 0 {
		goto s
	}
	ad = ab
	ae = z
t:
	af = ad
	ag = i
	ah = ae
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	ai = af
	aj = ag
w:
	F = ai
	o = aj
	w = ah
x:
	bs = m.G1
	if bs == 0 {
		goto y
	}
	j = e
	k = F
	q = y
z:
	bw = m.G1
	if q != 0 {
		goto A
	}
	ak = 1
B:
	if ak != 0 {
		goto C
	}
	am = q
D:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(r == 2) != 0 {
		goto E
	}
	ao = k
F:
	bE = m.G1
	if bE == 0 {
		goto G
	}
a:
	bF = m.G1
	if bF == 0 {
		goto H
	}
b:
	m.StepsLeft = b
	return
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
	e = az
	P = av
	y = ax
	Q = aw
	z = ay
	goto g
c:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = O
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = N
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 24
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
	r = aG
	goto i
j:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = base.B2i32(aJ == 0)
	g = aI
	goto k
l:
	if f != 0 {
		ab = f
		i = g
		goto r
	}
	if g != 0 {
		goto m
	}
	af = f
	ag = g
	ah = c + 12
	goto u
n:
	s = 0
	aM = m.G1
	if aM == 2 {
		goto I
	}
	h = c
	S = s
	T = s
	U = s
J:
	aV = m.G1
	if aV == 2 {
		goto K
	}
	A = s
L:
	a2 = m.G1
	if a2 == 0 {
		goto M
	}
	u = S
	B = T
	C = U
N:
	a6 = m.G1
	V = 0
	if base.B2i32(a6 == V)|base.B2i32(A == V) != 0 {
		goto O
	}
	D = u
P:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(A == 1) != 0 {
		goto Q
	}
R:
	bc = m.G1
	if bc == 0 {
		goto S
	}
d:
	bm = m.G1
	if bm == 1 {
		I = e
		J = f
		K = y
		L = g
		N = z
		O = 0
		goto c
	}
	goto o
I:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = aR
	S = aU
	T = aS
	U = aT
	goto J
e:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = Y
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = C
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	goto d
K:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	A = a1
	goto L
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = a5
	B = a3
	C = a4
	goto N
O:
	m.StepsLeft = b - 1
	a7 = Fn9578(m, u, C)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		X = u
		Y = 0
		goto e
	}
	D = a7
	goto P
Q:
	m.StepsLeft = b - 1
	ba = Fn6352(m, B, D)
	a = m.M
	b = m.StepsLeft
	W = 1
	bb = m.G1
	if bb == W {
		X = D
		Y = W
		goto e
	}
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	goto d
p:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bo = base.B2i32(uint32(e) < uint32(E))
	if uint32(e) < uint32(E) {
		goto b
	}
	Z = bo
	aa = E
	goto q
s:
	ac = c + 12
	if i != 0 {
		F = i
		o = i
		w = ac
		goto x
	}
	ad = i
	ae = ac
	goto t
v:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = br
	aj = 0
	goto w
y:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = F
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) < uint32(bt+e) {
		p = p << 1
		goto T
	}
	if uint32(p) <= uint32(o) {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = p
	k = bv
	q = base.B2i32(bu != 1)
	goto z
A:
	ak = bw
	goto B
C:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(r == 1) != 0 {
		goto U
	}
	x = q
V:
	bA = m.G1
	if bA == 0 {
		goto W
	}
	am = x
	goto D
U:
	G = 1
	m.StepsLeft = b - 1
	by = Fn5762(m, j, G)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == G {
		I = j
		J = k
		K = q
		L = o
		N = w
		O = G
		goto c
	}
	x = by
	goto V
W:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H == al {
		goto a
	}
	if H == 0 {
		goto a
	}
	base.MemoryCopy(m, x, k, H)
	goto a
E:
	an = 1
	m.StepsLeft = b - 1
	bC = Fn5861(m, k, j, an, o)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == an {
		I = j
		J = k
		K = am
		L = o
		N = w
		O = 2
		goto c
	}
	ao = bC
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	goto b
}
func Fn403(m *base.Module, l0 int32) int32 {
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
	if z == 25603588 {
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
	Fn5139(m, j, 25603588)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bY = *(*float64)(unsafe.Add(a, uint32(C)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = a3
	ac = a5
	ad = a4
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
	bZ = Fn520(m, c)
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
	Fn518(m, R, at, e+12, e+8, e+ar)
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
	bF = Fn513(m, g)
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
	Fn514(m, r, F, G)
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
	Fn5140(m, s, 25261850)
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
func Fn444(m *base.Module, l0 int32, l1 int32) int32 {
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
	m.StepsLeft = b - 1
	R = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = R
	aE = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	aF = Fn10862(m, aE)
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
	aI = Fn446(m, d, c)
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
	aL = Fn4251(m, u, d, c)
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
	aP = Fn11114(m, k)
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
	aS = Fn432(m, k, W)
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
	aV = Fn446(m, f, c)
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
	aY = Fn4251(m, w, f, c)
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
	m.StepsLeft = b - 1
	ab = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ab
	a4 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	ac = Fn10886(m, a4)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto J
	}
	ad = 0
K:
	m.G0 = E + 16
	m.StepsLeft = b - 1
	a7 = Fn10035(m, ad)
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
	bs = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	N = bs
	goto Q
R:
	m.StepsLeft = b - 1
	bu = Fn4933(m, y, I, J, K, L, N)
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
func Fn445(m *base.Module, l0 int32, l1 int32) int32 {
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
	m.StepsLeft = b - 1
	R = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = R
	aD = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	aE = Fn10862(m, aD)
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
	aH = Fn446(m, d, c)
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
	aK = Fn4251(m, u, d, c)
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
	aO = Fn11114(m, k)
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
	aR = Fn432(m, k, -1)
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
	aU = Fn446(m, f, c)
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
	aX = Fn4251(m, w, f, c)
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
	m.StepsLeft = b - 1
	aa = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aa
	a3 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	ab = Fn10886(m, a3)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto J
	}
	ac = 0
K:
	m.G0 = E + 16
	m.StepsLeft = b - 1
	a6 = Fn10035(m, ac)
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
	br = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	N = br
	goto Q
R:
	m.StepsLeft = b - 1
	bt = Fn4933(m, y, I, J, K, L, N)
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
func Fn734(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, as, at, au, av, aw, k, ax, ay, az, l, R, S, aA, aB, aC int32
	var aD, aE, aF, aG, g, aH, aI, G, n, c, aJ, T, U, aK, aL, h int32
	var aM, V, W, aN, o, i, p, aO, q, aP, aQ, aR, aS, aT, r, aU int32
	var aV, aW, aX, s, H, X, Y, aY, aZ, a0, a1, a2, a3, a4, Z, a5 int32
	var a6, a7, I, J, a8, aa, a9, ba, ab, bb, bc, bd, be, bf, bg, bh int32
	var t, bi, bj, bk, ac, ad, bl, e, bm, ae, bn, bo, af, u, bp, bq int32
	var br, K, ag, bs, bt, d, bu, v, bv, w, bw, ah, x, bx, L, f int32
	var ai, aj, ak, al, N, am, an, ao, O, ap, aq, by, j, ar, P, Q int32
	var bz, bA, bB, bC, bD, y, z, A, bE, bF, bG, bH, bI, bJ, B, bK int32
	var bL, bM int32
	var bN, C, bO, D, E int64
	_ = bA
	F = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	l = l0
	R = F
	S = F
	C = 0
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	g = F
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	n = R
	c = S
k:
	aJ = m.G1
	T = 0
	if base.B2i32(aJ == T)|base.B2i32(g == T) != 0 {
		goto l
	}
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	i = l
	p = n
o:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	e = p
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	u = e
	D = C
s:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
u:
	br = m.G1
	if br == 0 {
		goto v
	}
	P = i
	Q = u
w:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
y:
	bC = m.G1
	if bC == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	bN = *(*int64)(unsafe.Add(a, uint32(k)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	az = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = ax
	R = ay
	S = az
	C = bN
	goto g
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = A
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = E
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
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
	g = aG
	goto i
j:
	aI = m.G0
	G = aI - 32
	m.G0 = G
	n = G + 24
	c = G
	goto k
l:
	U = 1
	m.StepsLeft = b - 1
	Fn660(m, n, l, 0, U)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == U {
		y = l
		z = n
		E = C
		A = 0
		goto a
	}
	goto m
n:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aM
	if h == 0 {
		goto A
	}
	V = 32
	W = int32(*(*uint16)(unsafe.Add(a, uint32(h)+24)))
	switch W {
	case 0, 3:
		o = V
		goto d
	case 1, 2:
		goto B
	default:
	}
	if W == 65533 {
		o = V
		goto d
	}
B:
	aN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	o = aN*9 + 25
d:
	i = h
	p = o
	goto o
A:
	o = 24
	goto d
p:
	q = 0
	aP = m.G1
	if aP == 2 {
		goto C
	}
	s = q
	H = p
	X = q
	Y = q
D:
	aY = m.G1
	if aY == 2 {
		goto E
	}
	Z = q
F:
	a5 = m.G1
	if a5 == 0 {
		goto G
	}
	I = X
	J = Y
H:
	a8 = m.G1
	aa = 0
	if base.B2i32(a8 == aa)|base.B2i32(Z == aa) != 0 {
		goto I
	}
	ab = s
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = 1
	bl = m.G1
	if bl == ad {
		y = i
		z = p
		E = C
		A = ad
		goto a
	}
	e = ac
	goto q
C:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = aU
	H = aV
	X = aX
	Y = aW
	goto D
L:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = I
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	ac = 0
	goto e
E:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	Z = a4
	goto F
G:
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	a7 = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	I = a6
	J = a7
	goto H
I:
	m.StepsLeft = b - 1
	a9 = Fn9554(m, I, s, H, J)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto L
	}
	ab = a9
	goto J
K:
	ac = ab
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	ae = e + 16
	bO = int64(*(*int32)(unsafe.Add(a, uint32(e)+12)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bn&32 != 0 {
		goto M
	}
	af = ae
N:
	u = af
	D = bO
	goto s
M:
	bo = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = bo
	goto N
t:
	m.StepsLeft = b - 1
	Fn757(m, i, u, D, 0, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		y = i
		z = u
		E = D
		A = 2
		goto a
	}
	goto u
v:
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ag = K + 16
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if bs&32 != 0 {
		goto O
	}
	d = ag
P:
	if d&3 == 0 {
		f = d
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bu == 0 {
		goto Q
	}
	v = d + 1
	if v&3 == 0 {
		f = v
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bv == 0 {
		j = v
		goto c
	}
	w = d + 2
	if w&3 == 0 {
		f = w
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bw == 0 {
		j = w
		goto c
	}
	ah = 3
	x = d + ah
	if x&ah == 0 {
		f = x
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bx == 0 {
		j = x
		goto c
	}
	L = d + 4
	if L&3 != 0 {
		j = L
		goto c
	}
	f = L
b:
	ai = f - 5
	aj = f - 4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 4
	al = ai + ak
	N = aj + ak
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	an = -2139062144
	if (16843008-am|am)&an == an {
		ai = al
		aj = N
		goto R
	}
	ao = al
	O = N
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 1
	aq = ao + ap
	by = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if by != 0 {
		ao = aq
		O = O + ap
		goto S
	}
	j = aq
c:
	ar = j - d
T:
	P = ar
	Q = K
	goto w
O:
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	d = bt
	goto P
Q:
	ar = 0
	goto T
x:
	m.StepsLeft = b - 1
	bA = Fn9557(m, Q, P)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		y = P
		z = Q
		E = D
		A = 3
		goto a
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	bD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 32
	m.StepsLeft = b
	return bD
}
func Fn748(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, by, bz, bA, bB, bC, G, bD, bE, bF, bG, ai, i, aH, H, bH int32
	var bI, bJ, bK, bL, bM, bN, l, bO, bP, I, J, c, bQ, aI, aj, bR int32
	var bS, bT, bU, bV, aJ, bW, bX, K, aK, bY, bZ, b0, b1, b2, b3, b4 int32
	var aL, b5, aM, j, aN, b6, b7, b8, aO, b9, ca, ak, cb, aP, cc, cd int32
	var ce, cf, cg, ch, ci, aQ, cj, ck, cl, aR, cm, aS, cn, co, L, cp int32
	var al, cq, cr, cs, ct, cu, am, cv, cw, cx, N, aT, an, cy, cz, cA int32
	var cB, cC, cD, cE, O, cF, cG, aU, p, cH, aV, cI, cJ, q, cK, P int32
	var cL, Q, cM, cN, cO, R, cP, aW, cQ, cR, S, cS, cT, cU, ao, cV int32
	var cW, cX, ap, aq, ar, cY, cZ, c0, c1, c2, c3, as, c4, c5, c6, aX int32
	var c7, c8, at, aY, c9, da, f, aZ, g, db, a0, r, a1, a2, s, dc int32
	var a3, t, a4, a5, u, dd, au, v, a6, a7, w, de, a8, a9, d, e int32
	var h, df, T, av, dg, ba, bb, bc, bd, aw, ax, U, n, o, V, be int32
	var dh, bf, bg, bh, x, W, di, X, dj, dk, dl, dm, dn, ay, do, dp int32
	var dq, y, bi, bj, dr, ds, dt, du, dv, dw, dx, z, dy, dz, bk, bl int32
	var k, bm, A, dA, dB, dC, bn, dD, dE, az, dF, Y, dG, B, dH, dI int32
	var bo, dJ, Z, dK, bp, dL, aa, dM, dN, dO, aA, dP, aB, dQ, dR, dS int32
	var ab, ac, ad, dT, dU, dV, dW, dX, dY, aC, dZ, d0, d1, bq, d2, ae int32
	var d3, af, d4, br, d5, d6, bs, bt, aD, aE, aF, d7, bu, aG, d8, d9 int32
	var ea, bv, bw, eb, bx, ec, C, D, E, F, ed, ee, ef, eg, eh, ei int32
	var ag, ej, ek, el int32
	var em int64
	ah = 0
	by = m.G1
	if by == 2 {
		goto o
	}
	ai = l0
	i = l1
	aH = ah
	H = ah
p:
	bH = m.G1
	if bH == 2 {
		goto q
	}
	l = ah
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	J = ai
	c = aH
t:
	bQ = m.G1
	aI = 0
	if base.B2i32(bQ == aI)|base.B2i32(l == aI) != 0 {
		goto u
	}
	aS = J
v:
	cn = m.G1
	if cn == 0 {
		goto w
	}
	L = aS
x:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
z:
	c8 = m.G1
	if c8 == 0 {
		goto A
	}
	x = L
	W = H
B:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
	ae = W
D:
	d3 = m.G1
	if d3 != 0 {
		goto E
	}
	af = base.B2i32(i != 0)
F:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
H:
	d6 = m.G1
	if d6 == 0 {
		goto I
	}
	aD = x
	aE = af
	aF = ae
J:
	d7 = m.G1
	if d7 == 0 {
		goto K
	}
	aG = aD
L:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(l == 4) != 0 {
		goto M
	}
	bv = aG
N:
	bw = bv
O:
	eb = m.G1
	if eb == 0 {
		goto P
	}
Q:
	bx = bw
R:
	ec = m.G1
	if ec == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ai = bD
	i = bG
	aH = bE
	H = bF
	goto p
b:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = F
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = C
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = E
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	m.StepsLeft = b
	return 0
q:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	l = bN
	goto r
s:
	bP = m.G0
	I = bP - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ai
	J = I + 12
	c = I
	goto t
u:
	aj = 0
	bR = m.G1
	if bR == 2 {
		goto T
	}
	K = J
	aK = aj
U:
	bY = m.G1
	if bY == 2 {
		goto V
	}
	aL = aj
W:
	b5 = m.G1
	if b5 == 0 {
		goto X
	}
	j = aK
	aN = aj
Y:
	b6 = m.G1
	if b6 == 0 {
		goto Z
	}
aa:
	b8 = m.G1
	aO = 0
	if base.B2i32(b8 == aO)|base.B2i32(aL == aO) != 0 {
		goto ab
	}
	ak = j
ac:
	cb = m.G1
	if cb == 0 {
		goto ad
	}
ae:
	aP = ak
af:
	cc = m.G1
	if cc == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cm = m.G1
	if cm == 1 {
		C = J
		D = i
		E = H
		F = 0
		goto b
	}
	aS = aR
	goto v
T:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bX = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	K = bW
	aK = bX
	goto U
ah:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = K
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = j
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	aR = 0
	goto f
V:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aL = b4
	goto W
X:
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	j = aM
	aN = base.B2i32(aM == 0)
	goto Y
Z:
	if aN != 0 {
		goto g
	}
	if j&3 != 0 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b7&31 == 5 {
		aP = j
		goto af
	}
g:
	goto aa
ab:
	m.StepsLeft = b - 1
	b9 = Fn7699(m, j, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ah
	}
	ak = b9
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(K))) = ak
	goto ae
ag:
	aR = aP
	goto f
w:
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = co
	goto x
y:
	al = 0
	cq = m.G1
	if cq == 2 {
		goto ai
	}
	N = L
	aT = al
	an = al
aj:
	cy = m.G1
	if cy == 2 {
		goto ak
	}
	O = al
al:
	cF = m.G1
	if cF == 0 {
		goto am
	}
	p = aT
an:
	cH = m.G1
	aV = 0
	if base.B2i32(cH == aV)|base.B2i32(O == aV) != 0 {
		goto ao
	}
	q = N
ap:
	cK = m.G1
	if cK != 0 {
		goto aq
	}
	P = base.B2i32(q == -1)
ar:
	cL = m.G1
	if cL == 0 {
		goto as
	}
	R = q
at:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(O == 1) != 0 {
		goto au
	}
av:
	cR = m.G1
	if cR == 0 {
		goto aw
	}
	S = R
h:
	cS = m.G1
	if cS == 0 {
		goto ax
	}
	ao = S
ay:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(O == 2) != 0 {
		goto az
	}
aA:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
i:
	aX = 1
	c7 = m.G1
	if c7 == aX {
		C = L
		D = i
		E = H
		F = aX
		goto b
	}
	goto z
ai:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(am)))
	cw = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	N = cv
	aT = cx
	an = cw
	goto aj
e:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ar
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aq
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	goto i
ak:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	O = cE
	goto al
am:
	cG = m.G0
	aU = cG - 16
	m.G0 = aU
	p = aU
	goto an
ao:
	m.StepsLeft = b - 1
	cI = Fn4623(m, N)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		ap = N
		aq = an
		ar = 0
		goto e
	}
	q = cI
	goto ap
aq:
	P = an
	goto ar
as:
	if P != 0 {
		cO = *(*int32)(unsafe.Add(a, _consts[1]))
		R = cO
		goto at
	}
	if 3 <= uint32(q) {
		goto aC
	}
aD:
	m.G0 = p + 16
	goto i
aC:
	m.StepsLeft = b - 1
	Q = Fn4630(m, q)
	a = m.M
	b = m.StepsLeft
	cM = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if cM != 1 {
		S = Q
		goto h
	}
	m.StepsLeft = b - 1
	cN = Fn4620(m, Q)
	a = m.M
	b = m.StepsLeft
	if cN != 0 {
		S = Q
		goto h
	}
	goto aD
au:
	m.StepsLeft = b - 1
	Fn5099(m, R, 25187130, 0)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cQ = m.G1
	if cQ == aW {
		ap = R
		aq = P
		ar = aW
		goto e
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cT = *(*int32)(unsafe.Add(a, uint32(S+4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	cU = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = cU
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5099(m, ao, 25206289, p)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		ap = ao
		aq = P
		ar = 2
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if i == 0 {
		goto aE
	}
aF:
	x = c + 24
	W = c + 12
	goto B
aE:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = at + 16
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if c9&32 != 0 {
		goto aG
	}
	f = aY
aH:
	aZ = 0
	g = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if f&3 == aZ {
		goto j
	}
	if g == 0 {
		goto j
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if db == 0 {
		goto aI
	}
	a0 = 1
	r = g - a0
	a1 = 0
	a2 = base.B2i32(r != a1)
	s = f + a0
	if s&3 == a1 {
		d = s
		e = r
		h = a2
		goto a
	}
	if r == 0 {
		d = s
		e = r
		h = a2
		goto a
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if dc == 0 {
		n = s
		o = r
		goto c
	}
	a3 = 2
	t = g - a3
	a4 = 0
	a5 = base.B2i32(t != a4)
	u = f + a3
	if u&3 == a4 {
		d = u
		e = t
		h = a5
		goto a
	}
	if t == 0 {
		d = u
		e = t
		h = a5
		goto a
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dd == 0 {
		n = u
		o = t
		goto c
	}
	au = 3
	v = g - au
	a6 = 0
	a7 = base.B2i32(v != a6)
	w = f + au
	if w&au == a6 {
		d = w
		e = v
		h = a7
		goto a
	}
	if v == 0 {
		d = w
		e = v
		h = a7
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if de == 0 {
		n = w
		o = v
		goto c
	}
	a8 = 4
	a9 = g - a8
	d = f + a8
	e = a9
	h = base.B2i32(a9 != 0)
a:
	if h == 0 {
		goto k
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if df == 0 {
		ax = d
		U = e
		goto l
	}
	if uint32(e) < 4 {
		ax = d
		U = e
		goto l
	}
	T = d
	av = e
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	ba = dg ^ 0
	bb = -2139062144
	if (16843008-ba|ba)&bb != bb {
		n = T
		o = av
		goto c
	}
	bc = 4
	bd = T + bc
	aw = av - bc
	if 3 < uint32(aw) {
		T = bd
		av = aw
		goto aJ
	}
	ax = bd
	U = aw
l:
	if U == 0 {
		goto k
	}
	n = ax
	o = U
c:
	V = n
	be = o
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 0 == dh {
		goto aL
	}
	bf = 1
	bg = be - bf
	if bg != 0 {
		V = V + bf
		be = bg
		goto aK
	}
k:
	bh = 0
aM:
	if bh != 0 {
		bx = 2
		goto R
	}
	goto aF
aG:
	da = *(*int32)(unsafe.Add(a, uint32(aY)))
	f = da
	goto aH
j:
	d = f
	e = g
	h = base.B2i32(g != aZ)
	goto a
aI:
	n = f
	o = g
	goto c
aL:
	bh = V
	goto aM
C:
	X = 0
	dj = m.G1
	if dj == 2 {
		goto aN
	}
	y = W
	bi = X
	bj = X
aO:
	dr = m.G1
	if dr == 2 {
		goto aP
	}
	z = X
aQ:
	dy = m.G1
	if dy == 0 {
		goto aR
	}
	k = bi
	bm = X
	A = bj
aS:
	dA = m.G1
	if dA == 0 {
		goto aT
	}
aU:
	dC = m.G1
	bn = 0
	if base.B2i32(dC == bn)|base.B2i32(z == bn) != 0 {
		goto aV
	}
	az = k
aW:
	dF = m.G1
	if dF == 0 {
		goto aX
	}
aY:
	Y = az
aZ:
	dG = m.G1
	if dG != 0 {
		goto a0
	}
	B = A + 12
a1:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(z == 1) != 0 {
		goto a2
	}
	Z = Y
a3:
	dK = m.G1
	if dK == 0 {
		goto a4
	}
	aa = Z
a5:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(z == 2) != 0 {
		goto a6
	}
a7:
	dO = m.G1
	if dO == 0 {
		goto a8
	}
	aA = aa
a9:
	dP = m.G1
	if dP == 0 {
		goto ba
	}
	aB = aA
bb:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(z == 3) != 0 {
		goto bc
	}
bd:
	dS = m.G1
	if dS == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d2 = m.G1
	if d2 == 1 {
		C = x
		D = i
		E = W
		F = 2
		goto b
	}
	ae = bq
	goto D
aN:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 12
	dn = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	dp = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	y = do
	bi = dp
	bj = dq
	goto aO
d:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = ad
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ab
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = A
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	bq = 0
	goto m
aP:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	z = dx
	goto aQ
aR:
	dz = m.G0
	bk = dz - 16
	m.G0 = bk
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	k = bl
	bm = base.B2i32(bl == 0)
	A = bk
	goto aS
aT:
	if bm != 0 {
		goto n
	}
	if k&3 != 0 {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(k)))
	if dB&31 == 5 {
		Y = k
		goto aZ
	}
n:
	goto aU
aV:
	m.StepsLeft = b - 1
	dD = Fn7699(m, k, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		ab = y
		ac = k
		ad = 0
		goto d
	}
	az = dD
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(y))) = az
	goto aY
a0:
	B = y
	goto a1
a2:
	m.StepsLeft = b - 1
	dI = Fn9659(m, Y, B)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dJ = m.G1
	if dJ == bo {
		ab = B
		ac = Y
		ad = bo
		goto d
	}
	Z = dI
	goto a3
a4:
	if Z != 0 {
		aA = Z
		goto a9
	}
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	dL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if dL != 0 {
		aB = bp
		goto bb
	}
	aa = bp
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn5099(m, aa, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		ab = B
		ac = aa
		ad = 2
		goto d
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	m.G0 = A + 16
	bq = aA
	goto m
bc:
	m.StepsLeft = b - 1
	Fn5099(m, aB, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		ab = B
		ac = aB
		ad = 3
		goto d
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	af = i
	goto F
G:
	br = 1
	m.StepsLeft = b - 1
	Fn750(m, x, ae, br, af)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == br {
		C = x
		D = af
		E = ae
		F = 3
		goto b
	}
	goto H
I:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bt = 2
	aD = bt
	aE = bs
	aF = base.B2i32(bs == bt)
	goto J
K:
	if aF != 0 {
		bw = aD
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	em = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = em
	aG = bu
	goto L
M:
	m.StepsLeft = b - 1
	d9 = Fn751(m, c)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		C = aG
		D = aE
		E = aF
		F = 4
		goto b
	}
	bv = d9
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 12
	goto Q
S:
	m.G0 = c + 32
	m.StepsLeft = b
	return bx
}
func Fn843(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, V, W, X, Y, Z, p, aa, ab, ac, ad, c, N, q, r, ae int32
	var af, ag, ah, ai, aj, ak, e, al, am, s, an, O, ao, t, ap, P int32
	var Q, C, aq, ar, D, as, at, au, u, v, f, av, aw, R, ax, w int32
	var ay, az, g, E, aA, F, aB, aC, G, aD, d, x, S, H, aE, aF int32
	var y, aG, aH, aI, I, aJ, J, aK, aL, z, K, L, aM, aN, aO, T int32
	var aP, A, aQ, U, h, aR, i, j, k, l, n, aS, aT, aU, aV, aW int32
	var aX, B, aY, aZ, a0 int32
	o = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	c = l0
	N = o
	q = o
	r = o
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	e = o
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	s = N
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	t = s
k:
	ap = m.G1
	P = 0
	if base.B2i32(ap == P)|base.B2i32(e == P) != 0 {
		goto l
	}
	D = q
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	u = t
	v = D
	f = r
o:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 1) != 0 {
		goto p
	}
	w = v
q:
	ay = m.G1
	if ay == 0 {
		goto r
	}
	g = u
	E = w
s:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	G = c
u:
	aD = m.G1
	if aD == 0 {
		goto v
	}
	d = G
	x = g
	S = E
	H = f
w:
	aE = m.G1
	if aE == 0 {
		goto x
	}
	y = S
y:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	I = x
A:
	aJ = m.G1
	if aJ == 0 {
		goto B
	}
	z = I
	K = y
	L = H
C:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
	T = d
E:
	aP = m.G1
	if T|aP == 0 {
		h = z
		goto b
	}
	A = z
c:
	aQ = m.G1
	if aQ != 0 {
		goto F
	}
	U = 1
G:
	h = U
b:
	aR = m.G1
	if aR == 0 {
		goto H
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
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aa
	N = ad
	q = ac
	r = ab
	goto e
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = n
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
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
	e = ak
	goto g
h:
	am = *(*int32)(unsafe.Add(a, uint32(c)+196))
	s = am
	goto i
j:
	if s != 0 {
		d = c
		x = s
		S = q
		H = r
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+204))
	ao = base.B2i32(O == 0)
	if O == 0 {
		A = ao
		goto c
	}
	t = 0
	goto k
l:
	Q = 1
	C = 0
	m.StepsLeft = b - 1
	aq = Fn834(m, c, 25333759, Q, C, C)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == Q {
		i = c
		j = t
		k = q
		l = r
		n = C
		goto a
	}
	D = aq
	goto m
n:
	if D == 0 {
		h = t
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+208))
	au = *(*int32)(unsafe.Add(a, uint32(c)+204))
	u = 0
	v = au
	f = at
	goto o
p:
	m.StepsLeft = b - 1
	aw = Fn841(m, c, v, f, 0)
	a = m.M
	b = m.StepsLeft
	R = 1
	ax = m.G1
	if ax == R {
		i = c
		j = u
		k = v
		l = f
		n = R
		goto a
	}
	w = aw
	goto q
r:
	az = base.B2i32(w == 0)
	if w == 0 {
		h = u
		goto b
	}
	g = 0
	E = az
	goto s
t:
	F = 0
	m.StepsLeft = b - 1
	aB = Fn834(m, c, 25332889, F, F, F)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		i = c
		j = g
		k = E
		l = f
		n = 2
		goto a
	}
	G = aB
	goto u
v:
	if G != 0 {
		A = g
		goto c
	}
	h = g
	goto b
x:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+200))
	y = aF
	goto y
z:
	m.StepsLeft = b - 1
	aH = Fn840(m, d, x, y)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		i = d
		j = x
		k = y
		l = H
		n = 3
		goto a
	}
	I = aH
	goto A
B:
	if I == 0 {
		goto I
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+204))
	aK = base.B2i32(J == 0)
	if J == 0 {
		A = aK
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+208))
	z = 0
	K = J
	L = aL
	goto C
I:
	m.StepsLeft = b
	return 0
D:
	m.StepsLeft = b - 1
	aN = Fn841(m, d, K, L, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		i = d
		j = z
		k = K
		l = L
		n = 4
		goto a
	}
	T = aN
	goto E
F:
	U = A
	goto G
H:
	m.StepsLeft = b
	return h
}
func Fn1013(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, a7, a8, a9, ba, bb, v, bc, bd, be, bf, p, J, an, j, bg int32
	var bh, bi, bj, bk, bl, bm, c, bn, bo, ao, q, r, bp, ap, bq, aq int32
	var ar, br, bs, bt, bu, bv, bw, bx, e, by, bz, bA, bB, bC, bD, bE int32
	var K, bF, L, bG, bH, as, at, au, N, bI, av, bJ, bK, bL, aw, bM int32
	var bN, ax, bO, bP, bQ, bR, bS, ay, bT, bU, bV, bW, bX, az, bY, O int32
	var bZ, b0, k, b1, aA, b2, b3, b4, b5, b6, b7, b8, w, b9, ca, cb int32
	var cc, cd, ce, cf, x, cg, aB, ch, aC, ci, cj, y, ck, aD, aE, cl int32
	var cm, P, cn, aF, co, cp, cq, Q, cr, cs, ct, R, S, cu, cv, cw int32
	var cx, cy, aG, cz, cA, cB, cC, cD, aH, cE, cF, s, cG, cH, cI, cJ int32
	var cK, t, cL, cM, cN, cO, cP, n, aI, aJ, aK, T, cQ, cR, cS, cT int32
	var cU, cV, cW, z, cX, cY, aL, aM, cZ, U, f, A, c0, aN, aO, c1 int32
	var c2, o, c3, B, c4, aP, V, c5, c6, aQ, c7, W, c8, aR, c9, da int32
	var db, dc, X, C, dd, de, df, Y, dg, Z, aa, ab, ac, ad, dh, di int32
	var dj, dk, dl, dm, u, dn, do, dp, dq, dr, D, ds, dt, du, d, dv int32
	var dw, dx, l, dy, aS, ae, dz, dA, dB, E, dC, af, ag, dD, ah, ai int32
	var dE, aT, dF, dG, dH, dI, dJ, dK, dL, F, dM, dN, dO, dP, dQ, dR int32
	var dS, aj, dT, aU, dU, dV, ak, dW, aV, dX, dY, aW, aX, dZ, d0, d1 int32
	var d2, d3, aY, d4, d5, d6, d7, d8, d9, ea, aZ, a0, eb, a1, ec, ed int32
	var ee, ef, eg, eh, ei, G, ej, ek, el, em, en, eo, ep, al, eq, a2 int32
	var er, es, am, et, a3, eu, ev, a4, a5, ew, ex, ey, ez, eA, a6, eB int32
	var eC, eD, eE, eF, eG, eH, g, h, i, eI, eJ, eK, eL, eM, eN, H int32
	var eO, eP, eQ int32
	I = 0
	a7 = m.G1
	if a7 == 2 {
		goto m
	}
	p = l0
	J = l1
	an = I
	j = I
n:
	bg = m.G1
	if bg == 2 {
		goto o
	}
	c = I
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	q = J
	r = an
r:
	bp = m.G1
	if q != 0 {
		goto s
	}
	ap = 1
t:
	if ap != 0 {
		goto u
	}
	D = q
v:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(c == 3) != 0 {
		goto w
	}
	d = j
x:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(c == 4) != 0 {
		goto y
	}
	l = D
z:
	dy = m.G1
	if dy == 0 {
		goto A
	}
	ae = l
B:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(c == 5) != 0 {
		goto C
	}
	E = ae
D:
	dC = m.G1
	if base.B2i32(dC == 0)&base.B2i32(E == -1) != 0 {
		aZ = E
		a0 = d
		goto E
	}
	af = E
	ag = d
e:
	dD = m.G1
	if dD == 0 {
		goto F
	}
	ah = af
	ai = ag
G:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(c == 6) != 0 {
		goto H
	}
I:
	ea = m.G1
	if ea == 0 {
		goto J
	}
	aZ = ah
	a0 = ai
E:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(c == 7) != 0 {
		goto K
	}
L:
	eH = m.G1
	if eH == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	be = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	p = bc
	J = bf
	an = bd
	j = be
	goto n
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = i
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(H))) = p
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = h
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 16
	m.StepsLeft = b
	return 0
o:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	c = bm
	goto p
q:
	bo = m.G0
	ao = bo - 16
	m.G0 = ao
	q = base.B2i32(J&-3 == 0)
	r = ao
	goto r
s:
	ap = bp
	goto t
u:
	bq = m.G1
	aq = 0
	if base.B2i32(bq == aq)|base.B2i32(c == aq) != 0 {
		goto N
	}
	O = q
O:
	bZ = m.G1
	if bZ == 0 {
		goto P
	}
	k = O
Q:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(c == 1) != 0 {
		goto R
	}
S:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(c == 2) != 0 {
		goto T
	}
U:
	dr = m.G1
	if dr == 0 {
		af = k
		ag = j
		goto e
	}
	D = k
	goto v
N:
	ar = 0
	br = m.G1
	if br == 2 {
		goto V
	}
	e = p
W:
	by = m.G1
	if by == 2 {
		goto X
	}
	K = ar
Y:
	bF = m.G1
	if bF != 0 {
		goto Z
	}
	L = base.B2i32(e == 0)
aa:
	bG = m.G1
	bH = m.G1
	if bH != 0 {
		goto ab
	}
	if L != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as&2048 != 0 {
		goto b
	}
	at = base.B2i32(as&16415 != 16389)
ac:
	if at != 0 {
		goto ad
	}
	au = 1
ae:
	N = 0
	bI = m.G1
	if base.B2i32(bI == N)|base.B2i32(K == N) != 0 {
		goto af
	}
	av = N
ag:
	if av != 0 {
		goto ah
	}
ai:
	bK = m.G1
	if bK == 0 {
		goto aj
	}
b:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(K == 1) != 0 {
		goto ak
	}
al:
	bN = m.G1
	if bN == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bY = m.G1
	if bY == 1 {
		g = q
		h = j
		i = 0
		goto a
	}
	O = az
	goto O
V:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	e = bx
	goto W
g:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ax
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + ay
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = e
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + ay
	az = 0
	goto f
X:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	K = bE
	goto Y
Z:
	L = ar
	goto aa
ab:
	at = L
	goto ac
ad:
	au = bG
	goto ae
af:
	av = au
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn9598(m, e)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		ax = 0
		goto g
	}
	goto ai
aj:
	az = e
	goto f
ak:
	m.StepsLeft = b - 1
	Fn5243(m, e)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bM = m.G1
	if bM == aw {
		ax = aw
		goto g
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	k = b0
	goto Q
R:
	aA = 0
	b2 = m.G1
	if b2 == 2 {
		goto an
	}
	w = k
ao:
	b9 = m.G1
	if b9 == 2 {
		goto ap
	}
	x = aA
aq:
	cg = m.G1
	if cg != 0 {
		goto ar
	}
	aB = base.B2i32(w == 0)
as:
	ch = m.G1
	if ch == 0 {
		goto at
	}
	y = w
au:
	ck = m.G1
	aD = 0
	if base.B2i32(ck == aD)|base.B2i32(x == aD) != 0 {
		goto av
	}
aw:
	cm = m.G1
	if cm == 0 {
		goto ax
	}
	P = y
ay:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(x == 1) != 0 {
		goto az
	}
aA:
	cp = m.G1
	if cp == 0 {
		goto aB
	}
	Q = P
aC:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(x == 2) != 0 {
		goto aD
	}
aE:
	ct = m.G1
	if ct == 0 {
		goto aF
	}
h:
	aH = 1
	cE = m.G1
	if cE == aH {
		g = k
		h = j
		i = aH
		goto a
	}
	goto S
an:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	w = b8
	goto ao
c:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = S
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aG
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = R
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + aG
	goto h
ap:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	x = cf
	goto aq
ar:
	aB = aA
	goto as
at:
	if aB != 0 {
		cj = *(*int32)(unsafe.Add(a, _consts[4]))
		y = cj
		goto au
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w+8)))
	ci = base.B2i32(aC < 0)
	if aC < 0 {
		P = ci
		goto ay
	}
	goto h
av:
	aE = 0
	m.StepsLeft = b - 1
	Fn5099(m, y, 25238697, aE)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		R = y
		S = aE
		goto c
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	Fn10227(m)
	a = m.M
	b = m.StepsLeft
	aF = 1
	co = m.G1
	if co == aF {
		R = P
		S = aF
		goto c
	}
	goto aA
aB:
	cq = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = cq
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5099(m, Q, 27762368, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		R = Q
		S = 2
		goto c
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	s = 0
	cG = m.G1
	if cG == 2 {
		goto aG
	}
	n = k
	aI = s
	aJ = s
	aK = s
	T = s
aH:
	cQ = m.G1
	if cQ == 2 {
		goto aI
	}
	z = s
aJ:
	cX = m.G1
	if cX == 0 {
		goto aK
	}
	U = aI
	f = aJ
	A = aK
aL:
	c0 = m.G1
	aN = 0
	if base.B2i32(c0 == aN)|base.B2i32(z == aN) != 0 {
		goto aM
	}
	o = U
aN:
	c3 = m.G1
	if c3 != 0 {
		goto aO
	}
	B = base.B2i32(o == -1)
aP:
	c4 = m.G1
	if c4 == 0 {
		goto aQ
	}
	V = o
aR:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(z == 1) != 0 {
		goto aS
	}
	W = V
aT:
	c8 = m.G1
	if c8|W == 0 {
		Y = f
		goto i
	}
	aR = W
aU:
	c9 = m.G1
	if c9 == 0 {
		goto aV
	}
	X = n
	C = f
aW:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(z == 2) != 0 {
		goto aX
	}
aY:
	df = m.G1
	if df == 0 {
		goto aZ
	}
	Y = C
i:
	dg = m.G1
	if dg == 0 {
		goto a0
	}
j:
	dq = m.G1
	if dq == 1 {
		g = k
		h = j
		i = 2
		goto a
	}
	goto U
aG:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 20
	cK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	n = cL
	aI = cP
	aJ = cM
	aK = cN
	T = cO
	goto aH
d:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = ad
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Z
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ac
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 20
	goto j
aI:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	z = cW
	goto aJ
aK:
	cY = m.G0
	aL = cY - 16
	m.G0 = aL
	aM = n + 8
	cZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	U = aM
	f = aL
	A = cZ
	goto aL
aM:
	aO = 0
	m.StepsLeft = b - 1
	c1 = Fn12493(m, A, 3, aO)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		Z = n
		aa = U
		ab = f
		ac = T
		ad = aO
		goto d
	}
	o = c1
	goto aN
aO:
	B = T
	goto aP
aQ:
	if B != 0 {
		aR = o
		goto aU
	}
	if o&4 != 0 {
		Y = f
		goto i
	}
	aP = o | 4
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	V = aP
	goto aR
aS:
	m.StepsLeft = b - 1
	c6 = Fn12493(m, A, 4, f)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	c7 = m.G1
	if c7 == aQ {
		Z = n
		aa = V
		ab = f
		ac = B
		ad = aQ
		goto d
	}
	W = c6
	goto aT
aV:
	m.StepsLeft = b - 1
	da = Fn5365(m)
	a = m.M
	b = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(n+24)))
	X = dc
	C = db
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5234(m, 25243282, C, X)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		Z = X
		aa = aR
		ab = C
		ac = B
		ad = 2
		goto d
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.G0 = Y + 16
	goto j
w:
	m.StepsLeft = b - 1
	dt = Fn6361(m, p)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		g = D
		h = j
		i = 3
		goto a
	}
	d = dt
	goto x
y:
	m.StepsLeft = b - 1
	dw = Fn12493(m, d, 3, 0)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		g = D
		h = d
		i = 4
		goto a
	}
	l = dw
	goto z
A:
	if l == -1 {
		ah = l
		ai = d
		goto G
	}
	if l&4 == 0 {
		af = l
		ag = d
		goto e
	}
	aS = l & -5
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	ae = aS
	goto B
C:
	m.StepsLeft = b - 1
	dA = Fn12493(m, d, 4, r)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		g = ae
		h = d
		i = 5
		goto a
	}
	E = dA
	goto D
F:
	m.G0 = r + 16
	m.StepsLeft = b
	return p
H:
	aT = 0
	dF = m.G1
	if dF == 2 {
		goto a1
	}
	F = aT
a2:
	dM = m.G1
	if dM == 2 {
		goto a3
	}
	aj = aT
a4:
	dT = m.G1
	aU = 0
	if base.B2i32(dT == aU)|base.B2i32(aj == aU) != 0 {
		goto a5
	}
	ak = F
a6:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aj == 1) != 0 {
		goto a7
	}
a8:
	dY = m.G1
	if dY == 0 {
		goto a9
	}
ba:
	d9 = m.G1
	if d9 == 1 {
		g = ah
		h = ai
		i = 6
		goto a
	}
	goto I
a1:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	F = dL
	goto a2
k:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = aX
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + aY
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = aW
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + aY
	goto ba
a3:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aj = dS
	goto a4
a5:
	m.StepsLeft = b - 1
	dU = Fn5231(m, F)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		aW = F
		aX = 0
		goto k
	}
	ak = dU
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5273(m, ak)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dX = m.G1
	if dX == aV {
		aW = ak
		aX = aV
		goto k
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	a1 = 0
	ec = m.G1
	if ec == 2 {
		goto bb
	}
	G = a1
bc:
	ej = m.G1
	if ej == 2 {
		goto bd
	}
	al = a1
be:
	eq = m.G1
	a2 = 0
	if base.B2i32(eq == a2)|base.B2i32(al == a2) != 0 {
		goto bf
	}
	am = G
bg:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(al == 1) != 0 {
		goto bh
	}
bi:
	ev = m.G1
	if ev == 0 {
		goto bj
	}
bk:
	eG = m.G1
	if eG == 1 {
		g = aZ
		h = a0
		i = 7
		goto a
	}
	goto L
bb:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	G = ei
	goto bc
l:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a5
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + a6
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = a4
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + a6
	goto bk
bd:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	al = ep
	goto be
bf:
	m.StepsLeft = b - 1
	er = Fn5231(m, G)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		a4 = G
		a5 = 0
		goto l
	}
	am = er
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5273(m, am)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	eu = m.G1
	if eu == a3 {
		a4 = am
		a5 = a3
		goto l
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	ad = Fn7443(m, k, 108, 24, 4)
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
	am = Fn7443(m, n, 35, 40, 4)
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
func Fn1199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var w, K, L, x, y, N, O, h, j, z, P, k, A, B int64
	var Q, R, S, T, U, f, V, W, X, Y, Z, e, p, q, l, r int32
	var aa, ab, ac, ad, ae, af, ag, s, ah, i, ai, C, aj, n, o, ak int32
	var D, al, am, b, an, t, ao, ap, u, v, aq, ar, E, as, c, at int32
	var F, au, G, H, I, J, av, aw, ax, ay, az, aA, g, aB, aC, aD int32
	w = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	e = l0
	p = l1
	q = l2
	l = l3
	r = l5
	x = w
	y = w
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	s = 0
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	n = q
	o = r
	h = x
	j = y
h:
	ak = m.G1
	D = 0
	if base.B2i32(ak == D)|base.B2i32(s == D) != 0 {
		goto i
	}
	b = n
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	u = l
	v = o
	k = h
l:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(s == 1) != 0 {
		goto m
	}
	c = v
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 36
	U = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	K = *(*int64)(unsafe.Add(a, uint32(f)+20))
	L = *(*int64)(unsafe.Add(a, uint32(f)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = V
	p = Z
	q = W
	l = X
	r = Y
	x = K
	y = L
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = J
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = j
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 36
	m.StepsLeft = d
	return 0
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	s = ag
	goto f
g:
	N = *(*int64)(unsafe.Add(a, uint32(r)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	i = q
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if i == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai&32512 != 4608 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if C != 0 {
		i = C
		goto p
	}
b:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+204))
	n = aj
	o = i
	h = O
	j = N
	goto h
i:
	m.StepsLeft = d - 1
	al = Fn7443(m, n, 20, 40, 4)
	a = m.M
	d = m.StepsLeft
	am = m.G1
	if am == 1 {
		G = n
		H = l
		I = o
		B = h
		J = 0
		goto a
	}
	b = al
	goto j
k:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = z
	*(*int64)(unsafe.Add(a, uint32(b+12))) = z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 5120
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao&32767 | base.I32_wrap_i64(h)<<15
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = t + 1
	P = *(*int64)(unsafe.Add(a, uint32(l)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+204))
	u = ap
	v = t
	k = P
	goto l
m:
	m.StepsLeft = d - 1
	ar = Fn7443(m, u, 19, 36, 4)
	a = m.M
	d = m.StepsLeft
	E = 1
	as = m.G1
	if as == E {
		G = b
		H = u
		I = v
		B = k
		J = E
		goto a
	}
	c = ar
	goto n
o:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = A
	*(*int64)(unsafe.Add(a, uint32(c+12))) = A
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 4864
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	F = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = au&32767 | base.I32_wrap_i64(k)<<15
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = F + 1
	m.StepsLeft = d
	return c
}
func Fn1343(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, aM, f, c int32
	var X, Y, Z, aa, D, aN, aO, aP, aQ, aR, aS, aT, E, aU, ab, F int32
	var j, aV, aW, G, aX, ac, s, d, t, aY, ad, aZ, ae, u, a0, a1 int32
	var a2, a3, a4, k, a5, a6, a7, a8, a9, v, w, l, af, H, ba, bb int32
	var bc, bd, be, bf, bg, x, bh, bi, I, n, bj, ag, bk, bl, y, bm int32
	var bn, bo, o, z, bp, ah, bq, br, ai, bs, J, bt, K, bu, bv, aj int32
	var bw, bx, by, L, N, O, P, bz, bA, bB, bC, bD, bE, p, bF, bG int32
	var bH, bI, bJ, bK, ak, Q, bL, bM, al, am, an, ao, g, ap, q, R int32
	var aq, bN, bO, S, A, bP, ar, B, bQ, bR, as, bS, T, bT, bU, at int32
	var U, V, bV, W, C, bW, au, r, bX, av, aw, ax, ay, az, aA, bY int32
	var bZ, b0, b1, b2, b3, h, b4, b5, b6 int32
	_ = bw
	i = 0
	aB = m.G1
	if aB == 2 {
		goto e
	}
	f = l0
	c = l1
	X = i
	Y = i
	Z = i
	aa = i
	D = i
f:
	aN = m.G1
	if aN == 2 {
		goto g
	}
	E = i
h:
	aU = m.G1
	if aU == 0 {
		goto i
	}
	F = X
	j = aa
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	s = F
	d = Y
	t = Z
l:
	aY = m.G1
	if t != 0 {
		goto m
	}
	ad = 1
n:
	if ad != 0 {
		goto o
	}
p:
	bK = m.G1
	if bK == 0 {
		goto q
	}
	al = f
	am = s
	an = t
	ao = j
r:
	g = al
	ap = am
	q = an
	R = ao
	aq = D
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = m.G1
	if bN == 0 {
		goto t
	}
	S = ap
	A = aq
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	B = S
w:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(E == 1) != 0 {
		goto x
	}
	T = q
y:
	bT = m.G1
	if bT != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = bU
A:
	U = T
	V = at
B:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	au = R
D:
	r = au
a:
	bX = m.G1
	if bX == 0 {
		goto E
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
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aG
	c = aM
	X = aH
	Y = aI
	Z = aJ
	aa = aK
	D = aL
	goto f
c:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aA
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = az
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 28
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
	E = aT
	goto h
i:
	ab = 0
	F = base.B2i32(c < ab)
	j = ab
	goto j
k:
	if F != 0 {
		r = j
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+128))
	G = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(G) < 2 {
		r = j
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if uint32(aX) < 2 {
		r = j
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+216))
	s = ac
	d = G
	t = base.B2i32(ac != -1)
	goto l
m:
	ad = aY
	goto n
o:
	aZ = m.G1
	ae = 0
	if base.B2i32(aZ == ae)|base.B2i32(E == ae) != 0 {
		goto F
	}
G:
	bJ = m.G1
	if bJ == 0 {
		goto H
	}
	goto p
F:
	u = 0
	a0 = m.G1
	if a0 == 2 {
		goto I
	}
	v = f
	w = 25291375
	l = u
	af = u
	H = u
J:
	ba = m.G1
	if ba == 2 {
		goto K
	}
	x = u
L:
	bh = m.G1
	if bh == 0 {
		goto M
	}
	n = af
N:
	bj = m.G1
	ag = 0
	if base.B2i32(bj == ag)|base.B2i32(x == ag) != 0 {
		goto O
	}
	y = w
P:
	bm = m.G1
	if bm == 0 {
		goto Q
	}
	o = l
	z = H
R:
	bp = m.G1
	if o != 0 {
		goto S
	}
	ah = 1
T:
	if ah != 0 {
		goto U
	}
	K = o
V:
	bu = m.G1
	if bu == 0 {
		goto W
	}
X:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(x == 2) != 0 {
		goto Y
	}
Z:
	by = m.G1
	if by == 0 {
		goto aa
	}
d:
	bI = m.G1
	if bI == 1 {
		av = f
		aw = s
		ax = t
		ay = j
		az = D
		aA = 0
		goto c
	}
	goto G
I:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = a5
	w = a9
	l = a6
	af = a7
	H = a8
	goto J
b:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = P
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = O
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	goto d
K:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	x = bg
	goto L
M:
	bi = m.G0
	I = bi - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l
	n = I
	goto N
O:
	m.StepsLeft = b - 1
	bk = Fn9446(m, w, l)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		L = w
		N = l
		O = H
		P = 0
		goto b
	}
	y = bk
	goto P
Q:
	m.StepsLeft = b - 1
	bn = Fn1378(m, v)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, _consts[5]))
	o = bo
	z = bn
	goto R
S:
	ah = bp
	goto T
U:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(x == 1) != 0 {
		goto ab
	}
	J = o
ac:
	bt = m.G1
	if bt == 0 {
		goto ad
	}
ae:
	K = J
	goto V
ab:
	m.StepsLeft = b - 1
	br = Fn10027(m, 25213448, 13)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bs = m.G1
	if bs == ai {
		L = y
		N = o
		O = z
		P = ai
		goto b
	}
	J = br
	goto ac
ad:
	*(*int32)(unsafe.Add(a, _consts[5])) = J
	goto ae
W:
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	goto X
Y:
	aj = 1
	m.StepsLeft = b - 1
	bw = Fn10915(m, z, K, aj, n)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == aj {
		L = y
		N = K
		O = z
		P = 2
		goto b
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1329(m, v)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + 16
	goto d
H:
	m.StepsLeft = b
	return 0
q:
	if s < c {
		goto af
	}
ag:
	ak = 1
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = base.B2i32(c <= Q)
	if c <= Q {
		r = ak
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	al = Q
	am = bL
	an = bM
	ao = ak
	goto r
af:
	*(*int32)(unsafe.Add(a, uint32(f)+216)) = c
	goto ag
t:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = base.B2i32(bO == g)
	A = g<<4 + 3905
	goto u
v:
	if S == 0 {
		U = q
		V = g
		goto B
	}
	ar = g << 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	B = ar
	goto w
x:
	m.StepsLeft = b - 1
	bR = Fn5861(m, q, B, 4, g)
	a = m.M
	b = m.StepsLeft
	as = 1
	bS = m.G1
	if bS == as {
		av = g
		aw = B
		ax = q
		ay = R
		az = A
		aA = as
		goto c
	}
	T = bR
	goto y
z:
	at = B
	goto A
C:
	W = 1
	C = V + W
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(U+V<<2))) = A
	bW = base.B2i32(C < c)
	if C < c {
		g = C
		ap = bW
		q = U
		R = W
		aq = A
		goto s
	}
	au = W
	goto D
E:
	m.StepsLeft = b
	return r
}
func Fn1635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bp, bq, br, bs, bt, i, bu, bv, bw, bx, by, bz, c, L, d int32
	var am, an, ao, bA, bB, bC, bD, bE, bF, bG, N, bH, bI, O, ap, u int32
	var aq, o, p, bJ, ar, v, bK, as, j, bL, bM, bN, bO, bP, f, bQ int32
	var bR, bS, bT, bU, bV, bW, P, q, Q, at, au, w, x, bX, bY, bZ int32
	var b0, b1, b2, b3, y, b4, b5, av, z, A, b6, b7, B, b8, aw, ax int32
	var b9, ca, r, cb, ay, C, cc, az, cd, aA, ce, g, cf, aB, cg, aC int32
	var R, S, ch, ci, cj, T, ck, U, V, W, X, Y, cl, cm, cn, co int32
	var cp, cq, h, cr, cs, ct, aD, cu, aE, k, cv, aF, aG, cw, cx, Z int32
	var cy, cz, aH, cA, aa, cB, cC, cD, cE, cF, D, cG, cH, cI, cJ, E int32
	var s, aI, aJ, cK, cL, cM, cN, cO, cP, cQ, ab, cR, cS, ac, aK, F int32
	var ad, cT, aL, aM, cU, cV, t, cW, cX, aN, cY, cZ, c0, aO, aP, aQ int32
	var c1, c2, c3, c4, c5, c6, G, c7, c8, c9, aR, aS, da, aT, db, ae int32
	var dc, af, aU, dd, aV, de, df, dg, ag, ah, H, aW, aX, aY, I, aZ int32
	var J, e, K, ai, a0, a1, aj, a2, a3, ak, al, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, dh, be, bf, bg, di, bh, bi, dj, dk, bj, dl int32
	var dm, dn, do, dp, dq, dr, bk, ds, bl, bm, bn, dt, du, dv, dw, dx int32
	var dy, l, dz, dA, dB int32
	var bo int64
	n = 0
	bp = m.G1
	if bp == 2 {
		goto k
	}
	c = l0
	L = l1
	d = l2
	am = n
	an = n
	ao = n
l:
	bA = m.G1
	if bA == 2 {
		goto m
	}
	N = n
n:
	bH = m.G1
	if bH == 0 {
		goto o
	}
	u = am
	aq = n
	o = an
	p = ao
p:
	bJ = m.G1
	if bJ == 0 {
		goto q
	}
	v = u
r:
	bK = m.G1
	as = 0
	if base.B2i32(bK == as)|base.B2i32(N == as) != 0 {
		goto s
	}
	aE = v
t:
	k = aE
u:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	aH = p
w:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(N == 1) != 0 {
		goto x
	}
	aT = k
y:
	db = m.G1
	if db == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+20))
	c = bu
	L = bv
	d = bw
	am = bx
	an = bz
	ao = by
	goto l
c:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bn
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = o
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 24
	m.StepsLeft = b
	return 0
m:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	N = bG
	goto n
o:
	bI = m.G0
	O = bI - 16
	m.G0 = O
	ap = d + 1
	u = O
	aq = base.B2i32(1023 < uint32(ap))
	o = O
	p = ap
	goto p
q:
	if aq != 0 {
		v = o + 12
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	ar = u - (p+15)&-16
	m.G0 = ar
	k = ar
	goto u
s:
	j = 0
	bL = m.G1
	if bL == 2 {
		goto A
	}
	P = v
	q = p
	Q = j
	at = j
	au = j
	w = j
	x = j
B:
	bX = m.G1
	if bX == 2 {
		goto C
	}
	y = j
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	z = at
	A = au
F:
	b6 = m.G1
	if b6 == 0 {
		goto G
	}
	B = P
H:
	b8 = m.G1
	aw = 0
	if base.B2i32(b8 == aw)|base.B2i32(y == aw) != 0 {
		goto I
	}
J:
	ca = m.G1
	if ca == 0 {
		goto K
	}
	r = B
L:
	cb = m.G1
	if cb == 0 {
		goto M
	}
	C = z
N:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(y == 1) != 0 {
		goto O
	}
	g = C
P:
	cf = m.G1
	if cf == 0 {
		goto Q
	}
	R = w
	S = x
R:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(y == 2) != 0 {
		goto S
	}
	T = r
T:
	ck = m.G1
	if ck == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cu = m.G1
	if cu == 1 {
		bl = v
		bm = p
		bn = 0
		goto c
	}
	aE = aD
	goto t
A:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 28
	bP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = bQ
	q = bW
	Q = bR
	at = bS
	au = bT
	w = bU
	x = bV
	goto B
b:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = Y
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = X
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 28
	aD = 0
	goto d
C:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	y = b3
	goto D
E:
	b5 = m.G0
	av = b5 - 16
	m.G0 = av
	z = base.B2i32(0 <= q)
	A = av
	goto F
G:
	if z != 0 {
		r = P
		goto L
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[3]))
	B = b7
	goto H
I:
	ax = 0
	m.StepsLeft = b - 1
	Fn5099(m, B, 25357498, ax)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		U = B
		V = z
		W = w
		X = x
		Y = ax
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	ay = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ay
	C = ay
	goto N
O:
	az = 0
	m.StepsLeft = b - 1
	cd = Fn5661(m, C, az, 32794, 1610612736, az, 16)
	a = m.M
	b = m.StepsLeft
	aA = 1
	ce = m.G1
	if ce == aA {
		U = r
		V = C
		W = w
		X = x
		Y = aA
		goto b
	}
	g = cd
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5671(m, g)
	a = m.M
	b = m.StepsLeft
	aB = g + 12
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(cg)
	aC = g + 4
	*(*int64)(unsafe.Add(a, uint32(aC))) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	R = aB
	S = aC
	goto R
S:
	m.StepsLeft = b - 1
	ci = Fn5838(m, q)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		U = r
		V = g
		W = R
		X = S
		Y = 2
		goto b
	}
	T = ci
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = q
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(Q)
	m.G0 = A + 16
	aD = T
	goto d
v:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = aF + 16
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	if cw&32 != 0 {
		goto V
	}
	Z = aG
W:
	if d == 0 {
		goto e
	}
	if d == 0 {
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, k, Z+cy, d)
e:
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(cz)
	aH = Z
	goto w
V:
	cx = *(*int32)(unsafe.Add(a, uint32(aG)))
	Z = cx
	goto W
x:
	aa = 0
	cB = m.G1
	if cB == 2 {
		goto X
	}
	E = k
	s = L
	aI = aa
	aJ = aa
Y:
	cK = m.G1
	if cK == 2 {
		goto Z
	}
	ab = aa
aa:
	cR = m.G1
	if cR == 0 {
		goto ab
	}
	F = aI
	ad = aJ
ac:
	cT = m.G1
	aL = 0
	if base.B2i32(cT == aL)|base.B2i32(ab == aL) != 0 {
		goto ad
	}
	t = F
ae:
	cW = m.G1
	if cW == 0 {
		goto af
	}
ag:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(ab == 1) != 0 {
		goto ah
	}
ai:
	cZ = m.G1
	if cZ == 0 {
		goto aj
	}
f:
	c0 = m.G1
	if c0 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aS = 1
	da = m.G1
	if da == aS {
		bl = k
		bm = aH
		bn = aS
		goto c
	}
	aT = aR
	goto y
X:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	cH = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = cG
	s = cJ
	aI = cH
	aJ = cI
	goto Y
h:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aQ
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ad
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	aR = 0
	goto g
Z:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ab = cQ
	goto aa
ab:
	cS = m.G0
	ac = cS - 16
	m.G0 = ac
	if s != 0 {
		goto al
	}
	aK = 0
am:
	F = aK
	ad = ac
	goto ac
al:
	aK = ac + 12
	goto am
ad:
	aM = 0
	m.StepsLeft = b - 1
	cU = Fn4270(m, E, -1, F, aM, s, 7)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		aP = F
		aQ = aM
		goto h
	}
	t = cU
	goto ae
af:
	if s != 0 {
		goto f
	}
	if t != 2 {
		goto f
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5166(m, E, 25365414)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cY = m.G1
	if cY == aN {
		aP = t
		aQ = aN
		goto h
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.G0 = ad + 16
	if t == 2 {
		goto an
	}
	aO = t
ao:
	aR = aO
	goto g
an:
	aO = 1
	goto ao
z:
	ae = o + 12
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if dc == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = aU
	if af == aU {
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(af+8)))
	aV = af + 4
	de = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = 0
	m.StepsLeft = b - 1
	Fn5863(m, de, dd)
	a = m.M
	b = m.StepsLeft
i:
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + df
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dg | 1
	ag = c + 16
	ah = 0
	H = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if H <= ah {
		goto j
	}
	aW = H & 3
	aX = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aY = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if 4 <= uint32(H) {
		goto ap
	}
	a2 = ah
aq:
	a3 = a2 << 2
	ak = aY + a3
	al = a3 + aX
	a4 = aW
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5
	*(*int32)(unsafe.Add(a, uint32(al))) = a5
	a6 = 4
	a7 = a4 - 1
	if a7 != 0 {
		ak = ak + a6
		al = al + a6
		a4 = a7
		goto ar
	}
j:
	a8 = 4
	a9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a9 == 0 {
		goto as
	}
	if a8 <= a9 {
		goto at
	}
	bd = c + 24
	dh = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = 16
	m.StepsLeft = b - 1
	bf = Fn12773(m, dh, be)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf
	bg = c + 28
	di = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.StepsLeft = b - 1
	bh = Fn12773(m, di, be)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
au:
	*(*int32)(unsafe.Add(a, uint32(ag))) = a8
at:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 1
	bj = 0
av:
	if bj == 0 {
		goto aw
	}
ax:
	m.G0 = o + 16
	m.StepsLeft = b
	return aT
ap:
	I = 0
	aZ = ah
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = I + aY
	e = -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	K = I + aX
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(J+ai))) = e
	*(*int32)(unsafe.Add(a, uint32(K+ai))) = e
	a0 = 8
	*(*int32)(unsafe.Add(a, uint32(J+a0))) = e
	*(*int32)(unsafe.Add(a, uint32(K+a0))) = e
	a1 = 12
	*(*int32)(unsafe.Add(a, uint32(J+a1))) = e
	*(*int32)(unsafe.Add(a, uint32(K+a1))) = e
	aj = aZ + ai
	if H&2147483644 != aj {
		I = I + 16
		aZ = aj
		goto ay
	}
	if aW == 0 {
		goto j
	}
	a2 = aj
	goto aq
a:
	bi = c + 24
	dj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.StepsLeft = b - 1
	Fn12770(m, dj)
	a = m.M
	b = m.StepsLeft
	dk = *(*int32)(unsafe.Add(a, uint32(c+28)))
	m.StepsLeft = b - 1
	Fn12770(m, dk)
	a = m.M
	b = m.StepsLeft
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(bi))) = bo
	*(*int64)(unsafe.Add(a, uint32(ag))) = bo
	bj = -5
	goto av
as:
	ba = 16
	m.StepsLeft = b - 1
	bb = Fn12767(m, ba)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+24))) = bb
	m.StepsLeft = b - 1
	bc = Fn12767(m, ba)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bc
	if bb == 0 {
		goto a
	}
	if bc != 0 {
		goto au
	}
	goto a
aw:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if dl == 1 {
		goto az
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = dq - dr
aA:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bk
	goto ax
az:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = do
	goto aA
}
func Fn1959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, bV, bW, bX, bY, bZ, N, b0, b1, b2, b3, B, O, h, af, b4 int32
	var b5, b6, b7, b8, b9, ca, x, cb, aH, cc, cd, n, ce, P, cf, Q int32
	var cg, ag, ah, ch, ci, aI, cj, aJ, ck, ai, R, cl, C, cm, aK, cn int32
	var S, co, cp, cq, cr, cs, aj, ct, cu, cv, T, ak, aL, cw, cx, cy int32
	var cz, cA, cB, cC, aM, cD, cE, al, cF, aN, aO, cG, cH, aP, cI, cJ int32
	var cK, cL, cM, cN, cO, am, cP, cQ, cR, aQ, cS, an, cT, ao, cU, cV int32
	var cW, aR, cX, s, cY, U, cZ, c0, c1, y, c2, V, ap, aS, c3, c4 int32
	var c5, aT, g, t, k, W, c6, c7, aq, aU, aV, aW, c8, ar, c9, as int32
	var aX, aY, da, db, at, aZ, a0, a1, dc, dd, a2, z, u, A, au, a3 int32
	var a4, v, a5, a6, a7, a8, a9, de, X, D, f, df, E, dg, F, dh int32
	var G, H, di, ba, dj, Y, dk, dl, dm, dn, bb, do, Z, dp, dq, dr int32
	var ds, bc, dt, aa, du, dv, dw, dx, bd, dy, ab, dz, dA, dB, dC, be int32
	var bf, bg, bh, w, bi, bj, bk, bl, dD, dE, dF, dG, dH, bm, c, d int32
	var e, dI, bn, dJ, bo, dK, bp, dL, bq, dM, br, dN, bs, dO, bt, dP int32
	var bu, dQ, bv, dR, bw, dS, bx, dT, by, dU, bz, dV, bA, dW, bB, dX int32
	var bC, dY, bD, dZ, bE, d0, bF, d1, av, aw, ac, ax, i, bG, d2, o int32
	var l, d3, j, bH, d4, d5, bI, d6, d7, bJ, d8, d9, bK, ea, eb, bL int32
	var ec, ed, bM, ee, ef, bN, bO, eg, eh, bP, bQ, ay, ad, p, q, ei int32
	var ej, az, ek, bR, el, aA, em, en, aB, eo, ep, aC, eq, er, aD, es int32
	var et, aE, eu, ev, r, bS, bT, bU, aF, ew, I, J, K, L, ex, ey int32
	var ez, eA, eB, eC, ae, eD, eE, eF int32
	aG = 0
	bV = m.G1
	if bV == 2 {
		goto i
	}
	B = l0
	O = l1
	h = l2
	af = aG
j:
	b4 = m.G1
	if b4 == 2 {
		goto k
	}
	x = aG
l:
	cb = m.G1
	aH = 0
	if base.B2i32(cb == aH)|base.B2i32(x == aH) != 0 {
		goto m
	}
	n = O
n:
	ce = m.G1
	if ce != 0 {
		goto o
	}
	P = base.B2i32(0 <= n)
p:
	cf = m.G1
	if cf == 0 {
		goto q
	}
	ag = B
	ah = P
r:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(x == 1) != 0 {
		goto s
	}
	aJ = ag
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	ai = aJ
	R = ah
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	C = ai
x:
	cm = m.G1
	if C != 0 {
		goto y
	}
	aK = 1
z:
	if aK != 0 {
		goto A
	}
	ao = C
B:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(x == 3) != 0 {
		goto C
	}
	aR = ao
D:
	cX = m.G1
	if cX == 0 {
		goto E
	}
	s = aR
F:
	cY = m.G1
	if cY != 0 {
		goto G
	}
	U = 2
H:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(x == 4) != 0 {
		goto I
	}
	y = h
J:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	bU = U
L:
	aF = bU
d:
	ew = m.G1
	if ew == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(N)))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	B = b0
	O = b3
	h = b1
	af = b2
	goto j
b:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = L
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = I
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = K
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
	m.StepsLeft = b
	return 0
k:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	x = ca
	goto l
m:
	m.StepsLeft = b - 1
	cc = Fn1991(m, B, O, h)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		I = B
		J = O
		K = af
		L = 0
		goto b
	}
	n = cc
	goto n
o:
	P = af
	goto p
q:
	if P != 0 {
		ai = B
		R = P
		goto v
	}
	Q = 2
	cg = base.B2i32(h == Q)
	if h == Q {
		aF = Q
		goto d
	}
	ag = cg
	ah = Q
	goto r
s:
	m.StepsLeft = b - 1
	ci = Fn9557(m, h, 0)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cj = m.G1
	if cj == aI {
		I = ag
		J = n
		K = ah
		L = aI
		goto b
	}
	aJ = ci
	goto t
u:
	m.StepsLeft = b
	return 2
w:
	if n != 0 {
		s = ai
		goto F
	}
	C = base.B2i32(h != 2)
	goto x
y:
	aK = cm
	goto z
A:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(x == 2) != 0 {
		goto N
	}
	an = C
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	ao = an
	goto B
N:
	S = 0
	co = m.G1
	if co == 2 {
		goto Q
	}
	T = S
	ak = S
	aL = S
R:
	cw = m.G1
	if cw == 2 {
		goto S
	}
	aM = S
T:
	cD = m.G1
	if cD == 0 {
		goto U
	}
	al = aL
V:
	cF = m.G1
	aN = 0
	if base.B2i32(cF == aN)|base.B2i32(aM == aN) != 0 {
		goto W
	}
	aP = T
X:
	cI = m.G1
	if cI == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G1
	if cS == 1 {
		I = C
		J = n
		K = R
		L = 2
		goto b
	}
	an = aQ
	goto O
Q:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 12
	cs = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	cu = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	T = ct
	ak = cu
	aL = cv
	goto R
Z:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aO
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(am))) = T
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = al
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 12
	aQ = 0
	goto e
S:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aM = cC
	goto T
U:
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	al = cE
	goto V
W:
	aO = 0
	m.StepsLeft = b - 1
	cG = Fn9585(m, al, T, ak, aO)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto Z
	}
	aP = cG
	goto X
Y:
	aQ = aP
	goto e
P:
	m.StepsLeft = b
	return an
C:
	m.StepsLeft = b - 1
	cV = Fn9557(m, h, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		I = ao
		J = n
		K = R
		L = 3
		goto b
	}
	aR = cV
	goto D
E:
	m.StepsLeft = b
	return h
G:
	U = R
	goto H
I:
	m.StepsLeft = b - 1
	c0 = Fn1960(m, s, n, h)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		I = s
		J = n
		K = U
		L = 4
		goto b
	}
	y = c0
	goto J
K:
	if y == 2 {
		aF = U
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)+124))
	ap = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ap <= V {
		goto aa
	}
	aS = y + 16
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+112))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if c4&32 != 0 {
		goto ab
	}
	aT = aS
ac:
	g = aT + V
	t = ap - V
	k = 0
	if g == k {
		goto ad
	}
	W = c3 ^ -1
	if 23 <= uint32(t) {
		goto ae
	}
	av = W
	aw = g
	ac = t
af:
	if 8 <= uint32(ac) {
		goto ag
	}
	ad = av
	p = aw
	q = ac
ah:
	if q == 0 {
		r = ad
		goto a
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ej = *(*int32)(unsafe.Add(a, uint32((ei^ad)&255<<2)+uint32(_consts[6])))
	az = ej ^ int32(uint32(ad)>>8)
	if q == 1 {
		r = az
		goto a
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	bR = 2
	el = *(*int32)(unsafe.Add(a, uint32((ek^az)&255<<(uint(bR)%32))+uint32(_consts[6])))
	aA = el ^ int32(uint32(az)>>8)
	if q == bR {
		r = aA
		goto a
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	en = *(*int32)(unsafe.Add(a, uint32((em^aA)&255<<2)+uint32(_consts[6])))
	aB = en ^ int32(uint32(aA)>>8)
	if q == 3 {
		r = aB
		goto a
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	ep = *(*int32)(unsafe.Add(a, uint32((eo^aB)&255<<2)+uint32(_consts[6])))
	aC = ep ^ int32(uint32(aB)>>8)
	if q == 4 {
		r = aC
		goto a
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	er = *(*int32)(unsafe.Add(a, uint32((eq^aC)&255<<2)+uint32(_consts[6])))
	aD = er ^ int32(uint32(aC)>>8)
	if q == 5 {
		r = aD
		goto a
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	et = *(*int32)(unsafe.Add(a, uint32((es^aD)&255<<2)+uint32(_consts[6])))
	aE = et ^ int32(uint32(aD)>>8)
	if q == 6 {
		r = aE
		goto a
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	ev = *(*int32)(unsafe.Add(a, uint32((eu^aE)&255<<2)+uint32(_consts[6])))
	r = ev ^ int32(uint32(aE)>>8)
a:
	bS = r ^ -1
ai:
	*(*int32)(unsafe.Add(a, uint32(s)+112)) = bS
	bT = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(s)+124)) = bT
	bU = y
	goto L
aa:
	bT = V - ap
	goto aj
ab:
	c5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = c5
	goto ac
ad:
	bS = 0
	goto ai
ae:
	if g&3 == 0 {
		z = W
		u = g
		A = t
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c7 = *(*int32)(unsafe.Add(a, uint32((c6^W)&255<<2)+uint32(_consts[6])))
	aq = c7 ^ int32(uint32(W)>>8)
	aU = 1
	aV = g + aU
	aW = t - aU
	if aW == 0 {
		goto f
	}
	if aV&3 == 0 {
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ar = 2
	c9 = *(*int32)(unsafe.Add(a, uint32((c8^aq)&255<<(uint(ar)%32))+uint32(_consts[6])))
	as = c9 ^ int32(uint32(aq)>>8)
	aX = g + ar
	aY = t - ar
	if aY == 0 {
		goto g
	}
	if aX&3 == 0 {
		goto g
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	db = *(*int32)(unsafe.Add(a, uint32((da^as)&255<<2)+uint32(_consts[6])))
	at = db ^ int32(uint32(as)>>8)
	aZ = 3
	a0 = g + aZ
	a1 = t - aZ
	if a1 == 0 {
		goto h
	}
	if a0&3 == 0 {
		goto h
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	dd = *(*int32)(unsafe.Add(a, uint32((dc^at)&255<<2)+uint32(_consts[6])))
	a2 = 4
	z = dd ^ int32(uint32(at)>>8)
	u = g + a2
	A = t - a2
c:
	au = base.I32_div_u_s(A, int32(20))
	a3 = au - 1
	if a3 == 0 {
		goto ak
	}
	a4 = z
	v = u
	a5 = k
	a6 = k
	a7 = k
	a8 = k
	a9 = a3
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(v)))
	X = de ^ a4
	D = 22
	f = 1020
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(D)%32))&f)+uint32(_consts[7])))
	E = 14
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(E)%32))&f)+uint32(_consts[8])))
	F = 6
	dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(F)%32))&f)+uint32(_consts[9])))
	G = 255
	H = 2
	di = *(*int32)(unsafe.Add(a, uint32(X&G<<(uint(H)%32))+uint32(_consts[10])))
	ba = df ^ (dg ^ (dh ^ di))
	dj = *(*int32)(unsafe.Add(a, uint32(v+16)))
	Y = dj ^ a8
	dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(D)%32))&f)+uint32(_consts[7])))
	dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(E)%32))&f)+uint32(_consts[8])))
	dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(F)%32))&f)+uint32(_consts[9])))
	dn = *(*int32)(unsafe.Add(a, uint32(Y&G<<(uint(H)%32))+uint32(_consts[10])))
	bb = dk ^ (dl ^ (dm ^ dn))
	do = *(*int32)(unsafe.Add(a, uint32(v+12)))
	Z = do ^ a7
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(D)%32))&f)+uint32(_consts[7])))
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(E)%32))&f)+uint32(_consts[8])))
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(F)%32))&f)+uint32(_consts[9])))
	ds = *(*int32)(unsafe.Add(a, uint32(Z&G<<(uint(H)%32))+uint32(_consts[10])))
	bc = dp ^ (dq ^ (dr ^ ds))
	dt = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aa = dt ^ a5
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(D)%32))&f)+uint32(_consts[7])))
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(E)%32))&f)+uint32(_consts[8])))
	dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(F)%32))&f)+uint32(_consts[9])))
	dx = *(*int32)(unsafe.Add(a, uint32(aa&G<<(uint(H)%32))+uint32(_consts[10])))
	bd = du ^ (dv ^ (dw ^ dx))
	dy = *(*int32)(unsafe.Add(a, uint32(v+4)))
	ab = dy ^ a6
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(D)%32))&f)+uint32(_consts[7])))
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(E)%32))&f)+uint32(_consts[8])))
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(F)%32))&f)+uint32(_consts[9])))
	dC = *(*int32)(unsafe.Add(a, uint32(ab&G<<(uint(H)%32))+uint32(_consts[10])))
	be = dz ^ (dA ^ (dB ^ dC))
	bf = a9 - 1
	if bf != 0 {
		a4 = ba
		v = v + 20
		a5 = bd
		a6 = be
		a7 = bc
		a8 = bb
		a9 = bf
		goto al
	}
	bg = 20
	bh = ba
	w = u + au*bg - bg
	bi = bd
	bj = be
	bk = bc
	bl = bb
am:
	dD = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(w)))
	bm = dH ^ bh
	c = 8
	d = 255
	e = 2
	dI = *(*int32)(unsafe.Add(a, uint32(bm&d<<(uint(e)%32))+uint32(_consts[6])))
	bn = int32(uint32(bm)>>(uint(c)%32)) ^ dI
	dJ = *(*int32)(unsafe.Add(a, uint32(bn&d<<(uint(e)%32))+uint32(_consts[6])))
	bo = int32(uint32(bn)>>(uint(c)%32)) ^ dJ
	dK = *(*int32)(unsafe.Add(a, uint32(bo&d<<(uint(e)%32))+uint32(_consts[6])))
	bp = int32(uint32(bo)>>(uint(c)%32)) ^ dK
	dL = *(*int32)(unsafe.Add(a, uint32(bp&d<<(uint(e)%32))+uint32(_consts[6])))
	bq = dG ^ (dL ^ bj) ^ int32(uint32(bp)>>(uint(c)%32))
	dM = *(*int32)(unsafe.Add(a, uint32(bq&d<<(uint(e)%32))+uint32(_consts[6])))
	br = int32(uint32(bq)>>(uint(c)%32)) ^ dM
	dN = *(*int32)(unsafe.Add(a, uint32(br&d<<(uint(e)%32))+uint32(_consts[6])))
	bs = int32(uint32(br)>>(uint(c)%32)) ^ dN
	dO = *(*int32)(unsafe.Add(a, uint32(bs&d<<(uint(e)%32))+uint32(_consts[6])))
	bt = int32(uint32(bs)>>(uint(c)%32)) ^ dO
	dP = *(*int32)(unsafe.Add(a, uint32(bt&d<<(uint(e)%32))+uint32(_consts[6])))
	bu = dF ^ (dP ^ bi) ^ int32(uint32(bt)>>(uint(c)%32))
	dQ = *(*int32)(unsafe.Add(a, uint32(bu&d<<(uint(e)%32))+uint32(_consts[6])))
	bv = int32(uint32(bu)>>(uint(c)%32)) ^ dQ
	dR = *(*int32)(unsafe.Add(a, uint32(bv&d<<(uint(e)%32))+uint32(_consts[6])))
	bw = int32(uint32(bv)>>(uint(c)%32)) ^ dR
	dS = *(*int32)(unsafe.Add(a, uint32(bw&d<<(uint(e)%32))+uint32(_consts[6])))
	bx = int32(uint32(bw)>>(uint(c)%32)) ^ dS
	dT = *(*int32)(unsafe.Add(a, uint32(bx&d<<(uint(e)%32))+uint32(_consts[6])))
	by = dE ^ (dT ^ bk) ^ int32(uint32(bx)>>(uint(c)%32))
	dU = *(*int32)(unsafe.Add(a, uint32(by&d<<(uint(e)%32))+uint32(_consts[6])))
	bz = int32(uint32(by)>>(uint(c)%32)) ^ dU
	dV = *(*int32)(unsafe.Add(a, uint32(bz&d<<(uint(e)%32))+uint32(_consts[6])))
	bA = int32(uint32(bz)>>(uint(c)%32)) ^ dV
	dW = *(*int32)(unsafe.Add(a, uint32(bA&d<<(uint(e)%32))+uint32(_consts[6])))
	bB = int32(uint32(bA)>>(uint(c)%32)) ^ dW
	dX = *(*int32)(unsafe.Add(a, uint32(bB&d<<(uint(e)%32))+uint32(_consts[6])))
	bC = dD ^ (dX ^ bl) ^ int32(uint32(bB)>>(uint(c)%32))
	dY = *(*int32)(unsafe.Add(a, uint32(bC&d<<(uint(e)%32))+uint32(_consts[6])))
	bD = int32(uint32(bC)>>(uint(c)%32)) ^ dY
	dZ = *(*int32)(unsafe.Add(a, uint32(bD&d<<(uint(e)%32))+uint32(_consts[6])))
	bE = int32(uint32(bD)>>(uint(c)%32)) ^ dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(bE&d<<(uint(e)%32))+uint32(_consts[6])))
	bF = int32(uint32(bE)>>(uint(c)%32)) ^ d0
	d1 = *(*int32)(unsafe.Add(a, uint32(bF&d<<(uint(e)%32))+uint32(_consts[6])))
	av = int32(uint32(bF)>>(uint(c)%32)) ^ d1
	aw = w + 20
	ac = A + au*-20
	goto af
f:
	z = aq
	u = aV
	A = aW
	goto c
g:
	z = as
	u = aX
	A = aY
	goto c
h:
	z = at
	u = a0
	A = a1
	goto c
ak:
	bh = z
	w = u
	bi = k
	bj = k
	bk = k
	bl = k
	goto am
ag:
	ax = av
	i = aw
	bG = ac
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	o = 255
	l = 2
	d3 = *(*int32)(unsafe.Add(a, uint32((d2^ax)&o<<(uint(l)%32))+uint32(_consts[6])))
	j = 8
	bH = d3 ^ int32(uint32(ax)>>(uint(j)%32))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	d5 = *(*int32)(unsafe.Add(a, uint32((d4^bH)&o<<(uint(l)%32))+uint32(_consts[6])))
	bI = int32(uint32(bH)>>(uint(j)%32)) ^ d5
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	d7 = *(*int32)(unsafe.Add(a, uint32((d6^bI)&o<<(uint(l)%32))+uint32(_consts[6])))
	bJ = int32(uint32(bI)>>(uint(j)%32)) ^ d7
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	d9 = *(*int32)(unsafe.Add(a, uint32((d8^bJ)&o<<(uint(l)%32))+uint32(_consts[6])))
	bK = int32(uint32(bJ)>>(uint(j)%32)) ^ d9
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	eb = *(*int32)(unsafe.Add(a, uint32((ea^bK)&o<<(uint(l)%32))+uint32(_consts[6])))
	bL = int32(uint32(bK)>>(uint(j)%32)) ^ eb
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	ed = *(*int32)(unsafe.Add(a, uint32((ec^bL)&o<<(uint(l)%32))+uint32(_consts[6])))
	bM = int32(uint32(bL)>>(uint(j)%32)) ^ ed
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	ef = *(*int32)(unsafe.Add(a, uint32((ee^bM)&o<<(uint(l)%32))+uint32(_consts[6])))
	bN = int32(uint32(bM)>>(uint(j)%32)) ^ ef
	bO = 7
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(i+bO))))
	eh = *(*int32)(unsafe.Add(a, uint32((eg^bN)&o<<(uint(l)%32))+uint32(_consts[6])))
	bP = int32(uint32(bN)>>(uint(j)%32)) ^ eh
	bQ = i + j
	ay = bG - j
	if uint32(bO) < uint32(ay) {
		ax = bP
		i = bQ
		bG = ay
		goto an
	}
	ad = bP
	p = bQ
	q = ay
	goto ah
M:
	m.StepsLeft = b
	return aF
}
func Fn2021(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ay, az, aA, aB, aC, l, aD, aE, aF, aG, aH, d, W, f, I int32
	var g, aI, aJ, aK, aL, aM, aN, aO, h, aP, aQ, w, aR, X, aS, aT int32
	var aU, aV, aW, Y, aX, aY, x, J, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var Z, a7, a8, aa, a9, ba, bb, bc, bd, be, bf, ab, bg, bh, bi, ac int32
	var bj, K, bk, ad, y, e, bl, ae, af, bm, ag, ah, z, L, i, bn int32
	var A, N, O, bo, ai, bp, bq, B, br, aj, ak, C, al, am, an, D int32
	var P, bs, Q, bt, bu, bv, bw, bx, R, by, bz, bA, c, ao, ap, bB int32
	var bC, bD, bE, bF, bG, bH, aq, bI, bJ, ar, S, E, bK, bL, bM, as int32
	var bN, bO, F, T, bP, bQ, bR, bS, bT, bU, bV, bW, bX, U, bY, bZ int32
	var b0, b1, b2, j, G, n, o, b3, b4, H, b5, b6, b7, at, au, av int32
	var aw, b8, b9, V, ca, cb, cc, p, q, r, s, t, u, cd, ce, cf int32
	var cg, ch, ci, v, cj, ck, cl int32
	var ax int64
	k = 0
	ay = m.G1
	if ay == 2 {
		goto e
	}
	d = l0
	W = k
	f = k
	I = k
	g = k
f:
	aI = m.G1
	if aI == 2 {
		goto g
	}
	h = k
h:
	aP = m.G1
	if aP == 0 {
		goto i
	}
	w = W
j:
	aR = m.G1
	X = 0
	if base.B2i32(aR == X)|base.B2i32(h == X) != 0 {
		goto k
	}
	K = w
l:
	bk = m.G1
	if bk == 0 {
		goto m
	}
	y = K
	e = I
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	z = y
	L = f
	i = g
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	O = L
r:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	bq = m.G1
	if bq == 0 {
		goto u
	}
	B = O
v:
	br = m.G1
	if br == 0 {
		goto w
	}
	D = d
	P = z
x:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	b2 = m.G1
	if b2 == 0 {
		goto A
	}
	j = D
	G = P
	n = B
	o = i
b:
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	H = G
C:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	b7 = m.G1
	if b7 == 0 {
		goto F
	}
	at = j
	au = H
	av = n
	aw = o
G:
	b8 = m.G1
	if b8 == 0 {
		goto H
	}
	V = at
I:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	cc = m.G1
	if cc == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = aD
	W = aH
	f = aE
	I = aF
	g = aG
	goto f
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = u
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(v))) = p
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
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
	h = aO
	goto h
i:
	aQ = *(*int32)(unsafe.Add(a, _consts[11]))
	w = aQ
	goto j
k:
	aS = m.G1
	if aS == 2 {
		goto M
	}
	x = d
	J = w
N:
	aZ = m.G1
	a0 = m.G1
	if a0 == 2 {
		goto O
	}
	Z = 0
P:
	if base.B2i32(aZ == 0)|base.B2i32(Z == 0) != 0 {
		goto Q
	}
	aa = x
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bj = m.G1
	if bj == 1 {
		p = d
		q = w
		r = f
		s = I
		t = g
		u = 0
		goto a
	}
	K = ac
	goto l
M:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 8
	aW = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	aY = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	x = aX
	J = aY
	goto N
T:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = x
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = J
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 8
	ac = 0
	goto c
O:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	Z = a6
	goto P
Q:
	m.StepsLeft = b - 1
	a7 = Fn10723(m, x, J, 2)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto T
	}
	aa = a7
	goto R
S:
	ac = aa
	goto c
m:
	if K&-3 != 0 {
		goto U
	}
	ad = 27717828
V:
	y = base.B2i32(d == 0)
	e = ad
	goto n
U:
	ad = 27717764
	goto V
o:
	if y != 0 {
		j = d
		G = y
		n = f
		o = g
		goto b
	}
	ae = d & 3
	if ae != 0 {
		j = d
		G = ae
		n = f
		o = g
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = base.B2i32(af&31 != 12)
	if af&31 != 12 {
		j = d
		G = bm
		n = f
		o = g
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = ag & -2
	z = ah
	L = ah
	i = ag
	goto p
q:
	A = L
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == e {
		B = A
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if N != 0 {
		A = N
		goto W
	}
	O = N
	goto r
s:
	m.StepsLeft = b - 1
	Fn5139(m, z, e)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bp = m.G1
	if bp == ai {
		p = d
		q = z
		r = O
		s = e
		t = i
		u = ai
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aj = d + 20
	ak = i & 1
	if ak == 0 {
		goto X
	}
	am = aj
	an = ak
Y:
	D = am
	P = an
	goto x
X:
	C = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = base.B2i32(C == 0)
	if C == 0 {
		at = C
		au = al
		av = B
		aw = i
		goto G
	}
	am = C
	an = al
	goto Y
y:
	Q = 0
	bt = m.G1
	if bt == 2 {
		goto Z
	}
	c = D
	ao = Q
	ap = Q
aa:
	bB = m.G1
	if bB == 2 {
		goto ab
	}
	aq = Q
ac:
	bI = m.G1
	if bI == 0 {
		goto ad
	}
	ar = ao
	S = ap
ae:
	E = ar
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = m.G1
	if bK == 0 {
		goto ag
	}
ah:
	bM = m.G1
	as = 0
	if base.B2i32(bM == as)|base.B2i32(aq == as) != 0 {
		goto ai
	}
aj:
	bO = m.G1
	if bO == 0 {
		goto ak
	}
al:
	bR = m.G1
	if bR == 0 {
		goto am
	}
d:
	b1 = m.G1
	if b1 == 1 {
		p = D
		q = P
		r = B
		s = e
		t = i
		u = 2
		goto a
	}
	goto z
Z:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 12
	bx = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(R)))
	bz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c = by
	ao = bz
	ap = bA
	goto aa
an:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(U))) = c
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	goto d
ab:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	aq = bH
	goto ac
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ar = bJ
	S = c + 8
	goto ae
ag:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bL == E+8 {
		goto ao
	}
ap:
	goto ah
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto ap
ai:
	m.StepsLeft = b - 1
	Fn1998(m, E)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto an
	}
	goto aj
ak:
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if F == S {
		goto al
	}
	T = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	E = T
	goto af
am:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ax
	goto d
A:
	m.StepsLeft = b
	return 2
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	H = b4
	goto C
D:
	m.StepsLeft = b - 1
	Fn5140(m, j, H)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		p = j
		q = H
		r = n
		s = e
		t = o
		u = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	b9 = *(*int32)(unsafe.Add(a, _consts[3]))
	V = b9
	goto I
J:
	m.StepsLeft = b - 1
	Fn5099(m, V, 25186900, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		p = V
		q = au
		r = av
		s = e
		t = aw
		u = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2177(m *base.Module, l0 int32) int32 {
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
	aB = Fn2181(m, c)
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
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	E = aV
	goto O
P:
	m.StepsLeft = b - 1
	aX = Fn4026(m, E, x)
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
	bh = Fn2195(m, z)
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
	bk = Fn4046(m, f, A)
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
	bo = *(*int32)(unsafe.Add(a, _consts[13]))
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
	br = Fn10027(m, 25223315, ag)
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
	*(*int32)(unsafe.Add(a, _consts[13])) = H
	goto W
G:
	m.StepsLeft = b - 1
	bv = Fn11104(m, e, I, f)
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
func Fn2351(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, ap, aq, ar, as, at, i, au, av, aw, ax, d, j, O, P, ay int32
	var az, aA, aB, aC, aD, aE, x, aF, n, o, aG, p, aH, Q, R, q int32
	var y, aI, S, aJ, z, e, A, aK, B, T, U, V, f, aL, aM, W int32
	var k, aN, aO, aP, aQ, g, C, X, aR, aS, aT, r, s, aU, D, aV int32
	var E, aW, F, aX, aY, aZ, a0, a1, Y, a2, a3, b, t, a4, a5, a6 int32
	var a7, a8, a9, ba, Z, bb, bc, u, aa, bd, be, ab, v, bf, ac, bg int32
	var G, H, I, bh, ad, bi, bj, ae, bk, bl, bm, bn, bo, bp, bq, br int32
	var af, bs, bt, bu, J, ag, bv, ah, ai, bw, bx, aj, ak, al, am, by int32
	var bz, bA, bB, bC, bD, l, bE, bF, bG int32
	var bH, K, bI, an, bJ, h, L, ao int64
	var N float64
	_ = aQ
	w = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	d = l0
	j = l1
	O = w
	P = w
	K = 0
h:
	ay = m.G1
	if ay == 2 {
		goto i
	}
	x = w
j:
	aF = m.G1
	if aF == 0 {
		goto k
	}
	n = O
	o = P
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	q = j
	y = o
n:
	aI = m.G1
	S = 0
	if base.B2i32(aI == S)|base.B2i32(x == S) != 0 {
		goto o
	}
p:
	z = q
	e = n
	A = y
c:
	aK = m.G1
	if aK == 0 {
		goto q
	}
	C = z
	X = A
	L = K
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	r = e
	s = X
t:
	aU = m.G1
	if aU|s == 0 {
		goto u
	}
	E = C
v:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(x == 1) != 0 {
		goto w
	}
	ah = E
x:
	ai = ah
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
d:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int64)(unsafe.Add(a, uint32(i)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = au
	j = ax
	O = av
	P = aw
	K = bH
	goto h
e:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = am
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = al
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ao
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	m.StepsLeft = c
	return 0
i:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = aE
	goto j
k:
	n = 27723240
	o = base.B2i32(d == 0)
	goto l
m:
	if o != 0 {
		z = j
		e = n
		A = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if p == 0 {
		goto B
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+144)))
	if !(uint32(aH) <= uint32(j)) {
		Q = j * 40
		z = Q
		e = p + Q
		A = p
		goto c
	}
B:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = 25
	q = R
	y = p
	goto n
o:
	m.StepsLeft = c - 1
	Fn2370(m, q, 25)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		aj = q
		ak = n
		al = y
		ao = K
		am = 0
		goto e
	}
	goto p
q:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	T = 0
	U = base.B2i32(B&36 == T)
	if U == T {
		goto C
	}
	V = 0
	f = base.B2i32(B&8 == V)
	if f == V {
		goto D
	}
	an = 0
	if B&18 == 0 {
		g = f
		h = an
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aL == 0 {
		g = f
		h = an
		goto a
	}
	aM = m.G0
	W = 16
	k = aM - W
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	m.StepsLeft = c - 1
	aQ = Fn2511(m, aN, k+8, aO, aP)
	a = m.M
	c = m.StepsLeft
	bJ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	m.G0 = k + W
	g = f
	h = bJ
a:
	C = base.B2i32(d == 0)
	X = g
	L = h
	goto r
C:
	bI = *(*int64)(unsafe.Add(a, uint32(e)))
	g = U
	h = bI
	goto a
D:
	N = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(N, float64(-9.223372036854775e+18)) != 0 {
		goto E
	}
	if base.F64_gt(N, float64(9.223372036854775e+18)) != 0 {
		goto F
	}
	g = f
	h = base.I64_trunc_sat_f64_s(N)
	goto a
E:
	g = f
	h = int64(-9223372036854775807 - 1)
	goto a
F:
	g = f
	h = 9223372036854775807
	goto a
s:
	if C != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aT
	s = aS
	goto t
u:
	D = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	if aV == D {
		ai = D
		goto y
	}
	E = D
	goto v
w:
	F = 0
	aX = m.G1
	if aX == 2 {
		goto G
	}
	b = r
	t = s
H:
	a4 = m.G1
	if a4 == 2 {
		goto I
	}
	Z = F
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	u = F
	aa = F
L:
	bd = m.G1
	if bd == 0 {
		goto M
	}
	I = t
N:
	bh = m.G1
	ad = 0
	if base.B2i32(bh == ad)|base.B2i32(Z == ad) != 0 {
		goto O
	}
P:
	bj = m.G1
	if bj == 0 {
		goto Q
	}
	ae = I
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ag = 1
	bv = m.G1
	if bv == ag {
		aj = E
		ak = r
		al = s
		ao = L
		am = ag
		goto e
	}
	ah = J
	goto x
G:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b = a2
	t = a3
	goto H
T:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(af))) = b
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = I
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	J = 0
	goto b
I:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	Z = ba
	goto J
K:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	u = bc
	aa = base.B2i32(t == 3082)
	goto L
M:
	if aa|u&255 == 0 {
		ae = t
		goto R
	}
	be = base.B2i32(u&255 == 0)
	if u&255 == 0 {
		H = be
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ab != 0 {
		H = ab
		goto f
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(v)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ac = bf - 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ac
	if ac == v {
		goto U
	}
	G = v
V:
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(G)
	H = G
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 7
	I = H
	goto N
U:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	G = bg
	goto V
O:
	m.StepsLeft = c - 1
	Fn2370(m, b, 7)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto T
	}
	goto P
Q:
	J = 7
	goto b
S:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	J = ae & bl
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ai
	goto d
A:
	m.StepsLeft = c
	return L
}
func Fn2354(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, ap, aq, ar, as, at, i, au, av, aw, ax, d, j, O, P, ay int32
	var az, aA, aB, aC, aD, aE, x, aF, n, o, aG, p, aH, Q, R, q int32
	var y, aI, S, aJ, z, e, A, aK, B, T, U, V, f, aL, aM, W int32
	var k, aN, aO, aP, aQ, g, C, X, aR, aS, aT, r, s, aU, D, aV int32
	var E, aW, F, aX, aY, aZ, a0, a1, Y, a2, a3, b, t, a4, a5, a6 int32
	var a7, a8, a9, ba, Z, bb, bc, u, aa, bd, be, ab, v, bf, ac, bg int32
	var G, H, I, bh, ad, bi, bj, ae, bk, bl, bm, bn, bo, bp, bq, br int32
	var af, bs, bt, bu, J, ag, bv, ah, ai, bw, bx, aj, ak, al, am, by int32
	var bz, bA, bB, bC, bD, l, bE, bF, bG int32
	var bH, K, bI, an, bJ, h, L, ao int64
	var N float64
	_ = aQ
	w = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	d = l0
	j = l1
	O = w
	P = w
	K = 0
h:
	ay = m.G1
	if ay == 2 {
		goto i
	}
	x = w
j:
	aF = m.G1
	if aF == 0 {
		goto k
	}
	n = O
	o = P
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	q = j
	y = o
n:
	aI = m.G1
	S = 0
	if base.B2i32(aI == S)|base.B2i32(x == S) != 0 {
		goto o
	}
p:
	z = q
	e = n
	A = y
c:
	aK = m.G1
	if aK == 0 {
		goto q
	}
	C = z
	X = A
	L = K
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	r = e
	s = X
t:
	aU = m.G1
	if aU|s == 0 {
		goto u
	}
	E = C
v:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(x == 1) != 0 {
		goto w
	}
	ah = E
x:
	ai = ah
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
d:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int64)(unsafe.Add(a, uint32(i)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = au
	j = ax
	O = av
	P = aw
	K = bH
	goto h
e:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = am
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = al
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ao
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	m.StepsLeft = c
	return 0
i:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = aE
	goto j
k:
	n = 27723240
	o = base.B2i32(d == 0)
	goto l
m:
	if o != 0 {
		z = j
		e = n
		A = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if p == 0 {
		goto B
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+144)))
	if !(uint32(aH) <= uint32(j)) {
		Q = j * 40
		z = Q
		e = p + Q
		A = p
		goto c
	}
B:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = 25
	q = R
	y = p
	goto n
o:
	m.StepsLeft = c - 1
	Fn2370(m, q, 25)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		aj = q
		ak = n
		al = y
		ao = K
		am = 0
		goto e
	}
	goto p
q:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	T = 0
	U = base.B2i32(B&36 == T)
	if U == T {
		goto C
	}
	V = 0
	f = base.B2i32(B&8 == V)
	if f == V {
		goto D
	}
	an = 0
	if B&18 == 0 {
		g = f
		h = an
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aL == 0 {
		g = f
		h = an
		goto a
	}
	aM = m.G0
	W = 16
	k = aM - W
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	m.StepsLeft = c - 1
	aQ = Fn2511(m, aN, k+8, aO, aP)
	a = m.M
	c = m.StepsLeft
	bJ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	m.G0 = k + W
	g = f
	h = bJ
a:
	C = base.B2i32(d == 0)
	X = g
	L = h
	goto r
C:
	bI = *(*int64)(unsafe.Add(a, uint32(e)))
	g = U
	h = bI
	goto a
D:
	N = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(N, float64(-9.223372036854775e+18)) != 0 {
		goto E
	}
	if base.F64_gt(N, float64(9.223372036854775e+18)) != 0 {
		goto F
	}
	g = f
	h = base.I64_trunc_sat_f64_s(N)
	goto a
E:
	g = f
	h = int64(-9223372036854775807 - 1)
	goto a
F:
	g = f
	h = 9223372036854775807
	goto a
s:
	if C != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aT
	s = aS
	goto t
u:
	D = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	if aV == D {
		ai = D
		goto y
	}
	E = D
	goto v
w:
	F = 0
	aX = m.G1
	if aX == 2 {
		goto G
	}
	b = r
	t = s
H:
	a4 = m.G1
	if a4 == 2 {
		goto I
	}
	Z = F
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	u = F
	aa = F
L:
	bd = m.G1
	if bd == 0 {
		goto M
	}
	I = t
N:
	bh = m.G1
	ad = 0
	if base.B2i32(bh == ad)|base.B2i32(Z == ad) != 0 {
		goto O
	}
P:
	bj = m.G1
	if bj == 0 {
		goto Q
	}
	ae = I
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ag = 1
	bv = m.G1
	if bv == ag {
		aj = E
		ak = r
		al = s
		ao = L
		am = ag
		goto e
	}
	ah = J
	goto x
G:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b = a2
	t = a3
	goto H
T:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(af))) = b
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = I
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	J = 0
	goto b
I:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	Z = ba
	goto J
K:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	u = bc
	aa = base.B2i32(t == 3082)
	goto L
M:
	if aa|u&255 == 0 {
		ae = t
		goto R
	}
	be = base.B2i32(u&255 == 0)
	if u&255 == 0 {
		H = be
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ab != 0 {
		H = ab
		goto f
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(v)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ac = bf - 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ac
	if ac == v {
		goto U
	}
	G = v
V:
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(G)
	H = G
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 7
	I = H
	goto N
U:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	G = bg
	goto V
O:
	m.StepsLeft = c - 1
	Fn2370(m, b, 7)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto T
	}
	goto P
Q:
	J = 7
	goto b
S:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	J = ae & bl
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ai
	goto d
A:
	m.StepsLeft = c
	return base.I32_wrap_i64(L)
}
func Fn2356(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Z, aa, ab, ac, ad, o, ae, af, ag, ah, d, G, H, I, ai int32
	var aj, ak, al, am, an, ao, e, ap, aq, J, f, ar, K, p, k, as int32
	var l, at, L, w, au, N, av, aw, ax, O, ay, g, az, aA, aB, x int32
	var aC, y, aD, z, aE, aF, aG, aH, aI, P, aJ, aK, c, q, aL, aM int32
	var aN, aO, aP, aQ, aR, Q, aS, aT, r, R, aU, aV, S, s, aW, T int32
	var aX, A, B, C, aY, U, aZ, a0, V, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, W, a9, ba, bb, D, bc, X, t, bd, be, bf, Y, E, bg, u int32
	var bh, bi, bj, bk, bl, F, bm, h, i, j, bn, bo, bp, bq, br, bs int32
	var v, bt, bu, bv int32
	var bw int64
	n = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	d = l0
	G = n
	H = n
	I = n
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	e = n
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	f = H
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	p = G
	k = I
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	l = p
n:
	at = m.G1
	if l != 0 {
		goto o
	}
	L = 1
p:
	w = 0
	au = m.G1
	if base.B2i32(au == w)|base.B2i32(e == w) != 0 {
		goto q
	}
	N = w
r:
	if N != 0 {
		goto s
	}
t:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	g = l
v:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	aB = m.G1
	if aB|g == 0 {
		goto y
	}
	y = d
z:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	X = y
B:
	t = X
C:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
E:
	bf = m.G1
	if bf == 0 {
		F = t
		goto c
	}
	Y = t
	E = g
F:
	bg = m.G1
	if bg != 0 {
		goto G
	}
	u = 21
H:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
J:
	bj = m.G1
	if bj == 0 {
		goto K
	}
L:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 6) != 0 {
		goto M
	}
N:
	F = u
c:
	bm = m.G1
	if bm == 0 {
		goto O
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
	o = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ae
	G = ah
	H = af
	I = ag
	goto f
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = j
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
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
	e = ao
	goto h
i:
	aq = m.G0
	J = aq - 16
	m.G0 = J
	f = J
	goto j
k:
	if d != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(d)))
		p = base.B2i32(K == 0)
		k = K
		goto l
	}
	F = 0
	goto c
m:
	if p != 0 {
		Y = d
		E = p
		goto F
	}
	bw = *(*int64)(unsafe.Add(a, uint32(d)+136))
	l = base.B2i32(bw <= 0)
	goto n
o:
	L = at
	goto p
q:
	N = L
	goto r
s:
	m.StepsLeft = b - 1
	Fn2359(m, k, d)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		h = d
		i = l
		j = 0
		goto a
	}
	goto t
u:
	m.StepsLeft = b - 1
	ax = Fn2360(m, d)
	a = m.M
	b = m.StepsLeft
	O = 1
	ay = m.G1
	if ay == O {
		h = d
		i = l
		j = O
		goto a
	}
	g = ax
	goto v
w:
	m.StepsLeft = b - 1
	Fn2288(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		h = d
		i = g
		j = 2
		goto a
	}
	goto x
y:
	x = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if aC == x {
		t = x
		goto C
	}
	y = x
	goto z
A:
	z = 0
	aE = m.G1
	if aE == 2 {
		goto P
	}
	c = k
	q = g
Q:
	aL = m.G1
	if aL == 2 {
		goto R
	}
	Q = z
S:
	aS = m.G1
	if aS == 0 {
		goto T
	}
	r = z
	R = z
U:
	aU = m.G1
	if aU == 0 {
		goto V
	}
	C = q
W:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(Q == U) != 0 {
		goto X
	}
Y:
	a0 = m.G1
	if a0 == 0 {
		goto Z
	}
	V = C
aa:
	a1 = m.G1
	if a1 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = m.G1
	if bc == 1 {
		h = y
		i = g
		j = 3
		goto a
	}
	X = D
	goto B
P:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	aK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c = aJ
	q = aK
	goto Q
ac:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(W))) = c
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = C
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	D = 0
	goto b
R:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Q = aR
	goto S
T:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	r = aT
	R = base.B2i32(q == 3082)
	goto U
V:
	if R|r&255 == 0 {
		V = q
		goto aa
	}
	aV = base.B2i32(r&255 == 0)
	if r&255 == 0 {
		B = aV
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if S != 0 {
		B = S
		goto d
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = s
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(s)
	aW = *(*int32)(unsafe.Add(a, uint32(c)+328))
	T = aW - 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = T
	if T == s {
		goto ad
	}
	A = s
ae:
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(A)
	B = A
d:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 7
	C = B
	goto W
ad:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	A = aX
	goto ae
X:
	m.StepsLeft = b - 1
	Fn2370(m, c, 7)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto ac
	}
	goto Y
Z:
	D = 7
	goto b
ab:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	D = V & a2
	goto b
D:
	m.StepsLeft = b - 1
	Fn2374(m, k)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		h = t
		i = g
		j = 4
		goto a
	}
	goto E
G:
	u = Y
	goto H
I:
	m.StepsLeft = b - 1
	Fn2284(m, 21, 25180966, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		h = u
		i = E
		j = 5
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 94981
	*(*int32)(unsafe.Add(a, uint32(f))) = 25261882
	goto L
M:
	m.StepsLeft = b - 1
	Fn2284(m, 21, 25303715, f)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		h = u
		i = E
		j = 6
		goto a
	}
	goto N
O:
	m.G0 = f + 16
	m.StepsLeft = b
	return F
}
func Fn2426(m *base.Module, l0 int32) {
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
	Fn2290(m, b, d)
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
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	g = base.B2i32(am == 0)
	goto y
z:
	if g != 0 {
		G = g
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, _consts[15]))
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
	at = 28492568
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = au - p
	av = 28492604
	aw = *(*int32)(unsafe.Add(a, _consts[17]))
	E = aw - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = E
	F = E
	goto E
G:
	ay = *(*int32)(unsafe.Add(a, _consts[18]))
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
func Fn2428(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, E, F, G, H, h, I, J, K, L, c, r, v, w, N int32
	var O, P, Q, R, S, T, f, U, e, V, x, W, X, d, i, s int32
	var Y, y, Z, aa, g, ab, ac, ad, ae, af, ag, ah, ai, z, aj, ak int32
	var al, am, j, an, ao, k, ap, aq, ar, t, as, at, au, av, aw, A int32
	var B, C, ax, ay, u, az, aA, l, n, o, aB, aC, aD, aE, aF, aG int32
	var p, aH, aI, aJ int32
	_, _ = at, av
	q = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	c = l0
	r = l1
	v = q
	w = q
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	f = q
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	d = r
	i = v
	s = w
i:
	Y = m.G1
	y = 0
	if base.B2i32(Y == y)|base.B2i32(f == y) != 0 {
		goto j
	}
k:
	aa = m.G1
	if aa != 0 {
		goto l
	}
	g = base.B2i32(c == 0)
m:
	ab = m.G1
	if ab == 0 {
		goto n
	}
o:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
c:
	al = m.G1
	if al == 0 {
		goto s
	}
	j = c
t:
	an = m.G1
	if an == 0 {
		goto u
	}
	k = j
v:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	t = k
x:
	as = m.G1
	if as == 0 {
		goto y
	}
	B = t
z:
	C = B
A:
	ax = m.G1
	if ax == 0 {
		goto B
	}
	u = C
C:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
a:
	m.StepsLeft = b
	return
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = I
	r = L
	v = J
	w = K
	goto e
b:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = o
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(p))) = l
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = s
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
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
	f = T
	goto g
h:
	e = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if e == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	x = V - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = e
	i = X
	s = W
	goto i
j:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		l = c
		n = i
		o = 0
		goto b
	}
	goto k
l:
	g = i
	goto m
n:
	if g != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(ac) <= uint32(d) {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(ad) <= uint32(d) {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(af)) {
		ag = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = ag
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		m.StepsLeft = b
		return
	}
E:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if ah == 0 {
		goto c
	}
	goto o
F:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn2290(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = 1
	aj = m.G1
	if aj == z {
		l = c
		n = g
		o = z
		goto b
	}
	goto q
r:
	m.StepsLeft = b
	return
s:
	am = *(*int32)(unsafe.Add(a, _consts[14]))
	j = base.B2i32(am == 0)
	goto t
u:
	if j != 0 {
		C = j
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, _consts[15]))
	k = ao
	goto v
w:
	m.StepsLeft = b - 1
	aq = m.T0[k].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		l = k
		n = g
		o = 2
		goto b
	}
	t = aq
	goto x
y:
	at = 28492568
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = au - t
	av = 28492604
	aw = *(*int32)(unsafe.Add(a, _consts[17]))
	A = aw - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = A
	B = A
	goto z
B:
	ay = *(*int32)(unsafe.Add(a, _consts[18]))
	u = ay
	goto C
D:
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		l = u
		n = g
		o = 3
		goto b
	}
	goto a
	goto a
}
func Fn2509(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aH, aI, aJ, aK, aL, q, aM, aN, aO, aP, c, C, ad, ae, aQ int32
	var aR, aS, aT, aU, aV, aW, af, aX, aY, D, r, s, aZ, ag, a0, a1 int32
	var t, a2, u, ah, E, ai, F, G, aj, v, ak, al, H, I, J, am int32
	var an, e, K, w, g, j, ao, a3, L, N, k, h, x, a4, O, f int32
	var y, a5, P, Q, R, ap, aq, ar, as, n, S, at, a6, a7, au, l int32
	var av, z, T, U, V, a8, a9, W, aw, ax, X, ay, ba, Y, o, i int32
	var bb, bc, bd, be, bf, bg, bh, A, bi, bj, bk int32
	var d float64
	var p, az, Z, aA, aa, aB, ab, aC, aD, aE, aF, ac, aG int64
	B = 0
	aH = m.G1
	if aH == 2 {
		goto n
	}
	c = l0
	C = l1
	ad = B
	ae = B
o:
	aQ = m.G1
	if aQ == 2 {
		goto p
	}
	af = B
q:
	aX = m.G1
	if aX == 0 {
		goto r
	}
	r = ad
	s = ae
s:
	aZ = m.G1
	ag = 0
	if base.B2i32(aZ == ag)|base.B2i32(af == ag) != 0 {
		goto t
	}
	t = r
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
n:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 16
	aL = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c = aM
	C = aN
	ad = aO
	ae = aP
	goto o
x:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = s
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	m.StepsLeft = b
	return
p:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	af = aW
	goto q
r:
	aY = m.G0
	D = aY - 16
	m.G0 = D
	r = D + 8
	s = D
	goto s
t:
	m.StepsLeft = b - 1
	a0 = Fn2510(m, c, r)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto x
	}
	t = a0
	goto u
v:
	if t <= 0 {
		goto c
	}
	if t&16 != 0 {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(s)+8))
	if t&2 != 0 {
		goto d
	}
	if base.F64_lt(d, float64(-9.223372036854775e+18)) != 0 {
		p = int64(-9223372036854775807 - 1)
		goto e
	}
	if base.F64_gt(d, float64(9.223372036854775e+18)) != 0 {
		p = 9223372036854775807
		goto e
	}
	p = base.I64_trunc_sat_f64_s(d)
e:
	if base.F64_ne(d, float64(0)) != 0 {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(c))) = p
A:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	i = ba | 4
a:
	bb = i & 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bb)
c:
	m.G0 = s + 16
	goto w
d:
	*(*float64)(unsafe.Add(a, uint32(c))) = d
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	o = Y | 8
	if C == 0 {
		i = o
		goto a
	}
	if Y&32 == 0 {
		goto B
	}
C:
	i = Y&-3520 | 4
	goto a
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ai = 0
	az = 0
	F = 1
	if E == F {
		goto D
	}
	G = 3 - E
	aj = ah & -2
	if aj <= G {
		I = G
		J = ai
		goto g
	}
	v = G
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u+v))))
	al = base.B2i32(ak != 0)
	if ak != 0 {
		I = v
		J = al
		goto g
	}
	H = v + 2
	if H < aj {
		v = H
		goto E
	}
	I = H
	J = al
g:
	am = 1
	an = I ^ am
	e = 2
	K = J
	w = u + E&am
F:
	g = u + an
	if uint32(g) <= uint32(w) {
		k = w
		h = F
		goto h
	}
	j = w
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[19]))))
	if a3&1 != 0 {
		goto H
	}
	switch ao - 43 {
	case 0:
		goto I
	default:
		N = j
	case 2:
		goto J
	}
i:
	k = N
	h = F
h:
	if uint32(g) <= uint32(k) {
		f = k
		goto j
	}
	x = k
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a4 != 48 {
		f = x
		goto j
	}
	O = x + e
	if uint32(O) < uint32(g) {
		x = O
		goto K
	}
	f = O
j:
	if uint32(g) <= uint32(f) {
		goto L
	}
	y = 0
	Z = az
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(y+f))))
	P = a5 - 48
	if uint32(P) <= 9 {
		goto N
	}
	R = y
	aa = Z
O:
	ap = base.B2i32(uint32(P) < 10)
	if 0 <= aa {
		aq = ap
		ar = R
		ab = aa
		goto k
	}
	if h != 0 {
		goto P
	}
	aB = int64(-9223372036854775807 - 1)
Q:
	as = ap
	n = R
	aD = aB
R:
	*(*int64)(unsafe.Add(a, uint32(c))) = aD
	if n != 0 {
		goto l
	}
	if k != f {
		goto l
	}
	l = -1
b:
	av = e * 19
	if uint32(n) < uint32(av) {
		X = l
		goto m
	}
	if uint32(av) < uint32(n) {
		goto S
	}
	z = 0
	T = f
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[20]))))
	a8 = base.B2i32(U != V)
	if a8 == 0 {
		goto U
	}
V:
	if U != V {
		goto W
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(f+e*18))))
	W = a9 - 56
X:
	if W < 0 {
		X = l
		goto m
	}
	if h != 0 {
		goto Y
	}
	aE = int64(-9223372036854775807 - 1)
Z:
	*(*int64)(unsafe.Add(a, uint32(c))) = aE
	if h != 0 {
		goto aa
	}
	aw = l
ab:
	if W != 0 {
		goto ac
	}
	ax = aw
ad:
	X = ax
m:
	ay = X
ae:
	if ay != 0 {
		goto d
	}
	goto A
y:
	if uint64(p-2251799813685248) < 18442240474082181120 {
		goto f
	}
	if base.I64_reinterpret_f64(d) != base.I64_reinterpret_f64(base.F64_convert_i64_s(p)) {
		goto f
	}
	goto z
D:
	an = ah
	e = 1
	K = ai
	w = u
	goto F
H:
	L = j + e
	if uint32(L) < uint32(g) {
		j = L
		goto G
	}
	N = L
	goto i
I:
	N = j + e
	goto i
J:
	k = j + e
	h = 0
	goto h
k:
	if h != 0 {
		goto af
	}
	aC = 0 - ab
ag:
	as = aq
	n = ar
	aD = aC
	goto R
L:
	aq = 1
	ar = 0
	ab = az
	goto k
N:
	aA = base.I64_extend_i32_u(P) + Z*10
	Q = y + e
	if uint32(f+Q) < uint32(g) {
		y = Q
		Z = aA
		goto M
	}
	R = Q
	aa = aA
	goto O
P:
	aB = 9223372036854775807
	goto Q
af:
	aC = ab
	goto ag
l:
	if as|K != 0 {
		l = K
		goto b
	}
	S = n + f
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[19]))))
	if a7&at == 0 {
		l = at
		goto b
	}
	au = S + e
	if uint32(au) < uint32(g) {
		S = au
		goto ah
	}
	l = 0
	goto b
S:
	if h != 0 {
		goto ai
	}
	aF = int64(-9223372036854775807 - 1)
aj:
	*(*int64)(unsafe.Add(a, uint32(c))) = aF
	ay = 2
	goto ae
U:
	if uint32(z) < 17 {
		z = z + 1
		T = T + e
		goto T
	}
	goto V
W:
	W = (base.I32_extend8_s(U) - base.I32_extend8_s(V)) * 10
	goto X
Y:
	aE = 9223372036854775807
	goto Z
aa:
	aw = 3
	goto ab
ac:
	ax = 2
	goto ad
ai:
	aF = 9223372036854775807
	goto aj
B:
	if base.F64_gt(base.F64_abs(d), float64(9.223372036854775e+18)) != 0 {
		i = o
		goto a
	}
	if base.F64_ne(base.F64_trunc(d), d) != 0 {
		i = o
		goto a
	}
	ac = base.I64_trunc_sat_f64_s(d)
	if 18446744073709551613 < uint64(ac+9223372036854775807) {
		i = o
		goto a
	}
	aG = 0
	if base.B2i32(ac == aG)&base.B2i32(base.I64_reinterpret_f64(d) < aG) != 0 {
		i = o
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = ac
	goto C
}
func Fn2510(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, V, W, X, Y, Z, k, aa, ab, ac, ad, b, f, B, C, ae int32
	var af, ag, ah, ai, aj, ak, v, al, D, am, l, d, an, E, e, w int32
	var ao, ap, n, F, aq, G, x, H, ar, as, o, at, I, au, av, p int32
	var aw, q, ax, ay, az, J, K, g, r, aA, L, s, aB, t, aC, aD int32
	var N, y, z, aE, aF, aG, aH, O, P, A, aI, aJ, h, i, aK, aL int32
	var aM, aN, Q, aO, R, aP, S, T, U, aQ, aR, aS, aT, aU, aV, u int32
	var aW, aX, aY int32
	j = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	b = l0
	f = l1
	B = j
	C = j
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	v = j
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	l = B
	d = C
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	e = l
	w = j
k:
	ao = m.G1
	if ao == 0 {
		goto l
	}
	n = e
	F = w
m:
	aq = m.G1
	if aq == 0 {
		goto n
	}
	x = n
	H = F
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
	o = x
q:
	at = m.G1
	I = 0
	if base.B2i32(at == I)|base.B2i32(v == I) != 0 {
		goto r
	}
	p = o
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	J = p
	K = d
u:
	g = J
	r = K
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	L = g
	s = r
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	N = L
z:
	y = N
	z = s
b:
	aE = m.G1
	if aE == 0 {
		goto A
	}
	O = z
B:
	P = y
	A = O
C:
	aI = m.G1
	if aI == 0 {
		goto D
	}
	h = P
	i = A
a:
	aK = m.G1
	if aK == 0 {
		goto E
	}
F:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(v == 1) != 0 {
		goto G
	}
	R = b
H:
	aP = m.G1
	if aP == 0 {
		goto I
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
	f = ab
	B = ac
	C = ad
	goto e
c:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = U
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = T
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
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
	v = ak
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D != 0 {
		am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
		l = base.B2i32(am != 1)
		d = D
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = c
	return 0
j:
	if l != 0 {
		h = l
		i = d
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	e = E
	w = E & 512
	goto k
l:
	if w != 0 {
		P = e
		A = d
		goto C
	}
	ap = base.B2i32(e&24578 != 2)
	if e&24578 != 2 {
		h = e
		i = d
		goto a
	}
	n = base.B2i32(e&4096 == 0)
	F = ap
	goto m
n:
	if n != 0 {
		L = n
		s = d
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	x = G
	H = base.B2i32(G != 1448)
	goto o
p:
	if H != 0 {
		g = x
		r = d
		goto v
	}
	as = *(*int32)(unsafe.Add(a, _consts[15]))
	o = as
	goto q
r:
	m.StepsLeft = c - 1
	au = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == 1 {
		S = o
		T = d
		U = 0
		goto c
	}
	p = au
	goto s
t:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if !(uint32(q+1) <= uint32(p)) {
		az = *(*int32)(unsafe.Add(a, uint32(b)+36))
		J = az
		K = q
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(q+ax))) = uint8(ay)
	y = p
	z = q
	goto b
w:
	if g == 1449 {
		y = g
		z = r
		goto b
	}
	h = g
	i = r
	goto a
y:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aC <= t {
		h = t
		i = s
		goto a
	}
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(t+s))) = uint8(aD)
	N = t
	goto z
A:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aG = aF | 512
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = aH
	goto B
D:
	m.StepsLeft = c - 1
	aJ = Fn2627(m, A, f)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return aJ
E:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aL != 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = c
	return 0
G:
	m.StepsLeft = c - 1
	aN = Fn2776(m, b, f)
	a = m.M
	c = m.StepsLeft
	Q = 1
	aO = m.G1
	if aO == Q {
		S = h
		T = i
		U = Q
		goto c
	}
	R = aN
	goto H
I:
	m.StepsLeft = c
	return R
}
func Fn2679(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, D, E, F, G, H, j, I, J, K, d, t, u, L, N, O int32
	var P, Q, R, S, e, T, v, k, U, l, c, V, W, X, Y, Z int32
	var aa, w, ab, ac, x, ad, ae, f, af, y, ag, ah, n, ai, aj, ak int32
	var al, g, am, an, h, ao, ap, z, aq, o, ar, as, at, au, av, A int32
	var B, C, aw, ax, p, ay, az, aA, q, r, aB, aC, aD, aE, aF, aG int32
	var s, aH, aI, aJ int32
	_, _, _, _, _, _ = X, Z, ab, aj, as, au
	i = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	d = l0
	t = i
	u = i
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	e = i
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	l = t
	c = u
i:
	V = m.G1
	if V == 0 {
		goto j
	}
	f = l
k:
	af = m.G1
	y = 0
	if base.B2i32(af == y)|base.B2i32(e == y) != 0 {
		goto l
	}
	n = f
m:
	ai = m.G1
	if ai == 0 {
		goto n
	}
	g = n
o:
	am = m.G1
	if am == 0 {
		goto p
	}
	h = g
q:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	o = h
s:
	ar = m.G1
	if ar == 0 {
		goto t
	}
	B = o
u:
	C = B
v:
	aw = m.G1
	if aw == 0 {
		goto w
	}
	p = C
x:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
b:
	aA = m.G1
	if aA == 0 {
		goto z
	}
c:
	m.StepsLeft = b
	return
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = I
	t = K
	u = J
	goto e
a:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = r
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 12
	m.StepsLeft = b
	return
f:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	e = S
	goto g
h:
	v = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if v == 0 {
		goto c
	}
	k = v - 4
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = k
	U = *(*int32)(unsafe.Add(a, _consts[21]))
	l = base.B2i32(uint32(k) < uint32(U))
	c = k
	goto i
j:
	if l != 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, _consts[23]))
	if !(uint32(W) <= uint32(c)) {
		X = 28492936
		Y = *(*int32)(unsafe.Add(a, _consts[24]))
		*(*int32)(unsafe.Add(a, uint32(c))) = Y
		*(*int32)(unsafe.Add(a, _consts[24])) = c
		Z = 28492572
		aa = *(*int32)(unsafe.Add(a, _consts[25]))
		w = 1
		*(*int32)(unsafe.Add(a, _consts[25])) = aa - w
		ab = 28492940
		ac = *(*int32)(unsafe.Add(a, _consts[26]))
		x = ac + w
		*(*int32)(unsafe.Add(a, _consts[26])) = x
		ad = *(*int32)(unsafe.Add(a, _consts[27]))
		*(*int32)(unsafe.Add(a, _consts[28])) = base.B2i32(x < ad)
		goto b
	}
A:
	ae = *(*int32)(unsafe.Add(a, _consts[15]))
	f = ae
	goto k
l:
	m.StepsLeft = b - 1
	ag = m.T0[f].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		q = f
		r = 0
		goto a
	}
	n = ag
	goto m
n:
	aj = 28492576
	ak = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = ak - n
	al = *(*int32)(unsafe.Add(a, _consts[14]))
	g = base.B2i32(al == 0)
	goto o
p:
	if g != 0 {
		C = g
		goto v
	}
	an = *(*int32)(unsafe.Add(a, _consts[15]))
	h = an
	goto q
r:
	m.StepsLeft = b - 1
	ap = m.T0[h].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	z = 1
	aq = m.G1
	if aq == z {
		q = h
		r = z
		goto a
	}
	o = ap
	goto s
t:
	as = 28492568
	at = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = at - o
	au = 28492604
	av = *(*int32)(unsafe.Add(a, _consts[17]))
	A = av - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = A
	B = A
	goto u
w:
	ax = *(*int32)(unsafe.Add(a, _consts[18]))
	p = ax
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		q = p
		r = 2
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 0
	goto c
}
func Fn3031(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aq = Fn2318(m, w, z)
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
	at = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[19]))))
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
func Fn3063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aH, aI, aJ, aK, aL, f, aM, aN, aO, aP, aQ, aR, aS, aT, i int32
	var x, y, P, Q, aj, ak, z, aU, aV, aW, aX, aY, aZ, a0, n, a1 int32
	var al, am, A, o, a2, a3, B, a4, an, R, a5, a6, a7, a8, a9, S int32
	var ba, bb, bc, C, p, T, bd, be, bf, bg, bh, bi, bj, U, bk, ao int32
	var bl, bm, d, bn, bo, ap, bp, bq, br, bs, aq, ar, bt, bu, bv, bw int32
	var bx, by, V, bz, bA, bB, W, bC, X, bD, j, bE, as, bF, Y, q int32
	var bG, bH, r, bI, D, bJ, bK, bL, bM, bN, s, bO, bP, bQ, bR, e int32
	var c, t, at, bS, bT, bU, bV, bW, bX, bY, E, bZ, au, b0, g, av int32
	var b1, b2, b3, b4, b5, aw, b6, b7, k, b8, ax, b9, ay, ca, cb, cc int32
	var F, az, cd, ce, cf, Z, aa, cg, aA, u, ch, aB, ab, ac, ad, ae int32
	var ci, cj, ck, cl, cm, cn, v, co, cp, cq, af, aC, cr, ag, cs, G int32
	var H, ct, ah, aD, l, I, J, cu, cv, cw, cx, cy, cz, aE, cA, cB int32
	var K, L, N, O, cC, cD, cE, cF, cG, cH, h, cI, cJ, cK int32
	var cL, aF, ai, aG, cM int64
	w = 0
	aH = m.G1
	if aH == 2 {
		goto k
	}
	i = l0
	x = l1
	y = l2
	P = l3
	Q = l4
	aj = w
	ak = w
	z = w
l:
	aU = m.G1
	if aU == 2 {
		goto m
	}
	n = w
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	A = aj
	o = ak
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	B = x
r:
	a4 = m.G1
	an = 0
	if base.B2i32(a4 == an)|base.B2i32(n == an) != 0 {
		goto s
	}
	X = B
t:
	bD = m.G1
	if bD == 0 {
		l = X
		I = A
		J = z
		goto g
	}
	j = X
u:
	bE = m.G1
	if bE == 0 {
		goto v
	}
	Y = A
	q = z
w:
	bG = m.G1
	if bG == 0 {
		goto x
	}
	r = Y
y:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	ag = j
A:
	cs = m.G1
	if cs == 0 {
		l = ag
		I = r
		J = q
		goto g
	}
	G = ag
	H = r
B:
	ct = m.G1
	if ct == 0 {
		goto C
	}
	aD = H
D:
	l = G
	I = aD
	J = q
g:
	cu = m.G1
	if cu == 0 {
		goto E
	}
F:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(n == 2) != 0 {
		goto G
	}
b:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
I:
	cB = m.G1
	if cB == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 32
	aL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = aM
	x = aT
	y = aN
	P = aO
	Q = aP
	aj = aQ
	ak = aR
	z = aS
	goto l
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = O
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = N
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 32
	m.StepsLeft = b
	return 0
m:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	n = a0
	goto n
o:
	al = m.G0
	am = al - 16
	m.G0 = am
	A = al
	o = am
	goto p
q:
	if x != 0 {
		j = x
		goto u
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	B = a3
	goto r
s:
	R = 0
	a5 = m.G1
	if a5 == 2 {
		goto K
	}
	C = B
	p = R
	T = R
L:
	bd = m.G1
	if bd == 2 {
		goto M
	}
	U = R
N:
	bk = m.G1
	ao = 0
	if base.B2i32(bk == ao)|base.B2i32(U == ao) != 0 {
		goto O
	}
	d = T
P:
	bn = m.G1
	if bn == 0 {
		goto Q
	}
R:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(U == 1) != 0 {
		goto S
	}
T:
	bq = m.G1
	if bq == 0 {
		goto U
	}
V:
	br = m.G1
	if br == 0 {
		goto W
	}
h:
	bs = m.G1
	if bs == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bC = m.G1
	if bC == 1 {
		K = B
		L = A
		N = z
		O = 0
		goto a
	}
	X = W
	goto t
K:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	bb = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	C = ba
	p = bc
	T = bb
	goto L
i:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ar
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(V))) = C
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aq
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	W = 0
	goto c
M:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	U = bj
	goto N
O:
	m.StepsLeft = b - 1
	bl = Fn2318(m, C, 72)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		aq = T
		ar = 0
		goto i
	}
	d = bl
	goto P
Q:
	if d != 0 {
		goto V
	}
	if p == 0 {
		goto h
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn2291(m, C, p)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bp = m.G1
	if bp == ap {
		aq = d
		ar = ap
		goto i
	}
	goto T
U:
	W = d
	goto c
W:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	goto h
X:
	W = d
	goto c
v:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Y = as
	q = base.B2i32(as < bF)
	goto w
x:
	if q != 0 {
		G = j
		H = Y
		goto B
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	r = bH
	goto y
z:
	D = 0
	bJ = m.G1
	if bJ == 2 {
		goto Y
	}
	e = r
	c = j
	t = D
	at = D
	aF = 0
Z:
	bS = m.G1
	if bS == 2 {
		goto aa
	}
	E = D
ab:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
	g = at
	av = D
ad:
	b1 = m.G1
	if b1 == 0 {
		goto ae
	}
	ai = aF
af:
	b5 = m.G1
	aw = 0
	if base.B2i32(b5 == aw)|base.B2i32(E == aw) != 0 {
		goto ag
	}
	k = g
ah:
	b8 = m.G1
	if k != 0 {
		goto ai
	}
	ax = 1
aj:
	if ax == 0 {
		u = k
		goto ak
	}
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(E == 1) != 0 {
		goto al
	}
am:
	cb = m.G1
	cc = m.G1
	if cc != 0 {
		goto an
	}
	F = base.B2i32(t == 0)
ao:
	if F != 0 {
		goto ap
	}
	az = 1
aq:
	if az != 0 {
		goto ar
	}
as:
	cf = m.G1
	if cf == 0 {
		goto at
	}
	Z = F
	aa = k
j:
	cg = m.G1
	if cg != 0 {
		goto au
	}
	aA = Z
av:
	u = aA
ak:
	ch = m.G1
	if ch == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = 1
	cr = m.G1
	if cr == aC {
		K = j
		L = r
		N = q
		O = aC
		goto a
	}
	ag = af
	goto A
Y:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 24
	bN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cL = *(*int64)(unsafe.Add(a, uint32(s)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = bO
	c = bR
	t = bP
	at = bQ
	aF = cL
	goto Z
e:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ae
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ad
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ai
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	af = 0
	goto d
aa:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	E = bY
	goto ab
ac:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au << 1
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+380))
	g = au<<5 | 8
	av = base.B2i32(uint32(b0) <= uint32(c))
	goto ad
ae:
	if av != 0 {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(b2) <= uint32(c) {
		goto ax
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if uint32(c) < uint32(b3) {
		goto f
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
	if uint32(g) <= uint32(b4) {
		Z = c
		aa = g
		goto j
	}
f:
	ai = base.I64_extend_i32_u(g)
	goto af
ax:
	if 129 <= uint32(g) {
		goto f
	}
	Z = c
	aa = g
	goto j
ag:
	m.StepsLeft = b - 1
	b6 = Fn2319(m, e, c, ai)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ac = c
		ad = g
		ae = 0
		goto e
	}
	k = b6
	goto ah
ai:
	ax = b8
	goto aj
al:
	m.StepsLeft = b - 1
	Fn2539(m, e, c)
	a = m.M
	b = m.StepsLeft
	ay = 1
	ca = m.G1
	if ca == ay {
		ac = c
		ad = k
		ae = ay
		goto e
	}
	goto am
an:
	F = c
	goto ao
ap:
	az = cb
	goto aq
ar:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(E == 2) != 0 {
		goto ay
	}
az:
	goto as
ay:
	m.StepsLeft = b - 1
	Fn2291(m, e, t)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		ac = F
		ad = k
		ae = 2
		goto e
	}
	goto az
at:
	af = 0
	goto d
au:
	aA = aa
	goto av
aw:
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aB + 1
	ab = u + aB<<4
	*(*int32)(unsafe.Add(a, uint32(ab+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(ab+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = t
	af = u
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(G))) = H + 1
	ah = H<<4 + G
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(ah+8))) = aG
	*(*int64)(unsafe.Add(a, uint32(ah+16))) = aG
	aD = ah
	goto D
E:
	if base.B2i32(P == 0)&base.B2i32(Q == -1) != 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+201)))
	if cw != 0 {
		goto b
	}
	cM = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_rotl(cM, int64(32))
	goto F
G:
	m.StepsLeft = b - 1
	Fn2362(m, i, 25372532, o)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		K = l
		L = I
		N = J
		O = 2
		goto a
	}
	goto b
H:
	aE = 1
	m.StepsLeft = b - 1
	Fn3028(m, i, l, y, aE)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == aE {
		K = l
		L = I
		N = J
		O = 3
		goto a
	}
	goto I
J:
	m.G0 = o + 16
	m.StepsLeft = b
	return l
}
func Fn3207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn2537(m, k, n, o)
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
	Fn2537(m, w, y, z)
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
	q = 28492984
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
func Fn3244(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aq = Fn2533(m, b, 84, o, o, o)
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
	az = Fn2533(m, b, 85, d, y, 0)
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
	Fn3272(m, b, T)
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
	aM = Fn2452(m, E, w, -1, 0)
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
func Fn3524(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, al, am, an, ao, ap, c, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, f, h, g, D, E, s, t, u, v, w, aA, aB, aC, aD, aE int32
	var aF, aG, x, aH, F, y, n, aI, aJ, aK, G, aL, aM, aN, H, aO int32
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
	v = ax
	w = ay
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
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aj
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
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+104))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	H = 4
	aO = *(*int32)(unsafe.Add(a, uint32(aM+aN*20-H)))
	I = g + H
	J = 1
	K = 0
	o = G
	p = aO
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
	aS = Fn2784(m, l, q, p)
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
	if z^o < 0 {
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
	Fn2462(m, f, C)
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
func Fn3546(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, am, an, ao, ap, v, aq, ar, as, h, H, y, at, au, av, aw int32
	var ax, ay, az, i, aA, e, z, aB, aC, I, l, aD, aE, aF, aG, J int32
	var aH, j, n, aI, aJ, K, L, N, aK, aL, O, aM, f, aN, aO, P int32
	var aP, g, aQ, Q, aR, R, aS, aT, aU, aV, aW, S, aX, aY, k, A int32
	var aZ, a0, a1, a2, a3, a4, a5, B, a6, a7, T, a8, o, U, V, a9 int32
	var W, ba, bb, bc, bd, be, C, bf, X, bg, c, D, bh, bi, bj, bk int32
	var Y, bl, Z, E, bm, aa, bn, bo, ab, ac, p, bp, ad, ae, af, ag int32
	var bq, br, bs, bt, bu, bv, ah, bw, bx, by, bz, bA, bB, q, bC, bD int32
	var bE, bF, r, s, t, u, bG, bH, bI, bJ, bK, bL, w, bM, bN, bO int32
	var bP, ai, bQ, aj, bR, d, ak, F, bS, x int64
	var G float64
	_ = aG
	al = m.G1
	if al == 2 {
		goto f
	}
	h = l0
	H = l1
	y = l2
	ai = 0
g:
	at = m.G1
	if at == 2 {
		goto h
	}
	i = 0
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	j = H
	n = y
	x = ai
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
m:
	aJ = m.G1
	K = 0
	if base.B2i32(aJ == K)|base.B2i32(i == K) != 0 {
		goto n
	}
	O = h
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	f = O
q:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	g = n
s:
	aQ = m.G1
	if g != 0 {
		goto t
	}
	Q = 1
u:
	if Q != 0 {
		goto v
	}
w:
	bB = m.G1
	if bB != 0 {
		goto x
	}
	q = base.I32_wrap_i64(x)
y:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
A:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 4) != 0 {
		goto B
	}
d:
	m.StepsLeft = b
	return
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(v)+12))
	as = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = aq
	H = as
	y = ar
	ai = bP
	goto g
c:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = u
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = x
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
	m.StepsLeft = b
	return
h:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	i = az
	goto i
j:
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if z&36 != 0 {
		goto C
	}
	if z&8 != 0 {
		goto D
	}
	aj = 0
	if z&18 == 0 {
		d = aj
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aB == 0 {
		d = aj
		goto a
	}
	aC = m.G0
	I = 16
	l = aC - I
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	m.StepsLeft = b - 1
	aG = Fn2511(m, aD, l+8, aE, aF)
	a = m.M
	b = m.StepsLeft
	bR = *(*int64)(unsafe.Add(a, uint32(l)+8))
	m.G0 = l + I
	d = bR
a:
	ak = 1
	if d <= ak {
		goto E
	}
	F = d
F:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(J)+20))
	bS = int64(*(*int32)(unsafe.Add(a, uint32(aH)+128)))
	j = base.B2i32(F <= bS)
	n = J
	x = F
	goto k
C:
	bQ = *(*int64)(unsafe.Add(a, uint32(e)))
	d = bQ
	goto a
D:
	G = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(G, float64(-9.223372036854775e+18)) != 0 {
		goto G
	}
	if base.F64_gt(G, float64(9.223372036854775e+18)) != 0 {
		goto H
	}
	d = base.I64_trunc_sat_f64_s(G)
	goto a
G:
	d = int64(-9223372036854775807 - 1)
	goto a
H:
	d = 9223372036854775807
	goto a
E:
	F = ak
	goto F
l:
	if j != 0 {
		f = h
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 18
	goto m
n:
	L = 1
	N = 0
	m.StepsLeft = b - 1
	aK = Fn2366(m, n, 25253090, -1, L, N)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == L {
		r = h
		s = j
		t = n
		u = N
		goto c
	}
	O = aK
	goto o
p:
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	aO = Fn2302(m, x)
	a = m.M
	b = m.StepsLeft
	P = 1
	aP = m.G1
	if aP == P {
		r = f
		s = j
		t = n
		u = P
		goto c
	}
	g = aO
	goto s
t:
	Q = aQ
	goto u
v:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
J:
	bA = m.G1
	if bA == 0 {
		goto K
	}
	goto w
I:
	R = 0
	aS = m.G1
	if aS == 2 {
		goto L
	}
	k = f
	A = R
M:
	aZ = m.G1
	if aZ == 2 {
		goto N
	}
	B = R
O:
	a6 = m.G1
	a7 = m.G1
	if a7 != 0 {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+17)))
	o = T
	U = base.B2i32(a8&144 == 0)
Q:
	if U != 0 {
		goto R
	}
	V = 1
S:
	if V != 0 {
		goto T
	}
U:
	bd = m.G1
	if bd == 0 {
		goto V
	}
W:
	C = o
X:
	bf = m.G1
	if bf == 0 {
		goto Y
	}
	c = k
	D = C
Z:
	bh = m.G1
	if bh == 0 {
		goto aa
	}
	E = D
ab:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(B == 1) != 0 {
		goto ac
	}
ad:
	bo = m.G1
	if bo == 0 {
		goto ae
	}
b:
	bz = m.G1
	if bz == 1 {
		r = f
		s = j
		t = g
		u = 2
		goto c
	}
	goto J
L:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 8
	aW = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	aY = *(*int32)(unsafe.Add(a, uint32(S)+4))
	k = aX
	A = aY
	goto M
e:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ag
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 8
	goto b
N:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	B = a5
	goto O
P:
	o = A
	U = A
	goto Q
R:
	V = a6
	goto S
T:
	a9 = m.G1
	W = 0
	if base.B2i32(a9 == W)|base.B2i32(B == W) != 0 {
		goto af
	}
ag:
	bb = m.G1
	if bb == 0 {
		goto ah
	}
	goto U
af:
	m.StepsLeft = b - 1
	Fn2367(m, o)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		ae = k
		af = o
		ag = 0
		goto e
	}
	goto ag
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	C = bc
	goto X
V:
	be = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(be)
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 7
	X = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(X)+83)))
	c = X
	D = bg
	goto Z
aa:
	if D != 0 {
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if bi != 0 {
		goto b
	}
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < bk {
		goto ai
	}
aj:
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(Y)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = bl + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if Z == Y {
		goto b
	}
	E = Z
	goto ab
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto aj
ac:
	m.StepsLeft = b - 1
	Fn2362(m, E, 25167818, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bn = m.G1
	if bn == aa {
		ae = c
		af = E
		ag = aa
		goto e
	}
	goto ad
ae:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 7
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+164))
	if ac == 0 {
		goto b
	}
	p = ac
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 7
	bp = *(*int32)(unsafe.Add(a, uint32(p)+40))
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = bp + 1
	ad = *(*int32)(unsafe.Add(a, uint32(p)+164))
	if ad != 0 {
		p = ad
		goto ak
	}
	goto b
K:
	m.StepsLeft = b
	return
x:
	q = j
	goto y
z:
	m.StepsLeft = b - 1
	Fn2325(m, q, g)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		r = f
		s = q
		t = g
		u = 3
		goto c
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn2451(m, f, g, q, 0, 1448)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		r = f
		s = q
		t = g
		u = 4
		goto c
	}
	goto d
	goto d
}
func Fn3656(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 25281463
	goto l
m:
	m.StepsLeft = b - 1
	ah = Fn2323(m, 25189980, h)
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
	am = Fn2366(m, o, c, -1, v, -1)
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
	ap = *(*int32)(unsafe.Add(a, _consts[14]))
	p = base.B2i32(ap == 0)
	goto t
u:
	if p != 0 {
		K = p
		x = d
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, _consts[15]))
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
	aw = 28492568
	G = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = G - w
	ax = 28492604
	ay = *(*int32)(unsafe.Add(a, _consts[17]))
	H = ay - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = H
	I = H
	J = G
	goto z
B:
	aA = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn3646(m, y, z, A, 2)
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
func Fn3693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	C = 0
	w = l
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
	t = C
	s = w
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
	C = aX
	w = an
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
	aD = *(*int32)(unsafe.Add(a, _consts[29]))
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
	aG = Fn2296(m)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		Y = k
		ab = C
		Z = w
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
	t = base.I64_extend_i32_u(T) + 48
	s = T
	goto q
r:
	m.StepsLeft = b - 1
	aL = Fn2302(m, t)
	a = m.M
	b = m.StepsLeft
	U = 1
	aM = m.G1
	if aM == U {
		Y = B
		ab = t
		Z = s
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1570
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1571
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1572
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
func Fn3723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aK = *(*int32)(unsafe.Add(a, _consts[29]))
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
	aN = Fn2296(m)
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
	Fn2307(m, r, h, o)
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
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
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
	bh = Fn2318(m, j, y)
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
	bl = Fn2302(m, y)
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
	Fn2314(m, d)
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
func Fn3803(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aL = *(*int32)(unsafe.Add(a, _consts[29]))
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
	aO = Fn2296(m)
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
	Fn2307(m, q, j, A)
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
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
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
	bi = Fn2318(m, l, w)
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
	bm = Fn2302(m, w)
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
	Fn2314(m, d)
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
func Fn3815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, G, H, I, J, K, g, L, N, O, P, o, d, p, x, Q int32
	var R, S, T, U, V, W, k, X, Y, Z, aa, l, c, ab, ac, h int32
	var ad, y, ae, z, A, af, ag, ah, ai, e, aj, q, ak, al, am, an int32
	var B, ao, ap, i, aq, C, ar, r, as, at, au, D, n, av, aw, ax int32
	var s, t, E, ay, az, aA, u, v, aB, aC, aD, aE, aF, aG, j, aH int32
	var aI, aJ int32
	var aK, f, F, aL int64
	w = 0
	G = m.G1
	if G == 2 {
		goto e
	}
	o = l0
	d = l1
	p = l2
	f = l3
	x = w
f:
	Q = m.G1
	if Q == 2 {
		goto g
	}
	k = w
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	l = p
	c = x
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
	h = l
l:
	ad = m.G1
	if h != 0 {
		goto m
	}
	y = 1
n:
	if y != 0 {
		goto o
	}
p:
	ah = m.G1
	if ah == 0 {
		goto q
	}
	e = h
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	al = m.G1
	if al == 0 {
		goto t
	}
u:
	i = e
a:
	aq = m.G1
	if aq == 0 {
		goto v
	}
	r = i
w:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	D = r
y:
	n = D
z:
	av = m.G1
	if av == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 24
	K = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(g)+12))
	O = *(*int32)(unsafe.Add(a, uint32(g)+20))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = L
	d = P
	p = N
	f = aK
	x = O
	goto f
c:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = v
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 24
	m.StepsLeft = b
	return 0
g:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	k = W
	goto h
i:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	l = base.B2i32(p == 0)
	c = aa
	goto j
k:
	if l != 0 {
		r = l
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h = ac
	goto l
m:
	y = ad
	goto n
o:
	ae = m.G1
	z = 0
	if base.B2i32(ae == z)|base.B2i32(k == z) != 0 {
		goto B
	}
C:
	ag = m.G1
	if ag == 0 {
		i = h
		goto a
	}
	goto p
B:
	A = 1
	m.StepsLeft = b - 1
	Fn3820(m, c, A, f)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == A {
		u = h
		v = 0
		goto c
	}
	goto C
q:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = ai
	goto b
r:
	q = 1
	m.StepsLeft = b - 1
	Fn3821(m, e, c, q, f)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == q {
		u = e
		v = q
		goto c
	}
	goto s
t:
	am = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if am != 0 {
		i = e
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if an != 0 {
		i = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+4)))
	F = *(*int64)(unsafe.Add(a, uint32(c+ap*104)+168))
	if base.B2i32(B == 0)&base.B2i32(f <= F) != 0 {
		i = e
		goto a
	}
	if B == 0 {
		goto b
	}
	if f < F {
		goto b
	}
	goto u
v:
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(C)+44))
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = 0
	n = ar
	goto z
x:
	m.StepsLeft = b - 1
	at = Fn3822(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		u = r
		v = 2
		goto c
	}
	D = at
	goto y
A:
	if n != 0 {
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aw != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+32))
	s = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+36))
	E = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+68))
	if az == 0 {
		goto D
	}
E:
	aL = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(E == 0)
	m.StepsLeft = b
	return n
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b
	return n
D:
	aA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aA
	goto E
}
func Fn3822(m *base.Module, l0 int32) int32 {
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
	K = an
	o = f
	x = f
	y = f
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
	L = K
	g = x
	h = y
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
	l = L
	V = o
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
	i = as
	t = z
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
	N = i
	B = t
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
	au = N
	aj = B
	ak = g
	al = h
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
	K = bj
	o = aD
	x = aE
	y = aF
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
		au = K
		aj = o
		ak = x
		al = y
		av = u
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int64)(unsafe.Add(a, uint32(S)+32))
	r = base.B2i32(ao <= 0)
	L = ao
	g = aR
	h = S
	goto k
l:
	if r != 0 {
		ae = r
		A = n
		N = L
		B = o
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
		i = l
		t = s
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(k)))
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	X = base.B2i32(aq != ar)
	if aq != ar {
		i = l
		t = X
		goto c
	}
	z = X
	goto r
s:
	Z = 0
	m.StepsLeft = b - 1
	Fn3821(m, g, k, Z, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		E = j
		F = k
		P = l
		G = z
		H = g
		I = h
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
		l = i
		V = t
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
	Fn3826(m, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a2 = m.G1
	if a2 == ag {
		E = C
		F = A
		P = N
		G = B
		H = g
		I = h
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
	Fn3821(m, D, c, 0, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		E = D
		F = ai
		P = au
		G = aj
		H = ak
		I = al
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
func Fn4196(m *base.Module, l0 int32) int32 {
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
	aE = Fn11114(m, n)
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
	Fn4043(m, i, g, n)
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
func Fn4198(m *base.Module, l0 int32) int32 {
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
	aE = Fn11114(m, n)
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
	Fn4043(m, i, g, n)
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
func Fn4237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn4255(m *base.Module, l0 int32) int32 {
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
	Fn4247(m, k, s)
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
func Fn4484(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, at, au, av, aw, ax, e, ay, az, aA, aB, aC, aD, aE, c, D int32
	var U, k, V, l, f, aF, aG, aH, aI, aJ, aK, aL, q, aM, aN, W int32
	var aO, r, n, aP, E, X, F, aQ, Y, G, aR, aS, aT, aU, aV, Z int32
	var aW, aX, aa, ab, aY, aZ, a0, a1, a2, a3, a4, ac, a5, a6, ad, a7 int32
	var s, t, a8, a9, ae, u, ba, af, bb, bc, ag, H, bd, be, bf, bg int32
	var bh, bi, bj, ah, bk, bl, bm, ai, bn, d, bo, bp, bq, br, aj, i int32
	var v, bs, I, bt, w, o, p, bu, bv, ak, bw, x, bx, al, by, am int32
	var an, y, j, z, A, ao, bz, ap, B, J, K, L, C, bA, bB, aq int32
	var N, ar, as, bC, bD, bE, O, P, Q, R, S, T, bF, bG, bH, bI int32
	var bJ, bK, g, bL, bM, bN int32
	h = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	c = l0
	D = l1
	U = h
	k = h
	V = h
	l = h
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
	ao = c + 16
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
	m.StepsLeft = b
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
	c = ay
	D = aE
	U = az
	k = aA
	V = aB
	l = aC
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
	m.StepsLeft = b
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
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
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
	C = c + 16
	goto c
M:
	F = E
	goto n
K:
	E = *(*int32)(unsafe.Add(a, uint32(c+96)))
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
		O = c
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
	a7 = *(*int32)(unsafe.Add(a, _consts[30]))
	s = a7
	t = ad
	goto S
T:
	if s == 0 {
		goto Z
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[31]))
	if a9 == 0 {
		H = s
		goto d
	}
	m.StepsLeft = b - 1
	ae = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ae
	u = ae
	goto U
Z:
	H = 28502544
	goto d
V:
	m.StepsLeft = b - 1
	bb = Fn11228(m, u)
	a = m.M
	b = m.StepsLeft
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
		C = c + 16
		goto c
	}
f:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aj = 0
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
	I = *(*int32)(unsafe.Add(a, uint32(c+96)))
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
	m.StepsLeft = b - 1
	bv = Fn9464(m, o, w, p)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bw = m.G1
	if bw == ak {
		O = c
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
	ap = c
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
	m.StepsLeft = b - 1
	Fn10073(m, N, 2140, D)
	a = m.M
	b = m.StepsLeft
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
func Fn4503(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, at, au, av, aw, ax, e, ay, az, aA, aB, aC, aD, aE, D, c int32
	var U, k, V, l, f, aF, aG, aH, aI, aJ, aK, aL, q, aM, aN, W int32
	var aO, r, n, aP, E, X, F, aQ, Y, G, aR, aS, aT, aU, aV, Z int32
	var aW, aX, aa, ab, aY, aZ, a0, a1, a2, a3, a4, ac, a5, a6, ad, a7 int32
	var s, t, a8, a9, ae, u, ba, af, bb, bc, ag, H, bd, be, bf, bg int32
	var bh, bi, bj, ah, bk, bl, bm, ai, bn, d, bo, bp, bq, br, aj, i int32
	var v, bs, I, bt, w, o, p, bu, bv, ak, bw, x, bx, al, by, am int32
	var an, y, j, z, A, ao, bz, ap, B, J, K, L, C, bA, bB, aq int32
	var N, ar, as, bC, bD, bE, O, P, Q, R, S, T, bF, bG, bH, bI int32
	var bJ, bK, g, bL, bM, bN int32
	h = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	D = l0
	c = l1
	U = h
	k = h
	V = h
	l = h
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
	ao = c + 16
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
	m.StepsLeft = b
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
	D = ay
	c = aE
	U = az
	k = aA
	V = aB
	l = aC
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
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = S
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 28
	m.StepsLeft = b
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
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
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
	C = c + 16
	goto c
M:
	F = E
	goto n
K:
	E = *(*int32)(unsafe.Add(a, uint32(c+96)))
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
		O = c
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
	a7 = *(*int32)(unsafe.Add(a, _consts[30]))
	s = a7
	t = ad
	goto S
T:
	if s == 0 {
		goto Z
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[31]))
	if a9 == 0 {
		H = s
		goto d
	}
	m.StepsLeft = b - 1
	ae = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ae
	u = ae
	goto U
Z:
	H = 28502544
	goto d
V:
	m.StepsLeft = b - 1
	bb = Fn11228(m, u)
	a = m.M
	b = m.StepsLeft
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
		C = c + 16
		goto c
	}
f:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aj = 0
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
	I = *(*int32)(unsafe.Add(a, uint32(c+96)))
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
	m.StepsLeft = b - 1
	bv = Fn9464(m, o, w, p)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bw = m.G1
	if bw == ak {
		O = c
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
	ap = c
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
	m.StepsLeft = b - 1
	Fn10073(m, N, 2145, D)
	a = m.M
	b = m.StepsLeft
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
func Fn4588(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ak, al, am, an, ao, i, ap, aq, ar, as, f, N, O, g, at int32
	var au, av, aw, ax, ay, az, z, aA, P, c, j, aB, aC, A, aD, aE int32
	var k, l, aF, Q, B, aG, aH, aI, aJ, aK, n, aL, aM, aN, aO, o int32
	var C, D, E, aP, aQ, aR, aS, aT, aU, aV, aW, R, S, aX, aY, T int32
	var aZ, a0, a1, a2, a3, a4, a5, p, a6, a7, a8, U, a9, q, ba, bb int32
	var V, r, e, s, bc, W, d, F, bd, be, bf, G, t, bg, H, bh int32
	var bi, bj, bk, bl, u, bm, bn, bo, bp, v, I, J, K, bq, br, bs int32
	var bt, bu, bv, bw, bx, X, Y, by, bz, Z, bA, bB, bC, bD, bE, bF int32
	var bG, w, bH, bI, bJ, aa, ab, bK, ac, bL, x, bM, ad, L, bN, ae int32
	var af, ag, ah, ai, bO, bP, bQ, bR, bS, bT, y, bU, bV, bW int32
	var aj, bX int64
	h = 0
	ak = m.G1
	if ak == 2 {
		goto i
	}
	f = l0
	N = h
	O = h
	g = h
j:
	at = m.G1
	if at == 2 {
		goto k
	}
	z = h
l:
	aA = m.G1
	if aA == 0 {
		goto m
	}
	c = N
	j = O
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	k = j
	l = g
p:
	aF = m.G1
	Q = 0
	if base.B2i32(aF == Q)|base.B2i32(z == Q) != 0 {
		goto q
	}
	q = c
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
	V = q
t:
	r = V
	e = k
	s = l
a:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	d = f
	F = r
v:
	bd = m.G1
	if bd == 0 {
		goto w
	}
	G = F
	t = e
x:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(z == 1) != 0 {
		goto y
	}
	ac = d
z:
	bL = m.G1
	if bL|ac&-3 == 0 {
		L = t
		goto c
	}
	x = t
b:
	bM = m.G1
	if bM != 0 {
		goto A
	}
	ad = 6
B:
	L = ad
c:
	bN = m.G1
	if bN == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = ap
	N = as
	O = aq
	g = ar
	goto j
d:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ai
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ah
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	m.StepsLeft = b
	return 0
k:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	z = az
	goto l
m:
	P = *(*int32)(unsafe.Add(a, uint32(f+12)))
	c = P
	j = P & 1
	goto n
o:
	if j != 0 {
		r = c
		e = j
		s = g
		goto a
	}
	if c == 0 {
		goto e
	}
	if c&2 != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aC&31 - 4
	switch A {
	case 0:
		goto D
	default:
	case 6, 11:
		r = c
		e = A
		s = g
		goto a
	}
e:
	aE = *(*int32)(unsafe.Add(a, _consts[32]))
	k = 0
	l = aE
	goto p
D:
	aj = *(*int64)(unsafe.Add(a, uint32(c+12)))
	aD = base.B2i32(uint64(aj&9223372036854775807) <= 9218868437227405311)
	if uint64(aj&9223372036854775807) <= 9218868437227405311 {
		r = aD
		e = A
		s = g
		goto a
	}
	m.StepsLeft = b
	return 0
q:
	B = 0
	aG = m.G1
	if aG == 2 {
		goto E
	}
	o = c
	C = l
	D = B
	E = B
F:
	aP = m.G1
	aQ = m.G1
	if aQ == 2 {
		goto G
	}
	R = B
H:
	if base.B2i32(aP == 0)|base.B2i32(R == 0) != 0 {
		goto I
	}
	T = o
J:
	aZ = m.G1
	if aZ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a9 = m.G1
	if a9 == 1 {
		ae = f
		af = c
		ag = k
		ah = l
		ai = 0
		goto d
	}
	q = U
	goto r
E:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aL
	C = aM
	D = aN
	E = aO
	goto F
L:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = E
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	U = 0
	goto f
G:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	R = aW
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	aX = Fn10948(m, o, C, D, E, S)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == S {
		goto L
	}
	T = aX
	goto J
K:
	U = T
	goto f
s:
	bb = base.B2i32(q&-3 == 0)
	if q&-3 == 0 {
		L = k
		goto c
	}
	V = bb
	goto t
u:
	W = *(*int32)(unsafe.Add(a, uint32(f+16)))
	d = W
	F = W & 1
	goto v
w:
	if F != 0 {
		x = e
		goto b
	}
	if d == 0 {
		goto g
	}
	if d&2 != 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	switch be&31 - 4 {
	case 0:
		goto M
	default:
	case 6, 11:
		x = e
		goto b
	}
g:
	bf = *(*int32)(unsafe.Add(a, _consts[32]))
	G = bf
	t = 0
	goto x
M:
	bX = *(*int64)(unsafe.Add(a, uint32(d+12)))
	if uint64(bX&9223372036854775807) <= 9218868437227405311 {
		x = e
		goto b
	}
	m.StepsLeft = b
	return 0
y:
	H = 0
	bh = m.G1
	if bh == 2 {
		goto N
	}
	v = d
	I = G
	J = H
	K = H
O:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto P
	}
	X = H
Q:
	if base.B2i32(bq == 0)|base.B2i32(X == 0) != 0 {
		goto R
	}
	Z = v
S:
	bA = m.G1
	if bA == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ab = 1
	bK = m.G1
	if bK == ab {
		ae = d
		af = G
		ag = t
		ah = s
		ai = ab
		goto d
	}
	ac = aa
	goto z
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = bm
	I = bn
	J = bo
	K = bp
	goto O
U:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	aa = 0
	goto h
P:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	X = bx
	goto Q
R:
	Y = 1
	m.StepsLeft = b - 1
	by = Fn10948(m, v, I, J, K, Y)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == Y {
		goto U
	}
	Z = by
	goto S
T:
	aa = Z
	goto h
A:
	ad = x
	goto B
C:
	m.StepsLeft = b
	return L
}
func Fn4591(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, az, aA, aB, aC, aD, g, aE, aF, aG, aH, aI, d, c, X, Y int32
	var e, aJ, aK, aL, aM, aN, aO, aP, h, aQ, aR, Z, q, i, aS, aa int32
	var r, ab, aT, ac, ad, aU, aV, s, j, aW, ae, aX, aY, aZ, a0, a1 int32
	var G, a2, a3, a4, t, H, u, a5, a6, a7, a8, a9, ba, bb, I, bc int32
	var af, bd, be, bf, ag, bg, bh, ah, bi, bj, bk, bl, bm, bn, J, bo int32
	var bp, bq, ai, br, aj, bs, bt, bu, bv, ak, bw, v, w, bx, by, bz int32
	var bA, bB, bC, K, bD, bE, bF, x, L, y, bG, bH, bI, bJ, bK, bL int32
	var bM, N, bN, al, bO, bP, bQ, am, bR, bS, an, bT, bU, bV, bW, bX int32
	var bY, O, bZ, b0, b1, ao, ap, b2, aq, b3, f, k, l, b4, ar, b5 int32
	var b6, b7, b8, b9, P, ca, cb, cc, n, Q, as, cd, ce, cf, cg, ch int32
	var ci, cj, R, ck, cl, z, at, cm, au, av, cn, co, cp, cq, S, cr int32
	var aw, cs, ct, ax, ay, cu, cv, cw, cx, cy, cz, T, cA, cB, cC, cD int32
	var cE, U, A, V, cF, cG, W, cH, cI, cJ, B, C, D, E, F, cK int32
	var cL, cM, cN, cO, cP, o, cQ, cR, cS int32
	_, _ = bf, bQ
	p = 0
	az = m.G1
	if az == 2 {
		goto i
	}
	d = l0
	c = l1
	X = p
	Y = p
	e = p
j:
	aJ = m.G1
	if aJ == 2 {
		goto k
	}
	h = p
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	q = X
	i = Y
n:
	aS = m.G1
	if aS == 0 {
		goto o
	}
	s = q
	j = e
p:
	aW = m.G1
	ae = 0
	if base.B2i32(aW == ae)|base.B2i32(h == ae) != 0 {
		goto q
	}
	aj = s
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	v = c
	w = aj
t:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	aq = v
v:
	b3 = m.G1
	if b3 == 0 {
		goto w
	}
	f = aq
	k = w
	l = j
b:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
y:
	cE = m.G1
	if cE == 0 {
		goto z
	}
	U = f
	A = k
	V = l
c:
	cF = m.G1
	if cF == 0 {
		goto A
	}
	W = d
B:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	cJ = m.G1
	if cJ == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aE
	c = aI
	X = aF
	Y = aG
	e = aH
	goto j
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = F
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 20
	m.StepsLeft = b
	return 0
k:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	h = aP
	goto l
m:
	aR = m.G0
	Z = aR - 16
	m.G0 = Z
	q = base.B2i32(c == 0)
	i = Z
	goto n
o:
	if q != 0 {
		f = c
		k = q
		l = e
		goto b
	}
	aa = c & 3
	if aa != 0 {
		f = c
		k = aa
		l = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&31 != 7 {
		f = c
		k = r
		l = e
		goto b
	}
	if r&8192 == 0 {
		goto F
	}
	ac = int32(uint32(r)>>15) & 127
	if ac != 2 {
		U = c
		A = ac
		V = e
		goto c
	}
	ad = c + 12
G:
	aU = *(*int32)(unsafe.Add(a, _consts[33]))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	s = aV
	j = aU
	goto p
F:
	ab = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ab != 2 {
		U = c
		A = ab
		V = e
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ad = aT
	goto G
q:
	aX = m.G1
	if aX == 2 {
		goto H
	}
	t = d
	H = j
	u = s
I:
	a5 = m.G1
	if a5 == 2 {
		goto J
	}
	I = 0
K:
	bc = m.G1
	af = 0
	if base.B2i32(bc == af)|base.B2i32(I == af) != 0 {
		goto L
	}
M:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(I == 1) != 0 {
		goto N
	}
O:
	bh = m.G1
	if bh == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	br = m.G1
	if br == 1 {
		B = d
		C = c
		D = s
		E = j
		F = 0
		goto a
	}
	aj = ai
	goto r
H:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	t = a2
	H = a3
	u = a4
	goto I
e:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ah
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = u
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	ai = 0
	goto d
J:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	I = bb
	goto K
L:
	m.StepsLeft = b - 1
	Fn10739(m, t)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		ah = 0
		goto e
	}
	goto M
N:
	m.StepsLeft = b - 1
	bf = Fn10743(m, t, H, u)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bg = m.G1
	if bg == ag {
		ah = ag
		goto e
	}
	goto O
P:
	ai = u
	goto d
s:
	bt = *(*int32)(unsafe.Add(a, _consts[34]))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bu&32 != 0 {
		goto Q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ak = bv
R:
	bw = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	v = bw
	w = bt
	goto t
Q:
	ak = c + 12
	goto R
u:
	by = m.G1
	if by == 2 {
		goto S
	}
	x = d
	L = w
	y = v
T:
	bG = m.G1
	if bG == 2 {
		goto U
	}
	N = 0
V:
	bN = m.G1
	al = 0
	if base.B2i32(bN == al)|base.B2i32(N == al) != 0 {
		goto W
	}
X:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(N == 1) != 0 {
		goto Y
	}
Z:
	bS = m.G1
	if bS == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = 1
	b2 = m.G1
	if b2 == ap {
		B = d
		C = v
		D = w
		E = j
		F = ap
		goto a
	}
	aq = ao
	goto v
S:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	bE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(K)+8))
	x = bD
	L = bE
	y = bF
	goto T
g:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = an
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = y
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	ao = 0
	goto f
U:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	N = bM
	goto V
W:
	m.StepsLeft = b - 1
	Fn10739(m, x)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		an = 0
		goto g
	}
	goto X
Y:
	m.StepsLeft = b - 1
	bQ = Fn10743(m, x, L, y)
	a = m.M
	b = m.StepsLeft
	am = 1
	bR = m.G1
	if bR == am {
		an = am
		goto g
	}
	goto Z
aa:
	ao = y
	goto f
w:
	m.G0 = i + 16
	m.StepsLeft = b
	return d
x:
	ar = 0
	b5 = m.G1
	if b5 == 2 {
		goto ab
	}
	n = f
	Q = 7
	as = ar
ac:
	cd = m.G1
	if cd == 2 {
		goto ad
	}
	R = ar
ae:
	ck = m.G1
	cl = m.G1
	if cl != 0 {
		goto af
	}
	z = base.B2i32(n != 10)
ag:
	if z != 0 {
		goto ah
	}
	at = 1
ai:
	if at != 0 {
		goto aj
	}
ak:
	cp = m.G1
	if cp == 0 {
		goto al
	}
	S = z
am:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(R == 1) != 0 {
		goto an
	}
ao:
	ct = m.G1
	if ct == 0 {
		goto ap
	}
aq:
	cD = m.G1
	if cD == 1 {
		B = d
		C = f
		D = k
		E = l
		F = 2
		goto a
	}
	goto y
ab:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	cb = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	n = ca
	Q = cb
	as = cc
	goto ac
h:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ay
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(T))) = n
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ax
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 12
	goto aq
ad:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	R = cj
	goto ae
af:
	z = as
	goto ag
ah:
	at = ck
	goto ai
aj:
	cm = m.G1
	au = 0
	if base.B2i32(cm == au)|base.B2i32(R == au) != 0 {
		goto ar
	}
as:
	co = m.G1
	if co == 0 {
		goto at
	}
	goto ak
ar:
	av = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, av)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		ax = z
		ay = av
		goto h
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	cq = Fn5143(m, n)
	a = m.M
	b = m.StepsLeft
	S = cq
	goto am
an:
	m.StepsLeft = b - 1
	Fn5142(m, n, S, Q)
	a = m.M
	b = m.StepsLeft
	aw = 1
	cs = m.G1
	if cs == aw {
		ax = S
		ay = aw
		goto h
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	cG = *(*int32)(unsafe.Add(a, _consts[3]))
	W = cG
	goto B
C:
	m.StepsLeft = b - 1
	Fn5099(m, W, 25284684, i)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		B = W
		C = U
		D = A
		E = V
		F = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bH, bI, bJ, bK, bL, t, bM, bN, bO, bP, bQ, u, i, ac, aT int32
	var j, bR, bS, bT, bU, bV, bW, bX, d, bY, v, bZ, H, b0, b1, I int32
	var k, b2, aU, ad, b3, b4, b5, b6, b7, J, b8, b9, ca, cb, ae, af int32
	var ag, ah, cc, cd, ce, cf, cg, ch, ci, cj, aV, aW, ck, cl, w, cm int32
	var cn, co, cp, cq, cr, cs, K, ct, cu, cv, aX, cw, x, cx, cy, aY int32
	var ai, aZ, cz, a0, a1, L, cA, y, cB, cC, cD, cE, cF, z, cG, cH int32
	var cI, cJ, cK, A, l, a2, a3, aj, cL, cM, cN, cO, cP, cQ, cR, N int32
	var cS, cT, a4, cU, cV, ak, c, cW, O, cX, a5, cY, cZ, P, c0, c1 int32
	var Q, c2, c3, a6, c4, al, c5, c6, c7, am, an, ao, c8, a7, c9, da int32
	var db, ap, aq, ar, as, at, dc, dd, de, df, dg, dh, B, di, dj, dk int32
	var a8, dl, dm, au, av, aw, dn, R, do, dp, dq, dr, ds, S, dt, du int32
	var dv, dw, ax, ay, az, aA, dx, dy, dz, dA, dB, dC, dD, dE, a9, ba int32
	var dF, dG, C, dH, dI, dJ, dK, dL, dM, dN, T, dO, dP, dQ, bb, dR int32
	var bc, dS, dT, bd, aB, be, dU, bf, dV, bg, bh, bi, e, aC, n, dW int32
	var dX, bj, aD, bk, dY, dZ, bl, U, D, d0, bm, d1, d2, d3, aE, bn int32
	var d4, bo, V, d5, W, d6, d7, d8, d9, ea, f, eb, ec, ed, ee, ef int32
	var eg, eh, aF, X, Y, aG, aH, Z, bp, ei, ej, ek, el, em, en, eo int32
	var aI, ep, eq, g, bq, aJ, E, er, br, bs, es, et, F, eu, ev, bt int32
	var aK, aL, ew, ex, bu, ey, ez, bv, bw, bx, by, eA, eB, eC, eD, eE int32
	var eF, h, eG, eH, eI, eJ, eK, eL, aM, bz, bA, bB, eM, bC, eN, eO int32
	var eP, eQ, eR, aN, eS, eT, eU, aa, aO, aP, eV, eW, eX, eY, eZ, e0 int32
	var e1, aQ, e2, bD, e3, e4, aR, e5, bE, e6, e7, bF, bG, e8, e9, fa int32
	var fb, fc, fd, aS, fe, ff, fg, fh, fi, o, p, q, r, s, fj, fk int32
	var fl, fm, fn, fo, G, fp, fq, fr int32
	_, _ = c9, ex
	ab = 0
	bH = m.G1
	if bH == 2 {
		goto k
	}
	u = l0
	i = l1
	ac = l2
	aT = ab
	j = ab
l:
	bR = m.G1
	if bR == 2 {
		goto m
	}
	d = ab
n:
	bY = m.G1
	if bY != 0 {
		goto o
	}
	v = base.B2i32(2 <= uint32(u))
p:
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	H = u
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	I = H
	k = v
t:
	b2 = m.G1
	aU = 0
	if base.B2i32(b2 == aU)|base.B2i32(d == aU) != 0 {
		goto u
	}
	x = I
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	L = i
x:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
z:
	dm = m.G1
	if dm == 0 {
		e = x
		aC = L
		n = k
		goto c
	}
	au = x
	av = L
	aw = k
A:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	bc = au
C:
	dS = m.G1
	if dS == 0 {
		goto D
	}
	bh = av
	bi = aw
E:
	e = bc
	aC = bh
	n = bi
c:
	dW = m.G1
	if dW == 0 {
		goto F
	}
	U = aC
	D = j
G:
	d0 = m.G1
	if D != 0 {
		goto H
	}
	bm = 1
I:
	if bm != 0 {
		goto J
	}
	V = U
K:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	eK = m.G1
	if eK == 0 {
		goto N
	}
	aM = e
	bz = V
	bA = n
	bB = D
O:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
Q:
	fi = m.G1
	if fi == 0 {
		goto R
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
	t = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = bM
	i = bQ
	ac = bN
	aT = bO
	j = bP
	goto l
a:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = s
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = r
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 20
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
	d = bX
	goto n
o:
	v = aT
	goto p
q:
	if v != 0 {
		aM = u
		bz = i
		bA = v
		bB = j
		goto O
	}
	H = base.B2i32(u == 0)
	goto r
s:
	if H != 0 {
		au = H
		av = i
		aw = v
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	I = b1
	k = 2309
	goto t
u:
	ad = 0
	b3 = m.G1
	if b3 == 2 {
		goto S
	}
	ae = 6
	af = I
	ag = ad
	ah = ad
T:
	cc = m.G1
	cd = m.G1
	if cd == 2 {
		goto U
	}
	aV = ad
V:
	if base.B2i32(cc == 0)|base.B2i32(aV == 0) != 0 {
		goto W
	}
	w = ah
X:
	cm = m.G1
	if cm == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cw = m.G1
	if cw == 1 {
		o = I
		p = i
		q = k
		r = j
		s = 0
		goto a
	}
	x = aX
	goto v
S:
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
	ae = b8
	af = b9
	ag = ca
	ah = cb
	goto T
Z:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aW
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ah
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aX = 0
	goto d
U:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aV = cj
	goto V
W:
	aW = 0
	m.StepsLeft = b - 1
	ck = Fn5665(m, aW, 20506, 16)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto Z
	}
	w = ck
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = ag
	*(*int32)(unsafe.Add(a, uint32(w+8))) = af
	*(*int32)(unsafe.Add(a, uint32(w+4))) = ae
	aX = w
	goto d
w:
	cy = m.G0
	aY = 16
	ai = cy - aY
	m.G0 = ai
	m.StepsLeft = b - 1
	aZ = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aZ
	cz = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	m.StepsLeft = b - 1
	a0 = Fn10862(m, cz)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + aY
	a1 = base.B2i32(base.B2i32(a0 != 0) == 0)
	if base.B2i32(a0 != 0) == 0 {
		e = x
		aC = a1
		n = k
		goto c
	}
	L = a1
	goto x
y:
	y = 0
	cB = m.G1
	if cB == 2 {
		goto aa
	}
	A = 25289323
	l = y
	a2 = y
	a3 = y
	aj = y
ab:
	cL = m.G1
	if cL == 2 {
		goto ac
	}
	N = y
ad:
	cS = m.G1
	if cS == 0 {
		goto ae
	}
	ak = a2
	c = a3
af:
	cW = m.G1
	if cW == 0 {
		goto ag
	}
	O = ak
ah:
	cX = m.G1
	a5 = 0
	if base.B2i32(cX == a5)|base.B2i32(N == a5) != 0 {
		goto ai
	}
	P = O
aj:
	c0 = m.G1
	if c0 == 0 {
		goto ak
	}
	Q = aj
al:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(N == 1) != 0 {
		goto am
	}
	al = l
an:
	c5 = m.G1
	if c5 == 0 {
		goto ao
	}
	am = A
	an = al
	ao = P
ap:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(N == 2) != 0 {
		goto aq
	}
e:
	db = m.G1
	if db == 0 {
		goto ar
	}
f:
	a8 = 1
	dl = m.G1
	if dl == a8 {
		o = x
		p = L
		q = k
		r = j
		s = a8
		goto a
	}
	goto z
aa:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 20
	cF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(z)))
	cH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = cG
	l = cK
	a2 = cH
	a3 = cI
	aj = cJ
	goto ab
b:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = at
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = as
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	goto f
ac:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	N = cR
	goto ad
ae:
	cT = m.G0
	a4 = cT - 16
	m.G0 = a4
	m.StepsLeft = b - 1
	cU = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	ak = base.B2i32(cV == 2)
	c = a4
	goto af
ag:
	if ak != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	O = c + 8
	goto ah
ai:
	m.StepsLeft = b - 1
	cY = Fn11179(m, O)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		ap = A
		aq = l
		ar = O
		as = aj
		at = 0
		goto b
	}
	P = cY
	goto aj
ak:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = c1
	goto al
am:
	m.StepsLeft = b - 1
	c3 = Fn5107(m, 0, P, Q, A, l)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	c4 = m.G1
	if c4 == a6 {
		ap = A
		aq = l
		ar = P
		as = Q
		at = a6
		goto b
	}
	al = c3
	goto an
ao:
	c6 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	c7 = *(*int32)(unsafe.Add(a, _consts[36]))
	am = c6
	an = c7
	ao = c + 12
	goto ap
aq:
	a7 = 1
	m.StepsLeft = b - 1
	c9 = Fn11034(m, am, an, a7, ao)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == a7 {
		ap = am
		aq = an
		ar = ao
		as = Q
		at = 2
		goto b
	}
	goto e
ar:
	m.G0 = c + 16
	goto f
B:
	R = 0
	do = m.G1
	if do == 2 {
		goto as
	}
	ax = 6
	ay = R
	az = R
	aA = R
at:
	dx = m.G1
	dy = m.G1
	if dy == 2 {
		goto au
	}
	a9 = R
av:
	if base.B2i32(dx == 0)|base.B2i32(a9 == 0) != 0 {
		goto aw
	}
	C = aA
ax:
	dH = m.G1
	if dH == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dR = m.G1
	if dR == 1 {
		o = au
		p = av
		q = aw
		r = j
		s = 2
		goto a
	}
	bc = bb
	goto C
as:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(S)))
	du = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ax = dt
	ay = du
	az = dv
	aA = dw
	goto at
az:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ba
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ax
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aA
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	bb = 0
	goto g
au:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	a9 = dE
	goto av
aw:
	ba = 0
	m.StepsLeft = b - 1
	dF = Fn5665(m, ba, 20506, 16)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto az
	}
	C = dF
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = az
	*(*int32)(unsafe.Add(a, uint32(C+8))) = ay
	*(*int32)(unsafe.Add(a, uint32(C+4))) = ax
	bb = C
	goto g
D:
	dT = m.G0
	bd = 16
	aB = dT - bd
	m.G0 = aB
	m.StepsLeft = b - 1
	be = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = be
	dU = *(*int32)(unsafe.Add(a, uint32(be+8)))
	m.StepsLeft = b - 1
	bf = Fn10862(m, dU)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + bd
	dV = base.B2i32(bf != 0)
	if bf != 0 {
		goto aA
	}
	bg = 2311
aB:
	bh = dV
	bi = bg
	goto E
aA:
	bg = 2310
	goto aB
F:
	dX = m.G0
	bj = 16
	aD = dX - bj
	m.G0 = aD
	m.StepsLeft = b - 1
	bk = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bk
	dY = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	dZ = Fn10862(m, dY)
	a = m.M
	b = m.StepsLeft
	m.G0 = aD + bj
	bl = 0
	U = bl
	D = base.B2i32(base.B2i32(dZ != 0) == bl)
	goto G
H:
	bm = d0
	goto I
J:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 3) != 0 {
		goto aC
	}
	aE = U
aD:
	if aE != 0 {
		goto aE
	}
	bn = 0
aF:
	d4 = m.G1
	if d4 != 0 {
		goto aG
	}
	bo = bn
aH:
	V = bo
	goto K
aC:
	m.StepsLeft = b - 1
	d2 = Fn8141(m)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		o = e
		p = U
		q = n
		r = D
		s = 3
		goto a
	}
	aE = d2
	goto aD
aE:
	bn = 2
	goto aF
aG:
	bo = aE
	goto aH
L:
	W = 0
	d6 = m.G1
	if d6 == 2 {
		goto aI
	}
	aF = ac
	X = 3169
	Y = W
	aG = n
	aH = e
	Z = V
	bp = W
aJ:
	ei = m.G1
	if ei == 2 {
		goto aK
	}
	aI = W
aL:
	ep = m.G1
	if ep == 0 {
		goto aM
	}
	aJ = aF
	E = bp
aN:
	er = m.G1
	br = 0
	if base.B2i32(er == br)|base.B2i32(aI == br) != 0 {
		goto aO
	}
	F = Y
aP:
	eu = m.G1
	if eu == 0 {
		goto aQ
	}
	aK = aJ
	aL = X
aR:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(aI == 1) != 0 {
		goto aS
	}
aT:
	ez = m.G1
	if ez == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eJ = m.G1
	if eJ == 1 {
		o = e
		p = V
		q = n
		r = D
		s = 4
		goto a
	}
	goto M
aI:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 28
	ea = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	ec = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aF = eb
	X = ec
	Y = ed
	aG = ee
	aH = ef
	Z = eg
	bp = eh
	goto aJ
i:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = by
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 28
	goto h
aK:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	aI = eo
	goto aL
aM:
	eq = m.G0
	g = eq - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aF
	bq = Z & 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bq
	aJ = bq
	E = g
	goto aN
aO:
	bs = 0
	m.StepsLeft = b - 1
	es = Fn8127(m, aG, aH, bs, -1)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		bv = aJ
		bw = X
		bx = Y
		by = bs
		goto i
	}
	F = es
	goto aP
aQ:
	if Z&2 != 0 {
		goto aV
	}
aW:
	bt = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = bt
	aK = E + 8
	aL = bt
	goto aR
aV:
	ev = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ev | 262144
	goto aW
aS:
	m.StepsLeft = b - 1
	ex = Fn11122(m, 5071, aK, F, aL)
	a = m.M
	b = m.StepsLeft
	bu = 1
	ey = m.G1
	if ey == bu {
		bv = aK
		bw = aL
		bx = F
		by = bu
		goto i
	}
	goto aT
aU:
	m.G0 = E + 32
	goto h
N:
	eL = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b
	return eL
P:
	bC = 0
	eN = m.G1
	if eN == 2 {
		goto aX
	}
	aa = aM
	aO = bC
	aP = 1
aY:
	eV = m.G1
	if eV == 2 {
		goto aZ
	}
	aQ = bC
a0:
	e2 = m.G1
	bD = 0
	if base.B2i32(e2 == bD)|base.B2i32(aQ == bD) != 0 {
		goto a1
	}
	aR = aa
a2:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(aQ == 1) != 0 {
		goto a3
	}
a4:
	e7 = m.G1
	if e7 == 0 {
		goto a5
	}
a6:
	fh = m.G1
	if fh == 1 {
		o = aM
		p = bz
		q = bA
		r = bB
		s = 5
		goto a
	}
	goto Q
aX:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aN)))
	eT = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	aa = eS
	aO = eT
	aP = eU
	goto aY
j:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bG
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bF
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aP
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 12
	goto a6
aZ:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	aQ = e1
	goto a0
a1:
	m.StepsLeft = b - 1
	e3 = Fn10881(m, aa, aO, aP)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		bF = aa
		bG = 0
		goto j
	}
	aR = e3
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5273(m, aR)
	a = m.M
	b = m.StepsLeft
	bE = 1
	e6 = m.G1
	if e6 == bE {
		bF = aR
		bG = bE
		goto j
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, bH, bI, bJ, bK, bL, t, bM, bN, bO, bP, bQ, u, i, ad, aT int32
	var j, bR, bS, bT, bU, bV, bW, bX, d, bY, v, bZ, I, b0, b1, J int32
	var k, b2, aU, K, b3, b4, b5, b6, b7, L, b8, b9, ca, cb, ae, af int32
	var ag, ah, cc, cd, ce, cf, cg, ch, ci, cj, aV, aW, ck, cl, w, cm int32
	var cn, co, cp, cq, cr, cs, N, ct, cu, cv, aX, cw, x, cx, cy, aY int32
	var ai, aZ, cz, a0, a1, O, cA, y, cB, cC, cD, cE, cF, z, cG, cH int32
	var cI, cJ, cK, A, l, a2, a3, aj, cL, cM, cN, cO, cP, cQ, cR, P int32
	var cS, cT, a4, cU, cV, ak, c, cW, Q, cX, a5, cY, cZ, R, c0, c1 int32
	var S, c2, c3, a6, c4, al, c5, c6, c7, am, an, ao, c8, a7, c9, da int32
	var db, ap, aq, ar, as, at, dc, dd, de, df, dg, dh, B, di, dj, dk int32
	var a8, dl, dm, au, av, aw, dn, C, do, dp, dq, dr, ds, T, dt, du int32
	var dv, dw, ax, ay, az, aA, dx, dy, dz, dA, dB, dC, dD, dE, a9, ba int32
	var dF, dG, D, dH, dI, dJ, dK, dL, dM, dN, U, dO, dP, dQ, bb, dR int32
	var bc, dS, dT, bd, aB, be, dU, bf, dV, bg, bh, bi, e, aC, n, dW int32
	var dX, bj, aD, bk, dY, dZ, bl, V, E, d0, bm, d1, d2, d3, aE, bn int32
	var d4, bo, W, d5, X, d6, d7, d8, d9, ea, f, eb, ec, ed, ee, ef int32
	var eg, eh, aF, Y, Z, aG, aH, aa, bp, ei, ej, ek, el, em, en, eo int32
	var aI, ep, eq, g, bq, aJ, F, er, br, bs, es, et, G, eu, ev, bt int32
	var aK, aL, ew, ex, bu, ey, ez, bv, bw, bx, by, eA, eB, eC, eD, eE int32
	var eF, h, eG, eH, eI, eJ, eK, eL, aM, bz, bA, bB, eM, bC, eN, eO int32
	var eP, eQ, eR, aN, eS, eT, eU, ab, aO, aP, eV, eW, eX, eY, eZ, e0 int32
	var e1, aQ, e2, bD, e3, e4, aR, e5, bE, e6, e7, bF, bG, e8, e9, fa int32
	var fb, fc, fd, aS, fe, ff, fg, fh, fi, o, p, q, r, s, fj, fk int32
	var fl, fm, fn, fo, H, fp, fq, fr int32
	_, _ = c9, ex
	ac = 0
	bH = m.G1
	if bH == 2 {
		goto k
	}
	u = l0
	i = l1
	ad = l2
	aT = ac
	j = ac
l:
	bR = m.G1
	if bR == 2 {
		goto m
	}
	d = ac
n:
	bY = m.G1
	if bY != 0 {
		goto o
	}
	v = base.B2i32(2 <= uint32(u))
p:
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	I = u
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	J = I
	k = v
t:
	b2 = m.G1
	aU = 0
	if base.B2i32(b2 == aU)|base.B2i32(d == aU) != 0 {
		goto u
	}
	x = J
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	O = i
x:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
z:
	dm = m.G1
	if dm == 0 {
		e = x
		aC = O
		n = k
		goto c
	}
	au = x
	av = O
	aw = k
A:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	bc = au
C:
	dS = m.G1
	if dS == 0 {
		goto D
	}
	bh = av
	bi = aw
E:
	e = bc
	aC = bh
	n = bi
c:
	dW = m.G1
	if dW == 0 {
		goto F
	}
	V = aC
	E = j
G:
	d0 = m.G1
	if E != 0 {
		goto H
	}
	bm = 1
I:
	if bm != 0 {
		goto J
	}
	W = V
K:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	eK = m.G1
	if eK == 0 {
		goto N
	}
	aM = e
	bz = W
	bA = n
	bB = E
O:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
Q:
	fi = m.G1
	if fi == 0 {
		goto R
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
	t = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = bM
	i = bQ
	ad = bN
	aT = bO
	j = bP
	goto l
a:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = s
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = r
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 20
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
	d = bX
	goto n
o:
	v = aT
	goto p
q:
	if v != 0 {
		aM = u
		bz = i
		bA = v
		bB = j
		goto O
	}
	I = base.B2i32(u == 0)
	goto r
s:
	if I != 0 {
		au = I
		av = i
		aw = v
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	J = b1
	k = 2312
	goto t
u:
	K = 0
	b3 = m.G1
	if b3 == 2 {
		goto S
	}
	ae = K
	af = J
	ag = K
	ah = K
T:
	cc = m.G1
	cd = m.G1
	if cd == 2 {
		goto U
	}
	aV = K
V:
	if base.B2i32(cc == 0)|base.B2i32(aV == 0) != 0 {
		goto W
	}
	w = ah
X:
	cm = m.G1
	if cm == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cw = m.G1
	if cw == 1 {
		o = J
		p = i
		q = k
		r = j
		s = 0
		goto a
	}
	x = aX
	goto v
S:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	b9 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ae = b8
	af = b9
	ag = ca
	ah = cb
	goto T
Z:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aW
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ae
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ah
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aX = 0
	goto d
U:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aV = cj
	goto V
W:
	aW = 0
	m.StepsLeft = b - 1
	ck = Fn5665(m, aW, 20506, 16)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto Z
	}
	w = ck
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = ag
	*(*int32)(unsafe.Add(a, uint32(w+8))) = af
	*(*int32)(unsafe.Add(a, uint32(w+4))) = ae
	aX = w
	goto d
w:
	cy = m.G0
	aY = 16
	ai = cy - aY
	m.G0 = ai
	m.StepsLeft = b - 1
	aZ = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aZ
	cz = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	m.StepsLeft = b - 1
	a0 = Fn10862(m, cz)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + aY
	a1 = base.B2i32(base.B2i32(a0 != 0) == 0)
	if base.B2i32(a0 != 0) == 0 {
		e = x
		aC = a1
		n = k
		goto c
	}
	O = a1
	goto x
y:
	y = 0
	cB = m.G1
	if cB == 2 {
		goto aa
	}
	A = 25289323
	l = y
	a2 = y
	a3 = y
	aj = y
ab:
	cL = m.G1
	if cL == 2 {
		goto ac
	}
	P = y
ad:
	cS = m.G1
	if cS == 0 {
		goto ae
	}
	ak = a2
	c = a3
af:
	cW = m.G1
	if cW == 0 {
		goto ag
	}
	Q = ak
ah:
	cX = m.G1
	a5 = 0
	if base.B2i32(cX == a5)|base.B2i32(P == a5) != 0 {
		goto ai
	}
	R = Q
aj:
	c0 = m.G1
	if c0 == 0 {
		goto ak
	}
	S = aj
al:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(P == 1) != 0 {
		goto am
	}
	al = l
an:
	c5 = m.G1
	if c5 == 0 {
		goto ao
	}
	am = A
	an = al
	ao = R
ap:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(P == 2) != 0 {
		goto aq
	}
e:
	db = m.G1
	if db == 0 {
		goto ar
	}
f:
	a8 = 1
	dl = m.G1
	if dl == a8 {
		o = x
		p = O
		q = k
		r = j
		s = a8
		goto a
	}
	goto z
aa:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 20
	cF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(z)))
	cH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = cG
	l = cK
	a2 = cH
	a3 = cI
	aj = cJ
	goto ab
b:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = at
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = as
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	goto f
ac:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	P = cR
	goto ad
ae:
	cT = m.G0
	a4 = cT - 16
	m.G0 = a4
	m.StepsLeft = b - 1
	cU = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	ak = base.B2i32(cV == 2)
	c = a4
	goto af
ag:
	if ak != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	Q = c + 8
	goto ah
ai:
	m.StepsLeft = b - 1
	cY = Fn11179(m, Q)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		ap = A
		aq = l
		ar = Q
		as = aj
		at = 0
		goto b
	}
	R = cY
	goto aj
ak:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = c1
	goto al
am:
	m.StepsLeft = b - 1
	c3 = Fn5107(m, 0, R, S, A, l)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	c4 = m.G1
	if c4 == a6 {
		ap = A
		aq = l
		ar = R
		as = S
		at = a6
		goto b
	}
	al = c3
	goto an
ao:
	c6 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	c7 = *(*int32)(unsafe.Add(a, _consts[36]))
	am = c6
	an = c7
	ao = c + 12
	goto ap
aq:
	a7 = 1
	m.StepsLeft = b - 1
	c9 = Fn11034(m, am, an, a7, ao)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == a7 {
		ap = am
		aq = an
		ar = ao
		as = S
		at = 2
		goto b
	}
	goto e
ar:
	m.G0 = c + 16
	goto f
B:
	C = 0
	do = m.G1
	if do == 2 {
		goto as
	}
	ax = C
	ay = C
	az = C
	aA = C
at:
	dx = m.G1
	dy = m.G1
	if dy == 2 {
		goto au
	}
	a9 = C
av:
	if base.B2i32(dx == 0)|base.B2i32(a9 == 0) != 0 {
		goto aw
	}
	D = aA
ax:
	dH = m.G1
	if dH == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dR = m.G1
	if dR == 1 {
		o = au
		p = av
		q = aw
		r = j
		s = 2
		goto a
	}
	bc = bb
	goto C
as:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(T)))
	du = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ax = dt
	ay = du
	az = dv
	aA = dw
	goto at
az:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ba
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ax
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aA
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	bb = 0
	goto g
au:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	a9 = dE
	goto av
aw:
	ba = 0
	m.StepsLeft = b - 1
	dF = Fn5665(m, ba, 20506, 16)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto az
	}
	D = dF
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = az
	*(*int32)(unsafe.Add(a, uint32(D+8))) = ay
	*(*int32)(unsafe.Add(a, uint32(D+4))) = ax
	bb = D
	goto g
D:
	dT = m.G0
	bd = 16
	aB = dT - bd
	m.G0 = aB
	m.StepsLeft = b - 1
	be = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = be
	dU = *(*int32)(unsafe.Add(a, uint32(be+8)))
	m.StepsLeft = b - 1
	bf = Fn10862(m, dU)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + bd
	dV = base.B2i32(bf != 0)
	if bf != 0 {
		goto aA
	}
	bg = 2314
aB:
	bh = dV
	bi = bg
	goto E
aA:
	bg = 2313
	goto aB
F:
	dX = m.G0
	bj = 16
	aD = dX - bj
	m.G0 = aD
	m.StepsLeft = b - 1
	bk = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bk
	dY = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	dZ = Fn10862(m, dY)
	a = m.M
	b = m.StepsLeft
	m.G0 = aD + bj
	bl = 0
	V = bl
	E = base.B2i32(base.B2i32(dZ != 0) == bl)
	goto G
H:
	bm = d0
	goto I
J:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 3) != 0 {
		goto aC
	}
	aE = V
aD:
	if aE != 0 {
		goto aE
	}
	bn = 0
aF:
	d4 = m.G1
	if d4 != 0 {
		goto aG
	}
	bo = bn
aH:
	W = bo
	goto K
aC:
	m.StepsLeft = b - 1
	d2 = Fn8141(m)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		o = e
		p = V
		q = n
		r = E
		s = 3
		goto a
	}
	aE = d2
	goto aD
aE:
	bn = 2
	goto aF
aG:
	bo = aE
	goto aH
L:
	X = 0
	d6 = m.G1
	if d6 == 2 {
		goto aI
	}
	aF = ad
	Y = 3169
	Z = X
	aG = n
	aH = e
	aa = W
	bp = X
aJ:
	ei = m.G1
	if ei == 2 {
		goto aK
	}
	aI = X
aL:
	ep = m.G1
	if ep == 0 {
		goto aM
	}
	aJ = aF
	F = bp
aN:
	er = m.G1
	br = 0
	if base.B2i32(er == br)|base.B2i32(aI == br) != 0 {
		goto aO
	}
	G = Z
aP:
	eu = m.G1
	if eu == 0 {
		goto aQ
	}
	aK = aJ
	aL = Y
aR:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(aI == 1) != 0 {
		goto aS
	}
aT:
	ez = m.G1
	if ez == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eJ = m.G1
	if eJ == 1 {
		o = e
		p = W
		q = n
		r = E
		s = 4
		goto a
	}
	goto M
aI:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 28
	ea = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	ec = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aF = eb
	Y = ec
	Z = ed
	aG = ee
	aH = ef
	aa = eg
	bp = eh
	goto aJ
i:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = by
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = F
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 28
	goto h
aK:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	aI = eo
	goto aL
aM:
	eq = m.G0
	g = eq - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aF
	bq = aa & 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bq
	aJ = bq
	F = g
	goto aN
aO:
	bs = 0
	m.StepsLeft = b - 1
	es = Fn8127(m, aG, aH, bs, -1)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		bv = aJ
		bw = Y
		bx = Z
		by = bs
		goto i
	}
	G = es
	goto aP
aQ:
	if aa&2 != 0 {
		goto aV
	}
aW:
	bt = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = bt
	aK = F + 8
	aL = bt
	goto aR
aV:
	ev = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ev | 262144
	goto aW
aS:
	m.StepsLeft = b - 1
	ex = Fn11122(m, 5071, aK, G, aL)
	a = m.M
	b = m.StepsLeft
	bu = 1
	ey = m.G1
	if ey == bu {
		bv = aK
		bw = aL
		bx = G
		by = bu
		goto i
	}
	goto aT
aU:
	m.G0 = F + 32
	goto h
N:
	eL = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b
	return eL
P:
	bC = 0
	eN = m.G1
	if eN == 2 {
		goto aX
	}
	ab = aM
	aO = bC
	aP = 1
aY:
	eV = m.G1
	if eV == 2 {
		goto aZ
	}
	aQ = bC
a0:
	e2 = m.G1
	bD = 0
	if base.B2i32(e2 == bD)|base.B2i32(aQ == bD) != 0 {
		goto a1
	}
	aR = ab
a2:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(aQ == 1) != 0 {
		goto a3
	}
a4:
	e7 = m.G1
	if e7 == 0 {
		goto a5
	}
a6:
	fh = m.G1
	if fh == 1 {
		o = aM
		p = bz
		q = bA
		r = bB
		s = 5
		goto a
	}
	goto Q
aX:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aN)))
	eT = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ab = eS
	aO = eT
	aP = eU
	goto aY
j:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bG
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bF
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aP
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 12
	goto a6
aZ:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	aQ = e1
	goto a0
a1:
	m.StepsLeft = b - 1
	e3 = Fn10881(m, ab, aO, aP)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		bF = ab
		bG = 0
		goto j
	}
	aR = e3
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5273(m, aR)
	a = m.M
	b = m.StepsLeft
	bE = 1
	e6 = m.G1
	if e6 == bE {
		bF = aR
		bG = bE
		goto j
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bH, bI, bJ, bK, bL, t, bM, bN, bO, bP, bQ, u, i, ac, aT int32
	var j, bR, bS, bT, bU, bV, bW, bX, d, bY, v, bZ, H, b0, b1, I int32
	var k, b2, aU, ad, b3, b4, b5, b6, b7, J, b8, b9, ca, cb, ae, af int32
	var ag, ah, cc, cd, ce, cf, cg, ch, ci, cj, aV, aW, ck, cl, w, cm int32
	var cn, co, cp, cq, cr, cs, K, ct, cu, cv, aX, cw, x, cx, cy, aY int32
	var ai, aZ, cz, a0, a1, L, cA, y, cB, cC, cD, cE, cF, z, cG, cH int32
	var cI, cJ, cK, A, l, a2, a3, aj, cL, cM, cN, cO, cP, cQ, cR, N int32
	var cS, cT, a4, cU, cV, ak, c, cW, O, cX, a5, cY, cZ, P, c0, c1 int32
	var Q, c2, c3, a6, c4, al, c5, c6, c7, am, an, ao, c8, a7, c9, da int32
	var db, ap, aq, ar, as, at, dc, dd, de, df, dg, dh, B, di, dj, dk int32
	var a8, dl, dm, au, av, aw, dn, R, do, dp, dq, dr, ds, S, dt, du int32
	var dv, dw, ax, ay, az, aA, dx, dy, dz, dA, dB, dC, dD, dE, a9, ba int32
	var dF, dG, C, dH, dI, dJ, dK, dL, dM, dN, T, dO, dP, dQ, bb, dR int32
	var bc, dS, dT, bd, aB, be, dU, bf, dV, bg, bh, bi, e, aC, n, dW int32
	var dX, bj, aD, bk, dY, dZ, bl, U, D, d0, bm, d1, d2, d3, aE, bn int32
	var d4, bo, V, d5, W, d6, d7, d8, d9, ea, f, eb, ec, ed, ee, ef int32
	var eg, eh, aF, X, Y, aG, aH, Z, bp, ei, ej, ek, el, em, en, eo int32
	var aI, ep, eq, g, bq, aJ, E, er, br, bs, es, et, F, eu, ev, bt int32
	var aK, aL, ew, ex, bu, ey, ez, bv, bw, bx, by, eA, eB, eC, eD, eE int32
	var eF, h, eG, eH, eI, eJ, eK, eL, aM, bz, bA, bB, eM, bC, eN, eO int32
	var eP, eQ, eR, aN, eS, eT, eU, aa, aO, aP, eV, eW, eX, eY, eZ, e0 int32
	var e1, aQ, e2, bD, e3, e4, aR, e5, bE, e6, e7, bF, bG, e8, e9, fa int32
	var fb, fc, fd, aS, fe, ff, fg, fh, fi, o, p, q, r, s, fj, fk int32
	var fl, fm, fn, fo, G, fp, fq, fr int32
	_, _ = c9, ex
	ab = 0
	bH = m.G1
	if bH == 2 {
		goto k
	}
	u = l0
	i = l1
	ac = l2
	aT = ab
	j = ab
l:
	bR = m.G1
	if bR == 2 {
		goto m
	}
	d = ab
n:
	bY = m.G1
	if bY != 0 {
		goto o
	}
	v = base.B2i32(2 <= uint32(u))
p:
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	H = u
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	I = H
	k = v
t:
	b2 = m.G1
	aU = 0
	if base.B2i32(b2 == aU)|base.B2i32(d == aU) != 0 {
		goto u
	}
	x = I
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	L = i
x:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
z:
	dm = m.G1
	if dm == 0 {
		e = x
		aC = L
		n = k
		goto c
	}
	au = x
	av = L
	aw = k
A:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	bc = au
C:
	dS = m.G1
	if dS == 0 {
		goto D
	}
	bh = av
	bi = aw
E:
	e = bc
	aC = bh
	n = bi
c:
	dW = m.G1
	if dW == 0 {
		goto F
	}
	U = aC
	D = j
G:
	d0 = m.G1
	if D != 0 {
		goto H
	}
	bm = 1
I:
	if bm != 0 {
		goto J
	}
	V = U
K:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	eK = m.G1
	if eK == 0 {
		goto N
	}
	aM = e
	bz = V
	bA = n
	bB = D
O:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
Q:
	fi = m.G1
	if fi == 0 {
		goto R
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
	t = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = bM
	i = bQ
	ac = bN
	aT = bO
	j = bP
	goto l
a:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = s
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = r
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 20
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
	d = bX
	goto n
o:
	v = aT
	goto p
q:
	if v != 0 {
		aM = u
		bz = i
		bA = v
		bB = j
		goto O
	}
	H = base.B2i32(u == 0)
	goto r
s:
	if H != 0 {
		au = H
		av = i
		aw = v
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	I = b1
	k = 2318
	goto t
u:
	ad = 0
	b3 = m.G1
	if b3 == 2 {
		goto S
	}
	ae = 6
	af = I
	ag = ad
	ah = ad
T:
	cc = m.G1
	cd = m.G1
	if cd == 2 {
		goto U
	}
	aV = ad
V:
	if base.B2i32(cc == 0)|base.B2i32(aV == 0) != 0 {
		goto W
	}
	w = ah
X:
	cm = m.G1
	if cm == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cw = m.G1
	if cw == 1 {
		o = I
		p = i
		q = k
		r = j
		s = 0
		goto a
	}
	x = aX
	goto v
S:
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
	ae = b8
	af = b9
	ag = ca
	ah = cb
	goto T
Z:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aW
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ah
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aX = 0
	goto d
U:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aV = cj
	goto V
W:
	aW = 0
	m.StepsLeft = b - 1
	ck = Fn5665(m, aW, 20506, 16)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto Z
	}
	w = ck
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = ag
	*(*int32)(unsafe.Add(a, uint32(w+8))) = af
	*(*int32)(unsafe.Add(a, uint32(w+4))) = ae
	aX = w
	goto d
w:
	cy = m.G0
	aY = 16
	ai = cy - aY
	m.G0 = ai
	m.StepsLeft = b - 1
	aZ = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aZ
	cz = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	m.StepsLeft = b - 1
	a0 = Fn10862(m, cz)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + aY
	a1 = base.B2i32(base.B2i32(a0 != 0) == 0)
	if base.B2i32(a0 != 0) == 0 {
		e = x
		aC = a1
		n = k
		goto c
	}
	L = a1
	goto x
y:
	y = 0
	cB = m.G1
	if cB == 2 {
		goto aa
	}
	A = 25289323
	l = y
	a2 = y
	a3 = y
	aj = y
ab:
	cL = m.G1
	if cL == 2 {
		goto ac
	}
	N = y
ad:
	cS = m.G1
	if cS == 0 {
		goto ae
	}
	ak = a2
	c = a3
af:
	cW = m.G1
	if cW == 0 {
		goto ag
	}
	O = ak
ah:
	cX = m.G1
	a5 = 0
	if base.B2i32(cX == a5)|base.B2i32(N == a5) != 0 {
		goto ai
	}
	P = O
aj:
	c0 = m.G1
	if c0 == 0 {
		goto ak
	}
	Q = aj
al:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(N == 1) != 0 {
		goto am
	}
	al = l
an:
	c5 = m.G1
	if c5 == 0 {
		goto ao
	}
	am = A
	an = al
	ao = P
ap:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(N == 2) != 0 {
		goto aq
	}
e:
	db = m.G1
	if db == 0 {
		goto ar
	}
f:
	a8 = 1
	dl = m.G1
	if dl == a8 {
		o = x
		p = L
		q = k
		r = j
		s = a8
		goto a
	}
	goto z
aa:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 20
	cF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(z)))
	cH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = cG
	l = cK
	a2 = cH
	a3 = cI
	aj = cJ
	goto ab
b:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = at
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = as
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	goto f
ac:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	N = cR
	goto ad
ae:
	cT = m.G0
	a4 = cT - 16
	m.G0 = a4
	m.StepsLeft = b - 1
	cU = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	ak = base.B2i32(cV == 2)
	c = a4
	goto af
ag:
	if ak != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	O = c + 8
	goto ah
ai:
	m.StepsLeft = b - 1
	cY = Fn11179(m, O)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		ap = A
		aq = l
		ar = O
		as = aj
		at = 0
		goto b
	}
	P = cY
	goto aj
ak:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = c1
	goto al
am:
	m.StepsLeft = b - 1
	c3 = Fn5107(m, 0, P, Q, A, l)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	c4 = m.G1
	if c4 == a6 {
		ap = A
		aq = l
		ar = P
		as = Q
		at = a6
		goto b
	}
	al = c3
	goto an
ao:
	c6 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	c7 = *(*int32)(unsafe.Add(a, _consts[36]))
	am = c6
	an = c7
	ao = c + 12
	goto ap
aq:
	a7 = 1
	m.StepsLeft = b - 1
	c9 = Fn11034(m, am, an, a7, ao)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == a7 {
		ap = am
		aq = an
		ar = ao
		as = Q
		at = 2
		goto b
	}
	goto e
ar:
	m.G0 = c + 16
	goto f
B:
	R = 0
	do = m.G1
	if do == 2 {
		goto as
	}
	ax = 6
	ay = R
	az = R
	aA = R
at:
	dx = m.G1
	dy = m.G1
	if dy == 2 {
		goto au
	}
	a9 = R
av:
	if base.B2i32(dx == 0)|base.B2i32(a9 == 0) != 0 {
		goto aw
	}
	C = aA
ax:
	dH = m.G1
	if dH == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dR = m.G1
	if dR == 1 {
		o = au
		p = av
		q = aw
		r = j
		s = 2
		goto a
	}
	bc = bb
	goto C
as:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(S)))
	du = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ax = dt
	ay = du
	az = dv
	aA = dw
	goto at
az:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ba
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ax
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aA
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	bb = 0
	goto g
au:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	a9 = dE
	goto av
aw:
	ba = 0
	m.StepsLeft = b - 1
	dF = Fn5665(m, ba, 20506, 16)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto az
	}
	C = dF
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = az
	*(*int32)(unsafe.Add(a, uint32(C+8))) = ay
	*(*int32)(unsafe.Add(a, uint32(C+4))) = ax
	bb = C
	goto g
D:
	dT = m.G0
	bd = 16
	aB = dT - bd
	m.G0 = aB
	m.StepsLeft = b - 1
	be = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = be
	dU = *(*int32)(unsafe.Add(a, uint32(be+8)))
	m.StepsLeft = b - 1
	bf = Fn10862(m, dU)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + bd
	dV = base.B2i32(bf != 0)
	if bf != 0 {
		goto aA
	}
	bg = 2320
aB:
	bh = dV
	bi = bg
	goto E
aA:
	bg = 2319
	goto aB
F:
	dX = m.G0
	bj = 16
	aD = dX - bj
	m.G0 = aD
	m.StepsLeft = b - 1
	bk = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bk
	dY = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	dZ = Fn10862(m, dY)
	a = m.M
	b = m.StepsLeft
	m.G0 = aD + bj
	bl = 0
	U = bl
	D = base.B2i32(base.B2i32(dZ != 0) == bl)
	goto G
H:
	bm = d0
	goto I
J:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 3) != 0 {
		goto aC
	}
	aE = U
aD:
	if aE != 0 {
		goto aE
	}
	bn = 0
aF:
	d4 = m.G1
	if d4 != 0 {
		goto aG
	}
	bo = bn
aH:
	V = bo
	goto K
aC:
	m.StepsLeft = b - 1
	d2 = Fn8141(m)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		o = e
		p = U
		q = n
		r = D
		s = 3
		goto a
	}
	aE = d2
	goto aD
aE:
	bn = 2
	goto aF
aG:
	bo = aE
	goto aH
L:
	W = 0
	d6 = m.G1
	if d6 == 2 {
		goto aI
	}
	aF = ac
	X = 3169
	Y = W
	aG = n
	aH = e
	Z = V
	bp = W
aJ:
	ei = m.G1
	if ei == 2 {
		goto aK
	}
	aI = W
aL:
	ep = m.G1
	if ep == 0 {
		goto aM
	}
	aJ = aF
	E = bp
aN:
	er = m.G1
	br = 0
	if base.B2i32(er == br)|base.B2i32(aI == br) != 0 {
		goto aO
	}
	F = Y
aP:
	eu = m.G1
	if eu == 0 {
		goto aQ
	}
	aK = aJ
	aL = X
aR:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(aI == 1) != 0 {
		goto aS
	}
aT:
	ez = m.G1
	if ez == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eJ = m.G1
	if eJ == 1 {
		o = e
		p = V
		q = n
		r = D
		s = 4
		goto a
	}
	goto M
aI:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 28
	ea = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	ec = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aF = eb
	X = ec
	Y = ed
	aG = ee
	aH = ef
	Z = eg
	bp = eh
	goto aJ
i:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = by
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 28
	goto h
aK:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	aI = eo
	goto aL
aM:
	eq = m.G0
	g = eq - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aF
	bq = Z & 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bq
	aJ = bq
	E = g
	goto aN
aO:
	bs = 0
	m.StepsLeft = b - 1
	es = Fn8127(m, aG, aH, bs, -1)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		bv = aJ
		bw = X
		bx = Y
		by = bs
		goto i
	}
	F = es
	goto aP
aQ:
	if Z&2 != 0 {
		goto aV
	}
aW:
	bt = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = bt
	aK = E + 8
	aL = bt
	goto aR
aV:
	ev = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ev | 262144
	goto aW
aS:
	m.StepsLeft = b - 1
	ex = Fn11122(m, 5071, aK, F, aL)
	a = m.M
	b = m.StepsLeft
	bu = 1
	ey = m.G1
	if ey == bu {
		bv = aK
		bw = aL
		bx = F
		by = bu
		goto i
	}
	goto aT
aU:
	m.G0 = E + 32
	goto h
N:
	eL = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b
	return eL
P:
	bC = 0
	eN = m.G1
	if eN == 2 {
		goto aX
	}
	aa = aM
	aO = bC
	aP = 1
aY:
	eV = m.G1
	if eV == 2 {
		goto aZ
	}
	aQ = bC
a0:
	e2 = m.G1
	bD = 0
	if base.B2i32(e2 == bD)|base.B2i32(aQ == bD) != 0 {
		goto a1
	}
	aR = aa
a2:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(aQ == 1) != 0 {
		goto a3
	}
a4:
	e7 = m.G1
	if e7 == 0 {
		goto a5
	}
a6:
	fh = m.G1
	if fh == 1 {
		o = aM
		p = bz
		q = bA
		r = bB
		s = 5
		goto a
	}
	goto Q
aX:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aN)))
	eT = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	aa = eS
	aO = eT
	aP = eU
	goto aY
j:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bG
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bF
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aP
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 12
	goto a6
aZ:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	aQ = e1
	goto a0
a1:
	m.StepsLeft = b - 1
	e3 = Fn10881(m, aa, aO, aP)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		bF = aa
		bG = 0
		goto j
	}
	aR = e3
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5273(m, aR)
	a = m.M
	b = m.StepsLeft
	bE = 1
	e6 = m.G1
	if e6 == bE {
		bF = aR
		bG = bE
		goto j
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4894(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, P, Q, R, S, T, p, U, V, W, X, c, z, h, A, Y int32
	var Z, aa, ab, ac, ad, ae, i, af, ag, B, d, j, ah, ai, C, D int32
	var E, k, e, aj, v, F, ak, G, al, am, an, H, ao, l, ap, aq int32
	var ar, as, I, at, J, w, au, av, K, aw, x, ax, f, n, o, ay int32
	var az, aA, L, N, O, aB, aC, y, aD, aE, aF, q, r, s, t, aG int32
	var aH, aI, aJ, aK, aL, u, aM, aN, aO int32
	g = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	c = l0
	z = g
	h = g
	A = g
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	i = g
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	d = z
	j = A
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	E = g
	k = d
	e = h
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
l:
	ak = m.G1
	G = 0
	if base.B2i32(ak == G)|base.B2i32(i == G) != 0 {
		goto m
	}
n:
	am = m.G1
	if am == 0 {
		goto o
	}
p:
	an = m.G1
	if an == 0 {
		goto q
	}
	w = k
r:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	x = c
t:
	ax = m.G1
	if ax == 0 {
		goto u
	}
	f = x
	n = w
	o = e
b:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	L = f
	N = n
	O = o
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	y = L
A:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	aF = m.G1
	if aF == 0 {
		goto D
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
	p = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	V = *(*int32)(unsafe.Add(a, uint32(p)+4))
	W = *(*int32)(unsafe.Add(a, uint32(p)+8))
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = U
	z = V
	h = X
	A = W
	goto d
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = t
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 16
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
	i = ae
	goto f
g:
	ag = m.G0
	B = ag - 16
	m.G0 = B
	d = base.B2i32(c == 0)
	j = B
	goto h
i:
	if d != 0 {
		f = c
		n = d
		o = h
		goto b
	}
	if c&3 != 0 {
		f = c
		n = d
		o = h
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&31 != 12 {
		f = c
		n = d
		o = h
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	k = D
	e = C
	goto j
k:
	v = E
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 27758980 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if F != 0 {
		v = F
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, k, 27758980)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		q = c
		r = k
		s = e
		t = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = c + 20
	if e&1 == 0 {
		goto F
	}
	l = H
G:
	if l == 0 {
		L = c
		N = k
		O = e
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l+76)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[38]))))
	ar = aq | 8
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[38]))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	I = as + 248
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	J = at + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	w = J
	goto r
F:
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	l = ao
	goto G
s:
	m.StepsLeft = b - 1
	av = Fn11114(m, c)
	a = m.M
	b = m.StepsLeft
	K = 1
	aw = m.G1
	if aw == K {
		q = c
		r = w
		s = e
		t = K
		goto a
	}
	x = av
	goto t
u:
	m.G0 = j + 16
	m.StepsLeft = b
	return x
v:
	m.StepsLeft = b - 1
	Fn5140(m, f, 25220606)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		q = f
		r = n
		s = o
		t = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aC = *(*int32)(unsafe.Add(a, _consts[39]))
	y = aC
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, y, 25220515, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		q = y
		r = N
		s = O
		t = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ai, aj, ak, al, am, c, an, ao, ap, aq, ar, as, at, au, av int32
	var e, A, f, i, L, N, B, C, O, aw, ax, ay, az, aA, aB, aC int32
	var j, aD, D, aE, aF, E, aG, aH, aI, k, o, F, aJ, P, aK, aL int32
	var aM, aN, aO, Q, aP, aQ, p, G, aR, aS, aT, aU, aV, aW, aX, aY int32
	var R, aZ, a0, S, a1, a2, a3, a4, a5, a6, a7, T, a8, a9, ba, U int32
	var bb, l, bc, n, bd, V, be, bf, bg, bh, bi, H, bj, bk, bl, q int32
	var r, W, bm, bn, bo, bp, bq, br, bs, X, bt, s, bu, bv, bw, Y int32
	var bx, by, Z, aa, bz, bA, bB, bC, bD, bE, bF, I, bG, bH, bI, J int32
	var ab, bJ, g, bK, t, bL, bM, bN, bO, K, bP, ac, ad, ae, af, ag int32
	var bQ, bR, bS, ah, bT, u, v, w, x, y, z, bU, bV, bW, bX, bY int32
	var bZ, d, b0, b1, b2 int32
	h = 0
	ai = m.G1
	if ai == 2 {
		goto e
	}
	e = l0
	A = l1
	f = l2
	i = l3
	L = h
	N = h
	B = h
	C = h
	O = h
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	j = h
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	k = L
	o = N
	F = O
j:
	aJ = m.G1
	P = 0
	if base.B2i32(aJ == P)|base.B2i32(j == P) != 0 {
		goto k
	}
	l = C
l:
	bc = m.G1
	if bc != 0 {
		goto m
	}
	n = e + 8
n:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	g = k
p:
	bK = m.G1
	if bK == 0 {
		goto q
	}
	t = i
r:
	bL = m.G1
	if bL == 0 {
		goto s
	}
t:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
b:
	bO = m.G1
	if bO == 0 {
		goto v
	}
	af = f
	ag = g
w:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(j == 3) != 0 {
		goto x
	}
	ah = e
y:
	bT = m.G1
	if bT == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 36
	am = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = *(*int32)(unsafe.Add(a, uint32(c)+28))
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = an
	A = av
	f = ao
	i = ap
	L = aq
	N = ar
	B = as
	C = au
	O = at
	goto f
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = z
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 36
	m.StepsLeft = b
	return 0
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	j = aC
	goto h
i:
	D = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if aE&32 != 0 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(D+20)))
	E = aF
B:
	aG = *(*int32)(unsafe.Add(a, uint32(E+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	aI = *(*int32)(unsafe.Add(a, _consts[40]))
	k = aI
	o = aH
	F = aG
	goto j
A:
	E = D + 12
	goto B
k:
	aK = m.G1
	if aK == 2 {
		goto C
	}
	p = o
	G = k
D:
	aR = m.G1
	aS = m.G1
	if aS == 2 {
		goto E
	}
	R = 0
F:
	if base.B2i32(aR == 0)|base.B2i32(R == 0) != 0 {
		goto G
	}
	S = p
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bb = m.G1
	if bb == 1 {
		u = f
		v = i
		w = k
		x = B
		y = C
		z = 0
		goto a
	}
	l = U
	goto l
C:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	p = aP
	G = aQ
	goto D
J:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(T))) = p
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = G
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
	U = 0
	goto d
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	R = aY
	goto F
G:
	m.StepsLeft = b - 1
	aZ = Fn10723(m, p, G, 2)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto J
	}
	S = aZ
	goto H
I:
	U = S
	goto d
m:
	n = B
	goto n
o:
	V = 0
	be = m.G1
	if be == 2 {
		goto K
	}
	q = f
	r = i
	W = V
L:
	bm = m.G1
	if bm == 2 {
		goto M
	}
	X = V
N:
	bt = m.G1
	if bt != 0 {
		goto O
	}
	s = 2
P:
	bu = m.G1
	if bu == 0 {
		goto Q
	}
R:
	bw = m.G1
	Y = 0
	if base.B2i32(bw == Y)|base.B2i32(X == Y) != 0 {
		goto S
	}
	Z = s
T:
	aa = Z
U:
	bz = m.G1
	if bz == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = 1
	bJ = m.G1
	if bJ == ab {
		u = f
		v = i
		w = k
		x = n
		y = l
		z = ab
		goto a
	}
	g = J
	goto p
K:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 12
	bi = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	bk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(H)+8))
	q = bj
	r = bk
	W = bl
	goto L
W:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = s
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
	J = 0
	goto c
M:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	X = bs
	goto N
O:
	s = W
	goto P
Q:
	switch q {
	case 0:
		aa = s
		goto U
	case 1:
		goto X
	default:
	}
	goto R
X:
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	J = bv
	goto c
S:
	m.StepsLeft = b - 1
	bx = Fn4031(m, q, r)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto W
	}
	Z = bx
	goto T
V:
	J = aa
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	t = base.B2i32(g == 0)
	goto r
s:
	if t != 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn5669(m, e, g)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		u = f
		v = t
		w = g
		x = n
		y = l
		z = 2
		goto a
	}
	goto b
v:
	K = e + 12
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	ac = 2
	if ac <= f {
		goto Y
	}
	ad = 0
Z:
	ae = bP&-3 | ad
	*(*int32)(unsafe.Add(a, uint32(K))) = ae
	af = ae
	ag = K
	goto w
Y:
	ad = ac
	goto Z
x:
	m.StepsLeft = b - 1
	bR = Fn5058(m, e, o, F, l, A)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		u = af
		v = t
		w = ag
		x = n
		y = l
		z = 3
		goto a
	}
	ah = bR
	goto y
z:
	m.StepsLeft = b
	return ah
}
func Fn5082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, ak, c, o int32
	var p, q, L, h, i, al, am, an, ao, ap, aq, ar, j, as, f, at int32
	var au, N, O, D, r, g, av, s, E, F, aw, P, ax, ay, Q, az int32
	var R, aA, S, G, aB, T, t, u, aC, k, aD, aE, U, aF, H, aG int32
	var I, J, aH, aI, V, W, aJ, X, Y, K, aK, l, v, w, x, aL int32
	var aM, aN, y, z, A, B, C, aO, aP, aQ, aR, aS, aT, e, aU, aV int32
	var aW int32
	n = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	c = l0
	o = l1
	p = l2
	q = l3
	L = n
	h = n
	i = n
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	j = n
f:
	as = m.G1
	if as != 0 {
		goto g
	}
	f = base.B2i32(c == 0)
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	D = f
	r = h
	g = i
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	F = D
l:
	aw = m.G1
	P = 0
	if base.B2i32(aw == P)|base.B2i32(j == P) != 0 {
		goto m
	}
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	Q = F
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	t = Q
	u = r
r:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	k = t
t:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	H = c
v:
	aG = m.G1
	if aG == 0 {
		goto w
	}
	J = H
x:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
z:
	V = J
	W = k
A:
	aJ = m.G1
	if aJ != 0 {
		goto B
	}
	X = o
C:
	Y = V
	K = X
D:
	aK = m.G1
	if aK == 0 {
		goto E
	}
	l = Y
	v = K
	w = u
	x = g
b:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
G:
	aN = m.G1
	if aN == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 28
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ae
	o = ak
	p = af
	q = ag
	L = ah
	h = ai
	i = aj
	goto d
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = C
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 28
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
	f = L
	goto h
i:
	if f != 0 {
		l = c
		v = f
		w = h
		x = i
		goto b
	}
	if c&3 != 0 {
		l = c
		v = f
		w = h
		x = i
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&31 != 12 {
		l = c
		v = f
		w = h
		x = i
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+16)))
	O = N & -2
	D = O
	r = N
	g = O
	goto j
k:
	s = D
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 27759368 {
		Q = s
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if E != 0 {
		s = E
		goto I
	}
	F = E
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, g, 27759368)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		y = c
		z = F
		A = r
		B = g
		C = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	R = c + 20
	if r&1 == 0 {
		goto J
	}
	S = R
K:
	m.StepsLeft = b - 1
	G = Fn4056(m, p, q)
	a = m.M
	b = m.StepsLeft
	if G == 2 {
		goto L
	}
	T = G
M:
	t = T & -3
	u = G
	goto r
J:
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aA
	goto K
L:
	aB = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = aB
	goto M
s:
	if t != 0 {
		V = c
		W = t
		goto A
	}
	k = 0
	goto t
u:
	m.StepsLeft = b - 1
	aE = Fn5060(m, c, o)
	a = m.M
	b = m.StepsLeft
	U = 1
	aF = m.G1
	if aF == U {
		y = c
		z = k
		A = u
		B = g
		C = U
		goto a
	}
	H = aE
	goto v
w:
	I = H & -3
	if I != 0 {
		Y = I
		K = k
		goto D
	}
	J = I
	goto x
y:
	m.StepsLeft = b - 1
	Fn4043(m, p, q, 6)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		y = J
		z = k
		A = u
		B = g
		C = 2
		goto a
	}
	goto z
B:
	X = W
	goto C
E:
	m.StepsLeft = b
	return K
F:
	m.StepsLeft = b - 1
	Fn5140(m, l, 25167007)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		y = l
		z = v
		A = w
		B = x
		C = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5650(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ax, ay, az, aA, aB, C, aC, aD, aE, U, V, p, aF, aG, aH int32
	var aI, aJ, aK, aL, d, aM, aN, W, D, X, aO, E, q, r, aP, c int32
	var aQ, e, s, Y, Z, aR, aS, aT, aa, aU, aV, aW, f, t, g, aX int32
	var ab, ac, aY, aZ, a0, a1, a2, ad, a3, a4, u, ae, a5, a6, a7, a8 int32
	var a9, ba, bb, F, bc, bd, be, v, bf, af, bg, bh, w, bi, ag, bj int32
	var bk, ah, ai, bl, bm, bn, bo, bp, bq, aj, br, bs, bt, ak, bu, x int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, G, bE, bF, bG, bH, bI, bJ int32
	var bK, al, bL, am, bM, H, bN, an, ao, bO, bP, bQ, bR, bS, bT, bU int32
	var ap, bV, bW, bX, bY, bZ, aq, b0, b1, I, J, K, b2, b3, b4, b5 int32
	var b6, b7, y, b8, b9, ca, cb, L, N, O, P, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ar, Q, ck, cl, cm, cn, co, cp, cq, cr, z, cs, ct int32
	var cu, cv, cw, A, h, i, cx, cy, B, cz, as, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, R, cK, cL, cM, cN, cO, cP, cQ, S, cR, cS int32
	var at, cT, cU, au, cV, cW, av, cX, cY, cZ, c0, c1, aw, c2, c3, c4 int32
	var c5, c6, c7, c8, j, k, l, n, c9, da, db, dc, dd, de, T, df int32
	var dg, dh int32
	_ = cA
	o = 0
	ax = m.G1
	if ax == 2 {
		goto g
	}
	U = o
	V = o
	p = o
h:
	aF = m.G1
	if aF == 2 {
		goto i
	}
	d = o
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	q = U
	r = V
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	f = q
	t = r
	g = p
n:
	aX = m.G1
	ab = 0
	if base.B2i32(aX == ab)|base.B2i32(d == ab) != 0 {
		goto o
	}
	x = t
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
r:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	I = f
	J = x
	K = g
v:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	cw = m.G1
	if cw == 0 {
		goto y
	}
	A = I
	h = J
	i = K
b:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	B = A
A:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
C:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 4) != 0 {
		goto D
	}
E:
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
	m.StepsLeft = b
	return
g:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 12
	aB = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	aD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	U = aC
	V = aE
	p = aD
	goto h
a:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = n
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(T))) = j
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = l
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	m.StepsLeft = b
	return
i:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	d = aL
	goto j
k:
	aN = m.G0
	W = aN - 16
	m.G0 = W
	D = 0
	X = *(*int32)(unsafe.Add(a, _consts[41]))
	if X == D {
		E = D
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(X+168)))
	if aO != 0 {
		E = D
		goto c
	}
	E = 1
c:
	q = W
	r = base.B2i32(E == 0)
	goto l
m:
	if r != 0 {
		I = q
		J = r
		K = p
		goto v
	}
	c = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	aQ = *(*int32)(unsafe.Add(a, _consts[43]))
	e = *(*int32)(unsafe.Add(a, uint32(aQ+208)))
	if e == 0 {
		A = c
		h = e
		i = p
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if s&4 != 0 {
		A = c
		h = e
		i = s
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	aR = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	aS = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	if aR == aS {
		goto G
	}
	aa = 0
H:
	aU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+20)))
	if aa != aV {
		A = c
		h = e
		i = s
		goto b
	}
	aW = s | 4
	*(*uint8)(unsafe.Add(a, uint32(c+84))) = uint8(aW)
	f = c
	t = e
	g = c + 76
	goto n
G:
	aT = *(*int32)(unsafe.Add(a, uint32(Z+48)))
	aa = aT
	goto H
o:
	ac = 0
	aY = m.G1
	if aY == 2 {
		goto I
	}
	u = t
	ae = ac
J:
	a5 = m.G1
	if a5 == 2 {
		goto K
	}
	F = ac
L:
	bc = m.G1
	if bc == 0 {
		goto M
	}
	v = ae
N:
	bf = m.G1
	af = 0
	if base.B2i32(bf == af)|base.B2i32(F == af) != 0 {
		goto O
	}
	w = v
P:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(F == 1) != 0 {
		goto Q
	}
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		j = f
		k = t
		l = g
		n = 0
		goto a
	}
	x = ak
	goto p
I:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	u = a3
	ae = a4
	goto J
e:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ai
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = u
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 8
	ak = 0
	goto d
K:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	F = bb
	goto L
M:
	bd = *(*int32)(unsafe.Add(a, uint32(u+4)))
	m.StepsLeft = b - 1
	be = Fn7655(m, bd)
	a = m.M
	b = m.StepsLeft
	v = be
	goto N
O:
	m.StepsLeft = b - 1
	bg = Fn7668(m, v)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		ah = v
		ai = 0
		goto e
	}
	w = bg
	goto P
Q:
	m.StepsLeft = b - 1
	Fn7658(m, w, u)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bj = m.G1
	if bj == ag {
		ah = w
		ai = ag
		goto e
	}
	goto R
S:
	ak = w
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	goto r
s:
	bx = m.G1
	if bx == 2 {
		goto T
	}
	G = f
U:
	bE = m.G1
	if bE == 2 {
		goto V
	}
	al = 0
W:
	bL = m.G1
	if bL == 0 {
		goto X
	}
	H = G
Y:
	bN = m.G1
	an = 0
	if base.B2i32(bN == an)|base.B2i32(al == an) != 0 {
		goto Z
	}
aa:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
ac:
	aq = 1
	b0 = m.G1
	if b0 == aq {
		j = f
		k = x
		l = g
		n = aq
		goto a
	}
	goto t
T:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	G = bD
	goto U
ad:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + ap
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = H
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + ap
	goto ac
V:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	al = bK
	goto W
X:
	am = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*int32)(unsafe.Add(a, uint32(am+16))) = 6
	bM = *(*int32)(unsafe.Add(a, uint32(am+8)))
	H = bM
	goto Y
Z:
	ao = 1
	m.StepsLeft = b - 1
	Fn12436(m, H, ao)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == ao {
		goto ad
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b3 = m.G1
	if b3 == 2 {
		goto ae
	}
	L = 25299641
	N = 6712
	O = 25213285
	P = 25365505
af:
	cc = m.G1
	cd = m.G1
	if cd == 2 {
		goto ag
	}
	ar = 0
ah:
	if base.B2i32(cc == 0)|base.B2i32(ar == 0) != 0 {
		goto ai
	}
aj:
	cl = m.G1
	if cl == 0 {
		goto ak
	}
al:
	cv = m.G1
	if cv == 1 {
		j = I
		k = J
		l = K
		n = 2
		goto a
	}
	goto x
ae:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	L = b8
	N = b9
	O = ca
	P = cb
	goto af
am:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = Q
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = P
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 16
	goto al
ag:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ar = cj
	goto ah
ai:
	Q = 0
	m.StepsLeft = b - 1
	Fn5136(m, L, N, O, P, Q, Q)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cy = *(*int32)(unsafe.Add(a, _consts[42]))
	B = cy
	goto A
B:
	as = 1
	m.StepsLeft = b - 1
	cA = Fn12712(m, 25389396, 34, as, B)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == as {
		j = B
		k = h
		l = i
		n = 3
		goto a
	}
	goto C
D:
	cD = m.G1
	if cD == 2 {
		goto an
	}
	R = 1
ao:
	cK = m.G1
	if cK == 2 {
		goto ap
	}
	S = 0
aq:
	cR = m.G1
	if cR == 0 {
		goto ar
	}
as:
	cS = m.G1
	at = 0
	if base.B2i32(cS == at)|base.B2i32(S == at) != 0 {
		goto at
	}
au:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(S == 1) != 0 {
		goto av
	}
aw:
	cW = m.G1
	if cW == 0 {
		goto ax
	}
ay:
	c7 = m.G1
	if c7 == 1 {
		j = B
		k = h
		l = i
		n = 4
		goto a
	}
	goto E
an:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	R = cJ
	goto ao
f:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = av
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + aw
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = R
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + aw
	goto ay
ap:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	S = cQ
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn12617(m)
	a = m.M
	b = m.StepsLeft
	goto as
at:
	m.StepsLeft = b - 1
	Fn12696(m)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		av = 0
		goto f
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn12495(m, R)
	a = m.M
	b = m.StepsLeft
	au = 1
	cV = m.G1
	if cV == au {
		av = au
		goto f
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5733(m *base.Module, l0 int32, l1 int32) {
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
	au = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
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
	Fn5729(m, r, d)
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
func Fn5734(m *base.Module, l0 int32, l1 int32) {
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
	au = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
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
	Fn5729(m, r, d)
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
func Fn6011(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aP, aQ, aR, aS, aT, v, aU, aV, aW, b, w, N, aX, aY, aZ int32
	var a0, a1, a2, a3, x, a4, a5, O, d, P, a6, a7, Q, a8, a9, ba int32
	var bb, R, i, bc, bd, be, bf, bg, j, bh, bi, bj, bk, bl, e, y int32
	var S, T, z, bm, bn, bo, bp, bq, br, bs, A, bt, U, o, g, bu int32
	var V, bv, W, bw, X, p, q, B, bx, Y, Z, C, r, by, aa, D int32
	var bz, ab, bA, bB, E, bC, bD, ac, bE, ad, ae, af, ag, F, bF, bG int32
	var s, ah, ai, aj, ak, bH, bI, al, bJ, am, bK, an, ao, ap, aq, ar int32
	var as, bL, bM, bN, bO, bP, bQ, k, bR, bS, bT, G, bU, H, bV, h int32
	var bW, at, bX, bY, au, av, aw, t, bZ, I, b0, l, b1, b2, ax, b3 int32
	var ay, f, b4, az, aA, aB, aC, b5, b6, b7, b8, b9, ca, J, cb, cc int32
	var cd int32
	var K, aD, n, aE, aF, L, aG, aH, aI, aJ, aK, ce, cf, aL int64
	var aM, aN, aO float64
	u = 0
	aP = m.G1
	if aP == 2 {
		goto h
	}
	b = l0
	w = l1
	N = u
i:
	aX = m.G1
	if aX == 2 {
		goto j
	}
	x = u
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	d = N
	P = u
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
o:
	bb = m.G1
	R = 0
	if base.B2i32(bb == R)|base.B2i32(x == R) != 0 {
		goto p
	}
	H = b
q:
	bV = m.G1
	if bV == 0 {
		f = H
		goto a
	}
	h = H
r:
	bW = m.G1
	if bW == 0 {
		goto s
	}
	I = h
t:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
	l = I
c:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(x == 1) != 0 {
		goto v
	}
	ay = l
w:
	f = ay
a:
	b4 = m.G1
	if b4 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b = aU
	w = aV
	N = aW
	goto i
d:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aC
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aB
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = d
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 12
	m.StepsLeft = c
	return 0
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	x = a3
	goto k
l:
	a5 = m.G0
	O = a5 - 32
	m.G0 = O
	d = O
	P = base.B2i32(b == 0)
	goto m
n:
	if P != 0 {
		goto e
	}
	if b&3 != 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = a7 & 31
y:
	switch Q - 4 {
	case 0:
		I = b
		goto t
	case 1:
	default:
		l = b
		goto c
	case 6:
		h = b
		goto r
	case 13, 14, 15, 17:
		goto f
	case 16:
		goto z
	}
	goto o
f:
	ba = *(*int32)(unsafe.Add(a, _consts[45]))
	K = base.I64_extend_i32_u(ba+b) + 2198850233
	aD = 0
	n = 32
	aE = 772520036
	aF = int64(uint64(K) >> (uint(n) % 64))
	L = 4294967295
	aG = 3924458997
	aH = K & L
	aI = aG * aH
	aJ = int64(uint64(aI)>>(uint(n)%64)) + aG*aF
	aK = aH*aE + aJ&L
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K*aD + aD + aE*aF + int64(uint64(aJ)>>(uint(n)%64)) + int64(uint64(aK)>>(uint(n)%64))
	*(*int64)(unsafe.Add(a, uint32(d))) = aI&L | aK<<(uint(n)%64)
	ce = *(*int64)(unsafe.Add(a, uint32(d)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(d)))
	f = base.I32_wrap_i64(ce ^ cf)
	goto a
z:
	if b&255 == 14 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f = int32(uint32(a9) >> 1)
	goto a
e:
	switch base.I32_rotl(b, int32(31)) {
	case 0, 1, 3:
		goto f
	default:
	case 5:
		l = b
		goto c
	}
	Q = b&1 | 20
	goto y
A:
	a8 = *(*int32)(unsafe.Add(a, _consts[45]))
	f = a8 + int32(uint32(b)>>12)
	goto a
p:
	i = 0
	bc = m.G1
	if bc == 2 {
		goto B
	}
	e = b
	y = i
	S = i
	T = i
	z = i
C:
	bm = m.G1
	if bm == 2 {
		goto D
	}
	A = i
E:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	o = S
	g = T
G:
	bu = m.G1
	if bu == 0 {
		goto H
	}
	X = i
	p = y
	q = o
	B = z
I:
	bx = m.G1
	if bx == 0 {
		goto J
	}
	C = g
	r = B
K:
	by = m.G1
	if r != 0 {
		goto L
	}
	aa = 1
M:
	D = 0
	bz = m.G1
	if base.B2i32(bz == D)|base.B2i32(A == D) != 0 {
		goto N
	}
	ab = D
O:
	if ab != 0 {
		goto P
	}
	E = C
Q:
	bC = m.G1
	if bC == 0 {
		goto R
	}
	ad = e
	ae = r
S:
	af = ad
	ag = E
	F = ae
T:
	bF = m.G1
	if bF == 0 {
		goto U
	}
	s = af
	ah = p
	ai = q
	aj = ag
	ak = F
V:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(A == 1) != 0 {
		goto W
	}
	am = s
X:
	bK = m.G1
	if bK == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bU = m.G1
	if bU == 1 {
		aB = b
		aC = 0
		goto d
	}
	H = G
	goto q
B:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+16))
	e = bh
	y = bl
	S = bi
	T = bj
	z = bk
	goto C
g:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = as
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ao
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	G = 0
	goto b
D:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	A = bs
	goto E
F:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	o = base.B2i32(U&65536 == 0)
	g = U
	goto G
H:
	if o != 0 {
		s = e
		ah = y
		ai = o
		aj = g
		ak = z
		goto V
	}
	V = e + 16
	if g&8192 != 0 {
		goto Z
	}
	W = V
aa:
	bw = *(*int32)(unsafe.Add(a, uint32(e+12)))
	X = base.B2i32(uint32(g&532676608) < 12582912)
	p = bw
	q = W
	B = 1
	goto I
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bv
	goto aa
J:
	if X != 0 {
		af = e
		ag = g
		F = B
		goto T
	}
	Y = 127
	Z = int32(uint32(g)>>22) & Y
	C = Z
	r = base.B2i32(Z != Y)
	goto K
L:
	aa = by
	goto M
N:
	ab = aa
	goto O
P:
	m.StepsLeft = c - 1
	bA = Fn4623(m, e)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		an = e
		ao = p
		ap = q
		aq = C
		ar = r
		as = 0
		goto g
	}
	E = bA
	goto Q
R:
	m.StepsLeft = c - 1
	bD = Fn4630(m, E)
	a = m.M
	c = m.StepsLeft
	ac = bD + 12
	bE = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = ac
	ae = bE
	goto S
U:
	bG = *(*int32)(unsafe.Add(a, uint32(F+(p+q))))
	G = bG
	goto b
W:
	m.StepsLeft = c - 1
	bI = Fn9558(m, s)
	a = m.M
	c = m.StepsLeft
	al = 1
	bJ = m.G1
	if bJ == al {
		an = s
		ao = ah
		ap = ai
		aq = aj
		ar = ak
		as = al
		goto g
	}
	am = bI
	goto X
Y:
	G = am
	goto b
s:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if at&16384 == 0 {
		goto ab
	}
	au = h + 12
	av = int32(uint32(at)>>15) & 511
ac:
	m.StepsLeft = c - 1
	aw = Fn8593(m, au, av<<2)
	a = m.M
	c = m.StepsLeft
	t = 1
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	f = ((int32(uint32(aw)>>(uint(t)%32))&1073741824|(int32(uint32(bZ)>>13)&t^aw&1073741823))<<(uint(t)%32) | t) >> 1
	goto a
ab:
	bX = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bY = *(*int32)(unsafe.Add(a, uint32(h+12)))
	au = bX
	av = bY
	goto ac
u:
	aM = *(*float64)(unsafe.Add(a, uint32(I+12)))
	aN = float64(0)
	if base.F64_eq(aM, aN) != 0 {
		goto ad
	}
	aO = aM
ae:
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aO
	m.StepsLeft = c - 1
	aL = Fn8591(m, 28519112, d+24, 8)
	a = m.M
	c = m.StepsLeft
	f = base.I32_wrap_i64(int64(uint64(aL)>>32) ^ aL)
	goto a
ad:
	aO = aN
	goto ae
v:
	m.StepsLeft = c - 1
	b2 = m.T0[w].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	c = m.StepsLeft
	ax = 1
	b3 = m.G1
	if b3 == ax {
		aB = l
		aC = ax
		goto d
	}
	ay = b2
	goto w
x:
	m.G0 = d + 32
	az = 0
	if f <= az {
		goto af
	}
	aA = az
ag:
	m.StepsLeft = c
	return f&1073741823 | aA
af:
	aA = -1073741824
	goto ag
}
func Fn6051(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, as, at, au, av, aw, g, ax, ay, az, aA, aB, c, e, U, V int32
	var E, aC, aD, aE, aF, aG, aH, aI, h, aJ, aK, F, o, d, aL, W int32
	var aM, aN, G, aO, H, aP, aQ, X, aR, p, f, aS, Y, Z, aT, aa int32
	var aU, aV, aW, aX, aY, I, aZ, a0, a1, i, J, ab, a2, a3, a4, a5 int32
	var a6, a7, a8, ac, a9, j, ba, ad, ae, bb, bc, q, bd, af, be, bf int32
	var r, bg, bh, bi, bj, bk, bl, K, bm, bn, bo, L, ag, bp, s, bq int32
	var ah, ai, aj, br, ak, bs, al, t, N, u, bt, O, bu, bv, bw, bx int32
	var by, v, bz, bA, bB, bC, w, P, Q, R, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, am, an, bL, bM, ao, bN, bO, bP, bQ, bR, bS, bT, x, bU int32
	var bV, bW, ap, bX, S, bY, y, z, T, bZ, b0, aq, b1, b2, ar, k int32
	var b3, A, B, C, D, b4, b5, b6, b7, b8, b9, l, ca, cb, cc int32
	n = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	c = l0
	e = l1
	U = n
	V = n
	E = n
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	h = n
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	o = U
	d = V
l:
	aL = m.G1
	W = 0
	if base.B2i32(aL == W)|base.B2i32(h == W) != 0 {
		goto m
	}
	G = o
n:
	aO = m.G1
	if aO != 0 {
		goto o
	}
	H = base.B2i32(G == 0)
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	p = H
	f = E
r:
	aS = m.G1
	if aS|f == 0 {
		goto s
	}
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	s = p
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	ai = s
w:
	aj = ai
x:
	br = m.G1
	if br == 0 {
		goto y
	}
	t = c
	N = aj
	u = f
z:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	S = N
B:
	bY = m.G1
	if bY == 0 {
		k = S
		goto a
	}
	y = t
	z = S
	T = u
e:
	bZ = m.G1
	if bZ == 0 {
		goto C
	}
D:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
	ar = z
F:
	k = ar
a:
	b3 = m.G1
	if b3 == 0 {
		goto G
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
	g = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ax
	e = aB
	U = ay
	V = az
	E = aA
	goto h
b:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = D
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = C
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 20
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
	h = aI
	goto j
k:
	aK = m.G0
	F = aK - 16
	m.G0 = F
	o = F + 4
	d = F
	goto l
m:
	m.StepsLeft = b - 1
	aM = Fn6050(m, c, e, o)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		A = c
		B = o
		C = E
		D = 0
		goto b
	}
	G = aM
	goto n
o:
	H = G
	goto p
q:
	if H != 0 {
		X = *(*int32)(unsafe.Add(a, uint32(c+4)))
		aR = *(*int32)(unsafe.Add(a, _consts[46]))
		p = X
		f = base.B2i32(X != aR)
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = aQ
	goto a
s:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	Z = base.B2i32(Y&16 == 0)
	if Y&16 == 0 {
		aj = Z
		goto x
	}
	y = c
	z = Z
	T = f
	goto e
t:
	aa = 0
	aU = m.G1
	if aU == 2 {
		goto H
	}
	i = p
	J = 4065
	ab = aa
I:
	a2 = m.G1
	if a2 == 2 {
		goto J
	}
	ac = aa
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
	}
	j = ab
M:
	ba = m.G1
	ad = 0
	if base.B2i32(ba == ad)|base.B2i32(ac == ad) != 0 {
		goto N
	}
	q = i
O:
	bd = m.G1
	if bd == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = 1
	bp = m.G1
	if bp == ag {
		A = c
		B = p
		C = f
		D = ag
		goto b
	}
	s = L
	goto u
H:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	i = aZ
	J = a0
	ab = a1
	goto I
Q:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ae
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = j
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	L = 0
	goto c
J:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ac = a8
	goto K
L:
	if i != 0 {
		j = 0
		goto M
	}
	L = 1
	goto c
N:
	ae = 0
	m.StepsLeft = b - 1
	bb = Fn10906(m, i, J, ae)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto Q
	}
	q = bb
	goto O
P:
	if q == 0 {
		r = j
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if af == 0 {
		r = j
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if be&15 == 7 {
		r = j
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	r = int32(uint32(bf)>>20) & 1
d:
	L = r
	goto c
v:
	ah = base.B2i32(s == 0)
	if s == 0 {
		y = c
		z = ah
		T = f
		goto e
	}
	ai = ah
	goto w
y:
	ak = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bs&64 == 0 {
		goto R
	}
	al = 2
	if e == 10 {
		k = al
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	t = d + 8
	N = al
	u = ak
	goto z
R:
	k = ak
	goto a
A:
	O = 2
	bu = m.G1
	if bu == O {
		goto S
	}
	w = u
	P = O
	Q = t
	R = O
T:
	bD = m.G1
	bE = m.G1
	if bE == 2 {
		goto U
	}
	am = 0
V:
	if base.B2i32(bD == 0)|base.B2i32(am == 0) != 0 {
		goto W
	}
	ao = w
X:
	bN = m.G1
	if bN == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bX = m.G1
	if bX == 1 {
		A = t
		B = N
		C = u
		D = 2
		goto b
	}
	S = ap
	goto B
S:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 16
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bz
	P = bA
	Q = bB
	R = bC
	goto T
Z:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = an
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = R
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	ap = 0
	goto f
U:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	am = bK
	goto V
W:
	an = 0
	m.StepsLeft = b - 1
	bL = Fn8135(m, w, P, Q, R, an)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto Z
	}
	ao = bL
	goto X
Y:
	ap = ao
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto D
E:
	aq = 1
	m.StepsLeft = b - 1
	b1 = Fn10915(m, y, 4065, aq, d)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == aq {
		A = y
		B = z
		C = T
		D = 3
		goto b
	}
	ar = b1
	goto F
G:
	m.G0 = d + 16
	m.StepsLeft = b
	return k
}
func Fn6061(m *base.Module, l0 int32) int32 {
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
	m.StepsLeft = b - 1
	Q = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	aA = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	m.StepsLeft = b - 1
	aB = Fn10862(m, aA)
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
	m.StepsLeft = b - 1
	R = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = R
	aE = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	S = Fn10886(m, aE)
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
	aH = Fn10035(m, q)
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
	I = 2944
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
	a2 = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	J = a2
	goto V
W:
	m.StepsLeft = b - 1
	a4 = Fn4933(m, t, F, G, H, I, J)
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
	Fn9598(m, c)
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
	Fn6021(m, c, 2945, c)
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
	Fn9502(m, x)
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
	Fn5243(m, c)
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
func Fn6132(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ad, ae, af, ag, ah, i, ai, aj, ak, al, am, c, d, S, T int32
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
	c = l0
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
	k = c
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
	c = ai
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
	f = at
	goto h
i:
	av = m.G0
	U = av - 16
	m.G0 = U
	j = base.B2i32(c == 0)
	e = U
	goto j
k:
	if j != 0 {
		n = c
		F = d
		G = j
		H = v
		goto c
	}
	if c&3 != 0 {
		n = c
		F = d
		G = j
		H = v
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = I & 2048
	if J != 0 {
		n = c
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
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		o = c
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
	m.StepsLeft = b - 1
	aC = Fn6058(m, c, x, g)
	a = m.M
	b = m.StepsLeft
	X = 1
	aD = m.G1
	if aD == X {
		o = c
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
		O = c
		h = d
		C = y
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z == 10 {
		O = c
		h = d
		C = z
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = base.B2i32(Y&-33521664 != 32768)
	if Y&-33521664 != 32768 {
		D = c
		E = Z
		l = z
		goto b
	}
	k = c + 16
	A = Z
	B = z
	goto z
A:
	m.StepsLeft = b - 1
	Fn9502(m, k)
	a = m.M
	b = m.StepsLeft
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
	m.StepsLeft = b - 1
	ab = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ab
	aL = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	aM = Fn10862(m, aL)
	a = m.M
	b = m.StepsLeft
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
	m.StepsLeft = b - 1
	aO = Fn11114(m, h)
	a = m.M
	b = m.StepsLeft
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
	m.StepsLeft = b
	return l
H:
	m.StepsLeft = b - 1
	Fn5243(m, n)
	a = m.M
	b = m.StepsLeft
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
func Fn6140(m *base.Module, l0 int32) int32 {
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
	aX = *(*int32)(unsafe.Add(a, _consts[46]))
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
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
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
	m.StepsLeft = b - 1
	ad = Fn11174(m)
	a = m.M
	b = m.StepsLeft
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
	bn = Fn5662(m, q, h, w, ag, x, P)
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
	Fn5663(m, e)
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
	ay = 27761744
af:
	C = c + 16
	D = ay
	goto s
ae:
	ay = 27761632
	goto af
t:
	m.StepsLeft = b - 1
	bK = Fn9448(m, C, D, f)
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
	Fn6021(m, d, 3079, c)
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
	bS = *(*int32)(unsafe.Add(a, _consts[3]))
	U = bS
	goto D
E:
	m.StepsLeft = b - 1
	Fn5099(m, U, 25357537, 0)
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
func Fn6199(m *base.Module, l0 int32) int32 {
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
	aX = *(*int32)(unsafe.Add(a, _consts[46]))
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
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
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
	m.StepsLeft = b - 1
	ad = Fn11174(m)
	a = m.M
	b = m.StepsLeft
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
	bn = Fn5662(m, q, h, w, ag, x, P)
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
	Fn5663(m, e)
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
	ay = 27761744
af:
	C = c + 16
	D = ay
	goto s
ae:
	ay = 27761632
	goto af
t:
	m.StepsLeft = b - 1
	bK = Fn9448(m, C, D, f)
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
	Fn6021(m, d, 3096, c)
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
	bS = *(*int32)(unsafe.Add(a, _consts[3]))
	U = bS
	goto D
E:
	m.StepsLeft = b - 1
	Fn5099(m, U, 25357537, 0)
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
func Fn6280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aT, b1, b2, b3, b4, b5, t, b6, b7, b8, b9, ca, am, n, an, ao int32
	var aU, cb, cc, cd, ce, cf, cg, ch, f, ci, cj, H, I, J, ck, aV int32
	var ap, cl, cm, cn, co, cp, aW, cq, cr, K, aX, cs, ct, cu, cv, cw int32
	var cx, cy, aY, cz, aZ, l, a0, cA, cB, cC, a1, cD, cE, aq, cF, a2 int32
	var cG, cH, cI, cJ, cK, cL, cM, a3, cN, cO, cP, a4, cQ, ar, cR, as int32
	var cS, cT, cU, cV, cW, a5, cX, cY, at, au, cZ, c0, c1, c2, c3, c4 int32
	var c5, av, c6, a6, c7, c8, aw, c9, da, a7, db, L, dc, a8, dd, de int32
	var a9, ba, bb, df, dg, dh, di, dj, dk, bc, dl, dm, dn, bd, be, do int32
	var N, dp, o, dq, dr, ds, dt, du, u, dv, dw, dx, dy, dz, g, ax int32
	var ay, v, bf, dA, dB, dC, dD, dE, dF, dG, az, dH, p, dI, dJ, bg int32
	var bh, bi, O, P, dK, aA, bj, dL, bk, dM, dN, dO, bl, dP, bm, dQ int32
	var dR, Q, R, dS, bn, dT, dU, bo, bp, bq, dV, dW, dX, dY, dZ, d0 int32
	var w, d1, d2, d3, br, d4, e, d5, d6, S, bs, d7, T, d8, d9, ea int32
	var eb, ec, aB, ed, ee, ef, c, x, bt, eg, eh, ei, ej, ek, el, em int32
	var U, en, q, eo, ep, bu, bv, y, z, bw, eq, aC, bx, er, by, es int32
	var et, eu, bz, ev, bA, ew, V, ex, bB, ey, ez, A, W, X, eA, eB int32
	var eC, aD, aE, aF, aG, eD, eE, eF, eG, eH, eI, aH, eJ, eK, eL, eM int32
	var eN, eO, Y, bC, eP, Z, eQ, eR, eS, eT, eU, aI, eV, eW, eX, h int32
	var B, bD, eY, eZ, e0, e1, e2, e3, e4, aJ, e5, r, e6, e7, bE, bF int32
	var bG, aa, ab, e8, aK, bH, e9, bI, fa, fb, fc, bJ, fd, bK, fe, ac int32
	var ad, ff, bL, fg, fh, bM, bN, bO, fi, fj, fk, fl, fm, fn, aL, fo int32
	var fp, fq, fr, fs, ft, ae, bP, fu, af, fv, fw, fx, fy, fz, aM, fA int32
	var fB, fC, d, C, bQ, fD, fE, fF, fG, fH, fI, fJ, ag, fK, s, fL int32
	var fM, bR, bS, D, E, bT, fN, aN, bU, fO, bV, fP, fQ, fR, bW, fS int32
	var bX, fT, ah, fU, bY, fV, fW, F, ai, aj, fX, fY, fZ, aO, aP, aQ int32
	var aR, f0, f1, f2, f3, f4, f5, aS, f6, f7, f8, f9, ga, gb, ak, gc int32
	var bZ, gd, ge, al, gf, gg, gh, b0, gi, i, j, k, gj, gk, gl, gm int32
	var gn, gp, G, gq, gr, gs int32
	_ = dR
	aT = 0
	b1 = m.G1
	if b1 == 2 {
		goto r
	}
	am = l0
	n = l1
	an = l2
	ao = l3
	aU = aT
s:
	cb = m.G1
	if cb == 2 {
		goto t
	}
	f = aT
u:
	ci = m.G1
	if ci == 0 {
		goto v
	}
	I = am
	J = aU
w:
	ck = m.G1
	aV = 0
	if base.B2i32(ck == aV)|base.B2i32(f == aV) != 0 {
		goto x
	}
	ar = I
y:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	N = ar
A:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	e = N
C:
	d5 = m.G1
	d6 = m.G1
	if d6 != 0 {
		goto D
	}
	S = base.B2i32(n&-3 == 0)
E:
	if S != 0 {
		goto F
	}
	bs = 1
G:
	if bs != 0 {
		goto H
	}
I:
	eN = m.G1
	eO = m.G1
	if eO != 0 {
		goto J
	}
	Y = base.B2i32(an&-3 == 0)
K:
	if Y != 0 {
		goto L
	}
	bC = 1
M:
	if bC != 0 {
		goto N
	}
O:
	fs = m.G1
	ft = m.G1
	if ft != 0 {
		goto P
	}
	ae = base.B2i32(ao&-3 == 0)
Q:
	if ae != 0 {
		goto R
	}
	bP = 1
S:
	if bP != 0 {
		goto T
	}
U:
	ga = m.G1
	if ga == 0 {
		goto V
	}
	ak = ae
W:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
	al = e
Y:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(f == 7) != 0 {
		goto Z
	}
	b0 = al
aa:
	gi = m.G1
	if gi == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 20
	b5 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(t)+4))
	am = b6
	n = ca
	an = b7
	ao = b8
	aU = b9
	goto s
a:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = k
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = J
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 20
	m.StepsLeft = b
	return 0
t:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	f = ch
	goto u
v:
	cj = m.G0
	H = cj - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = am
	I = H + 12
	J = H
	goto w
x:
	ap = 0
	cl = m.G1
	if cl == 2 {
		goto ac
	}
	K = I
	aX = ap
ad:
	cs = m.G1
	if cs == 2 {
		goto ae
	}
	aY = ap
af:
	cz = m.G1
	if cz == 0 {
		goto ag
	}
	l = aX
	a0 = ap
ah:
	cA = m.G1
	if cA == 0 {
		goto ai
	}
aj:
	cC = m.G1
	a1 = 0
	if base.B2i32(cC == a1)|base.B2i32(aY == a1) != 0 {
		goto ak
	}
	aq = l
al:
	cF = m.G1
	if cF == 0 {
		goto am
	}
an:
	a2 = aq
ao:
	cG = m.G1
	if cG == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cQ = m.G1
	if cQ == 1 {
		i = I
		j = n
		k = 0
		goto a
	}
	ar = a4
	goto y
ac:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aW)))
	cr = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	K = cq
	aX = cr
	goto ad
aq:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = K
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = l
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 8
	a4 = 0
	goto h
ae:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aY = cy
	goto af
ag:
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	l = aZ
	a0 = base.B2i32(aZ == 0)
	goto ah
ai:
	if a0 != 0 {
		goto i
	}
	if l&3 != 0 {
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if cB&31 == 5 {
		a2 = l
		goto ao
	}
i:
	goto aj
ak:
	m.StepsLeft = b - 1
	cD = Fn7699(m, l, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto aq
	}
	aq = cD
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(K))) = aq
	goto an
ap:
	a4 = a2
	goto h
z:
	as = 0
	cS = m.G1
	if cS == 2 {
		goto ar
	}
	at = as
	au = as
as:
	cZ = m.G1
	if cZ == 2 {
		goto at
	}
	av = as
au:
	c6 = m.G1
	a6 = 0
	if base.B2i32(c6 == a6)|base.B2i32(av == a6) != 0 {
		goto av
	}
	aw = au
aw:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(av == 1) != 0 {
		goto ax
	}
	L = at
ay:
	dc = m.G1
	if dc == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	be = 1
	do = m.G1
	if do == be {
		i = ar
		j = n
		k = be
		goto a
	}
	N = bd
	goto A
ar:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(a5)))
	cY = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	at = cX
	au = cY
	goto as
k:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bb
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = at
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ba
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 8
	bd = 0
	goto j
at:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	av = c5
	goto au
av:
	m.StepsLeft = b - 1
	c7 = Fn8052(m)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		ba = au
		bb = 0
		goto k
	}
	aw = c7
	goto aw
ax:
	m.StepsLeft = b - 1
	da = Fn5675(m, 0, 16, 27873964)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	db = m.G1
	if db == a7 {
		ba = aw
		bb = a7
		goto k
	}
	L = da
	goto ay
az:
	a8 = L + 20
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if dd&1 != 0 {
		goto aA
	}
	de = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = de
aB:
	*(*int32)(unsafe.Add(a, uint32(a9))) = aw
	bd = L
	goto j
aA:
	a9 = a8
	goto aB
B:
	o = 0
	dq = m.G1
	if dq == 2 {
		goto aC
	}
	g = N
	ax = o
	ay = o
	v = o
	bf = o
aD:
	dA = m.G1
	if dA == 2 {
		goto aE
	}
	az = o
aF:
	dH = m.G1
	if dH != 0 {
		goto aG
	}
	p = base.B2i32(g == 0)
aH:
	dI = m.G1
	if dI == 0 {
		goto aI
	}
	bi = o
	O = v
	P = p
aJ:
	dK = m.G1
	if dK == 0 {
		goto aK
	}
aL:
	dL = m.G1
	bk = 0
	if base.B2i32(dL == bk)|base.B2i32(az == bk) != 0 {
		goto aM
	}
aN:
	dN = m.G1
	if dN == 0 {
		goto aO
	}
aP:
	dO = m.G1
	if dO == 0 {
		goto aQ
	}
	Q = O
	R = P
b:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(az == 1) != 0 {
		goto aR
	}
aS:
	dU = m.G1
	if dU == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d4 = m.G1
	if d4 == 1 {
		i = N
		j = n
		k = 2
		goto a
	}
	e = br
	goto C
aC:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(u)))
	dw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(u)+16))
	g = dv
	ax = dw
	ay = dx
	v = dz
	bf = dy
	goto aD
m:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bq
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bo
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 20
	br = 0
	goto l
aE:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	az = dG
	goto aF
aG:
	p = bf
	goto aH
aI:
	if p != 0 {
		Q = v
		R = p
		goto b
	}
	if g&3 != 0 {
		Q = v
		R = p
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if dJ&31 != 12 {
		Q = v
		R = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bh = bg & -2
	bi = bh
	O = bg
	P = bh
	goto aJ
aK:
	aA = bi
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 27873964 {
		goto aP
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aA+52)))
	if bj != 0 {
		aA = bj
		goto aU
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5139(m, P, 27873964)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		bo = O
		bp = P
		bq = 0
		goto m
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	bl = g + 20
	if O&1 != 0 {
		goto aV
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = dP
aW:
	dQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = b - 1
	dR = Fn8053(m, dQ, ax, ay)
	a = m.M
	b = m.StepsLeft
	br = g
	goto l
aV:
	bm = bl
	goto aW
aR:
	m.StepsLeft = b - 1
	Fn5140(m, g, 25217600)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dT = m.G1
	if dT == bn {
		bo = Q
		bp = R
		bq = bn
		goto m
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	S = n
	goto E
F:
	bs = d5
	goto G
H:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 3) != 0 {
		goto aX
	}
aY:
	goto I
aX:
	T = 0
	d8 = m.G1
	if d8 == 2 {
		goto aZ
	}
	c = e
	x = T
	bt = T
a0:
	eg = m.G1
	if eg == 2 {
		goto a1
	}
	U = T
a2:
	en = m.G1
	if en != 0 {
		goto a3
	}
	q = base.B2i32(c == 0)
a4:
	eo = m.G1
	if eo == 0 {
		goto a5
	}
	y = x
	z = q
	bw = T
a6:
	eq = m.G1
	if eq == 0 {
		goto a7
	}
a8:
	er = m.G1
	by = 0
	if base.B2i32(er == by)|base.B2i32(U == by) != 0 {
		goto a9
	}
ba:
	et = m.G1
	if et == 0 {
		goto bb
	}
bc:
	eu = m.G1
	if eu == 0 {
		goto bd
	}
	V = c
be:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(U == 1) != 0 {
		goto bf
	}
bg:
	ez = m.G1
	if ez == 0 {
		goto n
	}
	A = V
	W = y
	X = z
c:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(U == 2) != 0 {
		goto bh
	}
bi:
	eC = m.G1
	if eC == 0 {
		goto bj
	}
n:
	eM = m.G1
	if eM == 1 {
		i = e
		j = S
		k = 3
		goto a
	}
	goto aY
aZ:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(aB)))
	ee = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	c = ed
	x = ef
	bt = ee
	goto a0
d:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = aG
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aE
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 12
	goto n
a1:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	U = em
	goto a2
a3:
	q = bt
	goto a4
a5:
	if q != 0 {
		A = c
		W = x
		X = q
		goto c
	}
	if c&3 != 0 {
		A = c
		W = x
		X = q
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if ep&31 != 12 {
		A = c
		W = x
		X = q
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bv = bu & -2
	y = bu
	z = bv
	bw = bv
	goto a6
a7:
	aC = bw
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC == 27873964 {
		goto bc
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aC+52)))
	if bx != 0 {
		aC = bx
		goto bk
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5139(m, z, 27873964)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		aD = c
		aE = y
		aF = z
		aG = 0
		goto d
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	bz = c + 20
	if y&1 != 0 {
		goto bl
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = ev
bm:
	ew = *(*int32)(unsafe.Add(a, uint32(bA)))
	V = ew
	goto be
bl:
	bA = bz
	goto bm
bf:
	m.StepsLeft = b - 1
	Fn8054(m, V)
	a = m.M
	b = m.StepsLeft
	bB = 1
	ey = m.G1
	if ey == bB {
		aD = V
		aE = y
		aF = z
		aG = bB
		goto d
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5140(m, A, 25217600)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		aD = A
		aE = W
		aF = X
		aG = 2
		goto d
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Y = S
	goto K
L:
	bC = eN
	goto M
N:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 4) != 0 {
		goto bn
	}
bo:
	goto O
bn:
	Z = 0
	eQ = m.G1
	if eQ == 2 {
		goto bp
	}
	h = e
	B = Z
	bD = Z
bq:
	eY = m.G1
	if eY == 2 {
		goto br
	}
	aJ = Z
bs:
	e5 = m.G1
	if e5 != 0 {
		goto bt
	}
	r = base.B2i32(h == 0)
bu:
	e6 = m.G1
	if e6 == 0 {
		goto bv
	}
	bG = Z
	aa = B
	ab = r
bw:
	e8 = m.G1
	if e8 == 0 {
		goto bx
	}
by:
	e9 = m.G1
	bI = 0
	if base.B2i32(e9 == bI)|base.B2i32(aJ == bI) != 0 {
		goto bz
	}
bA:
	fb = m.G1
	if fb == 0 {
		goto bB
	}
bC:
	fc = m.G1
	if fc == 0 {
		goto bD
	}
	ac = aa
	ad = ab
e:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(aJ == 1) != 0 {
		goto bE
	}
bF:
	fh = m.G1
	if fh == 0 {
		goto bG
	}
o:
	fr = m.G1
	if fr == 1 {
		i = e
		j = Y
		k = 4
		goto a
	}
	goto bo
bp:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 12
	eU = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(aI)))
	eW = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	h = eV
	B = eX
	bD = eW
	goto bq
p:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = bO
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = h
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bM
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 12
	goto o
br:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	aJ = e4
	goto bs
bt:
	r = bD
	goto bu
bv:
	if r != 0 {
		ac = B
		ad = r
		goto e
	}
	if h&3 != 0 {
		ac = B
		ad = r
		goto e
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if e7&31 != 12 {
		ac = B
		ad = r
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bF = bE & -2
	bG = bF
	aa = bE
	ab = bF
	goto bw
bx:
	aK = bG
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == 27873964 {
		goto bC
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aK+52)))
	if bH != 0 {
		aK = bH
		goto bH
	}
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5139(m, ab, 27873964)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		bM = aa
		bN = ab
		bO = 0
		goto p
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	bJ = h + 20
	if aa&1 != 0 {
		goto bI
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = fd
bJ:
	fe = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.StepsLeft = b - 1
	Fn8055(m, fe)
	a = m.M
	b = m.StepsLeft
	goto o
bI:
	bK = bJ
	goto bJ
bE:
	m.StepsLeft = b - 1
	Fn5140(m, h, 25217600)
	a = m.M
	b = m.StepsLeft
	bL = 1
	fg = m.G1
	if fg == bL {
		bM = ac
		bN = ad
		bO = bL
		goto p
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ae = Y
	goto Q
R:
	bP = fs
	goto S
T:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(f == 5) != 0 {
		goto bK
	}
bL:
	goto U
bK:
	af = 0
	fv = m.G1
	if fv == 2 {
		goto bM
	}
	d = e
	C = af
	bQ = af
bN:
	fD = m.G1
	if fD == 2 {
		goto bO
	}
	ag = af
bP:
	fK = m.G1
	if fK != 0 {
		goto bQ
	}
	s = base.B2i32(d == 0)
bR:
	fL = m.G1
	if fL == 0 {
		goto bS
	}
	D = C
	E = s
	bT = af
bT:
	fN = m.G1
	if fN == 0 {
		goto bU
	}
bV:
	fO = m.G1
	bV = 0
	if base.B2i32(fO == bV)|base.B2i32(ag == bV) != 0 {
		goto bW
	}
bX:
	fQ = m.G1
	if fQ == 0 {
		goto bY
	}
bZ:
	fR = m.G1
	if fR == 0 {
		goto b0
	}
	ah = d
b1:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(ag == 1) != 0 {
		goto b2
	}
b3:
	fW = m.G1
	if fW == 0 {
		goto q
	}
	F = ah
	ai = D
	aj = E
f:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(ag == 2) != 0 {
		goto b4
	}
b5:
	fZ = m.G1
	if fZ == 0 {
		goto b6
	}
q:
	f9 = m.G1
	if f9 == 1 {
		i = e
		j = ae
		k = 5
		goto a
	}
	goto bL
bM:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(aM)))
	fB = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	d = fA
	C = fC
	bQ = fB
	goto bN
g:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = aR
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aP
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 12
	goto q
bO:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	ag = fJ
	goto bP
bQ:
	s = bQ
	goto bR
bS:
	if s != 0 {
		F = d
		ai = C
		aj = s
		goto f
	}
	if d&3 != 0 {
		F = d
		ai = C
		aj = s
		goto f
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)))
	if fM&31 != 12 {
		F = d
		ai = C
		aj = s
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bS = bR & -2
	D = bR
	E = bS
	bT = bS
	goto bT
bU:
	aN = bT
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 27873964 {
		goto bZ
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aN+52)))
	if bU != 0 {
		aN = bU
		goto b7
	}
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn5139(m, E, 27873964)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		aO = d
		aP = D
		aQ = E
		aR = 0
		goto g
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	bW = d + 20
	if D&1 != 0 {
		goto b8
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = fS
b9:
	fT = *(*int32)(unsafe.Add(a, uint32(bX)))
	ah = fT
	goto b1
b8:
	bX = bW
	goto b9
b2:
	m.StepsLeft = b - 1
	Fn8056(m, ah)
	a = m.M
	b = m.StepsLeft
	bY = 1
	fV = m.G1
	if fV == bY {
		aO = ah
		aP = D
		aQ = E
		aR = bY
		goto g
	}
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn5140(m, F, 25217600)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		aO = F
		aP = ai
		aQ = aj
		aR = 2
		goto g
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	gb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ak = gb
	goto W
X:
	bZ = 1
	m.StepsLeft = b - 1
	gd = Fn9182(m, e, 2, ak, bZ)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == bZ {
		i = e
		j = ak
		k = 6
		goto a
	}
	al = gd
	goto Y
Z:
	m.StepsLeft = b - 1
	gg = Fn6274(m, al)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		i = al
		j = ak
		k = 7
		goto a
	}
	b0 = gg
	goto aa
ab:
	m.G0 = J + 16
	m.StepsLeft = b
	return b0
}
func Fn6426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, W, X, Y, Z, aa, n, ab, ac, ad, ae, af, d, v, r, g int32
	var H, ag, ah, ai, aj, ak, al, am, f, an, I, J, s, w, ao, K int32
	var ap, aq, c, ar, e, as, at, t, x, L, N, au, O, av, aw, o int32
	var ax, p, ay, az, aA, y, aB, aC, u, aD, aE, aF, z, A, aG, B int32
	var aH, aI, aJ, aK, aL, P, aM, aN, Q, R, aO, aP, aQ, aR, aS, aT int32
	var aU, S, aV, aW, C, T, D, E, aX, U, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, V, a6, a7, a8, a9, ba, bb, F, bc, bd, be, h, i, j int32
	var k, l, bf, bg, bh, bi, bj, bk, q, bl, bm, bn int32
	G = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	d = l0
	v = l1
	r = l2
	g = l3
	H = G
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	f = G
g:
	an = m.G1
	if an == 0 {
		goto h
	}
	s = v
	w = H
i:
	ao = m.G1
	K = 0
	if base.B2i32(ao == K)|base.B2i32(f == K) != 0 {
		goto j
	}
	c = s
k:
	ar = m.G1
	if ar != 0 {
		goto l
	}
	e = base.B2i32(c == 0)
m:
	as = m.G1
	at = m.G1
	if at != 0 {
		goto n
	}
	if e != 0 {
		p = g
		goto b
	}
	if c&3 != 0 {
		p = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t&2048 != 0 {
		p = t
		goto b
	}
	x = t
	L = base.B2i32(t&16415 != 16389)
o:
	if L != 0 {
		goto p
	}
	N = 1
q:
	if N != 0 {
		goto r
	}
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	p = x
b:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	y = p
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	u = d
z:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	aF = m.G1
	if aF == 0 {
		goto C
	}
	z = u
	A = y
D:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
F:
	ba = m.G1
	if ba == 0 {
		goto G
	}
	F = z
H:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
J:
	be = m.G1
	if be == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+16))
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = ab
	v = af
	r = ac
	g = ad
	H = ae
	goto e
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = l
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = w
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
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
	f = am
	goto g
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if I < 0 {
		goto L
	}
	J = I
M:
	s = v | 65536
	w = J
	goto i
L:
	*(*int32)(unsafe.Add(a, _consts[49])) = 8
	J = -1
	goto M
j:
	m.StepsLeft = b - 1
	ap = Fn6348(m, w, s, r, g)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		h = d
		i = s
		j = r
		k = g
		l = 0
		goto a
	}
	c = ap
	goto k
l:
	e = r
	goto m
n:
	x = g
	L = e
	goto o
p:
	N = as
	goto q
r:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 1) != 0 {
		goto N
	}
O:
	goto s
N:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	O = 1
	av = m.G1
	if av == O {
		h = d
		i = c
		j = e
		k = x
		l = O
		goto a
	}
	goto O
t:
	o = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if o == 0 {
		y = o
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ax < 0 {
		z = d
		A = o
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = d
	m.StepsLeft = b
	return c
u:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		h = d
		i = c
		j = e
		k = p
		l = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	u = aC
	goto z
A:
	m.StepsLeft = b - 1
	Fn5099(m, u, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		h = u
		i = c
		j = e
		k = y
		l = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	B = 0
	aH = m.G1
	if aH == 2 {
		goto P
	}
	Q = B
	R = B
Q:
	aO = m.G1
	if aO == 2 {
		goto R
	}
	S = B
S:
	aV = m.G1
	if aV == 0 {
		goto T
	}
	D = Q
	E = R
U:
	aX = m.G1
	U = 0
	if base.B2i32(aX == U)|base.B2i32(S == U) != 0 {
		goto V
	}
W:
	aZ = m.G1
	if aZ == 0 {
		goto X
	}
c:
	a9 = m.G1
	if a9 == 1 {
		h = z
		i = c
		j = e
		k = A
		l = 4
		goto a
	}
	goto F
P:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 8
	aL = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	aN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = aN
	R = aM
	goto Q
Y:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(V))) = E
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = D
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	goto c
R:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	S = aU
	goto S
T:
	aW = m.G0
	C = aW - 16
	m.G0 = C
	m.StepsLeft = b - 1
	T = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = T
	D = T
	E = C
	goto U
V:
	m.StepsLeft = b - 1
	Fn10226(m, D)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto Y
	}
	goto W
X:
	m.G0 = E + 16
	goto c
G:
	bb = *(*int32)(unsafe.Add(a, _consts[4]))
	F = bb
	goto H
I:
	m.StepsLeft = b - 1
	Fn5099(m, F, 27762368, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		h = F
		i = c
		j = e
		k = A
		l = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6583(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aN, aO, aP, aQ, aR, l, aS, aT, aU, c, al, am, aV, aW, aX int32
	var aY, aZ, a0, a1, j, a2, a3, an, a4, w, k, a5, ao, a6, a7, a8 int32
	var a9, ba, ap, bb, bc, x, h, bd, be, bf, bg, bh, bi, bj, bk, aq int32
	var bl, bm, P, bn, Q, bo, bp, bq, br, bs, bt, ar, bu, bv, bw, as int32
	var bx, y, by, at, au, R, bz, bA, av, bB, f, bC, bD, z, bE, S int32
	var bF, bG, bH, bI, bJ, T, bK, bL, bM, A, aw, ax, bN, bO, bP, bQ int32
	var bR, bS, bT, ay, bU, bV, U, V, B, bW, az, bX, bY, C, bZ, aA int32
	var b0, b1, b2, b3, b4, b5, W, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var D, cf, cg, ch, X, Y, ci, E, F, cj, Z, aB, ck, aa, cl, cm int32
	var cn, co, cp, ab, cq, cr, cs, i, aC, aD, ct, cu, cv, cw, cx, cy int32
	var cz, G, cA, cB, cC, cD, H, n, cE, aE, cF, cG, o, cH, I, cI int32
	var cJ, cK, J, cL, cM, aF, cN, ac, cO, cP, cQ, ad, ae, af, ag, cR int32
	var cS, cT, cU, cV, cW, ah, cX, cY, cZ, c0, c1, p, q, r, c2, c3 int32
	var c4, c5, c6, c7, s, c8, c9, da int32
	var aG, db, dc, aH, g, dd, d, de, df, dg, dh, aI, aJ, e, ai, K int64
	var aj, L, ak, aK, t, N, aL, aM, u, v int64
	_ = cM
	O = 0
	aG = 0
	aN = m.G1
	if aN == 2 {
		goto i
	}
	c = l0
	al = O
	aH = aG
	am = O
	g = aG
j:
	aV = m.G1
	if aV == 2 {
		goto k
	}
	j = O
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	w = al
	d = aH
	k = am
n:
	a5 = m.G1
	ao = 0
	if base.B2i32(a5 == ao)|base.B2i32(j == ao) != 0 {
		goto o
	}
	y = w
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	R = y
r:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	f = R
t:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	z = c
v:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	e = g
x:
	ca = m.G1
	if ca == 0 {
		goto y
	}
	D = z
	aj = d
z:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
B:
	ch = m.G1
	if ch == 0 {
		goto C
	}
	X = D
	Y = f
	L = aj
	ak = e
e:
	ci = m.G1
	if ci != 0 {
		goto D
	}
	aK = L + 1024
E:
	E = X
	F = Y
	t = aK
	N = ak
c:
	cj = m.G1
	if cj == 0 {
		goto F
	}
	Z = E
	aB = F
	aL = t
	aM = N
G:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	c1 = m.G1
	if c1 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 28
	aR = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	db = *(*int64)(unsafe.Add(a, uint32(l)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dc = *(*int64)(unsafe.Add(a, uint32(l)+8))
	c = aS
	al = aU
	aH = dc
	am = aT
	g = db
	goto j
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = r
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(s))) = p
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = v
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 28
	m.StepsLeft = b
	return 0
k:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	j = a1
	goto l
m:
	a3 = m.G0
	an = a3 - 144
	m.G0 = an
	a4 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dd = int64(*(*int32)(unsafe.Add(a, uint32(c+56))))
	w = a4
	d = dd
	k = an
	goto n
o:
	a6 = m.G1
	if a6 == 2 {
		goto K
	}
	x = w
	h = k
L:
	bd = m.G1
	be = m.G1
	if be == 2 {
		goto M
	}
	aq = 0
N:
	if base.B2i32(bd == 0)|base.B2i32(aq == 0) != 0 {
		goto O
	}
	P = x
P:
	bn = m.G1
	if bn == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bx = m.G1
	if bx == 1 {
		p = c
		q = w
		u = d
		v = g
		r = 0
		goto a
	}
	y = as
	goto p
K:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	bc = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	x = bb
	h = bc
	goto L
R:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = x
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = h
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	as = 0
	goto f
M:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	aq = bk
	goto N
O:
	m.StepsLeft = b - 1
	bl = Fn12502(m, x, h)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto R
	}
	P = bl
	goto P
Q:
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[50]))
	if Q == 0 {
		goto b
	}
	de = *(*int64)(unsafe.Add(a, uint32(h)))
	if de != 1 {
		goto b
	}
	df = *(*int64)(unsafe.Add(a, uint32(h)+8))
	dg = *(*int64)(unsafe.Add(a, _consts[51]))
	if uint64(df) <= uint64(dg) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Q
b:
	as = P
	goto f
q:
	if y != 0 {
		X = c
		Y = y
		L = d
		ak = g
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+24))
	au = base.B2i32(at&61440 != 32768)
	if at&61440 != 32768 {
		X = c
		Y = au
		L = d
		ak = g
		goto e
	}
	R = au
	goto r
s:
	m.StepsLeft = b - 1
	bA = Fn6339(m, c)
	a = m.M
	b = m.StepsLeft
	av = 1
	bB = m.G1
	if bB == av {
		p = c
		q = R
		u = d
		v = g
		r = av
		goto a
	}
	f = bA
	goto t
u:
	if f < 0 {
		Z = c
		aB = f
		aL = d
		aM = g
		goto G
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+8)))
	z = bD
	goto v
w:
	S = 0
	bF = m.G1
	if bF == 2 {
		goto S
	}
	A = z
	aw = S
	ax = S
T:
	bN = m.G1
	if bN == 2 {
		goto U
	}
	ay = S
V:
	bU = m.G1
	if bU == 0 {
		goto W
	}
	V = aw
	B = ax
X:
	bW = m.G1
	az = 0
	if base.B2i32(bW == az)|base.B2i32(ay == az) != 0 {
		goto Y
	}
	C = A
Z:
	bZ = m.G1
	if bZ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b9 = m.G1
	if b9 == 1 {
		p = z
		q = f
		u = d
		v = g
		r = 2
		goto a
	}
	e = aJ
	goto x
S:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	bL = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(T)+8))
	A = bK
	aw = bM
	ax = bL
	goto T
ab:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(W))) = A
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 12
	aJ = 0
	goto g
U:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ay = bT
	goto V
W:
	bV = m.G0
	U = bV - 16
	m.G0 = U
	V = U + 8
	B = U
	goto X
Y:
	m.StepsLeft = b - 1
	bX = Fn12543(m, A, V)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto ab
	}
	C = bX
	goto Z
aa:
	if C != 0 {
		goto ac
	}
	dh = *(*int64)(unsafe.Add(a, uint32(B)+8))
	aI = dh
ad:
	m.G0 = B + 16
	aJ = aI
	goto g
ac:
	if C == 76 {
		goto ae
	}
	aA = C
af:
	*(*int32)(unsafe.Add(a, _consts[49])) = aA
	aI = -1
	goto ad
ae:
	aA = 70
	goto af
y:
	cb = base.B2i32(e < 0)
	if e < 0 {
		E = cb
		F = f
		t = d
		N = e
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(k)+48))
	cc = base.B2i32(ai < e)
	if ai < e {
		E = cc
		F = f
		t = d
		N = e
		goto c
	}
	K = ai - e + d
	cd = base.B2i32(K < 2147483648)
	if K < 2147483648 {
		E = cd
		F = f
		t = K
		N = e
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, _consts[4]))
	D = ce
	aj = K
	goto z
A:
	m.StepsLeft = b - 1
	Fn5099(m, D, 25294635, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		p = D
		q = f
		u = aj
		v = e
		r = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aK = L
	goto E
F:
	m.G0 = k + 144
	m.StepsLeft = b
	return base.I32_wrap_i64(t)
H:
	aa = 0
	cl = m.G1
	if cl == 2 {
		goto ag
	}
	i = Z
	aC = aa
	aD = aa
ah:
	ct = m.G1
	if ct == 2 {
		goto ai
	}
	G = aa
aj:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
	H = aC
	n = aD
al:
	cE = m.G1
	aE = 0
	if base.B2i32(cE == aE)|base.B2i32(G == aE) != 0 {
		goto am
	}
	o = H
an:
	cH = m.G1
	if cH != 0 {
		goto ao
	}
	I = base.B2i32(n != 64)
ap:
	cI = m.G1
	if cI == 0 {
		goto aq
	}
	J = i
ar:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(G == 1) != 0 {
		goto as
	}
at:
	ac = J
h:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(G == 2) != 0 {
		goto au
	}
av:
	cQ = m.G1
	if cQ == 0 {
		goto aw
	}
ax:
	c0 = m.G1
	if c0 == 1 {
		p = Z
		q = aB
		u = aL
		v = aM
		r = 4
		goto a
	}
	goto I
ag:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 12
	cp = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	cr = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	i = cq
	aC = cs
	aD = cr
	goto ah
d:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = ag
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 12
	goto ax
ai:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	G = cz
	goto aj
ak:
	m.StepsLeft = b - 1
	cB = Fn5365(m)
	a = m.M
	b = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(i+24)))
	H = cD
	n = cC
	goto al
am:
	m.StepsLeft = b - 1
	cF = Fn5235(m, 25258639, n, H)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		ad = i
		ae = H
		af = n
		ag = 0
		goto d
	}
	o = cF
	goto an
ao:
	I = n
	goto ap
aq:
	if I != 0 {
		ac = i
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if cJ&131072 == 0 {
		ac = i
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, _consts[52]))
	J = cK
	goto ar
as:
	m.StepsLeft = b - 1
	cM = Fn10742(m, o, J, 27)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cN = m.G1
	if cN == aF {
		ad = J
		ae = o
		af = I
		ag = aF
		goto d
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn5273(m, o)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		ad = ac
		ae = o
		af = I
		ag = 2
		goto d
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = Fn6684(m, r)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	B = a1
	goto P
Q:
	O = 0
	m.StepsLeft = b - 1
	Fn5099(m, B, 25219037, O)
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
	by = Fn7510(m, t, T)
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
	Fn6761(m, e, z, u, A)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[53]))
	x = b7
	goto ak
al:
	E = 1
	m.StepsLeft = b - 1
	b9 = Fn4236(m, x, E, E)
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
	cp = *(*int32)(unsafe.Add(a, _consts[3]))
	G = cp
	goto G
H:
	m.StepsLeft = b - 1
	Fn5099(m, G, 25376863, 0)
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
func Fn7443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO, aP, y, S int32
	var n, o, T, U, V, aQ, aR, aS, aT, aU, aV, aW, z, aX, W, X int32
	var p, A, Y, B, Z, h, q, r, j, k, C, aa, aY, aZ, a0, a1 int32
	var ab, ac, ad, l, a2, a3, a4, a5, a6, s, a7, a8, a9, ba, f, ae int32
	var af, D, bb, bc, bd, be, bf, bg, bh, t, bi, bj, ag, bk, E, d int32
	var ah, bl, ai, F, G, bm, H, bn, aj, bo, bp, u, bq, br, ak, bs int32
	var I, bt, al, am, bu, bv, bw, J, K, L, bx, by, bz, bA, bB, bC int32
	var v, bD, bE, bF, an, bG, c, bH, bI, ao, bJ, ap, aq, ar, bK, w int32
	var N, bL, bM, as, bN, O, bO, bP, at, au, av, x, P, Q, aw, R int32
	var bQ, ax, ay, az, aA, aB, bR, bS, bT, bU, bV, bW, g, bX, bY, bZ int32
	var aC, aD int64
	i = 0
	aE = m.G1
	if aE == 2 {
		goto d
	}
	y = l0
	S = l1
	n = l2
	o = l3
	T = i
	U = i
	V = i
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	z = i
g:
	aX = m.G1
	if aX != 0 {
		goto h
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	A = *(*int32)(unsafe.Add(a, uint32(p+12)))
	Y = base.I32_rem_u_s(p+A+20, o)
	if Y != 0 {
		goto i
	}
	B = W
j:
	Z = *(*int32)(unsafe.Add(a, uint32(p+8)))
	h = p
	q = A
	r = B
	j = X
	k = Z
	C = W
	aa = base.B2i32(uint32(Z) < uint32(n+A+B))
k:
	aY = m.G1
	if aa|aY == 0 {
		goto l
	}
	a1 = m.G1
	ab = 0
	if base.B2i32(a1 == ab)|base.B2i32(z == ab) != 0 {
		goto m
	}
	c = h
n:
	bH = m.G1
	if bH == 0 {
		goto o
	}
	w = q
	N = r
p:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(z == 1) != 0 {
		goto q
	}
	O = k
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	au = w
	av = N
t:
	x = c
	P = au
	Q = av
	aw = O
	R = C
u:
	bQ = m.G1
	if bQ == 0 {
		goto v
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
	y = aJ
	S = aK
	n = aL
	o = aM
	T = aP
	U = aN
	V = aO
	goto e
b:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aB
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = j
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 28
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
	z = aW
	goto g
h:
	h = y
	q = S
	r = o
	j = T
	k = U
	C = V
	aa = i
	goto k
i:
	B = o - Y
	goto j
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	x = h
	P = q
	Q = r
	aw = a0
	R = aZ
	goto u
m:
	ac = 2
	ad = 20
	l = 0
	a2 = m.G1
	if a2 == ac {
		goto w
	}
	f = ac
	ae = l
	af = l
	D = l
x:
	bb = m.G1
	if bb == 2 {
		goto y
	}
	t = l
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	E = ae
	d = af
	ah = l
	aD = 0
B:
	bl = m.G1
	if bl == 0 {
		goto C
	}
	H = D
D:
	bn = m.G1
	aj = 0
	if base.B2i32(bn == aj)|base.B2i32(t == aj) != 0 {
		goto E
	}
F:
	bp = m.G1
	if bp == 0 {
		goto G
	}
	u = H
H:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(t == 1) != 0 {
		goto I
	}
	I = f
J:
	bt = m.G1
	if bt == 0 {
		goto K
	}
	al = I
	am = u
L:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(t == 2) != 0 {
		goto M
	}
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
		ay = h
		az = q
		aA = r
		aB = 0
		goto b
	}
	c = an
	goto n
w:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f = a7
	ae = ba
	af = a8
	D = a9
	goto x
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = L
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = E
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
	an = 0
	goto c
y:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	t = bh
	goto z
A:
	bj = m.G0
	ag = bj - 16
	m.G0 = ag
	aC = base.I64_extend_i32_u(k) * base.I64_extend_i32_u(f)
	bk = *(*int32)(unsafe.Add(a, _consts[3]))
	E = bk
	d = ag
	ah = base.I32_wrap_i64(int64(uint64(aC) >> 32))
	aD = aC
	goto B
C:
	if ah == 0 {
		goto P
	}
	G = D
Q:
	m.StepsLeft = b - 1
	bm = Fn5648(m)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		al = f
		am = G
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	H = G
	goto D
P:
	ai = base.I32_wrap_i64(aD)
	F = ai + ad
	if uint32(ai) <= uint32(F) {
		u = F
		goto H
	}
	G = F
	goto Q
E:
	m.StepsLeft = b - 1
	Fn5649(m, E, 25172922, d)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		J = f
		K = H
		L = 0
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	br = Fn5838(m, u)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bs = m.G1
	if bs == ak {
		J = f
		K = u
		L = ak
		goto a
	}
	I = br
	goto J
K:
	m.G0 = d + 16
	an = I
	goto c
M:
	m.StepsLeft = b - 1
	Fn5650(m)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		J = al
		K = am
		L = 2
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+ao)))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ap
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ap
	aq = c + ao
	ar = bJ << 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	bK = base.I32_div_u_s(ar, int32(24))
	w = bK << 2
	N = aq
	goto p
q:
	m.StepsLeft = b - 1
	bM = Fn5838(m, w)
	a = m.M
	b = m.StepsLeft
	as = 1
	bN = m.G1
	if bN == as {
		ay = c
		az = w
		aA = N
		aB = as
		goto b
	}
	O = bM
	goto r
s:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	*(*int32)(unsafe.Add(a, uint32(c+16))) = O
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	at = 0
	au = at
	av = at
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(x+4))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(x+12))) = Q + (P + n)
	ax = Q + (x + P) + 20
	*(*int32)(unsafe.Add(a, uint32(aw+R<<2))) = ax
	m.StepsLeft = b
	return ax
}
func Fn7538(m *base.Module, l0 int32, l1 int32) int32 {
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
	a2 = Fn4300(m, c, d)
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
	aD = float64(0)
	ah = K
	ai = K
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
	G = aD
	l = ah
	n = ai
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
	aD = cC
	ah = bd
	ai = bc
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
	G = aE
	l = 0
	n = aj
	goto R
S:
	if N != 0 {
		w = l
		goto d
	}
	m.StepsLeft = b - 1
	cD = Fn12675(m, G, n+8)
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
	bq = Fn4294(m, ab)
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
	bt = Fn4255(m, v)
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
	bw = Fn4300(m, k, P)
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
	z = 3607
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
	b4 = Fn5714(m, A)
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
	b7 = Fn5320(m)
	a = m.M
	b = m.StepsLeft
	Y = b7
	goto ak
al:
	m.StepsLeft = b - 1
	b9 = Fn10287(m, z, T, X, U, 0, Y)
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
	cq = Fn4300(m, h, c)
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
func Fn7573(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, be, bf, bg, bh, bi, w, bj, bk, bl, bm, c, at, au, e, bn int32
	var bo, bp, bq, br, bs, bt, j, bu, bv, av, x, d, bw, bx, y, by int32
	var aw, ax, bz, bA, bB, bC, bD, V, bE, bF, bG, k, W, ay, bH, bI int32
	var bJ, bK, bL, bM, bN, az, bO, l, bP, aA, aB, bQ, bR, z, bS, aC int32
	var bT, bU, A, bV, bW, bX, bY, bZ, b0, X, b1, b2, b3, Y, b4, B int32
	var b5, b6, b7, aD, aE, b8, b9, aF, aG, ca, cb, n, C, cc, aH, cd int32
	var ce, cf, cg, ch, Z, ci, cj, ck, o, aa, aI, cl, cm, cn, co, cp int32
	var cq, cr, aJ, cs, p, ct, aK, aL, cu, cv, D, cw, aM, cx, cy, E int32
	var cz, cA, cB, cC, cD, cE, ab, cF, cG, cH, ac, aN, cI, g, cJ, cK int32
	var aO, ad, ae, aP, cL, af, aQ, aR, cM, aS, aT, aU, ag, ah, aV, cN int32
	var aW, q, r, aX, h, f, cO, F, cP, cQ, cR, cS, cT, cU, G, cV int32
	var cW, cX, cY, H, ai, aj, ak, cZ, c0, c1, c2, c3, c4, c5, c6, aY int32
	var aZ, c7, c8, a0, c9, da, db, dc, dd, de, df, I, dg, dh, di, a1 int32
	var dj, J, dk, K, s, L, dl, al, a2, a3, dm, dn, am, do, an, dp int32
	var dq, dr, ds, dt, t, du, dv, dw, dx, dy, N, O, ao, a4, ap, dz int32
	var dA, dB, dC, dD, dE, dF, aq, dG, dH, a5, i, dI, a6, dJ, dK, ar int32
	var dL, dM, a7, a8, as, dN, a9, dO, dP, ba, bb, bc, bd, dQ, dR, dS int32
	var dT, dU, dV, u, dW, dX, dY, dZ, d0, P, Q, R, S, T, d1, d2 int32
	var d3, d4, d5, d6, U, d7, d8, d9 int32
	v = 0
	be = m.G1
	if be == 2 {
		goto n
	}
	c = l0
	at = v
	au = v
	e = v
o:
	bn = m.G1
	if bn == 2 {
		goto p
	}
	j = v
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	x = at
	d = au
s:
	bw = m.G1
	if bw == 0 {
		goto t
	}
	y = x
u:
	by = m.G1
	aw = 0
	if base.B2i32(by == aw)|base.B2i32(j == aw) != 0 {
		goto v
	}
	B = y
w:
	b5 = m.G1
	if b5 == 0 {
		goto x
	}
	aE = B
y:
	b8 = m.G1
	if b8 == 0 {
		goto z
	}
	n = aE
	C = e
A:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(j == 1) != 0 {
		goto B
	}
	g = C
C:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	h = n
	f = g
a:
	cO = m.G1
	if cO == 0 {
		goto E
	}
	F = h
F:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	J = F
H:
	dk = m.G1
	if base.B2i32(dk == 0)&base.B2i32(J == 10) != 0 {
		al = c
		a2 = J
		a3 = f
		goto I
	}
	K = c
	s = J
	L = f
d:
	dl = m.G1
	if dl == 0 {
		goto J
	}
	al = K
	a2 = s
	a3 = L
I:
	dm = m.G1
	if dm == 0 {
		goto K
	}
	am = d
L:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
N:
	d0 = m.G1
	if d0 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = bj
	at = bm
	au = bk
	e = bl
	goto o
c:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = T
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(U))) = P
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = S
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	m.StepsLeft = b
	return 0
p:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	j = bt
	goto q
r:
	bv = m.G0
	av = bv - 16
	m.G0 = av
	x = base.B2i32(c&1 == 0)
	d = av
	goto s
t:
	if x != 0 {
		aE = x
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, _consts[53]))
	y = bx
	goto u
v:
	ax = 0
	bz = m.G1
	if bz == 2 {
		goto P
	}
	k = y
	W = 62
	ay = ax
Q:
	bH = m.G1
	if bH == 2 {
		goto R
	}
	az = ax
S:
	bO = m.G1
	if bO == 0 {
		goto T
	}
	l = ay
U:
	bP = m.G1
	aA = 0
	if base.B2i32(bP == aA)|base.B2i32(az == aA) != 0 {
		goto V
	}
	z = k
W:
	bS = m.G1
	if bS == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b4 = m.G1
	if b4 == 1 {
		P = c
		Q = y
		R = d
		S = e
		T = 0
		goto c
	}
	B = Y
	goto w
P:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 12
	bD = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	bF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(V)+8))
	k = bE
	W = bF
	ay = bG
	goto Q
Y:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aB
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(X))) = k
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = l
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	Y = 0
	goto e
R:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	az = bN
	goto S
T:
	if k != 0 {
		l = 0
		goto U
	}
	Y = 1
	goto e
V:
	aB = 0
	m.StepsLeft = b - 1
	bQ = Fn10906(m, k, W, aB)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto Y
	}
	z = bQ
	goto W
X:
	if z == 0 {
		A = l
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if aC == 0 {
		A = l
		goto f
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bT&15 == 7 {
		A = l
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	A = int32(uint32(bU)>>20) & 1
f:
	Y = A
	goto e
x:
	b6 = base.B2i32(B == 0)
	if B == 0 {
		h = b6
		f = e
		goto a
	}
	b7 = base.B2i32(1 < c)
	if 1 < c {
		goto Z
	}
	aD = 0
aa:
	K = b7
	s = aD
	L = e
	goto d
Z:
	aD = 6
	goto aa
z:
	b9 = base.B2i32(c == 0)
	if c == 0 {
		h = b9
		f = e
		goto a
	}
	aF = c & 2
	if aF != 0 {
		h = aF
		f = e
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = base.B2i32(aG&31 != 10)
	if aG&31 != 10 {
		h = ca
		f = e
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, _consts[53]))
	n = 0
	C = cb
	goto A
B:
	aH = 0
	cd = m.G1
	if cd == 2 {
		goto ab
	}
	o = C
	aa = 62
	aI = aH
ac:
	cl = m.G1
	if cl == 2 {
		goto ad
	}
	aJ = aH
ae:
	cs = m.G1
	if cs == 0 {
		goto af
	}
	p = aI
ag:
	ct = m.G1
	aK = 0
	if base.B2i32(ct == aK)|base.B2i32(aJ == aK) != 0 {
		goto ah
	}
	D = o
ai:
	cw = m.G1
	if cw == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aN = 1
	cI = m.G1
	if cI == aN {
		P = c
		Q = n
		R = d
		S = C
		T = aN
		goto c
	}
	g = ac
	goto C
ab:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	cj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	o = ci
	aa = cj
	aI = ck
	goto ac
ak:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aL
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = p
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 12
	ac = 0
	goto g
ad:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aJ = cr
	goto ae
af:
	if o != 0 {
		p = 0
		goto ag
	}
	ac = 1
	goto g
ah:
	aL = 0
	m.StepsLeft = b - 1
	cu = Fn10906(m, o, aa, aL)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto ak
	}
	D = cu
	goto ai
aj:
	if D == 0 {
		E = p
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if aM == 0 {
		E = p
		goto h
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if cx&15 == 7 {
		E = p
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(D)))
	E = int32(uint32(cy)>>20) & 1
h:
	ac = E
	goto g
D:
	if g == 0 {
		h = n
		f = g
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cK&32 == 0 {
		K = c
		s = n
		L = g
		goto d
	}
	aO = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad&16384 == aO {
		goto al
	}
	af = 1
	aQ = ad & 16744448
	if aQ == 0 {
		q = af
		goto b
	}
	aR = c + 12
	cM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cM == 0 {
		goto am
	}
	r = 0
i:
	if r != 0 {
		goto an
	}
	aX = 6
ao:
	K = r
	s = aX
	L = g
	goto d
b:
	r = q
	goto i
j:
	q = 1
	goto b
k:
	ah = ag<<2 + aU - 4
	aV = ag
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cN != 0 {
		goto aq
	}
	aW = aV - 1
	if aW != 0 {
		ah = ah - 4
		aV = aW
		goto ap
	}
	goto j
am:
	if aQ == 32768 {
		q = af
		goto b
	}
	aT = int32(uint32(ad)>>15) & 511
	if aT == 0 {
		q = af
		goto b
	}
	aU = aR
	ag = aT
	goto k
ar:
	aS = 1
	if ae != aS {
		aU = aP
		ag = ae
		goto k
	}
	q = aS
	goto b
al:
	ae = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ae == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if cL == 0 {
		goto ar
	}
	r = 0
	goto i
aq:
	r = 0
	goto i
an:
	aX = aO
	goto ao
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	F = d + 12
	goto F
G:
	cQ = m.G1
	if cQ == 2 {
		goto as
	}
	H = c
	ai = 62
	aj = 1
	ak = F
at:
	cZ = m.G1
	c0 = m.G1
	if c0 == 2 {
		goto au
	}
	aY = 0
av:
	if base.B2i32(cZ == 0)|base.B2i32(aY == 0) != 0 {
		goto aw
	}
	a0 = H
ax:
	c9 = m.G1
	if c9 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dj = m.G1
	if dj == 1 {
		P = c
		Q = F
		R = d
		S = f
		T = 2
		goto c
	}
	J = a1
	goto H
as:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(G)))
	cW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = cV
	ai = cW
	aj = cX
	ak = cY
	goto at
az:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aZ
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ak
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	a1 = 0
	goto l
au:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aY = c6
	goto av
aw:
	aZ = 0
	m.StepsLeft = b - 1
	c7 = Fn10930(m, H, ai, aj, ak, 10, aZ)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto az
	}
	a0 = c7
	goto ax
ay:
	a1 = a0
	goto l
J:
	m.G0 = d + 16
	m.StepsLeft = b
	return s
K:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = dn
	goto L
M:
	an = 0
	dp = m.G1
	if dp == 2 {
		goto aA
	}
	N = al
	O = am
	ao = 25226624
	a4 = an
	ap = an
aB:
	dz = m.G1
	if dz == 2 {
		goto aC
	}
	aq = an
aD:
	dG = m.G1
	if dG == 0 {
		goto aE
	}
	i = a4
aF:
	dI = m.G1
	a6 = 0
	if base.B2i32(dI == a6)|base.B2i32(aq == a6) != 0 {
		goto aG
	}
	ar = O
aH:
	dL = m.G1
	if dL == 0 {
		goto aI
	}
	a8 = N
	as = ap
aJ:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(aq == 1) != 0 {
		goto aK
	}
aL:
	dP = m.G1
	if dP == 0 {
		goto aM
	}
aN:
	dZ = m.G1
	if dZ == 1 {
		P = al
		Q = a2
		R = am
		S = a3
		T = 3
		goto c
	}
	goto N
aA:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 20
	dt = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(t)))
	dv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	N = du
	O = dy
	ao = dv
	a4 = dw
	ap = dx
	goto aB
m:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bd
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bc
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 20
	goto aN
aC:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	aq = dF
	goto aD
aE:
	dH = m.G0
	a5 = dH - 16
	m.G0 = a5
	i = a5
	goto aF
aG:
	m.StepsLeft = b - 1
	dJ = Fn4517(m, O)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		ba = N
		bb = O
		bc = ap
		bd = 0
		goto m
	}
	ar = dJ
	goto aH
aI:
	dM = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	a7 = Fn7656(m, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	a8 = a7
	as = dM
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5099(m, as, 25208123, i)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dO = m.G1
	if dO == a9 {
		ba = a8
		bb = ar
		bc = as
		bd = a9
		goto m
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7583(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bb, bc, bd, be, bf, v, bg, bh, bi, c, ak, al, bj, bk, bl int32
	var bm, bn, bo, bp, g, bq, br, am, w, h, bs, an, bt, ao, ap, aq int32
	var T, bu, ar, bv, bw, bx, by, bz, as, bA, x, bB, bC, bD, bE, bF int32
	var bG, bH, U, bI, at, bJ, bK, bL, au, av, bM, aw, bN, bO, bP, ax int32
	var bQ, bR, bS, bT, bU, bV, ay, bW, bX, bY, bZ, az, aA, b0, aB, b1 int32
	var y, z, b2, V, b3, b4, b5, b6, b7, i, b8, b9, ca, cb, cc, cd int32
	var W, A, B, C, aC, aD, ce, cf, cg, ch, ci, cj, ck, X, cl, cm int32
	var Y, aE, cn, co, cp, D, E, Z, cq, aF, aG, cr, cs, e, ct, cu int32
	var aH, F, G, aa, cv, aI, aJ, aK, cw, aL, aM, aN, aO, cx, aP, cy int32
	var cz, aQ, aR, aS, aT, cA, cB, cC, cD, cE, cF, j, cG, cH, cI, aU int32
	var aV, cJ, d, cK, H, cL, aW, cM, ab, ac, cN, cO, I, cP, k, J int32
	var cQ, cR, K, cS, L, cT, cU, cV, cW, cX, N, cY, cZ, c0, c1, f int32
	var aX, aY, aZ, c2, c3, c4, c5, c6, c7, c8, a0, c9, da, ad, a1, o int32
	var db, dc, ae, O, af, ag, dd, a2, de, df, P, dg, a3, dh, di, ah int32
	var dj, dk, dl, dm, dn, do, Q, dp, dq, dr, a4, ds, ai, dt, du, dv int32
	var dw, p, q, r, dx, dy, dz, dA, dB, dC, R, dD, dE, dF int32
	var dG, l, dH, aj, dI, n, a5, a6, a7, a8, a9, ba, s, t, u float64
	S = 0
	bb = m.G1
	if bb == 2 {
		goto m
	}
	c = l0
	ak = S
	al = S
	l = float64(0)
n:
	bj = m.G1
	if bj == 2 {
		goto o
	}
	g = S
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	w = ak
	h = al
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	T = w
t:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(g == ar) != 0 {
		goto u
	}
	ba = l
v:
	az = c
	aA = T
	s = ba
w:
	b0 = m.G1
	if b0 == 0 {
		goto x
	}
	y = az
	z = aA
y:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	d = y
A:
	cK = m.G1
	if cK == 0 {
		goto B
	}
	H = z
C:
	cL = m.G1
	if cL == 0 {
		goto D
	}
	ac = H
E:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	I = ac
c:
	cP = m.G1
	if cP == 0 {
		goto H
	}
	k = d
	J = I
	t = s
d:
	cQ = m.G1
	if cQ == 0 {
		goto I
	}
	K = J
J:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	ai = k
L:
	dt = m.G1
	if dt == 0 {
		goto M
	}
N:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
P:
	dw = m.G1
	if dw == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dG = *(*float64)(unsafe.Add(a, uint32(v)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bg
	ak = bi
	al = bh
	l = dG
	goto n
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = r
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(R))) = p
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(R)+12)) = u
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 20
	m.StepsLeft = b
	return 0
o:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	g = bp
	goto p
q:
	br = m.G0
	am = br - 16
	m.G0 = am
	w = base.B2i32(c&1 == 0)
	h = am
	goto r
s:
	if w == 0 {
		goto R
	}
	bt = base.B2i32(c == 0)
	if c == 0 {
		k = c
		J = bt
		t = l
		goto d
	}
	ao = c & 2
	if ao != 0 {
		k = c
		J = ao
		t = l
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = base.B2i32(ap&31 != 10)
	if ap&31 != 10 {
		k = c
		J = aq
		t = l
		goto d
	}
	T = aq
	goto t
R:
	an = c >> 1
	az = an
	aA = w
	s = base.F64_convert_i32_s(an)
	goto w
u:
	bv = m.G1
	if bv == 2 {
		goto S
	}
	x = c
	aj = float64(0)
T:
	bB = m.G1
	if bB == 2 {
		goto U
	}
	U = 0
V:
	bI = m.G1
	at = 0
	if base.B2i32(bI == at)|base.B2i32(U == at) != 0 {
		goto W
	}
	n = aj
X:
	bK = m.G1
	bL = m.G1
	if bL != 0 {
		goto Y
	}
	au = base.F64_ne(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000)))
Z:
	if au != 0 {
		goto aa
	}
	av = 1
ab:
	if av != 0 {
		goto ac
	}
	a7 = n
ad:
	bP = m.G1
	if bP == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bZ = m.G1
	if bZ == 1 {
		p = c
		q = T
		u = l
		r = 0
		goto a
	}
	ba = a9
	goto v
S:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 12
	bz = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	dH = *(*float64)(unsafe.Add(a, uint32(as)+4))
	x = bA
	aj = dH
	goto T
g:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ax
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = x
	*(*float64)(unsafe.Add(a, uint32(ay)+4)) = a8
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 12
	a9 = float64(0)
	goto f
U:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	U = bH
	goto V
W:
	m.StepsLeft = b - 1
	dI = Fn4296(m, x)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		a8 = aj
		ax = 0
		goto g
	}
	n = dI
	goto X
Y:
	au = x
	goto Z
aa:
	av = bK
	goto ab
ac:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(U == 1) != 0 {
		goto af
	}
ag:
	bO = m.G1
	if bO != 0 {
		goto ah
	}
	if base.F64_lt(n, float64(0)) != 0 {
		goto ai
	}
	a5 = math.Float64frombits(uint64(0x7ff0000000000000))
aj:
	a6 = a5
ak:
	a7 = a6
	goto ad
af:
	m.StepsLeft = b - 1
	Fn5117(m, 25274016, 0)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bN = m.G1
	if bN == aw {
		a8 = n
		ax = aw
		goto g
	}
	goto ag
ah:
	a6 = n
	goto ak
ai:
	a5 = math.Float64frombits(uint64(0xfff0000000000000))
	goto aj
ae:
	a9 = a7
	goto f
x:
	aB = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aB
	b1 = *(*int32)(unsafe.Add(a, _consts[54]))
	y = aB
	z = b1
	goto y
z:
	V = 0
	b3 = m.G1
	if b3 == 2 {
		goto al
	}
	W = y
	A = z
	B = 4
	C = 20
	aC = V
	aD = V
am:
	ce = m.G1
	if ce == 2 {
		goto an
	}
	X = V
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
	D = W
	E = aC
	Z = aD
aq:
	cq = m.G1
	aF = 0
	if base.B2i32(cq == aF)|base.B2i32(X == aF) != 0 {
		goto ar
	}
	e = D
as:
	ct = m.G1
	cu = m.G1
	if cu != 0 {
		goto at
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if e&3 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F&31 != 26 {
		goto e
	}
	if F&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F & -131078
	aJ = F
	aK = aH
au:
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	aL = aJ
	aM = aK
	aN = base.B2i32(cw&64 == 0)
av:
	if aN != 0 {
		goto aw
	}
	aO = 1
ax:
	if aO != 0 {
		goto ay
	}
az:
	cz = m.G1
	if cz == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aV = 1
	cJ = m.G1
	if cJ == aV {
		p = y
		q = z
		u = s
		r = aV
		goto a
	}
	d = aU
	goto A
al:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 24
	b7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = b8
	A = cd
	B = b9
	C = ca
	aC = cb
	aD = cc
	goto am
i:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aT
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = Z
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	aU = 0
	goto h
an:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	X = ck
	goto ao
ap:
	cm = m.G0
	Y = cm - 16
	m.G0 = Y
	aE = 12
	cn = *(*int32)(unsafe.Add(a, uint32(W+28)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+aE)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+328)))
	D = cp
	E = Y
	Z = Y + aE
	goto aq
ar:
	aG = 1
	m.StepsLeft = b - 1
	cr = Fn5662(m, D, A, B, aG, C, Z)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == aG {
		aQ = D
		aR = B
		aS = C
		aT = 0
		goto i
	}
	e = cr
	goto as
at:
	aL = B
	aM = C
	aN = A
	goto av
e:
	G = int32(uint32(aH-12) >> 2)
	aa = 127
	cv = base.B2i32(uint32(G) < uint32(aa))
	if uint32(G) < uint32(aa) {
		goto aB
	}
	aI = aa
aC:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aI<<19 | 1610612736
	aJ = cv
	aK = G
	goto au
aB:
	aI = G
	goto aC
aw:
	aO = ct
	goto ax
ay:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(X == 1) != 0 {
		goto aD
	}
aE:
	goto az
aD:
	m.StepsLeft = b - 1
	Fn5663(m, e)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cy = m.G1
	if cy == aP {
		aQ = e
		aR = aL
		aS = aM
		aT = aP
		goto i
	}
	goto aE
aA:
	m.G0 = E + 16
	aU = e
	goto h
B:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = s
	H = base.B2i32(d == 0)
	goto C
D:
	if H != 0 {
		I = H
		goto c
	}
	aW = d & 3
	if aW != 0 {
		I = aW
		goto c
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ab = cM & 8
	if ab != 0 {
		I = ab
		goto c
	}
	ac = ab
	goto E
F:
	m.StepsLeft = b - 1
	Fn10641(m, d)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		p = d
		q = ac
		u = s
		r = 2
		goto a
	}
	goto G
H:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
I:
	cR = *(*int32)(unsafe.Add(a, _consts[55]))
	K = cR
	goto J
K:
	L = 0
	cT = m.G1
	if cT == 2 {
		goto aF
	}
	f = k
	aX = L
	aY = L
	aZ = L
aG:
	c2 = m.G1
	if c2 == 2 {
		goto aH
	}
	a0 = L
aI:
	c9 = m.G1
	if c9 == 0 {
		goto aJ
	}
	ae = f
	O = aX
	af = aY
	ag = aZ
aK:
	dd = m.G1
	a2 = 0
	if base.B2i32(dd == a2)|base.B2i32(a0 == a2) != 0 {
		goto aL
	}
	P = O
aM:
	dg = m.G1
	if dg == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ds = m.G1
	if ds == 1 {
		p = k
		q = K
		u = t
		r = 3
		goto a
	}
	ai = a4
	goto L
aF:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(N)))
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f = cY
	aX = cZ
	aY = c1
	aZ = c0
	goto aG
aO:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = af
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	a4 = 0
	goto j
aH:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	a0 = c8
	goto aI
aJ:
	da = m.G0
	ad = da - 16
	m.G0 = ad
	if f == 0 {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	o = f + 4
b:
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	dc = Fn7655(m, db)
	a = m.M
	b = m.StepsLeft
	ae = 0
	O = dc
	af = ad + 15
	ag = ad
	goto aK
k:
	switch f {
	case 0:
		o = 28518452
		goto b
	default:
	case 2:
		goto aP
	case 6:
		goto aQ
	}
	if f&1 != 0 {
		goto aR
	}
	a1 = 28520028
aS:
	o = a1
	goto b
aQ:
	o = 28518448
	goto b
aP:
	o = 28518444
	goto b
aR:
	a1 = 28518380
	goto aS
aL:
	m.StepsLeft = b - 1
	de = Fn10640(m, O, af, 4972)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aO
	}
	P = de
	goto aM
aN:
	if P == 2 {
		ah = ae
		goto l
	}
	a3 = P + 16
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if dh&32 == 0 {
		ah = a3
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(a3)))
	ah = di
l:
	m.G0 = ag + 16
	a4 = ah
	goto j
M:
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	goto N
O:
	m.StepsLeft = b - 1
	Fn5099(m, K, 25206346, h)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		p = ai
		q = K
		u = t
		r = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7588(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aq, ar, as, at, au, t, av, aw, ax, ay, d, c, T, h, az int32
	var aA, aB, aC, aD, aE, aF, f, aG, u, aH, v, aI, i, aJ, U, aK int32
	var aL, g, aM, V, W, E, aN, aO, X, aP, F, aQ, j, Y, k, aR int32
	var w, aS, Z, aa, ab, G, H, aT, aU, aV, I, aW, J, x, aX, y int32
	var aY, K, aZ, a0, a1, a2, a3, L, a4, a5, a6, l, ac, ad, a7, a8 int32
	var a9, ba, bb, bc, bd, ae, be, af, bf, z, A, bg, ag, N, bh, bi int32
	var e, bj, O, ah, bk, ai, aj, bl, bm, bn, bo, bp, bq, P, br, bs int32
	var bt, ak, bu, Q, bv, n, al, am, bw, B, bx, an, R, S, ao, by int32
	var bz, bA, ap, o, bB, p, q, r, s, bC, bD, bE, bF, bG, bH, C int32
	var bI, bJ, bK int32
	D = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	d = l0
	c = l1
	T = D
	h = D
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	f = D
h:
	aG = m.G1
	if aG != 0 {
		goto i
	}
	u = base.B2i32(d&1 == 0)
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	v = u
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	i = v
n:
	aJ = m.G1
	U = 0
	if base.B2i32(aJ == U)|base.B2i32(f == U) != 0 {
		goto o
	}
	g = h
p:
	aM = m.G1
	if aM == 0 {
		goto q
	}
	E = d
r:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	F = E
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	j = F
	Y = i
	k = g
v:
	aR = m.G1
	if aR != 0 {
		goto w
	}
	w = base.B2i32(c == 0)
x:
	aS = m.G1
	if aS == 0 {
		goto y
	}
	H = w
z:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	I = j
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
	J = I
	x = H
D:
	aX = m.G1
	if aX != 0 {
		goto E
	}
	y = J >> 1
F:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	Q = y
H:
	bv = m.G1
	if bv == 0 {
		R = Q
		S = x
		ao = k
		goto I
	}
	n = Q
	al = x
	am = k
J:
	bw = m.G1
	if bw == 0 {
		goto K
	}
	an = al
L:
	R = n
	S = an
	ao = am
I:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
	ap = S
N:
	o = ap
b:
	bB = m.G1
	if bB == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = av
	c = ay
	T = aw
	h = ax
	goto f
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = s
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = r
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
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
	f = aF
	goto h
i:
	u = T
	goto j
k:
	if u != 0 {
		n = d
		al = u
		am = h
		goto J
	}
	v = base.B2i32(c&1 == 0)
	goto l
m:
	if v != 0 {
		j = d
		Y = v
		k = h
		goto v
	}
	i = 1
	goto n
o:
	m.StepsLeft = b - 1
	aK = Fn7501(m, d, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		p = d
		q = i
		r = h
		s = 0
		goto a
	}
	g = aK
	goto p
q:
	if g == 1 {
		o = i
		goto b
	}
	V = 0
	W = base.B2i32(d^c < V)
	if W != V {
		E = W
		goto r
	}
	m.StepsLeft = b
	return g
s:
	m.StepsLeft = b - 1
	aO = Fn7503(m, g, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	aP = m.G1
	if aP == X {
		p = E
		q = i
		r = g
		s = X
		goto a
	}
	F = aO
	goto t
u:
	m.StepsLeft = b
	return F
w:
	w = Y
	goto x
y:
	if w != 0 {
		G = w
		goto c
	}
	Z = c & 2
	if Z != 0 {
		G = Z
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = base.B2i32(aa&31 == 10)
	if aa&31 == 10 {
		J = j
		x = ab
		goto D
	}
	G = ab
c:
	H = G
	goto z
A:
	m.StepsLeft = b - 1
	aU = Fn7563(m, j, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		p = j
		q = H
		r = k
		s = 2
		goto a
	}
	I = aU
	goto B
C:
	m.StepsLeft = b
	return I
E:
	y = J
	goto F
G:
	K = 0
	aZ = m.G1
	if aZ == 2 {
		goto P
	}
	l = y
	ac = K
	ad = K
Q:
	a7 = m.G1
	if a7 == 2 {
		goto R
	}
	ae = K
S:
	be = m.G1
	if be == 0 {
		goto T
	}
	z = ac
	A = ad
U:
	bg = m.G1
	ag = 0
	if base.B2i32(bg == ag)|base.B2i32(ae == ag) != 0 {
		goto V
	}
	e = z
W:
	bj = m.G1
	if bj == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		p = y
		q = x
		r = k
		s = 3
		goto a
	}
	Q = ak
	goto H
P:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	l = a4
	ac = a5
	ad = a6
	goto Q
Y:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(P))) = l
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = A
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	ak = 0
	goto d
R:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ae = bd
	goto S
T:
	af = l >> 31
	bf = *(*int32)(unsafe.Add(a, _consts[53]))
	z = bf
	A = af ^ l - af
	goto U
V:
	N = 1
	m.StepsLeft = b - 1
	bh = Fn4236(m, z, N, N)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == N {
		goto Y
	}
	e = bh
	goto W
X:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O&16384 != 0 {
		goto Z
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = A
	ai = O
	aj = 1
aa:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aj
	if l < 0 {
		goto ab
	}
ac:
	ak = e
	goto d
Z:
	ah = O&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	ai = ah
	aj = A
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(e))) = ai & -8193
	goto ac
K:
	B = 2
	if n == 0 {
		o = B
		goto b
	}
	if n&2 != 0 {
		o = B
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if bx&31 != 10 {
		o = B
		goto b
	}
	an = B
	goto L
M:
	m.StepsLeft = b - 1
	bz = Fn4325(m, R, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		p = R
		q = S
		r = ao
		s = 4
		goto a
	}
	ap = bz
	goto N
O:
	m.StepsLeft = b
	return o
}
func Fn7617(m *base.Module, l0 int32, l1 int32) int32 {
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
	a1 = Fn4028(m, ad, l)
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
	bb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	be = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ae = ba
	af = be
	ag = bb
	N = bd
	A = bc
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
	bo = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	bp = Fn5818(m, 24)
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
	bs = Fn5665(m, p, 8199, 24)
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
	m.StepsLeft = b - 1
	ak = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ak
	F = ak
	goto V
W:
	m.StepsLeft = b - 1
	bx = Fn5664(m, F, E, 7, 24)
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
	bB = Fn5762(m, 0, 4)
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
	bT = Fn4046(m, h, I)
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
	bY = Fn4046(m, h, J)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = b2
	goto G
H:
	m.StepsLeft = b - 1
	Fn5099(m, Y, 25284631, e)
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
func Fn7722(m *base.Module, l0 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aU, aV, aW, aX, aY, o, aZ, a0, p, V, a1, a2, a3, a4, a5 int32
	var a6, a7, j, a8, W, a9, d, c, C, ba, X, Y, bb, bc, bd, Z int32
	var be, bf, bg, bh, bi, aa, bj, q, bk, bl, bm, bn, bo, bp, bq, D int32
	var br, ab, bs, bt, bu, ac, ad, bv, ae, bw, bx, by, af, bz, bA, bB int32
	var bC, bD, bE, ag, bF, bG, bH, bI, bJ, bK, ah, bL, bM, bN, bO, bP int32
	var E, bQ, bR, bS, k, F, ai, bT, bU, bV, bW, bX, bY, bZ, G, b0 int32
	var b1, r, aj, b2, ak, al, b3, b4, b5, b6, H, b7, am, b8, b9, an int32
	var ao, ca, cb, cc, cd, ce, cf, I, cg, ch, ci, ap, cj, ck, cl, aq int32
	var ar, J, cm, s, cn, co, cp, cq, cr, cs, ct, cu, as, cv, t, cw int32
	var cx, cy, cz, cA, cB, cC, K, cD, at, cE, cF, cG, au, av, cH, aw int32
	var cI, cJ, cK, ax, cL, cM, cN, cO, cP, cQ, ay, cR, cS, cT, cU, cV int32
	var cW, az, cX, cY, cZ, c0, c1, L, c2, c3, c4, l, N, aA, c5, c6 int32
	var c7, c8, c9, da, db, O, dc, dd, u, aB, de, aC, aD, df, dg, dh int32
	var di, P, dj, aE, dk, dl, aF, aG, dm, dn, do, dp, dq, dr, Q, ds int32
	var dt, du, dv, dw, dx, v, w, dy, dz, dA, dB, dC, dD, x, dE, dF int32
	var dG int32
	var aH, dH, dI, f, e, dJ, R, dK, h, aI, aJ, aK, aL, aM, S, n float64
	var aN, dL, aO, g, dM, T, dN, i, aP, aQ, aR, aS, aT, U, y, dO float64
	var z, A float64
	B = 0
	aH = float64(0)
	aU = m.G1
	if aU == 2 {
		goto k
	}
	p = l0
	V = B
	f = aH
	e = aH
l:
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	j = B
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	d = p
	c = V
	C = B
p:
	ba = m.G1
	if ba == 0 {
		goto q
	}
	Y = C
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
t:
	bd = m.G1
	Z = 0
	if base.B2i32(bd == Z)|base.B2i32(j == Z) != 0 {
		goto u
	}
	S = f
v:
	bJ = m.G1
	if bJ == 0 {
		J = c
		g = S
		goto d
	}
	n = S
b:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
x:
	ck = m.G1
	if ck == 0 {
		goto y
	}
	aN = n
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	ar = c
	aO = aN
B:
	J = ar
	g = aO
d:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	s = J
D:
	cn = m.G1
	if cn == 0 {
		goto E
	}
F:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	U = e
H:
	cV = m.G1
	if cV == 0 {
		goto I
	}
	y = U
c:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
K:
	dw = m.G1
	if dw == 0 {
		goto L
	}
M:
	dx = m.G1
	if dx == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 24
	aY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	dH = *(*float64)(unsafe.Add(a, uint32(o)+16))
	dI = *(*float64)(unsafe.Add(a, uint32(o)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = aZ
	V = a0
	f = dI
	e = dH
	goto l
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = w
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*float64)(unsafe.Add(a, uint32(x)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = A
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 24
	m.StepsLeft = b
	return float64(0)
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	j = a7
	goto n
o:
	W = *(*int32)(unsafe.Add(a, uint32(p+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	d = a9
	c = W
	C = base.B2i32(W&1 == 0)
	goto p
q:
	if C != 0 {
		Y = base.B2i32(c == 0)
		goto r
	}
	X = c >> 1
	J = X
	g = base.F64_convert_i32_s(X)
	goto d
s:
	if Y != 0 {
		n = f
		goto b
	}
	if c&2 != 0 {
		n = f
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bc&31 - 4 {
	case 0:
		aN = f
		goto z
	default:
		n = f
		goto b
	case 6:
	}
	goto t
u:
	be = m.G1
	if be == 2 {
		goto O
	}
	q = c
	R = float64(0)
P:
	bk = m.G1
	if bk == 2 {
		goto Q
	}
	D = 0
R:
	br = m.G1
	ab = 0
	if base.B2i32(br == ab)|base.B2i32(D == ab) != 0 {
		goto S
	}
	h = R
T:
	bt = m.G1
	bu = m.G1
	if bu != 0 {
		goto U
	}
	ac = base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000)))
V:
	if ac != 0 {
		goto W
	}
	ad = 1
X:
	if ad != 0 {
		goto Y
	}
	aK = h
Z:
	by = m.G1
	if by == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bI = m.G1
	if bI == 1 {
		v = c
		z = f
		A = e
		w = 0
		goto a
	}
	S = aM
	goto v
O:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 12
	bi = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	dJ = *(*float64)(unsafe.Add(a, uint32(aa)+4))
	q = bj
	R = dJ
	goto P
f:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = af
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = q
	*(*float64)(unsafe.Add(a, uint32(ag)+4)) = aL
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
	aM = float64(0)
	goto e
Q:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	D = bq
	goto R
S:
	m.StepsLeft = b - 1
	dK = Fn4296(m, q)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		aL = R
		af = 0
		goto f
	}
	h = dK
	goto T
U:
	ac = q
	goto V
W:
	ad = bt
	goto X
Y:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(D == 1) != 0 {
		goto ab
	}
ac:
	bx = m.G1
	if bx != 0 {
		goto ad
	}
	if base.F64_lt(h, float64(0)) != 0 {
		goto ae
	}
	aI = math.Float64frombits(uint64(0x7ff0000000000000))
af:
	aJ = aI
ag:
	aK = aJ
	goto Z
ab:
	m.StepsLeft = b - 1
	Fn5117(m, 25274016, 0)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bw = m.G1
	if bw == ae {
		aL = h
		af = ae
		goto f
	}
	goto ac
ad:
	aJ = h
	goto ag
ae:
	aI = math.Float64frombits(uint64(0xfff0000000000000))
	goto af
aa:
	aM = aK
	goto e
w:
	ah = 0
	bL = m.G1
	if bL == 2 {
		goto ah
	}
	k = c
	F = 4
	ai = ah
ai:
	bT = m.G1
	if bT == 2 {
		goto aj
	}
	G = ah
ak:
	b0 = m.G1
	b1 = m.G1
	if b1 != 0 {
		goto al
	}
	r = base.B2i32(k != 10)
am:
	if r != 0 {
		goto an
	}
	aj = 1
ao:
	if aj != 0 {
		goto ap
	}
aq:
	b5 = m.G1
	if b5 == 0 {
		goto ar
	}
	H = r
as:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(G == 1) != 0 {
		goto at
	}
au:
	b9 = m.G1
	if b9 == 0 {
		goto av
	}
aw:
	ap = 1
	cj = m.G1
	if cj == ap {
		v = c
		z = n
		A = e
		w = ap
		goto a
	}
	goto x
ah:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	bR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	k = bQ
	F = bR
	ai = bS
	goto ai
g:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ao
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(I))) = k
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = an
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	goto aw
aj:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	G = bZ
	goto ak
al:
	r = ai
	goto am
an:
	aj = b0
	goto ao
ap:
	b2 = m.G1
	ak = 0
	if base.B2i32(b2 == ak)|base.B2i32(G == ak) != 0 {
		goto ax
	}
ay:
	b4 = m.G1
	if b4 == 0 {
		goto az
	}
	goto aq
ax:
	al = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, al)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		an = r
		ao = al
		goto g
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b - 1
	b6 = Fn5143(m, k)
	a = m.M
	b = m.StepsLeft
	H = b6
	goto as
at:
	m.StepsLeft = b - 1
	Fn5142(m, k, H, F)
	a = m.M
	b = m.StepsLeft
	am = 1
	b8 = m.G1
	if b8 == am {
		an = H
		ao = am
		goto g
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aq = c + 12
	dL = *(*float64)(unsafe.Add(a, uint32(aq)))
	ar = aq
	aO = dL
	goto B
C:
	if d&1 == 0 {
		s = base.B2i32(d == 0)
		goto D
	}
	m.StepsLeft = b
	return base.F64_div(g, base.F64_convert_i32_s(d>>1))
E:
	if s != 0 {
		y = e
		goto c
	}
	if d&2 != 0 {
		y = e
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	switch co&31 - 4 {
	case 0:
		goto M
	default:
		y = e
		goto c
	case 6:
	}
	goto F
G:
	cq = m.G1
	if cq == 2 {
		goto aA
	}
	t = d
	T = float64(0)
aB:
	cw = m.G1
	if cw == 2 {
		goto aC
	}
	K = 0
aD:
	cD = m.G1
	at = 0
	if base.B2i32(cD == at)|base.B2i32(K == at) != 0 {
		goto aE
	}
	i = T
aF:
	cF = m.G1
	cG = m.G1
	if cG != 0 {
		goto aG
	}
	au = base.F64_ne(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000)))
aH:
	if au != 0 {
		goto aI
	}
	av = 1
aJ:
	if av != 0 {
		goto aK
	}
	aR = i
aL:
	cK = m.G1
	if cK == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cU = m.G1
	if cU == 1 {
		v = s
		z = g
		A = e
		w = 2
		goto a
	}
	U = aT
	goto H
aA:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(as)))
	dM = *(*float64)(unsafe.Add(a, uint32(as)+4))
	t = cv
	T = dM
	goto aB
i:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ax
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = t
	*(*float64)(unsafe.Add(a, uint32(ay)+4)) = aS
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	aT = float64(0)
	goto h
aC:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	K = cC
	goto aD
aE:
	m.StepsLeft = b - 1
	dN = Fn4296(m, t)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		aS = T
		ax = 0
		goto i
	}
	i = dN
	goto aF
aG:
	au = t
	goto aH
aI:
	av = cF
	goto aJ
aK:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(K == 1) != 0 {
		goto aN
	}
aO:
	cJ = m.G1
	if cJ != 0 {
		goto aP
	}
	if base.F64_lt(i, float64(0)) != 0 {
		goto aQ
	}
	aP = math.Float64frombits(uint64(0x7ff0000000000000))
aR:
	aQ = aP
aS:
	aR = aQ
	goto aL
aN:
	m.StepsLeft = b - 1
	Fn5117(m, 25274016, 0)
	a = m.M
	b = m.StepsLeft
	aw = 1
	cI = m.G1
	if cI == aw {
		aS = i
		ax = aw
		goto i
	}
	goto aO
aP:
	aQ = i
	goto aS
aQ:
	aP = math.Float64frombits(uint64(0xfff0000000000000))
	goto aR
aM:
	aT = aR
	goto h
I:
	m.StepsLeft = b
	return base.F64_div(g, U)
J:
	az = 0
	cX = m.G1
	if cX == 2 {
		goto aT
	}
	l = d
	N = 4
	aA = az
aU:
	c5 = m.G1
	if c5 == 2 {
		goto aV
	}
	O = az
aW:
	dc = m.G1
	dd = m.G1
	if dd != 0 {
		goto aX
	}
	u = base.B2i32(l != 10)
aY:
	if u != 0 {
		goto aZ
	}
	aB = 1
a0:
	if aB != 0 {
		goto a1
	}
a2:
	dh = m.G1
	if dh == 0 {
		goto a3
	}
	P = u
a4:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(O == 1) != 0 {
		goto a5
	}
a6:
	dl = m.G1
	if dl == 0 {
		goto a7
	}
a8:
	dv = m.G1
	if dv == 1 {
		v = s
		z = g
		A = y
		w = 3
		goto a
	}
	goto K
aT:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(L)))
	c3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	l = c2
	N = c3
	aA = c4
	goto aU
j:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = aG
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aF
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 12
	goto a8
aV:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	O = db
	goto aW
aX:
	u = aA
	goto aY
aZ:
	aB = dc
	goto a0
a1:
	de = m.G1
	aC = 0
	if base.B2i32(de == aC)|base.B2i32(O == aC) != 0 {
		goto a9
	}
ba:
	dg = m.G1
	if dg == 0 {
		goto bb
	}
	goto a2
a9:
	aD = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, aD)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		aF = u
		aG = aD
		goto j
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	di = Fn5143(m, l)
	a = m.M
	b = m.StepsLeft
	P = di
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5142(m, l, P, N)
	a = m.M
	b = m.StepsLeft
	aE = 1
	dk = m.G1
	if dk == aE {
		aF = P
		aG = aE
		goto j
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dO = *(*float64)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b
	return base.F64_div(g, dO)
}
func Fn7811(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ai, aj, ak, al, am, e, an, ao, ap, aq, ar, c, w, l, T int32
	var n, as, at, au, av, aw, ax, ay, o, az, f, aA, aB, U, V, p int32
	var q, x, aC, r, y, z, aD, W, aE, aF, A, aG, X, aH, B, Y int32
	var C, s, g, aI, aJ, t, D, E, d, h, Z, aK, aa, i, F, ab int32
	var ac, ad, aL, u, G, H, I, aM, ae, aN, aO, af, ag, ah, J, aP int32
	var v, K, L, N, aQ, aR, aS, O, P, Q, R, S, aT, aU, aV, aW int32
	var aX, aY, j, aZ, a0, a1 int32
	k = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	c = l0
	w = l1
	l = k
	T = k
	n = k
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	o = k
g:
	az = m.G1
	if az != 0 {
		goto h
	}
	f = c & 3
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	p = l
	q = f
	x = n
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	z = x
m:
	aD = m.G1
	W = 0
	if base.B2i32(aD == W)|base.B2i32(o == W) != 0 {
		goto n
	}
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	A = z
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	C = c
	s = p
	g = q
s:
	aI = m.G1
	if aI == 0 {
		goto t
	}
	u = C
	G = s
	H = g
	I = A
u:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
	af = u
	ag = G
	ah = H
	J = I
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	v = af
	K = ag
	L = ah
	N = J
c:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
B:
	aS = m.G1
	if aS == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = an
	w = ao
	l = ar
	T = ap
	n = aq
	goto e
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = S
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = P
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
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
	o = ay
	goto g
h:
	f = T
	goto i
j:
	if f != 0 {
		v = c
		K = l
		L = f
		N = n
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&31 != 12 {
		v = c
		K = l
		L = f
		N = n
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = U & -2
	p = U
	q = V
	x = V
	goto k
l:
	r = x
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 27771396 {
		A = r
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if y != 0 {
		r = y
		goto D
	}
	z = y
	goto m
n:
	m.StepsLeft = b - 1
	Fn5139(m, q, 27771396)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		O = c
		P = p
		Q = q
		R = z
		S = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = c + 20
	if p&1 == 0 {
		goto E
	}
	B = X
F:
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	C = B
	s = Y
	g = base.B2i32(Y == 0)
	goto s
E:
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	B = aH
	goto F
t:
	if g == 0 {
		goto G
	}
	ab = s
	ac = g
	ad = A
H:
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	u = aL
	G = ab
	H = ac
	I = ad
	goto u
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(C+8)))
	t = aJ
	D = s
	E = g
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
		i = E
		goto b
	}
	if d&3 != 0 {
		i = E
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h&31 != 5 {
		i = h
		goto b
	}
	Z = d + 16
	if h&8192 != 0 {
		goto J
	}
	aa = Z
K:
	if aa == w {
		af = t
		ag = D
		ah = h
		J = d
		goto y
	}
	i = h
b:
	F = D - 1
	if F != 0 {
		t = t + 4
		D = F
		E = i
		goto I
	}
	ab = F
	ac = i
	ad = d
	goto H
J:
	aK = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aK
	goto K
v:
	m.StepsLeft = b - 1
	Fn5099(m, u, 25215735, 0)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aN = m.G1
	if aN == ae {
		O = u
		P = G
		Q = H
		R = I
		S = ae
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b
	return J
A:
	m.StepsLeft = b - 1
	Fn5140(m, v, 25197914)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		O = v
		P = K
		Q = L
		R = N
		S = 2
		goto a
	}
	goto B
C:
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
	Fn7832(m, c, 25402733, d)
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
	Fn8065(m, c, e, r, k)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[43]))
	if aJ != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn12770(m, o)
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
	aP = *(*int32)(unsafe.Add(a, _consts[43]))
	if aP != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn12770(m, e)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = A + 16
	goto f
G:
	T = *(*int32)(unsafe.Add(a, _consts[56]))
	if T == 0 {
		goto I
	}
	h = T
J:
	if h == 0 {
		p = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[57]))
	if aL != 0 {
		p = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+328)))
	m.StepsLeft = b - 1
	Fn5763(m, aM, o)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	aN = Fn5645(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, aN, o)
	a = m.M
	b = m.StepsLeft
	goto c
I:
	m.StepsLeft = b - 1
	y = Fn11174(m)
	a = m.M
	b = m.StepsLeft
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
	V = *(*int32)(unsafe.Add(a, _consts[56]))
	if V == 0 {
		goto K
	}
	i = V
L:
	if i == 0 {
		q = i
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, _consts[57]))
	if aR != 0 {
		q = i
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+328)))
	m.StepsLeft = b - 1
	Fn5763(m, aS, e)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	aT = Fn5645(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, aT, e)
	a = m.M
	b = m.StepsLeft
	goto d
K:
	m.StepsLeft = b - 1
	B = Fn11174(m)
	a = m.M
	b = m.StepsLeft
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
func Fn7942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var t, D, E, F, G, H, c, I, J, K, L, N, O, P, Q, R int32
	var g, o, h, p, f, i, j, k, q, S, T, U, V, W, X, Y int32
	var r, Z, u, s, aa, ab, l, ac, ad, n, ae, af, v, ag, b, ah int32
	var w, x, y, ai, aj, z, A, B, ak, al, am, an, ao, ap, d, aq int32
	var ar, as int32
	var C, at, au, av, aw, ax, ay, az, aA int64
	t = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	g = l0
	o = l1
	h = l2
	p = l3
	f = l4
	i = l5
	j = l6
	k = l7
	q = t
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	r = t
e:
	Z = m.G1
	u = 0
	if base.B2i32(Z == u)|base.B2i32(r == u) != 0 {
		goto f
	}
	l = q
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	n = h
i:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(r == 1) != 0 {
		goto j
	}
	b = n
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 36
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
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = I
	o = R
	h = J
	p = K
	f = L
	i = N
	j = O
	k = P
	q = Q
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = B
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = A
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 36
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
	r = Y
	goto e
f:
	s = 0
	m.StepsLeft = e - 1
	aa = Fn7847(m, g, s, h, s, f)
	a = m.M
	e = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		z = h
		A = q
		B = s
		goto a
	}
	l = aa
	goto g
h:
	ad = *(*int32)(unsafe.Add(a, uint32(g+204)))
	n = ad
	goto i
j:
	m.StepsLeft = e - 1
	af = Fn7443(m, n, 85, 84, 4)
	a = m.M
	e = m.StepsLeft
	v = 1
	ag = m.G1
	if ag == v {
		z = n
		A = l
		B = v
		goto a
	}
	b = af
	goto k
l:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = C
	*(*int64)(unsafe.Add(a, uint32(b+12))) = C
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 21760
	at = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = at
	au = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = au
	w = 32
	*(*int32)(unsafe.Add(a, uint32(b+w))) = p
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	*(*int32)(unsafe.Add(a, uint32(b+24))) = o
	*(*int32)(unsafe.Add(a, uint32(l+w))) = b
	x = g + 208
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = y
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai&32767 | aj<<15
	av = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b+68))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b+76))) = aA
	m.StepsLeft = e
	return b
}
func Fn7969(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aC, aD, aE, aF, aG, h, aH, aI, aJ, aK, aL, c, e, ab, ac int32
	var ad, aM, aN, aO, aP, aQ, aR, aS, i, aT, aU, ae, G, d, aV, H int32
	var aW, af, r, s, aX, j, aY, ag, I, aZ, a0, a1, a2, a3, J, a4 int32
	var a5, a6, K, L, N, a7, a8, a9, ba, bb, bc, bd, O, be, ah, bf int32
	var bg, P, bh, bi, ai, bj, f, bk, aj, ak, bl, bm, bn, bo, bp, bq int32
	var Q, br, bs, bt, al, bu, t, bv, u, am, bw, k, bx, by, an, bz int32
	var v, bA, bB, ao, w, R, bC, bD, x, bE, bF, bG, ap, bH, y, aq int32
	var ar, bI, bJ, bK, bL, bM, S, T, bN, U, bO, bP, bQ, bR, bS, l int32
	var bT, bU, bV, bW, bX, z, A, B, n, as, bY, bZ, b0, b1, b2, b3 int32
	var b4, V, b5, b6, at, b7, b8, g, au, b9, ca, av, aw, cb, cc, W int32
	var cd, ce, cf, X, Y, Z, cg, aa, ch, ci, cj, ax, ay, az, aA, aB int32
	var ck, cl, cm, cn, co, cp, o, cq, cr, cs, ct, cu, C, D, E, F int32
	var cv, cw, cx, cy, cz, cA, p, cB, cC, cD int32
	_ = ch
	q = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	c = l0
	e = l1
	ab = q
	ac = q
	ad = q
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	i = q
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	G = ab
	d = ad
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	r = G
	s = ac
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	j = s
q:
	aY = m.G1
	ag = 0
	if base.B2i32(aY == ag)|base.B2i32(i == ag) != 0 {
		goto r
	}
	t = r
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	u = t
	am = j
u:
	bw = m.G1
	if bw != 0 {
		goto v
	}
	k = d + 12
w:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	v = u
y:
	bA = m.G1
	if bA == 0 {
		goto z
	}
	ao = v
A:
	w = ao
	R = k
B:
	bC = m.G1
	if bC == 0 {
		goto C
	}
	x = c
D:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
	ap = x
F:
	bH = m.G1
	if bH == 0 {
		goto a
	}
	y = ap
	aq = w
	ar = R
G:
	bI = m.G1
	if bI == 0 {
		goto H
	}
	S = y
	T = aq
I:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
a:
	cu = m.G1
	if cu == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aH
	e = aL
	ab = aI
	ac = aJ
	ad = aK
	goto i
b:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = F
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = d
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	m.StepsLeft = b
	return
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	i = aS
	goto k
l:
	aU = m.G0
	ae = aU - 16
	m.G0 = ae
	G = base.B2i32(e == 0)
	d = ae
	goto m
n:
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+164)))
	if H == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	switch int32(uint32(aW)>>8)&127 - 59 {
	case 0, 1, 2, 3, 4, 9, 42, 50, 51, 52:
		af = 1
		goto M
	default:
	}
	af = 0
M:
	if af == 0 {
		goto a
	}
	r = H
	s = base.B2i32(H != 1)
	goto o
p:
	if s != 0 {
		u = r
		am = s
		goto u
	}
	j = c + 164
	goto q
r:
	I = 0
	aZ = m.G1
	if aZ == 2 {
		goto N
	}
	K = 27866396
	L = I
	N = I
O:
	a7 = m.G1
	if a7 == 2 {
		goto P
	}
	O = I
Q:
	be = m.G1
	ah = 0
	if base.B2i32(be == ah)|base.B2i32(O == ah) != 0 {
		goto R
	}
	P = N
S:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(O == 1) != 0 {
		goto T
	}
	f = L
U:
	bk = m.G1
	if bk == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bu = m.G1
	if bu == 1 {
		C = c
		D = r
		E = j
		F = 0
		goto b
	}
	t = al
	goto s
N:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	a5 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = a4
	L = a6
	N = a5
	goto O
d:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = K
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aj
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	al = 0
	goto c
P:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	O = bd
	goto Q
R:
	m.StepsLeft = b - 1
	bf = Fn5838(m, 48)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		aj = N
		ak = 0
		goto d
	}
	P = bf
	goto S
T:
	m.StepsLeft = b - 1
	bi = Fn5838(m, 24)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bj = m.G1
	if bj == ai {
		aj = P
		ak = ai
		goto d
	}
	f = bi
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = P
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(f))) = 770
	al = f
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	w = t
	R = j
	goto B
v:
	k = am
	goto w
x:
	m.StepsLeft = b - 1
	by = Fn9464(m, u, e, k)
	a = m.M
	b = m.StepsLeft
	an = 1
	bz = m.G1
	if bz == an {
		C = c
		D = u
		E = k
		F = an
		goto b
	}
	v = by
	goto y
z:
	if v != 0 {
		y = c
		aq = v
		ar = k
		goto G
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+164)))
	ao = bB
	goto A
C:
	bD = *(*int32)(unsafe.Add(a, uint32(c+144)))
	x = bD
	goto D
E:
	m.StepsLeft = b - 1
	bF = Fn9467(m, w, e, x)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		C = x
		D = w
		E = R
		F = 2
		goto b
	}
	ap = bF
	goto F
H:
	bJ = *(*int32)(unsafe.Add(a, uint32(y+144)))
	bK = *(*int32)(unsafe.Add(a, uint32(y+148)))
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bL >> 15
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bM
	S = bK
	T = bJ
	goto I
J:
	U = 0
	bO = m.G1
	if bO == 2 {
		goto W
	}
	z = S
	A = T
	B = 25289783
	n = d
	as = U
X:
	bY = m.G1
	if bY == 2 {
		goto Y
	}
	V = U
Z:
	b5 = m.G1
	if b5 == 0 {
		goto aa
	}
	g = as
	au = U
ab:
	b9 = m.G1
	if b9 == 0 {
		goto ac
	}
ad:
	ca = m.G1
	av = 0
	if base.B2i32(ca == av)|base.B2i32(V == av) != 0 {
		goto ae
	}
	W = n
af:
	cd = m.G1
	if cd == 0 {
		goto ag
	}
	X = z
	Y = A
	Z = B
ah:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(V == 1) != 0 {
		goto ai
	}
e:
	cj = m.G1
	if cj == 0 {
		goto aj
	}
f:
	ct = m.G1
	if ct == 1 {
		C = S
		D = T
		E = ar
		F = 3
		goto b
	}
	goto a
W:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 20
	bS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	z = bT
	A = bU
	B = bV
	n = bW
	as = bX
	goto X
g:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aB
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = g
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
	goto f
Y:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	V = b4
	goto Z
aa:
	b6 = m.G0
	at = b6 - 16
	m.G0 = at
	m.StepsLeft = b - 1
	b7 = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	g = at
	au = base.B2i32(b8&-3 == 0)
	goto ab
ac:
	if au != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	goto ad
ae:
	aw = 0
	m.StepsLeft = b - 1
	cb = Fn5107(m, aw, z, A, B, n)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		ax = z
		ay = A
		az = B
		aA = n
		aB = aw
		goto g
	}
	W = cb
	goto af
ag:
	ce = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	cf = *(*int32)(unsafe.Add(a, _consts[36]))
	X = cf
	Y = g + 12
	Z = ce
	goto ah
ai:
	aa = 1
	m.StepsLeft = b - 1
	ch = Fn11034(m, Z, X, aa, Y)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == aa {
		ax = X
		ay = Y
		az = Z
		aA = W
		aB = aa
		goto g
	}
	goto e
aj:
	m.G0 = g + 16
	goto f
K:
	m.G0 = d + 16
	goto L
}
func Fn8090(m *base.Module, l0 int32) int32 {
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
	Fn7851(m, b, p, 25191058)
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
	aq = Fn8061(m, b, t)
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
	az = Fn8092(m, b, 314, J, 10, J)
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
func Fn8247(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aC, aD, aE, aF, aG, l, aH, aI, aJ, aK, e, J, K, ag, aL int32
	var aM, aN, aO, aP, aQ, aR, g, aS, aT, n, o, f, aU, ah, L, aV int32
	var aW, aX, aY, aZ, p, a0, a1, a2, a3, q, h, N, O, a4, a5, a6 int32
	var a7, a8, a9, ba, i, bb, ai, bc, bd, d, be, bf, P, j, bg, bh int32
	var bi, r, bj, aj, bk, bl, k, bm, bn, bo, Q, bp, ak, bq, br, bs int32
	var bt, s, t, u, v, bu, bv, bw, bx, by, bz, w, bA, bB, bC, al int32
	var bD, c, bE, bF, bG, am, bH, bI, x, bJ, an, bK, R, bL, ao, ap int32
	var bM, bN, y, bO, S, bP, bQ, z, bR, bS, T, aq, A, bT, bU, bV int32
	var bW, bX, bY, U, bZ, b0, b1, B, V, W, b2, b3, b4, b5, b6, b7 int32
	var b8, X, b9, ar, ca, cb, Y, cc, as, cd, ce, at, au, cf, cg, ch int32
	var ci, cj, ck, Z, cl, cm, cn, co, cp, av, cq, cr, aw, C, cs, ct int32
	var cu, cv, cw, cx, aa, cy, cz, cA, D, ab, ac, cB, cC, cD, cE, cF int32
	var cG, cH, ad, cI, ax, cJ, cK, ae, cL, ay, cM, cN, az, aA, cO, cP int32
	var cQ, cR, cS, cT, af, cU, cV, cW, cX, cY, aB, cZ, c0, E, F, G int32
	var c1, c2, c3, c4, c5, c6, H, c7, c8, c9 int32
	I = 0
	aC = m.G1
	if aC == 2 {
		goto g
	}
	e = l0
	J = l1
	K = I
	ag = I
h:
	aL = m.G1
	if aL == 2 {
		goto i
	}
	g = I
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	o = J
	f = ag
l:
	aU = m.G1
	ah = 0
	if base.B2i32(aU == ah)|base.B2i32(g == ah) != 0 {
		goto m
	}
	c = K
n:
	bE = m.G1
	if bE == 0 {
		goto o
	}
	y = o
p:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	z = y
r:
	bR = m.G1
	if bR == 0 {
		goto s
	}
	aq = z
t:
	A = aq
u:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	cp = m.G1
	if cp == 0 {
		goto x
	}
	av = A
y:
	cq = m.G1
	if cq == 0 {
		goto z
	}
	C = av
A:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	aB = C
E:
	cZ = m.G1
	if cZ == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	e = aH
	J = aK
	K = aJ
	ag = aI
	goto h
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = G
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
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
	g = aR
	goto j
k:
	aT = m.G0
	n = aT - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = J
	o = n + 12
	f = n
	goto l
m:
	L = 0
	aV = m.G1
	if aV == 2 {
		goto G
	}
	q = e
	h = o
	N = L
	O = L
H:
	a4 = m.G1
	if a4 == 2 {
		goto I
	}
	i = L
J:
	bb = m.G1
	ai = 0
	if base.B2i32(bb == ai)|base.B2i32(i == ai) != 0 {
		goto K
	}
	d = N
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	P = h
	j = O
N:
	bg = m.G1
	if bg == 0 {
		goto O
	}
	r = P
P:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 1) != 0 {
		goto Q
	}
R:
	bl = m.G1
	if bl == 0 {
		goto S
	}
	k = r
T:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
	Q = j
V:
	bp = m.G1
	if Q != 0 {
		goto W
	}
	ak = 1
X:
	if ak == 0 {
		goto c
	}
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 3) != 0 {
		goto Y
	}
Z:
	bs = m.G1
	if bs == 0 {
		goto aa
	}
c:
	bt = m.G1
	if bt == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G1
	if bD == 1 {
		E = o
		F = K
		G = 0
		goto a
	}
	c = al
	goto n
G:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 16
	aZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = a0
	h = a3
	N = a1
	O = a2
	goto H
b:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = v
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	al = 0
	goto d
I:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	i = ba
	goto J
K:
	m.StepsLeft = b - 1
	bc = Fn10050(m, h)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		s = h
		t = N
		u = O
		v = 0
		goto b
	}
	d = bc
	goto L
M:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	P = bf
	j = base.B2i32(d == 0)
	goto N
O:
	if j != 0 {
		k = P
		goto T
	}
	m.StepsLeft = b - 1
	bh = Fn10047(m, d)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bi = Fn8151(m, d)
	a = m.M
	b = m.StepsLeft
	r = bi
	goto P
Q:
	m.StepsLeft = b - 1
	Fn8165(m, 25209409, q, r)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bk = m.G1
	if bk == aj {
		s = r
		t = d
		u = j
		v = aj
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	bn = Fn10062(m, k)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		s = k
		t = d
		u = j
		v = 2
		goto b
	}
	Q = bn
	goto V
W:
	ak = bp
	goto X
Y:
	m.StepsLeft = b - 1
	Fn8165(m, 25209409, q, k)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		s = k
		t = d
		u = Q
		v = 3
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	al = d
	goto d
o:
	if c == 0 {
		goto ac
	}
	bG = base.B2i32(4294967152 <= uint32(c-4048))
	if 4294967152 <= uint32(c-4048) {
		av = bG
		goto y
	}
	am = e + 20
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if bH&1 == 0 {
		goto ad
	}
	x = am
ae:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bJ == 3 {
		goto af
	}
	ao = x
ag:
	ap = 8
	bM = *(*int32)(unsafe.Add(a, uint32(ao+ap)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bN
	y = f + ap
	goto p
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = bF
	goto u
ad:
	bI = *(*int32)(unsafe.Add(a, uint32(am)))
	x = bI
	goto ae
af:
	an = x
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(an+4)))
	R = *(*int32)(unsafe.Add(a, uint32(bK+20)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bL == 3 {
		an = R
		goto ah
	}
	ao = R
	goto ag
q:
	S = 1
	m.StepsLeft = b - 1
	bP = Fn8257(m, y, c, S)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == S {
		E = y
		F = c
		G = S
		goto a
	}
	z = bP
	goto r
s:
	if z != 0 {
		aB = z
		goto E
	}
	if c&1 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	bS = Fn10035(m, c)
	a = m.M
	b = m.StepsLeft
	T = bS
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	aq = T
	goto t
ai:
	T = c<<8 | 14
	goto aj
v:
	bU = m.G1
	if bU == 2 {
		goto ak
	}
	B = 25209322
	V = e
	W = A
al:
	b2 = m.G1
	if b2 == 2 {
		goto am
	}
	X = 0
an:
	b9 = m.G1
	ar = 0
	if base.B2i32(b9 == ar)|base.B2i32(X == ar) != 0 {
		goto ao
	}
	Y = B
ap:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(X == 1) != 0 {
		goto aq
	}
ar:
	ce = m.G1
	if ce == 0 {
		goto as
	}
at:
	co = m.G1
	if co == 1 {
		E = A
		F = c
		G = 2
		goto a
	}
	goto w
ak:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 12
	bY = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	B = bZ
	V = b0
	W = b1
	goto al
e:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = au
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = at
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = W
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	goto at
am:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	X = b8
	goto an
ao:
	m.StepsLeft = b - 1
	ca = Fn9570(m, B)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		at = B
		au = 0
		goto e
	}
	Y = ca
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn8156(m, Y, V, W)
	a = m.M
	b = m.StepsLeft
	as = 1
	cd = m.G1
	if cd == as {
		at = Y
		au = as
		goto e
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if c&1 != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	cr = Fn10035(m, c)
	a = m.M
	b = m.StepsLeft
	aw = cr
av:
	C = aw
	goto A
au:
	aw = c<<8 | 14
	goto av
B:
	ct = m.G1
	if ct == 2 {
		goto aw
	}
	D = 25272406
	ab = e
	ac = C
ax:
	cB = m.G1
	if cB == 2 {
		goto ay
	}
	ad = 0
az:
	cI = m.G1
	ax = 0
	if base.B2i32(cI == ax)|base.B2i32(ad == ax) != 0 {
		goto aA
	}
	ae = D
aB:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ad == 1) != 0 {
		goto aC
	}
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
aF:
	cX = m.G1
	if cX == 1 {
		E = C
		F = c
		G = 3
		goto a
	}
	goto C
aw:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aa)))
	cz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	D = cy
	ab = cz
	ac = cA
	goto ax
f:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aA
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(af))) = az
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ac
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	goto aF
ay:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	ad = cH
	goto az
aA:
	m.StepsLeft = b - 1
	cJ = Fn9570(m, D)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		az = D
		aA = 0
		goto f
	}
	ae = cJ
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn8156(m, ae, ab, ac)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cM = m.G1
	if cM == ay {
		az = ae
		aA = ay
		goto f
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
F:
	c0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.G0 = f + 16
	m.StepsLeft = b
	return c0
}
func Fn8329(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = 27867868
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
	Fn5139(m, C, l)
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
	Fn5140(m, c, S)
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
	bD = *(*int32)(unsafe.Add(a, _consts[58]))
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
	bU = Fn10723(m, H, T, 2)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[59]))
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
	cp = Fn10723(m, K, U, 2)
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
	cF = Fn7484(m, h)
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
	cK = Fn7484(m, d)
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
func Fn8330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ai, aj, ak, al, am, n, an, ao, ap, aq, ar, d, c, P, A int32
	var B, as, at, au, av, aw, ax, ay, e, az, o, aA, f, aB, Q, aC int32
	var R, S, aD, aE, C, aF, s, aG, T, p, U, aH, aI, aJ, V, aK int32
	var W, g, aL, t, aM, X, u, q, aN, v, aO, aP, aQ, D, aR, w int32
	var aS, aT, aU, Y, E, F, x, aV, aW, aX, G, aY, H, Z, aa, ab int32
	var aZ, ac, ad, a0, a1, a2, a3, a4, I, a5, a6, a7, y, J, K, a8 int32
	var a9, ba, bb, bc, bd, be, L, bf, ae, bg, bh, N, bi, af, bj, bk int32
	var ag, ah, bl, bm, bn, bo, bp, bq, O, br, bs, bt, bu, bv, h, i int32
	var j, k, l, bw, bx, by, bz, bA, bB, r, bC, bD, bE int32
	z = 0
	ai = m.G1
	if ai == 2 {
		goto c
	}
	d = l0
	c = l1
	P = l2
	A = z
	B = z
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	e = z
f:
	az = m.G1
	if az != 0 {
		goto g
	}
	o = base.B2i32(3 <= uint32(d))
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	f = A
j:
	aB = m.G1
	if d != 0 {
		goto k
	}
	Q = 1
l:
	if Q != 0 {
		goto m
	}
	s = d
n:
	aG = m.G1
	if aG != 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	p = T
	U = base.B2i32(T&1 == 0)
p:
	aH = m.G1
	if U|aH == 0 {
		goto q
	}
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	W = p
s:
	g = W
t:
	aL = m.G1
	if aL != 0 {
		goto u
	}
	t = base.B2i32(s != 2)
v:
	aM = m.G1
	if aM == 0 {
		goto w
	}
	u = t
	q = c
x:
	aN = m.G1
	if aN == 0 {
		goto y
	}
	v = u
z:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	D = v
B:
	aR = m.G1
	if aR == 0 {
		goto C
	}
	w = D
D:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	Y = f
F:
	E = w
	F = q
	x = Y
G:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	G = E
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
	H = G
	Z = F
	aa = g
	ab = x
K:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
M:
	bv = m.G1
	if bv == 0 {
		goto N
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
	n = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = an
	c = ar
	P = ao
	A = ap
	B = aq
	goto d
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = l
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = B
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	m.StepsLeft = b
	return 0
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	e = ay
	goto f
g:
	o = P
	goto h
i:
	if o != 0 {
		H = d
		Z = c
		aa = o
		ab = A
		goto K
	}
	f = 0
	goto j
k:
	Q = aB
	goto l
m:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(e == R) != 0 {
		goto O
	}
	C = d
P:
	aF = m.G1
	if aF == 0 {
		goto Q
	}
	s = C
	goto n
O:
	S = 0
	m.StepsLeft = b - 1
	aD = Fn8268(m, -1, S)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		h = d
		i = c
		j = o
		k = f
		l = S
		goto a
	}
	C = aD
	goto P
Q:
	m.StepsLeft = b
	return C
o:
	p = o
	U = B
	goto p
q:
	g = p >> 1
	goto t
r:
	m.StepsLeft = b - 1
	aJ = Fn7484(m, p)
	a = m.M
	b = m.StepsLeft
	V = 1
	aK = m.G1
	if aK == V {
		h = s
		i = c
		j = p
		k = f
		l = V
		goto a
	}
	W = aJ
	goto s
u:
	t = s
	goto v
w:
	if t != 0 {
		E = t
		F = c
		x = f
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	u = X
	q = base.B2i32(X&1 == 0)
	goto x
y:
	if q != 0 {
		w = u
		goto D
	}
	v = u >> 1
	goto z
A:
	m.StepsLeft = b - 1
	aP = Fn8268(m, g, v)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		h = v
		i = q
		j = g
		k = f
		l = 2
		goto a
	}
	D = aP
	goto B
C:
	m.StepsLeft = b
	return D
E:
	m.StepsLeft = b - 1
	aT = Fn7484(m, w)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		h = w
		i = q
		j = g
		k = f
		l = 3
		goto a
	}
	Y = aT
	goto F
H:
	m.StepsLeft = b - 1
	aW = Fn8268(m, g, x)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		h = E
		i = F
		j = g
		k = x
		l = 4
		goto a
	}
	G = aW
	goto I
J:
	m.StepsLeft = b
	return G
L:
	ac = 0
	ad = 2
	a0 = m.G1
	if a0 == ad {
		goto R
	}
	y = H
	J = ac
	K = ad
S:
	a8 = m.G1
	if a8 == 2 {
		goto T
	}
	L = ac
U:
	bf = m.G1
	ae = 0
	if base.B2i32(bf == ae)|base.B2i32(L == ae) != 0 {
		goto V
	}
	N = y
W:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(L == 1) != 0 {
		goto X
	}
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
aa:
	bu = m.G1
	if bu == 1 {
		h = H
		i = Z
		j = aa
		k = ab
		l = 5
		goto a
	}
	goto M
R:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	y = a5
	J = a6
	K = a7
	goto S
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ah
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ag
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = K
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	goto aa
T:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	L = be
	goto U
V:
	m.StepsLeft = b - 1
	bg = Fn10881(m, y, J, K)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		ag = y
		ah = 0
		goto b
	}
	N = bg
	goto W
X:
	m.StepsLeft = b - 1
	Fn5273(m, N)
	a = m.M
	b = m.StepsLeft
	af = 1
	bj = m.G1
	if bj == af {
		ag = N
		ah = af
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, X, Y, Z, aa, ab, c, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, e, g, o, p, q, f, r, A, B, C, am, an, ao, ap, aq int32
	var ar, as, s, at, D, t, k, l, au, E, F, u, av, G, aw, ax int32
	var H, h, ay, v, w, az, n, aA, aB, aC, I, aD, J, K, aE, L int32
	var x, N, aF, O, i, P, Q, y, R, z, S, T, U, V, W, aG int32
	var aH, aI, aJ, aK, aL, d, aM, aN, aO int32
	j = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	e = l0
	g = l1
	o = l2
	p = l3
	q = l4
	f = l5
	r = l6
	A = j
	B = j
	C = j
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	s = j
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	t = A
	k = B
	l = C
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	u = t
k:
	av = m.G1
	G = 0
	if base.B2i32(av == G)|base.B2i32(s == G) != 0 {
		goto l
	}
	H = u
m:
	h = H
a:
	ay = m.G1
	if ay == 0 {
		goto n
	}
	v = e
	w = l
o:
	az = m.G1
	if az == 0 {
		goto p
	}
	n = v
q:
	aA = m.G1
	if aA|n != 0 {
		goto r
	}
	K = g >> 1
s:
	aE = m.G1
	if aE != 0 {
		goto t
	}
	L = o
u:
	x = K
	N = L
v:
	aF = m.G1
	if aF == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 40
	ab = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+36))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = ac
	g = al
	o = ad
	p = ae
	q = af
	f = ag
	r = ah
	A = ai
	B = aj
	C = ak
	goto e
b:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = W
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = V
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 40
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
	s = as
	goto g
h:
	D = 0
	t = D
	k = D
	l = base.B2i32(e == 2)
	goto i
j:
	if l != 0 {
		h = t
		goto a
	}
	E = 0
	F = base.B2i32(e&1 == E)
	if F != E {
		u = F
		goto k
	}
	h = e >> 1
	goto a
l:
	m.StepsLeft = b - 1
	aw = Fn7484(m, e)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		T = e
		U = u
		V = l
		W = 0
		goto b
	}
	H = aw
	goto m
n:
	v = -1
	w = base.B2i32(g == 2)
	goto o
p:
	if w != 0 {
		x = v
		N = k
		goto v
	}
	n = base.B2i32(g&1 == 0)
	goto q
r:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(s == 1) != 0 {
		goto x
	}
	J = n
y:
	K = J
	goto s
x:
	m.StepsLeft = b - 1
	aC = Fn7484(m, g)
	a = m.M
	b = m.StepsLeft
	I = 1
	aD = m.G1
	if aD == I {
		T = n
		U = h
		V = w
		W = I
		goto b
	}
	J = aC
	goto y
t:
	L = k
	goto u
w:
	if 0 <= h {
		i = h
		goto c
	}
	O = f + h
	if 0 <= O {
		i = O
		goto c
	}
	m.StepsLeft = b
	return 2
c:
	P = f&(x>>31) + x
	Q = 0
	y = P + base.B2i32(N == Q)&base.B2i32(P != 2147483647)
	if r&-3 == Q {
		goto z
	}
	z = y
A:
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	if i < z {
		goto B
	}
	S = 0
C:
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	m.StepsLeft = b
	return 6
z:
	if f < i {
		goto D
	}
	if y < f {
		goto E
	}
	R = f
F:
	z = R
	goto A
D:
	m.StepsLeft = b
	return 2
E:
	R = y
	goto F
B:
	S = z - i
	goto C
}
func Fn8809(m *base.Module, l0 int32, l1 int32) int32 {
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
	a5 = *(*int32)(unsafe.Add(a, _consts[43]))
	if a5 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn12770(m, l)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = C + 16
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	P = c
	goto e
a:
	ba = *(*int32)(unsafe.Add(a, _consts[60]))
	aa = j<<3 + 36
	ab = 52
	if uint32(ab) < uint32(aa) {
		goto y
	}
	o = ab
z:
	bb = base.B2i32(uint32(o) < 513)
	ac = *(*int32)(unsafe.Add(a, _consts[37]))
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
	Fn12770(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	m.StepsLeft = b - 1
	Fn12770(m, a2)
	a = m.M
	b = m.StepsLeft
	goto H
x:
	Y = *(*int32)(unsafe.Add(a, _consts[56]))
	if Y == 0 {
		goto I
	}
	n = Y
J:
	if n == 0 {
		q = n
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[57]))
	if a7 != 0 {
		q = n
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n+328)))
	m.StepsLeft = b - 1
	Fn5763(m, a8, l)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	a9 = Fn5645(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, a9, l)
	a = m.M
	b = m.StepsLeft
	goto c
I:
	m.StepsLeft = b - 1
	D = Fn11174(m)
	a = m.M
	b = m.StepsLeft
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
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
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
	bB = Fn5662(m, w, t, u, ak, v, N)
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
	Fn5663(m, d)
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
func Fn8898(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, an, ao, ap, aq, ar, k, as, at, au, av, c, l, D, V, aw int32
	var ax, ay, az, aA, aB, aC, g, aD, aE, W, h, aF, X, aG, aH, d int32
	var aI, aJ, f, aK, aL, aM, E, aN, F, n, aO, G, aP, o, aQ, p int32
	var Y, H, Z, aa, q, I, J, aR, K, aS, aT, aU, aV, aW, L, aX int32
	var aY, aZ, i, ab, ac, a0, a1, a2, a3, a4, a5, a6, ad, a7, ae, a8 int32
	var r, s, a9, af, N, ba, bb, e, bc, O, ag, bd, ah, ai, be, bf int32
	var bg, bh, bi, bj, P, bk, bl, bm, aj, ak, bn, al, t, u, j, bo int32
	var am, Q, R, bp, bq, v, br, bs, bt, S, w, T, bu, bv, U, bw int32
	var bx, by, x, y, z, A, bz, bA, bB, bC, bD, bE, B, bF, bG, bH int32
	C = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	c = l0
	l = l1
	D = C
	V = C
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	g = C
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	h = V
j:
	aF = m.G1
	X = 0
	if base.B2i32(aF == X)|base.B2i32(g == X) != 0 {
		goto k
	}
	d = l
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	f = D
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	E = f
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	q = c
	I = d
	J = E
r:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	al = J
t:
	t = q
	u = I
	j = al
b:
	bo = m.G1
	if bo == 0 {
		goto u
	}
	am = t
	Q = u
	R = j
v:
	bp = m.G1
	if bp == 0 {
		goto w
	}
	v = am
x:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	bt = m.G1
	if bt == 0 {
		goto A
	}
	S = v
	w = Q
	T = R
c:
	bu = m.G1
	if bu == 0 {
		goto B
	}
	U = S
C:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	by = m.G1
	if by == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	au = *(*int32)(unsafe.Add(a, uint32(k)+12))
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = as
	l = av
	D = at
	V = au
	goto f
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = A
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(B))) = x
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
	m.StepsLeft = b
	return 0
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto h
i:
	aE = m.G0
	W = aE - 16
	m.G0 = W
	h = W
	goto j
k:
	m.StepsLeft = b - 1
	aG = Fn8803(m, c, l)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		x = c
		y = l
		z = D
		A = 0
		goto a
	}
	d = aG
	goto l
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	f = base.B2i32(aJ == 0)
	goto n
o:
	if f != 0 {
		am = c
		Q = d
		R = f
		goto v
	}
	if d < 0 {
		S = c
		w = d
		T = f
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aL <= d {
		S = c
		w = d
		T = f
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	E = aM & 32
	goto p
q:
	if E == 0 {
		goto G
	}
	G = 2
	aP = *(*int32)(unsafe.Add(a, uint32(c+44)))
	o = *(*int32)(unsafe.Add(a, uint32(aP+d<<(uint(G)%32))))
	aQ = base.B2i32(o < 0)
	if o < 0 {
		t = o
		u = aQ
		j = G
		goto b
	}
	p = o
	Y = G
H:
	H = base.B2i32(1073741823 < uint32(p))
	if H == 0 {
		goto I
	}
	q = p
	I = H
	J = Y
	goto r
G:
	F = 2
	n = *(*int32)(unsafe.Add(a, uint32(d<<(uint(F)%32)+c+36)))
	aO = base.B2i32(0 <= n)
	if 0 <= n {
		p = n
		Y = F
		goto H
	}
	t = n
	u = aO
	j = F
	goto b
I:
	Z = 1
	aa = p << (uint(Z) % 32)
	t = aa
	u = H
	j = aa | Z
	goto b
s:
	K = 0
	aS = m.G1
	if aS == 2 {
		goto J
	}
	i = q
	ab = K
	ac = K
K:
	a0 = m.G1
	if a0 == 2 {
		goto L
	}
	ad = K
M:
	a7 = m.G1
	if a7 == 0 {
		goto N
	}
	r = ab
	s = ac
O:
	a9 = m.G1
	af = 0
	if base.B2i32(a9 == af)|base.B2i32(ad == af) != 0 {
		goto P
	}
	e = r
Q:
	bc = m.G1
	if bc == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = 1
	bn = m.G1
	if bn == ak {
		x = q
		y = I
		z = J
		A = ak
		goto a
	}
	al = aj
	goto t
J:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	aY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	i = aX
	ab = aY
	ac = aZ
	goto K
S:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = s
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 12
	aj = 0
	goto d
L:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ad = a6
	goto M
N:
	ae = i >> 31
	a8 = *(*int32)(unsafe.Add(a, _consts[53]))
	r = a8
	s = ae ^ i - ae
	goto O
P:
	N = 1
	m.StepsLeft = b - 1
	ba = Fn4236(m, r, N, N)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == N {
		goto S
	}
	e = ba
	goto Q
R:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O&16384 != 0 {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = s
	ah = O
	ai = 1
U:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ai
	if i < 0 {
		goto V
	}
W:
	aj = e
	goto d
T:
	ag = O&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	ah = ag
	ai = s
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = ah & -8193
	goto W
u:
	m.G0 = h + 16
	m.StepsLeft = b
	return j
w:
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	v = bq
	goto x
y:
	m.StepsLeft = b - 1
	Fn5099(m, v, 25300731, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		x = v
		y = Q
		z = R
		A = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	bv = *(*int32)(unsafe.Add(a, _consts[61]))
	U = bv
	goto C
D:
	m.StepsLeft = b - 1
	Fn5099(m, U, 25199213, h)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		x = U
		y = w
		z = T
		A = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, N, O, P, Q, R, g, S, T, U, V, W, k, h, l, q int32
	var v, X, Y, Z, aa, ab, ac, ad, w, ae, x, c, r, af, y, ag int32
	var z, s, f, n, o, A, ah, ai, B, C, d, p, D, aj, E, t int32
	var e, ak, F, u, al, G, am, an, H, ao, ap, I, J, aq, ar, K int32
	var L, as, at, au, av, aw, ax, ay, az, aA, i, aB, aC, aD int32
	j = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	k = l0
	h = l2
	l = l3
	q = l5
	v = j
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	w = j
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	c = v
	r = j
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	f = l1
	n = h
	o = r
	A = j
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	d = l
	p = l4
	D = o
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	t = k
	e = n
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	u = t
q:
	al = m.G1
	G = 0
	if base.B2i32(al == G)|base.B2i32(w == G) != 0 {
		goto r
	}
	H = u
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	I = d
u:
	J = I
v:
	aq = m.G1
	if aq == 0 {
		goto w
	}
	K = e
x:
	L = K
y:
	as = m.G1
	if as == 0 {
		goto z
	}
a:
	at = m.G1
	if at == 0 {
		goto A
	}
b:
	au = m.G1
	if au == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	k = S
	h = T
	l = U
	q = V
	v = W
	goto e
C:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 20
	m.StepsLeft = b
	return 0
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	w = ad
	goto g
h:
	m.StepsLeft = b - 1
	x = Fn12768(m, 24)
	a = m.M
	b = m.StepsLeft
	c = x
	r = base.B2i32(x == 0)
	goto i
j:
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	y = l1 - k
	*(*int32)(unsafe.Add(a, uint32(c+4))) = y
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ag
	z = h << 2
	m.StepsLeft = b - 1
	s = Fn12768(m, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+20))) = s
	f = y
	n = s
	o = z
	A = base.B2i32(s == 0)
	goto k
l:
	if A != 0 {
		goto a
	}
	if o != 0 {
		goto D
	}
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l4+60)))
	B = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	m.StepsLeft = b - 1
	C = Fn12768(m, B+f)
	a = m.M
	b = m.StepsLeft
	d = C
	p = B
	D = base.B2i32(C == 0)
	goto m
D:
	base.MemoryCopy(m, n, l, o)
	goto E
n:
	if D != 0 {
		L = n
		goto y
	}
	if f != 0 {
		goto F
	}
G:
	if p <= 0 {
		goto c
	}
	if p == 0 {
		goto c
	}
	base.MemoryFill(m, f+d, int32(0), p)
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	E = Fn12768(m, 8)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(E == 0)
	e = E
	goto o
F:
	base.MemoryCopy(m, d, k, f)
	goto G
p:
	if t != 0 {
		J = d
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	F = e + 4
	*(*int32)(unsafe.Add(a, uint32(F))) = f + d
	u = F
	goto q
r:
	m.StepsLeft = b - 1
	am = Fn9467(m, q, e, c)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto C
	}
	H = am
	goto s
t:
	if H != 0 {
		m.StepsLeft = b - 1
		Fn12771(m, e)
		a = m.M
		b = m.StepsLeft
		ap = *(*int32)(unsafe.Add(a, uint32(c)))
		I = ap
		goto u
	}
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn12771(m, J)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(c+20)))
	K = ar
	goto x
z:
	m.StepsLeft = b - 1
	Fn12771(m, L)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	m.StepsLeft = b - 1
	Fn12771(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
B:
	m.StepsLeft = b
	return -1
}
func Fn9222(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aE, aF, aG, aH, aI, k, aJ, aK, aL, aM, aN, c, af, l, ag int32
	var n, aO, aP, aQ, aR, aS, aT, aU, o, aV, aW, ah, f, p, aX, aY int32
	var ai, aj, x, R, g, aZ, y, S, T, a0, ak, a1, a2, al, a3, am int32
	var a4, U, a5, e, z, h, a6, a7, A, a8, B, a9, ba, bb, bc, bd int32
	var V, be, bf, bg, d, q, an, bh, bi, bj, bk, bl, bm, bn, C, bo int32
	var i, bp, bq, ao, ap, r, s, aq, br, W, ar, bs, as, bt, bu, bv int32
	var at, bw, D, bx, au, av, t, u, by, aw, bz, bA, ax, ay, az, bB int32
	var bC, X, bD, bE, bF, Y, Z, aa, ab, bG, bH, bI, bJ, bK, bL, ac int32
	var bM, bN, bO, aA, aB, bP, E, bQ, bR, bS, F, G, bT, aC, bU, bV int32
	var aD, ad, ae, H, bW, v, I, J, K, bX, bY, bZ, L, N, O, P int32
	var Q, b0, b1, b2, b3, b4, b5, w, b6, b7, b8 int32
	j = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	c = l0
	af = j
	l = j
	ag = j
	n = j
h:
	aO = m.G1
	if aO == 2 {
		goto i
	}
	o = j
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	f = af
	p = ag
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	x = f
	R = l
	g = n
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	T = R
p:
	a0 = m.G1
	ak = 0
	if base.B2i32(a0 == ak)|base.B2i32(o == ak) != 0 {
		goto q
	}
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	al = T
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	e = c
	z = x
	h = al
v:
	a6 = m.G1
	if a6 == 0 {
		goto w
	}
	A = z
x:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
	E = A
z:
	bQ = m.G1
	if bQ == 0 {
		goto A
	}
	F = e
	G = E
B:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 2) != 0 {
		goto C
	}
	aD = h
D:
	ad = F
	ae = G
	H = aD
e:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	v = ad
	I = ae
	J = H
	K = g
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(o == 3) != 0 {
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
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aJ
	af = aN
	l = aK
	ag = aL
	n = aM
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
	w = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = P
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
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
	o = aU
	goto j
k:
	aW = m.G0
	ah = aW - 16
	m.G0 = ah
	f = base.B2i32(c == 0)
	p = ah
	goto l
m:
	if f != 0 {
		v = c
		I = f
		J = l
		K = n
		goto b
	}
	if c&3 != 0 {
		v = c
		I = f
		J = l
		K = n
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		v = c
		I = f
		J = l
		K = n
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aj = ai & -2
	x = aj
	R = aj
	g = ai
	goto n
o:
	y = R
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 27874092 {
		al = y
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if S != 0 {
		y = S
		goto I
	}
	T = S
	goto p
q:
	m.StepsLeft = b - 1
	Fn5139(m, x, 27874092)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		L = c
		N = x
		O = T
		P = g
		Q = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	am = c + 20
	if g&1 == 0 {
		goto J
	}
	U = am
K:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(U+8))))
	e = U
	z = base.B2i32(a5 != 1)
	h = 2
	goto v
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(am)))
	U = a4
	goto K
w:
	if z != 0 {
		ad = e
		ae = z
		H = h
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	A = a7
	goto x
y:
	B = 0
	a9 = m.G1
	if a9 == 2 {
		goto L
	}
	d = A
	q = B
	an = B
M:
	bh = m.G1
	if bh == 2 {
		goto N
	}
	C = B
O:
	bo = m.G1
	if bo != 0 {
		goto P
	}
	i = base.B2i32(d == 0)
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	r = q
	s = i
	aq = B
S:
	br = m.G1
	if br == 0 {
		goto T
	}
U:
	bs = m.G1
	as = 0
	if base.B2i32(bs == as)|base.B2i32(C == as) != 0 {
		goto V
	}
W:
	bu = m.G1
	if bu == 0 {
		goto X
	}
Y:
	bv = m.G1
	if bv == 0 {
		goto Z
	}
	t = r
	u = s
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(C == 1) != 0 {
		goto aa
	}
ab:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	ax = d
	ay = t
	az = u
ad:
	bB = m.G1
	if bB == 0 {
		goto ae
	}
	X = ax
af:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(C == 2) != 0 {
		goto ag
	}
ah:
	bF = m.G1
	if bF == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = 1
	bP = m.G1
	if bP == aB {
		L = e
		N = A
		O = h
		P = g
		Q = aB
		goto a
	}
	E = aA
	goto z
L:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	bf = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d = be
	q = bg
	an = bf
	goto M
d:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ab
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = Z
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
	aA = 0
	goto f
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	C = bn
	goto O
P:
	i = an
	goto Q
R:
	if i != 0 {
		t = q
		u = i
		goto c
	}
	if d&3 != 0 {
		t = q
		u = i
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq&31 != 12 {
		t = q
		u = i
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ap = ao & -2
	r = ao
	s = ap
	aq = ap
	goto S
T:
	W = aq
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 27758980 {
		goto Y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if ar != 0 {
		W = ar
		goto aj
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn5139(m, s, 27758980)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		Y = d
		Z = r
		aa = s
		ab = 0
		goto d
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	at = d + 20
	if r&1 == 0 {
		goto ak
	}
	D = at
al:
	if D == 0 {
		ax = D
		ay = r
		az = s
		goto ad
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[38]))))
	au = 3
	if bx&au != au {
		goto am
	}
	av = 0
an:
	aA = av
	goto f
ak:
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	D = bw
	goto al
am:
	av = 6
	goto an
aa:
	m.StepsLeft = b - 1
	Fn5140(m, d, 25220606)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bz = m.G1
	if bz == aw {
		Y = d
		Z = t
		aa = u
		ab = aw
		goto d
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bC = *(*int32)(unsafe.Add(a, _consts[39]))
	X = bC
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5099(m, X, 25220515, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		Y = X
		Z = ay
		aa = az
		ab = 2
		goto d
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if E&-3 == 0 {
		ad = e
		ae = E
		H = h
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	F = p + 12
	G = bS
	goto B
C:
	aC = 1
	m.StepsLeft = b - 1
	bU = Fn4903(m, G, aC, F)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == aC {
		L = F
		N = G
		O = h
		P = g
		Q = 2
		goto a
	}
	aD = bU
	goto D
E:
	m.G0 = p + 16
	m.StepsLeft = b
	return H
F:
	m.StepsLeft = b - 1
	Fn5140(m, v, 25185666)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		L = v
		N = I
		O = J
		P = K
		Q = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9341(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, an, ao, ap, aq, ar, j, as, at, au, av, aw, ax, u, k, v int32
	var w, R, D, ay, az, aA, aB, aC, aD, aE, e, aF, aG, x, aH, S int32
	var aI, aJ, c, aK, E, aL, aM, aN, aO, aP, p, aQ, aR, aS, aT, aU int32
	var F, y, G, T, U, aV, aW, aX, aY, aZ, a0, a1, V, a2, a3, H int32
	var I, z, a4, W, a5, a6, X, a7, a8, Y, a9, ba, bb, bc, bd, be int32
	var q, bf, bg, bh, Z, aa, bi, A, bj, r, bk, bl, B, bm, J, bn int32
	var bo, bp, bq, br, s, bs, bt, bu, bv, bw, K, L, C, ab, ac, bx int32
	var by, bz, bA, bB, bC, bD, ad, bE, bF, N, ae, bG, bH, bI, O, P int32
	var bJ, af, bK, bL, ag, bM, bN, bO, bP, bQ, bR, bS, t, bT, bU, bV int32
	var ah, bW, d, bX, ai, bY, bZ, aj, l, b0, b1, b2, b3, b4, b5, ak int32
	var al, b6, b7, b8, b9, ca, cb, Q, am, cc, cd, ce, cf, f, g, h int32
	var i, cg, ch, ci, cj, ck, cl, n, cm, cn, co int32
	_, _, _, _ = b1, b7, ca, cd
	o = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	u = l0
	k = l1
	v = o
	w = o
	R = o
	D = o
e:
	ay = m.G1
	if ay == 2 {
		goto f
	}
	e = o
g:
	aF = m.G1
	if aF == 0 {
		goto h
	}
	x = R
i:
	aH = m.G1
	S = 0
	if base.B2i32(aH == S)|base.B2i32(e == S) != 0 {
		goto j
	}
	c = D
k:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
	A = v
m:
	bj = m.G1
	if bj != 0 {
		goto n
	}
	r = base.B2i32(A != 10)
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	B = A
q:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	d = B
s:
	bX = m.G1
	if bX == 0 {
		goto t
	}
	l = r
u:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 3) != 0 {
		goto v
	}
w:
	b3 = m.G1
	b4 = m.G1
	if b4 != 0 {
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	ak = base.B2i32(b5&-3 == 0)
y:
	if ak != 0 {
		goto z
	}
	al = 1
A:
	if al != 0 {
		goto B
	}
C:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 5) != 0 {
		goto D
	}
E:
	Q = d
	am = l
F:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(e == 6) != 0 {
		goto G
	}
H:
	cf = m.G1
	if cf == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 24
	ar = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u = as
	k = ax
	v = at
	w = au
	R = av
	D = aw
	goto e
a:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = i
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = h
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 24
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
	e = aE
	goto g
h:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	x = aG
	goto i
j:
	m.StepsLeft = b - 1
	aI = Fn11114(m, u)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		f = v
		g = w
		h = D
		i = 0
		goto a
	}
	c = aI
	goto k
l:
	E = 0
	aL = m.G1
	if aL == 2 {
		goto J
	}
	F = x
	y = c
	G = 10
	T = E
	U = E
K:
	aV = m.G1
	if aV == 2 {
		goto L
	}
	V = E
M:
	a2 = m.G1
	if a2 == 0 {
		goto N
	}
	I = T
	z = U
O:
	a4 = m.G1
	W = 0
	if base.B2i32(a4 == W)|base.B2i32(V == W) != 0 {
		goto P
	}
	X = y
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aa = 1
	bi = m.G1
	if bi == aa {
		f = v
		g = w
		h = c
		i = aa
		goto a
	}
	A = Z
	goto m
J:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	F = aQ
	y = aR
	G = aS
	T = aU
	U = aT
	goto K
S:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = I
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	Z = 0
	goto b
L:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	V = a1
	goto M
N:
	a3 = m.G0
	H = a3 - 16
	m.G0 = H
	I = H + 12
	z = H
	goto O
P:
	m.StepsLeft = b - 1
	a5 = Fn6050(m, F, y, I)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto S
	}
	X = a5
	goto Q
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.G0 = z + 16
	if X != 0 {
		goto T
	}
	Y = G
U:
	Z = Y
	goto b
T:
	Y = a8
	goto U
n:
	r = w
	goto o
p:
	if r != 0 {
		Q = A
		am = r
		goto F
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k+4)))
	B = bl
	goto q
r:
	J = 0
	bn = m.G1
	if bn == 2 {
		goto V
	}
	K = B
	L = 24
	C = 27874220
	ab = J
	ac = J
W:
	bx = m.G1
	if bx == 2 {
		goto X
	}
	ad = J
Y:
	bE = m.G1
	if bE == 0 {
		goto Z
	}
	O = ab
	P = ac
aa:
	bJ = m.G1
	af = 0
	if base.B2i32(bJ == af)|base.B2i32(ad == af) != 0 {
		goto ab
	}
	ag = C
ac:
	bM = m.G1
	if bM == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		f = B
		g = r
		h = c
		i = 2
		goto a
	}
	d = ah
	goto s
V:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 20
	br = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	K = bs
	L = bt
	C = bu
	ab = bw
	ac = bv
	goto W
ae:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(t))) = K
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = O
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	ah = 0
	goto c
X:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ad = bD
	goto Y
Z:
	bF = m.G0
	N = bF - 16
	m.G0 = N
	m.StepsLeft = b - 1
	ae = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	bG = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+12)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+328)))
	O = bI
	P = N
	goto aa
ab:
	m.StepsLeft = b - 1
	bK = Fn5676(m, O, K, L, C)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto ae
	}
	ag = bK
	goto ac
ad:
	m.G0 = P + 16
	ah = ag
	goto c
t:
	ai = d + 20
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if bY&1 != 0 {
		goto af
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bZ
ag:
	l = aj
	goto u
af:
	aj = ai
	goto ag
v:
	m.StepsLeft = b - 1
	b1 = Fn9503(m, l, 27874292, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		f = d
		g = l
		h = c
		i = 3
		goto a
	}
	goto w
x:
	ak = k
	goto y
z:
	al = b3
	goto A
B:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 4) != 0 {
		goto ah
	}
ai:
	goto C
ah:
	m.StepsLeft = b - 1
	b7 = Fn9300(m, d)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		f = d
		g = l
		h = c
		i = 4
		goto a
	}
	goto ai
D:
	m.StepsLeft = b - 1
	ca = Fn6067(m, x, c, d)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		f = d
		g = l
		h = c
		i = 5
		goto a
	}
	goto E
G:
	m.StepsLeft = b - 1
	cd = Fn9297(m, Q, u)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		f = Q
		g = am
		h = c
		i = 6
		goto a
	}
	goto H
I:
	m.StepsLeft = b
	return 0
}
func Fn9382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var h, H, I, J, K, L, d, N, O, P, Q, R, S, T, c, i int32
	var l, t, u, v, w, U, V, W, X, Y, Z, aa, x, ab, ac, y int32
	var n, z, ad, o, b, p, g, ae, af, A, q, r, s, ag, B, ah int32
	var ai, j, aj, C, ak, D, al, E, am, F, G, k, an, ao, ap, aq int32
	var ar, as, at, e, au, av, aw int32
	h = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	i = l1
	l = l2
	t = h
	u = h
	v = h
	w = h
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	x = h
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	b = t
	p = v
	g = w
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	q = i
	r = u
	s = p
j:
	ag = m.G1
	B = 0
	if base.B2i32(ag == B)|base.B2i32(x == B) != 0 {
		goto k
	}
	j = c
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
	G = b
n:
	k = G
b:
	an = m.G1
	if an == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	c = N
	i = O
	l = P
	t = Q
	u = T
	v = R
	w = S
	goto d
p:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 28
	m.StepsLeft = f
	return 0
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = aa
	goto f
g:
	ac = m.G0
	y = ac - 16
	m.G0 = y
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n&31 != 26 {
		goto a
	}
	if n&127002 == 53274 {
		goto a
	}
	if n&131072 != 0 {
		goto q
	}
	z = 1610612736
r:
	o = z
s:
	b = o
	p = o & 67108864
	g = y
	goto h
a:
	ad = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = ad
	goto s
q:
	z = 1879048193
	goto r
i:
	if p != 0 {
		k = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	af = *(*int32)(unsafe.Add(a, _consts[62]))
	if 174 < uint32(i) {
		goto t
	}
	A = i
u:
	q = A
	r = g + 12
	s = af + b&524287*20
	goto j
t:
	A = int32(uint32(i) >> 4)
	goto u
k:
	m.StepsLeft = f - 1
	ah = Fn9383(m, c, s, q, r)
	a = m.M
	f = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto p
	}
	j = ah
	goto l
m:
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if C == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, _consts[62]))
	al = base.I32_div_s(C-D, int32(20))
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if j == 0 {
		goto w
	}
	E = D
x:
	am = base.I32_div_s(j-E, int32(20))
	k = am | b&2079850496
	goto b
w:
	if b&268435456 != 0 {
		goto y
	}
	F = 67108864
z:
	G = b&1677197312 | F
	goto n
v:
	if j == 0 {
		k = b
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[62]))
	E = ak
	goto x
y:
	F = 335544321
	goto z
o:
	m.G0 = g + 16
	m.StepsLeft = f
	return k
}
func Fn9448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	at = int32(*(*uint16)(unsafe.Add(a, uint32(D)+uint32(_consts[64]))))
	*(*uint16)(unsafe.Add(a, uint32(b+1))) = uint16(at)
	E = int32(12) << (uint(j) % 32)
	au = base.B2i32(uint32(d) < 16)
	if uint32(d) < 16 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[65])))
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
	ax = Fn5838(m, k)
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
	aA = *(*int32)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[65])))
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
	aD = *(*int32)(unsafe.Add(a, _consts[63]))
	v = aD
	goto p
q:
	m.StepsLeft = c - 1
	Fn5099(m, v, 25253016, 0)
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
func Fn9575(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aj, ak, al, am, an, h, ao, ap, aq, ar, c, G, H, I, as int32
	var at, au, av, aw, ax, ay, i, az, J, K, L, j, d, N, aA, O int32
	var k, e, aB, f, aC, P, aD, aE, aF, aG, aH, aI, aJ, l, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, Q, aS, aT, R, aU, aV, aW, aX, aY, aZ int32
	var S, a0, a1, a2, a3, a4, T, a5, n, a6, U, a7, a8, a9, V, W int32
	var X, o, v, ba, p, bb, Y, Z, q, r, bc, aa, bd, be, ab, bf int32
	var ac, s, bg, ad, ae, af, bh, bi, w, bj, bk, bl, ag, t, x, y int32
	var bm, bn, bo, z, bp, bq, A, br, ah, bs, ai, B, bt, C, D, E int32
	var F, bu, bv, bw, bx, by, bz, u, bA, bB, bC int32
	g = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	c = l0
	G = g
	H = g
	I = g
f:
	as = m.G1
	if as == 2 {
		goto g
	}
	i = g
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	j = G
	d = H
	N = I
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	k = j
	e = N
l:
	aB = m.G1
	if aB == 0 {
		goto m
	}
	f = k
n:
	aC = m.G1
	P = 0
	if base.B2i32(aC == P)|base.B2i32(i == P) != 0 {
		goto o
	}
	n = d
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	V = n
	W = e
r:
	X = f
	o = V
	v = W
s:
	ba = m.G1
	if ba != 0 {
		goto t
	}
	p = o & 3145728
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	q = p
	r = o
w:
	bc = m.G1
	if q != 0 {
		goto x
	}
	aa = 1
y:
	if aa != 0 {
		goto z
	}
	s = r
A:
	bg = m.G1
	if bg == 0 {
		goto B
	}
	t = q
	x = s
	y = v
C:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
	z = t
E:
	bp = m.G1
	if bp == 0 {
		goto F
	}
G:
	A = z
H:
	br = m.G1
	if br == 0 {
		goto I
	}
	ah = A
J:
	bs = m.G1
	if bs != 0 {
		goto K
	}
	ai = 0
L:
	B = ai
b:
	bt = m.G1
	if bt == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = ao
	G = ar
	H = aq
	I = ap
	goto f
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = F
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = E
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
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
	i = ay
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = J & 3145728
	L = base.B2i32(K != 1048576)
	if L != 0 {
		j = K
		d = J
		N = L
		goto j
	}
	m.StepsLeft = b
	return 1
k:
	if j != 0 {
		ah = j
		goto J
	}
	O = int32(uint32(d)>>22) & 127
	k = base.B2i32(uint32(O) < 3)
	e = O
	goto l
m:
	if k != 0 {
		X = k
		o = d
		v = e
		goto s
	}
	f = 0
	goto n
o:
	aD = m.G1
	if aD == 2 {
		goto N
	}
	l = e
O:
	aK = m.G1
	aL = m.G1
	if aL == 2 {
		goto P
	}
	Q = 0
Q:
	if base.B2i32(aK == 0)|base.B2i32(Q == 0) != 0 {
		goto R
	}
	R = l
S:
	aU = m.G1
	if aU == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G1
	if a5 == 1 {
		C = f
		D = d
		E = e
		F = 0
		goto a
	}
	n = T
	goto p
N:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	l = aJ
	goto O
U:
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
	*(*int32)(unsafe.Add(a, uint32(a1))) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + S
	T = 0
	goto c
P:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Q = aR
	goto Q
R:
	m.StepsLeft = b - 1
	aS = Fn4648(m, l)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto U
	}
	R = aS
	goto S
T:
	T = R
	goto c
q:
	U = *(*int32)(unsafe.Add(a, uint32(n+12)))
	a7 = base.B2i32(U != 1)
	if U != 1 {
		B = f
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+71))))
	if a8&1 != 0 {
		B = f
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	V = a9
	W = a7
	goto r
t:
	p = X
	goto u
v:
	if p != 0 {
		A = p
		goto H
	}
	Y = 127
	Z = int32(uint32(o)>>22) & Y
	q = base.B2i32(Z != Y)
	r = Z
	goto w
x:
	aa = bc
	goto y
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 1) != 0 {
		goto V
	}
	ac = r
W:
	s = ac
	goto A
V:
	m.StepsLeft = b - 1
	be = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bf = m.G1
	if bf == ab {
		C = q
		D = r
		E = v
		F = ab
		goto a
	}
	ac = be
	goto W
B:
	ad = c + 16
	ae = 0
	if s < ae {
		w = ae
		goto d
	}
	af = s & 16777215
	bh = *(*int32)(unsafe.Add(a, _consts[66]))
	if bh <= af {
		w = 0
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(af<<4)+uint32(_consts[67])))
	w = bi
d:
	bj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bk&32 != 0 {
		goto X
	}
	ag = ad
Y:
	t = ag
	x = w
	y = bj
	goto C
X:
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	ag = bl
	goto Y
D:
	m.StepsLeft = b - 1
	bn = Fn9573(m, t, y, x)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		C = t
		D = x
		E = y
		F = 2
		goto a
	}
	z = bn
	goto E
F:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z | bq&-3145729
	goto G
I:
	m.StepsLeft = b
	return base.B2i32(A == 1048576)
K:
	ai = ah
	goto L
M:
	m.StepsLeft = b
	return B
}
func Fn9684(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, O, P, Q, R, S, k, T, U, V, l, c, n, W, X, Y int32
	var Z, aa, ab, ac, o, ad, ae, f, af, v, w, ag, ah, g, ai, aj int32
	var h, ak, i, al, x, j, am, p, d, y, z, A, B, q, C, D int32
	var E, r, F, G, an, e, H, s, ao, ap, I, aq, J, ar, K, L int32
	var N, as, at, au, av, aw, ax, t, ay, az, aA int32
	u = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	l = l0
	c = l1
	n = u
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	o = u
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	f = l
i:
	af = m.G1
	v = 0
	if base.B2i32(af == v)|base.B2i32(o == v) != 0 {
		goto j
	}
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	g = f
m:
	ai = m.G1
	if ai == 0 {
		goto n
	}
	s = n
o:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	J = g
q:
	ar = m.G1
	if ar == 0 {
		goto r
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
	k = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = T
	c = U
	n = V
	goto e
c:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = N
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(t))) = K
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = L
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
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
	o = ac
	goto g
h:
	if c != 0 {
		g = l
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	f = ae
	goto i
j:
	w = 0
	m.StepsLeft = b - 1
	Fn5099(m, f, 25235615, w)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		K = f
		L = n
		N = w
		goto c
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if c&3 == 0 {
		d = c
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aj == 0 {
		goto s
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ak == 0 {
		e = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if al == 0 {
		e = i
		goto b
	}
	x = 3
	j = c + x
	if j&x == 0 {
		d = j
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if am == 0 {
		e = j
		goto b
	}
	p = c + 4
	if p&3 != 0 {
		e = p
		goto b
	}
	d = p
a:
	y = d - 5
	z = d - 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 4
	B = y + A
	q = z + A
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = q
		goto t
	}
	E = B
	r = q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 1
	G = E + F
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if an != 0 {
		E = G
		r = r + F
		goto u
	}
	e = G
b:
	H = e - c
v:
	s = H
	goto o
s:
	H = 0
	goto v
p:
	m.StepsLeft = b - 1
	ap = Fn9599(m, g, c, s)
	a = m.M
	b = m.StepsLeft
	I = 1
	aq = m.G1
	if aq == I {
		K = g
		L = s
		N = I
		goto c
	}
	J = ap
	goto q
r:
	m.StepsLeft = b
	return J
}
func Fn9907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, a7, a8, a9, ba, bb, q, bc, bd, be, bf, bg, f, c, r, s int32
	var t, bh, bi, bj, bk, bl, bm, bn, j, bo, bp, bq, aB, aC, br, aD int32
	var aE, bs, bt, d, bu, E, bv, Z, bw, bx, by, aF, u, F, bz, aG int32
	var aa, bA, aH, aI, ab, aJ, G, bB, ac, bC, bD, aK, H, ad, bE, bF int32
	var I, bG, J, bH, bI, bJ, bK, bL, k, bM, bN, bO, bP, bQ, bR, g int32
	var l, ae, aL, aM, af, bS, bT, bU, bV, bW, bX, bY, v, bZ, b0, aN int32
	var b1, K, h, b2, aO, aP, b3, b4, e, b5, w, b6, b7, aQ, b8, b9 int32
	var L, N, ca, aR, cb, cc, cd, ce, O, P, Q, R, S, cf, cg, ch int32
	var ci, cj, ck, n, cl, cm, cn, aS, co, ag, cp, ah, ai, aj, cq, aT int32
	var T, cr, cs, ct, cu, cv, U, cw, cx, cy, cz, ak, aU, aV, aW, cA int32
	var cB, cC, cD, cE, cF, cG, aX, cH, cI, al, x, cJ, i, cK, cL, cM int32
	var cN, cO, cP, aY, cQ, cR, am, cS, aZ, cT, an, cU, V, ao, ap, aq int32
	var cV, a0, a1, cW, cX, cY, cZ, c0, c1, c2, c3, W, c4, c5, c6, c7 int32
	var c8, ar, as, X, at, c9, a2, da, db, dc, dd, de, o, df, dg, dh int32
	var di, dj, dk, Y, au, av, aw, ax, ay, dl, dm, dn, do, dp, dq, dr int32
	var ds, a3, dt, du, a4, dv, dw, dx, dy, dz, dA, dB, p, dC, dD, dE int32
	var a5, dF, a6, az, dG, y, z, A, B, C, dH, dI, dJ, dK, dL, dM int32
	var D, dN, dO, dP int32
	aA = 0
	a7 = m.G1
	if a7 == 2 {
		goto l
	}
	f = l0
	c = l1
	r = l2
	s = l3
	t = l4
m:
	bh = m.G1
	if bh == 2 {
		goto n
	}
	j = aA
o:
	bo = m.G1
	bp = m.G1
	if bp != 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = base.B2i32(bq&31 != 5)
q:
	if aB != 0 {
		goto r
	}
	aC = 1
s:
	if aC != 0 {
		goto t
	}
	ar = f
	as = c
	X = r
	at = s
u:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(j == 4) != 0 {
		goto v
	}
	a6 = X
w:
	az = a6
g:
	dG = m.G1
	if dG == 0 {
		goto x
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
	q = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	bd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	be = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+16))
	f = bc
	c = bd
	r = be
	s = bf
	t = bg
	goto m
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = C
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(D))) = y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = t
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 20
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
	j = bn
	goto o
p:
	aB = aA
	goto q
r:
	aC = bo
	goto s
t:
	br = m.G1
	aD = 0
	if base.B2i32(br == aD)|base.B2i32(j == aD) != 0 {
		goto y
	}
	d = r
z:
	bu = m.G1
	if bu == 0 {
		goto A
	}
	E = s
B:
	bv = m.G1
	if bv == 0 {
		goto C
	}
	Z = E
D:
	bw = m.G1
	if bw == 0 {
		goto E
	}
	G = Z
F:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(j == 1) != 0 {
		goto G
	}
	aK = c
H:
	H = aK
	ad = G
I:
	bE = m.G1
	if bE == 0 {
		goto J
	}
	I = f
K:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 2) != 0 {
		goto L
	}
	ag = I
M:
	cp = m.G1
	if cp == 0 {
		goto N
	}
	ah = ag
	ai = H
	aj = ad
O:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(j == 3) != 0 {
		goto P
	}
Q:
	c8 = m.G1
	if c8 == 0 {
		goto R
	}
	ar = ah
	as = ai
	X = d
	at = aj
	goto u
y:
	aE = 1
	m.StepsLeft = b - 1
	bs = Fn9718(m, c, f, r, aE)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == aE {
		y = f
		z = c
		A = r
		B = s
		C = 0
		goto a
	}
	d = bs
	goto z
A:
	if s == 0 {
		az = d
		goto g
	}
	E = base.B2i32(d < 0)
	goto B
C:
	if E != 0 {
		ah = f
		ai = c
		aj = E
		goto O
	}
	Z = base.B2i32(c == 0)
	goto D
E:
	if Z != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bx&8 != 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = by
S:
	G = aJ
	goto F
d:
	if c == 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	u = c + 4
b:
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if F == 0 {
		goto T
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if bz&8220 != 0 {
		goto U
	}
	aH = F
V:
	aI = aH
W:
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if aI == ab {
		H = c
		ad = ab
		goto I
	}
	aJ = ab
	goto S
h:
	switch c {
	case 0:
		u = 28518452
		goto b
	default:
	case 2:
		goto X
	case 6:
		goto Y
	}
	if c&1 != 0 {
		goto Z
	}
	aF = 28520028
aa:
	u = aF
	goto b
Y:
	u = 28518448
	goto b
X:
	u = 28518444
	goto b
Z:
	aF = 28518380
	goto aa
T:
	aI = 0
	goto W
U:
	aG = F
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if bA&8220 != 0 {
		aG = aa
		goto ab
	}
	aH = aa
	goto V
G:
	ac = 1
	m.StepsLeft = b - 1
	bC = Fn9561(m, G, c, ac)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == ac {
		y = f
		z = c
		A = d
		B = G
		C = ac
		goto a
	}
	aK = bC
	goto H
J:
	bF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	I = bF
	goto K
L:
	J = 0
	bH = m.G1
	if bH == 2 {
		goto ac
	}
	g = H
	l = d
	ae = I
	aL = J
	aM = J
	af = J
ad:
	bS = m.G1
	if bS == 2 {
		goto ae
	}
	v = J
af:
	bZ = m.G1
	if bZ == 0 {
		goto ag
	}
	K = aL
	h = aM
ah:
	b2 = m.G1
	aO = 0
	if base.B2i32(b2 == aO)|base.B2i32(v == aO) != 0 {
		goto ai
	}
	e = K
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	w = af
al:
	b6 = m.G1
	if b6 == 0 {
		goto am
	}
an:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(v == 1) != 0 {
		goto ao
	}
e:
	b9 = m.G1
	if b9 == 0 {
		goto ap
	}
	L = g
	N = l
aq:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(v == 2) != 0 {
		goto ar
	}
as:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(v == 3) != 0 {
		goto at
	}
au:
	ce = m.G1
	if ce == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	co = m.G1
	if co == 1 {
		y = I
		z = H
		A = d
		B = ad
		C = 2
		goto a
	}
	ag = aS
	goto M
ac:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 24
	bL = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = bM
	l = bR
	ae = bN
	aL = bO
	aM = bP
	af = bQ
	goto ad
c:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = S
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = R
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 24
	aS = 0
	goto i
ae:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	v = bY
	goto af
ag:
	b0 = m.G0
	aN = b0 - 16
	m.G0 = aN
	m.StepsLeft = b - 1
	b1 = Fn11201(m)
	a = m.M
	b = m.StepsLeft
	K = b1
	h = aN
	goto ah
ai:
	aP = 1
	m.StepsLeft = b - 1
	b3 = Fn8809(m, K, aP)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == aP {
		O = g
		P = l
		Q = K
		R = af
		S = 0
		goto c
	}
	e = b3
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = g
	w = base.B2i32(g == 0)
	goto al
am:
	if w != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5669(m, e, g)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	b8 = m.G1
	if b8 == aQ {
		O = g
		P = l
		Q = e
		R = w
		S = aQ
		goto c
	}
	goto e
ap:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l + ae
	L = h + 12
	N = h + 8
	goto aq
ar:
	aR = 1
	m.StepsLeft = b - 1
	Fn8799(m, e, aR, L, N)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aR {
		O = L
		P = N
		Q = e
		R = w
		S = 2
		goto c
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn11202(m, e)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		O = L
		P = N
		Q = e
		R = w
		S = 3
		goto c
	}
	goto au
av:
	m.G0 = h + 16
	aS = e
	goto i
N:
	if t == 0 {
		az = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	m.StepsLeft = b
	return d
P:
	aT = 2
	T = 0
	cr = m.G1
	if cr == aT {
		goto aw
	}
	ak = aT
	aU = T
	aV = T
	aW = T
ax:
	cA = m.G1
	if cA == 2 {
		goto ay
	}
	aX = T
az:
	cH = m.G1
	if cH == 0 {
		goto aA
	}
	ao = aU
	ap = aV
	aq = aW
aB:
	cV = m.G1
	a0 = 0
	if base.B2i32(cV == a0)|base.B2i32(aX == a0) != 0 {
		goto aC
	}
aD:
	cX = m.G1
	if cX == 0 {
		goto aE
	}
j:
	c7 = m.G1
	if c7 == 1 {
		y = ah
		z = ai
		A = d
		B = aj
		C = 3
		goto a
	}
	goto Q
aw:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(U)))
	cx = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ak = cw
	aU = cx
	aV = cz
	aW = cy
	goto ax
aF:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ak
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ap
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	goto j
ay:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aX = cG
	goto az
aA:
	cI = m.G0
	al = cI - 16
	m.G0 = al
	x = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = x
	cJ = *(*int32)(unsafe.Add(a, uint32(x+8)))
	i = cJ
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if cK != 0 {
		goto aH
	}
aI:
	cM = *(*int32)(unsafe.Add(a, uint32(i+16)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if cN&2147418113 == 1717960705 {
		goto aJ
	}
	aY = i + 28
	cQ = *(*int32)(unsafe.Add(a, uint32(x)))
	cR = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if uint32(aY) < uint32(cQ+cR<<2) {
		i = aY
		goto aG
	}
	V = 0
f:
	ao = V
	ap = x
	aq = al
	goto aB
aK:
	am = *(*int32)(unsafe.Add(a, uint32(i+16)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cS&2 != 0 {
		V = am
		goto f
	}
	aZ = am
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aZ-4)))
	an = cT & -4
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cU&2 == 0 {
		aZ = an
		goto aL
	}
	V = an
	goto f
aH:
	cL = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if cL != 0 {
		goto aK
	}
	goto aI
aJ:
	cO = *(*int32)(unsafe.Add(a, uint32(i+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+4)))
	V = cP
	goto f
aC:
	a1 = 1
	m.StepsLeft = b - 1
	Fn10956(m, ap, ao, a1, ak)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == a1 {
		goto aF
	}
	goto aD
aE:
	m.G0 = aq + 16
	goto j
R:
	m.StepsLeft = b
	return d
v:
	a2 = 0
	da = m.G1
	if da == 2 {
		goto aM
	}
	Y = ar
	au = as
	av = X
	aw = a2
	ax = at
	ay = t
aN:
	dl = m.G1
	dm = m.G1
	if dm == 2 {
		goto aO
	}
	a3 = a2
aP:
	if base.B2i32(dl == 0)|base.B2i32(a3 == 0) != 0 {
		goto aQ
	}
	a4 = Y
aR:
	dv = m.G1
	if dv == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dF = m.G1
	if dF == 1 {
		y = ar
		z = as
		A = X
		B = at
		C = 4
		goto a
	}
	a6 = a5
	goto w
aM:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 24
	de = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	dg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	di = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(o)+20))
	Y = df
	au = dg
	av = dh
	aw = di
	ax = dj
	ay = dk
	goto aN
aT:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ay
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 24
	a5 = 0
	goto k
aO:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	a3 = ds
	goto aP
aQ:
	m.StepsLeft = b - 1
	dt = Fn8822(m, Y, au, av, aw, ax, ay)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aT
	}
	a4 = dt
	goto aR
aS:
	a5 = a4
	goto k
x:
	m.StepsLeft = b
	return az
}
func Fn9933(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ak, al, am, an, ao, e, ap, aq, ar, as, at, au, av, h, P int32
	var Q, R, S, T, U, aw, ax, ay, az, aA, aB, aC, n, aD, aE, f int32
	var aF, V, aG, aH, aI, W, X, Y, aJ, aK, z, Z, c, o, p, A int32
	var B, C, aL, aa, ab, aM, aN, i, aO, D, aP, q, r, aQ, aR, ac int32
	var aS, aT, aU, E, aV, aW, aX, aY, aZ, F, a0, a1, a2, s, G, ad int32
	var a3, a4, a5, a6, a7, a8, a9, j, ba, bb, ae, bc, af, H, bd, be int32
	var k, bf, ag, ah, bg, bh, ai, bi, t, l, bj, bk, bl, aj, bm, u int32
	var bn, bo, v, bp, bq, br, I, bs, bt, bu, w, x, y, bv, bw, bx int32
	var by, bz, bA, J, bB, bC, bD, bE, bF, bG, bH, K, L, N, O, bI int32
	var bJ, bK, bL, bM, bN, g, bO, bP, bQ int32
	_ = aR
	d = 0
	ak = m.G1
	if ak == 2 {
		goto c
	}
	h = l0
	P = d
	Q = d
	R = d
	S = d
	T = d
	U = d
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	n = d
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	c = P
	o = Q
	p = R
	A = S
	B = T
	C = U
h:
	aL = m.G1
	aa = 0
	if base.B2i32(aL == aa)|base.B2i32(n == aa) != 0 {
		goto i
	}
	i = h
j:
	aO = m.G1
	if aO != 0 {
		goto k
	}
	D = base.B2i32(i == 0)
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	q = D
	r = p
n:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
p:
	aT = m.G1
	if aT == 0 {
		goto q
	}
r:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 2) != 0 {
		goto s
	}
t:
	bF = m.G1
	if bF == 0 {
		goto u
	}
v:
	bG = m.G1
	if bG == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 28
	ao = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+20))
	au = *(*int32)(unsafe.Add(a, uint32(e)+24))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = ap
	P = av
	Q = aq
	R = ar
	S = as
	T = at
	U = au
	goto d
b:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = O
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = C
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 28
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
	n = aC
	goto f
g:
	aE = m.G0
	f = aE - 144
	m.G0 = f
	if h == 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+68)))
	V = aF & 16777215
y:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint8)(unsafe.Add(a, uint32(f)+142)) = uint8(aG)
	aH = int32(*(*uint16)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(f)+140)) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, _consts[70]))
	W = 3
	X = V - W
	if uint32(W) < uint32(X) {
		goto z
	}
	Y = X << 2
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[71])))
	aK = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[72])))
	z = aJ
	Z = aK
A:
	c = f
	o = z
	p = Z + z
	A = f + 136
	B = aI
	C = f + 124
	goto h
x:
	V = 0
	goto y
z:
	z = f + 140
	Z = 2
	goto A
i:
	ab = 0
	m.StepsLeft = b - 1
	aM = Fn8979(m, A, o, p, ab, h, B, C)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		K = h
		L = o
		N = p
		O = ab
		goto b
	}
	i = aM
	goto j
k:
	D = o
	goto l
m:
	if D != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 124
	q = c + 32
	r = c + 16
	goto n
o:
	m.StepsLeft = b - 1
	aR = Fn9027(m, q, i, r)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aS = m.G1
	if aS == ac {
		K = i
		L = q
		N = r
		O = ac
		goto b
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 32
	goto r
s:
	E = 0
	aV = m.G1
	if aV == 2 {
		goto B
	}
	s = 25205516
	G = c
	ad = E
C:
	a3 = m.G1
	if a3 == 2 {
		goto D
	}
	j = E
E:
	ba = m.G1
	if ba == 0 {
		goto F
	}
	af = E
	H = ad
G:
	bd = m.G1
	if bd == 0 {
		goto H
	}
	k = G
I:
	bf = m.G1
	ag = 0
	if base.B2i32(bf == ag)|base.B2i32(j == ag) != 0 {
		goto J
	}
	ai = s
K:
	bi = m.G1
	if bi == 0 {
		goto L
	}
	t = ai
	l = k
M:
	bj = m.G1
	if bj == 0 {
		goto N
	}
O:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 1) != 0 {
		goto P
	}
	u = l
Q:
	bn = m.G1
	if bn == 0 {
		goto R
	}
	v = t
S:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(j == 2) != 0 {
		goto T
	}
	I = v
U:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(j == 3) != 0 {
		goto V
	}
W:
	bu = m.G1
	if bu == 0 {
		goto X
	}
Y:
	bE = m.G1
	if bE == 1 {
		K = i
		L = q
		N = r
		O = 2
		goto b
	}
	goto t
B:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 12
	aZ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	s = a0
	G = a1
	ad = a2
	goto C
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = y
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(J))) = w
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = H
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	goto Y
D:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	j = a9
	goto E
F:
	bb = m.G0
	ae = bb - 16
	m.G0 = ae
	m.StepsLeft = b - 1
	bc = Fn10247(m)
	a = m.M
	b = m.StepsLeft
	af = bc
	H = ae
	goto G
H:
	if af != 0 {
		t = s
		l = G
		goto M
	}
	be = *(*int32)(unsafe.Add(a, _consts[42]))
	k = be
	goto I
J:
	ah = 1
	m.StepsLeft = b - 1
	bg = Fn12712(m, 25399348, 34, ah, k)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == ah {
		w = s
		x = k
		y = 0
		goto a
	}
	ai = bg
	goto K
L:
	m.StepsLeft = b - 1
	Fn11513(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	goto O
P:
	m.StepsLeft = b - 1
	bl = Fn9446(m, t, l)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bm = m.G1
	if bm == aj {
		w = t
		x = l
		y = aj
		goto a
	}
	u = bl
	goto Q
R:
	bo = *(*int32)(unsafe.Add(a, _consts[73]))
	v = bo
	goto S
T:
	m.StepsLeft = b - 1
	bq = Fn5103(m, v, u)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		w = v
		x = u
		y = 2
		goto a
	}
	I = bq
	goto U
V:
	m.StepsLeft = b - 1
	Fn5299(m, I)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		w = I
		x = u
		y = 3
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+136))
	m.G0 = c + 144
	m.StepsLeft = b
	return bH
}
func Fn9962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, a9, ba, bb, bc, bd, q, be, bf, bg, bh, bi, bj, d, g, x int32
	var S, G, ax, bk, bl, bm, bn, bo, bp, bq, e, br, bs, T, U, bt int32
	var ay, bu, bv, r, bw, bx, y, by, bz, bA, bB, bC, bD, bE, bF, H int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, az, aA, bO, bP, aB, bQ, bR, bS int32
	var bT, bU, bV, aC, bW, bX, bY, bZ, b0, aD, aE, b1, f, b2, b3, I int32
	var b4, aF, b5, b6, b7, b8, b9, V, ca, cb, cc, s, aG, W, cd, ce int32
	var cf, cg, ch, ci, cj, J, ck, cl, z, cm, aH, cn, aI, co, cp, X int32
	var cq, t, cr, K, cs, ct, aJ, cu, p, cv, Y, cw, cx, cy, cz, Z int32
	var aa, ab, ac, cA, cB, cC, cD, cE, cF, ad, cG, cH, cI, ae, cJ, af int32
	var cK, cL, cM, c, cN, cO, u, cP, aK, cQ, cR, cS, cT, cU, ag, cV int32
	var cW, cX, A, ah, aL, cY, cZ, c0, c1, c2, c3, c4, aM, c5, c6, ai int32
	var c7, aN, c8, c9, aO, da, db, dc, dd, de, df, dg, aj, dh, di, dj int32
	var aP, dk, B, dl, dm, dn, do, dp, dq, dr, ds, dt, du, aQ, dv, dw int32
	var v, aR, dx, C, aS, L, aT, aU, aV, dy, dz, h, N, dA, dB, aW int32
	var dC, ak, al, dD, am, aX, dE, aY, aZ, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, an, dP, ao, dQ, dR, dS, dT, dU, O, dV, dW, dX, dY int32
	var D, ap, a0, a1, dZ, d0, d1, d2, d3, d4, d5, aq, d6, d7, ar, d8 int32
	var d9, E, P, Q, ea, a2, eb, a3, ec, ed, as, ee, at, ef, a4, au int32
	var av, eg, aw, eh, ei, ej, a5, a6, a7, a8, ek, el, em, en, eo, ep int32
	var R, eq, er, es, et, eu, i, j, k, l, n, o, ev, ew, ex, ey int32
	var ez, eA, w, eB, eC, eD int32
	_ = eh
	F = 0
	a9 = m.G1
	if a9 == 2 {
		goto l
	}
	d = l0
	g = l1
	x = l2
	S = F
	G = F
	ax = F
m:
	bk = m.G1
	if bk == 2 {
		goto n
	}
	e = F
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	U = ax
q:
	bt = m.G1
	ay = 0
	if base.B2i32(bt == ay)|base.B2i32(e == ay) != 0 {
		goto r
	}
	r = x
s:
	bw = m.G1
	if bw == 0 {
		goto t
	}
	y = S
u:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	f = G
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	I = y
y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	af = I
A:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	c = r
C:
	cN = m.G1
	if cN == 0 {
		goto D
	}
	u = af
E:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	B = g
G:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 5) != 0 {
		goto H
	}
I:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 6) != 0 {
		goto J
	}
K:
	dN = m.G1
	if dN == 0 {
		goto L
	}
	an = d
M:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(e == 7) != 0 {
		goto N
	}
O:
	eu = m.G1
	if eu == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 24
	bd = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	bf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = be
	g = bj
	x = bf
	S = bg
	G = bi
	ax = bh
	goto m
a:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = o
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = n
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 24
	m.StepsLeft = b
	return 0
n:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	e = bq
	goto o
p:
	bs = m.G0
	T = bs - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = x
	U = T
	goto q
r:
	m.StepsLeft = b - 1
	bu = Fn9954(m, x)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		i = d
		j = g
		k = x
		l = S
		n = G
		o = 0
		goto a
	}
	r = bu
	goto s
t:
	bx = *(*int32)(unsafe.Add(a, _consts[74]))
	y = bx
	goto u
v:
	bz = m.G1
	if bz == 2 {
		goto Q
	}
	H = y
R:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto S
	}
	az = 0
T:
	if base.B2i32(bG == 0)|base.B2i32(az == 0) != 0 {
		goto U
	}
	aB = H
V:
	bQ = m.G1
	if bQ == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = 1
	b1 = m.G1
	if b1 == aE {
		i = d
		j = g
		k = r
		l = y
		n = G
		o = aE
		goto a
	}
	f = aD
	goto w
Q:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	H = bF
	goto R
X:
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
	*(*int32)(unsafe.Add(a, uint32(bX))) = H
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + aC
	aD = 0
	goto f
S:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	az = bN
	goto T
U:
	aA = 1
	m.StepsLeft = b - 1
	bO = Fn4433(m, H, aA)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == aA {
		goto X
	}
	aB = bO
	goto V
W:
	aD = aB
	goto f
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	I = b3
	goto y
z:
	aF = 0
	b5 = m.G1
	if b5 == 2 {
		goto Y
	}
	s = f
	aG = I
	W = aF
Z:
	cd = m.G1
	if cd == 2 {
		goto aa
	}
	J = aF
ab:
	ck = m.G1
	if ck == 0 {
		goto ac
	}
	z = aG
ad:
	cm = m.G1
	if z != 0 {
		goto ae
	}
	aH = 1
af:
	if aH != 0 {
		goto ag
	}
	t = s
ah:
	cr = m.G1
	if cr != 0 {
		goto ai
	}
	K = t + 4
aj:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(J == 1) != 0 {
		goto ak
	}
	p = z
al:
	cv = m.G1
	if cv == 0 {
		goto am
	}
	Y = K
an:
	cw = m.G1
	if cw == 0 {
		goto ao
	}
ap:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(J == 2) != 0 {
		goto aq
	}
b:
	cz = m.G1
	if cz == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cJ = m.G1
	if cJ == 1 {
		i = d
		j = g
		k = r
		l = I
		n = f
		o = 2
		goto a
	}
	af = ae
	goto A
Y:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	cb = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	s = ca
	aG = cc
	W = cb
	goto Z
d:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ac
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	ae = 0
	goto c
aa:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	J = cj
	goto ab
ac:
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	z = base.B2i32(cl&31 != 2)
	goto ad
ae:
	aH = cm
	goto af
ag:
	cn = m.G1
	aI = 0
	if base.B2i32(cn == aI)|base.B2i32(J == aI) != 0 {
		goto as
	}
	X = s
at:
	cq = m.G1
	if cq == 0 {
		goto au
	}
	t = X
	goto ah
as:
	m.StepsLeft = b - 1
	co = Fn4448(m, s)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		Z = s
		aa = z
		ab = W
		ac = 0
		goto d
	}
	X = co
	goto at
au:
	ae = X
	goto c
ai:
	K = W
	goto aj
ak:
	m.StepsLeft = b - 1
	ct = Fn4450(m, t)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cu = m.G1
	if cu == aJ {
		Z = t
		aa = z
		ab = K
		ac = aJ
		goto d
	}
	p = ct
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	Y = base.B2i32(p == 0)
	goto an
ao:
	if Y != 0 {
		goto b
	}
	if p&3 != 0 {
		goto b
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5669(m, t, p)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		Z = t
		aa = p
		ab = Y
		ac = 2
		goto d
	}
	goto b
ar:
	ae = p
	goto c
B:
	m.StepsLeft = b - 1
	cL = Fn9959(m, f, r)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = d
		j = g
		k = r
		l = af
		n = f
		o = 3
		goto a
	}
	c = cL
	goto C
D:
	cO = *(*int32)(unsafe.Add(a, _consts[75]))
	u = cO
	goto E
F:
	aK = 0
	cQ = m.G1
	if cQ == 2 {
		goto av
	}
	A = g
	ah = u
	aL = aK
aw:
	cY = m.G1
	if cY == 2 {
		goto ax
	}
	aM = aK
ay:
	c5 = m.G1
	if c5 == 0 {
		goto az
	}
	ai = aL
aA:
	c7 = m.G1
	aN = 0
	if base.B2i32(c7 == aN)|base.B2i32(aM == aN) != 0 {
		goto aB
	}
	aO = A
aC:
	da = m.G1
	if da == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dk = m.G1
	if dk == 1 {
		i = d
		j = g
		k = c
		l = u
		n = f
		o = 4
		goto a
	}
	B = aP
	goto G
av:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(ag)))
	cW = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	A = cV
	ah = cW
	aL = cX
	goto aw
aE:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = A
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	aP = 0
	goto g
ax:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aM = c4
	goto ay
az:
	m.StepsLeft = b - 1
	c6 = Fn12754(m, A)
	a = m.M
	b = m.StepsLeft
	ai = c6
	goto aA
aB:
	m.StepsLeft = b - 1
	c8 = Fn9745(m, A, ai, ah)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aE
	}
	aO = c8
	goto aC
aD:
	aP = aO
	goto g
H:
	m.StepsLeft = b - 1
	Fn9956(m, d, B, c)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = d
		j = B
		k = c
		l = u
		n = f
		o = 5
		goto a
	}
	goto I
J:
	do = m.G1
	if do == 2 {
		goto aF
	}
	aQ = 0
aG:
	dv = m.G1
	if dv == 0 {
		goto aH
	}
aI:
	dE = m.G1
	aY = 0
	if base.B2i32(dE == aY)|base.B2i32(aQ == aY) != 0 {
		goto aJ
	}
aK:
	dG = m.G1
	if dG == 0 {
		goto aL
	}
h:
	dM = m.G1
	if dM == 1 {
		i = d
		j = B
		k = c
		l = u
		n = f
		o = 6
		goto a
	}
	goto K
aM:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = aZ
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	goto h
aF:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	aQ = du
	goto aG
aH:
	dw = m.G0
	v = dw - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR&30 != 2 {
		goto i
	}
	if aR&4096 != 0 {
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	C = dx
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = C | 4096
	if aS == C {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == L {
		goto aO
	}
	aT = L
aP:
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if C != L {
		C = L
		goto aN
	}
i:
	aU = *(*int32)(unsafe.Add(a, _consts[56]))
	if aU == 0 {
		goto aQ
	}
	h = aU
aR:
	N = *(*int32)(unsafe.Add(a, uint32(h+132)))
	dA = *(*int32)(unsafe.Add(a, uint32(h+136)))
	if N != dA {
		goto aS
	}
	aW = h + 128
	dC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if N != 0 {
		goto aT
	}
	ak = 64
aU:
	m.StepsLeft = b - 1
	al = Fn12773(m, dC, ak<<2)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h+136))) = ak
	*(*int32)(unsafe.Add(a, uint32(aW))) = al
	dD = *(*int32)(unsafe.Add(a, uint32(h+132)))
	am = dD
	aX = al
aV:
	*(*int32)(unsafe.Add(a, uint32(h+132))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(aX+am<<2))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = v + 8
e:
	m.G0 = v + 16
	goto h
aO:
	aT = aS
	goto aP
aQ:
	aV = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aV
	dy = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+12)))
	h = dz
	goto aR
aS:
	dB = *(*int32)(unsafe.Add(a, uint32(h+128)))
	am = N
	aX = dB
	goto aV
aT:
	ak = N << 1
	goto aU
aJ:
	aZ = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25167500, aZ)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aM
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dO = *(*int32)(unsafe.Add(a, _consts[74]))
	an = dO
	goto M
N:
	ao = 0
	dQ = m.G1
	if dQ == 2 {
		goto aW
	}
	D = an
	ap = c
	a0 = ao
	a1 = ao
aX:
	dZ = m.G1
	if dZ == 2 {
		goto aY
	}
	aq = ao
aZ:
	d6 = m.G1
	if d6 == 0 {
		goto a0
	}
	E = ap
	P = a0
	Q = a1
a1:
	ea = m.G1
	if E != 0 {
		goto a2
	}
	a2 = 1
a3:
	if a2 != 0 {
		goto a4
	}
	at = E
a5:
	ef = m.G1
	if ef == 0 {
		goto a6
	}
	au = D
	av = P
a7:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(aq == 1) != 0 {
		goto a8
	}
a9:
	ej = m.G1
	if ej == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	et = m.G1
	if et == 1 {
		i = an
		j = B
		k = c
		l = u
		n = f
		o = 7
		goto a
	}
	goto O
aW:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(O)))
	dW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	D = dV
	ap = dY
	a0 = dW
	a1 = dX
	goto aX
k:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = a8
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 16
	goto j
aY:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aq = d5
	goto aZ
a0:
	d7 = m.G0
	ar = d7 - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ap
	d8 = *(*int32)(unsafe.Add(a, _consts[76]))
	d9 = *(*int32)(unsafe.Add(a, _consts[77]))
	E = d9
	P = d8
	Q = ar
	goto a1
a2:
	a2 = ea
	goto a3
a4:
	eb = m.G1
	a3 = 0
	if base.B2i32(eb == a3)|base.B2i32(aq == a3) != 0 {
		goto bb
	}
	as = E
bc:
	ee = m.G1
	if ee == 0 {
		goto bd
	}
be:
	at = as
	goto a5
bb:
	m.StepsLeft = b - 1
	ec = Fn10027(m, 25287943, 9)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		a5 = D
		a6 = E
		a7 = P
		a8 = 0
		goto k
	}
	as = ec
	goto bc
bd:
	*(*int32)(unsafe.Add(a, _consts[77])) = as
	goto be
a6:
	if D != 0 {
		goto bf
	}
	a4 = P
bg:
	au = a4
	av = Q + 12
	goto a7
bf:
	a4 = D
	goto bg
a8:
	aw = 1
	m.StepsLeft = b - 1
	eh = Fn10999(m, au, at, aw, av)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == aw {
		a5 = au
		a6 = at
		a7 = av
		a8 = aw
		goto k
	}
	goto a9
ba:
	m.G0 = Q + 16
	goto j
P:
	m.G0 = U + 16
	m.StepsLeft = b
	return c
}
func Fn9971(m *base.Module, l0 int32, l1 int32) {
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
	ay = Fn7484(m, c)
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
	s = 25186069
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
	aS = Fn9570(m, s)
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
	Fn9949(m, G, D, E)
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
	bb = *(*int32)(unsafe.Add(a, _consts[61]))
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
	Fn5099(m, k, 25359488, v)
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
	Fn5099(m, k, 25359446, d)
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
func Fn10094(m *base.Module, l0 int32) int32 {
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
	f = s
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	J = l
	y = q
	h = r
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
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = ae
	q = al
	r = af
	s = ak
	E = ag
	t = ah
	u = ai
	v = aj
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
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
	aw = Fn10080(m, l)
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
	Fn5669(m, f, C)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aI = m.G1
	if aI == Q {
		R = C
		S = n
		T = h
		U = f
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
func Fn10162(m *base.Module, l0 int32, l1 int32) int32 {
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
	if q == 27877552 {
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
	Fn5139(m, h, 27877552)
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
	ax = Fn10146(m, r, H)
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
	aC = Fn5316(m, s, 4732, p, 4731, t)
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
	Fn5140(m, o, 25171316)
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
func Fn10176(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, S, T, U, V, W, e, X, Y, Z, aa, ab, C, c, f, D int32
	var g, ac, ad, ae, af, ag, ah, ai, p, aj, ak, E, q, h, al, F int32
	var G, am, H, I, t, i, r, an, s, u, v, ao, J, ap, aq, K int32
	var ar, L, as, d, at, w, au, j, k, l, av, N, aw, ax, O, P int32
	var Q, ay, az, x, aA, aB, aC, y, z, A, B, aD, aE, aF, aG, aH int32
	var aI, n, aJ, aK, aL int32
	var R, aM int64
	o = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	C = l0
	c = l1
	f = o
	D = o
	g = o
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	p = o
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	q = C
	h = D
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	t = q
	i = f
	r = g
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	v = t
l:
	ao = m.G1
	J = 0
	if base.B2i32(ao == J)|base.B2i32(p == J) != 0 {
		goto m
	}
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	K = v
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	j = K
	k = i
	l = r
a:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	O = j
	P = k
	Q = l
u:
	ay = m.G1
	if ay == 0 {
		goto v
	}
	x = O
w:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(p == 2) != 0 {
		goto x
	}
y:
	aC = m.G1
	if aC == 0 {
		goto z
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
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = X
	c = Y
	f = ab
	D = Z
	g = aa
	goto d
b:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = B
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = z
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 20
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
	p = ai
	goto f
g:
	ak = m.G0
	E = ak - 16
	m.G0 = E
	q = base.B2i32(c == 0)
	h = E
	goto h
i:
	if q != 0 {
		j = q
		k = f
		l = g
		goto a
	}
	F = c & 3
	if F != 0 {
		j = F
		k = f
		l = g
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	am = base.B2i32(G&31 != 12)
	if G&31 != 12 {
		j = am
		k = f
		l = g
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	t = I
	i = I
	r = H
	goto j
k:
	s = t
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 27878256 {
		K = s
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if u != 0 {
		s = u
		goto A
	}
	v = u
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, i, 27878256)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		y = v
		z = i
		A = r
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = c + 20
	if r&1 == 0 {
		goto B
	}
	d = L
C:
	at = *(*int32)(unsafe.Add(a, _consts[43]))
	R = *(*int64)(unsafe.Add(a, uint32(at+192)))
	w = d + 8
	aM = *(*int64)(unsafe.Add(a, uint32(w)))
	if R != aM {
		goto D
	}
E:
	au = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if au == 0 {
		O = d
		P = i
		Q = w
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
	m.G0 = h + 16
	m.StepsLeft = b
	return c
B:
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	d = as
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(w))) = R
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto E
r:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25258124)
	a = m.M
	b = m.StepsLeft
	N = 1
	aw = m.G1
	if aw == N {
		y = j
		z = k
		A = l
		B = N
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	x = az
	goto w
x:
	m.StepsLeft = b - 1
	Fn5099(m, x, 25286533, h)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		y = x
		z = P
		A = Q
		B = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bd, be, bf, bg, bh, h, bi, bj, bk, bl, bm, bn, e, W, B int32
	var X, ap, Y, bo, bp, bq, br, bs, bt, bu, i, bv, bw, aq, j, bx int32
	var ar, p, by, bz, bA, bB, bC, q, bD, bE, bF, bG, bH, C, as, at int32
	var D, au, bI, bJ, bK, bL, bM, bN, bO, r, bP, bQ, Z, av, aw, bR int32
	var bS, ax, ay, bT, E, F, G, bU, az, bV, bW, f, bX, bY, aA, bZ int32
	var g, b0, aB, aC, aD, aE, b1, aa, aF, H, b2, b3, b4, b5, b6, I int32
	var J, K, L, b7, b8, b9, ca, cb, cc, s, cd, ce, cf, aG, cg, c int32
	var ch, aH, aI, ci, cj, aJ, ck, cl, aK, N, cm, cn, aL, ab, aM, co int32
	var cp, k, cq, aN, cr, cs, ct, cu, cv, t, cw, cx, cy, cz, cA, ac int32
	var ad, ae, af, aO, cB, cC, cD, cE, cF, cG, cH, aP, cI, cJ, aQ, ag int32
	var ah, aR, cK, cL, cM, aS, cN, ai, cO, aT, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, u, cY, cZ, c0, aU, c1, c2, O, c3, c4, c5, c6, c7 int32
	var P, c8, c9, da, db, d, l, v, aV, dc, dd, de, df, dg, dh, di int32
	var aj, dj, n, dk, dl, aW, aX, aY, Q, R, dm, ak, aZ, dn, a0, do int32
	var dp, dq, a1, dr, a2, S, T, ds, dt, al, du, a3, dv, dw, a4, a5 int32
	var a6, a7, dx, dy, dz, dA, dB, dC, U, dD, dE, dF, a8, dG, am, dH int32
	var a9, dI, ba, an, dJ, dK, V, dL, dM, dN, bb, bc, dO, dP, ao, dQ int32
	var dR, dS, w, x, y, z, dT, dU, dV, dW, dX, dY, o, dZ, d0, d1 int32
	_ = cP
	A = 0
	bd = m.G1
	if bd == 2 {
		goto i
	}
	e = l0
	W = l1
	B = l2
	X = A
	ap = A
	Y = A
j:
	bo = m.G1
	if bo == 2 {
		goto k
	}
	i = A
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	j = ap
n:
	bx = m.G1
	ar = 0
	if base.B2i32(bx == ar)|base.B2i32(i == ar) != 0 {
		goto o
	}
	c = Y
p:
	ch = m.G1
	if ch == 0 {
		goto q
	}
	N = X
r:
	cm = m.G1
	if cm == 0 {
		goto s
	}
	k = N
t:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	am = e
x:
	dH = m.G1
	if dH == 0 {
		goto y
	}
	ba = am
	an = k
z:
	dJ = m.G1
	if dJ == 0 {
		goto A
	}
	V = ba
B:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	dN = m.G1
	if dN == 0 {
		goto E
	}
	bb = V
	bc = an
F:
	dO = m.G1
	if dO == 0 {
		goto G
	}
	ao = bb
H:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
J:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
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
	e = bi
	W = bn
	B = bj
	X = bk
	ap = bl
	Y = bm
	goto j
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = z
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = y
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 24
	m.StepsLeft = b
	return 0
k:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	i = bu
	goto l
m:
	bw = m.G0
	aq = bw - 16
	m.G0 = aq
	j = aq
	goto n
o:
	p = 0
	by = m.G1
	if by == 2 {
		goto L
	}
	C = B
	as = p
	at = p
	D = p
	au = p
M:
	bI = m.G1
	if bI == 2 {
		goto N
	}
	r = p
O:
	bP = m.G1
	if bP == 0 {
		goto P
	}
	E = as
	F = at
	G = au
Q:
	bU = m.G1
	az = 0
	if base.B2i32(bU == az)|base.B2i32(r == az) != 0 {
		goto R
	}
	f = C
S:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(r == 1) != 0 {
		goto T
	}
	g = E
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	H = D
W:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(r == 2) != 0 {
		goto X
	}
Y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(r == 3) != 0 {
		goto Z
	}
aa:
	b6 = m.G1
	if b6 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cg = m.G1
	if cg == 1 {
		w = e
		x = X
		y = Y
		z = 0
		goto a
	}
	c = aG
	goto p
L:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	C = bD
	as = bH
	at = bE
	D = bF
	au = bG
	goto M
b:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = L
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = G
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	aG = 0
	goto d
N:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	r = bO
	goto O
P:
	bQ = m.G0
	Z = bQ - 16
	m.G0 = Z
	av = *(*int32)(unsafe.Add(a, _consts[56]))
	if av != 0 {
		goto ac
	}
	aw = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aw
	bR = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	ax = bS
ad:
	ay = ax + 328
	bT = *(*int32)(unsafe.Add(a, uint32(ay)))
	E = ay
	F = Z
	G = bT
	goto Q
ac:
	ax = av
	goto ad
R:
	m.StepsLeft = b - 1
	bV = Fn5678(m, G, C, 264, 27882368)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		I = C
		J = E
		K = D
		L = 0
		goto b
	}
	f = bV
	goto S
T:
	m.StepsLeft = b - 1
	bY = Fn5144(m, f, 27882368)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bZ = m.G1
	if bZ == aA {
		I = f
		J = E
		K = D
		L = aA
		goto b
	}
	g = bY
	goto U
V:
	aB = *(*int32)(unsafe.Add(a, _consts[56]))
	if aB != 0 {
		aa = aB
		goto e
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aE == aC {
		aa = aC
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	aa = b1
e:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aa
	aF = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aF
	H = aF
	goto W
X:
	m.StepsLeft = b - 1
	Fn11252(m, g, f, H)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		I = f
		J = g
		K = H
		L = 2
		goto b
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4885(m, g, G)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		I = f
		J = g
		K = H
		L = 3
		goto b
	}
	goto aa
ab:
	m.G0 = F + 16
	aG = f
	goto d
q:
	aH = *(*int32)(unsafe.Add(a, _consts[56]))
	if aH != 0 {
		goto ae
	}
	aI = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aI
	ci = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+12)))
	aJ = cj
af:
	ck = *(*int32)(unsafe.Add(a, uint32(aJ+232)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck+160))))
	aK = 3
	N = base.B2i32(cl&aK == aK)
	goto r
ae:
	aJ = aH
	goto af
s:
	if N != 0 {
		ba = e
		an = N
		goto z
	}
	cn = m.G0
	aL = 16
	ab = cn - aL
	m.G0 = ab
	m.StepsLeft = b - 1
	aM = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aM
	co = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	m.StepsLeft = b - 1
	cp = Fn10861(m, co)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aL
	k = base.B2i32(cp != 0)
	goto t
u:
	aN = 0
	cr = m.G1
	if cr == 2 {
		goto ag
	}
	ac = c
	ad = e
	ae = W
	af = k
	aO = aN
ah:
	cB = m.G1
	if cB == 2 {
		goto ai
	}
	aP = aN
aj:
	cI = m.G1
	if cI == 0 {
		goto ak
	}
	ai = aO
al:
	cO = m.G1
	aT = 0
	if base.B2i32(cO == aT)|base.B2i32(aP == aT) != 0 {
		goto am
	}
an:
	cR = m.G1
	if cR == 0 {
		goto ao
	}
f:
	aU = 1
	c1 = m.G1
	if c1 == aU {
		w = e
		x = k
		y = c
		z = aU
		goto a
	}
	goto v
ag:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 20
	cv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ac = cw
	ad = cx
	ae = cy
	af = cz
	aO = cA
	goto ah
ap:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ai
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 20
	goto f
ai:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aP = cH
	goto aj
ak:
	cJ = m.G0
	aQ = 16
	ag = cJ - aQ
	m.G0 = ag
	m.StepsLeft = b - 1
	ah = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ah
	aR = ah + 8
	cK = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.StepsLeft = b - 1
	cL = Fn10862(m, cK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah+80))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(cM+aQ)))
	cN = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cN | 2048
	ai = ag
	goto al
am:
	m.StepsLeft = b - 1
	cP = Fn11103(m, ac, 3281, ad, ae, af)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto ap
	}
	goto an
ao:
	m.G0 = ai + 16
	goto f
w:
	O = 0
	c3 = m.G1
	if c3 == 2 {
		goto aq
	}
	d = c
	l = 27882368
	v = O
	aV = O
ar:
	dc = m.G1
	if dc == 2 {
		goto as
	}
	aj = O
at:
	dj = m.G1
	if dj != 0 {
		goto au
	}
	n = base.B2i32(d == 0)
av:
	dk = m.G1
	if dk == 0 {
		goto aw
	}
	aY = O
	Q = v
	R = n
ax:
	dm = m.G1
	if dm == 0 {
		goto ay
	}
az:
	dn = m.G1
	a0 = 0
	if base.B2i32(dn == a0)|base.B2i32(aj == a0) != 0 {
		goto aA
	}
aB:
	dp = m.G1
	if dp == 0 {
		goto aC
	}
aD:
	dq = m.G1
	if dq == 0 {
		goto aE
	}
	S = Q
	T = R
c:
	ds = m.G1
	if ds == 0 {
		goto aF
	}
	al = l
aG:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(aj == 1) != 0 {
		goto aH
	}
aI:
	dw = m.G1
	if dw == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dG = m.G1
	if dG == 1 {
		w = e
		x = k
		y = c
		z = 2
		goto a
	}
	am = a8
	goto x
aq:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 16
	c7 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	da = *(*int32)(unsafe.Add(a, uint32(P)+8))
	db = *(*int32)(unsafe.Add(a, uint32(P)+12))
	d = c8
	l = c9
	v = db
	aV = da
	goto ar
h:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = a7
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(U))) = d
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = a5
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	a8 = 0
	goto g
as:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aj = di
	goto at
au:
	n = aV
	goto av
aw:
	if n != 0 {
		S = v
		T = n
		goto c
	}
	if d&3 != 0 {
		S = v
		T = n
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if dl&31 != 12 {
		S = v
		T = n
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aX = aW & -2
	aY = aX
	Q = aW
	R = aX
	goto ax
ay:
	ak = aY
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == ak {
		goto aD
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if aZ != 0 {
		ak = aZ
		goto aK
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5139(m, R, l)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		a4 = l
		a5 = Q
		a6 = R
		a7 = 0
		goto h
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	a1 = d + 20
	if Q&1 != 0 {
		goto aL
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = dr
aM:
	a8 = a2
	goto g
aL:
	a2 = a1
	goto aM
aF:
	dt = *(*int32)(unsafe.Add(a, uint32(l)))
	al = dt
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5140(m, d, al)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dv = m.G1
	if dv == a3 {
		a4 = al
		a5 = S
		a6 = T
		a7 = a3
		goto h
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(am+236)))
	dI = base.B2i32(a9 == 0)
	if a9 == 0 {
		bb = dI
		bc = k
		goto F
	}
	m.G0 = j + 16
	m.StepsLeft = b
	return c
A:
	dK = *(*int32)(unsafe.Add(a, _consts[78]))
	V = dK
	goto B
C:
	m.StepsLeft = b - 1
	Fn5099(m, V, 25294449, 0)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		w = V
		x = an
		y = c
		z = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	dP = *(*int32)(unsafe.Add(a, _consts[78]))
	ao = dP
	goto H
I:
	m.StepsLeft = b - 1
	Fn5099(m, ao, 25369701, j)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		w = ao
		x = bc
		y = c
		z = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10868(m *base.Module, l0 int32) {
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
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = av
	O = ay
	P = ax
	Q = aw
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
	aK = *(*int32)(unsafe.Add(a, _consts[56]))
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
	m.StepsLeft = b - 1
	aL = Fn11174(m)
	a = m.M
	b = m.StepsLeft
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
	Fn5669(m, c, e)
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
	Fn10641(m, d)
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
	Fn8395(m, H)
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
func Fn11184(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a0, a1, a2, a3, a4, h, a5, a6, a7, a8, a9, ba, r, V, s int32
	var W, t, an, bb, u, bc, bd, be, bf, bg, bh, bi, l, bj, ao, X int32
	var bk, bl, bm, bn, bo, ap, bp, bq, aq, Y, br, bs, bt, bu, bv, bw int32
	var bx, Z, by, bz, v, bA, ar, bB, bC, e, bD, bE, aa, bF, bG, as int32
	var bH, bI, bJ, at, au, av, bK, bL, bM, bN, bO, bP, aw, bQ, bR, bS int32
	var ax, bT, f, bU, ay, az, aA, ab, i, bV, aB, bW, ac, w, bX, aC int32
	var aD, aE, ad, n, aF, x, bY, bZ, aG, d, y, b0, b1, aH, z, b2 int32
	var b3, aI, b4, A, b5, aJ, aK, B, ae, aL, aM, aN, aO, aP, aQ, af int32
	var ag, ah, ai, b6, b7, b8, aj, b9, ak, ca, cb, cc, cd, ce, al, cf int32
	var cg, ch, c, aR, o, ci, cj, ck, cl, cm, cn, co, p, cp, q, cq int32
	var C, D, E, cr, aS, cs, aT, ct, cu, cv, aU, j, cw, cx, F, aV int32
	var cy, aW, cz, cA, cB, aX, cC, G, H, cD, aY, cE, cF, cG, I, J int32
	var cH, cI, cJ, K, L, N, cK, cL, cM, cN, cO, cP, am, cQ, cR, cS int32
	var cT, aZ, cU, O, P, Q, R, S, T, U, cV, cW, cX, cY, cZ, c0 int32
	var k, c1, c2, c3 int32
	_, _ = bG, b3
	g = 0
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	r = l0
	V = g
	s = g
	W = g
	t = g
	an = g
i:
	bb = m.G1
	if bb != 0 {
		goto j
	}
	u = 0
k:
	bc = m.G1
	if bc == 2 {
		goto l
	}
	l = g
m:
	bj = m.G1
	ao = 0
	if base.B2i32(bj == ao)|base.B2i32(l == ao) != 0 {
		goto n
	}
	f = V
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	ab = r
	i = W
q:
	bV = m.G1
	if bV == 0 {
		goto r
	}
	ac = ab
	w = u
s:
	bX = m.G1
	if bX == 0 {
		goto t
	}
	aD = w
	aE = t
u:
	ad = ac
	n = aD
	aF = s
	x = aE
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = m.G1
	if bY == 0 {
		goto w
	}
	d = ad
	y = aF
x:
	b0 = m.G1
	if b0 == 0 {
		goto y
	}
	z = d
z:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
B:
	A = z
d:
	b5 = m.G1
	if b5 == 0 {
		goto C
	}
	aN = A
	aO = n
	aP = y
	aQ = x
D:
	af = aN
	ag = aO
	ah = aP
	ai = aQ
E:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	aj = ag
G:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
I:
	aZ = aj
J:
	cU = m.G1
	if cU == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = U
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = T
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 24
	m.StepsLeft = b
	return 0
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 24
	a4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = a5
	V = a6
	s = a7
	W = a8
	t = a9
	an = ba
	goto i
j:
	u = an
	goto k
l:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	l = bi
	goto m
n:
	X = 0
	bk = m.G1
	if bk == 2 {
		goto L
	}
	aq = X
	Y = X
M:
	br = m.G1
	if br == 2 {
		goto N
	}
	Z = X
O:
	by = m.G1
	if by == 0 {
		goto P
	}
	v = aq
Q:
	bA = m.G1
	ar = 0
	if base.B2i32(bA == ar)|base.B2i32(Z == ar) != 0 {
		goto R
	}
	e = v
S:
	bD = m.G1
	if bD == 0 {
		goto T
	}
	aa = Y
U:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(Z == 1) != 0 {
		goto V
	}
W:
	bI = m.G1
	if bI == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bT = m.G1
	if bT == 1 {
		O = r
		P = u
		Q = V
		R = s
		S = W
		T = t
		U = 0
		goto a
	}
	f = ax
	goto o
L:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(ap)))
	bq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = bp
	Y = bq
	goto M
g:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = av
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	ax = 0
	goto f
N:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	Z = bx
	goto O
P:
	bz = *(*int32)(unsafe.Add(a, _consts[46]))
	v = bz
	goto Q
R:
	m.StepsLeft = b - 1
	bB = Fn5665(m, v, 8, 40)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		at = v
		au = Y
		av = 0
		goto g
	}
	e = bB
	goto S
T:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bE | 16777216
	aa = e + 16
	goto U
V:
	m.StepsLeft = b - 1
	bG = Fn9448(m, aa, 27761632, 0)
	a = m.M
	b = m.StepsLeft
	as = 1
	bH = m.G1
	if bH == as {
		at = e
		au = aa
		av = as
		goto g
	}
	goto W
X:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ | 32768
	m.StepsLeft = b - 1
	Fn5671(m, e)
	a = m.M
	b = m.StepsLeft
	ax = e
	goto f
p:
	ay = 4
	az = 0
	*(*int32)(unsafe.Add(a, uint32(f+ay))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(r+ay)))
	ab = base.B2i32(aA == az)
	i = aA
	goto q
r:
	if ab != 0 {
		aZ = u
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	ac = aB
	w = base.B2i32(bW == 0)
	goto s
t:
	if w != 0 {
		af = ac
		ag = w
		ah = s
		ai = t
		goto E
	}
	aC = 0
	aD = aC
	aE = aC
	goto u
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	aG = *(*int32)(unsafe.Add(a, uint32(n+bZ)))
	d = aG
	y = base.B2i32(aG == 0)
	goto x
y:
	if y != 0 {
		A = d
		goto d
	}
	if base.B2i32(d&14 == 0)&base.B2i32(174 < uint32(d)) == 0 {
		A = d
		goto d
	}
	if base.B2i32(uint32(d-3904) < 144) == 0 {
		A = d
		goto d
	}
	if d&1 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	b1 = Fn10035(m, d)
	a = m.M
	b = m.StepsLeft
	aH = b1
Z:
	z = aH
	goto z
Y:
	aH = d<<8 | 14
	goto Z
A:
	m.StepsLeft = b - 1
	b3 = Fn6038(m, f, z, 5089, 0)
	a = m.M
	b = m.StepsLeft
	aI = 1
	b4 = m.G1
	if b4 == aI {
		O = z
		P = n
		Q = f
		R = y
		S = i
		T = x
		U = aI
		goto a
	}
	goto B
C:
	aJ = 4
	aK = n + aJ
	B = x + 1
	ae = *(*int32)(unsafe.Add(a, uint32(i+aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	aM = base.B2i32(uint32(B) < uint32(aL))
	if uint32(B) < uint32(aL) {
		ad = ae
		n = aK
		aF = aM
		x = B
		goto v
	}
	aN = ae
	aO = aK
	aP = aM
	aQ = B
	goto D
F:
	m.StepsLeft = b - 1
	b7 = Fn6078(m, f)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		O = af
		P = ag
		Q = f
		R = ah
		S = i
		T = ai
		U = 2
		goto a
	}
	aj = b7
	goto G
H:
	ak = 0
	ca = m.G1
	if ca == 2 {
		goto aa
	}
	c = f
	aR = ak
	o = ak
ab:
	ci = m.G1
	if ci == 2 {
		goto ac
	}
	p = ak
ad:
	cp = m.G1
	if cp != 0 {
		goto ae
	}
	q = base.B2i32(c == 0)
af:
	cq = m.G1
	if cq == 0 {
		goto ag
	}
	D = q
	E = o
ah:
	cr = m.G1
	if E != 0 {
		goto ai
	}
	aS = 1
aj:
	if aS != 0 {
		goto ak
	}
	j = D
al:
	cw = m.G1
	cx = m.G1
	if cx != 0 {
		goto am
	}
	F = base.B2i32(uint32(j) < 33554432)
an:
	if F != 0 {
		goto ao
	}
	aV = 1
ap:
	if aV != 0 {
		goto aq
	}
ar:
	cB = m.G1
	if cB == 0 {
		goto as
	}
	G = j
	H = F
at:
	cD = m.G1
	if H != 0 {
		goto au
	}
	aY = 1
av:
	if aY != 0 {
		goto aw
	}
ax:
	cG = m.G1
	if cG == 0 {
		goto b
	}
	I = G
	J = H
e:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(p == 3) != 0 {
		goto ay
	}
az:
	cJ = m.G1
	if cJ == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cT = m.G1
	if cT == 1 {
		O = af
		P = aj
		Q = f
		R = ah
		S = i
		T = ai
		U = 3
		goto a
	}
	goto I
aa:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(al)))
	cg = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(al)+8))
	c = cf
	aR = cg
	o = ch
	goto ab
c:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = N
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(am))) = c
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = L
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	goto b
ac:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	p = co
	goto ad
ae:
	q = aR
	goto af
ag:
	if q != 0 {
		I = q
		J = o
		goto e
	}
	if c&3 != 0 {
		I = q
		J = o
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&2048 != 0 {
		I = C
		J = o
		goto e
	}
	D = C
	E = base.B2i32(C&16415 != 16389)
	goto ah
ai:
	aS = cr
	goto aj
ak:
	cs = m.G1
	aT = 0
	if base.B2i32(cs == aT)|base.B2i32(p == aT) != 0 {
		goto aB
	}
aC:
	cu = m.G1
	if cu != 0 {
		goto aD
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = cv
aE:
	j = aU
	goto al
aB:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		K = D
		L = E
		N = 0
		goto c
	}
	goto aC
aD:
	aU = D
	goto aE
am:
	F = E
	goto an
ao:
	aV = cw
	goto ap
aq:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(p == 1) != 0 {
		goto aF
	}
aG:
	cA = m.G1
	if cA == 0 {
		goto b
	}
	goto ar
aF:
	m.StepsLeft = b - 1
	Fn6021(m, c, 2946, 0)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cz = m.G1
	if cz == aW {
		K = j
		L = F
		N = aW
		goto c
	}
	goto aG
as:
	if j&32768 != 0 {
		aX = c + 16
		m.StepsLeft = b - 1
		Fn9459(m, aX)
		a = m.M
		b = m.StepsLeft
		cC = *(*int32)(unsafe.Add(a, uint32(c)))
		G = aX
		H = base.B2i32(cC&-33521664 != 32768)
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j & 16809983
	goto b
au:
	aY = cD
	goto av
aw:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(p == 2) != 0 {
		goto aH
	}
aI:
	goto ax
aH:
	m.StepsLeft = b - 1
	Fn9502(m, G)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		K = G
		L = H
		N = 2
		goto c
	}
	goto aI
ay:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		K = I
		L = J
		N = 3
		goto c
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b
	return aZ
}
func Fn11262(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, F, g, G, H int32
	var I, al, am, an, ao, ap, aq, ar, l, as, at, t, u, J, au, av int32
	var n, v, w, h, aw, x, ax, ay, i, az, K, y, aA, aB, e, L int32
	var aC, N, aD, o, p, c, aE, aF, O, aG, aH, P, z, aI, q, aJ int32
	var aK, Q, aL, aM, aN, aO, aP, R, aQ, aR, r, S, aS, aT, aU, aV int32
	var aW, aX, aY, T, aZ, a0, A, a1, U, a2, a3, V, a4, a5, a6, a7 int32
	var a8, a9, ba, W, bb, bc, bd, X, Y, be, B, bf, s, bg, Z, bh int32
	var bi, aa, d, bj, C, D, E, bk, bl, bm, bn, bo, bp, j, bq, br int32
	var bs int32
	k = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	F = l0
	g = l1
	G = k
	H = k
	I = k
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	l = k
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	n = F
	v = G
	w = H
	h = I
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	p = n
	c = v
l:
	aE = m.G1
	if aE|p != 0 {
		goto m
	}
	z = g >> 1
n:
	aI = m.G1
	if aI != 0 {
		goto o
	}
	q = z + 1
p:
	aJ = m.G1
	if aJ == 0 {
		goto q
	}
r:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	B = c
t:
	bf = m.G1
	if bf == 0 {
		d = B
		goto a
	}
	s = B
u:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
	aa = s
w:
	d = aa
a:
	bj = m.G1
	if bj == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = ag
	g = ak
	G = ah
	H = ai
	I = aj
	goto f
b:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = E
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 20
	m.StepsLeft = b
	return 0
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	l = ar
	goto h
i:
	at = m.G0
	t = at - 16
	m.G0 = t
	u = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	J = *(*int32)(unsafe.Add(a, uint32(u+8)))
	au = *(*int32)(unsafe.Add(a, uint32(J+44)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	n = J
	v = av & 128
	w = t
	h = u
	goto j
k:
	if v != 0 {
		goto y
	}
	y = n + 28
z:
	if y == 0 {
		goto A
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	e = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if e == 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	if L&31 == 5 {
		o = e
		goto B
	}
c:
	if L&8192 != 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+20)))
	N = aC
D:
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	o = aD
B:
	if o&-3 == 0 {
		d = o
		goto a
	}
	p = base.B2i32(g&1 == 0)
	c = o
	goto l
y:
	x = 2
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = n + 72
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ax+ay<<(uint(x)%32)) <= uint32(i-16) {
		d = x
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(az)))
	if K&128 == 0 {
		y = i - 16
		goto z
	}
	if K&2048 != 0 {
		i = i + 28
		goto E
	}
	d = x
	goto a
A:
	d = 2
	goto a
C:
	N = e + 12
	goto D
m:
	aF = m.G1
	O = 0
	if base.B2i32(aF == O)|base.B2i32(l == O) != 0 {
		goto F
	}
	P = p
G:
	z = P
	goto n
F:
	m.StepsLeft = b - 1
	aG = Fn7484(m, g)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		C = p
		D = c
		E = 0
		goto b
	}
	P = aG
	goto G
o:
	q = z
	goto p
q:
	switch q - 1 {
	case 0:
	case 1:
		d = c
		goto a
	default:
		s = c
		goto u
	}
	goto r
s:
	Q = 0
	aL = m.G1
	if aL == 2 {
		goto H
	}
	r = c
	S = Q
I:
	aS = m.G1
	if aS == 2 {
		goto J
	}
	T = Q
K:
	aZ = m.G1
	if aZ == 0 {
		goto L
	}
	A = S
M:
	a1 = m.G1
	U = 0
	if base.B2i32(a1 == U)|base.B2i32(T == U) != 0 {
		goto N
	}
	V = r
O:
	a4 = m.G1
	if a4 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = 1
	be = m.G1
	if be == Y {
		C = q
		D = c
		E = Y
		goto b
	}
	B = X
	goto t
H:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(R)))
	aR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	r = aQ
	S = aR
	goto I
Q:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(W))) = r
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = A
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 8
	X = 0
	goto d
J:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	T = aY
	goto K
L:
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	A = a0
	goto M
N:
	m.StepsLeft = b - 1
	a2 = Fn9591(m, A, r)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto Q
	}
	V = a2
	goto O
P:
	X = V
	goto d
v:
	Z = 1
	m.StepsLeft = b - 1
	bh = Fn9632(m, h, s, Z)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == Z {
		C = q
		D = s
		E = 2
		goto b
	}
	aa = bh
	goto w
x:
	m.G0 = w + 16
	m.StepsLeft = b
	return d
}
func Fn11375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aE = Fn11376(m, f, h, c, t, p, o)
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
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	q = aI
	goto o
p:
	m.StepsLeft = b - 1
	Fn5099(m, q, 25235862, 0)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[3]))
	A = a3
	B = r
	goto H
I:
	m.StepsLeft = b - 1
	Fn5099(m, A, 25350671, B)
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
func Fn11399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn11459(m *base.Module, l0 int32, l1 int32) int32 {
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
	bu = Fn10634(m, v, L)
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
	O = 25385857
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
	b4 = Fn9592(m, 120)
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
	Fn9443(m, i, U, O, x)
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
	cE = Fn10634(m, A, W)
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
	Y = 25385924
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
	dd = Fn9592(m, 120)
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
	Fn9443(m, j, ae, Y, D)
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
func Fn11586(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, au, av, aw, ax, ay, X, az, aA, J, K, aB, aC, aD, aE, aF int32
	var aG, aH, d, aI, Y, aJ, aK, j, aL, aM, aN, L, N, z, aO, O int32
	var aP, aQ, aR, aS, aT, o, aU, aV, aW, aX, aY, h, A, B, Z, P int32
	var aZ, a0, a1, a2, a3, a4, a5, k, a6, a7, i, a8, aa, a9, ba, l int32
	var bb, ab, bc, bd, be, bf, C, bg, bh, bi, Q, bj, ac, bk, p, q int32
	var r, s, bl, bm, bn, bo, bp, bq, t, br, bs, bt, ad, bu, bv, bw int32
	var u, bx, by, bz, v, bA, ae, bB, bC, bD, w, bE, bF, bG, x, bH int32
	var af, bI, bJ, bK, n, bL, bM, bN, D, bO, bP, bQ, bR, bS, bT, R int32
	var bU, bV, bW, S, T, E, bX, bY, bZ, b0, b1, b2, b3, U, b4, ag int32
	var b5, b6, F, b7, ah, b8, b9, ai, aj, ca, cb, cc, cd, ce, cf, V int32
	var cg, ch, ci, ak, cj, G, ck, cl, al, cm, cn, co, cp, cq, cr, cs int32
	var c, ct, cu, cv, cw, cx, cy, cz, W, cA, am, cB, cC, cD, y, an int32
	var H, ao, cE, ap, cF, cG, cH, aq, cI, cJ, ar, cK, cL, cM, cN, cO int32
	var as, cP, cQ, cR, cS, cT, cU, e, f, g, cV, cW, cX, cY, cZ, c0 int32
	var at, c1, c2, c3 int32
	I = 0
	au = m.G1
	if au == 2 {
		goto i
	}
	J = I
	K = I
j:
	aB = m.G1
	if aB == 2 {
		goto k
	}
	d = I
l:
	aI = m.G1
	Y = 0
	if base.B2i32(aI == Y)|base.B2i32(d == Y) != 0 {
		goto m
	}
	j = J
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	N = j
	z = K
p:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
r:
	bv = m.G1
	if bv == 0 {
		goto s
	}
	u = N
t:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(d == 2) != 0 {
		goto u
	}
	v = z
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(d == 3) != 0 {
		goto w
	}
x:
	bC = m.G1
	if bC == 0 {
		goto y
	}
	w = u
z:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 4) != 0 {
		goto A
	}
	x = v
B:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(d == 5) != 0 {
		goto C
	}
D:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
	n = w
F:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(d == 6) != 0 {
		goto G
	}
	D = x
H:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(d == 7) != 0 {
		goto I
	}
	G = n
J:
	ck = m.G1
	if ck == 0 {
		goto K
	}
L:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(d == 8) != 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
i:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	aA = *(*int32)(unsafe.Add(a, uint32(X)+4))
	J = az
	K = aA
	goto j
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = g
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(at))) = e
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = f
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	m.StepsLeft = b
	return
k:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	d = aH
	goto l
m:
	m.StepsLeft = b - 1
	aJ = Fn10027(m, 25182970, 7)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		e = J
		f = K
		g = 0
		goto a
	}
	j = aJ
	goto n
o:
	aM = base.B2i32(j&1 == 0)
	if j&1 == 0 {
		goto O
	}
	L = j<<8 | 14
P:
	*(*int32)(unsafe.Add(a, _consts[79])) = L
	N = L
	z = aM
	goto p
O:
	m.StepsLeft = b - 1
	aN = Fn10035(m, j)
	a = m.M
	b = m.StepsLeft
	L = aN
	goto P
q:
	O = 0
	aP = m.G1
	if aP == 2 {
		goto Q
	}
	h = 25298634
	A = 5265
	B = 1
	Z = O
	P = O
R:
	aZ = m.G1
	if aZ == 2 {
		goto S
	}
	k = O
T:
	a6 = m.G1
	if a6 == 0 {
		goto U
	}
	i = Z
V:
	a8 = m.G1
	aa = 0
	if base.B2i32(a8 == aa)|base.B2i32(k == aa) != 0 {
		goto W
	}
	l = P
X:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(k == 1) != 0 {
		goto Y
	}
Z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 2) != 0 {
		goto aa
	}
	C = i
ab:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 3) != 0 {
		goto ac
	}
	Q = h
ad:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(k == 4) != 0 {
		goto ae
	}
d:
	ad = 1
	bu = m.G1
	if bu == ad {
		e = N
		f = z
		g = ad
		goto a
	}
	goto r
Q:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = aU
	A = aY
	B = aV
	Z = aW
	P = aX
	goto R
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = s
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
	goto d
S:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	k = a5
	goto T
U:
	a7 = *(*int32)(unsafe.Add(a, _consts[80]))
	i = a7
	goto V
W:
	m.StepsLeft = b - 1
	a9 = Fn10028(m, h)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		p = h
		q = i
		r = P
		s = 0
		goto b
	}
	l = a9
	goto X
Y:
	m.StepsLeft = b - 1
	Fn10995(m, i, l, A, B, 2)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bc = m.G1
	if bc == ab {
		p = h
		q = i
		r = l
		s = ab
		goto b
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	be = Fn4464(m, i, 0, 10)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		p = h
		q = i
		r = l
		s = 2
		goto b
	}
	C = be
	goto ab
ac:
	m.StepsLeft = b - 1
	bh = Fn10028(m, h)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		p = h
		q = C
		r = l
		s = 3
		goto b
	}
	Q = bh
	goto ad
ae:
	ac = 1
	m.StepsLeft = b - 1
	Fn10995(m, C, Q, A, B, ac)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == ac {
		p = Q
		q = C
		r = l
		s = 4
		goto b
	}
	goto d
s:
	bw = *(*int32)(unsafe.Add(a, _consts[81]))
	u = bw
	goto t
u:
	m.StepsLeft = b - 1
	by = Fn10027(m, 25298634, 14)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		e = u
		f = z
		g = 2
		goto a
	}
	v = by
	goto v
w:
	ae = 1
	m.StepsLeft = b - 1
	Fn4500(m, u, v, 5266, ae)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == ae {
		e = u
		f = v
		g = 3
		goto a
	}
	goto x
y:
	bD = *(*int32)(unsafe.Add(a, _consts[81]))
	w = bD
	goto z
A:
	m.StepsLeft = b - 1
	bF = Fn10027(m, 25298649, 14)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		e = w
		f = v
		g = 4
		goto a
	}
	x = bF
	goto B
C:
	af = 1
	m.StepsLeft = b - 1
	Fn4500(m, w, x, 5267, af)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == af {
		e = w
		f = x
		g = 5
		goto a
	}
	goto D
E:
	bK = *(*int32)(unsafe.Add(a, _consts[76]))
	n = bK
	goto F
G:
	m.StepsLeft = b - 1
	bM = Fn10027(m, 25178008, 10)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		e = n
		f = x
		g = 6
		goto a
	}
	D = bM
	goto H
I:
	bP = m.G1
	if bP == 2 {
		goto af
	}
	S = n
	T = D
	E = n
ag:
	bX = m.G1
	if bX == 2 {
		goto ah
	}
	U = 0
ai:
	b4 = m.G1
	ag = 0
	if base.B2i32(b4 == ag)|base.B2i32(U == ag) != 0 {
		goto aj
	}
	F = E
ak:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(U == 1) != 0 {
		goto al
	}
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cj = m.G1
	if cj == 1 {
		e = n
		f = D
		g = 7
		goto a
	}
	G = ak
	goto J
af:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 12
	bT = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	bV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = bU
	T = bV
	E = bW
	goto ag
f:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aj
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(V))) = S
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ai
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	ak = 0
	goto e
ah:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	U = b3
	goto ai
aj:
	m.StepsLeft = b - 1
	b5 = Fn4453(m, S, T, E)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		ai = E
		aj = 0
		goto f
	}
	F = b5
	goto ak
al:
	m.StepsLeft = b - 1
	Fn11152(m, F)
	a = m.M
	b = m.StepsLeft
	ah = 1
	b8 = m.G1
	if b8 == ah {
		ai = F
		aj = ah
		goto f
	}
	goto am
an:
	ak = F
	goto e
K:
	*(*int32)(unsafe.Add(a, _consts[82])) = G
	goto L
M:
	al = 0
	cm = m.G1
	if cm == 2 {
		goto ao
	}
	c = G
ap:
	ct = m.G1
	if ct == 2 {
		goto aq
	}
	W = al
ar:
	cA = m.G1
	if cA != 0 {
		goto as
	}
	am = base.B2i32(c == 0)
at:
	cB = m.G1
	if cB == 0 {
		goto au
	}
av:
	cE = m.G1
	ap = 0
	if base.B2i32(cE == ap)|base.B2i32(W == ap) != 0 {
		goto aw
	}
ax:
	cG = m.G1
	if cG == 0 {
		goto g
	}
c:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(W == 1) != 0 {
		goto ay
	}
az:
	cJ = m.G1
	if cJ == 0 {
		goto aA
	}
g:
	cU = m.G1
	if cU == 1 {
		e = G
		f = D
		g = 8
		goto a
	}
	goto N
ao:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	c = cs
	goto ap
h:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = ar
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + as
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = c
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + as
	goto g
aq:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	W = cz
	goto ar
as:
	am = al
	goto at
au:
	if am != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if cC&31 != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+68))) = -1
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	y = cD
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = y | 131072
	if y != an {
		goto aC
	}
aD:
	goto av
aC:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == H {
		goto aE
	}
	ao = H
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if y != H {
		y = H
		goto aB
	}
	goto aD
aE:
	ao = an
	goto aF
aw:
	m.StepsLeft = b - 1
	Fn4422(m, c, 5049, -1)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		ar = 0
		goto h
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5102(m, c, 2)
	a = m.M
	b = m.StepsLeft
	aq = 1
	cI = m.G1
	if cI == aq {
		ar = aq
		goto h
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, J, K, L, N, O, i, P, Q, R, S, T, d, c, e, z int32
	var j, U, V, W, X, Y, Z, aa, g, ab, h, ac, ad, A, B, s int32
	var C, f, ae, y, D, af, E, ag, ah, ai, F, aj, G, ak, t, al int32
	var am, H, an, I, ao, k, ap, aq, ar, as, u, at, au, av, aw, v int32
	var w, x, ax, ay, az, l, n, o, p, aA, aB, aC, aD, aE, aF, q int32
	var aG, aH, aI int32
	r = 0
	J = m.G1
	if J == 2 {
		goto e
	}
	d = l0
	c = l1
	e = l2
	z = r
	j = r
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	g = r
h:
	ab = m.G1
	if ab != 0 {
		goto i
	}
	h = base.B2i32(d == 0)
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	s = h
	C = r
	f = j
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
n:
	af = m.G1
	E = 0
	if base.B2i32(af == E)|base.B2i32(g == E) != 0 {
		goto o
	}
p:
	ah = m.G1
	if ah == 0 {
		goto q
	}
r:
	ai = m.G1
	if ai == 0 {
		goto s
	}
	t = s
t:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	I = t
v:
	ao = m.G1
	if ao != 0 {
		goto w
	}
	k = base.B2i32(c == 0)
x:
	ap = m.G1
	if ap == 0 {
		goto y
	}
z:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
b:
	as = m.G1
	if as != 0 {
		goto B
	}
	u = base.B2i32(e == 0)
C:
	at = m.G1
	if at == 0 {
		goto D
	}
E:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
c:
	aw = m.G1
	if aw == 0 {
		goto G
	}
	v = u
	w = k
	x = f
d:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	az = m.G1
	if az == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 20
	O = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = *(*int32)(unsafe.Add(a, uint32(i)+16))
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = P
	c = T
	e = Q
	z = R
	j = S
	goto f
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = p
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = o
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
	m.StepsLeft = b
	return 0
g:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	g = aa
	goto h
i:
	h = z
	goto j
k:
	if h != 0 {
		v = c
		w = h
		x = j
		goto d
	}
	if d&3 != 0 {
		v = c
		w = h
		x = j
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad&31 != 12 {
		v = c
		w = h
		x = j
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+16)))
	B = A & -2
	s = B
	C = B
	f = A
	goto l
m:
	y = C
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 27884644 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if D != 0 {
		y = D
		goto K
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5139(m, s, 27884644)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		l = c
		n = s
		o = f
		p = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	F = d + 20
	if f&1 != 0 {
		goto L
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aj
M:
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	t = ak
	goto t
L:
	G = F
	goto M
u:
	m.StepsLeft = b - 1
	am = Fn9467(m, t, c, e)
	a = m.M
	b = m.StepsLeft
	H = 1
	an = m.G1
	if an == H {
		l = c
		n = t
		o = f
		p = H
		goto a
	}
	I = am
	goto v
w:
	k = I
	goto x
y:
	if k != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn5669(m, d, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		l = c
		n = k
		o = f
		p = 2
		goto a
	}
	goto b
B:
	u = c
	goto C
D:
	if u != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn5669(m, d, e)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		l = u
		n = k
		o = f
		p = 3
		goto a
	}
	goto c
G:
	m.StepsLeft = b
	return e
H:
	m.StepsLeft = b - 1
	Fn5140(m, d, 25223763)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		l = v
		n = w
		o = x
		p = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, E, F, G, H, I, c, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, g, j, k, l, n, o, p, q, r, s, t, u int32
	var w, X, Y, Z, aa, ab, ac, ad, x, ae, y, e, z, af, ag, v int32
	var A, B, h, ah, C, ai, aj, D, b, ak, al, am, an, ao, ap, aq int32
	var ar, d, as, at, au int32
	var av, aw, ax, ay int64
	i = 0
	E = m.G1
	if E == 2 {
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
	u = l11
	w = i
c:
	X = m.G1
	if X == 2 {
		goto d
	}
	x = i
e:
	ae = m.G1
	if ae == 0 {
		goto f
	}
	e = w
	z = i
g:
	af = m.G1
	if af == 0 {
		goto h
	}
i:
	ah = m.G1
	C = 0
	if base.B2i32(ah == C)|base.B2i32(x == C) != 0 {
		goto j
	}
	D = e
k:
	b = D
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 52
	I = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	S = *(*int32)(unsafe.Add(a, uint32(c)+36))
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	U = *(*int32)(unsafe.Add(a, uint32(c)+44))
	V = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = J
	j = W
	k = K
	l = L
	n = N
	o = O
	p = P
	q = Q
	r = R
	s = S
	t = T
	u = U
	w = V
	goto c
n:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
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
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 52
	m.StepsLeft = f
	return 0
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	x = ad
	goto e
f:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	e = y
	z = base.B2i32(y == 0)
	goto g
h:
	if z != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	v = *(*int32)(unsafe.Add(a, uint32(e+8)))
	A = ag - v
	B = e + v
	h = (-12 - B) & 3
	if uint32(A) < uint32(h) {
		goto a
	}
	if !(uint32(A-h) < 60) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + v + 60
		b = h + (B + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ai = Fn11646(m, g, 60, 4)
	a = m.M
	f = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto n
	}
	D = ai
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	al = 20
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(al)
	av = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	m.StepsLeft = f
	return b
}
func Fn11785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, E, F, G, H, I, c, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, g, j, k, l, n, o, p, q, r, s, t, u int32
	var w, X, Y, Z, aa, ab, ac, ad, x, ae, y, e, z, af, ag, v int32
	var A, B, h, ah, C, ai, aj, D, b, ak, al, am, an, ao, ap, aq int32
	var ar, d, as, at, au int32
	var av, aw, ax, ay, az int64
	i = 0
	E = m.G1
	if E == 2 {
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
	u = l11
	w = i
c:
	X = m.G1
	if X == 2 {
		goto d
	}
	x = i
e:
	ae = m.G1
	if ae == 0 {
		goto f
	}
	e = w
	z = i
g:
	af = m.G1
	if af == 0 {
		goto h
	}
i:
	ah = m.G1
	C = 0
	if base.B2i32(ah == C)|base.B2i32(x == C) != 0 {
		goto j
	}
	D = e
k:
	b = D
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 52
	I = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	S = *(*int32)(unsafe.Add(a, uint32(c)+36))
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	U = *(*int32)(unsafe.Add(a, uint32(c)+44))
	V = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = J
	j = W
	k = K
	l = L
	n = N
	o = O
	p = P
	q = Q
	r = R
	s = S
	t = T
	u = U
	w = V
	goto c
n:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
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
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 52
	m.StepsLeft = f
	return 0
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	x = ad
	goto e
f:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	e = y
	z = base.B2i32(y == 0)
	goto g
h:
	if z != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	v = *(*int32)(unsafe.Add(a, uint32(e+8)))
	A = ag - v
	B = e + v
	h = (-12 - B) & 3
	if uint32(A) < uint32(h) {
		goto a
	}
	if !(uint32(A-h) < 64) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + v - -64
		b = h + (B + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ai = Fn11646(m, g, 64, 4)
	a = m.M
	f = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto n
	}
	D = ai
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	al = 26
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(al)
	av = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	m.StepsLeft = f
	return b
}
func Fn11827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, E, F, G, H, I, c, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, g, j, k, l, n, o, p, q, r, s, t, u int32
	var w, X, Y, Z, aa, ab, ac, ad, x, ae, y, e, z, af, ag, v int32
	var A, B, h, ah, C, ai, aj, D, b, ak, al, am, an, ao, ap, aq int32
	var ar, d, as, at, au int32
	var av, aw, ax, ay, az int64
	i = 0
	E = m.G1
	if E == 2 {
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
	u = l11
	w = i
c:
	X = m.G1
	if X == 2 {
		goto d
	}
	x = i
e:
	ae = m.G1
	if ae == 0 {
		goto f
	}
	e = w
	z = i
g:
	af = m.G1
	if af == 0 {
		goto h
	}
i:
	ah = m.G1
	C = 0
	if base.B2i32(ah == C)|base.B2i32(x == C) != 0 {
		goto j
	}
	D = e
k:
	b = D
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 52
	I = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	S = *(*int32)(unsafe.Add(a, uint32(c)+36))
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	U = *(*int32)(unsafe.Add(a, uint32(c)+44))
	V = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = J
	j = W
	k = K
	l = L
	n = N
	o = O
	p = P
	q = Q
	r = R
	s = S
	t = T
	u = U
	w = V
	goto c
n:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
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
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 52
	m.StepsLeft = f
	return 0
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	x = ad
	goto e
f:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	e = y
	z = base.B2i32(y == 0)
	goto g
h:
	if z != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	v = *(*int32)(unsafe.Add(a, uint32(e+8)))
	A = ag - v
	B = e + v
	h = (-12 - B) & 3
	if uint32(A) < uint32(h) {
		goto a
	}
	if !(uint32(A-h) < 64) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + v - -64
		b = h + (B + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ai = Fn11646(m, g, 64, 4)
	a = m.M
	f = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto n
	}
	D = ai
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	al = 73
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(al)
	av = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	m.StepsLeft = f
	return b
}
func Fn11829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, E, F, G, H, I, c, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, g, j, k, l, n, o, p, q, r, s, t, u int32
	var w, X, Y, Z, aa, ab, ac, ad, x, ae, y, e, z, af, ag, v int32
	var A, B, h, ah, C, ai, aj, D, b, ak, al, am, an, ao, ap, aq int32
	var ar, d, as, at, au int32
	var av, aw, ax, ay, az int64
	i = 0
	E = m.G1
	if E == 2 {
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
	u = l11
	w = i
c:
	X = m.G1
	if X == 2 {
		goto d
	}
	x = i
e:
	ae = m.G1
	if ae == 0 {
		goto f
	}
	e = w
	z = i
g:
	af = m.G1
	if af == 0 {
		goto h
	}
i:
	ah = m.G1
	C = 0
	if base.B2i32(ah == C)|base.B2i32(x == C) != 0 {
		goto j
	}
	D = e
k:
	b = D
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 52
	I = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	S = *(*int32)(unsafe.Add(a, uint32(c)+36))
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	U = *(*int32)(unsafe.Add(a, uint32(c)+44))
	V = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = J
	j = W
	k = K
	l = L
	n = N
	o = O
	p = P
	q = Q
	r = R
	s = S
	t = T
	u = U
	w = V
	goto c
n:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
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
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 52
	m.StepsLeft = f
	return 0
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	x = ad
	goto e
f:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	e = y
	z = base.B2i32(y == 0)
	goto g
h:
	if z != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	v = *(*int32)(unsafe.Add(a, uint32(e+8)))
	A = ag - v
	B = e + v
	h = (-12 - B) & 3
	if uint32(A) < uint32(h) {
		goto a
	}
	if !(uint32(A-h) < 64) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + v - -64
		b = h + (B + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ai = Fn11646(m, g, 64, 4)
	a = m.M
	f = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto n
	}
	D = ai
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	al = 75
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(al)
	av = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	m.StepsLeft = f
	return b
}
func Fn11936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, P, Q, R, S, T, c, U, V, W, X, Y, Z, aa, ab, n int32
	var e, h, i, x, y, j, z, ac, ad, ae, af, ag, ah, ai, A, aj int32
	var u, ak, B, al, C, D, E, k, F, f, G, am, v, an, o, p int32
	var ao, H, ap, aq, q, ar, as, r, at, s, l, I, w, J, au, K int32
	var L, t, av, aw, ax, ay, az, aA, aB, d, aC, aD, aE int32
	var aF, N, O int64
	g = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	n = l0
	e = l1
	h = l2
	i = l3
	x = g
	y = g
	j = g
	z = g
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	A = g
f:
	aj = m.G1
	if aj != 0 {
		goto g
	}
	u = base.B2i32(i == 27891584)
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	D = u
	E = y
	k = j
j:
	F = D
	f = E
	G = z
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = m.G1
	if am == 0 {
		goto l
	}
	o = F
	p = G
m:
	ao = m.G1
	H = 0
	if base.B2i32(ao == H)|base.B2i32(A == H) != 0 {
		goto n
	}
	q = o
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
q:
	as = m.G1
	if as == 0 {
		t = k
		goto a
	}
	r = k
b:
	at = m.G1
	if at == 0 {
		goto r
	}
	L = r
s:
	t = L
a:
	av = m.G1
	if av == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 32
	T = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = U
	e = ab
	h = V
	i = W
	x = X
	y = Y
	j = Z
	z = aa
	goto d
u:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 32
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
	A = ai
	goto f
g:
	u = x
	goto h
i:
	if u != 0 {
		r = j
		goto b
	}
	if uint32(e) < 64 {
		r = j
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	al = base.B2i32(uint32(B) < 2)
	if uint32(B) < 2 {
		r = j
		goto b
	}
	C = 0
	D = al
	E = C
	k = C
	goto j
l:
	if uint32(h) <= uint32(f) {
		t = k
		goto a
	}
	v = n + f
	an = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if e != an {
		o = v
		p = h - f
		goto m
	}
	m.StepsLeft = b
	return v
n:
	m.StepsLeft = b - 1
	ap = Fn11728(m, i, o, p)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto u
	}
	q = ap
	goto o
p:
	if q != 0 {
		F = q
		f = q + f
		G = p
		goto k
	}
	goto q
r:
	s = n
	l = h
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) < 8 {
		goto w
	}
	I = 8
	aF = *(*int64)(unsafe.Add(a, uint32(s)))
	N = base.I64_extend_i32_u(e)*72340172838076673 ^ aF
	O = -9187201950435737472
	if (N|(72340172838076672-N))&O == O {
		s = s + I
		l = l - I
		goto v
	}
x:
	w = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = w + s
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if e == au {
		t = J
		goto a
	}
	K = w + 1
	if l != K {
		w = K
		goto y
	}
z:
	L = 0
	goto s
w:
	if l == 0 {
		goto z
	}
	goto x
t:
	m.StepsLeft = b
	return t
}
func Fn12128(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ax, ay, az, aA, aB, h, aC, aD, aE, aF, aG, aH, l, H, I int32
	var J, K, L, aI, aJ, aK, aL, aM, aN, aO, w, aP, aQ, aR, N, O int32
	var P, c, d, x, g, e, f, aS, aT, n, aU, Q, aV, R, aW, aX int32
	var o, p, q, r, aY, S, aZ, s, t, u, v, a0, y, z, A, B int32
	var a1, a2, T, C, D, E, F, a3, U, a4, a5, a6, a7, a8, a9, ba int32
	var V, bb, bc, bd, be, bf, bg, bh, W, bi, bj, i, G, bk, X, bl int32
	var bm, bn, bo, bp, bq, br, bs, Y, bt, bu, bv, bw, bx, Z, by, bz int32
	var aa, ab, ac, ad, bA, bB, ae, af, ag, ah, ai, aj, ak, al, bC, am int32
	var an, ao, ap, aq, ar, bD, as, at, au, av, aw, bE, bF, bG, bH, bI int32
	var bJ, j, bK, bL, bM int32
	_ = bl
	k = 0
	ax = m.G1
	if ax == 2 {
		goto d
	}
	l = l0
	H = l1
	I = k
	J = k
	K = k
	L = k
e:
	aI = m.G1
	if aI == 2 {
		goto f
	}
	w = k
g:
	aP = m.G1
	if aP == 0 {
		goto h
	}
	N = J
	O = K
	P = L
i:
	c = l
	d = H
	x = I
	g = N
	e = O
	f = P
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = m.G1
	if aS == 0 {
		goto j
	}
	n = x
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	o = c
	p = d
	q = g
	r = f
m:
	aY = m.G1
	S = 0
	if base.B2i32(aY == S)|base.B2i32(w == S) != 0 {
		goto n
	}
o:
	s = o
	t = p
	u = q
	v = r
a:
	a0 = m.G1
	if a0 == 0 {
		goto p
	}
	y = s
	z = t
	A = u
	B = v
q:
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	C = y
	D = z
	E = A
	F = B
s:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(w == 1) != 0 {
		goto t
	}
u:
	bz = m.G1
	if bz == 0 {
		goto v
	}
	aa = C
	ab = D
	ac = E
	ad = F
w:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	af = e
	ag = ad
y:
	ah = aa
	ai = ab
	aj = ac
	ak = af
	al = ag
z:
	bC = m.G1
	if bC != 0 {
		goto A
	}
	am = 0
B:
	an = ah
	ao = ai
	ap = aj
	aq = ak
	ar = am
C:
	bD = m.G1
	if bD == 0 {
		goto D
	}
	m.StepsLeft = b
	return
d:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 24
	aB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	l = aC
	H = aD
	I = aH
	J = aE
	K = aF
	L = aG
	goto e
c:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aw
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = n
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 24
	m.StepsLeft = b
	return
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	w = aO
	goto g
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(l+316)))
	aR = *(*int32)(unsafe.Add(a, uint32(l+320)))
	N = aQ + aR<<3
	O = 168
	P = 1
	goto i
j:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	n = aT
	goto k
l:
	switch n {
	case 0, 10:
		s = c
		t = d
		u = g
		v = f
		goto a
	default:
		an = c
		ao = d
		ap = g
		aq = e
		ar = f
		goto C
	case 2, 3, 4, 15, 16, 18, 19, 20:
		ah = c
		ai = d
		aj = g
		ak = e
		al = f
		goto z
	case 7, 8, 9, 22, 23, 26, 28, 34:
	case 29, 30, 33:
		goto E
	case 31:
		y = c
		z = d
		A = g
		B = f
		goto q
	case 32:
		aa = c
		ab = d
		ac = g
		ad = f
		goto w
	case 39:
		C = c
		D = d
		E = g
		F = f
		goto s
	}
F:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c+329))))
	R = aV & 4
	if R != 0 {
		s = c
		t = d
		u = R
		v = f
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(d+12)))
	o = c + 276
	p = aX
	q = c + 4
	r = aW
	goto m
E:
	Q = f & 1
	if Q != 0 {
		s = c
		t = d
		u = Q
		v = f
		goto a
	}
	goto F
n:
	m.StepsLeft = b - 1
	Fn11712(m, q, o, r, p, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		as = o
		at = p
		au = q
		av = r
		aw = 0
		goto c
	}
	goto o
p:
	m.StepsLeft = b
	return
r:
	a2 = base.B2i32(e == 168)
	if e == 168 {
		goto G
	}
	T = e
H:
	c = y
	d = z
	x = a2
	g = A - 8
	e = T
	f = B
	goto b
G:
	T = 166
	goto H
t:
	U = 0
	a4 = m.G1
	if a4 == 2 {
		goto I
	}
	V = U
J:
	bb = m.G1
	if bb == 2 {
		goto K
	}
	W = U
L:
	bi = m.G1
	if bi == 0 {
		goto M
	}
	G = V
N:
	bk = m.G1
	X = 0
	if base.B2i32(bk == X)|base.B2i32(W == X) != 0 {
		goto O
	}
P:
	bn = m.G1
	if bn == 0 {
		goto Q
	}
R:
	Z = 1
	by = m.G1
	if by == Z {
		as = C
		at = D
		au = E
		av = F
		aw = Z
		goto c
	}
	goto u
I:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	V = ba
	goto J
S:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + Y
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = G
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + Y
	goto R
K:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	W = bh
	goto L
M:
	bj = m.G0
	i = bj - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 18509
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25167178
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(i))) = 25374025
	G = i
	goto N
O:
	m.StepsLeft = b - 1
	bl = Fn12706(m, 28487104, 25402922, G)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto S
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bB = base.B2i32(e == 168)
	if e == 168 {
		goto T
	}
	ae = e
U:
	af = ae
	ag = bB
	goto y
T:
	ae = 167
	goto U
A:
	am = al
	goto B
D:
	c = an
	d = ao
	x = n
	g = ap - 8
	e = aq
	f = ar
	goto b
}
func Fn12288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = Fn11728(m, o, d, p)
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
	az = Fn11727(m, q, d, k)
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
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(H)%32)))+uint32(_consts[83]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(w)%32))&31|aE<<5)+uint32(_consts[84]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f&7|aF<<(uint(w)%32))+uint32(_consts[85]))))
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
func Fn12355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, am, an, ao, q int32
	var r, S, T, F, G, H, I, ap, aq, ar, as, at, au, av, j, aw int32
	var ax, J, c, s, ay, U, az, aA, aB, aC, aD, aE, aF, aG, t, g int32
	var k, l, n, o, p, aH, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ int32
	var aR, aS, u, K, L, N, O, P, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var V, a1, a2, W, a3, a4, a5, a6, a7, a8, a9, ba, i, bb, bc, bd int32
	var X, Y, be, Q, bf, v, bg, bh, bi, w, bj, bk, bl, Z, bm, bn int32
	var R, bo, bp, bq, br, aa, ab, bs, x, y, z, A, B, C, D, E int32
	var bt, bu, bv, bw, bx, by, e, bz, bA, bB int32
	f = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	q = l0
	r = l1
	S = l2
	T = f
	F = f
	G = f
	H = f
	I = f
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	j = f
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	c = S
	s = T
h:
	ay = m.G1
	U = 0
	if base.B2i32(ay == U)|base.B2i32(j == U) != 0 {
		goto i
	}
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	t = q
	g = r
	k = s
	l = F
	n = G
	o = H
	p = I
l:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	Q = t
n:
	bf = m.G1
	if bf != 0 {
		goto o
	}
	v = Q + 2
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	w = v
r:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	Z = w
v:
	bm = m.G1
	if bm == 0 {
		goto w
	}
	R = Z
x:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
B:
	br = m.G1
	if br != 0 {
		goto C
	}
	aa = 0
D:
	ab = aa
E:
	bs = m.G1
	if bs == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 32
	ag = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = ah
	r = ao
	S = ai
	T = aj
	F = ak
	G = al
	H = am
	I = an
	goto d
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = E
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 32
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
	j = av
	goto f
g:
	ax = m.G0
	J = ax - 32
	m.G0 = J
	c = J
	s = J + 4
	goto h
i:
	m.StepsLeft = b - 1
	Fn12373(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		x = q
		y = r
		z = s
		A = F
		B = G
		C = H
		D = I
		E = 0
		goto a
	}
	goto j
k:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = aG
	g = 6
	k = aB
	l = aC
	n = aD
	o = aE
	p = aF
	goto l
m:
	aI = m.G1
	if aI == 2 {
		goto G
	}
	u = t
	K = k
	L = l
	N = n
	O = o
	P = p
H:
	aT = m.G1
	aU = m.G1
	if aU == 2 {
		goto I
	}
	V = 0
J:
	if base.B2i32(aT == 0)|base.B2i32(V == 0) != 0 {
		goto K
	}
	W = u
L:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = 1
	be = m.G1
	if be == Y {
		x = t
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = Y
		goto a
	}
	Q = X
	goto n
G:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = aN
	K = aO
	L = aP
	N = aQ
	O = aR
	P = aS
	goto H
N:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = P
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 24
	X = 0
	goto b
I:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	V = a0
	goto J
K:
	m.StepsLeft = b - 1
	a1 = Fn12333(m, u, K, L, N, O, P)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto N
	}
	W = a1
	goto L
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[86])))
	X = a4
	goto b
o:
	v = Q
	goto p
q:
	switch v {
	case 0:
	case 1:
		Z = v
		goto v
	default:
		goto B
	case 3:
		ab = g
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[3]))
	w = bi
	goto r
s:
	m.StepsLeft = b - 1
	Fn5099(m, w, 25387834, c)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		x = w
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = 2
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bn = *(*int32)(unsafe.Add(a, _consts[3]))
	R = bn
	goto x
y:
	m.StepsLeft = b - 1
	Fn5099(m, R, 25252325, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		x = R
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aa = g
	goto D
F:
	m.G0 = c + 32
	m.StepsLeft = b
	return ab
}
func Fn12356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, am, an, ao, q int32
	var r, S, T, F, G, H, I, ap, aq, ar, as, at, au, av, j, aw int32
	var ax, J, c, s, ay, U, az, aA, aB, aC, aD, aE, aF, aG, t, g int32
	var k, l, n, o, p, aH, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ int32
	var aR, aS, u, K, L, N, O, P, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var V, a1, a2, W, a3, a4, a5, a6, a7, a8, a9, ba, i, bb, bc, bd int32
	var X, Y, be, Q, bf, v, bg, bh, bi, w, bj, bk, bl, Z, bm, bn int32
	var R, bo, bp, bq, br, aa, ab, bs, x, y, z, A, B, C, D, E int32
	var bt, bu, bv, bw, bx, by, e, bz, bA, bB int32
	f = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	q = l0
	r = l1
	S = l2
	T = f
	F = f
	G = f
	H = f
	I = f
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	j = f
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	c = S
	s = T
h:
	ay = m.G1
	U = 0
	if base.B2i32(ay == U)|base.B2i32(j == U) != 0 {
		goto i
	}
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	t = q
	g = r
	k = s
	l = F
	n = G
	o = H
	p = I
l:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	Q = t
n:
	bf = m.G1
	if bf != 0 {
		goto o
	}
	v = Q + 2
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	w = v
r:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	Z = w
v:
	bm = m.G1
	if bm == 0 {
		goto w
	}
	R = Z
x:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
B:
	br = m.G1
	if br != 0 {
		goto C
	}
	aa = 0
D:
	ab = aa
E:
	bs = m.G1
	if bs == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 32
	ag = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = ah
	r = ao
	S = ai
	T = aj
	F = ak
	G = al
	H = am
	I = an
	goto d
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = E
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 32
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
	j = av
	goto f
g:
	ax = m.G0
	J = ax - 32
	m.G0 = J
	c = J
	s = J + 4
	goto h
i:
	m.StepsLeft = b - 1
	Fn12373(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		x = q
		y = r
		z = s
		A = F
		B = G
		C = H
		D = I
		E = 0
		goto a
	}
	goto j
k:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = aG
	g = 6
	k = aB
	l = aC
	n = aD
	o = aE
	p = aF
	goto l
m:
	aI = m.G1
	if aI == 2 {
		goto G
	}
	u = t
	K = k
	L = l
	N = n
	O = o
	P = p
H:
	aT = m.G1
	aU = m.G1
	if aU == 2 {
		goto I
	}
	V = 0
J:
	if base.B2i32(aT == 0)|base.B2i32(V == 0) != 0 {
		goto K
	}
	W = u
L:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = 1
	be = m.G1
	if be == Y {
		x = t
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = Y
		goto a
	}
	Q = X
	goto n
G:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = aN
	K = aO
	L = aP
	N = aQ
	O = aR
	P = aS
	goto H
N:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = P
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 24
	X = 0
	goto b
I:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	V = a0
	goto J
K:
	m.StepsLeft = b - 1
	a1 = Fn12333(m, u, K, L, N, O, P)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto N
	}
	W = a1
	goto L
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[87])))
	X = a4
	goto b
o:
	v = Q
	goto p
q:
	switch v {
	case 0:
	case 1:
		Z = v
		goto v
	default:
		goto B
	case 3:
		ab = g
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[3]))
	w = bi
	goto r
s:
	m.StepsLeft = b - 1
	Fn5099(m, w, 25387834, c)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		x = w
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = 2
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bn = *(*int32)(unsafe.Add(a, _consts[3]))
	R = bn
	goto x
y:
	m.StepsLeft = b - 1
	Fn5099(m, R, 25252325, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		x = R
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aa = g
	goto D
F:
	m.G0 = c + 32
	m.StepsLeft = b
	return ab
}
func Fn12357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, R, S, T, U, V, d, W, X, Y, Z, aa, ab, ac, ad, o int32
	var p, J, K, C, D, E, F, ae, af, ag, ah, ai, aj, ak, h, al int32
	var am, G, c, q, an, L, ao, ap, aq, ar, as, at, au, av, r, g int32
	var i, j, k, l, n, aw, ax, N, ay, H, az, s, aA, aB, aC, t int32
	var aD, aE, aF, O, aG, aH, I, aI, aJ, aK, aL, P, Q, aM, u, v int32
	var w, x, y, z, A, B, aN, aO, aP, aQ, aR, aS, e, aT, aU, aV int32
	f = 0
	R = m.G1
	if R == 2 {
		goto b
	}
	o = l0
	p = l1
	J = l2
	K = f
	C = f
	D = f
	E = f
	F = f
c:
	ae = m.G1
	if ae == 2 {
		goto d
	}
	h = f
e:
	al = m.G1
	if al == 0 {
		goto f
	}
	c = J
	q = K
g:
	an = m.G1
	L = 0
	if base.B2i32(an == L)|base.B2i32(h == L) != 0 {
		goto h
	}
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	r = o
	g = p
	i = q
	j = C
	k = D
	l = E
	n = F
k:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	H = r
m:
	az = m.G1
	if az != 0 {
		goto n
	}
	s = H + 2
o:
	aA = m.G1
	if aA == 0 {
		goto p
	}
	t = s
q:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
s:
	aF = m.G1
	if aF == 0 {
		goto t
	}
	O = t
u:
	aG = m.G1
	if aG == 0 {
		goto v
	}
	I = O
w:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
y:
	aK = m.G1
	if aK == 0 {
		goto z
	}
A:
	aL = m.G1
	if aL != 0 {
		goto B
	}
	P = 0
C:
	Q = P
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = W
	p = ad
	J = X
	K = Y
	C = Z
	D = aa
	E = ab
	F = ac
	goto c
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = B
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 32
	m.StepsLeft = b
	return 0
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	h = ak
	goto e
f:
	am = m.G0
	G = am - 32
	m.G0 = G
	c = G
	q = G + 4
	goto g
h:
	m.StepsLeft = b - 1
	Fn12373(m, o, p, q)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		u = o
		v = p
		w = q
		x = C
		y = D
		z = E
		A = F
		B = 0
		goto a
	}
	goto i
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = av
	g = 6
	i = aq
	j = ar
	k = as
	l = at
	n = au
	goto k
l:
	m.StepsLeft = b - 1
	ax = Fn12335(m, r, i, j, k, l, n)
	a = m.M
	b = m.StepsLeft
	N = 1
	ay = m.G1
	if ay == N {
		u = r
		v = g
		w = i
		x = j
		y = k
		z = l
		A = n
		B = N
		goto a
	}
	H = ax
	goto m
n:
	s = H
	goto o
p:
	switch s {
	case 0:
	case 1:
		O = s
		goto u
	default:
		goto A
	case 3:
		Q = g
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	t = aC
	goto q
r:
	m.StepsLeft = b - 1
	Fn5099(m, t, 25387834, c)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		u = t
		v = g
		w = i
		x = j
		y = k
		z = l
		A = n
		B = 2
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	I = aH
	goto w
x:
	m.StepsLeft = b - 1
	Fn5099(m, I, 25252325, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		u = I
		v = g
		w = i
		x = j
		y = k
		z = l
		A = n
		B = 3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	P = g
	goto C
E:
	m.G0 = c + 32
	m.StepsLeft = b
	return Q
}
func Fn12456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, at, au, av, aw, h, ax, ay, az, aA, aB, Q, d, l, e, z int32
	var aC, aD, aE, aF, aG, aH, aI, R, aJ, S, T, A, U, i, n, B int32
	var aK, V, j, o, C, aL, W, D, aM, aN, aO, aP, aQ, p, aR, aS int32
	var aT, aU, f, E, F, X, aV, aW, aX, aY, aZ, a0, a1, G, a2, a3 int32
	var Y, c, Z, a4, t, u, a5, aa, ab, a6, a7, q, a8, H, a9, I int32
	var ba, J, v, bb, bc, ac, bd, w, be, bf, ad, ae, af, ag, K, L int32
	var bg, ah, bh, bi, ai, N, bj, aj, ak, al, bk, bl, bm, bn, bo, bp int32
	var r, bq, br, bs, am, bt, g, bu, an, bv, x, ao, ap, aq, bw, O int32
	var bx, by, bz, bA, bB, bC, bD, bE, k, bF, bG, bH int32
	var bI, P, s, bJ, y, ar int64
	as = m.G1
	if as == 2 {
		goto g
	}
	Q = l0
	d = l1
	l = l2
	e = l3
	z = l4
	P = l5
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	R = 0
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	n = Q
	B = l
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	V = B
n:
	j = d
	o = V
	C = e
	s = P
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = m.G1
	W = 0
	if base.B2i32(aL == W)|base.B2i32(R == W) != 0 {
		goto p
	}
	g = C
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	aq = j
s:
	bw = m.G1
	if bw == 0 {
		goto a
	}
	O = aq
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
a:
	by = m.G1
	if by == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 28
	aw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bI = *(*int64)(unsafe.Add(a, uint32(h)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = ax
	d = aB
	l = ay
	e = az
	z = aA
	P = bI
	goto h
w:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = s
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 28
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
	R = aI
	goto j
k:
	if e&1327360 != 0 {
		goto b
	}
	S = 3
	T = e & S
	if T == S {
		goto b
	}
	if T == 0 {
		goto b
	}
	if e&16 == 0 {
		goto x
	}
b:
	*(*int32)(unsafe.Add(a, _consts[49])) = 28
	m.StepsLeft = b
	return -1
x:
	A = 0
	if base.B2i32(l&4 == A)&base.B2i32(l != A) == A {
		goto y
	}
	if d == 0 {
		goto z
	}
	U = d + 24
	if uint32(U) < uint32(d) {
		goto A
	}
	m.StepsLeft = b - 1
	i = Fn12768(m, U)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	n = i + 24
	B = e & 32
	goto l
y:
	*(*int32)(unsafe.Add(a, _consts[49])) = 28
	m.StepsLeft = b
	return -1
z:
	*(*int32)(unsafe.Add(a, _consts[49])) = 28
	m.StepsLeft = b
	return -1
A:
	*(*int32)(unsafe.Add(a, _consts[49])) = 48
	m.StepsLeft = b
	return -1
B:
	*(*int32)(unsafe.Add(a, _consts[49])) = 48
	m.StepsLeft = b
	return -1
m:
	if B != 0 {
		O = d
		goto t
	}
	V = n
	goto n
p:
	D = 0
	aM = m.G1
	if aM == 2 {
		goto C
	}
	f = z
	E = o
	F = j
	y = s
	X = D
D:
	aV = m.G1
	if aV == 2 {
		goto E
	}
	G = D
F:
	a2 = m.G1
	if a2 == 0 {
		goto G
	}
	c = X
	Z = D
H:
	a4 = m.G1
	if a4 == 0 {
		goto I
	}
	t = E
	u = F
J:
	a5 = m.G1
	aa = 0
	if base.B2i32(a5 == aa)|base.B2i32(G == aa) != 0 {
		goto K
	}
	q = u
L:
	a8 = m.G1
	if a8 != 0 {
		goto M
	}
	H = base.B2i32(q == 0)
N:
	a9 = m.G1
	if a9 == 0 {
		goto O
	}
	I = H
P:
	ba = m.G1
	if ba == 0 {
		goto Q
	}
	J = I
	v = q
R:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(G == 1) != 0 {
		goto S
	}
	w = f
T:
	be = m.G1
	if be == 0 {
		goto U
	}
	af = w
	ag = v
V:
	K = af
	L = ag
c:
	bg = m.G1
	if bg == 0 {
		goto W
	}
	ah = K
X:
	bh = m.G1
	if bh != 0 {
		goto Y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ai = bi
Z:
	N = ai
d:
	bj = m.G1
	if bj == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bt = m.G1
	if bt == 1 {
		goto w
	}
	g = am
	goto q
C:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bJ = *(*int64)(unsafe.Add(a, uint32(p)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+20))
	f = aR
	E = aS
	F = aT
	y = bJ
	X = aU
	goto D
f:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = al
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = c
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 24
	am = 0
	goto e
E:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	G = a1
	goto F
G:
	a3 = m.G0
	Y = a3 - 48
	m.G0 = Y
	c = Y
	Z = base.B2i32(0 <= y)
	goto H
I:
	if Z != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = F
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
		t = c + 40
		u = c + 36
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 28
	N = -1
	goto d
K:
	ab = 1
	m.StepsLeft = b - 1
	a6 = Fn12534(m, f, t, ab, y, u)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == ab {
		aj = t
		ak = u
		al = 0
		goto f
	}
	q = a6
	goto L
M:
	H = t
	goto N
O:
	if H != 0 {
		ah = f
		goto X
	}
	I = base.B2i32(q != 76)
	goto P
Q:
	if I != 0 {
		K = f
		L = q
		goto c
	}
	J = c + 8
	v = 76
	goto R
S:
	m.StepsLeft = b - 1
	bc = Fn12530(m, f, J)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bd = m.G1
	if bd == ac {
		aj = J
		ak = v
		al = ac
		goto f
	}
	w = bc
	goto T
U:
	if w != 0 {
		K = w
		L = v
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ad = bf & 2
	if ad != 0 {
		goto ab
	}
	ae = 8
ac:
	af = ad
	ag = ae
	goto V
ab:
	ae = 70
	goto ac
W:
	*(*int32)(unsafe.Add(a, _consts[49])) = L
	N = -1
	goto d
Y:
	ai = ah
	goto Z
aa:
	m.G0 = c + 48
	am = N
	goto e
r:
	if g < 0 {
		goto ad
	}
	if g == 0 {
		goto a
	}
	x = j - g
	ao = o + g
	ap = g
	ar = base.I64_extend_i32_u(g) + s
ae:
	if x != 0 {
		j = x
		o = ao
		C = ap
		s = ar
		goto o
	}
	aq = x
	goto s
ad:
	an = *(*int32)(unsafe.Add(a, _consts[49]))
	bv = base.B2i32(an == 27)
	if an == 27 {
		x = j
		ao = o
		ap = bv
		ar = s
		goto ae
	}
	m.StepsLeft = b
	return -1
u:
	if O == 0 {
		goto a
	}
	base.MemoryFill(m, n, int32(0), O)
	goto a
v:
	m.StepsLeft = b
	return n
}
func Fn12507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, Z, aa, ab, ac, ad, g, ae, af, ag, ah, ai, p, j, k, w int32
	var x, aj, ak, al, am, an, ao, ap, y, aq, ar, z, b, q, A, as int32
	var at, B, C, D, E, au, d, F, av, l, r, s, t, aw, G, H int32
	var ax, ay, I, az, aA, J, K, u, aB, aC, aD, aE, aF, aG, aH, h int32
	var aI, aJ, aK int32
	var e, i, f, L, aL, N, aM, aN, O, P, Q, v, R, S, T, U int64
	var V, W, X, Y, n int64
	o = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	p = l0
	j = l1
	k = l2
	w = l3
	x = o
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	y = o
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	b = w
	q = x
	A = o
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	l = p
	r = j
	s = k
	t = q
l:
	aw = m.G1
	G = 0
	if base.B2i32(aw == G)|base.B2i32(y == G) != 0 {
		goto m
	}
	I = l
n:
	az = m.G1
	if az == 0 {
		goto o
	}
	K = t
p:
	u = K
b:
	aB = m.G1
	if aB == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = ae
	j = af
	k = ag
	w = ah
	x = ai
	goto f
r:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 20
	m.StepsLeft = c
	return 0
g:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	y = ap
	goto h
i:
	ar = m.G0
	z = ar - 112
	m.G0 = z
	b = z
	q = 28
	A = base.B2i32(1 < uint32(j))
	goto j
k:
	if A != 0 {
		u = q
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(j)
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	B = 28
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 999999999 < uint32(C) {
		u = B
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(k)))
	if i < 0 {
		n = 0
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	f = 0
	L = 1000000000
	E = b + 20
	au = m.G0
	d = au - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if i|int64(-9223372036854775807-1) == f {
		goto c
	}
	if uint64(i) < 2 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn12794(m, d+16, -1, 9223372036854775807, L, f)
	a = m.M
	c = m.StepsLeft
	aL = *(*int64)(unsafe.Add(a, uint32(d)+16))
	N = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if N == f {
		goto s
	}
	F = base.B2i32(uint64(N) < uint64(f))
t:
	if F != 0 {
		goto c
	}
d:
	m.StepsLeft = c - 1
	Fn12792(m, d, L, f, i, f)
	a = m.M
	c = m.StepsLeft
	aM = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	m.G0 = d + 48
	O = -1
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = 0
	Q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = P - Q&1
	if av|base.B2i32(v^Q != P) != 0 {
		n = O
		goto a
	}
	if v < 0 {
		n = O
		goto a
	}
	R = -1
	S = *(*int64)(unsafe.Add(a, uint32(b)))
	T = S + base.I64_extend_i32_u(C)
	U = 0
	V = v + base.I64_extend_i32_u(base.B2i32(uint64(T) < uint64(S)))
	W = U - V&1
	if W < U {
		goto u
	}
	X = T
v:
	if V^W != 0 {
		goto w
	}
	Y = X
x:
	n = Y
a:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	l = b - -64
	r = b + 24
	s = b + 60
	t = B
	goto l
c:
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	goto d
s:
	F = base.B2i32(uint64(aL) < uint64(i))
	goto t
u:
	X = R
	goto v
w:
	Y = R
	goto x
m:
	H = 1
	m.StepsLeft = c - 1
	ax = Fn12555(m, l, r, H, s)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == H {
		goto r
	}
	I = ax
	goto n
o:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (aA|I)&65535 != 0 {
		goto y
	}
	J = 0
z:
	K = J
	goto p
y:
	J = 58
	goto z
q:
	m.G0 = b + 112
	m.StepsLeft = c
	return u
}
