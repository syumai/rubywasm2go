package p139

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p129"
	"unsafe"
)

func Fn114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, as, at, au, av, aw, h, ax, ay, az, aA, aB, aC, g, p, e int32
	var H, S, I, aD, i, aE, aF, aG, aH, aI, aJ, aK, l, aL, T, q int32
	var aM, aN, aO, aP, aQ, r, aR, aS, aT, aU, c, U, J, n, aV, aW int32
	var aX, aY, aZ, a0, a1, s, a2, t, a3, a4, V, u, v, a5, W, a6 int32
	var a7, f, a8, w, a9, ba, X, x, y, bb, bc, Y, bd, Z, be, bf int32
	var aa, ab, ac, ad, ae, bg, af, ag, ah, ai, bh, bi, K, bj, bk, bl int32
	var L, N, O, P, Q, bm, bn, bo, bp, bq, br, z, bs, bt, bu, aj int32
	var bv, d, bw, ak, bx, by, j, bz, al, bA, bB, am, bC, an, A, bD int32
	var ao, bE, bF, bG, ap, bH, aq, bI, R, ar, bJ, bK, bL, bM, bN, B int32
	var C, D, E, F, G, bO, bP, bQ, bR, bS, bT, k, bU, bV, bW int32
	o = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	g = l0
	p = l1
	e = l2
	H = o
	S = o
	I = o
g:
	aD = m.G1
	if aD != 0 {
		goto h
	}
	i = int32(uint32(e) >> 1)
i:
	aE = m.G1
	if aE == 2 {
		goto j
	}
	l = o
k:
	aL = m.G1
	T = 0
	if base.B2i32(aL == T)|base.B2i32(l == T) != 0 {
		goto l
	}
	d = H
m:
	bw = m.G1
	if bw == 0 {
		goto n
	}
	j = I
o:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	A = i
s:
	bD = m.G1
	if A != 0 {
		goto t
	}
	ao = 1
u:
	if ao != 0 {
		goto v
	}
w:
	bG = m.G1
	if bG == 0 {
		goto x
	}
	R = g
	ar = e
y:
	bJ = m.G1
	if bJ == 0 {
		goto z
	}
A:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 3) != 0 {
		goto B
	}
a:
	bN = m.G1
	if bN == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	g = ax
	p = aC
	e = ay
	H = az
	S = aA
	I = aB
	goto g
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = G
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = F
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	m.StepsLeft = b
	return 0
h:
	i = S
	goto i
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	l = aK
	goto k
l:
	q = 0
	aM = m.G1
	if aM == 2 {
		goto D
	}
	c = i
	U = q
	J = q
	n = q
E:
	aV = m.G1
	if aV == 2 {
		goto F
	}
	s = q
G:
	a2 = m.G1
	if a2 != 0 {
		goto H
	}
	t = base.B2i32(c < 0)
I:
	a3 = m.G1
	if a3 == 0 {
		goto J
	}
	u = t
	v = J
K:
	a5 = m.G1
	W = 0
	if base.B2i32(a5 == W)|base.B2i32(s == W) != 0 {
		goto L
	}
	f = u
M:
	a8 = m.G1
	if a8 == 0 {
		goto N
	}
	w = v
O:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
	x = w
	y = n
Q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(s == 1) != 0 {
		goto R
	}
	Z = c
S:
	be = m.G1
	if be == 0 {
		goto T
	}
	ab = Z
U:
	ac = ab
	ad = x
	ae = y
V:
	bg = m.G1
	if bg == 0 {
		goto W
	}
	af = ac
	ag = f
	ah = ad
	ai = ae
X:
	bh = m.G1
	if bh == 0 {
		goto Y
	}
	K = af
Z:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(s == 2) != 0 {
		goto aa
	}
ab:
	bl = m.G1
	if bl == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bv = m.G1
	if bv == 1 {
		B = g
		C = e
		D = H
		E = i
		F = I
		G = 0
		goto b
	}
	d = aj
	goto m
D:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = aR
	U = aU
	J = aS
	n = aT
	goto E
c:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = Q
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = P
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	aj = 0
	goto d
F:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	s = a1
	goto G
H:
	t = U
	goto I
J:
	if t != 0 {
		af = c
		ag = t
		ah = J
		ai = n
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if 4 < uint32(c) {
		goto e
	}
	if uint32(c) <= 2 {
		goto e
	}
	V = c<<3 + 20
ad:
	u = a4
	v = V
	goto K
e:
	V = 40
	goto ad
L:
	m.StepsLeft = b - 1
	a6 = Fn4463(m, u, 8, v)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		L = c
		N = u
		O = v
		P = n
		Q = 0
		goto c
	}
	f = a6
	goto M
N:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 2
	w = base.B2i32(uint32(c) < 5)
	goto O
P:
	if w != 0 {
		ac = c
		ad = w
		ae = n
		goto V
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if ba&16777216 != 0 {
		goto ae
	}
	X = 17968704
af:
	x = f + 16
	y = X
	goto Q
ae:
	X = 17968592
	goto af
R:
	m.StepsLeft = b - 1
	bc = Fn7450(m, x, y, c)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bd = m.G1
	if bd == Y {
		L = c
		N = f
		O = x
		P = y
		Q = Y
		goto c
	}
	Z = bc
	goto S
T:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = bf | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	ab = aa
	goto U
W:
	aj = f
	goto d
Y:
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	K = bi
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16966559, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		L = K
		N = ag
		O = ah
		P = ai
		Q = 2
		goto c
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	by = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	j = (bx-e)<<2 + by
	goto o
p:
	m.StepsLeft = b - 1
	Fn4800(m, e, j, d)
	a = m.M
	b = m.StepsLeft
	al = 1
	bA = m.G1
	if bA == al {
		B = g
		C = e
		D = d
		E = i
		F = j
		G = al
		goto b
	}
	goto q
r:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am&32768 == 0 {
		goto ag
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d+28)))
	an = bC
ah:
	A = base.B2i32(uint32(i) <= uint32(an))
	goto s
ag:
	an = int32(uint32(am)>>16) & 15
	goto ah
t:
	ao = bD
	goto u
v:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 2) != 0 {
		goto ai
	}
aj:
	goto w
ai:
	m.StepsLeft = b - 1
	Fn118(m, g, p, e, j)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		B = g
		C = e
		D = d
		E = A
		F = j
		G = 2
		goto b
	}
	goto aj
x:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = bH - e
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aq
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+23)))
	R = base.B2i32(bI != 1)
	ar = aq
	goto y
z:
	if R != 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bK&8 != 0 {
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		B = R
		C = ar
		D = d
		E = A
		F = j
		G = 3
		goto b
	}
	goto a
C:
	m.StepsLeft = b
	return d
}
func Fn200(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Z, aa, ab, ac, ad, f, ae, af, ag, ah, ai, aj, c, g, o int32
	var x, y, p, ak, al, am, an, ao, ap, aq, q, ar, as, r, at, h int32
	var l, au, z, av, A, B, aw, ax, ay, az, aA, C, aB, aC, d, D int32
	var aD, aE, aF, aG, aH, aI, aJ, E, aK, aL, s, aM, aN, t, aO, F int32
	var G, aP, aQ, H, I, aR, aS, aT, aU, aV, aW, aX, J, aY, aZ, a0 int32
	var K, a1, u, a2, k, a3, L, a4, a5, N, O, e, v, w, a6, a7 int32
	var a8, P, n, Q, R, a9, S, ba, bb, bc, T, U, bd, be, bf, bg int32
	var V, W, X, Y, bh, bi, bj, bk, bl, bm, i, bn, bo, bp int32
	j = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	c = l0
	g = l1
	o = j
	x = j
	y = j
	p = j
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	q = j
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	h = x
	l = y
i:
	au = m.G1
	if l != 0 {
		goto j
	}
	z = 1
k:
	if z != 0 {
		goto l
	}
	k = g
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	e = k
	v = o
	w = l
o:
	a6 = m.G1
	a7 = m.G1
	if a7 != 0 {
		goto p
	}
	if v != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = P
	Q = base.B2i32(uint32(e) <= uint32(a8-P))
q:
	if Q != 0 {
		goto r
	}
	R = 1
s:
	if R != 0 {
		goto t
	}
	U = n
u:
	bd = m.G1
	if bd == 0 {
		goto v
	}
a:
	bg = m.G1
	if bg == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 24
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ae
	g = aj
	o = af
	x = ag
	y = ah
	p = ai
	goto e
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = Y
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 24
	m.StepsLeft = b
	return
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	q = aq
	goto g
h:
	as = m.G0
	r = as - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = g
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = r
	l = base.B2i32(at == 0)
	goto i
j:
	z = au
	goto k
l:
	av = m.G1
	A = 0
	if base.B2i32(av == A)|base.B2i32(q == A) != 0 {
		goto y
	}
	u = g
z:
	a2 = m.G1
	if a2 == 0 {
		goto A
	}
B:
	k = u
	goto m
y:
	B = 0
	aw = m.G1
	if aw == 2 {
		goto C
	}
	d = g
	D = B
D:
	aD = m.G1
	if aD == 2 {
		goto E
	}
	E = B
F:
	aK = m.G1
	if aK == 0 {
		goto G
	}
	s = D
H:
	aM = m.G1
	if aM == 0 {
		goto I
	}
	t = s
J:
	aO = m.G1
	F = 0
	if base.B2i32(aO == F)|base.B2i32(E == F) != 0 {
		goto K
	}
	H = d
L:
	I = H
M:
	aR = m.G1
	if aR == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = m.G1
	if a1 == 1 {
		V = g
		W = o
		X = l
		Y = 0
		goto b
	}
	u = K
	goto z
C:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 8
	aA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	aC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d = aB
	D = aC
	goto D
O:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
	K = 0
	goto c
E:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	E = aJ
	goto F
G:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	s = base.B2i32(aL&18432 == 2048)
	goto H
I:
	if s != 0 {
		I = d
		goto M
	}
	m.StepsLeft = b - 1
	aN = Fn6057(m, d)
	a = m.M
	b = m.StepsLeft
	t = aN
	goto J
K:
	G = 1
	m.StepsLeft = b - 1
	aP = Fn7532(m, t, d, G)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == G {
		goto O
	}
	H = aP
	goto L
N:
	K = I
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	goto B
n:
	L = k + 16
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if a4&32 != 0 {
		goto P
	}
	N = L
Q:
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e = O
	v = base.B2i32(O == 0)
	w = N
	goto o
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	N = a5
	goto Q
p:
	n = v
	Q = p
	goto q
r:
	R = a6
	goto s
t:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(q == 1) != 0 {
		goto R
	}
S:
	bb = m.G1
	if bb != 0 {
		goto T
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = bc
U:
	U = T
	goto u
R:
	m.StepsLeft = b - 1
	Fn192(m, c, e)
	a = m.M
	b = m.StepsLeft
	S = 1
	ba = m.G1
	if ba == S {
		V = e
		W = n
		X = w
		Y = S
		goto b
	}
	goto S
T:
	T = n
	goto U
v:
	if e != 0 {
		goto V
	}
W:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bf + e
	goto a
V:
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, be+U, w, e)
	goto W
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	m.G0 = h + 16
	goto x
}
func Fn334(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ag, ah, ai, aj, ak, n, al, am, an, ao, c, h, L, i, ap int32
	var aq, ar, as, at, au, av, j, aw, e, ax, ay, N, O, B, d, f int32
	var az, o, C, D, aA, P, aB, aC, Q, aD, aE, R, S, aF, E, aG int32
	var g, p, T, U, aH, V, aI, aJ, aK, W, X, Y, Z, F, q, aL int32
	var aa, aM, aN, aO, aP, aQ, G, aR, aS, aT, r, H, ab, aU, aV, aW int32
	var aX, aY, aZ, a0, ac, a1, a2, I, a3, ad, a4, a5, ae, a6, a7, a8 int32
	var a9, ba, bb, bc, J, bd, be, bf, af, bg, K, bh, k, s, t, u int32
	var bi, bj, bk, v, w, x, y, z, bl, bm, bn, bo, bp, bq, A, br int32
	var bs, bt int32
	l = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	c = l0
	h = l
	L = l
	i = l
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	j = l
g:
	aw = m.G1
	if aw != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	B = h
	d = e
	f = i
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	D = B
m:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(j == P) != 0 {
		goto n
	}
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
	Q = D
q:
	aD = m.G1
	aE = m.G1
	if aE != 0 {
		goto r
	}
	R = c + 20
	S = 1
	if f&S == 0 {
		goto s
	}
	E = R
t:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	g = E
	p = S
	T = base.B2i32(aG&128 == 0)
u:
	if T != 0 {
		goto v
	}
	U = 1
w:
	if U != 0 {
		goto x
	}
	F = g
	q = p
y:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	K = F
A:
	bh = m.G1
	if bh == 0 {
		goto B
	}
	k = K
	s = q
	t = d
	u = f
b:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	bk = m.G1
	if bk == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = al
	h = ao
	L = am
	i = an
	goto e
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = z
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	m.StepsLeft = b
	return 0
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	j = av
	goto g
h:
	e = L
	goto i
j:
	if e != 0 {
		k = c
		s = h
		t = e
		u = i
		goto b
	}
	if c&3 != 0 {
		k = c
		s = h
		t = e
		u = i
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 12 {
		k = c
		s = h
		t = e
		u = i
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = N & -2
	B = O
	d = O
	f = N
	goto k
l:
	o = B
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17201076 {
		Q = o
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if C != 0 {
		o = C
		goto F
	}
	D = C
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, d, 17201076)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		v = c
		w = D
		x = d
		y = f
		z = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	g = c
	p = Q
	T = d
	goto u
s:
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	E = aF
	goto t
v:
	U = aD
	goto w
x:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 1) != 0 {
		goto G
	}
H:
	aJ = m.G1
	if aJ != 0 {
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	W = 1
	X = aK << (uint(W) % 32)
	Y = X
	Z = X | W
J:
	F = Y
	q = Z
	goto y
G:
	m.StepsLeft = b - 1
	Fn371(m, g)
	a = m.M
	b = m.StepsLeft
	V = 1
	aI = m.G1
	if aI == V {
		v = g
		w = p
		x = d
		y = f
		z = V
		goto a
	}
	goto H
I:
	Y = g
	Z = p
	goto J
z:
	aa = 0
	aM = m.G1
	if aM == 2 {
		goto K
	}
	r = q
	H = 172801
	ab = aa
L:
	aU = m.G1
	if aU == 2 {
		goto M
	}
	ac = aa
N:
	a1 = m.G1
	if a1 == 0 {
		goto O
	}
	I = ab
P:
	a3 = m.G1
	ad = 0
	if base.B2i32(a3 == ad)|base.B2i32(ac == ad) != 0 {
		goto Q
	}
	ae = r
R:
	a6 = m.G1
	if a6 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = m.G1
	if bg == 1 {
		v = F
		w = q
		x = d
		y = f
		z = 2
		goto a
	}
	K = af
	goto A
K:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 12
	aQ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	aS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(G)+8))
	r = aR
	H = aS
	ab = aT
	goto L
T:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	af = 0
	goto c
M:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ac = a0
	goto N
O:
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	I = a2
	goto P
Q:
	m.StepsLeft = b - 1
	a4 = Fn6870(m, I, r, H)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto T
	}
	ae = a4
	goto R
S:
	af = ae
	goto c
B:
	m.StepsLeft = b
	return K
C:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16871513)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		v = k
		w = s
		x = t
		y = u
		z = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aq, ar, as, at, au, h, av, aw, ax, ay, az, c, q, G, ad int32
	var ae, aA, aB, aC, aD, aE, aF, aG, i, aH, aI, af, r, e, aJ, aK int32
	var H, I, J, s, f, t, aL, u, aM, ag, aN, aO, K, aP, ah, L int32
	var aQ, N, O, aR, j, aS, aT, aU, aV, aW, k, aX, aY, aZ, a0, a1 int32
	var l, g, ai, aj, P, a2, a3, a4, a5, a6, a7, a8, v, a9, ba, ak int32
	var bb, bc, Q, d, bd, w, be, al, bf, bg, x, bh, bi, y, bj, bk int32
	var am, bl, R, bm, bn, bo, S, T, U, bp, an, bq, br, bs, V, W int32
	var X, Y, Z, bt, bu, bv, bw, bx, by, n, bz, bA, bB, ao, bC, z int32
	var o, bD, bE, bF, aa, bG, A, ab, ac, bH, ap, bI, bJ, B, C, D int32
	var E, bK, bL, bM, bN, bO, bP, p, bQ, bR, bS int32
	_ = bq
	F = 0
	aq = m.G1
	if aq == 2 {
		goto g
	}
	c = l0
	q = l1
	G = l2
	ad = F
	ae = F
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	i = F
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	r = ad
	e = ae
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	s = c
	f = q
	t = r
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	u = s
p:
	aM = m.G1
	ag = 0
	if base.B2i32(aM == ag)|base.B2i32(i == ag) != 0 {
		goto q
	}
	K = u
r:
	aP = m.G1
	if aP == 0 {
		goto s
	}
	N = K
	O = t
t:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	z = N
	o = O
c:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	aa = z
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	A = aa
	ab = f
	ac = o
d:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
A:
	bJ = m.G1
	if bJ == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = av
	q = az
	G = aw
	ad = ax
	ae = ay
	goto h
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = E
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = e
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 20
	m.StepsLeft = b
	return 0
i:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	i = aG
	goto j
k:
	aI = m.G0
	af = aI - 16
	m.G0 = af
	r = base.B2i32(c < 0)
	e = af
	goto l
m:
	if r != 0 {
		A = c
		ab = q
		ac = r
		goto d
	}
	if c == 0 {
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	H = base.B2i32(c == 1)
	I = aK
D:
	if H == 0 {
		A = c
		ab = I
		ac = H
		goto d
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	s = base.B2i32(c <= J)
	f = I
	t = J
	goto n
C:
	H = 1
	I = 2
	goto D
o:
	if s != 0 {
		z = s
		o = t
		goto c
	}
	u = e + 12
	goto p
q:
	m.StepsLeft = b - 1
	aN = Fn381(m, f, u)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		B = u
		C = f
		D = t
		E = 0
		goto a
	}
	K = aN
	goto r
s:
	ah = 0
	L = base.B2i32(K == ah)
	if L != ah {
		N = L
		O = 0
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = L
	o = aQ
	goto c
u:
	j = 0
	aS = m.G1
	if aS == 2 {
		goto E
	}
	l = 16899147
	g = j
	ai = j
	aj = j
	P = j
F:
	a2 = m.G1
	if a2 == 2 {
		goto G
	}
	v = j
H:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
	Q = ai
	d = aj
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	w = Q
L:
	be = m.G1
	al = 0
	if base.B2i32(be == al)|base.B2i32(v == al) != 0 {
		goto M
	}
	x = w
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
	y = P
P:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(v == 1) != 0 {
		goto Q
	}
	R = g
R:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	S = l
	T = R
	U = x
T:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(v == 2) != 0 {
		goto U
	}
e:
	bs = m.G1
	if bs == 0 {
		goto V
	}
f:
	ao = 1
	bC = m.G1
	if bC == ao {
		B = N
		C = f
		D = O
		E = ao
		goto a
	}
	goto v
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 20
	aW = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = aX
	g = a1
	ai = aY
	aj = aZ
	P = a0
	goto F
b:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = Z
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Y
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
	goto f
G:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	v = a8
	goto H
I:
	ba = m.G0
	ak = ba - 16
	m.G0 = ak
	m.StepsLeft = b - 1
	bb = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	Q = base.B2i32(bc&-3 == 0)
	d = ak
	goto J
K:
	if Q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	w = d + 8
	goto L
M:
	m.StepsLeft = b - 1
	bf = Fn8830(m, w)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		V = l
		W = g
		X = w
		Y = P
		Z = 0
		goto b
	}
	x = bf
	goto N
O:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = bi
	goto P
Q:
	m.StepsLeft = b - 1
	bk = Fn4000(m, 0, x, y, l, g)
	a = m.M
	b = m.StepsLeft
	am = 1
	bl = m.G1
	if bl == am {
		V = l
		W = g
		X = x
		Y = y
		Z = am
		goto b
	}
	R = bk
	goto R
S:
	bn = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	bo = *(*int32)(unsafe.Add(a, _consts[4]))
	S = bn
	T = bo
	U = d + 12
	goto T
U:
	an = 1
	m.StepsLeft = b - 1
	bq = Fn8712(m, S, T, an, U)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == an {
		V = S
		W = T
		X = U
		Y = y
		Z = 2
		goto b
	}
	goto e
V:
	m.G0 = d + 16
	goto f
w:
	m.StepsLeft = b - 1
	bE = Fn379(m, G, o)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		B = z
		C = f
		D = o
		E = 2
		goto a
	}
	aa = bE
	goto x
y:
	m.G0 = e + 16
	m.StepsLeft = b
	return aa
z:
	ap = 1
	m.StepsLeft = b - 1
	Fn8601(m, A, 0, ap)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == ap {
		B = A
		C = ab
		D = ac
		E = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn460(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, ao, ap, aq, ar, as, D, at, au, av, U, E, F, aw, ax, ay int32
	var az, aA, aB, aC, f, aD, aE, n, g, o, aF, V, p, aG, aH, aI int32
	var aJ, aK, G, aL, aM, aN, h, W, X, aO, aP, aQ, aR, aS, aT, aU int32
	var i, aV, aW, Y, Z, d, aa, j, aX, aY, aZ, ab, a0, a1, H, a2 int32
	var q, a3, k, a4, a5, ac, a6, r, a7, ad, a8, s, a9, ba, bb, I int32
	var bc, J, bd, be, bf, t, u, v, bg, bh, bi, bj, bk, bl, K, bm int32
	var bn, bo, ae, bp, L, bq, l, e, af, br, bs, w, N, O, bt, ag int32
	var bu, bv, ah, P, ai, bw, aj, c, x, ak, bx, y, by, Q, bz, bA int32
	var al, bB, R, bC, bD, bE, am, bF, z, A, B, C, bG, bH, bI, bJ int32
	var bK, bL, S, bM, bN, bO int32
	var an int64
	T = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	U = l0
	E = l1
	F = T
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	f = T
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	g = U
	o = E
j:
	aF = m.G1
	V = 0
	if base.B2i32(aF == V)|base.B2i32(f == V) != 0 {
		goto k
	}
	L = o
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	w = g
	N = L
	O = F
n:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	ah = w
	P = N
	ai = O
r:
	bw = m.G1
	if bw != 0 {
		goto s
	}
	aj = P + 1
t:
	c = ah
	x = aj
	ak = ai
u:
	bx = m.G1
	if bx != 0 {
		goto v
	}
	y = c + 12
w:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
y:
	bA = m.G1
	if bA == 0 {
		goto z
	}
	R = x
A:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	am = R
C:
	bF = m.G1
	if bF == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	au = *(*int32)(unsafe.Add(a, uint32(D)+8))
	av = *(*int32)(unsafe.Add(a, uint32(D)+4))
	U = at
	E = av
	F = au
	goto f
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = C
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(S))) = z
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = B
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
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
	f = aC
	goto h
i:
	aE = m.G0
	n = aE - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = E
	g = n
	o = n + 28
	goto j
k:
	p = 0
	aG = m.G1
	if aG == 2 {
		goto E
	}
	h = o
	W = p
	X = p
F:
	aO = m.G1
	if aO == 2 {
		goto G
	}
	i = p
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	d = W
	aa = p
	j = X
J:
	aX = m.G1
	if aX == 0 {
		goto K
	}
L:
	aZ = m.G1
	ab = 0
	if base.B2i32(aZ == ab)|base.B2i32(i == ab) != 0 {
		goto M
	}
	H = d
N:
	a2 = m.G1
	if a2 == 0 {
		goto O
	}
P:
	q = H
Q:
	a3 = m.G1
	if a3 != 0 {
		goto R
	}
	k = j + 12
S:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(i == 1) != 0 {
		goto T
	}
	r = q
U:
	a7 = m.G1
	if a7 == 0 {
		goto V
	}
	s = r
W:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(i == 2) != 0 {
		goto X
	}
Y:
	bb = m.G1
	if bb == 0 {
		goto Z
	}
	I = s
aa:
	bc = m.G1
	if bc == 0 {
		goto ab
	}
	J = I
ac:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 3) != 0 {
		goto ad
	}
ae:
	bf = m.G1
	if bf == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bp = m.G1
	if bp == 1 {
		z = g
		A = o
		B = F
		C = 0
		goto a
	}
	L = ae
	goto l
E:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 12
	aK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	aM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	h = aL
	W = aM
	X = aN
	goto F
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = v
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(K))) = t
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = j
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	ae = 0
	goto c
G:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	i = aU
	goto H
I:
	aW = m.G0
	Y = aW - 16
	m.G0 = Y
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	d = Z
	aa = base.B2i32(Z == 0)
	j = Y
	goto J
K:
	if aa != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if aY&31 == 5 {
		q = d
		goto Q
	}
d:
	goto L
M:
	m.StepsLeft = b - 1
	a0 = Fn6094(m, d, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		t = h
		u = d
		v = 0
		goto b
	}
	H = a0
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	goto P
R:
	k = h
	goto S
T:
	m.StepsLeft = b - 1
	a5 = Fn7614(m, q, k)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a6 = m.G1
	if a6 == ac {
		t = k
		u = q
		v = ac
		goto b
	}
	r = a5
	goto U
V:
	if r != 0 {
		I = r
		goto aa
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if a8 != 0 {
		J = ad
		goto ac
	}
	s = ad
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, s, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		t = k
		u = s
		v = 2
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.G0 = j + 16
	ae = I
	goto c
ad:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		t = k
		u = J
		v = 3
		goto b
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = L
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if e == 0 {
		c = g
		x = l
		ak = e
		goto u
	}
	if e == 58 {
		ah = g
		P = l
		ai = e
		goto r
	}
	af = l + 1
	br = base.B2i32(245 < uint32((e-58)&255))
	if 245 < uint32((e-58)&255) {
		l = af
		goto ag
	}
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
	w = bs
	N = af
	O = br
	goto n
o:
	m.StepsLeft = b - 1
	Fn3993(m, w, 16860571, 0)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bu = m.G1
	if bu == ag {
		z = w
		A = N
		B = O
		C = ag
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aj = P
	goto t
v:
	y = ak
	goto w
x:
	Q = 1
	m.StepsLeft = b - 1
	Fn516(m, y, x, Q, Q)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == Q {
		z = c
		A = x
		B = y
		C = 2
		goto a
	}
	goto y
z:
	an = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = an
	al = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	bB = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	R = bB
	goto A
B:
	m.StepsLeft = b - 1
	bD = Fn517(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		z = c
		A = R
		B = y
		C = 3
		goto a
	}
	am = bD
	goto C
D:
	m.G0 = c + 32
	m.StepsLeft = b
	return am
}
func Fn484(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ab, ac, ad, ae, af, g, ag, ah, ai, aj, ak, o, e, J, K int32
	var L, al, am, an, ao, ap, aq, ar, h, as, at, i, p, c, y, au int32
	var N, O, av, aw, z, ax, q, ay, az, aA, P, aB, A, aC, j, aD int32
	var aE, k, aF, Q, aG, aH, aI, B, aJ, C, aK, R, aL, aM, aN, aO int32
	var aP, r, aQ, aR, aS, aT, D, E, F, S, aU, aV, aW, aX, aY, aZ int32
	var a0, G, a1, a2, f, s, t, d, a3, T, a4, a5, a6, a7, H, a8 int32
	var I, a9, ba, U, bb, V, W, bc, bd, be, bf, bg, bh, u, bi, bj int32
	var bk, X, bl, Y, Z, bm, v, w, x, bn, bo, bp, bq, br, bs, l int32
	var bt, bu, bv int32
	var bw, aa int64
	n = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	o = l0
	e = l1
	J = n
	K = n
	L = n
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	h = n
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	p = J
	c = K
	y = L
i:
	au = m.G1
	N = 0
	if base.B2i32(au == N)|base.B2i32(h == N) != 0 {
		goto j
	}
	z = p
k:
	ax = m.G1
	if ax != 0 {
		goto l
	}
	q = base.B2i32(z == 0)
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
o:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	A = e
q:
	aC = m.G1
	if aC == 0 {
		Z = A
		goto r
	}
	j = A
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	k = q
u:
	aF = m.G1
	if k != 0 {
		goto v
	}
	Q = 1
w:
	if Q != 0 {
		goto x
	}
	C = k
y:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	Y = j
A:
	Z = Y
r:
	bm = m.G1
	if bm == 0 {
		goto B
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
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = ag
	e = ak
	J = ah
	K = ai
	L = aj
	goto e
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = x
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = y
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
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
	h = ar
	goto g
h:
	at = m.G0
	i = at - 32
	m.G0 = i
	bw = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bw
	p = i + 24
	c = i
	y = i + 16
	goto i
j:
	O = 1
	m.StepsLeft = b - 1
	av = Fn529(m, o, e, p, y, O)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == O {
		v = e
		w = p
		x = 0
		goto a
	}
	z = av
	goto k
l:
	q = z
	goto m
n:
	if q != 0 {
		j = e
		goto s
	}
	aa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	goto o
p:
	m.StepsLeft = b - 1
	aA = Fn517(m, c)
	a = m.M
	b = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		v = e
		w = q
		x = P
		goto a
	}
	A = aA
	goto q
t:
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	k = aE
	goto u
v:
	Q = aF
	goto w
x:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	B = k
D:
	aJ = m.G1
	if aJ == 0 {
		goto E
	}
F:
	C = B
	goto y
C:
	m.StepsLeft = b - 1
	aH = Fn7939(m, 16830062, 9)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		v = j
		w = k
		x = 2
		goto a
	}
	B = aH
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[7])) = B
	goto F
z:
	R = 0
	aL = m.G1
	if aL == 2 {
		goto G
	}
	D = o
	E = j
	F = C
	S = R
H:
	aU = m.G1
	if aU == 2 {
		goto I
	}
	G = R
J:
	a1 = m.G1
	if a1 == 0 {
		goto K
	}
	s = D
	t = E
	d = S
L:
	a3 = m.G1
	T = 0
	if base.B2i32(a3 == T)|base.B2i32(G == T) != 0 {
		goto M
	}
N:
	a5 = m.G1
	if a5 == 0 {
		goto O
	}
	H = s
P:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(G == 1) != 0 {
		goto Q
	}
	U = t
R:
	bb = m.G1
	if bb == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bl = m.G1
	if bl == 1 {
		v = j
		w = C
		x = 3
		goto a
	}
	Y = X
	goto A
G:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = aQ
	E = aR
	F = aS
	S = aT
	goto H
c:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = W
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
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
	G = a0
	goto J
K:
	a2 = m.G0
	f = a2 - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	s = f + 12
	t = f + 8
	d = f
	goto L
M:
	m.StepsLeft = b - 1
	Fn5883(m, s, t)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		V = s
		W = 0
		goto c
	}
	goto N
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = a7
	goto P
Q:
	I = 1
	m.StepsLeft = b - 1
	a9 = Fn8625(m, H, F, I, d)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == I {
		V = H
		W = I
		goto c
	}
	U = a9
	goto R
S:
	m.G0 = d + 16
	X = U
	goto b
B:
	m.G0 = c + 32
	m.StepsLeft = b
	return Z
}
func Fn555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, r, s, e, t, u, v, w, f, i, x, d, k, c, y, l int32
	var n, o, R, p, z, g, h, A, B, C, j, D, E, F, q, G int32
	var H, S, I int32
	var J, K, T, U, L, N, O, V, P int64
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	s = Q - r
	if s != 0 {
		i = s
		goto a
	}
	e = r<<2 + 16
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	u = *(*int32)(unsafe.Add(b, uint32(l1+e)))
	if t != u {
		goto c
	}
	w = 4
	if 24 < e+w {
		e = e - w
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn9848(m, 24)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(f)+20)) = 0
	J = 4294967296
	*(*int64)(unsafe.Add(b, uint32(f)+12)) = J
	*(*int64)(unsafe.Add(b, uint32(f)+4)) = J
	m.StepsLeft = a
	return f
a:
	x = 0
	if i < x {
		goto e
	}
	d = l0
f:
	k = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	c = Fn9848(m, int32(int64(int32(4)<<(uint(k)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto g
	}
	I = 0
h:
	m.StepsLeft = a
	return I
c:
	if uint32(t) < uint32(u) {
		goto i
	}
	v = 1
j:
	i = v
	goto a
i:
	v = -1
	goto j
d:
	m.StepsLeft = a
	return 0
e:
	d = l1
	goto f
g:
	y = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = int32(1) << (uint(k) % 32)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = int32(uint32(i) >> 31)
	if i < y {
		goto k
	}
	l = l1
l:
	n = 20
	o = l + n
	R = *(*int32)(unsafe.Add(b, uint32(l)+16))
	p = c + n
	z = *(*int32)(unsafe.Add(b, uint32(d)+16))
	g = x
	K = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int64(*(*uint32)(unsafe.Add(b, uint32(g+d+20))))
	U = int64(*(*uint32)(unsafe.Add(b, uint32(g+o))))
	L = T - (K + U)
	*(*uint32)(unsafe.Add(b, uint32(p+g))) = uint32(L)
	N = int64(uint64(L)>>32) & 1
	h = g + 4
	if uint32(o+h) < uint32(o+R<<2) {
		g = h
		K = N
		goto m
	}
	A = d + n + z<<2
	B = h + d
	if uint32(A) <= uint32(B+20) {
		goto n
	}
	C = p + h
	j = 0
	O = N
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = j + B
	V = int64(*(*uint32)(unsafe.Add(b, uint32(D+20))))
	P = V - O
	*(*uint32)(unsafe.Add(b, uint32(C+j))) = uint32(P)
	E = j + 4
	if uint32(D+24) < uint32(A) {
		j = E
		O = int64(uint64(P)>>32) & 1
		goto o
	}
	F = C + E
p:
	q = F - 4
	G = z + 1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G - 1
	S = *(*int32)(unsafe.Add(b, uint32(q)))
	if S == 0 {
		q = q - 4
		G = H
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = H
	I = c
	goto h
k:
	l = l0
	goto l
n:
	F = p + h
	goto p
}
func Fn647(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aw, ax, ay, az, aA, O, aB, aC, t, P, aD, aE, aF, aG, aH int32
	var aI, aJ, d, aK, aL, g, aM, Q, aN, R, o, aO, aP, aQ, aR, aS int32
	var h, aT, aU, aV, aW, aX, u, v, p, S, T, aY, aZ, a0, a1, a2 int32
	var a3, a4, U, a5, a6, w, V, a7, a8, a9, x, y, ba, W, bb, bc int32
	var X, bd, be, bf, bg, bh, bi, bj, i, bk, bl, bm, Y, bn, c, bo int32
	var Z, bp, bq, z, A, br, bs, bt, bu, bv, bw, bx, by, j, bz, bA int32
	var bB, bC, bD, bE, bF, aa, bG, bH, ab, bI, bJ, bK, bL, bM, bN, ac int32
	var bO, bP, bQ, bR, bS, ad, bT, bU, q, ae, bV, B, bW, C, bX, bY int32
	var bZ, b0, b1, af, b2, b3, D, E, b4, b5, b6, b7, b8, b9, ca, F int32
	var cb, ag, cc, cd, G, ce, cf, ah, cg, e, ch, ai, aj, ci, cj, ck int32
	var cl, cm, cn, ak, co, cp, cq, al, cr, r, cs, ct, cu, H, cv, cw int32
	var cx, cy, cz, am, cA, cB, I, J, cC, cD, cE, cF, cG, cH, cI, K int32
	var cJ, an, cK, cL, L, cM, cN, ao, cO, f, cP, ap, aq, cQ, cR, cS int32
	var cT, cU, cV, ar, cW, cX, cY, as, cZ, N, c0, c1, c2, c3, c4, c5 int32
	var at, au, c6, k, l, n, c7, c8, c9, da, db, dc, av, dd, de, df int32
	s = 0
	aw = m.G1
	if aw == 2 {
		goto h
	}
	t = s
	P = s
i:
	aD = m.G1
	if aD == 2 {
		goto j
	}
	d = s
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	g = P
m:
	aM = m.G1
	if g != 0 {
		goto n
	}
	Q = 1
o:
	if Q != 0 {
		goto p
	}
	au = g
q:
	c6 = m.G1
	if c6 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 8
	aA = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	aC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	t = aC
	P = aB
	goto i
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = n
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(av))) = l
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = k
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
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
	d = aJ
	goto k
l:
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	g = aL
	goto m
n:
	Q = aM
	goto o
p:
	aN = m.G1
	R = 0
	if base.B2i32(aN == R)|base.B2i32(d == R) != 0 {
		goto s
	}
	c = g
t:
	bo = m.G1
	if bo == 0 {
		goto u
	}
	A = t
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
x:
	bU = m.G1
	if bU == 0 {
		goto y
	}
	B = A
z:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	r = B
B:
	cs = m.G1
	if cs == 0 {
		goto C
	}
D:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	N = r
F:
	c0 = m.G1
	if c0 == 0 {
		goto G
	}
H:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
J:
	c4 = m.G1
	if c4 != 0 {
		goto K
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[8]))
	at = c5
L:
	au = at
	goto q
s:
	o = 0
	aO = m.G1
	if aO == 2 {
		goto M
	}
	u = o
	v = 24
	p = 17218012
	S = o
	T = o
N:
	aY = m.G1
	if aY == 2 {
		goto O
	}
	U = o
P:
	a5 = m.G1
	if a5 == 0 {
		goto Q
	}
	x = S
	y = T
R:
	ba = m.G1
	W = 0
	if base.B2i32(ba == W)|base.B2i32(U == W) != 0 {
		goto S
	}
	X = p
T:
	bd = m.G1
	if bd == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		k = t
		l = g
		n = 0
		goto a
	}
	c = Y
	goto t
M:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = aT
	v = aU
	p = aV
	S = aX
	T = aW
	goto N
V:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	Y = 0
	goto c
O:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	U = a4
	goto P
Q:
	a6 = m.G0
	w = a6 - 16
	m.G0 = w
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = V
	a7 = *(*int32)(unsafe.Add(a, uint32(V+28)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+328)))
	x = a9
	y = w
	goto R
S:
	m.StepsLeft = b - 1
	bb = Fn4474(m, x, u, v, p)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto V
	}
	X = bb
	goto T
U:
	m.G0 = y + 16
	Y = X
	goto c
u:
	Z = c + 20
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bp&1 == 0 {
		goto W
	}
	z = Z
X:
	*(*int32)(unsafe.Add(a, _consts[8])) = z
	A = z
	goto v
W:
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	z = bq
	goto X
w:
	bs = m.G1
	if bs == 2 {
		goto Y
	}
	j = c
Z:
	bz = m.G1
	if bz == 2 {
		goto aa
	}
	aa = 0
ab:
	bG = m.G1
	if bG == 0 {
		goto ac
	}
ad:
	bH = m.G1
	ab = 0
	if base.B2i32(bH == ab)|base.B2i32(aa == ab) != 0 {
		goto ae
	}
b:
	ad = 1
	bT = m.G1
	if bT == ad {
		k = A
		l = c
		n = ad
		goto a
	}
	goto x
Y:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	j = by
	goto Z
af:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + ac
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = j
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + ac
	goto b
aa:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aa = bF
	goto ab
ac:
	if j == 0 {
		goto b
	}
	if j&3 != 0 {
		goto b
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn8806(m, j)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto af
	}
	goto b
y:
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ae
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bV
	B = q
	goto z
A:
	C = 0
	bX = m.G1
	if bX == 2 {
		goto ag
	}
	D = C
	E = C
ah:
	b4 = m.G1
	if b4 == 2 {
		goto ai
	}
	F = C
aj:
	cb = m.G1
	ag = 0
	if base.B2i32(cb == ag)|base.B2i32(F == ag) != 0 {
		goto ak
	}
	G = E
al:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(F == 1) != 0 {
		goto am
	}
	e = D
an:
	ch = m.G1
	if ch == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cr = m.G1
	if cr == 1 {
		k = B
		l = c
		n = 2
		goto a
	}
	r = al
	goto B
ag:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(af)))
	b3 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	D = b2
	E = b3
	goto ah
e:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aj
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = D
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ai
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	al = 0
	goto d
ai:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	F = ca
	goto aj
ak:
	m.StepsLeft = b - 1
	cc = Fn4592(m, 48)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		ai = E
		aj = 0
		goto e
	}
	G = cc
	goto al
am:
	m.StepsLeft = b - 1
	cf = Fn4592(m, 24)
	a = m.M
	b = m.StepsLeft
	ah = 1
	cg = m.G1
	if cg == ah {
		ai = G
		aj = ah
		goto e
	}
	e = cf
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 18082736
	*(*int64)(unsafe.Add(a, uint32(e))) = 770
	al = e
	goto d
C:
	ct = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = r
	goto D
E:
	H = 0
	cv = m.G1
	if cv == 2 {
		goto ap
	}
	I = H
	J = H
aq:
	cC = m.G1
	if cC == 2 {
		goto ar
	}
	K = H
as:
	cJ = m.G1
	an = 0
	if base.B2i32(cJ == an)|base.B2i32(K == an) != 0 {
		goto at
	}
	L = J
au:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(K == 1) != 0 {
		goto av
	}
	f = I
aw:
	cP = m.G1
	if cP == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cZ = m.G1
	if cZ == 1 {
		k = r
		l = c
		n = 3
		goto a
	}
	N = as
	goto F
ap:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(am)))
	cB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	I = cA
	J = cB
	goto aq
g:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aq
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = I
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	as = 0
	goto f
ar:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	K = cI
	goto as
at:
	m.StepsLeft = b - 1
	cK = Fn4592(m, 48)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		ap = J
		aq = 0
		goto g
	}
	L = cK
	goto au
av:
	m.StepsLeft = b - 1
	cN = Fn4592(m, 24)
	a = m.M
	b = m.StepsLeft
	ao = 1
	cO = m.G1
	if cO == ao {
		ap = L
		aq = ao
		goto g
	}
	f = cN
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 18082744
	*(*int64)(unsafe.Add(a, uint32(f))) = 770
	as = f
	goto f
G:
	c1 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c1)+16)) = N
	goto H
I:
	m.StepsLeft = b - 1
	Fn4477(m, c)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		k = N
		l = c
		n = 4
		goto a
	}
	goto J
K:
	at = c
	goto L
r:
	m.StepsLeft = b
	return au
}
func Fn778(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, e, as, at, au, av, aw, ax, ay, c, g int32
	var d, J, K, L, N, az, aA, aB, aC, aD, aE, aF, u, aG, aH, O int32
	var P, Q, aI, aJ, aK, R, aL, aM, aN, v, w, aO, l, aP, n, aQ int32
	var S, o, aR, x, h, T, U, V, W, y, X, Y, Z, z, aa, ab int32
	var aS, j, ac, aT, p, A, k, q, B, aU, ad, ae, aV, aW, aX, aY int32
	var aZ, r, a0, a1, a2, a3, s, C, D, af, a4, a5, a6, a7, a8, a9 int32
	var ba, ag, bb, bc, E, bd, ah, be, bf, ai, bg, bh, bi, bj, bk, bl int32
	var bm, t, bn, bo, bp, aj, bq, F, br, bs, bt, G, H, bu, I, bv int32
	var bw, bx, by, bz, ak, al, am, bA, bB, bC, bD, bE, bF, f, bG, bH int32
	var bI int32
	_ = bv
	i = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	c = l0
	g = l1
	d = l2
	J = i
	K = i
	L = i
	N = i
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	u = i
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	p = g
	A = J
	k = K
	q = L
	B = N
k:
	aU = m.G1
	ad = 0
	if base.B2i32(aU == ad)|base.B2i32(u == ad) != 0 {
		goto l
	}
	F = p
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	G = F
	H = d
o:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(u == 1) != 0 {
		goto p
	}
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
f:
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
	c = as
	g = ay
	d = at
	J = au
	K = av
	L = aw
	N = ax
	goto g
c:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = am
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 28
	m.StepsLeft = b
	return
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	u = aF
	goto i
j:
	aH = m.G0
	O = aH - 16
	m.G0 = O
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+144))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q != aI {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aJ != Q {
		v = P
		w = 0
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	R = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = R + aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = R + aN
	v = aM
	w = aK
d:
	if d&3 == 0 {
		h = d
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aO == 0 {
		goto u
	}
	l = d + 1
	if l&3 == 0 {
		h = l
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aP == 0 {
		j = l
		goto b
	}
	n = d + 2
	if n&3 == 0 {
		h = n
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aQ == 0 {
		j = n
		goto b
	}
	S = 3
	o = d + S
	if o&S == 0 {
		h = o
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aR == 0 {
		j = o
		goto b
	}
	x = d + 4
	if x&3 != 0 {
		j = x
		goto b
	}
	h = x
a:
	T = h - 5
	U = h - 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 4
	W = T + V
	y = U + V
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = y
		goto v
	}
	Z = W
	z = y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 1
	ab = Z + aa
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aS != 0 {
		Z = ab
		z = z + aa
		goto w
	}
	j = ab
b:
	ac = j - d
x:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+156))
	p = ac
	A = aT
	k = O
	q = v
	B = w
	goto k
t:
	v = P
	w = 0
	goto d
u:
	ac = 0
	goto x
l:
	ae = 0
	aV = m.G1
	if aV == 2 {
		goto y
	}
	s = d
	C = p
	D = A
	af = ae
z:
	a4 = m.G1
	if a4 == 2 {
		goto A
	}
	ag = ae
B:
	bb = m.G1
	if bb == 0 {
		goto C
	}
	E = af
D:
	bd = m.G1
	ah = 0
	if base.B2i32(bd == ah)|base.B2i32(ag == ah) != 0 {
		goto E
	}
	ai = s
F:
	bg = m.G1
	if bg == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bq = m.G1
	if bq == 1 {
		ak = p
		al = d
		am = 0
		goto c
	}
	F = aj
	goto m
y:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 16
	aZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = a0
	C = a1
	D = a2
	af = a3
	goto z
H:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = E
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	aj = 0
	goto e
A:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ag = ba
	goto B
C:
	bc = *(*int32)(unsafe.Add(a, _consts[11]))
	E = bc
	goto D
E:
	m.StepsLeft = b - 1
	be = Fn7527(m, E, s, C, D)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto H
	}
	ai = be
	goto F
G:
	aj = ai
	goto e
n:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	bt = *(*int32)(unsafe.Add(a, _consts[12]))
	G = bt
	H = bs
	goto o
p:
	I = 1
	m.StepsLeft = b - 1
	bv = Fn8625(m, H, G, I, k)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == I {
		ak = G
		al = H
		am = I
		goto c
	}
	goto q
r:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	bz = by | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(bz)
	if q != 0 {
		goto I
	}
J:
	m.G0 = k + 16
	goto s
I:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	goto J
}
func Fn1052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, r, s, f, ae int32
	var af, aQ, aR, aS, aT, aU, aV, aW, d, aX, aY, J, g, K, aZ, ag int32
	var a0, a1, h, a2, a3, t, a4, L, ah, a5, u, i, j, a6, ai, a7 int32
	var aj, a8, a9, ba, bb, bc, ak, bd, be, v, al, bf, N, bg, bh, bi int32
	var bj, bk, bl, bm, bn, am, bo, bp, O, bq, an, br, bs, P, bt, bu int32
	var bv, bw, bx, by, ao, bz, bA, bB, ap, aq, bC, ar, w, bD, x, bE int32
	var bF, bG, bH, bI, y, bJ, bK, bL, bM, z, Q, R, as, bN, bO, bP int32
	var bQ, bR, bS, bT, at, bU, bV, bW, S, T, bX, au, bY, bZ, av, b0 int32
	var b1, b2, b3, b4, b5, b6, A, b7, b8, b9, aw, ca, U, cb, ax, B int32
	var V, cc, C, cd, ce, cf, D, cg, E, ch, ci, cj, ck, cl, F, cm int32
	var cn, co, cp, W, ay, az, aA, cq, cr, cs, ct, cu, cv, cw, aB, cx int32
	var cy, X, k, cz, c, cA, cB, cC, cD, cE, cF, aC, cG, cH, Y, cI int32
	var aD, cJ, Z, cK, G, aa, ab, ac, cL, aE, aF, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, H, cU, cV, cW, cX, ad, cY, l, n, o, p, cZ, c0 int32
	var c1, c2, c3, c4, q, c5, c6, c7 int32
	I = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	r = l0
	s = l1
	f = l2
	ae = I
	af = I
i:
	aQ = m.G1
	if aQ == 2 {
		goto j
	}
	d = I
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	g = ae
	K = af
m:
	aZ = m.G1
	ag = 0
	if base.B2i32(aZ == ag)|base.B2i32(d == ag) != 0 {
		goto n
	}
	h = s
o:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	t = r
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	u = t
	i = h
	j = f
s:
	a6 = m.G1
	if i != 0 {
		goto t
	}
	ai = 1
u:
	if ai != 0 {
		goto v
	}
	w = i
w:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	U = u
y:
	cb = m.G1
	if cb == 0 {
		ad = U
		goto c
	}
	ax = U
	B = w
	V = j
z:
	cc = m.G1
	if cc != 0 {
		goto A
	}
	C = g + 4
B:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	D = C
D:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
F:
	ad = D
c:
	cY = m.G1
	if cY == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = aL
	s = aP
	f = aM
	ae = aN
	af = aO
	goto i
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = p
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = K
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 20
	m.StepsLeft = b
	return 0
j:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	d = aW
	goto k
l:
	aY = m.G0
	J = aY - 16
	m.G0 = J
	g = J
	K = J + 4
	goto m
n:
	m.StepsLeft = b - 1
	a0 = Fn1074(m, f, K, r, s)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		l = r
		n = s
		o = f
		p = 0
		goto a
	}
	h = a0
	goto o
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = a3
	goto q
r:
	if t != 0 {
		ax = t
		B = h
		V = f
		goto z
	}
	L = 2
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if ah == L {
		ad = L
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u = L
	i = a5
	j = ah
	goto s
t:
	ai = a6
	goto u
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	ar = i
I:
	w = ar
	goto w
H:
	aj = 0
	a8 = m.G1
	if a8 == 2 {
		goto J
	}
	v = j
	al = aj
K:
	bf = m.G1
	if bf != 0 {
		goto L
	}
	N = 0
M:
	bg = m.G1
	bh = m.G1
	if bh == 2 {
		goto N
	}
	am = aj
O:
	if base.B2i32(bg == 0)|base.B2i32(am == 0) != 0 {
		goto P
	}
	O = v
Q:
	bq = m.G1
	if bq == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = 1
	bC = m.G1
	if bC == aq {
		l = u
		n = i
		o = j
		p = aq
		goto a
	}
	ar = ap
	goto I
S:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = v
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = N
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	ap = 0
	goto d
J:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 8
	bc = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	be = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	v = bd
	al = be
	goto K
L:
	N = al
	goto M
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	am = bn
	goto O
P:
	m.StepsLeft = b - 1
	bo = Fn3568(m, v)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto S
	}
	O = bo
	goto Q
R:
	if O < 0 {
		P = N
		goto e
	}
	an = O & 16777215
	br = *(*int32)(unsafe.Add(a, _consts[13]))
	if br <= an {
		P = 0
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(an<<4)+uint32(_consts[14])))
	P = bs
e:
	ap = P
	goto d
x:
	x = 0
	bE = m.G1
	if bE == 2 {
		goto T
	}
	z = x
	Q = x
	R = w
	as = x
U:
	bN = m.G1
	if bN == 2 {
		goto V
	}
	at = x
W:
	bU = m.G1
	if bU == 0 {
		goto X
	}
	S = R
	T = as
Y:
	bX = m.G1
	au = 0
	if base.B2i32(bX == au)|base.B2i32(at == au) != 0 {
		goto Z
	}
	av = z
aa:
	b0 = m.G1
	if b0 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ca = m.G1
	if ca == 1 {
		l = u
		n = w
		o = j
		p = 2
		goto a
	}
	U = aw
	goto y
T:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = bJ
	Q = bK
	R = bL
	as = bM
	goto U
ac:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = T
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	aw = 0
	goto f
V:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	at = bT
	goto W
X:
	bV = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	bW = Fn3564(m, R)
	a = m.M
	b = m.StepsLeft
	S = bW
	T = bV
	goto Y
Z:
	m.StepsLeft = b - 1
	bY = Fn7552(m, T, z, Q, S)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ac
	}
	av = bY
	goto aa
ab:
	aw = av
	goto f
A:
	C = ax
	goto B
C:
	m.StepsLeft = b - 1
	ce = Fn1075(m, C, B)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		l = C
		n = B
		o = V
		p = 3
		goto a
	}
	D = ce
	goto D
E:
	E = 0
	ch = m.G1
	if ch == 2 {
		goto ad
	}
	W = D
	ay = E
	az = E
	aA = E
ae:
	cq = m.G1
	if cq == 2 {
		goto af
	}
	aB = E
ag:
	cx = m.G1
	if cx == 0 {
		goto ah
	}
	aa = ay
	ab = az
	ac = aA
ai:
	cL = m.G1
	aE = 0
	if base.B2i32(cL == aE)|base.B2i32(aB == aE) != 0 {
		goto aj
	}
ak:
	cN = m.G1
	if cN == 0 {
		goto al
	}
g:
	cX = m.G1
	if cX == 1 {
		l = D
		n = B
		o = V
		p = 4
		goto a
	}
	goto F
ad:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 16
	cl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	co = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(F)+12))
	W = cm
	ay = cn
	az = cp
	aA = co
	goto ae
am:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aF
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(H))) = W
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ab
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	goto g
af:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aB = cw
	goto ag
ah:
	cy = m.G0
	X = cy - 16
	m.G0 = X
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = k
	cz = *(*int32)(unsafe.Add(a, uint32(k+8)))
	c = cz
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if cA != 0 {
		goto ao
	}
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cD&2147418113 == 1717960705 {
		goto aq
	}
	aC = c + 28
	cG = *(*int32)(unsafe.Add(a, uint32(k)))
	cH = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if uint32(aC) < uint32(cG+cH<<2) {
		c = aC
		goto an
	}
	G = 0
b:
	aa = G
	ab = k
	ac = X
	goto ai
ar:
	Y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cI&2 != 0 {
		G = Y
		goto b
	}
	aD = Y
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aD-4)))
	Z = cJ & -4
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cK&2 == 0 {
		aD = Z
		goto as
	}
	G = Z
	goto b
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if cB != 0 {
		goto ar
	}
	goto ap
aq:
	cE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+4)))
	G = cF
	goto b
aj:
	aF = 0
	m.StepsLeft = b - 1
	Fn8653(m, ab, aa, aF, W)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto am
	}
	goto ak
al:
	m.G0 = ac + 16
	goto g
G:
	m.G0 = g + 16
	m.StepsLeft = b
	return ad
}
func Fn1061(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aA, aB, aC, aD, aE, v, aF, aG, aH, aI, j, h, X, k, aJ int32
	var aK, aL, aM, aN, aO, aP, l, aQ, n, aR, aS, Y, aT, aU, Z, d int32
	var aV, aa, aW, aX, aY, aZ, a0, ab, a1, a2, c, ac, a3, a4, a5, a6 int32
	var a7, a8, a9, i, ba, o, bb, N, p, bc, ad, O, bd, ae, be, bf int32
	var bg, af, bh, f, bi, bj, bk, ag, bl, q, bm, bn, bo, P, bp, bq int32
	var w, br, bs, bt, Q, R, bu, bv, S, bw, bx, by, r, s, t, bz int32
	var bA, bB, bC, bD, bE, ah, bF, bG, bH, ai, aj, bI, x, bJ, y, bK int32
	var ak, z, g, A, bL, bM, e, bN, bO, bP, al, bQ, T, am, bR, bS int32
	var an, B, ao, ap, u, C, D, bT, aq, ar, as, at, bU, bV, bW, bX int32
	var bY, bZ, au, b0, b1, E, U, b2, b3, b4, b5, b6, b7, b8, V, b9 int32
	var av, ca, cb, W, cc, aw, cd, ce, ax, ay, cf, cg, ch, ci, cj, ck int32
	var az, cl, cm, cn, co, cp, F, G, H, I, J, cq, cr, cs, ct, cu int32
	var cv, K, cw, cx, cy int32
	L = 0
	aA = m.G1
	if aA == 2 {
		goto h
	}
	j = l0
	h = l1
	X = L
	k = L
i:
	aJ = m.G1
	if aJ == 2 {
		goto j
	}
	l = L
k:
	aQ = m.G1
	if aQ != 0 {
		goto l
	}
	n = base.B2i32(h&1 == 0)
m:
	aR = m.G1
	if n|aR != 0 {
		goto n
	}
	d = h >> 1
o:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	x = n
q:
	bJ = m.G1
	if bJ != 0 {
		goto r
	}
	y = base.B2i32(d < 0)
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	z = y
	g = x
	A = k
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	e = A
w:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	al = z
y:
	bQ = m.G1
	if bQ == 0 {
		goto z
	}
	ao = al
	ap = d
A:
	u = ao
	C = ap
	D = e
c:
	bT = m.G1
	if bT == 0 {
		goto B
	}
	aq = u
	ar = C
	as = g
	at = D
C:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
E:
	cp = m.G1
	if cp == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = aF
	h = aI
	X = aG
	k = aH
	goto i
b:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = J
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(K))) = F
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	m.StepsLeft = b
	return 0
j:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	l = aP
	goto k
l:
	n = X
	goto m
n:
	aS = m.G1
	Y = 0
	if base.B2i32(aS == Y)|base.B2i32(l == Y) != 0 {
		goto G
	}
	Z = h
H:
	d = Z
	goto o
G:
	m.StepsLeft = b - 1
	aT = Fn5901(m, h)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		F = j
		G = h
		H = n
		I = k
		J = 0
		goto b
	}
	Z = aT
	goto H
p:
	aa = 0
	aW = m.G1
	if aW == 2 {
		goto I
	}
	c = j
	ac = aa
J:
	a3 = m.G1
	if a3 == 2 {
		goto K
	}
	i = aa
L:
	ba = m.G1
	if ba != 0 {
		goto M
	}
	o = base.B2i32(c == 0)
N:
	bb = m.G1
	if bb == 0 {
		goto O
	}
	p = o
P:
	bc = m.G1
	if p != 0 {
		goto Q
	}
	ad = 1
R:
	O = 0
	bd = m.G1
	if base.B2i32(bd == O)|base.B2i32(i == O) != 0 {
		goto S
	}
	ae = O
T:
	if ae != 0 {
		goto U
	}
V:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(i == 1) != 0 {
		goto W
	}
	f = p
X:
	bi = m.G1
	if bi == 0 {
		goto Y
	}
	q = f
d:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto Z
	}
aa:
	bo = m.G1
	if bo == 0 {
		goto ab
	}
	P = q
ac:
	bp = m.G1
	if bp == 0 {
		goto ad
	}
	w = c
ae:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 3) != 0 {
		goto af
	}
ag:
	bt = m.G1
	if bt == 0 {
		goto ah
	}
	Q = w
	R = P
e:
	bu = m.G1
	if bu == 0 {
		goto ai
	}
	S = Q
aj:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 4) != 0 {
		goto ak
	}
al:
	by = m.G1
	if by == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = 1
	bI = m.G1
	if bI == aj {
		F = j
		G = d
		H = n
		I = k
		J = aj
		goto b
	}
	x = ai
	goto q
I:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c = a1
	ac = a2
	goto J
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = t
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = r
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = s
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	ai = 0
	goto f
K:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	i = a9
	goto L
M:
	o = ac
	goto N
O:
	if o != 0 {
		q = o
		goto d
	}
	if c&3 != 0 {
		q = o
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N&2048 != 0 {
		q = N
		goto d
	}
	p = base.B2i32(N&16415 != 16389)
	goto P
Q:
	ad = bc
	goto R
S:
	ae = ad
	goto T
U:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		r = c
		s = p
		t = 0
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	bg = Fn4021(m, c, 17317276)
	a = m.M
	b = m.StepsLeft
	af = 1
	bh = m.G1
	if bh == af {
		r = c
		s = p
		t = af
		goto a
	}
	f = bg
	goto X
Y:
	if f == 0 {
		P = f
		goto ac
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bj&2 == 0 {
		Q = c
		R = f
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+16)))
	bl = base.B2i32(ag&2 == 0)
	if ag&2 == 0 {
		Q = bl
		R = f
		goto e
	}
	ai = f
	goto f
Z:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		r = c
		s = q
		t = 2
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bq = *(*int32)(unsafe.Add(a, _consts[15]))
	w = bq
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3993(m, w, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		r = w
		s = P
		t = 3
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bv = *(*int32)(unsafe.Add(a, _consts[15]))
	S = bv
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16859205, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		r = S
		s = R
		t = 4
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	y = j
	goto s
t:
	if y != 0 {
		aq = y
		ar = d
		as = x
		at = k
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	z = 0
	g = ak
	A = base.B2i32(ak == 2)
	goto u
v:
	if A != 0 {
		u = z
		C = d
		D = A
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = bM
	goto w
x:
	m.StepsLeft = b - 1
	bO = Fn7528(m, g, d)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		F = z
		G = d
		H = g
		I = e
		J = 2
		goto b
	}
	al = bO
	goto y
z:
	T = 1
	if d <= e {
		u = T
		C = d
		D = e
		goto c
	}
	am = g + 16
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bR&32 != 0 {
		goto an
	}
	an = am
ao:
	B = d - e
	if B == 0 {
		u = T
		C = B
		D = e
		goto c
	}
	base.MemoryFill(m, an+e, int32(0), B)
	ao = T
	ap = B
	goto A
an:
	bS = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bS
	goto ao
B:
	m.StepsLeft = b
	return u
D:
	bV = m.G1
	if bV == 2 {
		goto ap
	}
	E = 28
	U = 16856297
aq:
	b2 = m.G1
	if b2 == 2 {
		goto ar
	}
	V = 0
as:
	b9 = m.G1
	av = 0
	if base.B2i32(b9 == av)|base.B2i32(V == av) != 0 {
		goto at
	}
	W = E
au:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(V == 1) != 0 {
		goto av
	}
aw:
	ce = m.G1
	if ce == 0 {
		goto ax
	}
ay:
	co = m.G1
	if co == 1 {
		F = aq
		G = ar
		H = as
		I = at
		J = 3
		goto b
	}
	goto E
ap:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(au)))
	b1 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	E = b0
	U = b1
	goto aq
g:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ay
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = U
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 8
	goto ay
ar:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	V = b8
	goto as
at:
	m.StepsLeft = b - 1
	ca = Fn4092(m, E, U)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		ax = E
		ay = 0
		goto g
	}
	W = ca
	goto au
av:
	m.StepsLeft = b - 1
	Fn4122(m, W)
	a = m.M
	b = m.StepsLeft
	aw = 1
	cd = m.G1
	if cd == aw {
		ax = W
		ay = aw
		goto g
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
func Fn1250(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, f, g, b, h int32
	d = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		e = l0 + d
		f = 0
		*(*uint16)(unsafe.Add(a, uint32(e+152))) = uint16(f)
		*(*uint16)(unsafe.Add(a, uint32(e+148))) = uint16(f)
		g = d + 8
		if g != 1144 {
			d = g
			continue
		}
		break
		break
	}
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2744)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2740)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2736)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2732)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2728)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2724)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2720)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2716)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2712)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2708)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2704)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2700)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2696)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2692)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2688)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2684)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2556)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2552)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2548)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2544)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2540)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2536)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2532)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2528)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2524)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2520)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2516)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2512)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2508)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2504)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2500)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2496)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2492)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2488)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2484)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2480)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2476)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2472)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2468)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2464)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2460)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2456)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2452)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2448)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2444)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2440)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[16]))) = 0
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = b
	m.StepsLeft = c
	return
}
func Fn1310(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, bQ, bR, bS, bT, bU, X, bV, bW, bX, bY, Y, Z, p, ar, bZ int32
	var b0, b1, b2, b3, b4, b5, q, b6, aL, aa, b7, b8, b9, ca, cb, as int32
	var cc, cd, ce, h, z, aM, cf, cg, ch, ci, cj, ck, cl, A, cm, r int32
	var cn, co, aN, aO, aP, s, t, cp, at, aQ, cq, aR, cr, cs, ct, aS int32
	var cu, B, aT, C, D, cv, aU, cw, cx, aV, au, av, cy, cz, ab, cA int32
	var cB, cC, aW, aX, aY, cD, cE, aw, cF, cG, cH, ac, ad, ae, af, cI int32
	var cJ, cK, cL, cM, cN, ax, cO, cP, cQ, aZ, cR, o, cS, cT, E, cU int32
	var a0, cV, cW, cX, cY, cZ, c0, c1, c2, ag, c3, c4, c5, c6, c7, c8 int32
	var c9, da, a1, db, dc, a2, dd, de, df, dg, dh, di, a3, dj, dk, dl int32
	var dm, dn, a4, a5, do, ah, dp, a6, dq, dr, ds, dt, du, a7, dv, dw int32
	var F, a8, dx, dy, dz, dA, dB, dC, dD, a9, dE, dF, ay, dG, ba, dH int32
	var dI, bb, dJ, dK, dL, dM, dN, dO, dP, bc, dQ, dR, dS, bd, dT, c int32
	var dU, dV, az, dW, u, be, j, dX, G, bf, bg, H, dY, I, bh, bi int32
	var J, dZ, bj, K, bk, bl, L, d0, bm, d, e, k, d1, ai, aA, d2 int32
	var bn, bo, bp, bq, aB, aC, aj, v, w, ak, br, d3, bs, bt, aD, i int32
	var bu, l, d4, bv, N, bw, bx, O, d5, by, P, bz, bA, Q, d6, aE int32
	var R, bB, bC, S, d7, bD, bE, f, g, n, d8, al, aF, d9, bF, bG int32
	var bH, bI, aG, aH, am, x, y, an, bJ, ea, bK, bL, aI, bM, bN, ao int32
	var eb, ec, ed, aJ, ee, bO, bP, ef, eg, aK, eh, ei, ej, T, U, V int32
	var W, ek, el, em, en, eo, ep, ap, eq, er, es int32
	_ = ec
	aq = 0
	bQ = m.G1
	if bQ == 2 {
		goto r
	}
	Y = l0
	Z = l1
	p = aq
	ar = aq
s:
	bZ = m.G1
	if bZ == 2 {
		goto t
	}
	q = aq
u:
	b6 = m.G1
	aL = 0
	if base.B2i32(b6 == aL)|base.B2i32(q == aL) != 0 {
		goto v
	}
	o = ar
w:
	cS = m.G1
	if cS == 0 {
		goto x
	}
	E = Y
y:
	cU = m.G1
	if E != 0 {
		goto z
	}
	a0 = 1
A:
	if a0 != 0 {
		goto B
	}
	bO = E
	bP = p
C:
	ef = m.G1
	if ef == 0 {
		goto D
	}
	aK = bO
E:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(q == 4) != 0 {
		goto F
	}
G:
	ej = m.G1
	if ej == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 16
	bU = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(X)))
	bW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = bV
	Z = bY
	p = bW
	ar = bX
	goto s
c:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = W
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = T
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = V
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 16
	m.StepsLeft = b
	return 0
t:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	q = b5
	goto u
v:
	aa = 0
	b7 = m.G1
	if b7 == 2 {
		goto I
	}
	h = Y
	z = aa
	aM = aa
J:
	cf = m.G1
	if cf == 2 {
		goto K
	}
	A = aa
L:
	cm = m.G1
	if cm != 0 {
		goto M
	}
	r = base.B2i32(h == 0)
N:
	cn = m.G1
	if cn == 0 {
		goto O
	}
	aP = aa
	s = z
	t = r
P:
	cp = m.G1
	if cp == 0 {
		goto Q
	}
R:
	cq = m.G1
	aR = 0
	if base.B2i32(cq == aR)|base.B2i32(A == aR) != 0 {
		goto S
	}
T:
	cs = m.G1
	if cs == 0 {
		goto U
	}
V:
	ct = m.G1
	if ct == 0 {
		goto W
	}
	C = s
	D = t
g:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(A == 1) != 0 {
		goto X
	}
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
	aV = h
	au = C
	av = D
aa:
	cy = m.G1
	if cy == 0 {
		goto ab
	}
	ab = aV
ac:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(A == 2) != 0 {
		goto ad
	}
ae:
	cC = m.G1
	if cC == 0 {
		goto af
	}
	aW = ab
	aX = au
	aY = av
ag:
	cD = m.G1
	if cD == 0 {
		goto ah
	}
	aw = aW
ai:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(A == 3) != 0 {
		goto aj
	}
ak:
	cH = m.G1
	if cH == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cR = m.G1
	if cR == 1 {
		T = Y
		U = p
		V = ar
		W = 0
		goto c
	}
	o = aZ
	goto w
I:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(as)))
	cd = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(as)+8))
	h = cc
	z = ce
	aM = cd
	goto J
f:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = af
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ac
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = ad
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	aZ = 0
	goto h
K:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	A = cl
	goto L
M:
	r = aM
	goto N
O:
	if r != 0 {
		C = z
		D = r
		goto g
	}
	if h&3 != 0 {
		C = z
		D = r
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if co&31 != 12 {
		C = z
		D = r
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = aN & -2
	aP = aO
	s = aN
	t = aO
	goto P
Q:
	at = aP
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 17924592 {
		goto V
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(at)+52))
	if aQ != 0 {
		at = aQ
		goto am
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn4019(m, t, 17924592)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		ac = h
		ad = s
		ae = t
		af = 0
		goto f
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aS = h + 20
	if s&1 == 0 {
		goto an
	}
	B = aS
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if aT&1 == 0 {
		aV = B
		au = s
		av = t
		goto aa
	}
	if aT&64 != 0 {
		aW = B
		aX = s
		aY = t
		goto ag
	}
	aZ = B
	goto h
an:
	cu = *(*int32)(unsafe.Add(a, uint32(aS)))
	B = cu
	goto ao
X:
	m.StepsLeft = b - 1
	Fn4020(m, h, 16879315)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cw = m.G1
	if cw == aU {
		ac = h
		ad = C
		ae = D
		af = aU
		goto f
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cz = *(*int32)(unsafe.Add(a, _consts[19]))
	ab = cz
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16848438, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ac = ab
		ad = au
		ae = av
		af = 2
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cE = *(*int32)(unsafe.Add(a, _consts[20]))
	aw = cE
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3993(m, aw, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		ac = aw
		ad = aX
		ae = aY
		af = 3
		goto f
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	E = cT & 1
	goto y
z:
	a0 = cU
	goto A
B:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(q == 1) != 0 {
		goto ap
	}
	ah = E
aq:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(q == 2) != 0 {
		goto ar
	}
	c = ah
as:
	dU = m.G1
	if dU == 0 {
		goto at
	}
	az = p
au:
	dW = m.G1
	if dW == 0 {
		goto av
	}
	ao = az
aw:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(q == 3) != 0 {
		goto ax
	}
ay:
	aJ = ao
i:
	ee = m.G1
	if ee == 0 {
		goto az
	}
	bO = c
	bP = aJ
	goto C
ap:
	cW = m.G1
	if cW == 2 {
		goto aA
	}
	ag = Z
aB:
	c3 = m.G1
	c4 = m.G1
	if c4 == 2 {
		goto aC
	}
	a1 = 0
aD:
	if base.B2i32(c3 == 0)|base.B2i32(a1 == 0) != 0 {
		goto aE
	}
	a2 = ag
aF:
	dd = m.G1
	if dd == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a5 = 1
	do = m.G1
	if do == a5 {
		T = E
		U = p
		V = o
		W = a5
		goto c
	}
	ah = a4
	goto aq
aA:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ag = c2
	goto aB
aH:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + a3
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = ag
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + a3
	a4 = 0
	goto j
aC:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a1 = da
	goto aD
aE:
	m.StepsLeft = b - 1
	db = Fn6094(m, ag, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto aH
	}
	a2 = db
	goto aF
aG:
	a4 = a2
	goto j
ar:
	a6 = 0
	dq = m.G1
	if dq == 2 {
		goto aI
	}
	F = ah
	a8 = a6
aJ:
	dx = m.G1
	if dx == 2 {
		goto aK
	}
	a9 = a6
aL:
	dE = m.G1
	if dE == 0 {
		goto aM
	}
	ay = a8
aN:
	dG = m.G1
	ba = 0
	if base.B2i32(dG == ba)|base.B2i32(a9 == ba) != 0 {
		goto aO
	}
	bb = F
aP:
	dJ = m.G1
	if dJ == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dT = m.G1
	if dT == 1 {
		T = ah
		U = p
		V = o
		W = 2
		goto c
	}
	c = bd
	goto as
aI:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(a7)))
	dw = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	F = dv
	a8 = dw
	goto aJ
aR:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = F
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ay
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	bd = 0
	goto k
aK:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	a9 = dD
	goto aL
aM:
	m.StepsLeft = b - 1
	dF = Fn6057(m, F)
	a = m.M
	b = m.StepsLeft
	ay = dF
	goto aN
aO:
	m.StepsLeft = b - 1
	dH = Fn7557(m, ay, F)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aR
	}
	bb = dH
	goto aP
aQ:
	bd = bb
	goto k
at:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	az = dV & 32
	goto au
av:
	if az == 0 {
		goto aS
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i&3 == bu {
		goto l
	}
	if l == 0 {
		goto l
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d4 == 0 {
		goto aT
	}
	bv = 1
	N = l - bv
	bw = 0
	bx = base.B2i32(N != bw)
	O = i + bv
	if O&3 == bw {
		f = O
		g = N
		n = bx
		goto a
	}
	if N == 0 {
		f = O
		g = N
		n = bx
		goto a
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if d5 == 0 {
		x = O
		y = N
		goto d
	}
	by = 2
	P = l - by
	bz = 0
	bA = base.B2i32(P != bz)
	Q = i + by
	if Q&3 == bz {
		f = Q
		g = P
		n = bA
		goto a
	}
	if P == 0 {
		f = Q
		g = P
		n = bA
		goto a
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if d6 == 0 {
		x = Q
		y = P
		goto d
	}
	aE = 3
	R = l - aE
	bB = 0
	bC = base.B2i32(R != bB)
	S = i + aE
	if S&aE == bB {
		f = S
		g = R
		n = bC
		goto a
	}
	if R == 0 {
		f = S
		g = R
		n = bC
		goto a
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if d7 == 0 {
		x = S
		y = R
		goto d
	}
	bD = 4
	bE = l - bD
	f = i + bD
	g = bE
	n = base.B2i32(bE != 0)
a:
	if n == 0 {
		goto m
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if d8 == 0 {
		aH = f
		am = g
		goto n
	}
	if uint32(g) < 4 {
		aH = f
		am = g
		goto n
	}
	al = f
	aF = g
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(al)))
	bF = d9 ^ 0
	bG = -2139062144
	if (16843008-bF|bF)&bG != bG {
		x = al
		y = aF
		goto d
	}
	bH = 4
	bI = al + bH
	aG = aF - bH
	if 3 < uint32(aG) {
		al = bI
		aF = aG
		goto aU
	}
	aH = bI
	am = aG
n:
	if am == 0 {
		goto m
	}
	x = aH
	y = am
d:
	an = x
	bJ = y
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if 0 == ea {
		goto aW
	}
	bK = 1
	bL = bJ - bK
	if bL != 0 {
		an = an + bK
		bJ = bL
		goto aV
	}
m:
	aI = 0
aX:
	if aI == 0 {
		aJ = i
		goto i
	}
	bM = aI
	bN = i
aY:
	ao = bM - bN
	goto aw
aS:
	u = c + 16
	be = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u&3 == be {
		goto o
	}
	if j == 0 {
		goto o
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dX == 0 {
		goto aZ
	}
	G = j - 1
	bf = 0
	bg = base.B2i32(G != bf)
	H = c + 17
	if H&3 == bf {
		d = H
		e = G
		k = bg
		goto b
	}
	if G == 0 {
		d = H
		e = G
		k = bg
		goto b
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dY == 0 {
		v = H
		w = G
		goto e
	}
	I = j - 2
	bh = 0
	bi = base.B2i32(I != bh)
	J = c + 18
	if J&3 == bh {
		d = J
		e = I
		k = bi
		goto b
	}
	if I == 0 {
		d = J
		e = I
		k = bi
		goto b
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dZ == 0 {
		v = J
		w = I
		goto e
	}
	bj = 3
	K = j - bj
	bk = 0
	bl = base.B2i32(K != bk)
	L = c + 19
	if L&bj == bk {
		d = L
		e = K
		k = bl
		goto b
	}
	if K == 0 {
		d = L
		e = K
		k = bl
		goto b
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if d0 == 0 {
		v = L
		w = K
		goto e
	}
	bm = j - 4
	d = c + 20
	e = bm
	k = base.B2i32(bm != 0)
b:
	if k == 0 {
		goto p
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if d1 == 0 {
		aC = d
		aj = e
		goto q
	}
	if uint32(e) < 4 {
		aC = d
		aj = e
		goto q
	}
	ai = d
	aA = e
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	bn = d2 ^ 0
	bo = -2139062144
	if (16843008-bn|bn)&bo != bo {
		v = ai
		w = aA
		goto e
	}
	bp = 4
	bq = ai + bp
	aB = aA - bp
	if 3 < uint32(aB) {
		ai = bq
		aA = aB
		goto a0
	}
	aC = bq
	aj = aB
q:
	if aj == 0 {
		goto p
	}
	v = aC
	w = aj
e:
	ak = v
	br = w
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if 0 == d3 {
		goto a2
	}
	bs = 1
	bt = br - bs
	if bt != 0 {
		ak = ak + bs
		br = bt
		goto a1
	}
p:
	aD = 0
a3:
	if aD != 0 {
		bM = aD
		bN = u
		goto aY
	}
	aJ = u
	goto i
o:
	d = u
	e = j
	k = base.B2i32(j != be)
	goto b
aZ:
	v = u
	w = j
	goto e
a2:
	aD = ak
	goto a3
l:
	f = i
	g = l
	n = base.B2i32(l != bu)
	goto a
aT:
	x = i
	y = l
	goto d
aW:
	aI = an
	goto aX
ax:
	m.StepsLeft = b - 1
	ec = Fn7528(m, c, ao)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		T = c
		U = ao
		V = o
		W = 3
		goto c
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(o)+104)) = c
	m.StepsLeft = b
	return Z
D:
	eg = *(*int32)(unsafe.Add(a, _consts[19]))
	aK = eg
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, aK, 16846057, 0)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		T = aK
		U = bP
		V = o
		W = 4
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1311(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, bQ, bR, bS, bT, bU, X, bV, bW, bX, bY, Y, Z, p, ar, bZ int32
	var b0, b1, b2, b3, b4, b5, q, b6, aL, aa, b7, b8, b9, ca, cb, as int32
	var cc, cd, ce, h, z, aM, cf, cg, ch, ci, cj, ck, cl, A, cm, r int32
	var cn, co, aN, aO, aP, s, t, cp, at, aQ, cq, aR, cr, cs, ct, aS int32
	var cu, B, aT, C, D, cv, aU, cw, cx, aV, au, av, cy, cz, ab, cA int32
	var cB, cC, aW, aX, aY, cD, cE, aw, cF, cG, cH, ac, ad, ae, af, cI int32
	var cJ, cK, cL, cM, cN, ax, cO, cP, cQ, aZ, cR, o, cS, cT, E, cU int32
	var a0, cV, cW, cX, cY, cZ, c0, c1, c2, ag, c3, c4, c5, c6, c7, c8 int32
	var c9, da, a1, db, dc, a2, dd, de, df, dg, dh, di, a3, dj, dk, dl int32
	var dm, dn, a4, a5, do, ah, dp, a6, dq, dr, ds, dt, du, a7, dv, dw int32
	var F, a8, dx, dy, dz, dA, dB, dC, dD, a9, dE, dF, ay, dG, ba, dH int32
	var dI, bb, dJ, dK, dL, dM, dN, dO, dP, bc, dQ, dR, dS, bd, dT, c int32
	var dU, dV, az, dW, u, be, j, dX, G, bf, bg, H, dY, I, bh, bi int32
	var J, dZ, bj, K, bk, bl, L, d0, bm, d, e, k, d1, ai, aA, d2 int32
	var bn, bo, bp, bq, aB, aC, aj, v, w, ak, br, d3, bs, bt, aD, i int32
	var bu, l, d4, bv, N, bw, bx, O, d5, by, P, bz, bA, Q, d6, aE int32
	var R, bB, bC, S, d7, bD, bE, f, g, n, d8, al, aF, d9, bF, bG int32
	var bH, bI, aG, aH, am, x, y, an, bJ, ea, bK, bL, aI, bM, bN, ao int32
	var eb, ec, ed, aJ, ee, bO, bP, ef, eg, aK, eh, ei, ej, T, U, V int32
	var W, ek, el, em, en, eo, ep, ap, eq, er, es int32
	_ = ec
	aq = 0
	bQ = m.G1
	if bQ == 2 {
		goto r
	}
	Y = l0
	Z = l1
	p = aq
	ar = aq
s:
	bZ = m.G1
	if bZ == 2 {
		goto t
	}
	q = aq
u:
	b6 = m.G1
	aL = 0
	if base.B2i32(b6 == aL)|base.B2i32(q == aL) != 0 {
		goto v
	}
	o = ar
w:
	cS = m.G1
	if cS == 0 {
		goto x
	}
	E = Y
y:
	cU = m.G1
	if E != 0 {
		goto z
	}
	a0 = 1
A:
	if a0 != 0 {
		goto B
	}
	bO = E
	bP = p
C:
	ef = m.G1
	if ef == 0 {
		goto D
	}
	aK = bO
E:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(q == 4) != 0 {
		goto F
	}
G:
	ej = m.G1
	if ej == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 16
	bU = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(X)))
	bW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = bV
	Z = bY
	p = bW
	ar = bX
	goto s
c:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = W
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = T
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = V
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 16
	m.StepsLeft = b
	return 0
t:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	q = b5
	goto u
v:
	aa = 0
	b7 = m.G1
	if b7 == 2 {
		goto I
	}
	h = Y
	z = aa
	aM = aa
J:
	cf = m.G1
	if cf == 2 {
		goto K
	}
	A = aa
L:
	cm = m.G1
	if cm != 0 {
		goto M
	}
	r = base.B2i32(h == 0)
N:
	cn = m.G1
	if cn == 0 {
		goto O
	}
	aP = aa
	s = z
	t = r
P:
	cp = m.G1
	if cp == 0 {
		goto Q
	}
R:
	cq = m.G1
	aR = 0
	if base.B2i32(cq == aR)|base.B2i32(A == aR) != 0 {
		goto S
	}
T:
	cs = m.G1
	if cs == 0 {
		goto U
	}
V:
	ct = m.G1
	if ct == 0 {
		goto W
	}
	C = s
	D = t
g:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(A == 1) != 0 {
		goto X
	}
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
	aV = h
	au = C
	av = D
aa:
	cy = m.G1
	if cy == 0 {
		goto ab
	}
	ab = aV
ac:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(A == 2) != 0 {
		goto ad
	}
ae:
	cC = m.G1
	if cC == 0 {
		goto af
	}
	aW = ab
	aX = au
	aY = av
ag:
	cD = m.G1
	if cD == 0 {
		goto ah
	}
	aw = aW
ai:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(A == 3) != 0 {
		goto aj
	}
ak:
	cH = m.G1
	if cH == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cR = m.G1
	if cR == 1 {
		T = Y
		U = p
		V = ar
		W = 0
		goto c
	}
	o = aZ
	goto w
I:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(as)))
	cd = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(as)+8))
	h = cc
	z = ce
	aM = cd
	goto J
f:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = af
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ac
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = ad
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	aZ = 0
	goto h
K:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	A = cl
	goto L
M:
	r = aM
	goto N
O:
	if r != 0 {
		C = z
		D = r
		goto g
	}
	if h&3 != 0 {
		C = z
		D = r
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if co&31 != 12 {
		C = z
		D = r
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = aN & -2
	aP = aO
	s = aN
	t = aO
	goto P
Q:
	at = aP
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 17924592 {
		goto V
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(at)+52))
	if aQ != 0 {
		at = aQ
		goto am
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn4019(m, t, 17924592)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		ac = h
		ad = s
		ae = t
		af = 0
		goto f
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aS = h + 20
	if s&1 == 0 {
		goto an
	}
	B = aS
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if aT&1 == 0 {
		aV = B
		au = s
		av = t
		goto aa
	}
	if aT&64 != 0 {
		aW = B
		aX = s
		aY = t
		goto ag
	}
	aZ = B
	goto h
an:
	cu = *(*int32)(unsafe.Add(a, uint32(aS)))
	B = cu
	goto ao
X:
	m.StepsLeft = b - 1
	Fn4020(m, h, 16879315)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cw = m.G1
	if cw == aU {
		ac = h
		ad = C
		ae = D
		af = aU
		goto f
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cz = *(*int32)(unsafe.Add(a, _consts[19]))
	ab = cz
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16848438, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ac = ab
		ad = au
		ae = av
		af = 2
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cE = *(*int32)(unsafe.Add(a, _consts[20]))
	aw = cE
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3993(m, aw, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		ac = aw
		ad = aX
		ae = aY
		af = 3
		goto f
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	E = cT & 1
	goto y
z:
	a0 = cU
	goto A
B:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(q == 1) != 0 {
		goto ap
	}
	ah = E
aq:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(q == 2) != 0 {
		goto ar
	}
	c = ah
as:
	dU = m.G1
	if dU == 0 {
		goto at
	}
	az = p
au:
	dW = m.G1
	if dW == 0 {
		goto av
	}
	ao = az
aw:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(q == 3) != 0 {
		goto ax
	}
ay:
	aJ = ao
i:
	ee = m.G1
	if ee == 0 {
		goto az
	}
	bO = c
	bP = aJ
	goto C
ap:
	cW = m.G1
	if cW == 2 {
		goto aA
	}
	ag = Z
aB:
	c3 = m.G1
	c4 = m.G1
	if c4 == 2 {
		goto aC
	}
	a1 = 0
aD:
	if base.B2i32(c3 == 0)|base.B2i32(a1 == 0) != 0 {
		goto aE
	}
	a2 = ag
aF:
	dd = m.G1
	if dd == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a5 = 1
	do = m.G1
	if do == a5 {
		T = E
		U = p
		V = o
		W = a5
		goto c
	}
	ah = a4
	goto aq
aA:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ag = c2
	goto aB
aH:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + a3
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = ag
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + a3
	a4 = 0
	goto j
aC:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a1 = da
	goto aD
aE:
	m.StepsLeft = b - 1
	db = Fn6094(m, ag, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto aH
	}
	a2 = db
	goto aF
aG:
	a4 = a2
	goto j
ar:
	a6 = 0
	dq = m.G1
	if dq == 2 {
		goto aI
	}
	F = ah
	a8 = a6
aJ:
	dx = m.G1
	if dx == 2 {
		goto aK
	}
	a9 = a6
aL:
	dE = m.G1
	if dE == 0 {
		goto aM
	}
	ay = a8
aN:
	dG = m.G1
	ba = 0
	if base.B2i32(dG == ba)|base.B2i32(a9 == ba) != 0 {
		goto aO
	}
	bb = F
aP:
	dJ = m.G1
	if dJ == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dT = m.G1
	if dT == 1 {
		T = ah
		U = p
		V = o
		W = 2
		goto c
	}
	c = bd
	goto as
aI:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(a7)))
	dw = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	F = dv
	a8 = dw
	goto aJ
aR:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = F
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ay
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	bd = 0
	goto k
aK:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	a9 = dD
	goto aL
aM:
	m.StepsLeft = b - 1
	dF = Fn6057(m, F)
	a = m.M
	b = m.StepsLeft
	ay = dF
	goto aN
aO:
	m.StepsLeft = b - 1
	dH = Fn7557(m, ay, F)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aR
	}
	bb = dH
	goto aP
aQ:
	bd = bb
	goto k
at:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	az = dV & 32
	goto au
av:
	if az == 0 {
		goto aS
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i&3 == bu {
		goto l
	}
	if l == 0 {
		goto l
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d4 == 0 {
		goto aT
	}
	bv = 1
	N = l - bv
	bw = 0
	bx = base.B2i32(N != bw)
	O = i + bv
	if O&3 == bw {
		f = O
		g = N
		n = bx
		goto a
	}
	if N == 0 {
		f = O
		g = N
		n = bx
		goto a
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if d5 == 0 {
		x = O
		y = N
		goto d
	}
	by = 2
	P = l - by
	bz = 0
	bA = base.B2i32(P != bz)
	Q = i + by
	if Q&3 == bz {
		f = Q
		g = P
		n = bA
		goto a
	}
	if P == 0 {
		f = Q
		g = P
		n = bA
		goto a
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if d6 == 0 {
		x = Q
		y = P
		goto d
	}
	aE = 3
	R = l - aE
	bB = 0
	bC = base.B2i32(R != bB)
	S = i + aE
	if S&aE == bB {
		f = S
		g = R
		n = bC
		goto a
	}
	if R == 0 {
		f = S
		g = R
		n = bC
		goto a
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if d7 == 0 {
		x = S
		y = R
		goto d
	}
	bD = 4
	bE = l - bD
	f = i + bD
	g = bE
	n = base.B2i32(bE != 0)
a:
	if n == 0 {
		goto m
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if d8 == 0 {
		aH = f
		am = g
		goto n
	}
	if uint32(g) < 4 {
		aH = f
		am = g
		goto n
	}
	al = f
	aF = g
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(al)))
	bF = d9 ^ 0
	bG = -2139062144
	if (16843008-bF|bF)&bG != bG {
		x = al
		y = aF
		goto d
	}
	bH = 4
	bI = al + bH
	aG = aF - bH
	if 3 < uint32(aG) {
		al = bI
		aF = aG
		goto aU
	}
	aH = bI
	am = aG
n:
	if am == 0 {
		goto m
	}
	x = aH
	y = am
d:
	an = x
	bJ = y
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if 0 == ea {
		goto aW
	}
	bK = 1
	bL = bJ - bK
	if bL != 0 {
		an = an + bK
		bJ = bL
		goto aV
	}
m:
	aI = 0
aX:
	if aI == 0 {
		aJ = i
		goto i
	}
	bM = aI
	bN = i
aY:
	ao = bM - bN
	goto aw
aS:
	u = c + 16
	be = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u&3 == be {
		goto o
	}
	if j == 0 {
		goto o
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dX == 0 {
		goto aZ
	}
	G = j - 1
	bf = 0
	bg = base.B2i32(G != bf)
	H = c + 17
	if H&3 == bf {
		d = H
		e = G
		k = bg
		goto b
	}
	if G == 0 {
		d = H
		e = G
		k = bg
		goto b
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dY == 0 {
		v = H
		w = G
		goto e
	}
	I = j - 2
	bh = 0
	bi = base.B2i32(I != bh)
	J = c + 18
	if J&3 == bh {
		d = J
		e = I
		k = bi
		goto b
	}
	if I == 0 {
		d = J
		e = I
		k = bi
		goto b
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dZ == 0 {
		v = J
		w = I
		goto e
	}
	bj = 3
	K = j - bj
	bk = 0
	bl = base.B2i32(K != bk)
	L = c + 19
	if L&bj == bk {
		d = L
		e = K
		k = bl
		goto b
	}
	if K == 0 {
		d = L
		e = K
		k = bl
		goto b
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if d0 == 0 {
		v = L
		w = K
		goto e
	}
	bm = j - 4
	d = c + 20
	e = bm
	k = base.B2i32(bm != 0)
b:
	if k == 0 {
		goto p
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if d1 == 0 {
		aC = d
		aj = e
		goto q
	}
	if uint32(e) < 4 {
		aC = d
		aj = e
		goto q
	}
	ai = d
	aA = e
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	bn = d2 ^ 0
	bo = -2139062144
	if (16843008-bn|bn)&bo != bo {
		v = ai
		w = aA
		goto e
	}
	bp = 4
	bq = ai + bp
	aB = aA - bp
	if 3 < uint32(aB) {
		ai = bq
		aA = aB
		goto a0
	}
	aC = bq
	aj = aB
q:
	if aj == 0 {
		goto p
	}
	v = aC
	w = aj
e:
	ak = v
	br = w
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if 0 == d3 {
		goto a2
	}
	bs = 1
	bt = br - bs
	if bt != 0 {
		ak = ak + bs
		br = bt
		goto a1
	}
p:
	aD = 0
a3:
	if aD != 0 {
		bM = aD
		bN = u
		goto aY
	}
	aJ = u
	goto i
o:
	d = u
	e = j
	k = base.B2i32(j != be)
	goto b
aZ:
	v = u
	w = j
	goto e
a2:
	aD = ak
	goto a3
l:
	f = i
	g = l
	n = base.B2i32(l != bu)
	goto a
aT:
	x = i
	y = l
	goto d
aW:
	aI = an
	goto aX
ax:
	m.StepsLeft = b - 1
	ec = Fn7528(m, c, ao)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		T = c
		U = ao
		V = o
		W = 3
		goto c
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(o)+108)) = c
	m.StepsLeft = b
	return Z
D:
	eg = *(*int32)(unsafe.Add(a, _consts[19]))
	aK = eg
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, aK, 16846057, 0)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		T = aK
		U = bP
		V = o
		W = 4
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1373(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ab, ac, ad, ae, af, g, ag, ah, ai, aj, c, J, K, L, ak int32
	var al, am, an, ao, ap, aq, d, ar, as, N, O, u, v, e, at, w int32
	var P, au, x, y, av, Q, aw, ax, z, ay, az, aA, h, i, aB, A int32
	var aC, aD, R, aE, aF, aG, aH, j, k, aI, B, aJ, aK, aL, aM, aN int32
	var l, aO, aP, aQ, aR, C, n, S, T, aS, aT, aU, aV, aW, aX, aY int32
	var U, aZ, a0, D, V, E, F, a1, W, X, a2, a3, Y, a4, a5, a6 int32
	var a7, a8, a9, ba, o, bb, bc, bd, Z, be, G, bf, bg, bh, H, I int32
	var bi, aa, bj, bk, bl, p, q, r, s, bm, bn, bo, bp, bq, br, t int32
	var bs, bt, bu int32
	_ = bj
	f = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	c = l0
	J = f
	K = f
	L = f
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	d = f
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	u = J
	v = K
	e = L
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	x = u
	y = v
k:
	av = m.G1
	Q = 0
	if base.B2i32(av == Q)|base.B2i32(d == Q) != 0 {
		goto l
	}
	z = x
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
	h = z
	i = y
o:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	R = h
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	j = R
	k = i
s:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
	G = j
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	H = c
	I = G
w:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
a:
	bl = m.G1
	if bl == 0 {
		goto y
	}
z:
	m.StepsLeft = b
	return
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ag
	J = aj
	K = ah
	L = ai
	goto e
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = s
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = e
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	m.StepsLeft = b
	return
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	d = aq
	goto g
h:
	as = m.G0
	N = as - 16
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = O
	v = base.B2i32(O == 2)
	e = N
	goto i
j:
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(u)+12))
	au = base.B2i32(P <= w)
	if P <= w {
		goto a
	}
	x = au
	y = w
	goto k
l:
	m.StepsLeft = b - 1
	aw = Fn1353(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		p = c
		q = x
		r = y
		s = 0
		goto b
	}
	z = aw
	goto m
n:
	az = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	aA = *(*int32)(unsafe.Add(a, _consts[21]))
	h = aA
	i = az
	goto o
p:
	A = 1
	m.StepsLeft = b - 1
	aC = Fn8625(m, i, h, A, e)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == A {
		p = c
		q = h
		r = i
		s = A
		goto b
	}
	R = aC
	goto q
r:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aF&128 == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[22]))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	j = aH
	k = aG
	goto s
t:
	B = 0
	aJ = m.G1
	if aJ == 2 {
		goto A
	}
	C = j
	n = k
	S = B
	T = B
B:
	aS = m.G1
	if aS == 2 {
		goto C
	}
	U = B
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
	E = S
	F = T
F:
	a1 = m.G1
	W = 0
	if base.B2i32(a1 == W)|base.B2i32(U == W) != 0 {
		goto G
	}
	Y = n
H:
	a4 = m.G1
	if a4 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	be = m.G1
	if be == 1 {
		p = c
		q = j
		r = k
		s = 2
		goto b
	}
	G = Z
	goto u
A:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	C = aO
	n = aP
	S = aR
	T = aQ
	goto B
J:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = X
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = E
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	Z = 0
	goto c
C:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	U = aY
	goto D
E:
	a0 = m.G0
	D = a0 - 16
	m.G0 = D
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = V
	E = V
	F = D
	goto F
G:
	X = 0
	m.StepsLeft = b - 1
	a2 = Fn8635(m, E, C, n, X)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto J
	}
	Y = a2
	goto H
I:
	m.G0 = F + 16
	Z = Y
	goto c
v:
	if G == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[22]))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	H = bh
	I = bg
	goto w
x:
	aa = 0
	m.StepsLeft = b - 1
	bj = Fn8625(m, H, I, aa, aa)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		p = H
		q = I
		r = k
		s = 3
		goto b
	}
	goto a
y:
	m.G0 = e + 16
	goto z
}
func Fn1381(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aw, ax, ay, az, aA, f, aB, aC, aD, aE, aF, g, c, F, T int32
	var G, aG, aH, aI, aJ, aK, aL, aM, h, aN, aO, i, aP, aQ, s, aR int32
	var U, aS, aT, aU, aV, aW, V, aX, aY, j, k, aZ, a0, a1, a2, a3 int32
	var a4, a5, H, a6, W, a7, X, Y, a8, a9, I, ba, t, bb, bc, J int32
	var bd, be, Z, bf, aa, bg, ab, ac, ad, bh, bi, bj, bk, bl, bm, ae int32
	var bn, bo, bp, K, bq, af, br, d, bs, ag, u, l, bt, ah, ai, v int32
	var bu, bv, aj, bw, n, bx, by, w, bz, bA, bB, bC, bD, bE, ak, bF int32
	var bG, o, p, bH, bI, bJ, bK, bL, bM, bN, L, bO, al, bP, am, an int32
	var bQ, bR, N, bS, x, bT, bU, O, bV, bW, ao, bX, ap, bY, aq, ar int32
	var as, bZ, b0, b1, b2, b3, b4, at, b5, b6, b7, P, b8, au, b9, e int32
	var y, Q, ca, cb, cc, cd, z, R, S, ce, cf, cg, av, ch, A, B int32
	var C, D, E, ci, cj, ck, cl, cm, cn, q, co, cp, cq int32
	r = 0
	aw = m.G1
	if aw == 2 {
		goto g
	}
	g = l0
	c = l1
	F = r
	T = r
	G = r
h:
	aG = m.G1
	if aG == 2 {
		goto i
	}
	h = r
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	i = T
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	s = g
n:
	aR = m.G1
	U = 0
	if base.B2i32(aR == U)|base.B2i32(h == U) != 0 {
		goto o
	}
	af = s
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	d = af
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	u = F
	l = G
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	v = u
v:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	n = c
x:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	w = d
z:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	au = w
B:
	b9 = m.G1
	if b9 == 0 {
		goto C
	}
	e = au
	y = n
	Q = v
d:
	ca = m.G1
	if ca == 0 {
		goto D
	}
	z = e
	R = Q
	S = l
E:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
	av = z
G:
	ch = m.G1
	if ch == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = aB
	c = aF
	F = aC
	T = aD
	G = aE
	goto h
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = E
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = D
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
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
	h = aM
	goto j
k:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+136))
	i = aO
	goto l
m:
	if i != 0 {
		d = g
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+132))
	s = aQ
	goto n
o:
	aS = m.G1
	if aS == 2 {
		goto I
	}
	j = c
	k = s
J:
	aZ = m.G1
	if aZ == 2 {
		goto K
	}
	H = 0
L:
	a6 = m.G1
	if k != 0 {
		goto M
	}
	W = 1
N:
	if W != 0 {
		goto O
	}
	t = j
P:
	bb = m.G1
	if bb == 0 {
		goto Q
	}
	J = k
R:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(H == 1) != 0 {
		goto S
	}
	aa = t
T:
	bg = m.G1
	if bg == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bq = m.G1
	if bq == 1 {
		A = s
		B = c
		C = F
		D = G
		E = 0
		goto a
	}
	af = K
	goto p
I:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 8
	aW = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(V)))
	aY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	j = aX
	k = aY
	goto J
e:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ad
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 8
	K = 0
	goto b
K:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	H = a5
	goto L
M:
	W = a6
	goto N
O:
	a7 = m.G1
	X = 0
	if base.B2i32(a7 == X)|base.B2i32(H == X) != 0 {
		goto V
	}
	I = j
W:
	ba = m.G1
	if ba == 0 {
		goto X
	}
	t = I
	goto P
V:
	Y = 0
	m.StepsLeft = b - 1
	a8 = Fn3597(m, j, Y)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		ab = j
		ac = k
		ad = Y
		goto e
	}
	I = a8
	goto W
X:
	K = I
	goto b
Q:
	bc = *(*int32)(unsafe.Add(a, uint32(k+68)))
	J = bc & 16777215
	goto R
S:
	m.StepsLeft = b - 1
	be = Fn3597(m, t, J)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bf = m.G1
	if bf == Z {
		ab = t
		ac = J
		ad = Z
		goto e
	}
	aa = be
	goto T
U:
	K = aa
	goto b
q:
	m.StepsLeft = b
	return c
s:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+140))
	u = base.B2i32(ag == 0)
	l = ag
	goto t
u:
	if u != 0 {
		e = d
		y = c
		Q = u
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i+71))))
	ai = base.B2i32(ah&1 == 0)
	if ah&1 == 0 {
		e = d
		y = c
		Q = ai
		goto d
	}
	v = ai
	goto v
w:
	m.StepsLeft = b - 1
	bv = Fn8353(m, l, c)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bw = m.G1
	if bw == aj {
		A = d
		B = c
		C = v
		D = l
		E = aj
		goto a
	}
	n = bv
	goto x
y:
	by = *(*int32)(unsafe.Add(a, uint32(d)+132))
	w = by
	goto z
A:
	bA = m.G1
	if bA == 2 {
		goto Y
	}
	o = n
	p = w
Z:
	bH = m.G1
	if bH == 2 {
		goto aa
	}
	L = 0
ab:
	bO = m.G1
	if p != 0 {
		goto ac
	}
	al = 1
ad:
	if al != 0 {
		goto ae
	}
	x = o
af:
	bT = m.G1
	if bT == 0 {
		goto ag
	}
	O = p
ah:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(L == 1) != 0 {
		goto ai
	}
	ap = x
aj:
	bY = m.G1
	if bY == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b8 = m.G1
	if b8 == 1 {
		A = w
		B = n
		C = v
		D = l
		E = 2
		goto a
	}
	au = P
	goto B
Y:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 8
	bE = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ak)))
	bG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	o = bF
	p = bG
	goto Z
f:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = as
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	P = 0
	goto c
aa:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	L = bN
	goto ab
ac:
	al = bO
	goto ad
ae:
	bP = m.G1
	am = 0
	if base.B2i32(bP == am)|base.B2i32(L == am) != 0 {
		goto al
	}
	N = o
am:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	x = N
	goto af
al:
	an = 0
	m.StepsLeft = b - 1
	bQ = Fn3597(m, o, an)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aq = o
		ar = p
		as = an
		goto f
	}
	N = bQ
	goto am
an:
	P = N
	goto c
ag:
	bU = *(*int32)(unsafe.Add(a, uint32(p+68)))
	O = bU & 16777215
	goto ah
ai:
	m.StepsLeft = b - 1
	bW = Fn3597(m, x, O)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bX = m.G1
	if bX == ao {
		aq = x
		ar = O
		as = ao
		goto f
	}
	ap = bW
	goto aj
ak:
	P = ap
	goto c
C:
	m.StepsLeft = b
	return n
D:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+132))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+116))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+144))
	z = cd
	R = cc
	S = cb
	goto E
F:
	m.StepsLeft = b - 1
	cf = Fn7556(m, y, i, S, R, z)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		A = z
		B = y
		C = R
		D = S
		E = 3
		goto a
	}
	av = cf
	goto G
H:
	m.StepsLeft = b
	return av
}
func Fn1468(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, C, D, E, F, G, f, H, I, J, K, L, b, e, q, r int32
	var s, N, O, P, Q, R, S, T, l, U, V, n, t, W, g, c int32
	var k, X, u, Y, v, Z, aa, ab, ac, ad, ae, w, x, af, o, ag int32
	var ah, y, ai, aj, z, p, h, ak, A, al, am, an, B, ao, ap, aq int32
	var ar, as, at, i, au, av, aw int32
	j = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	b = l0
	e = l1
	q = j
	r = j
	s = j
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	l = j
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	g = q
	c = r
	k = s
i:
	X = m.G1
	if k != 0 {
		goto j
	}
	u = 1
k:
	if u != 0 {
		goto l
	}
m:
	ab = m.G1
	ac = m.G1
	if ac != 0 {
		goto n
	}
	if c == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = base.B2i32(uint32(c) <= uint32(ad-ae))
o:
	if w != 0 {
		goto p
	}
	x = 1
q:
	if x != 0 {
		goto r
	}
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
a:
	an = m.G1
	if an == 0 {
		goto u
	}
v:
	m.StepsLeft = d
	return
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = H
	e = I
	q = L
	r = J
	s = K
	goto e
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = B
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
	m.StepsLeft = d
	return
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	l = T
	goto g
h:
	V = m.G0
	n = V - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = n
	c = t
	k = base.B2i32(uint32(t) <= uint32(W))
	goto i
j:
	u = X
	goto k
l:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(l == v) != 0 {
		goto w
	}
x:
	aa = m.G1
	if aa == 0 {
		goto a
	}
	goto m
w:
	m.StepsLeft = d - 1
	Fn1426(m, b, e)
	a = m.M
	d = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		B = 0
		goto b
	}
	goto x
n:
	w = k
	goto o
p:
	x = ab
	goto q
r:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
z:
	goto s
y:
	o = 1
	m.StepsLeft = d - 1
	Fn1428(m, b, 0, c, o)
	a = m.M
	d = m.StepsLeft
	ag = m.G1
	if ag == o {
		B = o
		goto b
	}
	goto z
t:
	y = e + 16
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ai&32 != 0 {
		goto A
	}
	z = y
B:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(p) < uint32(c) {
		goto C
	}
	h = c
D:
	if h != 0 {
		goto E
	}
F:
	if uint32(c) <= uint32(p) {
		goto c
	}
	A = c - h
	if A == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, al+h, int32(0), A)
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + am
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	goto a
A:
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aj
	goto B
C:
	h = p
	goto D
E:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, ak, z, h)
	goto F
u:
	m.G0 = g + 16
	goto v
}
func Fn1480(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, P, Q, R, S, T, g, U, V, W, X, Y, c, x, h, i int32
	var D, Z, aa, ab, ac, ad, ae, af, j, ag, d, ah, ai, E, F, y int32
	var e, f, aj, q, z, A, ak, G, al, am, H, an, I, B, J, r int32
	var ao, K, ap, aq, k, l, n, ar, as, at, L, N, O, au, av, C int32
	var aw, ax, ay, s, t, u, v, w, az, aA, aB, aC, aD, aE, o, aF int32
	var aG, aH int32
	p = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	c = l0
	x = l1
	h = p
	i = p
	D = p
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	j = p
f:
	ag = m.G1
	if ag != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	y = h
	e = i
	f = d
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	A = y
l:
	ak = m.G1
	G = 0
	if base.B2i32(ak == G)|base.B2i32(j == G) != 0 {
		goto m
	}
n:
	am = m.G1
	if am == 0 {
		goto o
	}
	H = A
p:
	an = m.G1
	if an == 0 {
		goto q
	}
	r = H
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	k = r
	l = e
	n = f
b:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	at = m.G1
	if at == 0 {
		goto x
	}
	L = k
	N = l
	O = n
y:
	au = m.G1
	if au == 0 {
		goto z
	}
	C = c
A:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	ay = m.G1
	if ay == 0 {
		goto D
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
	c = U
	x = V
	h = W
	i = Y
	D = X
	goto d
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = w
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(o))) = s
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 20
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
	d = D
	goto h
i:
	if d != 0 {
		k = h
		l = i
		n = d
		goto b
	}
	if c&3 != 0 {
		k = h
		l = i
		n = d
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&31 != 12 {
		k = h
		l = i
		n = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = E & -2
	y = F
	e = E
	f = F
	goto j
k:
	q = y
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 17924852 {
		H = q
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if z != 0 {
		q = z
		goto E
	}
	A = z
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17924852)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		s = c
		t = A
		u = e
		v = f
		w = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = c + 20
	if e&1 == 0 {
		goto F
	}
	J = I
G:
	r = J
	goto r
F:
	B = *(*int32)(unsafe.Add(a, uint32(I)))
	if B == 0 {
		L = B
		N = e
		O = f
		goto y
	}
	J = B
	goto G
s:
	m.StepsLeft = b - 1
	Fn1459(m, r, x)
	a = m.M
	b = m.StepsLeft
	K = 1
	ap = m.G1
	if ap == K {
		s = c
		t = r
		u = e
		v = f
		w = K
		goto a
	}
	goto t
u:
	m.StepsLeft = b
	return c
v:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16828834)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		s = c
		t = k
		u = l
		v = n
		w = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	C = av
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, C, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		s = C
		t = L
		u = N
		v = O
		w = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1499(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ah, ai, aj, ak, al, y, am, an, ao, c, i, G, ap, aq, ar int32
	var as, at, au, av, j, aw, d, ax, ay, H, I, J, e, f, az, z int32
	var K, aA, L, aB, aC, aD, N, A, o, B, aE, aF, O, P, Q, R int32
	var p, aG, aH, S, q, T, r, aI, U, aJ, aK, aL, aM, aN, V, aO int32
	var aP, s, W, aQ, aR, aS, aT, aU, aV, aW, X, aX, aY, t, aZ, Y int32
	var C, a0, a1, g, a2, Z, a3, aa, a4, a5, a6, a7, a8, a9, ab, ba int32
	var bb, bc, ac, ad, bd, D, be, h, k, l, bf, bg, bh, ae, af, ag int32
	var bi, bj, E, bk, bl, bm, u, v, w, x, bn, bo, bp, bq, br, bs int32
	var F, bt, bu, bv int32
	n = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	c = l0
	i = n
	G = n
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	j = n
g:
	aw = m.G1
	if aw != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	J = n
	e = i
	f = d
k:
	az = m.G1
	if az == 0 {
		goto l
	}
m:
	aA = m.G1
	L = 0
	if base.B2i32(aA == L)|base.B2i32(j == L) != 0 {
		goto n
	}
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
q:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	r = c
s:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	D = r
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	h = D
	k = e
	l = f
b:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	bh = m.G1
	if bh == 0 {
		goto y
	}
	ae = h
	af = k
	ag = l
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	E = ae
B:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	bm = m.G1
	if bm == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 12
	al = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	an = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = am
	i = ao
	G = an
	goto e
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = x
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(F))) = u
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = v
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	m.StepsLeft = b
	return 0
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	j = av
	goto g
h:
	d = G
	goto i
j:
	if d != 0 {
		h = c
		k = i
		l = d
		goto b
	}
	if c&3 != 0 {
		h = c
		k = i
		l = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 12 {
		h = c
		k = i
		l = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = H & -2
	J = I
	e = H
	f = I
	goto k
l:
	z = J
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17924852 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if K != 0 {
		z = K
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17924852)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		u = c
		v = e
		w = f
		x = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = c + 20
	if e&1 == 0 {
		goto G
	}
	o = N
H:
	B = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	O = aE - aF
	P = o + 8
	if P != B {
		goto I
	}
	q = O
J:
	if uint32(q) <= 1073741823 {
		goto K
	}
	r = q
	goto s
G:
	A = *(*int32)(unsafe.Add(a, uint32(N)))
	if A == 0 {
		ae = A
		af = e
		ag = f
		goto z
	}
	o = A
	goto H
I:
	Q = B
	R = O
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	S = aG - aH + R
	if P != p {
		Q = p
		R = S
		goto L
	}
	q = S
	goto J
K:
	T = 1
	m.StepsLeft = b
	return q<<(uint(T)%32) | T
t:
	U = 0
	aJ = m.G1
	if aJ == 2 {
		goto M
	}
	s = r
	W = U
N:
	aQ = m.G1
	if aQ == 2 {
		goto O
	}
	X = U
P:
	aX = m.G1
	if aX == 0 {
		goto Q
	}
	t = W
R:
	aZ = m.G1
	Y = 0
	if base.B2i32(aZ == Y)|base.B2i32(X == Y) != 0 {
		goto S
	}
	g = t
T:
	a2 = m.G1
	if a2 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = 1
	bd = m.G1
	if bd == ad {
		u = r
		v = e
		w = f
		x = ad
		goto a
	}
	D = ac
	goto u
M:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 8
	aN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	aP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	s = aO
	W = aP
	goto N
V:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = s
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = t
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	ac = 0
	goto c
O:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	X = aW
	goto P
Q:
	aY = *(*int32)(unsafe.Add(a, _consts[23]))
	t = aY
	goto R
S:
	C = 1
	m.StepsLeft = b - 1
	a0 = Fn3252(m, t, C, C)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == C {
		goto V
	}
	g = a0
	goto T
U:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if Z&16384 != 0 {
		goto W
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = s
	aa = 1
X:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aa
	ac = g
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(g))) = Z&-16744449 | 32768
	aa = s
	goto X
v:
	m.StepsLeft = b
	return D
w:
	m.StepsLeft = b - 1
	Fn4020(m, h, 16828834)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		u = h
		v = k
		w = l
		x = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	E = bj
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, E, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		u = E
		v = af
		w = ag
		x = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1897(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, G, H, n, I, J, K, d, v, w, L, N, O, P int32
	var Q, R, S, e, T, U, o, V, x, f, p, W, y, X, Y, c int32
	var Z, aa, g, ab, q, ac, ad, z, ae, r, af, ag, h, ah, ai, i int32
	var aj, ak, al, s, am, an, ao, ap, aq, A, B, C, ar, as, t, at int32
	var au, av, j, k, l, aw, ax, ay, az, aA, aB, u, aC, aD, aE int32
	_, _ = an, ap
	D = m.G1
	if D == 2 {
		goto c
	}
	d = l0
	v = l1
	w = l2
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	e = 0
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	f = v
	p = w
h:
	W = m.G1
	y = 0
	if base.B2i32(W == y)|base.B2i32(e == y) != 0 {
		goto i
	}
	c = p
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	g = d
l:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	z = g
n:
	ae = m.G1
	if ae != 0 {
		goto o
	}
	r = base.B2i32(c == 0)
p:
	af = m.G1
	if af == 0 {
		goto q
	}
	h = r
r:
	ah = m.G1
	if ah == 0 {
		goto s
	}
	i = h
t:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	s = i
v:
	am = m.G1
	if am == 0 {
		goto w
	}
	B = s
x:
	C = B
y:
	ar = m.G1
	if ar == 0 {
		goto z
	}
	t = C
A:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
b:
	av = m.G1
	if av == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	K = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d = I
	v = J
	w = K
	goto d
a:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = l
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 12
	m.StepsLeft = b
	return
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	e = S
	goto f
g:
	U = m.G0
	o = U - 16
	m.G0 = o
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	f = o
	p = x
	goto h
i:
	m.StepsLeft = b - 1
	X = Fn1689(m, 16785479, f)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		j = d
		k = p
		l = 0
		goto a
	}
	c = X
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	g = aa
	goto l
m:
	q = 1
	m.StepsLeft = b - 1
	ac = Fn1729(m, g, c, -1, q, -1)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == q {
		j = g
		k = c
		l = q
		goto a
	}
	z = ac
	goto n
o:
	r = z
	goto p
q:
	if r != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[24]))
	h = base.B2i32(ag == 0)
	goto r
s:
	if h != 0 {
		C = h
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, _consts[25]))
	i = ai
	goto t
u:
	m.StepsLeft = b - 1
	ak = m.T0[i].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		j = i
		k = c
		l = 2
		goto a
	}
	s = ak
	goto v
w:
	an = 18699368
	ao = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = ao - s
	ap = 18699404
	aq = *(*int32)(unsafe.Add(a, _consts[27]))
	A = aq - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = A
	B = A
	goto x
z:
	as = *(*int32)(unsafe.Add(a, _consts[28]))
	t = as
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		j = t
		k = c
		l = 3
		goto a
	}
	goto b
C:
	m.G0 = f + 16
	goto D
}
func Fn2093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, B, C, D, E, F, j, G, H, I, f, e, c, J, K, L int32
	var N, O, P, Q, k, R, q, l, g, S, T, U, d, V, W, X int32
	var r, s, Y, t, u, Z, aa, n, ab, v, ac, ad, ae, h, af, ag int32
	var w, ah, x, ai, y, z, aj, ak, al, am, an, ao, o, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, p, A int64
	i = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	f = l0
	e = l1
	c = l2
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	k = i
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	l = i
	g = i
g:
	S = m.G1
	T = m.G1
	if T != 0 {
		goto h
	}
	if l == 0 {
		goto i
	}
	if g&254 != 8 {
		h = f
		goto j
	}
	p = base.I64_extend_i32_u(g - 8)
k:
	A = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if p < A {
		goto l
	}
	if A < p {
		goto m
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	r = base.B2i32(uint32(X) < 2)
n:
	if r != 0 {
		goto o
	}
	s = 1
p:
	if s != 0 {
		goto q
	}
	v = f
r:
	ac = m.G1
	if ac == 0 {
		goto s
	}
	h = v
j:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	x = h
u:
	ai = m.G1
	if ai == 0 {
		goto v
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
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	f = G
	e = H
	c = I
	goto c
a:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = z
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 12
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
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	l = base.B2i32(5 < uint32((q-1)&255))
	g = q
	goto g
h:
	r = l
	goto n
i:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	d = U&63 + e
	as = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	at = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	au = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	av = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	az = int64(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))))
	p = (at + (as<<48 | au<<56 | av<<40 | aw<<32 | ax<<24 | ay<<16 | az<<8)) >> (uint(aA) % 64)
	goto k
l:
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+24)))
	m.StepsLeft = b
	return V
m:
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+25)))
	m.StepsLeft = b
	return W
o:
	s = S
	goto p
q:
	Y = m.G1
	t = 0
	if base.B2i32(Y == t)|base.B2i32(k == t) != 0 {
		goto w
	}
	n = f
x:
	ab = m.G1
	if ab == 0 {
		goto y
	}
	v = n
	goto r
w:
	u = 1
	m.StepsLeft = b - 1
	Z = Fn2065(m, f, e, c, u)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == u {
		y = f
		z = 0
		goto a
	}
	n = Z
	goto x
y:
	m.StepsLeft = b
	return n
s:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(ad)
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c)+22)))
	m.StepsLeft = b
	return ae
t:
	m.StepsLeft = b - 1
	ag = Fn2065(m, h, e, c, 0)
	a = m.M
	b = m.StepsLeft
	w = 1
	ah = m.G1
	if ah == w {
		y = h
		z = w
		goto a
	}
	x = ag
	goto u
v:
	m.StepsLeft = b
	return x
}
func Fn2177(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, x, y, z, A, B, n, C, D, c, o, E, F, G, H, I int32
	var J, K, e, L, p, d, q, N, O, P, Q, R, S, T, U, r int32
	var V, W, X, Y, f, Z, aa, g, ab, ac, s, ad, i, ae, af, ag int32
	var ah, ai, t, u, v, aj, ak, j, al, am, an, k, l, ao, ap, aq int32
	var ar, as, at, w, au, av, aw int32
	_, _ = af, ah
	h = 0
	x = m.G1
	if x == 2 {
		goto c
	}
	c = l0
	o = h
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	e = h
f:
	L = m.G1
	if L == 0 {
		goto g
	}
	d = o
	q = h
h:
	N = m.G1
	if N == 0 {
		goto i
	}
j:
	U = m.G1
	r = 0
	if base.B2i32(U == r)|base.B2i32(e == r) != 0 {
		goto k
	}
l:
	W = m.G1
	if W == 0 {
		goto m
	}
b:
	X = m.G1
	if X == 0 {
		goto n
	}
	f = d
o:
	Z = m.G1
	if Z == 0 {
		goto p
	}
	g = f
q:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	i = g
s:
	ae = m.G1
	if ae == 0 {
		goto t
	}
	u = i
u:
	v = u
v:
	aj = m.G1
	if aj == 0 {
		goto w
	}
	j = v
x:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	an = m.G1
	if an == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	goto d
a:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = l
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 8
	m.StepsLeft = b
	return 0
e:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	e = K
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = p
	q = base.B2i32(p == 0)
	goto h
i:
	if q != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(O) <= uint32(c) {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(P) <= uint32(c) {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(R)) {
		S = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = S
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return 0
	}
B:
	T = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if T == 0 {
		goto b
	}
	goto j
C:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return 0
k:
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
	goto l
m:
	m.StepsLeft = b
	return 0
n:
	Y = *(*int32)(unsafe.Add(a, _consts[24]))
	f = base.B2i32(Y == 0)
	goto o
p:
	if f != 0 {
		v = f
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, _consts[25]))
	g = aa
	goto q
r:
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
	goto s
t:
	af = 18699368
	ag = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = ag - i
	ah = 18699404
	ai = *(*int32)(unsafe.Add(a, _consts[27]))
	t = ai - 1
	*(*int32)(unsafe.Add(a, _consts[27])) = t
	u = t
	goto u
w:
	ak = *(*int32)(unsafe.Add(a, _consts[28]))
	j = ak
	goto x
y:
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
	goto z
A:
	m.StepsLeft = b
	return 0
}
func Fn2211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aa, ab, ac, ad, ae, g, af, ag, ah, ai, aj, ak, f, d, r int32
	var l, A, B, al, am, an, ao, ap, aq, ar, s, as, at, C, j, c int32
	var au, D, av, E, aw, ax, t, ay, F, G, az, u, aA, aB, H, I int32
	var v, w, aC, J, aD, aE, aF, aG, aH, aI, e, aJ, n, aK, o, aL int32
	var K, p, aM, x, h, L, N, O, P, y, Q, R, S, z, T, U int32
	var aN, k, V, aO, W, X, Y, aP, aQ, aR, aS, aT, aU, i, aV, aW int32
	var aX int32
	var aY, aZ, a0, Z int64
	q = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	f = l0
	d = l1
	r = l2
	l = l3
	A = q
	B = q
g:
	al = m.G1
	if al == 2 {
		goto h
	}
	s = q
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	j = A
	c = B
k:
	au = m.G1
	if j != 0 {
		goto l
	}
	D = 1
m:
	if D != 0 {
		goto n
	}
	G = j
o:
	az = m.G1
	if az == 0 {
		goto p
	}
	u = G
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	v = f
	w = u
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
c:
	aH = m.G1
	if aH == 0 {
		goto w
	}
d:
	aO = m.G1
	if aO == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = af
	d = ak
	r = ag
	l = ah
	A = ai
	B = aj
	goto g
e:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Y
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = c
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 24
	m.StepsLeft = b
	return
h:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	s = ar
	goto i
j:
	at = m.G0
	C = at - 32
	m.G0 = C
	aY = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	j = base.B2i32(uint64(aZ+base.I64_extend_i32_s(f)) < uint64(aY))
	c = C
	goto k
l:
	D = au
	goto m
n:
	av = m.G1
	E = 0
	if base.B2i32(av == E)|base.B2i32(s == E) != 0 {
		goto z
	}
	t = j
A:
	ay = m.G1
	if t != 0 {
		goto B
	}
	F = 1
C:
	if F == 0 {
		goto d
	}
	G = t
	goto o
z:
	m.StepsLeft = b - 1
	aw = Fn2210(m, d, f)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		W = f
		X = j
		Y = 0
		goto e
	}
	t = aw
	goto A
B:
	F = ay
	goto C
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	u = base.B2i32(f <= 0)
	goto q
r:
	if u != 0 {
		goto c
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(H)
	I = aB + base.I32_wrap_i64(a0)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	v = I
	w = c + 8
	goto s
t:
	m.StepsLeft = b - 1
	Fn1673(m, w, r, l)
	a = m.M
	b = m.StepsLeft
	J = 1
	aD = m.G1
	if aD == J {
		W = v
		X = w
		Y = J
		goto e
	}
	goto u
v:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+v))) = uint8(aG)
	goto c
w:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int64)(unsafe.Add(a, uint32(d)+16))
	e = aI + base.I32_wrap_i64(Z)
	if e&3 == 0 {
		h = e
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aJ == 0 {
		goto D
	}
	n = e + 1
	if n&3 == 0 {
		h = n
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aK == 0 {
		k = n
		goto b
	}
	o = e + 2
	if o&3 == 0 {
		h = o
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aL == 0 {
		k = o
		goto b
	}
	K = 3
	p = e + K
	if p&K == 0 {
		h = p
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aM == 0 {
		k = p
		goto b
	}
	x = e + 4
	if x&3 != 0 {
		k = x
		goto b
	}
	h = x
a:
	L = h - 5
	N = h - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 4
	P = L + O
	y = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = y
		goto E
	}
	S = P
	z = y
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	U = S + T
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aN != 0 {
		S = U
		z = z + T
		goto F
	}
	k = U
b:
	V = k - e
G:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Z + base.I64_extend_i32_s(V)
	goto d
D:
	V = 0
	goto G
x:
	m.G0 = c + 32
	goto y
}
func Fn2242(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, H, I, J, K, L, h, N, O, P, Q, f, g, t, u, R int32
	var S, T, U, V, W, X, l, Y, Z, v, aa, n, e, ab, w, x int32
	var ac, c, o, y, p, i, q, ad, j, ae, af, z, ag, A, ah, B int32
	var r, ai, C, aj, s, ak, al, am, D, an, E, ao, ap, F, G, aq int32
	var ar, as, at, au, av, k, aw, ax, ay int32
	d = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	f = l0
	g = l1
	t = d
	u = d
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	l = d
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	n = d
	e = u
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	w = n
	x = d
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	r = t
l:
	ai = m.G1
	C = 0
	if base.B2i32(ai == C)|base.B2i32(l == C) != 0 {
		goto m
	}
n:
	s = r
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
q:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
a:
	ap = m.G1
	if ap == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 16
	L = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = N
	g = Q
	t = O
	u = P
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = G
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	m.StepsLeft = b
	return
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	l = X
	goto f
g:
	Z = m.G0
	v = Z - 16
	m.G0 = v
	aa = *(*int32)(unsafe.Add(a, uint32(g)+44))
	n = base.B2i32(aa == 0)
	e = v
	goto h
i:
	if n != 0 {
		goto a
	}
	w = g
	x = 1
	goto j
k:
	o = w
	p = d
	q = x
	c = o
	y = p
	i = q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = y
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad | 256
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if j == 0 {
		s = i
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if ae != 0 {
		z = 16914152
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if af == 0 {
		o = j
		p = c
		q = i + 1
		c = o
		y = p
		i = q
		goto u
	}
	z = 16917161
v:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = (ag + 120) & 255
	if uint32(A) <= 2 {
		goto w
	}
	B = 16924369
x:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	r = i + 1
	goto l
w:
	ah = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[30])))
	B = ah
	goto x
m:
	m.StepsLeft = b - 1
	Fn1725(m, f, 16874276, e)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		F = r
		G = 0
		goto b
	}
	goto n
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if al&6 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(am)+144))
	if D <= 0 {
		goto a
	}
	if s <= D {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn1725(m, f, 16917537, 0)
	a = m.M
	b = m.StepsLeft
	E = 1
	ao = m.G1
	if ao == E {
		F = s
		G = E
		goto b
	}
	goto a
s:
	m.G0 = e + 16
	goto t
}
func Fn2429(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, V, W, X, Y, Z, d, aa, ab, ac, ad, ae, af, c, e, J int32
	var j, K, k, ag, ah, ai, aj, ak, al, am, l, an, u, L, h, i int32
	var ao, N, ap, aq, ar, O, as, at, n, o, v, au, av, P, aw, Q int32
	var ax, p, w, x, ay, az, R, S, q, r, s, T, y, aA, aB, aC int32
	var z, aD, aE, aF, A, t, aG, aH, aI, U, aJ, B, aK, C, D, E int32
	var F, G, H, I, aL, aM, aN, aO, aP, aQ, f, aR, aS, aT int32
	_ = aH
	g = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	c = l0
	e = l1
	J = g
	j = g
	K = g
	k = g
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	l = g
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	h = J
	i = K
h:
	ao = m.G1
	N = 0
	if base.B2i32(ao == N)|base.B2i32(l == N) != 0 {
		goto i
	}
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	n = c
	o = e
	v = h
l:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(l == 1) != 0 {
		goto m
	}
	Q = n
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	p = Q
	w = o
	x = v
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	R = w
	S = x
	q = i
r:
	r = R
	s = S
	T = j
	y = k
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = m.G1
	if aA == 0 {
		goto t
	}
	z = T
u:
	aD = m.G1
	if aD == 0 {
		goto v
	}
	A = z
	t = y
w:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	U = t
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
a:
	m.StepsLeft = b
	return
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 24
	Z = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aa
	e = af
	J = ab
	j = ac
	K = ad
	k = ae
	goto d
b:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = I
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 24
	m.StepsLeft = b
	return
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	l = am
	goto f
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if u != 0 {
		goto B
	}
	L = 1
C:
	h = u
	i = L
	goto h
B:
	L = u
	goto C
i:
	m.StepsLeft = b - 1
	Fn2427(m, c, i)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		C = c
		D = e
		E = h
		F = j
		G = i
		H = k
		I = 0
		goto b
	}
	goto j
k:
	if h != 0 {
		p = c
		w = e
		x = h
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+83)))
	if O != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+116))
	n = at
	o = as
	v = O
	goto l
m:
	m.StepsLeft = b - 1
	av = Fn1801(m, n, o, -1, 0)
	a = m.M
	b = m.StepsLeft
	P = 1
	aw = m.G1
	if aw == P {
		C = n
		D = o
		E = v
		F = j
		G = i
		H = k
		I = P
		goto b
	}
	Q = av
	goto n
o:
	m.StepsLeft = b
	return
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	R = 0
	S = az<<2 + 17931792
	q = x * 40
	goto r
t:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+83)))
	z = aC
	goto u
v:
	if z != 0 {
		U = y
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+116))
	A = aF + r
	t = aE
	goto w
x:
	m.StepsLeft = b - 1
	aH = Fn1801(m, A, t, -1, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		C = p
		D = r
		E = s
		F = A
		G = q
		H = t
		I = 2
		goto b
	}
	goto y
A:
	B = r + 40
	aK = base.B2i32(q != B)
	if q != B {
		r = B
		s = s + 4
		T = aK
		y = U
		goto s
	}
	goto a
	goto a
}
func Fn2448(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, K, L, N, O, e, P, Q, R, S, T, U, c, d, j int32
	var w, x, y, V, W, X, Y, Z, aa, ab, k, ac, l, ad, ae, af int32
	var ag, z, ah, i, n, o, A, ai, B, aj, C, D, ak, al, r, am int32
	var p, an, E, ao, f, F, G, ap, aq, q, ar, H, as, at, au, s int32
	var av, I, aw, t, u, v, ax, ay, az, aA, aB, aC, g, aD, aE, aF int32
	h = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	d = l1
	j = l2
	w = h
	x = h
	y = h
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	k = h
f:
	ac = m.G1
	if ac != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae+d<<4)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	z = *(*int32)(unsafe.Add(a, uint32(l)+108))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+112))
	i = l
	n = z
	o = ag + 1
	A = base.B2i32(z < ah)
h:
	ai = m.G1
	B = 0
	if A&base.B2i32(ai == B) == B {
		goto i
	}
	p = i
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	F = p
l:
	G = F
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	q = G
o:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
q:
	at = m.G1
	if at == 0 {
		goto r
	}
	s = c
s:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
a:
	m.StepsLeft = b
	return
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 24
	O = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = P
	d = Q
	j = R
	w = S
	x = U
	y = T
	goto d
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = v
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = n
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 24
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
	k = ab
	goto f
g:
	i = w
	n = x
	o = y
	A = h
	goto h
i:
	aj = m.G1
	C = 0
	if base.B2i32(aj == C)|base.B2i32(k == C) != 0 {
		goto u
	}
	r = i
v:
	am = m.G1
	if am == 0 {
		G = r
		goto m
	}
	p = r
	goto j
u:
	D = 1
	m.StepsLeft = b - 1
	ak = Fn1858(m, i, 101, d, D, o)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == D {
		t = c
		u = i
		v = 0
		goto b
	}
	r = ak
	goto v
k:
	E = 1
	*(*int32)(unsafe.Add(a, uint32(p)+108)) = n + E
	ao = *(*int32)(unsafe.Add(a, uint32(p)+104))
	f = ao + n*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = 101
	F = f
	goto l
n:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = aq
	goto o
p:
	m.StepsLeft = b - 1
	Fn2310(m, q, d, 0, j)
	a = m.M
	b = m.StepsLeft
	H = 1
	as = m.G1
	if as == H {
		t = c
		u = q
		v = H
		goto b
	}
	goto q
r:
	if d == 1 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = au
	goto s
t:
	I = 1
	m.StepsLeft = b - 1
	Fn2310(m, s, I, 0, j)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == I {
		t = s
		u = q
		v = 2
		goto b
	}
	goto a
	goto a
}
func Fn2535(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, S, T, U, V, W, k, X, Y, Z, aa, ab, ac, s, p, z int32
	var A, t, B, ad, ae, af, ag, ah, ai, aj, u, ak, al, v, C, am int32
	var D, e, q, l, w, an, E, d, ao, F, ap, aq, G, ar, b, f int32
	var as, at, H, r, au, av, aw, ax, I, J, K, g, h, i, j, ay int32
	var L, az, aA, N, O, P, Q, R, aB, aC, aD, aE, aF, aG, n, aH int32
	var aI, aJ int32
	var aK, aL, x int64
	var y float64
	_ = ax
	o = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	s = l0
	p = l1
	z = o
	A = o
	t = o
	B = o
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	u = o
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	e = s
	q = z
	l = A
	w = B
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	d = t
k:
	ao = m.G1
	F = 0
	if base.B2i32(ao == F)|base.B2i32(u == F) != 0 {
		goto l
	}
	G = p
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	I = e
	J = G
	K = l
o:
	g = I
	h = J
	i = K
	j = d
a:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(u == 1) != 0 {
		goto p
	}
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 24
	W = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = X
	p = ac
	z = Y
	A = Z
	t = aa
	B = ab
	goto e
b:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = R
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = w
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 24
	m.StepsLeft = c
	return 0
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = aj
	goto g
h:
	al = m.G0
	v = al - 16
	m.G0 = v
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C)+80)))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = D
	e = D
	q = v
	l = C
	w = am
	goto i
j:
	if p != 0 {
		d = q + 12
		goto k
	}
	E = 0
	g = E
	h = E
	i = l
	j = t
	goto a
l:
	m.StepsLeft = c - 1
	ap = Fn1883(m, l, p, w, 67, d)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		N = e
		O = p
		P = l
		Q = d
		R = 0
		goto b
	}
	G = ap
	goto m
n:
	b = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if b == 0 {
		goto s
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if f&36 != 0 {
		goto t
	}
	if f&8 != 0 {
		goto u
	}
	if f&18 == 0 {
		g = e
		h = b
		i = f
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if as == 0 {
		g = e
		h = b
		i = f
		j = d
		goto a
	}
	at = m.G0
	H = 16
	r = at - H
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	m.StepsLeft = c - 1
	ax = Fn1838(m, au, r+8, av, aw)
	a = m.M
	c = m.StepsLeft
	aL = *(*int64)(unsafe.Add(a, uint32(r)+8))
	m.G0 = r + H
	x = aL
c:
	if x <= 0 {
		g = e
		h = b
		i = f
		j = d
		goto a
	}
v:
	I = 1
	J = b
	K = f
	goto o
s:
	g = e
	h = 0
	i = l
	j = d
	goto a
t:
	aK = *(*int64)(unsafe.Add(a, uint32(b)))
	x = aK
	goto c
u:
	y = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(y, float64(-9.223372036854775e+18)) != 0 {
		g = e
		h = b
		i = f
		j = d
		goto a
	}
	if base.F64_gt(y, float64(9.223372036854775e+18)) != 0 {
		goto v
	}
	x = base.I64_trunc_sat_f64_s(y)
	goto c
p:
	m.StepsLeft = c - 1
	Fn1787(m, h)
	a = m.M
	c = m.StepsLeft
	L = 1
	az = m.G1
	if az == L {
		N = g
		O = h
		P = i
		Q = j
		R = L
		goto b
	}
	goto q
r:
	m.G0 = q + 16
	m.StepsLeft = c
	return g
}
func Fn2567(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aW, aX, aY, aZ, a0, c, a1, a2, a3, a4, a5, a6, a7, p, q int32
	var g, aa, F, G, H, a8, a9, ba, bb, bc, bd, be, I, bf, bg, r int32
	var bh, ab, j, ac, bi, bj, s, bk, ad, k, bl, bm, bn, bo, bp, d int32
	var bq, br, bs, bt, bu, bv, bw, t, u, h, ae, J, K, L, bx, by int32
	var bz, bA, bB, bC, bD, N, bE, bF, v, bG, af, l, ag, bH, bI, w int32
	var bJ, ah, bK, bL, O, ai, aj, ak, al, P, am, bM, bN, Q, bO, bP int32
	var an, ao, n, ap, aq, R, bQ, ar, bR, x, y, bS, bT, z, bU, bV int32
	var as, bW, A, bX, bY, at, au, S, bZ, T, av, b0, aw, ax, ay, az int32
	var aA, aB, b1, b2, b3, b4, b5, b6, e, b7, b8, b9, ca, cb, U, aC int32
	var aD, aE, aF, V, aG, cc, cd, W, ce, cf, aH, aI, o, aJ, aK, X int32
	var cg, aL, ch, B, C, ci, cj, D, ck, cl, aM, cm, E, cn, co, aN int32
	var aO, Y, cp, Z, aP, cq, aQ, aR, aS, aT, aU, aV, cr, cs, ct, cu int32
	var cv, cw, f, cx, cy, cz int32
	i = 0
	aW = m.G1
	if aW == 2 {
		goto g
	}
	p = l0
	q = l1
	g = l2
	aa = i
	F = i
	G = i
	H = i
h:
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	I = i
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	r = aa
l:
	bh = m.G1
	if r != 0 {
		goto m
	}
	ab = 1
n:
	if ab != 0 {
		goto o
	}
	V = p
	aG = r
p:
	cc = m.G1
	if cc == 0 {
		goto q
	}
	W = aG
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	aH = W
	aI = H
t:
	o = aH
	aJ = F
	aK = G
	X = aI
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	if cg == 0 {
		goto v
	}
	B = aJ
	C = aK
w:
	ci = m.G1
	if ci == 0 {
		goto x
	}
	D = B
y:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(I == 1) != 0 {
		goto z
	}
	E = D
A:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	aO = E
C:
	Y = aO
c:
	cp = m.G1
	if cp == 0 {
		goto D
	}
a:
	m.StepsLeft = b
	return
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 28
	a0 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = a1
	q = a7
	g = a2
	aa = a3
	F = a4
	G = a5
	H = a6
	goto h
d:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aV
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aU
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 28
	m.StepsLeft = b
	return
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	I = be
	goto j
k:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(bg != 44)
	goto l
m:
	ab = bh
	goto n
o:
	j = p
	ac = r
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G1
	if bi == 0 {
		goto F
	}
	s = ac
G:
	bk = m.G1
	ad = 0
	if base.B2i32(bk == ad)|base.B2i32(I == ad) != 0 {
		goto H
	}
I:
	cb = m.G1
	if cb == 0 {
		goto J
	}
	aE = j
	aF = s
K:
	V = aE
	aG = aF
	goto p
F:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = bj
	goto G
H:
	k = 0
	bl = m.G1
	if bl == 2 {
		goto L
	}
	t = s
	u = q
	h = g
	ae = k
	J = k
	K = k
	L = k
M:
	bx = m.G1
	if bx == 2 {
		goto N
	}
	N = k
O:
	bE = m.G1
	if bE == 0 {
		goto P
	}
	v = ae
Q:
	bG = m.G1
	if v != 0 {
		goto R
	}
	af = 1
S:
	if af != 0 {
		goto T
	}
	P = t
	am = v
U:
	bM = m.G1
	if bM == 0 {
		goto V
	}
	Q = am
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	an = Q
	ao = L
Y:
	n = an
	ap = J
	aq = K
	R = ao
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = m.G1
	if bQ == 0 {
		goto aa
	}
	x = ap
	y = aq
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	z = x
ad:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(N == 1) != 0 {
		goto ae
	}
	A = z
af:
	bX = m.G1
	if bX == 0 {
		goto ag
	}
	au = A
ah:
	S = au
e:
	bZ = m.G1
	if bZ == 0 {
		goto ai
	}
b:
	ca = m.G1
	if ca == 1 {
		aQ = j
		aR = s
		aS = F
		aT = G
		aU = H
		aV = 0
		goto d
	}
	goto I
L:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 28
	bp = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = bq
	u = bw
	h = br
	ae = bs
	J = bt
	K = bu
	L = bv
	goto M
f:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aB
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aA
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 28
	goto b
N:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	N = bD
	goto O
P:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	v = base.B2i32(bF != 44)
	goto Q
R:
	af = bG
	goto S
T:
	l = t
	ag = v
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = m.G1
	if bH == 0 {
		goto ak
	}
	w = ag
al:
	bJ = m.G1
	ah = 0
	if base.B2i32(bJ == ah)|base.B2i32(N == ah) != 0 {
		goto am
	}
an:
	bL = m.G1
	if bL == 0 {
		goto ao
	}
	ak = l
	al = w
ap:
	P = ak
	am = al
	goto U
ak:
	bI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	w = bI
	goto al
am:
	m.StepsLeft = b - 1
	Fn2567(m, w, u, h)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		aw = l
		ax = w
		ay = J
		az = K
		aA = L
		aB = 0
		goto f
	}
	goto an
ao:
	O = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aj = base.B2i32(ai == 44)
	if ai == 44 {
		l = O
		ag = aj
		goto aj
	}
	ak = O
	al = aj
	goto ap
V:
	bN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = base.B2i32(bN <= 0)
	goto W
X:
	if Q != 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)+24))
	an = bP
	ao = 0
	goto Y
aa:
	ar = n + 10
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	x = bR & 4
	y = ar
	goto ab
ac:
	if x != 0 {
		S = x
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	z = bT
	goto ad
ae:
	m.StepsLeft = b - 1
	bV = Fn2472(m, 0, z, P, u)
	a = m.M
	b = m.StepsLeft
	as = 1
	bW = m.G1
	if bW == as {
		aw = P
		ax = n
		ay = z
		az = y
		aA = R
		aB = as
		goto f
	}
	A = bV
	goto af
ag:
	if A != 0 {
		S = A
		goto e
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	at = bY | 4
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(at)
	au = at
	goto ah
ai:
	T = R + 1
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b0 = base.B2i32(T < av)
	if T < av {
		n = n + 48
		ap = S
		aq = b0
		R = T
		goto Z
	}
	goto b
J:
	U = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aD = base.B2i32(aC == 44)
	if aC == 44 {
		j = U
		ac = aD
		goto E
	}
	aE = U
	aF = aD
	goto K
q:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = base.B2i32(cd <= 0)
	goto r
s:
	if W != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aH = cf
	aI = 0
	goto t
v:
	aL = o + 10
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	B = ch & 4
	C = aL
	goto w
x:
	if B != 0 {
		Y = B
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(o)))
	D = cj
	goto y
z:
	m.StepsLeft = b - 1
	cl = Fn2472(m, 0, D, V, q)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cm = m.G1
	if cm == aM {
		aQ = V
		aR = o
		aS = D
		aT = C
		aU = X
		aV = aM
		goto d
	}
	E = cl
	goto A
B:
	if E != 0 {
		Y = E
		goto c
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	aN = co | 4
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(aN)
	aO = aN
	goto C
D:
	Z = X + 1
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cq = base.B2i32(Z < aP)
	if Z < aP {
		o = o + 48
		aJ = Y
		aK = cq
		X = Z
		goto u
	}
	goto a
	goto a
}
func Fn2873(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, W, X, Y, Z, aa, f, ab, ac, ad, ae, af, l, b, F, w int32
	var g, ag, ah, ai, aj, ak, al, am, h, an, G, x, ao, H, ap, aq int32
	var I, ar, as, n, e, at, J, au, K, av, aw, i, ax, ay, az, o int32
	var aA, y, aB, aC, aD, aE, z, aF, aG, aH, aI, aJ, L, aK, aL, c int32
	var p, aM, aN, aO, aP, aQ, aR, aS, N, aT, aU, q, O, aV, aW, P int32
	var r, aX, Q, aY, A, B, C, aZ, R, a0, a1, S, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, T, ba, bb, bc, D, bd, U, E, be, s, t, u int32
	var v, bf, bg, bh, bi, bj, bk, j, bl, bm, bn int32
	var bo, V int64
	k = 0
	W = m.G1
	if W == 2 {
		goto f
	}
	l = l0
	b = l1
	F = k
	w = k
	g = k
g:
	ag = m.G1
	if ag == 2 {
		goto h
	}
	h = k
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	x = F
k:
	ao = m.G1
	H = 0
	if base.B2i32(ao == H)|base.B2i32(h == H) != 0 {
		goto l
	}
	I = x
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	n = I
	e = w
o:
	at = m.G1
	if n != 0 {
		goto p
	}
	J = 1
q:
	if J != 0 {
		goto r
	}
s:
	aw = m.G1
	if aw != 0 {
		goto t
	}
	i = 0
u:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	o = g
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
y:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	U = i
A:
	E = U
c:
	be = m.G1
	if be == 0 {
		goto B
	}
d:
	m.StepsLeft = d
	return
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = ab
	b = af
	F = ac
	w = ad
	g = ae
	goto g
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = v
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	m.StepsLeft = d
	return
h:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	h = am
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if G != 0 {
		goto d
	}
	x = G
	goto k
l:
	m.StepsLeft = d - 1
	ap = Fn1714(m, b)
	a = m.M
	d = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		s = x
		t = w
		u = g
		v = 0
		goto a
	}
	I = ap
	goto m
n:
	if b != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(b)))
		bo = *(*int64)(unsafe.Add(a, uint32(b)+136))
		n = base.B2i32(bo <= 0)
		e = as
		goto o
	}
	E = 0
	goto c
p:
	J = at
	goto q
r:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
D:
	goto s
C:
	m.StepsLeft = d - 1
	Fn1722(m, e, b)
	a = m.M
	d = m.StepsLeft
	K = 1
	av = m.G1
	if av == K {
		s = n
		t = e
		u = g
		v = K
		goto a
	}
	goto D
t:
	i = n
	goto u
v:
	m.StepsLeft = d - 1
	ay = Fn1723(m, b)
	a = m.M
	d = m.StepsLeft
	az = m.G1
	if az == 1 {
		s = i
		t = e
		u = g
		v = 2
		goto a
	}
	o = ay
	goto w
x:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(aB)
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	aC = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	if o == y {
		goto E
	}
F:
	goto y
E:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if aD == 0 {
		E = i
		goto c
	}
	goto F
z:
	z = 0
	aF = m.G1
	if aF == 2 {
		goto G
	}
	c = e
	p = o
H:
	aM = m.G1
	if aM == 2 {
		goto I
	}
	N = z
J:
	aT = m.G1
	if aT == 0 {
		goto K
	}
	q = z
	O = z
L:
	aV = m.G1
	if aV == 0 {
		goto M
	}
	C = p
N:
	aZ = m.G1
	R = 0
	if base.B2i32(aZ == R)|base.B2i32(N == R) != 0 {
		goto O
	}
P:
	a1 = m.G1
	if a1 == 0 {
		goto Q
	}
	S = C
R:
	a2 = m.G1
	if a2 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bd = m.G1
	if bd == 1 {
		s = i
		t = e
		u = o
		v = 3
		goto a
	}
	U = D
	goto A
G:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 8
	aJ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	aL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c = aK
	p = aL
	goto H
T:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = C
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	D = 0
	goto b
I:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	N = aS
	goto J
K:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	q = aU
	O = base.B2i32(p == 3082)
	goto L
M:
	if O|q&255 == 0 {
		S = p
		goto R
	}
	aW = base.B2i32(q&255 == 0)
	if q&255 == 0 {
		B = aW
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if P != 0 {
		B = P
		goto e
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = r
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(r)
	aX = *(*int32)(unsafe.Add(a, uint32(c)+328))
	Q = aX - 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = Q
	if Q == r {
		goto U
	}
	A = r
V:
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(A)
	B = A
e:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 7
	C = B
	goto N
U:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	A = aY
	goto V
O:
	m.StepsLeft = d - 1
	Fn1732(m, c, 7)
	a = m.M
	d = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto T
	}
	goto P
Q:
	D = 7
	goto b
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	D = S & a3
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	goto d
}
func Fn3049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, au, av, aw, ax, k, ay, az, aA, aB, aC, f, v, P, H, w int32
	var aD, aE, aF, aG, aH, aI, aJ, g, aK, aL, Q, e, aM, R, x, aN int32
	var aO, aP, aQ, aR, y, aS, aT, aU, aV, d, h, l, S, aW, aX, aY int32
	var aZ, a0, a1, a2, I, a3, i, a4, a5, T, U, V, z, A, a6, J int32
	var W, a7, X, a8, a9, ba, Y, bb, Z, B, C, bc, bd, K, be, aa int32
	var bf, bg, ab, ac, ad, ae, bh, bi, bj, bk, bl, bm, D, bn, bo, bp int32
	var af, bq, c, br, bs, E, bt, F, j, bu, ag, bv, bw, bx, by, n int32
	var o, bz, ah, bA, bB, bC, ai, L, N, bD, bE, G, bF, bG, bH, aj int32
	var ak, al, bI, am, bJ, bK, bL, bM, bN, bO, bP, an, bQ, bR, bS, bT int32
	var bU, bV, bW, ao, bX, bY, ap, aq, O, bZ, ar, b0, b1, b2, b3, b4 int32
	var b5, b6, as, b7, b8, b9, ca, cb, cc, cd, p, q, r, s, t, ce int32
	var cf, cg, ch, ci, cj, u, ck, cl, cm int32
	at = m.G1
	if at == 2 {
		goto e
	}
	f = l0
	v = l1
	P = l2
	H = l3
	w = l4
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	g = 0
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	e = P
j:
	aM = m.G1
	R = 0
	if base.B2i32(aM == R)|base.B2i32(g == R) != 0 {
		goto k
	}
	c = v
l:
	br = m.G1
	if br == 0 {
		goto m
	}
	E = H
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	F = E
	j = w
p:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	bw = m.G1
	if bw == 0 {
		goto s
	}
	n = f
	o = F
t:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	ai = n
	L = o
	N = j
x:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	G = ai
z:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	bH = m.G1
	if bH == 0 {
		goto C
	}
	aj = G
	ak = L
	al = N
D:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 4) != 0 {
		goto E
	}
F:
	cd = m.G1
	if cd == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f = ay
	v = az
	P = aA
	H = aB
	w = aC
	goto f
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = t
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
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
	g = aJ
	goto h
i:
	aL = m.G0
	Q = aL - 16
	m.G0 = Q
	e = Q
	goto j
k:
	x = 0
	aN = m.G1
	if aN == 2 {
		goto H
	}
	d = v
	h = 17964340
	l = x
	S = x
I:
	aW = m.G1
	if aW == 2 {
		goto J
	}
	I = x
K:
	a3 = m.G1
	if a3 != 0 {
		goto L
	}
	i = base.B2i32(d == 0)
M:
	a4 = m.G1
	if a4 == 0 {
		goto N
	}
	V = x
	z = l
	A = i
O:
	a6 = m.G1
	if a6 == 0 {
		goto P
	}
Q:
	a7 = m.G1
	X = 0
	if base.B2i32(a7 == X)|base.B2i32(I == X) != 0 {
		goto R
	}
S:
	a9 = m.G1
	if a9 == 0 {
		goto T
	}
U:
	ba = m.G1
	if ba == 0 {
		goto V
	}
	B = z
	C = A
b:
	bc = m.G1
	if bc == 0 {
		goto W
	}
	K = h
X:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(I == 1) != 0 {
		goto Y
	}
Z:
	bg = m.G1
	if bg == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bq = m.G1
	if bq == 1 {
		p = f
		q = v
		r = H
		s = w
		t = 0
		goto a
	}
	c = af
	goto l
H:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(y)+12))
	d = aS
	h = aT
	l = aV
	S = aU
	goto I
d:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ae
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ac
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	af = 0
	goto c
J:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	I = a2
	goto K
L:
	i = S
	goto M
N:
	if i != 0 {
		B = l
		C = i
		goto b
	}
	if d&3 != 0 {
		B = l
		C = i
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a5&31 != 12 {
		B = l
		C = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+16)))
	U = T & -2
	V = U
	z = T
	A = U
	goto O
P:
	J = V
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == J {
		goto U
	}
	W = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if W != 0 {
		J = W
		goto ab
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4019(m, A, h)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		ab = h
		ac = z
		ad = A
		ae = 0
		goto d
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Y = d + 20
	if z&1 != 0 {
		goto ac
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bb
ad:
	af = Z
	goto c
ac:
	Z = Y
	goto ad
W:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	K = bd
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4020(m, d, K)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bf = m.G1
	if bf == aa {
		ab = K
		ac = B
		ad = C
		ae = aa
		goto d
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+112))
	E = bs
	goto n
o:
	if E != 0 {
		ai = f
		L = E
		N = w
		goto x
	}
	F = e + 12
	j = e + 8
	goto p
q:
	m.StepsLeft = b - 1
	Fn3051(m, c, f, F, j)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bv = m.G1
	if bv == ag {
		p = f
		q = c
		r = F
		s = j
		t = ag
		goto a
	}
	goto r
s:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = by
	o = bx
	goto t
u:
	ah = 1
	m.StepsLeft = b - 1
	Fn3048(m, c, n, o, ah)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == ah {
		p = n
		q = c
		r = o
		s = j
		t = 2
		goto a
	}
	goto v
w:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if 2 <= uint32(bC) {
		aj = n
		ak = o
		al = j
		goto D
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return 2
y:
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	G = bE
	goto z
A:
	m.StepsLeft = b - 1
	Fn3993(m, G, 16846746, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		p = G
		q = c
		r = L
		s = N
		t = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	am = 0
	bJ = m.G1
	if bJ == 2 {
		goto ae
	}
	an = am
af:
	bQ = m.G1
	if bQ == 2 {
		goto ag
	}
	ao = am
ah:
	bX = m.G1
	if bX == 0 {
		goto ai
	}
	O = an
aj:
	bZ = m.G1
	ar = 0
	if base.B2i32(bZ == ar)|base.B2i32(ao == ar) != 0 {
		goto ak
	}
al:
	b1 = m.G1
	if b1 == 0 {
		goto am
	}
an:
	cc = m.G1
	if cc == 1 {
		p = aj
		q = c
		r = ak
		s = al
		t = 4
		goto a
	}
	goto F
ae:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	an = bP
	goto af
ao:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + as
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = O
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + as
	goto an
ag:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ao = bW
	goto ah
ai:
	bY = m.G0
	ap = bY - 16
	m.G0 = ap
	aq = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aq
	O = aq
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn8856(m, O, 2)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ao
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3196(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, H, I, J, K, L, h, N, O, P, Q, d, x, y, t, R int32
	var S, T, U, V, W, X, f, Y, z, Z, A, aa, i, e, ab, B int32
	var ac, ad, c, ae, C, af, ag, D, j, u, ah, E, ai, aj, F, k int32
	var l, ak, G, v, al, am, an, ao, w, ap, aq, ar, as, at, n, o int32
	var p, q, r, au, av, aw, ax, ay, az, s, aA, aB, aC int32
	_, _ = am, ar
	g = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	d = l0
	x = g
	y = g
	t = g
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	f = g
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	i = x
	e = y
g:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(f == B) != 0 {
		goto h
	}
	c = i
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	j = d
	u = t
k:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	k = j
	l = u
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	v = e
q:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	w = v
u:
	ap = m.G1
	if ap == 0 {
		goto v
	}
w:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(f == 3) != 0 {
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
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 16
	L = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = N
	x = Q
	y = O
	t = P
	goto c
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = r
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 16
	m.StepsLeft = b
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	f = X
	goto e
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z&8192 != 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = Z
B:
	aa = *(*int32)(unsafe.Add(a, _consts[31]))
	i = aa
	e = A
	goto g
A:
	A = int32(uint32(z)>>15) & 127
	goto B
h:
	m.StepsLeft = b - 1
	ac = Fn3063(m, i, e)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		n = d
		o = i
		p = e
		q = t
		r = 0
		goto a
	}
	c = ac
	goto i
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	af = base.B2i32(C&32 == 0)
	if C&32 == 0 {
		goto C
	}
	D = d + 12
D:
	j = D
	u = af
	goto k
C:
	ag = *(*int32)(unsafe.Add(a, uint32(d+20)))
	D = ag
	goto D
l:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, e, j, c)
	a = m.M
	b = m.StepsLeft
	E = 1
	ai = m.G1
	if ai == E {
		n = j
		o = c
		p = e
		q = u
		r = E
		goto a
	}
	goto m
n:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	k = F
	l = base.B2i32(F&8192 == 0)
	goto o
p:
	if l != 0 {
		w = e
		goto u
	}
	G = e << 15
	*(*int32)(unsafe.Add(a, uint32(c))) = G | k&-4161537
	v = G
	goto q
r:
	m.StepsLeft = b - 1
	am = Fn3139(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		n = k
		o = c
		p = v
		q = l
		r = 2
		goto a
	}
	goto s
t:
	m.StepsLeft = b
	return c
v:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = w
	goto w
x:
	m.StepsLeft = b - 1
	ar = Fn3139(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		n = k
		o = c
		p = w
		q = l
		r = 3
		goto a
	}
	goto y
z:
	m.StepsLeft = b
	return c
}
func Fn3391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, R, S, T, U, V, d, W, X, Y, Z, aa, ab, ac, v, e int32
	var n, w, H, I, x, ad, ae, af, ag, ah, ai, aj, h, ak, J, al int32
	var y, o, am, K, L, an, ao, c, ap, z, i, j, aq, ar, N, as int32
	var at, A, k, p, au, av, aw, ax, ay, B, az, aA, aB, aC, aD, aE int32
	var C, aF, aG, aH, D, l, E, aI, aJ, aK, aL, aM, aN, aO, O, aP int32
	var P, F, aQ, Q, aR, aS, aT, aU, aV, aW, aX, aY, G, aZ, a0, a1 int32
	var a2, a3, q, r, s, t, u, a4, a5, a6, a7, a8, a9, f, ba, bb int32
	var bc int32
	var bd int64
	g = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	v = l0
	e = l1
	n = l2
	w = g
	H = g
	I = g
	x = g
f:
	ad = m.G1
	if ad == 2 {
		goto g
	}
	h = g
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	y = H
	o = I
j:
	am = m.G1
	K = 0
	if base.B2i32(am == K)|base.B2i32(h == K) != 0 {
		goto k
	}
	c = y
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	i = w
	j = x
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
p:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
b:
	at = m.G1
	if at == 0 {
		goto r
	}
	k = e
	p = i
s:
	au = m.G1
	if au == 0 {
		goto t
	}
u:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
c:
	ax = m.G1
	if ax == 0 {
		goto w
	}
	B = k
x:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(h == 3) != 0 {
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
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 28
	V = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = W
	e = ac
	n = X
	w = Y
	H = Z
	I = aa
	x = ab
	goto f
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = u
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 28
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
	h = aj
	goto h
i:
	J = n + 4
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	y = J
	o = al
	goto j
k:
	L = 1
	m.StepsLeft = b - 1
	an = Fn4475(m, L, 16)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == L {
		q = e
		r = w
		s = y
		t = x
		u = 0
		goto a
	}
	c = an
	goto l
m:
	bd = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bd
	z = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = z
	j = base.B2i32(z == 0)
	goto n
o:
	if j != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn4467(m, o, i)
	a = m.M
	b = m.StepsLeft
	N = 1
	as = m.G1
	if as == N {
		q = e
		r = i
		s = c
		t = j
		u = N
		goto a
	}
	goto b
r:
	A = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	k = A
	p = base.B2i32(A == 0)
	goto s
t:
	if p != 0 {
		goto c
	}
	if k&3 != 0 {
		goto c
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn4467(m, o, k)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		q = k
		r = p
		s = c
		t = j
		u = 2
		goto a
	}
	goto c
w:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	B = ay
	goto x
y:
	aA = m.G1
	if aA == 2 {
		goto B
	}
	D = B
	l = v
	E = c
C:
	aI = m.G1
	if aI == 2 {
		goto D
	}
	O = 0
E:
	aP = m.G1
	if aP == 0 {
		goto F
	}
	F = l
G:
	aQ = m.G1
	Q = 0
	if base.B2i32(aQ == Q)|base.B2i32(O == Q) != 0 {
		goto H
	}
I:
	aS = m.G1
	if aS == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a2 = m.G1
	if a2 == 1 {
		q = B
		r = p
		s = c
		t = j
		u = 3
		goto a
	}
	goto z
B:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	aG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = aF
	l = aG
	E = aH
	goto C
J:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(G))) = D
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
	goto d
D:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = aO
	goto E
F:
	if 174 < uint32(l) {
		goto K
	}
	P = l
L:
	F = P
	goto G
K:
	P = int32(uint32(l) >> 4)
	goto L
H:
	m.StepsLeft = b - 1
	Fn7976(m, D, F, E)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto J
	}
	goto I
A:
	m.StepsLeft = b
	return 0
}
func Fn3396(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, an, b, B, p int32
	var q, C, r, ao, ap, aq, ar, as, at, au, s, av, aw, D, ax, t int32
	var i, ay, E, u, az, F, v, aA, aB, aC, aD, aE, G, aF, aG, H int32
	var I, aH, aI, aJ, aK, aL, aM, aN, J, aO, aP, K, aQ, k, l, aR int32
	var aS, L, n, aT, N, aU, aV, O, w, aW, aX, aY, aZ, a0, a1, a2 int32
	var P, a3, a4, a5, Q, a6, f, a7, a8, a9, R, ba, g, x, bb, S int32
	var bc, o, y, z, bd, be, T, bf, U, bg, bh, V, j, W, bi, X int32
	var A, bj, Y, Z, aa, ab, ac, bk, bl, bm, bn, bo, bp, h, bq, br int32
	var bs int32
	d = 0
	ad = m.G1
	if ad == 2 {
		goto g
	}
	b = l0
	B = d
	p = d
	q = d
	C = d
	r = d
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	s = d
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	t = B
	i = C
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	u = t
n:
	az = m.G1
	F = 0
	if base.B2i32(az == F)|base.B2i32(s == F) != 0 {
		goto o
	}
	f = u
p:
	a7 = m.G1
	if a7 == 0 {
		goto q
	}
	g = p
	x = q
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	o = f
	y = x
	z = r
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
	U = o
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	V = g
x:
	j = V
a:
	if j != 0 {
		goto y
	}
	W = b + 16
z:
	bi = m.G1
	if bi != 0 {
		goto A
	}
	X = W
B:
	A = X
b:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(e)+20))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = ai
	B = an
	p = aj
	q = al
	C = ak
	r = am
	goto h
c:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ac
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ab
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 24
	m.StepsLeft = c
	return 0
i:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	s = au
	goto j
k:
	aw = m.G0
	D = aw - 16
	m.G0 = D
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	t = base.B2i32(ax&1 == 0)
	i = D
	goto l
m:
	if t == 0 {
		goto D
	}
E:
	A = b + 16
	goto b
F:
	u = E
	goto n
D:
	E = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if E != 0 {
		goto F
	}
	goto E
o:
	v = 0
	aA = m.G1
	if aA == 2 {
		goto G
	}
	H = v
	I = v
H:
	aH = m.G1
	if aH == 2 {
		goto I
	}
	J = v
J:
	aO = m.G1
	if aO == 0 {
		goto K
	}
	k = H
	l = I
L:
	aR = m.G1
	if aR == 0 {
		goto M
	}
	n = k
N:
	aT = m.G1
	N = 0
	if base.B2i32(aT == N)|base.B2i32(J == N) != 0 {
		goto O
	}
	O = n
P:
	w = O
d:
	aW = m.G1
	if aW == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = m.G1
	if a6 == 1 {
		Y = u
		Z = p
		aa = q
		ab = r
		ac = 0
		goto c
	}
	f = Q
	goto p
G:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 8
	aE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	aG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = aF
	I = aG
	goto H
R:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	Q = 0
	goto e
I:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	J = aN
	goto J
K:
	aP = m.G0
	K = aP - 16
	m.G0 = K
	aQ = *(*int32)(unsafe.Add(a, _consts[32]))
	k = aQ
	l = K
	goto L
M:
	if k == 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, _consts[33]))
	if aS == 0 {
		w = k
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	n = L
	goto N
S:
	w = 18709248
	goto d
O:
	m.StepsLeft = c - 1
	aU = Fn8865(m, n)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto R
	}
	O = aU
	goto P
Q:
	m.G0 = l + 16
	Q = w
	goto e
q:
	if f == 0 {
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if a8 != 0 {
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if a9 == 0 {
		A = b + 16
		goto b
	}
f:
	R = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	g = R
	x = base.B2i32(ba&1 == R)
	goto r
s:
	if x != 0 {
		j = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if S == 0 {
		j = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	o = bc
	y = S
	z = i + 12
	goto t
u:
	m.StepsLeft = c - 1
	be = Fn7464(m, y, o, z)
	a = m.M
	c = m.StepsLeft
	T = 1
	bf = m.G1
	if bf == T {
		Y = o
		Z = g
		aa = y
		ab = z
		ac = T
		goto c
	}
	U = be
	goto v
w:
	if U == 0 {
		j = g
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = bh
	goto x
y:
	W = j
	goto z
A:
	X = b
	goto B
C:
	m.G0 = i + 16
	m.StepsLeft = c
	return A
}
func Fn3506(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, a6, a7, a8, a9, ba, w, bb, bc, bd, be, c, h, aE, aF, bf int32
	var bg, bh, bi, bj, bk, bl, q, bm, bn, af, r, x, bo, aG, aH, ag int32
	var bp, aI, ah, bq, br, bs, bt, bu, y, bv, bw, bx, by, d, i, aJ int32
	var aK, bz, bA, bB, bC, bD, bE, bF, s, bG, bH, ai, z, A, bI, aL int32
	var aM, aN, aj, bJ, aO, bK, bL, ak, bM, f, B, bN, t, bO, bP, C int32
	var bQ, al, bR, bS, am, bT, k, bU, bV, bW, an, bX, bY, bZ, aP, ao int32
	var b0, D, E, F, G, b1, b2, b3, b4, b5, b6, H, b7, b8, b9, aQ int32
	var ca, ap, cb, l, aR, cc, cd, o, ce, cf, cg, aS, ch, aq, ci, I int32
	var cj, ar, ck, cl, cm, cn, co, J, cp, cq, cr, cs, e, j, aT, aU int32
	var ct, cu, cv, cw, cx, cy, cz, u, cA, cB, as, K, L, cC, aV, aW int32
	var aX, at, cD, aY, cE, cF, au, cG, g, N, cH, v, cI, cJ, O, cK int32
	var av, cL, cM, aw, cN, n, cO, cP, cQ, ax, cR, cS, cT, aZ, ay, cU int32
	var P, Q, R, S, cV, cW, cX, cY, cZ, c0, T, c1, c2, c3, a0, c4 int32
	var az, c5, p, U, c6, aA, c7, c8, c9, da, db, dc, V, dd, de, df int32
	var dg, W, aB, aC, aD, dh, di, dj, dk, dl, dm, dn, do, a1, a2, dp int32
	var dq, a3, dr, ds, dt, du, dv, dw, dx, X, dy, dz, dA, a4, dB, a5 int32
	var Y, dC, Z, aa, ab, ac, dD, dE, dF, dG, dH, dI, ad, dJ, dK, dL int32
	ae = 0
	a6 = m.G1
	if a6 == 2 {
		goto o
	}
	c = l0
	h = l1
	aE = ae
	aF = ae
p:
	bf = m.G1
	if bf == 2 {
		goto q
	}
	q = ae
r:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	r = aE
	x = aF
t:
	bo = m.G1
	if bo|r == 0 {
		goto u
	}
	ag = r
v:
	bp = m.G1
	aI = 0
	if base.B2i32(bp == aI)|base.B2i32(q == aI) != 0 {
		goto w
	}
	ap = c
x:
	cb = m.G1
	if cb == 0 {
		Y = ap
		goto d
	}
	l = ap
	aR = ag
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	o = aR
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
C:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(q == 1) != 0 {
		goto D
	}
	aq = l
E:
	ci = m.G1
	if ci == 0 {
		Y = aq
		goto d
	}
	I = aq
F:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(q == 2) != 0 {
		goto G
	}
	az = I
H:
	c5 = m.G1
	if c5 == 0 {
		Y = az
		goto d
	}
	p = az
	U = o
e:
	c6 = m.G1
	if c6 != 0 {
		goto I
	}
	aA = x + 12
J:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(q == 3) != 0 {
		goto K
	}
	a5 = p
L:
	Y = a5
d:
	dC = m.G1
	if dC == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	be = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = bb
	h = be
	aE = bc
	aF = bd
	goto p
a:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = ac
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = x
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 16
	m.StepsLeft = b
	return 0
q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	q = bl
	goto r
s:
	bn = m.G0
	af = bn - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = h
	r = c & 1
	x = af
	goto t
u:
	if c == 0 {
		p = c
		U = r
		goto e
	}
	if c&2 != 0 {
		p = c
		U = r
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = base.B2i32(aG&31 != 10)
	if aG&31 != 10 {
		l = c
		aR = aH
		goto y
	}
	ag = aH
	goto v
w:
	ah = 0
	bq = m.G1
	if bq == 2 {
		goto N
	}
	d = c
	i = h
	aJ = ah
	aK = ah
O:
	bz = m.G1
	if bz == 2 {
		goto P
	}
	s = ah
Q:
	bG = m.G1
	if bG == 0 {
		goto R
	}
	z = aJ
	A = aK
S:
	bI = m.G1
	if bI == 0 {
		goto T
	}
	aj = z
U:
	bJ = m.G1
	aO = 0
	if base.B2i32(bJ == aO)|base.B2i32(s == aO) != 0 {
		goto V
	}
	ak = i
W:
	bM = m.G1
	if bM == 0 {
		ao = ak
		goto j
	}
	f = ak
	B = aj
f:
	bN = m.G1
	if bN != 0 {
		goto X
	}
	t = base.B2i32(f == 0)
Y:
	bO = m.G1
	if bO == 0 {
		goto Z
	}
	C = f
aa:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(s == 1) != 0 {
		goto ab
	}
	am = C
ac:
	bT = m.G1
	if bT == 0 {
		ao = am
		goto j
	}
	k = am
g:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(s == 2) != 0 {
		goto ad
	}
	an = d
ae:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(s == 3) != 0 {
		goto af
	}
	aP = k
ag:
	ao = aP
j:
	b0 = m.G1
	if b0 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ca = m.G1
	if ca == 1 {
		Z = c
		aa = h
		ab = ag
		ac = 0
		goto a
	}
	ap = aQ
	goto x
N:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(y)+12))
	by = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = bv
	i = by
	aJ = bw
	aK = bx
	goto O
b:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = G
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = A
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	aQ = 0
	goto k
P:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	s = bF
	goto Q
R:
	bH = m.G0
	ai = bH - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = i
	z = base.B2i32(d == 0)
	A = ai
	goto S
T:
	if z != 0 {
		f = i
		B = z
		goto f
	}
	aL = d & 3
	if aL != 0 {
		f = i
		B = aL
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = base.B2i32(aM&31 != 14)
	if aM&31 != 14 {
		f = i
		B = aN
		goto f
	}
	aj = aN
	goto U
V:
	m.StepsLeft = b - 1
	bK = Fn3505(m, d, i)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		D = d
		E = i
		F = aj
		G = 0
		goto b
	}
	ak = bK
	goto W
X:
	t = B
	goto Y
Z:
	if t != 0 {
		k = f
		goto g
	}
	if f&3 != 0 {
		k = f
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if bP&31 != 4 {
		k = f
		goto g
	}
	C = A + 12
	goto aa
ab:
	al = 1
	m.StepsLeft = b - 1
	bR = Fn8712(m, d, 3729, al, C)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == al {
		D = d
		E = C
		F = t
		G = al
		goto b
	}
	am = bR
	goto ac
ad:
	m.StepsLeft = b - 1
	bV = Fn6092(m, d, 15, 16851886, 16832083)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		D = d
		E = k
		F = t
		G = 2
		goto b
	}
	an = bV
	goto ae
af:
	m.StepsLeft = b - 1
	bY = Fn6879(m, an, k)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		D = an
		E = k
		F = t
		G = 3
		goto b
	}
	aP = bY
	goto ag
ah:
	m.G0 = A + 16
	aQ = ao
	goto k
z:
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	o = cd&31 - 4
	goto A
B:
	switch o {
	case 0:
	default:
		p = l
		U = o
		goto e
	case 11:
		I = l
		goto F
	}
	goto C
D:
	m.StepsLeft = b - 1
	cg = Fn5894(m, l, h)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ch = m.G1
	if ch == aS {
		Z = l
		aa = h
		ab = o
		ac = aS
		goto a
	}
	aq = cg
	goto E
G:
	ar = 0
	ck = m.G1
	if ck == 2 {
		goto ai
	}
	e = I
	j = h
	aT = ar
	aU = ar
aj:
	ct = m.G1
	if ct == 2 {
		goto ak
	}
	u = ar
al:
	cA = m.G1
	if cA == 0 {
		goto am
	}
	K = aT
	L = aU
an:
	cC = m.G1
	if cC == 0 {
		goto ao
	}
	at = K
ap:
	cD = m.G1
	aY = 0
	if base.B2i32(cD == aY)|base.B2i32(u == aY) != 0 {
		goto aq
	}
	au = j
ar:
	cG = m.G1
	if cG == 0 {
		ay = au
		goto l
	}
	g = au
	N = at
h:
	cH = m.G1
	if cH != 0 {
		goto as
	}
	v = base.B2i32(g == 0)
at:
	cI = m.G1
	if cI == 0 {
		goto au
	}
	O = g
av:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(u == 1) != 0 {
		goto aw
	}
	aw = O
ax:
	cN = m.G1
	if cN == 0 {
		ay = aw
		goto l
	}
	n = aw
i:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(u == 2) != 0 {
		goto ay
	}
	ax = e
az:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(u == 3) != 0 {
		goto aA
	}
	aZ = n
aB:
	ay = aZ
l:
	cU = m.G1
	if cU == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c4 = m.G1
	if c4 == 1 {
		Z = I
		aa = h
		ab = o
		ac = 2
		goto a
	}
	az = a0
	goto H
ai:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(J)))
	cq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e = cp
	j = cs
	aT = cq
	aU = cr
	goto aj
c:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = S
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(T))) = P
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = L
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	a0 = 0
	goto m
ak:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	u = cz
	goto al
am:
	cB = m.G0
	as = cB - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = j
	K = base.B2i32(e == 0)
	L = as
	goto an
ao:
	if K != 0 {
		g = j
		N = K
		goto h
	}
	aV = e & 3
	if aV != 0 {
		g = j
		N = aV
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = base.B2i32(aW&31 != 14)
	if aW&31 != 14 {
		g = j
		N = aX
		goto h
	}
	at = aX
	goto ap
aq:
	m.StepsLeft = b - 1
	cE = Fn3505(m, e, j)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		P = e
		Q = j
		R = at
		S = 0
		goto c
	}
	au = cE
	goto ar
as:
	v = N
	goto at
au:
	if v != 0 {
		n = g
		goto i
	}
	if g&3 != 0 {
		n = g
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if cJ&31 != 4 {
		n = g
		goto i
	}
	O = L + 12
	goto av
aw:
	av = 1
	m.StepsLeft = b - 1
	cL = Fn8712(m, e, 3729, av, O)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == av {
		P = e
		Q = O
		R = v
		S = av
		goto c
	}
	aw = cL
	goto ax
ay:
	m.StepsLeft = b - 1
	cP = Fn6092(m, e, 15, 16851886, 16832083)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		P = e
		Q = n
		R = v
		S = 2
		goto c
	}
	ax = cP
	goto az
aA:
	m.StepsLeft = b - 1
	cS = Fn6879(m, ax, n)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		P = ax
		Q = n
		R = v
		S = 3
		goto c
	}
	aZ = cS
	goto aB
aC:
	m.G0 = L + 16
	a0 = ay
	goto m
I:
	aA = h
	goto J
K:
	c8 = m.G1
	if c8 == 2 {
		goto aD
	}
	W = p
	aB = 3745
	aC = 1
	aD = aA
aE:
	dh = m.G1
	di = m.G1
	if di == 2 {
		goto aF
	}
	a1 = 0
aG:
	if base.B2i32(dh == 0)|base.B2i32(a1 == 0) != 0 {
		goto aH
	}
	a3 = W
aI:
	dr = m.G1
	if dr == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dB = m.G1
	if dB == 1 {
		Z = p
		aa = aA
		ab = U
		ac = 3
		goto a
	}
	a5 = a4
	goto L
aD:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 16
	dc = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	de = *(*int32)(unsafe.Add(a, uint32(V)+4))
	df = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = dd
	aB = de
	aC = df
	aD = dg
	goto aE
aK:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aD
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	a4 = 0
	goto n
aF:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	a1 = do
	goto aG
aH:
	a2 = 1
	m.StepsLeft = b - 1
	dp = Fn8649(m, W, aB, aC, aD, a2)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == a2 {
		goto aK
	}
	a3 = dp
	goto aI
aJ:
	a4 = a3
	goto n
M:
	m.G0 = x + 16
	m.StepsLeft = b
	return Y
}
func Fn3555(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aw, ax, ay, az, aA, p, aB, aC, aD, aE, c, e, ad, ae, aF int32
	var aG, aH, aI, aJ, aK, aL, k, aM, aN, L, l, q, aO, af, ag, N int32
	var aP, ah, O, aQ, aR, aS, aT, aU, n, aV, aW, aX, aY, f, r, ai int32
	var aj, aZ, a0, a1, a2, a3, a4, a5, s, a6, a7, ak, P, t, a8, u int32
	var a9, v, ba, al, bb, bc, am, bd, w, x, be, bf, an, bg, d, bh int32
	var bi, bj, bk, g, bl, Q, R, S, T, bm, bn, bo, bp, bq, br, o int32
	var bs, bt, bu, ao, bv, U, bw, h, ap, bx, by, i, bz, bA, bB, aq int32
	var bC, V, bD, y, bE, bF, bG, W, bH, j, z, bI, X, bJ, bK, bL int32
	var bM, bN, bO, A, bP, bQ, bR, bS, B, Y, Z, aa, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, ar, as, b1, b2, at, b3, b4, b5, b6, b7, b8, b9 int32
	var C, ca, cb, cc, au, cd, av, D, ce, E, F, G, H, cf, cg, ch int32
	var ci, cj, ck, I, cl, cm, cn int32
	var co, ab, cp, J, ac float64
	K = 0
	aw = m.G1
	if aw == 2 {
		goto h
	}
	c = l0
	e = l1
	ad = K
	ae = K
i:
	aF = m.G1
	if aF == 2 {
		goto j
	}
	k = K
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	l = ad
	q = ae
m:
	aO = m.G1
	if aO|l == 0 {
		goto n
	}
	N = l
o:
	aP = m.G1
	ah = 0
	if base.B2i32(aP == ah)|base.B2i32(k == ah) != 0 {
		goto p
	}
	U = c
q:
	bw = m.G1
	if bw == 0 {
		D = U
		goto c
	}
	h = U
	ap = N
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	i = ap
t:
	bz = m.G1
	if bz == 0 {
		goto u
	}
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	V = h
x:
	bD = m.G1
	if bD == 0 {
		D = V
		goto c
	}
	y = V
y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	W = y
A:
	bH = m.G1
	if bH == 0 {
		D = W
		goto c
	}
	j = W
	z = i
d:
	bI = m.G1
	if bI != 0 {
		goto B
	}
	X = q + 12
C:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
	av = j
E:
	D = av
c:
	ce = m.G1
	if ce == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aB
	e = aE
	ad = aC
	ae = aD
	goto i
b:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = H
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = q
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	m.StepsLeft = b
	return 0
j:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	k = aL
	goto k
l:
	aN = m.G0
	L = aN - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = e
	l = c & 1
	q = L
	goto m
n:
	if c == 0 {
		j = c
		z = l
		goto d
	}
	if c&2 != 0 {
		j = c
		z = l
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = base.B2i32(af&31 != 10)
	if af&31 != 10 {
		h = c
		ap = ag
		goto r
	}
	N = ag
	goto o
p:
	O = 0
	aQ = m.G1
	if aQ == 2 {
		goto G
	}
	f = c
	r = e
	ai = O
	aj = O
	ab = float64(0)
H:
	aZ = m.G1
	if aZ == 2 {
		goto I
	}
	s = O
J:
	a6 = m.G1
	if a6 == 0 {
		goto K
	}
	P = ai
	t = aj
L:
	a8 = m.G1
	if a8|P == 0 {
		goto M
	}
	v = P
N:
	ba = m.G1
	al = 0
	if base.B2i32(ba == al)|base.B2i32(s == al) != 0 {
		goto O
	}
	J = ab
P:
	bc = m.G1
	if bc == 0 {
		goto Q
	}
	w = f
	x = r
R:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(s == 1) != 0 {
		goto S
	}
	d = v
T:
	bh = m.G1
	if bh == 0 {
		goto U
	}
V:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(s == 2) != 0 {
		goto W
	}
X:
	g = d
a:
	bl = m.G1
	if bl == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = m.G1
	if bv == 1 {
		E = c
		F = e
		G = N
		H = 0
		goto b
	}
	U = ao
	goto q
G:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	co = *(*float64)(unsafe.Add(a, uint32(n)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = aV
	r = aY
	ai = aW
	aj = aX
	ab = co
	goto H
e:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = T
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = ac
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 24
	ao = 0
	goto f
I:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	s = a5
	goto J
K:
	a7 = m.G0
	ak = a7 - 16
	m.G0 = ak
	P = f & 1
	t = ak
	goto L
M:
	u = 2
	if f == 0 {
		g = u
		goto a
	}
	if f&2 != 0 {
		g = u
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9&31 != 10 {
		g = u
		goto a
	}
	v = u
	goto N
O:
	m.StepsLeft = b - 1
	cp = Fn5942(m, f, r)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		Q = f
		R = r
		S = v
		ac = ab
		T = 0
		goto e
	}
	J = cp
	goto P
Q:
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = am
	bd = *(*int32)(unsafe.Add(a, _consts[34]))
	w = am
	x = bd
	goto R
S:
	m.StepsLeft = b - 1
	bf = Fn4462(m, w, x, 4, 20)
	a = m.M
	b = m.StepsLeft
	an = 1
	bg = m.G1
	if bg == an {
		Q = w
		R = x
		S = v
		ac = J
		T = an
		goto e
	}
	d = bf
	goto T
U:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = J
	if d == 0 {
		g = d
		goto a
	}
	if d&3 != 0 {
		g = d
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bi&8 != 0 {
		g = d
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		Q = w
		R = x
		S = d
		ac = J
		T = 2
		goto e
	}
	goto X
Y:
	m.G0 = t + 16
	ao = g
	goto f
s:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	i = by&31 - 4
	goto t
u:
	switch i {
	case 0:
	default:
		j = h
		z = i
		goto d
	case 11:
		y = h
		goto y
	}
	goto v
w:
	m.StepsLeft = b - 1
	bB = Fn5894(m, h, e)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bC = m.G1
	if bC == aq {
		E = h
		F = e
		G = i
		H = aq
		goto b
	}
	V = bB
	goto x
z:
	m.StepsLeft = b - 1
	bF = Fn6881(m, y, e)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		E = y
		F = e
		G = i
		H = 2
		goto b
	}
	W = bF
	goto A
B:
	X = e
	goto C
D:
	bK = m.G1
	if bK == 2 {
		goto Z
	}
	B = j
	Y = 3729
	Z = 1
	aa = X
aa:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto ab
	}
	ar = 0
ac:
	if base.B2i32(bT == 0)|base.B2i32(ar == 0) != 0 {
		goto ad
	}
	at = B
ae:
	b3 = m.G1
	if b3 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cd = m.G1
	if cd == 1 {
		E = j
		F = X
		G = z
		H = 3
		goto b
	}
	av = au
	goto E
Z:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bP
	Y = bQ
	Z = bR
	aa = bS
	goto aa
ag:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aa
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	au = 0
	goto g
ab:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ar = b0
	goto ac
ad:
	as = 1
	m.StepsLeft = b - 1
	b1 = Fn8649(m, B, Y, Z, aa, as)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == as {
		goto ag
	}
	at = b1
	goto ae
af:
	au = at
	goto g
F:
	m.G0 = q + 16
	m.StepsLeft = b
	return D
}
func Fn3610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, K, L, N, O, P, e, Q, R, S, T, U, V, W, c, g int32
	var o, d, y, z, A, X, Y, Z, aa, ab, ac, ad, q, ae, r, i int32
	var af, ag, s, ah, ai, B, aj, p, j, k, ak, C, al, am, l, an int32
	var t, ao, u, v, ap, aq, D, ar, w, as, x, E, F, at, G, h int32
	var au, H, I, J, av, aw, ax, ay, az, aA, f, aB, aC, aD int32
	n = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	c = l0
	g = l1
	o = l2
	d = l3
	y = n
	z = n
	A = n
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	q = n
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	r = y
	i = z
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	s = r
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	p = s
	j = i
	k = A
m:
	ak = m.G1
	C = 0
	if base.B2i32(ak == C)|base.B2i32(q == C) != 0 {
		goto n
	}
	l = p
o:
	an = m.G1
	if an == 0 {
		goto p
	}
	u = l
	v = k
q:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	w = c
s:
	as = m.G1
	if base.B2i32(as == 0)&base.B2i32(127 < uint32(w)) != 0 {
		h = j
		goto a
	}
	x = w
	E = u
	F = j
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	G = F
v:
	h = G
a:
	au = m.G1
	if au == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 28
	P = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = *(*int32)(unsafe.Add(a, uint32(e)+20))
	V = *(*int32)(unsafe.Add(a, uint32(e)+24))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = Q
	g = W
	o = R
	d = S
	y = T
	z = U
	A = V
	goto e
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = J
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 28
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
	q = ad
	goto g
h:
	r = base.B2i32(uint32(g) <= uint32(c))
	i = -1
	goto i
j:
	if r != 0 {
		h = i
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	s = base.B2i32(ag != 1)
	goto k
l:
	if s != 0 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	if ai&1 != 0 {
		goto c
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if B < 0 {
		h = i
		goto a
	}
	x = B
	E = 1
	F = i
	goto t
c:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	p = aj
	j = -1
	k = g - c
	goto m
n:
	m.StepsLeft = b - 1
	al = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, c, g, d)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		H = p
		I = k
		J = 0
		goto b
	}
	l = al
	goto o
p:
	if k < l {
		goto x
	}
	t = l
y:
	if t <= 0 {
		h = j
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+20)))
	u = t
	v = ao
	goto q
x:
	t = l ^ -1 + k
	goto y
r:
	m.StepsLeft = b - 1
	aq = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, c, g, d)
	a = m.M
	b = m.StepsLeft
	D = 1
	ar = m.G1
	if ar == D {
		H = u
		I = v
		J = D
		goto b
	}
	w = aq
	goto s
u:
	if o == 0 {
		h = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	G = x
	goto v
w:
	m.StepsLeft = b
	return h
}
func Fn3661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bn, bo, bp, bq, br, R, bs, bt, bu, B, S, C, bv, bw, bx, by int32
	var bz, bA, bB, e, bC, bD, aI, T, aJ, bE, bF, bG, U, aK, bH, aL int32
	var bI, bJ, D, aM, aN, bK, aO, E, V, bL, aP, n, bM, bN, bO, bP int32
	var bQ, f, bR, bS, bT, bU, bV, bW, F, W, X, Y, Z, aQ, bX, bY int32
	var bZ, b0, b1, b2, b3, aR, b4, b5, aa, b6, aS, b7, b8, aT, b9, ca int32
	var cb, cc, cd, ce, cf, g, cg, ch, ci, aU, cj, ab, ck, h, o, cl int32
	var aV, aW, cm, aX, ac, aY, cn, co, ad, ae, cp, p, cq, cr, cs, ct int32
	var cu, q, cv, cw, cx, cy, cz, r, i, aZ, a0, af, cA, cB, cC, cD int32
	var cE, cF, cG, G, cH, cI, a1, cJ, cK, ag, c, cL, H, cM, a2, cN int32
	var cO, I, cP, cQ, J, cR, cS, a3, cT, ah, cU, cV, cW, ai, aj, ak int32
	var cX, a4, cY, cZ, c0, al, am, an, ao, ap, c1, c2, c3, c4, c5, c6 int32
	var s, c7, c8, c9, a5, da, j, t, db, a6, aq, dc, dd, de, df, dg int32
	var K, dh, di, dj, dk, ar, as, at, au, dl, dm, dn, do, dp, dq, dr int32
	var ds, a7, a8, dt, du, u, dv, dw, dx, dy, dz, dA, dB, L, dC, dD int32
	var dE, a9, dF, v, dG, N, dH, dI, dJ, dK, dL, k, dM, dN, dO, dP int32
	var dQ, dR, av, O, aw, w, ax, ba, dS, dT, dU, dV, dW, dX, dY, ay int32
	var dZ, d0, d, az, P, aA, x, d1, bb, aB, d2, bc, bd, d3, d4, aC int32
	var d5, be, aD, aE, d6, d7, bf, d8, bg, d9, bh, bi, bj, bk, ea, eb int32
	var ec, ed, ee, ef, l, eg, eh, ei, bl, ej, bm, ek, el, Q, aF, em int32
	var aG, en, eo, y, z, A, ep, eq, er, es, et, eu, aH, ev, ew, ex int32
	_ = cY
	bn = m.G1
	if bn == 2 {
		goto k
	}
	B = l0
	S = l1
	C = l2
l:
	bv = m.G1
	if bv == 2 {
		goto m
	}
	e = 0
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	E = B
	V = S
p:
	bL = m.G1
	aP = 0
	if base.B2i32(bL == aP)|base.B2i32(e == aP) != 0 {
		goto q
	}
	ab = E
r:
	ck = m.G1
	if ck == 0 {
		goto s
	}
	h = ab
	o = V
t:
	cl = m.G1
	if cl == 0 {
		goto u
	}
	ad = h
	ae = o
v:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	j = ad
	t = ae
c:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
	v = t
z:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	bm = j
B:
	ek = m.G1
	if ek == 0 {
		goto C
	}
	Q = bm
	aF = v
d:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
E:
	eo = m.G1
	if eo == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 12
	br = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	bt = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(R)+8))
	B = bs
	S = bt
	C = bu
	goto l
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = A
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = y
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = C
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	m.StepsLeft = b
	return 0
m:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	e = bB
	goto n
o:
	if B != 0 {
		h = B
		o = S
		goto t
	}
	bD = m.G0
	aI = 16
	T = bD - aI
	m.G0 = T
	aJ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aJ
	bE = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	bF = Fn8588(m, bE)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + aI
	if bF != 0 {
		goto G
	}
	bG = m.G0
	U = bG - 16
	m.G0 = U
	aK = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aK
	bH = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	m.StepsLeft = b - 1
	aL = Fn8605(m, bH)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto H
	}
	D = 0
I:
	m.G0 = U + 16
	aM = 0
	aN = base.B2i32(D&1 == aM)
	if aN == aM {
		goto J
	}
	m.StepsLeft = b - 1
	bK = Fn7945(m, D)
	a = m.M
	b = m.StepsLeft
	aO = bK
K:
	E = aO
	V = aN
	goto p
G:
	j = 1984
	t = 2
	goto c
H:
	bI = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+32)))
	D = bJ
	goto I
J:
	aO = D<<8 | 14
	goto K
q:
	n = 0
	bM = m.G1
	if bM == 2 {
		goto L
	}
	F = C
	W = E
	X = n
	Y = n
	Z = n
	aQ = n
M:
	bX = m.G1
	if bX == 2 {
		goto N
	}
	aR = n
O:
	b4 = m.G1
	if b4 == 0 {
		goto P
	}
	aa = aQ
Q:
	b6 = m.G1
	aS = 0
	if base.B2i32(b6 == aS)|base.B2i32(aR == aS) != 0 {
		goto R
	}
	aT = F
S:
	b9 = m.G1
	if b9 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cj = m.G1
	if cj == 1 {
		y = E
		z = V
		A = 0
		goto a
	}
	ab = aU
	goto r
L:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	F = bR
	W = bS
	X = bT
	Y = bU
	Z = bV
	aQ = bW
	goto M
U:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aa
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 24
	aU = 0
	goto e
N:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aR = b3
	goto O
P:
	m.StepsLeft = b - 1
	b5 = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	aa = b5
	goto Q
R:
	m.StepsLeft = b - 1
	b7 = Fn3843(m, F, W, X, Y, Z, aa)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto U
	}
	aT = b7
	goto S
T:
	aU = aT
	goto e
s:
	m.StepsLeft = b
	return ab
u:
	if h <= 0 {
		Q = h
		aF = o
		goto d
	}
	if h != 1 {
		Q = h
		aF = o
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = 1985
	cm = m.G0
	aX = 16
	ac = cm - aX
	m.G0 = ac
	aY = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aY
	cn = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	m.StepsLeft = b - 1
	co = Fn8588(m, cn)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aX
	if base.B2i32(co != 0) == 0 {
		j = aW
		t = aV
		goto c
	}
	ad = aW
	ae = aV
	goto v
w:
	p = 0
	cq = m.G1
	if cq == 2 {
		goto V
	}
	r = 16898753
	i = p
	aZ = p
	a0 = p
	af = p
W:
	cA = m.G1
	if cA == 2 {
		goto X
	}
	G = p
Y:
	cH = m.G1
	if cH == 0 {
		goto Z
	}
	ag = aZ
	c = a0
aa:
	cL = m.G1
	if cL == 0 {
		goto ab
	}
	H = ag
ac:
	cM = m.G1
	a2 = 0
	if base.B2i32(cM == a2)|base.B2i32(G == a2) != 0 {
		goto ad
	}
	I = H
ae:
	cP = m.G1
	if cP == 0 {
		goto af
	}
	J = af
ag:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(G == 1) != 0 {
		goto ah
	}
	ah = i
ai:
	cU = m.G1
	if cU == 0 {
		goto aj
	}
	ai = r
	aj = ah
	ak = I
ak:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(G == 2) != 0 {
		goto al
	}
f:
	c0 = m.G1
	if c0 == 0 {
		goto am
	}
g:
	a5 = 1
	da = m.G1
	if da == a5 {
		y = ad
		z = ae
		A = a5
		goto a
	}
	goto x
V:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 20
	cu = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	cw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = cv
	i = cz
	aZ = cw
	a0 = cx
	af = cy
	goto W
b:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ap
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ao
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 20
	goto g
X:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	G = cG
	goto Y
Z:
	cI = m.G0
	a1 = cI - 16
	m.G0 = a1
	m.StepsLeft = b - 1
	cJ = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ag = base.B2i32(cK == 2)
	c = a1
	goto aa
ab:
	if ag != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	H = c + 8
	goto ac
ad:
	m.StepsLeft = b - 1
	cN = Fn8830(m, H)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		al = r
		am = i
		an = H
		ao = af
		ap = 0
		goto b
	}
	I = cN
	goto ae
af:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = cQ
	goto ag
ah:
	m.StepsLeft = b - 1
	cS = Fn4000(m, 0, I, J, r, i)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cT = m.G1
	if cT == a3 {
		al = r
		am = i
		an = I
		ao = J
		ap = a3
		goto b
	}
	ah = cS
	goto ai
aj:
	cV = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	cW = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = cV
	aj = cW
	ak = c + 12
	goto ak
al:
	a4 = 1
	m.StepsLeft = b - 1
	cY = Fn8712(m, ai, aj, a4, ak)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == a4 {
		al = ai
		am = aj
		an = ak
		ao = J
		ap = 2
		goto b
	}
	goto f
am:
	m.G0 = c + 16
	goto g
y:
	a6 = 2
	aq = 0
	dc = m.G1
	if dc == a6 {
		goto an
	}
	ar = a6
	as = t
	at = aq
	au = aq
ao:
	dl = m.G1
	dm = m.G1
	if dm == 2 {
		goto ap
	}
	a7 = aq
aq:
	if base.B2i32(dl == 0)|base.B2i32(a7 == 0) != 0 {
		goto ar
	}
	u = au
as:
	dv = m.G1
	if dv == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dF = m.G1
	if dF == 1 {
		y = j
		z = t
		A = 2
		goto a
	}
	v = a9
	goto z
an:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 16
	dg = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(K)))
	di = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ar = dh
	as = di
	at = dj
	au = dk
	goto ao
au:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = a8
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ar
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = au
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 16
	a9 = 0
	goto h
ap:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	a7 = ds
	goto aq
ar:
	a8 = 0
	m.StepsLeft = b - 1
	dt = Fn4463(m, a8, 20506, 16)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto au
	}
	u = dt
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = at
	*(*int32)(unsafe.Add(a, uint32(u+8))) = as
	*(*int32)(unsafe.Add(a, uint32(u+4))) = ar
	a9 = u
	goto h
A:
	N = 0
	dH = m.G1
	if dH == 2 {
		goto av
	}
	av = C
	O = 3169
	aw = N
	w = j
	ax = v
	ba = N
aw:
	dS = m.G1
	if dS == 2 {
		goto ax
	}
	ay = N
ay:
	dZ = m.G1
	if dZ == 0 {
		goto az
	}
	P = av
	aA = aw
	x = ba
aA:
	d1 = m.G1
	if P != 0 {
		goto aB
	}
	bb = 1
aC:
	aB = 0
	d2 = m.G1
	if base.B2i32(d2 == aB)|base.B2i32(ay == aB) != 0 {
		goto aD
	}
	bc = aB
aE:
	if bc != 0 {
		goto aF
	}
	aC = aA
aG:
	d5 = m.G1
	if d5 == 0 {
		goto aH
	}
	aD = P
	aE = O
aI:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(ay == 1) != 0 {
		goto aJ
	}
	bg = w
aK:
	d9 = m.G1
	if d9 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ej = m.G1
	if ej == 1 {
		y = j
		z = v
		A = 3
		goto a
	}
	bm = bl
	goto B
av:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 24
	dL = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(k)))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	av = dM
	O = dN
	aw = dO
	w = dP
	ax = dQ
	ba = dR
	goto aw
j:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = bk
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 24
	bl = 0
	goto i
ax:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	ay = dY
	goto ay
az:
	d0 = m.G0
	d = d0 - 32
	m.G0 = d
	az = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	P = base.B2i32(w == az)
	aA = az
	x = d
	goto aA
aB:
	bb = d1
	goto aC
aD:
	bc = bb
	goto aE
aF:
	bd = 0
	m.StepsLeft = b - 1
	d3 = Fn6413(m, w, ax, bd, -1)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		bh = P
		bi = O
		bj = aA
		bk = bd
		goto j
	}
	aC = d3
	goto aG
aH:
	be = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = be
	aD = x + 8
	aE = be
	goto aI
aJ:
	m.StepsLeft = b - 1
	d7 = Fn8784(m, 4743, aD, aC, aE)
	a = m.M
	b = m.StepsLeft
	bf = 1
	d8 = m.G1
	if d8 == bf {
		bh = aD
		bi = aE
		bj = aC
		bk = bf
		goto j
	}
	bg = d7
	goto aK
aL:
	m.G0 = x + 32
	bl = bg
	goto i
C:
	el = *(*int32)(unsafe.Add(a, uint32(v+4)))
	m.StepsLeft = b
	return el
D:
	aG = 1
	m.StepsLeft = b - 1
	Fn8601(m, Q, aG, aG)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == aG {
		y = Q
		z = aF
		A = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3668(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, b5, b6, b7, b8, b9, ai, ca, cb, cc, r, a1, aj, cd, ce, cf int32
	var cg, ch, ci, cj, c, ck, cl, a2, ak, a3, cm, cn, F, co, cp, al int32
	var a4, cq, a5, cr, cs, G, a6, a7, ct, a8, H, am, cu, a9, I, cv int32
	var cw, cx, cy, cz, f, cA, cB, cC, cD, cE, cF, J, an, ao, ap, aq int32
	var ba, cG, cH, cI, cJ, cK, cL, cM, bb, cN, cO, ar, cP, bc, cQ, cR int32
	var bd, cS, cT, cU, cV, cW, cX, cY, g, cZ, c0, c1, be, c2, as, c3 int32
	var d, at, K, c4, h, c5, c6, c7, c8, c9, s, da, db, dc, dd, de int32
	var bf, bg, bh, au, L, df, dg, dh, di, dj, dk, dl, N, dm, dn, bi int32
	var do, dp, t, O, P, dq, bj, dr, bk, ds, dt, av, du, Q, dv, bl int32
	var R, dw, dx, bm, dy, u, dz, bn, bo, aw, ax, dA, dB, dC, bp, dD int32
	var bq, dE, ay, az, aA, aB, dF, dG, dH, dI, dJ, dK, v, dL, dM, dN int32
	var br, bs, dO, w, dP, i, dQ, dR, dS, dT, dU, x, dV, dW, dX, dY int32
	var dZ, bt, bu, bv, aC, S, d0, d1, d2, d3, d4, d5, d6, T, d7, d8 int32
	var bw, d9, ea, y, U, V, eb, bx, ec, by, ed, ee, aD, ef, W, eg int32
	var bz, X, eh, ei, bA, ej, z, ek, bB, bC, aE, aF, el, em, en, bD int32
	var eo, bE, ep, aG, aH, aI, aJ, eq, er, es, et, eu, ev, A, ew, ex int32
	var ey, bF, ez, B, eA, aK, eB, eC, eD, eE, eF, Y, eG, eH, eI, eJ int32
	var aL, aM, aN, aO, eK, eL, eM, eN, eO, eP, eQ, eR, bG, bH, eS, eT int32
	var C, eU, eV, eW, eX, eY, eZ, e0, Z, e1, e2, e3, bI, e4, j, e5 int32
	var aa, e6, e7, e8, e9, fa, k, fb, fc, fd, fe, ff, fg, aP, ab, aQ int32
	var D, aR, bJ, fh, fi, fj, fk, fl, fm, fn, aS, fo, fp, e, aT, ac int32
	var aU, E, fq, bK, aV, fr, bL, bM, fs, ft, aW, fu, bN, aX, aY, fv int32
	var fw, bO, fx, bP, fy, bQ, bR, bS, bT, fz, fA, fB, fC, fD, fE, l int32
	var fF, fG, fH, bU, fI, bV, fJ, fK, fL, ad, aZ, fM, bW, fN, fO, fP int32
	var fQ, fR, bX, fS, fT, ae, bY, fU, fV, fW, fX, fY, fZ, f0, bZ, f1 int32
	var f2, af, ag, f3, b0, f4, f5, b1, f6, f7, f8, f9, ga, gb, gc, b2 int32
	var gd, ge, gf, b3, gg, b4, gh, n, o, p, q, gi, gj, gk, gl, gm int32
	var gn, a0, gp, gq, gr int32
	ah = 0
	b5 = m.G1
	if b5 == 2 {
		goto k
	}
	r = l0
	a1 = ah
	aj = ah
l:
	cd = m.G1
	if cd == 2 {
		goto m
	}
	c = ah
n:
	ck = m.G1
	if ck == 0 {
		goto o
	}
	F = a1
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	H = F
	am = aj
r:
	cu = m.G1
	a9 = 0
	if base.B2i32(cu == a9)|base.B2i32(c == a9) != 0 {
		goto s
	}
	as = r
t:
	c3 = m.G1
	if c3 == 0 {
		goto u
	}
	d = as
	at = H
	K = am
v:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(c == 1) != 0 {
		goto w
	}
	w = at
x:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(c == 2) != 0 {
		goto y
	}
	B = K
z:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(c == 3) != 0 {
		goto A
	}
	j = w
B:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(c == 4) != 0 {
		goto C
	}
	bV = d
D:
	fJ = m.G1
	if fJ == 0 {
		goto E
	}
	ad = bV
	aZ = j
F:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(c == 5) != 0 {
		goto G
	}
	b4 = ad
H:
	gh = m.G1
	if gh == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(ai)))
	cb = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	r = ca
	a1 = cc
	aj = cb
	goto l
a:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = q
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = n
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = p
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 12
	m.StepsLeft = b
	return 0
m:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	c = cj
	goto n
o:
	cl = m.G0
	a2 = 16
	ak = cl - a2
	m.G0 = ak
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = a3
	cm = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	m.StepsLeft = b - 1
	cn = Fn8588(m, cm)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + a2
	F = base.B2i32(cn != 0)
	goto p
q:
	if F != 0 {
		d = r
		at = F
		K = aj
		goto v
	}
	cp = m.G0
	al = cp - 16
	m.G0 = al
	a4 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a4
	cq = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	m.StepsLeft = b - 1
	a5 = Fn8605(m, cq)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		goto J
	}
	G = 0
K:
	m.G0 = al + 16
	a6 = 0
	a7 = base.B2i32(G&1 == a6)
	if a7 == a6 {
		goto L
	}
	m.StepsLeft = b - 1
	ct = Fn7945(m, G)
	a = m.M
	b = m.StepsLeft
	a8 = ct
M:
	H = a8
	am = a7
	goto r
J:
	cr = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+32)))
	G = cs
	goto K
L:
	a8 = G<<8 | 14
	goto M
s:
	I = 0
	cv = m.G1
	if cv == 2 {
		goto N
	}
	J = r
	an = H
	ao = I
	ap = I
	aq = 1976
	ba = I
O:
	cG = m.G1
	if cG == 2 {
		goto P
	}
	bb = I
Q:
	cN = m.G1
	if cN == 0 {
		goto R
	}
	ar = ba
S:
	cP = m.G1
	bc = 0
	if base.B2i32(cP == bc)|base.B2i32(bb == bc) != 0 {
		goto T
	}
	bd = J
U:
	cS = m.G1
	if cS == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c2 = m.G1
	if c2 == 1 {
		n = r
		o = H
		p = am
		q = 0
		goto a
	}
	as = be
	goto t
N:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 24
	cz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	J = cA
	an = cB
	ao = cC
	ap = cD
	aq = cE
	ba = cF
	goto O
W:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ar
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 24
	be = 0
	goto d
P:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	bb = cM
	goto Q
R:
	m.StepsLeft = b - 1
	cO = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	ar = cO
	goto S
T:
	m.StepsLeft = b - 1
	cQ = Fn3843(m, J, an, ao, ap, aq, ar)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto W
	}
	bd = cQ
	goto U
V:
	be = bd
	goto d
u:
	m.StepsLeft = b
	return as
w:
	h = 0
	c5 = m.G1
	if c5 == 2 {
		goto X
	}
	bf = h
	bg = h
	bh = h
	au = h
	L = h
Y:
	df = m.G1
	if df == 2 {
		goto Z
	}
	N = h
aa:
	dm = m.G1
	if dm == 0 {
		goto ab
	}
	t = bf
	O = bg
	P = bh
ac:
	dq = m.G1
	if O != 0 {
		goto ad
	}
	bj = 1
ae:
	if bj != 0 {
		goto af
	}
	Q = t
ag:
	dv = m.G1
	if dv == 0 {
		goto ah
	}
	R = O
ai:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(N == 1) != 0 {
		goto aj
	}
	u = Q
ak:
	dz = m.G1
	if dz == 0 {
		goto al
	}
	aw = R
	ax = L
am:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(N == 2) != 0 {
		goto an
	}
	bp = au
ao:
	dD = m.G1
	if dD == 0 {
		goto ap
	}
aq:
	bq = u
ar:
	dE = m.G1
	if dE == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = 1
	dO = m.G1
	if dO == bs {
		n = d
		o = at
		p = K
		q = bs
		goto a
	}
	w = br
	goto x
X:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 20
	c9 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	db = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	de = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bf = da
	bg = db
	bh = dc
	au = de
	L = dd
	goto Y
b:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aB
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = au
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	br = 0
	goto e
Z:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	N = dl
	goto aa
ab:
	dn = m.G0
	bi = dn - 16
	m.G0 = bi
	do = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	dp = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	t = do
	O = base.B2i32(dp == 0)
	P = bi
	goto ac
ad:
	bj = dq
	goto ae
af:
	dr = m.G1
	bk = 0
	if base.B2i32(dr == bk)|base.B2i32(N == bk) != 0 {
		goto at
	}
	av = t
au:
	du = m.G1
	if du == 0 {
		bq = av
		goto ar
	}
	Q = av
	goto ag
at:
	m.StepsLeft = b - 1
	ds = Fn4463(m, t, 8199, 24)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		ay = t
		az = O
		aA = L
		aB = 0
		goto b
	}
	av = ds
	goto au
ah:
	bl = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bl
	R = bl
	goto ai
aj:
	m.StepsLeft = b - 1
	dx = Fn4462(m, R, Q, 7, 24)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dy = m.G1
	if dy == bm {
		ay = Q
		az = R
		aA = L
		aB = bm
		goto b
	}
	u = dx
	goto ak
al:
	bn = u + 20
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = u + 12
	*(*int64)(unsafe.Add(a, uint32(bo))) = 0
	aw = bn
	ax = bo
	goto am
an:
	m.StepsLeft = b - 1
	dB = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		ay = u
		az = aw
		aA = ax
		aB = 2
		goto b
	}
	bp = dB
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = bp
	goto aq
as:
	m.G0 = P + 16
	br = bq
	goto e
y:
	i = 0
	dQ = m.G1
	if dQ == 2 {
		goto av
	}
	bt = i
	bu = i
	bv = i
	aC = i
	S = i
aw:
	d0 = m.G1
	if d0 == 2 {
		goto ax
	}
	T = i
ay:
	d7 = m.G1
	if d7 == 0 {
		goto az
	}
	y = bt
	U = bu
	V = bv
aA:
	eb = m.G1
	if U != 0 {
		goto aB
	}
	bx = 1
aC:
	if bx != 0 {
		goto aD
	}
	W = y
aE:
	eg = m.G1
	if eg == 0 {
		goto aF
	}
	X = U
aG:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(T == 1) != 0 {
		goto aH
	}
	z = W
aI:
	ek = m.G1
	if ek == 0 {
		goto aJ
	}
	aE = X
	aF = S
aK:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(T == 2) != 0 {
		goto aL
	}
	bD = aC
aM:
	eo = m.G1
	if eo == 0 {
		goto aN
	}
aO:
	bE = z
aP:
	ep = m.G1
	if ep == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ez = m.G1
	if ez == 1 {
		n = d
		o = w
		p = K
		q = 2
		goto a
	}
	B = bF
	goto z
av:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 20
	dU = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(x)))
	dW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bt = dV
	bu = dW
	bv = dX
	aC = dZ
	S = dY
	goto aw
c:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = aJ
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aC
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 20
	bF = 0
	goto f
ax:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	T = d6
	goto ay
az:
	d8 = m.G0
	bw = d8 - 16
	m.G0 = bw
	d9 = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	ea = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	y = d9
	U = base.B2i32(ea == 0)
	V = bw
	goto aA
aB:
	bx = eb
	goto aC
aD:
	ec = m.G1
	by = 0
	if base.B2i32(ec == by)|base.B2i32(T == by) != 0 {
		goto aR
	}
	aD = y
aS:
	ef = m.G1
	if ef == 0 {
		bE = aD
		goto aP
	}
	W = aD
	goto aE
aR:
	m.StepsLeft = b - 1
	ed = Fn4463(m, y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		aG = y
		aH = U
		aI = S
		aJ = 0
		goto c
	}
	aD = ed
	goto aS
aF:
	bz = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bz
	X = bz
	goto aG
aH:
	m.StepsLeft = b - 1
	ei = Fn4462(m, X, W, 7, 24)
	a = m.M
	b = m.StepsLeft
	bA = 1
	ej = m.G1
	if ej == bA {
		aG = W
		aH = X
		aI = S
		aJ = bA
		goto c
	}
	z = ei
	goto aI
aJ:
	bB = z + 20
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = z + 12
	*(*int64)(unsafe.Add(a, uint32(bC))) = 0
	aE = bB
	aF = bC
	goto aK
aL:
	m.StepsLeft = b - 1
	em = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		aG = z
		aH = aE
		aI = aF
		aJ = 2
		goto c
	}
	bD = em
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = bD
	goto aO
aQ:
	m.G0 = V + 16
	bF = bE
	goto f
A:
	aK = 0
	eB = m.G1
	if eB == 2 {
		goto aT
	}
	aL = w
	aM = B
	aN = aK
	aO = aK
aU:
	eK = m.G1
	eL = m.G1
	if eL == 2 {
		goto aV
	}
	bG = aK
aW:
	if base.B2i32(eK == 0)|base.B2i32(bG == 0) != 0 {
		goto aX
	}
	C = aO
aY:
	eU = m.G1
	if eU == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e4 = m.G1
	if e4 == 1 {
		n = d
		o = w
		p = B
		q = 3
		goto a
	}
	j = bI
	goto B
aT:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 16
	eF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(Y)))
	eH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aL = eG
	aM = eH
	aN = eI
	aO = eJ
	goto aU
a0:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bH
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aL
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aO
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 16
	bI = 0
	goto g
aV:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bG = eR
	goto aW
aX:
	bH = 0
	m.StepsLeft = b - 1
	eS = Fn4463(m, bH, 20506, 16)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		goto a0
	}
	C = eS
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = aN
	*(*int32)(unsafe.Add(a, uint32(C+8))) = aM
	*(*int32)(unsafe.Add(a, uint32(C+4))) = aL
	bI = C
	goto g
C:
	aa = 0
	e6 = m.G1
	if e6 == 2 {
		goto a1
	}
	aP = d
	ab = 3169
	aQ = aa
	D = 1994
	aR = j
	bJ = aa
a2:
	fh = m.G1
	if fh == 2 {
		goto a3
	}
	aS = aa
a4:
	fo = m.G1
	if fo == 0 {
		goto a5
	}
	ac = aP
	aU = aQ
	E = bJ
a6:
	fq = m.G1
	if ac != 0 {
		goto a7
	}
	bK = 1
a8:
	aV = 0
	fr = m.G1
	if base.B2i32(fr == aV)|base.B2i32(aS == aV) != 0 {
		goto a9
	}
	bL = aV
ba:
	if bL != 0 {
		goto bb
	}
	aW = aU
bc:
	fu = m.G1
	if fu == 0 {
		goto bd
	}
	aX = ac
	aY = ab
be:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(aS == 1) != 0 {
		goto bf
	}
	bP = D
bg:
	fy = m.G1
	if fy == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fI = m.G1
	if fI == 1 {
		n = d
		o = j
		p = B
		q = 4
		goto a
	}
	bV = bU
	goto D
a1:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 24
	fa = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(k)))
	fc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aP = fb
	ab = fc
	aQ = fd
	D = fe
	aR = ff
	bJ = fg
	goto a2
i:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = bT
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = E
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 24
	bU = 0
	goto h
a3:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	aS = fn
	goto a4
a5:
	fp = m.G0
	e = fp - 32
	m.G0 = e
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP
	ac = base.B2i32(D == aT)
	aU = aT
	E = e
	goto a6
a7:
	bK = fq
	goto a8
a9:
	bL = bK
	goto ba
bb:
	bM = 0
	m.StepsLeft = b - 1
	fs = Fn6413(m, D, aR, bM, -1)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		bQ = ac
		bR = ab
		bS = aU
		bT = bM
		goto i
	}
	aW = fs
	goto bc
bd:
	bN = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = bN
	aX = E + 8
	aY = bN
	goto be
bf:
	m.StepsLeft = b - 1
	fw = Fn8784(m, 4743, aX, aW, aY)
	a = m.M
	b = m.StepsLeft
	bO = 1
	fx = m.G1
	if fx == bO {
		bQ = aX
		bR = aY
		bS = aW
		bT = bO
		goto i
	}
	bP = fw
	goto bg
bh:
	m.G0 = E + 32
	bU = bP
	goto h
E:
	fK = *(*int32)(unsafe.Add(a, uint32(j+4)))
	fL = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ad = fK
	aZ = fL
	goto F
G:
	bW = 0
	fN = m.G1
	if fN == 2 {
		goto bi
	}
	ae = aZ
	bY = bW
bj:
	fU = m.G1
	if fU == 2 {
		goto bk
	}
	bZ = bW
bl:
	f1 = m.G1
	if f1 == 0 {
		goto bm
	}
	ag = bY
bn:
	f3 = m.G1
	b0 = 0
	if base.B2i32(f3 == b0)|base.B2i32(bZ == b0) != 0 {
		goto bo
	}
	b1 = ae
bp:
	f6 = m.G1
	if f6 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gg = m.G1
	if gg == 1 {
		n = ad
		o = aZ
		p = B
		q = 5
		goto a
	}
	b4 = b3
	goto H
bi:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 8
	fR = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(bX)))
	fT = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	ae = fS
	bY = fT
	goto bj
br:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = 0
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ae
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = ag
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 8
	b3 = 0
	goto j
bk:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	bZ = f0
	goto bl
bm:
	f2 = m.G0
	af = f2 - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = ad
	ag = af
	goto bn
bo:
	m.StepsLeft = b - 1
	f4 = Fn3065(m, 2, ag)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		goto br
	}
	b1 = f4
	goto bp
bq:
	m.G0 = ag + 16
	b3 = b1
	goto j
I:
	m.StepsLeft = b
	return b4
}
func Fn3821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aP, aQ, aR, aS, aT, e, aU, aV, aW, aX, aY, aZ, am, s, i int32
	var N, O, P, a0, j, a1, a2, a3, a4, a5, a6, a7, k, a8, an, Q int32
	var a9, ba, bb, bc, bd, R, be, bf, bg, c, ao, ap, bh, bi, bj, bk int32
	var bl, bm, bn, t, bo, bp, aq, u, l, bq, v, br, S, bs, ar, bt int32
	var T, U, bu, as, bv, bw, w, bx, x, by, bz, at, bA, au, y, V int32
	var bB, W, av, bC, bD, X, bE, bF, bG, Y, Z, aa, bH, bI, bJ, bK int32
	var bL, bM, ab, bN, bO, bP, aw, bQ, f, bR, bS, ax, bT, g, n, o int32
	var bU, z, bV, ay, bW, bX, bY, bZ, b0, b1, b2, az, b3, b4, b5, b6 int32
	var b7, b8, b9, aA, ca, cb, A, cc, aB, cd, ce, ac, cf, cg, ch, ci int32
	var cj, ck, aC, cl, cm, cn, co, cp, aD, aE, cq, ad, cr, d, ae, cs int32
	var B, ct, p, cu, aF, cv, af, cw, cx, cy, cz, cA, C, cB, cC, cD int32
	var cE, ag, ah, aG, aH, cF, cG, cH, cI, cJ, cK, cL, aI, cM, cN, q int32
	var D, E, ai, cO, aJ, cP, cQ, aK, cR, cS, aj, aL, cT, cU, cV, cW int32
	var cX, cY, F, cZ, c0, c1, aM, c2, ak, c3, al, c4, c5, c6, aN, aO int32
	var c7, G, H, I, J, K, L, c8, c9, da, db, dc, dd, h, de, df int32
	var dg int32
	r = 0
	aP = m.G1
	if aP == 2 {
		goto i
	}
	am = l0
	s = l1
	i = l2
	N = r
	O = r
	P = r
j:
	a0 = m.G1
	if a0 != 0 {
		goto k
	}
	j = 2
l:
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	k = r
n:
	a8 = m.G1
	an = 0
	if base.B2i32(a8 == an)|base.B2i32(k == an) != 0 {
		goto o
	}
	f = O
p:
	bR = m.G1
	if bR == 0 {
		goto q
	}
	g = s
	n = N
	o = P
r:
	bU = m.G1
	if bU == 0 {
		goto s
	}
	z = n
t:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	ad = g
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
x:
	d = ad
	ae = z
d:
	cs = m.G1
	if cs != 0 {
		goto y
	}
	B = base.B2i32(d == 2)
z:
	ct = m.G1
	if ct == 0 {
		goto A
	}
	p = j
B:
	cu = m.G1
	if p != 0 {
		goto C
	}
	aF = 1
D:
	if aF != 0 {
		goto E
	}
	al = p
F:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
	aN = al
H:
	aO = aN
I:
	c7 = m.G1
	if c7 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = aU
	s = aZ
	i = aV
	N = aW
	O = aX
	P = aY
	goto j
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = L
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = K
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 24
	m.StepsLeft = b
	return 0
k:
	j = am
	goto l
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	k = a7
	goto n
o:
	Q = 0
	a9 = m.G1
	if a9 == 2 {
		goto K
	}
	c = s
	ao = Q
	ap = Q
L:
	bh = m.G1
	if bh == 2 {
		goto M
	}
	t = Q
N:
	bo = m.G1
	if bo == 0 {
		goto O
	}
	u = ao
	l = ap
P:
	bq = m.G1
	if bq == 0 {
		goto Q
	}
	v = u
R:
	br = m.G1
	if br == 0 {
		goto S
	}
	U = v
T:
	bu = m.G1
	as = 0
	if base.B2i32(bu == as)|base.B2i32(t == as) != 0 {
		goto U
	}
	w = U
V:
	bx = m.G1
	if base.B2i32(bx == 0)&base.B2i32(w == 2) != 0 {
		W = c
		av = w
		goto W
	}
	x = w
X:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(t == 1) != 0 {
		goto Y
	}
	au = c
Z:
	y = au
	V = x
e:
	bB = m.G1
	if bB == 0 {
		goto aa
	}
	W = y
	av = V
W:
	bC = m.G1
	if bC == 0 {
		goto ab
	}
	X = W
ac:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(t == 2) != 0 {
		goto ad
	}
ae:
	bG = m.G1
	if bG == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bQ = m.G1
	if bQ == 1 {
		G = j
		H = s
		I = N
		J = O
		K = P
		L = 0
		goto a
	}
	f = aw
	goto p
K:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(R)))
	bf = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c = be
	ao = bg
	ap = bf
	goto L
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aa
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = l
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	aw = 0
	goto f
M:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	t = bn
	goto N
O:
	bp = m.G0
	aq = bp - 16
	m.G0 = aq
	u = base.B2i32(c&255 == 14)
	l = aq
	goto P
Q:
	if u != 0 {
		y = c
		V = u
		goto e
	}
	v = base.B2i32(c == 0)
	goto R
S:
	if v != 0 {
		T = v
		goto c
	}
	S = c & 3
	if S != 0 {
		T = S
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if bs&31 == 20 {
		y = c
		V = S
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = base.B2i32(ar&31 != 5)
	if ar&31 != 5 {
		T = bt
		goto c
	}
	x = c
	goto X
c:
	U = T
	goto T
U:
	m.StepsLeft = b - 1
	bv = Fn6096(m, c, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		Y = c
		Z = U
		aa = 0
		goto b
	}
	w = bv
	goto V
Y:
	m.StepsLeft = b - 1
	bz = Fn7944(m, x)
	a = m.M
	b = m.StepsLeft
	at = 1
	bA = m.G1
	if bA == at {
		Y = c
		Z = x
		aa = at
		goto b
	}
	au = bz
	goto Z
aa:
	m.G0 = l + 16
	aw = y
	goto f
ab:
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	bD = *(*int32)(unsafe.Add(a, _consts[5]))
	X = bD
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3993(m, X, 16860708, l)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		Y = X
		Z = av
		aa = 2
		goto b
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bS = *(*int32)(unsafe.Add(a, _consts[9]))
	ax = *(*int32)(unsafe.Add(a, uint32(bS+24)))
	bT = *(*int32)(unsafe.Add(a, uint32(ax+108)))
	g = bT
	n = ax
	o = base.B2i32(i == 2)
	goto r
s:
	if o != 0 {
		d = g
		ae = n
		goto d
	}
	if g != 2 {
		d = g
		ae = n
		goto d
	}
	z = n + 108
	goto t
u:
	ay = 0
	bW = m.G1
	if bW == 2 {
		goto ag
	}
	az = ay
ah:
	b3 = m.G1
	if b3 == 2 {
		goto ai
	}
	aA = ay
aj:
	ca = m.G1
	if ca == 0 {
		goto ak
	}
	A = az
al:
	cc = m.G1
	aB = 0
	if base.B2i32(cc == aB)|base.B2i32(aA == aB) != 0 {
		goto am
	}
	ac = A
an:
	cf = m.G1
	if cf == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aE = 1
	cq = m.G1
	if cq == aE {
		G = j
		H = g
		I = z
		J = f
		K = o
		L = aE
		goto a
	}
	ad = aD
	goto v
ag:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	az = b2
	goto ah
ap:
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
	*(*int32)(unsafe.Add(a, uint32(cm))) = A
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aC
	aD = 0
	goto g
ai:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aA = b9
	goto aj
ak:
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	A = cb
	goto al
am:
	m.StepsLeft = b - 1
	cd = Fn4463(m, A, 8, 40)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto ap
	}
	ac = cd
	goto an
ao:
	*(*int64)(unsafe.Add(a, uint32(ac+12))) = 2
	aD = ac
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(z))) = ad
	goto x
y:
	B = ae
	goto z
A:
	if B != 0 {
		aO = j
		goto I
	}
	p = base.B2i32(i != 2)
	goto B
C:
	aF = cu
	goto D
E:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(k == 2) != 0 {
		goto aq
	}
	ak = p
ar:
	c3 = m.G1
	if c3 == 0 {
		goto as
	}
	al = ak
	goto F
aq:
	af = 0
	cw = m.G1
	if cw == 2 {
		goto at
	}
	ag = d
	ah = f
	aG = af
	aH = af
au:
	cF = m.G1
	if cF == 2 {
		goto av
	}
	aI = af
aw:
	cM = m.G1
	if cM == 0 {
		goto ax
	}
	D = ah
	E = aG
	ai = aH
ay:
	cO = m.G1
	aJ = 0
	if base.B2i32(cO == aJ)|base.B2i32(aI == aJ) != 0 {
		goto az
	}
	aK = D
aA:
	cR = m.G1
	if cR == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c2 = m.G1
	if c2 == 1 {
		G = p
		H = d
		I = B
		J = f
		K = o
		L = 2
		goto a
	}
	ak = aM
	goto ar
at:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	cC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ag = cB
	ah = cC
	aG = cD
	aH = cE
	goto au
aC:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ai
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	aM = 0
	goto h
av:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aI = cL
	goto aw
ax:
	cN = m.G0
	q = cN - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ah
	D = q + 12
	E = q
	ai = q + 8
	goto ay
az:
	m.StepsLeft = b - 1
	cP = Fn4767(m, ag, D, ai)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aC
	}
	aK = cP
	goto aA
aB:
	cS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.G0 = E + 16
	if aK != 0 {
		goto aD
	}
	aj = 10
aE:
	if aj == 10 {
		goto aF
	}
	aL = aj
aG:
	aM = aL
	goto h
aD:
	aj = cS
	goto aE
aF:
	aL = 2
	goto aG
as:
	m.StepsLeft = b
	return ak
G:
	m.StepsLeft = b - 1
	c5 = Fn4775(m, d, f, i)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		G = al
		H = d
		I = B
		J = f
		K = o
		L = 3
		goto a
	}
	aN = c5
	goto H
J:
	m.StepsLeft = b
	return aO
}
func Fn3882(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, H, I, J, K, e, L, N, O, P, Q, i, c, x, y int32
	var u, R, S, T, U, V, W, X, f, Y, Z, z, j, d, aa, ab int32
	var A, ac, ad, B, v, ae, C, k, l, af, ag, n, ah, D, ai, aj int32
	var o, ak, p, al, E, am, an, w, ao, ap, aq, F, ar, q, r, s int32
	var t, as, at, au, av, aw, ax, g, ay, az, aA int32
	h = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	i = l0
	c = l1
	x = h
	y = h
	u = h
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	f = h
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	j = x
	d = y
g:
	aa = m.G1
	if aa|j != 0 {
		goto h
	}
	v = c >> 1
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	k = v
	l = u
k:
	af = m.G1
	if af == 0 {
		goto l
	}
	n = i
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	o = n
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	p = k
s:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
	w = l
u:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(f == 3) != 0 {
		goto v
	}
	F = c
w:
	ar = m.G1
	if ar == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 20
	K = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = L
	c = Q
	x = N
	y = O
	u = P
	goto c
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = t
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 20
	m.StepsLeft = b
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	f = X
	goto e
f:
	Z = m.G0
	z = Z - 16
	m.G0 = z
	j = base.B2i32(c&1 == 0)
	d = z
	goto g
h:
	ab = m.G1
	A = 0
	if base.B2i32(ab == A)|base.B2i32(f == A) != 0 {
		goto y
	}
	B = j
z:
	v = B
	goto i
y:
	m.StepsLeft = b - 1
	ac = Fn5901(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		q = i
		r = j
		s = u
		t = 0
		goto a
	}
	B = ac
	goto z
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	C = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	k = base.B2i32(0 <= v)
	l = C
	goto k
l:
	if k != 0 {
		o = i
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	n = ag
	goto m
n:
	m.StepsLeft = b - 1
	Fn3993(m, n, 16864577, 0)
	a = m.M
	b = m.StepsLeft
	D = 1
	ai = m.G1
	if ai == D {
		q = n
		r = k
		s = l
		t = D
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	p = d + 8
	goto s
t:
	E = 1
	m.StepsLeft = b - 1
	am = Fn3065(m, E, d)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == E {
		q = o
		r = p
		s = l
		t = 2
		goto a
	}
	w = am
	goto u
v:
	m.StepsLeft = b - 1
	ap = Fn3937(m, o, 2, p, c, w, 17966560)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		q = o
		r = p
		s = w
		t = 3
		goto a
	}
	F = ap
	goto w
x:
	m.G0 = d + 16
	m.StepsLeft = b
	return F
}
func Fn3930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aN, aO, aP, aQ, aR, f, aS, aT, aU, aV, aW, aX, aY, aZ, j int32
	var n, s, J, ad, ae, af, ag, a0, a1, a2, a3, a4, a5, a6, o, a7 int32
	var ah, ai, aj, a8, K, k, t, u, a9, ak, L, ba, bb, bc, bd, be int32
	var N, bf, bg, bh, p, al, am, bi, bj, bk, bl, bm, bn, bo, v, bp int32
	var bq, an, w, l, br, ao, ap, aq, ar, as, O, x, bs, at, bt, bu int32
	var P, bv, c, au, bw, y, bx, av, aw, ax, Q, by, bz, ay, bA, R int32
	var bB, h, z, bC, S, bD, bE, bF, az, A, bG, T, U, V, bH, bI int32
	var bJ, bK, bL, bM, W, bN, bO, bP, aA, bQ, d, bR, q, bS, bT, aB int32
	var bU, bV, bW, aC, aD, bX, X, bY, bZ, b0, b1, b2, B, b3, b4, b5 int32
	var b6, i, C, aE, Y, b7, b8, b9, ca, cb, cc, cd, Z, ce, cf, D int32
	var cg, aF, ch, ci, e, cj, aa, ck, cl, aG, cm, cn, aH, co, aI, aJ int32
	var aK, cp, cq, cr, cs, ct, cu, E, cv, cw, cx, ab, cy, aL, ac, cz int32
	var cA, cB, cC, aM, cD, F, G, H, I, cE, cF, cG, cH, cI, cJ, g int32
	var cK, cL, cM int32
	r = 0
	aN = m.G1
	if aN == 2 {
		goto j
	}
	j = l0
	n = l1
	s = l2
	J = l3
	ad = l4
	ae = r
	af = r
	ag = r
k:
	a0 = m.G1
	if a0 == 2 {
		goto l
	}
	o = r
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	K = ad
	k = ae
	t = af
	u = ag
o:
	a9 = m.G1
	ak = 0
	if base.B2i32(a9 == ak)|base.B2i32(o == ak) != 0 {
		goto p
	}
	d = K
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	q = t
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
u:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
b:
	bV = m.G1
	bW = m.G1
	if bW != 0 {
		goto w
	}
	aC = base.B2i32(s < 2)
x:
	if aC != 0 {
		goto y
	}
	aD = 1
z:
	if aD != 0 {
		goto A
	}
	ac = j
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
D:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(o == 3) != 0 {
		goto E
	}
	aM = d
F:
	cD = m.G1
	if cD == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aS
	n = aZ
	s = aT
	J = aU
	ad = aV
	ae = aW
	af = aX
	ag = aY
	goto k
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = I
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = u
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 32
	m.StepsLeft = b
	return 0
l:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	o = a6
	goto m
n:
	ah = m.G0
	ai = ah - 16
	m.G0 = ai
	aj = n + 4
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	K = ah
	k = ai
	t = aj
	u = a8
	goto o
p:
	L = 0
	ba = m.G1
	if ba == 2 {
		goto H
	}
	p = u
	al = L
	am = L
I:
	bi = m.G1
	if bi == 2 {
		goto J
	}
	v = L
K:
	bp = m.G1
	if bp == 0 {
		goto L
	}
	w = al
	l = am
M:
	br = m.G1
	if br == 0 {
		goto N
	}
	O = p
	x = w
O:
	bs = m.G1
	at = 0
	if base.B2i32(bs == at)|base.B2i32(v == at) != 0 {
		goto P
	}
	P = O
Q:
	bv = m.G1
	if bv == 0 {
		A = P
		goto c
	}
	c = P
	au = x
R:
	bw = m.G1
	if bw != 0 {
		goto S
	}
	y = base.B2i32(c == 0)
T:
	bx = m.G1
	if bx == 0 {
		goto U
	}
	Q = y
V:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(v == 1) != 0 {
		goto W
	}
	R = c
X:
	bB = m.G1
	if bB == 0 {
		A = R
		goto c
	}
	h = R
	z = Q
d:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	S = z
Z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(v == 2) != 0 {
		goto aa
	}
	az = h
ab:
	A = az
c:
	bG = m.G1
	if bG == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bQ = m.G1
	if bQ == 1 {
		F = j
		G = K
		H = t
		I = 0
		goto a
	}
	d = aA
	goto q
H:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	bg = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	p = bf
	al = bh
	am = bg
	goto I
e:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = V
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(W))) = T
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = l
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	aA = 0
	goto h
J:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	v = bo
	goto K
L:
	bq = m.G0
	an = bq - 16
	m.G0 = an
	w = base.B2i32(p&1 == 0)
	l = an
	goto M
N:
	if w != 0 {
		c = p
		au = w
		goto R
	}
	ao = 1
	ap = p >> (uint(ao) % 32)
	aq = ap + ao
	ar = base.B2i32(ap == 1073741823)
	if ar != 0 {
		O = ar
		x = aq
		goto O
	}
	as = 1
	A = aq<<(uint(as)%32) | as
	goto c
P:
	m.StepsLeft = b - 1
	bt = Fn3269(m, x)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		T = O
		U = x
		V = 0
		goto e
	}
	P = bt
	goto Q
S:
	y = au
	goto T
U:
	if y != 0 {
		h = c
		z = y
		goto d
	}
	av = c & 2
	if av != 0 {
		h = c
		z = av
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = base.B2i32(aw&31 != 10)
	if aw&31 != 10 {
		h = c
		z = ax
		goto d
	}
	Q = ax
	goto V
W:
	m.StepsLeft = b - 1
	bz = Fn3309(m, c, 3)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bA = m.G1
	if bA == ay {
		T = c
		U = Q
		V = ay
		goto e
	}
	R = bz
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 43
	S = l + 8
	goto Z
aa:
	m.StepsLeft = b - 1
	bE = Fn8130(m, 3284, 3, h, S)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		T = h
		U = S
		V = 2
		goto e
	}
	az = bE
	goto ab
ac:
	m.G0 = l + 16
	aA = A
	goto h
r:
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	q = base.B2i32(d == 0)
	goto s
t:
	if q != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn4467(m, n, d)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bU = m.G1
	if bU == aB {
		F = j
		G = d
		H = q
		I = aB
		goto a
	}
	goto b
w:
	aC = n
	goto x
y:
	aD = bV
	goto z
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(o == 2) != 0 {
		goto ad
	}
	aL = j
ae:
	ac = aL
	goto B
ad:
	X = 0
	bY = m.G1
	if bY == 2 {
		goto af
	}
	i = s
	C = J
	aE = X
	Y = X
ag:
	b7 = m.G1
	if b7 == 2 {
		goto ah
	}
	Z = X
ai:
	ce = m.G1
	if ce == 0 {
		goto aj
	}
	D = aE
ak:
	cg = m.G1
	aF = 0
	if base.B2i32(cg == aF)|base.B2i32(Z == aF) != 0 {
		goto al
	}
	e = D
am:
	cj = m.G1
	if cj != 0 {
		goto an
	}
	aa = base.B2i32(i <= 0)
ao:
	ck = m.G1
	if ck == 0 {
		goto ap
	}
aq:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(Z == 1) != 0 {
		goto ar
	}
as:
	cn = m.G1
	if cn == 0 {
		goto at
	}
f:
	co = m.G1
	if co == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cy = m.G1
	if cy == 1 {
		F = j
		G = d
		H = q
		I = 2
		goto a
	}
	aL = ab
	goto ae
af:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 16
	b2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = b3
	C = b6
	aE = b4
	Y = b5
	goto ag
i:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aK
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aJ
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	ab = 0
	goto g
ah:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	Z = cd
	goto ai
aj:
	cf = *(*int32)(unsafe.Add(a, _consts[31]))
	D = cf
	goto ak
al:
	m.StepsLeft = b - 1
	ch = Fn3063(m, D, i)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aI = D
		aJ = Y
		aK = 0
		goto i
	}
	e = ch
	goto am
an:
	aa = Y
	goto ao
ap:
	if aa != 0 {
		goto f
	}
	if C == 0 {
		goto f
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3067(m, e, 0, i, C, e)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cm = m.G1
	if cm == aG {
		aI = e
		aJ = aa
		aK = aG
		goto i
	}
	goto as
at:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH&-4161537 | i<<15
	ab = e
	goto g
au:
	ab = e
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	goto D
E:
	m.StepsLeft = b - 1
	cB = Fn8779(m, 2, k)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		F = ac
		G = d
		H = q
		I = 3
		goto a
	}
	aM = cB
	goto F
G:
	m.G0 = k + 16
	m.StepsLeft = b
	return aM
}
func Fn3969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, K, L, N, O, P, d, Q, R, S, T, U, c, l, e, f int32
	var A, V, W, X, Y, Z, aa, ab, n, ac, ad, B, s, g, ae, af int32
	var C, D, E, h, i, ag, t, F, ah, G, ai, aj, ak, H, al, I int32
	var am, an, o, ao, u, ap, aq, v, ar, J, j, p, q, as, at, au int32
	var w, x, y, z, av, aw, ax, ay, az, aA, k, aB, aC, aD int32
	r = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	c = l0
	l = l1
	e = l3
	f = r
	A = r
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	n = r
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	s = l2
	g = A
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	E = s
	h = e
	i = f
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
l:
	ah = m.G1
	G = 0
	if base.B2i32(ah == G)|base.B2i32(n == G) != 0 {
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
	o = c
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	v = o
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	j = v
	p = h
	q = i
a:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	au = m.G1
	if au == 0 {
		goto x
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
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = Q
	l = R
	e = S
	f = U
	A = T
	goto d
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = z
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 20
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
	ad = m.G0
	B = ad - 16
	m.G0 = B
	s = base.B2i32(c == 0)
	g = B
	goto h
i:
	if s != 0 {
		j = c
		p = e
		q = f
		goto a
	}
	if c&3 != 0 {
		j = c
		p = e
		q = f
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 12 {
		j = c
		p = e
		q = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	h = D
	i = C
	goto j
k:
	t = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17966328 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if F != 0 {
		t = F
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, h, 17966328)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		w = c
		x = h
		y = i
		z = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = c + 20
	if i&1 != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	I = al
A:
	am = *(*int32)(unsafe.Add(a, uint32(I+4)))
	an = *(*int32)(unsafe.Add(a, uint32(l+8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	o = am
	goto r
z:
	I = H
	goto A
s:
	u = 1
	m.StepsLeft = b - 1
	ap = Fn8625(m, o, 141, u, g)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == u {
		w = o
		x = h
		y = i
		z = u
		goto b
	}
	v = ap
	goto t
u:
	m.G0 = g + 16
	if v&-3 != 0 {
		goto B
	}
	J = 0
C:
	m.StepsLeft = b
	return J
B:
	J = l
	goto C
v:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16778307)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		w = j
		x = p
		y = q
		z = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, K, L, N, O, P, d, Q, R, S, T, U, c, l, e, f int32
	var A, V, W, X, Y, Z, aa, ab, n, ac, ad, B, s, g, ae, af int32
	var C, D, E, h, i, ag, t, F, ah, G, ai, aj, ak, H, al, I int32
	var am, an, o, ao, u, ap, aq, v, ar, J, j, p, q, as, at, au int32
	var w, x, y, z, av, aw, ax, ay, az, aA, k, aB, aC, aD int32
	r = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	c = l0
	l = l1
	e = l3
	f = r
	A = r
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	n = r
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	s = l2
	g = A
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	E = s
	h = e
	i = f
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
l:
	ah = m.G1
	G = 0
	if base.B2i32(ah == G)|base.B2i32(n == G) != 0 {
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
	o = c
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	v = o
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	j = v
	p = h
	q = i
a:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	au = m.G1
	if au == 0 {
		goto x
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
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = Q
	l = R
	e = S
	f = U
	A = T
	goto d
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = z
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 20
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
	ad = m.G0
	B = ad - 16
	m.G0 = B
	s = base.B2i32(c == 0)
	g = B
	goto h
i:
	if s != 0 {
		j = c
		p = e
		q = f
		goto a
	}
	if c&3 != 0 {
		j = c
		p = e
		q = f
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 12 {
		j = c
		p = e
		q = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	h = D
	i = C
	goto j
k:
	t = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17966328 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if F != 0 {
		t = F
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, h, 17966328)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		w = c
		x = h
		y = i
		z = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = c + 20
	if i&1 != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	I = al
A:
	am = *(*int32)(unsafe.Add(a, uint32(I+4)))
	an = *(*int32)(unsafe.Add(a, uint32(l+8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	o = am
	goto r
z:
	I = H
	goto A
s:
	u = 1
	m.StepsLeft = b - 1
	ap = Fn8625(m, o, 141, u, g)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == u {
		w = o
		x = h
		y = i
		z = u
		goto b
	}
	v = ap
	goto t
u:
	m.G0 = g + 16
	if v&-3 != 0 {
		goto B
	}
	J = l
C:
	m.StepsLeft = b
	return J
B:
	J = 0
	goto C
v:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16778307)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		w = j
		x = p
		y = q
		z = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, S, T, U, V, W, e, X, Y, Z, aa, ab, ac, o, d, f int32
	var g, x, y, ad, ae, af, ag, ah, ai, aj, j, ak, H, z, al, am int32
	var an, ao, ap, k, aq, ar, as, at, au, A, B, p, I, J, av, aw int32
	var ax, ay, az, aA, aB, K, aC, aD, C, L, aE, aF, aG, D, E, aH int32
	var N, aI, aJ, O, aK, aL, aM, aN, aO, aP, aQ, l, aR, aS, aT, P int32
	var aU, c, aV, Q, aW, aX, F, h, n, aY, aZ, R, a0, a1, q, a2 int32
	var a3, a4, a5, G, a6, a7, a8, a9, r, s, t, u, v, ba, bb, bc int32
	var bd, be, bf, i, bg, bh, bi int32
	w = 0
	S = m.G1
	if S == 2 {
		goto f
	}
	o = l0
	d = l1
	f = l2
	g = l3
	x = w
	y = w
g:
	ad = m.G1
	if ad == 2 {
		goto h
	}
	j = w
i:
	ak = m.G1
	H = 0
	if base.B2i32(ak == H)|base.B2i32(j == H) != 0 {
		goto j
	}
	c = x
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	h = o
	n = y
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
b:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	q = d
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
t:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
c:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	G = h
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
y:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
d:
	a9 = m.G1
	if a9 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 24
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = X
	d = ac
	f = Y
	g = Z
	x = aa
	y = ab
	goto g
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = v
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 24
	m.StepsLeft = b
	return 0
h:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	j = aj
	goto i
j:
	z = 0
	al = m.G1
	if al == 2 {
		goto B
	}
	A = o
	B = 12
	p = 17967376
	I = z
	J = z
C:
	av = m.G1
	if av == 2 {
		goto D
	}
	K = z
E:
	aC = m.G1
	if aC == 0 {
		goto F
	}
	D = I
	E = J
G:
	aH = m.G1
	N = 0
	if base.B2i32(aH == N)|base.B2i32(K == N) != 0 {
		goto H
	}
	O = p
I:
	aK = m.G1
	if aK == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aU = m.G1
	if aU == 1 {
		r = o
		s = d
		t = x
		u = y
		v = 0
		goto a
	}
	c = P
	goto k
B:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(k)+8))
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	au = *(*int32)(unsafe.Add(a, uint32(k)+16))
	A = aq
	B = ar
	p = as
	I = au
	J = at
	goto C
K:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = D
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 20
	P = 0
	goto e
D:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	K = aB
	goto E
F:
	aD = m.G0
	C = aD - 16
	m.G0 = C
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = L
	aE = *(*int32)(unsafe.Add(a, uint32(L+28)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+328)))
	D = aG
	E = C
	goto G
H:
	m.StepsLeft = b - 1
	aI = Fn4474(m, D, A, B, p)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto K
	}
	O = aI
	goto I
J:
	m.G0 = E + 16
	P = O
	goto e
l:
	Q = c + 20
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aW&1 == 0 {
		goto L
	}
	F = Q
M:
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	h = F
	n = base.B2i32(d == 0)
	goto m
L:
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	F = aX
	goto M
n:
	if n != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn4467(m, c, d)
	a = m.M
	b = m.StepsLeft
	R = 1
	a0 = m.G1
	if a0 == R {
		r = h
		s = d
		t = c
		u = n
		v = R
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = f
	q = base.B2i32(f == 0)
	goto r
s:
	if q != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn4467(m, c, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		r = h
		s = q
		t = c
		u = n
		v = 2
		goto a
	}
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = g
	G = base.B2i32(g == 0)
	goto w
x:
	if G != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn4467(m, c, g)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		r = G
		s = q
		t = c
		u = n
		v = 3
		goto a
	}
	goto d
A:
	m.StepsLeft = b
	return c
}
func Fn4333(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, aQ, aR, aS, aT, aU, p, aV, aW, aX, ag, h, ah, aY, aZ, a0 int32
	var a1, a2, a3, a4, j, a5, a6, q, c, r, a7, ai, a8, a9, L, ba int32
	var s, bb, t, aj, bc, bd, ak, be, bf, bg, bh, bi, N, bj, al, bk int32
	var bl, bm, bn, bo, bp, bq, am, br, an, bs, u, bt, ao, ap, bu, bv int32
	var e, bw, aq, ar, as, bx, at, by, bz, bA, bB, bC, bD, bE, O, bF int32
	var bG, bH, P, au, bI, av, Q, bJ, v, bK, bL, w, bM, R, bN, bO int32
	var bP, bQ, bR, S, bS, bT, bU, d, aw, ax, bV, bW, bX, bY, bZ, b0 int32
	var b1, k, b2, b3, ay, x, i, b4, b5, b6, l, b7, az, b8, aA, b9 int32
	var ca, T, cb, n, cc, aB, cd, aC, ce, U, cf, y, cg, ch, ci, aD int32
	var cj, ck, aE, z, aF, cl, cm, cn, aG, co, A, B, C, cp, cq, cr int32
	var cs, ct, cu, V, cv, cw, cx, aH, cy, W, cz, aI, cA, X, cB, cC int32
	var cD, cE, cF, cG, Y, cH, cI, cJ, D, Z, aa, cK, cL, cM, cN, cO int32
	var cP, cQ, ab, cR, aJ, cS, cT, ac, cU, aK, cV, cW, aL, aM, cX, cY int32
	var cZ, c0, c1, c2, ad, c3, c4, c5, c6, c7, E, F, G, H, c8, c9 int32
	var da, db, dc, dd, I, de, df, dg int32
	var dh, J, aN, o, di, dj, g, aO, aP, f, ae, K int64
	af = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	ag = l0
	h = l1
	ah = af
	J = 0
h:
	aY = m.G1
	if aY == 2 {
		goto i
	}
	j = af
j:
	a5 = m.G1
	if a5 == 0 {
		goto k
	}
	c = ag
	r = ah
l:
	a7 = m.G1
	ai = 0
	if base.B2i32(a7 == ai)|base.B2i32(j == ai) != 0 {
		goto m
	}
	L = r
n:
	ba = m.G1
	if ba != 0 {
		goto o
	}
	s = base.B2i32(L < 0)
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	t = h
	o = J
r:
	aj = 1
	bc = m.G1
	if bc|t == 0 {
		Q = base.I32_wrap_i64(o)<<(uint(aj)%32) | aj
		goto s
	}
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	av = t
u:
	Q = av
s:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	v = Q
	ae = o
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	w = s
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	W = v
A:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	X = c
C:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
E:
	c7 = m.G1
	if c7 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dh = *(*int64)(unsafe.Add(a, uint32(p)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ag = aV
	h = aX
	ah = aW
	J = dh
	goto h
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = H
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = K
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	m.StepsLeft = b
	return 0
i:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	j = a4
	goto j
k:
	a6 = m.G0
	q = a6 - 160
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = h
	c = q
	r = q + 8
	goto l
m:
	m.StepsLeft = b - 1
	a8 = Fn4289(m, h, r)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		E = c
		F = h
		G = r
		K = J
		H = 0
		goto a
	}
	L = a8
	goto n
o:
	s = L
	goto p
q:
	if s != 0 {
		v = h
		ae = J
		goto w
	}
	aN = *(*int64)(unsafe.Add(a, uint32(c)+56))
	t = base.B2i32(2147483647 < uint64(aN+1073741824))
	o = aN
	goto r
t:
	ak = 0
	be = m.G1
	if be == 2 {
		goto G
	}
	g = o
	al = ak
	aO = 0
H:
	bk = m.G1
	if bk == 2 {
		goto I
	}
	am = ak
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	u = al
	f = aO
L:
	bt = m.G1
	ao = 0
	if base.B2i32(bt == ao)|base.B2i32(am == ao) != 0 {
		goto M
	}
	e = u
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	au = 1
	bI = m.G1
	if bI == au {
		E = c
		F = t
		G = s
		K = o
		H = au
		goto a
	}
	av = P
	goto u
G:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bi)))
	di = *(*int64)(unsafe.Add(a, uint32(N)))
	dj = *(*int64)(unsafe.Add(a, uint32(N)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(N)+8))
	g = di
	al = bj
	aO = dj
	goto H
P:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(O))) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = f
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	P = 0
	goto c
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	am = bq
	goto J
K:
	if !(uint64(g+1073741824) <= 2147483647) {
		aP = g >> 63
		bs = *(*int32)(unsafe.Add(a, _consts[23]))
		u = bs
		f = aP ^ g - aP
		goto L
	}
	an = 1
	P = base.I32_wrap_i64(g)<<(uint(an)%32) | an
	goto c
M:
	ap = 1
	m.StepsLeft = b - 1
	bu = Fn3252(m, u, 2, ap)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == ap {
		goto P
	}
	e = bu
	goto N
O:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq&16384 != 0 {
		goto Q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(bx))) = f
	if 4294967296 <= uint64(f) {
		goto R
	}
	at = base.B2i32(base.I32_wrap_i64(f) != 0)
S:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = at
T:
	if g < 0 {
		goto U
	}
V:
	P = e
	goto c
Q:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = f
	if base.I32_wrap_i64(f) != 0 {
		goto W
	}
	ar = 0
X:
	if 4294967296 <= uint64(f) {
		goto Y
	}
	as = ar
Z:
	*(*int32)(unsafe.Add(a, uint32(e))) = aq&-16744449 | as
	goto T
W:
	ar = 32768
	goto X
Y:
	as = 65536
	goto Z
R:
	at = 2
	goto S
U:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = by & -8193
	goto V
v:
	m.G0 = c + 160
	m.StepsLeft = b
	return Q
x:
	bL = *(*int32)(unsafe.Add(a, _consts[36]))
	w = bL
	goto y
z:
	R = 0
	bN = m.G1
	if bN == 2 {
		goto aa
	}
	d = v
	aw = R
	ax = R
ab:
	bV = m.G1
	if bV == 2 {
		goto ac
	}
	k = R
ad:
	b2 = m.G1
	if b2 == 0 {
		goto ae
	}
	x = aw
	i = ax
af:
	b4 = m.G1
	if b4 == 0 {
		goto ag
	}
	l = x
ah:
	b7 = m.G1
	if l != 0 {
		goto ai
	}
	az = 1
aj:
	if az != 0 {
		goto ak
	}
	n = l
al:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(k == 1) != 0 {
		goto am
	}
	U = d
an:
	cf = m.G1
	if cf == 0 {
		goto ao
	}
	y = U
ap:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(k == 2) != 0 {
		goto aq
	}
	aD = y
ar:
	cj = m.G1
	if cj == 0 {
		goto as
	}
	aE = aD
at:
	z = aE
	aF = n
au:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(k == 3) != 0 {
		goto av
	}
	aG = z
aw:
	co = m.G1
	if co == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cy = m.G1
	if cy == 1 {
		E = c
		F = v
		G = w
		K = ae
		H = 2
		goto a
	}
	W = aH
	goto A
aa:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d = bS
	aw = bU
	ax = bT
	goto ab
b:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = C
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(V))) = A
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = i
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	aH = 0
	goto d
ac:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	k = b1
	goto ad
ae:
	b3 = m.G0
	ay = b3 - 16
	m.G0 = ay
	x = base.B2i32(d == 0)
	i = ay
	goto af
ag:
	if x != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b5&31 == 5 {
		z = d
		aF = x
		goto au
	}
e:
	b6 = *(*int32)(unsafe.Add(a, _consts[37]))
	l = b6
	goto ah
ai:
	az = b7
	goto aj
ak:
	b8 = m.G1
	aA = 0
	if base.B2i32(b8 == aA)|base.B2i32(k == aA) != 0 {
		goto ay
	}
	T = l
az:
	cb = m.G1
	if cb == 0 {
		goto aA
	}
aB:
	n = T
	goto al
ay:
	m.StepsLeft = b - 1
	b9 = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		A = d
		B = l
		C = 0
		goto b
	}
	T = b9
	goto az
aA:
	*(*int32)(unsafe.Add(a, _consts[37])) = T
	goto aB
am:
	aB = 0
	m.StepsLeft = b - 1
	cd = Fn8763(m, d, n, aB, aB, d)
	a = m.M
	b = m.StepsLeft
	aC = 1
	ce = m.G1
	if ce == aC {
		A = d
		B = n
		C = aC
		goto b
	}
	U = cd
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	y = i + 12
	goto ap
aq:
	m.StepsLeft = b - 1
	ch = Fn7606(m, y)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		A = y
		B = n
		C = 2
		goto b
	}
	aD = ch
	goto ar
as:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aE = ck
	goto at
av:
	m.StepsLeft = b - 1
	cm = Fn4283(m, z)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		A = z
		B = aF
		C = 3
		goto b
	}
	aG = cm
	goto aw
ax:
	m.G0 = i + 16
	aH = aG
	goto d
B:
	aI = c + 156
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI))) = W
	cA = *(*int32)(unsafe.Add(a, uint32(c)+156))
	X = cA
	goto C
D:
	cC = m.G1
	if cC == 2 {
		goto aC
	}
	D = 16864031
	Z = w
	aa = X
aD:
	cK = m.G1
	if cK == 2 {
		goto aE
	}
	ab = 0
aF:
	cR = m.G1
	aJ = 0
	if base.B2i32(cR == aJ)|base.B2i32(ab == aJ) != 0 {
		goto aG
	}
	ac = D
aH:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(ab == 1) != 0 {
		goto aI
	}
aJ:
	cW = m.G1
	if cW == 0 {
		goto aK
	}
aL:
	c6 = m.G1
	if c6 == 1 {
		E = X
		F = W
		G = w
		K = ae
		H = 3
		goto a
	}
	goto E
aC:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	cI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	D = cH
	Z = cI
	aa = cJ
	goto aD
f:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aM
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aa
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	goto aL
aE:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ab = cQ
	goto aF
aG:
	m.StepsLeft = b - 1
	cS = Fn4099(m, D, Z, aa)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		aL = D
		aM = 0
		goto f
	}
	ac = cS
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4122(m, ac)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cV = m.G1
	if cV == aK {
		aL = ac
		aM = aK
		goto f
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aU, aV, aW, aX, aY, Q, aZ, a0, a1, aj, d, ak, a2, a3, a4 int32
	var a5, a6, a7, a8, n, a9, ba, al, R, h, bb, am, bc, bd, o, be int32
	var an, bf, ao, bg, bh, S, bi, z, bj, T, bk, bl, bm, bn, bo, p int32
	var bp, bq, br, bs, bt, A, U, V, W, X, bu, bv, bw, bx, by, bz int32
	var bA, bB, ap, aq, bC, bD, ar, bE, bF, bG, bH, bI, bJ, bK, q, bL int32
	var bM, bN, as, at, bO, Y, bP, B, bQ, Z, bR, bS, bT, bU, bV, au int32
	var bW, bX, C, av, bY, bZ, b0, b1, b2, b3, b4, aw, b5, ax, f, ay int32
	var b6, b7, b8, az, b9, ca, aa, cb, aA, cc, cd, ce, cf, cg, ch, ci int32
	var aB, cj, ck, cl, aC, cm, aD, cn, co, aE, ab, ac, cp, D, cq, cr int32
	var cs, ct, cu, E, cv, cw, cx, cy, c, aF, aG, r, cz, cA, cB, cC int32
	var cD, cE, cF, i, cG, cH, aH, aI, F, ad, cI, aJ, ae, cJ, aK, cK int32
	var cL, e, cM, G, cN, H, aL, aM, s, af, cO, cP, aN, cQ, t, cR int32
	var cS, cT, I, J, cU, cV, cW, aO, g, j, k, l, cX, cY, cZ, K int32
	var c0, c1, c2, aP, c3, u, v, w, x, y, c4, c5, c6, c7, c8, c9 int32
	var L, da, db, dc, aQ, dd, ag, de, aR, df, dg, aS, dh, aT, N, O int32
	var P, di, dj, dk, dl, dm, dn, ah, do, dp, dq int32
	ai = 0
	aU = m.G1
	if aU == 2 {
		goto i
	}
	aj = l0
	d = l1
	ak = ai
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	n = ai
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	R = aj
	h = ak
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	o = R
p:
	be = m.G1
	if o != 0 {
		goto q
	}
	an = 1
r:
	if an != 0 {
		goto s
	}
	z = o
t:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
	Y = z
v:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	B = Y
x:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
	aD = B
z:
	cn = m.G1
	if cn == 0 {
		goto A
	}
	aE = d
B:
	ab = aD
	ac = aE
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 3) != 0 {
		goto D
	}
	ag = ab
E:
	de = m.G1
	if de == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aj = aZ
	d = a1
	ak = a0
	goto j
b:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = P
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = N
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = h
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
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
	n = a8
	goto l
m:
	ba = m.G0
	al = ba - 16
	m.G0 = al
	R = base.B2i32(d == 0)
	h = al
	goto n
o:
	if R != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = base.B2i32(am&31 == 5)
	if am&31 == 5 {
		ab = bc
		ac = d
		goto C
	}
d:
	bd = *(*int32)(unsafe.Add(a, _consts[37]))
	o = bd
	goto p
q:
	an = be
	goto r
s:
	bf = m.G1
	ao = 0
	if base.B2i32(bf == ao)|base.B2i32(n == ao) != 0 {
		goto G
	}
	S = o
H:
	bi = m.G1
	if bi == 0 {
		goto I
	}
J:
	z = S
	goto t
G:
	m.StepsLeft = b - 1
	bg = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		N = o
		O = d
		P = 0
		goto b
	}
	S = bg
	goto H
I:
	*(*int32)(unsafe.Add(a, _consts[37])) = S
	goto J
u:
	T = 0
	bk = m.G1
	if bk == 2 {
		goto K
	}
	A = d
	U = z
	V = T
	W = T
	X = d
L:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto M
	}
	ap = T
N:
	if base.B2i32(bu == 0)|base.B2i32(ap == 0) != 0 {
		goto O
	}
	ar = A
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = 1
	bO = m.G1
	if bO == at {
		N = z
		O = d
		P = at
		goto b
	}
	Y = as
	goto v
K:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	br = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+16))
	A = bp
	U = bq
	V = br
	W = bs
	X = bt
	goto L
R:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aq
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = X
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	as = 0
	goto e
M:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ap = bB
	goto N
O:
	aq = 0
	m.StepsLeft = b - 1
	bC = Fn8637(m, A, U, V, W, X, aq)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto R
	}
	ar = bC
	goto P
Q:
	as = ar
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Y
	B = h + 12
	goto x
y:
	Z = 0
	bR = m.G1
	if bR == 2 {
		goto S
	}
	C = B
	av = Z
T:
	bY = m.G1
	if bY == 2 {
		goto U
	}
	aw = Z
V:
	b5 = m.G1
	if b5 == 0 {
		goto W
	}
	f = av
	ay = Z
X:
	b6 = m.G1
	if b6 == 0 {
		goto Y
	}
Z:
	b8 = m.G1
	az = 0
	if base.B2i32(b8 == az)|base.B2i32(aw == az) != 0 {
		goto aa
	}
	aa = f
ab:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
ad:
	aA = aa
ae:
	cc = m.G1
	if cc == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cm = m.G1
	if cm == 1 {
		N = B
		O = d
		P = 2
		goto b
	}
	aD = aC
	goto z
S:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(au)))
	bX = *(*int32)(unsafe.Add(a, uint32(au)+4))
	C = bW
	av = bX
	goto T
ag:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = C
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = f
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	aC = 0
	goto f
U:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aw = b4
	goto V
W:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	f = ax
	ay = base.B2i32(ax == 0)
	goto X
Y:
	if ay != 0 {
		goto g
	}
	if f&3 != 0 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b7&31 == 5 {
		aA = f
		goto ae
	}
g:
	goto Z
aa:
	m.StepsLeft = b - 1
	b9 = Fn6094(m, f, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ag
	}
	aa = b9
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(C))) = aa
	goto ad
af:
	aC = aA
	goto f
A:
	co = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = co
	goto B
D:
	D = 0
	cq = m.G1
	if cq == 2 {
		goto ah
	}
	c = ac
	aF = D
	aG = D
	r = D
ai:
	cz = m.G1
	if cz == 2 {
		goto aj
	}
	i = D
ak:
	cG = m.G1
	if cG == 0 {
		goto al
	}
	F = aF
	ad = aG
am:
	cI = m.G1
	if F != 0 {
		goto an
	}
	aJ = 1
ao:
	ae = 0
	cJ = m.G1
	if base.B2i32(cJ == ae)|base.B2i32(i == ae) != 0 {
		goto ap
	}
	aK = ae
aq:
	if aK != 0 {
		goto ar
	}
	e = ad
as:
	cM = m.G1
	if cM != 0 {
		goto at
	}
	G = base.B2i32(e&-3 == 0)
au:
	cN = m.G1
	if cN == 0 {
		goto av
	}
	s = G
	af = r
aw:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(i == 1) != 0 {
		goto ax
	}
	t = af
ay:
	cR = m.G1
	if cR == 0 {
		goto az
	}
	I = s
	J = e
aA:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 2) != 0 {
		goto aB
	}
	aO = c
aC:
	g = aO
	j = I
	k = J
	l = t
c:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(i == 3) != 0 {
		goto aD
	}
	K = g
aE:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(i == 4) != 0 {
		goto aF
	}
	aP = K
aG:
	c3 = m.G1
	if c3 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dd = m.G1
	if dd == 1 {
		N = ab
		O = ac
		P = 3
		goto b
	}
	ag = aQ
	goto E
ah:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(E)))
	cw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c = cv
	aF = cw
	aG = cy
	r = cx
	goto ai
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = y
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(L))) = u
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = x
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	aQ = 0
	goto h
aj:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	i = cF
	goto ak
al:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 127
	aI = int32(uint32(cH)>>22) & aH
	F = base.B2i32(aI != aH)
	ad = aI
	goto am
an:
	aJ = cI
	goto ao
ap:
	aK = aJ
	goto aq
ar:
	m.StepsLeft = b - 1
	cK = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		u = c
		v = F
		w = ad
		x = r
		y = 0
		goto a
	}
	e = cK
	goto as
at:
	G = F
	goto au
av:
	if G != 0 {
		g = c
		j = G
		k = e
		l = r
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[38]))
	if H == e {
		g = c
		j = H
		k = e
		l = r
		goto c
	}
	m.StepsLeft = b - 1
	aL = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	aM = base.B2i32(aL == 0)
	if aL == 0 {
		g = c
		j = H
		k = e
		l = aM
		goto c
	}
	s = H
	af = aM
	goto aw
ax:
	m.StepsLeft = b - 1
	cP = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cQ = m.G1
	if cQ == aN {
		u = c
		v = s
		w = e
		x = af
		y = aN
		goto a
	}
	t = cP
	goto ay
az:
	if t != 0 {
		g = c
		j = s
		k = e
		l = t
		goto c
	}
	m.StepsLeft = b - 1
	cS = Fn3575(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cT = Fn3575(m, s)
	a = m.M
	b = m.StepsLeft
	I = cT
	J = cS
	goto aA
aB:
	m.StepsLeft = b - 1
	cV = Fn7566(m, c, J, I)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		u = c
		v = I
		w = J
		x = t
		y = 2
		goto a
	}
	aO = cV
	goto aC
aD:
	m.StepsLeft = b - 1
	cY = Fn4284(m, g)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		u = g
		v = j
		w = k
		x = l
		y = 3
		goto a
	}
	K = cY
	goto aE
aF:
	m.StepsLeft = b - 1
	c1 = Fn7572(m, K)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		u = K
		v = j
		w = k
		x = l
		y = 4
		goto a
	}
	aP = c1
	goto aG
aH:
	aQ = aP
	goto h
F:
	aR = ag + 16
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if df&32 != 0 {
		goto aI
	}
	aS = aR
aJ:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	m.G0 = h + 16
	if dh == 47 {
		goto aK
	}
	aT = 0
aL:
	m.StepsLeft = b
	return aT
aI:
	dg = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = dg
	goto aJ
aK:
	aT = 6
	goto aL
}
func Fn4375(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, at, au, av, aw, ax, o, ay, az, aA, p, q, T, aB, aC, aD int32
	var aE, aF, aG, aH, f, aI, aJ, U, e, aK, V, W, aL, aM, aN, aO int32
	var aP, aQ, aR, c, aS, aT, aU, aV, aW, aX, aY, C, aZ, D, a0, a1 int32
	var X, Y, Z, E, a2, aa, a3, a4, a5, ab, a6, a7, ac, a8, a9, ba int32
	var bb, bc, ad, bd, be, bf, bg, bh, ae, bi, F, bj, bk, d, bl, af int32
	var bm, bn, bo, bp, bq, br, bs, r, bt, bu, bv, bw, bx, by, bz, s int32
	var bA, ag, bB, ah, bC, bD, t, bE, ai, aj, bF, bG, G, bH, ak, bI int32
	var bJ, bK, H, bL, bM, bN, I, J, bO, bP, bQ, bR, bS, al, bT, bU int32
	var bV, bW, bX, am, bY, bZ, b0, u, b1, b2, b3, K, b4, v, b5, b6 int32
	var b7, w, x, b8, b9, ca, cb, cc, cd, L, ce, cf, cg, y, N, O int32
	var ch, ci, cj, ck, cl, cm, cn, P, co, an, cp, cq, Q, cr, ao, cs int32
	var ct, ap, aq, cu, cv, cw, cx, cy, cz, R, cA, cB, cC, cD, cE, ar int32
	var h, cF, cG, z, cH, cI, cJ, as, cK, i, j, k, l, cL, cM, cN int32
	var cO, cP, cQ, A, cR, cS, cT int32
	var cU, g, cV, S, n int64
	B = 0
	at = m.G1
	if at == 2 {
		goto h
	}
	p = l0
	q = B
	T = B
	g = 0
i:
	aB = m.G1
	if aB == 2 {
		goto j
	}
	f = B
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	e = T
m:
	aK = m.G1
	V = 0
	if base.B2i32(aK == V)|base.B2i32(f == V) != 0 {
		goto n
	}
	F = p
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	d = F
q:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	u = q
u:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	K = u
w:
	b4 = m.G1
	if b4 != 0 {
		goto x
	}
	v = base.B2i32(K != -1)
y:
	b5 = m.G1
	if b5 == 0 {
		goto z
	}
	w = d
	x = e
A:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	cE = m.G1
	if cE == 0 {
		goto D
	}
	ar = w
	h = x
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
	z = ar
	S = g
G:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	as = z
I:
	cK = m.G1
	if cK == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cU = *(*int64)(unsafe.Add(a, uint32(o)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = ay
	q = aA
	T = az
	g = cU
	goto i
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = l
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = n
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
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
	f = aH
	goto k
l:
	aJ = m.G0
	U = aJ - 144
	m.G0 = U
	e = U
	goto m
n:
	W = 0
	aL = m.G1
	if aL == 2 {
		goto K
	}
	c = p
L:
	aS = m.G1
	if aS == 2 {
		goto M
	}
	C = W
N:
	aZ = m.G1
	if aZ != 0 {
		goto O
	}
	D = base.B2i32(c == 0)
P:
	a0 = m.G1
	a1 = m.G1
	if a1 != 0 {
		goto Q
	}
	if D != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&2048 != 0 {
		goto b
	}
	Y = base.B2i32(X&16415 != 16389)
R:
	if Y != 0 {
		goto S
	}
	Z = 1
T:
	E = 0
	a2 = m.G1
	if base.B2i32(a2 == E)|base.B2i32(C == E) != 0 {
		goto U
	}
	aa = E
V:
	if aa != 0 {
		goto W
	}
X:
	a4 = m.G1
	if a4 == 0 {
		goto Y
	}
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(C == 1) != 0 {
		goto Z
	}
aa:
	a7 = m.G1
	if a7 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bi = m.G1
	if bi == 1 {
		i = p
		j = q
		k = e
		n = g
		l = 0
		goto a
	}
	F = ae
	goto o
K:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	c = aR
	goto L
e:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ac
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + ad
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = c
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + ad
	ae = 0
	goto d
M:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	C = aY
	goto N
O:
	D = W
	goto P
Q:
	Y = D
	goto R
S:
	Z = a0
	goto T
U:
	aa = Z
	goto V
W:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		ac = 0
		goto e
	}
	goto X
Y:
	ae = c
	goto d
Z:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a6 = m.G1
	if a6 == ab {
		ac = ab
		goto e
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bk = *(*int32)(unsafe.Add(a, uint32(F+12)))
	d = bk
	goto q
r:
	af = 0
	bm = m.G1
	if bm == 2 {
		goto ac
	}
	r = d
ad:
	bt = m.G1
	if bt == 2 {
		goto ae
	}
	s = af
af:
	bA = m.G1
	if bA != 0 {
		goto ag
	}
	ag = base.B2i32(r == 0)
ah:
	bB = m.G1
	if bB == 0 {
		goto ai
	}
	t = r
aj:
	bE = m.G1
	ai = 0
	if base.B2i32(bE == ai)|base.B2i32(s == ai) != 0 {
		goto ak
	}
al:
	bG = m.G1
	if bG == 0 {
		goto am
	}
	G = t
an:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(s == 1) != 0 {
		goto ao
	}
ap:
	bJ = m.G1
	if bJ == 0 {
		goto aq
	}
	H = G
ar:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(s == 2) != 0 {
		goto as
	}
at:
	bN = m.G1
	if bN == 0 {
		goto au
	}
f:
	am = 1
	bY = m.G1
	if bY == am {
		i = d
		j = q
		k = e
		n = g
		l = am
		goto a
	}
	goto s
ac:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	r = bs
	goto ad
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = J
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + al
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = I
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + al
	goto f
ae:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	s = bz
	goto af
ag:
	ag = af
	goto ah
ai:
	if ag != 0 {
		bD = *(*int32)(unsafe.Add(a, _consts[15]))
		t = bD
		goto aj
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r+8)))
	bC = base.B2i32(ah < 0)
	if ah < 0 {
		G = bC
		goto an
	}
	goto f
ak:
	aj = 0
	m.StepsLeft = b - 1
	Fn3993(m, t, 16848498, aj)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		I = t
		J = aj
		goto c
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bI = m.G1
	if bI == ak {
		I = G
		J = ak
		goto c
	}
	goto ap
aq:
	bK = *(*int32)(unsafe.Add(a, _consts[15]))
	H = bK
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3993(m, H, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		I = H
		J = 2
		goto c
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	u = b0
	goto u
v:
	m.StepsLeft = b - 1
	b2 = Fn9692(m, u, e)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = d
		j = u
		k = e
		n = g
		l = 2
		goto a
	}
	K = b2
	goto w
x:
	v = K
	goto y
z:
	if v != 0 {
		ar = d
		h = e
		goto E
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[36]))
	b7 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	w = b7
	x = b6
	goto A
B:
	b9 = m.G1
	if b9 == 2 {
		goto av
	}
	y = 16877220
	N = x
	O = w
aw:
	ch = m.G1
	if ch == 2 {
		goto ax
	}
	P = 0
ay:
	co = m.G1
	an = 0
	if base.B2i32(co == an)|base.B2i32(P == an) != 0 {
		goto az
	}
	Q = y
aA:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(P == 1) != 0 {
		goto aB
	}
aC:
	ct = m.G1
	if ct == 0 {
		goto aD
	}
aE:
	cD = m.G1
	if cD == 1 {
		i = w
		j = v
		k = x
		n = g
		l = 3
		goto a
	}
	goto C
av:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 12
	cd = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	cf = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(L)+8))
	y = ce
	N = cf
	O = cg
	goto aw
g:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aq
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ap
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = O
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 12
	goto aE
ax:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	P = cn
	goto ay
az:
	m.StepsLeft = b - 1
	cp = Fn4099(m, y, N, O)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		ap = y
		aq = 0
		goto g
	}
	Q = cp
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4122(m, Q)
	a = m.M
	b = m.StepsLeft
	ao = 1
	cs = m.G1
	if cs == ao {
		ap = Q
		aq = ao
		goto g
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cV = *(*int64)(unsafe.Add(a, uint32(h)+72))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+80))
	z = cG
	S = cV
	goto G
H:
	m.StepsLeft = b - 1
	cI = Fn8213(m, S, z)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		i = z
		j = v
		k = h
		n = S
		l = 4
		goto a
	}
	as = cI
	goto I
J:
	m.G0 = h + 144
	m.StepsLeft = b
	return as
}
func Fn4376(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, at, au, av, aw, ax, o, ay, az, aA, p, q, T, aB, aC, aD int32
	var aE, aF, aG, aH, f, aI, aJ, U, e, aK, V, W, aL, aM, aN, aO int32
	var aP, aQ, aR, c, aS, aT, aU, aV, aW, aX, aY, C, aZ, D, a0, a1 int32
	var X, Y, Z, E, a2, aa, a3, a4, a5, ab, a6, a7, ac, a8, a9, ba int32
	var bb, bc, ad, bd, be, bf, bg, bh, ae, bi, F, bj, bk, d, bl, af int32
	var bm, bn, bo, bp, bq, br, bs, r, bt, bu, bv, bw, bx, by, bz, s int32
	var bA, ag, bB, ah, bC, bD, t, bE, ai, aj, bF, bG, G, bH, ak, bI int32
	var bJ, bK, H, bL, bM, bN, I, J, bO, bP, bQ, bR, bS, al, bT, bU int32
	var bV, bW, bX, am, bY, bZ, b0, u, b1, b2, b3, K, b4, v, b5, b6 int32
	var b7, w, x, b8, b9, ca, cb, cc, cd, L, ce, cf, cg, y, N, O int32
	var ch, ci, cj, ck, cl, cm, cn, P, co, an, cp, cq, Q, cr, ao, cs int32
	var ct, ap, aq, cu, cv, cw, cx, cy, cz, R, cA, cB, cC, cD, cE, ar int32
	var h, cF, cG, z, cH, cI, cJ, as, cK, i, j, k, l, cL, cM, cN int32
	var cO, cP, cQ, A, cR, cS, cT int32
	var cU, g, cV, S, n int64
	B = 0
	at = m.G1
	if at == 2 {
		goto h
	}
	p = l0
	q = B
	T = B
	g = 0
i:
	aB = m.G1
	if aB == 2 {
		goto j
	}
	f = B
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	e = T
m:
	aK = m.G1
	V = 0
	if base.B2i32(aK == V)|base.B2i32(f == V) != 0 {
		goto n
	}
	F = p
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	d = F
q:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	u = q
u:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	K = u
w:
	b4 = m.G1
	if b4 != 0 {
		goto x
	}
	v = base.B2i32(K != -1)
y:
	b5 = m.G1
	if b5 == 0 {
		goto z
	}
	w = d
	x = e
A:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	cE = m.G1
	if cE == 0 {
		goto D
	}
	ar = w
	h = x
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
	z = ar
	S = g
G:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	as = z
I:
	cK = m.G1
	if cK == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cU = *(*int64)(unsafe.Add(a, uint32(o)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = ay
	q = aA
	T = az
	g = cU
	goto i
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = l
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = n
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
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
	f = aH
	goto k
l:
	aJ = m.G0
	U = aJ - 144
	m.G0 = U
	e = U
	goto m
n:
	W = 0
	aL = m.G1
	if aL == 2 {
		goto K
	}
	c = p
L:
	aS = m.G1
	if aS == 2 {
		goto M
	}
	C = W
N:
	aZ = m.G1
	if aZ != 0 {
		goto O
	}
	D = base.B2i32(c == 0)
P:
	a0 = m.G1
	a1 = m.G1
	if a1 != 0 {
		goto Q
	}
	if D != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&2048 != 0 {
		goto b
	}
	Y = base.B2i32(X&16415 != 16389)
R:
	if Y != 0 {
		goto S
	}
	Z = 1
T:
	E = 0
	a2 = m.G1
	if base.B2i32(a2 == E)|base.B2i32(C == E) != 0 {
		goto U
	}
	aa = E
V:
	if aa != 0 {
		goto W
	}
X:
	a4 = m.G1
	if a4 == 0 {
		goto Y
	}
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(C == 1) != 0 {
		goto Z
	}
aa:
	a7 = m.G1
	if a7 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bi = m.G1
	if bi == 1 {
		i = p
		j = q
		k = e
		n = g
		l = 0
		goto a
	}
	F = ae
	goto o
K:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	c = aR
	goto L
e:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ac
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + ad
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = c
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + ad
	ae = 0
	goto d
M:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	C = aY
	goto N
O:
	D = W
	goto P
Q:
	Y = D
	goto R
S:
	Z = a0
	goto T
U:
	aa = Z
	goto V
W:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		ac = 0
		goto e
	}
	goto X
Y:
	ae = c
	goto d
Z:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a6 = m.G1
	if a6 == ab {
		ac = ab
		goto e
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bk = *(*int32)(unsafe.Add(a, uint32(F+12)))
	d = bk
	goto q
r:
	af = 0
	bm = m.G1
	if bm == 2 {
		goto ac
	}
	r = d
ad:
	bt = m.G1
	if bt == 2 {
		goto ae
	}
	s = af
af:
	bA = m.G1
	if bA != 0 {
		goto ag
	}
	ag = base.B2i32(r == 0)
ah:
	bB = m.G1
	if bB == 0 {
		goto ai
	}
	t = r
aj:
	bE = m.G1
	ai = 0
	if base.B2i32(bE == ai)|base.B2i32(s == ai) != 0 {
		goto ak
	}
al:
	bG = m.G1
	if bG == 0 {
		goto am
	}
	G = t
an:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(s == 1) != 0 {
		goto ao
	}
ap:
	bJ = m.G1
	if bJ == 0 {
		goto aq
	}
	H = G
ar:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(s == 2) != 0 {
		goto as
	}
at:
	bN = m.G1
	if bN == 0 {
		goto au
	}
f:
	am = 1
	bY = m.G1
	if bY == am {
		i = d
		j = q
		k = e
		n = g
		l = am
		goto a
	}
	goto s
ac:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	r = bs
	goto ad
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = J
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + al
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = I
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + al
	goto f
ae:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	s = bz
	goto af
ag:
	ag = af
	goto ah
ai:
	if ag != 0 {
		bD = *(*int32)(unsafe.Add(a, _consts[15]))
		t = bD
		goto aj
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r+8)))
	bC = base.B2i32(ah < 0)
	if ah < 0 {
		G = bC
		goto an
	}
	goto f
ak:
	aj = 0
	m.StepsLeft = b - 1
	Fn3993(m, t, 16848498, aj)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		I = t
		J = aj
		goto c
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bI = m.G1
	if bI == ak {
		I = G
		J = ak
		goto c
	}
	goto ap
aq:
	bK = *(*int32)(unsafe.Add(a, _consts[15]))
	H = bK
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3993(m, H, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		I = H
		J = 2
		goto c
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	u = b0
	goto u
v:
	m.StepsLeft = b - 1
	b2 = Fn9692(m, u, e)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = d
		j = u
		k = e
		n = g
		l = 2
		goto a
	}
	K = b2
	goto w
x:
	v = K
	goto y
z:
	if v != 0 {
		ar = d
		h = e
		goto E
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[36]))
	b7 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	w = b7
	x = b6
	goto A
B:
	b9 = m.G1
	if b9 == 2 {
		goto av
	}
	y = 16877104
	N = x
	O = w
aw:
	ch = m.G1
	if ch == 2 {
		goto ax
	}
	P = 0
ay:
	co = m.G1
	an = 0
	if base.B2i32(co == an)|base.B2i32(P == an) != 0 {
		goto az
	}
	Q = y
aA:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(P == 1) != 0 {
		goto aB
	}
aC:
	ct = m.G1
	if ct == 0 {
		goto aD
	}
aE:
	cD = m.G1
	if cD == 1 {
		i = w
		j = v
		k = x
		n = g
		l = 3
		goto a
	}
	goto C
av:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 12
	cd = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	cf = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(L)+8))
	y = ce
	N = cf
	O = cg
	goto aw
g:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aq
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ap
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = O
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 12
	goto aE
ax:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	P = cn
	goto ay
az:
	m.StepsLeft = b - 1
	cp = Fn4099(m, y, N, O)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		ap = y
		aq = 0
		goto g
	}
	Q = cp
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4122(m, Q)
	a = m.M
	b = m.StepsLeft
	ao = 1
	cs = m.G1
	if cs == ao {
		ap = Q
		aq = ao
		goto g
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cV = *(*int64)(unsafe.Add(a, uint32(h)+88))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+96))
	z = cG
	S = cV
	goto G
H:
	m.StepsLeft = b - 1
	cI = Fn8213(m, S, z)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		i = z
		j = v
		k = h
		n = S
		l = 4
		goto a
	}
	as = cI
	goto I
J:
	m.G0 = h + 144
	m.StepsLeft = b
	return as
}
func Fn4377(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, at, au, av, aw, ax, o, ay, az, aA, p, q, T, aB, aC, aD int32
	var aE, aF, aG, aH, f, aI, aJ, U, e, aK, V, W, aL, aM, aN, aO int32
	var aP, aQ, aR, c, aS, aT, aU, aV, aW, aX, aY, C, aZ, D, a0, a1 int32
	var X, Y, Z, E, a2, aa, a3, a4, a5, ab, a6, a7, ac, a8, a9, ba int32
	var bb, bc, ad, bd, be, bf, bg, bh, ae, bi, F, bj, bk, d, bl, af int32
	var bm, bn, bo, bp, bq, br, bs, r, bt, bu, bv, bw, bx, by, bz, s int32
	var bA, ag, bB, ah, bC, bD, t, bE, ai, aj, bF, bG, G, bH, ak, bI int32
	var bJ, bK, H, bL, bM, bN, I, J, bO, bP, bQ, bR, bS, al, bT, bU int32
	var bV, bW, bX, am, bY, bZ, b0, u, b1, b2, b3, K, b4, v, b5, b6 int32
	var b7, w, x, b8, b9, ca, cb, cc, cd, L, ce, cf, cg, y, N, O int32
	var ch, ci, cj, ck, cl, cm, cn, P, co, an, cp, cq, Q, cr, ao, cs int32
	var ct, ap, aq, cu, cv, cw, cx, cy, cz, R, cA, cB, cC, cD, cE, ar int32
	var h, cF, cG, z, cH, cI, cJ, as, cK, i, j, k, l, cL, cM, cN int32
	var cO, cP, cQ, A, cR, cS, cT int32
	var cU, g, cV, S, n int64
	B = 0
	at = m.G1
	if at == 2 {
		goto h
	}
	p = l0
	q = B
	T = B
	g = 0
i:
	aB = m.G1
	if aB == 2 {
		goto j
	}
	f = B
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	e = T
m:
	aK = m.G1
	V = 0
	if base.B2i32(aK == V)|base.B2i32(f == V) != 0 {
		goto n
	}
	F = p
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	d = F
q:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	u = q
u:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	K = u
w:
	b4 = m.G1
	if b4 != 0 {
		goto x
	}
	v = base.B2i32(K != -1)
y:
	b5 = m.G1
	if b5 == 0 {
		goto z
	}
	w = d
	x = e
A:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	cE = m.G1
	if cE == 0 {
		goto D
	}
	ar = w
	h = x
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
	z = ar
	S = g
G:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	as = z
I:
	cK = m.G1
	if cK == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cU = *(*int64)(unsafe.Add(a, uint32(o)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = ay
	q = aA
	T = az
	g = cU
	goto i
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = l
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = n
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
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
	f = aH
	goto k
l:
	aJ = m.G0
	U = aJ - 144
	m.G0 = U
	e = U
	goto m
n:
	W = 0
	aL = m.G1
	if aL == 2 {
		goto K
	}
	c = p
L:
	aS = m.G1
	if aS == 2 {
		goto M
	}
	C = W
N:
	aZ = m.G1
	if aZ != 0 {
		goto O
	}
	D = base.B2i32(c == 0)
P:
	a0 = m.G1
	a1 = m.G1
	if a1 != 0 {
		goto Q
	}
	if D != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&2048 != 0 {
		goto b
	}
	Y = base.B2i32(X&16415 != 16389)
R:
	if Y != 0 {
		goto S
	}
	Z = 1
T:
	E = 0
	a2 = m.G1
	if base.B2i32(a2 == E)|base.B2i32(C == E) != 0 {
		goto U
	}
	aa = E
V:
	if aa != 0 {
		goto W
	}
X:
	a4 = m.G1
	if a4 == 0 {
		goto Y
	}
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(C == 1) != 0 {
		goto Z
	}
aa:
	a7 = m.G1
	if a7 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bi = m.G1
	if bi == 1 {
		i = p
		j = q
		k = e
		n = g
		l = 0
		goto a
	}
	F = ae
	goto o
K:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	c = aR
	goto L
e:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ac
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + ad
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = c
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + ad
	ae = 0
	goto d
M:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	C = aY
	goto N
O:
	D = W
	goto P
Q:
	Y = D
	goto R
S:
	Z = a0
	goto T
U:
	aa = Z
	goto V
W:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		ac = 0
		goto e
	}
	goto X
Y:
	ae = c
	goto d
Z:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a6 = m.G1
	if a6 == ab {
		ac = ab
		goto e
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bk = *(*int32)(unsafe.Add(a, uint32(F+12)))
	d = bk
	goto q
r:
	af = 0
	bm = m.G1
	if bm == 2 {
		goto ac
	}
	r = d
ad:
	bt = m.G1
	if bt == 2 {
		goto ae
	}
	s = af
af:
	bA = m.G1
	if bA != 0 {
		goto ag
	}
	ag = base.B2i32(r == 0)
ah:
	bB = m.G1
	if bB == 0 {
		goto ai
	}
	t = r
aj:
	bE = m.G1
	ai = 0
	if base.B2i32(bE == ai)|base.B2i32(s == ai) != 0 {
		goto ak
	}
al:
	bG = m.G1
	if bG == 0 {
		goto am
	}
	G = t
an:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(s == 1) != 0 {
		goto ao
	}
ap:
	bJ = m.G1
	if bJ == 0 {
		goto aq
	}
	H = G
ar:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(s == 2) != 0 {
		goto as
	}
at:
	bN = m.G1
	if bN == 0 {
		goto au
	}
f:
	am = 1
	bY = m.G1
	if bY == am {
		i = d
		j = q
		k = e
		n = g
		l = am
		goto a
	}
	goto s
ac:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	r = bs
	goto ad
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = J
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + al
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = I
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + al
	goto f
ae:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	s = bz
	goto af
ag:
	ag = af
	goto ah
ai:
	if ag != 0 {
		bD = *(*int32)(unsafe.Add(a, _consts[15]))
		t = bD
		goto aj
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r+8)))
	bC = base.B2i32(ah < 0)
	if ah < 0 {
		G = bC
		goto an
	}
	goto f
ak:
	aj = 0
	m.StepsLeft = b - 1
	Fn3993(m, t, 16848498, aj)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		I = t
		J = aj
		goto c
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bI = m.G1
	if bI == ak {
		I = G
		J = ak
		goto c
	}
	goto ap
aq:
	bK = *(*int32)(unsafe.Add(a, _consts[15]))
	H = bK
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3993(m, H, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		I = H
		J = 2
		goto c
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	u = b0
	goto u
v:
	m.StepsLeft = b - 1
	b2 = Fn9692(m, u, e)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = d
		j = u
		k = e
		n = g
		l = 2
		goto a
	}
	K = b2
	goto w
x:
	v = K
	goto y
z:
	if v != 0 {
		ar = d
		h = e
		goto E
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[36]))
	b7 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	w = b7
	x = b6
	goto A
B:
	b9 = m.G1
	if b9 == 2 {
		goto av
	}
	y = 16877190
	N = x
	O = w
aw:
	ch = m.G1
	if ch == 2 {
		goto ax
	}
	P = 0
ay:
	co = m.G1
	an = 0
	if base.B2i32(co == an)|base.B2i32(P == an) != 0 {
		goto az
	}
	Q = y
aA:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(P == 1) != 0 {
		goto aB
	}
aC:
	ct = m.G1
	if ct == 0 {
		goto aD
	}
aE:
	cD = m.G1
	if cD == 1 {
		i = w
		j = v
		k = x
		n = g
		l = 3
		goto a
	}
	goto C
av:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 12
	cd = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	cf = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(L)+8))
	y = ce
	N = cf
	O = cg
	goto aw
g:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aq
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ap
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = O
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 12
	goto aE
ax:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	P = cn
	goto ay
az:
	m.StepsLeft = b - 1
	cp = Fn4099(m, y, N, O)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		ap = y
		aq = 0
		goto g
	}
	Q = cp
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4122(m, Q)
	a = m.M
	b = m.StepsLeft
	ao = 1
	cs = m.G1
	if cs == ao {
		ap = Q
		aq = ao
		goto g
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cV = *(*int64)(unsafe.Add(a, uint32(h)+104))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+112))
	z = cG
	S = cV
	goto G
H:
	m.StepsLeft = b - 1
	cI = Fn8213(m, S, z)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		i = z
		j = v
		k = h
		n = S
		l = 4
		goto a
	}
	as = cI
	goto I
J:
	m.G0 = h + 144
	m.StepsLeft = b
	return as
}
func Fn4463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, R, S, T, U, V, d, W, X, Y, Z, aa, ab, e, j, k int32
	var t, u, v, ac, ad, ae, af, ag, ah, ai, p, aj, ak, l, w, x int32
	var al, am, an, n, h, q, ao, y, z, ap, aq, c, ar, as, A, f int32
	var r, o, s, at, B, C, D, E, au, F, G, H, I, J, av, K int32
	var aw, ax, L, N, O, P, Q, ay, az, aA, aB, aC, aD, g, aE, aF int32
	var aG int32
	i = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	e = l0
	j = l1
	k = l2
	t = i
	u = i
	v = i
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	p = i
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	n = t
	h = u
	q = v
h:
	ao = m.G1
	y = 0
	if base.B2i32(ao == y)|base.B2i32(p == y) != 0 {
		goto i
	}
	c = k
j:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if c&3 != 0 {
		r = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&31 != 26 {
		r = f
		goto a
	}
	if f&127002 == 53274 {
		r = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f & -131078
	C = f
	D = A
	E = h
l:
	au = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	F = C
	G = D
	H = E
	I = base.B2i32(au&64 == 0)
m:
	if I != 0 {
		goto n
	}
	J = 1
o:
	if J != 0 {
		goto p
	}
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 24
	V = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = W
	j = ab
	k = X
	t = Y
	u = Z
	v = aa
	goto d
b:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = Q
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 24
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
	l = ak - 16
	m.G0 = l
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	x = 12
	al = *(*int32)(unsafe.Add(a, uint32(w+28)))
	am = *(*int32)(unsafe.Add(a, uint32(al+x)))
	an = *(*int32)(unsafe.Add(a, uint32(am+328)))
	n = l
	h = an
	q = l + x
	goto h
i:
	z = 1
	m.StepsLeft = b - 1
	ap = Fn4460(m, h, e, j, z, k, q)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == z {
		L = e
		N = j
		O = k
		P = h
		Q = 0
		goto b
	}
	c = ap
	goto j
k:
	F = e
	G = j
	H = h
	I = e
	goto m
a:
	o = int32(uint32(A-12) >> 2)
	s = 127
	at = base.B2i32(uint32(o) < uint32(s))
	if uint32(o) < uint32(s) {
		goto s
	}
	B = s
t:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = B<<19 | 1610612736
	C = r
	D = o
	E = at
	goto l
s:
	B = o
	goto t
n:
	J = ar
	goto o
p:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(p == 1) != 0 {
		goto u
	}
v:
	goto q
u:
	m.StepsLeft = b - 1
	Fn4461(m, c)
	a = m.M
	b = m.StepsLeft
	K = 1
	aw = m.G1
	if aw == K {
		L = F
		N = G
		O = c
		P = H
		Q = K
		goto b
	}
	goto v
r:
	m.G0 = n + 16
	m.StepsLeft = b
	return c
}
func Fn4656(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ag, ah, ai, aj, ak, o, al, am, H, I, an, ao, ap, aq, ar int32
	var as, at, J, au, av, p, q, K, r, L, aw, g, ax, h, ay, az int32
	var N, aA, aB, aC, aD, O, aE, P, aF, d, Q, aG, e, aH, aI, aJ int32
	var f, aK, aL, aM, s, t, u, v, w, aN, R, i, aO, aP, aQ, aR int32
	var aS, j, aT, aU, aV, S, T, U, aW, aX, aY, aZ, a0, a1, a2, x int32
	var a3, a4, y, V, a5, k, l, z, a6, W, a7, a8, c, a9, A, ba int32
	var bb, bc, X, bd, be, Y, Z, aa, bf, bg, bh, bi, bj, bk, n, bl int32
	var bm, bn, ab, bo, ac, bp, bq, br, bs, bt, bu, bv, B, bw, bx, by int32
	var bz, ad, C, ae, bA, af, D, E, bB, F float64
	G = 0
	ag = m.G1
	if ag == 2 {
		goto g
	}
	H = l0
	I = G
	ad = float64(0)
h:
	an = m.G1
	if an == 2 {
		goto i
	}
	J = G
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	v = H
	w = I
	E = ad
l:
	aN = m.G1
	R = 0
	if base.B2i32(aN == R)|base.B2i32(J == R) != 0 {
		goto m
	}
	ac = v
n:
	bp = m.G1
	if bp == 0 {
		goto o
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
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	bz = *(*float64)(unsafe.Add(a, uint32(o)+4))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	H = al
	I = am
	ad = bz
	goto h
p:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(B))) = v
	*(*float64)(unsafe.Add(a, uint32(B)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = w
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 16
	m.StepsLeft = b
	return 0
i:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	J = at
	goto j
k:
	av = m.G0
	p = av - 16
	m.G0 = p
	q = 0
	C = float64(0)
	K = *(*int32)(unsafe.Add(a, _consts[40]))
	if K == q {
		goto q
	}
	g = K
r:
	if g != 0 {
		goto s
	}
t:
	h = g
b:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if ay == 1 {
		goto u
	}
v:
	if h == 0 {
		goto w
	}
	O = h + 328
x:
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aE
y:
	d = P
z:
	Q = *(*int32)(unsafe.Add(a, uint32(d+560)))
	aG = base.B2i32(Q == 0)
	if Q == 0 {
		u = aG
		D = C
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+584)))
	aH = base.B2i32(e == 0)
	if e == 0 {
		u = aH
		D = C
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+588)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d+568)))
	f = 0
	ae = C
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == 0 {
		s = f
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+580)))
	if aK != e {
		s = f
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+576)))
	aM = base.I32_rem_u_s(aL+f, e)
	s = aM
d:
	bA = *(*float64)(unsafe.Add(a, uint32(aJ+s*104+8)))
	af = base.F64_add(ae, bA)
	t = f + 1
	if e != t {
		f = t
		ae = af
		goto A
	}
	u = t
	D = af
c:
	v = u
	w = p
	E = D
	goto l
B:
	aF = *(*int32)(unsafe.Add(a, uint32(g+328)))
	d = aF
	goto z
q:
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = r
	if r == 0 {
		h = q
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if L == 0 {
		h = q
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(L+12)))
	g = aw
	goto r
s:
	ax = *(*int32)(unsafe.Add(a, _consts[43]))
	if ax == 0 {
		goto B
	}
	goto t
u:
	az = *(*int32)(unsafe.Add(a, _consts[42]))
	N = az + 616
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	if aA != 0 {
		O = N
		goto x
	}
	goto v
w:
	aB = *(*int32)(unsafe.Add(a, _consts[42]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+32)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+328)))
	P = aD
	goto y
m:
	i = 0
	aO = m.G1
	if aO == 2 {
		goto C
	}
	F = E
	S = i
	T = i
	U = i
D:
	aW = m.G1
	if aW == 2 {
		goto E
	}
	x = i
F:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
	k = S
	l = T
	z = U
H:
	a6 = m.G1
	W = 0
	if base.B2i32(a6 == W)|base.B2i32(x == W) != 0 {
		goto I
	}
	c = k
J:
	a9 = m.G1
	if a9 == 0 {
		goto K
	}
	A = l
L:
	ba = m.G1
	if ba == 0 {
		goto M
	}
N:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
a:
	be = m.G1
	if be == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bo = m.G1
	if bo == 1 {
		goto p
	}
	ac = ab
	goto n
C:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aS)))
	bB = *(*float64)(unsafe.Add(a, uint32(j)))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	F = bB
	S = aV
	T = aT
	U = aU
	goto D
f:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aa
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*float64)(unsafe.Add(a, uint32(n))) = F
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = z
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	ab = 0
	goto e
E:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	x = a2
	goto F
G:
	a4 = m.G0
	y = a4 - 16
	m.G0 = y
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = V
	a5 = *(*int32)(unsafe.Add(a, _consts[34]))
	k = V
	l = a5
	z = y
	goto H
I:
	m.StepsLeft = b - 1
	a7 = Fn4462(m, k, l, 4, 20)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		Y = k
		Z = l
		aa = 0
		goto f
	}
	c = a7
	goto J
K:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = F
	A = base.B2i32(c == 0)
	goto L
M:
	if A != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bb&8 != 0 {
		goto a
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	bd = m.G1
	if bd == X {
		Y = c
		Z = A
		aa = X
		goto f
	}
	goto a
P:
	m.G0 = z + 16
	ab = c
	goto e
o:
	m.G0 = w + 16
	m.StepsLeft = b
	return ac
}
func Fn4659(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ap, aq, ar, as, at, q, au, av, aw, d, R, S, ax, ay, az int32
	var aA, aB, aC, aD, T, aE, aF, aG, aH, aI, r, s, t, aJ, U, aK int32
	var aL, aM, aN, aO, u, aP, aQ, aR, h, v, e, aS, aT, aU, aV, aW int32
	var aX, aY, i, aZ, V, w, a0, a1, a2, a3, a4, j, a5, a6, a7, a8 int32
	var x, y, z, A, a9, ba, bb, bc, bd, be, bf, B, bg, W, bh, bi int32
	var c, bj, X, bk, bl, Y, C, bm, Z, bn, bo, aa, ab, ac, bp, bq int32
	var br, bs, bt, bu, k, bv, bw, bx, ad, by, l, bz, ae, bA, bB, bC int32
	var bD, bE, D, bF, bG, bH, E, F, af, bI, bJ, bK, bL, bM, bN, bO int32
	var G, bP, bQ, f, bR, n, o, bS, ag, bT, bU, ah, bV, p, bW, H int32
	var bX, bY, ai, bZ, aj, ak, b0, b1, b2, b3, b4, b5, I, b6, b7, b8 int32
	var al, am, b9, J, ca, cb, cc, cd, ce, cf, cg, ch, K, ci, cj, ck int32
	var cl, cm, cn, co, cp, an, cq, cr, cs, ct, cu, cv, cw, ao, cx, cy int32
	var cz, cA, cB, cC, cD, L, N, O, cE, cF, cG, cH, cI, cJ, P, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, Q, cV, cW, cX int32
	g = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	d = l0
	R = g
	S = g
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	T = g
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	r = d
	s = R
	t = S
k:
	aJ = m.G1
	U = 0
	if base.B2i32(aJ == U)|base.B2i32(T == U) != 0 {
		goto l
	}
m:
	cO = m.G1
	if cO == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d = au
	R = aw
	S = av
	goto g
o:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = s
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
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
	T = aD
	goto i
j:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	r = aI
	s = aG
	t = aF
	goto k
l:
	aK = m.G1
	if aK == 2 {
		goto p
	}
	h = s
	v = r
	e = t
q:
	aS = m.G1
	if aS == 2 {
		goto r
	}
	i = g
s:
	aZ = m.G1
	V = 0
	if base.B2i32(aZ == V)|base.B2i32(i == V) != 0 {
		goto t
	}
	l = h
u:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	J = e
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	cD = m.G1
	if cD == 0 {
		goto z
	}
A:
	cN = m.G1
	if cN == 1 {
		goto o
	}
	goto m
p:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+8))
	h = aQ
	v = aR
	e = aP
	goto q
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = O
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(P))) = N
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = v
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	goto A
r:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	i = aY
	goto s
t:
	w = 0
	a0 = m.G1
	if a0 == 2 {
		goto B
	}
	x = h
	y = v
	z = w
	A = w
C:
	a9 = m.G1
	if a9 == 2 {
		goto D
	}
	B = w
E:
	bg = m.G1
	W = 0
	if base.B2i32(bg == W)|base.B2i32(B == W) != 0 {
		goto F
	}
	c = A
G:
	bj = m.G1
	if bj == 0 {
		goto H
	}
	C = z
I:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(B == 1) != 0 {
		goto J
	}
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	by = m.G1
	if by == 1 {
		L = h
		N = e
		O = 0
		goto a
	}
	l = ad
	goto u
B:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 16
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = a5
	y = a8
	z = a6
	A = a7
	goto C
c:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ac
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ab
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 16
	ad = 0
	goto b
D:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	B = bf
	goto E
F:
	m.StepsLeft = b - 1
	bh = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		aa = z
		ab = A
		ac = 0
		goto c
	}
	c = bh
	goto G
H:
	X = c + 16
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bk&32 != 0 {
		goto M
	}
	Y = X
N:
	C = Y
	goto I
M:
	bl = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bl
	goto N
J:
	m.StepsLeft = b - 1
	Fn7445(m, c, C, x, y)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bn = m.G1
	if bn == Z {
		aa = C
		ab = c
		ac = Z
		goto c
	}
	goto K
L:
	ad = c
	goto b
v:
	ae = 0
	bA = m.G1
	if bA == 2 {
		goto O
	}
	E = e
	F = l
	af = ae
P:
	bI = m.G1
	if bI == 2 {
		goto Q
	}
	G = ae
R:
	bP = m.G1
	if bP == 0 {
		goto S
	}
	n = F
	o = af
T:
	bS = m.G1
	ag = 0
	if base.B2i32(bS == ag)|base.B2i32(G == ag) != 0 {
		goto U
	}
	ah = n
V:
	bV = m.G1
	if bV != 0 {
		goto W
	}
	p = o + 8
X:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(G == 1) != 0 {
		goto Y
	}
	ai = p
Z:
	bZ = m.G1
	if bZ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = 1
	b9 = m.G1
	if b9 == am {
		L = l
		N = e
		O = am
		goto a
	}
	J = al
	goto w
O:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	bG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = bF
	F = bH
	af = bG
	goto P
e:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ak
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = o
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 12
	al = 0
	goto d
Q:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	G = bO
	goto R
S:
	bQ = m.G0
	f = bQ - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	bR = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bR
	n = f + 8
	o = f
	goto T
U:
	m.StepsLeft = b - 1
	bT = Fn7606(m, n)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		aj = n
		ak = 0
		goto e
	}
	ah = bT
	goto V
W:
	p = ah
	goto X
Y:
	H = 1
	m.StepsLeft = b - 1
	bX = Fn6087(m, H, p, E)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == H {
		aj = p
		ak = H
		goto e
	}
	ai = bX
	goto Z
aa:
	m.G0 = o + 16
	al = ai
	goto d
x:
	cb = m.G1
	if cb == 2 {
		goto ab
	}
	K = J
ac:
	ci = m.G1
	cj = m.G1
	if cj == 2 {
		goto ad
	}
	an = 0
ae:
	if base.B2i32(ci == 0)|base.B2i32(an == 0) != 0 {
		goto af
	}
ag:
	cr = m.G1
	if cr == 0 {
		goto ah
	}
ai:
	cC = m.G1
	if cC == 1 {
		L = l
		N = J
		O = 2
		goto a
	}
	goto y
ab:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	K = ch
	goto ac
aj:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + ao
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = K
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + ao
	goto ai
ad:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	an = cp
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4134(m, K, 6, 10)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto aj
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aB, aC, aD, aE, aF, f, aG, aH, aI, aJ, aK, aL, c, p, D int32
	var E, F, G, aM, aN, aO, aP, aQ, aR, aS, q, aT, r, aU, aV, T int32
	var aW, U, aX, s, V, t, l, n, aY, W, u, aZ, a0, a1, a2, a3 int32
	var g, a4, a5, a6, a7, a8, a9, h, v, w, X, Y, Z, ba, bb, bc int32
	var bd, be, bf, bg, H, bh, bi, x, aa, ab, bj, bk, bl, y, o, I int32
	var bm, ac, ad, bn, bo, d, bp, bq, ae, i, J, z, K, br, af, ag int32
	var ah, ai, bs, aj, ak, al, am, an, bt, ao, bu, bv, ap, aq, ar, as int32
	var at, bw, bx, by, bz, bA, bB, j, bC, bD, bE, au, bF, e, bG, bH int32
	var A, av, L, bI, bJ, aw, bK, ax, B, ay, az, aA, bL, bM, bN, N int32
	var O, P, Q, R, bO, bP, bQ, bR, bS, bT, k, bU, bV, bW int32
	var S int64
	C = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	c = l0
	p = l1
	D = l2
	E = l3
	F = C
	G = C
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	q = C
i:
	aT = m.G1
	if aT != 0 {
		goto j
	}
	r = base.B2i32(E == 0)
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	t = r
	l = F
	n = G
m:
	aY = m.G1
	W = 0
	if base.B2i32(aY == W)|base.B2i32(q == W) != 0 {
		goto n
	}
	e = t
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	L = l
q:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	ax = c
s:
	B = ax
	ay = e
	az = L
	aA = n
t:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(q == 2) != 0 {
		goto u
	}
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aG
	p = aL
	D = aH
	E = aI
	F = aJ
	G = aK
	goto g
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = R
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = Q
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	m.StepsLeft = b
	return 0
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	q = aS
	goto i
j:
	r = E
	goto k
l:
	if r != 0 {
		B = c
		ay = r
		az = F
		aA = G
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&32768 == 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+28)))
	U = aW
y:
	aX = base.I32_div_s(p, int32(2))
	s = U + aX
	if 4 < uint32(s) {
		goto c
	}
	if uint32(s) <= 2 {
		goto c
	}
	V = s<<3 + 20
z:
	t = V
	l = s
	n = aV
	goto m
c:
	V = 40
	goto z
x:
	U = int32(uint32(T)>>16) & 15
	goto y
n:
	u = 0
	aZ = m.G1
	if aZ == 2 {
		goto A
	}
	h = n
	v = 8
	w = t
	X = u
	Y = u
	Z = u
B:
	ba = m.G1
	if ba == 2 {
		goto C
	}
	H = u
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	y = X
	o = Y
	I = Z
F:
	bm = m.G1
	ac = 0
	if base.B2i32(bm == ac)|base.B2i32(H == ac) != 0 {
		goto G
	}
	d = w
H:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto I
	}
	ae = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if d&3 != 0 {
		J = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i&31 != 26 {
		J = i
		goto b
	}
	if i&127002 == 53274 {
		J = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i & -131078
	ag = i
	ah = ae
	ai = o
J:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	aj = ag
	ak = ah
	al = ai
	am = base.B2i32(bs&64 == 0)
K:
	if am != 0 {
		goto L
	}
	an = 1
M:
	if an != 0 {
		goto N
	}
O:
	bv = m.G1
	if bv == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bF = m.G1
	if bF == 1 {
		N = c
		O = t
		P = l
		Q = n
		R = 0
		goto a
	}
	e = au
	goto o
A:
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
	v = a9
	w = a5
	X = a6
	Y = a7
	Z = a8
	goto B
e:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = at
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = I
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 24
	au = 0
	goto d
C:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	H = bg
	goto D
E:
	bi = m.G0
	x = bi - 16
	m.G0 = x
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aa
	ab = 12
	bj = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+ab)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	y = x
	o = bl
	I = x + ab
	goto F
G:
	ad = 1
	m.StepsLeft = b - 1
	bn = Fn4460(m, o, h, v, ad, w, I)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == ad {
		ap = h
		aq = v
		ar = w
		as = o
		at = 0
		goto e
	}
	d = bn
	goto H
I:
	aj = h
	ak = v
	al = o
	am = h
	goto K
b:
	z = int32(uint32(ae-12) >> 2)
	K = 127
	br = base.B2i32(uint32(z) < uint32(K))
	if uint32(z) < uint32(K) {
		goto Q
	}
	af = K
R:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = af<<19 | 1610612736
	ag = J
	ah = z
	ai = br
	goto J
Q:
	af = z
	goto R
L:
	an = bp
	goto M
N:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(H == 1) != 0 {
		goto S
	}
T:
	goto O
S:
	m.StepsLeft = b - 1
	Fn4461(m, d)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bu = m.G1
	if bu == ao {
		ap = aj
		aq = ak
		ar = d
		as = al
		at = ao
		goto e
	}
	goto T
P:
	m.G0 = y + 16
	au = d
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	if 5 <= uint32(l) {
		goto U
	}
	av = l
V:
	L = av
	goto q
U:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bH | 32768
	A = e + 16
	S = 0
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(A))) = S
	av = A
	goto V
r:
	m.StepsLeft = b - 1
	bJ = Fn4746(m, e, c)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bK = m.G1
	if bK == aw {
		N = c
		O = e
		P = L
		Q = n
		R = aw
		goto a
	}
	ax = bJ
	goto s
u:
	m.StepsLeft = b - 1
	Fn4800(m, p, D, B)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		N = B
		O = ay
		P = az
		Q = aA
		R = 2
		goto a
	}
	goto v
w:
	m.StepsLeft = b
	return B
}
func Fn4915(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, N, O, P, Q, R, e, S, T, U, V, W, X, Y, c, w int32
	var x, y, z, A, B, Z, aa, ab, ac, ad, ae, af, i, ag, C, ah int32
	var n, o, ai, D, E, F, p, G, j, q, r, aj, ak, al, k, am int32
	var H, an, ao, g, ap, aq, h, ar, I, as, J, at, au, av, aw, l int32
	var ax, ay, K, az, s, L, aA, aB, aC, t, u, v, aD, aE, aF, aG int32
	var aH, aI, f, aJ, aK, aL int32
	d = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	w = d
	x = d
	y = d
	z = d
	A = d
	B = d
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	i = d
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	n = x
	o = B
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	E = n
	F = z
	p = A
j:
	G = w
	j = E
	q = y
	r = F
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = m.G1
	if aj == 0 {
		goto l
	}
	k = G
m:
	am = m.G1
	H = 0
	if base.B2i32(am == H)|base.B2i32(i == H) != 0 {
		goto n
	}
	g = k
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	h = q
q:
	ar = m.G1
	if h != 0 {
		goto r
	}
	I = 1
s:
	if I != 0 {
		goto t
	}
u:
	av = m.G1
	if av == 0 {
		goto v
	}
	l = h
w:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	K = l
z:
	az = m.G1
	if az == 0 {
		goto A
	}
b:
	aB = m.G1
	if aB == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 28
	R = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	X = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = S
	w = Y
	x = T
	y = U
	z = V
	A = X
	B = W
	goto d
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = v
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 28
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
	i = af
	goto f
g:
	C = c + 12
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	n = base.B2i32(ah <= 0)
	o = C
	goto h
i:
	if n != 0 {
		goto b
	}
	D = 0
	E = D
	F = D
	p = c + 16
	goto j
l:
	ak = *(*int32)(unsafe.Add(a, uint32(c+8)))
	al = *(*int32)(unsafe.Add(a, uint32(j+ak)))
	k = al
	goto m
n:
	m.StepsLeft = b - 1
	an = Fn6094(m, k, 8, 16857692, 3409)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		t = k
		u = q
		v = 0
		goto a
	}
	g = an
	goto o
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	h = base.B2i32(aq != 1)
	goto q
r:
	I = ar
	goto s
t:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
D:
	au = m.G1
	if au == 0 {
		K = h
		goto z
	}
	goto u
C:
	m.StepsLeft = b - 1
	Fn4734(m, g, 2778, c)
	a = m.M
	b = m.StepsLeft
	J = 1
	at = m.G1
	if at == J {
		t = g
		u = h
		v = J
		goto a
	}
	goto D
v:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	l = aw
	goto w
x:
	m.StepsLeft = b - 1
	Fn4734(m, g, 2631, l)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		t = g
		u = l
		v = 2
		goto a
	}
	goto y
A:
	s = r + 1
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	aA = base.B2i32(s < L)
	if s < L {
		G = aA
		j = j + 4
		q = K
		r = s
		goto k
	}
	goto b
B:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return aC
}
func Fn4974(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, am, an, ao, ap, aq, o, ar, as, at, au, Q, c, h, i, av int32
	var aw, ax, ay, az, aA, aB, j, aC, d, aD, aE, R, S, D, e, f int32
	var aF, p, E, F, aG, T, aH, aI, U, aJ, V, aK, G, aL, aM, g int32
	var q, aN, H, aO, aP, aQ, aR, aS, W, aT, aU, X, Y, aV, aW, aX int32
	var aY, aZ, a0, a1, Z, a2, a3, aa, a4, ab, r, k, a5, a6, ac, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, ad, bg, bh, bi, ae, af, bj, I int32
	var bk, s, bl, J, bm, bn, bo, bp, bq, K, br, bs, bt, l, ag, ah int32
	var bu, bv, bw, bx, by, bz, bA, ai, bB, bC, bD, L, N, bE, aj, bF int32
	var bG, ak, bH, bI, bJ, bK, bL, bM, bN, O, bO, bP, bQ, al, bR, P int32
	var bS, t, n, u, v, bT, bU, bV, w, x, y, z, A, bW, bX, bY int32
	var bZ, b0, b1, B, b2, b3, b4 int32
	C = 0
	am = m.G1
	if am == 2 {
		goto e
	}
	Q = l0
	c = l1
	h = C
	i = C
f:
	av = m.G1
	if av == 2 {
		goto g
	}
	j = C
h:
	aC = m.G1
	if aC != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	D = d
	e = h
	f = i
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	F = D
n:
	aG = m.G1
	T = 0
	if base.B2i32(aG == T)|base.B2i32(j == T) != 0 {
		goto o
	}
p:
	aI = m.G1
	if aI == 0 {
		goto q
	}
	U = F
r:
	aJ = m.G1
	if aJ == 0 {
		goto s
	}
	g = U
	q = c
t:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	I = g
v:
	bk = m.G1
	if bk != 0 {
		goto w
	}
	s = I + 5
x:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
	P = s
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	t = P
	n = q
	u = e
	v = f
b:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	bV = m.G1
	if bV == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	au = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Q = ar
	c = au
	h = as
	i = at
	goto f
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = A
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(B))) = w
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	m.StepsLeft = b
	return 0
g:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	j = aB
	goto h
i:
	d = Q
	goto j
k:
	if d != 0 {
		t = d
		n = c
		u = h
		v = i
		goto b
	}
	if c&3 != 0 {
		t = d
		n = c
		u = h
		v = i
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE&31 != 12 {
		t = d
		n = c
		u = h
		v = i
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	S = R & -2
	D = S
	e = R
	f = S
	goto l
m:
	p = D
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 17968780 {
		U = p
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if E != 0 {
		p = E
		goto E
	}
	F = E
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17968780)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		w = F
		x = c
		y = e
		z = f
		A = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	V = c + 20
	if e&1 == 0 {
		goto F
	}
	G = V
G:
	aL = *(*int32)(unsafe.Add(a, uint32(G+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	g = int32(uint32(aM)>>8) & 127
	q = G
	goto t
F:
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	G = aK
	goto G
u:
	H = 0
	aO = m.G1
	if aO == 2 {
		goto H
	}
	X = H
	Y = H
I:
	aV = m.G1
	if aV == 2 {
		goto J
	}
	Z = H
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	r = X
	k = Y
M:
	a5 = m.G1
	if a5 == 0 {
		goto N
	}
O:
	a6 = m.G1
	ac = 0
	if base.B2i32(a6 == ac)|base.B2i32(Z == ac) != 0 {
		goto P
	}
Q:
	a8 = m.G1
	if a8 == 0 {
		goto R
	}
S:
	a9 = m.G1
	if a9 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = 1
	bj = m.G1
	if bj == af {
		w = g
		x = q
		y = e
		z = f
		A = af
		goto a
	}
	I = ae
	goto v
H:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 8
	aS = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	aU = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = aU
	Y = aT
	goto I
U:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = k
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = r
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 8
	ae = 0
	goto c
J:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	Z = a1
	goto K
L:
	a3 = m.G0
	aa = a3 - 16
	m.G0 = aa
	if uint32(g) <= 111 {
		goto V
	}
	ab = 0
W:
	r = ab
	k = aa
	goto M
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[44])))
	ab = a4
	goto W
N:
	if r != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	goto O
P:
	m.StepsLeft = b - 1
	Fn4013(m, 16907063, k)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto U
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.G0 = k + 16
	ae = r
	goto c
w:
	s = I
	goto x
y:
	J = 0
	bm = m.G1
	if bm == 2 {
		goto X
	}
	l = s
	ag = J
	ah = J
Y:
	bu = m.G1
	if bu == 2 {
		goto Z
	}
	ai = J
aa:
	bB = m.G1
	if bB == 0 {
		goto ab
	}
	L = ag
	N = ah
ac:
	bE = m.G1
	aj = 0
	if base.B2i32(bE == aj)|base.B2i32(ai == aj) != 0 {
		goto ad
	}
	ak = l
ae:
	bH = m.G1
	if bH == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bR = m.G1
	if bR == 1 {
		w = s
		x = q
		y = e
		z = f
		A = 2
		goto a
	}
	P = al
	goto z
X:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 12
	bq = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	bs = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(K)+8))
	l = br
	ag = bt
	ah = bs
	goto Y
ag:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 12
	al = 0
	goto d
Z:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ai = bA
	goto aa
ab:
	m.StepsLeft = b - 1
	bC = Fn9840(m, l)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, _consts[45]))
	L = bC
	N = bD
	goto ac
ad:
	m.StepsLeft = b - 1
	bF = Fn7961(m, l, L, N)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto ag
	}
	ak = bF
	goto ae
af:
	al = ak
	goto d
A:
	m.StepsLeft = b
	return P
B:
	m.StepsLeft = b - 1
	Fn4020(m, n, 16885251)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		w = t
		x = n
		y = u
		z = v
		A = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4994(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, am, v, w, e int32
	var x, O, f, an, ao, ap, aq, ar, as, at, l, au, av, n, aw, P int32
	var y, ax, ay, az, aA, aB, j, aC, aD, aE, aF, aG, z, A, o, Q int32
	var R, aH, aI, aJ, aK, aL, aM, aN, S, aO, aP, B, T, aQ, aR, aS int32
	var C, D, aT, U, aU, aV, V, aW, aX, aY, aZ, a0, a1, a2, k, a3 int32
	var a4, a5, W, a6, c, a7, g, a8, a9, X, Y, E, p, q, ba, r int32
	var F, G, bb, Z, bc, bd, aa, be, ab, bf, H, s, t, u, bg, bh int32
	var bi, I, J, K, L, N, bj, bk, bl, bm, bn, bo, h, bp, bq, br int32
	i = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	v = l0
	w = l1
	e = i
	x = i
	O = i
	f = i
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	l = i
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	n = O
i:
	aw = m.G1
	P = 0
	if base.B2i32(aw == P)|base.B2i32(l == P) != 0 {
		goto j
	}
	c = x
k:
	a7 = m.G1
	if a7 != 0 {
		goto l
	}
	g = base.B2i32(c == 0)
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	E = e
	p = g
	q = f
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	G = E
q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	aa = G
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	s = aa
	t = p
	u = q
a:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 2) != 0 {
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
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 24
	ag = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = ah
	w = am
	e = ai
	x = ak
	O = aj
	f = al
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
	h = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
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
	l = at
	goto g
h:
	av = *(*int32)(unsafe.Add(a, _consts[46]))
	n = av
	goto i
j:
	y = 0
	ax = m.G1
	if ax == 2 {
		goto z
	}
	z = n
	A = 8
	o = 17968780
	Q = y
	R = y
A:
	aH = m.G1
	if aH == 2 {
		goto B
	}
	S = y
C:
	aO = m.G1
	if aO == 0 {
		goto D
	}
	C = Q
	D = R
E:
	aT = m.G1
	U = 0
	if base.B2i32(aT == U)|base.B2i32(S == U) != 0 {
		goto F
	}
	V = o
G:
	aW = m.G1
	if aW == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = m.G1
	if a6 == 1 {
		I = e
		J = x
		K = n
		L = f
		N = 0
		goto b
	}
	c = W
	goto k
z:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	z = aC
	A = aD
	o = aE
	Q = aG
	R = aF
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
	k = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	W = 0
	goto c
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	S = aN
	goto C
D:
	aP = m.G0
	B = aP - 16
	m.G0 = B
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = T
	aQ = *(*int32)(unsafe.Add(a, uint32(T+28)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+328)))
	C = aS
	D = B
	goto E
F:
	m.StepsLeft = b - 1
	aU = Fn4474(m, C, z, A, o)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto I
	}
	V = aU
	goto G
H:
	m.G0 = D + 16
	W = V
	goto c
l:
	g = n
	goto m
n:
	if g != 0 {
		s = e
		t = g
		u = f
		goto a
	}
	if c&3 != 0 {
		s = e
		t = g
		u = f
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&31 != 12 {
		s = e
		t = g
		u = f
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = X & -2
	E = Y
	p = Y
	q = X
	goto o
p:
	r = E
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 17968780 {
		aa = r
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if F != 0 {
		r = F
		goto J
	}
	G = F
	goto q
r:
	m.StepsLeft = b - 1
	Fn4019(m, p, 17968780)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bc = m.G1
	if bc == Z {
		I = G
		J = c
		K = p
		L = q
		N = Z
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ab = c + 20
	if q&1 == 0 {
		goto K
	}
	H = ab
L:
	*(*int32)(unsafe.Add(a, uint32(H))) = v
	*(*int32)(unsafe.Add(a, uint32(H+4))) = w
	m.StepsLeft = b
	return c
K:
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	H = bf
	goto L
w:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16885251)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		I = s
		J = c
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
func Fn5005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bN, bO, bP, bQ, bR, e, bS, bT, bU, bV, bW, bX, z, A, B int32
	var aX, as, aY, bY, bZ, b0, b1, b2, b3, b4, i, b5, b6, C, D, j int32
	var b7, aZ, at, b8, b9, ca, cb, cc, k, cd, ce, cf, cg, ch, l, au int32
	var a0, a1, E, ci, cj, ck, cl, cm, cn, co, F, cp, cq, a2, n, G int32
	var cr, o, cs, a3, a4, ct, cu, av, cv, H, a5, cw, cx, I, J, cy int32
	var cz, a6, cA, a7, K, a8, a9, cB, ba, aw, ax, cC, cD, L, cE, cF int32
	var cG, bb, bc, cH, ay, az, aA, aB, cI, cJ, cK, cL, cM, cN, p, cO int32
	var cP, cQ, bd, cR, N, cS, O, cT, be, bf, q, cU, aC, cV, aD, cW int32
	var P, cX, cY, cZ, c0, c1, aE, c2, c3, c4, aF, bg, Q, c5, c6, c7 int32
	var c8, c9, da, db, bh, dc, dd, R, S, de, bi, bj, df, dg, bk, dh int32
	var bl, di, dj, dk, dl, dm, dn, aG, do, dp, dq, bm, bn, dr, aH, ds int32
	var T, dt, aI, du, dv, dw, dx, dy, r, dz, dA, dB, dC, dD, s, aJ int32
	var bo, bp, U, dE, dF, dG, dH, dI, dJ, dK, V, dL, dM, bq, t, W int32
	var dN, u, dO, br, bs, dP, dQ, aK, dR, X, bt, dS, dT, Y, Z, dU int32
	var dV, bu, dW, bv, aa, bw, bx, dX, by, aL, aM, dY, dZ, ab, d0, d1 int32
	var d2, bz, bA, d3, aN, aO, aP, aQ, d4, d5, d6, d7, d8, d9, v, ea int32
	var eb, ec, bB, ed, ac, ee, f, bC, ef, eg, ad, eh, ei, ej, ek, el int32
	var ae, em, en, eo, ep, d, aR, bD, aS, eq, er, es, et, eu, ev, ew int32
	var w, ex, ey, bE, c, ez, bF, bG, bH, eA, eB, g, eC, af, eD, bI int32
	var ag, x, eE, ah, eF, eG, bJ, eH, ai, eI, bK, bL, eJ, aT, aU, eK int32
	var eL, eM, eN, eO, eP, bM, aV, eQ, eR, eS, aW, eT, eU, eV, aj, ak int32
	var al, am, eW, eX, eY, eZ, e0, e1, an, e2, e3, e4, e5, ao, e6, ap int32
	var aq, ar, e7, e8, e9, fa, fb, fc, h, fd, fe, ff int32
	y = 0
	bN = m.G1
	if bN == 2 {
		goto j
	}
	z = l0
	A = l1
	B = l2
	aX = y
	as = y
	aY = y
k:
	bY = m.G1
	if bY == 2 {
		goto l
	}
	i = y
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	D = aX
	j = aY
o:
	b7 = m.G1
	aZ = 0
	if base.B2i32(b7 == aZ)|base.B2i32(i == aZ) != 0 {
		goto p
	}
	N = D
q:
	cS = m.G1
	if cS != 0 {
		goto r
	}
	O = base.B2i32(N != -1)
s:
	cT = m.G1
	if cT == 0 {
		goto t
	}
	be = O
u:
	bf = N
	q = be
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = m.G1
	if cU == 0 {
		goto w
	}
	aD = bf
x:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	aH = aD
z:
	ds = m.G1
	if ds == 0 {
		goto A
	}
	T = q
B:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	ac = aH
D:
	ee = m.G1
	if base.B2i32(ee == 0)&base.B2i32(ac == -1) != 0 {
		bf = ac
		q = T
		goto v
	}
	f = ac
	bC = T
E:
	ef = m.G1
	if base.B2i32(ef == 0)&base.B2i32(2 < uint32(f)) != 0 {
		ao = f
		goto c
	}
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
G:
	ao = f
c:
	e6 = m.G1
	if e6 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 24
	bR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = bS
	A = bX
	B = bT
	aX = bU
	as = bV
	aY = bW
	goto k
a:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = ar
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = j
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 24
	m.StepsLeft = b
	return 0
l:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	i = b4
	goto m
n:
	b6 = m.G0
	C = b6 - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = B
	D = C + 16
	j = C
	goto o
p:
	at = 0
	b8 = m.G1
	if b8 == 2 {
		goto I
	}
	l = z
	au = A
	a0 = D
	a1 = at
	E = at
J:
	ci = m.G1
	if ci == 2 {
		goto K
	}
	F = at
L:
	cp = m.G1
	if cp == 0 {
		goto M
	}
	n = a0
	G = a1
N:
	cr = m.G1
	if cr == 0 {
		goto O
	}
	o = G
P:
	cs = m.G1
	a3 = 0
	if base.B2i32(cs == a3)|base.B2i32(F == a3) != 0 {
		goto Q
	}
	av = l
R:
	cv = m.G1
	if cv == 0 {
		K = av
		a8 = o
		a9 = E
		goto S
	}
	H = av
	a5 = o
T:
	cw = m.G1
	if cw == 0 {
		goto U
	}
	I = a5
	J = E
V:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(F == 1) != 0 {
		goto W
	}
	a7 = H
X:
	K = a7
	a8 = I
	a9 = J
S:
	cB = m.G1
	if cB == 0 {
		goto Y
	}
	aw = a8
	ax = a9
Z:
	cC = m.G1
	if cC == 0 {
		goto aa
	}
	L = aw
ab:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(F == 2) != 0 {
		goto ac
	}
	bb = L
ad:
	bc = bb
ae:
	cH = m.G1
	if cH == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		ap = D
		aq = as
		ar = 0
		goto a
	}
	N = bd
	goto q
I:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 20
	cc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	ce = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = cd
	au = ch
	a0 = ce
	a1 = cf
	E = cg
	goto J
d:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aB
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aA
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	bd = 0
	goto f
K:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	F = co
	goto L
M:
	cq = m.G0
	a2 = cq - 16
	m.G0 = a2
	n = a2
	G = 0
	goto N
O:
	if G != 0 {
		H = l
		a5 = G
		goto T
	}
	o = n + 12
	goto P
Q:
	a4 = 1
	m.StepsLeft = b - 1
	ct = Fn9729(m, l, o, 18890516, 18890520, a4)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == a4 {
		ay = l
		az = o
		aA = E
		aB = 0
		goto d
	}
	av = ct
	goto R
U:
	cx = *(*int32)(unsafe.Add(a, _consts[47]))
	I = n + 12
	J = cx
	goto V
W:
	m.StepsLeft = b - 1
	cz = Fn9748(m, H, I, 18890516, J)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cA = m.G1
	if cA == a6 {
		ay = H
		az = I
		aA = J
		aB = a6
		goto d
	}
	a7 = cz
	goto X
Y:
	ba = -1
	aw = ba
	ax = base.B2i32(K != ba)
	goto Z
aa:
	if ax != 0 {
		cD = *(*int32)(unsafe.Add(a, _consts[48]))
		L = cD
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 44
	bc = aw
	goto ae
ac:
	m.StepsLeft = b - 1
	cF = Fn9719(m, K, L, au)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		ay = K
		az = L
		aA = ax
		aB = 2
		goto d
	}
	bb = cF
	goto ad
af:
	m.G0 = n + 16
	bd = bc
	goto f
r:
	O = as
	goto s
t:
	if O != 0 {
		f = N
		bC = O
		goto E
	}
	be = 0
	goto u
w:
	aC = -1
	cV = *(*int32)(unsafe.Add(a, _consts[36]))
	if cV != 6 {
		ao = aC
		goto c
	}
	if 9999 < uint32(q) {
		ao = aC
		goto c
	}
	aD = aC
	goto x
y:
	P = 0
	cX = m.G1
	if cX == 2 {
		goto ag
	}
	aF = P
	bg = P
	Q = P
ah:
	c5 = m.G1
	if c5 == 2 {
		goto ai
	}
	bh = P
aj:
	dc = m.G1
	if dc == 0 {
		goto ak
	}
	S = bg
al:
	de = m.G1
	bi = 0
	if base.B2i32(de == bi)|base.B2i32(bh == bi) != 0 {
		goto am
	}
	bk = aF
an:
	dh = m.G1
	if dh == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bn = 1
	dr = m.G1
	if dr == bn {
		ap = aD
		aq = q
		ar = bn
		goto a
	}
	aH = bm
	goto z
ag:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = c4
	bg = c3
	Q = c2
	goto ah
ap:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bj
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = Q
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	bm = 0
	goto g
ai:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bh = db
	goto aj
ak:
	dd = m.G0
	R = dd - 16
	m.G0 = R
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(Q)
	S = R
	goto al
am:
	bj = 0
	m.StepsLeft = b - 1
	df = Fn9696(m, S, bj)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto ap
	}
	bk = df
	goto an
ao:
	m.G0 = S + 16
	if bk != 0 {
		goto aq
	}
	bl = 0
ar:
	bm = bl
	goto g
aq:
	bl = Q
	goto ar
A:
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	T = q + 1
	goto B
C:
	aI = 0
	du = m.G1
	if du == 2 {
		goto as
	}
	s = z
	aJ = A
	bo = j
	bp = aI
	U = aI
at:
	dE = m.G1
	if dE == 2 {
		goto au
	}
	V = aI
av:
	dL = m.G1
	if dL == 0 {
		goto aw
	}
	t = bo
	W = bp
ax:
	dN = m.G1
	if dN == 0 {
		goto ay
	}
	u = W
az:
	dO = m.G1
	br = 0
	if base.B2i32(dO == br)|base.B2i32(V == br) != 0 {
		goto aA
	}
	aK = s
aB:
	dR = m.G1
	if dR == 0 {
		aa = aK
		bw = u
		bx = U
		goto aC
	}
	X = aK
	bt = u
aD:
	dS = m.G1
	if dS == 0 {
		goto aE
	}
	Y = bt
	Z = U
aF:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(V == 1) != 0 {
		goto aG
	}
	bv = X
aH:
	aa = bv
	bw = Y
	bx = Z
aC:
	dX = m.G1
	if dX == 0 {
		goto aI
	}
	aL = bw
	aM = bx
aJ:
	dY = m.G1
	if dY == 0 {
		goto aK
	}
	ab = aL
aL:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(V == 2) != 0 {
		goto aM
	}
	bz = ab
aN:
	bA = bz
aO:
	d3 = m.G1
	if d3 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ed = m.G1
	if ed == 1 {
		ap = aH
		aq = T
		ar = 2
		goto a
	}
	ac = bB
	goto D
as:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 20
	dy = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(r)))
	dA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = dz
	aJ = dD
	bo = dA
	bp = dB
	U = dC
	goto at
e:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = aQ
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aP
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 20
	bB = 0
	goto h
au:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	V = dK
	goto av
aw:
	dM = m.G0
	bq = dM - 16
	m.G0 = bq
	t = bq
	W = 0
	goto ax
ay:
	if W != 0 {
		X = s
		bt = W
		goto aD
	}
	u = t + 12
	goto az
aA:
	bs = 1
	m.StepsLeft = b - 1
	dP = Fn9729(m, s, u, 18890516, 18890520, bs)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == bs {
		aN = s
		aO = u
		aP = U
		aQ = 0
		goto e
	}
	aK = dP
	goto aB
aE:
	dT = *(*int32)(unsafe.Add(a, _consts[47]))
	Y = t + 12
	Z = dT
	goto aF
aG:
	m.StepsLeft = b - 1
	dV = Fn9748(m, X, Y, 18890516, Z)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dW = m.G1
	if dW == bu {
		aN = X
		aO = Y
		aP = Z
		aQ = bu
		goto e
	}
	bv = dV
	goto aH
aI:
	by = -1
	aL = by
	aM = base.B2i32(aa != by)
	goto aJ
aK:
	if aM != 0 {
		dZ = *(*int32)(unsafe.Add(a, _consts[48]))
		ab = dZ
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 44
	bA = aL
	goto aO
aM:
	m.StepsLeft = b - 1
	d1 = Fn9719(m, aa, ab, aJ)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		aN = aa
		aO = ab
		aP = aM
		aQ = 2
		goto e
	}
	bz = d1
	goto aN
aP:
	m.G0 = t + 16
	bB = bA
	goto h
F:
	ad = 0
	eh = m.G1
	if eh == 2 {
		goto aQ
	}
	d = f
	aR = ad
	bD = ad
	aS = ad
aR:
	eq = m.G1
	if eq == 2 {
		goto aS
	}
	w = ad
aT:
	ex = m.G1
	if ex == 0 {
		goto aU
	}
	c = bD
aV:
	ez = m.G1
	bF = 0
	if base.B2i32(ez == bF)|base.B2i32(w == bF) != 0 {
		goto aW
	}
	g = aR
aX:
	eC = m.G1
	if eC != 0 {
		goto aY
	}
	af = base.B2i32(g == -1)
aZ:
	eD = m.G1
	if eD == 0 {
		goto a0
	}
	ag = g
	x = af
a1:
	eE = m.G1
	if eE == 0 {
		goto a2
	}
	ah = ag
a3:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(w == 1) != 0 {
		goto a4
	}
	ai = ah
a5:
	eI = m.G1
	if ai != 0 {
		goto a6
	}
	bK = 1
a7:
	if bK == 0 {
		bM = ai
		aV = x
		goto a8
	}
	bL = ai
a9:
	eJ = m.G1
	if eJ == 0 {
		goto ba
	}
	aT = bL
	aU = x
bb:
	eK = m.G1
	if eK == 0 {
		goto bc
	}
bd:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(w == 2) != 0 {
		goto be
	}
bf:
	eP = m.G1
	if eP == 0 {
		goto bg
	}
	bM = aT
	aV = aU
a8:
	eQ = m.G1
	if eQ == 0 {
		goto bh
	}
	aW = d
bi:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(w == 3) != 0 {
		goto bj
	}
bk:
	eV = m.G1
	if eV == 0 {
		goto bl
	}
i:
	e5 = m.G1
	if e5 == 1 {
		ap = f
		aq = bC
		ar = 3
		goto a
	}
	goto G
aQ:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 16
	el = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(ae)))
	en = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	d = em
	aR = ep
	bD = en
	aS = eo
	goto aR
b:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = am
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = al
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 16
	goto i
aS:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	w = ew
	goto aT
aU:
	ey = m.G0
	bE = ey - 48
	m.G0 = bE
	c = bE
	goto aV
aW:
	bG = 1
	bH = 0
	m.StepsLeft = b - 1
	eA = Fn9687(m, d, bG, bH)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == bG {
		aj = d
		ak = aR
		al = aS
		am = bH
		goto b
	}
	g = eA
	goto aX
aY:
	af = aS
	goto aZ
a0:
	if af != 0 {
		aT = g
		aU = af
		goto bb
	}
	bI = g&-2 | base.B2i32(2 < d)
	ag = base.B2i32(bI == g)
	x = bI
	goto a1
a2:
	if ag != 0 {
		bL = ag
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	ah = c + 32
	goto a3
a4:
	m.StepsLeft = b - 1
	eG = Fn9687(m, d, 2, ah)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	eH = m.G1
	if eH == bJ {
		aj = d
		ak = ah
		al = x
		am = bJ
		goto b
	}
	ai = eG
	goto a5
a6:
	bK = eI
	goto a7
ba:
	m.G0 = c + 48
	goto i
bc:
	eL = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	eM = Fn9752(m, eL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eM
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto bd
be:
	m.StepsLeft = b - 1
	Fn4013(m, 16818762, c)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		aj = d
		ak = aT
		al = aU
		am = 2
		goto b
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	eR = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	eS = Fn9752(m, eR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eS
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	aW = c + 16
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn4013(m, 16818702, aW)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		aj = aW
		ak = bM
		al = aV
		am = 3
		goto b
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = j + 32
	m.StepsLeft = b
	return ao
}
func Fn5061(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, N, O, P, Q, R, z, S, T, c, A, U, V, W, X, Y int32
	var Z, aa, d, ab, h, ac, o, k, ad, B, p, ae, C, af, ag, i int32
	var ah, l, ai, D, aj, ak, j, al, am, an, q, ao, ap, n, aq, ar int32
	var as, r, s, at, t, au, av, aw, ax, ay, E, az, aA, F, G, aB int32
	var aC, aD, aE, aF, aG, aH, H, aI, aJ, u, I, v, w, aK, J, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, K, aT, aU, aV, aW, aX, aY, x, aZ int32
	var a0, a1, e, f, g, a2, a3, a4, a5, a6, a7, L, a8, a9, ba int32
	y = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	c = l0
	A = y
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	d = y
g:
	ab = m.G1
	if ab != 0 {
		goto h
	}
	h = base.B2i32(c == 0)
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	k = h
k:
	ad = m.G1
	if k != 0 {
		goto l
	}
	B = 1
m:
	p = 0
	ae = m.G1
	if base.B2i32(ae == p)|base.B2i32(d == p) != 0 {
		goto n
	}
	C = p
o:
	if C != 0 {
		goto p
	}
q:
	ag = m.G1
	if ag == 0 {
		goto r
	}
	l = k
s:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
u:
	ak = m.G1
	if ak == 0 {
		goto v
	}
	j = l
b:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	an = m.G1
	if an == 0 {
		goto y
	}
	q = j
z:
	ao = m.G1
	if ao == 0 {
		goto A
	}
	n = c
B:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
D:
	as = m.G1
	if as == 0 {
		goto E
	}
	r = n
	s = q
F:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	aX = m.G1
	if aX == 0 {
		goto I
	}
	x = r
J:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
L:
	a1 = m.G1
	if a1 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	T = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = S
	A = T
	goto e
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = g
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
	m.StepsLeft = b
	return 0
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	d = aa
	goto g
h:
	h = A
	goto i
j:
	if h != 0 {
		j = h
		goto b
	}
	if c&3 != 0 {
		j = h
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o&2048 != 0 {
		j = o
		goto b
	}
	k = base.B2i32(o&16415 != 16389)
	goto k
l:
	B = ad
	goto m
n:
	C = B
	goto o
p:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		e = c
		f = k
		g = 0
		goto a
	}
	goto q
r:
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if i == 0 {
		q = i
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ah < 0 {
		r = c
		s = i
		goto F
	}
	l = i
	goto s
t:
	m.StepsLeft = b - 1
	Fn5062(m, l)
	a = m.M
	b = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		e = c
		f = l
		g = D
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return c
w:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		e = c
		f = j
		g = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ap = *(*int32)(unsafe.Add(a, _consts[15]))
	n = ap
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, n, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		e = n
		f = q
		g = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	t = 0
	au = m.G1
	if au == 2 {
		goto N
	}
	F = t
	G = t
O:
	aB = m.G1
	if aB == 2 {
		goto P
	}
	H = t
Q:
	aI = m.G1
	if aI == 0 {
		goto R
	}
	v = F
	w = G
S:
	aK = m.G1
	J = 0
	if base.B2i32(aK == J)|base.B2i32(H == J) != 0 {
		goto T
	}
U:
	aM = m.G1
	if aM == 0 {
		goto V
	}
c:
	aW = m.G1
	if aW == 1 {
		e = r
		f = s
		g = 4
		goto a
	}
	goto H
N:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	aA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = aA
	G = az
	goto O
W:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(K))) = w
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = v
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 8
	goto c
P:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	H = aH
	goto Q
R:
	aJ = m.G0
	u = aJ - 16
	m.G0 = u
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = I
	v = I
	w = u
	goto S
T:
	m.StepsLeft = b - 1
	Fn8087(m, v)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto W
	}
	goto U
V:
	m.G0 = w + 16
	goto c
I:
	aY = *(*int32)(unsafe.Add(a, _consts[15]))
	x = aY
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, x, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		e = x
		f = s
		g = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5084(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ay, az, aA, aB, aC, f, aD, aE, aF, aG, aH, aI, c, G, Z int32
	var aa, H, I, aJ, aK, aL, aM, aN, aO, aP, i, aQ, aR, ab, aS, o int32
	var aT, p, aU, ac, q, aV, J, g, ad, ae, af, ag, K, ah, ai, aj int32
	var L, ak, al, aW, j, am, d, k, aX, an, aY, aZ, r, a0, ao, l int32
	var n, a1, a2, a3, a4, s, a5, N, a6, a7, ap, a8, t, u, a9, O int32
	var ba, bb, bc, bd, be, v, bf, bg, bh, bi, w, P, aq, ar, bj, bk int32
	var bl, bm, bn, bo, bp, as, bq, br, bs, Q, R, bt, at, bu, bv, au int32
	var bw, bx, by, bz, bA, bB, bC, x, bD, bE, bF, av, bG, S, bH, bI int32
	var T, U, bJ, bK, bL, bM, bN, bO, y, bP, bQ, bR, bS, V, W, X int32
	var Y, bT, bU, bV, bW, bX, bY, bZ, b0, aw, ax, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, z, ca, cb, cc, cd, ce, A, B, C, D, E, F int32
	var cf, cg, ch, ci, cj, ck, h, cl, cm, cn int32
	_ = b1
	e = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	c = l0
	G = e
	Z = e
	aa = e
	H = e
	I = e
h:
	aJ = m.G1
	if aJ == 2 {
		goto i
	}
	i = e
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	d = Z
	k = aa
l:
	aX = m.G1
	an = 0
	if base.B2i32(aX == an)|base.B2i32(i == an) != 0 {
		goto m
	}
	r = G
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	l = H
	n = I
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	s = r
r:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	ap = c
t:
	a8 = m.G1
	if a8 == 0 {
		goto d
	}
	t = ap
	u = s
u:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	S = t
w:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	T = S
	U = d
y:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
d:
	ce = m.G1
	if ce == 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 24
	aC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = aD
	G = aI
	Z = aE
	aa = aF
	H = aG
	I = aH
	goto h
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = F
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = E
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 24
	m.StepsLeft = b
	return
i:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	i = aP
	goto j
k:
	aR = m.G0
	ab = aR - 16
	m.G0 = ab
	if c&3 == 0 {
		g = c
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aS == 0 {
		goto C
	}
	o = c + 1
	if o&3 == 0 {
		g = o
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aT == 0 {
		j = o
		goto c
	}
	p = c + 2
	if p&3 == 0 {
		g = p
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aU == 0 {
		j = p
		goto c
	}
	ac = 3
	q = c + ac
	if q&ac == 0 {
		g = q
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aV == 0 {
		j = q
		goto c
	}
	J = c + 4
	if J&3 != 0 {
		j = J
		goto c
	}
	g = J
b:
	ad = g - 5
	ae = g - 4
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 4
	ag = ad + af
	K = ae + af
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	ai = -2139062144
	if (16843008-ah|ah)&ai == ai {
		ad = ag
		ae = K
		goto D
	}
	aj = ag
	L = K
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 1
	al = aj + ak
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aW != 0 {
		aj = al
		L = L + ak
		goto E
	}
	j = al
c:
	am = j - c
F:
	d = am
	k = ab
	goto l
C:
	am = 0
	goto F
m:
	m.StepsLeft = b - 1
	aY = Fn6648(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		A = c
		B = G
		C = d
		D = H
		E = I
		F = 0
		goto a
	}
	r = aY
	goto n
o:
	ao = *(*int32)(unsafe.Add(a, _consts[49]))
	l = base.B2i32(r == ao)
	n = ao
	goto p
q:
	if l == 0 {
		goto G
	}
H:
	a4 = *(*int32)(unsafe.Add(a, _consts[50]))
	s = a4
	goto r
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	if 0 <= a3 {
		t = c
		u = r
		goto u
	}
	goto H
s:
	N = 1
	m.StepsLeft = b - 1
	a6 = Fn9814(m, c, N, d, s)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == N {
		A = c
		B = s
		C = d
		D = l
		E = n
		F = N
		goto a
	}
	ap = a6
	goto t
v:
	O = 0
	ba = m.G1
	if ba == 2 {
		goto I
	}
	w = t
	P = d
	aq = O
	ar = O
J:
	bj = m.G1
	if bj == 2 {
		goto K
	}
	as = O
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
	Q = aq
	R = ar
N:
	bt = m.G1
	at = 0
	if base.B2i32(bt == at)|base.B2i32(as == at) != 0 {
		goto O
	}
	au = w
P:
	bw = m.G1
	if bw == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bG = m.G1
	if bG == 1 {
		A = t
		B = u
		C = d
		D = l
		E = n
		F = 2
		goto a
	}
	S = av
	goto w
I:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bf
	P = bg
	aq = bi
	ar = bh
	goto J
R:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Q
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
	av = 0
	goto e
K:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	as = bp
	goto L
M:
	br = *(*int32)(unsafe.Add(a, _consts[51]))
	bs = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = bs
	R = br
	goto N
O:
	m.StepsLeft = b - 1
	bu = Fn7527(m, Q, w, P, R)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto R
	}
	au = bu
	goto P
Q:
	av = au
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = S
	bI = *(*int32)(unsafe.Add(a, _consts[52]))
	T = bI
	U = k + 12
	goto y
z:
	bK = m.G1
	if bK == 2 {
		goto S
	}
	V = u
	W = T
	X = 1
	Y = U
T:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto U
	}
	aw = 0
V:
	if base.B2i32(bT == 0)|base.B2i32(aw == 0) != 0 {
		goto W
	}
X:
	b3 = m.G1
	if b3 == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cd = m.G1
	if cd == 1 {
		A = T
		B = u
		C = U
		D = l
		E = n
		F = 3
		goto a
	}
	goto d
S:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	V = bP
	W = bQ
	X = bR
	Y = bS
	goto T
Y:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Y
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	goto f
U:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aw = b0
	goto V
W:
	ax = 1
	m.StepsLeft = b - 1
	b1 = Fn8649(m, V, W, X, Y, ax)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == ax {
		goto Y
	}
	goto X
A:
	m.G0 = k + 16
	goto B
}
func Fn5115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aq, ar, as, at, au, d, av, aw, ax, ay, az, aA, c, i, r int32
	var s, t, K, aB, aC, aD, aE, aF, aG, aH, j, aI, W, aJ, aK, k int32
	var aL, u, aM, X, aN, aO, Y, L, Z, aP, aQ, l, v, n, aR, aS int32
	var N, aT, aU, aV, aW, aX, aa, aY, aZ, e, ab, a0, a1, a2, a3, a4 int32
	var a5, a6, O, a7, ac, w, ad, a8, x, a9, ae, ba, bb, P, bc, o int32
	var af, bd, be, Q, bf, bg, ag, bh, ah, bi, ai, aj, ak, bj, bk, bl int32
	var bm, bn, bo, al, bp, bq, br, R, am, bs, y, bt, an, f, g, bu int32
	var S, bv, T, ao, bw, z, U, A, bx, by, bz, V, bA, p, B, C int32
	var D, bB, ap, bC, bD, E, F, G, H, I, J, bE, bF, bG, bH, bI int32
	var bJ, h, bK, bL, bM int32
	q = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	c = l0
	i = l1
	r = l2
	s = q
	t = q
	K = q
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	j = q
i:
	aI = m.G1
	W = 0
	if base.B2i32(aI == W)|base.B2i32(j == W) != 0 {
		goto j
	}
	k = K
k:
	aL = m.G1
	if aL != 0 {
		goto l
	}
	u = base.B2i32(c <= 0)
m:
	aM = m.G1
	if aM == 0 {
		goto n
	}
	l = u
	v = s
	n = t
o:
	aR = m.G1
	if aR|v == 0 {
		goto p
	}
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	y = v
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	f = c
	g = y
d:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	z = f
	U = l
	A = n
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	V = z
w:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	p = V
	B = U
	C = g
	D = A
b:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
z:
	bD = m.G1
	if bD == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = av
	i = aA
	r = aw
	s = ax
	t = ay
	K = az
	goto g
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = J
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 24
	m.StepsLeft = b
	return 0
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	j = aH
	goto i
j:
	m.StepsLeft = b - 1
	aJ = Fn6068(m, r)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		E = c
		F = r
		G = s
		H = t
		I = K
		J = 0
		goto a
	}
	k = aJ
	goto k
l:
	u = r
	goto m
n:
	if u != 0 {
		p = c
		B = u
		C = s
		D = t
		goto b
	}
	X = 2
	aN = *(*int32)(unsafe.Add(a, uint32(c<<(uint(X)%32)+i-4)))
	aO = m.G0
	Y = 16
	L = aO - Y
	m.G0 = L
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = Z
	aP = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	m.StepsLeft = b - 1
	aQ = Fn8587(m, aP)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + Y
	l = aN
	v = aQ
	n = X
	goto o
p:
	f = c
	g = 2
	goto d
q:
	N = 0
	aT = m.G1
	if aT == 2 {
		goto B
	}
	e = l
	ab = N
C:
	a0 = m.G1
	if a0 == 2 {
		goto D
	}
	O = N
E:
	a7 = m.G1
	if a7 == 0 {
		goto F
	}
	w = ab
	ad = N
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
	x = w
I:
	a9 = m.G1
	ae = 0
	if base.B2i32(a9 == ae)|base.B2i32(O == ae) != 0 {
		goto J
	}
	P = e
K:
	bc = m.G1
	if bc == 0 {
		goto L
	}
	o = P
	af = x
M:
	bd = m.G1
	if bd == 0 {
		goto N
	}
	Q = af
O:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(O == 1) != 0 {
		goto P
	}
	ah = o
Q:
	bi = m.G1
	if bi == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = 1
	bs = m.G1
	if bs == am {
		E = c
		F = l
		G = v
		H = n
		I = k
		J = am
		goto a
	}
	y = R
	goto r
B:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 8
	aX = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(aa)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e = aY
	ab = aZ
	goto C
e:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ak
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	R = 0
	goto c
D:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	O = a6
	goto E
F:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	w = ac
	ad = ac & 32768
	goto G
H:
	if ad != 0 {
		o = e
		af = w
		goto M
	}
	x = int32(uint32(w)>>16) & 15
	goto I
J:
	m.StepsLeft = b - 1
	ba = Fn4745(m, e, x)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		ai = e
		aj = x
		ak = 0
		goto e
	}
	P = ba
	goto K
L:
	R = P
	goto c
N:
	be = *(*int32)(unsafe.Add(a, uint32(o+28)))
	Q = be
	goto O
P:
	m.StepsLeft = b - 1
	bg = Fn4745(m, o, Q)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bh = m.G1
	if bh == ag {
		ai = o
		aj = Q
		ak = ag
		goto e
	}
	ah = bg
	goto Q
R:
	R = ah
	goto c
s:
	an = c - 1
	if an != 0 {
		f = an
		g = y
		goto d
	}
	p = 0
	B = l
	C = y
	D = n
	goto b
t:
	S = 1
	if 2 <= uint32(f) {
		goto S
	}
	T = n
	ao = S
T:
	if ao != f {
		p = f
		B = S
		C = g
		D = T
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	z = bw
	U = S
	A = T
	goto u
S:
	bv = *(*int32)(unsafe.Add(a, uint32(i+4)))
	T = bv
	ao = 2
	goto T
v:
	m.StepsLeft = b - 1
	by = Fn5240(m, k, z, A, g)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		E = z
		F = U
		G = g
		H = A
		I = k
		J = 2
		goto a
	}
	V = by
	goto w
x:
	m.StepsLeft = b
	return V
y:
	ap = 1
	m.StepsLeft = b - 1
	Fn8601(m, p, ap, 2)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == ap {
		E = p
		F = B
		G = C
		H = D
		I = k
		J = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5132(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aF, aG, aH, aI, aJ, f, aK, aL, aM, aN, aO, J, c, ah, ai int32
	var g, aP, aQ, aR, aS, aT, aU, aV, h, aW, aX, aj, n, d, aY, ak int32
	var al, am, K, aZ, an, o, a0, a1, a2, a3, a4, i, a5, a6, a7, a8 int32
	var a9, e, p, L, ao, N, ba, bb, bc, bd, be, bf, bg, q, bh, bi int32
	var r, s, t, bj, ap, bk, bl, u, bm, aq, bn, bo, bp, O, v, P int32
	var w, bq, br, ar, bs, x, bt, bu, as, bv, Q, R, S, T, bw, bx int32
	var by, bz, bA, bB, j, bC, bD, bE, at, bF, U, bG, y, bH, z, bI int32
	var bJ, bK, au, bL, av, V, bM, A, bN, W, bO, bP, bQ, bR, bS, B int32
	var bT, bU, bV, bW, C, X, aw, ax, bX, bY, bZ, b0, b1, b2, b3, ay int32
	var b4, b5, b6, Y, Z, b7, az, b8, b9, aA, ca, cb, cc, cd, ce, cf int32
	var cg, D, ch, ci, cj, aB, ck, aC, aa, cl, cm, ab, ac, cn, co, cp int32
	var cq, cr, cs, E, ct, cu, cv, cw, ad, ae, af, ag, cx, cy, cz, cA int32
	var cB, cC, cD, cE, aD, aE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, F int32
	var cO, cP, cQ, cR, cS, G, H, I, cT, cU, cV, cW, cX, cY, k, cZ int32
	var c0, c1 int32
	_ = cF
	l = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	J = l0
	c = l1
	ah = l
	ai = l
	g = l
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	h = l
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	n = ah
	d = ai
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	K = n
n:
	aZ = m.G1
	an = 0
	if base.B2i32(aZ == an)|base.B2i32(h == an) != 0 {
		goto o
	}
	U = K
p:
	bG = m.G1
	if bG == 0 {
		aa = U
		goto q
	}
	y = U
b:
	bH = m.G1
	if bH != 0 {
		goto r
	}
	z = base.B2i32(c&1 == 0)
s:
	bI = m.G1
	if z|bI != 0 {
		goto t
	}
	V = c >> 1
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	A = V
w:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	aC = A
y:
	aa = aC
q:
	cl = m.G1
	if cl == 0 {
		goto z
	}
	ab = aa
	ac = g
A:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	cS = m.G1
	if cS == 0 {
		goto D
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
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = aK
	c = aO
	ah = aL
	ai = aM
	g = aN
	goto h
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = I
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = H
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 20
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
	h = aV
	goto j
k:
	aX = m.G0
	aj = aX - 16
	m.G0 = aj
	n = base.B2i32(c == 0)
	d = aj
	goto l
m:
	if n != 0 {
		y = n
		goto b
	}
	ak = c & 3
	if ak != 0 {
		y = ak
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = base.B2i32(al&31 != 5)
	if al&31 != 5 {
		y = am
		goto b
	}
	K = am
	goto n
o:
	o = 0
	a0 = m.G1
	if a0 == 2 {
		goto E
	}
	e = c
	p = o
	L = 1
	ao = o
	N = o
F:
	ba = m.G1
	if ba == 2 {
		goto G
	}
	q = o
H:
	bh = m.G1
	if bh == 0 {
		goto I
	}
	s = L
	t = ao
J:
	bj = m.G1
	ap = 0
	if base.B2i32(bj == ap)|base.B2i32(q == ap) != 0 {
		goto K
	}
	u = p
L:
	bm = m.G1
	if bm == 0 {
		goto M
	}
	v = u
	P = s
	w = N
N:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(q == 1) != 0 {
		goto O
	}
	x = P
P:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(q == 2) != 0 {
		goto Q
	}
R:
	as = x
S:
	bv = m.G1
	if bv == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bF = m.G1
	if bF == 1 {
		G = K
		H = g
		I = 0
		goto a
	}
	U = at
	goto p
E:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = a5
	p = a9
	L = a6
	ao = a7
	N = a8
	goto F
c:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = T
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = S
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	at = 0
	goto d
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	q = bg
	goto H
I:
	bi = m.G0
	r = bi - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	s = r + 12
	t = r
	goto J
K:
	m.StepsLeft = b - 1
	bk = Fn7623(m, e, p, s)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		Q = p
		R = s
		S = N
		T = 0
		goto c
	}
	u = bk
	goto L
M:
	if u == 0 {
		goto U
	}
	aq = e + 16
	bn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bo&32 != 0 {
		goto V
	}
	O = aq
W:
	v = u - O
	P = O
	w = bn
	goto N
U:
	as = 2
	goto S
V:
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	O = bp
	goto W
O:
	m.StepsLeft = b - 1
	br = Fn7622(m, e, v, w)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bs = m.G1
	if bs == ar {
		Q = v
		R = P
		S = w
		T = ar
		goto c
	}
	x = br
	goto P
Q:
	m.StepsLeft = b - 1
	Fn7608(m, x, e)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		Q = v
		R = x
		S = w
		T = 2
		goto c
	}
	goto R
T:
	m.G0 = t + 16
	at = as
	goto d
r:
	z = y
	goto s
t:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(h == 1) != 0 {
		goto X
	}
	av = z
Y:
	V = av
	goto u
X:
	m.StepsLeft = b - 1
	bK = Fn5901(m, c)
	a = m.M
	b = m.StepsLeft
	au = 1
	bL = m.G1
	if bL == au {
		G = z
		H = g
		I = au
		goto a
	}
	av = bK
	goto Y
v:
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(V)
	A = d + 11
	goto w
x:
	W = 0
	bO = m.G1
	if bO == 2 {
		goto Z
	}
	C = A
	X = 1
	aw = W
	ax = W
aa:
	bX = m.G1
	if bX == 2 {
		goto ab
	}
	ay = W
ac:
	b4 = m.G1
	if b4 == 0 {
		goto ad
	}
	Y = aw
	Z = ax
ae:
	b7 = m.G1
	az = 0
	if base.B2i32(b7 == az)|base.B2i32(ay == az) != 0 {
		goto af
	}
	aA = C
ag:
	ca = m.G1
	if ca == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ck = m.G1
	if ck == 1 {
		G = A
		H = g
		I = 2
		goto a
	}
	aC = aB
	goto y
Z:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	bU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bT
	X = bU
	aw = bW
	ax = bV
	goto aa
ai:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Y
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	aB = 0
	goto e
ab:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ay = b3
	goto ac
ad:
	b5 = *(*int32)(unsafe.Add(a, _consts[51]))
	b6 = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = b6
	Z = b5
	goto ae
af:
	m.StepsLeft = b - 1
	b8 = Fn7527(m, Y, C, X, Z)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto ai
	}
	aA = b8
	goto ag
ah:
	aB = aA
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	cm = *(*int32)(unsafe.Add(a, _consts[52]))
	ab = cm
	ac = d + 12
	goto A
B:
	co = m.G1
	if co == 2 {
		goto aj
	}
	ad = J
	ae = ab
	af = 1
	ag = ac
ak:
	cx = m.G1
	cy = m.G1
	if cy == 2 {
		goto al
	}
	aD = 0
am:
	if base.B2i32(cx == 0)|base.B2i32(aD == 0) != 0 {
		goto an
	}
ao:
	cH = m.G1
	if cH == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		G = ab
		H = ac
		I = 3
		goto a
	}
	goto C
aj:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(E)))
	cu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ad = ct
	ae = cu
	af = cv
	ag = cw
	goto ak
ap:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ag
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	goto f
al:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aD = cE
	goto am
an:
	aE = 1
	m.StepsLeft = b - 1
	cF = Fn8649(m, ad, ae, af, ag, aE)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == aE {
		goto ap
	}
	goto ao
D:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
}
func Fn5165(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ac, ad, ae, af, ag, ah, ai, c, aj, ak, al, am, an, ao, ap int32
	var d, aq, l, ar, as, F, G, H, n, at, I, au, av, o, p, i int32
	var aw, q, ax, ay, az, aA, aB, r, aC, aD, aE, j, J, K, aF, aG int32
	var aH, aI, aJ, aK, aL, L, aM, aN, s, t, h, aO, N, aP, aQ, u int32
	var aR, O, aS, aT, v, P, aU, aV, aW, aX, aY, aZ, w, a0, a1, a2 int32
	var Q, R, a3, x, a4, S, e, a5, a6, a7, T, a8, a9, k, ba, bb int32
	var bc, y, bd, z, be, bf, bg, bh, bi, U, bj, bk, V, W, bl, bm int32
	var bn, bo, bp, bq, br, X, bs, bt, A, Y, B, C, bu, Z, bv, bw int32
	var bx, by, bz, bA, bB, bC, aa, bD, bE, bF, bG, bH, bI, D, bJ, bK int32
	var bL, f, g, bM, bN, bO, bP, bQ, ab, bR, bS, bT, bU, bV int32
	E = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	c = l0
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	d = E
i:
	aq = m.G1
	if aq != 0 {
		goto j
	}
	l = base.B2i32(c == 0)
k:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto l
	}
	if l != 0 {
		e = c
		goto b
	}
	if c&3 != 0 {
		e = c
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&2048 != 0 {
		e = c
		goto b
	}
	G = base.B2i32(F&16415 != 16389)
m:
	if G != 0 {
		goto n
	}
	H = 1
o:
	n = 0
	at = m.G1
	if base.B2i32(at == n)|base.B2i32(d == n) != 0 {
		goto p
	}
	I = n
q:
	if I != 0 {
		goto r
	}
s:
	av = m.G1
	if av == 0 {
		goto t
	}
	i = c
u:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	x = i
w:
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
	e = x
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
z:
	a7 = m.G1
	if a7 == 0 {
		goto A
	}
	T = e
B:
	a8 = m.G1
	if a8 == 0 {
		goto C
	}
	k = T
D:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
F:
	bc = m.G1
	if bc == 0 {
		goto G
	}
	y = k
H:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
J:
	bH = m.G1
	if bH == 0 {
		goto K
	}
	D = y
L:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
N:
	bL = m.G1
	if bL == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	c = ai
	goto g
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = g
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + ab
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = f
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + ab
	m.StepsLeft = b
	return 0
h:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	d = ap
	goto i
j:
	l = E
	goto k
l:
	G = l
	goto m
n:
	H = ar
	goto o
p:
	I = H
	goto q
r:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		f = c
		g = 0
		goto a
	}
	goto s
t:
	o = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if o == 0 {
		T = o
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if p < 0 {
		y = p
		goto H
	}
	i = p
	goto u
v:
	q = 0
	ax = m.G1
	if ax == 2 {
		goto P
	}
	j = i
	J = q
	K = q
Q:
	aF = m.G1
	if aF == 2 {
		goto R
	}
	L = q
S:
	aM = m.G1
	if aM == 0 {
		goto T
	}
	t = J
	h = K
U:
	aO = m.G1
	N = 0
	if base.B2i32(aO == N)|base.B2i32(L == N) != 0 {
		goto V
	}
	u = j
W:
	aR = m.G1
	if aR == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = 1
	a3 = m.G1
	if a3 == R {
		f = i
		g = R
		goto a
	}
	x = Q
	goto w
P:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 12
	aB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	j = aC
	J = aE
	K = aD
	goto Q
Y:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 12
	Q = 0
	goto d
R:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	L = aL
	goto S
T:
	aN = m.G0
	s = aN - 32
	m.G0 = s
	t = s + 8
	h = s
	goto U
V:
	m.StepsLeft = b - 1
	aP = Fn9711(m, j, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto Y
	}
	u = aP
	goto W
X:
	if u != 0 {
		v = u
		goto c
	}
	O = 59
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aS != 2 {
		v = O
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aT&36 != 0 {
		v = O
		goto c
	}
	P = 1
Z:
	m.G0 = h + 32
	Q = P
	goto d
c:
	*(*int32)(unsafe.Add(a, _consts[36])) = v
	P = 0
	goto Z
x:
	if x != 0 {
		goto aa
	}
	S = 0
ab:
	m.StepsLeft = b
	return S
aa:
	S = 6
	goto ab
y:
	m.StepsLeft = b - 1
	Fn4103(m, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = e
		g = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	a9 = *(*int32)(unsafe.Add(a, _consts[15]))
	k = a9
	goto D
E:
	m.StepsLeft = b - 1
	Fn3993(m, k, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		f = k
		g = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	z = 0
	be = m.G1
	if be == 2 {
		goto ac
	}
	V = z
	W = z
ad:
	bl = m.G1
	if bl == 2 {
		goto ae
	}
	X = z
af:
	bs = m.G1
	if bs == 0 {
		goto ag
	}
	B = V
	C = W
ah:
	bu = m.G1
	Z = 0
	if base.B2i32(bu == Z)|base.B2i32(X == Z) != 0 {
		goto ai
	}
aj:
	bw = m.G1
	if bw == 0 {
		goto ak
	}
e:
	bG = m.G1
	if bG == 1 {
		f = y
		g = 4
		goto a
	}
	goto J
ac:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(U)))
	bk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = bk
	W = bj
	goto ad
al:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = C
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = B
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	goto e
ae:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	X = br
	goto af
ag:
	bt = m.G0
	A = bt - 16
	m.G0 = A
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = Y
	B = Y
	C = A
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn8087(m, B)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto al
	}
	goto aj
ak:
	m.G0 = C + 16
	goto e
K:
	bI = *(*int32)(unsafe.Add(a, _consts[15]))
	D = bI
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, D, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		f = D
		g = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5178(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, K, L, N, O, P, t, Q, R, c, h, S, T, U, V, W int32
	var X, Y, d, Z, j, aa, ab, u, v, w, k, ac, x, ad, ae, e int32
	var af, y, ag, z, ah, A, ai, aj, B, ak, al, i, am, an, ao, l int32
	var ap, n, aq, ar, as, at, au, C, av, aw, D, E, ax, ay, az, aA int32
	var aB, aC, aD, F, aE, aF, o, G, p, q, aG, H, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, I, aP, aQ, aR, aS, aT, aU, r, aV, aW, aX, f int32
	var g, aY, aZ, a0, a1, a2, a3, J, a4, a5, a6 int32
	s = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	c = l0
	h = l1
e:
	S = m.G1
	if S == 2 {
		goto f
	}
	d = s
g:
	Z = m.G1
	if Z != 0 {
		goto h
	}
	j = base.B2i32(c == 0)
i:
	aa = m.G1
	ab = m.G1
	if ab != 0 {
		goto j
	}
	if j != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u&2048 != 0 {
		goto b
	}
	v = base.B2i32(u&16415 != 16389)
k:
	if v != 0 {
		goto l
	}
	w = 1
m:
	k = 0
	ac = m.G1
	if base.B2i32(ac == k)|base.B2i32(d == k) != 0 {
		goto n
	}
	x = k
o:
	if x != 0 {
		goto p
	}
q:
	ae = m.G1
	if ae == 0 {
		goto r
	}
b:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	B = c
v:
	ak = m.G1
	if ak == 0 {
		goto w
	}
	i = B
x:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
z:
	ao = m.G1
	if ao == 0 {
		goto A
	}
	l = i
B:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
D:
	aT = m.G1
	if aT == 0 {
		goto E
	}
	r = l
F:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	aX = m.G1
	if aX == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 8
	P = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	R = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = Q
	h = R
	goto e
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = h
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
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
	d = Y
	goto g
h:
	j = s
	goto i
j:
	v = j
	goto k
l:
	w = aa
	goto m
n:
	x = w
	goto o
p:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		f = c
		g = 0
		goto a
	}
	goto q
r:
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e == 0 {
		B = e
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if af < 0 {
		l = e
		goto B
	}
	y = e + 12
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if h&-3 != 0 {
		goto J
	}
	z = 65536
K:
	*(*int32)(unsafe.Add(a, uint32(y))) = ag&-65537 | z
	m.StepsLeft = b
	return h
J:
	z = 0
	goto K
s:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	A = 1
	ai = m.G1
	if ai == A {
		f = c
		g = A
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	al = *(*int32)(unsafe.Add(a, _consts[15]))
	i = al
	goto x
y:
	m.StepsLeft = b - 1
	Fn3993(m, i, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		f = i
		g = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	n = 0
	aq = m.G1
	if aq == 2 {
		goto L
	}
	D = n
	E = n
M:
	ax = m.G1
	if ax == 2 {
		goto N
	}
	F = n
O:
	aE = m.G1
	if aE == 0 {
		goto P
	}
	p = D
	q = E
Q:
	aG = m.G1
	H = 0
	if base.B2i32(aG == H)|base.B2i32(F == H) != 0 {
		goto R
	}
S:
	aI = m.G1
	if aI == 0 {
		goto T
	}
c:
	aS = m.G1
	if aS == 1 {
		f = l
		g = 3
		goto a
	}
	goto D
L:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 8
	au = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	aw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = aw
	E = av
	goto M
U:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = p
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 8
	goto c
N:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	F = aD
	goto O
P:
	aF = m.G0
	o = aF - 16
	m.G0 = o
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	p = G
	q = o
	goto Q
R:
	m.StepsLeft = b - 1
	Fn8087(m, p)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto U
	}
	goto S
T:
	m.G0 = q + 16
	goto c
E:
	aU = *(*int32)(unsafe.Add(a, _consts[15]))
	r = aU
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, r, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		f = r
		g = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5354(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, R, S, T, U, V, g, W, X, Y, Z, aa, c, E, F, h int32
	var i, ab, ac, ad, ae, af, ag, ah, n, ai, aj, G, e, d, ak, al int32
	var H, I, w, o, j, am, p, x, y, an, J, ao, ap, K, aq, L int32
	var ar, N, q, r, s, as, at, O, au, P, av, aw, Q, k, t, u int32
	var v, ax, ay, az, z, A, B, C, D, aA, aB, aC, aD, aE, aF, l int32
	var aG, aH, aI int32
	f = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	E = f
	F = f
	h = f
	i = f
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	n = f
f:
	ai = m.G1
	if ai == 0 {
		goto g
	}
	e = E
	d = F
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	w = e
	o = h
	j = i
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	y = w
l:
	an = m.G1
	J = 0
	if base.B2i32(an == J)|base.B2i32(n == J) != 0 {
		goto m
	}
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	K = y
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	q = c
	r = K
	s = o
r:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	P = q
t:
	av = m.G1
	if av == 0 {
		goto u
	}
	k = P
	t = r
	u = s
	v = j
a:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 20
	V = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = W
	E = aa
	F = X
	h = Y
	i = Z
	goto d
b:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = D
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = C
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
	m.StepsLeft = b
	return 0
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	n = ah
	goto f
g:
	aj = m.G0
	G = aj - 16
	m.G0 = G
	e = base.B2i32(c == 0)
	d = G
	goto h
i:
	if e != 0 {
		k = c
		t = e
		u = h
		v = i
		goto a
	}
	if c&3 != 0 {
		k = c
		t = e
		u = h
		v = i
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al&31 != 12 {
		k = c
		t = e
		u = h
		v = i
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	w = I
	o = I
	j = H
	goto j
k:
	p = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 17969552 {
		K = p
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if x != 0 {
		p = x
		goto y
	}
	y = x
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, o, 17969552)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		z = c
		A = y
		B = o
		C = j
		D = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = c + 20
	if j&1 == 0 {
		goto z
	}
	N = L
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	q = N
	r = d + 12
	s = d + 8
	goto r
z:
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ar
	goto A
s:
	m.StepsLeft = b - 1
	at = Fn5324(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	O = 1
	au = m.G1
	if au == O {
		z = q
		A = r
		B = s
		C = j
		D = O
		goto b
	}
	P = at
	goto t
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	if aw != 0 {
		goto B
	}
	Q = 6
C:
	m.StepsLeft = b
	return Q
B:
	Q = 0
	goto C
v:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16829911)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		z = k
		A = t
		B = u
		C = v
		D = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5360(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aT, aU, aV, aW, aX, s, aY, aZ, a0, a1, c, k, ar, l, a2 int32
	var a3, a4, a5, a6, a7, a8, t, a9, e, ba, bb, as, at, O, f, n int32
	var bc, u, P, Q, bd, au, be, bf, av, bg, aw, bh, R, bi, g, ax int32
	var bj, ay, bk, S, bl, v, bm, bn, bo, bp, bq, w, br, bs, bt, bu int32
	var x, T, az, U, bv, bw, bx, by, bz, bA, bB, y, bC, bD, z, bE int32
	var aA, V, h, i, j, bF, d, bG, aB, aC, A, o, B, W, bH, C int32
	var X, Y, bI, aD, bJ, bK, Z, bL, aE, bM, D, bN, aa, aF, aG, ab int32
	var aH, aI, aJ, bO, aK, ac, ad, ae, bP, bQ, E, bR, aL, bS, bT, p int32
	var F, G, H, bU, bV, bW, af, ag, ah, ai, aj, bX, bY, bZ, b0, b1 int32
	var b2, I, b3, b4, b5, aM, aN, b6, ak, b7, aO, aP, aQ, aR, aS, al int32
	var b8, q, J, K, L, b9, ca, cb, am, an, ao, ap, aq, cc, cd, ce int32
	var cf, cg, ch, N, ci, cj, ck int32
	r = 0
	aT = m.G1
	if aT == 2 {
		goto f
	}
	c = l0
	k = r
	ar = r
	l = r
g:
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	t = r
i:
	a9 = m.G1
	if a9 != 0 {
		goto j
	}
	e = base.B2i32(c == 0)
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	O = k
	f = e
	n = l
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	Q = O
o:
	bd = m.G1
	au = 0
	if base.B2i32(bd == au)|base.B2i32(t == au) != 0 {
		goto p
	}
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	av = Q
s:
	bg = m.G1
	if bg != 0 {
		goto t
	}
	aw = c + 20
	if n&1 == 0 {
		goto u
	}
	R = aw
v:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(R+9))))
	g = R
	ax = base.B2i32(bi&2 == 0)
w:
	bj = m.G1
	if ax|bj == 0 {
		goto x
	}
	S = av
y:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
	ak = g
A:
	b7 = m.G1
	if b7 != 0 {
		goto B
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	if aO != 0 {
		goto C
	}
	aP = 0
D:
	aQ = aO
	aR = aP
E:
	aS = aQ
	al = aR
F:
	b8 = m.G1
	if b8 == 0 {
		goto G
	}
	q = aS
	J = al
	K = f
	L = n
a:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(t == 2) != 0 {
		goto H
	}
I:
	cb = m.G1
	if cb == 0 {
		goto J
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
	s = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aY
	k = a1
	ar = aZ
	l = a0
	goto g
b:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aq
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(N))) = am
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ap
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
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
	t = a8
	goto i
j:
	e = ar
	goto k
l:
	if e != 0 {
		q = c
		J = k
		K = e
		L = l
		goto a
	}
	if c&3 != 0 {
		q = c
		J = k
		K = e
		L = l
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb&31 != 12 {
		q = c
		J = k
		K = e
		L = l
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = as & -2
	O = at
	f = at
	n = as
	goto m
n:
	u = O
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 17969552 {
		av = u
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if P != 0 {
		u = P
		goto K
	}
	Q = P
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17969552)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		am = c
		an = Q
		ao = f
		ap = n
		aq = 0
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g = c
	ax = f
	goto w
u:
	bh = *(*int32)(unsafe.Add(a, uint32(aw)))
	R = bh
	goto v
x:
	ay = 0
	bk = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bk == 2 {
		aS = g
		al = ay
		goto F
	}
	S = ay
	goto y
z:
	v = 0
	bm = m.G1
	if bm == 2 {
		goto L
	}
	x = g
	T = v
	az = v
	U = v
M:
	bv = m.G1
	if bv == 2 {
		goto N
	}
	y = v
O:
	bC = m.G1
	if bC == 0 {
		goto P
	}
	z = az
Q:
	bE = m.G1
	if z != 0 {
		goto R
	}
	aA = 1
S:
	if aA != 0 {
		goto T
	}
	ab = x
	aH = T
	aI = z
	aJ = U
U:
	bO = m.G1
	if bO == 0 {
		goto V
	}
	aK = ab
	ac = aH
	ad = aI
	ae = aJ
W:
	bP = m.G1
	if bP == 0 {
		goto X
	}
	E = aK
Y:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(y == 1) != 0 {
		goto Z
	}
aa:
	bT = m.G1
	if bT == 0 {
		goto ab
	}
	p = E
	F = ac
	G = ad
	H = ae
c:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(y == 2) != 0 {
		goto ac
	}
ad:
	bW = m.G1
	if bW == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = 1
	b6 = m.G1
	if b6 == aN {
		am = g
		an = S
		ao = f
		ap = n
		aq = aN
		goto b
	}
	ak = aM
	goto A
L:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = br
	T = bu
	az = bs
	U = bt
	goto M
d:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aj
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(I))) = af
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ag
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	aM = 0
	goto e
N:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	y = bB
	goto O
P:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(x+9))))
	z = base.B2i32(bD&2 == 0)
	goto Q
R:
	aA = bE
	goto S
T:
	V = x
	h = T
	i = z
	j = U
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = m.G1
	if bF == 0 {
		goto ag
	}
	A = V
	o = h
	B = i
	W = j
ah:
	bH = m.G1
	if bH == 0 {
		goto ai
	}
	Y = W
aj:
	bI = m.G1
	aD = 0
	if base.B2i32(bI == aD)|base.B2i32(y == aD) != 0 {
		goto ak
	}
al:
	bK = m.G1
	if bK == 0 {
		goto am
	}
	Z = Y
an:
	bL = m.G1
	if bL == 0 {
		goto ao
	}
	aF = A
	aG = B
ap:
	ab = aF
	aH = o
	aI = aG
	aJ = Z
	goto U
ag:
	d = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if d == 2 {
		aK = d
		ac = h
		ad = i
		ae = j
		goto W
	}
	if d == 0 {
		p = d
		F = h
		G = i
		H = j
		goto c
	}
	if d&3 != 0 {
		p = d
		F = h
		G = i
		H = j
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG&31 != 12 {
		p = d
		F = h
		G = i
		H = j
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aC = aB & -2
	A = d
	o = aB
	B = aC
	W = aC
	goto ah
ai:
	C = W
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 17969552 {
		Z = C
		goto an
	}
	X = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if X != 0 {
		C = X
		goto aq
	}
	Y = X
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4019(m, B, 17969552)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		af = A
		ag = o
		ah = B
		ai = Y
		aj = 0
		goto d
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aE = A + 20
	if o&1 == 0 {
		goto ar
	}
	D = aE
as:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(D+9))))
	aa = bN & 2
	if aa != 0 {
		V = D
		h = o
		i = aa
		j = Z
		goto af
	}
	aF = D
	aG = aa
	goto ap
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(aE)))
	D = bM
	goto as
V:
	aM = ab
	goto e
X:
	bQ = *(*int32)(unsafe.Add(a, _consts[53]))
	E = bQ
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3993(m, E, 16986430, 0)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bS = m.G1
	if bS == aL {
		af = E
		ag = ac
		ah = ad
		ai = ae
		aj = aL
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn4020(m, p, 16829911)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		af = p
		ag = F
		ah = G
		ai = H
		aj = 2
		goto d
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aQ = ak
	aR = S
	goto E
C:
	aP = 6
	goto D
G:
	m.StepsLeft = b
	return al
H:
	m.StepsLeft = b - 1
	Fn4020(m, q, 16829911)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		am = q
		an = J
		ao = K
		ap = L
		aq = 2
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5413(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Q, R, S, T, U, g, V, W, X, Y, Z, c, F, G, h int32
	var i, aa, ab, ac, ad, ae, af, ag, n, ah, ai, H, e, d, aj, ak int32
	var I, J, w, o, j, al, p, x, y, am, K, an, ao, L, ap, N int32
	var aq, O, q, r, s, ar, as, P, at, z, au, av, k, t, u, v int32
	var aw, ax, ay, A, B, C, D, E, az, aA, aB, aC, aD, aE, l, aF int32
	var aG, aH int32
	f = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	c = l0
	F = f
	G = f
	h = f
	i = f
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	n = f
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	e = F
	d = G
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	w = e
	o = h
	j = i
j:
	al = m.G1
	if al == 0 {
		goto k
	}
	y = w
l:
	am = m.G1
	K = 0
	if base.B2i32(am == K)|base.B2i32(n == K) != 0 {
		goto m
	}
n:
	ao = m.G1
	if ao == 0 {
		goto o
	}
	L = y
p:
	ap = m.G1
	if ap == 0 {
		goto q
	}
	q = c
	r = L
	s = o
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	z = q
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	k = z
	t = r
	u = s
	v = j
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
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 20
	U = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = V
	F = Z
	G = W
	h = X
	i = Y
	goto d
b:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = E
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = D
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 20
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
	n = ag
	goto f
g:
	ai = m.G0
	H = ai - 16
	m.G0 = H
	e = base.B2i32(c == 0)
	d = H
	goto h
i:
	if e != 0 {
		k = c
		t = e
		u = h
		v = i
		goto a
	}
	if c&3 != 0 {
		k = c
		t = e
		u = h
		v = i
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&31 != 12 {
		k = c
		t = e
		u = h
		v = i
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	J = I & -2
	w = J
	o = J
	j = I
	goto j
k:
	p = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 17969552 {
		L = p
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if x != 0 {
		p = x
		goto y
	}
	y = x
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, o, 17969552)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		A = c
		B = y
		C = o
		D = j
		E = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	N = c + 20
	if j&1 == 0 {
		goto z
	}
	O = N
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	q = O
	r = d + 12
	s = d + 8
	goto r
z:
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aq
	goto A
s:
	m.StepsLeft = b - 1
	as = Fn5324(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	P = 1
	at = m.G1
	if at == P {
		A = q
		B = r
		C = s
		D = j
		E = P
		goto b
	}
	z = as
	goto t
u:
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	m.StepsLeft = b
	return base.B2i32(av != 0) & z
v:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16829911)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		A = k
		B = t
		C = u
		D = v
		E = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5488(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ae, af, ag, ah, ai, h, aj, ak, al, am, an, c, E, F, G int32
	var H, ao, ap, aq, ar, as, at, au, i, av, I, J, aw, K, ax, ay int32
	var az, L, l, v, w, x, aA, N, O, aB, aC, aD, aE, aF, n, aG int32
	var aH, aI, aJ, o, e, f, P, aK, aL, aM, aN, aO, aP, aQ, Q, aR int32
	var R, S, aS, aT, aU, aV, T, y, z, p, U, A, B, aW, V, aX int32
	var aY, W, aZ, a0, a1, a2, a3, a4, a5, q, a6, a7, a8, X, a9, d int32
	var ba, Y, C, bb, bc, Z, bd, aa, be, bf, j, bg, ab, bh, bi, bj int32
	var D, bk, r, bl, ac, bm, bn, ad, bo, s, t, u, bp, bq, br, bs int32
	var bt, bu, k, bv, bw, bx int32
	g = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	c = l0
	E = g
	F = g
	G = g
	H = g
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	i = g
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	l = E
	v = F
	w = G
	x = H
j:
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(i == N) != 0 {
		goto k
	}
	d = l
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	C = c
n:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	aa = C
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	j = aa
r:
	bg = m.G1
	if j != 0 {
		goto s
	}
	ab = 1
t:
	if ab != 0 {
		goto u
	}
	r = j
v:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(i == 3) != 0 {
		goto w
	}
	ad = r
x:
	bo = m.G1
	if bo == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(h)+16))
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aj
	E = an
	F = ak
	G = al
	H = am
	goto f
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = u
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 20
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
	i = au
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = I + 16
	aw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	K = c + 12
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if ay&32 != 0 {
		goto z
	}
	L = J
A:
	l = L
	v = aw
	w = K
	x = ax
	goto j
z:
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	L = az
	goto A
k:
	O = 0
	aB = m.G1
	if aB == 2 {
		goto B
	}
	o = x
	e = v
	f = l
	P = O
C:
	aK = m.G1
	if aK == 2 {
		goto D
	}
	Q = O
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	A = e
	B = P
G:
	aW = m.G1
	V = 0
	if base.B2i32(aW == V)|base.B2i32(Q == V) != 0 {
		goto H
	}
	W = o
I:
	aZ = m.G1
	if aZ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a9 = m.G1
	if a9 == 1 {
		s = c
		t = l
		u = 0
		goto a
	}
	d = X
	goto l
B:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = aG
	e = aJ
	f = aH
	P = aI
	goto C
K:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	X = 0
	goto c
D:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	Q = aQ
	goto E
F:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[54]))
	if f == R {
		y = S
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aS != 45 {
		goto L
	}
	aU = *(*int32)(unsafe.Add(a, _consts[55]))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aV != 0 {
		goto M
	}
	T = S
N:
	y = T
d:
	z = e & 503316480
	if z != 335544320 {
		goto O
	}
	p = 3
b:
	U = int32(uint32(e) >> 4)
	A = p | (int32(uint32(e)>>5)&128 | (U&2048 | e<<6&64) | U&1024)
	B = y
	goto G
L:
	aT = *(*int32)(unsafe.Add(a, _consts[55]))
	y = aT
	goto d
M:
	T = aU
	goto N
O:
	if z == 268435456 {
		p = 2
		goto b
	}
	if z != 67108864 {
		p = R
		goto b
	}
	p = 1
	goto b
H:
	m.StepsLeft = b - 1
	aX = Fn5025(m, o, A, B, f)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto K
	}
	W = aX
	goto I
J:
	X = W
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(w))) = -1
	Y = c + 4
	*(*int32)(unsafe.Add(a, uint32(Y))) = d
	C = Y
	goto n
o:
	m.StepsLeft = b - 1
	bc = Fn5023(m, d, 3, 2)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bd = m.G1
	if bd == Z {
		s = C
		t = d
		u = Z
		goto a
	}
	aa = bc
	goto p
q:
	bf = *(*int32)(unsafe.Add(a, _consts[56]))
	j = bf
	goto r
s:
	ab = bg
	goto t
u:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(i == 2) != 0 {
		goto P
	}
	D = j
Q:
	bk = m.G1
	if bk == 0 {
		goto R
	}
S:
	r = D
	goto v
P:
	m.StepsLeft = b - 1
	bi = Fn7939(m, 16904007, 4)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		s = j
		t = d
		u = 2
		goto a
	}
	D = bi
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[56])) = D
	goto S
w:
	ac = 0
	m.StepsLeft = b - 1
	bm = Fn8625(m, d, r, ac, ac)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		s = r
		t = d
		u = 3
		goto a
	}
	ad = bm
	goto x
y:
	m.StepsLeft = b
	return ad
}
func Fn5507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ap, aq, ar, as, at, f, au, av, aw, ax, ay, az, aA, j, v int32
	var w, x, S, T, y, aB, aC, aD, aE, aF, aG, aH, U, aI, V, p int32
	var g, W, aJ, z, k, aK, X, q, aL, Y, Z, A, B, C, aM, aN int32
	var D, E, F, G, aO, aa, h, aP, aQ, aR, aS, aT, c, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, l, r, H, n, ab, ac, ad, ae, af, a3 int32
	var a4, a5, a6, a7, a8, a9, s, ba, bb, I, ag, bc, J, bd, ah, K int32
	var L, t, N, O, be, ai, aj, bf, bg, e, bh, bi, u, bj, bk, ak int32
	var bl, bm, bn, bo, bp, bq, br, P, Q, R, bs, bt, bu, bv, bw, bx int32
	var d, by, bz, bA, bB, bC, bD, al, am, an, ao, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, i, bM, bN, bO int32
	o = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	j = l0
	v = l1
	w = l2
	x = l3
	S = o
	T = o
	y = o
h:
	aB = m.G1
	if aB == 2 {
		goto i
	}
	U = o
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	D = v
	E = S
	F = T
	G = y
l:
	aO = m.G1
	aa = 0
	if base.B2i32(aO == aa)|base.B2i32(U == aa) != 0 {
		goto m
	}
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	al = G
p:
	am = E
	an = F
	ao = al
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	j = au
	v = aA
	w = av
	x = aw
	S = ax
	T = ay
	y = az
	goto h
s:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = G
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 28
	m.StepsLeft = b
	return 0
i:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	U = aH
	goto j
k:
	if j == 0 {
		goto t
	}
	V = j
	p = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if W == 0 {
		q = -1
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+24)))
	z = aJ
	k = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if aK == v {
		goto w
	}
	X = k + 1
	if W != X {
		z = z + 4
		k = X
		goto v
	}
	q = -1
d:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g+86))))
	if aL&32 == 0 {
		goto x
	}
	Y = p + 1
	Z = *(*int32)(unsafe.Add(a, uint32(g+104)))
	if Z != 0 {
		V = Z
		p = Y
		goto u
	}
	A = q
	B = Y
	C = g
e:
	aM = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM - -64)))
	D = aN
	E = A
	F = B
	G = C
	goto l
t:
	A = -1
	B = 0
	C = y
	goto e
w:
	if 0 <= k {
		am = k
		an = p
		ao = g
		goto q
	}
	q = k
	goto d
x:
	A = q
	B = p + 1
	C = g
	goto e
m:
	h = 0
	aP = m.G1
	if aP == 2 {
		goto y
	}
	l = j
	r = D
	H = 16949999
	n = h
	ab = h
	ac = h
	ad = h
	ae = h
	af = h
z:
	a3 = m.G1
	if a3 == 2 {
		goto A
	}
	s = h
B:
	ba = m.G1
	if ba == 0 {
		goto C
	}
	K = ab
	L = ac
	t = ad
	N = ae
	O = af
D:
	be = m.G1
	ai = 0
	if base.B2i32(be == ai)|base.B2i32(s == ai) != 0 {
		goto E
	}
	e = n
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	u = r
H:
	bj = m.G1
	if bj == 0 {
		goto I
	}
J:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(s == 1) != 0 {
		goto K
	}
a:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(s == 2) != 0 {
		goto L
	}
M:
	bo = m.G1
	if bo == 0 {
		goto b
	}
N:
	bp = m.G1
	if bp == 0 {
		goto O
	}
b:
	br = m.G1
	if br == 0 {
		goto P
	}
f:
	bB = m.G1
	if bB == 1 {
		goto s
	}
	goto n
y:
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
	l = aU
	r = a2
	H = aV
	n = aW
	ab = aX
	ac = aY
	ad = aZ
	ae = a0
	af = a1
	goto z
c:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = R
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = O
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 36
	goto f
A:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	s = a9
	goto B
C:
	bb = m.G0
	I = bb - 16
	m.G0 = I
	ag = l + 8
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	J = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.StepsLeft = b - 1
	bd = Fn5667(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
	if J != 6 {
		goto Q
	}
	ah = 0
R:
	K = J
	L = I
	t = ag
	N = ah
	O = bd
	goto D
Q:
	ah = J
	goto R
E:
	aj = 0
	m.StepsLeft = b - 1
	bf = Fn3992(m, N, O, r, -1, aj, H, n)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		P = r
		Q = n
		R = aj
		goto c
	}
	e = bf
	goto F
G:
	switch K {
	case 0:
		goto N
	default:
		goto b
	case 2:
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = e
	u = base.B2i32(e == 0)
	goto H
I:
	if u != 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn4467(m, l, e)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bl = m.G1
	if bl == ak {
		P = u
		Q = e
		R = ak
		goto c
	}
	goto a
L:
	m.StepsLeft = b - 1
	Fn4161(m, e)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		P = u
		Q = e
		R = 2
		goto c
	}
	goto M
O:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 6
	goto b
P:
	m.G0 = L + 16
	goto f
o:
	bD = *(*int32)(unsafe.Add(a, 4))
	al = bD
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	bF = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	m.StepsLeft = b
	return am
}
func Fn5647(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, D, E, F, G, H, g, I, J, K, L, h, k, o, p, N int32
	var O, P, Q, R, S, T, l, U, q, V, e, n, W, r, X, s int32
	var Y, Z, b, aa, d, t, u, v, w, ab, x, ac, y, ad, z, ae int32
	var af, A, B, ag, ah, ai, aj, ak, al, i, am, an, ao int32
	var f, ap, aq, ar, as, C int64
	j = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	h = l0
	k = l1
	o = j
	p = j
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	l = j
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	e = o
	n = p
g:
	W = m.G1
	if e != 0 {
		goto h
	}
	r = 1
i:
	if r != 0 {
		goto j
	}
	y = e
k:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = I
	k = L
	o = J
	p = K
	goto c
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
	m.StepsLeft = c
	return 0
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	l = T
	goto e
f:
	q = h + 16
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	e = base.B2i32(V&1 == 0)
	n = q
	goto g
h:
	r = W
	goto i
j:
	X = m.G1
	s = 0
	if base.B2i32(X == s)|base.B2i32(l == s) != 0 {
		goto o
	}
	b = e
p:
	aa = m.G1
	if aa == 0 {
		goto q
	}
	y = b
	goto k
o:
	m.StepsLeft = c - 1
	Y = Fn4592(m, 40)
	a = m.M
	c = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		A = e
		B = 0
		goto a
	}
	b = Y
	goto p
q:
	f = *(*int64)(unsafe.Add(a, uint32(n)))
	d = base.I32_wrap_i64(f)
	if d&1 == 0 {
		goto r
	}
	as = int64(uint64(f) >> 56)
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(as)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(d) >> 24)
	t = 255
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_wrap_i64(int64(uint64(f)>>32)) & t
	u = base.I32_wrap_i64(int64(uint64(f)>>40)) & t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(d)>>8) & 65535
	if f&16384 == 0 {
		goto s
	}
	v = u - 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
u:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	w = 16
	*(*int64)(unsafe.Add(a, uint32(h+w))) = base.I64_extend_i32_u(b)
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if k != 0 {
		goto v
	}
	x = w
w:
	ac = ab | x
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ac)
	m.StepsLeft = c
	return b + 24
r:
	ap = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	goto u
s:
	v = 0
	goto t
v:
	x = 32
	goto w
l:
	m.StepsLeft = c - 1
	Fn4017(m, 16908767, 1037, 16891424, 16958853)
	a = m.M
	c = m.StepsLeft
	z = 1
	ae = m.G1
	if ae == z {
		A = y
		B = z
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, bs, bt, bu, bv, bw, r, bx, by, bz, bA, bB, ae, E, i, aJ int32
	var F, bC, bD, bE, bF, bG, bH, bI, f, bJ, bK, af, j, bL, aK, ag int32
	var bM, bN, bO, bP, bQ, ah, bR, bS, bT, c, aL, aM, bU, bV, bW, bX int32
	var bY, bZ, b0, s, b1, b2, aN, ai, t, b3, b4, aO, aP, aQ, G, b5 int32
	var aR, b6, b7, aj, b8, k, aS, b9, aT, ca, g, u, cb, cc, aU, cd int32
	var H, ce, ak, I, cf, cg, ch, aV, al, aW, ci, am, aX, cj, ck, an int32
	var cl, cm, cn, J, K, L, co, cp, cq, cr, cs, ct, ao, cu, cv, cw int32
	var aY, cx, h, cy, ap, cz, cA, cB, cC, cD, aq, cE, cF, cG, d, aZ int32
	var a0, cH, cI, cJ, cK, cL, cM, cN, v, cO, cP, a1, N, l, cQ, cR int32
	var cS, w, cT, a2, cU, a3, cV, cW, ar, cX, x, cY, a4, cZ, a5, c0 int32
	var as, c1, O, c2, c3, c4, a6, c5, c6, a7, P, a8, c7, c8, c9, a9 int32
	var da, Q, R, S, db, dc, dd, de, df, dg, at, dh, di, dj, ba, bb int32
	var dk, au, dl, bc, dm, av, T, aw, dn, do, ax, dp, dq, y, dr, bd int32
	var ay, be, bf, z, ds, bg, bh, dt, du, U, dv, e, A, B, dw, bi int32
	var dx, az, dy, dz, dA, dB, dC, aA, dD, dE, dF, C, V, bj, dG, dH int32
	var dI, dJ, dK, dL, dM, W, dN, dO, aB, X, dP, bk, dQ, dR, Y, dS int32
	var dT, Z, dU, dV, bl, dW, aC, dX, bm, dY, dZ, aD, aE, aF, aG, d0 int32
	var d1, d2, d3, d4, d5, aH, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int32
	var eg, eh, ei, aa, ej, ek, el, em, en, eo, ep, eq, bn, bo, er, es int32
	var bp, et, eu, ev, ew, ex, ey, bq, ez, eA, eB, eC, eD, br, eE, ab int32
	var eF, eG, ac, eH, eI, eJ, aI, eK, eL, eM, n, o, p, q, eN, eO int32
	var eP, eQ, eR, eS, D, eT, eU, eV int32
	var eW, eX int64
	ad = 0
	bs = m.G1
	if bs == 2 {
		goto l
	}
	ae = l0
	E = l1
	i = l2
	aJ = ad
	F = ad
m:
	bC = m.G1
	if bC == 2 {
		goto n
	}
	f = ad
o:
	bJ = m.G1
	if bJ == 0 {
		goto p
	}
	j = aJ
q:
	bL = m.G1
	aK = 0
	if base.B2i32(bL == aK)|base.B2i32(f == aK) != 0 {
		goto r
	}
	h = E
s:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	au = i
u:
	dl = m.G1
	if dl == 0 {
		goto v
	}
	A = au
	B = F
w:
	dw = m.G1
	if B != 0 {
		goto x
	}
	bi = 1
y:
	if bi != 0 {
		goto z
	}
A:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	ab = A
C:
	eF = m.G1
	if eF == 0 {
		goto D
	}
	ac = B
E:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
	aI = ab
G:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	eM = m.G1
	if eM == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 20
	bw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	by = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ae = bx
	E = bB
	i = by
	aJ = bz
	F = bA
	goto m
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = q
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = p
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 20
	m.StepsLeft = b
	return 0
n:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	f = bI
	goto o
p:
	bK = m.G0
	af = bK - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = i
	j = af
	goto q
r:
	ag = 0
	bM = m.G1
	if bM == 2 {
		goto K
	}
	c = E
	aL = ag
	aM = ag
L:
	bU = m.G1
	if bU == 2 {
		goto M
	}
	s = ag
N:
	b1 = m.G1
	if b1 == 0 {
		goto O
	}
	ai = aL
	t = aM
P:
	b3 = m.G1
	if b3|ai == 0 {
		goto Q
	}
	G = ai
R:
	b5 = m.G1
	aR = 0
	if base.B2i32(b5 == aR)|base.B2i32(s == aR) != 0 {
		goto S
	}
	aj = c
T:
	b8 = m.G1
	if b8 == 0 {
		al = aj
		aW = G
		goto U
	}
	k = aj
	aS = G
V:
	b9 = m.G1
	if b9 == 0 {
		goto W
	}
	g = k
	u = aS
e:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(s == 1) != 0 {
		goto X
	}
	H = u
Y:
	ce = m.G1
	if base.B2i32(ce == 0)&base.B2i32(H == 2) != 0 {
		am = g
		aX = H
		goto Z
	}
	ak = g
	I = H
aa:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(s == 2) != 0 {
		goto ab
	}
	aV = ak
ac:
	al = aV
	aW = I
U:
	ci = m.G1
	if ci == 0 {
		goto ad
	}
	am = al
	aX = aW
Z:
	cj = m.G1
	if cj == 0 {
		goto ae
	}
	an = am
af:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(s == 3) != 0 {
		goto ag
	}
ah:
	cn = m.G1
	if cn == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cx = m.G1
	if cx == 1 {
		n = E
		o = i
		p = F
		q = 0
		goto a
	}
	h = aY
	goto s
K:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(ah)))
	bS = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c = bR
	aL = bT
	aM = bS
	goto L
c:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = L
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = J
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = t
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 12
	aY = 0
	goto g
M:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	s = b0
	goto N
O:
	b2 = m.G0
	aN = b2 - 16
	m.G0 = aN
	ai = base.B2i32(c&255 == 14)
	t = aN
	goto P
Q:
	b4 = base.B2i32(c == 0)
	if c == 0 {
		g = c
		u = b4
		goto e
	}
	aO = c & 3
	if aO != 0 {
		g = c
		u = aO
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = base.B2i32(aP&31 != 20)
	if aP&31 != 20 {
		k = c
		aS = aQ
		goto V
	}
	G = aQ
	goto R
S:
	m.StepsLeft = b - 1
	b6 = Fn7932(m, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		J = c
		K = G
		L = 0
		goto c
	}
	aj = b6
	goto T
W:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	ca = base.B2i32(aT&31 != 5)
	if aT&31 != 5 {
		g = k
		u = ca
		goto e
	}
	ak = k
	I = k
	goto aa
X:
	m.StepsLeft = b - 1
	cc = Fn6096(m, g, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cd = m.G1
	if cd == aU {
		J = g
		K = u
		L = aU
		goto c
	}
	H = cc
	goto Y
ab:
	m.StepsLeft = b - 1
	cg = Fn7941(m, I)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		J = ak
		K = I
		L = 2
		goto c
	}
	aV = cg
	goto ac
ad:
	m.G0 = t + 16
	aY = al
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	ck = *(*int32)(unsafe.Add(a, _consts[5]))
	an = ck
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3993(m, an, 16860708, t)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		J = an
		K = aX
		L = 3
		goto c
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ap = 0
	cz = m.G1
	if cz == 2 {
		goto aj
	}
	d = i
	aZ = ap
	a0 = ap
ak:
	cH = m.G1
	if cH == 2 {
		goto al
	}
	v = ap
am:
	cO = m.G1
	if cO == 0 {
		goto an
	}
	N = aZ
	l = a0
ao:
	cQ = m.G1
	if cQ == 0 {
		goto ap
	}
	w = N
aq:
	cT = m.G1
	if w != 0 {
		goto ar
	}
	a2 = 1
as:
	if a2 != 0 {
		goto at
	}
	x = w
au:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(v == 1) != 0 {
		goto av
	}
	as = d
aw:
	c1 = m.G1
	if c1 == 0 {
		goto ax
	}
	O = as
ay:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(v == 2) != 0 {
		goto az
	}
	a6 = O
aA:
	c5 = m.G1
	if c5 == 0 {
		goto aB
	}
	a7 = a6
aC:
	P = a7
	a8 = x
aD:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(v == 3) != 0 {
		goto aE
	}
	a9 = P
aF:
	da = m.G1
	if da == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bb = 1
	dk = m.G1
	if dk == bb {
		n = h
		o = i
		p = F
		q = bb
		goto a
	}
	au = ba
	goto u
aj:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aq)))
	cF = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d = cE
	aZ = cG
	a0 = cF
	goto ak
d:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = S
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(at))) = Q
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = l
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	ba = 0
	goto h
al:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	v = cN
	goto am
an:
	cP = m.G0
	a1 = cP - 16
	m.G0 = a1
	N = base.B2i32(d == 0)
	l = a1
	goto ao
ap:
	if N != 0 {
		goto i
	}
	if d&3 != 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if cR&31 == 5 {
		P = d
		a8 = N
		goto aD
	}
i:
	cS = *(*int32)(unsafe.Add(a, _consts[37]))
	w = cS
	goto aq
ar:
	a2 = cT
	goto as
at:
	cU = m.G1
	a3 = 0
	if base.B2i32(cU == a3)|base.B2i32(v == a3) != 0 {
		goto aH
	}
	ar = w
aI:
	cX = m.G1
	if cX == 0 {
		goto aJ
	}
aK:
	x = ar
	goto au
aH:
	m.StepsLeft = b - 1
	cV = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		Q = d
		R = w
		S = 0
		goto d
	}
	ar = cV
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, _consts[37])) = ar
	goto aK
av:
	a4 = 0
	m.StepsLeft = b - 1
	cZ = Fn8763(m, d, x, a4, a4, d)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	c0 = m.G1
	if c0 == a5 {
		Q = d
		R = x
		S = a5
		goto d
	}
	as = cZ
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = as
	O = l + 12
	goto ay
az:
	m.StepsLeft = b - 1
	c3 = Fn7606(m, O)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		Q = O
		R = x
		S = 2
		goto d
	}
	a6 = c3
	goto aA
aB:
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a7 = c6
	goto aC
aE:
	m.StepsLeft = b - 1
	c8 = Fn4283(m, P)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		Q = P
		R = a8
		S = 3
		goto d
	}
	a9 = c8
	goto aF
aG:
	m.G0 = l + 16
	ba = a9
	goto h
v:
	bc = j + 12
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(bc))) = au
	dm = m.G0
	av = dm - 16
	m.G0 = av
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = T
	aw = *(*int32)(unsafe.Add(a, uint32(T+8)))
	dn = *(*int32)(unsafe.Add(a, uint32(aw+44)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if do&128 == 0 {
		goto aL
	}
	ax = 2
	dp = *(*int32)(unsafe.Add(a, uint32(T)))
	dq = *(*int32)(unsafe.Add(a, uint32(T+4)))
	y = aw + 72
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dp+dq<<(uint(ax)%32)) <= uint32(y-16) {
		e = ax
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(y)))
	bd = *(*int32)(unsafe.Add(a, uint32(dr)))
	if bd&128 != 0 {
		goto aN
	}
	ay = y - 16
aO:
	if ay == 0 {
		goto aP
	}
	be = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	bf = Fn5668(m, be)
	a = m.M
	b = m.StepsLeft
	if bf&-3 != 0 {
		e = bf
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn5667(m, be)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, _consts[57]))
	if z == ds {
		goto aQ
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if bg < 10 {
		goto j
	}
	bh = z + 16
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if dt&32 != 0 {
		goto aR
	}
	U = bh
aS:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(U+bg-1))))
	if dv != 41 {
		goto j
	}
	eW = *(*int64)(unsafe.Add(a, uint32(U)))
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(U+8))))
	if eW^8386019631004280104|(eX^32) == 0 {
		e = 2
		goto b
	}
j:
	e = z
b:
	m.G0 = av + 16
	A = e
	B = base.B2i32(e != 2)
	goto w
aL:
	ay = aw + 28
	goto aO
aN:
	if bd&2048 != 0 {
		y = y + 28
		goto aM
	}
	e = ax
	goto b
aP:
	e = 2
	goto b
aQ:
	e = 2
	goto b
aR:
	du = *(*int32)(unsafe.Add(a, uint32(bh)))
	U = du
	goto aS
x:
	bi = dw
	goto y
z:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 2) != 0 {
		goto aT
	}
aU:
	ea = m.G1
	if ea == 0 {
		goto aV
	}
	goto A
aT:
	az = 0
	dy = m.G1
	if dy == 2 {
		goto aW
	}
	C = 16960130
	V = az
	bj = az
aX:
	dG = m.G1
	if dG == 2 {
		goto aY
	}
	W = az
aZ:
	dN = m.G1
	if dN == 0 {
		goto a0
	}
	X = bj
a1:
	dP = m.G1
	bk = 0
	if base.B2i32(dP == bk)|base.B2i32(W == bk) != 0 {
		goto a2
	}
	Y = V
a3:
	dS = m.G1
	if dS == 0 {
		goto a4
	}
	Z = X
a5:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(W == 1) != 0 {
		goto a6
	}
	aC = C
a7:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(W == 2) != 0 {
		goto a8
	}
a9:
	dZ = m.G1
	if dZ == 0 {
		goto ba
	}
bb:
	d9 = m.G1
	if d9 == 1 {
		n = h
		o = A
		p = B
		q = 2
		goto a
	}
	goto aU
aW:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 12
	dC = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(aA)))
	dE = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	C = dD
	V = dF
	bj = dE
	goto aX
f:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = aG
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aF
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 12
	goto bb
aY:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	W = dM
	goto aZ
a0:
	dO = m.G0
	aB = dO - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = V
	X = aB
	goto a1
a2:
	m.StepsLeft = b - 1
	dQ = Fn3615(m)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		aD = C
		aE = V
		aF = X
		aG = 0
		goto f
	}
	Y = dQ
	goto a3
a4:
	dT = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = dT
	goto a5
a6:
	m.StepsLeft = b - 1
	dV = Fn7439(m, Y, C, Z)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dW = m.G1
	if dW == bl {
		aD = C
		aE = Y
		aF = Z
		aG = bl
		goto f
	}
	aC = dV
	goto a7
a8:
	bm = 2
	m.StepsLeft = b - 1
	Fn4089(m, bm, aC)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		aD = aC
		aE = Y
		aF = Z
		aG = bm
		goto f
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ec = m.G1
	if ec == 2 {
		goto bc
	}
	aa = A
bd:
	ej = m.G1
	ek = m.G1
	if ek == 2 {
		goto be
	}
	bn = 0
bf:
	if base.B2i32(ej == 0)|base.B2i32(bn == 0) != 0 {
		goto bg
	}
	bp = aa
bh:
	et = m.G1
	if et == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eE = m.G1
	if eE == 1 {
		n = h
		o = A
		p = B
		q = 3
		goto a
	}
	ab = br
	goto C
bc:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aa = ei
	goto bd
bj:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + bq
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = aa
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + bq
	br = 0
	goto k
be:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bn = eq
	goto bf
bg:
	bo = 1
	m.StepsLeft = b - 1
	er = Fn4314(m, aa, bo)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == bo {
		goto bj
	}
	bp = er
	goto bh
bi:
	br = bp
	goto k
D:
	eG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = eG
	goto E
F:
	m.StepsLeft = b - 1
	eI = Fn4305(m, ac, ab)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		n = h
		o = ab
		p = ac
		q = 4
		goto a
	}
	aI = eI
	goto G
H:
	m.StepsLeft = b - 1
	Fn8521(m, ae, h, aI)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		n = h
		o = aI
		p = ac
		q = 5
		goto a
	}
	goto I
J:
	m.G0 = j + 16
	m.StepsLeft = b
	return 2
}
func Fn5856(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, Z, aa, ab, ac, n, ad, ae, o, p, af, ag, ah, ai, aj, ak int32
	var al, q, am, A, an, ao, r, B, C, D, ap, aq, g, ar, as, at int32
	var au, av, h, aw, ax, ay, E, F, G, az, aA, aB, aC, aD, aE, aF int32
	var s, aG, aH, t, H, aI, i, j, u, aJ, I, aK, aL, d, aM, v int32
	var aN, aO, aP, J, aQ, aR, K, L, N, aS, aT, aU, aV, aW, aX, k int32
	var aY, aZ, a0, O, P, a1, Q, a2, R, a3, a4, a5, a6, a7, a8, w int32
	var a9, ba, bb int32
	var bc, x, bd, c, S, T, l, f, e, U, V, W, y, be, z, X float64
	Y = m.G1
	if Y == 2 {
		goto e
	}
	o = l0
	p = l1
	x = float64(0)
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	q = 0
h:
	am = m.G1
	A = 0
	if base.B2i32(am == A)|base.B2i32(q == A) != 0 {
		goto i
	}
	c = x
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	y = c
l:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(q == 1) != 0 {
		goto m
	}
	Q = o
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	bc = *(*float64)(unsafe.Add(a, uint32(n)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = ad
	p = ae
	x = bc
	goto f
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = R
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	*(*float64)(unsafe.Add(a, uint32(w)+8)) = X
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 16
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
	q = al
	goto h
i:
	m.StepsLeft = b - 1
	bd = Fn6117(m, p)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		X = x
		R = 0
		goto b
	}
	c = bd
	goto j
k:
	r = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 2146435072 <= uint32(r) {
		goto p
	}
	if 1048575 < uint32(r) {
		goto q
	}
	S = base.F64_mul(c, float64(1.8014398509481984e+16))
	B = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(S))>>32)) & 2147483647
	if B == 0 {
		V = c
		goto r
	}
	T = S
	C = B
	D = 696219795
s:
	ap = base.I32_div_u_s(C, int32(3))
	l = base.F64_copysign(base.F64_reinterpret_i64(base.I64_extend_i32_u(D+ap)<<32), T)
	f = base.F64_mul(base.F64_mul(l, l), base.F64_div(l, c))
	e = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_mul(l, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(0.14599619288661245)), float64(-0.758397934778766))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(1.6214297201053545)), float64(-1.8849797954337717))), float64(1.87595182427177)))))&-1073741824 + 2147483648)
	U = base.F64_div(c, base.F64_mul(e, e))
	V = base.F64_add(base.F64_mul(e, base.F64_div(base.F64_sub(U, e), base.F64_add(base.F64_add(e, e), U))), e)
r:
	W = V
t:
	y = W
	goto l
p:
	W = base.F64_add(c, c)
	goto t
q:
	T = c
	C = r
	D = 715094163
	goto s
m:
	g = 0
	ar = m.G1
	if ar == 2 {
		goto u
	}
	z = y
	E = g
	F = g
	G = g
v:
	az = m.G1
	if az == 2 {
		goto w
	}
	s = g
x:
	aG = m.G1
	if aG == 0 {
		goto y
	}
	i = E
	j = F
	u = G
z:
	aJ = m.G1
	I = 0
	if base.B2i32(aJ == I)|base.B2i32(s == I) != 0 {
		goto A
	}
	d = i
B:
	aM = m.G1
	if aM == 0 {
		goto C
	}
	v = j
D:
	aN = m.G1
	if aN == 0 {
		goto E
	}
F:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(s == 1) != 0 {
		goto G
	}
a:
	aR = m.G1
	if aR == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = 1
	a1 = m.G1
	if a1 == P {
		X = y
		R = P
		goto b
	}
	Q = O
	goto n
u:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(av)))
	be = *(*float64)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = be
	E = ay
	F = aw
	G = ax
	goto v
d:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = N
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*float64)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 20
	O = 0
	goto c
w:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	s = aF
	goto x
y:
	aH = m.G0
	t = aH - 16
	m.G0 = t
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = H
	aI = *(*int32)(unsafe.Add(a, _consts[34]))
	i = H
	j = aI
	u = t
	goto z
A:
	m.StepsLeft = b - 1
	aK = Fn4462(m, i, j, 4, 20)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		K = i
		L = j
		N = 0
		goto d
	}
	d = aK
	goto B
C:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = z
	v = base.B2i32(d == 0)
	goto D
E:
	if v != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aO&8 != 0 {
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	J = 1
	aQ = m.G1
	if aQ == J {
		K = d
		L = v
		N = J
		goto d
	}
	goto a
H:
	m.G0 = u + 16
	O = d
	goto c
o:
	m.StepsLeft = b
	return Q
}
func Fn5939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, af, ag, ah, ai, aj, u, ak, al, am, i, j, c, an, ao, ap int32
	var aq, ar, as, at, f, au, av, K, L, aw, v, N, w, r, x, ax int32
	var O, ay, az, P, y, g, aA, Q, aB, s, R, aC, aD, S, aE, z int32
	var aF, e, aG, k, aH, aI, aJ, aK, aL, A, aM, l, aN, B, aO, aP int32
	var aQ, aR, aS, C, aT, aU, aV, d, T, U, aW, aX, aY, aZ, a0, a1 int32
	var a2, D, a3, a4, V, W, n, a5, t, h, a6, X, a7, a8, E, a9 int32
	var ba, bb, Y, bc, Z, bd, aa, ab, be, bf, bg, bh, bi, bj, F, bk int32
	var bl, bm, ac, bn, G, bo, H, ad, bp, ae, bq, br, o, p, q, bs int32
	var bt, bu, bv, bw, bx, I, by, bz, bA int32
	J = 0
	af = m.G1
	if af == 2 {
		goto h
	}
	i = l0
	j = l1
	c = l2
i:
	an = m.G1
	if an == 2 {
		goto j
	}
	f = J
k:
	au = m.G1
	av = m.G1
	if av != 0 {
		goto l
	}
	K = base.B2i32(2 <= uint32(i))
m:
	if K != 0 {
		goto n
	}
	L = 1
o:
	if L != 0 {
		goto p
	}
	H = i
	ad = j
q:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 4) != 0 {
		goto r
	}
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	al = *(*int32)(unsafe.Add(a, uint32(u)+4))
	am = *(*int32)(unsafe.Add(a, uint32(u)+8))
	i = ak
	j = al
	c = am
	goto i
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = q
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(I))) = o
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = c
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	m.StepsLeft = b
	return 0
j:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	f = at
	goto k
l:
	K = J
	goto m
n:
	L = au
	goto o
p:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	r = i
	x = j
v:
	ax = m.G1
	O = 0
	if base.B2i32(ax == O)|base.B2i32(f == O) != 0 {
		goto w
	}
	P = r
x:
	y = x
	g = P
d:
	aA = m.G1
	Q = 1
	aB = m.G1
	if aB != 0 {
		goto y
	}
	s = base.B2i32(c&Q == 0)
z:
	if s != 0 {
		goto A
	}
	R = Q
B:
	if R != 0 {
		goto C
	}
	e = g
D:
	aG = m.G1
	if aG != 0 {
		goto E
	}
	k = base.B2i32(c == 0)
F:
	aH = m.G1
	if aH == 0 {
		goto G
	}
H:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
	A = e
J:
	aM = m.G1
	if aM == 0 {
		goto K
	}
	l = A
c:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
	G = l
M:
	bo = m.G1
	if bo == 0 {
		goto N
	}
	H = G
	ad = k
	goto q
u:
	if i == 0 {
		y = j
		g = 10
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	N = 0
	w = base.B2i32(v&1 == N)
	if w != N {
		r = v
		x = w
		goto v
	}
	y = w
	g = v >> 1
	goto d
w:
	m.StepsLeft = b - 1
	ay = Fn5901(m, r)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		o = r
		p = x
		q = 0
		goto a
	}
	P = ay
	goto x
y:
	s = y
	goto z
A:
	R = aA
	goto B
C:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(f == 1) != 0 {
		goto O
	}
	z = g
P:
	aF = m.G1
	if aF == 0 {
		goto Q
	}
	e = z
	goto D
O:
	m.StepsLeft = b - 1
	aD = Fn5938(m, c, g)
	a = m.M
	b = m.StepsLeft
	S = 1
	aE = m.G1
	if aE == S {
		o = g
		p = s
		q = S
		goto a
	}
	z = aD
	goto P
Q:
	m.StepsLeft = b
	return z
E:
	k = s
	goto F
G:
	if k != 0 {
		l = e
		goto c
	}
	if c&2 != 0 {
		l = e
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI&31 != 10 {
		l = e
		goto c
	}
	goto H
I:
	m.StepsLeft = b - 1
	aK = Fn3292(m, c, e)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		o = e
		p = k
		q = 2
		goto a
	}
	A = aK
	goto J
K:
	m.StepsLeft = b
	return A
L:
	B = 0
	aO = m.G1
	if aO == 2 {
		goto R
	}
	d = c
	T = B
	U = B
S:
	aW = m.G1
	if aW == 2 {
		goto T
	}
	D = B
U:
	a3 = m.G1
	if a3 == 0 {
		goto V
	}
	t = T
	h = U
W:
	a6 = m.G1
	X = 0
	if base.B2i32(a6 == X)|base.B2i32(D == X) != 0 {
		goto X
	}
	E = t
Y:
	a9 = m.G1
	if a9 == 0 {
		goto Z
	}
aa:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(D == 1) != 0 {
		goto ab
	}
	Z = d
ac:
	bd = m.G1
	if bd == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bn = m.G1
	if bn == 1 {
		o = l
		p = k
		q = 3
		goto a
	}
	G = ac
	goto M
R:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d = aT
	T = aV
	U = aU
	goto S
f:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ab
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 12
	ac = 0
	goto e
T:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	D = a2
	goto U
V:
	a4 = m.G0
	V = a4 - 16
	m.G0 = V
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	n = d + 4
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	t = a5
	h = V
	goto W
g:
	switch d {
	case 0:
		n = 18725124
		goto b
	default:
	case 2:
		goto ae
	case 6:
		goto af
	}
	if d&1 != 0 {
		goto ag
	}
	W = 18726620
ah:
	n = W
	goto b
af:
	n = 18725120
	goto b
ae:
	n = 18725116
	goto b
ag:
	W = 18725052
	goto ah
X:
	m.StepsLeft = b - 1
	a7 = Fn8438(m, t)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		aa = t
		ab = 0
		goto f
	}
	E = a7
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	goto aa
ab:
	m.StepsLeft = b - 1
	bb = Fn7449(m, 16941092, h)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bc = m.G1
	if bc == Y {
		aa = E
		ab = Y
		goto f
	}
	Z = bb
	goto ac
ad:
	m.G0 = h + 16
	ac = Z
	goto e
N:
	m.StepsLeft = b
	return G
r:
	ae = 1
	m.StepsLeft = b - 1
	Fn8601(m, H, 0, ae)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == ae {
		o = H
		p = ad
		q = 4
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, P, Q, R, S, T, l, U, V, W, X, d, f, n, u, Y int32
	var Z, aa, ab, ac, ad, ae, e, af, A, ag, ah, ai, aj, ak, al, am int32
	var o, an, ao, ap, aq, ar, as, at, au, B, C, av, aw, D, ax, ay int32
	var az, aA, aB, aC, E, aD, aE, aF, aG, aH, F, aI, c, aJ, aK, G int32
	var H, aL, I, aM, aN, J, aO, v, aP, K, aQ, L, p, g, aR, q int32
	var aS, aT, aU, w, aV, r, aW, aX, aY, s, aZ, a0, a1, x, a2, y int32
	var N, a3, O, a4, a5, h, i, j, k, a6, a7, a8, a9, ba, bb, t int32
	var bc, bd, be int32
	z = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	d = l0
	f = l1
	n = l2
	u = z
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	e = z
f:
	af = m.G1
	A = 0
	if base.B2i32(af == A)|base.B2i32(e == A) != 0 {
		goto g
	}
	c = n
h:
	aJ = m.G1
	aK = m.G1
	if aK != 0 {
		goto i
	}
	G = base.B2i32(2 <= uint32(d))
j:
	if G != 0 {
		goto k
	}
	H = 1
l:
	if H != 0 {
		goto m
	}
	y = d
	N = f
n:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 5) != 0 {
		goto o
	}
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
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
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	V = *(*int32)(unsafe.Add(a, uint32(l)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = U
	f = X
	n = V
	u = W
	goto d
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = k
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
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
	e = ae
	goto f
g:
	ag = m.G1
	if ag == 2 {
		goto r
	}
	o = n
s:
	an = m.G1
	ao = m.G1
	if ao == 2 {
		goto t
	}
	B = 0
u:
	if base.B2i32(an == 0)|base.B2i32(B == 0) != 0 {
		goto v
	}
	D = o
w:
	ax = m.G1
	if ax == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = m.G1
	if aI == 1 {
		h = d
		i = f
		j = n
		k = 0
		goto a
	}
	c = F
	goto h
r:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	o = am
	goto s
y:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + E
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = o
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + E
	F = 0
	goto b
t:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	B = au
	goto u
v:
	C = 1
	m.StepsLeft = b - 1
	av = Fn6111(m, o, C)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == C {
		goto y
	}
	D = av
	goto w
x:
	F = D
	goto b
i:
	G = u
	goto j
k:
	H = aJ
	goto l
m:
	aL = m.G1
	if d != 0 {
		goto z
	}
	I = 1
A:
	if I != 0 {
		goto B
	}
	K = d
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
	p = K
	g = f
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	q = p
G:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	w = q
I:
	aV = m.G1
	if aV == 0 {
		goto J
	}
	r = w
K:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
	s = r
M:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
	x = s
O:
	a2 = m.G1
	if a2 == 0 {
		goto P
	}
	y = x
	N = g
	goto n
z:
	I = aL
	goto A
B:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 1) != 0 {
		goto Q
	}
	v = d
R:
	aP = m.G1
	if aP == 0 {
		goto S
	}
	K = v
	goto C
Q:
	m.StepsLeft = b - 1
	aN = Fn5907(m, c, 0)
	a = m.M
	b = m.StepsLeft
	J = 1
	aO = m.G1
	if aO == J {
		h = d
		i = f
		j = c
		k = J
		goto a
	}
	v = aN
	goto R
S:
	m.StepsLeft = b
	return v
D:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	p = L
	g = base.B2i32(L&1 == 0)
	goto E
F:
	if g != 0 {
		r = p
		goto K
	}
	q = p >> 1
	goto G
H:
	m.StepsLeft = b - 1
	aT = Fn5907(m, c, q)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		h = q
		i = g
		j = c
		k = 2
		goto a
	}
	w = aT
	goto I
J:
	m.StepsLeft = b
	return w
L:
	m.StepsLeft = b - 1
	aX = Fn5901(m, r)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		h = r
		i = g
		j = c
		k = 3
		goto a
	}
	s = aX
	goto M
N:
	m.StepsLeft = b - 1
	a0 = Fn5907(m, c, s)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		h = s
		i = g
		j = c
		k = 4
		goto a
	}
	x = a0
	goto O
P:
	m.StepsLeft = b
	return x
o:
	O = 1
	m.StepsLeft = b - 1
	Fn8601(m, y, 0, O)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == O {
		h = y
		i = N
		j = c
		k = 5
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, P, Q, R, S, T, l, U, V, W, X, d, f, n, u, Y int32
	var Z, aa, ab, ac, ad, ae, e, af, A, ag, ah, ai, aj, ak, al, am int32
	var o, an, ao, ap, aq, ar, as, at, au, B, C, av, aw, D, ax, ay int32
	var az, aA, aB, aC, E, aD, aE, aF, aG, aH, F, aI, c, aJ, aK, G int32
	var H, aL, I, aM, aN, J, aO, v, aP, K, aQ, L, p, g, aR, q int32
	var aS, aT, aU, w, aV, r, aW, aX, aY, s, aZ, a0, a1, x, a2, y int32
	var N, a3, O, a4, a5, h, i, j, k, a6, a7, a8, a9, ba, bb, t int32
	var bc, bd, be int32
	z = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	d = l0
	f = l1
	n = l2
	u = z
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	e = z
f:
	af = m.G1
	A = 0
	if base.B2i32(af == A)|base.B2i32(e == A) != 0 {
		goto g
	}
	c = n
h:
	aJ = m.G1
	aK = m.G1
	if aK != 0 {
		goto i
	}
	G = base.B2i32(2 <= uint32(d))
j:
	if G != 0 {
		goto k
	}
	H = 1
l:
	if H != 0 {
		goto m
	}
	y = d
	N = f
n:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 5) != 0 {
		goto o
	}
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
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
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	V = *(*int32)(unsafe.Add(a, uint32(l)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = U
	f = X
	n = V
	u = W
	goto d
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = k
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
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
	e = ae
	goto f
g:
	ag = m.G1
	if ag == 2 {
		goto r
	}
	o = n
s:
	an = m.G1
	ao = m.G1
	if ao == 2 {
		goto t
	}
	B = 0
u:
	if base.B2i32(an == 0)|base.B2i32(B == 0) != 0 {
		goto v
	}
	D = o
w:
	ax = m.G1
	if ax == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = m.G1
	if aI == 1 {
		h = d
		i = f
		j = n
		k = 0
		goto a
	}
	c = F
	goto h
r:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	o = am
	goto s
y:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + E
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = o
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + E
	F = 0
	goto b
t:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	B = au
	goto u
v:
	C = 1
	m.StepsLeft = b - 1
	av = Fn6111(m, o, C)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == C {
		goto y
	}
	D = av
	goto w
x:
	F = D
	goto b
i:
	G = u
	goto j
k:
	H = aJ
	goto l
m:
	aL = m.G1
	if d != 0 {
		goto z
	}
	I = 1
A:
	if I != 0 {
		goto B
	}
	K = d
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
	p = K
	g = f
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	q = p
G:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	w = q
I:
	aV = m.G1
	if aV == 0 {
		goto J
	}
	r = w
K:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
	s = r
M:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
	x = s
O:
	a2 = m.G1
	if a2 == 0 {
		goto P
	}
	y = x
	N = g
	goto n
z:
	I = aL
	goto A
B:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 1) != 0 {
		goto Q
	}
	v = d
R:
	aP = m.G1
	if aP == 0 {
		goto S
	}
	K = v
	goto C
Q:
	m.StepsLeft = b - 1
	aN = Fn5914(m, c, 0)
	a = m.M
	b = m.StepsLeft
	J = 1
	aO = m.G1
	if aO == J {
		h = d
		i = f
		j = c
		k = J
		goto a
	}
	v = aN
	goto R
S:
	m.StepsLeft = b
	return v
D:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	p = L
	g = base.B2i32(L&1 == 0)
	goto E
F:
	if g != 0 {
		r = p
		goto K
	}
	q = p >> 1
	goto G
H:
	m.StepsLeft = b - 1
	aT = Fn5914(m, c, q)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		h = q
		i = g
		j = c
		k = 2
		goto a
	}
	w = aT
	goto I
J:
	m.StepsLeft = b
	return w
L:
	m.StepsLeft = b - 1
	aX = Fn5901(m, r)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		h = r
		i = g
		j = c
		k = 3
		goto a
	}
	s = aX
	goto M
N:
	m.StepsLeft = b - 1
	a0 = Fn5914(m, c, s)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		h = s
		i = g
		j = c
		k = 4
		goto a
	}
	x = a0
	goto O
P:
	m.StepsLeft = b
	return x
o:
	O = 1
	m.StepsLeft = b - 1
	Fn8601(m, y, 0, O)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == O {
		h = y
		i = N
		j = c
		k = 5
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6127(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6, a7, q, P, Q, aw int32
	var R, a8, a9, ba, bb, bc, bd, be, g, bf, bg, r, s, t, bh, ax int32
	var bi, bj, d, bk, bl, u, e, bm, ay, S, bn, bo, bp, bq, br, bs int32
	var az, bt, bu, v, T, bv, bw, bx, by, bz, bA, bB, bC, aA, bD, bE int32
	var aB, bF, bG, bH, bI, bJ, bK, bL, aC, bM, bN, bO, aD, aE, bP, U int32
	var bQ, aF, V, bR, w, bS, x, bT, bU, bV, bW, bX, y, bY, bZ, b0 int32
	var b1, W, aG, X, Y, b2, b3, b4, b5, b6, b7, b8, z, b9, ca, A int32
	var B, h, cb, aH, cc, cd, C, ce, aI, cf, D, E, cg, ch, aJ, ci int32
	var F, cj, ck, cl, aK, cm, Z, aa, ab, ac, cn, co, cp, cq, cr, cs int32
	var G, ct, cu, cv, aL, cw, ad, cx, aM, ae, af, cy, aN, cz, cA, cB int32
	var cC, cD, ag, cE, cF, cG, H, f, aO, cH, cI, cJ, cK, cL, cM, cN int32
	var I, cO, cP, ah, c, cQ, aP, ai, cR, aQ, cS, cT, J, cU, cV, cW int32
	var K, cX, cY, aR, cZ, aj, c0, L, ak, c1, c2, c3, aS, c4, al, am int32
	var an, c5, c6, c7, c8, c9, da, ao, db, dc, dd, aT, de, N, df, dg int32
	var dh, di, dj, dk, ap, dl, dm, dn, O, aq, ar, do, dp, dq, dr, ds int32
	var dt, du, as, dv, aU, dw, dx, at, dy, aV, dz, dA, aW, aX, dB, dC int32
	var dD, dE, dF, dG, au, dH, dI, dJ, dK, dL, av, dM, j, k, l, n int32
	var dN, dO, dP, dQ, dR, dS, o, dT, dU, dV int32
	p = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	q = l0
	P = l1
	Q = p
	aw = p
	R = p
k:
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	g = p
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	s = P
	t = aw
o:
	bh = m.G1
	ax = 0
	if base.B2i32(bh == ax)|base.B2i32(g == ax) != 0 {
		goto p
	}
	d = s
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	u = Q
	e = R
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	S = u
u:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	U = d
w:
	bQ = m.G1
	if bQ == 0 {
		av = U
		goto d
	}
	aF = U
	V = S
x:
	bR = m.G1
	if bR != 0 {
		goto y
	}
	w = 2
z:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	ad = V
B:
	cx = m.G1
	if ad != 0 {
		goto C
	}
	aM = 1
D:
	if aM == 0 {
		av = w
		goto d
	}
	ae = w
	af = ad
E:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	N = ae
G:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	dL = m.G1
	if dL == 0 {
		goto J
	}
	av = N
d:
	dM = m.G1
	if dM == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q = a3
	P = a7
	Q = a4
	aw = a5
	R = a6
	goto k
a:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = n
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 20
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
	g = be
	goto m
n:
	bg = m.G0
	r = bg - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = P
	s = r + 12
	t = r
	goto o
p:
	m.StepsLeft = b - 1
	bi = Fn7957(m, s)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		j = s
		k = Q
		l = R
		n = 0
		goto a
	}
	d = bi
	goto q
r:
	bl = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = base.B2i32(d == 0)
	e = bl
	goto s
t:
	if u != 0 {
		aF = d
		V = u
		goto x
	}
	ay = base.B2i32(base.B2i32(d&14 == 2)&base.B2i32(174 < uint32(d)) == 0)
	if base.B2i32(d&14 == 2)&base.B2i32(174 < uint32(d)) == 0 {
		ae = d
		af = ay
		goto E
	}
	S = ay
	goto u
v:
	bo = m.G1
	if bo == 2 {
		goto L
	}
	v = q
	T = d
M:
	bv = m.G1
	bw = m.G1
	if bw == 2 {
		goto N
	}
	aA = 0
O:
	if base.B2i32(bv == 0)|base.B2i32(aA == 0) != 0 {
		goto P
	}
	aB = v
Q:
	bF = m.G1
	if bF == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = 1
	bP = m.G1
	if bP == aE {
		j = d
		k = S
		l = e
		n = aE
		goto a
	}
	U = aD
	goto w
L:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	bu = *(*int32)(unsafe.Add(a, uint32(az)+4))
	v = bt
	T = bu
	goto M
S:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = v
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = T
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	aD = 0
	goto e
N:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	aA = bC
	goto O
P:
	m.StepsLeft = b - 1
	bD = Fn8485(m, v, T, 2)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto S
	}
	aB = bD
	goto Q
R:
	aD = aB
	goto e
y:
	w = aF
	goto z
A:
	x = 0
	bT = m.G1
	if bT == 2 {
		goto T
	}
	W = e
	aG = x
	X = x
	Y = x
U:
	b2 = m.G1
	if b2 == 2 {
		goto V
	}
	z = x
W:
	b9 = m.G1
	if b9 == 0 {
		goto X
	}
	B = W
	h = aG
Y:
	cb = m.G1
	aH = 0
	if base.B2i32(cb == aH)|base.B2i32(z == aH) != 0 {
		goto Z
	}
	C = X
aa:
	ce = m.G1
	if ce == 0 {
		goto ab
	}
	D = B
	E = Y
ac:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(z == 1) != 0 {
		goto ad
	}
	F = D
ae:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(z == 2) != 0 {
		goto af
	}
	aK = F
ag:
	cm = m.G1
	if cm == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cw = m.G1
	if cw == 1 {
		j = w
		k = V
		l = e
		n = 2
		goto a
	}
	ad = aL
	goto B
T:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	W = bY
	aG = bZ
	X = b1
	Y = b0
	goto U
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ac
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aa
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aL = 0
	goto f
V:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	z = b8
	goto W
X:
	ca = m.G0
	A = ca - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = W
	B = A + 12
	h = A
	goto Y
Z:
	m.StepsLeft = b - 1
	cc = Fn7611(m, B)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		Z = B
		aa = X
		ab = Y
		ac = 0
		goto b
	}
	C = cc
	goto aa
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	D = aI
	E = cf
	goto ac
ad:
	m.StepsLeft = b - 1
	ch = Fn3570(m, D)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	ci = m.G1
	if ci == aJ {
		Z = D
		aa = C
		ab = E
		ac = aJ
		goto b
	}
	F = ch
	goto ae
af:
	m.StepsLeft = b - 1
	ck = Fn7935(m, C, E, F, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		Z = F
		aa = C
		ab = E
		ac = 2
		goto b
	}
	aK = ck
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	m.G0 = h + 16
	aL = base.B2i32(aK == 2)
	goto f
C:
	aM = cx
	goto D
F:
	aN = 0
	cz = m.G1
	if cz == 2 {
		goto ai
	}
	H = 17977840
	f = 50
	aO = aN
aj:
	cH = m.G1
	if cH == 2 {
		goto ak
	}
	I = aN
al:
	cO = m.G1
	if cO == 0 {
		goto am
	}
	c = aO
an:
	cQ = m.G1
	if cQ == 0 {
		goto ao
	}
	ai = H
ap:
	cR = m.G1
	aQ = 0
	if base.B2i32(cR == aQ)|base.B2i32(I == aQ) != 0 {
		goto aq
	}
ar:
	cT = m.G1
	if cT == 0 {
		goto as
	}
	J = ai
g:
	cU = m.G1
	if cU == 0 {
		goto at
	}
	K = J
au:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(I == 1) != 0 {
		goto av
	}
	aj = K
aw:
	c0 = m.G1
	if c0 == 0 {
		goto ax
	}
	L = aj
	ak = f
ay:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(I == 2) != 0 {
		goto az
	}
	aS = L
aA:
	c4 = m.G1
	if c4 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	de = m.G1
	if de == 1 {
		j = ae
		k = af
		l = e
		n = 3
		goto a
	}
	N = aT
	goto G
ai:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	cF = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	H = cE
	f = cG
	aO = cF
	goto aj
c:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = an
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = c
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	aT = 0
	goto h
ak:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	I = cN
	goto al
am:
	cP = m.G0
	ah = cP - 32
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = 1610612736
	c = ah
	goto an
ao:
	if H != 0 {
		J = H
		goto g
	}
	aP = 17013876
	if f == 0 {
		J = aP
		goto g
	}
	ai = aP
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		al = ai
		am = f
		an = 0
		goto c
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	cV = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cV
	cW = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(cW)
	K = c + 4
	goto au
av:
	m.StepsLeft = b - 1
	cY = Fn7529(m, K)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cZ = m.G1
	if cZ == aR {
		al = K
		am = f
		an = aR
		goto c
	}
	aj = cY
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj
	L = c + 4
	ak = c + 30
	goto ay
az:
	m.StepsLeft = b - 1
	c2 = Fn7513(m, 18726576, L, ak)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		al = L
		am = ak
		an = 2
		goto c
	}
	aS = c2
	goto aA
aB:
	m.G0 = c + 32
	aT = aS
	goto h
H:
	dg = m.G1
	if dg == 2 {
		goto aC
	}
	O = N
	aq = q
	ar = e
aD:
	do = m.G1
	if do == 2 {
		goto aE
	}
	as = 0
aF:
	dv = m.G1
	aU = 0
	if base.B2i32(dv == aU)|base.B2i32(as == aU) != 0 {
		goto aG
	}
	at = O
aH:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(as == 1) != 0 {
		goto aI
	}
aJ:
	dA = m.G1
	if dA == 0 {
		goto aK
	}
aL:
	dK = m.G1
	if dK == 1 {
		j = N
		k = af
		l = e
		n = 4
		goto a
	}
	goto I
aC:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(ap)))
	dm = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	O = dl
	aq = dm
	ar = dn
	goto aD
i:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aX
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aW
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ar
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	goto aL
aE:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	as = du
	goto aF
aG:
	m.StepsLeft = b - 1
	dw = Fn4032(m, O, aq, ar)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		aW = O
		aX = 0
		goto i
	}
	at = dw
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4122(m, at)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dz = m.G1
	if dz == aV {
		aW = at
		aX = aV
		goto i
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.G0 = t + 16
	m.StepsLeft = b
	return av
}
func Fn6129(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bc, bd, be, bf, bg, k, bh, bi, bj, bk, bl, s, R, S, aF int32
	var T, bm, bn, bo, bp, bq, br, bs, h, bt, bu, t, u, v, bv, aG int32
	var bw, bx, d, by, bz, w, f, bA, aH, U, bB, V, bC, bD, bE, bF int32
	var bG, W, bH, bI, bJ, e, X, aI, bK, bL, bM, bN, bO, bP, bQ, Y int32
	var bR, aJ, Z, i, bS, bT, bU, aK, aL, bV, aM, bW, bX, aa, bY, ab int32
	var bZ, b0, aN, b1, aO, x, b2, aP, aQ, b3, b4, b5, b6, b7, b8, ac int32
	var b9, ca, cb, aR, aS, cc, ad, cd, aT, ae, ce, y, cf, z, cg, ch int32
	var ci, cj, ck, A, cl, cm, cn, co, af, aU, ag, ah, cp, cq, cr, cs int32
	var ct, cu, cv, B, cw, cx, C, D, j, cy, aV, cz, cA, E, cB, aW int32
	var cC, F, G, cD, cE, aX, cF, H, cG, cH, cI, aY, cJ, ai, aj, ak int32
	var al, cK, cL, cM, cN, cO, cP, I, cQ, cR, cS, aZ, cT, am, cU, a0 int32
	var an, ao, cV, a1, cW, cX, cY, cZ, c0, ap, c1, c2, c3, J, g, a2 int32
	var c4, c5, c6, c7, c8, c9, da, K, db, dc, aq, c, dd, a3, ar, de int32
	var a4, df, dg, L, dh, di, dj, N, dk, dl, a5, dm, as, dn, O, at int32
	var do, dp, dq, a6, dr, au, av, aw, ds, dt, du, dv, dw, dx, ax, dy int32
	var dz, dA, a7, dB, P, dC, dD, dE, dF, dG, dH, ay, dI, dJ, dK, Q int32
	var az, aA, dL, dM, dN, dO, dP, dQ, dR, aB, dS, a8, dT, dU, aC, dV int32
	var a9, dW, dX, ba, bb, dY, dZ, d0, d1, d2, d3, aD, d4, d5, d6, d7 int32
	var d8, aE, d9, l, n, o, p, ea, eb, ec, ed, ee, ef, q, eg, eh int32
	var ei int32
	r = 0
	bc = m.G1
	if bc == 2 {
		goto l
	}
	s = l0
	R = l1
	S = r
	aF = r
	T = r
m:
	bm = m.G1
	if bm == 2 {
		goto n
	}
	h = r
o:
	bt = m.G1
	if bt == 0 {
		goto p
	}
	u = R
	v = aF
q:
	bv = m.G1
	aG = 0
	if base.B2i32(bv == aG)|base.B2i32(h == aG) != 0 {
		goto r
	}
	d = u
s:
	by = m.G1
	if by == 0 {
		goto t
	}
	w = S
	f = T
u:
	bA = m.G1
	if bA == 0 {
		goto v
	}
	U = w
w:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
	ad = d
y:
	cd = m.G1
	if cd == 0 {
		aE = ad
		goto e
	}
	aT = ad
	ae = U
z:
	ce = m.G1
	if ce != 0 {
		goto A
	}
	y = 0
B:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	am = ae
D:
	cU = m.G1
	if am != 0 {
		goto E
	}
	a0 = 1
F:
	if a0 == 0 {
		aE = y
		goto e
	}
	an = y
	ao = am
G:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	P = an
I:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	d8 = m.G1
	if d8 == 0 {
		goto L
	}
	aE = P
e:
	d9 = m.G1
	if d9 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = bh
	R = bl
	S = bi
	aF = bj
	T = bk
	goto m
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = p
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = o
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 20
	m.StepsLeft = b
	return 0
n:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	h = bs
	goto o
p:
	bu = m.G0
	t = bu - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = R
	u = t + 12
	v = t
	goto q
r:
	m.StepsLeft = b - 1
	bw = Fn7957(m, u)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		l = u
		n = S
		o = T
		p = 0
		goto a
	}
	d = bw
	goto s
t:
	bz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = base.B2i32(d == 0)
	f = bz
	goto u
v:
	if w != 0 {
		aT = d
		ae = w
		goto z
	}
	aH = base.B2i32(base.B2i32(d&14 == 2)&base.B2i32(174 < uint32(d)) == 0)
	if base.B2i32(d&14 == 2)&base.B2i32(174 < uint32(d)) == 0 {
		an = d
		ao = aH
		goto G
	}
	U = aH
	goto w
x:
	V = 0
	bC = m.G1
	if bC == 2 {
		goto N
	}
	e = s
	X = d
	aI = V
O:
	bK = m.G1
	if bK == 2 {
		goto P
	}
	Y = V
Q:
	bR = m.G1
	if bR == 0 {
		goto R
	}
	Z = V
	i = aI
S:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto T
	}
	if Z != 0 {
		x = i
		goto b
	}
	if e&3 != 0 {
		x = i
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = base.B2i32(bU&30 != 2)
U:
	if aK != 0 {
		goto V
	}
	aL = 1
W:
	if aL != 0 {
		goto X
	}
	ab = e
Y:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(Y == 1) != 0 {
		goto Z
	}
	aO = i
aa:
	x = aO
b:
	b2 = m.G1
	if b2 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = 1
	cc = m.G1
	if cc == aS {
		l = d
		n = U
		o = f
		p = aS
		goto a
	}
	ad = aR
	goto y
N:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 12
	bG = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	bI = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	e = bH
	X = bI
	aI = bJ
	goto O
g:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aQ
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = i
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	aR = 0
	goto f
P:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	Y = bQ
	goto Q
R:
	aJ = 0
	Z = base.B2i32(e == aJ)
	i = aJ
	goto S
T:
	aK = Z
	goto U
V:
	aL = bS
	goto W
X:
	bV = m.G1
	aM = 0
	if base.B2i32(bV == aM)|base.B2i32(Y == aM) != 0 {
		goto ac
	}
	aa = e
ad:
	bY = m.G1
	if bY|aa == 0 {
		x = i
		goto b
	}
	ab = aa
	goto Y
ac:
	m.StepsLeft = b - 1
	bW = Fn8478(m, e)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aP = e
		aQ = 0
		goto g
	}
	aa = bW
	goto ad
Z:
	m.StepsLeft = b - 1
	b0 = Fn8508(m, ab, X)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b1 = m.G1
	if b1 == aN {
		aP = ab
		aQ = aN
		goto g
	}
	aO = b0
	goto aa
ab:
	aR = x
	goto f
A:
	y = aT
	goto B
C:
	z = 0
	cg = m.G1
	if cg == 2 {
		goto ae
	}
	af = f
	aU = z
	ag = z
	ah = z
af:
	cp = m.G1
	if cp == 2 {
		goto ag
	}
	B = z
ah:
	cw = m.G1
	if cw == 0 {
		goto ai
	}
	D = af
	j = aU
aj:
	cy = m.G1
	aV = 0
	if base.B2i32(cy == aV)|base.B2i32(B == aV) != 0 {
		goto ak
	}
	E = ag
al:
	cB = m.G1
	if cB == 0 {
		goto am
	}
	F = D
	G = ah
an:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(B == 1) != 0 {
		goto ao
	}
	H = F
ap:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(B == 2) != 0 {
		goto aq
	}
	aY = H
ar:
	cJ = m.G1
	if cJ == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cT = m.G1
	if cT == 1 {
		l = y
		n = ae
		o = f
		p = 2
		goto a
	}
	am = aZ
	goto D
ae:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(A)))
	cm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(A)+8))
	co = *(*int32)(unsafe.Add(a, uint32(A)+12))
	af = cl
	aU = cm
	ag = co
	ah = cn
	goto af
c:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = al
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ai
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aj
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	aZ = 0
	goto h
ag:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	B = cv
	goto ah
ai:
	cx = m.G0
	C = cx - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = af
	D = C + 12
	j = C
	goto aj
ak:
	m.StepsLeft = b - 1
	cz = Fn7611(m, D)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		ai = D
		aj = ag
		ak = ah
		al = 0
		goto c
	}
	E = cz
	goto al
am:
	aW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	F = aW
	G = cC
	goto an
ao:
	m.StepsLeft = b - 1
	cE = Fn3570(m, F)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cF = m.G1
	if cF == aX {
		ai = F
		aj = E
		ak = G
		al = aX
		goto c
	}
	H = cE
	goto ap
aq:
	m.StepsLeft = b - 1
	cH = Fn7935(m, E, G, H, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		ai = H
		aj = E
		ak = G
		al = 2
		goto c
	}
	aY = cH
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.G0 = j + 16
	aZ = base.B2i32(aY == 2)
	goto h
E:
	a0 = cU
	goto F
H:
	a1 = 0
	cW = m.G1
	if cW == 2 {
		goto at
	}
	J = 17977840
	g = 50
	a2 = a1
au:
	c4 = m.G1
	if c4 == 2 {
		goto av
	}
	K = a1
aw:
	db = m.G1
	if db == 0 {
		goto ax
	}
	c = a2
ay:
	dd = m.G1
	if dd == 0 {
		goto az
	}
	ar = J
aA:
	de = m.G1
	a4 = 0
	if base.B2i32(de == a4)|base.B2i32(K == a4) != 0 {
		goto aB
	}
aC:
	dg = m.G1
	if dg == 0 {
		goto aD
	}
	L = ar
i:
	dh = m.G1
	if dh == 0 {
		goto aE
	}
	N = L
aF:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(K == 1) != 0 {
		goto aG
	}
	as = N
aH:
	dn = m.G1
	if dn == 0 {
		goto aI
	}
	O = as
	at = g
aJ:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(K == 2) != 0 {
		goto aK
	}
	a6 = O
aL:
	dr = m.G1
	if dr == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dB = m.G1
	if dB == 1 {
		l = an
		n = ao
		o = f
		p = 3
		goto a
	}
	P = a7
	goto I
at:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	J = c1
	g = c3
	a2 = c2
	goto au
d:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = aw
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = au
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = c
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 12
	a7 = 0
	goto j
av:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	K = da
	goto aw
ax:
	dc = m.G0
	aq = dc - 32
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 1610612736
	c = aq
	goto ay
az:
	if J != 0 {
		L = J
		goto i
	}
	a3 = 17013876
	if g == 0 {
		L = a3
		goto i
	}
	ar = a3
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		au = ar
		av = g
		aw = 0
		goto d
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	di = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = di
	dj = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(dj)
	N = c + 4
	goto aF
aG:
	m.StepsLeft = b - 1
	dl = Fn7529(m, N)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	dm = m.G1
	if dm == a5 {
		au = N
		av = g
		aw = a5
		goto d
	}
	as = dl
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	O = c + 4
	at = c + 30
	goto aJ
aK:
	m.StepsLeft = b - 1
	dp = Fn7513(m, 18726576, O, at)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		au = O
		av = at
		aw = 2
		goto d
	}
	a6 = dp
	goto aL
aM:
	m.G0 = c + 32
	a7 = a6
	goto j
J:
	dD = m.G1
	if dD == 2 {
		goto aN
	}
	Q = P
	az = s
	aA = f
aO:
	dL = m.G1
	if dL == 2 {
		goto aP
	}
	aB = 0
aQ:
	dS = m.G1
	a8 = 0
	if base.B2i32(dS == a8)|base.B2i32(aB == a8) != 0 {
		goto aR
	}
	aC = Q
aS:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aB == 1) != 0 {
		goto aT
	}
aU:
	dX = m.G1
	if dX == 0 {
		goto aV
	}
aW:
	d7 = m.G1
	if d7 == 1 {
		l = P
		n = ao
		o = f
		p = 4
		goto a
	}
	goto K
aN:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 12
	dH = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(ay)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	Q = dI
	az = dJ
	aA = dK
	goto aO
k:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bb
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ba
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aA
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 12
	goto aW
aP:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aB = dR
	goto aQ
aR:
	m.StepsLeft = b - 1
	dT = Fn4032(m, Q, az, aA)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		ba = Q
		bb = 0
		goto k
	}
	aC = dT
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4122(m, aC)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dW = m.G1
	if dW == a9 {
		ba = aC
		bb = a9
		goto k
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.G0 = v + 16
	m.StepsLeft = b
	return aE
}
func Fn6155(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aS, aT, aU, aV, aW, i, aX, aY, aZ, a0, a1, q, O, P, au int32
	var Q, a2, a3, a4, a5, a6, a7, a8, g, a9, ba, r, s, t, bb, av int32
	var bc, bd, d, be, bf, u, e, bg, aw, R, bh, bi, ax, bj, S, bk int32
	var ay, T, bl, v, bm, w, bn, bo, bp, bq, br, x, bs, bt, bu, bv int32
	var U, az, V, W, bw, bx, by, bz, bA, bB, bC, y, bD, bE, z, A int32
	var h, bF, aA, bG, bH, B, bI, aB, bJ, C, D, bK, bL, aC, bM, E int32
	var bN, bO, bP, aD, bQ, aE, X, Y, Z, aa, bR, bS, bT, bU, bV, bW int32
	var F, bX, bY, bZ, aF, b0, ab, b1, aG, ac, ad, b2, aH, b3, b4, b5 int32
	var b6, b7, ae, b8, b9, ca, G, f, aI, cb, cc, cd, ce, cf, cg, ch int32
	var H, ci, cj, af, c, ck, aJ, ag, cl, aK, cm, cn, I, co, cp, cq int32
	var J, cr, cs, aL, ct, ah, cu, K, ai, cv, cw, cx, aM, cy, aj, ak int32
	var al, cz, cA, cB, cC, cD, cE, am, cF, cG, cH, aN, cI, L, cJ, cK int32
	var cL, cM, cN, cO, an, cP, cQ, cR, N, ao, ap, cS, cT, cU, cV, cW int32
	var cX, cY, aq, cZ, aO, c0, c1, ar, c2, aP, c3, c4, aQ, aR, c5, c6 int32
	var c7, c8, c9, da, as, db, dc, dd, de, df, at, dg, j, k, l, n int32
	var dh, di, dj, dk, dl, dm, o, dn, do, dp int32
	p = 0
	aS = m.G1
	if aS == 2 {
		goto i
	}
	q = l0
	O = l1
	P = p
	au = p
	Q = p
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	g = p
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	s = O
	t = au
n:
	bb = m.G1
	av = 0
	if base.B2i32(bb == av)|base.B2i32(g == av) != 0 {
		goto o
	}
	d = s
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	u = P
	e = Q
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	R = u
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	S = d
v:
	bk = m.G1
	if bk == 0 {
		at = S
		goto d
	}
	ay = S
	T = R
w:
	bl = m.G1
	if bl != 0 {
		goto x
	}
	v = 0
y:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	ab = T
A:
	b1 = m.G1
	if ab != 0 {
		goto B
	}
	aG = 1
C:
	if aG == 0 {
		at = v
		goto d
	}
	ac = v
	ad = ab
D:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	L = ac
F:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	df = m.G1
	if df == 0 {
		goto I
	}
	at = L
d:
	dg = m.G1
	if dg == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 20
	aW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q = aX
	O = a1
	P = aY
	au = aZ
	Q = a0
	goto j
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = n
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 20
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
	g = a8
	goto l
m:
	ba = m.G0
	r = ba - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	s = r + 12
	t = r
	goto n
o:
	m.StepsLeft = b - 1
	bc = Fn7957(m, s)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		j = s
		k = P
		l = Q
		n = 0
		goto a
	}
	d = bc
	goto p
q:
	bf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = base.B2i32(d == 0)
	e = bf
	goto r
s:
	if u != 0 {
		ay = d
		T = u
		goto w
	}
	aw = base.B2i32(base.B2i32(d&14 == 12)&base.B2i32(174 < uint32(d)) == 0)
	if base.B2i32(d&14 == 12)&base.B2i32(174 < uint32(d)) == 0 {
		ac = d
		ad = aw
		goto D
	}
	R = aw
	goto t
u:
	m.StepsLeft = b - 1
	bi = Fn8571(m, q, d)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bj = m.G1
	if bj == ax {
		j = d
		k = R
		l = e
		n = ax
		goto a
	}
	S = bi
	goto v
x:
	v = ay
	goto y
z:
	w = 0
	bn = m.G1
	if bn == 2 {
		goto K
	}
	U = e
	az = w
	V = w
	W = w
L:
	bw = m.G1
	if bw == 2 {
		goto M
	}
	y = w
N:
	bD = m.G1
	if bD == 0 {
		goto O
	}
	A = U
	h = az
P:
	bF = m.G1
	aA = 0
	if base.B2i32(bF == aA)|base.B2i32(y == aA) != 0 {
		goto Q
	}
	B = V
R:
	bI = m.G1
	if bI == 0 {
		goto S
	}
	C = A
	D = W
T:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(y == 1) != 0 {
		goto U
	}
	E = C
V:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(y == 2) != 0 {
		goto W
	}
	aD = E
X:
	bQ = m.G1
	if bQ == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b0 = m.G1
	if b0 == 1 {
		j = v
		k = T
		l = e
		n = 2
		goto a
	}
	ab = aF
	goto A
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(x)))
	bt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	U = bs
	az = bt
	V = bv
	W = bu
	goto L
b:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aa
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(F))) = X
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = Y
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
	aF = 0
	goto e
M:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	y = bC
	goto N
O:
	bE = m.G0
	z = bE - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = U
	A = z + 12
	h = z
	goto P
Q:
	m.StepsLeft = b - 1
	bG = Fn7611(m, A)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		X = A
		Y = V
		Z = W
		aa = 0
		goto b
	}
	B = bG
	goto R
S:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	C = aB
	D = bJ
	goto T
U:
	m.StepsLeft = b - 1
	bL = Fn3570(m, C)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bM = m.G1
	if bM == aC {
		X = C
		Y = B
		Z = D
		aa = aC
		goto b
	}
	E = bL
	goto V
W:
	m.StepsLeft = b - 1
	bO = Fn7935(m, B, D, E, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		X = E
		Y = B
		Z = D
		aa = 2
		goto b
	}
	aD = bO
	goto X
Y:
	aE = 12
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + aE
	m.G0 = h + 16
	aF = base.B2i32(aD == aE)
	goto e
B:
	aG = b1
	goto C
E:
	aH = 0
	b3 = m.G1
	if b3 == 2 {
		goto Z
	}
	G = 17977936
	f = 46
	aI = aH
aa:
	cb = m.G1
	if cb == 2 {
		goto ab
	}
	H = aH
ac:
	ci = m.G1
	if ci == 0 {
		goto ad
	}
	c = aI
ae:
	ck = m.G1
	if ck == 0 {
		goto af
	}
	ag = G
ag:
	cl = m.G1
	aK = 0
	if base.B2i32(cl == aK)|base.B2i32(H == aK) != 0 {
		goto ah
	}
ai:
	cn = m.G1
	if cn == 0 {
		goto aj
	}
	I = ag
f:
	co = m.G1
	if co == 0 {
		goto ak
	}
	J = I
al:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(H == 1) != 0 {
		goto am
	}
	ah = J
an:
	cu = m.G1
	if cu == 0 {
		goto ao
	}
	K = ah
	ai = f
ap:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(H == 2) != 0 {
		goto aq
	}
	aM = K
ar:
	cy = m.G1
	if cy == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cI = m.G1
	if cI == 1 {
		j = ac
		k = ad
		l = e
		n = 3
		goto a
	}
	L = aN
	goto F
Z:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 12
	b7 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	G = b8
	f = ca
	aI = b9
	goto aa
c:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = al
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = c
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 12
	aN = 0
	goto g
ab:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	H = ch
	goto ac
ad:
	cj = m.G0
	af = cj - 32
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 1610612736
	c = af
	goto ae
af:
	if G != 0 {
		I = G
		goto f
	}
	aJ = 17013876
	if f == 0 {
		I = aJ
		goto f
	}
	ag = aJ
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aj = ag
		ak = f
		al = 0
		goto c
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	cp = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp
	cq = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(cq)
	J = c + 4
	goto al
am:
	m.StepsLeft = b - 1
	cs = Fn7529(m, J)
	a = m.M
	b = m.StepsLeft
	aL = 1
	ct = m.G1
	if ct == aL {
		aj = J
		ak = f
		al = aL
		goto c
	}
	ah = cs
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	K = c + 4
	ai = c + 30
	goto ap
aq:
	m.StepsLeft = b - 1
	cw = Fn7513(m, 18726576, K, ai)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		aj = K
		ak = ai
		al = 2
		goto c
	}
	aM = cw
	goto ar
as:
	m.G0 = c + 32
	aN = aM
	goto g
G:
	cK = m.G1
	if cK == 2 {
		goto at
	}
	N = L
	ao = q
	ap = e
au:
	cS = m.G1
	if cS == 2 {
		goto av
	}
	aq = 0
aw:
	cZ = m.G1
	aO = 0
	if base.B2i32(cZ == aO)|base.B2i32(aq == aO) != 0 {
		goto ax
	}
	ar = N
ay:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(aq == 1) != 0 {
		goto az
	}
aA:
	c4 = m.G1
	if c4 == 0 {
		goto aB
	}
aC:
	de = m.G1
	if de == 1 {
		j = L
		k = ad
		l = e
		n = 4
		goto a
	}
	goto H
at:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	cQ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(an)+8))
	N = cP
	ao = cQ
	ap = cR
	goto au
h:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aR
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aQ
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ap
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	goto aC
av:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aq = cY
	goto aw
ax:
	m.StepsLeft = b - 1
	c0 = Fn4032(m, N, ao, ap)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		aQ = N
		aR = 0
		goto h
	}
	ar = c0
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4122(m, ar)
	a = m.M
	b = m.StepsLeft
	aP = 1
	c3 = m.G1
	if c3 == aP {
		aQ = ar
		aR = aP
		goto h
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.G0 = t + 16
	m.StepsLeft = b
	return at
}
func Fn6166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, Z, aa, ab, ac, ad, p, ae, af, ag, G, c, d, ah, ai, aj int32
	var ak, al, am, an, k, ao, ap, H, e, q, aq, I, ar, as, J, K int32
	var at, L, au, av, r, aw, h, ax, N, O, s, P, ay, t, f, az int32
	var aA, Q, i, l, aB, R, u, aC, S, v, n, w, aD, T, aE, aF int32
	var g, U, aG, aH, V, j, o, aI, W, x, aJ, X, Y, y, z, aK int32
	var aL, aM, A, B, C, D, aN, aO, aP, aQ, aR, aS, E, aT, aU, aV int32
	F = 0
	Z = m.G1
	if Z == 2 {
		goto h
	}
	G = l0
	c = l1
	d = l2
i:
	ah = m.G1
	if ah == 2 {
		goto j
	}
	k = F
k:
	ao = m.G1
	if ao == 0 {
		goto l
	}
	e = G
	q = F
m:
	aq = m.G1
	if aq == 0 {
		goto n
	}
	I = q
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
q:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(k == L) != 0 {
		goto r
	}
	r = c
s:
	aw = m.G1
	if aw == 0 {
		s = r
		P = d
		goto t
	}
	h = r
c:
	ax = m.G1
	if ax == 0 {
		goto u
	}
	O = d
v:
	s = h
	P = O
t:
	ay = m.G1
	if ay == 0 {
		goto w
	}
	t = s
	f = P
e:
	az = m.G1
	if az == 0 {
		goto x
	}
	n = t
	w = f
y:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
A:
	aF = m.G1
	if aF == 0 {
		goto B
	}
	g = n
	U = w
C:
	aG = m.G1
	if aG == 0 {
		goto D
	}
	y = e
	z = U
E:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
G:
	aM = m.G1
	if aM == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	af = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(p)+8))
	G = ae
	c = af
	d = ag
	goto i
d:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = D
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(E))) = A
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 12
	m.StepsLeft = b
	return 0
j:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	k = an
	goto k
l:
	ap = m.G0
	H = ap - 32
	m.G0 = H
	e = H
	q = base.B2i32(6 < uint32(d))
	goto m
n:
	if q != 0 {
		t = c
		f = d
		goto e
	}
	if int32(1)<<(uint(d)%32)&69 == 0 {
		t = c
		f = d
		goto e
	}
	I = base.B2i32(c == 0)
	goto o
p:
	if I != 0 {
		h = c
		goto c
	}
	if c&3 != 0 {
		h = c
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	J = as & 31
	if int32(1)<<(uint(J)%32)&1098768 != 0 {
		goto I
	}
	K = 0
J:
	if K != 0 {
		h = c
		goto c
	}
	goto q
I:
	K = base.B2i32(uint32(J) <= 20)
	goto J
r:
	m.StepsLeft = b - 1
	au = Fn6064(m, c, d)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		A = e
		B = c
		C = d
		D = 0
		goto d
	}
	r = au
	goto s
u:
	N = base.B2i32(d == 0)
	if d == 0 {
		g = h
		U = N
		goto C
	}
	O = N
	goto v
w:
	m.G0 = e + 32
	m.StepsLeft = b
	return s
x:
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if f == 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	i = f + 4
a:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		goto K
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aB&8220 != 0 {
		goto L
	}
	S = l
M:
	v = S
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	n = aA
	w = v
	goto y
f:
	switch f {
	case 0:
		i = 18725124
		goto a
	default:
	case 2:
		goto O
	case 6:
		goto P
	}
	if f&1 != 0 {
		goto Q
	}
	Q = 18726620
R:
	i = Q
	goto a
P:
	i = 18725120
	goto a
O:
	i = 18725116
	goto a
Q:
	Q = 18725052
	goto R
K:
	v = 0
	goto N
L:
	R = l
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(R+20)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aC&8220 != 0 {
		R = u
		goto S
	}
	S = u
	goto M
z:
	m.StepsLeft = b - 1
	Fn3993(m, n, 16997045, e)
	a = m.M
	b = m.StepsLeft
	T = 1
	aE = m.G1
	if aE == T {
		A = e
		B = n
		C = w
		D = T
		goto d
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	if g == 0 {
		goto g
	}
	if g&3 != 0 {
		goto g
	}
	j = g + 4
b:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if o == 0 {
		goto T
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if aI&8220 != 0 {
		goto U
	}
	X = o
V:
	Y = X
W:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Y
	y = e + 16
	z = aH
	goto E
g:
	switch g {
	case 0:
		j = 18725124
		goto b
	default:
	case 2:
		goto X
	case 6:
		goto Y
	}
	if g&1 != 0 {
		goto Z
	}
	V = 18726620
aa:
	j = V
	goto b
Y:
	j = 18725120
	goto b
X:
	j = 18725116
	goto b
Z:
	V = 18725052
	goto aa
T:
	Y = 0
	goto W
U:
	W = o
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(W+20)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if aJ&8220 != 0 {
		W = x
		goto ab
	}
	X = x
	goto V
F:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16995981, y)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		A = y
		B = g
		C = z
		D = 2
		goto d
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6200(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, aT, aU, aV, aW, aX, P, aY, aZ, a0, af, c, e, a1, a2, a3 int32
	var a4, a5, a6, a7, f, a8, j, a9, ag, ah, Q, ba, ai, A, bb, bc int32
	var bd, be, bf, B, bg, bh, bi, bj, d, aj, ak, C, bk, bl, bm, bn int32
	var bo, bp, bq, g, br, bs, al, bt, k, h, bu, am, bv, an, bw, bx int32
	var i, by, ao, bz, R, ap, S, D, bA, bB, aq, bC, E, bD, F, T int32
	var bE, bF, bG, l, n, bH, bI, bJ, G, bK, bL, bM, bN, ar, as, at int32
	var bO, bP, U, bQ, bR, bS, o, p, q, r, bT, bU, bV, bW, bX, bY int32
	var H, bZ, b0, b1, au, b2, av, b3, b4, I, b5, s, b6, aw, b7, b8 int32
	var b9, ca, cb, ax, cc, cd, J, ay, ce, V, cf, cg, ch, ci, cj, ck int32
	var cl, cm, az, cn, co, W, cp, aA, cq, cr, X, cs, ct, cu, cv, cw int32
	var cx, aB, cy, cz, cA, aC, aD, cB, t, cC, cD, cE, Y, cF, aE, aF int32
	var aG, aH, aI, Z, cG, aJ, cH, cI, cJ, cK, cL, aK, cM, cN, u, aL int32
	var cO, cP, cQ, cR, cS, cT, cU, aM, cV, cW, aa, cX, aN, cY, cZ, aO int32
	var c0, c1, c2, c3, c4, c5, c6, aP, c7, c8, c9, aQ, da, K, db, aR int32
	var dc, dd, aS, ab, L, ac, de, N, v, O, df, dg, dh, w, x, y int32
	var z, di, dj, dk, dl, dm, dn, ad, do, dp, dq int32
	ae = 0
	aT = m.G1
	if aT == 2 {
		goto j
	}
	af = l0
	c = l1
	e = ae
k:
	a1 = m.G1
	if a1 == 2 {
		goto l
	}
	f = ae
m:
	a8 = m.G1
	if a8 != 0 {
		goto n
	}
	j = base.B2i32(c == 0)
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	Q = j
q:
	ba = m.G1
	ai = 0
	if base.B2i32(ba == ai)|base.B2i32(f == ai) != 0 {
		goto r
	}
	av = Q
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	I = av
u:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	s = I
w:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	t = e
y:
	cC = m.G1
	if cC == 0 {
		goto z
	}
	Z = s
A:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	K = Z
C:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	aS = c
E:
	ab = K
	L = aS
	ac = t
d:
	de = m.G1
	if de == 0 {
		goto F
	}
	N = ab
	v = L
	O = ac
c:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	dh = m.G1
	if dh == 0 {
		goto I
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
	P = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	af = aY
	c = a0
	e = aZ
	goto k
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = z
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = w
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = y
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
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
	j = af
	goto o
p:
	if j != 0 {
		N = j
		v = c
		O = e
		goto c
	}
	if c&3 != 0 {
		N = j
		v = c
		O = e
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = base.B2i32(ag&31 != 5)
	if ag&31 != 5 {
		N = ah
		v = c
		O = e
		goto c
	}
	Q = ah
	goto q
r:
	A = 0
	bb = m.G1
	if bb == 2 {
		goto J
	}
	d = c
	aj = A
	ak = A
	C = A
K:
	bk = m.G1
	if bk == 2 {
		goto L
	}
	g = A
M:
	br = m.G1
	if br == 0 {
		goto N
	}
	k = aj
	h = ak
O:
	bu = m.G1
	if k != 0 {
		goto P
	}
	am = 1
Q:
	if am != 0 {
		goto R
	}
	S = k
	D = C
S:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 1) != 0 {
		goto T
	}
	E = S
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	F = E
	T = D
e:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	l = F
	n = T
X:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto Y
	}
	G = d
Z:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
ab:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 3) != 0 {
		goto ac
	}
ad:
	bN = m.G1
	if bN == 0 {
		goto ae
	}
	ar = G
	as = l
	at = n
af:
	bO = m.G1
	if bO == 0 {
		goto ag
	}
	U = ar
ah:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 4) != 0 {
		goto ai
	}
aj:
	bS = m.G1
	if bS == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b2 = m.G1
	if b2 == 1 {
		w = Q
		x = c
		y = e
		z = 0
		goto a
	}
	av = au
	goto s
J:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = bg
	aj = bj
	ak = bh
	C = bi
	goto K
b:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = r
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = q
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	au = 0
	goto f
L:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	g = bq
	goto M
N:
	bs = m.G0
	al = bs - 16
	m.G0 = al
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	k = base.B2i32(uint32(bt&532676608) < 12582912)
	h = al
	goto O
P:
	am = bu
	goto Q
R:
	bv = m.G1
	an = 0
	if base.B2i32(bv == an)|base.B2i32(g == an) != 0 {
		goto al
	}
	i = k
am:
	by = m.G1
	if by == 0 {
		goto an
	}
	ap = C
ao:
	S = i
	D = ap
	goto S
al:
	m.StepsLeft = b - 1
	bw = Fn4285(m, d)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		o = d
		p = k
		q = C
		r = 0
		goto b
	}
	i = bw
	goto am
an:
	ao = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bz = base.B2i32(ao != 1)
	if ao != 1 {
		F = i
		T = bz
		goto e
	}
	m.StepsLeft = b - 1
	R = Fn3565(m, i)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		F = i
		T = R
		goto e
	}
	ap = R
	goto ao
T:
	m.StepsLeft = b - 1
	bB = Fn7615(m, d)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bC = m.G1
	if bC == aq {
		o = d
		p = S
		q = D
		r = aq
		goto b
	}
	E = bB
	goto U
V:
	if E == 0 {
		ar = d
		as = E
		at = D
		goto af
	}
	m.G0 = h + 16
	au = d
	goto f
W:
	bF = *(*int32)(unsafe.Add(a, _consts[58]))
	bG = *(*int32)(unsafe.Add(a, uint32(F+4)))
	l = bG
	n = bF
	goto X
Y:
	m.StepsLeft = b - 1
	bI = Fn7660(m, d)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		o = d
		p = l
		q = n
		r = 2
		goto b
	}
	G = bI
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, n, 16997357, h)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		o = G
		p = l
		q = n
		r = 3
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	U = bP
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16868077, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		o = U
		p = as
		q = at
		r = 4
		goto b
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	I = base.B2i32(b4 <= 0)
	goto u
v:
	if I != 0 {
		ab = I
		L = c
		ac = e
		goto d
	}
	s = c + 16
	goto w
x:
	aw = 0
	b7 = m.G1
	if b7 == 2 {
		goto ap
	}
	J = c
	ay = aw
aq:
	ce = m.G1
	if ce != 0 {
		goto ar
	}
	V = 0
as:
	cf = m.G1
	cg = m.G1
	if cg == 2 {
		goto at
	}
	az = aw
au:
	if base.B2i32(cf == 0)|base.B2i32(az == 0) != 0 {
		goto av
	}
	W = J
aw:
	cp = m.G1
	if cp == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = 1
	cB = m.G1
	if cB == aD {
		w = s
		x = c
		y = e
		z = aD
		goto a
	}
	t = aC
	goto y
ay:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = J
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = V
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	aC = 0
	goto g
ap:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 8
	cb = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(ax)))
	cd = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	J = cc
	ay = cd
	goto aq
ar:
	V = ay
	goto as
at:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	az = cm
	goto au
av:
	m.StepsLeft = b - 1
	cn = Fn3568(m, J)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto ay
	}
	W = cn
	goto aw
ax:
	if W < 0 {
		X = V
		goto h
	}
	aA = W & 16777215
	cq = *(*int32)(unsafe.Add(a, _consts[13]))
	if cq <= aA {
		X = 0
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aA<<4)+uint32(_consts[14])))
	X = cr
h:
	aC = X
	goto g
z:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cD&32 != 0 {
		goto az
	}
	Y = s
aA:
	cF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aE = cF + Y
	aF = base.B2i32(uint32(aE) <= uint32(Y))
	if aF == 0 {
		goto aB
	}
	aI = aF
aC:
	Z = aI
	goto A
az:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	Y = cE
	goto aA
aB:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aE-1))))
	aH = base.B2i32(aG == 47)
	if aG == 47 {
		ab = aH
		L = c
		ac = t
		goto d
	}
	aI = aH
	goto aC
B:
	aJ = 0
	cH = m.G1
	if cH == 2 {
		goto aD
	}
	u = c
	aL = aJ
aE:
	cO = m.G1
	if cO == 2 {
		goto aF
	}
	aM = aJ
aG:
	cV = m.G1
	if cV == 0 {
		goto aH
	}
	aa = aL
aI:
	cX = m.G1
	aN = 0
	if base.B2i32(cX == aN)|base.B2i32(aM == aN) != 0 {
		goto aJ
	}
	aO = u
aK:
	c0 = m.G1
	if c0 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	da = m.G1
	if da == 1 {
		w = Z
		x = c
		y = t
		z = 2
		goto a
	}
	K = aQ
	goto C
aD:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aK)))
	cN = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	u = cM
	aL = cN
	goto aE
aM:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = u
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aa
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	aQ = 0
	goto i
aF:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aM = cU
	goto aG
aH:
	m.StepsLeft = b - 1
	cW = Fn6057(m, u)
	a = m.M
	b = m.StepsLeft
	aa = cW
	goto aI
aJ:
	m.StepsLeft = b - 1
	cY = Fn7557(m, aa, u)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aM
	}
	aO = cY
	goto aK
aL:
	aQ = aO
	goto i
D:
	aR = 1
	m.StepsLeft = b - 1
	dc = Fn7565(m, K, 16952996, aR)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == aR {
		w = K
		x = c
		y = t
		z = 3
		goto a
	}
	aS = dc
	goto E
F:
	m.StepsLeft = b
	return L
G:
	m.StepsLeft = b - 1
	Fn3996(m, v, 5)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		w = N
		x = v
		y = O
		z = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6204(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, am, an, ao, ap, aq, d, ar, as, at, au, av, aw, g, h, e int32
	var s, O, P, ax, ay, az, aA, aB, aC, aD, j, aE, aF, aG, Q, R int32
	var S, k, l, t, T, U, aH, V, n, aI, aJ, aK, aL, aM, u, aN int32
	var aO, aP, o, v, W, aQ, aR, aS, aT, aU, aV, aW, X, aX, aY, w int32
	var aZ, Y, Z, a0, a1, aa, a2, a3, a4, a5, a6, a7, a8, x, a9, ba int32
	var bb, ab, bc, y, bd, c, be, bf, bg, ac, bh, ad, bi, ae, z, A int32
	var bj, B, bk, bl, af, bm, bn, C, ag, bo, D, bp, bq, br, bs, bt int32
	var p, bu, bv, bw, bx, E, F, ah, ai, by, bz, bA, bB, bC, bD, bE int32
	var aj, bF, bG, q, bH, G, H, I, bI, ak, al, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, r, bS, bT, bU, bV, bW, bX, J, K, L, N, bY int32
	var bZ, b0, b1, b2, b3, f, b4, b5, b6 int32
	_ = bJ
	i = 0
	am = m.G1
	if am == 2 {
		goto e
	}
	g = l0
	h = l1
	e = l2
	s = i
	O = i
	P = i
f:
	ax = m.G1
	if ax == 2 {
		goto g
	}
	j = i
h:
	aE = m.G1
	aF = m.G1
	if aF != 0 {
		goto i
	}
	aG = m.G0
	Q = aG - 16
	m.G0 = Q
	R = g + 176
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	k = S
	l = Q
	t = R
	T = base.B2i32(S != 2)
j:
	if T != 0 {
		goto k
	}
	U = 1
l:
	if U != 0 {
		goto m
	}
	c = k
n:
	be = m.G1
	if be == 0 {
		goto o
	}
p:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	ad = h
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	z = ad
	A = e
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	C = z
	ag = A
v:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	bW = m.G1
	if bW == 0 {
		goto y
	}
a:
	bX = m.G1
	if bX == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ar
	h = aw
	e = as
	s = at
	O = au
	P = av
	goto f
b:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = N
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
	m.StepsLeft = b
	return
g:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	j = aD
	goto h
i:
	k = s
	l = O
	t = P
	T = s
	goto j
k:
	U = aE
	goto l
m:
	aH = m.G1
	V = 0
	if base.B2i32(aH == V)|base.B2i32(j == V) != 0 {
		goto B
	}
	y = k
C:
	bd = m.G1
	if bd == 0 {
		goto D
	}
E:
	c = y
	goto n
B:
	n = 0
	aI = m.G1
	if aI == 2 {
		goto F
	}
	o = n
	v = n
	W = n
G:
	aQ = m.G1
	if aQ == 2 {
		goto H
	}
	X = n
I:
	aX = m.G1
	if aX == 0 {
		goto J
	}
	w = W
K:
	aZ = m.G1
	Y = 0
	if base.B2i32(aZ == Y)|base.B2i32(X == Y) != 0 {
		goto L
	}
	aa = o
M:
	a2 = m.G1
	if a2 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = m.G1
	if bc == 1 {
		J = h
		K = e
		L = k
		N = 0
		goto b
	}
	y = ab
	goto C
F:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	aO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	o = aN
	v = aO
	W = aP
	goto G
O:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = Z
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	ab = 0
	goto c
H:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	X = aW
	goto I
J:
	aY = *(*int32)(unsafe.Add(a, _consts[11]))
	w = aY
	goto K
L:
	Z = 0
	m.StepsLeft = b - 1
	a0 = Fn7552(m, w, o, v, Z)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto O
	}
	aa = a0
	goto M
N:
	ab = aa
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(t))) = y
	goto E
o:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	goto p
q:
	m.StepsLeft = b - 1
	bg = Fn7440(m, c, h, e)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bh = m.G1
	if bh == ac {
		J = h
		K = e
		L = c
		N = ac
		goto b
	}
	ad = bg
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(c+12)))
	z = ae
	A = base.B2i32(ae <= 0)
	goto t
u:
	if A != 0 {
		goto a
	}
	B = c + 16
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bk&32 != 0 {
		goto P
	}
	af = B
Q:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(af+z-1))))
	if bm != 10 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g+180)))
	C = bn
	ag = B
	goto v
P:
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	af = bl
	goto Q
w:
	D = 0
	bp = m.G1
	if bp == 2 {
		goto R
	}
	E = C
	F = c
	ah = D
	ai = D
S:
	by = m.G1
	if by == 2 {
		goto T
	}
	aj = D
U:
	bF = m.G1
	if bF == 0 {
		goto V
	}
	G = F
	H = ah
	I = ai
W:
	bI = m.G1
	ak = 0
	if base.B2i32(bI == ak)|base.B2i32(aj == ak) != 0 {
		goto X
	}
Y:
	bL = m.G1
	if bL == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G1
	if bV == 1 {
		J = C
		K = ag
		L = c
		N = 2
		goto b
	}
	goto x
R:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	E = bu
	F = bv
	ah = bx
	ai = bw
	goto S
aa:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = H
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
	goto d
T:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aj = bE
	goto U
V:
	bG = m.G0
	q = bG - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = F
	bH = *(*int32)(unsafe.Add(a, _consts[52]))
	G = bH
	H = q + 12
	I = q
	goto W
X:
	al = 1
	m.StepsLeft = b - 1
	bJ = Fn8712(m, E, G, al, H)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == al {
		goto aa
	}
	goto Y
Z:
	m.G0 = I + 16
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(g+176))) = 2
	goto a
z:
	m.G0 = l + 16
	goto A
}
func Fn6208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, u, v, w, x, y, d, z, A, B, C, D, E, h, n, k int32
	var c, p, q, F, G, H, I, J, K, L, e, N, O, i, r, P int32
	var o, f, Q, s, R, S, T, t, U, V, W, X, Y, Z, aa, ab int32
	var j, ac, ad, ae, af, ag, ah, g, ai, aj, ak int32
	var al, am int64
	l = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	h = l0
	n = l1
	k = l2
	c = l3
	p = l
	q = l
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	e = l
e:
	N = m.G1
	if N == 0 {
		goto f
	}
	o = p
	f = q
g:
	Q = m.G1
	s = 0
	if base.B2i32(Q == s)|base.B2i32(e == s) != 0 {
		goto h
	}
i:
	S = m.G1
	if S == 0 {
		goto j
	}
k:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
m:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(e == 2) != 0 {
		goto n
	}
o:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(e == 3) != 0 {
		goto p
	}
q:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(e == 4) != 0 {
		goto r
	}
s:
	ab = m.G1
	if ab == 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 24
	y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = z
	n = A
	k = B
	c = C
	p = E
	q = D
	goto c
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = j
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 24
	m.StepsLeft = b
	return
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	e = L
	goto e
f:
	O = m.G0
	i = O - 32
	m.G0 = i
	if h < 162 {
		goto v
	}
	r = 16847448
w:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	P = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = P
	o = i + 16
	f = i
	goto g
v:
	r = 16846733
	goto w
h:
	m.StepsLeft = b - 1
	Fn6204(m, c, 16976857, o)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		j = 0
		goto a
	}
	goto i
j:
	al = *(*int64)(unsafe.Add(a, uint32(k)))
	am = *(*int64)(unsafe.Add(a, uint32(k+8)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(f))) = al
	goto k
l:
	m.StepsLeft = b - 1
	Fn6204(m, c, 16904770, f)
	a = m.M
	b = m.StepsLeft
	t = 1
	U = m.G1
	if U == t {
		j = t
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn6204(m, c, 16993965, 0)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		j = 2
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn6331(m, h, n, c)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		j = 3
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn6204(m, c, 16976825, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		j = 4
		goto a
	}
	goto s
t:
	m.G0 = f + 32
	goto u
}
func Fn6348(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aH, aI, aJ, aK, aL, j, aM, aN, aO, aP, aQ, aR, d, V, W int32
	var X, Y, Z, aS, aT, aU, aV, aW, aX, aY, v, aZ, a0, aa, ab, ac int32
	var ad, ae, af, w, l, g, x, y, a1, z, ag, o, a2, A, B, p int32
	var C, D, a3, ah, h, a4, a5, a6, a7, a8, e, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, b, n, E, q, F, ai, aj, ak, G, bi, bj, bk int32
	var bl, bm, bn, bo, H, bp, bq, al, br, bs, bt, am, an, bu, bv, r int32
	var s, I, J, bw, ao, bx, by, ap, bz, aq, bA, bB, ar, bC, bD, bE int32
	var t, K, L, N, bF, bG, as, bH, at, bI, au, av, aw, ax, ay, bJ int32
	var bK, bL, bM, bN, bO, f, bP, bQ, bR, bS, bT, O, P, az, bU, bV int32
	var bW, Q, R, S, T, U, bX, aA, bY, u, bZ, aB, aC, aD, aE, aF int32
	var aG, b0, b1, b2, b3, b4, b5, k, b6, b7, b8 int32
	i = 0
	aH = m.G1
	if aH == 2 {
		goto e
	}
	d = l0
	V = i
	W = i
	X = i
	Y = i
	Z = i
f:
	aS = m.G1
	if aS == 2 {
		goto g
	}
	v = i
h:
	aZ = m.G1
	if aZ == 0 {
		goto i
	}
	w = V
	l = W
	g = X
	x = Y
	y = Z
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	B = w
	p = l
	C = x
	D = y
l:
	a3 = m.G1
	ah = 0
	if base.B2i32(a3 == ah)|base.B2i32(v == ah) != 0 {
		goto m
	}
n:
	bT = m.G1
	if bT == 0 {
		goto o
	}
	Q = d
	R = B
	S = p
	T = C
	U = D
p:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	u = R
a:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 24
	aL = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+20))
	d = aM
	V = aR
	W = aN
	X = aO
	Y = aP
	Z = aQ
	goto f
b:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aG
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aC
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
	m.StepsLeft = c
	return 0
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	v = aY
	goto h
i:
	a0 = m.G0
	aa = 16
	ab = a0 - aa
	m.G0 = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d+128)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+aa)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	af = 0
	w = af
	l = ad
	g = ab
	x = ae
	y = base.B2i32(ad|ae == af)
	goto j
k:
	if y != 0 {
		u = w
		goto a
	}
	if l != 0 {
		goto t
	}
	z = 16828553
u:
	ag = *(*int32)(unsafe.Add(a, uint32(d+148)))
	if l != 0 {
		goto v
	}
	o = x
w:
	if o != 0 {
		goto x
	}
	A = -1
y:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	B = z
	p = o
	C = A
	D = ag
	goto l
t:
	z = 16826110
	goto u
v:
	o = l
	goto w
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	A = a2 >> 15
	goto y
m:
	h = 0
	a4 = m.G1
	if a4 == 2 {
		goto z
	}
	b = d
	n = h
	E = 16874616
	q = g
	F = h
	ai = h
	aj = h
	ak = h
	G = h
A:
	bi = m.G1
	if bi == 2 {
		goto B
	}
	H = h
C:
	bp = m.G1
	if bp == 0 {
		goto D
	}
	r = n
	s = ai
	I = aj
	J = ak
E:
	bw = m.G1
	ao = 0
	if base.B2i32(bw == ao)|base.B2i32(H == ao) != 0 {
		goto F
	}
	ap = r
G:
	bz = m.G1
	if bz == 0 {
		goto H
	}
	t = b
	K = ap
	L = F
	N = G
I:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(H == 1) != 0 {
		goto J
	}
	at = t
K:
	bI = m.G1
	if bI == 0 {
		goto L
	}
c:
	bS = m.G1
	if bS == 1 {
		aB = d
		aC = B
		aD = p
		aE = C
		aF = D
		aG = 0
		goto b
	}
	goto n
z:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 36
	a8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = a9
	n = bh
	E = ba
	q = bb
	F = bc
	ai = bd
	aj = be
	ak = bf
	G = bg
	goto A
d:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ay
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ax
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 36
	goto c
B:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	H = bo
	goto C
D:
	bq = m.G0
	al = bq - 16
	m.G0 = al
	if n != 0 {
		goto M
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bt = *(*int32)(unsafe.Add(a, uint32(b+36)))
	am = bs - bt
	an = b + 144
N:
	bu = *(*int32)(unsafe.Add(a, uint32(an)))
	bv = *(*int32)(unsafe.Add(a, uint32(b+180)))
	r = bv
	s = al
	I = am
	J = bu
	goto E
M:
	br = *(*int32)(unsafe.Add(a, uint32(n+12)))
	am = br
	an = n + 8
	goto N
F:
	m.StepsLeft = c - 1
	bx = Fn5032(m, r)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		au = b
		av = r
		aw = F
		ax = G
		ay = 0
		goto d
	}
	ap = bx
	goto G
H:
	aq = b + 240
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	bB = bA | 4096
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	ar = b + 260
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	bD = *(*int32)(unsafe.Add(a, uint32(b+152)))
	bE = *(*int32)(unsafe.Add(a, uint32(b+156)))
	t = bE
	K = ar
	L = bC
	N = bD
	goto I
J:
	m.StepsLeft = c - 1
	bG = Fn3992(m, L, N, J, I, t, E, q)
	a = m.M
	c = m.StepsLeft
	as = 1
	bH = m.G1
	if bH == as {
		au = t
		av = K
		aw = L
		ax = N
		ay = as
		goto d
	}
	at = bG
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(K))) = at
	m.G0 = s + 16
	goto c
o:
	O = 1
	P = p + 4
	if P == 0 {
		u = O
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+144)))
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	if az != bU {
		u = O
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d+260)))
	bW = *(*int32)(unsafe.Add(a, uint32(d+28)))
	Q = bW
	R = O
	S = P
	T = az
	U = bV
	goto p
q:
	m.StepsLeft = c - 1
	Fn6334(m, g, U, S, T, Q)
	a = m.M
	c = m.StepsLeft
	aA = 1
	bY = m.G1
	if bY == aA {
		aB = Q
		aC = R
		aD = S
		aE = T
		aF = U
		aG = aA
		goto b
	}
	goto r
s:
	m.G0 = g + 16
	m.StepsLeft = c
	return u
}
func Fn6487(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, L, N, O, P, Q, j, R, S, T, U, c, f, y, z, V int32
	var W, X, Y, Z, aa, ab, k, ac, ad, A, d, g, ae, af, B, C int32
	var D, h, l, ag, t, E, ah, F, ai, aj, ak, G, al, H, am, an int32
	var n, o, ao, ap, I, aq, p, ar, as, J, K, i, q, r, at, au int32
	var av, u, v, w, x, aw, ax, ay, az, aA, aB, s, aC, aD, aE int32
	e = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	c = l0
	f = e
	y = e
	z = e
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	k = e
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	d = y
	g = z
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	D = e
	h = f
	l = d
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
l:
	ah = m.G1
	F = 0
	if base.B2i32(ah == F)|base.B2i32(k == F) != 0 {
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
	n = c
	o = l
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	p = n
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	i = p
	q = h
	r = o
a:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	av = m.G1
	if av == 0 {
		goto x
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
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = R
	f = U
	y = S
	z = T
	goto d
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = x
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = v
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 16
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
	k = ab
	goto f
g:
	ad = m.G0
	A = ad - 16
	m.G0 = A
	d = base.B2i32(c == 0)
	g = A
	goto h
i:
	if d != 0 {
		i = c
		q = f
		r = d
		goto a
	}
	if c&3 != 0 {
		i = c
		q = f
		r = d
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 12 {
		i = c
		q = f
		r = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+16)))
	C = B & -2
	D = C
	h = B
	l = C
	goto j
k:
	t = D
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18074624 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if E != 0 {
		t = E
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, l, 18074624)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		u = c
		v = h
		w = l
		x = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	G = c + 20
	if h&1 != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	H = al
A:
	am = *(*int32)(unsafe.Add(a, uint32(H+16)))
	an = *(*int32)(unsafe.Add(a, uint32(am+8)))
	n = g + 12
	o = an
	goto r
z:
	H = G
	goto A
s:
	m.StepsLeft = b - 1
	ap = Fn6426(m, o, n)
	a = m.M
	b = m.StepsLeft
	I = 1
	aq = m.G1
	if aq == I {
		u = n
		v = h
		w = o
		x = I
		goto b
	}
	p = ap
	goto t
u:
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.G0 = g + 16
	if p != as {
		goto B
	}
	J = 0
C:
	K = 1
	m.StepsLeft = b
	return (J^p)<<(uint(K)%32) | K
B:
	J = -1
	goto C
v:
	m.StepsLeft = b - 1
	Fn4020(m, i, 16892237)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		u = i
		v = q
		w = r
		x = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6520(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, av, aw, ax, ay, az, k, aA, aB, aC, aD, d, C, ac, D, aE int32
	var aF, aG, aH, aI, aJ, aK, l, aL, aM, n, o, f, aN, ad, E, aO int32
	var aP, aQ, aR, aS, p, aT, aU, aV, aW, q, g, F, G, aX, aY, aZ int32
	var a0, a1, a2, a3, h, a4, ae, a5, a6, e, a7, a8, H, i, a9, ba int32
	var bb, r, bc, af, bd, be, j, bf, bg, bh, I, bi, ag, bj, bk, bl int32
	var bm, s, t, u, v, bn, bo, bp, bq, br, bs, w, bt, bu, bv, ah int32
	var bw, c, bx, ai, by, aj, bz, bA, x, bB, ak, bC, J, bD, K, al int32
	var bE, bF, y, L, bG, N, bH, bI, O, am, bJ, an, ao, P, bK, Q int32
	var ap, bL, bM, aq, R, bN, bO, bP, bQ, bR, bS, S, bT, bU, bV, z int32
	var T, U, bW, bX, bY, bZ, b0, b1, b2, V, b3, ar, b4, b5, W, b6 int32
	var as, b7, b8, at, au, b9, ca, cb, cc, cd, ce, X, cf, cg, ch, ci int32
	var cj, Y, Z, aa, ab, ck, cl, cm, cn, co, cp, A, cq, cr, cs int32
	B = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	d = l0
	C = l1
	ac = B
	D = B
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	l = B
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	o = C
	f = ac
k:
	aN = m.G1
	ad = 0
	if base.B2i32(aN == ad)|base.B2i32(l == ad) != 0 {
		goto l
	}
	c = D
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	y = d
	L = o
o:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	O = y
q:
	if O != 0 {
		goto r
	}
	am = 0
s:
	bJ = m.G1
	if bJ != 0 {
		goto t
	}
	an = am
u:
	ao = O
	P = an
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	Q = ao
	ap = P
x:
	bL = m.G1
	if bL == 0 {
		goto y
	}
	R = ap
z:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
B:
	cj = m.G1
	if cj == 0 {
		goto C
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
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = aA
	C = aD
	ac = aB
	D = aC
	goto g
b:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ab
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aa
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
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
	l = aK
	goto i
j:
	aM = m.G0
	n = aM - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	o = n + 12
	f = n
	goto k
l:
	E = 0
	aO = m.G1
	if aO == 2 {
		goto D
	}
	q = d
	g = o
	F = E
	G = E
E:
	aX = m.G1
	if aX == 2 {
		goto F
	}
	h = E
G:
	a4 = m.G1
	ae = 0
	if base.B2i32(a4 == ae)|base.B2i32(h == ae) != 0 {
		goto H
	}
	e = F
I:
	a7 = m.G1
	if a7 == 0 {
		goto J
	}
	H = g
	i = G
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
	}
	r = H
M:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 1) != 0 {
		goto N
	}
O:
	be = m.G1
	if be == 0 {
		goto P
	}
	j = r
Q:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 2) != 0 {
		goto R
	}
	I = i
S:
	bi = m.G1
	if I != 0 {
		goto T
	}
	ag = 1
U:
	if ag == 0 {
		goto c
	}
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 3) != 0 {
		goto V
	}
W:
	bl = m.G1
	if bl == 0 {
		goto X
	}
c:
	bm = m.G1
	if bm == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bw = m.G1
	if bw == 1 {
		Y = d
		Z = o
		aa = D
		ab = 0
		goto b
	}
	c = ah
	goto m
D:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = aT
	g = aW
	F = aU
	G = aV
	goto E
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = v
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	ah = 0
	goto d
F:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	h = a3
	goto G
H:
	m.StepsLeft = b - 1
	a5 = Fn7957(m, g)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		s = g
		t = F
		u = G
		v = 0
		goto a
	}
	e = a5
	goto I
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	H = a8
	i = base.B2i32(e == 0)
	goto K
L:
	if i != 0 {
		j = H
		goto Q
	}
	m.StepsLeft = b - 1
	ba = Fn7954(m, e)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bb = Fn4010(m, e)
	a = m.M
	b = m.StepsLeft
	r = bb
	goto M
N:
	m.StepsLeft = b - 1
	Fn6163(m, 16820104, q, r)
	a = m.M
	b = m.StepsLeft
	af = 1
	bd = m.G1
	if bd == af {
		s = r
		t = e
		u = i
		v = af
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	bg = Fn7967(m, j)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		s = j
		t = e
		u = i
		v = 2
		goto a
	}
	I = bg
	goto S
T:
	ag = bi
	goto U
V:
	m.StepsLeft = b - 1
	Fn6163(m, 16820104, q, j)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		s = j
		t = e
		u = I
		v = 3
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ah = e
	goto d
n:
	ai = 0
	if c == ai {
		ao = d
		P = ai
		goto v
	}
	by = base.B2i32(4294967152 <= uint32(c-4048))
	if 4294967152 <= uint32(c-4048) {
		Q = d
		ap = by
		goto x
	}
	aj = d + 20
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if bz&1 == 0 {
		goto Z
	}
	x = aj
aa:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bB == 3 {
		goto ab
	}
	K = x
ac:
	al = 8
	bE = *(*int32)(unsafe.Add(a, uint32(K+al)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bF
	y = f + al
	L = K
	goto o
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(aj)))
	x = bA
	goto aa
ab:
	ak = x
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	J = *(*int32)(unsafe.Add(a, uint32(bC+20)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bD == 3 {
		ak = J
		goto ad
	}
	K = J
	goto ac
p:
	N = 1
	m.StepsLeft = b - 1
	bH = Fn6528(m, y, c, N)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == N {
		Y = y
		Z = L
		aa = c
		ab = N
		goto b
	}
	O = bH
	goto q
r:
	am = 6
	goto s
t:
	an = L
	goto u
w:
	m.G0 = f + 16
	m.StepsLeft = b
	return P
y:
	if c&1 != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	bM = Fn7945(m, c)
	a = m.M
	b = m.StepsLeft
	aq = bM
af:
	R = aq
	goto z
ae:
	aq = c<<8 | 14
	goto af
A:
	bO = m.G1
	if bO == 2 {
		goto ag
	}
	z = 16881981
	T = Q
	U = R
ah:
	bW = m.G1
	if bW == 2 {
		goto ai
	}
	V = 0
aj:
	b3 = m.G1
	ar = 0
	if base.B2i32(b3 == ar)|base.B2i32(V == ar) != 0 {
		goto ak
	}
	W = z
al:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(V == 1) != 0 {
		goto am
	}
an:
	b8 = m.G1
	if b8 == 0 {
		goto ao
	}
ap:
	ci = m.G1
	if ci == 1 {
		Y = Q
		Z = R
		aa = c
		ab = 2
		goto b
	}
	goto B
ag:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(S)+8))
	z = bT
	T = bU
	U = bV
	goto ah
e:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = au
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(X))) = at
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = U
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	goto ap
ai:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	V = b2
	goto aj
ak:
	m.StepsLeft = b - 1
	b4 = Fn7538(m, z)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		at = z
		au = 0
		goto e
	}
	W = b4
	goto al
am:
	m.StepsLeft = b - 1
	Fn4121(m, W, T, U)
	a = m.M
	b = m.StepsLeft
	as = 1
	b7 = m.G1
	if b7 == as {
		at = W
		au = as
		goto e
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6768(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, L, N, O, P, Q, d, R, S, T, U, V, i, j, w, x int32
	var y, W, X, Y, Z, aa, ab, ac, e, ad, z, ae, A, B, af, ag int32
	var r, C, ah, k, c, s, t, ai, D, aj, ak, u, al, am, l, E int32
	var v, an, ao, F, ap, f, aq, ar, as, at, G, au, av, n, aw, ax int32
	var ay, o, az, H, I, aA, J, K, aB, p, q, aC, aD, aE, aF, aG int32
	var aH, g, aI, aJ, aK int32
	h = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	i = l0
	j = l1
	w = h
	x = h
	y = h
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	e = h
e:
	ad = m.G1
	if ad == 0 {
		goto f
	}
	k = j
	c = w
	s = x
	t = y
g:
	ai = m.G1
	D = 0
	if base.B2i32(ai == D)|base.B2i32(e == D) != 0 {
		goto h
	}
	u = k
i:
	al = m.G1
	am = m.G1
	if am != 0 {
		goto j
	}
	l = base.B2i32(u == 0)
k:
	if l != 0 {
		goto l
	}
	E = 1
m:
	if E != 0 {
		goto n
	}
	I = l
o:
	aA = m.G1
	if aA != 0 {
		goto p
	}
	J = 10
q:
	K = J
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 20
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = R
	j = V
	w = S
	x = T
	y = U
	goto c
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = q
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 20
	m.StepsLeft = b
	return 0
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	e = ac
	goto e
f:
	z = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if z != 0 {
		goto t
	}
	A = 0
u:
	B = j + 20
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if af&1 == 0 {
		goto v
	}
	r = B
w:
	C = r + 4
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	k = ah
	c = A
	s = r
	t = C
	goto g
t:
	ae = *(*int32)(unsafe.Add(a, uint32(z+12)))
	A = ae
	goto u
v:
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	r = ag
	goto w
h:
	m.StepsLeft = b - 1
	aj = Fn6761(m, c, k)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		p = k
		q = 0
		goto a
	}
	u = aj
	goto i
j:
	l = u
	goto k
l:
	E = al
	goto m
n:
	v = l
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	f = v
z:
	aq = m.G1
	if base.B2i32(aq == 0)&base.B2i32(f != 10) != 0 {
		K = f
		goto r
	}
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	G = f
B:
	au = m.G1
	if au == 0 {
		goto C
	}
	n = G
D:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	o = n
F:
	az = m.G1
	if o != 0 {
		goto G
	}
	H = 1
H:
	if H == 0 {
		v = o
		goto x
	}
	I = o
	goto o
y:
	m.StepsLeft = b - 1
	ao = Fn6635(m, c, s)
	a = m.M
	b = m.StepsLeft
	F = 1
	ap = m.G1
	if ap == F {
		p = v
		q = F
		goto a
	}
	f = ao
	goto z
A:
	m.StepsLeft = b - 1
	as = Fn6636(m, i, c, 0)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		p = f
		q = 2
		goto a
	}
	G = as
	goto B
C:
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	n = av
	goto D
E:
	m.StepsLeft = b - 1
	ax = Fn6761(m, c, n)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		p = n
		q = 3
		goto a
	}
	o = ax
	goto F
G:
	H = az
	goto H
p:
	J = I
	goto q
s:
	m.StepsLeft = b
	return K
}
func Fn6797(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bc, bd, be, bf, bg, l, bh, bi, bj, bk, n, h, N, O, bl int32
	var bm, bn, bo, bp, bq, br, i, bs, ai, bt, bu, c, bv, bw, aj, bx int32
	var f, ak, by, o, bz, bA, bB, bC, al, g, bD, p, bE, bF, bG, bH int32
	var bI, q, bJ, bK, bL, bM, r, P, am, an, bN, bO, bP, bQ, bR, bS int32
	var bT, ao, bU, bV, bW, Q, R, bX, ap, bY, bZ, aq, b0, b1, b2, b3 int32
	var b4, b5, b6, s, b7, b8, b9, ar, ca, t, cb, as, cc, cd, S, u int32
	var at, T, au, U, ce, av, cf, cg, v, aw, d, ch, ax, w, ay, az int32
	var V, j, ci, aA, aB, aC, W, x, aD, aE, aF, cj, y, X, aG, ck int32
	var aH, aI, cl, aJ, Y, aK, Z, aL, aM, aN, aO, aP, aQ, aa, z, A int32
	var B, aR, ab, cm, aS, cn, co, C, aT, e, cp, aU, D, aV, aW, ac int32
	var k, cq, aX, aY, aZ, ad, E, a0, a1, a2, cr, F, ae, a3, cs, a4 int32
	var a5, ct, a6, af, a7, ag, a8, a9, ba, bb, ah, cu, cv, G, H, I int32
	var J, cw, cx, cy, cz, cA, cB, K, cC, cD, cE int32
	L = 0
	bc = m.G1
	if bc == 2 {
		goto g
	}
	n = l0
	h = l1
	N = L
	O = L
h:
	bl = m.G1
	if bl == 2 {
		goto i
	}
	i = L
j:
	bs = m.G1
	ai = 0
	if base.B2i32(bs == ai)|base.B2i32(i == ai) != 0 {
		goto k
	}
	c = O
l:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(i == 1) != 0 {
		goto m
	}
	f = h
n:
	ak = 1
	by = m.G1
	if by != 0 {
		goto o
	}
	o = base.B2i32(f&ak == 0)
p:
	bz = m.G1
	if o|bz == 0 {
		g = f >> (uint(ak) % 32)
		goto q
	}
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 2) != 0 {
		goto r
	}
	al = o
s:
	g = al
q:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(i == 3) != 0 {
		goto t
	}
	t = N
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 16
	bg = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = bh
	h = bk
	N = bi
	O = bj
	goto h
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = J
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(K))) = G
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	m.StepsLeft = b
	return 0
i:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	i = br
	goto j
k:
	m.StepsLeft = b - 1
	bt = Fn6773(m)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		G = n
		H = h
		I = O
		J = 0
		goto a
	}
	c = bt
	goto l
m:
	m.StepsLeft = b - 1
	bw = Fn6098(m, h)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bx = m.G1
	if bx == aj {
		G = n
		H = h
		I = c
		J = aj
		goto a
	}
	f = bw
	goto n
o:
	o = n
	goto p
r:
	m.StepsLeft = b - 1
	bB = Fn5901(m, f)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		G = o
		H = f
		I = c
		J = 2
		goto a
	}
	al = bB
	goto s
t:
	p = 0
	bE = m.G1
	if bE == 2 {
		goto w
	}
	r = p
	P = g
	am = p
	an = p
x:
	bN = m.G1
	if bN == 2 {
		goto y
	}
	ao = p
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	Q = am
	R = an
B:
	bX = m.G1
	ap = 0
	if base.B2i32(bX == ap)|base.B2i32(ao == ap) != 0 {
		goto C
	}
	aq = r
D:
	b0 = m.G1
	if b0 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ca = m.G1
	if ca == 1 {
		G = g
		H = f
		I = c
		J = 3
		goto a
	}
	t = ar
	goto u
w:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	bK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = bJ
	P = bK
	am = bM
	an = bL
	goto x
F:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Q
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	ar = 0
	goto c
y:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ao = bT
	goto z
A:
	bV = *(*int32)(unsafe.Add(a, _consts[51]))
	bW = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = bW
	R = bV
	goto B
C:
	m.StepsLeft = b - 1
	bY = Fn7527(m, Q, r, P, R)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto F
	}
	aq = bY
	goto D
E:
	ar = aq
	goto c
v:
	as = t + 16
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if cc&32 != 0 {
		goto G
	}
	S = as
H:
	if 4 <= uint32(g) {
		goto I
	}
	z = g
	A = S
J:
	if z == 0 {
		goto b
	}
	B = c + 4
	aR = 0
	ab = c + 2504
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	aS = cm - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS
	if aR < aS {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 624
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aR
	aT = co
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = B + C
	cp = *(*int32)(unsafe.Add(a, uint32(e+1588)))
	aU = e + 4
	D = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cp ^ (0-D&aV)&-1727483681 ^ int32(uint32(D&2147483646|aT&-2147483648)>>(uint(aV)%32))
	if C == 904 {
		goto M
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e+1592)))
	a6 = 8
	af = *(*int32)(unsafe.Add(a, uint32(e+a6)))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ct ^ (0-af&a7)&-1727483681 ^ int32(uint32(af&2147483646|D&-2147483648)>>(uint(a7)%32))
	C = C + a6
	aT = af
	goto L
G:
	cd = *(*int32)(unsafe.Add(a, uint32(as)))
	S = cd
	goto H
I:
	u = c + 4
	at = g
	T = S
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 0
	U = c + 2504
	ce = *(*int32)(unsafe.Add(a, uint32(U)))
	av = ce - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = av
	if au < av {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 624
	cg = *(*int32)(unsafe.Add(a, uint32(u)))
	v = au
	aw = cg
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = u + v
	ch = *(*int32)(unsafe.Add(a, uint32(d+1588)))
	ax = d + 4
	w = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch ^ (0-w&ay)&-1727483681 ^ int32(uint32(w&2147483646|aw&-2147483648)>>(uint(ay)%32))
	if v == 904 {
		goto Q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d+1592)))
	aJ = 8
	Y = *(*int32)(unsafe.Add(a, uint32(d+aJ)))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cl ^ (0-Y&aK)&-1727483681 ^ int32(uint32(Y&2147483646|w&-2147483648)>>(uint(aK)%32))
	v = v + aJ
	aw = Y
	goto P
R:
	z = aa
	A = aQ
	goto J
S:
	*(*int32)(unsafe.Add(a, uint32(T))) = int32(uint32(aO)>>18) ^ aO
	aP = 4
	aQ = T + aP
	aa = at - aP
	if 3 < uint32(aa) {
		at = aa
		T = aQ
		goto N
	}
	goto R
d:
	*(*int32)(unsafe.Add(a, uint32(c+2500))) = Z + 4
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	aM = int32(uint32(aL)>>11) ^ aL
	aN = aM<<7&-1658038656 ^ aM
	aO = aN<<15&-272236544 ^ aN
	goto S
O:
	cf = *(*int32)(unsafe.Add(a, uint32(c+2500)))
	Z = cf
	goto d
T:
	Z = u
	goto d
Q:
	az = w
	V = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = d + V
	ci = *(*int32)(unsafe.Add(a, uint32(j-904)))
	aA = 0
	aB = 8
	aC = j + aB
	W = *(*int32)(unsafe.Add(a, uint32(aC)))
	x = 1
	aD = -1727483681
	aE = 2147483646
	aF = -2147483648
	*(*int32)(unsafe.Add(a, uint32(j+4))) = ci ^ (aA-W&x)&aD ^ int32(uint32(W&aE|az&aF)>>(uint(x)%32))
	cj = *(*int32)(unsafe.Add(a, uint32(j-900)))
	y = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cj ^ (aA-y&x)&aD ^ int32(uint32(y&aE|W&aF)>>(uint(x)%32))
	X = V + aB
	if X != 1584 {
		az = y
		V = X
		goto U
	}
	aG = d + X
	ck = *(*int32)(unsafe.Add(a, uint32(aG-904)))
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = ck ^ (0-aH&aI)&-1727483681 ^ int32(uint32(aH&2147483646|y&-2147483648)>>(uint(aI)%32))
	goto T
b:
	m.StepsLeft = b
	return t
V:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ah)
	if z == 1 {
		goto b
	}
	cu = int32(uint32(ah) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(cu)
	if z == 2 {
		goto b
	}
	cv = int32(uint32(ah) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(A+2))) = uint8(cv)
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c+2500))) = ag + 4
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a9 = int32(uint32(a8)>>11) ^ a8
	ba = a9<<7&-1658038656 ^ a9
	bb = ba<<15&-272236544 ^ ba
	ah = int32(uint32(bb)>>18) ^ bb
	goto V
K:
	cn = *(*int32)(unsafe.Add(a, uint32(c+2500)))
	ag = cn
	goto e
f:
	ag = B
	goto e
M:
	aW = D
	ac = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = e + ac
	cq = *(*int32)(unsafe.Add(a, uint32(k-904)))
	aX = 0
	aY = 8
	aZ = k + aY
	ad = *(*int32)(unsafe.Add(a, uint32(aZ)))
	E = 1
	a0 = -1727483681
	a1 = 2147483646
	a2 = -2147483648
	*(*int32)(unsafe.Add(a, uint32(k+4))) = cq ^ (aX-ad&E)&a0 ^ int32(uint32(ad&a1|aW&a2)>>(uint(E)%32))
	cr = *(*int32)(unsafe.Add(a, uint32(k-900)))
	F = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cr ^ (aX-F&E)&a0 ^ int32(uint32(F&a1|ad&a2)>>(uint(E)%32))
	ae = ac + aY
	if ae != 1584 {
		aW = F
		ac = ae
		goto W
	}
	a3 = e + ae
	cs = *(*int32)(unsafe.Add(a, uint32(a3-904)))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(a3+4))) = cs ^ (0-a4&a5)&-1727483681 ^ int32(uint32(a4&2147483646|F&-2147483648)>>(uint(a5)%32))
	goto f
	goto f
}
func Fn6821(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aG, aH, aI, aJ, aK, i, aL, aM, aN, aO, c, X, B, C, aP int32
	var aQ, aR, aS, aT, aU, aV, f, aW, aX, j, aY, Y, Z, aZ, a0, a1 int32
	var a2, a3, aa, a4, a5, g, e, a6, a7, a8, a9, ba, bb, bc, D, bd int32
	var be, bf, ab, ac, bg, ad, bh, bi, E, bj, k, bk, ae, af, ag, ah int32
	var F, bl, bm, ai, bn, aj, bo, ak, al, am, bp, bq, br, bs, bt, bu int32
	var an, bv, bw, bx, G, by, d, bz, bA, ao, ap, l, n, bB, bC, bD int32
	var bE, bF, bG, H, bH, bI, bJ, o, I, p, bK, bL, bM, bN, bO, bP int32
	var bQ, J, bR, aq, bS, bT, bU, ar, bV, bW, as, bX, bY, bZ, b0, b1 int32
	var b2, K, b3, b4, b5, at, au, b6, av, b7, b8, b9, ca, aw, cb, q int32
	var r, cc, cd, ce, cf, cg, ch, L, ci, cj, ck, s, N, t, cl, cm int32
	var cn, co, cp, cq, cr, O, cs, ax, ct, cu, cv, ay, cw, cx, az, cy int32
	var cz, cA, cB, cC, cD, P, cE, cF, cG, aA, cH, aB, cI, cJ, cK, cL int32
	var aC, cM, Q, R, cN, cO, cP, cQ, cR, cS, S, cT, cU, cV, u, T int32
	var U, cW, cX, cY, cZ, c0, c1, c2, V, c3, aD, c4, c5, c6, aE, c7 int32
	var c8, aF, c9, da, db, dc, dd, de, W, df, dg, dh, di, dj, v, w int32
	var x, y, z, dk, dl, dm, dn, do, dp, A, dq, dr, ds int32
	_, _, _ = bU, cv, c6
	h = 0
	aG = m.G1
	if aG == 2 {
		goto j
	}
	c = l0
	X = h
	B = h
	C = h
k:
	aP = m.G1
	if aP == 2 {
		goto l
	}
	f = h
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	j = X
o:
	aY = m.G1
	Y = 0
	if base.B2i32(aY == Y)|base.B2i32(f == Y) != 0 {
		goto p
	}
	d = B
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	l = j
	n = C
s:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	av = l
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	q = av
	r = n
w:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	aB = q
y:
	cI = m.G1
	if cI == 0 {
		goto z
	}
	Q = c
	R = aB
A:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	dj = m.G1
	if dj == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aL
	X = aO
	B = aN
	C = aM
	goto k
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = z
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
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
	f = aV
	goto m
n:
	aX = *(*int32)(unsafe.Add(a, _consts[60]))
	j = aX
	goto o
p:
	Z = 0
	aZ = m.G1
	if aZ == 2 {
		goto E
	}
	g = j
	e = 3
F:
	a6 = m.G1
	if a6 == 2 {
		goto G
	}
	D = Z
H:
	bd = m.G1
	be = m.G1
	if be != 0 {
		goto I
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	ab = base.B2i32(uint32(e) <= uint32(bf))
J:
	if ab != 0 {
		goto K
	}
	ac = 1
L:
	if ac != 0 {
		goto M
	}
	k = g
N:
	bk = m.G1
	if bk == 0 {
		goto O
	}
	F = e
P:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(D == 1) != 0 {
		goto Q
	}
	aj = k
R:
	bo = m.G1
	if bo == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	by = m.G1
	if by == 1 {
		v = c
		w = j
		x = B
		y = C
		z = 0
		goto a
	}
	d = G
	goto q
E:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	g = a4
	e = a5
	goto F
c:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = am
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 8
	G = 0
	goto b
G:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	D = bc
	goto H
I:
	ab = Z
	goto J
K:
	ac = bd
	goto L
M:
	bg = m.G1
	ad = 0
	if base.B2i32(bg == ad)|base.B2i32(D == ad) != 0 {
		goto T
	}
	E = g
U:
	bj = m.G1
	if bj == 0 {
		goto V
	}
	k = E
	goto N
T:
	m.StepsLeft = b - 1
	bh = Fn4465(m, g, e)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		ak = g
		al = e
		am = 0
		goto c
	}
	E = bh
	goto U
V:
	G = E
	goto b
O:
	ae = 4
	af = e << 2
	if uint32(af) <= uint32(ae) {
		goto W
	}
	ag = af
X:
	if 126 <= uint32(e) {
		goto Y
	}
	ah = ag + 12
Z:
	F = ah
	goto P
W:
	ag = ae
	goto X
Y:
	ah = 16
	goto Z
Q:
	m.StepsLeft = b - 1
	bm = Fn4466(m, k, 0, F)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bn = m.G1
	if bn == ai {
		ak = k
		al = F
		am = ai
		goto c
	}
	aj = bm
	goto R
S:
	G = aj
	goto b
r:
	bA = *(*int32)(unsafe.Add(a, _consts[62]))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&1073741824 != 0 {
		goto aa
	}
	ap = 2
ab:
	l = ap
	n = bA
	goto s
aa:
	ap = ao >> 31 & 6
	goto ab
t:
	bC = m.G1
	if bC == 2 {
		goto ac
	}
	o = d
	I = n
	p = l
ad:
	bK = m.G1
	if bK == 2 {
		goto ae
	}
	J = 0
af:
	bR = m.G1
	aq = 0
	if base.B2i32(bR == aq)|base.B2i32(J == aq) != 0 {
		goto ag
	}
ah:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(J == 1) != 0 {
		goto ai
	}
aj:
	bW = m.G1
	if bW == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	au = 1
	b6 = m.G1
	if b6 == au {
		v = c
		w = l
		x = d
		y = n
		z = au
		goto a
	}
	av = at
	goto u
ac:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 12
	bG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	bI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	o = bH
	I = bI
	p = bJ
	goto ad
e:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = as
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(K))) = o
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = p
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	at = 0
	goto d
ae:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	J = bQ
	goto af
ag:
	m.StepsLeft = b - 1
	Fn8498(m, o)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		as = 0
		goto e
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	bU = Fn8501(m, o, I, p)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bV = m.G1
	if bV == ar {
		as = ar
		goto e
	}
	goto aj
ak:
	at = p
	goto d
v:
	b8 = *(*int32)(unsafe.Add(a, _consts[63]))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if b9&4064 != 0 {
		goto al
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aw = ca
am:
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	q = b8
	r = cb
	goto w
al:
	aw = c + 16
	goto am
x:
	cd = m.G1
	if cd == 2 {
		goto an
	}
	s = d
	N = q
	t = r
ao:
	cl = m.G1
	if cl == 2 {
		goto ap
	}
	O = 0
aq:
	cs = m.G1
	ax = 0
	if base.B2i32(cs == ax)|base.B2i32(O == ax) != 0 {
		goto ar
	}
as:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(O == 1) != 0 {
		goto at
	}
au:
	cx = m.G1
	if cx == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cH = m.G1
	if cH == 1 {
		v = c
		w = q
		x = d
		y = r
		z = 2
		goto a
	}
	aB = aA
	goto y
an:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	cj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(L)+8))
	s = ci
	N = cj
	t = ck
	goto ao
g:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = az
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(P))) = s
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = t
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	aA = 0
	goto f
ap:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	O = cr
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn8498(m, s)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		az = 0
		goto g
	}
	goto as
at:
	m.StepsLeft = b - 1
	cv = Fn8501(m, s, N, t)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cw = m.G1
	if cw == ay {
		az = ay
		goto g
	}
	goto au
av:
	aA = t
	goto f
z:
	cJ = *(*int32)(unsafe.Add(a, _consts[64]))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if cK&4064 != 0 {
		goto aw
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aC = cL
ax:
	cM = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	Q = cM
	R = cJ
	goto A
aw:
	aC = c + 16
	goto ax
B:
	cO = m.G1
	if cO == 2 {
		goto ay
	}
	u = d
	T = R
	U = Q
az:
	cW = m.G1
	if cW == 2 {
		goto aA
	}
	V = 0
aB:
	c3 = m.G1
	aD = 0
	if base.B2i32(c3 == aD)|base.B2i32(V == aD) != 0 {
		goto aC
	}
aD:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(V == 1) != 0 {
		goto aE
	}
aF:
	c8 = m.G1
	if c8 == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	di = m.G1
	if di == 1 {
		v = Q
		w = R
		x = d
		y = r
		z = 3
		goto a
	}
	goto C
ay:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 12
	cS = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(S)))
	cU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(S)+8))
	u = cT
	T = cU
	U = cV
	goto az
i:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = aF
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(W))) = u
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = U
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	goto h
aA:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	V = c2
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn8498(m, u)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aF = 0
		goto i
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	c6 = Fn8501(m, u, T, U)
	a = m.M
	b = m.StepsLeft
	aE = 1
	c7 = m.G1
	if c7 == aE {
		aF = aE
		goto i
	}
	goto aF
D:
	m.StepsLeft = b
	return d
}
func Fn7073(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, l, n, o, A, B, d, p, q, C, D, e, r, s, h int32
	var i, E, t, j, F, u, k, v, w, G, x, H, f, y, I, z int32
	var J, g, K, L int32
	var N, O, P, Q, R, S, T int64
	b = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if c == 0 {
		goto b
	}
	if 2 < c {
		h = c
		i = b
		goto c
	}
	if 2 < b {
		h = c
		i = b
		goto c
	}
	l = 4
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+32))))
	o = base.I32_extend8_s(n)
	if o < 0 {
		d = l
		goto d
	}
	if o == 0 {
		goto h
	}
i:
	B = int32(*(*int16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[65]))))
	d = B
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2+32))))
	q = base.I32_extend8_s(p)
	if q < 0 {
		e = l
		goto e
	}
	if q == 0 {
		goto j
	}
k:
	D = int32(*(*int16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[65]))))
	e = D
e:
	if 1 < b {
		goto l
	}
	r = d
m:
	if 1 < c {
		goto n
	}
	s = e
o:
	h = s
	i = r
c:
	E = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	t = 0
	j = i << (uint(base.B2i32(E <= t)) % 32)
	if j <= t {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	u = 0
	k = h << (uint(base.B2i32(F <= u)) % 32)
	if k <= u {
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if w == -1 {
		f = v
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = w - G
	if 99 < uint32(x) {
		f = k
		goto f
	}
	H = int32(*(*int16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[66]))))
	f = k * H
f:
	y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if y == -1 {
		g = v
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = y - I
	if 99 < uint32(z) {
		goto p
	}
	J = int32(*(*int16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[66]))))
	g = j * J
g:
	if f < g {
		goto b
	}
	if g < f {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(L) <= uint32(K) {
		goto a
	}
b:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = T
a:
	return
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 1 < A {
		d = 20
		goto d
	}
	goto i
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 1 < C {
		e = 20
		goto e
	}
	goto k
l:
	r = d + 5
	goto m
n:
	s = e + 5
	goto o
p:
	g = j
	goto g
}
func Fn7098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, G, H, I, J, K, e, L, N, O, P, Q, d, c, f, v int32
	var k, R, S, T, U, V, W, X, w, Y, Z, l, aa, ab, n, ac int32
	var x, ad, ae, y, af, ag, z, A, B, o, p, q, r, C, D, E int32
	var s, ah, h, t, u, ai, aj, ak, F, i, al, am, an, ao, ap, aq int32
	var ar, as, g, at, au, av int32
	_ = ah
	j = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	d = l0
	c = l1
	f = l2
	v = j
	k = j
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	w = j
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	l = v
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	n = l
j:
	ac = m.G1
	x = 0
	if base.B2i32(ac == x)|base.B2i32(w == x) != 0 {
		goto k
	}
	y = d
l:
	af = m.G1
	if af == 0 {
		goto m
	}
a:
	ag = m.G1
	if ag == 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	F = k
q:
	i = F
b:
	al = m.G1
	if al == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 20
	K = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = L
	c = Q
	f = N
	v = O
	k = P
	goto d
s:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 20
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
	w = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = base.B2i32(1 < Z)
	goto h
i:
	if l != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+24)))
	n = ab
	goto j
k:
	m.StepsLeft = b - 1
	ad = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto s
	}
	y = ad
	goto l
m:
	if 255 < uint32(c) {
		goto a
	}
	if y < 2 {
		goto o
	}
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if z == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = A + 4
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	if p != 0 {
		goto u
	}
	u = o
v:
	if uint32(p) <= uint32(u) {
		i = o
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B+u<<3)))
	i = base.B2i32(uint32(ai) <= uint32(c))
	goto b
t:
	i = 0
	goto b
u:
	q = o
	r = p
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = q + r
	D = 1
	E = int32(uint32(C) >> (uint(D) % 32))
	s = *(*int32)(unsafe.Add(a, uint32(B+(C<<2|4))))
	ah = base.B2i32(uint32(s) < uint32(c))
	if uint32(s) < uint32(c) {
		goto x
	}
	h = q
y:
	if uint32(s) < uint32(c) {
		goto z
	}
	t = E
A:
	if uint32(h) < uint32(t) {
		q = h
		r = t
		goto w
	}
	u = h
	goto v
x:
	h = E + D
	goto y
z:
	t = r
	goto A
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(c)>>3)+8))))
	F = int32(uint32(ak)>>(uint(c&7)%32)) & 1
	goto q
r:
	am = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m.StepsLeft = b
	return i ^ am&1
}
func Fn7194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, P, Q, R, S, T, c, U, V, W, X, Y, Z, aa, ab, f int32
	var o, j, g, s, t, u, v, ac, ad, ae, af, ag, ah, ai, w, aj int32
	var x, y, p, k, l, h, z, A, B, ak, C, al, D, am, n, i int32
	var q, E, an, ao, ap, F, G, H, I, aq, r, ar, as, at, J, au int32
	var K, L, av, aw, N, O, ax, ay, az, aA, aB, aC, aD, d, aE, aF int32
	var aG int32
	e = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	f = l0
	o = l1
	j = l2
	g = l3
	s = e
	t = e
	u = e
	v = e
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	w = e
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	p = s
	k = u
	l = v
i:
	h = j
	z = g
	A = t
	B = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = m.G1
	if ak == 0 {
		goto k
	}
	n = h
	i = z
	q = A
	E = B
l:
	an = m.G1
	if an == 0 {
		goto m
	}
n:
	au = m.G1
	K = 0
	if base.B2i32(au == K)|base.B2i32(w == K) != 0 {
		goto o
	}
a:
	aw = m.G1
	if aw == 0 {
		goto p
	}
b:
	m.StepsLeft = b
	return
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 32
	T = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = U
	o = V
	j = W
	g = X
	s = ab
	t = Z
	u = Y
	v = aa
	goto e
q:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = L
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 32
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
	w = ai
	goto g
h:
	if g < j {
		goto b
	}
	if 255 < j {
		goto b
	}
	x = 255
	if x <= g {
		goto r
	}
	y = g
s:
	p = f + 12
	k = f + 116
	l = y
	goto i
r:
	y = x
	goto s
k:
	C = int32(1) << (uint(h&7) % 32)
	al = base.I32_div_s(h, int32(8))
	D = al + o
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	n = D
	i = h
	q = C
	E = base.B2i32(C&am == 0)
	goto l
m:
	if E != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[67]))
	if ao == 3999 {
		goto a
	}
	ap = m.G0
	F = *(*int32)(unsafe.Add(a, _consts[40]))
	if F != 0 {
		r = F
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ap-16)+12)) = G
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(G+28)))
	if I == H {
		r = H
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(I+12)))
	r = aq
c:
	ar = *(*int32)(unsafe.Add(a, uint32(r+312)))
	if ar&-3 == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+11))))
	if at&4 == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if J&67108864 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J | 67108864
	goto n
o:
	L = 0
	m.StepsLeft = b - 1
	Fn7175(m, f, 16884519, L)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		goto q
	}
	goto a
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	O = q | N
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(O)
	ax = base.B2i32(i < l)
	if i < l {
		h = i + 1
		z = ax
		A = O
		B = N
		goto j
	}
	goto b
	goto b
}
func Fn7274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, S, T, U, V, W, d, X, Y, Z, aa, ab, ac, w, x, c int32
	var g, I, h, ad, ae, af, ag, ah, ai, aj, l, ak, e, al, am, J int32
	var K, y, n, i, an, o, z, A, ao, L, ap, aq, N, ar, O, as int32
	var B, at, p, q, r, au, av, s, aw, ax, P, ay, Q, R, C, az int32
	var j, t, u, v, aA, aB, aC, D, E, F, G, H, aD, aE, aF, aG int32
	var aH, aI, f, aJ, aK, aL int32
	k = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	w = l0
	x = l1
	c = l2
	g = k
	I = k
	h = k
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	l = k
f:
	ak = m.G1
	if ak != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	y = g
	n = e
	i = h
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	A = y
l:
	ao = m.G1
	L = 0
	if base.B2i32(ao == L)|base.B2i32(l == L) != 0 {
		goto m
	}
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	N = A
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	p = c
	q = N
	r = n
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	s = p
t:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	Q = q
v:
	R = s
	C = Q
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	j = R
	t = C
	u = r
	v = i
a:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	aC = m.G1
	if aC == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 24
	W = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = X
	x = ac
	c = Y
	g = aa
	I = Z
	h = ab
	goto d
b:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = H
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 24
	m.StepsLeft = b
	return 0
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	l = aj
	goto f
g:
	e = I
	goto h
i:
	if e != 0 {
		j = c
		t = g
		u = e
		v = h
		goto a
	}
	if c&3 != 0 {
		j = c
		t = g
		u = e
		v = h
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		j = c
		t = g
		u = e
		v = h
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = J & -2
	y = K
	n = K
	i = J
	goto j
k:
	o = y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 18081052 {
		N = o
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if z != 0 {
		o = z
		goto B
	}
	A = z
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, n, 18081052)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		D = c
		E = A
		F = n
		G = i
		H = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	O = c + 20
	if i&1 == 0 {
		goto C
	}
	B = O
D:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(B+8))))
	p = B
	q = 2
	r = base.B2i32(at != 1)
	goto r
C:
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	B = as
	goto D
s:
	if r != 0 {
		R = p
		C = q
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	s = av
	goto t
u:
	m.StepsLeft = b - 1
	ax = Fn3816(m, s, w, x)
	a = m.M
	b = m.StepsLeft
	P = 1
	ay = m.G1
	if ay == P {
		D = s
		E = q
		F = r
		G = i
		H = P
		goto b
	}
	Q = ax
	goto v
x:
	m.StepsLeft = b
	return C
y:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16796625)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		D = j
		E = t
		F = u
		G = v
		H = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7351(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, L, N, O, P, Q, t, R, S, T, c, A, e, U, V, W int32
	var X, Y, Z, aa, f, ab, B, u, d, ac, C, D, E, j, g, ad int32
	var v, F, ae, G, af, ag, ah, H, ai, I, aj, k, ak, al, J, am int32
	var w, an, K, x, y, ao, ap, l, aq, ar, as, h, n, o, at, au int32
	var av, p, q, r, s, aw, ax, ay, az, aA, aB, z, aC, aD, aE int32
	i = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	c = l0
	A = i
	e = i
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	f = i
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	u = i
	d = A
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	E = u
	j = d
	g = e
j:
	ad = m.G1
	if ad == 0 {
		goto k
	}
l:
	ae = m.G1
	G = 0
	if base.B2i32(ae == G)|base.B2i32(f == G) != 0 {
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
	k = j
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	w = c
t:
	an = m.G1
	if an == 0 {
		goto u
	}
	K = w
	x = k
	y = g
v:
	ao = m.G1
	if ao == 0 {
		goto w
	}
	l = K
x:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	as = m.G1
	if as == 0 {
		goto A
	}
	h = l
	n = x
	o = y
b:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	av = m.G1
	if av == 0 {
		goto D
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
	t = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+4))
	T = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = R
	A = S
	e = T
	goto d
a:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = s
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = r
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 12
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
	f = aa
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	u = B
	d = base.B2i32(33554432 <= uint32(B))
	goto h
i:
	if d != 0 {
		K = c
		x = d
		y = e
		goto v
	}
	if c == 0 {
		h = c
		n = d
		o = e
		goto b
	}
	if c&3 != 0 {
		h = c
		n = d
		o = e
		goto b
	}
	if u&31 != 12 {
		h = c
		n = d
		o = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	j = D
	g = C
	goto j
k:
	v = E
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 18081180 {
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
	Fn4019(m, j, 18081180)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		p = c
		q = j
		r = g
		s = 0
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
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ai
G:
	aj = *(*int32)(unsafe.Add(a, uint32(I+8)))
	k = aj
	goto r
F:
	I = H
	goto G
s:
	m.StepsLeft = b - 1
	al = Fn7373(m, c, k)
	a = m.M
	b = m.StepsLeft
	J = 1
	am = m.G1
	if am == J {
		p = c
		q = k
		r = g
		s = J
		goto a
	}
	w = al
	goto t
u:
	m.StepsLeft = b
	return w
w:
	ap = *(*int32)(unsafe.Add(a, _consts[68]))
	l = ap
	goto x
y:
	m.StepsLeft = b - 1
	Fn3993(m, l, 16841518, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		p = l
		q = x
		r = y
		s = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn4020(m, h, 16796388)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		p = h
		q = n
		r = o
		s = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7395(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, T, U, V, W, X, e, Y, Z, aa, ab, ac, ad, d, o, H int32
	var I, i, j, ae, af, ag, ah, ai, aj, ak, p, al, J, c, f, am int32
	var an, K, L, x, k, l, ao, q, y, z, ap, N, aq, ar, O, as int32
	var P, at, Q, r, s, au, av, R, aw, A, ax, S, t, n, u, v int32
	var w, ay, az, aA, B, C, D, E, F, G, aB, aC, aD, aE, aF, aG int32
	var g, aH, aI, aJ int32
	h = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	d = l0
	o = l1
	H = h
	I = h
	i = h
	j = h
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	p = h
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	c = H
	f = I
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	x = f
	k = i
	l = j
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	z = x
l:
	ap = m.G1
	N = 0
	if base.B2i32(ap == N)|base.B2i32(p == N) != 0 {
		goto m
	}
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	O = z
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	r = c
	s = O
r:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	A = d
t:
	ax = m.G1
	if ax == 0 {
		goto u
	}
	t = A
	n = r
	u = s
	v = k
	w = l
a:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 24
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = Y
	o = ad
	H = Z
	I = aa
	i = ab
	j = ac
	goto d
b:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = G
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 24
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
	p = ak
	goto f
g:
	J = *(*int32)(unsafe.Add(a, uint32(o+4)))
	c = J
	f = base.B2i32(J == 0)
	goto h
i:
	if f != 0 {
		t = d
		n = c
		u = f
		v = i
		w = j
		goto a
	}
	if c&3 != 0 {
		t = d
		n = c
		u = f
		v = i
		w = j
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 12 {
		t = d
		n = c
		u = f
		v = i
		w = j
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+16)))
	L = K & -2
	x = L
	k = K
	l = L
	goto j
k:
	q = x
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 18081180 {
		O = q
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if y != 0 {
		q = y
		goto y
	}
	z = y
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, l, 18081180)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		B = d
		C = c
		D = z
		E = k
		F = l
		G = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	P = c + 20
	if k&1 != 0 {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = at
A:
	r = Q
	s = 0
	goto r
z:
	Q = P
	goto A
s:
	m.StepsLeft = b - 1
	av = Fn7498(m, r, d)
	a = m.M
	b = m.StepsLeft
	R = 1
	aw = m.G1
	if aw == R {
		B = d
		C = r
		D = s
		E = k
		F = l
		G = R
		goto b
	}
	A = av
	goto t
u:
	if A != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	S = 1
C:
	m.StepsLeft = b
	return S
B:
	S = s
	goto C
v:
	m.StepsLeft = b - 1
	Fn4020(m, n, 16796388)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		B = t
		C = n
		D = u
		E = v
		F = w
		G = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aJ, aK, aL, aM, aN, e, aO, aP, aQ, aR, aS, aT, c, I, J int32
	var Z, aa, K, aU, aV, aW, aX, aY, aZ, a0, i, a1, ab, ac, L, j int32
	var a2, ad, k, a3, a4, a5, a6, a7, l, a8, a9, ba, bb, bc, w, ae int32
	var af, ag, ah, bd, be, bf, bg, bh, bi, bj, x, bk, bl, ai, aj, ak int32
	var N, bm, bn, n, o, p, y, bo, al, z, bp, am, bq, br, q, bs int32
	var an, f, ao, bt, ap, A, bu, bv, aq, bw, g, bx, O, by, ar, bz int32
	var bA, P, bB, bC, as, bD, Q, R, S, T, bE, bF, bG, bH, bI, bJ int32
	var r, bK, bL, bM, at, bN, d, bO, s, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, au, bY, bZ, t, u, b0, b1, b2, b3, b4, b5, b6, U, b7 int32
	var av, b8, aw, ax, b9, ca, V, cb, B, cc, cd, W, ce, cf, ay, cg int32
	var az, ch, aA, aB, aC, ci, cj, ck, cl, cm, cn, aD, co, cp, cq, X int32
	var aE, cr, aF, aG, cs, aH, ct, cu, aI, C, cv, cw, cx, D, cy, cz int32
	var cA, Y, cB, cC, cD, E, F, G, H, cE, cF, cG, cH, cI, cJ, h int32
	var cK, cL, cM int32
	v = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	c = l0
	I = l1
	J = l2
	Z = v
	aa = v
	K = v
h:
	aU = m.G1
	if aU == 2 {
		goto i
	}
	i = v
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	L = Z
	j = aa
l:
	a2 = m.G1
	ad = 0
	if base.B2i32(a2 == ad)|base.B2i32(i == ad) != 0 {
		goto m
	}
	d = L
n:
	bO = m.G1
	if bO != 0 {
		goto o
	}
	s = base.B2i32(c == 0)
p:
	bP = m.G1
	if bP == 0 {
		goto q
	}
r:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	aF = c
t:
	aG = aF
u:
	cs = m.G1
	if cs == 0 {
		goto v
	}
	C = aG
w:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	D = C
d:
	cy = m.G1
	if cy == 0 {
		goto A
	}
	Y = D
B:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	cD = m.G1
	if cD == 0 {
		goto E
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
	e = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aO
	I = aT
	J = aP
	Z = aQ
	aa = aR
	K = aS
	goto h
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = H
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = G
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 24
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
	i = a0
	goto j
k:
	ab = m.G0
	ac = ab - 16
	m.G0 = ac
	L = ab
	j = ac
	goto l
m:
	k = 0
	a3 = m.G1
	if a3 == 2 {
		goto F
	}
	w = 120
	ae = k
	af = k
	ag = k
	ah = k
G:
	bd = m.G1
	if bd == 2 {
		goto H
	}
	x = k
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	n = ae
	o = af
	p = ag
	y = ah
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	z = w
M:
	bp = m.G1
	am = 0
	if base.B2i32(bp == am)|base.B2i32(x == am) != 0 {
		goto N
	}
	q = n
O:
	bs = m.G1
	if bs == 0 {
		goto P
	}
	f = z
	ao = q
Q:
	bt = m.G1
	if bt == 0 {
		goto R
	}
	A = ao
S:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(x == 1) != 0 {
		goto T
	}
	g = A
U:
	bx = m.G1
	if bx == 0 {
		goto V
	}
	O = o
W:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(x == 2) != 0 {
		goto X
	}
	P = f
Y:
	bB = m.G1
	if bB == 0 {
		goto Z
	}
aa:
	as = g
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bN = m.G1
	if bN == 1 {
		E = c
		F = L
		G = K
		H = 0
		goto a
	}
	d = at
	goto n
F:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	w = a8
	ae = bc
	af = a9
	ag = ba
	ah = bb
	goto G
b:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = T
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = y
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	at = 0
	goto e
H:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	x = bj
	goto I
J:
	bl = m.G0
	ai = bl - 16
	m.G0 = ai
	aj = w + 17
	ak = 24
	if uint32(ak) < uint32(aj) {
		goto ad
	}
	N = ak
ae:
	m.StepsLeft = b - 1
	bm = Fn4579(m, N)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, _consts[11]))
	n = base.B2i32(bm == 0)
	o = N
	p = ai
	y = bn
	goto K
ad:
	N = aj
	goto ae
L:
	if n != 0 {
		f = w
		ao = n
		goto Q
	}
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = al
	z = al
	goto M
N:
	m.StepsLeft = b - 1
	bq = Fn4462(m, z, y, 5, o)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		Q = z
		R = n
		S = o
		T = 0
		goto b
	}
	q = bq
	goto O
P:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(q+16))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(q+12))) = an
	as = q
	goto ab
R:
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ap
	A = ap
	goto S
T:
	m.StepsLeft = b - 1
	bv = Fn4462(m, A, y, 8197, 24)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bw = m.G1
	if bw == aq {
		Q = f
		R = A
		S = o
		T = aq
		goto b
	}
	g = bv
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = f
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 0
	O = g + 16
	goto W
X:
	ar = 1
	m.StepsLeft = b - 1
	bz = Fn4617(m, f, ar)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == ar {
		Q = f
		R = g
		S = O
		T = 2
		goto b
	}
	P = bz
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bC)
	goto aa
ac:
	m.G0 = p + 16
	at = as
	goto e
o:
	s = K
	goto p
q:
	if s != 0 {
		aG = c
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bQ != 1 {
		D = c
		goto d
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	if bR&1 != 0 {
		D = c
		goto d
	}
	goto r
s:
	bT = m.G1
	if bT == 2 {
		goto af
	}
	t = d
	u = c
ag:
	b0 = m.G1
	if b0 == 2 {
		goto ah
	}
	U = 0
ai:
	b7 = m.G1
	if u != 0 {
		goto aj
	}
	av = 1
ak:
	if av != 0 {
		goto al
	}
	B = t
am:
	cc = m.G1
	if cc == 0 {
		goto an
	}
	W = u
ao:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(U == 1) != 0 {
		goto ap
	}
	az = B
aq:
	ch = m.G1
	if ch == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aE = 1
	cr = m.G1
	if cr == aE {
		E = c
		F = d
		G = s
		H = aE
		goto a
	}
	aF = X
	goto t
af:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 8
	bX = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	bZ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	t = bY
	u = bZ
	goto ag
f:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aC
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	X = 0
	goto c
ah:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	U = b6
	goto ai
aj:
	av = b7
	goto ak
al:
	b8 = m.G1
	aw = 0
	if base.B2i32(b8 == aw)|base.B2i32(U == aw) != 0 {
		goto as
	}
	V = t
at:
	cb = m.G1
	if cb == 0 {
		goto au
	}
	B = V
	goto am
as:
	ax = 0
	m.StepsLeft = b - 1
	b9 = Fn3597(m, t, ax)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aA = t
		aB = u
		aC = ax
		goto f
	}
	V = b9
	goto at
au:
	X = V
	goto c
an:
	cd = *(*int32)(unsafe.Add(a, uint32(u+68)))
	W = cd & 16777215
	goto ao
ap:
	m.StepsLeft = b - 1
	cf = Fn3597(m, B, W)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cg = m.G1
	if cg == ay {
		aA = B
		aB = W
		aC = ay
		goto f
	}
	az = cf
	goto aq
ar:
	X = az
	goto c
v:
	aH = d + 16
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ct&32 != 0 {
		goto av
	}
	aI = aH
aw:
	C = aI
	goto w
av:
	cu = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cu
	goto aw
x:
	m.StepsLeft = b - 1
	Fn7445(m, d, C, I, J)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		E = C
		F = d
		G = s
		H = 2
		goto a
	}
	goto y
z:
	m.G0 = j + 16
	m.StepsLeft = b
	return d
A:
	cz = *(*int32)(unsafe.Add(a, uint32(D+4)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	cA = *(*int32)(unsafe.Add(a, _consts[58]))
	Y = cA
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16816984, j)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		E = Y
		F = d
		G = s
		H = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7564(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ae, af, ag, ah, ai, h, aj, ak, al, am, an, c, I, J, u int32
	var v, ao, ap, aq, ar, as, at, au, j, av, K, k, l, aw, L, ax int32
	var N, w, ay, az, aA, aB, aC, aD, aE, d, aF, aG, aH, aI, aJ, aK int32
	var aL, n, aM, O, x, P, aN, aO, Q, aP, aQ, R, aR, aS, aT, y int32
	var aU, aV, aW, aX, aY, S, aZ, a0, a1, a2, a3, a4, a5, e, a6, o int32
	var z, p, q, a7, T, U, r, s, a8, V, a9, ba, W, bb, X, t int32
	var bc, Y, Z, bd, be, A, aa, bf, ab, ac, B, C, bg, bh, bi, bj int32
	var ad, f, bk, D, E, F, G, H, bl, bm, bn, bo, bp, bq, i, br int32
	var bs, bt int32
	g = 0
	ae = m.G1
	if ae == 2 {
		goto g
	}
	c = l0
	I = g
	J = g
	u = g
	v = g
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	j = g
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	k = I
	l = J
l:
	aw = m.G1
	if l != 0 {
		goto m
	}
	L = 1
n:
	if L == 0 {
		f = k
		goto a
	}
	ax = m.G1
	N = 0
	if base.B2i32(ax == N)|base.B2i32(j == N) != 0 {
		goto o
	}
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	o = k
	z = l
	p = u
	q = v
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	r = o
	s = z
t:
	a8 = m.G1
	if s != 0 {
		goto u
	}
	V = 1
v:
	if V != 0 {
		goto w
	}
	t = r
x:
	bc = m.G1
	if bc == 0 {
		goto y
	}
	ab = t
	ac = s
z:
	B = ab
	C = ac
A:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
C:
	bi = m.G1
	if bi == 0 {
		goto D
	}
	ad = B
E:
	f = ad
a:
	bk = m.G1
	if bk == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(h)+16))
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aj
	I = an
	J = ak
	u = am
	v = al
	goto h
c:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = H
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = F
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
	m.StepsLeft = b
	return
i:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	j = au
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	k = K
	l = base.B2i32(K&1074288640 == 0)
	goto l
m:
	L = aw
	goto n
o:
	w = 0
	ay = m.G1
	if ay == 2 {
		goto H
	}
	d = c
I:
	aF = m.G1
	if aF == 2 {
		goto J
	}
	n = w
K:
	aM = m.G1
	if aM == 0 {
		goto L
	}
	x = w
	P = w
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
O:
	aO = m.G1
	Q = 0
	if base.B2i32(aO == Q)|base.B2i32(n == Q) != 0 {
		goto P
	}
b:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(n == 1) != 0 {
		goto Q
	}
R:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(n == 2) != 0 {
		goto S
	}
d:
	a4 = m.G1
	if a4 == 1 {
		D = k
		E = l
		F = u
		G = v
		H = 0
		goto c
	}
	goto p
H:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	d = aE
	goto I
e:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = y
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + S
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = d
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + S
	goto d
J:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	n = aL
	goto K
L:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O&542720 == 0 {
		goto d
	}
	x = O
	P = base.B2i32(d == 0)
	goto M
N:
	if P != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	if x&16415 != 16389 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x & -16411
	goto O
P:
	m.StepsLeft = b - 1
	Fn4105(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		y = 0
		goto e
	}
	goto b
Q:
	m.StepsLeft = b - 1
	Fn7596(m, d)
	a = m.M
	b = m.StepsLeft
	R = 1
	aR = m.G1
	if aR == R {
		y = R
		goto e
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn7597(m, d)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		y = 2
		goto e
	}
	goto d
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e&8192 == 0 {
		f = e
		goto a
	}
	if c == 0 {
		f = e
		goto a
	}
	if c&3 != 0 {
		f = e
		goto a
	}
	if e&1073745920 == 0 {
		f = e
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	o = e
	z = 1
	p = base.B2i32(uint32(e&532676608) < 12582912)
	q = a6
	goto r
s:
	if p != 0 {
		B = o
		C = z
		goto A
	}
	T = 127
	U = int32(uint32(o)>>22) & T
	r = U
	s = base.B2i32(U != T)
	goto t
u:
	V = a8
	goto v
w:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(j == 1) != 0 {
		goto T
	}
	X = r
U:
	t = X
	goto x
T:
	m.StepsLeft = b - 1
	ba = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	bb = m.G1
	if bb == W {
		D = r
		E = s
		F = p
		G = q
		H = W
		goto c
	}
	X = ba
	goto U
y:
	Y = 0
	if t < Y {
		A = Y
		goto f
	}
	Z = t & 16777215
	bd = *(*int32)(unsafe.Add(a, _consts[13]))
	if bd <= Z {
		A = 0
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(Z<<4)+uint32(_consts[14])))
	A = be
f:
	aa = A + 12
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aa
	ac = bf
	goto z
B:
	m.StepsLeft = b - 1
	Fn7521(m, c, q, 0, C)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		D = B
		E = C
		F = p
		G = q
		H = 2
		goto c
	}
	goto C
D:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = bj
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = f & -3145729
	goto G
}
func Fn7571(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aO, aP, aQ, aR, aS, h, aT, aU, aV, aW, aX, aY, c, X, Y int32
	var Z, q, I, aZ, a0, a1, a2, a3, a4, a5, l, a6, a7, J, aa, n int32
	var r, a8, ab, K, a9, ac, ad, ae, s, t, L, ba, af, N, bb, bc int32
	var bd, be, bf, i, bg, bh, bi, bj, bk, bl, O, u, v, w, ag, ah int32
	var bm, bn, bo, bp, bq, br, bs, P, bt, bu, Q, ai, bv, bw, bx, x int32
	var y, R, by, aj, ak, bz, bA, e, bB, bC, al, z, A, S, bD, am int32
	var an, ao, bE, ap, aq, ar, as, bF, at, bG, bH, au, av, aw, ax, bI int32
	var bJ, bK, bL, bM, bN, j, bO, bP, bQ, ay, bR, d, bS, az, T, bT int32
	var bU, aA, bV, o, bW, bX, bY, aB, aC, B, aD, aE, bZ, b0, b1, aF int32
	var U, b2, aG, b3, b4, b5, b6, b7, aH, b8, b9, f, C, ca, cb, cc int32
	var cd, ce, cf, cg, p, ch, V, ci, cj, aI, aJ, aK, W, ck, aL, cl int32
	var cm, cn, aM, co, cp, cq, cr, cs, ct, cu, D, cv, cw, cx, cy, cz int32
	var cA, aN, cB, cC, cD, cE, cF, cG, cH, E, F, G, H, cI, cJ, cK int32
	var cL, cM, cN, k, cO, cP, cQ int32
	_ = cn
	g = 0
	aO = m.G1
	if aO == 2 {
		goto j
	}
	c = l0
	X = g
	Y = g
	Z = g
	q = g
	I = g
k:
	aZ = m.G1
	if aZ == 2 {
		goto l
	}
	l = g
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	s = X
	t = Y
	L = Z
o:
	ba = m.G1
	af = 0
	if base.B2i32(ba == af)|base.B2i32(l == af) != 0 {
		goto p
	}
	d = s
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	T = t
s:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	o = q
u:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = 127
	aC = int32(uint32(bY)>>22) & aB
	B = aC
	aD = base.B2i32(aC != aB)
w:
	if aD != 0 {
		goto x
	}
	aE = 1
y:
	if aE != 0 {
		goto z
	}
	U = B
A:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(l == 3) != 0 {
		goto B
	}
C:
	cF = m.G1
	if cF == 0 {
		goto D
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
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aT
	X = aY
	Y = aU
	Z = aV
	q = aW
	I = aX
	goto k
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = H
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = I
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 24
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
	l = a5
	goto m
n:
	a7 = m.G0
	J = a7 - 16
	m.G0 = J
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	n = c + 4
b:
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if r == 0 {
		goto E
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if a8&8220 != 0 {
		goto F
	}
	ac = r
G:
	ad = ac
H:
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ae
	s = ad
	t = ae
	L = J
	goto o
f:
	switch c {
	case 0:
		n = 18725124
		goto b
	default:
	case 2:
		goto I
	case 6:
		goto J
	}
	if c&1 != 0 {
		goto K
	}
	aa = 18726620
L:
	n = aa
	goto b
J:
	n = 18725120
	goto b
I:
	n = 18725116
	goto b
K:
	aa = 18725052
	goto L
E:
	ad = 0
	goto H
F:
	ab = r
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if a9&8220 != 0 {
		ab = K
		goto M
	}
	ac = K
	goto G
p:
	N = 0
	bb = m.G1
	if bb == 2 {
		goto N
	}
	O = t
	u = s
	v = 8197
	w = 24
	ag = N
	ah = N
O:
	bm = m.G1
	if bm == 2 {
		goto P
	}
	P = N
Q:
	bt = m.G1
	if bt == 0 {
		goto R
	}
	x = O
	y = ag
	R = ah
S:
	by = m.G1
	aj = 0
	if base.B2i32(by == aj)|base.B2i32(P == aj) != 0 {
		goto T
	}
	e = x
U:
	bB = m.G1
	bC = m.G1
	if bC != 0 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if e&3 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z&31 != 26 {
		goto d
	}
	if z&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z & -131078
	an = z
	ao = al
W:
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	ap = an
	aq = ao
	ar = base.B2i32(bE&64 == 0)
X:
	if ar != 0 {
		goto Y
	}
	as = 1
Z:
	if as != 0 {
		goto aa
	}
ab:
	bH = m.G1
	if bH == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bR = m.G1
	if bR == 1 {
		E = s
		F = t
		G = q
		H = 0
		goto a
	}
	d = ay
	goto q
N:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = bg
	u = bl
	v = bh
	w = bi
	ag = bj
	ah = bk
	goto O
h:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ax
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = R
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
	ay = 0
	goto g
P:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	P = bs
	goto Q
R:
	bu = m.G0
	Q = bu - 16
	m.G0 = Q
	ai = 12
	bv = *(*int32)(unsafe.Add(a, uint32(O+28)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+ai)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+328)))
	x = bx
	y = Q
	R = Q + ai
	goto S
T:
	ak = 1
	m.StepsLeft = b - 1
	bz = Fn4460(m, x, u, v, ak, w, R)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == ak {
		au = x
		av = v
		aw = w
		ax = 0
		goto h
	}
	e = bz
	goto U
V:
	ap = v
	aq = w
	ar = u
	goto X
d:
	A = int32(uint32(al-12) >> 2)
	S = 127
	bD = base.B2i32(uint32(A) < uint32(S))
	if uint32(A) < uint32(S) {
		goto ad
	}
	am = S
ae:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = am<<19 | 1610612736
	an = bD
	ao = A
	goto W
ad:
	am = A
	goto ae
Y:
	as = bB
	goto Z
aa:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(P == 1) != 0 {
		goto af
	}
ag:
	goto ab
af:
	m.StepsLeft = b - 1
	Fn4461(m, e)
	a = m.M
	b = m.StepsLeft
	at = 1
	bG = m.G1
	if bG == at {
		au = e
		av = ap
		aw = aq
		ax = at
		goto h
	}
	goto ag
ac:
	m.G0 = y + 16
	ay = e
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
	az = d + 12
	*(*int64)(unsafe.Add(a, uint32(az))) = 0
	T = az
	goto s
t:
	m.StepsLeft = b - 1
	bU = Fn7530(m, d, c)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bV = m.G1
	if bV == aA {
		E = d
		F = T
		G = q
		H = aA
		goto a
	}
	o = bU
	goto u
v:
	B = T
	aD = I
	goto w
x:
	aE = bW
	goto y
z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(l == 2) != 0 {
		goto ah
	}
	aF = B
ai:
	U = aF
	goto A
ah:
	m.StepsLeft = b - 1
	b0 = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		E = d
		F = B
		G = o
		H = 2
		goto a
	}
	aF = b0
	goto ai
B:
	aG = 0
	b3 = m.G1
	if b3 == 2 {
		goto aj
	}
	f = o
	C = U
ak:
	ca = m.G1
	if ca == 2 {
		goto al
	}
	p = aG
am:
	ch = m.G1
	if ch != 0 {
		goto an
	}
	V = base.B2i32(f == 0)
ao:
	ci = m.G1
	cj = m.G1
	if cj != 0 {
		goto ap
	}
	if V != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if aI&2048 != 0 {
		goto e
	}
	aJ = base.B2i32(aI&16415 != 16389)
aq:
	if aJ != 0 {
		goto ar
	}
	aK = 1
as:
	W = 0
	ck = m.G1
	if base.B2i32(ck == W)|base.B2i32(p == W) != 0 {
		goto at
	}
	aL = W
au:
	if aL != 0 {
		goto av
	}
aw:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(p == 1) != 0 {
		goto ax
	}
ay:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(p == 2) != 0 {
		goto az
	}
aA:
	cr = m.G1
	if cr == 0 {
		goto i
	}
e:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(p == 3) != 0 {
		goto aB
	}
aC:
	cu = m.G1
	if cu == 0 {
		goto aD
	}
i:
	cE = m.G1
	if cE == 1 {
		E = d
		F = U
		G = o
		H = 3
		goto a
	}
	goto C
aj:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 8
	b7 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	f = b8
	C = b9
	goto ak
c:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = D
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = f
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = C
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	goto i
al:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	p = cg
	goto am
an:
	V = aG
	goto ao
ap:
	aJ = V
	goto aq
ar:
	aK = ci
	goto as
at:
	aL = aK
	goto au
av:
	m.StepsLeft = b - 1
	Fn7564(m, f)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		D = 0
		goto c
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	cn = Fn3590(m, C)
	a = m.M
	b = m.StepsLeft
	aM = 1
	co = m.G1
	if co == aM {
		D = aM
		goto c
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3596(m, f, C)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		D = 2
		goto c
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4103(m, f)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		D = 3
		goto c
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cG&3145728 | cH&-3145729
	m.G0 = L + 16
	m.StepsLeft = b
	return o
}
func Fn7617(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, E, F, G, H, I, k, J, K, L, N, c, s, e, t, O int32
	var P, Q, R, S, T, U, u, V, v, f, p, q, W, X, l, n int32
	var w, x, h, Y, r, y, Z, z, A, aa, B, C, ab, ac, ad, ae int32
	var af, d, i, ag, D, ah, j, ai, aj, ak, al, am, an, ao, o, ap int32
	var aq, ar int32
	g = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	c = l0
	s = g
	e = 1
	t = g
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	u = g
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	f = s
	p = g
	q = g
i:
	W = m.G1
	if W == 0 {
		goto j
	}
	w = p
	x = q
	h = t
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
m:
	aa = m.G1
	B = 0
	if base.B2i32(aa == B)|base.B2i32(u == B) != 0 {
		goto n
	}
o:
	ac = m.G1
	if ac == 0 {
		goto p
	}
c:
	ae = m.G1
	if ae == 0 {
		goto q
	}
	d = f
	i = h
a:
	ag = m.G1
	if ag == 0 {
		goto r
	}
	j = d
b:
	ai = m.G1
	if ai == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 16
	I = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	N = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = J
	s = N
	e = L
	t = K
	goto e
t:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = C
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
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
	u = U
	goto g
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	f = c + 16
	p = v & 8192
	q = v
	goto i
j:
	if p == 0 {
		goto u
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if c == 0 {
		goto v
	}
	if c&3 != 0 {
		goto w
	}
	if q&1073745920 == 0 {
		goto x
	}
	w = n
	x = base.B2i32(e <= 0)
	h = l
	goto k
u:
	X = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d = f
	i = X
	goto a
v:
	d = n
	i = l
	goto a
w:
	d = n
	i = l
	goto a
x:
	d = n
	i = l
	goto a
l:
	if x != 0 {
		goto c
	}
	r = w + h
	y = e + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Z != 0 {
		goto m
	}
	z = 1
	A = y - z
	if 2 <= A {
		r = r + z
		y = A
		goto y
	}
	goto c
n:
	C = 0
	m.StepsLeft = b - 1
	Fn7521(m, c, h, C, e)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto t
	}
	goto o
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ad&32 == 0 {
		j = f
		goto b
	}
	goto c
q:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	j = af
	goto b
r:
	D = d + i
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ah)
	if e < 2 {
		j = d
		goto b
	}
	if e == 0 {
		j = d
		goto b
	}
	base.MemoryFill(m, D, int32(0), e)
	m.StepsLeft = b
	return d
s:
	m.StepsLeft = b
	return j
}
func Fn7698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, ao, ap, aq, ar, as, j, at, au, av, aw, ax, f, d, t, U int32
	var K, ay, az, aA, aB, aC, aD, aE, g, aF, u, aG, aH, h, v, aI int32
	var V, W, aJ, aK, aL, aM, aN, X, aO, aP, c, Y, aQ, aR, aS, aT int32
	var aU, aV, aW, k, aX, w, aY, Z, aZ, L, a0, aa, a1, a2, x, a3 int32
	var ab, a4, y, a5, a6, ac, a7, z, a8, i, a9, ba, bb, ad, N, ae int32
	var bc, A, O, bd, be, bf, B, C, D, bg, bh, bi, bj, bk, bl, af int32
	var bm, bn, bo, ag, bp, e, bq, E, br, ah, F, l, bs, G, bt, bu int32
	var ai, bv, P, bw, H, bx, by, bz, aj, Q, R, I, bA, bB, bC, S int32
	var bD, T, ak, al, am, bE, an, bF, bG, n, o, p, q, r, bH, bI int32
	var bJ, bK, bL, bM, s, bN, bO, bP int32
	J = 0
	ao = m.G1
	if ao == 2 {
		goto g
	}
	f = l0
	d = l1
	t = l2
	U = J
	K = J
h:
	ay = m.G1
	if ay == 2 {
		goto i
	}
	g = J
j:
	aF = m.G1
	if aF != 0 {
		goto k
	}
	u = base.B2i32(uint32(f-3) <= 4294967293)
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	h = u
	v = K
n:
	aI = m.G1
	V = 0
	if base.B2i32(aI == V)|base.B2i32(g == V) != 0 {
		goto o
	}
	e = v
p:
	bq = m.G1
	if bq != 0 {
		goto q
	}
	E = base.B2i32(uint32(f) < 2)
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	F = E
	l = d
t:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	G = F
v:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	P = G
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	H = P
z:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	aj = h
B:
	Q = H
	R = l
	I = aj
C:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	S = Q
E:
	bD = m.G1
	if bD == 0 {
		goto F
	}
	T = S
	ak = R
	al = I
	am = e
G:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	bG = m.G1
	if bG == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = at
	d = ax
	t = au
	U = av
	K = aw
	goto h
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = r
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
i:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	g = aE
	goto j
k:
	u = U
	goto l
m:
	if u != 0 {
		T = f
		ak = d
		al = u
		am = K
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	h = 0
	v = aH
	goto n
o:
	W = 0
	aJ = m.G1
	if aJ == 2 {
		goto K
	}
	c = v
	Y = W
L:
	aQ = m.G1
	if aQ == 2 {
		goto M
	}
	k = W
N:
	aX = m.G1
	if aX != 0 {
		goto O
	}
	w = base.B2i32(c == 0)
P:
	aY = m.G1
	if aY == 0 {
		goto Q
	}
	L = w
R:
	a0 = m.G1
	aa = 0
	if base.B2i32(a0 == aa)|base.B2i32(k == aa) != 0 {
		goto S
	}
	x = L
T:
	a3 = m.G1
	if a3 == 0 {
		goto U
	}
	y = x
d:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 1) != 0 {
		goto V
	}
	z = y
W:
	a8 = m.G1
	if base.B2i32(a8 == 0)&base.B2i32(z == 2) != 0 {
		A = c
		O = z
		goto e
	}
	i = z
c:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(k == 2) != 0 {
		goto X
	}
	ad = c
Y:
	N = ad
	ae = i
Z:
	bc = m.G1
	if bc == 0 {
		goto aa
	}
	A = N
	O = ae
e:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 3) != 0 {
		goto ab
	}
ac:
	bf = m.G1
	if bf == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bp = m.G1
	if bp == 1 {
		n = f
		o = d
		p = h
		q = v
		r = 0
		goto a
	}
	e = ag
	goto p
K:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 8
	aN = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c = aO
	Y = aP
	goto L
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = D
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(af))) = B
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = C
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 8
	ag = 0
	goto f
M:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	k = aW
	goto N
O:
	w = Y
	goto P
Q:
	if w != 0 {
		y = w
		goto d
	}
	Z = c & 3
	if Z != 0 {
		y = Z
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aZ&31 - 5 {
	case 0:
		i = c
		goto c
	case 1:
		N = c
		ae = c
		goto Z
	default:
	}
	L = c
	goto R
S:
	m.StepsLeft = b - 1
	a1 = Fn6096(m, c, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		B = c
		C = L
		D = 0
		goto b
	}
	x = a1
	goto T
U:
	if x != 2 {
		i = x
		goto c
	}
	ab = 2
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4&31 == 6 {
		i = ab
		goto c
	}
	A = c
	O = ab
	goto e
V:
	m.StepsLeft = b - 1
	a6 = Fn6096(m, c, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a7 = m.G1
	if a7 == ac {
		B = c
		C = y
		D = ac
		goto b
	}
	z = a6
	goto W
X:
	m.StepsLeft = b - 1
	ba = Fn6975(m, i)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		B = c
		C = i
		D = 2
		goto b
	}
	ad = ba
	goto Y
aa:
	ag = N
	goto f
ab:
	m.StepsLeft = b - 1
	Fn3996(m, A, 6)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		B = A
		C = O
		D = 3
		goto b
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	E = f
	goto r
s:
	if E != 0 {
		Q = E
		R = d
		I = h
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+4)))
	F = ah
	l = base.B2i32(ah&1 == 0)
	goto t
u:
	if l != 0 {
		H = F
		goto z
	}
	G = F >> 1
	goto v
w:
	m.StepsLeft = b - 1
	bu = Fn6981(m, e, t, G)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bv = m.G1
	if bv == ai {
		n = G
		o = l
		p = h
		q = e
		r = ai
		goto a
	}
	P = bu
	goto x
y:
	m.StepsLeft = b
	return P
A:
	m.StepsLeft = b - 1
	by = Fn5901(m, H)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		n = H
		o = l
		p = h
		q = e
		r = 2
		goto a
	}
	aj = by
	goto B
D:
	m.StepsLeft = b - 1
	bB = Fn6981(m, e, t, I)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		n = Q
		o = R
		p = I
		q = e
		r = 3
		goto a
	}
	S = bB
	goto E
F:
	m.StepsLeft = b
	return S
H:
	an = 1
	m.StepsLeft = b - 1
	Fn8601(m, T, an, 2)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == an {
		n = T
		o = ak
		p = al
		q = am
		r = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7801(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aL, aM, aN, aO, aP, j, aQ, aR, aS, aT, aU, c, e, E, ag int32
	var ah, aV, aW, aX, aY, aZ, a0, a1, s, a2, a3, ai, aj, f, F, ak int32
	var a4, t, a5, al, am, a6, G, H, a7, an, I, a8, a9, ba, bb, bc int32
	var g, bd, be, bf, bg, bh, bi, u, v, J, w, K, ao, bj, k, bk int32
	var bl, bm, bn, bo, bp, bq, L, br, ap, N, bs, bt, d, bu, bv, aq int32
	var l, bw, O, P, ar, bx, Q, as, by, at, bz, bA, au, av, aw, ax int32
	var bB, bC, bD, bE, bF, bG, h, bH, bI, bJ, ay, bK, n, bL, bM, x int32
	var bN, R, o, bO, S, az, bP, bQ, T, aA, bR, bS, U, aB, bT, bU int32
	var aC, y, bV, V, aD, z, A, bW, aE, bX, bY, W, i, B, bZ, C int32
	var b0, X, p, b1, Y, aF, b2, b3, Z, aG, b4, b5, aa, aH, b6, b7 int32
	var aI, D, b8, ab, aJ, b9, ca, aK, cb, ac, ad, ae, af, cc, cd, ce int32
	var cf, cg, ch, q, ci, cj, ck int32
	r = 0
	aL = m.G1
	if aL == 2 {
		goto l
	}
	c = l0
	e = l1
	E = l2
	ag = r
	ah = r
m:
	aV = m.G1
	if aV == 2 {
		goto n
	}
	s = r
o:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	f = ag
	F = ah
	ak = r
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	t = F
s:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	H = t
u:
	a7 = m.G1
	an = 0
	if base.B2i32(a7 == an)|base.B2i32(s == an) != 0 {
		goto v
	}
	n = H
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	z = c
	A = e
y:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(s == 1) != 0 {
		goto z
	}
A:
	bY = m.G1
	if bY == 0 {
		goto B
	}
	W = z
	i = A
	B = n
c:
	bZ = m.G1
	if bZ == 0 {
		goto C
	}
D:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(s == 2) != 0 {
		goto E
	}
F:
	aK = B
G:
	cb = m.G1
	if cb == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
l:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c = aQ
	e = aR
	E = aS
	ag = aU
	ah = aT
	goto m
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = af
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = f
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 20
	m.StepsLeft = b
	return
n:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	s = a1
	goto o
p:
	a3 = m.G0
	ai = a3 - 32
	m.G0 = ai
	aj = 2
	f = ai
	F = aj
	ak = base.B2i32(c == aj)
	goto q
r:
	if ak != 0 {
		aK = F
		goto G
	}
	t = base.B2i32(c == 0)
	goto s
t:
	if t != 0 {
		G = t
		goto b
	}
	al = c & 3
	if al != 0 {
		G = al
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = base.B2i32(2 <= uint32(am&31-5))
	if 2 <= uint32(am&31-5) {
		G = a6
		goto b
	}
	W = c
	i = e
	B = c
	goto c
b:
	H = G
	goto u
v:
	I = 0
	a8 = m.G1
	if a8 == 2 {
		goto J
	}
	u = c
	v = 5
	J = 16860765
	w = 3377
	K = I
	ao = I
K:
	bj = m.G1
	if bj != 0 {
		goto L
	}
	k = 2
M:
	bk = m.G1
	if bk == 2 {
		goto N
	}
	L = I
O:
	br = m.G1
	ap = 0
	if base.B2i32(br == ap)|base.B2i32(L == ap) != 0 {
		goto P
	}
	d = K
Q:
	bu = m.G1
	if bu == 0 {
		goto R
	}
	Q = v
	as = k
S:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(L == 1) != 0 {
		goto T
	}
U:
	bA = m.G1
	if bA == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bK = m.G1
	if bK == 1 {
		ac = c
		ad = e
		ae = H
		af = 0
		goto a
	}
	n = ay
	goto w
e:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ax
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = av
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 24
	ay = 0
	goto d
J:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	u = bd
	v = be
	J = bf
	w = bg
	K = bh
	ao = bi
	goto K
L:
	k = ao
	goto M
N:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	L = bq
	goto O
P:
	N = 0
	m.StepsLeft = b - 1
	bs = Fn8762(m, u, w, N, N)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		au = v
		av = k
		aw = K
		ax = N
		goto e
	}
	d = bs
	goto Q
R:
	switch d - 2 {
	case 0, 8:
		ar = k
		goto W
	default:
	}
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	O = k
	P = bv & 31
g:
	if P != v {
		goto X
	}
	ar = d
W:
	ay = ar
	goto d
X:
	m.StepsLeft = b - 1
	bx = Fn7947(m, w)
	a = m.M
	b = m.StepsLeft
	Q = bx
	as = O
	goto S
f:
	aq = 1
	l = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(l) <= 5)&(int32(base.Ui32(int32(43))>>(uint(l)%32))&aq) == 0 {
		O = l
		P = d&aq | 20
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[70])))
	O = l
	P = bw
	goto g
T:
	m.StepsLeft = b - 1
	Fn4040(m, u, J, Q, d)
	a = m.M
	b = m.StepsLeft
	at = 1
	bz = m.G1
	if bz == at {
		au = Q
		av = as
		aw = d
		ax = at
		goto e
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	switch n {
	case 0, 2:
	default:
		W = c
		i = e
		B = n
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, _consts[5]))
	x = 0
	bN = m.G0
	R = bN - 16
	if 174 < uint32(e) {
		goto Y
	}
	o = e
Z:
	if o == 0 {
		V = x
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, _consts[69]))
	if uint32(bO) <= uint32(o) {
		V = x
		goto h
	}
	S = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	az = S + 20
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S+16))))
	if bP&1 == 0 {
		goto aa
	}
	T = az
ab:
	aA = int32(uint32(o) >> 9)
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(bR) <= uint32(aA) {
		y = x
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = *(*int32)(unsafe.Add(a, uint32(bS+aA<<2)))
	if U == 0 {
		y = x
		goto i
	}
	aB = U + 20
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(U+16))))
	if bT&1 != 0 {
		goto ac
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bU
ad:
	y = aC + o&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = R + 12
	if y == 0 {
		goto ae
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y+4)))
	V = bV
h:
	aD = V
af:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aD
	z = bM
	A = f + 16
	goto y
Y:
	o = int32(uint32(e) >> 4)
	goto Z
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	T = bQ
	goto ab
ac:
	aC = aB
	goto ad
ae:
	aD = 0
	goto af
z:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16832520, A)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bX = m.G1
	if bX == aE {
		ac = z
		ad = A
		ae = n
		af = aE
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	C = 0
	b0 = m.G0
	X = b0 - 16
	if 174 < uint32(i) {
		goto ag
	}
	p = i
ah:
	if p == 0 {
		ab = C
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[69]))
	if uint32(b1) <= uint32(p) {
		ab = C
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = Y
	aF = Y + 20
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+16))))
	if b2&1 == 0 {
		goto ai
	}
	Z = aF
aj:
	aG = int32(uint32(p) >> 9)
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(b4) <= uint32(aG) {
		D = C
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(b5+aG<<2)))
	if aa == 0 {
		D = C
		goto k
	}
	aH = aa + 20
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+16))))
	if b6&1 != 0 {
		goto ak
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = b7
al:
	D = aI + p&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = X + 12
	if D == 0 {
		goto am
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ab = b8
j:
	aJ = ab
an:
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	goto D
ag:
	p = int32(uint32(i) >> 4)
	goto ah
ai:
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	Z = b3
	goto aj
ak:
	aI = aH
	goto al
am:
	aJ = 0
	goto an
E:
	m.StepsLeft = b - 1
	Fn4008(m, 16980601, 0, f)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		ac = W
		ad = i
		ae = B
		af = 2
		goto a
	}
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	m.G0 = f + 32
	goto I
}
func Fn7847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, O, P, Q, R, S, e, T, U, V, W, X, Y, l, d, c int32
	var r, w, x, Z, aa, ab, ac, ad, ae, af, s, ag, ah, y, z, f int32
	var A, i, ai, aj, B, ak, al, t, am, C, D, g, an, n, ao, ap int32
	var E, aq, o, ar, as, p, at, u, au, F, av, q, G, aw, H, I int32
	var j, ax, J, v, ay, K, L, N, az, aA, aB, aC, aD, aE, h, aF int32
	var aG, aH int32
	k = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	l = l0
	d = l1
	c = l2
	r = l3
	w = k
	x = k
f:
	Z = m.G1
	if Z == 2 {
		goto g
	}
	s = k
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	f = w
	A = k
	i = x
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	B = 0
	if base.B2i32(aj == B)|base.B2i32(s == B) != 0 {
		goto m
	}
	t = l
n:
	am = m.G1
	if am == 0 {
		goto o
	}
	C = f
p:
	D = t
	g = C
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = m.G1
	if an != 0 {
		goto r
	}
	n = i + 12
s:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
	o = n
u:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	u = g
w:
	au = m.G1
	if au == 0 {
		j = u
		goto a
	}
	F = u
x:
	av = m.G1
	if av == 0 {
		goto y
	}
	I = F
z:
	j = I
a:
	ax = m.G1
	if ax != 0 {
		goto A
	}
	J = j - d
B:
	v = J
b:
	ay = m.G1
	if ay == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	l = T
	d = U
	c = V
	r = W
	w = X
	x = Y
	goto f
c:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = N
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = i
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 24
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
	s = af
	goto h
i:
	ah = m.G0
	y = ah - 16
	m.G0 = y
	z = 0
	f = z
	A = base.B2i32(d == z)
	i = y
	goto j
k:
	if A != 0 {
		v = f
		goto b
	}
	if uint32(c) <= uint32(d) {
		v = f
		goto b
	}
	goto l
m:
	m.StepsLeft = b - 1
	ak = Fn7602(m, l)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		K = l
		L = f
		N = 0
		goto c
	}
	t = ak
	goto n
o:
	if t != 0 {
		F = f
		goto x
	}
	C = d
	goto p
r:
	n = D
	goto s
t:
	m.StepsLeft = b - 1
	ap = Fn3611(m, g, c, n, r)
	a = m.M
	b = m.StepsLeft
	E = 1
	aq = m.G1
	if aq == E {
		K = n
		L = g
		N = E
		goto c
	}
	o = ap
	goto u
v:
	if uint32(o-9) < 5 {
		goto d
	}
	if o == 0 {
		goto d
	}
	if o != 32 {
		j = g
		goto a
	}
d:
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = g + as
	at = base.B2i32(uint32(p) < uint32(c))
	if uint32(p) < uint32(c) {
		D = at
		g = p
		goto q
	}
	u = p
	goto w
y:
	q = d
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if G != 0 {
		goto E
	}
F:
	H = q + 1
	if H != c {
		q = H
		goto D
	}
	I = c
	goto z
E:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[72]))))
	if aw == 0 {
		j = q
		goto a
	}
	goto F
A:
	J = j
	goto B
C:
	m.G0 = i + 16
	m.StepsLeft = b
	return v
}
func Fn7982(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ak, al, am, an, ao, h, ap, aq, ar, as, c, r, i, s, at int32
	var au, av, aw, ax, ay, az, j, aA, H, k, aB, aC, aD, aE, aF, f int32
	var aG, aH, aI, aJ, aK, t, u, l, I, J, aL, aM, aN, aO, aP, aQ int32
	var aR, K, aS, aT, v, L, aU, aV, aW, w, x, aX, N, aY, aZ, O int32
	var a0, a1, a2, a3, a4, a5, a6, g, a7, a8, a9, P, ba, d, bb, Q int32
	var bc, R, bd, S, y, e, be, bf, bg, bh, bi, bj, bk, bl, n, bm int32
	var bn, bo, bp, bq, br, bs, bt, T, bu, bv, bw, bx, by, bz, bA, U int32
	var bB, bC, bD, bE, bF, V, W, bG, X, bH, z, bI, A, Y, Z, aa int32
	var ab, ac, ad, ae, af, o, ag, B, bJ, ah, bK, bL, ai, bM, bN, C int32
	var D, E, F, G, bO, bP, bQ, bR, bS, bT, p, bU, bV, bW int32
	var aj int64
	q = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	c = l0
	r = q
	i = 18089000
	s = q
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	j = q
h:
	aA = m.G1
	H = 0
	if base.B2i32(aA == H)|base.B2i32(j == H) != 0 {
		goto i
	}
	d = s
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	y = r
	e = i
l:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	X = y
n:
	bH = m.G1
	if bH == 0 {
		goto o
	}
	z = X
p:
	bI = m.G1
	if bI == 0 {
		goto q
	}
	o = c
	ag = z
	B = e
r:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
	ai = o
t:
	bM = m.G1
	if bM == 0 {
		goto u
	}
b:
	bN = m.G1
	if bN == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = as
	r = aq
	i = ap
	s = ar
	goto f
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = G
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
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
	j = az
	goto h
i:
	k = 0
	aB = m.G1
	if aB == 2 {
		goto w
	}
	t = k
	u = 16
	l = i
	I = k
	J = k
x:
	aL = m.G1
	if aL == 2 {
		goto y
	}
	K = k
z:
	aS = m.G1
	if aS == 0 {
		goto A
	}
	w = I
	x = J
B:
	aX = m.G1
	N = 0
	if base.B2i32(aX == N)|base.B2i32(K == N) != 0 {
		goto C
	}
	O = l
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = m.G1
	if ba == 1 {
		C = c
		D = r
		E = i
		F = s
		G = 0
		goto a
	}
	d = P
	goto j
w:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 20
	aF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = aG
	u = aH
	l = aI
	I = aK
	J = aJ
	goto x
F:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	P = 0
	goto c
y:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	K = aR
	goto z
A:
	aT = m.G0
	v = aT - 16
	m.G0 = v
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	aU = *(*int32)(unsafe.Add(a, uint32(L+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	w = aW
	x = v
	goto B
C:
	m.StepsLeft = b - 1
	aY = Fn4474(m, w, t, u, l)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto F
	}
	O = aY
	goto D
E:
	m.G0 = x + 16
	P = O
	goto c
k:
	Q = d + 20
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	R = bc & 1
	if R != 0 {
		goto G
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = bd
H:
	y = R
	e = S
	goto l
G:
	S = Q
	goto H
m:
	bf = m.G1
	if bf == 2 {
		goto I
	}
	n = d
J:
	bm = m.G1
	bn = m.G1
	if bn == 2 {
		goto K
	}
	T = 0
L:
	if base.B2i32(bm == 0)|base.B2i32(T == 0) != 0 {
		goto M
	}
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = 1
	bG = m.G1
	if bG == W {
		C = c
		D = y
		E = e
		F = d
		G = W
		goto a
	}
	X = V
	goto n
I:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	n = bl
	goto J
P:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + U
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = n
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + U
	V = 0
	goto d
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	T = bt
	goto L
M:
	m.StepsLeft = b - 1
	Fn6630(m, n)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto P
	}
	goto N
O:
	V = n
	goto d
o:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(e))) = aj
	z = base.B2i32(c <= 0)
	goto p
q:
	if z != 0 {
		goto b
	}
	A = 2
	Y = 3
	Z = int32(uint32(c) >> (uint(Y) % 32))
	aa = Z | int32(uint32(int32(uint32(c)>>(uint(A)%32))|c|Z)>>(uint(A)%32))
	ab = 4
	ac = aa | int32(uint32(aa)>>(uint(ab)%32))
	ad = ac | int32(uint32(ac)>>8)
	ae = int32(uint32(ad) >> 16)
	af = (ad|ae)<<(uint(A)%32) + ab
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	o = af << (uint(Y) % 32)
	ag = ae
	B = e + 12
	goto r
s:
	ah = 1
	m.StepsLeft = b - 1
	bK = Fn4475(m, ah, o)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == ah {
		C = o
		D = ag
		E = B
		F = d
		G = 2
		goto a
	}
	ai = bK
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	goto b
v:
	m.StepsLeft = b
	return d
}
func Fn7996(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ak, al, am, an, ao, i, ap, aq, ar, as, c, q, r, s, at int32
	var au, av, aw, ax, ay, az, j, aA, H, k, aB, aC, aD, aE, aF, f int32
	var aG, aH, aI, aJ, aK, t, u, l, I, J, aL, aM, aN, aO, aP, aQ int32
	var aR, K, aS, aT, v, L, aU, aV, aW, w, x, aX, N, aY, aZ, O int32
	var a0, a1, a2, a3, a4, a5, a6, g, a7, a8, a9, P, ba, d, bb, Q int32
	var bc, R, bd, S, y, e, be, bf, bg, bh, bi, bj, bk, bl, n, bm int32
	var bn, bo, bp, bq, br, bs, bt, T, bu, bv, bw, bx, by, bz, bA, U int32
	var bB, bC, bD, bE, bF, V, W, bG, X, bH, z, bI, A, Y, Z, aa int32
	var ab, ac, ad, ae, af, o, ag, B, bJ, ah, bK, bL, ai, bM, bN, C int32
	var D, E, F, G, bO, bP, bQ, bR, bS, bT, p, bU, bV, bW int32
	var aj int64
	h = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	c = l0
	q = h
	r = h
	s = h
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	j = h
h:
	aA = m.G1
	H = 0
	if base.B2i32(aA == H)|base.B2i32(j == H) != 0 {
		goto i
	}
	d = s
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	y = q
	e = r
l:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	X = y
n:
	bH = m.G1
	if bH == 0 {
		goto o
	}
	z = X
p:
	bI = m.G1
	if bI == 0 {
		goto q
	}
	o = c
	ag = z
	B = e
r:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
	ai = o
t:
	bM = m.G1
	if bM == 0 {
		goto u
	}
b:
	bN = m.G1
	if bN == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	c = ap
	q = as
	r = aq
	s = ar
	goto f
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = G
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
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
	j = az
	goto h
i:
	k = 0
	aB = m.G1
	if aB == 2 {
		goto w
	}
	t = k
	u = 16
	l = 18084128
	I = k
	J = k
x:
	aL = m.G1
	if aL == 2 {
		goto y
	}
	K = k
z:
	aS = m.G1
	if aS == 0 {
		goto A
	}
	w = I
	x = J
B:
	aX = m.G1
	N = 0
	if base.B2i32(aX == N)|base.B2i32(K == N) != 0 {
		goto C
	}
	O = l
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = m.G1
	if ba == 1 {
		C = c
		D = q
		E = r
		F = s
		G = 0
		goto a
	}
	d = P
	goto j
w:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 20
	aF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = aG
	u = aH
	l = aI
	I = aK
	J = aJ
	goto x
F:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	P = 0
	goto c
y:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	K = aR
	goto z
A:
	aT = m.G0
	v = aT - 16
	m.G0 = v
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	aU = *(*int32)(unsafe.Add(a, uint32(L+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	w = aW
	x = v
	goto B
C:
	m.StepsLeft = b - 1
	aY = Fn4474(m, w, t, u, l)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto F
	}
	O = aY
	goto D
E:
	m.G0 = x + 16
	P = O
	goto c
k:
	Q = d + 20
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	R = bc & 1
	if R != 0 {
		goto G
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = bd
H:
	y = R
	e = S
	goto l
G:
	S = Q
	goto H
m:
	bf = m.G1
	if bf == 2 {
		goto I
	}
	n = d
J:
	bm = m.G1
	bn = m.G1
	if bn == 2 {
		goto K
	}
	T = 0
L:
	if base.B2i32(bm == 0)|base.B2i32(T == 0) != 0 {
		goto M
	}
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = 1
	bG = m.G1
	if bG == W {
		C = c
		D = y
		E = e
		F = d
		G = W
		goto a
	}
	X = V
	goto n
I:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	n = bl
	goto J
P:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + U
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = n
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + U
	V = 0
	goto d
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	T = bt
	goto L
M:
	m.StepsLeft = b - 1
	Fn6630(m, n)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto P
	}
	goto N
O:
	V = n
	goto d
o:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(e))) = aj
	z = base.B2i32(c <= 0)
	goto p
q:
	if z != 0 {
		goto b
	}
	A = 2
	Y = 3
	Z = int32(uint32(c) >> (uint(Y) % 32))
	aa = Z | int32(uint32(int32(uint32(c)>>(uint(A)%32))|c|Z)>>(uint(A)%32))
	ab = 4
	ac = aa | int32(uint32(aa)>>(uint(ab)%32))
	ad = ac | int32(uint32(ac)>>8)
	ae = int32(uint32(ad) >> 16)
	af = (ad|ae)<<(uint(A)%32) + ab
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	o = af << (uint(Y) % 32)
	ag = ae
	B = e + 12
	goto r
s:
	ah = 1
	m.StepsLeft = b - 1
	bK = Fn4475(m, ah, o)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == ah {
		C = o
		D = ag
		E = B
		F = d
		G = 2
		goto a
	}
	ai = bK
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	goto b
v:
	m.StepsLeft = b
	return d
}
func Fn8063(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, N, O, P, Q, R, g, S, T, U, V, W, d, c, h, F int32
	var i, X, Y, Z, aa, ab, ac, ad, o, ae, af, t, u, e, ag, ah int32
	var G, H, I, j, k, ai, v, J, aj, K, ak, al, am, L, an, w int32
	var p, x, ao, y, ap, aq, z, ar, q, l, r, s, as, at, au, A int32
	var B, C, D, E, av, aw, ax, ay, az, aA, n, aB, aC, aD int32
	f = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	d = l0
	c = l1
	h = f
	F = f
	i = f
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	o = f
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	u = f
	e = F
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	I = u
	j = h
	k = i
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	K = 0
	if base.B2i32(aj == K)|base.B2i32(o == K) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	p = d
	x = c
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	z = x
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	q = p
	l = z
	r = j
	s = k
a:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
w:
	au = m.G1
	if au == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	d = S
	c = T
	h = W
	F = U
	i = V
	goto d
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = E
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = C
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 20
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
	o = ad
	goto f
g:
	af = m.G0
	t = af - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	u = base.B2i32(c == 0)
	e = t
	goto h
i:
	if u != 0 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	if c&3 != 0 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16)))
	H = G & -2
	I = H
	j = H
	k = G
	goto j
k:
	v = I
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 18084512 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if J != 0 {
		v = J
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, j, 18084512)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		A = d
		B = c
		C = j
		D = k
		E = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = c + 20
	if k&1 == 0 {
		goto z
	}
	w = L
A:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	p = e + 4
	x = w
	goto r
z:
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	w = an
	goto A
s:
	y = 1
	m.StepsLeft = b - 1
	ap = Fn8019(m, p, y)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == y {
		A = p
		B = x
		C = j
		D = k
		E = y
		goto b
	}
	z = ap
	goto t
u:
	m.G0 = e + 16
	m.StepsLeft = b
	return z
v:
	m.StepsLeft = b - 1
	Fn4020(m, l, 16782526)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		A = q
		B = l
		C = r
		D = s
		E = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8064(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, O, P, Q, R, S, g, T, U, V, W, H, c, h, i, X int32
	var Y, Z, aa, ab, ac, ad, n, ae, e, af, ag, ah, I, J, w, j int32
	var o, ai, p, x, y, aj, K, ak, al, L, am, N, an, d, z, q int32
	var A, ao, B, ap, aq, r, s, t, ar, as, at, C, D, E, F, au int32
	var av, aw, ax, ay, az, k, aA, aB, aC int32
	var aD, l, aE, f, aF, u, G int64
	v = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	H = l0
	c = l1
	h = v
	i = v
	l = 0
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	n = v
f:
	ae = m.G1
	if ae != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	w = e
	j = h
	o = i
	f = l
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	y = w
l:
	aj = m.G1
	K = 0
	if base.B2i32(aj == K)|base.B2i32(n == K) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
	L = y
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	q = L
	A = o
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	r = q
	s = j
	t = A
	u = f
a:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	at = m.G1
	if at == 0 {
		goto x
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
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = T
	c = U
	h = W
	i = V
	l = aD
	goto d
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = F
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = D
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 24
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
	n = ad
	goto f
g:
	e = H
	goto h
i:
	if e != 0 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	if c&3 != 0 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[42]))
	aE = *(*int64)(unsafe.Add(a, uint32(ah+192)))
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	J = I & -2
	w = J
	j = J
	o = I
	f = aE
	goto j
k:
	p = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 18085344 {
		L = p
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if x != 0 {
		p = x
		goto y
	}
	y = x
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, j, 18085344)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		C = y
		D = j
		E = o
		G = f
		F = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	N = c + 20
	if o&1 == 0 {
		goto z
	}
	d = N
A:
	z = d + 8
	aF = *(*int64)(unsafe.Add(a, uint32(z)))
	if f != aF {
		goto B
	}
C:
	q = d
	A = z
	goto r
z:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	d = an
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto C
s:
	B = 1
	m.StepsLeft = b - 1
	Fn8044(m, q, B)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == B {
		C = q
		D = j
		E = A
		G = f
		F = B
		goto b
	}
	goto t
u:
	m.StepsLeft = b
	return c
v:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16831364)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		C = r
		D = s
		E = t
		G = u
		F = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8065(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, O, P, Q, R, S, g, T, U, V, W, G, c, h, i, X int32
	var Y, Z, aa, ab, ac, ad, n, ae, e, af, ag, ah, H, I, w, j int32
	var o, ai, p, x, y, aj, J, ak, al, K, am, L, an, d, z, q int32
	var A, ao, N, ap, aq, r, s, t, ar, as, at, B, C, D, E, au int32
	var av, aw, ax, ay, az, k, aA, aB, aC int32
	var aD, l, aE, f, aF, u, F int64
	v = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	G = l0
	c = l1
	h = v
	i = v
	l = 0
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	n = v
f:
	ae = m.G1
	if ae != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	w = e
	j = h
	o = i
	f = l
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	y = w
l:
	aj = m.G1
	J = 0
	if base.B2i32(aj == J)|base.B2i32(n == J) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
	K = y
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	q = K
	A = o
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	r = q
	s = j
	t = A
	u = f
a:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	at = m.G1
	if at == 0 {
		goto x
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
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = T
	c = U
	h = W
	i = V
	l = aD
	goto d
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = E
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = C
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 24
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
	n = ad
	goto f
g:
	e = G
	goto h
i:
	if e != 0 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	if c&3 != 0 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		r = e
		s = h
		t = i
		u = l
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[42]))
	aE = *(*int64)(unsafe.Add(a, uint32(ah+192)))
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	w = I
	j = I
	o = H
	f = aE
	goto j
k:
	p = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 18085344 {
		K = p
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if x != 0 {
		p = x
		goto y
	}
	y = x
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, j, 18085344)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		B = y
		C = j
		D = o
		F = f
		E = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = c + 20
	if o&1 == 0 {
		goto z
	}
	d = L
A:
	z = d + 8
	aF = *(*int64)(unsafe.Add(a, uint32(z)))
	if f != aF {
		goto B
	}
C:
	q = d
	A = z
	goto r
z:
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	d = an
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto C
s:
	m.StepsLeft = b - 1
	Fn8044(m, q, 2147483647)
	a = m.M
	b = m.StepsLeft
	N = 1
	ap = m.G1
	if ap == N {
		B = q
		C = j
		D = A
		F = f
		E = N
		goto b
	}
	goto t
u:
	m.StepsLeft = b
	return c
v:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16831364)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		B = r
		C = s
		D = t
		F = u
		E = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8073(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, L, N, O, P, Q, g, R, S, T, U, V, d, c, h, D int32
	var i, W, X, Y, Z, aa, ab, ac, o, ad, ae, t, u, e, af, ag int32
	var E, F, G, j, k, ah, v, H, ai, I, aj, ak, al, J, am, w int32
	var p, x, an, K, ao, ap, q, l, r, s, aq, ar, as, y, z, A int32
	var B, C, at, au, av, aw, ax, ay, n, az, aA, aB int32
	var aC int64
	f = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	d = l0
	c = l1
	h = f
	D = f
	i = f
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	o = f
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	u = f
	e = D
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	G = u
	j = h
	k = i
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
l:
	ai = m.G1
	I = 0
	if base.B2i32(ai == I)|base.B2i32(o == I) != 0 {
		goto m
	}
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	p = d
	x = c
r:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	q = p
	l = x
	r = j
	s = k
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(o == 2) != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = R
	c = S
	h = V
	D = T
	i = U
	goto d
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = C
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = A
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
	m.StepsLeft = b
	return 0
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	o = ac
	goto f
g:
	ae = m.G0
	t = ae - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	u = base.B2i32(c == 0)
	e = t
	goto h
i:
	if u != 0 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	if c&3 != 0 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	G = F
	j = F
	k = E
	goto j
k:
	v = G
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 18085408 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if H != 0 {
		v = H
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, j, 18085408)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		y = d
		z = c
		A = j
		B = k
		C = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	J = c + 20
	if k&1 == 0 {
		goto z
	}
	w = J
A:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	aC = *(*int64)(unsafe.Add(a, uint32(d+32)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aC
	p = e + 8
	x = w
	goto r
z:
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	w = am
	goto A
s:
	m.StepsLeft = b - 1
	Fn8070(m, p)
	a = m.M
	b = m.StepsLeft
	K = 1
	ao = m.G1
	if ao == K {
		y = p
		z = x
		A = j
		B = k
		C = K
		goto b
	}
	goto t
u:
	m.G0 = e + 32
	m.StepsLeft = b
	return 2
v:
	m.StepsLeft = b - 1
	Fn4020(m, l, 16820694)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		y = q
		z = l
		A = r
		B = s
		C = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8074(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, L, N, O, P, Q, g, R, S, T, U, V, d, c, h, D int32
	var i, W, X, Y, Z, aa, ab, ac, o, ad, ae, t, u, e, af, ag int32
	var E, F, G, j, k, ah, v, H, ai, I, aj, ak, al, J, am, w int32
	var p, x, an, K, ao, ap, q, l, r, s, aq, ar, as, y, z, A int32
	var B, C, at, au, av, aw, ax, ay, n, az, aA, aB int32
	var aC int64
	f = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	d = l0
	c = l1
	h = f
	D = f
	i = f
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	o = f
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	u = f
	e = D
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	G = u
	j = h
	k = i
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
l:
	ai = m.G1
	I = 0
	if base.B2i32(ai == I)|base.B2i32(o == I) != 0 {
		goto m
	}
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	p = d
	x = c
r:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	q = p
	l = x
	r = j
	s = k
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(o == 2) != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = R
	c = S
	h = V
	D = T
	i = U
	goto d
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = C
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = A
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
	m.StepsLeft = b
	return 0
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	o = ac
	goto f
g:
	ae = m.G0
	t = ae - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	u = base.B2i32(c == 0)
	e = t
	goto h
i:
	if u != 0 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	if c&3 != 0 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		q = d
		l = c
		r = h
		s = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	G = F
	j = F
	k = E
	goto j
k:
	v = G
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 18085408 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if H != 0 {
		v = H
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, j, 18085408)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		y = d
		z = c
		A = j
		B = k
		C = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	J = c + 20
	if k&1 == 0 {
		goto z
	}
	w = J
A:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	aC = *(*int64)(unsafe.Add(a, uint32(d+32)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aC
	p = e + 8
	x = w
	goto r
z:
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	w = am
	goto A
s:
	m.StepsLeft = b - 1
	Fn8075(m, p)
	a = m.M
	b = m.StepsLeft
	K = 1
	ao = m.G1
	if ao == K {
		y = p
		z = x
		A = j
		B = k
		C = K
		goto b
	}
	goto t
u:
	m.G0 = e + 32
	m.StepsLeft = b
	return 2
v:
	m.StepsLeft = b - 1
	Fn4020(m, l, 16820694)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		y = q
		z = l
		A = r
		B = s
		C = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8090(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, T, U, V, W, X, e, Y, Z, aa, ab, ac, j, y, k, z int32
	var l, ad, ae, af, ag, ah, ai, aj, A, ak, al, n, B, C, o, f int32
	var D, am, p, q, r, an, s, E, i, F, ao, G, t, H, ap, I int32
	var J, g, u, v, w, aq, K, ar, as, at, au, av, L, aw, ax, b int32
	var N, ay, az, x, aA, aB, aC, aD, aE, aF, aG, aH, O, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, P, aR, aS, aT, aU, aV, aW, aX, Q, R int32
	var aY, aZ, a0, S, a1, a2, a3, a4, a5, a6, a7, a8, h, a9, ba, bb int32
	d = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	j = l0
	y = d
	k = d
	z = d
	l = d
f:
	ad = m.G1
	if ad == 2 {
		goto g
	}
	A = d
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	s = y
	E = k
	i = z
	F = l
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	g = j
	u = s
	v = E
	w = F
l:
	aq = m.G1
	K = 0
	if base.B2i32(aq == K)|base.B2i32(A == K) != 0 {
		goto m
	}
n:
	aV = m.G1
	if aV == 0 {
		goto o
	}
a:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
q:
	m.StepsLeft = c
	return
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
	j = Y
	y = Z
	k = ac
	z = aa
	l = ab
	goto f
r:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
	m.StepsLeft = c
	return
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	A = aj
	goto h
i:
	al = m.G0
	n = al - 16
	m.G0 = n
	B = *(*int32)(unsafe.Add(a, _consts[40]))
	if B != 0 {
		p = B
		q = k
		r = l
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = C
	o = 0
	f = *(*int32)(unsafe.Add(a, uint32(C+28)))
	D = base.B2i32(f == o)
	if f == o {
		p = o
		q = f
		r = D
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(f+12)))
	p = am
	q = f
	r = D
c:
	an = *(*int32)(unsafe.Add(a, uint32(p+168)))
	s = base.B2i32(an == 1)
	E = q
	i = n
	F = r
	goto j
k:
	if s != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	t = *(*int32)(unsafe.Add(a, uint32(G+28)))
	H = t + 164
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(ap) < uint32(j) {
		goto a
	}
	I = t + 24
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[73]))) = 0
	g = I
	u = t
	v = H
	w = J + 112
	goto l
m:
	ar = m.G1
	if ar == 2 {
		goto s
	}
	b = w
	N = 0
t:
	ay = m.G0
	az = m.G1
	if az != 0 {
		goto u
	}
	x = ay
v:
	aA = m.G1
	aB = m.G1
	if aB == 2 {
		goto w
	}
	O = 0
x:
	if base.B2i32(aA == 0)|base.B2i32(O == 0) != 0 {
		goto y
	}
z:
	aK = m.G1
	if aK == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = m.G1
	if aU == 1 {
		goto r
	}
	goto n
B:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(P))) = b
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = x
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 8
	goto d
s:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 8
	av = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	ax = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b = aw
	N = ax
	goto t
u:
	x = N
	goto v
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
y:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	switch aI {
	case 0:
		goto C
	case 1:
		goto D
	default:
	case 3:
		goto E
	}
	m.StepsLeft = c - 1
	Fn9753(m, 16982940, 16908789, 108, 16851700)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aJ = m.G1
	if aJ == 1 {
		goto B
	}
	goto z
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = b
	*(*int32)(unsafe.Add(a, uint32(b+4))) = b + 24584
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[78])) = b
	m.StepsLeft = c - 1
	Fn9862(m, b)
	a = m.M
	c = m.StepsLeft
	goto b
E:
	m.StepsLeft = c - 1
	Fn9863(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = 2
	*(*int32)(unsafe.Add(a, _consts[76])) = 0
	goto b
D:
	m.StepsLeft = c - 1
	Fn9863(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = 2
	*(*int32)(unsafe.Add(a, _consts[76])) = 0
	goto b
A:
	m.G0 = x
	goto d
o:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = m.G0
	*(*int32)(unsafe.Add(a, uint32(aW+104))) = aX - 4
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(u+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(R+228))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(R+244)))
	if aZ == Q {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	S = a0 + 16
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = a1 | 4
	goto a
p:
	m.G0 = i + 16
	goto q
}
func Fn8277(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aT, aU, aV, aW, aX, y, aY, aZ, a0, z, ai, P, a1, a2, a3 int32
	var a4, a5, a6, a7, i, a8, a9, aj, c, ba, ak, j, bb, bc, bd, be int32
	var bf, k, bg, bh, bi, bj, bk, d, l, n, al, am, bl, bm, bn, bo int32
	var bp, bq, br, A, bs, bt, an, h, o, bu, bv, ao, ap, Q, p, q int32
	var bw, B, R, S, bx, aq, by, bz, ar, bA, as, bB, C, bC, r, s int32
	var t, bD, at, bE, bF, au, av, aw, bG, bH, bI, T, bJ, bK, bL, U int32
	var V, W, X, bM, bN, bO, bP, bQ, bR, u, bS, bT, bU, ax, bV, Y int32
	var bW, D, v, bX, ay, bY, bZ, E, b0, az, aA, Z, b1, aB, b2, b3 int32
	var b4, b5, b6, aa, b7, aC, b8, b9, ca, cb, cc, cd, ce, aD, cf, aE int32
	var cg, F, ch, aF, aG, ci, cj, e, ck, aH, aI, aJ, cl, aK, cm, cn int32
	var co, cp, cq, cr, cs, ab, ct, cu, cv, ac, cw, ad, cx, aL, cy, aM int32
	var w, cz, cA, cB, aN, cC, G, H, I, cD, cE, cF, cG, cH, cI, J int32
	var cJ, cK, cL int32
	var cM, ae, aO, aP, af, aQ, K, L, x, cN, cO, g, aR, aS, f, ag int64
	var ah, N int64
	O = 0
	aT = m.G1
	if aT == 2 {
		goto g
	}
	z = l0
	ai = O
	P = O
	ae = 0
h:
	a1 = m.G1
	if a1 == 2 {
		goto i
	}
	i = O
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	c = ai
l:
	ba = m.G1
	ak = 0
	if base.B2i32(ba == ak)|base.B2i32(i == ak) != 0 {
		goto m
	}
	Y = z
n:
	bW = m.G1
	if bW == 0 {
		goto o
	}
	D = Y
	v = P
	af = ae
p:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	E = D
	K = af
t:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
	Z = E
	x = K
v:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	ad = Z
x:
	cx = m.G1
	if cx == 0 {
		w = ad
		ah = x
		goto e
	}
	aL = ad
	ag = x
y:
	cy = m.G1
	if cy != 0 {
		goto z
	}
	aM = base.I32_wrap_i64(ag)
A:
	w = aM
	ah = ag
e:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	aN = w
C:
	cC = m.G1
	if cC == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	cM = *(*int64)(unsafe.Add(a, uint32(y)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = aY
	ai = a0
	P = aZ
	ae = cM
	goto h
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = I
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(J))) = G
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = H
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
	m.StepsLeft = b
	return 0
i:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	i = a7
	goto j
k:
	a9 = m.G0
	aj = a9 - 32
	m.G0 = aj
	c = aj
	goto l
m:
	j = 0
	bb = m.G1
	if bb == 2 {
		goto E
	}
	d = z
	l = j
	n = j
	al = j
	am = j
F:
	bl = m.G1
	if bl == 2 {
		goto G
	}
	A = j
H:
	bs = m.G1
	if bs == 0 {
		goto I
	}
	h = al
	o = am
J:
	bu = m.G1
	if bu == 0 {
		goto K
	}
	Q = l
	p = n
	q = h
L:
	bw = m.G1
	if bw == 0 {
		goto M
	}
	S = Q
N:
	bx = m.G1
	aq = 0
	if base.B2i32(bx == aq)|base.B2i32(A == aq) != 0 {
		goto O
	}
P:
	bz = m.G1
	if bz == 0 {
		goto Q
	}
	ar = S
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	r = ar
	s = p
	t = q
b:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(A == 1) != 0 {
		goto T
	}
U:
	bF = m.G1
	if bF == 0 {
		goto V
	}
	au = r
	av = s
	aw = t
W:
	bG = m.G1
	if bG == 0 {
		goto X
	}
	T = au
Y:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(A == 2) != 0 {
		goto Z
	}
aa:
	bL = m.G1
	if bL == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bV = m.G1
	if bV == 1 {
		G = z
		H = P
		N = ae
		I = 0
		goto a
	}
	Y = ax
	goto n
E:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d = bg
	l = bh
	n = bk
	al = bi
	am = bj
	goto F
c:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = X
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = V
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 20
	ax = 0
	goto f
G:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	A = br
	goto H
I:
	bt = m.G0
	an = bt - 16
	m.G0 = an
	h = base.B2i32(d == 0)
	o = an
	goto J
K:
	if h != 0 {
		r = l
		s = n
		t = h
		goto b
	}
	if d&3 != 0 {
		r = l
		s = n
		t = h
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if bv&31 != 12 {
		r = l
		s = n
		t = h
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ap = ao & -2
	Q = ap
	p = ao
	q = ap
	goto L
M:
	B = Q
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 18085776 {
		ar = B
		goto R
	}
	R = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if R != 0 {
		B = R
		goto ac
	}
	S = R
	goto N
O:
	m.StepsLeft = b - 1
	Fn4019(m, q, 18085776)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		U = S
		V = p
		W = q
		X = 0
		goto c
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	as = d + 20
	if p&1 == 0 {
		goto ad
	}
	C = as
ae:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(C+28))))
	if bC&14336 == 6144 {
		au = C
		av = p
		aw = q
		goto W
	}
	m.G0 = o + 16
	ax = C
	goto f
ad:
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	C = bB
	goto ae
T:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16877298)
	a = m.M
	b = m.StepsLeft
	at = 1
	bE = m.G1
	if bE == at {
		U = r
		V = s
		W = t
		X = at
		goto c
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bH = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	bI = Fn6057(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	T = bH
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16996176, o)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		U = T
		V = av
		W = aw
		X = 2
		goto c
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aO = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(c))) = aO
	D = c + 24
	v = c + 8
	af = aP
	goto p
q:
	m.StepsLeft = b - 1
	Fn8296(m, D, v, c)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bY = m.G1
	if bY == ay {
		G = D
		H = v
		N = af
		I = ay
		goto a
	}
	goto r
s:
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	E = base.B2i32(aQ&1 == 0)
	K = aQ
	goto t
u:
	if E != 0 {
		aL = E
		ag = K
		goto y
	}
	L = K >> 1
	az = base.B2i32(2147483647 < uint64(L+1073741824))
	if az != 0 {
		Z = az
		x = L
		goto v
	}
	aA = 1
	w = base.I32_wrap_i64(L)<<(uint(aA)%32) | aA
	ah = L
	goto e
w:
	aB = 0
	b2 = m.G1
	if b2 == 2 {
		goto af
	}
	g = x
	aC = aB
	aR = 0
ag:
	b8 = m.G1
	if b8 == 2 {
		goto ah
	}
	aD = aB
ai:
	cf = m.G1
	if cf == 0 {
		goto aj
	}
	F = aC
	f = aR
ak:
	ch = m.G1
	aF = 0
	if base.B2i32(ch == aF)|base.B2i32(aD == aF) != 0 {
		goto al
	}
	e = F
am:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cw = m.G1
	if cw == 1 {
		G = Z
		H = v
		N = x
		I = 2
		goto a
	}
	ad = ac
	goto x
af:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(b6)))
	cN = *(*int64)(unsafe.Add(a, uint32(aa)))
	cO = *(*int64)(unsafe.Add(a, uint32(aa)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	g = cN
	aC = b7
	aR = cO
	goto ag
ao:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = g
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(ab)+12)) = f
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 20
	ac = 0
	goto d
ah:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aD = ce
	goto ai
aj:
	if !(uint64(g+1073741824) <= 2147483647) {
		aS = g >> 63
		cg = *(*int32)(unsafe.Add(a, _consts[23]))
		F = cg
		f = aS ^ g - aS
		goto ak
	}
	aE = 1
	ac = base.I32_wrap_i64(g)<<(uint(aE)%32) | aE
	goto d
al:
	aG = 1
	m.StepsLeft = b - 1
	ci = Fn3252(m, F, 2, aG)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == aG {
		goto ao
	}
	e = ci
	goto am
an:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH&16384 != 0 {
		goto ap
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(cl))) = f
	if 4294967296 <= uint64(f) {
		goto aq
	}
	aK = base.B2i32(base.I32_wrap_i64(f) != 0)
ar:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aK
as:
	if g < 0 {
		goto at
	}
au:
	ac = e
	goto d
ap:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = f
	if base.I32_wrap_i64(f) != 0 {
		goto av
	}
	aI = 0
aw:
	if 4294967296 <= uint64(f) {
		goto ax
	}
	aJ = aI
ay:
	*(*int32)(unsafe.Add(a, uint32(e))) = aH&-16744449 | aJ
	goto as
av:
	aI = 32768
	goto aw
ax:
	aJ = 65536
	goto ay
aq:
	aK = 2
	goto ar
at:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cm & -8193
	goto au
z:
	aM = aL
	goto A
B:
	m.StepsLeft = b - 1
	cA = Fn6098(m, w)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		G = w
		H = v
		N = ah
		I = 3
		goto a
	}
	aN = cA
	goto C
D:
	m.G0 = c + 32
	m.StepsLeft = b
	return aN
}
func Fn8380(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ab, ac, ad, ae, af, v, ag, ah, ai, c, h, E, aj, ak, al int32
	var am, an, ao, ap, i, aq, d, ar, as, F, G, H, e, f, at, w int32
	var I, au, J, av, aw, ax, K, ay, o, L, p, az, N, aA, aB, aC int32
	var aD, aE, O, aF, aG, q, P, aH, aI, aJ, aK, aL, aM, aN, Q, aO int32
	var aP, R, j, aQ, aR, x, S, aS, y, T, z, aT, U, aU, aV, A int32
	var aW, aX, aY, aZ, a0, a1, a2, V, a3, a4, a5, W, X, a6, B, a7 int32
	var g, k, l, a8, a9, ba, Y, Z, aa, bb, bc, C, bd, be, bf, r int32
	var s, t, u, bg, bh, bi, bj, bk, bl, D, bm, bn, bo int32
	n = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	c = l0
	h = n
	E = n
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	i = n
h:
	aq = m.G1
	if aq != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	H = n
	e = h
	f = d
l:
	at = m.G1
	if at == 0 {
		goto m
	}
n:
	au = m.G1
	J = 0
	if base.B2i32(au == J)|base.B2i32(i == J) != 0 {
		goto o
	}
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	p = c
t:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	B = p
v:
	a7 = m.G1
	if a7 == 0 {
		goto w
	}
	g = B
	k = e
	l = f
b:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	ba = m.G1
	if ba == 0 {
		goto z
	}
	Y = g
	Z = k
	aa = l
A:
	bb = m.G1
	if bb == 0 {
		goto B
	}
	C = Y
C:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
E:
	bf = m.G1
	if bf == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c = ag
	h = ai
	E = ah
	goto f
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = u
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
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
	i = ap
	goto h
i:
	d = E
	goto j
k:
	if d != 0 {
		g = c
		k = h
		l = d
		goto b
	}
	if c&3 != 0 {
		g = c
		k = h
		l = d
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as&31 != 12 {
		g = c
		k = h
		l = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = F & -2
	H = G
	e = F
	f = G
	goto l
m:
	w = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 18087952 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if I != 0 {
		w = I
		goto G
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, f, 18087952)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		r = c
		s = e
		t = f
		u = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	K = c + 20
	if e&1 == 0 {
		goto H
	}
	o = K
I:
	if o == 0 {
		Y = o
		Z = e
		aa = f
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(o+100)))
	if L == 0 {
		goto J
	}
	p = L
	goto t
H:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	o = ay
	goto I
J:
	m.StepsLeft = b
	return 2
u:
	N = 0
	aA = m.G1
	if aA == 2 {
		goto K
	}
	q = p
	P = N
L:
	aH = m.G1
	if aH == 2 {
		goto M
	}
	Q = N
N:
	aO = m.G1
	if aO == 0 {
		goto O
	}
	j = P
P:
	aQ = m.G1
	if aQ == 0 {
		goto Q
	}
	z = q
R:
	aT = m.G1
	U = 0
	if base.B2i32(aT == U)|base.B2i32(Q == U) != 0 {
		goto S
	}
T:
	aV = m.G1
	if aV == 0 {
		goto U
	}
	A = z
c:
	aW = m.G1
	if aW == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = 1
	a6 = m.G1
	if a6 == X {
		r = p
		s = e
		t = f
		u = X
		goto a
	}
	B = W
	goto v
K:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 8
	aE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	aG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q = aF
	P = aG
	goto L
W:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = j
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	W = 0
	goto d
M:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	Q = aN
	goto N
O:
	aP = m.G0
	R = aP - 16
	m.G0 = R
	j = R
	goto P
Q:
	if q == 0 {
		goto X
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q+68)))
	x = aR & 16777215
	S = base.B2i32(255 < uint32(x))
	if S == 0 {
		goto Y
	}
	T = S
Z:
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	z = T
	goto R
X:
	A = 2
	goto c
Y:
	aS = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	y = Fn3087(m, aS, x)
	a = m.M
	b = m.StepsLeft
	if y != 2 {
		A = y
		goto c
	}
	T = y
	goto Z
S:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, j)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto W
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.G0 = j + 16
	W = A
	goto d
w:
	m.StepsLeft = b
	return B
x:
	m.StepsLeft = b - 1
	Fn4020(m, g, 16783904)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		r = g
		s = k
		t = l
		u = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	C = bc
	goto C
D:
	m.StepsLeft = b - 1
	Fn3993(m, C, 16826287, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		r = C
		s = Z
		t = aa
		u = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8381(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ab, ac, ad, ae, af, v, ag, ah, ai, c, h, E, aj, ak, al int32
	var am, an, ao, ap, i, aq, d, ar, as, F, G, H, e, f, at, w int32
	var I, au, J, av, aw, ax, K, ay, o, L, p, az, N, aA, aB, aC int32
	var aD, aE, O, aF, aG, q, P, aH, aI, aJ, aK, aL, aM, aN, Q, aO int32
	var aP, R, j, aQ, aR, x, S, aS, y, T, z, aT, U, aU, aV, A int32
	var aW, aX, aY, aZ, a0, a1, a2, V, a3, a4, a5, W, X, a6, B, a7 int32
	var g, k, l, a8, a9, ba, Y, Z, aa, bb, bc, C, bd, be, bf, r int32
	var s, t, u, bg, bh, bi, bj, bk, bl, D, bm, bn, bo int32
	n = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	c = l0
	h = n
	E = n
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	i = n
h:
	aq = m.G1
	if aq != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	H = n
	e = h
	f = d
l:
	at = m.G1
	if at == 0 {
		goto m
	}
n:
	au = m.G1
	J = 0
	if base.B2i32(au == J)|base.B2i32(i == J) != 0 {
		goto o
	}
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	p = c
t:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	B = p
v:
	a7 = m.G1
	if a7 == 0 {
		goto w
	}
	g = B
	k = e
	l = f
b:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	ba = m.G1
	if ba == 0 {
		goto z
	}
	Y = g
	Z = k
	aa = l
A:
	bb = m.G1
	if bb == 0 {
		goto B
	}
	C = Y
C:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
E:
	bf = m.G1
	if bf == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c = ag
	h = ai
	E = ah
	goto f
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = u
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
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
	i = ap
	goto h
i:
	d = E
	goto j
k:
	if d != 0 {
		g = c
		k = h
		l = d
		goto b
	}
	if c&3 != 0 {
		g = c
		k = h
		l = d
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as&31 != 12 {
		g = c
		k = h
		l = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = F & -2
	H = G
	e = F
	f = G
	goto l
m:
	w = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 18087952 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if I != 0 {
		w = I
		goto G
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, f, 18087952)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		r = c
		s = e
		t = f
		u = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	K = c + 20
	if e&1 == 0 {
		goto H
	}
	o = K
I:
	if o == 0 {
		Y = o
		Z = e
		aa = f
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(o+104)))
	if L == 0 {
		goto J
	}
	p = L
	goto t
H:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	o = ay
	goto I
J:
	m.StepsLeft = b
	return 2
u:
	N = 0
	aA = m.G1
	if aA == 2 {
		goto K
	}
	q = p
	P = N
L:
	aH = m.G1
	if aH == 2 {
		goto M
	}
	Q = N
N:
	aO = m.G1
	if aO == 0 {
		goto O
	}
	j = P
P:
	aQ = m.G1
	if aQ == 0 {
		goto Q
	}
	z = q
R:
	aT = m.G1
	U = 0
	if base.B2i32(aT == U)|base.B2i32(Q == U) != 0 {
		goto S
	}
T:
	aV = m.G1
	if aV == 0 {
		goto U
	}
	A = z
c:
	aW = m.G1
	if aW == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = 1
	a6 = m.G1
	if a6 == X {
		r = p
		s = e
		t = f
		u = X
		goto a
	}
	B = W
	goto v
K:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 8
	aE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	aG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q = aF
	P = aG
	goto L
W:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = j
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	W = 0
	goto d
M:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	Q = aN
	goto N
O:
	aP = m.G0
	R = aP - 16
	m.G0 = R
	j = R
	goto P
Q:
	if q == 0 {
		goto X
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q+68)))
	x = aR & 16777215
	S = base.B2i32(255 < uint32(x))
	if S == 0 {
		goto Y
	}
	T = S
Z:
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	z = T
	goto R
X:
	A = 2
	goto c
Y:
	aS = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	y = Fn3087(m, aS, x)
	a = m.M
	b = m.StepsLeft
	if y != 2 {
		A = y
		goto c
	}
	T = y
	goto Z
S:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, j)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto W
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.G0 = j + 16
	W = A
	goto d
w:
	m.StepsLeft = b
	return B
x:
	m.StepsLeft = b - 1
	Fn4020(m, g, 16783904)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		r = g
		s = k
		t = l
		u = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	C = bc
	goto C
D:
	m.StepsLeft = b - 1
	Fn3993(m, C, 16826287, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		r = C
		s = Z
		t = aa
		u = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, T, U, V, W, X, d, Y, Z, aa, ab, ac, ad, ae, c, k int32
	var l, v, D, E, w, af, ag, ah, ai, aj, ak, al, n, am, an, F int32
	var f, o, ao, G, ap, aq, p, ar, q, as, r, at, H, I, au, J int32
	var K, j, s, av, L, x, aw, N, y, O, ax, ay, t, u, az, aA int32
	var P, aB, Q, g, h, aC, aD, aE, aF, aG, R, S, aH, z, A, B int32
	var C, aI, aJ, aK, aL, aM, aN, e, aO, aP, aQ int32
	i = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	c = l0
	k = l1
	l = l2
	v = i
	D = i
	E = i
	w = i
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	n = i
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	f = D
	o = E
j:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(n == G) != 0 {
		goto k
	}
	p = v
l:
	ar = m.G1
	if ar != 0 {
		goto m
	}
	q = base.B2i32(p != 2)
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	r = p
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	t = r
	u = f
r:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	Q = u
t:
	g = t
	h = Q
a:
	aC = m.G1
	if aC == 0 {
		goto u
	}
v:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	R = g
x:
	S = R
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 28
	X = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = Y
	k = ae
	l = Z
	v = aa
	D = ab
	E = ac
	w = ad
	goto f
c:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = C
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 28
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
	n = al
	goto h
i:
	an = m.G0
	F = an - 16
	m.G0 = F
	f = 2
	o = F
	goto j
k:
	m.StepsLeft = b - 1
	ap = Fn8424(m, c, k)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		z = v
		A = f
		B = w
		C = 0
		goto c
	}
	p = ap
	goto l
m:
	q = w
	goto n
o:
	if q != 0 {
		S = p
		goto y
	}
	r = base.B2i32(c == 0)
	goto p
q:
	if r != 0 {
		g = r
		h = f
		goto a
	}
	H = c & 3
	if H != 0 {
		g = H
		h = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	au = base.B2i32(I&31 != 3)
	if I&31 != 3 {
		g = au
		h = f
		goto a
	}
	J = 0
	if c == J {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	j = c + 4
b:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s == 0 {
		goto A
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if av&8220 != 0 {
		goto B
	}
	N = s
C:
	y = N
D:
	O = *(*int32)(unsafe.Add(a, _consts[80]))
	ax = base.B2i32(y == O)
	if y == O {
		g = ax
		h = J
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+4)))
	t = o + 15
	u = ay
	goto r
d:
	switch c {
	case 0:
		j = 18725124
		goto b
	default:
	case 2:
		goto E
	case 6:
		goto F
	}
	if c&1 != 0 {
		goto G
	}
	K = 18726620
H:
	j = K
	goto b
F:
	j = 18725120
	goto b
E:
	j = 18725116
	goto b
G:
	K = 18725052
	goto H
A:
	y = 0
	goto D
B:
	L = s
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(L+20)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if aw&8220 != 0 {
		L = x
		goto I
	}
	N = x
	goto C
s:
	m.StepsLeft = b - 1
	aA = Fn8430(m, u, t, l)
	a = m.M
	b = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		z = t
		A = u
		B = q
		C = P
		goto c
	}
	Q = aA
	goto t
u:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aD)
	goto v
w:
	m.StepsLeft = b - 1
	aF = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		z = g
		A = h
		B = q
		C = 2
		goto c
	}
	R = aF
	goto x
z:
	m.G0 = o + 16
	m.StepsLeft = b
	return S
}
func Fn8461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, aT, s, o int32
	var t, u, ag, ah, G, aU, aV, aW, aX, aY, aZ, a0, v, a1, a2, H int32
	var a3, I, d, J, a4, ai, f, a5, a6, a7, a8, a9, g, ba, bb, bc int32
	var bd, be, bf, h, aj, ak, al, K, L, bg, bh, bi, bj, bk, bl, bm int32
	var w, bn, bo, N, bp, x, y, i, bq, am, br, an, bs, bt, O, bu int32
	var j, bv, ao, ap, p, k, l, bw, z, bx, by, aq, bz, A, bA, bB int32
	var P, bC, B, bD, ar, C, bE, Q, as, D, R, bF, bG, bH, at, bI int32
	var au, bJ, S, T, U, V, W, X, bK, bL, bM, bN, bO, bP, n, bQ int32
	var bR, bS, av, bT, q, bU, E, bV, bW, aw, bX, Y, bY, bZ, b0, ax int32
	var ay, b1, Z, b2, b3, b4, b5, b6, az, b7, b8, aA, aB, b9, ca, cb int32
	var cc, cd, ce, cf, aC, cg, ch, aa, ci, cj, ab, ac, ck, aD, cl, cm int32
	var cn, co, cp, cq, cr, cs, aE, ct, cu, cv, cw, cx, cy, F, aF, aG int32
	var aH, ad, ae, af, cz, cA, cB, cC, cD, cE, e, cF, cG, cH int32
	r = 0
	aI = m.G1
	if aI == 2 {
		goto e
	}
	s = l0
	o = l1
	t = l2
	u = l3
	ag = r
	ah = r
	G = r
f:
	aU = m.G1
	if aU == 2 {
		goto g
	}
	v = r
h:
	a1 = m.G1
	if a1 == 0 {
		goto i
	}
	d = ag
	J = ah
j:
	a4 = m.G1
	ai = 0
	if base.B2i32(a4 == ai)|base.B2i32(v == ai) != 0 {
		goto k
	}
	q = J
l:
	bU = m.G1
	if bU != 0 {
		goto m
	}
	E = d + 15
n:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(v == 1) != 0 {
		goto o
	}
	Y = E
p:
	bY = m.G1
	bZ = m.G1
	if bZ != 0 {
		goto q
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	ax = base.B2i32(b0 != 1)
r:
	if ax != 0 {
		goto s
	}
	ay = 1
t:
	if ay != 0 {
		goto u
	}
v:
	cy = m.G1
	if cy == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = aN
	o = aT
	t = aO
	u = aP
	ag = aQ
	ah = aR
	G = aS
	goto f
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = af
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 28
	m.StepsLeft = b
	return
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	v = a0
	goto h
i:
	a2 = m.G0
	H = a2 - 16
	m.G0 = H
	if o != 0 {
		goto y
	}
	I = 2
z:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = I
	d = H
	J = I
	goto j
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	I = a3
	goto z
k:
	f = 0
	a5 = m.G1
	if a5 == 2 {
		goto A
	}
	h = s
	aj = f
	ak = f
	al = f
	K = f
	L = f
B:
	bg = m.G1
	if bg == 2 {
		goto C
	}
	w = f
D:
	bn = m.G1
	if bn == 0 {
		goto E
	}
	x = aj
	y = ak
	i = al
F:
	bq = m.G1
	if y != 0 {
		goto G
	}
	am = 1
H:
	if am != 0 {
		goto I
	}
	j = h
J:
	bv = m.G1
	if bv == 0 {
		goto K
	}
	p = y
	k = K
	l = L
L:
	bw = m.G1
	if bw == 0 {
		goto M
	}
	z = x
N:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(w == 1) != 0 {
		goto O
	}
	A = z
P:
	bA = m.G1
	if bA == 0 {
		goto Q
	}
	P = A
R:
	bC = m.G1
	if bC == 0 {
		goto S
	}
	ar = P
T:
	C = ar
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
	as = p
W:
	D = C
	R = as
c:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(w == 2) != 0 {
		goto X
	}
	at = j
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
aa:
	au = at
ab:
	bJ = m.G1
	if bJ == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bT = m.G1
	if bT == 1 {
		ad = s
		ae = J
		af = 0
		goto a
	}
	q = av
	goto l
A:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 24
	a9 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	be = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ba
	aj = bf
	ak = bb
	al = bc
	K = bd
	L = be
	goto B
b:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = X
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = W
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 24
	av = 0
	goto d
C:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	w = bm
	goto D
E:
	bo = m.G0
	N = bo - 16
	m.G0 = N
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	x = N
	y = base.B2i32(bp != 36)
	i = N
	goto F
G:
	am = bq
	goto H
I:
	br = m.G1
	an = 0
	if base.B2i32(br == an)|base.B2i32(w == an) != 0 {
		goto ad
	}
	O = h
ae:
	bu = m.G1
	if bu == 0 {
		au = O
		goto ab
	}
	j = O
	goto J
ad:
	m.StepsLeft = b - 1
	bs = Fn7940(m, h)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		S = h
		T = x
		U = y
		V = K
		W = L
		X = 0
		goto b
	}
	O = bs
	goto ae
K:
	m.StepsLeft = b - 1
	ao = Fn9840(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	ap = ao + 1
	p = base.B2i32(uint32(ap) < 1024)
	k = ao
	l = ap
	goto L
M:
	if p != 0 {
		P = x
		goto R
	}
	z = i + 12
	goto N
O:
	m.StepsLeft = b - 1
	by = Fn4950(m, z, l, 0)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bz = m.G1
	if bz == aq {
		S = j
		T = z
		U = p
		V = k
		W = l
		X = aq
		goto b
	}
	A = by
	goto P
Q:
	bB = 36
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bB)
	C = A
	goto U
S:
	B = P - (l+15)&-16
	m.G0 = B
	bD = 36
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bD)
	if k == 0 {
		D = B
		R = p
		goto c
	}
	ar = B
	goto T
V:
	Q = C + 1
	if k == 0 {
		D = C
		R = Q
		goto c
	}
	base.MemoryCopy(m, Q, j, k)
	as = Q
	goto W
X:
	m.StepsLeft = b - 1
	bG = Fn7939(m, D, l)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		S = j
		T = D
		U = R
		V = k
		W = l
		X = 2
		goto b
	}
	at = bG
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4951(m, i+12)
	a = m.M
	b = m.StepsLeft
	goto aa
ac:
	m.G0 = i + 16
	av = au
	goto d
m:
	E = s
	goto n
o:
	m.StepsLeft = b - 1
	bW = Fn8450(m, q, E)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bX = m.G1
	if bX == aw {
		ad = E
		ae = q
		af = aw
		goto a
	}
	Y = bW
	goto p
q:
	ax = G
	goto r
s:
	ay = bY
	goto t
u:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(v == 2) != 0 {
		goto af
	}
ag:
	cx = m.G1
	if cx == 0 {
		goto ah
	}
	goto v
af:
	Z = 0
	b2 = m.G1
	if b2 == 2 {
		goto ai
	}
	aA = Z
	aB = Z
aj:
	b9 = m.G1
	if b9 == 2 {
		goto ak
	}
	aC = Z
al:
	cg = m.G1
	if cg == 0 {
		goto am
	}
	ab = aA
	ac = aB
an:
	ck = m.G1
	aD = 0
	if base.B2i32(ck == aD)|base.B2i32(aC == aD) != 0 {
		goto ao
	}
ap:
	cm = m.G1
	if cm == 0 {
		goto aq
	}
ar:
	cw = m.G1
	if cw == 1 {
		ad = Y
		ae = q
		af = 2
		goto a
	}
	goto ag
ai:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 8
	b6 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(az)))
	b8 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = b8
	aB = b7
	goto aj
as:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = ac
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ab
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	goto ar
ak:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aC = cf
	goto al
am:
	ch = m.G0
	aa = ch - 16
	m.G0 = aa
	ci = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	cj = Fn7947(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa))) = cj
	ab = ci
	ac = aa
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16821689, ac)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto as
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	F = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(F+20))) = 4657
	if u != 0 {
		goto at
	}
	aF = 4658
au:
	*(*int32)(unsafe.Add(a, uint32(F+16))) = aF
	if t != 0 {
		goto av
	}
	aG = 4659
aw:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = aG
	aH = 8
	*(*int32)(unsafe.Add(a, uint32(F+aH))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + aH
	m.G0 = d + 16
	goto x
at:
	aF = u
	goto au
av:
	aG = t
	goto aw
}
func Fn8508(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ao, ap, aq, ar, as, n, at, au, av, aw, c, f, C, D, ax int32
	var ay, az, aA, aB, aC, aD, z, aE, aF, E, o, g, aG, F, G, p int32
	var H, aH, I, aI, h, aJ, J, aK, aL, q, aM, K, r, s, aN, aO int32
	var L, aP, A, aQ, N, O, t, P, aR, i, u, aS, aT, Q, R, S int32
	var aU, d, v, j, w, T, aV, U, V, k, W, X, Y, aW, Z, aa int32
	var ab, ac, B, aX, ad, ae, af, ag, ah, aY, aZ, ai, a0, e, aj, ak int32
	var x, a1, al, am, an, a2, a3, a4, a5, a6, a7, y, a8, a9, ba int32
	l = 0
	ao = m.G1
	if ao == 2 {
		goto g
	}
	c = l0
	f = l1
	C = l
	D = l
h:
	ax = m.G1
	if ax == 2 {
		goto i
	}
	z = l
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	o = C
	g = D
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	p = o
	H = l
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	h = p
p:
	aJ = m.G1
	J = 0
	if base.B2i32(aJ == J)|base.B2i32(z == J) != 0 {
		goto q
	}
	q = c
r:
	aM = m.G1
	if aM == 0 {
		goto s
	}
	r = q
	s = h
t:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(z == 1) != 0 {
		goto u
	}
	A = r
v:
	aQ = m.G1
	if aQ == 0 {
		goto w
	}
	O = A
	t = s
x:
	if t&131072 != 0 {
		goto y
	}
	P = 1610612736
z:
	aR = m.G1
	if aR == 0 {
		R = t
		S = P
		goto A
	}
	i = O
	u = t
b:
	aS = m.G1
	if aS != 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	Q = aT
C:
	R = u
	S = Q
A:
	aU = m.G1
	if aU == 0 {
		goto D
	}
	ak = R
E:
	x = ak
c:
	a1 = m.G1
	if a1 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	au = *(*int32)(unsafe.Add(a, uint32(n)+4))
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = at
	f = au
	C = av
	D = aw
	goto h
d:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = an
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
	m.StepsLeft = b
	return 0
i:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	z = aD
	goto j
k:
	aF = m.G0
	E = aF - 16
	m.G0 = E
	o = base.B2i32(c == 0)
	g = E
	goto l
m:
	if o != 0 {
		i = c
		u = o
		goto b
	}
	F = c & 3
	if F != 0 {
		i = c
		u = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	p = G
	H = base.B2i32(G&31 != 26)
	goto n
o:
	if base.B2i32(H == 0)&base.B2i32(p&127002 != 53274) != 0 {
		O = c
		t = p
		goto x
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	aI = base.B2i32(I&4 == 0)
	if I&4 == 0 {
		i = c
		u = aI
		goto b
	}
	h = 0
	goto p
q:
	m.StepsLeft = b - 1
	aK = Fn8478(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		al = c
		am = h
		an = 0
		goto d
	}
	q = aK
	goto r
s:
	if q == 0 {
		x = h
		goto c
	}
	K = q + 12
	if K == 0 {
		x = h
		goto c
	}
	r = K
	s = g + 12
	goto t
u:
	m.StepsLeft = b - 1
	aO = Fn7464(m, r, f, s)
	a = m.M
	b = m.StepsLeft
	L = 1
	aP = m.G1
	if aP == L {
		al = r
		am = s
		an = L
		goto d
	}
	A = aO
	goto v
w:
	if A != 0 {
		goto G
	}
	N = 0
H:
	x = N
	goto c
G:
	N = 6
	goto H
y:
	P = 1879048193
	goto z
B:
	Q = i
	goto C
D:
	d = 0
	if 174 < uint32(f) {
		goto I
	}
	v = f
J:
	j = *(*int32)(unsafe.Add(a, _consts[82]))
	w = j + S&524287*20
	T = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if T == 0 {
		goto e
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if uint32(aV) < 10 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[83]))
	V = U + T<<4 - 16
	if V == 0 {
		e = d
		goto a
	}
	k = V
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if v != W {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ag = j + aW&524287*20
M:
	ah = 20
	aY = base.I32_div_s(ag-j, ah)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j+aY&524287*ah+16))))
	ai = 1
	a0 = aZ - ai
	*(*uint8)(unsafe.Add(a, uint32(g+11))) = uint8(a0)
	e = ai
a:
	if e != 0 {
		goto N
	}
	aj = d
O:
	ak = aj
	goto E
I:
	v = int32(uint32(f) >> 4)
	goto J
e:
	ab = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if ab == 524287 {
		e = d
		goto a
	}
	ac = ab
	B = w
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if aX == v {
		ag = B
		goto M
	}
	ad = 524287
	ae = j + ac&ad*20
	af = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if af != ad {
		ac = af
		B = ae
		goto P
	}
	e = d
	goto a
Q:
	e = d
	goto a
f:
	aa = U + Z<<4 - 16
	if aa != 0 {
		k = aa
		goto K
	}
	goto Q
L:
	if uint32(v) < uint32(W) {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if Y != 0 {
		Z = Y
		goto f
	}
	e = d
	goto a
R:
	X = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if X == 0 {
		e = d
		goto a
	}
	Z = X
	goto f
N:
	aj = 6
	goto O
F:
	m.G0 = g + 16
	m.StepsLeft = b
	return x
}
func Fn8568(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aA, aB, aC, aD, aE, f, aF, aG, aH, aI, aJ, c, d, V, W int32
	var X, aK, aL, aM, aN, aO, aP, aQ, i, aR, aS, Y, e, D, aT, aU int32
	var aV, E, aW, aX, F, aY, aZ, Z, a0, a1, j, k, G, H, a2, aa int32
	var l, a3, a4, a5, a6, a7, n, a8, a9, ba, bb, I, ab, ac, ad, bc int32
	var bd, be, bf, bg, bh, bi, J, bj, bk, K, bl, o, p, L, q, bm int32
	var ae, bn, bo, r, bp, bq, af, ag, br, bs, ah, bt, ai, aj, bu, ak int32
	var al, bv, bw, bx, by, bz, bA, s, bB, bC, bD, am, bE, t, bF, bG int32
	var bH, u, v, bI, w, bJ, bK, bL, bM, bN, x, bO, bP, bQ, bR, N int32
	var an, ao, ap, bS, bT, bU, bV, bW, bX, bY, O, bZ, b0, P, b1, y int32
	var z, Q, A, b2, aq, b3, b4, B, b5, b6, ar, as, b7, b8, at, b9 int32
	var au, av, ca, aw, ax, cb, cc, cd, ce, cf, cg, C, ch, ci, cj, ay int32
	var az, ck, R, cl, cm, cn, co, cp, S, T, U, cq, cr, cs, ct, cu int32
	var cv, g, cw, cx, cy int32
	h = 0
	aA = m.G1
	if aA == 2 {
		goto k
	}
	c = l0
	d = l1
	V = h
	W = h
	X = h
l:
	aK = m.G1
	if aK == 2 {
		goto m
	}
	i = h
n:
	aR = m.G1
	if aR == 0 {
		goto o
	}
	e = W
	D = X
p:
	aT = m.G1
	if aT == 0 {
		goto q
	}
	k = c
	G = V
	H = D
r:
	a2 = m.G1
	aa = 0
	if base.B2i32(a2 == aa)|base.B2i32(i == aa) != 0 {
		goto s
	}
	t = k
t:
	bF = m.G1
	if bF == 0 {
		goto u
	}
	v = d
v:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	R = v
x:
	cl = m.G1
	if cl == 0 {
		goto y
	}
z:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	co = m.G1
	if co == 0 {
		goto C
	}
a:
	cp = m.G1
	if cp == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
k:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = aF
	d = aG
	V = aJ
	W = aH
	X = aI
	goto l
b:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = U
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	m.StepsLeft = b
	return
m:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	i = aQ
	goto n
o:
	aS = m.G0
	Y = aS - 16
	m.G0 = Y
	e = Y
	D = base.B2i32(c == 0)
	goto p
q:
	if D != 0 {
		goto a
	}
	if c == d {
		goto a
	}
	if c&3 != 0 {
		E = c
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 28 {
		E = c
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+4)))
	E = aV
e:
	if d&3 != 0 {
		F = d
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW&31 != 28 {
		F = d
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	F = aX
f:
	if E == F {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[68]))
	if l2&1 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aZ = Fn7945(m, l2)
	a = m.M
	b = m.StepsLeft
	Z = aZ
G:
	if c == 0 {
		j = c
		goto c
	}
	if c&3 != 0 {
		j = c
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0&31 != 28 {
		j = c
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	j = a1
c:
	k = j
	G = Z
	H = aY
	goto r
F:
	Z = l2<<8 | 14
	goto G
s:
	l = 0
	a3 = m.G1
	if a3 == 2 {
		goto H
	}
	I = k
	ab = l
	ac = l
	ad = l
I:
	bc = m.G1
	if bc == 2 {
		goto J
	}
	J = l
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
	o = I
	p = ab
	L = ac
	q = ad
M:
	bm = m.G1
	ae = 0
	if base.B2i32(bm == ae)|base.B2i32(J == ae) != 0 {
		goto N
	}
	r = o
O:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto P
	}
	af = base.B2i32(r == 2)
Q:
	if af != 0 {
		goto R
	}
	ag = 1
S:
	if ag != 0 {
		goto T
	}
	aj = p
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bE = m.G1
	if bE == 1 {
		S = k
		T = d
		U = 0
		goto b
	}
	t = am
	goto t
H:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	I = a8
	ab = bb
	ac = a9
	ad = ba
	goto I
h:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = al
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	am = 0
	goto g
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	J = bi
	goto K
L:
	bk = m.G0
	K = bk - 16
	m.G0 = K
	m.StepsLeft = b - 1
	bl = Fn6056(m, I)
	a = m.M
	b = m.StepsLeft
	o = bl
	p = 2
	L = K
	q = K + 15
	goto M
N:
	m.StepsLeft = b - 1
	bn = Fn8430(m, o, q, 4644)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		ak = o
		al = 0
		goto h
	}
	r = bn
	goto O
P:
	af = q
	goto Q
R:
	ag = bp
	goto S
T:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(J == 1) != 0 {
		goto W
	}
	ai = p
X:
	aj = ai
	goto U
W:
	m.StepsLeft = b - 1
	bs = Fn7560(m, r)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bt = m.G1
	if bt == ah {
		ak = r
		al = ah
		goto h
	}
	ai = bs
	goto X
V:
	m.G0 = L + 16
	am = aj
	goto g
u:
	if d == 0 {
		u = d
		goto d
	}
	if d&3 != 0 {
		u = d
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG&31 != 28 {
		u = d
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d+4)))
	u = bH
d:
	v = u
	goto v
w:
	w = 0
	bJ = m.G1
	if bJ == 2 {
		goto Y
	}
	N = v
	an = w
	ao = w
	ap = w
Z:
	bS = m.G1
	if bS == 2 {
		goto aa
	}
	O = w
ab:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
	y = N
	z = an
	Q = ao
	A = ap
ad:
	b2 = m.G1
	aq = 0
	if base.B2i32(b2 == aq)|base.B2i32(O == aq) != 0 {
		goto ae
	}
	B = y
af:
	b5 = m.G1
	b6 = m.G1
	if b6 != 0 {
		goto ag
	}
	ar = base.B2i32(B == 2)
ah:
	if ar != 0 {
		goto ai
	}
	as = 1
aj:
	if as != 0 {
		goto ak
	}
	av = z
al:
	ca = m.G1
	if ca == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	az = 1
	ck = m.G1
	if ck == az {
		S = t
		T = v
		U = az
		goto b
	}
	R = ay
	goto x
Y:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 16
	bN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	N = bO
	an = bR
	ao = bP
	ap = bQ
	goto Z
j:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ax
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	ay = 0
	goto i
aa:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	O = bY
	goto ab
ac:
	b0 = m.G0
	P = b0 - 16
	m.G0 = P
	m.StepsLeft = b - 1
	b1 = Fn6056(m, N)
	a = m.M
	b = m.StepsLeft
	y = b1
	z = 2
	Q = P
	A = P + 15
	goto ad
ae:
	m.StepsLeft = b - 1
	b3 = Fn8430(m, y, A, 4644)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		aw = y
		ax = 0
		goto j
	}
	B = b3
	goto af
ag:
	ar = A
	goto ah
ai:
	as = b5
	goto aj
ak:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(O == 1) != 0 {
		goto an
	}
	au = z
ao:
	av = au
	goto al
an:
	m.StepsLeft = b - 1
	b8 = Fn7560(m, B)
	a = m.M
	b = m.StepsLeft
	at = 1
	b9 = m.G1
	if b9 == at {
		aw = B
		ax = at
		goto j
	}
	au = b8
	goto ao
am:
	m.G0 = Q + 16
	ay = av
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	goto z
A:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16995028, e)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		S = t
		T = R
		U = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = e + 16
	goto E
}
func Fn8781(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ag, ah, ai, aj, ak, i, al, am, an, ao, r, I, J, K, ap int32
	var aq, ar, as, at, au, av, s, aw, ax, L, j, t, ay, N, O, P int32
	var d, e, Q, u, k, R, az, S, aA, v, T, l, f, w, x, g int32
	var h, y, z, aB, U, V, W, aC, aD, aE, aF, aG, A, aH, aI, aJ int32
	var n, B, C, aK, aL, aM, aN, aO, aP, aQ, D, aR, X, aS, aT, E int32
	var aU, Y, aV, aW, Z, aa, aX, aY, aZ, a0, a1, a2, F, a3, a4, a5 int32
	var a6, a7, o, ab, a8, G, a9, p, H, ba, bb, ac, bc, ad, ae, af int32
	var bd, be, bf, bg, bh, bi, q, bj, bk, bl int32
	c = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	r = l0
	I = c
	J = c
	K = c
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	s = c
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	d = r
	e = I
	Q = c
	u = J
	k = K
	R = c
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	y = d
	z = e
k:
	aB = m.G1
	U = 0
	if base.B2i32(aB == U)|base.B2i32(s == U) != 0 {
		goto l
	}
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	o = y
	ab = z
o:
	a8 = m.G1
	if a8 != 0 {
		goto p
	}
	G = k + 12
q:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(s == 1) != 0 {
		goto r
	}
	ac = o
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = al
	I = am
	J = ao
	K = an
	goto e
b:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = af
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = u
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	m.StepsLeft = b
	return 0
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	s = av
	goto g
h:
	ax = m.G0
	L = 16
	j = ax - L
	m.G0 = j
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	ay = *(*int32)(unsafe.Add(a, uint32(t+8)))
	N = *(*int32)(unsafe.Add(a, uint32(ay+L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = O & 2147418113
	d = N
	e = P
	Q = base.B2i32(P == 858980353)
	u = t
	k = j
	R = O
	goto i
j:
	if Q != 0 {
		g = d
		h = e
		goto a
	}
	if e == 1145307137 {
		g = d
		h = e
		goto a
	}
	if R&2 == 0 {
		goto u
	}
	l = d
	f = e
v:
	if f == 858980353 {
		g = l
		h = f
		goto a
	}
	w = base.B2i32(f == 1145307137)
	if f == 1145307137 {
		g = l
		h = w
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l-4)))
	if x != 0 {
		o = x
		ab = w
		goto o
	}
	g = x
	h = w
a:
	y = g
	z = h
	goto k
u:
	S = d
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(S-4)))
	v = aA & -4
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if T&2 == 0 {
		S = v
		goto w
	}
	l = v
	f = T & 2147418113
	goto v
l:
	V = 2
	W = 0
	aC = m.G1
	if aC == V {
		goto x
	}
	n = 16845497
	B = V
	C = W
y:
	aK = m.G1
	if aK == 2 {
		goto z
	}
	D = W
A:
	aR = m.G1
	X = 0
	if base.B2i32(aR == X)|base.B2i32(D == X) != 0 {
		goto B
	}
	E = n
C:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(D == 1) != 0 {
		goto D
	}
E:
	aW = m.G1
	if aW == 0 {
		goto F
	}
G:
	a6 = m.G1
	if a6 == 1 {
		ad = y
		ae = z
		af = 0
		goto b
	}
	goto m
x:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	aI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	n = aH
	B = aI
	C = aJ
	goto y
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aa
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = Z
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 12
	goto G
z:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	D = aQ
	goto A
B:
	m.StepsLeft = b - 1
	aS = Fn8854(m, n, B, C)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		Z = n
		aa = 0
		goto c
	}
	E = aS
	goto C
D:
	m.StepsLeft = b - 1
	Fn4122(m, E)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aV = m.G1
	if aV == Y {
		Z = E
		aa = Y
		goto c
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	G = ab
	goto q
r:
	p = 1
	H = 0
	m.StepsLeft = b - 1
	ba = Fn8776(m, u, o, p, G, H, H, H, p)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == p {
		ad = o
		ae = G
		af = p
		goto b
	}
	ac = ba
	goto s
t:
	m.G0 = k + 16
	m.StepsLeft = b
	return ac
}
func Fn8803(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ae, af, ag, ah, ai, c, aj, ak, al, am, an, ao, d, e, H int32
	var I, n, o, ap, aq, ar, as, at, au, av, h, aw, ax, J, f, i int32
	var ay, K, az, L, x, aA, aB, aC, aD, aE, y, aF, aG, aH, j, N int32
	var O, aI, aJ, aK, aL, aM, aN, aO, P, aP, aQ, aR, z, A, aS, Q int32
	var aT, aU, R, aV, aW, aX, aY, aZ, a0, a1, B, a2, a3, a4, S, a5 int32
	var C, a6, T, a7, a8, p, a9, ba, U, bb, V, q, bc, W, k, r int32
	var bd, be, bf, D, bg, bh, X, E, Y, Z, bi, bj, bk, bl, bm, bn int32
	var bo, bp, F, bq, br, bs, bt, bu, bv, bw, aa, bx, ab, by, G, bz int32
	var ac, bA, bB, bC, bD, bE, bF, bG, ad, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, s, t, u, v, w, bP, bQ, bR, bS, bT, bU, g, bV, bW, bX int32
	l = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	d = l0
	e = 16833364
	H = l
	I = l
	n = 1634
	o = l
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	h = l
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	f = H
	i = I
h:
	ay = m.G1
	if i != 0 {
		goto i
	}
	K = 1
j:
	if K != 0 {
		goto k
	}
	T = e
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	p = T
n:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
	V = p
p:
	q = V
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	k = i
	r = o
s:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	D = q
u:
	bg = m.G1
	bh = m.G1
	if bh != 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = X
	Y = base.B2i32(X == 0)
w:
	if Y != 0 {
		goto x
	}
	Z = 1
y:
	if Z != 0 {
		goto z
	}
A:
	bO = m.G1
	if bO == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 24
	ai = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = ao
	e = aj
	H = ak
	I = al
	n = an
	o = am
	goto d
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = w
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 24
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
	h = av
	goto f
g:
	ax = m.G0
	J = ax - 16
	m.G0 = J
	f = J
	i = base.B2i32(e == 0)
	goto h
i:
	K = ay
	goto j
k:
	az = m.G1
	L = 0
	if base.B2i32(az == L)|base.B2i32(h == L) != 0 {
		goto C
	}
	C = e
D:
	a6 = m.G1
	if a6 == 0 {
		q = C
		goto q
	}
	T = C
	goto l
C:
	x = 0
	aA = m.G1
	if aA == 2 {
		goto E
	}
	j = e
	N = x
	O = x
F:
	aI = m.G1
	if aI == 2 {
		goto G
	}
	P = x
H:
	aP = m.G1
	if aP == 0 {
		goto I
	}
	z = N
	A = O
J:
	aS = m.G1
	Q = 0
	if base.B2i32(aS == Q)|base.B2i32(P == Q) != 0 {
		goto K
	}
	R = j
L:
	aV = m.G1
	if aV == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a5 = m.G1
	if a5 == 1 {
		s = d
		t = e
		u = i
		v = o
		w = 0
		goto a
	}
	C = S
	goto D
E:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	j = aF
	N = aH
	O = aG
	goto F
N:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	S = 0
	goto b
G:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	P = aO
	goto H
I:
	m.StepsLeft = b - 1
	aQ = Fn9840(m, j)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, _consts[45]))
	z = aQ
	A = aR
	goto J
K:
	m.StepsLeft = b - 1
	aT = Fn7961(m, j, z, A)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto N
	}
	R = aT
	goto L
M:
	S = R
	goto b
m:
	a8 = *(*int32)(unsafe.Add(a, _consts[60]))
	p = a8
	goto n
o:
	m.StepsLeft = b - 1
	ba = Fn6068(m, p)
	a = m.M
	b = m.StepsLeft
	U = 1
	bb = m.G1
	if bb == U {
		s = d
		t = p
		u = i
		v = o
		w = U
		goto a
	}
	V = ba
	goto p
r:
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	k = W
	r = f + 8
	goto s
t:
	m.StepsLeft = b - 1
	be = Fn8804(m, q, n, d, r, k)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		s = d
		t = q
		u = k
		v = r
		w = 2
		goto a
	}
	D = be
	goto u
v:
	E = d
	Y = n
	goto w
x:
	Z = bg
	goto y
z:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
P:
	bN = m.G1
	if bN == 0 {
		goto Q
	}
	goto A
O:
	bj = m.G1
	if bj == 2 {
		goto R
	}
	F = k
S:
	bq = m.G1
	if bq == 2 {
		goto T
	}
	aa = 0
U:
	bx = m.G1
	if bx == 0 {
		goto V
	}
	G = F
W:
	bz = m.G1
	ac = 0
	if base.B2i32(bz == ac)|base.B2i32(aa == ac) != 0 {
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
		s = E
		t = D
		u = k
		v = r
		w = 3
		goto a
	}
	goto P
R:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	F = bp
	goto S
ab:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ad
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = G
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ad
	goto aa
T:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aa = bw
	goto U
V:
	ab = *(*int32)(unsafe.Add(a, uint32(F+12)))
	*(*int32)(unsafe.Add(a, uint32(ab+16))) = E
	by = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	G = by
	goto W
X:
	m.StepsLeft = b - 1
	Fn9661(m, G)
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
Q:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = f + 16
	m.StepsLeft = b
	return D
}
func Fn8824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ag, ah, ai, aj, ak, h, al, am, an, ao, q, I, J, K, ap int32
	var aq, ar, as, at, au, av, r, aw, ax, L, i, s, ay, N, O, P int32
	var c, d, j, t, Q, R, az, S, aA, u, T, k, e, v, w, f int32
	var g, x, y, aB, U, V, W, aC, aD, aE, aF, aG, z, aH, aI, aJ int32
	var l, A, B, aK, aL, aM, aN, aO, aP, aQ, C, aR, X, aS, aT, D int32
	var aU, Y, aV, aW, Z, aa, aX, aY, aZ, a0, a1, a2, E, a3, a4, a5 int32
	var a6, a7, n, ab, a8, F, a9, G, o, ba, bb, ac, bc, ad, ae, af int32
	var bd, be, bf, bg, bh, bi, p, bj, bk, bl int32
	H = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	q = l0
	I = l1
	J = l2
	K = l3
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	r = H
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	c = q
	d = I
	j = J
	t = K
	Q = l4
	R = H
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	x = c
	y = d
k:
	aB = m.G1
	U = 0
	if base.B2i32(aB == U)|base.B2i32(r == U) != 0 {
		goto l
	}
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	n = x
	ab = y
o:
	a8 = m.G1
	if a8 != 0 {
		goto p
	}
	F = j + 8
q:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	ac = n
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = al
	I = am
	J = an
	K = ao
	goto e
b:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = af
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = t
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	m.StepsLeft = b
	return 0
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	r = av
	goto g
h:
	ax = m.G0
	L = 16
	i = ax - L
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	ay = *(*int32)(unsafe.Add(a, uint32(s+8)))
	N = *(*int32)(unsafe.Add(a, uint32(ay+L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = O & 2147418113
	c = N
	d = P
	j = i
	t = s
	Q = O
	R = base.B2i32(P == 858980353)
	goto i
j:
	if R != 0 {
		f = c
		g = d
		goto a
	}
	if d == 1145307137 {
		f = c
		g = d
		goto a
	}
	if Q&2 == 0 {
		goto u
	}
	k = c
	e = d
v:
	if e == 858980353 {
		f = k
		g = e
		goto a
	}
	v = base.B2i32(e == 1145307137)
	if e == 1145307137 {
		f = k
		g = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k-4)))
	if w != 0 {
		n = w
		ab = v
		goto o
	}
	f = w
	g = v
a:
	x = f
	y = g
	goto k
u:
	S = c
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(S-4)))
	u = aA & -4
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if T&2 == 0 {
		S = u
		goto w
	}
	k = u
	e = T & 2147418113
	goto v
l:
	V = 2
	W = 0
	aC = m.G1
	if aC == V {
		goto x
	}
	l = 16845497
	A = V
	B = W
y:
	aK = m.G1
	if aK == 2 {
		goto z
	}
	C = W
A:
	aR = m.G1
	X = 0
	if base.B2i32(aR == X)|base.B2i32(C == X) != 0 {
		goto B
	}
	D = l
C:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(C == 1) != 0 {
		goto D
	}
E:
	aW = m.G1
	if aW == 0 {
		goto F
	}
G:
	a6 = m.G1
	if a6 == 1 {
		ad = x
		ae = y
		af = 0
		goto b
	}
	goto m
x:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	aI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	l = aH
	A = aI
	B = aJ
	goto y
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aa
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(E))) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 12
	goto G
z:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	C = aQ
	goto A
B:
	m.StepsLeft = b - 1
	aS = Fn8854(m, l, A, B)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		Z = l
		aa = 0
		goto c
	}
	D = aS
	goto C
D:
	m.StepsLeft = b - 1
	Fn4122(m, D)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aV = m.G1
	if aV == Y {
		Z = D
		aa = Y
		goto c
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	F = ab
	goto q
r:
	G = 1
	o = 0
	m.StepsLeft = b - 1
	ba = Fn8776(m, t, n, G, F, o, o, o, o)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == G {
		ad = n
		ae = F
		af = G
		goto b
	}
	ac = ba
	goto s
t:
	m.G0 = j + 16
	m.StepsLeft = b
	return ac
}
func Fn8853(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ai, aj, ak, al, am, u, an, ao, ap, I, J, K, aq, ar, as int32
	var at, au, av, aw, k, ax, ay, v, l, az, aA, L, N, n, w, x int32
	var y, aB, o, O, aC, z, aD, P, aE, A, p, aF, Q, R, aG, aH int32
	var g, S, aI, aJ, B, q, aK, T, aL, U, aM, C, aN, V, d, h int32
	var aO, W, aP, aQ, r, aR, X, aS, aT, c, i, s, e, aU, aV, aW int32
	var aX, j, Y, Z, aY, aZ, a0, a1, a2, a3, a4, a5, t, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, aa, ab, be, bf, ac, bg, bh, bi, bj, bk, bl int32
	var ad, bm, bn, bo, bp, bq, ae, af, br, ag, D, bs, ah, bt, bu, bv int32
	var E, F, G, bw, bx, by, bz, bA, bB, H, bC, bD, bE int32
	f = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	I = f
	J = f
	K = f
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	k = f
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	n = I
	w = J
	x = K
	y = f
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	A = n
	p = w
m:
	aF = m.G1
	Q = 0
	if base.B2i32(aF == Q)|base.B2i32(k == Q) != 0 {
		goto n
	}
o:
	aH = m.G1
	if aH == 0 {
		goto p
	}
	g = A
	S = p
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	s = g
	e = S
s:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto t
	}
	if s != 0 {
		ah = s
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	j = aW
	Y = base.B2i32(aX&32 == 0)
v:
	if Y != 0 {
		goto w
	}
	Z = 1
x:
	if Z != 0 {
		goto y
	}
	D = j
z:
	bs = m.G1
	if bs == 0 {
		goto A
	}
	ah = D
u:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
C:
	bv = m.G1
	if bv == 0 {
		goto D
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
	u = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+4))
	I = ap
	J = an
	K = ao
	goto g
b:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = G
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = x
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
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
	k = aw
	goto i
j:
	ay = m.G0
	v = ay - 16
	m.G0 = v
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(l+4)))
	L = az + aA<<2
	N = *(*int32)(unsafe.Add(a, uint32(l+8)))
	n = base.B2i32(uint32(L) <= uint32(N))
	w = N
	x = v
	y = L
	goto k
l:
	if n == 0 {
		goto E
	}
	P = n
F:
	aE = *(*int32)(unsafe.Add(a, _consts[68]))
	A = P
	p = aE
	goto m
E:
	o = w
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aC&128 == 0 {
		g = O
		S = o
		goto q
	}
	z = o + 28
	aD = base.B2i32(uint32(z) < uint32(y))
	if uint32(z) < uint32(y) {
		o = z
		goto G
	}
	P = aD
	goto F
n:
	R = 0
	m.StepsLeft = b - 1
	Fn3993(m, p, 16903816, R)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		E = A
		F = p
		G = R
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aJ&2 == 0 {
		goto H
	}
	V = g
I:
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(V-8)))
	if h == d {
		c = d
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	switch int32(uint32(aO)>>12)&31 - 1 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		c = d
	case 5:
		goto L
	}
a:
	i = c
c:
	s = base.B2i32(i == 0)
	e = i
	goto s
H:
	B = g
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(B-8)))
	if q == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	switch int32(uint32(aK)>>12)&31 - 1 {
	case 0:
		c = q
		goto a
	default:
	case 5:
		goto N
	}
d:
	aM = *(*int32)(unsafe.Add(a, uint32(B-4)))
	C = aM & -4
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aN&2 == 0 {
		B = C
		goto M
	}
	V = C
	goto I
N:
	T = *(*int32)(unsafe.Add(a, uint32(q+8)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aL&15 != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if U != 0 {
		c = U
		goto a
	}
	goto d
K:
	r = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if r == 0 {
		c = d
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	switch int32(uint32(aR)>>12)&31 - 1 {
	case 0:
		goto O
	default:
		c = d
		goto a
	case 5:
		goto P
	}
J:
	i = h
	goto c
L:
	W = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aP&15 != 0 {
		c = d
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(W+12)))
	i = aQ
	goto c
O:
	c = r
	goto a
P:
	X = *(*int32)(unsafe.Add(a, uint32(r+8)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aS&15 != 0 {
		c = d
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(X+12)))
	i = aT
	goto c
t:
	j = s
	Y = e
	goto v
w:
	Z = aU
	goto x
y:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(k == 1) != 0 {
		goto Q
	}
	ag = j
R:
	D = ag
	goto z
Q:
	aZ = m.G1
	if aZ == 2 {
		goto S
	}
	t = j
T:
	a6 = m.G1
	a7 = m.G1
	if a7 == 2 {
		goto U
	}
	aa = 0
V:
	if base.B2i32(a6 == 0)|base.B2i32(aa == 0) != 0 {
		goto W
	}
	ac = t
X:
	bg = m.G1
	if bg == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = 1
	br = m.G1
	if br == af {
		E = j
		F = e
		G = af
		goto b
	}
	ag = ae
	goto R
S:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	t = a5
	goto T
Z:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + ad
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = t
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + ad
	ae = 0
	goto e
U:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	aa = bd
	goto V
W:
	ab = 1
	m.StepsLeft = b - 1
	be = Fn3433(m, t, ab, 10)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == ab {
		goto Z
	}
	ac = be
	goto X
Y:
	ae = ac
	goto e
A:
	m.G0 = x + 16
	m.StepsLeft = b
	return D
B:
	m.StepsLeft = b - 1
	Fn4013(m, 16882559, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		E = ah
		F = e
		G = 2
		goto b
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, T, U, V, W, X, d, Y, Z, aa, ab, ac, ad, h, i, j int32
	var o, c, x, ae, af, ag, ah, ai, aj, ak, p, al, y, e, z, am int32
	var q, A, B, C, D, an, E, r, ao, f, k, ap, F, G, aq, ar int32
	var s, as, H, t, at, I, au, av, aw, ax, ay, J, az, aA, u, K int32
	var aB, aC, aD, aE, aF, aG, aH, L, aI, aJ, l, aK, v, w, aL, N int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, O, aU, aV, aW, P, aX, aY, Q int32
	var R, S, aZ, a0, a1, a2, a3, a4, g, a5, a6, a7 int32
	n = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	h = l0
	i = l1
	j = l2
	o = l3
	c = l4
	x = n
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	p = n
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	e = x
	z = n
i:
	am = m.G1
	if am == 0 {
		goto j
	}
	k = e
k:
	ap = m.G1
	F = 0
	if base.B2i32(ap == F)|base.B2i32(p == F) != 0 {
		goto l
	}
	s = h
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	H = s
	t = k
o:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 24
	X = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = Y
	i = Z
	j = aa
	o = ab
	c = ac
	x = ad
	goto e
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = S
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = R
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 24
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
	p = ak
	goto g
h:
	y = *(*int32)(unsafe.Add(a, uint32(j+16)))
	e = y
	z = base.B2i32(y <= 0)
	goto i
j:
	if z != 0 {
		goto c
	}
	if 1073741824 <= uint32(e) {
		H = h
		t = e
		goto o
	}
	q = e << 2
	if q == 0 {
		goto c
	}
	A = 4
	B = *(*int32)(unsafe.Add(a, uint32(i+A)))
	base.MemoryCopy(m, B-q-A, (0-e)<<2+B, q)
c:
	C = 4
	D = i + C
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = an - C
	E = c & 3
	switch E - 1 {
	case 0:
		goto s
	default:
	case 2:
		f = 4706
		goto a
	}
	if c&255 != 14 {
		goto t
	}
u:
	f = 4709
a:
	k = f
	goto k
s:
	f = 4707
	goto a
t:
	r = 4708
	if c == 0 {
		f = r
		goto a
	}
	if E != 0 {
		f = r
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&31 != 20 {
		f = r
		goto a
	}
	goto u
l:
	G = 0
	m.StepsLeft = b - 1
	aq = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, h, i, j, o, G, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		Q = h
		R = k
		S = G
		goto b
	}
	s = aq
	goto m
n:
	m.StepsLeft = b
	return s
p:
	I = 0
	au = m.G1
	if au == 2 {
		goto v
	}
	u = 4
	K = I
w:
	aB = m.G1
	if aB == 2 {
		goto x
	}
	L = I
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
	v = u
	w = K
A:
	aL = m.G1
	N = 0
	if base.B2i32(aL == N)|base.B2i32(L == N) != 0 {
		goto B
	}
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
E:
	P = 1
	aX = m.G1
	if aX == P {
		Q = H
		R = t
		S = P
		goto b
	}
	goto q
v:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	aA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	u = az
	K = aA
	goto w
F:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = w
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 8
	goto E
x:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	L = aH
	goto y
z:
	aJ = m.G0
	l = aJ - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	v = aK
	w = l
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, v, 16959708, w)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8994(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, Z, aa, ab, ac, ad, e, ae, af, ag, ah, c, E, f, F, ai int32
	var aj, ak, al, am, an, ao, g, ap, G, aq, h, i, ar, H, as, at int32
	var au, j, k, av, l, I, J, d, K, n, aw, ax, o, ay, L, az int32
	var aA, N, p, O, P, Q, R, S, aB, q, u, T, U, aC, v, V int32
	var W, r, X, w, aD, aE, x, aF, aG, aH, y, Y, aI, aJ, z, A int32
	var B, C, D, aK, aL, aM, aN, aO, aP, s, aQ, aR, aS int32
	t = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	c = l0
	E = l1
	f = t
	F = t
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	g = t
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	h = E
	i = F
h:
	ar = m.G1
	H = 0
	if base.B2i32(ar == H)|base.B2i32(g == H) != 0 {
		goto i
	}
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	j = h
	k = i
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	l = c
	I = j
	J = k
n:
	d = I
	K = f
	n = J
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = m.G1
	if aw == 0 {
		goto p
	}
	o = K
q:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	aA = m.G1
	if aA == 0 {
		goto t
	}
	Q = d
	R = o
	S = n
u:
	aB = m.G1
	if aB == 0 {
		goto a
	}
	q = l
	u = Q
	T = R
	U = S
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	v = q
	V = u
	W = U
x:
	r = V
	X = T
	w = W
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = m.G1
	if aD == 0 {
		goto z
	}
	x = X
A:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
a:
	aJ = m.G1
	if aJ == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = ae
	E = af
	f = ah
	F = ag
	goto d
b:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = D
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(s))) = z
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = B
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 16
	m.StepsLeft = b
	return 0
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	g = ao
	goto f
g:
	G = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	h = G
	i = aq
	goto h
i:
	m.StepsLeft = b - 1
	Fn4511(m, h)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		z = c
		A = h
		B = f
		C = i
		D = 0
		goto b
	}
	goto j
k:
	au = *(*int32)(unsafe.Add(a, uint32(c+4)))
	j = au
	k = base.B2i32(i&8388608 == 0)
	goto l
m:
	if k != 0 {
		q = c
		u = j
		T = f
		U = k
		goto v
	}
	if j <= 0 {
		goto a
	}
	l = c + 4
	I = c + 12
	J = 0
	goto n
p:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ax
	goto q
r:
	m.StepsLeft = b - 1
	Fn4511(m, o)
	a = m.M
	b = m.StepsLeft
	L = 1
	az = m.G1
	if az == L {
		z = l
		A = d
		B = o
		C = n
		D = L
		goto b
	}
	goto s
t:
	N = d + 12
	p = n + 1
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = base.B2i32(p < O)
	if p < O {
		d = N
		K = P
		n = p
		goto o
	}
	Q = N
	R = P
	S = p
	goto u
w:
	if u <= 0 {
		goto a
	}
	v = q + 4
	V = q + 12
	W = 0
	goto x
z:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	x = aE
	goto A
B:
	m.StepsLeft = b - 1
	Fn4511(m, x)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		z = v
		A = r
		B = x
		C = w
		D = 2
		goto b
	}
	goto C
D:
	y = w + 1
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	aI = base.B2i32(y < Y)
	if y < Y {
		r = r + 12
		X = aI
		w = y
		goto y
	}
	goto a
E:
	m.StepsLeft = b
	return 0
}
func Fn9013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, aa, ab, ac, ad, ae, c, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, h, F, b, k, l, n, o, p, q, r, ap, aq, ar, as, at int32
	var au, av, s, aw, ax, i, ay, az, t, u, G, H, I, aA, J, K int32
	var aB, j, v, aC, L, N, aD, aE, g, w, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, x, y, z, A, B, C, D, E, aO, aP, O, aQ, P int32
	var aR, Q, R, S, T, U, V, W, X, Y, Z, aS, aT, aU, aV, aW int32
	var aX, d, aY, aZ, a0 int32
	f = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	h = l0
	F = l1
	b = l2
	k = l3
	l = f
	n = f
	o = f
	p = f
	q = f
	r = f
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	s = f
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	i = F
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	j = h
	v = i
j:
	aC = m.G1
	L = 0
	if base.B2i32(aC == L)|base.B2i32(s == L) != 0 {
		goto k
	}
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	g = j
	w = v
a:
	aF = m.G1
	if aF == 0 {
		goto n
	}
	x = w
	y = b
	z = l
	A = n
	B = o
	C = p
	D = q
	E = r
o:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	P = g
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 40
	ae = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	an = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h = af
	F = ag
	b = ah
	k = ai
	l = ao
	n = aj
	o = ak
	p = al
	q = am
	r = an
	goto d
b:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = Z
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 40
	m.StepsLeft = e
	return 0
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	s = av
	goto f
g:
	ax = *(*int32)(unsafe.Add(a, _consts[40]))
	i = ax
	goto h
i:
	if i != 0 {
		g = h
		w = i
		goto a
	}
	az = m.G0
	t = 16
	u = az - t
	m.G0 = u
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(G+28)))
	I = *(*int32)(unsafe.Add(a, uint32(H+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(H+t)))
	J = *(*int32)(unsafe.Add(a, uint32(aA+32)))
	m.G0 = u + t
	K = base.B2i32(J == I)
	if J == I {
		g = h
		w = K
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[84]))
	j = aB
	v = K
	goto j
k:
	N = 0
	m.StepsLeft = e - 1
	Fn3993(m, j, 16820765, N)
	a = m.M
	e = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		Q = j
		R = v
		S = b
		T = l
		U = n
		V = o
		W = p
		X = q
		Y = r
		Z = N
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aL = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aN = *(*int32)(unsafe.Add(a, uint32(b+28)))
	x = aG
	y = aN
	z = aM
	A = aH
	B = aI
	C = aJ
	D = aK
	E = aL
	goto o
p:
	m.StepsLeft = e - 1
	aP = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, x, A, B, C, D, E, z, y)
	a = m.M
	e = m.StepsLeft
	O = 1
	aQ = m.G1
	if aQ == O {
		Q = g
		R = x
		S = y
		T = z
		U = A
		V = B
		W = C
		X = D
		Y = E
		Z = O
		goto b
	}
	P = aP
	goto q
r:
	m.StepsLeft = e
	return P
}
func Fn9033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, H, I, J, K, L, b, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, g, u, c, h, v, w, x, y, z, A, B, C int32
	var D, aa, ab, ac, ad, ae, af, ag, E, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, i, j, k, l, n, o, p, q, r, s, t int32
	var at, F, au, av, G, aw, ax, ay, az, aA, aB, aC, d, aD, aE, aF int32
	e = 0
	H = m.G1
	if H == 2 {
		goto a
	}
	g = l0
	u = l1
	c = l2
	h = l3
	v = e
	w = e
	x = e
	y = e
	z = e
	A = e
	B = e
	C = e
	D = e
b:
	aa = m.G1
	if aa == 2 {
		goto c
	}
	E = e
d:
	ah = m.G1
	if ah == 0 {
		goto e
	}
	i = u
	j = c
	k = v
	l = w
	n = x
	o = y
	p = z
	q = A
	r = B
	s = C
	t = D
f:
	at = m.G1
	F = 0
	if base.B2i32(at == F)|base.B2i32(E == F) != 0 {
		goto g
	}
	G = g
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 52
	L = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g = N
	u = O
	c = P
	h = Q
	v = Z
	w = R
	x = S
	y = T
	z = U
	A = V
	B = W
	C = X
	D = Y
	goto b
j:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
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
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = k
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 52
	m.StepsLeft = f
	return 0
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	E = ag
	goto d
e:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(c+8)))
	al = *(*int32)(unsafe.Add(a, uint32(c+12)))
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aq = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+36)))
	as = *(*int32)(unsafe.Add(a, uint32(c+40)))
	i = ai
	j = as
	k = ar
	l = aj
	n = ak
	o = al
	p = am
	q = an
	r = ao
	s = ap
	t = aq
	goto f
g:
	m.StepsLeft = f - 1
	au = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, r, s, t, k, j)
	a = m.M
	f = m.StepsLeft
	av = m.G1
	if av == 1 {
		goto j
	}
	G = au
	goto h
i:
	m.StepsLeft = f
	return G
}
func Fn9134(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, L, N, O, P, Q, h, R, S, T, U, x, c, y, f, V int32
	var W, X, Y, Z, aa, ab, g, ac, ad, s, z, e, i, ae, A, B int32
	var af, ag, C, ah, j, ai, aj, ak, t, D, u, E, v, al, am, F int32
	var an, d, ao, G, k, ap, aq, H, I, ar, J, K, as, at, w, au int32
	var av, aw, l, n, o, p, ax, ay, az, aA, aB, aC, q, aD, aE, aF int32
	r = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	x = l0
	c = l1
	y = r
	f = r
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	g = r
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	e = x
	i = y
h:
	ae = m.G1
	A = 0
	if base.B2i32(ae == A)|base.B2i32(g == A) != 0 {
		goto i
	}
	C = i
j:
	ah = m.G1
	if ah != 0 {
		goto k
	}
	j = base.B2i32(c == 2)
l:
	ai = m.G1
	if ai == 0 {
		goto m
	}
	v = j
n:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	d = v
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	k = f
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
t:
	H = d
	I = k
u:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	J = H
	K = I
w:
	as = m.G1
	if as == 0 {
		goto x
	}
	w = e
y:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
A:
	aw = m.G1
	if aw == 0 {
		goto B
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
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = R
	c = U
	y = S
	f = T
	goto d
a:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = p
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 16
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
	g = ab
	goto f
g:
	ad = m.G0
	s = ad - 16
	m.G0 = s
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = z
	e = s
	i = z
	goto h
i:
	B = 0
	m.StepsLeft = b - 1
	af = Fn9100(m, i, B, 4940, 10)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		l = e
		n = i
		o = f
		p = B
		goto a
	}
	C = af
	goto j
k:
	j = C
	goto l
m:
	if j != 0 {
		H = j
		I = f
		goto u
	}
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&31 != 12 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+16)))
	t = ak & -2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18074496 {
		u = 6
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if D != 0 {
		t = D
		goto C
	}
b:
	u = 0
D:
	E = base.B2i32(u == 0)
	if u == 0 {
		J = E
		K = f
		goto w
	}
	v = E
	goto n
o:
	m.StepsLeft = b - 1
	am = Fn4592(m, 28)
	a = m.M
	b = m.StepsLeft
	F = 1
	an = m.G1
	if an == F {
		l = e
		n = v
		o = f
		p = F
		goto a
	}
	d = am
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4940
	*(*int64)(unsafe.Add(a, uint32(d))) = 282020437557249
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	k = G
	goto r
s:
	m.StepsLeft = b - 1
	Fn9099(m, k, d)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		l = e
		n = d
		o = k
		p = 2
		goto a
	}
	goto t
v:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
x:
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	w = at
	goto y
z:
	m.StepsLeft = b - 1
	Fn3993(m, w, 16907419, 0)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		l = w
		n = J
		o = K
		p = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9144(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, L, N, O, P, Q, f, R, S, T, U, V, c, s, g, z int32
	var A, W, X, Y, Z, aa, ab, ac, l, ad, ae, B, d, h, af, ag int32
	var C, D, E, i, n, ah, t, F, ai, G, aj, ak, al, H, am, I int32
	var an, o, p, ao, ap, J, aq, u, ar, as, K, j, q, r, at, au int32
	var av, v, w, x, y, aw, ax, ay, az, aA, aB, k, aC, aD, aE int32
	e = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	c = l0
	s = l1
	g = e
	z = e
	A = e
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	l = e
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	d = z
	h = A
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	E = e
	i = g
	n = d
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
l:
	ai = m.G1
	G = 0
	if base.B2i32(ai == G)|base.B2i32(l == G) != 0 {
		goto m
	}
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	o = c
	p = n
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	u = o
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	j = u
	q = i
	r = p
a:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	av = m.G1
	if av == 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = R
	s = S
	g = V
	z = T
	A = U
	goto d
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = y
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
	m.StepsLeft = b
	return 0
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	l = ac
	goto f
g:
	ae = m.G0
	B = ae - 16
	m.G0 = B
	d = base.B2i32(c == 0)
	h = B
	goto h
i:
	if d != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	if c&3 != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		j = c
		q = g
		r = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	i = C
	n = D
	goto j
k:
	t = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18091604 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if F != 0 {
		t = F
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, n, 18091604)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		v = c
		w = i
		x = n
		y = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = c + 20
	if i&1 != 0 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	I = am
A:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	o = h + 12
	p = an
	goto r
z:
	I = H
	goto A
s:
	m.StepsLeft = b - 1
	ap = Fn7464(m, p, s, o)
	a = m.M
	b = m.StepsLeft
	J = 1
	aq = m.G1
	if aq == J {
		v = o
		w = i
		x = p
		y = J
		goto b
	}
	u = ap
	goto t
u:
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if u != 0 {
		goto B
	}
	K = 10
C:
	m.StepsLeft = b
	return K
B:
	K = as
	goto C
v:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16834362)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		v = j
		w = q
		x = r
		y = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9147(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, N, O, P, Q, R, f, S, T, U, V, W, c, s, g, A int32
	var B, X, Y, Z, aa, ab, ac, ad, l, ae, af, C, d, h, ag, ah int32
	var D, E, F, i, n, ai, t, G, aj, H, ak, al, am, I, an, J int32
	var ao, o, p, ap, aq, K, ar, u, as, at, v, L, j, q, r, au int32
	var av, aw, w, x, y, z, ax, ay, az, aA, aB, aC, k, aD, aE, aF int32
	e = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	s = l1
	g = e
	A = e
	B = e
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	l = e
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	d = A
	h = B
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	F = e
	i = g
	n = d
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	H = 0
	if base.B2i32(aj == H)|base.B2i32(l == H) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	o = c
	p = n
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	u = o
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	j = u
	q = i
	r = p
a:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = S
	s = T
	g = W
	A = U
	B = V
	goto d
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = z
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 20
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
	l = ad
	goto f
g:
	af = m.G0
	C = af - 16
	m.G0 = C
	d = base.B2i32(c == 0)
	h = C
	goto h
i:
	if d != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	if c&3 != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		j = c
		q = g
		r = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = D & -2
	F = E
	i = D
	n = E
	goto j
k:
	t = F
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18091604 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if G != 0 {
		t = G
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, n, 18091604)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		w = c
		x = i
		y = n
		z = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = c + 20
	if i&1 != 0 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	J = an
A:
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	o = h + 12
	p = ao
	goto r
z:
	J = I
	goto A
s:
	m.StepsLeft = b - 1
	aq = Fn7464(m, p, s, o)
	a = m.M
	b = m.StepsLeft
	K = 1
	ar = m.G1
	if ar == K {
		w = o
		x = i
		y = p
		z = K
		goto b
	}
	u = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if u != 0 {
		goto B
	}
	v = 10
C:
	if v == 10 {
		goto D
	}
	L = v
E:
	m.StepsLeft = b
	return L
B:
	v = at
	goto C
D:
	L = 2
	goto E
v:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16834362)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		w = j
		x = q
		y = r
		z = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9149(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, N, O, P, Q, R, f, S, T, U, V, W, c, s, g, z int32
	var A, X, Y, Z, aa, ab, ac, ad, l, ae, af, B, d, h, ag, ah int32
	var C, D, E, i, n, ai, t, F, aj, G, ak, al, am, H, an, I int32
	var ao, o, p, ap, aq, J, ar, u, as, at, K, L, j, q, r, au int32
	var av, aw, v, w, x, y, ax, ay, az, aA, aB, aC, k, aD, aE, aF int32
	e = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	s = l1
	g = e
	z = e
	A = e
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	l = e
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	d = z
	h = A
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	E = e
	i = g
	n = d
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	G = 0
	if base.B2i32(aj == G)|base.B2i32(l == G) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	o = c
	p = n
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	u = o
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	j = u
	q = i
	r = p
a:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = S
	s = T
	g = W
	z = U
	A = V
	goto d
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = y
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 20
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
	l = ad
	goto f
g:
	af = m.G0
	B = af - 16
	m.G0 = B
	d = base.B2i32(c == 0)
	h = B
	goto h
i:
	if d != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	if c&3 != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		j = c
		q = g
		r = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	i = C
	n = D
	goto j
k:
	t = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18091604 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if F != 0 {
		t = F
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, n, 18091604)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		v = c
		w = i
		x = n
		y = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = c + 20
	if i&1 != 0 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	I = an
A:
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	o = h + 12
	p = ao
	goto r
z:
	I = H
	goto A
s:
	m.StepsLeft = b - 1
	aq = Fn7464(m, p, s, o)
	a = m.M
	b = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		v = o
		w = i
		x = p
		y = J
		goto b
	}
	u = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if at != 10 {
		goto B
	}
	K = 0
C:
	if u != 0 {
		goto D
	}
	L = 0
E:
	m.StepsLeft = b
	return L
B:
	K = 6
	goto C
D:
	L = K
	goto E
v:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16834362)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		v = j
		w = q
		x = r
		y = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9154(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, an, ao, ap, aq, ar, o, as, at, au, av, c, f, S, g, aw int32
	var ax, ay, az, aA, aB, aC, h, aD, d, aE, aF, T, U, G, p, e int32
	var aG, q, H, I, aH, V, aI, aJ, J, aK, W, aL, K, aM, aN, r int32
	var i, aO, X, aP, aQ, aR, aS, aT, Y, aU, aV, s, Z, aW, aX, aY int32
	var aZ, a0, a1, a2, aa, a3, a4, L, a5, ab, a6, a7, ac, a8, a9, ba int32
	var bb, bc, bd, be, ad, bf, bg, bh, ae, af, bi, j, bj, bk, t, bl int32
	var ag, bm, bn, bo, bp, bq, u, br, bs, bt, bu, N, O, v, ah, bv int32
	var bw, bx, by, bz, bA, bB, ai, bC, bD, k, P, Q, bE, aj, R, bF int32
	var bG, ak, bH, bI, bJ, bK, bL, bM, bN, w, bO, bP, bQ, al, bR, am int32
	var bS, l, x, y, z, bT, bU, bV, A, B, C, D, E, bW, bX, bY int32
	var bZ, b0, b1, F, b2, b3, b4 int32
	n = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	c = l0
	f = n
	S = n
	g = n
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	h = n
h:
	aD = m.G1
	if aD != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	G = f
	p = d
	e = g
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	I = G
n:
	aH = m.G1
	V = 0
	if base.B2i32(aH == V)|base.B2i32(h == V) != 0 {
		goto o
	}
p:
	aJ = m.G1
	if aJ == 0 {
		goto q
	}
	J = I
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	r = c
	i = p
t:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	j = J
v:
	bj = m.G1
	if bj == 0 {
		goto w
	}
	t = r
x:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	am = t
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	l = am
	x = j
	y = i
	z = e
b:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	bV = m.G1
	if bV == 0 {
		goto D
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
	o = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	au = *(*int32)(unsafe.Add(a, uint32(o)+12))
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = as
	f = av
	S = at
	g = au
	goto f
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = E
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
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
	h = aC
	goto h
i:
	d = S
	goto j
k:
	if d != 0 {
		l = c
		x = f
		y = d
		z = g
		goto b
	}
	if c&3 != 0 {
		l = c
		x = f
		y = d
		z = g
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&31 != 12 {
		l = c
		x = f
		y = d
		z = g
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	G = U
	p = U
	e = T
	goto l
m:
	q = G
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 18091604 {
		J = q
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if H != 0 {
		q = H
		goto E
	}
	I = H
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, p, 18091604)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		A = c
		B = I
		C = p
		D = e
		E = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	W = c + 20
	if e&1 == 0 {
		goto F
	}
	K = W
G:
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	r = K
	i = aN
	goto t
F:
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	K = aL
	goto G
u:
	X = 0
	aP = m.G1
	if aP == 2 {
		goto H
	}
	s = i
	Z = X
I:
	aW = m.G1
	if aW == 2 {
		goto J
	}
	aa = X
K:
	a3 = m.G1
	if a3 == 0 {
		goto L
	}
	L = Z
M:
	a5 = m.G1
	ab = 0
	if base.B2i32(a5 == ab)|base.B2i32(aa == ab) != 0 {
		goto N
	}
	ac = s
O:
	a8 = m.G1
	if a8 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = 1
	bi = m.G1
	if bi == af {
		A = r
		B = J
		C = i
		D = e
		E = af
		goto a
	}
	j = ae
	goto v
H:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 8
	aT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	s = aU
	Z = aV
	goto I
Q:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = L
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 8
	ae = 0
	goto c
J:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aa = a2
	goto K
L:
	a4 = *(*int32)(unsafe.Add(a, _consts[31]))
	L = a4
	goto M
N:
	m.StepsLeft = b - 1
	a6 = Fn3063(m, L, s)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto Q
	}
	ac = a6
	goto O
P:
	ae = ac
	goto c
w:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	t = bk
	goto x
y:
	ag = 0
	bm = m.G1
	if bm == 2 {
		goto R
	}
	N = t
	O = 4984
	v = j
	ah = ag
S:
	bv = m.G1
	if bv == 2 {
		goto T
	}
	ai = ag
U:
	bC = m.G1
	if bC == 0 {
		goto V
	}
	P = O
	Q = ah
W:
	bE = m.G1
	aj = 0
	if base.B2i32(bE == aj)|base.B2i32(ai == aj) != 0 {
		goto X
	}
	ak = v
Y:
	bH = m.G1
	if bH == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bR = m.G1
	if bR == 1 {
		A = t
		B = j
		C = i
		D = e
		E = 2
		goto a
	}
	am = al
	goto z
R:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	N = br
	O = bs
	v = bt
	ah = bu
	goto S
aa:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = R
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(w))) = N
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = Q
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	al = 0
	goto d
T:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ai = bB
	goto U
V:
	bD = m.G0
	k = bD - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = O
	P = k + 8
	Q = k
	goto W
X:
	R = 0
	m.StepsLeft = b - 1
	bF = Fn7479(m, N, 4158, R, P, R)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto aa
	}
	ak = bF
	goto Y
Z:
	m.G0 = Q + 16
	al = ak
	goto d
A:
	m.StepsLeft = b
	return j
B:
	m.StepsLeft = b - 1
	Fn4020(m, l, 16834362)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		A = l
		B = x
		C = y
		D = z
		E = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9155(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, an, ao, ap, aq, ar, o, as, at, au, av, c, f, S, g, aw int32
	var ax, ay, az, aA, aB, aC, h, aD, d, aE, aF, T, U, G, p, e int32
	var aG, q, H, I, aH, V, aI, aJ, J, aK, W, aL, K, aM, aN, r int32
	var i, aO, X, aP, aQ, aR, aS, aT, Y, aU, aV, s, Z, aW, aX, aY int32
	var aZ, a0, a1, a2, aa, a3, a4, L, a5, ab, a6, a7, ac, a8, a9, ba int32
	var bb, bc, bd, be, ad, bf, bg, bh, ae, af, bi, j, bj, bk, t, bl int32
	var ag, bm, bn, bo, bp, bq, u, br, bs, bt, bu, N, O, v, ah, bv int32
	var bw, bx, by, bz, bA, bB, ai, bC, bD, k, P, Q, bE, aj, R, bF int32
	var bG, ak, bH, bI, bJ, bK, bL, bM, bN, w, bO, bP, bQ, al, bR, am int32
	var bS, l, x, y, z, bT, bU, bV, A, B, C, D, E, bW, bX, bY int32
	var bZ, b0, b1, F, b2, b3, b4 int32
	n = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	c = l0
	f = n
	S = n
	g = n
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	h = n
h:
	aD = m.G1
	if aD != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	G = f
	p = d
	e = g
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	I = G
n:
	aH = m.G1
	V = 0
	if base.B2i32(aH == V)|base.B2i32(h == V) != 0 {
		goto o
	}
p:
	aJ = m.G1
	if aJ == 0 {
		goto q
	}
	J = I
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	r = c
	i = p
t:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	j = J
v:
	bj = m.G1
	if bj == 0 {
		goto w
	}
	t = r
x:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	am = t
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	l = am
	x = j
	y = i
	z = e
b:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	bV = m.G1
	if bV == 0 {
		goto D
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
	o = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	au = *(*int32)(unsafe.Add(a, uint32(o)+12))
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = as
	f = av
	S = at
	g = au
	goto f
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = E
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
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
	h = aC
	goto h
i:
	d = S
	goto j
k:
	if d != 0 {
		l = c
		x = f
		y = d
		z = g
		goto b
	}
	if c&3 != 0 {
		l = c
		x = f
		y = d
		z = g
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&31 != 12 {
		l = c
		x = f
		y = d
		z = g
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	G = U
	p = U
	e = T
	goto l
m:
	q = G
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 18091604 {
		J = q
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if H != 0 {
		q = H
		goto E
	}
	I = H
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, p, 18091604)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		A = c
		B = I
		C = p
		D = e
		E = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	W = c + 20
	if e&1 == 0 {
		goto F
	}
	K = W
G:
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	r = K
	i = aN
	goto t
F:
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	K = aL
	goto G
u:
	X = 0
	aP = m.G1
	if aP == 2 {
		goto H
	}
	s = i
	Z = X
I:
	aW = m.G1
	if aW == 2 {
		goto J
	}
	aa = X
K:
	a3 = m.G1
	if a3 == 0 {
		goto L
	}
	L = Z
M:
	a5 = m.G1
	ab = 0
	if base.B2i32(a5 == ab)|base.B2i32(aa == ab) != 0 {
		goto N
	}
	ac = s
O:
	a8 = m.G1
	if a8 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = 1
	bi = m.G1
	if bi == af {
		A = r
		B = J
		C = i
		D = e
		E = af
		goto a
	}
	j = ae
	goto v
H:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 8
	aT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	s = aU
	Z = aV
	goto I
Q:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = L
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 8
	ae = 0
	goto c
J:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aa = a2
	goto K
L:
	a4 = *(*int32)(unsafe.Add(a, _consts[31]))
	L = a4
	goto M
N:
	m.StepsLeft = b - 1
	a6 = Fn3063(m, L, s)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto Q
	}
	ac = a6
	goto O
P:
	ae = ac
	goto c
w:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	t = bk
	goto x
y:
	ag = 0
	bm = m.G1
	if bm == 2 {
		goto R
	}
	N = t
	O = 4985
	v = j
	ah = ag
S:
	bv = m.G1
	if bv == 2 {
		goto T
	}
	ai = ag
U:
	bC = m.G1
	if bC == 0 {
		goto V
	}
	P = O
	Q = ah
W:
	bE = m.G1
	aj = 0
	if base.B2i32(bE == aj)|base.B2i32(ai == aj) != 0 {
		goto X
	}
	ak = v
Y:
	bH = m.G1
	if bH == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bR = m.G1
	if bR == 1 {
		A = t
		B = j
		C = i
		D = e
		E = 2
		goto a
	}
	am = al
	goto z
R:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	N = br
	O = bs
	v = bt
	ah = bu
	goto S
aa:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = R
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(w))) = N
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = Q
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	al = 0
	goto d
T:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ai = bB
	goto U
V:
	bD = m.G0
	k = bD - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = O
	P = k + 8
	Q = k
	goto W
X:
	R = 0
	m.StepsLeft = b - 1
	bF = Fn7479(m, N, 4158, R, P, R)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto aa
	}
	ak = bF
	goto Y
Z:
	m.G0 = Q + 16
	al = ak
	goto d
A:
	m.StepsLeft = b
	return j
B:
	m.StepsLeft = b - 1
	Fn4020(m, l, 16834362)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		A = l
		B = x
		C = y
		D = z
		E = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9159(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, N, O, P, Q, R, f, S, T, U, V, W, c, s, g, A int32
	var B, X, Y, Z, aa, ab, ac, ad, l, ae, af, C, d, h, ag, ah int32
	var D, E, F, i, n, ai, t, G, aj, H, ak, al, am, I, an, J int32
	var ao, o, p, ap, aq, K, ar, u, as, at, v, L, j, q, r, au int32
	var av, aw, w, x, y, z, ax, ay, az, aA, aB, aC, k, aD, aE, aF int32
	e = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	s = l1
	g = e
	A = e
	B = e
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	l = e
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	d = A
	h = B
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	F = e
	i = g
	n = d
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	H = 0
	if base.B2i32(aj == H)|base.B2i32(l == H) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	o = c
	p = n
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	u = o
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	j = u
	q = i
	r = p
a:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = S
	s = T
	g = W
	A = U
	B = V
	goto d
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = z
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 20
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
	l = ad
	goto f
g:
	af = m.G0
	C = af - 16
	m.G0 = C
	d = base.B2i32(c == 0)
	h = C
	goto h
i:
	if d != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	if c&3 != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		j = c
		q = g
		r = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = D & -2
	F = E
	i = D
	n = E
	goto j
k:
	t = F
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18091676 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if G != 0 {
		t = G
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, n, 18091676)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		w = c
		x = i
		y = n
		z = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = c + 20
	if i&1 != 0 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	J = an
A:
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	o = h + 12
	p = ao
	goto r
z:
	J = I
	goto A
s:
	m.StepsLeft = b - 1
	aq = Fn7464(m, p, s, o)
	a = m.M
	b = m.StepsLeft
	K = 1
	ar = m.G1
	if ar == K {
		w = o
		x = i
		y = p
		z = K
		goto b
	}
	u = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if u != 0 {
		goto B
	}
	v = 10
C:
	if v == 10 {
		goto D
	}
	L = v
E:
	m.StepsLeft = b
	return L
B:
	v = at
	goto C
D:
	L = 2
	goto E
v:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16834271)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		w = j
		x = q
		y = r
		z = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9161(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, L, N, O, P, Q, f, R, S, T, U, V, c, s, g, z int32
	var A, W, X, Y, Z, aa, ab, ac, l, ad, ae, B, d, h, af, ag int32
	var C, D, E, i, n, ah, t, F, ai, G, aj, ak, al, H, am, I int32
	var an, o, p, ao, ap, J, aq, u, ar, as, K, j, q, r, at, au int32
	var av, v, w, x, y, aw, ax, ay, az, aA, aB, k, aC, aD, aE int32
	e = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	c = l0
	s = l1
	g = e
	z = e
	A = e
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	l = e
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	d = z
	h = A
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	E = e
	i = g
	n = d
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
l:
	ai = m.G1
	G = 0
	if base.B2i32(ai == G)|base.B2i32(l == G) != 0 {
		goto m
	}
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	o = c
	p = n
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	u = o
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	j = u
	q = i
	r = p
a:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	av = m.G1
	if av == 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = R
	s = S
	g = V
	z = T
	A = U
	goto d
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = y
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
	m.StepsLeft = b
	return 0
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	l = ac
	goto f
g:
	ae = m.G0
	B = ae - 16
	m.G0 = B
	d = base.B2i32(c == 0)
	h = B
	goto h
i:
	if d != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	if c&3 != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		j = c
		q = g
		r = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	i = C
	n = D
	goto j
k:
	t = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18091676 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if F != 0 {
		t = F
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, n, 18091676)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		v = c
		w = i
		x = n
		y = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = c + 20
	if i&1 != 0 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	I = am
A:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	o = h + 12
	p = an
	goto r
z:
	I = H
	goto A
s:
	m.StepsLeft = b - 1
	ap = Fn7466(m, p, s, o)
	a = m.M
	b = m.StepsLeft
	J = 1
	aq = m.G1
	if aq == J {
		v = o
		w = i
		x = p
		y = J
		goto b
	}
	u = ap
	goto t
u:
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if u != 0 {
		goto B
	}
	K = 2
C:
	m.StepsLeft = b
	return K
B:
	K = as
	goto C
v:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16834271)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		v = j
		w = q
		x = r
		y = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9162(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, N, O, P, Q, R, f, S, T, U, V, W, c, s, g, z int32
	var A, X, Y, Z, aa, ab, ac, ad, l, ae, af, B, d, h, ag, ah int32
	var C, D, E, i, n, ai, t, F, aj, G, ak, al, am, H, an, I int32
	var ao, o, p, ap, aq, J, ar, u, as, at, K, L, j, q, r, au int32
	var av, aw, v, w, x, y, ax, ay, az, aA, aB, aC, k, aD, aE, aF int32
	e = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	s = l1
	g = e
	z = e
	A = e
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	l = e
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	d = z
	h = A
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	E = e
	i = g
	n = d
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	G = 0
	if base.B2i32(aj == G)|base.B2i32(l == G) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	o = c
	p = n
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	u = o
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	j = u
	q = i
	r = p
a:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = S
	s = T
	g = W
	z = U
	A = V
	goto d
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = y
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 20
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
	l = ad
	goto f
g:
	af = m.G0
	B = af - 16
	m.G0 = B
	d = base.B2i32(c == 0)
	h = B
	goto h
i:
	if d != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	if c&3 != 0 {
		j = c
		q = g
		r = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		j = c
		q = g
		r = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	i = C
	n = D
	goto j
k:
	t = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18091676 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if F != 0 {
		t = F
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, n, 18091676)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		v = c
		w = i
		x = n
		y = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = c + 20
	if i&1 != 0 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	I = an
A:
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	o = h + 12
	p = ao
	goto r
z:
	I = H
	goto A
s:
	m.StepsLeft = b - 1
	aq = Fn7464(m, p, s, o)
	a = m.M
	b = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		v = o
		w = i
		x = p
		y = J
		goto b
	}
	u = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	if at != 10 {
		goto B
	}
	K = 0
C:
	if u != 0 {
		goto D
	}
	L = 0
E:
	m.StepsLeft = b
	return L
B:
	K = 6
	goto C
D:
	L = K
	goto E
v:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16834271)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		v = j
		w = q
		x = r
		y = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, B, C, D, E, F, c, G, H, I, J, K, L, N, O, P int32
	var Q, g, j, k, l, n, o, p, q, r, t, R, S, T, U, V int32
	var W, X, u, Y, v, e, w, Z, aa, s, x, y, h, ab, z, ac int32
	var ad, A, b, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var ap, aq, ar int64
	i = 0
	B = m.G1
	if B == 2 {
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
	t = i
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	u = i
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	e = t
	w = i
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
i:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(u == z) != 0 {
		goto j
	}
	A = e
k:
	b = A
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 40
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = G
	j = Q
	k = H
	l = I
	n = J
	o = K
	p = L
	q = N
	r = O
	t = P
	goto c
n:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 40
	m.StepsLeft = f
	return 0
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v
	w = base.B2i32(v == 0)
	goto g
h:
	if w != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = aa - s
	y = e + s
	h = (-12 - y) & 3
	if uint32(x) < uint32(h) {
		goto a
	}
	if !(uint32(x-h) < 44) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + s + 44
		b = h + (y + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ac = Fn9182(m, g, 44, 4)
	a = m.M
	f = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto n
	}
	A = ac
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	af = 99
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	ap = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn9298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, A, B, C, D, E, c, F, G, H, I, J, K, L, N, O int32
	var g, j, k, l, n, o, p, s, q, P, Q, R, S, T, U, V int32
	var t, W, u, e, v, X, Y, r, w, x, h, Z, y, aa, ab, z int32
	var b, ac, ad, ae, af, ag, ah, ai, aj, d, ak, al, am int32
	var an, ao, ap, aq, ar int64
	i = 0
	A = m.G1
	if A == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	s = i
	q = 16
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	t = i
e:
	W = m.G1
	if W == 0 {
		goto f
	}
	e = s
	v = i
g:
	X = m.G1
	if X == 0 {
		goto h
	}
i:
	Z = m.G1
	y = 0
	if base.B2i32(Z == y)|base.B2i32(t == y) != 0 {
		goto j
	}
	z = e
k:
	b = z
l:
	ac = m.G1
	if ac == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 36
	E = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = F
	j = O
	k = H
	l = I
	n = J
	o = K
	p = L
	s = N
	q = G
	goto c
n:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 36
	m.StepsLeft = f
	return 0
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	t = V
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	e = u
	v = base.B2i32(u == 0)
	goto g
h:
	if v != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	r = *(*int32)(unsafe.Add(a, uint32(e+8)))
	w = Y - r
	x = e + r
	h = (-12 - x) & 3
	if uint32(w) < uint32(h) {
		goto a
	}
	if !(uint32(w-h) < 48) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + r + 48
		b = h + (x + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	aa = Fn9182(m, g, 48, 4)
	a = m.M
	f = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto n
	}
	z = aa
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(q)
	ad = 151
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ad)
	an = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	m.StepsLeft = f
	return b
}
func Fn9556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a7, a8, a9, ba, bb, d, bc, bd, be, bf, bg, bh, bi, bj, c int32
	var K, L, u, v, aB, aC, aD, bk, bl, bm, bn, bo, bp, bq, N, br int32
	var bs, aE, O, bt, bu, i, P, Q, R, S, w, T, aF, U, V, bv int32
	var n, W, aG, bw, bx, x, r, aH, aI, e, by, s, X, y, Y, aJ int32
	var Z, aa, bz, f, ab, aK, z, bA, ac, aL, bB, ad, A, aM, aN, ae int32
	var af, bC, bD, bE, j, ag, ah, ai, aj, B, ak, aO, al, am, bF, o int32
	var an, aP, bG, bH, C, t, aQ, aR, k, bI, D, ao, E, ap, aS, aq int32
	var ar, bJ, l, as, bK, bL, at, F, aT, aU, aV, aW, aX, aY, p, G int32
	var au, aZ, g, av, bM, a0, H, I, J, bN, a1, bO, bP, aw, ax, ay int32
	var bQ, bR, bS, az, aA, bT, a2, bU, bV, a3, a4, a5, a6, bW, bX, bY int32
	var bZ, b0, b1, h, b2, b3, b4 int32
	var b5 int64
	_, _, _, _ = bv, bz, bF, bJ
	q = 0
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	c = l0
	K = l1
	L = l2
	u = l3
	v = l4
	aB = q
	aC = q
	aD = q
k:
	bk = m.G1
	if bk == 2 {
		goto l
	}
	N = q
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	p = K
	G = L
	au = aB
	aZ = q
	g = aC
	av = aD
o:
	bM = m.G1
	if bM == 0 {
		goto p
	}
	H = c
	I = G
	J = u
q:
	bN = m.G1
	a1 = 0
	if base.B2i32(bN == a1)|base.B2i32(N == a1) != 0 {
		goto r
	}
s:
	bP = m.G1
	if bP == 0 {
		goto a
	}
	aw = H
	ax = I
	ay = J
t:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
	az = aw
	aA = ax
v:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(N == 1) != 0 {
		goto w
	}
a:
	bV = m.G1
	if bV == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 32
	bb = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c = bc
	K = bd
	L = be
	u = bf
	v = bg
	aB = bj
	aC = bh
	aD = bi
	goto k
b:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = a6
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = au
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 32
	m.StepsLeft = b
	return
l:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	N = bq
	goto m
n:
	bs = m.G0
	aE = bs - 16
	m.G0 = aE
	O = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if O == 0 {
		goto z
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+8)))
	i = K - bu
	P = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if P == 0 {
		e = i
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if S == R {
		x = R
		r = i
		goto d
	}
	w = R
	T = S
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 1
	U = int32(uint32(T-w)>>(uint(aF)%32)) + w
	V = *(*int32)(unsafe.Add(a, uint32(Q+U<<3)))
	bv = base.B2i32(uint32(i) < uint32(V))
	if uint32(i) < uint32(V) {
		goto B
	}
	n = U + aF
C:
	if uint32(i) < uint32(V) {
		goto D
	}
	W = T
E:
	if uint32(n) < uint32(W) {
		w = n
		T = W
		goto A
	}
	if n == 0 {
		goto F
	}
	aG = Q + n<<3
	bw = *(*int32)(unsafe.Add(a, uint32(aG-8)))
	bx = *(*int32)(unsafe.Add(a, uint32(aG-4)))
	x = n
	r = i - bw + bx
d:
	if uint32(S) <= uint32(x) {
		e = r
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(Q+x<<3+4)))
	if uint32(r) < uint32(aH) {
		goto G
	}
	aI = aH
H:
	e = aI
c:
	by = *(*int32)(unsafe.Add(a, uint32(c+28)))
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	X = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if X == 0 {
		goto e
	}
	y = 0
	Y = X
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 1
	Z = int32(uint32(Y-y)>>(uint(aJ)%32)) + y
	aa = *(*int32)(unsafe.Add(a, uint32(s+Z<<3)))
	bz = base.B2i32(uint32(e) < uint32(aa))
	if uint32(e) < uint32(aa) {
		goto J
	}
	f = Z + aJ
K:
	if uint32(e) < uint32(aa) {
		goto L
	}
	ab = Y
M:
	if uint32(f) < uint32(ab) {
		y = f
		Y = ab
		goto I
	}
	if f == 0 {
		z = f
		goto N
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s+f<<3-8)))
	if aK != e {
		ac = f
		aL = aK
		goto O
	}
	z = f - 1
N:
	if z == 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(s+z<<3-8)))
	ac = z
	aL = bA
O:
	bB = *(*int32)(unsafe.Add(a, uint32(s+ac<<3-4)))
	ad = ac
	A = bB + (e - aL)
P:
	if uint32(X) <= uint32(ad) {
		ae = A
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s+ad<<3+4)))
	if uint32(A) < uint32(aM) {
		goto Q
	}
	aN = aM
R:
	ae = aN
f:
	af = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if af == 0 {
		goto S
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	j = L - bE
	ag = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if ag == 0 {
		k = j
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if aj == ai {
		C = ai
		t = j
		goto h
	}
	B = ai
	ak = aj
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 1
	al = int32(uint32(ak-B)>>(uint(aO)%32)) + B
	am = *(*int32)(unsafe.Add(a, uint32(ah+al<<3)))
	bF = base.B2i32(uint32(j) < uint32(am))
	if uint32(j) < uint32(am) {
		goto U
	}
	o = al + aO
V:
	if uint32(j) < uint32(am) {
		goto W
	}
	an = ak
X:
	if uint32(o) < uint32(an) {
		B = o
		ak = an
		goto T
	}
	if o == 0 {
		goto Y
	}
	aP = ah + o<<3
	bG = *(*int32)(unsafe.Add(a, uint32(aP-8)))
	bH = *(*int32)(unsafe.Add(a, uint32(aP-4)))
	C = o
	t = j - bG + bH
h:
	if uint32(aj) <= uint32(C) {
		k = t
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ah+C<<3+4)))
	if uint32(t) < uint32(aQ) {
		goto Z
	}
	aR = aQ
aa:
	k = aR
g:
	bI = *(*int32)(unsafe.Add(a, uint32(c+28)))
	D = *(*int32)(unsafe.Add(a, uint32(af)))
	ao = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if ao == 0 {
		goto i
	}
	E = 0
	ap = ao
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 1
	aq = int32(uint32(ap-E)>>(uint(aS)%32)) + E
	ar = *(*int32)(unsafe.Add(a, uint32(D+aq<<3)))
	bJ = base.B2i32(uint32(k) < uint32(ar))
	if uint32(k) < uint32(ar) {
		goto ac
	}
	l = aq + aS
ad:
	if uint32(k) < uint32(ar) {
		goto ae
	}
	as = ap
af:
	if uint32(l) < uint32(as) {
		E = l
		ap = as
		goto ab
	}
	if l == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(D+l<<3-8)))
	bL = *(*int32)(unsafe.Add(a, uint32(D+l<<3-4)))
	at = l
	F = bL + (k - bK)
ag:
	if uint32(ao) <= uint32(at) {
		aV = F
		goto ah
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D+at<<3+4)))
	if uint32(F) < uint32(aT) {
		goto ai
	}
	aU = aT
aj:
	aV = aU
ah:
	aW = aV
ak:
	aX = c + 62
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	p = ae
	G = aW
	au = aY
	aZ = base.B2i32(aY != 8)
	g = aE
	av = aX
	goto o
z:
	bt = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ae = bt
	goto f
B:
	n = w
	goto C
D:
	W = U
	goto E
F:
	x = 0
	r = i
	goto d
G:
	aI = r
	goto H
e:
	ad = 0
	A = e + by
	goto P
J:
	f = y
	goto K
L:
	ab = Z
	goto M
Q:
	aN = A
	goto R
S:
	bC = *(*int32)(unsafe.Add(a, uint32(c+32)))
	bD = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aW = bD + bC
	goto ak
U:
	o = B
	goto V
W:
	an = al
	goto X
Y:
	C = 0
	t = j
	goto h
Z:
	aR = t
	goto aa
i:
	at = 0
	F = k + bI
	goto ag
ac:
	l = E
	goto ad
ae:
	as = aq
	goto af
ai:
	aU = F
	goto aj
p:
	if aZ != 0 {
		aw = c
		ax = G
		ay = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	b5 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = b5
	H = a0 + 276
	I = G - p
	J = a0 + 4
	goto q
r:
	m.StepsLeft = b - 1
	Fn9231(m, J, H, p, I, 253, g)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		a3 = H
		a4 = I
		a5 = J
		a6 = 0
		goto b
	}
	goto s
u:
	bR = au + 1
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	az = bS
	aA = ax - p
	goto v
w:
	m.StepsLeft = b - 1
	Fn9548(m, az, p, aA, ay, v)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	bU = m.G1
	if bU == a2 {
		a3 = az
		a4 = aA
		a5 = ay
		a6 = a2
		goto b
	}
	goto a
x:
	m.G0 = g + 16
	goto y
}
func Fn9591(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, v, w, x, y, z, h, A, B, d, e, C, D, E, F, G int32
	var H, I, i, J, K, j, k, L, l, n, N, O, P, Q, R, S int32
	var T, o, U, V, W, X, Y, Z, aa, p, ab, ac, c, f, ad, q int32
	var ae, af, ag, ah, ai, aj, ak, al, r, am, an, ao, ap, aq, ar, as int32
	var at, s, au, t, av, aw, ax, ay, az, aA, u, aB, aC, aD int32
	_ = ae
	g = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	d = l0
	e = l1
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	i = g
d:
	J = m.G1
	K = m.G1
	if K != 0 {
		goto e
	}
	j = base.B2i32(4294967125 < uint32(e-171))
f:
	if j != 0 {
		goto g
	}
	k = 1
h:
	if k != 0 {
		goto i
	}
j:
	at = m.G1
	if at == 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
a:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 8
	z = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = A
	e = B
	goto b
m:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 8
	m.StepsLeft = b
	return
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
	j = g
	goto f
g:
	k = J
	goto h
i:
	L = m.G1
	l = 0
	if base.B2i32(L == l)|base.B2i32(i == l) != 0 {
		goto n
	}
o:
	as = m.G1
	if as == 0 {
		goto p
	}
	goto j
n:
	n = 0
	N = m.G1
	if N == 2 {
		goto q
	}
	o = n
r:
	U = m.G1
	if U == 2 {
		goto s
	}
	p = n
t:
	ab = m.G1
	if ab == 0 {
		goto u
	}
	f = o
v:
	ad = m.G1
	q = 0
	if base.B2i32(ad == q)|base.B2i32(p == q) != 0 {
		goto w
	}
x:
	ag = m.G1
	if ag == 0 {
		goto y
	}
z:
	ar = m.G1
	if ar == 1 {
		goto m
	}
	goto o
q:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	o = T
	goto r
A:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + r
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + r
	goto z
s:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	p = aa
	goto t
u:
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 723
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16859501
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16908607
	*(*int32)(unsafe.Add(a, uint32(c))) = 16983047
	f = c
	goto v
w:
	m.StepsLeft = b - 1
	ae = Fn9809(m, 18694048, 17011899, f)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto A
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	s = e << 1
	au = int32(*(*uint16)(unsafe.Add(a, uint32(s)+uint32(_consts[85]))))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s)+uint32(_consts[86]))))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au - t
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 18107472
	goto l
}
func Fn9785(m *base.Module, l0 float64) float64 {
	var a, k, l, d int64
	var n, e, f, o int32
	var p, q, b, g, h, r, s, t, i, j, c, u, v float64
	a = base.I64_reinterpret_f64(l0)
	if a <= 4503599627370495 {
		goto c
	}
	if 9218868437227405311 < uint64(a) {
		v = l0
		goto b
	}
	n = -1023
	k = int64(uint64(a) >> 32)
	if k != 1072693248 {
		goto d
	}
	if base.I32_wrap_i64(a) != 0 {
		d = a
		e = n
		f = 1072693248
		goto a
	}
	return float64(0)
b:
	return v
a:
	o = f + 614242
	p = base.F64_convert_i32_s(int32(uint32(o)>>20) + e)
	q = base.F64_mul(p, float64(0.30102999566361177))
	b = base.F64_add(base.F64_reinterpret_i64(d&4294967295|base.I64_extend_i32_u(o&1048575+1072079006)<<32), float64(-1))
	g = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, g)) & -4294967296)
	r = float64(0.4342944818781689)
	s = base.F64_mul(h, r)
	t = base.F64_add(q, s)
	i = base.F64_div(b, base.F64_add(b, float64(2)))
	j = base.F64_mul(i, i)
	c = base.F64_mul(j, j)
	u = base.F64_add(base.F64_mul(i, base.F64_add(g, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(j, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(b, h), g))
	v = base.F64_add(t, base.F64_add(base.F64_add(s, base.F64_sub(q, t)), base.F64_add(base.F64_mul(u, r), base.F64_add(base.F64_mul(p, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(u, h), float64(2.5082946711645275e-11))))))
	goto b
e:
	l = base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))
	d = l
	e = -1077
	f = base.I32_wrap_i64(int64(uint64(l) >> 32))
	goto a
c:
	if base.F64_eq(l0, float64(0)) != 0 {
		goto f
	}
	if 0 <= a {
		goto e
	}
	return base.F64_div(base.F64_sub(l0, l0), float64(0))
f:
	return base.F64_div(float64(-1), base.F64_mul(l0, l0))
d:
	d = a
	e = n
	f = base.I32_wrap_i64(k)
	goto a
}
func Fn9815(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a4, a5, a6, a7, a8, n, a9, ba, bb, bc, bd, c, ai, aj, ak int32
	var al, be, bf, bg, bh, bi, bj, bk, h, bl, am, bm, an, bn, bo, bp int32
	var o, d, G, H, bq, br, bs, x, bt, y, bu, ao, z, bv, I, i int32
	var ap, aq, ar, as, J, at, au, av, K, aw, ax, bw, p, ay, j, bx int32
	var az, aA, by, bz, L, bA, aB, bB, bC, bD, bE, bF, N, bG, bH, bI int32
	var q, e, aC, bJ, bK, bL, bM, bN, bO, bP, aD, bQ, O, bR, P, bS int32
	var Q, bT, aE, bU, bV, aF, bW, bX, bY, bZ, b0, b1, b2, R, b3, b4 int32
	var b5, S, aG, b6, T, b7, aH, b8, b9, ca, cb, cc, U, cd, ce, cf int32
	var r, f, aI, cg, ch, ci, cj, ck, cl, cm, aJ, cn, V, co, W, cp int32
	var X, cq, aK, cr, cs, aL, ct, cu, cv, cw, cx, cy, cz, Y, cA, cB int32
	var cC, Z, cD, aM, aa, A, cE, cF, B, cG, C, cH, aN, D, cI, ab int32
	var k, aO, aP, aQ, aR, ac, aS, aT, aU, ad, aV, aW, cJ, s, aX, E int32
	var cK, aY, cL, cM, cN, aZ, cO, cP, cQ, cR, cS, ae, cT, cU, cV, F int32
	var g, a0, cW, cX, cY, cZ, c0, c1, c2, a1, c3, a2, c4, af, c5, ag int32
	var c6, a3, c7, c8, c9, da, db, dc, dd, de, df, ah, dg, dh, di, dj int32
	var dk, t, u, v, dl, dm, dn, do, dp, dq, w, dr, ds, dt int32
	_, _ = cL, c7
	l = 0
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	c = l0
	ai = l
	aj = l
	ak = l
	al = l
k:
	be = m.G1
	if be == 2 {
		goto l
	}
	h = l
m:
	bl = m.G1
	if bl == 0 {
		goto n
	}
	o = ai
	d = aj
	G = ak
	H = al
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	j = o
q:
	bx = m.G1
	az = 0
	if base.B2i32(bx == az)|base.B2i32(h == az) != 0 {
		goto r
	}
	L = c
s:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	T = L
u:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	aM = T
w:
	aa = aM
	A = j
i:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	E = aa
y:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
A:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(h == 4) != 0 {
		goto B
	}
C:
	dk = m.G1
	if dk == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 20
	a8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = a9
	ai = bd
	aj = ba
	ak = bb
	al = bc
	goto k
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = v
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(w))) = t
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = H
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 20
	m.StepsLeft = b
	return
l:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	h = bk
	goto m
n:
	am = *(*int32)(unsafe.Add(a, _consts[36]))
	bm = *(*int32)(unsafe.Add(a, _consts[87]))
	if bm != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 18890564
F:
	if uint32(am) <= 76 {
		goto G
	}
	an = 0
H:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[88]))))
	bo = *(*int32)(unsafe.Add(a, _consts[89]))
	bp = *(*int32)(unsafe.Add(a, _consts[90]))
	o = base.B2i32(c == 0)
	d = bn + 18664880
	G = bo
	H = bp
	goto o
G:
	an = am
	goto H
p:
	if o != 0 {
		aa = c
		A = o
		goto i
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if br == 0 {
		aa = c
		A = o
		goto i
	}
	if c&3 == 0 {
		i = c
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bs == 0 {
		goto I
	}
	x = c + 1
	if x&3 == 0 {
		i = x
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bt == 0 {
		p = x
		goto c
	}
	y = c + 2
	if y&3 == 0 {
		i = y
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bu == 0 {
		p = y
		goto c
	}
	ao = 3
	z = c + ao
	if z&ao == 0 {
		i = z
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bv == 0 {
		p = z
		goto c
	}
	I = c + 4
	if I&3 != 0 {
		p = I
		goto c
	}
	i = I
b:
	ap = i - 5
	aq = i - 4
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 4
	as = ap + ar
	J = aq + ar
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	au = -2139062144
	if (16843008-at|at)&au == au {
		ap = as
		aq = J
		goto J
	}
	av = as
	K = J
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 1
	ax = av + aw
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bw != 0 {
		av = ax
		K = K + aw
		goto K
	}
	p = ax
c:
	ay = p - c
L:
	j = ay
	goto q
I:
	ay = 0
	goto L
r:
	aA = 1
	m.StepsLeft = b - 1
	by = Fn9814(m, c, j, aA, 18694048)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == aA {
		t = c
		u = j
		v = 0
		goto a
	}
	L = by
	goto s
t:
	aB = 0
	bB = m.G1
	if bB == 2 {
		goto M
	}
	q = 58
	e = 18694048
	aC = aB
N:
	bJ = m.G1
	if bJ == 2 {
		goto O
	}
	aD = aB
P:
	bQ = m.G1
	if bQ == 0 {
		goto Q
	}
	Q = aC
R:
	bT = m.G1
	aE = 0
	if base.B2i32(bT == aE)|base.B2i32(aD == aE) != 0 {
		goto S
	}
	aF = q
T:
	bW = m.G1
	if bW == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = 1
	b6 = m.G1
	if b6 == aG {
		t = L
		u = j
		v = aG
		goto a
	}
	T = S
	goto u
M:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	bH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	q = bG
	e = bI
	aC = bH
	goto N
V:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	S = 0
	goto f
O:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aD = bP
	goto P
Q:
	O = q & 255
	bR = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if O == bR {
		goto W
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if P != bS {
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = P + 1
		*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(q)
		S = O
		goto f
	}
W:
	Q = O
	goto R
S:
	m.StepsLeft = b - 1
	bU = Fn9810(m, e, Q)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto V
	}
	aF = bU
	goto T
U:
	S = aF
	goto f
v:
	aH = 0
	b8 = m.G1
	if b8 == 2 {
		goto X
	}
	r = 32
	f = 18694048
	aI = aH
Y:
	cg = m.G1
	if cg == 2 {
		goto Z
	}
	aJ = aH
aa:
	cn = m.G1
	if cn == 0 {
		goto ab
	}
	X = aI
ac:
	cq = m.G1
	aK = 0
	if base.B2i32(cq == aK)|base.B2i32(aJ == aK) != 0 {
		goto ad
	}
	aL = r
ae:
	ct = m.G1
	if ct == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cD = m.G1
	if cD == 1 {
		t = T
		u = j
		v = 2
		goto a
	}
	aM = Z
	goto w
X:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(U)))
	ce = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	r = cd
	f = cf
	aI = ce
	goto Y
ag:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = r
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 12
	Z = 0
	goto g
Z:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aJ = cm
	goto aa
ab:
	V = r & 255
	co = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if V == co {
		goto ah
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if W != cp {
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = W + 1
		*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(r)
		Z = V
		goto g
	}
ah:
	X = V
	goto ac
ad:
	m.StepsLeft = b - 1
	cr = Fn9810(m, f, X)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto ag
	}
	aL = cr
	goto ae
af:
	Z = aL
	goto g
x:
	if d&3 == 0 {
		k = d
		goto d
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cF == 0 {
		goto ai
	}
	B = d + 1
	if B&3 == 0 {
		k = B
		goto d
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cG == 0 {
		s = B
		goto e
	}
	C = d + 2
	if C&3 == 0 {
		k = C
		goto d
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cH == 0 {
		s = C
		goto e
	}
	aN = 3
	D = d + aN
	if D&aN == 0 {
		k = D
		goto d
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cI == 0 {
		s = D
		goto e
	}
	ab = d + 4
	if ab&3 != 0 {
		s = ab
		goto e
	}
	k = ab
d:
	aO = k - 5
	aP = k - 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 4
	aR = aO + aQ
	ac = aP + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	aT = -2139062144
	if (16843008-aS|aS)&aT == aT {
		aO = aR
		aP = ac
		goto aj
	}
	aU = aR
	ad = ac
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 1
	aW = aU + aV
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cJ != 0 {
		aU = aW
		ad = ad + aV
		goto ak
	}
	s = aW
e:
	aX = s - d
al:
	E = aX
	goto y
ai:
	aX = 0
	goto al
z:
	aY = 1
	m.StepsLeft = b - 1
	cL = Fn9814(m, d, E, aY, 18694048)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == aY {
		t = E
		u = A
		v = 3
		goto a
	}
	goto A
B:
	aZ = 0
	cO = m.G1
	if cO == 2 {
		goto am
	}
	F = 10
	g = 18694048
	a0 = aZ
an:
	cW = m.G1
	if cW == 2 {
		goto ao
	}
	a1 = aZ
ap:
	c3 = m.G1
	if c3 == 0 {
		goto aq
	}
	ag = a0
ar:
	c6 = m.G1
	a3 = 0
	if base.B2i32(c6 == a3)|base.B2i32(a1 == a3) != 0 {
		goto as
	}
at:
	c9 = m.G1
	if c9 == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dj = m.G1
	if dj == 1 {
		t = E
		u = A
		v = 4
		goto a
	}
	goto C
am:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 12
	cS = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	cU = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	F = cT
	g = cV
	a0 = cU
	goto an
au:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = F
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	goto h
ao:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a1 = c2
	goto ap
aq:
	a2 = F & 255
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if a2 == c4 {
		goto av
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if af != c5 {
		*(*int32)(unsafe.Add(a, uint32(g)+20)) = af + 1
		*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(F)
		goto h
	}
av:
	ag = a2
	goto ar
as:
	m.StepsLeft = b - 1
	c7 = Fn9810(m, g, ag)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto au
	}
	goto at
D:
	*(*int32)(unsafe.Add(a, _consts[90])) = H
	*(*int32)(unsafe.Add(a, _consts[89])) = G
	goto E
}
func Fn9839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var l, T, U, V, y, n, W, X, o, Y, Z, z, aa, p, ab, ac int32
	var q, ad, J, A, r, ae, af, s, ag, ah, ai, d, c, e, g, aD int32
	var B, C, K, L, aj, N, ak, al, O, t, u, v, h, i, j, D int32
	var E, am, an, P, ao, ap, aq, w, F, aE, ar, f, aF, G, aG, H int32
	var aH, as, I, aI, Q, k, at, au, av, aw, R, ax, ay, az, S, aA int32
	var aB, aJ, x, aC int32
	if l2 == 0 {
		goto h
	}
	l = l2 - 1
	if (l0^l1)&3 != 0 {
		goto i
	}
	T = 0
	if l1&3 == T {
		goto g
	}
	if l == 0 {
		goto g
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(U)
	if U == 0 {
		goto j
	}
	V = 1
	y = l0 + V
	n = l2 - 2
	W = 0
	X = base.B2i32(n != W)
	o = l1 + V
	if o&3 == W {
		d = y
		c = o
		e = n
		g = X
		goto a
	}
	if n == 0 {
		d = y
		c = o
		e = n
		g = X
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(Y)
	if Y == 0 {
		h = y
		i = o
		j = n
		goto b
	}
	Z = 2
	z = l0 + Z
	aa = 3
	p = l2 - aa
	ab = 0
	ac = base.B2i32(p != ab)
	q = l1 + Z
	if q&aa == ab {
		d = z
		c = q
		e = p
		g = ac
		goto a
	}
	if p == 0 {
		d = z
		c = q
		e = p
		g = ac
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ad)
	if ad == 0 {
		h = z
		i = q
		j = p
		goto b
	}
	J = 3
	A = l0 + J
	r = l2 - 4
	ae = 0
	af = base.B2i32(r != ae)
	s = l1 + J
	if s&J == ae {
		d = A
		c = s
		e = r
		g = af
		goto a
	}
	if r == 0 {
		d = A
		c = s
		e = r
		g = af
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ag)
	if ag == 0 {
		h = A
		i = s
		j = r
		goto b
	}
	ah = 4
	ai = l2 - 5
	d = l0 + ah
	c = l1 + ah
	e = ai
	g = base.B2i32(ai != 0)
a:
	if g == 0 {
		w = d
		F = c
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aD == 0 {
		t = d
		u = c
		v = e
		goto f
	}
	if uint32(e) < 4 {
		t = d
		u = c
		v = e
		goto f
	}
	B = d
	C = c
	K = e
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	aj = -2139062144
	if (16843008-L|L)&aj != aj {
		h = B
		i = C
		j = K
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L
	N = 4
	ak = B + N
	al = C + N
	O = K - N
	if 3 < uint32(O) {
		B = ak
		C = al
		K = O
		goto k
	}
	t = ak
	u = al
	v = O
f:
	if v == 0 {
		w = t
		F = u
		goto e
	}
	h = t
	i = u
	j = v
b:
	D = h
	E = i
	am = j
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(an)
	if an == 0 {
		w = D
		F = E
		goto e
	}
	P = 1
	ao = D + P
	ap = E + P
	aq = am - P
	if aq != 0 {
		D = ao
		E = ap
		am = aq
		goto l
	}
	w = ao
	F = ap
e:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aE)
	ar = w
	f = F
m:
	if f&3 == 0 {
		k = f
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aF == 0 {
		goto n
	}
	G = f + 1
	if G&3 == 0 {
		k = G
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aG == 0 {
		x = G
		goto d
	}
	H = f + 2
	if H&3 == 0 {
		k = H
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aH == 0 {
		x = H
		goto d
	}
	as = 3
	I = f + as
	if I&as == 0 {
		k = I
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aI == 0 {
		x = I
		goto d
	}
	Q = f + 4
	if Q&3 != 0 {
		x = Q
		goto d
	}
	k = Q
c:
	at = k - 5
	au = k - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 4
	aw = at + av
	R = au + av
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	ay = -2139062144
	if (16843008-ax|ax)&ay == ay {
		at = aw
		au = R
		goto o
	}
	az = aw
	S = R
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 1
	aB = az + aA
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aJ != 0 {
		az = aB
		S = S + aA
		goto p
	}
	x = aB
d:
	aC = x - f
q:
	m.StepsLeft = b
	return aC + (ar - l0)
h:
	ar = l0
	f = l1
	goto m
i:
	t = l0
	u = l1
	v = l
	goto f
g:
	d = l0
	c = l1
	e = l
	g = base.B2i32(l != T)
	goto a
j:
	h = l0
	i = l1
	j = l
	goto b
n:
	aC = 0
	goto q
}
