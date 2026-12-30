package p140

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p130"
	"math"
	"unsafe"
)

func Fn98(m *base.Module, l0 int32) int32 {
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
	ag = base.B2i32(o == 25588688)
	if o == 25588688 {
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
	Fn5081(m, f, 25588688)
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
	s = 25404089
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
	bl = Fn9509(m, T, s, S, ao)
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
	bY = Fn4616(m)
	a = m.M
	b = m.StepsLeft
	aa = bX
	ab = bY
	goto ad
ae:
	m.StepsLeft = b - 1
	b0 = Fn9478(m, aa, x, Z, ab)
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
	Fn5082(m, p, 25217170)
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
func Fn191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn193(m, r, K, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 181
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
	y = 183
	z = u
	A = 184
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
	V = Fn11098(m)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	C = V
	D = B
	goto y
z:
	m.StepsLeft = d - 1
	a0 = Fn5258(m, C, y, z, A, o)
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
func Fn192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn193(m, r, K, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 182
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
	y = 183
	z = u
	A = 184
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
	V = Fn11098(m)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	C = V
	D = B
	goto y
z:
	m.StepsLeft = d - 1
	a0 = Fn5258(m, C, y, z, A, o)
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
func Fn369(m *base.Module, l0 int32) int32 {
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
	if z == 25600644 {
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
	Fn5081(m, j, 25600644)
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
	bZ = Fn486(m, c)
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
	Fn484(m, R, at, e+12, e+8, e+ar)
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
	bF = Fn479(m, g)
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
	Fn480(m, r, F, G)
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
	Fn5082(m, s, 25261287)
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
func Fn410(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = R
	aE = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	aF = Fn10786(m, aE)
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
	aI = Fn412(m, d, c)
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
	aL = Fn4194(m, u, d, c)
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
	aP = Fn11038(m, k)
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
	aS = Fn398(m, k, W)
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
	aV = Fn412(m, f, c)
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
	aY = Fn4194(m, w, f, c)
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
	ab = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ab
	a4 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	ac = Fn10810(m, a4)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto J
	}
	ad = 0
K:
	m.G0 = E + 16
	m.StepsLeft = b - 1
	a7 = Fn9959(m, ad)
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
	bs = Fn5252(m)
	a = m.M
	b = m.StepsLeft
	N = bs
	goto Q
R:
	m.StepsLeft = b - 1
	bu = Fn4875(m, y, I, J, K, L, N)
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
func Fn411(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = R
	aD = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	aE = Fn10786(m, aD)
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
	aH = Fn412(m, d, c)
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
	aK = Fn4194(m, u, d, c)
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
	aO = Fn11038(m, k)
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
	aR = Fn398(m, k, -1)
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
	aU = Fn412(m, f, c)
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
	aX = Fn4194(m, w, f, c)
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
	aa = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aa
	a3 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	ab = Fn10810(m, a3)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto J
	}
	ac = 0
K:
	m.G0 = E + 16
	m.StepsLeft = b - 1
	a6 = Fn9959(m, ac)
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
	br = Fn5252(m)
	a = m.M
	b = m.StepsLeft
	N = br
	goto Q
R:
	m.StepsLeft = b - 1
	bt = Fn4875(m, y, I, J, K, L, N)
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
func Fn487(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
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
	if base.F64_gt(l1, C) == 0 {
		goto y
	}
	aQ = C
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
	aP = base.F64_floor(base.F64_div(base.F64_add(C, float64(-1.86721625e+06)), float64(36524.25)))
	aQ = base.F64_sub(base.F64_add(aP, base.F64_convert_i32_s(s+1)), base.F64_floor(base.F64_mul(aP, float64(0.25))))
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
	Fn491(m, e, t, I, l1, l, F)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn484(m, be, l1, f+4, u, v)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(ak*52)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 306 + ao + a6 - G + G>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
U:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn484(m, h+ba+1, l1, f+4, u, v)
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
	a9 = Fn508(m, e, t, H^31, l1, f+12, f+8, l, F)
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
	Fn491(m, c, x, O, l1, p, K)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn484(m, bz, l1, g+4, y, z)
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
	br = *(*int32)(unsafe.Add(a, uint32(az*52)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(p))) = 306 + aD + br - L + L>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
au:
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn484(m, j+bv+1, l1, g+4, y, z)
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
	bu = Fn508(m, c, x, N^31, l1, g+12, g+8, p, K)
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
func Fn780(m *base.Module, l0 int32) int32 {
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
		l = 28506244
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
	L = 28507740
R:
	l = L
	goto b
P:
	l = 28506240
	goto b
O:
	l = 28506236
	goto b
Q:
	L = 28506172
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
	av = Fn786(m, z)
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
	if B == 25612912 {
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
	Fn5081(m, A, 25612912)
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
	Fn5082(m, c, 25175997)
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
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	J = aP
	goto G
H:
	m.StepsLeft = b - 1
	Fn5041(m, J, 25347013, 0)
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
func Fn979(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9522(m, e)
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
	Fn5185(m, e)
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
		cj = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn5041(m, y, 25238166, aE)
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
	Fn10151(m)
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
	cq = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = cq
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5041(m, Q, 27750416, 0)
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
	c1 = Fn12423(m, A, 3, aO)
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
	c6 = Fn12423(m, A, 4, f)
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
	da = Fn5307(m)
	a = m.M
	b = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(n+24)))
	X = dc
	C = db
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5176(m, 25242719, C, X)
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
	dt = Fn6289(m, p)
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
	dw = Fn12423(m, d, 3, 0)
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
	dA = Fn12423(m, d, 4, r)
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
	dU = Fn5173(m, F)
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
	Fn5215(m, ak)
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
	er = Fn5173(m, G)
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
	Fn5215(m, am)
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
func Fn1160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	ad = Fn7371(m, k, 108, 24, 4)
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
	am = Fn7371(m, n, 35, 40, 4)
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
func Fn1287(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = 25738944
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
	bs = Fn4562(m, D)
	a = m.M
	b = m.StepsLeft
	E = bs
	F = br
	goto aa
ab:
	m.StepsLeft = b - 1
	bu = Fn9509(m, F, j, C, E)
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
	o = 25738992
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
	b3 = Fn4562(m, J)
	a = m.M
	b = m.StepsLeft
	K = b3
	L = b2
	goto ak
al:
	m.StepsLeft = b - 1
	b5 = Fn9509(m, L, o, I, K)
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
	s = 25739040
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
	cE = Fn4562(m, Q)
	a = m.M
	b = m.StepsLeft
	R = cE
	S = cD
	goto au
av:
	m.StepsLeft = b - 1
	cG = Fn9509(m, S, s, P, R)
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
	w = 25739088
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
	df = Fn4562(m, W)
	a = m.M
	b = m.StepsLeft
	X = df
	Y = de
	goto aE
aF:
	m.StepsLeft = b - 1
	dh = Fn9509(m, Y, w, V, X)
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
	A = 25271773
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
	dQ = Fn4562(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = dQ
	ae = dP
	goto aO
aP:
	m.StepsLeft = b - 1
	dS = Fn9509(m, ae, A, ab, ad)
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
	d7 = Fn1289(m, ag, g)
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
func Fn1288(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aq, ar, as, at, au, f, av, aw, ax, ay, az, aA, d, g, Z int32
	var r, aa, s, aB, aC, aD, aE, aF, aG, aH, t, aI, aJ, ab, u, e int32
	var aK, ac, v, ad, w, F, aL, ae, G, aM, aN, aO, aP, aQ, k, aR int32
	var aS, aT, aU, aV, x, y, l, af, H, aW, aX, aY, aZ, a0, a1, a2 int32
	var z, a3, a4, I, n, a5, ag, a6, a7, A, a8, a9, ba, o, B, bb int32
	var ah, bc, bd, ai, be, J, bf, K, bg, bh, aj, bi, bj, bk, L, N int32
	var O, P, bl, bm, bn, bo, bp, bq, p, br, bs, bt, bu, C, D, bv int32
	var bw, ak, c, E, bx, by, al, bz, bA, bB, am, bC, bD, h, q, Q int32
	var bE, an, R, bF, bG, bH, S, bI, bJ, ao, T, ap, bK, bL, U, V int32
	var W, X, Y, bM, bN, bO, bP, bQ, bR, i, bS, bT, bU int32
	_ = bi
	j = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	g = l1
	Z = j
	r = j
	aa = j
	s = j
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	t = j
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	u = Z
	e = aa
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	w = u
	F = r
m:
	aL = m.G1
	ae = 0
	if base.B2i32(aL == ae)|base.B2i32(t == ae) != 0 {
		goto n
	}
o:
	C = w
	D = F
a:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	c = C
	E = D
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
s:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(t == 1) != 0 {
		goto t
	}
u:
	bA = m.G1
	if bA == 0 {
		goto d
	}
v:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	h = d
	q = E
	Q = s
x:
	bE = m.G1
	if bE == 0 {
		goto y
	}
	R = Q
z:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(t == 2) != 0 {
		goto A
	}
	S = q
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	ao = h
D:
	T = ao
	ap = S
E:
	bK = m.G1
	if bK == 0 {
		goto F
	}
d:
	bL = m.G1
	if bL == 0 {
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
	r = ax
	aa = ay
	s = az
	goto g
b:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = Y
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = X
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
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
	t = aH
	goto i
j:
	aJ = m.G0
	ab = aJ - 32
	m.G0 = ab
	u = base.B2i32(uint32(g) < 3904)
	e = ab
	goto k
l:
	if u != 0 {
		C = u
		D = r
		goto a
	}
	ac = g & 14
	if ac != 0 {
		C = ac
		D = r
		goto a
	}
	v = int32(uint32(g)>>4) - 243
	ad = base.B2i32(9 < uint32(v))
	if 9 < uint32(v) {
		C = v
		D = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	w = e + 16
	F = ad
	goto m
n:
	G = 0
	aM = m.G1
	if aM == 2 {
		goto I
	}
	x = d
	y = 25216458
	l = w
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
	n = af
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
	o = l
	B = H
R:
	bb = m.G1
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
	bu = m.G1
	if bu == 1 {
		U = d
		V = w
		W = F
		X = s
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
	x = aR
	y = aV
	l = aS
	af = aT
	H = aU
	goto J
c:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = P
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = O
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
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
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l
	n = I
	goto N
O:
	m.StepsLeft = b - 1
	a6 = Fn9370(m, y, l)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		L = y
		N = l
		O = H
		P = 0
		goto c
	}
	A = a6
	goto P
Q:
	m.StepsLeft = b - 1
	a9 = Fn1344(m, x)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, _consts[4]))
	o = ba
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
	J = o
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
	bd = Fn9951(m, 25213011, 13)
	a = m.M
	b = m.StepsLeft
	ai = 1
	be = m.G1
	if be == ai {
		L = A
		N = o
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
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	goto X
Y:
	aj = 1
	m.StepsLeft = b - 1
	bi = Fn10839(m, B, K, aj, n)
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
	m.StepsLeft = b - 1
	Fn1295(m, x)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + 16
	goto e
p:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+128))
	ak = *(*int32)(unsafe.Add(a, uint32(bw)))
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
	Fn7947(m, d, 25354603, e)
	a = m.M
	b = m.StepsLeft
	al = 1
	bz = m.G1
	if bz == al {
		U = d
		V = c
		W = E
		X = s
		Y = al
		goto b
	}
	goto u
w:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	h = am
	q = bD
	Q = base.B2i32(am != bC)
	goto x
y:
	if Q != 0 {
		T = h
		ap = q
		goto E
	}
	an = h << 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	R = an
	goto z
A:
	m.StepsLeft = b - 1
	bG = Fn5803(m, q, R, 4, h)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		U = h
		V = c
		W = q
		X = R
		Y = 2
		goto b
	}
	S = bG
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = bJ
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T + 1
	*(*int32)(unsafe.Add(a, uint32(ap+T<<2))) = g
	goto d
G:
	m.G0 = e + 32
	goto H
}
func Fn1414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aV, aW, aX, aY, aZ, q, a0, a1, a2, a3, a4, ad, K, d, w int32
	var g, a5, a6, a7, a8, a9, ba, bb, e, bc, bd, x, y, z, be, ae int32
	var L, bf, bg, bh, bi, bj, af, bk, bl, A, ag, bm, bn, bo, bp, bq int32
	var br, bs, ah, bt, ai, h, aj, bu, bv, bw, ak, bx, by, N, bz, al int32
	var bA, bB, bC, bD, bE, bF, bG, am, bH, bI, bJ, an, bK, ao, bL, B int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, C, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, ap, aq, b3, b4, ar, b5, b6, b7, b8, b9, ca, as, cb, cc int32
	var cd, ce, cf, at, au, cg, av, r, ch, ci, f, cj, ck, cl, c, cm int32
	var aw, cn, co, cp, cq, cr, O, cs, ct, cu, P, Q, R, cv, cw, cx int32
	var cy, cz, cA, cB, cC, ax, cD, cE, ay, cF, cG, cH, cI, cJ, cK, cL int32
	var S, cM, cN, cO, az, cP, i, cQ, T, cR, cS, cT, cU, cV, U, cW int32
	var cX, cY, s, aA, aB, cZ, c0, c1, c2, c3, c4, c5, V, c6, c7, c8 int32
	var c9, D, E, W, da, aC, db, dc, t, dd, de, df, aD, aE, dg, dh int32
	var aF, di, dj, aG, aH, dk, dl, dm, dn, do, dp, X, dq, dr, ds, aI int32
	var dt, F, du, dv, dw, dx, dy, G, dz, dA, Y, dB, dC, dD, dE, dF int32
	var Z, dG, dH, dI, u, aJ, aK, dJ, dK, dL, dM, dN, dO, dP, aL, dQ int32
	var aM, dR, H, I, dS, aN, aa, dT, dU, j, dV, ab, aO, dW, aP, aQ int32
	var dX, dY, dZ, d0, d1, d2, ac, d3, d4, d5, aR, d6, aS, aT, aU, d7 int32
	var k, l, n, o, p, d8, d9, ea, eb, ec, ed, v, ee, ef, eg int32
	_, _ = dh, dv
	J = 0
	aV = m.G1
	if aV == 2 {
		goto i
	}
	ad = l0
	K = l1
	d = l2
	w = J
	g = J
j:
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	e = J
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	y = ad
	z = K
n:
	be = m.G1
	ae = 0
	if base.B2i32(be == ae)|base.B2i32(e == ae) != 0 {
		goto o
	}
	ao = z
p:
	bL = m.G1
	if bL != 0 {
		goto q
	}
	B = base.B2i32(d&1 == 0)
r:
	bM = m.G1
	if B|bM != 0 {
		goto s
	}
	r = d >> 1
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	f = w
v:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	c = d
x:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
	i = r
z:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 4) != 0 {
		goto A
	}
	F = g
B:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(e == 5) != 0 {
		goto C
	}
D:
	dx = m.G1
	if dx == 0 {
		goto E
	}
	G = c
F:
	dz = m.G1
	if dz|G != 0 {
		goto G
	}
	aT = 1
	aU = i<<(uint(aT)%32) | aT
H:
	d7 = m.G1
	if d7 == 0 {
		goto I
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
	q = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ad = a0
	K = a4
	d = a1
	w = a2
	g = a3
	goto j
a:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = p
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = o
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 20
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
	e = bb
	goto l
m:
	bd = m.G0
	x = bd - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = K
	y = x
	z = x + 12
	goto n
o:
	L = 0
	bf = m.G1
	if bf == 2 {
		goto J
	}
	A = z
	ag = L
K:
	bm = m.G1
	if bm == 2 {
		goto L
	}
	ah = L
M:
	bt = m.G1
	if bt == 0 {
		goto N
	}
	h = ag
	aj = L
O:
	bu = m.G1
	if bu == 0 {
		goto P
	}
Q:
	bw = m.G1
	ak = 0
	if base.B2i32(bw == ak)|base.B2i32(ah == ak) != 0 {
		goto R
	}
	N = h
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
U:
	al = N
V:
	bA = m.G1
	if bA == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bK = m.G1
	if bK == 1 {
		k = z
		l = d
		n = w
		o = g
		p = 0
		goto a
	}
	ao = an
	goto p
J:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 8
	bj = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(af)))
	bl = *(*int32)(unsafe.Add(a, uint32(af)+4))
	A = bk
	ag = bl
	goto K
X:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(am))) = A
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = h
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
	an = 0
	goto b
L:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ah = bs
	goto M
N:
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	h = ai
	aj = base.B2i32(ai == 0)
	goto O
P:
	if aj != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if bv&31 == 5 {
		al = h
		goto V
	}
c:
	goto Q
R:
	m.StepsLeft = b - 1
	bx = Fn7627(m, h, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto X
	}
	N = bx
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(A))) = N
	goto U
W:
	an = al
	goto b
q:
	B = ao
	goto r
s:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 1) != 0 {
		goto Y
	}
	av = B
Z:
	r = av
	goto t
Y:
	bO = m.G1
	if bO == 2 {
		goto aa
	}
	C = d
ab:
	bV = m.G1
	bW = m.G1
	if bW == 2 {
		goto ac
	}
	ap = 0
ad:
	if base.B2i32(bV == 0)|base.B2i32(ap == 0) != 0 {
		goto ae
	}
	ar = C
af:
	b5 = m.G1
	if b5 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	au = 1
	cg = m.G1
	if cg == au {
		k = B
		l = d
		n = w
		o = g
		p = au
		goto a
	}
	av = at
	goto Z
aa:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	C = bU
	goto ab
ah:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aq
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + as
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = C
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + as
	at = 0
	goto d
ac:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ap = b2
	goto ad
ae:
	aq = 0
	m.StepsLeft = b - 1
	b3 = Fn7438(m, C, aq)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ah
	}
	ar = b3
	goto af
ag:
	at = ar
	goto d
u:
	ci = *(*int32)(unsafe.Add(a, uint32(y)+12))
	f = ci
	goto v
w:
	m.StepsLeft = b - 1
	ck = Fn7756(m, 0, f)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		k = r
		l = d
		n = f
		o = g
		p = 2
		goto a
	}
	c = ck
	goto x
y:
	aw = 0
	cn = m.G1
	if cn == 2 {
		goto ai
	}
	P = aw
	Q = c
	R = r
aj:
	cv = m.G1
	cw = m.G1
	if cw == 2 {
		goto ak
	}
	ax = aw
al:
	if base.B2i32(cv == 0)|base.B2i32(ax == 0) != 0 {
		goto am
	}
	ay = P
an:
	cF = m.G1
	if cF == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		k = r
		l = c
		n = f
		o = g
		p = 3
		goto a
	}
	i = az
	goto z
ai:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(O)))
	ct = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = cs
	Q = ct
	R = cu
	goto aj
ap:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(S))) = P
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	az = 0
	goto e
ak:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	ax = cC
	goto al
am:
	m.StepsLeft = b - 1
	cD = Fn1315(m, Q, R)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto ap
	}
	ay = cD
	goto an
ao:
	az = ay
	goto e
A:
	T = 0
	cR = m.G1
	if cR == 2 {
		goto aq
	}
	s = c
	aA = T
	aB = T
ar:
	cZ = m.G1
	if cZ == 2 {
		goto as
	}
	V = T
at:
	c6 = m.G1
	if c6 == 0 {
		goto au
	}
	D = s
	E = aA
	W = aB
av:
	da = m.G1
	aC = 0
	if base.B2i32(da == aC)|base.B2i32(V == aC) != 0 {
		goto aw
	}
	t = D
ax:
	dd = m.G1
	de = m.G1
	if de != 0 {
		goto ay
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	aD = df & 48
az:
	if aD != 0 {
		goto aA
	}
	aE = 1
aB:
	if aE != 0 {
		goto aC
	}
aD:
	dj = m.G1
	if dj == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dt = m.G1
	if dt == 1 {
		k = i
		l = c
		n = f
		o = g
		p = 4
		goto a
	}
	F = aI
	goto B
aq:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(U)))
	cX = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	s = cW
	aA = cY
	aB = cX
	goto ar
g:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = aH
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aG
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	aI = 0
	goto f
as:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	V = c5
	goto at
au:
	c7 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	c8 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	D = c9
	E = c7
	W = c8
	goto av
aw:
	m.StepsLeft = b - 1
	db = Fn9670(m, E, W, D)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		aG = D
		aH = 0
		goto g
	}
	t = db
	goto ax
ay:
	aD = E
	goto az
aA:
	aE = dd
	goto aB
aC:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(V == 1) != 0 {
		goto aF
	}
aG:
	goto aD
aF:
	m.StepsLeft = b - 1
	dh = Fn9498(m, t)
	a = m.M
	b = m.StepsLeft
	aF = 1
	di = m.G1
	if di == aF {
		aG = t
		aH = aF
		goto g
	}
	goto aG
aE:
	aI = t
	goto f
C:
	m.StepsLeft = b - 1
	dv = Fn9564(m, f, F)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		k = i
		l = c
		n = f
		o = F
		p = 5
		goto a
	}
	goto D
E:
	if c != 0 {
		goto aH
	}
aI:
	G = base.B2i32(i+1073741824 < 0)
	goto F
aH:
	dy = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	Fn5708(m, dy)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5708(m, c)
	a = m.M
	b = m.StepsLeft
	goto aI
G:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 6) != 0 {
		goto aJ
	}
	aS = G
aK:
	aU = aS
	goto H
aJ:
	Y = 0
	dB = m.G1
	if dB == 2 {
		goto aL
	}
	u = i
	aJ = Y
	aK = Y
aM:
	dJ = m.G1
	if dJ == 2 {
		goto aN
	}
	aL = Y
aO:
	dQ = m.G1
	if dQ == 0 {
		goto aP
	}
	H = aJ
	I = aK
aQ:
	dS = m.G1
	aN = 0
	if base.B2i32(dS == aN)|base.B2i32(aL == aN) != 0 {
		goto aR
	}
	j = H
aS:
	dV = m.G1
	if dV == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d6 = m.G1
	if d6 == 1 {
		k = i
		l = G
		n = f
		o = F
		p = 6
		goto a
	}
	aS = aR
	goto aK
aL:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 12
	dF = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(Z)))
	dH = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	u = dG
	aJ = dH
	aK = dI
	goto aM
aU:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = u
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = I
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	aR = 0
	goto h
aN:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aL = dP
	goto aO
aP:
	aM = u >> 31
	dR = *(*int32)(unsafe.Add(a, _consts[5]))
	H = dR
	I = aM ^ u - aM
	goto aQ
aR:
	aa = 1
	m.StepsLeft = b - 1
	dT = Fn4179(m, H, aa, aa)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == aa {
		goto aU
	}
	j = dT
	goto aS
aT:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab&16384 != 0 {
		goto aV
	}
	dW = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = I
	aP = ab
	aQ = 1
aW:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = aQ
	if u < 0 {
		goto aX
	}
aY:
	aR = j
	goto h
aV:
	aO = ab&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	aP = aO
	aQ = I
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(j))) = aP & -8193
	goto aY
I:
	m.G0 = y + 16
	m.StepsLeft = b
	return aU
}
func Fn1433(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 25169237
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25369579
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
	ab = Fn12694(m, v)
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
	aa = Fn12700(m, j, v)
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
func Fn1446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, d, u, ax, S, T, ay, v, U, B, V, az, C, W, D, X int32
	var E, aA, aB, s, aC, aD, Y, aE, aF, F, aG, aH, G, Z, aI, e int32
	var c, aa, w, g, n, H, x, o, aJ, I, ab, J, aK, aL, h, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, i, y, K, L, ac, aU, aV, aW, ad int32
	var ae, af, aX, ag, aY, f, aZ, j, p, N, z, q, a0, O, ah, P int32
	var a1, a2, k, a3, a4, a5, a6, a7, a8, a9, ba, l, A, Q, R, ai int32
	var bb, bc, bd, aj, ak, al, be, am, bf, an, ao, ap, bg, bh, aq, ar int32
	var as, at, bi, bj, au, r, bk, bl, t int32
	var av, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	aw = m.G0
	d = aw - 32
	m.G0 = d
	u = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ax != 0 {
		t = u
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l1 <= S {
		t = u
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if T == ay {
		goto f
	}
	G = T
	Z = S
g:
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = G + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = l1
	av = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = av
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = bm
	aI = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aI
	e = l0 + 140
	c = l0 + 148
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if l2 == -1 {
		goto h
	}
	if w == aa {
		goto i
	}
	an = w
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ap = 40
	bg = base.I32_div_s(an-ao, ap)
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aq = l2 - bh
	ar = (bg - aq) * ap
	if ar != 0 {
		goto k
	}
l:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	au = 40
	r = bi + (l2-bj)*au
	br = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = bu
	bk = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = bk
	*(*int32)(unsafe.Add(a, uint32(r))) = l3
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bl + au
	t = u
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return t
b:
	t = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
f:
	v = l0 + 160
	U = l0 + 168
	B = l0 + 164
	V = 0
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	W = az - C
	if 1073741822 < W {
		F = V
		goto c
	}
	D = 1
	X = W << (uint(D) % 32)
	if uint32(X) <= uint32(D) {
		goto n
	}
	E = X
o:
	if C != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aB = Fn12694(m, E)
	a = m.M
	b = m.StepsLeft
	s = aB
q:
	if s == 0 {
		F = V
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s + (aC - aD)
	Y = 1
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(B))) = s + (aE-aF)<<(uint(Y)%32)
	*(*int32)(unsafe.Add(a, uint32(v))) = s
	F = Y
c:
	if F == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	G = aH
	Z = aG
	goto g
n:
	E = D
	goto o
p:
	m.StepsLeft = b - 1
	aA = Fn12700(m, C, E)
	a = m.M
	b = m.StepsLeft
	s = aA
	goto q
h:
	if w == aa {
		goto r
	}
	f = w
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 40
	*(*int32)(unsafe.Add(a, uint32(f))) = l3
	bn = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = bq
	aZ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aZ
	t = u
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
r:
	g = l0 + 136
	n = l0 + 144
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != aJ {
		i = H
		y = o
		K = x
		goto d
	}
	if H != x {
		i = H
		y = o
		K = x
		goto d
	}
	I = 1
	ab = (x - o) << (uint(I) % 32)
	if uint32(ab) <= uint32(I) {
		goto u
	}
	J = ab
v:
	if o != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aL = Fn12694(m, J)
	a = m.M
	b = m.StepsLeft
	h = aL
x:
	if h == 0 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(n))) = h + (aM - aN)
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h + (aO - aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h + (aQ-aR)<<1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	i = aS
	y = h
	K = aT
d:
	if i == K {
		goto z
	}
A:
	ag = 1
B:
	if ag == 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	f = aY
	goto s
u:
	J = I
	goto v
w:
	m.StepsLeft = b - 1
	aK = Fn12700(m, o, J)
	a = m.M
	b = m.StepsLeft
	h = aK
	goto x
y:
	ag = 0
	goto B
z:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if i == L {
		goto C
	}
	ac = i - L
	if ac != 0 {
		goto D
	}
E:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = aV
	ae = aU
	af = aW
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = af - ad + ae
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	goto A
C:
	ad = i
	ae = y
	af = i
	goto F
D:
	base.MemoryCopy(m, y, L, ac)
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
i:
	j = l0 + 136
	p = l0 + 144
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != a0 {
		l = N
		A = q
		Q = z
		goto e
	}
	if N != z {
		l = N
		A = q
		Q = z
		goto e
	}
	O = 1
	ah = (z - q) << (uint(O) % 32)
	if uint32(ah) <= uint32(O) {
		goto H
	}
	P = ah
I:
	if q != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	a2 = Fn12694(m, P)
	a = m.M
	b = m.StepsLeft
	k = a2
K:
	if k == 0 {
		goto L
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(p))) = k + (a3 - a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + (a5 - a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k + (a7-a8)<<1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	l = a9
	A = k
	Q = ba
e:
	if l == Q {
		goto M
	}
N:
	am = 1
O:
	if am == 0 {
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	an = bf
	goto j
H:
	P = O
	goto I
J:
	m.StepsLeft = b - 1
	a1 = Fn12700(m, q, P)
	a = m.M
	b = m.StepsLeft
	k = a1
	goto K
L:
	am = 0
	goto O
M:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if l == R {
		goto P
	}
	ai = l - R
	if ai != 0 {
		goto Q
	}
R:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = bc
	ak = bb
	al = bd
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = al - aj + ak
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	goto N
P:
	aj = l
	ak = A
	al = l
	goto S
Q:
	base.MemoryCopy(m, A, R, ai)
	goto R
k:
	as = 40
	at = ao + aq*as
	base.MemoryCopy(m, at+as, at, ar)
	goto l
}
func Fn2065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if w == 27706004 {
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
	Fn5081(m, e, 27706004)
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
	Fn5082(m, c, 25167228)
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
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	q = au
	goto w
x:
	m.StepsLeft = b - 1
	Fn5041(m, q, 25186440, 0)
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
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	B = az
	goto C
D:
	m.StepsLeft = b - 1
	Fn5041(m, B, 25362701, k)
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
func Fn2081(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aE, aF, aG, aH, aI, v, aJ, aK, aL, aM, c, Z, n, w, aN int32
	var aO, aP, aQ, aR, aS, aT, e, aU, aV, x, aW, aa, aX, aY, aZ, y int32
	var a0, ab, a1, a2, ac, o, z, a3, A, ad, ae, l, f, af, a4, a5 int32
	var B, a6, a7, a8, a9, C, ba, bb, bc, D, ag, ah, ai, O, p, P int32
	var bd, aj, be, E, q, bf, F, bg, bh, bi, bj, bk, r, bl, bm, bn int32
	var bo, bp, G, H, ak, al, am, bq, br, bs, bt, bu, bv, bw, an, bx int32
	var by, ao, Q, d, bz, R, ap, S, aq, ar, bA, s, as, bB, T, U int32
	var bC, bD, V, at, au, bE, W, av, aw, ax, ay, az, I, X, aA, aB int32
	var bF, bG, J, K, bH, aC, bI, bJ, aD, bK, bL, bM, bN, bO, bP, bQ int32
	var t, bR, bS, bT, bU, bV, bW, L, bX, bY, bZ, b0, Y, b1, b2, g int32
	var h, i, j, k, b3, b4, b5, b6, b7, b8, N, b9, ca, cb int32
	u = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	c = l0
	Z = u
	n = u
	w = u
h:
	aN = m.G1
	if aN == 2 {
		goto i
	}
	e = u
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	x = Z
l:
	aW = m.G1
	aa = 0
	if base.B2i32(aW == aa)|base.B2i32(e == aa) != 0 {
		goto m
	}
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	y = x
p:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	o = y
	z = w
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	ae = n
	l = z
v:
	f = o
	af = ae
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
	B = af
y:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	C = B
C:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
E:
	bc = m.G1
	if bc == 0 {
		goto F
	}
	ah = f
	ai = C
G:
	O = ah
	p = ai
	P = l
b:
	bd = m.G1
	if bd == 0 {
		goto H
	}
	E = O
	q = P
I:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bV = m.G1
	if bV == 0 {
		goto L
	}
	L = E
M:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bZ = m.G1
	if bZ == 0 {
		goto P
	}
	Y = c
Q:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
c:
	m.StepsLeft = b
	return
g:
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
	c = aJ
	Z = aK
	n = aM
	w = aL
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
	N = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = i
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	m.StepsLeft = b
	return
i:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	e = aT
	goto j
k:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+356))
	x = aV
	goto l
m:
	m.StepsLeft = b - 1
	Fn5674(m, x)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		g = c
		h = x
		i = n
		j = w
		k = 0
		goto a
	}
	goto n
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+360))
	y = aZ
	goto p
q:
	m.StepsLeft = b - 1
	Fn5674(m, y)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a1 = m.G1
	if a1 == ab {
		g = c
		h = y
		i = n
		j = w
		k = ab
		goto a
	}
	goto r
s:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+92))
	o = ac
	z = base.B2i32(ac == 0)
	goto t
u:
	if z != 0 {
		O = o
		p = n
		P = z
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ad = base.B2i32(A == 0)
	if A == 0 {
		O = o
		p = ad
		P = A
		goto b
	}
	ae = ad
	l = A<<4 + o
	goto v
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	B = a5
	goto y
z:
	m.StepsLeft = b - 1
	Fn5674(m, B)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		g = c
		h = f
		i = B
		j = l
		k = 2
		goto a
	}
	goto A
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	C = a9
	goto C
D:
	m.StepsLeft = b - 1
	Fn5674(m, C)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		g = c
		h = f
		i = C
		j = l
		k = 3
		goto a
	}
	goto E
F:
	D = f + 16
	ag = base.B2i32(uint32(D) < uint32(l))
	if uint32(D) < uint32(l) {
		f = D
		af = ag
		goto w
	}
	ah = D
	ai = ag
	goto G
H:
	aj = c + 100
	be = *(*int32)(unsafe.Add(a, uint32(c)+96))
	E = aj
	q = aj + be<<2
	goto I
J:
	F = 0
	bg = m.G1
	if bg == 2 {
		goto S
	}
	G = E
	H = q
	ak = F
	al = F
	am = F
T:
	bq = m.G1
	if bq == 2 {
		goto U
	}
	an = F
V:
	bx = m.G1
	if bx == 0 {
		goto W
	}
	Q = al
	d = am
X:
	bz = m.G1
	if bz == 0 {
		goto Y
	}
	ax = H
	ay = ak
	az = Q
Z:
	I = G
	X = ax
	aA = ay
	aB = az
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = m.G1
	if bF == 0 {
		goto ab
	}
	J = aA
	K = aB
ac:
	bH = m.G1
	aC = 0
	if base.B2i32(bH == aC)|base.B2i32(an == aC) != 0 {
		goto ad
	}
ae:
	bJ = m.G1
	if bJ == 0 {
		goto af
	}
d:
	bK = m.G1
	if bK == 0 {
		goto ag
	}
e:
	bU = m.G1
	if bU == 1 {
		g = c
		h = E
		i = p
		j = q
		k = 4
		goto a
	}
	goto K
S:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(r)+16))
	G = bl
	H = bm
	ak = bn
	al = bp
	am = bo
	goto T
ah:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = K
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	goto e
U:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	an = bw
	goto V
W:
	by = m.G0
	ao = by - 16
	m.G0 = ao
	Q = base.B2i32(uint32(H) <= uint32(G))
	d = ao
	goto X
Y:
	if Q != 0 {
		goto d
	}
	R = 0
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	if ap == R {
		goto ai
	}
	s = ap
aj:
	as = s + 156
	if s != 0 {
		goto ak
	}
al:
	T = s
	U = as
f:
	m.StepsLeft = b - 1
	bC = Fn5587(m, T)
	a = m.M
	b = m.StepsLeft
	V = U
	at = bC
am:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if au != 0 {
		goto an
	}
	W = 0
ao:
	av = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(av)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(av)
	aw = W & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aw)
	ax = (H - G) >> 2
	ay = W
	az = aw
	goto Z
ap:
	bD = *(*int32)(unsafe.Add(a, uint32(s+328)))
	V = as
	at = bD
	goto am
ai:
	m.StepsLeft = b - 1
	S = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	aq = 156
	if S == 0 {
		T = R
		U = aq
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if ar == 0 {
		T = R
		U = aq
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	s = bA
	goto aj
ak:
	bB = *(*int32)(unsafe.Add(a, _consts[8]))
	if bB == 0 {
		goto ap
	}
	goto al
an:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(au+8))))
	W = bE
	goto ao
ab:
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	J = d + 4
	K = bG
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5678(m, J, K)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto ah
	}
	goto ae
af:
	aD = X - 1
	if aD != 0 {
		I = I + 4
		X = aD
		aA = J
		aB = K
		goto aa
	}
	goto d
ag:
	m.G0 = d + 16
	goto e
L:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+368))
	L = bW
	goto M
N:
	m.StepsLeft = b - 1
	Fn5674(m, L)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = c
		h = L
		i = p
		j = q
		k = 5
		goto a
	}
	goto O
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+352))
	Y = b0
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5674(m, Y)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = Y
		h = L
		i = p
		j = q
		k = 6
		goto a
	}
	goto c
	goto c
}
func Fn2170(m *base.Module, l0 int32) int32 {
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
	if r == 27706260 {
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
	Fn5081(m, q, 27706260)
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
	aB = Fn2531(m, g, 1014, n)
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
	aG = Fn2531(m, t, 1013, d)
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
	Fn5082(m, o, 25263604)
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
func Fn2309(m *base.Module, l0 int32) {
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
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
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
func Fn2344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aB = Fn2347(m, g)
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
	aI = Fn2348(m, g)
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
	aM = Fn2349(m, g)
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
func Fn2380(m *base.Module, l0 int32) {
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
	Fn2247(m, b, d)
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
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	g = base.B2i32(am == 0)
	goto y
z:
	if g != 0 {
		G = g
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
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
	at = 28480488
	au = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = au - p
	av = 28480524
	aw = *(*int32)(unsafe.Add(a, _consts[13]))
	E = aw - 1
	*(*int32)(unsafe.Add(a, _consts[13])) = E
	F = E
	goto E
G:
	ay = *(*int32)(unsafe.Add(a, _consts[14]))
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
func Fn2463(m *base.Module, l0 int32, l1 int32) {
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
	a0 = Fn2464(m, c, r)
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
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[15]))))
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[16]))))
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
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[15]))))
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
func Fn2464(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = base.B2i32(G != 1422)
	goto o
p:
	if H != 0 {
		g = x
		r = d
		goto v
	}
	as = *(*int32)(unsafe.Add(a, _consts[11]))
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
	if g == 1423 {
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
	aJ = Fn2581(m, A, f)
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
	aN = Fn2730(m, b, f)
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
func Fn2633(m *base.Module, l0 int32) {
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
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	l = base.B2i32(uint32(k) < uint32(U))
	c = k
	goto i
j:
	if l != 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if !(uint32(W) <= uint32(c)) {
		X = 28480856
		Y = *(*int32)(unsafe.Add(a, _consts[20]))
		*(*int32)(unsafe.Add(a, uint32(c))) = Y
		*(*int32)(unsafe.Add(a, _consts[20])) = c
		Z = 28480492
		aa = *(*int32)(unsafe.Add(a, _consts[21]))
		w = 1
		*(*int32)(unsafe.Add(a, _consts[21])) = aa - w
		ab = 28480860
		ac = *(*int32)(unsafe.Add(a, _consts[22]))
		x = ac + w
		*(*int32)(unsafe.Add(a, _consts[22])) = x
		ad = *(*int32)(unsafe.Add(a, _consts[23]))
		*(*int32)(unsafe.Add(a, _consts[24])) = base.B2i32(x < ad)
		goto b
	}
A:
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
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
	aj = 28480496
	ak = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = ak - n
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	g = base.B2i32(al == 0)
	goto o
p:
	if g != 0 {
		C = g
		goto v
	}
	an = *(*int32)(unsafe.Add(a, _consts[11]))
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
	as = 28480488
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = at - o
	au = 28480524
	av = *(*int32)(unsafe.Add(a, _consts[13]))
	A = av - 1
	*(*int32)(unsafe.Add(a, _consts[13])) = A
	B = A
	goto u
w:
	ax = *(*int32)(unsafe.Add(a, _consts[14]))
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
func Fn2734(m *base.Module, l0 int32) int32 {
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
	cv = Fn2317(m, c, B, a5)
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
	cE = Fn2464(m, c, c)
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
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[15]))))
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
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[16]))))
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
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[15]))))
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
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[16]))))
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
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[15]))))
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
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[15]))))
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
func Fn2985(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aq = Fn2272(m, w, z)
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
	at = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))))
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
func Fn3065(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if n&524288 != 0 {
		goto w
	}
	y = 1487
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
	Fn2316(m, j, 25360222, b)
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
	am = Fn2471(m, p, e)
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
func Fn3161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn2491(m, k, n, o)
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
	Fn2491(m, w, y, z)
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
	q = 28480904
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
func Fn3166(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, Y, Z, aa, ab, ac, h, ad, ae, af, ag, c, d, z, A, ah int32
	var ai, aj, ak, al, am, an, t, ao, ap, aq, B, u, v, ar, C, i int32
	var w, D, as, at, au, E, av, j, f, g, aw, F, ax, G, x, ay int32
	var az, H, aA, k, aB, aC, l, I, e, n, J, K, aD, aE, aF, L int32
	var aG, o, p, N, O, aH, P, aI, Q, aJ, R, aK, y, aL, aM, q int32
	var S, T, U, V, W, X, aN, aO, aP, aQ, aR, aS, r, aT, aU, aV int32
	s = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	c = l0
	d = l1
	z = s
	A = s
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	t = s
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	u = z
	v = A
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	j = d
	f = u
	g = v
j:
	aw = m.G1
	if j != 0 {
		goto k
	}
	F = 1
l:
	if F != 0 {
		goto m
	}
	k = c
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	e = k
	n = j
	J = f
	K = g
p:
	aD = m.G1
	aE = m.G1
	if aE != 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)+32))
	L = *(*int32)(unsafe.Add(a, uint32(e)+108))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+112))
	o = L
	p = aF
	N = base.B2i32(L < aG)
r:
	if N != 0 {
		goto s
	}
	O = 1
t:
	if O != 0 {
		goto u
	}
	y = e
v:
	aL = m.G1
	if aL == 0 {
		goto w
	}
a:
	m.StepsLeft = b
	return
c:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = ad
	d = ag
	z = ae
	A = af
	goto d
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = X
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = W
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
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
	t = an
	goto f
g:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if ap&4 == 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+45)))
	if aq == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	u = B + 1
	v = B*104 + d + 780
	goto h
i:
	C = u
	i = v
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = C - 1
	if w <= 0 {
		e = c
		n = d
		J = w
		K = i
		goto p
	}
	D = i - 104
	as = *(*int32)(unsafe.Add(a, uint32(i-36)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+40)))
	if at&4 == 0 {
		C = w
		i = D
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+108))
	av = *(*int32)(unsafe.Add(a, uint32(c)+112))
	j = base.B2i32(E < av)
	f = E
	g = au
	goto j
k:
	F = aw
	goto l
m:
	ax = m.G1
	G = 0
	if base.B2i32(ax == G)|base.B2i32(t == G) != 0 {
		goto y
	}
	H = c
z:
	aA = m.G1
	if aA == 0 {
		goto A
	}
	k = H
	goto n
y:
	x = 0
	m.StepsLeft = b - 1
	ay = Fn2487(m, c, 9, x, g, x)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		T = c
		U = j
		V = f
		W = g
		X = x
		goto b
	}
	H = ay
	goto z
A:
	m.StepsLeft = b
	return
o:
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = f + 1
	aC = *(*int32)(unsafe.Add(a, uint32(k)+104))
	l = aC + f*20
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l))) = 9
	m.StepsLeft = b
	return
q:
	o = J
	p = K
	N = n
	goto r
s:
	O = aD
	goto t
u:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(t == 1) != 0 {
		goto B
	}
	R = e
C:
	aK = m.G1
	if aK == 0 {
		goto D
	}
	y = R
	goto v
B:
	P = 0
	m.StepsLeft = b - 1
	aI = Fn2487(m, e, 9, P, p, P)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aJ = m.G1
	if aJ == Q {
		T = e
		U = n
		V = o
		W = p
		X = Q
		goto b
	}
	R = aI
	goto C
D:
	m.StepsLeft = b
	return
w:
	*(*int32)(unsafe.Add(a, uint32(y)+108)) = o + 1
	aM = *(*int32)(unsafe.Add(a, uint32(y)+104))
	q = aM + o*20
	S = 0
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(q))) = 9
	goto a
}
func Fn3198(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aq = Fn2487(m, b, 84, o, o, o)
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
	az = Fn2487(m, b, 85, d, y, 0)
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
	Fn3226(m, b, T)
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
	aM = Fn2406(m, E, w, -1, 0)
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
func Fn3478(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aS = Fn2738(m, l, q, p)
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
	Fn2416(m, f, C)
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
func Fn3610(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 25280845
	goto l
m:
	m.StepsLeft = b - 1
	ah = Fn2277(m, 25189629, h)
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
	am = Fn2320(m, o, c, -1, v, -1)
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
	ap = *(*int32)(unsafe.Add(a, _consts[10]))
	p = base.B2i32(ap == 0)
	goto t
u:
	if p != 0 {
		K = p
		x = d
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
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
	aw = 28480488
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = G - w
	ax = 28480524
	ay = *(*int32)(unsafe.Add(a, _consts[13]))
	H = ay - 1
	*(*int32)(unsafe.Add(a, _consts[13])) = H
	I = H
	J = G
	goto z
B:
	aA = *(*int32)(unsafe.Add(a, _consts[14]))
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
	Fn3600(m, y, z, A, 2)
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
func Fn3647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aD = *(*int32)(unsafe.Add(a, _consts[25]))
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
	aG = Fn2252(m)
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
	aL = Fn2256(m, t)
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1544
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1545
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1546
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
func Fn3677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aK = *(*int32)(unsafe.Add(a, _consts[25]))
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
	aN = Fn2252(m)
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
	Fn2261(m, r, h, o)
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
	bh = Fn2272(m, j, y)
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
	bl = Fn2256(m, y)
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
	Fn2268(m, d)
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
func Fn3757(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aL = *(*int32)(unsafe.Add(a, _consts[25]))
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
	aO = Fn2252(m)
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
	Fn2261(m, q, j, A)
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
	bi = Fn2272(m, l, w)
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
	bm = Fn2256(m, w)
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
	Fn2268(m, d)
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
func Fn3776(m *base.Module, l0 int32) int32 {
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
	Fn3775(m, g, k, Z, 0)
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
	Fn3780(m, c)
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
	Fn3775(m, D, c, 0, 0)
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
func Fn3875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	aw = Fn3711(m, e)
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
func Fn4015(m *base.Module, l0 int32) int32 {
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
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aD
	v = aK
	O = aE
	w = aJ
	P = aF
	x = aG
	y = aH
	z = aI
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
	m.StepsLeft = b - 1
	R = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = R
	aV = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	aW = Fn10786(m, aV)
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
	m.StepsLeft = b - 1
	S = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = S
	aZ = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	T = Fn10810(m, aZ)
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
	a2 = Fn9959(m, n)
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
	I = 1912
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
	bn = Fn5252(m)
	a = m.M
	b = m.StepsLeft
	J = bn
	goto G
H:
	m.StepsLeft = b - 1
	bp = Fn4875(m, q, F, G, H, I, J)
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
	ah = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bJ = Fn11039(m, L, t)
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
func Fn4030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aB, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK, C, D, i, W int32
	var X, aL, aM, aN, aO, aP, aQ, aR, d, aS, aT, t, Y, Z, aU, aV int32
	var e, E, u, v, aW, w, aX, aa, ab, c, aY, aZ, a0, a1, a2, j int32
	var a3, a4, a5, a6, a7, F, G, ac, ad, ae, a8, a9, ba, bb, bc, bd int32
	var be, H, bf, bg, af, I, J, bh, ag, ah, ai, aj, f, K, L, N int32
	var ak, bi, al, bj, O, am, x, P, Q, k, R, bk, an, ao, bl, bm int32
	var y, bn, l, bo, ap, bp, aq, bq, ar, as, br, bs, bt, bu, bv, bw int32
	var n, bx, by, bz, at, bA, g, bB, bC, au, bD, o, bE, S, av, bF int32
	var aw, bG, bH, ax, T, bI, bJ, z, bK, bL, bM, ay, U, bN, bO, A int32
	var bP, bQ, bR, az, aA, bS, bT, V, bU, bV, bW, p, q, r, bX, bY int32
	var bZ, b0, b1, b2, s, b3, b4, b5 int32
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
	u = W
	v = X
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	w = u
m:
	aX = m.G1
	aa = 0
	if base.B2i32(aX == aa)|base.B2i32(d == aa) != 0 {
		goto n
	}
	g = w
o:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	o = e
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	ax = o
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
	*(*int32)(unsafe.Add(a, uint32(bY))) = r
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(s))) = p
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = v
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
	t = aT - 16
	m.G0 = t
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Y
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	e = Y
	E = Z
	u = aV
	v = t
	goto k
l:
	if u != 0 {
		ax = e
		T = u
		goto s
	}
	w = v + 8
	goto m
n:
	ab = 2
	c = 0
	aY = m.G1
	if aY == ab {
		goto K
	}
	F = ab
	G = w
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
	y = R
V:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(H == 1) != 0 {
		goto W
	}
	aq = y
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
		p = e
		q = w
		r = 0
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
	n = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = K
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
	J = *(*int32)(unsafe.Add(a, _consts[26]))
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
	x = f
	P = L
aa:
	if P == 858980353 {
		k = x
		goto b
	}
	if P == 1145307137 {
		k = x
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x-4)))
	if Q != 0 {
		y = Q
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
	x = O
	P = am & 2147418113
	goto aa
S:
	ao = 0
	m.StepsLeft = b - 1
	Fn10826(m, 25235161, 2, ao)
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
	l = 0
	m.StepsLeft = b - 1
	bo = Fn11037(m, K, y, F, G, l, l, l, l, l)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bp = m.G1
	if bp == ap {
		ar = y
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
	bC = Fn4194(m, g, e, E)
	a = m.M
	b = m.StepsLeft
	au = 1
	bD = m.G1
	if bD == au {
		p = e
		q = g
		r = au
		goto a
	}
	o = bC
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
		ay = o
		U = g
		goto y
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	if bH != 0 {
		az = o
		aA = g
		goto E
	}
	m.G0 = v + 16
	m.StepsLeft = b
	return o
t:
	bJ = *(*int32)(unsafe.Add(a, _consts[2]))
	z = bJ
	goto u
v:
	m.StepsLeft = b - 1
	Fn5041(m, z, 25289674, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		p = z
		q = T
		r = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bO = *(*int32)(unsafe.Add(a, _consts[27]))
	A = bO
	goto A
B:
	m.StepsLeft = b - 1
	Fn5041(m, A, 25176187, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		p = A
		q = U
		r = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bT = *(*int32)(unsafe.Add(a, _consts[2]))
	V = bT
	goto G
H:
	m.StepsLeft = b - 1
	Fn5041(m, V, 25289674, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		p = V
		q = aA
		r = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4036(m *base.Module, l0 int32, l1 int32) int32 {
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
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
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
	a5 = Fn9621(m, d, c)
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
	bf = *(*int32)(unsafe.Add(a, _consts[29]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bB = Fn10838(m, C, o, 140, D)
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
	if bG != 3682 {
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
	bI = Fn10839(m, o, 140, V, t)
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
func Fn4136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	F = 25170098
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
	bb = Fn11019(m, u, w, I, I)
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
	bg = Fn9961(m, w)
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
	bf = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[30])))
	J = n
	K = bf
	goto f
N:
	m.StepsLeft = b - 1
	Fn5107(m, u, F, L, d)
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
	bx = Fn3971(m, N, f)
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
	Fn4042(m, p, y, z, Q, P, O)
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
func Fn4427(m *base.Module, l0 int32, l1 int32) {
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
	a7 = *(*int32)(unsafe.Add(a, _consts[31]))
	s = a7
	t = ad
	goto S
T:
	if s == 0 {
		goto Z
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[32]))
	if a9 == 0 {
		H = s
		goto d
	}
	m.StepsLeft = b - 1
	ae = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ae
	u = ae
	goto U
Z:
	H = 28490368
	goto d
V:
	m.StepsLeft = b - 1
	bb = Fn11152(m, u)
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
	bv = Fn9388(m, o, w, p)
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
	Fn9997(m, N, 2104, D)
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
func Fn4446(m *base.Module, l0 int32, l1 int32) {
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
	a7 = *(*int32)(unsafe.Add(a, _consts[31]))
	s = a7
	t = ad
	goto S
T:
	if s == 0 {
		goto Z
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[32]))
	if a9 == 0 {
		H = s
		goto d
	}
	m.StepsLeft = b - 1
	ae = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ae
	u = ae
	goto U
Z:
	H = 28490368
	goto d
V:
	m.StepsLeft = b - 1
	bb = Fn11152(m, u)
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
	bv = Fn9388(m, o, w, p)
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
	Fn9997(m, N, 2109, D)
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
func Fn4551(m *base.Module, l0 int32, l1 int32) int32 {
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
	bC = Fn4566(m, A)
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
		bI = *(*int32)(unsafe.Add(a, _consts[33]))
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
	D = Fn4573(m, r)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if bG != 1 {
		F = D
		goto e
	}
	m.StepsLeft = b - 1
	bH = Fn4563(m, D)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		F = D
		goto e
	}
	goto aq
ah:
	m.StepsLeft = b - 1
	Fn5041(m, E, 25186911, 0)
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
	bO = *(*int32)(unsafe.Add(a, _consts[34]))
	Z = bO
	goto al
am:
	m.StepsLeft = b - 1
	Fn5041(m, Z, 25205852, q)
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
	cm = Fn9583(m, G, ah)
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
	cB = Fn4549(m, i, aG, j)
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
	c0 = Fn7627(m, g, 5, 25250458, 3377)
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
	c5 = Fn9583(m, J, x)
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
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if c8 != 0 {
		ao = aP
		goto aZ
	}
	L = aP
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5041(m, L, 25257825, 0)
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
	Fn5041(m, ao, 25220861, 0)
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
	ds = Fn4549(m, Q, aR, y)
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
	dA = *(*int32)(unsafe.Add(a, _consts[6]))
	as = dA
	goto R
S:
	m.StepsLeft = b - 1
	Fn5041(m, as, 25384838, c)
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
func Fn4580(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, at, au, av, aw, ax, f, ay, az, aA, aB, aC, e, w, K, L int32
	var k, aD, aE, aF, aG, aH, aI, aJ, l, aK, aL, N, aM, n, c, aN int32
	var o, aO, O, g, aP, aQ, aR, aS, aT, p, aU, aV, aW, aX, q, P int32
	var Q, R, aY, aZ, a0, a1, a2, a3, a4, S, a5, a6, x, T, U, V int32
	var W, X, a7, r, a8, Y, s, Z, t, a9, aa, ba, ab, ac, ad, ae int32
	var af, bb, y, z, bc, ag, A, bd, be, bf, bg, bh, bi, bj, bk, u int32
	var bl, bm, bn, bo, ah, bp, bq, h, br, v, bs, bt, ai, bu, B, bv int32
	var bw, aj, bx, ak, al, C, D, am, by, E, bz, bA, bB, bC, an, ao int32
	var bD, ap, bE, bF, aq, bG, bH, d, bI, ar, bJ, bK, F, bL, as, bM int32
	var G, H, I, J, bN, bO, bP, bQ, bR, bS, i, bT, bU, bV int32
	_ = bA
	j = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	e = l0
	w = l1
	K = j
	L = j
	k = j
h:
	aD = m.G1
	if aD == 2 {
		goto i
	}
	l = j
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	n = K
	c = L
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	o = n
n:
	aO = m.G1
	O = 0
	if base.B2i32(aO == O)|base.B2i32(l == O) != 0 {
		goto o
	}
p:
	ah = o
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	h = ah
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	v = k
u:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	B = h
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	ak = e
	al = B
y:
	C = ak
	D = al
	am = v
z:
	by = m.G1
	if by == 0 {
		goto A
	}
	E = am
B:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
D:
	bC = m.G1
	if bC == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = ay
	w = aC
	K = az
	L = aA
	k = aB
	goto h
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = J
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	m.StepsLeft = b
	return
i:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	l = aJ
	goto j
k:
	aL = m.G0
	N = aL - 16
	m.G0 = N
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
	n = aM
	c = N
	goto l
m:
	if n != 0 {
		ah = n
		goto q
	}
	o = c + 4
	goto n
o:
	g = 0
	aP = m.G1
	if aP == 2 {
		goto G
	}
	q = o
	P = g
	Q = g
	R = g
H:
	aY = m.G1
	if aY == 2 {
		goto I
	}
	S = g
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
	Y = g
	s = P
	Z = Q
	t = R
L:
	a9 = m.G1
	if a9 == 0 {
		goto M
	}
	z = Z
N:
	bc = m.G1
	ag = 0
	if base.B2i32(bc == ag)|base.B2i32(S == ag) != 0 {
		goto O
	}
b:
	be = m.G1
	if be == 0 {
		goto P
	}
c:
	bo = m.G1
	if bo == 1 {
		G = e
		H = o
		I = k
		J = 0
		goto a
	}
	goto p
G:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aU
	P = aX
	Q = aV
	R = aW
	goto H
Q:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = A
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	goto c
I:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	S = a4
	goto J
K:
	a6 = m.G0
	x = a6 - 16
	m.G0 = x
	T = *(*int32)(unsafe.Add(a, _consts[38]))
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	if U != 0 {
		r = U
		goto d
	}
	m.StepsLeft = b - 1
	V = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = V
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(V+28)))
	if X == W {
		r = W
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(X+12)))
	r = a7
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(T+44)))
	Y = base.B2i32(r != a8)
	s = x
	Z = r
	t = T
	goto L
M:
	if Y == 0 {
		goto R
	}
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	if ac != 0 {
		y = ac
		goto e
	}
	m.StepsLeft = b - 1
	ad = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ad
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if af == ae {
		y = ae
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(af+12)))
	y = bb
e:
	z = y
	goto N
R:
	aa = t + 48
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = ba + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	goto b
O:
	A = 0
	m.StepsLeft = b - 1
	Fn11442(m, z, t, A, A, q)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto Q
	}
	goto b
P:
	m.G0 = s + 16
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	bq = *(*int32)(unsafe.Add(a, _consts[35]))
	h = bq
	goto s
t:
	if e != 0 {
		v = c + 8
		goto u
	}
	C = -1
	D = h
	am = k
	goto z
v:
	m.StepsLeft = b - 1
	bt = Fn9388(m, h, e, v)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bu = m.G1
	if bu == ai {
		G = e
		H = h
		I = v
		J = ai
		goto a
	}
	B = bt
	goto w
x:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B != 0 {
		goto S
	}
	aj = -1
T:
	bx = *(*int32)(unsafe.Add(a, _consts[35]))
	ak = aj
	al = bx
	goto y
S:
	aj = bw
	goto T
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	E = c + 12
	goto B
C:
	m.StepsLeft = b - 1
	bA = Fn9388(m, D, w, E)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		G = C
		H = D
		I = E
		J = 2
		goto a
	}
	goto D
E:
	an = 4
	ao = C << (uint(an) % 32)
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(bD&16777215<<(uint(an)%32))+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[37]))) = ap
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ap+71))))
	if bE&1 != 0 {
		goto U
	}
V:
	bH = *(*int32)(unsafe.Add(a, _consts[7]))
	if bH == 0 {
		goto W
	}
X:
	m.G0 = c + 16
	goto F
U:
	bF = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[36])))
	aq = bF + 68
	bG = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bG | 16777216
	goto V
W:
	d = *(*int32)(unsafe.Add(a, _consts[38]))
	bI = *(*int32)(unsafe.Add(a, uint32(d+184)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if bI != ar {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d+188)))
	bK = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bJ != bK {
		goto f
	}
	m.StepsLeft = b - 1
	Fn10057(m, d, ar)
	a = m.M
	b = m.StepsLeft
f:
	F = d + 48
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	as = bL - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = as
	*(*int32)(unsafe.Add(a, uint32(c+4))) = as
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	if bM == 0 {
		goto Y
	}
Z:
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	m.StepsLeft = b - 1
	Fn10039(m, d+40)
	a = m.M
	b = m.StepsLeft
	goto Z
}
func Fn4684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = 2273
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
	ck = Fn5607(m, aW, 20506, 16)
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
	aZ = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aZ
	cz = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	m.StepsLeft = b - 1
	a0 = Fn10786(m, cz)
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
	A = 25288622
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
	cU = Fn10981(m)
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
	cY = Fn11103(m, O)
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
	c3 = Fn5049(m, 0, P, Q, A, l)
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
	c6 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	c7 = *(*int32)(unsafe.Add(a, _consts[40]))
	am = c6
	an = c7
	ao = c + 12
	goto ap
aq:
	a7 = 1
	m.StepsLeft = b - 1
	c9 = Fn10958(m, am, an, a7, ao)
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
	dF = Fn5607(m, ba, 20506, 16)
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
	be = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = be
	dU = *(*int32)(unsafe.Add(a, uint32(be+8)))
	m.StepsLeft = b - 1
	bf = Fn10786(m, dU)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + bd
	dV = base.B2i32(bf != 0)
	if bf != 0 {
		goto aA
	}
	bg = 2275
aB:
	bh = dV
	bi = bg
	goto E
aA:
	bg = 2274
	goto aB
F:
	dX = m.G0
	bj = 16
	aD = dX - bj
	m.G0 = aD
	m.StepsLeft = b - 1
	bk = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bk
	dY = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	dZ = Fn10786(m, dY)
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
	d2 = Fn8069(m)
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
	es = Fn8055(m, aG, aH, bs, -1)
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
	bt = *(*int32)(unsafe.Add(a, _consts[26]))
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
	ex = Fn11046(m, 5023, aK, F, aL)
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
	e3 = Fn10805(m, aa, aO, aP)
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
	Fn5215(m, aR)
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
func Fn4685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = 2276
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
	ck = Fn5607(m, aW, 20506, 16)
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
	aZ = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aZ
	cz = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	m.StepsLeft = b - 1
	a0 = Fn10786(m, cz)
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
	A = 25288622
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
	cU = Fn10981(m)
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
	cY = Fn11103(m, Q)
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
	c3 = Fn5049(m, 0, R, S, A, l)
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
	c6 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	c7 = *(*int32)(unsafe.Add(a, _consts[40]))
	am = c6
	an = c7
	ao = c + 12
	goto ap
aq:
	a7 = 1
	m.StepsLeft = b - 1
	c9 = Fn10958(m, am, an, a7, ao)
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
	dF = Fn5607(m, ba, 20506, 16)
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
	be = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = be
	dU = *(*int32)(unsafe.Add(a, uint32(be+8)))
	m.StepsLeft = b - 1
	bf = Fn10786(m, dU)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + bd
	dV = base.B2i32(bf != 0)
	if bf != 0 {
		goto aA
	}
	bg = 2278
aB:
	bh = dV
	bi = bg
	goto E
aA:
	bg = 2277
	goto aB
F:
	dX = m.G0
	bj = 16
	aD = dX - bj
	m.G0 = aD
	m.StepsLeft = b - 1
	bk = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bk
	dY = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	dZ = Fn10786(m, dY)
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
	d2 = Fn8069(m)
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
	es = Fn8055(m, aG, aH, bs, -1)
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
	bt = *(*int32)(unsafe.Add(a, _consts[26]))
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
	ex = Fn11046(m, 5023, aK, G, aL)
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
	e3 = Fn10805(m, ab, aO, aP)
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
	Fn5215(m, aR)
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
func Fn4687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = 2282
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
	ck = Fn5607(m, aW, 20506, 16)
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
	aZ = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aZ
	cz = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	m.StepsLeft = b - 1
	a0 = Fn10786(m, cz)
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
	A = 25288622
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
	cU = Fn10981(m)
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
	cY = Fn11103(m, O)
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
	c3 = Fn5049(m, 0, P, Q, A, l)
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
	c6 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	c7 = *(*int32)(unsafe.Add(a, _consts[40]))
	am = c6
	an = c7
	ao = c + 12
	goto ap
aq:
	a7 = 1
	m.StepsLeft = b - 1
	c9 = Fn10958(m, am, an, a7, ao)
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
	dF = Fn5607(m, ba, 20506, 16)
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
	be = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = be
	dU = *(*int32)(unsafe.Add(a, uint32(be+8)))
	m.StepsLeft = b - 1
	bf = Fn10786(m, dU)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + bd
	dV = base.B2i32(bf != 0)
	if bf != 0 {
		goto aA
	}
	bg = 2284
aB:
	bh = dV
	bi = bg
	goto E
aA:
	bg = 2283
	goto aB
F:
	dX = m.G0
	bj = 16
	aD = dX - bj
	m.G0 = aD
	m.StepsLeft = b - 1
	bk = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bk
	dY = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	dZ = Fn10786(m, dY)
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
	d2 = Fn8069(m)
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
	es = Fn8055(m, aG, aH, bs, -1)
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
	bt = *(*int32)(unsafe.Add(a, _consts[26]))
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
	ex = Fn11046(m, 5023, aK, F, aL)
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
	e3 = Fn10805(m, aa, aO, aP)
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
	Fn5215(m, aR)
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
func Fn4795(m *base.Module, l0 int32, l1 int32) int32 {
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
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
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
	a5 = Fn9621(m, d, c)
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
	bf = *(*int32)(unsafe.Add(a, _consts[29]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bB = Fn10838(m, C, o, 140, D)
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
	if bG != 3682 {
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
	bI = Fn10839(m, o, 140, V, t)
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
func Fn4987(m *base.Module, l0 int32, l1 int32) int32 {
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
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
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
	a5 = Fn9621(m, d, c)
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
	bf = *(*int32)(unsafe.Add(a, _consts[29]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bB = Fn10838(m, C, o, 140, D)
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
	if bG != 3682 {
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
	bI = Fn10839(m, o, 140, V, t)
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
func Fn5006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aI = *(*int32)(unsafe.Add(a, _consts[41]))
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
	aZ = Fn10647(m, p, G, 2)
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
	bx = Fn3974(m, q, r)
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
	Fn5611(m, e, g)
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
	bR = Fn5000(m, e, o, F, l, A)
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
func Fn5102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bJ = *(*int32)(unsafe.Add(a, _consts[42]))
	H = bJ
	goto w
x:
	m.StepsLeft = b - 1
	bL = Fn7596(m, H)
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
	bO = *(*int32)(unsafe.Add(a, _consts[43]))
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
	b9 = Fn5617(m, I, 12, 27748464)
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
	Fn5611(m, e, i)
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
	Fn5611(m, e, u)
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
	Fn5611(m, e, v)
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
	Fn10663(m, R)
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
	cT = Fn10667(m, R, ar, S)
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
	Fn10663(m, T)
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
	dp = Fn10667(m, T, aw, U)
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
	m.StepsLeft = b - 1
	aC = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = aC
	dW = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	m.StepsLeft = b - 1
	dX = Fn10932(m, aC, dW+28)
	a = m.M
	b = m.StepsLeft
	F = dX
	aD = aB
	goto aN
aO:
	m.StepsLeft = b - 1
	dZ = Fn10666(m, y, 3761, V)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[44]))
	X = d3
	goto aT
aU:
	m.StepsLeft = b - 1
	d5 = Fn10666(m, y, X, k)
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
	ec = *(*int32)(unsafe.Add(a, _consts[45]))
	Y = ec
	Z = eb
	goto a0
a1:
	m.StepsLeft = b - 1
	ee = Fn7125(m, Z)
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
	eh = Fn10666(m, y, Y, aF)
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
	ev = *(*int32)(unsafe.Add(a, _consts[46]))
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
	Fn10663(m, ae)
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
	eP = Fn10667(m, ae, aH, af)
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
	e3 = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn10663(m, ag)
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
	fn = Fn10667(m, ag, aN, aO)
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
func Fn5160(m *base.Module, l0 int32, l1 int32) int32 {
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
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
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
	a5 = Fn9621(m, d, c)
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
	bf = *(*int32)(unsafe.Add(a, _consts[29]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bB = Fn10838(m, C, o, 140, D)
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
	if bG != 3682 {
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
	bI = Fn10839(m, o, 140, V, t)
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
func Fn5564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, a4, a5, a6, a7, a8, o, a9, ba, bb, bc, bd, r, s, l, t int32
	var aq, be, bf, bg, bh, bi, bj, bk, d, bl, bm, n, ar, bn, as, bo int32
	var bp, u, bq, br, bs, bt, bu, bv, E, bw, bx, by, v, F, G, bz int32
	var bA, bB, bC, bD, bE, bF, H, bG, at, bH, bI, I, bJ, au, bK, bL int32
	var av, aw, bM, bN, bO, bP, bQ, bR, J, bS, bT, bU, ax, bV, bW, e int32
	var bX, ay, bY, bZ, b0, b1, b2, b3, b4, K, b5, b6, b7, b8, b9, ca int32
	var cb, cc, az, aA, cd, ce, aB, cf, cg, ch, ci, cj, ck, aC, cl, cm int32
	var cn, co, cp, aD, cq, c, cr, cs, ct, w, cu, L, cv, cw, cx, cy int32
	var cz, N, cA, cB, cC, O, j, aE, cD, cE, cF, cG, cH, cI, cJ, P int32
	var cK, cL, Q, aF, x, cM, cN, cO, aG, cP, cQ, R, cR, y, cS, cT int32
	var aH, cU, aI, cV, aJ, aK, cW, cX, cY, cZ, c0, c1, S, c2, c3, c4 int32
	var aL, c5, z, c6, aM, c7, c8, c9, da, db, T, dc, dd, de, U, A int32
	var aN, df, dg, dh, di, dj, dk, dl, aO, dm, dn, V, do, aP, dp, dq int32
	var dr, ds, dt, du, dv, dw, W, dx, dy, dz, dA, dB, dC, dD, p, dE int32
	var X, dF, dG, dH, dI, dJ, Y, dK, dL, dM, Z, k, aQ, dN, dO, dP int32
	var dQ, dR, dS, dT, aa, dU, dV, ab, aR, B, dW, dX, dY, aS, dZ, d0 int32
	var ac, d1, ad, d2, d3, aT, d4, d5, aU, aV, d6, d7, d8, d9, ea, eb int32
	var ae, ec, ed, ee, ef, eg, aW, eh, ei, ej, ek, el, af, em, en, eo int32
	var ag, C, aX, ep, eq, er, es, et, eu, ev, aY, ew, ex, ah, ey, aZ int32
	var ez, eA, eB, eC, eD, eE, eF, eG, ai, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, aj, eR, eS, eT, D, ak, al, eU, eV, eW, eX, eY, eZ int32
	var e0, am, e1, a0, e2, e3, an, e4, a1, e5, e6, a2, a3, e7, e8, e9 int32
	var fa, fb, fc, ao, fd, fe, ff, fg, fh, f, g, h, i, fi, fj, fk int32
	var fl, fm, fn, q, fo, fp, fq int32
	_, _, _ = dp, d3, ez
	ap = 0
	a4 = m.G1
	if a4 == 2 {
		goto m
	}
	r = l0
	s = l1
	l = l2
	t = l3
	aq = ap
n:
	be = m.G1
	if be == 2 {
		goto o
	}
	d = ap
p:
	bl = m.G1
	bm = m.G1
	if bm != 0 {
		goto q
	}
	n = base.B2i32(s != 20)
r:
	if n != 0 {
		goto s
	}
	ar = 1
t:
	if ar != 0 {
		goto u
	}
	e = r
v:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
	c = n
x:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(d == 3) != 0 {
		goto y
	}
	w = l
z:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(d == 4) != 0 {
		goto A
	}
	z = w
B:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(d == 5) != 0 {
		goto C
	}
D:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 6) != 0 {
		goto E
	}
	p = z
F:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(d == 7) != 0 {
		goto G
	}
H:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(d == 8) != 0 {
		goto I
	}
J:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(d == 9) != 0 {
		goto K
	}
L:
	fh = m.G1
	if fh == 0 {
		goto M
	}
	m.StepsLeft = b
	return
m:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 20
	a8 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	r = a9
	s = bd
	l = ba
	t = bb
	aq = bc
	goto n
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = i
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 20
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
	d = bk
	goto p
q:
	n = aq
	goto r
s:
	ar = bl
	goto t
u:
	bn = m.G1
	as = 0
	if base.B2i32(bn == as)|base.B2i32(d == as) != 0 {
		goto N
	}
	u = r
O:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 1) != 0 {
		goto P
	}
Q:
	bW = m.G1
	if bW == 0 {
		goto R
	}
	e = u
	goto v
N:
	m.StepsLeft = b - 1
	bo = Fn9655(m, t, 4096)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		f = r
		g = l
		h = n
		i = 0
		goto a
	}
	u = bo
	goto O
P:
	br = m.G1
	if br == 2 {
		goto S
	}
	v = 25234746
	F = 20
	G = u
T:
	bz = m.G1
	if bz == 2 {
		goto U
	}
	H = 0
V:
	bG = m.G1
	at = 0
	if base.B2i32(bG == at)|base.B2i32(H == at) != 0 {
		goto W
	}
	I = v
X:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(H == 1) != 0 {
		goto Y
	}
Z:
	bL = m.G1
	if bL == 0 {
		goto aa
	}
ab:
	ax = 1
	bV = m.G1
	if bV == ax {
		f = u
		g = l
		h = n
		i = ax
		goto a
	}
	goto Q
S:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	bx = *(*int32)(unsafe.Add(a, uint32(E)+4))
	by = *(*int32)(unsafe.Add(a, uint32(E)+8))
	v = bw
	F = bx
	G = by
	goto T
b:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aw
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(J))) = av
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = G
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 12
	goto ab
U:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	H = bF
	goto V
W:
	m.StepsLeft = b - 1
	bH = Fn5177(m, v, F, G)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		av = v
		aw = 0
		goto b
	}
	I = bH
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5215(m, I)
	a = m.M
	b = m.StepsLeft
	au = 1
	bK = m.G1
	if bK == au {
		av = I
		aw = au
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ay = 0
	bY = m.G1
	if bY == 2 {
		goto ac
	}
	K = ay
ad:
	b5 = m.G1
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	az = ay
af:
	if base.B2i32(b5 == 0)|base.B2i32(az == 0) != 0 {
		goto ag
	}
	aB = K
ah:
	cf = m.G1
	if cf == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cq = m.G1
	if cq == 1 {
		f = e
		g = l
		h = n
		i = 2
		goto a
	}
	c = aD
	goto x
ac:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	K = b4
	goto ad
aj:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + aC
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = K
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aC
	aD = 0
	goto c
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	az = cc
	goto af
ag:
	aA = 1
	m.StepsLeft = b - 1
	cd = Fn9508(m, 25367079, aA)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == aA {
		goto aj
	}
	aB = cd
	goto ah
ai:
	aD = aB
	goto c
y:
	m.StepsLeft = b - 1
	cs = Fn9655(m, l, 4096)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		f = e
		g = l
		h = c
		i = 3
		goto a
	}
	w = cs
	goto z
A:
	L = 0
	cv = m.G1
	if cv == 2 {
		goto ak
	}
	O = c
	j = w
	aE = L
al:
	cD = m.G1
	if cD == 2 {
		goto am
	}
	P = L
an:
	cK = m.G1
	if cK == 0 {
		goto ao
	}
	aF = L
	x = aE
ap:
	cM = m.G1
	if cM == 0 {
		goto aq
	}
ar:
	cO = m.G1
	aG = 0
	if base.B2i32(cO == aG)|base.B2i32(P == aG) != 0 {
		goto as
	}
	R = j
at:
	cR = m.G1
	if cR == 0 {
		goto au
	}
av:
	y = R
aw:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(P == 1) != 0 {
		goto ax
	}
	aI = y
ay:
	cV = m.G1
	if cV == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c5 = m.G1
	if c5 == 1 {
		f = e
		g = w
		h = c
		i = 4
		goto a
	}
	z = aL
	goto B
ak:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(N)))
	cB = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = cA
	j = cB
	aE = cC
	goto al
e:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aK
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(S))) = O
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = x
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 12
	aL = 0
	goto d
am:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	P = cJ
	goto an
ao:
	cL = m.G0
	Q = cL - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = j
	aF = base.B2i32(j == 0)
	x = Q
	goto ap
aq:
	if aF != 0 {
		goto f
	}
	if j&3 != 0 {
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(j)))
	if cN&31 == 5 {
		y = j
		goto aw
	}
f:
	goto ar
as:
	m.StepsLeft = b - 1
	cP = Fn7627(m, j, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		aJ = j
		aK = 0
		goto e
	}
	R = cP
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = R
	goto av
ax:
	m.StepsLeft = b - 1
	cT = Fn9612(m, O, y)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cU = m.G1
	if cU == aH {
		aJ = y
		aK = aH
		goto e
	}
	aI = cT
	goto ay
az:
	m.G0 = x + 16
	aL = aI
	goto d
C:
	aM = 0
	c7 = m.G1
	if c7 == 2 {
		goto aA
	}
	U = c
	A = 25384355
	aN = aM
aB:
	df = m.G1
	if df == 2 {
		goto aC
	}
	aO = aM
aD:
	dm = m.G1
	if dm == 0 {
		goto aE
	}
	V = aN
aF:
	do = m.G1
	aP = 0
	if base.B2i32(do == aP)|base.B2i32(aO == aP) != 0 {
		goto aG
	}
g:
	dA = m.G1
	if dA == 1 {
		f = e
		g = z
		h = c
		i = 5
		goto a
	}
	goto D
aA:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 12
	db = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(T)))
	dd = *(*int32)(unsafe.Add(a, uint32(T)+4))
	de = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = dc
	A = dd
	aN = de
	goto aB
aH:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(W))) = U
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 12
	goto g
aC:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	aO = dl
	goto aD
aE:
	m.StepsLeft = b - 1
	dn = Fn12681(m, A)
	a = m.M
	b = m.StepsLeft
	V = dn
	goto aF
aG:
	m.StepsLeft = b - 1
	dp = Fn9523(m, U, A, V)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto aH
	}
	goto g
E:
	m.StepsLeft = b - 1
	dC = Fn9655(m, t, 4096)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		f = e
		g = z
		h = c
		i = 6
		goto a
	}
	p = dC
	goto F
G:
	X = 0
	dF = m.G1
	if dF == 2 {
		goto aI
	}
	Z = c
	k = p
	aQ = X
aJ:
	dN = m.G1
	if dN == 2 {
		goto aK
	}
	aa = X
aL:
	dU = m.G1
	if dU == 0 {
		goto aM
	}
	aR = X
	B = aQ
aN:
	dW = m.G1
	if dW == 0 {
		goto aO
	}
aP:
	dY = m.G1
	aS = 0
	if base.B2i32(dY == aS)|base.B2i32(aa == aS) != 0 {
		goto aQ
	}
	ac = k
aR:
	d1 = m.G1
	if d1 == 0 {
		goto aS
	}
aT:
	ad = ac
aU:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(aa == 1) != 0 {
		goto aV
	}
aW:
	d5 = m.G1
	if d5 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ef = m.G1
	if ef == 1 {
		f = e
		g = p
		h = c
		i = 7
		goto a
	}
	goto H
aI:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 12
	dJ = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(Y)))
	dL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = dK
	k = dL
	aQ = dM
	goto aJ
i:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = aV
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = Z
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = B
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	goto h
aK:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aa = dT
	goto aL
aM:
	dV = m.G0
	ab = dV - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = k
	aR = base.B2i32(k == 0)
	B = ab
	goto aN
aO:
	if aR != 0 {
		goto j
	}
	if k&3 != 0 {
		goto j
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if dX&31 == 5 {
		ad = k
		goto aU
	}
j:
	goto aP
aQ:
	m.StepsLeft = b - 1
	dZ = Fn7627(m, k, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		aU = k
		aV = 0
		goto i
	}
	ac = dZ
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ac
	goto aT
aV:
	m.StepsLeft = b - 1
	d3 = Fn9612(m, Z, ad)
	a = m.M
	b = m.StepsLeft
	aT = 1
	d4 = m.G1
	if d4 == aT {
		aU = ad
		aV = aT
		goto i
	}
	goto aW
aX:
	m.G0 = B + 16
	goto h
I:
	aW = 0
	eh = m.G1
	if eh == 2 {
		goto aY
	}
	ag = c
	C = 25366993
	aX = aW
aZ:
	ep = m.G1
	if ep == 2 {
		goto a0
	}
	aY = aW
a1:
	ew = m.G1
	if ew == 0 {
		goto a2
	}
	ah = aX
a3:
	ey = m.G1
	aZ = 0
	if base.B2i32(ey == aZ)|base.B2i32(aY == aZ) != 0 {
		goto a4
	}
k:
	eK = m.G1
	if eK == 1 {
		f = e
		g = p
		h = c
		i = 8
		goto a
	}
	goto J
aY:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 12
	el = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(af)))
	en = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ag = em
	C = en
	aX = eo
	goto aZ
a5:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ah
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	goto k
a0:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	aY = ev
	goto a1
a2:
	m.StepsLeft = b - 1
	ex = Fn12681(m, C)
	a = m.M
	b = m.StepsLeft
	ah = ex
	goto a3
a4:
	m.StepsLeft = b - 1
	ez = Fn9523(m, ag, C, ah)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto a5
	}
	goto k
K:
	eM = m.G1
	if eM == 2 {
		goto a6
	}
	D = e
	ak = s
	al = c
a7:
	eU = m.G1
	if eU == 2 {
		goto a8
	}
	am = 0
a9:
	e1 = m.G1
	a0 = 0
	if base.B2i32(e1 == a0)|base.B2i32(am == a0) != 0 {
		goto ba
	}
	an = D
bb:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(am == 1) != 0 {
		goto bc
	}
bd:
	e6 = m.G1
	if e6 == 0 {
		goto be
	}
bf:
	fg = m.G1
	if fg == 1 {
		f = e
		g = p
		h = c
		i = 9
		goto a
	}
	goto L
a6:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 12
	eQ = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(aj)))
	eS = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	D = eR
	ak = eS
	al = eT
	goto a7
l:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = a3
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = a2
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = al
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 12
	goto bf
a8:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	am = e0
	goto a9
ba:
	m.StepsLeft = b - 1
	e2 = Fn5177(m, D, ak, al)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		a2 = D
		a3 = 0
		goto l
	}
	an = e2
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5215(m, an)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	e5 = m.G1
	if e5 == a1 {
		a2 = an
		a3 = a1
		goto l
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5592(m *base.Module) {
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
	X = *(*int32)(unsafe.Add(a, _consts[48]))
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
	c = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	aQ = *(*int32)(unsafe.Add(a, _consts[38]))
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
	be = Fn7583(m, bd)
	a = m.M
	b = m.StepsLeft
	v = be
	goto N
O:
	m.StepsLeft = b - 1
	bg = Fn7596(m, v)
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
	Fn7586(m, w, u)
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
	Fn12366(m, H, ao)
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
	L = 25298918
	N = 6712
	O = 25212848
	P = 25364695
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
	Fn5078(m, L, N, O, P, Q, Q)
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
	cy = *(*int32)(unsafe.Add(a, _consts[49]))
	B = cy
	goto A
B:
	as = 1
	m.StepsLeft = b - 1
	cA = Fn12642(m, 25388586, 34, as, B)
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
	Fn12547(m)
	a = m.M
	b = m.StepsLeft
	goto as
at:
	m.StepsLeft = b - 1
	Fn12626(m)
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
	Fn12425(m, R)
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
func Fn5675(m *base.Module, l0 int32, l1 int32) {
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
	au = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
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
	Fn5671(m, r, d)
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
func Fn5676(m *base.Module, l0 int32, l1 int32) {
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
	au = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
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
	Fn5671(m, r, d)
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
func Fn5800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aA, aB, aC, aD, aE, d, aF, aG, aH, aI, aJ, x, c, R, y int32
	var S, aK, aL, aM, aN, aO, aP, aQ, j, aR, aS, T, k, e, aT, z int32
	var U, l, A, aU, f, V, aV, B, n, aW, aX, W, aY, aZ, a0, a1 int32
	var X, a2, Y, a3, Z, C, a4, a5, a6, a7, a8, aa, a9, ba, ab, ac int32
	var bb, bc, bd, be, bf, bg, bh, ad, bi, bj, D, bk, E, F, bl, ae int32
	var bm, bn, bo, bp, bq, br, bs, bt, af, bu, bv, bw, bx, by, G, ag int32
	var bz, ah, bA, ai, aj, ak, o, bB, al, H, I, am, an, ao, bC, p int32
	var q, bD, bE, ap, bF, r, bG, aq, bH, ar, bI, bJ, bK, bL, bM, bN int32
	var bO, as, bP, bQ, bR, bS, bT, bU, bV, g, bW, bX, s, bY, bZ, h int32
	var b0, at, b1, au, av, b2, b3, J, b4, aw, b5, b6, t, b7, K, b8 int32
	var b9, L, ca, ax, cb, cc, ay, cd, ce, cf, u, v, cg, ch, ci, cj int32
	var ck, az, cl, cm, cn, co, cp, cq, cr, N, O, P, Q, cs, ct, cu int32
	var cv, cw, cx, i, cy, cz, cA int32
	_ = b8
	w = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	x = l0
	c = l1
	R = l2
	y = w
	S = w
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	j = w
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	k = R
	e = S
j:
	aT = m.G1
	if aT|k == 0 {
		goto k
	}
	a3 = m.G1
	Z = 0
	if base.B2i32(a3 == Z)|base.B2i32(j == Z) != 0 {
		goto l
	}
m:
	by = m.G1
	if by == 0 {
		goto n
	}
	G = k
	ag = y
o:
	bz = m.G1
	if bz != 0 {
		goto p
	}
	ah = G + 328
	bA = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = ah
	aj = bA
q:
	ak = ai
	o = aj
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	q = ak
t:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	r = c
v:
	bG = m.G1
	if r != 0 {
		goto w
	}
	aq = 1
x:
	if aq == 0 {
		goto y
	}
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
A:
	cr = m.G1
	if cr == 0 {
		goto B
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
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = aF
	c = aJ
	R = aG
	y = aH
	S = aI
	goto f
b:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = Q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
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
	j = aQ
	goto h
i:
	aS = m.G0
	T = aS - 16
	m.G0 = T
	k = base.B2i32(c < 0)
	e = T
	goto j
k:
	z = 0
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	if U == z {
		goto C
	}
	f = U
D:
	if f != 0 {
		goto E
	}
F:
	B = f
	n = f
d:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if aW == 1 {
		goto G
	}
H:
	if n == 0 {
		goto I
	}
	X = n + 328
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = a2
K:
	ak = B
	o = Y
	goto r
C:
	l = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	if l == 0 {
		B = l
		n = z
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if A == 0 {
		B = A
		n = z
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A+12)))
	f = aU
	goto D
E:
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	aV = base.B2i32(V == 0)
	if V == 0 {
		G = f
		ag = aV
		goto o
	}
	goto F
G:
	aX = *(*int32)(unsafe.Add(a, _consts[38]))
	W = aX + 616
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	if aY != 0 {
		X = W
		goto J
	}
	goto H
I:
	aZ = *(*int32)(unsafe.Add(a, _consts[38]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+32)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+328)))
	Y = a1
	goto K
l:
	C = 0
	a4 = m.G1
	if a4 == 2 {
		goto L
	}
	ab = C
	ac = C
M:
	bb = m.G1
	if bb == 2 {
		goto N
	}
	ad = C
O:
	bi = m.G1
	if bi == 0 {
		goto P
	}
	E = ab
	F = ac
Q:
	bl = m.G1
	ae = 0
	if base.B2i32(bl == ae)|base.B2i32(ad == ae) != 0 {
		goto R
	}
S:
	bn = m.G1
	if bn == 0 {
		goto T
	}
U:
	bx = m.G1
	if bx == 1 {
		N = c
		O = k
		P = y
		Q = 0
		goto b
	}
	goto m
L:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = ba
	ac = a9
	goto M
V:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(af))) = F
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = E
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	goto U
N:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ad = bh
	goto O
P:
	bj = m.G0
	D = bj - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D))) = 25254281
	bk = *(*int32)(unsafe.Add(a, _consts[52]))
	E = bk
	F = D
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5591(m, E, 25208578, F)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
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
	ai = G
	aj = ag
	goto q
s:
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	if al == 0 {
		goto W
	}
	ao = al
X:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ao+320))))
	p = bC ^ 1
c:
	q = p & 1
	goto t
W:
	H = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	I = 1
	if H == 0 {
		p = I
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(H+28)))
	if am == 0 {
		p = I
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	if an == 0 {
		p = I
		goto c
	}
	ao = an
	goto X
u:
	m.StepsLeft = b - 1
	bE = Fn5801(m, o, x, c, q)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bF = m.G1
	if bF == ap {
		N = c
		O = q
		P = o
		Q = ap
		goto b
	}
	r = bE
	goto v
w:
	aq = bG
	goto x
y:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
z:
	ar = 0
	bI = m.G1
	if bI == 2 {
		goto Y
	}
	as = ar
Z:
	bP = m.G1
	if bP == 2 {
		goto aa
	}
	g = ar
ab:
	bW = m.G1
	if bW == 0 {
		goto ac
	}
	s = as
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	h = s
af:
	b0 = m.G1
	if h != 0 {
		goto ag
	}
	at = 1
ah:
	if at != 0 {
		goto ai
	}
	aw = h
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	t = aw
al:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(g == 1) != 0 {
		goto am
	}
an:
	L = t
ao:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 2) != 0 {
		goto ap
	}
aq:
	cc = m.G1
	if cc == 0 {
		goto ar
	}
	ay = L
as:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 3) != 0 {
		goto at
	}
au:
	cf = m.G1
	if cf == 0 {
		goto av
	}
aw:
	cq = m.G1
	if cq == 1 {
		N = r
		O = q
		P = o
		Q = 2
		goto b
	}
	goto A
Y:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	as = bO
	goto Z
a:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = v
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	az = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + az
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = u
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + az
	goto aw
aa:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	g = bV
	goto ab
ac:
	m.StepsLeft = b - 1
	bX = Fn10171(m)
	a = m.M
	b = m.StepsLeft
	s = bX
	goto ad
ae:
	if s != 0 {
		ay = s
		goto as
	}
	m.StepsLeft = b - 1
	bZ = Fn10279(m)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(bZ == 0)
	goto af
ag:
	at = b0
	goto ah
ai:
	b1 = m.G1
	au = 0
	if base.B2i32(b1 == au)|base.B2i32(g == au) != 0 {
		goto ax
	}
	J = h
ay:
	b4 = m.G1
	if b4 == 0 {
		L = J
		goto ao
	}
	aw = J
	goto aj
ax:
	av = 0
	m.StepsLeft = b - 1
	b2 = Fn10170(m, 2814, av)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		u = h
		v = av
		goto a
	}
	J = b2
	goto ay
ak:
	b6 = *(*int32)(unsafe.Add(a, _consts[49]))
	t = b6
	goto al
am:
	K = 1
	m.StepsLeft = b - 1
	b8 = Fn12642(m, 25388586, 34, K, t)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == K {
		u = t
		v = K
		goto a
	}
	goto an
ap:
	ax = 1
	m.StepsLeft = b - 1
	Fn12548(m, ax)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == ax {
		u = L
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
	Fn5592(m)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		u = ay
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
func Fn5939(m *base.Module, l0 int32, l1 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, _consts[53]))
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
	a8 = *(*int32)(unsafe.Add(a, _consts[53]))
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
	bA = Fn4566(m, e)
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
	bD = Fn4573(m, E)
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
	bI = Fn9482(m, s)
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
	aw = Fn8517(m, au, av<<2)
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
	aL = Fn8515(m, 28506904, d+24, 8)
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
func Fn5989(m *base.Module, l0 int32) int32 {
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
	Q = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	aA = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	m.StepsLeft = b - 1
	aB = Fn10786(m, aA)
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
	R = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = R
	aE = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	S = Fn10810(m, aE)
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
	aH = Fn9959(m, q)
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
	I = 2897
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
	a2 = Fn5252(m)
	a = m.M
	b = m.StepsLeft
	J = a2
	goto V
W:
	m.StepsLeft = b - 1
	a4 = Fn4875(m, t, F, G, H, I, J)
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
	Fn9522(m, c)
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
	Fn5949(m, c, 2898, c)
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
	Fn9426(m, x)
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
	Fn5185(m, c)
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
func Fn6040(m *base.Module, l0 int32) int32 {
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
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = aP
	Y = aT
	L = aQ
	N = aS
	O = aR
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
	m.StepsLeft = b - 1
	aa = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aa
	a3 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	a4 = Fn10786(m, a3)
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
	a7 = Fn6127(m, n)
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
	ah = *(*int32)(unsafe.Add(a, _consts[54]))
	S = base.B2i32(ag == ah)
	v = ah
	goto t
e:
	switch c {
	case 0:
		p = 28506244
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
	ad = 28507740
T:
	p = ad
	goto b
R:
	p = 28506240
	goto b
Q:
	p = 28506236
	goto b
S:
	ad = 28506172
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
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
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
	m.StepsLeft = b - 1
	am = Fn11098(m)
	a = m.M
	b = m.StepsLeft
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
	bF = Fn5604(m, r, h, z, ap, A, V)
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
	Fn5605(m, e)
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
	Fn5611(m, f, d)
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
	b4 = Fn5962(m, f, c)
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
func Fn6060(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9522(m, c)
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
	aC = Fn5986(m, c, x, g)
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
	Fn9426(m, k)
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
	ab = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ab
	aL = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	aM = Fn10786(m, aL)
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
	aO = Fn11038(m, h)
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
	Fn5185(m, n)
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
func Fn6068(m *base.Module, l0 int32) int32 {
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
	aX = *(*int32)(unsafe.Add(a, _consts[54]))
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
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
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
	ad = Fn11098(m)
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
	bn = Fn5604(m, q, h, w, ag, x, P)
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
	Fn5605(m, e)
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
	ay = 27749792
af:
	C = c + 16
	D = ay
	goto s
ae:
	ay = 27749680
	goto af
t:
	m.StepsLeft = b - 1
	bK = Fn9372(m, C, D, f)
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
	Fn5949(m, d, 3032, c)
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
	bS = *(*int32)(unsafe.Add(a, _consts[6]))
	U = bS
	goto D
E:
	m.StepsLeft = b - 1
	Fn5041(m, U, 25356727, 0)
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
func Fn6127(m *base.Module, l0 int32) int32 {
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
	aX = *(*int32)(unsafe.Add(a, _consts[54]))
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
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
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
	ad = Fn11098(m)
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
	bn = Fn5604(m, q, h, w, ag, x, P)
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
	Fn5605(m, e)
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
	ay = 27749792
af:
	C = c + 16
	D = ay
	goto s
ae:
	ay = 27749680
	goto af
t:
	m.StepsLeft = b - 1
	bK = Fn9372(m, C, D, f)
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
	Fn5949(m, d, 3049, c)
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
	bS = *(*int32)(unsafe.Add(a, _consts[6]))
	U = bS
	goto D
E:
	m.StepsLeft = b - 1
	Fn5041(m, U, 25356727, 0)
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
func Fn6157(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ak, al, am, an, ao, n, ap, aq, ar, as, i, o, E, F, at int32
	var au, av, aw, ax, ay, az, d, aA, aB, p, G, e, c, q, aC, H int32
	var aD, I, aE, aF, J, aG, K, aH, r, aI, z, aJ, aK, aL, aM, aN int32
	var L, aO, aP, s, N, aQ, aR, aS, aT, aU, aV, aW, O, aX, P, f int32
	var Q, aY, aZ, a0, R, a1, a2, A, a3, S, a4, a5, a6, a7, a8, a9 int32
	var ba, T, bb, bc, bd, U, V, be, W, bf, t, bg, B, bh, bi, bj int32
	var bk, bl, X, bm, bn, u, Y, bo, bp, bq, br, bs, bt, bu, Z, bv int32
	var aa, g, ab, bw, bx, by, ac, bz, bA, C, bB, ad, bC, bD, bE, bF int32
	var bG, bH, bI, ae, bJ, bK, bL, af, bM, ag, bN, bO, v, bP, bQ, bR int32
	var h, bS, bT, w, bU, bV, bW, D, bX, bY, bZ, b0, b1, b2, ah, b3 int32
	var ai, aj, b4, j, k, l, b5, b6, b7, b8, b9, ca, x, cb, cc, cd int32
	y = 0
	ak = m.G1
	if ak == 2 {
		goto g
	}
	i = l0
	o = l1
	E = y
	F = y
h:
	at = m.G1
	if at == 2 {
		goto i
	}
	d = y
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	e = o
	c = E
	q = F
l:
	aC = m.G1
	if e != 0 {
		goto m
	}
	H = 1
n:
	if H != 0 {
		goto o
	}
	K = i
p:
	aH = m.G1
	if aH != 0 {
		goto q
	}
	r = c + 12
r:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
	W = r
t:
	bf = m.G1
	if bf != 0 {
		goto u
	}
	t = c + 8
v:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
	ag = t
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	v = ag
z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	h = e
B:
	bS = m.G1
	if bS == 0 {
		goto C
	}
	w = v
D:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
	D = w
F:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 5) != 0 {
		goto G
	}
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	ai = q
J:
	aj = ai
K:
	b4 = m.G1
	if b4 == 0 {
		goto L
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
	n = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+12))
	as = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i = ap
	o = as
	E = aq
	F = ar
	goto h
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = l
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = q
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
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
	p = aB - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	G = 2
	e = base.B2i32(o != G)
	c = p
	q = G
	goto l
m:
	H = aC
	goto n
o:
	aD = m.G1
	I = 0
	if base.B2i32(aD == I)|base.B2i32(d == I) != 0 {
		goto M
	}
	J = i
N:
	aG = m.G1
	if aG == 0 {
		aj = q
		goto K
	}
	K = J
	goto p
M:
	m.StepsLeft = b - 1
	aE = Fn6160(m, i)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		j = i
		k = e
		l = 0
		goto a
	}
	J = aE
	goto N
q:
	r = K
	goto r
s:
	z = 0
	aJ = m.G1
	if aJ == 2 {
		goto O
	}
	s = r
	N = z
P:
	aQ = m.G1
	if aQ == 2 {
		goto Q
	}
	O = z
R:
	aX = m.G1
	if aX == 0 {
		goto S
	}
	f = N
	Q = z
T:
	aY = m.G1
	if aY == 0 {
		goto U
	}
V:
	a0 = m.G1
	R = 0
	if base.B2i32(a0 == R)|base.B2i32(O == R) != 0 {
		goto W
	}
	A = f
X:
	a3 = m.G1
	if a3 == 0 {
		goto Y
	}
Z:
	S = A
aa:
	a4 = m.G1
	if a4 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = 1
	be = m.G1
	if be == V {
		j = r
		k = e
		l = V
		goto a
	}
	W = U
	goto t
O:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 8
	aN = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	aP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	s = aO
	N = aP
	goto P
ac:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(T))) = s
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = f
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 8
	U = 0
	goto b
Q:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	O = aW
	goto R
S:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	f = P
	Q = base.B2i32(P == 0)
	goto T
U:
	if Q != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aZ&31 == 5 {
		S = f
		goto aa
	}
c:
	goto V
W:
	m.StepsLeft = b - 1
	a1 = Fn7627(m, f, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto ac
	}
	A = a1
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(s))) = A
	goto Z
ab:
	U = S
	goto b
u:
	t = W
	goto v
w:
	B = 0
	bh = m.G1
	if bh == 2 {
		goto ad
	}
	u = t
	Y = B
ae:
	bo = m.G1
	if bo == 2 {
		goto af
	}
	Z = B
ag:
	bv = m.G1
	if bv == 0 {
		goto ah
	}
	g = Y
	ab = B
ai:
	bw = m.G1
	if bw == 0 {
		goto aj
	}
ak:
	by = m.G1
	ac = 0
	if base.B2i32(by == ac)|base.B2i32(Z == ac) != 0 {
		goto al
	}
	C = g
am:
	bB = m.G1
	if bB == 0 {
		goto an
	}
ao:
	ad = C
ap:
	bC = m.G1
	if bC == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bM = m.G1
	if bM == 1 {
		j = t
		k = e
		l = 2
		goto a
	}
	ag = af
	goto x
ad:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	bn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	u = bm
	Y = bn
	goto ae
ar:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = u
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = g
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	af = 0
	goto d
af:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	Z = bu
	goto ag
ah:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	g = aa
	ab = base.B2i32(aa == 0)
	goto ai
aj:
	if ab != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if bx&31 == 5 {
		ad = g
		goto ap
	}
e:
	goto ak
al:
	m.StepsLeft = b - 1
	bz = Fn7627(m, g, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto ar
	}
	C = bz
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(u))) = C
	goto ao
aq:
	af = ad
	goto d
y:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = bO
	goto z
A:
	m.StepsLeft = b - 1
	bQ = Fn6156(m, v, 25268630)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = v
		k = e
		l = 3
		goto a
	}
	h = bQ
	goto B
C:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = bT
	goto D
E:
	m.StepsLeft = b - 1
	bV = Fn6156(m, w, 25257512)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		j = w
		k = h
		l = 4
		goto a
	}
	D = bV
	goto F
G:
	m.StepsLeft = b - 1
	Fn6027(m, h, D)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		j = D
		k = h
		l = 5
		goto a
	}
	goto H
I:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if b0 != 84 {
		goto f
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if b1 != 90 {
		goto f
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if b2 == 0 {
		ah = 0
		*(*int32)(unsafe.Add(a, _consts[56])) = ah
		*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(ah)
	}
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = b3
	goto J
L:
	m.G0 = c + 16
	m.StepsLeft = b
	return aj
}
func Fn6170(m *base.Module, l0 int32, l1 int32) int32 {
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
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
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
	a5 = Fn9621(m, d, c)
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
	bf = *(*int32)(unsafe.Add(a, _consts[29]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bB = Fn10838(m, C, o, 140, D)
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
	if bG != 3682 {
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
	bI = Fn10839(m, o, 140, V, t)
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
func Fn6208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cD = Fn7627(m, l, 5, 25250458, 3377)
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
	c7 = Fn7980(m)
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
	da = Fn5617(m, 0, 16, 27862012)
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
	if aA == 27862012 {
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
	Fn5081(m, P, 27862012)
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
	dR = Fn7981(m, dQ, ax, ay)
	a = m.M
	b = m.StepsLeft
	br = g
	goto l
aV:
	bm = bl
	goto aW
aR:
	m.StepsLeft = b - 1
	Fn5082(m, g, 25217163)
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
	if aC == 27862012 {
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
	Fn5081(m, z, 27862012)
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
	Fn7982(m, V)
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
	Fn5082(m, A, 25217163)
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
	if aK == 27862012 {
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
	Fn5081(m, ab, 27862012)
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
	Fn7983(m, fe)
	a = m.M
	b = m.StepsLeft
	goto o
bI:
	bK = bJ
	goto bJ
bE:
	m.StepsLeft = b - 1
	Fn5082(m, h, 25217163)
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
	if aN == 27862012 {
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
	Fn5081(m, E, 27862012)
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
	Fn7984(m, ah)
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
	Fn5082(m, F, 25217163)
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
	gd = Fn9106(m, e, 2, ak, bZ)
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
	gg = Fn6202(m, al)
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
func Fn6305(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	am = Fn5704(m, k, y)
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
		as = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn5041(m, u, 25291056, 0)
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
func Fn6511(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aF, aG, aH, aI, aJ, k, aK, aL, aM, c, ah, ai, aN, aO, aP int32
	var aQ, aR, aS, aT, i, aU, aV, aj, aW, v, j, aX, ak, aY, aZ, w int32
	var a0, al, am, N, a1, a2, an, a3, f, a4, a5, x, a6, O, a7, a8 int32
	var a9, ba, bb, P, bc, bd, be, y, ao, ap, bf, bg, bh, bi, bj, bk int32
	var bl, aq, bm, bn, Q, R, z, bo, ar, bp, bq, A, br, as, bs, bt int32
	var bu, bv, bw, bx, S, by, bz, bA, bB, bC, bD, bE, bF, bG, B, bH int32
	var bI, bJ, T, U, bK, C, D, bL, V, at, bM, W, bN, bO, bP, bQ int32
	var bR, X, bS, bT, bU, h, au, av, bV, bW, bX, bY, bZ, b0, b1, E int32
	var b2, b3, b4, b5, F, l, b6, aw, b7, b8, n, b9, G, ca, cb, cc int32
	var H, cd, ce, ax, cf, Y, cg, ch, ci, Z, aa, ab, ac, cj, ck, cl int32
	var cm, cn, co, ad, cp, cq, cr, cs, ct, o, p, q, cu, cv, cw, cx int32
	var cy, cz, r, cA, cB, cC int32
	var ay, cD, cE, az, g, cF, d, cG, aA, aB, e, ae, I, af, J, ag int64
	var aC, s, K, aD, aE, t, u int64
	_ = ce
	L = 0
	ay = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	c = l0
	ah = L
	az = ay
	ai = L
	g = ay
h:
	aN = m.G1
	if aN == 2 {
		goto i
	}
	i = L
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	v = ah
	d = az
	j = ai
l:
	aX = m.G1
	ak = 0
	if base.B2i32(aX == ak)|base.B2i32(i == ak) != 0 {
		goto m
	}
	w = v
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	N = w
p:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	f = N
r:
	a4 = m.G1
	if a4 == 0 {
		goto s
	}
	x = c
t:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	e = g
v:
	bC = m.G1
	if bC == 0 {
		goto w
	}
	B = x
	af = d
x:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(i == 3) != 0 {
		goto y
	}
z:
	bJ = m.G1
	if bJ == 0 {
		goto A
	}
	T = B
	U = f
	J = af
	ag = e
d:
	bK = m.G1
	if bK != 0 {
		goto B
	}
	aC = J + 1024
C:
	C = T
	D = U
	s = aC
	K = ag
b:
	bL = m.G1
	if bL == 0 {
		goto D
	}
	V = C
	at = D
	aD = s
	aE = K
E:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 4) != 0 {
		goto F
	}
G:
	ct = m.G1
	if ct == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 28
	aJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cD = *(*int64)(unsafe.Add(a, uint32(k)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	c = aK
	ah = aM
	az = cE
	ai = aL
	g = cD
	goto h
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = q
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = u
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 28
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
	i = aT
	goto j
k:
	aV = m.G0
	aj = aV - 144
	m.G0 = aj
	aW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cF = int64(*(*int32)(unsafe.Add(a, uint32(c+56))))
	v = aW
	d = cF
	j = aj
	goto l
m:
	m.StepsLeft = b - 1
	aY = Fn12432(m, v, j)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		o = c
		p = v
		t = d
		u = g
		q = 0
		goto a
	}
	w = aY
	goto n
o:
	if w != 0 {
		T = c
		U = w
		J = d
		ag = g
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+24))
	am = base.B2i32(al&61440 != 32768)
	if al&61440 != 32768 {
		T = c
		U = am
		J = d
		ag = g
		goto d
	}
	N = am
	goto p
q:
	m.StepsLeft = b - 1
	a2 = Fn6267(m, c)
	a = m.M
	b = m.StepsLeft
	an = 1
	a3 = m.G1
	if a3 == an {
		o = c
		p = N
		t = d
		u = g
		q = an
		goto a
	}
	f = a2
	goto r
s:
	if f < 0 {
		V = c
		at = f
		aD = d
		aE = g
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	x = a5
	goto t
u:
	O = 0
	a7 = m.G1
	if a7 == 2 {
		goto I
	}
	y = x
	ao = O
	ap = O
J:
	bf = m.G1
	if bf == 2 {
		goto K
	}
	aq = O
L:
	bm = m.G1
	if bm == 0 {
		goto M
	}
	R = ao
	z = ap
N:
	bo = m.G1
	ar = 0
	if base.B2i32(bo == ar)|base.B2i32(aq == ar) != 0 {
		goto O
	}
	A = y
P:
	br = m.G1
	if br == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bB = m.G1
	if bB == 1 {
		o = x
		p = f
		t = d
		u = g
		q = 2
		goto a
	}
	e = aB
	goto v
I:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	bd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	be = *(*int32)(unsafe.Add(a, uint32(P)+8))
	y = bc
	ao = be
	ap = bd
	goto J
R:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(S))) = y
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	aB = 0
	goto e
K:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	aq = bl
	goto L
M:
	bn = m.G0
	Q = bn - 16
	m.G0 = Q
	R = Q + 8
	z = Q
	goto N
O:
	m.StepsLeft = b - 1
	bp = Fn12473(m, y, R)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto R
	}
	A = bp
	goto P
Q:
	if A != 0 {
		goto S
	}
	cG = *(*int64)(unsafe.Add(a, uint32(z)+8))
	aA = cG
T:
	m.G0 = z + 16
	aB = aA
	goto e
S:
	if A == 76 {
		goto U
	}
	as = A
V:
	*(*int32)(unsafe.Add(a, _consts[58])) = as
	aA = -1
	goto T
U:
	as = 70
	goto V
w:
	bD = base.B2i32(e < 0)
	if e < 0 {
		C = bD
		D = f
		s = d
		K = e
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(j)+48))
	bE = base.B2i32(ae < e)
	if ae < e {
		C = bE
		D = f
		s = d
		K = e
		goto b
	}
	I = ae - e + d
	bF = base.B2i32(I < 2147483648)
	if I < 2147483648 {
		C = bF
		D = f
		s = I
		K = e
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, _consts[3]))
	B = bG
	af = I
	goto x
y:
	m.StepsLeft = b - 1
	Fn5041(m, B, 25293923, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		o = B
		p = f
		t = af
		u = e
		q = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aC = J
	goto C
D:
	m.G0 = j + 144
	m.StepsLeft = b
	return base.I32_wrap_i64(s)
F:
	W = 0
	bN = m.G1
	if bN == 2 {
		goto W
	}
	h = V
	au = W
	av = W
X:
	bV = m.G1
	if bV == 2 {
		goto Y
	}
	E = W
Z:
	b2 = m.G1
	if b2 == 0 {
		goto aa
	}
	F = au
	l = av
ab:
	b6 = m.G1
	aw = 0
	if base.B2i32(b6 == aw)|base.B2i32(E == aw) != 0 {
		goto ac
	}
	n = F
ad:
	b9 = m.G1
	if b9 != 0 {
		goto ae
	}
	G = base.B2i32(l != 64)
af:
	ca = m.G1
	if ca == 0 {
		goto ag
	}
	H = h
ah:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(E == 1) != 0 {
		goto ai
	}
aj:
	Y = H
f:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(E == 2) != 0 {
		goto ak
	}
al:
	ci = m.G1
	if ci == 0 {
		goto am
	}
an:
	cs = m.G1
	if cs == 1 {
		o = V
		p = at
		t = aD
		u = aE
		q = 4
		goto a
	}
	goto G
W:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	bT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(X)+8))
	h = bS
	au = bU
	av = bT
	goto X
c:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ac
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aa
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	goto an
Y:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	E = b1
	goto Z
aa:
	m.StepsLeft = b - 1
	b3 = Fn5307(m)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	F = b5
	l = b4
	goto ab
ac:
	m.StepsLeft = b - 1
	b7 = Fn5177(m, 25258076, l, F)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		Z = h
		aa = F
		ab = l
		ac = 0
		goto c
	}
	n = b7
	goto ad
ae:
	G = l
	goto af
ag:
	if G != 0 {
		Y = h
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if cb&131072 == 0 {
		Y = h
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, _consts[59]))
	H = cc
	goto ah
ai:
	m.StepsLeft = b - 1
	ce = Fn10666(m, n, H, 27)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cf = m.G1
	if cf == ax {
		Z = H
		aa = n
		ab = G
		ac = ax
		goto c
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5215(m, n)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		Z = Y
		aa = n
		ab = G
		ac = 2
		goto c
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6589(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aD, aE, aF, aG, aH, n, aI, aJ, aK, aL, aM, c, C, i, Q int32
	var j, aN, aO, aP, aQ, aR, aS, aT, k, aU, e, aV, aW, R, S, H int32
	var f, g, aX, D, I, J, aY, T, aZ, a0, U, a1, a2, V, a3, E int32
	var a4, o, W, X, a5, F, a6, a7, a8, a9, ba, Y, bb, bc, d, Z int32
	var bd, be, bf, bg, bh, bi, bj, K, bk, aa, ab, L, p, ac, bl, ad int32
	var ae, bm, h, bn, af, ag, ah, bo, ai, bp, bq, br, aj, N, G, bs int32
	var ak, bt, bu, al, q, r, bv, am, an, bw, bx, O, by, ao, bz, bA int32
	var ap, aq, ar, bB, bC, bD, bE, bF, bG, as, bH, bI, bJ, at, bK, bL int32
	var bM, bN, au, av, aw, ax, ay, bO, l, s, t, u, bP, bQ, bR, az int32
	var aA, aB, aC, bS, bT, P, bU, bV, bW, v, w, x, y, z, bX, bY int32
	var bZ, b0, b1, b2, A, b3, b4, b5 int32
	_ = br
	B = 0
	aD = m.G1
	if aD == 2 {
		goto g
	}
	c = l0
	C = l1
	i = B
	Q = B
	j = B
h:
	aN = m.G1
	if aN == 2 {
		goto i
	}
	k = B
j:
	aU = m.G1
	if aU != 0 {
		goto k
	}
	e = base.B2i32(c == 2)
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	H = i
	f = e
	g = j
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	J = H
p:
	aY = m.G1
	T = 0
	if base.B2i32(aY == T)|base.B2i32(k == T) != 0 {
		goto q
	}
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
	U = J
t:
	a1 = m.G1
	a2 = m.G1
	if a2 != 0 {
		goto u
	}
	V = c + 20
	if g&1 == 0 {
		goto v
	}
	E = V
w:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(E+9))))
	if a4&2 != 0 {
		az = c
		aA = E
		aB = f
		aC = g
		goto x
	}
	o = E
	W = base.B2i32(C == 0)
y:
	if W != 0 {
		goto z
	}
	X = 1
A:
	if X != 0 {
		goto B
	}
C:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	au = c
E:
	av = au
	aw = o
	ax = f
	ay = g
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
	l = av
	s = aw
	t = ax
	u = ay
c:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
I:
	bR = m.G1
	if bR == 0 {
		goto J
	}
	az = l
	aA = s
	aB = t
	aC = u
x:
	bS = m.G1
	if bS == 0 {
		goto K
	}
	P = az
L:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(k == 4) != 0 {
		goto M
	}
N:
	bW = m.G1
	if bW == 0 {
		goto O
	}
	m.StepsLeft = b
	return
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aI
	C = aM
	i = aJ
	Q = aK
	j = aL
	goto h
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = z
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = y
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
	m.StepsLeft = b
	return
i:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	k = aT
	goto j
k:
	e = Q
	goto l
m:
	if e != 0 {
		av = c
		aw = i
		ax = e
		ay = j
		goto F
	}
	if c == 0 {
		l = c
		s = i
		t = e
		u = j
		goto c
	}
	if c&3 != 0 {
		l = c
		s = i
		t = e
		u = j
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW&31 != 12 {
		l = c
		s = i
		t = e
		u = j
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	S = R & -2
	H = S
	f = S
	g = R
	goto n
o:
	D = H
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 27750640 {
		U = D
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if I != 0 {
		D = I
		goto P
	}
	J = I
	goto p
q:
	m.StepsLeft = b - 1
	Fn5081(m, f, 27750640)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		v = c
		w = J
		x = f
		y = g
		z = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	o = U
	W = C
	goto y
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	E = a3
	goto w
z:
	X = a1
	goto A
B:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 1) != 0 {
		goto Q
	}
R:
	goto C
Q:
	F = 0
	a6 = m.G1
	if a6 == 2 {
		goto S
	}
	d = o
	Z = F
T:
	bd = m.G1
	if bd == 2 {
		goto U
	}
	K = F
V:
	bk = m.G1
	if bk == 0 {
		goto W
	}
	L = F
	p = Z
	ac = F
X:
	bl = m.G1
	if bl == 0 {
		goto Y
	}
	ae = L
Z:
	bm = m.G1
	if bm == 0 {
		goto aa
	}
	N = d
	G = p
ab:
	bs = m.G1
	ak = 0
	if base.B2i32(bs == ak)|base.B2i32(K == ak) != 0 {
		goto ac
	}
	al = N
ad:
	q = al
	r = G
b:
	bv = m.G1
	if bv == 0 {
		goto d
	}
	am = q
	an = r
ae:
	bw = m.G1
	if bw == 0 {
		goto af
	}
	O = am
ag:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(K == 1) != 0 {
		goto ah
	}
ai:
	bA = m.G1
	if bA == 0 {
		goto aj
	}
d:
	at = 1
	bK = m.G1
	if bK == at {
		v = c
		w = o
		x = f
		y = g
		z = at
		goto a
	}
	goto R
S:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	d = bb
	Z = bc
	goto T
e:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ar
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
	goto d
U:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	K = bj
	goto V
W:
	aa = d + 16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	L = ab
	p = aa
	ac = base.B2i32(ab == 0)
	goto X
Y:
	if ac != 0 {
		am = d
		an = p
		goto ae
	}
	ad = L - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	ae = ad
	goto Z
aa:
	if ae != 0 {
		q = d
		r = p
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if h == 0 {
		q = d
		r = h
		goto b
	}
	if h&3 != 0 {
		q = d
		r = h
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if bn&2079 != 5 {
		q = d
		r = h
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af == 0 {
		goto f
	}
	ag = d + 8
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah&2 != 0 {
		goto ak
	}
	ai = ah
al:
	if ai&4 == 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	br = Fn12387(m, bp, bq)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 0
	aj = d + 8
	*(*int64)(unsafe.Add(a, uint32(aj))) = 8589934592
	N = aj
	G = h
	goto ab
ak:
	m.StepsLeft = b - 1
	Fn12697(m, af)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = bo
	goto al
ac:
	m.StepsLeft = b - 1
	bt = Fn9603(m, G)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		ap = N
		aq = G
		ar = 0
		goto e
	}
	al = bt
	goto ad
af:
	bx = *(*int32)(unsafe.Add(a, _consts[60]))
	O = bx
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5041(m, O, 25376816, 0)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bz = m.G1
	if bz == ao {
		ap = O
		aq = an
		ar = ao
		goto e
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	bM = Fn6615(m, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		v = c
		w = o
		x = f
		y = g
		z = 2
		goto a
	}
	au = bM
	goto E
G:
	m.StepsLeft = b
	return
H:
	m.StepsLeft = b - 1
	Fn5082(m, l, 25218793)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		v = l
		w = s
		x = t
		y = u
		z = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bT = *(*int32)(unsafe.Add(a, _consts[61]))
	P = bT
	goto L
M:
	m.StepsLeft = b - 1
	Fn5041(m, P, 25375535, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		v = P
		w = aA
		x = aB
		y = aC
		z = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6655(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, X, Y, Z, aa, ab, v, ac, ad, ae, c, d, D, af, ag, ah int32
	var ai, aj, ak, al, e, am, o, an, w, p, ao, E, x, ap, F, aq int32
	var ar, as, at, au, av, aw, ax, ay, f, az, aA, aB, aC, aD, aE, aF int32
	var G, aG, H, aH, y, aI, I, J, aJ, aK, aL, aM, aN, aO, aP, K int32
	var aQ, aR, aS, aT, aU, z, L, aV, r, aW, q, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, s, a6, a7, a8, a9, ba, bb, bc, bd, N, O, be int32
	var bf, P, bg, bh, bi, bj, bk, bl, Q, bm, bn, bo, bp, bq, R, br int32
	var S, k, bs, bt, t, u, T, U, bu, bv, bw, bx, by, l, n, bz int32
	var bA, bB, V, W, bC, bD, A, bE, bF, bG, g, h, i, j, bH, bI int32
	var bJ, bK, bL, bM, B, bN, bO, bP int32
	C = 0
	X = m.G1
	if X == 2 {
		goto f
	}
	c = l0
	d = l1
	D = C
g:
	af = m.G1
	if af == 2 {
		goto h
	}
	e = C
i:
	am = m.G1
	if am != 0 {
		goto j
	}
	o = base.B2i32(c == 0)
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	p = o
m:
	ao = m.G1
	if p != 0 {
		goto n
	}
	E = 1
o:
	x = 0
	ap = m.G1
	if base.B2i32(ap == x)|base.B2i32(e == x) != 0 {
		goto p
	}
	F = x
q:
	if F != 0 {
		goto r
	}
s:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	r = p
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
	q = r
w:
	aX = m.G1
	if aX|q != 0 {
		goto x
	}
	k = d >> 1
y:
	bs = m.G1
	bt = m.G1
	if bt != 0 {
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t&2048 != 0 {
		l = k
		n = t
		goto b
	}
	u = t
	T = base.B2i32(t&16415 != 16389)
A:
	if T != 0 {
		goto B
	}
	U = 1
C:
	if U != 0 {
		goto D
	}
E:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	by = m.G1
	if by == 0 {
		goto H
	}
	l = k
	n = u
b:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
J:
	bB = m.G1
	if bB == 0 {
		goto K
	}
	V = l
	W = n
L:
	bC = m.G1
	if bC == 0 {
		goto M
	}
	A = c
N:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
P:
	bG = m.G1
	if bG == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = ac
	d = ae
	D = ad
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = j
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	m.StepsLeft = b
	return 0
h:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	e = al
	goto i
j:
	o = D
	goto k
l:
	if o != 0 {
		l = d
		n = o
		goto b
	}
	if c&3 != 0 {
		l = d
		n = o
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w&2048 != 0 {
		l = d
		n = w
		goto b
	}
	p = base.B2i32(w&16415 != 16389)
	goto m
n:
	E = ao
	goto o
p:
	F = E
	goto q
r:
	m.StepsLeft = b - 1
	Fn9522(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		g = c
		h = d
		i = p
		j = 0
		goto a
	}
	goto s
t:
	as = m.G1
	if as == 2 {
		goto R
	}
	f = d
S:
	az = m.G1
	if az == 2 {
		goto T
	}
	G = 0
U:
	aG = m.G1
	if aG == 0 {
		goto V
	}
	y = f
W:
	aI = m.G1
	I = 0
	if base.B2i32(aI == I)|base.B2i32(G == I) != 0 {
		goto X
	}
Y:
	aK = m.G1
	if aK == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = 1
	aV = m.G1
	if aV == L {
		g = c
		h = d
		i = p
		j = L
		goto a
	}
	r = z
	goto u
R:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	f = ay
	goto S
aa:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = J
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	K = 4
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + K
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = y
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + K
	z = 0
	goto c
T:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	G = aF
	goto U
V:
	if f&1 != 0 {
		goto ab
	}
	if f == 0 {
		goto d
	}
	if f&2 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H&31 != 10 {
		goto d
	}
	z = base.B2i32(H&8192 == 0)
	goto c
ab:
	z = int32(uint32(f) >> 31)
	goto c
d:
	aH = *(*int32)(unsafe.Add(a, _consts[33]))
	y = aH
	goto W
X:
	J = 0
	m.StepsLeft = b - 1
	Fn5041(m, y, 25218600, J)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto aa
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if r != 0 {
		V = d
		W = r
		goto L
	}
	q = base.B2i32(d&1 == 0)
	goto w
x:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto ac
	}
	S = d
ad:
	k = S
	goto y
ac:
	aZ = m.G1
	if aZ == 2 {
		goto ae
	}
	s = d
af:
	a6 = m.G1
	a7 = m.G1
	if a7 == 2 {
		goto ag
	}
	N = 0
ah:
	if base.B2i32(a6 == 0)|base.B2i32(N == 0) != 0 {
		goto ai
	}
	P = s
aj:
	bg = m.G1
	if bg == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	br = m.G1
	if br == 1 {
		g = c
		h = d
		i = q
		j = 2
		goto a
	}
	S = R
	goto ad
ae:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	s = a5
	goto af
al:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = O
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + Q
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = s
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + Q
	R = 0
	goto e
ag:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	N = bd
	goto ah
ai:
	O = 0
	m.StepsLeft = b - 1
	be = Fn7438(m, s, O)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto al
	}
	P = be
	goto aj
ak:
	R = P
	goto e
z:
	u = q
	T = q
	goto A
B:
	U = bs
	goto C
D:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 3) != 0 {
		goto am
	}
an:
	goto E
am:
	m.StepsLeft = b - 1
	Fn9522(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		g = c
		h = k
		i = u
		j = 3
		goto a
	}
	goto an
F:
	m.StepsLeft = b - 1
	Fn6618(m, c, k)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		g = c
		h = k
		i = u
		j = 4
		goto a
	}
	goto G
H:
	m.StepsLeft = b
	return c
I:
	m.StepsLeft = b - 1
	Fn5185(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		g = c
		h = l
		i = n
		j = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bD = *(*int32)(unsafe.Add(a, _consts[6]))
	A = bD
	goto N
O:
	m.StepsLeft = b - 1
	Fn5041(m, A, 25376002, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		g = A
		h = V
		i = W
		j = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = Fn6612(m, r)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[33]))
	B = a1
	goto P
Q:
	O = 0
	m.StepsLeft = b - 1
	Fn5041(m, B, 25218600, O)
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
	by = Fn7438(m, t, T)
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
	Fn6689(m, e, z, u, A)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[5]))
	x = b7
	goto ak
al:
	E = 1
	m.StepsLeft = b - 1
	b9 = Fn4179(m, x, E, E)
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
	cp = *(*int32)(unsafe.Add(a, _consts[6]))
	G = cp
	goto G
H:
	m.StepsLeft = b - 1
	Fn5041(m, G, 25376053, 0)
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
func Fn6759(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, au, av, aw, ax, ay, e, az, aA, aB, aC, aD, aE, aF, aG, q int32
	var N, O, P, Q, R, S, T, aH, aI, aJ, aK, aL, aM, aN, U, aO int32
	var aP, V, W, c, r, X, s, Y, Z, t, u, aQ, aa, ab, ac, ad int32
	var ae, aR, v, g, w, x, aS, af, aT, ag, aU, I, J, ah, aV, aW int32
	var aX, ai, aj, k, ak, h, i, al, am, aY, an, ao, j, y, l, aZ int32
	var ap, a0, n, z, a1, aq, a2, a3, o, A, a4, ar, as, K, L, a5 int32
	var p, B, C, D, E, F, G, H, a6, at, a7, a8, a9, ba, bb, bc int32
	var f, bd, be, bf int32
	d = 0
	au = m.G1
	if au == 2 {
		goto c
	}
	q = l0
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
	T = d
d:
	aH = m.G1
	if aH == 2 {
		goto e
	}
	U = d
f:
	aO = m.G1
	if aO == 0 {
		goto g
	}
	V = O
	W = P
h:
	c = q
	r = N
	X = V
	s = W
	Y = Q
	Z = R
	t = S
	u = T
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	v = X
	g = s
	w = Y
	x = Z
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	ai = v
	aj = w
	k = x
m:
	ak = r
	h = ai
	i = aj
	al = t
	am = u
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = m.G1
	if aY == 0 {
		goto o
	}
	j = ak
	y = al
	l = am
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
	n = y
	z = l
r:
	a1 = m.G1
	aq = 0
	if base.B2i32(a1 == aq)|base.B2i32(U == aq) != 0 {
		goto s
	}
t:
	a3 = m.G1
	if a3 == 0 {
		K = n
		L = z
		goto u
	}
	o = n
	A = z
b:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	as = o
w:
	K = as
	L = A
u:
	a5 = m.G1
	if a5 == 0 {
		goto x
	}
	p = c
	B = j
	C = h
	D = g
	E = i
	F = k
	G = K
	H = L
a:
	a6 = m.G1
	if p != 0 {
		goto y
	}
	at = 1
z:
	if at == 0 {
		c = p
		r = B
		X = C
		s = D
		Y = E
		Z = F
		t = G
		u = H
		goto i
	}
A:
	m.StepsLeft = b
	return
c:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 32
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+28))
	q = az
	N = aG
	O = aA
	P = aB
	Q = aC
	R = aD
	S = aE
	T = aF
	goto d
B:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = j
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 32
	m.StepsLeft = b
	return
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	U = aN
	goto f
g:
	aP = base.B2i32(q == 0)
	if q == 0 {
		goto A
	}
	V = aP
	W = 0
	goto h
j:
	aa = c + 12
	ab = (s + aa) & 3
	if ab != 0 {
		goto C
	}
	ac = 0
D:
	ad = s + ac
	ae = ad + 40
	aR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = ad
	g = ae
	w = aa
	x = base.B2i32(uint32(aR) < uint32(ae))
	goto k
C:
	ac = 4 - ab
	goto D
l:
	if x == 0 {
		goto E
	}
	ag = x
F:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	p = aU
	B = r
	C = v
	D = 0
	E = w
	F = ag
	G = t
	H = u
	goto a
G:
	I = v + w
	J = I + 24
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	aV = base.B2i32(ah == 0)
	if ah == 0 {
		p = c
		B = r
		C = I
		D = g
		E = aV
		F = J
		G = t
		H = u
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I+12)))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[62]))))
	ai = aX + 27755616
	aj = 0
	k = J
	goto m
E:
	af = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aT = base.B2i32(uint32(g) <= uint32(af))
	if uint32(g) <= uint32(af) {
		goto G
	}
	ag = aT
	goto F
o:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ao = an - 67
	j = base.B2i32(19 < uint32(ao))
	y = an
	l = ao
	goto p
q:
	if j != 0 {
		o = y
		A = l
		goto b
	}
	ap = base.B2i32(int32(1)<<(uint(l)%32)&589857 == 0)
	if int32(1)<<(uint(l)%32)&589857 == 0 {
		o = y
		A = ap
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	n = a0 + i
	z = ap
	goto r
s:
	m.StepsLeft = b - 1
	Fn5681(m, n)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto B
	}
	goto t
v:
	ar = base.B2i32(o == 0)
	if o == 0 {
		p = c
		B = j
		C = h
		D = g
		E = i
		F = k
		G = ar
		H = A
		goto a
	}
	as = ar
	goto w
x:
	ak = j
	h = h + 1
	i = i + 4
	al = K
	am = L
	goto n
y:
	at = a6
	goto z
}
func Fn6969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	ao = Fn6742(m, i, 36)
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
	av = Fn6941(m, f, h, j, c, k, l, n, o, p)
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
func Fn7085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aV = Fn9622(m, c, d)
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
	aZ = Fn9477(m, c)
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
	a3 = Fn9477(m, d)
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
	a6 = Fn9477(m, t)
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
	ba = Fn3971(m, 2, k)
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
	bj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = bi
	aj = bn
	ak = bm
	z = bj
	L = bk
	A = bl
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
	bA = Fn5803(m, D, u, 4, C)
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
	bE = Fn7607(m, e)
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
	Fn8321(m, Z)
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
func Fn7324(m *base.Module, l0 int32, l1 int32) float64 {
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
	bh = Fn4209(m, c, as, at)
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
	bB = *(*int32)(unsafe.Add(a, _consts[5]))
	L = bB
	goto P
Q:
	ae = 1
	m.StepsLeft = b - 1
	bD = Fn4179(m, L, ae, ae)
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
	cd = Fn4280(m, e, aP, d)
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
	cg = Fn4198(m, T)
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
	ck = Fn7632(m, d)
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
	cp = Fn4273(m, U, W, X, V)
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
	cs = Fn4198(m, Y)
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
	cZ = Fn7652(m, f)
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
	cK = *(*int32)(unsafe.Add(a, _consts[63]))
	al = cK
	goto E
F:
	m.StepsLeft = b - 1
	Fn5041(m, al, 25248437, 0)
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
func Fn7466(m *base.Module, l0 int32, l1 int32) int32 {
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
	a2 = Fn4243(m, c, d)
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
	cD = Fn12605(m, G, n+8)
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
	bq = Fn4237(m, ab)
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
	bt = Fn4198(m, v)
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
	bw = Fn4243(m, k, P)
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
	z = 3560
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
	b4 = Fn5656(m, A)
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
	b7 = Fn5262(m)
	a = m.M
	b = m.StepsLeft
	Y = b7
	goto ak
al:
	m.StepsLeft = b - 1
	b9 = Fn10211(m, z, T, X, U, 0, Y)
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
	cq = Fn4243(m, h, c)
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
func Fn7501(m *base.Module, l0 int32) int32 {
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
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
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
	bQ = Fn10830(m, k, W, aB)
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
	cb = *(*int32)(unsafe.Add(a, _consts[5]))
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
	cu = Fn10830(m, o, aa, aL)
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
	c7 = Fn10854(m, H, ai, aj, ak, 10, aZ)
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
	ao = 25226104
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
	dJ = Fn4460(m, O)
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
	dM = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	a7 = Fn7584(m, N)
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
	Fn5041(m, as, 25207686, i)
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
func Fn7545(m *base.Module, l0 int32, l1 int32) int32 {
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
	a1 = Fn3971(m, ad, l)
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
	bo = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	bp = Fn5760(m, 24)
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
	bs = Fn5607(m, p, 8199, 24)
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
	ak = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ak
	F = ak
	goto V
W:
	m.StepsLeft = b - 1
	bx = Fn5606(m, F, E, 7, 24)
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
	bB = Fn5704(m, 0, 4)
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
	bT = Fn3989(m, h, I)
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
	bY = Fn3989(m, h, J)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = b2
	goto G
H:
	m.StepsLeft = b - 1
	Fn5041(m, Y, 25283957, e)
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
func Fn7578(m *base.Module, l0 int32, l1 int32) int32 {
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
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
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
	a5 = Fn9621(m, d, c)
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
	bf = *(*int32)(unsafe.Add(a, _consts[29]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bB = Fn10838(m, C, o, 140, D)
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
	if bG != 3682 {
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
	bI = Fn10839(m, o, 140, V, t)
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
func Fn7650(m *base.Module, l0 int32) float64 {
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
	dK = Fn4239(m, q)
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
	Fn5059(m, 25273405, 0)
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
	Fn5071(m, 25280652, al)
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
	b6 = Fn5085(m, k)
	a = m.M
	b = m.StepsLeft
	H = b6
	goto as
at:
	m.StepsLeft = b - 1
	Fn5084(m, k, H, F)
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
	dN = Fn4239(m, t)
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
	Fn5059(m, 25273405, 0)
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
	Fn5071(m, 25280652, aD)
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
	di = Fn5085(m, l)
	a = m.M
	b = m.StepsLeft
	P = di
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5084(m, l, P, N)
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
func Fn7689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aJ = *(*int32)(unsafe.Add(a, _consts[64]))
	E = aJ
	goto w
x:
	m.StepsLeft = b - 1
	aL = Fn3969(m, E, v)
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
	a3 = Fn7622(m, t, x)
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
	Fn10973(m, t, c, y, y, y)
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
	a8 = Fn9959(m, c)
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
	ba = Fn3989(m, d, z)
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
	bd = Fn9937(m, c)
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
	bh = Fn9959(m, i)
	a = m.M
	b = m.StepsLeft
	X = bh
	goto X
Q:
	m.StepsLeft = b - 1
	bj = Fn3989(m, d, A)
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
func Fn7756(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ad, ae, af, ag, ah, g, ai, aj, ak, al, am, an, E, d, F int32
	var j, G, x, ao, ap, aq, ar, as, at, au, k, av, aw, H, y, I int32
	var ax, ay, J, az, f, c, p, aA, K, L, aB, aC, aD, aE, aF, N int32
	var aG, aH, q, O, aI, z, aJ, aK, aL, aM, aN, aO, aP, aQ, P, aR int32
	var aS, A, aT, Q, aU, aV, B, aW, aX, aY, aZ, a0, a1, R, a2, a3 int32
	var a4, S, a5, l, a6, a7, n, T, a8, C, a9, ba, e, bb, r, bc int32
	var U, bd, be, o, bf, V, W, X, bg, bh, bi, bj, bk, bl, bm, Y int32
	var bn, bo, D, s, bp, bq, br, bs, bt, bu, bv, Z, bw, bx, aa, by int32
	var ab, bz, bA, bB, bC, bD, bE, bF, bG, ac, bH, bI, bJ, bK, bL, t int32
	var u, v, w, bM, bN, bO, bP, bQ, bR, h, bS, bT, bU int32
	i = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	E = l0
	d = l1
	F = i
	j = i
	G = i
	x = i
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	k = i
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	f = E
	c = F
	p = G
j:
	aA = m.G1
	K = 0
	if base.B2i32(aA == K)|base.B2i32(k == K) != 0 {
		goto k
	}
	l = x
l:
	a6 = m.G1
	a7 = m.G1
	if a7 != 0 {
		goto m
	}
	n = base.B2i32(c < 0)
n:
	if n != 0 {
		goto o
	}
	T = 1
p:
	if T != 0 {
		goto q
	}
	W = n
	X = j
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(k == 3) != 0 {
		goto u
	}
v:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = *(*int32)(unsafe.Add(a, uint32(g)+20))
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = ai
	d = an
	F = aj
	j = ak
	G = al
	x = am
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
	h = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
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
	k = au
	goto h
i:
	aw = m.G0
	H = 16
	y = aw - H
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d
	I = d + H
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ax&32 != 0 {
		goto x
	}
	J = I
y:
	az = *(*int32)(unsafe.Add(a, uint32(d+12)))
	f = y
	c = az
	p = J
	goto j
x:
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ay
	goto y
k:
	L = 0
	aB = m.G1
	if aB == 2 {
		goto z
	}
	q = d
	O = L
A:
	aI = m.G1
	if aI != 0 {
		goto B
	}
	z = 0
C:
	aJ = m.G1
	aK = m.G1
	if aK == 2 {
		goto D
	}
	P = L
E:
	if base.B2i32(aJ == 0)|base.B2i32(P == 0) != 0 {
		goto F
	}
	A = q
G:
	aT = m.G1
	if aT == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G1
	if a5 == 1 {
		t = d
		u = j
		v = x
		w = 0
		goto a
	}
	l = S
	goto l
I:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = z
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	S = 0
	goto c
z:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 8
	aF = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	aH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	q = aG
	O = aH
	goto A
B:
	z = O
	goto C
D:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	P = aQ
	goto E
F:
	m.StepsLeft = b - 1
	aR = Fn4566(m, q)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto I
	}
	A = aR
	goto G
H:
	if A < 0 {
		B = z
		goto d
	}
	Q = A & 16777215
	aU = *(*int32)(unsafe.Add(a, _consts[65]))
	if aU <= Q {
		B = 0
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(Q<<4)+uint32(_consts[36])))
	B = aV
d:
	S = B
	goto c
m:
	n = d
	goto n
o:
	T = a6
	goto p
q:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(k == 1) != 0 {
		goto J
	}
	e = n
K:
	bb = m.G1
	if bb != 0 {
		goto L
	}
	r = c + 1
M:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 2) != 0 {
		goto N
	}
	o = r
O:
	bf = m.G1
	if bf == 0 {
		goto P
	}
	W = e
	X = o
	goto r
J:
	C = 1
	m.StepsLeft = b - 1
	a9 = Fn5619(m, C, 16)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == C {
		t = n
		u = j
		v = l
		w = C
		goto a
	}
	e = a9
	goto K
L:
	r = j
	goto M
N:
	U = 1
	m.StepsLeft = b - 1
	bd = Fn5619(m, r, U)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == U {
		t = e
		u = r
		v = l
		w = 2
		goto a
	}
	o = bd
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
	V = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.G0 = f + 16
	m.StepsLeft = b
	return e
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	goto t
u:
	bi = m.G1
	if bi == 2 {
		goto Q
	}
	D = 25284569
	s = f
R:
	bp = m.G1
	if bp == 2 {
		goto S
	}
	Z = 0
T:
	bw = m.G1
	if bw == 0 {
		goto U
	}
V:
	by = m.G1
	ab = 0
	if base.B2i32(by == ab)|base.B2i32(Z == ab) != 0 {
		goto W
	}
X:
	bA = m.G1
	if bA == 0 {
		goto Y
	}
Z:
	bK = m.G1
	if bK == 1 {
		t = W
		u = X
		v = l
		w = 3
		goto a
	}
	goto v
Q:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	bo = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	D = bn
	s = bo
	goto R
aa:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = D
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = s
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
	goto Z
S:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	Z = bv
	goto T
U:
	bx = m.G0
	aa = bx - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = s
	goto V
W:
	m.StepsLeft = b - 1
	Fn5069(m, D, s)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto aa
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	aa = Fn7775(m, g, s, h, s, f)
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
	af = Fn7371(m, n, 85, 84, 4)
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
func Fn7890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var v, J, K, q, r, L, N, h, s, w, O, P, Q, R, S, T int64
	var x, y int64
	var U, V, W, X, Y, c, Z, aa, ab, ac, ad, ae, af, f, i, j int32
	var k, g, l, n, ag, ah, ai, aj, ak, al, am, t, an, z, A, ao int32
	var ap, o, aq, B, ar, u, p, as, at, C, au, b, av, D, E, aw int32
	var F, G, H, I, ax, ay, az, aA, aB, aC, d, aD, aE, aF int32
	v = 0
	U = m.G1
	if U == 2 {
		goto b
	}
	f = l0
	i = l1
	j = l2
	k = l3
	g = l4
	l = l5
	n = l6
	q = v
	r = v
c:
	ag = m.G1
	if ag == 2 {
		goto d
	}
	t = 0
e:
	an = m.G1
	z = 0
	if base.B2i32(an == z)|base.B2i32(t == z) != 0 {
		goto f
	}
	o = j
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	u = i
	p = k
	h = q
	s = r
i:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(t == 1) != 0 {
		goto j
	}
	b = p
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 44
	Y = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = *(*int64)(unsafe.Add(a, uint32(c)+28))
	K = *(*int64)(unsafe.Add(a, uint32(c)+36))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = Z
	i = af
	j = aa
	k = ab
	g = ac
	l = ad
	n = ae
	q = J
	r = K
	goto c
a:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = I
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = y
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 44
	m.StepsLeft = e
	return 0
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	t = am
	goto e
f:
	A = 0
	m.StepsLeft = e - 1
	ao = Fn7775(m, f, i, j, A, k)
	a = m.M
	e = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		F = i
		G = j
		H = k
		x = q
		y = r
		I = A
		goto a
	}
	o = ao
	goto g
h:
	B = n + 8
	L = *(*int64)(unsafe.Add(a, uint32(B)))
	N = *(*int64)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(f+204)))
	u = B
	p = ar
	h = N
	s = L
	goto i
j:
	m.StepsLeft = e - 1
	at = Fn7371(m, p, 104, 76, 4)
	a = m.M
	e = m.StepsLeft
	C = 1
	au = m.G1
	if au == C {
		F = u
		G = o
		H = p
		x = h
		y = s
		I = C
		goto a
	}
	b = at
	goto k
l:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = w
	*(*int64)(unsafe.Add(a, uint32(b+12))) = w
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 26624
	*(*int64)(unsafe.Add(a, uint32(b+12))) = s
	*(*int64)(unsafe.Add(a, uint32(b+4))) = h
	*(*int32)(unsafe.Add(a, uint32(b+24))) = o
	*(*int32)(unsafe.Add(a, uint32(o+32))) = b
	D = f + 208
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = E
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw&32767 | base.I32_wrap_i64(h)<<15
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
	O = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = O
	P = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b+28))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = R
	S = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = S
	T = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b+68))) = T
	m.StepsLeft = e
	return b
}
func Fn7897(m *base.Module, l0 int32, l1 int32) {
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
	K = 27854444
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
	bf = Fn5780(m, 48)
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
	bi = Fn5780(m, 24)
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
	by = Fn9388(m, u, e, k)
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
	bF = Fn9391(m, w, e, x)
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
	B = 25289082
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
	b7 = Fn10981(m)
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
	cb = Fn5049(m, aw, z, A, B, n)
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
	ce = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	cf = *(*int32)(unsafe.Add(a, _consts[40]))
	X = cf
	Y = g + 12
	Z = ce
	goto ah
ai:
	aa = 1
	m.StepsLeft = b - 1
	ch = Fn10958(m, Z, X, aa, Y)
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
func Fn8018(m *base.Module, l0 int32) int32 {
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
	Fn7779(m, b, p, 25190707)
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
	aq = Fn7989(m, b, t)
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
	az = Fn8020(m, b, 314, J, 10, J)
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
func Fn8028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	D = 25195669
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
	bR = Fn10981(m)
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
	bV = Fn5049(m, aw, B, C, D, l)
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
	bY = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	bZ = *(*int32)(unsafe.Add(a, _consts[40]))
	O = bZ
	P = f + 12
	Q = bY
	goto N
O:
	R = 1
	m.StepsLeft = b - 1
	b1 = Fn10958(m, Q, O, R, P)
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
	Z = 25262666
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
	U = 25256474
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
	G = 25204865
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
	cD = Fn10981(m)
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
	cH = Fn5049(m, aY, E, F, G, u)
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
	cK = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ah
	cL = *(*int32)(unsafe.Add(a, _consts[40]))
	ai = cL
	aj = h + 12
	ak = cK
	goto aJ
aK:
	al = 1
	m.StepsLeft = b - 1
	cN = Fn10958(m, ak, ai, al, aj)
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
func Fn8255(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = 27855916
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
	Fn5081(m, C, l)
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
	Fn5082(m, c, S)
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
	bD = *(*int32)(unsafe.Add(a, _consts[66]))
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
	bU = Fn10647(m, H, T, 2)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[67]))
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
	cp = Fn10647(m, K, U, 2)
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
	cF = Fn7412(m, h)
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
	cK = Fn7412(m, d)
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
func Fn8316(m *base.Module, l0 int32) {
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
	F = 3984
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
	a6 = Fn9408(m, E, 4434, I, G, I)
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
	bq = Fn9388(m, t, l, 0)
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
	Fn8318(m, x)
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
	Fn5805(m, c-12, 24)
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
func Fn8521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ab, ac, ad, ae, af, l, ag, ah, ai, aj, ak, d, g, H, w int32
	var x, al, am, an, ao, ap, aq, ar, f, as, at, I, e, au, J, av int32
	var aw, c, ax, ay, K, L, az, N, aA, aB, O, aC, P, aD, Q, aE int32
	var R, o, p, aF, aG, aH, y, aI, S, q, aJ, aK, r, aL, aM, aN int32
	var T, s, U, aO, aP, t, aQ, aR, aS, z, aT, A, V, aU, W, aV int32
	var aW, aX, aY, aZ, B, a0, a1, a2, u, C, D, a3, a4, a5, a6, a7 int32
	var a8, a9, E, ba, X, bb, bc, F, bd, Y, be, bf, Z, aa, bg, bh int32
	var bi, bj, bk, bl, G, bm, bn, bo, bp, bq, h, i, j, k, br, bs int32
	var bt, bu, bv, bw, n, bx, by, bz int32
	v = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	d = l0
	g = l1
	H = l2
	w = v
	x = v
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	f = v
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	e = H
h:
	au = m.G1
	J = 0
	if base.B2i32(au == J)|base.B2i32(f == J) != 0 {
		goto i
	}
	c = w
j:
	ax = m.G1
	ay = m.G1
	if ay != 0 {
		goto k
	}
	K = base.B2i32(2 <= uint32(d))
l:
	if K != 0 {
		goto m
	}
	L = 1
n:
	if L != 0 {
		goto o
	}
	A = d
	V = g
p:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(f == 5) != 0 {
		goto q
	}
r:
	bq = m.G1
	if bq == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = ag
	g = ak
	H = ah
	w = ai
	x = aj
	goto d
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = k
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = x
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 20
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
	f = ar
	goto f
g:
	at = m.G0
	I = at - 32
	m.G0 = I
	e = I
	goto h
i:
	m.StepsLeft = b - 1
	av = Fn8506(m)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		h = d
		i = g
		j = w
		k = 0
		goto a
	}
	c = av
	goto j
k:
	K = x
	goto l
m:
	L = ax
	goto n
o:
	az = m.G1
	if d != 0 {
		goto t
	}
	N = 1
u:
	if N != 0 {
		goto v
	}
	S = d
	q = g
w:
	aJ = m.G1
	if aJ == 0 {
		goto x
	}
	r = S
y:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
	T = r
A:
	s = T
	U = q
B:
	aO = m.G1
	if aO == 0 {
		goto C
	}
	t = U
D:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	z = s
F:
	aT = m.G1
	if aT == 0 {
		goto G
	}
	A = z
	V = t
	goto p
t:
	N = az
	goto u
v:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
	P = d
I:
	aD = m.G1
	if aD == 0 {
		goto J
	}
	o = P
	p = g
K:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
	y = o
M:
	aI = m.G1
	if aI == 0 {
		goto N
	}
	S = y
	q = p
	goto w
H:
	m.StepsLeft = b - 1
	aB = Fn8508(m, e, 16, c)
	a = m.M
	b = m.StepsLeft
	O = 1
	aC = m.G1
	if aC == O {
		h = d
		i = g
		j = c
		k = O
		goto a
	}
	P = aB
	goto I
J:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = base.B2i32(1 < uint32(Q))
	if 1 < uint32(Q) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	R = 5
P:
	o = R
	p = aE
	goto K
O:
	R = 4
	goto P
L:
	m.StepsLeft = b - 1
	aG = Fn4205(m, e, o, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		h = o
		i = p
		j = c
		k = 2
		goto a
	}
	y = aG
	goto M
N:
	base.MemoryFill(m, e, int32(0), int32(16))
	s = y
	U = p
	goto B
x:
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	r = aK
	goto y
z:
	m.StepsLeft = b - 1
	aM = Fn7632(m, r)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		h = r
		i = q
		j = c
		k = 3
		goto a
	}
	T = aM
	goto A
C:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	t = aP
	goto D
E:
	m.StepsLeft = b - 1
	aR = Fn8509(m, 27857188, c, s)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		h = s
		i = t
		j = c
		k = 4
		goto a
	}
	z = aR
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	m.G0 = e + 32
	m.StepsLeft = b
	return t
q:
	W = 0
	aV = m.G1
	if aV == 2 {
		goto Q
	}
	u = A
	C = W
	D = 1
R:
	a3 = m.G1
	if a3 == 2 {
		goto S
	}
	E = W
T:
	ba = m.G1
	X = 0
	if base.B2i32(ba == X)|base.B2i32(E == X) != 0 {
		goto U
	}
	F = u
V:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(E == 1) != 0 {
		goto W
	}
X:
	bf = m.G1
	if bf == 0 {
		goto Y
	}
Z:
	bp = m.G1
	if bp == 1 {
		h = A
		i = V
		j = c
		k = 5
		goto a
	}
	goto r
Q:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 12
	aZ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	u = a0
	C = a1
	D = a2
	goto R
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = aa
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	goto Z
S:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	E = a9
	goto T
U:
	m.StepsLeft = b - 1
	bb = Fn10805(m, u, C, D)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		Z = u
		aa = 0
		goto b
	}
	F = bb
	goto V
W:
	m.StepsLeft = b - 1
	Fn5215(m, F)
	a = m.M
	b = m.StepsLeft
	Y = 1
	be = m.G1
	if be == Y {
		Z = F
		aa = Y
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8617(m *base.Module, l0 int32, l1 int32) int32 {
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
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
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
	a5 = Fn9621(m, d, c)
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
	bf = *(*int32)(unsafe.Add(a, _consts[29]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bB = Fn10838(m, C, o, 140, D)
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
	if bG != 3682 {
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
	bI = Fn10839(m, o, 140, V, t)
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
func Fn8676(m *base.Module, l0 int32, l1 int32) int32 {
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
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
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
	a5 = Fn9621(m, d, c)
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
	bf = *(*int32)(unsafe.Add(a, _consts[29]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bB = Fn10838(m, C, o, 140, D)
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
	if bG != 3682 {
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
	bI = Fn10839(m, o, 140, V, t)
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
func Fn8733(m *base.Module, l0 int32, l1 int32) int32 {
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
	a5 = *(*int32)(unsafe.Add(a, _consts[38]))
	if a5 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn12697(m, l)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = C + 16
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	P = c
	goto e
a:
	ba = *(*int32)(unsafe.Add(a, _consts[68]))
	aa = j<<3 + 36
	ab = 52
	if uint32(ab) < uint32(aa) {
		goto y
	}
	o = ab
z:
	bb = base.B2i32(uint32(o) < 513)
	ac = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn12697(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	m.StepsLeft = b - 1
	Fn12697(m, a2)
	a = m.M
	b = m.StepsLeft
	goto H
x:
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	if Y == 0 {
		goto I
	}
	n = Y
J:
	if n == 0 {
		q = n
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a7 != 0 {
		q = n
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n+328)))
	m.StepsLeft = b - 1
	Fn5705(m, a8, l)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	a9 = Fn5587(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, a9, l)
	a = m.M
	b = m.StepsLeft
	goto c
I:
	m.StepsLeft = b - 1
	D = Fn11098(m)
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
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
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
	bB = Fn5604(m, w, t, u, ak, v, N)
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
	Fn5605(m, d)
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
func Fn9306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = *(*int32)(unsafe.Add(a, _consts[69]))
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
	ah = Fn9307(m, c, s, q, r)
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
	D = *(*int32)(unsafe.Add(a, _consts[69]))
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
	ak = *(*int32)(unsafe.Add(a, _consts[69]))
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
func Fn9372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	at = int32(*(*uint16)(unsafe.Add(a, uint32(D)+uint32(_consts[70]))))
	*(*uint16)(unsafe.Add(a, uint32(b+1))) = uint16(at)
	E = int32(12) << (uint(j) % 32)
	au = base.B2i32(uint32(d) < 16)
	if uint32(d) < 16 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[71])))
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
	ax = Fn5780(m, k)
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
	aA = *(*int32)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[71])))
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
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	v = aD
	goto p
q:
	m.StepsLeft = c - 1
	Fn5041(m, v, 25252453, 0)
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
func Fn9624(m *base.Module, l0 int32, l1 int32) int32 {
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
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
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
	a5 = Fn9621(m, d, c)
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
	bf = *(*int32)(unsafe.Add(a, _consts[29]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bB = Fn10838(m, C, o, 140, D)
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
	if bG != 3682 {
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
	bI = Fn10839(m, o, 140, V, t)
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
func Fn9831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bs = Fn9642(m, c, f, r, aE)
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
		u = 28506244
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
	aF = 28507740
aa:
	u = aF
	goto b
Y:
	u = 28506240
	goto b
X:
	u = 28506236
	goto b
Z:
	aF = 28506172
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
	bC = Fn9485(m, G, c, ac)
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
	b1 = Fn11125(m)
	a = m.M
	b = m.StepsLeft
	K = b1
	h = aN
	goto ah
ai:
	aP = 1
	m.StepsLeft = b - 1
	b3 = Fn8733(m, K, aP)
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
	Fn5611(m, e, g)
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
	Fn8723(m, e, aR, L, N)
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
	Fn11126(m, e)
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
	x = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn10880(m, ap, ao, a1, ak)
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
	dt = Fn8746(m, Y, au, av, aw, ax, ay)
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
func Fn9835(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aK, aL, aM, aN, aO, L, aP, aQ, aR, k, l, af, aS, aT, aU int32
	var aV, aW, aX, aY, u, aZ, a0, ag, ah, e, a1, v, a2, N, ai, f int32
	var a3, aj, ak, al, O, w, x, a4, am, a5, a6, y, a7, an, ao, a8 int32
	var ap, z, A, c, a9, aq, P, ba, ar, bb, as, bc, at, au, av, n int32
	var Q, bd, o, be, bf, bg, bh, bi, g, bj, bk, bl, bm, bn, bo, d int32
	var p, B, aw, ax, R, bp, bq, br, bs, bt, bu, bv, q, bw, bx, ay int32
	var by, bz, S, h, bA, bB, C, bC, az, bD, bE, r, bF, bG, s, bH int32
	var bI, aA, bJ, D, bK, bL, bM, T, bN, bO, bP, E, F, G, H, I int32
	var bQ, bR, bS, bT, bU, bV, i, bW, bX, bY, aB, bZ, aC, b0, aD, j int32
	var t, b1, U, aE, b2, aF, b3, b4, b5, b6, b7, V, b8, b9, ca, J int32
	var W, X, cb, cc, cd, ce, cf, cg, ch, Y, ci, aG, cj, ck, Z, cl int32
	var aH, cm, cn, aI, aJ, co, cp, cq, cr, cs, ct, aa, cu, cv, cw, cx int32
	var cy, ab, ac, ad, cz, cA, cB, cC, cD, cE, ae, cF, cG, cH int32
	K = 0
	aK = m.G1
	if aK == 2 {
		goto i
	}
	k = l0
	l = l1
	af = K
j:
	aS = m.G1
	if aS == 2 {
		goto k
	}
	u = K
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	ah = K
	e = af
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	v = k
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	w = v
	x = l
r:
	a4 = m.G1
	am = 0
	if base.B2i32(a4 == am)|base.B2i32(u == am) != 0 {
		goto s
	}
	y = w
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	an = y
	ao = x
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	A = an
	c = ao
x:
	a9 = m.G1
	if a9 == 0 {
		goto y
	}
	Q = A
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(u == 1) != 0 {
		goto A
	}
B:
	aC = Q
C:
	b0 = m.G1
	if b0 != 0 {
		goto D
	}
	aD = c
E:
	j = aD
	t = c
a:
	b1 = m.G1
	if b1 == 0 {
		goto F
	}
	U = j
	aE = t
G:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(u == 2) != 0 {
		goto H
	}
I:
	cy = m.G1
	if cy == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(L)))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	k = aP
	l = aQ
	af = aR
	goto j
d:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ad
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = e
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 12
	m.StepsLeft = b
	return 0
k:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	u = aY
	goto l
m:
	a0 = m.G0
	ag = a0 - 16
	m.G0 = ag
	ah = base.B2i32(2 <= uint32(k))
	e = ag
	goto n
o:
	if ah != 0 {
		U = k
		aE = l
		goto G
	}
	v = base.B2i32(k != 1)
	goto p
q:
	if v != 0 {
		an = v
		ao = l
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	ai = 2
	if N == ai {
		j = ai
		t = N
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a3 = base.B2i32(f == 0)
	if f == 0 {
		O = a3
		goto f
	}
	aj = f & 3
	if aj != 0 {
		O = aj
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = base.B2i32(ak&31 == 5)
	if ak&31 == 5 {
		j = f
		t = al
		goto a
	}
	O = al
f:
	w = f
	x = O
	goto r
s:
	m.StepsLeft = b - 1
	a5 = Fn7627(m, w, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		ab = w
		ac = x
		ad = 0
		goto d
	}
	y = a5
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	j = y
	t = x
	goto a
w:
	ap = 2
	z = *(*int32)(unsafe.Add(a, _consts[72]))
	if z == ap {
		j = ap
		t = z
		goto a
	}
	A = base.B2i32(z == 0)
	c = z
	goto x
y:
	if A != 0 {
		n = A
		goto b
	}
	aq = c & 3
	if aq != 0 {
		n = aq
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = base.B2i32(P&31 != 5)
	if P&31 != 5 {
		n = ba
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bb = base.B2i32(ar != 1)
	if ar != 1 {
		n = bb
		goto b
	}
	as = c + 16
	if P&8192 != 0 {
		goto K
	}
	at = as
L:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	av = base.B2i32(au == 10)
	if au == 10 {
		aC = av
		goto C
	}
	n = av
b:
	Q = n
	goto z
K:
	bc = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bc
	goto L
A:
	o = 0
	be = m.G1
	if be == 2 {
		goto M
	}
	d = 1
	p = 25257045
	B = o
	aw = o
	ax = o
	R = o
N:
	bp = m.G1
	if bp == 2 {
		goto O
	}
	q = o
P:
	bw = m.G1
	if bw == 0 {
		goto Q
	}
	S = aw
	h = ax
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	C = S
T:
	bC = m.G1
	az = 0
	if base.B2i32(bC == az)|base.B2i32(q == az) != 0 {
		goto U
	}
	r = C
V:
	bF = m.G1
	if bF == 0 {
		goto W
	}
	s = R
X:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(q == 1) != 0 {
		goto Y
	}
	D = p
Z:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(q == 2) != 0 {
		goto aa
	}
	T = d
ab:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(q == 3) != 0 {
		goto ac
	}
e:
	bP = m.G1
	if bP == 0 {
		goto ad
	}
g:
	aB = 1
	bZ = m.G1
	if bZ == aB {
		ab = Q
		ac = c
		ad = aB
		goto d
	}
	goto B
M:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 24
	bi = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bj
	p = bo
	B = bk
	aw = bl
	ax = bm
	R = bn
	goto N
c:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = I
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = H
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 24
	goto g
O:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	q = bv
	goto P
Q:
	bx = m.G0
	ay = bx - 16
	m.G0 = ay
	m.StepsLeft = b - 1
	by = Fn10981(m)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	S = base.B2i32(bz == 2)
	h = ay
	goto R
S:
	if S != 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, _consts[73]))
	if int32(uint32(bB)>>(uint(d)%32))&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	C = h + 12
	goto T
U:
	m.StepsLeft = b - 1
	bD = Fn11103(m, C)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		E = d
		F = p
		G = C
		H = R
		I = 0
		goto c
	}
	r = bD
	goto V
W:
	bG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = bG
	goto X
Y:
	m.StepsLeft = b - 1
	bI = Fn5049(m, 0, r, s, p, B)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bJ = m.G1
	if bJ == aA {
		E = d
		F = p
		G = r
		H = s
		I = aA
		goto c
	}
	D = bI
	goto Z
aa:
	m.StepsLeft = b - 1
	bL = Fn5055(m, d)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		E = d
		F = D
		G = r
		H = s
		I = 2
		goto c
	}
	T = bL
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5054(m, D, T)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		E = T
		F = D
		G = r
		H = s
		I = 3
		goto c
	}
	goto e
ad:
	m.G0 = h + 16
	goto g
D:
	aD = aC
	goto E
F:
	m.G0 = e + 16
	m.StepsLeft = b
	return j
H:
	aF = 0
	b3 = m.G1
	if b3 == 2 {
		goto ae
	}
	J = U
	W = aF
	X = 1
af:
	cb = m.G1
	if cb == 2 {
		goto ag
	}
	Y = aF
ah:
	ci = m.G1
	aG = 0
	if base.B2i32(ci == aG)|base.B2i32(Y == aG) != 0 {
		goto ai
	}
	Z = J
aj:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(Y == 1) != 0 {
		goto ak
	}
al:
	cn = m.G1
	if cn == 0 {
		goto am
	}
an:
	cx = m.G1
	if cx == 1 {
		ab = U
		ac = aE
		ad = 2
		goto d
	}
	goto I
ae:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 12
	b7 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	b9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(V)+8))
	J = b8
	W = b9
	X = ca
	goto af
h:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aJ
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = X
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 12
	goto an
ag:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	Y = ch
	goto ah
ai:
	m.StepsLeft = b - 1
	cj = Fn10805(m, J, W, X)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		aI = J
		aJ = 0
		goto h
	}
	Z = cj
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5215(m, Z)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cm = m.G1
	if cm == aH {
		aI = Z
		aJ = aH
		goto h
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9857(m *base.Module, l0 int32) int32 {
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
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	*(*uint8)(unsafe.Add(a, uint32(f)+142)) = uint8(aG)
	aH = int32(*(*uint16)(unsafe.Add(a, _consts[75])))
	*(*uint16)(unsafe.Add(a, uint32(f)+140)) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, _consts[76]))
	W = 3
	X = V - W
	if uint32(W) < uint32(X) {
		goto z
	}
	Y = X << 2
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[77])))
	aK = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[78])))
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
	aM = Fn8903(m, A, o, p, ab, h, B, C)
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
	aR = Fn8951(m, q, i, r)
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
	s = 25205079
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
	bc = Fn10171(m)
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
	be = *(*int32)(unsafe.Add(a, _consts[49]))
	k = be
	goto I
J:
	ah = 1
	m.StepsLeft = b - 1
	bg = Fn12642(m, 25398538, 34, ah, k)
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
	Fn11437(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5072(m)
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
	bl = Fn9370(m, t, l)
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
	bo = *(*int32)(unsafe.Add(a, _consts[79]))
	v = bo
	goto S
T:
	m.StepsLeft = b - 1
	bq = Fn5045(m, v, u)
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
	Fn5241(m, I)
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
func Fn9886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bu = Fn9878(m, x)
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
	bx = *(*int32)(unsafe.Add(a, _consts[80]))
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
	bO = Fn4376(m, H, aA)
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
	co = Fn4391(m, s)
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
	ct = Fn4393(m, t)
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
	Fn5611(m, t, p)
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
	cL = Fn9883(m, f, r)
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
	cO = *(*int32)(unsafe.Add(a, _consts[81]))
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
	c6 = Fn12681(m, A)
	a = m.M
	b = m.StepsLeft
	ai = c6
	goto aA
aB:
	m.StepsLeft = b - 1
	c8 = Fn9669(m, A, ai, ah)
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
	Fn9880(m, d, B, c)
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
	aU = *(*int32)(unsafe.Add(a, _consts[7]))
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
	al = Fn12700(m, dC, ak<<2)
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
	aV = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn5071(m, 25167408, aZ)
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
	dO = *(*int32)(unsafe.Add(a, _consts[80]))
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
	d8 = *(*int32)(unsafe.Add(a, _consts[82]))
	d9 = *(*int32)(unsafe.Add(a, _consts[83]))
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
	ec = Fn9951(m, 25287242, 9)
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
	*(*int32)(unsafe.Add(a, _consts[83])) = as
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
	eh = Fn10923(m, au, at, aw, av)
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
func Fn9946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Q, R, S, T, U, h, V, W, X, Y, Z, c, d, p, B int32
	var C, aa, ab, ac, ad, ae, af, ag, D, ah, i, u, ai, E, e, v int32
	var aj, ak, F, al, q, w, j, k, x, r, am, G, an, ao, H, ap int32
	var y, z, A, aq, f, I, J, s, K, L, N, l, g, ar, O, P int32
	var t, as, at, au, av, aw, ax, ay, n, az, aA, aB int32
	o = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	c = l0
	d = l1
	p = l2
	B = o
	C = o
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	D = o
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	i = B
	u = C
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
	e = u
	v = o
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	F = v
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	k = c
	x = i
	r = e
o:
	am = m.G1
	G = 0
	if base.B2i32(am == G)|base.B2i32(D == G) != 0 {
		goto p
	}
	H = p
q:
	ap = m.G1
	if ap == 0 {
		goto r
	}
	y = k
	z = x
	A = r
s:
	aq = m.G1
	if aq == 0 {
		goto t
	}
	L = y
	N = z
u:
	l = L
	g = N
a:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	P = g
w:
	t = P
b:
	as = m.G1
	if as == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 20
	U = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = V
	d = W
	p = X
	B = Z
	C = Y
	goto e
y:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(n))) = k
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = x
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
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
	D = ag
	goto g
h:
	i = 0
	u = base.B2i32(uint32(d) <= uint32(c))
	goto i
j:
	if u != 0 {
		t = i
		goto b
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	e = E
	v = base.B2i32(uint32(E-127) < 4294967202)
	goto k
l:
	if v != 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e-32)>>3)&536870908)+uint32(_consts[84])))
	if int32(uint32(ak)>>(uint(e)%32))&1 != 0 {
		l = c + 1
		g = 0
		goto a
	}
z:
	F = base.B2i32(e != 45)
	goto m
n:
	if F != 0 {
		y = c
		z = i
		A = e
		goto s
	}
	q = c + 1
	if uint32(d) <= uint32(q) {
		t = i
		goto b
	}
	w = 0
	j = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if j < w {
		goto c
	}
	if j == 95 {
		goto c
	}
	if uint32((j-48)&255) < 10 {
		goto c
	}
	if 25 < uint32((j&-33-65)&255) {
		l = q
		g = w
		goto a
	}
c:
	k = q
	x = w
	r = j
	goto o
p:
	m.StepsLeft = b - 1
	an = Fn4609(m, k, d, p)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto y
	}
	H = an
	goto q
r:
	l = k + H
	g = int32(uint32(r&128) >> 7)
	goto a
t:
	if uint32(A-58) < 4294967286 {
		t = z
		goto b
	}
	f = y + 1
	I = 0
	J = A
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(J) < 0 {
		goto B
	}
	s = I
C:
	if uint32(d) <= uint32(f) {
		l = f
		g = s
		goto a
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 4294967285 < uint32(K-58) {
		f = f + 1
		I = s
		J = K
		goto A
	}
	L = f
	N = s
	goto u
B:
	s = 1
	goto C
v:
	if l == d {
		goto D
	}
	O = 0
E:
	P = O
	goto w
D:
	O = g + 1
	goto E
x:
	m.StepsLeft = b
	return t
}
func Fn10018(m *base.Module, l0 int32) int32 {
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
	aw = Fn10004(m, l)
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
	Fn5611(m, f, C)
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
func Fn10084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if z == 27865600 {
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
	Fn5081(m, f, 27865600)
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
	A = *(*int32)(unsafe.Add(a, _consts[26]))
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
	ar = Fn10070(m, d, C)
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
	aw = Fn5258(m, o, v, w, 4683, d)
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
	Fn5082(m, n, 25171224)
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
func Fn10086(m *base.Module, l0 int32, l1 int32) int32 {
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
	if q == 27865600 {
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
	Fn5081(m, h, 27865600)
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
	ax = Fn10070(m, r, H)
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
	aC = Fn5258(m, s, 4684, p, 4683, t)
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
	Fn5082(m, o, 25171224)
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
func Fn10502(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, bq, br, bs, bt, bu, X, bv, bw, bx, ay, o, Y, by, bz, bA int32
	var bB, bC, bD, bE, c, bF, bG, Z, d, bH, az, bI, bJ, p, bK, e int32
	var bL, aA, aB, bM, bN, y, z, bO, aa, bP, bQ, bR, bS, bT, aC, bU int32
	var bV, A, aD, bW, bX, bY, bZ, b0, b1, b2, aE, b3, aF, f, aG, b4 int32
	var b5, b6, aH, b7, b8, ab, b9, aI, ca, cb, cc, cd, ce, cf, cg, aJ int32
	var ch, ci, cj, aK, aL, ck, B, cl, aM, cm, cn, co, cp, cq, aN, cr int32
	var cs, g, aO, ct, cu, cv, cw, cx, cy, cz, aP, cA, cB, ac, cC, cD int32
	var ad, cE, aQ, aR, cF, cG, aS, aT, cH, cI, cJ, cK, cL, cM, cN, aU int32
	var cO, cP, cQ, aV, cR, ae, cS, C, cT, D, cU, cV, cW, cX, cY, af int32
	var cZ, c0, c1, q, aW, aX, c2, c3, c4, c5, c6, c7, c8, r, c9, da int32
	var aY, aZ, h, a0, s, db, dc, dd, a1, de, df, ag, dg, E, dh, t int32
	var di, dj, a2, dk, F, dl, a3, dm, G, dn, do, dp, ah, dq, ai, dr int32
	var ds, dt, H, I, J, du, dv, dw, dx, dy, dz, aj, dA, dB, dC, a4 int32
	var dD, ak, dE, al, dF, dG, a5, K, dH, dI, dJ, u, dK, dL, dM, L int32
	var dN, dO, dP, dQ, dR, N, dS, dT, dU, dV, l, am, an, a6, dW, dX int32
	var dY, dZ, d0, d1, d2, v, d3, d4, a7, w, d5, a8, d6, d7, O, d8 int32
	var d9, P, n, ea, Q, eb, a9, ec, ao, ed, ee, ef, ap, eg, ba, eh int32
	var ei, ej, bb, ek, el, bc, aq, em, en, ar, eo, R, S, T, ep, eq int32
	var er, es, et, eu, U, ev, ew, ex, bd, ey, V, ez, be, eA, eB, eC int32
	var eD, eE, bf, eF, eG, W, bg, eH, eI, eJ, eK, eL, eM, eN, bh, eO int32
	var eP, bi, x, eQ, eR, as, bj, eS, at, bk, au, eT, bl, eU, eV, av int32
	var eW, eX, eY, eZ, e0, e1, e2, bm, e3, e4, e5, bn, e6, bo, bp, e7 int32
	var i, j, k, e8, e9, fa, fb, fc, fd, aw, fe, ff, fg int32
	ax = 0
	bq = m.G1
	if bq == 2 {
		goto n
	}
	ay = l0
	o = l1
	Y = ax
o:
	by = m.G1
	if by == 2 {
		goto p
	}
	c = ax
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	d = ay
s:
	bH = m.G1
	az = 0
	if base.B2i32(bH == az)|base.B2i32(c == az) != 0 {
		goto t
	}
	p = o
u:
	bK = m.G1
	if bK != 0 {
		goto v
	}
	e = base.B2i32(p < 0)
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	z = p
y:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(c == 1) != 0 {
		goto z
	}
	B = z
A:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(c == 2) != 0 {
		goto B
	}
	ae = B
C:
	cS = m.G1
	if cS == 0 {
		goto D
	}
	C = ae
E:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(c == 3) != 0 {
		goto F
	}
	ak = C
G:
	dE = m.G1
	if dE == 0 {
		K = ak
		goto H
	}
	al = ak
I:
	dF = m.G1
	if dF == 0 {
		goto J
	}
	a5 = al
K:
	K = a5
H:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(c == 4) != 0 {
		goto L
	}
	u = K
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
O:
	dL = m.G1
	if dL|u != 0 {
		goto P
	}
	bp = 2
Q:
	e7 = m.G1
	if e7 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 12
	bu = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(X)))
	bw = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ay = bv
	o = bx
	Y = bw
	goto o
a:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = k
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = d
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = j
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 12
	m.StepsLeft = b
	return 0
p:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	c = bE
	goto q
r:
	bG = m.G0
	Z = bG - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = o
	d = Z
	goto s
t:
	m.StepsLeft = b - 1
	bI = Fn4564(m, o)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		i = o
		j = Y
		k = 0
		goto a
	}
	p = bI
	goto u
v:
	e = Y
	goto w
x:
	if e == 0 {
		goto S
	}
T:
	z = d + 12
	goto y
S:
	aA = 0
	if p < aA {
		y = aA
		goto d
	}
	aB = p & 16777215
	bM = *(*int32)(unsafe.Add(a, _consts[65]))
	if bM <= aB {
		y = 0
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aB<<4)+uint32(_consts[36])))
	y = bN
d:
	if y != 0 {
		al = y
		goto I
	}
	goto T
z:
	aa = 0
	bP = m.G1
	if bP == 2 {
		goto U
	}
	A = z
	aD = aa
V:
	bW = m.G1
	if bW == 2 {
		goto W
	}
	aE = aa
X:
	b3 = m.G1
	if b3 == 0 {
		goto Y
	}
	f = aD
	aG = aa
Z:
	b4 = m.G1
	if b4 == 0 {
		goto aa
	}
ab:
	b6 = m.G1
	aH = 0
	if base.B2i32(b6 == aH)|base.B2i32(aE == aH) != 0 {
		goto ac
	}
	ab = f
ad:
	b9 = m.G1
	if b9 == 0 {
		goto ae
	}
af:
	aI = ab
ag:
	ca = m.G1
	if ca == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = 1
	ck = m.G1
	if ck == aL {
		i = z
		j = e
		k = aL
		goto a
	}
	B = aK
	goto A
U:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aC)))
	bV = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	A = bU
	aD = bV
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = A
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = f
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	aK = 0
	goto e
W:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aE = b2
	goto X
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	f = aF
	aG = base.B2i32(aF == 0)
	goto Z
aa:
	if aG != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b5&31 == 5 {
		aI = f
		goto ag
	}
f:
	goto ab
ac:
	m.StepsLeft = b - 1
	b7 = Fn7627(m, f, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ai
	}
	ab = b7
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	goto af
ah:
	aK = aI
	goto e
B:
	aM = 0
	cm = m.G1
	if cm == 2 {
		goto aj
	}
	g = B
	aO = aM
ak:
	ct = m.G1
	if ct == 2 {
		goto al
	}
	aP = aM
am:
	cA = m.G1
	if cA == 0 {
		goto an
	}
	ac = aO
ao:
	cC = m.G1
	if cC == 0 {
		goto ap
	}
	ad = ac
aq:
	cE = m.G1
	aQ = 0
	if base.B2i32(cE == aQ)|base.B2i32(aP == aQ) != 0 {
		goto ar
	}
	aS = g
as:
	aT = aS
at:
	cH = m.G1
	if cH == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cR = m.G1
	if cR == 1 {
		i = B
		j = e
		k = 2
		goto a
	}
	ae = aV
	goto C
aj:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(aN)))
	cs = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	g = cr
	aO = cs
	goto ak
av:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = g
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ad
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 8
	aV = 0
	goto g
al:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aP = cz
	goto am
an:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = base.B2i32(cB&18432 == 2048)
	goto ao
ap:
	if ac != 0 {
		aT = g
		goto at
	}
	m.StepsLeft = b - 1
	cD = Fn7584(m, g)
	a = m.M
	b = m.StepsLeft
	ad = cD
	goto aq
ar:
	aR = 1
	m.StepsLeft = b - 1
	cF = Fn9485(m, ad, g, aR)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == aR {
		goto av
	}
	aS = cF
	goto as
au:
	aV = aT
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	C = d + 12
	goto E
F:
	D = 0
	cU = m.G1
	if cU == 2 {
		goto aw
	}
	q = C
	aW = D
	aX = D
ax:
	c2 = m.G1
	if c2 == 2 {
		goto ay
	}
	r = D
az:
	c9 = m.G1
	if c9 == 0 {
		goto aA
	}
	h = aW
	a0 = D
	s = aX
aB:
	db = m.G1
	if db == 0 {
		goto aC
	}
aD:
	dd = m.G1
	a1 = 0
	if base.B2i32(dd == a1)|base.B2i32(r == a1) != 0 {
		goto aE
	}
	ag = h
aF:
	dg = m.G1
	if dg == 0 {
		goto aG
	}
aH:
	E = ag
aI:
	dh = m.G1
	if dh != 0 {
		goto aJ
	}
	t = s + 12
aK:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(r == 1) != 0 {
		goto aL
	}
	F = E
aM:
	dl = m.G1
	if dl == 0 {
		goto aN
	}
	G = F
aO:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(r == 2) != 0 {
		goto aP
	}
aQ:
	dp = m.G1
	if dp == 0 {
		goto aR
	}
	ah = G
aS:
	dq = m.G1
	if dq == 0 {
		goto aT
	}
	ai = ah
aU:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(r == 3) != 0 {
		goto aV
	}
aW:
	dt = m.G1
	if dt == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dD = m.G1
	if dD == 1 {
		i = C
		j = e
		k = 3
		goto a
	}
	ak = a4
	goto G
aw:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 12
	cY = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	c0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	q = cZ
	aW = c0
	aX = c1
	goto ax
b:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = J
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = s
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 12
	a4 = 0
	goto h
ay:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	r = c8
	goto az
aA:
	da = m.G0
	aY = da - 16
	m.G0 = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	h = aZ
	a0 = base.B2i32(aZ == 0)
	s = aY
	goto aB
aC:
	if a0 != 0 {
		goto i
	}
	if h&3 != 0 {
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(h)))
	if dc&31 == 5 {
		E = h
		goto aI
	}
i:
	goto aD
aE:
	m.StepsLeft = b - 1
	de = Fn7627(m, h, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		H = q
		I = h
		J = 0
		goto b
	}
	ag = de
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	goto aH
aJ:
	t = q
	goto aK
aL:
	m.StepsLeft = b - 1
	dj = Fn9583(m, E, t)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dk = m.G1
	if dk == a2 {
		H = t
		I = E
		J = a2
		goto b
	}
	F = dj
	goto aM
aN:
	if F != 0 {
		ah = F
		goto aS
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	dm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if dm != 0 {
		ai = a3
		goto aU
	}
	G = a3
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5041(m, G, 25257825, 0)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		H = t
		I = G
		J = 2
		goto b
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.G0 = s + 16
	a4 = ah
	goto h
aV:
	m.StepsLeft = b - 1
	Fn5041(m, ai, 25220861, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		H = t
		I = ai
		J = 3
		goto b
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dG = *(*int32)(unsafe.Add(a, uint32(al+4)))
	a5 = dG
	goto K
L:
	m.StepsLeft = b - 1
	dI = Fn10473(m, K)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		i = K
		j = e
		k = 4
		goto a
	}
	u = dI
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	goto O
P:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(c == 5) != 0 {
		goto aY
	}
	V = u
aZ:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(c == 6) != 0 {
		goto a0
	}
	bo = V
a1:
	bp = bo
	goto Q
aY:
	L = 0
	dN = m.G1
	if dN == 2 {
		goto a2
	}
	l = u
	am = L
	an = L
	a6 = L
a3:
	dW = m.G1
	if dW == 2 {
		goto a4
	}
	v = L
a5:
	d3 = m.G1
	if d3 == 0 {
		goto a6
	}
	w = a6
a7:
	d5 = m.G1
	a8 = 0
	if base.B2i32(d5 == a8)|base.B2i32(v == a8) != 0 {
		goto a8
	}
	O = an
a9:
	d8 = m.G1
	if d8 == 0 {
		goto ba
	}
	P = am
	n = O
bb:
	ea = m.G1
	if ea == 0 {
		goto bc
	}
	Q = P
bd:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(v == 1) != 0 {
		goto be
	}
bf:
	ao = Q
bg:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(v == 2) != 0 {
		goto bh
	}
	ap = ao
bi:
	eg = m.G1
	if ap != 0 {
		goto bj
	}
	ba = 1
bk:
	if ba != 0 {
		goto bl
	}
	aq = n
bm:
	em = m.G1
	if em == 0 {
		goto bn
	}
bo:
	ar = aq
j:
	eo = m.G1
	if eo == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ey = m.G1
	if ey == 1 {
		i = u
		j = e
		k = 5
		goto a
	}
	V = bd
	goto aZ
a2:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 16
	dR = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(N)))
	dT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	l = dS
	am = dV
	an = dT
	a6 = dU
	goto a3
c:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = T
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(U))) = l
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = w
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 16
	bd = 0
	goto k
a4:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	v = d2
	goto a5
a6:
	d4 = m.G0
	a7 = d4 - 16
	m.G0 = a7
	w = a7
	goto a7
a8:
	m.StepsLeft = b - 1
	d6 = Fn4592(m, l)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		R = am
		S = an
		T = 0
		goto c
	}
	O = d6
	goto a9
ba:
	if O != 0 {
		ar = O
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[7]))
	P = d9
	n = 0
	goto bb
bc:
	if P != 0 {
		ao = P
		goto bg
	}
	Q = w + 12
	goto bd
be:
	m.StepsLeft = b - 1
	Fn11441(m, Q)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	ec = m.G1
	if ec == a9 {
		R = Q
		S = n
		T = a9
		goto c
	}
	goto bf
bh:
	m.StepsLeft = b - 1
	ee = Fn4578(m, l)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		R = ao
		S = n
		T = 2
		goto c
	}
	ap = ee
	goto bi
bj:
	ba = eg
	goto bk
bl:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(v == 3) != 0 {
		goto bq
	}
	bb = l
br:
	ek = m.G1
	if ek != 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	el = Fn4573(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = el
bt:
	aq = bc
	goto bm
bq:
	m.StepsLeft = b - 1
	ei = Fn4583(m, l)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		R = ap
		S = n
		T = 3
		goto c
	}
	bb = ei
	goto br
bs:
	bc = n
	goto bt
bn:
	en = *(*int32)(unsafe.Add(a, _consts[7]))
	if en != 0 {
		ar = aq
		goto j
	}
	m.StepsLeft = b - 1
	Fn11445(m, w+12)
	a = m.M
	b = m.StepsLeft
	goto bo
bp:
	m.G0 = w + 16
	bd = ar
	goto k
a0:
	be = 0
	eA = m.G1
	if eA == 2 {
		goto bu
	}
	W = V
	bg = be
bv:
	eH = m.G1
	if eH == 2 {
		goto bw
	}
	bh = be
bx:
	eO = m.G1
	if eO == 0 {
		goto by
	}
	x = bg
bz:
	eQ = m.G1
	if eQ == 0 {
		goto bA
	}
	au = W
bB:
	eT = m.G1
	bl = 0
	if base.B2i32(eT == bl)|base.B2i32(bh == bl) != 0 {
		goto bC
	}
bD:
	eV = m.G1
	if eV == 0 {
		goto bE
	}
	av = au
l:
	eW = m.G1
	if eW == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	e6 = m.G1
	if e6 == 1 {
		i = V
		j = e
		k = 6
		goto a
	}
	bo = bn
	goto a1
bu:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 8
	eE = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(bf)))
	eG = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	W = eF
	bg = eG
	goto bv
bG:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = au
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = x
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	bn = 0
	goto m
bw:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bh = eN
	goto bx
by:
	eP = m.G0
	bi = eP - 16
	m.G0 = bi
	x = bi
	goto bz
bA:
	if W == 0 {
		goto bH
	}
	eR = *(*int32)(unsafe.Add(a, uint32(W+68)))
	as = eR & 16777215
	bj = base.B2i32(255 < uint32(as))
	if bj == 0 {
		goto bI
	}
	bk = bj
bJ:
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	au = bk
	goto bB
bH:
	av = 2
	goto l
bI:
	eS = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	at = Fn3999(m, eS, as)
	a = m.M
	b = m.StepsLeft
	if at != 2 {
		av = at
		goto l
	}
	bk = at
	goto bJ
bC:
	m.StepsLeft = b - 1
	Fn5071(m, 25183959, x)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bG
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	m.G0 = x + 16
	bn = av
	goto m
R:
	m.G0 = d + 16
	m.StepsLeft = b
	return bp
}
func Fn10546(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn12695(m, 24)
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
	c = Fn12695(m, int32(int64(int32(4)<<(uint(o)%32))+int64(int32(20))))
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
func Fn10660(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aC, aD, aE, aF, aG, k, aH, aI, aJ, aK, g, d, Q, R, aL int32
	var aM, aN, aO, aP, aQ, aR, l, aS, aT, t, aU, aV, aW, S, aX, T int32
	var e, n, U, aY, V, W, aZ, a0, X, u, a1, Y, Z, a2, a3, a4 int32
	var a5, a6, aa, a7, a8, v, o, a9, ba, bb, bc, bd, be, bf, ab, bg int32
	var bh, ac, bi, ad, bj, bk, bl, bm, bn, bo, bp, bq, ae, br, bs, bt int32
	var bu, bv, af, bw, ag, ah, ai, aj, ak, w, bx, by, bz, al, bA, bB int32
	var bC, p, h, q, bD, x, bE, bF, bG, bH, bI, y, bJ, bK, bL, c int32
	var am, an, bM, bN, bO, bP, bQ, bR, bS, ao, bT, bU, ap, z, f, bV int32
	var bW, A, bX, B, aq, bY, bZ, C, ar, as, b0, b1, D, at, b2, b3 int32
	var au, r, av, E, b4, aw, b5, b6, F, b7, i, b8, ax, G, b9, ca int32
	var cb, cc, cd, ce, cf, H, cg, ch, ci, ay, az, cj, I, ck, cl, J int32
	var cm, cn, co, aA, aB, cp, K, L, N, O, P, cq, cr, cs, ct, cu int32
	var cv, s, cw, cx, cy int32
	j = 0
	aC = m.G1
	if aC == 2 {
		goto f
	}
	g = l0
	d = l1
	Q = j
	R = j
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	l = j
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	t = Q
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	e = t
	n = R
	U = j
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	u = n
o:
	a1 = m.G1
	Y = 0
	if base.B2i32(a1 == Y)|base.B2i32(l == Y) != 0 {
		goto p
	}
q:
	bv = m.G1
	if bv == 0 {
		goto r
	}
	af = u
s:
	bw = m.G1
	if bw != 0 {
		goto t
	}
	ag = e + 12
	if e != 0 {
		goto u
	}
	ah = 0
v:
	ai = ag
	aj = ah
w:
	ak = ai
	w = aj
x:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	p = g
	h = w
	q = ak
z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
	I = p
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	J = d
D:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
	aA = h
F:
	aB = aA
G:
	cp = m.G1
	if cp == 0 {
		goto H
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
	k = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = aH
	d = aI
	Q = aJ
	R = aK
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
	s = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = O
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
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
	l = aR
	goto i
j:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d+24))))
	t = base.B2i32(aT != 1)
	goto k
l:
	if t == 0 {
		goto I
	}
J:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aX & 31
	e = S
	n = T
	U = base.B2i32(T == 26)
	goto m
I:
	aV = *(*int32)(unsafe.Add(a, _consts[69]))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+g&524287*20+18))))
	if aW != 1 {
		aB = 0
		goto G
	}
	goto J
n:
	if U != 0 {
		af = n
		goto s
	}
	V = base.B2i32(n != 1)
	if V != 0 {
		u = V
		goto o
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	aZ = base.B2i32(W&96 == 0)
	if W&96 == 0 {
		goto K
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	X = a0
L:
	ak = aZ
	w = X + 12
	goto x
K:
	X = e
	goto L
p:
	Z = 0
	a2 = m.G1
	if a2 == 2 {
		goto M
	}
	v = 25272557
	o = Z
N:
	a9 = m.G1
	if a9 == 2 {
		goto O
	}
	ab = Z
P:
	bg = m.G1
	if bg == 0 {
		goto Q
	}
R:
	bi = m.G1
	ad = 0
	if base.B2i32(bi == ad)|base.B2i32(ab == ad) != 0 {
		goto S
	}
T:
	bk = m.G1
	if bk == 0 {
		goto U
	}
V:
	bu = m.G1
	if bu == 1 {
		K = g
		L = d
		N = e
		O = u
		P = 0
		goto a
	}
	goto q
M:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	v = a7
	o = a8
	goto N
W:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = o
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 8
	goto V
O:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ab = bf
	goto P
Q:
	bh = m.G0
	ac = bh - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = o
	goto R
S:
	m.StepsLeft = b - 1
	Fn5069(m, v, o)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto W
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ai = af
	aj = e
	goto w
u:
	ah = ag
	goto v
y:
	by = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bz = *(*int32)(unsafe.Add(a, _consts[69]))
	al = bz + g&524287*20
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(al+16))))
	bB = *(*int32)(unsafe.Add(a, uint32((bA-1)&255<<2+w)))
	bC = *(*int32)(unsafe.Add(a, uint32(al+4)))
	p = bC
	h = bB
	q = by
	goto z
A:
	x = 0
	bE = m.G1
	if bE == 2 {
		goto X
	}
	c = p
	am = x
	an = x
Y:
	bM = m.G1
	if bM == 2 {
		goto Z
	}
	ao = x
aa:
	bT = m.G1
	if bT == 0 {
		goto ab
	}
	z = am
	f = an
ac:
	bV = m.G1
	if bV == 0 {
		goto ad
	}
	A = z
ae:
	bX = m.G1
	if bX == 0 {
		goto af
	}
	E = A
ag:
	b4 = m.G1
	aw = 0
	if base.B2i32(b4 == aw)|base.B2i32(ao == aw) != 0 {
		goto ah
	}
	F = c
ai:
	b7 = m.G1
	if b7 == 0 {
		G = F
		goto c
	}
	i = F
b:
	b8 = m.G1
	if b8 != 0 {
		goto aj
	}
	ax = i<<4 | 15
ak:
	G = ax
c:
	b9 = m.G1
	if b9 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	az = 1
	cj = m.G1
	if cj == az {
		K = p
		L = d
		N = h
		O = q
		P = az
		goto a
	}
	I = ay
	goto B
X:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 12
	bI = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = bJ
	am = bL
	an = bK
	goto Y
am:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = f
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	ay = 0
	goto d
Z:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ao = bS
	goto aa
ab:
	bU = m.G0
	ap = bU - 16
	m.G0 = ap
	z = base.B2i32(uint32(c) < 175)
	f = ap
	goto ac
ad:
	if z != 0 {
		G = c
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, _consts[86]))
	A = base.B2i32(uint32(bW) <= uint32(c))
	goto ae
af:
	if A != 0 {
		i = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	aq = B + 20
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	if bY&1 == 0 {
		goto an
	}
	C = aq
ao:
	ar = 0
	as = int32(uint32(c) >> 9)
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(b0) <= uint32(as) {
		r = ar
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = *(*int32)(unsafe.Add(a, uint32(b1+as<<2)))
	if D == 0 {
		r = ar
		goto e
	}
	at = D + 20
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if b2&1 != 0 {
		goto ap
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(at)))
	au = b3
aq:
	r = au + c&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	if r == 0 {
		i = c
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if av == 0 {
		i = c
		goto b
	}
	E = av
	goto ag
an:
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	C = bZ
	goto ao
ap:
	au = at
	goto aq
ah:
	m.StepsLeft = b - 1
	b5 = Fn9941(m, E)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto am
	}
	F = b5
	goto ai
aj:
	ax = i
	goto ak
al:
	m.G0 = f + 16
	ay = G
	goto d
C:
	cl = *(*int32)(unsafe.Add(a, uint32(d+8)))
	J = cl
	goto D
E:
	m.StepsLeft = b - 1
	cn = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, I, h, J)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		K = I
		L = J
		N = h
		O = q
		P = 2
		goto a
	}
	aA = cn
	goto F
H:
	m.StepsLeft = b
	return aB
}
func Fn10681(m *base.Module, l0 int32) int32 {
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
	X = Fn10634(m, c)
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
	ad = *(*int32)(unsafe.Add(a, _consts[69]))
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
func Fn10792(m *base.Module, l0 int32) {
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
	aK = *(*int32)(unsafe.Add(a, _consts[7]))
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
	aL = Fn11098(m)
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
	Fn5611(m, c, e)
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
	Fn10565(m, d)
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
	Fn8321(m, H)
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
func Fn11108(m *base.Module, l0 int32) int32 {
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
	bz = *(*int32)(unsafe.Add(a, _consts[54]))
	v = bz
	goto Q
R:
	m.StepsLeft = b - 1
	bB = Fn5607(m, v, 8, 40)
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
	bG = Fn9372(m, aa, 27749680, 0)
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
	Fn5613(m, e)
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
	b1 = Fn9959(m, d)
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
	b3 = Fn5966(m, f, z, 5041, 0)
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
	b7 = Fn6006(m, f)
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
	Fn9522(m, c)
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
	Fn5949(m, c, 2899, 0)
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
		Fn9383(m, aX)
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
	Fn9426(m, G)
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
	Fn5185(m, c)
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
func Fn11383(m *base.Module, l0 int32, l1 int32) int32 {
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
	bu = Fn10558(m, v, L)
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
	O = 25385047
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
	b4 = Fn9516(m, 120)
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
	Fn9367(m, i, U, O, x)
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
	cE = Fn10558(m, A, W)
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
	Y = 25385114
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
	dd = Fn9516(m, 120)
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
	Fn9367(m, j, ae, Y, D)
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
func Fn11525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if y == 27872692 {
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
	Fn5081(m, s, 27872692)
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
	am = Fn9391(m, t, c, e)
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
	Fn5611(m, d, c)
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
	Fn5611(m, d, e)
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
	Fn5082(m, d, 25223301)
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
func Fn11603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ad, ae, af, ag, ah, c, ai, aj, ak, al, am, an, ao, ap, aq int32
	var q, h, r, f, s, z, A, B, C, ar, as, at, au, av, aw, ax int32
	var t, ay, D, E, F, G, u, l, v, e, H, I, az, J, K, L int32
	var N, w, aA, j, k, aB, aC, aD, aE, n, aF, O, aG, o, aH, p int32
	var aI, P, aJ, Q, x, R, aK, S, T, aL, U, aM, aN, aO, aP, aQ int32
	var aR, aS, V, aT, aU, aV, aW, aX, aY, aZ, W, a0, a1, i, y, a2 int32
	var X, a3, a4, a5, a6, a7, a8, a9, ba, Y, bb, bc, bd, be, bf, Z int32
	var bg, bh, aa, ab, ac, bi, bj, bk, bl, bm, bn, d, bo, bp, bq int32
	_ = a3
	g = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	q = l0
	h = l1
	r = l2
	f = l3
	s = l4
	z = g
	A = g
	B = g
	C = g
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	t = g
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	F = s
	G = g
	u = z
	l = B
	v = C
h:
	e = F
	H = G
	I = A
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = m.G1
	if az == 0 {
		goto j
	}
	N = H
	w = I
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	n = w
m:
	aF = m.G1
	O = 0
	if base.B2i32(aF == O)|base.B2i32(t == O) != 0 {
		goto n
	}
o:
	o = n
a:
	aH = m.G1
	if aH == 0 {
		goto p
	}
	P = e
q:
	aJ = m.G1
	if aJ != 0 {
		goto r
	}
	Q = h
s:
	x = Q
	R = o
t:
	aK = m.G1
	if aK == 0 {
		goto u
	}
	S = x
	T = R
v:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(t == 1) != 0 {
		goto w
	}
x:
	bh = m.G1
	if bh == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 36
	ah = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	q = ai
	h = aj
	r = ak
	f = al
	s = am
	z = aq
	A = an
	B = ao
	C = ap
	goto d
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ac
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 36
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
	t = ax
	goto f
g:
	D = 0
	E = base.B2i32(D < h)
	if E != D {
		F = 0
		G = E
		u = f + 4
		l = f + 8
		v = s + 1
		goto h
	}
	m.StepsLeft = b
	return 0
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q+e))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[88]))))
	L = base.B2i32(K&1 == 0)
	if K&1 == 0 {
		x = e
		R = L
		goto t
	}
	N = base.B2i32(J != 10)
	w = L
	goto k
l:
	if N != 0 {
		o = w
		goto a
	}
	j = e + v
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k != 0 {
		goto z
	}
A:
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(k) < uint32(aD) {
		goto B
	}
	n = j
	goto m
z:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+k<<2-4)))
	if uint32(j) <= uint32(aC) {
		S = e
		T = j
		goto v
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(aE+k<<2))) = j
	o = j
	goto a
n:
	m.StepsLeft = b - 1
	Fn11665(m, r, f, n)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		aa = e
		ab = n
		ac = 0
		goto b
	}
	goto o
p:
	p = e + 1
	aI = base.B2i32(p != h)
	if p != h {
		e = p
		H = aI
		I = o
		goto i
	}
	P = p
	goto q
r:
	Q = P
	goto s
u:
	m.StepsLeft = b
	return x
w:
	U = 0
	aM = m.G1
	if aM == 2 {
		goto C
	}
	V = U
D:
	aT = m.G1
	if aT == 2 {
		goto E
	}
	W = U
F:
	a0 = m.G1
	if a0 == 0 {
		goto G
	}
	y = V
H:
	a2 = m.G1
	X = 0
	if base.B2i32(a2 == X)|base.B2i32(W == X) != 0 {
		goto I
	}
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
L:
	Z = 1
	bg = m.G1
	if bg == Z {
		aa = S
		ab = T
		ac = Z
		goto b
	}
	goto x
C:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	V = aS
	goto D
M:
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
	*(*int32)(unsafe.Add(a, uint32(bc))) = y
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + Y
	goto L
E:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	W = aZ
	goto F
G:
	a1 = m.G0
	i = a1 - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25282664
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25247918
	*(*int32)(unsafe.Add(a, uint32(i))) = 25303215
	y = i
	goto H
I:
	m.StepsLeft = b - 1
	a3 = Fn12636(m, 28475152, 25402112, y)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto M
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn12489(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11615(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, L, N, O, P, Q, h, R, S, T, U, d, i, e, j, V int32
	var W, X, Y, Z, aa, ab, p, ac, t, u, c, f, ad, ae, q, v int32
	var w, k, af, x, ag, ah, y, l, ai, n, r, aj, z, A, ak, B int32
	var al, am, an, ao, ap, aq, ar, C, as, at, au, av, aw, ax, ay, D int32
	var az, aA, s, aB, E, F, aC, aD, aE, aF, aG, aH, aI, aJ, G, aK int32
	var aL, aM, aN, aO, H, aP, aQ, I, J, K, aR, aS, aT, aU, aV, aW int32
	var o, aX, aY, aZ int32
	_ = aC
	g = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	d = l0
	i = l1
	e = l2
	j = g
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	p = g
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	u = g
	c = j
	f = g
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
k:
	af = m.G1
	x = 0
	if base.B2i32(af == x)|base.B2i32(p == x) != 0 {
		goto l
	}
	y = d
m:
	l = y
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
p:
	n = l
	r = c
a:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	z = n
	A = r
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	m.StepsLeft = b
	return
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = R
	i = S
	e = T
	j = U
	goto e
b:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = K
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 16
	m.StepsLeft = b
	return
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
	if e == 0 {
		goto v
	}
	if 1073741824 <= uint32(e) {
		z = d
		A = j
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = base.B2i32(t == 0)
	c = e << 2
	f = t
	goto i
v:
	n = 0
	r = j
	goto a
j:
	if u != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f+4)))
	q = *(*int32)(unsafe.Add(a, uint32(f+8)))
	v = ae - q
	w = f + q
	k = (-12 - w) & 3
	if uint32(v) < uint32(k) {
		goto c
	}
	if !(uint32(v-k) < uint32(c)) {
		*(*int32)(unsafe.Add(a, uint32(f+8))) = c + q + k
		l = k + (w + 12)
		goto n
	}
c:
	goto k
l:
	m.StepsLeft = b - 1
	ag = Fn11570(m, d, c, 4)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		I = d
		J = c
		K = 0
		goto b
	}
	y = ag
	goto m
o:
	if c == 0 {
		n = l
		r = c
		goto a
	}
	base.MemoryFill(m, l, int32(0), c)
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i+4))) = n
	m.StepsLeft = b
	return
s:
	B = 0
	al = m.G1
	if al == 2 {
		goto w
	}
	C = B
x:
	as = m.G1
	if as == 2 {
		goto y
	}
	D = B
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	s = C
B:
	aB = m.G1
	E = 0
	if base.B2i32(aB == E)|base.B2i32(D == E) != 0 {
		goto C
	}
D:
	aE = m.G1
	if aE == 0 {
		goto E
	}
F:
	H = 1
	aP = m.G1
	if aP == H {
		I = z
		J = A
		K = H
		goto b
	}
	goto t
w:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	C = ar
	goto x
G:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + G
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = s
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + G
	goto F
y:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	D = ay
	goto z
A:
	aA = *(*int32)(unsafe.Add(a, _consts[49]))
	s = aA
	goto B
C:
	F = 1
	m.StepsLeft = b - 1
	aC = Fn12642(m, 25393233, 33, F, s)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == F {
		goto G
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn12489(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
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
	ai = Fn11570(m, g, 60, 4)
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
func Fn12210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25274165
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = ce
	G = a3 + 276
	H = F - l
	I = a3 + 4
	goto s
t:
	m.StepsLeft = b - 1
	Fn11642(m, I, G, l, H, 253, d)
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
	Fn12182(m, aB, l, J, 25274165, 32)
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
func Fn12212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = Fn11652(m, o, d, p)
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
	az = Fn11651(m, q, d, k)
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
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(H)%32)))+uint32(_consts[89]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(w)%32))&31|aE<<5)+uint32(_consts[90]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f&7|aF<<(uint(w)%32))+uint32(_consts[91]))))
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
func Fn12437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn12721(m, d+16, -1, 9223372036854775807, L, f)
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
	Fn12719(m, d, L, f, i, f)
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
	ax = Fn12485(m, l, r, H, s)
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
