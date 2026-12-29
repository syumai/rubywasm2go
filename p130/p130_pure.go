package p130

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p120"
	"math"
	"unsafe"
)

func Fn84(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, V, W, X, Y, Z, r, aa, ab, ac, ad, c, i, j, I, ae int32
	var af, ag, ah, ai, aj, ak, k, al, e, am, an, J, K, f, C, g int32
	var ao, s, D, E, ap, L, aq, ar, F, as, N, at, d, au, t, av int32
	var aw, ax, u, G, ay, O, az, aA, h, l, n, o, aB, aC, aD, P int32
	var Q, H, R, aE, aF, v, aG, aH, aI, p, S, aJ, aK, aL, T, U int32
	var aM, w, x, y, z, A, aN, aO, aP, aQ, aR, aS, B, aT, aU, aV int32
	q = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	c = l0
	i = q
	j = q
	I = q
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	k = q
f:
	al = m.G1
	if al != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	f = i
	C = j
	g = e
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	E = C
l:
	ap = m.G1
	L = 0
	if base.B2i32(ap == L)|base.B2i32(k == L) != 0 {
		goto m
	}
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	F = E
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	u = c
	G = F
r:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	aA = m.G1
	if aA == 0 {
		goto u
	}
	h = u
	l = f
	n = G
	o = g
b:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	P = h
	Q = l
	H = n
	R = o
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	v = P
A:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
C:
	aI = m.G1
	if aI == 0 {
		goto D
	}
	p = v
	S = H
E:
	aJ = m.G1
	if aJ == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c = aa
	i = ad
	j = ab
	I = ac
	goto d
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = A
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(B))) = w
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = x
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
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
	k = ak
	goto f
g:
	e = I
	goto h
i:
	if e != 0 {
		h = c
		l = i
		n = j
		o = e
		goto b
	}
	if c&3 != 0 {
		h = c
		l = i
		n = j
		o = e
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 12 {
		h = c
		l = i
		n = j
		o = e
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = J & -2
	f = J
	C = K
	g = K
	goto j
k:
	s = C
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 17197424 {
		F = s
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if D != 0 {
		s = D
		goto G
	}
	E = D
	goto l
m:
	m.StepsLeft = b - 1
	Fn4018(m, g, 17197424)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		w = c
		x = f
		y = E
		z = g
		A = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	N = c + 20
	if f&1 == 0 {
		goto H
	}
	d = N
I:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+381)))
	if au == 1 {
		P = d
		Q = f
		H = F
		R = g
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d + 344
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d + 328
	t = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if t != 0 {
		goto J
	}
K:
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	u = ax
	G = t
	goto r
H:
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	d = at
	goto I
J:
	av = *(*int32)(unsafe.Add(a, uint32(d)+356))
	aw = *(*int32)(unsafe.Add(a, uint32(av+t<<4-12)))
	if aw == 0 {
		p = d
		S = t
		goto E
	}
	goto K
s:
	m.StepsLeft = b - 1
	Fn3992(m, u, 16867028, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	az = m.G1
	if az == O {
		w = u
		x = f
		y = G
		z = g
		A = O
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn4019(m, h, 16828151)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		w = h
		x = l
		y = n
		z = o
		A = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	v = aF
	goto A
B:
	m.StepsLeft = b - 1
	Fn3992(m, v, 16780193, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		w = v
		x = Q
		y = H
		z = R
		A = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+340))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+336))
	T = 1
	U = aL - T
	aM = *(*int32)(unsafe.Add(a, uint32(aK+U<<2)))
	*(*int32)(unsafe.Add(a, uint32(p)+352)) = S - T
	*(*int32)(unsafe.Add(a, uint32(p)+336)) = U
	m.StepsLeft = b
	return aM
}
func Fn86(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, j, as, at, au, av, aw, c, k, Q, R int32
	var l, ax, ay, az, aA, aB, aC, aD, f, aE, aF, S, g, n, aG, aH int32
	var T, U, F, o, e, aI, B, G, H, aJ, V, aK, aL, W, aM, X int32
	var aN, d, aO, aP, C, p, aQ, aR, Y, aS, D, aT, aU, Z, h, q int32
	var r, s, aV, aW, aX, aa, I, J, K, aY, aZ, E, a0, a1, a2, ab int32
	var L, ac, ad, a3, N, a4, a5, a6, a7, a8, ae, a9, ba, t, af, bb int32
	var bc, bd, be, bf, bg, bh, O, bi, bj, ag, u, ah, bk, bl, ai, bm int32
	var bn, bo, bp, P, bq, aj, br, bs, ak, al, bt, bu, bv, bw, bx, by int32
	var am, bz, bA, bB, bC, bD, v, w, x, y, z, bE, bF, bG, bH, bI int32
	var bJ, A, bK, bL, bM int32
	i = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	c = l0
	k = i
	Q = i
	R = i
	l = i
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	f = i
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	g = Q
	n = R
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	F = k
	o = g
	e = l
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	H = F
m:
	aJ = m.G1
	V = 0
	if base.B2i32(aJ == V)|base.B2i32(f == V) != 0 {
		goto n
	}
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	W = H
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	C = W
	p = o
s:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	D = c
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	h = D
	q = C
	r = p
	s = e
b:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
x:
	aX = m.G1
	if aX == 0 {
		goto y
	}
	aa = h
	I = q
	J = r
	K = s
z:
	aY = m.G1
	if aY == 0 {
		goto A
	}
	E = aa
B:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	a2 = m.G1
	if a2 == 0 {
		goto E
	}
	ab = E
	L = I
	ac = J
	ad = K
F:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bD = m.G1
	if bD == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = as
	k = aw
	Q = at
	R = au
	l = av
	goto e
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = z
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = y
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	m.StepsLeft = b
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	f = aD
	goto g
h:
	aF = m.G0
	S = aF - 16
	m.G0 = S
	g = base.B2i32(c == 0)
	n = S
	goto i
j:
	if g != 0 {
		h = c
		q = k
		r = g
		s = l
		goto b
	}
	if c&3 != 0 {
		h = c
		q = k
		r = g
		s = l
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH&31 != 12 {
		h = c
		q = k
		r = g
		s = l
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = T & -2
	F = U
	o = U
	e = T
	goto k
l:
	B = F
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17197424 {
		W = B
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if G != 0 {
		B = G
		goto J
	}
	H = G
	goto m
n:
	m.StepsLeft = b - 1
	Fn4018(m, o, 17197424)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		v = c
		w = H
		x = o
		y = e
		z = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = c + 20
	if e&1 == 0 {
		goto K
	}
	d = X
L:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+381)))
	if aO == 1 {
		aa = c
		I = d
		J = o
		K = e
		goto z
	}
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+381)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d + 344
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d + 328
	C = d
	p = n + 12
	goto s
K:
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	d = aN
	goto L
t:
	m.StepsLeft = b - 1
	aR = Fn4147(m, 78, c, p)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aS = m.G1
	if aS == Y {
		v = c
		w = C
		x = p
		y = e
		z = Y
		goto a
	}
	D = aR
	goto u
v:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+381)) = uint8(aU)
	Z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Z != 0 {
		ab = D
		L = Z
		ac = p
		ad = e
		goto F
	}
	m.G0 = n + 16
	m.StepsLeft = b
	return D
w:
	m.StepsLeft = b - 1
	Fn4019(m, h, 16828151)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		v = h
		w = q
		x = r
		y = s
		z = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aZ
	goto B
C:
	m.StepsLeft = b - 1
	Fn3992(m, E, 16780193, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		v = E
		w = I
		x = J
		y = K
		z = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	N = 0
	a4 = m.G1
	if a4 == 2 {
		goto M
	}
	t = L
	af = N
N:
	bb = m.G1
	if bb == 2 {
		goto O
	}
	O = N
P:
	bi = m.G1
	if bi == 0 {
		goto Q
	}
	u = af
	ah = N
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
T:
	bl = m.G1
	ai = 0
	if base.B2i32(bl == ai)|base.B2i32(O == ai) != 0 {
		goto U
	}
V:
	bn = m.G1
	if bn == 0 {
		goto W
	}
X:
	bo = m.G1
	if bo == 0 {
		goto Y
	}
	P = u
Z:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(O == 1) != 0 {
		goto aa
	}
ab:
	bs = m.G1
	if bs == 0 {
		goto ac
	}
ad:
	bC = m.G1
	if bC == 1 {
		v = ab
		w = L
		x = ac
		y = ad
		z = 4
		goto a
	}
	goto H
M:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	t = a9
	af = ba
	goto N
c:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = al
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(am))) = t
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	goto ad
O:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	O = bh
	goto P
Q:
	bj = m.G0
	ag = bj - 16
	m.G0 = ag
	u = ag
	ah = base.B2i32(4294967287 < uint32(t-9))
	goto R
S:
	if ah != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	goto T
U:
	m.StepsLeft = b - 1
	Fn4012(m, 16905189, u)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		ak = u
		al = 0
		goto c
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	bp = Fn4126(m)
	a = m.M
	b = m.StepsLeft
	P = bp
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4141(m, P, t)
	a = m.M
	b = m.StepsLeft
	aj = 1
	br = m.G1
	if br == aj {
		ak = P
		al = aj
		goto c
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, az, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, c, h int32
	var i, Y, t, u, k, aL, aM, aN, aO, aP, aQ, aR, l, aS, aT, n int32
	var aU, Z, aV, aa, v, aW, aX, aY, aZ, a0, o, a1, a2, a3, a4, a5 int32
	var J, K, w, ab, ac, a6, a7, a8, a9, ba, bb, bc, ad, bd, be, L int32
	var ae, bf, bg, bh, N, O, bi, af, bj, bk, ag, bl, bm, bn, bo, bp int32
	var bq, br, p, bs, bt, bu, ah, bv, f, bw, ai, bx, by, q, bz, aj int32
	var d, x, bA, bB, ak, bC, r, bD, y, al, bE, am, P, Q, R, bF int32
	var S, an, bG, z, s, A, bH, bI, bJ, T, bK, ao, ap, aq, U, ar int32
	var as, bL, at, bM, bN, bO, bP, bQ, au, bR, bS, V, av, bT, bU, bV int32
	var bW, bX, bY, bZ, aw, b0, b1, B, b2, W, X, b3, ax, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, ay, cc, cd, ce, cf, cg, C, D, E, F, G int32
	var H, I, ch, ci, cj, ck, cl, cm, g, cn, co, cp int32
	var cq, cr int64
	j = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	c = l0
	h = l1
	i = l2
	Y = j
	t = j
	u = j
	k = j
e:
	aL = m.G1
	if aL == 2 {
		goto f
	}
	l = j
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	n = Y
i:
	aU = m.G1
	if n != 0 {
		goto j
	}
	Z = 1
k:
	if Z != 0 {
		goto l
	}
	am = n
	P = t
	Q = u
	R = k
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	z = h
	s = i
	A = am
o:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(l == 2) != 0 {
		goto p
	}
	T = A
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	ao = z
	ap = s
	aq = T
	U = P
	ar = Q
	as = R
s:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 3) != 0 {
		goto t
	}
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 28
	aD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aE
	h = aK
	i = aF
	Y = aG
	t = aH
	u = aI
	k = aJ
	goto e
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = I
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 28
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
	l = aR
	goto g
h:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.B2i32(aT != 1)
	goto i
j:
	Z = aU
	goto k
l:
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(l == aa) != 0 {
		goto w
	}
	f = u
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	d = n
	x = t
z:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
	r = k
B:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	am = d
	P = x
	Q = f
	R = r
	goto m
w:
	v = 0
	aW = m.G1
	if aW == 2 {
		goto D
	}
	J = v
	K = 16
	w = 17197360
	ab = v
	ac = v
E:
	a6 = m.G1
	if a6 == 2 {
		goto F
	}
	ad = v
G:
	bd = m.G1
	if bd == 0 {
		goto H
	}
	N = ab
	O = ac
I:
	bi = m.G1
	af = 0
	if base.B2i32(bi == af)|base.B2i32(ad == af) != 0 {
		goto J
	}
	ag = w
K:
	bl = m.G1
	if bl == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bv = m.G1
	if bv == 1 {
		C = h
		D = i
		E = n
		F = t
		G = u
		H = k
		I = 0
		goto a
	}
	f = ah
	goto x
D:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	J = a1
	K = a2
	w = a3
	ab = a5
	ac = a4
	goto E
M:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = N
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 20
	ah = 0
	goto b
F:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ad = bc
	goto G
H:
	be = m.G0
	L = be - 16
	m.G0 = L
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ae
	bf = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+328)))
	N = bh
	O = L
	goto I
J:
	m.StepsLeft = b - 1
	bj = Fn4473(m, N, J, K, w)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto M
	}
	ag = bj
	goto K
L:
	m.G0 = O + 16
	ah = ag
	goto b
y:
	ai = f + 20
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bx&1 == 0 {
		goto N
	}
	q = ai
O:
	cq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(q))) = cr
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = bz << 1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aj
	d = q
	x = aj
	goto z
N:
	by = *(*int32)(unsafe.Add(a, uint32(ai)))
	q = by
	goto O
A:
	m.StepsLeft = b - 1
	bB = Fn4536(m, x, 4)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bC = m.G1
	if bC == ak {
		C = h
		D = i
		E = d
		F = x
		G = f
		H = k
		I = ak
		goto a
	}
	r = bB
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1073741824 <= uint32(y) {
		ao = h
		ap = i
		aq = d
		U = y
		ar = f
		as = r
		goto s
	}
	if y == 0 {
		goto c
	}
	al = y << 2
	if al == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, r, bE, al)
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	m.StepsLeft = b
	return d
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S != 0 {
		goto P
	}
	an = 128
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = bG
	s = an
	A = S
	goto o
P:
	an = S << 1
	goto Q
p:
	m.StepsLeft = b - 1
	bI = Fn4612(m, z, s, 4, A)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		C = z
		D = s
		E = A
		F = P
		G = Q
		H = R
		I = 2
		goto a
	}
	T = bI
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	m.StepsLeft = b
	return c
t:
	at = 0
	bM = m.G1
	if bM == 2 {
		goto R
	}
	V = 4
	av = at
S:
	bT = m.G1
	if bT == 2 {
		goto T
	}
	aw = at
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	W = V
	X = av
W:
	b3 = m.G1
	ax = 0
	if base.B2i32(b3 == ax)|base.B2i32(aw == ax) != 0 {
		goto X
	}
Y:
	b5 = m.G1
	if b5 == 0 {
		goto Z
	}
aa:
	cf = m.G1
	if cf == 1 {
		C = ao
		D = ap
		E = aq
		F = U
		G = ar
		H = as
		I = 3
		goto a
	}
	goto u
R:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 8
	bQ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(au)))
	bS = *(*int32)(unsafe.Add(a, uint32(au)+4))
	V = bR
	av = bS
	goto S
ab:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = W
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = X
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 8
	goto aa
T:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aw = bZ
	goto U
V:
	b1 = m.G0
	B = b1 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B))) = V
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = U
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	W = b2
	X = B
	goto W
X:
	m.StepsLeft = b - 1
	Fn3992(m, W, 16958657, X)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, X, Y, Z, aa, ab, f, ac, ad, ae, af, ag, ah, b, g, e int32
	var w, n, x, ai, aj, ak, al, am, an, ao, o, ap, aq, y, p, z int32
	var ar, as, A, B, c, j, q, k, at, au, C, av, aw, l, D, E int32
	var r, ax, F, ay, az, s, aA, aB, G, H, I, J, K, t, aC, aD int32
	var L, u, aE, aF, N, O, P, Q, aG, aH, v, aI, R, aJ, aK, S int32
	var T, U, aL, aM, aN, aO, aP, aQ, h, aR, aS, aT int32
	var V, W int64
	i = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	b = l0
	g = l1
	e = l2
	w = i
	n = i
	x = i
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	o = i
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	c = g
	j = w
	q = i
	k = x
	W = 0
h:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto i
	}
	if q != 0 {
		Q = n
		goto j
	}
	C = base.I32_wrap_i64(W)
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = C
	D = base.B2i32(uint32(C) <= uint32(av-aw))
k:
	if D != 0 {
		goto l
	}
	E = 1
m:
	r = 0
	ax = m.G1
	if base.B2i32(ax == r)|base.B2i32(o == r) != 0 {
		goto n
	}
	F = r
o:
	if F != 0 {
		goto p
	}
q:
	az = m.G1
	if az == 0 {
		goto r
	}
	Q = l
j:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	v = b
t:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	aK = m.G1
	if aK == 0 {
		goto w
	}
	m.StepsLeft = d
	return
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 24
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b = ac
	g = ad
	e = ae
	w = ah
	n = af
	x = ag
	goto d
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = U
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = j
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 24
	m.StepsLeft = d
	return
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	o = ao
	goto f
g:
	aq = m.G0
	y = 16
	p = aq - y
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	z = g + y
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ar&32 != 0 {
		goto x
	}
	A = z
y:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = base.I64_extend_i32_u(e) * base.I64_extend_i32_u(B)
	c = B
	j = p
	q = base.I32_wrap_i64(int64(uint64(V) >> 32))
	k = A
	W = V
	goto h
x:
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	A = as
	goto y
i:
	l = n
	D = q
	goto k
l:
	E = at
	goto m
n:
	F = E
	goto o
p:
	m.StepsLeft = d - 1
	Fn192(m, b, l)
	a = m.M
	d = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		S = b
		T = l
		U = 0
		goto a
	}
	goto q
r:
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e&1 != 0 {
		goto z
	}
	I = s
	J = e
A:
	if e == 1 {
		goto b
	}
	K = J
	t = I
B:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if c != 0 {
		goto C
	}
	L = t
D:
	u = L + c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	if c != 0 {
		goto E
	}
	N = u
F:
	O = N + c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	P = K - 2
	if P != 0 {
		K = P
		t = O
		goto B
	}
b:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.G0 = j + 16
	m.StepsLeft = d
	return
z:
	if c != 0 {
		goto G
	}
	G = s
H:
	H = G + c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	I = H
	J = e - 1
	goto A
G:
	if c != 0 {
		goto I
	}
J:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = aB
	goto H
I:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, s+aA, k, c)
	goto J
C:
	if c != 0 {
		goto K
	}
L:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = aD
	goto D
K:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, t+aC, k, c)
	goto L
E:
	if c != 0 {
		goto M
	}
N:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = aF
	goto F
M:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, u+aE, k, c)
	goto N
s:
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	v = aH
	goto t
u:
	m.StepsLeft = d - 1
	Fn3992(m, v, 16897871, 0)
	a = m.M
	d = m.StepsLeft
	R = 1
	aJ = m.G1
	if aJ == R {
		S = v
		T = Q
		U = R
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn257(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ax, ay, az, aA, aB, t, aC, aD, aE, aF, aG, d, V, W, u int32
	var v, aH, aI, aJ, aK, aL, aM, aN, g, aO, aP, X, j, h, aQ, aR int32
	var Y, Z, L, k, f, aS, A, N, O, aT, aa, aU, aV, ab, aW, ac int32
	var aX, P, aY, i, B, aZ, ad, a0, C, a1, a2, a3, a4, a5, D, a6 int32
	var a7, a8, c, ae, af, a9, ba, bb, bc, bd, be, bf, ag, bg, bh, ah int32
	var ai, E, aj, e, bi, bj, bk, Q, ak, al, w, am, an, R, ao, ap int32
	var bl, aq, ar, S, bm, as, bn, bo, at, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, F, bB, bC, bD, au, bE, bF, bG, l, bH, bI int32
	var bJ, G, bK, x, bL, bM, bN, bO, H, bP, av, bQ, bR, T, bS, y int32
	var I, J, K, bT, bU, bV, n, o, p, q, r, bW, bX, bY, bZ, b0 int32
	var b1, z, b2, b3, b4 int32
	var b5, U, b6, aw float64
	s = 0
	ax = m.G1
	if ax == 2 {
		goto e
	}
	d = l0
	V = s
	W = s
	u = s
	v = s
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	g = s
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	j = V
	h = W
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	L = j
	k = u
	f = v
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	O = L
n:
	aT = m.G1
	aa = 0
	if base.B2i32(aT == aa)|base.B2i32(g == aa) != 0 {
		goto o
	}
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	ab = O
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	i = d
	B = ab
t:
	aZ = m.G1
	if B != 0 {
		goto u
	}
	ad = 1
v:
	if ad != 0 {
		goto w
	}
x:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	l = B
z:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	G = i
B:
	bK = m.G1
	if bK != 0 {
		goto C
	}
	x = h + 12
D:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
F:
	bN = m.G1
	if bN == 0 {
		goto G
	}
	H = G
H:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	T = H
J:
	bS = m.G1
	if bS == 0 {
		goto K
	}
	y = T
	I = l
	J = x
	K = f
b:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	bV = m.G1
	if bV == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = aC
	V = aG
	W = aD
	u = aE
	v = aF
	goto f
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = r
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = q
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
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
	g = aN
	goto h
i:
	aP = m.G0
	X = aP - 16
	m.G0 = X
	j = base.B2i32(d == 0)
	h = X
	goto j
k:
	if j != 0 {
		y = d
		I = j
		J = u
		K = v
		goto b
	}
	if d&3 != 0 {
		y = d
		I = j
		J = u
		K = v
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR&31 != 12 {
		y = d
		I = j
		J = u
		K = v
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = Y & -2
	L = Z
	k = Z
	f = Y
	goto l
m:
	A = L
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17200020 {
		ab = A
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if N != 0 {
		A = N
		goto O
	}
	O = N
	goto n
o:
	m.StepsLeft = b - 1
	Fn4018(m, k, 17200020)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		n = d
		o = O
		p = k
		q = f
		r = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ac = d + 20
	if f&1 == 0 {
		goto P
	}
	P = ac
Q:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	i = P
	B = base.B2i32(aY&128 == 0)
	goto t
P:
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	P = aX
	goto Q
u:
	ad = aZ
	goto v
w:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 1) != 0 {
		goto R
	}
S:
	goto x
R:
	C = 0
	a1 = m.G1
	if a1 == 2 {
		goto T
	}
	c = i
	ae = C
	af = C
	U = float64(0)
U:
	a9 = m.G1
	if a9 == 2 {
		goto V
	}
	ag = C
W:
	bg = m.G1
	if bg == 0 {
		goto X
	}
	E = ae
	aj = C
	e = af
Y:
	bi = m.G1
	if bi == 0 {
		goto Z
	}
	S = E
aa:
	bm = m.G1
	as = 0
	if base.B2i32(bm == as)|base.B2i32(ag == as) != 0 {
		goto ab
	}
	aw = U
ac:
	bo = m.G1
	if bo == 0 {
		goto ad
	}
c:
	bu = m.G1
	if bu == 0 {
		goto ae
	}
d:
	au = 1
	bE = m.G1
	if bE == au {
		n = i
		o = B
		p = k
		q = f
		r = au
		goto a
	}
	goto S
T:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b5 = *(*float64)(unsafe.Add(a, uint32(D)+12))
	c = a6
	ae = a7
	af = a8
	U = b5
	goto U
af:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(F)+12)) = U
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
	goto d
V:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ag = bf
	goto W
X:
	bh = m.G0
	ah = bh - 16
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ai
	aj = ai & 4
	e = ah
	goto Y
Z:
	if aj != 0 {
		goto c
	}
	if E&2 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E | 2
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = 63
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = Q&ak - al + int32(uint32(Q)>>12)&31*3600 + int32(uint32(Q)>>6)&ak*60
	am = 86400
	if 86399 < uint32(w) {
		goto ah
	}
	an = w
ai:
	if w < 0 {
		goto aj
	}
	R = an
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	ao = R
	ap = al
al:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = ao + ap
	if aq < 0 {
		goto am
	}
	ar = base.B2i32(86399 < uint32(aq))
an:
	S = bl + ar
	goto aa
ag:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = bk
	ap = bj
	goto al
ah:
	an = w - am
	goto ai
aj:
	R = w + am
	goto ak
am:
	ar = -1
	goto an
ab:
	m.StepsLeft = b - 1
	b6 = Fn366(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto af
	}
	aw = b6
	goto ac
ad:
	at = 4
	m.StepsLeft = b - 1
	Fn367(m, S, aw, e+12, e+8, e+at)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bq | at
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = br&131071 | bs<<22 | bt<<17
	goto c
ae:
	m.G0 = e + 16
	goto d
y:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	l = bG
	goto z
A:
	m.StepsLeft = b - 1
	bI = Fn362(m, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		n = i
		o = l
		p = k
		q = f
		r = 2
		goto a
	}
	G = bI
	goto B
C:
	x = k
	goto D
E:
	m.StepsLeft = b - 1
	Fn363(m, l, G, x)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		n = G
		o = l
		p = x
		q = f
		r = 3
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(h))) = 4800003
	bO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = bO
	goto H
I:
	av = 1
	m.StepsLeft = b - 1
	bQ = Fn8624(m, H, 45, av, h)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == av {
		n = H
		o = l
		p = x
		q = f
		r = 4
		goto a
	}
	T = bQ
	goto J
K:
	m.G0 = h + 16
	m.StepsLeft = b
	return T
L:
	m.StepsLeft = b - 1
	Fn4019(m, y, 16871348)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		n = y
		o = I
		p = J
		q = K
		r = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn258(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ax, ay, az, aA, aB, t, aC, aD, aE, aF, aG, d, V, W, u int32
	var v, aH, aI, aJ, aK, aL, aM, aN, g, aO, aP, X, j, h, aQ, aR int32
	var Y, Z, L, k, f, aS, A, N, O, aT, aa, aU, aV, ab, aW, ac int32
	var aX, P, aY, i, B, aZ, ad, a0, C, a1, a2, a3, a4, a5, D, a6 int32
	var a7, a8, c, ae, af, a9, ba, bb, bc, bd, be, bf, ag, bg, bh, ah int32
	var ai, E, aj, e, bi, bj, bk, Q, ak, al, w, am, an, R, ao, ap int32
	var bl, aq, ar, S, bm, as, bn, bo, at, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, F, bB, bC, bD, au, bE, bF, bG, l, bH, bI int32
	var bJ, G, bK, x, bL, bM, bN, bO, H, bP, av, bQ, bR, T, bS, y int32
	var I, J, K, bT, bU, bV, n, o, p, q, r, bW, bX, bY, bZ, b0 int32
	var b1, z, b2, b3, b4 int32
	var b5, U, b6, aw float64
	s = 0
	ax = m.G1
	if ax == 2 {
		goto e
	}
	d = l0
	V = s
	W = s
	u = s
	v = s
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	g = s
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	j = V
	h = W
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	L = j
	k = u
	f = v
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	O = L
n:
	aT = m.G1
	aa = 0
	if base.B2i32(aT == aa)|base.B2i32(g == aa) != 0 {
		goto o
	}
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	ab = O
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	i = d
	B = ab
t:
	aZ = m.G1
	if B != 0 {
		goto u
	}
	ad = 1
v:
	if ad != 0 {
		goto w
	}
x:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	l = B
z:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	G = i
B:
	bK = m.G1
	if bK != 0 {
		goto C
	}
	x = h + 12
D:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
F:
	bN = m.G1
	if bN == 0 {
		goto G
	}
	H = G
H:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	T = H
J:
	bS = m.G1
	if bS == 0 {
		goto K
	}
	y = T
	I = l
	J = x
	K = f
b:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	bV = m.G1
	if bV == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = aC
	V = aG
	W = aD
	u = aE
	v = aF
	goto f
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = r
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = q
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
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
	g = aN
	goto h
i:
	aP = m.G0
	X = aP - 16
	m.G0 = X
	j = base.B2i32(d == 0)
	h = X
	goto j
k:
	if j != 0 {
		y = d
		I = j
		J = u
		K = v
		goto b
	}
	if d&3 != 0 {
		y = d
		I = j
		J = u
		K = v
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR&31 != 12 {
		y = d
		I = j
		J = u
		K = v
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = Y & -2
	L = Z
	k = Z
	f = Y
	goto l
m:
	A = L
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17200020 {
		ab = A
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if N != 0 {
		A = N
		goto O
	}
	O = N
	goto n
o:
	m.StepsLeft = b - 1
	Fn4018(m, k, 17200020)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		n = d
		o = O
		p = k
		q = f
		r = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ac = d + 20
	if f&1 == 0 {
		goto P
	}
	P = ac
Q:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	i = P
	B = base.B2i32(aY&128 == 0)
	goto t
P:
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	P = aX
	goto Q
u:
	ad = aZ
	goto v
w:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 1) != 0 {
		goto R
	}
S:
	goto x
R:
	C = 0
	a1 = m.G1
	if a1 == 2 {
		goto T
	}
	c = i
	ae = C
	af = C
	U = float64(0)
U:
	a9 = m.G1
	if a9 == 2 {
		goto V
	}
	ag = C
W:
	bg = m.G1
	if bg == 0 {
		goto X
	}
	E = ae
	aj = C
	e = af
Y:
	bi = m.G1
	if bi == 0 {
		goto Z
	}
	S = E
aa:
	bm = m.G1
	as = 0
	if base.B2i32(bm == as)|base.B2i32(ag == as) != 0 {
		goto ab
	}
	aw = U
ac:
	bo = m.G1
	if bo == 0 {
		goto ad
	}
c:
	bu = m.G1
	if bu == 0 {
		goto ae
	}
d:
	au = 1
	bE = m.G1
	if bE == au {
		n = i
		o = B
		p = k
		q = f
		r = au
		goto a
	}
	goto S
T:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b5 = *(*float64)(unsafe.Add(a, uint32(D)+12))
	c = a6
	ae = a7
	af = a8
	U = b5
	goto U
af:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(F)+12)) = U
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
	goto d
V:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ag = bf
	goto W
X:
	bh = m.G0
	ah = bh - 16
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ai
	aj = ai & 4
	e = ah
	goto Y
Z:
	if aj != 0 {
		goto c
	}
	if E&2 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E | 2
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = 63
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = Q&ak - al + int32(uint32(Q)>>12)&31*3600 + int32(uint32(Q)>>6)&ak*60
	am = 86400
	if 86399 < uint32(w) {
		goto ah
	}
	an = w
ai:
	if w < 0 {
		goto aj
	}
	R = an
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	ao = R
	ap = al
al:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = ao + ap
	if aq < 0 {
		goto am
	}
	ar = base.B2i32(86399 < uint32(aq))
an:
	S = bl + ar
	goto aa
ag:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = bk
	ap = bj
	goto al
ah:
	an = w - am
	goto ai
aj:
	R = w + am
	goto ak
am:
	ar = -1
	goto an
ab:
	m.StepsLeft = b - 1
	b6 = Fn366(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto af
	}
	aw = b6
	goto ac
ad:
	at = 4
	m.StepsLeft = b - 1
	Fn367(m, S, aw, e+12, e+8, e+at)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bq | at
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = br&131071 | bs<<22 | bt<<17
	goto c
ae:
	m.G0 = e + 16
	goto d
y:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	l = bG
	goto z
A:
	m.StepsLeft = b - 1
	bI = Fn362(m, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		n = i
		o = l
		p = k
		q = f
		r = 2
		goto a
	}
	G = bI
	goto B
C:
	x = k
	goto D
E:
	m.StepsLeft = b - 1
	Fn363(m, l, G, x)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		n = G
		o = l
		p = x
		q = f
		r = 3
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(h))) = 4598321
	bO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = bO
	goto H
I:
	av = 1
	m.StepsLeft = b - 1
	bQ = Fn8624(m, H, 45, av, h)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == av {
		n = H
		o = l
		p = x
		q = f
		r = 4
		goto a
	}
	T = bQ
	goto J
K:
	m.G0 = h + 16
	m.StepsLeft = b
	return T
L:
	m.StepsLeft = b - 1
	Fn4019(m, y, 16871348)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		n = y
		o = I
		p = J
		q = K
		r = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, O, P, Q, R, S, n, T, U, V, W, e, i, w, A, X int32
	var Y, Z, aa, ab, ac, ad, d, ae, af, B, C, j, ag, ah, D, o int32
	var ai, E, F, aj, ak, c, al, am, p, an, ao, G, ap, q, aq, ar int32
	var as, k, at, H, au, I, av, aw, x, ax, r, ay, J, az, aA, s int32
	var aB, aC, aD, y, aE, l, t, aF, K, aG, aH, L, N, aI, aJ, z int32
	var aK, aL, aM, f, g, h, aN, aO, aP, aQ, aR, aS, u, aT, aU, aV int32
	v = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	e = l0
	i = l1
	w = l2
	A = v
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	d = v
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	C = v
	j = A
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	o = e
j:
	ai = m.G1
	E = 0
	if base.B2i32(ai == E)|base.B2i32(d == E) != 0 {
		goto k
	}
	c = i
l:
	al = m.G1
	if al == 0 {
		goto m
	}
	p = o
n:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	q = p
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	k = q
r:
	at = m.G1
	if k != 0 {
		goto s
	}
	H = 1
t:
	if H != 0 {
		goto u
	}
	r = k
v:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 3) != 0 {
		goto w
	}
	s = r
x:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(d == 4) != 0 {
		goto y
	}
	y = s
z:
	aE = m.G1
	if aE == 0 {
		goto A
	}
	l = y
	t = c
b:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(d == 5) != 0 {
		goto B
	}
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
	L = l
	N = t
E:
	aI = m.G1
	if aI == 0 {
		goto F
	}
	z = L
G:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(d == 6) != 0 {
		goto H
	}
I:
	aM = m.G1
	if aM == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	U = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e = T
	i = U
	w = V
	A = W
	goto d
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = h
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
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
	d = ad
	goto f
g:
	af = m.G0
	B = af - 16
	m.G0 = B
	C = base.B2i32(e < 0)
	j = B
	goto h
i:
	if C != 0 {
		l = e
		t = i
		goto b
	}
	if e != 0 {
		goto K
	}
	D = 3
L:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25
	o = D
	goto j
K:
	if e != 1 {
		l = e
		t = i
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	D = ah
	goto L
k:
	F = 1
	m.StepsLeft = b - 1
	aj = Fn8624(m, o, 42, F, j)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == F {
		f = o
		g = i
		h = 0
		goto a
	}
	c = aj
	goto l
m:
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	p = am
	goto n
o:
	m.StepsLeft = b - 1
	ao = Fn6074(m, c, p)
	a = m.M
	b = m.StepsLeft
	G = 1
	ap = m.G1
	if ap == G {
		f = p
		g = c
		h = G
		goto a
	}
	q = ao
	goto p
q:
	ar = base.B2i32(q == 0)
	if q == 0 {
		L = ar
		N = c
		goto E
	}
	as = *(*int32)(unsafe.Add(a, _consts[4]))
	k = as
	goto r
s:
	H = at
	goto t
u:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(d == 2) != 0 {
		goto M
	}
	x = k
N:
	ax = m.G1
	if ax == 0 {
		goto O
	}
P:
	r = x
	goto v
M:
	I = 2
	m.StepsLeft = b - 1
	av = Fn7938(m, 16937090, I)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		f = k
		g = c
		h = I
		goto a
	}
	x = av
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[4])) = x
	goto P
w:
	J = 0
	m.StepsLeft = b - 1
	az = Fn8624(m, c, r, J, J)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		f = r
		g = c
		h = 3
		goto a
	}
	s = az
	goto x
y:
	m.StepsLeft = b - 1
	aC = Fn290(m, w, s)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		f = s
		g = c
		h = 4
		goto a
	}
	y = aC
	goto z
A:
	m.G0 = j + 16
	m.StepsLeft = b
	return y
B:
	K = 1
	m.StepsLeft = b - 1
	Fn8600(m, l, 0, K)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == K {
		f = l
		g = t
		h = 5
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	z = aJ
	goto G
H:
	m.StepsLeft = b - 1
	Fn3992(m, z, 16908000, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		f = z
		g = N
		h = 6
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn355(m *base.Module, l0 int32, l1 float64) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, az, aA, aB, aC, aD, f, aE, aF, aG, aH, aI, b, F, G, s int32
	var H, aJ, aK, aL, aM, aN, aO, aP, t, aQ, aR, I, J, k, p, h int32
	var aS, u, q, aT, K, aU, i, l, c, aV, L, aW, aX, N, O, aY int32
	var d, P, aZ, Q, R, S, T, a0, a1, v, w, a2, U, V, W, X int32
	var a3, a4, x, Y, Z, aa, ab, ac, a5, ad, ae, af, ag, y, z, ah int32
	var a6, A, ai, aj, a7, ak, a8, a9, B, C, al, ba, n, am, an, ao int32
	var D, ap, aq, ar, bb, as, at, au, av, bc, bd, be, bf, bg, bh, g int32
	var bi, bj, bk int32
	var bl, bm, E, o, bn, r, aw, ax, ay float64
	j = 0
	az = m.G1
	if az == 2 {
		goto b
	}
	b = l0
	E = l1
	F = j
	G = j
	s = j
	H = j
	o = float64(0)
c:
	aJ = m.G1
	if aJ == 2 {
		goto d
	}
	t = j
e:
	aQ = m.G1
	if aQ == 0 {
		goto f
	}
	k = F
	p = G
	h = H
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	u = p
	q = s
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	i = k
	l = u
	c = q
k:
	aV = m.G1
	L = 0
	if base.B2i32(aV == L)|base.B2i32(t == L) != 0 {
		goto l
	}
	r = o
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	af = i
	ag = l
o:
	y = af
	z = ag
	ah = c
	aw = r
p:
	a6 = m.G1
	if a6 == 0 {
		ar = y & z
		goto q
	}
	A = y
	ai = z
	aj = ah
	ax = aw
r:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(t == 1) != 0 {
		goto s
	}
t:
	a9 = m.G1
	if a9 != 0 {
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B&2 == 0 {
		goto v
	}
	D = B
w:
	if D&128 != 0 {
		goto x
	}
	ap = -133
y:
	aq = D & ap
z:
	ar = aq
q:
	bb = m.G1
	if bb == 0 {
		goto A
	}
B:
	m.StepsLeft = e
	return
b:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 36
	aD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bl = *(*float64)(unsafe.Add(a, uint32(f)+28))
	bm = *(*float64)(unsafe.Add(a, uint32(f)+4))
	b = aE
	E = bm
	F = aF
	G = aG
	s = aH
	H = aI
	o = bl
	goto c
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = av
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*float64)(unsafe.Add(a, uint32(g)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = h
	*(*float64)(unsafe.Add(a, uint32(g)+28)) = ay
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 36
	m.StepsLeft = e
	return
d:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	t = aP
	goto e
f:
	aR = m.G0
	I = aR - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	k = J
	p = J & 128
	h = I
	goto g
h:
	if p != 0 {
		A = k
		ai = p
		aj = s
		ax = o
		goto r
	}
	u = -133
	q = k & 1
	goto i
j:
	if q != 0 {
		y = k
		z = u
		ah = q
		aw = o
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = int32(uint32(K)>>17) & 31
	l = aU
	c = int32(uint32(K)>>22) & 15
	goto k
l:
	m.StepsLeft = e - 1
	bn = Fn366(m, b)
	a = m.M
	e = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		as = i
		at = l
		au = c
		ay = o
		av = 0
		goto a
	}
	r = bn
	goto m
n:
	N = h + 12
	O = h + 8
	aY = base.B2i32(c < 3)
	d = l - aY
	if base.F64_eq(r, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto C
	}
	if c < 3 {
		goto D
	}
	w = c
E:
	a2 = base.I32_div_s(w*979-2919, int32(32))
	U = d * 1461
	V = 2
	if d < 0 {
		goto F
	}
	W = int32(uint32(U) >> (uint(V) % 32))
G:
	if d < 0 {
		goto H
	}
	a4 = base.I32_div_u_s(d, int32(100))
	x = a4
I:
	Y = i + a2 + W - x + x>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(Y), r) != 0 {
		goto J
	}
	ab = Y
	ac = 1
K:
	*(*int32)(unsafe.Add(a, uint32(O))) = ac
	*(*int32)(unsafe.Add(a, uint32(N))) = ab
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if ad&128 != 0 {
		goto M
	}
	ae = -133
N:
	af = ad | 1
	ag = ae
	goto o
C:
	if c < 3 {
		goto O
	}
	P = c
P:
	aZ = base.I32_div_s(P*979-2919, int32(32))
	Q = d * 1461
	R = 2
	if d < 0 {
		goto Q
	}
	S = int32(uint32(Q) >> (uint(R) % 32))
R:
	if d < 0 {
		goto S
	}
	a1 = base.I32_div_u_s(d, int32(100))
	v = a1
T:
	*(*int32)(unsafe.Add(a, uint32(N))) = i + aZ + S - v + v>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	goto L
O:
	P = c + 12
	goto P
Q:
	S = Q >> (uint(R) % 32)
	goto R
S:
	T = -1
	a0 = base.I32_div_u_s(d^T, int32(100))
	v = a0 ^ T
	goto T
D:
	w = c + 12
	goto E
F:
	W = U >> (uint(V) % 32)
	goto G
H:
	X = -1
	a3 = base.I32_div_u_s(d^X, int32(100))
	x = a3 ^ X
	goto I
J:
	Z = 0
	if c < 3 {
		goto U
	}
	aa = Z
V:
	ab = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(l+aa+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(w+1), float64(30.6001)))), base.F64_convert_i32_s(i)), float64(-1524)))
	ac = Z
	goto K
U:
	aa = -1
	goto V
M:
	ae = -13
	goto N
s:
	m.StepsLeft = e - 1
	Fn371(m, b)
	a = m.M
	e = m.StepsLeft
	ak = 1
	a8 = m.G1
	if a8 == ak {
		as = A
		at = ai
		au = aj
		ay = ax
		av = ak
		goto a
	}
	goto t
u:
	aq = A
	goto z
v:
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = 63
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = C&al - ba + int32(uint32(C)>>12)&31*3600 + int32(uint32(C)>>6)&al*60
	am = 86400
	if 86399 < uint32(n) {
		goto W
	}
	an = n
X:
	if n < 0 {
		goto Y
	}
	ao = an
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	D = B | 2
	goto w
W:
	an = n - am
	goto X
Y:
	ao = n + am
	goto Z
x:
	ap = -13
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*float32)(unsafe.Add(a, uint32(b)+12)) = base.F32_demote_f64(E)
	m.G0 = h + 16
	goto B
}
func Fn428(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aT, cr, cs, ct, cu, cv, V, cw, cx, cy, cz, u, W, aU, X, cA int32
	var cB, cC, cD, cE, cF, cG, e, cH, bq, aV, cI, cJ, cK, cL, cM, Y int32
	var cN, cO, cP, cQ, f, c, br, bs, cR, cS, cT, cU, cV, cW, cX, aW int32
	var cY, bt, v, o, cZ, c0, aX, aY, w, c1, bu, bv, aZ, bw, c2, a0 int32
	var c3, a1, a2, c4, c5, Z, aa, a3, ab, c6, bx, c7, c8, by, x, y int32
	var p, z, c9, bz, bA, bB, bC, da, db, a4, dc, bD, dd, de, bE, bF int32
	var bG, bH, bI, df, dg, dh, di, dj, dk, ac, dl, dm, dn, bJ, do, h int32
	var dp, bK, a5, dq, dr, ds, dt, du, ad, dv, dw, dx, dy, g, d, bL int32
	var bM, dz, dA, dB, dC, dD, dE, dF, a6, dG, bN, A, q, dH, dI, a7 int32
	var a8, B, dJ, bO, bP, a9, bQ, dK, ba, dL, bb, bc, dM, dN, ae, af int32
	var bd, ag, dO, bR, dP, dQ, bS, C, D, r, E, dR, bT, bU, bV, bW int32
	var dS, dT, be, dU, bX, dV, dW, bY, bZ, b0, b1, b2, dX, dY, dZ, d0 int32
	var d1, d2, ah, d3, d4, d5, b3, b4, d6, i, d7, ai, d8, d9, L, ea int32
	var b5, eb, ec, ed, bf, ee, bg, ef, eg, N, eh, O, ei, ej, ek, el int32
	var em, F, en, eo, ep, eq, er, es, bh, G, aj, b6, ak, al, et, eu int32
	var ev, ew, ex, ey, ez, P, eA, eB, am, an, s, eC, b7, eD, eE, b8 int32
	var eF, eG, ao, eH, b9, eI, eJ, bi, ca, eK, eL, cb, cc, eM, ap, aq int32
	var ar, eN, eO, eP, Q, eQ, bj, eR, eS, as, eT, eU, eV, at, eW, cd int32
	var au, av, aw, ax, ay, eX, eY, eZ, e0, e1, e2, H, e3, e4, e5, ce int32
	var e6, az, e7, e8, e9, cf, cg, aA, fa, fb, R, fc, ch, fd, fe, ff int32
	var bk, fg, bl, fh, fi, aB, fj, S, fk, fl, fm, fn, fo, I, fp, fq int32
	var fr, fs, ft, fu, bm, J, aC, ci, aD, aE, fv, fw, fx, fy, fz, fA int32
	var fB, T, fC, fD, aF, aG, t, fE, cj, fF, fG, ck, fH, fI, aH, fJ int32
	var cl, fK, fL, bn, cm, fM, fN, cn, co, fO, aI, aJ, aK, fP, fQ, fR int32
	var U, fS, bo, fT, fU, aL, fV, fW, fX, aM, fY, cp, aN, aO, aP, aQ int32
	var aR, fZ, f0, f1, f2, f3, f4, K, f5, f6, f7, cq, f8, bp, f9, ga int32
	var gb, gc, j, k, l, n, gd, ge, gf, gg, gh, gi, aS, gj, gk, gl int32
	_ = ga
	aT = 0
	cr = m.G1
	if cr == 2 {
		goto n
	}
	u = l0
	W = l1
	aU = aT
	X = aT
o:
	cA = m.G1
	if cA == 2 {
		goto p
	}
	e = aT
q:
	cH = m.G1
	bq = 0
	if base.B2i32(cH == bq)|base.B2i32(e == bq) != 0 {
		goto r
	}
	h = aU
s:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	i = X
u:
	d7 = m.G1
	if d7 != 0 {
		goto v
	}
	ai = base.B2i32(h == 2)
w:
	d8 = m.G1
	if d8 == 0 {
		goto x
	}
	L = ai
y:
	ea = m.G1
	if L != 0 {
		goto z
	}
	b5 = 1
A:
	if b5 != 0 {
		goto B
	}
	bg = L
C:
	ef = m.G1
	if ef == 0 {
		goto D
	}
	N = bg
E:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	az = h
G:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	cf = N
I:
	cg = cf
	aA = az
J:
	fa = m.G1
	if fa == 0 {
		goto K
	}
	R = cg
L:
	fc = m.G1
	if R != 0 {
		goto M
	}
	ch = 1
N:
	if ch != 0 {
		goto O
	}
	bl = R
P:
	fh = m.G1
	if fh == 0 {
		goto Q
	}
	aB = bl
R:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	bp = aA
T:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
V:
	gc = m.G1
	if gc == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	cx = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(V)+4))
	u = cw
	W = cz
	aU = cx
	X = cy
	goto o
a:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = n
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = j
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = l
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 16
	m.StepsLeft = b
	return 0
p:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	e = cG
	goto q
r:
	aV = 0
	cI = m.G1
	if cI == 2 {
		goto X
	}
	f = 1
	c = u
	br = aV
	bs = aV
Y:
	cR = m.G1
	if cR == 2 {
		goto Z
	}
	aW = aV
aa:
	cY = m.G1
	if cY == 0 {
		goto ab
	}
	v = br
	o = bs
ac:
	cZ = m.G1
	if cZ == 0 {
		goto ad
	}
	Z = f
	aa = c
	a3 = v
	ab = o
ae:
	c6 = m.G1
	bx = 0
	if base.B2i32(c6 == bx)|base.B2i32(aW == bx) != 0 {
		goto af
	}
	by = a3
ag:
	x = Z
	y = aa
	p = by
	z = ab
b:
	c9 = m.G1
	if c9 == 0 {
		goto ah
	}
	bz = x
	bA = y
	bB = p
	bC = z
ai:
	da = m.G1
	if da == 0 {
		goto aj
	}
	a4 = bz
ak:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(aW == 1) != 0 {
		goto al
	}
am:
	de = m.G1
	if de == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	do = m.G1
	if do == 1 {
		j = u
		k = aU
		l = X
		n = 0
		goto a
	}
	h = bJ
	goto s
X:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	f = cN
	c = cQ
	br = cO
	bs = cP
	goto Y
g:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bI
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bE
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bH
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	bJ = 0
	goto f
Z:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aW = cX
	goto aa
ab:
	bt = 2
	v = bt
	o = base.B2i32(c == bt)
	goto ac
ad:
	if o != 0 {
		x = f
		y = c
		p = v
		z = o
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if c0 == 0 {
		bz = f
		bA = c
		bB = v
		bC = o
		goto ai
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aX <= f {
		x = f
		y = c
		p = v
		z = o
		goto b
	}
	if f < 0 {
		goto ao
	}
	w = f
ap:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c1&32 == 0 {
		goto aq
	}
	bw = 2
	c2 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c2+w<<(uint(bw)%32))))
	if a0 == -1 {
		x = w
		y = c
		p = bw
		z = a0
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	a1 = a0
	a2 = c3
ar:
	c4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c5 = *(*int32)(unsafe.Add(a, uint32(a2+w<<2)))
	Z = c5 - a1
	aa = c4
	a3 = a2
	ab = a1
	goto ae
ao:
	aY = f + aX
	if aY <= 0 {
		x = aY
		y = c
		p = v
		z = o
		goto b
	}
	w = aY
	goto ap
aq:
	bu = 2
	bv = c + 36
	aZ = *(*int32)(unsafe.Add(a, uint32(bv+w<<(uint(bu)%32))))
	if aZ == -1 {
		x = w
		y = c
		p = bu
		z = aZ
		goto b
	}
	a1 = aZ
	a2 = bv + aX<<2
	goto ar
af:
	m.StepsLeft = b - 1
	c7 = Fn7620(m, aa, ab, Z)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		bE = Z
		bF = aa
		bG = a3
		bH = ab
		bI = 0
		goto g
	}
	by = c7
	goto ag
ah:
	bJ = p
	goto f
aj:
	db = *(*int32)(unsafe.Add(a, _consts[2]))
	a4 = db
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3992(m, a4, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dd = m.G1
	if dd == bD {
		bE = a4
		bF = bA
		bG = bB
		bH = bC
		bI = bD
		goto g
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bK = 2
	a5 = 0
	dq = m.G1
	if dq == bK {
		goto as
	}
	g = bK
	d = u
	bL = a5
	bM = a5
at:
	dz = m.G1
	if dz == 2 {
		goto au
	}
	a6 = a5
av:
	dG = m.G1
	if dG == 0 {
		goto aw
	}
	A = bL
	q = bM
ax:
	dH = m.G1
	if dH == 0 {
		goto ay
	}
	ae = g
	af = d
	bd = A
	ag = q
az:
	dO = m.G1
	bR = 0
	if base.B2i32(dO == bR)|base.B2i32(a6 == bR) != 0 {
		goto aA
	}
	bS = bd
aB:
	C = ae
	D = af
	r = bS
	E = ag
c:
	dR = m.G1
	if dR == 0 {
		goto aC
	}
	bT = C
	bU = D
	bV = r
	bW = E
aD:
	dS = m.G1
	if dS == 0 {
		goto aE
	}
	be = bT
aF:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(a6 == 1) != 0 {
		goto aG
	}
aH:
	dW = m.G1
	if dW == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b4 = 1
	d6 = m.G1
	if d6 == b4 {
		j = u
		k = h
		l = X
		n = b4
		goto a
	}
	i = b3
	goto u
as:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(ad)))
	dw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	g = dv
	d = dy
	bL = dw
	bM = dx
	goto at
i:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = b2
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bY
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = b1
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	b3 = 0
	goto h
au:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	a6 = dF
	goto av
aw:
	bN = 2
	A = bN
	q = base.B2i32(d == bN)
	goto ax
ay:
	if q != 0 {
		C = g
		D = d
		r = A
		E = q
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if dI == 0 {
		bT = g
		bU = d
		bV = A
		bW = q
		goto aD
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if a7 <= g {
		C = g
		D = d
		r = A
		E = q
		goto c
	}
	if g < 0 {
		goto aJ
	}
	B = g
aK:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dJ&32 == 0 {
		goto aL
	}
	bQ = 2
	dK = *(*int32)(unsafe.Add(a, uint32(d+44)))
	ba = *(*int32)(unsafe.Add(a, uint32(dK+B<<(uint(bQ)%32))))
	if ba == -1 {
		C = B
		D = d
		r = bQ
		E = ba
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bb = ba
	bc = dL
aM:
	dM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dN = *(*int32)(unsafe.Add(a, uint32(bc+B<<2)))
	ae = dN - bb
	af = dM
	bd = bc
	ag = bb
	goto az
aJ:
	a8 = g + a7
	if a8 <= 0 {
		C = a8
		D = d
		r = A
		E = q
		goto c
	}
	B = a8
	goto aK
aL:
	bO = 2
	bP = d + 36
	a9 = *(*int32)(unsafe.Add(a, uint32(bP+B<<(uint(bO)%32))))
	if a9 == -1 {
		C = B
		D = d
		r = bO
		E = a9
		goto c
	}
	bb = a9
	bc = bP + a7<<2
	goto aM
aA:
	m.StepsLeft = b - 1
	dP = Fn7620(m, af, ag, ae)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		bY = ae
		bZ = af
		b0 = bd
		b1 = ag
		b2 = 0
		goto i
	}
	bS = dP
	goto aB
aC:
	b3 = r
	goto h
aE:
	dT = *(*int32)(unsafe.Add(a, _consts[2]))
	be = dT
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3992(m, be, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	bX = 1
	dV = m.G1
	if dV == bX {
		bY = be
		bZ = bU
		b0 = bV
		b1 = bW
		b2 = bX
		goto i
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ai = u
	goto w
x:
	if ai != 0 {
		cg = ai
		aA = h
		goto J
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[5]))
	L = d9
	goto y
z:
	b5 = ea
	goto A
B:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(e == 2) != 0 {
		goto aN
	}
	bf = L
aO:
	ee = m.G1
	if ee == 0 {
		goto aP
	}
aQ:
	bg = bf
	goto C
aN:
	m.StepsLeft = b - 1
	ec = Fn7938(m, 16837903, 3)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = L
		k = h
		l = i
		n = 2
		goto a
	}
	bf = ec
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[5])) = bf
	goto aQ
D:
	m.StepsLeft = b - 1
	eg = Fn7944(m, bg)
	a = m.M
	b = m.StepsLeft
	N = eg
	goto E
F:
	O = 0
	ei = m.G1
	if ei == 2 {
		goto aR
	}
	bh = h
	G = 10
	aj = O
	b6 = O
	ak = O
	al = O
aS:
	et = m.G1
	if et == 2 {
		goto aT
	}
	P = O
aU:
	eA = m.G1
	if eA == 0 {
		goto aV
	}
	an = bh
	s = b6
aW:
	eC = m.G1
	b7 = 0
	if base.B2i32(eC == b7)|base.B2i32(P == b7) != 0 {
		goto aX
	}
	b8 = an
aY:
	eF = m.G1
	if eF == 0 {
		goto aZ
	}
	ao = b8
a0:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(P == 1) != 0 {
		goto a1
	}
a2:
	eJ = m.G1
	if eJ == 0 {
		goto a3
	}
	ap = ao
	aq = ak
	ar = al
a4:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(P == 2) != 0 {
		goto a5
	}
	Q = ap
a6:
	eQ = m.G1
	if eQ != 0 {
		goto a7
	}
	bj = base.B2i32(aj == 0)
a8:
	eR = m.G1
	if eR == 0 {
		goto a9
	}
	as = Q
ba:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(P == 3) != 0 {
		goto bb
	}
bc:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
	at = as
j:
	eW = m.G1
	if eW == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e6 = m.G1
	if e6 == 1 {
		j = N
		k = h
		l = i
		n = 3
		goto a
	}
	az = ce
	goto G
aR:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 24
	em = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(F)))
	eo = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(F)+16))
	er = *(*int32)(unsafe.Add(a, uint32(F)+20))
	es = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bh = en
	G = es
	aj = eo
	b6 = ep
	ak = eq
	al = er
	goto aS
d:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = ay
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ax
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 24
	ce = 0
	goto k
aT:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	P = ez
	goto aU
aV:
	eB = m.G0
	am = eB - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bh
	an = am + 12
	s = am
	goto aW
aX:
	m.StepsLeft = b - 1
	eD = Fn7605(m, an)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		au = an
		av = G
		aw = ak
		ax = al
		ay = 0
		goto d
	}
	b8 = eD
	goto aY
aZ:
	eG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ao = eG
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn7609(m, ao)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	eI = m.G1
	if eI == b9 {
		au = ao
		av = G
		aw = ak
		ax = al
		ay = b9
		goto d
	}
	goto a2
a3:
	bi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ca = bi + 16
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+1)))
	if eK&32 != 0 {
		goto bf
	}
	cb = ca
bg:
	if aj != 0 {
		goto bh
	}
	cc = s + 8
bi:
	eM = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	ap = eM
	aq = cb
	ar = cc
	goto a4
bf:
	eL = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = eL
	goto bg
bh:
	cc = 0
	goto bi
a5:
	m.StepsLeft = b - 1
	eO = Fn3280(m, aq, ap, ar, 0, G, 7)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		au = ap
		av = G
		aw = aq
		ax = ar
		ay = 2
		goto d
	}
	Q = eO
	goto a6
a7:
	bj = G
	goto a8
a9:
	if bj != 0 {
		at = Q
		goto j
	}
	if Q != 2 {
		at = Q
		goto j
	}
	eS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	as = eS
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn3285(m, as)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		au = as
		av = bj
		aw = aq
		ax = ar
		ay = 3
		goto d
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.G0 = s + 16
	if at == 2 {
		goto bj
	}
	cd = at
bk:
	ce = cd
	goto k
bj:
	cd = 1
	goto bk
H:
	m.StepsLeft = b - 1
	e8 = Fn4774(m, W, N, az)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		j = N
		k = az
		l = i
		n = 4
		goto a
	}
	cf = e8
	goto I
K:
	fb = *(*int32)(unsafe.Add(a, _consts[6]))
	R = fb
	goto L
M:
	ch = fc
	goto N
O:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 5) != 0 {
		goto bl
	}
	bk = R
bm:
	fg = m.G1
	if fg == 0 {
		goto bn
	}
bo:
	bl = bk
	goto P
bl:
	m.StepsLeft = b - 1
	fe = Fn7938(m, 16781491, 4)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		j = R
		k = aA
		l = i
		n = 5
		goto a
	}
	bk = fe
	goto bm
bn:
	*(*int32)(unsafe.Add(a, _consts[6])) = bk
	goto bo
Q:
	m.StepsLeft = b - 1
	fi = Fn7944(m, bl)
	a = m.M
	b = m.StepsLeft
	aB = fi
	goto R
S:
	S = 0
	fk = m.G1
	if fk == 2 {
		goto bp
	}
	bm = i
	J = 10
	aC = S
	ci = S
	aD = S
	aE = S
bq:
	fv = m.G1
	if fv == 2 {
		goto br
	}
	T = S
bs:
	fC = m.G1
	if fC == 0 {
		goto bt
	}
	aG = bm
	t = ci
bu:
	fE = m.G1
	cj = 0
	if base.B2i32(fE == cj)|base.B2i32(T == cj) != 0 {
		goto bv
	}
	ck = aG
bw:
	fH = m.G1
	if fH == 0 {
		goto bx
	}
	aH = ck
by:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(T == 1) != 0 {
		goto bz
	}
bA:
	fL = m.G1
	if fL == 0 {
		goto bB
	}
	aI = aH
	aJ = aD
	aK = aE
bC:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(T == 2) != 0 {
		goto bD
	}
	U = aI
bE:
	fS = m.G1
	if fS != 0 {
		goto bF
	}
	bo = base.B2i32(aC == 0)
bG:
	fT = m.G1
	if fT == 0 {
		goto bH
	}
	aL = U
bI:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(T == 3) != 0 {
		goto bJ
	}
bK:
	fX = m.G1
	if fX == 0 {
		goto bL
	}
	aM = aL
l:
	fY = m.G1
	if fY == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f8 = m.G1
	if f8 == 1 {
		j = aB
		k = aA
		l = i
		n = 6
		goto a
	}
	bp = cq
	goto T
bp:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 24
	fo = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(I)))
	fq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(I)+20))
	fu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bm = fp
	J = fu
	aC = fq
	ci = fr
	aD = fs
	aE = ft
	goto bq
e:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = aR
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = aQ
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 24
	cq = 0
	goto m
br:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	T = fB
	goto bs
bt:
	fD = m.G0
	aF = fD - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bm
	aG = aF + 12
	t = aF
	goto bu
bv:
	m.StepsLeft = b - 1
	fF = Fn7605(m, aG)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		aN = aG
		aO = J
		aP = aD
		aQ = aE
		aR = 0
		goto e
	}
	ck = fF
	goto bw
bx:
	fI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aH = fI
	goto by
bz:
	m.StepsLeft = b - 1
	Fn7609(m, aH)
	a = m.M
	b = m.StepsLeft
	cl = 1
	fK = m.G1
	if fK == cl {
		aN = aH
		aO = J
		aP = aD
		aQ = aE
		aR = cl
		goto e
	}
	goto bA
bB:
	bn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cm = bn + 16
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+1)))
	if fM&32 != 0 {
		goto bN
	}
	cn = cm
bO:
	if aC != 0 {
		goto bP
	}
	co = t + 8
bQ:
	fO = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	aI = fO
	aJ = cn
	aK = co
	goto bC
bN:
	fN = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = fN
	goto bO
bP:
	co = 0
	goto bQ
bD:
	m.StepsLeft = b - 1
	fQ = Fn3280(m, aJ, aI, aK, 0, J, 7)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		aN = aI
		aO = J
		aP = aJ
		aQ = aK
		aR = 2
		goto e
	}
	U = fQ
	goto bE
bF:
	bo = J
	goto bG
bH:
	if bo != 0 {
		aM = U
		goto l
	}
	if U != 2 {
		aM = U
		goto l
	}
	fU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aL = fU
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn3285(m, aL)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		aN = aL
		aO = bo
		aP = aJ
		aQ = aK
		aR = 3
		goto e
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	m.G0 = t + 16
	if aM == 2 {
		goto bR
	}
	cp = aM
bS:
	cq = cp
	goto m
bR:
	cp = 1
	goto bS
U:
	m.StepsLeft = b - 1
	ga = Fn4774(m, W, aB, bp)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		j = aB
		k = bp
		l = i
		n = 7
		goto a
	}
	goto V
W:
	m.StepsLeft = b
	return 1
}
func Fn429(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, cp, cq, cr, cs, ct, W, cu, cv, cw, cx, t, X, Y, aS, cy int32
	var cz, cA, cB, cC, cD, cE, e, cF, bp, aT, cG, cH, cI, cJ, cK, Z int32
	var cL, cM, cN, cO, f, c, bq, br, cP, cQ, cR, cS, cT, cU, cV, aU int32
	var cW, bs, u, n, cX, cY, aV, aW, v, cZ, bt, bu, aX, bv, c0, aY int32
	var c1, aZ, a0, c2, c3, aa, ab, a1, ac, c4, bw, c5, c6, bx, w, x int32
	var o, y, c7, by, bz, bA, bB, c8, c9, a2, da, bC, db, dc, bD, bE int32
	var bF, bG, bH, dd, de, df, dg, dh, di, ad, dj, dk, dl, bI, dm, z int32
	var dn, bJ, a3, do, dp, dq, dr, ds, ae, dt, du, dv, dw, g, d, bK int32
	var bL, dx, dy, dz, dA, dB, dC, dD, a4, dE, bM, A, p, dF, dG, a5 int32
	var a6, B, dH, bN, bO, a7, bP, dI, a8, dJ, a9, ba, dK, dL, af, ag int32
	var bb, ah, dM, bQ, dN, dO, bR, C, D, q, E, dP, bS, bT, bU, bV int32
	var dQ, dR, bc, dS, bW, dT, dU, bX, bY, bZ, b0, b1, dV, dW, dX, dY int32
	var dZ, d0, ai, d1, d2, d3, b2, b3, d4, h, d5, d6, N, d7, b4, d8 int32
	var d9, ea, bd, eb, be, ec, ed, O, ee, P, ef, eg, eh, ei, ej, F int32
	var ek, el, em, en, eo, ep, bf, G, aj, b5, ak, al, eq, er, es, et int32
	var eu, ev, ew, Q, ex, ey, am, an, r, ez, b6, eA, eB, b7, eC, eD int32
	var ao, eE, b8, eF, eG, bg, b9, eH, eI, ca, cb, eJ, ap, aq, ar, eK int32
	var eL, eM, R, eN, bh, eO, eP, as, eQ, eR, eS, at, eT, cc, au, av int32
	var aw, ax, ay, eU, eV, eW, eX, eY, eZ, H, e0, e1, e2, cd, e3, I int32
	var e4, e5, e6, ce, e7, bi, e8, e9, S, fa, cf, fb, fc, fd, bj, fe int32
	var bk, ff, fg, az, fh, T, fi, fj, fk, fl, fm, J, fn, fo, fp, fq int32
	var fr, fs, bl, K, aA, cg, aB, aC, ft, fu, fv, fw, fx, fy, fz, U int32
	var fA, fB, aD, aE, s, fC, ch, fD, fE, ci, fF, fG, aF, fH, cj, fI int32
	var fJ, bm, ck, fK, fL, cl, cm, fM, aG, aH, aI, fN, fO, fP, V, fQ int32
	var bn, fR, fS, aJ, fT, fU, fV, aK, fW, cn, aL, aM, aN, aO, aP, fX int32
	var fY, fZ, f0, f1, f2, L, f3, f4, f5, co, f6, bo, f7, f8, f9, ga int32
	var i, j, k, l, gb, gc, gd, ge, gf, gg, aQ, gh, gi, gj int32
	_ = f8
	aR = 0
	cp = m.G1
	if cp == 2 {
		goto o
	}
	t = l0
	X = l1
	Y = aR
	aS = aR
p:
	cy = m.G1
	if cy == 2 {
		goto q
	}
	e = aR
r:
	cF = m.G1
	bp = 0
	if base.B2i32(cF == bp)|base.B2i32(e == bp) != 0 {
		goto s
	}
	z = aS
t:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	h = t
v:
	d5 = m.G1
	if d5 == 0 {
		goto w
	}
	N = Y
x:
	d7 = m.G1
	if N != 0 {
		goto y
	}
	b4 = 1
z:
	if b4 != 0 {
		goto A
	}
	be = N
B:
	ec = m.G1
	if ec == 0 {
		goto C
	}
	O = be
D:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	I = z
F:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	ce = O
H:
	e7 = m.G1
	if e7 != 0 {
		goto I
	}
	bi = base.B2i32(h == 2)
J:
	e8 = m.G1
	if e8 == 0 {
		goto K
	}
	S = bi
L:
	fa = m.G1
	if S != 0 {
		goto M
	}
	cf = 1
N:
	if cf != 0 {
		goto O
	}
	bk = S
P:
	ff = m.G1
	if ff == 0 {
		goto Q
	}
	az = bk
R:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	bo = h
T:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
f:
	ga = m.G1
	if ga == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 16
	ct = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(W)))
	cv = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	t = cu
	X = cx
	Y = cv
	aS = cw
	goto p
a:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = l
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = i
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = k
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 16
	m.StepsLeft = b
	return 0
q:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	e = cE
	goto r
s:
	aT = 0
	cG = m.G1
	if cG == 2 {
		goto W
	}
	f = 1
	c = t
	bq = aT
	br = aT
X:
	cP = m.G1
	if cP == 2 {
		goto Y
	}
	aU = aT
Z:
	cW = m.G1
	if cW == 0 {
		goto aa
	}
	u = bq
	n = br
ab:
	cX = m.G1
	if cX == 0 {
		goto ac
	}
	aa = f
	ab = c
	a1 = u
	ac = n
ad:
	c4 = m.G1
	bw = 0
	if base.B2i32(c4 == bw)|base.B2i32(aU == bw) != 0 {
		goto ae
	}
	bx = a1
af:
	w = aa
	x = ab
	o = bx
	y = ac
b:
	c7 = m.G1
	if c7 == 0 {
		goto ag
	}
	by = w
	bz = x
	bA = o
	bB = y
ah:
	c8 = m.G1
	if c8 == 0 {
		goto ai
	}
	a2 = by
aj:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aU == 1) != 0 {
		goto ak
	}
al:
	dc = m.G1
	if dc == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dm = m.G1
	if dm == 1 {
		i = t
		j = Y
		k = aS
		l = 0
		goto a
	}
	z = bI
	goto t
W:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	cM = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f = cL
	c = cO
	bq = cM
	br = cN
	goto X
h:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bH
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bD
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bG
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 16
	bI = 0
	goto g
Y:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aU = cV
	goto Z
aa:
	bs = 2
	u = bs
	n = base.B2i32(c == bs)
	goto ab
ac:
	if n != 0 {
		w = f
		x = c
		o = u
		y = n
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if cY == 0 {
		by = f
		bz = c
		bA = u
		bB = n
		goto ah
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aV <= f {
		w = f
		x = c
		o = u
		y = n
		goto b
	}
	if f < 0 {
		goto an
	}
	v = f
ao:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cZ&32 == 0 {
		goto ap
	}
	bv = 2
	c0 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aY = *(*int32)(unsafe.Add(a, uint32(c0+v<<(uint(bv)%32))))
	if aY == -1 {
		w = v
		x = c
		o = bv
		y = aY
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aZ = aY
	a0 = c1
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c3 = *(*int32)(unsafe.Add(a, uint32(a0+v<<2)))
	aa = c3 - aZ
	ab = c2
	a1 = a0
	ac = aZ
	goto ad
an:
	aW = f + aV
	if aW <= 0 {
		w = aW
		x = c
		o = u
		y = n
		goto b
	}
	v = aW
	goto ao
ap:
	bt = 2
	bu = c + 36
	aX = *(*int32)(unsafe.Add(a, uint32(bu+v<<(uint(bt)%32))))
	if aX == -1 {
		w = v
		x = c
		o = bt
		y = aX
		goto b
	}
	aZ = aX
	a0 = bu + aV<<2
	goto aq
ae:
	m.StepsLeft = b - 1
	c5 = Fn7620(m, ab, ac, aa)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		bD = aa
		bE = ab
		bF = a1
		bG = ac
		bH = 0
		goto h
	}
	bx = c5
	goto af
ag:
	bI = o
	goto g
ai:
	c9 = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = c9
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3992(m, a2, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	bC = 1
	db = m.G1
	if db == bC {
		bD = a2
		bE = bz
		bF = bA
		bG = bB
		bH = bC
		goto h
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bJ = 2
	a3 = 0
	do = m.G1
	if do == bJ {
		goto ar
	}
	g = bJ
	d = t
	bK = a3
	bL = a3
as:
	dx = m.G1
	if dx == 2 {
		goto at
	}
	a4 = a3
au:
	dE = m.G1
	if dE == 0 {
		goto av
	}
	A = bK
	p = bL
aw:
	dF = m.G1
	if dF == 0 {
		goto ax
	}
	af = g
	ag = d
	bb = A
	ah = p
ay:
	dM = m.G1
	bQ = 0
	if base.B2i32(dM == bQ)|base.B2i32(a4 == bQ) != 0 {
		goto az
	}
	bR = bb
aA:
	C = af
	D = ag
	q = bR
	E = ah
c:
	dP = m.G1
	if dP == 0 {
		goto aB
	}
	bS = C
	bT = D
	bU = q
	bV = E
aC:
	dQ = m.G1
	if dQ == 0 {
		goto aD
	}
	bc = bS
aE:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(a4 == 1) != 0 {
		goto aF
	}
aG:
	dU = m.G1
	if dU == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b3 = 1
	d4 = m.G1
	if d4 == b3 {
		i = t
		j = Y
		k = z
		l = b3
		goto a
	}
	h = b2
	goto v
ar:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(ae)))
	du = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	g = dt
	d = dw
	bK = du
	bL = dv
	goto as
j:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = b1
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bX
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 16
	b2 = 0
	goto i
at:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	a4 = dD
	goto au
av:
	bM = 2
	A = bM
	p = base.B2i32(d == bM)
	goto aw
ax:
	if p != 0 {
		C = g
		D = d
		q = A
		E = p
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if dG == 0 {
		bS = g
		bT = d
		bU = A
		bV = p
		goto aC
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if a5 <= g {
		C = g
		D = d
		q = A
		E = p
		goto c
	}
	if g < 0 {
		goto aI
	}
	B = g
aJ:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dH&32 == 0 {
		goto aK
	}
	bP = 2
	dI = *(*int32)(unsafe.Add(a, uint32(d+44)))
	a8 = *(*int32)(unsafe.Add(a, uint32(dI+B<<(uint(bP)%32))))
	if a8 == -1 {
		C = B
		D = d
		q = bP
		E = a8
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d+48)))
	a9 = a8
	ba = dJ
aL:
	dK = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dL = *(*int32)(unsafe.Add(a, uint32(ba+B<<2)))
	af = dL - a9
	ag = dK
	bb = ba
	ah = a9
	goto ay
aI:
	a6 = g + a5
	if a6 <= 0 {
		C = a6
		D = d
		q = A
		E = p
		goto c
	}
	B = a6
	goto aJ
aK:
	bN = 2
	bO = d + 36
	a7 = *(*int32)(unsafe.Add(a, uint32(bO+B<<(uint(bN)%32))))
	if a7 == -1 {
		C = B
		D = d
		q = bN
		E = a7
		goto c
	}
	a9 = a7
	ba = bO + a5<<2
	goto aL
az:
	m.StepsLeft = b - 1
	dN = Fn7620(m, ag, ah, af)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		bX = af
		bY = ag
		bZ = bb
		b0 = ah
		b1 = 0
		goto j
	}
	bR = dN
	goto aA
aB:
	b2 = q
	goto i
aD:
	dR = *(*int32)(unsafe.Add(a, _consts[2]))
	bc = dR
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3992(m, bc, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dT = m.G1
	if dT == bW {
		bX = bc
		bY = bT
		bZ = bU
		b0 = bV
		b1 = bW
		goto j
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	d6 = *(*int32)(unsafe.Add(a, _consts[7]))
	N = d6
	goto x
y:
	b4 = d7
	goto z
A:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 2) != 0 {
		goto aM
	}
	bd = N
aN:
	eb = m.G1
	if eb == 0 {
		goto aO
	}
aP:
	be = bd
	goto B
aM:
	m.StepsLeft = b - 1
	d9 = Fn7938(m, 16837903, 3)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		i = h
		j = N
		k = z
		l = 2
		goto a
	}
	bd = d9
	goto aN
aO:
	*(*int32)(unsafe.Add(a, _consts[7])) = bd
	goto aP
C:
	m.StepsLeft = b - 1
	ed = Fn7944(m, be)
	a = m.M
	b = m.StepsLeft
	O = ed
	goto D
E:
	P = 0
	ef = m.G1
	if ef == 2 {
		goto aQ
	}
	bf = z
	G = 10
	aj = P
	b5 = P
	ak = P
	al = P
aR:
	eq = m.G1
	if eq == 2 {
		goto aS
	}
	Q = P
aT:
	ex = m.G1
	if ex == 0 {
		goto aU
	}
	an = bf
	r = b5
aV:
	ez = m.G1
	b6 = 0
	if base.B2i32(ez == b6)|base.B2i32(Q == b6) != 0 {
		goto aW
	}
	b7 = an
aX:
	eC = m.G1
	if eC == 0 {
		goto aY
	}
	ao = b7
aZ:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(Q == 1) != 0 {
		goto a0
	}
a1:
	eG = m.G1
	if eG == 0 {
		goto a2
	}
	ap = ao
	aq = ak
	ar = al
a3:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(Q == 2) != 0 {
		goto a4
	}
	R = ap
a5:
	eN = m.G1
	if eN != 0 {
		goto a6
	}
	bh = base.B2i32(aj == 0)
a7:
	eO = m.G1
	if eO == 0 {
		goto a8
	}
	as = R
a9:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(Q == 3) != 0 {
		goto ba
	}
bb:
	eS = m.G1
	if eS == 0 {
		goto bc
	}
	at = as
k:
	eT = m.G1
	if eT == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e3 = m.G1
	if e3 == 1 {
		i = h
		j = O
		k = z
		l = 3
		goto a
	}
	I = cd
	goto F
aQ:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 24
	ej = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(F)))
	el = *(*int32)(unsafe.Add(a, uint32(F)+8))
	em = *(*int32)(unsafe.Add(a, uint32(F)+12))
	en = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bf = ek
	G = ep
	aj = el
	b5 = em
	ak = en
	al = eo
	goto aR
d:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = ay
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ax
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 24
	cd = 0
	goto l
aS:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	Q = ew
	goto aT
aU:
	ey = m.G0
	am = ey - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bf
	an = am + 12
	r = am
	goto aV
aW:
	m.StepsLeft = b - 1
	eA = Fn7605(m, an)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		au = an
		av = G
		aw = ak
		ax = al
		ay = 0
		goto d
	}
	b7 = eA
	goto aX
aY:
	eD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ao = eD
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn7609(m, ao)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	eF = m.G1
	if eF == b8 {
		au = ao
		av = G
		aw = ak
		ax = al
		ay = b8
		goto d
	}
	goto a1
a2:
	bg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b9 = bg + 16
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+1)))
	if eH&32 != 0 {
		goto be
	}
	ca = b9
bf:
	if aj != 0 {
		goto bg
	}
	cb = r + 8
bh:
	eJ = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	ap = eJ
	aq = ca
	ar = cb
	goto a3
be:
	eI = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = eI
	goto bf
bg:
	cb = 0
	goto bh
a4:
	m.StepsLeft = b - 1
	eL = Fn3280(m, aq, ap, ar, 0, G, 7)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		au = ap
		av = G
		aw = aq
		ax = ar
		ay = 2
		goto d
	}
	R = eL
	goto a5
a6:
	bh = G
	goto a7
a8:
	if bh != 0 {
		at = R
		goto k
	}
	if R != 2 {
		at = R
		goto k
	}
	eP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	as = eP
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn3285(m, as)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		au = as
		av = bh
		aw = aq
		ax = ar
		ay = 3
		goto d
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	m.G0 = r + 16
	if at == 2 {
		goto bi
	}
	cc = at
bj:
	cd = cc
	goto l
bi:
	cc = 1
	goto bj
G:
	m.StepsLeft = b - 1
	e5 = Fn4774(m, X, O, I)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		i = h
		j = O
		k = I
		l = 4
		goto a
	}
	ce = e5
	goto H
I:
	bi = ce
	goto J
K:
	if bi != 0 {
		goto f
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[8]))
	S = e9
	goto L
M:
	cf = fa
	goto N
O:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 5) != 0 {
		goto bk
	}
	bj = S
bl:
	fe = m.G1
	if fe == 0 {
		goto bm
	}
bn:
	bk = bj
	goto P
bk:
	m.StepsLeft = b - 1
	fc = Fn7938(m, 16781491, 4)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		i = h
		j = S
		k = I
		l = 5
		goto a
	}
	bj = fc
	goto bl
bm:
	*(*int32)(unsafe.Add(a, _consts[8])) = bj
	goto bn
Q:
	m.StepsLeft = b - 1
	fg = Fn7944(m, bk)
	a = m.M
	b = m.StepsLeft
	az = fg
	goto R
S:
	T = 0
	fi = m.G1
	if fi == 2 {
		goto bo
	}
	bl = h
	K = 10
	aA = T
	cg = T
	aB = T
	aC = T
bp:
	ft = m.G1
	if ft == 2 {
		goto bq
	}
	U = T
br:
	fA = m.G1
	if fA == 0 {
		goto bs
	}
	aE = bl
	s = cg
bt:
	fC = m.G1
	ch = 0
	if base.B2i32(fC == ch)|base.B2i32(U == ch) != 0 {
		goto bu
	}
	ci = aE
bv:
	fF = m.G1
	if fF == 0 {
		goto bw
	}
	aF = ci
bx:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(U == 1) != 0 {
		goto by
	}
bz:
	fJ = m.G1
	if fJ == 0 {
		goto bA
	}
	aG = aF
	aH = aB
	aI = aC
bB:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(U == 2) != 0 {
		goto bC
	}
	V = aG
bD:
	fQ = m.G1
	if fQ != 0 {
		goto bE
	}
	bn = base.B2i32(aA == 0)
bF:
	fR = m.G1
	if fR == 0 {
		goto bG
	}
	aJ = V
bH:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(U == 3) != 0 {
		goto bI
	}
bJ:
	fV = m.G1
	if fV == 0 {
		goto bK
	}
	aK = aJ
m:
	fW = m.G1
	if fW == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f6 = m.G1
	if f6 == 1 {
		i = h
		j = az
		k = I
		l = 6
		goto a
	}
	bo = co
	goto T
bo:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 24
	fm = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(J)))
	fo = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(J)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bl = fn
	K = fs
	aA = fo
	cg = fp
	aB = fq
	aC = fr
	goto bp
e:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = aP
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aL
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aO
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 24
	co = 0
	goto n
bq:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	U = fz
	goto br
bs:
	fB = m.G0
	aD = fB - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bl
	aE = aD + 12
	s = aD
	goto bt
bu:
	m.StepsLeft = b - 1
	fD = Fn7605(m, aE)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		aL = aE
		aM = K
		aN = aB
		aO = aC
		aP = 0
		goto e
	}
	ci = fD
	goto bv
bw:
	fG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aF = fG
	goto bx
by:
	m.StepsLeft = b - 1
	Fn7609(m, aF)
	a = m.M
	b = m.StepsLeft
	cj = 1
	fI = m.G1
	if fI == cj {
		aL = aF
		aM = K
		aN = aB
		aO = aC
		aP = cj
		goto e
	}
	goto bz
bA:
	bm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ck = bm + 16
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	if fK&32 != 0 {
		goto bM
	}
	cl = ck
bN:
	if aA != 0 {
		goto bO
	}
	cm = s + 8
bP:
	fM = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	aG = fM
	aH = cl
	aI = cm
	goto bB
bM:
	fL = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = fL
	goto bN
bO:
	cm = 0
	goto bP
bC:
	m.StepsLeft = b - 1
	fO = Fn3280(m, aH, aG, aI, 0, K, 7)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		aL = aG
		aM = K
		aN = aH
		aO = aI
		aP = 2
		goto e
	}
	V = fO
	goto bD
bE:
	bn = K
	goto bF
bG:
	if bn != 0 {
		aK = V
		goto m
	}
	if V != 2 {
		aK = V
		goto m
	}
	fS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aJ = fS
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn3285(m, aJ)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		aL = aJ
		aM = bn
		aN = aH
		aO = aI
		aP = 3
		goto e
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	m.G0 = s + 16
	if aK == 2 {
		goto bQ
	}
	cn = aK
bR:
	co = cn
	goto n
bQ:
	cn = 1
	goto bR
U:
	m.StepsLeft = b - 1
	f8 = Fn4774(m, X, az, bo)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		i = bo
		j = az
		k = I
		l = 7
		goto a
	}
	goto f
V:
	m.StepsLeft = b
	return 1
}
func Fn485(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, at, au, av, aw, ax, n, ay, az, aA, aB, aC, o, e, T, U int32
	var V, aD, aE, aF, aG, aH, aI, aJ, d, aK, aL, v, w, c, H, aM int32
	var W, X, aN, aO, I, aP, f, aQ, x, aR, aS, Y, aT, p, aU, aV int32
	var aW, q, aX, aY, aZ, a0, y, a1, Z, a2, a3, a4, a5, a6, aa, a7 int32
	var a8, z, ab, a9, ba, bb, bc, bd, be, bf, ac, bg, bh, A, B, bi int32
	var ad, bj, bk, ae, bl, bm, bn, bo, bp, bq, br, af, bs, bt, bu, ag int32
	var bv, J, bw, C, r, bx, by, s, bz, ah, bA, bB, bC, K, bD, L int32
	var bE, ai, bF, bG, bH, bI, bJ, D, bK, bL, bM, bN, N, O, P, aj int32
	var bO, bP, bQ, bR, bS, bT, bU, Q, bV, bW, l, E, F, g, bX, ak int32
	var bY, bZ, b0, b1, R, b2, S, b3, b4, al, b5, am, an, b6, b7, b8 int32
	var b9, ca, cb, G, cc, cd, ce, ao, cf, ap, aq, cg, h, i, j, k int32
	var ch, ci, cj, ck, cl, cm, t, cn, co, cp int32
	var ar, as int64
	u = 0
	at = m.G1
	if at == 2 {
		goto e
	}
	o = l0
	e = l1
	T = u
	U = u
	V = u
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	d = u
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	w = T
	c = U
	H = V
j:
	aM = m.G1
	W = 0
	if base.B2i32(aM == W)|base.B2i32(d == W) != 0 {
		goto k
	}
	I = w
l:
	aP = m.G1
	if aP != 0 {
		goto m
	}
	f = base.B2i32(I == 0)
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	x = o
p:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
	p = x
r:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
	q = e
t:
	aX = m.G1
	if aX == 0 {
		goto u
	}
v:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(d == 3) != 0 {
		goto w
	}
	y = p
x:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(d == 4) != 0 {
		goto y
	}
	J = q
z:
	bw = m.G1
	if bw == 0 {
		aq = J
		goto A
	}
	C = y
	r = J
B:
	bx = m.G1
	if bx == 0 {
		goto C
	}
	s = f
D:
	bz = m.G1
	if s != 0 {
		goto E
	}
	ah = 1
F:
	if ah != 0 {
		goto G
	}
	L = s
H:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 6) != 0 {
		goto I
	}
	ap = r
J:
	aq = ap
A:
	cg = m.G1
	if cg == 0 {
		goto K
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
	n = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	az = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = ay
	e = aC
	T = az
	U = aA
	V = aB
	goto f
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = k
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = H
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 20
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
	d = aJ
	goto h
i:
	aL = m.G0
	v = aL - 48
	m.G0 = v
	w = v + 40
	c = v
	H = v + 32
	goto j
k:
	X = 0
	m.StepsLeft = b - 1
	aN = Fn529(m, o, e, w, H, X)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		h = o
		i = e
		j = w
		k = X
		goto a
	}
	I = aN
	goto l
m:
	f = I
	goto n
o:
	if f != 0 {
		C = o
		r = e
		goto B
	}
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	x = c + 8
	goto p
q:
	m.StepsLeft = b - 1
	aS = Fn517(m, x)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aT = m.G1
	if aT == Y {
		h = x
		i = e
		j = f
		k = Y
		goto a
	}
	p = aS
	goto r
s:
	m.StepsLeft = b - 1
	aV = Fn474(m, p)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		h = p
		i = e
		j = f
		k = 2
		goto a
	}
	q = aV
	goto t
u:
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	goto v
w:
	m.StepsLeft = b - 1
	aZ = Fn517(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		h = p
		i = q
		j = f
		k = 3
		goto a
	}
	y = aZ
	goto x
y:
	Z = 0
	a2 = m.G1
	if a2 == 2 {
		goto L
	}
	z = y
	ab = Z
M:
	a9 = m.G1
	if a9 == 2 {
		goto N
	}
	ac = Z
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	B = ab
Q:
	bi = m.G1
	ad = 0
	if base.B2i32(bi == ad)|base.B2i32(ac == ad) != 0 {
		goto R
	}
	ae = z
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bv = m.G1
	if bv == 1 {
		h = y
		i = q
		j = f
		k = 4
		goto a
	}
	J = ag
	goto z
L:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	z = a7
	ab = a8
	goto M
U:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(af))) = z
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = B
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	ag = 0
	goto b
N:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ac = bf
	goto O
P:
	bh = m.G0
	A = bh - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	B = A
	goto Q
R:
	m.StepsLeft = b - 1
	bj = Fn3064(m, 2, B)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto U
	}
	ae = bj
	goto S
T:
	m.G0 = B + 16
	ag = ae
	goto b
C:
	by = *(*int32)(unsafe.Add(a, _consts[9]))
	s = by
	goto D
E:
	ah = bz
	goto F
G:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(d == 5) != 0 {
		goto V
	}
	K = s
W:
	bD = m.G1
	if bD == 0 {
		goto X
	}
Y:
	L = K
	goto H
V:
	m.StepsLeft = b - 1
	bB = Fn7938(m, 16891400, 6)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = C
		i = r
		j = s
		k = 5
		goto a
	}
	K = bB
	goto W
X:
	*(*int32)(unsafe.Add(a, _consts[9])) = K
	goto Y
I:
	ai = 0
	bF = m.G1
	if bF == 2 {
		goto Z
	}
	N = C
	O = r
	P = L
	aj = ai
aa:
	bO = m.G1
	if bO == 2 {
		goto ab
	}
	Q = ai
ac:
	bV = m.G1
	if bV == 0 {
		goto ad
	}
	E = N
	F = O
	g = aj
ae:
	bX = m.G1
	ak = 0
	if base.B2i32(bX == ak)|base.B2i32(Q == ak) != 0 {
		goto af
	}
ag:
	bZ = m.G1
	if bZ == 0 {
		goto ah
	}
	R = E
ai:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(Q == 1) != 0 {
		goto aj
	}
	al = F
ak:
	b5 = m.G1
	if b5 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cf = m.G1
	if cf == 1 {
		h = C
		i = r
		j = L
		k = 6
		goto a
	}
	ap = ao
	goto J
Z:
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
	N = bK
	O = bL
	P = bM
	aj = bN
	goto aa
d:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = an
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(G))) = am
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = g
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	ao = 0
	goto c
ab:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	Q = bU
	goto ac
ad:
	bW = m.G0
	l = bW - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = N
	E = l + 12
	F = l + 8
	g = l
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5882(m, E, F)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		am = E
		an = 0
		goto d
	}
	goto ag
ah:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = b1
	goto ai
aj:
	S = 1
	m.StepsLeft = b - 1
	b3 = Fn8624(m, R, P, S, g)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == S {
		am = R
		an = S
		goto d
	}
	al = b3
	goto ak
al:
	m.G0 = g + 16
	ao = al
	goto c
K:
	m.G0 = c + 48
	m.StepsLeft = b
	return aq
}
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ab, ac, ad, ae, af, l, ag, ah, ai, aj, e, j, f, B, ak int32
	var al, am, an, ao, ap, aq, d, ar, as, C, D, k, at, au, E, F int32
	var G, av, aw, ax, ay, az, n, o, aA, H, aB, I, aC, p, aD, aE int32
	var q, aF, J, aG, aH, K, aI, aJ, r, aK, L, aL, aM, s, aN, aO int32
	var t, aP, N, aQ, aR, O, aS, y, z, aT, P, aU, aV, aW, aX, aY int32
	var aZ, a0, c, a1, a2, a3, a4, a5, a6, a7, Q, a8, R, a9, ba, S int32
	var T, bb, U, bc, bd, V, u, be, bf, bg, bh, bi, bj, W, bk, bl int32
	var bm, bn, bo, X, bp, v, bq, br, A, bs, Y, bt, bu, Z, aa, bv int32
	var g, h, i, bw, bx, by, bz, bA, bB, w, bC, bD, bE int32
	x = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	e = l0
	j = l1
	f = l2
	B = x
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	d = x
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	D = x
	k = B
i:
	at = m.G1
	if at == 0 {
		goto j
	}
k:
	au = m.G1
	E = 0
	if base.B2i32(au == E)|base.B2i32(d == E) != 0 {
		goto l
	}
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	n = e
	o = j
q:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
	p = o
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	q = n
u:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
	K = q
w:
	aI = m.G1
	if aI == 0 {
		goto x
	}
	r = K
y:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(d == 3) != 0 {
		goto z
	}
	s = r
A:
	aN = m.G1
	if aN == 0 {
		goto B
	}
	t = p
C:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(d == 4) != 0 {
		goto D
	}
	O = t
E:
	aS = m.G1
	if aS == 0 {
		aa = s
		goto F
	}
	y = s
	z = O
G:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(d == 5) != 0 {
		goto H
	}
	v = y
I:
	bq = m.G1
	if bq == 0 {
		goto J
	}
	A = z
K:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(d == 6) != 0 {
		goto L
	}
	Z = v
M:
	aa = Z
F:
	bv = m.G1
	if bv == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e = ag
	j = ah
	f = ai
	B = aj
	goto e
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = i
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	m.StepsLeft = b
	return 0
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
	C = as - 16
	m.G0 = C
	D = base.B2i32(e < 0)
	k = C
	goto i
j:
	if D != 0 {
		goto O
	}
	switch e {
	case 0:
		y = e
		z = j
		goto G
	case 1:
		goto o
	default:
	}
O:
	goto k
l:
	F = 0
	G = 1
	m.StepsLeft = b - 1
	Fn8600(m, e, F, G)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == G {
		g = e
		h = j
		i = F
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	az = *(*int32)(unsafe.Add(a, _consts[10]))
	n = ay
	o = az
	goto q
r:
	H = 0
	m.StepsLeft = b - 1
	aB = Fn8624(m, f, o, H, H)
	a = m.M
	b = m.StepsLeft
	I = 1
	aC = m.G1
	if aC == I {
		g = n
		h = o
		i = I
		goto a
	}
	p = aB
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	aE = *(*int32)(unsafe.Add(a, _consts[11]))
	q = aE
	goto u
v:
	J = 1
	m.StepsLeft = b - 1
	aG = Fn8624(m, f, q, J, k)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == J {
		g = q
		h = p
		i = 2
		goto a
	}
	K = aG
	goto w
x:
	aJ = *(*int32)(unsafe.Add(a, _consts[12]))
	r = aJ
	goto y
z:
	L = 0
	m.StepsLeft = b - 1
	aL = Fn8624(m, f, r, L, L)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		g = r
		h = p
		i = 3
		goto a
	}
	s = aL
	goto A
B:
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	t = aO
	goto C
D:
	N = 0
	m.StepsLeft = b - 1
	aQ = Fn8624(m, f, t, N, N)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		g = s
		h = t
		i = 4
		goto a
	}
	O = aQ
	goto E
H:
	P = 0
	aU = m.G1
	if aU == 2 {
		goto P
	}
	c = f
Q:
	a1 = m.G1
	if a1 == 2 {
		goto R
	}
	Q = P
S:
	a8 = m.G1
	if a8 != 0 {
		goto T
	}
	R = base.B2i32(c == 0)
U:
	a9 = m.G1
	if a9 == 0 {
		goto V
	}
W:
	bb = m.G1
	U = 0
	if base.B2i32(bb == U)|base.B2i32(Q == U) != 0 {
		goto X
	}
	V = c
Y:
	u = V
b:
	be = m.G1
	if be == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bp = m.G1
	if bp == 1 {
		g = y
		h = z
		i = 5
		goto a
	}
	v = X
	goto I
P:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	c = a0
	goto Q
aa:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + W
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = c
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + W
	X = 0
	goto c
R:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Q = a7
	goto S
T:
	R = P
	goto U
V:
	if R != 0 {
		u = c
		goto b
	}
	if c&3 != 0 {
		u = c
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	S = ba & 31
	if int32(1)<<(uint(S)%32)&1098768 != 0 {
		goto ab
	}
	T = 0
ac:
	if T != 0 {
		u = c
		goto b
	}
	goto W
ab:
	T = base.B2i32(uint32(S) <= 20)
	goto ac
X:
	m.StepsLeft = b - 1
	bc = Fn6063(m, c, 2)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto aa
	}
	V = bc
	goto Y
Z:
	X = u
	goto c
J:
	br = *(*int32)(unsafe.Add(a, _consts[12]))
	A = br
	goto K
L:
	Y = 0
	m.StepsLeft = b - 1
	bt = Fn8624(m, v, A, Y, Y)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		g = v
		h = A
		i = 6
		goto a
	}
	Z = bt
	goto M
N:
	m.G0 = k + 16
	m.StepsLeft = b
	return aa
}
func Fn619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var s, c, f, n, P, o, t, u, v, w, Q, x, y, z, R, S int32
	var A, g, h, B, C, T, p, d, U, D, E, V, F, W, q, G int32
	var H, I, X, Y, Z, J, i, b, K, j, r, L, k, l, N, O int32
	s = 0
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	f = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	if s <= f {
		goto g
	}
	if 0 <= base.I32_extend8_s(c) {
		goto e
	}
	y = -1
	if f == y {
		goto h
	}
	z = y
i:
	b = c
	K = z
j:
	if uint32(b-41921) <= 25 {
		goto k
	}
	if uint32(b-42657) <= 23 {
		goto l
	}
	if uint32(b-42913) < 33 {
		goto m
	}
	j = b
n:
	if uint32(b-41953) <= 25 {
		k = j
		l = b - 32
		goto f
	}
	if 23 < uint32(b-42689) {
		r = j
		goto c
	}
	k = j
	l = b - 32
f:
	if b != k {
		goto o
	}
	if b == l {
		O = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = l
q:
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l3))) = K
	O = N
p:
	m.StepsLeft = e
	return O
b:
	b = d
	K = i
	goto j
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(W|f<<8)+uint32(_consts[13]))))
	if q < 0 {
		goto s
	}
	I = l1 + 2
	if l2 == I {
		goto t
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y|q<<8)+uint32(_consts[13]))))
	if Z == 255 {
		goto u
	}
	J = -1
v:
	i = J
	goto b
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((D-65)&255) < 26 {
		goto w
	}
	if 25 < uint32((D-97)&255) {
		F = 0
		goto x
	}
	E = -32
y:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = E + V
	F = 1
x:
	m.StepsLeft = e
	return F
a:
	if uint32(d) < 128 {
		goto e
	}
	if l2 != n {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[14])))
	i = 0 - U
	goto b
d:
	if g < 2 {
		d = c
		goto a
	}
	if uint32(l2) <= uint32(n) {
		d = c
		goto a
	}
	h = 0
	B = c
z:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	C = l1 + h
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C+1))))
	p = T | B<<8
	if g <= h+2 {
		d = p
		goto a
	}
	if uint32(C+2) < uint32(l2) {
		h = h + 1
		B = p
		goto z
	}
	d = p
	goto a
A:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R|o<<8)+uint32(_consts[13]))))
	if S == 255 {
		goto B
	}
	A = -1
C:
	g = A
	goto d
g:
	n = l1 + 1
	if l2 != n {
		goto D
	}
	w = s
E:
	Q = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[14])))
	x = w - Q
	if x == 1 {
		d = c
		goto a
	}
	g = x
	goto d
D:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(P|f<<8)+uint32(_consts[13]))))
	if o < 0 {
		goto F
	}
	v = l1 + 2
	if v != l2 {
		goto A
	}
	w = 1
	goto E
F:
	t = -1
	if o == t {
		goto G
	}
	u = t
H:
	g = u
	goto d
G:
	u = 2
	goto H
h:
	z = 1
	goto i
B:
	A = 3
	goto C
w:
	E = 32
	goto y
s:
	G = -1
	if q == G {
		goto I
	}
	H = G
J:
	i = H
	goto b
I:
	H = 2
	goto J
t:
	X = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[14])))
	i = 1 - X
	goto b
u:
	J = 3
	goto v
c:
	if uint32(b-42961) < 33 {
		goto K
	}
	L = b
L:
	k = r
	l = L
	goto f
k:
	r = b | 32
	goto c
l:
	r = b + 32
	goto c
m:
	j = b + 48
	goto n
K:
	L = b - 48
	goto L
o:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = k
	goto q
}
func Fn700(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, ap, aq, ar, as, at, g, au, av, aw, ax, ay, az, aA, b, A int32
	var h, V, B, C, j, aB, aC, aD, aE, aF, aG, aH, s, aI, t, aJ int32
	var W, X, D, d, u, aK, aL, Y, v, n, aM, e, aN, Z, aa, aO int32
	var aP, f, aQ, o, w, ab, E, aR, F, G, H, x, y, aS, aT, ac int32
	var aU, k, p, q, r, aV, z, I, ad, J, aW, K, ae, L, af, N int32
	var ag, aX, ah, ai, aj, ak, aY, al, am, an, ao, aZ, a0, O, a1, a2 int32
	var a3, P, Q, R, S, T, U, a4, a5, a6, a7, a8, a9, i, ba, bb int32
	var bc int32
	_ = aT
	l = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	b = l0
	A = l1
	h = l2
	V = l
	B = l
	C = l
	j = l
d:
	aB = m.G1
	if aB == 2 {
		goto e
	}
	s = l
f:
	aI = m.G1
	if aI != 0 {
		goto g
	}
	t = base.B2i32(h == 0)
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	D = t
	d = B
	u = C
j:
	aK = m.G1
	if aK|D == 0 {
		goto k
	}
	aL = m.G1
	if aL == 0 {
		goto l
	}
	v = D
	n = u
m:
	aM = m.G1
	if aM == 0 {
		goto n
	}
	e = j
o:
	aN = m.G1
	Z = 0
	if base.B2i32(aN == Z)|base.B2i32(s == Z) != 0 {
		goto p
	}
	f = n
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	ab = f
	E = e
s:
	aR = m.G1
	if aR == 0 {
		goto t
	}
	H = v
	x = ab
	y = E
u:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
w:
	k = H
	p = d
	q = x
	r = y
a:
	aV = m.G1
	if aV == 0 {
		goto x
	}
y:
	z = k
	I = p
	ad = q
	J = r
z:
	aW = m.G1
	if aW == 0 {
		goto A
	}
	ae = ad
B:
	L = z
	af = I
	N = ae
	ag = J
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
E:
	ah = L
	ai = af
	aj = N
	ak = ag
F:
	aY = m.G1
	if aY == 0 {
		goto G
	}
	al = ah
	am = ai
	an = aj
	ao = ak
H:
	aZ = m.G1
	if aZ == 0 {
		goto I
	}
	O = b
J:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(s == 2) != 0 {
		goto K
	}
L:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	m.StepsLeft = c
	return
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 28
	at = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b = au
	A = av
	h = aw
	V = ax
	B = aA
	C = ay
	j = az
	goto d
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = U
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = R
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 28
	m.StepsLeft = c
	return
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	s = aH
	goto f
g:
	t = V
	goto h
i:
	if t != 0 {
		ah = t
		ai = B
		aj = C
		ak = j
		goto F
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	X = W + h
	D = base.B2i32(4096 <= uint32(X))
	d = W
	u = X
	goto j
k:
	L = d
	af = d
	N = u
	ag = j
	goto C
l:
	if d != 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
		v = base.B2i32(Y == 0)
		n = Y
		goto m
	}
	z = 0
	I = d
	ad = u
	J = j
	goto z
n:
	if v != 0 {
		ab = n
		E = j
		goto s
	}
	e = b + 56
	goto o
p:
	aa = 1
	m.StepsLeft = c - 1
	aO = Fn9813(m, e, aa, d, n)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == aa {
		P = b
		Q = v
		R = d
		S = n
		T = e
		U = 0
		goto b
	}
	f = aO
	goto q
r:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(o) <= uint32(f) {
		k = 0
		p = o
		q = f
		r = e
		goto a
	}
	w = o - f
	if w == 0 {
		k = w
		p = o
		q = f
		r = e
		goto a
	}
	base.MemoryCopy(m, e, f+e, w)
	k = w
	p = o
	q = f
	r = e
	goto a
t:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G == F {
		k = F
		p = d
		q = G
		r = E
		goto a
	}
	H = F
	x = G
	y = b + 56
	goto u
v:
	m.StepsLeft = c - 1
	aT = Fn7564(m, x, y, d)
	a = m.M
	c = m.StepsLeft
	ac = 1
	aU = m.G1
	if aU == ac {
		P = b
		Q = H
		R = d
		S = x
		T = y
		U = ac
		goto b
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	goto y
A:
	K = h + z
	if 4096 <= uint32(K) {
		al = z
		am = I
		an = K
		ao = J
		goto H
	}
	ae = K
	goto B
D:
	if h != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto E
N:
	base.MemoryCopy(m, b+L+56, A, h)
	goto O
G:
	m.StepsLeft = c
	return
I:
	a0 = *(*int32)(unsafe.Add(a, _consts[15]))
	O = a0
	goto J
K:
	m.StepsLeft = c - 1
	Fn3992(m, O, 16829751, 0)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		P = O
		Q = al
		R = am
		S = an
		T = ao
		U = 2
		goto b
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, an, c, w int32
	var i, H, I, J, j, ao, ap, aq, ar, as, at, au, k, av, aw, K int32
	var L, l, x, g, ax, ay, az, n, o, aA, N, O, aB, aC, aD, aE int32
	var aF, p, aG, aH, aI, aJ, q, y, z, P, aK, aL, aM, aN, aO, aP int32
	var aQ, Q, aR, aS, A, aT, R, aU, aV, S, aW, aX, aY, aZ, a0, a1 int32
	var a2, r, a3, a4, a5, T, a6, s, a7, a8, a9, t, u, ba, bb, U int32
	var bc, B, bd, be, V, bf, W, X, Y, C, Z, bg, bh, v, bi, bj int32
	var bk, b, bl, aa, bm, bn, D, E, F, G, bo, bp, bq, br, bs, bt int32
	var f, bu, bv, bw int32
	var ab, bx, by int64
	h = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	c = l0
	w = l1
	i = l2
	H = h
	I = h
	J = h
	j = h
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	k = h
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	l = H
	x = I
	g = J
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	n = l
	o = x
j:
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(k == N) != 0 {
		goto k
	}
	s = o
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	t = n
	u = j
n:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
	B = t
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	W = B
	X = s
r:
	Y = W
	C = X
	Z = u
s:
	bg = m.G1
	if bg == 0 {
		goto t
	}
	v = Y
u:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
	b = v
w:
	bl = m.G1
	if bl == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	c = ah
	w = an
	i = ai
	H = aj
	I = ak
	J = al
	j = am
	goto d
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = G
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = F
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 28
	m.StepsLeft = d
	return 0
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	k = au
	goto f
g:
	aw = m.G0
	K = aw - 16
	m.G0 = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+224))
	l = base.B2i32(L&8 == 0)
	x = L
	g = K
	goto h
i:
	if l != 0 {
		Y = l
		C = x
		Z = j
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+156))
	az = *(*int32)(unsafe.Add(a, uint32(c)+272))
	n = az
	o = ay
	goto j
k:
	O = 0
	aB = m.G1
	if aB == 2 {
		goto y
	}
	q = 16791318
	y = 27
	z = o
	P = O
z:
	aK = m.G1
	if aK == 2 {
		goto A
	}
	Q = O
B:
	aR = m.G1
	if aR == 0 {
		goto C
	}
	A = P
D:
	aT = m.G1
	R = 0
	if base.B2i32(aT == R)|base.B2i32(Q == R) != 0 {
		goto E
	}
	S = q
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a6 = m.G1
	if a6 == 1 {
		D = n
		E = o
		F = j
		G = 0
		goto a
	}
	s = T
	goto l
y:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aG
	y = aH
	z = aI
	P = aJ
	goto z
H:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = A
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	T = 0
	goto b
A:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	Q = aQ
	goto B
C:
	aS = *(*int32)(unsafe.Add(a, _consts[16]))
	A = aS
	goto D
E:
	m.StepsLeft = d - 1
	aU = Fn7526(m, A, q, y, z)
	a = m.M
	d = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto H
	}
	S = aU
	goto F
G:
	T = S
	goto b
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	a9 = *(*int32)(unsafe.Add(a, _consts[17]))
	t = a9
	u = a8
	goto n
o:
	m.StepsLeft = d - 1
	bb = Fn8624(m, u, t, 2, g)
	a = m.M
	d = m.StepsLeft
	U = 1
	bc = m.G1
	if bc == U {
		D = t
		E = s
		F = u
		G = U
		goto a
	}
	B = bb
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = B
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	V = be | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(V)
	bf = *(*int32)(unsafe.Add(a, uint32(c)+224))
	W = V
	X = bf
	goto r
t:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+204))
	v = bh
	goto u
v:
	m.StepsLeft = d - 1
	bj = Fn5867(m, v, 29, 40)
	a = m.M
	d = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		D = v
		E = C
		F = Z
		G = 2
		goto a
	}
	b = bj
	goto w
x:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ab
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 7424
	bx = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = int32(uint32(C)>>6) & 3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = aa + 1
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm&32767 | bn<<15
	m.G0 = g + 16
	m.StepsLeft = d
	return b
}
func Fn904(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aT, aU, aV, aW, aX, g, aY, aZ, a0, a1, a2, a3, d, h, p int32
	var at, au, av, a4, a5, a6, a7, a8, a9, ba, i, bb, bc, aw, ax, e int32
	var q, c, bd, ay, be, az, bf, bg, j, bh, bi, bj, J, bk, X, bl int32
	var bm, bn, bo, bp, r, bq, br, bs, bt, bu, s, K, t, aA, Y, bv int32
	var bw, bx, by, bz, bA, bB, L, bC, bD, Z, u, bE, aB, bF, bG, N int32
	var bH, bI, bJ, v, O, bK, aC, bL, bM, aD, bN, aa, bO, ab, bP, bQ int32
	var aE, bR, bS, bT, bU, bV, ac, ad, ae, af, bW, bX, bY, bZ, b0, b1 int32
	var w, b2, b3, b4, aF, b5, ag, ah, b6, aG, aH, ai, b7, aI, k, aJ int32
	var aK, b8, aL, b9, x, l, ca, cb, n, cc, cd, ce, f, cf, cg, aM int32
	var P, ch, aj, ci, cj, ck, cl, cm, y, cn, co, cp, cq, cr, z, Q int32
	var A, aN, ak, cs, ct, cu, cv, cw, cx, cy, R, cz, cA, al, B, cB int32
	var aO, cC, cD, S, cE, cF, cG, C, T, cH, aP, cI, cJ, aQ, cK, am int32
	var cL, an, cM, cN, aR, cO, cP, cQ, cR, cS, ao, ap, aq, ar, cT, cU int32
	var cV, cW, cX, cY, D, cZ, c0, c1, c2, c3, U, as, c4, c5, V, W int32
	var c6, aS, c7, E, F, G, H, c8, c9, da, db, dc, dd, o, de, df int32
	var dg int32
	_, _ = bR, cO
	I = 0
	aT = m.G1
	if aT == 2 {
		goto h
	}
	d = l0
	h = l1
	p = l2
	at = I
	au = I
	av = I
i:
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	i = I
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	e = at
	q = au
	c = av
m:
	bd = m.G1
	if q != 0 {
		goto n
	}
	ay = 1
o:
	if ay == 0 {
		ag = e
		ah = q
		goto e
	}
	be = m.G1
	az = 0
	if base.B2i32(be == az)|base.B2i32(i == az) != 0 {
		goto p
	}
	j = q
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	J = e
s:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	ag = J
	ah = j
e:
	b6 = m.G1
	if b6 == 0 {
		goto v
	}
	aH = h
	ai = ag
w:
	b7 = m.G1
	if ai != 0 {
		goto x
	}
	aI = 1
y:
	if aI != 0 {
		goto z
	}
A:
	c7 = m.G1
	if c7 == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
h:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aY
	h = a3
	p = aZ
	at = a0
	au = a1
	av = a2
	goto i
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = H
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = c
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 24
	m.StepsLeft = b
	return
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	i = ba
	goto k
l:
	bc = m.G0
	aw = bc - 32
	m.G0 = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+24))
	e = ax
	q = base.B2i32(ax == 0)
	c = aw
	goto m
n:
	ay = bd
	goto o
p:
	m.StepsLeft = b - 1
	bf = Fn6356(m, d, e, p)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		E = h
		F = e
		G = q
		H = 0
		goto a
	}
	j = bf
	goto q
r:
	if j == 0 {
		ag = e
		ah = j
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	J = c + 16
	goto s
t:
	X = 0
	bl = m.G1
	if bl == 2 {
		goto D
	}
	s = d
	K = 16976571
	t = J
	aA = X
	Y = X
E:
	bv = m.G1
	if bv == 2 {
		goto F
	}
	L = X
G:
	bC = m.G1
	if bC == 0 {
		goto H
	}
	u = aA
I:
	bE = m.G1
	aB = 0
	if base.B2i32(bE == aB)|base.B2i32(L == aB) != 0 {
		goto J
	}
	N = K
K:
	bH = m.G1
	if bH == 0 {
		goto L
	}
	v = t
	O = Y
M:
	bK = m.G1
	if v != 0 {
		goto N
	}
	aC = 1
O:
	if aC != 0 {
		goto P
	}
	ab = v
Q:
	bP = m.G1
	if bP == 0 {
		goto R
	}
S:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(L == 2) != 0 {
		goto T
	}
U:
	bT = m.G1
	if bT == 0 {
		goto V
	}
f:
	aF = 1
	b5 = m.G1
	if b5 == aF {
		E = h
		F = J
		G = j
		H = aF
		goto a
	}
	goto u
D:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	br = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bq
	K = bu
	t = br
	aA = bs
	Y = bt
	goto E
b:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = af
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ae
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	goto f
F:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	L = bB
	goto G
H:
	bD = m.G0
	Z = bD - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = t
	u = Z
	goto I
J:
	m.StepsLeft = b - 1
	bF = Fn7447(m, K, t)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		ac = K
		ad = t
		ae = Y
		af = 0
		goto b
	}
	N = bF
	goto K
L:
	bI = *(*int32)(unsafe.Add(a, uint32(s)+256))
	bJ = *(*int32)(unsafe.Add(a, _consts[18]))
	v = bJ
	O = bI
	goto M
N:
	aC = bK
	goto O
P:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(L == 1) != 0 {
		goto W
	}
	aa = v
X:
	bO = m.G1
	if bO == 0 {
		goto Y
	}
Z:
	ab = aa
	goto Q
W:
	m.StepsLeft = b - 1
	bM = Fn7938(m, 16824006, 13)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bN = m.G1
	if bN == aD {
		ac = N
		ad = v
		ae = O
		af = aD
		goto b
	}
	aa = bM
	goto X
Y:
	*(*int32)(unsafe.Add(a, _consts[18])) = aa
	goto Z
R:
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	goto S
T:
	aE = 1
	m.StepsLeft = b - 1
	bR = Fn8624(m, O, ab, aE, u)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aE {
		ac = N
		ad = ab
		ae = O
		af = 2
		goto b
	}
	goto U
V:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(s)+240)))
	bV = bU | 4096
	*(*uint16)(unsafe.Add(a, uint32(s)+240)) = uint16(bV)
	m.G0 = u + 16
	goto f
v:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aH = aG
	ai = base.B2i32(aG == 0)
	goto w
x:
	aI = b7
	goto y
z:
	k = aH
	aJ = ai
	aK = ah
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = m.G1
	if b8 == 0 {
		goto ab
	}
	x = aJ
	l = aK
ac:
	ca = m.G1
	if ca == 0 {
		goto ad
	}
	n = x
ae:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 2) != 0 {
		goto af
	}
	f = l
ag:
	cf = m.G1
	if cf == 0 {
		goto ah
	}
	P = n
ai:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(i == 3) != 0 {
		goto aj
	}
ak:
	c3 = m.G1
	if c3 == 0 {
		V = P
		W = f
		goto c
	}
	U = P
	as = f
al:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(i == 4) != 0 {
		goto am
	}
an:
	V = U
	W = as
c:
	c6 = m.G1
	if c6 == 0 {
		goto ao
	}
ap:
	goto A
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(k)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	x = aL
	l = int32(uint32(b9)>>8)&127 - 63
	goto ac
ad:
	switch l {
	case 0:
	case 1:
		U = x
		as = l
		goto al
	default:
		V = x
		W = l
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)+24))
	n = cb
	goto ae
af:
	m.StepsLeft = b - 1
	cd = Fn6356(m, d, n, p)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		E = k
		F = n
		G = l
		H = 2
		goto a
	}
	f = cd
	goto ag
ah:
	if f == 0 {
		V = n
		W = f
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	P = aM
	goto ai
aj:
	aj = 0
	ci = m.G1
	if ci == 2 {
		goto aq
	}
	z = d
	Q = 16976571
	A = c
	aN = aj
	ak = aj
ar:
	cs = m.G1
	if cs == 2 {
		goto as
	}
	R = aj
at:
	cz = m.G1
	if cz == 0 {
		goto au
	}
	B = aN
av:
	cB = m.G1
	aO = 0
	if base.B2i32(cB == aO)|base.B2i32(R == aO) != 0 {
		goto aw
	}
	S = Q
ax:
	cE = m.G1
	if cE == 0 {
		goto ay
	}
	C = A
	T = ak
az:
	cH = m.G1
	if C != 0 {
		goto aA
	}
	aP = 1
aB:
	if aP != 0 {
		goto aC
	}
	an = C
aD:
	cM = m.G1
	if cM == 0 {
		goto aE
	}
aF:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(R == 2) != 0 {
		goto aG
	}
aH:
	cQ = m.G1
	if cQ == 0 {
		goto aI
	}
g:
	c2 = m.G1
	if c2 == 1 {
		E = k
		F = P
		G = f
		H = 3
		goto a
	}
	goto ak
aq:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	co = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = cn
	Q = cr
	A = co
	aN = cp
	ak = cq
	goto ar
d:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = ar
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(D))) = z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aq
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 20
	goto g
as:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	R = cy
	goto at
au:
	cA = m.G0
	al = cA - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = A
	B = al
	goto av
aw:
	m.StepsLeft = b - 1
	cC = Fn7447(m, Q, A)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		ao = Q
		ap = A
		aq = ak
		ar = 0
		goto d
	}
	S = cC
	goto ax
ay:
	cF = *(*int32)(unsafe.Add(a, uint32(z)+256))
	cG = *(*int32)(unsafe.Add(a, _consts[18]))
	C = cG
	T = cF
	goto az
aA:
	aP = cH
	goto aB
aC:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(R == 1) != 0 {
		goto aJ
	}
	am = C
aK:
	cL = m.G1
	if cL == 0 {
		goto aL
	}
aM:
	an = am
	goto aD
aJ:
	m.StepsLeft = b - 1
	cJ = Fn7938(m, 16824006, 13)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cK = m.G1
	if cK == aQ {
		ao = S
		ap = C
		aq = T
		ar = aQ
		goto d
	}
	am = cJ
	goto aK
aL:
	*(*int32)(unsafe.Add(a, _consts[18])) = am
	goto aM
aE:
	*(*int32)(unsafe.Add(a, uint32(B))) = S
	goto aF
aG:
	aR = 1
	m.StepsLeft = b - 1
	cO = Fn8624(m, T, an, aR, B)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == aR {
		ao = S
		ap = an
		aq = T
		ar = 2
		goto d
	}
	goto aH
aI:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(z)+240)))
	cS = cR | 4096
	*(*uint16)(unsafe.Add(a, uint32(z)+240)) = uint16(cS)
	m.G0 = B + 16
	goto g
am:
	m.StepsLeft = b - 1
	Fn904(m, d, U, p)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		E = k
		F = U
		G = as
		H = 4
		goto a
	}
	goto an
ao:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if aS != 0 {
		k = aS
		aJ = V
		aK = W
		goto aa
	}
	goto ap
B:
	m.G0 = c + 32
	goto C
}
func Fn908(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, am, an, ao, ap, aq, g, ar, as, at, au, av, aw, d, I, J int32
	var K, L, N, ax, ay, az, aA, aB, aC, aD, x, aE, aF, n, aG, aH int32
	var O, aI, aJ, y, h, o, p, aK, P, z, Q, aL, A, R, S, T int32
	var i, U, q, e, aM, aN, r, aO, l, aP, V, aQ, aR, s, aS, W int32
	var B, aT, t, X, C, D, Y, Z, aU, j, aa, ab, E, F, aV, ac int32
	var u, ad, aW, ae, G, v, aX, aY, af, aZ, H, a0, w, a1, ag, c int32
	var a2, ah, a3, ai, aj, ak, al, a4, a5, a6, a7, a8, a9, k, ba, bb int32
	var bc int32
	f = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	d = l0
	I = f
	J = f
	K = f
	L = f
	N = f
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	x = f
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	n = I
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	y = n
	h = J
	o = K
	p = N
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	T = y
	i = L
m:
	U = T
	q = h
	e = o
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = m.G1
	if aM == 0 {
		goto o
	}
	r = U
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	l = r
r:
	aP = m.G1
	V = 0
	if base.B2i32(aP == V)|base.B2i32(x == V) != 0 {
		goto s
	}
	s = q
t:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	W = l
	B = s
v:
	aT = m.G1
	if aT == 0 {
		goto w
	}
	D = W
	Y = B
	Z = e
x:
	aU = m.G1
	if aU == 0 {
		c = D
		goto a
	}
	j = D
	aa = Y
	ab = Z
y:
	E = aa
	F = ab
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = m.G1
	if aV == 0 {
		goto A
	}
	G = E
	v = F
B:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(x == 1) != 0 {
		goto C
	}
	H = G
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	w = j
b:
	a1 = m.G1
	if a1 != 0 {
		goto F
	}
	ag = 2
G:
	c = ag
a:
	a2 = m.G1
	if a2 == 0 {
		goto H
	}
I:
	ah = c
J:
	a3 = m.G1
	if a3 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = ar
	I = as
	J = aw
	K = at
	L = au
	N = av
	goto e
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = al
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = p
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 24
	m.StepsLeft = b
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	x = aD
	goto g
h:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	n = aF
	goto i
j:
	if n != 0 {
		ah = n
		goto J
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = *(*int32)(unsafe.Add(a, _consts[19]))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = base.B2i32(O != aI)
	h = aJ
	o = aH
	p = O
	goto k
l:
	if y == 0 {
		goto L
	}
	S = 1
	if h <= 0 {
		c = S
		goto a
	}
	T = S
	i = h + o
	goto m
L:
	if h <= 0 {
		c = 1
		goto a
	}
	P = h
	z = o
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	aL = base.B2i32(Q < 0)
	if Q < 0 {
		w = aL
		goto b
	}
	A = 1
	R = P - A
	if R != 0 {
		P = R
		z = z + A
		goto M
	}
	c = A
	goto a
o:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	r = base.B2i32(0 <= aN)
	goto p
q:
	if r != 0 {
		W = r
		B = q
		goto v
	}
	l = 3
	goto r
s:
	m.StepsLeft = b - 1
	aQ = Fn3608(m, e, i, p)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		ai = l
		aj = q
		ak = e
		al = 0
		goto c
	}
	s = aQ
	goto t
u:
	if s <= 0 {
		c = l
		goto a
	}
	j = l
	aa = s
	ab = e
	goto y
w:
	t = 1
	X = e + t
	C = B - t
	if C != 0 {
		U = t
		q = C
		e = X
		goto n
	}
	D = t
	Y = C
	Z = X
	goto x
A:
	ac = E + F
	if uint32(i) <= uint32(ac) {
		w = j
		goto b
	}
	u = ac
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	aW = base.B2i32(ad < 0)
	if ad < 0 {
		goto O
	}
	ae = u + 1
	if i != ae {
		u = ae
		goto N
	}
	w = j
	goto b
O:
	G = aW
	v = u
	goto B
C:
	m.StepsLeft = b - 1
	aY = Fn3608(m, v, i, p)
	a = m.M
	b = m.StepsLeft
	af = 1
	aZ = m.G1
	if aZ == af {
		ai = j
		aj = G
		ak = v
		al = af
		goto c
	}
	H = aY
	goto D
E:
	if H <= 0 {
		c = j
		goto a
	}
	E = H
	F = v
	goto z
F:
	ag = w
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	goto I
K:
	m.StepsLeft = b
	return ah
}
func Fn915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, R, S, T, U, V, e, W, X, Y, Z, aa, ab, ac, ad, g int32
	var b, r, z, A, D, s, E, ae, af, ag, ah, ai, aj, ak, j, al int32
	var am, F, k, l, an, G, ao, H, I, ap, aq, d, ar, t, as, B int32
	var at, au, h, av, J, n, aw, K, ax, ay, az, i, aA, aB, aC, L int32
	var N, o, p, aD, O, C, P, Q, aE, aF, aG, aH, u, v, w, x int32
	var y, aI, aJ, aK, aL, aM, aN, f, aO, aP, aQ int32
	q = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	g = l0
	b = l1
	r = l2
	z = l3
	A = l4
	D = q
	s = q
	E = q
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	j = q
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	k = D
	l = E
i:
	an = m.G1
	if k != 0 {
		goto j
	}
	G = 1
k:
	if G != 0 {
		goto l
	}
	O = g
	C = b
	P = k
	Q = s
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
o:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(j == 3) != 0 {
		goto p
	}
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 32
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = W
	b = ad
	r = X
	z = Y
	A = Z
	D = aa
	s = ab
	E = ac
	goto e
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = y
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 32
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
	j = ak
	goto g
h:
	am = m.G0
	F = am - 16
	m.G0 = F
	k = base.B2i32(b < 0)
	l = F
	goto i
j:
	G = an
	goto k
l:
	ao = m.G1
	H = 0
	if base.B2i32(ao == H)|base.B2i32(j == H) != 0 {
		goto s
	}
	d = k
t:
	ar = m.G1
	if ar != 0 {
		goto u
	}
	t = b + 1
v:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	h = t
x:
	av = m.G1
	if av == 0 {
		goto y
	}
	n = g
z:
	aw = m.G1
	if n != 0 {
		goto A
	}
	K = 1
B:
	if K == 0 {
		o = n
		p = b
		goto b
	}
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	i = n
D:
	aA = m.G1
	if aA == 0 {
		goto E
	}
	N = b
F:
	o = i
	p = N
b:
	aD = m.G1
	if aD == 0 {
		goto G
	}
	O = o
	C = p
	P = d
	Q = h
	goto m
s:
	I = 1
	m.StepsLeft = c - 1
	ap = Fn4474(m, I, 16)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == I {
		u = g
		v = b
		w = k
		x = s
		y = 0
		goto a
	}
	d = ap
	goto t
u:
	t = s
	goto v
w:
	B = 1
	m.StepsLeft = c - 1
	at = Fn4474(m, t, B)
	a = m.M
	c = m.StepsLeft
	au = m.G1
	if au == B {
		u = g
		v = b
		w = d
		x = t
		y = B
		goto a
	}
	h = at
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	if g == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	base.MemoryCopy(m, h, g, b)
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	J = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(J)
	n = z & 4
	goto z
A:
	K = aw
	goto B
C:
	m.StepsLeft = c - 1
	ay = Fn908(m, d)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		u = n
		v = b
		w = d
		x = h
		y = 2
		goto a
	}
	i = ay
	goto D
E:
	if i == 1 {
		o = i
		p = b
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[20]))
	if A != aB {
		o = i
		p = b
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[21]))
	if r == aC {
		o = i
		p = b
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	N = L
	goto F
G:
	m.G0 = l + 16
	m.StepsLeft = c
	return d
n:
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	goto o
p:
	m.StepsLeft = c - 1
	Fn4012(m, 16894528, l)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		u = O
		v = C
		w = P
		x = Q
		y = 3
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1094(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aN, aO, aP, aQ, aR, w, aS, aT, aU, aV, x, d, N, O, aW int32
	var aX, aY, aZ, a0, a1, a2, h, a3, ad, y, a4, a5, a6, a7, a8, z int32
	var a9, ba, bb, bc, e, j, r, ae, bd, be, bf, bg, bh, bi, bj, P int32
	var bk, k, bl, bm, af, ag, ah, A, B, bn, Q, ai, bo, aj, bp, bq int32
	var br, ak, bs, al, C, D, bt, bu, R, bv, am, bw, bx, an, ao, ap int32
	var aq, by, bz, bA, bB, bC, bD, E, bE, bF, bG, ar, bH, c, bI, as int32
	var s, f, bJ, at, bK, bL, bM, au, bN, av, bO, bP, aw, t, u, bQ int32
	var bR, S, g, ax, bS, ay, az, T, F, bT, U, bU, bV, bW, bX, bY int32
	var V, bZ, b0, b1, v, aA, aB, b2, b3, b4, b5, b6, b7, b8, aC, b9 int32
	var aD, ca, G, H, cb, aE, W, cc, cd, i, ce, X, aF, cf, aG, aH int32
	var cg, ch, ci, cj, ck, cl, Y, cm, cn, co, aI, cp, Z, cq, aJ, aa int32
	var cr, cs, I, ct, cu, cv, aK, ab, cw, cx, J, cy, cz, cA, aL, aM int32
	var cB, cC, ac, cD, cE, cF, l, n, o, p, q, cG, cH, cI, cJ, cK int32
	var cL, K, cM, cN, cO int32
	L = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	x = l0
	d = l1
	N = L
	O = L
g:
	aW = m.G1
	if aW == 2 {
		goto h
	}
	h = L
i:
	a3 = m.G1
	ad = 0
	if base.B2i32(a3 == ad)|base.B2i32(h == ad) != 0 {
		goto j
	}
	c = N
k:
	bI = m.G1
	if bI == 0 {
		goto l
	}
	s = x
	f = O
m:
	bJ = m.G1
	if bJ != 0 {
		goto n
	}
	if f != 0 {
		aJ = s
		aa = d
		goto o
	}
	at = base.B2i32(d&1 == 0)
p:
	bK = m.G1
	if at|bK == 0 {
		goto q
	}
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	av = d
s:
	bO = m.G1
	if bO == 0 {
		goto t
	}
	aw = s
u:
	t = aw
	u = av
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	T = t
	F = u
x:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	Z = T
z:
	cq = m.G1
	if cq == 0 {
		goto A
	}
	aJ = Z
	aa = F
o:
	cr = m.G1
	if cr == 0 {
		goto B
	}
	I = aJ
C:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	cv = m.G1
	if cv == 0 {
		goto F
	}
	aK = I
	ab = aa
G:
	cw = m.G1
	if cw == 0 {
		goto H
	}
	J = aK
I:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	cA = m.G1
	if cA == 0 {
		goto L
	}
	aL = J
	aM = ab
M:
	cB = m.G1
	if cB == 0 {
		goto N
	}
	ac = aL
O:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 5) != 0 {
		goto P
	}
Q:
	cF = m.G1
	if cF == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = aS
	d = aV
	N = aT
	O = aU
	goto g
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = q
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = p
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	m.StepsLeft = b
	return 0
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	h = a2
	goto i
j:
	y = 0
	a4 = m.G1
	if a4 == 2 {
		goto S
	}
	e = x
	j = 17316284
	r = y
	ae = y
T:
	bd = m.G1
	if bd == 2 {
		goto U
	}
	P = y
V:
	bk = m.G1
	if bk != 0 {
		goto W
	}
	k = base.B2i32(e == 0)
X:
	bl = m.G1
	if bl == 0 {
		goto Y
	}
	ah = y
	A = r
	B = k
Z:
	bn = m.G1
	if bn == 0 {
		goto aa
	}
ab:
	bo = m.G1
	aj = 0
	if base.B2i32(bo == aj)|base.B2i32(P == aj) != 0 {
		goto ac
	}
ad:
	bq = m.G1
	if bq == 0 {
		goto ae
	}
af:
	br = m.G1
	if br == 0 {
		goto ag
	}
	C = A
	D = B
b:
	bt = m.G1
	if bt == 0 {
		goto ah
	}
	R = j
ai:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(P == 1) != 0 {
		goto aj
	}
ak:
	bx = m.G1
	if bx == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bH = m.G1
	if bH == 1 {
		l = x
		n = d
		o = N
		p = O
		q = 0
		goto a
	}
	c = ar
	goto k
S:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 16
	a8 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	e = a9
	j = ba
	r = bc
	ae = bb
	goto T
d:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aq
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ao
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	ar = 0
	goto c
U:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	P = bj
	goto V
W:
	k = ae
	goto X
Y:
	if k != 0 {
		C = r
		D = k
		goto b
	}
	if e&3 != 0 {
		C = r
		D = k
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if bm&31 != 12 {
		C = r
		D = k
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ag = af & -2
	ah = ag
	A = af
	B = ag
	goto Z
aa:
	Q = ah
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == Q {
		goto af
	}
	ai = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if ai != 0 {
		Q = ai
		goto am
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4018(m, B, j)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		an = j
		ao = A
		ap = B
		aq = 0
		goto d
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ak = e + 20
	if A&1 != 0 {
		goto an
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bs
ao:
	ar = al
	goto c
an:
	al = ak
	goto ao
ah:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	R = bu
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4019(m, e, R)
	a = m.M
	b = m.StepsLeft
	am = 1
	bw = m.G1
	if bw == am {
		an = R
		ao = C
		ap = D
		aq = am
		goto d
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = as
	f = base.B2i32(as == 2)
	goto m
n:
	at = f
	goto p
q:
	t = s
	u = d >> 1
	goto v
r:
	m.StepsLeft = b - 1
	bM = Fn5900(m, d)
	a = m.M
	b = m.StepsLeft
	au = 1
	bN = m.G1
	if bN == au {
		l = s
		n = d
		o = c
		p = f
		q = au
		goto a
	}
	av = bM
	goto s
t:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = bP
	goto u
w:
	if u < 0 {
		goto ap
	}
	g = u
aq:
	ax = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bS = base.B2i32(ax < g)
	if ax < g {
		aL = bS
		aM = g
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	ay = base.B2i32(1073741823 < uint32(g))
	if ay == 0 {
		goto ar
	}
	T = ay
	F = g
	goto x
ap:
	bR = *(*int32)(unsafe.Add(a, uint32(t)+12))
	S = bR + u
	if S < 0 {
		aK = t
		ab = S
		goto G
	}
	g = S
	goto aq
ar:
	az = 1
	m.StepsLeft = b
	return g<<(uint(az)%32) | az
y:
	U = 0
	bU = m.G1
	if bU == 2 {
		goto as
	}
	v = F
	aA = U
	aB = U
at:
	b2 = m.G1
	if b2 == 2 {
		goto au
	}
	aC = U
av:
	b9 = m.G1
	if b9 == 0 {
		goto aw
	}
	G = aA
	H = aB
ax:
	cb = m.G1
	aE = 0
	if base.B2i32(cb == aE)|base.B2i32(aC == aE) != 0 {
		goto ay
	}
	i = G
az:
	ce = m.G1
	if ce == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cp = m.G1
	if cp == 1 {
		l = T
		n = F
		o = c
		p = f
		q = 2
		goto a
	}
	Z = aI
	goto z
as:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 12
	bY = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(V)))
	b0 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	v = bZ
	aA = b0
	aB = b1
	goto at
aB:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = v
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = H
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 12
	aI = 0
	goto e
au:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aC = b8
	goto av
aw:
	aD = v >> 31
	ca = *(*int32)(unsafe.Add(a, _consts[22]))
	G = ca
	H = aD ^ v - aD
	goto ax
ay:
	W = 1
	m.StepsLeft = b - 1
	cc = Fn3251(m, G, W, W)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == W {
		goto aB
	}
	i = cc
	goto az
aA:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if X&16384 != 0 {
		goto aC
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = H
	aG = X
	aH = 1
aD:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aH
	if v < 0 {
		goto aE
	}
aF:
	aI = i
	goto e
aC:
	aF = X&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	aG = aF
	aH = H
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(i))) = aG & -8193
	goto aF
A:
	m.StepsLeft = b
	return Z
B:
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	I = cs
	goto C
D:
	m.StepsLeft = b - 1
	Fn3992(m, I, 16797766, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		l = I
		n = aa
		o = c
		p = f
		q = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cx = *(*int32)(unsafe.Add(a, _consts[23]))
	J = cx
	goto I
J:
	m.StepsLeft = b - 1
	Fn3992(m, J, 16883847, 0)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		l = J
		n = ab
		o = c
		p = f
		q = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cC = *(*int32)(unsafe.Add(a, _consts[23]))
	ac = cC
	goto O
P:
	m.StepsLeft = b - 1
	Fn3992(m, ac, 16883847, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		l = ac
		n = aM
		o = c
		p = f
		q = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ae, af, ag, ah, ai, k, aj, ak, al, am, an, e, z, c, R int32
	var I, ao, ap, aq, ar, as, at, au, f, av, d, aw, ax, g, h, ay int32
	var S, T, az, U, V, J, l, A, i, aA, B, K, L, aB, W, aC int32
	var aD, X, aE, Y, aF, N, Z, j, C, n, aG, aH, aa, aI, D, aJ int32
	var aK, o, E, F, G, aL, ab, aM, aN, p, q, r, s, aO, aP, aQ int32
	var O, P, ac, ad, aR, aS, Q, aT, aU, aV, t, u, v, w, x, aW int32
	var aX, aY, aZ, a0, a1, y, a2, a3, a4 int32
	H = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	e = l0
	z = l1
	c = l2
	R = H
	I = H
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	f = H
g:
	av = m.G1
	if av != 0 {
		goto h
	}
	d = base.B2i32(e < 0)
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	J = e
	l = z
	A = d
	i = I
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	L = J
m:
	aB = m.G1
	W = 0
	if base.B2i32(aB == W)|base.B2i32(f == W) != 0 {
		goto n
	}
o:
	aD = m.G1
	if aD == 0 {
		goto p
	}
	X = L
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	j = X
	C = l
	n = A
s:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	D = C
u:
	aJ = m.G1
	if aJ == 0 {
		goto v
	}
	o = j
	E = D
	F = n
	G = i
c:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
x:
	aN = m.G1
	if aN == 0 {
		goto y
	}
	p = o
	q = E
	r = F
	s = G
b:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	aQ = m.G1
	if aQ == 0 {
		goto B
	}
	O = p
	P = q
	ac = r
	ad = s
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
	Q = O
E:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	aV = m.G1
	if aV == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = *(*int32)(unsafe.Add(a, uint32(k)+16))
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = aj
	z = an
	c = ak
	R = al
	I = am
	goto e
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = x
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = w
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 20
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
	f = au
	goto g
h:
	d = R
	goto i
j:
	if d != 0 {
		o = e
		E = z
		F = d
		G = I
		goto c
	}
	if e == 0 {
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	g = base.B2i32(e == 1)
	h = ax
J:
	if g == 0 {
		o = e
		E = h
		F = d
		G = g
		goto c
	}
	ay = base.B2i32(c == 0)
	if c == 0 {
		p = ay
		q = h
		r = d
		s = g
		goto b
	}
	S = c & 3
	if S != 0 {
		p = S
		q = h
		r = d
		s = g
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	az = base.B2i32(T&31 != 12)
	if T&31 != 12 {
		p = az
		q = h
		r = d
		s = g
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = U & -2
	J = V
	l = h
	A = V
	i = U
	goto k
I:
	g = 1
	h = 2
	goto J
l:
	B = J
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17923448 {
		X = B
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if K != 0 {
		B = K
		goto K
	}
	L = K
	goto m
n:
	m.StepsLeft = b - 1
	Fn4018(m, A, 17923448)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		t = L
		u = l
		v = A
		w = i
		x = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Y = c + 20
	if i&1 == 0 {
		goto L
	}
	N = Y
M:
	if l == 2 {
		goto N
	}
	Z = l >> 1
O:
	j = N
	C = Z
	n = N + 20
	goto s
L:
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	N = aF
	goto M
N:
	Z = 15
	goto O
t:
	m.StepsLeft = b - 1
	aH = Fn1242(m, n, C)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aI = m.G1
	if aI == aa {
		t = j
		u = C
		v = n
		w = i
		x = aa
		goto a
	}
	D = aH
	goto u
v:
	if D != 0 {
		O = j
		P = D
		ac = n
		ad = i
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aK | 1
	m.StepsLeft = b
	return c
w:
	ab = 1
	m.StepsLeft = b - 1
	Fn8600(m, o, 0, ab)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == ab {
		t = o
		u = E
		v = F
		w = G
		x = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	Fn4019(m, c, 16848225)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		t = p
		u = q
		v = r
		w = s
		x = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aS = *(*int32)(unsafe.Add(a, uint32(O)+44))
	Q = aS
	goto E
F:
	m.StepsLeft = b - 1
	Fn1349(m, P, Q)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		t = Q
		u = P
		v = ac
		w = ad
		x = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1330(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, as, at, au, av, aw, y, ax, ay, az, aA, c, h, W, i, aB int32
	var aC, aD, aE, aF, aG, aH, e, aI, f, aJ, aK, X, Y, J, j, z int32
	var aL, A, K, L, aM, Z, aN, aO, N, aP, aa, aQ, B, C, ab, d int32
	var O, k, l, aR, aS, P, D, aT, aU, Q, n, ac, ad, aV, ae, aW int32
	var aX, R, S, E, T, aY, af, aZ, a0, a1, a2, a3, ag, a4, a5, F int32
	var ah, a6, a7, a8, a9, ba, bb, bc, ai, bd, be, U, bf, aj, bg, bh int32
	var ak, bi, bj, bk, bl, bm, bn, bo, al, bp, bq, br, am, bs, an, G int32
	var o, H, bt, g, p, q, r, bu, bv, bw, ao, ap, aq, ar, bx, by int32
	var V, bz, bA, bB, s, t, u, v, w, bC, bD, bE, bF, bG, bH, I int32
	var bI, bJ, bK int32
	x = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	c = l0
	h = x
	W = x
	i = x
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	e = x
h:
	aI = m.G1
	if aI != 0 {
		goto i
	}
	f = base.B2i32(c == 0)
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	J = h
	j = f
	z = i
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	L = J
n:
	aM = m.G1
	Z = 0
	if base.B2i32(aM == Z)|base.B2i32(e == Z) != 0 {
		goto o
	}
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	N = L
r:
	aP = m.G1
	if aP == 0 {
		goto s
	}
	d = c
	O = N
	k = j
	l = z
t:
	aR = m.G1
	aS = m.G1
	if aS != 0 {
		goto u
	}
	if k != 0 {
		G = d
		o = O
		H = k
		goto b
	}
	P = 2
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D != P {
		goto v
	}
w:
	Q = P
	n = D
	ac = l & 512
x:
	if ac != 0 {
		goto y
	}
	ad = 1
z:
	if ad != 0 {
		goto A
	}
B:
	aX = m.G1
	if aX == 0 {
		goto C
	}
	E = d
	T = Q
D:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	an = T
F:
	G = E
	o = an
	H = n
b:
	bt = m.G1
	if bt == 0 {
		goto G
	}
	g = G
	p = o
	q = H
	r = l
c:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
I:
	bw = m.G1
	if bw == 0 {
		goto J
	}
	ao = g
	ap = p
	aq = q
	ar = r
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	V = ao
M:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
O:
	bB = m.G1
	if bB == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	ay = *(*int32)(unsafe.Add(a, uint32(y)+4))
	az = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = ax
	h = aA
	W = ay
	i = az
	goto f
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = w
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = v
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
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
	e = aH
	goto h
i:
	f = W
	goto j
k:
	if f != 0 {
		g = c
		p = h
		q = f
		r = i
		goto c
	}
	if c&3 != 0 {
		g = c
		p = h
		q = f
		r = i
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&31 != 12 {
		g = c
		p = h
		q = f
		r = i
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = X & -2
	J = Y
	j = Y
	z = X
	goto l
m:
	A = J
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17923536 {
		N = A
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if K != 0 {
		A = K
		goto Q
	}
	L = K
	goto n
o:
	m.StepsLeft = b - 1
	Fn4018(m, j, 17923536)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		s = c
		t = L
		u = j
		v = z
		w = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aa = c + 20
	if z&1 == 0 {
		goto R
	}
	B = aa
S:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C&64 != 0 {
		ao = B
		ap = N
		aq = j
		ar = C
		goto K
	}
	ab = 5
	d = B
	O = 2
	k = base.B2i32(C&ab != ab)
	l = C
	goto t
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	B = aQ
	goto S
u:
	Q = O
	n = k
	ac = k
	goto x
v:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aT != aU {
		G = d
		o = P
		H = D
		goto b
	}
	goto w
y:
	ad = aR
	goto z
A:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 1) != 0 {
		goto T
	}
U:
	goto B
T:
	m.StepsLeft = b - 1
	Fn1377(m, d, 2)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aW = m.G1
	if aW == ae {
		s = d
		t = Q
		u = n
		v = l
		w = ae
		goto a
	}
	goto U
C:
	R = 2
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S == R {
		G = S
		o = R
		H = n
		goto b
	}
	E = S
	T = R
	goto D
E:
	af = 0
	aZ = m.G1
	if aZ == 2 {
		goto V
	}
	F = E
	ah = af
W:
	a6 = m.G1
	if a6 == 2 {
		goto X
	}
	ai = af
Y:
	bd = m.G1
	if bd == 0 {
		goto Z
	}
	U = ah
aa:
	bf = m.G1
	aj = 0
	if base.B2i32(bf == aj)|base.B2i32(ai == aj) != 0 {
		goto ab
	}
	ak = F
ac:
	bi = m.G1
	if bi == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bs = m.G1
	if bs == 1 {
		s = E
		t = T
		u = n
		v = l
		w = 2
		goto a
	}
	an = am
	goto F
V:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	F = a4
	ah = a5
	goto W
ae:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(al))) = F
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = U
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	am = 0
	goto d
X:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ai = bc
	goto Y
Z:
	be = *(*int32)(unsafe.Add(a, _consts[16]))
	U = be
	goto aa
ab:
	m.StepsLeft = b - 1
	bg = Fn7556(m, U, F)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto ae
	}
	ak = bg
	goto ac
ad:
	am = ak
	goto d
G:
	m.StepsLeft = b
	return o
H:
	m.StepsLeft = b - 1
	Fn4019(m, g, 16879150)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		s = g
		t = p
		u = q
		v = r
		w = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	by = *(*int32)(unsafe.Add(a, _consts[24]))
	V = by
	goto M
N:
	m.StepsLeft = b - 1
	Fn3992(m, V, 16802571, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		s = V
		t = ap
		u = aq
		v = ar
		w = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1352(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, az, aA, aB, aC, aD, n, aE, aF, aG, aH, c, U, V, o, aI int32
	var aJ, aK, aL, aM, aN, aO, h, aP, aQ, F, aR, aS, W, G, X, aT int32
	var aU, Y, p, i, aV, Z, aW, aa, q, aX, aY, aZ, a0, a1, H, a2 int32
	var a3, a4, r, I, ab, a5, a6, a7, a8, a9, ba, bb, ac, bc, bd, J int32
	var be, ad, ae, bf, bg, af, bh, bi, bj, bk, bl, bm, bn, K, bo, bp int32
	var bq, ag, br, L, bs, e, bt, ah, j, s, bu, ai, bv, bw, t, bx int32
	var N, by, u, v, O, bz, aj, bA, bB, w, ak, bC, bD, al, bE, am int32
	var an, ao, k, P, x, bF, bG, bH, y, bI, ap, bJ, bK, bL, bM, bN int32
	var aq, bO, bP, f, g, bQ, bR, bS, bT, bU, bV, bW, ar, bX, as, bY int32
	var bZ, at, b0, b1, b2, b3, b4, b5, b6, b7, au, b8, b9, ca, cb, d int32
	var Q, R, cc, S, cd, av, T, aw, ce, cf, ax, cg, ch, ci, cj, ay int32
	var z, ck, A, B, C, D, cl, cm, cn, co, cp, cq, E, cr, cs, ct int32
	_ = ch
	l = 0
	az = m.G1
	if az == 2 {
		goto g
	}
	c = l0
	U = l
	V = l
	o = l
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	h = l
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	F = U
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	p = F
	i = V
n:
	aV = m.G1
	if i != 0 {
		goto o
	}
	Z = 1
p:
	if Z != 0 {
		goto q
	}
	e = p
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	j = i
	s = o
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	u = e
	v = j
	O = s
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	an = u
	ao = v
z:
	k = an
	P = ao
	x = O
A:
	bF = m.G1
	if bF == 0 {
		goto B
	}
	y = P
C:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
E:
	d = k
	Q = y
	R = x
d:
	cc = m.G1
	if cc == 0 {
		goto F
	}
	ax = Q
G:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	cj = m.G1
	if cj != 0 {
		goto J
	}
	ay = 2
K:
	z = ay
c:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aE
	U = aH
	V = aF
	o = aG
	goto h
b:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = D
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	m.StepsLeft = b
	return 0
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	h = aO
	goto j
k:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	F = aQ & 20
	goto l
m:
	if F == 0 {
		goto M
	}
N:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = Y
	i = base.B2i32(Y != 2)
	goto n
M:
	aS = m.G0
	W = 16
	G = aS - W
	m.G0 = G
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = X
	aT = *(*int32)(unsafe.Add(a, uint32(X+8)))
	m.StepsLeft = b - 1
	aU = Fn8587(m, aT)
	a = m.M
	b = m.StepsLeft
	m.G0 = G + W
	if aU != 0 {
		z = 2
		goto c
	}
	goto N
o:
	Z = aV
	goto p
q:
	aW = m.G1
	aa = 0
	if base.B2i32(aW == aa)|base.B2i32(h == aa) != 0 {
		goto O
	}
	L = p
P:
	bs = m.G1
	if bs == 0 {
		d = L
		Q = i
		R = o
		goto d
	}
	e = L
	goto r
O:
	q = 0
	aX = m.G1
	if aX == 2 {
		goto Q
	}
	r = q
	I = q
	ab = q
R:
	a5 = m.G1
	if a5 == 2 {
		goto S
	}
	ac = q
T:
	bc = m.G1
	if bc == 0 {
		goto U
	}
	J = ab
V:
	be = m.G1
	ad = 0
	if base.B2i32(be == ad)|base.B2i32(ac == ad) != 0 {
		goto W
	}
	af = r
X:
	bh = m.G1
	if bh == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	br = m.G1
	if br == 1 {
		A = p
		B = i
		C = o
		D = 0
		goto b
	}
	L = ag
	goto P
Q:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	r = a2
	I = a3
	ab = a4
	goto R
Z:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ae
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(K))) = r
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	ag = 0
	goto e
S:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ac = bb
	goto T
U:
	bd = *(*int32)(unsafe.Add(a, _consts[16]))
	J = bd
	goto V
W:
	ae = 0
	m.StepsLeft = b - 1
	bf = Fn7551(m, J, r, I, ae)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto Z
	}
	af = bf
	goto X
Y:
	ag = af
	goto e
s:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = ah
	s = base.B2i32(ah == 0)
	goto t
u:
	if s != 0 {
		k = e
		P = j
		x = s
		goto A
	}
	ai = e + 16
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bv&32 != 0 {
		goto aa
	}
	t = ai
ab:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = bx - j
	if N != 0 {
		goto ac
	}
ad:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = N
	v = by
	O = t
	goto v
aa:
	bw = *(*int32)(unsafe.Add(a, uint32(ai)))
	t = bw
	goto ab
ac:
	base.MemoryCopy(m, t, j+t, N)
	goto ad
w:
	m.StepsLeft = b - 1
	Fn7560(m, v, u)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bA = m.G1
	if bA == aj {
		A = u
		B = v
		C = O
		D = aj
		goto b
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = w + 16
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if bC&32 != 0 {
		goto ae
	}
	al = ak
af:
	bE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	am = al + bE
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am
	an = w
	ao = am
	goto z
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bD
	goto af
B:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bG&32 != 0 {
		d = k
		Q = P
		R = x
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, _consts[16]))
	y = bH
	goto C
D:
	ap = 0
	bJ = m.G1
	if bJ == 2 {
		goto ag
	}
	f = k
	g = y
ah:
	bQ = m.G1
	if bQ == 2 {
		goto ai
	}
	ar = ap
aj:
	bX = m.G1
	if bX != 0 {
		goto ak
	}
	as = base.B2i32(f == 0)
al:
	bY = m.G1
	if bY == 0 {
		goto am
	}
an:
	bZ = m.G1
	at = 0
	if base.B2i32(bZ == at)|base.B2i32(ar == at) != 0 {
		goto ao
	}
a:
	b1 = m.G1
	if b1 == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cb = m.G1
	if cb == 1 {
		A = k
		B = y
		C = x
		D = 2
		goto b
	}
	goto E
ag:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 8
	bN = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	bP = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	f = bO
	g = bP
	goto ah
ap:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(au))) = f
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = g
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	goto f
ai:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ar = bW
	goto aj
ak:
	as = ap
	goto al
am:
	if as != 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = g
	if g == 0 {
		goto a
	}
	if g&3 != 0 {
		goto a
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4466(m, f, g)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ap
	}
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = S & -33
	if S&16 != 0 {
		z = d
		goto c
	}
	cd = m.G0
	av = 16
	T = cd - av
	m.G0 = T
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aw
	ce = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	cf = Fn8587(m, ce)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + av
	if base.B2i32(cf != 0) == 0 {
		z = d
		goto c
	}
	ax = S
	goto G
H:
	m.StepsLeft = b - 1
	ch = Fn8776(m, d)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		A = d
		B = ax
		C = R
		D = 3
		goto b
	}
	goto I
J:
	ay = d
	goto K
L:
	m.StepsLeft = b
	return z
}
func Fn1373(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, cO, cP, cQ, cR, cS, x, cT, cU, cV, cW, cX, cY, f, g, k int32
	var be, bf, as, cZ, c0, c1, c2, c3, c4, c5, y, c6, c7, bg, c8, T int32
	var i, c9, bh, at, da, bi, db, dc, bj, au, U, dd, bk, de, df, o int32
	var V, dg, dh, av, bl, bm, bn, di, aw, dj, ax, bo, bp, dk, dl, ay int32
	var bq, br, bs, dm, dn, bt, z, u, A, az, bu, bv, v, bw, bx, by int32
	var bz, bA, do, W, E, h, dp, F, dq, G, dr, H, I, ds, bB, dt int32
	var X, du, dv, dw, dx, bC, dy, Y, dz, dA, dB, dC, bD, dD, Z, dE int32
	var dF, dG, dH, bE, dI, aa, dJ, dK, dL, dM, bF, bG, bH, bI, w, bJ int32
	var bK, bL, bM, dN, dO, dP, dQ, dR, bN, c, d, e, dS, bO, dT, bP int32
	var dU, bQ, dV, bR, dW, bS, dX, bT, dY, bU, dZ, bV, d0, bW, d1, bX int32
	var d2, bY, d3, bZ, d4, b0, d5, b1, d6, b2, d7, b3, d8, b4, d9, b5 int32
	var ea, b6, eb, aA, aB, ab, aC, l, b7, ec, q, p, ed, n, b8, ee int32
	var ef, b9, eg, eh, ca, ei, ej, cb, ek, el, cc, em, en, cd, eo, ep int32
	var ce, cf, eq, er, cg, ch, aD, ac, r, s, es, et, aE, eu, ci, ev int32
	var aF, ew, ex, aG, ey, ez, aH, eA, eB, aI, eC, eD, aJ, eE, eF, t int32
	var cj, aK, ck, eG, cl, aL, cm, eH, eI, eJ, ad, ae, aM, af, eK, aN int32
	var eL, eM, eN, eO, eP, B, eQ, eR, eS, eT, eU, eV, aO, aP, aQ, aR int32
	var cn, co, eW, eX, eY, eZ, e0, e1, e2, cp, e3, e4, aS, cq, aT, aU int32
	var e5, cr, e6, e7, e8, e9, fa, fb, fc, fd, fe, C, ff, fg, fh, cs int32
	var fi, fj, aV, ct, aW, aX, fk, ag, fl, fm, fn, fo, fp, ah, fq, fr int32
	var fs, ft, j, cu, cv, cw, fu, fv, fw, fx, fy, fz, fA, J, fB, fC int32
	var cx, cy, aY, aZ, K, fD, a0, cz, fE, a1, a2, fF, cA, fG, fH, a3 int32
	var fI, fJ, fK, ai, aj, fL, a4, fM, fN, cB, fO, fP, fQ, fR, ak, al int32
	var fS, fT, fU, a5, fV, fW, fX, a6, a7, fY, cC, fZ, f0, f1, am, an int32
	var ao, ap, f2, f3, f4, f5, f6, f7, aq, f8, f9, ga, gb, gc, a8, a9 int32
	var gd, ge, ar, gf, gg, gh, cD, ba, cE, gi, bb, gj, gk, gl, gm, gn int32
	var cF, gp, gq, L, cG, gr, gs, gt, gu, gv, gw, gx, bc, gy, gz, cH int32
	var N, cI, gA, gB, cJ, gC, gD, gE, gF, bd, gG, cK, gH, gI, cL, cM int32
	var gJ, gK, gL, gM, gN, gO, cN, gP, gQ, gR, gS, gT, O, P, Q, R int32
	var gU, gV, gW, gX, gY, gZ, D, g0, g1, g2 int32
	_, _ = e6, fZ
	S = 0
	cO = m.G1
	if cO == 2 {
		goto l
	}
	f = l0
	g = l1
	k = l2
	be = S
	bf = S
	as = S
m:
	cZ = m.G1
	if cZ == 2 {
		goto n
	}
	y = S
o:
	c6 = m.G1
	if c6 == 0 {
		goto p
	}
	T = be
	i = bf
q:
	c9 = m.G1
	if T != 0 {
		goto r
	}
	bh = 1
s:
	at = 0
	da = m.G1
	if base.B2i32(da == at)|base.B2i32(y == at) != 0 {
		goto t
	}
	bi = at
u:
	if bi != 0 {
		goto v
	}
w:
	dc = m.G1
	if dc == 0 {
		goto x
	}
	au = T
	U = as
y:
	dd = m.G1
	if dd == 0 {
		goto z
	}
	aM = au
	af = U
A:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(y == 1) != 0 {
		goto B
	}
C:
	fj = m.G1
	if fj == 0 {
		goto D
	}
	ct = aM
E:
	aW = ct
	aX = af
F:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(y == 2) != 0 {
		goto G
	}
H:
	gc = m.G1
	if gc == 0 {
		goto I
	}
	a8 = aW
	a9 = aX
J:
	gd = m.G1
	if gd == 0 {
		goto K
	}
	ar = f
L:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(y == 3) != 0 {
		goto M
	}
N:
	gh = m.G1
	if gh == 0 {
		goto O
	}
	cD = ar
	ba = a8
	cE = a9
P:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(y == 4) != 0 {
		goto Q
	}
R:
	gT = m.G1
	if gT == 0 {
		goto S
	}
	m.StepsLeft = b
	return
l:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 24
	cS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	cU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(x)+20))
	f = cT
	g = cU
	k = cV
	be = cW
	bf = cX
	as = cY
	goto m
b:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = R
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = O
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = Q
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 24
	m.StepsLeft = b
	return
n:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	y = c5
	goto o
p:
	c7 = m.G0
	bg = c7 - 32
	m.G0 = bg
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	T = c8 & 1
	i = bg
	goto q
r:
	bh = c9
	goto s
t:
	bi = bh
	goto u
v:
	m.StepsLeft = b - 1
	Fn1403(m, f)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		O = f
		P = T
		Q = as
		R = 0
		goto b
	}
	goto w
x:
	bj = 0
	au = base.B2i32(bj < k)
	U = bj
	goto y
z:
	if au == 0 {
		goto T
	}
U:
	df = *(*int32)(unsafe.Add(a, uint32(f)+112))
	o = 0
	if g == o {
		goto V
	}
	V = df ^ -1
	if 23 <= uint32(k) {
		goto W
	}
	aA = V
	aB = g
	ab = k
X:
	if 8 <= uint32(ab) {
		goto Y
	}
	ac = aA
	r = aB
	s = ab
Z:
	if s == 0 {
		t = ac
		goto a
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	et = *(*int32)(unsafe.Add(a, uint32((es^ac)&255<<2)+uint32(_consts[25])))
	aE = et ^ int32(uint32(ac)>>8)
	if s == 1 {
		t = aE
		goto a
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	ci = 2
	ev = *(*int32)(unsafe.Add(a, uint32((eu^aE)&255<<(uint(ci)%32))+uint32(_consts[25])))
	aF = ev ^ int32(uint32(aE)>>8)
	if s == ci {
		t = aF
		goto a
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	ex = *(*int32)(unsafe.Add(a, uint32((ew^aF)&255<<2)+uint32(_consts[25])))
	aG = ex ^ int32(uint32(aF)>>8)
	if s == 3 {
		t = aG
		goto a
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	ez = *(*int32)(unsafe.Add(a, uint32((ey^aG)&255<<2)+uint32(_consts[25])))
	aH = ez ^ int32(uint32(aG)>>8)
	if s == 4 {
		t = aH
		goto a
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	eB = *(*int32)(unsafe.Add(a, uint32((eA^aH)&255<<2)+uint32(_consts[25])))
	aI = eB ^ int32(uint32(aH)>>8)
	if s == 5 {
		t = aI
		goto a
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	eD = *(*int32)(unsafe.Add(a, uint32((eC^aI)&255<<2)+uint32(_consts[25])))
	aJ = eD ^ int32(uint32(aI)>>8)
	if s == 6 {
		t = aJ
		goto a
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	eF = *(*int32)(unsafe.Add(a, uint32((eE^aJ)&255<<2)+uint32(_consts[25])))
	t = eF ^ int32(uint32(aJ)>>8)
a:
	cj = t ^ -1
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = cj
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = 0
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = int32(uint32(aK)>>6) & 2
	if aK&16 == ck {
		goto ab
	}
	ad = aK
	ae = U
ac:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ae
	if ad&64 != 0 {
		a8 = ad
		a9 = ae
		goto J
	}
	aM = ad
	af = ae
	goto A
T:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	de = base.B2i32(bk&128 == 0)
	if bk&128 == 0 {
		aW = de
		aX = U
		goto F
	}
	goto U
V:
	cj = 0
	goto aa
W:
	if g&3 == 0 {
		z = V
		u = g
		A = k
		goto d
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	dh = *(*int32)(unsafe.Add(a, uint32((dg^V)&255<<2)+uint32(_consts[25])))
	av = dh ^ int32(uint32(V)>>8)
	bl = 1
	bm = g + bl
	bn = k - bl
	if bn == 0 {
		goto f
	}
	if bm&3 == 0 {
		goto f
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aw = 2
	dj = *(*int32)(unsafe.Add(a, uint32((di^av)&255<<(uint(aw)%32))+uint32(_consts[25])))
	ax = dj ^ int32(uint32(av)>>8)
	bo = g + aw
	bp = k - aw
	if bp == 0 {
		goto g
	}
	if bo&3 == 0 {
		goto g
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	dl = *(*int32)(unsafe.Add(a, uint32((dk^ax)&255<<2)+uint32(_consts[25])))
	ay = dl ^ int32(uint32(ax)>>8)
	bq = 3
	br = g + bq
	bs = k - bq
	if bs == 0 {
		goto h
	}
	if br&3 == 0 {
		goto h
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	dn = *(*int32)(unsafe.Add(a, uint32((dm^ay)&255<<2)+uint32(_consts[25])))
	bt = 4
	z = dn ^ int32(uint32(ay)>>8)
	u = g + bt
	A = k - bt
d:
	az = base.I32_div_u_s(A, int32(20))
	bu = az - 1
	if bu == 0 {
		goto ad
	}
	bv = z
	v = u
	bw = o
	bx = o
	by = o
	bz = o
	bA = bu
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	W = do ^ bv
	E = 22
	h = 1020
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(E)%32))&h)+uint32(_consts[26])))
	F = 14
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(F)%32))&h)+uint32(_consts[27])))
	G = 6
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(G)%32))&h)+uint32(_consts[28])))
	H = 255
	I = 2
	ds = *(*int32)(unsafe.Add(a, uint32(W&H<<(uint(I)%32))+uint32(_consts[29])))
	bB = dp ^ (dq ^ (dr ^ ds))
	dt = *(*int32)(unsafe.Add(a, uint32(v+16)))
	X = dt ^ bz
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(E)%32))&h)+uint32(_consts[26])))
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(F)%32))&h)+uint32(_consts[27])))
	dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(G)%32))&h)+uint32(_consts[28])))
	dx = *(*int32)(unsafe.Add(a, uint32(X&H<<(uint(I)%32))+uint32(_consts[29])))
	bC = du ^ (dv ^ (dw ^ dx))
	dy = *(*int32)(unsafe.Add(a, uint32(v+12)))
	Y = dy ^ by
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(E)%32))&h)+uint32(_consts[26])))
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(F)%32))&h)+uint32(_consts[27])))
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(G)%32))&h)+uint32(_consts[28])))
	dC = *(*int32)(unsafe.Add(a, uint32(Y&H<<(uint(I)%32))+uint32(_consts[29])))
	bD = dz ^ (dA ^ (dB ^ dC))
	dD = *(*int32)(unsafe.Add(a, uint32(v+8)))
	Z = dD ^ bw
	dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(E)%32))&h)+uint32(_consts[26])))
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(F)%32))&h)+uint32(_consts[27])))
	dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(G)%32))&h)+uint32(_consts[28])))
	dH = *(*int32)(unsafe.Add(a, uint32(Z&H<<(uint(I)%32))+uint32(_consts[29])))
	bE = dE ^ (dF ^ (dG ^ dH))
	dI = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aa = dI ^ bx
	dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(E)%32))&h)+uint32(_consts[26])))
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(F)%32))&h)+uint32(_consts[27])))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(G)%32))&h)+uint32(_consts[28])))
	dM = *(*int32)(unsafe.Add(a, uint32(aa&H<<(uint(I)%32))+uint32(_consts[29])))
	bF = dJ ^ (dK ^ (dL ^ dM))
	bG = bA - 1
	if bG != 0 {
		bv = bB
		v = v + 20
		bw = bE
		bx = bF
		by = bD
		bz = bC
		bA = bG
		goto ae
	}
	bH = 20
	bI = bB
	w = u + az*bH - bH
	bJ = bE
	bK = bF
	bL = bD
	bM = bC
af:
	dN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(w)))
	bN = dR ^ bI
	c = 8
	d = 255
	e = 2
	dS = *(*int32)(unsafe.Add(a, uint32(bN&d<<(uint(e)%32))+uint32(_consts[25])))
	bO = int32(uint32(bN)>>(uint(c)%32)) ^ dS
	dT = *(*int32)(unsafe.Add(a, uint32(bO&d<<(uint(e)%32))+uint32(_consts[25])))
	bP = int32(uint32(bO)>>(uint(c)%32)) ^ dT
	dU = *(*int32)(unsafe.Add(a, uint32(bP&d<<(uint(e)%32))+uint32(_consts[25])))
	bQ = int32(uint32(bP)>>(uint(c)%32)) ^ dU
	dV = *(*int32)(unsafe.Add(a, uint32(bQ&d<<(uint(e)%32))+uint32(_consts[25])))
	bR = dQ ^ (dV ^ bK) ^ int32(uint32(bQ)>>(uint(c)%32))
	dW = *(*int32)(unsafe.Add(a, uint32(bR&d<<(uint(e)%32))+uint32(_consts[25])))
	bS = int32(uint32(bR)>>(uint(c)%32)) ^ dW
	dX = *(*int32)(unsafe.Add(a, uint32(bS&d<<(uint(e)%32))+uint32(_consts[25])))
	bT = int32(uint32(bS)>>(uint(c)%32)) ^ dX
	dY = *(*int32)(unsafe.Add(a, uint32(bT&d<<(uint(e)%32))+uint32(_consts[25])))
	bU = int32(uint32(bT)>>(uint(c)%32)) ^ dY
	dZ = *(*int32)(unsafe.Add(a, uint32(bU&d<<(uint(e)%32))+uint32(_consts[25])))
	bV = dP ^ (dZ ^ bJ) ^ int32(uint32(bU)>>(uint(c)%32))
	d0 = *(*int32)(unsafe.Add(a, uint32(bV&d<<(uint(e)%32))+uint32(_consts[25])))
	bW = int32(uint32(bV)>>(uint(c)%32)) ^ d0
	d1 = *(*int32)(unsafe.Add(a, uint32(bW&d<<(uint(e)%32))+uint32(_consts[25])))
	bX = int32(uint32(bW)>>(uint(c)%32)) ^ d1
	d2 = *(*int32)(unsafe.Add(a, uint32(bX&d<<(uint(e)%32))+uint32(_consts[25])))
	bY = int32(uint32(bX)>>(uint(c)%32)) ^ d2
	d3 = *(*int32)(unsafe.Add(a, uint32(bY&d<<(uint(e)%32))+uint32(_consts[25])))
	bZ = dO ^ (d3 ^ bL) ^ int32(uint32(bY)>>(uint(c)%32))
	d4 = *(*int32)(unsafe.Add(a, uint32(bZ&d<<(uint(e)%32))+uint32(_consts[25])))
	b0 = int32(uint32(bZ)>>(uint(c)%32)) ^ d4
	d5 = *(*int32)(unsafe.Add(a, uint32(b0&d<<(uint(e)%32))+uint32(_consts[25])))
	b1 = int32(uint32(b0)>>(uint(c)%32)) ^ d5
	d6 = *(*int32)(unsafe.Add(a, uint32(b1&d<<(uint(e)%32))+uint32(_consts[25])))
	b2 = int32(uint32(b1)>>(uint(c)%32)) ^ d6
	d7 = *(*int32)(unsafe.Add(a, uint32(b2&d<<(uint(e)%32))+uint32(_consts[25])))
	b3 = dN ^ (d7 ^ bM) ^ int32(uint32(b2)>>(uint(c)%32))
	d8 = *(*int32)(unsafe.Add(a, uint32(b3&d<<(uint(e)%32))+uint32(_consts[25])))
	b4 = int32(uint32(b3)>>(uint(c)%32)) ^ d8
	d9 = *(*int32)(unsafe.Add(a, uint32(b4&d<<(uint(e)%32))+uint32(_consts[25])))
	b5 = int32(uint32(b4)>>(uint(c)%32)) ^ d9
	ea = *(*int32)(unsafe.Add(a, uint32(b5&d<<(uint(e)%32))+uint32(_consts[25])))
	b6 = int32(uint32(b5)>>(uint(c)%32)) ^ ea
	eb = *(*int32)(unsafe.Add(a, uint32(b6&d<<(uint(e)%32))+uint32(_consts[25])))
	aA = int32(uint32(b6)>>(uint(c)%32)) ^ eb
	aB = w + 20
	ab = A + az*-20
	goto X
f:
	z = av
	u = bm
	A = bn
	goto d
g:
	z = ax
	u = bo
	A = bp
	goto d
h:
	z = ay
	u = br
	A = bs
	goto d
ad:
	bI = z
	w = u
	bJ = o
	bK = o
	bL = o
	bM = o
	goto af
Y:
	aC = aA
	l = aB
	b7 = ab
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	q = 255
	p = 2
	ed = *(*int32)(unsafe.Add(a, uint32((ec^aC)&q<<(uint(p)%32))+uint32(_consts[25])))
	n = 8
	b8 = ed ^ int32(uint32(aC)>>(uint(n)%32))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	ef = *(*int32)(unsafe.Add(a, uint32((ee^b8)&q<<(uint(p)%32))+uint32(_consts[25])))
	b9 = int32(uint32(b8)>>(uint(n)%32)) ^ ef
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l+p))))
	eh = *(*int32)(unsafe.Add(a, uint32((eg^b9)&q<<(uint(p)%32))+uint32(_consts[25])))
	ca = int32(uint32(b9)>>(uint(n)%32)) ^ eh
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	ej = *(*int32)(unsafe.Add(a, uint32((ei^ca)&q<<(uint(p)%32))+uint32(_consts[25])))
	cb = int32(uint32(ca)>>(uint(n)%32)) ^ ej
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	el = *(*int32)(unsafe.Add(a, uint32((ek^cb)&q<<(uint(p)%32))+uint32(_consts[25])))
	cc = int32(uint32(cb)>>(uint(n)%32)) ^ el
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	en = *(*int32)(unsafe.Add(a, uint32((em^cc)&q<<(uint(p)%32))+uint32(_consts[25])))
	cd = int32(uint32(cc)>>(uint(n)%32)) ^ en
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	ep = *(*int32)(unsafe.Add(a, uint32((eo^cd)&q<<(uint(p)%32))+uint32(_consts[25])))
	ce = int32(uint32(cd)>>(uint(n)%32)) ^ ep
	cf = 7
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l+cf))))
	er = *(*int32)(unsafe.Add(a, uint32((eq^ce)&q<<(uint(p)%32))+uint32(_consts[25])))
	cg = int32(uint32(ce)>>(uint(n)%32)) ^ er
	ch = l + n
	aD = b7 - n
	if uint32(cf) < uint32(aD) {
		aC = cg
		l = ch
		b7 = aD
		goto ag
	}
	ac = cg
	r = ch
	s = aD
	goto Z
ab:
	eG = m.G0
	cl = 16
	aL = eG - cl
	m.G0 = aL
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cm
	eH = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	m.StepsLeft = b - 1
	eI = Fn8587(m, eH)
	a = m.M
	b = m.StepsLeft
	m.G0 = aL + cl
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = eJ
	ae = base.B2i32(base.B2i32(eI != 0) != 0)
	goto ac
B:
	aN = 0
	eL = m.G1
	if eL == 2 {
		goto ah
	}
	aO = 916
	aP = i
	aQ = 917
	aR = i
	cn = aN
	co = aN
ai:
	eW = m.G1
	if eW == 2 {
		goto aj
	}
	cp = aN
ak:
	e3 = m.G1
	if e3 == 0 {
		goto al
	}
	aT = cn
	aU = co
am:
	e5 = m.G1
	cr = 0
	if base.B2i32(e5 == cr)|base.B2i32(cp == cr) != 0 {
		goto an
	}
ao:
	e8 = m.G1
	if e8 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cs = 1
	fi = m.G1
	if fi == cs {
		O = f
		P = aM
		Q = af
		R = cs
		goto b
	}
	goto C
ah:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 24
	eP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(B)))
	eR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aO = eQ
	aP = eR
	aQ = eS
	aR = eT
	cn = eV
	co = eU
	goto ai
aq:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aT
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 24
	goto i
aj:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	cp = e2
	goto ak
al:
	e4 = m.G0
	aS = e4 - 16
	m.G0 = aS
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = cq
	aT = cq
	aU = aS
	goto am
an:
	m.StepsLeft = b - 1
	e6 = Fn4148(m, aT, aO, aP, aQ, aR)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto aq
	}
	goto ao
ap:
	m.G0 = aU + 16
	goto i
D:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aV != 0 {
		cD = f
		ba = aV
		cE = af
		goto P
	}
	ct = aV
	goto E
G:
	ag = 0
	fl = m.G1
	if fl == 2 {
		goto ar
	}
	j = f
	cu = ag
	cv = ag
	cw = ag
as:
	fu = m.G1
	if fu == 2 {
		goto at
	}
	J = ag
au:
	fB = m.G1
	if fB == 0 {
		goto av
	}
	aY = cu
	aZ = cv
	K = cw
aw:
	fD = m.G1
	if fD == 0 {
		goto ax
	}
	a1 = aY
	a2 = aZ
ay:
	fF = m.G1
	cA = 0
	if base.B2i32(fF == cA)|base.B2i32(J == cA) != 0 {
		goto az
	}
	a3 = a1
aA:
	fI = m.G1
	if fI == 0 {
		goto aB
	}
	ai = a3
	aj = a2
aC:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(J == 1) != 0 {
		goto aD
	}
	cB = ai
aE:
	fO = m.G1
	if fO == 0 {
		goto aF
	}
	ak = cB
	al = aj
aG:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(J == 2) != 0 {
		goto aH
	}
	a5 = ak
aI:
	fV = m.G1
	if fV == 0 {
		goto aJ
	}
	a6 = j
	a7 = a5
aK:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(J == 3) != 0 {
		goto aL
	}
c:
	f1 = m.G1
	if f1 == 0 {
		goto aM
	}
j:
	gb = m.G1
	if gb == 1 {
		O = f
		P = aW
		Q = aX
		R = 2
		goto b
	}
	goto H
ar:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 16
	fp = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(ah)))
	fr = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	j = fq
	cu = ft
	cv = fr
	cw = fs
	goto as
e:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = ap
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = am
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = K
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 16
	goto j
at:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	J = fA
	goto au
av:
	fC = m.G0
	cx = fC - 16
	m.G0 = cx
	cy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aY = cy
	aZ = base.B2i32(cy == 2)
	K = cx
	goto aw
ax:
	if aZ != 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	fE = base.B2i32(cz <= a0)
	if cz <= a0 {
		goto c
	}
	a1 = fE
	a2 = a0
	goto ay
az:
	m.StepsLeft = b - 1
	fG = Fn1352(m, j)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		am = j
		an = a1
		ao = a2
		ap = 0
		goto e
	}
	a3 = fG
	goto aA
aB:
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+80))
	*(*int32)(unsafe.Add(a, uint32(K))) = a3
	fK = *(*int32)(unsafe.Add(a, _consts[30]))
	ai = fK
	aj = fJ
	goto aC
aD:
	a4 = 1
	m.StepsLeft = b - 1
	fM = Fn8624(m, aj, ai, a4, K)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == a4 {
		am = j
		an = ai
		ao = aj
		ap = a4
		goto e
	}
	cB = fM
	goto aE
aF:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if fP&128 == 0 {
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[31]))
	fR = *(*int32)(unsafe.Add(a, uint32(j)+80))
	ak = fR
	al = fQ
	goto aG
aH:
	m.StepsLeft = b - 1
	fT = Fn8733(m, ak, al)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		am = j
		an = ak
		ao = al
		ap = 2
		goto e
	}
	a5 = fT
	goto aI
aJ:
	if a5 == 0 {
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, _consts[31]))
	fX = *(*int32)(unsafe.Add(a, uint32(j)+80))
	a6 = fX
	a7 = fW
	goto aK
aL:
	cC = 0
	m.StepsLeft = b - 1
	fZ = Fn8624(m, a6, a7, cC, cC)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		am = a6
		an = a7
		ao = al
		ap = 3
		goto e
	}
	goto c
aM:
	m.G0 = K + 16
	goto j
I:
	m.G0 = i + 32
	m.StepsLeft = b
	return
K:
	ge = *(*int32)(unsafe.Add(a, _consts[24]))
	ar = ge
	goto L
M:
	m.StepsLeft = b - 1
	Fn3992(m, ar, 16802571, 0)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		O = ar
		P = a8
		Q = a9
		R = 3
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bb = 0
	gj = m.G1
	if gj == 2 {
		goto aN
	}
	L = ba
	cG = bb
aO:
	gr = m.G1
	if gr == 2 {
		goto aP
	}
	bc = bb
aQ:
	gy = m.G1
	if gy == 0 {
		goto aR
	}
	N = cG
	cI = bb
aS:
	gA = m.G1
	if gA == 0 {
		goto aT
	}
aU:
	gB = m.G1
	cJ = 0
	if base.B2i32(gB == cJ)|base.B2i32(bc == cJ) != 0 {
		goto aV
	}
aW:
	gD = m.G1
	if gD == 0 {
		goto aX
	}
aY:
	gE = m.G1
	if gE == 0 {
		goto aZ
	}
	bd = N
a0:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(bc == 1) != 0 {
		goto a1
	}
a2:
	gI = m.G1
	if gI == 0 {
		goto a3
	}
a4:
	gS = m.G1
	if gS == 1 {
		O = cD
		P = ba
		Q = cE
		R = 4
		goto b
	}
	goto R
aN:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 8
	gn = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(cF)))
	gq = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	L = gp
	cG = gq
	goto aO
k:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = cM
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = L
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = cL
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 8
	goto a4
aP:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	bc = gx
	goto aQ
aR:
	gz = m.G0
	cH = gz - 16
	m.G0 = cH
	N = cH
	cI = base.B2i32(4294967287 < uint32(L-9))
	goto aS
aT:
	if cI != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn4012(m, 16905189, N)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		cL = N
		cM = 0
		goto k
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.StepsLeft = b - 1
	gF = Fn4126(m)
	a = m.M
	b = m.StepsLeft
	bd = gF
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4141(m, bd, L)
	a = m.M
	b = m.StepsLeft
	cK = 1
	gH = m.G1
	if gH == cK {
		cL = bd
		cM = cK
		goto k
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1402(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a2, a3, a4, a5, a6, H, a7, a8, a9, c, aj, ak, ba, bb, bc int32
	var bd, be, bf, bg, f, bh, bi, bj, al, am, d, s, an, ao, bk, ap int32
	var bl, bm, bn, aq, t, bo, ar, bp, as, I, at, bq, br, bs, au, av int32
	var n, bt, aw, bu, J, bv, bw, bx, by, bz, g, bA, bB, bC, bD, bE int32
	var bF, K, L, N, u, ax, ay, bG, bH, bI, bJ, bK, bL, bM, az, bN int32
	var bO, O, aA, P, Q, bP, aB, bQ, bR, aC, bS, bT, bU, bV, bW, bX int32
	var bY, h, bZ, b0, b1, aD, aE, b2, aF, b3, aG, b4, aH, R, b5, b6 int32
	var b7, b8, aI, S, b9, v, ca, cb, cc, cd, ce, w, cf, cg, ch, ci int32
	var e, aJ, aK, aL, cj, ck, cl, cm, cn, co, cp, o, cq, cr, aM, aN int32
	var T, U, p, cs, V, aO, ct, W, X, cu, aP, cv, cw, Y, cx, cy int32
	var cz, x, y, cA, Z, cB, cC, aQ, cD, cE, cF, cG, z, A, cH, cI int32
	var cJ, aa, cK, cL, cM, ab, ac, cN, aR, cO, cP, cQ, B, C, D, E int32
	var cR, cS, cT, cU, cV, cW, F, cX, cY, cZ, c0, c1, ad, c2, c3, G int32
	var c4, c5, c6, aS, ae, c7, af, c8, c9, da, db, dc, aT, dd, de, q int32
	var aU, df, dg, dh, di, dj, dk, dl, ag, dm, dn, aV, r, aW, do, dp int32
	var aX, dq, dr, ds, dt, ah, du, aY, dv, dw, aZ, a0, dx, dy, dz, dA int32
	var dB, dC, a1, dD, dE, dF, dG, dH, i, j, k, dI, dJ, dK, dL, dM int32
	var dN, ai, dO, dP, dQ int32
	_ = cO
	l = 0
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	c = l0
	aj = l
	ak = l
h:
	ba = m.G1
	if ba == 2 {
		goto i
	}
	f = l
j:
	bh = m.G1
	bi = m.G1
	if bi != 0 {
		goto k
	}
	bj = m.G0
	al = bj - 32
	m.G0 = al
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	d = al
	s = am
	an = am & 256
l:
	if an != 0 {
		goto m
	}
	ao = 1
n:
	if ao != 0 {
		goto o
	}
	t = s
p:
	bo = m.G1
	if bo == 0 {
		goto q
	}
	n = t
r:
	bt = m.G1
	if n != 0 {
		goto s
	}
	aw = 1
t:
	if aw != 0 {
		goto u
	}
	ad = n
v:
	c2 = m.G1
	if c2 == 0 {
		goto w
	}
	G = c
x:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 4) != 0 {
		goto y
	}
z:
	c6 = m.G1
	if c6 == 0 {
		goto A
	}
	aS = G
	ae = ad
B:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 5) != 0 {
		goto C
	}
D:
	dH = m.G1
	if dH == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c = a7
	aj = a9
	ak = a8
	goto h
a:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = k
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = i
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = d
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 12
	m.StepsLeft = b
	return 0
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	f = bg
	goto j
k:
	d = aj
	s = ak
	an = l
	goto l
m:
	ao = bh
	goto n
o:
	bk = m.G1
	ap = 0
	if base.B2i32(bk == ap)|base.B2i32(f == ap) != 0 {
		goto F
	}
G:
	bm = m.G1
	if bm != 0 {
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bn
I:
	t = aq
	goto p
F:
	m.StepsLeft = b - 1
	Fn1403(m, c)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		i = c
		j = s
		k = 0
		goto a
	}
	goto G
H:
	aq = s
	goto I
q:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17012825
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if t&16 == ar {
		goto J
	}
	au = t
	av = l
K:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = av
	n = au & 64
	goto r
J:
	bp = m.G0
	as = 16
	I = bp - as
	m.G0 = I
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = at
	bq = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.StepsLeft = b - 1
	br = Fn8587(m, bq)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + as
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	au = bs
	av = base.B2i32(base.B2i32(br != 0) != 0)
	goto K
s:
	aw = bt
	goto t
u:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
	aF = n
M:
	b3 = m.G1
	if b3 == 0 {
		goto N
	}
	R = aF
O:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
Q:
	b7 = m.G1
	if b7 == 0 {
		goto R
	}
	S = R
S:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 3) != 0 {
		goto T
	}
U:
	c1 = m.G1
	if c1 == 0 {
		goto V
	}
	ad = S
	goto v
L:
	J = 0
	bv = m.G1
	if bv == 2 {
		goto W
	}
	K = 916
	L = d
	N = 917
	u = d
	ax = J
	ay = J
X:
	bG = m.G1
	if bG == 2 {
		goto Y
	}
	az = J
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	P = ax
	Q = ay
ab:
	bP = m.G1
	aB = 0
	if base.B2i32(bP == aB)|base.B2i32(az == aB) != 0 {
		goto ac
	}
	aC = u
ad:
	bS = m.G1
	if bS == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = 1
	b2 = m.G1
	if b2 == aE {
		i = c
		j = n
		k = aE
		goto a
	}
	aF = aD
	goto M
W:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	K = bA
	L = bB
	N = bC
	u = bD
	ax = bF
	ay = bE
	goto X
af:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = P
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 24
	aD = 0
	goto d
Y:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	az = bM
	goto Z
aa:
	bO = m.G0
	O = bO - 16
	m.G0 = O
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aA
	P = aA
	Q = O
	goto ab
ac:
	m.StepsLeft = b - 1
	bQ = Fn4148(m, P, K, L, N, u)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto af
	}
	aC = bQ
	goto ad
ae:
	m.G0 = Q + 16
	aD = aC
	goto d
N:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aG != 0 {
		aS = c
		ae = aG
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aH
	R = aH
	goto O
P:
	m.StepsLeft = b - 1
	Fn1362(m, c, d, 8)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		i = c
		j = R
		k = 2
		goto a
	}
	goto Q
R:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = b8 | 512
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	S = aI
	goto S
T:
	v = 0
	ca = m.G1
	if ca == 2 {
		goto ag
	}
	e = c
	aJ = v
	aK = v
	aL = v
ah:
	cj = m.G1
	if cj == 2 {
		goto ai
	}
	o = v
aj:
	cq = m.G1
	if cq == 0 {
		goto ak
	}
	T = aJ
	U = aK
	p = aL
al:
	cs = m.G1
	if cs == 0 {
		goto am
	}
	W = T
	X = U
an:
	cu = m.G1
	aP = 0
	if base.B2i32(cu == aP)|base.B2i32(o == aP) != 0 {
		goto ao
	}
	Y = W
ap:
	cx = m.G1
	if cx == 0 {
		goto aq
	}
	x = Y
	y = X
ar:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(o == 1) != 0 {
		goto as
	}
	aQ = x
at:
	cD = m.G1
	if cD == 0 {
		goto au
	}
	z = aQ
	A = y
av:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(o == 2) != 0 {
		goto aw
	}
	aa = z
ax:
	cK = m.G1
	if cK == 0 {
		goto ay
	}
	ab = e
	ac = aa
az:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(o == 3) != 0 {
		goto aA
	}
b:
	cQ = m.G1
	if cQ == 0 {
		goto aB
	}
e:
	c0 = m.G1
	if c0 == 1 {
		i = c
		j = S
		k = 3
		goto a
	}
	goto U
ag:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	cg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = cf
	aJ = ci
	aK = cg
	aL = ch
	goto ah
c:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = E
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = p
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 16
	goto e
ai:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	o = cp
	goto aj
ak:
	cr = m.G0
	aM = cr - 16
	m.G0 = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = aN
	U = base.B2i32(aN == 2)
	p = aM
	goto al
am:
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ct = base.B2i32(aO <= V)
	if aO <= V {
		goto b
	}
	W = ct
	X = V
	goto an
ao:
	m.StepsLeft = b - 1
	cv = Fn1352(m, e)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		B = e
		C = W
		D = X
		E = 0
		goto c
	}
	Y = cv
	goto ap
aq:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	cz = *(*int32)(unsafe.Add(a, _consts[30]))
	x = cz
	y = cy
	goto ar
as:
	Z = 1
	m.StepsLeft = b - 1
	cB = Fn8624(m, y, x, Z, p)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == Z {
		B = e
		C = x
		D = y
		E = Z
		goto c
	}
	aQ = cB
	goto at
au:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cE&128 == 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, _consts[31]))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+80))
	z = cG
	A = cF
	goto av
aw:
	m.StepsLeft = b - 1
	cI = Fn8733(m, z, A)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		B = e
		C = z
		D = A
		E = 2
		goto c
	}
	aa = cI
	goto ax
ay:
	if aa == 0 {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, _consts[31]))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+80))
	ab = cM
	ac = cL
	goto az
aA:
	aR = 0
	m.StepsLeft = b - 1
	cO = Fn8624(m, ab, ac, aR, aR)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		B = ab
		C = ac
		D = A
		E = 3
		goto c
	}
	goto b
aB:
	m.G0 = p + 16
	goto e
V:
	m.G0 = d + 32
	m.StepsLeft = b
	return 2
w:
	c3 = *(*int32)(unsafe.Add(a, _consts[24]))
	G = c3
	goto x
y:
	m.StepsLeft = b - 1
	Fn3992(m, G, 16802571, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = G
		j = ad
		k = 4
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	af = 0
	c8 = m.G1
	if c8 == 2 {
		goto aC
	}
	q = ae
	aU = af
aD:
	df = m.G1
	if df == 2 {
		goto aE
	}
	ag = af
aF:
	dm = m.G1
	if dm == 0 {
		goto aG
	}
	r = aU
	aW = af
aH:
	do = m.G1
	if do == 0 {
		goto aI
	}
aJ:
	dp = m.G1
	aX = 0
	if base.B2i32(dp == aX)|base.B2i32(ag == aX) != 0 {
		goto aK
	}
aL:
	dr = m.G1
	if dr == 0 {
		goto aM
	}
aN:
	ds = m.G1
	if ds == 0 {
		goto aO
	}
	ah = r
aP:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ag == 1) != 0 {
		goto aQ
	}
aR:
	dw = m.G1
	if dw == 0 {
		goto aS
	}
aT:
	dG = m.G1
	if dG == 1 {
		i = aS
		j = ae
		k = 5
		goto a
	}
	goto D
aC:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 8
	dc = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(aT)))
	de = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	q = dd
	aU = de
	goto aD
f:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = a0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = q
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aZ
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 8
	goto aT
aE:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ag = dl
	goto aF
aG:
	dn = m.G0
	aV = dn - 16
	m.G0 = aV
	r = aV
	aW = base.B2i32(4294967287 < uint32(q-9))
	goto aH
aI:
	if aW != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4012(m, 16905189, r)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		aZ = r
		a0 = 0
		goto f
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	dt = Fn4126(m)
	a = m.M
	b = m.StepsLeft
	ah = dt
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn4141(m, ah, q)
	a = m.M
	b = m.StepsLeft
	aY = 1
	dv = m.G1
	if dv == aY {
		aZ = ah
		a0 = aY
		goto f
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1446(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, an, ao, ap, aq, ar, k, as, at, au, av, aw, c, R, G, e int32
	var f, ax, ay, az, aA, aB, aC, aD, g, aE, aF, y, aG, S, aH, aI int32
	var aJ, aK, aL, T, aM, aN, z, H, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var U, aW, aX, V, aY, aZ, a0, a1, a2, a3, a4, W, a5, a6, a7, X int32
	var a8, I, a9, Y, A, d, ba, Z, aa, bb, ab, ac, J, l, h, bc int32
	var B, K, L, bd, ad, be, bf, N, bg, ae, O, P, af, n, o, C int32
	var bh, bi, D, bj, bk, bl, ag, ah, ai, bm, E, i, p, q, bn, bo int32
	var F, bp, bq, br, aj, ak, al, am, bs, bt, Q, bu, bv, bw, r, s int32
	var t, u, v, w, bx, by, bz, bA, bB, bC, x, bD, bE, bF int32
	j = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	c = l0
	R = j
	G = j
	e = j
	f = j
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	g = j
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	y = R
i:
	aG = m.G1
	S = 0
	if base.B2i32(aG == S)|base.B2i32(g == S) != 0 {
		goto j
	}
	I = y
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	A = I
	d = G
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	J = A
	l = e
	h = f
o:
	bc = m.G1
	if bc == 0 {
		goto p
	}
	L = J
q:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	N = L
u:
	bg = m.G1
	if bg == 0 {
		goto v
	}
	n = N
	o = d
	C = l
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	D = C
y:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	ag = n
A:
	ah = ag
	ai = D
B:
	bm = m.G1
	if bm == 0 {
		goto C
	}
	E = ah
	i = o
	p = ai
	q = h
b:
	bn = m.G1
	if bn == 0 {
		goto D
	}
	F = E
E:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	br = m.G1
	if br == 0 {
		goto H
	}
	aj = F
	ak = i
	al = p
	am = q
I:
	bs = m.G1
	if bs == 0 {
		goto J
	}
	Q = c
K:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	bw = m.G1
	if bw == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	au = *(*int32)(unsafe.Add(a, uint32(k)+12))
	av = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = as
	R = aw
	G = at
	e = au
	f = av
	goto e
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = w
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 20
	m.StepsLeft = b
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	g = aD
	goto g
h:
	aF = *(*int32)(unsafe.Add(a, _consts[32]))
	y = aF
	goto i
j:
	aH = m.G1
	if aH == 2 {
		goto O
	}
	z = c
	H = y
P:
	aO = m.G1
	aP = m.G1
	if aP == 2 {
		goto Q
	}
	U = 0
R:
	if base.B2i32(aO == 0)|base.B2i32(U == 0) != 0 {
		goto S
	}
	V = z
T:
	aY = m.G1
	if aY == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a8 = m.G1
	if a8 == 1 {
		r = c
		s = y
		t = G
		u = e
		v = f
		w = 0
		goto a
	}
	I = X
	goto k
O:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 8
	aL = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	aN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	z = aM
	H = aN
	goto P
V:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(W))) = z
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = H
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 8
	X = 0
	goto c
Q:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	U = aV
	goto R
S:
	m.StepsLeft = b - 1
	aW = Fn8484(m, z, H, 2)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto V
	}
	V = aW
	goto T
U:
	X = V
	goto c
l:
	if I&-3 != 0 {
		goto W
	}
	Y = 17923732
X:
	A = base.B2i32(c == 0)
	d = Y
	goto m
W:
	Y = 17923668
	goto X
n:
	if A != 0 {
		E = A
		i = d
		p = e
		q = f
		goto b
	}
	Z = c & 3
	if Z != 0 {
		E = Z
		i = d
		p = e
		q = f
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = base.B2i32(aa&31 != 12)
	if aa&31 != 12 {
		E = bb
		i = d
		p = e
		q = f
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = ab & -2
	J = ac
	l = ac
	h = ab
	goto o
p:
	B = J
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == d {
		N = B
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if K != 0 {
		B = K
		goto Y
	}
	L = K
	goto q
r:
	m.StepsLeft = b - 1
	Fn4018(m, l, d)
	a = m.M
	b = m.StepsLeft
	ad = 1
	be = m.G1
	if be == ad {
		r = c
		s = L
		t = d
		u = l
		v = h
		w = ad
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ae = c + 20
	if h&1 == 0 {
		goto Z
	}
	P = ae
aa:
	af = *(*int32)(unsafe.Add(a, uint32(P)+52))
	n = af
	o = P
	C = base.B2i32(af == 2)
	goto w
Z:
	O = *(*int32)(unsafe.Add(a, uint32(ae)))
	if O == 0 {
		aj = N
		ak = O
		al = l
		am = h
		goto I
	}
	P = O
	goto aa
x:
	if C != 0 {
		ah = n
		ai = C
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o)+60))
	D = bi
	goto y
z:
	m.StepsLeft = b - 1
	bk = Fn1426(m, o, n, D)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		r = c
		s = n
		t = o
		u = D
		v = h
		w = 2
		goto a
	}
	ag = bk
	goto A
C:
	m.StepsLeft = b
	return c
D:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	F = bo
	goto E
F:
	m.StepsLeft = b - 1
	Fn4019(m, c, F)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		r = c
		s = F
		t = i
		u = p
		v = q
		w = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = bt
	goto K
L:
	m.StepsLeft = b - 1
	Fn3992(m, Q, 16797859, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		r = Q
		s = aj
		t = ak
		u = al
		v = am
		w = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1447(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ar, as, at, au, av, n, aw, ax, ay, az, aA, c, S, H, e int32
	var f, aB, aC, aD, aE, aF, aG, aH, g, aI, aJ, x, aK, T, aL, aM int32
	var aN, aO, aP, U, aQ, aR, y, I, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var V, a0, a1, W, a2, a3, a4, a5, a6, a7, a8, X, a9, ba, bb, Y int32
	var bc, J, bd, Z, z, d, be, aa, ab, bf, ac, ad, K, h, i, bg int32
	var A, L, N, bh, ae, bi, bj, O, bk, af, P, ag, ah, ai, B, C int32
	var D, bl, bm, E, bn, aj, bo, bp, ak, al, Q, bq, j, F, k, o int32
	var p, br, bs, G, bt, bu, bv, am, an, ao, ap, aq, bw, bx, R, by int32
	var bz, bA, q, r, s, t, u, v, bB, bC, bD, bE, bF, bG, w, bH int32
	var bI, bJ int32
	l = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	c = l0
	S = l
	H = l
	e = l
	f = l
e:
	aB = m.G1
	if aB == 2 {
		goto f
	}
	g = l
g:
	aI = m.G1
	if aI == 0 {
		goto h
	}
	x = S
i:
	aK = m.G1
	T = 0
	if base.B2i32(aK == T)|base.B2i32(g == T) != 0 {
		goto j
	}
	J = x
k:
	bd = m.G1
	if bd == 0 {
		goto l
	}
	z = J
	d = H
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	K = z
	h = e
	i = f
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	N = K
q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	bj = m.G1
	if bj == 0 {
		goto t
	}
	O = N
u:
	bk = m.G1
	if bk == 0 {
		goto v
	}
	B = c
	C = O
	D = d
w:
	bl = m.G1
	if bl == 0 {
		goto x
	}
	E = C
y:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	ak = D
A:
	al = E
	Q = ak
B:
	bq = m.G1
	if bq == 0 {
		goto C
	}
	j = B
	F = al
	k = Q
	o = h
	p = i
b:
	br = m.G1
	if br == 0 {
		goto D
	}
	G = F
E:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	bv = m.G1
	if bv == 0 {
		goto H
	}
	am = j
	an = G
	ao = k
	ap = o
	aq = p
I:
	bw = m.G1
	if bw == 0 {
		goto J
	}
	R = am
K:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	bA = m.G1
	if bA == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+12))
	az = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aw
	S = aA
	H = ax
	e = ay
	f = az
	goto e
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = v
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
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
	g = aH
	goto g
h:
	aJ = *(*int32)(unsafe.Add(a, _consts[32]))
	x = aJ
	goto i
j:
	aL = m.G1
	if aL == 2 {
		goto O
	}
	y = c
	I = x
P:
	aS = m.G1
	aT = m.G1
	if aT == 2 {
		goto Q
	}
	V = 0
R:
	if base.B2i32(aS == 0)|base.B2i32(V == 0) != 0 {
		goto S
	}
	W = y
T:
	a2 = m.G1
	if a2 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = m.G1
	if bc == 1 {
		q = c
		r = x
		s = H
		t = e
		u = f
		v = 0
		goto a
	}
	J = Y
	goto k
O:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	aR = *(*int32)(unsafe.Add(a, uint32(U)+4))
	y = aQ
	I = aR
	goto P
V:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(X))) = y
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = I
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	Y = 0
	goto c
Q:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	V = aZ
	goto R
S:
	m.StepsLeft = b - 1
	a0 = Fn8484(m, y, I, 2)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto V
	}
	W = a0
	goto T
U:
	Y = W
	goto c
l:
	if J&-3 != 0 {
		goto W
	}
	Z = 17923732
X:
	z = base.B2i32(c == 0)
	d = Z
	goto m
W:
	Z = 17923668
	goto X
n:
	if z != 0 {
		j = c
		F = z
		k = d
		o = e
		p = f
		goto b
	}
	aa = c & 3
	if aa != 0 {
		j = c
		F = aa
		k = d
		o = e
		p = f
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = base.B2i32(ab&31 != 12)
	if ab&31 != 12 {
		j = c
		F = bf
		k = d
		o = e
		p = f
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = ac & -2
	K = ad
	h = ac
	i = ad
	goto o
p:
	A = K
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == d {
		O = A
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if L != 0 {
		A = L
		goto Y
	}
	N = L
	goto q
r:
	m.StepsLeft = b - 1
	Fn4018(m, i, d)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bi = m.G1
	if bi == ae {
		q = c
		r = N
		s = d
		t = h
		u = i
		v = ae
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	af = c + 20
	if h&1 == 0 {
		goto Z
	}
	ag = af
aa:
	ah = 2
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	B = ai
	C = base.B2i32(ai == ah)
	D = ah
	goto w
Z:
	P = *(*int32)(unsafe.Add(a, uint32(af)))
	if P == 0 {
		am = P
		an = O
		ao = d
		ap = h
		aq = i
		goto I
	}
	ag = P
	goto aa
x:
	if C != 0 {
		al = C
		Q = D
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, _consts[33]))
	E = bm
	goto y
z:
	aj = 0
	m.StepsLeft = b - 1
	bo = Fn8624(m, B, E, aj, aj)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		q = B
		r = E
		s = D
		t = h
		u = i
		v = 2
		goto a
	}
	ak = bo
	goto A
C:
	m.StepsLeft = b
	return Q
D:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	G = bs
	goto E
F:
	m.StepsLeft = b - 1
	Fn4019(m, j, G)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		q = j
		r = G
		s = k
		t = o
		u = p
		v = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	R = bx
	goto K
L:
	m.StepsLeft = b - 1
	Fn3992(m, R, 16797859, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		q = R
		r = an
		s = ao
		t = ap
		u = aq
		v = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1461(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, V, W, X, Y, Z, f, aa, ab, ac, ad, ae, b, g, D, v int32
	var E, af, ag, ah, ai, aj, ak, al, h, am, F, an, w, o, d, ao int32
	var G, ap, p, i, aq, H, ar, I, J, x, as, at, au, K, j, av int32
	var aw, L, N, ax, ay, az, q, e, aA, r, aB, O, aC, y, aD, aE int32
	var z, aF, aG, P, aH, aI, k, aJ, aK, Q, R, aL, S, aM, aN, A int32
	var aO, aP, T, aQ, U, B, C, aR, aS, s, t, u, aT, aU, aV, aW int32
	var aX, aY, l, aZ, a0, a1 int32
	n = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	b = l0
	g = l1
	D = n
	v = n
	E = n
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	h = n
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	o = D
	d = E
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	p = o
	i = v
k:
	aq = m.G1
	H = 0
	if i&base.B2i32(aq == H) == H {
		goto l
	}
	j = p
m:
	av = m.G1
	if av == 0 {
		goto n
	}
	L = j
	N = i
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	q = L
	e = N
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	r = q
s:
	aB = m.G1
	if r != 0 {
		goto t
	}
	O = 1
u:
	if O != 0 {
		goto v
	}
w:
	aE = m.G1
	if aE == 0 {
		goto x
	}
	k = r
y:
	aJ = m.G1
	aK = m.G1
	if aK != 0 {
		goto z
	}
	Q = base.B2i32(4 < uint32(k))
A:
	if Q != 0 {
		goto B
	}
	R = 1
C:
	if R != 0 {
		goto D
	}
E:
	aN = m.G1
	if aN == 0 {
		goto F
	}
	U = k
G:
	B = U
	C = e
b:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
c:
	m.StepsLeft = c
	return
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = aa
	g = ab
	D = ac
	v = ae
	E = ad
	goto e
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = u
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = t
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = c
	return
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
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F&32768 == 0 {
		goto I
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+28)))
	w = an
J:
	o = base.B2i32(15 < uint32(w))
	d = w
	goto i
I:
	w = int32(uint32(F)>>16) & 15
	goto J
j:
	if o != 0 {
		L = o
		N = v
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = G
	i = base.B2i32(G != ap)
	goto k
l:
	ar = m.G1
	I = 0
	if base.B2i32(ar == I)|base.B2i32(h == I) != 0 {
		goto K
	}
L:
	at = m.G1
	if at != 0 {
		goto M
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = au
N:
	j = K
	goto m
K:
	J = 0
	x = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, J, x, x)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == x {
		s = p
		t = i
		u = J
		goto a
	}
	goto L
M:
	K = p
	goto N
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 1
	aw = d | 128
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aw)
	B = j
	C = i
	goto b
p:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = ay - az
	e = base.B2i32(65535 < uint32(d))
	goto q
r:
	if e != 0 {
		k = q
		goto y
	}
	r = base.B2i32(2 < uint32(q))
	goto s
t:
	O = aB
	goto u
v:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 1) != 0 {
		goto O
	}
P:
	goto w
O:
	y = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 3, y)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == y {
		s = r
		t = e
		u = y
		goto a
	}
	goto P
x:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 1
	aF = 222
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = 8
	aH = (d<<(uint(P)%32) | int32(uint32(d)>>(uint(P)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI + 2
	B = z
	C = e
	goto b
z:
	Q = k
	goto A
B:
	R = aJ
	goto C
D:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(h == 2) != 0 {
		goto Q
	}
R:
	goto E
Q:
	S = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 5, S)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == S {
		s = k
		t = e
		u = 2
		goto a
	}
	goto R
F:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 1
	aO = 223
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = 16711935
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.I32_rotr(d, int32(24))&T | base.I32_rotr(d&T, int32(8))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ + 4
	U = A
	goto G
H:
	m.StepsLeft = c - 1
	Fn4733(m, g, 985, b)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		s = B
		t = C
		u = 3
		goto a
	}
	goto c
	goto c
}
func Fn1476(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ay, az, aA, aB, aC, z, aD, aE, aF, aG, e, ab, r, s, aH int32
	var aI, aJ, aK, aL, aM, aN, h, aO, o, aP, aQ, ac, ad, t, J, g int32
	var aR, A, K, L, aS, ae, aT, aU, N, aV, af, O, P, ag, f, B int32
	var p, aW, aX, u, aY, aZ, ah, a0, a1, Q, a2, a3, a4, a5, a6, R int32
	var a7, a8, a9, c, ai, aj, ba, bb, bc, bd, be, bf, bg, ak, bh, bi int32
	var al, S, C, bj, bk, bl, am, bm, bn, D, T, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, U, bx, by, bz, bA, bB, E, bC, bD, bE, F, bF int32
	var V, bG, bH, bI, bJ, bK, W, bL, bM, bN, d, an, ao, bO, bP, bQ int32
	var bR, bS, bT, bU, ap, bV, bW, aq, X, G, bX, bY, bZ, ar, b0, b1 int32
	var H, Y, b2, b3, b4, b5, b6, b7, b8, b9, ca, Z, cb, cc, cd, ce int32
	var cf, q, v, w, x, cg, ch, ci, as, at, au, av, cj, ck, aa, cl int32
	var cm, cn, i, j, k, l, n, co, cp, cq, cr, cs, ct, I, cu, cv int32
	var cw int32
	var aw, ax int64
	_ = aZ
	y = 0
	ay = m.G1
	if ay == 2 {
		goto e
	}
	e = l0
	ab = y
	r = y
	s = y
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	h = y
h:
	aO = m.G1
	if aO != 0 {
		goto i
	}
	o = base.B2i32(e == 0)
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	t = o
	J = r
	g = s
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	L = J
n:
	aS = m.G1
	ae = 0
	if base.B2i32(aS == ae)|base.B2i32(h == ae) != 0 {
		goto o
	}
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	N = L
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	f = e
	B = t
	p = N
t:
	aW = m.G1
	if aW == 0 {
		goto u
	}
	u = B
v:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	E = u
B:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	F = p
D:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(h == 4) != 0 {
		goto E
	}
F:
	cf = m.G1
	if cf == 0 {
		goto G
	}
	q = f
	v = E
	w = F
	x = g
b:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 5) != 0 {
		goto H
	}
I:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	as = q
	at = v
	au = w
	av = x
K:
	cj = m.G1
	if cj == 0 {
		goto L
	}
	aa = as
M:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 6) != 0 {
		goto N
	}
O:
	cn = m.G1
	if cn == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	aE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	e = aD
	ab = aE
	r = aG
	s = aF
	goto f
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = n
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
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
	h = aN
	goto h
i:
	o = ab
	goto j
k:
	if o != 0 {
		q = e
		v = o
		w = r
		x = s
		goto b
	}
	if e&3 != 0 {
		q = e
		v = o
		w = r
		x = s
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aQ&31 != 12 {
		q = e
		v = o
		w = r
		x = s
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = ac & -2
	t = ad
	J = ad
	g = ac
	goto l
m:
	A = J
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17923796 {
		N = A
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if K != 0 {
		A = K
		goto Q
	}
	L = K
	goto n
o:
	m.StepsLeft = b - 1
	Fn4018(m, t, 17923796)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		i = e
		j = t
		k = L
		l = g
		n = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	af = e + 20
	if g&1 == 0 {
		goto R
	}
	P = af
S:
	ag = *(*int32)(unsafe.Add(a, uint32(P)+52))
	f = P
	B = base.B2i32(ag == 2)
	p = ag
	goto t
R:
	O = *(*int32)(unsafe.Add(a, uint32(af)))
	if O == 0 {
		as = O
		at = t
		au = N
		av = g
		goto K
	}
	P = O
	goto S
u:
	if B != 0 {
		E = B
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+60))
	u = aX
	goto v
w:
	m.StepsLeft = b - 1
	aZ = Fn1426(m, f, p, u)
	a = m.M
	b = m.StepsLeft
	ah = 1
	a0 = m.G1
	if a0 == ah {
		i = f
		j = u
		k = p
		l = g
		n = ah
		goto a
	}
	goto x
y:
	Q = 0
	a2 = m.G1
	if a2 == 2 {
		goto T
	}
	c = f
	ai = Q
	aj = Q
U:
	ba = m.G1
	if ba == 2 {
		goto V
	}
	ak = Q
W:
	bh = m.G1
	if bh == 0 {
		goto X
	}
	al = ai
	S = aj
Y:
	C = al
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto aa
	}
ab:
	bl = m.G1
	am = 0
	if base.B2i32(bl == am)|base.B2i32(ak == am) != 0 {
		goto ac
	}
ad:
	bn = m.G1
	if bn == 0 {
		goto ae
	}
af:
	bq = m.G1
	if bq == 0 {
		goto ag
	}
c:
	bA = m.G1
	if bA == 1 {
		i = f
		j = u
		k = p
		l = g
		n = 2
		goto a
	}
	goto z
T:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	a8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c = a7
	ai = a8
	aj = a9
	goto U
ah:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(U))) = c
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	goto c
V:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ak = bg
	goto W
X:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+32))
	al = bi
	S = c + 8
	goto Y
aa:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bk == C+8 {
		goto ai
	}
aj:
	goto ab
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto aj
ac:
	m.StepsLeft = b - 1
	Fn1415(m, C)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto ah
	}
	goto ad
ae:
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if D == S {
		goto af
	}
	T = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	C = T
	goto Z
ag:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aw
	goto c
A:
	m.StepsLeft = b
	return 2
C:
	m.StepsLeft = b - 1
	bD = Fn1428(m, f)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		i = f
		j = E
		k = p
		l = g
		n = 3
		goto a
	}
	F = bD
	goto D
E:
	V = 0
	bG = m.G1
	if bG == 2 {
		goto ak
	}
	d = f
	an = V
	ao = V
al:
	bO = m.G1
	if bO == 2 {
		goto am
	}
	ap = V
an:
	bV = m.G1
	if bV == 0 {
		goto ao
	}
	aq = an
	X = ao
ap:
	G = aq
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = m.G1
	if bX == 0 {
		goto ar
	}
as:
	bZ = m.G1
	ar = 0
	if base.B2i32(bZ == ar)|base.B2i32(ap == ar) != 0 {
		goto at
	}
au:
	b1 = m.G1
	if b1 == 0 {
		goto av
	}
aw:
	b4 = m.G1
	if b4 == 0 {
		goto ax
	}
d:
	ce = m.G1
	if ce == 1 {
		i = f
		j = E
		k = F
		l = g
		n = 4
		goto a
	}
	goto F
ak:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(W)))
	bM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(W)+8))
	d = bL
	an = bM
	ao = bN
	goto al
ay:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = d
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 12
	goto d
am:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ap = bU
	goto an
ao:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aq = bW
	X = d + 8
	goto ap
ar:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if bY == G+8 {
		goto az
	}
aA:
	goto as
az:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	goto aA
at:
	m.StepsLeft = b - 1
	Fn1415(m, G)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ay
	}
	goto au
av:
	H = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if H == X {
		goto aw
	}
	Y = *(*int32)(unsafe.Add(a, uint32(H)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Y
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	G = Y
	goto aq
ax:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ax
	goto d
G:
	m.StepsLeft = b
	return F
H:
	m.StepsLeft = b - 1
	Fn4019(m, q, 16828697)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		i = q
		j = v
		k = w
		l = x
		n = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = ck
	goto M
N:
	m.StepsLeft = b - 1
	Fn3992(m, aa, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		i = aa
		j = at
		k = au
		l = av
		n = 6
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1640(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aD, aE, aF, aG, aH, G, aI, aJ, aK, c, o, X, aL, aM, aN int32
	var aO, aP, aQ, aR, d, aS, l, aT, aU, Y, Z, aa, e, f, aV, H int32
	var ab, aW, ac, aX, aY, aZ, ad, a0, t, a1, a2, u, a3, v, ae, w int32
	var a4, I, a5, a6, a7, a8, a9, J, ba, bb, bc, p, af, ag, bd, be int32
	var bf, bg, bh, bi, bj, ah, bk, ai, bl, x, y, bm, aj, K, bn, bo int32
	var g, bp, L, ak, bq, al, am, br, bs, bt, bu, bv, bw, N, bx, by int32
	var bz, an, ao, bA, O, bB, n, q, r, bC, bD, bE, P, z, A, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, B, bN, bO, bP, bQ, bR, bS, bT, Q int32
	var bU, ap, bV, bW, C, bX, bY, aq, bZ, ar, b0, as, at, b1, b2, b3 int32
	var b4, b5, au, b6, b7, b8, b9, ca, av, cb, D, cc, cd, ce, R, S int32
	var T, cf, cg, ch, ci, cj, ck, cl, cm, E, cn, co, cp, cq, cr, cs int32
	var ct, U, cu, aw, cv, cw, F, cx, cy, ax, cz, ay, cA, az, aA, cB int32
	var cC, cD, cE, cF, aB, cG, cH, cI, cJ, cK, aC, cL, V, cM, cN, cO int32
	var h, i, j, k, cP, cQ, cR, cS, cT, cU, W, cV, cW, cX int32
	s = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	c = l0
	o = s
	X = s
i:
	aL = m.G1
	if aL == 2 {
		goto j
	}
	d = s
k:
	aS = m.G1
	if aS != 0 {
		goto l
	}
	l = base.B2i32(c == 0)
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	aa = s
	e = o
	f = l
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
q:
	aW = m.G1
	ac = 0
	if base.B2i32(aW == ac)|base.B2i32(d == ac) != 0 {
		goto r
	}
s:
	aY = m.G1
	if aY == 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	w = c
w:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	O = w
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	n = O
	q = e
	r = f
b:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	P = n
	z = q
	A = r
D:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	D = P
F:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	R = D
	S = z
	T = A
J:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
	V = R
L:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(d == 6) != 0 {
		goto M
	}
N:
	cO = m.G1
	if cO == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c = aI
	o = aK
	X = aJ
	goto i
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = k
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(W))) = h
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = i
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
	m.StepsLeft = b
	return 0
j:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	d = aR
	goto k
l:
	l = X
	goto m
n:
	if l != 0 {
		n = c
		q = o
		r = l
		goto b
	}
	if c&3 != 0 {
		n = c
		q = o
		r = l
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 12 {
		n = c
		q = o
		r = l
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y & -2
	aa = Z
	e = Y
	f = Z
	goto o
p:
	H = aa
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 17924184 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if ab != 0 {
		H = ab
		goto P
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn4018(m, f, 17924184)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		h = c
		i = e
		j = f
		k = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ad = c + 20
	if e&1 == 0 {
		goto Q
	}
	t = ad
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+52)))
	if a2&2 != 0 {
		P = t
		z = e
		A = f
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		R = u
		S = e
		T = f
		goto J
	}
	if u == 0 {
		goto S
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+144)))
	v = a3
T:
	if 0 <= v+1073741824 {
		goto U
	}
	w = v
	goto w
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	t = a0
	goto R
S:
	v = 0
	goto T
U:
	ae = 1
	m.StepsLeft = b
	return v<<(uint(ae)%32) | ae
x:
	I = 0
	a5 = m.G1
	if a5 == 2 {
		goto V
	}
	p = w
	af = I
	ag = I
W:
	bd = m.G1
	if bd == 2 {
		goto X
	}
	ah = I
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	x = af
	y = ag
aa:
	bm = m.G1
	aj = 0
	if base.B2i32(bm == aj)|base.B2i32(ah == aj) != 0 {
		goto ab
	}
	g = x
ac:
	bp = m.G1
	if bp == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = 1
	bA = m.G1
	if bA == ao {
		h = w
		i = e
		j = f
		k = ao
		goto a
	}
	O = an
	goto y
V:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+8))
	p = ba
	af = bb
	ag = bc
	goto W
ae:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(N))) = p
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = y
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	an = 0
	goto c
X:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ah = bj
	goto Y
Z:
	ai = p >> 31
	bl = *(*int32)(unsafe.Add(a, _consts[22]))
	x = bl
	y = ai ^ p - ai
	goto aa
ab:
	K = 1
	m.StepsLeft = b - 1
	bn = Fn3251(m, x, K, K)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == K {
		goto ae
	}
	g = bn
	goto ac
ad:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L&16384 != 0 {
		goto af
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = y
	al = L
	am = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = am
	if p < 0 {
		goto ah
	}
ai:
	an = g
	goto c
af:
	ak = L&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	al = ak
	am = y
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(g))) = al & -8193
	goto ai
z:
	m.StepsLeft = b
	return O
A:
	m.StepsLeft = b - 1
	Fn4019(m, n, 16793025)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		h = n
		i = q
		j = r
		k = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bG = m.G1
	if bG == 2 {
		goto aj
	}
	B = 16839122
ak:
	bN = m.G1
	if bN == 2 {
		goto al
	}
	Q = 0
am:
	bU = m.G1
	ap = 0
	if base.B2i32(bU == ap)|base.B2i32(Q == ap) != 0 {
		goto an
	}
	C = B
ao:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(Q == 1) != 0 {
		goto ap
	}
	ar = C
aq:
	b0 = m.G1
	if b0 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		h = P
		i = z
		j = A
		k = 3
		goto a
	}
	D = av
	goto F
aj:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	B = bM
	goto ak
e:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = at
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + au
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = as
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + au
	av = 0
	goto d
al:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	Q = bT
	goto am
an:
	m.StepsLeft = b - 1
	bV = Fn7546(m, B)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		as = B
		at = 0
		goto e
	}
	C = bV
	goto ao
ap:
	m.StepsLeft = b - 1
	bY = Fn8434(m, C)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bZ = m.G1
	if bZ == aq {
		as = C
		at = aq
		goto e
	}
	ar = bY
	goto aq
ar:
	av = ar
	goto d
G:
	m.StepsLeft = b - 1
	Fn3992(m, D, 16873559, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		h = D
		i = z
		j = A
		k = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cg = m.G1
	if cg == 2 {
		goto as
	}
	E = 16839122
at:
	cn = m.G1
	if cn == 2 {
		goto au
	}
	U = 0
av:
	cu = m.G1
	aw = 0
	if base.B2i32(cu == aw)|base.B2i32(U == aw) != 0 {
		goto aw
	}
	F = E
ax:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(U == 1) != 0 {
		goto ay
	}
	ay = F
az:
	cA = m.G1
	if cA == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cL = m.G1
	if cL == 1 {
		h = R
		i = S
		j = T
		k = 5
		goto a
	}
	V = aC
	goto L
as:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	E = cm
	goto at
g:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aA
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + aB
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = az
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + aB
	aC = 0
	goto f
au:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	U = ct
	goto av
aw:
	m.StepsLeft = b - 1
	cv = Fn7546(m, E)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		az = E
		aA = 0
		goto g
	}
	F = cv
	goto ax
ay:
	m.StepsLeft = b - 1
	cy = Fn8434(m, F)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cz = m.G1
	if cz == ax {
		az = F
		aA = ax
		goto g
	}
	ay = cy
	goto az
aA:
	aC = ay
	goto f
M:
	m.StepsLeft = b - 1
	Fn3992(m, V, 16792079, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		h = V
		i = S
		j = T
		k = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1643(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aD, aE, aF, aG, aH, G, aI, aJ, aK, c, o, X, aL, aM, aN int32
	var aO, aP, aQ, aR, d, aS, l, aT, aU, Y, Z, aa, e, f, aV, H int32
	var ab, aW, ac, aX, aY, aZ, ad, a0, t, a1, a2, u, a3, v, ae, w int32
	var a4, I, a5, a6, a7, a8, a9, J, ba, bb, bc, p, af, ag, bd, be int32
	var bf, bg, bh, bi, bj, ah, bk, ai, bl, x, y, bm, aj, K, bn, bo int32
	var g, bp, L, ak, bq, al, am, br, bs, bt, bu, bv, bw, N, bx, by int32
	var bz, an, ao, bA, O, bB, n, q, r, bC, bD, bE, P, z, A, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, B, bN, bO, bP, bQ, bR, bS, bT, Q int32
	var bU, ap, bV, bW, C, bX, bY, aq, bZ, ar, b0, as, at, b1, b2, b3 int32
	var b4, b5, au, b6, b7, b8, b9, ca, av, cb, D, cc, cd, ce, R, S int32
	var T, cf, cg, ch, ci, cj, ck, cl, cm, E, cn, co, cp, cq, cr, cs int32
	var ct, U, cu, aw, cv, cw, F, cx, cy, ax, cz, ay, cA, az, aA, cB int32
	var cC, cD, cE, cF, aB, cG, cH, cI, cJ, cK, aC, cL, V, cM, cN, cO int32
	var h, i, j, k, cP, cQ, cR, cS, cT, cU, W, cV, cW, cX int32
	s = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	c = l0
	o = s
	X = s
i:
	aL = m.G1
	if aL == 2 {
		goto j
	}
	d = s
k:
	aS = m.G1
	if aS != 0 {
		goto l
	}
	l = base.B2i32(c == 0)
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	aa = s
	e = o
	f = l
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
q:
	aW = m.G1
	ac = 0
	if base.B2i32(aW == ac)|base.B2i32(d == ac) != 0 {
		goto r
	}
s:
	aY = m.G1
	if aY == 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	w = c
w:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	O = w
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	n = O
	q = e
	r = f
b:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	P = n
	z = q
	A = r
D:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	D = P
F:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	R = D
	S = z
	T = A
J:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
	V = R
L:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(d == 6) != 0 {
		goto M
	}
N:
	cO = m.G1
	if cO == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c = aI
	o = aK
	X = aJ
	goto i
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = k
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(W))) = h
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = i
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
	m.StepsLeft = b
	return 0
j:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	d = aR
	goto k
l:
	l = X
	goto m
n:
	if l != 0 {
		n = c
		q = o
		r = l
		goto b
	}
	if c&3 != 0 {
		n = c
		q = o
		r = l
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 12 {
		n = c
		q = o
		r = l
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y & -2
	aa = Z
	e = Y
	f = Z
	goto o
p:
	H = aa
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 17924184 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if ab != 0 {
		H = ab
		goto P
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn4018(m, f, 17924184)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		h = c
		i = e
		j = f
		k = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ad = c + 20
	if e&1 == 0 {
		goto Q
	}
	t = ad
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+52)))
	if a2&2 != 0 {
		P = t
		z = e
		A = f
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		R = u
		S = e
		T = f
		goto J
	}
	if u == 0 {
		goto S
	}
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(u)+16)))
	v = a3
T:
	if 0 <= v+1073741824 {
		goto U
	}
	w = v
	goto w
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	t = a0
	goto R
S:
	v = 0
	goto T
U:
	ae = 1
	m.StepsLeft = b
	return v<<(uint(ae)%32) | ae
x:
	I = 0
	a5 = m.G1
	if a5 == 2 {
		goto V
	}
	p = w
	af = I
	ag = I
W:
	bd = m.G1
	if bd == 2 {
		goto X
	}
	ah = I
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	x = af
	y = ag
aa:
	bm = m.G1
	aj = 0
	if base.B2i32(bm == aj)|base.B2i32(ah == aj) != 0 {
		goto ab
	}
	g = x
ac:
	bp = m.G1
	if bp == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = 1
	bA = m.G1
	if bA == ao {
		h = w
		i = e
		j = f
		k = ao
		goto a
	}
	O = an
	goto y
V:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+8))
	p = ba
	af = bb
	ag = bc
	goto W
ae:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(N))) = p
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = y
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	an = 0
	goto c
X:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ah = bj
	goto Y
Z:
	ai = p >> 31
	bl = *(*int32)(unsafe.Add(a, _consts[22]))
	x = bl
	y = ai ^ p - ai
	goto aa
ab:
	K = 1
	m.StepsLeft = b - 1
	bn = Fn3251(m, x, K, K)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == K {
		goto ae
	}
	g = bn
	goto ac
ad:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L&16384 != 0 {
		goto af
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = y
	al = L
	am = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = am
	if p < 0 {
		goto ah
	}
ai:
	an = g
	goto c
af:
	ak = L&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	al = ak
	am = y
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(g))) = al & -8193
	goto ai
z:
	m.StepsLeft = b
	return O
A:
	m.StepsLeft = b - 1
	Fn4019(m, n, 16793025)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		h = n
		i = q
		j = r
		k = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bG = m.G1
	if bG == 2 {
		goto aj
	}
	B = 16839122
ak:
	bN = m.G1
	if bN == 2 {
		goto al
	}
	Q = 0
am:
	bU = m.G1
	ap = 0
	if base.B2i32(bU == ap)|base.B2i32(Q == ap) != 0 {
		goto an
	}
	C = B
ao:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(Q == 1) != 0 {
		goto ap
	}
	ar = C
aq:
	b0 = m.G1
	if b0 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		h = P
		i = z
		j = A
		k = 3
		goto a
	}
	D = av
	goto F
aj:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	B = bM
	goto ak
e:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = at
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + au
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = as
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + au
	av = 0
	goto d
al:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	Q = bT
	goto am
an:
	m.StepsLeft = b - 1
	bV = Fn7546(m, B)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		as = B
		at = 0
		goto e
	}
	C = bV
	goto ao
ap:
	m.StepsLeft = b - 1
	bY = Fn8434(m, C)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bZ = m.G1
	if bZ == aq {
		as = C
		at = aq
		goto e
	}
	ar = bY
	goto aq
ar:
	av = ar
	goto d
G:
	m.StepsLeft = b - 1
	Fn3992(m, D, 16873559, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		h = D
		i = z
		j = A
		k = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cg = m.G1
	if cg == 2 {
		goto as
	}
	E = 16839122
at:
	cn = m.G1
	if cn == 2 {
		goto au
	}
	U = 0
av:
	cu = m.G1
	aw = 0
	if base.B2i32(cu == aw)|base.B2i32(U == aw) != 0 {
		goto aw
	}
	F = E
ax:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(U == 1) != 0 {
		goto ay
	}
	ay = F
az:
	cA = m.G1
	if cA == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cL = m.G1
	if cL == 1 {
		h = R
		i = S
		j = T
		k = 5
		goto a
	}
	V = aC
	goto L
as:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	E = cm
	goto at
g:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aA
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + aB
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = az
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + aB
	aC = 0
	goto f
au:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	U = ct
	goto av
aw:
	m.StepsLeft = b - 1
	cv = Fn7546(m, E)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		az = E
		aA = 0
		goto g
	}
	F = cv
	goto ax
ay:
	m.StepsLeft = b - 1
	cy = Fn8434(m, F)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cz = m.G1
	if cz == ax {
		az = F
		aA = ax
		goto g
	}
	ay = cy
	goto az
aA:
	aC = ay
	goto f
M:
	m.StepsLeft = b - 1
	Fn3992(m, V, 16792079, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		h = V
		i = S
		j = T
		k = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1788(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, G, H, I, J, K, i, L, N, O, P, e, y, s, t, Q int32
	var R, S, T, U, V, W, f, X, Y, j, Z, z, u, aa, A, ab int32
	var ac, ad, v, ae, af, B, d, b, g, ag, ah, ai, aj, ak, al, am int32
	var an, C, ao, ap, aq, ar, k, as, at, l, au, av, aw, w, ax, ay int32
	var az, aA, aB, D, E, F, aC, aD, x, aE, aF, aG, aH, n, o, p int32
	var q, aI, aJ, aK, aL, aM, aN, r, aO, aP, aQ int32
	_, _ = ay, aA
	h = 0
	G = m.G1
	if G == 2 {
		goto e
	}
	e = l0
	y = h
	s = h
	t = h
f:
	Q = m.G1
	if Q == 2 {
		goto g
	}
	f = h
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	j = y
j:
	Z = m.G1
	if j != 0 {
		goto k
	}
	z = 1
l:
	u = 0
	aa = m.G1
	if base.B2i32(aa == u)|base.B2i32(f == u) != 0 {
		goto m
	}
	A = u
n:
	if A != 0 {
		goto o
	}
p:
	ac = m.G1
	if ac == 0 {
		goto q
	}
	v = j
r:
	ae = m.G1
	if ae == 0 {
		goto s
	}
	d = v
	b = s
	g = t
t:
	ag = m.G1
	if ag == 0 {
		goto u
	}
v:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	ap = m.G1
	if ap == 0 {
		goto a
	}
c:
	aq = m.G1
	if aq == 0 {
		goto y
	}
	k = d
z:
	as = m.G1
	if as == 0 {
		goto A
	}
	l = k
B:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	w = l
D:
	ax = m.G1
	if ax == 0 {
		goto E
	}
	E = w
F:
	F = E
G:
	aC = m.G1
	if aC == 0 {
		goto H
	}
	x = F
I:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
a:
	aG = m.G1
	if aG == 0 {
		goto K
	}
d:
	aH = m.G1
	if aH == 0 {
		goto L
	}
M:
	m.StepsLeft = c
	return
e:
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
	e = L
	y = P
	s = N
	t = O
	goto f
b:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = q
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
	m.StepsLeft = c
	return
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
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	j = base.B2i32(Y&144 == 0)
	goto j
k:
	z = Z
	goto l
m:
	A = z
	goto n
o:
	m.StepsLeft = c - 1
	Fn1729(m, e)
	a = m.M
	c = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		n = j
		o = s
		p = t
		q = 0
		goto b
	}
	goto p
q:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+24))
	v = base.B2i32(ad == 0)
	goto r
s:
	if v != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+32))
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = B
	b = af
	g = base.B2i32(B == 0)
	goto t
u:
	if g != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ah) <= uint32(b) {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(ai) <= uint32(b) {
		goto O
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(ak)) {
		al = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = al
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		goto a
	}
N:
	am = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if am == 0 {
		goto c
	}
	goto v
O:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	goto a
w:
	m.StepsLeft = c - 1
	Fn1662(m, d, b)
	a = m.M
	c = m.StepsLeft
	C = 1
	ao = m.G1
	if ao == C {
		n = d
		o = b
		p = g
		q = C
		goto b
	}
	goto x
y:
	if b == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[34]))
	k = base.B2i32(ar == 0)
	goto z
A:
	if k != 0 {
		F = k
		goto G
	}
	at = *(*int32)(unsafe.Add(a, _consts[35]))
	l = at
	goto B
C:
	m.StepsLeft = c - 1
	av = m.T0[l].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		n = l
		o = b
		p = g
		q = 2
		goto b
	}
	w = av
	goto D
E:
	ay = 18698216
	az = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = az - w
	aA = 18698252
	aB = *(*int32)(unsafe.Add(a, _consts[37]))
	D = aB - 1
	*(*int32)(unsafe.Add(a, _consts[37])) = D
	E = D
	goto F
H:
	aD = *(*int32)(unsafe.Add(a, _consts[38]))
	x = aD
	goto I
J:
	m.StepsLeft = c - 1
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		n = x
		o = b
		p = g
		q = 3
		goto b
	}
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto M
}
func Fn1872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ah, ai, aj, ak, al, d, am, an, ao, ap, aq, ar, as, c, k int32
	var l, C, D, s, E, at, au, av, aw, ax, ay, az, F, aA, G, H int32
	var I, J, aB, K, L, aC, aD, N, aE, O, P, Q, aF, t, R, S int32
	var aG, T, U, g, n, aH, aI, o, V, W, X, Y, Z, aa, u, p int32
	var ab, h, ac, aJ, aK, ad, aL, v, q, aM, r, aN, w, i, aO, aP int32
	var x, ae, y, z, aQ, af, aR, aS, aT, aU, ag, j, A, aV, B, aW int32
	var aX, aY, aZ, a0, a1, a2, e, a3, a4, a5 int32
	f = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	c = l0
	k = l1
	l = l2
	C = f
	D = f
	s = f
	E = f
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	F = f
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	t = k
	R = D
	S = s
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	Z = t
	aa = R
	u = S
l:
	p = Z
	ab = C
	h = aa
	ac = E
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
	v = ab
	q = ac
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	y = p
	z = q
q:
	aQ = m.G1
	af = 0
	if base.B2i32(aQ == af)|base.B2i32(F == af) != 0 {
		goto r
	}
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	ag = y
u:
	j = ag
	A = z
b:
	aV = m.G1
	if aV == 0 {
		goto v
	}
a:
	m.StepsLeft = b
	return
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 28
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = am
	k = an
	l = ao
	C = as
	D = ap
	s = aq
	E = ar
	goto f
w:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 28
	m.StepsLeft = b
	return
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	F = az
	goto h
i:
	G = 0
	H = base.B2i32(k < G)
	if H == G {
		goto x
	}
	P = H
	Q = s
y:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	t = aF
	R = P
	S = Q
	goto j
x:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I+k<<4)+12))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(J)+78)))
	K = 8
	L = aB | K
	*(*uint16)(unsafe.Add(a, uint32(J)+78)) = uint16(L)
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD & -17
	N = *(*int32)(unsafe.Add(a, uint32(I)+28))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(N)+78)))
	O = aE | K
	*(*uint16)(unsafe.Add(a, uint32(N)+78)) = uint16(O)
	P = O
	Q = L
	goto y
k:
	if t != 0 {
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U != 0 {
		goto z
	}
	W = T
A:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Y <= X {
		goto a
	}
	Z = Y
	aa = 0
	u = W
	goto l
z:
	g = U
	n = T
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == l {
		o = n
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+151)))
	if aH != 2 {
		o = n
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+156))
	o = n | aI
c:
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if V != 0 {
		g = V
		n = o
		goto B
	}
	W = o
	goto A
n:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(aK+h<<4)+12))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+78)))
	v = ad
	q = base.B2i32(aL&8 == 0)
	goto o
p:
	if q != 0 {
		j = p
		A = q
		goto b
	}
	r = int32(1) << (uint(h) % 32)
	if u&r != 0 {
		goto C
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 0 {
		goto D
	}
	ae = w
E:
	y = ae
	z = r
	goto q
C:
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(aN)
	j = p
	A = r
	goto b
D:
	i = w
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == l {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)+156))
	if r&aO == 0 {
		goto d
	}
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+152)) = uint8(aP)
d:
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if x != 0 {
		i = x
		goto F
	}
	ae = x
	goto E
r:
	m.StepsLeft = b - 1
	Fn1759(m, v)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto w
	}
	goto s
t:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aT & -17
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = aU
	goto u
v:
	B = h + 1
	aW = base.B2i32(B < j)
	if B < j {
		p = j
		ab = aW
		h = B
		ac = A
		goto m
	}
	goto a
	goto a
}
func Fn1884(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aj, ak, al, am, an, f, ao, ap, aq, ar, as, at, c, x, J int32
	var k, l, K, au, av, aw, ax, ay, az, aA, L, aB, d, aC, y, N int32
	var O, z, n, P, o, aD, aE, aF, Q, A, p, aG, aH, aI, R, q int32
	var h, aJ, B, C, i, aK, S, T, aL, U, j, r, s, V, W, X int32
	var Y, D, Z, aa, ab, aM, ac, ad, ae, t, af, E, F, aN, aO, ag int32
	var G, u, aP, aQ, aR, aS, aT, aU, H, v, aV, ah, aW, aX, aY, ai int32
	var w, aZ, I, a0, a1, a2, a3, a4, a5, a6, a7, g, a8, a9, ba int32
	e = 0
	aj = m.G1
	if aj == 2 {
		goto c
	}
	c = l0
	x = e
	J = e
	k = e
	l = e
	K = e
d:
	au = m.G1
	if au == 2 {
		goto e
	}
	L = e
f:
	aB = m.G1
	if aB == 0 {
		goto g
	}
	Y = x
	D = J
	Z = k
	aa = l
	ab = K
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	ac = D
	ad = aa
j:
	ae = Y
	t = ac
	af = Z
	E = ad
	F = ab
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if aN == 0 {
		goto l
	}
	G = ae
	u = af
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	H = G
	v = F
o:
	aV = m.G1
	ah = 0
	if base.B2i32(aV == ah)|base.B2i32(L == ah) != 0 {
		goto p
	}
q:
	aX = m.G1
	if aX == 0 {
		goto r
	}
	ai = v
s:
	w = ai
t:
	aZ = m.G1
	if aZ == 0 {
		goto u
	}
b:
	a1 = m.G1
	if a1 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 24
	an = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c = ao
	x = ap
	J = aq
	k = at
	l = ar
	K = as
	goto d
w:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 24
	m.StepsLeft = b
	return 0
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	L = aA
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	if aC == 0 {
		goto x
	}
	V = x
	W = k
	X = l
y:
	Y = V
	D = base.B2i32(d <= 0)
	Z = W
	aa = X
	ab = d
	goto h
x:
	y = 1
	if d <= 0 {
		j = y
		r = k
		s = l
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = 0
	if d != 1 {
		goto z
	}
	B = y
	C = O
A:
	i = *(*int32)(unsafe.Add(a, uint32(N+C<<4)+4))
	aK = base.B2i32(i == 0)
	if i == 0 {
		j = B
		r = C
		s = aK
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = T
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if aL != 0 {
		goto B
	}
	U = B
C:
	j = U
	r = T
	s = S
a:
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(j)
	V = j
	W = r
	X = s
	goto y
z:
	z = y
	n = N + 20
	P = O
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if o != 0 {
		goto E
	}
	A = z
F:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p != 0 {
		goto G
	}
	q = A
H:
	h = P + 2
	aJ = base.B2i32(d&2147483646 != h)
	if d&2147483646 != h {
		z = q
		n = n + 32
		P = h
		goto D
	}
	if d&1 == 0 {
		j = q
		r = h
		s = aJ
		goto a
	}
	B = q
	C = h
	goto A
E:
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aF != 0 {
		goto I
	}
	Q = z
J:
	A = Q
	goto F
I:
	Q = 0
	goto J
G:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aI != 0 {
		goto K
	}
	R = A
L:
	q = R
	goto H
K:
	R = 0
	goto L
B:
	U = 0
	goto C
i:
	if D != 0 {
		goto b
	}
	ac = 4
	ad = 0
	goto j
l:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(aO+t)))
	G = ag
	u = base.B2i32(ag == 0)
	goto m
n:
	if u != 0 {
		w = F
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[39]))
	aR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+228))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+52))
	H = aU
	v = aQ
	goto o
p:
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto w
	}
	goto q
r:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = aY
	goto s
u:
	I = E + 1
	a0 = base.B2i32(I < w)
	if I < w {
		ae = a0
		t = t + 16
		af = u
		E = I
		F = w
		goto k
	}
	goto b
v:
	m.StepsLeft = b
	return 0
}
func Fn2220(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, T, U, V, W, X, i, Y, Z, aa, ab, c, A, w, x, ac int32
	var ad, ae, af, ag, ah, ai, e, aj, ak, j, al, B, C, f, k, D int32
	var am, an, l, ao, E, ap, aq, F, n, G, H, I, J, K, L, N int32
	var o, ar, O, d, g, as, at, au, av, aw, ax, ay, az, P, aA, aB int32
	var aC, aD, p, aE, aF, q, aG, aH, aI, y, aJ, aK, aL, aM, aN, Q int32
	var R, S, aO, aP, z, aQ, aR, r, s, t, u, aS, aT, aU, aV, aW int32
	var aX, v, aY, aZ, a0 int32
	_, _ = aK, aM
	h = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	c = l0
	A = h
	w = h
	x = h
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	e = h
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	j = A
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	B = j
	C = w
k:
	f = B
	k = C
	D = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = m.G1
	if am == 0 {
		goto m
	}
	l = D
n:
	ao = m.G1
	E = 0
	if base.B2i32(ao == E)|base.B2i32(e == E) != 0 {
		goto o
	}
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	I = f
	J = k
	K = l
r:
	L = I
	N = J
	o = K
s:
	ar = m.G1
	if ar == 0 {
		goto t
	}
	d = L
	g = N
u:
	as = m.G1
	if as == 0 {
		goto v
	}
w:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
b:
	aC = m.G1
	if aC == 0 {
		goto A
	}
	p = d
B:
	aE = m.G1
	if aE == 0 {
		goto C
	}
	q = p
D:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	y = q
F:
	aJ = m.G1
	if aJ == 0 {
		goto G
	}
	R = y
H:
	S = R
I:
	aO = m.G1
	if aO == 0 {
		goto J
	}
	z = S
K:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
c:
	m.StepsLeft = b
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = Y
	A = ab
	w = Z
	x = aa
	goto e
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = u
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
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
	e = ai
	goto g
h:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = base.B2i32(ak <= 0)
	goto i
j:
	if j != 0 {
		L = j
		N = w
		o = x
		goto s
	}
	B = c + 8
	C = 0
	goto k
m:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	l = an
	goto n
o:
	m.StepsLeft = b - 1
	Fn2221(m, l)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		r = f
		s = k
		t = l
		u = 0
		goto a
	}
	goto p
q:
	F = f + 4
	n = k + 1
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = base.B2i32(n < G)
	if n < G {
		f = F
		k = n
		D = H
		goto l
	}
	I = F
	J = n
	K = H
	goto r
t:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	d = O
	g = base.B2i32(O == 0)
	goto u
v:
	if g != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(at) <= uint32(c) {
		goto M
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(au) <= uint32(c) {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(aw)) {
		ax = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = ax
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return
	}
M:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if ay == 0 {
		goto b
	}
	goto w
N:
	av = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn1662(m, d, c)
	a = m.M
	b = m.StepsLeft
	P = 1
	aA = m.G1
	if aA == P {
		r = d
		s = g
		t = o
		u = P
		goto a
	}
	goto y
z:
	m.StepsLeft = b
	return
A:
	aD = *(*int32)(unsafe.Add(a, _consts[34]))
	p = base.B2i32(aD == 0)
	goto B
C:
	if p != 0 {
		S = p
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, _consts[35]))
	q = aF
	goto D
E:
	m.StepsLeft = b - 1
	aH = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		r = q
		s = g
		t = o
		u = 2
		goto a
	}
	y = aH
	goto F
G:
	aK = 18698216
	aL = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = aL - y
	aM = 18698252
	aN = *(*int32)(unsafe.Add(a, _consts[37]))
	Q = aN - 1
	*(*int32)(unsafe.Add(a, _consts[37])) = Q
	R = Q
	goto H
J:
	aP = *(*int32)(unsafe.Add(a, _consts[38]))
	z = aP
	goto K
L:
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		r = z
		s = g
		t = o
		u = 3
		goto a
	}
	goto c
	goto c
}
func Fn2264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, O, P, Q, R, S, f, T, U, V, W, X, Y, Z, g, i int32
	var d, x, C, D, E, aa, ab, ac, ad, ae, af, ag, j, ah, ai, F int32
	var aj, s, e, k, ak, al, am, t, an, y, z, ao, G, ap, u, aq int32
	var A, ar, as, l, at, H, au, av, aw, B, ax, I, ay, az, v, aA int32
	var c, aB, J, K, aC, L, N, aD, aE, aF, aG, w, aH, n, o, p int32
	var q, aI, aJ, aK, aL, aM, aN, h, aO, aP, aQ int32
	r = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	g = l0
	i = l1
	d = l2
	x = l3
	C = r
	D = r
	E = r
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	j = r
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	s = C
	e = D
	k = E
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
	t = s
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	z = t
n:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(j == G) != 0 {
		goto o
	}
p:
	u = z
c:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	l = u
r:
	at = m.G1
	if l != 0 {
		goto s
	}
	H = 1
t:
	if H == 0 {
		c = l
		goto d
	}
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
v:
	aw = m.G1
	if aw == 0 {
		goto w
	}
	B = l
x:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
	v = B
z:
	aA = m.G1
	if aA == 0 {
		goto A
	}
	c = v
d:
	aB = m.G1
	if aB == 0 {
		goto B
	}
	L = d
	N = e
C:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
E:
	aF = m.G1
	if aF == 0 {
		goto F
	}
G:
	w = c
b:
	aH = m.G1
	if aH == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 28
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = T
	i = Z
	d = U
	x = V
	C = W
	D = X
	E = Y
	goto f
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = q
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = k
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 28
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
	j = ag
	goto h
i:
	ai = m.G0
	F = ai - 16
	m.G0 = F
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	s = base.B2i32(i == 0)
	e = aj
	k = F
	goto j
k:
	if s != 0 {
		B = s
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+152))
	t = base.B2i32(al <= am)
	goto l
m:
	if t != 0 {
		u = t
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if y != 0 {
		u = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	z = y
	goto n
o:
	m.StepsLeft = b - 1
	Fn1724(m, g, 16917240, k)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		n = d
		o = z
		p = e
		q = 0
		goto a
	}
	goto p
q:
	A = 1
	m.StepsLeft = b - 1
	ar = Fn2261(m, e, 172, d, A)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == A {
		n = d
		o = u
		p = e
		q = A
		goto a
	}
	l = ar
	goto r
s:
	H = at
	goto t
u:
	m.StepsLeft = b - 1
	Fn1863(m, e, i)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		n = d
		o = l
		p = e
		q = 2
		goto a
	}
	goto v
w:
	w = 0
	goto b
y:
	I = 1
	m.StepsLeft = b - 1
	ay = Fn2261(m, e, 172, d, I)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == I {
		n = d
		o = B
		p = e
		q = 3
		goto a
	}
	v = ay
	goto z
A:
	if v != 0 {
		c = v
		goto d
	}
	w = 0
	goto b
B:
	J = *(*int32)(unsafe.Add(a, uint32(g)+264))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K - J
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC | 8
	L = K
	N = J
	goto C
D:
	m.StepsLeft = b - 1
	Fn2270(m, g, c)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		n = L
		o = c
		p = N
		q = 4
		goto a
	}
	goto E
F:
	if x != 1 {
		w = c
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aG | 4
	goto G
H:
	m.G0 = k + 16
	m.StepsLeft = b
	return w
}
func Fn2436(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, V, W, X, Y, Z, d, aa, ab, ac, ad, ae, af, ag, ah, b int32
	var p, q, z, A, B, C, D, ai, aj, ak, al, am, an, ao, r, ap int32
	var E, F, G, aq, ar, i, j, s, k, l, as, H, at, au, e, av int32
	var t, aw, ax, I, ay, az, u, aA, aB, J, aC, n, v, w, aD, aE int32
	var x, aF, aG, o, K, aH, aI, L, aJ, N, aK, aL, aM, aN, O, h int32
	var aO, aP, P, Q, R, S, T, aQ, aR, aS, aT, aU, aV, f, aW, aX int32
	var aY int32
	var aZ, U, y int64
	g = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	b = l0
	p = l1
	q = l2
	z = g
	A = g
	B = g
	C = g
	D = g
	U = 0
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	r = g
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	i = z
	j = A
	s = B
	k = C
	l = D
	y = U
i:
	as = m.G1
	H = 0
	if base.B2i32(as == H)|base.B2i32(r == H) != 0 {
		goto j
	}
	e = j
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	t = i
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	n = t
	v = s
	w = k
o:
	aD = m.G1
	if aD == 0 {
		goto p
	}
	o = n
	K = v
q:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	N = o
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
b:
	aM = m.G1
	if aM == 0 {
		goto u
	}
	O = e
v:
	h = O
a:
	aO = m.G1
	if aO == 0 {
		goto w
	}
x:
	m.StepsLeft = c
	return
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 40
	Z = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aa
	p = ah
	q = ab
	z = ac
	A = ad
	B = ae
	C = af
	D = ag
	U = aZ
	goto e
c:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = T
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = y
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 40
	m.StepsLeft = c
	return
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	r = ao
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	F = 25 - E
	G = F << 2
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	i = E
	j = ar
	s = G
	k = aq
	l = F
	y = base.I64_extend_i32_u(G)
	goto i
j:
	m.StepsLeft = c - 1
	at = Fn2035(m, j, k, y)
	a = m.M
	c = m.StepsLeft
	au = m.G1
	if au == 1 {
		P = i
		Q = j
		R = s
		S = k
		T = 0
		goto c
	}
	e = at
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if e != 0 {
		t = base.B2i32(-75 < i)
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	m.StepsLeft = c
	return
n:
	if t != 0 {
		h = e
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	I = 100
	ay = base.I32_div_s(ax, I)
	az = base.I32_div_u_s(l, I)
	if az <= ay {
		h = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = *(*int32)(unsafe.Add(a, uint32(u)+320))
	if aA != 0 {
		goto y
	}
z:
	J = *(*int32)(unsafe.Add(a, uint32(u)+396))
	if J == 0 {
		h = e
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = u
	v = base.B2i32(aC == 9)
	w = J
	goto o
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9
	aB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB + 1
	goto z
p:
	if v != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = aE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aF = *(*int32)(unsafe.Add(a, uint32(n)+404))
	if uint32(x) < uint32(aF) {
		h = e
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)+400))
	o = aG
	K = x
	goto q
r:
	m.StepsLeft = c - 1
	aI = m.T0[w].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	c = m.StepsLeft
	L = 1
	aJ = m.G1
	if aJ == L {
		P = o
		Q = e
		R = K
		S = w
		T = L
		goto c
	}
	N = aI
	goto s
t:
	if N == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aL + 1
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = aN
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	aP = *(*int32)(unsafe.Add(a, uint32(p)+108))
	*(*int32)(unsafe.Add(a, uint32(h+q<<2))) = aP
	goto x
}
func Fn2490(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ah, ai, aj, ak, al, e, am, an, ao, ap, aq, ar, as, d, c int32
	var D, E, s, t, u, at, au, av, aw, ax, ay, az, v, aA, aB, f int32
	var i, aC, aD, F, w, aE, aF, o, aG, j, aH, G, H, I, x, y int32
	var aI, p, J, aJ, z, aK, K, k, A, l, aL, L, aM, N, O, P int32
	var n, Q, R, B, aN, S, T, aO, U, aP, V, aQ, aR, q, r, aS int32
	var aT, W, aU, X, aV, C, Y, aW, aX, aY, Z, aa, ab, ac, ad, ae int32
	var af, ag, aZ, a0, a1, a2, a3, a4, g, a5, a6, a7 int32
	h = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	d = l0
	c = l1
	D = h
	E = h
	s = h
	t = h
	u = h
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	v = h
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	f = D
	i = E
j:
	aC = m.G1
	if aC|i == 0 {
		goto k
	}
	aD = m.G1
	F = 0
	if base.B2i32(aD == F)|base.B2i32(v == F) != 0 {
		goto l
	}
	o = i
m:
	aG = m.G1
	if aG == 0 {
		goto n
	}
	H = d
	I = o
o:
	x = H
	y = I
c:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	p = x
	J = y
q:
	aJ = m.G1
	if aJ == 0 {
		goto r
	}
	k = c
	A = f
	l = J
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	O = A
	P = u
u:
	n = O
	Q = s
	R = t
	B = P
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if aN == 0 {
		goto w
	}
	q = Q
	r = R
x:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(v == 1) != 0 {
		goto y
	}
	X = q
z:
	aV = m.G1
	if aV == 0 {
		goto A
	}
a:
	aX = m.G1
	if aX == 0 {
		goto B
	}
b:
	m.StepsLeft = b
	return
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 28
	al = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+24))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = am
	c = as
	D = an
	E = ao
	s = ap
	t = aq
	u = ar
	goto f
d:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ag
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = af
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 28
	m.StepsLeft = b
	return
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	v = az
	goto h
i:
	if d == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+60))
	f = d + 60
	i = aB
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	x = d
	y = i
	goto c
l:
	w = 0
	m.StepsLeft = b - 1
	aE = Fn2478(m, w, i, c, w)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		Z = d
		aa = c
		ab = f
		ac = i
		ad = s
		ae = t
		af = u
		ag = w
		goto d
	}
	o = aE
	goto m
n:
	if o != 0 {
		p = d
		J = o
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	aH = base.B2i32(j == 0)
	if j == 0 {
		x = j
		y = aH
		goto c
	}
	G = c + 36
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = G
	H = j
	I = G
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	m.StepsLeft = b
	return
r:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if z|K == 0 {
		goto b
	}
	k = z
	A = base.B2i32(z == 0)
	l = K
	goto s
t:
	if A != 0 {
		goto a
	}
	if l == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if L != aM {
		goto a
	}
	if L <= 0 {
		goto b
	}
	N = 0
	O = N
	P = N
	goto u
w:
	S = k + n
	T = 16
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(S+T))))
	U = n + l
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(U+T))))
	if aO != aP {
		goto a
	}
	V = 8
	aQ = *(*int32)(unsafe.Add(a, uint32(U+V)))
	aR = *(*int32)(unsafe.Add(a, uint32(S+V)))
	q = aR
	r = aQ
	goto x
y:
	m.StepsLeft = b - 1
	aT = Fn2471(m, 0, q, r, -1)
	a = m.M
	b = m.StepsLeft
	W = 1
	aU = m.G1
	if aU == W {
		Z = p
		aa = k
		ab = n
		ac = l
		ad = q
		ae = r
		af = B
		ag = W
		goto d
	}
	X = aT
	goto z
A:
	if X != 0 {
		goto a
	}
	C = B + 1
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = base.B2i32(Y <= C)
	if Y <= C {
		goto b
	}
	n = n + 16
	Q = aW
	R = r
	B = C
	goto v
B:
	aY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aY | 33554432
	goto b
}
func Fn2530(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, K, L, N, O, P, g, Q, R, S, T, U, b, e, w, x int32
	var y, V, W, X, Y, Z, aa, ab, h, ac, z, A, l, c, u, ad int32
	var f, ae, af, ag, ah, ai, aj, B, C, n, ak, D, al, am, o, an int32
	var ao, p, ap, aq, q, ar, as, E, at, v, au, av, aw, ax, ay, F int32
	var G, H, az, aA, r, aB, aC, i, aD, aE, I, aF, aG, aH, J, s int32
	var t, aI, aJ, aK, aL, aM, aN, j, aO, aP, aQ int32
	_, _ = av, ax
	k = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	b = l0
	e = l1
	w = k
	x = k
	y = k
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	h = k
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	l = w
	c = x
	u = y
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	f = l
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
	n = f
m:
	ak = m.G1
	D = 0
	if base.B2i32(ak == D)|base.B2i32(h == D) != 0 {
		goto n
	}
o:
	am = m.G1
	if am == 0 {
		i = n
		goto a
	}
	o = n
c:
	an = m.G1
	if an == 0 {
		goto p
	}
	p = o
q:
	ap = m.G1
	if ap == 0 {
		goto r
	}
	q = p
s:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	v = q
u:
	au = m.G1
	if au == 0 {
		goto v
	}
	G = v
w:
	H = G
x:
	az = m.G1
	if az == 0 {
		goto y
	}
	r = H
z:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	i = r
a:
	aD = m.G1
	if aD == 0 {
		goto C
	}
D:
	I = i
E:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	aH = m.G1
	if aH == 0 {
		goto H
	}
I:
	m.StepsLeft = d
	return
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = Q
	e = U
	w = R
	x = S
	y = T
	goto e
b:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = t
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 20
	m.StepsLeft = d
	return
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	h = ab
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(e)+52))
	A = e + 60
	l = base.B2i32(z == A)
	c = z
	u = A
	goto i
j:
	if l != 0 {
		I = l
		goto E
	}
	f = base.B2i32(b == 0)
	goto k
l:
	if f != 0 {
		o = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(af) <= uint32(c) {
		goto J
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(ag) <= uint32(c) {
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(c) < uint32(ai)) {
		aj = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = aj
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = c
		i = f
		goto a
	}
J:
	B = *(*int32)(unsafe.Add(a, uint32(b)+552))
	C = base.B2i32(B == 0)
	if B == 0 {
		o = C
		goto c
	}
	n = C
	goto m
K:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = c
	i = f
	goto a
n:
	m.StepsLeft = d - 1
	Fn1662(m, b, c)
	a = m.M
	d = m.StepsLeft
	al = m.G1
	if al == 1 {
		s = n
		t = 0
		goto b
	}
	goto o
p:
	if c == 0 {
		i = o
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[34]))
	p = base.B2i32(ao == 0)
	goto q
r:
	if p != 0 {
		H = p
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, _consts[35]))
	q = aq
	goto s
t:
	m.StepsLeft = d - 1
	as = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = m.StepsLeft
	E = 1
	at = m.G1
	if at == E {
		s = q
		t = E
		goto b
	}
	v = as
	goto u
v:
	av = 18698216
	aw = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = aw - v
	ax = 18698252
	ay = *(*int32)(unsafe.Add(a, _consts[37]))
	F = ay - 1
	*(*int32)(unsafe.Add(a, _consts[37])) = F
	G = F
	goto w
y:
	aA = *(*int32)(unsafe.Add(a, _consts[38]))
	r = aA
	goto z
A:
	m.StepsLeft = d - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	d = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		s = r
		t = 2
		goto b
	}
	goto B
C:
	aE = 3
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = u
	goto D
F:
	m.StepsLeft = d - 1
	Fn2578(m, b, e)
	a = m.M
	d = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		s = I
		t = 3
		goto b
	}
	goto G
H:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = J
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(J)
	goto I
}
func Fn2556(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, X, Y, Z, aa, ab, f, ac, ad, ae, af, ag, d, g, B, C int32
	var D, ah, ai, aj, ak, al, am, an, h, ao, w, ap, E, F, G, c int32
	var H, aq, ar, I, k, e, as, J, x, at, K, au, av, l, aw, ax int32
	var ay, L, az, N, O, P, n, aA, Q, aB, aC, y, aD, aE, o, aF int32
	var aG, p, aH, aI, aJ, z, aK, aL, R, aM, aN, S, T, U, V, A int32
	var aO, aP, q, aQ, aR, r, s, aS, W, t, u, v, aT, aU, aV, aW int32
	var aX, aY, i, aZ, a0, a1 int32
	_, _ = aL, aM
	j = 0
	X = m.G1
	if X == 2 {
		goto e
	}
	d = l0
	g = l1
	B = j
	C = j
	D = j
f:
	ah = m.G1
	if ah == 2 {
		goto g
	}
	h = j
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	E = B
	F = C
j:
	G = E
	c = F
	H = D
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = m.G1
	if aq == 0 {
		goto l
	}
	k = G
	e = H
m:
	as = m.G1
	if e != 0 {
		goto n
	}
	J = 1
o:
	x = 0
	at = m.G1
	if base.B2i32(at == x)|base.B2i32(h == x) != 0 {
		goto p
	}
	K = x
q:
	if K != 0 {
		goto r
	}
s:
	av = m.G1
	if av != 0 {
		goto t
	}
	l = base.B2i32(d == 0)
u:
	aw = m.G1
	if aw == 0 {
		goto v
	}
	n = l
w:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
y:
	aC = m.G1
	if aC == 0 {
		r = n
		s = e
		goto b
	}
	y = n
d:
	aD = m.G1
	if aD == 0 {
		goto z
	}
	o = y
A:
	aF = m.G1
	if aF == 0 {
		goto B
	}
	p = o
C:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	z = p
E:
	aK = m.G1
	if aK == 0 {
		goto F
	}
	T = z
	U = e
G:
	V = T
	A = U
H:
	aO = m.G1
	if aO == 0 {
		goto I
	}
	q = V
J:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
L:
	r = q
	s = A
b:
	aS = m.G1
	if aS == 0 {
		goto M
	}
c:
	m.StepsLeft = b
	return
e:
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
	d = ac
	g = ag
	B = ad
	C = ae
	D = af
	goto f
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = v
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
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
	h = an
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = base.B2i32(w == 0)
	if w == 0 {
		goto c
	}
	E = ap
	F = w
	goto j
l:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	k = I
	e = base.B2i32(I == 0)
	goto m
n:
	J = as
	goto o
p:
	K = J
	goto q
r:
	m.StepsLeft = b - 1
	Fn1663(m, d, k)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		t = k
		u = e
		v = 0
		goto a
	}
	goto s
t:
	l = k
	goto u
v:
	if l != 0 {
		y = l
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ax) <= uint32(c) {
		goto N
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(ay) <= uint32(c) {
		goto O
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(az)) {
		N = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = N
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		r = N
		s = e
		goto b
	}
N:
	O = *(*int32)(unsafe.Add(a, uint32(d)+552))
	P = base.B2i32(O == 0)
	if O == 0 {
		y = P
		goto d
	}
	n = P
	goto w
O:
	L = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	r = L
	s = e
	goto b
x:
	m.StepsLeft = b - 1
	Fn1662(m, d, c)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aB = m.G1
	if aB == Q {
		t = n
		u = e
		v = Q
		goto a
	}
	goto y
z:
	aE = *(*int32)(unsafe.Add(a, _consts[34]))
	o = base.B2i32(aE == 0)
	goto A
B:
	if o != 0 {
		V = o
		A = e
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, _consts[35]))
	p = aG
	goto C
D:
	m.StepsLeft = b - 1
	aI = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		t = p
		u = e
		v = 2
		goto a
	}
	z = aI
	goto E
F:
	aL = 18698216
	R = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = R - z
	aM = 18698252
	aN = *(*int32)(unsafe.Add(a, _consts[37]))
	S = aN - 1
	*(*int32)(unsafe.Add(a, _consts[37])) = S
	T = S
	U = R
	goto G
I:
	aP = *(*int32)(unsafe.Add(a, _consts[38]))
	q = aP
	goto J
K:
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		t = q
		u = A
		v = 3
		goto a
	}
	goto L
M:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if W != 0 {
		G = r
		c = W
		H = s
		goto k
	}
	goto c
	goto c
}
func Fn2584(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aq, ar, as, at, au, c, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, o, p, t, D, E, u, F, v, w, x, aF, aG, aH, aI, aJ int32
	var aK, aL, y, aM, G, H, I, aN, f, h, q, r, aO, J, aP, K int32
	var L, z, aQ, N, aR, aS, O, g, aT, P, aU, Q, R, aV, S, T int32
	var U, V, A, i, W, X, Y, Z, aW, aa, aX, s, j, k, l, aY int32
	var ab, aZ, a0, ac, a1, ad, a2, B, a3, ae, n, af, ag, a4, C, ah int32
	var a5, ai, aj, ak, al, am, an, ao, ap, a6, a7, a8, a9, ba, bb, d int32
	var bc, bd, be int32
	e = 0
	aq = m.G1
	if aq == 2 {
		goto c
	}
	o = l0
	p = l1
	t = l2
	D = e
	E = e
	u = e
	F = e
	v = e
	w = e
	x = e
d:
	aF = m.G1
	if aF == 2 {
		goto e
	}
	y = e
f:
	aM = m.G1
	if aM == 0 {
		goto g
	}
	f = o
	h = D
	q = E
	r = F
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	z = q
j:
	aQ = m.G1
	N = 0
	if base.B2i32(aQ == N)|base.B2i32(y == N) != 0 {
		goto k
	}
	O = z
l:
	g = O
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	T = f
	U = h
	V = u
	A = x
o:
	i = T
	W = U
	X = V
	Y = v
	Z = w
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = m.G1
	if aW == 0 {
		goto q
	}
	s = W
	j = X
	k = Y
	l = Z
r:
	aY = m.G1
	if l != 0 {
		goto s
	}
	ab = 1
t:
	if ab != 0 {
		goto u
	}
	B = s
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	af = l
x:
	ag = af
y:
	a4 = m.G1
	if a4 == 0 {
		goto z
	}
a:
	m.StepsLeft = b
	return
c:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 40
	au = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = av
	p = aE
	t = aw
	D = ax
	E = ay
	u = az
	F = aA
	v = aB
	w = aC
	x = aD
	goto d
b:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ap
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ao
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 40
	m.StepsLeft = b
	return
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	y = aL
	goto f
g:
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	f = I
	h = G
	q = aN
	r = H
	goto h
i:
	if q != 0 {
		g = q
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if J == 0 {
		goto A
	}
	L = J
B:
	z = L
	goto j
A:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	K = aP | 128
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(K)
	L = K
	goto B
k:
	m.StepsLeft = b - 1
	aR = Fn1844(m, f)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		ai = f
		aj = h
		ak = z
		al = u
		am = v
		an = w
		ao = x
		ap = 0
		goto b
	}
	O = aR
	goto l
n:
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if P != 0 {
		goto C
	}
	Q = 0
D:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = base.B2i32(R <= 0)
	if R <= 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+76))
	T = 0
	U = S
	V = aV
	A = S + Q
	goto o
C:
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aU
	goto D
q:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+108))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+112))
	s = aa
	j = i + t
	k = i + A
	l = base.B2i32(aa < aX)
	goto r
s:
	ab = aY
	goto t
u:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(y == 1) != 0 {
		goto E
	}
	ad = s
F:
	a2 = m.G1
	if a2 == 0 {
		ag = l
		goto y
	}
	B = ad
	goto v
E:
	m.StepsLeft = b - 1
	a0 = Fn1857(m, g, 95, p, k, j)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a1 = m.G1
	if a1 == ac {
		ai = i
		aj = s
		ak = g
		al = j
		am = k
		an = l
		ao = A
		ap = ac
		goto b
	}
	ad = a0
	goto F
w:
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = B + 1
	ae = *(*int32)(unsafe.Add(a, uint32(g)+104))
	n = ae + B*20
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(n))) = 95
	af = ae
	goto x
z:
	C = i + 1
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = base.B2i32(C < ah)
	if C < ah {
		i = C
		W = a5
		X = j
		Y = k
		Z = ag
		goto p
	}
	goto a
	goto a
}
func Fn2729(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ak, al, am, an, ao, k, ap, aq, ar, as, at, f, c, L, N int32
	var g, au, av, aw, ax, ay, az, aA, h, aB, aC, O, aD, u, d, aE int32
	var P, aF, Q, R, aG, aH, aI, aJ, aK, S, aL, aM, i, C, aN, aO int32
	var aP, aQ, aR, aS, aT, D, aU, aV, T, aW, l, U, V, aX, W, aY int32
	var aZ, a0, a1, a2, E, a3, X, a4, e, F, a5, a6, a7, a8, Y, a9 int32
	var Z, G, ba, aa, bb, bc, ab, ac, n, bd, ad, ae, af, ag, be, bf int32
	var bg, bh, bi, bj, ah, bk, bl, bm, bn, bo, bp, bq, br, v, bs, bt int32
	var w, bu, ai, bv, bw, x, y, bx, aj, by, bz, H, z, bA, bB, bC int32
	var A, B, bD, bE, bF, j, I, J, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var K, bO, bP, bQ, bR, o, p, q, r, bS, bT, bU, bV, bW, bX, s int32
	var bY, bZ, b0 int32
	_ = bJ
	t = 0
	ak = m.G1
	if ak == 2 {
		goto f
	}
	f = l0
	c = l1
	L = t
	N = t
	g = t
g:
	au = m.G1
	if au == 2 {
		goto h
	}
	h = t
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	u = L
	d = N
k:
	aE = m.G1
	if u != 0 {
		goto l
	}
	P = 1
m:
	if P != 0 {
		goto n
	}
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	v = u
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	w = v
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	x = w
	y = g
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
w:
	bz = m.G1
	if bz == 0 {
		goto x
	}
	H = x
	z = y
d:
	bA = m.G1
	if bA == 0 {
		goto y
	}
	A = c
	B = H
z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	bF = m.G1
	if bF == 0 {
		goto c
	}
	j = A
	I = B
	J = z
C:
	bG = m.G1
	if bG == 0 {
		goto D
	}
E:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
I:
	bN = m.G1
	if bN == 0 {
		goto J
	}
c:
	bR = m.G1
	if bR == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f = ap
	c = aq
	L = ar
	N = as
	g = at
	goto g
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = r
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 20
	m.StepsLeft = b
	return
h:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	h = aA
	goto i
j:
	aC = m.G0
	O = aC - 128
	m.G0 = O
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	u = base.B2i32(aD == 0)
	d = O
	goto k
l:
	P = aE
	goto m
n:
	aF = m.G1
	Q = 0
	if base.B2i32(aF == Q)|base.B2i32(h == Q) != 0 {
		goto M
	}
N:
	bo = m.G1
	if bo == 0 {
		goto c
	}
	goto o
M:
	R = 0
	aG = m.G1
	if aG == 2 {
		goto O
	}
	i = f
	C = R
P:
	aN = m.G1
	if aN == 2 {
		goto Q
	}
	D = R
R:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto S
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(T)+17)))
	l = T
	U = base.B2i32(aW&144 == 0)
T:
	if U != 0 {
		goto U
	}
	V = 1
V:
	if V != 0 {
		goto W
	}
X:
	a1 = m.G1
	if a1 == 0 {
		goto Y
	}
Z:
	E = l
aa:
	a3 = m.G1
	if a3 == 0 {
		goto ab
	}
	e = i
	F = E
ac:
	a5 = m.G1
	if a5 == 0 {
		goto ad
	}
	G = F
ae:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(D == 1) != 0 {
		goto af
	}
ag:
	bc = m.G1
	if bc == 0 {
		goto ah
	}
a:
	bn = m.G1
	if bn == 1 {
		o = c
		p = u
		q = g
		r = 0
		goto b
	}
	goto N
O:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	aM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	i = aL
	C = aM
	goto P
e:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ag
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	goto a
Q:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	D = aT
	goto R
S:
	l = C
	U = C
	goto T
U:
	V = aU
	goto V
W:
	aX = m.G1
	W = 0
	if base.B2i32(aX == W)|base.B2i32(D == W) != 0 {
		goto ai
	}
aj:
	aZ = m.G1
	if aZ == 0 {
		goto ak
	}
	goto X
ai:
	m.StepsLeft = b - 1
	Fn1729(m, l)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		ae = i
		af = l
		ag = 0
		goto e
	}
	goto aj
ak:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	E = a0
	goto aa
Y:
	a2 = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(a2)
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 7
	X = *(*int32)(unsafe.Add(a, uint32(E)+20))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+83)))
	e = X
	F = a4
	goto ac
ad:
	if F != 0 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if a6 != 0 {
		goto a
	}
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < a8 {
		goto al
	}
am:
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(Y)
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = a9 + 1
	Z = *(*int32)(unsafe.Add(a, uint32(e)+288))
	if Z == Y {
		goto a
	}
	G = Z
	goto ae
al:
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 1
	goto am
af:
	m.StepsLeft = b - 1
	Fn1724(m, G, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bb = m.G1
	if bb == aa {
		ae = e
		af = G
		ag = aa
		goto e
	}
	goto ag
ah:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 7
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+164))
	if ac == 0 {
		goto a
	}
	n = ac
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 7
	bd = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = bd + 1
	ad = *(*int32)(unsafe.Add(a, uint32(n)+164))
	if ad != 0 {
		n = ad
		goto an
	}
	goto a
p:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+8)))
	v = base.B2i32(br&16 == 0)
	goto q
r:
	if v != 0 {
		j = c
		I = v
		J = g
		goto C
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = base.B2i32(bt == 0)
	goto s
t:
	if w != 0 {
		H = w
		z = g
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if ai != 0 {
		H = ai
		z = g
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	x = bw
	y = bv
	goto u
v:
	m.StepsLeft = b - 1
	Fn1799(m, f, x, y, 0, 1148)
	a = m.M
	b = m.StepsLeft
	aj = 1
	by = m.G1
	if by == aj {
		o = c
		p = x
		q = y
		r = aj
		goto b
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto c
y:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = bC
	B = bB
	goto z
A:
	m.StepsLeft = b - 1
	Fn1799(m, f, B, A, 0, -1)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		o = A
		p = B
		q = z
		r = 2
		goto b
	}
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	bH = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(bH)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 26
	goto E
F:
	m.StepsLeft = b - 1
	bJ = Fn2214(m, j, 0, d)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		o = j
		p = I
		q = J
		r = 3
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2215(m, d, j, f)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		o = j
		p = I
		q = J
		r = 4
		goto b
	}
	goto I
J:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = 74
	*(*uint8)(unsafe.Add(a, uint32(K)+19)) = uint8(bO)
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(K)+16)))
	bQ = bP | 2048
	*(*uint16)(unsafe.Add(a, uint32(K)+16)) = uint16(bQ)
	goto c
K:
	m.G0 = d + 128
	goto L
}
func Fn2867(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, p, C, q, D, E, e, f, F, G, r, s, H, g, t, u int32
	var v, c, w, x, I, k, J, l, n, h, y, z, K, A, o, L int32
	var i, B, d int32
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch j - 39 {
	case 0:
		goto i
	case 1, 2, 3, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		l = l0
		goto c
	case 4, 6:
		goto j
	case 39:
		goto d
	case 49:
		goto e
	default:
	}
	switch j - 110 {
	case 0:
		goto d
	default:
		l = l0
	case 10:
		goto e
	}
c:
	n = l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = n + 1
	y = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if 245 < uint32((y-58)&255) {
		n = h
		goto k
	}
	z = h - 1
	if y&255 != 46 {
		i = z
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if uint32((K-58)&255) < 246 {
		i = z
		goto f
	}
	A = h
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = A + 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if 245 < uint32((L-58)&255) {
		A = o
		goto l
	}
	i = o
f:
	if l0 != i {
		goto m
	}
	B = 0
n:
	d = B
a:
	m.StepsLeft = a
	return d
g:
	m.StepsLeft = a
	return 0
j:
	l = l0 + 1
	goto c
i:
	c = l0 + 1
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if w != 39 {
		goto p
	}
	x = c + 1
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if I != 39 {
		d = x
		goto a
	}
	k = x
q:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(k)+1)))
	if J != 0 {
		c = k + 1
		goto o
	}
	d = 0
	goto a
e:
	s = 0
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if H != 39 {
		d = s
		goto a
	}
	g = s
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = l0 + g
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t+2))))
	if uint32((u-48)&255) < 10 {
		goto h
	}
	switch u&255 - 39 {
	case 0:
		goto s
	default:
		goto g
	case 26, 27, 28, 29, 30, 31, 58, 59, 60, 61, 62, 63:
		goto h
	}
d:
	p = l0 + 4
	if j&223 != 78 {
		goto t
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if C&223 != 85 {
		goto u
	}
	q = 108
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if D&223 != 76 {
		goto v
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	if E&223 == 76 {
		d = p
		goto a
	}
	e = l0 + 3
	f = q
b:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F)+uint32(_consts[40]))))
	if f == G {
		goto w
	}
	r = 0
x:
	m.StepsLeft = a
	return r
t:
	e = l0
	f = 110
	goto b
u:
	e = l0 + 1
	f = 117
	goto b
v:
	e = l0 + 2
	f = q
	goto b
w:
	r = p
	goto x
s:
	if (g+2)&1 != 0 {
		goto y
	}
	v = t + 3
z:
	m.StepsLeft = a
	return v
h:
	g = g + 1
	goto r
y:
	v = 0
	goto z
p:
	if w != 0 {
		k = c
		goto q
	}
	goto g
m:
	B = i
	goto n
}
func Fn2899(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, x, f, k int32
	var S, T, U, aN, aO, aP, aQ, aR, aS, aT, l, aU, V, d, aV, h int32
	var I, n, W, aW, o, X, aX, Y, p, Z, J, aa, ab, ac, ad, aY int32
	var aZ, q, a0, a1, ae, a2, a3, K, af, a4, L, c, y, a5, ag, a6 int32
	var a7, a8, ah, z, i, a9, ba, A, bb, bc, B, bd, be, ai, bf, N int32
	var bg, bh, bi, bj, bk, aj, ak, al, bl, bm, C, bn, bo, am, bp, bq int32
	var br, bs, O, bt, bu, j, P, r, an, bv, s, ao, bw, ap, t, aq int32
	var Q, ar, as, at, au, bx, by, u, bz, bA, av, bB, D, E, F, bC int32
	var bD, bE, bF, bG, bH, g, bI, bJ, bK int32
	var bL, v, aw, bM, ax, ay, bN, bO, G, bP, bQ, R, az, bR, aA, aB int64
	var bS, bT, H int64
	_, _ = bh, bj
	w = 0
	aC = m.G1
	if aC == 2 {
		goto g
	}
	x = l0
	f = l1
	k = l2
	S = w
	T = w
	U = w
	v = 0
h:
	aN = m.G1
	if aN == 2 {
		goto i
	}
	l = w
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	L = S
	c = T
	y = U
l:
	a5 = m.G1
	ag = 0
	if base.B2i32(a5 == ag)|base.B2i32(l == ag) != 0 {
		goto m
	}
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	z = L
	i = y
p:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	A = z
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	B = A
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	N = B
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	ak = N
x:
	al = ak
y:
	bl = m.G1
	if bl == 0 {
		goto z
	}
	C = al
A:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
C:
	am = C
D:
	bp = m.G1
	if bp == 0 {
		goto E
	}
	R = v
F:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
	O = f
H:
	bt = m.G1
	if bt == 0 {
		goto I
	}
a:
	m.StepsLeft = b
	return
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 32
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bL = *(*int64)(unsafe.Add(a, uint32(e)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = aH
	f = aM
	k = aI
	S = aJ
	T = aK
	U = aL
	v = bL
	goto h
b:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = F
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = H
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 32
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
	l = aT
	goto j
k:
	V = k<<5 + f
	d = V + 8
	aV = m.G0
	h = aV - 16
	m.G0 = h
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	J = Z & 255
	if 0 <= Z {
		goto K
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	ab = aa & 255
	if 0 <= aa {
		goto L
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	if 0 <= ac {
		goto M
	}
	ad = 1
	m.StepsLeft = b - 1
	aY = Fn2901(m, p+ad, h+8)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aZ & 2147483647
	q = (aY + ad) & 255
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	m.StepsLeft = b - 1
	a0 = Fn2901(m, q+p, V+32)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = a0 + a1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = h + 16
	if a3 == 0 {
		goto a
	}
	K = k + 1
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = base.B2i32(af <= K)
	if af <= K {
		goto a
	}
	L = a4
	c = d
	y = K
	goto l
N:
	aw = 2147483393
	bM = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	ax = bM + base.I64_extend_i32_s(o+1)
	if aw <= ax {
		goto O
	}
	ay = ax
P:
	*(*uint32)(unsafe.Add(a, uint32(d)+16)) = uint32(ay)
	m.StepsLeft = b - 1
	a2 = Fn2901(m, X, h+8)
	a = m.M
	b = m.StepsLeft
	bN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bO = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bN + bO
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a2 + n + o
	goto e
J:
	W = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if n < W {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto e
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	o = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = o + (aW + n)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aX != 0 {
		goto N
	}
	Y = o + 1
	if n-W+Y != 0 {
		o = Y
		goto S
	}
	goto R
K:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	q = 2
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J<<7&16256 | ab
	q = 3
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ab<<7&16256 | J<<14&2080768 | ac
	q = 4
	goto c
O:
	ay = aw
	goto P
m:
	m.StepsLeft = b - 1
	Fn2899(m, x, f, y)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		D = L
		E = y
		H = v
		F = 0
		goto b
	}
	goto n
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a8 != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	z = base.B2i32(ah == 0)
	i = ah
	goto p
q:
	if z != 0 {
		am = z
		goto D
	}
	ba = *(*int32)(unsafe.Add(a, _consts[34]))
	A = base.B2i32(ba == 0)
	goto r
s:
	if A != 0 {
		al = A
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, _consts[35]))
	B = bc
	goto t
u:
	m.StepsLeft = b - 1
	be = m.T0[B].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bf = m.G1
	if bf == ai {
		D = B
		E = i
		H = v
		F = ai
		goto b
	}
	N = be
	goto v
w:
	bh = 18698216
	bi = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = bi - N
	bj = 18698252
	bk = *(*int32)(unsafe.Add(a, _consts[37]))
	aj = bk - 1
	*(*int32)(unsafe.Add(a, _consts[37])) = aj
	ak = aj
	goto x
z:
	bm = *(*int32)(unsafe.Add(a, _consts[38]))
	C = bm
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		D = C
		E = i
		H = v
		F = 2
		goto b
	}
	goto C
E:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	bP = int64(*(*int32)(unsafe.Add(a, uint32(c)+48)))
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(f)+4)))
	R = bP + (base.I64_extend_i32_s(k)<<31 + bQ<<37) + 68719476736
	goto F
G:
	m.StepsLeft = b - 1
	br = Fn2909(m, x, R)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		D = am
		E = i
		H = R
		F = 3
		goto b
	}
	O = br
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		goto a
	}
	bu = m.G0
	j = bu - 16
	m.G0 = j
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	t = *(*int32)(unsafe.Add(a, uint32(P)))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	Q = aq & 255
	if 0 <= aq {
		goto U
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(t)+2)))
	as = ar & 255
	if 0 <= ar {
		goto V
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(t)+3)))
	if 0 <= at {
		goto W
	}
	au = 1
	m.StepsLeft = b - 1
	bx = Fn2901(m, t+au, j+8)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = by & 2147483647
	u = (bx + au) & 255
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	m.StepsLeft = b - 1
	bz = Fn2901(m, u+t, c+24)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = bz + bA
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
f:
	m.G0 = j + 16
	goto a
X:
	az = 2147483393
	bR = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	aA = bR + base.I64_extend_i32_s(s+1)
	if az <= aA {
		goto Y
	}
	aB = aA
Z:
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(aB)
	m.StepsLeft = b - 1
	bB = Fn2901(m, ao, j+8)
	a = m.M
	b = m.StepsLeft
	bS = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bT = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bS + bT
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bB + r + s
	goto f
T:
	an = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if r < an {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto f
aa:
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	s = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = s + (bv + r)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bw != 0 {
		goto X
	}
	ap = s + 1
	if r-an+ap != 0 {
		s = ap
		goto ac
	}
	goto ab
U:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	u = 2
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q<<7&16256 | as
	u = 3
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as<<7&16256 | Q<<14&2080768 | at
	u = 4
	goto d
Y:
	aB = az
	goto Z
}
func Fn2981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a3, k, b, a4, S, T, B, U, V, W, e, C, X, Y, Z, D int32
	var aa, l, ab, r, ac, E, ad, ae, F, s, af, ag, ah, ai, aj, ak int32
	var a5, al, f, a6, t, n, c, a7, am, G, a8, a9, ba, an, ao, ap int32
	var g, H, aq, ar, as, I, at, o, au, u, av, J, aw, ax, K, v int32
	var ay, az, aA, aB, aC, aD, bb, aE, h, bc, w, p, aF, aG, d, L int32
	var aH, N, aI, aJ, aK, i, O, aL, aM, aN, P, aO, q, aP, x, aQ int32
	var Q, aR, aS, R, y, aT, aU, aV, aW, aX, aY, bd, aZ, j, be, z int32
	var A, a0, a1, a2 int32
	a3 = m.G0
	k = a3 - 16
	m.G0 = k
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a4) <= uint32(b) {
		S = -1
		*(*int32)(unsafe.Add(a, uint32(l2))) = S
		a2 = S
	} else {
		T = int32(*(*int8)(unsafe.Add(a, uint32(b))))
		B = T & 255
		if 0 <= T {
			t = 1
			n = B
		} else {
			U = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
			V = U & 255
			if 0 <= U {
				t = 2
				n = B<<7&16256 | V
			} else {
				W = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
				if 0 <= W {
					t = 3
					n = V<<7&16256 | B<<14&2080768 | W
				} else {
					e = k + 8
					C = int32(*(*int8)(unsafe.Add(a, uint32(b))))
					if 0 <= C {
						*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(C) & 255
						f = 1
					} else {
						X = 255
						Y = C & X
						Z = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
						D = Z & X
						if 0 <= Z {
							*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(Y<<7&16256 | D)
							f = 2
						} else {
							aa = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
							l = (aa&127 | Y<<14) & 2080895
							if 0 <= aa {
								*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(l | D<<7&16256)
								f = 3
							} else {
								ab = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
								r = (D<<14 | ab&127) & 2080895
								if 0 <= ab {
									*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(r | l<<7)
									f = 4
								} else {
									ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
									E = ac | l<<14
									ad = base.I32_extend8_s(ac)
									if 0 <= ad {
										*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(E|r<<7) | base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
										f = 5
									} else {
										ae = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
										F = ae&255 | r<<14
										s = r | l<<7
										if 0 <= ae {
											*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(F|E<<7&266354560) | base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
											f = 6
										} else {
											af = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
											ag = af&255 | E<<14
											if 0 <= af {
												ah = 7
												*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ag&-266354561|F<<(uint(ah)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(s)>>11))<<32
												f = ah
											} else {
												ai = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
												aj = ai&255 | F<<14
												ak = ag & 2080895
												if 0 <= ai {
													*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(aj&-266354561|ak<<7) | base.I64_extend_i32_u(int32(uint32(s)>>4))<<32
													f = 8
												} else {
													a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
													al = 15
													*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(aj<<8&532709120|(a5|ak<<(uint(al)%32))) | base.I64_extend_i32_u(int32(uint32(ad)>>3)&al|s<<4)<<32
													f = 9
												}
											}
										}
									}
								}
							}
						}
					}
					a6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
					t = f
					n = a6 & 2147483647
				}
			}
		}
		c = t + b
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		if n != 1 {
			a7 = *(*int32)(unsafe.Add(a, uint32(l3)))
			a0 = n
			a1 = a7
		} else {
			am = int32(*(*int8)(unsafe.Add(a, uint32(c))))
			G = am & 255
			a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
			a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
			ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
			if 0 <= am {
				w = 1
				p = G
			} else {
				an = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
				ao = an & 255
				if 0 <= an {
					w = 2
					p = G<<7&16256 | ao
				} else {
					ap = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
					if 0 <= ap {
						w = 3
						p = ao<<7&16256 | G<<14&2080768 | ap
					} else {
						g = k + 8
						H = int32(*(*int8)(unsafe.Add(a, uint32(c))))
						if 0 <= H {
							*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(H) & 255
							h = 1
						} else {
							aq = 255
							ar = H & aq
							as = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
							I = as & aq
							if 0 <= as {
								*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ar<<7&16256 | I)
								h = 2
							} else {
								at = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
								o = (at&127 | ar<<14) & 2080895
								if 0 <= at {
									*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(o | I<<7&16256)
									h = 3
								} else {
									au = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
									u = (I<<14 | au&127) & 2080895
									if 0 <= au {
										*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(u | o<<7)
										h = 4
									} else {
										av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
										J = av | o<<14
										aw = base.I32_extend8_s(av)
										if 0 <= aw {
											*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(J|u<<7) | base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
											h = 5
										} else {
											ax = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
											K = ax&255 | u<<14
											v = u | o<<7
											if 0 <= ax {
												*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(K|J<<7&266354560) | base.I64_extend_i32_u(int32(uint32(v)>>18))<<32
												h = 6
											} else {
												ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
												az = ay&255 | J<<14
												if 0 <= ay {
													aA = 7
													*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(az&-266354561|K<<(uint(aA)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(v)>>11))<<32
													h = aA
												} else {
													aB = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
													aC = aB&255 | K<<14
													aD = az & 2080895
													if 0 <= aB {
														*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aC&-266354561|aD<<7) | base.I64_extend_i32_u(int32(uint32(v)>>4))<<32
														h = 8
													} else {
														bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
														aE = 15
														*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aC<<8&532709120|(bb|aD<<(uint(aE)%32))) | base.I64_extend_i32_u(int32(uint32(aw)>>3)&aE|v<<4)<<32
														h = 9
													}
												}
											}
										}
									}
								}
							}
						}
						bc = *(*int32)(unsafe.Add(a, uint32(k)+8))
						w = h
						p = bc & 2147483647
					}
				}
			}
			aF = ba - 1
			if p < aF {
				aG = p
			} else {
				aG = aF
			}
			*(*int32)(unsafe.Add(a, uint32(l2))) = aG
			d = w + c
			*(*int32)(unsafe.Add(a, uint32(l1))) = d
			L = 0
			*(*int32)(unsafe.Add(a, uint32(l3))) = L
			aH = int32(*(*int8)(unsafe.Add(a, uint32(d))))
			N = aH & 255
			if L <= aH {
				z = 1
				A = N
			} else {
				aI = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
				aJ = aI & 255
				if 0 <= aI {
					z = 2
					A = N<<7&16256 | aJ
				} else {
					aK = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
					if 0 <= aK {
						z = 3
						A = aJ<<7&16256 | N<<14&2080768 | aK
					} else {
						i = k + 8
						O = int32(*(*int8)(unsafe.Add(a, uint32(d))))
						if 0 <= O {
							*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(O) & 255
							j = 1
						} else {
							aL = 255
							aM = O & aL
							aN = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
							P = aN & aL
							if 0 <= aN {
								*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aM<<7&16256 | P)
								j = 2
							} else {
								aO = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
								q = (aO&127 | aM<<14) & 2080895
								if 0 <= aO {
									*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(q | P<<7&16256)
									j = 3
								} else {
									aP = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
									x = (P<<14 | aP&127) & 2080895
									if 0 <= aP {
										*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(x | q<<7)
										j = 4
									} else {
										aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
										Q = aQ | q<<14
										aR = base.I32_extend8_s(aQ)
										if 0 <= aR {
											*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(Q|x<<7) | base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
											j = 5
										} else {
											aS = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
											R = aS&255 | x<<14
											y = x | q<<7
											if 0 <= aS {
												*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(R|Q<<7&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>18))<<32
												j = 6
											} else {
												aT = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
												aU = aT&255 | Q<<14
												if 0 <= aT {
													aV = 7
													*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aU&-266354561|R<<(uint(aV)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>11))<<32
													j = aV
												} else {
													aW = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
													aX = aW&255 | R<<14
													aY = aU & 2080895
													if 0 <= aW {
														*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aX&-266354561|aY<<7) | base.I64_extend_i32_u(int32(uint32(y)>>4))<<32
														j = 8
													} else {
														bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
														aZ = 15
														*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aX<<8&532709120|(bd|aY<<(uint(aZ)%32))) | base.I64_extend_i32_u(int32(uint32(aR)>>3)&aZ|y<<4)<<32
														j = 9
													}
												}
											}
										}
									}
								}
							}
						}
						be = *(*int32)(unsafe.Add(a, uint32(k)+8))
						z = j
						A = be & 2147483647
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l1))) = z + d
			a0 = A
			a1 = L
		}
		a2 = a0 + a1 - 2
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = a2
	m.G0 = k + 16
	return
}
func Fn3125(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, H, I, J, K, L, t, N, O, b, u, P, Q, R, S, T int32
	var U, V, g, W, e, X, Y, h, i, v, w, Z, x, aa, ab, ac int32
	var y, d, ad, j, ae, z, af, ag, k, A, f, B, ah, p, C, ai int32
	var aj, D, ak, al, q, l, am, E, an, F, ao, ap, n, aq, ar, as int32
	var r, s, at, au, av, aw, ax, ay, G, az, aA, aB int32
	o = 0
	H = m.G1
	if H == 2 {
		goto e
	}
	b = l0
	u = o
f:
	P = m.G1
	if P == 2 {
		goto g
	}
	g = o
h:
	W = m.G1
	if W != 0 {
		goto i
	}
	e = base.B2i32(b == 0)
j:
	X = m.G1
	Y = m.G1
	if Y != 0 {
		goto k
	}
	if e != 0 {
		n = e
		goto a
	}
	if b&3 != 0 {
		n = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h&2048 != 0 {
		n = h
		goto a
	}
	i = h
	v = base.B2i32(h&16415 != 16389)
l:
	if v != 0 {
		goto m
	}
	w = 1
n:
	if w != 0 {
		goto o
	}
	d = i
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	l = d
r:
	am = m.G1
	if l != 0 {
		goto s
	}
	E = 1
t:
	if E != 0 {
		goto u
	}
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	n = l
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	as = m.G1
	if as == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 8
	L = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	O = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = N
	u = O
	goto f
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = s
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = r
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 8
	m.StepsLeft = c
	return 0
g:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	g = V
	goto h
i:
	e = u
	goto j
k:
	i = e
	v = o
	goto l
m:
	w = X
	goto n
o:
	Z = m.G1
	x = 0
	if base.B2i32(Z == x)|base.B2i32(g == x) != 0 {
		goto A
	}
B:
	ab = m.G1
	if ab != 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	y = ac
D:
	d = y
	goto p
A:
	m.StepsLeft = c - 1
	Fn7563(m, b)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		r = i
		s = 0
		goto b
	}
	goto B
C:
	y = i
	goto D
q:
	if d&4096 != 0 {
		goto E
	}
	if d&8192 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	f = d
G:
	if f&8192 != 0 {
		goto H
	}
	if f&16777216 != 0 {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+16)))
	q = al
d:
	l = base.B2i32(q < 33)
	goto r
E:
	j = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if j == 0 {
		k = d
		goto c
	}
	if j&3 != 0 {
		k = d
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ae&8 != 0 {
		k = d
		goto c
	}
	z = j + 16
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = af - 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	k = ag
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = k&-4173825 | 8192
	m.StepsLeft = c
	return b
F:
	A = d & -4165633
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	f = A
	goto G
H:
	if f&31 == 26 {
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+8)))
	p = ah
K:
	C = 66584576
	if p&C != C {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai+16))))
	D = aj - 12
M:
	q = int32(uint32(D) >> 2)
	goto d
J:
	if f&131072 != 0 {
		goto N
	}
	B = 1610612736
O:
	p = B
	goto K
N:
	B = 1879048193
	goto O
L:
	D = int32(uint32(p)>>17) & 508
	goto M
I:
	ak = *(*int32)(unsafe.Add(a, uint32(b+12)))
	q = ak
	goto d
s:
	E = am
	goto t
u:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(g == 1) != 0 {
		goto P
	}
Q:
	goto v
P:
	m.StepsLeft = c - 1
	Fn3075(m, b, 32)
	a = m.M
	c = m.StepsLeft
	F = 1
	ao = m.G1
	if ao == F {
		r = l
		s = F
		goto b
	}
	goto Q
w:
	m.StepsLeft = c
	return b
x:
	m.StepsLeft = c - 1
	Fn4102(m, b)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		r = n
		s = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3129(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO, aP, aQ, l int32
	var y, P, Q, R, S, T, U, aR, aS, aT, aU, aV, aW, aX, z, aY int32
	var V, W, X, n, A, Y, Z, i, q, aZ, aa, ab, a0, a1, ac, ad int32
	var r, h, a2, ae, af, ag, B, C, a3, ah, D, a4, a5, a6, a7, a8 int32
	var j, a9, ba, bb, bc, bd, be, s, t, E, u, F, ai, bf, o, bg int32
	var bh, bi, bj, bk, bl, bm, G, bn, aj, H, bo, bp, c, bq, br, ak int32
	var p, bs, I, J, al, bt, K, am, bu, an, bv, bw, ao, ap, aq, ar int32
	var bx, by, bz, bA, bB, bC, k, bD, bE, bF, as, bG, at, au, d, bH int32
	var v, bI, L, av, bJ, bK, bL, aw, bM, w, bN, bO, ax, bP, N, bQ int32
	var ay, x, bR, O, bS, az, aA, bT, aB, aC, aD, bU, bV, bW, bX, bY int32
	var bZ, f, b0, b1, b2 int32
	g = 0
	aE = m.G1
	if aE == 2 {
		goto i
	}
	l = l0
	y = l1
	P = g
	Q = g
	R = g
	S = g
	T = g
	U = g
j:
	aR = m.G1
	if aR == 2 {
		goto k
	}
	z = g
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	W = R
	X = S
	n = T
	A = U
n:
	Y = P
	Z = Q
	i = W
	q = X
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	r = Y
	h = Z
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	C = r
s:
	a3 = m.G1
	ah = 0
	if base.B2i32(a3 == ah)|base.B2i32(z == ah) != 0 {
		goto t
	}
	at = h
u:
	au = C
	d = at
v:
	bH = m.G1
	if bH != 0 {
		goto w
	}
	v = base.B2i32(d == 2)
x:
	bI = m.G1
	if bI == 0 {
		goto y
	}
	w = v
z:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(z == 1) != 0 {
		goto A
	}
	N = w
B:
	bQ = m.G1
	if N != 0 {
		goto C
	}
	ay = 1
D:
	if ay == 0 {
		aA = d
		goto E
	}
	x = N
a:
	bR = m.G1
	if bR == 0 {
		goto F
	}
	O = d
b:
	bS = m.G1
	if bS != 0 {
		goto G
	}
	az = 2
H:
	aA = az
E:
	bT = m.G1
	if bT == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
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
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = aJ
	y = aQ
	P = aK
	Q = aL
	R = aM
	S = aN
	T = aO
	U = aP
	goto j
c:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aD
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 32
	m.StepsLeft = b
	return 0
k:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	z = aX
	goto l
m:
	V = 0
	W = V
	X = V
	n = l + 12
	A = l + 20
	goto n
p:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if aa&8192 == 0 {
		goto J
	}
	if uint32(int32(uint32(aa)>>15)&127) <= uint32(i) {
		O = n
		goto b
	}
	ac = n
K:
	ad = *(*int32)(unsafe.Add(a, uint32(ac+q)))
	r = base.B2i32(ad == 0)
	h = ad
	goto q
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	ac = a1
	goto K
J:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	a0 = base.B2i32(i < ab)
	if i < ab {
		goto L
	}
	O = a0
	goto b
r:
	if r != 0 {
		B = r
		goto d
	}
	ae = h & 3
	if ae != 0 {
		B = ae
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = base.B2i32(af&31 == 7)
	if af&31 == 7 {
		au = ag
		d = h
		goto v
	}
	B = ag
d:
	C = B
	goto s
t:
	D = 0
	a4 = m.G1
	if a4 == 2 {
		goto M
	}
	s = h
	t = 7
	E = 16781400
	u = 3361
	F = D
	ai = D
N:
	bf = m.G1
	if bf != 0 {
		goto O
	}
	o = 2
P:
	bg = m.G1
	if bg == 2 {
		goto Q
	}
	G = D
R:
	bn = m.G1
	aj = 0
	if base.B2i32(bn == aj)|base.B2i32(G == aj) != 0 {
		goto S
	}
	c = F
T:
	bq = m.G1
	if bq == 0 {
		goto U
	}
	K = t
	am = o
V:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(G == 1) != 0 {
		goto W
	}
X:
	bw = m.G1
	if bw == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bG = m.G1
	if bG == 1 {
		aB = C
		aC = h
		aD = 0
		goto c
	}
	at = as
	goto u
f:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ar
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ap
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 24
	as = 0
	goto e
M:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+16))
	be = *(*int32)(unsafe.Add(a, uint32(j)+20))
	s = a9
	t = ba
	E = bb
	u = bc
	F = bd
	ai = be
	goto N
O:
	o = ai
	goto P
Q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	G = bm
	goto R
S:
	H = 0
	m.StepsLeft = b - 1
	bo = Fn8761(m, s, u, H, H)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		ao = t
		ap = o
		aq = F
		ar = H
		goto f
	}
	c = bo
	goto T
U:
	switch c - 2 {
	case 0, 8:
		al = o
		goto Z
	default:
	}
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	I = o
	J = br & 31
h:
	if J != t {
		goto aa
	}
	al = c
Z:
	as = al
	goto e
aa:
	m.StepsLeft = b - 1
	bt = Fn7946(m, u)
	a = m.M
	b = m.StepsLeft
	K = bt
	am = I
	goto V
g:
	ak = 1
	p = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(p) <= 5)&(int32(base.Ui32(int32(43))>>(uint(p)%32))&ak) == 0 {
		I = p
		J = c&ak | 20
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[41])))
	I = p
	J = bs
	goto h
W:
	m.StepsLeft = b - 1
	Fn4039(m, s, E, K, c)
	a = m.M
	b = m.StepsLeft
	an = 1
	bv = m.G1
	if bv == an {
		ao = K
		ap = am
		aq = c
		ar = an
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	v = au
	goto x
y:
	if v != 0 {
		x = v
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L&8192 == 0 {
		goto ab
	}
	bL = base.B2i32(L&4161536 == 0)
	if L&4161536 == 0 {
		x = bL
		goto a
	}
	aw = d + 12
ac:
	bM = *(*int32)(unsafe.Add(a, uint32(aw)))
	w = bM
	goto z
ab:
	av = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bJ = base.B2i32(av <= 0)
	if av <= 0 {
		x = bJ
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aw = bK
	goto ac
A:
	m.StepsLeft = b - 1
	bO = Fn3122(m, w, y)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bP = m.G1
	if bP == ax {
		aB = w
		aC = d
		aD = ax
		goto c
	}
	N = bO
	goto B
C:
	ay = bQ
	goto D
F:
	Y = x
	Z = d
	i = i + 1
	q = q + 4
	goto o
G:
	az = O
	goto H
I:
	m.StepsLeft = b
	return aA
}
func Fn3157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, aB, aC, aD, aE, aF, B, aG, aH, aI, aJ, j, d, c, R, aK int32
	var aL, aM, aN, aO, aP, aQ, i, aR, ac, aS, ad, aT, aU, S, aV, f int32
	var aW, k, aX, T, g, aY, ae, aZ, af, a0, a1, ag, a2, a3, a4, a5 int32
	var a6, l, a7, a8, a9, ba, bb, C, D, n, U, ah, bc, bd, be, bf int32
	var bg, bh, bi, o, bj, p, bk, ai, q, E, bl, bm, aj, bn, bo, ak int32
	var h, bp, al, bq, r, V, br, am, F, G, H, bs, bt, an, bu, W int32
	var bv, I, X, Y, bw, ao, bx, by, ap, aq, ar, bz, bA, Z, bB, bC int32
	var bD, J, K, L, N, bE, bF, bG, bH, bI, bJ, s, bK, bL, bM, as int32
	var bN, e, bO, bP, O, P, at, au, bQ, bR, bS, bT, av, t, bU, aa int32
	var aw, ax, bV, ay, az, bW, bX, aA, u, v, w, bY, bZ, b0, x, y int32
	var z, A, b1, b2, b3, b4, b5, b6, Q, b7, b8, b9 int32
	ab = 0
	aB = m.G1
	if aB == 2 {
		goto e
	}
	j = l0
	d = l1
	c = l2
	R = ab
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	i = ab
h:
	aR = m.G1
	if j != 0 {
		goto i
	}
	ac = 1
j:
	if ac != 0 {
		goto k
	}
	f = j
l:
	aW = m.G1
	if aW != 0 {
		goto m
	}
	k = base.B2i32(c == 0)
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	g = k
p:
	aY = m.G1
	if g != 0 {
		goto q
	}
	ae = 1
r:
	if ae != 0 {
		goto s
	}
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	e = d
v:
	bO = m.G1
	bP = m.G1
	if bP != 0 {
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&2048 != 0 {
		u = O
		v = e
		w = g
		goto b
	}
	P = O
	at = base.B2i32(O&16415 != 16389)
x:
	if at != 0 {
		goto y
	}
	au = 1
z:
	if au != 0 {
		goto A
	}
	t = P
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	u = t
	v = e
	w = g
b:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 4) != 0 {
		goto D
	}
E:
	b0 = m.G1
	if b0 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	aH = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = aG
	d = aJ
	c = aH
	R = aI
	goto f
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = A
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = z
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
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
	i = aQ
	goto h
i:
	ac = aR
	goto j
k:
	aS = m.G1
	ad = 0
	if base.B2i32(aS == ad)|base.B2i32(i == ad) != 0 {
		goto G
	}
	S = j
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	f = S
	goto l
G:
	m.StepsLeft = b - 1
	aT = Fn3079(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		x = j
		y = d
		z = R
		A = 0
		goto a
	}
	S = aT
	goto H
I:
	m.StepsLeft = b
	return S
m:
	k = R
	goto n
o:
	if k != 0 {
		u = f
		v = d
		w = k
		goto b
	}
	if c&3 != 0 {
		u = f
		v = d
		w = k
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&2048 != 0 {
		u = f
		v = d
		w = T
		goto b
	}
	g = base.B2i32(T&16415 != 16389)
	goto p
q:
	ae = aY
	goto r
s:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
K:
	goto t
J:
	m.StepsLeft = b - 1
	Fn7563(m, c)
	a = m.M
	b = m.StepsLeft
	af = 1
	a0 = m.G1
	if a0 == af {
		x = f
		y = d
		z = g
		A = af
		goto a
	}
	goto K
u:
	ag = 0
	a2 = m.G1
	if a2 == 2 {
		goto L
	}
	C = f
	D = d
	n = c
	U = 1
	ah = ag
M:
	bc = m.G1
	if bc == 2 {
		goto N
	}
	o = ag
O:
	bj = m.G1
	if bj != 0 {
		goto P
	}
	p = base.B2i32(2 <= uint32(C))
Q:
	bk = m.G1
	if bk == 0 {
		goto R
	}
	q = C
	E = D
S:
	bl = m.G1
	if bl|E == 0 {
		h = q >> 1
		goto T
	}
	bm = m.G1
	aj = 0
	if base.B2i32(bm == aj)|base.B2i32(o == aj) != 0 {
		goto U
	}
	ak = p
V:
	h = ak
T:
	bp = m.G1
	if bp == 0 {
		goto W
	}
	F = q
	G = E
	H = h
X:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(o == 1) != 0 {
		goto Y
	}
	W = F
Z:
	bv = m.G1
	if bv == 0 {
		goto aa
	}
	I = W
	X = G
	Y = H
ab:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(o == 2) != 0 {
		goto ac
	}
ad:
	by = m.G1
	if by == 0 {
		goto ae
	}
	ap = I
	aq = X
	ar = Y
af:
	bz = m.G1
	if bz == 0 {
		goto ag
	}
	Z = ap
ah:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(o == 3) != 0 {
		goto ai
	}
aj:
	bD = m.G1
	if bD == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bN = m.G1
	if bN == 1 {
		x = f
		y = d
		z = g
		A = 2
		goto a
	}
	e = as
	goto v
L:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 20
	a6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	C = a7
	D = bb
	n = a8
	U = a9
	ah = ba
	goto M
c:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = N
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = L
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	as = 0
	goto d
N:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	o = bi
	goto O
P:
	p = ah
	goto Q
R:
	if p != 0 {
		I = C
		X = D
		Y = p
		goto ab
	}
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	q = ai
	E = base.B2i32(ai&1 == 0)
	goto S
U:
	m.StepsLeft = b - 1
	bn = Fn5900(m, q)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		J = q
		K = E
		L = p
		N = 0
		goto c
	}
	ak = bn
	goto V
W:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if al&8192 != 0 {
		goto al
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n+12)))
	r = bq
am:
	if h <= r {
		goto an
	}
	V = r
ao:
	br = *(*int32)(unsafe.Add(a, _consts[42]))
	if U != 0 {
		goto ap
	}
	am = 0
aq:
	F = am
	G = V
	H = br
	goto X
al:
	r = int32(uint32(al)>>15) & 127
	goto am
an:
	if h < 0 {
		ap = r
		aq = h
		ar = h
		goto af
	}
	V = h
	goto ao
ap:
	am = r - V
	goto aq
Y:
	m.StepsLeft = b - 1
	bt = Fn3088(m, n, H, F, G)
	a = m.M
	b = m.StepsLeft
	an = 1
	bu = m.G1
	if bu == an {
		J = F
		K = G
		L = H
		N = an
		goto c
	}
	W = bt
	goto Z
aa:
	as = W
	goto d
ac:
	ao = 1
	m.StepsLeft = b - 1
	Fn8600(m, I, 0, ao)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == ao {
		J = I
		K = X
		L = Y
		N = 2
		goto c
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = bA
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3992(m, Z, 16864281, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		J = Z
		K = aq
		L = ar
		N = 3
		goto c
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	P = f
	at = g
	goto x
y:
	au = bO
	goto z
A:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(i == 3) != 0 {
		goto ar
	}
as:
	bS = m.G1
	if bS != 0 {
		goto at
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	av = bT
au:
	t = av
	goto B
ar:
	m.StepsLeft = b - 1
	Fn7563(m, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		x = P
		y = e
		z = g
		A = 3
		goto a
	}
	goto as
at:
	av = P
	goto au
C:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = 8192
	ax = aa & aw
	if t&aw != 0 {
		goto av
	}
	az = c + 12
	bW = *(*int32)(unsafe.Add(a, uint32(az)))
	if ax != 0 {
		goto aw
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aA = bX
ax:
	*(*int32)(unsafe.Add(a, uint32(az))) = bW - aA
	m.StepsLeft = b
	return e
av:
	if ax != 0 {
		goto ay
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ay = bV
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = t&4161536 - ay<<15 | t&-4161537
	m.StepsLeft = b
	return e
ay:
	ay = int32(uint32(aa)>>15) & 127
	goto az
aw:
	aA = int32(uint32(aa)>>15) & 127
	goto ax
D:
	m.StepsLeft = b - 1
	Fn4102(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		x = u
		y = v
		z = w
		A = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3208(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aS, aT, aU, aV, aW, g, aX, aY, aZ, a0, a1, a2, a3, c, K int32
	var L, af, N, O, P, a4, a5, a6, a7, a8, a9, ba, q, bb, bc, ag int32
	var Q, ah, bd, be, t, bf, ai, aj, e, ak, al, k, d, R, l, h int32
	var bg, am, bh, bi, an, bj, u, bk, ao, bl, bm, v, bn, ap, n, bo int32
	var bp, aq, ar, bq, S, br, bs, bt, bu, bv, T, bw, bx, by, r, as int32
	var at, bz, bA, bB, bC, bD, bE, bF, au, bG, av, bH, w, x, bI, aw int32
	var U, bJ, bK, i, bL, V, ax, bM, ay, az, bN, bO, bP, bQ, bR, bS int32
	var W, bT, bU, bV, aA, aB, bW, aC, y, bX, bY, bZ, X, b0, z, aD int32
	var aE, aF, aG, aH, aI, b1, b2, Y, aJ, b3, aK, b4, b5, A, b6, aL int32
	var Z, b7, s, b8, b9, ca, cb, cc, o, cd, ce, cf, cg, ch, ci, B int32
	var aa, ab, ac, ad, aM, cj, ck, cl, cm, cn, co, cp, aN, cq, cr, ae int32
	var cs, aO, ct, cu, aP, cv, cw, cx, cy, cz, cA, cB, p, cC, cD, cE int32
	var aQ, cF, aR, cG, C, D, E, F, G, H, I, J, cH, cI, cJ, cK int32
	var cL, cM, j, cN, cO, cP int32
	f = 0
	aS = m.G1
	if aS == 2 {
		goto e
	}
	c = l0
	K = f
	L = f
	af = f
	N = f
	O = f
	P = f
f:
	a4 = m.G1
	if a4 == 2 {
		goto g
	}
	q = f
h:
	bb = m.G1
	if bb == 0 {
		goto i
	}
	t = af
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	aj = K
	e = t
	ak = N
	al = O
	k = P
l:
	d = aj
	R = L
	l = ak
	h = al
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if bg == 0 {
		goto n
	}
	u = R
o:
	bk = m.G1
	ao = 0
	if base.B2i32(bk == ao)|base.B2i32(q == ao) != 0 {
		goto p
	}
	v = u
q:
	bn = m.G1
	if bn == 0 {
		goto r
	}
	n = v
b:
	bo = m.G1
	bp = m.G1
	if bp != 0 {
		goto s
	}
	aq = base.B2i32(0 <= d+1073741824)
t:
	if aq != 0 {
		goto u
	}
	ar = 1
v:
	if ar != 0 {
		goto w
	}
	y = l
x:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(q == 2) != 0 {
		goto y
	}
	X = c
z:
	b0 = m.G1
	if b0 == 0 {
		goto A
	}
	z = X
	aD = d
	aE = n
	aF = e
	aG = y
	aH = h
	aI = k
B:
	b1 = m.G1
	if b1 == 0 {
		goto C
	}
	Z = aD
D:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(q == 3) != 0 {
		goto E
	}
	aR = z
F:
	cG = m.G1
	if cG == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 28
	aW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = aX
	K = aY
	L = a3
	af = aZ
	N = a0
	O = a1
	P = a2
	goto f
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = J
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = I
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 28
	m.StepsLeft = b
	return 0
g:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	q = ba
	goto h
i:
	bc = m.G0
	ag = 16
	Q = bc - ag
	m.G0 = Q
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ah
	bd = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	m.StepsLeft = b - 1
	be = Fn8587(m, bd)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + ag
	t = base.B2i32(base.B2i32(be != 0) == 0)
	goto j
k:
	if t != 0 {
		z = c
		aD = K
		aE = L
		aF = t
		aG = N
		aH = O
		aI = P
		goto B
	}
	ai = 0
	aj = ai
	e = c + 12
	ak = 1
	al = ai
	k = c + 20
	goto l
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&8192 == 0 {
		goto H
	}
	if uint32(int32(uint32(am)>>15)&127) <= uint32(d) {
		n = e
		goto b
	}
	an = e
I:
	bj = *(*int32)(unsafe.Add(a, uint32(an+h)))
	u = bj
	goto o
H:
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if bh <= d {
		n = R
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	an = bi
	goto I
p:
	m.StepsLeft = b - 1
	bl = Fn8776(m, u)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		C = c
		D = d
		E = u
		F = e
		G = l
		H = h
		I = k
		J = 0
		goto a
	}
	v = bl
	goto q
r:
	ap = base.B2i32(v&-3 == 0)
	if v&-3 == 0 {
		n = ap
		goto b
	}
	d = d + 1
	R = ap
	l = l + 2
	h = h + 4
	goto m
s:
	aq = e
	goto t
u:
	ar = bo
	goto v
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(q == 1) != 0 {
		goto J
	}
	aC = l
K:
	y = aC
	goto x
J:
	S = 0
	br = m.G1
	if br == 2 {
		goto L
	}
	r = d
	as = S
	at = S
M:
	bz = m.G1
	if bz == 2 {
		goto N
	}
	au = S
O:
	bG = m.G1
	if bG == 0 {
		goto P
	}
	w = as
	x = at
Q:
	bI = m.G1
	aw = 0
	if base.B2i32(bI == aw)|base.B2i32(au == aw) != 0 {
		goto R
	}
	i = w
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aB = 1
	bW = m.G1
	if bW == aB {
		C = c
		D = d
		E = n
		F = e
		G = l
		H = h
		I = k
		J = aB
		goto a
	}
	aC = aA
	goto K
L:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	bx = *(*int32)(unsafe.Add(a, uint32(T)+4))
	by = *(*int32)(unsafe.Add(a, uint32(T)+8))
	r = bw
	as = bx
	at = by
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
	W = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(W))) = r
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = x
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 12
	aA = 0
	goto c
N:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	au = bF
	goto O
P:
	av = r >> 31
	bH = *(*int32)(unsafe.Add(a, _consts[22]))
	w = bH
	x = av ^ r - av
	goto Q
R:
	U = 1
	m.StepsLeft = b - 1
	bJ = Fn3251(m, w, U, U)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == U {
		goto U
	}
	i = bJ
	goto S
T:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if V&16384 != 0 {
		goto V
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = x
	ay = V
	az = 1
W:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = az
	if r < 0 {
		goto X
	}
Y:
	aA = i
	goto c
V:
	ax = V&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = ax
	az = x
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(i))) = ay & -8193
	goto Y
y:
	m.StepsLeft = b - 1
	bY = Fn3207(m, c, y)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		C = c
		D = d
		E = n
		F = e
		G = y
		H = h
		I = k
		J = 2
		goto a
	}
	X = bY
	goto z
A:
	m.StepsLeft = b
	return X
C:
	b2 = m.G0
	Y = b2 - 16
	m.G0 = Y
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aJ
	b3 = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	aK = Fn8604(m, b3)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		goto Z
	}
	A = 0
aa:
	m.G0 = Y + 16
	if A&1 != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	b6 = Fn7944(m, A)
	a = m.M
	b = m.StepsLeft
	aL = b6
ac:
	Z = aL
	goto D
Z:
	b4 = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+32)))
	A = b5
	goto aa
ab:
	aL = A<<8 | 14
	goto ac
E:
	s = 0
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	B = z
	aa = Z
	ab = s
	ac = s
	ad = s
	aM = s
ae:
	cj = m.G1
	if cj == 2 {
		goto af
	}
	aN = s
ag:
	cq = m.G1
	if cq == 0 {
		goto ah
	}
	ae = aM
ai:
	cs = m.G1
	aO = 0
	if base.B2i32(cs == aO)|base.B2i32(aN == aO) != 0 {
		goto aj
	}
	aP = B
ak:
	cv = m.G1
	if cv == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cF = m.G1
	if cF == 1 {
		C = z
		D = Z
		E = aE
		F = aF
		G = aG
		H = aH
		I = aI
		J = 3
		goto a
	}
	aR = aQ
	goto F
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 24
	cc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	ce = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+20))
	B = cd
	aa = ce
	ab = cf
	ac = cg
	ad = ch
	aM = ci
	goto ae
am:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ae
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 24
	aQ = 0
	goto d
af:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aN = cp
	goto ag
ah:
	m.StepsLeft = b - 1
	cr = Fn4143(m)
	a = m.M
	b = m.StepsLeft
	ae = cr
	goto ai
aj:
	m.StepsLeft = b - 1
	ct = Fn3842(m, B, aa, ab, ac, ad, ae)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto am
	}
	aP = ct
	goto ak
al:
	aQ = aP
	goto d
G:
	m.StepsLeft = b
	return aR
}
func Fn3321(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ay, az, aA, aB, aC, h, aD, aE, aF, aG, aH, aI, e, i, ab int32
	var ac, K, L, aJ, aK, aL, aM, aN, aO, aP, o, aQ, aR, ad, t, p int32
	var aS, ae, af, ag, aT, u, N, q, j, aU, ah, O, aV, aW, c, aX int32
	var P, ai, aY, Q, v, aj, d, ak, w, x, aZ, a0, al, am, an, R int32
	var S, a1, ao, a2, a3, a4, a5, a6, y, a7, a8, a9, ba, T, U, V int32
	var ap, bb, bc, bd, be, bf, bg, bh, W, bi, bj, k, z, A, f, bk int32
	var aq, bl, bm, bn, bo, X, bp, Y, bq, br, ar, bs, as, at, bt, bu int32
	var bv, bw, bx, by, B, bz, bA, bB, au, av, bC, Z, bD, g, C, r int32
	var s, bE, D, bF, bG, bH, bI, aa, bJ, bK, bL, aw, ax, bM, E, F int32
	var G, H, I, J, bN, bO, bP, bQ, bR, bS, l, bT, bU, bV int32
	n = 0
	ay = m.G1
	if ay == 2 {
		goto f
	}
	e = l0
	i = l1
	ab = n
	ac = n
	K = n
	L = n
g:
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	o = n
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	t = ab
	p = ac
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	u = i
	N = t
	q = K
	j = L
m:
	aU = m.G1
	ah = 0
	if base.B2i32(aU == ah)|base.B2i32(o == ah) != 0 {
		goto n
	}
	c = u
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	d = c
	ak = N
	w = q
	x = j
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
	S = ak
s:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	Z = d
u:
	bD = m.G1
	if bD == 0 {
		ax = Z
		goto v
	}
	g = Z
	C = S
	r = w
	s = x
b:
	bE = m.G1
	if bE != 0 {
		goto w
	}
	D = p + 12
x:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	aa = e
B:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(o == 3) != 0 {
		goto C
	}
	aw = g
D:
	ax = aw
v:
	bM = m.G1
	if bM == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 24
	aC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = aD
	i = aI
	ab = aE
	ac = aF
	K = aG
	L = aH
	goto g
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = J
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = I
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 24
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
	o = aP
	goto i
j:
	aR = m.G0
	ad = aR - 16
	m.G0 = ad
	t = base.B2i32(i&1 == 0)
	p = ad
	goto k
l:
	if t != 0 {
		d = i
		ak = t
		w = K
		x = L
		goto q
	}
	ae = i >> 1
	af = i >> 31
	ag = ae ^ af
	aT = *(*int32)(unsafe.Add(a, _consts[22]))
	u = aT
	N = ag
	q = ag - af
	j = ae
	goto m
n:
	O = 1
	m.StepsLeft = b - 1
	aV = Fn3251(m, u, O, O)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == O {
		E = e
		F = u
		G = N
		H = q
		I = j
		J = 0
		goto a
	}
	c = aV
	goto o
p:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P&16384 != 0 {
		goto F
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = q
	Q = P
	v = 1
G:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = v
	if 0 <= j {
		g = c
		C = Q
		r = v
		s = j
		goto b
	}
	aj = Q & -8193
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	g = c
	C = aj
	r = v
	s = j
	goto b
F:
	ai = P&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	Q = ai
	v = q
	goto G
r:
	a0 = base.B2i32(d == 0)
	if d == 0 {
		R = a0
		goto c
	}
	al = d & 2
	if al != 0 {
		R = al
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = base.B2i32(am&31 == 10)
	if am&31 == 10 {
		g = d
		C = an
		r = w
		s = x
		goto b
	}
	R = an
c:
	S = R
	goto s
t:
	ao = 0
	a2 = m.G1
	if a2 == 2 {
		goto H
	}
	T = e
	U = d
	V = 37
	ap = ao
I:
	bb = m.G1
	if bb == 2 {
		goto J
	}
	W = ao
K:
	bi = m.G1
	if bi == 0 {
		goto L
	}
	z = T
	A = U
	f = ap
M:
	bk = m.G1
	aq = 0
	if base.B2i32(bk == aq)|base.B2i32(W == aq) != 0 {
		goto N
	}
O:
	bm = m.G1
	if bm == 0 {
		goto P
	}
	X = z
Q:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(W == 1) != 0 {
		goto R
	}
	ar = A
S:
	bs = m.G1
	if bs == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = 1
	bC = m.G1
	if bC == av {
		E = e
		F = d
		G = S
		H = w
		I = x
		J = av
		goto a
	}
	Z = au
	goto u
H:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(y)+12))
	T = a7
	U = a8
	V = a9
	ap = ba
	goto I
e:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = at
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(B))) = as
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	au = 0
	goto d
J:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	W = bh
	goto K
L:
	bj = m.G0
	k = bj - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T
	z = k + 12
	A = k + 8
	f = k
	goto M
N:
	m.StepsLeft = b - 1
	Fn5882(m, z, A)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		as = z
		at = 0
		goto e
	}
	goto O
P:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = bo
	goto Q
R:
	Y = 1
	m.StepsLeft = b - 1
	bq = Fn8624(m, X, V, Y, f)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == Y {
		as = X
		at = Y
		goto e
	}
	ar = bq
	goto S
T:
	m.G0 = f + 16
	au = ar
	goto d
w:
	D = C
	goto x
y:
	m.StepsLeft = b - 1
	Fn3319(m, e, g, 0, D)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		E = e
		F = g
		G = D
		H = r
		I = s
		J = 2
		goto a
	}
	goto z
A:
	bI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aa = bI
	goto B
C:
	m.StepsLeft = b - 1
	bK = Fn3266(m, aa)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		E = aa
		F = g
		G = D
		H = r
		I = s
		J = 3
		goto a
	}
	aw = bK
	goto D
E:
	m.G0 = p + 16
	m.StepsLeft = b
	return ax
}
func Fn3623(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, as, at, au, av, aw, o, ax, ay, az, aA, b, U, V, j, aB int32
	var aC, aD, aE, aF, aG, aH, p, aI, aJ, W, f, e, aK, aL, q, X int32
	var aM, d, aN, r, aO, aP, aQ, Y, k, s, aR, Z, A, aS, aa, ab int32
	var aT, aU, ac, ad, aV, B, C, D, E, t, aW, ae, af, aX, aY, aZ int32
	var a0, a1, u, a2, a3, a4, a5, F, G, l, ag, a6, a7, a8, a9, ba int32
	var bb, bc, ah, bd, be, H, I, bf, ai, bg, bh, aj, bi, bj, bk, bl int32
	var bm, bn, bo, v, bp, bq, br, ak, bs, J, bt, g, h, i, bu, K int32
	var bv, bw, bx, by, bz, al, bA, bB, am, an, bC, bD, bE, bF, bG, bH int32
	var bI, ao, bJ, bK, L, bL, bM, N, O, bN, ap, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, aq, bW, bX, bY, ar, bZ, b0, w, x, y, b1, b2, P int32
	var b3, b4, b5, Q, R, S, T, b6, b7, b8, b9, ca, cb, z, cc, cd int32
	var ce int32
	n = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	b = l0
	U = n
	V = n
	j = n
h:
	aB = m.G1
	if aB == 2 {
		goto i
	}
	p = n
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	f = U
	e = V
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	D = b
	E = f
	t = j
n:
	aW = m.G1
	ae = 0
	if base.B2i32(aW == ae)|base.B2i32(p == ae) != 0 {
		goto o
	}
	J = E
p:
	bt = m.G1
	if bt == 0 {
		goto q
	}
	g = D
	h = J
	i = t
a:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	w = g
	x = h
	y = i
c:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	P = w
v:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
x:
	b5 = m.G1
	if b5 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b = ax
	U = aA
	V = ay
	j = az
	goto h
d:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = T
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = S
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	m.StepsLeft = c
	return 0
i:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	p = aH
	goto j
k:
	aJ = m.G0
	W = aJ - 16
	m.G0 = W
	f = base.B2i32(b == 0)
	e = W
	goto l
m:
	if f != 0 {
		g = b
		h = f
		i = j
		goto a
	}
	if b&3 != 0 {
		g = b
		h = f
		i = j
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	if aL&31 != 12 {
		g = b
		h = f
		i = j
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if q&-2 != 17964816 {
		g = b
		h = f
		i = q
		goto a
	}
	X = b + 20
	if q&1 == 0 {
		goto z
	}
	d = X
A:
	if d == 0 {
		w = b
		x = d
		y = q
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+68)))
	r = aN & 16777215
	aO = *(*int32)(unsafe.Add(a, _consts[43]))
	if aO <= r {
		w = b
		x = d
		y = r
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r<<4)+uint32(_consts[44])))
	if aP != d {
		w = b
		x = d
		y = r
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[20]))
	if b == 0 {
		goto e
	}
	if b&3 != 0 {
		goto e
	}
	k = b + 4
b:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if s == 0 {
		goto B
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aR&8220 != 0 {
		goto C
	}
	aa = s
D:
	ab = aa
E:
	aT = *(*int32)(unsafe.Add(a, _consts[19]))
	if d == aT {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ac = aU
G:
	ad = *(*int32)(unsafe.Add(a, uint32(d+68)))
	aV = *(*int32)(unsafe.Add(a, uint32(ad&16777215<<4)+uint32(_consts[45])))
	if ad&16777216 != 0 {
		goto H
	}
	B = 17012825
I:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if aV != 0 {
		goto J
	}
	C = 16967908
K:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	D = C
	E = B
	t = aQ
	goto n
z:
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	d = aM
	goto A
e:
	switch b {
	case 0:
		k = 18723972
		goto b
	default:
	case 2:
		goto L
	case 6:
		goto M
	}
	if b&1 != 0 {
		goto N
	}
	Y = 18725468
O:
	k = Y
	goto b
M:
	k = 18723968
	goto b
L:
	k = 18723964
	goto b
N:
	Y = 18723900
	goto O
B:
	ab = 0
	goto E
C:
	Z = s
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = *(*int32)(unsafe.Add(a, uint32(Z+20)))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if aS&8220 != 0 {
		Z = A
		goto P
	}
	aa = A
	goto D
F:
	ac = 16969503
	goto G
H:
	B = 16957793
	goto I
J:
	C = 17012825
	goto K
o:
	af = 0
	aX = m.G1
	if aX == 2 {
		goto Q
	}
	F = t
	G = 16939916
	l = e
	ag = af
R:
	a6 = m.G1
	if a6 == 2 {
		goto S
	}
	ah = af
T:
	bd = m.G1
	if bd == 0 {
		goto U
	}
	I = ag
V:
	bf = m.G1
	ai = 0
	if base.B2i32(bf == ai)|base.B2i32(ah == ai) != 0 {
		goto W
	}
	aj = l
X:
	bi = m.G1
	if bi == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bs = m.G1
	if bs == 1 {
		Q = D
		R = E
		S = t
		T = 0
		goto d
	}
	J = ak
	goto p
Q:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	F = a2
	G = a3
	l = a4
	ag = a5
	goto R
Z:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(v))) = F
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
	ak = 0
	goto f
S:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ah = bc
	goto T
U:
	be = m.G0
	H = be - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	I = H
	goto V
W:
	m.StepsLeft = c - 1
	bg = Fn7438(m, F, G, l)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto Z
	}
	aj = bg
	goto X
Y:
	m.G0 = I + 16
	ak = aj
	goto f
q:
	m.G0 = e + 16
	m.StepsLeft = c
	return J
r:
	K = 0
	bv = m.G1
	if bv == 2 {
		goto aa
	}
	am = K
	an = K
ab:
	bC = m.G1
	if bC == 2 {
		goto ac
	}
	ao = K
ad:
	bJ = m.G1
	if bJ == 0 {
		goto ae
	}
	N = am
	O = an
af:
	bN = m.G1
	ap = 0
	if base.B2i32(bN == ap)|base.B2i32(ao == ap) != 0 {
		goto ag
	}
ah:
	bP = m.G1
	if bP == 0 {
		goto ai
	}
aj:
	ar = 1
	bZ = m.G1
	if bZ == ar {
		Q = g
		R = h
		S = i
		T = ar
		goto d
	}
	goto s
aa:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(al)))
	bB = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = bB
	an = bA
	goto ab
ak:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = O
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = N
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	goto aj
ac:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	ao = bI
	goto ad
ae:
	bK = m.G0
	L = bK - 16
	m.G0 = L
	bL = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = c - 1
	bM = Fn6056(m, g)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L))) = bM
	N = bL
	O = L
	goto af
ag:
	m.StepsLeft = c - 1
	Fn3992(m, N, 16965376, O)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto ak
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	b2 = *(*int32)(unsafe.Add(a, _consts[2]))
	P = b2
	goto v
w:
	m.StepsLeft = c - 1
	Fn3992(m, P, 16862013, 0)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		Q = P
		R = x
		S = y
		T = 2
		goto d
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ao, ap, aq, ar, as, j, at, au, av, aw, ax, ay, O, f, k int32
	var t, P, Q, az, aA, aB, aC, aD, aE, aF, g, aG, aH, aI, c, u int32
	var v, aJ, aK, aL, R, F, aM, aN, aO, aP, aQ, w, aR, aS, aT, aU int32
	var h, x, S, G, aV, aW, aX, aY, aZ, a0, a1, H, a2, a3, y, a4 int32
	var T, a5, a6, d, a7, I, a8, a9, U, ba, bb, V, bc, W, X, Y int32
	var bd, be, bf, bg, bh, bi, z, bj, bk, bl, J, bm, Z, r, bn, bo int32
	var aa, bp, ab, bq, ac, br, ad, A, B, bs, ae, bt, bu, bv, e, bw int32
	var bx, C, by, s, bz, af, bA, bB, bC, bD, bE, ag, bF, bG, D, ah int32
	var bH, bI, bJ, bK, bL, bM, bN, ai, bO, bP, K, bQ, aj, bR, bS, ak int32
	var bT, bU, bV, bW, bX, bY, bZ, al, b0, b1, b2, am, b3, i, b4, b5 int32
	var b6, b7, L, an, b8, b9, ca, E, cb, l, n, o, p, cc, cd, ce int32
	var cf, cg, ch, q, ci, cj, ck int32
	_ = b9
	N = 0
	ao = m.G1
	if ao == 2 {
		goto h
	}
	O = l0
	f = l1
	k = l2
	t = l3
	P = l4
	Q = N
i:
	az = m.G1
	if az == 2 {
		goto j
	}
	g = N
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	c = O
	u = P
	v = Q
m:
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
o:
	aL = m.G1
	R = 0
	if base.B2i32(aL == R)|base.B2i32(g == R) != 0 {
		goto p
	}
	Z = u
q:
	r = Z
e:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	ab = k
s:
	bq = m.G1
	if bq == 0 {
		goto t
	}
	A = ab
	B = r
u:
	bs = m.G1
	if A != 0 {
		goto v
	}
	ae = 1
w:
	if ae == 0 {
		E = B
		goto b
	}
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	e = B
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	C = A
A:
	by = m.G1
	if by == 0 {
		goto B
	}
	s = C
C:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	i = c
E:
	b4 = m.G1
	if b4 == 0 {
		goto F
	}
G:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	b7 = m.G1
	if b7 == 0 {
		goto J
	}
	L = i
	an = s
K:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	E = e
b:
	cb = m.G1
	if cb == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = at
	f = ay
	k = au
	t = av
	P = aw
	Q = ax
	goto i
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = p
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = v
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 24
	m.StepsLeft = b
	return 0
j:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	g = aF
	goto k
l:
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(f+4)))
	c = aI
	u = 2
	v = aH
	goto m
n:
	switch k {
	case 0:
		r = u
		goto e
	case 1:
		goto O
	default:
	}
	goto o
O:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	r = aK
	goto e
p:
	F = 0
	aM = m.G1
	if aM == 2 {
		goto P
	}
	h = k
	x = t
	S = F
	G = F
Q:
	aV = m.G1
	if aV == 2 {
		goto R
	}
	H = F
S:
	a2 = m.G1
	if a2 == 0 {
		goto T
	}
	y = S
U:
	a4 = m.G1
	T = 0
	if base.B2i32(a4 == T)|base.B2i32(H == T) != 0 {
		goto V
	}
	d = y
W:
	a7 = m.G1
	if a7 != 0 {
		goto X
	}
	I = base.B2i32(h <= 0)
Y:
	a8 = m.G1
	if a8 == 0 {
		goto Z
	}
aa:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(H == 1) != 0 {
		goto ab
	}
ac:
	bb = m.G1
	if bb == 0 {
		goto ad
	}
c:
	bc = m.G1
	if bc == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bm = m.G1
	if bm == 1 {
		l = c
		n = k
		o = u
		p = 0
		goto a
	}
	Z = J
	goto q
P:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	aS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = aR
	x = aU
	S = aS
	G = aT
	goto Q
f:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = Y
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = X
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	J = 0
	goto d
R:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	H = a1
	goto S
T:
	a3 = *(*int32)(unsafe.Add(a, _consts[42]))
	y = a3
	goto U
V:
	m.StepsLeft = b - 1
	a5 = Fn3062(m, y, h)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		W = y
		X = G
		Y = 0
		goto f
	}
	d = a5
	goto W
X:
	I = G
	goto Y
Z:
	if I != 0 {
		goto c
	}
	if x == 0 {
		goto c
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3066(m, d, 0, h, x, d)
	a = m.M
	b = m.StepsLeft
	U = 1
	ba = m.G1
	if ba == U {
		W = d
		X = I
		Y = U
		goto f
	}
	goto ac
ad:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V&-4161537 | h<<15
	J = d
	goto d
ae:
	J = d
	goto d
r:
	m.StepsLeft = b - 1
	bo = Fn3076(m, c, r)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bp = m.G1
	if bp == aa {
		l = c
		n = k
		o = r
		p = aa
		goto a
	}
	ab = bo
	goto s
t:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&8192 != 0 {
		goto af
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ad = br
ag:
	A = base.B2i32(ad != v)
	B = 2
	goto u
af:
	ad = int32(uint32(ac)>>15) & 127
	goto ag
v:
	ae = bs
	goto w
x:
	m.StepsLeft = b - 1
	bu = Fn8776(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		l = c
		n = A
		o = B
		p = 2
		goto a
	}
	e = bu
	goto y
z:
	bx = *(*int32)(unsafe.Add(a, uint32(f+8)))
	C = base.B2i32(bx == 0)
	goto A
B:
	if C != 0 {
		L = c
		an = C
		goto K
	}
	s = f + 4
	goto C
D:
	af = 0
	bA = m.G1
	if bA == 2 {
		goto ah
	}
	D = v
	ah = af
ai:
	bH = m.G1
	if bH == 2 {
		goto aj
	}
	ai = af
ak:
	bO = m.G1
	if bO == 0 {
		goto al
	}
	K = ah
am:
	bQ = m.G1
	aj = 0
	if base.B2i32(bQ == aj)|base.B2i32(ai == aj) != 0 {
		goto an
	}
	ak = D
ao:
	bT = m.G1
	if bT == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b3 = m.G1
	if b3 == 1 {
		l = c
		n = s
		o = e
		p = 3
		goto a
	}
	i = am
	goto E
ah:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 8
	bE = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ag)))
	bG = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	D = bF
	ah = bG
	goto ai
aq:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(al))) = D
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = K
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 8
	am = 0
	goto g
aj:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ai = bN
	goto ak
al:
	bP = *(*int32)(unsafe.Add(a, _consts[42]))
	K = bP
	goto am
an:
	m.StepsLeft = b - 1
	bR = Fn3062(m, K, D)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto aq
	}
	ak = bR
	goto ao
ap:
	am = ak
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	if i == 0 {
		E = e
		goto b
	}
	if i&3 != 0 {
		E = e
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn4466(m, f, i)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		l = i
		n = s
		o = e
		p = 4
		goto a
	}
	goto I
J:
	m.StepsLeft = b
	return e
L:
	m.StepsLeft = b - 1
	b9 = Fn3125(m, L)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		l = L
		n = an
		o = e
		p = 5
		goto a
	}
	goto M
N:
	m.StepsLeft = b
	return E
}
func Fn3778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bO, bP, bQ, bR, bS, w, bT, bU, bV, bW, bX, aO, f, c, x, aP int32
	var bY, bZ, b0, b1, b2, b3, b4, g, b5, b6, aQ, G, j, b7, b8, b9 int32
	var aR, ad, ca, cb, cc, cd, ce, H, cf, cg, ch, ci, h, I, aS, ae int32
	var cj, ck, cl, cm, cn, co, cp, af, cq, cr, J, cs, aT, ct, cu, d int32
	var cv, ag, cw, cx, aU, cy, cz, aV, cA, aW, aX, aY, cB, cC, cD, cE int32
	var cF, cG, K, cH, cI, cJ, ah, cK, aZ, L, cL, cM, N, O, cN, cO int32
	var cP, cQ, cR, cS, P, cT, cU, cV, cW, Q, ai, aj, ak, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, a0, a1, c5, c6, a2, c7, c8, c9, da, db, dc int32
	var dd, R, de, df, dg, a3, a4, dh, al, di, dj, a5, a6, a7, am, a8 int32
	var dk, dl, dm, i, k, l, dn, a9, do, n, dp, dq, dr, ds, dt, S int32
	var du, dv, dw, dx, an, ba, bb, bc, dy, dz, dA, dB, dC, dD, dE, ao int32
	var dF, dG, bd, T, ap, dH, be, bf, bg, o, p, bh, aq, U, bi, dI int32
	var bj, dJ, ar, bk, V, y, as, at, z, A, au, av, dK, bl, bm, dL int32
	var dM, W, bn, dN, aw, dO, X, ax, dP, dQ, bo, dR, bp, bq, br, dS int32
	var dT, dU, dV, dW, dX, Y, dY, dZ, d0, bs, d1, ay, d2, az, d3, bt int32
	var d4, B, bu, d5, d6, d7, aA, d8, aB, d9, e, ea, eb, ec, ed, ee int32
	var C, ef, eg, eh, ei, ej, aC, aD, bv, bw, bx, ek, el, em, en, eo int32
	var ep, eq, aE, er, es, by, aF, aG, et, bz, bA, bB, bC, q, aH, aI int32
	var aJ, bD, eu, bE, ev, aK, bF, Z, aL, aM, D, aN, ew, bG, bH, ex int32
	var ey, aa, ez, ab, eA, bI, eB, bJ, eC, bK, bL, eD, eE, eF, eG, eH int32
	var eI, E, eJ, eK, eL, bM, eM, bN, ac, eN, eO, eP, eQ, r, s, t int32
	var u, v, eR, eS, eT, eU, eV, eW, F, eX, eY, eZ int32
	_ = eO
	bO = m.G1
	if bO == 2 {
		goto o
	}
	aO = l0
	f = l1
	c = l2
	x = l3
	aP = l4
p:
	bY = m.G1
	if bY == 2 {
		goto q
	}
	g = 0
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	G = aO
	j = aP
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
v:
	b9 = m.G1
	aR = 0
	if base.B2i32(b9 == aR)|base.B2i32(g == aR) != 0 {
		goto w
	}
	aZ = G
x:
	L = aZ
f:
	cL = m.G1
	if cL == 0 {
		goto y
	}
	N = L
	O = x
z:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	al = N
B:
	di = m.G1
	if di == 0 {
		goto C
	}
	am = al
	a8 = O
D:
	dk = m.G1
	if dk == 0 {
		goto E
	}
	i = am
	k = f
	l = a8
F:
	dn = m.G1
	if l != 0 {
		goto G
	}
	a9 = 1
H:
	if a9 != 0 {
		goto I
	}
	az = c
J:
	d3 = m.G1
	bt = 1
	d4 = m.G1
	if d4 != 0 {
		goto K
	}
	B = base.B2i32(az != bt)
L:
	if B != 0 {
		goto M
	}
	bu = bt
N:
	if bu != 0 {
		goto O
	}
	aB = B
P:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
	bN = aB
R:
	ac = bN
g:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
h:
	eQ = m.G1
	if eQ == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 20
	bS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(w)))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aO = bT
	f = bU
	c = bV
	x = bW
	aP = bX
	goto p
a:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = v
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(F))) = r
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 20
	m.StepsLeft = b
	return 0
q:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	g = b4
	goto r
s:
	b6 = m.G0
	aQ = b6 - 16
	m.G0 = aQ
	G = 2
	j = aQ
	goto t
u:
	switch c {
	case 0:
		L = G
		goto f
	case 1:
		goto U
	default:
	}
	goto v
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	L = b8
	goto f
w:
	ad = 0
	ca = m.G1
	if ca == 2 {
		goto V
	}
	h = c
	I = x
	aS = ad
	ae = ad
W:
	cj = m.G1
	if cj == 2 {
		goto X
	}
	af = ad
Y:
	cq = m.G1
	if cq == 0 {
		goto Z
	}
	J = aS
aa:
	cs = m.G1
	aT = 0
	if base.B2i32(cs == aT)|base.B2i32(af == aT) != 0 {
		goto ab
	}
	d = J
ac:
	cv = m.G1
	if cv != 0 {
		goto ad
	}
	ag = base.B2i32(h <= 0)
ae:
	cw = m.G1
	if cw == 0 {
		goto af
	}
ag:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(af == 1) != 0 {
		goto ah
	}
ai:
	cz = m.G1
	if cz == 0 {
		goto aj
	}
d:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cK = m.G1
	if cK == 1 {
		r = G
		s = f
		t = c
		u = x
		v = 0
		goto a
	}
	aZ = ah
	goto x
V:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	cg = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = cf
	I = ci
	aS = cg
	ae = ch
	goto W
i:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aY
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aX
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	ah = 0
	goto e
X:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	af = cp
	goto Y
Z:
	cr = *(*int32)(unsafe.Add(a, _consts[42]))
	J = cr
	goto aa
ab:
	m.StepsLeft = b - 1
	ct = Fn3062(m, J, h)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		aW = J
		aX = ae
		aY = 0
		goto i
	}
	d = ct
	goto ac
ad:
	ag = ae
	goto ae
af:
	if ag != 0 {
		goto d
	}
	if I == 0 {
		goto d
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3066(m, d, 0, h, I, d)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cy = m.G1
	if cy == aU {
		aW = d
		aX = ag
		aY = aU
		goto i
	}
	goto ai
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if aV&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV&-4161537 | h<<15
	ah = d
	goto e
ak:
	ah = d
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	cM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	N = cM
	O = j + 12
	goto z
A:
	cO = m.G1
	if cO == 2 {
		goto al
	}
	Q = N
	ai = 141
	aj = 1
	ak = O
am:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto an
	}
	a0 = 0
ao:
	if base.B2i32(cX == 0)|base.B2i32(a0 == 0) != 0 {
		goto ap
	}
	a2 = Q
aq:
	c7 = m.G1
	if c7 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a4 = 1
	dh = m.G1
	if dh == a4 {
		r = N
		s = f
		t = c
		u = O
		v = a4
		goto a
	}
	al = a3
	goto B
al:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 16
	cS = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(P)))
	cU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = cT
	ai = cU
	aj = cV
	ak = cW
	goto am
as:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ak
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	a3 = 0
	goto j
an:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	a0 = c4
	goto ao
ap:
	a1 = 1
	m.StepsLeft = b - 1
	c5 = Fn8648(m, Q, ai, aj, ak, a1)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == a1 {
		goto as
	}
	a2 = c5
	goto aq
ar:
	a3 = a2
	goto j
C:
	dj = *(*int32)(unsafe.Add(a, uint32(f+12)))
	a5 = -3
	a6 = 0
	a7 = base.B2i32(dj&a5 != a6)
	am = a7 ^ base.B2i32(al&a5 != a6)
	a8 = a7
	goto D
E:
	if am != 0 {
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	i = dm
	k = dl
	l = base.B2i32(c < 2)
	goto F
G:
	a9 = dn
	goto H
I:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 2) != 0 {
		goto at
	}
	ay = c
au:
	d2 = m.G1
	if d2 == 0 {
		ac = ay
		goto g
	}
	az = ay
	goto J
at:
	n = 0
	dp = m.G1
	if dp == 2 {
		goto av
	}
	an = i
	ba = n
	bb = n
	bc = n
aw:
	dy = m.G1
	if dy == 2 {
		goto ax
	}
	ao = n
ay:
	dF = m.G1
	if dF == 0 {
		goto az
	}
	o = an
	p = ba
	bh = n
	aq = bb
	U = bc
	bi = n
aA:
	dI = m.G1
	if dI == 0 {
		goto aB
	}
	au = o
	av = p
aC:
	dK = m.G1
	bl = 0
	if base.B2i32(dK == bl)|base.B2i32(ao == bl) != 0 {
		goto aD
	}
aE:
	dM = m.G1
	if dM == 0 {
		goto aF
	}
	W = au
	bn = av
aG:
	dN = m.G1
	if dN != 0 {
		goto aH
	}
	aw = U + 12
aI:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ao == 1) != 0 {
		goto aJ
	}
	bo = W
aK:
	dR = m.G1
	if dR == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d1 = m.G1
	if d1 == 1 {
		r = i
		s = k
		t = c
		u = l
		v = 2
		goto a
	}
	ay = bs
	goto au
av:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(S)))
	dv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(S)+12))
	an = du
	ba = dv
	bb = dx
	bc = dw
	goto aw
l:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = br
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bp
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aq
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bs = 0
	goto k
ax:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	ao = dE
	goto ay
az:
	dG = m.G0
	bd = 16
	T = dG - bd
	m.G0 = T
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = an
	dH = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	be = *(*int32)(unsafe.Add(a, uint32(dH+bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = bf & 2147418113
	o = be
	p = bg
	bh = base.B2i32(bg == 858980353)
	aq = ap
	U = T
	bi = bf
	goto aA
aB:
	if bh != 0 {
		z = o
		A = p
		goto b
	}
	if p == 1145307137 {
		z = o
		A = p
		goto b
	}
	if bi&2 == 0 {
		goto aM
	}
	V = o
	y = p
aN:
	if y == 858980353 {
		z = V
		A = y
		goto b
	}
	as = base.B2i32(y == 1145307137)
	if y == 1145307137 {
		z = V
		A = as
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(V-4)))
	if at != 0 {
		W = at
		bn = as
		goto aG
	}
	z = at
	A = as
b:
	au = z
	av = A
	goto aC
aM:
	bj = o
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bj-4)))
	ar = dJ & -4
	bk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bk&2 == 0 {
		bj = ar
		goto aO
	}
	V = ar
	y = bk & 2147418113
	goto aN
aD:
	bm = 0
	m.StepsLeft = b - 1
	Fn8613(m, 16845341, 2, bm)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bp = au
		bq = av
		br = bm
		goto l
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	aw = bn
	goto aI
aJ:
	X = 1
	ax = 0
	m.StepsLeft = b - 1
	dP = Fn8775(m, aq, W, X, aw, ax, ax, ax, X)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == X {
		bp = W
		bq = aw
		br = X
		goto l
	}
	bo = dP
	goto aK
aL:
	m.G0 = U + 16
	bs = bo
	goto k
K:
	B = az
	goto L
M:
	bu = d3
	goto N
O:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 3) != 0 {
		goto aP
	}
	aA = B
aQ:
	d8 = m.G1
	if d8 == 0 {
		ac = aA
		goto g
	}
	aB = aA
	goto P
aP:
	m.StepsLeft = b - 1
	d6 = Fn8776(m, i)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		r = i
		s = k
		t = B
		u = l
		v = 3
		goto a
	}
	aA = d6
	goto aQ
Q:
	e = 0
	ea = m.G1
	if ea == 2 {
		goto aR
	}
	aC = e
	aD = e
	bv = e
	bw = e
	bx = e
aS:
	ek = m.G1
	if ek == 2 {
		goto aT
	}
	aE = e
aU:
	er = m.G1
	if er == 0 {
		goto aV
	}
	bC = e
	q = bv
	aH = bw
	aI = e
	aJ = bx
	bD = e
aW:
	eu = m.G1
	if eu == 0 {
		goto aX
	}
	aN = q
aY:
	ew = m.G1
	bG = 0
	if base.B2i32(ew == bG)|base.B2i32(aE == bG) != 0 {
		goto aZ
	}
a0:
	ey = m.G1
	if ey == 0 {
		goto a1
	}
	aa = aN
a2:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(aE == 1) != 0 {
		goto a3
	}
	bJ = aa
a4:
	eC = m.G1
	if eC == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eM = m.G1
	if eM == 1 {
		r = i
		s = k
		t = aB
		u = l
		v = 4
		goto a
	}
	bN = bM
	goto R
aR:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 20
	ee = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(C)))
	eg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aC = ef
	aD = eg
	bv = eh
	bw = ej
	bx = ei
	goto aS
n:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = bL
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aC
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aH
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 20
	bM = 0
	goto m
aT:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aE = eq
	goto aU
aV:
	es = m.G0
	by = 16
	aF = es - by
	m.G0 = aF
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	et = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	bz = *(*int32)(unsafe.Add(a, uint32(et+by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = bA & 2147418113
	bC = base.B2i32(bB == 858980353)
	q = bz
	aH = aG
	aI = bB
	aJ = aF
	bD = bA
	goto aW
aX:
	if bC != 0 {
		D = q
		goto c
	}
	if aI == 1145307137 {
		D = q
		goto c
	}
	if bD&2 == 0 {
		goto a6
	}
	Z = q
	aL = aI
a7:
	if aL == 858980353 {
		D = Z
		goto c
	}
	if aL == 1145307137 {
		D = Z
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(Z-4)))
	if aM != 0 {
		aa = aM
		goto a2
	}
	D = aM
c:
	aN = D
	goto aY
a6:
	bE = q
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bE-4)))
	aK = ev & -4
	bF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bF&2 == 0 {
		bE = aK
		goto a8
	}
	Z = aK
	aL = bF & 2147418113
	goto a7
aZ:
	bH = 0
	m.StepsLeft = b - 1
	Fn8613(m, 16845341, 2, bH)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bK = aN
		bL = bH
		goto n
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	ab = 0
	m.StepsLeft = b - 1
	eA = Fn8775(m, aH, aa, aC, aD, ab, ab, ab, ab)
	a = m.M
	b = m.StepsLeft
	bI = 1
	eB = m.G1
	if eB == bI {
		bK = aa
		bL = bI
		goto n
	}
	bJ = eA
	goto a4
a5:
	m.G0 = aJ + 16
	bM = bJ
	goto m
S:
	m.StepsLeft = b - 1
	eO = Fn3076(m, k, ac)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		r = i
		s = k
		t = ac
		u = l
		v = 5
		goto a
	}
	goto h
T:
	m.G0 = j + 16
	m.StepsLeft = b
	return 2
}
func Fn3862(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ak, al, am, an, ao, k, ap, aq, ar, as, at, c, l, A, X int32
	var n, au, av, aw, ax, ay, az, aA, g, aB, h, aC, N, Y, Z, O int32
	var d, e, o, aD, B, P, Q, aE, aa, aF, aG, ab, aH, ac, aI, f int32
	var C, aJ, i, D, E, aK, R, aL, aM, aN, aO, aP, F, aQ, aR, aS int32
	var aT, S, T, U, V, aU, aV, aW, aX, aY, aZ, a0, a1, ad, ae, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, G, bb, bc, bd, af, be, bf, p int32
	var q, r, s, bg, bh, bi, H, I, J, K, bj, bk, L, bl, bm, bn int32
	var W, ag, ah, ai, aj, bo, bp, bq, t, u, v, w, x, y, br, bs int32
	var bt, bu, bv, bw, z, bx, by, bz int32
	_ = a2
	j = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	c = l0
	l = j
	A = j
	X = j
	n = j
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	g = j
h:
	aB = m.G1
	if aB != 0 {
		goto i
	}
	h = base.B2i32(c == 0)
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	O = l
	d = A
	e = h
	o = n
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	Q = O
n:
	aE = m.G1
	aa = 0
	if base.B2i32(aE == aa)|base.B2i32(g == aa) != 0 {
		goto o
	}
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	ab = Q
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	i = ab
	D = e
	E = o
t:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
v:
	bf = m.G1
	if bf == 0 {
		goto w
	}
	p = i
	q = d
	r = D
	s = E
b:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	H = p
	I = q
	J = r
	K = s
c:
	bj = m.G1
	if bj == 0 {
		goto A
	}
	L = c
B:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bn = m.G1
	if bn == 0 {
		goto E
	}
	W = L
	ag = H
	ah = I
	ai = J
	aj = K
F:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	bq = m.G1
	if bq == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = ap
	l = aq
	A = at
	X = ar
	n = as
	goto f
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = y
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(z))) = t
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = v
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 20
	m.StepsLeft = b
	return 0
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	g = aA
	goto h
i:
	h = X
	goto j
k:
	if h != 0 {
		p = l
		q = A
		r = h
		s = n
		goto b
	}
	if c&3 != 0 {
		p = l
		q = A
		r = h
		s = n
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N&31 != 12 {
		p = l
		q = N
		r = h
		s = n
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Z = Y & -2
	O = Z
	d = N
	e = Z
	o = Y
	goto l
m:
	B = O
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17964976 {
		ab = B
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if P != 0 {
		B = P
		goto J
	}
	Q = P
	goto n
o:
	m.StepsLeft = b - 1
	Fn4018(m, e, 17964976)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		t = c
		u = Q
		v = d
		w = e
		x = o
		y = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ac = c + 20
	if o&1 == 0 {
		goto K
	}
	f = ac
L:
	if f == 0 {
		H = f
		I = d
		J = e
		K = o
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if C == 10 {
		H = f
		I = d
		J = e
		K = C
		goto c
	}
	if d&2048 != 0 {
		W = c
		ag = f
		ah = d
		ai = e
		aj = C
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[46]))
	i = f
	D = aJ
	E = C
	goto t
K:
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	f = aI
	goto L
u:
	R = 0
	aL = m.G1
	if aL == 2 {
		goto M
	}
	S = E
	T = D
	U = R
	V = R
N:
	aU = m.G1
	aV = m.G1
	if aV == 2 {
		goto O
	}
	ad = R
P:
	if base.B2i32(aU == 0)|base.B2i32(ad == 0) != 0 {
		goto Q
	}
R:
	a4 = m.G1
	if a4 == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = 1
	be = m.G1
	if be == af {
		t = c
		u = i
		v = d
		w = D
		x = E
		y = af
		goto a
	}
	goto v
M:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	aR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	S = aQ
	T = aR
	U = aS
	V = aT
	goto N
S:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ae
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(G))) = S
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = V
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	goto d
O:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	ad = a1
	goto P
Q:
	ae = 0
	m.StepsLeft = b - 1
	a2 = Fn8636(m, S, T, U, V, 10, ae)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto S
	}
	goto R
w:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = 0
	*(*int64)(unsafe.Add(a, uint32(i+20))) = 42949672970
	*(*int64)(unsafe.Add(a, uint32(i+12))) = 8589934592
	m.StepsLeft = b
	return c
x:
	m.StepsLeft = b - 1
	Fn4019(m, c, 16823512)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		t = c
		u = p
		v = q
		w = r
		x = s
		y = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	L = bk
	goto B
C:
	m.StepsLeft = b - 1
	Fn3992(m, L, 16823475, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		t = L
		u = H
		v = I
		w = J
		x = K
		y = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn4102(m, W)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		t = W
		u = ag
		v = ah
		w = ai
		x = aj
		y = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, a5, a6, a7, a8, a9, t, ba, bb, bc, bd, be, i, j, c, as int32
	var B, bf, bg, bh, bi, bj, bk, bl, f, bm, C, bn, bo, at, O, au int32
	var bp, av, aw, ax, bq, ay, br, bs, D, d, P, g, bt, az, Q, bu int32
	var bv, bw, bx, by, u, bz, bA, bB, bC, bD, R, S, E, aA, aB, bE int32
	var bF, bG, bH, bI, bJ, bK, aC, bL, bM, T, aD, bN, bO, bP, U, V int32
	var bQ, aE, bR, bS, aF, bT, bU, bV, bW, bX, bY, bZ, v, b0, b1, b2 int32
	var aG, b3, e, b4, aH, b5, b6, W, X, b7, F, b8, b9, ca, cb, cc int32
	var k, cd, ce, cf, cg, ch, ci, Y, G, Z, w, aa, aI, cj, ck, cl int32
	var cm, cn, co, cp, ab, cq, cr, h, ac, H, ad, x, cs, aJ, ae, ct int32
	var aK, aL, cu, cv, af, cw, aM, ag, ah, cx, cy, aN, cz, aO, cA, aP int32
	var aQ, aR, aS, cB, cC, cD, cE, cF, cG, l, cH, cI, cJ, aT, aU, cK int32
	var aV, cL, cM, y, cN, I, cO, cP, z, cQ, cR, J, cS, cT, cU, cV int32
	var cW, cX, ai, cY, cZ, c0, K, aj, ak, c1, c2, c3, c4, c5, c6, c7 int32
	var al, c8, aW, c9, da, db, aX, dc, dd, aY, de, df, dg, dh, di, dj int32
	var am, dk, dl, dm, dn, do, L, an, ao, ap, aq, dp, aZ, dq, dr, a0 int32
	var a1, a2, a3, a4, ds, dt, ar, du, dv, dw, n, o, p, q, r, s int32
	var dx, dy, dz, dA, dB, dC, A, dD, dE, dF int32
	_ = db
	N = 0
	a5 = m.G1
	if a5 == 2 {
		goto g
	}
	i = l0
	j = l1
	c = l2
	as = N
	B = N
h:
	bf = m.G1
	if bf == 2 {
		goto i
	}
	f = N
j:
	bm = m.G1
	if bm != 0 {
		goto k
	}
	C = base.B2i32(uint32(i-3) <= 4294967293)
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	D = i
	d = j
	P = C
	g = B
n:
	bt = m.G1
	az = 0
	if base.B2i32(bt == az)|base.B2i32(f == az) != 0 {
		goto o
	}
	e = D
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	X = P
r:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	aV = X
t:
	cL = m.G1
	if cL == 0 {
		goto u
	}
	y = aV
v:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	z = e
x:
	cQ = m.G1
	if cQ == 0 {
		goto y
	}
	J = c
z:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	do = m.G1
	if do == 0 {
		goto C
	}
	L = z
	an = d
	ao = J
	ap = y
	aq = g
D:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
F:
	dr = m.G1
	if dr == 0 {
		goto G
	}
	a0 = L
	a1 = an
	a2 = ao
	a3 = ap
	a4 = aq
H:
	ds = m.G1
	if ds == 0 {
		goto I
	}
	ar = a0
J:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(f == 5) != 0 {
		goto K
	}
L:
	dw = m.G1
	if dw == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	be = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = ba
	j = be
	c = bb
	as = bc
	B = bd
	goto h
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = s
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(A))) = n
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = r
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 20
	m.StepsLeft = b
	return 0
i:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	f = bl
	goto j
k:
	C = as
	goto l
m:
	if C != 0 {
		L = i
		an = j
		ao = c
		ap = C
		aq = B
		goto D
	}
	bo = m.G0
	at = 16
	O = bo - at
	m.G0 = O
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = au
	bp = *(*int32)(unsafe.Add(a, uint32(au+8)))
	m.StepsLeft = b - 1
	av = Fn8587(m, bp)
	a = m.M
	b = m.StepsLeft
	m.G0 = O + at
	aw = base.B2i32(base.B2i32(av != 0) == 0)
	if base.B2i32(av != 0) == 0 {
		a0 = i
		a1 = j
		a2 = c
		a3 = aw
		a4 = B
		goto H
	}
	ax = 2
	if uint32(ax) <= uint32(i) {
		goto N
	}
	ay = ax
O:
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	bs = *(*int32)(unsafe.Add(a, _consts[47]))
	D = bs
	d = br
	P = aw
	g = ay
	goto n
N:
	bq = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ay = bq
	goto O
o:
	Q = 0
	bu = m.G1
	if bu == 2 {
		goto P
	}
	R = D
	S = 8
	E = 17965208
	aA = Q
	aB = Q
Q:
	bE = m.G1
	if bE == 2 {
		goto R
	}
	aC = Q
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
	U = aA
	V = aB
U:
	bQ = m.G1
	aE = 0
	if base.B2i32(bQ == aE)|base.B2i32(aC == aE) != 0 {
		goto V
	}
	aF = E
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b3 = m.G1
	if b3 == 1 {
		n = D
		o = d
		p = c
		q = P
		r = g
		s = 0
		goto a
	}
	e = aG
	goto p
P:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	R = bz
	S = bA
	E = bB
	aA = bD
	aB = bC
	goto Q
Y:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = U
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
	aG = 0
	goto b
R:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aC = bK
	goto S
T:
	bM = m.G0
	T = bM - 16
	m.G0 = T
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aD
	bN = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+12)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+328)))
	U = bP
	V = T
	goto U
V:
	m.StepsLeft = b - 1
	bR = Fn4473(m, U, R, S, E)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto Y
	}
	aF = bR
	goto W
X:
	m.G0 = V + 16
	aG = aF
	goto b
q:
	aH = e + 20
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if b5&1 == 0 {
		goto Z
	}
	W = aH
aa:
	*(*int32)(unsafe.Add(a, uint32(W))) = 10
	X = W
	goto r
Z:
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	W = b6
	goto aa
s:
	F = 0
	b8 = m.G1
	if b8 == 2 {
		goto ab
	}
	Y = e
	G = 3281
	Z = F
	w = 2171
	aa = d
	aI = F
ac:
	cj = m.G1
	if cj == 2 {
		goto ad
	}
	ab = F
ae:
	cq = m.G1
	if cq == 0 {
		goto af
	}
	H = Y
	ad = Z
	x = aI
ag:
	cs = m.G1
	if H != 0 {
		goto ah
	}
	aJ = 1
ai:
	ae = 0
	ct = m.G1
	if base.B2i32(ct == ae)|base.B2i32(ab == ae) != 0 {
		goto aj
	}
	aK = ae
ak:
	if aK != 0 {
		goto al
	}
	af = ad
am:
	cw = m.G1
	if cw == 0 {
		goto an
	}
	ag = H
	ah = G
ao:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(ab == 1) != 0 {
		goto ap
	}
	aO = w
aq:
	cA = m.G1
	if cA == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aU = 1
	cK = m.G1
	if cK == aU {
		n = e
		o = d
		p = c
		q = X
		r = g
		s = aU
		goto a
	}
	aV = aT
	goto t
ab:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 24
	cc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	ce = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Y = cd
	G = ce
	Z = cf
	w = cg
	aa = ch
	aI = ci
	goto ac
d:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aS
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
	aT = 0
	goto c
ad:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	ab = cp
	goto ae
af:
	cr = m.G0
	h = cr - 32
	m.G0 = h
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	H = base.B2i32(w == ac)
	ad = ac
	x = h
	goto ag
ah:
	aJ = cs
	goto ai
aj:
	aK = aJ
	goto ak
al:
	aL = 0
	m.StepsLeft = b - 1
	cu = Fn6412(m, w, aa, aL, -1)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aP = H
		aQ = G
		aR = ad
		aS = aL
		goto d
	}
	af = cu
	goto am
an:
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = aM
	ag = x + 8
	ah = aM
	goto ao
ap:
	m.StepsLeft = b - 1
	cy = Fn8783(m, 4742, ag, af, ah)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cz = m.G1
	if cz == aN {
		aP = ag
		aQ = ah
		aR = af
		aS = aN
		goto d
	}
	aO = cy
	goto aq
ar:
	m.G0 = x + 32
	aT = aO
	goto c
u:
	cM = *(*int32)(unsafe.Add(a, _consts[48]))
	y = cM
	goto v
w:
	I = 0
	m.StepsLeft = b - 1
	cO = Fn3844(m, c, e, y, I, I, I, g, I)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		n = e
		o = d
		p = c
		q = y
		r = g
		s = 2
		goto a
	}
	z = cO
	goto x
y:
	cR = *(*int32)(unsafe.Add(a, _consts[49]))
	J = cR
	goto z
A:
	cT = m.G1
	if cT == 2 {
		goto as
	}
	K = z
	aj = J
	ak = d
at:
	c1 = m.G1
	if c1 == 2 {
		goto au
	}
	al = 0
av:
	c8 = m.G1
	aW = 0
	if base.B2i32(c8 == aW)|base.B2i32(al == aW) != 0 {
		goto aw
	}
ax:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(al == 1) != 0 {
		goto ay
	}
az:
	dd = m.G1
	if dd == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dn = m.G1
	if dn == 1 {
		n = z
		o = d
		p = J
		q = y
		r = g
		s = 3
		goto a
	}
	goto B
as:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	K = cY
	aj = cZ
	ak = c0
	goto at
f:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aY
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(am))) = K
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ak
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 12
	goto e
au:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	al = c7
	goto av
aw:
	m.StepsLeft = b - 1
	Fn8497(m, K)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aY = 0
		goto f
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	db = Fn8500(m, K, aj, ak)
	a = m.M
	b = m.StepsLeft
	aX = 1
	dc = m.G1
	if dc == aX {
		aY = aX
		goto f
	}
	goto az
C:
	m.StepsLeft = b
	return z
E:
	aZ = 1
	m.StepsLeft = b - 1
	Fn8600(m, L, aZ, 2)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == aZ {
		n = L
		o = an
		p = ao
		q = ap
		r = aq
		s = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = dt
	goto J
K:
	m.StepsLeft = b - 1
	Fn3992(m, ar, 16854011, 0)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		n = ar
		o = a1
		p = a2
		q = a3
		r = a4
		s = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bi, bj, bk, bl, bm, e, bn, bo, bp, bq, br, bs, bt, c, d int32
	var V, as, at, W, X, bu, bv, bw, bx, by, bz, bA, k, bB, bC, au int32
	var E, f, bD, Y, av, bE, aw, Z, ax, bF, bG, F, q, aa, bH, ay int32
	var ab, bI, bJ, bK, bL, bM, az, bN, bO, l, aA, bP, bQ, bR, bS, bT int32
	var bU, bV, ac, bW, aB, G, aC, bX, H, bY, aD, bZ, b0, ad, b1, r int32
	var aE, b2, b3, ae, b4, b5, aF, b6, aG, b7, aH, aI, aJ, b8, b9, ca int32
	var cb, cc, cd, aK, ce, cf, cg, af, ch, ag, ci, aL, aM, aN, cj, I int32
	var aO, aP, aQ, aR, aS, g, ah, h, ck, cl, J, n, cm, ai, cn, co int32
	var aT, cp, aU, aV, cq, aW, aX, s, t, cr, cs, ct, cu, cv, cw, aY int32
	var cx, cy, K, aj, cz, cA, cB, cC, cD, cE, cF, cG, aZ, a0, cH, cI int32
	var a1, cJ, cK, cL, cM, cN, cO, cP, a2, cQ, cR, cS, a3, cT, a4, cU int32
	var cV, L, cW, ak, cX, cY, cZ, c0, c1, u, c2, c3, c4, c5, c6, o int32
	var i, N, a5, a6, c7, c8, c9, da, db, dc, dd, v, de, df, al, am int32
	var dg, dh, w, an, di, a7, dj, dk, a8, dl, O, dm, dn, P, do, dp int32
	var a9, dq, ba, bb, bc, dr, ao, ds, dt, du, dv, dw, Q, R, dx, dy int32
	var dz, ap, dA, dB, dC, dD, S, T, U, dE, dF, dG, dH, dI, dJ, x int32
	var dK, dL, dM, bd, dN, aq, dO, ar, be, bf, bg, bh, dP, dQ, dR, y int32
	var z, A, B, C, D, dS, dT, dU, dV, dW, dX, j, dY, dZ, d0 int32
	_ = dB
	p = 0
	bi = m.G1
	if bi == 2 {
		goto i
	}
	c = l0
	d = l1
	V = l2
	as = p
	at = p
	W = p
	X = p
j:
	bu = m.G1
	if bu == 2 {
		goto k
	}
	k = p
l:
	bB = m.G1
	if bB == 0 {
		goto m
	}
	E = as
	f = at
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	F = E
	q = W
	aa = X
p:
	bH = m.G1
	ay = 0
	if base.B2i32(bH == ay)|base.B2i32(k == ay) != 0 {
		goto q
	}
	ag = aa
r:
	ci = m.G1
	if ci == 0 {
		g = F
		ah = q
		h = ag
		goto e
	}
	aL = F
	aM = q
	aN = ag
s:
	cj = m.G1
	if cj == 0 {
		goto t
	}
	aQ = aL
	aR = aM
	aS = aN
u:
	g = aQ
	ah = aR
	h = aS
e:
	ck = m.G1
	if ck == 0 {
		goto v
	}
	J = c
	n = ah
w:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
	aT = J
y:
	cp = m.G1
	if cp == 0 {
		goto z
	}
	s = aT
	t = g
A:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
	a4 = d
C:
	cU = m.G1
	if cU == 0 {
		goto D
	}
	L = a4
E:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	aq = t
G:
	dO = m.G1
	if dO == 0 {
		goto H
	}
	ar = s
	be = L
	bf = aq
	bg = n
	bh = h
I:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(k == 4) != 0 {
		goto J
	}
K:
	dR = m.G1
	if dR == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 28
	bm = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bn
	d = bt
	V = bo
	as = bp
	at = bq
	W = br
	X = bs
	goto j
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = D
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = C
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 28
	m.StepsLeft = b
	return 0
k:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	k = bA
	goto l
m:
	bC = m.G0
	au = bC - 16
	m.G0 = au
	E = base.B2i32(c <= 0)
	f = au
	goto n
o:
	if E != 0 {
		aL = E
		aM = W
		aN = X
		goto s
	}
	Y = 2
	av = *(*int32)(unsafe.Add(a, uint32(c<<(uint(Y)%32)+d-4)))
	bE = m.G0
	aw = 16
	Z = bE - aw
	m.G0 = Z
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ax
	bF = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	m.StepsLeft = b - 1
	bG = Fn8586(m, bF)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + aw
	if bG != 0 {
		F = c - 1
		q = av
		aa = Y
		goto p
	}
	g = c
	ah = av
	h = Y
	goto e
q:
	ab = 0
	bI = m.G1
	if bI == 2 {
		goto M
	}
	l = q
	aA = ab
N:
	bP = m.G1
	if bP == 2 {
		goto O
	}
	ac = ab
P:
	bW = m.G1
	if bW == 0 {
		goto Q
	}
	G = aA
	aC = ab
R:
	bX = m.G1
	if bX == 0 {
		goto S
	}
	H = G
T:
	bY = m.G1
	aD = 0
	if base.B2i32(bY == aD)|base.B2i32(ac == aD) != 0 {
		goto U
	}
	ad = l
V:
	b1 = m.G1
	if b1 == 0 {
		goto W
	}
	r = ad
	aE = H
X:
	b2 = m.G1
	if b2 == 0 {
		goto Y
	}
	ae = aE
Z:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(ac == 1) != 0 {
		goto aa
	}
	aG = r
ab:
	b7 = m.G1
	if b7 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ch = m.G1
	if ch == 1 {
		y = c
		z = d
		A = F
		B = q
		C = aa
		D = 0
		goto a
	}
	ag = af
	goto r
M:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(az)))
	bO = *(*int32)(unsafe.Add(a, uint32(az)+4))
	l = bN
	aA = bO
	goto N
f:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aJ
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aH
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	af = 0
	goto c
O:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ac = bV
	goto P
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	G = aB
	aC = aB & 32768
	goto R
S:
	if aC != 0 {
		r = l
		aE = G
		goto X
	}
	H = int32(uint32(G)>>16) & 15
	goto T
U:
	m.StepsLeft = b - 1
	bZ = Fn4744(m, l, H)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aH = l
		aI = H
		aJ = 0
		goto f
	}
	ad = bZ
	goto V
W:
	af = ad
	goto c
Y:
	b3 = *(*int32)(unsafe.Add(a, uint32(r+28)))
	ae = b3
	goto Z
aa:
	m.StepsLeft = b - 1
	b5 = Fn4744(m, r, ae)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b6 = m.G1
	if b6 == aF {
		aH = r
		aI = ae
		aJ = aF
		goto f
	}
	aG = b5
	goto ab
ac:
	af = aG
	goto c
t:
	I = 0
	aO = 2
	aP = base.B2i32(c < I)
	if c < I {
		ar = c
		be = d
		bf = I
		bg = aP
		bh = aO
		goto I
	}
	aQ = I
	aR = aP
	aS = aO
	goto u
v:
	cl = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cl
	J = f + 12
	n = f + 8
	goto w
x:
	ai = 1
	m.StepsLeft = b - 1
	cn = Fn3476(m, h, J, ai, n)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == ai {
		y = J
		z = d
		A = g
		B = n
		C = h
		D = ai
		goto a
	}
	aT = cn
	goto y
z:
	aU = 2
	if uint32(aU) <= uint32(g) {
		goto ad
	}
	aW = g
	aX = aU
ae:
	s = aX
	t = aW
	goto A
ad:
	aV = g - 1
	cq = *(*int32)(unsafe.Add(a, uint32(d+aV<<2)))
	aW = aV
	aX = cq
	goto ae
B:
	cs = m.G1
	if cs == 2 {
		goto af
	}
	K = t
	aj = d
ag:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto ah
	}
	aZ = 0
ai:
	if base.B2i32(cz == 0)|base.B2i32(aZ == 0) != 0 {
		goto aj
	}
	a1 = K
ak:
	cJ = m.G1
	if cJ == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cT = m.G1
	if cT == 1 {
		y = s
		z = d
		A = t
		B = n
		C = h
		D = 2
		goto a
	}
	a4 = a3
	goto C
af:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aY)))
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	K = cx
	aj = cy
	goto ag
am:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = a0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = K
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aj
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 8
	a3 = 0
	goto g
ah:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aZ = cG
	goto ai
aj:
	a0 = 0
	m.StepsLeft = b - 1
	cH = Fn8696(m, K, aj, a0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto am
	}
	a1 = cH
	goto ak
al:
	a3 = a1
	goto g
D:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = cV
	goto E
F:
	ak = 0
	cX = m.G1
	if cX == 2 {
		goto an
	}
	o = V
	i = L
	N = s
	a5 = ak
	a6 = ak
ao:
	c7 = m.G1
	if c7 == 2 {
		goto ap
	}
	v = ak
aq:
	de = m.G1
	if de == 0 {
		goto ar
	}
	w = a5
	an = a6
as:
	di = m.G1
	a7 = 0
	if base.B2i32(di == a7)|base.B2i32(v == a7) != 0 {
		goto at
	}
	a8 = N
au:
	dl = m.G1
	if dl != 0 {
		goto av
	}
	O = base.B2i32(i == 10)
aw:
	dm = m.G1
	if dm == 0 {
		goto ax
	}
	P = O
ay:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(v == 1) != 0 {
		goto az
	}
	ba = i
aA:
	bb = ba
	bc = P
aB:
	dr = m.G1
	if dr != 0 {
		goto aC
	}
	ao = base.B2i32(w == 0)
aD:
	ds = m.G1
	if ds == 0 {
		goto aE
	}
	Q = ao
	R = bc
aF:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(v == 2) != 0 {
		goto aG
	}
	ap = R
aH:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(v == 3) != 0 {
		goto aI
	}
d:
	dD = m.G1
	if dD == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dN = m.G1
	if dN == 1 {
		y = s
		z = L
		A = t
		B = n
		C = h
		D = 3
		goto a
	}
	aq = bd
	goto G
an:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 20
	c1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(u)))
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	o = c2
	i = c6
	N = c3
	a5 = c4
	a6 = c5
	goto ao
b:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = U
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = an
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 20
	bd = 0
	goto h
ap:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	v = dd
	goto aq
ar:
	df = m.G0
	al = df - 16
	m.G0 = al
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	dg = *(*int32)(unsafe.Add(a, uint32(am+8)))
	m.StepsLeft = b - 1
	dh = Fn8689(m, am, dg+28)
	a = m.M
	b = m.StepsLeft
	w = dh
	an = al
	goto as
at:
	m.StepsLeft = b - 1
	dj = Fn8499(m, o, 3761, N)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		S = i
		T = N
		U = 0
		goto b
	}
	a8 = dj
	goto au
av:
	O = a8
	goto aw
ax:
	if O != 0 {
		bb = i
		bc = O
		goto aB
	}
	dn = *(*int32)(unsafe.Add(a, _consts[51]))
	P = dn
	goto ay
az:
	m.StepsLeft = b - 1
	dp = Fn8499(m, o, P, i)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dq = m.G1
	if dq == a9 {
		S = i
		T = P
		U = a9
		goto b
	}
	ba = dp
	goto aA
aC:
	ao = bb
	goto aD
aE:
	if ao != 0 {
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(w+16)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if du&2147418113 == 2040070145 {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(w+8)))
	dw = *(*int32)(unsafe.Add(a, _consts[52]))
	Q = dw
	R = dv
	goto aF
aG:
	m.StepsLeft = b - 1
	dy = Fn5671(m, R)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		S = Q
		T = R
		U = 2
		goto b
	}
	ap = dy
	goto aH
aI:
	m.StepsLeft = b - 1
	dB = Fn8499(m, o, Q, ap)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		S = Q
		T = ap
		U = 3
		goto b
	}
	goto d
aJ:
	m.G0 = an + 16
	bd = o
	goto h
H:
	m.G0 = f + 16
	m.StepsLeft = b
	return aq
J:
	m.StepsLeft = b - 1
	Fn8600(m, ar, 0, -1)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		y = ar
		z = be
		A = bf
		B = bg
		C = bh
		D = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4370(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ba, bb, bc, bd, be, G, bf, bg, bh, bi, as, d, at, h, bj int32
	var bk, bl, bm, bn, bo, bp, f, bq, br, ae, g, af, bs, au, bt, bu int32
	var u, bv, av, bw, aw, bx, by, ag, bz, v, bA, ah, bB, bC, bD, bE int32
	var bF, w, bG, bH, bI, bJ, bK, H, ai, aj, ak, al, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, ax, ay, bT, bU, az, bV, bW, bX, bY, bZ, b0, b1 int32
	var x, b2, b3, b4, aA, aB, b5, am, b6, I, b7, an, b8, b9, ca, cb int32
	var cc, aC, cd, ce, J, aD, cf, cg, ch, ci, cj, ck, cl, aE, cm, aF int32
	var i, aG, cn, co, cp, aH, cq, cr, ao, cs, aI, ct, cu, cv, cw, cx int32
	var cy, cz, aJ, cA, cB, cC, aK, cD, aL, cE, cF, aM, K, L, cG, N int32
	var cH, cI, cJ, cK, cL, O, cM, cN, cO, cP, c, aN, aO, y, cQ, cR int32
	var cS, cT, cU, cV, cW, q, cX, cY, aP, aQ, P, ap, cZ, aR, aq, c0 int32
	var aS, c1, c2, e, c3, Q, c4, R, aT, aU, z, ar, c5, c6, aV, c7 int32
	var A, c8, c9, da, S, T, db, dc, dd, aW, j, r, s, t, de, df int32
	var dg, U, dh, di, dj, aX, dk, B, C, D, E, F, dl, dm, dn, do int32
	var dp, dq, V, dr, ds, dt, aY, du, k, dv, dw, aZ, dx, dy, W, dz int32
	var X, dA, a0, dB, dC, Y, dD, a1, dE, dF, dG, dH, dI, a2, dJ, dK int32
	var Z, a3, dL, dM, dN, dO, dP, dQ, dR, a4, dS, dT, aa, ab, dU, a5 int32
	var dV, dW, a6, dX, dY, dZ, d0, d1, d2, d3, a7, d4, d5, d6, a8, d7 int32
	var a9, d8, l, n, o, p, d9, ea, eb, ec, ed, ee, ac, ef, eg, eh int32
	ad = 0
	ba = m.G1
	if ba == 2 {
		goto j
	}
	as = l0
	d = l1
	at = ad
	h = ad
k:
	bj = m.G1
	if bj == 2 {
		goto l
	}
	f = ad
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	g = as
	af = at
o:
	bs = m.G1
	if bs == 0 {
		goto p
	}
	u = af
q:
	bv = m.G1
	if u != 0 {
		goto r
	}
	av = 1
s:
	if av != 0 {
		goto t
	}
	v = u
u:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	am = d
w:
	b6 = m.G1
	if b6 == 0 {
		goto x
	}
	I = am
y:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	aL = I
A:
	cE = m.G1
	if cE == 0 {
		goto B
	}
	aM = aL
C:
	K = aM
	L = v
D:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	k = K
F:
	dv = m.G1
	if dv == 0 {
		goto G
	}
H:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
	W = L
J:
	dz = m.G1
	if dz != 0 {
		goto K
	}
	X = g + 8
L:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
	Y = k
N:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
	a9 = Y
P:
	d8 = m.G1
	if d8 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+4))
	as = bf
	d = bi
	at = bg
	h = bh
	goto k
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = p
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = g
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = o
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 16
	m.StepsLeft = b
	return 0
l:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	f = bp
	goto m
n:
	br = m.G0
	ae = br - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = d
	g = ae
	af = base.B2i32(d == 0)
	goto o
p:
	if af != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = base.B2i32(au&31 == 5)
	if au&31 == 5 {
		K = d
		L = bt
		goto D
	}
d:
	bu = *(*int32)(unsafe.Add(a, _consts[53]))
	u = bu
	goto q
r:
	av = bv
	goto s
t:
	bw = m.G1
	aw = 0
	if base.B2i32(bw == aw)|base.B2i32(f == aw) != 0 {
		goto R
	}
	ag = u
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
U:
	v = ag
	goto u
R:
	m.StepsLeft = b - 1
	bx = Fn7938(m, 16856475, 7)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		l = d
		n = u
		o = h
		p = 0
		goto a
	}
	ag = bx
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[53])) = ag
	goto U
v:
	ah = 0
	bB = m.G1
	if bB == 2 {
		goto V
	}
	H = d
	ai = v
	aj = ah
	ak = ah
	al = d
W:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto X
	}
	ax = ah
Y:
	if base.B2i32(bL == 0)|base.B2i32(ax == 0) != 0 {
		goto Z
	}
	az = H
aa:
	bV = m.G1
	if bV == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = 1
	b5 = m.G1
	if b5 == aB {
		l = d
		n = v
		o = h
		p = aB
		goto a
	}
	am = aA
	goto w
V:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 20
	bF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(w)+16))
	H = bG
	ai = bH
	aj = bI
	ak = bJ
	al = bK
	goto W
ac:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ay
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(x))) = H
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = al
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	aA = 0
	goto e
X:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ax = bS
	goto Y
Z:
	ay = 0
	m.StepsLeft = b - 1
	bT = Fn8636(m, H, ai, aj, ak, al, ay)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto ac
	}
	az = bT
	goto aa
ab:
	aA = az
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	I = g + 12
	goto y
z:
	an = 0
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	J = I
	aD = an
ae:
	cf = m.G1
	if cf == 2 {
		goto af
	}
	aE = an
ag:
	cm = m.G1
	if cm == 0 {
		goto ah
	}
	i = aD
	aG = an
ai:
	cn = m.G1
	if cn == 0 {
		goto aj
	}
ak:
	cp = m.G1
	aH = 0
	if base.B2i32(cp == aH)|base.B2i32(aE == aH) != 0 {
		goto al
	}
	ao = i
am:
	cs = m.G1
	if cs == 0 {
		goto an
	}
ao:
	aI = ao
ap:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cD = m.G1
	if cD == 1 {
		l = I
		n = v
		o = h
		p = 2
		goto a
	}
	aL = aK
	goto A
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 8
	cc = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aC)))
	ce = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	J = cd
	aD = ce
	goto ae
ar:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = J
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = i
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aK = 0
	goto f
af:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aE = cl
	goto ag
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	i = aF
	aG = base.B2i32(aF == 0)
	goto ai
aj:
	if aG != 0 {
		goto g
	}
	if i&3 != 0 {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	if co&31 == 5 {
		aI = i
		goto ap
	}
g:
	goto ak
al:
	m.StepsLeft = b - 1
	cq = Fn6093(m, i, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto ar
	}
	ao = cq
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(J))) = ao
	goto ao
aq:
	aK = aI
	goto f
B:
	cF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = cF
	goto C
E:
	N = 0
	cH = m.G1
	if cH == 2 {
		goto as
	}
	c = K
	aN = N
	aO = N
	y = N
at:
	cQ = m.G1
	if cQ == 2 {
		goto au
	}
	q = N
av:
	cX = m.G1
	if cX == 0 {
		goto aw
	}
	P = aN
	ap = aO
ax:
	cZ = m.G1
	if P != 0 {
		goto ay
	}
	aR = 1
az:
	aq = 0
	c0 = m.G1
	if base.B2i32(c0 == aq)|base.B2i32(q == aq) != 0 {
		goto aA
	}
	aS = aq
aB:
	if aS != 0 {
		goto aC
	}
	e = ap
aD:
	c3 = m.G1
	if c3 != 0 {
		goto aE
	}
	Q = base.B2i32(e&-3 == 0)
aF:
	c4 = m.G1
	if c4 == 0 {
		goto aG
	}
	z = Q
	ar = y
aH:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(q == 1) != 0 {
		goto aI
	}
	A = ar
aJ:
	c8 = m.G1
	if c8 == 0 {
		goto aK
	}
	S = z
	T = e
aL:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(q == 2) != 0 {
		goto aM
	}
	aW = c
aN:
	j = aW
	r = S
	s = T
	t = A
c:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(q == 3) != 0 {
		goto aO
	}
	U = j
aP:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(q == 4) != 0 {
		goto aQ
	}
	aX = U
aR:
	dk = m.G1
	if dk == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	du = m.G1
	if du == 1 {
		l = K
		n = L
		o = h
		p = 3
		goto a
	}
	k = aY
	goto F
as:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(O)))
	cN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c = cM
	aN = cN
	aO = cP
	y = cO
	goto at
b:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = F
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(V))) = B
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = E
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 16
	aY = 0
	goto h
au:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	q = cW
	goto av
aw:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = 127
	aQ = int32(uint32(cY)>>22) & aP
	P = base.B2i32(aQ != aP)
	ap = aQ
	goto ax
ay:
	aR = cZ
	goto az
aA:
	aS = aR
	goto aB
aC:
	m.StepsLeft = b - 1
	c1 = Fn3567(m, c)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		B = c
		C = P
		D = ap
		E = y
		F = 0
		goto b
	}
	e = c1
	goto aD
aE:
	Q = P
	goto aF
aG:
	if Q != 0 {
		j = c
		r = Q
		s = e
		t = y
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[54]))
	if R == e {
		j = c
		r = R
		s = e
		t = y
		goto c
	}
	m.StepsLeft = b - 1
	aT = Fn3620(m)
	a = m.M
	b = m.StepsLeft
	aU = base.B2i32(aT == 0)
	if aT == 0 {
		j = c
		r = R
		s = e
		t = aU
		goto c
	}
	z = R
	ar = aU
	goto aH
aI:
	m.StepsLeft = b - 1
	c6 = Fn7541(m, c)
	a = m.M
	b = m.StepsLeft
	aV = 1
	c7 = m.G1
	if c7 == aV {
		B = c
		C = z
		D = e
		E = ar
		F = aV
		goto b
	}
	A = c6
	goto aJ
aK:
	if A != 0 {
		j = c
		r = z
		s = e
		t = A
		goto c
	}
	m.StepsLeft = b - 1
	c9 = Fn3574(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	da = Fn3574(m, z)
	a = m.M
	b = m.StepsLeft
	S = da
	T = c9
	goto aL
aM:
	m.StepsLeft = b - 1
	dc = Fn7565(m, c, T, S)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		B = c
		C = S
		D = T
		E = A
		F = 2
		goto b
	}
	aW = dc
	goto aN
aO:
	m.StepsLeft = b - 1
	df = Fn4283(m, j)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		B = j
		C = r
		D = s
		E = t
		F = 3
		goto b
	}
	U = df
	goto aP
aQ:
	m.StepsLeft = b - 1
	di = Fn7571(m, U)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		B = U
		C = r
		D = s
		E = t
		F = 4
		goto b
	}
	aX = di
	goto aR
aS:
	aY = aX
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	goto H
I:
	aZ = 1
	m.StepsLeft = b - 1
	dx = Fn4313(m, k, aZ)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == aZ {
		l = k
		n = L
		o = h
		p = 4
		goto a
	}
	W = dx
	goto J
K:
	X = h
	goto L
M:
	a0 = 1
	m.StepsLeft = b - 1
	dB = Fn4366(m, a0, X, k)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == a0 {
		l = k
		n = W
		o = X
		p = 5
		goto a
	}
	Y = dB
	goto N
O:
	a1 = 0
	dE = m.G1
	if dE == 2 {
		goto aT
	}
	Z = Y
	a3 = a1
aU:
	dL = m.G1
	if dL == 2 {
		goto aV
	}
	a4 = a1
aW:
	dS = m.G1
	if dS == 0 {
		goto aX
	}
	ab = a3
aY:
	dU = m.G1
	a5 = 0
	if base.B2i32(dU == a5)|base.B2i32(a4 == a5) != 0 {
		goto aZ
	}
	a6 = Z
a0:
	dX = m.G1
	if dX == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d7 = m.G1
	if d7 == 1 {
		l = Y
		n = W
		o = X
		p = 6
		goto a
	}
	a9 = a8
	goto P
aT:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 8
	dI = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	dK = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	Z = dJ
	a3 = dK
	goto aU
a2:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = Z
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = ab
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 8
	a8 = 0
	goto i
aV:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	a4 = dR
	goto aW
aX:
	dT = m.G0
	aa = dT - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	ab = aa
	goto aY
aZ:
	m.StepsLeft = b - 1
	dV = Fn3064(m, 2, ab)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto a2
	}
	a6 = dV
	goto a0
a1:
	m.G0 = ab + 16
	a8 = a6
	goto i
Q:
	m.G0 = g + 16
	m.StepsLeft = b
	return a9
}
func Fn4421(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, bm, bn, bo, bp, bq, I, br, bs, bt, bu, d, ak, aG, aH, bv int32
	var bw, bx, by, bz, bA, bB, g, bC, bD, al, e, J, bE, bF, bG, s int32
	var bH, aI, bI, aJ, bJ, bK, am, bL, t, bM, an, bN, bO, bP, bQ, bR int32
	var u, bS, bT, bU, bV, bW, K, ao, ap, aq, ar, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, aK, aL, b5, b6, aM, b7, b8, b9, ca, cb, cc, cd, v int32
	var ce, cf, cg, aN, aO, ch, as, ci, L, cj, at, ck, cl, cm, cn, co int32
	var aP, cp, cq, N, aQ, cr, cs, ct, cu, cv, cw, cx, aR, cy, aS, h int32
	var aT, cz, cA, cB, aU, cC, cD, au, cE, aV, cF, cG, cH, cI, cJ, cK int32
	var cL, aW, cM, cN, cO, aX, cP, aY, cQ, cR, aZ, O, P, cS, Q, cT int32
	var cU, cV, cW, cX, R, cY, cZ, c0, c1, c, a0, a1, w, c2, c3, c4 int32
	var c5, c6, c7, c8, k, c9, da, a2, a3, S, av, db, a4, aw, dc, a5 int32
	var dd, de, f, df, T, dg, U, a6, a7, x, ax, dh, di, a8, dj, y int32
	var dk, dl, dm, V, W, dn, do, dp, a9, i, l, n, o, dq, dr, ds int32
	var X, dt, du, dv, ba, dw, z, A, B, C, D, dx, dy, dz, dA, dB int32
	var dC, Y, dD, dE, dF, bb, dG, ay, dH, az, Z, dI, aa, dJ, dK, dL int32
	var dM, dN, aA, dO, dP, dQ, E, bc, bd, dR, dS, dT, dU, dV, dW, dX int32
	var F, dY, dZ, be, bf, j, bg, G, d0, d1, d2, bh, d3, d4, aB, d5 int32
	var ab, d6, H, d7, d8, bi, d9, ac, ea, bj, eb, ad, ec, ed, ee, aC int32
	var ef, aD, eg, eh, ei, ae, af, ag, ej, ek, el, em, en, eo, aE, ep int32
	var eq, er, bk, es, aF, et, ah, eu, ev, ew, bl, ex, p, q, r, ey int32
	var ez, eA, eB, eC, eD, ai, eE, eF, eG int32
	aj = 0
	bm = m.G1
	if bm == 2 {
		goto l
	}
	d = l0
	ak = l1
	aG = aj
	aH = aj
m:
	bv = m.G1
	if bv == 2 {
		goto n
	}
	g = aj
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	e = aG
	J = aH
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	s = J
s:
	bH = m.G1
	if s != 0 {
		goto t
	}
	aI = 1
u:
	if aI != 0 {
		goto v
	}
	t = s
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	as = d
y:
	ci = m.G1
	if ci == 0 {
		goto z
	}
	L = as
A:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	aY = L
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	aZ = aY
E:
	O = aZ
	P = t
F:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	ay = O
H:
	dH = m.G1
	if dH == 0 {
		goto I
	}
	Z = ay
J:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	aF = Z
L:
	et = m.G1
	if et == 0 {
		goto M
	}
	ah = aF
N:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
	bl = ah
P:
	ex = m.G1
	if ex == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	bs = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d = br
	ak = bu
	aG = bs
	aH = bt
	goto m
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = r
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = p
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = q
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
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
	g = bB
	goto o
p:
	bD = m.G0
	al = bD - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = d
	e = al
	J = base.B2i32(d == 0)
	goto q
r:
	if J != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF&31 == 5 {
		O = d
		P = J
		goto F
	}
e:
	bG = *(*int32)(unsafe.Add(a, _consts[53]))
	s = bG
	goto s
t:
	aI = bH
	goto u
v:
	bI = m.G1
	aJ = 0
	if base.B2i32(bI == aJ)|base.B2i32(g == aJ) != 0 {
		goto R
	}
	am = s
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
U:
	t = am
	goto w
R:
	m.StepsLeft = b - 1
	bJ = Fn7938(m, 16856475, 7)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		p = d
		q = s
		r = 0
		goto a
	}
	am = bJ
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[53])) = am
	goto U
x:
	an = 0
	bN = m.G1
	if bN == 2 {
		goto V
	}
	K = d
	ao = t
	ap = an
	aq = an
	ar = d
W:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto X
	}
	aK = an
Y:
	if base.B2i32(bX == 0)|base.B2i32(aK == 0) != 0 {
		goto Z
	}
	aM = K
aa:
	b7 = m.G1
	if b7 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = 1
	ch = m.G1
	if ch == aO {
		p = d
		q = t
		r = aO
		goto a
	}
	as = aN
	goto y
V:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	K = bS
	ao = bT
	ap = bU
	aq = bV
	ar = bW
	goto W
ac:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aL
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ar
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	aN = 0
	goto f
X:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aK = b4
	goto Y
Z:
	aL = 0
	m.StepsLeft = b - 1
	b5 = Fn8636(m, K, ao, ap, aq, ar, aL)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ac
	}
	aM = b5
	goto aa
ab:
	aN = aM
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	L = e + 4
	goto A
B:
	at = 0
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	N = L
	aQ = at
ae:
	cr = m.G1
	if cr == 2 {
		goto af
	}
	aR = at
ag:
	cy = m.G1
	if cy == 0 {
		goto ah
	}
	h = aQ
	aT = at
ai:
	cz = m.G1
	if cz == 0 {
		goto aj
	}
ak:
	cB = m.G1
	aU = 0
	if base.B2i32(cB == aU)|base.B2i32(aR == aU) != 0 {
		goto al
	}
	au = h
am:
	cE = m.G1
	if cE == 0 {
		goto an
	}
ao:
	aV = au
ap:
	cF = m.G1
	if cF == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cP = m.G1
	if cP == 1 {
		p = L
		q = t
		r = 2
		goto a
	}
	aY = aX
	goto C
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aP)))
	cq = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	N = cp
	aQ = cq
	goto ae
ar:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aX = 0
	goto g
af:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aR = cx
	goto ag
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	h = aS
	aT = base.B2i32(aS == 0)
	goto ai
aj:
	if aT != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if cA&31 == 5 {
		aV = h
		goto ap
	}
h:
	goto ak
al:
	m.StepsLeft = b - 1
	cC = Fn6093(m, h, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ar
	}
	au = cC
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(N))) = au
	goto ao
aq:
	aX = aV
	goto g
D:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = cR
	goto E
G:
	Q = 0
	cT = m.G1
	if cT == 2 {
		goto as
	}
	c = O
	a0 = Q
	a1 = Q
	w = Q
at:
	c2 = m.G1
	if c2 == 2 {
		goto au
	}
	k = Q
av:
	c9 = m.G1
	if c9 == 0 {
		goto aw
	}
	S = a0
	av = a1
ax:
	db = m.G1
	if S != 0 {
		goto ay
	}
	a4 = 1
az:
	aw = 0
	dc = m.G1
	if base.B2i32(dc == aw)|base.B2i32(k == aw) != 0 {
		goto aA
	}
	a5 = aw
aB:
	if a5 != 0 {
		goto aC
	}
	f = av
aD:
	df = m.G1
	if df != 0 {
		goto aE
	}
	T = base.B2i32(f&-3 == 0)
aF:
	dg = m.G1
	if dg == 0 {
		goto aG
	}
	x = T
	ax = w
aH:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 1) != 0 {
		goto aI
	}
	y = ax
aJ:
	dk = m.G1
	if dk == 0 {
		goto aK
	}
	V = x
	W = f
aL:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(k == 2) != 0 {
		goto aM
	}
	a9 = c
aN:
	i = a9
	l = V
	n = W
	o = y
c:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(k == 3) != 0 {
		goto aO
	}
	X = i
aP:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(k == 4) != 0 {
		goto aQ
	}
	ba = X
aR:
	dw = m.G1
	if dw == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dG = m.G1
	if dG == 1 {
		p = O
		q = P
		r = 3
		goto a
	}
	ay = bb
	goto H
as:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(R)))
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c = cY
	a0 = cZ
	a1 = c1
	w = c0
	goto at
b:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = D
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = z
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = C
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	bb = 0
	goto i
au:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	k = c8
	goto av
aw:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = 127
	a3 = int32(uint32(da)>>22) & a2
	S = base.B2i32(a3 != a2)
	av = a3
	goto ax
ay:
	a4 = db
	goto az
aA:
	a5 = a4
	goto aB
aC:
	m.StepsLeft = b - 1
	dd = Fn3567(m, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		z = c
		A = S
		B = av
		C = w
		D = 0
		goto b
	}
	f = dd
	goto aD
aE:
	T = S
	goto aF
aG:
	if T != 0 {
		i = c
		l = T
		n = f
		o = w
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[54]))
	if U == f {
		i = c
		l = U
		n = f
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	a6 = Fn3620(m)
	a = m.M
	b = m.StepsLeft
	a7 = base.B2i32(a6 == 0)
	if a6 == 0 {
		i = c
		l = U
		n = f
		o = a7
		goto c
	}
	x = U
	ax = a7
	goto aH
aI:
	m.StepsLeft = b - 1
	di = Fn7541(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dj = m.G1
	if dj == a8 {
		z = c
		A = x
		B = f
		C = ax
		D = a8
		goto b
	}
	y = di
	goto aJ
aK:
	if y != 0 {
		i = c
		l = x
		n = f
		o = y
		goto c
	}
	m.StepsLeft = b - 1
	dl = Fn3574(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dm = Fn3574(m, x)
	a = m.M
	b = m.StepsLeft
	V = dm
	W = dl
	goto aL
aM:
	m.StepsLeft = b - 1
	do = Fn7565(m, c, W, V)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		z = c
		A = V
		B = W
		C = y
		D = 2
		goto b
	}
	a9 = do
	goto aN
aO:
	m.StepsLeft = b - 1
	dr = Fn4283(m, i)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		z = i
		A = l
		B = n
		C = o
		D = 3
		goto b
	}
	X = dr
	goto aP
aQ:
	m.StepsLeft = b - 1
	du = Fn7571(m, X)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		z = X
		A = l
		B = n
		C = o
		D = 4
		goto b
	}
	ba = du
	goto aR
aS:
	bb = ba
	goto i
I:
	az = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	Z = az
	goto J
K:
	aa = 0
	dJ = m.G1
	if dJ == 2 {
		goto aT
	}
	E = Z
	bc = aa
	bd = aa
aU:
	dR = m.G1
	if dR == 2 {
		goto aV
	}
	F = aa
aW:
	dY = m.G1
	if dY == 0 {
		goto aX
	}
	j = bc
	bg = aa
	G = bd
aY:
	d0 = m.G1
	if d0 == 0 {
		goto aZ
	}
a0:
	d2 = m.G1
	bh = 0
	if base.B2i32(d2 == bh)|base.B2i32(F == bh) != 0 {
		goto a1
	}
	aB = j
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
a4:
	ab = aB
a5:
	d6 = m.G1
	if d6 != 0 {
		goto a6
	}
	H = G + 12
a7:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(F == 1) != 0 {
		goto a8
	}
	ac = ab
a9:
	ea = m.G1
	if ea == 0 {
		goto ba
	}
	ad = ac
bb:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(F == 2) != 0 {
		goto bc
	}
bd:
	ee = m.G1
	if ee == 0 {
		goto be
	}
	aC = ad
bf:
	ef = m.G1
	if ef == 0 {
		goto bg
	}
	aD = aC
bh:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(F == 3) != 0 {
		goto bi
	}
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	es = m.G1
	if es == 1 {
		p = Z
		q = P
		r = 4
		goto a
	}
	aF = bk
	goto L
aT:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 12
	dN = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	dP = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	E = dO
	bc = dP
	bd = dQ
	goto aU
d:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ag
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = ae
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = G
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	bk = 0
	goto j
aV:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	F = dX
	goto aW
aX:
	dZ = m.G0
	be = dZ - 16
	m.G0 = be
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	j = bf
	bg = base.B2i32(bf == 0)
	G = be
	goto aY
aZ:
	if bg != 0 {
		goto k
	}
	if j&3 != 0 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d1&31 == 5 {
		ab = j
		goto a5
	}
k:
	goto a0
a1:
	m.StepsLeft = b - 1
	d3 = Fn6093(m, j, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		ae = E
		af = j
		ag = 0
		goto d
	}
	aB = d3
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	goto a4
a6:
	H = E
	goto a7
a8:
	m.StepsLeft = b - 1
	d8 = Fn7613(m, ab, H)
	a = m.M
	b = m.StepsLeft
	bi = 1
	d9 = m.G1
	if d9 == bi {
		ae = H
		af = ab
		ag = bi
		goto d
	}
	ac = d8
	goto a9
ba:
	if ac != 0 {
		aC = ac
		goto bf
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	eb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if eb != 0 {
		aD = bj
		goto bh
	}
	ad = bj
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3992(m, ad, 16867886, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		ae = H
		af = ad
		ag = 2
		goto d
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.G0 = G + 16
	bk = aC
	goto j
bi:
	m.StepsLeft = b - 1
	Fn3992(m, aD, 16831842, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		ae = H
		af = aD
		ag = 3
		goto d
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aF
	ah = e + 4
	goto N
O:
	m.StepsLeft = b - 1
	ev = Fn8091(m, 2515, ah, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		p = ah
		q = P
		r = 5
		goto a
	}
	bl = ev
	goto P
Q:
	m.G0 = e + 16
	m.StepsLeft = b
	return bl
}
func Fn4422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, bm, bn, bo, bp, bq, I, br, bs, bt, bu, d, ak, aG, aH, bv int32
	var bw, bx, by, bz, bA, bB, g, bC, bD, al, e, J, bE, bF, bG, s int32
	var bH, aI, bI, aJ, bJ, bK, am, bL, t, bM, an, bN, bO, bP, bQ, bR int32
	var u, bS, bT, bU, bV, bW, K, ao, ap, aq, ar, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, aK, aL, b5, b6, aM, b7, b8, b9, ca, cb, cc, cd, v int32
	var ce, cf, cg, aN, aO, ch, as, ci, L, cj, at, ck, cl, cm, cn, co int32
	var aP, cp, cq, N, aQ, cr, cs, ct, cu, cv, cw, cx, aR, cy, aS, h int32
	var aT, cz, cA, cB, aU, cC, cD, au, cE, aV, cF, cG, cH, cI, cJ, cK int32
	var cL, aW, cM, cN, cO, aX, cP, aY, cQ, cR, aZ, O, P, cS, Q, cT int32
	var cU, cV, cW, cX, R, cY, cZ, c0, c1, c, a0, a1, w, c2, c3, c4 int32
	var c5, c6, c7, c8, k, c9, da, a2, a3, S, av, db, a4, aw, dc, a5 int32
	var dd, de, f, df, T, dg, U, a6, a7, x, ax, dh, di, a8, dj, y int32
	var dk, dl, dm, V, W, dn, do, dp, a9, i, l, n, o, dq, dr, ds int32
	var X, dt, du, dv, ba, dw, z, A, B, C, D, dx, dy, dz, dA, dB int32
	var dC, Y, dD, dE, dF, bb, dG, ay, dH, az, Z, dI, aa, dJ, dK, dL int32
	var dM, dN, aA, dO, dP, dQ, E, bc, bd, dR, dS, dT, dU, dV, dW, dX int32
	var F, dY, dZ, be, bf, j, bg, G, d0, d1, d2, bh, d3, d4, aB, d5 int32
	var ab, d6, H, d7, d8, bi, d9, ac, ea, bj, eb, ad, ec, ed, ee, aC int32
	var ef, aD, eg, eh, ei, ae, af, ag, ej, ek, el, em, en, eo, aE, ep int32
	var eq, er, bk, es, aF, et, ah, eu, ev, ew, bl, ex, p, q, r, ey int32
	var ez, eA, eB, eC, eD, ai, eE, eF, eG int32
	aj = 0
	bm = m.G1
	if bm == 2 {
		goto l
	}
	d = l0
	ak = l1
	aG = aj
	aH = aj
m:
	bv = m.G1
	if bv == 2 {
		goto n
	}
	g = aj
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	e = aG
	J = aH
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	s = J
s:
	bH = m.G1
	if s != 0 {
		goto t
	}
	aI = 1
u:
	if aI != 0 {
		goto v
	}
	t = s
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	as = d
y:
	ci = m.G1
	if ci == 0 {
		goto z
	}
	L = as
A:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	aY = L
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	aZ = aY
E:
	O = aZ
	P = t
F:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	ay = O
H:
	dH = m.G1
	if dH == 0 {
		goto I
	}
	Z = ay
J:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	aF = Z
L:
	et = m.G1
	if et == 0 {
		goto M
	}
	ah = aF
N:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
	bl = ah
P:
	ex = m.G1
	if ex == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	bs = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d = br
	ak = bu
	aG = bs
	aH = bt
	goto m
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = r
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = p
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = q
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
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
	g = bB
	goto o
p:
	bD = m.G0
	al = bD - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = d
	e = al
	J = base.B2i32(d == 0)
	goto q
r:
	if J != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF&31 == 5 {
		O = d
		P = J
		goto F
	}
e:
	bG = *(*int32)(unsafe.Add(a, _consts[53]))
	s = bG
	goto s
t:
	aI = bH
	goto u
v:
	bI = m.G1
	aJ = 0
	if base.B2i32(bI == aJ)|base.B2i32(g == aJ) != 0 {
		goto R
	}
	am = s
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
U:
	t = am
	goto w
R:
	m.StepsLeft = b - 1
	bJ = Fn7938(m, 16856475, 7)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		p = d
		q = s
		r = 0
		goto a
	}
	am = bJ
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[53])) = am
	goto U
x:
	an = 0
	bN = m.G1
	if bN == 2 {
		goto V
	}
	K = d
	ao = t
	ap = an
	aq = an
	ar = d
W:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto X
	}
	aK = an
Y:
	if base.B2i32(bX == 0)|base.B2i32(aK == 0) != 0 {
		goto Z
	}
	aM = K
aa:
	b7 = m.G1
	if b7 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = 1
	ch = m.G1
	if ch == aO {
		p = d
		q = t
		r = aO
		goto a
	}
	as = aN
	goto y
V:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	K = bS
	ao = bT
	ap = bU
	aq = bV
	ar = bW
	goto W
ac:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aL
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ar
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	aN = 0
	goto f
X:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aK = b4
	goto Y
Z:
	aL = 0
	m.StepsLeft = b - 1
	b5 = Fn8636(m, K, ao, ap, aq, ar, aL)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ac
	}
	aM = b5
	goto aa
ab:
	aN = aM
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	L = e + 4
	goto A
B:
	at = 0
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	N = L
	aQ = at
ae:
	cr = m.G1
	if cr == 2 {
		goto af
	}
	aR = at
ag:
	cy = m.G1
	if cy == 0 {
		goto ah
	}
	h = aQ
	aT = at
ai:
	cz = m.G1
	if cz == 0 {
		goto aj
	}
ak:
	cB = m.G1
	aU = 0
	if base.B2i32(cB == aU)|base.B2i32(aR == aU) != 0 {
		goto al
	}
	au = h
am:
	cE = m.G1
	if cE == 0 {
		goto an
	}
ao:
	aV = au
ap:
	cF = m.G1
	if cF == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cP = m.G1
	if cP == 1 {
		p = L
		q = t
		r = 2
		goto a
	}
	aY = aX
	goto C
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aP)))
	cq = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	N = cp
	aQ = cq
	goto ae
ar:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aX = 0
	goto g
af:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aR = cx
	goto ag
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	h = aS
	aT = base.B2i32(aS == 0)
	goto ai
aj:
	if aT != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if cA&31 == 5 {
		aV = h
		goto ap
	}
h:
	goto ak
al:
	m.StepsLeft = b - 1
	cC = Fn6093(m, h, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ar
	}
	au = cC
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(N))) = au
	goto ao
aq:
	aX = aV
	goto g
D:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = cR
	goto E
G:
	Q = 0
	cT = m.G1
	if cT == 2 {
		goto as
	}
	c = O
	a0 = Q
	a1 = Q
	w = Q
at:
	c2 = m.G1
	if c2 == 2 {
		goto au
	}
	k = Q
av:
	c9 = m.G1
	if c9 == 0 {
		goto aw
	}
	S = a0
	av = a1
ax:
	db = m.G1
	if S != 0 {
		goto ay
	}
	a4 = 1
az:
	aw = 0
	dc = m.G1
	if base.B2i32(dc == aw)|base.B2i32(k == aw) != 0 {
		goto aA
	}
	a5 = aw
aB:
	if a5 != 0 {
		goto aC
	}
	f = av
aD:
	df = m.G1
	if df != 0 {
		goto aE
	}
	T = base.B2i32(f&-3 == 0)
aF:
	dg = m.G1
	if dg == 0 {
		goto aG
	}
	x = T
	ax = w
aH:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 1) != 0 {
		goto aI
	}
	y = ax
aJ:
	dk = m.G1
	if dk == 0 {
		goto aK
	}
	V = x
	W = f
aL:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(k == 2) != 0 {
		goto aM
	}
	a9 = c
aN:
	i = a9
	l = V
	n = W
	o = y
c:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(k == 3) != 0 {
		goto aO
	}
	X = i
aP:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(k == 4) != 0 {
		goto aQ
	}
	ba = X
aR:
	dw = m.G1
	if dw == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dG = m.G1
	if dG == 1 {
		p = O
		q = P
		r = 3
		goto a
	}
	ay = bb
	goto H
as:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(R)))
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c = cY
	a0 = cZ
	a1 = c1
	w = c0
	goto at
b:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = D
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = z
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = C
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	bb = 0
	goto i
au:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	k = c8
	goto av
aw:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = 127
	a3 = int32(uint32(da)>>22) & a2
	S = base.B2i32(a3 != a2)
	av = a3
	goto ax
ay:
	a4 = db
	goto az
aA:
	a5 = a4
	goto aB
aC:
	m.StepsLeft = b - 1
	dd = Fn3567(m, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		z = c
		A = S
		B = av
		C = w
		D = 0
		goto b
	}
	f = dd
	goto aD
aE:
	T = S
	goto aF
aG:
	if T != 0 {
		i = c
		l = T
		n = f
		o = w
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[54]))
	if U == f {
		i = c
		l = U
		n = f
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	a6 = Fn3620(m)
	a = m.M
	b = m.StepsLeft
	a7 = base.B2i32(a6 == 0)
	if a6 == 0 {
		i = c
		l = U
		n = f
		o = a7
		goto c
	}
	x = U
	ax = a7
	goto aH
aI:
	m.StepsLeft = b - 1
	di = Fn7541(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dj = m.G1
	if dj == a8 {
		z = c
		A = x
		B = f
		C = ax
		D = a8
		goto b
	}
	y = di
	goto aJ
aK:
	if y != 0 {
		i = c
		l = x
		n = f
		o = y
		goto c
	}
	m.StepsLeft = b - 1
	dl = Fn3574(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dm = Fn3574(m, x)
	a = m.M
	b = m.StepsLeft
	V = dm
	W = dl
	goto aL
aM:
	m.StepsLeft = b - 1
	do = Fn7565(m, c, W, V)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		z = c
		A = V
		B = W
		C = y
		D = 2
		goto b
	}
	a9 = do
	goto aN
aO:
	m.StepsLeft = b - 1
	dr = Fn4283(m, i)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		z = i
		A = l
		B = n
		C = o
		D = 3
		goto b
	}
	X = dr
	goto aP
aQ:
	m.StepsLeft = b - 1
	du = Fn7571(m, X)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		z = X
		A = l
		B = n
		C = o
		D = 4
		goto b
	}
	ba = du
	goto aR
aS:
	bb = ba
	goto i
I:
	az = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	Z = az
	goto J
K:
	aa = 0
	dJ = m.G1
	if dJ == 2 {
		goto aT
	}
	E = Z
	bc = aa
	bd = aa
aU:
	dR = m.G1
	if dR == 2 {
		goto aV
	}
	F = aa
aW:
	dY = m.G1
	if dY == 0 {
		goto aX
	}
	j = bc
	bg = aa
	G = bd
aY:
	d0 = m.G1
	if d0 == 0 {
		goto aZ
	}
a0:
	d2 = m.G1
	bh = 0
	if base.B2i32(d2 == bh)|base.B2i32(F == bh) != 0 {
		goto a1
	}
	aB = j
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
a4:
	ab = aB
a5:
	d6 = m.G1
	if d6 != 0 {
		goto a6
	}
	H = G + 12
a7:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(F == 1) != 0 {
		goto a8
	}
	ac = ab
a9:
	ea = m.G1
	if ea == 0 {
		goto ba
	}
	ad = ac
bb:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(F == 2) != 0 {
		goto bc
	}
bd:
	ee = m.G1
	if ee == 0 {
		goto be
	}
	aC = ad
bf:
	ef = m.G1
	if ef == 0 {
		goto bg
	}
	aD = aC
bh:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(F == 3) != 0 {
		goto bi
	}
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	es = m.G1
	if es == 1 {
		p = Z
		q = P
		r = 4
		goto a
	}
	aF = bk
	goto L
aT:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 12
	dN = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	dP = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	E = dO
	bc = dP
	bd = dQ
	goto aU
d:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ag
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = ae
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = G
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	bk = 0
	goto j
aV:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	F = dX
	goto aW
aX:
	dZ = m.G0
	be = dZ - 16
	m.G0 = be
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	j = bf
	bg = base.B2i32(bf == 0)
	G = be
	goto aY
aZ:
	if bg != 0 {
		goto k
	}
	if j&3 != 0 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d1&31 == 5 {
		ab = j
		goto a5
	}
k:
	goto a0
a1:
	m.StepsLeft = b - 1
	d3 = Fn6093(m, j, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		ae = E
		af = j
		ag = 0
		goto d
	}
	aB = d3
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	goto a4
a6:
	H = E
	goto a7
a8:
	m.StepsLeft = b - 1
	d8 = Fn7613(m, ab, H)
	a = m.M
	b = m.StepsLeft
	bi = 1
	d9 = m.G1
	if d9 == bi {
		ae = H
		af = ab
		ag = bi
		goto d
	}
	ac = d8
	goto a9
ba:
	if ac != 0 {
		aC = ac
		goto bf
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	eb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if eb != 0 {
		aD = bj
		goto bh
	}
	ad = bj
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3992(m, ad, 16867886, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		ae = H
		af = ad
		ag = 2
		goto d
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.G0 = G + 16
	bk = aC
	goto j
bi:
	m.StepsLeft = b - 1
	Fn3992(m, aD, 16831842, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		ae = H
		af = aD
		ag = 3
		goto d
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aF
	ah = e + 4
	goto N
O:
	m.StepsLeft = b - 1
	ev = Fn8091(m, 2516, ah, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		p = ah
		q = P
		r = 5
		goto a
	}
	bl = ev
	goto P
Q:
	m.G0 = e + 16
	m.StepsLeft = b
	return bl
}
func Fn4522(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aq, ar, as, at, au, c, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var K, L, N, O, y, P, Q, z, R, aE, aF, aG, aH, aI, aJ, aK int32
	var A, aL, aM, S, B, l, aN, C, T, j, U, aO, n, V, aP, g int32
	var D, W, aQ, E, o, F, G, aR, aS, X, aT, aU, aV, aW, Y, aX int32
	var Z, aY, aa, ab, ac, ad, ae, H, af, k, p, ag, h, ah, q, I int32
	var aZ, ai, i, r, a0, J, a1, s, f, a2, aj, a3, ak, a4, a5, a6 int32
	var a7, a8, t, u, a9, al, ba, bb, v, w, x, bc, am, bd, an, ao int32
	var ap, be, bf, bg, bh, bi, bj, d, bk, bl, bm int32
	e = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	K = l0
	L = e
	N = e
	O = e
	y = e
	P = e
	Q = e
	z = 65
	R = e
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	A = e
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	B = O
	l = R
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	ae = L
	H = B
	af = y
	k = P
l:
	p = K
	ag = ae
	h = N
	ah = af
	q = Q
	I = z
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	i = ag
	r = ah
o:
	a0 = m.G1
	if a0 == 0 {
		goto p
	}
	s = r
	f = q
q:
	a2 = m.G1
	if f != 0 {
		goto r
	}
	aj = 1
s:
	if aj != 0 {
		goto t
	}
u:
	a6 = m.G1
	if a6 == 0 {
		goto v
	}
	t = h
	u = s
w:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(A == 1) != 0 {
		goto x
	}
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
A:
	v = t
	w = u
	x = f
a:
	bc = m.G1
	if bc == 0 {
		goto B
	}
b:
	bd = m.G1
	if bd == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 36
	au = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	K = aw
	L = ax
	N = aD
	O = ay
	y = az
	P = aA
	Q = aB
	z = av
	R = aC
	goto f
c:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ap
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = an
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 36
	m.StepsLeft = b
	return
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	A = aK
	goto h
i:
	aM = m.G0
	S = aM - 16
	m.G0 = S
	B = base.B2i32(z <= 0)
	l = S
	goto j
k:
	if B != 0 {
		goto b
	}
	C = 0
	T = *(*int32)(unsafe.Add(a, _consts[55]))
	if T == C {
		goto E
	}
	g = T
	D = y
F:
	W = g + 156
	if g != 0 {
		goto G
	}
H:
	E = g
	o = g
	F = D
	G = W
d:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aR == 1 {
		goto I
	}
J:
	if o == 0 {
		goto K
	}
	Y = o + 328
L:
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aX
M:
	aa = E
	ab = F
	ac = G
	ad = Z
N:
	ae = aa
	H = ad
	af = ab
	k = ac
	goto l
O:
	aY = *(*int32)(unsafe.Add(a, uint32(g+328)))
	aa = g
	ab = D
	ac = W
	ad = aY
	goto N
E:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	U = 156
	aO = base.B2i32(j == 0)
	if j == 0 {
		E = j
		o = C
		F = aO
		G = U
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(j+28)))
	V = base.B2i32(n == 0)
	if n == 0 {
		E = n
		o = C
		F = V
		G = U
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n+12)))
	g = aP
	D = V
	goto F
G:
	aQ = *(*int32)(unsafe.Add(a, _consts[57]))
	if aQ == 0 {
		goto O
	}
	goto H
I:
	aS = *(*int32)(unsafe.Add(a, _consts[58]))
	X = aS + 616
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if aT != 0 {
		Y = X
		goto L
	}
	goto J
K:
	aU = *(*int32)(unsafe.Add(a, _consts[58]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	Z = aW
	goto M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	i = ai
	r = base.B2i32(ai == 0)
	goto o
p:
	if r != 0 {
		v = h
		w = r
		x = q
		goto a
	}
	J = i & 3
	if J != 0 {
		v = h
		w = J
		x = q
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	s = J
	f = a1
	goto q
r:
	aj = a2
	goto s
t:
	a3 = m.G1
	ak = 0
	if base.B2i32(a3 == ak)|base.B2i32(A == ak) != 0 {
		goto P
	}
Q:
	a5 = m.G1
	if a5 == 0 {
		v = h
		w = s
		x = f
		goto a
	}
	goto u
P:
	m.StepsLeft = b - 1
	Fn4511(m, H, i)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		an = h
		ao = s
		ap = 0
		goto c
	}
	goto Q
v:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	t = a7
	u = a8
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, i, t)
	a = m.M
	b = m.StepsLeft
	al = 1
	ba = m.G1
	if ba == al {
		an = t
		ao = u
		ap = al
		goto c
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	goto A
B:
	am = I - 1
	if am != 0 {
		p = p + 4
		ag = i
		h = v
		ah = w
		q = x
		I = am
		goto m
	}
	goto b
C:
	m.G0 = l + 16
	goto D
}
func Fn4565(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aB, aC, aD, aE, aF, j, aG, aH, aI, aJ, d, K, L, y, aK int32
	var aL, aM, aN, aO, aP, aQ, z, aR, aS, N, aT, k, c, aU, l, aV int32
	var O, e, aW, aX, aY, aZ, a0, n, a1, a2, a3, a4, o, P, Q, R int32
	var a5, a6, a7, a8, a9, ba, bb, S, bc, bd, A, T, U, V, W, X int32
	var be, p, bf, Y, q, Z, r, bg, aa, bh, ab, ac, ad, ae, af, bi int32
	var B, C, bj, ag, bk, bl, bm, bn, bo, bp, bq, br, s, bs, bt, bu int32
	var bv, ah, bw, ai, t, u, bx, aj, by, bz, D, E, v, f, ak, bA int32
	var al, am, an, bB, F, ao, G, H, ap, bC, g, bD, bE, h, bF, bG int32
	var aq, bH, bI, bJ, bK, ar, bL, as, at, I, au, bM, av, bN, bO, bP int32
	var bQ, bR, bS, w, bT, bU, J, bV, aw, bW, ax, ay, az, aA, bX, bY int32
	var bZ, b0, b1, b2, x, b3, b4, b5 int32
	var b6 int64
	_, _ = by, bP
	i = 0
	aB = m.G1
	if aB == 2 {
		goto i
	}
	d = l0
	K = i
	L = i
	y = i
j:
	aK = m.G1
	if aK == 2 {
		goto k
	}
	z = i
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	k = K
	c = L
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	l = k
p:
	aV = m.G1
	O = 0
	if base.B2i32(aV == O)|base.B2i32(z == O) != 0 {
		goto q
	}
r:
	ah = l
s:
	bw = m.G1
	if bw == 0 {
		goto t
	}
	t = ah
	u = y
u:
	bx = m.G1
	if bx == 0 {
		goto v
	}
	I = d
	au = t
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(z == 1) != 0 {
		goto x
	}
y:
	bO = m.G1
	if bO == 0 {
		goto z
	}
b:
	bR = m.G1
	if bR == 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
i:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	d = aG
	K = aI
	L = aH
	y = aJ
	goto j
c:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aA
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = az
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	m.StepsLeft = b
	return
k:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	z = aQ
	goto l
m:
	aS = m.G0
	N = aS - 16
	m.G0 = N
	aT = *(*int32)(unsafe.Add(a, _consts[55]))
	k = aT
	c = N
	goto n
o:
	if k != 0 {
		ah = k
		goto s
	}
	l = c + 8
	goto p
q:
	e = 0
	aW = m.G1
	if aW == 2 {
		goto C
	}
	o = l
	P = e
	Q = e
	R = e
D:
	a5 = m.G1
	if a5 == 2 {
		goto E
	}
	S = e
F:
	bc = m.G1
	if bc == 0 {
		goto G
	}
	Y = e
	q = P
	Z = Q
	r = R
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	C = Z
J:
	bj = m.G1
	ag = 0
	if base.B2i32(bj == ag)|base.B2i32(S == ag) != 0 {
		goto K
	}
d:
	bl = m.G1
	if bl == 0 {
		goto L
	}
e:
	bv = m.G1
	if bv == 1 {
		ax = d
		ay = l
		az = y
		aA = 0
		goto c
	}
	goto r
C:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = a1
	P = a4
	Q = a2
	R = a3
	goto D
M:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	goto e
E:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	S = bb
	goto F
G:
	bd = m.G0
	A = bd - 16
	m.G0 = A
	T = *(*int32)(unsafe.Add(a, _consts[58]))
	U = *(*int32)(unsafe.Add(a, _consts[55]))
	if U != 0 {
		p = U
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = V
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(V+28)))
	if X == W {
		p = W
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(X+12)))
	p = be
f:
	bf = *(*int32)(unsafe.Add(a, uint32(T+44)))
	Y = base.B2i32(p != bf)
	q = A
	Z = p
	r = T
	goto H
I:
	if Y == 0 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, _consts[55]))
	if ac != 0 {
		B = ac
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ad
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if af == ae {
		B = ae
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(af+12)))
	B = bi
g:
	C = B
	goto J
N:
	aa = r + 48
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bh + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	goto d
K:
	m.StepsLeft = b - 1
	Fn9085(m, C, r, o)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto M
	}
	goto d
L:
	m.G0 = q + 16
	goto e
t:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	t = base.B2i32(ai == 0)
	u = ai
	goto u
v:
	if t != 0 {
		goto b
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	by = 18719376
	bz = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = bz + 1
	D = *(*int32)(unsafe.Add(a, _consts[58]))
	E = *(*int32)(unsafe.Add(a, uint32(D+584)))
	if E == aj {
		F = t
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(D+580)))
	f = v
	ak = E
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if bA != u {
		goto P
	}
	am = E - 1
	an = am*12 + v
	bB = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bB
	b6 = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(f))) = b6
	*(*int32)(unsafe.Add(a, uint32(D+584))) = am
	F = v
h:
	ao = *(*int32)(unsafe.Add(a, _consts[55]))
	if ao == 0 {
		goto Q
	}
	g = ao
R:
	if g == 0 {
		h = g
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, _consts[57]))
	if bD != 0 {
		h = g
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g+328)))
	at = bE
S:
	I = at
	au = F
	goto w
P:
	al = ak - 1
	if al != 0 {
		f = f + 12
		ak = al
		goto O
	}
	F = v
	goto h
a:
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if bF == 1 {
		goto T
	}
U:
	if h == 0 {
		goto V
	}
	ar = h + 328
W:
	bL = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bL
X:
	at = as
	goto S
Q:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	H = 0
	if G == H {
		h = H
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(G+28)))
	if ap == 0 {
		h = H
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	g = bC
	goto R
T:
	bG = *(*int32)(unsafe.Add(a, _consts[58]))
	aq = bG + 616
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bH != 0 {
		ar = aq
		goto W
	}
	goto U
V:
	bI = *(*int32)(unsafe.Add(a, _consts[58]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+32)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+328)))
	as = bK
	goto X
x:
	m.StepsLeft = b - 1
	Fn4566(m, I, u)
	a = m.M
	b = m.StepsLeft
	av = 1
	bN = m.G1
	if bN == av {
		ax = I
		ay = au
		az = u
		aA = av
		goto c
	}
	goto y
z:
	bP = 18719376
	bQ = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = bQ - 1
	goto b
A:
	bS = *(*int32)(unsafe.Add(a, _consts[55]))
	if bS == 0 {
		goto Y
	}
Z:
	m.G0 = c + 16
	goto B
Y:
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	bT = *(*int32)(unsafe.Add(a, uint32(w+184)))
	bU = *(*int32)(unsafe.Add(a, uint32(w+44)))
	if bT == bU {
	}
	J = w + 48
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	aw = bV - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = aw
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aw
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	if bW == 0 {
		goto aa
	}
ab:
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(w+44))) = 0
	goto ab
}
func Fn4636(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aE, aF, aG, aH, aI, r, aJ, aK, aL, aM, Y, Z, D, aa, aN int32
	var aO, aP, aQ, aR, aS, aT, e, aU, aV, E, F, ab, l, aW, s, ac int32
	var aX, n, G, aY, H, t, I, aZ, a0, ad, a1, a2, a3, a4, ae, a5 int32
	var af, ag, a6, ah, ai, aj, J, o, u, K, a7, ak, al, a8, a9, ba int32
	var bb, bc, bd, be, am, bf, bg, bh, bi, bj, bk, bl, an, bm, bn, v int32
	var bo, ao, bp, bq, L, br, bs, bt, bu, bv, bw, ap, bx, by, bz, bA int32
	var bB, aq, bC, d, bD, bE, ar, bF, p, bG, bH, as, bI, at, w, q int32
	var bJ, bK, bL, N, bM, bN, bO, f, bP, bQ, bR, au, x, O, bS, P int32
	var bT, bU, bV, bW, bX, Q, bY, bZ, b0, y, av, aw, b1, b2, b3, b4 int32
	var b5, b6, b7, R, b8, b9, c, S, ca, cb, z, g, T, cc, ax, cd int32
	var ce, U, cf, A, V, cg, ch, ay, ci, az, cj, aA, aB, aC, ck, cl int32
	var cm, cn, co, cp, W, cq, cr, cs, aD, ct, X, cu, cv, cw, cx, h int32
	var i, j, k, cy, cz, cA, cB, cC, cD, B, cE, cF, cG int32
	_ = cv
	C = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	Y = l0
	Z = l1
	D = C
	aa = C
g:
	aN = m.G1
	if aN == 2 {
		goto h
	}
	e = C
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	J = Y
	o = Z
	u = D
	K = aa
k:
	a7 = m.G1
	ak = 0
	if base.B2i32(a7 == ak)|base.B2i32(e == ak) != 0 {
		goto l
	}
	d = J
m:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	p = u
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	w = o
	q = p
q:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	N = w
s:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 3) != 0 {
		goto t
	}
	f = N
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	x = f
	O = q
w:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 4) != 0 {
		goto x
	}
	X = O
y:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 5) != 0 {
		goto z
	}
A:
	cx = m.G1
	if cx == 0 {
		goto B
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
	r = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Y = aJ
	Z = aM
	D = aK
	aa = aL
	goto g
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = k
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = K
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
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
	e = aT
	goto i
j:
	aV = m.G0
	E = aV - 16
	m.G0 = E
	F = 0
	ab = *(*int32)(unsafe.Add(a, _consts[55]))
	if ab == F {
		goto C
	}
	n = ab
	G = D
D:
	if n != 0 {
		goto E
	}
F:
	H = n
	t = n
	I = G
b:
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aZ == 1 {
		goto G
	}
H:
	if t == 0 {
		goto I
	}
	ae = t + 328
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = a5
K:
	ah = H
	ai = I
	aj = af
L:
	J = ah
	o = aj
	u = ai
	K = E
	goto k
M:
	ag = n + 328
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = ag
	ai = G
	aj = a6
	goto L
C:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	aW = base.B2i32(l == 0)
	if l == 0 {
		H = l
		t = F
		I = aW
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l+28)))
	ac = base.B2i32(s == 0)
	if s == 0 {
		H = s
		t = F
		I = ac
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s+12)))
	n = aX
	G = ac
	goto D
E:
	aY = *(*int32)(unsafe.Add(a, _consts[57]))
	if aY == 0 {
		goto M
	}
	goto F
G:
	a0 = *(*int32)(unsafe.Add(a, _consts[58]))
	ad = a0 + 616
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a1 != 0 {
		ae = ad
		goto J
	}
	goto H
I:
	a2 = *(*int32)(unsafe.Add(a, _consts[58]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+32)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+328)))
	af = a4
	goto K
l:
	al = 0
	a8 = m.G1
	if a8 == 2 {
		goto N
	}
	am = al
O:
	bf = m.G1
	if bf == 2 {
		goto P
	}
	an = al
Q:
	bm = m.G1
	if bm == 0 {
		goto R
	}
	v = am
S:
	bo = m.G1
	ao = 0
	if base.B2i32(bo == ao)|base.B2i32(an == ao) != 0 {
		goto T
	}
	L = v
U:
	br = m.G1
	if br == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bC = m.G1
	if bC == 1 {
		h = J
		i = o
		j = u
		k = 0
		goto a
	}
	d = aq
	goto m
N:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	am = be
	goto O
W:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + ap
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = v
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + ap
	aq = 0
	goto c
P:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	an = bl
	goto Q
R:
	bn = *(*int32)(unsafe.Add(a, _consts[60]))
	v = bn
	goto S
T:
	m.StepsLeft = b - 1
	bp = Fn4462(m, v, 8, 40)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto W
	}
	L = bp
	goto U
V:
	*(*int64)(unsafe.Add(a, uint32(L+12))) = 2
	aq = L
	goto c
n:
	m.StepsLeft = b - 1
	bE = Fn7938(m, 16852311, 22)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bF = m.G1
	if bF == ar {
		h = d
		i = o
		j = u
		k = ar
		goto a
	}
	p = bE
	goto o
p:
	if p&1 != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bH = Fn7944(m, p)
	a = m.M
	b = m.StepsLeft
	as = bH
Y:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(o+12))))
	if bI != 0 {
		goto Z
	}
	at = 0
aa:
	w = at
	q = as
	goto q
X:
	as = p<<8 | 14
	goto Y
Z:
	at = 6
	goto aa
r:
	m.StepsLeft = b - 1
	bK = Fn4774(m, d, q, w)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		h = d
		i = w
		j = q
		k = 2
		goto a
	}
	N = bK
	goto s
t:
	m.StepsLeft = b - 1
	bN = Fn7938(m, 16841141, 14)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		h = d
		i = N
		j = q
		k = 3
		goto a
	}
	f = bN
	goto u
v:
	bQ = base.B2i32(f&1 == 0)
	if f&1 == 0 {
		goto ab
	}
	au = f<<8 | 14
ac:
	x = au
	O = bQ
	goto w
ab:
	m.StepsLeft = b - 1
	bR = Fn7944(m, f)
	a = m.M
	b = m.StepsLeft
	au = bR
	goto ac
x:
	P = 0
	bT = m.G1
	if bT == 2 {
		goto ad
	}
	y = 16794028
	av = P
	aw = P
ae:
	b1 = m.G1
	if b1 == 2 {
		goto af
	}
	R = P
ag:
	b8 = m.G1
	if b8 == 0 {
		goto ah
	}
	z = y
	g = av
	T = aw
ai:
	cc = m.G1
	ax = 0
	if base.B2i32(cc == ax)|base.B2i32(R == ax) != 0 {
		goto aj
	}
	U = z
ak:
	cf = m.G1
	if cf == 0 {
		goto al
	}
	A = U
	V = T
am:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(R == 1) != 0 {
		goto an
	}
	az = A
ao:
	cj = m.G1
	if cj == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ct = m.G1
	if ct == 1 {
		h = d
		i = x
		j = O
		k = 4
		goto a
	}
	X = aD
	goto y
ad:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 12
	bX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	y = bY
	av = b0
	aw = bZ
	goto ae
e:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aC
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aA
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aB
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	aD = 0
	goto d
af:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	R = b7
	goto ag
ah:
	b9 = m.G0
	c = b9 - 32
	m.G0 = c
	m.StepsLeft = b - 1
	S = Fn9839(m, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	ca = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ca
	cb = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(cb)
	z = c + 4
	g = c
	T = S
	goto ai
aj:
	m.StepsLeft = b - 1
	cd = Fn7528(m, z)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aA = z
		aB = T
		aC = 0
		goto e
	}
	U = cd
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = U
	A = g + 4
	V = g + 30
	goto am
an:
	m.StepsLeft = b - 1
	ch = Fn7512(m, 18725424, A, V)
	a = m.M
	b = m.StepsLeft
	ay = 1
	ci = m.G1
	if ci == ay {
		aA = A
		aB = V
		aC = ay
		goto e
	}
	az = ch
	goto ao
ap:
	m.G0 = g + 32
	aD = az
	goto d
z:
	m.StepsLeft = b - 1
	cv = Fn4774(m, d, x, X)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		h = d
		i = x
		j = X
		k = 5
		goto a
	}
	goto A
B:
	m.G0 = K + 16
	m.StepsLeft = b
	return d
}
func Fn4716(m *base.Module, l0 int32, l1 int32) {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var j, aa, ab, ac, ad, ae, o, af, ag, ah, d, i, z, ai, aj, ak int32
	var al, am, an, ao, A, ap, aq, B, C, ar, as, D, h, f, at, e int32
	var au, p, av, E, aw, ax, F, ay, G, q, az, H, aA, aB, I, J int32
	var K, aC, aD, aE, r, L, aF, N, O, aG, P, b, aH, s, Q, aI int32
	var R, S, aJ, T, c, aK, t, aL, U, V, aM, aN, aO, aP, aQ, k int32
	var aR, aS, aT, aU, u, v, l, W, aV, aW, aX, aY, aZ, a0, a1, X int32
	var a2, a3, w, x, a4, Y, a5, a6, a7, a8, a9, ba, bb, bc, bd, n int32
	var be, bf, bg, bh, bi, Z, bj, bk, bl, bm, bn, bo, bp, bq, y, br int32
	var bs, bt int32
	var bu, bv, bw, bx int64
	_ = a5
	j = 0
	aa = m.G1
	if aa == 2 {
		goto i
	}
	d = l0
	i = l1
	z = j
j:
	ai = m.G1
	if ai == 2 {
		goto k
	}
	A = j
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	D = j
	h = z
	f = j
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	t = d
p:
	aL = m.G1
	U = 0
	if base.B2i32(aL == U)|base.B2i32(A == U) != 0 {
		goto q
	}
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
c:
	bk = m.G1
	if bk == 0 {
		goto t
	}
u:
	m.StepsLeft = g
	return
i:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d = af
	i = ag
	z = ah
	goto j
v:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	m.StepsLeft = g
	return
k:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	A = ao
	goto l
m:
	aq = m.G0
	B = aq - 16
	m.G0 = B
	C = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	ar = *(*int32)(unsafe.Add(a, uint32(C+36)))
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	D = base.B2i32(ar != as)
	h = B
	f = C
	goto n
o:
	if D != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i+20)))
	au = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if au != 0 {
		goto w
	}
x:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G&32 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	bw = *(*int64)(unsafe.Add(a, uint32(q+8)))
	az = *(*int32)(unsafe.Add(a, uint32(q+4)))
	H = base.I32_wrap_i64(int64(uint64(bw*base.I64_extend_i32_u(e-az)) >> 48))
	aA = *(*int32)(unsafe.Add(a, uint32(q+int32(uint32(H)>>3)&8188+1084)))
	if int32(uint32(aA)>>(uint(H)%32))&1 != 0 {
		goto c
	}
	bx = *(*int64)(unsafe.Add(a, uint32(f+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(f+4)))
	I = base.I32_wrap_i64(int64(uint64(bx*base.I64_extend_i32_u(d-aB)) >> 48))
	J = int32(1) << (uint(I) % 32)
	K = f + int32(uint32(I)>>5)<<2
	aC = *(*int32)(unsafe.Add(a, uint32(K+1084)))
	if J&aC != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(K+572)))
	if J&aD|G&256 != 0 {
		goto c
	}
	if e == 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	L = aE & 31
y:
	switch L {
	case 0:
		P = 16929022
		goto e
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 9:
		goto H
	case 10:
		goto I
	case 11:
		goto J
	case 12:
		goto K
	case 13:
		goto L
	case 14:
		goto M
	case 15:
		goto N
	default:
	case 17:
		goto O
	case 18:
		goto P
	case 19:
		goto Q
	case 20:
		goto R
	case 21:
		goto S
	case 22:
		goto T
	case 26:
		goto U
	case 28:
		goto V
	case 29:
		goto W
	case 30:
		goto X
	}
	b = 16837002
a:
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aH & 31
Y:
	switch Q {
	case 0:
		T = 16929022
		goto g
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto ac
	case 5:
		goto ad
	case 6:
		goto ae
	case 7:
		goto af
	case 8:
		goto ag
	case 9:
		goto ah
	case 10:
		goto ai
	case 11:
		goto aj
	case 12:
		goto ak
	case 13:
		goto al
	case 14:
		goto am
	case 15:
		goto an
	default:
	case 17:
		goto ao
	case 18:
		goto ap
	case 19:
		goto aq
	case 20:
		goto ar
	case 21:
		goto as
	case 22:
		goto at
	case 26:
		goto au
	case 28:
		goto av
	case 29:
		goto aw
	case 30:
		goto ax
	}
	c = 16837002
b:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	aK = *(*int32)(unsafe.Add(a, _consts[62]))
	t = aK
	goto p
w:
	p = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	bu = *(*int64)(unsafe.Add(a, uint32(p+8)))
	av = *(*int32)(unsafe.Add(a, uint32(p+4)))
	E = base.I32_wrap_i64(int64(uint64(bu*base.I64_extend_i32_u(e-av)) >> 48))
	aw = *(*int32)(unsafe.Add(a, uint32(p+int32(uint32(E)>>3)&8188+1340)))
	if int32(uint32(aw)>>(uint(E)%32))&1 != 0 {
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(f+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(f+4)))
	F = base.I32_wrap_i64(int64(uint64(bv*base.I64_extend_i32_u(d-ax)) >> 48))
	ay = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(F)>>3)&8188+1340)))
	if int32(uint32(ay)>>(uint(F)%32))&1 != 0 {
		goto c
	}
	goto x
e:
	b = P
	goto a
ay:
	aG = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[63])))
	P = aG
	goto e
d:
	r = base.I32_rotl(e, int32(31))
	if base.B2i32(uint32(r) <= 5)&(int32(base.Ui32(int32(43))>>(uint(r)%32))&1) != 0 {
		goto ay
	}
	L = e&1 | 20
	goto y
K:
	if e == 0 {
		goto az
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+16)))
	N = *(*int32)(unsafe.Add(a, uint32(aF&-2)))
	if N != 0 {
		goto aA
	}
	O = 16936913
aB:
	b = O
	goto a
W:
	b = 16929868
	goto a
X:
	b = 16935485
	goto a
V:
	b = 16917962
	goto a
U:
	b = 16922349
	goto a
T:
	b = 16927736
	goto a
S:
	b = 16924541
	goto a
R:
	b = 16924734
	goto a
Q:
	b = 16928626
	goto a
P:
	b = 16928257
	goto a
O:
	b = 16925098
	goto a
N:
	b = 16925806
	goto a
M:
	b = 16914295
	goto a
L:
	b = 16926566
	goto a
J:
	b = 16929576
	goto a
I:
	b = 16924550
	goto a
H:
	b = 16916942
	goto a
G:
	b = 16926534
	goto a
F:
	b = 16914009
	goto a
E:
	b = 16922032
	goto a
D:
	b = 16926946
	goto a
C:
	b = 16917082
	goto a
B:
	b = 16929499
	goto a
A:
	b = 16917906
	goto a
z:
	b = 16917066
	goto a
az:
	b = 16936913
	goto a
aA:
	O = N
	goto aB
g:
	c = T
	goto b
aC:
	aJ = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[63])))
	T = aJ
	goto g
f:
	s = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(s) <= 5)&(int32(base.Ui32(int32(43))>>(uint(s)%32))&1) != 0 {
		goto aC
	}
	Q = d&1 | 20
	goto Y
ak:
	if d == 0 {
		goto aD
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	R = *(*int32)(unsafe.Add(a, uint32(aI&-2)))
	if R != 0 {
		goto aE
	}
	S = 16936913
aF:
	c = S
	goto b
aw:
	c = 16929868
	goto b
ax:
	c = 16935485
	goto b
av:
	c = 16917962
	goto b
au:
	c = 16922349
	goto b
at:
	c = 16927736
	goto b
as:
	c = 16924541
	goto b
ar:
	c = 16924734
	goto b
aq:
	c = 16928626
	goto b
ap:
	c = 16928257
	goto b
ao:
	c = 16925098
	goto b
an:
	c = 16925806
	goto b
am:
	c = 16914295
	goto b
al:
	c = 16926566
	goto b
aj:
	c = 16929576
	goto b
ai:
	c = 16924550
	goto b
ah:
	c = 16916942
	goto b
ag:
	c = 16926534
	goto b
af:
	c = 16914009
	goto b
ae:
	c = 16922032
	goto b
ad:
	c = 16926946
	goto b
ac:
	c = 16917082
	goto b
ab:
	c = 16929499
	goto b
aa:
	c = 16917906
	goto b
Z:
	c = 16917066
	goto b
aD:
	c = 16936913
	goto b
aE:
	S = R
	goto aF
q:
	V = 0
	aM = m.G1
	if aM == 2 {
		goto aG
	}
	u = t
	v = 16999334
	l = h
	W = V
aH:
	aV = m.G1
	if aV == 2 {
		goto aI
	}
	X = V
aJ:
	a2 = m.G1
	if a2 == 0 {
		goto aK
	}
	x = W
aL:
	a4 = m.G1
	Y = 0
	if base.B2i32(a4 == Y)|base.B2i32(X == Y) != 0 {
		goto aM
	}
aN:
	a7 = m.G1
	if a7 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bh = m.G1
	if bh == 1 {
		goto v
	}
	goto r
aG:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	u = aR
	v = aS
	l = aT
	W = aU
	goto aH
aP:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	goto h
aI:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	X = a1
	goto aJ
aK:
	a3 = m.G0
	w = a3 - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	x = w
	goto aL
aM:
	m.StepsLeft = g - 1
	a5 = Fn9676(m, u, v, l)
	a = m.M
	g = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto aP
	}
	goto aN
aO:
	m.G0 = x + 16
	goto h
s:
	Z = i + 8
	bj = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bj + 1
	goto c
t:
	m.G0 = h + 16
	goto u
}
func Fn4892(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, b8, b9, ca, cb, cc, D, cd, ce, cf, cg, aW, ap, r, s, ch int32
	var ci, cj, ck, cl, cm, cn, d, co, cp, E, j, F, cq, aX, aq, cr int32
	var cs, ct, cu, cv, aY, cw, cx, G, aZ, cy, cz, cA, cB, cC, cD, cE int32
	var a0, cF, a1, k, a2, cG, cH, cI, a3, cJ, cK, ar, cL, a4, cM, cN int32
	var cO, cP, cQ, cR, cS, a5, cT, cU, cV, a6, cW, a7, cX, cY, H, cZ int32
	var I, c0, c1, c2, c3, c4, t, c5, c6, c7, c8, c9, c, o, as, a8 int32
	var at, da, db, dc, dd, de, df, dg, u, dh, di, a9, e, dj, ba, dk int32
	var dl, p, dm, dn, v, do, dp, bb, dq, dr, bc, ds, au, av, dt, du int32
	var bd, dv, aw, dw, ax, w, dx, dy, dz, J, K, dA, dB, dC, be, ay int32
	var bf, dD, dE, az, dF, dG, dH, L, N, O, P, Q, dI, dJ, dK, dL int32
	var dM, dN, x, dO, dP, dQ, bg, bh, dR, q, dS, aA, dT, dU, dV, dW int32
	var dX, bi, dY, dZ, aB, bj, d0, aC, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var bk, d9, ea, aD, eb, bl, ec, ed, aE, ee, ef, eg, eh, ei, ej, bm int32
	var ek, el, em, bn, en, l, eo, ep, R, eq, S, er, y, es, et, eu int32
	var ev, ew, T, ex, ey, ez, eA, U, bo, bp, bq, eB, eC, eD, eE, eF int32
	var eG, eH, br, eI, eJ, aF, bs, bt, bu, bv, bw, eK, V, eL, bx, W int32
	var by, X, eM, bz, eN, bA, bB, bC, bD, bE, eO, aG, aH, eP, bF, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, Y, eY, eZ, e0, e1, Z, e2, z, e3 int32
	var e4, e5, e6, e7, e8, e9, n, fa, fb, fc, fd, fe, ff, fg, fh, bG int32
	var fi, fj, bH, aI, fk, aJ, bI, aK, aL, fl, bJ, fm, bK, A, fn, fo int32
	var fp, fq, fr, bL, fs, ft, fu, fv, fw, aM, fx, B, fy, fz, aa, fA int32
	var fB, fC, fD, fE, ab, fF, fG, fH, fI, ac, aN, aO, aP, fJ, fK, fL int32
	var fM, fN, fO, fP, aQ, fQ, fR, ad, fS, bM, bN, fT, fU, C, fV, fW int32
	var fX, fY, aR, aS, aT, fZ, f0, bO, f1, bP, f2, bQ, bR, bS, bT, bU int32
	var f3, f4, f5, f6, f7, f8, ae, f9, ga, gb, bV, gc, bW, af, gd, ge int32
	var ag, gf, gg, aU, gh, bX, gi, ah, gj, gk, gl, ai, gm, aV, gn, gp int32
	var aj, gq, bY, gr, gs, gt, gu, gv, bZ, gw, gx, ak, b0, gy, gz, gA int32
	var gB, gC, gD, gE, b1, gF, gG, al, am, gH, b2, gI, gJ, b3, gK, gL int32
	var gM, gN, gO, gP, gQ, b4, gR, gS, gT, b5, gU, b6, b7, gV, f, g int32
	var h, i, gW, gX, gY, gZ, g0, g1, an, g2, g3, g4 int32
	ao = 0
	b8 = m.G1
	if b8 == 2 {
		goto r
	}
	aW = l0
	ap = l1
	r = ao
	s = ao
s:
	ch = m.G1
	if ch == 2 {
		goto t
	}
	d = ao
u:
	co = m.G1
	if co == 0 {
		goto v
	}
	j = aW
	F = ap
w:
	cq = m.G1
	aX = 0
	if base.B2i32(cq == aX)|base.B2i32(d == aX) != 0 {
		goto x
	}
	a7 = F
y:
	cX = m.G1
	if cX == 0 {
		goto z
	}
	H = a7
A:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
	q = H
C:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(d == 2) != 0 {
		goto D
	}
	l = s
E:
	eo = m.G1
	if eo == 0 {
		goto F
	}
	R = r
G:
	eq = m.G1
	if eq == 0 {
		goto H
	}
	S = R
I:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
K:
	Z = S
L:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
	B = q
N:
	fy = m.G1
	if fy|B != 0 {
		goto O
	}
	af = 2
P:
	gd = m.G1
	if gd == 0 {
		goto Q
	}
	ah = B
R:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
	ai = l
T:
	gm = m.G1
	if gm != 0 {
		goto U
	}
	aV = base.B2i32(ai == 2)
V:
	gn = m.G1
	if gn == 0 {
		goto W
	}
	aj = ah
X:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(d == 7) != 0 {
		goto Y
	}
	b6 = aj
Z:
	b7 = b6
aa:
	gV = m.G1
	if gV == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	ce = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aW = cd
	ap = cg
	r = ce
	s = cf
	goto s
a:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = i
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(an))) = j
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = h
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 16
	m.StepsLeft = b
	return 0
t:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	d = cn
	goto u
v:
	cp = m.G0
	E = cp - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ap
	j = E
	F = E + 8
	goto w
x:
	aq = 0
	cr = m.G1
	if cr == 2 {
		goto ac
	}
	G = F
	aZ = aq
ad:
	cy = m.G1
	if cy == 2 {
		goto ae
	}
	a0 = aq
af:
	cF = m.G1
	if cF == 0 {
		goto ag
	}
	k = aZ
	a2 = aq
ah:
	cG = m.G1
	if cG == 0 {
		goto ai
	}
aj:
	cI = m.G1
	a3 = 0
	if base.B2i32(cI == a3)|base.B2i32(a0 == a3) != 0 {
		goto ak
	}
	ar = k
al:
	cL = m.G1
	if cL == 0 {
		goto am
	}
an:
	a4 = ar
ao:
	cM = m.G1
	if cM == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cW = m.G1
	if cW == 1 {
		f = F
		g = r
		h = s
		i = 0
		goto a
	}
	a7 = a6
	goto y
ac:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 8
	cv = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(aY)))
	cx = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	G = cw
	aZ = cx
	goto ad
aq:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = G
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = k
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 8
	a6 = 0
	goto e
ae:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	a0 = cE
	goto af
ag:
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	k = a1
	a2 = base.B2i32(a1 == 0)
	goto ah
ai:
	if a2 != 0 {
		goto f
	}
	if k&3 != 0 {
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if cH&31 == 5 {
		a4 = k
		goto ao
	}
f:
	goto aj
ak:
	m.StepsLeft = b - 1
	cJ = Fn6093(m, k, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aq
	}
	ar = cJ
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(G))) = ar
	goto an
ap:
	a6 = a4
	goto e
z:
	cY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = cY
	goto A
B:
	I = 0
	c0 = m.G1
	if c0 == 2 {
		goto ar
	}
	c = H
	o = 16878668
	as = I
	a8 = I
	at = I
as:
	da = m.G1
	if da == 2 {
		goto at
	}
	u = I
au:
	dh = m.G1
	if dh == 0 {
		goto av
	}
	e = a8
aw:
	dj = m.G1
	ba = 0
	if base.B2i32(dj == ba)|base.B2i32(u == ba) != 0 {
		goto ax
	}
	p = as
ay:
	dm = m.G1
	if dm == 0 {
		goto az
	}
	v = at
aA:
	do = m.G1
	if do == 0 {
		goto aB
	}
	av = p
aC:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(u == 1) != 0 {
		goto aD
	}
	aw = c
aE:
	dw = m.G1
	if dw == 0 {
		goto aF
	}
	ax = aw
	w = av
g:
	dx = m.G1
	if dx == 0 {
		goto aG
	}
	J = ax
	K = o
aH:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(u == 2) != 0 {
		goto aI
	}
aJ:
	dC = m.G1
	if dC == 0 {
		goto aK
	}
	be = J
	ay = K
	bf = w
aL:
	dD = m.G1
	if dD == 0 {
		goto aM
	}
	az = be
aN:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(u == 3) != 0 {
		goto aO
	}
aP:
	dH = m.G1
	if dH == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bh = 1
	dR = m.G1
	if dR == bh {
		f = H
		g = r
		h = s
		i = bh
		goto a
	}
	q = bg
	goto C
ar:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 20
	c4 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)))
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = c5
	o = c9
	as = c6
	a8 = c7
	at = c8
	goto as
b:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = Q
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = P
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 20
	bg = 0
	goto h
at:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	u = dg
	goto au
av:
	di = m.G0
	a9 = di - 32
	m.G0 = a9
	e = a9
	goto aw
ax:
	m.StepsLeft = b - 1
	dk = Fn3569(m, c)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		L = c
		N = o
		O = as
		P = at
		Q = 0
		goto b
	}
	p = dk
	goto ay
az:
	dn = *(*int32)(unsafe.Add(a, uint32(p+12)))
	v = base.B2i32(dn != 1)
	goto aA
aB:
	if v != 0 {
		ax = c
		w = p
		goto g
	}
	m.StepsLeft = b - 1
	dp = Fn3564(m, p)
	a = m.M
	b = m.StepsLeft
	if dp != 0 {
		ax = c
		w = p
		goto g
	}
	bb = c + 16
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dq&32 != 0 {
		goto aR
	}
	bc = bb
aS:
	ds = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	au = Fn9829(m, bc, 0, ds)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		be = c
		ay = o
		bf = au
		goto aL
	}
	av = au
	goto aC
aR:
	dr = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = dr
	goto aS
aD:
	m.StepsLeft = b - 1
	du = Fn7616(m, c)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dv = m.G1
	if dv == bd {
		L = c
		N = o
		O = av
		P = v
		Q = bd
		goto b
	}
	aw = du
	goto aE
aF:
	m.G0 = e + 32
	bg = aw
	goto h
aG:
	dy = *(*int32)(unsafe.Add(a, uint32(w+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dy
	dz = *(*int32)(unsafe.Add(a, _consts[0]))
	J = dz
	K = e + 16
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn3992(m, J, 16816818, K)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		L = J
		N = K
		O = w
		P = v
		Q = 2
		goto b
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	az = dE
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3992(m, az, 16867941, e)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		L = az
		N = ay
		O = bf
		P = v
		Q = 3
		goto b
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aA = 0
	dT = m.G1
	if dT == 2 {
		goto aT
	}
	aB = aA
	bj = aA
aU:
	d0 = m.G1
	if d0 != 0 {
		goto aV
	}
	aC = 0
aW:
	d1 = m.G1
	d2 = m.G1
	if d2 == 2 {
		goto aX
	}
	bk = aA
aY:
	if base.B2i32(d1 == 0)|base.B2i32(bk == 0) != 0 {
		goto aZ
	}
	aD = aB
a0:
	eb = m.G1
	if eb == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	en = m.G1
	if en == 1 {
		f = q
		g = r
		h = s
		i = 2
		goto a
	}
	l = bn
	goto E
aT:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 8
	dX = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(bi)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	aB = dZ
	bj = dY
	goto aU
a2:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aC
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = aB
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	bn = 0
	goto i
aV:
	aC = bj
	goto aW
aX:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bk = d8
	goto aY
aZ:
	m.StepsLeft = b - 1
	d9 = Fn3613(m)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto a2
	}
	aD = d9
	goto a0
a1:
	if aD < 0 {
		aE = aC
		goto j
	}
	bl = aD & 16777215
	ec = *(*int32)(unsafe.Add(a, _consts[43]))
	if ec <= bl {
		aE = 0
		goto j
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bl<<4)+uint32(_consts[44])))
	aE = ed
j:
	bn = aE
	goto i
F:
	ep = *(*int32)(unsafe.Add(a, _consts[55]))
	R = ep
	goto G
H:
	if R != 0 {
		Z = R
		goto L
	}
	S = j + 12
	goto I
J:
	y = 0
	es = m.G1
	if es == 2 {
		goto a3
	}
	U = S
	bo = y
	bp = y
	bq = y
a4:
	eB = m.G1
	if eB == 2 {
		goto a5
	}
	br = y
a6:
	eI = m.G1
	if eI == 0 {
		goto a7
	}
	bx = y
	W = bo
	by = bp
	X = bq
a8:
	eM = m.G1
	if eM == 0 {
		goto a9
	}
	aH = by
ba:
	eP = m.G1
	bF = 0
	if base.B2i32(eP == bF)|base.B2i32(br == bF) != 0 {
		goto bb
	}
k:
	eR = m.G1
	if eR == 0 {
		goto bc
	}
l:
	e1 = m.G1
	if e1 == 1 {
		f = q
		g = S
		h = l
		i = 3
		goto a
	}
	goto K
a3:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 16
	ew = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(T)))
	ey = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = ex
	bo = eA
	bp = ey
	bq = ez
	goto a4
bd:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 16
	goto l
a5:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	br = eH
	goto a6
a7:
	eJ = m.G0
	aF = eJ - 16
	m.G0 = aF
	bs = *(*int32)(unsafe.Add(a, _consts[58]))
	bt = *(*int32)(unsafe.Add(a, _consts[55]))
	if bt != 0 {
		V = bt
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bu
	bv = 0
	bw = *(*int32)(unsafe.Add(a, uint32(bu+28)))
	if bw == bv {
		V = bv
		goto m
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	V = eK
m:
	eL = *(*int32)(unsafe.Add(a, uint32(bs+44)))
	bx = base.B2i32(V != eL)
	W = aF
	by = V
	X = bs
	goto a8
a9:
	if bx == 0 {
		goto be
	}
	bB = *(*int32)(unsafe.Add(a, _consts[55]))
	if bB != 0 {
		aG = bB
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bC
	bD = 0
	bE = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	if bE == bD {
		aG = bD
		goto n
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	aG = eO
n:
	aH = aG
	goto ba
be:
	bz = X + 48
	eN = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = eN + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	*(*int32)(unsafe.Add(a, uint32(U))) = bA
	goto k
bb:
	m.StepsLeft = b - 1
	Fn9085(m, aH, X, U)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		goto bd
	}
	goto k
bc:
	m.G0 = W + 16
	goto l
M:
	z = 0
	e3 = m.G1
	if e3 == 2 {
		goto bf
	}
	n = q
bg:
	fa = m.G1
	fb = m.G1
	if fb == 2 {
		goto bh
	}
	bG = z
bi:
	if base.B2i32(fa == 0)|base.B2i32(bG == 0) != 0 {
		goto bj
	}
bk:
	fj = m.G1
	if fj == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fx = m.G1
	if fx == 1 {
		f = q
		g = Z
		h = l
		i = 4
		goto a
	}
	B = aM
	goto N
bf:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	n = e9
	goto bg
bm:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + bL
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = n
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + bL
	aM = 0
	goto d
bh:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	bG = fh
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn9729(m)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto bm
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	bH = Fn9833(m, n, 61)
	a = m.M
	b = m.StepsLeft
	if n == bH {
		goto bn
	}
	aI = bH - n
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aI+n))))
	if fk != 0 {
		A = z
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[64]))
	if aJ == 0 {
		A = z
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bI == 0 {
		A = z
		goto c
	}
	aK = bI
	aL = aJ + 4
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	fl = Fn9841(m, n, aK, aI)
	a = m.M
	b = m.StepsLeft
	if fl == 0 {
		goto bp
	}
bq:
	bK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bK != 0 {
		aK = bK
		aL = aL + 4
		goto bo
	}
	A = z
c:
	aM = A
	goto d
bn:
	aM = 0
	goto d
br:
	A = bJ + 1
	goto c
bp:
	bJ = aK + aI
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if fm == 61 {
		goto br
	}
	goto bq
O:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 5) != 0 {
		goto bs
	}
	bW = Z
bt:
	af = bW
	goto P
bs:
	aa = 0
	fA = m.G1
	if fA == 2 {
		goto bu
	}
	ac = B
	aN = aa
	aO = aa
	aP = aa
bv:
	fJ = m.G1
	if fJ == 2 {
		goto bw
	}
	aQ = aa
bx:
	fQ = m.G1
	if fQ == 0 {
		goto by
	}
	ad = ac
bz:
	fS = m.G1
	bM = 0
	if base.B2i32(fS == bM)|base.B2i32(aQ == bM) != 0 {
		goto bA
	}
bB:
	fU = m.G1
	if fU == 0 {
		goto bC
	}
	C = ad
bD:
	fV = m.G1
	if fV == 0 {
		goto bE
	}
	aR = aN
	aS = aO
	aT = aP
bF:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(aQ == 1) != 0 {
		goto bG
	}
	bP = C
bH:
	f2 = m.G1
	if f2 == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gc = m.G1
	if gc == 1 {
		f = B
		g = Z
		h = l
		i = 5
		goto a
	}
	bW = bV
	goto bt
bu:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 16
	fE = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(ab)))
	fG = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = fF
	aN = fI
	aO = fG
	aP = fH
	goto bv
p:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = bU
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bQ
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bR
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 16
	bV = 0
	goto o
bw:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	aQ = fP
	goto bx
by:
	if ac != 0 {
		C = ac
		goto bD
	}
	fR = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = fR
	goto bz
bA:
	bN = 0
	m.StepsLeft = b - 1
	Fn3992(m, ad, 16845264, bN)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		bQ = ad
		bR = aN
		bS = aO
		bT = aP
		bU = bN
		goto p
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	fW = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	fX = Fn9839(m, C)
	a = m.M
	b = m.StepsLeft
	fY = *(*int32)(unsafe.Add(a, _consts[19]))
	aR = fX
	aS = fY
	aT = fW
	goto bF
bG:
	m.StepsLeft = b - 1
	f0 = Fn7526(m, aT, C, aR, aS)
	a = m.M
	b = m.StepsLeft
	bO = 1
	f1 = m.G1
	if f1 == bO {
		bQ = C
		bR = aR
		bS = aS
		bT = aT
		bU = bO
		goto p
	}
	bP = f0
	goto bH
bI:
	bV = bP
	goto o
Q:
	ge = *(*int32)(unsafe.Add(a, _consts[55]))
	if ge == 0 {
		goto bJ
	}
bK:
	ah = 2
	goto R
bJ:
	ag = *(*int32)(unsafe.Add(a, _consts[58]))
	gf = *(*int32)(unsafe.Add(a, uint32(ag+184)))
	gg = *(*int32)(unsafe.Add(a, uint32(ag+44)))
	if gf == gg {
	}
	aU = ag + 48
	gh = *(*int32)(unsafe.Add(a, uint32(aU)))
	bX = gh - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = bX
	*(*int32)(unsafe.Add(a, uint32(j+12))) = bX
	gi = *(*int32)(unsafe.Add(a, uint32(aU)))
	if gi == 0 {
		goto bL
	}
bM:
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(ag+44))) = 0
	goto bM
S:
	m.StepsLeft = b - 1
	gk = Fn4805(m, af, l)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		f = ah
		g = af
		h = l
		i = 6
		goto a
	}
	ai = gk
	goto T
U:
	aV = af
	goto V
W:
	if aV != 0 {
		b7 = ah
		goto aa
	}
	gp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = gp
	goto X
Y:
	bY = 0
	gr = m.G1
	if gr == 2 {
		goto bN
	}
	ak = ai
	b0 = bY
bO:
	gy = m.G1
	if gy == 2 {
		goto bP
	}
	b1 = bY
bQ:
	gF = m.G1
	if gF == 0 {
		goto bR
	}
	am = b0
bS:
	gH = m.G1
	b2 = 0
	if base.B2i32(gH == b2)|base.B2i32(b1 == b2) != 0 {
		goto bT
	}
	b3 = ak
bU:
	gK = m.G1
	if gK == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gU = m.G1
	if gU == 1 {
		f = aj
		g = aV
		h = ai
		i = 7
		goto a
	}
	b6 = b5
	goto Z
bN:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 8
	gv = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(bZ)))
	gx = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	ak = gw
	b0 = gx
	goto bO
bW:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ak
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = am
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 8
	b5 = 0
	goto q
bP:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	b1 = gE
	goto bQ
bR:
	gG = m.G0
	al = gG - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = aj
	am = al
	goto bS
bT:
	m.StepsLeft = b - 1
	gI = Fn3064(m, 2, am)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto bW
	}
	b3 = gI
	goto bU
bV:
	m.G0 = am + 16
	b5 = b3
	goto q
ab:
	m.G0 = j + 16
	m.StepsLeft = b
	return b7
}
func Fn5054(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aO, aP, aQ, aR, aS, s, aT, aU, aV, aW, c, f, U, V, aX int32
	var aY, aZ, a0, a1, a2, a3, n, a4, W, o, p, a5, X, a6, Y, a7 int32
	var a8, a9, Z, ba, bb, aa, ab, ac, ad, ae, af, ag, t, u, v, bc int32
	var ah, bd, g, be, bf, bg, bh, bi, h, bj, bk, bl, bm, bn, bo, d int32
	var ai, E, aj, ak, al, bp, bq, br, bs, bt, bu, bv, am, bw, bx, by int32
	var bz, an, ao, bA, F, ap, G, bB, aq, ar, w, q, H, as, bC, bD int32
	var bE, I, bF, at, bG, bH, bI, bJ, J, au, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, i, bU, bV, bW, bX, bY, bZ, av, aw, ax, ay, az int32
	var K, L, N, b0, aA, b1, j, b2, b3, b4, b5, b6, k, b7, b8, b9 int32
	var ca, cb, cc, e, aB, O, aC, aD, aE, cd, ce, cf, cg, ch, ci, cj int32
	var aF, ck, cl, cm, cn, aG, aH, co, P, aI, Q, cp, aJ, aK, x, r int32
	var R, aL, cq, cr, cs, S, ct, aM, cu, cv, cw, cx, T, aN, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, l, cI, cJ, cK, cL, cM, cN, y int32
	var z, A, B, cO, cP, cQ, cR, cS, cT, C, cU, cV, cW int32
	D = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	c = l0
	f = l1
	U = D
	V = D
g:
	aX = m.G1
	if aX == 2 {
		goto h
	}
	n = D
i:
	a4 = m.G1
	if a4 == 0 {
		goto j
	}
	o = U
	p = V
k:
	a5 = m.G1
	X = 0
	if o&base.B2i32(a5 == X) == X {
		goto l
	}
m:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
o:
	bb = m.G1
	if bb == 0 {
		goto p
	}
	t = f
	u = o
	v = p
q:
	bc = m.G1
	ah = 0
	if u&base.B2i32(bc == ah) == ah {
		goto r
	}
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	K = t
	L = u
	N = v
u:
	b0 = m.G1
	aA = 0
	if L&base.B2i32(b0 == aA) == aA {
		goto v
	}
w:
	cN = m.G1
	if cN == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c = aT
	f = aU
	U = aW
	V = aV
	goto g
a:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = B
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = z
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	m.StepsLeft = b
	return
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	n = a3
	goto i
j:
	W = *(*int32)(unsafe.Add(a, uint32(c+28)))
	o = base.B2i32(W == 0)
	p = W
	goto k
l:
	a6 = m.G1
	Y = 0
	if base.B2i32(a6 == Y)|base.B2i32(n == Y) != 0 {
		goto z
	}
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	goto m
z:
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		y = f
		z = o
		A = p
		B = 0
		goto a
	}
	goto A
B:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn5057(m, c, f)
	a = m.M
	b = m.StepsLeft
	Z = 1
	ba = m.G1
	if ba == Z {
		y = f
		z = o
		A = p
		B = Z
		goto a
	}
	goto o
p:
	aa = c + 48
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+52))) = 0
	ac = c + 32
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != 0 {
		goto E
	}
F:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c+44))) = ae
	*(*int64)(unsafe.Add(a, uint32(c+36))) = 0
	af = c + 84
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	t = af
	u = base.B2i32(ag == ae)
	v = ag
	goto q
C:
	m.StepsLeft = b - 1
	Fn4614(m, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto D
E:
	m.StepsLeft = b - 1
	Fn4614(m, ad)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	goto F
r:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(n == 2) != 0 {
		goto G
	}
H:
	bY = m.G1
	if bY == 0 {
		goto I
	}
J:
	goto s
G:
	g = 0
	be = m.G1
	if be == 2 {
		goto K
	}
	d = v
	ai = g
	E = g
	aj = g
	ak = g
	al = g
L:
	bp = m.G1
	if bp == 2 {
		goto M
	}
	am = g
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	F = ai
	ap = E
	G = al
P:
	bB = m.G1
	if bB == 0 {
		goto Q
	}
	aq = F
	ar = ap
	w = ak
R:
	q = aq
	H = ar
	as = aj
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	if bC == 0 {
		goto T
	}
	I = as
U:
	bF = m.G1
	at = 0
	if base.B2i32(bF == at)|base.B2i32(am == at) != 0 {
		goto V
	}
W:
	bH = m.G1
	if bH == 0 {
		goto X
	}
b:
	bL = m.G1
	if bL == 0 {
		goto Y
	}
c:
	bX = m.G1
	if bX == 1 {
		y = t
		z = u
		A = v
		B = 2
		goto a
	}
	goto H
K:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 24
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = bj
	ai = bo
	E = bk
	aj = bl
	ak = bm
	al = bn
	goto L
Z:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = G
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	goto c
M:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	am = bv
	goto N
O:
	bx = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if bx != 0 {
		goto aa
	}
	an = E
ab:
	ao = d + 60
	bA = *(*int32)(unsafe.Add(a, uint32(ao)))
	F = base.B2i32(bA <= 0)
	ap = an
	G = ao
	goto P
aa:
	by = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bz = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn4614(m, by)
	a = m.M
	b = m.StepsLeft
	an = bz
	goto ab
Q:
	if F != 0 {
		goto b
	}
	aq = 16
	ar = 0
	w = d + 48
	goto R
T:
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+q-16)))
	I = bE
	goto U
V:
	m.StepsLeft = b - 1
	Fn8340(m, I)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto Z
	}
	goto W
X:
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+q-12)))
	m.StepsLeft = b - 1
	Fn4614(m, bJ)
	a = m.M
	b = m.StepsLeft
	J = H + 1
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	bK = base.B2i32(J < au)
	if J < au {
		q = q + 24
		H = J
		as = bK
		goto S
	}
	goto b
Y:
	bM = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn4614(m, bM)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(d+48)))
	m.StepsLeft = b - 1
	Fn4614(m, bN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	goto J
t:
	av = c + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw != 0 {
		goto ac
	}
ad:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c+100))) = ax
	*(*int64)(unsafe.Add(a, uint32(c+92))) = 0
	ay = c + 104
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	K = ay
	L = base.B2i32(az == ax)
	N = az
	goto u
ac:
	m.StepsLeft = b - 1
	Fn4614(m, aw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	goto ad
v:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(n == 3) != 0 {
		goto ae
	}
af:
	cM = m.G1
	if cM == 0 {
		goto ag
	}
ah:
	goto w
ae:
	j = 0
	b2 = m.G1
	if b2 == 2 {
		goto ai
	}
	e = N
	aB = j
	O = j
	aC = j
	aD = j
	aE = j
aj:
	cd = m.G1
	if cd == 2 {
		goto ak
	}
	aF = j
al:
	ck = m.G1
	if ck == 0 {
		goto am
	}
	P = aB
	aI = O
	Q = aE
an:
	cp = m.G1
	if cp == 0 {
		goto ao
	}
	aJ = P
	aK = aI
	x = aD
ap:
	r = aJ
	R = aK
	aL = aC
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = m.G1
	if cq == 0 {
		goto ar
	}
	S = aL
as:
	ct = m.G1
	aM = 0
	if base.B2i32(ct == aM)|base.B2i32(aF == aM) != 0 {
		goto at
	}
au:
	cv = m.G1
	if cv == 0 {
		goto av
	}
d:
	cz = m.G1
	if cz == 0 {
		goto aw
	}
e:
	cL = m.G1
	if cL == 1 {
		y = K
		z = L
		A = N
		B = 3
		goto a
	}
	goto af
ai:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = b7
	aB = cc
	O = b8
	aC = b9
	aD = ca
	aE = cb
	goto aj
ax:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Q
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	goto e
ak:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aF = cj
	goto al
am:
	cl = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if cl != 0 {
		goto ay
	}
	aG = O
az:
	aH = e + 60
	co = *(*int32)(unsafe.Add(a, uint32(aH)))
	P = base.B2i32(co <= 0)
	aI = aG
	Q = aH
	goto an
ay:
	cm = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cn = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn4614(m, cm)
	a = m.M
	b = m.StepsLeft
	aG = cn
	goto az
ao:
	if P != 0 {
		goto d
	}
	aJ = 16
	aK = 0
	x = e + 48
	goto ap
ar:
	cr = *(*int32)(unsafe.Add(a, uint32(x)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+r-16)))
	S = cs
	goto as
at:
	m.StepsLeft = b - 1
	Fn8340(m, S)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto ax
	}
	goto au
av:
	cw = *(*int32)(unsafe.Add(a, uint32(x)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+r-12)))
	m.StepsLeft = b - 1
	Fn4614(m, cx)
	a = m.M
	b = m.StepsLeft
	T = R + 1
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	cy = base.B2i32(T < aN)
	if T < aN {
		r = r + 24
		R = T
		aL = cy
		goto aq
	}
	goto d
aw:
	cA = *(*int32)(unsafe.Add(a, uint32(e+32)))
	m.StepsLeft = b - 1
	Fn4614(m, cA)
	a = m.M
	b = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(e+48)))
	m.StepsLeft = b - 1
	Fn4614(m, cB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, e)
	a = m.M
	b = m.StepsLeft
	goto e
ag:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	goto ah
x:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = 0
	goto y
}
func Fn5061(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bG, bH, bI, bJ, bK, A, bL, bM, bN, bO, c, av, aw, ax, bP int32
	var bQ, bR, bS, bT, bU, bV, u, bW, ay, az, B, C, D, bX, aA, bY int32
	var aB, h, bZ, b0, b1, b2, b3, i, b4, b5, b6, b7, b8, b9, d, aC int32
	var U, aD, aE, aF, ca, cb, cc, cd, ce, cf, cg, aG, ch, ci, cj, ck int32
	var aH, aI, cl, V, aJ, W, cm, aK, aL, E, v, X, aM, cn, co, cp int32
	var Y, cq, aN, cr, cs, ct, cu, Z, aO, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, j, cF, cG, cH, cI, cJ, cK, aP, aQ, F, G, H, cL int32
	var aR, cM, k, cN, cO, cP, cQ, cR, l, cS, cT, cU, cV, cW, cX, e int32
	var aS, aa, aT, aU, aV, cY, cZ, c0, c1, c2, c3, c4, aW, c5, c6, c7 int32
	var c8, aX, aY, c9, ab, aZ, ac, da, a0, a1, I, w, ad, a2, db, dc int32
	var dd, ae, de, a3, df, dg, dh, di, af, a4, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, n, dt, du, dv, a5, dw, dx, dy, a6, dz, dA, a7 int32
	var a8, J, K, L, dB, a9, dC, o, dD, dE, dF, dG, dH, p, dI, dJ int32
	var dK, dL, dM, dN, f, ba, ag, bb, bc, bd, dO, dP, dQ, dR, dS, dT int32
	var dU, be, dV, dW, dX, dY, bf, bg, dZ, ah, bh, ai, d0, bi, bj, N int32
	var x, aj, bk, d1, d2, d3, ak, d4, bl, d5, d6, d7, d8, al, bm, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, q, ej, ek, el, em, en, eo int32
	var bn, bo, bp, bq, br, am, an, ao, ep, bs, eq, r, er, es, et, eu int32
	var ev, s, ew, ex, ey, ez, eA, eB, g, bt, ap, bu, bv, bw, eC, eD int32
	var eE, eF, eG, eH, eI, bx, eJ, eK, eL, eM, by, bz, eN, aq, bA, ar int32
	var eO, bB, bC, O, y, as, bD, eP, eQ, eR, at, eS, bE, eT, eU, eV int32
	var eW, au, bF, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, t, e7, e8 int32
	var e9, fa, fb, fc, P, Q, R, S, fd, fe, ff, fg, fh, fi, T, fj int32
	var fk, fl int32
	z = 0
	bG = m.G1
	if bG == 2 {
		goto j
	}
	c = l0
	av = z
	aw = z
	ax = z
k:
	bP = m.G1
	if bP == 2 {
		goto l
	}
	u = z
m:
	bW = m.G1
	if bW == 0 {
		goto n
	}
	B = av
	C = aw
	D = ax
o:
	bX = m.G1
	aA = 0
	if B&base.B2i32(bX == aA) == aA {
		goto p
	}
q:
	cK = m.G1
	if cK == 0 {
		goto r
	}
	F = B
	G = C
	H = D
s:
	cL = m.G1
	aR = 0
	if F&base.B2i32(cL == aR) == aR {
		goto t
	}
u:
	dy = m.G1
	if dy == 0 {
		goto v
	}
	J = F
	K = G
	L = H
w:
	dB = m.G1
	a9 = 0
	if J&base.B2i32(dB == a9) == a9 {
		goto x
	}
y:
	eo = m.G1
	if eo == 0 {
		goto z
	}
	am = J
	an = K
	ao = L
A:
	ep = m.G1
	bs = 0
	if am&base.B2i32(ep == bs) == bs {
		goto B
	}
C:
	fc = m.G1
	if fc == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
j:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 16
	bK = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	bM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c = bL
	av = bO
	aw = bM
	ax = bN
	goto k
a:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = S
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = P
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 16
	m.StepsLeft = b
	return
l:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	u = bV
	goto m
n:
	ay = c + 84
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	B = base.B2i32(az == 0)
	C = ay
	D = az
	goto o
p:
	bY = m.G1
	aB = 0
	if base.B2i32(bY == aB)|base.B2i32(u == aB) != 0 {
		goto F
	}
G:
	cJ = m.G1
	if cJ == 0 {
		goto H
	}
I:
	goto q
F:
	h = 0
	bZ = m.G1
	if bZ == 2 {
		goto J
	}
	d = D
	aC = h
	U = h
	aD = h
	aE = h
	aF = h
K:
	ca = m.G1
	if ca == 2 {
		goto L
	}
	aG = h
M:
	ch = m.G1
	if ch == 0 {
		goto N
	}
	V = aC
	aJ = U
	W = aF
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	aK = V
	aL = aJ
	E = aE
Q:
	v = aK
	X = aL
	aM = aD
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = m.G1
	if cn == 0 {
		goto S
	}
	Y = aM
T:
	cq = m.G1
	aN = 0
	if base.B2i32(cq == aN)|base.B2i32(aG == aN) != 0 {
		goto U
	}
V:
	cs = m.G1
	if cs == 0 {
		goto W
	}
b:
	cw = m.G1
	if cw == 0 {
		goto X
	}
c:
	cI = m.G1
	if cI == 1 {
		P = B
		Q = C
		R = D
		S = 0
		goto a
	}
	goto G
J:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 24
	b3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = b4
	aC = b9
	U = b5
	aD = b6
	aE = b7
	aF = b8
	goto K
Y:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = W
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	goto c
L:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aG = cg
	goto M
N:
	ci = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if ci != 0 {
		goto Z
	}
	aH = U
aa:
	aI = d + 60
	cl = *(*int32)(unsafe.Add(a, uint32(aI)))
	V = base.B2i32(cl <= 0)
	aJ = aH
	W = aI
	goto O
Z:
	cj = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ck = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn4614(m, cj)
	a = m.M
	b = m.StepsLeft
	aH = ck
	goto aa
P:
	if V != 0 {
		goto b
	}
	aK = 16
	aL = 0
	E = d + 48
	goto Q
S:
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+v-16)))
	Y = cp
	goto T
U:
	m.StepsLeft = b - 1
	Fn8340(m, Y)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto Y
	}
	goto V
W:
	ct = *(*int32)(unsafe.Add(a, uint32(E)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+v-12)))
	m.StepsLeft = b - 1
	Fn4614(m, cu)
	a = m.M
	b = m.StepsLeft
	Z = X + 1
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	cv = base.B2i32(Z < aO)
	if Z < aO {
		v = v + 24
		X = Z
		aM = cv
		goto R
	}
	goto b
X:
	cx = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn4614(m, cx)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(d+48)))
	m.StepsLeft = b - 1
	Fn4614(m, cy)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	goto I
r:
	aP = c + 104
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	F = base.B2i32(aQ == 0)
	G = aP
	H = aQ
	goto s
t:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(u == 1) != 0 {
		goto ab
	}
ac:
	dx = m.G1
	if dx == 0 {
		goto ad
	}
ae:
	goto u
ab:
	k = 0
	cN = m.G1
	if cN == 2 {
		goto af
	}
	e = H
	aS = k
	aa = k
	aT = k
	aU = k
	aV = k
ag:
	cY = m.G1
	if cY == 2 {
		goto ah
	}
	aW = k
ai:
	c5 = m.G1
	if c5 == 0 {
		goto aj
	}
	ab = aS
	aZ = aa
	ac = aV
ak:
	da = m.G1
	if da == 0 {
		goto al
	}
	a0 = ab
	a1 = aZ
	I = aU
am:
	w = a0
	ad = a1
	a2 = aT
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = m.G1
	if db == 0 {
		goto ao
	}
	ae = a2
ap:
	de = m.G1
	a3 = 0
	if base.B2i32(de == a3)|base.B2i32(aW == a3) != 0 {
		goto aq
	}
ar:
	dg = m.G1
	if dg == 0 {
		goto as
	}
d:
	dk = m.G1
	if dk == 0 {
		goto at
	}
e:
	a5 = 1
	dw = m.G1
	if dw == a5 {
		P = F
		Q = G
		R = H
		S = a5
		goto a
	}
	goto ac
af:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 24
	cR = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	cT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = cS
	aS = cX
	aa = cT
	aT = cU
	aU = cV
	aV = cW
	goto ag
au:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ac
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 24
	goto e
ah:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aW = c4
	goto ai
aj:
	c6 = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if c6 != 0 {
		goto av
	}
	aX = aa
aw:
	aY = e + 60
	c9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	ab = base.B2i32(c9 <= 0)
	aZ = aX
	ac = aY
	goto ak
av:
	c7 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	c8 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn4614(m, c7)
	a = m.M
	b = m.StepsLeft
	aX = c8
	goto aw
al:
	if ab != 0 {
		goto d
	}
	a0 = 16
	a1 = 0
	I = e + 48
	goto am
ao:
	dc = *(*int32)(unsafe.Add(a, uint32(I)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+w-16)))
	ae = dd
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn8340(m, ae)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto au
	}
	goto ar
as:
	dh = *(*int32)(unsafe.Add(a, uint32(I)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+w-12)))
	m.StepsLeft = b - 1
	Fn4614(m, di)
	a = m.M
	b = m.StepsLeft
	af = ad + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	dj = base.B2i32(af < a4)
	if af < a4 {
		w = w + 24
		ad = af
		a2 = dj
		goto an
	}
	goto d
at:
	dl = *(*int32)(unsafe.Add(a, uint32(e+32)))
	m.StepsLeft = b - 1
	Fn4614(m, dl)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(e+48)))
	m.StepsLeft = b - 1
	Fn4614(m, dm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, e)
	a = m.M
	b = m.StepsLeft
	goto e
ad:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	goto ae
v:
	a6 = c + 12
	dz = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = dz&-4101 | 4
	dA = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c+80))) = 2
	*(*int64)(unsafe.Add(a, uint32(c+72))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+68))) = dA
	a7 = c + 84
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	J = base.B2i32(a8 == 0)
	K = a7
	L = a8
	goto w
x:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(u == 2) != 0 {
		goto ax
	}
ay:
	en = m.G1
	if en == 0 {
		goto az
	}
aA:
	goto y
ax:
	o = 0
	dD = m.G1
	if dD == 2 {
		goto aB
	}
	f = L
	ba = o
	ag = o
	bb = o
	bc = o
	bd = o
aC:
	dO = m.G1
	if dO == 2 {
		goto aD
	}
	be = o
aE:
	dV = m.G1
	if dV == 0 {
		goto aF
	}
	ah = ba
	bh = ag
	ai = bd
aG:
	d0 = m.G1
	if d0 == 0 {
		goto aH
	}
	bi = ah
	bj = bh
	N = bc
aI:
	x = bi
	aj = bj
	bk = bb
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = m.G1
	if d1 == 0 {
		goto aK
	}
	ak = bk
aL:
	d4 = m.G1
	bl = 0
	if base.B2i32(d4 == bl)|base.B2i32(be == bl) != 0 {
		goto aM
	}
aN:
	d6 = m.G1
	if d6 == 0 {
		goto aO
	}
f:
	ea = m.G1
	if ea == 0 {
		goto aP
	}
g:
	em = m.G1
	if em == 1 {
		P = J
		Q = K
		R = L
		S = 2
		goto a
	}
	goto ay
aB:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 24
	dH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(p)))
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = dI
	ba = dN
	ag = dJ
	bb = dK
	bc = dL
	bd = dM
	goto aC
aQ:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ai
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 24
	goto g
aD:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	be = dU
	goto aE
aF:
	dW = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if dW != 0 {
		goto aR
	}
	bf = ag
aS:
	bg = f + 60
	dZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	ah = base.B2i32(dZ <= 0)
	bh = bf
	ai = bg
	goto aG
aR:
	dX = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dY = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b - 1
	Fn4614(m, dX)
	a = m.M
	b = m.StepsLeft
	bf = dY
	goto aS
aH:
	if ah != 0 {
		goto f
	}
	bi = 16
	bj = 0
	N = f + 48
	goto aI
aK:
	d2 = *(*int32)(unsafe.Add(a, uint32(N)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+x-16)))
	ak = d3
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn8340(m, ak)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto aQ
	}
	goto aN
aO:
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+x-12)))
	m.StepsLeft = b - 1
	Fn4614(m, d8)
	a = m.M
	b = m.StepsLeft
	al = aj + 1
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	d9 = base.B2i32(al < bm)
	if al < bm {
		x = x + 24
		aj = al
		bk = d9
		goto aJ
	}
	goto f
aP:
	eb = *(*int32)(unsafe.Add(a, uint32(f+32)))
	m.StepsLeft = b - 1
	Fn4614(m, eb)
	a = m.M
	b = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, uint32(f+48)))
	m.StepsLeft = b - 1
	Fn4614(m, ec)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, f)
	a = m.M
	b = m.StepsLeft
	goto g
az:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	goto aA
z:
	bn = c + 88
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo != 0 {
		goto aT
	}
aU:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(c+100))) = bp
	*(*int64)(unsafe.Add(a, uint32(c+92))) = 0
	bq = c + 104
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	am = base.B2i32(br == bp)
	an = bq
	ao = br
	goto A
aT:
	m.StepsLeft = b - 1
	Fn4614(m, bo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	goto aU
B:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(u == 3) != 0 {
		goto aV
	}
aW:
	fb = m.G1
	if fb == 0 {
		goto aX
	}
aY:
	goto C
aV:
	r = 0
	er = m.G1
	if er == 2 {
		goto aZ
	}
	g = ao
	bt = r
	ap = r
	bu = r
	bv = r
	bw = r
a0:
	eC = m.G1
	if eC == 2 {
		goto a1
	}
	bx = r
a2:
	eJ = m.G1
	if eJ == 0 {
		goto a3
	}
	aq = bt
	bA = ap
	ar = bw
a4:
	eO = m.G1
	if eO == 0 {
		goto a5
	}
	bB = aq
	bC = bA
	O = bv
a6:
	y = bB
	as = bC
	bD = bu
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = m.G1
	if eP == 0 {
		goto a8
	}
	at = bD
a9:
	eS = m.G1
	bE = 0
	if base.B2i32(eS == bE)|base.B2i32(bx == bE) != 0 {
		goto ba
	}
bb:
	eU = m.G1
	if eU == 0 {
		goto bc
	}
h:
	eY = m.G1
	if eY == 0 {
		goto bd
	}
i:
	fa = m.G1
	if fa == 1 {
		P = am
		Q = an
		R = ao
		S = 3
		goto a
	}
	goto aW
aZ:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 24
	ev = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(s)))
	ex = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(s)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(s)+20))
	eB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = ew
	bt = eB
	ap = ex
	bu = ey
	bv = ez
	bw = eA
	goto a0
be:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ar
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 24
	goto i
a1:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bx = eI
	goto a2
a3:
	eK = *(*int32)(unsafe.Add(a, uint32(g+52)))
	if eK != 0 {
		goto bf
	}
	by = ap
bg:
	bz = g + 60
	eN = *(*int32)(unsafe.Add(a, uint32(bz)))
	aq = base.B2i32(eN <= 0)
	bA = by
	ar = bz
	goto a4
bf:
	eL = *(*int32)(unsafe.Add(a, uint32(g+16)))
	eM = *(*int32)(unsafe.Add(a, uint32(g+24)))
	m.StepsLeft = b - 1
	Fn4614(m, eL)
	a = m.M
	b = m.StepsLeft
	by = eM
	goto bg
a5:
	if aq != 0 {
		goto h
	}
	bB = 16
	bC = 0
	O = g + 48
	goto a6
a8:
	eQ = *(*int32)(unsafe.Add(a, uint32(O)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+y-16)))
	at = eR
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn8340(m, at)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		goto be
	}
	goto bb
bc:
	eV = *(*int32)(unsafe.Add(a, uint32(O)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV+y-12)))
	m.StepsLeft = b - 1
	Fn4614(m, eW)
	a = m.M
	b = m.StepsLeft
	au = as + 1
	bF = *(*int32)(unsafe.Add(a, uint32(ar)))
	eX = base.B2i32(au < bF)
	if au < bF {
		y = y + 24
		as = au
		bD = eX
		goto a7
	}
	goto h
bd:
	eZ = *(*int32)(unsafe.Add(a, uint32(g+32)))
	m.StepsLeft = b - 1
	Fn4614(m, eZ)
	a = m.M
	b = m.StepsLeft
	e0 = *(*int32)(unsafe.Add(a, uint32(g+48)))
	m.StepsLeft = b - 1
	Fn4614(m, e0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, g)
	a = m.M
	b = m.StepsLeft
	goto i
aX:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	goto aY
D:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = 0
	goto E
}
func Fn5078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, av, aw, ax, ay, az, c, aA, aB, aC, aD, aE, aF, aG, aH, q int32
	var r, G, k, P, l, Q, n, aI, aJ, aK, aL, aM, aN, aO, o, aP int32
	var R, S, g, h, p, aQ, T, aR, U, V, aS, aT, aU, aV, aW, H int32
	var aX, aY, aZ, s, I, W, a0, a1, a2, a3, a4, a5, a6, X, a7, a8 int32
	var J, a9, Y, Z, ba, bb, aa, bc, bd, be, bf, bg, bh, bi, K, bj int32
	var bk, bl, ab, bm, L, bn, t, bo, N, bp, bq, ac, br, u, bs, ad int32
	var bt, bu, bv, bw, bx, by, bz, d, bA, bB, bC, bD, bE, bF, bG, ae int32
	var bH, af, bI, bJ, bK, ag, bL, bM, ah, ai, bN, bO, bP, bQ, bR, bS int32
	var aj, bT, bU, bV, bW, bX, ak, bY, j, bZ, al, am, an, v, O, w int32
	var e, ao, b0, ap, b1, b2, aq, b3, x, b4, ar, b5, b6, as, b7, y int32
	var b8, at, au, b9, z, A, B, C, D, E, F, ca, cb, cc, cd, ce int32
	var cf, f, cg, ch, ci int32
	i = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	q = l0
	r = l1
	G = l2
	k = i
	P = i
	l = i
	Q = i
	n = i
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	o = i
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	g = G
	h = P
	p = Q
k:
	aQ = m.G1
	if g != 0 {
		goto l
	}
	T = 1
m:
	if T != 0 {
		goto n
	}
	u = q
o:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(o == 2) != 0 {
		goto p
	}
	j = l
q:
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	am = u
	an = g
	v = p
	O = n
s:
	w = am
	e = an
	ao = k
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
	x = ao
v:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(o == 3) != 0 {
		goto w
	}
	as = x
x:
	b7 = m.G1
	if b7 == 0 {
		goto y
	}
	y = e
b:
	b8 = m.G1
	if b8 != 0 {
		goto z
	}
	at = 6
A:
	au = at
B:
	b9 = m.G1
	if b9 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 32
	az = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = aA
	r = aH
	G = aB
	k = aC
	P = aD
	l = aE
	Q = aF
	n = aG
	goto g
a:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = F
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = E
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 32
	m.StepsLeft = b
	return 0
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	o = aO
	goto i
j:
	R = m.G0
	S = R - 16
	m.G0 = S
	g = base.B2i32(G == 0)
	h = S
	p = R
	goto k
l:
	T = aQ
	goto m
n:
	aR = m.G1
	U = 0
	if base.B2i32(aR == U)|base.B2i32(o == U) != 0 {
		goto D
	}
	L = q
E:
	bn = m.G1
	if bn == 0 {
		goto F
	}
	t = L
G:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(o == 1) != 0 {
		goto H
	}
	ac = t
I:
	br = m.G1
	if br == 0 {
		y = g
		goto b
	}
	u = ac
	goto o
D:
	V = 0
	aS = m.G1
	if aS == 2 {
		goto J
	}
	s = 16913139
	I = 5
	W = V
K:
	a0 = m.G1
	if a0 == 2 {
		goto L
	}
	X = V
M:
	a7 = m.G1
	if a7 == 0 {
		goto N
	}
	J = W
O:
	a9 = m.G1
	Y = 0
	if base.B2i32(a9 == Y)|base.B2i32(X == Y) != 0 {
		goto P
	}
	aa = s
Q:
	bc = m.G1
	if bc == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bm = m.G1
	if bm == 1 {
		z = q
		A = g
		B = k
		C = l
		D = p
		E = n
		F = 0
		goto a
	}
	L = ab
	goto E
J:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	aY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	s = aX
	I = aY
	W = aZ
	goto K
S:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = Z
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(K))) = s
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	ab = 0
	goto c
L:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	X = a6
	goto M
N:
	a8 = *(*int32)(unsafe.Add(a, _consts[16]))
	J = a8
	goto O
P:
	Z = 0
	m.StepsLeft = b - 1
	ba = Fn7551(m, J, s, I, Z)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto S
	}
	aa = ba
	goto Q
R:
	ab = aa
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	t = h + 12
	goto G
H:
	N = 1
	m.StepsLeft = b - 1
	bp = Fn5077(m, N, t, r)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == N {
		z = t
		A = g
		B = k
		C = l
		D = p
		E = n
		F = N
		goto a
	}
	ac = bp
	goto I
p:
	ad = 0
	bt = m.G1
	if bt == 2 {
		goto T
	}
	d = u
U:
	bA = m.G1
	if bA == 2 {
		goto V
	}
	ae = ad
W:
	bH = m.G1
	if bH != 0 {
		goto X
	}
	af = base.B2i32(d == 0)
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
aa:
	bK = m.G1
	ag = 0
	if base.B2i32(bK == ag)|base.B2i32(ae == ag) != 0 {
		goto ab
	}
	ah = d
ac:
	ai = ah
ad:
	bN = m.G1
	if bN == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bY = m.G1
	if bY == 1 {
		z = u
		A = g
		B = k
		C = l
		D = p
		E = n
		F = 2
		goto a
	}
	j = ak
	goto q
T:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	d = bz
	goto U
af:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + aj
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = d
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + aj
	ak = 0
	goto d
V:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ae = bG
	goto W
X:
	af = ad
	goto Y
Z:
	if af != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bJ&31 == 7 {
		ai = d
		goto ad
	}
e:
	goto aa
ab:
	m.StepsLeft = b - 1
	bL = Fn6095(m, d, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto af
	}
	ah = bL
	goto ac
ae:
	ak = ai
	goto d
r:
	if j == 2 {
		au = 0
		goto B
	}
	al = 0
	am = al
	an = al
	v = j + 12
	O = j + 20
	goto s
u:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if ap&8192 == 0 {
		goto ag
	}
	if uint32(int32(uint32(ap)>>15)&127) <= uint32(e) {
		y = e
		goto b
	}
	aq = v
ah:
	b3 = *(*int32)(unsafe.Add(a, uint32(w+aq)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b3
	x = h + 12
	goto v
ag:
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b1 <= e {
		y = e
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(O)))
	aq = b2
	goto ah
w:
	ar = 1
	m.StepsLeft = b - 1
	b5 = Fn5077(m, ar, x, r)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == ar {
		z = w
		A = e
		B = x
		C = j
		D = v
		E = O
		F = 3
		goto a
	}
	as = b5
	goto x
y:
	w = w + 4
	e = e + 1
	ao = as
	goto t
z:
	at = y
	goto A
C:
	m.G0 = h + 16
	m.StepsLeft = b
	return au
}
func Fn5100(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bf, bg, bh, bi, bj, n, bk, bl, bm, bn, bo, g, r, aq, c int32
	var ar, bp, bq, br, bs, bt, bu, bv, d, bw, bx, as, h, L, at, by int32
	var s, bz, t, bA, bB, bC, bD, bE, u, bF, bG, bH, bI, v, N, O int32
	var P, bJ, bK, bL, bM, bN, bO, bP, Q, bQ, bR, w, bS, au, av, bT int32
	var bU, o, bV, bW, bX, bY, R, S, T, bZ, b0, aw, b1, ax, b2, ay int32
	var az, aA, aB, aC, b3, b4, b5, b6, b7, b8, x, b9, ca, cb, aD, cc int32
	var e, cd, ce, aE, aF, cf, y, cg, aG, ch, ci, cj, ck, cl, U, cm int32
	var cn, co, V, z, W, cp, cq, cr, cs, ct, cu, cv, X, cw, aH, cx int32
	var cy, Y, cz, cA, cB, cC, cD, cE, aI, cF, cG, Z, A, cH, cI, cJ int32
	var cK, cL, cM, cN, aa, cO, aJ, cP, cQ, aK, cR, cS, aL, cT, cU, cV int32
	var cW, cX, cY, aM, cZ, c0, c1, aN, c2, c3, aO, aP, c4, c5, c6, c7 int32
	var c8, c9, ab, da, db, dc, aQ, dd, de, aR, df, aS, aT, aU, aV, B int32
	var f, dg, dh, C, p, di, dj, dk, dl, dm, dn, ac, do, dp, dq, D int32
	var ad, ae, dr, ds, dt, du, dv, dw, dx, dy, aW, aX, dz, dA, aY, dB int32
	var dC, dD, dE, dF, dG, dH, af, dI, dJ, dK, aZ, dL, E, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, ag, dU, dV, dW, dX, dY, dZ, d0, d1, a0, d2 int32
	var d3, d4, d5, d6, d7, d8, a1, d9, ea, eb, ec, ed, ee, ef, a2, F int32
	var G, eg, eh, H, ei, a3, ej, ek, el, em, en, ah, eo, ep, eq, ai int32
	var I, aj, er, es, et, eu, ev, ew, ex, ak, ey, a4, ez, eA, al, eB int32
	var eC, eD, eE, eF, eG, a5, eH, eI, am, J, eJ, eK, eL, eM, eN, eO int32
	var eP, an, eQ, a6, eR, eS, a7, eT, eU, a8, eV, eW, eX, eY, eZ, e0 int32
	var a9, e1, e2, e3, ba, e4, e5, bb, bc, e6, e7, e8, e9, fa, fb, ao int32
	var fc, fd, fe, ff, fg, ap, bd, be, fh, fi, fj, fk, i, j, k, l int32
	var fl, fm, fn, fo, fp, fq, q, fr, fs, ft int32
	K = 0
	bf = m.G1
	if bf == 2 {
		goto j
	}
	g = l0
	r = l1
	aq = K
	c = 6
	ar = K
k:
	bp = m.G1
	if bp == 2 {
		goto l
	}
	d = K
m:
	bw = m.G1
	if bw != 0 {
		goto n
	}
	bx = m.G0
	as = bx - 16
	m.G0 = as
	h = as
	L = 2
	at = base.B2i32(r == 0)
o:
	by = m.G1
	s = 0
	bz = m.G1
	if base.B2i32(at&base.B2i32(by == s) == s)&(base.B2i32(bz == s)|base.B2i32(d == s)) != 0 {
		goto p
	}
	e = L
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
s:
	ce = m.G1
	if ce == 0 {
		goto t
	}
	y = g
u:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
w:
	de = m.G1
	if de == 0 {
		goto x
	}
	aR = y
y:
	df = m.G1
	if df != 0 {
		goto z
	}
	aS = base.B2i32(c != 6)
	if aS == 0 {
		B = aS
		f = 18720532
		goto b
	}
	aT = base.B2i32(c != 26)
	if c != 26 {
		a2 = aT
		F = c
		G = e
		goto A
	}
	aU = aT
	aV = 18720536
B:
	B = aU
	f = aV
b:
	dg = m.G1
	if dg == 0 {
		goto C
	}
	C = B
	p = c
D:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(d == 2) != 0 {
		goto E
	}
	E = C
F:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
H:
	ef = m.G1
	if ef == 0 {
		goto I
	}
	a2 = E
	F = p
	G = f
A:
	eg = m.G1
	if eg == 0 {
		goto J
	}
	H = a2
K:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	fg = m.G1
	if fg == 0 {
		goto N
	}
	ap = H
	bd = F
	be = G
O:
	fh = m.G1
	if fh == 0 {
		goto P
	}
Q:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(d == 5) != 0 {
		goto R
	}
S:
	fk = m.G1
	if fk == 0 {
		goto T
	}
	m.StepsLeft = b
	return
j:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 20
	bj = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+16))
	g = bk
	r = bm
	aq = bo
	c = bl
	ar = bn
	goto k
a:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = l
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 20
	m.StepsLeft = b
	return
l:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	d = bv
	goto m
n:
	h = aq
	L = ar
	at = 0
	goto o
p:
	t = 0
	bA = m.G1
	if bA == 2 {
		goto U
	}
	v = r
	N = t
	O = t
	P = t
V:
	bJ = m.G1
	if bJ == 2 {
		goto W
	}
	Q = t
X:
	bQ = m.G1
	if bQ == 0 {
		goto Y
	}
	w = v
Z:
	bS = m.G1
	au = 0
	if base.B2i32(bS == au)|base.B2i32(Q == au) != 0 {
		goto aa
	}
ab:
	bU = m.G1
	if bU == 0 {
		goto ac
	}
	o = w
ad:
	bV = m.G1
	if bV == 0 {
		goto ae
	}
	R = N
	S = O
	T = P
af:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(Q == 1) != 0 {
		goto ag
	}
	ax = o
ah:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cc = m.G1
	if cc == 1 {
		i = g
		j = c
		k = L
		l = 0
		goto a
	}
	e = aD
	goto q
U:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = bF
	N = bI
	O = bG
	P = bH
	goto V
d:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aC
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = az
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	aD = 0
	goto c
W:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	Q = bP
	goto X
Y:
	if v != 0 {
		o = v
		goto ad
	}
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	w = bR
	goto Z
aa:
	av = 0
	m.StepsLeft = b - 1
	Fn3992(m, w, 16845264, av)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		ay = w
		az = N
		aA = O
		aB = P
		aC = av
		goto d
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bW = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	bX = Fn9839(m, o)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, _consts[19]))
	R = bX
	S = bY
	T = bW
	goto af
ag:
	m.StepsLeft = b - 1
	b0 = Fn7526(m, T, o, R, S)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b1 = m.G1
	if b1 == aw {
		ay = o
		az = R
		aA = S
		aB = T
		aC = aw
		goto d
	}
	ax = b0
	goto ah
ai:
	aD = ax
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	goto s
t:
	switch g {
	case 0:
		aR = g
		goto y
	case 1:
	default:
		ap = g
		bd = c
		be = e
		goto O
	}
	aE = base.B2i32(c != 6)
	if aE == 0 {
		B = aE
		f = 18720520
		goto b
	}
	aF = base.B2i32(c != 26)
	if aF == 0 {
		B = aF
		f = 18720524
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, _consts[65]))
	y = cf
	goto u
v:
	aG = 0
	ch = m.G1
	if ch == 2 {
		goto aj
	}
	V = y
	z = c
	W = e
ak:
	cp = m.G1
	if cp == 2 {
		goto al
	}
	X = aG
am:
	cw = m.G1
	aH = 0
	if base.B2i32(cw == aH)|base.B2i32(X == aH) != 0 {
		goto an
	}
	Y = z
ao:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(X == 1) != 0 {
		goto ap
	}
aq:
	c3 = m.G1
	if c3 == 0 {
		goto ar
	}
as:
	aQ = 1
	dd = m.G1
	if dd == aQ {
		i = y
		j = c
		k = e
		l = aQ
		goto a
	}
	goto w
aj:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 12
	cl = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	cn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	co = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = cm
	z = cn
	W = co
	goto ak
e:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aP
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = V
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = W
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	goto as
al:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	X = cv
	goto am
an:
	m.StepsLeft = b - 1
	cx = Fn4093(m, z, W)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aO = z
		aP = 0
		goto e
	}
	Y = cx
	goto ao
ap:
	cA = m.G1
	if cA == 2 {
		goto at
	}
	Z = V
	A = Y
au:
	cH = m.G1
	if cH == 2 {
		goto av
	}
	aa = aG
aw:
	cO = m.G1
	aJ = 0
	if base.B2i32(cO == aJ)|base.B2i32(aa == aJ) != 0 {
		goto ax
	}
ay:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(aa == 1) != 0 {
		goto az
	}
aA:
	cS = m.G1
	if cS == 0 {
		goto aB
	}
aC:
	aN = 1
	c2 = m.G1
	if c2 == aN {
		aO = Y
		aP = aN
		goto e
	}
	goto aq
at:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(aI)))
	cG = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	Z = cG
	A = cF
	goto au
f:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aL
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = A
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = Z
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 8
	goto aC
av:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aa = cN
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3431(m, A, Z)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		aL = 0
		goto f
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4121(m, A)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cR = m.G1
	if cR == aK {
		aL = aK
		goto f
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aU = aR
	aV = e
	goto B
C:
	dh = *(*int32)(unsafe.Add(a, uint32(f)))
	C = h + 12
	p = dh
	goto D
E:
	dj = m.G1
	if dj == 2 {
		goto aD
	}
	D = 1
	ad = C
	ae = p
aE:
	dr = m.G1
	ds = m.G1
	if ds == 2 {
		goto aF
	}
	aW = 0
aG:
	if base.B2i32(dr == 0)|base.B2i32(aW == 0) != 0 {
		goto aH
	}
	aY = D
aI:
	dB = m.G1
	if dB == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dL = m.G1
	if dL == 1 {
		i = C
		j = p
		k = f
		l = 2
		goto a
	}
	E = aZ
	goto F
aD:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 12
	dn = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(ac)))
	dp = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	D = do
	ad = dp
	ae = dq
	goto aE
aK:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aX
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(af))) = D
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	aZ = 0
	goto g
aF:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aW = dy
	goto aG
aH:
	aX = 0
	m.StepsLeft = b - 1
	dz = Fn6085(m, D, ad, ae, aX)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto aK
	}
	aY = dz
	goto aI
aJ:
	aZ = aY
	goto g
G:
	dN = m.G1
	if dN == 2 {
		goto aL
	}
	ag = E
aM:
	dU = m.G1
	dV = m.G1
	if dV == 2 {
		goto aN
	}
	a0 = 0
aO:
	if base.B2i32(dU == 0)|base.B2i32(a0 == 0) != 0 {
		goto aP
	}
aQ:
	d3 = m.G1
	if d3 == 0 {
		goto aR
	}
aS:
	ee = m.G1
	if ee == 1 {
		i = E
		j = p
		k = f
		l = 3
		goto a
	}
	goto H
aL:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	ag = dT
	goto aM
aT:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + a1
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ag
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + a1
	goto aS
aN:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	a0 = d1
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4133(m, ag, 6, 10)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto aT
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	eh = *(*int32)(unsafe.Add(a, _consts[66]))
	H = eh
	goto K
L:
	a3 = 0
	ej = m.G1
	if ej == 2 {
		goto aU
	}
	ai = H
	I = F
	aj = G
aV:
	er = m.G1
	if er == 2 {
		goto aW
	}
	ak = a3
aX:
	ey = m.G1
	a4 = 0
	if base.B2i32(ey == a4)|base.B2i32(ak == a4) != 0 {
		goto aY
	}
	al = I
aZ:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(ak == 1) != 0 {
		goto a0
	}
a1:
	e5 = m.G1
	if e5 == 0 {
		goto a2
	}
a3:
	ff = m.G1
	if ff == 1 {
		i = H
		j = F
		k = G
		l = 4
		goto a
	}
	goto M
aU:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 12
	en = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(ah)))
	ep = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = eo
	I = ep
	aj = eq
	goto aV
h:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = bc
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ai
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aj
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 12
	goto a3
aW:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ak = ex
	goto aX
aY:
	m.StepsLeft = b - 1
	ez = Fn4093(m, I, aj)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		bb = I
		bc = 0
		goto h
	}
	al = ez
	goto aZ
a0:
	eC = m.G1
	if eC == 2 {
		goto a4
	}
	am = ai
	J = al
a5:
	eJ = m.G1
	if eJ == 2 {
		goto a6
	}
	an = a3
a7:
	eQ = m.G1
	a6 = 0
	if base.B2i32(eQ == a6)|base.B2i32(an == a6) != 0 {
		goto a8
	}
a9:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(an == 1) != 0 {
		goto ba
	}
bb:
	eU = m.G1
	if eU == 0 {
		goto bc
	}
bd:
	ba = 1
	e4 = m.G1
	if e4 == ba {
		bb = al
		bc = ba
		goto h
	}
	goto a1
a4:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 8
	eG = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(a5)))
	eI = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	am = eI
	J = eH
	goto a5
i:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = a8
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = J
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = am
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 8
	goto bd
a6:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	an = eP
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn3431(m, J, am)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		a8 = 0
		goto i
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn4121(m, J)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	eT = m.G1
	if eT == a7 {
		a8 = a7
		goto i
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4012(m, 16906253, h)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		i = ap
		j = bd
		k = be
		l = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5313(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aK, aL, aM, aN, aO, A, aP, aQ, aR, g, B, U, aS, aT, aU int32
	var aV, aW, aX, aY, d, aZ, a0, C, a1, a2, h, c, V, a3, a4, W int32
	var a5, a6, s, a7, X, Y, o, Z, a8, t, a9, D, ba, bb, bc, bd int32
	var be, aa, bf, bg, u, ab, bh, bi, bj, bk, bl, bm, bn, ac, bo, ad int32
	var e, ae, bp, bq, br, af, bs, bt, E, bu, ag, bv, bw, bx, by, bz int32
	var bA, bB, ah, bC, bD, bE, ai, aj, bF, ak, bG, bH, al, F, am, bI int32
	var bJ, v, bK, bL, an, w, p, bM, G, bN, bO, bP, bQ, bR, i, bS int32
	var bT, bU, bV, bW, bX, H, I, J, x, ao, ap, bY, bZ, b0, b1, b2 int32
	var b3, b4, aq, b5, b6, K, ar, L, N, b7, as, b8, b9, at, ca, cb int32
	var cc, cd, ce, cf, cg, j, ch, ci, cj, au, ck, O, cl, q, av, cm int32
	var cn, y, co, aw, cp, cq, cr, cs, ct, ax, cu, cv, f, ay, cw, cx int32
	var cy, cz, cA, cB, cC, az, cD, cE, P, cF, cG, Q, cH, aA, aB, cI int32
	var cJ, aC, aD, cK, cL, cM, cN, cO, cP, cQ, aE, cR, cS, cT, aF, cU int32
	var r, cV, cW, cX, cY, aG, R, aH, cZ, aI, aJ, c0, c1, S, c2, c3 int32
	var c4, k, l, n, c5, c6, c7, c8, c9, da, T, db, dc, dd int32
	z = 0
	aK = m.G1
	if aK == 2 {
		goto f
	}
	g = l0
	B = l1
	U = z
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	d = z
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	h = B
	c = U
	V = z
k:
	a3 = m.G1
	if a3|V == 0 {
		goto l
	}
	a4 = m.G1
	W = 0
	if base.B2i32(a4 == W)|base.B2i32(d == W) != 0 {
		goto m
	}
	s = h
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	Y = s
p:
	o = g
	Z = Y
q:
	a8 = m.G1
	if a8 != 0 {
		goto r
	}
	t = c + 28
s:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	ak = t
u:
	bG = m.G1
	if bG == 0 {
		goto v
	}
	v = ak
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	w = o
	p = v
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	O = w
A:
	cl = m.G1
	if cl == 0 {
		R = O
		aH = p
		goto B
	}
	q = O
	av = p
C:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	y = av
E:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	r = y
G:
	cV = m.G1
	if cV == 0 {
		goto H
	}
I:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	aG = q
K:
	R = aG
	aH = r
B:
	cZ = m.G1
	if cZ == 0 {
		goto L
	}
	aI = R
	aJ = aH
M:
	c0 = m.G1
	if c0 == 0 {
		goto N
	}
	S = aI
O:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
Q:
	c4 = m.G1
	if c4 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	g = aP
	B = aQ
	U = aR
	goto g
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = n
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(T))) = k
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = c
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	m.StepsLeft = b
	return 0
h:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	d = aY
	goto i
j:
	a0 = m.G0
	C = a0 - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = B
	a1 = *(*int32)(unsafe.Add(a, _consts[67]))
	a2 = *(*int32)(unsafe.Add(a, _consts[68]))
	h = a2
	c = C
	V = base.B2i32(a1 != g)
	goto k
l:
	o = h
	Z = h
	goto q
m:
	m.StepsLeft = b - 1
	a5 = Fn6082(m, g, h)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		k = g
		l = h
		n = 0
		goto a
	}
	s = a5
	goto n
o:
	X = base.B2i32(s&-3 == 0)
	if s&-3 == 0 {
		aI = g
		aJ = X
		goto M
	}
	Y = X
	goto p
r:
	t = Z
	goto s
t:
	D = 0
	ba = m.G1
	if ba == 2 {
		goto S
	}
	u = t
	ab = D
T:
	bh = m.G1
	if bh == 2 {
		goto U
	}
	ac = D
V:
	bo = m.G1
	if bo == 0 {
		goto W
	}
	e = ab
	ae = D
X:
	bp = m.G1
	if bp == 0 {
		goto Y
	}
Z:
	br = m.G1
	af = 0
	if base.B2i32(br == af)|base.B2i32(ac == af) != 0 {
		goto aa
	}
	E = e
ab:
	bu = m.G1
	if bu == 0 {
		goto ac
	}
ad:
	ag = E
ae:
	bv = m.G1
	if bv == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aj = 1
	bF = m.G1
	if bF == aj {
		k = o
		l = t
		n = aj
		goto a
	}
	ak = ai
	goto u
S:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	u = bf
	ab = bg
	goto T
ag:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = u
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = e
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	ai = 0
	goto b
U:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ac = bn
	goto V
W:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	e = ad
	ae = base.B2i32(ad == 0)
	goto X
Y:
	if ae != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if bq&31 == 5 {
		ag = e
		goto ae
	}
c:
	goto Z
aa:
	m.StepsLeft = b - 1
	bs = Fn6093(m, e, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto ag
	}
	E = bs
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	goto ad
af:
	ai = ag
	goto b
v:
	bH = m.G0
	al = 16
	F = bH - al
	m.G0 = F
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = am
	bI = *(*int32)(unsafe.Add(a, uint32(am+8)))
	m.StepsLeft = b - 1
	bJ = Fn8587(m, bI)
	a = m.M
	b = m.StepsLeft
	m.G0 = F + al
	v = base.B2i32(base.B2i32(bJ != 0) == 0)
	goto w
x:
	if v != 0 {
		q = o
		av = v
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	bL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bL
	an = c + 8
	w = an
	p = an
	goto y
z:
	G = 0
	bN = m.G1
	if bN == 2 {
		goto ah
	}
	H = 3031
	I = w
	J = 3032
	x = p
	ao = G
	ap = G
ai:
	bY = m.G1
	if bY == 2 {
		goto aj
	}
	aq = G
ak:
	b5 = m.G1
	if b5 == 0 {
		goto al
	}
	L = ao
	N = ap
am:
	b7 = m.G1
	as = 0
	if base.B2i32(b7 == as)|base.B2i32(aq == as) != 0 {
		goto an
	}
	at = x
ao:
	ca = m.G1
	if ca == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ck = m.G1
	if ck == 1 {
		k = w
		l = p
		n = 2
		goto a
	}
	O = au
	goto A
ah:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 24
	bR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	H = bS
	I = bT
	J = bU
	x = bV
	ao = bX
	ap = bW
	goto ai
aq:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = L
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 24
	au = 0
	goto d
aj:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aq = b4
	goto ak
al:
	b6 = m.G0
	K = b6 - 16
	m.G0 = K
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ar
	L = ar
	N = K
	goto am
an:
	m.StepsLeft = b - 1
	b8 = Fn4148(m, L, H, I, J, x)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aq
	}
	at = b8
	goto ao
ap:
	m.G0 = N + 16
	au = at
	goto d
D:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = cn
	goto E
F:
	aw = 0
	cp = m.G1
	if cp == 2 {
		goto ar
	}
	f = y
	ay = aw
as:
	cw = m.G1
	if cw == 2 {
		goto at
	}
	az = aw
au:
	cD = m.G1
	if cD == 0 {
		goto av
	}
	P = ay
aw:
	cF = m.G1
	if cF == 0 {
		goto ax
	}
	Q = P
ay:
	cH = m.G1
	aA = 0
	if base.B2i32(cH == aA)|base.B2i32(az == aA) != 0 {
		goto az
	}
	aC = f
aA:
	aD = aC
aB:
	cK = m.G1
	if cK == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cU = m.G1
	if cU == 1 {
		k = q
		l = y
		n = 3
		goto a
	}
	r = aF
	goto G
ar:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(ax)))
	cv = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	f = cu
	ay = cv
	goto as
aD:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = f
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Q
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	aF = 0
	goto e
at:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	az = cC
	goto au
av:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	P = base.B2i32(cE&18432 == 2048)
	goto aw
ax:
	if P != 0 {
		aD = f
		goto aB
	}
	m.StepsLeft = b - 1
	cG = Fn6056(m, f)
	a = m.M
	b = m.StepsLeft
	Q = cG
	goto ay
az:
	aB = 1
	m.StepsLeft = b - 1
	cI = Fn7531(m, Q, f, aB)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == aB {
		goto aD
	}
	aC = cI
	goto aA
aC:
	aF = aD
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	goto I
J:
	m.StepsLeft = b - 1
	cX = Fn5311(m, q, r, 128)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		k = q
		l = r
		n = 4
		goto a
	}
	aG = cX
	goto K
L:
	m.G0 = c + 32
	m.StepsLeft = b
	return R
N:
	c1 = *(*int32)(unsafe.Add(a, _consts[2]))
	S = c1
	goto O
P:
	m.StepsLeft = b - 1
	Fn3992(m, S, 16985325, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		k = S
		l = aJ
		n = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5335(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, O, P, Q, R, S, t, T, U, V, c, g, z, W, X, Y int32
	var Z, aa, ab, ac, h, ad, e, ae, af, A, B, C, n, f, ag, u int32
	var D, ah, E, ai, aj, ak, F, al, d, i, am, G, an, H, I, ao int32
	var ap, j, k, aq, J, ar, as, v, w, at, au, o, av, aw, ax, K int32
	var L, N, ay, az, x, aA, aB, aC, p, q, r, s, aD, aE, aF, aG int32
	var aH, aI, y, aJ, aK, aL int32
	l = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	c = l0
	g = l
	z = l
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	h = l
g:
	ad = m.G1
	if ad != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	C = l
	n = g
	f = e
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
m:
	ah = m.G1
	E = 0
	if base.B2i32(ah == E)|base.B2i32(h == E) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	j = n
	k = f
b:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	v = j
	w = k
v:
	at = m.G1
	if at == 0 {
		goto w
	}
	o = c
x:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	ax = m.G1
	if ax == 0 {
		goto A
	}
	K = o
	L = v
	N = w
B:
	ay = m.G1
	if ay == 0 {
		goto C
	}
	x = K
D:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
F:
	aC = m.G1
	if aC == 0 {
		goto G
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
	t = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	U = *(*int32)(unsafe.Add(a, uint32(t)+4))
	V = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = T
	g = V
	z = U
	goto e
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = s
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = q
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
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
	h = ac
	goto g
h:
	e = z
	goto i
j:
	if e != 0 {
		j = g
		k = e
		goto b
	}
	if c&3 != 0 {
		j = g
		k = e
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 12 {
		j = g
		k = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	B = A & -2
	C = B
	n = A
	f = B
	goto k
l:
	u = C
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 17968496 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if D != 0 {
		u = D
		goto H
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4018(m, f, 17968496)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		p = c
		q = n
		r = f
		s = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	F = c + 20
	if n&1 == 0 {
		goto I
	}
	d = F
J:
	i = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if i&512 != 0 {
		v = i
		w = f
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if am != 0 {
		K = c
		L = i
		N = f
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G == 0 {
		goto c
	}
	if i&2 != 0 {
		goto K
	}
	H = i
L:
	if H&4 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(I-8)))
	if ao != ap {
		goto M
	}
	m.StepsLeft = b - 1
	Fn9848(m, I-24)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 8589934592
	m.StepsLeft = b
	return c
I:
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	d = al
	goto J
K:
	m.StepsLeft = b - 1
	Fn9848(m, G)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(d+8)))
	H = an
	goto L
M:
	*(*int32)(unsafe.Add(a, _consts[69])) = 28
	goto c
s:
	m.StepsLeft = b - 1
	Fn4019(m, c, 16829774)
	a = m.M
	b = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		p = c
		q = j
		r = k
		s = J
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	au = *(*int32)(unsafe.Add(a, _consts[70]))
	o = au
	goto x
y:
	m.StepsLeft = b - 1
	Fn3992(m, o, 16984316, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		p = o
		q = v
		r = w
		s = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	az = *(*int32)(unsafe.Add(a, _consts[71]))
	x = az
	goto D
E:
	m.StepsLeft = b - 1
	Fn3992(m, x, 16985616, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		p = x
		q = L
		r = N
		s = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5400(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, al, am, an, ao, ap, e, aq, ar, as, at, au, av, aw, j, P int32
	var Q, R, S, G, T, ax, ay, az, aA, aB, aC, aD, k, aE, aF, q int32
	var U, aG, aH, aI, r, l, c, n, s, t, aJ, V, aK, aL, aM, aN int32
	var u, g, v, aO, W, aP, aQ, H, X, Y, h, o, i, w, aR, x int32
	var aS, Z, aa, ab, p, ac, y, aT, aU, ad, z, aV, aW, aX, I, aY int32
	var ae, af, J, ag, ah, ai, aj, ak, aZ, K, L, N, a0, a1, O, a2 int32
	var a3, a4, A, B, C, D, E, F, a5, a6, a7, a8, a9, ba, f, bb int32
	var bc, bd int32
	d = 0
	al = m.G1
	if al == 2 {
		goto c
	}
	j = l0
	P = d
	Q = d
	R = d
	S = d
	G = d
	T = d
d:
	ax = m.G1
	if ax == 2 {
		goto e
	}
	k = d
f:
	aE = m.G1
	if aE == 0 {
		goto g
	}
	r = j
	l = P
	c = Q
	n = R
	s = S
	t = T
h:
	aJ = m.G1
	V = 0
	if base.B2i32(aJ == V)|base.B2i32(k == V) != 0 {
		goto i
	}
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	u = r
	g = s
	v = G
l:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	h = u
	o = l
	i = n
	w = v
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	x = o
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	aa = h
	ab = x
t:
	p = aa
	ac = ab
	y = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	if aT == 0 {
		goto v
	}
	z = ac
w:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	I = z
y:
	aY = m.G1
	if aY == 0 {
		goto z
	}
	ag = p
	ah = y
A:
	ai = ag
	aj = I
	ak = ah
B:
	aZ = m.G1
	if aZ == 0 {
		goto C
	}
	K = ai
	L = aj
	N = ak
b:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	O = K
E:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 28
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = aq
	P = aw
	Q = ar
	R = as
	S = at
	G = au
	T = av
	goto d
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = F
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 28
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
	k = aD
	goto f
g:
	aF = m.G0
	q = aF - 16
	m.G0 = q
	U = 8
	aG = *(*int32)(unsafe.Add(a, uint32(j+U)))
	aH = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	r = q + 12
	l = aH
	c = q
	n = aG
	s = q + U
	t = aI
	goto h
i:
	m.StepsLeft = b - 1
	Fn5324(m, t, r, s)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		A = r
		B = l
		C = n
		D = s
		E = G
		F = 0
		goto a
	}
	goto j
k:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, _consts[72]))
	u = aN
	g = aM
	v = c + 4
	goto l
m:
	m.StepsLeft = b - 1
	Fn5399(m, u, g, l, n, v, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	aP = m.G1
	if aP == W {
		A = u
		B = l
		C = n
		D = g
		E = v
		F = W
		goto a
	}
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = H + X
	h = H
	o = Y
	i = X
	w = base.B2i32(uint32(Y) < uint32(H))
	goto p
q:
	if w != 0 {
		K = h
		L = o
		N = i
		goto b
	}
	if uint32(g) < uint32(o) {
		K = h
		L = o
		N = i
		goto b
	}
	x = base.B2i32(i == 0)
	goto r
s:
	if x != 0 {
		ai = h
		aj = x
		ak = i
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = Z + h
	ab = Z
	goto t
v:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ad = 1
	z = aU<<(uint(ad)%32) | ad
	goto w
x:
	m.StepsLeft = b - 1
	aW = Fn8776(m, z)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		A = p
		B = z
		C = y
		D = g
		E = w
		F = 2
		goto a
	}
	I = aW
	goto y
z:
	ae = 1
	af = p + ae
	J = y - ae
	if J != 0 {
		p = af
		ac = I
		y = J
		goto u
	}
	ag = af
	ah = J
	goto A
C:
	m.G0 = c + 16
	m.StepsLeft = b
	return t
D:
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = a1
	goto E
F:
	m.StepsLeft = b - 1
	Fn3992(m, O, 16984547, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		A = O
		B = L
		C = N
		D = g
		E = w
		F = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aa, ab, ac, ad, ae, l, af, ag, ah, n, w, x, ai, aj, ak int32
	var al, am, an, ao, o, ap, aq, y, z, A, B, C, c, d, f, D int32
	var E, F, ar, as, g, at, G, H, I, p, q, J, K, L, N, O int32
	var r, P, Q, au, R, S, T, i, j, h, av, aw, k, ax, U, ay int32
	var az, V, aA, aB, aC, s, t, aD, aE, u, aF, W, aG, aH, X, Y int32
	var Z, aI, aJ, aK, aL, aM, aN, v, aO, aP, aQ int32
	e = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	n = l0
	w = l1
	x = e
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	o = e
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	c = n
	d = w
	f = x
	D = e
	E = e
	F = e
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	j = c
	h = d
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	k = j
m:
	ax = m.G1
	U = 0
	if base.B2i32(ax == U)|base.B2i32(o == U) != 0 {
		goto n
	}
o:
	az = m.G1
	if az == 0 {
		goto p
	}
	V = k
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	s = V
	t = h
a:
	aD = m.G1
	if aD == 0 {
		goto s
	}
	u = s
t:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	aH = m.G1
	if aH == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = af
	w = ag
	x = ah
	goto e
b:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Z
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 12
	m.StepsLeft = b
	return 0
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	o = ao
	goto g
h:
	aq = m.G0
	y = aq - 16
	m.G0 = y
	z = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = A + l2
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	c = C
	d = z
	f = y
	D = C & 1
	E = A
	F = B
	goto i
j:
	if D == 0 {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(at) < uint32(l2+1) {
		s = c
		t = d
		goto a
	}
	i = int32(uint32(c) >> 1)
c:
	j = base.B2i32(uint32(i) < 6)
	h = i
	goto k
y:
	G = g - 1
	H = 3
	I = G & H
	if uint32(g-2) < uint32(H) {
		goto z
	}
	p = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = p + 4
	if G&-4 != q {
		p = q
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(q+F-3)))
	K = 16711935
	L = base.I32_rotr(J&K, int32(8)) | base.I32_rotr(J, int32(24))&K
	if I == 0 {
		i = L
		goto c
	}
	N = L
	O = p + 5
B:
	r = E + (O + l2)
	P = N
	Q = I
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	R = au | P<<8
	S = 1
	T = Q - S
	if T != 0 {
		r = r + S
		P = R
		Q = T
		goto C
	}
	i = R
	goto c
x:
	as = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != 0 {
		goto D
	}
	g = 9
E:
	if uint32(g+l2) <= uint32(as) {
		goto y
	}
	s = c
	t = d
	goto a
D:
	g = base.I32_ctz(c) + 1
	goto E
z:
	N = int32(uint32(c) >> (uint(g) % 32))
	O = 1
	goto B
l:
	if j != 0 {
		V = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	k = aw
	goto m
n:
	m.StepsLeft = b - 1
	Fn3992(m, k, 16968144, f)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		X = k
		Y = h
		Z = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aB = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[73])))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.G0 = f + 16
	m.StepsLeft = b
	return aC
s:
	aE = *(*int32)(unsafe.Add(a, _consts[74]))
	u = aE
	goto t
u:
	m.StepsLeft = b - 1
	Fn3992(m, u, 16889129, 0)
	a = m.M
	b = m.StepsLeft
	W = 1
	aG = m.G1
	if aG == W {
		X = u
		Y = t
		Z = W
		goto b
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ae, af, ag, ah, ai, e, aj, ak, al, am, an, ao, ap, f, c int32
	var d, K, L, N, O, aq, ar, as, at, au, av, aw, g, ax, ay, E int32
	var P, Q, az, u, i, v, F, aA, R, aB, aC, G, aD, w, aE, aF int32
	var x, aG, aH, S, aI, j, aJ, T, aK, y, z, aL, aM, aN, k, aO int32
	var aP, U, aQ, t, A, aR, B, aS, aT, aU, aV, aW, aX, V, aY, aZ int32
	var H, I, a0, a1, a2, a3, a4, a5, a6, a7, W, a8, a9, ba, bb, bc int32
	var bd, be, bf, X, bg, bh, bi, bj, bk, bl, J, bm, C, bn, bo, bp int32
	var bq, D, Y, Z, aa, ab, br, bs, bt, ac, ad, bu, l, n, o, p int32
	var q, r, bv, bw, bx, by, bz, bA, h, bB, bC, bD int32
	_, _ = a8, bo
	s = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	f = l0
	c = l1
	d = l2
	K = s
	L = s
	N = s
	O = s
d:
	aq = m.G1
	if aq == 2 {
		goto e
	}
	g = s
f:
	ax = m.G1
	if ax == 0 {
		goto g
	}
	u = K
	i = L
	v = N
	F = O
h:
	aA = m.G1
	R = 0
	if base.B2i32(aA == R)|base.B2i32(g == R) != 0 {
		goto i
	}
	G = u
j:
	aD = m.G1
	if aD != 0 {
		goto k
	}
	w = base.B2i32(G == 0)
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	x = w
n:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	j = i
p:
	aJ = m.G1
	if aJ == 0 {
		goto q
	}
	y = f
	z = x
r:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	k = y
t:
	aO = m.G1
	if aO == 0 {
		goto u
	}
	t = d
	A = z
v:
	aR = m.G1
	if aR == 0 {
		goto w
	}
	B = A
x:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
z:
	bk = m.G1
	if bk == 0 {
		goto A
	}
B:
	J = B
C:
	bm = m.G1
	if bm != 0 {
		goto D
	}
	C = c + 100
E:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	bq = m.G1
	if bq == 0 {
		ad = k
		goto H
	}
	D = k
	Y = C
	Z = t
	aa = J
	ab = j
I:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
	ac = D
K:
	ad = ac
H:
	bu = m.G1
	if bu == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 28
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aj
	c = ap
	d = ak
	K = al
	L = am
	N = an
	O = ao
	goto d
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = r
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = F
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 28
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
	g = aw
	goto f
g:
	ay = m.G0
	E = ay - 16
	m.G0 = E
	P = *(*int32)(unsafe.Add(a, uint32(f+68)))
	if P != -1 {
		goto M
	}
	Q = 0
N:
	az = *(*int32)(unsafe.Add(a, _consts[75]))
	u = Q
	i = az
	v = E
	F = E + 12
	goto h
M:
	Q = P
	goto N
i:
	m.StepsLeft = b - 1
	aB = Fn7463(m, i, u, F)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		l = f
		n = c
		o = d
		p = u
		q = i
		r = 0
		goto a
	}
	G = aB
	goto j
k:
	w = G
	goto l
m:
	if w != 0 {
		D = f
		Y = c
		Z = d
		aa = w
		ab = i
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = aF
	goto n
o:
	m.StepsLeft = b - 1
	aH = Fn6067(m, f)
	a = m.M
	b = m.StepsLeft
	S = 1
	aI = m.G1
	if aI == S {
		l = f
		n = c
		o = d
		p = x
		q = i
		r = S
		goto a
	}
	j = aH
	goto p
q:
	T = x + 4
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	y = aK
	z = T
	goto r
s:
	m.StepsLeft = b - 1
	aM = Fn6067(m, y)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		l = y
		n = c
		o = d
		p = z
		q = j
		r = 2
		goto a
	}
	k = aM
	goto t
u:
	if d != 0 {
		goto O
	}
P:
	U = c + 127
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	t = U
	A = aQ
	goto v
O:
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	goto P
w:
	if A != 0 {
		J = A
		goto C
	}
	B = c + 100
	goto x
y:
	aT = m.G1
	if aT == 2 {
		goto Q
	}
	H = B
	I = 1
R:
	a0 = m.G1
	a1 = m.G1
	if a1 == 2 {
		goto S
	}
	W = 0
T:
	if base.B2i32(a0 == 0)|base.B2i32(W == 0) != 0 {
		goto U
	}
b:
	bj = m.G1
	if bj == 1 {
		l = k
		n = c
		o = t
		p = B
		q = j
		r = 3
		goto a
	}
	goto z
Q:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 8
	aX = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	aZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	H = aY
	I = aZ
	goto R
V:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(X))) = H
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = I
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 8
	goto b
S:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	W = a7
	goto T
U:
	m.StepsLeft = b - 1
	a8 = Fn7449(m, H, 17967536, I)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto V
	}
	goto b
A:
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bl)
	goto B
D:
	C = c
	goto E
F:
	m.StepsLeft = b - 1
	bo = Fn7466(m, C, k, j)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		l = k
		n = C
		o = t
		p = J
		q = j
		r = 4
		goto a
	}
	goto G
J:
	m.StepsLeft = b - 1
	bs = Fn6067(m, D)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		l = D
		n = Y
		o = Z
		p = aa
		q = ab
		r = 5
		goto a
	}
	ac = bs
	goto K
L:
	m.G0 = v + 16
	m.StepsLeft = b
	return ad
}
func Fn5848(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, bf, bg, bh, bi, N, bj, bk, O, P, bl, bm, bn, bo, bp, bq int32
	var br, i, bs, aq, bt, bu, s, bv, l, bw, ar, bx, t, by, bz, bA int32
	var bB, bC, u, bD, bE, bF, as, at, au, bG, bH, bI, bJ, bK, bL, bM int32
	var Q, bN, bO, R, av, bP, v, w, S, bQ, aw, bR, bS, e, bT, T int32
	var bU, bV, bW, ax, bX, bY, ay, az, aA, bZ, b0, b1, b2, b3, b4, x int32
	var b5, b6, b7, aB, aC, b8, U, b9, aD, ca, cb, n, aE, cc, y, cd int32
	var ce, cf, cg, ch, z, ci, cj, ck, aF, aG, aH, cl, cm, cn, co, cp int32
	var cq, cr, V, cs, ct, W, aI, cu, A, B, X, cv, aJ, cw, cx, f int32
	var cy, Y, cz, cA, cB, aK, cC, cD, aL, aM, aN, cE, cF, cG, cH, cI int32
	var cJ, C, cK, cL, cM, aO, cN, Z, cO, aa, cP, aP, D, cQ, E, cR int32
	var cS, cT, cU, cV, F, cW, cX, cY, aQ, aR, aS, cZ, c0, c1, c2, c3 int32
	var c4, c5, ab, c6, c7, ac, aT, c8, G, H, ad, c9, aU, da, db, g int32
	var dc, ae, dd, de, df, aV, dg, dh, aW, aX, aY, di, dj, dk, dl, dm int32
	var dn, I, do, dp, dq, aZ, dr, af, ds, a0, dt, du, ag, dv, dw, dx int32
	var o, p, dy, dz, dA, dB, dC, dD, ah, dE, dF, dG int32
	var dH, ai, dI, d, dJ, aj, dK, ak, h, a1, a2, c, al, J, a3, a4 float64
	var a5, j, a6, a7, am, a8, an, k, a9, K, ao, ba, L, dL, ap, bb float64
	var q float64
	var bc, r, bd int64
	be = m.G1
	if be == 2 {
		goto o
	}
	O = l0
	P = l1
	ai = float64(0)
p:
	bl = m.G1
	if bl == 2 {
		goto q
	}
	i = 0
r:
	bs = m.G1
	aq = 0
	if base.B2i32(bs == aq)|base.B2i32(i == aq) != 0 {
		goto s
	}
	d = ai
t:
	bu = m.G1
	if bu != 0 {
		goto u
	}
	s = base.F64_gt(base.F64_abs(d), float64(1))
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	l = s
x:
	bw = m.G1
	if l != 0 {
		goto y
	}
	ar = 1
z:
	if ar != 0 {
		goto A
	}
	aD = l
B:
	ca = m.G1
	cb = m.G1
	if cb != 0 {
		goto C
	}
	n = base.F64_ne(d, float64(1))
D:
	if n != 0 {
		goto E
	}
	aE = 1
F:
	if aE != 0 {
		goto G
	}
	aa = n
H:
	cP = m.G1
	if cP == 0 {
		goto I
	}
	L = d
J:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
	af = aa
L:
	ds = m.G1
	if ds == 0 {
		goto M
	}
	a0 = af
	bb = L
N:
	dt = m.G1
	if dt == 0 {
		goto O
	}
	ag = a0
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
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	dH = *(*float64)(unsafe.Add(a, uint32(N)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = bj
	P = bk
	ai = dH
	goto p
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = p
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = o
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = P
	*(*float64)(unsafe.Add(a, uint32(ah)+8)) = q
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	m.StepsLeft = b
	return 0
q:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	i = br
	goto r
s:
	m.StepsLeft = b - 1
	dI = Fn6116(m, P)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		o = O
		q = ai
		p = 0
		goto a
	}
	d = dI
	goto t
u:
	s = O
	goto v
w:
	if s != 0 {
		a0 = s
		bb = d
		goto N
	}
	l = base.F64_ne(d, float64(-1))
	goto x
y:
	ar = bw
	goto z
A:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 1) != 0 {
		goto T
	}
	U = l
U:
	b9 = m.G1
	if b9 == 0 {
		goto V
	}
	aD = U
	goto B
T:
	t = 0
	by = m.G1
	if by == 2 {
		goto W
	}
	aj = math.Float64frombits(uint64(0xfff0000000000000))
	as = t
	at = t
	au = t
X:
	bG = m.G1
	if bG == 2 {
		goto Y
	}
	Q = t
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	v = as
	w = at
	S = au
ab:
	bQ = m.G1
	aw = 0
	if base.B2i32(bQ == aw)|base.B2i32(Q == aw) != 0 {
		goto ac
	}
	e = v
ad:
	bT = m.G1
	if bT == 0 {
		goto ae
	}
	T = w
af:
	bU = m.G1
	if bU == 0 {
		goto ag
	}
ah:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(Q == 1) != 0 {
		goto ai
	}
b:
	bY = m.G1
	if bY == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = 1
	b8 = m.G1
	if b8 == aC {
		o = l
		q = d
		p = aC
		goto a
	}
	U = aB
	goto U
W:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bC)))
	dJ = *(*float64)(unsafe.Add(a, uint32(u)))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aj = dJ
	as = bF
	at = bD
	au = bE
	goto X
g:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aA
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*float64)(unsafe.Add(a, uint32(x))) = aj
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = S
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	aB = 0
	goto f
Y:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	Q = bM
	goto Z
aa:
	bO = m.G0
	R = bO - 16
	m.G0 = R
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = av
	bP = *(*int32)(unsafe.Add(a, _consts[77]))
	v = av
	w = bP
	S = R
	goto ab
ac:
	m.StepsLeft = b - 1
	bR = Fn4461(m, v, w, 4, 20)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		ay = v
		az = w
		aA = 0
		goto g
	}
	e = bR
	goto ad
ae:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = aj
	T = base.B2i32(e == 0)
	goto af
ag:
	if T != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bV&8 != 0 {
		goto b
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn8430(m, e)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bX = m.G1
	if bX == ax {
		ay = e
		az = T
		aA = ax
		goto g
	}
	goto b
aj:
	m.G0 = S + 16
	aB = e
	goto f
V:
	m.StepsLeft = b
	return U
C:
	n = aD
	goto D
E:
	aE = ca
	goto F
G:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 2) != 0 {
		goto ak
	}
	Z = n
al:
	cO = m.G1
	if cO == 0 {
		goto am
	}
	aa = Z
	goto H
ak:
	y = 0
	cd = m.G1
	if cd == 2 {
		goto an
	}
	ak = math.Float64frombits(uint64(0x7ff0000000000000))
	aF = y
	aG = y
	aH = y
ao:
	cl = m.G1
	if cl == 2 {
		goto ap
	}
	V = y
aq:
	cs = m.G1
	if cs == 0 {
		goto ar
	}
	A = aF
	B = aG
	X = aH
as:
	cv = m.G1
	aJ = 0
	if base.B2i32(cv == aJ)|base.B2i32(V == aJ) != 0 {
		goto at
	}
	f = A
au:
	cy = m.G1
	if cy == 0 {
		goto av
	}
	Y = B
aw:
	cz = m.G1
	if cz == 0 {
		goto ax
	}
ay:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(V == 1) != 0 {
		goto az
	}
c:
	cD = m.G1
	if cD == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cN = m.G1
	if cN == 1 {
		o = n
		q = d
		p = 2
		goto a
	}
	Z = aO
	goto al
an:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ch)))
	dK = *(*float64)(unsafe.Add(a, uint32(z)))
	ci = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ak = dK
	aF = ck
	aG = ci
	aH = cj
	goto ao
i:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aN
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*float64)(unsafe.Add(a, uint32(C))) = ak
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = X
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 20
	aO = 0
	goto h
ap:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	V = cr
	goto aq
ar:
	ct = m.G0
	W = ct - 16
	m.G0 = W
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aI
	cu = *(*int32)(unsafe.Add(a, _consts[77]))
	A = aI
	B = cu
	X = W
	goto as
at:
	m.StepsLeft = b - 1
	cw = Fn4461(m, A, B, 4, 20)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		aL = A
		aM = B
		aN = 0
		goto i
	}
	f = cw
	goto au
av:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = ak
	Y = base.B2i32(f == 0)
	goto aw
ax:
	if Y != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cA&8 != 0 {
		goto c
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn8430(m, f)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cC = m.G1
	if cC == aK {
		aL = f
		aM = Y
		aN = aK
		goto i
	}
	goto c
aA:
	m.G0 = X + 16
	aO = f
	goto h
am:
	m.StepsLeft = b
	return Z
I:
	h = base.F64_abs(d)
	bc = base.I64_reinterpret_f64(d)
	aP = base.I32_wrap_i64(int64(uint64(bc)>>52)) & 2047
	if uint32(aP) <= 1021 {
		goto aB
	}
	a2 = base.F64_div(h, base.F64_sub(float64(1), h))
	c = base.F64_add(a2, a2)
aC:
	al = float64(0)
	r = base.I64_reinterpret_f64(c)
	if r <= 4601133429810003967 {
		goto aD
	}
	if uint64(r) <= 9218868437227405311 {
		goto j
	}
	K = c
e:
	ao = base.F64_mul(K, float64(0.5))
aE:
	if bc < 0 {
		goto aF
	}
	ba = ao
aG:
	L = ba
	goto J
aB:
	if uint32(aP) < 991 {
		ao = h
		goto aE
	}
	a1 = base.F64_add(h, h)
	c = base.F64_add(a1, base.F64_div(base.F64_mul(h, a1), base.F64_sub(float64(1), h)))
	goto aC
k:
	K = a9
	goto e
l:
	am = base.F64_div(j, base.F64_add(j, float64(2)))
	a8 = base.F64_mul(j, base.F64_mul(j, float64(0.5)))
	an = base.F64_mul(am, am)
	k = base.F64_mul(an, an)
	a9 = base.F64_add(base.F64_mul(a6, float64(0.6931471803691238)), base.F64_add(j, base.F64_sub(base.F64_add(base.F64_mul(am, base.F64_add(a8, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(an, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), a7), a8)))
	goto k
j:
	J = base.F64_add(c, float64(1))
	bd = base.I64_reinterpret_f64(J)
	D = base.I32_wrap_i64(int64(uint64(bd)>>32)) + 614242
	if uint32(D) <= 1129316351 {
		goto aH
	}
	a4 = al
aI:
	a5 = base.F64_convert_i32_s(int32(uint32(D)>>20) - 1023)
	j = base.F64_add(base.F64_reinterpret_i64(bd&4294967295|base.I64_extend_i32_u(D&1048575+1072079006)<<32), float64(-1))
	a6 = a5
	a7 = base.F64_add(base.F64_mul(a5, float64(1.9082149292705877e-10)), a4)
	goto l
aD:
	if 13830554455654793216 <= uint64(r) {
		goto aJ
	}
	if uint32(base.I32_wrap_i64(int64(uint64(r)>>31))) < 2034237440 {
		goto aK
	}
	if 13822319959671308288 <= uint64(r) {
		goto j
	}
	j = c
	a6 = al
	a7 = al
	goto l
aJ:
	if base.F64_eq(c, float64(-1)) != 0 {
		a9 = math.Float64frombits(uint64(0xfff0000000000000))
		goto k
	}
	K = base.F64_div(base.F64_sub(c, c), float64(0))
	goto e
aK:
	K = c
	goto e
aH:
	if 1074790399 < uint32(D) {
		goto aL
	}
	a3 = base.F64_sub(c, base.F64_add(J, float64(-1)))
aM:
	a4 = base.F64_div(a3, J)
	goto aI
aL:
	a3 = base.F64_add(base.F64_sub(c, J), float64(1))
	goto aM
aF:
	ba = base.F64_neg(ao)
	goto aG
K:
	E = 0
	cR = m.G1
	if cR == 2 {
		goto aN
	}
	ap = L
	aQ = E
	aR = E
	aS = E
aO:
	cZ = m.G1
	if cZ == 2 {
		goto aP
	}
	ab = E
aQ:
	c6 = m.G1
	if c6 == 0 {
		goto aR
	}
	G = aQ
	H = aR
	ad = aS
aS:
	c9 = m.G1
	aU = 0
	if base.B2i32(c9 == aU)|base.B2i32(ab == aU) != 0 {
		goto aT
	}
	g = G
aU:
	dc = m.G1
	if dc == 0 {
		goto aV
	}
	ae = H
aW:
	dd = m.G1
	if dd == 0 {
		goto aX
	}
aY:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(ab == 1) != 0 {
		goto aZ
	}
d:
	dh = m.G1
	if dh == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dr = m.G1
	if dr == 1 {
		o = aa
		q = L
		p = 3
		goto a
	}
	af = aZ
	goto L
aN:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cV)))
	dL = *(*float64)(unsafe.Add(a, uint32(F)))
	cW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ap = dL
	aQ = cY
	aR = cW
	aS = cX
	goto aO
n:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aY
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*float64)(unsafe.Add(a, uint32(I))) = ap
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ad
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 20
	aZ = 0
	goto m
aP:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	ab = c5
	goto aQ
aR:
	c7 = m.G0
	ac = c7 - 16
	m.G0 = ac
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aT
	c8 = *(*int32)(unsafe.Add(a, _consts[77]))
	G = aT
	H = c8
	ad = ac
	goto aS
aT:
	m.StepsLeft = b - 1
	da = Fn4461(m, G, H, 4, 20)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		aW = G
		aX = H
		aY = 0
		goto n
	}
	g = da
	goto aU
aV:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = ap
	ae = base.B2i32(g == 0)
	goto aW
aX:
	if ae != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if de&8 != 0 {
		goto d
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn8430(m, g)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dg = m.G1
	if dg == aV {
		aW = g
		aX = ae
		aY = aV
		goto n
	}
	goto d
a0:
	m.G0 = ad + 16
	aZ = g
	goto m
M:
	m.StepsLeft = b
	return af
O:
	du = *(*int32)(unsafe.Add(a, _consts[76]))
	ag = du
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3992(m, ag, 16857561, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		o = ag
		q = bb
		p = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5959(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aK, aL, aM, aN, aO, h, aP, aQ, aR, aS, aT, aU, c, d, ae int32
	var af, x, l, aV, aW, aX, aY, aZ, a0, a1, i, a2, a3, ag, y, e int32
	var a4, z, a5, ah, ai, aj, N, a6, ak, a7, a8, O, a9, A, ba, B int32
	var C, bb, al, bc, bd, be, bf, D, n, o, bg, am, bh, bi, bj, bk int32
	var bl, p, bm, bn, bo, bp, bq, E, P, F, Q, R, br, bs, bt, bu int32
	var bv, bw, bx, S, by, an, bz, bA, T, bB, bC, U, bD, bE, ao, bF int32
	var ap, bG, aq, ar, as, bH, bI, bJ, bK, bL, bM, q, bN, bO, bP, at int32
	var bQ, r, bR, bS, V, bT, bU, bV, bW, bX, G, bY, bZ, b0, b1, W int32
	var f, au, av, b2, b3, b4, b5, b6, b7, b8, X, b9, ca, aw, H, s int32
	var cb, cc, ax, cd, Y, I, J, ce, ay, cf, cg, Z, ch, aa, az, ci int32
	var cj, aA, ab, aB, ck, cl, cm, ac, cn, aC, co, cp, aD, aE, aF, cq int32
	var cr, cs, ct, cu, cv, K, cw, cx, cy, cz, cA, aG, aH, aI, cB, L int32
	var cC, ad, cD, cE, cF, aJ, g, cG, t, u, v, w, cH, cI, cJ, cK int32
	var cL, cM, j, cN, cO, cP int32
	k = 0
	aK = m.G1
	if aK == 2 {
		goto h
	}
	c = l0
	d = l1
	ae = k
	af = k
	x = k
	l = k
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	i = k
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	y = ae
	e = af
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	z = y
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	N = z
q:
	a6 = m.G1
	ak = 0
	if base.B2i32(a6 == ak)|base.B2i32(i == ak) != 0 {
		goto r
	}
	O = N
s:
	a9 = m.G1
	if a9 == 0 {
		g = O
		goto a
	}
	A = O
c:
	ba = m.G1
	if ba == 0 {
		goto t
	}
	B = A
	C = x
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
w:
	bd = m.G1
	if bd == 0 {
		goto x
	}
	D = B
	n = C
	o = l
y:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
	r = D
A:
	bR = m.G1
	if base.B2i32(bR == 0)&base.B2i32(r != 10) != 0 {
		g = r
		goto a
	}
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	cA = m.G1
	if cA == 0 {
		goto D
	}
	aG = r
	aH = n
	aI = o
E:
	cB = m.G1
	if cB == 0 {
		goto F
	}
	ad = aG
G:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	aJ = ad
I:
	g = aJ
a:
	cG = m.G1
	if cG == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aP
	d = aU
	ae = aQ
	af = aR
	x = aS
	l = aT
	goto i
b:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = w
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
	m.StepsLeft = b
	return 0
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	i = a1
	goto k
l:
	a3 = m.G0
	ag = a3 - 16
	m.G0 = ag
	y = base.B2i32(c&1 == 0)
	e = ag
	goto m
n:
	if y != 0 {
		aG = y
		aH = x
		aI = l
		goto E
	}
	if d&1 == 0 {
		z = base.B2i32(d == 0)
		goto o
	}
	g = c & d
	goto a
p:
	if z != 0 {
		A = z
		goto c
	}
	ah = d & 2
	if ah != 0 {
		A = ah
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = base.B2i32(ai&31 != 10)
	if ai&31 != 10 {
		A = aj
		goto c
	}
	N = aj
	goto q
r:
	m.StepsLeft = b - 1
	a7 = Fn3329(m, d, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		t = N
		u = x
		v = l
		w = 0
		goto b
	}
	O = a7
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 38
	B = e + 8
	C = e + 12
	goto u
v:
	m.StepsLeft = b - 1
	Fn5882(m, B, C)
	a = m.M
	b = m.StepsLeft
	al = 1
	bc = m.G1
	if bc == al {
		t = B
		u = C
		v = l
		w = al
		goto b
	}
	goto w
x:
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = bf
	n = be
	o = e + 4
	goto y
z:
	am = 0
	bh = m.G1
	if bh == 2 {
		goto K
	}
	E = 3284
	P = D
	F = n
	Q = o
	R = am
L:
	br = m.G1
	if br == 2 {
		goto M
	}
	S = am
N:
	by = m.G1
	an = 0
	if base.B2i32(by == an)|base.B2i32(S == an) != 0 {
		goto O
	}
	T = F
P:
	bB = m.G1
	if bB == 0 {
		goto Q
	}
	U = R
R:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(S == 1) != 0 {
		goto S
	}
	ap = E
T:
	bG = m.G1
	if bG == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bQ = m.G1
	if bQ == 1 {
		t = D
		u = n
		v = o
		w = 2
		goto b
	}
	r = at
	goto A
K:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = bm
	P = bq
	F = bn
	Q = bo
	R = bp
	goto L
f:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = as
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ar
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	at = 0
	goto e
M:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	S = bx
	goto N
O:
	m.StepsLeft = b - 1
	bz = Fn4499(m, F)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		aq = F
		ar = R
		as = 0
		goto f
	}
	T = bz
	goto P
Q:
	m.StepsLeft = b - 1
	bC = Fn4152(m)
	a = m.M
	b = m.StepsLeft
	U = bC
	goto R
S:
	m.StepsLeft = b - 1
	bE = Fn8126(m, E, P, T, Q, 0, U)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bF = m.G1
	if bF == ao {
		aq = T
		ar = U
		as = ao
		goto f
	}
	ap = bE
	goto T
U:
	at = ap
	goto e
B:
	V = 0
	bT = m.G1
	if bT == 2 {
		goto V
	}
	W = c
	f = d
	au = V
	av = V
W:
	b2 = m.G1
	if b2 == 2 {
		goto X
	}
	X = V
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
	H = au
	s = av
aa:
	cb = m.G1
	if cb == 0 {
		goto ab
	}
	J = H
ac:
	ce = m.G1
	ay = 0
	if base.B2i32(ce == ay)|base.B2i32(X == ay) != 0 {
		goto ad
	}
	Z = f
ae:
	ch = m.G1
	if ch == 0 {
		ab = Z
		aB = J
		goto af
	}
	aa = Z
	az = J
ag:
	ci = m.G1
	if ci == 0 {
		goto ah
	}
	aA = aa
ai:
	ab = aA
	aB = az
af:
	ck = m.G1
	if ck == 0 {
		goto aj
	}
	ac = aB
ak:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(X == 1) != 0 {
		goto al
	}
am:
	cp = m.G1
	if cp == 0 {
		goto an
	}
ao:
	cz = m.G1
	if cz == 1 {
		t = r
		u = n
		v = o
		w = 3
		goto b
	}
	goto C
V:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	W = bY
	f = b1
	au = bZ
	av = b0
	goto W
g:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aF
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(K))) = W
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = s
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	goto ao
X:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	X = b8
	goto Y
Z:
	ca = m.G0
	aw = ca - 16
	m.G0 = aw
	H = base.B2i32(f&255 == 14)
	s = aw
	goto aa
ab:
	if H != 0 {
		I = H
		goto d
	}
	cc = base.B2i32(f == 0)
	if f == 0 {
		I = cc
		goto d
	}
	ax = f & 3
	if ax != 0 {
		I = ax
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = cd&31 - 4
	switch Y {
	case 0, 16:
		I = Y
	default:
		aa = f
		az = Y
		goto ag
	}
d:
	J = I
	goto ac
ad:
	m.StepsLeft = b - 1
	cf = Fn6072(m, f)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aD = f
		aE = J
		aF = 0
		goto g
	}
	Z = cf
	goto ae
ah:
	m.StepsLeft = b - 1
	cj = Fn6056(m, aa)
	a = m.M
	b = m.StepsLeft
	aA = cj
	goto ai
aj:
	cl = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	cm = Fn6056(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	ac = cl
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3992(m, ac, 16994634, s)
	a = m.M
	b = m.StepsLeft
	aC = 1
	co = m.G1
	if co == aC {
		aD = ab
		aE = ac
		aF = aC
		goto g
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	L = 2
	if c == 0 {
		g = L
		goto a
	}
	if c&2 != 0 {
		g = L
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if cC&31 != 10 {
		g = L
		goto a
	}
	ad = L
	goto G
H:
	m.StepsLeft = b - 1
	cE = Fn3329(m, c, d)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		t = ad
		u = aH
		v = aI
		w = 4
		goto b
	}
	aJ = cE
	goto I
J:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
}
func Fn6001(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aK, aL, aM, aN, aO, h, aP, aQ, aR, aS, aT, aU, c, d, ae int32
	var af, x, l, aV, aW, aX, aY, aZ, a0, a1, i, a2, a3, ag, y, e int32
	var a4, z, a5, ah, ai, aj, N, a6, ak, a7, a8, O, a9, A, ba, B int32
	var C, bb, al, bc, bd, be, bf, D, n, o, bg, am, bh, bi, bj, bk int32
	var bl, p, bm, bn, bo, bp, bq, E, P, F, Q, R, br, bs, bt, bu int32
	var bv, bw, bx, S, by, an, bz, bA, T, bB, bC, U, bD, bE, ao, bF int32
	var ap, bG, aq, ar, as, bH, bI, bJ, bK, bL, bM, q, bN, bO, bP, at int32
	var bQ, r, bR, bS, V, bT, bU, bV, bW, bX, G, bY, bZ, b0, b1, W int32
	var f, au, av, b2, b3, b4, b5, b6, b7, b8, X, b9, ca, aw, H, s int32
	var cb, cc, ax, cd, Y, I, J, ce, ay, cf, cg, Z, ch, aa, az, ci int32
	var cj, aA, ab, aB, ck, cl, cm, ac, cn, aC, co, cp, aD, aE, aF, cq int32
	var cr, cs, ct, cu, cv, K, cw, cx, cy, cz, cA, aG, aH, aI, cB, L int32
	var cC, ad, cD, cE, cF, aJ, g, cG, t, u, v, w, cH, cI, cJ, cK int32
	var cL, cM, j, cN, cO, cP int32
	k = 0
	aK = m.G1
	if aK == 2 {
		goto h
	}
	c = l0
	d = l1
	ae = k
	af = k
	x = k
	l = k
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	i = k
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	y = ae
	e = af
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	z = y
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	N = z
q:
	a6 = m.G1
	ak = 0
	if base.B2i32(a6 == ak)|base.B2i32(i == ak) != 0 {
		goto r
	}
	O = N
s:
	a9 = m.G1
	if a9 == 0 {
		g = O
		goto a
	}
	A = O
c:
	ba = m.G1
	if ba == 0 {
		goto t
	}
	B = A
	C = x
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
w:
	bd = m.G1
	if bd == 0 {
		goto x
	}
	D = B
	n = C
	o = l
y:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
	r = D
A:
	bR = m.G1
	if base.B2i32(bR == 0)&base.B2i32(r != 10) != 0 {
		g = r
		goto a
	}
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	cA = m.G1
	if cA == 0 {
		goto D
	}
	aG = r
	aH = n
	aI = o
E:
	cB = m.G1
	if cB == 0 {
		goto F
	}
	ad = aG
G:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	aJ = ad
I:
	g = aJ
a:
	cG = m.G1
	if cG == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aP
	d = aU
	ae = aQ
	af = aR
	x = aS
	l = aT
	goto i
b:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = w
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
	m.StepsLeft = b
	return 0
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	i = a1
	goto k
l:
	a3 = m.G0
	ag = a3 - 16
	m.G0 = ag
	y = base.B2i32(c&1 == 0)
	e = ag
	goto m
n:
	if y != 0 {
		aG = y
		aH = x
		aI = l
		goto E
	}
	if d&1 == 0 {
		z = base.B2i32(d == 0)
		goto o
	}
	g = c | d
	goto a
p:
	if z != 0 {
		A = z
		goto c
	}
	ah = d & 2
	if ah != 0 {
		A = ah
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = base.B2i32(ai&31 != 10)
	if ai&31 != 10 {
		A = aj
		goto c
	}
	N = aj
	goto q
r:
	m.StepsLeft = b - 1
	a7 = Fn3331(m, d, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		t = N
		u = x
		v = l
		w = 0
		goto b
	}
	O = a7
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 124
	B = e + 8
	C = e + 12
	goto u
v:
	m.StepsLeft = b - 1
	Fn5882(m, B, C)
	a = m.M
	b = m.StepsLeft
	al = 1
	bc = m.G1
	if bc == al {
		t = B
		u = C
		v = l
		w = al
		goto b
	}
	goto w
x:
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = bf
	n = be
	o = e + 4
	goto y
z:
	am = 0
	bh = m.G1
	if bh == 2 {
		goto K
	}
	E = 3284
	P = D
	F = n
	Q = o
	R = am
L:
	br = m.G1
	if br == 2 {
		goto M
	}
	S = am
N:
	by = m.G1
	an = 0
	if base.B2i32(by == an)|base.B2i32(S == an) != 0 {
		goto O
	}
	T = F
P:
	bB = m.G1
	if bB == 0 {
		goto Q
	}
	U = R
R:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(S == 1) != 0 {
		goto S
	}
	ap = E
T:
	bG = m.G1
	if bG == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bQ = m.G1
	if bQ == 1 {
		t = D
		u = n
		v = o
		w = 2
		goto b
	}
	r = at
	goto A
K:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = bm
	P = bq
	F = bn
	Q = bo
	R = bp
	goto L
f:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = as
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ar
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	at = 0
	goto e
M:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	S = bx
	goto N
O:
	m.StepsLeft = b - 1
	bz = Fn4499(m, F)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		aq = F
		ar = R
		as = 0
		goto f
	}
	T = bz
	goto P
Q:
	m.StepsLeft = b - 1
	bC = Fn4152(m)
	a = m.M
	b = m.StepsLeft
	U = bC
	goto R
S:
	m.StepsLeft = b - 1
	bE = Fn8126(m, E, P, T, Q, 0, U)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bF = m.G1
	if bF == ao {
		aq = T
		ar = U
		as = ao
		goto f
	}
	ap = bE
	goto T
U:
	at = ap
	goto e
B:
	V = 0
	bT = m.G1
	if bT == 2 {
		goto V
	}
	W = c
	f = d
	au = V
	av = V
W:
	b2 = m.G1
	if b2 == 2 {
		goto X
	}
	X = V
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
	H = au
	s = av
aa:
	cb = m.G1
	if cb == 0 {
		goto ab
	}
	J = H
ac:
	ce = m.G1
	ay = 0
	if base.B2i32(ce == ay)|base.B2i32(X == ay) != 0 {
		goto ad
	}
	Z = f
ae:
	ch = m.G1
	if ch == 0 {
		ab = Z
		aB = J
		goto af
	}
	aa = Z
	az = J
ag:
	ci = m.G1
	if ci == 0 {
		goto ah
	}
	aA = aa
ai:
	ab = aA
	aB = az
af:
	ck = m.G1
	if ck == 0 {
		goto aj
	}
	ac = aB
ak:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(X == 1) != 0 {
		goto al
	}
am:
	cp = m.G1
	if cp == 0 {
		goto an
	}
ao:
	cz = m.G1
	if cz == 1 {
		t = r
		u = n
		v = o
		w = 3
		goto b
	}
	goto C
V:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	W = bY
	f = b1
	au = bZ
	av = b0
	goto W
g:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aF
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(K))) = W
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = s
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	goto ao
X:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	X = b8
	goto Y
Z:
	ca = m.G0
	aw = ca - 16
	m.G0 = aw
	H = base.B2i32(f&255 == 14)
	s = aw
	goto aa
ab:
	if H != 0 {
		I = H
		goto d
	}
	cc = base.B2i32(f == 0)
	if f == 0 {
		I = cc
		goto d
	}
	ax = f & 3
	if ax != 0 {
		I = ax
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = cd&31 - 4
	switch Y {
	case 0, 16:
		I = Y
	default:
		aa = f
		az = Y
		goto ag
	}
d:
	J = I
	goto ac
ad:
	m.StepsLeft = b - 1
	cf = Fn6072(m, f)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aD = f
		aE = J
		aF = 0
		goto g
	}
	Z = cf
	goto ae
ah:
	m.StepsLeft = b - 1
	cj = Fn6056(m, aa)
	a = m.M
	b = m.StepsLeft
	aA = cj
	goto ai
aj:
	cl = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	cm = Fn6056(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	ac = cl
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3992(m, ac, 16994634, s)
	a = m.M
	b = m.StepsLeft
	aC = 1
	co = m.G1
	if co == aC {
		aD = ab
		aE = ac
		aF = aC
		goto g
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	L = 2
	if c == 0 {
		g = L
		goto a
	}
	if c&2 != 0 {
		g = L
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if cC&31 != 10 {
		g = L
		goto a
	}
	ad = L
	goto G
H:
	m.StepsLeft = b - 1
	cE = Fn3331(m, c, d)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		t = ad
		u = aH
		v = aI
		w = 4
		goto b
	}
	aJ = cE
	goto I
J:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
}
func Fn6063(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ad, ae, af, ag, ah, s, ai, aj, ak, al, c, A, N, B, am int32
	var an, ao, ap, aq, ar, as, f, at, O, j, au, g, av, P, Q, C int32
	var R, d, h, S, e, t, aw, T, u, k, ax, U, ay, az, v, aA int32
	var aB, V, aC, D, aD, W, E, F, aE, aF, w, aG, aH, aI, G, x int32
	var H, aJ, X, aK, aL, aM, aN, aO, Y, aP, aQ, I, Z, aR, aS, aT int32
	var aU, aV, aW, aX, aa, aY, aZ, J, a0, K, L, a1, ab, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ac, ba, bb, bc, bd, be, l, i, n, bf, bg int32
	var bh, o, p, q, r, bi, bj, bk, bl, bm, bn, y, bo, bp, bq int32
	z = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	c = l0
	A = l1
	N = z
	B = z
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	f = z
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	g = N
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	e = g
	t = B
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	k = t
n:
	ax = m.G1
	U = 0
	if base.B2i32(ax == U)|base.B2i32(f == U) != 0 {
		goto o
	}
	v = e
p:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	D = c
r:
	aD = m.G1
	if aD == 0 {
		goto s
	}
	W = D
	E = v
	F = k
t:
	aE = m.G1
	if aE == 0 {
		goto u
	}
	w = W
v:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
x:
	aI = m.G1
	if aI == 0 {
		goto y
	}
	G = w
	x = E
	H = F
z:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	be = m.G1
	if be == 0 {
		goto C
	}
	l = G
	i = x
	n = H
b:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
E:
	bh = m.G1
	if bh == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+12))
	al = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = ai
	A = al
	N = aj
	B = ak
	goto f
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = r
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(y))) = o
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = q
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 16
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
	f = as
	goto h
i:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	j = c + 4
c:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	g = au
	goto j
d:
	switch c {
	case 0:
		j = 18723972
		goto c
	default:
	case 2:
		goto G
	case 6:
		goto H
	}
	if c&1 != 0 {
		goto I
	}
	O = 18725468
J:
	j = O
	goto c
H:
	j = 18723968
	goto c
G:
	j = 18723964
	goto c
I:
	O = 18723900
	goto J
k:
	if g == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P&8220 != 0 {
		goto L
	}
	d = g
	h = P
M:
	if d == 0 {
		l = c
		i = d
		n = h
		goto b
	}
	if d&3 != 0 {
		l = c
		i = d
		n = h
		goto b
	}
	if h&31 != 2 {
		l = c
		i = d
		n = h
		goto b
	}
	S = 8194
	e = d
	t = base.B2i32(h&S == S)
	goto l
K:
	l = c
	i = 0
	n = B
	goto b
L:
	Q = g
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if R&8220 != 0 {
		Q = C
		goto N
	}
	d = C
	h = R
	goto M
m:
	if t != 0 {
		W = c
		E = e
		F = t
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+68)))
	if T != -1 {
		goto O
	}
	u = 0
P:
	if u == 0 {
		G = c
		x = e
		H = u
		goto z
	}
	k = u
	goto n
O:
	u = T
	goto P
o:
	m.StepsLeft = b - 1
	ay = m.T0[k].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		o = c
		p = e
		q = k
		r = 0
		goto a
	}
	v = ay
	goto p
q:
	m.StepsLeft = b - 1
	aB = Fn6060(m, c, v, A)
	a = m.M
	b = m.StepsLeft
	V = 1
	aC = m.G1
	if aC == V {
		o = c
		p = v
		q = k
		r = V
		goto a
	}
	D = aB
	goto r
s:
	m.StepsLeft = b
	return D
u:
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	w = aF
	goto v
w:
	m.StepsLeft = b - 1
	Fn3992(m, w, 16803589, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		o = w
		p = E
		q = F
		r = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	X = 0
	aK = m.G1
	if aK == 2 {
		goto Q
	}
	I = x
	Z = X
R:
	aR = m.G1
	if aR == 2 {
		goto S
	}
	aa = X
T:
	aY = m.G1
	if aY == 0 {
		goto U
	}
	K = I
	L = Z
V:
	a1 = m.G1
	ab = 0
	if base.B2i32(a1 == ab)|base.B2i32(aa == ab) != 0 {
		goto W
	}
X:
	a3 = m.G1
	if a3 == 0 {
		goto Y
	}
Z:
	bd = m.G1
	if bd == 1 {
		o = G
		p = x
		q = H
		r = 3
		goto a
	}
	goto B
Q:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	I = aP
	Z = aQ
	goto R
aa:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = K
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = L
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	goto Z
S:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aa = aX
	goto T
U:
	aZ = m.G0
	J = aZ - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	a0 = *(*int32)(unsafe.Add(a, _consts[2]))
	K = a0
	L = J
	goto V
W:
	m.StepsLeft = b - 1
	Fn3992(m, K, 16994543, L)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto aa
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn3995(m, i, 2)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		o = l
		p = i
		q = n
		r = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, bb, bc, bd, be, bf, k, bg, bh, bi, bj, bk, bl, c, l, q int32
	var g, ay, Q, bm, bn, bo, bp, bq, br, bs, r, bt, bu, R, az, S int32
	var aA, bv, T, U, s, w, bw, aB, bx, aC, V, by, bz, bA, bB, bC int32
	var x, bD, bE, bF, bG, y, W, X, Y, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, aD, aE, bP, bQ, aF, bR, bS, bT, bU, bV, bW, bX, z, bY, bZ int32
	var b0, aG, b1, f, b2, n, b3, A, b4, Z, t, b5, aa, aH, b6, b7 int32
	var ab, aI, b8, b9, ac, aJ, ca, cb, aK, B, ad, ae, aL, cc, cd, h int32
	var j, aM, aN, ce, af, d, C, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, i, e, aO, ag, cr, cs, ct, cu, cv, cw, aP, cx, cy int32
	var ah, ai, cz, cA, cB, cC, cD, cE, cF, cG, aQ, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, aR, cP, cQ, cR, aS, cS, cT, D, cU, cV, aT, u, cW int32
	var E, F, aU, aV, aW, aX, aj, aY, aZ, a0, cX, G, ak, al, am, cY int32
	var cZ, c0, c1, c2, c3, a1, c4, c5, an, ao, c6, c7, c8, c9, da, db int32
	var dc, dd, a2, de, df, dg, dh, di, dj, dk, dl, a3, dm, dn, do, dp int32
	var dq, ap, a4, aq, a5, dr, H, ds, ar, v, dt, as, a6, du, dv, at int32
	var a7, dw, dx, au, a8, dy, dz, a9, I, av, aw, ba, dA, dB, o, ax int32
	var dC, dD, dE, J, K, L, N, O, dF, dG, dH, dI, dJ, dK, p, dL int32
	var dM, dN int32
	P = 0
	bb = m.G1
	if bb == 2 {
		goto q
	}
	c = l0
	l = l1
	q = l2
	g = l3
	ay = P
	Q = P
r:
	bm = m.G1
	if bm == 2 {
		goto s
	}
	r = P
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	s = ay
	w = Q
v:
	bw = m.G1
	if s != 0 {
		goto w
	}
	aB = 1
x:
	if aB != 0 {
		goto y
	}
	aj = c
	aY = l
	aZ = s
	a0 = w
z:
	cX = m.G1
	if cX == 0 {
		goto A
	}
	G = aj
	ak = aY
	al = aZ
	am = a0
B:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(r == 2) != 0 {
		goto C
	}
D:
	dq = m.G1
	if dq == 0 {
		goto E
	}
	ap = G
	a4 = ak
	aq = al
	a5 = am
F:
	dr = m.G1
	if dr == 0 {
		goto G
	}
	ax = a4
H:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(r == 3) != 0 {
		goto I
	}
J:
	dE = m.G1
	if dE == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = bg
	l = bl
	q = bh
	g = bi
	ay = bj
	Q = bk
	goto r
e:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = O
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = N
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 24
	m.StepsLeft = b
	return 0
s:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	r = bs
	goto t
u:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	T = Q
	U = bu & 31
h:
	s = base.B2i32(U == l)
	w = T
	goto v
g:
	R = base.I32_rotl(c, int32(31))
	az = base.B2i32(5 < uint32(R))
	if az == 0 {
		goto L
	}
	aA = az
M:
	T = aA
	U = c&1 | 20
	goto h
N:
	bv = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[41])))
	T = S
	U = bv
	goto h
L:
	S = int32(base.Ui32(int32(43))>>(uint(R)%32)) & 1
	if S != 0 {
		goto N
	}
	aA = S
	goto M
w:
	aB = bw
	goto x
y:
	bx = m.G1
	aC = 0
	if base.B2i32(bx == aC)|base.B2i32(r == aC) != 0 {
		goto O
	}
	f = s
P:
	b2 = m.G1
	if b2 != 0 {
		goto Q
	}
	n = base.B2i32(f != 10)
R:
	b3 = m.G1
	if b3 == 0 {
		goto S
	}
	ag = l
T:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(r == 1) != 0 {
		goto U
	}
V:
	cT = m.G1
	if cT == 0 {
		goto W
	}
	D = ag
X:
	cU = m.G1
	if cU != 0 {
		goto Y
	}
	if f == 0 {
		goto i
	}
	if f&3 != 0 {
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	E = n
	F = cV & 31
j:
	aU = base.B2i32(F != D)
	if F != D {
		ap = c
		a4 = aU
		aq = f
		a5 = E
		goto F
	}
	aV = aU
	aW = E
	aX = f
Z:
	aj = aX
	aY = aV
	aZ = f
	a0 = aW
	goto z
O:
	V = 0
	by = m.G1
	if by == 2 {
		goto aa
	}
	y = c
	W = g
	X = V
	Y = V
ab:
	bH = m.G1
	bI = m.G1
	if bI == 2 {
		goto ac
	}
	aD = V
ad:
	if base.B2i32(bH == 0)|base.B2i32(aD == 0) != 0 {
		goto ae
	}
	aF = y
af:
	bR = m.G1
	if bR == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b1 = m.G1
	if b1 == 1 {
		J = c
		K = l
		L = s
		N = w
		O = 0
		goto e
	}
	f = aG
	goto P
aa:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bD
	W = bE
	X = bF
	Y = bG
	goto ab
ah:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aE
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Y
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	aG = 0
	goto k
ac:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aD = bO
	goto ad
ae:
	aE = 0
	m.StepsLeft = b - 1
	bP = Fn8636(m, y, W, X, Y, 10, aE)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto ah
	}
	aF = bP
	goto af
ag:
	aG = aF
	goto k
Q:
	n = w
	goto R
S:
	if n != 0 {
		D = l
		goto X
	}
	A = 0
	b4 = m.G0
	Z = b4 - 16
	if 174 < uint32(g) {
		goto ai
	}
	t = g
aj:
	if t == 0 {
		h = A
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(b5) <= uint32(t) {
		h = A
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	aH = aa + 20
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+16))))
	if b6&1 == 0 {
		goto ak
	}
	ab = aH
al:
	aI = int32(uint32(t) >> 9)
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(b8) <= uint32(aI) {
		B = A
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(b9+aI<<2)))
	if ac == 0 {
		B = A
		goto l
	}
	aJ = ac + 20
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	if ca&1 != 0 {
		goto am
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = cb
an:
	B = aK + t&511<<3 + 8
l:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Z + 12
	ad = 0
	if B == ad {
		h = ad
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if ae == 0 {
		h = ad
		goto c
	}
	aL = ae + 16
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if cc&32 == 0 {
		h = aL
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aL)))
	h = cd
c:
	j = 12
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aM != 116 {
		goto ao
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if aN != 111 {
		goto ap
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	af = 95 - ce
m:
	if af != 0 {
		i = j
		goto b
	}
	d = h + 3
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C == 105 {
		goto aq
	}
	switch C - 97 {
	case 0:
		goto ar
	default:
		i = j
	case 5:
		goto n
	case 7:
		goto as
	case 15:
		goto at
	case 17:
		goto o
	case 18:
		goto au
	}
b:
	e = i
a:
	aO = base.B2i32(uint32(e) <= 6)
	if uint32(e) <= 6 {
		G = c
		ak = aO
		al = f
		am = n
		goto B
	}
	ag = aO
	goto T
ai:
	t = int32(uint32(g) >> 4)
	goto aj
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	ab = b7
	goto al
am:
	aK = aJ
	goto an
ao:
	af = 116 - aM
	goto m
ap:
	af = 111 - aN
	goto m
o:
	m.StepsLeft = b - 1
	cq = Fn9834(m, 17976776, d)
	a = m.M
	b = m.StepsLeft
	if cq != 0 {
		i = j
		goto b
	}
	i = 11
	goto b
n:
	m.StepsLeft = b - 1
	cp = Fn9834(m, 17976768, d)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		i = j
		goto b
	}
	e = 10
	goto a
f:
	if C == 105 {
		goto av
	}
	switch C - 102 {
	case 0:
		goto n
	default:
		i = j
		goto b
	case 12:
		goto o
	}
aw:
	m.StepsLeft = b - 1
	cn = Fn9834(m, 17976752, d)
	a = m.M
	b = m.StepsLeft
	if cn != 0 {
		goto f
	}
	e = 8
	goto a
ax:
	m.StepsLeft = b - 1
	cm = Fn9834(m, 17976744, d)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto f
	}
	e = 7
	goto a
ay:
	m.StepsLeft = b - 1
	cl = Fn9834(m, 17976736, d)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		goto f
	}
	e = 6
	goto a
aq:
	m.StepsLeft = b - 1
	cf = Fn9834(m, 17976688, d)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		goto ay
	}
	e = 0
	goto a
at:
	m.StepsLeft = b - 1
	ck = Fn9834(m, 17976728, d)
	a = m.M
	b = m.StepsLeft
	if ck != 0 {
		i = j
		goto b
	}
	e = 5
	goto a
as:
	m.StepsLeft = b - 1
	cj = Fn9834(m, 17976720, d)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		i = j
		goto b
	}
	e = 4
	goto a
au:
	m.StepsLeft = b - 1
	ch = Fn9834(m, 17976704, d)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		goto az
	}
	m.StepsLeft = b - 1
	ci = Fn9834(m, 17976712, d)
	a = m.M
	b = m.StepsLeft
	if ci != 0 {
		goto aw
	}
	e = 3
	goto a
ar:
	m.StepsLeft = b - 1
	cg = Fn9834(m, 17976696, d)
	a = m.M
	b = m.StepsLeft
	if cg != 0 {
		goto ax
	}
	e = 1
	goto a
az:
	e = 2
	goto a
av:
	m.StepsLeft = b - 1
	co = Fn9834(m, 17976760, d)
	a = m.M
	b = m.StepsLeft
	if co != 0 {
		i = j
		goto b
	}
	e = 9
	goto a
U:
	cs = m.G1
	if cs == 2 {
		goto aA
	}
	ah = c
	ai = q
aB:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto aC
	}
	aQ = 0
aD:
	if base.B2i32(cz == 0)|base.B2i32(aQ == 0) != 0 {
		goto aE
	}
aF:
	cI = m.G1
	if cI == 0 {
		goto aG
	}
aH:
	aS = 1
	cS = m.G1
	if cS == aS {
		J = c
		K = ag
		L = f
		N = n
		O = aS
		goto e
	}
	goto V
aA:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aP)))
	cy = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ah = cx
	ai = cy
	goto aB
aI:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ah
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ai
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	goto aH
aC:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aQ = cG
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4036(m, ah, ai, 16787813)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aI
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aV = D
	aW = n
	aX = c
	goto Z
i:
	aT = 1
	u = base.I32_rotl(f, int32(31))
	if base.B2i32(uint32(u) <= 5)&(int32(base.Ui32(int32(43))>>(uint(u)%32))&aT) == 0 {
		E = u
		F = f&aT | 20
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[41])))
	E = u
	F = cW
	goto j
A:
	m.StepsLeft = b
	return aj
C:
	cZ = m.G1
	if cZ == 2 {
		goto aJ
	}
	an = G
	ao = q
aK:
	c6 = m.G1
	c7 = m.G1
	if c7 == 2 {
		goto aL
	}
	a2 = 0
aM:
	if base.B2i32(c6 == 0)|base.B2i32(a2 == 0) != 0 {
		goto aN
	}
aO:
	df = m.G1
	if df == 0 {
		goto aP
	}
aQ:
	dp = m.G1
	if dp == 1 {
		J = G
		K = ak
		L = al
		N = am
		O = 2
		goto e
	}
	goto D
aJ:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	c5 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	an = c4
	ao = c5
	goto aK
aR:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = an
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ao
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 8
	goto aQ
aL:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	a2 = dd
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4036(m, an, ao, 16863103)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aR
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	H = 0
	ds = m.G0
	ar = ds - 16
	if 174 < uint32(g) {
		goto aS
	}
	v = g
aT:
	if v == 0 {
		o = H
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(dt) <= uint32(v) {
		o = H
		goto d
	}
	as = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = as
	a6 = as + 20
	du = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if du&1 == 0 {
		goto aU
	}
	at = a6
aV:
	a7 = int32(uint32(v) >> 9)
	dw = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(dw) <= uint32(a7) {
		I = H
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = *(*int32)(unsafe.Add(a, uint32(dx+a7<<2)))
	if au == 0 {
		I = H
		goto p
	}
	a8 = au + 20
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(au+16))))
	if dy&1 != 0 {
		goto aW
	}
	dz = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = dz
aX:
	I = a9 + v&511<<3 + 8
p:
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ar + 12
	av = 0
	if I == av {
		o = av
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if aw == 0 {
		o = av
		goto d
	}
	ba = aw + 16
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1)))
	if dA&32 == 0 {
		o = ba
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ba)))
	o = dB
d:
	ax = o
	goto H
aS:
	v = int32(uint32(g) >> 4)
	goto aT
aU:
	dv = *(*int32)(unsafe.Add(a, uint32(a6)))
	at = dv
	goto aV
aW:
	a9 = a8
	goto aX
I:
	m.StepsLeft = b - 1
	Fn4039(m, ap, q, ax, aq)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		J = ap
		K = ax
		L = aq
		N = a5
		O = 3
		goto e
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6097(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aM, aN, aO, aP, aQ, o, aR, aS, aT, aU, aV, c, ak, al, p int32
	var u, aW, aX, aY, aZ, a0, a1, a2, q, a3, a4, am, K, l, a5, a6 int32
	var a7, an, a8, ao, L, f, a9, ap, N, ba, bb, bc, bd, be, v, bf int32
	var bg, bh, bi, w, O, P, Q, bj, bk, bl, bm, bn, bo, bp, bq, aq int32
	var ar, br, bs, as, bt, bu, bv, bw, bx, by, bz, x, bA, bB, bC, at int32
	var bD, y, bE, i, bF, R, bG, S, bH, T, au, bI, bJ, U, bK, bL int32
	var av, V, aw, bM, bN, ax, z, W, X, ay, bO, bP, j, k, az, aA int32
	var bQ, Y, d, A, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var g, e, aB, Z, b3, b4, b5, b6, b7, b8, aC, b9, ca, aa, ab, cb int32
	var cc, cd, ce, cf, cg, ch, ci, aD, cj, ck, cl, cm, cn, co, cp, cq int32
	var aE, cr, cs, ct, aF, cu, cv, h, cw, cx, aG, aH, aI, ac, B, ad int32
	var ae, cy, C, af, ag, ah, cz, cA, cB, cC, cD, cE, aJ, cF, cG, ai int32
	var aj, cH, cI, cJ, cK, cL, cM, cN, cO, aK, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, aL, cX, cY, cZ, c0, c1, r, s, D, E, c2, c3, c4, F int32
	var G, H, I, J, c5, c6, c7, c8, c9, da, t, db, dc, dd int32
	_ = a7
	n = 0
	aM = m.G1
	if aM == 2 {
		goto n
	}
	c = l0
	ak = n
	al = n
	p = n
	u = n
o:
	aW = m.G1
	if aW == 2 {
		goto p
	}
	q = n
q:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	K = ak
	l = al
s:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	L = K
	f = u
u:
	a9 = m.G1
	ap = 0
	if base.B2i32(a9 == ap)|base.B2i32(q == ap) != 0 {
		goto v
	}
	y = L
w:
	bE = m.G1
	if bE != 0 {
		goto x
	}
	i = base.B2i32(y != 10)
y:
	bF = m.G1
	if bF == 0 {
		goto z
	}
	Z = y
A:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(q == 1) != 0 {
		goto B
	}
C:
	cv = m.G1
	if cv == 0 {
		goto D
	}
	h = Z
E:
	cw = m.G1
	if cw == 0 {
		goto F
	}
	aI = c
G:
	ac = aI
	B = h
	ad = i
	ae = f
h:
	cy = m.G1
	if cy == 0 {
		goto H
	}
	C = ac
	af = B
	ag = ad
	ah = ae
I:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(q == 2) != 0 {
		goto J
	}
K:
	c1 = m.G1
	if c1 == 0 {
		goto L
	}
	r = C
	s = af
	D = ag
	E = ah
e:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(q == 3) != 0 {
		goto M
	}
N:
	c4 = m.G1
	if c4 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aR
	ak = aV
	al = aS
	p = aT
	u = aU
	goto o
c:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = J
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = I
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	m.StepsLeft = b
	return 0
p:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	q = a2
	goto q
r:
	a4 = m.G0
	am = a4 - 16
	m.G0 = am
	K = base.B2i32(c&1 == 0)
	l = am
	goto s
t:
	if K == 0 {
		goto P
	}
	if c == 0 {
		goto f
	}
	if c&2 != 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&31 != 10 {
		goto f
	}
	ac = c
	B = c
	ad = p
	ae = u
	goto h
P:
	ac = c
	B = c
	ad = p
	ae = u
	goto h
f:
	a7 = 18727024
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = an
	a8 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ao
	L = ao
	f = a8
	goto u
v:
	N = 0
	ba = m.G1
	if ba == 2 {
		goto Q
	}
	w = c
	O = 3345
	P = N
	Q = N
R:
	bj = m.G1
	bk = m.G1
	if bk == 2 {
		goto S
	}
	aq = N
T:
	if base.B2i32(bj == 0)|base.B2i32(aq == 0) != 0 {
		goto U
	}
	as = w
V:
	bt = m.G1
	if bt == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bD = m.G1
	if bD == 1 {
		F = c
		G = L
		H = p
		I = f
		J = 0
		goto c
	}
	y = at
	goto w
Q:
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
	O = bg
	P = bh
	Q = bi
	goto R
X:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ar
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Q
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	at = 0
	goto i
S:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	aq = bq
	goto T
U:
	ar = 0
	m.StepsLeft = b - 1
	br = Fn8636(m, w, O, P, Q, 10, ar)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto X
	}
	as = br
	goto V
W:
	at = as
	goto i
x:
	i = p
	goto y
z:
	if i != 0 {
		h = y
		goto E
	}
	R = 0
	bG = m.G0
	S = bG - 16
	bH = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(bH) <= 209 {
		j = R
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	au = T + 20
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(T+16))))
	if bI&1 == 0 {
		goto Y
	}
	U = au
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(bK) <= 0 {
		z = R
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(U+4)))
	av = 0
	V = *(*int32)(unsafe.Add(a, uint32(bL+av)))
	if V == av {
		z = R
		goto j
	}
	aw = V + 20
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(V+16))))
	if bM&1 != 0 {
		goto aa
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bN
ab:
	z = ax + 1680
j:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = S + 12
	W = 0
	if z == W {
		j = W
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if X == 0 {
		j = W
		goto d
	}
	ay = X + 16
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if bO&32 == 0 {
		j = ay
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ay)))
	j = bP
d:
	k = 12
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if az != 116 {
		goto ac
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if aA != 111 {
		goto ad
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	Y = 95 - bQ
k:
	if Y != 0 {
		g = k
		goto b
	}
	d = j + 3
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if A == 105 {
		goto ae
	}
	switch A - 97 {
	case 0:
		goto af
	default:
		g = k
	case 5:
		goto l
	case 7:
		goto ag
	case 15:
		goto ah
	case 17:
		goto m
	case 18:
		goto ai
	}
b:
	e = g
a:
	aB = base.B2i32(uint32(e) <= 6)
	if uint32(e) <= 6 {
		C = c
		af = aB
		ag = i
		ah = f
		goto I
	}
	Z = aB
	goto A
Y:
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	U = bJ
	goto Z
aa:
	ax = aw
	goto ab
ac:
	Y = 116 - az
	goto k
ad:
	Y = 111 - aA
	goto k
m:
	m.StepsLeft = b - 1
	b2 = Fn9834(m, 17976776, d)
	a = m.M
	b = m.StepsLeft
	if b2 != 0 {
		g = k
		goto b
	}
	g = 11
	goto b
l:
	m.StepsLeft = b - 1
	b1 = Fn9834(m, 17976768, d)
	a = m.M
	b = m.StepsLeft
	if b1 != 0 {
		g = k
		goto b
	}
	e = 10
	goto a
g:
	if A == 105 {
		goto aj
	}
	switch A - 102 {
	case 0:
		goto l
	default:
		g = k
		goto b
	case 12:
		goto m
	}
ak:
	m.StepsLeft = b - 1
	bZ = Fn9834(m, 17976752, d)
	a = m.M
	b = m.StepsLeft
	if bZ != 0 {
		goto g
	}
	e = 8
	goto a
al:
	m.StepsLeft = b - 1
	bY = Fn9834(m, 17976744, d)
	a = m.M
	b = m.StepsLeft
	if bY != 0 {
		goto g
	}
	e = 7
	goto a
am:
	m.StepsLeft = b - 1
	bX = Fn9834(m, 17976736, d)
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		goto g
	}
	e = 6
	goto a
ae:
	m.StepsLeft = b - 1
	bR = Fn9834(m, 17976688, d)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		goto am
	}
	e = 0
	goto a
ah:
	m.StepsLeft = b - 1
	bW = Fn9834(m, 17976728, d)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		g = k
		goto b
	}
	e = 5
	goto a
ag:
	m.StepsLeft = b - 1
	bV = Fn9834(m, 17976720, d)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		g = k
		goto b
	}
	e = 4
	goto a
ai:
	m.StepsLeft = b - 1
	bT = Fn9834(m, 17976704, d)
	a = m.M
	b = m.StepsLeft
	if bT == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	bU = Fn9834(m, 17976712, d)
	a = m.M
	b = m.StepsLeft
	if bU != 0 {
		goto ak
	}
	e = 3
	goto a
af:
	m.StepsLeft = b - 1
	bS = Fn9834(m, 17976696, d)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		goto al
	}
	e = 1
	goto a
an:
	e = 2
	goto a
aj:
	m.StepsLeft = b - 1
	b0 = Fn9834(m, 17976760, d)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		g = k
		goto b
	}
	e = 9
	goto a
B:
	b4 = m.G1
	if b4 == 2 {
		goto ao
	}
	aa = c
	ab = 16829624
ap:
	cb = m.G1
	cc = m.G1
	if cc == 2 {
		goto aq
	}
	aD = 0
ar:
	if base.B2i32(cb == 0)|base.B2i32(aD == 0) != 0 {
		goto as
	}
at:
	ck = m.G1
	if ck == 0 {
		goto au
	}
av:
	aF = 1
	cu = m.G1
	if cu == aF {
		F = c
		G = Z
		H = i
		I = f
		J = aF
		goto c
	}
	goto C
ao:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 8
	b8 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	ca = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aa = b9
	ab = ca
	goto ap
aw:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aa
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ab
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	goto av
aq:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aD = ci
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4036(m, aa, ab, 16787813)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if h&1 == 0 {
		goto ax
	}
ay:
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aG
	aH = aG + 8
	*(*int32)(unsafe.Add(a, uint32(aH))) = f
	aI = aH
	goto G
ax:
	if h == 0 {
		r = c
		s = h
		D = i
		E = f
		goto e
	}
	if h&2 != 0 {
		r = c
		s = h
		D = i
		E = f
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if cx&31 != 10 {
		r = c
		s = h
		D = i
		E = f
		goto e
	}
	goto ay
H:
	m.G0 = l + 16
	m.StepsLeft = b
	return B
J:
	cA = m.G1
	if cA == 2 {
		goto az
	}
	ai = C
	aj = 16829624
aA:
	cH = m.G1
	cI = m.G1
	if cI == 2 {
		goto aB
	}
	aK = 0
aC:
	if base.B2i32(cH == 0)|base.B2i32(aK == 0) != 0 {
		goto aD
	}
aE:
	cQ = m.G1
	if cQ == 0 {
		goto aF
	}
aG:
	c0 = m.G1
	if c0 == 1 {
		F = C
		G = af
		H = ag
		I = ah
		J = 2
		goto c
	}
	goto K
az:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cG = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ai = cF
	aj = cG
	goto aA
aH:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ai
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aj
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 8
	goto aG
aB:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aK = cO
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4036(m, ai, aj, 16863103)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto aH
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn4039(m, r, 16829624, 16789382, s)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		F = r
		G = s
		H = D
		I = E
		J = 3
		goto c
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var u, I, J, K, L, N, f, O, P, Q, R, S, T, U, h, i int32
	var o, p, j, e, q, V, W, X, Y, Z, aa, ab, r, ac, ad, k int32
	var ae, v, af, ag, c, ah, w, x, ai, aj, l, s, ak, al, am, n int32
	var t, an, ao, y, ap, b, aq, ar, z, as, A, B, at, C, D, E int32
	var F, au, av, aw, ax, ay, az, g, aA, aB, aC int32
	var G, aD, aE, H, aF, aG int64
	u = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	h = l0
	i = l1
	o = l2
	p = l3
	j = l4
	e = l5
	q = u
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	r = u
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	k = i
g:
	ae = m.G1
	v = 0
	if base.B2i32(ae == v)|base.B2i32(r == v) != 0 {
		goto h
	}
	c = j
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	l = k
	s = c
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	n = s
	t = q
m:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	b = n
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 28
	N = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	S = *(*int32)(unsafe.Add(a, uint32(f)+20))
	T = *(*int32)(unsafe.Add(a, uint32(f)+24))
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = O
	i = U
	o = P
	p = Q
	j = R
	e = S
	q = T
	goto c
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = F
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 28
	m.StepsLeft = d
	return 0
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	r = ab
	goto e
f:
	if i != 0 {
		l = i
		s = j
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h+204)))
	k = ad
	goto g
h:
	m.StepsLeft = d - 1
	af = Fn5867(m, k, 108, 24)
	a = m.M
	d = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		C = k
		D = j
		E = q
		F = 0
		goto a
	}
	c = af
	goto i
j:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = G
	*(*int64)(unsafe.Add(a, uint32(c+12))) = G
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 27648
	aD = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aE
	w = h + 208
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = x
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai&32767 | aj<<15
	m.StepsLeft = d
	return c
l:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	am = *(*int32)(unsafe.Add(a, uint32(h+204)))
	n = am
	t = al
	goto m
n:
	m.StepsLeft = d - 1
	ao = Fn5867(m, n, 35, 40)
	a = m.M
	d = m.StepsLeft
	y = 1
	ap = m.G1
	if ap == y {
		C = l
		D = n
		E = t
		F = y
		goto a
	}
	b = ao
	goto o
p:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = H
	*(*int64)(unsafe.Add(a, uint32(b+12))) = H
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 8960
	aF = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aG
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	z = ar & 32767
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z | as<<15
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(t)>>6) & 3
	*(*int32)(unsafe.Add(a, uint32(b+32))) = o
	*(*int32)(unsafe.Add(a, uint32(b+28))) = p
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l
	A = h + 208
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = B
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z | at&-32768
	m.StepsLeft = d
	return b
}
func Fn6280(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aY, aZ, a0, a1, a2, C, a3, a4, a5, j, ad, ae, a6, a7, a8 int32
	var a9, ba, bb, bc, af, bd, be, ag, ah, bf, bg, p, D, k, bh, ai int32
	var i, q, r, s, E, aj, F, ak, bi, al, am, G, bj, an, l, ao int32
	var ap, aq, ar, as, t, H, bk, bl, bm, I, at, bn, J, au, bo, av int32
	var u, aw, v, K, bp, bq, br, L, ax, bs, N, ay, bt, az, w, n int32
	var O, x, P, aA, Q, aB, bu, aC, R, bv, aD, aE, aF, f, S, bw int32
	var aG, g, bx, by, bz, bA, bB, d, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, c, o, T, y, U, aH, aI, aJ, V, bL, bM, bN, bO, bP, bQ int32
	var bR, W, bS, bT, aK, bU, bV, bW, aL, aM, bX, bY, z, A, X, Y int32
	var bZ, aN, b0, b1, aO, b2, aP, b3, b4, aQ, b5, b6, b7, B, Z, aa int32
	var ab, b8, b9, aR, ca, aS, cb, aT, aU, aV, aW, aX, cc, cd, ce, cf int32
	var cg, ch, e, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ac, ct int32
	var cu, cv int32
	h = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	j = l0
	ad = h
	ae = h
k:
	a6 = m.G1
	if a6 == 2 {
		goto l
	}
	af = h
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
	p = ad
	D = h
	k = ae
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	S = p
q:
	bw = m.G1
	aG = 0
	if base.B2i32(bw == aG)|base.B2i32(af == aG) != 0 {
		goto r
	}
e:
	cm = m.G1
	if cm == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 12
	a2 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j = a3
	ad = a5
	ae = a4
	goto k
u:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = j
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = k
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 12
	m.StepsLeft = b
	return
l:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	af = bc
	goto m
n:
	be = m.G0
	ag = be - 16
	m.G0 = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j+128)))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	bg = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	p = bg
	D = bf
	k = ag
	goto o
p:
	if p == 0 {
		goto v
	}
	ai = p
	i = D
	q = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	if uint32(r) < 2 {
		goto x
	}
	s = 0
	if uint32(i) < 2 {
		l = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if E <= 0 {
		l = s
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	F = aj
	ak = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if bi == l1 {
		goto z
	}
	al = ak - 1
	if al != 0 {
		F = F + 4
		ak = al
		goto y
	}
	l = s
b:
	ao = l | q&1
	ap = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if r != 0 {
		ai = r
		i = ap
		q = ao
		goto w
	}
	n = ap
	O = ao
f:
	x = 16826954
	if uint32(n) < 2 {
		f = x
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if P <= 0 {
		f = x
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = aA
	aB = P
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if l1 == bu {
		goto B
	}
	aE = aB - 1
	if aE != 0 {
		Q = Q + 4
		aB = aE
		goto A
	}
	f = x
a:
	*(*int32)(unsafe.Add(a, uint32(k))) = l2
	S = f
	goto q
g:
	if aF&1 == 0 {
		goto e
	}
	f = 16853711
	goto a
v:
	n = D
	O = h
	goto f
x:
	if r != 1 {
		n = i
		O = q
		goto f
	}
	aq = 16826954
	ar = j + 236
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	t = 0
	if as == t {
		u = t
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(as+4)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(H+86))))
	if bk&32 != 0 {
		goto C
	}
	I = H
D:
	at = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if at == 0 {
		u = t
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I+24)))
	J = bn
	au = at
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if l1 != bo {
		goto F
	}
	u = 1
c:
	if u == 0 {
		f = aq
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(ar)))
	v = 0
	if aw == v {
		w = v
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(K+86))))
	if bp&32 != 0 {
		goto G
	}
	L = K
H:
	ax = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if ax == 0 {
		w = v
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(L+24)))
	N = bs
	ay = ax
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 129 != bt {
		goto J
	}
	w = 1
d:
	if w != 0 {
		f = aq
		goto a
	}
	aF = q
	goto g
z:
	am = E
	G = aj
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if bj == 129 {
		l = s
		goto b
	}
	an = am - 1
	if an != 0 {
		am = an
		G = G + 4
		goto K
	}
	l = 1
	goto b
C:
	bl = *(*int32)(unsafe.Add(a, uint32(H+108)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	I = bm
	goto D
F:
	av = au - 1
	if av != 0 {
		J = J + 4
		au = av
		goto E
	}
	u = t
	goto c
G:
	bq = *(*int32)(unsafe.Add(a, uint32(K+108)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	L = br
	goto H
J:
	az = ay - 1
	if az != 0 {
		N = N + 4
		ay = az
		goto I
	}
	w = v
	goto d
B:
	aC = P
	R = aA
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(R)))
	if bv == 129 {
		f = x
		goto a
	}
	aD = aC - 1
	if aD != 0 {
		aC = aD
		R = R + 4
		goto L
	}
	aF = O
	goto g
r:
	g = 0
	bx = m.G1
	if bx == 2 {
		goto M
	}
	c = j
	o = g
	T = S
	y = k
	U = g
	aH = g
	aI = g
	aJ = g
	V = g
N:
	bL = m.G1
	if bL == 2 {
		goto O
	}
	W = g
P:
	bS = m.G1
	if bS == 0 {
		goto Q
	}
	z = o
	A = aH
	X = aI
	Y = aJ
R:
	bZ = m.G1
	aN = 0
	if base.B2i32(bZ == aN)|base.B2i32(W == aN) != 0 {
		goto S
	}
	aO = z
T:
	b2 = m.G1
	if b2 == 0 {
		goto U
	}
	B = c
	Z = aO
	aa = U
	ab = V
V:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(W == 1) != 0 {
		goto W
	}
	aS = B
X:
	cb = m.G1
	if cb == 0 {
		goto Y
	}
h:
	cl = m.G1
	if cl == 1 {
		goto u
	}
	goto e
M:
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
	c = bC
	o = bK
	T = bD
	y = bE
	U = bF
	aH = bG
	aI = bH
	aJ = bI
	V = bJ
	goto N
i:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aX
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aW
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 36
	goto h
O:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	W = bR
	goto P
Q:
	bT = m.G0
	aK = bT - 16
	m.G0 = aK
	if o != 0 {
		goto Z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bW = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aL = bV - bW
	aM = c + 144
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(aM)))
	bY = *(*int32)(unsafe.Add(a, uint32(c+180)))
	z = bY
	A = aK
	X = aL
	Y = bX
	goto R
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aL = bU
	aM = o + 8
	goto aa
S:
	m.StepsLeft = b - 1
	b0 = Fn5031(m, z)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aT = c
		aU = z
		aV = U
		aW = V
		aX = 0
		goto i
	}
	aO = b0
	goto T
U:
	aP = c + 240
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	b4 = b3 | 4096
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(b4)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	aQ = c + 260
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	b6 = *(*int32)(unsafe.Add(a, uint32(c+152)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c+156)))
	B = b7
	Z = aQ
	aa = b5
	ab = b6
	goto V
W:
	m.StepsLeft = b - 1
	b9 = Fn3991(m, aa, ab, Y, X, B, T, y)
	a = m.M
	b = m.StepsLeft
	aR = 1
	ca = m.G1
	if ca == aR {
		aT = B
		aU = Z
		aV = aa
		aW = ab
		aX = aR
		goto i
	}
	aS = b9
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aS
	m.G0 = A + 16
	goto h
s:
	m.G0 = k + 16
	goto t
}
func Fn6373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, R, S, T, U, V, e, W, X, Y, Z, aa, ab, ac, ad, g int32
	var b, r, z, A, D, s, E, ae, af, ag, ah, ai, aj, ak, j, al int32
	var am, F, k, l, an, G, ao, H, I, ap, aq, d, ar, t, as, B int32
	var at, au, h, av, J, n, aw, K, ax, ay, az, i, aA, aB, aC, L int32
	var N, o, p, aD, O, C, P, Q, aE, aF, aG, aH, u, v, w, x int32
	var y, aI, aJ, aK, aL, aM, aN, f, aO, aP, aQ int32
	q = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	g = l0
	b = l1
	r = l2
	z = l3
	A = l4
	D = q
	s = q
	E = q
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	j = q
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	k = D
	l = E
i:
	an = m.G1
	if k != 0 {
		goto j
	}
	G = 1
k:
	if G != 0 {
		goto l
	}
	O = g
	C = b
	P = k
	Q = s
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
o:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(j == 3) != 0 {
		goto p
	}
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 32
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = W
	b = ad
	r = X
	z = Y
	A = Z
	D = aa
	s = ab
	E = ac
	goto e
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = y
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 32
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
	j = ak
	goto g
h:
	am = m.G0
	F = am - 16
	m.G0 = F
	k = base.B2i32(b < 0)
	l = F
	goto i
j:
	G = an
	goto k
l:
	ao = m.G1
	H = 0
	if base.B2i32(ao == H)|base.B2i32(j == H) != 0 {
		goto s
	}
	d = k
t:
	ar = m.G1
	if ar != 0 {
		goto u
	}
	t = b + 1
v:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	h = t
x:
	av = m.G1
	if av == 0 {
		goto y
	}
	n = g
z:
	aw = m.G1
	if n != 0 {
		goto A
	}
	K = 1
B:
	if K == 0 {
		o = n
		p = b
		goto b
	}
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	i = n
D:
	aA = m.G1
	if aA == 0 {
		goto E
	}
	N = b
F:
	o = i
	p = N
b:
	aD = m.G1
	if aD == 0 {
		goto G
	}
	O = o
	C = p
	P = d
	Q = h
	goto m
s:
	I = 1
	m.StepsLeft = c - 1
	ap = Fn4474(m, I, 16)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == I {
		u = g
		v = b
		w = k
		x = s
		y = 0
		goto a
	}
	d = ap
	goto t
u:
	t = s
	goto v
w:
	B = 1
	m.StepsLeft = c - 1
	at = Fn4474(m, t, B)
	a = m.M
	c = m.StepsLeft
	au = m.G1
	if au == B {
		u = g
		v = b
		w = d
		x = t
		y = B
		goto a
	}
	h = at
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	if g == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	base.MemoryCopy(m, h, g, b)
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	J = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(J)
	n = z & 4
	goto z
A:
	K = aw
	goto B
C:
	m.StepsLeft = c - 1
	ay = Fn6357(m, d)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		u = n
		v = b
		w = d
		x = h
		y = 2
		goto a
	}
	i = ay
	goto D
E:
	if i == 1 {
		o = i
		p = b
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[20]))
	if A != aB {
		o = i
		p = b
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[21]))
	if r == aC {
		o = i
		p = b
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	N = L
	goto F
G:
	m.G0 = l + 16
	m.StepsLeft = c
	return d
n:
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	goto o
p:
	m.StepsLeft = c - 1
	Fn4012(m, 16894528, l)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		u = O
		v = C
		w = P
		x = Q
		y = 3
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6450(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bd, be, bf, bg, bh, u, bi, bj, bk, bl, l, ao, ap, aq, bm int32
	var bn, bo, bp, bq, br, bs, n, bt, bu, ar, as, at, au, h, N, o int32
	var bv, O, bw, v, P, bx, av, Q, by, bz, bA, bB, bC, R, bD, bE int32
	var bF, e, aw, ax, bG, bH, bI, bJ, bK, bL, bM, S, bN, ay, bO, az int32
	var bP, w, i, bQ, aA, bR, bS, c, bT, bU, bV, aB, T, bW, aC, bX int32
	var bY, aD, aE, aF, aG, bZ, b0, b1, b2, b3, b4, U, b5, b6, b7, V int32
	var b8, W, b9, X, Y, aH, ca, Z, aI, aJ, aK, aL, cb, aM, cc, x int32
	var y, p, cd, ce, z, cf, cg, aN, ch, aa, ci, ab, cj, ck, aO, q int32
	var cl, cm, j, aP, cn, aQ, co, aR, cp, aS, r, A, aT, cq, cr, ac int32
	var cs, ct, cu, cv, cw, ad, cx, cy, cz, s, aU, aV, cA, cB, cC, cD int32
	var cE, cF, cG, aW, cH, aX, cI, B, C, cJ, aY, ae, cK, cL, f, cM int32
	var af, aZ, cN, a0, a1, cO, cP, cQ, cR, cS, cT, ag, cU, cV, cW, a2 int32
	var cX, a3, ah, cY, ai, cZ, a4, aj, c0, c1, c2, c3, c4, D, c5, c6 int32
	var c7, c8, g, E, a5, ak, c9, da, db, dc, dd, de, df, al, dg, dh int32
	var F, di, a6, dj, dk, d, dl, am, dm, dn, a7, do, dp, a8, dq, a9 int32
	var ba, bb, dr, ds, dt, du, dv, dw, G, dx, dy, dz, an, dA, bc, t int32
	var dB, H, I, J, K, dC, dD, dE, dF, dG, dH, L, dI, dJ, dK int32
	k = 0
	bd = m.G1
	if bd == 2 {
		goto j
	}
	l = l0
	ao = k
	ap = k
	aq = k
k:
	bm = m.G1
	if bm == 2 {
		goto l
	}
	n = k
m:
	bt = m.G1
	if bt == 0 {
		goto n
	}
	au = k
	h = ao
	N = ap
	o = aq
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	v = l
	P = N
q:
	bx = m.G1
	av = 0
	if base.B2i32(bx == av)|base.B2i32(n == av) != 0 {
		goto r
	}
	W = o
s:
	b9 = m.G1
	if b9 == 0 {
		t = W
		goto a
	}
	X = v
	Y = P
	aH = W
t:
	ca = m.G1
	if ca == 0 {
		goto u
	}
	x = X
	y = Y
	p = aH
v:
	cd = m.G1
	if cd == 0 {
		goto w
	}
	z = x
x:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
	aa = z
z:
	ci = m.G1
	if ci == 0 {
		q = aa
		goto A
	}
	ab = aa
B:
	cj = m.G1
	if cj == 0 {
		goto C
	}
	aO = ab
D:
	q = aO
A:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	r = q
	A = y
F:
	aT = 1
	cq = m.G1
	if cq|A == 0 {
		ah = r<<(uint(aT)%32) | aT
		goto G
	}
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(n == 2) != 0 {
		goto H
	}
	a3 = r
I:
	ah = a3
G:
	cY = m.G1
	if cY == 0 {
		goto J
	}
	ai = ah
K:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(n == 3) != 0 {
		goto L
	}
	bc = p
M:
	t = bc
a:
	dB = m.G1
	if dB == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(u)+12))
	l = bi
	ao = bl
	ap = bj
	aq = bk
	goto k
b:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = K
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(L))) = H
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = h
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 16
	m.StepsLeft = b
	return 0
l:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	n = bs
	goto m
n:
	bu = m.G0
	ar = bu - 16
	m.G0 = ar
	as = 2
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	au = base.B2i32(at&14 == as)
	h = ar
	N = at
	o = as
	goto o
p:
	if au == 0 {
		X = l
		Y = N
		aH = o
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bw = base.B2i32(O == 0)
	if O == 0 {
		t = o
		goto a
	}
	v = O
	P = bw
	goto q
r:
	Q = 0
	by = m.G1
	if by == 2 {
		goto O
	}
	e = v
	aw = Q
	ax = Q
P:
	bG = m.G1
	if bG == 2 {
		goto Q
	}
	S = Q
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
	w = aw
	i = ax
T:
	bQ = m.G1
	aA = 0
	if base.B2i32(bQ == aA)|base.B2i32(S == aA) != 0 {
		goto U
	}
	c = w
V:
	bT = m.G1
	if bT == 0 {
		goto W
	}
	T = e
X:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(S == 1) != 0 {
		goto Y
	}
Z:
	bY = m.G1
	if bY == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b8 = m.G1
	if b8 == 1 {
		H = v
		I = P
		J = o
		K = 0
		goto b
	}
	W = V
	goto s
O:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	bE = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	e = bD
	aw = bF
	ax = bE
	goto P
f:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aG
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aE
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = i
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
	V = 0
	goto c
Q:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	S = bM
	goto R
S:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if ay&8192 != 0 {
		goto ab
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e+12)))
	az = bO
ac:
	bP = *(*int32)(unsafe.Add(a, _consts[42]))
	w = bP
	i = az
	goto T
ab:
	az = int32(uint32(ay)>>15) & 127
	goto ac
U:
	m.StepsLeft = b - 1
	bR = Fn3062(m, w, i)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aE = e
		aF = w
		aG = 0
		goto f
	}
	c = bR
	goto V
W:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bU&32 != 0 {
		goto ad
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aB = bV
ae:
	T = aB
	goto X
ad:
	aB = e + 12
	goto ae
Y:
	m.StepsLeft = b - 1
	Fn3066(m, c, 0, i, T, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bX = m.G1
	if bX == aC {
		aE = T
		aF = c
		aG = aC
		goto f
	}
	goto Z
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = i
		V = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD&-4161537 | i<<15
	V = c
	goto c
u:
	Z = X
	aI = Y
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = aI & 15
	aK = base.B2i32(aJ != 6)
	if aK != 0 {
		x = Z
		y = aJ
		p = aK
		goto v
	}
	aL = 8
	cb = *(*int32)(unsafe.Add(a, uint32(Z+aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(cb+aL)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	Z = aM
	aI = cc
	goto af
w:
	switch y {
	case 0:
		ab = x
		goto B
	default:
	case 4:
		goto ag
	}
	t = 2
	goto a
ag:
	ce = *(*int32)(unsafe.Add(a, uint32(x+8)))
	z = ce
	goto x
y:
	m.StepsLeft = b - 1
	cg = Fn6428(m, z, 0)
	a = m.M
	b = m.StepsLeft
	aN = 1
	ch = m.G1
	if ch == aN {
		H = z
		I = y
		J = p
		K = aN
		goto b
	}
	aa = cg
	goto z
C:
	ck = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	aO = ck
	goto D
E:
	if q == 0 {
		goto ah
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q+4)))
	j = *(*int32)(unsafe.Add(a, uint32(cm+28)))
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if j == 0 {
		goto g
	}
	if j&3 != 0 {
		goto g
	}
	if aP&31 == 5 {
		aR = j
		goto ai
	}
g:
	if aP&8192 != 0 {
		goto aj
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aQ = cn
ak:
	co = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = co
ai:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aR
	cp = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(cp+36)))
	r = aS
	A = base.B2i32(aS+1073741824 < 0)
	goto F
ah:
	t = 2
	goto a
aj:
	aQ = j + 12
	goto ak
H:
	ac = 0
	cs = m.G1
	if cs == 2 {
		goto al
	}
	s = r
	aU = ac
	aV = ac
am:
	cA = m.G1
	if cA == 2 {
		goto an
	}
	aW = ac
ao:
	cH = m.G1
	if cH == 0 {
		goto ap
	}
	B = aU
	C = aV
aq:
	cJ = m.G1
	aY = 0
	if base.B2i32(cJ == aY)|base.B2i32(aW == aY) != 0 {
		goto ar
	}
	f = B
as:
	cM = m.G1
	if cM == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cX = m.G1
	if cX == 1 {
		H = r
		I = A
		J = p
		K = 2
		goto b
	}
	a3 = a2
	goto I
al:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 12
	cw = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	cy = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	s = cx
	aU = cy
	aV = cz
	goto am
au:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = s
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = C
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	a2 = 0
	goto h
an:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aW = cG
	goto ao
ap:
	aX = s >> 31
	cI = *(*int32)(unsafe.Add(a, _consts[22]))
	B = cI
	C = aX ^ s - aX
	goto aq
ar:
	ae = 1
	m.StepsLeft = b - 1
	cK = Fn3251(m, B, ae, ae)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == ae {
		goto au
	}
	f = cK
	goto as
at:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if af&16384 != 0 {
		goto av
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = C
	a0 = af
	a1 = 1
aw:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = a1
	if s < 0 {
		goto ax
	}
ay:
	a2 = f
	goto h
av:
	aZ = af&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	a0 = aZ
	a1 = C
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(f))) = a0 & -8193
	goto ay
J:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ah
	ai = h + 8
	goto K
L:
	a4 = 2
	aj = 0
	c0 = m.G1
	if c0 == a4 {
		goto az
	}
	g = a4
	E = ai
	a5 = aj
	ak = aj
aA:
	c9 = m.G1
	if c9 == 2 {
		goto aB
	}
	al = aj
aC:
	dg = m.G1
	if dg == 0 {
		goto aD
	}
	F = a5
aE:
	di = m.G1
	a6 = 0
	if base.B2i32(di == a6)|base.B2i32(al == a6) != 0 {
		goto aF
	}
	d = F
aG:
	dl = m.G1
	if dl != 0 {
		goto aH
	}
	am = base.B2i32(g <= 0)
aI:
	dm = m.G1
	if dm == 0 {
		goto aJ
	}
aK:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(al == 1) != 0 {
		goto aL
	}
aM:
	dp = m.G1
	if dp == 0 {
		goto aN
	}
d:
	dq = m.G1
	if dq == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dA = m.G1
	if dA == 1 {
		H = ai
		I = A
		J = p
		K = 3
		goto b
	}
	bc = an
	goto M
az:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 16
	c4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)))
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g = c5
	E = c8
	a5 = c6
	ak = c7
	goto aA
i:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bb
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ba
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	an = 0
	goto e
aB:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	al = df
	goto aC
aD:
	dh = *(*int32)(unsafe.Add(a, _consts[42]))
	F = dh
	goto aE
aF:
	m.StepsLeft = b - 1
	dj = Fn3062(m, F, g)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		a9 = F
		ba = ak
		bb = 0
		goto i
	}
	d = dj
	goto aG
aH:
	am = ak
	goto aI
aJ:
	if am != 0 {
		goto d
	}
	if E == 0 {
		goto d
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3066(m, d, 0, g, E, d)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	do = m.G1
	if do == a7 {
		a9 = d
		ba = am
		bb = a7
		goto i
	}
	goto aM
aN:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a8&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a8&-4161537 | g<<15
	an = d
	goto e
aO:
	an = d
	goto e
N:
	m.G0 = h + 16
	m.StepsLeft = b
	return t
}
func Fn6485(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ca, cb, cc, cd, ce, j, cf, cg, ch, ci, cj, ck, v, J, K int32
	var ba, aw, L, cl, cm, cn, co, cp, cq, cr, k, cs, ct, bb, l, cu int32
	var bc, bd, cv, cw, cx, cy, cz, be, cA, cB, c, bf, cC, cD, cE, cF int32
	var cG, cH, cI, w, cJ, N, cK, bg, bh, cL, cM, ax, bi, cN, ay, az int32
	var O, aA, cO, bj, bk, cP, cQ, P, cR, bl, cS, cT, bm, cU, Q, cV int32
	var cW, R, cX, cY, cZ, S, c0, c1, c2, T, c3, U, V, W, c4, c5 int32
	var c6, c7, c8, c9, bn, da, db, dc, bo, dd, n, de, df, X, dg, Y int32
	var dh, di, dj, dk, dl, o, dm, dn, do, dp, dq, dr, aB, Z, aC, x int32
	var aD, bp, ds, dt, du, dv, dw, dx, dy, aE, dz, dA, f, aF, aa, aG int32
	var y, dB, bq, aH, dC, br, bs, dD, dE, aI, dF, bt, aJ, aK, dG, dH int32
	var bu, dI, bv, dJ, bw, bx, by, bz, dK, dL, dM, dN, dO, dP, p, dQ int32
	var dR, dS, bA, bB, dT, g, dU, aL, bC, dV, dW, ab, dX, dY, aM, q int32
	var z, dZ, bD, d0, d1, d2, d3, d4, bE, d5, d6, d, bF, d7, d8, d9 int32
	var ea, eb, ec, ed, A, ee, ac, ef, bG, bH, eg, eh, aN, bI, ei, aO int32
	var aP, ad, aQ, ej, bJ, bK, ek, el, ae, em, bL, en, eo, bM, ep, af int32
	var eq, er, ag, es, et, eu, ah, ev, ew, ex, ai, ey, aj, ak, al, ez int32
	var eA, eB, eC, eD, eE, bN, eF, eG, eH, bO, eI, aR, eJ, am, eK, bP int32
	var aS, eL, eM, eN, eO, eP, an, eQ, eR, eS, eT, h, ao, ap, aT, eU int32
	var eV, eW, eX, eY, eZ, e0, aU, e1, bQ, e2, e3, e, e4, aV, e5, e6 int32
	var bR, e7, e8, bS, e9, bT, bU, bV, fa, fb, fc, fd, fe, ff, aq, fg int32
	var fh, fi, aW, fj, ar, fk, fl, fm, bW, fn, fo, aX, aY, fp, as, fq int32
	var fr, fs, ft, fu, r, fv, fw, fx, fy, fz, fA, aZ, at, a0, B, a1 int32
	var bX, fB, fC, fD, fE, fF, fG, fH, a2, fI, fJ, i, a3, au, a4, C int32
	var fK, bY, a5, fL, bZ, b0, fM, fN, a6, fO, b1, a7, a8, fP, fQ, b2 int32
	var fR, b3, fS, b4, b5, b6, b7, fT, fU, fV, fW, fX, fY, s, fZ, f0 int32
	var f1, b8, f2, av, f3, b9, f4, f5, a9, f6, f7, D, E, F, G, H int32
	var I, f8, f9, ga, gb, gc, gd, t, ge, gf, gg int32
	u = 0
	ca = m.G1
	if ca == 2 {
		goto q
	}
	v = l0
	J = l1
	K = u
	ba = u
	aw = u
	L = u
r:
	cl = m.G1
	if cl == 2 {
		goto s
	}
	k = u
t:
	cs = m.G1
	if cs == 0 {
		goto u
	}
	l = ba
v:
	cu = m.G1
	bc = 0
	if base.B2i32(cu == bc)|base.B2i32(k == bc) != 0 {
		goto w
	}
	n = aw
x:
	de = m.G1
	if de == 0 {
		goto y
	}
	X = J
z:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(k == 1) != 0 {
		goto A
	}
	g = K
B:
	dU = m.G1
	if dU == 0 {
		goto C
	}
	aM = v
	q = X
	z = L
D:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(k == 2) != 0 {
		goto E
	}
	aR = aM
F:
	eJ = m.G1
	if eJ == 0 {
		goto G
	}
	am = aR
H:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(k == 3) != 0 {
		goto I
	}
	ar = am
J:
	fk = m.G1
	if fk == 0 {
		goto K
	}
	aX = q
	aY = g
L:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(k == 4) != 0 {
		goto M
	}
	av = ar
N:
	f3 = m.G1
	if f3 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 24
	ce = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(j)))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = cf
	J = ck
	K = cg
	ba = ch
	aw = ci
	L = cj
	goto r
a:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = I
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = H
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 24
	m.StepsLeft = b
	return 0
s:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	k = cr
	goto t
u:
	ct = m.G0
	bb = ct - 16
	m.G0 = bb
	l = bb
	goto v
w:
	bd = 0
	cv = m.G1
	if cv == 2 {
		goto P
	}
	c = J
	bf = bd
Q:
	cC = m.G1
	if cC == 2 {
		goto R
	}
	w = bd
S:
	cJ = m.G1
	if cJ != 0 {
		goto T
	}
	N = base.B2i32(c == 0)
U:
	cK = m.G1
	if cK == 0 {
		goto V
	}
	aA = N
W:
	cO = m.G1
	bj = 0
	if base.B2i32(cO == bj)|base.B2i32(w == bj) != 0 {
		goto X
	}
	P = aA
Y:
	cR = m.G1
	if P != 0 {
		goto Z
	}
	bl = 1
aa:
	if bl == 0 {
		T = c
		goto d
	}
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(w == 1) != 0 {
		goto ab
	}
	Q = c
ac:
	cV = m.G1
	if cV == 0 {
		goto ad
	}
	R = P
ae:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(w == 2) != 0 {
		goto af
	}
	S = Q
ag:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(w == 3) != 0 {
		goto ah
	}
ai:
	c2 = m.G1
	if c2 == 0 {
		goto aj
	}
	T = S
d:
	c3 = m.G1
	if c3 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dd = m.G1
	if dd == 1 {
		D = v
		E = J
		F = K
		G = aw
		H = L
		I = 0
		goto a
	}
	n = bo
	goto x
P:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(be)))
	cB = *(*int32)(unsafe.Add(a, uint32(be)+4))
	c = cA
	bf = cB
	goto Q
b:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = W
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = U
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = V
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 8
	bo = 0
	goto j
R:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	w = cI
	goto S
T:
	N = bf
	goto U
V:
	if N != 0 {
		O = N
		goto e
	}
	bg = c & 3
	if bg != 0 {
		O = bg
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	cL = base.B2i32(bh&31 != 12)
	if bh&31 != 12 {
		O = cL
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ax = cM & -2
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 18073440 {
		T = c
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ax+52)))
	if bi != 0 {
		ax = bi
		goto al
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ay = cN & -2
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay == 18073568 {
		T = c
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay+52)))
	if az != 0 {
		ay = az
		goto am
	}
	O = az
e:
	aA = O
	goto W
X:
	bk = 1
	m.StepsLeft = b - 1
	cP = Fn8730(m, c, 3569, bk)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == bk {
		U = c
		V = aA
		W = 0
		goto b
	}
	P = cP
	goto Y
Z:
	bl = cR
	goto aa
ab:
	m.StepsLeft = b - 1
	cT = Fn7535(m, 16897685, 27)
	a = m.M
	b = m.StepsLeft
	bm = 1
	cU = m.G1
	if cU == bm {
		U = c
		V = P
		W = bm
		goto b
	}
	Q = cT
	goto ac
ad:
	cW = *(*int32)(unsafe.Add(a, _consts[2]))
	R = cW
	goto ae
af:
	m.StepsLeft = b - 1
	cY = Fn3996(m, R, Q)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		U = Q
		V = R
		W = 2
		goto b
	}
	S = cY
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4121(m, S)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		U = S
		V = R
		W = 3
		goto b
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bo = T
	goto j
y:
	df = *(*int32)(unsafe.Add(a, _consts[80]))
	X = df
	goto z
A:
	Y = 0
	dh = m.G1
	if dh == 2 {
		goto an
	}
	aB = X
	Z = 3201
	aC = Y
	x = 3544
	aD = v
	bp = Y
ao:
	ds = m.G1
	if ds == 2 {
		goto ap
	}
	aE = Y
aq:
	dz = m.G1
	if dz == 0 {
		goto ar
	}
	aa = aB
	aG = aC
	y = bp
as:
	dB = m.G1
	if aa != 0 {
		goto at
	}
	bq = 1
au:
	aH = 0
	dC = m.G1
	if base.B2i32(dC == aH)|base.B2i32(aE == aH) != 0 {
		goto av
	}
	br = aH
aw:
	if br != 0 {
		goto ax
	}
	aI = aG
ay:
	dF = m.G1
	if dF == 0 {
		goto az
	}
	aJ = aa
	aK = Z
aA:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(aE == 1) != 0 {
		goto aB
	}
	bv = x
aC:
	dJ = m.G1
	if dJ == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bB = 1
	dT = m.G1
	if dT == bB {
		D = v
		E = X
		F = K
		G = n
		H = L
		I = bB
		goto a
	}
	g = bA
	goto B
an:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 24
	dl = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(o)))
	dn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	do = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aB = dm
	Z = dn
	aC = do
	x = dp
	aD = dq
	bp = dr
	goto ao
l:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bz
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 24
	bA = 0
	goto k
ap:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aE = dy
	goto aq
ar:
	dA = m.G0
	f = dA - 32
	m.G0 = f
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB
	aa = base.B2i32(x == aF)
	aG = aF
	y = f
	goto as
at:
	bq = dB
	goto au
av:
	br = bq
	goto aw
ax:
	bs = 0
	m.StepsLeft = b - 1
	dD = Fn6412(m, x, aD, bs, -1)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bw = aa
		bx = Z
		by = aG
		bz = bs
		goto l
	}
	aI = dD
	goto ay
az:
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = bt
	aJ = y + 8
	aK = bt
	goto aA
aB:
	m.StepsLeft = b - 1
	dH = Fn8783(m, 4742, aJ, aI, aK)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dI = m.G1
	if dI == bu {
		bw = aJ
		bx = aK
		by = aI
		bz = bu
		goto l
	}
	bv = dH
	goto aC
aD:
	m.G0 = y + 32
	bA = bv
	goto k
C:
	aL = g + 20
	bC = g + 16
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if dV&1 == 0 {
		goto aE
	}
	ab = aL
aF:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	dY = dX | 256
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(dY)
	aM = ab
	q = aL
	z = bC
	goto D
aE:
	dW = *(*int32)(unsafe.Add(a, uint32(aL)))
	ab = dW
	goto aF
E:
	bD = 0
	d0 = m.G1
	if d0 == 2 {
		goto aG
	}
	d = n
	bF = bD
aH:
	d7 = m.G1
	if d7 == 2 {
		goto aI
	}
	A = bD
aJ:
	ee = m.G1
	if ee != 0 {
		goto aK
	}
	ac = base.B2i32(d == 0)
aL:
	ef = m.G1
	if ef == 0 {
		goto aM
	}
	aQ = ac
aN:
	ej = m.G1
	bJ = 0
	if base.B2i32(ej == bJ)|base.B2i32(A == bJ) != 0 {
		goto aO
	}
	ae = aQ
aP:
	em = m.G1
	if ae != 0 {
		goto aQ
	}
	bL = 1
aR:
	if bL == 0 {
		ai = d
		goto f
	}
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(A == 1) != 0 {
		goto aS
	}
	af = d
aT:
	eq = m.G1
	if eq == 0 {
		goto aU
	}
	ag = ae
aV:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(A == 2) != 0 {
		goto aW
	}
	ah = af
aX:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(A == 3) != 0 {
		goto aY
	}
aZ:
	ex = m.G1
	if ex == 0 {
		goto a0
	}
	ai = ah
f:
	ey = m.G1
	if ey == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eI = m.G1
	if eI == 1 {
		D = aM
		E = q
		F = g
		G = n
		H = z
		I = 2
		goto a
	}
	aR = bO
	goto F
aG:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	d = d5
	bF = d6
	goto aH
c:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = al
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aj
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = ak
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 8
	bO = 0
	goto m
aI:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	A = ed
	goto aJ
aK:
	ac = bF
	goto aL
aM:
	if ac != 0 {
		ad = ac
		goto g
	}
	bG = d & 3
	if bG != 0 {
		ad = bG
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	eg = base.B2i32(bH&31 != 12)
	if bH&31 != 12 {
		ad = eg
		goto g
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aN = eh & -2
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 18073440 {
		ai = d
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aN+52)))
	if bI != 0 {
		aN = bI
		goto a2
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aO = ei & -2
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 18073568 {
		ai = d
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO+52)))
	if aP != 0 {
		aO = aP
		goto a3
	}
	ad = aP
g:
	aQ = ad
	goto aN
aO:
	bK = 1
	m.StepsLeft = b - 1
	ek = Fn8730(m, d, 3569, bK)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == bK {
		aj = d
		ak = aQ
		al = 0
		goto c
	}
	ae = ek
	goto aP
aQ:
	bL = em
	goto aR
aS:
	m.StepsLeft = b - 1
	eo = Fn7535(m, 16897685, 27)
	a = m.M
	b = m.StepsLeft
	bM = 1
	ep = m.G1
	if ep == bM {
		aj = d
		ak = ae
		al = bM
		goto c
	}
	af = eo
	goto aT
aU:
	er = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = er
	goto aV
aW:
	m.StepsLeft = b - 1
	et = Fn3996(m, ag, af)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		aj = af
		ak = ag
		al = 2
		goto c
	}
	ah = et
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn4121(m, ah)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		aj = ah
		ak = ag
		al = 3
		goto c
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	bO = ai
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	am = l + 8
	goto H
I:
	bP = 2
	aS = 0
	eL = m.G1
	if eL == bP {
		goto a4
	}
	h = bP
	ao = am
	ap = aS
	aT = aS
a5:
	eU = m.G1
	if eU == 2 {
		goto a6
	}
	aU = aS
a7:
	e1 = m.G1
	bQ = 0
	if base.B2i32(e1 == bQ)|base.B2i32(aU == bQ) != 0 {
		goto a8
	}
	e = ap
a9:
	e4 = m.G1
	if e4 != 0 {
		goto ba
	}
	aV = base.B2i32(h <= 0)
bb:
	e5 = m.G1
	if e5 == 0 {
		goto bc
	}
bd:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(aU == 1) != 0 {
		goto be
	}
bf:
	e8 = m.G1
	if e8 == 0 {
		goto bg
	}
h:
	e9 = m.G1
	if e9 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fj = m.G1
	if fj == 1 {
		D = am
		E = q
		F = g
		G = n
		H = z
		I = 3
		goto a
	}
	ar = aW
	goto J
a4:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 16
	eP = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(an)))
	eR = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(an)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	h = eT
	ao = eR
	ap = eQ
	aT = eS
	goto a5
n:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = bV
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bT
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bU
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 16
	aW = 0
	goto i
a6:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aU = e0
	goto a7
a8:
	m.StepsLeft = b - 1
	e2 = Fn3062(m, ap, h)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		bT = ap
		bU = aT
		bV = 0
		goto n
	}
	e = e2
	goto a9
ba:
	aV = aT
	goto bb
bc:
	if aV != 0 {
		goto h
	}
	if ao == 0 {
		goto h
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn3066(m, e, 0, h, ao, e)
	a = m.M
	b = m.StepsLeft
	bR = 1
	e7 = m.G1
	if e7 == bR {
		bT = e
		bU = aV
		bV = bR
		goto n
	}
	goto bf
bg:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if bS&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bS&-4161537 | h<<15
	aW = e
	goto i
bh:
	aW = e
	goto i
K:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if fl&1 != 0 {
		goto bi
	}
	fm = *(*int32)(unsafe.Add(a, uint32(q)))
	bW = fm
bj:
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	fo = *(*int32)(unsafe.Add(a, _consts[80]))
	aX = fo
	aY = fn
	goto L
bi:
	bW = q
	goto bj
M:
	as = 0
	fq = m.G1
	if fq == 2 {
		goto bk
	}
	aZ = aX
	at = 3185
	a0 = as
	B = 3609
	a1 = ar
	bX = as
bl:
	fB = m.G1
	if fB == 2 {
		goto bm
	}
	a2 = as
bn:
	fI = m.G1
	if fI == 0 {
		goto bo
	}
	au = aZ
	a4 = a0
	C = bX
bp:
	fK = m.G1
	if au != 0 {
		goto bq
	}
	bY = 1
br:
	a5 = 0
	fL = m.G1
	if base.B2i32(fL == a5)|base.B2i32(a2 == a5) != 0 {
		goto bs
	}
	bZ = a5
bt:
	if bZ != 0 {
		goto bu
	}
	a6 = a4
bv:
	fO = m.G1
	if fO == 0 {
		goto bw
	}
	a7 = au
	a8 = at
bx:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(a2 == 1) != 0 {
		goto by
	}
	b3 = B
bz:
	fS = m.G1
	if fS == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f2 = m.G1
	if f2 == 1 {
		D = ar
		E = aX
		F = aY
		G = n
		H = z
		I = 4
		goto a
	}
	av = b8
	goto N
bk:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 24
	fu = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(r)))
	fw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(r)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aZ = fv
	at = fw
	a0 = fx
	B = fy
	a1 = fz
	bX = fA
	goto bl
p:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = b7
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b4
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = C
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 24
	b8 = 0
	goto o
bm:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	a2 = fH
	goto bn
bo:
	fJ = m.G0
	i = fJ - 32
	m.G0 = i
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aZ
	au = base.B2i32(B == a3)
	a4 = a3
	C = i
	goto bp
bq:
	bY = fK
	goto br
bs:
	bZ = bY
	goto bt
bu:
	b0 = 0
	m.StepsLeft = b - 1
	fM = Fn6412(m, B, a1, b0, -1)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		b4 = au
		b5 = at
		b6 = a4
		b7 = b0
		goto p
	}
	a6 = fM
	goto bv
bw:
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = b1
	a7 = C + 8
	a8 = b1
	goto bx
by:
	m.StepsLeft = b - 1
	fQ = Fn8783(m, 4742, a7, a6, a8)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	fR = m.G1
	if fR == b2 {
		b4 = a7
		b5 = a8
		b6 = a6
		b7 = b2
		goto p
	}
	b3 = fQ
	goto bz
bA:
	m.G0 = C + 32
	b8 = b3
	goto o
O:
	b9 = av + 20
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(av+16))))
	if f4&1 == 0 {
		goto bB
	}
	a9 = b9
bC:
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	f7 = aY&512 | f6&65023
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(f7)
	m.G0 = l + 16
	m.StepsLeft = b
	return av
bB:
	f5 = *(*int32)(unsafe.Add(a, uint32(b9)))
	a9 = f5
	goto bC
}
func Fn6509(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO, aP, aQ, C int32
	var D, T, U, V, W, X, Y, aR, aS, aT, aU, aV, aW, aX, E, aY int32
	var aZ, Z, aa, F, k, p, a0, ab, b, ac, G, q, l, a1, a2, a3 int32
	var a4, r, a5, H, I, ad, ae, h, J, a6, af, K, a7, a8, a9, ba int32
	var bb, ag, bc, bd, ah, ai, be, bf, bg, bh, bi, bj, bk, aj, bl, bm int32
	var ak, bn, s, t, bo, bp, al, u, bq, am, br, bs, an, L, bt, bu int32
	var bv, bw, bx, by, bz, ao, bA, bB, bC, ap, bD, d, bE, bF, aq, bG int32
	var ar, i, v, bH, w, bI, bJ, x, n, o, bK, bL, as, bM, y, bN int32
	var at, bO, au, av, z, A, j, B, aw, bP, ax, N, O, P, Q, R int32
	var bQ, ay, S, bR, az, aA, aB, aC, aD, bS, bT, bU, bV, bW, bX, f int32
	var bY, bZ, b0 int32
	g = 0
	aE = m.G1
	if aE == 2 {
		goto i
	}
	C = l0
	D = l1
	T = g
	U = g
	V = g
	W = g
	X = g
	Y = g
j:
	aR = m.G1
	if aR == 2 {
		goto k
	}
	E = g
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	F = T
	k = X
	p = Y
n:
	a0 = m.G1
	if F != 0 {
		goto o
	}
	ab = 1
p:
	if ab == 0 {
		S = p
		goto b
	}
	b = C
	ac = F
	G = U
	q = V
	l = W
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	r = ac
s:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	h = r
	J = G
u:
	a6 = m.G1
	af = 0
	if base.B2i32(a6 == af)|base.B2i32(E == af) != 0 {
		goto v
	}
	d = J
w:
	bE = m.G1
	if bE == 0 {
		goto x
	}
	i = q
	v = l
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	x = h
	n = d
	o = v
A:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(E == 1) != 0 {
		goto B
	}
	y = x
C:
	bN = m.G1
	if bN == 0 {
		goto D
	}
	au = y
	av = i
E:
	z = au
	A = n
	j = av
	B = o
a:
	if j != 0 {
		goto F
	}
	aw = b + 16
G:
	bP = m.G1
	if bP != 0 {
		goto H
	}
	ax = aw
I:
	N = z
	O = A
	P = j
	Q = B
	R = ax
c:
	bQ = m.G1
	if bQ == 0 {
		goto J
	}
K:
	S = p
b:
	bR = m.G1
	if bR == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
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
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = aJ
	D = aQ
	T = aK
	U = aL
	V = aM
	W = aN
	X = aO
	Y = aP
	goto j
d:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aD
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 32
	m.StepsLeft = c
	return 0
k:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	E = aX
	goto l
m:
	aZ = m.G0
	Z = aZ - 16
	m.G0 = Z
	aa = 0
	F = base.B2i32(C == aa)
	k = Z
	p = aa
	goto n
o:
	ab = a0
	goto p
r:
	if b&3 != 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a2&31 != 28 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if a3 == D {
		S = b
		goto b
	}
e:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	r = base.B2i32(a4&1 == 0)
	goto s
t:
	if r == 0 {
		goto M
	}
	ad = r
	ae = G
N:
	N = ad
	O = ae
	P = q
	Q = l
	R = b + 16
	goto c
O:
	h = H
	J = I
	goto u
M:
	H = b + 96
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		goto O
	}
	ad = H
	ae = I
	goto N
v:
	K = 0
	a7 = m.G1
	if a7 == 2 {
		goto P
	}
	ah = K
	ai = K
Q:
	be = m.G1
	if be == 2 {
		goto R
	}
	aj = K
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
	s = ah
	t = ai
U:
	bo = m.G1
	if bo == 0 {
		goto V
	}
	u = s
W:
	bq = m.G1
	am = 0
	if base.B2i32(bq == am)|base.B2i32(aj == am) != 0 {
		goto X
	}
	an = u
Y:
	L = an
f:
	bt = m.G1
	if bt == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bD = m.G1
	if bD == 1 {
		az = h
		aA = J
		aB = q
		aC = l
		aD = 0
		goto d
	}
	d = ap
	goto w
P:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 8
	bb = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	bd = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = bc
	ai = bd
	goto Q
aa:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = u
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = t
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	ap = 0
	goto g
R:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	aj = bk
	goto S
T:
	bm = m.G0
	ak = bm - 16
	m.G0 = ak
	bn = *(*int32)(unsafe.Add(a, _consts[81]))
	s = bn
	t = ak
	goto U
V:
	if s == 0 {
		goto ab
	}
	bp = *(*int32)(unsafe.Add(a, _consts[82]))
	if bp == 0 {
		L = s
		goto f
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = al
	u = al
	goto W
ab:
	L = 18708096
	goto f
X:
	m.StepsLeft = c - 1
	br = Fn8864(m, u)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto aa
	}
	an = br
	goto Y
Z:
	m.G0 = t + 16
	ap = L
	goto g
x:
	if d == 0 {
		goto h
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bF != 0 {
		goto h
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if aq == 0 {
		N = h
		O = d
		P = aq
		Q = l
		R = b + 16
		goto c
	}
h:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ar = 0
	i = ar
	v = base.B2i32(bG&1 == ar)
	goto y
z:
	if v != 0 {
		z = h
		A = d
		j = i
		B = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = base.B2i32(w == 0)
	if w == 0 {
		z = w
		A = d
		j = i
		B = bI
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	x = w
	n = bJ
	o = k + 12
	goto A
B:
	m.StepsLeft = c - 1
	bL = Fn7463(m, x, n, o)
	a = m.M
	c = m.StepsLeft
	as = 1
	bM = m.G1
	if bM == as {
		az = x
		aA = n
		aB = i
		aC = o
		aD = as
		goto d
	}
	y = bL
	goto C
D:
	at = base.B2i32(y == 0)
	if y == 0 {
		z = at
		A = n
		j = i
		B = o
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	au = at
	av = bO
	goto E
F:
	aw = j
	goto G
H:
	ax = b
	goto I
J:
	ay = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if ay != 0 {
		b = ay
		ac = N
		G = O
		q = P
		l = Q
		goto q
	}
	goto K
L:
	m.G0 = k + 16
	m.StepsLeft = c
	return S
}
func Fn6572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, a5, a6, a7, a8, a9, ar, ba, bb, Z, aa, bc, bd, be, bf, bg int32
	var bh, bi, bj, as, bk, bl, bm, bn, bo, ab, bp, bq, br, n, at, g int32
	var bs, bt, bu, bv, bw, bx, by, i, bz, J, bA, K, h, bB, bC, c int32
	var bD, bE, au, ac, bF, bG, bH, bI, bJ, av, bK, bL, o, aw, bM, bN int32
	var bO, bP, bQ, bR, bS, j, bT, bU, ad, ax, bV, d, ay, bW, az, bX int32
	var aA, bY, bZ, L, b0, b1, b2, aB, b3, ae, b4, b5, N, p, b6, aC int32
	var b7, b8, O, b9, ca, cb, af, aD, cc, cd, ce, q, r, s, cf, cg int32
	var ch, ci, cj, ck, aE, cl, cm, cn, co, cp, cq, t, cr, P, cs, ag int32
	var ct, cu, cv, cw, cx, aF, cy, cz, u, aG, cA, cB, cC, cD, cE, cF int32
	var cG, k, cH, cI, ah, aH, cJ, e, aI, cK, aJ, cL, aK, cM, cN, Q int32
	var cO, cP, cQ, aL, cR, ai, cS, cT, R, v, cU, aM, cV, cW, S, cX int32
	var cY, cZ, aj, aN, c0, c1, c2, w, x, y, c3, c4, c5, c6, c7, c8 int32
	var aO, c9, da, db, aP, dc, dd, T, de, df, dg, aQ, U, z, V, dh int32
	var ak, di, dj, dk, dl, dm, aR, dn, do, A, aS, dp, dq, dr, ds, dt int32
	var du, dv, l, dw, dx, al, aT, dy, f, aU, dz, aV, dA, aW, dB, dC int32
	var W, dD, dE, dF, aX, dG, am, dH, dI, X, B, dJ, aY, dK, dL, Y int32
	var dM, dN, dO, an, aZ, dP, dQ, dR, C, D, E, dS, dT, dU, dV, dW int32
	var dX, a0, dY, dZ, d0, d1, d2, ao, a1, a2, d3, a3, d4, d5, F, G int32
	var H, I, d6, d7, d8, d9, ea, eb, ap, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, a4, en, eo, ep int32
	aq = 0
	a5 = m.G1
	if a5 == 2 {
		goto f
	}
	Z = l0
	aa = l1
g:
	bc = m.G1
	bd = m.G1
	if bd == 2 {
		goto h
	}
	as = 0
i:
	if base.B2i32(bc == 0)|base.B2i32(as == 0) != 0 {
		goto j
	}
k:
	eg = m.G1
	if eg == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 8
	a9 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(ar)))
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	Z = ba
	aa = bb
	goto g
m:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = Z
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = aa
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 8
	m.StepsLeft = b
	return 0
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	as = bj
	goto i
j:
	bk = m.G1
	if bk == 2 {
		goto n
	}
	n = Z
	at = aq
	g = aa
o:
	bs = m.G1
	if bs == 2 {
		goto p
	}
	i = aq
q:
	bz = m.G1
	if bz != 0 {
		goto r
	}
	J = base.B2i32(2 <= uint32(n))
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
	K = n
	h = J
u:
	bB = m.G1
	if bB == 0 {
		goto v
	}
	c = K
w:
	bD = m.G1
	if bD == 0 {
		goto x
	}
y:
	bE = m.G1
	au = 0
	if base.B2i32(bE == au)|base.B2i32(i == au) != 0 {
		goto z
	}
A:
	cp = m.G1
	if cp == 0 {
		goto B
	}
C:
	cq = m.G1
	if cq != 0 {
		goto D
	}
	t = base.B2i32(c&1 == 0)
E:
	cr = m.G1
	if cr == 0 {
		goto F
	}
	P = c
G:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 1) != 0 {
		goto H
	}
I:
	dd = m.G1
	if dd == 0 {
		goto J
	}
	T = P
K:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(i == 2) != 0 {
		goto L
	}
	aQ = h
M:
	U = T
	z = aQ
	V = t
e:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
O:
	d2 = m.G1
	if d2 == 0 {
		goto P
	}
	ao = U
	a1 = z
	a2 = V
Q:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
S:
	d5 = m.G1
	if d5 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(ab)))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	n = bp
	at = br
	g = bq
	goto o
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = I
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = F
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = G
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	ef = m.G1
	if ef == 1 {
		goto m
	}
	goto k
p:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	i = by
	goto q
r:
	J = at
	goto s
t:
	if J != 0 {
		ao = n
		a1 = J
		a2 = g
		goto Q
	}
	K = base.B2i32(n != 1)
	h = 0
	goto u
v:
	if K != 0 {
		U = K
		z = h
		V = g
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	c = bC
	goto w
x:
	switch c {
	case 0:
	default:
		goto C
	case 6:
		U = c
		z = h
		V = g
		goto e
	}
	goto y
z:
	ac = 0
	bF = m.G1
	if bF == 2 {
		goto U
	}
	o = 1
	aw = ac
V:
	bM = m.G1
	if bM == 2 {
		goto W
	}
	j = ac
X:
	bT = m.G1
	if bT != 0 {
		goto Y
	}
	bU = m.G0
	ad = bU - 16
	m.G0 = ad
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ax
	bV = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	d = ad
	ay = base.B2i32(bV == 0)
Z:
	bW = m.G1
	az = 0
	if ay&base.B2i32(bW == az) == az {
		goto aa
	}
	af = o
	aD = d
ab:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(j == 4) != 0 {
		goto ac
	}
ad:
	ce = m.G1
	if ce == 0 {
		goto ae
	}
af:
	co = m.G1
	if co == 1 {
		F = c
		G = h
		H = g
		I = 0
		goto a
	}
	goto A
U:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(av)))
	bL = *(*int32)(unsafe.Add(a, uint32(av)+4))
	o = bK
	aw = bL
	goto V
b:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = s
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = q
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = r
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 8
	goto af
W:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	j = bS
	goto X
Y:
	d = aw
	ay = ac
	goto Z
aa:
	bX = m.G1
	aA = 0
	if base.B2i32(bX == aA)|base.B2i32(j == aA) != 0 {
		goto ag
	}
	L = o
ah:
	b0 = m.G1
	if b0 == 0 {
		goto ai
	}
aj:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(j == 1) != 0 {
		goto ak
	}
	ae = L
al:
	b4 = m.G1
	if b4 == 0 {
		goto am
	}
	N = ae
	p = d
an:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(j == 2) != 0 {
		goto ao
	}
	O = N
ap:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 3) != 0 {
		goto aq
	}
ar:
	cb = m.G1
	if cb == 0 {
		goto as
	}
	af = O
	aD = p
	goto ab
ag:
	m.StepsLeft = b - 1
	bY = Fn6537(m, o)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		q = o
		r = d
		s = 0
		goto b
	}
	L = bY
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	goto aj
ak:
	m.StepsLeft = b - 1
	b2 = Fn6561(m, 16794171)
	a = m.M
	b = m.StepsLeft
	aB = 1
	b3 = m.G1
	if b3 == aB {
		q = L
		r = d
		s = aB
		goto b
	}
	ae = b2
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	b5 = *(*int32)(unsafe.Add(a, _consts[83]))
	N = d + 4
	p = b5
	goto an
ao:
	aC = 2
	m.StepsLeft = b - 1
	b7 = Fn6086(m, aC, N, p)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		q = N
		r = p
		s = aC
		goto b
	}
	O = b7
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4121(m, O)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		q = O
		r = p
		s = 3
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn4130(m, af)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		q = af
		r = aD
		s = 4
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	t = g
	goto E
F:
	if t != 0 {
		T = c
		goto K
	}
	P = c >> 1
	goto G
H:
	ag = 0
	ct = m.G1
	if ct == 2 {
		goto at
	}
	u = P
	aG = ag
au:
	cA = m.G1
	if cA == 2 {
		goto av
	}
	k = ag
aw:
	cH = m.G1
	if cH != 0 {
		goto ax
	}
	cI = m.G0
	ah = cI - 16
	m.G0 = ah
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aH
	cJ = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	e = ah
	aI = base.B2i32(cJ == 0)
ay:
	cK = m.G1
	aJ = 0
	if aI&base.B2i32(cK == aJ) == aJ {
		goto az
	}
	aj = u
	aN = e
aA:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(k == 4) != 0 {
		goto aB
	}
aC:
	c2 = m.G1
	if c2 == 0 {
		goto aD
	}
aE:
	aP = 1
	dc = m.G1
	if dc == aP {
		F = P
		G = h
		H = t
		I = aP
		goto a
	}
	goto I
at:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 8
	cx = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aF)))
	cz = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	u = cy
	aG = cz
	goto au
c:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = y
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = w
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = x
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	goto aE
av:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	k = cG
	goto aw
ax:
	e = aG
	aI = ag
	goto ay
az:
	cL = m.G1
	aK = 0
	if base.B2i32(cL == aK)|base.B2i32(k == aK) != 0 {
		goto aF
	}
	Q = u
aG:
	cO = m.G1
	if cO == 0 {
		goto aH
	}
aI:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(k == 1) != 0 {
		goto aJ
	}
	ai = Q
aK:
	cS = m.G1
	if cS == 0 {
		goto aL
	}
	R = ai
	v = e
aM:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(k == 2) != 0 {
		goto aN
	}
	S = R
aO:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(k == 3) != 0 {
		goto aP
	}
aQ:
	cZ = m.G1
	if cZ == 0 {
		goto aR
	}
	aj = S
	aN = v
	goto aA
aF:
	m.StepsLeft = b - 1
	cM = Fn6537(m, u)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		w = u
		x = e
		y = 0
		goto c
	}
	Q = cM
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	goto aI
aJ:
	m.StepsLeft = b - 1
	cQ = Fn6561(m, 16794171)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cR = m.G1
	if cR == aL {
		w = Q
		x = e
		y = aL
		goto c
	}
	ai = cQ
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	cT = *(*int32)(unsafe.Add(a, _consts[83]))
	R = e + 4
	v = cT
	goto aM
aN:
	aM = 2
	m.StepsLeft = b - 1
	cV = Fn6086(m, aM, R, v)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		w = R
		x = v
		y = aM
		goto c
	}
	S = cV
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4121(m, S)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		w = S
		x = v
		y = 3
		goto c
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	Fn4130(m, aj)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		w = aj
		x = aN
		y = 4
		goto c
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	df = Fn5900(m, T)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		F = T
		G = h
		H = t
		I = 2
		goto a
	}
	aQ = df
	goto M
N:
	ak = 0
	di = m.G1
	if di == 2 {
		goto aS
	}
	A = z
	aS = ak
aT:
	dp = m.G1
	if dp == 2 {
		goto aU
	}
	l = ak
aV:
	dw = m.G1
	if dw != 0 {
		goto aW
	}
	dx = m.G0
	al = dx - 16
	m.G0 = al
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aT
	dy = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	f = al
	aU = base.B2i32(dy == 0)
aX:
	dz = m.G1
	aV = 0
	if aU&base.B2i32(dz == aV) == aV {
		goto aY
	}
	an = A
	aZ = f
aZ:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(l == 4) != 0 {
		goto a0
	}
a1:
	dR = m.G1
	if dR == 0 {
		goto a2
	}
a3:
	d1 = m.G1
	if d1 == 1 {
		F = U
		G = z
		H = V
		I = 3
		goto a
	}
	goto O
aS:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 8
	dm = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(aR)))
	do = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	A = dn
	aS = do
	goto aT
d:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = E
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = C
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = D
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 8
	goto a3
aU:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	l = dv
	goto aV
aW:
	f = aS
	aU = ak
	goto aX
aY:
	dA = m.G1
	aW = 0
	if base.B2i32(dA == aW)|base.B2i32(l == aW) != 0 {
		goto a4
	}
	W = A
a5:
	dD = m.G1
	if dD == 0 {
		goto a6
	}
a7:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(l == 1) != 0 {
		goto a8
	}
	am = W
a9:
	dH = m.G1
	if dH == 0 {
		goto ba
	}
	X = am
	B = f
bb:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(l == 2) != 0 {
		goto bc
	}
	Y = X
bd:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(l == 3) != 0 {
		goto be
	}
bf:
	dO = m.G1
	if dO == 0 {
		goto bg
	}
	an = Y
	aZ = B
	goto aZ
a4:
	m.StepsLeft = b - 1
	dB = Fn6537(m, A)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		C = A
		D = f
		E = 0
		goto d
	}
	W = dB
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = W
	goto a7
a8:
	m.StepsLeft = b - 1
	dF = Fn6561(m, 16794171)
	a = m.M
	b = m.StepsLeft
	aX = 1
	dG = m.G1
	if dG == aX {
		C = W
		D = f
		E = aX
		goto d
	}
	am = dF
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am
	dI = *(*int32)(unsafe.Add(a, _consts[83]))
	X = f + 4
	B = dI
	goto bb
bc:
	aY = 2
	m.StepsLeft = b - 1
	dK = Fn6086(m, aY, X, B)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		C = X
		D = B
		E = aY
		goto d
	}
	Y = dK
	goto bd
be:
	m.StepsLeft = b - 1
	Fn4121(m, Y)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		C = Y
		D = B
		E = 3
		goto d
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.StepsLeft = b - 1
	Fn4130(m, an)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		C = an
		D = aZ
		E = 4
		goto d
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	a3 = 1
	m.StepsLeft = b - 1
	Fn8600(m, ao, 0, a3)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == a3 {
		F = ao
		G = a1
		H = a2
		I = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6646(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, L, N, O, P, Q, i, R, S, T, p, q, r, U, V, W int32
	var X, Y, Z, aa, s, ab, ac, t, ad, j, e, d, ae, u, v, af int32
	var ag, ah, w, x, ai, aj, y, k, z, l, f, ak, A, B, al, am int32
	var an, ao, ap, C, aq, ar, D, E, as, at, au, av, aw, ax, ay, F int32
	var az, aA, aB, g, n, aC, G, aD, aE, H, aF, aG, aH, aI, aJ, aK int32
	var aL, I, aM, aN, aO, J, aP, K, aQ, h, aR, aS, aT, aU, aV, aW int32
	var aX, aY, o, aZ, a0, a1 int32
	c = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	p = c
	q = c
	r = c
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	s = c
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	j = p
	e = q
	d = r
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	l = j
	f = e
j:
	ak = m.G1
	A = 0
	if base.B2i32(ak == A)|base.B2i32(s == A) != 0 {
		goto k
	}
	K = l
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
n:
	h = f
a:
	aR = m.G1
	if aR == 0 {
		goto o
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
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = T
	q = R
	r = S
	goto d
p:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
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
	s = aa
	goto f
g:
	ac = m.G0
	t = ac - 16
	m.G0 = t
	ad = *(*int32)(unsafe.Add(a, _consts[55]))
	j = ad
	e = 18720512
	d = t
	goto h
i:
	if j != 0 {
		h = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(u+28)))
	af = *(*int32)(unsafe.Add(a, uint32(v+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(v+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+32)))
	if af == ah {
		h = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[55]))
	if w != 0 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	ai = *(*int32)(unsafe.Add(a, uint32(x+28)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	y = aj
r:
	k = y + 304
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z != 0 {
		h = k
		goto a
	}
	l = z
	f = k
	goto j
q:
	y = w
	goto r
k:
	B = 0
	al = m.G1
	if al == 2 {
		goto s
	}
	D = B
	E = c
t:
	as = m.G1
	if as == 2 {
		goto u
	}
	F = B
v:
	az = m.G1
	if az == 0 {
		goto w
	}
	g = D
	n = E
x:
	aC = m.G1
	G = 0
	if base.B2i32(aC == G)|base.B2i32(F == G) != 0 {
		goto y
	}
	H = g
z:
	aF = m.G1
	if aF == 0 {
		J = H
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aP = m.G1
	if aP == 1 {
		goto p
	}
	K = J
	goto l
s:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 8
	ap = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = aq
	E = ar
	goto t
A:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	J = 0
	goto b
u:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	F = ay
	goto v
w:
	aA = *(*int32)(unsafe.Add(a, _consts[84]))
	aB = *(*int32)(unsafe.Add(a, _consts[85]))
	g = aB
	n = aA
	goto x
y:
	m.StepsLeft = b - 1
	aD = Fn5089(m, g, 131074, n, 16940490)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto A
	}
	H = aD
	goto z
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	goto n
o:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aS
}
func Fn6973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bf, bg, bh, bi, bj, e, bk, bl, bm, bn, bo, bp, bq, j, w int32
	var k, N, an, ao, ap, br, bs, bt, bu, bv, bw, bx, f, by, bz, O int32
	var bA, aq, x, l, P, bB, ar, Q, bC, bD, bE, bF, bG, n, bH, bI int32
	var bJ, bK, bL, bM, R, y, z, A, as, at, bN, bO, bP, bQ, bR, bS int32
	var bT, S, bU, bV, T, au, bW, bX, bY, B, C, U, bZ, av, aw, b0 int32
	var b1, d, b2, b3, ax, D, E, V, b4, ay, az, aA, b5, aB, aC, aD int32
	var aE, b6, aF, b7, b8, aG, aH, aI, aJ, b9, ca, cb, cc, cd, ce, o int32
	var cf, cg, ch, aK, ci, g, cj, aL, ck, aM, cl, F, cm, cn, co, cp int32
	var cq, W, cr, cs, ct, G, X, aN, cu, cv, cw, cx, cy, cz, cA, aO int32
	var cB, cC, Y, cD, aP, aQ, cE, cF, aR, cG, cH, cI, cJ, cK, cL, cM int32
	var Z, cN, cO, cP, aS, aT, cQ, aU, c, cR, cS, cT, aa, cU, ab, cV int32
	var aV, cW, cX, aW, cY, u, p, cZ, aX, c0, c1, c2, c3, c4, aY, c5 int32
	var c6, H, aZ, c7, ac, c8, c9, da, db, dc, dd, de, df, a0, dg, dh int32
	var ad, di, a1, dj, dk, ae, dl, dm, dn, do, dp, dq, a2, dr, ds, dt int32
	var a3, du, I, dv, dw, dx, af, dy, ag, dz, dA, dB, dC, dD, ah, dE int32
	var dF, dG, h, a4, a5, dH, dI, dJ, dK, dL, dM, dN, ai, dO, dP, a6 int32
	var aj, J, dQ, dR, K, dS, a7, dT, dU, ak, dV, dW, L, dX, a8, dY int32
	var dZ, al, d0, a9, ba, bb, bc, d1, d2, d3, d4, d5, d6, am, d7, d8 int32
	var d9, ea, eb, bd, be, ec, q, r, s, t, ed, ee, ef, eg, eh, ei int32
	var i, ej, ek, el int32
	v = 0
	bf = m.G1
	if bf == 2 {
		goto k
	}
	j = l0
	w = l1
	k = l2
	N = l3
	an = v
	ao = v
	ap = v
l:
	br = m.G1
	if br == 2 {
		goto m
	}
	f = v
n:
	by = m.G1
	if by == 0 {
		goto o
	}
	x = an
	l = ao
	P = ap
p:
	bB = m.G1
	ar = 0
	if base.B2i32(bB == ar)|base.B2i32(f == ar) != 0 {
		goto q
	}
	g = x
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
t:
	ck = m.G1
	if j != 0 {
		goto u
	}
	aM = 1
v:
	if aM != 0 {
		goto w
	}
	c = j
x:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	aa = k
z:
	cU = m.G1
	if cU != 0 {
		goto A
	}
	ab = base.B2i32(aa == 0)
B:
	cV = m.G1
	if cV == 0 {
		goto C
	}
	u = ab
	p = g
D:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	I = c
F:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
	af = I
H:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
J:
	eb = m.G1
	if eb != 0 {
		goto K
	}
	bd = 2
L:
	be = bd
M:
	ec = m.G1
	if ec == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 28
	bj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = bk
	w = bq
	k = bl
	N = bm
	an = bn
	ao = bo
	ap = bp
	goto l
a:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = t
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = P
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 28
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
	O = bz - 96
	m.G0 = O
	bA = *(*int32)(unsafe.Add(a, _consts[86]))
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(O))) = aq
	x = bA
	l = O
	P = aq
	goto p
q:
	Q = 0
	bC = m.G1
	if bC == 2 {
		goto O
	}
	R = P
	y = x
	z = 6
	A = 424
	as = Q
	at = Q
P:
	bN = m.G1
	if bN == 2 {
		goto Q
	}
	S = Q
R:
	bU = m.G1
	if bU == 0 {
		goto S
	}
	B = R
	C = as
	U = at
T:
	bZ = m.G1
	av = 0
	if base.B2i32(bZ == av)|base.B2i32(S == av) != 0 {
		goto U
	}
	d = B
V:
	b2 = m.G1
	b3 = m.G1
	if b3 != 0 {
		goto W
	}
	ax = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if d&3 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&31 != 26 {
		goto b
	}
	if D&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D & -131078
	az = D
	aA = ax
X:
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	aB = az
	aC = aA
	aD = base.B2i32(b5&64 == 0)
Y:
	if aD != 0 {
		goto Z
	}
	aE = 1
aa:
	if aE != 0 {
		goto ab
	}
ac:
	b8 = m.G1
	if b8 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ci = m.G1
	if ci == 1 {
		q = j
		r = k
		s = x
		t = 0
		goto a
	}
	g = aK
	goto r
O:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	bI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	R = bH
	y = bM
	z = bI
	A = bJ
	as = bK
	at = bL
	goto P
d:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aJ
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = U
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 24
	aK = 0
	goto c
Q:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	S = bT
	goto R
S:
	bV = m.G0
	T = bV - 16
	m.G0 = T
	au = 12
	bW = *(*int32)(unsafe.Add(a, uint32(R+28)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+au)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+328)))
	B = bY
	C = T
	U = T + au
	goto T
U:
	aw = 1
	m.StepsLeft = b - 1
	b0 = Fn4459(m, B, y, z, aw, A, U)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == aw {
		aG = B
		aH = z
		aI = A
		aJ = 0
		goto d
	}
	d = b0
	goto V
W:
	aB = z
	aC = A
	aD = y
	goto Y
b:
	E = int32(uint32(ax-12) >> 2)
	V = 127
	b4 = base.B2i32(uint32(E) < uint32(V))
	if uint32(E) < uint32(V) {
		goto ae
	}
	ay = V
af:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ay<<19 | 1610612736
	az = b4
	aA = E
	goto X
ae:
	ay = E
	goto af
Z:
	aE = b2
	goto aa
ab:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(S == 1) != 0 {
		goto ag
	}
ah:
	goto ac
ag:
	m.StepsLeft = b - 1
	Fn4460(m, d)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b7 = m.G1
	if b7 == aF {
		aG = d
		aH = aB
		aI = aC
		aJ = aF
		goto d
	}
	goto ah
ad:
	m.G0 = C + 16
	aK = d
	goto c
s:
	aL = 0
	base.MemoryFill(m, g+12, aL, int32(408))
	base.MemoryFill(m, l, aL, int32(90))
	goto t
u:
	aM = ck
	goto v
w:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 1) != 0 {
		goto ai
	}
	aU = j
aj:
	c = aU
	goto x
ai:
	F = 0
	cm = m.G1
	if cm == 2 {
		goto ak
	}
	G = F
	X = F
	aN = F
al:
	cu = m.G1
	if cu == 2 {
		goto am
	}
	aO = F
an:
	cB = m.G1
	if cB == 0 {
		goto ao
	}
	Y = aN
ap:
	cD = m.G1
	aP = 0
	if base.B2i32(cD == aP)|base.B2i32(aO == aP) != 0 {
		goto aq
	}
	aR = G
ar:
	cG = m.G1
	if cG == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = 1
	cQ = m.G1
	if cQ == aT {
		q = j
		r = k
		s = g
		t = aT
		goto a
	}
	aU = aS
	goto aj
ak:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 12
	cq = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	cs = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(W)+8))
	G = cr
	X = cs
	aN = ct
	goto al
at:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aQ
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = G
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	aS = 0
	goto e
am:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aO = cA
	goto an
ao:
	cC = *(*int32)(unsafe.Add(a, _consts[16]))
	Y = cC
	goto ap
aq:
	aQ = 0
	m.StepsLeft = b - 1
	cE = Fn7551(m, Y, G, X, aQ)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto at
	}
	aR = cE
	goto ar
as:
	aS = aR
	goto e
y:
	m.StepsLeft = b - 1
	cS = Fn6968(m, g, c, w, l, k, N)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		q = c
		r = k
		s = g
		t = 2
		goto a
	}
	aa = cS
	goto z
A:
	ab = aa
	goto B
C:
	if ab != 0 {
		be = g
		goto M
	}
	aV = c + 16
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cW&32 != 0 {
		goto au
	}
	aW = aV
av:
	cY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	u = cY
	p = aW
	goto D
au:
	cX = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cX
	goto av
E:
	aX = 0
	c0 = m.G1
	if c0 == 2 {
		goto aw
	}
	H = c
	aZ = aX
ax:
	c7 = m.G1
	if c7 != 0 {
		goto ay
	}
	ac = 0
az:
	c8 = m.G1
	c9 = m.G1
	if c9 == 2 {
		goto aA
	}
	a0 = aX
aB:
	if base.B2i32(c8 == 0)|base.B2i32(a0 == 0) != 0 {
		goto aC
	}
	ad = H
aD:
	di = m.G1
	if di == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	du = m.G1
	if du == 1 {
		q = c
		r = u
		s = p
		t = 3
		goto a
	}
	I = a3
	goto F
aF:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = H
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ac
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	a3 = 0
	goto f
aw:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	H = c5
	aZ = c6
	goto ax
ay:
	ac = aZ
	goto az
aA:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	a0 = df
	goto aB
aC:
	m.StepsLeft = b - 1
	dg = Fn3567(m, H)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aF
	}
	ad = dg
	goto aD
aE:
	if ad < 0 {
		ae = ac
		goto g
	}
	a1 = ad & 16777215
	dj = *(*int32)(unsafe.Add(a, _consts[43]))
	if dj <= a1 {
		ae = 0
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(a1<<4)+uint32(_consts[44])))
	ae = dk
g:
	a3 = ae
	goto f
G:
	m.StepsLeft = b - 1
	dw = Fn6965(m, p, u, I, w, l)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		q = I
		r = u
		s = p
		t = 4
		goto a
	}
	af = dw
	goto H
I:
	ag = 0
	dz = m.G1
	if dz == 2 {
		goto aG
	}
	h = af
	a4 = ag
	a5 = ag
aH:
	dH = m.G1
	if dH == 2 {
		goto aI
	}
	ai = ag
aJ:
	dO = m.G1
	if dO == 0 {
		goto aK
	}
	aj = a4
	J = a5
aL:
	dQ = m.G1
	if dQ == 0 {
		goto aM
	}
	K = aj
aN:
	dS = m.G1
	a7 = 0
	if base.B2i32(dS == a7)|base.B2i32(ai == a7) != 0 {
		goto aO
	}
	ak = K
aP:
	dV = m.G1
	if dV == 0 {
		goto aQ
	}
	L = h
aR:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(ai == 1) != 0 {
		goto aS
	}
aT:
	dZ = m.G1
	if dZ == 0 {
		goto aU
	}
	al = L
h:
	d0 = m.G1
	if d0 == 0 {
		goto aV
	}
i:
	ea = m.G1
	if ea == 1 {
		q = af
		r = u
		s = p
		t = 5
		goto a
	}
	goto J
aG:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(ah)))
	dF = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = dE
	a4 = dG
	a5 = dF
	goto aH
j:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bc
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ba
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = J
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	goto i
aI:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	ai = dN
	goto aJ
aK:
	dP = m.G0
	a6 = dP - 16
	m.G0 = a6
	aj = base.B2i32(h == 2)
	J = a6
	goto aL
aM:
	if aj != 0 {
		al = h
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, _consts[88]))
	K = dR
	goto aN
aO:
	m.StepsLeft = b - 1
	dT = Fn6074(m, h, K)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		ba = h
		bb = K
		bc = 0
		goto j
	}
	ak = dT
	goto aP
aQ:
	if ak != 0 {
		al = h
		goto h
	}
	dW = *(*int32)(unsafe.Add(a, _consts[2]))
	L = dW
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn3992(m, L, 16985932, 0)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dY = m.G1
	if dY == a8 {
		ba = L
		bb = ak
		bc = a8
		goto j
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(a9+76))) = al
	m.G0 = J + 16
	goto i
K:
	bd = p
	goto L
N:
	m.G0 = l + 96
	m.StepsLeft = b
	return be
}
func Fn7024(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, av, aw, ax, ay, az, g, aA, aB, aC, aD, aE, b, p, D, Z int32
	var h, aF, aG, aH, aI, aJ, aK, aL, i, aM, aN, aa, j, aO, ab, aP int32
	var aQ, d, aR, aS, f, aT, E, aU, F, q, aV, ac, G, aW, ad, H int32
	var aX, aY, aZ, ae, af, I, ag, J, ah, ai, r, K, L, a0, N, a1 int32
	var a2, a3, a4, a5, O, a6, a7, a8, k, aj, ak, a9, ba, bb, bc, bd int32
	var be, bf, al, bg, am, bh, s, t, bi, an, P, bj, bk, e, bl, Q int32
	var ao, bm, ap, aq, bn, bo, bp, bq, br, bs, R, bt, bu, bv, ar, as int32
	var bw, at, u, v, l, bx, au, S, T, U, by, bz, w, bA, bB, bC int32
	var V, x, W, X, bD, bE, Y, bF, bG, bH, y, z, A, B, C, bI int32
	var bJ, bK, bL, bM, bN, n, bO, bP, bQ int32
	o = 0
	av = m.G1
	if av == 2 {
		goto e
	}
	b = l0
	p = l1
	D = o
	Z = o
	h = o
f:
	aF = m.G1
	if aF == 2 {
		goto g
	}
	i = o
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	j = Z
j:
	aO = m.G1
	ab = 0
	if base.B2i32(aO == ab)|base.B2i32(i == ab) != 0 {
		goto k
	}
	d = p
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	f = D
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	F = f
	q = h
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	r = b
	K = d
	L = F
r:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	at = L
t:
	u = r
	v = K
	l = at
b:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	au = u
	S = v
	T = l
	U = q
v:
	by = m.G1
	if by == 0 {
		goto w
	}
	w = au
x:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	bC = m.G1
	if bC == 0 {
		goto A
	}
	V = w
	x = S
	W = T
	X = U
c:
	bD = m.G1
	if bD == 0 {
		goto B
	}
	Y = V
C:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
E:
	bH = m.G1
	if bH == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = aA
	p = aE
	D = aB
	Z = aC
	h = aD
	goto f
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = C
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = B
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	m.StepsLeft = c
	return 0
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	i = aL
	goto h
i:
	aN = m.G0
	aa = aN - 16
	m.G0 = aa
	j = aa
	goto j
k:
	m.StepsLeft = c - 1
	aP = Fn6943(m, b, p)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		y = b
		z = p
		A = D
		B = h
		C = 0
		goto a
	}
	d = aP
	goto l
m:
	aS = *(*int32)(unsafe.Add(a, uint32(b+16)))
	f = base.B2i32(aS == 0)
	goto n
o:
	if f != 0 {
		au = b
		S = d
		T = f
		U = h
		goto v
	}
	if d < 0 {
		V = b
		x = d
		W = f
		X = h
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if E <= d {
		V = b
		x = d
		W = f
		X = E
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	F = aU & 32
	q = E
	goto p
q:
	if F == 0 {
		goto G
	}
	H = 2
	aX = *(*int32)(unsafe.Add(a, uint32(b+44)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+d<<(uint(H)%32))))
	if aY < 0 {
		u = b
		v = d
		l = H
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+48)))
	ae = H
	af = aZ
H:
	I = *(*int32)(unsafe.Add(a, uint32(af+d<<2)))
	ag = 0
	J = base.B2i32(I+1073741824 < ag)
	if J == ag {
		goto I
	}
	r = I
	K = J
	L = ae
	goto r
G:
	ac = 2
	G = b + 36
	aW = *(*int32)(unsafe.Add(a, uint32(G+d<<(uint(ac)%32))))
	if aW < 0 {
		u = G
		v = d
		l = ac
		goto b
	}
	ad = q << 2
	ae = ad
	af = ad + G
	goto H
I:
	ah = 1
	ai = I << (uint(ah) % 32)
	u = ai
	v = J
	l = ai | ah
	goto b
s:
	N = 0
	a1 = m.G1
	if a1 == 2 {
		goto J
	}
	k = r
	aj = N
	ak = N
K:
	a9 = m.G1
	if a9 == 2 {
		goto L
	}
	al = N
M:
	bg = m.G1
	if bg == 0 {
		goto N
	}
	s = aj
	t = ak
O:
	bi = m.G1
	an = 0
	if base.B2i32(bi == an)|base.B2i32(al == an) != 0 {
		goto P
	}
	e = s
Q:
	bl = m.G1
	if bl == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = 1
	bw = m.G1
	if bw == as {
		y = r
		z = K
		A = L
		B = q
		C = as
		goto a
	}
	at = ar
	goto t
J:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	k = a6
	aj = a7
	ak = a8
	goto K
S:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(R))) = k
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = t
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	ar = 0
	goto d
L:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	al = bf
	goto M
N:
	am = k >> 31
	bh = *(*int32)(unsafe.Add(a, _consts[22]))
	s = bh
	t = am ^ k - am
	goto O
P:
	P = 1
	m.StepsLeft = c - 1
	bj = Fn3251(m, s, P, P)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == P {
		goto S
	}
	e = bj
	goto Q
R:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto T
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = t
	ap = Q
	aq = 1
U:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aq
	if k < 0 {
		goto V
	}
W:
	ar = e
	goto d
T:
	ao = Q&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	ap = ao
	aq = t
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = ap & -8193
	goto W
u:
	m.G0 = j + 16
	m.StepsLeft = c
	return l
w:
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	w = bz
	goto x
y:
	m.StepsLeft = c - 1
	Fn3992(m, w, 16909890, 0)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		y = w
		z = S
		A = T
		B = U
		C = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	bE = *(*int32)(unsafe.Add(a, _consts[89]))
	Y = bE
	goto C
D:
	m.StepsLeft = c - 1
	Fn3992(m, Y, 16809889, j)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		y = Y
		z = x
		A = W
		B = X
		C = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7025(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aq, ar, as, at, au, i, av, aw, ax, ay, az, b, v, C, W int32
	var f, aA, aB, aC, aD, aE, aF, aG, g, aH, aI, X, j, aJ, Y, aK int32
	var aL, d, aM, aN, h, aO, aP, aQ, aR, Z, aa, aS, k, l, aT, aU int32
	var aV, ab, aW, D, aX, E, ac, F, ad, ae, w, G, aY, H, aZ, a0 int32
	var a1, a2, a3, I, a4, a5, a6, n, af, ag, a7, a8, a9, ba, bb, bc int32
	var bd, ah, be, ai, bf, x, y, bg, aj, J, bh, bi, e, bj, K, ak int32
	var bk, al, am, bl, bm, bn, bo, bp, bq, L, br, bs, bt, an, bu, ao int32
	var N, O, z, bv, ap, P, Q, R, bw, bx, A, by, bz, bA, S, B int32
	var T, U, bB, bC, V, bD, bE, bF, o, p, q, r, s, bG, bH, bI int32
	var bJ, bK, bL, t, bM, bN, bO int32
	u = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	b = l0
	v = l1
	C = u
	W = u
	f = u
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	g = u
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	j = W
j:
	aJ = m.G1
	Y = 0
	if base.B2i32(aJ == Y)|base.B2i32(g == Y) != 0 {
		goto k
	}
	d = v
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	h = C
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	k = h
	l = f
p:
	aT = m.G1
	if l&base.B2i32(aT == 0) != 0 {
		N = b
		O = d
		z = k
		goto b
	}
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	D = b
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	w = D
	G = d
t:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	ao = k
v:
	N = w
	O = G
	z = ao
b:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	ap = N
	P = O
	Q = z
	R = l
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	A = ap
z:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	bA = m.G1
	if bA == 0 {
		goto C
	}
	S = A
	B = P
	T = Q
	U = R
c:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	V = S
E:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	bF = m.G1
	if bF == 0 {
		goto H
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
	i = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = av
	v = az
	C = aw
	W = ax
	f = ay
	goto f
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = s
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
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
	g = aG
	goto h
i:
	aI = m.G0
	X = aI - 16
	m.G0 = X
	j = X
	goto j
k:
	m.StepsLeft = c - 1
	aK = Fn6943(m, b, v)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		o = b
		p = v
		q = C
		r = f
		s = 0
		goto a
	}
	d = aK
	goto l
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b+16)))
	h = base.B2i32(aN == 0)
	goto n
o:
	if h != 0 {
		ap = b
		P = d
		Q = h
		R = f
		goto x
	}
	if d < 0 {
		S = b
		B = d
		T = h
		U = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aP <= d {
		S = b
		B = d
		T = h
		U = f
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aQ&32 != 0 {
		goto I
	}
	Z = b + 36
J:
	aa = 2
	aS = *(*int32)(unsafe.Add(a, uint32(Z+d<<(uint(aa)%32))))
	k = aa
	l = base.B2i32(aS < 0)
	goto p
I:
	aR = *(*int32)(unsafe.Add(a, uint32(b+44)))
	Z = aR
	goto J
q:
	m.StepsLeft = c - 1
	aV = Fn7046(m, b)
	a = m.M
	c = m.StepsLeft
	ab = 1
	aW = m.G1
	if aW == ab {
		o = b
		p = d
		q = k
		r = l
		s = ab
		goto a
	}
	D = aV
	goto r
s:
	E = *(*int32)(unsafe.Add(a, uint32(d<<3+D)))
	ac = 0
	F = base.B2i32(E+1073741824 < ac)
	if F != ac {
		w = E
		G = F
		goto t
	}
	ad = 1
	ae = E << (uint(ad) % 32)
	N = ae
	O = F
	z = ae | ad
	goto b
u:
	H = 0
	aZ = m.G1
	if aZ == 2 {
		goto K
	}
	n = w
	af = H
	ag = H
L:
	a7 = m.G1
	if a7 == 2 {
		goto M
	}
	ah = H
N:
	be = m.G1
	if be == 0 {
		goto O
	}
	x = af
	y = ag
P:
	bg = m.G1
	aj = 0
	if base.B2i32(bg == aj)|base.B2i32(ah == aj) != 0 {
		goto Q
	}
	e = x
R:
	bj = m.G1
	if bj == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		o = w
		p = G
		q = k
		r = l
		s = 2
		goto a
	}
	ao = an
	goto v
K:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	n = a4
	af = a5
	ag = a6
	goto L
T:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	an = 0
	goto d
M:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ah = bd
	goto N
O:
	ai = n >> 31
	bf = *(*int32)(unsafe.Add(a, _consts[22]))
	x = bf
	y = ai ^ n - ai
	goto P
Q:
	J = 1
	m.StepsLeft = c - 1
	bh = Fn3251(m, x, J, J)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == J {
		goto T
	}
	e = bh
	goto R
S:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K&16384 != 0 {
		goto U
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = y
	al = K
	am = 1
V:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = am
	if n < 0 {
		goto W
	}
X:
	an = e
	goto d
U:
	ak = K&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	al = ak
	am = y
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = al & -8193
	goto X
w:
	m.G0 = j + 16
	m.StepsLeft = c
	return z
y:
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	A = bx
	goto z
A:
	m.StepsLeft = c - 1
	Fn3992(m, A, 16909890, 0)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		o = A
		p = P
		q = Q
		r = R
		s = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	bC = *(*int32)(unsafe.Add(a, _consts[89]))
	V = bC
	goto E
F:
	m.StepsLeft = c - 1
	Fn3992(m, V, 16809889, j)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		o = V
		p = B
		q = T
		r = U
		s = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7026(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aq, ar, as, at, au, i, av, aw, ax, ay, az, b, v, C, W int32
	var f, aA, aB, aC, aD, aE, aF, aG, g, aH, aI, X, j, aJ, Y, aK int32
	var aL, d, aM, aN, h, aO, aP, aQ, aR, Z, aa, aS, k, l, aT, aU int32
	var aV, ab, aW, D, aX, E, ac, F, ad, ae, w, G, aY, H, aZ, a0 int32
	var a1, a2, a3, I, a4, a5, a6, n, af, ag, a7, a8, a9, ba, bb, bc int32
	var bd, ah, be, ai, bf, x, y, bg, aj, J, bh, bi, e, bj, K, ak int32
	var bk, al, am, bl, bm, bn, bo, bp, bq, L, br, bs, bt, an, bu, ao int32
	var N, O, z, bv, ap, P, Q, R, bw, bx, A, by, bz, bA, S, B int32
	var T, U, bB, bC, V, bD, bE, bF, o, p, q, r, s, bG, bH, bI int32
	var bJ, bK, bL, t, bM, bN, bO int32
	u = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	b = l0
	v = l1
	C = u
	W = u
	f = u
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	g = u
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	j = W
j:
	aJ = m.G1
	Y = 0
	if base.B2i32(aJ == Y)|base.B2i32(g == Y) != 0 {
		goto k
	}
	d = v
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	h = C
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	k = h
	l = f
p:
	aT = m.G1
	if l&base.B2i32(aT == 0) != 0 {
		N = b
		O = d
		z = k
		goto b
	}
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	D = b
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	w = D
	G = d
t:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	ao = k
v:
	N = w
	O = G
	z = ao
b:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	ap = N
	P = O
	Q = z
	R = l
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	A = ap
z:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	bA = m.G1
	if bA == 0 {
		goto C
	}
	S = A
	B = P
	T = Q
	U = R
c:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	V = S
E:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	bF = m.G1
	if bF == 0 {
		goto H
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
	i = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = av
	v = az
	C = aw
	W = ax
	f = ay
	goto f
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = s
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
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
	g = aG
	goto h
i:
	aI = m.G0
	X = aI - 16
	m.G0 = X
	j = X
	goto j
k:
	m.StepsLeft = c - 1
	aK = Fn6943(m, b, v)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		o = b
		p = v
		q = C
		r = f
		s = 0
		goto a
	}
	d = aK
	goto l
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b+16)))
	h = base.B2i32(aN == 0)
	goto n
o:
	if h != 0 {
		ap = b
		P = d
		Q = h
		R = f
		goto x
	}
	if d < 0 {
		S = b
		B = d
		T = h
		U = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aP <= d {
		S = b
		B = d
		T = h
		U = f
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aQ&32 != 0 {
		goto I
	}
	Z = b + 36
J:
	aa = 2
	aS = *(*int32)(unsafe.Add(a, uint32(Z+d<<(uint(aa)%32))))
	k = aa
	l = base.B2i32(aS < 0)
	goto p
I:
	aR = *(*int32)(unsafe.Add(a, uint32(b+44)))
	Z = aR
	goto J
q:
	m.StepsLeft = c - 1
	aV = Fn7046(m, b)
	a = m.M
	c = m.StepsLeft
	ab = 1
	aW = m.G1
	if aW == ab {
		o = b
		p = d
		q = k
		r = l
		s = ab
		goto a
	}
	D = aV
	goto r
s:
	E = *(*int32)(unsafe.Add(a, uint32(d<<3+D+4)))
	ac = 0
	F = base.B2i32(E+1073741824 < ac)
	if F != ac {
		w = E
		G = F
		goto t
	}
	ad = 1
	ae = E << (uint(ad) % 32)
	N = ae
	O = F
	z = ae | ad
	goto b
u:
	H = 0
	aZ = m.G1
	if aZ == 2 {
		goto K
	}
	n = w
	af = H
	ag = H
L:
	a7 = m.G1
	if a7 == 2 {
		goto M
	}
	ah = H
N:
	be = m.G1
	if be == 0 {
		goto O
	}
	x = af
	y = ag
P:
	bg = m.G1
	aj = 0
	if base.B2i32(bg == aj)|base.B2i32(ah == aj) != 0 {
		goto Q
	}
	e = x
R:
	bj = m.G1
	if bj == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		o = w
		p = G
		q = k
		r = l
		s = 2
		goto a
	}
	ao = an
	goto v
K:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	n = a4
	af = a5
	ag = a6
	goto L
T:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	an = 0
	goto d
M:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ah = bd
	goto N
O:
	ai = n >> 31
	bf = *(*int32)(unsafe.Add(a, _consts[22]))
	x = bf
	y = ai ^ n - ai
	goto P
Q:
	J = 1
	m.StepsLeft = c - 1
	bh = Fn3251(m, x, J, J)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == J {
		goto T
	}
	e = bh
	goto R
S:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K&16384 != 0 {
		goto U
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = y
	al = K
	am = 1
V:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = am
	if n < 0 {
		goto W
	}
X:
	an = e
	goto d
U:
	ak = K&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	al = ak
	am = y
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = al & -8193
	goto X
w:
	m.G0 = j + 16
	m.StepsLeft = c
	return z
y:
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	A = bx
	goto z
A:
	m.StepsLeft = c - 1
	Fn3992(m, A, 16909890, 0)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		o = A
		p = P
		q = Q
		r = R
		s = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	bC = *(*int32)(unsafe.Add(a, _consts[89]))
	V = bC
	goto E
F:
	m.StepsLeft = c - 1
	Fn3992(m, V, 16809889, j)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		o = V
		p = B
		q = T
		r = U
		s = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7028(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, ar, as, at, au, av, i, aw, ax, ay, az, aA, b, v, C, W int32
	var f, aB, aC, aD, aE, aF, aG, aH, g, aI, aJ, X, j, aK, Y, aL int32
	var aM, d, aN, aO, h, aP, aQ, aR, aS, Z, aa, aT, k, l, aU, aV int32
	var aW, ab, aX, D, aY, ac, aZ, a0, E, ad, F, ae, af, w, G, a1 int32
	var H, a2, a3, a4, a5, a6, I, a7, a8, a9, n, ag, ah, ba, bb, bc int32
	var bd, be, bf, bg, ai, bh, aj, bi, x, y, bj, ak, J, bk, bl, e int32
	var bm, K, al, bn, am, an, bo, bp, bq, br, bs, bt, L, bu, bv, bw int32
	var ao, bx, ap, N, O, z, by, aq, P, Q, R, bz, bA, A, bB, bC int32
	var bD, S, B, T, U, bE, bF, V, bG, bH, bI, o, p, q, r, s int32
	var bJ, bK, bL, bM, bN, bO, t, bP, bQ, bR int32
	u = 0
	ar = m.G1
	if ar == 2 {
		goto e
	}
	b = l0
	v = l1
	C = u
	W = u
	f = u
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	g = u
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	j = W
j:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(g == Y) != 0 {
		goto k
	}
	d = v
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	h = C
n:
	aP = m.G1
	if aP == 0 {
		goto o
	}
	k = h
	l = f
p:
	aU = m.G1
	if l&base.B2i32(aU == 0) != 0 {
		N = b
		O = d
		z = k
		goto b
	}
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	D = b
r:
	aY = m.G1
	if aY == 0 {
		goto s
	}
	w = D
	G = d
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	ap = k
v:
	N = w
	O = G
	z = ap
b:
	by = m.G1
	if by == 0 {
		goto w
	}
	aq = N
	P = O
	Q = z
	R = l
x:
	bz = m.G1
	if bz == 0 {
		goto y
	}
	A = aq
z:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	S = A
	B = P
	T = Q
	U = R
c:
	bE = m.G1
	if bE == 0 {
		goto D
	}
	V = S
E:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	bI = m.G1
	if bI == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = aw
	v = aA
	C = ax
	W = ay
	f = az
	goto f
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = s
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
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
	X = aJ - 16
	m.G0 = X
	j = X
	goto j
k:
	m.StepsLeft = c - 1
	aL = Fn6943(m, b, v)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		o = b
		p = v
		q = C
		r = f
		s = 0
		goto a
	}
	d = aL
	goto l
m:
	aO = *(*int32)(unsafe.Add(a, uint32(b+16)))
	h = base.B2i32(aO == 0)
	goto n
o:
	if h != 0 {
		aq = b
		P = d
		Q = h
		R = f
		goto x
	}
	if d < 0 {
		S = b
		B = d
		T = h
		U = f
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aQ <= d {
		S = b
		B = d
		T = h
		U = f
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aR&32 != 0 {
		goto I
	}
	Z = b + 36
J:
	aa = 2
	aT = *(*int32)(unsafe.Add(a, uint32(Z+d<<(uint(aa)%32))))
	k = aa
	l = base.B2i32(aT < 0)
	goto p
I:
	aS = *(*int32)(unsafe.Add(a, uint32(b+44)))
	Z = aS
	goto J
q:
	m.StepsLeft = c - 1
	aW = Fn7046(m, b)
	a = m.M
	c = m.StepsLeft
	ab = 1
	aX = m.G1
	if aX == ab {
		o = b
		p = d
		q = k
		r = l
		s = ab
		goto a
	}
	D = aW
	goto r
s:
	ac = d<<3 + D
	aZ = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	E = aZ - a0
	ad = 0
	F = base.B2i32(E+1073741824 < ad)
	if F != ad {
		w = E
		G = F
		goto t
	}
	ae = 1
	af = E << (uint(ae) % 32)
	N = af
	O = F
	z = af | ae
	goto b
u:
	H = 0
	a2 = m.G1
	if a2 == 2 {
		goto K
	}
	n = w
	ag = H
	ah = H
L:
	ba = m.G1
	if ba == 2 {
		goto M
	}
	ai = H
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
	x = ag
	y = ah
P:
	bj = m.G1
	ak = 0
	if base.B2i32(bj == ak)|base.B2i32(ai == ak) != 0 {
		goto Q
	}
	e = x
R:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = m.G1
	if bx == 1 {
		o = w
		p = G
		q = k
		r = l
		s = 2
		goto a
	}
	ap = ao
	goto v
K:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	n = a7
	ag = a8
	ah = a9
	goto L
T:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
	ao = 0
	goto d
M:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ai = bg
	goto N
O:
	aj = n >> 31
	bi = *(*int32)(unsafe.Add(a, _consts[22]))
	x = bi
	y = aj ^ n - aj
	goto P
Q:
	J = 1
	m.StepsLeft = c - 1
	bk = Fn3251(m, x, J, J)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == J {
		goto T
	}
	e = bk
	goto R
S:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K&16384 != 0 {
		goto U
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = y
	am = K
	an = 1
V:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = an
	if n < 0 {
		goto W
	}
X:
	ao = e
	goto d
U:
	al = K&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	am = al
	an = y
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = am & -8193
	goto X
w:
	m.G0 = j + 16
	m.StepsLeft = c
	return z
y:
	bA = *(*int32)(unsafe.Add(a, _consts[2]))
	A = bA
	goto z
A:
	m.StepsLeft = c - 1
	Fn3992(m, A, 16909890, 0)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = A
		p = P
		q = Q
		r = R
		s = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	bF = *(*int32)(unsafe.Add(a, _consts[89]))
	V = bF
	goto E
F:
	m.StepsLeft = c - 1
	Fn3992(m, V, 16809889, j)
	a = m.M
	c = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		o = V
		p = B
		q = T
		r = U
		s = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, J, K, L, N, O, f, P, Q, R, S, c, g, o, t, T int32
	var U, V, W, X, Y, Z, p, aa, ab, ac, h, ad, u, ae, af, i int32
	var ag, v, ah, ai, w, q, x, y, z, aj, A, r, j, B, e, C int32
	var ak, D, E, F, d, al, am, an, ao, k, G, l, H, I, ap, aq int32
	var ar, as, at, au, n, av, aw, ax int32
	s = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	g = l1
	o = l2
	t = s
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	p = s
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	h = t
h:
	ad = m.G1
	u = 0
	if base.B2i32(ad == u)|base.B2i32(p == u) != 0 {
		goto i
	}
	i = h
j:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(p == 1) != 0 {
		goto k
	}
l:
	ai = m.G1
	if ai == 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = P
	g = Q
	o = R
	t = S
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = I
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = H
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
	m.StepsLeft = b
	return
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	p = Z
	goto f
g:
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	h = ac
	goto h
i:
	m.StepsLeft = b - 1
	ae = m.T0[h].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		H = h
		I = 0
		goto b
	}
	i = ae
	goto j
k:
	m.StepsLeft = b - 1
	Fn7467(m, c)
	a = m.M
	b = m.StepsLeft
	v = 1
	ah = m.G1
	if ah == v {
		H = i
		I = v
		goto b
	}
	goto l
m:
	w = c + 16
	q = *(*int32)(unsafe.Add(a, uint32(w)))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = q + x
	y = 12
	z = c + y
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aj + x
	A = *(*int32)(unsafe.Add(a, uint32(c+20)))
	r = A + q*y
	if i != -1 {
		goto o
	}
	j = 0
p:
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r+8))) = o
	*(*int32)(unsafe.Add(a, uint32(r+4))) = g
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 5 <= uint32(B) {
		goto q
	}
r:
	goto n
o:
	j = i
	goto p
q:
	e = int32(int64(A) + int64(int32(12)<<(uint(B)%32)))
	C = -1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	E = j
	F = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = E & int32(int64(C<<(uint(ak)%32))^int64(C))
	switch D {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+d<<2)))
	k = ao
a:
	if 2 <= uint32(k) {
		goto w
	}
	l = q + 2
	switch D {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e+d<<2))) = l
	goto r
v:
	an = *(*int32)(unsafe.Add(a, uint32(e+d<<2)))
	k = an
	goto a
u:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(e+d<<1))))
	k = am
	goto a
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d+e))))
	k = al
	goto a
w:
	G = int32(uint32(F) >> 11)
	E = G + d*5 + 1
	F = G
	goto s
z:
	*(*int32)(unsafe.Add(a, uint32(e+d<<2))) = l
	m.StepsLeft = b
	return
y:
	*(*uint16)(unsafe.Add(a, uint32(e+d<<1))) = uint16(l)
	m.StepsLeft = b
	return
x:
	*(*uint8)(unsafe.Add(a, uint32(d+e))) = uint8(l)
	m.StepsLeft = b
	return
}
func Fn7514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aB, aC, aD, aE, aF, c, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, o, s, t, N, O, u, v, w, x, P, aQ, aR, aS, aT, aU int32
	var aV, aW, y, aX, Q, aY, aZ, z, R, S, a0, A, p, i, B, a1 int32
	var T, j, h, U, V, W, k, a2, a3, X, Y, l, g, e, a4, Z int32
	var C, a5, aa, a6, a7, n, a8, D, a9, ab, ac, ba, bb, ad, ae, E int32
	var af, ag, F, q, bc, ah, r, ai, aj, ak, al, am, G, H, I, J int32
	var K, L, bd, an, ao, ap, aq, ar, as, be, at, bf, bg, au, av, aw int32
	var ax, ay, az, aA, bh, bi, bj, bk, bl, bm, d, bn, bo, bp int32
	f = 0
	aB = m.G1
	if aB == 2 {
		goto d
	}
	o = l0
	s = l1
	t = l2
	N = f
	O = f
	u = f
	v = f
	w = f
	x = f
	P = f
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	y = f
g:
	aX = m.G1
	if aX == 0 {
		goto h
	}
	A = o
	p = N
	i = O
	B = P
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	T = w
	j = x
k:
	h = A
	U = p
	V = u
	W = v
	k = T
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	l = U
	g = V
	e = W
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	C = l
p:
	a5 = m.G1
	aa = 0
	if base.B2i32(a5 == aa)|base.B2i32(y == aa) != 0 {
		goto q
	}
	n = C
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	af = n
	ag = g
t:
	F = af
	q = ag
a:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	ak = h
	al = F
	am = k
v:
	G = ak
	H = al
	I = q
	J = e
	K = am
	L = j
b:
	bd = m.G1
	if bd == 0 {
		goto w
	}
	an = G
	ao = H
	ap = I
	aq = J
	ar = K
	as = L
x:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(y == 1) != 0 {
		goto y
	}
z:
	bg = m.G1
	if bg == 0 {
		goto A
	}
	m.StepsLeft = b
	return
d:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 40
	aF = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = aG
	s = aP
	t = aH
	N = aI
	O = aJ
	u = aK
	v = aM
	w = aL
	x = aO
	P = aN
	goto e
c:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = aA
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = az
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 40
	m.StepsLeft = b
	return
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	y = aW
	goto g
h:
	Q = o + 20
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if aY&1 == 0 {
		goto B
	}
	z = Q
C:
	R = 4
	S = z + R
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	A = R
	p = base.B2i32(a0 == 0)
	i = z
	B = S
	goto i
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	z = aZ
	goto C
j:
	if p != 0 {
		G = A
		H = p
		I = u
		J = v
		K = w
		L = x
		goto b
	}
	T = 0
	j = i + 16
	goto k
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	X = a3 + h
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	l = Y
	g = base.B2i32(uint32(Y) < 2)
	e = X
	goto n
o:
	if g != 0 {
		F = l
		q = g
		goto a
	}
	Z = base.B2i32(l == 2)
	if l == 2 {
		an = h
		ao = Z
		ap = g
		aq = e
		ar = k
		as = j
		goto x
	}
	C = Z
	goto p
q:
	m.StepsLeft = b - 1
	a6 = m.T0[s].(func(*base.Module, int32, int32) int32)(m, e, t)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		au = h
		av = C
		aw = g
		ax = e
		ay = k
		az = j
		aA = 0
		goto c
	}
	n = a6
	goto r
s:
	switch n - 1 {
	case 0:
		G = h
		H = n
		I = g
		J = e
		K = k
		L = j
		goto b
	case 1:
	default:
		F = n
		q = g
		goto a
	}
	D = e - 4
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a9 < 0 {
		goto D
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bb - 1
	ad = 0
	ae = ad
	E = ad
E:
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	af = D
	ag = E
	goto t
D:
	ab = 1
	ac = i + 8
	ba = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ba + ab
	ae = ab
	E = -2147483648
	goto E
u:
	ah = h + 8
	r = k + 1
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	aj = base.B2i32(uint32(r) < uint32(ai))
	if uint32(r) < uint32(ai) {
		h = ah
		U = aj
		V = q
		W = e
		k = r
		goto l
	}
	ak = ah
	al = aj
	am = r
	goto v
w:
	m.StepsLeft = b
	return
y:
	m.StepsLeft = b - 1
	Fn4012(m, 16778386, 0)
	a = m.M
	b = m.StepsLeft
	at = 1
	bf = m.G1
	if bf == at {
		au = an
		av = ao
		aw = ap
		ax = aq
		ay = ar
		az = as
		aA = at
		goto c
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7639(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ap, aq, ar, as, at, g, au, av, aw, ax, ay, az, c, d, H int32
	var I, J, K, aA, aB, aC, aD, aE, aF, aG, l, aH, s, f, aI, L int32
	var N, O, P, aJ, aK, aL, aM, t, aN, aO, u, v, Q, h, i, R int32
	var aP, w, x, y, S, aQ, aR, T, z, U, A, k, aS, V, aT, W int32
	var aU, aV, B, aW, aX, X, Y, n, o, aY, Z, aZ, a0, aa, a1, ab int32
	var p, a2, a3, ac, ad, q, r, a4, ae, a5, a6, a7, af, ag, a8, ah int32
	var ai, aj, a9, ak, al, am, ba, an, ao, C, bb, D, E, F, G, bc int32
	var bd, be, bf, bg, bh, j, bi, bj, bk int32
	e = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	c = l0
	d = l1
	H = e
	I = e
	J = e
	K = e
d:
	aA = m.G1
	if aA == 2 {
		goto e
	}
	l = e
f:
	aH = m.G1
	if aH == 0 {
		goto g
	}
	s = H
	f = J
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	v = s
	Q = e
	h = I
	i = K
	R = e
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	k = v
l:
	aS = m.G1
	if k != 0 {
		goto m
	}
	V = 1
n:
	if V != 0 {
		goto o
	}
	ai = k
	aj = f
p:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	al = ai
	am = aj
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
	ao = am
t:
	C = ao
b:
	bb = m.G1
	if bb == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = au
	d = av
	H = aw
	I = az
	J = ay
	K = ax
	goto d
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = G
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = h
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 24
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
	l = aG
	goto f
g:
	s = base.B2i32(c == d)
	f = 0
	goto h
i:
	if s != 0 {
		C = f
		goto b
	}
	L = 16
	N = c + L
	O = d + L
	P = 12
	aJ = *(*int32)(unsafe.Add(a, uint32(d+P)))
	aK = *(*int32)(unsafe.Add(a, uint32(c+P)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aL&32 != 0 {
		goto v
	}
	t = N
w:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aN&32 != 0 {
		goto x
	}
	u = O
y:
	v = t
	Q = base.B2i32(t == u)
	h = aJ
	i = aK
	R = u
	goto j
v:
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	t = aM
	goto w
x:
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	u = aO
	goto y
k:
	if Q == 0 {
		goto z
	}
A:
	k = base.B2i32(h != i)
	goto l
z:
	if i < h {
		goto B
	}
	w = h
C:
	if w != 0 {
		goto D
	}
E:
	A = 0
F:
	if A != 0 {
		al = A
		am = f
		goto r
	}
	goto A
B:
	w = i
	goto C
D:
	x = v
	y = R
	S = w
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	T = aQ - aR
	if T != 0 {
		A = T
		goto F
	}
	z = 1
	U = S - z
	if U != 0 {
		x = x + z
		y = y + z
		S = U
		goto G
	}
	goto E
m:
	V = aS
	goto n
o:
	aT = m.G1
	W = 0
	if base.B2i32(aT == W)|base.B2i32(l == W) != 0 {
		goto H
	}
	B = k
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	n = B
	o = f
K:
	aY = m.G1
	if n != 0 {
		goto L
	}
	Z = 1
M:
	if Z != 0 {
		goto N
	}
	p = o
O:
	a2 = m.G1
	if a2 == 0 {
		goto P
	}
	q = c
	r = n
Q:
	a4 = m.G1
	if r != 0 {
		goto R
	}
	ae = 1
S:
	if ae != 0 {
		goto T
	}
	ag = q
U:
	a8 = m.G1
	if a8 == 0 {
		goto V
	}
	ai = r
	aj = p
	goto p
H:
	m.StepsLeft = b - 1
	aU = Fn7638(m, c, d)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		D = c
		E = k
		F = f
		G = 0
		goto a
	}
	B = aU
	goto I
J:
	if B != 0 {
		C = f
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	X = 127
	Y = int32(uint32(aX)>>22) & X
	n = base.B2i32(Y != X)
	o = Y
	goto K
L:
	Z = aY
	goto M
N:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 1) != 0 {
		goto W
	}
	ab = o
X:
	p = ab
	goto O
W:
	m.StepsLeft = b - 1
	a0 = Fn3567(m, c)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a1 = m.G1
	if a1 == aa {
		D = c
		E = n
		F = o
		G = aa
		goto a
	}
	ab = a0
	goto X
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = 127
	ad = int32(uint32(a3)>>22) & ac
	q = ad
	r = base.B2i32(ad != ac)
	goto Q
R:
	ae = a4
	goto S
T:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(l == 2) != 0 {
		goto Y
	}
	af = q
Z:
	ag = af
	goto U
Y:
	m.StepsLeft = b - 1
	a6 = Fn3567(m, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		D = q
		E = r
		F = p
		G = 2
		goto a
	}
	af = a6
	goto Z
V:
	if ag < p {
		goto aa
	}
	ah = -1
ab:
	m.StepsLeft = b
	return ah
aa:
	ah = 1
	goto ab
q:
	if h < i {
		goto ac
	}
	ak = -1
ad:
	m.StepsLeft = b
	return ak
ac:
	ak = 1
	goto ad
s:
	if al <= 0 {
		goto ae
	}
	an = 1
af:
	ao = an
	goto t
ae:
	an = -1
	goto af
u:
	m.StepsLeft = b
	return C
}
func Fn7795(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, am, an, ao, ap, aq, r, ar, as, at, au, av, c, f, J, K int32
	var i, aw, ax, ay, az, aA, aB, aC, g, aD, L, w, d, aE, x, aF int32
	var N, O, P, B, C, aG, Q, aH, j, k, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, s, aQ, aR, aS, aT, aU, aV, aW, R, aX, aY, aZ, D, a0 int32
	var S, T, a1, a2, a3, a4, a5, a6, a7, U, a8, a9, ba, bb, bc, V int32
	var bd, be, W, bf, bg, bh, bi, bj, bk, bl, h, bm, bn, bo, bp, bq int32
	var br, bs, E, bt, F, bu, bv, X, Y, Z, G, bw, aa, bx, by, bz int32
	var ab, bA, bB, ac, bC, bD, bE, bF, bG, ad, bH, bI, bJ, bK, bL, bM int32
	var H, I, bN, bO, bP, e, bQ, bR, ae, bS, af, ag, t, y, z, bT int32
	var ah, bU, bV, bW, ai, A, bX, bY, aj, ak, bZ, b0, b1, b2, al, b3 int32
	var b4, b5, l, n, o, p, q, b6, b7, b8, b9, ca, cb, u, cc, cd int32
	var ce int32
	_ = b0
	v = 0
	am = m.G1
	if am == 2 {
		goto i
	}
	c = l0
	f = l1
	J = v
	K = v
	i = v
j:
	aw = m.G1
	if aw == 2 {
		goto k
	}
	g = v
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	w = J
	d = K
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	x = w
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	B = x
	C = d
r:
	aG = m.G1
	Q = 0
	if base.B2i32(aG == Q)|base.B2i32(g == Q) != 0 {
		goto s
	}
t:
	j = B
	k = C
c:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
v:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	H = j
	I = k
y:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
	e = H
A:
	bQ = m.G1
	if bQ == 0 {
		goto B
	}
	t = f
	y = I
	z = i
C:
	bT = m.G1
	ah = 0
	if z&base.B2i32(bT == ah) == ah {
		goto D
	}
	A = y
E:
	bX = m.G1
	bY = m.G1
	if bY != 0 {
		goto F
	}
	aj = base.B2i32(t == A)
G:
	if aj != 0 {
		goto H
	}
	ak = 1
I:
	if ak == 0 {
		goto d
	}
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
K:
	b2 = m.G1
	if b2 == 0 {
		goto L
	}
d:
	b5 = m.G1
	if b5 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	as = *(*int32)(unsafe.Add(a, uint32(r)+8))
	at = *(*int32)(unsafe.Add(a, uint32(r)+12))
	au = *(*int32)(unsafe.Add(a, uint32(r)+16))
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = ar
	f = av
	J = as
	K = at
	i = au
	goto j
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = q
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	m.StepsLeft = b
	return 0
k:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	w = base.B2i32(L&542720 == 0)
	d = L
	goto n
o:
	if w != 0 {
		H = w
		I = d
		goto y
	}
	x = base.B2i32(c == 0)
	goto p
q:
	if x != 0 {
		j = x
		k = d
		goto c
	}
	N = c & 3
	if N != 0 {
		j = N
		k = d
		goto c
	}
	O = base.B2i32(d&16415 != 16389)
	if d&16415 != 16389 {
		j = O
		k = d
		goto c
	}
	P = d & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = O
	C = P
	goto r
s:
	m.StepsLeft = b - 1
	Fn4104(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		l = f
		n = B
		o = C
		p = i
		q = 0
		goto a
	}
	goto t
u:
	aJ = m.G1
	if aJ == 2 {
		goto N
	}
	s = c
O:
	aQ = m.G1
	if aQ == 2 {
		goto P
	}
	R = 0
Q:
	aX = m.G1
	if aX == 0 {
		goto R
	}
	D = s
S:
	a0 = m.G1
	S = 0
	if base.B2i32(a0 == S)|base.B2i32(R == S) != 0 {
		goto T
	}
U:
	a2 = m.G1
	if a2 == 0 {
		goto V
	}
b:
	V = 1
	bd = m.G1
	if bd == V {
		l = f
		n = j
		o = k
		p = i
		q = V
		goto a
	}
	goto v
N:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	s = aP
	goto O
W:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = T
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + U
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = D
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + U
	goto b
P:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	R = aW
	goto Q
R:
	if s == 0 {
		goto b
	}
	if s&3 != 0 {
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if aY&8 == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[74]))
	D = aZ
	goto S
T:
	T = 0
	m.StepsLeft = b - 1
	Fn3992(m, D, 16901203, T)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto W
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	W = 0
	bf = m.G1
	if bf == 2 {
		goto X
	}
	h = c
Y:
	bm = m.G1
	if bm == 2 {
		goto Z
	}
	E = W
aa:
	bt = m.G1
	if bt != 0 {
		goto ab
	}
	F = base.B2i32(h == 0)
ac:
	bu = m.G1
	bv = m.G1
	if bv != 0 {
		goto ad
	}
	if F != 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X&2048 != 0 {
		goto e
	}
	Y = base.B2i32(X&16415 != 16389)
ae:
	if Y != 0 {
		goto af
	}
	Z = 1
ag:
	G = 0
	bw = m.G1
	if base.B2i32(bw == G)|base.B2i32(E == G) != 0 {
		goto ah
	}
	aa = G
ai:
	if aa != 0 {
		goto aj
	}
ak:
	by = m.G1
	if by == 0 {
		goto g
	}
e:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(E == 1) != 0 {
		goto al
	}
am:
	bB = m.G1
	if bB == 0 {
		goto an
	}
g:
	bM = m.G1
	if bM == 1 {
		l = f
		n = j
		o = k
		p = i
		q = 2
		goto a
	}
	goto x
X:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	h = bl
	goto Y
h:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ac
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ad
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = h
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ad
	goto g
Z:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	E = bs
	goto aa
ab:
	F = W
	goto ac
ad:
	Y = F
	goto ae
af:
	Z = bu
	goto ag
ah:
	aa = Z
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn7563(m, h)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		ac = 0
		goto h
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4102(m, h)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bA = m.G1
	if bA == ab {
		ac = ab
		goto h
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	bO = Fn3571(m, f)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		l = f
		n = H
		o = I
		p = i
		q = 3
		goto a
	}
	e = bO
	goto A
B:
	if e == 0 {
		goto ao
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e+68)))
	ae = bR & 16777215
ap:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	af = 127
	ag = int32(uint32(bS)>>22) & af
	t = ae
	y = ag
	z = base.B2i32(ag != af)
	goto C
ao:
	ae = 0
	goto ap
D:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 4) != 0 {
		goto aq
	}
	ai = y
ar:
	A = ai
	goto E
aq:
	m.StepsLeft = b - 1
	bV = Fn3567(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		l = t
		n = e
		o = y
		p = z
		q = 4
		goto a
	}
	ai = bV
	goto ar
F:
	aj = A
	goto G
H:
	ak = bX
	goto I
J:
	m.StepsLeft = b - 1
	b0 = Fn3596(m, c, t)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		l = t
		n = e
		o = A
		p = z
		q = 5
		goto a
	}
	goto K
L:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto f
	}
	if al&3145728 != 1048576 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if b3 != 1 {
		goto f
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	if b4&1 == 0 {
		goto d
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = al & -3145729
	goto d
M:
	m.StepsLeft = b
	return c
}
func Fn7830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, am, an, ao, ap, aq, d, ar, as, at, au, av, aw, ax, ay, az int32
	var c, g, n, C, D, H, I, J, E, aA, aB, aC, aD, aE, aF, aG int32
	var o, aH, aI, K, L, q, k, r, aJ, N, aK, aL, s, O, P, aM int32
	var aN, F, aO, Q, R, p, h, f, i, aP, S, aQ, aR, l, aS, aT int32
	var aU, aV, T, U, t, V, W, aW, aX, X, aY, Y, u, aZ, a0, a1 int32
	var Z, aa, ab, ac, ad, ae, af, a2, ag, ah, ai, aj, ak, al, a3, a4 int32
	var G, a5, a6, a7, v, w, x, y, z, A, B, a8, a9, ba, bb, bc int32
	var bd, e, be, bf, bg int32
	j = 0
	am = m.G1
	if am == 2 {
		goto b
	}
	c = l0
	g = l1
	n = l2
	C = l3
	D = j
	H = j
	I = j
	J = j
	E = j
c:
	aA = m.G1
	if aA == 2 {
		goto d
	}
	o = j
e:
	aH = m.G1
	if aH == 0 {
		goto f
	}
	q = H
	k = I
	r = J
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	p = D
	h = q
	f = r
	i = E
i:
	aP = m.G1
	S = 0
	if base.B2i32(aP == S)|base.B2i32(o == S) != 0 {
		goto j
	}
	l = n
k:
	aS = m.G1
	aT = m.G1
	if aT != 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(aU) < uint32(f) {
		ag = c
		ah = l
		ai = p
		aj = h
		ak = f
		al = i
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	T = 127
	U = int32(uint32(aV)>>22) & T
	t = U
	V = base.B2i32(U != T)
n:
	if V != 0 {
		goto o
	}
	W = 1
p:
	if W != 0 {
		goto q
	}
	u = t
r:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(o == 2) != 0 {
		goto s
	}
	Z = c
t:
	aa = Z
	ab = l
	ac = u
	ad = h
	ae = f
	af = i
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	ag = aa
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	al = af
m:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	G = ag
x:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(o == 3) != 0 {
		goto y
	}
z:
	a7 = m.G1
	if a7 == 0 {
		goto A
	}
	m.StepsLeft = b
	return
b:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 36
	aq = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+32))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ar
	g = az
	n = as
	C = at
	D = au
	H = av
	I = aw
	J = ax
	E = ay
	goto c
a:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = B
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 36
	m.StepsLeft = b
	return
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	o = aG
	goto e
f:
	aI = m.G0
	K = aI - 16
	m.G0 = K
	L = *(*int32)(unsafe.Add(a, uint32(c+12)))
	q = base.B2i32(L == 0)
	k = K
	r = L
	goto g
h:
	if q != 0 {
		aa = c
		ab = n
		ac = D
		ad = q
		ae = r
		af = E
		goto u
	}
	N = c + 16
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aK&32 != 0 {
		goto B
	}
	s = N
C:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	O = s + r
	if c != g {
		goto D
	}
	Q = s
	R = O
E:
	p = Q
	h = R
	f = O
	i = k + 12
	goto i
B:
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	s = aL
	goto C
D:
	P = g + 16
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aM&32 != 0 {
		goto F
	}
	F = P
G:
	aO = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Q = F
	R = F + aO
	goto E
F:
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	F = aN
	goto G
j:
	m.StepsLeft = b - 1
	aQ = Fn7125(m, n, i, f, p, h, C)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		v = c
		w = n
		x = p
		y = h
		z = f
		A = i
		B = 0
		goto a
	}
	l = aQ
	goto k
l:
	t = p
	V = l
	goto n
o:
	W = aS
	goto p
q:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(o == 1) != 0 {
		goto H
	}
	Y = t
I:
	u = Y
	goto r
H:
	m.StepsLeft = b - 1
	aX = Fn3567(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	aY = m.G1
	if aY == X {
		v = c
		w = l
		x = t
		y = h
		z = f
		A = i
		B = X
		goto a
	}
	Y = aX
	goto I
s:
	m.StepsLeft = b - 1
	a0 = Fn3596(m, g, u)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		v = c
		w = l
		x = u
		y = h
		z = f
		A = i
		B = 2
		goto a
	}
	Z = a0
	goto t
v:
	m.G0 = k + 16
	m.StepsLeft = b
	return
w:
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	G = a4
	goto x
y:
	m.StepsLeft = b - 1
	Fn3992(m, G, 16894940, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		v = G
		w = ah
		x = ai
		y = aj
		z = ak
		A = al
		B = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP, aQ, ac, c int32
	var J, K, ad, n, o, aR, aS, aT, aU, aV, aW, aX, p, aY, aZ, ae int32
	var h, d, a0, a1, af, ag, L, t, i, a2, u, N, O, a3, ah, a4 int32
	var a5, ai, a6, aj, a7, v, ak, al, w, j, am, a8, a9, P, ba, bb int32
	var bc, bd, be, Q, bf, bg, bh, q, an, ao, bi, bj, bk, bl, bm, bn int32
	var bo, ap, bp, aq, bq, x, y, br, ar, R, bs, bt, f, bu, S, as int32
	var bv, at, au, bw, bx, by, bz, bA, bB, T, bC, bD, bE, av, aw, bF int32
	var ax, z, bG, bH, U, bI, bJ, bK, bL, bM, k, bN, bO, bP, bQ, bR int32
	var bS, V, W, X, A, ay, az, bT, bU, bV, bW, bX, bY, bZ, aA, b0 int32
	var b1, Y, aB, Z, aa, b2, aC, b3, b4, aD, b5, b6, b7, b8, b9, ca int32
	var cb, l, cc, cd, ce, aE, cf, ab, cg, B, r, C, D, ch, ci, cj int32
	var E, F, G, H, I, ck, cl, cm, cn, co, cp, g, cq, cr, cs int32
	s = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	ac = l0
	c = l1
	J = l2
	K = l3
	ad = s
	n = s
	o = s
f:
	aR = m.G1
	if aR == 2 {
		goto g
	}
	p = s
h:
	aY = m.G1
	if aY == 0 {
		goto i
	}
	h = ac
	d = ad
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	L = h
	t = n
	i = o
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	O = L
n:
	a3 = m.G1
	ah = 0
	if base.B2i32(a3 == ah)|base.B2i32(p == ah) != 0 {
		goto o
	}
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	ai = O
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
	w = ai
	j = t
t:
	am = 1
	a8 = m.G1
	if a8|w == 0 {
		z = j<<(uint(am)%32) | am
		goto u
	}
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
	ax = w
w:
	z = ax
u:
	bG = m.G1
	if bG == 0 {
		goto x
	}
y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(p == 2) != 0 {
		goto z
	}
	ab = c
A:
	cg = m.G1
	if cg == 0 {
		goto B
	}
	B = z
	r = ab
	C = j
	D = i
b:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(p == 3) != 0 {
		goto C
	}
D:
	cj = m.G1
	if cj == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 28
	aJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = aK
	c = aQ
	J = aL
	K = aM
	ad = aN
	n = aO
	o = aP
	goto f
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = I
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 28
	m.StepsLeft = b
	return 0
g:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	p = aX
	goto h
i:
	aZ = m.G0
	ae = aZ - 16
	m.G0 = ae
	h = base.B2i32(c == 0)
	d = ae
	goto j
k:
	if h != 0 {
		B = h
		r = c
		C = n
		D = o
		goto b
	}
	if c&3 != 0 {
		B = h
		r = c
		C = n
		D = o
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&31 != 12 {
		B = h
		r = c
		C = n
		D = o
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ag = af & -2
	L = ag
	t = af
	i = ag
	goto l
m:
	u = L
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 18084352 {
		ai = u
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if N != 0 {
		u = N
		goto F
	}
	O = N
	goto n
o:
	m.StepsLeft = b - 1
	Fn4018(m, i, 18084352)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		E = O
		F = c
		G = t
		H = i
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
	if t&1 == 0 {
		goto G
	}
	v = aj
H:
	*(*int64)(unsafe.Add(a, uint32(v+8))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	w = base.B2i32(ak+1073741824 < al)
	j = ak
	goto t
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	v = a7
	goto H
v:
	P = 0
	ba = m.G1
	if ba == 2 {
		goto I
	}
	q = j
	an = P
	ao = P
J:
	bi = m.G1
	if bi == 2 {
		goto K
	}
	ap = P
L:
	bp = m.G1
	if bp == 0 {
		goto M
	}
	x = an
	y = ao
N:
	br = m.G1
	ar = 0
	if base.B2i32(br == ar)|base.B2i32(ap == ar) != 0 {
		goto O
	}
	f = x
P:
	bu = m.G1
	if bu == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = 1
	bF = m.G1
	if bF == aw {
		E = w
		F = c
		G = j
		H = i
		I = aw
		goto a
	}
	ax = av
	goto w
I:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	bg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	q = bf
	an = bg
	ao = bh
	goto J
R:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(T))) = q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = y
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
	av = 0
	goto c
K:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ap = bo
	goto L
M:
	aq = q >> 31
	bq = *(*int32)(unsafe.Add(a, _consts[22]))
	x = bq
	y = aq ^ q - aq
	goto N
O:
	R = 1
	m.StepsLeft = b - 1
	bs = Fn3251(m, x, R, R)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == R {
		goto R
	}
	f = bs
	goto P
Q:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S&16384 != 0 {
		goto S
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = y
	at = S
	au = 1
T:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = au
	if q < 0 {
		goto U
	}
V:
	av = f
	goto c
S:
	as = S&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	at = as
	au = y
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(f))) = at & -8193
	goto V
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	goto y
z:
	U = 0
	bI = m.G1
	if bI == 2 {
		goto W
	}
	V = 4414
	W = d
	X = 4415
	A = d
	ay = U
	az = U
X:
	bT = m.G1
	if bT == 2 {
		goto Y
	}
	aA = U
Z:
	b0 = m.G1
	if b0 == 0 {
		goto aa
	}
	Z = ay
	aa = az
ab:
	b2 = m.G1
	aC = 0
	if base.B2i32(b2 == aC)|base.B2i32(aA == aC) != 0 {
		goto ac
	}
	aD = A
ad:
	b5 = m.G1
	if b5 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cf = m.G1
	if cf == 1 {
		E = z
		F = c
		G = j
		H = i
		I = 2
		goto a
	}
	ab = aE
	goto A
W:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 24
	bM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+20))
	V = bN
	W = bO
	X = bP
	A = bQ
	ay = bS
	az = bR
	goto X
af:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Z
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 24
	aE = 0
	goto d
Y:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aA = bZ
	goto Z
aa:
	b1 = m.G0
	Y = b1 - 16
	m.G0 = Y
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aB
	Z = aB
	aa = Y
	goto ab
ac:
	m.StepsLeft = b - 1
	b3 = Fn4148(m, Z, V, W, X, A)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto af
	}
	aD = b3
	goto ad
ae:
	m.G0 = aa + 16
	aE = aD
	goto d
B:
	m.G0 = d + 16
	m.StepsLeft = b
	return ab
C:
	m.StepsLeft = b - 1
	Fn4019(m, r, 16820557)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		E = B
		F = r
		G = C
		H = D
		I = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8079(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aa, ab, ac, ad, ae, e, af, ag, ah, ai, aj, ak, j, J, K int32
	var L, k, l, al, am, an, ao, ap, aq, ar, n, as, at, N, O, c int32
	var f, g, au, av, P, Q, D, r, h, aw, s, E, F, ax, R, ay int32
	var az, S, aA, T, aB, U, aC, aD, t, o, p, aE, V, aF, aG, W int32
	var aH, G, aI, u, aJ, X, aK, H, aL, Y, aM, aN, I, aO, Z, q int32
	var v, w, x, aP, aQ, aR, y, z, A, B, C, aS, aT, aU, aV, aW int32
	var aX, i, aY, aZ, a0 int32
	d = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	j = l0
	J = d
	K = d
	L = d
	k = d
	l = d
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	n = d
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	c = J
	f = K
	g = L
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	D = f
	r = k
	h = l
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	F = D
l:
	ax = m.G1
	R = 0
	if base.B2i32(ax == R)|base.B2i32(n == R) != 0 {
		goto m
	}
n:
	az = m.G1
	if az == 0 {
		goto o
	}
	S = F
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	t = c
	o = S
	p = r
r:
	aE = m.G1
	if o != 0 {
		goto s
	}
	V = 1
t:
	if V != 0 {
		goto u
	}
	u = o
v:
	aJ = m.G1
	if aJ == 0 {
		goto w
	}
	H = t
x:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
	I = H
z:
	aO = m.G1
	if aO == 0 {
		goto A
	}
	q = I
	v = u
	w = p
	x = h
b:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(n == 3) != 0 {
		goto B
	}
C:
	aR = m.G1
	if aR == 0 {
		goto D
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
	e = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = af
	J = ak
	K = ag
	L = ah
	k = ai
	l = aj
	goto d
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = C
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = B
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 24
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
	n = ar
	goto f
g:
	at = m.G0
	N = at - 16
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	c = O
	f = base.B2i32(O == 0)
	g = N
	goto h
i:
	if f != 0 {
		q = c
		v = f
		w = k
		x = l
		goto b
	}
	if c&3 != 0 {
		q = c
		v = f
		w = k
		x = l
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av&31 != 12 {
		q = c
		v = f
		w = k
		x = l
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	D = Q
	r = P
	h = Q
	goto j
k:
	s = D
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18084352 {
		S = s
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if E != 0 {
		s = E
		goto E
	}
	F = E
	goto l
m:
	m.StepsLeft = b - 1
	Fn4018(m, h, 18084352)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		y = c
		z = F
		A = r
		B = h
		C = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	T = c + 20
	if r&1 == 0 {
		goto F
	}
	U = T
G:
	aC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aD = *(*int32)(unsafe.Add(a, _consts[90]))
	t = U
	o = aD
	p = aC
	goto r
F:
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aB
	goto G
s:
	V = aE
	goto t
u:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(n == 1) != 0 {
		goto H
	}
	G = o
I:
	aI = m.G1
	if aI == 0 {
		goto J
	}
K:
	u = G
	goto v
H:
	m.StepsLeft = b - 1
	aG = Fn7938(m, 16794800, 4)
	a = m.M
	b = m.StepsLeft
	W = 1
	aH = m.G1
	if aH == W {
		y = t
		z = o
		A = p
		B = h
		C = W
		goto a
	}
	G = aG
	goto I
J:
	*(*int32)(unsafe.Add(a, _consts[90])) = G
	goto K
w:
	X = *(*int32)(unsafe.Add(a, uint32(t+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	H = X
	goto x
y:
	Y = 2
	m.StepsLeft = b - 1
	aM = Fn8624(m, p, u, Y, g)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		y = H
		z = u
		A = p
		B = h
		C = Y
		goto a
	}
	I = aM
	goto z
A:
	m.G0 = g + 16
	if I&-3 != 0 {
		goto L
	}
	Z = 0
M:
	m.StepsLeft = b
	return Z
L:
	Z = 6
	goto M
B:
	m.StepsLeft = b - 1
	Fn4019(m, q, 16820557)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		y = q
		z = v
		A = w
		B = x
		C = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8102(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, R, S, T, U, V, e, W, X, Y, Z, aa, ab, ac, c, B int32
	var C, D, E, F, G, ad, ae, af, ag, ah, ai, aj, H, ak, al, am int32
	var an, I, ao, ap, n, o, j, p, q, r, aq, J, ar, as, k, at int32
	var au, l, s, t, av, K, aw, u, ax, L, f, v, w, ay, N, az int32
	var x, aA, O, g, y, z, aB, P, aC, A, aD, Q, i, aE, aF, aG int32
	var aH, aI, aJ, h, aK, aL, aM int32
	d = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	c = l0
	B = d
	C = d
	D = d
	E = d
	F = d
	G = d
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	H = d
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	n = B
	o = C
	j = D
	p = E
	q = F
	r = G
i:
	aq = m.G1
	J = 0
	if base.B2i32(aq == J)|base.B2i32(H == J) != 0 {
		goto j
	}
	k = j
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 28
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c = W
	B = X
	C = Y
	D = Z
	E = ac
	F = aa
	G = ab
	goto e
m:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = p
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 28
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
	H = aj
	goto g
h:
	al = *(*int32)(unsafe.Add(a, uint32(c+16)))
	am = *(*int32)(unsafe.Add(a, uint32(c+20)))
	an = *(*int32)(unsafe.Add(a, uint32(c+24)))
	I = c + 8
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = ao + 1
	o = I
	j = ap
	p = an
	q = al
	r = am
	goto i
j:
	m.StepsLeft = b - 1
	ar = Fn8121(m, n, j, q, r, p)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto m
	}
	k = ar
	goto k
l:
	if k == -1 {
		goto n
	}
	if k <= 0 {
		i = k
		goto a
	}
	l = 0
	s = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if s == l {
		f = l
		goto b
	}
	t = s + 4
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	K = t + av<<2
	if uint32(K) <= uint32(t) {
		f = l
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	u = t
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if aw != ax {
		goto p
	}
	f = 1
b:
	v = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if v == 0 {
		g = f
		goto c
	}
	w = v + 4
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	N = w + ay<<2
	if uint32(N) <= uint32(w) {
		g = f
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+8)))
	x = w
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if az != aA {
		goto r
	}
	g = f | 2
c:
	y = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if y == 0 {
		i = g
		goto a
	}
	z = y + 4
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	P = z + aB<<2
	if uint32(P) <= uint32(z) {
		i = g
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	A = z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC != aD {
		goto t
	}
	i = g | 512
a:
	m.StepsLeft = b
	return i
n:
	au = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	m.StepsLeft = b
	return -1
p:
	L = u + 4
	if uint32(L) < uint32(K) {
		u = L
		goto o
	}
	f = l
	goto b
r:
	O = x + 4
	if uint32(O) < uint32(N) {
		x = O
		goto q
	}
	g = f
	goto c
t:
	Q = A + 4
	if uint32(Q) < uint32(P) {
		A = Q
		goto s
	}
	i = g
	goto a
}
func Fn8150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, be, bf, bg, bh, bi, e, bj, bk, bl, bm, bn, t, Y, as, at int32
	var au, bo, bp, bq, br, bs, bt, bu, u, bv, bw, Z, av, E, i, F int32
	var bx, aw, G, v, by, aa, H, j, ab, ax, bz, ac, bA, ay, az, bB int32
	var bC, bD, bE, bF, ad, bG, bH, c, aA, bI, bJ, bK, bL, bM, bN, bO int32
	var k, bP, ae, bQ, bR, aB, aC, af, bS, aD, bT, bU, aE, bV, bW, l int32
	var bX, bY, aF, bZ, b0, b1, b2, b3, b4, b5, b6, b7, aG, b8, b9, aH int32
	var ca, w, x, cb, cc, cd, ce, cf, cg, ag, ch, ci, cj, ck, cl, ah int32
	var aI, aJ, aK, aL, aM, cm, aN, I, n, o, cn, J, co, cp, cq, cr int32
	var cs, K, ct, cu, cv, cw, d, p, y, aO, cx, cy, cz, cA, cB, cC int32
	var cD, ai, cE, q, cF, cG, aP, aQ, aR, L, N, cH, aj, aS, cI, aT int32
	var cJ, cK, cL, aU, cM, aV, O, P, cN, cO, ak, cP, aW, cQ, cR, aX int32
	var aY, aZ, a0, cS, cT, cU, cV, cW, cX, Q, cY, cZ, c0, a1, a2, c1 int32
	var R, c2, c3, c4, al, c5, am, a3, a4, c6, a5, c7, c8, S, T, U int32
	var V, c9, da, db, dc, dd, de, f, df, dg, dh int32
	var di, g, dj, h, dk, dl, an, ao, dm, ap, aq, a6, dn, z, r, A float64
	var a7, B, a8, W float64
	var do, s, a9, ba, bb, bc, ar, C, bd, X int64
	D = 0
	be = m.G1
	if be == 2 {
		goto h
	}
	t = l0
	Y = l2
	as = D
	at = D
	au = D
	g = float64(0)
	s = 0
i:
	bo = m.G1
	if bo == 2 {
		goto j
	}
	u = D
k:
	bv = m.G1
	if bv == 0 {
		goto l
	}
	E = as
	i = at
	F = au
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	G = t
	v = F
o:
	by = m.G1
	if by != 0 {
		goto p
	}
	if G != 0 {
		I = G
		n = E
		o = v
		B = g
		C = s
		goto e
	}
	aa = 2
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H == aa {
		I = H
		n = aa
		o = v
		B = g
		C = s
		goto e
	}
	j = H
	ab = aa
	ax = base.B2i32(H&1 == 0)
q:
	bz = m.G1
	if ax|bz == 0 {
		goto r
	}
	bA = m.G1
	ay = 0
	if base.B2i32(bA == ay)|base.B2i32(u == ay) != 0 {
		goto s
	}
	A = g
t:
	cl = m.G1
	if cl != 0 {
		goto u
	}
	if base.F64_le(A, float64(0)) != 0 {
		goto v
	}
	ba = base.I64_trunc_sat_f64_u(base.F64_mul(A, float64(1e+09)))
w:
	ah = base.F64_ge(A, float64(9.223372036854776e+18))
	if ah != 0 {
		goto x
	}
	bb = ba
y:
	if ah != 0 {
		goto z
	}
	aI = i + 8
A:
	aJ = ah
	bc = bb
	aK = aI
B:
	aL = aJ
	a7 = A
	ar = bc
	aM = aK
C:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	aN = aL
E:
	I = j
	n = aN
	o = aM
	B = a7
	C = ar
e:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(u == 1) != 0 {
		goto F
	}
	R = I
G:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(u == 2) != 0 {
		goto H
	}
	al = R
I:
	c5 = m.G1
	if c5 == 0 {
		goto J
	}
	am = al
	a3 = n
	a4 = o
	a8 = B
	bd = C
K:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(u == 3) != 0 {
		goto L
	}
M:
	c8 = m.G1
	if c8 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 36
	bi = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	di = *(*float64)(unsafe.Add(a, uint32(e)+20))
	do = *(*int64)(unsafe.Add(a, uint32(e)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = bj
	Y = bn
	as = bk
	at = bl
	au = bm
	g = di
	s = do
	goto i
c:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = V
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = U
	*(*float64)(unsafe.Add(a, uint32(f)+20)) = W
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = X
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 36
	m.StepsLeft = b
	return 0
j:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	u = bu
	goto k
l:
	bw = m.G0
	Z = bw - 16
	m.G0 = Z
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 0
	av = 2
	E = av
	i = Z
	F = base.B2i32(uint32(av) <= uint32(t))
	goto m
n:
	if F != 0 {
		am = t
		a3 = E
		a4 = F
		a8 = g
		bd = s
		goto K
	}
	aw = 0
	G = base.B2i32(t == aw)
	v = aw
	goto o
p:
	j = G
	ab = E
	ax = l1
	goto q
r:
	ac = j >> 1
	if 0 < ac {
		goto O
	}
	a9 = 0
P:
	aL = ac
	a7 = g
	ar = a9
	aM = i + 8
	goto C
O:
	a9 = base.I64_extend_i32_s(ac) * 1000000000
	goto P
s:
	az = 0
	bB = m.G1
	if bB == 2 {
		goto Q
	}
	c = j
	aA = az
	h = float64(0)
R:
	bI = m.G1
	if bI == 2 {
		goto S
	}
	k = az
T:
	bP = m.G1
	if bP != 0 {
		goto U
	}
	ae = base.B2i32(c == 0)
V:
	bQ = m.G1
	if bQ == 0 {
		goto W
	}
	af = ae
X:
	bS = m.G1
	aD = 0
	if base.B2i32(bS == aD)|base.B2i32(k == aD) != 0 {
		goto Y
	}
Z:
	bU = m.G1
	if bU == 0 {
		goto aa
	}
	aE = af
ab:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	l = aE
ad:
	bX = m.G1
	if bX == 0 {
		goto ae
	}
af:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 1) != 0 {
		goto ag
	}
	an = h
ah:
	b0 = m.G1
	if b0 == 0 {
		goto ai
	}
	ao = an
aj:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(k == 2) != 0 {
		goto ak
	}
	ap = ao
al:
	b3 = m.G1
	if b3 == 0 {
		goto am
	}
	aq = ap
an:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(k == 3) != 0 {
		goto ao
	}
ap:
	b6 = m.G1
	if b6 == 0 {
		goto aq
	}
	a6 = aq
ar:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(k == 4) != 0 {
		goto as
	}
	aH = c
at:
	ca = m.G1
	if ca == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ck = m.G1
	if ck == 1 {
		S = j
		T = ab
		U = v
		W = g
		X = s
		V = 0
		goto c
	}
	A = r
	goto t
Q:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(ad)))
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dj = *(*float64)(unsafe.Add(a, uint32(ad)+8))
	c = bG
	aA = bH
	h = dj
	goto R
b:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = x
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = c
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = w
	*(*float64)(unsafe.Add(a, uint32(ag)+8)) = z
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	r = float64(0)
	goto a
S:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	k = bO
	goto T
U:
	ae = aA
	goto V
W:
	if ae == 0 {
		goto av
	}
aw:
	aB = 0
	aC = base.B2i32(c&1 == aB)
	if aC == aB {
		goto ax
	}
	af = aC
	goto X
av:
	bR = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		aE = bR
		goto ab
	}
	goto aw
ax:
	r = base.F64_convert_i32_s(c >> 1)
	goto a
Y:
	m.StepsLeft = b - 1
	Fn4035(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		w = af
		z = h
		x = 0
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	l = bW&31 - 4
	goto ad
ae:
	switch l {
	case 0:
		goto ay
	case 1:
		aq = h
		goto an
	default:
		a6 = h
		goto ar
	case 6:
	case 11:
		ao = h
		goto aj
	}
	goto af
ay:
	dk = *(*float64)(unsafe.Add(a, uint32(c+12)))
	r = dk
	goto a
ag:
	m.StepsLeft = b - 1
	dl = Fn3299(m, c)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bZ = m.G1
	if bZ == aF {
		w = l
		z = h
		x = aF
		goto b
	}
	an = dl
	goto ah
ai:
	r = an
	goto a
ak:
	m.StepsLeft = b - 1
	dm = Fn6114(m, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		w = l
		z = ao
		x = 2
		goto b
	}
	ap = dm
	goto al
am:
	r = ap
	goto a
ao:
	m.StepsLeft = b - 1
	Fn4035(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		w = l
		z = aq
		x = 3
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aG = 4
	m.StepsLeft = b - 1
	b8 = Fn6093(m, c, aG, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		w = l
		z = a6
		x = aG
		goto b
	}
	aH = b8
	goto at
au:
	dn = *(*float64)(unsafe.Add(a, uint32(aH+12)))
	r = dn
	goto a
u:
	aJ = ab
	bc = s
	aK = v
	goto B
v:
	ba = 0
	goto w
x:
	bb = -1
	goto y
z:
	aI = 0
	goto A
D:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ar
	aN = j
	goto E
F:
	J = 0
	co = m.G1
	if co == 2 {
		goto az
	}
	d = Y
	p = 18088272
	y = J
	aO = J
aA:
	cx = m.G1
	if cx == 2 {
		goto aB
	}
	ai = J
aC:
	cE = m.G1
	if cE != 0 {
		goto aD
	}
	q = base.B2i32(d == 0)
aE:
	cF = m.G1
	if cF == 0 {
		goto aF
	}
	aR = J
	L = y
	N = q
aG:
	cH = m.G1
	if cH == 0 {
		goto aH
	}
aI:
	cI = m.G1
	aT = 0
	if base.B2i32(cI == aT)|base.B2i32(ai == aT) != 0 {
		goto aJ
	}
aK:
	cK = m.G1
	if cK == 0 {
		goto aL
	}
aM:
	cL = m.G1
	if cL == 0 {
		goto aN
	}
	O = L
	P = N
d:
	cN = m.G1
	if cN == 0 {
		goto aO
	}
	ak = p
aP:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(ai == 1) != 0 {
		goto aQ
	}
aR:
	cR = m.G1
	if cR == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a2 = 1
	c1 = m.G1
	if c1 == a2 {
		S = I
		T = n
		U = o
		W = B
		X = C
		V = a2
		goto c
	}
	R = a1
	goto G
az:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	cu = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(K)+12))
	d = ct
	p = cu
	y = cw
	aO = cv
	goto aA
g:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = a0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aY
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	a1 = 0
	goto f
aB:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	ai = cD
	goto aC
aD:
	q = aO
	goto aE
aF:
	if q != 0 {
		O = y
		P = q
		goto d
	}
	if d&3 != 0 {
		O = y
		P = q
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if cG&31 != 12 {
		O = y
		P = q
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aQ = aP & -2
	aR = aQ
	L = aP
	N = aQ
	goto aG
aH:
	aj = aR
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == aj {
		goto aM
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aj+52)))
	if aS != 0 {
		aj = aS
		goto aT
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4018(m, N, p)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aX = p
		aY = L
		aZ = N
		a0 = 0
		goto g
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	aU = d + 20
	if L&1 != 0 {
		goto aU
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cM
aV:
	a1 = aV
	goto f
aU:
	aV = aU
	goto aV
aO:
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	ak = cO
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn4019(m, d, ak)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cQ = m.G1
	if cQ == aW {
		aX = ak
		aY = O
		aZ = P
		a0 = aW
		goto g
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	c3 = Fn8185(m, R, n, o)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		S = R
		T = n
		U = o
		W = B
		X = C
		V = 2
		goto c
	}
	al = c3
	goto I
J:
	m.G0 = i + 16
	m.StepsLeft = b
	return al
L:
	a5 = 1
	m.StepsLeft = b - 1
	Fn8600(m, am, 0, a5)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == a5 {
		S = am
		T = a3
		U = a4
		W = a8
		X = bd
		V = 3
		goto c
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8266(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a2, a3, a4, a5, a6, t, a7, a8, a9, ba, bb, c, S, T, U int32
	var V, bc, bd, be, bf, bg, bh, bi, h, bj, ap, u, bk, bl, bm, bn int32
	var bo, v, bp, bq, br, bs, bt, d, w, x, aq, ar, bu, bv, bw, bx int32
	var by, bz, bA, J, bB, bC, as, k, y, bD, bE, at, au, W, z, A int32
	var bF, K, X, Y, bG, av, bH, bI, aw, bJ, ax, bK, L, bL, B, C int32
	var D, bM, ay, bN, bO, az, aA, aB, bP, bQ, bR, Z, bS, bT, bU, aa int32
	var ab, ac, ad, bV, bW, bX, bY, bZ, b0, E, b1, b2, b3, aC, b4, f int32
	var b5, aD, aE, i, N, j, b6, g, b7, b8, b9, aF, ca, ae, cb, O int32
	var cc, cd, ce, af, cf, P, cg, ch, ci, aG, Q, F, cj, ck, G, cl int32
	var aH, cm, aI, cn, co, cp, cq, cr, ag, cs, ct, cu, R, ah, aJ, cv int32
	var cw, cx, cy, cz, cA, cB, aK, cC, cD, ai, cE, aL, cF, cG, aM, cH int32
	var cI, cJ, cK, cL, cM, cN, aj, cO, cP, cQ, aN, cR, ak, cS, aO, cT int32
	var aP, aQ, e, al, am, cU, cV, aR, an, cW, aS, cX, cY, cZ, c0, c1 int32
	var aT, c2, c3, H, aU, c4, c5, c6, c7, c8, c9, da, aV, db, dc, ao int32
	var dd, aW, de, df, aX, dg, dh, di, dj, dk, dl, dm, aY, dn, do, dp int32
	var aZ, dq, a0, a1, dr, l, n, o, p, q, r, ds, dt, du, dv, dw int32
	var dx, I, dy, dz, dA int32
	s = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	c = l0
	S = s
	T = s
	U = s
	V = s
i:
	bc = m.G1
	if bc == 2 {
		goto j
	}
	h = s
k:
	bj = m.G1
	ap = 0
	if base.B2i32(bj == ap)|base.B2i32(h == ap) != 0 {
		goto l
	}
	f = T
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	i = S
	N = U
	j = V
o:
	b6 = m.G1
	if b6 == 0 {
		goto p
	}
	g = N
q:
	b7 = m.G1
	if b7 == 0 {
		goto r
	}
s:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	ae = c
u:
	cb = m.G1
	if cb == 0 {
		Q = ae
		F = g
		goto b
	}
	O = ae
v:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	af = O
x:
	cf = m.G1
	if cf == 0 {
		Q = af
		F = g
		goto b
	}
	P = af
y:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	aG = P
A:
	Q = aG
	F = g
b:
	cj = m.G1
	if cj == 0 {
		goto B
	}
	G = Q
C:
	cl = m.G1
	if G != 0 {
		goto D
	}
	aH = 1
E:
	if aH != 0 {
		goto F
	}
	aO = G
G:
	cT = m.G1
	if cT == 0 {
		goto H
	}
	e = aO
	al = i
	am = f
I:
	cU = m.G1
	if cU == 0 {
		goto J
	}
	an = al
K:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	a0 = an
M:
	a1 = a0
N:
	dr = m.G1
	if dr == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 20
	a6 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = a7
	S = bb
	T = a8
	U = a9
	V = ba
	goto i
a:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = r
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = q
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 20
	m.StepsLeft = b
	return 0
j:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	h = bi
	goto k
l:
	u = 0
	bk = m.G1
	if bk == 2 {
		goto P
	}
	d = c
	w = u
	x = u
	aq = u
	ar = u
Q:
	bu = m.G1
	if bu == 2 {
		goto R
	}
	J = u
S:
	bB = m.G1
	if bB == 0 {
		goto T
	}
	k = aq
	y = ar
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	W = w
	z = x
	A = k
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	Y = W
Y:
	bG = m.G1
	av = 0
	if base.B2i32(bG == av)|base.B2i32(J == av) != 0 {
		goto Z
	}
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	aw = Y
ac:
	bJ = m.G1
	if bJ == 0 {
		goto ad
	}
	B = aw
	C = z
	D = A
c:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(J == 1) != 0 {
		goto ae
	}
af:
	bO = m.G1
	if bO == 0 {
		goto ag
	}
	az = B
	aA = C
	aB = D
ah:
	bP = m.G1
	if bP == 0 {
		goto ai
	}
	Z = az
aj:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(J == 2) != 0 {
		goto ak
	}
al:
	bU = m.G1
	if bU == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b4 = m.G1
	if b4 == 1 {
		l = c
		n = S
		o = T
		p = U
		q = V
		r = 0
		goto a
	}
	f = aC
	goto m
P:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	br = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = bp
	w = bq
	x = bt
	aq = br
	ar = bs
	goto Q
d:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ad
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ab
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 20
	aC = 0
	goto e
R:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	J = bA
	goto S
T:
	bC = m.G0
	as = bC - 16
	m.G0 = as
	k = base.B2i32(d == 0)
	y = as
	goto U
V:
	if k != 0 {
		B = w
		C = x
		D = k
		goto c
	}
	if d&3 != 0 {
		B = w
		C = x
		D = k
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE&31 != 12 {
		B = w
		C = x
		D = k
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+16)))
	au = at & -2
	W = au
	z = at
	A = au
	goto W
X:
	K = W
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 18084720 {
		aw = K
		goto ac
	}
	X = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if X != 0 {
		K = X
		goto an
	}
	Y = X
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4018(m, A, 18084720)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		aa = Y
		ab = z
		ac = A
		ad = 0
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ax = d + 20
	if z&1 == 0 {
		goto ao
	}
	L = ax
ap:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(L+28))))
	if bL&14336 == 6144 {
		az = L
		aA = z
		aB = A
		goto ah
	}
	m.G0 = y + 16
	aC = L
	goto e
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(ax)))
	L = bK
	goto ap
ae:
	m.StepsLeft = b - 1
	Fn4019(m, d, 16877133)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bN = m.G1
	if bN == ay {
		aa = B
		ab = C
		ac = D
		ad = ay
		goto d
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bQ = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bR = Fn6056(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	Z = bQ
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3992(m, Z, 16995125, y)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		aa = Z
		ab = aA
		ac = aB
		ad = 2
		goto d
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aD = f + 28
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	i = aD
	N = aE
	j = aE & 16384
	goto o
p:
	if j != 0 {
		Q = c
		F = N
		goto b
	}
	g = int32(uint32(N)>>11)&7 - 1
	goto q
r:
	switch g {
	case 0:
	case 1:
		O = c
		goto v
	default:
		P = c
		goto y
	}
	goto s
t:
	m.StepsLeft = b - 1
	b9 = Fn8214(m, c)
	a = m.M
	b = m.StepsLeft
	aF = 1
	ca = m.G1
	if ca == aF {
		l = c
		n = i
		o = f
		p = g
		q = j
		r = aF
		goto a
	}
	ae = b9
	goto u
w:
	m.StepsLeft = b - 1
	cd = Fn8231(m, O)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		l = O
		n = i
		o = f
		p = g
		q = j
		r = 2
		goto a
	}
	af = cd
	goto x
z:
	m.StepsLeft = b - 1
	ch = Fn8232(m, P)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		l = P
		n = i
		o = f
		p = g
		q = j
		r = 3
		goto a
	}
	aG = ch
	goto A
B:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	G = base.B2i32(ck&14336 != 2048)
	goto C
D:
	aH = cl
	goto E
F:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 4) != 0 {
		goto aq
	}
	ak = G
ar:
	cS = m.G1
	if cS == 0 {
		goto as
	}
	aO = ak
	goto G
aq:
	aI = 0
	cn = m.G1
	if cn == 2 {
		goto at
	}
	R = 16935953
	ah = 3
	aJ = aI
au:
	cv = m.G1
	if cv == 2 {
		goto av
	}
	aK = aI
aw:
	cC = m.G1
	if cC == 0 {
		goto ax
	}
	ai = aJ
ay:
	cE = m.G1
	aL = 0
	if base.B2i32(cE == aL)|base.B2i32(aK == aL) != 0 {
		goto az
	}
	aM = R
aA:
	cH = m.G1
	if cH == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		l = G
		n = i
		o = f
		p = F
		q = j
		r = 4
		goto a
	}
	ak = aN
	goto ar
at:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	ct = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	R = cs
	ah = ct
	aJ = cu
	goto au
aC:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = R
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	aN = 0
	goto f
av:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aK = cB
	goto aw
ax:
	cD = *(*int32)(unsafe.Add(a, _consts[16]))
	ai = cD
	goto ay
az:
	m.StepsLeft = b - 1
	cF = Fn7551(m, ai, R, ah, 2)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aC
	}
	aM = cF
	goto aA
aB:
	aN = aM
	goto f
as:
	m.StepsLeft = b
	return ak
H:
	aP = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aQ = 2
	e = aP
	al = aQ
	am = base.B2i32(aP == aQ)
	goto I
J:
	if am != 0 {
		a1 = al
		goto N
	}
	if e == 0 {
		goto aD
	}
	if e&3 != 0 {
		goto aE
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = base.B2i32(cV&31 == 5)
	if aR == 0 {
		goto aF
	}
	an = aR
	goto K
aD:
	m.StepsLeft = b
	return e
aE:
	m.StepsLeft = b
	return e
aF:
	m.StepsLeft = b
	return e
L:
	aS = 0
	cX = m.G1
	if cX == 2 {
		goto aG
	}
	H = e
	aU = aS
aH:
	c4 = m.G1
	if c4 == 2 {
		goto aI
	}
	aV = aS
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	ao = aU
aL:
	dd = m.G1
	aW = 0
	if base.B2i32(dd == aW)|base.B2i32(aV == aW) != 0 {
		goto aM
	}
	aX = H
aN:
	dg = m.G1
	if dg == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dq = m.G1
	if dq == 1 {
		l = e
		n = an
		o = am
		p = F
		q = j
		r = 5
		goto a
	}
	a0 = aZ
	goto M
aG:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	H = c2
	aU = c3
	goto aH
aP:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = H
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = ao
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	aZ = 0
	goto g
aI:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aV = da
	goto aJ
aK:
	m.StepsLeft = b - 1
	dc = Fn6056(m, H)
	a = m.M
	b = m.StepsLeft
	ao = dc
	goto aL
aM:
	m.StepsLeft = b - 1
	de = Fn7556(m, ao, H)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aP
	}
	aX = de
	goto aN
aO:
	aZ = aX
	goto g
O:
	m.StepsLeft = b
	return a1
}
func Fn8277(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, by, bz, bA, bB, bC, G, bD, bE, bF, H, aK, ai, bG, bH, bI int32
	var bJ, bK, bL, bM, p, bN, bO, aL, d, bP, aM, q, bQ, bR, bS, bT int32
	var bU, r, bV, bW, bX, bY, bZ, g, s, t, aN, aO, b0, b1, b2, b3 int32
	var b4, b5, b6, I, b7, b8, aP, o, u, b9, ca, aQ, aR, aj, v, w int32
	var cb, J, ak, al, cc, aS, cd, ce, aT, cf, aU, cg, K, ch, x, y int32
	var z, ci, aV, cj, ck, aW, aX, aY, cl, cm, cn, am, co, cp, cq, an int32
	var ao, ap, aq, cr, cs, ct, cu, cv, cw, A, cx, cy, cz, aZ, cA, ar int32
	var cB, L, B, cC, a0, cD, cE, N, cF, a1, a2, as, cG, a3, cH, cI int32
	var cJ, cK, cL, at, cM, a4, cN, cO, cP, cQ, cR, cS, cT, a5, cU, a6 int32
	var cV, O, cW, a7, a8, cX, cY, h, cZ, a9, ba, bb, c0, bc, c1, c2 int32
	var c3, c4, c5, c6, c7, au, c8, c9, da, av, db, aw, dc, bd, dd, be int32
	var k, de, P, df, ax, bf, bg, bh, bi, bj, dg, ay, dh, di, dj, dk int32
	var dl, Q, dm, dn, do, dp, c, i, bk, bl, dq, dr, ds, dt, du, dv int32
	var dw, C, dx, dy, az, R, S, dz, bm, bn, bo, aA, dA, bp, dB, dC int32
	var aB, dD, e, T, dE, D, dF, dG, U, dH, aC, dI, dJ, aD, dK, l int32
	var dL, dM, dN, aE, dO, dP, dQ, bq, aF, dR, V, W, X, Y, dS, dT int32
	var dU, dV, dW, dX, Z, dY, dZ, d0, br, d1, bs, f, d2, d3, d4, d5 int32
	var E, aa, ab, ac, d6, d7, d8, d9, ea, eb, ad, ec, ed, ee int32
	var ef, aG, bt, bu, aH, bv, ae, af, F, eg, eh, n, bw, bx, j, aI int64
	var aJ, ag int64
	ah = 0
	by = m.G1
	if by == 2 {
		goto n
	}
	H = l0
	aK = ah
	ai = ah
	aG = 0
o:
	bG = m.G1
	if bG == 2 {
		goto p
	}
	p = ah
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	d = aK
s:
	bP = m.G1
	aM = 0
	if base.B2i32(bP == aM)|base.B2i32(p == aM) != 0 {
		goto t
	}
	ar = H
u:
	cB = m.G1
	if cB == 0 {
		goto v
	}
	L = ar
	B = ai
	aH = aG
w:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
y:
	cE = m.G1
	if cE == 0 {
		goto z
	}
	N = L
	ae = aH
A:
	cF = m.G1
	if cF == 0 {
		goto B
	}
	as = N
	F = ae
C:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(p == 2) != 0 {
		goto D
	}
	aw = as
E:
	dc = m.G1
	if dc == 0 {
		k = aw
		aJ = F
		goto i
	}
	bd = aw
	aI = F
F:
	dd = m.G1
	if dd != 0 {
		goto G
	}
	be = base.I32_wrap_i64(aI)
H:
	k = be
	aJ = aI
i:
	de = m.G1
	if de != 0 {
		goto I
	}
	P = base.B2i32(k&1 == 0)
J:
	df = m.G1
	if df == 0 {
		goto K
	}
	bj = P
L:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(p == 3) != 0 {
		goto M
	}
	bs = k
N:
	f = bs
O:
	d2 = m.G1
	if d2 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	ef = *(*int64)(unsafe.Add(a, uint32(G)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = bD
	aK = bF
	ai = bE
	aG = ef
	goto o
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = ac
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ab
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	m.StepsLeft = b
	return 0
p:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	p = bM
	goto q
r:
	bO = m.G0
	aL = bO - 32
	m.G0 = aL
	d = aL
	goto s
t:
	q = 0
	bQ = m.G1
	if bQ == 2 {
		goto Q
	}
	g = H
	s = q
	t = q
	aN = q
	aO = q
R:
	b0 = m.G1
	if b0 == 2 {
		goto S
	}
	I = q
T:
	b7 = m.G1
	if b7 == 0 {
		goto U
	}
	o = aN
	u = aO
V:
	b9 = m.G1
	if b9 == 0 {
		goto W
	}
	aj = s
	v = t
	w = o
X:
	cb = m.G1
	if cb == 0 {
		goto Y
	}
	al = aj
Z:
	cc = m.G1
	aS = 0
	if base.B2i32(cc == aS)|base.B2i32(I == aS) != 0 {
		goto aa
	}
ab:
	ce = m.G1
	if ce == 0 {
		goto ac
	}
	aT = al
ad:
	cf = m.G1
	if cf == 0 {
		goto ae
	}
	x = aT
	y = v
	z = w
d:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(I == 1) != 0 {
		goto af
	}
ag:
	ck = m.G1
	if ck == 0 {
		goto ah
	}
	aW = x
	aX = y
	aY = z
ai:
	cl = m.G1
	if cl == 0 {
		goto aj
	}
	am = aW
ak:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(I == 2) != 0 {
		goto al
	}
am:
	cq = m.G1
	if cq == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cA = m.G1
	if cA == 1 {
		aa = H
		ab = ai
		ag = aG
		ac = 0
		goto a
	}
	ar = aZ
	goto u
Q:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 20
	bU = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	g = bV
	s = bW
	t = bZ
	aN = bX
	aO = bY
	goto R
e:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aq
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ao
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 20
	aZ = 0
	goto j
S:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	I = b6
	goto T
U:
	b8 = m.G0
	aP = b8 - 16
	m.G0 = aP
	o = base.B2i32(g == 0)
	u = aP
	goto V
W:
	if o != 0 {
		x = s
		y = t
		z = o
		goto d
	}
	if g&3 != 0 {
		x = s
		y = t
		z = o
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if ca&31 != 12 {
		x = s
		y = t
		z = o
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aR = aQ & -2
	aj = aR
	v = aQ
	w = aR
	goto X
Y:
	J = aj
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 18084720 {
		aT = J
		goto ad
	}
	ak = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if ak != 0 {
		J = ak
		goto ao
	}
	al = ak
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4018(m, w, 18084720)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		an = al
		ao = v
		ap = w
		aq = 0
		goto e
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aU = g + 20
	if v&1 == 0 {
		goto ap
	}
	K = aU
aq:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(K+28))))
	if ch&14336 == 6144 {
		aW = K
		aX = v
		aY = w
		goto ai
	}
	m.G0 = u + 16
	aZ = K
	goto j
ap:
	cg = *(*int32)(unsafe.Add(a, uint32(aU)))
	K = cg
	goto aq
af:
	m.StepsLeft = b - 1
	Fn4019(m, g, 16877133)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cj = m.G1
	if cj == aV {
		an = x
		ao = y
		ap = z
		aq = aV
		goto e
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cm = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	cn = Fn6056(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u))) = cn
	am = cm
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3992(m, am, 16995125, u)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		an = am
		ao = aX
		ap = aY
		aq = 2
		goto e
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bt = 2000000001
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(d))) = bt
	L = d + 24
	B = d + 8
	aH = bu
	goto w
x:
	m.StepsLeft = b - 1
	Fn8295(m, L, B, d)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cD = m.G1
	if cD == a0 {
		aa = L
		ab = B
		ag = aH
		ac = a0
		goto a
	}
	goto y
z:
	bv = *(*int64)(unsafe.Add(a, uint32(d)+24))
	N = base.B2i32(bv&1 == 0)
	ae = bv
	goto A
B:
	if N != 0 {
		bd = N
		aI = ae
		goto F
	}
	af = ae >> 1
	a1 = base.B2i32(2147483647 < uint64(af+1073741824))
	if a1 != 0 {
		as = a1
		F = af
		goto C
	}
	a2 = 1
	k = base.I32_wrap_i64(af)<<(uint(a2)%32) | a2
	aJ = af
	goto i
D:
	a3 = 0
	cH = m.G1
	if cH == 2 {
		goto ar
	}
	n = F
	a4 = a3
	bw = 0
as:
	cN = m.G1
	if cN == 2 {
		goto at
	}
	a5 = a3
au:
	cU = m.G1
	if cU == 0 {
		goto av
	}
	O = a4
	j = bw
aw:
	cW = m.G1
	a7 = 0
	if base.B2i32(cW == a7)|base.B2i32(a5 == a7) != 0 {
		goto ax
	}
	h = O
ay:
	cZ = m.G1
	if cZ == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	db = m.G1
	if db == 1 {
		aa = as
		ab = B
		ag = F
		ac = 2
		goto a
	}
	aw = av
	goto E
ar:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 20
	cL = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cL)))
	eg = *(*int64)(unsafe.Add(a, uint32(at)))
	eh = *(*int64)(unsafe.Add(a, uint32(at)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(at)+8))
	n = eg
	a4 = cM
	bw = eh
	goto as
aA:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int64)(unsafe.Add(a, uint32(au))) = n
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(au)+12)) = j
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	av = 0
	goto f
at:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a5 = cT
	goto au
av:
	if !(uint64(n+1073741824) <= 2147483647) {
		bx = n >> 63
		cV = *(*int32)(unsafe.Add(a, _consts[22]))
		O = cV
		j = bx ^ n - bx
		goto aw
	}
	a6 = 1
	av = base.I32_wrap_i64(n)<<(uint(a6)%32) | a6
	goto f
ax:
	a8 = 1
	m.StepsLeft = b - 1
	cX = Fn3251(m, O, 2, a8)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == a8 {
		goto aA
	}
	h = cX
	goto ay
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a9&16384 != 0 {
		goto aB
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(c0))) = j
	if 4294967296 <= uint64(j) {
		goto aC
	}
	bc = base.B2i32(base.I32_wrap_i64(j) != 0)
aD:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bc
aE:
	if n < 0 {
		goto aF
	}
aG:
	av = h
	goto f
aB:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = j
	if base.I32_wrap_i64(j) != 0 {
		goto aH
	}
	ba = 0
aI:
	if 4294967296 <= uint64(j) {
		goto aJ
	}
	bb = ba
aK:
	*(*int32)(unsafe.Add(a, uint32(h))) = a9&-16744449 | bb
	goto aE
aH:
	ba = 32768
	goto aI
aJ:
	bb = 65536
	goto aK
aC:
	bc = 2
	goto aD
aF:
	c1 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c1 & -8193
	goto aG
G:
	be = bd
	goto H
I:
	P = B
	goto J
K:
	if P != 0 {
		bi = P
		goto k
	}
	ax = k >> 1
	bf = 1000000000
	bg = base.I32_div_s(ax, bf)
	if bg*bf != ax {
		bi = ax
		goto k
	}
	bh = 1
	f = bg<<(uint(bh)%32) | bh
	goto O
k:
	bj = bi
	goto L
M:
	ay = 0
	dh = m.G1
	if dh == 2 {
		goto aL
	}
	c = k
	i = 2000000001
	bk = ay
	bl = ay
aM:
	dq = m.G1
	if dq == 2 {
		goto aN
	}
	C = ay
aO:
	dx = m.G1
	if dx == 0 {
		goto aP
	}
	R = bk
	S = bl
aQ:
	dz = m.G1
	if dz == 0 {
		goto aR
	}
	aA = R
aS:
	dA = m.G1
	bp = 0
	if base.B2i32(dA == bp)|base.B2i32(C == bp) != 0 {
		goto aT
	}
	aB = i
aU:
	dD = m.G1
	if dD == 0 {
		aF = aB
		goto l
	}
	e = aB
	T = aA
g:
	dE = m.G1
	if dE != 0 {
		goto aV
	}
	D = base.B2i32(e == 0)
aW:
	dF = m.G1
	if dF == 0 {
		goto aX
	}
	U = e
aY:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(C == 1) != 0 {
		goto aZ
	}
	aD = U
a0:
	dK = m.G1
	if dK == 0 {
		aF = aD
		goto l
	}
	l = aD
h:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(C == 2) != 0 {
		goto a1
	}
	aE = c
a2:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(C == 3) != 0 {
		goto a3
	}
	bq = l
a4:
	aF = bq
l:
	dR = m.G1
	if dR == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d1 = m.G1
	if d1 == 1 {
		aa = k
		ab = bj
		ag = aJ
		ac = 3
		goto a
	}
	bs = br
	goto N
aL:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 16
	dl = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(Q)))
	dn = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	do = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = dm
	i = dp
	bk = dn
	bl = do
	goto aM
b:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = Y
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = S
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	br = 0
	goto m
aN:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	C = dw
	goto aO
aP:
	dy = m.G0
	az = dy - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = i
	R = base.B2i32(c == 0)
	S = az
	goto aQ
aR:
	if R != 0 {
		e = i
		T = R
		goto g
	}
	bm = c & 3
	if bm != 0 {
		e = i
		T = bm
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = base.B2i32(bn&31 != 14)
	if bn&31 != 14 {
		e = i
		T = bo
		goto g
	}
	aA = bo
	goto aS
aT:
	m.StepsLeft = b - 1
	dB = Fn3504(m, c, i)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		V = c
		W = i
		X = aA
		Y = 0
		goto b
	}
	aB = dB
	goto aU
aV:
	D = T
	goto aW
aX:
	if D != 0 {
		l = e
		goto h
	}
	if e&3 != 0 {
		l = e
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	if dG&31 != 4 {
		l = e
		goto h
	}
	U = S + 12
	goto aY
aZ:
	aC = 1
	m.StepsLeft = b - 1
	dI = Fn8711(m, c, 3729, aC, U)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == aC {
		V = c
		W = U
		X = D
		Y = aC
		goto b
	}
	aD = dI
	goto a0
a1:
	m.StepsLeft = b - 1
	dM = Fn6091(m, c, 15, 16851730, 16831946)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		V = c
		W = l
		X = D
		Y = 2
		goto b
	}
	aE = dM
	goto a2
a3:
	m.StepsLeft = b - 1
	dP = Fn6878(m, aE, l)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		V = aE
		W = l
		X = D
		Y = 3
		goto b
	}
	bq = dP
	goto a4
a5:
	m.G0 = S + 16
	br = aF
	goto m
P:
	if f == 0 {
		E = f
		goto c
	}
	if f&3 != 0 {
		E = f
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if d3&31 != 15 {
		E = f
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d4 != 3 {
		E = f
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	E = d5
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return E
}
func Fn8505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, aT, aU, d int32
	var f, D, s, i, af, ag, ah, aV, aW, aX, aY, aZ, a0, a1, t, a2 int32
	var E, a3, ai, F, a4, aj, a5, G, u, v, a6, H, j, g, p, a7 int32
	var ak, w, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, bi, I, x int32
	var J, al, am, an, bj, bk, bl, bm, bn, bo, bp, ao, bq, br, K, bs int32
	var bt, ap, aq, y, L, N, O, P, bu, ar, as, bv, bw, at, bx, by int32
	var bz, bA, bB, bC, bD, l, bE, bF, bG, au, bH, h, bI, z, n, bJ int32
	var bK, av, aw, ax, ay, az, aA, q, A, aB, aC, bL, aD, o, B, bM int32
	var Q, R, bN, aE, bO, C, bP, aF, S, aG, aH, T, U, V, W, bQ int32
	var X, bR, bS, bT, bU, Y, Z, aa, ab, ac, ad, ae, bV, bW, bX, bY int32
	var bZ, b0, e, b1, b2, b3 int32
	r = 0
	aI = m.G1
	if aI == 2 {
		goto g
	}
	d = l0
	f = l1
	D = l2
	s = l3
	i = l4
	af = r
	ag = r
	ah = r
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	t = r
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	H = D
	j = af
	g = ag
	p = ah
l:
	a7 = m.G1
	ak = 0
	if base.B2i32(a7 == ak)|base.B2i32(t == ak) != 0 {
		goto m
	}
	h = H
n:
	bI = m.G1
	if bI == 0 {
		goto o
	}
	z = d
	n = s
p:
	bJ = m.G1
	if bJ == 0 {
		goto q
	}
	ay = z
	az = f
	aA = j
r:
	q = ay
	A = az
	aB = aA
	aC = p
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL == 0 {
		goto t
	}
	o = aB
	B = aC
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	R = B
w:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(t == 1) != 0 {
		goto x
	}
y:
	C = R
d:
	bP = m.G1
	if bP == 0 {
		goto z
	}
	aG = q
	aH = A
A:
	T = aG
	U = aH
	V = o
	W = C
e:
	bQ = m.G1
	if bQ == 0 {
		goto B
	}
	X = T
C:
	bR = m.G1
	if bR == 0 {
		goto D
	}
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(t == 2) != 0 {
		goto F
	}
a:
	bU = m.G1
	if bU == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 32
	aM = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = aN
	f = aU
	D = aO
	s = aP
	i = aQ
	af = aR
	ag = aS
	ah = aT
	goto h
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ae
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ad
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 32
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
	t = a1
	goto j
k:
	E = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[91]))
	ai = a3 + D&524287*20 + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = base.B2i32(F&256 == E)
	if F&256 == E {
		u = E
		v = a4
		goto c
	}
	aj = 1
	a5 = base.B2i32(d == 0)
	if d == 0 {
		u = aj
		v = a5
		goto c
	}
	G = d & 3
	if G != 0 {
		u = aj
		v = G
		goto c
	}
	u = base.B2i32(F&30 != 2)
	v = G
c:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	H = ai
	j = u
	g = a6
	p = v
	goto l
m:
	w = 0
	a8 = m.G1
	if a8 == 2 {
		goto H
	}
	I = d
	x = s
	J = j
	al = w
	am = w
	an = w
I:
	bj = m.G1
	if bj == 2 {
		goto J
	}
	ao = w
K:
	bq = m.G1
	if bq == 0 {
		goto L
	}
	y = x
	L = J
	N = al
	O = am
	P = an
M:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(ao == ar) != 0 {
		goto N
	}
	at = y
O:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bH = m.G1
	if bH == 1 {
		Y = d
		Z = f
		aa = H
		ab = s
		ac = j
		ad = p
		ae = 0
		goto b
	}
	h = au
	goto n
H:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+20))
	I = bd
	x = be
	J = bf
	al = bi
	am = bg
	an = bh
	goto I
Q:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = N
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	au = 0
	goto f
J:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ao = bp
	goto K
L:
	br = m.G0
	K = br - 16
	m.G0 = K
	bs = *(*int32)(unsafe.Add(a, _consts[91]))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+x&524287*20+17))))
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ap
	if J != 0 {
		goto R
	}
	aq = 53274
S:
	y = x & -1610612737
	L = aq
	N = ap
	O = K
	P = bt<<2 + 12
	goto M
R:
	aq = 53530
	goto S
N:
	as = 1
	m.StepsLeft = b - 1
	bv = Fn4458(m, N, I, L, y, as, P)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == as {
		goto Q
	}
	at = bv
	goto O
P:
	m.G0 = O + 16
	au = at
	goto f
o:
	z = base.B2i32(f == 0)
	n = h + 12
	goto p
q:
	if z != 0 {
		T = z
		U = f
		V = j
		W = p
		goto e
	}
	bK = base.B2i32(g == 0)
	if g == 0 {
		T = bK
		U = f
		V = j
		W = p
		goto e
	}
	av = g << 2
	aw = 0
	ax = base.B2i32(av == aw)
	if ax == aw {
		goto T
	}
U:
	ay = n
	az = g
	aA = ax
	goto r
T:
	base.MemoryCopy(m, n, f+12, av)
	goto U
t:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	o = aD
	B = base.B2i32(aD == 0)
	goto u
v:
	if B != 0 {
		C = B
		goto d
	}
	Q = o & 3
	if Q != 0 {
		C = Q
		goto d
	}
	R = Q
	goto w
x:
	m.StepsLeft = b - 1
	Fn4466(m, h, o)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bO = m.G1
	if bO == aE {
		Y = q
		Z = A
		aa = h
		ab = n
		ac = o
		ad = R
		ae = aE
		goto b
	}
	goto y
z:
	aF = q + 4
	S = A - 1
	if S != 0 {
		q = aF
		A = S
		aB = o
		aC = C
		goto s
	}
	aG = aF
	aH = S
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(n+g<<2))) = i
	X = base.B2i32(i == 0)
	goto C
D:
	if X != 0 {
		goto a
	}
	if i&3 != 0 {
		goto a
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn4466(m, h, i)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		Y = X
		Z = U
		aa = h
		ab = n
		ac = V
		ad = W
		ae = 2
		goto b
	}
	goto a
G:
	m.StepsLeft = b
	return h
}
func Fn8550(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ax, ay, az, aA, aB, e, aC, aD, aE, aF, aG, aH, aI, aJ, l int32
	var U, V, W, X, Y, Z, aa, aK, aL, aM, aN, aO, aP, aQ, u, aR int32
	var aS, ab, ac, n, o, c, v, i, w, h, aT, ad, aU, aV, j, aW int32
	var aX, H, aY, ae, af, I, x, aZ, J, a0, a1, a2, a3, a4, ag, a5 int32
	var a6, ah, ai, a7, a8, a9, ba, bb, bc, bd, aj, be, bf, ak, bg, y int32
	var z, bh, bi, al, A, bj, am, bk, bl, an, K, bm, bn, bo, bp, bq int32
	var br, bs, ao, bt, bu, bv, ap, aq, bw, d, bx, by, bz, bA, ar, k int32
	var B, bB, L, bC, bD, p, C, q, bE, bF, bG, as, bH, bI, at, r int32
	var D, E, au, bJ, av, F, G, N, bK, s, t, aw, bL, bM, O, P int32
	var Q, R, S, T, bN, bO, bP, bQ, bR, bS, f, bT, bU, bV int32
	g = 0
	ax = m.G1
	if ax == 2 {
		goto h
	}
	l = l0
	U = l1
	V = g
	W = g
	X = g
	Y = g
	Z = g
	aa = g
i:
	aK = m.G1
	if aK == 2 {
		goto j
	}
	u = g
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	ac = V
	n = aa
m:
	o = U
	c = ac
	v = W
	i = X
	w = Y
	h = Z
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	ad = 0
	if base.B2i32(aT == ad)|base.B2i32(u == ad) != 0 {
		goto n
	}
	j = o
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	H = v
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
	I = H
	x = w
s:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(u == 1) != 0 {
		goto t
	}
	d = i
u:
	bx = m.G1
	if bx == 0 {
		goto v
	}
	k = I
	B = h
w:
	bB = m.G1
	if bB == 0 {
		goto x
	}
	p = d
	C = x
	q = B
y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(u == 2) != 0 {
		goto z
	}
	as = C
A:
	bH = m.G1
	if bH == 0 {
		goto B
	}
	at = k
C:
	r = at
	D = p
	E = q
a:
	if r != 0 {
		goto D
	}
	au = c + 16
E:
	bJ = m.G1
	if bJ != 0 {
		goto F
	}
	av = au
G:
	F = D
	G = E
	N = av
d:
	bK = m.G1
	if bK == 0 {
		goto H
	}
I:
	bM = m.G1
	if bM == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 32
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = aC
	U = aJ
	V = aD
	W = aE
	X = aF
	Y = aG
	Z = aH
	aa = aI
	goto i
b:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = T
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = n
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 32
	m.StepsLeft = b
	return 0
j:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	u = aQ
	goto k
l:
	aS = m.G0
	ab = aS - 16
	m.G0 = ab
	ac = l
	n = ab
	goto m
n:
	m.StepsLeft = b - 1
	aU = Fn8548(m, c, o)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		O = o
		P = v
		Q = i
		R = w
		S = h
		T = 0
		goto b
	}
	j = aU
	goto o
p:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	H = base.B2i32(aX&1 == 0)
	goto q
r:
	if H == 0 {
		goto K
	}
L:
	F = i
	G = h
	N = c + 16
	goto d
M:
	I = af
	x = ae
	goto s
K:
	ae = c + 96
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af != 0 {
		goto M
	}
	goto L
t:
	J = 0
	a0 = m.G1
	if a0 == 2 {
		goto N
	}
	ah = J
	ai = J
O:
	a7 = m.G1
	if a7 == 2 {
		goto P
	}
	aj = J
Q:
	be = m.G1
	if be == 0 {
		goto R
	}
	y = ah
	z = ai
S:
	bh = m.G1
	if bh == 0 {
		goto T
	}
	A = y
U:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)|base.B2i32(aj == am) != 0 {
		goto V
	}
	an = A
W:
	K = an
e:
	bm = m.G1
	if bm == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	bw = m.G1
	if bw == aq {
		O = j
		P = I
		Q = i
		R = x
		S = h
		T = aq
		goto b
	}
	d = ap
	goto u
N:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 8
	a4 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = a5
	ai = a6
	goto O
Y:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = z
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 8
	ap = 0
	goto f
P:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	aj = bd
	goto Q
R:
	bf = m.G0
	ak = bf - 16
	m.G0 = ak
	bg = *(*int32)(unsafe.Add(a, _consts[81]))
	y = bg
	z = ak
	goto S
T:
	if y == 0 {
		goto Z
	}
	bi = *(*int32)(unsafe.Add(a, _consts[82]))
	if bi == 0 {
		K = y
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = al
	A = al
	goto U
Z:
	K = 18708096
	goto e
V:
	m.StepsLeft = b - 1
	bk = Fn8864(m, A)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto Y
	}
	an = bk
	goto W
X:
	m.G0 = z + 16
	ap = K
	goto f
v:
	if d == 0 {
		goto g
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if by != 0 {
		goto g
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if bz == 0 {
		F = d
		G = h
		N = c + 16
		goto d
	}
g:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ar = 0
	k = ar
	B = base.B2i32(bA&1 == ar)
	goto w
x:
	if B != 0 {
		r = k
		D = d
		E = B
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	bC = base.B2i32(L == 0)
	if L == 0 {
		r = k
		D = d
		E = bC
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	p = bD
	C = L
	q = n + 12
	goto y
z:
	m.StepsLeft = b - 1
	bF = Fn7463(m, C, p, q)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		O = j
		P = k
		Q = p
		R = C
		S = q
		T = 2
		goto b
	}
	as = bF
	goto A
B:
	if as == 0 {
		r = k
		D = p
		E = q
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	at = bI
	goto C
D:
	au = r
	goto E
F:
	av = c
	goto G
H:
	s = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if s != 0 {
		goto aa
	}
ab:
	goto I
aa:
	t = *(*int32)(unsafe.Add(a, _consts[92]))
	aw = base.B2i32(s != t)
	if s != t {
		o = j
		c = s
		v = t
		i = F
		w = aw
		h = G
		goto c
	}
	bL = base.B2i32(l == t)
	if l == t {
		o = j
		c = s
		v = bL
		i = F
		w = aw
		h = G
		goto c
	}
	goto ab
J:
	m.G0 = n + 16
	m.StepsLeft = b
	return j
}
func Fn8624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, an, ao, ap, aq, ar, f, as, at, au, av, aw, ax, q, r, c int32
	var H, s, I, ay, az, aA, aB, aC, aD, aE, t, aF, aG, u, h, d int32
	var J, aH, K, i, k, l, L, j, v, N, n, aI, O, P, aJ, Q int32
	var R, aK, S, aL, T, w, U, V, x, y, W, X, z, aM, Y, A int32
	var B, C, o, aN, Z, aa, aO, aP, D, aQ, ab, ac, aR, ad, aS, aT int32
	var aU, aV, aW, ae, aX, aY, E, af, aZ, a0, a1, a2, a3, a4, a5, ag int32
	var a6, a7, p, a8, F, G, a9, ah, ba, bb, bc, bd, be, bf, bg, bh int32
	var ai, bi, bj, bk, aj, bl, bm, ak, al, am, bn, bo, bp, bq, br, bs int32
	var g, bt, bu, bv int32
	e = 0
	an = m.G1
	if an == 2 {
		goto c
	}
	q = l0
	r = l1
	c = l2
	H = e
	s = e
	I = e
d:
	ay = m.G1
	if ay == 2 {
		goto e
	}
	t = e
f:
	aF = m.G1
	if aF == 0 {
		goto g
	}
	h = H
	d = I
	J = e
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	C = h
	o = s
j:
	aN = m.G1
	Z = 0
	if base.B2i32(aN == Z)|base.B2i32(t == Z) != 0 {
		goto k
	}
	D = C
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	ab = D
	ac = o
n:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(t == 1) != 0 {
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
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 24
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+20))
	q = as
	r = at
	c = au
	H = av
	s = ax
	I = aw
	goto d
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = am
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = al
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 24
	m.StepsLeft = b
	return 0
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	t = aE
	goto f
g:
	aG = m.G0
	u = aG - 16
	m.G0 = u
	h = u
	d = u
	J = base.B2i32(0 < c)
	goto h
i:
	if J == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	if 1073741824 <= uint32(c) {
		ab = h
		ac = s
		goto n
	}
	K = c & 3
	i = h - (c<<2+15)&-16
	m.G0 = i
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 4 <= uint32(c) {
		goto s
	}
	U = k
	V = e
t:
	x = i + V<<2
	y = U
	W = K
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 4
	z = y + X
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	Y = W - 1
	if Y != 0 {
		x = x + X
		y = z
		W = Y
		goto u
	}
	A = z
	B = i
b:
	C = A
	o = B
	goto j
r:
	A = h
	B = 0
	goto b
s:
	l = 0
	L = e
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = k + l
	v = 4
	N = j + v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	n = i + l
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	O = 8
	P = j + O
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(n+v))) = aJ
	Q = 12
	R = j + Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	aK = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(n+O))) = aK
	S = 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j + S
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(n+Q))) = aL
	T = l + S
	w = L + v
	if c&1073741820 != w {
		l = T
		L = w
		goto v
	}
	if K == 0 {
		A = k
		B = i
		goto b
	}
	U = k + T
	V = w
	goto t
k:
	aa = 1
	m.StepsLeft = b - 1
	aO = Fn8648(m, q, r, c, o, aa)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == aa {
		ak = C
		al = o
		am = 0
		goto a
	}
	D = aO
	goto l
m:
	m.G0 = d + 16
	m.StepsLeft = b
	return D
o:
	ad = 0
	aS = m.G1
	if aS == 2 {
		goto w
	}
	E = 4
	af = ad
x:
	aZ = m.G1
	if aZ == 2 {
		goto y
	}
	ag = ad
z:
	a6 = m.G1
	if a6 == 0 {
		goto A
	}
	F = E
	G = af
B:
	a9 = m.G1
	ah = 0
	if base.B2i32(a9 == ah)|base.B2i32(ag == ah) != 0 {
		goto C
	}
D:
	bb = m.G1
	if bb == 0 {
		goto E
	}
F:
	aj = 1
	bl = m.G1
	if bl == aj {
		ak = ab
		al = ac
		am = aj
		goto a
	}
	goto p
w:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 8
	aW = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	E = aX
	af = aY
	goto x
G:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = F
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = G
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	goto F
y:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ag = a5
	goto z
A:
	a7 = m.G0
	p = a7 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	F = a8
	G = p
	goto B
C:
	m.StepsLeft = b - 1
	Fn3992(m, F, 16958657, G)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto G
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, R, S, T, U, V, b, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, g, h, d, i, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, ao, ap, aq, ar, as int32
	var at, au, O, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, aL, P, aM, aN, Q, aO, aP, aQ, aR, aS, aT, aU, c, aV int32
	var aW, aX int32
	e = 0
	R = m.G1
	if R == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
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
	K = e
	L = e
	N = e
b:
	ao = m.G1
	if ao == 2 {
		goto c
	}
	O = e
d:
	av = m.G1
	if av == 0 {
		goto e
	}
	j = d
	k = z
	l = A
	n = B
	o = C
	p = D
	q = E
	r = F
	s = G
	t = H
	u = I
	v = J
	w = K
	x = L
	y = N
f:
	aL = m.G1
	P = 0
	if base.B2i32(aL == P)|base.B2i32(O == P) != 0 {
		goto g
	}
	Q = g
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 72
	V = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+32))
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = W
	h = X
	d = Y
	i = Z
	z = an
	A = aa
	B = ab
	C = ac
	D = ad
	E = ae
	F = af
	G = ag
	H = ah
	I = ai
	J = aj
	K = ak
	L = al
	N = am
	goto b
j:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aU)))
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
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 72
	m.StepsLeft = f
	return 0
c:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	O = au
	goto d
e:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(d+8)))
	az = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aC = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aD = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aE = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aG = *(*int32)(unsafe.Add(a, uint32(d+40)))
	aH = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aI = *(*int32)(unsafe.Add(a, uint32(d+48)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d+52)))
	aK = *(*int32)(unsafe.Add(a, uint32(d+56)))
	j = aK
	k = aJ
	l = aw
	n = ax
	o = ay
	p = az
	q = aA
	r = aB
	s = aC
	t = aD
	u = aE
	v = aF
	w = aG
	x = aH
	y = aI
	goto f
g:
	m.StepsLeft = f - 1
	aM = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, q, r, s, t, u, v, w, x, y, k, j)
	a = m.M
	f = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto j
	}
	Q = aM
	goto h
i:
	m.StepsLeft = f
	return Q
}
func Fn9255(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ag, ah, ai, aj, ak, f, al, am, an, ao, ap, aq, c, g, s int32
	var A, B, k, ar, as, at, au, av, aw, ax, t, ay, C, l, d, az int32
	var D, n, u, aA, aB, E, v, aC, F, G, e, H, o, aD, aE, w int32
	var I, J, p, aF, K, aG, aH, L, aI, aJ, N, q, O, aK, h, r int32
	var x, aL, y, P, Q, R, S, T, U, aM, V, aN, aO, aP, aQ, aR int32
	var aS, aT, W, aU, aV, aW, aX, aY, aZ, a0, X, a1, a2, z, a3, Y int32
	var Z, a4, a5, a6, a7, a8, a9, ba, bb, aa, bc, bd, be, bf, bg, ab int32
	var bh, bi, ac, ad, ae, af, bj, bk, bl, bm, bn, bo, i, bp, bq, br int32
	_ = a4
	j = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	c = l0
	g = l1
	s = l2
	A = j
	B = j
	k = j
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	t = j
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	l = A
	d = B
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	n = l
	u = j
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	e = n
	H = u
	o = k
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
o:
	aF = m.G1
	K = 0
	if base.B2i32(aF == K)|base.B2i32(t == K) != 0 {
		goto p
	}
	L = e
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	N = d
s:
	q = L
	O = N
t:
	aK = m.G1
	if aK == 0 {
		goto u
	}
v:
	h = q
	r = O
	x = o
a:
	aL = m.G1
	if aL == 0 {
		goto w
	}
	S = h
	T = r
	U = x
x:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(t == 1) != 0 {
		goto y
	}
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	m.StepsLeft = b
	return
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = al
	g = aq
	s = am
	A = an
	B = ao
	k = ap
	goto e
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = af
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ae
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	m.StepsLeft = b
	return
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	t = ax
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	l = base.B2i32(C == -1)
	d = C
	goto i
j:
	if l != 0 {
		S = l
		T = d
		U = k
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = D
	u = base.B2i32(D == 0)
	goto k
l:
	if u == 0 {
		goto B
	}
	E = c + 4
	v = *(*int32)(unsafe.Add(a, uint32(E)))
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if v != aC {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+12)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	e = G
	H = base.B2i32(G == 0)
	o = F
	goto m
B:
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	h = n
	r = d
	x = k
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(E))) = v + 32
	h = v
	r = d
	x = k
	goto a
n:
	if H != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+4)))
	w = *(*int32)(unsafe.Add(a, uint32(e+8)))
	I = aE - w
	J = e + w
	p = (-12 - J) & 31
	if uint32(I) < uint32(p) {
		goto c
	}
	if !(uint32(I-p) < 1024) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = p + w + 1024
		q = p + (J + 12)
		O = d
		goto t
	}
c:
	goto o
p:
	m.StepsLeft = b - 1
	aG = Fn9181(m, o, 1024, 32)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		ac = e
		ad = d
		ae = o
		af = 0
		goto b
	}
	L = aG
	goto q
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	N = aJ
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = q + 1024
	*(*int32)(unsafe.Add(a, uint32(c+4))) = q + 32
	goto v
w:
	y = 4
	*(*int32)(unsafe.Add(a, uint32(h+y))) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	P = g + y
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = h + 8
	if Q != 0 {
		goto D
	}
	R = 0
E:
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	m.StepsLeft = b
	return
D:
	R = (Q - y) & -32
	goto E
y:
	V = 0
	aN = m.G1
	if aN == 2 {
		goto F
	}
	W = V
G:
	aU = m.G1
	if aU == 2 {
		goto H
	}
	X = V
I:
	a1 = m.G1
	if a1 == 0 {
		goto J
	}
	z = W
K:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(X == Y) != 0 {
		goto L
	}
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
O:
	ab = 1
	bh = m.G1
	if bh == ab {
		ac = S
		ad = T
		ae = U
		af = ab
		goto b
	}
	goto z
F:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	W = aT
	goto G
P:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + aa
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = z
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + aa
	goto O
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
J:
	a2 = *(*int32)(unsafe.Add(a, _consts[62]))
	z = a2
	goto K
L:
	Z = 1
	m.StepsLeft = b - 1
	a4 = Fn9813(m, 17002014, 33, Z, z)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == Z {
		goto P
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9408(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aI, aJ, aK, aL, aM, j, aN, aO, aP, aQ, aR, aS, aT, E, l int32
	var v, w, I, x, J, aU, aV, aW, aX, aY, aZ, a0, F, a1, K, p int32
	var y, a2, L, z, q, a3, A, N, O, P, r, Q, a4, R, a5, S int32
	var T, G, U, V, a6, W, X, s, t, g, a7, a8, h, a9, Y, ba int32
	var Z, aa, bb, bc, ab, ac, u, B, bd, ad, be, bf, c, ae, bg, i int32
	var bh, af, C, bi, bj, bk, ag, f, d, e, bl, D, ah, ai, aj, ak int32
	var al, am, an, ao, bm, ap, aq, ar, as, at, au, bn, av, bo, bp, bq int32
	var br, bs, bt, bu, aw, bv, bw, bx, by, bz, bA, bB, ax, bC, bD, n int32
	var H, bE, ay, bF, bG, bH, bI, bJ, bK, bL, bM, az, bN, bO, bP, bQ int32
	var bR, aA, bS, bT, aB, aC, aD, aE, aF, aG, aH, bU, bV, bW, bX, bY int32
	var bZ, k, b0, b1, b2 int32
	_ = bF
	o = 0
	aI = m.G1
	if aI == 2 {
		goto c
	}
	E = l0
	l = l1
	v = l2
	w = o
	I = o
	x = o
	J = o
d:
	aU = m.G1
	if aU == 2 {
		goto e
	}
	F = o
f:
	a1 = m.G1
	if a1 == 0 {
		goto g
	}
	p = I
	y = J
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	z = v
	q = y
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	A = w
	N = p
l:
	O = l
	P = z
	r = N
	Q = x
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	S = O
	T = P
o:
	G = S
	U = T
	V = Q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	s = G
	t = U
	g = V
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	u = s
	B = t
t:
	bd = m.G1
	ad = 0
	if base.B2i32(bd == ad)|base.B2i32(F == ad) != 0 {
		goto u
	}
v:
	bf = m.G1
	if bf == 0 {
		f = u
		d = B
		e = g
		goto a
	}
	c = u
	ae = B
w:
	bg = m.G1
	if bg == 0 {
		goto x
	}
	f = c
	d = ae
	e = g
a:
	bl = m.G1
	if bl == 0 {
		goto y
	}
	ai = f
	aj = r
z:
	ak = ai
	al = d
	am = A
	an = aj
	ao = e
A:
	bm = m.G1
	if bm == 0 {
		goto B
	}
	ap = ak
	aq = al
	ar = am
	as = an
	at = ao
	au = q
C:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(F == 1) != 0 {
		goto D
	}
E:
	bT = m.G1
	if bT == 0 {
		goto F
	}
	m.StepsLeft = b
	return
c:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+24))
	E = aN
	l = aO
	v = aP
	w = aT
	I = aQ
	x = aR
	J = aS
	goto d
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aH
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aD
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 28
	m.StepsLeft = b
	return
e:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	F = a0
	goto f
g:
	K = *(*int32)(unsafe.Add(a, uint32(l+16)))
	p = K
	y = base.B2i32(K == 0)
	goto h
i:
	if y != 0 {
		ap = l
		aq = v
		ar = w
		as = p
		at = x
		au = y
		goto C
	}
	L = p - v
	z = base.B2i32(L == 0)
	q = L
	goto j
k:
	if z != 0 {
		ak = l
		al = z
		am = w
		an = p
		ao = x
		goto A
	}
	A = l + 20
	N = 0
	goto l
n:
	R = r << 2
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	S = R + a5
	T = R
	goto o
q:
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	s = W
	t = X
	g = base.B2i32(X == 11)
	goto r
s:
	if g != 0 {
		c = s
		ae = t
		goto w
	}
	a8 = base.B2i32(t != 117)
	if t != 117 {
		goto G
	}
	h = *(*int32)(unsafe.Add(a, uint32(s+16)))
	a9 = base.B2i32(h == 0)
	if h == 0 {
		f = h
		d = a9
		e = g
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	ba = base.B2i32(Y != 141)
	if Y != 141 {
		f = h
		d = ba
		e = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aa = base.B2i32(Z != 1)
	if Z != 1 {
		f = h
		d = aa
		e = g
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h+20)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ab = aa
	ac = bc
H:
	u = ac
	B = ab
	goto t
G:
	ab = a8
	ac = s
	goto H
u:
	m.StepsLeft = b - 1
	Fn9372(m, E, u)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		aB = u
		aC = B
		aD = A
		aE = r
		aF = g
		aG = q
		aH = 0
		goto b
	}
	goto v
x:
	i = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bh = base.B2i32(i == 0)
	if i == 0 {
		f = c
		d = i
		e = bh
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if af != 0 {
		f = c
		d = i
		e = af
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if C != 0 {
		f = c
		d = i
		e = C
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if bi != 0 {
		f = c
		d = i
		e = C
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i+20)))
	bk = *(*int32)(unsafe.Add(a, uint32(i+16)))
	ag = bk << 2
	G = bj + ag - 4
	U = ag
	V = C
	goto p
y:
	D = r + 1
	ah = base.B2i32(q != D)
	if q != D {
		O = ah
		P = d
		r = D
		Q = e
		goto m
	}
	ai = ah
	aj = D
	goto z
B:
	m.StepsLeft = b
	return
D:
	av = 0
	bo = m.G1
	if bo == 2 {
		goto I
	}
	aw = av
J:
	bv = m.G1
	if bv == 2 {
		goto K
	}
	ax = av
L:
	bC = m.G1
	if bC == 0 {
		goto M
	}
	H = aw
N:
	bE = m.G1
	ay = 0
	if base.B2i32(bE == ay)|base.B2i32(ax == ay) != 0 {
		goto O
	}
P:
	bH = m.G1
	if bH == 0 {
		goto Q
	}
R:
	aA = 1
	bS = m.G1
	if bS == aA {
		aB = ap
		aC = aq
		aD = ar
		aE = as
		aF = at
		aG = au
		aH = aA
		goto b
	}
	goto E
I:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	aw = bu
	goto J
S:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	az = 4
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + az
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = H
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + az
	goto R
K:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ax = bB
	goto L
M:
	bD = m.G0
	n = bD - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1486
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16854764
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16908651
	*(*int32)(unsafe.Add(a, uint32(n))) = 16950924
	H = n
	goto N
O:
	m.StepsLeft = b - 1
	bF = Fn9808(m, 18692992, 17010848, H)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto S
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var p, av, aw, ax, ay, az, g, aA, aB, aC, aD, aE, aF, aG, aH, i int32
	var n, o, k, l, O, P, u, aI, aJ, aK, aL, aM, aN, aO, v, aP int32
	var Q, R, b, w, aQ, S, T, aR, aS, U, V, x, aT, y, W, aU int32
	var X, Y, aV, aW, aX, aY, Z, aZ, aa, ab, ac, q, z, A, B, C int32
	var a0, r, a1, a2, a3, a4, a5, d, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, s, D, E, F, G, H, I, J, K, ad, L, bh, bi int32
	var bj, bk, bl, bm, bn, ae, bo, af, j, ag, bp, bq, N, ah, ai, t int32
	var br, aj, bs, bt, ak, c, bu, bv, bw, bx, by, bz, bA, bB, e, bC int32
	var bD, bE, al, am, bF, an, bG, ao, ap, aq, ar, as, at, bH, bI, bJ int32
	var bK, bL, bM, h, bN, bO, bP int32
	var au, bQ, bR, bS, bT, bU, bV, bW int64
	p = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	i = l0
	n = l1
	o = l2
	k = l3
	l = l4
	O = p
	P = p
	u = p
e:
	aI = m.G1
	if aI == 2 {
		goto f
	}
	v = p
g:
	aP = m.G1
	if aP == 0 {
		goto h
	}
	b = O
	w = P
i:
	aQ = m.G1
	S = 0
	if base.B2i32(aQ == S)|base.B2i32(v == S) != 0 {
		goto j
	}
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	q = i
	z = n
	A = k
	B = w
	C = u
m:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(v == 1) != 0 {
		goto n
	}
	an = q
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 32
	az = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = aA
	n = aH
	o = aB
	k = aC
	l = aD
	O = aE
	P = aF
	u = aG
	goto e
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = at
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = as
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 32
	m.StepsLeft = f
	return 0
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	v = aO
	goto g
h:
	Q = m.G0
	R = Q + -64
	m.G0 = R
	b = R
	w = Q
	goto i
j:
	T = 0
	m.StepsLeft = f - 1
	Fn9481(m, i, o, T)
	a = m.M
	f = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		ao = i
		ap = n
		aq = k
		ar = w
		as = u
		at = T
		goto a
	}
	goto k
l:
	U = *(*int32)(unsafe.Add(a, uint32(n+4)))
	V = *(*int32)(unsafe.Add(a, uint32(i+172)))
	x = U - V
	if l != 0 {
		goto q
	}
r:
	y = o
s:
	W = i + 28
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aU + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	Y = 8
	aV = *(*int32)(unsafe.Add(a, uint32(n+Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV - U
	aW = *(*int32)(unsafe.Add(a, uint32(y+12)))
	aX = *(*int32)(unsafe.Add(a, uint32(y+Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW + aX - x
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = 0
	if k != 0 {
		goto t
	}
	ab = Z
	ac = Z
u:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	bS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	q = b + 24
	z = b + 16
	A = b + 8
	B = aY
	C = X
	goto m
q:
	aT = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if aT != 0 {
		y = l
		goto s
	}
	goto r
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ab = aa - V
	ac = aZ - aa
	goto u
n:
	r = 0
	a1 = m.G1
	if a1 == 2 {
		goto v
	}
	s = B
	D = C
	E = q
	F = z
	G = o
	H = A
	I = l
	J = r
	K = b
	ad = r
	L = 1
w:
	bh = m.G1
	if bh == 2 {
		goto x
	}
	ae = r
y:
	bo = m.G1
	if bo == 0 {
		goto z
	}
	j = ad
	ag = r
A:
	bp = m.G1
	if bp == 0 {
		goto B
	}
C:
	br = m.G1
	aj = 0
	if base.B2i32(br == aj)|base.B2i32(ae == aj) != 0 {
		goto D
	}
	ak = j
E:
	c = ak
F:
	bu = m.G1
	if bu == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	am = 1
	bF = m.G1
	if bF == am {
		ao = q
		ap = z
		aq = A
		ar = B
		as = C
		at = am
		goto a
	}
	an = al
	goto o
v:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 44
	a5 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	be = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = a6
	D = bg
	E = a8
	F = a9
	G = ba
	H = bb
	I = bc
	J = bd
	K = be
	ad = bf
	L = a7
	goto w
H:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = j
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 44
	al = 0
	goto b
x:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ae = bn
	goto y
z:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	j = af
	ag = base.B2i32(af == 0)
	goto A
B:
	if ag != 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j+4)))
	N = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ah = bq - N
	ai = j + N
	t = (-12 - ai) & 3
	if uint32(ah) < uint32(t) {
		goto c
	}
	if !(uint32(ah-t) < 52) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = t + N + 52
		c = t + (ai + 12)
		goto F
	}
c:
	goto C
D:
	m.StepsLeft = f - 1
	bs = Fn9181(m, s, 52, 4)
	a = m.M
	f = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto H
	}
	ak = bs
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(L)
	bv = 68
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bv)
	bT = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bW
	al = c
	goto b
p:
	m.G0 = b - -64
	m.StepsLeft = f
	return an
}
func Fn9681(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, Z, aa, ab, ac, ad, A, ae, af, i, B, ag, ah, ai, aj, ak int32
	var al, am, n, C, D, an, o, E, ao, F, p, e, ap, G, aq, ar int32
	var q, as, H, at, r, au, av, aw, ax, ay, az, f, aA, aB, aC, aD int32
	var aE, s, I, J, j, K, aF, aG, aH, aI, aJ, aK, aL, k, aM, aN int32
	var L, aO, t, g, u, aP, N, O, aQ, aR, aS, aT, aU, P, aV, aW int32
	var Q, aX, aY, aZ, a0, a1, v, a2, a3, a4, l, d, R, a5, a6, a7 int32
	var a8, a9, ba, bb, S, bc, T, bd, w, be, x, bf, U, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, y, bp, bq, br, bs, bt, z, bu, bv, bw int32
	var bx, by, bz, h, bA, bB, bC, V, bD, bE, W, X, bF, bG, bH, bI int32
	var bJ, bK, Y, bL, bM, bN int32
	_, _, _ = aQ, aU, bg
	c = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	i = l0
	B = c
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	n = c
g:
	C = 1
	if uint32(i) <= uint32(C) {
		goto h
	}
	D = i
i:
	an = m.G1
	if an != 0 {
		goto j
	}
	o = D
k:
	E = i
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = m.G1
	if ao == 0 {
		goto m
	}
	e = E
n:
	ap = m.G1
	G = 0
	if base.B2i32(ap == G)|base.B2i32(n == G) != 0 {
		goto o
	}
p:
	ar = m.G1
	if ar == 0 {
		E = e
		goto l
	}
	q = e
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	H = q
s:
	at = m.G1
	if at != 0 {
		goto t
	}
	r = 16885537
u:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
w:
	bE = m.G1
	if bE == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 8
	ad = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	af = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = ae
	B = af
	goto e
c:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = X
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = o
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 8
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
	n = am
	goto g
h:
	D = C
	goto i
j:
	o = B
	goto k
m:
	m.StepsLeft = b - 1
	F = Fn9847(m, o)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		q = F
		goto q
	}
	p = *(*int32)(unsafe.Add(a, _consts[93]))
	if p == 0 {
		H = p
		goto s
	}
	e = p
	goto n
o:
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		W = e
		X = 0
		goto c
	}
	goto p
r:
	m.StepsLeft = b
	return q
t:
	r = H
	goto u
v:
	av = m.G1
	if av == 2 {
		goto y
	}
	s = r
	I = c
	J = c
	j = c
	K = c
z:
	aF = m.G1
	if aF == 2 {
		goto A
	}
	k = c
B:
	aM = m.G1
	if aM == 0 {
		goto C
	}
	t = I
	g = J
	u = K
D:
	aP = m.G1
	N = 0
	if base.B2i32(aP == N)|base.B2i32(k == N) != 0 {
		goto E
	}
F:
	aS = m.G1
	if aS == 0 {
		goto G
	}
H:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(k == 1) != 0 {
		goto I
	}
J:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(k == 2) != 0 {
		goto K
	}
L:
	bt = m.G1
	if bt == 0 {
		goto M
	}
N:
	V = 1
	bD = m.G1
	if bD == V {
		W = r
		X = V
		goto c
	}
	goto w
y:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = aA
	I = aE
	J = aC
	j = aB
	K = aD
	goto z
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = z
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	goto N
A:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	k = aL
	goto B
C:
	aN = m.G0
	L = aN - 16
	m.G0 = L
	aO = *(*int32)(unsafe.Add(a, _consts[62]))
	t = 16992684
	g = aO
	u = L
	goto D
E:
	O = 1
	m.StepsLeft = b - 1
	aQ = Fn9813(m, t, 11, O, g)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == O {
		z = 0
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	goto H
I:
	m.StepsLeft = b - 1
	aU = Fn9676(m, g, s, j)
	a = m.M
	b = m.StepsLeft
	P = 1
	aV = m.G1
	if aV == P {
		z = P
		goto a
	}
	goto J
K:
	Q = 0
	aX = m.G1
	if aX == 2 {
		goto O
	}
	l = 10
	d = g
	R = Q
P:
	a5 = m.G1
	if a5 == 2 {
		goto Q
	}
	S = Q
R:
	bc = m.G1
	if bc == 0 {
		goto S
	}
	x = R
T:
	bf = m.G1
	U = 0
	if base.B2i32(bf == U)|base.B2i32(S == U) != 0 {
		goto U
	}
V:
	bi = m.G1
	if bi == 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bs = m.G1
	if bs == 1 {
		z = 2
		goto a
	}
	goto L
O:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l = a2
	d = a4
	R = a3
	goto P
W:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
	goto b
Q:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	S = bb
	goto R
S:
	T = l & 255
	bd = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if T == bd {
		goto X
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w != be {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = w + 1
		*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(l)
		goto b
	}
X:
	x = T
	goto T
U:
	m.StepsLeft = b - 1
	bg = Fn9809(m, d, x)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto W
	}
	goto V
M:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, D, e, r, f, s, t, g, u, d, j, v, k, w, x int32
	var y, l, n, z, o, A, i, B, c, h, E, C int32
	p = l1 & 255
	if p != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	D = Fn9839(m, l0)
	b = m.M
	a = m.StepsLeft
	h = D + l0
c:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if E == l1&255 {
		goto f
	}
	C = 0
g:
	m.StepsLeft = a
	return C
a:
	h = c
	goto c
b:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	v = -2139062144
	if (16843008-j|j)&v != v {
		o = d
		goto d
	}
	k = d
	w = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = w ^ p*16843009
	y = -2139062144
	if (16843008-x|x)&y != y {
		o = k
		goto d
	}
	l = k + 4
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	z = -2139062144
	if (16843008-n|n)&z == z {
		k = l
		w = n
		goto h
	}
	o = l
d:
	A = o - 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = A + 1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if B == 0 {
		c = i
		goto a
	}
	if B != l1&255 {
		A = i
		goto i
	}
	c = i
	goto a
j:
	e = l0 + 1
	if e&3 == 0 {
		goto k
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if r == 0 {
		c = e
		goto a
	}
	if r == l1&255 {
		c = e
		goto a
	}
	f = l0 + 2
	if f&3 == 0 {
		goto l
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if s == 0 {
		c = f
		goto a
	}
	if s == l1&255 {
		c = f
		goto a
	}
	t = 3
	g = l0 + t
	if g&t == 0 {
		goto m
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if u == 0 {
		c = g
		goto a
	}
	if u == l1&255 {
		c = g
		goto a
	}
	d = l0 + 4
	goto b
e:
	if l0&3 == 0 {
		d = l0
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if q == 0 {
		goto n
	}
	if q != l1&255 {
		goto j
	}
	h = l0
	goto c
n:
	h = l0
	goto c
k:
	d = e
	goto b
l:
	d = f
	goto b
m:
	d = g
	goto b
f:
	C = h
	goto g
}
